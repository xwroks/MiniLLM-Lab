package store

import (
	"math"
	"time"

	"aiguling/pkg/model"
)

// AppendJournal 批量写入交易日志。
func (u *UserStore) AppendJournal(entries []model.JournalEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range entries {
		e := &entries[i]
		if e.CreatedAt.IsZero() {
			e.CreatedAt = time.Now()
		}
		res, err := tx.Exec(`INSERT INTO trade_journal
			(user_id, trace_id, date, code, name, side, strategy_id, thesis, shares, entry_price,
			 exit_price, mfe, mae, pnl, hold_days, exit_reason, outcome, created_at)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			u.uid, e.TraceID, e.Date, e.Code, e.Name, e.Side, e.StrategyID, e.Thesis, e.Shares,
			e.EntryPrice, e.ExitPrice, e.MFE, e.MAE, e.PnL, e.HoldDays, e.ExitReason, e.Outcome,
			e.CreatedAt.Format(time.RFC3339))
		if err != nil {
			return err
		}
		e.ID, _ = res.LastInsertId()
	}
	return tx.Commit()
}

// ListJournal 返回最近交易日志。
func (u *UserStore) ListJournal(limit int) ([]model.JournalEntry, error) {
	if limit <= 0 || limit > 300 {
		limit = 100
	}
	rows, err := u.db.db.Query(`SELECT id, trace_id, date, code, name, side, strategy_id, thesis, shares,
		entry_price, exit_price, mfe, mae, pnl, hold_days, exit_reason, outcome, created_at
		FROM trade_journal WHERE user_id=? ORDER BY id DESC LIMIT ?`, u.uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.JournalEntry, 0, limit)
	for rows.Next() {
		var e model.JournalEntry
		var ts string
		if err := rows.Scan(&e.ID, &e.TraceID, &e.Date, &e.Code, &e.Name, &e.Side, &e.StrategyID,
			&e.Thesis, &e.Shares, &e.EntryPrice, &e.ExitPrice, &e.MFE, &e.MAE, &e.PnL,
			&e.HoldDays, &e.ExitReason, &e.Outcome, &ts); err != nil {
			continue
		}
		e.UserID = u.uid
		e.CreatedAt = mustParseTime(ts)
		out = append(out, e)
	}
	return out, rows.Err()
}

// JournalSummary 汇总已平仓交易的胜率与平均盈亏。
func (u *UserStore) JournalSummary() (map[string]any, error) {
	list, err := u.ListJournal(300)
	if err != nil {
		return nil, err
	}
	total := len(list)
	wins, losses := 0, 0
	sumPnL, sumWin, sumLoss := 0.0, 0.0, 0.0
	for _, e := range list {
		if e.Side != "sell" {
			continue
		}
		sumPnL += e.PnL
		switch {
		case e.PnL > 0:
			wins++
			sumWin += e.PnL
		case e.PnL < 0:
			losses++
			sumLoss += e.PnL
		}
	}
	out := map[string]any{
		"trades": total, "wins": wins, "losses": losses,
		"total_pnl": round2(sumPnL), "win_amount": round2(sumWin), "loss_amount": round2(sumLoss),
		"win_rate": 0.0, "avg_pnl": 0.0, "profit_factor": 0.0,
	}
	if wins+losses > 0 {
		out["win_rate"] = round2(float64(wins) / float64(wins+losses) * 100)
	}
	if total > 0 {
		out["avg_pnl"] = round2(sumPnL / float64(total))
	}
	if sumLoss < 0 {
		out["profit_factor"] = round2(sumWin / -sumLoss)
	}
	return out, nil
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
