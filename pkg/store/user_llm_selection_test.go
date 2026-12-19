package store

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
)

func TestUserLLMSelectionRoundTripAndOnlyUpdatesPreference(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "user_llm_selection.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	u, err := db.CreateUser("llm_select_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if err := db.SaveUserLLM(modelUserLLM(u.ID, "anthropic", "https://llm.example/v1", "saved-key", "m1", 2.5, true)); err != nil {
		t.Fatalf("SaveUserLLM: %v", err)
	}
	if err := db.SetUserLLMSelection(u.ID, "model-a"); err != nil {
		t.Fatalf("SetUserLLMSelection: %v", err)
	}
	got := db.LoadUserLLM(u.ID)
	if got.SelectedModelID != "model-a" || !got.Enabled || got.Provider != "anthropic" ||
		got.BaseURL != "https://llm.example/v1" || got.ModelDeep != "m1" ||
		got.DailyBudget != 2.5 || !got.WebSearch || !got.HasKey || got.APIKey != "saved-key" {
		t.Fatalf("切换模型选择不应改动个人模型配置: %+v", got)
	}
	if err := db.SetUserLLMSelection(u.ID, ""); err != nil {
		t.Fatalf("clear selection: %v", err)
	}
	if got := db.LoadUserLLM(u.ID); got.SelectedModelID != "" {
		t.Fatalf("清空选择失败: %q", got.SelectedModelID)
	}
}

func TestPersonalModelSelectionPersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user_llm_selection_persist.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	own, err := db.CreateUser("llm_own_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser own: %v", err)
	}
	empty, err := db.CreateUser("llm_empty_member", "h", "s", "会员", "a2", "member")
	if err != nil {
		t.Fatalf("CreateUser empty: %v", err)
	}
	if _, err := db.SaveUserPersonalLLM(own.ID, model.UserPersonalLLM{
		Name: "我的模型", Provider: "anthropic", BaseURL: "https://llm.example/v1",
		APIKey: "secret", ModelDeep: "own-model",
	}); err != nil {
		t.Fatalf("SaveUserPersonalLLM: %v", err)
	}
	personal := db.ListUserPersonalLLMs(own.ID)
	if len(personal) != 1 || personal[0].ModelDeep != "own-model" {
		t.Fatalf("个人模型未写入 models_json: %+v", personal)
	}
	if err := db.SetUserLLMSelection(own.ID, model.UserPersonalLLMSelection(personal[0].ID)); err != nil {
		t.Fatalf("select personal: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	got := db2.LoadUserLLM(own.ID)
	if got.SelectedModelID != model.UserPersonalLLMSelection(personal[0].ID) {
		t.Fatalf("重开后个人模型选择丢失: %+v", got)
	}
	if p2 := db2.ListUserPersonalLLMs(own.ID); len(p2) != 1 || p2[0].ModelDeep != "own-model" {
		t.Fatalf("重开后个人模型丢失: %+v", p2)
	}
	if got := db2.LoadUserLLM(empty.ID); got.SelectedModelID != "" {
		t.Fatalf("未配置用户不得被迁移成已选择模型: %+v", got)
	}
}
