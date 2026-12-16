package store

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
)

func TestUserPersonalLLMMultipleCRUDAndSelection(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "personal_llm.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	u, err := db.CreateUser("multi_llm_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	other, err := db.CreateUser("multi_llm_other", "h", "s", "会员", "a2", "member")
	if err != nil {
		t.Fatalf("CreateUser other: %v", err)
	}
	id1, err := db.SaveUserPersonalLLM(u.ID, model.UserPersonalLLM{
		Name: "模型一", Provider: "openai-compat", BaseURL: "https://llm.example/v1",
		APIKey: "key-1", ModelDeep: "deep-1", DailyBudget: 2, Enabled: true,
	})
	if err != nil {
		t.Fatalf("save personal 1: %v", err)
	}
	id2, err := db.SaveUserPersonalLLM(u.ID, model.UserPersonalLLM{
		Name: "模型二", Provider: "anthropic", BaseURL: "https://llm.example/v2",
		APIKey: "key-2", ModelDeep: "deep-2", DailyBudget: 3, WebSearch: true, Enabled: true,
	})
	if err != nil {
		t.Fatalf("save personal 2: %v", err)
	}
	models := db.ListUserPersonalLLMs(u.ID)
	if len(models) != 2 || models[0].ID != id1 || models[1].ID != id2 {
		t.Fatalf("应保存两个模型: %+v", models)
	}
	if models[1].APIKey != "key-2" || !models[1].HasKey || !models[1].WebSearch {
		t.Fatalf("模型字段读取错误: %+v", models[1])
	}
	if _, ok := db.GetUserPersonalLLM(other.ID, id1); ok {
		t.Fatal("不得读取其他会员的模型")
	}
	if _, err := db.SaveUserPersonalLLM(other.ID, model.UserPersonalLLM{ID: id1, Name: "越权"}); err == nil {
		t.Fatal("不得更新其他会员的模型")
	}
	if err := db.SetUserLLMSelection(u.ID, model.UserPersonalLLMSelection(id2)); err != nil {
		t.Fatalf("SetUserLLMSelection: %v", err)
	}
	active := db.LoadUserLLMForSelection(u.ID)
	if active.PersonalModelID != model.UserPersonalLLMSelection(id2) || active.PersonalModelName != "模型二" ||
		active.Provider != "anthropic" || active.APIKey != "key-2" || !active.WebSearch {
		t.Fatalf("当前选择未解析到第二个模型: %+v", active)
	}
	if legacy := db.LoadUserLLM(u.ID); !legacy.Enabled || legacy.Provider != "anthropic" || legacy.APIKey != "key-2" {
		t.Fatalf("当前选中的自建模型应同步到旧 user_llm 以兼容管理端统计: %+v", legacy)
	}
	// 编辑模型时留空 Key 必须保留旧 Key。
	if _, err := db.SaveUserPersonalLLM(u.ID, model.UserPersonalLLM{
		ID: id2, Name: "模型二改", Provider: "anthropic", BaseURL: "https://llm.example/v3",
		ModelDeep: "deep-2b", DailyBudget: 4, WebSearch: false, Enabled: true,
	}); err != nil {
		t.Fatalf("update personal: %v", err)
	}
	got, _ := db.GetUserPersonalLLM(u.ID, id2)
	if got.APIKey != "key-2" || got.Name != "模型二改" || got.BaseURL != "https://llm.example/v3" {
		t.Fatalf("编辑后 Key 未保留或字段错误: %+v", got)
	}
	// 删除当前模型后选择重置为平台默认，剩余模型仍保留。
	if err := db.DeleteUserPersonalLLM(u.ID, id2); err != nil {
		t.Fatalf("delete personal: %v", err)
	}
	if got := db.LoadUserLLM(u.ID); got.SelectedModelID != "" {
		t.Fatalf("删除当前模型后选择应清空: %+v", got)
	}
	if got := db.ListUserPersonalLLMs(u.ID); len(got) != 1 || got[0].ID != id1 {
		t.Fatalf("删除后剩余模型错误: %+v", got)
	}
}
