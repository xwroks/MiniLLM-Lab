package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"aiguling/pkg/reasoning"
)

const reasoningEffortMigrationKey = "migration:reasoning_effort_v2"

// migrateReasoningEffortV2 将旧版通用三档（low/medium/high）按模型实际支持的档位一次性转换。
// 旧版 high 在所有识别模型中代表最高档，避免升级后 MiniMax/DeepSeek/GLM/GPT-5.2 被降档。
func (d *DB) migrateReasoningEffortV2() error {
	var marker string
	err := d.db.QueryRow(`SELECT value FROM meta WHERE key=?`, reasoningEffortMigrationKey).Scan(&marker)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	rows, err := d.db.Query(`SELECT user_id,COALESCE(provider,''),COALESCE(model_deep,''),COALESCE(reasoning_effort,''),COALESCE(models_json,'[]') FROM user_llm`)
	if err != nil {
		return err
	}
	type row struct {
		uid                         int64
		provider, modelDeep, effort string
		modelsJSON                  string
	}
	var list []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.uid, &r.provider, &r.modelDeep, &r.effort, &r.modelsJSON); err != nil {
			_ = rows.Close()
			return err
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	now := time.Now().Format(time.RFC3339)
	for _, r := range list {
		nextTop := reasoning.LegacyEffortToActual(r.provider, r.modelDeep, r.effort)
		models := parseStoredPersonalModels(r.modelsJSON)
		changed := nextTop != r.effort
		for i := range models {
			next := reasoning.LegacyEffortToActual(models[i].Provider, models[i].ModelDeep, models[i].ReasoningEffort)
			if next != models[i].ReasoningEffort {
				models[i].ReasoningEffort = next
				changed = true
			}
		}
		if !changed {
			continue
		}
		raw, _ := json.Marshal(models)
		if _, err := d.db.Exec(`UPDATE user_llm SET reasoning_effort=?,models_json=?,updated_at=? WHERE user_id=?`,
			nextTop, string(raw), now, r.uid); err != nil {
			return err
		}
	}
	_, err = d.db.Exec(`INSERT INTO meta(key,value,updated_at) VALUES(?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`,
		reasoningEffortMigrationKey, now, now)
	return err
}
