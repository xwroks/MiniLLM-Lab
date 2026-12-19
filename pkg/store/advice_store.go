package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"aiguling/pkg/model"
)

const adviceColumns = `id,user_id,date,code,name,action,shares,price,confidence,thesis,risks,invalidation,
	status,batch_id,source,priority,expires_at,evidence_json,impact_json,decided_at,executed_at,
	reject_reason,outcome_pct,outcome_status,created_at`

type adviceScanner interface{ Scan(dest ...any) error }

func scanAdvice(s adviceScanner) (*model.Advice, error) {
	var a model.Advice
	var expires, decided, executed sql.NullString
	var evidence, impact, created string
	if err := s.Scan(&a.ID, &a.UserID, &a.Date, &a.Code, &a.Name, &a.Action, &a.Shares, &a.Price,
		&a.Confidence, &a.Thesis, &a.Risks, &a.Invalidation, &a.Status, &a.BatchID, &a.Source,
		&a.Priority, &expires, &evidence, &impact, &decided, &executed, &a.RejectReason,
		&a.OutcomePct, &a.OutcomeState, &created); err != nil {
		return nil, err
	}
	a.ExpiresAt = mustParseTime(expires.String)
	a.DecidedAt = parseNullableTime(decided)
	a.ExecutedAt = parseNullableTime(executed)
	a.CreatedAt = mustParseTime(created)
	_ = json.Unmarshal([]byte(evidence), &a.Evidence)
	_ = json.Unmarshal([]byte(impact), &a.Impact)
	return &a, nil
}

// SaveAdvice 保存建议；未填有效期时默认 30 分钟。
func (d *DB) SaveAdvice(a *model.Advice) (int64, error) {
	if a.Date == "" {
		a.Date = time.Now().Format("2006-01-02")
	}
	if a.Status == "" {
		a.Status = "pending"
	}
	if a.Source == "" {
		a.Source = "intraday"
	}
	if a.ExpiresAt.IsZero() {
		a.ExpiresAt = time.Now().Add(30 * time.Minute)
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	ev, _ := json.Marshal(a.Evidence)
	im, _ := json.Marshal(a.Impact)
	res, err := d.db.Exec(`INSERT INTO decisions(kind,user_id,date,code,name,action,shares,price,confidence,
		thesis,risks,invalidation,status,batch_id,source,priority,expires_at,evidence_json,impact_json,
		decided_at,executed_at,reject_reason,outcome_pct,outcome_status,created_at)
		VALUES('advice',?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.UserID, a.Date, a.Code, a.Name, a.Action, a.Shares, a.Price, a.Confidence,
		a.Thesis, a.Risks, a.Invalidation, a.Status, a.BatchID, a.Source, a.Priority,
		a.ExpiresAt.Format(time.RFC3339), string(ev), string(im), nullTime(a.DecidedAt),
		nullTime(a.ExecutedAt), a.RejectReason, a.OutcomePct, a.OutcomeState,
		a.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// LoadAdvice 读取建议（status 为空表示全部）。
func (d *DB) LoadAdvice(uid int64, status string, limit int) []model.Advice {
	if limit <= 0 {
		limit = 50
	}
	q := `SELECT ` + adviceColumns + ` FROM decisions WHERE kind='advice' AND user_id=?`
	args := []any{uid}
	if status != "" {
		q += ` AND status=?`
		args = append(args, status)
	}
	q += ` ORDER BY id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []model.Advice
	for rows.Next() {
		a, err := scanAdvice(rows)
		if err != nil {
			continue
		}
		out = append(out, *a)
	}
	return out
}

// GetAdvice 读取单条。
func (d *DB) GetAdvice(uid, id int64) (*model.Advice, error) {
	row := d.db.QueryRow(`SELECT `+adviceColumns+` FROM decisions WHERE kind='advice' AND id=? AND user_id=?`, id, uid)
	return scanAdvice(row)
}

// SetAdviceStatus 更新状态。
func (d *DB) SetAdviceStatus(uid, id int64, status string) error {
	_, err := d.db.Exec(`UPDATE decisions SET status=?,decided_at=? WHERE kind='advice' AND id=? AND user_id=?`,
		status, time.Now().Format(time.RFC3339), id, uid)
	return err
}

// SetAdviceDecision 更新状态并记录原因/决策时间。
func (d *DB) SetAdviceDecision(uid, id int64, status, reason string) error {
	_, err := d.db.Exec(`UPDATE decisions SET status=?,reject_reason=?,decided_at=? WHERE kind='advice' AND id=? AND user_id=?`,
		status, reason, time.Now().Format(time.RFC3339), id, uid)
	return err
}

// MarkAdviceExecuted 标记建议已成交。
func (d *DB) MarkAdviceExecuted(uid, id int64) error {
	now := time.Now().Format(time.RFC3339)
	_, err := d.db.Exec(`UPDATE decisions SET status='accepted',executed_at=?,decided_at=? WHERE kind='advice' AND id=? AND user_id=?`,
		now, now, id, uid)
	return err
}

// ExpireAdviceBefore 过期到期的 pending 建议。
func (d *DB) ExpireAdviceBefore(uid int64, now time.Time) error {
	_, err := d.db.Exec(`UPDATE decisions SET status='expired',decided_at=?
		WHERE kind='advice' AND user_id=? AND status='pending' AND expires_at IS NOT NULL AND expires_at!=''
		AND expires_at<=?`, now.Format(time.RFC3339), uid, now.Format(time.RFC3339))
	return err
}

// ExpireAdvice 兼容旧调用：过期全部 pending。
func (d *DB) ExpireAdvice(uid int64) {
	_, _ = d.db.Exec(`UPDATE decisions SET status='expired',decided_at=? WHERE kind='advice' AND user_id=? AND status='pending'`,
		time.Now().Format(time.RFC3339), uid)
}

// CountPendingAdvice 判断同标的同方向是否已有待处理建议，用于去重。
func (d *DB) CountPendingAdvice(uid int64, code, action string) int {
	var n int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM decisions WHERE kind='advice' AND user_id=? AND status='pending' AND code=? AND action=?`,
		uid, code, action).Scan(&n)
	return n
}

// AdviceStats 建议统计。
func (d *DB) AdviceStats(uid int64) map[string]any {
	out := map[string]any{"total": 0, "pending": 0, "accepted": 0, "rejected": 0, "expired": 0,
		"today": 0, "accept_rate": 0.0, "hit_rate": 0.0, "avg_outcome": 0.0}
	rows, err := d.db.Query(`SELECT status,COUNT(1) FROM decisions WHERE kind='advice' AND user_id=? GROUP BY status`, uid)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var s string
			var n int
			if rows.Scan(&s, &n) == nil {
				out[s] = n
				out["total"] = out["total"].(int) + n
			}
		}
	}
	var accepted, wins int
	var avg sql.NullFloat64
	_ = d.db.QueryRow(`SELECT COUNT(1),COALESCE(SUM(CASE WHEN outcome_pct>0 THEN 1 ELSE 0 END),0),AVG(outcome_pct)
		FROM decisions WHERE kind='advice' AND user_id=? AND status='accepted' AND outcome_status!=''`, uid).
		Scan(&accepted, &wins, &avg)
	if accepted > 0 {
		out["hit_rate"] = float64(wins) / float64(accepted)
	}
	if avg.Valid {
		out["avg_outcome"] = avg.Float64
	}
	var rejected int
	if v, ok := out["rejected"].(int); ok {
		rejected = v
	}
	if accepted+rejected > 0 {
		out["accept_rate"] = float64(accepted) / float64(accepted+rejected)
	}
	var today int
	_ = d.db.QueryRow(`SELECT COUNT(1) FROM decisions WHERE kind='advice' AND user_id=? AND date=?`, uid, time.Now().Format("2006-01-02")).Scan(&today)
	out["today"] = today
	return out
}
