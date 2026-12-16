// Package forwarddata 是 P1-02 前向采集的独立实现：
// 板块日度/成分、池内分钟、资金流 120d、新闻归档、盘中 3 分钟聚合、集合竞价与
// 快照扩展字段（独立表 mkt_market_snapshot_ext）。
//
// 边界：只写 reports/p1/forward/** 与 data/research.db 的前向表
// （mkt_sector_daily / mkt_sector_member / mkt_fund_flow_daily / mkt_news_item /
// mkt_minute_bar / mkt_intraday_aggregate / mkt_auction_snapshot /
// mkt_market_snapshot_ext）以及带 fwd- 前缀的 data_ingest_run / data_ingest_part；
// 不改 pkg/researchdata、cmd/researchdata、业务 pkg/cmd、生产库、config。
package forwarddata

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	// DefaultQPS 是单源默认限速（每源 ≤2 QPS）。
	DefaultQPS = 2.0
	// MaxQPS 是单源硬上限。
	MaxQPS = 2.0
	// DefaultWorkers 是默认并发（≤2）。
	DefaultWorkers = 2
	// MaxWorkers 是并发硬上限。
	MaxWorkers = 2
	// BusyTimeoutMS 是 SQLite 并发写等待时间（data-spec 同时写 research.db）。
	BusyTimeoutMS = 30000
)

// cst 是 A 股市场时区（UTC+8）。
var cst = time.FixedZone("CST", 8*3600)

// DB 是研究库句柄（独立文件；WAL + busy_timeout=30s）。
type DB struct {
	SQL  *sql.DB
	Path string
}

// sqlTx 是 *sql.Tx 的别名（便于事务回调签名简洁）。
type sqlTx = sql.Tx

func dsn(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=busy_timeout(30000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
}

// Open 打开研究库（不存在则创建）并幂等确保前向表存在。
func Open(path string) (*DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("forwarddata: db path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("forwarddata: mkdir: %w", err)
	}
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("forwarddata: open: %w", err)
	}
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("forwarddata: journal_mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA busy_timeout=30000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("forwarddata: busy_timeout: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("forwarddata: ensure schema: %w", err)
	}
	return &DB{SQL: db, Path: path}, nil
}

// Close 关闭句柄。
func (d *DB) Close() error {
	if d == nil || d.SQL == nil {
		return nil
	}
	return d.SQL.Close()
}

// schemaSQL 只包含前向表 + 本包读写依赖的共享表（全部 IF NOT EXISTS，与 research.db 现有定义一致）。
// 不修改、不重建 data-spec 已有表。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS mkt_sector_daily (
    date              TEXT NOT NULL,
    sector_kind       TEXT NOT NULL,
    sector_code       TEXT NOT NULL,
    sector_name       TEXT NOT NULL DEFAULT '',
    pct               REAL NOT NULL DEFAULT 0,
    amount            REAL NOT NULL DEFAULT 0,
    main_inflow       REAL NOT NULL DEFAULT 0,
    up                INTEGER NOT NULL DEFAULT 0,
    down              INTEGER NOT NULL DEFAULT 0,
    member_count      INTEGER NOT NULL DEFAULT 0,
    leader_code       TEXT NOT NULL DEFAULT '',
    leader_name       TEXT NOT NULL DEFAULT '',
    leader_pct        REAL NOT NULL DEFAULT 0,
    source            TEXT NOT NULL DEFAULT '',
    fetched_at        TEXT NOT NULL,
    PRIMARY KEY (date, sector_kind, sector_code)
);
CREATE TABLE IF NOT EXISTS mkt_sector_member (
    sector_kind     TEXT NOT NULL,
    sector_code     TEXT NOT NULL,
    sector_name     TEXT NOT NULL DEFAULT '',
    code            TEXT NOT NULL,
    effective_from  TEXT NOT NULL DEFAULT '',
    effective_to    TEXT NOT NULL DEFAULT '',
    confidence      TEXT NOT NULL DEFAULT 'observed',
    source          TEXT NOT NULL DEFAULT '',
    fetched_at      TEXT NOT NULL,
    PRIMARY KEY (sector_kind, sector_code, code, effective_from)
);
CREATE TABLE IF NOT EXISTS mkt_fund_flow_daily (
    date         TEXT NOT NULL,
    code         TEXT NOT NULL,
    main_net     REAL NOT NULL DEFAULT 0,
    super_net    REAL NOT NULL DEFAULT 0,
    big_net      REAL NOT NULL DEFAULT 0,
    mid_net      REAL NOT NULL DEFAULT 0,
    small_net    REAL NOT NULL DEFAULT 0,
    main_ratio   REAL NOT NULL DEFAULT 0,
    super_ratio  REAL NOT NULL DEFAULT 0,
    big_ratio    REAL NOT NULL DEFAULT 0,
    mid_ratio    REAL NOT NULL DEFAULT 0,
    small_ratio  REAL NOT NULL DEFAULT 0,
    close        REAL NOT NULL DEFAULT 0,
    pct_chg      REAL NOT NULL DEFAULT 0,
    source       TEXT NOT NULL DEFAULT 'eastmoney',
    fetched_at   TEXT NOT NULL,
    PRIMARY KEY (date, code)
);
CREATE TABLE IF NOT EXISTS mkt_news_item (
    item_key     TEXT PRIMARY KEY,
    source_id    TEXT NOT NULL,
    source_name  TEXT NOT NULL DEFAULT '',
    url          TEXT NOT NULL DEFAULT '',
    title        TEXT NOT NULL DEFAULT '',
    summary      TEXT NOT NULL DEFAULT '',
    body         TEXT NOT NULL DEFAULT '',
    published_at TEXT NOT NULL DEFAULT '',
    fetched_at   TEXT NOT NULL,
    stocks_json  TEXT NOT NULL DEFAULT '[]',
    tags_json    TEXT NOT NULL DEFAULT '[]',
    category     TEXT NOT NULL DEFAULT '',
    raw_json     TEXT NOT NULL DEFAULT '{}',
    archived_via TEXT NOT NULL DEFAULT 'forward'
);
CREATE TABLE IF NOT EXISTS mkt_minute_bar (
    code       TEXT NOT NULL,
    trade_date TEXT NOT NULL,
    bar_time   TEXT NOT NULL,
    period_min INTEGER NOT NULL DEFAULT 1,
    open REAL NOT NULL, high REAL NOT NULL, low REAL NOT NULL, close REAL NOT NULL,
    volume     REAL NOT NULL DEFAULT 0,
    amount     REAL NOT NULL DEFAULT 0,
    source     TEXT NOT NULL DEFAULT '',
    fetched_at TEXT NOT NULL,
    PRIMARY KEY (code, trade_date, bar_time, period_min)
);
CREATE TABLE IF NOT EXISTS mkt_intraday_aggregate (
    date          TEXT NOT NULL,
    ts            TEXT NOT NULL,
    session       TEXT NOT NULL DEFAULT '',
    universe      INTEGER NOT NULL DEFAULT 0,
    up            INTEGER NOT NULL DEFAULT 0,
    down          INTEGER NOT NULL DEFAULT 0,
    flat          INTEGER NOT NULL DEFAULT 0,
    limit_up      INTEGER NOT NULL DEFAULT 0,
    limit_down    INTEGER NOT NULL DEFAULT 0,
    broken        INTEGER NOT NULL DEFAULT 0,
    amount        REAL NOT NULL DEFAULT 0,
    median_pct    REAL NOT NULL DEFAULT 0,
    source        TEXT NOT NULL DEFAULT '',
    captured_at   TEXT NOT NULL,
    PRIMARY KEY (date, ts)
);
CREATE TABLE IF NOT EXISTS mkt_auction_snapshot (
    date         TEXT NOT NULL,
    code         TEXT NOT NULL,
    ts           TEXT NOT NULL,
    phase        TEXT NOT NULL DEFAULT '',
    price        REAL NOT NULL DEFAULT 0,
    matched_vol  REAL NOT NULL DEFAULT 0,
    matched_amt  REAL NOT NULL DEFAULT 0,
    source       TEXT NOT NULL DEFAULT '',
    fetched_at   TEXT NOT NULL,
    PRIMARY KEY (date, code, ts)
);
CREATE TABLE IF NOT EXISTS mkt_market_snapshot_ext (
    date                 TEXT NOT NULL,
    code                 TEXT NOT NULL,
    volume_ratio         REAL,
    industry             TEXT,
    concepts_json        TEXT,
    main_inflow          REAL,
    main_inflow_ratio    REAL,
    flow_json            TEXT,
    source_provenance_json TEXT NOT NULL DEFAULT '{}',
    fetched_at           TEXT NOT NULL,
    PRIMARY KEY (date, code)
);
CREATE TABLE IF NOT EXISTS data_ingest_run (
    run_id        TEXT PRIMARY KEY,
    dataset       TEXT NOT NULL,
    source        TEXT NOT NULL,
    mode          TEXT NOT NULL DEFAULT 'backfill',
    params_json   TEXT NOT NULL DEFAULT '{}',
    started_at    TEXT NOT NULL,
    finished_at   TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'running',
    rows_ok       INTEGER NOT NULL DEFAULT 0,
    rows_fail     INTEGER NOT NULL DEFAULT 0,
    error         TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS data_ingest_part (
    run_id        TEXT NOT NULL,
    code          TEXT NOT NULL,
    date_from     TEXT NOT NULL,
    date_to       TEXT NOT NULL,
    source        TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'ok',
    rows          INTEGER NOT NULL DEFAULT 0,
    attempts      INTEGER NOT NULL DEFAULT 1,
    error         TEXT NOT NULL DEFAULT '',
    raw_sha256    TEXT NOT NULL DEFAULT '',
    finished_at   TEXT NOT NULL,
    PRIMARY KEY (run_id, code, date_from, date_to)
);
CREATE TABLE IF NOT EXISTS mkt_trading_calendar (
    date       TEXT PRIMARY KEY,
    is_open    INTEGER NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    source     TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS mkt_security (
    code          TEXT PRIMARY KEY,
    code6         TEXT NOT NULL,
    exchange      TEXT NOT NULL,
    board         TEXT NOT NULL,
    name          TEXT NOT NULL DEFAULT '',
    list_date     TEXT NOT NULL DEFAULT '',
    delist_date   TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'listed',
    is_st         INTEGER NOT NULL DEFAULT 0,
    total_shares  REAL NOT NULL DEFAULT 0,
    float_shares  REAL NOT NULL DEFAULT 0,
    industry      TEXT NOT NULL DEFAULT '',
    region        TEXT NOT NULL DEFAULT '',
    concepts_json TEXT NOT NULL DEFAULT '[]',
    limit_pct     REAL NOT NULL DEFAULT 0.10,
    source        TEXT NOT NULL DEFAULT '',
    updated_at    TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS mkt_market_snapshot (
    date           TEXT NOT NULL,
    code           TEXT NOT NULL,
    name           TEXT NOT NULL DEFAULT '',
    open           REAL NOT NULL DEFAULT 0,
    high           REAL NOT NULL DEFAULT 0,
    low            REAL NOT NULL DEFAULT 0,
    close          REAL NOT NULL DEFAULT 0,
    prev_close     REAL NOT NULL DEFAULT 0,
    pct            REAL NOT NULL DEFAULT 0,
    volume         REAL NOT NULL DEFAULT 0,
    amount         REAL NOT NULL DEFAULT 0,
    turnover       REAL NOT NULL DEFAULT 0,
    pe             REAL NOT NULL DEFAULT 0,
    pb             REAL NOT NULL DEFAULT 0,
    total_cap      REAL NOT NULL DEFAULT 0,
    float_cap      REAL NOT NULL DEFAULT 0,
    volume_ratio   REAL NOT NULL DEFAULT 0,
    pct60          REAL NOT NULL DEFAULT 0,
    ytd            REAL NOT NULL DEFAULT 0,
    industry       TEXT NOT NULL DEFAULT '',
    concepts_json  TEXT NOT NULL DEFAULT '[]',
    is_st          INTEGER NOT NULL DEFAULT 0,
    is_new         INTEGER NOT NULL DEFAULT 0,
    is_halt        INTEGER NOT NULL DEFAULT 0,
    limit_up       INTEGER NOT NULL DEFAULT 0,
    limit_down     INTEGER NOT NULL DEFAULT 0,
    broken         INTEGER NOT NULL DEFAULT 0,
    main_inflow    REAL NOT NULL DEFAULT 0,
    main_inflow_ratio REAL NOT NULL DEFAULT 0,
    flow_json      TEXT NOT NULL DEFAULT '',
    source         TEXT NOT NULL DEFAULT '',
    captured_at    TEXT NOT NULL,
    PRIMARY KEY (date, code)
);
`

func isBusyErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "sqlite_busy") || strings.Contains(s, "database is locked") ||
		strings.Contains(s, "database table is locked") || strings.Contains(s, "busy")
}

// retryBusy 在 SQLite 并发写冲突（busy/locked）时重试；busy_timeout 已 30s，这里再做有限兜底。
func retryBusy(ctx context.Context, fn func() error) error {
	delays := []time.Duration{200 * time.Millisecond, 500 * time.Millisecond, 1 * time.Second, 2 * time.Second, 3 * time.Second}
	var err error
	for attempt := 0; attempt <= len(delays); attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err = fn()
		if err == nil || !isBusyErr(err) {
			return err
		}
		if attempt < len(delays) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delays[attempt]):
			}
		}
	}
	return err
}

// withTx 运行一个短事务（busy 自动重试）。fn 内不要做网络请求或长时间等待。
func (d *DB) withTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	return retryBusy(ctx, func() error {
		tx, err := d.SQL.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if err := fn(tx); err != nil {
			_ = tx.Rollback()
			return err
		}
		return tx.Commit()
	})
}

// exec 带 busy 重试的单条写。
func (d *DB) exec(ctx context.Context, query string, args ...any) error {
	return retryBusy(ctx, func() error {
		_, err := d.SQL.ExecContext(ctx, query, args...)
		return err
	})
}

// Exec 供命令/测试使用（带 busy 重试）。
func (d *DB) Exec(ctx context.Context, query string, args ...any) error {
	return d.exec(ctx, query, args...)
}

// RunInfo 是一次采集运行的元数据（写入 data_ingest_run，run_id 以 fwd- 开头）。
type RunInfo struct {
	RunID      string
	Dataset    string
	Source     string
	Mode       string // forward|backfill
	ParamsJSON string
	StartedAt  string
	FinishedAt string
	Status     string // running|ok|partial|failed
	RowsOK     int
	RowsFail   int
	Error      string
}

// BeginRun 写入 running 状态的 run 行（同 run_id 覆盖，幂等）。
func (d *DB) BeginRun(ctx context.Context, r RunInfo) error {
	if r.ParamsJSON == "" {
		r.ParamsJSON = "{}"
	}
	if r.Mode == "" {
		r.Mode = "forward"
	}
	if r.StartedAt == "" {
		r.StartedAt = NowStr()
	}
	if r.Status == "" {
		r.Status = "running"
	}
	return d.exec(ctx, `INSERT INTO data_ingest_run(run_id,dataset,source,mode,params_json,started_at,finished_at,status,rows_ok,rows_fail,error)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(run_id) DO UPDATE SET dataset=excluded.dataset,source=excluded.source,mode=excluded.mode,
		params_json=excluded.params_json,started_at=excluded.started_at,finished_at=excluded.finished_at,
		status=excluded.status,rows_ok=excluded.rows_ok,rows_fail=excluded.rows_fail,error=excluded.error`,
		r.RunID, r.Dataset, r.Source, r.Mode, r.ParamsJSON, r.StartedAt, r.FinishedAt, r.Status, r.RowsOK, r.RowsFail, r.Error)
}

// FinishRun 更新 run 行结束状态。
func (d *DB) FinishRun(ctx context.Context, r RunInfo) error {
	if r.FinishedAt == "" {
		r.FinishedAt = NowStr()
	}
	if r.ParamsJSON == "" {
		r.ParamsJSON = "{}"
	}
	return d.exec(ctx, `UPDATE data_ingest_run SET finished_at=?, status=?, rows_ok=?, rows_fail=?, error=?, params_json=?, source=?, mode=? WHERE run_id=?`,
		r.FinishedAt, r.Status, r.RowsOK, r.RowsFail, r.Error, r.ParamsJSON, r.Source, r.Mode, r.RunID)
}

// Part 是 data_ingest_part 的一行（逐请求/逐票原始证据，含 raw sha256）。
type Part struct {
	RunID      string
	Code       string
	DateFrom   string
	DateTo     string
	Source     string
	Status     string
	Rows       int
	Attempts   int
	Error      string
	RawSHA256  string
	FinishedAt string
}

// UpsertPart 写入/覆盖分片证据。
func (d *DB) UpsertPart(ctx context.Context, p Part) error {
	if p.Status == "" {
		p.Status = "ok"
	}
	if p.Attempts <= 0 {
		p.Attempts = 1
	}
	if p.FinishedAt == "" {
		p.FinishedAt = NowStr()
	}
	return d.exec(ctx, `INSERT INTO data_ingest_part(run_id,code,date_from,date_to,source,status,rows,attempts,error,raw_sha256,finished_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(run_id,code,date_from,date_to) DO UPDATE SET source=excluded.source,status=excluded.status,rows=excluded.rows,
		attempts=excluded.attempts,error=excluded.error,raw_sha256=excluded.raw_sha256,finished_at=excluded.finished_at`,
		p.RunID, p.Code, p.DateFrom, p.DateTo, p.Source, p.Status, p.Rows, p.Attempts, p.Error, p.RawSHA256, p.FinishedAt)
}

// Security 是 mkt_security 的最小投影。
type Security struct {
	Code     string
	Code6    string
	Exchange string
	Board    string
	Name     string
	ListDate string
	IsST     bool
	LimitPct float64
	Status   string
}

// Universe 读取全市场证券清单（mkt_security）。
func (d *DB) Universe(ctx context.Context) ([]Security, error) {
	rows, err := d.SQL.QueryContext(ctx, `SELECT code,code6,exchange,board,name,list_date,is_st,limit_pct,status FROM mkt_security ORDER BY code`)
	if err != nil {
		return nil, fmt.Errorf("load universe: %w", err)
	}
	defer rows.Close()
	var out []Security
	for rows.Next() {
		var s Security
		var isST int
		if err := rows.Scan(&s.Code, &s.Code6, &s.Exchange, &s.Board, &s.Name, &s.ListDate, &isST, &s.LimitPct, &s.Status); err != nil {
			return nil, err
		}
		s.IsST = isST != 0
		out = append(out, s)
	}
	return out, rows.Err()
}

// TradingDayInfo 是交易日历查询结果。
type TradingDayInfo struct {
	Date       string `json:"date"`
	InCalendar bool   `json:"in_calendar"`
	IsOpen     bool   `json:"is_open"`
	Note       string `json:"note"`
	Source     string `json:"source"`
}

// TradingDay 查询 mkt_trading_calendar；日历未覆盖时按工作日兜底（与 run_eod 守卫对齐）。
func (d *DB) TradingDay(ctx context.Context, date string) (TradingDayInfo, error) {
	info := TradingDayInfo{Date: date}
	var open int
	err := d.SQL.QueryRowContext(ctx, `SELECT is_open, note, source FROM mkt_trading_calendar WHERE date=?`, date).Scan(&open, &info.Note, &info.Source)
	if err == nil {
		info.InCalendar = true
		info.IsOpen = open != 0
		return info, nil
	}
	if err != sql.ErrNoRows {
		return info, err
	}
	t, perr := time.ParseInLocation("2006-01-02", date, cst)
	if perr != nil {
		return info, perr
	}
	wd := t.Weekday()
	info.IsOpen = wd != time.Saturday && wd != time.Sunday
	info.Note = "calendar_missing:weekday_fallback"
	info.Source = "fallback:weekday"
	return info, nil
}

// OpenDates 返回日历中 is_open=1 的日期（升序），用于新股无涨跌停判定。
func (d *DB) OpenDates(ctx context.Context) ([]string, error) {
	rows, err := d.SQL.QueryContext(ctx, `SELECT date FROM mkt_trading_calendar WHERE is_open=1 ORDER BY date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SnapshotRow 是 mkt_market_snapshot 的最小投影（池选择/板块派生/增强）。
type SnapshotRow struct {
	Code      string
	Name      string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	PrevClose float64
	Pct       float64
	Volume    float64
	Amount    float64
	Turnover  float64
	IsST      bool
	IsNew     bool
	IsHalt    bool
}

// LoadSnapshot 读取指定日期的快照。
func (d *DB) LoadSnapshot(ctx context.Context, date string) ([]SnapshotRow, error) {
	rows, err := d.SQL.QueryContext(ctx, `SELECT code,name,open,high,low,close,prev_close,pct,volume,amount,turnover,is_st,is_new,is_halt FROM mkt_market_snapshot WHERE date=? ORDER BY code`, date)
	if err != nil {
		return nil, fmt.Errorf("load snapshot %s: %w", date, err)
	}
	defer rows.Close()
	var out []SnapshotRow
	for rows.Next() {
		var r SnapshotRow
		var st, nw, halt int
		if err := rows.Scan(&r.Code, &r.Name, &r.Open, &r.High, &r.Low, &r.Close, &r.PrevClose, &r.Pct, &r.Volume, &r.Amount, &r.Turnover, &st, &nw, &halt); err != nil {
			return nil, err
		}
		r.IsST, r.IsNew, r.IsHalt = st != 0, nw != 0, halt != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// LatestSnapshotDate 返回 date 当日或之前最近一个已有 mkt_market_snapshot 的日期（无则 ""）。
// 用于分钟池回退：分钟任务 15:12 运行时当日 EOD 快照（15:35 才写）尚不存在。
func (d *DB) LatestSnapshotDate(ctx context.Context, date string) (string, error) {
	var dt string
	if err := d.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(date),'') FROM mkt_market_snapshot WHERE date<=?`, date).Scan(&dt); err != nil {
		return "", err
	}
	return dt, nil
}

// WriteJSONFile 把结果写成 UTF-8 JSON 文件（自动建目录）。
func WriteJSONFile(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

// WriteTextFile 写 UTF-8 文本文件（自动建目录）。
func WriteTextFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// NowStr 返回 CST 当前时间（"YYYY-MM-DD HH:MM:SS"）。
func NowStr() string { return time.Now().In(cst).Format("2006-01-02 15:04:05") }

// NowCST 返回 CST 当前时间。
func NowCST() time.Time { return time.Now().In(cst) }

// TodayCST 返回 CST 今日日期。
func TodayCST() string { return NowCST().Format("2006-01-02") }

// Round2 四舍五入保留 2 位。
func Round2(v float64) float64 { return math.Round(v*100) / 100 }

// Round4 四舍五入保留 4 位。
func Round4(v float64) float64 { return math.Round(v*10000) / 10000 }

// openDaysBetween 返回 (from, to] 或 [from, to] 区间内开市天数；含 from。
func openDaysBetween(openDates []string, from, to string) int {
	if from == "" || to == "" || from > to {
		return 0
	}
	n := 0
	for _, d := range openDates {
		if d >= from && d <= to {
			n++
		}
	}
	return n
}

// IsNewNoLimit 返回该证券在 date 是否处于「上市前 5 个交易日无涨跌停」窗口。
// 日历未覆盖时用 7 个自然日保守兜底。
func IsNewNoLimit(listDate, date string, openDates []string) bool {
	if listDate == "" || date == "" || listDate > date {
		return false
	}
	// 仅当日历完整覆盖 [listDate, date] 时才用交易日精确计数；否则退回 7 个自然日保守判定，
	// 避免用不完整日历把老股票误判为新股。
	if len(openDates) > 0 && listDate >= openDates[0] && date <= openDates[len(openDates)-1] {
		return openDaysBetween(openDates, listDate, date) <= 5
	}
	ld, err1 := time.ParseInLocation("2006-01-02", listDate, cst)
	dd, err2 := time.ParseInLocation("2006-01-02", date, cst)
	if err1 != nil || err2 != nil {
		return false
	}
	return dd.Sub(ld) <= 7*24*time.Hour
}

// LimitPrices 返回涨停价/跌停价；无涨跌停限制（新股窗口）时 ok=false。
func LimitPrices(prevClose float64, sec Security, noLimit bool) (up, down float64, ok bool) {
	if noLimit || prevClose <= 0 {
		return 0, 0, false
	}
	lp := sec.LimitPct
	if lp <= 0 {
		switch sec.Board {
		case "gem", "star":
			lp = 0.20
		case "bse":
			lp = 0.30
		default:
			lp = 0.10
			if sec.IsST {
				lp = 0.05
			}
		}
	}
	return Round2(prevClose * (1 + lp)), Round2(prevClose * (1 - lp)), true
}

// guardCollectWindow 是收盘后采集的共用守卫（与 run_eod.ps1 对齐）：
//   - 非交易日（含日历 is_open=0）跳过；
//   - 目标=今日且未到 minHM（默认 15:05）时跳过，防止盘中值污染 EOD 类数据；
//   - 日历未覆盖的工作日由调用方加 warning 后继续（与 eod 一致）。
func guardCollectWindow(td TradingDayInfo, date string, dry bool, ignore bool, minHM string) (skip bool, reason string) {
	if ignore {
		return false, ""
	}
	if !td.IsOpen {
		return true, "non_trading_day:" + date + ":" + td.Note
	}
	if !dry && date == TodayCST() && NowCST().Format("15:04") < minHM {
		return true, "before_collect_window:" + minHM + " now=" + NowCST().Format("15:04")
	}
	return false, ""
}
