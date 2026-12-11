package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestF10CacheRoundTrip(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "f10.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	at := time.Now().Add(-time.Hour)
	if err := db.PutF10("sh600519", "financial", []byte(`{"eps":51.53}`), at); err != nil {
		t.Fatal(err)
	}
	entry, ok := db.GetF10("sh600519", "financial")
	if !ok {
		t.Fatal("entry should exist")
	}
	if string(entry.Payload) != `{"eps":51.53}` {
		t.Fatalf("payload=%s", entry.Payload)
	}
	if entry.FetchedAt.Unix() != at.Unix() {
		t.Fatalf("fetched_at mismatch: %v vs %v", entry.FetchedAt, at)
	}

	// 同键重复写入应覆盖，不产生第二行。
	if err := db.PutF10("sh600519", "financial", []byte(`{"eps":52.00}`), time.Now()); err != nil {
		t.Fatal(err)
	}
	entry, _ = db.GetF10("sh600519", "financial")
	if string(entry.Payload) != `{"eps":52.00}` {
		t.Fatalf("overwrite failed: %s", entry.Payload)
	}

	// 不同分区互不影响。
	if _, ok := db.GetF10("sh600519", "holders"); ok {
		t.Fatal("holders should be empty")
	}

	if n, err := db.PurgeF10(time.Now().Add(-30 * time.Minute)); err != nil || n != 0 {
		t.Fatalf("purge recent rows: n=%d err=%v", n, err)
	}
	if n, err := db.PurgeF10(time.Now().Add(time.Hour)); err != nil || n != 1 {
		t.Fatalf("purge all rows: n=%d err=%v", n, err)
	}
}
