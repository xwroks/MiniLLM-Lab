package store

import (
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"encoding/json"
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
	rows, err := d.db.Query(`SELECT total_assets FROM ledger WHERE user_id=? AND rank>0 ORDER BY date DESC LIMIT ?`, userID, n)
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

type entitlementData struct {
	Status     string `json:"status"`
	Source     string `json:"source"`
	ValidFrom  string `json:"valid_from"`
	ValidUntil string `json:"valid_until"`
	Reason     string `json:"reason"`
	Evidence   string `json:"evidence"`
	GrantedBy  int64  `json:"granted_by"`
}

func (d *DB) loadEntitlement(userID int64, capability string) (*model.Entitlement, error) {
	var raw, created, updated string
	err := d.db.QueryRow(`SELECT data_json,created_at,updated_at FROM app_state WHERE namespace='entitlement' AND owner_id=? AND bucket_date='1000-01-01' AND ref_key=? AND item_key=''`, userID, capability).Scan(&raw, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var v entitlementData
	_ = json.Unmarshal([]byte(raw), &v)
	return &model.Entitlement{UserID: userID, Capability: capability, Status: v.Status, Source: v.Source,
		ValidFrom: v.ValidFrom, ValidUntil: v.ValidUntil, Reason: v.Reason, Evidence: v.Evidence,
		GrantedBy: v.GrantedBy, CreatedAt: created, UpdatedAt: updated}, nil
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
	raw, _ := json.Marshal(entitlementData{Status: e.Status, Source: e.Source, ValidFrom: e.ValidFrom,
		ValidUntil: e.ValidUntil, Reason: e.Reason, Evidence: e.Evidence, GrantedBy: e.GrantedBy})
	_, err = d.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('entitlement',?,'1000-01-01',?,'',?,?,?)
		ON CONFLICT(namespace,owner_id,bucket_date,ref_key,item_key) DO UPDATE SET data_json=excluded.data_json,updated_at=excluded.updated_at`,
		e.UserID, e.Capability, string(raw), e.CreatedAt, e.UpdatedAt)
	return before, err
}

type eligibilityEventData struct {
	Capability   string `json:"capability"`
	BeforeStatus string `json:"before_status"`
	AfterStatus  string `json:"after_status"`
	Reason       string `json:"reason"`
	Operator     string `json:"operator"`
	SnapshotJSON string `json:"snapshot_json"`
}

// AppendEligibilityEvent 写资格审计流水。
func (d *DB) AppendEligibilityEvent(ev model.EligibilityEvent) error {
	if strings.TrimSpace(ev.CreatedAt) == "" {
		ev.CreatedAt = nowText()
	}
	raw, _ := json.Marshal(eligibilityEventData{Capability: ev.Capability, BeforeStatus: ev.BeforeStatus,
		AfterStatus: ev.AfterStatus, Reason: ev.Reason, Operator: ev.Operator, SnapshotJSON: ev.SnapshotJSON})
	_, err := d.db.Exec(`INSERT INTO events(namespace,kind,user_id,category,status,detail,payload_json,created_at,updated_at)
		VALUES('system','eligibility',?,?,?,?,?,?,?)`,
		ev.UserID, ev.Capability, ev.Action, ev.AfterStatus, ev.Reason, string(raw), ev.CreatedAt)
	return err
}

func (d *DB) queryEligibilityEvents(query string, args ...any) ([]model.EligibilityEvent, error) {
	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.EligibilityEvent
	for rows.Next() {
		var id, userID int64
		var action, after, reason, created, raw string
		if rows.Scan(&id, &userID, &action, &after, &reason, &raw, &created) != nil {
			continue
		}
		var v eligibilityEventData
		_ = json.Unmarshal([]byte(raw), &v)
		out = append(out, model.EligibilityEvent{ID: id, UserID: userID, Capability: v.Capability, Action: action,
			BeforeStatus: v.BeforeStatus, AfterStatus: v.AfterStatus, Reason: v.Reason, Operator: v.Operator,
			SnapshotJSON: v.SnapshotJSON, CreatedAt: created})
	}
	return out, rows.Err()
}

// EligibilityEvents 读取用户资格流水。
func (d *DB) EligibilityEvents(userID int64, limit int) ([]model.EligibilityEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	return d.queryEligibilityEvents(`SELECT id,user_id,category AS action,status,detail,payload_json AS data_json,created_at
		FROM events WHERE namespace='system' AND kind='eligibility' AND user_id=? ORDER BY id DESC LIMIT ?`, userID, limit)
}

// EligibilityEventsGlobal 管理端全局资格流水。
func (d *DB) EligibilityEventsGlobal(limit int) ([]model.EligibilityEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	return d.queryEligibilityEvents(`SELECT id,user_id,category AS action,status,detail,payload_json AS data_json,created_at
		FROM events WHERE namespace='system' AND kind='eligibility' ORDER BY id DESC LIMIT ?`, limit)
}

// EligibilityFingerprint 计算用户资格指纹，用于前端提示资格是否变更。
func EligibilityFingerprint(userID int64, parts ...string) string {
	h := sha1.Sum([]byte(fmt.Sprintf("%d|%s", userID, strings.Join(parts, "|"))))
	return hex.EncodeToString(h[:])[:12]
}
