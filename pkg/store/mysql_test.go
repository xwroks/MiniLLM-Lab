package store

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTranslateMySQL(t *testing.T) {
	cases := []struct {
		in   string
		want []string
		deny []string
	}{
		{
			in:   "INSERT INTO meta(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value",
			want: []string{"meta(`key`,value)", "ON DUPLICATE KEY UPDATE", "VALUES(`value`)"},
			deny: []string{"ON CONFLICT", "excluded."},
		},
		{
			in:   "INSERT INTO ledger(user_id, date, rank, score) VALUES(?,?,?,?) ON CONFLICT(user_id, date) DO UPDATE SET rank=excluded.rank, score=excluded.score",
			want: []string{"`rank`", "ON DUPLICATE KEY UPDATE", "score=VALUES(`score`)"},
			deny: []string{"ON CONFLICT"},
		},
		{
			in:   "INSERT OR IGNORE INTO user_watchlist(user_id, code) VALUES(?,?)",
			want: []string{"INSERT IGNORE INTO user_watchlist"},
		},
		{
			in:   "INSERT INTO x(a) VALUES(?) ON CONFLICT(a) DO NOTHING",
			want: []string{"INSERT IGNORE INTO x(a) VALUES(?)"},
			deny: []string{"ON CONFLICT"},
		},
		{
			in:   "INSERT OR REPLACE INTO x(a) VALUES(?)",
			want: []string{"REPLACE INTO x(a) VALUES(?)"},
		},
		{
			in:   "SELECT CAST(strftime('%w',substr(e.created_at,1,19)) AS INTEGER) AS w, CAST(strftime('%H',substr(e.created_at,1,19)) AS INTEGER) AS h FROM user_login_events e",
			want: []string{"(DAYOFWEEK(e.created_at)-1) AS w", "HOUR(e.created_at) AS h"},
			deny: []string{"strftime", "AS INTEGER"},
		},
		{
			in:   "SELECT COUNT(1) FROM trades WHERE substr(time,1,10)=date('now','localtime')",
			want: []string{"CURDATE()"},
		},
		{
			in:   "SELECT COUNT(1) FROM trades WHERE substr(time,1,10)>=date('now','localtime','-6 days')",
			want: []string{"DATE_SUB(CURDATE(), INTERVAL 6 DAY)"},
		},
		{
			in:   "PRAGMA table_info(users)",
			want: []string{"information_schema.columns", "table_name='users'"},
		},
		{
			in:   "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name",
			want: []string{"information_schema.tables", "AS sqlite_master"},
			deny: []string{"FROM sqlite_master WHERE"},
		},
		{
			in:   "CREATE INDEX IF NOT EXISTS idx_x ON x(a)",
			want: []string{"CREATE INDEX idx_x ON x(a)"},
		},
		{
			in:   "SELECT * FROM orders WHERE user_id=? FOR UPDATE",
			want: []string{"FROM orders", "FOR UPDATE"},
		},
		{
			in:   "SELECT printf('%.2f',a.cash) AS detail FROM accounts a",
			want: []string{"CAST(CAST(ROUND(a.cash,2) AS DECIMAL(20,2)) AS CHAR) AS detail"},
			deny: []string{"printf"},
		},
		{
			in:   "SELECT u.id FROM users u WHERE CAST(u.id AS TEXT)=? AND created_at<datetime('now')",
			want: []string{"CAST(u.id AS CHAR)=?", "created_at<NOW()"},
			deny: []string{"AS TEXT", "datetime('now')"},
		},
		{
			in:   "SELECT 'rank' AS label, a.rank FROM ledger a ORDER BY a.rank DESC",
			want: []string{"'rank' AS label", "a.`rank`", "a.`rank` DESC"},
		},
	}
	for _, tc := range cases {
		got := translateMySQL(tc.in)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("translate(%q)\n got: %s\nwant substring: %s", tc.in, got, w)
			}
		}
		for _, d := range tc.deny {
			if strings.Contains(got, d) {
				t.Errorf("translate(%q)\n got: %s\nunexpected substring: %s", tc.in, got, d)
			}
		}
	}
}

func TestMySQLIntegration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("AIGULING_TEST_MYSQL_DSN"))
	if dsn == "" {
		t.Skip("set AIGULING_TEST_MYSQL_DSN to run MySQL integration test")
	}
	mc, err := normalizeMySQLConfig(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	dbName := mc.DBName
	admin := mc.Clone()
	admin.DBName = ""
	adminDB, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		t.Fatalf("open admin: %v", err)
	}
	if _, err := adminDB.Exec("DROP DATABASE IF EXISTS `" + strings.ReplaceAll(dbName, "`", "``") + "`"); err != nil {
		t.Fatalf("drop test db: %v", err)
	}
	_ = adminDB.Close()

	d, err := OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("OpenMySQL: %v", err)
	}
	defer d.Close()

	ctx := context.Background()
	// 1) schema 与保留字列：meta.key / ledger.rank
	var version string
	if err := d.db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key='schema_version'").Scan(&version); err != nil {
		t.Fatalf("read meta key: %v", err)
	}
	if version != schemaVersion {
		t.Fatalf("schema_version=%q want %q", version, schemaVersion)
	}
	// 2) upsert 与 excluded 转译
	for _, v := range []string{"a", "b"} {
		_, err := d.db.ExecContext(ctx, "INSERT INTO meta(key,value) VALUES('compat_test',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", v)
		if err != nil {
			t.Fatalf("upsert meta: %v", err)
		}
	}
	var got string
	if err := d.db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key='compat_test'").Scan(&got); err != nil || got != "b" {
		t.Fatalf("upsert result=%q err=%v", got, err)
	}
	// 3) rank 列与 ON CONFLICT(user_id,date)
	if _, err := d.db.ExecContext(ctx, "INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,rank) VALUES(?,?,?,0,0,0,0,?) ON CONFLICT(user_id,date) DO UPDATE SET total_assets=excluded.total_assets", 1, "2026-01-05", 100.0, 1); err != nil {
		t.Fatalf("insert rank 1: %v", err)
	}
	if _, err := d.db.ExecContext(ctx, "INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,rank) VALUES(?,?,?,0,0,0,0,?) ON CONFLICT(user_id,date) DO UPDATE SET total_assets=excluded.total_assets", 1, "2026-01-05", 123.0, 1); err != nil {
		t.Fatalf("upsert rank: %v", err)
	}
	var equity float64
	if err := d.db.QueryRowContext(ctx, "SELECT total_assets FROM ledger WHERE user_id=? AND date=? AND rank=?", 1, "2026-01-05", 1).Scan(&equity); err != nil {
		t.Fatalf("select rank col: %v", err)
	}
	if equity != 123.0 {
		t.Fatalf("equity=%v want 123", equity)
	}
	// 4) PRAGMA table_info
	rows, err := d.db.QueryContext(ctx, "PRAGMA table_info(users)")
	if err != nil {
		t.Fatalf("pragma table_info: %v", err)
	}
	cols := 0
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan pragma row: %v", err)
		}
		cols++
	}
	_ = rows.Close()
	if cols == 0 {
		t.Fatal("pragma table_info returned no columns")
	}
	// 5) INSERT IGNORE / 唯一冲突错误归一
	if _, err := d.db.ExecContext(ctx, "INSERT OR IGNORE INTO meta(key,value) VALUES('schema_version','x')"); err != nil {
		t.Fatalf("insert or ignore: %v", err)
	}
	if err := d.db.QueryRowContext(ctx, "SELECT value FROM meta WHERE key='schema_version'").Scan(&got); err != nil || got != schemaVersion {
		t.Fatalf("insert or ignore changed value=%q err=%v", got, err)
	}
	_, err = d.db.ExecContext(ctx, "INSERT INTO meta(key,value) VALUES('schema_version','x')")
	if err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Fatalf("duplicate key err=%v want UNIQUE", err)
	}
	// 6) LLM 预算命名锁事务 + 预留/结算
	now := time.Now()
	id, _, _, err := d.ReserveLLM("itest", now.Format("2006-01-02"), 10, 1.25, now, now.Add(time.Minute))
	if err != nil || id == "" {
		t.Fatalf("ReserveLLM id=%q err=%v", id, err)
	}
	if err := d.SettleLLM("itest", now.Format("2006-01-02"), id, 0.5, now); err != nil {
		t.Fatalf("SettleLLM: %v", err)
	}
	spent, reserved, err := d.BudgetState("itest", now.Format("2006-01-02"), now)
	if err != nil || spent != 0.5 || reserved != 0 {
		t.Fatalf("BudgetState spent=%v reserved=%v err=%v", spent, reserved, err)
	}
	// 7) 诊断查询（AdminDBDiagnostics / AdminSystemStats 依赖 PRAGMA 转译）
	_ = d.AdminDBDiagnostics()
	_ = d.AdminSystemStats()
	// 8) P2 读模型与容量采集
	if err := d.SaveMarketSectorDaily("2026-12-18", "industry", []MarketSectorRow{{Name: "银行", Pct: 1.2, Leader: "平安银行"}}); err != nil {
		t.Fatalf("SaveMarketSectorDaily mysql: %v", err)
	}
	if date, rows, ok := d.MarketSectorDailyLatest("industry"); !ok || date != "2026-12-18" || len(rows) != 1 {
		t.Fatalf("MarketSectorDailyLatest mysql date=%s rows=%+v ok=%v", date, rows, ok)
	}
	if cap := d.DBCapacitySnapshot(); cap.Driver != "mysql" || cap.TableCount != 30 {
		t.Fatalf("DBCapacitySnapshot mysql: %+v", cap)
	}
}

// TestMySQLMigrationExistingSchema 用已有旧结构库（如生产库副本）验证 MySQL 版本化迁移：
// AIGULING_TEST_MYSQL_LEGACY_DSN=root:root@tcp(127.0.0.1:3306)/aiguling_opt_old_test
func TestMySQLMigrationExistingSchema(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("AIGULING_TEST_MYSQL_LEGACY_DSN"))
	if dsn == "" {
		t.Skip("set AIGULING_TEST_MYSQL_LEGACY_DSN to run legacy-schema MySQL migration test")
	}
	d, err := OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("OpenMySQL legacy: %v", err)
	}
	defer d.Close()

	var applied int
	if err := d.db.QueryRow(`SELECT COUNT(1) FROM schema_migrations`).Scan(&applied); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if applied < len(mysqlSchemaMigrations) {
		t.Fatalf("schema_migrations=%d want >=%d", applied, len(mysqlSchemaMigrations))
	}
	for _, group := range mysqlSchemaAlterGroups {
		cur, err := mysqlTableColumnTypes(d.db, group.Table)
		if err != nil {
			t.Fatalf("read columns %s: %v", group.Table, err)
		}
		for _, spec := range group.Columns {
			if normalizeMySQLType(cur[strings.ToLower(spec.Column)]) != normalizeMySQLType(spec.TargetType) {
				t.Errorf("%s.%s type=%q want %q", group.Table, spec.Column, cur[strings.ToLower(spec.Column)], spec.TargetType)
			}
		}
	}
	for _, ix := range mysqlOptimizationIndexes {
		if !mysqlTableExists(d.db, ix.Table) {
			continue // 旧表已在紧凑迁移中并入新表并下线
		}
		ok, err := mysqlIndexExists(d.db, ix.Table, ix.Name)
		if err != nil {
			t.Fatalf("check index %s: %v", ix.Name, err)
		}
		if !ok {
			t.Errorf("missing index %s on %s", ix.Name, ix.Table)
		}
	}
	var partitionCount int
	if err := d.db.QueryRow(`SELECT COUNT(1) FROM information_schema.partitions
		WHERE table_schema=DATABASE() AND table_name='market_snapshots' AND partition_name IS NOT NULL`).Scan(&partitionCount); err != nil {
		t.Fatalf("count market_snapshots partitions: %v", err)
	}
	if partitionCount < 2 {
		t.Errorf("market_snapshots partitions=%d want >=2", partitionCount)
	}
	for _, tbl := range []string{"decisions", "ai_runs", "read_models", "source_events", "system_events", "admin_ops", "shadow_days", "user_states", "llm_budgets", "auto_state", "ledger", "users"} {
		var n int
		if err := d.db.QueryRow(`SELECT COUNT(1) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?`, tbl).Scan(&n); err != nil || n != 1 {
			t.Errorf("missing compact table %s (n=%d err=%v)", tbl, n, err)
		}
	}
	for _, tbl := range []string{"ai_traces", "decision_logs", "archive_batches", "market_sector_daily", "user_watchlist", "fund_flows", "daily_rankings", "admin_2fa"} {
		var n int
		if err := d.db.QueryRow(`SELECT COUNT(1) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?`, tbl).Scan(&n); err != nil || n != 0 {
			t.Errorf("legacy table %s still exists (n=%d err=%v)", tbl, n, err)
		}
	}
	var totalTables int
	if err := d.db.QueryRow(`SELECT COUNT(1) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_type='BASE TABLE'`).Scan(&totalTables); err != nil || totalTables != 30 {
		t.Errorf("base tables=%d want 30 (err=%v)", totalTables, err)
	}
	var longTextCols int
	if err := d.db.QueryRow(`SELECT COUNT(1) FROM information_schema.columns WHERE table_schema=DATABASE() AND data_type='longtext'`).Scan(&longTextCols); err != nil {
		t.Fatalf("count longtext columns: %v", err)
	}
	if longTextCols != 0 {
		t.Errorf("longtext columns remaining=%d want 0", longTextCols)
	}
}
