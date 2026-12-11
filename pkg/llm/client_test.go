package llm

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDoRetryOnTransientNetworkError(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Fatal("hijacker unavailable")
				return
			}
			conn, _, err := hj.Hijack()
			if err == nil {
				conn.Close()
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"ok"}]}`)
	}))
	defer srv.Close()

	c := NewClient("anthropic", srv.URL, "k", "m", 5, nil)
	body := []byte(`{"model":"m"}`)
	req, err := http.NewRequest("POST", srv.URL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.doRetry(req, body)
	if err != nil {
		t.Fatalf("retry should recover: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("hits=%d, want 2", got)
	}
}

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
