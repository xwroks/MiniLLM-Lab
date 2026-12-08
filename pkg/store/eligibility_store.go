package store

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"aiguling/pkg/model"
)

const eligibilityPolicyKey = "eligibility_policy"

// RawEligibilityPolicy 返回管理员保存的策略原文；为空表示使用代码默认值。
func (d *DB) RawEligibilityPolicy() string {
	return d.metaValue(eligibilityPolicyKey, "")
}

// SaveEligibilityPolicy 保存资格策略原文。
func (d *DB) SaveEligibilityPolicy(raw string) error {
	return d.setMetaValue(eligibilityPolicyKey, raw)
}

// UserEligibilityMeta 返回用户的交易起始时间、风险测评版本与测评时间。
func (d *DB) UserEligibilityMeta(userID int64) (tradeStartedAt, quizVersion, quizAt string, err error) {
	err = d.db.QueryRow(`SELECT COALESCE(trade_started_at,''),COALESCE(risk_quiz_version,''),COALESCE(risk_quiz_at,'')
		FROM users WHERE id=?`, userID).Scan(&tradeStartedAt, &quizVersion, &quizAt)
	if err == sql.ErrNoRows {
		return "", "", "", nil
	}
	return
}

// SetRiskQuiz 记录用户风险测评版本；风控确认统一使用当前策略版本号。
func (d *DB) SetRiskQuiz(userID int64, version string) error {
	_, err := d.db.Exec(`UPDATE users SET risk_quiz_version=?, risk_quiz_at=? WHERE id=?`,
		version, nowText(), userID)
	return err
}

// EnsureTradeStarted 保证交易起始时间只写一次。
func (d *DB) EnsureTradeStarted(userID int64, at time.Time) error {
	if at.IsZero() {
		at = time.Now()
	}
	_, err := d.db.Exec(`UPDATE users SET trade_started_at=? WHERE id=? AND COALESCE(trade_started_at,'')=''`,
		at.Format(time.RFC3339), userID)
	return err
}

// AvgEquityDays 返回最近 n 个有记录的日终权益均值；没有记录时返回 0。
func (d *DB) AvgEquityDays(userID int64, n int) (float64, int) {
	if n <= 0 {
		n = 20
	}
	rows, err := d.db.Query(`SELECT equity FROM daily_rankings WHERE user_id=? ORDER BY date DESC LIMIT ?`, userID, n)
	if err != nil {
		return 0, 0
	}
	defer rows.Close()
	var sum float64
	var cnt int
	for rows.Next() {
		var v float64
		if rows.Scan(&v) == nil && v > 0 {
			sum += v
			cnt++
		}
	}
	if cnt == 0 {
		return 0, 0
	}
	return sum / float64(cnt), cnt
}

// EarliestTradeTime 用户首笔成交时间；没成交返回零值。
func (d *DB) EarliestTradeTime(userID int64) (time.Time, error) {
	var raw string
	err := d.db.QueryRow(`SELECT COALESCE(MIN(time),'') FROM trades WHERE user_id=?`, userID).Scan(&raw)
	if err == sql.ErrNoRows || strings.TrimSpace(raw) == "" {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		if t, e := time.ParseInLocation(layout, raw, time.Local); e == nil {
			return t, nil
		}
	}
	return time.Time{}, nil
}

func (d *DB) loadEntitlement(userID int64, capability string) (*model.Entitlement, error) {
	var e model.Entitlement
	err := d.db.QueryRow(`SELECT user_id,capability,status,source,COALESCE(valid_from,''),COALESCE(valid_until,''),
		COALESCE(reason,''),COALESCE(evidence,''),granted_by,created_at,updated_at
		FROM user_entitlements WHERE user_id=? AND capability=?`, userID, capability).Scan(
		&e.UserID, &e.Capability, &e.Status, &e.Source, &e.ValidFrom, &e.ValidUntil,
		&e.Reason, &e.Evidence, &e.GrantedBy, &e.CreatedAt, &e.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// Entitlement 读取单项资格。
func (d *DB) Entitlement(userID int64, capability string) (*model.Entitlement, error) {
	return d.loadEntitlement(userID, capability)
}

// UpsertEntitlement 写入资格并返回变更前状态。
func (d *DB) UpsertEntitlement(e model.Entitlement) (before string, err error) {
	old, err := d.loadEntitlement(e.UserID, e.Capability)
	if err != nil {
		return "", err
	}
	if old != nil {
		before = old.Status
	}
	now := nowText()
	if strings.TrimSpace(e.CreatedAt) == "" {
		if old != nil {
			e.CreatedAt = old.CreatedAt
		} else {
			e.CreatedAt = now
		}
	}
	e.UpdatedAt = now
	_, err = d.db.Exec(`INSERT INTO user_entitlements
		(user_id,capability,status,source,valid_from,valid_until,reason,evidence,granted_by,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id,capability) DO UPDATE SET status=excluded.status,source=excluded.source,
		valid_from=excluded.valid_from,valid_until=excluded.valid_until,reason=excluded.reason,
		evidence=excluded.evidence,granted_by=excluded.granted_by,updated_at=excluded.updated_at`,
		e.UserID, e.Capability, e.Status, e.Source, e.ValidFrom, e.ValidUntil, e.Reason, e.Evidence,
		e.GrantedBy, e.CreatedAt, e.UpdatedAt)
	return before, err
}

// AppendEligibilityEvent 写资格审计流水。
func (d *DB) AppendEligibilityEvent(ev model.EligibilityEvent) error {
	if strings.TrimSpace(ev.CreatedAt) == "" {
		ev.CreatedAt = nowText()
	}
	_, err := d.db.Exec(`INSERT INTO eligibility_events
		(user_id,capability,action,before_status,after_status,reason,operator,snapshot_json,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`,
		ev.UserID, ev.Capability, ev.Action, ev.BeforeStatus, ev.AfterStatus, ev.Reason,
		ev.Operator, ev.SnapshotJSON, ev.CreatedAt)
	return err
}

// EligibilityEvents 读取用户资格流水。
func (d *DB) EligibilityEvents(userID int64, limit int) ([]model.EligibilityEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := d.db.Query(`SELECT id,user_id,capability,action,COALESCE(before_status,''),COALESCE(after_status,''),
		COALESCE(reason,''),COALESCE(operator,''),COALESCE(snapshot_json,''),created_at
		FROM eligibility_events WHERE user_id=? ORDER BY id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.EligibilityEvent
	for rows.Next() {
		var e model.EligibilityEvent
		if rows.Scan(&e.ID, &e.UserID, &e.Capability, &e.Action, &e.BeforeStatus, &e.AfterStatus,
			&e.Reason, &e.Operator, &e.SnapshotJSON, &e.CreatedAt) == nil {
			out = append(out, e)
		}
	}
	return out, rows.Err()
}

// EligibilityEventsGlobal 管理端全局资格流水。
func (d *DB) EligibilityEventsGlobal(limit int) ([]model.EligibilityEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := d.db.Query(`SELECT id,user_id,capability,action,COALESCE(before_status,''),COALESCE(after_status,''),
		COALESCE(reason,''),COALESCE(operator,''),COALESCE(snapshot_json,''),created_at
		FROM eligibility_events ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.EligibilityEvent
	for rows.Next() {
		var e model.EligibilityEvent
		if rows.Scan(&e.ID, &e.UserID, &e.Capability, &e.Action, &e.BeforeStatus, &e.AfterStatus,
			&e.Reason, &e.Operator, &e.SnapshotJSON, &e.CreatedAt) == nil {
			out = append(out, e)
		}
	}
	return out, rows.Err()
}

// EligibilityFingerprint 计算用户资格指纹，用于前端提示资格是否变更。
func EligibilityFingerprint(userID int64, parts ...string) string {
	h := sha1.Sum([]byte(fmt.Sprintf("%d|%s", userID, strings.Join(parts, "|"))))
	return hex.EncodeToString(h[:])[:12]
}
