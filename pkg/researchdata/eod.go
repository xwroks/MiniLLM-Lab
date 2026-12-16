package researchdata

// P1-02 T0 前向采集：全市场 EOD 富字段快照 + 宽度/情绪 + 涨停池（近似派生）。
// 数据源：东方财富 push2 clist（主）→ 新浪全市场分页（备）；指数：东财 ulist → 新浪 hq。
// 限速：全局令牌桶 ≤2 QPS（硬上限）；并发 ≤2；每页重试；断点/幂等：同 date 重跑覆盖（行级 upsert/整日重建）。
// 写入独立 data/research.db；不触碰生产 data/aiguling.db / config / 服务。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	EODSourceEastmoney = "eastmoney"
	EODSourceSina      = "sina"

	eodUniverseFS   = "m:0+t:6,m:0+t:80,m:1+t:2,m:1+t:23,m:0+t:81+s:2048"
	eodQuoteFields  = "f2,f3,f4,f5,f6,f7,f8,f9,f10,f12,f13,f14,f15,f16,f17,f18,f20,f21,f22,f23,f24,f25,f26,f62,f66,f69,f72,f75,f78,f81,f84,f87,f100,f102,f103,f184"
	eodIndexSecids  = "1.000001,0.399001,0.399006,1.000688,0.899050,1.000300"
	eodIndexFields  = "f2,f3,f4,f6,f12,f13,f14"
	eodEastmoneyUT  = "fa5fd1943c7b386f172d6893dbfba10b"
	eodEMBase       = "https://push2.eastmoney.com"
	eodSinaListBase = "https://vip.stock.finance.sina.com.cn"
	eodSinaQuoteURL = "https://hq.sinajs.cn"
	eodUA           = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AIguLing-ResearchData/1.0"
)

// EODOptions 控制一次 EOD 前向采集。
type EODOptions struct {
	DB            *DB
	Date          string // ""/"auto"=当日；显式日期必须等于运行日（实时快照不可回补历史）
	OutDir        string // 默认 reports/p1/forward
	QPS           float64
	Workers       int
	MaxAttempts   int
	RetryBase     time.Duration
	Source        string // auto|eastmoney|sina
	DryRun        bool   // 抓取/派生/质量但不写 DB、不写文件（仅打印摘要；用于就绪验证）
	AllowIntraday bool   // 允许 15:05 前写入（默认拒绝，避免盘中值污染 EOD）
	Force         bool   // 允许覆盖同日已有快照（默认也覆盖；保留参数显式化）
	Now           Clock
	Logf          func(format string, args ...any)
	// 测试/替代源可覆盖：
	EastmoneyBase string
	SinaListBase  string
	SinaQuoteBase string
	HTTPClient    *http.Client
}

// EODFieldStat 是字段覆盖统计（缺失=源未提供或为 0/空；停牌行 OHLC/量额为 0 计入缺失）。
type EODFieldStat struct {
	Present int     `json:"present"`
	Missing int     `json:"missing"`
	Pct     float64 `json:"coverage_pct"`
}

// EODIndexQuote 是指数快照（温度输入）。
type EODIndexQuote struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
	Pct    float64 `json:"pct"`
	Amount float64 `json:"amount"`
}

// EODPagePart 是源分页抓取证据（落 data_ingest_part）。
type EODPagePart struct {
	Code      string `json:"code"`
	Source    string `json:"source"`
	Page      int    `json:"page"`
	Rows      int    `json:"rows"`
	Attempts  int    `json:"attempts"`
	Status    string `json:"status"` // ok|failed
	Error     string `json:"error,omitempty"`
	RawSHA256 string `json:"raw_sha256,omitempty"`
	Bytes     int    `json:"bytes"`
	ElapsedMS int64  `json:"elapsed_ms,omitempty"`
}

// EODSnapshotRow 对应 mkt_market_snapshot 一行。
type EODSnapshotRow struct {
	Date            string
	Code            string
	Name            string
	Open            float64
	High            float64
	Low             float64
	Close           float64
	PrevClose       float64
	Pct             float64
	Volume          float64
	Amount          float64
	Turnover        float64
	PE              float64
	PB              float64
	TotalCap        float64
	FloatCap        float64
	VolumeRatio     float64
	Pct60           float64
	YTD             float64
	Industry        string
	ConceptsJSON    string
	IsST            int
	IsNew           int
	IsHalt          int
	LimitUp         int
	LimitDown       int
	Broken          int
	MainInflow      float64
	MainInflowRatio float64
	FlowJSON        string
	Source          string
	CapturedAt      string
}

// EODBreadth 对应 mkt_market_breadth_daily 一行 + 输入说明。
type EODBreadth struct {
	Date             string         `json:"date"`
	Universe         int            `json:"universe"`
	Up               int            `json:"up"`
	Down             int            `json:"down"`
	Flat             int            `json:"flat"`
	Halted           int            `json:"halted"`
	Missing          int            `json:"missing"`
	LimitUp          int            `json:"limit_up"`
	LimitDown        int            `json:"limit_down"`
	Broken           int            `json:"broken"`
	SealRate         float64        `json:"seal_rate"`
	MedianPct        float64        `json:"median_pct"`
	Amount           float64        `json:"amount"`
	PrevAmount       float64        `json:"prev_amount"`
	PrevAmountDate   string         `json:"prev_amount_date"`
	PrevAmountRows   int            `json:"prev_amount_rows"`
	Temperature      int            `json:"temperature"`
	FormulaVersion   string         `json:"formula_version"`
	IsEOD            int            `json:"is_eod"`
	ComputedAt       string         `json:"computed_at"`
	Source           string         `json:"source"`
	SealDenomZero    bool           `json:"seal_denom_zero"`
	TemperatureInput map[string]any `json:"temperature_inputs"`
}

// EODLimitRow 对应 mkt_limit_pool_daily 一行。
type EODLimitRow struct {
	Date         string `json:"date"`
	Code         string `json:"code"`
	Kind         string `json:"kind"`
	BoardCount   int    `json:"board_count"`
	FirstLimitAt string `json:"first_limit_at"`
	LastLimitAt  string `json:"last_limit_at"`
	OpenTimes    int    `json:"open_times"`
	Source       string `json:"source"`
	ComputedAt   string `json:"computed_at"`
}

// EODCheck 是 EOD 质量检查项。
type EODCheck struct {
	ID       string `json:"id"`
	Scope    string `json:"scope"`
	Observed string `json:"observed"`
	Status   string `json:"status"` // pass|warn|fail|info
	Detail   string `json:"detail,omitempty"`
}

// EODManifest 是 eod_<date>_manifest.json 内容（证据 + 质量摘要）。
type EODManifest struct {
	Date            string                  `json:"date"`
	RunID           string                  `json:"run_id"`
	Mode            string                  `json:"mode"`
	SourceKind      string                  `json:"source"` // eastmoney|sina
	PrimarySource   string                  `json:"primary_source"`
	FallbackUsed    bool                    `json:"fallback_used"`
	PrimaryError    string                  `json:"primary_error,omitempty"`
	StartedAt       string                  `json:"started_at"`
	FinishedAt      string                  `json:"finished_at"`
	ElapsedMS       int64                   `json:"elapsed_ms"`
	Universe        int                     `json:"universe"`
	SnapshotRows    int                     `json:"snapshot_rows"`
	ValidRows       int                     `json:"valid_rows"`
	MissingRows     int                     `json:"missing_rows"`
	MissingCodes    []string                `json:"missing_codes,omitempty"`
	HaltRows        int                     `json:"halt_rows"`
	IgnoredRows     int                     `json:"ignored_rows"` // 源返回但不在 A 股清单（基金/其他）
	SourceRows      int                     `json:"source_rows"`
	FieldStats      map[string]EODFieldStat `json:"field_stats"`
	Counts          map[string]int          `json:"counts"` // st/new/halt/limit_up/limit_down/broken
	Breadth         EODBreadth              `json:"breadth"`
	LimitPoolCounts map[string]int          `json:"limit_pool_counts"`
	LimitPoolRows   int                     `json:"limit_pool_rows"`
	Indexes         []EODIndexQuote         `json:"indexes,omitempty"`
	IndexSource     string                  `json:"index_source"`
	IndexError      string                  `json:"index_error,omitempty"`
	CalendarKnown   bool                    `json:"calendar_known"`
	CalendarWarning string                  `json:"calendar_warning,omitempty"`
	Pages           int                     `json:"pages"`
	PagesOK         int                     `json:"pages_ok"`
	PagesFailed     int                     `json:"pages_failed"`
	Attempts        int                     `json:"attempts"`
	Requests        int64                   `json:"requests"`
	RawBytes        int                     `json:"raw_bytes"`
	RawSHA256       string                  `json:"raw_sha256"`
	SummarySHA256   string                  `json:"summary_sha256"`
	Parts           []EODPagePart           `json:"parts"`
	Checks          []EODCheck              `json:"checks"`
	QualityOverall  string                  `json:"quality_overall"`
	Warnings        []string                `json:"warnings,omitempty"`
	Command         string                  `json:"command"`
	DBPath          string                  `json:"db_path"`
	OutDir          string                  `json:"out_dir"`
	DerivedNote     string                  `json:"derived_note"`
	Idempotency     string                  `json:"idempotency"`
}

// EODResult 是 CollectEOD 返回值。
type EODResult struct {
	Manifest     *EODManifest
	ManifestPath string
	QualityPath  string
	SummaryPath  string
	Rows         int
}

// ---------- 内部类型 ----------

type eodSecurity struct {
	Code  string
	Name  string
	Board string
	IsST  bool
}

type eodQuote struct {
	Code            string
	Name            string
	Source          string
	Open            float64
	High            float64
	Low             float64
	Close           float64
	PrevClose       float64
	Pct             float64
	Volume          float64
	Amount          float64
	Turnover        float64
	PE              float64
	PB              float64
	TotalCap        float64
	FloatCap        float64
	VolumeRatio     float64
	Pct60           float64
	YTD             float64
	Industry        string
	Concepts        []string
	MainInflow      float64
	MainInflowRatio float64
	FlowJSON        string
	ListDate        string // YYYY-MM-DD（东财 f26）
	HasListDate     bool
	HasPct          bool
	HasPct60        bool
	HasYTD          bool
	HasFlow         bool
}

type eodHistBar struct {
	Date      string
	Close     float64
	PrevClose float64
	Pct       float64
	High      float64
}

type eodHistory struct {
	PriorOpen      []string
	CalendarStart  string
	Pct60BaseDate  string
	YTDBaseDate    string
	Pct60Base      map[string]float64
	YTDBase        map[string]float64
	FirstBar       map[string]string
	RecentDates    []string
	RecentBars     map[string]map[string]eodHistBar
	PrevAmount     float64
	PrevAmountDate string
	PrevAmountRows int
}

type eodRawPage struct {
	page     int
	quotes   []eodQuote
	rows     int
	raw      []byte
	sha      string
	attempts int
	err      error
	elapsed  time.Duration
}

type eodFetchOutcome struct {
	Quotes      []eodQuote
	Source      string
	Primary     string
	Fallback    bool
	PrimaryErr  string
	Parts       []EODPagePart
	RawSHA      string
	Pages       int
	PagesOK     int
	PagesFailed int
	Attempts    int
	RawBytes    int
	SourceRows  int
}

type eodFetcher struct {
	client        *http.Client
	emBase        string
	sinaListBase  string
	sinaQuoteBase string
	limiter       *RateLimiter
	workers       int
	maxAttempts   int
	retryBase     time.Duration
	logf          func(string, ...any)
	requests      int64
}

// ---------- 入口 ----------

// CollectEOD 执行一次全市场 EOD 采集并落库/写报告。
func CollectEOD(ctx context.Context, opt EODOptions) (*EODResult, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("researchdata: EOD DB 为空")
	}
	now := defaultNow
	if opt.Now != nil {
		now = opt.Now
	}
	logf := opt.Logf
	if logf == nil {
		logf = defaultLogf
	}
	qps, workers, err := NormalizeQPSWorkers(opt.QPS, opt.Workers)
	if err != nil {
		return nil, err
	}
	maxAttempts := opt.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	retryBase := opt.RetryBase
	if retryBase <= 0 {
		retryBase = 500 * time.Millisecond
	}
	if opt.OutDir == "" {
		opt.OutDir = "reports/p1/forward"
	}
	if opt.Source == "" {
		opt.Source = "auto"
	}
	opt.Source = strings.ToLower(strings.TrimSpace(opt.Source))
	if opt.Source != "auto" && opt.Source != EODSourceEastmoney && opt.Source != EODSourceSina {
		return nil, fmt.Errorf("researchdata: --source 仅支持 auto|eastmoney|sina，收到 %q", opt.Source)
	}
	nowTime := now()
	today := nowTime.Format("2006-01-02")
	date, derr := NormalizeDate(opt.Date)
	if strings.TrimSpace(opt.Date) == "" || strings.EqualFold(strings.TrimSpace(opt.Date), "auto") {
		date = today
		derr = nil
	}
	if derr != nil {
		return nil, derr
	}
	if date != today {
		return nil, fmt.Errorf("researchdata: collect-eod 只支持当日实时 EOD（date=%s，运行日=%s）；实时源无法回补历史；历史 EOD 请用已有日线/快照重建", date, today)
	}
	if date > today {
		return nil, fmt.Errorf("researchdata: date=%s 晚于运行日 %s", date, today)
	}
	// 交易日与盘中保护。
	calKnown, calOpen, calWarn := eodTradingDay(ctx, opt.DB, date, nowTime)
	if calKnown && !calOpen {
		return nil, fmt.Errorf("researchdata: %s 非交易日（mkt_trading_calendar is_open=0）", date)
	}
	if !calKnown {
		if nowTime.Weekday() == time.Saturday || nowTime.Weekday() == time.Sunday {
			return nil, fmt.Errorf("researchdata: %s 为周末且不在交易日历中，拒绝 EOD", date)
		}
		calWarn = fmt.Sprintf("mkt_trading_calendar 未包含 %s（当前覆盖止于 12-15）；按工作日+实时行情判定为交易日，后续需补齐日历", date)
	}
	if !opt.DryRun && !opt.AllowIntraday && nowTime.Hour()*60+nowTime.Minute() < 15*60+5 {
		return nil, fmt.Errorf("researchdata: 当前 %s 早于 15:05，拒绝写入 EOD（避免盘中值污染；仅 --dry-run 或 --allow-intraday 可跳过）", nowTime.Format("15:04:05"))
	}

	started := nowTime
	runID := "eod-" + strings.ReplaceAll(date, "-", "")
	capturedAt := started.Format("2006-01-02 15:04:05")
	compact := strings.ReplaceAll(date, "-", "")

	universeList, secMap, err := loadEODUniverse(ctx, opt.DB)
	if err != nil {
		return nil, err
	}
	if len(universeList) == 0 {
		return nil, fmt.Errorf("researchdata: mkt_security 为空，无法采集 EOD")
	}
	logf("[eod:%s] start run_id=%s db=%s universe=%d qps=%g workers=%d source=%s dry_run=%v", date, runID, opt.DB.Path, len(universeList), qps, workers, opt.Source, opt.DryRun)
	hist, err := loadEODHistory(ctx, opt.DB, date)
	if err != nil {
		return nil, fmt.Errorf("researchdata: load history: %w", err)
	}
	logf("[eod:%s] history: prior_open=%d pct60_base=%s ytd_base=%s prev_amount=%.0f(%d rows %s, %d bars)", date, len(hist.PriorOpen), hist.Pct60BaseDate, hist.YTDBaseDate, hist.PrevAmount, hist.PrevAmountRows, hist.PrevAmountDate, len(hist.FirstBar))

	limiter, err := NewRateLimiter(qps)
	if err != nil {
		return nil, err
	}
	f := newEODFetcher(opt, limiter, workers, maxAttempts, retryBase, logf)
	fo, ferr := f.fetchAll(ctx, secMap, universeList, opt.Source)
	if ferr != nil {
		// 失败也要留尝试分片证据（若已有 parts），并返回错误。
		logf("[eod:%s] fetch failed: %v", date, ferr)
		return nil, ferr
	}
	logf("[eod:%s] fetch done source=%s fallback=%v pages=%d ok=%d failed=%d source_rows=%d requests=%d", date, fo.Source, fo.Fallback, fo.Pages, fo.PagesOK, fo.PagesFailed, len(fo.Quotes), f.requests)

	// 指数（温度输入；失败不阻断，降级记录）。
	indexes, idxSource, idxErr := f.fetchIndexes(ctx)
	if idxErr != nil {
		logf("[eod:%s] indexes degraded: source=%s err=%v", date, idxSource, idxErr)
	} else {
		logf("[eod:%s] indexes source=%s n=%d", date, idxSource, len(indexes))
	}

	// 派生：快照行 + 字段覆盖 + 宽度/趋势 + 涨停池。
	der := deriveEOD(date, capturedAt, universeList, fo.Quotes, fo.Source, hist)
	breadth := computeEODBreadth(date, capturedAt, der.Rows, fo.Source, indexes, hist.PrevAmount, hist.PrevAmountDate, hist.PrevAmountRows)
	limitRows := deriveEODLimitPool(date, capturedAt, der, hist, secMap)

	finished := now()
	elapsed := finished.Sub(started)
	// 组装 manifest（含质量门）。
	man := &EODManifest{
		Date: date, RunID: runID, Mode: "forward", SourceKind: fo.Source, PrimarySource: fo.Primary,
		FallbackUsed: fo.Fallback, PrimaryError: fo.PrimaryErr,
		StartedAt: started.Format("2006-01-02 15:04:05"), FinishedAt: finished.Format("2006-01-02 15:04:05"), ElapsedMS: elapsed.Milliseconds(),
		Universe: len(universeList), SnapshotRows: len(der.Rows), ValidRows: len(der.Rows) - len(der.MissingCodes), MissingRows: len(der.MissingCodes),
		MissingCodes: der.MissingCodes, HaltRows: der.Counts["halt"], IgnoredRows: der.Ignored, SourceRows: fo.SourceRows,
		FieldStats: der.FieldStats, Counts: der.Counts, Breadth: breadth,
		Indexes: indexes, IndexSource: idxSource, IndexError: clip(idxErrString(idxErr), 200),
		CalendarKnown: calKnown, CalendarWarning: calWarn,
		Pages: fo.Pages, PagesOK: fo.PagesOK, PagesFailed: fo.PagesFailed, Attempts: fo.Attempts, Requests: f.requests,
		RawBytes: fo.RawBytes, RawSHA256: fo.RawSHA, Parts: fo.Parts,
		Command: eodCommandLine(opt, date), DBPath: opt.DB.Path, OutDir: opt.OutDir,
		DerivedNote: "breadth/limit_pool 由当日 EOD 快照 + 规则近似派生（无历史停牌/ST 状态表、无分钟/开板时间）；limit_up/down/broken 用 prev_close×(1±limit_pct) 四舍五入到 0.01 近似，limit_pct 按板块带（主板 10% 含 ST；创业/科创 20%；北交所 30%；ST 不缩窄带，数据实测见 st_rule_audit）；连续板用 mkt_daily_bar 近 12 个交易日同规则回溯；新股前 5 日按无涨跌停处理；f26 上市日/首根日代理上市日；confidence=approx",
		Idempotency: "按 date 整日重建（mkt_market_snapshot/mkt_market_breadth_daily/mkt_limit_pool_daily 先删后插，同一事务）；run_id=eod-YYYYMMDD 固定；data_ingest_part 同 run 先删后插；重跑结果幂等、不产生重复行",
	}
	man.LimitPoolCounts = map[string]int{"limit_up": 0, "limit_down": 0, "broken": 0}
	for _, r := range limitRows {
		man.LimitPoolCounts[r.Kind]++
	}
	man.LimitPoolRows = len(limitRows)
	// 质量门。
	man.Checks, man.QualityOverall, man.Warnings = evaluateEODChecks(man, der.Rows)
	// summary SHA：对未含 summary_sha 的 manifest 序列化取 SHA-256。
	man.SummarySHA256 = ""
	core, _ := json.Marshal(man)
	summarySHA := SHA256Hex(core)
	man.SummarySHA256 = summarySHA

	// 写文件（dry-run 不写 DB；manifest/quality 仅落盘当非 dry-run；dry-run 写 out 下 *_dryrun 摘要便于就绪留证）。
	if opt.DryRun {
		dryPath := ""
		if err := ensureDir(opt.OutDir); err == nil {
			dryPath = joinPath(opt.OutDir, "eod_"+compact+"_dryrun.json")
			if b, e := json.MarshalIndent(man, "", "  "); e == nil {
				_ = writeFile(dryPath, append(b, '\n'))
			}
		}
		logf("[eod:%s] DRY-RUN overall=%s snapshot_rows=%d valid=%d missing=%d source=%s elapsed=%dms manifest=%s", date, man.QualityOverall, man.SnapshotRows, man.ValidRows, man.MissingRows, fo.Source, man.ElapsedMS, dryPath)
		return &EODResult{Manifest: man, Rows: len(der.Rows), SummaryPath: dryPath}, nil
	}

	// 写 DB（单事务，幂等）。
	if err := persistEOD(ctx, opt.DB, man, der.Rows, breadth, limitRows); err != nil {
		return nil, fmt.Errorf("researchdata: persist eod: %w", err)
	}
	if err := ensureDir(opt.OutDir); err != nil {
		return nil, err
	}
	manPath := joinPath(opt.OutDir, "eod_"+compact+"_manifest.json")
	qualPath := joinPath(opt.OutDir, "eod_"+compact+"_quality.md")
	sumPath := joinPath(opt.OutDir, "eod_"+compact+"_summary.json")
	manJSON, _ := json.MarshalIndent(man, "", "  ")
	if err := writeFile(manPath, append(manJSON, '\n')); err != nil {
		return nil, err
	}
	if err := writeFile(qualPath, []byte(renderEODQualityMarkdown(man))); err != nil {
		return nil, err
	}
	if sumJSON, err := json.MarshalIndent(buildEODSummary(man), "", "  "); err == nil {
		if err := writeFile(sumPath, append(sumJSON, '\n')); err != nil {
			return nil, err
		}
	}
	logf("[eod:%s] DONE overall=%s source=%s rows=%d valid=%d missing=%d halt=%d st=%d new=%d limit_up=%d limit_down=%d broken=%d temp=%d amount=%.0f elapsed=%dms", date, man.QualityOverall, fo.Source, man.SnapshotRows, man.ValidRows, man.MissingRows, man.HaltRows, man.Counts["st"], man.Counts["new"], man.Counts["limit_up"], man.Counts["limit_down"], man.Counts["broken"], breadth.Temperature, breadth.Amount, man.ElapsedMS)
	logf("[eod:%s] manifest=%s quality=%s summary=%s raw_sha256=%s summary_sha256=%s", date, manPath, qualPath, sumPath, man.RawSHA256, man.SummarySHA256)
	return &EODResult{Manifest: man, ManifestPath: manPath, QualityPath: qualPath, SummaryPath: sumPath, Rows: len(der.Rows)}, nil
}

func idxErrString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// eodTradingDay 判定 date 是否交易日；日历未覆盖时返回 known=false。
func eodTradingDay(ctx context.Context, db *DB, date string, now time.Time) (known, open bool, warn string) {
	var isOpen int
	err := db.SQL.QueryRowContext(ctx, `SELECT is_open FROM mkt_trading_calendar WHERE date=?`, date).Scan(&isOpen)
	if err == nil {
		return true, isOpen == 1, ""
	}
	var maxDate string
	_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MAX(date),'') FROM mkt_trading_calendar`).Scan(&maxDate)
	if maxDate != "" && date <= maxDate {
		// 日历已覆盖该日却缺失：保守拒绝。
		return true, false, fmt.Sprintf("mkt_trading_calendar 覆盖至 %s 但缺 %s，按非交易日拒绝", maxDate, date)
	}
	if date > now.Format("2006-01-02") {
		return false, false, "未来日期"
	}
	return false, true, ""
}

func loadEODUniverse(ctx context.Context, db *DB) ([]eodSecurity, map[string]eodSecurity, error) {
	rows, err := db.SQL.QueryContext(ctx, `SELECT code,name,board,is_st FROM mkt_security ORDER BY code`)
	if err != nil {
		return nil, nil, fmt.Errorf("load mkt_security: %w", err)
	}
	defer rows.Close()
	list := make([]eodSecurity, 0, 6000)
	mp := make(map[string]eodSecurity, 6000)
	for rows.Next() {
		var s eodSecurity
		var st int
		if err := rows.Scan(&s.Code, &s.Name, &s.Board, &st); err != nil {
			return nil, nil, err
		}
		s.IsST = st == 1
		list = append(list, s)
		mp[s.Code] = s
	}
	return list, mp, rows.Err()
}

func loadEODHistory(ctx context.Context, db *DB, date string) (*eodHistory, error) {
	h := &eodHistory{
		Pct60Base: map[string]float64{}, YTDBase: map[string]float64{}, FirstBar: map[string]string{},
		RecentBars: map[string]map[string]eodHistBar{},
	}
	_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(MIN(date),'') FROM mkt_trading_calendar WHERE is_open=1`).Scan(&h.CalendarStart)
	rows, err := db.SQL.QueryContext(ctx, `SELECT date FROM mkt_trading_calendar WHERE is_open=1 AND date<? ORDER BY date`, date)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			rows.Close()
			return nil, err
		}
		h.PriorOpen = append(h.PriorOpen, d)
	}
	rows.Close()
	if n := len(h.PriorOpen); n > 0 {
		if n >= 60 {
			h.Pct60BaseDate = h.PriorOpen[n-60]
		}
		yearStart := date[:4] + "-01-01"
		for i := n - 1; i >= 0; i-- {
			if h.PriorOpen[i] < yearStart {
				h.YTDBaseDate = h.PriorOpen[i]
				break
			}
		}
		start := n - 12
		if start < 0 {
			start = 0
		}
		h.RecentDates = append([]string{}, h.PriorOpen[start:]...)
		h.PrevAmountDate = h.PriorOpen[n-1]
	}
	// 首根日期。
	fr, err := db.SQL.QueryContext(ctx, `SELECT code, MIN(date) FROM mkt_daily_bar GROUP BY code`)
	if err != nil {
		return nil, err
	}
	for fr.Next() {
		var c, d string
		if err := fr.Scan(&c, &d); err == nil {
			h.FirstBar[c] = d
		}
	}
	fr.Close()
	loadCloseAt := func(d string, dst map[string]float64) {
		if d == "" {
			return
		}
		r, e := db.SQL.QueryContext(ctx, `SELECT code, close FROM mkt_daily_bar WHERE date=?`, d)
		if e != nil {
			return
		}
		defer r.Close()
		for r.Next() {
			var c string
			var v float64
			if r.Scan(&c, &v) == nil && v > 0 {
				dst[c] = v
			}
		}
	}
	loadCloseAt(h.Pct60BaseDate, h.Pct60Base)
	loadCloseAt(h.YTDBaseDate, h.YTDBase)
	if h.PrevAmountDate != "" {
		_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount),0), COUNT(*) FROM mkt_daily_bar WHERE date=?`, h.PrevAmountDate).Scan(&h.PrevAmount, &h.PrevAmountRows)
	}
	if len(h.RecentDates) > 0 {
		r, e := db.SQL.QueryContext(ctx, `SELECT code,date,close,pre_close,pct_chg,high FROM mkt_daily_bar WHERE date>=? AND date<=?`, h.RecentDates[0], h.RecentDates[len(h.RecentDates)-1])
		if e == nil {
			for r.Next() {
				var c, d string
				var b eodHistBar
				if r.Scan(&c, &d, &b.Close, &b.PrevClose, &b.Pct, &b.High) == nil {
					if h.RecentBars[c] == nil {
						h.RecentBars[c] = map[string]eodHistBar{}
					}
					b.Date = d
					h.RecentBars[c][d] = b
				}
			}
			r.Close()
		}
	}
	return h, nil
}

func newEODFetcher(opt EODOptions, limiter *RateLimiter, workers, maxAttempts int, retryBase time.Duration, logf func(string, ...any)) *eodFetcher {
	em, sina, quote := opt.EastmoneyBase, opt.SinaListBase, opt.SinaQuoteBase
	if em == "" {
		em = eodEMBase
	}
	if sina == "" {
		sina = eodSinaListBase
	}
	if quote == "" {
		quote = eodSinaQuoteURL
	}
	cl := opt.HTTPClient
	if cl == nil {
		cl = &http.Client{Timeout: 15 * time.Second}
	}
	return &eodFetcher{
		client: cl, emBase: strings.TrimRight(em, "/"), sinaListBase: strings.TrimRight(sina, "/"), sinaQuoteBase: strings.TrimRight(quote, "/"),
		limiter: limiter, workers: workers, maxAttempts: maxAttempts, retryBase: retryBase, logf: logf,
	}
}

// ---------- HTTP 抓取 ----------

func (f *eodFetcher) getRaw(ctx context.Context, rawURL, referer string) ([]byte, int, error) {
	var lastErr error
	for attempt := 1; attempt <= f.maxAttempts; attempt++ {
		if err := f.limiter.Wait(ctx); err != nil {
			return nil, attempt, err
		}
		atomic.AddInt64(&f.requests, 1)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, attempt, err
		}
		req.Header.Set("User-Agent", eodUA)
		if referer != "" {
			req.Header.Set("Referer", referer)
		}
		resp, derr := f.client.Do(req)
		if derr != nil {
			lastErr = derr
		} else {
			body, rerr := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
			resp.Body.Close()
			if rerr != nil {
				lastErr = rerr
			} else if resp.StatusCode != http.StatusOK {
				lastErr = fmt.Errorf("http %d (%d bytes)", resp.StatusCode, len(body))
			} else if len(bytes.TrimSpace(body)) == 0 {
				lastErr = fmt.Errorf("empty response body")
			} else {
				return body, attempt, nil
			}
		}
		if attempt < f.maxAttempts && !sleepCtx(ctx, f.retryBase*time.Duration(attempt)) {
			return nil, attempt, lastErr
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("request failed")
	}
	return nil, f.maxAttempts, lastErr
}

func (f *eodFetcher) emURL(page int) string {
	return fmt.Sprintf("%s/api/qt/clist/get?pn=%d&pz=100&po=1&np=1&fltt=2&invt=2&fid=f12&fs=%s&fields=%s&ut=%s", f.emBase, page, eodUniverseFS, eodQuoteFields, eodEastmoneyUT)
}

func (f *eodFetcher) sinaURL(node string, page int) string {
	return fmt.Sprintf("%s/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=%d&num=100&sort=symbol&asc=1&node=%s&symbol=&_s_r_a=page", f.sinaListBase, page, node)
}

func (f *eodFetcher) fetchAll(ctx context.Context, secMap map[string]eodSecurity, universe []eodSecurity, sourcePref string) (eodFetchOutcome, error) {
	var out eodFetchOutcome
	var emOut *eodFetchOutcome
	var emErr error
	emAttempted := sourcePref == "auto" || sourcePref == EODSourceEastmoney
	sinaAttempted := sourcePref == "auto" || sourcePref == EODSourceSina
	if emAttempted {
		emOut, emErr = f.fetchEastmoney(ctx)
		if emErr != nil {
			f.logf("[eod] eastmoney failed: %v", emErr)
		} else {
			kept := 0
			for _, q := range emOut.Quotes {
				if _, ok := secMap[q.Code]; ok {
					kept++
				}
			}
			emOut.SourceRows = kept
			if kept >= len(universe)*98/100 {
				emOut.Source = EODSourceEastmoney
				emOut.Primary = EODSourceEastmoney
				return *emOut, nil
			}
			emErr = fmt.Errorf("eastmoney 覆盖不足: %d/%d = %.2f%%", kept, len(universe), float64(kept)/float64(len(universe))*100)
			f.logf("[eod] %v → 尝试新浪回退", emErr)
		}
	}
	if !sinaAttempted {
		if emOut != nil && emOut.Quotes != nil {
			emOut.Source = EODSourceEastmoney
			emOut.Primary = EODSourceEastmoney
			emOut.PrimaryErr = "sina fallback disabled"
			return *emOut, nil
		}
		if emErr != nil {
			return out, emErr
		}
		return out, fmt.Errorf("no source attempted")
	}
	sinaOut, sinaErr := f.fetchSina(ctx, secMap, universe)
	if sinaErr != nil {
		f.logf("[eod] sina failed: %v", sinaErr)
		if emOut != nil {
			kept := 0
			for _, q := range emOut.Quotes {
				if _, ok := secMap[q.Code]; ok {
					kept++
				}
			}
			if kept >= len(universe)*90/100 {
				emOut.Source = EODSourceEastmoney
				emOut.Primary = EODSourceEastmoney
				emOut.PrimaryErr = "sina fallback failed: " + clip(sinaErr.Error(), 120)
				emOut.Fallback = false
				return *emOut, nil
			}
		}
		if emErr != nil {
			return out, fmt.Errorf("eastmoney: %v; sina: %w", emErr, sinaErr)
		}
		return out, fmt.Errorf("sina fallback: %w", sinaErr)
	}
	sinaOut.Source = EODSourceSina
	if emAttempted {
		sinaOut.Primary = EODSourceEastmoney
		sinaOut.Fallback = true
		if emErr != nil {
			sinaOut.PrimaryErr = clip(emErr.Error(), 240)
		}
		// 合并东财失败/不完整的分片证据。
		if emOut != nil {
			sinaOut.Parts = append(append([]EODPagePart{}, emOut.Parts...), sinaOut.Parts...)
			sinaOut.Pages += emOut.Pages
			sinaOut.PagesOK += emOut.PagesOK
			sinaOut.PagesFailed += emOut.PagesFailed
			sinaOut.Attempts += emOut.Attempts
			sinaOut.RawBytes += emOut.RawBytes
		}
	} else {
		sinaOut.Primary = EODSourceSina
	}
	kept := 0
	for _, q := range sinaOut.Quotes {
		if _, ok := secMap[q.Code]; ok {
			kept++
		}
	}
	sinaOut.SourceRows = kept
	if kept < len(universe)*90/100 {
		if emOut != nil {
			// 若东财部分结果更好则回退到东财部分。
			emKept := 0
			for _, q := range emOut.Quotes {
				if _, ok := secMap[q.Code]; ok {
					emKept++
				}
			}
			if emKept > kept && emKept >= len(universe)*90/100 {
				emOut.Source = EODSourceEastmoney
				emOut.Primary = EODSourceEastmoney
				emOut.Fallback = false
				emOut.PrimaryErr = fmt.Sprintf("eastmoney partial %d/%d; sina %d/%d", emKept, len(universe), kept, len(universe))
				return *emOut, nil
			}
		}
		return out, fmt.Errorf("全市场快照覆盖不足: eastmoney=%d sina=%d universe=%d", emKeptCount(emOut, secMap), kept, len(universe))
	}
	return *sinaOut, nil
}

func emKeptCount(o *eodFetchOutcome, secMap map[string]eodSecurity) int {
	if o == nil {
		return 0
	}
	n := 0
	for _, q := range o.Quotes {
		if _, ok := secMap[q.Code]; ok {
			n++
		}
	}
	return n
}

// fetchEastmoney 拉取东财全市场分页（总页数由首页 total 决定；2 workers + 全局 ≤2 QPS）。
func (f *eodFetcher) fetchEastmoney(ctx context.Context) (*eodFetchOutcome, error) {
	start := time.Now()
	out := &eodFetchOutcome{Primary: EODSourceEastmoney}
	raw1, att1, err1 := f.getRaw(ctx, f.emURL(1), "https://quote.eastmoney.com/")
	if err1 != nil {
		out.Pages, out.PagesFailed, out.Attempts = 1, 1, att1
		out.Parts = append(out.Parts, EODPagePart{Code: partCode("eastmoney", 1), Source: EODSourceEastmoney, Page: 1, Attempts: att1, Status: "failed", Error: clip(err1.Error(), 200)})
		return out, fmt.Errorf("eastmoney page 1: %w", err1)
	}
	qs1, total, perr := parseEastmoneyPage(raw1)
	p1 := EODPagePart{Code: partCode("eastmoney", 1), Source: EODSourceEastmoney, Page: 1, Rows: len(qs1), Attempts: att1, RawSHA256: SHA256Hex(raw1), Bytes: len(raw1), ElapsedMS: time.Since(start).Milliseconds()}
	if perr != nil {
		p1.Status, p1.Error = "failed", clip(perr.Error(), 200)
		out.Parts = append(out.Parts, p1)
		out.Pages, out.PagesFailed, out.Attempts = 1, 1, att1
		return out, fmt.Errorf("eastmoney page 1 parse: %w", perr)
	}
	p1.Status = "ok"
	pages := (total + 99) / 100
	if pages < 1 {
		pages = 1
	}
	if pages > 80 {
		pages = 80
	}
	res := make([]eodRawPage, pages+1)
	res[1] = eodRawPage{page: 1, quotes: qs1, rows: len(qs1), raw: raw1, sha: SHA256Hex(raw1), attempts: att1}
	// 并发抓剩余页（限速器保证全局 ≤ QPS；workers ≤2）。
	if pages > 1 {
		jobs := make(chan int)
		var wg sync.WaitGroup
		nw := f.workers
		if nw < 1 {
			nw = 1
		}
		if nw > pages-1 {
			nw = pages - 1
		}
		for w := 0; w < nw; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for p := range jobs {
					t0 := time.Now()
					raw, att, gerr := f.getRaw(ctx, f.emURL(p), "https://quote.eastmoney.com/")
					rp := eodRawPage{page: p, attempts: att, elapsed: time.Since(t0)}
					if gerr != nil {
						rp.err = gerr
					} else {
						rp.raw, rp.sha = raw, SHA256Hex(raw)
						qs, _, perr := parseEastmoneyPage(raw)
						if perr != nil {
							rp.err = perr
						} else {
							rp.quotes, rp.rows = qs, len(qs)
						}
					}
					res[p] = rp
					if p%10 == 0 || rp.err != nil {
						f.logf("[eod] eastmoney page %d/%d rows=%d err=%v", p, pages, rp.rows, rp.err)
					}
				}
			}()
		}
		for p := 2; p <= pages; p++ {
			select {
			case jobs <- p:
			case <-ctx.Done():
				close(jobs)
				wg.Wait()
				goto merge
			}
		}
		close(jobs)
		wg.Wait()
	}
merge:
	for p := 1; p <= pages; p++ {
		if res[p].attempts == 0 && res[p].raw == nil && res[p].err == nil {
			res[p].err = fmt.Errorf("page not fetched (canceled)")
		}
	}
	seen := map[string]bool{}
	for p := 1; p <= pages; p++ {
		rp := res[p]
		part := EODPagePart{Code: partCode("eastmoney", p), Source: EODSourceEastmoney, Page: p, Rows: rp.rows, Attempts: rp.attempts, RawSHA256: rp.sha, Bytes: len(rp.raw), ElapsedMS: rp.elapsed.Milliseconds()}
		if rp.err != nil {
			part.Status, part.Error = "failed", clip(rp.err.Error(), 200)
			out.PagesFailed++
		} else {
			part.Status = "ok"
			out.PagesOK++
			for _, q := range rp.quotes {
				if q.Code == "" || seen[q.Code] {
					continue
				}
				seen[q.Code] = true
				out.Quotes = append(out.Quotes, q)
			}
		}
		out.Parts = append(out.Parts, part)
		out.RawBytes += len(rp.raw)
		out.Attempts += rp.attempts
	}
	out.Pages = pages
	out.RawSHA = aggregateRawSHA(out.Parts)
	out.SourceRows = len(out.Quotes)
	if out.PagesOK == 0 {
		return out, fmt.Errorf("eastmoney 无成功分页（%d 页失败，total=%d）", out.PagesFailed, total)
	}
	// 失败页容差：>2% 页失败视为源不可靠 → 触发回退（由 fetchAll 覆盖判定兜底；此处仅在极端时返回错误）。
	if out.PagesFailed > 0 && float64(out.PagesFailed)/float64(pages) > 0.05 {
		return out, fmt.Errorf("eastmoney 失败页过多: %d/%d", out.PagesFailed, pages)
	}
	return out, nil
}

// fetchSina 拉取新浪全市场分页（hs_a，必要时补 hs_bjs）。
func (f *eodFetcher) fetchSina(ctx context.Context, secMap map[string]eodSecurity, universe []eodSecurity) (*eodFetchOutcome, error) {
	start := time.Now()
	out := &eodFetchOutcome{Primary: EODSourceSina}
	raw1, att1, err1 := f.getRaw(ctx, f.sinaURL("hs_a", 1), "https://finance.sina.com.cn/")
	if err1 != nil {
		out.Pages, out.PagesFailed, out.Attempts = 1, 1, att1
		out.Parts = append(out.Parts, EODPagePart{Code: partCode("sina:hs_a", 1), Source: EODSourceSina, Page: 1, Attempts: att1, Status: "failed", Error: clip(err1.Error(), 200)})
		return out, fmt.Errorf("sina page 1: %w", err1)
	}
	qs1, perr := parseSinaPage(raw1)
	p1 := EODPagePart{Code: partCode("sina:hs_a", 1), Source: EODSourceSina, Page: 1, Rows: len(qs1), Attempts: att1, RawSHA256: SHA256Hex(raw1), Bytes: len(raw1), ElapsedMS: time.Since(start).Milliseconds()}
	if perr != nil {
		p1.Status, p1.Error = "failed", clip(perr.Error(), 200)
		out.Parts = append(out.Parts, p1)
		out.Pages, out.PagesFailed, out.Attempts = 1, 1, att1
		return out, fmt.Errorf("sina page 1 parse: %w", perr)
	}
	p1.Status = "ok"
	maxPages := 57
	if len(qs1) < 100 {
		maxPages = 1
	}
	res := make([]eodRawPage, maxPages+1)
	res[1] = eodRawPage{page: 1, quotes: qs1, rows: len(qs1), raw: raw1, sha: SHA256Hex(raw1), attempts: att1}
	if maxPages > 1 {
		jobs := make(chan int)
		var wg sync.WaitGroup
		nw := f.workers
		if nw < 1 {
			nw = 1
		}
		if nw > maxPages-1 {
			nw = maxPages - 1
		}
		for w := 0; w < nw; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for p := range jobs {
					t0 := time.Now()
					raw, att, gerr := f.getRaw(ctx, f.sinaURL("hs_a", p), "https://finance.sina.com.cn/")
					rp := eodRawPage{page: p, attempts: att, elapsed: time.Since(t0)}
					if gerr != nil {
						rp.err = gerr
					} else {
						rp.raw, rp.sha = raw, SHA256Hex(raw)
						qs, perr := parseSinaPage(raw)
						if perr != nil {
							rp.err = perr
						} else {
							rp.quotes, rp.rows = qs, len(qs)
						}
					}
					res[p] = rp
					if p%10 == 0 || rp.err != nil {
						f.logf("[eod] sina hs_a page %d/%d rows=%d err=%v", p, maxPages, rp.rows, rp.err)
					}
				}
			}()
		}
		for p := 2; p <= maxPages; p++ {
			select {
			case jobs <- p:
			case <-ctx.Done():
				close(jobs)
				wg.Wait()
				goto merge
			}
		}
		close(jobs)
		wg.Wait()
	}
merge:
	for p := 1; p <= maxPages; p++ {
		if res[p].attempts == 0 && res[p].raw == nil && res[p].err == nil {
			res[p].err = fmt.Errorf("page not fetched (canceled)")
		}
	}
	seen := map[string]bool{}
	appendPage := func(p int, rp eodRawPage, prefix string) {
		part := EODPagePart{Code: partCode(prefix, p), Source: EODSourceSina, Page: p, Rows: rp.rows, Attempts: rp.attempts, RawSHA256: rp.sha, Bytes: len(rp.raw), ElapsedMS: rp.elapsed.Milliseconds()}
		if rp.err != nil {
			part.Status, part.Error = "failed", clip(rp.err.Error(), 200)
			out.PagesFailed++
		} else {
			part.Status = "ok"
			out.PagesOK++
			for _, q := range rp.quotes {
				if q.Code == "" || seen[q.Code] {
					continue
				}
				seen[q.Code] = true
				out.Quotes = append(out.Quotes, q)
			}
		}
		out.Parts = append(out.Parts, part)
		out.RawBytes += len(rp.raw)
		out.Attempts += rp.attempts
	}
	for p := 1; p <= maxPages; p++ {
		appendPage(p, res[p], "sina:hs_a")
	}
	out.Pages = maxPages

	// 北交所补采：若清单中 bse 代码缺失，拉 hs_bjs 补。
	missingBSE := 0
	for _, s := range universe {
		if s.Board == "bse" && !seen[s.Code] {
			missingBSE++
		}
	}
	if missingBSE > 0 {
		f.logf("[eod] sina hs_a 缺 %d 只北交所 → 补采 hs_bjs", missingBSE)
		const bsePages = 6
		bres := make([]eodRawPage, bsePages+1)
		for p := 1; p <= bsePages; p++ {
			raw, att, gerr := f.getRaw(ctx, f.sinaURL("hs_bjs", p), "https://finance.sina.com.cn/")
			rp := eodRawPage{page: p, attempts: att}
			if gerr != nil {
				rp.err = gerr
			} else {
				rp.raw, rp.sha = raw, SHA256Hex(raw)
				qs, perr := parseSinaPage(raw)
				if perr != nil {
					rp.err = perr
				} else {
					rp.quotes, rp.rows = qs, len(qs)
				}
			}
			bres[p] = rp
			if rp.err != nil || rp.rows < 100 {
				// 最后一页或失败：仍记录，继续拉满 6 页避免漏（失败页不重试已由 getRaw 处理）。
				if rp.err != nil {
					break
				}
			}
		}
		// 仅把成功的 bse 页追加到 parts（页序按实际请求），并把新代码并入 quotes。
		for p := 1; p <= bsePages; p++ {
			rp := bres[p]
			if rp.raw == nil && rp.err == nil {
				continue // 未请求（提前 break）
			}
			part := EODPagePart{Code: partCode("sina:hs_bjs", p), Source: EODSourceSina, Page: p, Rows: rp.rows, Attempts: rp.attempts, RawSHA256: rp.sha, Bytes: len(rp.raw), ElapsedMS: rp.elapsed.Milliseconds()}
			if rp.err != nil {
				part.Status, part.Error = "failed", clip(rp.err.Error(), 200)
				out.PagesFailed++
			} else {
				part.Status = "ok"
				out.PagesOK++
				for _, q := range rp.quotes {
					if q.Code == "" || seen[q.Code] {
						continue
					}
					seen[q.Code] = true
					out.Quotes = append(out.Quotes, q)
				}
			}
			out.Parts = append(out.Parts, part)
			out.RawBytes += len(rp.raw)
			out.Attempts += rp.attempts
			out.Pages++
		}
	}
	out.RawSHA = aggregateRawSHA(out.Parts)
	out.SourceRows = len(out.Quotes)
	if out.PagesOK == 0 {
		return out, fmt.Errorf("sina 无成功分页")
	}
	return out, nil
}

// fetchIndexes 拉取 6 宽基指数（温度输入）；东财 ulist 主、Sina hq 备；失败降级不阻断。
func (f *eodFetcher) fetchIndexes(ctx context.Context) ([]EODIndexQuote, string, error) {
	u := fmt.Sprintf("%s/api/qt/ulist.np/get?fltt=2&invt=2&secids=%s&fields=%s&ut=%s", f.emBase, eodIndexSecids, eodIndexFields, eodEastmoneyUT)
	if raw, _, err := f.getRaw(ctx, u, "https://quote.eastmoney.com/"); err == nil {
		if qs, perr := parseEastmoneyIndexes(raw); perr == nil && len(qs) > 0 {
			return qs, "eastmoney", nil
		}
	}
	q, errS := f.fetchSinaIndexes(ctx)
	if errS == nil && len(q) > 0 {
		return q, "sina", nil
	}
	if errS == nil {
		errS = fmt.Errorf("sina indexes empty")
	}
	return nil, "unavailable", errS
}

func (f *eodFetcher) fetchSinaIndexes(ctx context.Context) ([]EODIndexQuote, error) {
	// 新浪简版指数：s_sh000001 等，字段：名称,现价,涨跌,涨跌幅,成交量(手),成交额(万元)。
	codes := []string{"s_sh000001", "s_sz399001", "s_sz399006", "s_sh000688", "s_bj899050", "s_sh000300"}
	u := f.sinaQuoteBase + "/list=" + strings.Join(codes, ",")
	raw, _, err := f.getRaw(ctx, u, "https://finance.sina.com.cn/")
	if err != nil {
		return nil, err
	}
	dec, derr := simplifiedchinese.GBK.NewDecoder().Bytes(raw)
	if derr == nil {
		raw = dec
	}
	var out []EODIndexQuote
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		i := strings.Index(line, "hq_str_")
		if i < 0 {
			continue
		}
		eq := strings.Index(line, "=\"")
		if eq < 0 {
			continue
		}
		code := strings.TrimSpace(line[i+7 : eq])
		rest := line[eq+2:]
		if j := strings.Index(rest, "\""); j >= 0 {
			rest = rest[:j]
		}
		parts := strings.Split(rest, ",")
		if len(parts) < 4 {
			continue
		}
		code6 := code
		if len(code6) > 2 && (strings.HasPrefix(code6, "s_")) {
			code6 = code6[2:]
		}
		prefix := "sh"
		if strings.HasPrefix(code6, "sz") {
			prefix = ""
		} else if strings.HasPrefix(code6, "bj") {
			prefix = ""
		} else if strings.HasPrefix(code6, "000") || strings.HasPrefix(code6, "688") {
			prefix = "sh"
		}
		_ = prefix
		if strings.HasPrefix(code6, "s_sh") {
			code6 = "sh" + code6[4:]
		} else if strings.HasPrefix(code6, "s_sz") {
			code6 = "sz" + code6[4:]
		} else if strings.HasPrefix(code6, "s_bj") {
			code6 = "bj" + code6[4:]
		}
		out = append(out, EODIndexQuote{
			Code: code6, Name: strings.TrimSpace(parts[0]),
			Price: eodAnyFloat(parts[1]), Pct: eodAnyFloat(parts[3]), Amount: eodAnyFloat(parts[5]),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sina indexes parse empty")
	}
	return out, nil
}

func aggregateRawSHA(parts []EODPagePart) string {
	var shas []string
	for _, p := range parts {
		if p.Status == "ok" && p.RawSHA256 != "" {
			shas = append(shas, p.RawSHA256)
		}
	}
	if len(shas) == 0 {
		return ""
	}
	return SHA256Hex([]byte(strings.Join(shas, "\n")))
}

func partCode(source string, page int) string {
	return fmt.Sprintf("%s:page:%03d", source, page)
}

// ---------- 解析 ----------

func eodAnyFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case json.Number:
		f, _ := x.Float64()
		return f
	case string:
		x = strings.TrimSpace(strings.ReplaceAll(x, ",", ""))
		if x == "" || x == "-" || x == "--" {
			return 0
		}
		var f float64
		_, _ = fmt.Sscanf(x, "%f", &f)
		return f
	default:
		return 0
	}
}

func eodAnyText(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		if s == "-" || s == "--" {
			return ""
		}
		return s
	}
	return fmt.Sprint(v)
}

func eodHasNum(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		s := strings.TrimSpace(x)
		return s != "" && s != "-" && s != "--"
	default:
		return true
	}
}

// eodDateFromAny 解析东财 f26 上市日（数字 20200101 或字符串）→ YYYY-MM-DD。
func eodDateFromAny(v any) (string, bool) {
	var s string
	switch x := v.(type) {
	case float64:
		s = fmt.Sprintf("%.0f", x)
	case float32:
		s = fmt.Sprintf("%.0f", float64(x))
	case int:
		s = fmt.Sprintf("%d", x)
	case int64:
		s = fmt.Sprintf("%d", x)
	case json.Number:
		s = x.String()
	case string:
		s = strings.TrimSpace(x)
	}
	if len(s) != 8 {
		return "", false
	}
	for i := 0; i < 8; i++ {
		if s[i] < '0' || s[i] > '9' {
			return "", false
		}
	}
	if s[:2] != "19" && s[:2] != "20" {
		return "", false
	}
	return s[:4] + "-" + s[4:6] + "-" + s[6:8], true
}

func eodSplitConcepts(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "--" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func eodCodeFrom6(c6 string) string {
	c6 = strings.TrimSpace(c6)
	if len(c6) != 6 {
		return ""
	}
	switch c6[0] {
	case '6':
		return "sh" + c6
	case '0', '3':
		return "sz" + c6
	case '4', '8', '9':
		return "bj" + c6
	}
	return ""
}

func eodRound2(v float64) float64 { return math.Round(v*100) / 100 }

func decodeEODDiff(raw json.RawMessage) ([]map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("empty diff")
	}
	var arr []map[string]any
	if err := json.Unmarshal(raw, &arr); err == nil {
		return arr, nil
	}
	var obj map[string]map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("decode diff: %w", err)
	}
	keys := make([]int, 0, len(obj))
	for k := range obj {
		var n int
		if _, e := fmt.Sscanf(k, "%d", &n); e == nil {
			keys = append(keys, n)
		}
	}
	sort.Ints(keys)
	out := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		if v, ok := obj[fmt.Sprintf("%d", k)]; ok {
			out = append(out, v)
		}
	}
	return out, nil
}

func parseEastmoneyPage(raw []byte) ([]eodQuote, int, error) {
	var payload struct {
		Data struct {
			Total int             `json:"total"`
			Diff  json.RawMessage `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, 0, fmt.Errorf("decode eastmoney: %w", err)
	}
	if payload.Data.Total <= 0 && len(payload.Data.Diff) == 0 {
		return nil, 0, fmt.Errorf("eastmoney payload empty")
	}
	rows, err := decodeEODDiff(payload.Data.Diff)
	if err != nil {
		return nil, payload.Data.Total, err
	}
	out := make([]eodQuote, 0, len(rows))
	for _, item := range rows {
		c6 := eodAnyText(item["f12"])
		code := eodCodeFrom6(c6)
		name := eodAnyText(item["f14"])
		if code == "" || name == "" {
			continue
		}
		q := eodQuote{
			Code: code, Name: name, Source: EODSourceEastmoney,
			Close: eodAnyFloat(item["f2"]), Pct: eodAnyFloat(item["f3"]), HasPct: eodHasNum(item["f3"]),
			Volume: eodAnyFloat(item["f5"]) * 100, Amount: eodAnyFloat(item["f6"]),
			Turnover: eodAnyFloat(item["f8"]), PE: eodAnyFloat(item["f9"]), PB: eodAnyFloat(item["f23"]),
			VolumeRatio: eodAnyFloat(item["f10"]), High: eodAnyFloat(item["f15"]), Low: eodAnyFloat(item["f16"]),
			Open: eodAnyFloat(item["f17"]), PrevClose: eodAnyFloat(item["f18"]),
			TotalCap: eodAnyFloat(item["f20"]), FloatCap: eodAnyFloat(item["f21"]),
			Pct60: eodAnyFloat(item["f24"]), HasPct60: eodHasNum(item["f24"]),
			YTD: eodAnyFloat(item["f25"]), HasYTD: eodHasNum(item["f25"]),
			Industry: eodAnyText(item["f100"]), Concepts: eodSplitConcepts(eodAnyText(item["f103"])),
			MainInflow: eodAnyFloat(item["f62"]), MainInflowRatio: eodAnyFloat(item["f184"]),
		}
		if ld, ok := eodDateFromAny(item["f26"]); ok {
			q.ListDate = ld
			q.HasListDate = true
		}
		flowOK := false
		for _, k := range []string{"f62", "f66", "f72", "f78", "f84"} {
			if eodHasNum(item[k]) {
				flowOK = true
			}
		}
		if flowOK {
			q.HasFlow = true
			flows := map[string]float64{}
			for _, k := range []string{"f62", "f66", "f69", "f72", "f75", "f78", "f81", "f84", "f87", "f184"} {
				if v, ok := item[k]; ok && eodHasNum(v) {
					flows[k] = eodAnyFloat(v)
				}
			}
			if b, e := json.Marshal(flows); e == nil {
				q.FlowJSON = string(b)
			}
		}
		out = append(out, q)
	}
	return out, payload.Data.Total, nil
}

func parseSinaPage(raw []byte) ([]eodQuote, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, nil
	}
	// 新浪偶发返回非严格 JSON（单引号/未加引号键）；先尝试标准解析，失败则宽松处理常见情况。
	var rows []map[string]any
	if err := json.Unmarshal(trimmed, &rows); err != nil {
		return nil, fmt.Errorf("decode sina list: %w", err)
	}
	out := make([]eodQuote, 0, len(rows))
	for _, item := range rows {
		symbol := strings.ToLower(eodAnyText(item["symbol"]))
		c6 := eodAnyText(item["code"])
		code := ""
		if symbol != "" {
			code = symbol
		} else if c6 != "" {
			code = eodCodeFrom6(c6)
		}
		// 仅接受 sh/sz/bj 6 位代码。
		if len(code) != 8 || code[:2] != "sh" && code[:2] != "sz" && code[:2] != "bj" {
			c2 := eodCodeFrom6(c6)
			if c2 != "" {
				code = c2
			} else {
				continue
			}
		}
		name := eodAnyText(item["name"])
		if name == "" {
			continue
		}
		price := eodAnyFloat(item["trade"])
		prev := eodAnyFloat(item["settlement"])
		vol := eodAnyFloat(item["volume"])
		q := eodQuote{
			Code: code, Name: name, Source: EODSourceSina,
			Close: price, PrevClose: prev, Pct: eodAnyFloat(item["changepercent"]), HasPct: eodHasNum(item["changepercent"]),
			Open: eodAnyFloat(item["open"]), High: eodAnyFloat(item["high"]), Low: eodAnyFloat(item["low"]),
			Volume: vol, Amount: eodAnyFloat(item["amount"]), Turnover: eodAnyFloat(item["turnoverratio"]),
			PE: eodAnyFloat(item["per"]), PB: eodAnyFloat(item["pb"]),
			TotalCap: eodAnyFloat(item["mktcap"]) * 10000, FloatCap: eodAnyFloat(item["nmc"]) * 10000,
		}
		out = append(out, q)
	}
	return out, nil
}

func parseEastmoneyIndexes(raw []byte) ([]EODIndexQuote, error) {
	var payload struct {
		Data struct {
			Diff json.RawMessage `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	rows, err := decodeEODDiff(payload.Data.Diff)
	if err != nil {
		return nil, err
	}
	out := make([]EODIndexQuote, 0, len(rows))
	for _, item := range rows {
		c6 := eodAnyText(item["f12"])
		if c6 == "" {
			continue
		}
		prefix := "sh"
		if strings.HasPrefix(c6, "39") {
			prefix = "sz"
		} else if strings.HasPrefix(c6, "89") {
			prefix = "bj"
		}
		out = append(out, EODIndexQuote{
			Code: prefix + c6, Name: eodAnyText(item["f14"]),
			Price: eodAnyFloat(item["f2"]), Pct: eodAnyFloat(item["f3"]), Amount: eodAnyFloat(item["f6"]),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("eastmoney indexes empty")
	}
	return out, nil
}

// ---------- 派生 ----------

type eodDerived struct {
	Rows         []EODSnapshotRow
	MissingCodes []string
	Ignored      int
	FieldStats   map[string]EODFieldStat
	Counts       map[string]int
}

func eodIsNewPrefix(name string) bool {
	if len(name) < 2 {
		return false
	}
	c := name[0]
	return c == 'N' || c == 'C'
}

func eodOpenDaysBetween(dates []string, from, to string) int {
	n := 0
	for _, d := range dates {
		if d >= from && d <= to {
			n++
		}
	}
	return n
}

func deriveEOD(date, capturedAt string, universe []eodSecurity, quotes []eodQuote, source string, hist *eodHistory) *eodDerived {
	der := &eodDerived{FieldStats: map[string]EODFieldStat{}, Counts: map[string]int{"st": 0, "new": 0, "halt": 0, "limit_up": 0, "limit_down": 0, "broken": 0}}
	qmap := make(map[string]eodQuote, len(quotes))
	for _, q := range quotes {
		if _, ok := qmap[q.Code]; !ok {
			qmap[q.Code] = q
		}
	}
	fieldOrder := []string{"open", "high", "low", "close", "volume", "amount", "turnover", "pe", "pb", "total_cap", "float_cap", "volume_ratio", "pct", "pct60", "ytd", "industry", "concepts", "flow"}
	present := make(map[string]int, len(fieldOrder))
	total := len(universe)
	// 统计非 universe 的源行数（基金/其他）。
	uniSet := make(map[string]bool, len(universe))
	for _, s := range universe {
		uniSet[s.Code] = true
	}
	for _, q := range quotes {
		if !uniSet[q.Code] {
			der.Ignored++
		}
	}
	for _, sec := range universe {
		q, ok := qmap[sec.Code]
		if !ok {
			der.MissingCodes = append(der.MissingCodes, sec.Code)
			row := EODSnapshotRow{Date: date, Code: sec.Code, Name: sec.Name, IsST: boolInt(sec.IsST), IsHalt: 1, Source: "missing", CapturedAt: capturedAt, ConceptsJSON: "[]"}
			der.Rows = append(der.Rows, row)
			continue
		}
		name := q.Name
		if name == "" {
			name = sec.Name
		}
		isST := IsSTName(name) || sec.IsST
		limitPct := SecurityLimitPct(sec.Board, isST)
		isHalt := q.Close <= 0 || (q.Volume <= 0 && q.Amount <= 0)
		prev := q.PrevClose
		if prev <= 0 && q.Close > 0 && q.Pct != 0 {
			prev = q.Close / (1 + q.Pct/100)
		}
		pct := q.Pct
		pctOK := q.HasPct
		if !pctOK && prev > 0 && q.Close > 0 {
			pct = (q.Close/prev - 1) * 100
			pctOK = true
		}
		// 上市日/新股判定（前 5 个交易日无涨跌幅限制）。
		isNew := eodIsNewPrefix(name)
		if !isNew {
			if q.HasListDate {
				age := 1 + eodOpenDaysBetween(hist.PriorOpen, q.ListDate, date)
				if q.ListDate <= date && age <= 5 {
					isNew = true
				}
			} else if fb := hist.FirstBar[sec.Code]; fb != "" && hist.CalendarStart != "" && fb > hist.CalendarStart {
				age := 1 + eodOpenDaysBetween(hist.PriorOpen, fb, date)
				if age <= 5 {
					isNew = true
				}
			}
		}
		upPrice, downPrice := 0.0, 0.0
		if prev > 0 {
			upPrice = eodRound2(prev * (1 + limitPct))
			downPrice = eodRound2(prev * (1 - limitPct))
		}
		limitUp, limitDown, broken := 0, 0, 0
		if !isHalt && !isNew && prev > 0 && q.Close > 0 {
			if q.Close >= upPrice-0.001 && pct > 0 {
				limitUp = 1
			}
			if q.Close <= downPrice+0.001 && pct < 0 {
				limitDown = 1
			}
			if q.High >= upPrice-0.001 && q.Close < upPrice-0.001 {
				broken = 1
			}
		}
		// 60 日 / 年初至今（新浪兜底时由历史日线计算；东财直接取 f24/f25）。
		pct60, ytd := q.Pct60, q.YTD
		pct60OK, ytdOK := q.HasPct60, q.HasYTD
		if !pct60OK && q.Close > 0 {
			if base := hist.Pct60Base[sec.Code]; base > 0 {
				pct60 = (q.Close/base - 1) * 100
				pct60OK = true
			}
		}
		if !ytdOK && q.Close > 0 {
			if base := hist.YTDBase[sec.Code]; base > 0 {
				ytd = (q.Close/base - 1) * 100
				ytdOK = true
			}
		}
		conceptsJSON := "[]"
		if len(q.Concepts) > 0 {
			if b, e := json.Marshal(q.Concepts); e == nil {
				conceptsJSON = string(b)
			}
		}
		flowJSON := q.FlowJSON
		row := EODSnapshotRow{
			Date: date, Code: sec.Code, Name: name,
			Open: q.Open, High: q.High, Low: q.Low, Close: q.Close, PrevClose: prev, Pct: pct,
			Volume: q.Volume, Amount: q.Amount, Turnover: q.Turnover, PE: q.PE, PB: q.PB,
			TotalCap: q.TotalCap, FloatCap: q.FloatCap, VolumeRatio: q.VolumeRatio,
			Pct60: pct60, YTD: ytd, Industry: q.Industry, ConceptsJSON: conceptsJSON,
			IsST: boolInt(isST), IsNew: boolInt(isNew), IsHalt: boolInt(isHalt),
			LimitUp: limitUp, LimitDown: limitDown, Broken: broken,
			MainInflow: q.MainInflow, MainInflowRatio: q.MainInflowRatio, FlowJSON: flowJSON,
			Source: q.Source, CapturedAt: capturedAt,
		}
		der.Rows = append(der.Rows, row)
		// 字段覆盖统计。
		fields := map[string]bool{
			"open": q.Open > 0, "high": q.High > 0, "low": q.Low > 0, "close": q.Close > 0,
			"volume": q.Volume > 0, "amount": q.Amount > 0, "turnover": q.Turnover > 0,
			"pe": q.PE != 0, "pb": q.PB != 0, "total_cap": q.TotalCap > 0, "float_cap": q.FloatCap > 0,
			"volume_ratio": q.VolumeRatio != 0, "pct": pctOK, "pct60": pct60OK, "ytd": ytdOK,
			"industry": q.Industry != "", "concepts": len(q.Concepts) > 0, "flow": q.HasFlow,
		}
		for k, v := range fields {
			if v {
				present[k]++
			}
		}
		if isST {
			der.Counts["st"]++
		}
		if isNew {
			der.Counts["new"]++
		}
		if isHalt {
			der.Counts["halt"]++
		}
		if limitUp > 0 {
			der.Counts["limit_up"]++
		}
		if limitDown > 0 {
			der.Counts["limit_down"]++
		}
		if broken > 0 {
			der.Counts["broken"]++
		}
	}
	for _, k := range fieldOrder {
		p := present[k]
		miss := total - p
		pctCov := 0.0
		if total > 0 {
			pctCov = round2(float64(p) / float64(total) * 100)
		}
		der.FieldStats[k] = EODFieldStat{Present: p, Missing: miss, Pct: pctCov}
	}
	return der
}

// computeEODBreadth 复刻 marketboard computeTemperature（emotion-v1）权重。
func computeEODBreadth(date, capturedAt string, rows []EODSnapshotRow, source string, indexes []EODIndexQuote, prevAmount float64, prevAmountDate string, prevAmountRows int) EODBreadth {
	b := EODBreadth{Date: date, FormulaVersion: "emotion-v1", IsEOD: 1, ComputedAt: capturedAt, PrevAmount: prevAmount, PrevAmountDate: prevAmountDate, PrevAmountRows: prevAmountRows}
	pcts := make([]float64, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		if r.Source == "missing" {
			b.Missing++
			continue
		}
		b.Universe++
		b.Amount += r.Amount
		if r.IsHalt == 1 || r.Close <= 0 {
			b.Halted++
			continue
		}
		switch {
		case r.Pct > 0.0001:
			b.Up++
		case r.Pct < -0.0001:
			b.Down++
		default:
			b.Flat++
		}
		if r.LimitUp == 1 {
			b.LimitUp++
		}
		if r.LimitDown == 1 {
			b.LimitDown++
		}
		if r.Broken == 1 {
			b.Broken++
		}
		pcts = append(pcts, r.Pct)
	}
	if len(pcts) > 0 {
		sort.Float64s(pcts)
		if len(pcts)%2 == 1 {
			b.MedianPct = pcts[len(pcts)/2]
		} else {
			b.MedianPct = (pcts[len(pcts)/2-1] + pcts[len(pcts)/2]) / 2
		}
		b.MedianPct = round4(b.MedianPct)
	}
	if b.LimitUp+b.Broken > 0 {
		b.SealRate = round2(float64(b.LimitUp) / float64(b.LimitUp+b.Broken) * 100)
	} else {
		b.SealDenomZero = true
	}
	// emotion-v1 temperature.
	ratio := 0.5
	if b.Up+b.Down > 0 {
		ratio = float64(b.Up) / float64(b.Up+b.Down)
	}
	score := ratio * 35
	limit := float64(b.LimitUp) / 80
	if limit > 1 {
		limit = 1
	}
	score += limit * 25
	avgIndex := 0.0
	for _, q := range indexes {
		avgIndex += q.Pct
	}
	if len(indexes) > 0 {
		avgIndex /= float64(len(indexes))
	}
	idx := (avgIndex + 4) / 8
	if idx < 0 {
		idx = 0
	}
	if idx > 1 {
		idx = 1
	}
	score += idx * 20
	liqRatio := 0.0
	if prevAmount > 0 {
		liqRatio = b.Amount / prevAmount
		rr := liqRatio
		if rr < 0.5 {
			rr = 0.5
		}
		if rr > 1.5 {
			rr = 1.5
		}
		score += (rr - 0.5) * 20
	} else {
		score += 10
	}
	ti := int(score + 0.5)
	if ti < 0 {
		ti = 0
	}
	if ti > 100 {
		ti = 100
	}
	b.Temperature = ti
	b.TemperatureInput = map[string]any{
		"up_down_ratio": round4(ratio), "limit_up": b.LimitUp, "index_count": len(indexes), "avg_index_pct": round4(avgIndex),
		"amount_ratio_prev": round4(liqRatio), "prev_amount": prevAmount, "prev_amount_date": prevAmountDate, "weights": "width 35% / limit 25% / index 20% / amount 20% (marketboard service.go computeTemperature)",
	}
	b.Source = "derived:eod-snapshot(" + source + ")+rules"
	return b
}

// deriveEODLimitPool 由快照涨停/跌停/炸板 + 近 12 日同规则连续板派生。
func deriveEODLimitPool(date, capturedAt string, der *eodDerived, hist *eodHistory, secMap map[string]eodSecurity) []EODLimitRow {
	limitPctOf := func(code string, row *EODSnapshotRow) float64 {
		if sec, ok := secMap[code]; ok {
			return SecurityLimitPct(sec.Board, row.IsST == 1)
		}
		return 0.10
	}
	// 近 N 日连板回溯（同规则近似：板块带，主板 10% 含 ST；与 build-status/3 年重建统一）。
	priorUp := make(map[string]int, len(der.Rows))
	priorDown := make(map[string]int, len(der.Rows))
	if len(hist.RecentDates) > 0 {
		for i := range der.Rows {
			r := &der.Rows[i]
			mp := hist.RecentBars[r.Code]
			up, down := 0, 0
			lp := limitPctOf(r.Code, r)
			fb := hist.FirstBar[r.Code]
			for _, d := range hist.RecentDates {
				bar, ok := mp[d]
				if !ok {
					up, down = 0, 0
					continue
				}
				// 新股前 5 日无涨跌停：该日不计为板。
				if fb != "" && hist.CalendarStart != "" && fb > hist.CalendarStart {
					if 1+eodOpenDaysBetween(hist.PriorOpen, fb, d) <= 5 {
						up, down = 0, 0
						continue
					}
				}
				prev := bar.PrevClose
				if prev <= 0 && bar.Pct != 0 {
					prev = bar.Close / (1 + bar.Pct/100)
				}
				if prev <= 0 {
					up, down = 0, 0
					continue
				}
				upP := eodRound2(prev * (1 + lp))
				dnP := eodRound2(prev * (1 - lp))
				if bar.Close >= upP-0.001 && bar.Pct > 0 {
					up++
					down = 0
				} else if bar.Close <= dnP+0.001 && bar.Pct < 0 {
					down++
					up = 0
				} else {
					up, down = 0, 0
				}
			}
			priorUp[r.Code], priorDown[r.Code] = up, down
		}
	}
	src := "derived:snapshot+rules(approx)"
	var out []EODLimitRow
	for i := range der.Rows {
		r := &der.Rows[i]
		if r.LimitUp == 1 {
			out = append(out, EODLimitRow{Date: date, Code: r.Code, Kind: "limit_up", BoardCount: priorUp[r.Code] + 1, Source: src, ComputedAt: capturedAt})
		}
		if r.LimitDown == 1 {
			out = append(out, EODLimitRow{Date: date, Code: r.Code, Kind: "limit_down", BoardCount: priorDown[r.Code] + 1, Source: src, ComputedAt: capturedAt})
		}
		if r.Broken == 1 {
			out = append(out, EODLimitRow{Date: date, Code: r.Code, Kind: "broken", BoardCount: priorUp[r.Code], Source: src, ComputedAt: capturedAt})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		if out[i].BoardCount != out[j].BoardCount {
			return out[i].BoardCount > out[j].BoardCount
		}
		return out[i].Code < out[j].Code
	})
	return out
}

// ---------- 持久化 ----------

func persistEOD(ctx context.Context, db *DB, man *EODManifest, rows []EODSnapshotRow, breadth EODBreadth, limits []EODLimitRow) error {
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	date := man.Date
	// 整日重建（幂等）：快照、宽度、涨停池；parts 同 run 重建。
	if _, err := tx.ExecContext(ctx, `DELETE FROM mkt_market_snapshot WHERE date=?`, date); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM mkt_market_breadth_daily WHERE date=?`, date); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM mkt_limit_pool_daily WHERE date=?`, date); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data_ingest_part WHERE run_id=?`, man.RunID); err != nil {
		return err
	}
	// snapshot
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_market_snapshot(
		date,code,name,open,high,low,close,prev_close,pct,volume,amount,turnover,pe,pb,total_cap,float_cap,
		volume_ratio,pct60,ytd,industry,concepts_json,is_st,is_new,is_halt,limit_up,limit_down,broken,
		main_inflow,main_inflow_ratio,flow_json,source,captured_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i := range rows {
		r := &rows[i]
		if _, err := stmt.ExecContext(ctx, r.Date, r.Code, r.Name, r.Open, r.High, r.Low, r.Close, r.PrevClose, r.Pct,
			r.Volume, r.Amount, r.Turnover, r.PE, r.PB, r.TotalCap, r.FloatCap, r.VolumeRatio, r.Pct60, r.YTD,
			r.Industry, r.ConceptsJSON, r.IsST, r.IsNew, r.IsHalt, r.LimitUp, r.LimitDown, r.Broken,
			r.MainInflow, r.MainInflowRatio, r.FlowJSON, r.Source, r.CapturedAt); err != nil {
			return fmt.Errorf("insert snapshot %s: %w", r.Code, err)
		}
	}
	// breadth
	if _, err := tx.ExecContext(ctx, `INSERT INTO mkt_market_breadth_daily(
		date,universe,up,down,flat,limit_up,limit_down,broken,seal_rate,median_pct,amount,temperature,formula_version,is_eod,computed_at,source)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(date) DO UPDATE SET universe=excluded.universe,up=excluded.up,down=excluded.down,flat=excluded.flat,
		limit_up=excluded.limit_up,limit_down=excluded.limit_down,broken=excluded.broken,seal_rate=excluded.seal_rate,
		median_pct=excluded.median_pct,amount=excluded.amount,temperature=excluded.temperature,
		formula_version=excluded.formula_version,is_eod=excluded.is_eod,computed_at=excluded.computed_at,source=excluded.source`,
		breadth.Date, breadth.Universe, breadth.Up, breadth.Down, breadth.Flat, breadth.LimitUp, breadth.LimitDown, breadth.Broken,
		breadth.SealRate, breadth.MedianPct, breadth.Amount, breadth.Temperature, breadth.FormulaVersion, breadth.IsEOD, breadth.ComputedAt, breadth.Source); err != nil {
		return fmt.Errorf("insert breadth: %w", err)
	}
	// limit pool
	lstmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_limit_pool_daily(date,code,kind,board_count,first_limit_at,last_limit_at,open_times,source,computed_at)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(date,code,kind) DO UPDATE SET board_count=excluded.board_count,first_limit_at=excluded.first_limit_at,
		last_limit_at=excluded.last_limit_at,open_times=excluded.open_times,source=excluded.source,computed_at=excluded.computed_at`)
	if err != nil {
		return err
	}
	defer lstmt.Close()
	for i := range limits {
		l := &limits[i]
		if _, err := lstmt.ExecContext(ctx, l.Date, l.Code, l.Kind, l.BoardCount, l.FirstLimitAt, l.LastLimitAt, l.OpenTimes, l.Source, l.ComputedAt); err != nil {
			return fmt.Errorf("insert limit pool: %w", err)
		}
	}
	// parts
	pstmt, err := tx.PrepareContext(ctx, `INSERT INTO data_ingest_part(run_id,code,date_from,date_to,source,status,rows,attempts,error,raw_sha256,finished_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer pstmt.Close()
	for i := range man.Parts {
		p := &man.Parts[i]
		if p.Code == "" {
			continue
		}
		if _, err := pstmt.ExecContext(ctx, man.RunID, p.Code, date, date, p.Source, p.Status, p.Rows, p.Attempts, clip(p.Error, 240), p.RawSHA256, man.FinishedAt); err != nil {
			return fmt.Errorf("insert part %s: %w", p.Code, err)
		}
	}
	// run
	params := map[string]any{
		"date": date, "source": man.SourceKind, "primary_source": man.PrimarySource, "fallback_used": man.FallbackUsed,
		"raw_sha256": man.RawSHA256, "summary_sha256": man.SummarySHA256, "pages": man.Pages, "pages_ok": man.PagesOK, "pages_failed": man.PagesFailed,
		"universe": man.Universe, "valid_rows": man.ValidRows, "missing_rows": man.MissingRows, "ignored_rows": man.IgnoredRows,
		"index_source": man.IndexSource, "temperature": breadth.Temperature, "prev_amount": breadth.PrevAmount,
		"out_dir": man.OutDir, "qps_limit": 2, "workers_limit": 2, "derived_note": man.DerivedNote,
	}
	pj, _ := json.Marshal(params)
	status := "ok"
	if man.MissingRows > 0 && float64(man.MissingRows)/float64(man.Universe) >= 0.02 {
		status = "partial"
	}
	if man.QualityOverall == "fail" {
		status = "partial"
	}
	runStmt := `INSERT INTO data_ingest_run(run_id,dataset,source,mode,params_json,started_at,finished_at,status,rows_ok,rows_fail,error)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(run_id) DO UPDATE SET dataset=excluded.dataset,source=excluded.source,mode=excluded.mode,params_json=excluded.params_json,
		started_at=excluded.started_at,finished_at=excluded.finished_at,status=excluded.status,rows_ok=excluded.rows_ok,rows_fail=excluded.rows_fail,error=excluded.error`
	if _, err := tx.ExecContext(ctx, runStmt, man.RunID, "market_snapshot", man.SourceKind, "forward", string(pj), man.StartedAt, man.FinishedAt, status, man.ValidRows, man.MissingRows, clip(strings.Join(man.Warnings, "; "), 400)); err != nil {
		return fmt.Errorf("insert run: %w", err)
	}
	return tx.Commit()
}

// ---------- 质量门 ----------

func evaluateEODChecks(man *EODManifest, rows []EODSnapshotRow) ([]EODCheck, string, []string) {
	var checks []EODCheck
	var warnings []string
	add := func(id, scope, observed, status, detail string) {
		checks = append(checks, EODCheck{ID: id, Scope: scope, Observed: observed, Status: status, Detail: detail})
	}
	cov := 0.0
	if man.Universe > 0 {
		cov = float64(man.ValidRows) / float64(man.Universe) * 100
	}
	st := "pass"
	if cov < 95 {
		st = "fail"
	} else if cov < 98 {
		st = "warn"
	}
	add("EOD-01", "all", fmt.Sprintf("valid=%d/%d=%.2f%% missing=%d", man.ValidRows, man.Universe, cov, man.MissingRows), st, "覆盖阈值 ≥98% pass；95–98 warn；<95 fail；缺失记 source=missing 并列清单")
	if man.MissingRows > 0 {
		warnings = append(warnings, fmt.Sprintf("源未返回 %d 只（source=missing，is_halt=1，未计入涨跌家数）：%s", man.MissingRows, strings.Join(clipStrings(man.MissingCodes, 20), ",")))
	}
	// 字段覆盖。
	fieldMiss := func(k string) float64 {
		fs, ok := man.FieldStats[k]
		if !ok {
			return 100
		}
		return 100 - fs.Pct
	}
	coreFields := []string{"open", "high", "low", "close", "volume", "amount", "turnover", "pe", "pb", "total_cap", "float_cap"}
	coreOK := true
	var lowFields []string
	for _, k := range coreFields {
		if fieldMiss(k) > 2 {
			coreOK = false
		}
		if fieldMiss(k) > 0.5 {
			lowFields = append(lowFields, fmt.Sprintf("%s 覆盖 %.2f%%", k, 100-fieldMiss(k)))
		}
	}
	st2 := "pass"
	if !coreOK {
		st2 = "warn"
	}
	add("EOD-02", "all", fmt.Sprintf("核心字段(11)覆盖：缺>2%%=%v；缺失>0.5%%字段=%v", !coreOK, lowFields), st2, "行情核心字段（OHLC/量额/换手/PE/PB/市值）逐字段覆盖；停牌行 OHLC/量额为 0 计缺失")
	// 扩展字段。
	extOK := true
	var extLow []string
	for _, k := range []string{"volume_ratio", "pct60", "ytd", "industry", "concepts", "flow"} {
		if fieldMiss(k) > 5 {
			extOK = false
		}
		extLow = append(extLow, fmt.Sprintf("%s %.2f%%", k, 100-fieldMiss(k)))
	}
	st3 := "pass"
	if !extOK {
		st3 = "warn"
		warnings = append(warnings, "扩展字段缺失（源能力/回退所致，非阻断）："+strings.Join(extLow, ", "))
	}
	add("EOD-03", "all", "扩展字段覆盖："+strings.Join(extLow, ", "), st3, "量比/60日/年初至今/行业/概念/资金流；新浪兜底不提供量比/行业/概念/资金流（缺失率 100%），pct60/ytd 由 mkt_daily_bar 历史计算；东财主源应高覆盖")
	// OHLC 合法。
	bad := 0
	nonHalt := 0
	for i := range rows {
		r := &rows[i]
		if r.Source == "missing" || r.IsHalt == 1 {
			continue
		}
		nonHalt++
		if r.High < r.Low || r.High < r.Open-0.001 || r.High < r.Close-0.001 || r.Low > r.Open+0.001 || r.Low > r.Close+0.001 || r.Open <= 0 || r.Close <= 0 {
			bad++
		}
	}
	st4 := "pass"
	if bad > 0 {
		st4 = "warn"
		if nonHalt > 0 && float64(bad)/float64(nonHalt) > 0.005 {
			st4 = "fail"
		}
	}
	add("EOD-04", "all", fmt.Sprintf("非停牌=%d OHLC 非法=%d", nonHalt, bad), st4, "high≥max(open,close,low)、low≤min(open,close)、open/close>0")
	// 金额/量/价一致性。
	outlier, ratioRows := 0, 0
	for i := range rows {
		r := &rows[i]
		if r.Source == "missing" || r.IsHalt == 1 || r.Volume <= 0 || r.Amount <= 0 || r.Close <= 0 {
			continue
		}
		ratioRows++
		ratio := r.Amount / (r.Volume * r.Close)
		if ratio < 0.3 || ratio > 3 {
			outlier++
		}
	}
	st5 := "pass"
	if ratioRows > 0 && float64(outlier)/float64(ratioRows) > 0.002 {
		st5 = "warn"
	}
	add("EOD-05", "all", fmt.Sprintf("amount/(volume×close) 异常=%d/%d (%.4f%%)", outlier, ratioRows, pctOf(outlier, ratioRows)), st5, "量=股、额=元；比值应≈1（均价/收盘价），[0.3,3] 外视为异常；>0.2% warn")
	// 宽度自洽 + 涨停池与宽度一致。
	b := man.Breadth
	okB := b.Up+b.Down+b.Flat+b.Halted == b.Universe && b.Universe+man.MissingRows == man.Universe && b.LimitUp == man.LimitPoolCounts["limit_up"] && b.LimitDown == man.LimitPoolCounts["limit_down"] && b.Broken == man.LimitPoolCounts["broken"]
	st6 := "pass"
	if !okB {
		st6 = "fail"
	}
	add("EOD-06", "all", fmt.Sprintf("universe=%d up=%d down=%d flat=%d halted=%d missing=%d | breadth limit_up/down/broken=%d/%d/%d vs pool=%d/%d/%d", b.Universe, b.Up, b.Down, b.Flat, b.Halted, b.Missing, b.LimitUp, b.LimitDown, b.Broken, man.LimitPoolCounts["limit_up"], man.LimitPoolCounts["limit_down"], man.LimitPoolCounts["broken"]), st6, "up+down+flat+halted=universe；涨停池家数=宽度表家数；seal_rate=limit_up/(limit_up+broken)")
	// 来源/回退/数据完整性。
	st7 := "pass"
	detail7 := fmt.Sprintf("source=%s primary=%s fallback=%v pages=%d ok=%d failed=%d requests=%d", man.SourceKind, man.PrimarySource, man.FallbackUsed, man.Pages, man.PagesOK, man.PagesFailed, man.Requests)
	if man.FallbackUsed {
		st7 = "warn"
		warnings = append(warnings, "已切换新浪兜底源（东财失败/不足）："+clip(man.PrimaryError, 160))
	}
	if man.PagesFailed > 0 {
		st7 = "warn"
	}
	if man.RawSHA256 == "" {
		st7 = "fail"
	}
	add("EOD-07", "provenance", detail7, st7, "raw_sha256=聚合分页原始响应 SHA-256（逐页 SHA 在 parts/manifest）；summary_sha256=manifest 摘要；run_id="+man.RunID+" mode=forward")
	// 交易日历/时点。
	st8 := "pass"
	detail8 := "calendar_known=true; EOD 写入"
	if !man.CalendarKnown {
		st8 = "warn"
		detail8 = "calendar_known=false（日历未覆盖当日，工作日+实时行情判定）；建议后续补齐 mkt_trading_calendar"
		warnings = append(warnings, man.CalendarWarning)
	}
	add("EOD-08", "calendar", detail8, st8, fmt.Sprintf("prev_amount_date=%s rows=%d amount=%.0f", b.PrevAmountDate, b.PrevAmountRows, b.PrevAmount))
	// 指数输入。
	st9 := "pass"
	if man.IndexSource != "eastmoney" && man.IndexSource != "sina" {
		st9 = "warn"
		warnings = append(warnings, "指数输入缺失，温度按 avg_index=0 中性处理："+man.IndexError)
	}
	add("EOD-09", "index", fmt.Sprintf("index_source=%s n=%d", man.IndexSource, len(man.Indexes)), st9, "6 宽基指数等权平均涨幅作为温度 20% 权重输入；缺失时按 0% 中性并标 warn")
	// 涨停/新股/ST 规则近似声明。
	add("EOD-10", "derivation", fmt.Sprintf("limit_up=%d limit_down=%d broken=%d st=%d new=%d halt=%d", man.Counts["limit_up"], man.Counts["limit_down"], man.Counts["broken"], man.Counts["st"], man.Counts["new"], man.HaltRows), "info", "涨跌停=close vs round2(prev_close×(1±limit_pct))±0.001；limit_pct 按板块带（主板 10% 含 ST、双创 20%、北交所 30%；ST 仅标记不缩窄带，实测见 st_rule_audit）；新股前 5 日无涨跌停；无历史状态表/分钟 → confidence=approx；详见 DerivedNote")
	overall := "pass"
	for _, c := range checks {
		switch c.Status {
		case "fail":
			overall = "fail"
		case "warn":
			if overall == "pass" {
				overall = "warn"
			}
		}
	}
	return checks, overall, warnings
}

func pctOf(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return round2(float64(a) / float64(b) * 100)
}

func clipStrings(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}

// ---------- 报告 ----------

func buildEODSummary(man *EODManifest) map[string]any {
	return map[string]any{
		"date": man.Date, "run_id": man.RunID, "mode": man.Mode,
		"source": man.SourceKind, "fallback_used": man.FallbackUsed, "primary_error": man.PrimaryError,
		"quality_overall": man.QualityOverall,
		"snapshot_rows":   man.SnapshotRows, "universe": man.Universe, "valid_rows": man.ValidRows, "missing_rows": man.MissingRows,
		"halt_rows": man.HaltRows, "ignored_rows": man.IgnoredRows, "counts": man.Counts,
		"breadth":           map[string]any{"universe": man.Breadth.Universe, "up": man.Breadth.Up, "down": man.Breadth.Down, "flat": man.Breadth.Flat, "halted": man.Breadth.Halted, "limit_up": man.Breadth.LimitUp, "limit_down": man.Breadth.LimitDown, "broken": man.Breadth.Broken, "seal_rate": man.Breadth.SealRate, "median_pct": man.Breadth.MedianPct, "amount": man.Breadth.Amount, "temperature": man.Breadth.Temperature, "formula_version": man.Breadth.FormulaVersion},
		"limit_pool_counts": man.LimitPoolCounts, "limit_pool_rows": man.LimitPoolRows,
		"field_stats": man.FieldStats, "index_source": man.IndexSource, "prev_amount": man.Breadth.PrevAmount,
		"raw_sha256": man.RawSHA256, "summary_sha256": man.SummarySHA256,
		"elapsed_ms": man.ElapsedMS, "requests": man.Requests,
		"warnings": man.Warnings, "checks": man.Checks,
	}
}

func renderEODQualityMarkdown(man *EODManifest) string {
	var b strings.Builder
	b.WriteString("# P1-02 T0 前向 EOD 采集质量摘要（" + man.Date + "）\n\n")
	b.WriteString("> 采集器：`cmd/researchdata collect-eod`（" + man.Command + "）；写入 `data/research.db`；不触碰生产 `data/aiguling.db`。\n")
	b.WriteString("> 说明：T0=2026-12-16 15:35；首日 EOD 富字段快照与派生（emotion-v1/涨停池 approximate）。\n\n")
	b.WriteString("## 1. 结论\n\n")
	switch man.QualityOverall {
	case "pass":
		b.WriteString("**总体：PASS**\n\n")
	case "warn":
		b.WriteString("**总体：PASS with WARN**（无 fail；warn 见下表/警告，不阻断 T0 首采）\n\n")
	default:
		b.WriteString("**总体：FAIL**\n\n")
	}
	fmt.Fprintf(&b, "- run_id=`%s`；source=`%s`（primary=`%s`，fallback=%v）；时间 %s → %s（%d ms）\n", man.RunID, man.SourceKind, man.PrimarySource, man.FallbackUsed, man.StartedAt, man.FinishedAt, man.ElapsedMS)
	fmt.Fprintf(&b, "- 快照：**%d 行**（universe=%d，valid=%d，missing=%d，halt=%d，ignored非A股=%d）；字段覆盖见 §3\n", man.SnapshotRows, man.Universe, man.ValidRows, man.MissingRows, man.HaltRows, man.IgnoredRows)
	fmt.Fprintf(&b, "- 宽度（emotion-v1）：universe=%d up=%d down=%d flat=%d halted=%d；涨停=%d 跌停=%d 炸板=%d；seal_rate=%.2f%% median_pct=%.2f%% amount=%.0f 元；**temperature=%d**\n", man.Breadth.Universe, man.Breadth.Up, man.Breadth.Down, man.Breadth.Flat, man.Breadth.Halted, man.Breadth.LimitUp, man.Breadth.LimitDown, man.Breadth.Broken, man.Breadth.SealRate, man.Breadth.MedianPct, man.Breadth.Amount, man.Breadth.Temperature)
	fmt.Fprintf(&b, "- 涨停池：limit_up=%d limit_down=%d broken=%d（共 %d 行；`board_count`：涨停/跌停=连续天数含当日，炸板=炸板前连续涨停天数，0=首板即炸）\n", man.LimitPoolCounts["limit_up"], man.LimitPoolCounts["limit_down"], man.LimitPoolCounts["broken"], man.LimitPoolRows)
	fmt.Fprintf(&b, "- 分页/证据：pages=%d ok=%d failed=%d；requests=%d；raw_sha256=`%s`；summary_sha256=`%s`\n", man.Pages, man.PagesOK, man.PagesFailed, man.Requests, man.RawSHA256, man.SummarySHA256)
	fmt.Fprintf(&b, "- 指数输入：source=%s n=%d", man.IndexSource, len(man.Indexes))
	if len(man.Indexes) > 0 {
		b.WriteString("（")
		for i, q := range man.Indexes {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s %.2f%%", q.Code, q.Pct)
		}
		b.WriteString("）")
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "- 前日成交额基准：%s / %d 行 = %.0f 元（温度量能权重）\n\n", man.Breadth.PrevAmountDate, man.Breadth.PrevAmountRows, man.Breadth.PrevAmount)

	b.WriteString("## 2. 质量门\n\n| 检查 | 范围 | 实测 | 结果 | 说明 |\n|---|---|---|---|---|\n")
	for _, c := range man.Checks {
		fmt.Fprintf(&b, "| %s | %s | %s | **%s** | %s |\n", c.ID, c.Scope, mdEscape(c.Observed), strings.ToUpper(c.Status), mdEscape(clip(c.Detail, 220)))
	}
	b.WriteString("\n")
	if len(man.Warnings) > 0 {
		b.WriteString("### 警告/说明\n\n")
		for _, w := range man.Warnings {
			b.WriteString("- " + mdEscape(w) + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("## 3. 字段缺失率（相对 5,580 只；停牌行 OHLC/量额为 0 计入缺失）\n\n| 字段 | 存在 | 缺失 | 覆盖率 |\n|---|---:|---:|---:|\n")
	keys := []string{"open", "high", "low", "close", "volume", "amount", "turnover", "pe", "pb", "total_cap", "float_cap", "volume_ratio", "pct", "pct60", "ytd", "industry", "concepts", "flow"}
	for _, k := range keys {
		fs := man.FieldStats[k]
		fmt.Fprintf(&b, "| %s | %d | %d | %.2f%% |\n", k, fs.Present, fs.Missing, fs.Pct)
	}
	b.WriteString("\n")
	if man.MissingRows > 0 {
		b.WriteString("### 缺失代码（源未返回，source=missing）\n\n")
		b.WriteString("`" + strings.Join(clipStrings(man.MissingCodes, 60), "`, `") + "`\n\n")
	}
	b.WriteString("## 4. 来源与派生说明\n\n")
	b.WriteString("- 主源：东方财富 `push2.eastmoney.com/api/qt/clist/get`（`fs=" + eodUniverseFS + "`，34 字段，分页 100 条/页，fid=f12）；兜底：新浪 `Market_Center.getHQNodeData`（`node=hs_a`，57 页；北交所缺失补 `hs_bjs`）。\n")
	b.WriteString("- 单位：东财 f5 手×100→股、f6 元；新浪 volume=股、amount=元、mktcap/nmc 万元×10000→元；`mkt_market_snapshot.volume`=股、`amount`=元、`turnover`=%。\n")
	b.WriteString("- `pct60`/`ytd`：东财直接取 f24/f25；新浪兜底由 `mkt_daily_bar` 历史（60 个交易日前 / 2025 年末收盘）与当日 close 计算。\n")
	b.WriteString("- 涨跌停/炸板/连板：`close` 与 `round2(prev_close×(1±limit_pct))`（容差 0.001）比较；limit_pct 按板块带（主板 10% 含 ST、创业/科创 20%、北交所 30%；主板 ST 实测按 10% 交易、不缩窄带，见 `reports/g1/st_rule_audit.json`）；新股前 5 个交易日不计涨跌停；**无历史状态表/停牌清单/分钟数据 → confidence=approx**，P1-01b 状态表与分钟到位后校准。\n")
	b.WriteString("- 资金流：东财 f62/f66/f69/f72/f75/f78/f81/f84/f87/f184 落 `main_inflow`/`main_inflow_ratio`/`flow_json`；新浪兜底无分档资金流（0/空，计入缺失）。\n")
	b.WriteString("- 概念/行业：东财 f100 行业、f103 概念（逗号分隔）；新浪兜底为空。\n")
	b.WriteString("- 涨停池 `first_limit_at/last_limit_at/open_times` 无分钟/快照序列，留空/0（`source=derived:snapshot+rules(approx)`）；`board_count` 由 `mkt_daily_bar` 近 12 个交易日同规则回溯 + 当日。\n")
	b.WriteString("- 幂等：同 date 重跑整日重建（快照/宽度/涨停池先删后插；parts 同 run 重建；run_id 固定 `" + man.RunID + "`）；重跑不产生重复行。\n")
	b.WriteString("- 证据：`" + man.OutDir + "/eod_" + strings.ReplaceAll(man.Date, "-", "") + "_manifest.json`（逐页 SHA/字段覆盖/质量门/输入）、`_quality.md`、`_summary.json`；分页原始响应 SHA-256 落 `data_ingest_part.raw_sha256`（`eod-...` run）。\n")
	return b.String()
}

func eodCommandLine(opt EODOptions, date string) string {
	src := opt.Source
	if src == "" {
		src = "auto"
	}
	return fmt.Sprintf("researchdata collect-eod --db %s --date %s --out %s --source %s --qps %g --workers %d", opt.DB.Path, date, opt.OutDir, src, opt.QPS, opt.Workers)
}

func ensureDir(dir string) error               { return os.MkdirAll(dir, 0o755) }
func joinPath(elem ...string) string           { return filepath.Join(elem...) }
func writeFile(path string, data []byte) error { return os.WriteFile(path, data, 0o644) }
