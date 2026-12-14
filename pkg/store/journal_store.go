package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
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

// SaveRiskProfile 新增一个参数版本；同一版本号不可重复。
func (d *DB) SaveRiskProfile(p *model.RiskProfile) error {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	if p.ParamsJSON == "" {
		p.ParamsJSON = "{}"
	}
	if !json.Valid([]byte(p.ParamsJSON)) {
		return fmt.Errorf("参数不是合法 JSON")
	}
	_, err := d.db.Exec(`INSERT INTO risk_profiles(version,name,params_json,active,note,created_at)
		VALUES(?,?,?,?,?,?)`, p.Version, p.Name, p.ParamsJSON, boolInt(p.Active), p.Note,
		p.CreatedAt.Format(time.RFC3339))
	return err
}

// RiskProfiles 返回全部参数版本（新版本在前）。
func (d *DB) RiskProfiles() ([]model.RiskProfile, error) {
	rows, err := d.db.Query(`SELECT id, version, name, params_json, active, note, created_at
		FROM risk_profiles ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.RiskProfile
	for rows.Next() {
		var p model.RiskProfile
		var active int
		var ts string
		if err := rows.Scan(&p.ID, &p.Version, &p.Name, &p.ParamsJSON, &active, &p.Note, &ts); err != nil {
			continue
		}
		p.Active = active == 1
		p.CreatedAt = mustParseTime(ts)
		out = append(out, p)
	}
	return out, rows.Err()
}

// ActiveRiskProfileParams 返回当前生效版本的参数 JSON；没有生效版本时返回空串。
func (d *DB) ActiveRiskProfileParams() (string, error) {
	var raw string
	err := d.db.QueryRow(`SELECT params_json FROM risk_profiles WHERE active=1 ORDER BY id DESC LIMIT 1`).Scan(&raw)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return raw, err
}

// ActivateRiskProfile 在一个事务里切换唯一生效版本。
func (d *DB) ActivateRiskProfile(version string) error {
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE risk_profiles SET active=0 WHERE active=1`); err != nil {
		return err
	}
	res, err := tx.Exec(`UPDATE risk_profiles SET active=1 WHERE version=?`, version)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("参数版本不存在: %s", version)
	}
	return tx.Commit()
}
