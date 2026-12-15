package store

import (
	"path/filepath"
	"testing"
)

// TestMigrateV714Cleanup 模拟旧库：先人为补回已下线的来源列与 risk_profiles 表，
// 再重新 OpenSQLite，确认清理迁移会删除无用列/表且保留来源数据。
func TestMigrateV714Cleanup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy_v714.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, ddl := range []string{
		`ALTER TABLE data_sources ADD COLUMN weight REAL NOT NULL DEFAULT 1`,
		`ALTER TABLE data_sources ADD COLUMN quota_daily INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE data_sources ADD COLUMN quota_note TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE data_sources ADD COLUMN access_tier TEXT NOT NULL DEFAULT 'free'`,
		`ALTER TABLE data_sources ADD COLUMN unit_cost REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE data_sources ADD COLUMN billing_note TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE risk_profiles (id INTEGER PRIMARY KEY AUTOINCREMENT, version TEXT NOT NULL UNIQUE, name TEXT NOT NULL DEFAULT '', params_json TEXT NOT NULL DEFAULT '{}', active INTEGER NOT NULL DEFAULT 0, note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL)`,
		`INSERT INTO risk_profiles(version,params_json,active,created_at) VALUES('legacy-v1','{"top_n":5}',1,'2026-01-01T00:00:00Z')`,
	} {
		if _, err := db.db.Exec(ddl); err != nil {
			t.Fatalf("prepare legacy schema %q: %v", ddl, err)
		}
	}
	db.Close()

	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("reopen migrated db: %v", err)
	}
	defer db2.Close()
	for _, col := range []string{"weight", "quota_daily", "quota_note", "access_tier", "unit_cost", "billing_note"} {
		ok, err := db2.hasColumn("data_sources", col)
		if err != nil {
			t.Fatalf("hasColumn %s: %v", col, err)
		}
		if ok {
			t.Fatalf("data_sources.%s should be dropped by v7.14 cleanup", col)
		}
	}
	var riskTable int
	if err := db2.db.QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name='risk_profiles'`).Scan(&riskTable); err != nil {
		t.Fatal(err)
	}
	if riskTable != 0 {
		t.Fatalf("risk_profiles table should be dropped")
	}
	s, ok := db2.GetDataSource("eastmoney-news")
	if !ok || s.Name == "" || s.Published != 1 {
		t.Fatalf("source seed data should survive cleanup: %+v ok=%v", s, ok)
	}
}
