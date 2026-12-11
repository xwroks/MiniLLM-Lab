package store

import (
	"path/filepath"
	"testing"
)

func TestMarketSnapshotRoundTripAndPrune(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "snap.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := []MarketSnapshotRow{
		{Code: "sh600519", Name: "贵州茅台", Close: 1258.62, PrevClose: 1241.2, Pct: 1.4, Amount: 3.2e9, TotalCap: 1.57e12, FloatCap: 1.57e12, Turnover: 0.2, PE: 22.1, Industry: "白酒"},
		{Code: "sz000001", Name: "平安银行", Close: 12.3, PrevClose: 12.2, Pct: 0.8, Amount: 1.1e9, TotalCap: 2.4e11, FloatCap: 2.1e11, Turnover: 1.1, PE: 6.2, Industry: "银行"},
	}
	n, err := db.SaveMarketSnapshot("2026-12-09", rows)
	if err != nil || n != 2 {
		t.Fatalf("save n=%d err=%v", n, err)
	}

	got, err := db.MarketSnapshot("2026-12-09")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("rows=%d", len(got))
	}
	if got[0].Code != "sh600519" || got[0].Close != 1258.62 {
		t.Fatalf("unexpected first row: %+v", got[0])
	}
	if count, _ := db.MarketSnapshotCount("2026-12-09"); count != 2 {
		t.Fatalf("count=%d", count)
	}

	// 同日重复写入应覆盖而不是新增。
	rows[0].Close = 1260.0
	if _, err := db.SaveMarketSnapshot("2026-12-09", rows[:1]); err != nil {
		t.Fatal(err)
	}
	got, _ = db.MarketSnapshot("2026-12-09")
	if got[0].Close != 1260.0 {
		t.Fatalf("overwrite failed: %+v", got[0])
	}
	if len(got) != 2 {
		t.Fatalf("overwrite should not duplicate rows: %d", len(got))
	}

	if p, err := db.PruneMarketSnapshots("2026-12-10"); err != nil || p != 2 {
		t.Fatalf("prune=%d err=%v", p, err)
	}
}

func TestSourceAuditRoundTrip(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows := []SourceAuditRow{
		{Date: "2026-12-09", Code: "sh600519", Field: "close", Ours: 1258.62, Theirs: 1250.0, Diff: 0.0069},
		{Date: "2026-12-09", Code: "sz000001", Field: "close", Ours: 12.3, Theirs: 12.31, Diff: 0.0008},
	}
	if n, err := db.SaveSourceAudit(rows); err != nil || n != 2 {
		t.Fatalf("save n=%d err=%v", n, err)
	}
	if r, c, err := db.SourceAuditSummary("2026-12-09"); err != nil || r != 2 || c != 2 {
		t.Fatalf("summary rows=%d codes=%d err=%v", r, c, err)
	}
	// 幂等覆盖
	if _, err := db.SaveSourceAudit(rows[:1]); err != nil {
		t.Fatal(err)
	}
	if r, _, _ := db.SourceAuditSummary("2026-12-09"); r != 2 {
		t.Fatalf("duplicate audit inserted: rows=%d", r)
	}
}
