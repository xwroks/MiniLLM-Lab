package engine

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/store"
)

func TestManagerResolvesUserSelectedPlatformModelAndReloads(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "manager_llm.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	u, err := db.CreateUser("manager_llm_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	cfg := config.DefaultConfig()
	cfg.LLM = config.LLMConfig{
		Enabled: true, TimeoutSec: 30, DailyBudgetUSD: 5, Priority: "llm_first",
		MaxToolRounds: 3, DefaultModelID: "model-a",
		Models: []config.LLMModelConfig{
			{ID: "model-a", Name: "模型 A", Provider: "openai-compat", BaseURL: "https://a.example/v1", APIKey: "ka", ModelDeep: "ma", Enabled: true, UserSelectable: true},
			{ID: "model-b", Name: "模型 B", Provider: "anthropic", BaseURL: "https://b.example/v1", APIKey: "kb", ModelDeep: "mb", Enabled: true, UserSelectable: true},
		},
	}
	m := New(cfg, gateway.New(), db)
	if err := db.SetUserLLMSelection(u.ID, "model-b"); err != nil {
		t.Fatalf("SetUserLLMSelection: %v", err)
	}
	l := m.For(u.ID)
	if l.LLMClient() == nil || l.LLMClient().Model != "mb" {
		t.Fatalf("未按用户选择解析模型: %+v", l.LLMClient())
	}

	if err := db.SetUserLLMSelection(u.ID, "model-a"); err != nil {
		t.Fatalf("SetUserLLMSelection: %v", err)
	}
	m.Reload(u.ID)
	l = m.For(u.ID)
	if l.LLMClient() == nil || l.LLMClient().Model != "ma" {
		t.Fatalf("Reload 后未按新选择解析模型: %+v", l.LLMClient())
	}

	// 管理员禁用用户所选模型：下次热更新回退默认模型。
	cfg.LLM.Models[1].Enabled = false
	m.SetConfig(cfg)
	l = m.For(u.ID)
	if l.LLMClient() == nil || l.LLMClient().Model != "ma" {
		t.Fatalf("所选模型被禁用后应回退默认: %+v", l.LLMClient())
	}

	// 管理员关闭平台总开关：无自接模型时应降级规则引擎。
	cfg.LLM.Enabled = false
	m.SetConfig(cfg)
	l = m.For(u.ID)
	if l.LLMClient() != nil {
		t.Fatalf("平台关闭后不应继续使用平台模型: %+v", l.LLMClient())
	}
}
