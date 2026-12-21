package llmagent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/webinfo"
)

type slowSearcher struct {
	delay   time.Duration
	queries int32
	active  int32
	maxSeen int32
}

func (s *slowSearcher) Name() string { return "mock" }

func (s *slowSearcher) Search(ctx context.Context, query string) ([]webinfo.Result, error) {
	atomic.AddInt32(&s.queries, 1)
	cur := atomic.AddInt32(&s.active, 1)
	for {
		old := atomic.LoadInt32(&s.maxSeen)
		if cur <= old || atomic.CompareAndSwapInt32(&s.maxSeen, old, cur) {
			break
		}
	}
	defer atomic.AddInt32(&s.active, -1)
	select {
	case <-time.After(s.delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return []webinfo.Result{{Title: "结果:" + query, URL: "https://example.com/" + query}}, nil
}

func TestAgentParallelToolsDedupeAndSearchCache(t *testing.T) {
	round := int32(0)
	var round2ToolContents []string
	var finalHadTools bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&round, 1)
		var req struct {
			Tools    []any `json:"tools"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if n == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","tool_calls":[
				{"id":"c1","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"A\"}"}},
				{"id":"c2","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"B\"}"}},
				{"id":"c3","type":"function","function":{"name":"web_search","arguments":"{\"query\": \"A\"}"}}
			]}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`))
			return
		}
		finalHadTools = len(req.Tools) > 0
		lastUser := ""
		for i, m := range req.Messages {
			if m.Role == "tool" {
				round2ToolContents = append(round2ToolContents, m.Content)
			}
			if i == len(req.Messages)-1 && m.Role == "user" {
				lastUser = m.Content
			}
		}
		if len(round2ToolContents) > 0 && !strings.Contains(lastUser, "工具调用预算已用完") {
			t.Errorf("forced finalize prompt missing: %q", lastUser)
		}
		content := `{"market_view":"震荡","decisions":[{"code":"sh600036","action":"hold","shares":0,"confidence":0.6,"thesis":"观察","risks":"回落","invalidation":"破40"}],"portfolio_note":"ok"}`
		b, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
			"usage":   map[string]any{"prompt_tokens": 20, "completion_tokens": 10},
		})
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := config.DefaultConfig()
	cfg.LLM.MaxToolRounds = 2 // 1 轮工具 + 1 轮收口
	searcher := &slowSearcher{delay: 80 * time.Millisecond}
	client := llm.NewClient("openai", srv.URL, "k", "m", 5, nil)
	ag := New(client, fakeProvider{}, cfg, searcher)
	in := Input{UserID: 1, Acct: &model.Account{Cash: 500000, InvestedCapital: 500000}, Cfg: cfg, Mode: "auto"}
	out, err := ag.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("run1: %v", err)
	}
	if out.Rounds != 2 {
		t.Fatalf("rounds=%d want 2", out.Rounds)
	}
	if len(out.ToolCalls) != 3 || out.ToolCalls[0] != "web_search" || out.ToolCalls[2] != "web_search" {
		t.Fatalf("tool calls=%v", out.ToolCalls)
	}
	if got := atomic.LoadInt32(&searcher.queries); got != 2 {
		t.Fatalf("search queries=%d want 2（重复参数应去重）", got)
	}
	if max := atomic.LoadInt32(&searcher.maxSeen); max < 2 {
		t.Fatalf("max concurrent searches=%d want >=2（同轮工具应并行）", max)
	}
	if len(round2ToolContents) != 3 {
		t.Fatalf("tool messages=%d want 3", len(round2ToolContents))
	}
	if round2ToolContents[0] != round2ToolContents[2] {
		t.Fatalf("duplicate call result mismatch:\n0=%s\n2=%s", round2ToolContents[0], round2ToolContents[2])
	}
	if !strings.Contains(round2ToolContents[0], "结果:A") || !strings.Contains(round2ToolContents[1], "结果:B") {
		t.Fatalf("tool result order wrong: %v", round2ToolContents)
	}
	if finalHadTools {
		t.Fatal("finalize round must not send tools")
	}

	// 第二次 run：同一 query A 应命中短期缓存，不再发起检索。
	atomic.StoreInt32(&searcher.queries, 0)
	if _, ok := ag.getCachedSearch("a"); !ok {
		t.Fatal("web_search result not cached")
	}
	if got := ag.execTool(context.Background(), "web_search", `{"query":"A"}`); !strings.Contains(got, "结果:A") {
		t.Fatalf("cached result wrong: %s", got)
	}
	if got := atomic.LoadInt32(&searcher.queries); got != 0 {
		t.Fatalf("cache hit should not call searcher, queries=%d", got)
	}
}

func TestAgentBudgetGuardForcesFinalize(t *testing.T) {
	round := int32(0)
	var finalHadTools bool
	var finalPromptSeen bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&round, 1)
		var req struct {
			Tools    []any `json:"tools"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if n == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"slow\"}"}}]}}],"usage":{"prompt_tokens":5,"completion_tokens":5}}`))
			return
		}
		finalHadTools = len(req.Tools) > 0
		for _, m := range req.Messages {
			if strings.Contains(m.Content, "工具调用预算已用完") {
				finalPromptSeen = true
			}
		}
		content := `{"market_view":"收口","decisions":[],"portfolio_note":"预算收口"}`
		b, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
			"usage":   map[string]any{"prompt_tokens": 8, "completion_tokens": 6},
		})
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := config.DefaultConfig()
	cfg.LLM.MaxToolRounds = 5
	searcher := &slowSearcher{delay: 450 * time.Millisecond}
	client := llm.NewClient("openai", srv.URL, "k", "m", 5, nil)
	ag := New(client, fakeProvider{}, cfg, searcher)
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	start := time.Now()
	out, err := ag.Run(ctx, Input{UserID: 2, Acct: &model.Account{Cash: 500000, InvestedCapital: 500000}, Cfg: cfg, Mode: "auto"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.Rounds != 2 {
		t.Fatalf("rounds=%d want 2（工具轮+预算收口轮）", out.Rounds)
	}
	if len(out.ToolCalls) != 1 {
		t.Fatalf("tool calls=%v", out.ToolCalls)
	}
	if finalHadTools || !finalPromptSeen {
		t.Fatalf("budget guard did not force finalize: hasTools=%v prompt=%v", finalHadTools, finalPromptSeen)
	}
	if time.Since(start) > 800*time.Millisecond {
		t.Fatalf("run exceeded budget: %v", time.Since(start))
	}
}

func TestAgentReturnsPartialOutputOnError(t *testing.T) {
	round := int32(0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&round, 1)
		if n == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"get_quote","arguments":"{\"codes\":[\"sh600036\"]}"}}]}}],"usage":{"prompt_tokens":5,"completion_tokens":5}}`))
			return
		}
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer srv.Close()

	cfg := config.DefaultConfig()
	cfg.LLM.MaxToolRounds = 4
	client := llm.NewClient("openai", srv.URL, "k", "m", 5, nil)
	ag := New(client, fakeProvider{}, cfg, webinfo.New(cfg.WebSearch))
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	out, err := ag.Run(ctx, Input{UserID: 3, Acct: &model.Account{Cash: 500000, InvestedCapital: 500000}, Cfg: cfg, Mode: "auto"})
	if err == nil {
		t.Fatal("expected error")
	}
	if out == nil {
		t.Fatal("expected partial output on error")
	}
	if out.Rounds != 1 || len(out.ToolCalls) != 1 || out.Usage.CompletionTokens != 5 {
		t.Fatalf("partial output lost: rounds=%d tools=%v usage=%+v", out.Rounds, out.ToolCalls, out.Usage)
	}
}
