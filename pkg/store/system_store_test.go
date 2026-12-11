package store

import (
	"path/filepath"
	"testing"
)

func TestAdminSystemAuditReadonly(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "system.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.AdminPing(); err != nil {
		t.Fatalf("ping: %v", err)
	}
	stats := db.AdminSystemStats()
	if stats["schema_version"] != schemaVersion {
		t.Fatalf("schema=%v", stats["schema_version"])
	}
	if _, ok := stats["members"].(int); !ok {
		t.Fatalf("members type=%T", stats["members"])
	}

	diag := db.AdminDBDiagnostics()
	if ok, _ := diag["integrity_ok"].(bool); !ok {
		t.Fatalf("quick_check=%v", diag["quick_check"])
	}
	if n, _ := diag["orphan_total"].(int); n != 0 {
		t.Fatalf("fresh db orphan_total=%d", n)
	}
	if _, ok := diag["table_counts"].(map[string]int); !ok {
		t.Fatalf("table_counts type=%T", diag["table_counts"])
	}
}
