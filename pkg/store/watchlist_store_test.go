package store

import (
	"path/filepath"
	"testing"
)

func TestWatchlistIsPerUser(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "watch.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	usr1, err := db.CreateUser("u1", "h", "s", "u1", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	usr2, err := db.CreateUser("u2", "h", "s", "u2", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	if got := db.LoadWatchlist(usr1.ID); len(got) != 0 {
		t.Fatalf("fresh watchlist=%v", got)
	}
	if err := db.ReplaceWatchlist(usr1.ID, []string{"sh600036", "sz000001"}); err != nil {
		t.Fatal(err)
	}
	if err := db.MarkWatchlistInitialized(usr1.ID); err != nil {
		t.Fatal(err)
	}
	if !db.WatchlistInitialized(usr1.ID) || db.WatchlistInitialized(usr2.ID) {
		t.Fatal("initialized 标记不正确")
	}
	if err := db.ReplaceWatchlist(usr2.ID, []string{"sh601318"}); err != nil {
		t.Fatal(err)
	}
	w1 := db.LoadWatchlist(usr1.ID)
	w2 := db.LoadWatchlist(usr2.ID)
	if len(w1) != 2 || len(w2) != 1 || w2[0] != "sh601318" {
		t.Fatalf("u1=%v u2=%v", w1, w2)
	}
	// 替换必须幂等且不影响其他用户。
	if err := db.ReplaceWatchlist(usr1.ID, []string{"sh600000"}); err != nil {
		t.Fatal(err)
	}
	if got := db.LoadWatchlist(usr1.ID); len(got) != 1 || got[0] != "sh600000" {
		t.Fatalf("replace got=%v", got)
	}
	if got := db.LoadWatchlist(usr2.ID); len(got) != 1 || got[0] != "sh601318" {
		t.Fatalf("user2 leaked=%v", got)
	}
}

func TestSchemaVersionTen(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var v string
	if err := db.db.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != schemaVersion {
		t.Fatalf("schema_version=%s", v)
	}
	var name string
	for _, table := range []string{"user_states", "read_models", "decisions", "system_events", "admin_ops", "ai_runs", "llm_budgets"} {
		if err := db.db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name); err != nil {
			t.Fatalf("%s missing: %v", table, err)
		}
	}
	for _, legacy := range []string{"user_watchlist", "admin_user_notes", "user_login_events", "admin_alerts", "admin_jobs", "rank_anomaly_reviews", "market_source_events", "user_deletions"} {
		if err := db.db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, legacy).Scan(&name); err == nil {
			t.Fatalf("legacy table %s should not exist in compact schema", legacy)
		}
	}
}
