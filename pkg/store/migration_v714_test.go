package store

import (
	"path/filepath"
	"testing"
)

// TestCompactSchemaDropsLegacyObjects 验证紧凑 schema 不再包含旧版来源冗余列与 risk_profiles，
// 且基础来源种子数据可正常读取。
func TestMigrateV714Cleanup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "compact_schema.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, col := range []string{"weight", "quota_daily", "quota_note", "access_tier", "unit_cost", "billing_note"} {
		ok, err := db.hasColumn("data_sources", col)
		if err != nil {
			t.Fatalf("hasColumn %s: %v", col, err)
		}
		if ok {
			t.Fatalf("data_sources.%s should not exist in compact schema", col)
		}
	}
	var riskTable int
	if err := db.db.QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name='risk_profiles'`).Scan(&riskTable); err != nil {
		t.Fatal(err)
	}
	if riskTable != 0 {
		t.Fatalf("risk_profiles table should not exist in compact schema")
	}
	s, ok := db.GetDataSource("eastmoney-news")
	if !ok || s.Name == "" || s.Published != 1 {
		t.Fatalf("source seed data should be readable: %+v ok=%v", s, ok)
	}
}
