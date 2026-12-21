package store

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestMigrateReasoningEffortV2(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "reasoning.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	models := []storedPersonalLLM{
		{ID: 1, Name: "mm", Provider: "anthropic", ModelDeep: "MiniMax-M4", ReasoningEffort: "high"},
		{ID: 2, Name: "claude", Provider: "anthropic", ModelDeep: "claude-sonnet-4-5", ReasoningEffort: "high"},
		{ID: 3, Name: "ds", Provider: "openai-compat", ModelDeep: "deepseek-v4-pro", ReasoningEffort: "medium"},
	}
	raw, _ := json.Marshal(models)
	if _, err := db.db.Exec(`INSERT INTO user_llm(user_id,provider,model_deep,reasoning_effort,models_json,updated_at) VALUES(?,?,?,?,?,?)`,
		int64(9), "anthropic", "MiniMax-M4", "high", string(raw), "2026-01-01T00:00:00+08:00"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`DELETE FROM meta WHERE key=?`, reasoningEffortMigrationKey); err != nil {
		t.Fatal(err)
	}
	if err := db.migrateReasoningEffortV2(); err != nil {
		t.Fatal(err)
	}
	ul := db.LoadUserLLMForSelection(9)
	if ul.ReasoningEffort != "max" {
		t.Fatalf("MiniMax 旧 high 应迁移为 max，实际 %q", ul.ReasoningEffort)
	}
	got := db.ListUserPersonalLLMs(9)
	if len(got) != 3 || got[0].ReasoningEffort != "max" || got[1].ReasoningEffort != "high" || got[2].ReasoningEffort != "high" {
		t.Fatalf("个人模型推理强度迁移不符: %+v", got)
	}
	// 已迁移的新值（MiniMax 显式 high）再次打开数据库不能被旧映射改成 max。
	if _, err := db.db.Exec(`UPDATE user_llm SET reasoning_effort='high',models_json=? WHERE user_id=9`, `[{"id":1,"provider":"anthropic","model_deep":"MiniMax-M4","reasoning_effort":"high"}]`); err != nil {
		t.Fatal(err)
	}
	if err := db.migrateReasoningEffortV2(); err != nil {
		t.Fatal(err)
	}
	if again := db.ListUserPersonalLLMs(9); len(again) != 1 || again[0].ReasoningEffort != "high" {
		t.Fatalf("迁移标记应保证新值不被重复改写: %+v", again)
	}
}
