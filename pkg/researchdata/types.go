package researchdata

import (
	"context"
	"time"
)

// SourceSohu 是当前唯一真实抓取源标识。
const SourceSohu = "sohu"

// 限频与并发硬上限（P0-06/P1-01 约定：免费源 ≤2 QPS、并发 ≤2）。
const (
	MaxQPS     = 2.0
	DefaultQPS = 2.0
	MaxWorkers = 2
)

// DefaultFrom / DefaultTo 是 G1 三年默认区间（2024-01-02..2026-12-15）。
const (
	DefaultFrom = "2024-01-02"
	DefaultTo   = "2026-12-15"
)

// IndexCodes 是目标指数清单；前 4 条为 P1-01 必需宽基。
var IndexCodes = []string{
	"sh000300", "sh000905", "sh000852", "sh000985",
	"sh000001", "sz399001", "sz399006", "sh000688", "bj899050",
}

// RequiredIndices 是 G1 基准/宽基必需指数（DATA_SPEC §3.5）。
var RequiredIndices = []string{"sh000300", "sh000905", "sh000852", "sh000985"}

// Security 是 mkt_security 的研究主数据。
type Security struct {
	Code     string  `json:"code"`
	Code6    string  `json:"code6"`
	Exchange string  `json:"exchange"`
	Board    string  `json:"board"` // main|gem|star|bse
	Name     string  `json:"name"`
	IsST     bool    `json:"is_st"`
	LimitPct float64 `json:"limit_pct"` // 小数：0.10/0.20/0.30（主板/双创/北交所；主板 ST 实测 10%）
	Source   string  `json:"source"`
}

// Bar 是 raw 日线（用于股票与指数；字段口径统一为元/股/%）。
type Bar struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	Volume    float64 `json:"volume"`   // 股
	Amount    float64 `json:"amount"`   // 元
	Turnover  float64 `json:"turnover"` // %
	PctChg    float64 `json:"pct_chg"`  // %
	AdjFactor float64 `json:"adj_factor"`
	IsFinal   bool    `json:"is_final"`
	Source    string  `json:"source"`
	FetchedAt string  `json:"fetched_at"`
}

// ParseStats 记录一次解析的统计。
type ParseStats struct {
	Rows       int `json:"rows"`       // 解析并落在区间内的行数
	Skipped    int `json:"skipped"`    // 非法/越界被跳过行数
	Duplicates int `json:"duplicates"` // 重复日期（保留后出现的一行）
	TotalRows  int `json:"total_rows"` // 源返回 hq 行数
}

// Fetcher 是搜狐 hisHq 原始响应抓取抽象（测试可注入 fake）。
type Fetcher interface {
	// FetchHisHq 返回原始响应体；remoteCode 形如 cn_600519 / zs_000300。
	FetchHisHq(ctx context.Context, remoteCode, start, end string) ([]byte, error)
}

// Clock 注入时间（测试固定）。
type Clock func() time.Time

// SnapshotInfo 是只读快照的元数据。
type SnapshotInfo struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	Bytes     int64  `json:"bytes"`
	AsOfDate  string `json:"as_of_date"` // market_snapshots 最新日期
	TotalRows int    `json:"total_rows"`
	Kept      int    `json:"kept"`
	Excluded  int    `json:"excluded"`
	CorePool  int    `json:"core_pool"`
}

// SeedSummary 是 mkt_security 种子结果。
type SeedSummary struct {
	SnapshotDate string         `json:"snapshot_date"`
	SnapshotSHA  string         `json:"snapshot_sha256"`
	Total        int            `json:"total_rows"`
	Kept         int            `json:"kept"`
	Excluded     int            `json:"excluded"`
	ByBoard      map[string]int `json:"by_board"`
	ST           int            `json:"st"`
	CorePool     int            `json:"core_pool"`
	ExcludedList []string       `json:"excluded_list,omitempty"`
	RunID        string         `json:"run_id"`
}

// BackfillOptions 控制一次日线/指数回补。
type BackfillOptions struct {
	RunID       string
	Source      string // 默认 sohu
	Start       string // YYYY-MM-DD
	End         string // YYYY-MM-DD
	Codes       []string
	Workers     int     // 1..2
	QPS         float64 // 0<qps<=2
	MaxAttempts int     // 默认 3
	RetryBase   time.Duration
	Force       bool // 忽略已完成分片重新抓取
	Fetcher     Fetcher
	Now         Clock
	Logf        func(format string, args ...any)
	// MaxLogCodes 限制逐票日志数量（0=全部），避免全市场日志过大；默认全部。
	MaxLogCodes int
}

// BackfillSummary 是一次回补的汇总（也写入 run/part 表）。
type BackfillSummary struct {
	RunID         string        `json:"run_id"`
	Dataset       string        `json:"dataset"`
	Source        string        `json:"source"`
	Start         string        `json:"start"`
	End           string        `json:"end"`
	Total         int           `json:"total"`
	OK            int           `json:"ok"`
	Failed        int           `json:"failed"`
	Skipped       int           `json:"skipped"`
	RowsOK        int           `json:"rows_ok"`
	Attempts      int           `json:"attempts"`
	Retries       int           `json:"retries"`
	Status        string        `json:"status"` // ok|partial|failed
	FailedCodes   []string      `json:"failed_codes,omitempty"`
	SkippedCodes  []string      `json:"skipped_codes,omitempty"`
	Fallbacks     int           `json:"fallbacks"` // 指数回退到腾讯源成功的分片数
	FallbackCodes []string      `json:"fallback_codes,omitempty"`
	ElapsedMS     int64         `json:"elapsed_ms"`
	Elapsed       time.Duration `json:"-"`
}

// CalendarSummary 是交易日历生成结果。
type CalendarSummary struct {
	Anchor    string `json:"anchor"`
	Start     string `json:"start"`
	End       string `json:"end"`
	OpenDays  int    `json:"open_days"`
	Closed    int    `json:"closed_days"`
	Weekends  int    `json:"weekends"`
	Holidays  int    `json:"inferred_holidays"`
	FirstOpen string `json:"first_open"`
	LastOpen  string `json:"last_open"`
}

// RunOptions 是 `run` 子命令的完整选项。
type RunOptions struct {
	DBPath       string
	SnapshotPath string
	Tag          string // pilot|full|...
	All          bool   // true=全市场；false=pilot
	PilotSize    int
	Codes        []string // 显式代码列表（优先）
	From         string
	To           string
	Workers      int
	QPS          float64
	MaxAttempts  int
	Force        bool
	OutDir       string
	Fetcher      Fetcher
	Now          Clock
	Logf         func(format string, args ...any)
}

// RunSummary 是 `run` 的产出（写 reports/p1/<tag>_run.json）。
type RunSummary struct {
	Tag          string          `json:"tag"`
	Mode         string          `json:"mode"` // pilot|full|custom
	DBPath       string          `json:"db_path"`
	SnapshotPath string          `json:"snapshot_path"`
	SnapshotSHA  string          `json:"snapshot_sha256"`
	From         string          `json:"from"`
	To           string          `json:"to"`
	Source       string          `json:"source"`
	StartedAt    string          `json:"started_at"`
	FinishedAt   string          `json:"finished_at"`
	ElapsedMS    int64           `json:"elapsed_ms"`
	Codes        []string        `json:"codes"`
	CodeCount    int             `json:"code_count"`
	Seed         SeedSummary     `json:"seed"`
	Indices      BackfillSummary `json:"indices"`
	Daily        BackfillSummary `json:"daily"`
	Calendar     CalendarSummary `json:"calendar"`
	Quality      *QualityResult  `json:"quality"`
	CodesFile    string          `json:"codes_file"`
	ReportMD     string          `json:"report_md"`
	ReportJSON   string          `json:"report_json"`
	RunManifest  string          `json:"run_manifest"`
}
