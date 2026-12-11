package main

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/store"
	"aiguling/pkg/verify"
)

func TestSaveMismatchesWritesAuditOnce(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := &app{db: db}

	mism := []verify.Mismatch{{
		Code: "sh600519", Field: "close_tencent", Ours: 1258.62, Theirs: 1230.0, Diff: 0.0233,
	}}
	a.saveMismatches("2026-12-09", "腾讯", 2, 1, mism)

	rows, codes, err := db.SourceAuditSummary("2026-12-09")
	if err != nil || rows != 1 || codes != 1 {
		t.Fatalf("audit rows=%d codes=%d err=%v", rows, codes, err)
	}

	// 一致时不再写库，已有差异保留。
	a.saveMismatches("2026-12-09", "腾讯", 2, 2, nil)
	if rows, _, _ := db.SourceAuditSummary("2026-12-09"); rows != 1 {
		t.Fatalf("consistent run should not wipe audit, rows=%d", rows)
	}
}

func TestMatchedCountSkipsInvalid(t *testing.T) {
	ours := []verify.MarketRow{
		{Code: "sh600519", Close: 1258.62},
		{Code: "sz000001", Close: 12.3},
		{Code: "bj920000", Close: 9.63},
	}
	theirs := map[string]verify.DailyBar{
		"sh600519": {Code: "sh600519", Close: 1258.62},
		"sz000001": {Code: "sz000001", Close: 0}, // 无效价，不算匹配
	}
	if got := matchedCount(ours, theirs); got != 1 {
		t.Fatalf("matched=%d want 1", got)
	}
}
