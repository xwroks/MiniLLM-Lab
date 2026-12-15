package store

import (
	"bytes"
	"log"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withSlowSQLThreshold(t *testing.T, threshold time.Duration) {
	t.Helper()
	old := slowSQLThresholdNs.Swap(int64(threshold))
	t.Cleanup(func() { slowSQLThresholdNs.Store(old) })
}

func captureStoreLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	old := log.Writer()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

// withSlowSQLClock 每条 SQL 操作开始到结束推进固定步长，避免依赖真实耗时与系统时钟精度。
func withSlowSQLClock(t *testing.T, step time.Duration) {
	t.Helper()
	old := slowSQLNow
	base := time.Now()
	n := 0
	slowSQLNow = func() time.Time {
		v := base.Add(time.Duration(n) * step)
		n++
		return v
	}
	t.Cleanup(func() { slowSQLNow = old })
}

func TestSlowSQLConfigParsing(t *testing.T) {
	old := slowSQLThresholdNs.Load()
	defer slowSQLThresholdNs.Store(old)
	cases := []struct {
		raw  string
		want time.Duration
	}{
		{"", 200 * time.Millisecond},
		{"0", 0},
		{"200", 200 * time.Millisecond},
		{"25", 25 * time.Millisecond},
		{"1.5", 1500 * time.Microsecond},
		{"-1", 200 * time.Millisecond},
		{"abc", 200 * time.Millisecond},
		{"NaN", 200 * time.Millisecond},
		{"+Inf", 200 * time.Millisecond},
		{"0.000001", time.Nanosecond},
	}
	for _, tc := range cases {
		t.Run("raw="+tc.raw, func(t *testing.T) {
			t.Setenv(slowSQLEnvName, tc.raw)
			reloadSlowSQLConfig()
			if got := slowSQLThreshold(); got != tc.want {
				t.Fatalf("threshold(%q)=%s, want %s", tc.raw, got, tc.want)
			}
		})
	}
}

func TestSlowSQLLogsExecQueryPrepareWithoutArgs(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "slow_query.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	withSlowSQLThreshold(t, 50*time.Millisecond)
	withSlowSQLClock(t, 100*time.Millisecond)
	buf := captureStoreLog(t)
	sqlDB := db.DB()

	if _, err := sqlDB.Exec("CREATE TABLE slow_t (id INTEGER PRIMARY KEY, v TEXT)"); err != nil {
		t.Fatal(err)
	}
	buf.Reset()

	const execSecret = "EXEC_ARG_SECRET_VALUE"
	if _, err := sqlDB.Exec("INSERT INTO slow_t(v) VALUES (?)", execSecret); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "[慢SQL]") || !strings.Contains(buf.String(), "op=exec") {
		t.Fatalf("缺少 exec 慢 SQL 日志: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "INSERT INTO slow_t(v) VALUES (?)") {
		t.Fatalf("慢 SQL 日志应包含 SQL 语句: %s", buf.String())
	}
	if strings.Contains(buf.String(), execSecret) {
		t.Fatalf("慢 SQL 日志泄漏了参数值: %s", buf.String())
	}

	buf.Reset()
	const querySecret = "QUERY_ARG_SECRET_VALUE"
	rows, err := sqlDB.Query("SELECT v FROM slow_t WHERE v = ?", querySecret)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "op=query") || !strings.Contains(buf.String(), "SELECT v FROM slow_t WHERE v = ?") {
		t.Fatalf("缺少 query 慢 SQL 日志: %s", buf.String())
	}
	if strings.Contains(buf.String(), querySecret) {
		t.Fatalf("慢 SQL 日志泄漏了参数值: %s", buf.String())
	}

	buf.Reset()
	stmt, err := sqlDB.Prepare("SELECT v FROM slow_t WHERE v = ?")
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	const stmtSecret = "STMT_ARG_SECRET_VALUE"
	var got string
	if err := stmt.QueryRow(stmtSecret).Scan(&got); err == nil {
		t.Fatal("不存在的参数应返回扫描错误")
	}
	if !strings.Contains(buf.String(), "op=prepare") || !strings.Contains(buf.String(), "op=stmt.query") {
		t.Fatalf("缺少 prepare / stmt.query 慢 SQL 日志: %s", buf.String())
	}
	if strings.Contains(buf.String(), stmtSecret) {
		t.Fatalf("慢 SQL 日志泄漏了参数值: %s", buf.String())
	}

	buf.Reset()
	insStmt, err := sqlDB.Prepare("INSERT INTO slow_t(v) VALUES (?)")
	if err != nil {
		t.Fatal(err)
	}
	defer insStmt.Close()
	const stmtExecSecret = "STMT_EXEC_ARG_SECRET"
	if _, err := insStmt.Exec(stmtExecSecret); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "op=stmt.exec") {
		t.Fatalf("缺少 stmt.exec 慢 SQL 日志: %s", buf.String())
	}
	if strings.Contains(buf.String(), stmtExecSecret) {
		t.Fatalf("慢 SQL 日志泄漏了参数值: %s", buf.String())
	}
}

func TestSlowSQLTruncatesLongSQL(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "slow_long.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	withSlowSQLThreshold(t, 50*time.Millisecond)
	withSlowSQLClock(t, 100*time.Millisecond)
	buf := captureStoreLog(t)
	sqlDB := db.DB()

	longTail := strings.Repeat("x", 400)
	var v int
	if err := sqlDB.QueryRow("SELECT 1 /* " + longTail + " */").Scan(&v); err != nil {
		t.Fatal(err)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[慢SQL]") {
		t.Fatalf("缺少慢 SQL 日志: %s", logs)
	}
	if strings.Contains(logs, longTail) {
		t.Fatalf("慢 SQL 日志未截断长 SQL: %s", logs)
	}
	if !strings.Contains(logs, "...") {
		t.Fatalf("截断后的 SQL 应带省略标记: %s", logs)
	}
}

func TestSlowSQLDisabledWhenThresholdZero(t *testing.T) {
	buf := captureStoreLog(t)
	withSlowSQLThreshold(t, 0)
	logSlowSQL("exec", "SELECT 1", time.Now().Add(-time.Second), 0, nil)
	if buf.Len() != 0 {
		t.Fatalf("threshold=0 时不应输出慢 SQL 日志: %s", buf.String())
	}

	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sqlDB := db.DB()
	if _, err := sqlDB.Exec("CREATE TABLE z (id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec("INSERT INTO z VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Fatalf("threshold=0 时真实查询也不应输出慢 SQL 日志: %s", buf.String())
	}
}

func TestSlowSQLBelowThresholdNotLogged(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "slow_fast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	withSlowSQLThreshold(t, 200*time.Millisecond)
	withSlowSQLClock(t, 50*time.Millisecond)
	buf := captureStoreLog(t)
	sqlDB := db.DB()
	if _, err := sqlDB.Exec("CREATE TABLE fast_t(x INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec("INSERT INTO fast_t(x) VALUES (?)", 1); err != nil {
		t.Fatal(err)
	}
	var x int
	if err := sqlDB.QueryRow("SELECT x FROM fast_t WHERE x = ?", 1).Scan(&x); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "[慢SQL]") {
		t.Fatalf("低于阈值的 SQL 不应记录: %s", buf.String())
	}
}

func TestSlowQueryWrapperPreservesTxStmtAndColumnTypes(t *testing.T) {
	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	withSlowSQLThreshold(t, 0)
	sqlDB := db.DB()

	tx, err := sqlDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("CREATE TABLE compat_t (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("INSERT INTO compat_t(name) VALUES (?)", "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	rows, err := sqlDB.Query("SELECT id, name FROM compat_t WHERE name = ?", "alpha")
	if err != nil {
		t.Fatal(err)
	}
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 2 || cols[0] != "id" || cols[1] != "name" {
		t.Fatalf("columns=%v", cols)
	}
	types, err := rows.ColumnTypes()
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 2 {
		t.Fatalf("column types=%d, want 2", len(types))
	}
	if types[0].DatabaseTypeName() == "" {
		t.Fatal("ColumnTypeDatabaseTypeName 未透传")
	}
	if types[0].ScanType() == nil || types[1].ScanType() == nil {
		t.Fatal("ColumnTypeScanType 未透传")
	}
	if !rows.Next() {
		t.Fatalf("rows.Next=false err=%v", rows.Err())
	}
	var (
		id   int
		name string
	)
	if err := rows.Scan(&id, &name); err != nil {
		t.Fatal(err)
	}
	if id != 1 || name != "alpha" {
		t.Fatalf("id=%d name=%q", id, name)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}

	stmt, err := sqlDB.Prepare("SELECT name FROM compat_t WHERE id = ?")
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	var got string
	if err := stmt.QueryRow(1).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "alpha" {
		t.Fatalf("stmt query got=%q", got)
	}

	// 事务回滚。
	tx2, err := sqlDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx2.Exec("INSERT INTO compat_t(name) VALUES (?)", "rollback"); err != nil {
		t.Fatal(err)
	}
	if err := tx2.Rollback(); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM compat_t").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("回滚后行数=%d, want 1", n)
	}
}
