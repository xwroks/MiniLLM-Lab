package store

import (
	"aiguling/pkg/config"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-sql-driver/mysql"
)

const mysqlCompatDriverName = "aiguling-mysql"

var (
	mysqlDriverOnce sync.Once
	mysqlDriverErr  error
)

// mysqlCompatDriver wraps go-sql-driver/mysql and translates the small set of
// SQLite-dialect SQL fragments used by the existing store layer.
type mysqlCompatDriver struct {
	base mysql.MySQLDriver
}

func (d *mysqlCompatDriver) Open(dsn string) (driver.Conn, error) {
	conn, err := d.base.Open(dsn)
	if err != nil {
		return nil, normalizeMySQLError(err)
	}
	return &mysqlCompatConn{base: conn}, nil
}

func openMySQLCompatDB(dsn string) (*sql.DB, error) {
	mysqlDriverOnce.Do(func() {
		sql.Register(mysqlCompatDriverName, &mysqlCompatDriver{})
	})
	if mysqlDriverErr != nil {
		return nil, mysqlDriverErr
	}
	return sql.Open(mysqlCompatDriverName, dsn)
}

// MySQLDSN 把 config.StorageConfig 组装为 go-sql-driver/mysql DSN。
func MySQLDSN(c config.StorageConfig) string {
	if strings.TrimSpace(c.DSN) != "" {
		return strings.TrimSpace(c.DSN)
	}
	host := strings.TrimSpace(c.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	port := c.Port
	if port <= 0 {
		port = 3306
	}
	user := strings.TrimSpace(c.User)
	if user == "" {
		user = "root"
	}
	dbName := strings.TrimSpace(c.Database)
	if dbName == "" {
		dbName = "aiguling"
	}
	mc := mysql.NewConfig()
	mc.User = user
	mc.Passwd = c.Password
	mc.Net = "tcp"
	mc.Addr = net.JoinHostPort(host, strconv.Itoa(port))
	mc.DBName = dbName
	mc.Timeout = 10 * time.Second
	mc.ReadTimeout = 60 * time.Second
	mc.WriteTimeout = 30 * time.Second
	return mc.FormatDSN()
}

func normalizeMySQLConfig(dsn string) (*mysql.Config, error) {
	mc, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse mysql dsn: %w", err)
	}
	if strings.TrimSpace(mc.DBName) == "" {
		mc.DBName = "aiguling"
	}
	mc.ParseTime = false
	mc.MultiStatements = true
	mc.ClientFoundRows = true
	if mc.Collation == "" {
		mc.Collation = "utf8mb4_unicode_ci"
	}
	if mc.Loc == nil {
		mc.Loc = time.Local
	}
	if mc.Timeout <= 0 {
		mc.Timeout = 10 * time.Second
	}
	if mc.Params == nil {
		mc.Params = map[string]string{}
	}
	// PIPES_AS_CONCAT keeps SQLite's a||b string concatenation semantics in existing queries.
	mc.Params["sql_mode"] = "'PIPES_AS_CONCAT'"
	return mc, nil
}

// OpenMySQL 打开 MySQL 并确保最新 schema 就绪。
// 与 OpenSQLite 返回同一个 *DB，业务层通过统一接口访问，不感知底层方言。
func OpenMySQL(dsn string) (*DB, error) {
	mc, err := normalizeMySQLConfig(dsn)
	if err != nil {
		return nil, err
	}
	dbName := mc.DBName
	// 数据库不存在时自动创建（仅需连接级权限）。
	admin := mc.Clone()
	admin.DBName = ""
	admin.MultiStatements = false
	adminDB, err := sql.Open("mysql", admin.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql(admin): %w", err)
	}
	if err := adminDB.Ping(); err != nil {
		_ = adminDB.Close()
		return nil, fmt.Errorf("connect mysql: %w", err)
	}
	quotedDB := "`" + strings.ReplaceAll(dbName, "`", "``") + "`"
	if _, err := adminDB.Exec("CREATE DATABASE IF NOT EXISTS " + quotedDB + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		_ = adminDB.Close()
		return nil, fmt.Errorf("create database %s: %w", dbName, err)
	}
	_ = adminDB.Close()

	db, err := openMySQLCompatDB(mc.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	db.SetMaxOpenConns(32)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	execSchemaStmt := func(stmt string) error {
		if _, err := db.Exec(stmt); err != nil {
			var me *mysql.MySQLError
			// 重复索引 / 已存在对象：schema 是幂等初始化。
			if errors.As(err, &me) && (me.Number == 1061 || me.Number == 1050) {
				return nil
			}
			preview := strings.Join(strings.Fields(stmt), " ")
			if len(preview) > 100 {
				preview = preview[:100]
			}
			return fmt.Errorf("init mysql schema (%s): %w", preview, err)
		}
		return nil
	}
	// 1) 先建表；2) 为存量重叠表补齐新列；3) 再建依赖新列的索引。
	for _, stmt := range schemaMySQLStatements {
		if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(stmt)), "CREATE TABLE") {
			continue
		}
		if err := execSchemaStmt(stmt); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	if err := ensureMySQLCompactColumns(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ensure compact columns: %w", err)
	}
	for _, stmt := range schemaMySQLStatements {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(stmt)), "CREATE TABLE") {
			continue
		}
		if err := execSchemaStmt(stmt); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	if err := runMySQLMigrations(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate mysql schema: %w", err)
	}
	key, legacy := loadSecretKey("data")
	d := &DB{db: db, secret: key, secretLegacy: legacy, isMySQL: true, dbName: dbName}
	if err := d.seedDataSources(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seed data sources: %w", err)
	}
	if err := d.migrateV48SearchGate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("search source gate: %w", err)
	}
	if err := d.migrateReasoningEffortV2(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate reasoning effort v2: %w", err)
	}
	if _, err := db.Exec("INSERT INTO meta(`key`,value) VALUES('schema_version',?) ON DUPLICATE KEY UPDATE value=VALUES(value)", schemaVersion); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("write schema_version: %w", err)
	}
	log.Printf("[存储] MySQL 已连接：%s@%s/%s（schema v%s）", mc.User, mc.Addr, dbName, schemaVersion)
	return d, nil
}

// OpenFromConfig 按 config.storage.type 选择 MySQL 或 SQLite。
// storage.type 为空或 sqlite 时保持 SQLite（兼容测试与旧配置）。
func OpenFromConfig(cfg config.Config, sqlitePath string) (*DB, error) {
	st := cfg.Storage
	dsn := strings.TrimSpace(st.DSN)
	if env := strings.TrimSpace(os.Getenv("AIGULING_MYSQL_DSN")); env != "" {
		dsn = env
		st.DSN = env
	}
	if strings.EqualFold(strings.TrimSpace(st.Type), "mysql") || dsn != "" {
		if dsn == "" {
			dsn = MySQLDSN(st)
		}
		return OpenMySQL(dsn)
	}
	if sqlitePath == "" {
		sqlitePath = "data/aiguling.db"
	}
	return OpenSQLite(sqlitePath)
}

// ---- 连接与语句包装：SQL 方言转译 + 慢查询 + 错误归一 ----

type mysqlCompatConn struct {
	base driver.Conn
}

func (c *mysqlCompatConn) Prepare(query string) (driver.Stmt, error) {
	q := translateMySQL(query)
	st, err := c.base.Prepare(q)
	if err != nil {
		return nil, normalizeMySQLError(err)
	}
	return &mysqlCompatStmt{base: st, orig: query, translated: q}, nil
}

func (c *mysqlCompatConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	q := translateMySQL(query)
	var (
		st  driver.Stmt
		err error
	)
	if pc, ok := c.base.(driver.ConnPrepareContext); ok {
		st, err = pc.PrepareContext(ctx, q)
	} else {
		st, err = c.base.Prepare(q)
	}
	if err != nil {
		return nil, normalizeMySQLError(err)
	}
	return &mysqlCompatStmt{base: st, orig: query, translated: q}, nil
}

func (c *mysqlCompatConn) Close() error { return c.base.Close() }

func (c *mysqlCompatConn) Begin() (driver.Tx, error) {
	tx, err := c.base.Begin()
	return tx, normalizeMySQLError(err)
}

func (c *mysqlCompatConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if b, ok := c.base.(driver.ConnBeginTx); ok {
		tx, err := b.BeginTx(ctx, opts)
		return tx, normalizeMySQLError(err)
	}
	tx, err := c.base.Begin()
	return tx, normalizeMySQLError(err)
}

func (c *mysqlCompatConn) Ping(ctx context.Context) error {
	if p, ok := c.base.(driver.Pinger); ok {
		return normalizeMySQLError(p.Ping(ctx))
	}
	return nil
}

func (c *mysqlCompatConn) ResetSession(ctx context.Context) error {
	if r, ok := c.base.(driver.SessionResetter); ok {
		return r.ResetSession(ctx)
	}
	return nil
}

func (c *mysqlCompatConn) IsValid() bool {
	if v, ok := c.base.(driver.Validator); ok {
		return v.IsValid()
	}
	return true
}

func (c *mysqlCompatConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := translateMySQL(query)
	var (
		res driver.Result
		err error
	)
	threshold := slowSQLThreshold()
	start := slowSQLNow()
	if ex, ok := c.base.(driver.ExecerContext); ok {
		res, err = ex.ExecContext(ctx, q, args)
	} else {
		return nil, driver.ErrSkip
	}
	if err != nil {
		err = normalizeMySQLError(err)
	}
	if threshold > 0 {
		logSlowSQL("mysql.exec", query, start, threshold, err)
	}
	return res, err
}

func (c *mysqlCompatConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := translateMySQL(query)
	qctx, ok := c.base.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	threshold := slowSQLThreshold()
	start := slowSQLNow()
	rows, err := qctx.QueryContext(ctx, q, args)
	if err != nil {
		err = normalizeMySQLError(err)
		if threshold > 0 {
			logSlowSQL("mysql.query", query, start, threshold, err)
		}
		return nil, err
	}
	if threshold > 0 && rows != nil {
		return newSlowQueryRows(rows, query, "mysql.query", start, threshold), nil
	}
	return rows, nil
}

type mysqlCompatStmt struct {
	base       driver.Stmt
	orig       string
	translated string
}

func (s *mysqlCompatStmt) Close() error  { return s.base.Close() }
func (s *mysqlCompatStmt) NumInput() int { return s.base.NumInput() }

func (s *mysqlCompatStmt) Exec(args []driver.Value) (driver.Result, error) {
	res, err := s.base.Exec(args)
	return res, normalizeMySQLError(err)
}

func (s *mysqlCompatStmt) Query(args []driver.Value) (driver.Rows, error) {
	rows, err := s.base.Query(args)
	return rows, normalizeMySQLError(err)
}

func (s *mysqlCompatStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if ex, ok := s.base.(driver.StmtExecContext); ok {
		res, err := ex.ExecContext(ctx, args)
		return res, normalizeMySQLError(err)
	}
	res, err := s.base.Exec(namedValuesToLegacy(args))
	return res, normalizeMySQLError(err)
}

func (s *mysqlCompatStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if q, ok := s.base.(driver.StmtQueryContext); ok {
		rows, err := q.QueryContext(ctx, args)
		return rows, normalizeMySQLError(err)
	}
	rows, err := s.base.Query(namedValuesToLegacy(args))
	return rows, normalizeMySQLError(err)
}

func normalizeMySQLError(err error) error {
	if err == nil {
		return nil
	}
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1062:
			return fmt.Errorf("UNIQUE constraint failed: %s", me.Message)
		case 1205, 1213:
			return fmt.Errorf("database is locked: %s", me.Message)
		}
	}
	return err
}

// ---- SQLite → MySQL SQL 转译 ----

var (
	reInsertOrIgnore  = regexp.MustCompile(`(?i)\bINSERT\s+OR\s+IGNORE\s+INTO\b`)
	reInsertOrReplace = regexp.MustCompile(`(?i)\bINSERT\s+OR\s+REPLACE\s+INTO\b`)
	reInsertInto      = regexp.MustCompile(`(?i)\bINSERT\s+INTO\b`)
	reConflictDoUpd   = regexp.MustCompile(`(?is)\s+ON\s+CONFLICT\s*(?:\([^)]*\))?\s*DO\s+UPDATE\s+SET\s+(.*)$`)
	reConflictNothing = regexp.MustCompile(`(?is)\s+ON\s+CONFLICT\s*(?:\([^)]*\))?\s+DO\s+NOTHING\s*;?\s*$`)
	reExcludedRef     = regexp.MustCompile(`(?i)\bexcluded\.([A-Za-z_][A-Za-z0-9_]*)`)
	reDate6Days       = regexp.MustCompile(`(?i)date\(\s*'now'\s*,\s*'localtime'\s*,\s*'-(\d+)\s+days?'\s*\)`)
	reDateNow         = regexp.MustCompile(`(?i)date\(\s*'now'\s*,\s*'localtime'\s*\)`)
	reDatetimeNow     = regexp.MustCompile(`(?i)datetime\(\s*'now'\s*\)`)
	reCastStrfW       = regexp.MustCompile(`(?is)CAST\(\s*strftime\(\s*'%w'\s*,\s*substr\(\s*([^,()]+)\s*,\s*1\s*,\s*19\s*\)\s*\)\s+AS\s+INTEGER\s*\)`)
	reCastStrfH       = regexp.MustCompile(`(?is)CAST\(\s*strftime\(\s*'%H'\s*,\s*substr\(\s*([^,()]+)\s*,\s*1\s*,\s*19\s*\)\s*\)\s+AS\s+INTEGER\s*\)`)
	reStrfW           = regexp.MustCompile(`(?is)strftime\(\s*'%w'\s*,\s*substr\(\s*([^,()]+)\s*,\s*1\s*,\s*19\s*\)\s*\)`)
	reStrfH           = regexp.MustCompile(`(?is)strftime\(\s*'%H'\s*,\s*substr\(\s*([^,()]+)\s*,\s*1\s*,\s*19\s*\)\s*\)`)
	reSQLiteMaster    = regexp.MustCompile(`(?i)\bsqlite_master\b`)
	reCastAsText      = regexp.MustCompile(`(?i)CAST\(\s*([^()]+?)\s+AS\s+TEXT\s*\)`)
	reDateTimeNow     = regexp.MustCompile(`(?i)\bdatetime\(\s*'now'\s*(?:,\s*'localtime'\s*)?\)`)
	rePrintf2         = regexp.MustCompile(`(?i)printf\(\s*'%\.2f'\s*,\s*([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)?)\s*\)`)
	reCreateIndexIfNE = regexp.MustCompile(`(?i)CREATE\s+(UNIQUE\s+)?INDEX\s+IF\s+NOT\s+EXISTS\b`)
	reBeginImmediate  = regexp.MustCompile(`(?i)^\s*BEGIN\s+IMMEDIATE\s*;?\s*$`)
	rePRAGMATableInfo = regexp.MustCompile(`(?i)^\s*PRAGMA\s+table_info\s*\(\s*([^)]+)\s*\)\s*;?\s*$`)
)

const mysqlSQLiteMasterExpr = `(SELECT table_name AS name, 'table' AS type FROM information_schema.tables WHERE table_schema=DATABASE()) AS sqlite_master`

// translateMySQL 把老查询中的 SQLite 方言转为 MySQL 8 可执行 SQL。
// 尽量保持查询语义：upsert、日期函数、聚合、PRAGMA 元数据查询等。
func translateMySQL(query string) string {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return query
	}
	low := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(trimmed, ";")))
	if strings.HasPrefix(low, "pragma ") {
		return translatePragma(trimmed)
	}
	if reBeginImmediate.MatchString(trimmed) {
		return "START TRANSACTION"
	}

	q := query
	q = reInsertOrIgnore.ReplaceAllString(q, "INSERT IGNORE INTO")
	q = reInsertOrReplace.ReplaceAllString(q, "REPLACE INTO")

	if reConflictNothing.MatchString(q) {
		q = reConflictNothing.ReplaceAllString(q, "")
		if !regexp.MustCompile(`(?i)\bINSERT\s+IGNORE\s+INTO\b`).MatchString(q) {
			q = reInsertInto.ReplaceAllString(q, "INSERT IGNORE INTO")
		}
	}
	if m := reConflictDoUpd.FindStringSubmatchIndex(q); m != nil {
		assignments := q[m[2]:m[3]]
		assignments = reExcludedRef.ReplaceAllString(assignments, "VALUES(`$1`)")
		q = q[:m[0]] + " ON DUPLICATE KEY UPDATE " + assignments
	}

	q = reCastStrfW.ReplaceAllString(q, "(DAYOFWEEK($1)-1)")
	q = reCastStrfH.ReplaceAllString(q, "HOUR($1)")
	q = reStrfW.ReplaceAllString(q, "(DAYOFWEEK($1)-1)")
	q = reStrfH.ReplaceAllString(q, "HOUR($1)")
	q = reDate6Days.ReplaceAllString(q, "DATE_SUB(CURDATE(), INTERVAL $1 DAY)")
	q = reDateNow.ReplaceAllString(q, "CURDATE()")
	q = reDatetimeNow.ReplaceAllString(q, "NOW()")
	q = reSQLiteMaster.ReplaceAllString(q, mysqlSQLiteMasterExpr)
	q = rePrintf2.ReplaceAllString(q, "CAST(CAST(ROUND($1,2) AS DECIMAL(20,2)) AS CHAR)")
	q = reCastAsText.ReplaceAllString(q, "CAST($1 AS CHAR)")
	q = reDateTimeNow.ReplaceAllString(q, "NOW()")
	q = reCreateIndexIfNE.ReplaceAllString(q, "CREATE ${1}INDEX")
	q = quoteMySQLReserved(q)
	return q
}

func translatePragma(trimmed string) string {
	low := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(trimmed, ";")))
	if m := rePRAGMATableInfo.FindStringSubmatch(trimmed); m != nil {
		tbl := strings.Trim(strings.TrimSpace(m[1]), "`\"'")
		tbl = strings.ReplaceAll(tbl, "'", "''")
		return "SELECT (ORDINAL_POSITION - 1) AS cid, COLUMN_NAME AS name, COLUMN_TYPE AS type, " +
			"CASE WHEN IS_NULLABLE='NO' THEN 1 ELSE 0 END AS notnull, COLUMN_DEFAULT AS dflt_value, " +
			"CASE WHEN COLUMN_KEY='PRI' THEN 1 ELSE 0 END AS pk " +
			"FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='" + tbl + "' ORDER BY ORDINAL_POSITION"
	}
	switch {
	case low == "pragma database_list":
		return "SELECT 0 AS seq, 'main' AS name, DATABASE() AS file"
	case strings.HasPrefix(low, "pragma quick_check"), strings.HasPrefix(low, "pragma integrity_check"):
		return "SELECT 'ok' AS quick_check"
	case strings.HasPrefix(low, "pragma foreign_key_check"):
		return "SELECT 1 AS x WHERE 1=0"
	case low == "pragma page_count":
		return "SELECT CAST(COALESCE(SUM(data_length+index_length),0)/16384 AS SIGNED) FROM information_schema.tables WHERE table_schema=DATABASE()"
	case low == "pragma page_size":
		return "SELECT @@innodb_page_size"
	case low == "pragma freelist_count":
		return "SELECT 0 AS freelist_count"
	case strings.HasPrefix(low, "pragma wal_checkpoint"):
		return "SELECT 0 AS busy, 0 AS log_frames, 0 AS checkpointed_frames"
	case strings.HasPrefix(low, "pragma journal_mode"):
		return "SELECT 'WAL' AS journal_mode"
	case strings.HasPrefix(low, "pragma "):
		return "SELECT 0"
	}
	return trimmed
}

// quoteMySQLReserved 给与 MySQL 8 保留字冲突的标识符加反引号。
// 仅处理当前 schema/查询里实际冲突且不会误伤 SQL 关键字的词。
func quoteMySQLReserved(sql string) string {
	var b strings.Builder
	b.Grow(len(sql) + 16)
	prevWord := ""
	i := 0
	for i < len(sql) {
		c := sql[i]
		// 字符串 / 引号标识符原样复制
		if c == '\'' || c == '"' || c == '`' {
			q := c
			j := i + 1
			for j < len(sql) {
				if sql[j] == q {
					if j+1 < len(sql) && sql[j+1] == q {
						j += 2
						continue
					}
					j++
					break
				}
				if sql[j] == '\\' && q != '`' && j+1 < len(sql) {
					j += 2
					continue
				}
				j++
			}
			b.WriteString(sql[i:j])
			i = j
			prevWord = ""
			continue
		}
		// 注释原样复制
		if c == '-' && i+1 < len(sql) && sql[i+1] == '-' {
			j := strings.IndexByte(sql[i:], '\n')
			if j < 0 {
				b.WriteString(sql[i:])
				break
			}
			b.WriteString(sql[i : i+j+1])
			i += j + 1
			continue
		}
		if c == '/' && i+1 < len(sql) && sql[i+1] == '*' {
			j := strings.Index(sql[i+2:], "*/")
			if j < 0 {
				b.WriteString(sql[i:])
				break
			}
			b.WriteString(sql[i : i+2+j+2])
			i += j + 4
			continue
		}
		if isSQLIdentStart(c) {
			j := i + 1
			for j < len(sql) && isSQLIdentPart(sql[j]) {
				j++
			}
			word := sql[i:j]
			lw := strings.ToLower(word)
			doQuote := false
			switch lw {
			case "rank", "trigger", "rows":
				k := j
				for k < len(sql) && (sql[k] == ' ' || sql[k] == '\t' || sql[k] == '\n' || sql[k] == '\r') {
					k++
				}
				if k < len(sql) && sql[k] == '(' {
					doQuote = false // 函数调用 RANK() / ROWS()
				} else {
					doQuote = true
				}
			case "key":
				if prevWord != "primary" && prevWord != "unique" && prevWord != "foreign" && prevWord != "duplicate" {
					doQuote = true
				}
			}
			if doQuote {
				b.WriteByte('`')
				b.WriteString(word)
				b.WriteByte('`')
			} else {
				b.WriteString(word)
			}
			prevWord = lw
			i = j
			continue
		}
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			// 标点（点号除外）会中断 PRIMARY KEY 类上下文；点号保留前一个词以供 a.rank 判断
			if c != '.' && c != '_' {
				prevWord = ""
			}
		}
		b.WriteByte(c)
		i++
	}
	return b.String()
}

func isSQLIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isSQLIdentPart(c byte) bool {
	return isSQLIdentStart(c) || (c >= '0' && c <= '9')
}
