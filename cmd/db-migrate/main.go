package main

import (
	"aiguling/pkg/config"
	"aiguling/pkg/store"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func qid(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

type tableInfo struct {
	name    string
	srcCols []string
	dstCols []string
	common  []string
}

func main() {
	cfgPath := flag.String("config", "config.json", "配置文件路径（读取 storage 段连接 MySQL）")
	sqlitePath := flag.String("sqlite", "data/aiguling.db", "源 SQLite 数据库路径")
	force := flag.Bool("force", false, "目标库非空时先清空再迁移（危险）")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("读取配置失败: %v", err)
	}
	if !strings.EqualFold(strings.TrimSpace(cfg.Storage.Type), "mysql") && strings.TrimSpace(cfg.Storage.DSN) == "" {
		log.Fatalf("config.storage 未配置为 mysql")
	}
	dsn := store.MySQLDSN(cfg.Storage)
	if env := strings.TrimSpace(os.Getenv("AIGULING_MYSQL_DSN")); env != "" {
		dsn = env
	}

	srcPath := *sqlitePath
	if abs, err := absPath(srcPath); err == nil {
		srcPath = abs
	}
	src, err := sql.Open("sqlite", "file:"+srcPath+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatalf("打开 SQLite 失败: %v", err)
	}
	defer src.Close()
	if err := src.Ping(); err != nil {
		log.Fatalf("连接 SQLite 失败: %v", err)
	}

	d, err := store.OpenMySQL(dsn)
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}
	defer d.Close()
	dst := d.DB()

	// 取源表与列。
	srcTables, err := listTables(src)
	if err != nil {
		log.Fatalf("读取 SQLite 表清单失败: %v", err)
	}
	infos := make([]tableInfo, 0, len(srcTables))
	for _, t := range srcTables {
		sc, err := sqliteColumns(src, t)
		if err != nil {
			log.Fatalf("读取 SQLite 表 %s 列失败: %v", t, err)
		}
		dc, err := dstColumns(dst, t)
		if err != nil {
			log.Fatalf("读取 MySQL 表 %s 列失败: %v", t, err)
		}
		if len(dc) == 0 {
			log.Fatalf("MySQL 缺少表 %s（请确认 schema 初始化成功）", t)
		}
		dset := map[string]bool{}
		for _, c := range dc {
			dset[c] = true
		}
		common := make([]string, 0, len(sc))
		for _, c := range sc {
			if dset[c] {
				common = append(common, c)
			}
		}
		if len(common) == 0 {
			log.Fatalf("表 %s 无公共列可迁移", t)
		}
		infos = append(infos, tableInfo{name: t, srcCols: sc, dstCols: dc, common: common})
	}

	// schema 初始化会写入 schema_version 种子行；meta 全表将从 SQLite 覆盖导入。
	if _, err := dst.Exec("DELETE FROM meta WHERE `key`='schema_version'"); err != nil {
		log.Fatalf("清理目标 meta 种子失败: %v", err)
	}

	// 目标非空保护。
	nonEmpty := make([]string, 0)
	for _, ti := range infos {
		var n int
		if err := dst.QueryRow("SELECT COUNT(1) FROM " + qid(ti.name)).Scan(&n); err != nil {
			log.Fatalf("检查目标表 %s 失败: %v", ti.name, err)
		}
		if n > 0 {
			nonEmpty = append(nonEmpty, fmt.Sprintf("%s(%d)", ti.name, n))
		}
	}
	if len(nonEmpty) > 0 {
		if !*force {
			log.Fatalf("目标 MySQL 库非空：%s；如需覆盖请加 -force", strings.Join(nonEmpty, ", "))
		}
		log.Printf("[迁移] -force 清空目标库 %d 张表", len(infos))
		for _, ti := range infos {
			if _, err := dst.Exec("DELETE FROM " + qid(ti.name)); err != nil {
				// 非空表才删；空表 delete 也无害。
				log.Fatalf("清空目标表 %s 失败: %v", ti.name, err)
			}
		}
	}

	// 逐表复制（每表一个事务，保留原主键/自增 id）。
	totalRows := 0
	for _, ti := range infos {
		n, err := copyTable(src, dst, ti)
		if err != nil {
			log.Fatalf("迁移表 %s 失败: %v", ti.name, err)
		}
		totalRows += n
		if n > 0 {
			fmt.Printf("  %-28s %6d rows\n", ti.name, n)
		}
	}

	// 对账：全表行数 + 关键金额聚合。
	failed := 0
	for _, ti := range infos {
		sc, err := countRows(src, ti.name)
		if err != nil {
			log.Fatalf("统计源表 %s 失败: %v", ti.name, err)
		}
		dc, err := countRowsDst(dst, ti.name)
		if err != nil {
			log.Fatalf("统计目标表 %s 失败: %v", ti.name, err)
		}
		if sc != dc {
			fmt.Printf("  [不一致] %s: sqlite=%d mysql=%d\n", ti.name, sc, dc)
			failed++
		}
	}
	aggregates := []struct{ table, col string }{
		{"trades", "amount"},
		{"ledger", "total_assets"},
		{"cash_ledger", "amount"},
		{"daily_rankings", "equity"},
		{"positions", "shares"},
		{"position_lots", "shares"},
		{"accounts", "cash"},
	}
	for _, ag := range aggregates {
		var sv, dv sql.NullFloat64
		err1 := src.QueryRow("SELECT COALESCE(SUM(" + qid(ag.col) + "),0) FROM " + qid(ag.table)).Scan(&sv)
		err2 := dst.QueryRow("SELECT COALESCE(SUM(" + qid(ag.col) + "),0) FROM " + qid(ag.table)).Scan(&dv)
		if err1 != nil || err2 != nil {
			continue
		}
		diff := sv.Float64 - dv.Float64
		if diff < 0 {
			diff = -diff
		}
		if diff > 1e-4 {
			fmt.Printf("  [金额不一致] %s.%s: sqlite=%.4f mysql=%.4f\n", ag.table, ag.col, sv.Float64, dv.Float64)
			failed++
		} else {
			fmt.Printf("  [金额对账] %s.%s = %.2f\n", ag.table, ag.col, dv.Float64)
		}
	}

	if failed > 0 {
		log.Fatalf("迁移对账失败：%d 项不一致", failed)
	}
	fmt.Printf("迁移完成：%d 张表，共 %d 行，全部对账一致。\n", len(infos), totalRows)
}

func absPath(p string) (string, error) {
	if strings.HasPrefix(p, "/") || (len(p) > 1 && p[1] == ':') {
		return p, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(wd, `\/`) + string(os.PathSeparator) + p, nil
}

func listTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func sqliteColumns(db *sql.DB, table string) ([]string, error) {
	rows, err := db.Query("PRAGMA table_info(" + qid(table) + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// dstColumns 返回 MySQL 目标表的普通列（排除 GENERATED 生成列）。
func dstColumns(dst *sql.DB, table string) ([]string, error) {
	rows, err := dst.Query("SELECT COLUMN_NAME, EXTRA FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name=? ORDER BY ORDINAL_POSITION", table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name, extra string
		if err := rows.Scan(&name, &extra); err != nil {
			return nil, err
		}
		// MySQL 8 中带表达式默认值的列 EXTRA 为 DEFAULT_GENERATED，不能误判为生成列。
		// 仅过滤 VIRTUAL/STORED GENERATED 真实生成列。
		upExtra := strings.ToUpper(extra)
		if strings.Contains(upExtra, "VIRTUAL GENERATED") || strings.Contains(upExtra, "STORED GENERATED") {
			continue
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func copyTable(src *sql.DB, dst *sql.DB, ti tableInfo) (int, error) {
	srcCols := make([]string, len(ti.common))
	dstCols := make([]string, len(ti.common))
	for i, c := range ti.common {
		srcCols[i] = qid(c)
		dstCols[i] = qid(c)
	}
	rows, err := src.Query("SELECT " + strings.Join(srcCols, ",") + " FROM " + qid(ti.name))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	placeholders := make([]string, len(ti.common))
	for i := range placeholders {
		placeholders[i] = "?"
	}
	tx, err := dst.Begin()
	if err != nil {
		return 0, err
	}
	stmt, err := tx.Prepare("INSERT INTO " + qid(ti.name) + " (" + strings.Join(dstCols, ",") + ") VALUES (" + strings.Join(placeholders, ",") + ")")
	if err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	count := 0
	for rows.Next() {
		vals := make([]any, len(ti.common))
		ptrs := make([]any, len(ti.common))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			return count, err
		}
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				vals[i] = string(b)
			}
		}
		if _, err := stmt.Exec(vals...); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			return count, fmt.Errorf("行 %d: %w", count+1, err)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		_ = stmt.Close()
		_ = tx.Rollback()
		return count, err
	}
	if err := stmt.Close(); err != nil {
		_ = tx.Rollback()
		return count, err
	}
	if err := tx.Commit(); err != nil {
		return count, err
	}
	return count, nil
}

func countRows(src *sql.DB, table string) (int, error) {
	var n int
	err := src.QueryRow("SELECT COUNT(1) FROM " + qid(table)).Scan(&n)
	return n, err
}

func countRowsDst(dst *sql.DB, table string) (int, error) {
	var n int
	err := dst.QueryRow("SELECT COUNT(1) FROM " + qid(table)).Scan(&n)
	return n, err
}