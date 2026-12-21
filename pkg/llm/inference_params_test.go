package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func captureBody(t *testing.T, response string, fn func(baseURL string)) map[string]any {
	t.Helper()
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, response)
	}))
	defer srv.Close()
	fn(srv.URL)
	return got
}

func TestOpenAIReasoningEffortByModel(t *testing.T) {
	cases := []struct {
		model string
		in    string
		want  string // "" 表示不下发 reasoning_effort
	}{
		{"gpt-5", "", "high"},
		{"gpt-5", "low", "low"},
		{"gpt-5.2", "", "xhigh"},
		{"gpt-5.2", "high", "high"},
		{"gpt-5.2", "xhigh", "xhigh"},
		{"gpt-5.1-codex-max", "", "xhigh"},
		{"gpt-5.1-codex-max", "high", "high"},
		{"o3-mini", "", "high"},
		{"deepseek-flash", "", "max"},
		{"deepseek-v4-pro", "none", "none"},
		{"deepseek-v4-pro", "high", "high"},
		{"deepseek-v4-pro", "max", "max"},
		{"deepseek-v4-pro", "medium", "max"}, // 旧版未支持档位回退当前模型默认最高档
		{"deepseek-v4-pro", "low", "low"},
		{"glm-5.3-flash", "", "max"},
		{"glm-5.3-flash", "low", "low"},
		{"glm-5.3-flash", "high", "high"},
		{"glm-5.3-flash", "max", "max"},
		{"gpt-4o", "", ""},
		{"m", "high", ""},
	}
	for _, tc := range cases {
		c := NewClient("openai-compat", "http://placeholder", "k", tc.model, 30, NewBudget(100))
		c.ReasoningEffort = tc.in
		got := captureBody(t, `{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`, func(base string) {
			c.BaseURL = base
			if _, err := c.ChatWithTools(context.Background(), "sys", []Message{{Role: "user", Content: "hi"}}, nil); err != nil {
				t.Fatalf("ChatWithTools(%s): %v", tc.model, err)
			}
		})
		val, has := got["reasoning_effort"]
		if tc.want == "" {
			if has {
				t.Fatalf("模型 %s(%q) 不应下发 reasoning_effort: %+v", tc.model, tc.in, got)
			}
		} else if !has || val != tc.want {
			t.Fatalf("模型 %s(%q) reasoning_effort 期望 %q 实际 %+v", tc.model, tc.in, tc.want, got)
		}
		for _, k := range []string{"max_tokens", "temperature", "top_p"} {
			if _, ok := got[k]; ok {
				t.Fatalf("OpenAI 兼容请求不应下发 %s，应使用大模型默认值: %+v", k, got)
			}
		}
	}
}

func TestAnthropicClaudeDefaultHighestThinking(t *testing.T) {
	c := NewClient("anthropic", "http://placeholder", "k", "claude-sonnet-4-5", 30, NewBudget(100))
	c.ReasoningEffort = "high"
	got := captureBody(t, `{"content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":10,"output_tokens":2},"stop_reason":"end_turn"}`, func(base string) {
		c.BaseURL = base
		if _, err := c.ChatWithTools(context.Background(), "sys", []Message{{Role: "user", Content: "hi"}}, nil); err != nil {
			t.Fatalf("ChatWithTools: %v", err)
		}
	})
	thinking, _ := got["thinking"].(map[string]any)
	if thinking == nil || thinking["type"] != "enabled" || thinking["budget_tokens"] != float64(8192) {
		t.Fatalf("Anthropic 推理强度未映射为 thinking: %+v", got)
	}
	if got["max_tokens"] != float64(9216) {
		t.Fatalf("思考预算下 max_tokens 应大于 budget_tokens: %+v", got)
	}
	for _, k := range []string{"temperature", "top_p"} {
		if _, ok := got[k]; ok {
			t.Fatalf("Anthropic 不应发送 %s: %+v", k, got)
		}
	}
}

func TestAnthropicDefaultEmptyUsesHighestAndUnknownModelUntouched(t *testing.T) {
	// 留空推理强度：Claude 默认最高档 thinking 8192。
	c := NewClient("anthropic", "http://placeholder", "k", "claude-opus-4-1", 30, NewBudget(100))
	got := captureBody(t, `{"content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":10,"output_tokens":2}}`, func(base string) {
		c.BaseURL = base
		if _, err := c.ChatCompletion("sys", "hi"); err != nil {
			t.Fatalf("ChatCompletion: %v", err)
		}
	})
	thinking, _ := got["thinking"].(map[string]any)
	if thinking == nil || thinking["budget_tokens"] != float64(8192) || got["max_tokens"] != float64(9216) {
		t.Fatalf("Claude 留空应默认最高档 thinking: %+v", got)
	}
	// 未识别为支持 thinking 的模型保持不传，只保留协议必填 max_tokens。
	u := NewClient("anthropic", "http://placeholder", "k", "m", 30, NewBudget(100))
	got = captureBody(t, `{"content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":10,"output_tokens":2}}`, func(base string) {
		u.BaseURL = base
		if _, err := u.ChatCompletion("sys", "hi"); err != nil {
			t.Fatalf("ChatCompletion: %v", err)
		}
	})
	if got["max_tokens"] != float64(8192) {
		t.Fatalf("Anthropic 协议必填 max_tokens 内部默认应为 8192: %+v", got)
	}
	for _, k := range []string{"thinking", "temperature", "top_p"} {
		if _, ok := got[k]; ok {
			t.Fatalf("未知模型不应发送 %s: %+v", k, got)
		}
	}
}
