package store

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
)

// W1-07：ai_runs(trace) 记录提示词版本/哈希与被拒复核明细，并可从旧库迁移列。
func TestAITraceMetaColumnsAndRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace_meta.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, col := range []string{"prompt_version", "prompt_hash", "review_rejects_json"} {
		ok, err := db.hasColumn("ai_runs", col)
		if err != nil || !ok {
			t.Fatalf("ai_runs.%s 缺失: ok=%v err=%v", col, ok, err)
		}
	}
	tr := &model.AITrace{
		UserID: 9, Date: "2026-12-16", Model: "mock-model", Mode: "auto", Rounds: 1,
		PromptChars: 1234, PromptVersion: "llm-review-v2", PromptHash: "abcdef0123456789",
		ReviewRejects: []model.ReviewRejection{{
			Code: "sz000858", Action: "sell", Confidence: 0.7, Reason: "portfolio_note_exclusive_mismatch", Text: "建议提前退出",
		}},
	}
	if err := db.AppendAITrace(tr); err != nil {
		t.Fatalf("AppendAITrace: %v", err)
	}
	list := db.LoadAITraces(9, 10)
	if len(list) != 1 {
		t.Fatalf("LoadAITraces len=%d", len(list))
	}
	got := list[0]
	if got.PromptVersion != "llm-review-v2" || got.PromptHash != "abcdef0123456789" || got.PromptChars != 1234 {
		t.Fatalf("trace 元信息未往返: %+v", got)
	}
	if len(got.ReviewRejects) != 1 || got.ReviewRejects[0].Code != "sz000858" || got.ReviewRejects[0].Reason != "portfolio_note_exclusive_mismatch" {
		t.Fatalf("review rejects 未往返: %+v", got.ReviewRejects)
	}
	// 重新打开旧库：迁移幂等且不丢已有记录。
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	if got2 := db2.LoadAITraces(9, 10); len(got2) != 1 || got2[0].PromptVersion != "llm-review-v2" {
		t.Fatalf("重开后记录丢失: %+v", got2)
	}
}
