package store

import (
	"aiguling/pkg/model"
	"database/sql"
	"encoding/json"
	"log"
	"strconv"
	"strings"
	"time"
)

// UserStore 绑定单个用户的数据访问（实现 Store 接口）
type UserStore struct {
	db  *DB
	uid int64
}

// UserID 返回绑定的用户 ID
func (u *UserStore) UserID() int64 { return u.uid }

// ---- 账户 ----

// LoadAccount 加载该用户账户；无记录时初始化空账户
func (u *UserStore) LoadAccount() (*model.Account, error) {
	acct := &model.Account{Positions: []model.Position{}}
	var createdAt, updatedAt string
	var initial float64
	err := u.db.db.QueryRow(
		`SELECT cash, total_cost, invested_capital, initial_capital, created_at, updated_at FROM accounts WHERE user_id=?`, u.uid,
	).Scan(&acct.Cash, &acct.TotalCost, &acct.InvestedCapital, &initial, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		now := time.Now().Format(time.RFC3339)
		if _, err := u.db.db.Exec(
			`INSERT INTO accounts (user_id, cash, total_cost, invested_capital, initial_capital, created_at, updated_at) VALUES (?,0,0,0,0,?,?)`,
			u.uid, now, now,
		); err != nil {
			return nil, err
		}
		return acct, nil
	}
	if err != nil {
		return nil, err
	}
	acct.CreatedAt = mustParseTime(createdAt)
	acct.InitialCapital = initial
	acct.UpdatedAt = mustParseTime(updatedAt)
	rows, err := u.db.db.Query(`SELECT code, name, shares, avg_cost, current_price, market_value, profit, profit_pct, buy_date, today_buy_shares, today_buy_date, high_since_buy, stop_loss_triggered, take_stage, add_count, reduce_count, COALESCE(line,'') FROM positions WHERE user_id=? ORDER BY code`, u.uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p model.Position
		var sl int
		if err := rows.Scan(&p.Code, &p.Name, &p.Shares, &p.AvgCost, &p.CurrentPrice, &p.MarketValue, &p.Profit, &p.ProfitPct, &p.BuyDate, &p.TodayBuyShares, &p.TodayBuyDate, &p.HighSinceBuy, &sl, &p.TakeStage, &p.AddCount, &p.ReduceCount, &p.Line); err != nil {
			return nil, err
		}
		p.StopLossTriggered = sl == 1
		p.PartialTPDone = p.TakeStage > 0
		// 兼容旧库：没有市值时用成本价兜底，避免重启后总资产骤降。
		if p.MarketValue <= 0 && p.Shares > 0 {
			if p.CurrentPrice <= 0 {
				p.CurrentPrice = p.AvgCost
			}
			p.MarketValue = float64(p.Shares) * p.CurrentPrice
		}
		acct.Positions = append(acct.Positions, p)
	}
	return acct, rows.Err()
}

// PeakEquity 返回该用户历史权益峰值（取自每日账本），用于回撤熔断。
func (u *UserStore) PeakEquity() (float64, error) {
	var peak sql.NullFloat64
	if err := u.db.db.QueryRow(`SELECT MAX(total_assets) FROM ledger WHERE user_id=?`, u.uid).Scan(&peak); err != nil {
		return 0, err
	}
	return peak.Float64, nil
}

// SaveAccount 全量保存账户（持仓先清空再重插）
func (u *UserStore) SaveAccount(acct *model.Account) error {
	if acct.Positions == nil {
		acct.Positions = []model.Position{}
	}
	now := time.Now().Format(time.RFC3339)
	acct.UpdatedAt = time.Now()
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := u.saveAccountTx(tx, acct, now); err != nil {
		return err
	}
	if err := u.replacePositionsTx(tx, acct); err != nil {
		return err
	}
	return tx.Commit()
}

// saveAccountTx 保存账户主表。initial_capital 是历史累计本金，不能被 InvestedCapital 覆盖。
func (u *UserStore) saveAccountTx(tx *sql.Tx, acct *model.Account, now string) error {
	initial := acct.InitialCapital
	if initial <= 0 {
		var old float64
		_ = tx.QueryRow(`SELECT initial_capital FROM accounts WHERE user_id=?`, u.uid).Scan(&old)
		if old > 0 {
			initial = old
		} else {
			initial = acct.InvestedCapital
		}
	}
	_, err := tx.Exec(
		`INSERT INTO accounts (user_id, cash, total_cost, invested_capital, initial_capital, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   cash=excluded.cash, total_cost=excluded.total_cost,
		   invested_capital=excluded.invested_capital,
		   initial_capital=CASE WHEN excluded.initial_capital>0 THEN excluded.initial_capital ELSE accounts.initial_capital END,
		   updated_at=excluded.updated_at`,
		u.uid, acct.Cash, acct.TotalCost, acct.InvestedCapital, initial,
		acct.CreatedAt.Format(time.RFC3339), now,
	)
	return err
}

func (u *UserStore) replacePositionsTx(tx *sql.Tx, acct *model.Account) error {
	if _, err := tx.Exec(`DELETE FROM positions WHERE user_id=?`, u.uid); err != nil {
		return err
	}
	for _, p := range acct.Positions {
		if _, err := tx.Exec(
			`INSERT INTO positions (user_id, code, name, shares, avg_cost, current_price, market_value, profit, profit_pct, buy_date, today_buy_shares, today_buy_date, high_since_buy, stop_loss_triggered, take_stage, add_count, reduce_count, line)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.uid, p.Code, p.Name, p.Shares, p.AvgCost, p.CurrentPrice, p.MarketValue, p.Profit, p.ProfitPct, p.BuyDate, p.TodayBuyShares, p.TodayBuyDate, p.HighSinceBuy, boolInt(p.StopLossTriggered), p.TakeStage, p.AddCount, p.ReduceCount, p.Line,
		); err != nil {
			return err
		}
	}
	return nil
}

// CommitTrade 原子提交成交：账户 + 持仓 + 成交明细 + 当日账本。
// Loop 是唯一写入方；HTTP 层不得再单独 AppendTrades，否则会重复入账。
func (u *UserStore) CommitTrade(acct *model.Account, trades []model.Trade) error {
	if acct.Positions == nil {
		acct.Positions = []model.Position{}
	}
	now := time.Now()
	nowStr := now.Format(time.RFC3339)
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := u.saveAccountTx(tx, acct, nowStr); err != nil {
		return err
	}
	if err := u.replacePositionsTx(tx, acct); err != nil {
		return err
	}
	for i := range trades {
		res, err := tx.Exec(
			`INSERT INTO trades (user_id, code, name, side, shares, price, amount, commission, stamp_tax, reason, decision_id, order_id, trace_id, source, time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.uid, trades[i].Code, trades[i].Name, trades[i].Side, trades[i].Shares, trades[i].Price, trades[i].Amount, trades[i].Commission, trades[i].StampTax, trades[i].Reason,
			trades[i].DecisionID, trades[i].OrderID, trades[i].TraceID, trades[i].Source, trades[i].Time.Format(time.RFC3339),
		)
		if err != nil {
			return err
		}
		trades[i].ID, _ = res.LastInsertId()
	}
	today := now.Format("2006-01-02")
	var prev float64
	_ = tx.QueryRow(`SELECT total_assets FROM ledger WHERE user_id=? AND date<? ORDER BY date DESC LIMIT 1`, u.uid, today).Scan(&prev)
	dayProfit, dayPct := 0.0, 0.0
	if prev > 0 {
		dayProfit = acct.TotalAssets() - prev
		dayPct = dayProfit / prev
	}
	if err := u.upsertDayTx(tx, today, acct, trades, dayProfit, dayPct, true); err != nil {
		return err
	}
	return tx.Commit()
}

// ---- 账本 ----

// RecordDay 记录（或覆盖当日）资产快照
func (u *UserStore) RecordDay(acct *model.Account, trades []model.Trade) error {
	today := time.Now().Format("2006-01-02")
	prev := u.prevTotal(today)
	dayProfit := 0.0
	dayProfitPct := 0.0
	if prev > 0 {
		dayProfit = acct.TotalAssets() - prev
		dayProfitPct = dayProfit / prev
	}
	return u.upsertDay(today, acct, trades, dayProfit, dayProfitPct)
}

// RecordDayAt 以指定日期记录资产快照
func (u *UserStore) RecordDayAt(acct *model.Account, date string, dayProfit, dayProfitPct float64, trades []model.Trade) error {
	return u.upsertDay(date, acct, trades, dayProfit, dayProfitPct)
}

// prevTotal 读取“今天之前”最近一条账本，不能把今天已写入的记录当成昨日基准。
func (u *UserStore) prevTotal(today string) float64 {
	var prev float64
	err := u.db.db.QueryRow(`SELECT total_assets FROM ledger WHERE user_id=? AND date<? ORDER BY date DESC LIMIT 1`, u.uid, today).Scan(&prev)
	if err != nil && err != sql.ErrNoRows {
		return 0
	}
	return prev
}

func (u *UserStore) upsertDay(date string, acct *model.Account, trades []model.Trade, dayProfit, dayProfitPct float64) error {
	return u.upsertDayTx(u.db.db, date, acct, trades, dayProfit, dayProfitPct, false)
}

// upsertDayTx 写当日账本；appendTrades=true 时合并已有 trades_json，避免后一笔覆盖前一笔。
func (u *UserStore) upsertDayTx(q interface {
	Exec(string, ...any) (sql.Result, error)
	QueryRow(string, ...any) *sql.Row
}, date string, acct *model.Account, trades []model.Trade, dayProfit, dayProfitPct float64, appendTrades bool) error {
	all := trades
	if appendTrades && len(trades) > 0 {
		var old string
		_ = q.QueryRow(`SELECT trades_json FROM ledger WHERE user_id=? AND date=?`, u.uid, date).Scan(&old)
		var prev []model.Trade
		if old != "" {
			_ = json.Unmarshal([]byte(old), &prev)
		}
		all = append(prev, trades...)
	}
	tradesJSON, _ := json.Marshal(all)
	_, err := q.Exec(
		`INSERT INTO ledger (user_id, date, total_assets, cash, positions, day_profit, day_profit_pct, trades_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id, date) DO UPDATE SET
		   total_assets=excluded.total_assets, cash=excluded.cash,
		   positions=excluded.positions, day_profit=excluded.day_profit,
		   day_profit_pct=excluded.day_profit_pct,
		   trades_json=CASE WHEN excluded.trades_json IS NULL OR excluded.trades_json='null'
		                    THEN ledger.trades_json ELSE excluded.trades_json END`,
		u.uid, date, acct.TotalAssets(), acct.Cash, acct.PositionCount(), dayProfit, dayProfitPct, string(tradesJSON),
	)
	return err
}

// RecentDays 返回最近 n 天账本（正序）
func (u *UserStore) RecentDays(n int) []model.LedgerDay {
	rows, err := u.db.db.Query(
		`SELECT date, total_assets, cash, positions, day_profit, day_profit_pct, trades_json
		 FROM ledger WHERE user_id=? ORDER BY date DESC LIMIT ?`, u.uid, n)
	if err != nil {
		log.Printf("ledger query: %v", err)
		return []model.LedgerDay{}
	}
	defer rows.Close()
	var days []model.LedgerDay
	for rows.Next() {
		var d model.LedgerDay
		var tradesJSON string
		if err := rows.Scan(&d.Date, &d.TotalAssets, &d.Cash, &d.Positions, &d.DayProfit, &d.DayProfitPct, &tradesJSON); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(tradesJSON), &d.Trades)
		days = append(days, d)
	}
	for i, j := 0, len(days)-1; i < j; i, j = i+1, j-1 {
		days[i], days[j] = days[j], days[i]
	}
	return days
}

// ---- 交易历史 ----

// AppendTrades 追加交易记录
func (u *UserStore) AppendTrades(trades []model.Trade) error {
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range trades {
		res, err := tx.Exec(
			`INSERT INTO trades (user_id, code, name, side, shares, price, amount, commission, stamp_tax, reason, decision_id, order_id, trace_id, source, time)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.uid, trades[i].Code, trades[i].Name, trades[i].Side, trades[i].Shares, trades[i].Price, trades[i].Amount, trades[i].Commission, trades[i].StampTax, trades[i].Reason,
			trades[i].DecisionID, trades[i].OrderID, trades[i].TraceID, trades[i].Source, trades[i].Time.Format(time.RFC3339),
		)
		if err != nil {
			return err
		}
		trades[i].ID, _ = res.LastInsertId()
	}
	return tx.Commit()
}

// LoadTrades 加载全部交易历史（正序）
func (u *UserStore) LoadTrades() ([]model.Trade, error) {
	rows, err := u.db.db.Query(
		`SELECT id, code, name, side, shares, price, amount, commission, stamp_tax, reason,
		        COALESCE(decision_id,0), COALESCE(order_id,0), COALESCE(trace_id,''), COALESCE(source,''), COALESCE(realized_pnl,0), time
		 FROM trades WHERE user_id=? ORDER BY id ASC LIMIT 5000`, u.uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	trades := []model.Trade{}
	for rows.Next() {
		var t model.Trade
		var ts string
		if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.Side, &t.Shares, &t.Price, &t.Amount,
			&t.Commission, &t.StampTax, &t.Reason, &t.DecisionID, &t.OrderID, &t.TraceID, &t.Source, &t.RealizedPnL, &ts); err != nil {
			return nil, err
		}
		t.Time = mustParseTime(ts)
		trades = append(trades, t)
	}
	return trades, rows.Err()
}

// ClearTrades 清空交易历史
func (u *UserStore) ClearTrades() error {
	_, err := u.db.db.Exec(`DELETE FROM trades WHERE user_id=?`, u.uid)
	return err
}

// Reset 清空该用户全部业务数据（保留账号），并按净投入本金恢复初始资金
func (u *UserStore) Reset() error {
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := u.clearBusinessDataTx(tx, true); err != nil {
		return err
	}
	return tx.Commit()
}

// clearBusinessDataTx 删除该用户全部游戏业务数据。restoreCapital 为 true 时，
// 按 invested_capital（净投入本金）重建账户，避免重置后资金归零。
func (u *UserStore) clearBusinessDataTx(tx *sql.Tx, restoreCapital bool) error {
	var capital float64
	err := tx.QueryRow(`SELECT COALESCE(invested_capital,0) FROM accounts WHERE user_id=?`, u.uid).Scan(&capital)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	for _, q := range []string{
		`DELETE FROM positions WHERE user_id=?`,
		`DELETE FROM trades WHERE user_id=?`,
		`DELETE FROM events WHERE user_id=? OR (namespace='system' AND kind='order_event' AND ref_type='order' AND ref_id IN (SELECT id FROM orders WHERE user_id=?))`,
		`DELETE FROM orders WHERE user_id=?`,
		`DELETE FROM ledger WHERE user_id=?`,
		`DELETE FROM cash_ledger WHERE user_id=?`,
		`DELETE FROM decisions WHERE user_id=?`,
		`DELETE FROM ai_runs WHERE user_id=?`,
		`DELETE FROM auto_runs WHERE user_id=?`,
		`DELETE FROM auto_state WHERE user_id=?`,
		`DELETE FROM user_llm WHERE user_id=?`,
		`DELETE FROM accounts WHERE user_id=?`,
	} {
		args := []any{u.uid}
		if strings.Contains(q, "events WHERE user_id") {
			args = append(args, u.uid)
		}
		if _, err := tx.Exec(q, args...); err != nil {
			return err
		}
	}
	if err := removeUserFromCorporateAppliedTx(tx, u.uid); err != nil {
		return err
	}
	if restoreCapital && capital > 0 {
		now := time.Now().Format(time.RFC3339)
		if _, err := tx.Exec(
			`INSERT INTO accounts(user_id,cash,total_cost,invested_capital,initial_capital,created_at,updated_at)
			 VALUES(?,?,0,?,?,?,?)`,
			u.uid, capital, capital, capital, now, now,
		); err != nil {
			return err
		}
	}
	return nil
}

func removeUserFromCorporateAppliedTx(tx *sql.Tx, uid int64) error {
	rows, err := tx.Query(`SELECT id, COALESCE(applied_users_json,'[]') FROM corporate_actions WHERE applied_users_json LIKE ?`, "%"+strconv.FormatInt(uid, 10)+"%")
	if err != nil {
		return nil
	}
	type row struct {
		id  int64
		raw string
	}
	var list []row
	for rows.Next() {
		var r row
		if rows.Scan(&r.id, &r.raw) == nil {
			list = append(list, r)
		}
	}
	rows.Close()
	for _, r := range list {
		var ids []int64
		_ = json.Unmarshal([]byte(r.raw), &ids)
		kept := make([]int64, 0, len(ids))
		changed := false
		for _, v := range ids {
			if v == uid {
				changed = true
				continue
			}
			kept = append(kept, v)
		}
		if !changed {
			continue
		}
		b, _ := json.Marshal(kept)
		if _, err := tx.Exec(`UPDATE corporate_actions SET applied_users_json=? WHERE id=?`, string(b), r.id); err != nil {
			return err
		}
	}
	return nil
}

// PurgeAdminGameData 清除所有管理员账号的游戏业务数据。
// 管理员只用于管理端，不参与交易、排行榜和统计；审计日志保留。
func (d *DB) PurgeAdminGameData() error {
	rows, err := d.db.Query(`SELECT id FROM users WHERE COALESCE(role,'')='admin'`)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(ids) == 0 {
		return nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range ids {
		u := &UserStore{db: d, uid: id}
		if err := u.clearBusinessDataTx(tx, false); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM app_state WHERE owner_id=? AND namespace='watchlist' AND bucket_date='1000-01-01'`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE users SET watchlist_initialized=0 WHERE id=?`, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- 资金流水 ----

// AppendFlow 追加一条资金流水
func (u *UserStore) AppendFlow(ftype string, amount, balance float64, reason string) error {
	_, err := u.db.db.Exec(
		`INSERT INTO cash_ledger (user_id, type, amount, balance_after, ref_type, reason, created_at) VALUES (?, ?, ?, ?, 'fund', ?, ?)`,
		u.uid, ftype, amount, balance, reason, time.Now().Format(time.RFC3339))
	return err
}

// LoadFlows 返回最近 n 条资金流水（倒序）
func (u *UserStore) LoadFlows(n int) []model.FundFlow {
	rows, err := u.db.db.Query(
		`SELECT id, type, amount, balance_after, reason, created_at FROM cash_ledger WHERE user_id=? AND ref_type='fund' ORDER BY id DESC LIMIT ?`, u.uid, n)
	if err != nil {
		log.Printf("flows query: %v", err)
		return []model.FundFlow{}
	}
	defer rows.Close()
	flows := []model.FundFlow{}
	for rows.Next() {
		var f model.FundFlow
		var ts string
		if err := rows.Scan(&f.ID, &f.Type, &f.Amount, &f.Balance, &f.Reason, &ts); err != nil {
			continue
		}
		f.Time = mustParseTime(ts)
		flows = append(flows, f)
	}
	return flows
}

// NetFlowOn 返回某一天的净入金（注资为正、提现为负）；口径与排行榜的现金流调整一致。
func (u *UserStore) NetFlowOn(date string) float64 {
	rows, err := u.db.db.Query(
		`SELECT type, amount FROM cash_ledger WHERE user_id=? AND ref_type='fund' AND created_at>=? AND created_at<?`, u.uid, date, nextDayKey(date))
	if err != nil {
		return 0
	}
	defer rows.Close()
	var net float64
	for rows.Next() {
		var typ string
		var amount float64
		if err := rows.Scan(&typ, &amount); err != nil {
			continue
		}
		switch typ {
		case "deposit":
			net += amount
		case "withdraw":
			net -= amount
		}
	}
	return net
}

// HasUserFlowOn 判断某用户在某天是否存在指定类型的资金流水（例如当日注资任务）。
func (d *DB) HasUserFlowOn(uid int64, ftype, date string) bool {
	var n int
	if err := d.db.QueryRow(
		`SELECT COUNT(1) FROM cash_ledger WHERE user_id=? AND ref_type='fund' AND type=? AND created_at>=? AND created_at<?`,
		uid, ftype, date, nextDayKey(date)).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

// ---- AI 决策记录 ----

// AppendDecisions 批量写入决策日志
func (u *UserStore) AppendDecisions(list []model.DecisionLog) error {
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range list {
		sig, _ := json.Marshal(list[i].Signals)
		res, err := tx.Exec(
			`INSERT INTO decisions (kind, user_id, date, code, name, action, shares, price, score, signals_json, reason, llm_comment, player_override, executed, mode, advice_id, run_id, status, risk_json, trace_id, created_at) VALUES ('log', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.uid, list[i].Date, list[i].Code, list[i].Name, list[i].Action, list[i].Shares, list[i].Price, list[i].Score, string(sig), list[i].Reason, list[i].LLMComment, boolInt(list[i].PlayerOverride), boolInt(list[i].Executed), list[i].Mode, list[i].AdviceID, list[i].RunID, list[i].Status, list[i].RiskJSON, list[i].TraceID, list[i].CreatedAt.Format(time.RFC3339))
		if err != nil {
			return err
		}
		if id, idErr := res.LastInsertId(); idErr == nil {
			list[i].ID = id
		}
	}
	return tx.Commit()
}

// LinkTradesToDecisions 把成交回填到同轮决策流水，形成可追溯链路。
// 只使用本批决策的真实主键，避免按“同代码同方向最新一条”误链到历史轮次。
func (u *UserStore) LinkTradesToDecisions(logs []model.DecisionLog, trades []model.Trade) error {
	used := map[int64]bool{}
	for i := range trades {
		var matched int64
		for j := range logs {
			d := &logs[j]
			if d.ID <= 0 || used[d.ID] || d.Code != trades[i].Code || d.Action != trades[i].Side {
				continue
			}
			matched = d.ID
			break
		}
		if matched > 0 {
			used[matched] = true
			trades[i].DecisionID = matched
			_, _ = u.db.db.Exec(`UPDATE trades SET decision_id=? WHERE id=? AND user_id=?`, matched, trades[i].ID, u.uid)
		}
	}
	return nil
}

// LoadDecisions 返回最近 n 条决策记录（倒序）
func (u *UserStore) LoadDecisions(n int) []model.DecisionLog {
	rows, err := u.db.db.Query(
		`SELECT id, date, code, name, action, shares, price, score, signals_json, reason, llm_comment, player_override, executed, mode, advice_id, run_id, status, risk_json, trace_id, created_at FROM decisions WHERE kind='log' AND user_id=? ORDER BY id DESC LIMIT ?`, u.uid, n)
	if err != nil {
		log.Printf("decisions query: %v", err)
		return []model.DecisionLog{}
	}
	defer rows.Close()
	list := []model.DecisionLog{}
	for rows.Next() {
		var d model.DecisionLog
		var sig, ts string
		var ov, ex int
		if err := rows.Scan(&d.ID, &d.Date, &d.Code, &d.Name, &d.Action, &d.Shares, &d.Price, &d.Score, &sig, &d.Reason, &d.LLMComment, &ov, &ex, &d.Mode, &d.AdviceID, &d.RunID, &d.Status, &d.RiskJSON, &d.TraceID, &ts); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(sig), &d.Signals)
		d.PlayerOverride = ov == 1
		d.Executed = ex == 1
		d.CreatedAt = mustParseTime(ts)
		list = append(list, d)
	}
	return list
}

// ---- 盘前分析计划 ----

// AppendPreopenPlan 保存一轮盘前分析（非交易时段，不执行）。
func (u *UserStore) AppendPreopenPlan(p *model.PreopenPlan) error {
	if p.Decisions == nil {
		p.Decisions = []model.Decision{}
	}
	raw, _ := json.Marshal(p.Decisions)
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	ts := p.CreatedAt.Format(time.RFC3339)
	res, err := u.db.db.Exec(
		`INSERT INTO auto_runs (record_kind, user_id, status, market_state, plan_date, plan_summary, plan_decisions_json, plan_executed, plan_created_at, summary, started_at, created_at)
		 VALUES ('preopen', ?, 'preopen', ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.uid, p.MarketState, p.Date, p.Summary, string(raw), boolInt(p.Executed), ts, p.Summary, ts, ts)
	if err != nil {
		return err
	}
	if id, idErr := res.LastInsertId(); idErr == nil {
		p.ID = id
	}
	return nil
}

// CountPreopenPlansUntil 返回指定日期、截至某条计划（含）的盘前分析轮数。
// 用于前端显示“盘前分析第 N 轮”，避免把总轮数误当成当前计划轮次。
func (u *UserStore) CountPreopenPlansUntil(date string, id int64) int {
	var n int
	_ = u.db.db.QueryRow(
		`SELECT COUNT(*) FROM auto_runs WHERE record_kind='preopen' AND user_id=? AND plan_date=? AND id<=?`,
		u.uid, date, id,
	).Scan(&n)
	return n
}

func (u *UserStore) scanPreopenPlan(row interface{ Scan(...any) error }) (*model.PreopenPlan, error) {
	var p model.PreopenPlan
	var raw, ts string
	var ex int
	if err := row.Scan(&p.ID, &p.UserID, &p.Date, &p.MarketState, &p.Summary, &raw, &ex, &ts); err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(raw), &p.Decisions)
	p.Executed = ex == 1
	p.CreatedAt = mustParseTime(ts)
	return &p, nil
}

const preopenPlanSelect = `SELECT id,user_id,plan_date,market_state,plan_summary,plan_decisions_json,plan_executed,plan_created_at
	FROM auto_runs WHERE record_kind='preopen' AND user_id=?`

// LatestPreopenPlan 返回最近一轮盘前分析（无论是否已执行）。
func (u *UserStore) LatestPreopenPlan() (*model.PreopenPlan, error) {
	row := u.db.db.QueryRow(preopenPlanSelect+` ORDER BY id DESC LIMIT 1`, u.uid)
	return u.scanPreopenPlan(row)
}

// LatestPreopenPlanWithDecisions 返回最近一轮有有效决策的盘前分析。
// 失败轮次可能落库为空决策，展示层应回退到上一版可执行计划。
func (u *UserStore) LatestPreopenPlanWithDecisions() (*model.PreopenPlan, error) {
	row := u.db.db.QueryRow(preopenPlanSelect+` AND TRIM(COALESCE(plan_decisions_json,'')) NOT IN ('[]','','null') ORDER BY id DESC LIMIT 1`, u.uid)
	return u.scanPreopenPlan(row)
}

// LatestPendingPreopenPlan 返回最近一轮尚未用于开盘执行且包含有效决策的盘前分析。
// 空决策轮次（如模型失败或行情异常）不得覆盖此前有效的待执行计划。
func (u *UserStore) LatestPendingPreopenPlan() (*model.PreopenPlan, error) {
	row := u.db.db.QueryRow(preopenPlanSelect+` AND plan_executed=0 AND TRIM(COALESCE(plan_decisions_json,'')) NOT IN ('[]','','null') ORDER BY id DESC LIMIT 1`, u.uid)
	return u.scanPreopenPlan(row)
}

// CountPreopenPlans 返回指定日期的盘前分析轮数。
func (u *UserStore) CountPreopenPlans(date string) int {
	var n int
	_ = u.db.db.QueryRow(`SELECT COUNT(*) FROM auto_runs WHERE record_kind='preopen' AND user_id=? AND plan_date=?`, u.uid, date).Scan(&n)
	return n
}

// MarkPreopenPlanExecuted 标记盘前计划已在开盘后用于执行。
func (u *UserStore) MarkPreopenPlanExecuted(id int64) error {
	_, err := u.db.db.Exec(`UPDATE auto_runs SET plan_executed=1 WHERE id=? AND user_id=? AND record_kind='preopen'`, id, u.uid)
	return err
}

// ---- 推送记录 ----

// AppendNotifyLog 记录一条推送
func (u *UserStore) AppendNotifyLog(l *model.NotifyLog) error {
	ts := l.CreatedAt.Format(time.RFC3339)
	_, err := u.db.db.Exec(
		`INSERT INTO events (namespace, kind, user_id, category, title, summary, status, detail, created_at, updated_at) VALUES ('system', 'notify', ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.uid, l.Channel, l.Title, l.Content, l.Status, l.Detail, ts, ts)
	return err
}

// LoadNotifyLogs 返回最近 n 条推送记录（倒序）
func (u *UserStore) LoadNotifyLogs(n int) []model.NotifyLog {
	rows, err := u.db.db.Query(
		`SELECT id, category AS channel, title, summary AS content, status, detail, created_at FROM events WHERE namespace='system' AND kind='notify' AND user_id=? ORDER BY id DESC LIMIT ?`, u.uid, n)
	if err != nil {
		log.Printf("notify query: %v", err)
		return []model.NotifyLog{}
	}
	defer rows.Close()
	list := []model.NotifyLog{}
	for rows.Next() {
		var l model.NotifyLog
		var ts string
		if err := rows.Scan(&l.ID, &l.Channel, &l.Title, &l.Content, &l.Status, &l.Detail, &ts); err != nil {
			continue
		}
		l.CreatedAt = mustParseTime(ts)
		list = append(list, l)
	}
	return list
}

// ---- 审计日志 ----

// AppendAudit 记录一条审计日志
func (u *UserStore) AppendAudit(l *model.AuditLog) error {
	if l.ActorID == 0 {
		l.ActorID = u.uid
	}
	if l.Severity == "" {
		l.Severity = "info"
	}
	if l.Result == "" {
		l.Result = "ok"
	}
	_, err := u.db.appendChainedAudit(u.uid, l)
	return err
}

// appendChainedAudit 写入审计日志并维护 SHA-256 哈希链（prev_hash/row_hash）。
func (d *DB) appendChainedAudit(uid int64, l *model.AuditLog) (int64, error) {
	d.auditMu.Lock()
	defer d.auditMu.Unlock()
	prev := ""
	_ = d.db.QueryRow(`SELECT COALESCE(row_hash,'') FROM audit_logs WHERE row_hash<>'' ORDER BY id DESC LIMIT 1`).Scan(&prev)
	created := l.CreatedAt.Format(time.RFC3339)
	hash := AuditRowHash(prev, l.User, l.ActorID, l.TargetUserID, l.Action, l.Resource, l.Severity, l.Result,
		l.Detail, l.BeforeJSON, l.AfterJSON, l.RequestID, l.IP, l.UserAgent, created)
	res, err := d.db.Exec(
		`INSERT INTO audit_logs (user_id, user, actor_id, target_user_id, action, resource, severity, result, detail,
		 before_json, after_json, request_id, ip, user_agent, created_at, prev_hash, row_hash)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uid, l.User, l.ActorID, l.TargetUserID, l.Action, l.Resource, l.Severity, l.Result, l.Detail,
		l.BeforeJSON, l.AfterJSON, l.RequestID, l.IP, l.UserAgent, created, prev, hash)
	if err != nil {
		return 0, err
	}
	if id, e := res.LastInsertId(); e == nil {
		l.ID = id
	}
	l.PrevHash = prev
	l.RowHash = hash
	return res.LastInsertId()
}

// LoadAudit 返回最近 n 条审计日志（倒序）
func (u *UserStore) LoadAudit(n int) []model.AuditLog {
	rows, err := u.db.db.Query(
		`SELECT id, user, COALESCE(actor_id,0), COALESCE(target_user_id,0), action,
		        COALESCE(resource,''), COALESCE(severity,''), COALESCE(result,''), detail,
		        COALESCE(before_json,''), COALESCE(after_json,''), COALESCE(request_id,''),
		        COALESCE(ip,''), COALESCE(user_agent,''), created_at
		 FROM audit_logs WHERE user_id=? ORDER BY id DESC LIMIT ?`, u.uid, n)
	if err != nil {
		log.Printf("audit query: %v", err)
		return []model.AuditLog{}
	}
	defer rows.Close()
	list := []model.AuditLog{}
	for rows.Next() {
		var l model.AuditLog
		var ts string
		if err := rows.Scan(&l.ID, &l.User, &l.ActorID, &l.TargetUserID, &l.Action, &l.Resource, &l.Severity,
			&l.Result, &l.Detail, &l.BeforeJSON, &l.AfterJSON, &l.RequestID, &l.IP, &l.UserAgent, &ts); err != nil {
			continue
		}
		l.CreatedAt = mustParseTime(ts)
		list = append(list, l)
	}
	return list
}

// ---- 进化日志 ----

// AppendEvolveLog 记录一条进化日志
func (u *UserStore) AppendEvolveLog(l *model.EvolveLog) error {
	data, _ := json.Marshal(map[string]int{"accepted": l.Accepted, "applied": l.Applied})
	ts := l.CreatedAt.Format(time.RFC3339)
	_, err := u.db.db.Exec(
		`INSERT INTO events (namespace, kind, user_id, biz_date, summary, payload_json, created_at, updated_at) VALUES ('system', 'evolve', ?, ?, ?, ?, ?, ?)`,
		u.uid, l.Date, l.Summary, string(data), ts, ts)
	return err
}

// LoadEvolveLogs 返回最近 n 条进化记录（倒序）
func (u *UserStore) LoadEvolveLogs(n int) []model.EvolveLog {
	rows, err := u.db.db.Query(
		`SELECT id, biz_date, summary AS message, payload_json AS data_json, created_at FROM events WHERE namespace='system' AND kind='evolve' AND user_id=? ORDER BY id DESC LIMIT ?`, u.uid, n)
	if err != nil {
		log.Printf("evolve query: %v", err)
		return []model.EvolveLog{}
	}
	defer rows.Close()
	list := []model.EvolveLog{}
	for rows.Next() {
		var l model.EvolveLog
		var ts, data string
		if err := rows.Scan(&l.ID, &l.Date, &l.Summary, &data, &ts); err != nil {
			continue
		}
		var v map[string]int
		_ = json.Unmarshal([]byte(data), &v)
		l.Accepted = v["accepted"]
		l.Applied = v["applied"]
		l.CreatedAt = mustParseTime(ts)
		list = append(list, l)
	}
	return list
}

// Close 用户视图不持有连接，无操作
func (u *UserStore) Close() error { return nil }
