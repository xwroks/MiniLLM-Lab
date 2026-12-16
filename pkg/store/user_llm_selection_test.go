package store

import (
	"path/filepath"
	"strings"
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

func TestMigrateV715MarksExistingOwnModelAsSelf(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user_llm_selection_migration.db")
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
	// 模拟升级前数据库：删除 v27 新增列，并保留已配置自接模型/未配置用户两种记录。
	if _, err := db.db.Exec(`ALTER TABLE user_llm DROP COLUMN selected_model_id`); err != nil {
		t.Fatalf("simulate old schema: %v", err)
	}
	if _, err := db.db.Exec(`UPDATE user_llm SET enabled=1,provider='anthropic',base_url='https://llm.example/v1',
		api_key_enc=?,model_deep='own-model',daily_budget=2 WHERE user_id=?`, db.EncryptSecret("secret"), own.ID); err != nil {
		t.Fatalf("seed own model: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen migrate: %v", err)
	}
	defer db2.Close()
	if got := db2.LoadUserLLM(own.ID); !strings.HasPrefix(got.SelectedModelID, "self:") {
		t.Fatalf("已配置自接模型的用户升级后应保持使用个人模型: %+v", got)
	}
	personal := db2.ListUserPersonalLLMs(own.ID)
	if len(personal) != 1 || personal[0].ModelDeep != "own-model" {
		t.Fatalf("旧版单模型应迁移为一条个人模型记录: %+v", personal)
	}
	if got := db2.LoadUserLLM(own.ID); got.SelectedModelID != model.UserPersonalLLMSelection(personal[0].ID) {
		t.Fatalf("旧版 self 选择应迁移为具体自建模型 id: %+v", got)
	}
	if got := db2.LoadUserLLM(empty.ID); got.SelectedModelID != "" {
		t.Fatalf("未配置用户不得被迁移成已选择模型: %+v", got)
	}
	// 后续显式切换不能被再次启动迁移覆盖。
	if err := db2.SetUserLLMSelection(own.ID, "platform-a"); err != nil {
		t.Fatalf("SetUserLLMSelection: %v", err)
	}
	if err := db2.Close(); err != nil {
		t.Fatalf("close2: %v", err)
	}
	db3, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen2: %v", err)
	}
	defer db3.Close()
	if got := db3.LoadUserLLM(own.ID); got.SelectedModelID != "platform-a" {
		t.Fatalf("重启迁移覆盖了用户显式选择: %+v", got)
	}
}
