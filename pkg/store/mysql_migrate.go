package store

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

// mysqlMigration 定义 MySQL 专属的版本化结构迁移。
// OpenMySQL 只执行静态建表 DDL，存量库的字段类型与索引变更必须在这里登记。
type mysqlMigration struct {
	ID    string
	Note  string
	Apply func(*sql.DB) error
}

// legacyMySQLMigration 判断是否属于已并入静态 schema 的历史迁移（01-10）。
// 这些迁移只在全新库登记标记，不再重复执行；11 及之后的迁移全部按标记自动执行。
func legacyMySQLMigration(id string) bool {
	return id <= "20261221_10_rebuild_23_tables"
}

var mysqlSchemaMigrations = []mysqlMigration{
	{
		ID:    "20261219_01_schema_compact_types",
		Note:  "收紧 LONGTEXT 字段类型，日期/时间/枚举/短文本改为紧凑类型",
		Apply: applyMySQLSchemaCompactTypes,
	},
	{
		ID:    "20261219_02_query_indexes",
		Note:  "补充按用户/日期、时间与审计查询的联合索引",
		Apply: applyMySQLOptimizationIndexes,
	},
	{
		ID:    "20261219_03_compress_large_text",
		Note:  "压缩历史 ai_traces.raw_json 与 daily_reviews 大 JSON 字段",
		Apply: applyMySQLLargeTextCompression,
	},
	{
		ID:    "20261219_04_backfill_market_daily_stats",
		Note:  "从历史收盘快照回填 market_daily_stats 聚合表",
		Apply: applyMySQLBackfillMarketDailyStats,
	},
	{
		ID:    "20261219_05_reclaim_tablespace",
		Note:  "重建仍有大量空闲页的表，回收压缩/类型收紧后的磁盘空间",
		Apply: applyMySQLReclaimTablespace,
	},
	{
		ID:    "20261219_06_partition_market_snapshots",
		Note:  "market_snapshots 按年 RANGE 分区，配合冷热归档降低历史扫描与清理成本",
		Apply: applyMySQLPartitionMarketSnapshots,
	},
	{
		ID:    "20261219_07_compact_32_tables",
		Note:  "将 77 表历史数据搬迁合并到 32 表紧凑 schema 并下线旧表",
		Apply: applyMySQLCompact32Migration,
	},
	{
		ID:    "20261221_08_compact_schema_align",
		Note:  "对齐紧凑 schema 的列类型/默认值与索引，清理重复索引",
		Apply: applyMySQLCompactSchemaAlign,
	},
	{
		ID:    "20261221_09_merge_rankings_and_2fa",
		Note:  "将 daily_rankings 合并入 ledger、admin_2fa 合并入 users，收敛为 30 表",
		Apply: applyMySQLMergeRankingsAnd2FA,
	},
	{
		ID:    "20261221_10_rebuild_23_tables",
		Note:  "全量收敛为 23 表：合并 app_state/market_daily/events 与 meta 迁移记录，下线旧表",
		Apply: applyMySQLRebuild23Tables,
	},
	{
		ID:    "20261224_11_drop_param_ai_json",
		Note:  "移除已下线的参数AI状态列 auto_state.param_ai_json",
		Apply: applyMySQLDropParamAIJSON,
	},
	{
		ID:    "20261229_12_position_line",
		Note:  "positions 增加策略线标签 line(core/satellite)",
		Apply: applyMySQLAddPositionLine,
	},
	{
		ID:    "20261229_13_backfill_orders_filled_at",
		Note:  "用成交明细时间回填历史已成交订单缺失的 filled_at",
		Apply: applyMySQLBackfillOrdersFilledAt,
	},
}

// runMySQLMigrations 在静态 schema 初始化之后执行尚未应用的 MySQL 结构迁移。
// v7.28 起迁移记录统一保存在 meta(`migration:<id>`)，旧 schema_migrations 会导入后删除；
// 历史 01-09 迁移已并入当前静态 schema，在新库上仅登记为已收敛，不再重复执行。
func runMySQLMigrations(db *sql.DB) error {
	now := time.Now().Format(time.RFC3339)
	applied := map[string]bool{}
	if mysqlTableExists(db, "schema_migrations") {
		rows, err := db.Query(`SELECT id,applied_at FROM schema_migrations`)
		if err != nil {
			return fmt.Errorf("read schema_migrations: %w", err)
		}
		type marker struct{ id, at string }
		var markers []marker
		for rows.Next() {
			var m marker
			var at sql.NullString
			if err := rows.Scan(&m.id, &at); err != nil {
				_ = rows.Close()
				return err
			}
			m.at = at.String
			markers = append(markers, m)
		}
		_ = rows.Close()
		for _, m := range markers {
			if _, err := db.Exec("INSERT INTO meta(`key`,value,updated_at) VALUES(?,?,?) ON DUPLICATE KEY UPDATE value=VALUES(value),updated_at=VALUES(updated_at)",
				"migration:"+m.id, m.at, m.at); err != nil {
				return fmt.Errorf("import migration marker %s: %w", m.id, err)
			}
			applied[m.id] = true
		}
	}
	rows, err := db.Query("SELECT `key` FROM meta WHERE `key` LIKE 'migration:%'")
	if err != nil {
		return fmt.Errorf("read meta migrations: %w", err)
	}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			_ = rows.Close()
			return err
		}
		applied[strings.TrimPrefix(key, "migration:")] = true
	}
	_ = rows.Close()
	for _, m := range mysqlSchemaMigrations {
		if applied[m.ID] {
			continue
		}
		if !legacyMySQLMigration(m.ID) {
			if m.Apply == nil {
				return fmt.Errorf("mysql migration %s: missing apply function", m.ID)
			}
			if err := m.Apply(db); err != nil {
				return fmt.Errorf("mysql migration %s: %w", m.ID, err)
			}
			log.Printf("[迁移] MySQL 已应用 %s：%s", m.ID, m.Note)
		}
		if _, err := db.Exec("INSERT INTO meta(`key`,value,updated_at) VALUES(?,?,?) ON DUPLICATE KEY UPDATE value=VALUES(value),updated_at=VALUES(updated_at)",
			"migration:"+m.ID, now, now); err != nil {
			return fmt.Errorf("record mysql migration %s: %w", m.ID, err)
		}
	}
	_, _ = db.Exec(`DROP TABLE IF EXISTS schema_migrations`)
	_, _ = db.Exec("INSERT INTO meta(`key`,value,updated_at) VALUES('schema_version','37',?) ON DUPLICATE KEY UPDATE value='37',updated_at=VALUES(updated_at)", now)
	return nil
}

// applyMySQLDropParamAIJSON 删除已下线的 auto_state.param_ai_json 冗余列。
func applyMySQLDropParamAIJSON(db *sql.DB) error {
	cols, err := mysqlTableColumnTypes(db, "auto_state")
	if err != nil {
		return fmt.Errorf("read auto_state columns: %w", err)
	}
	if _, ok := cols["param_ai_json"]; !ok {
		return nil
	}
	if _, err := db.Exec("ALTER TABLE auto_state DROP COLUMN param_ai_json"); err != nil {
		return fmt.Errorf("drop auto_state.param_ai_json: %w", err)
	}
	log.Printf("[迁移] 已移除 auto_state.param_ai_json")
	return nil
}

func normalizeMySQLType(s string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

func mysqlTableColumnTypes(db *sql.DB, table string) (map[string]string, error) {
	rows, err := db.Query(
		`SELECT column_name, column_type FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name=?`,
		table,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			return nil, err
		}
		out[strings.ToLower(name)] = typ
	}
	return out, rows.Err()
}

func applyMySQLSchemaCompactTypes(db *sql.DB) error {
	changedTables := 0
	for _, group := range mysqlSchemaAlterGroups {
		cur, err := mysqlTableColumnTypes(db, group.Table)
		if err != nil {
			return fmt.Errorf("read columns %s: %w", group.Table, err)
		}
		clauses := make([]string, 0, len(group.Columns))
		for _, spec := range group.Columns {
			if normalizeMySQLType(cur[strings.ToLower(spec.Column)]) == normalizeMySQLType(spec.TargetType) {
				continue
			}
			clauses = append(clauses, "MODIFY COLUMN "+spec.Definition)
		}
		if len(clauses) == 0 {
			continue
		}
		stmt := "ALTER TABLE `" + strings.ReplaceAll(group.Table, "`", "``") + "` " + strings.Join(clauses, ", ")
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("alter %s: %w", group.Table, err)
		}
		changedTables++
	}
	log.Printf("[迁移] MySQL 字段类型收紧完成：%d 张表", changedTables)
	return nil
}

func mysqlIndexExists(db *sql.DB, table, name string) (bool, error) {
	var n int
	err := db.QueryRow(
		`SELECT COUNT(1) FROM information_schema.statistics WHERE table_schema=DATABASE() AND table_name=? AND index_name=?`,
		table, name,
	).Scan(&n)
	return n > 0, err
}

func applyMySQLBackfillOrdersFilledAt(db *sql.DB) error {
	res, err := db.Exec("UPDATE orders o JOIN (SELECT order_id, MIN(time) AS first_time FROM trades WHERE order_id > 0 GROUP BY order_id) t ON t.order_id=o.id SET o.filled_at=t.first_time WHERE (o.filled_at IS NULL OR o.filled_at='') AND o.filled_shares>0 AND t.first_time<>''")
	if err != nil {
		return fmt.Errorf("backfill orders.filled_at: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("[迁移] 历史订单 filled_at 回填完成：%d 条", n)
	}
	return nil
}

func applyMySQLAddPositionLine(db *sql.DB) error {
	cur, err := mysqlTableColumnTypes(db, "positions")
	if err != nil {
		return fmt.Errorf("read positions columns: %w", err)
	}
	if _, ok := cur["line"]; ok {
		return nil
	}
	if _, err := db.Exec("ALTER TABLE `positions` ADD COLUMN `line` VARCHAR(16) NOT NULL DEFAULT '' AFTER `reduce_count`"); err != nil {
		return fmt.Errorf("add positions.line: %w", err)
	}
	return nil
}

func applyMySQLOptimizationIndexes(db *sql.DB) error {
	created := 0
	for _, ix := range mysqlOptimizationIndexes {
		// 紧凑 schema 新库不存在旧表（如 ai_traces），对应历史索引直接跳过。
		if !mysqlTableExists(db, ix.Table) {
			continue
		}
		ok, err := mysqlIndexExists(db, ix.Table, ix.Name)
		if err != nil {
			return fmt.Errorf("check index %s: %w", ix.Name, err)
		}
		if ok {
			continue
		}
		if _, err := db.Exec(ix.DDL); err != nil {
			return fmt.Errorf("create index %s: %w", ix.Name, err)
		}
		created++
	}
	log.Printf("[迁移] MySQL 查询索引补充完成：新增 %d 个", created)
	return nil
}

// applyMySQLLargeTextCompression 对历史未压缩的大字段做一次压缩，格式与写入层一致。
func applyMySQLLargeTextCompression(db *sql.DB) error {
	compressed := 0
	type item struct {
		id  int64
		val string
	}
	var updates []item
	// 紧凑 schema 新库没有 ai_traces（轨迹已并入 ai_runs，raw_json 写入时即压缩），无需回扫。
	if mysqlTableExists(db, "ai_traces") {
		rows, err := db.Query(`SELECT id, raw_json FROM ai_traces WHERE raw_json NOT LIKE 'gz:v1:%' AND CHAR_LENGTH(raw_json)>=512`)
		if err != nil {
			return fmt.Errorf("read ai_traces raw_json: %w", err)
		}
		for rows.Next() {
			var it item
			if err := rows.Scan(&it.id, &it.val); err != nil {
				_ = rows.Close()
				return fmt.Errorf("scan ai_traces raw_json: %w", err)
			}
			if enc := encodeLargeText(it.val); enc != it.val {
				it.val = enc
				updates = append(updates, it)
			}
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, it := range updates {
			if _, err := db.Exec(`UPDATE ai_traces SET raw_json=? WHERE id=?`, it.val, it.id); err != nil {
				return fmt.Errorf("compress ai_traces id=%d: %w", it.id, err)
			}
			compressed++
		}
	}

	cols := []string{"trading_json", "decisions_json", "data_json", "logs_json", "assessment_json", "prior_context"}
	colExpr := strings.Join(cols, ",")
	drows, err := db.Query(`SELECT user_id,date,` + colExpr + ` FROM daily_reviews`)
	if err != nil {
		return fmt.Errorf("read daily_reviews: %w", err)
	}
	defer drows.Close()
	type reviewRow struct {
		uid  int64
		date string
		vals []string
	}
	var rUpdates []reviewRow
	for drows.Next() {
		rr := reviewRow{vals: make([]string, len(cols))}
		dest := []any{&rr.uid, &rr.date}
		for i := range cols {
			dest = append(dest, &rr.vals[i])
		}
		if err := drows.Scan(dest...); err != nil {
			return fmt.Errorf("scan daily_reviews: %w", err)
		}
		changed := false
		for i, v := range rr.vals {
			if enc := encodeLargeText(v); enc != v {
				rr.vals[i] = enc
				changed = true
			}
		}
		if changed {
			rUpdates = append(rUpdates, rr)
		}
	}
	if err := drows.Err(); err != nil {
		return err
	}
	for _, rr := range rUpdates {
		set := make([]string, 0, len(cols))
		args := make([]any, 0, len(cols)+2)
		for i, c := range cols {
			set = append(set, c+"=?")
			args = append(args, rr.vals[i])
		}
		args = append(args, rr.uid, rr.date)
		if _, err := db.Exec(`UPDATE daily_reviews SET `+strings.Join(set, ",")+` WHERE user_id=? AND date=?`, args...); err != nil {
			return fmt.Errorf("compress daily_reviews %d/%s: %w", rr.uid, rr.date, err)
		}
		compressed++
	}
	log.Printf("[迁移] 历史大字段压缩完成：%d 条", compressed)
	return nil
}

// applyMySQLBackfillMarketDailyStats 从市场快照补齐按日聚合表，已有温度/炸板字段保留。
func applyMySQLBackfillMarketDailyStats(db *sql.DB) error {
	if !mysqlTableExists(db, "market_daily_stats") {
		log.Printf("[迁移] 紧凑 schema 无 market_daily_stats，跳过旧口径回填")
		return nil
	}
	_, err := db.Exec(`INSERT INTO market_daily_stats
		(date,up,down,flat,limit_up,limit_down,broken,amount,temperature,created_at)
		SELECT date,
			SUM(CASE WHEN pct>0 THEN 1 ELSE 0 END),
			SUM(CASE WHEN pct<0 THEN 1 ELSE 0 END),
			SUM(CASE WHEN pct=0 THEN 1 ELSE 0 END),
			SUM(CASE WHEN pct>=9.8 THEN 1 ELSE 0 END),
			SUM(CASE WHEN pct<=-9.8 THEN 1 ELSE 0 END),
			0, COALESCE(SUM(amount),0), 0, ?
		FROM market_snapshots GROUP BY date
		ON DUPLICATE KEY UPDATE
			up=VALUES(up),down=VALUES(down),flat=VALUES(flat),
			limit_up=VALUES(limit_up),limit_down=VALUES(limit_down),amount=VALUES(amount)`,
		time.Now().Format("2006-01-02 15:04:05"))
	if err != nil {
		return fmt.Errorf("backfill market_daily_stats: %w", err)
	}
	log.Printf("[迁移] market_daily_stats 已从历史快照回填")
	return nil
}

// applyMySQLReclaimTablespace 对空闲页超过 1MB 的表执行 OPTIMIZE TABLE，回收压缩后未释放的 InnoDB 页。
func applyMySQLReclaimTablespace(db *sql.DB) error {
	rows, err := db.Query(`SELECT table_name FROM information_schema.tables
		WHERE table_schema=DATABASE() AND table_type='BASE TABLE' AND data_free > 1048576 ORDER BY data_free DESC`)
	if err != nil {
		return fmt.Errorf("list tables to optimize: %w", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil && name != "" {
			tables = append(tables, name)
		}
	}
	_ = rows.Close()
	for _, name := range tables {
		safe := strings.ReplaceAll(name, "`", "``")
		if _, err := db.Exec("OPTIMIZE TABLE `" + safe + "`"); err != nil {
			return fmt.Errorf("optimize %s: %w", name, err)
		}
	}
	log.Printf("[迁移] 已重建 %d 张空闲页较多的表: %v", len(tables), tables)
	return nil
}

// applyMySQLPartitionMarketSnapshots 将全市场收盘快照表按年分区（幂等）。
func applyMySQLPartitionMarketSnapshots(db *sql.DB) error {
	var partitioned int
	if err := db.QueryRow(`SELECT COUNT(1) FROM information_schema.partitions
		WHERE table_schema=DATABASE() AND table_name='market_snapshots' AND partition_name IS NOT NULL`).Scan(&partitioned); err != nil {
		return fmt.Errorf("inspect market_snapshots partitions: %w", err)
	}
	if partitioned > 0 {
		return nil
	}
	_, err := db.Exec(`ALTER TABLE market_snapshots PARTITION BY RANGE COLUMNS(date) (
		PARTITION p2024 VALUES LESS THAN ('2025-01-01'),
		PARTITION p2025 VALUES LESS THAN ('2026-01-01'),
		PARTITION p2026 VALUES LESS THAN ('2027-01-01'),
		PARTITION p2027 VALUES LESS THAN ('2028-01-01'),
		PARTITION p2028 VALUES LESS THAN ('2029-01-01'),
		PARTITION p2029 VALUES LESS THAN ('2030-01-01'),
		PARTITION p2030 VALUES LESS THAN ('2031-01-01'),
		PARTITION pmax VALUES LESS THAN (MAXVALUE)
	)`)
	if err != nil {
		return fmt.Errorf("partition market_snapshots: %w", err)
	}
	log.Printf("[迁移] market_snapshots 已按年 RANGE 分区（p2024..p2030 + pmax）")
	return nil
}
