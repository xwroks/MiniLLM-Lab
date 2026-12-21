package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnthropicToolsStreamingSSE(t *testing.T) {
	var sawStream bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		if v, _ := req["stream"].(bool); v {
			sawStream = true
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		flusher, _ := w.(http.Flusher)
		write := func(ev, data string) {
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev, data)
			if flusher != nil {
				flusher.Flush()
			}
		}
		write("message_start", `{"type":"message_start","message":{"id":"m1","usage":{"input_tokens":120,"output_tokens":0}}}`)
		write("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`)
		write("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"先看行情"}}`)
		write("content_block_stop", `{"type":"content_block_stop","index":0}`)
		write("content_block_start", `{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`)
		write("content_block_delta", `{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"复核"}}`)
		write("content_block_delta", `{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"通过"}}`)
		write("content_block_stop", `{"type":"content_block_stop","index":1}`)
		write("content_block_start", `{"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"call_abc","name":"get_quote","input":{}}}`)
		write("content_block_delta", `{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":""}}`)
		write("content_block_delta", `{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"{\"codes\": [\"sh6005"}}`)
		write("content_block_delta", `{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"19\"]}"}}`)
		write("content_block_stop", `{"type":"content_block_stop","index":2}`)
		write("message_delta", `{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"input_tokens":448,"output_tokens":39}}`)
		write("message_stop", `{"type":"message_stop"}`)
	}))
	defer srv.Close()

	c := NewClient("anthropic", srv.URL, "k", "MiniMax-M4", 5, nil)
	c.ReasoningEffort = "high"
	tools := []Tool{{Name: "get_quote", Description: "quote", Schema: map[string]any{"type": "object"}}}
	res, err := c.ChatWithTools(context.Background(), "sys", []Message{{Role: "user", Content: "hi"}}, tools)
	if err != nil {
		t.Fatalf("streaming ChatWithTools: %v", err)
	}
	if !sawStream {
		t.Fatal("request did not set stream=true")
	}
	if res.Content != "复核通过" {
		t.Fatalf("content=%q", res.Content)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].ID != "call_abc" || res.ToolCalls[0].Name != "get_quote" {
		t.Fatalf("tool calls=%+v", res.ToolCalls)
	}
	if strings.TrimSpace(res.ToolCalls[0].Arguments) != `{"codes": ["sh600519"]}` {
		t.Fatalf("tool args=%q", res.ToolCalls[0].Arguments)
	}
	if res.Usage.PromptTokens != 448 || res.Usage.CompletionTokens != 39 {
		t.Fatalf("usage=%+v", res.Usage)
	}
	if res.StopReason != "tool_use" {
		t.Fatalf("stop=%q", res.StopReason)
	}
}

func TestAnthropicToolsStreamingErrorEvent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"overloaded_error\",\"message\":\"busy\"}}\n\n")
	}))
	defer srv.Close()

	c := NewClient("anthropic", srv.URL, "k", "m", 5, nil)
	_, err := c.ChatWithTools(context.Background(), "sys", []Message{{Role: "user", Content: "hi"}}, nil)
	if err == nil || !strings.Contains(err.Error(), "overloaded_error") {
		t.Fatalf("expected SSE error, got %v", err)
	}
}
