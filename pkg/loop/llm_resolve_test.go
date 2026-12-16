package loop

import (
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
)

func multiModelConfig() config.Config {
	c := config.DefaultConfig()
	c.LLM = config.LLMConfig{
		Enabled: true, AllowUserOverride: true, TimeoutSec: 30, Priority: "llm_first",
		MaxToolRounds: 4, DailyBudgetUSD: 9, DefaultModelID: "model-a",
		Models: []config.LLMModelConfig{
			{ID: "model-a", Name: "模型 A", Provider: "openai-compat", BaseURL: "https://a.example/v1", APIKey: "ka", ModelDeep: "ma", Enabled: true, UserSelectable: true, DailyBudgetUSD: 3},
			{ID: "model-b", Name: "模型 B", Provider: "anthropic", BaseURL: "https://b.example/v1", APIKey: "kb", ModelDeep: "mb", Enabled: true, UserSelectable: true},
		},
	}
	return c
}

func TestResolveLLMUserSelectsPlatformModel(t *testing.T) {
	cfg := multiModelConfig()
	own := model.UserLLM{UserID: 7, Enabled: true, Provider: "anthropic", BaseURL: "https://own.example/v1", APIKey: "ko", ModelDeep: "own", DailyBudget: 4, SelectedModelID: "model-b"}
	res := ResolveLLM(cfg, own, nil)
	if res.Source != "platform" || res.ModelID != "model-b" || res.ModelName != "模型 B" || res.FromUser {
		t.Fatalf("用户显式选择平台模型时应使用该模型: %+v", res)
	}
	if res.Client == nil || res.Client.Model != "mb" || res.Client.BaseURL != "https://b.example/v1" {
		t.Fatalf("平台模型 client 解析错误: %+v", res.Client)
	}
}

func TestResolveLLMUsesDefaultAndPerModelBudget(t *testing.T) {
	cfg := multiModelConfig()
	res := ResolveLLM(cfg, model.UserLLM{UserID: 7}, nil)
	if res.Source != "platform" || res.ModelID != "model-a" || res.ModelName != "模型 A" {
		t.Fatalf("空选择应使用默认模型: %+v", res)
	}
	if res.Client == nil || res.Client.Budget() == nil || res.Client.Budget().DailyLimitUSD != 3 {
		t.Fatalf("模型独立预算未生效: %+v", res.Client)
	}

	cfg.LLM.Models[0].DailyBudgetUSD = 0
	res = ResolveLLM(cfg, model.UserLLM{UserID: 7}, llm.NewBudget(9))
	if res.Client == nil || res.Client.Budget() == nil || res.Client.Budget().DailyLimitUSD != 9 {
		t.Fatalf("未配置独立预算时应使用平台共享预算: %+v", res.Client)
	}
}

func TestResolveLLMSelectedSelfAndFallbacks(t *testing.T) {
	cfg := multiModelConfig()
	own := model.UserLLM{UserID: 7, Enabled: true, Provider: "anthropic", BaseURL: "https://own.example/v1", APIKey: "ko", ModelDeep: "own", DailyBudget: 4, SelectedModelID: config.LLMSelectionSelf}
	res := ResolveLLM(cfg, own, nil)
	if res.Source != "user" || !res.FromUser || res.ModelID != config.LLMSelectionSelf || res.Client == nil || res.Client.Model != "own" {
		t.Fatalf("选择我的模型时应使用自接模型: %+v", res)
	}
	own.SelectedModelID = "missing-model"
	res = ResolveLLM(cfg, own, nil)
	if res.Source != "platform" || res.ModelID != "model-a" || res.FromUser {
		t.Fatalf("失效选择应回退默认平台模型: %+v", res)
	}
	own.SelectedModelID = ""
	cfg.LLM.AllowUserOverride = false
	cfg.LLM.Enabled = false
	res = ResolveLLM(cfg, own, nil)
	if res.Client != nil || res.Source != "none" {
		t.Fatalf("平台关闭且不允许自接时不应有模型: %+v", res)
	}
	cfg.LLM.AllowUserOverride = true
	res = ResolveLLM(cfg, own, nil)
	if res.Source != "user" || res.Client == nil {
		t.Fatalf("平台关闭但允许自接时应回退用户模型: %+v", res)
	}
}

func TestResolveLLMSelectedPersonalModelWithID(t *testing.T) {
	cfg := multiModelConfig()
	own := model.UserLLM{
		UserID: 8, Enabled: true, Provider: "openai-compat", BaseURL: "https://own.example/v1",
		APIKey: "ko", ModelDeep: "own-deep", DailyBudget: 4,
		SelectedModelID: "self:42", PersonalModelID: "self:42", PersonalModelName: "我的模型甲",
	}
	res := ResolveLLM(cfg, own, nil)
	if res.Source != "user" || !res.FromUser || res.ModelID != "self:42" ||
		res.ModelName != "我的模型甲" || res.Client == nil || res.Client.Model != "own-deep" {
		t.Fatalf("选择指定自建模型时应使用该模型: %+v", res)
	}
	// 平台关闭时仍允许使用显式选择的自建模型。
	cfg.LLM.Enabled = false
	res = ResolveLLM(cfg, own, nil)
	if res.Source != "user" || res.ModelID != "self:42" || res.Client == nil {
		t.Fatalf("平台关闭时仍应使用选中的自建模型: %+v", res)
	}
}

func TestConfigureLLMRecordsActualModelForTrace(t *testing.T) {
	cfg := multiModelConfig()
	l := newLLMTestLoop(cfg)
	res := ResolveLLM(cfg, model.UserLLM{UserID: 3, SelectedModelID: "model-b"}, nil)
	l.ConfigureLLM(cfg, res, "advise")
	if l.llmModelID != "model-b" || l.llmModelName != "模型 B" || l.llmSelectedID != "model-b" {
		t.Fatalf("模型选择信息未写入 Loop: id=%q name=%q selected=%q", l.llmModelID, l.llmModelName, l.llmSelectedID)
	}
	if l.LLMClient() == nil || !l.LLMEnabled() || l.UserLLM() {
		t.Fatalf("平台模型绑定状态异常: client=%v enabled=%v user=%v", l.LLMClient(), l.LLMEnabled(), l.UserLLM())
	}
}
