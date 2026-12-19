package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"aiguling/pkg/model"
)

// LoadParamAIDecision 读取用户最近一次参数 AI 体检结果；无记录返回 (nil, nil)。
func (d *DB) LoadParamAIDecision(uid int64) (*model.ParamAIDecision, error) {
	var out model.ParamAIDecision
	var enabled int
	var reasons, changes, suggested, metrics string
	err := d.db.QueryRow(`SELECT user_id,enabled,last_analyzed_day,last_analyzed_at,status,source,model,
		summary,reasons_json,changes_json,suggested_json,metrics_json,current_version,applied_version,
		applied_at,updated_at FROM auto_param_ai WHERE user_id=?`, uid).Scan(
		&out.UserID, &enabled, &out.LastAnalyzedDay, &out.LastAnalyzedAt, &out.Status, &out.Source, &out.Model,
		&out.Summary, &reasons, &changes, &suggested, &metrics, &out.CurrentVersion, &out.AppliedVersion,
		&out.AppliedAt, &out.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out.Enabled = enabled != 0
	_ = json.Unmarshal([]byte(reasons), &out.Reasons)
	_ = json.Unmarshal([]byte(changes), &out.Changes)
	if out.Reasons == nil {
		out.Reasons = []string{}
	}
	if out.Changes == nil {
		out.Changes = []model.ParamAIChange{}
	}
	if suggested != "" && suggested != "{}" && suggested != "null" {
		var m model.Mandate
		if err := json.Unmarshal([]byte(suggested), &m); err == nil {
			out.Suggested = &m
		}
	}
	if metrics != "" && metrics != "{}" && metrics != "null" {
		_ = json.Unmarshal([]byte(metrics), &out.Metrics)
	}
	return &out, nil
}

// SaveParamAIDecision 保存（覆盖）用户参数 AI 体检结果。
func (d *DB) SaveParamAIDecision(dc *model.ParamAIDecision) error {
	if dc == nil {
		return fmt.Errorf("param ai decision is nil")
	}
	if dc.UserID <= 0 {
		return fmt.Errorf("invalid user id")
	}
	if dc.UpdatedAt == "" {
		dc.UpdatedAt = time.Now().Format(time.RFC3339)
	}
	enabled := 0
	if dc.Enabled {
		enabled = 1
	}
	reasons := mustJSON(dc.Reasons)
	if reasons == "" || reasons == "null" {
		reasons = "[]"
	}
	changes := mustJSON(dc.Changes)
	if changes == "" || changes == "null" {
		changes = "[]"
	}
	suggested := "{}"
	if dc.Suggested != nil {
		suggested = mustJSON(dc.Suggested)
	}
	metrics := "{}"
	if dc.Metrics != nil {
		metrics = mustJSON(dc.Metrics)
	}
	_, err := d.db.Exec(`INSERT INTO auto_param_ai(
		user_id,enabled,last_analyzed_day,last_analyzed_at,status,source,model,summary,reasons_json,
		changes_json,suggested_json,metrics_json,current_version,applied_version,applied_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET
		enabled=excluded.enabled,last_analyzed_day=excluded.last_analyzed_day,
		last_analyzed_at=excluded.last_analyzed_at,status=excluded.status,source=excluded.source,
		model=excluded.model,summary=excluded.summary,reasons_json=excluded.reasons_json,
		changes_json=excluded.changes_json,suggested_json=excluded.suggested_json,
		metrics_json=excluded.metrics_json,current_version=excluded.current_version,
		applied_version=excluded.applied_version,applied_at=excluded.applied_at,updated_at=excluded.updated_at`,
		dc.UserID, enabled, dc.LastAnalyzedDay, dc.LastAnalyzedAt, dc.Status, dc.Source, dc.Model,
		dc.Summary, reasons, changes, suggested, metrics, dc.CurrentVersion, dc.AppliedVersion,
		dc.AppliedAt, dc.UpdatedAt)
	return err
}

// DeleteParamAIDecision 删除用户参数 AI 体检记录（账号注销时调用）。
func (d *DB) DeleteParamAIDecision(uid int64) error {
	_, err := d.db.Exec(`DELETE FROM auto_param_ai WHERE user_id=?`, uid)
	return err
}
