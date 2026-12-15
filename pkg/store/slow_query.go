package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"log"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sqlite "modernc.org/sqlite"
)

const (
	slowSQLEnvName     = "AIGULING_SLOW_SQL_MS"
	slowSQLDefaultMS   = 200
	slowSQLMaxLogRunes = 240
	slowSQLDriverName  = "aiguling-sqlite"
)

var (
	slowSQLThresholdNs atomic.Int64
	slowSQLDriverOnce  sync.Once
	// slowSQLNow 可在测试中替换以确定性验证慢查询阈值；生产进程保持 time.Now。
	slowSQLNow = time.Now
)

func init() {
	reloadSlowSQLConfig()
}

// parseSlowSQLMilliseconds 解析 AIGULING_SLOW_SQL_MS：
// 空值、非法值、负值回退默认 200ms；0 表示关闭；允许小数毫秒便于测试与细调。
func parseSlowSQLMilliseconds(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return slowSQLDefaultMS, true
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, false
	}
	if v > float64(math.MaxInt64)/float64(time.Millisecond) {
		v = float64(math.MaxInt64) / float64(time.Millisecond)
	}
	return v, true
}

// reloadSlowSQLConfig 在进程启动（以及测试显式调用）时读取慢 SQL 阈值。
func reloadSlowSQLConfig() {
	ms, ok := parseSlowSQLMilliseconds(os.Getenv(slowSQLEnvName))
	if !ok {
		ms = slowSQLDefaultMS
	}
	if ms <= 0 {
		slowSQLThresholdNs.Store(0)
		return
	}
	slowSQLThresholdNs.Store(int64(time.Duration(ms * float64(time.Millisecond))))
}

func slowSQLThreshold() time.Duration {
	return time.Duration(slowSQLThresholdNs.Load())
}

// normalizeSQLForLog 压缩空白并截断 SQL；不处理也不接收查询参数，避免敏感值进入日志。
// 若调用方把字面量直接拼进 SQL，本层无法识别，仍应由调用方使用占位参数。
func normalizeSQLForLog(sql string) string {
	text := strings.Join(strings.Fields(sql), " ")
	if text == "" {
		return "<empty>"
	}
	runes := []rune(text)
	if len(runes) <= slowSQLMaxLogRunes {
		return text
	}
	return string(runes[:slowSQLMaxLogRunes]) + "..."
}

func truncateLogError(err error) string {
	if err == nil {
		return ""
	}
	text := strings.Join(strings.Fields(err.Error()), " ")
	runes := []rune(text)
	if len(runes) > 160 {
		text = string(runes[:160]) + "..."
	}
	return text
}

func logSlowSQL(op, sql string, start time.Time, threshold time.Duration, err error) {
	if threshold <= 0 {
		return
	}
	dur := slowSQLNow().Sub(start)
	if dur < threshold {
		return
	}
	if err != nil {
		log.Printf("[慢SQL] op=%s duration=%s threshold=%s sql=%q err=%q",
			op, dur.Round(time.Microsecond), threshold, normalizeSQLForLog(sql), truncateLogError(err))
		return
	}
	log.Printf("[慢SQL] op=%s duration=%s threshold=%s sql=%q",
		op, dur.Round(time.Microsecond), threshold, normalizeSQLForLog(sql))
}

// slowQueryDriver 包装 modernc.org/sqlite 驱动，为每条连接及其语句/结果集增加慢查询计时。
// 使用独立驱动名，不改变原始 "sqlite" 驱动与 sqliteDSN/连接池/PRAGMA 行为。
type slowQueryDriver struct {
	base *sqlite.Driver
}

func openSlowSQLiteDB(dsn string) (*sql.DB, error) {
	slowSQLDriverOnce.Do(func() {
		sql.Register(slowSQLDriverName, &slowQueryDriver{base: &sqlite.Driver{}})
	})
	return sql.Open(slowSQLDriverName, dsn)
}

func (d *slowQueryDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.base.Open(name)
	if err != nil {
		return nil, err
	}
	return &slowQueryConn{base: conn}, nil
}

// slowQueryConn 转发 driver.Conn 及 modernc 实现的可选接口，并在 SQL 执行路径计时。
// 未包装底层连接的序列化/备份等非 database/sql 扩展方法；当前项目未使用这些扩展入口。
type slowQueryConn struct {
	base driver.Conn
}

func (c *slowQueryConn) Prepare(query string) (driver.Stmt, error) {
	start := slowSQLNow()
	threshold := slowSQLThreshold()
	st, err := c.base.Prepare(query)
	if threshold > 0 {
		logSlowSQL("prepare", query, start, threshold, err)
	}
	if err != nil {
		return nil, err
	}
	return &slowQueryStmt{base: st, query: query}, nil
}

func (c *slowQueryConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	start := slowSQLNow()
	threshold := slowSQLThreshold()
	var (
		st  driver.Stmt
		err error
	)
	if pc, ok := c.base.(driver.ConnPrepareContext); ok {
		st, err = pc.PrepareContext(ctx, query)
	} else {
		st, err = c.base.Prepare(query)
	}
	if threshold > 0 {
		logSlowSQL("prepare", query, start, threshold, err)
	}
	if err != nil {
		return nil, err
	}
	return &slowQueryStmt{base: st, query: query}, nil
}

func (c *slowQueryConn) Close() error { return c.base.Close() }

func (c *slowQueryConn) Begin() (driver.Tx, error) { return c.base.Begin() }

func (c *slowQueryConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if b, ok := c.base.(driver.ConnBeginTx); ok {
		return b.BeginTx(ctx, opts)
	}
	return c.base.Begin()
}

func (c *slowQueryConn) Ping(ctx context.Context) error {
	if p, ok := c.base.(driver.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}

func (c *slowQueryConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	ex, ok := c.base.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	threshold := slowSQLThreshold()
	if threshold <= 0 {
		return ex.ExecContext(ctx, query, args)
	}
	start := slowSQLNow()
	res, err := ex.ExecContext(ctx, query, args)
	logSlowSQL("exec", query, start, threshold, err)
	return res, err
}

func (c *slowQueryConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q, ok := c.base.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	threshold := slowSQLThreshold()
	if threshold <= 0 {
		return q.QueryContext(ctx, query, args)
	}
	start := slowSQLNow()
	rows, err := q.QueryContext(ctx, query, args)
	if err != nil || rows == nil {
		logSlowSQL("query", query, start, threshold, err)
		return rows, err
	}
	// 查询在 Close/EOF 时才结束计时，覆盖逐行读取耗时；日志只在结束时写一次。
	return newSlowQueryRows(rows, query, "query", start, threshold), nil
}

type slowQueryStmt struct {
	base  driver.Stmt
	query string
}

func (s *slowQueryStmt) Close() error  { return s.base.Close() }
func (s *slowQueryStmt) NumInput() int { return s.base.NumInput() }

func namedValuesToLegacy(args []driver.NamedValue) []driver.Value {
	out := make([]driver.Value, len(args))
	for i := range args {
		out[i] = args[i].Value
	}
	return out
}

func (s *slowQueryStmt) Exec(args []driver.Value) (driver.Result, error) {
	threshold := slowSQLThreshold()
	if threshold <= 0 {
		return s.base.Exec(args)
	}
	start := slowSQLNow()
	res, err := s.base.Exec(args)
	logSlowSQL("stmt.exec", s.query, start, threshold, err)
	return res, err
}

func (s *slowQueryStmt) Query(args []driver.Value) (driver.Rows, error) {
	threshold := slowSQLThreshold()
	if threshold <= 0 {
		return s.base.Query(args)
	}
	start := slowSQLNow()
	rows, err := s.base.Query(args)
	if err != nil || rows == nil {
		logSlowSQL("stmt.query", s.query, start, threshold, err)
		return rows, err
	}
	return newSlowQueryRows(rows, s.query, "stmt.query", start, threshold), nil
}

func (s *slowQueryStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	threshold := slowSQLThreshold()
	exec, ok := s.base.(driver.StmtExecContext)
	if !ok {
		if threshold <= 0 {
			return s.base.Exec(namedValuesToLegacy(args))
		}
		start := slowSQLNow()
		res, err := s.base.Exec(namedValuesToLegacy(args))
		logSlowSQL("stmt.exec", s.query, start, threshold, err)
		return res, err
	}
	if threshold <= 0 {
		return exec.ExecContext(ctx, args)
	}
	start := slowSQLNow()
	res, err := exec.ExecContext(ctx, args)
	logSlowSQL("stmt.exec", s.query, start, threshold, err)
	return res, err
}

func (s *slowQueryStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	threshold := slowSQLThreshold()
	query, ok := s.base.(driver.StmtQueryContext)
	if !ok {
		if threshold <= 0 {
			return s.base.Query(namedValuesToLegacy(args))
		}
		start := slowSQLNow()
		rows, err := s.base.Query(namedValuesToLegacy(args))
		if err != nil || rows == nil {
			logSlowSQL("stmt.query", s.query, start, threshold, err)
			return rows, err
		}
		return newSlowQueryRows(rows, s.query, "stmt.query", start, threshold), nil
	}
	if threshold <= 0 {
		return query.QueryContext(ctx, args)
	}
	start := slowSQLNow()
	rows, err := query.QueryContext(ctx, args)
	if err != nil || rows == nil {
		logSlowSQL("stmt.query", s.query, start, threshold, err)
		return rows, err
	}
	return newSlowQueryRows(rows, s.query, "stmt.query", start, threshold), nil
}

// slowQueryRows 在结果集读完或关闭时记录查询总耗时，并转发 modernc rows 的全部可选类型接口。
type slowQueryRows struct {
	base      driver.Rows
	query     string
	op        string
	start     time.Time
	threshold time.Duration
	logOnce   sync.Once
	closeOnce sync.Once
	closeErr  error
}

func newSlowQueryRows(base driver.Rows, query, op string, start time.Time, threshold time.Duration) *slowQueryRows {
	return &slowQueryRows{base: base, query: query, op: op, start: start, threshold: threshold}
}

func (r *slowQueryRows) Columns() []string { return r.base.Columns() }

func (r *slowQueryRows) Next(dest []driver.Value) error {
	err := r.base.Next(dest)
	if err != nil {
		if errors.Is(err, io.EOF) {
			r.logFinish(nil)
		} else {
			r.logFinish(err)
		}
	}
	return err
}

func (r *slowQueryRows) Close() error {
	r.closeOnce.Do(func() {
		r.closeErr = r.base.Close()
		r.logFinish(nil)
	})
	return r.closeErr
}

func (r *slowQueryRows) logFinish(err error) {
	r.logOnce.Do(func() {
		logSlowSQL(r.op, r.query, r.start, r.threshold, err)
	})
}

func (r *slowQueryRows) ColumnTypeDatabaseTypeName(index int) string {
	if v, ok := r.base.(driver.RowsColumnTypeDatabaseTypeName); ok {
		return v.ColumnTypeDatabaseTypeName(index)
	}
	return ""
}

func (r *slowQueryRows) ColumnTypeLength(index int) (int64, bool) {
	if v, ok := r.base.(driver.RowsColumnTypeLength); ok {
		return v.ColumnTypeLength(index)
	}
	return 0, false
}

func (r *slowQueryRows) ColumnTypeNullable(index int) (bool, bool) {
	if v, ok := r.base.(driver.RowsColumnTypeNullable); ok {
		return v.ColumnTypeNullable(index)
	}
	return false, false
}

func (r *slowQueryRows) ColumnTypePrecisionScale(index int) (int64, int64, bool) {
	if v, ok := r.base.(driver.RowsColumnTypePrecisionScale); ok {
		return v.ColumnTypePrecisionScale(index)
	}
	return 0, 0, false
}

func (r *slowQueryRows) ColumnTypeScanType(index int) reflect.Type {
	if v, ok := r.base.(driver.RowsColumnTypeScanType); ok {
		return v.ColumnTypeScanType(index)
	}
	return nil
}

var (
	_ driver.Driver                         = (*slowQueryDriver)(nil)
	_ driver.Conn                           = (*slowQueryConn)(nil)
	_ driver.ConnBeginTx                    = (*slowQueryConn)(nil)
	_ driver.ConnPrepareContext             = (*slowQueryConn)(nil)
	_ driver.ExecerContext                  = (*slowQueryConn)(nil)
	_ driver.QueryerContext                 = (*slowQueryConn)(nil)
	_ driver.Pinger                         = (*slowQueryConn)(nil)
	_ driver.Stmt                           = (*slowQueryStmt)(nil)
	_ driver.StmtExecContext                = (*slowQueryStmt)(nil)
	_ driver.StmtQueryContext               = (*slowQueryStmt)(nil)
	_ driver.Rows                           = (*slowQueryRows)(nil)
	_ driver.RowsColumnTypeDatabaseTypeName = (*slowQueryRows)(nil)
	_ driver.RowsColumnTypeLength           = (*slowQueryRows)(nil)
	_ driver.RowsColumnTypeNullable         = (*slowQueryRows)(nil)
	_ driver.RowsColumnTypePrecisionScale   = (*slowQueryRows)(nil)
	_ driver.RowsColumnTypeScanType         = (*slowQueryRows)(nil)
)
