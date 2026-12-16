// Command riskeval 用真实日线缓存评估风险模式 / 平衡模式 / 稳重模式的策略差异。
//
// 该工具只读 cache/backtest_dataset.json 与 config.json，不访问网络、不修改缓存或生产数据。
// 输出 docs/RISK_MODE_BACKTEST.md 与 docs/risk_mode_backtest.json（可用 -out/-json 改写）。
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

const (
	defaultCachePath  = "cache/backtest_dataset.json"
	defaultConfigPath = "config.json"
	defaultOutPath    = "docs/RISK_MODE_BACKTEST.md"
	defaultJSONPath   = "docs/risk_mode_backtest.json"
	schemaVersion     = "riskeval/v1"
	startCash         = 1_000_000.0
	warmupBars        = 120
)

type options struct {
	cachePath  string
	configPath string
	outPath    string
	jsonPath   string
}

type cacheFile struct {
	Bars  map[string][]model.Bar `json:"bars"`
	Index []model.Bar            `json:"index"`
}

type runSpec struct {
	Key            string
	ModeKey        string
	Label          string
	Description    string
	ExcludeCodes   []string
	BenchmarkScope string
}

var runSpecs = []runSpec{
	{
		Key: "risk", ModeKey: config.RiskModeAggressive, Label: "风险模式",
		Description:    "可接受一定风险：提高风险预算与持仓弹性，放宽波动/涨幅/流动性门槛并加宽止损。",
		BenchmarkScope: "15 只股票等权买入持有（含 sz300750）",
	},
	{
		Key: "balanced", ModeKey: config.RiskModeBalanced, Label: "平衡模式",
		Description:    "风险与稳重兼顾：线上默认均衡参数。",
		BenchmarkScope: "15 只股票等权买入持有（含 sz300750）",
	},
	{
		Key: "stable", ModeKey: config.RiskModeConservative, Label: "稳重模式",
		Description:    "全部以稳为主：降低风险预算与仓位、提高现金保留，收紧波动/涨幅/流动性/行业与止损约束；回测只能模拟策略侧画像。",
		BenchmarkScope: "15 只股票等权买入持有（含 sz300750）",
	},
	{
		Key: "stable_ex_chinext", ModeKey: config.RiskModeConservative, Label: "稳重模式（剔除创业板变体）",
		Description:    "稳重模式参数不变，仅从股票池剔除创业板 sz300750，近似模拟稳重模式的高风险板块过滤；PE/市值/ST 历史过滤无法从缓存模拟。",
		ExcludeCodes:   []string{"sz300750"},
		BenchmarkScope: "14 只股票等权买入持有（剔除 sz300750）",
	},
}

// ---------- 报告结构（JSON 与 Markdown 共用同一份数据） ----------

type report struct {
	SchemaVersion string        `json:"schema_version"`
	Generator     string        `json:"generator"`
	GeneratedAt   string        `json:"generated_at"`
	Data          dataView      `json:"data"`
	Config        configView    `json:"config"`
	Execution     executionView `json:"execution"`
	Pipeline      pipelineView  `json:"pipeline"`
	Runs          []runResult   `json:"runs"`
	Conclusions   []string      `json:"conclusions"`
	Limitations   []string      `json:"limitations"`
	Disclaimer    string        `json:"disclaimer"`
}

type dataView struct {
	CachePath     string         `json:"cache_path"`
	CacheSHA256   string         `json:"cache_sha256"`
	CacheBytes    int64          `json:"cache_bytes"`
	StockCount    int            `json:"stock_count"`
	Stocks        []string       `json:"stocks"`
	BarsPerStock  map[string]int `json:"bars_per_stock"`
	IndexCode     string         `json:"index_code"`
	IndexBars     int            `json:"index_bars"`
	DataStart     string         `json:"data_start"`
	DataEnd       string         `json:"data_end"`
	BacktestStart string         `json:"backtest_start"`
	BacktestEnd   string         `json:"backtest_end"`
	TradingDays   int            `json:"trading_days"`
	Warmup        int            `json:"warmup"`
}

type configView struct {
	Path                string   `json:"path"`
	SHA256              string   `json:"sha256"`
	StockPool           []string `json:"stock_pool"`
	PoolMatchesCache    bool     `json:"pool_matches_cache"`
	StrategyRequested   string   `json:"strategy_requested"`
	StrategyID          string   `json:"strategy_id"`
	StrategyName        string   `json:"strategy_name"`
	StrategyDescription string   `json:"strategy_description"`
}

type gameView struct {
	MaxCapital          float64 `json:"max_capital"`
	MinDeposit          float64 `json:"min_deposit"`
	MinPositions        int     `json:"min_positions"`
	MaxPositions        int     `json:"max_positions"`
	EnforceMinPositions bool    `json:"enforce_min_positions"`
	MaxSingleWeight     float64 `json:"max_single_weight"`
	MaxUsers            int     `json:"max_users"`
	StartDays           int     `json:"start_days"`
}

type executionView struct {
	InitialCapital      float64  `json:"initial_capital"`
	Warmup              int      `json:"warmup"`
	SlippageBps         float64  `json:"slippage_bps"`
	MaxParticipationPct float64  `json:"max_participation_pct"`
	Game                gameView `json:"game"`
}

type riskScaleCapsView struct {
	RiskPerTradePctMax  float64 `json:"risk_per_trade_pct_max"`
	MaxSingleWeightMax  float64 `json:"max_single_weight_max"`
	MaxPortfolioHeatMax float64 `json:"max_portfolio_heat_max"`
}

type pipelineView struct {
	Steps         []string          `json:"steps"`
	RiskScaleCaps riskScaleCapsView `json:"risk_scale_caps"`
	Notes         []string          `json:"notes"`
}

type riskProfileView struct {
	Tier              int     `json:"tier"`
	MaxPositions      int     `json:"max_positions"`
	MinCashPct        float64 `json:"min_cash_pct"`
	MaxATRPct         float64 `json:"max_atr_pct"`
	MaxRet20          float64 `json:"max_ret20"`
	MinAmount         float64 `json:"min_amount"`
	ATRStopMultScale  float64 `json:"atr_stop_mult_scale"`
	ATRTrailMultScale float64 `json:"atr_trail_mult_scale"`
	MaxSectorCount    int     `json:"max_sector_count"`
	MaxSectorWeight   float64 `json:"max_sector_weight"`
	MaxPortfolioHeat  float64 `json:"max_portfolio_heat"`
	StableFilter      bool    `json:"stable_filter"`
	MaxPE             float64 `json:"max_pe"`
	MinTotalCap       float64 `json:"min_total_cap"`
}

type modeParamsView struct {
	ModeKey            string          `json:"mode_key"`
	ModeLabel          string          `json:"mode_label"`
	RiskScale          float64         `json:"risk_scale"`
	PluginMinScore     float64         `json:"plugin_min_score"`
	PluginTimeStopDays int             `json:"plugin_time_stop_days"`
	TargetMinScore     float64         `json:"target_min_score"`
	TargetTimeStopDays int             `json:"target_time_stop_days"`
	Profile            riskProfileView `json:"profile"`
}

type strategyView struct {
	Kind             string  `json:"kind"`
	MaxPositions     int     `json:"max_positions"`
	MaxSingleWeight  float64 `json:"max_single_weight"`
	MaxSectorWeight  float64 `json:"max_sector_weight"`
	MaxSectorCount   int     `json:"max_sector_count"`
	MinCashPct       float64 `json:"min_cash_pct"`
	RiskPerTradePct  float64 `json:"risk_per_trade_pct"`
	MaxPortfolioHeat float64 `json:"max_portfolio_heat"`
	ATRStopMult      float64 `json:"atr_stop_mult"`
	ATRTrailMult     float64 `json:"atr_trail_mult"`
	TakeProfitR      float64 `json:"take_profit_r"`
	PartialTakePct   float64 `json:"partial_take_pct"`
	FirstTakeR       float64 `json:"first_take_r"`
	SecondTakeR      float64 `json:"second_take_r"`
	FirstTakePct     float64 `json:"first_take_pct"`
	SecondTakePct    float64 `json:"second_take_pct"`
	BreakevenR       float64 `json:"breakeven_r"`
	TrailActivateR   float64 `json:"trail_activate_r"`
	RunWinnerR       float64 `json:"run_winner_r"`
	TimeStopDays     int     `json:"time_stop_days"`
	FastExitSeconds  int     `json:"fast_exit_seconds"`
	MinScore         float64 `json:"min_score"`
	MinAmount        float64 `json:"min_amount"`
	MinPrice         float64 `json:"min_price"`
	MaxATRPct        float64 `json:"max_atr_pct"`
	MaxRet20         float64 `json:"max_ret20"`
	TargetATRPct     float64 `json:"target_atr_pct"`
	MaxLiquidityPct  float64 `json:"max_liquidity_pct"`
}

type metricsView struct {
	StartDate               string   `json:"start_date"`
	EndDate                 string   `json:"end_date"`
	TradingDays             int      `json:"trading_days"`
	InitialCapital          float64  `json:"initial_capital"`
	FinalEquity             float64  `json:"final_equity"`
	TotalReturn             float64  `json:"total_return"`
	Annualized              float64  `json:"annualized"`
	MaxDrawdown             float64  `json:"max_drawdown"`
	Sharpe                  float64  `json:"sharpe"`
	WinRate                 float64  `json:"win_rate"`
	ProfitFactor            *float64 `json:"profit_factor"`
	TradeCount              int      `json:"trade_count"`
	ClosedTrades            int      `json:"closed_trades"`
	Turnover                float64  `json:"turnover"`
	AvgHoldDays             float64  `json:"avg_hold_days"`
	BenchmarkReturn         float64  `json:"benchmark_return"`
	BenchmarkMaxDrawdown    float64  `json:"benchmark_max_drawdown"`
	ExcessReturn            float64  `json:"excess_return"`
	CommonBenchmarkReturn   float64  `json:"common_benchmark_return"`
	ExcessVsCommonBenchmark float64  `json:"excess_vs_common_benchmark"`
	RejectCount             int      `json:"reject_count"`
}

type runResult struct {
	Key               string         `json:"key"`
	ModeKey           string         `json:"mode_key"`
	Label             string         `json:"label"`
	Description       string         `json:"description"`
	Universe          []string       `json:"universe"`
	ExcludedCodes     []string       `json:"excluded_codes"`
	StockCount        int            `json:"stock_count"`
	BenchmarkScope    string         `json:"benchmark_scope"`
	ModeParams        modeParamsView `json:"mode_params"`
	EffectiveStrategy strategyView   `json:"effective_strategy"`
	Metrics           metricsView    `json:"metrics"`
}

type modeStrategy struct {
	ModeCfg            config.Config
	Base               strategy.Config
	PluginApplied      strategy.Config
	Scaled             strategy.Config
	Final              strategy.Config
	PluginMinScore     float64
	PluginTimeStopDays int
	TargetMinScore     float64
	TargetTimeStopDays int
}

// ---------- CLI 入口 ----------

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "风险模式回测评估失败: %v\n", err)
		os.Exit(1)
	}
}

func parseOptions(args []string, stderr io.Writer) (options, error) {
	var o options
	fs := flag.NewFlagSet("riskeval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&o.cachePath, "cache", defaultCachePath, "日线缓存 JSON 路径（只读）")
	fs.StringVar(&o.configPath, "config", defaultConfigPath, "配置文件路径（只读）")
	fs.StringVar(&o.outPath, "out", defaultOutPath, "Markdown 报告输出路径")
	fs.StringVar(&o.jsonPath, "json", defaultJSONPath, "JSON 报告输出路径")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "用法: go run ./cmd/riskeval [-cache 路径] [-config 路径] [-out 路径] [-json 路径]\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("不接受位置参数: %s", strings.Join(fs.Args(), " "))
	}
	if strings.TrimSpace(o.cachePath) == "" || strings.TrimSpace(o.configPath) == "" ||
		strings.TrimSpace(o.outPath) == "" || strings.TrimSpace(o.jsonPath) == "" {
		return o, errors.New("-cache/-config/-out/-json 均不能为空")
	}
	return o, nil
}

func run(args []string, stdout, stderr io.Writer) error {
	opts, err := parseOptions(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	cfgRaw, err := os.ReadFile(opts.configPath)
	if err != nil {
		return fmt.Errorf("读取配置 %s 失败: %w", opts.configPath, err)
	}
	cfg, err := config.Load(opts.configPath)
	if err != nil {
		return fmt.Errorf("解析配置 %s 失败: %w", opts.configPath, err)
	}
	cacheRaw, err := os.ReadFile(opts.cachePath)
	if err != nil {
		return fmt.Errorf("读取日线缓存 %s 失败: %w", opts.cachePath, err)
	}
	var cache cacheFile
	if err := json.Unmarshal(cacheRaw, &cache); err != nil {
		return fmt.Errorf("解析日线缓存 %s 失败: %w", opts.cachePath, err)
	}
	rep, err := buildReport(cfg, cfgRaw, cache, cacheRaw, opts)
	if err != nil {
		return err
	}
	jsonBytes, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 JSON 报告失败: %w", err)
	}
	jsonBytes = append(jsonBytes, '\n')
	md := renderMarkdown(rep)

	if err := os.MkdirAll(filepath.Dir(opts.outPath), 0o755); err != nil {
		return fmt.Errorf("创建报告目录失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(opts.jsonPath), 0o755); err != nil {
		return fmt.Errorf("创建 JSON 报告目录失败: %w", err)
	}
	if err := os.WriteFile(opts.outPath, []byte(md), 0o644); err != nil {
		return fmt.Errorf("写入 Markdown 报告 %s 失败: %w", opts.outPath, err)
	}
	if err := os.WriteFile(opts.jsonPath, jsonBytes, 0o644); err != nil {
		return fmt.Errorf("写入 JSON 报告 %s 失败: %w", opts.jsonPath, err)
	}
	printSummary(stdout, rep, opts)
	return nil
}

// ---------- 数据与策略管线 ----------

func loadCacheMeta(cache cacheFile, cacheRaw []byte) (codes []string, dataStart, dataEnd string, err error) {
	if len(cache.Index) == 0 {
		return nil, "", "", errors.New("日线缓存缺少指数数据")
	}
	if len(cache.Bars) == 0 {
		return nil, "", "", errors.New("日线缓存缺少股票日线")
	}
	if len(cache.Index) <= warmupBars {
		return nil, "", "", fmt.Errorf("指数日线不足：需要至少 %d 根，实际 %d", warmupBars+1, len(cache.Index))
	}
	codes = make([]string, 0, len(cache.Bars))
	for code, bars := range cache.Bars {
		if strings.TrimSpace(code) == "" || len(bars) == 0 {
			return nil, "", "", fmt.Errorf("日线缓存中 %q 数据为空", code)
		}
		if len(bars) <= warmupBars {
			return nil, "", "", fmt.Errorf("%s 日线不足：需要至少 %d 根，实际 %d", code, warmupBars+1, len(bars))
		}
		codes = append(codes, code)
	}
	sort.Strings(codes)
	upd := func(d string) {
		if d == "" {
			return
		}
		if dataStart == "" || d < dataStart {
			dataStart = d
		}
		if dataEnd == "" || d > dataEnd {
			dataEnd = d
		}
	}
	for _, b := range cache.Index {
		upd(b.Date)
	}
	for _, code := range codes {
		for _, b := range cache.Bars[code] {
			upd(b.Date)
		}
	}
	return codes, dataStart, dataEnd, nil
}

// sectorsOf 与 cmd/backtest 的行业归类保持一致，保证回测参数口径相同。
func sectorsOf(codes []string) map[string]string {
	m := map[string]string{
		"sh600519": "白酒", "sz000858": "白酒", "sh601318": "保险", "sh600036": "银行",
		"sz000001": "银行", "sh601398": "银行", "sh600276": "医药", "sz000333": "家电",
		"sz000651": "家电", "sz002594": "新能源车", "sz300750": "锂电", "sh600900": "电力",
		"sh601899": "有色", "sz002415": "安防", "sh600887": "食品饮料",
	}
	out := make(map[string]string, len(codes))
	for _, c := range codes {
		if s := m[c]; s != "" {
			out[c] = s
		} else {
			out[c] = "未分类:" + c
		}
	}
	return out
}

// strategyParams 与 cmd/backtest/strategyParams 保持一致：以 strategy.DefaultConfig 为基线，
// 合并 config.json 的 AI/Game/Execution 参数，供插件 Apply 前使用。
func strategyParams(cfg config.Config) strategy.Config {
	sc := strategy.DefaultConfig()
	ai := cfg.AI
	if ai.RiskPerTradePct > 0 {
		sc.RiskPerTradePct = ai.RiskPerTradePct
	}
	if ai.ATRStopMult > 0 {
		sc.ATRStopMult = ai.ATRStopMult
	}
	if ai.ATRTrailMult > 0 {
		sc.ATRTrailMult = ai.ATRTrailMult
	}
	if ai.TakeProfitR > 0 {
		sc.TakeProfitR = ai.TakeProfitR
	}
	if ai.PartialTakePct > 0 && ai.PartialTakePct < 1 {
		sc.PartialTakePct = ai.PartialTakePct
	}
	if ai.TimeStopDays > 0 {
		sc.TimeStopDays = ai.TimeStopDays
	}
	if ai.MaxSectorWeight > 0 && ai.MaxSectorWeight <= 1 {
		sc.MaxSectorWeight = ai.MaxSectorWeight
	}
	if ai.MaxSectorCount > 0 {
		sc.MaxSectorCount = ai.MaxSectorCount
	}
	if ai.MinCandidateScore > 0 {
		sc.MinScore = ai.MinCandidateScore
	}
	if ai.FastExitSeconds > 0 {
		sc.FastExitSeconds = ai.FastExitSeconds
	}
	g := cfg.EffectiveGame()
	if g.MaxPositions > 0 && g.MaxPositions < sc.MaxPositions {
		sc.MaxPositions = g.MaxPositions
	}
	if g.MaxSingleWeight > 0 && g.MaxSingleWeight < sc.MaxSingleWeight {
		sc.MaxSingleWeight = g.MaxSingleWeight
	}
	return sc
}

// computeRiskTargets 返回“插件 Apply 后基线 + profile.MinScoreDelta/TimeStopDelta/TimeStopCap（含 clamp）”
// 的目标评分与时间止损；直接复用 strategy.ApplyRiskMode，保证与线上施加逻辑一致。
func computeRiskTargets(pluginApplied strategy.Config, modeKey string) (minScore float64, timeStopDays int) {
	target := strategy.ApplyRiskMode(pluginApplied, modeKey)
	return target.MinScore, target.TimeStopDays
}

// buildModeStrategy 按线上顺序生成某风险模式的最终策略参数：
// ApplyRiskLevel（仅 RiskScale）-> strategyParams 基线 -> Plugin.Apply -> 线上 RiskScale 缩放 -> strategy.ApplyRiskMode。
// 回测器只负责按日执行；为避免基线 API 的 RunPlugin 再 Apply 一次插件预设，最终参数会通过隐藏的
// passthrough 插件传入（见 strategy.PassthroughPluginID）。
func buildModeStrategy(cfg config.Config, modeKey, strategyID string) (modeStrategy, error) {
	modeCfg := config.ApplyRiskLevel(cfg, modeKey)
	base := strategyParams(modeCfg)
	pluginApplied := strategy.ResolvePlugin(strategyID).Apply(base)
	scaled := pluginApplied
	scale := modeCfg.AI.RiskScale
	if scale <= 0 {
		scale = 1
	}
	scaled.RiskPerTradePct *= scale
	scaled.MaxSingleWeight *= scale
	scaled.MaxPortfolioHeat *= scale
	if scaled.RiskPerTradePct > 0.02 {
		scaled.RiskPerTradePct = 0.02
	}
	if scaled.MaxSingleWeight > 0.22 {
		scaled.MaxSingleWeight = 0.22
	}
	if scaled.MaxPortfolioHeat > 0.10 {
		scaled.MaxPortfolioHeat = 0.10
	}
	final := strategy.ApplyRiskMode(scaled, modeKey)
	targetScore, targetStop := computeRiskTargets(pluginApplied, modeKey)
	if !almostEqual(final.MinScore, targetScore) || final.TimeStopDays != targetStop {
		return modeStrategy{}, fmt.Errorf("模式 %s 的评分/时间止损目标值未生效：目标 %.0f 分/%d 日，最终 %.0f 分/%d 日", modeKey, targetScore, targetStop, final.MinScore, final.TimeStopDays)
	}
	return modeStrategy{
		ModeCfg: modeCfg, Base: base, PluginApplied: pluginApplied, Scaled: scaled, Final: final,
		PluginMinScore: pluginApplied.MinScore, PluginTimeStopDays: pluginApplied.TimeStopDays,
		TargetMinScore: targetScore, TargetTimeStopDays: targetStop,
	}, nil
}

func strategyParamsView(sc strategy.Config) strategyView {
	return strategyView{
		Kind: sc.Kind, MaxPositions: sc.MaxPositions, MaxSingleWeight: sc.MaxSingleWeight,
		MaxSectorWeight: sc.MaxSectorWeight, MaxSectorCount: sc.MaxSectorCount, MinCashPct: sc.MinCashPct,
		RiskPerTradePct: sc.RiskPerTradePct, MaxPortfolioHeat: sc.MaxPortfolioHeat,
		ATRStopMult: sc.ATRStopMult, ATRTrailMult: sc.ATRTrailMult,
		TakeProfitR: sc.TakeProfitR, PartialTakePct: sc.PartialTakePct,
		FirstTakeR: sc.FirstTakeR, SecondTakeR: sc.SecondTakeR,
		FirstTakePct: sc.FirstTakePct, SecondTakePct: sc.SecondTakePct,
		BreakevenR: sc.BreakevenR, TrailActivateR: sc.TrailActivateR, RunWinnerR: sc.RunWinnerR,
		TimeStopDays: sc.TimeStopDays, FastExitSeconds: sc.FastExitSeconds,
		MinScore: sc.MinScore, MinAmount: sc.MinAmount, MinPrice: sc.MinPrice,
		MaxATRPct: sc.MaxATRPct, MaxRet20: sc.MaxRet20,
		TargetATRPct: sc.TargetATRPct, MaxLiquidityPct: sc.MaxLiquidityPct,
	}
}

func modeParamsViewFor(modeCfg config.Config, ms modeStrategy, modeKey string) modeParamsView {
	p := config.RiskProfileFor(modeKey)
	return modeParamsView{
		ModeKey: modeKey, ModeLabel: p.Label,
		RiskScale:          modeCfg.AI.RiskScale,
		PluginMinScore:     ms.PluginMinScore,
		PluginTimeStopDays: ms.PluginTimeStopDays,
		TargetMinScore:     ms.TargetMinScore,
		TargetTimeStopDays: ms.TargetTimeStopDays,
		Profile: riskProfileView{
			Tier: p.Tier, MaxPositions: p.MaxPositions, MinCashPct: p.MinCashPct,
			MaxATRPct: p.MaxATRPct, MaxRet20: p.MaxRet20, MinAmount: p.MinAmount,
			ATRStopMultScale: p.ATRStopMultScale, ATRTrailMultScale: p.ATRTrailMultScale,
			MaxSectorCount: p.MaxSectorCount, MaxSectorWeight: p.MaxSectorWeight,
			MaxPortfolioHeat: p.MaxPortfolioHeat, StableFilter: p.StableFilter,
			MaxPE: p.MaxPE, MinTotalCap: p.MinTotalCap,
		},
	}
}

// ---------- 报告构建 ----------

func buildReport(cfg config.Config, cfgRaw []byte, cache cacheFile, cacheRaw []byte, opts options) (*report, error) {
	codes, dataStart, dataEnd, err := loadCacheMeta(cache, cacheRaw)
	if err != nil {
		return nil, err
	}
	indexCode := strings.TrimSpace(cfg.Market.IndexCode)
	if indexCode == "" {
		indexCode = "sh000300"
	}
	execCfg := cfg.EffectiveExecution()
	game := cfg.EffectiveGame()
	requestedStrategy := strings.TrimSpace(cfg.AI.Strategy)
	strategyID := strategy.ResolvePlugin(requestedStrategy).ID()
	plugin := strategy.ResolvePlugin(strategyID)

	pool := append([]string(nil), cfg.EffectivePool()...)
	sort.Strings(pool)
	poolMatches := equalStrings(pool, codes)

	runs := make([]runResult, 0, len(runSpecs))
	var commonBenchmark float64
	var commonStart, commonEnd string
	var commonDays int

	for i, spec := range runSpecs {
		runCodes := withoutCodes(codes, spec.ExcludeCodes)
		if len(runCodes) == 0 {
			return nil, fmt.Errorf("模式 %s 过滤后股票池为空", spec.Key)
		}
		ds := buildDataset(cache, runCodes)
		ms, err := buildModeStrategy(cfg, spec.ModeKey, strategyID)
		if err != nil {
			return nil, fmt.Errorf("模式 %s 生成策略配置失败: %w", spec.Key, err)
		}
		modeCfg := ms.ModeCfg
		pcfg := backtest.PortfolioConfig{
			StartCash:           startCash,
			Warmup:              warmupBars,
			SlippageBps:         execCfg.SlippageBps,
			MaxParticipationPct: execCfg.MaxParticipationPct,
			Strategy:            ms.Final,
			StrategyID:          strategy.PassthroughPluginID,
			Game:                modeCfg.EffectiveGame(),
		}
		// ApplyRiskLevel 现在只负责 RiskScale；评分/时间止损差值由 strategy.ApplyRiskMode 在插件后施加。
		if !almostEqual(modeCfg.AI.RiskScale, config.RiskProfileFor(spec.ModeKey).RiskScale) ||
			modeCfg.AI.MinCandidateScore != cfg.AI.MinCandidateScore || modeCfg.AI.TimeStopDays != cfg.AI.TimeStopDays {
			return nil, fmt.Errorf("模式 %s 的 ApplyRiskLevel 应仅设置 RiskScale：scale=%v score=%v/%v stop=%d/%d",
				spec.Key, modeCfg.AI.RiskScale, modeCfg.AI.MinCandidateScore, cfg.AI.MinCandidateScore, modeCfg.AI.TimeStopDays, cfg.AI.TimeStopDays)
		}
		if !almostEqual(ms.Final.MinScore, ms.TargetMinScore) || ms.Final.TimeStopDays != ms.TargetTimeStopDays {
			return nil, fmt.Errorf("模式 %s 的评分/时间止损目标值未生效：目标 %.0f 分/%d 日，最终 %.0f 分/%d 日", spec.Key, ms.TargetMinScore, ms.TargetTimeStopDays, ms.Final.MinScore, ms.Final.TimeStopDays)
		}
		if got := strategy.ResolvePlugin(strategy.PassthroughPluginID).Apply(ms.Final); got != ms.Final {
			return nil, fmt.Errorf("隐藏 passthrough 插件不应修改最终策略参数")
		}
		res, err := backtest.RunPortfolio(ds, pcfg)
		if err != nil {
			return nil, fmt.Errorf("模式 %s 回测失败: %w", spec.Key, err)
		}
		if res == nil {
			return nil, fmt.Errorf("模式 %s 回测返回空结果", spec.Key)
		}
		if res.StartDate == "" || res.EndDate == "" || res.TradingDays <= 0 {
			return nil, fmt.Errorf("模式 %s 回测区间无效: start=%q end=%q days=%d", spec.Key, res.StartDate, res.EndDate, res.TradingDays)
		}
		if i == 0 {
			commonBenchmark, commonStart, commonEnd, commonDays = res.BenchmarkReturn, res.StartDate, res.EndDate, res.TradingDays
		} else {
			if res.StartDate != commonStart || res.EndDate != commonEnd || res.TradingDays != commonDays {
				return nil, fmt.Errorf("模式 %s 回测区间与基准运行不一致: %s~%s/%d 天 vs %s~%s/%d 天", spec.Key, res.StartDate, res.EndDate, res.TradingDays, commonStart, commonEnd, commonDays)
			}
			if len(spec.ExcludeCodes) == 0 && math.Abs(res.BenchmarkReturn-commonBenchmark) > 1e-9 {
				return nil, fmt.Errorf("模式 %s 15 只等权基准与基准运行不一致: %.12f vs %.12f", spec.Key, res.BenchmarkReturn, commonBenchmark)
			}
		}
		runs = append(runs, runResult{
			Key: spec.Key, ModeKey: spec.ModeKey, Label: spec.Label, Description: spec.Description,
			Universe: append([]string(nil), runCodes...), ExcludedCodes: append([]string(nil), spec.ExcludeCodes...),
			StockCount: len(runCodes), BenchmarkScope: spec.BenchmarkScope,
			ModeParams:        modeParamsViewFor(modeCfg, ms, spec.ModeKey),
			EffectiveStrategy: strategyParamsView(ms.Final),
			Metrics:           metricsViewFromResult(res, commonBenchmark),
		})
	}
	// 用统一的公共基准回填（15 只等权基准来自首个 15 只运行；变体额外保留自身基准与 15 只基准超额）。
	for i := range runs {
		runs[i].Metrics.CommonBenchmarkReturn = commonBenchmark
		runs[i].Metrics.ExcessVsCommonBenchmark = runs[i].Metrics.TotalReturn - commonBenchmark
	}

	barsPerStock := make(map[string]int, len(codes))
	for _, code := range codes {
		barsPerStock[code] = len(cache.Bars[code])
	}
	rep := &report{
		SchemaVersion: schemaVersion,
		Generator:     "cmd/riskeval",
		GeneratedAt:   time.Now().Format(time.RFC3339),
		Data: dataView{
			CachePath: opts.cachePath, CacheSHA256: sha256Hex(cacheRaw), CacheBytes: int64(len(cacheRaw)),
			StockCount: len(codes), Stocks: codes, BarsPerStock: barsPerStock,
			IndexCode: indexCode, IndexBars: len(cache.Index),
			DataStart: dataStart, DataEnd: dataEnd,
			BacktestStart: commonStart, BacktestEnd: commonEnd, TradingDays: commonDays, Warmup: warmupBars,
		},
		Config: configView{
			Path: opts.configPath, SHA256: sha256Hex(cfgRaw),
			StockPool: pool, PoolMatchesCache: poolMatches,
			StrategyRequested: requestedStrategy, StrategyID: strategyID,
			StrategyName: plugin.Name(), StrategyDescription: plugin.Description(),
		},
		Execution: executionView{
			InitialCapital: startCash, Warmup: warmupBars,
			SlippageBps: execCfg.SlippageBps, MaxParticipationPct: execCfg.MaxParticipationPct,
			Game: gameView{
				MaxCapital: game.MaxCapital, MinDeposit: game.MinDeposit,
				MinPositions: game.MinPositions, MaxPositions: game.MaxPositions,
				EnforceMinPositions: game.EnforceMinPositions,
				MaxSingleWeight:     game.MaxSingleWeight, MaxUsers: game.MaxUsers, StartDays: game.StartDays,
			},
		},
		Pipeline: pipelineView{
			Steps: []string{
				"config.Load(config.json)；读取 AI/Game/Execution 参数（缓存只读）",
				"config.ApplyRiskLevel(cfg, modeKey)：仅设置模式 RiskScale（不修改 MinScore/TimeStopDays）",
				"strategyParams(modeCfg)：以 strategy.DefaultConfig 为基线合并 AI/Game/Execution 参数",
				"Plugin.Apply（插件预设基线；swing_v1 默认 min_score=54 / time_stop_days=10）",
				"线上同款 RiskScale 缩放：RiskPerTradePct / MaxSingleWeight / MaxPortfolioHeat × RiskScale，再应用 2% / 22% / 10% 上限",
				"strategy.ApplyRiskMode(..., modeKey)：在插件之后施加评分/时间止损差值（MinScore clamp 35..80、TimeStopDays 下限 5、稳重 cap 8、无 20 日上限）及风险画像（仓位、现金、波动/涨幅/成交额、ATR 止损、行业/在险上限）",
				"RunPortfolio：传入 Strategy=最终参数、StrategyID=隐藏 passthrough 插件（Apply 原样返回，避免 RunPlugin 二次应用 swing_v1 预设）",
			},
			RiskScaleCaps: riskScaleCapsView{RiskPerTradePctMax: 0.02, MaxSingleWeightMax: 0.22, MaxPortfolioHeatMax: 0.10},
			Notes:         buildPipelineNotes(runs),
		},
		Runs:        runs,
		Limitations: buildLimitations(),
		Disclaimer:  "本报告仅用于内部研究与策略评估，是基于历史日线的日线级事后回测，不构成投资建议，不承诺任何未来收益；历史回测表现不代表未来表现。",
	}
	rep.Conclusions = buildConclusions(rep)
	return rep, nil
}

func buildDataset(cache cacheFile, codes []string) backtest.Dataset {
	bars := make(map[string][]model.Bar, len(codes))
	names := make(map[string]string, len(codes))
	for _, code := range codes {
		bars[code] = cache.Bars[code]
		if n := config.DefaultNames[code]; n != "" {
			names[code] = n
		} else {
			names[code] = code
		}
	}
	return backtest.Dataset{
		Codes: append([]string(nil), codes...), Names: names, Bars: bars,
		Index: cache.Index, Sectors: sectorsOf(codes),
	}
}

func metricsViewFromResult(res *backtest.PortfolioResult, commonBenchmark float64) metricsView {
	var pf *float64
	if res.ProfitFactor > 0 && !math.IsInf(res.ProfitFactor, 0) && !math.IsNaN(res.ProfitFactor) {
		v := res.ProfitFactor
		pf = &v
	}
	return metricsView{
		StartDate: res.StartDate, EndDate: res.EndDate, TradingDays: res.TradingDays,
		InitialCapital: res.InitialCapital, FinalEquity: res.FinalEquity,
		TotalReturn: res.TotalReturn, Annualized: res.Annualized,
		MaxDrawdown: res.MaxDrawdown, Sharpe: res.Sharpe,
		WinRate: res.WinRate, ProfitFactor: pf,
		TradeCount: res.TradeCount, ClosedTrades: res.ClosedTrades,
		Turnover:        res.Turnover,
		AvgHoldDays:     res.AvgHoldDays,
		BenchmarkReturn: res.BenchmarkReturn, BenchmarkMaxDrawdown: res.BenchmarkMaxDD,
		ExcessReturn:            res.ExcessReturn,
		CommonBenchmarkReturn:   commonBenchmark,
		ExcessVsCommonBenchmark: res.TotalReturn - commonBenchmark,
		RejectCount:             res.RejectCount,
	}
}

func buildPipelineNotes(runs []runResult) []string {
	var notes []string
	// 逐模式核对“插件 Apply 后基线 + 风险画像”得到的目标评分/时间止损是否与最终生效一致。
	type seen struct {
		pluginScore, targetScore, effectiveScore float64
		pluginStop, targetStop, effectiveStop    int
	}
	modeState := map[string]seen{}
	order := make([]string, 0)
	for _, r := range runs {
		if _, ok := modeState[r.ModeKey]; ok {
			continue
		}
		modeState[r.ModeKey] = seen{
			pluginScore: r.ModeParams.PluginMinScore, targetScore: r.ModeParams.TargetMinScore,
			effectiveScore: r.EffectiveStrategy.MinScore,
			pluginStop:     r.ModeParams.PluginTimeStopDays, targetStop: r.ModeParams.TargetTimeStopDays,
			effectiveStop: r.EffectiveStrategy.TimeStopDays,
		}
		order = append(order, r.ModeKey)
	}
	var labels, mismatch []string
	for _, modeKey := range order {
		st := modeState[modeKey]
		label := config.RiskProfileFor(modeKey).Label
		labels = append(labels, fmt.Sprintf("%s %.0f 分/%d 日 → %.0f 分/%d 日", label, st.pluginScore, st.pluginStop, st.targetScore, st.targetStop))
		if st.targetScore != st.effectiveScore {
			mismatch = append(mismatch, fmt.Sprintf("%s min_score %.0f → %.0f", label, st.targetScore, st.effectiveScore))
		}
		if st.targetStop != st.effectiveStop {
			mismatch = append(mismatch, fmt.Sprintf("%s time_stop_days %d → %d 日", label, st.targetStop, st.effectiveStop))
		}
	}
	if len(mismatch) == 0 {
		notes = append(notes, "参数核对：插件 Apply 后基线经风险画像得到目标，并与最终生效值一致（"+strings.Join(labels, "、")+"）；ApplyRiskLevel 仅设置 RiskScale。")
	} else {
		notes = append(notes, "参数核对：以下模式的目标值与最终生效值不一致（目标 → 生效）："+strings.Join(mismatch, "；")+"。")
	}
	notes = append(notes, "当前顺序为 strategyParams 基线 → 插件 Apply → RiskScale 缩放 → strategy.ApplyRiskMode（评分/时间止损在插件后施加：MinScore clamp 35..80、TimeStopDays 下限 5、稳重 cap 8、无 20 日上限）；实际最终生效参数见 effective_strategy。")
	return notes
}

func buildConclusions(r *report) []string {
	var out []string
	// 收益排序。
	type rankItem struct {
		label string
		value float64
	}
	rank := make([]rankItem, 0, len(r.Runs))
	for _, run := range r.Runs {
		rank = append(rank, rankItem{label: run.Label, value: run.Metrics.TotalReturn})
	}
	sort.SliceStable(rank, func(i, j int) bool { return rank[i].value > rank[j].value })
	parts := make([]string, 0, len(rank))
	for _, item := range rank {
		parts = append(parts, fmt.Sprintf("%s %s", item.label, fmtSignedPct(item.value)))
	}
	out = append(out, "区间收益排序（由高到低）："+strings.Join(parts, "、")+"。")

	// 风险调整后的极值。
	bestSharpe, minDD := r.Runs[0], r.Runs[0]
	for _, run := range r.Runs[1:] {
		if run.Metrics.Sharpe > bestSharpe.Metrics.Sharpe {
			bestSharpe = run
		}
		if run.Metrics.MaxDrawdown < minDD.Metrics.MaxDrawdown {
			minDD = run
		}
	}
	out = append(out, fmt.Sprintf("风险调整：夏普最高为 %s（%s），最大回撤最小为 %s（%s）。",
		bestSharpe.Label, fmtRatio(bestSharpe.Metrics.Sharpe), minDD.Label, fmtPct(minDD.Metrics.MaxDrawdown)))

	byKey := make(map[string]runResult, len(r.Runs))
	for _, run := range r.Runs {
		byKey[run.Key] = run
	}
	risk, balanced, stable, variant := byKey["risk"], byKey["balanced"], byKey["stable"], byKey["stable_ex_chinext"]
	if risk.Key != "" && balanced.Key != "" {
		out = append(out, fmt.Sprintf("风险模式 vs 平衡模式：收益差 %s、最大回撤差 %s、夏普差 %s、交易笔数差 %+d；生效参数差异包括 min_score %.0f vs %.0f、time_stop %d vs %d 日、单笔风险 %.2f%% vs %.2f%%、ATR 初始止损 %.2f vs %.2f、20 日涨幅上限 %.0f%% vs %.0f%%、最低成交额 %.0f 万 vs %.0f 万。",
			fmtSignedPct(risk.Metrics.TotalReturn-balanced.Metrics.TotalReturn),
			fmtSignedPct(risk.Metrics.MaxDrawdown-balanced.Metrics.MaxDrawdown),
			fmtSignedRatio(risk.Metrics.Sharpe-balanced.Metrics.Sharpe),
			risk.Metrics.TradeCount-balanced.Metrics.TradeCount,
			risk.EffectiveStrategy.MinScore, balanced.EffectiveStrategy.MinScore,
			risk.EffectiveStrategy.TimeStopDays, balanced.EffectiveStrategy.TimeStopDays,
			risk.EffectiveStrategy.RiskPerTradePct*100, balanced.EffectiveStrategy.RiskPerTradePct*100,
			risk.EffectiveStrategy.ATRStopMult, balanced.EffectiveStrategy.ATRStopMult,
			risk.EffectiveStrategy.MaxRet20*100, balanced.EffectiveStrategy.MaxRet20*100,
			risk.EffectiveStrategy.MinAmount/1e4, balanced.EffectiveStrategy.MinAmount/1e4))
	}
	if stable.Key != "" && balanced.Key != "" {
		out = append(out, fmt.Sprintf("稳重模式 vs 平衡模式：收益差 %s、最大回撤差 %s、夏普差 %s、交易笔数差 %+d、平均持有天数差 %s；生效参数差异包括 min_score %.0f vs %.0f、time_stop %d vs %d 日、最大持仓 %d vs %d、单笔风险 %.2f%% vs %.2f%%、现金下限 %.0f%% vs %.0f%%、波动率上限 %.0f%% vs %.0f%%、ATR 初始止损 %.2f vs %.2f。",
			fmtSignedPct(stable.Metrics.TotalReturn-balanced.Metrics.TotalReturn),
			fmtSignedPct(stable.Metrics.MaxDrawdown-balanced.Metrics.MaxDrawdown),
			fmtSignedRatio(stable.Metrics.Sharpe-balanced.Metrics.Sharpe),
			stable.Metrics.TradeCount-balanced.Metrics.TradeCount,
			fmt.Sprintf("%+.1f 天", stable.Metrics.AvgHoldDays-balanced.Metrics.AvgHoldDays),
			stable.EffectiveStrategy.MinScore, balanced.EffectiveStrategy.MinScore,
			stable.EffectiveStrategy.TimeStopDays, balanced.EffectiveStrategy.TimeStopDays,
			stable.EffectiveStrategy.MaxPositions, balanced.EffectiveStrategy.MaxPositions,
			stable.EffectiveStrategy.RiskPerTradePct*100, balanced.EffectiveStrategy.RiskPerTradePct*100,
			stable.EffectiveStrategy.MinCashPct*100, balanced.EffectiveStrategy.MinCashPct*100,
			stable.EffectiveStrategy.MaxATRPct*100, balanced.EffectiveStrategy.MaxATRPct*100,
			stable.EffectiveStrategy.ATRStopMult, balanced.EffectiveStrategy.ATRStopMult))
	}
	if risk.Key != "" && balanced.Key != "" && stable.Key != "" {
		out = append(out, fmt.Sprintf("参数核对：ApplyRiskLevel 仅设置 RiskScale；插件 Apply 后基线经 strategy.ApplyRiskMode 施加评分/时间止损差值并 clamp——风险模式 %.0f 分/%d 日、平衡模式 %.0f 分/%d 日、稳重模式 %.0f 分/%d 日（swing_v1 插件基线 %.0f 分/%d 日）。",
			risk.EffectiveStrategy.MinScore, risk.EffectiveStrategy.TimeStopDays,
			balanced.EffectiveStrategy.MinScore, balanced.EffectiveStrategy.TimeStopDays,
			stable.EffectiveStrategy.MinScore, stable.EffectiveStrategy.TimeStopDays,
			balanced.ModeParams.PluginMinScore, balanced.ModeParams.PluginTimeStopDays))
	}
	if variant.Key != "" && stable.Key != "" {
		out = append(out, fmt.Sprintf("稳重模式剔除 sz300750 变体 vs 稳重模式原版：收益差 %s、最大回撤差 %s、夏普差 %s、交易笔数差 %+d；变体自身基准为 14 只等权（%s），相对原 15 只等权基准超额为 %s（原版为 %s），基准口径变化已在指标表中单列。",
			fmtSignedPct(variant.Metrics.TotalReturn-stable.Metrics.TotalReturn),
			fmtSignedPct(variant.Metrics.MaxDrawdown-stable.Metrics.MaxDrawdown),
			fmtSignedRatio(variant.Metrics.Sharpe-stable.Metrics.Sharpe),
			variant.Metrics.TradeCount-stable.Metrics.TradeCount,
			fmtSignedPct(variant.Metrics.BenchmarkReturn),
			fmtSignedPct(variant.Metrics.ExcessVsCommonBenchmark),
			fmtSignedPct(stable.Metrics.ExcessReturn)))
	}
	if len(r.Runs) > 0 {
		parts = parts[:0]
		for _, run := range r.Runs {
			parts = append(parts, fmt.Sprintf("%s %s", run.Label, fmtSignedPct(run.Metrics.ExcessVsCommonBenchmark)))
		}
		out = append(out, fmt.Sprintf("相对统一的 15 只股票等权基准（%s）：%s。",
			fmtSignedPct(r.Runs[0].Metrics.CommonBenchmarkReturn), strings.Join(parts, "、")))
	}
	out = append(out, "以上均为单一样本区间内的日线回测差异，未做样本外、walk-forward 或显著性检验；不能据此断言某一模式在未来更优，也不构成投资建议。")
	return out
}

func buildLimitations() []string {
	return []string{
		"样本仅覆盖 cache/backtest_dataset.json 中的 15 只核心蓝筹（含 sz300750），原始数据 2024-06-24 ~ 2026-12-10 共 600 根；回测区间 480 个交易日，属于样本内回测，未做 walk-forward、样本外/锁箱或显著性检验，结果不能外推到全 A 股或未来。",
		"缓存没有历史 PE、总市值/流通市值、历史 ST/*ST 名称或状态、财务/新闻/资金流/资格数据；稳重模式的 PE>50 或亏损、总市值<100 亿、ST/*ST 买入过滤无法在回测中模拟。'剔除 sz300750 变体' 只用剔除创业板标的近似模拟高风险板块排除（该标的是样本中唯一创业板/科创板/北交所标的），并不等价于完整的稳重模式过滤。",
		"无 LLM：config.json 中 llm.enabled=false，本评估只运行确定性策略内核与回测器，未包含 LLM 复核、降级、提示词或模型差异。",
		"无实时风控闸门：RunPortfolio 使用自身 risk.Gate 的 Game 级校验，未接入线上 eligibility scope、autopilot 授权上限/人工熔断/运行状态、稳定标的买入过滤、实时行情源健康与盘中快速退出等生产风控链；实际线上结果可能因这些闸门与过滤而不同。",
		"日线级近似执行：T 日收盘信号、T+1 开盘价撮合，5bp 滑点与 1% 参与率上限，无分钟/盘口/集合竞价/冲击成本/停牌队列模型；盘中 20 秒级快速退出、盘前计划与实时 LLM 决策无法在日线回测中复现。",
		"参数顺序：strategyParams 基线 → 插件 Apply（swing_v1 默认 min_score=54 / time_stop_days=10）→ 线上同款 RiskScale 缩放 → strategy.ApplyRiskMode（施加 MinScore/TimeStopDelta 与 clamp：MinScore 35..80、TimeStopDays 下限 5、稳重 cap 8、无 20 日上限）。ApplyRiskLevel 仅设置 RiskScale；本次已核对三模式目标值与最终生效值一致（风险 51 分/12 日、平衡 54 分/10 日、稳重 58 分/8 日），若插件或顺序变更需重新核对并重跑本报告。",
		"本次比较的是三组组合参数差异（评分/时间止损/RiskScale/ATR 止损/波动与流动性门槛/仓位与行业上限等），未做单参数消融或参数寻优；不能把收益差单独归因于某一个参数。",
		"基准为各自股票池的等权买入持有（首日收盘等权建仓、不调仓、不计成本），不是沪深300；稳重模式剔除变体的基准为剩余 14 只等权，其自身 benchmark_return/excess_return 与 15 只口径不可直接比较，需参考“相对 15 只等权基准超额（统一口径）”一列。",
		"交易成本按回测器内置佣金/印花税/过户费与滑点近似，未逐笔审计最低佣金、成交价滑点与真实冲击成本；换手口径为 PortfolioResult.Turnover（累计成交额/平均权益），基线 API 不单独返回累计成交额；不同执行假设会改变结果。",
		"结果只覆盖当前 config.json（AI/Game/Execution）、当前缓存与当前 pkg/backtest、pkg/strategy 代码；任意参数或代码变更都会改变结果。未做参数寻优、稳健性/邻域检验或多随机路径测试。",
		"样本中 15 只标的均为大中盘蓝筹，缺少小盘、ST、退市、科创板/北交所样本；稳重模式的实际过滤（如排除高估值/ST）在样本内可能偏乐观或偏保守，真实效果需历史基本面/名称数据验证。",
		"本报告数字以本次运行所用的 pkg/backtest（含回测日 clock 注入 AnalyzeAt 修复）为准；若在不含该修复的旧版 pkg/backtest 上重跑，时间止损会按真实墙钟计算，指标将显著不同且不可与本报告直接比较。",
	}
}

// ---------- Markdown 渲染 ----------

type metricRow struct {
	Label string
	Value string
}

func fmtSignedPct(v float64) string { return fmt.Sprintf("%+.2f%%", v*100) }
func fmtPct(v float64) string       { return fmt.Sprintf("%.2f%%", v*100) }
func fmtRatio(v float64) string     { return fmt.Sprintf("%.2f", v) }
func fmtSignedRatio(v float64) string {
	return fmt.Sprintf("%+.2f", v)
}
func fmtFloat1(v float64) string { return fmt.Sprintf("%.1f", v) }

func fmtProfitFactor(pf *float64) string {
	if pf == nil {
		return "∞（无亏损平仓）"
	}
	return fmt.Sprintf("%.2f", *pf)
}

func fmtMoney(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%.2f", v)
	parts := strings.Split(s, ".")
	intPart := parts[0]
	var b strings.Builder
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	out := b.String()
	if len(parts) > 1 {
		out += "." + parts[1]
	}
	if neg {
		return "-¥" + out
	}
	return "¥" + out
}

func metricRows(m metricsView) []metricRow {
	return []metricRow{
		{"区间收益", fmtSignedPct(m.TotalReturn)},
		{"年化收益", fmtSignedPct(m.Annualized)},
		{"最大回撤", fmtPct(m.MaxDrawdown)},
		{"夏普比率", fmtRatio(m.Sharpe)},
		{"胜率", fmtPct(m.WinRate)},
		{"盈亏比", fmtProfitFactor(m.ProfitFactor)},
		{"交易笔数", fmt.Sprintf("%d", m.TradeCount)},
		{"平仓笔数", fmt.Sprintf("%d", m.ClosedTrades)},
		{"换手倍数（累计成交额/平均权益）", fmt.Sprintf("%.2f 倍", m.Turnover)},
		{"平均持有天数", fmt.Sprintf("%.1f 天", m.AvgHoldDays)},
		{"基准收益（各自口径）", fmtSignedPct(m.BenchmarkReturn)},
		{"基准最大回撤（各自口径）", fmtPct(m.BenchmarkMaxDrawdown)},
		{"超额收益（各自口径）", fmtSignedPct(m.ExcessReturn)},
		{"15 只等权基准收益（统一口径）", fmtSignedPct(m.CommonBenchmarkReturn)},
		{"相对 15 只等权基准超额（统一口径）", fmtSignedPct(m.ExcessVsCommonBenchmark)},
		{"期末权益", fmtMoney(m.FinalEquity)},
		{"风控/撮合拒绝次数", fmt.Sprintf("%d", m.RejectCount)},
	}
}

func mdTable(headers []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString("| " + strings.Join(headers, " | ") + " |\n")
	seps := make([]string, len(headers))
	for i := range seps {
		seps[i] = "---"
	}
	b.WriteString("| " + strings.Join(seps, " | ") + " |\n")
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = strings.ReplaceAll(strings.TrimSpace(cell), "|", "\\|")
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	b.WriteString("\n")
	return b.String()
}

func renderMarkdown(r *report) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	w("# AI 股灵三风险模式历史回测评估\n\n")
	w("> **报告口径**：`cmd/riskeval` 自动生成 ｜ **数据**：`%s`（SHA-256 `%s`） ｜ **配置**：`%s`（SHA-256 `%s`）\n", r.Data.CachePath, r.Data.CacheSHA256, r.Config.Path, r.Config.SHA256)
	w("> **生成时间**：%s ｜ **回测区间**：%s ~ %s（%d 个交易日，预热 %d 根） ｜ **初始资金**：%s ｜ **策略**：`%s`（%s）\n", r.GeneratedAt, r.Data.BacktestStart, r.Data.BacktestEnd, r.Data.TradingDays, r.Execution.Warmup, fmtMoney(r.Execution.InitialCapital), r.Config.StrategyID, r.Config.StrategyName)
	w("> **提示**：%s\n\n", r.Disclaimer)

	w("## 1. 数据与回测设置\n\n")
	rows := [][]string{
		{"数据缓存", fmt.Sprintf("`%s`（%d 字节）", r.Data.CachePath, r.Data.CacheBytes)},
		{"数据 SHA-256", "`" + r.Data.CacheSHA256 + "`"},
		{"股票池", fmt.Sprintf("%d 只：%s", r.Data.StockCount, strings.Join(r.Data.Stocks, "、"))},
		{"日线根数", fmt.Sprintf("%d 根/只（指数 %d 根）", r.Data.BarsPerStock[r.Data.Stocks[0]], r.Data.IndexBars)},
		{"原始数据区间", fmt.Sprintf("%s ~ %s", r.Data.DataStart, r.Data.DataEnd)},
		{"回测区间", fmt.Sprintf("%s ~ %s（%d 个交易日，预热 %d 根）", r.Data.BacktestStart, r.Data.BacktestEnd, r.Data.TradingDays, r.Data.Warmup)},
		{"指数与市况", fmt.Sprintf("%s（仅用于市场状态识别；基准为股票池等权买入持有）", r.Data.IndexCode)},
		{"初始资金 / 滑点 / 参与率", fmt.Sprintf("%s / %.0f bps / %.2f%%", fmtMoney(r.Execution.InitialCapital), r.Execution.SlippageBps, r.Execution.MaxParticipationPct*100)},
		{"Game 参数", fmt.Sprintf("最大持仓 %d、单票上限 %.0f%%、最小持仓 %d、单账户上限 %s", r.Execution.Game.MaxPositions, r.Execution.Game.MaxSingleWeight*100, r.Execution.Game.MinPositions, fmtMoney(r.Execution.Game.MaxCapital))},
		{"配置文件", fmt.Sprintf("`%s`（SHA-256 `%s`）", r.Config.Path, r.Config.SHA256)},
		{"策略插件", fmt.Sprintf("`%s`（%s）%s", r.Config.StrategyID, r.Config.StrategyName, map[bool]string{true: "", false: "；⚠️ config.json 股票池与缓存标的不一致"}[r.Config.PoolMatchesCache])},
	}
	b.WriteString(mdTable([]string{"项目", "值"}, rows))

	w("### 基准口径说明\n\n")
	w("- 风险模式、平衡模式、稳重模式原版：基准为 **15 只股票等权买入持有**（首日收盘等权建仓、不调仓、不计成本），不是沪深300。\n")
	w("- 稳重模式（剔除创业板变体）：股票池剔除 `sz300750` 后为 **14 只股票等权买入持有**，因此该变体自身 `benchmark_return` / `excess_return` 与前三者不可直接比较；统一比较请看“相对 15 只等权基准超额（统一口径）”。\n\n")

	w("## 2. 参数与策略管线\n\n")
	w("策略管线（与线上 `pkg/loop.buildPlan` 及 `cmd/backtest` 插件语义对齐）：\n\n")
	for i, step := range r.Pipeline.Steps {
		w("%d. %s\n", i+1, step)
	}
	w("\n- RiskScale 缩放上限：单笔风险 `≤%.0f%%`、单票 `≤%.0f%%`、组合在险 `≤%.0f%%`。\n", r.Pipeline.RiskScaleCaps.RiskPerTradePctMax*100, r.Pipeline.RiskScaleCaps.MaxSingleWeightMax*100, r.Pipeline.RiskScaleCaps.MaxPortfolioHeatMax*100)
	for _, note := range r.Pipeline.Notes {
		w("- %s\n", note)
	}
	w("\n")

	// 模式参数与生效值。
	modeHeaders := []string{"参数", "风险模式", "平衡模式", "稳重模式", "稳重模式剔除创业板变体"}
	modeRows := [][]string{
		{"模式 key", r.Runs[0].ModeParams.ModeKey, r.Runs[1].ModeParams.ModeKey, r.Runs[2].ModeParams.ModeKey, r.Runs[3].ModeParams.ModeKey},
		{"ApplyRiskLevel 风险缩放", fmt.Sprintf("%.2f", r.Runs[0].ModeParams.RiskScale), fmt.Sprintf("%.2f", r.Runs[1].ModeParams.RiskScale), fmt.Sprintf("%.2f", r.Runs[2].ModeParams.RiskScale), fmt.Sprintf("%.2f", r.Runs[3].ModeParams.RiskScale)},
		{"插件 Apply 后基线最低分（min_score）", fmt.Sprintf("%.0f", r.Runs[0].ModeParams.PluginMinScore), fmt.Sprintf("%.0f", r.Runs[1].ModeParams.PluginMinScore), fmt.Sprintf("%.0f", r.Runs[2].ModeParams.PluginMinScore), fmt.Sprintf("%.0f", r.Runs[3].ModeParams.PluginMinScore)},
		{"插件 Apply 后基线时间止损（time_stop_days）", fmt.Sprintf("%d 日", r.Runs[0].ModeParams.PluginTimeStopDays), fmt.Sprintf("%d 日", r.Runs[1].ModeParams.PluginTimeStopDays), fmt.Sprintf("%d 日", r.Runs[2].ModeParams.PluginTimeStopDays), fmt.Sprintf("%d 日", r.Runs[3].ModeParams.PluginTimeStopDays)},
		{"风险画像目标最低分（min_score）", fmt.Sprintf("%.0f", r.Runs[0].ModeParams.TargetMinScore), fmt.Sprintf("%.0f", r.Runs[1].ModeParams.TargetMinScore), fmt.Sprintf("%.0f", r.Runs[2].ModeParams.TargetMinScore), fmt.Sprintf("%.0f", r.Runs[3].ModeParams.TargetMinScore)},
		{"风险画像目标时间止损（time_stop_days）", fmt.Sprintf("%d 日", r.Runs[0].ModeParams.TargetTimeStopDays), fmt.Sprintf("%d 日", r.Runs[1].ModeParams.TargetTimeStopDays), fmt.Sprintf("%d 日", r.Runs[2].ModeParams.TargetTimeStopDays), fmt.Sprintf("%d 日", r.Runs[3].ModeParams.TargetTimeStopDays)},
		{"最终生效最低入选分（min_score）", fmt.Sprintf("%.0f", r.Runs[0].EffectiveStrategy.MinScore), fmt.Sprintf("%.0f", r.Runs[1].EffectiveStrategy.MinScore), fmt.Sprintf("%.0f", r.Runs[2].EffectiveStrategy.MinScore), fmt.Sprintf("%.0f", r.Runs[3].EffectiveStrategy.MinScore)},
		{"最终生效时间止损（time_stop_days）", fmt.Sprintf("%d 日", r.Runs[0].EffectiveStrategy.TimeStopDays), fmt.Sprintf("%d 日", r.Runs[1].EffectiveStrategy.TimeStopDays), fmt.Sprintf("%d 日", r.Runs[2].EffectiveStrategy.TimeStopDays), fmt.Sprintf("%d 日", r.Runs[3].EffectiveStrategy.TimeStopDays)},
		{"最终生效单笔风险（risk_per_trade_pct）", fmt.Sprintf("%.2f%%", r.Runs[0].EffectiveStrategy.RiskPerTradePct*100), fmt.Sprintf("%.2f%%", r.Runs[1].EffectiveStrategy.RiskPerTradePct*100), fmt.Sprintf("%.2f%%", r.Runs[2].EffectiveStrategy.RiskPerTradePct*100), fmt.Sprintf("%.2f%%", r.Runs[3].EffectiveStrategy.RiskPerTradePct*100)},
		{"最终生效单票上限（max_single_weight）", fmt.Sprintf("%.2f%%", r.Runs[0].EffectiveStrategy.MaxSingleWeight*100), fmt.Sprintf("%.2f%%", r.Runs[1].EffectiveStrategy.MaxSingleWeight*100), fmt.Sprintf("%.2f%%", r.Runs[2].EffectiveStrategy.MaxSingleWeight*100), fmt.Sprintf("%.2f%%", r.Runs[3].EffectiveStrategy.MaxSingleWeight*100)},
		{"最终生效组合在险（max_portfolio_heat）", fmt.Sprintf("%.2f%%", r.Runs[0].EffectiveStrategy.MaxPortfolioHeat*100), fmt.Sprintf("%.2f%%", r.Runs[1].EffectiveStrategy.MaxPortfolioHeat*100), fmt.Sprintf("%.2f%%", r.Runs[2].EffectiveStrategy.MaxPortfolioHeat*100), fmt.Sprintf("%.2f%%", r.Runs[3].EffectiveStrategy.MaxPortfolioHeat*100)},
		{"最终生效最大持仓", fmt.Sprintf("%d", r.Runs[0].EffectiveStrategy.MaxPositions), fmt.Sprintf("%d", r.Runs[1].EffectiveStrategy.MaxPositions), fmt.Sprintf("%d", r.Runs[2].EffectiveStrategy.MaxPositions), fmt.Sprintf("%d", r.Runs[3].EffectiveStrategy.MaxPositions)},
		{"最终生效最低现金", fmt.Sprintf("%.1f%%", r.Runs[0].EffectiveStrategy.MinCashPct*100), fmt.Sprintf("%.1f%%", r.Runs[1].EffectiveStrategy.MinCashPct*100), fmt.Sprintf("%.1f%%", r.Runs[2].EffectiveStrategy.MinCashPct*100), fmt.Sprintf("%.1f%%", r.Runs[3].EffectiveStrategy.MinCashPct*100)},
		{"ATR 初始止损 / 移动止损倍数", fmt.Sprintf("%.2f / %.2f", r.Runs[0].EffectiveStrategy.ATRStopMult, r.Runs[0].EffectiveStrategy.ATRTrailMult), fmt.Sprintf("%.2f / %.2f", r.Runs[1].EffectiveStrategy.ATRStopMult, r.Runs[1].EffectiveStrategy.ATRTrailMult), fmt.Sprintf("%.2f / %.2f", r.Runs[2].EffectiveStrategy.ATRStopMult, r.Runs[2].EffectiveStrategy.ATRTrailMult), fmt.Sprintf("%.2f / %.2f", r.Runs[3].EffectiveStrategy.ATRStopMult, r.Runs[3].EffectiveStrategy.ATRTrailMult)},
		{"最大 ATR% / 最大 20 日涨幅", fmt.Sprintf("%.0f%% / %.0f%%", r.Runs[0].EffectiveStrategy.MaxATRPct*100, r.Runs[0].EffectiveStrategy.MaxRet20*100), fmt.Sprintf("%.0f%% / %.0f%%", r.Runs[1].EffectiveStrategy.MaxATRPct*100, r.Runs[1].EffectiveStrategy.MaxRet20*100), fmt.Sprintf("%.0f%% / %.0f%%", r.Runs[2].EffectiveStrategy.MaxATRPct*100, r.Runs[2].EffectiveStrategy.MaxRet20*100), fmt.Sprintf("%.0f%% / %.0f%%", r.Runs[3].EffectiveStrategy.MaxATRPct*100, r.Runs[3].EffectiveStrategy.MaxRet20*100)},
		{"最低成交额", fmt.Sprintf("%.0f 万元", r.Runs[0].EffectiveStrategy.MinAmount/1e4), fmt.Sprintf("%.0f 万元", r.Runs[1].EffectiveStrategy.MinAmount/1e4), fmt.Sprintf("%.0f 万元", r.Runs[2].EffectiveStrategy.MinAmount/1e4), fmt.Sprintf("%.0f 万元", r.Runs[3].EffectiveStrategy.MinAmount/1e4)},
		{"单行业权重上限 / 最多只数", fmt.Sprintf("%.0f%% / %d", r.Runs[0].EffectiveStrategy.MaxSectorWeight*100, r.Runs[0].EffectiveStrategy.MaxSectorCount), fmt.Sprintf("%.0f%% / %d", r.Runs[1].EffectiveStrategy.MaxSectorWeight*100, r.Runs[1].EffectiveStrategy.MaxSectorCount), fmt.Sprintf("%.0f%% / %d", r.Runs[2].EffectiveStrategy.MaxSectorWeight*100, r.Runs[2].EffectiveStrategy.MaxSectorCount), fmt.Sprintf("%.0f%% / %d", r.Runs[3].EffectiveStrategy.MaxSectorWeight*100, r.Runs[3].EffectiveStrategy.MaxSectorCount)},
		{"稳重模式额外过滤（画像/说明）", "无", "无", "PE/市值/ST/板块过滤未在回测中模拟", "仅剔除股票池 sz300750（唯一创业板/科创板/北交所标的）"},
	}
	b.WriteString(mdTable(modeHeaders, modeRows))

	// 生效策略参数（核心）；完整字段见 JSON effective_strategy。
	w("### 最终生效策略参数（核心；完整字段见 JSON 的 `effective_strategy`）\n\n")
	paramHeaders := []string{"参数", "风险模式", "平衡模式", "稳重模式", "稳重模式剔除创业板变体"}
	paramRows := [][]string{}
	add := func(label string, format func(strategyView) string) {
		paramRows = append(paramRows, []string{label,
			format(r.Runs[0].EffectiveStrategy), format(r.Runs[1].EffectiveStrategy),
			format(r.Runs[2].EffectiveStrategy), format(r.Runs[3].EffectiveStrategy)})
	}
	pct := func(v float64) string { return fmt.Sprintf("%.2f%%", v*100) }
	add("kind", func(s strategyView) string { return s.Kind })
	add("risk_per_trade_pct", func(s strategyView) string { return pct(s.RiskPerTradePct) })
	add("max_single_weight", func(s strategyView) string { return pct(s.MaxSingleWeight) })
	add("max_portfolio_heat", func(s strategyView) string { return pct(s.MaxPortfolioHeat) })
	add("max_positions", func(s strategyView) string { return fmt.Sprintf("%d", s.MaxPositions) })
	add("min_cash_pct", func(s strategyView) string { return pct(s.MinCashPct) })
	add("max_sector_weight", func(s strategyView) string { return fmt.Sprintf("%.0f%%", s.MaxSectorWeight*100) })
	add("max_sector_count", func(s strategyView) string { return fmt.Sprintf("%d", s.MaxSectorCount) })
	add("atr_stop_mult", func(s strategyView) string { return fmt.Sprintf("%.2f", s.ATRStopMult) })
	add("atr_trail_mult", func(s strategyView) string { return fmt.Sprintf("%.2f", s.ATRTrailMult) })
	add("take_profit_r", func(s strategyView) string { return fmt.Sprintf("%.2f", s.TakeProfitR) })
	add("partial_take_pct", func(s strategyView) string { return pct(s.PartialTakePct) })
	add("time_stop_days", func(s strategyView) string { return fmt.Sprintf("%d 日", s.TimeStopDays) })
	add("min_score", func(s strategyView) string { return fmt.Sprintf("%.0f", s.MinScore) })
	add("min_amount", func(s strategyView) string { return fmt.Sprintf("%.0f 万元", s.MinAmount/1e4) })
	add("max_atr_pct", func(s strategyView) string { return fmt.Sprintf("%.0f%%", s.MaxATRPct*100) })
	add("max_ret20", func(s strategyView) string { return fmt.Sprintf("%.0f%%", s.MaxRet20*100) })
	add("target_atr_pct", func(s strategyView) string { return fmt.Sprintf("%.1f%%", s.TargetATRPct*100) })
	add("max_liquidity_pct", func(s strategyView) string { return pct(s.MaxLiquidityPct) })
	add("fast_exit_seconds", func(s strategyView) string { return fmt.Sprintf("%d 秒", s.FastExitSeconds) })
	b.WriteString(mdTable(paramHeaders, paramRows))

	w("## 3. 核心指标对比\n\n")
	w("口径：收益/回撤/胜率为百分比；夏普为无风险利率 0 的日收益年化近似；盈亏比 = 盈利平仓总额 / 亏损平仓总额（无亏损平仓时显示 ∞）；换手 = 累计成交额 / 平均权益（PortfolioResult.Turnover）；基线 `PortfolioResult` 不单独返回累计成交额绝对值，因此本报告只列换手倍数；超额 = 策略区间收益 − 基准区间收益。\n\n")
	metricHeaders := []string{"指标", "风险模式", "平衡模式", "稳重模式", "稳重模式剔除创业板变体"}
	metricTableRows := make([][]string, 0)
	for _, mr := range metricRows(r.Runs[0].Metrics) {
		metricTableRows = append(metricTableRows, []string{mr.Label, mr.Value, "", "", ""})
	}
	for col, run := range r.Runs {
		rowsForRun := metricRows(run.Metrics)
		for i := range rowsForRun {
			metricTableRows[i][col+1] = rowsForRun[i].Value
		}
	}
	b.WriteString(mdTable(metricHeaders, metricTableRows))
	w("> 基准口径：前三列基准为 15 只等权买入持有（%s）；稳重剔除变体自身基准为 14 只等权买入持有（%s），其“基准收益（各自口径）/超额收益（各自口径）”不可与前三列直接横比；最后两行以统一的 15 只等权基准（%s）计算，可横向比较。\n\n",
		fmtSignedPct(r.Runs[0].Metrics.BenchmarkReturn), fmtSignedPct(r.Runs[3].Metrics.BenchmarkReturn), fmtSignedPct(r.Runs[0].Metrics.CommonBenchmarkReturn))

	w("### 股票池与基准口径\n\n")
	scopeRows := make([][]string, 0, len(r.Runs))
	for _, run := range r.Runs {
		scopeRows = append(scopeRows, []string{run.Label, fmt.Sprintf("%d 只", run.StockCount), strings.Join(run.ExcludedCodes, "、"), run.BenchmarkScope})
	}
	b.WriteString(mdTable([]string{"运行", "股票数", "剔除标的", "基准口径"}, scopeRows))

	w("## 4. 结论\n\n")
	for i, c := range r.Conclusions {
		w("%d. %s\n", i+1, c)
	}
	w("\n")

	w("## 5. 限制与边界\n\n")
	for i, lim := range r.Limitations {
		w("%d. %s\n", i+1, lim)
	}
	w("\n")

	w("## 6. 复现\n\n")
	w("```bash\ngo run ./cmd/riskeval -cache %s -config %s -out %s -json %s\n```\n\n", r.Data.CachePath, r.Config.Path, defaultOutPath, defaultJSONPath)
	w("- 工具只读缓存与配置，不改缓存/生产数据；运行时请确保 `pkg/backtest`、`pkg/strategy`、`cmd/backtest` 的参数语义未发生变化。\n")
	w("- 数据源指纹：缓存 SHA-256 `%s`；配置 SHA-256 `%s`。\n", r.Data.CacheSHA256, r.Config.SHA256)
	w("- 本报告由 `cmd/riskeval` 根据同一份 JSON 数据生成，Markdown 与 JSON 指标一致；`go test ./cmd/riskeval` 含一致性校验。\n")
	return b.String()
}

func printSummary(w io.Writer, r *report, opts options) {
	fmt.Fprintf(w, "数据缓存：%s（%d 只，%d 根/只，%d 字节，SHA-256 %s）\n", r.Data.CachePath, r.Data.StockCount, r.Data.BarsPerStock[r.Data.Stocks[0]], r.Data.CacheBytes, r.Data.CacheSHA256)
	fmt.Fprintf(w, "回测区间：%s ~ %s（%d 个交易日，预热 %d 根）；初始资金 %.0f；滑点 %.0f bps；参与率 %.2f%%\n",
		r.Data.BacktestStart, r.Data.BacktestEnd, r.Data.TradingDays, r.Data.Warmup, r.Execution.InitialCapital, r.Execution.SlippageBps, r.Execution.MaxParticipationPct*100)
	fmt.Fprintf(w, "策略：%s（%s）\n\n", r.Config.StrategyID, r.Config.StrategyName)
	fmt.Fprintf(w, "%-24s %8s %8s %8s %7s %7s %7s %8s %8s %8s\n", "运行", "区间收益", "年化", "最大回撤", "夏普", "胜率", "盈亏比", "交易/平仓", "换手", "相对15基准")
	for _, run := range r.Runs {
		m := run.Metrics
		fmt.Fprintf(w, "%-24s %+8.2f%% %+8.2f%% %8.2f%% %7.2f %6.2f%% %7s %5d/%-4d %7.2f %+8.2f%%\n",
			run.Label, m.TotalReturn*100, m.Annualized*100, m.MaxDrawdown*100, m.Sharpe, m.WinRate*100,
			fmtProfitFactor(m.ProfitFactor), m.TradeCount, m.ClosedTrades, m.Turnover, m.ExcessVsCommonBenchmark*100)
	}
	fmt.Fprintf(w, "\n报告：%s\nJSON：%s\n", opts.outPath, opts.jsonPath)
}

// ---------- 小工具 ----------

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func withoutCodes(codes []string, exclude []string) []string {
	if len(exclude) == 0 {
		return append([]string(nil), codes...)
	}
	skip := make(map[string]bool, len(exclude))
	for _, c := range exclude {
		skip[c] = true
	}
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		if !skip[c] {
			out = append(out, c)
		}
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
