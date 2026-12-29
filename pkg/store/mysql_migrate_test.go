package store

import "testing"

func TestLegacyMySQLMigrationClassification(t *testing.T) {
	if !legacyMySQLMigration("20261219_01_schema_compact_types") {
		t.Fatal("01 migration should be legacy")
	}
	if !legacyMySQLMigration("20261221_10_rebuild_23_tables") {
		t.Fatal("10 migration should be legacy")
	}
	if legacyMySQLMigration("20261224_11_drop_param_ai_json") {
		t.Fatal("11 migration must execute automatically")
	}
	if legacyMySQLMigration("20261229_12_position_line") || legacyMySQLMigration("20261229_13_backfill_orders_filled_at") {
		t.Fatal("20261229 migrations must execute automatically")
	}
	if legacyMySQLMigration("20270101_14_future_migration") {
		t.Fatal("future migrations must execute automatically")
	}
	for _, m := range mysqlSchemaMigrations {
		if !legacyMySQLMigration(m.ID) && m.Apply == nil {
			t.Fatalf("non-legacy migration %s missing Apply", m.ID)
		}
	}
}
