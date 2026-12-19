package loop

import (
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

func TestPersonalClientCopiesReasoningEffortOnly(t *testing.T) {
	temp, topP := 0.6, 0.9
	cfg := config.LLMConfig{TimeoutSec: 30}
	c := newPersonalClient(cfg, model.UserLLM{
		UserID: 1, Provider: "anthropic", BaseURL: "https://llm.example/v1", APIKey: "k",
		ModelDeep: "m", DailyBudget: 2, ReasoningEffort: "HIGH", MaxTokens: 4096, Temperature: &temp, TopP: &topP,
	})
	if c.ReasoningEffort != "high" {
		t.Fatalf("个人客户端未应用推理强度: %+v", c)
	}
	if c.MaxTokens != 8192 {
		t.Fatalf("最大输出应保持内部默认 8192，不再读取用户配置: %+v", c)
	}
	clone := cloneLLMClientWithTimeout(c, 60)
	if clone.ReasoningEffort != "high" || clone.MaxTokens != 8192 {
		t.Fatalf("热更新克隆后推理强度/默认上限异常: %+v", clone)
	}
}