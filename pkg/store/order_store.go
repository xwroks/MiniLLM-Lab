package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"aiguling/pkg/model"
)

// sqlExecer 同时兼容 *sql.DB 与 *sql.Tx，便于订单主表/事件既可用于独立写入，也可复用同一事务。
type sqlExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// insertOrderRow 写入订单主表（不写事件），返回自增 ID 并回填 o.ID / o.UserID。
func (u *UserStore) insertOrderRow(exec sqlExecer, o *model.Order, now time.Time) error {
	if o == nil {
		return fmt.Errorf("订单为空")
	}
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	if o.UpdatedAt.IsZero() {
		o.UpdatedAt = now
	}
	res, err := exec.Exec(`
		INSERT INTO orders
			(user_id, actor, strategy_id, code, name, side, action, order_type, trigger_type, trigger_price, parent_order_id,
			 shares, limit_price, status, filled_shares, avg_fill_price, frozen_cash, frozen_shares, idempotency_key, trace_id, reason, risk_json,
			 time_in_force, expire_date, oco_group, trail_pct, extreme_price, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.uid, o.Actor, o.StrategyID, o.Code, o.Name, o.Side, o.Action, o.OrderType, o.TriggerType, o.TriggerPrice, o.ParentOrderID,
		o.Shares, o.LimitPrice, o.Status, o.FilledShares, o.AvgFillPrice, o.FrozenCash, o.FrozenShares, o.IdempotencyKey, o.TraceID, o.Reason, o.RiskJSON,
		o.TimeInForce, o.ExpireDate, o.OCOGroup, o.TrailPct, o.ExtremePrice,
		o.CreatedAt.Format(time.RFC3339), o.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return err
	}
	o.ID, _ = res.LastInsertId()
	o.UserID = u.uid
	return nil
}

func insertOrderEventRow(exec sqlExecer, orderID int64, from, to, detail string, at time.Time) error {
	data, _ := json.Marshal(map[string]string{"from": from, "to": to, "detail": detail})
	ts := at.Format(time.RFC3339)
	_, err := exec.Exec(`INSERT INTO events(namespace,kind,ref_type,ref_id,status,title,summary,detail,payload_json,created_at,updated_at)
		VALUES('system','order_event','order',?,?,?,?,?,?,?,?)`,
		orderID, to, to, detail, detail, string(data), ts, ts)
	return err
}

// CreateOrder 创建订单并写入首条事件；幂等键已存在时返回已有订单。
func (u *UserStore) CreateOrder(o *model.Order) (*model.Order, error) {
	if o == nil {
		return nil, fmt.Errorf("订单为空")
	}
	if o.IdempotencyKey != "" {
		if old, err := u.FindOrderByIdempotency(o.IdempotencyKey); err == nil && old != nil {
			return old, nil
		}
	}
	now := time.Now()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	if o.Status == "" {
		o.Status = "new"
	}
	tx, err := u.db.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := u.insertOrderRow(tx, o, now); err != nil {
		return nil, err
	}
	if err := insertOrderEventRow(tx, o.ID, "", o.Status, "订单创建", time.Now()); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return o, nil
}

// CreateOrderAndFill 在单个 SQLite 事务内完成“立即成交的 Place”：
// 写入最终状态的订单、订单事件、账户/持仓、成交、批次、成交回报、资金流水与当日账本。
// initialStatus 为订单创建时状态（submitted 或 trigger_wait）；triggerDetail 非空时记录条件单触发事件。
// 任一步失败都会整体回滚，不遗留半成品订单、账户/成交数据。
func (u *UserStore) CreateOrderAndFill(order *model.Order, initialStatus, triggerDetail string, acct *model.Account, fill *model.Fill, trade *model.Trade, lot *model.PositionLot) error {
	if order == nil || acct == nil || fill == nil || trade == nil {
		return fmt.Errorf("订单成交参数不完整")
	}
	if initialStatus == "" {
		initialStatus = "submitted"
	}
	if order.Status == "" {
		return fmt.Errorf("成交订单缺少最终状态")
	}
	if acct.Positions == nil {
		acct.Positions = []model.Position{}
	}
	now := time.Now()
	if order.CreatedAt.IsZero() {
		order.CreatedAt = now
	}
	order.UpdatedAt = now
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := u.insertOrderRow(tx, order, now); err != nil {
		return err
	}
	if err := insertOrderEventRow(tx, order.ID, "", initialStatus, "订单创建", order.CreatedAt); err != nil {
		return err
	}
	if triggerDetail != "" {
		if err := insertOrderEventRow(tx, order.ID, "trigger_wait", "submitted", triggerDetail, now); err != nil {
			return err
		}
	}
	if err := u.fillTx(tx, acct, order, fill, trade, lot, now); err != nil {
		return err
	}
	return tx.Commit()
}

// FindOrderByIdempotency 按用户与幂等键查找订单。
func (u *UserStore) FindOrderByIdempotency(key string) (*model.Order, error) {
	if key == "" {
		return nil, nil
	}
	row := u.db.db.QueryRow(orderSelect+` WHERE user_id=? AND idempotency_key=? LIMIT 1`, u.uid, key)
	return scanOrder(row)
}

// LoadOrder 加载单笔订单。
func (u *UserStore) LoadOrder(id int64) (*model.Order, error) {
	row := u.db.db.QueryRow(orderSelect+` WHERE user_id=? AND id=?`, u.uid, id)
	return scanOrder(row)
}

// TradesByOrderID 返回某笔订单产生的全部成交，供 AI 决策与成交链路对账。
func (u *UserStore) TradesByOrderID(orderID int64) ([]model.Trade, error) {
	rows, err := u.db.db.Query(`SELECT id, code, name, side, shares, price, amount, commission, stamp_tax,
		COALESCE(transfer_fee,0), COALESCE(cost_basis,0), COALESCE(realized_pnl,0),
		reason, COALESCE(decision_id,0), COALESCE(order_id,0), COALESCE(trace_id,''), COALESCE(source,''),
		COALESCE(actor,''), COALESCE(strategy_id,''), time
		FROM trades WHERE user_id=? AND order_id=? ORDER BY id ASC`, u.uid, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Trade
	for rows.Next() {
		var t model.Trade
		var ts string
		if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.Side, &t.Shares, &t.Price, &t.Amount,
			&t.Commission, &t.StampTax, &t.TransferFee, &t.CostBasis, &t.RealizedPnL,
			&t.Reason, &t.DecisionID, &t.OrderID, &t.TraceID, &t.Source,
			&t.Actor, &t.StrategyID, &ts); err != nil {
			return nil, err
		}
		t.Time = mustParseTime(ts)
		out = append(out, t)
	}
	return out, rows.Err()
}

// ListOrders 返回当前用户最近订单。
func (u *UserStore) ListOrders(limit int) ([]model.Order, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := u.db.db.Query(orderSelect+` WHERE user_id=? ORDER BY id DESC LIMIT ?`, u.uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Order, 0, limit)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// PendingOrders 返回当前用户未完成订单。
func (u *UserStore) PendingOrders() ([]model.Order, error) {
	return u.pendingOrders(`user_id=?`, u.uid)
}

func (u *UserStore) pendingOrders(where string, args ...any) ([]model.Order, error) {
	q := orderSelect + ` WHERE status IN ('trigger_wait','submitted','partial')`
	if where != "" {
		q += " AND " + where
	}
	q += ` ORDER BY id ASC`
	rows, err := u.db.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// PendingOrdersAll 供后台 Worker 跨用户扫描未完成订单。
func (d *DB) PendingOrdersAll() ([]model.Order, error) {
	rows, err := d.db.Query(orderSelect + ` WHERE status IN ('trigger_wait','submitted','partial') ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// UpdateOrderStatus 只允许合法状态迁移，并追加事件。
func (u *UserStore) UpdateOrderStatus(id int64, from, to, detail string) error {
	now := time.Now().Format(time.RFC3339)
	res, err := u.db.db.Exec(`UPDATE orders SET status=?, filled_at=CASE WHEN ?='filled' AND COALESCE(filled_at,'')='' THEN ? ELSE filled_at END, updated_at=?, frozen_cash=CASE WHEN ? IN ('rejected','expired','canceled') THEN 0 ELSE frozen_cash END, frozen_shares=CASE WHEN ? IN ('rejected','expired','canceled') THEN 0 ELSE frozen_shares END WHERE user_id=? AND id=? AND status=?`,
		to, to, now, now, to, to, u.uid, id, from)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("订单状态已变化，无法从 %s 迁移到 %s", from, to)
	}
	return u.appendOrderEvent(id, from, to, detail)
}

// UpdateOrderTrail 更新移动止损的极值价与触发价；只允许未完成订单。
func (u *UserStore) UpdateOrderTrail(id int64, triggerPrice, extremePrice float64) error {
	_, err := u.db.db.Exec(`UPDATE orders SET trigger_price=?, extreme_price=?, updated_at=?
		WHERE user_id=? AND id=? AND status IN ('trigger_wait','submitted','partial')`,
		triggerPrice, extremePrice, time.Now().Format(time.RFC3339), u.uid, id)
	return err
}

// CancelOCOGroup 撤销同 OCO 组内除 exceptID 外的全部未完成订单（一单成交其余自动撤）。
func (u *UserStore) CancelOCOGroup(group string, exceptID int64, reason string) (int, error) {
	if group == "" {
		return 0, nil
	}
	rows, err := u.db.db.Query(`SELECT id, status FROM orders WHERE user_id=? AND oco_group=? AND id<>?
		AND status IN ('new','trigger_wait','submitted','partial')`, u.uid, group, exceptID)
	if err != nil {
		return 0, err
	}
	type item struct {
		id     int64
		status string
	}
	var list []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.status); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, it := range list {
		if err := u.CancelOrder(it.id, reason); err == nil {
			n++
		}
	}
	return n, nil
}

// CancelOrder 撤销未完成订单；冻结金额/股数在订单行清零。
func (u *UserStore) CancelOrder(id int64, reason string) error {
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	if err := tx.QueryRow(`SELECT status FROM orders WHERE user_id=? AND id=?`, u.uid, id).Scan(&status); err != nil {
		return err
	}
	if status == "filled" || status == "canceled" || status == "rejected" || status == "expired" {
		return fmt.Errorf("订单当前状态不可撤：%s", status)
	}
	now := time.Now().Format(time.RFC3339)
	if _, err := tx.Exec(`UPDATE orders SET status='canceled', frozen_cash=0, frozen_shares=0, updated_at=? WHERE user_id=? AND id=?`,
		now, u.uid, id); err != nil {
		return err
	}
	if err := insertOrderEventRow(tx, id, status, "canceled", reason, time.Now()); err != nil {
		return err
	}
	return tx.Commit()
}

// CommitOrderFill 原子提交成交：账户、持仓、成交、订单、回报、批次、资金流水。
// acct 必须是已由撮合引擎更新过的账户；order 必须是已更新 filled/status 的订单。
func (u *UserStore) CommitOrderFill(acct *model.Account, order *model.Order, fill *model.Fill, trade *model.Trade, lot *model.PositionLot) error {
	if acct == nil || order == nil || fill == nil || trade == nil {
		return fmt.Errorf("成交参数不完整")
	}
	if acct.Positions == nil {
		acct.Positions = []model.Position{}
	}
	now := time.Now()
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := u.fillTx(tx, acct, order, fill, trade, lot, now); err != nil {
		return err
	}
	return tx.Commit()
}

// fillTx 在调用方事务内落库一笔成交的全部持久化结果（不含订单创建事件）。
// CommitOrderFill（挂单/Worker 路径）与 CreateOrderAndFill（立即成交 Place 路径）共用，
// 确保账户、持仓、成交、订单、事件、批次、资金流水与当日账本始终同事务提交。
func (u *UserStore) fillTx(tx *sql.Tx, acct *model.Account, order *model.Order, fill *model.Fill, trade *model.Trade, lot *model.PositionLot, now time.Time) error {
	nowStr := now.Format(time.RFC3339)
	if err := u.saveAccountTx(tx, acct, nowStr); err != nil {
		return err
	}
	if err := u.replacePositionsTx(tx, acct); err != nil {
		return err
	}
	trade.OrderID = order.ID
	trade.TraceID = order.TraceID
	if trade.Side == "sell" {
		cost, err := consumeLotsTx(tx, u.uid, trade.Code, trade.Shares)
		if err != nil {
			return err
		}
		trade.CostBasis = cost
		trade.RealizedPnL = trade.Amount - trade.Commission - trade.StampTax - trade.TransferFee - cost
	}
	res, err := tx.Exec(`INSERT INTO trades
		(user_id, code, name, side, shares, price, amount, commission, stamp_tax, transfer_fee, cost_basis, realized_pnl, reason, decision_id, order_id, trace_id, source, actor, strategy_id, fees_json, slippage, quote_json, time)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.uid, trade.Code, trade.Name, trade.Side, trade.Shares, trade.Price, trade.Amount, trade.Commission, trade.StampTax,
		trade.TransferFee, trade.CostBasis, trade.RealizedPnL,
		trade.Reason, trade.DecisionID, trade.OrderID, trade.TraceID, trade.Source, trade.Actor, trade.StrategyID, trade.FeesJSON, trade.Slippage, fill.QuoteJSON,
		trade.Time.Format(time.RFC3339))
	if err != nil {
		return err
	}
	trade.ID, _ = res.LastInsertId()
	fill.OrderID = order.ID
	fill.TradeID = trade.ID
	upd, err := tx.Exec(`UPDATE orders SET status=?, filled_at=CASE WHEN ?='filled' AND COALESCE(filled_at,'')='' THEN ? ELSE filled_at END, filled_shares=?, avg_fill_price=?, frozen_cash=?, frozen_shares=?, updated_at=? WHERE user_id=? AND id=?`,
		order.Status, order.Status, nowStr, order.FilledShares, order.AvgFillPrice, order.FrozenCash, order.FrozenShares, nowStr, u.uid, order.ID)
	if err != nil {
		return err
	}
	if n, _ := upd.RowsAffected(); n == 0 {
		return fmt.Errorf("订单%d不存在或成交状态更新失败", order.ID)
	}
	fromStatus := "submitted"
	if order.FilledShares > fill.Shares {
		// 同一订单的后续成交（此前已部分成交），事件来源状态应为 partial。
		fromStatus = "partial"
	}
	if err := insertOrderEventRow(tx, order.ID, fromStatus, order.Status,
		fmt.Sprintf("成交 %d 股 @ %.2f", fill.Shares, fill.Price), now); err != nil {
		return err
	}
	if lot != nil && lot.Shares > 0 {
		if _, err := tx.Exec(`INSERT INTO position_lots
			(user_id, code, buy_date, available_date, shares, remaining, cost_price, fees, actor, strategy_id, order_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.uid, lot.Code, lot.BuyDate, lot.AvailableDate, lot.Shares, lot.Remaining, lot.CostPrice, lot.Fees,
			lot.Actor, lot.StrategyID, order.ID, nowStr); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO cash_ledger(user_id, type, amount, balance_after, ref_type, ref_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.uid, "trade_"+trade.Side, signedAmount(*trade), acct.Cash, "order", order.ID, nowStr); err != nil {
		return err
	}
	today := now.Format("2006-01-02")
	var prev float64
	_ = tx.QueryRow(`SELECT total_assets FROM ledger WHERE user_id=? AND date<? ORDER BY date DESC LIMIT 1`, u.uid, today).Scan(&prev)
	dayProfit, dayPct := 0.0, 0.0
	if prev > 0 {
		dayProfit = acct.TotalAssets() - prev
		dayPct = dayProfit / prev
	}
	if err := u.upsertDayTx(tx, today, acct, []model.Trade{*trade}, dayProfit, dayPct, true); err != nil {
		return err
	}
	return nil
}

func consumeLotsTx(tx *sql.Tx, uid int64, code string, shares int) (float64, error) {
	rows, err := tx.Query(`SELECT id, remaining, cost_price, fees, shares FROM position_lots WHERE user_id=? AND code=? AND remaining>0 ORDER BY available_date, id`, uid, code)
	if err != nil {
		return 0, err
	}
	type lotRow struct {
		id    int64
		n     int
		cost  float64
		fees  float64
		total int
	}
	var lots []lotRow
	for rows.Next() {
		var l lotRow
		if err := rows.Scan(&l.id, &l.n, &l.cost, &l.fees, &l.total); err != nil {
			rows.Close()
			return 0, err
		}
		lots = append(lots, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	left := shares
	cost := 0.0
	for _, l := range lots {
		if left <= 0 {
			break
		}
		take := l.n
		if take > left {
			take = left
		}
		cost += float64(take) * l.cost
		if l.total > 0 && l.fees > 0 {
			cost += l.fees * float64(take) / float64(l.total)
		}
		if _, err := tx.Exec(`UPDATE position_lots SET remaining=remaining-? WHERE id=?`, take, l.id); err != nil {
			return 0, err
		}
		left -= take
	}
	if left > 0 {
		// 历史数据或人工调仓可能没有批次；用持仓均价兜底，避免阻断卖出。
		var avg float64
		if err := tx.QueryRow(`SELECT COALESCE(avg_cost,0) FROM positions WHERE user_id=? AND code=?`, uid, code).Scan(&avg); err == nil {
			cost += float64(left) * avg
			left = 0
		}
	}
	if left > 0 {
		return 0, fmt.Errorf("持仓批次不足：%s 缺少 %d 股可用批次", code, left)
	}
	return cost, nil
}

func (u *UserStore) appendOrderEvent(id int64, from, to, detail string) error {
	return insertOrderEventRow(u.db.db, id, from, to, detail, time.Now())
}

const orderSelect = `SELECT id, user_id, actor, strategy_id, code, name, side, action, order_type,
	trigger_type, trigger_price, parent_order_id, shares, limit_price,
	status, filled_shares, avg_fill_price, frozen_cash, frozen_shares, idempotency_key, trace_id, reason, risk_json,
	time_in_force, expire_date, oco_group, trail_pct, extreme_price, created_at, updated_at
	FROM orders`

func scanOrder(row rowScanner) (*model.Order, error) {
	var o model.Order
	var created, updated string
	if err := row.Scan(&o.ID, &o.UserID, &o.Actor, &o.StrategyID, &o.Code, &o.Name, &o.Side, &o.Action, &o.OrderType,
		&o.TriggerType, &o.TriggerPrice, &o.ParentOrderID, &o.Shares, &o.LimitPrice,
		&o.Status, &o.FilledShares, &o.AvgFillPrice, &o.FrozenCash, &o.FrozenShares,
		&o.IdempotencyKey, &o.TraceID, &o.Reason, &o.RiskJSON,
		&o.TimeInForce, &o.ExpireDate, &o.OCOGroup, &o.TrailPct, &o.ExtremePrice, &created, &updated); err != nil {
		return nil, err
	}
	o.CreatedAt = mustParseTime(created)
	o.UpdatedAt = mustParseTime(updated)
	return &o, nil
}

func signedAmount(t model.Trade) float64 {
	if t.Side == "sell" {
		return t.Amount - t.Commission - t.StampTax
	}
	return -(t.Amount + t.Commission)
}
