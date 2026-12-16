package main

import (
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestQuoteUniverseIncludesOffPoolHoldings(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh603662"}, {Code: "sh600036"}, {Code: "SH603662"},
	}}
	got := quoteUniverse([]string{"sh600036", "sz000858"}, acct)
	want := map[string]bool{"sh600036": true, "sz000858": true, "sh603662": true}
	if len(got) != len(want) {
		t.Fatalf("quoteUniverse=%v, want keys %v", got, want)
	}
	for _, c := range got {
		if !want[c] {
			t.Fatalf("unexpected code %q in %v", c, got)
		}
	}
}

func TestQuoteUniverseNilAccount(t *testing.T) {
	got := quoteUniverse([]string{"sh600036"}, nil)
	if len(got) != 1 || got[0] != "sh600036" {
		t.Fatalf("nil account: got %v", got)
	}
}

// /api/preview、/api/me/run-auto 在请求内同步执行 LLM 复核（预算 90s、重试最坏 180s），
// 写超时必须覆盖 LLM 预算而不提前断开；当前取 150s（P0-04a，部署前若调 LLM 预算需同步）。
func TestHTTPServerWriteTimeoutCoversLLMBudget(t *testing.T) {
	srv := newHTTPServer(":0")
	if srv.WriteTimeout != 150*time.Second {
		t.Fatalf("WriteTimeout=%v, want 150s (LLM budget 90s + headroom)", srv.WriteTimeout)
	}
	if srv.WriteTimeout < 90*time.Second {
		t.Fatalf("WriteTimeout=%v 小于 LLM 预算 90s", srv.WriteTimeout)
	}
}
