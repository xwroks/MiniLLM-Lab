package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type pragmaRowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func pragmaInt(t *testing.T, ctx context.Context, q pragmaRowQuerier, name string) int {
	t.Helper()
	var got int
	if err := q.QueryRowContext(ctx, "PRAGMA "+name).Scan(&got); err != nil {
		t.Fatalf("query PRAGMA %s: %v", name, err)
	}
	return got
}

func pragmaText(t *testing.T, ctx context.Context, q pragmaRowQuerier, name string) string {
	t.Helper()
	var got string
	if err := q.QueryRowContext(ctx, "PRAGMA "+name).Scan(&got); err != nil {
		t.Fatalf("query PRAGMA %s: %v", name, err)
	}
	return got
}

// 验证连接池中每条连接都拿到连接级 PRAGMA，而不只是启动时第一条连接。
func TestOpenSQLiteAppliesPragmasOnEveryPooledConnection(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "数据 目录 with space")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	dbPath := filepath.Join(dir, "aiguling pragma.db")
	db, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	sqlDB := db.DB()
	if got := sqlDB.Stats().MaxOpenConnections; got != sqlitePoolMaxOpenConns {
		t.Fatalf("MaxOpenConnections = %d, want %d", got, sqlitePoolMaxOpenConns)
	}
	if sqlitePoolMaxOpenConns < 4 {
		t.Fatalf("连接池上限 %d 太小，无法验证多连接", sqlitePoolMaxOpenConns)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	const connCount = 4
	conns := make([]*sql.Conn, 0, connCount)
	defer func() {
		for _, c := range conns {
			_ = c.Close()
		}
	}()
	for i := 0; i < connCount; i++ {
		c, err := sqlDB.Conn(ctx)
		if err != nil {
			t.Fatalf("acquire pooled connection %d: %v", i, err)
		}
		conns = append(conns, c)
	}

	for i, c := range conns {
		if got := pragmaInt(t, ctx, c, "busy_timeout"); got != 5000 {
			t.Errorf("conn %d busy_timeout = %d, want 5000", i, got)
		}
		if got := pragmaInt(t, ctx, c, "foreign_keys"); got != 1 {
			t.Errorf("conn %d foreign_keys = %d, want 1", i, got)
		}
		if got := pragmaInt(t, ctx, c, "synchronous"); got != 1 {
			t.Errorf("conn %d synchronous = %d, want 1 (NORMAL)", i, got)
		}
		if got := strings.ToLower(pragmaText(t, ctx, c, "journal_mode")); got != "wal" {
			t.Errorf("conn %d journal_mode = %q, want wal", i, got)
		}
	}

	// 在另一条连接上验证外键约束真正生效，而不只是 PRAGMA 返回 1。
	if _, err := conns[0].ExecContext(ctx, `CREATE TABLE fk_parent (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("create fk_parent: %v", err)
	}
	if _, err := conns[0].ExecContext(ctx, `CREATE TABLE fk_child (pid INTEGER NOT NULL REFERENCES fk_parent(id))`); err != nil {
		t.Fatalf("create fk_child: %v", err)
	}
	if _, err := conns[connCount-1].ExecContext(ctx, `INSERT INTO fk_child(pid) VALUES (999)`); err == nil {
		t.Fatal("foreign_keys=ON 未在连接池连接上生效：非法子表写入成功了")
	} else if !strings.Contains(strings.ToUpper(err.Error()), "FOREIGN KEY") {
		t.Fatalf("非法子表写入返回了非外键错误: %v", err)
	}
}

// 验证 WAL 模式在关闭并重新打开数据库后保持，且重开后的连接仍具备连接级 PRAGMA。
func TestOpenSQLiteKeepsWALAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal-reopen.db")
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("OpenSQLite first: %v", err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE wal_probe (id INTEGER PRIMARY KEY)`); err != nil {
		_ = db.Close()
		t.Fatalf("create wal_probe: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close first db: %v", err)
	}

	reopened, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("OpenSQLite reopen: %v", err)
	}
	defer reopened.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if got := strings.ToLower(pragmaText(t, ctx, reopened.DB(), "journal_mode")); got != "wal" {
		t.Fatalf("journal_mode after reopen = %q, want wal", got)
	}
	if got := pragmaInt(t, ctx, reopened.DB(), "busy_timeout"); got != 5000 {
		t.Fatalf("busy_timeout after reopen = %d, want 5000", got)
	}
	if got := pragmaInt(t, ctx, reopened.DB(), "foreign_keys"); got != 1 {
		t.Fatalf("foreign_keys after reopen = %d, want 1", got)
	}
	if got := pragmaInt(t, ctx, reopened.DB(), "synchronous"); got != 1 {
		t.Fatalf("synchronous after reopen = %d, want 1 (NORMAL)", got)
	}
}

// 验证 :memory: 使用单连接池，避免新连接各自拿到空数据库；同时连接级 PRAGMA 生效。
func TestOpenSQLiteMemoryUsesSingleConnectionAndPragmas(t *testing.T) {
	db, err := OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("OpenSQLite(:memory:): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	sqlDB := db.DB()
	if got := sqlDB.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf(":memory: MaxOpenConnections = %d, want 1", got)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := sqlDB.ExecContext(ctx, `CREATE TABLE mem_probe (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("create mem_probe: %v", err)
	}
	for i := 0; i < 5; i++ {
		if _, err := sqlDB.ExecContext(ctx, `INSERT INTO mem_probe(id) VALUES (?)`, i); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}
	var count int
	if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM mem_probe`).Scan(&count); err != nil {
		t.Fatalf("count mem_probe: %v", err)
	}
	if count != 5 {
		t.Fatalf("in-memory rows = %d, want 5（内存库状态未跨池操作保持）", count)
	}
	if got := pragmaInt(t, ctx, sqlDB, "busy_timeout"); got != 5000 {
		t.Fatalf(":memory: busy_timeout = %d, want 5000", got)
	}
	if got := pragmaInt(t, ctx, sqlDB, "foreign_keys"); got != 1 {
		t.Fatalf(":memory: foreign_keys = %d, want 1", got)
	}
	if got := pragmaInt(t, ctx, sqlDB, "synchronous"); got != 1 {
		t.Fatalf(":memory: synchronous = %d, want 1 (NORMAL)", got)
	}
}

func TestSQLiteDSNPreservesWindowsPathAndExistingQuery(t *testing.T) {
	winPath := `C:\Users\demo\数据 目录\aiguling.db`
	dsn := sqliteDSN(winPath)
	if !strings.HasPrefix(dsn, winPath+"?") {
		t.Fatalf("Windows 路径被改写: %q", dsn)
	}
	if !strings.Contains(dsn, sqliteConnPragmas) {
		t.Fatalf("DSN 缺少连接级 PRAGMA: %q", dsn)
	}
	if sqliteIsMemory(winPath) {
		t.Fatalf("普通 Windows 路径被误判为内存库: %q", winPath)
	}

	existing := "file:shared.db?cache=shared&mode=memory"
	dsn = sqliteDSN(existing)
	if !strings.HasPrefix(dsn, existing+"&") {
		t.Fatalf("已有查询参数被破坏: %q", dsn)
	}
	if strings.Count(dsn, "?") != 1 {
		t.Fatalf("DSN 重复追加问号: %q", dsn)
	}
	if !sqliteIsMemory(existing) || !sqliteIsMemory(":memory:") || !sqliteIsMemory("file::memory:") {
		t.Fatal("内存库未被正确识别")
	}
}
