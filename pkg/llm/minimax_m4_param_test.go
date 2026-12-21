package llm

import "testing"

func TestMiniMaxM4UsesOutputConfigEffort(t *testing.T) {
	c := NewClient("anthropic", "https://api.minimax.cn/anthropic", "k", "MiniMax-M4", 30, NewBudget(100))
	if !c.isMiniMaxM4() {
		t.Fatalf("应识别 MiniMax-M4")
	}
	// 未配置推理强度时默认最高档 max。
	body := map[string]any{}
	_, thinking := c.anthropicRequestLimits()
	c.applyAnthropicParams(body, thinking)
	if thinking != nil {
		t.Fatalf("MiniMax-M4 不应使用 thinking.budget_tokens: %+v", thinking)
	}
	oc, _ := body["output_config"].(map[string]any)
	if oc == nil || oc["effort"] != "max" {
		t.Fatalf("MiniMax-M4 默认 effort 应为最高档 max: %+v", body)
	}
	if _, ok := body["thinking"]; ok {
		t.Fatalf("MiniMax-M4 不应发送 thinking 字段: %+v", body)
	}
	// 显式配置各档位时按实际档位下发；留空或非法值回退默认最高档 max。
	for _, tc := range []struct{ in, want string }{
		{"low", "low"}, {"medium", "medium"}, {"high", "high"}, {"xhigh", "xhigh"}, {"max", "max"}, {"", "max"}, {"bad", "max"},
	} {
		c.ReasoningEffort = tc.in
		body = map[string]any{}
		c.applyAnthropicParams(body, nil)
		oc, _ = body["output_config"].(map[string]any)
		if oc == nil || oc["effort"] != tc.want {
			t.Fatalf("MiniMax-M4 effort(%q) 期望 %s 实际 %+v", tc.in, tc.want, body)
		}
	}
	// 经 Anthropic 兼容网关接入的 MiniMax-M4（如 opencode）同样按模型识别。
	o := NewClient("anthropic", "https://opencode.ai/inference/go/anthropic", "k", "minimax-m4", 30, NewBudget(100))
	if !o.isMiniMaxM4() {
		t.Fatalf("opencode 网关的 minimax-m4 应识别为 MiniMax-M4")
	}
	// 非 MiniMax 模型不触发该适配。
	n := NewClient("anthropic", "https://api.anthropic.com", "k", "claude-sonnet", 30, NewBudget(100))
	if n.isMiniMaxM4() {
		t.Fatalf("普通 Anthropic 模型不应触发 MiniMax-M4 适配")
	}
}
