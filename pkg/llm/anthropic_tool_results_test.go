package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAnthropicMergesConsecutiveToolResults(t *testing.T) {
	var gotMessages []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []map[string]any `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotMessages = req.Messages
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":10,"output_tokens":2},"stop_reason":"end_turn"}`))
	}))
	defer srv.Close()

	c := NewClient("anthropic", srv.URL, "k", "deepseek-flash", 5, nil)
	msgs := []Message{
		{Role: "user", Content: "复核"},
		{Role: "assistant", ToolCalls: []ToolCall{
			{ID: "call_1", Name: "get_quote", Arguments: `{"codes":["sh600309"]}`},
			{ID: "call_2", Name: "get_indicators", Arguments: `{"code":"sh600309"}`},
			{ID: "call_3", Name: "get_news", Arguments: `{"keyword":"万华化学"}`},
		}},
		{Role: "tool", ToolCallID: "call_1", Content: `{"price":1}`},
		{Role: "tool", ToolCallID: "call_2", Content: `{"rsi":21}`},
		{Role: "tool", ToolCallID: "call_3", Content: `[]`},
	}
	if _, err := c.ChatWithTools(context.Background(), "sys", msgs, nil); err != nil {
		t.Fatalf("ChatWithTools: %v", err)
	}
	if len(gotMessages) != 3 {
		t.Fatalf("messages len=%d, want 3 (user, assistant tool_use, single merged tool_result): %+v", len(gotMessages), gotMessages)
	}
	last := gotMessages[2]
	if last["role"] != "user" {
		t.Fatalf("last role=%v, want user", last["role"])
	}
	blocks, ok := last["content"].([]any)
	if !ok || len(blocks) != 3 {
		t.Fatalf("tool_result blocks=%#v, want 3", last["content"])
	}
	ids := map[string]bool{}
	for _, raw := range blocks {
		b, _ := raw.(map[string]any)
		if b["type"] != "tool_result" {
			t.Fatalf("block type=%v", b["type"])
		}
		id, _ := b["tool_use_id"].(string)
		ids[id] = true
	}
	for _, want := range []string{"call_1", "call_2", "call_3"} {
		if !ids[want] {
			t.Fatalf("missing tool_result id %s in %+v", want, ids)
		}
	}
}
