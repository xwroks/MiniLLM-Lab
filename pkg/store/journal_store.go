package store

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"aiguling/pkg/model"
)

// AppendJournal 批量写入交易日志（存放在 read_models 的 trade_journal 作用域，按用户前缀隔离）。
func (u *UserStore) AppendJournal(entries []model.JournalEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := u.db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	prefix := fmt.Sprintf("%d|", u.uid)
	for i := range entries {
		e := &entries[i]
		if e.CreatedAt.IsZero() {
			e.CreatedAt = time.Now()
		}
		e.UserID = u.uid
		raw, _ := json.Marshal(e)
		refKey := fmt.Sprintf("%s%d-%d", prefix, time.Now().UnixNano(), i)
		if _, err := tx.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at)
			VALUES('read.trade_journal',0,?,?,'',?,?,?)
			ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
			e.Date, refKey, string(raw), e.CreatedAt.Format(time.RFC3339), e.CreatedAt.Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListJournal 返回最近交易日志。
func (u *UserStore) ListJournal(limit int) ([]model.JournalEntry, error) {
	if limit <= 0 || limit > 300 {
		limit = 100
	}
	prefix := fmt.Sprintf("%d|", u.uid)
	rows, err := u.db.db.Query(`SELECT ref_key,data_json FROM app_state WHERE namespace='read.trade_journal' AND owner_id=0 AND ref_key LIKE ? ORDER BY updated_at DESC LIMIT ?`, prefix+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.JournalEntry, 0, limit)
	for rows.Next() {
		var refKey, raw string
		if rows.Scan(&refKey, &raw) != nil {
			continue
		}
		var e model.JournalEntry
		if json.Unmarshal([]byte(raw), &e) != nil {
			continue
		}
		e.UserID = u.uid
		if e.CreatedAt.IsZero() && strings.Contains(refKey, "|") {
			e.CreatedAt = time.Now()
		}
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