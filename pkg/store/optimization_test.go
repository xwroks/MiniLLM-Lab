package store

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLargeTextCompression(t *testing.T) {
	small := "small json"
	if got := encodeLargeText(small); got != small {
		t.Fatalf("small text should stay unchanged, got %q", got)
	}
	large := `{"items":[` + strings.Repeat(`{"code":"sh600519","reason":"重复的结构化决策上下文"},`, 80) + `]}`
	enc := encodeLargeText(large)
	if !strings.HasPrefix(enc, compressedTextPrefix) {
		t.Fatalf("large text not compressed: %q", enc[:20])
	}
	if len(enc) >= len(large) {
		t.Fatalf("compressed len=%d not smaller than %d", len(enc), len(large))
	}
	if got := decodeLargeText(enc); got != large {
		t.Fatalf("roundtrip mismatch")
	}
	if got := decodeLargeText(large); got != large {
		t.Fatalf("legacy plain json should pass through")
	}
}

func TestSaveMarketDailyFromSnapshot(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "marketstat.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	if err := db.SaveMarketDaily(MarketDailyStat{Date: "2026-12-18", Up: 1, Down: 1, Flat: 0, Temperature: 66, Broken: 3, Amount: 1}); err != nil {
		t.Fatalf("seed daily: %v", err)
	}
	rows := []MarketSnapshotRow{
		{Code: "sh600000", Pct: 10.0, Amount: 100},
		{Code: "sh600001", Pct: -10.0, Amount: 200},
		{Code: "sh600002", Pct: 0, Amount: 300},
	}
	if err := db.SaveMarketDailyFromSnapshot("2026-12-18", rows); err != nil {
		t.Fatalf("SaveMarketDailyFromSnapshot: %v", err)
	}
	// 直接查询当日统计验证覆盖结果；PreviousMarketDaily 不含今天。
	var date string
	var up, down, flat, lu, ld, temp int
	if err := db.db.QueryRow(`SELECT bucket_date,json_extract(data_json,'$.up'),json_extract(data_json,'$.down'),json_extract(data_json,'$.flat'),json_extract(data_json,'$.limit_up'),json_extract(data_json,'$.limit_down'),json_extract(data_json,'$.temperature') FROM app_state WHERE namespace='read.market_daily' AND owner_id=0 AND bucket_date=? AND ref_key=''`, "2026-12-18").
		Scan(&date, &up, &down, &flat, &lu, &ld, &temp); err != nil {
		t.Fatalf("read daily stat: %v", err)
	}
	if up != 1 || down != 1 || flat != 1 || lu != 1 || ld != 1 {
		t.Fatalf("counts up=%d down=%d flat=%d lu=%d ld=%d", up, down, flat, lu, ld)
	}
	if temp != 66 {
		t.Fatalf("temperature overwritten: got %d want 66", temp)
	}
	var amount float64
	_ = db.db.QueryRow(`SELECT json_extract(data_json,'$.amount') FROM app_state WHERE namespace='read.market_daily' AND owner_id=0 AND bucket_date=? AND ref_key=''`, "2026-12-18").Scan(&amount)
	if amount != 600 {
		t.Fatalf("amount=%v want 600", amount)
	}
}

func TestPruneOperationalData(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "retention.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.Local)
	if _, err := db.db.Exec(`INSERT INTO events(namespace,kind,user_id,title,status,summary,created_at) VALUES('system','login',1,'u','success','old','2025-01-01T00:00:00+08:00')`); err != nil {
		t.Fatalf("insert old login: %v", err)
	}
	if _, err := db.db.Exec(`INSERT INTO events(namespace,kind,user_id,title,status,summary,created_at) VALUES('system','login',1,'u','success','new','2026-12-18T00:00:00+08:00')`); err != nil {
		t.Fatalf("insert new login: %v", err)
	}
	removed, err := db.PruneOperationalData(now)
	if err != nil {
		t.Fatalf("PruneOperationalData: %v", err)
	}
	if removed["events/system/login"] != 1 {
		t.Fatalf("removed=%v", removed)
	}
	var remain int
	_ = db.db.QueryRow(`SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='login'`).Scan(&remain)
	if remain != 1 {
		t.Fatalf("remaining=%d want 1", remain)
	}
}
