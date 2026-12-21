package store

import "database/sql"

// applyMySQLCompactSchemaAlign 将存量 32 表库与当前代码 schema 完全对齐：
// 1) 收紧旧表遗留的 TEXT/MEDIUMTEXT 类型差异（如 auto_runs.rejects_json 等）；
// 2) 补齐旧库缺失的列默认值、修正 schema_migrations 列长度；
// 3) 删除已被主键覆盖或不再使用的冗余索引。
func applyMySQLCompactSchemaAlign(db *sql.DB) error {
	if err := applyMySQLSchemaCompactTypes(db); err != nil {
		return err
	}
	alters := []string{
		"ALTER TABLE auto_runs MODIFY COLUMN started_at VARCHAR(32) NOT NULL DEFAULT '', MODIFY COLUMN status VARCHAR(64) NOT NULL DEFAULT '', MODIFY COLUMN `trigger` VARCHAR(64) NOT NULL DEFAULT ''",
		"ALTER TABLE schema_migrations MODIFY COLUMN id VARCHAR(191) NOT NULL, MODIFY COLUMN note VARCHAR(512) NOT NULL DEFAULT ''",
		"ALTER TABLE user_llm MODIFY COLUMN provider VARCHAR(128) NOT NULL DEFAULT '', MODIFY COLUMN web_search BIGINT NOT NULL DEFAULT 0",
	}
	for _, stmt := range alters {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	obsoleteIndexes := []struct {
		table string
		name  string
	}{
		// 与 daily_reviews 主键 (user_id,date) 完全重复
		{"daily_reviews", "idx_daily_reviews_user"},
		// 当前查询不存在仅按 code 访问 market_snapshots 的路径，(date,code) 主键已覆盖
		{"market_snapshots", "idx_snapshot_code"},
	}
	for _, ix := range obsoleteIndexes {
		ok, err := mysqlIndexExists(db, ix.table, ix.name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if _, err := db.Exec("DROP INDEX " + ix.name + " ON " + ix.table); err != nil {
			return err
		}
	}
	return nil
}
