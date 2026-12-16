package config

import "testing"

func TestLLMModelsLegacyFallbackAndCatalogPrecedence(t *testing.T) {
	if got := (LLMConfig{}).EffectiveModels(); len(got) != 0 {
		t.Fatalf("空配置不得生成任何模型: %+v", got)
	}
	legacy := LLMConfig{
		Enabled: true, Provider: "openai-compat", BaseURL: "https://llm.example/v1",
		APIKey: "k", ModelDeep: "m", DailyBudgetUSD: 1,
	}
	models := legacy.EffectiveModels()
	if len(models) != 1 || models[0].ID != LegacyPlatformModelID || !models[0].Enabled {
		t.Fatalf("旧版单模型应映射为 legacy 条目: %+v", models)
	}
	m, ok := legacy.DefaultPlatformModel()
	if !ok || m.ID != LegacyPlatformModelID {
		t.Fatalf("旧版完整模型应可作为平台默认: %+v ok=%v", m, ok)
	}

	catalog := legacy
	catalog.Models = []LLMModelConfig{
		{ID: "a", Provider: "openai-compat", BaseURL: "https://a.example/v1", APIKey: "ka", ModelDeep: "ma", Enabled: true, UserSelectable: true},
		{ID: "b", Provider: "anthropic", BaseURL: "https://b.example/v1", APIKey: "kb", ModelDeep: "mb", Enabled: true},
	}
	if got := catalog.EffectiveModels(); len(got) != 2 || got[0].ID != "a" {
		t.Fatalf("有 models 时应忽略旧版字段: %+v", got)
	}
	m, ok = catalog.DefaultPlatformModel()
	if !ok || m.ID != "a" {
		t.Fatalf("未指定默认模型时应取首个启用模型: %+v ok=%v", m, ok)
	}
	catalog.DefaultModelID = "b"
	if m, _ := catalog.DefaultPlatformModel(); m.ID != "b" {
		t.Fatalf("默认模型 id 未生效: %+v", m)
	}
	if got := catalog.SelectablePlatformModels(); len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("仅启用且允许用户选择的模型可下发: %+v", got)
	}
	catalog.Enabled = false
	if _, ok := catalog.DefaultPlatformModel(); ok {
		t.Fatal("平台总开关关闭时不应有默认模型")
	}
	if got := catalog.SelectablePlatformModels(); len(got) != 0 {
		t.Fatalf("平台总开关关闭时不应下发可选模型: %+v", got)
	}
}

func TestResolvePlatformModelSelectionFallback(t *testing.T) {
	c := LLMConfig{
		Enabled: true, DefaultModelID: "a",
		Models: []LLMModelConfig{
			{ID: "a", Provider: "openai-compat", BaseURL: "https://a.example/v1", APIKey: "ka", ModelDeep: "ma", Enabled: true, UserSelectable: true},
			{ID: "b", Provider: "anthropic", BaseURL: "https://b.example/v1", APIKey: "kb", ModelDeep: "mb", Enabled: true, UserSelectable: true},
			{ID: "c", Provider: "anthropic", BaseURL: "https://c.example/v1", APIKey: "kc", ModelDeep: "mc", Enabled: true},
		},
	}
	if m, src, ok := c.ResolvePlatformModel("b"); !ok || m.ID != "b" || src != "selected" {
		t.Fatalf("显式选择应命中: %+v %s %v", m, src, ok)
	}
	if m, src, ok := c.ResolvePlatformModel(""); !ok || m.ID != "a" || src != "default" {
		t.Fatalf("空选择应使用默认: %+v %s %v", m, src, ok)
	}
	if m, src, ok := c.ResolvePlatformModel("c"); !ok || m.ID != "a" || src != "default" {
		t.Fatalf("不可由用户选择的模型应回退默认: %+v %s %v", m, src, ok)
	}
	if m, src, ok := c.ResolvePlatformModel("missing"); !ok || m.ID != "a" || src != "default" {
		t.Fatalf("失效模型应回退默认: %+v %s %v", m, src, ok)
	}
	c.Enabled = false
	if _, _, ok := c.ResolvePlatformModel("b"); ok {
		t.Fatal("平台关闭时不得解析平台模型")
	}
}

func TestValidLLMModelID(t *testing.T) {
	for _, id := range []string{"m1", "model-a_1", "A123"} {
		if !ValidLLMModelID(id) {
			t.Fatalf("合法 id 被拒绝: %q", id)
		}
	}
	for _, id := range []string{"", "self", "-a", "_a", "a b", "模型", "a/b", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if ValidLLMModelID(id) {
			t.Fatalf("非法 id 被接受: %q", id)
		}
	}
}

func TestNormalizeLLMForAdminMigratesLegacy(t *testing.T) {
	c := Config{LLM: LLMConfig{
		Enabled: true, Provider: "openai-compat", BaseURL: "https://llm.example/v1",
		APIKey: "secret", ModelDeep: "m", DailyBudgetUSD: 1,
	}}
	n := NormalizeLLMForAdmin(c)
	if len(n.LLM.Models) != 1 || n.LLM.DefaultModelID != LegacyPlatformModelID {
		t.Fatalf("旧版模型未迁移到管理端目录: %+v", n.LLM)
	}
	if n.LLM.Provider != "" || n.LLM.BaseURL != "" || n.LLM.APIKey != "" || n.LLM.ModelDeep != "" {
		t.Fatalf("迁移后旧字段应清空: %+v", n.LLM)
	}
	if c.LLM.APIKey != "secret" {
		t.Fatal("NormalizeLLMForAdmin 不得修改入参")
	}
	if n.LLM.Models[0].APIKey != "secret" {
		t.Fatal("迁移后的模型条目应保留已保存的 Key")
	}
}

func TestLLMModelsCloneDeepCopy(t *testing.T) {
	c := DefaultConfig()
	c.LLM.Models = []LLMModelConfig{{ID: "a", APIKey: "k", Enabled: true}}
	cp := c.Clone()
	cp.LLM.Models[0].APIKey = "changed"
	if c.LLM.Models[0].APIKey != "k" {
		t.Fatal("Clone 未深拷贝 LLM.Models")
	}
}
