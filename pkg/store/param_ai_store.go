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
	var raw string
	err := d.db.QueryRow(`SELECT param_ai_json FROM auto_state WHERE user_id=?`, uid).Scan(&raw)
	if err == sql.ErrNoRows || raw == "" || raw == "{}" || raw == "null" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out model.ParamAIDecision
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	if out.UserID == 0 {
		out.UserID = uid
	}
	if out.Reasons == nil {
		out.Reasons = []string{}
	}
	if out.Changes == nil {
		out.Changes = []model.ParamAIChange{}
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
	raw := mustJSON(dc)
	if raw == "" || raw == "null" {
		raw = "{}"
	}
	_, err := d.db.Exec(`INSERT INTO auto_state(user_id,param_ai_json,updated_at) VALUES(?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET param_ai_json=excluded.param_ai_json,updated_at=excluded.updated_at`,
		dc.UserID, raw, dc.UpdatedAt)
	return err
}

// DeleteParamAIDecision 清除用户参数 AI 体检记录（账号注销时调用）。
func (d *DB) DeleteParamAIDecision(uid int64) error {
	_, err := d.db.Exec(`UPDATE auto_state SET param_ai_json='{}' WHERE user_id=?`, uid)
	return err
}