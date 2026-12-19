package store

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
)

func modelUserLLM(uid int64, provider, baseURL, apiKey, modelDeep string, budget float64, webSearch bool) model.UserLLM {
	return model.UserLLM{
		UserID: uid, Enabled: true, Provider: provider, BaseURL: baseURL, APIKey: apiKey,
		ModelDeep: modelDeep, DailyBudget: budget, Mode: "advise", WebSearch: webSearch,
	}
}

func TestNewAccountHasNoDefaultLLMConfig(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "user_llm_defaults.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	u, err := db.CreateUser("llm_defaults_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	got := db.LoadUserLLM(u.ID)
	if got.Enabled || got.Provider != "" || got.BaseURL != "" || got.ModelDeep != "" ||
		got.DailyBudget != 0 || got.WebSearch || got.HasKey || got.APIKey != "" {
		t.Fatalf("新用户不得带任何默认模型配置: %+v", got)
	}
}

func TestLegacyDefaultLLMConfigClearedOnlyWhenUnconfigured(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user_llm_legacy.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	u, err := db.CreateUser("llm_legacy_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	// 模拟旧版本注册时写入的默认值。
	if _, err := db.db.Exec(`UPDATE user_llm SET provider='openai-compat', daily_budget=1, web_search=1 WHERE user_id=?`, u.ID); err != nil {
		t.Fatalf("seed legacy default: %v", err)
	}
	if err := db.migrateV714NoLLMDefaults(); err != nil {
		t.Fatalf("cleanup legacy defaults: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	got := db2.LoadUserLLM(u.ID)
	if got.Provider != "" || got.DailyBudget != 0 || got.WebSearch {
		t.Fatalf("旧默认值应在启动迁移中清除: %+v", got)
	}

	// 已有真实保存内容的用户配置不得被迁移误清。
	v, err := db2.CreateUser("llm_configured_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser configured: %v", err)
	}
	if err := db2.SaveUserLLM(modelUserLLM(v.ID, "anthropic", "https://llm.example/v1", "saved", "m1", 2.5, true)); err != nil {
		t.Fatalf("SaveUserLLM: %v", err)
	}
	if err := db2.Close(); err != nil {
		t.Fatalf("close2: %v", err)
	}
	db3, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen2: %v", err)
	}
	defer db3.Close()
	saved := db3.LoadUserLLM(v.ID)
	if saved.Provider != "anthropic" || saved.BaseURL != "https://llm.example/v1" || saved.ModelDeep != "m1" ||
		saved.DailyBudget != 2.5 || !saved.WebSearch || !saved.HasKey || saved.APIKey != "saved" {
		t.Fatalf("已保存的用户模型配置被迁移破坏: %+v", saved)
	}
}
