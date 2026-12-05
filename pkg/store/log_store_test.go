package store

import (
	"path/filepath"
	"testing"
)

func TestClassifyLog(t *testing.T) {
	cases := map[string]string{
		`Anthropic API 400: {"type":"MissingSessionID"}`: "llm_session",
		"401 invalid api key":                            "llm_auth",
		"429 rate limit exceeded":                        "llm_rate",
		"context deadline exceeded: timeout":             "llm_network",
		"JSON 解析失败":                                      "llm_format",
	}
	for msg, want := range cases {
		if got := ClassifyLog(msg); got != want {
			t.Fatalf("ClassifyLog(%q)=%q want %q", msg, got, want)
		}
	}
}

func TestSystemLogDedupeAndFilter(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "log.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	msg := "Anthropic API 400: MissingSessionID"
	if err := db.AddSystemLog(1, ClassifyLog(msg), "error", "AI决策", msg, msg, "trace:1"); err != nil {
		t.Fatal(err)
	}
	if err := db.AddSystemLog(1, ClassifyLog(msg), "error", "AI决策", msg, msg, "trace:1"); err != nil {
		t.Fatal(err)
	}
	logs := db.ListSystemLogs(1, false, "llm_session", 10)
	if len(logs) != 1 {
		t.Fatalf("dedupe failed, got %d logs", len(logs))
	}
	stats := db.SystemLogStats(1, false)
	if stats["llm_session"] != 1 {
		t.Fatalf("stats=%v", stats)
	}
	if err := db.AddSystemLog(2, "system", "error", "test", "boom", "boom", ""); err != nil {
		t.Fatal(err)
	}
	if got := len(db.ListSystemLogs(1, false, "", 10)); got != 1 {
		t.Fatalf("user scope got %d", got)
	}
	if got := len(db.ListSystemLogs(1, true, "", 10)); got != 2 {
		t.Fatalf("admin scope got %d", got)
	}
}
