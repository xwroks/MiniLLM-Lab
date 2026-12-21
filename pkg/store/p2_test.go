package store

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestArchiveMarketSnapshotsBefore(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "archive.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	for _, row := range []struct {
		date, code string
		pct        float64
	}{
		{"2024-01-02", "sh600000", 1.5},
		{"2024-01-02", "sz000001", -0.5},
		{"2026-12-18", "sh600519", 2.0},
	} {
		if _, err := db.db.Exec(`INSERT INTO market_daily(trade_date,code,name,close,prev_close,pct,amount,industry) VALUES(?,?,?,?,?,?,?,?)`,
			row.date, row.code, "测试", 10, 9, row.pct, 1000, "银行"); err != nil {
			t.Fatalf("seed snapshot: %v", err)
		}
	}
	if _, err := db.ArchiveMarketSnapshotsBefore("", t.TempDir()); err == nil {
		t.Fatal("empty cutoff should fail")
	}
	archiveDir := filepath.Join(t.TempDir(), "archive")
	res, err := db.ArchiveMarketSnapshotsBefore("2025-01-01", archiveDir)
	if err != nil {
		t.Fatalf("ArchiveMarketSnapshotsBefore: %v", err)
	}
	if res.Rows != 2 || res.Status != "deleted" || len(res.SHA256) != 64 || res.Bytes <= 0 {
		t.Fatalf("unexpected archive result: %+v", res)
	}
	full := filepath.Join(archiveDir, filepath.FromSlash(res.FilePath))
	f, err := os.Open(full)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer zr.Close()
	sc := bufio.NewScanner(zr)
	lines := 0
	for sc.Scan() {
		var row map[string]any
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatalf("bad jsonl line: %v", err)
		}
		if row["date"] == "" || row["code"] == "" {
			t.Fatalf("missing fields: %v", row)
		}
		lines++
	}
	if lines != 2 {
		t.Fatalf("archive lines=%d want 2", lines)
	}
	batches := db.RecentArchiveBatches(5)
	if len(batches) != 1 || batches[0].Status != "deleted" || batches[0].Rows != 2 || batches[0].SHA256 != res.SHA256 {
		t.Fatalf("unexpected batches: %+v", batches)
	}
	if n, _ := db.MarketSnapshotCount("2024-01-02"); n != 0 {
		t.Fatalf("old snapshots remain=%d", n)
	}
	if n, _ := db.MarketSnapshotCount("2026-12-18"); n != 1 {
		t.Fatalf("recent snapshots=%d want 1", n)
	}
	again, err := db.ArchiveMarketSnapshotsBefore("2025-01-01", archiveDir)
	if err != nil || again.Rows != 0 || again.Status != "empty" {
		t.Fatalf("second archive should be empty: %+v err=%v", again, err)
	}
}

func TestMarketSectorDailyReadModel(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "sector.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	if _, _, ok := db.MarketSectorDailyLatest("industry"); ok {
		t.Fatal("empty read model should not be found")
	}
	rows := []MarketSectorRow{
		{Name: "银行", Pct: 1.2, Amount: 100, Count: 10, Up: 8, Down: 2, Leader: "平安银行", LeaderCode: "sz000001"},
		{Name: "半导体", Pct: -0.5, Amount: 200, Count: 20, Up: 5, Down: 15, Leader: "中芯国际", LeaderCode: "sh688981"},
	}
	if err := db.SaveMarketSectorDaily("2026-12-18", "industry", rows); err != nil {
		t.Fatalf("save sector read model: %v", err)
	}
	date, got, ok := db.MarketSectorDailyLatest("industry")
	if !ok || date != "2026-12-18" || len(got) != 2 || got[0].Name != "银行" {
		t.Fatalf("latest sector read model: date=%s rows=%+v ok=%v", date, got, ok)
	}
	// 同日期重复写入必须覆盖而不是重复累积。
	if err := db.SaveMarketSectorDaily("2026-12-18", "industry", rows[:1]); err != nil {
		t.Fatalf("overwrite sector read model: %v", err)
	}
	_, got2, _ := db.MarketSectorDailyLatest("industry")
	if len(got2) != 1 {
		t.Fatalf("overwrite rows=%d want 1", len(got2))
	}
	if _, _, ok := db.MarketSectorDailyLatest("concept"); ok {
		t.Fatal("concept should be empty")
	}
}

func TestDBCapacitySnapshotAndEvaluate(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "capacity.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	cap := db.DBCapacitySnapshot()
	if cap.Driver != "sqlite" || cap.TableCount == 0 || len(cap.TopTables) == 0 || cap.CheckedAt == "" {
		t.Fatalf("unexpected capacity: %+v", cap)
	}
	th := CapacityThresholds{WarnBytes: 1, CritBytes: 1 << 40, TableWarnBytes: 1 << 62, FreeRatioWarn: 1, FreeMinBytes: 1 << 62}
	findings := EvaluateCapacity(cap, th)
	if len(findings) != 1 || findings[0].Level != "warn" || findings[0].Title != "数据库容量预警" {
		t.Fatalf("findings=%+v", findings)
	}
	if _, err := db.db.Exec(`INSERT INTO events(namespace,kind,level,category,title,detail,status,created_at) VALUES('admin','admin_alert','info','test','x','y','open',?)`, time.Now().Format(time.RFC3339)); err != nil {
		t.Fatalf("alert table not ready: %v", err)
	}
}
