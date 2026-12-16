// Package researchdata 是 P1-01 研究数据管线的垂直切片：
// 独立研究库（data/research.db）+ 搜狐 raw 日线/指数回补 + 交易日历 + 质量门。
//
// 边界：本包只依赖标准库与 modernc.org/sqlite，不 import 业务 pkg；
// 不读写生产 data/aiguling.db；只读备份快照 reports/sprint0/backup/aiguling_pre_p0.db。
package researchdata

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// DB 是研究库句柄（独立文件，WAL）。
type DB struct {
	SQL  *sql.DB
	Path string
}

func dsn(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	// busy_timeout≥30s：与并行前向采集（forward-data）共享 data/research.db 时等待写锁，避免 SQLITE_BUSY。
	return path + sep + "_pragma=busy_timeout(30000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
}

// Open 打开（不存在则创建）研究库并幂等建表。
func Open(path string) (*DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("researchdata: db path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("researchdata: mkdir %s: %w", filepath.Dir(path), err)
	}
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("researchdata: open: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("researchdata: journal_mode: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("researchdata: init schema: %w", err)
	}
	return &DB{SQL: db, Path: path}, nil
}

// Close 关闭研究库。
func (d *DB) Close() error {
	if d == nil || d.SQL == nil {
		return nil
	}
	return d.SQL.Close()
}

// InitSchema 幂等建表（供 init 命令/测试使用）。
func (d *DB) InitSchema() error {
	if _, err := d.SQL.Exec(schemaSQL); err != nil {
		return fmt.Errorf("researchdata: init schema: %w", err)
	}
	return nil
}

// OpenReadOnlySnapshot 以 SQLite 只读 + immutable 模式打开备份快照；不会创建 WAL/SHM 或改写快照。
func OpenReadOnlySnapshot(path string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(abs); err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	dsn := "file:" + filepath.ToSlash(abs) + "?mode=ro&immutable=1"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("snapshot open: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("snapshot ping: %w", err)
	}
	return db, nil
}

// OpenReadOnly 以只读方式打开研究库（不写 data/research.db、不创建/修改 WAL/SHM、不执行 DDL/PRAGMA journal_mode）。
// 若当前无 -wal 文件（已 checkpoint 的静默库）→ mode=ro&immutable=1（不创建 -shm/-wal 边车文件，零文件系统副作用）；
// 若存在 -wal（可能有并发写者）→ mode=ro&busy_timeout=30s（与写者共存，边车文件已存在）。用于影子重算/审计等只读命令。
func OpenReadOnly(path string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(abs); err != nil {
		return nil, fmt.Errorf("researchdata: %w", err)
	}
	esc := filepath.ToSlash(abs)
	dsn := "file:" + esc + "?mode=ro&immutable=1"
	if fi, werr := os.Stat(abs + "-wal"); werr == nil && fi.Size() > 0 {
		// 有未 checkpoint 的 WAL（Size>0）：不能用 immutable（会忽略 WAL）；用 mode=ro 与写者共存（busy_timeout=30s）。
		// 0 字节 -wal（仅残留占位文件）无未落盘数据 → 仍用 immutable，避免创建/改写 -shm。
		dsn = "file:" + esc + "?mode=ro&_pragma=busy_timeout(30000)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("researchdata: open read-only: %w", err)
	}
	db.SetMaxOpenConns(2)
	if e := db.Ping(); e != nil {
		db.Close()
		return nil, fmt.Errorf("researchdata: ping read-only: %w", e)
	}
	return db, nil
}
