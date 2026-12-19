package store

import (
	"aiguling/pkg/model"
	"database/sql"
	"log"
)

// report_store.go 提供「个人投资与回报结算报表」所需的按区间只读查询。
// 全部方法绑定当前用户 uid，不跨用户、不做写入。

// ReportLedgerDays 返回 [start, end] 闭区间内的账本日（正序，不含 trades_json）。
func (u *UserStore) ReportLedgerDays(start, end string) []model.LedgerDay {
	rows, err := u.db.db.Query(
		`SELECT date, total_assets, cash, positions, day_profit, day_profit_pct
		 FROM ledger WHERE user_id=? AND date>=? AND date<=? ORDER BY date ASC`, u.uid, start, end)
	if err != nil {
		log.Printf("report ledger query: %v", err)
		return []model.LedgerDay{}
	}
	defer rows.Close()
	days := []model.LedgerDay{}
	for rows.Next() {
		var d model.LedgerDay
		if err := rows.Scan(&d.Date, &d.TotalAssets, &d.Cash, &d.Positions, &d.DayProfit, &d.DayProfitPct); err != nil {
			continue
		}
		days = append(days, d)
	}
	return days
}

// PrevLedgerAssets 返回 date 之前最近一条账本的日期与总资产，用于区间首日收益基准。
func (u *UserStore) PrevLedgerAssets(date string) (string, float64, bool) {
	var d string
	var assets float64
	err := u.db.db.QueryRow(
		`SELECT date, total_assets FROM ledger WHERE user_id=? AND date<? ORDER BY date DESC LIMIT 1`, u.uid, date).Scan(&d, &assets)
	if err != nil {
		return "", 0, false
	}
	return d, assets, true
}

// LedgerDateRange 返回该用户账本的最早/最晚日期；无账本时返回空串。
func (u *UserStore) LedgerDateRange() (string, string) {
	var first, last sql.NullString
	_ = u.db.db.QueryRow(`SELECT MIN(date), MAX(date) FROM ledger WHERE user_id=?`, u.uid).Scan(&first, &last)
	return first.String, last.String
}

// ReportTrades 返回 [start, end] 闭区间内该用户的成交明细（按时间正序），
// 含费用、成本与已实现盈亏字段，供报表聚合使用。
func (u *UserStore) ReportTrades(start, end string) []model.Trade {
	endNext := nextDayKey(end)
	rows, err := u.db.db.Query(
		`SELECT id, code, name, side, shares, price, amount, commission, stamp_tax,
		        COALESCE(transfer_fee,0), COALESCE(cost_basis,0), COALESCE(realized_pnl,0),
		        COALESCE(slippage,0), COALESCE(reason,''), COALESCE(actor,''),
		        COALESCE(strategy_id,''), COALESCE(source,''),
		        COALESCE(decision_id,0), COALESCE(order_id,0), COALESCE(trace_id,''), time
		 FROM trades
		 WHERE user_id=? AND time>=? AND time<?
		 ORDER BY time ASC, id ASC`, u.uid, start, endNext)
	if err != nil {
		log.Printf("report trades query: %v", err)
		return []model.Trade{}
	}
	defer rows.Close()
	trades := []model.Trade{}
	for rows.Next() {
		var t model.Trade
		var ts string
		if err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.Side, &t.Shares, &t.Price, &t.Amount,
			&t.Commission, &t.StampTax, &t.TransferFee, &t.CostBasis, &t.RealizedPnL, &t.Slippage,
			&t.Reason, &t.Actor, &t.StrategyID, &t.Source,
			&t.DecisionID, &t.OrderID, &t.TraceID, &ts); err != nil {
			continue
		}
		t.Time = mustParseTime(ts)
		trades = append(trades, t)
	}
	return trades
}

// ReportFlows 返回 [start, end] 闭区间内的资金流水（按时间正序）。
func (u *UserStore) ReportFlows(start, end string) []model.FundFlow {
	endNext := nextDayKey(end)
	rows, err := u.db.db.Query(
		`SELECT id, type, amount, balance_after, COALESCE(reason,''), created_at
		 FROM cash_ledger
		 WHERE user_id=? AND ref_type='fund' AND created_at>=? AND created_at<?
		 ORDER BY created_at ASC, id ASC`, u.uid, start, endNext)
	if err != nil {
		log.Printf("report flows query: %v", err)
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
