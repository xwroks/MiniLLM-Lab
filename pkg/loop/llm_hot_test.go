package loop

import (
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
)

func newLLMTestLoop(cfg config.Config) *Loop {
	return New(cfg, nil, &model.Account{Positions: []model.Position{}}, nil)
}

func userLLMConfig() config.LLMConfig {
	return config.LLMConfig{
		Enabled: false, AllowUserOverride: true,
		Provider: "openai-compat", BaseURL: "https://user.llm.example/v1", APIKey: "user-key", ModelDeep: "user-model",
		TimeoutSec: 20, DailyBudgetUSD: 5, Priority: "rule_only", EvolveEnabled: false,
		BudgetSeconds: 30, Retry: 0, CircuitBreakFails: 5, CircuitBreakMin: 10,
	}
}

// TestUserLLMConfigHotUpdate 验证 A7：用户自接 LLM 在允许覆盖时保留用户 client（用户端点/密钥/模型），
// 但全局 LLM 参数（预算/重试/优先级/熔断/模型展示名/超时）热更新必须生效；平台 llm.enabled=false
// 不得误杀用户模型；allow_user_override=false 才禁用。
func TestUserLLMConfigHotUpdate(t *testing.T) {
	cfg1 := config.DefaultConfig()
	cfg1.LLM = userLLMConfig()
	userClient := llm.NewClient(cfg1.LLM.Provider, cfg1.LLM.BaseURL, cfg1.LLM.APIKey, cfg1.LLM.ModelDeep, cfg1.LLM.TimeoutSec, llm.NewBudget(5))
	l := newLLMTestLoop(cfg1)
	l.SetUID(9)
	l.ConfigureAI(cfg1, userClient, nil, "auto", true)

	if !l.UserLLM() || l.LLMClient() != userClient {
		t.Fatalf("ConfigureAI 应保留用户 client: userLLM=%v client=%v", l.UserLLM(), l.LLMClient())
	}
	if !l.LLMEnabled() || !l.llmCfg.Enabled {
		t.Fatal("用户自接 LLM 在平台关闭时应保持启用")
	}

	// 热更新：平台保持 llm.enabled=false，只改全局运行参数与超时。
	cfg2 := cfg1
	cfg2.LLM.Enabled = false
	cfg2.LLM.AllowUserOverride = true
	cfg2.LLM.TimeoutSec = 45
	cfg2.LLM.BudgetSeconds = 75
	cfg2.LLM.Retry = 3
	cfg2.LLM.Priority = "llm_first"
	cfg2.LLM.CircuitBreakFails = 2
	cfg2.LLM.CircuitBreakMin = 3
	cfg2.LLM.ModelDeep = "global-model-v2"
	cfg2.LLM.DailyBudgetUSD = 12
	cfg2.LLM.MaxToolRounds = 9
	cfg2.LLM.EvolveEnabled = true
	l.SetConfig(cfg2)

	got := l.llmCfg
	if !got.Enabled {
		t.Fatal("平台 llm.enabled=false 不得误杀用户自接模型（Enabled 应保持 true）")
	}
	if got.Priority != "llm_first" || got.BudgetSeconds != 75 || got.Retry != 3 ||
		got.CircuitBreakFails != 2 || got.CircuitBreakMin != 3 || got.ModelDeep != "global-model-v2" ||
		got.DailyBudgetUSD != 12 || got.TimeoutSec != 45 || got.MaxToolRounds != 9 {
		t.Fatalf("用户 LLM 的全局运行参数未热更新: %+v", got)
	}
	if !l.LLMEnabled() || !l.EvolveEnabled() || l.agent == nil {
		t.Fatalf("热更新后用户 LLM 应保持启用: enabled=%v evolve=%v agent=%v", l.LLMEnabled(), l.EvolveEnabled(), l.agent != nil)
	}
	if l.cfg.LLM.BudgetSeconds != 75 || l.cfg.LLM.Retry != 3 {
		t.Fatalf("Loop 配置未热更新: %+v", l.cfg.LLM)
	}
	// 用户模型身份（端点/密钥/模型）与预算指针必须保留，超时按新配置同步。
	c := l.LLMClient()
	if c == nil {
		t.Fatal("热更新不应清空用户 client")
	}
	if c.BaseURL != cfg1.LLM.BaseURL || c.APIKey != cfg1.LLM.APIKey || c.Model != "user-model" {
		t.Fatalf("用户模型身份被覆盖: %+v", c)
	}
	if c.Timeout != 45*time.Second {
		t.Fatalf("用户 client 超时应同步为 45s，got %v", c.Timeout)
	}
	if c.Budget() == nil {
		t.Fatal("重建用户 client 时预算指针丢失")
	}

	// 超时未变时不重建 client；其余参数继续热更新。
	before := l.LLMClient()
	cfg3 := cfg2
	cfg3.LLM.BudgetSeconds = 60
	l.SetConfig(cfg3)
	if l.LLMClient() != before {
		t.Fatal("仅非超时参数变化不应重建用户 client")
	}
	if l.llmCfg.BudgetSeconds != 60 {
		t.Fatalf("BudgetSeconds 未热更新: %d", l.llmCfg.BudgetSeconds)
	}

	// 管理员关闭 allow_user_override：用户模型禁用（平台 enabled=false 不回落平台模型）。
	cfg4 := cfg3
	cfg4.LLM.AllowUserOverride = false
	l.SetConfig(cfg4)
	if l.LLMClient() != nil || l.UserLLM() || l.LLMEnabled() || l.llmCfg.Enabled || l.agent != nil {
		t.Fatalf("allow_user_override=false 应禁用用户 LLM: client=%v userLLM=%v enabled=%v llmCfg.Enabled=%v agent=%v",
			l.LLMClient(), l.UserLLM(), l.LLMEnabled(), l.llmCfg.Enabled, l.agent != nil)
	}
}

// TestConfigureAISyncsUserClientTimeout 验证 ConfigureAI 注入的 client 超时与配置不一致时按配置同步，
// 且保留 provider/baseURL/apiKey/model/SessionID 与预算指针。
func TestConfigureAISyncsUserClientTimeout(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.LLM = userLLMConfig()
	cfg.LLM.TimeoutSec = 25
	budget := llm.NewBudget(7)
	client := llm.NewClient("openai", cfg.LLM.BaseURL, cfg.LLM.APIKey, cfg.LLM.ModelDeep, 60, budget)
	client.SessionID = "sess-keep"

	l := newLLMTestLoop(cfg)
	l.ConfigureAI(cfg, client, nil, "advise", true)
	got := l.LLMClient()
	if got == nil {
		t.Fatal("ConfigureAI 后用户 client 不应为空")
	}
	if got.Timeout != 25*time.Second {
		t.Fatalf("ConfigureAI 应把注入 client 超时同步为 25s，got %v", got.Timeout)
	}
	if got.BaseURL != cfg.LLM.BaseURL || got.APIKey != cfg.LLM.APIKey || got.Model != cfg.LLM.ModelDeep || got.SessionID != "sess-keep" {
		t.Fatalf("重建 client 丢字段: %+v", got)
	}
	if got.Budget() != budget {
		t.Fatal("重建 client 应保留预算指针")
	}
	if !l.UserLLM() || !l.LLMEnabled() || !l.llmCfg.Enabled || l.agent == nil {
		t.Fatalf("用户 LLM 状态异常: userLLM=%v enabled=%v llmCfg.Enabled=%v agent=%v", l.UserLLM(), l.LLMEnabled(), l.llmCfg.Enabled, l.agent != nil)
	}
}

// TestPlatformLLMHotUpdateStillRebuilds 防止 A7 改动影响平台 LLM 热更新路径。
func TestPlatformLLMHotUpdateStillRebuilds(t *testing.T) {
	cfg1 := config.DefaultConfig()
	cfg1.LLM.Enabled = true
	cfg1.LLM.AllowUserOverride = true
	cfg1.LLM.Provider = "openai-compat"
	cfg1.LLM.BaseURL = "https://platform.llm.example/v1"
	cfg1.LLM.APIKey = "platform-key"
	cfg1.LLM.ModelDeep = "platform-model"
	cfg1.LLM.TimeoutSec = 30
	l := newLLMTestLoop(cfg1)
	l.ConfigureAI(cfg1, nil, nil, "auto", false)
	if l.LLMClient() != nil || l.UserLLM() || l.LLMEnabled() {
		t.Fatal("无平台 client 时不应启用 LLM")
	}

	cfg2 := cfg1
	cfg2.LLM.TimeoutSec = 50
	cfg2.LLM.BudgetSeconds = 100
	cfg2.LLM.Retry = 2
	cfg2.LLM.Priority = "llm_first"
	cfg2.LLM.ModelDeep = "platform-model-v2"
	l.SetConfig(cfg2)
	if l.LLMClient() == nil || !l.LLMEnabled() || l.UserLLM() || l.agent == nil {
		t.Fatalf("平台 LLM 热更新应重建 client: llm=%v enabled=%v userLLM=%v agent=%v", l.LLMClient(), l.LLMEnabled(), l.UserLLM(), l.agent != nil)
	}
	if c := l.LLMClient(); c.Timeout != 50*time.Second || c.Model != "platform-model-v2" || c.BaseURL != cfg1.LLM.BaseURL {
		t.Fatalf("平台 client 未按新配置重建: %+v", c)
	}
	if l.llmCfg.Enabled != true || l.llmCfg.BudgetSeconds != 100 || l.llmCfg.Retry != 2 || l.llmCfg.Priority != "llm_first" {
		t.Fatalf("平台 llmCfg 未热更新: %+v", l.llmCfg)
	}
}
