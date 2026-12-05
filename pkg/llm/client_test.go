package llm

import (
	"net/http/httptest"
	"testing"
)

func TestOpenCodeSessionHeader(t *testing.T) {
	c := NewClient("anthropic", "https://opencode.ai/inference/go/anthropic", "k", "m", 5, nil)
	req := httptest.NewRequest("POST", "https://opencode.ai/inference/go/anthropic/v1/messages", nil)
	c.applyProviderHeaders(req)
	if req.Header.Get("x-opencode-session") == "" {
		t.Fatal("missing x-opencode-session")
	}
	if req.Header.Get("User-Agent") != "AI股灵/3.0" {
		t.Fatalf("user-agent=%s", req.Header.Get("User-Agent"))
	}
	// 同一客户端多次请求会话 ID 稳定
	req2 := httptest.NewRequest("POST", "https://opencode.ai/inference/go/anthropic/v1/messages", nil)
	c.applyProviderHeaders(req2)
	if req.Header.Get("x-opencode-session") != req2.Header.Get("x-opencode-session") {
		t.Fatal("session id not stable")
	}
	// 非 OpenCode 端点不应注入
	c2 := NewClient("openai-compat", "https://api.deepseek.com/v1", "k", "m", 5, nil)
	req3 := httptest.NewRequest("POST", "https://api.deepseek.com/v1/chat/completions", nil)
	c2.applyProviderHeaders(req3)
	if req3.Header.Get("x-opencode-session") != "" {
		t.Fatal("header leaked to non-opencode endpoint")
	}
}
