// Command backtest 用真实日线跑组合策略回测，并输出带版本、参数与数据指纹的可复现报告。
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

const (
	generatorName    = "cmd/backtest"
	generatorVersion = "7.32.0" // 与 cmd/web 的 appVersion 保持一致；回测工具随主程序版本发布
	defaultOutDir    = "docs/backtests"
)

// options 是 CLI 参数集合。覆盖类参数仅 >0 时形成显式 override。
type options struct {
	ConfigPath    string
	Bars          int
	Warmup        int
	StartCash     float64
	OutDir        string
	CachePath     string
	Reuse         bool
	Label         string
	StrategyID    string
	Title         string
	Note          string
	Reference     string
	Snapshot      string
	Observations  []string
	BenchmarkMode string

	Risk        float64
	MinScore    float64
	MaxPos      int
	ATRStop     float64
	ATRTrail    float64
	TPR         float64
	TimeStop    int
	MinEV2      float64
	MinRR       float64
	SwingTarget float64
	T2Fail      float64
	MaxHold     int
	HoldScore   float64
}

// stringList 是可重复传入的字符串 flag（如多个 -observation）。
type stringList []string

func (s *stringList) String() string { return strings.Join(*s, "；") }
func (s *stringList) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return fmt.Errorf("值不能为空")
	}
	*s = append(*s, v)
	return nil
}

func parseOptions(args []string, stderr io.Writer) (*options, error) {
	fs := flag.NewFlagSet("backtest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	o := &options{}
	fs.StringVar(&o.ConfigPath, "config", "config.json", "配置文件（只读）")
	fs.IntVar(&o.Bars, "bars", 600, "每只股票拉取日线根数（仅拉取数据时使用）")
	fs.IntVar(&o.Warmup, "warmup", 120, "回测预热根数")
	fs.Float64Var(&o.StartCash, "cash", 1_000_000, "初始资金")
	fs.StringVar(&o.OutDir, "out", defaultOutDir, "报告输出目录（默认 docs/backtests，不再写 docs/V5.1.0_*）")
	fs.StringVar(&o.CachePath, "cache", "cache/backtest_dataset.json", "日线缓存文件")
	fs.BoolVar(&o.Reuse, "reuse", true, "复用已有日线缓存")
	fs.StringVar(&o.Label, "label", "", "报告文件名标签（默认 <日期>_<策略>_baseline|override；仅允许字母/数字/_-。）")
	fs.StringVar(&o.StrategyID, "strategy", "", "策略插件 ID（默认取 config.ai.strategy；为空则 swing_v1）")
	fs.StringVar(&o.Title, "title", "", "报告口径标题（如「P0-04a 语义修复后 · 当前规则基线」）")
	fs.StringVar(&o.Note, "note", "", "报告口径/参考差异说明（写入报告与 JSON baseline_note）")
	fs.StringVar(&o.Reference, "reference", "", "参考回测 JSON 路径（可选；生成「与评估参考（P0 前）差异」逐项对比）")
	fs.StringVar(&o.Snapshot, "snapshot", "", "代码快照指纹 JSON 路径（可选；写入报告代码快照指纹）")
	fs.Var((*stringList)(&o.Observations), "observation", "报告关键观察（可重复；写入差异/口径章节与 JSON key_observations）")
	fs.Float64Var(&o.Risk, "risk", 0, "覆盖单笔风险比例（如 0.01；仅 >0 生效）")
	fs.Float64Var(&o.MinScore, "min-score", 0, "覆盖最低入选评分（如 58；仅 >0 生效）")
	fs.IntVar(&o.MaxPos, "max-pos", 0, "覆盖最大持仓数（仅 >0 生效）")
	fs.Float64Var(&o.ATRStop, "atr-stop", 0, "覆盖初始止损 ATR 倍数（如 2.2；仅 >0 生效）")
	fs.Float64Var(&o.ATRTrail, "atr-trail", 0, "覆盖移动止损 ATR 倍数（仅 >0 生效）")
	fs.Float64Var(&o.TPR, "tp-r", 0, "覆盖最终止盈 R 倍数（同时覆盖 take_profit_r 与 run_winner_r；仅 >0 生效）")
	fs.IntVar(&o.TimeStop, "time-stop", 0, "覆盖时间止损天数（如 60；仅 >0 生效）")
	fs.Float64Var(&o.MinEV2, "min-ev2", 0, "覆盖 T+1 轮动 2 日期望收益下限（如 0.015；仅 >0 生效）")
	fs.Float64Var(&o.MinRR, "min-rr", 0, "覆盖 T+1 轮动 2 日盈亏比下限（如 2.0；仅 >0 生效）")
	fs.Float64Var(&o.SwingTarget, "swing-target", 0, "覆盖 T+1 轮动 2 日目标空间（如 0.08；仅 >0 生效）")
	fs.Float64Var(&o.T2Fail, "t2-fail", 0, "覆盖 T+2 未达预期退出阈值（如 0.005；仅 >0 生效）")
	fs.IntVar(&o.MaxHold, "max-hold", 0, "覆盖轮动仓最长持有交易日（仅 >0 生效）")
	fs.Float64Var(&o.HoldScore, "hold-score", 0, "覆盖强势保留最低 HoldScore（仅 >0 生效）")
	fs.StringVar(&o.BenchmarkMode, "benchmark", "pool", "基准口径：pool=股票池等权买入持有（默认），index=指数买入持有（使用缓存指数日线）")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("存在未识别的参数：%v", fs.Args())
	}
	return o, nil
}

// buildOverrides 将显式 >0 的 CLI flag 转为策略覆盖项；未传入或 <=0 的 flag 不形成覆盖。
func buildOverrides(o *options) (*strategy.Config, []overrideEntry, error) {
	if o.Risk < 0 || o.MinScore < 0 || o.MaxPos < 0 || o.ATRStop < 0 || o.ATRTrail < 0 || o.TPR < 0 || o.TimeStop < 0 || o.MinEV2 < 0 || o.MinRR < 0 {
		return nil, nil, fmt.Errorf("覆盖参数不能为负数")
	}
	if o.Risk > 0 && o.Risk > 0.05 {
		return nil, nil, fmt.Errorf("-risk=%.4g 超出有效范围 (0, 0.05]（策略归一化会把 >5%% 回退为默认 1.2%%）", o.Risk)
	}
	var ov strategy.Config
	entries := make([]overrideEntry, 0, 8)
	if o.Risk > 0 {
		ov.RiskPerTradePct = o.Risk
		entries = append(entries, overrideEntry{Flag: "-risk", Field: "risk_per_trade_pct", Value: o.Risk})
	}
	if o.MinScore > 0 {
		ov.MinScore = o.MinScore
		entries = append(entries, overrideEntry{Flag: "-min-score", Field: "min_score", Value: o.MinScore})
	}
	if o.MaxPos > 0 {
		ov.MaxPositions = o.MaxPos
		entries = append(entries, overrideEntry{Flag: "-max-pos", Field: "max_positions", Value: o.MaxPos})
	}
	if o.ATRStop > 0 {
		ov.ATRStopMult = o.ATRStop
		entries = append(entries, overrideEntry{Flag: "-atr-stop", Field: "atr_stop_mult", Value: o.ATRStop})
	}
	if o.ATRTrail > 0 {
		ov.ATRTrailMult = o.ATRTrail
		entries = append(entries, overrideEntry{Flag: "-atr-trail", Field: "atr_trail_mult", Value: o.ATRTrail})
	}
	if o.TPR > 0 {
		// swing_v1 的实际清仓阈值是 RunWinnerR（三段止盈③）；-tp-r 同时覆盖目标价与最终兑现 R，
		// 否则只改 TakeProfitR 不会改变卖出行为（历史报告曾因此出现“改了不生效”）。
		ov.TakeProfitR = o.TPR
		ov.RunWinnerR = o.TPR
		entries = append(entries,
			overrideEntry{Flag: "-tp-r", Field: "take_profit_r", Value: o.TPR},
			overrideEntry{Flag: "-tp-r", Field: "run_winner_r", Value: o.TPR},
		)
	}
	if o.TimeStop > 0 {
		ov.TimeStopDays = o.TimeStop
		entries = append(entries, overrideEntry{Flag: "-time-stop", Field: "time_stop_days", Value: o.TimeStop})
	}
	if o.MinEV2 > 0 {
		ov.MinEV2Pct = o.MinEV2
		entries = append(entries, overrideEntry{Flag: "-min-ev2", Field: "min_ev2_pct", Value: o.MinEV2})
	}
	if o.MinRR > 0 {
		ov.MinRR2 = o.MinRR
		entries = append(entries, overrideEntry{Flag: "-min-rr", Field: "min_rr2", Value: o.MinRR})
	}
	if o.SwingTarget > 0 {
		ov.SwingTargetPct = o.SwingTarget
		entries = append(entries, overrideEntry{Flag: "-swing-target", Field: "swing_target_pct", Value: o.SwingTarget})
	}
	if o.T2Fail > 0 {
		ov.T2FailPct = o.T2Fail
		entries = append(entries, overrideEntry{Flag: "-t2-fail", Field: "t2_fail_pct", Value: o.T2Fail})
	}
	if o.MaxHold > 0 {
		ov.MaxHoldDays = o.MaxHold
		entries = append(entries, overrideEntry{Flag: "-max-hold", Field: "max_hold_days", Value: o.MaxHold})
	}
	if o.HoldScore > 0 {
		ov.HoldMinScore = o.HoldScore
		entries = append(entries, overrideEntry{Flag: "-hold-score", Field: "hold_min_score", Value: o.HoldScore})
	}
	if len(entries) == 0 {
		return nil, entries, nil
	}
	return &ov, entries, nil
}

// resolveStrategyID 决定本次回测使用的策略插件与来源。
func resolveStrategyID(flagVal, cfgVal string) (id, source, requested string, err error) {
	if v := strings.TrimSpace(flagVal); v != "" {
		lv := strings.ToLower(v)
		if lv != "auto" && lv != "custom" && !strategy.PluginExists(v) {
			var avail []string
			for _, p := range strategy.ListPlugins() {
				avail = append(avail, p.ID)
			}
			return "", "", v, fmt.Errorf("未知策略插件 %q（可用：%s）", v, strings.Join(avail, ", "))
		}
		return strategy.ResolvePlugin(v).ID(), "flag", v, nil
	}
	if v := strings.TrimSpace(cfgVal); v != "" {
		return strategy.ResolvePlugin(v).ID(), "config.ai.strategy", v, nil
	}
	return strategy.ResolvePlugin("").ID(), "default", "", nil
}

// barData 是加载后的日线数据与缓存指纹。
type barData struct {
	Bars        map[string][]model.Bar
	Index       []model.Bar
	Names       map[string]string
	Sectors     map[string]string
	CacheSHA256 string
	CacheBytes  int64
	Reused      bool
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// loadBars 复用缓存（默认）或拉取并写缓存；始终返回缓存文件 SHA-256 与字节数。
func loadBars(o *options, cfg config.Config, codes []string, stdout io.Writer) (*barData, error) {
	indexCode := strings.TrimSpace(cfg.Market.IndexCode)
	if indexCode == "" {
		indexCode = "sh000300"
	}
	if o.Reuse && fileExists(o.CachePath) {
		raw, err := os.ReadFile(o.CachePath)
		if err != nil {
			return nil, fmt.Errorf("读取日线缓存 %s 失败: %w", o.CachePath, err)
		}
		var cached struct {
			Bars    map[string][]model.Bar `json:"bars"`
			Index   []model.Bar            `json:"index"`
			Names   map[string]string      `json:"names"`
			Sectors map[string]string      `json:"sectors"`
		}
		if err := json.Unmarshal(raw, &cached); err != nil {
			return nil, fmt.Errorf("解析日线缓存 %s 失败: %w", o.CachePath, err)
		}
		if len(cached.Index) == 0 {
			return nil, fmt.Errorf("日线缓存 %s 缺少指数数据", o.CachePath)
		}
		sha := sha256Hex(raw)
		fmt.Fprintf(stdout, "复用日线缓存：%s（%d 只 + %s，%d 字节，SHA-256 %s）\n", o.CachePath, len(cached.Bars), indexCode, len(raw), sha)
		return &barData{Bars: cached.Bars, Index: cached.Index, Names: cached.Names, Sectors: cached.Sectors, CacheSHA256: sha, CacheBytes: int64(len(raw)), Reused: true}, nil
	}

	gw := gateway.New()
	fmt.Fprintf(stdout, "拉取真实日线：%d 只股票 + %s，每只 %d 根\n", len(codes), indexCode, o.Bars)
	bars := map[string][]model.Bar{}
	for i, code := range codes {
		b, err := gw.GetBars(code, o.Bars)
		if err != nil || len(b) == 0 {
			fmt.Fprintf(stdout, "  [%d/%d] %s 失败: %v\n", i+1, len(codes), code, err)
			continue
		}
		bars[code] = b
		fmt.Fprintf(stdout, "  [%d/%d] %s %d 根 %s~%s\n", i+1, len(codes), code, len(b), b[0].Date, b[len(b)-1].Date)
	}
	indexBars, err := gw.GetBars(indexCode, o.Bars)
	if err != nil || len(indexBars) == 0 {
		return nil, fmt.Errorf("指数日线失败: %v", err)
	}
	fmt.Fprintf(stdout, "  %s %d 根 %s~%s\n", indexCode, len(indexBars), indexBars[0].Date, indexBars[len(indexBars)-1].Date)
	if err := os.MkdirAll(filepath.Dir(o.CachePath), 0755); err != nil {
		return nil, fmt.Errorf("创建缓存目录失败: %w", err)
	}
	if err := writeJSON(o.CachePath, map[string]any{"bars": bars, "index": indexBars}); err != nil {
		return nil, fmt.Errorf("写入日线缓存失败: %w", err)
	}
	raw, err := os.ReadFile(o.CachePath)
	if err != nil {
		return nil, fmt.Errorf("读取已写入缓存失败: %w", err)
	}
	sha := sha256Hex(raw)
	return &barData{Bars: bars, Index: indexBars, CacheSHA256: sha, CacheBytes: int64(len(raw)), Reused: false}, nil
}

// dataRange 统计有效股票池与指数的原始数据日期范围。
func dataRange(bars map[string][]model.Bar, index []model.Bar, codes []string) (start, end string) {
	upd := func(d string) {
		if d == "" {
			return
		}
		if start == "" || d < start {
			start = d
		}
		if end == "" || d > end {
			end = d
		}
	}
	for _, b := range index {
		upd(b.Date)
	}
	for _, c := range codes {
		for _, b := range bars[c] {
			upd(b.Date)
		}
	}
	return start, end
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "回测失败: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	o, err := parseOptions(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if o.StartCash <= 0 {
		return fmt.Errorf("-cash 必须大于 0")
	}

	cfg, err := config.Load(o.ConfigPath)
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	codes := cfg.EffectivePool()
	if len(codes) == 0 {
		return fmt.Errorf("候选池为空")
	}

	strategyID, strategySource, strategyRequested, err := resolveStrategyID(o.StrategyID, cfg.AI.Strategy)
	if err != nil {
		return err
	}
	overrides, entries, err := buildOverrides(o)
	if err != nil {
		return err
	}

	data, err := loadBars(o, cfg, codes, stdout)
	if err != nil {
		return err
	}

	effWarmup := o.Warmup
	if effWarmup < 60 {
		effWarmup = 120
	}
	validCodes := make([]string, 0, len(codes))
	for _, code := range codes {
		if len(data.Bars[code]) >= effWarmup+20 {
			validCodes = append(validCodes, code)
		}
	}
	if len(validCodes) == 0 {
		return fmt.Errorf("没有股票具备足够日线（需要至少 %d 根）", effWarmup+20)
	}
	sort.Strings(validCodes)

	names := map[string]string{}
	for k, v := range config.DefaultNames {
		names[k] = v
	}
	for k, v := range data.Names {
		names[k] = v
	}
	sectors := data.Sectors
	if len(sectors) == 0 {
		sectors = sectorsOf(validCodes)
	}
	ds := backtest.Dataset{
		Codes: validCodes, Names: names, Bars: data.Bars,
		Index: data.Index, Sectors: sectors,
	}
	execCfg := cfg.EffectiveExecution()
	pcfg := backtest.PortfolioConfig{
		StartCash: o.StartCash, Warmup: o.Warmup,
		SlippageBps:         execCfg.SlippageBps,
		MaxParticipationPct: execCfg.MaxParticipationPct,
		Strategy:            strategyParams(cfg),
		StrategyOverrides:   overrides,
		StrategyID:          strategyID,
		Game:                cfg.EffectiveGame(),
		BenchmarkMode:       o.BenchmarkMode,
	}
	eff := backtest.EffectiveStrategy(pcfg)
	// 防止显式覆盖被策略归一化静默回退：RunWinnerR <= SecondTakeR 时会被重置为默认 2.8。
	if o.TPR > 0 && o.TPR <= eff.SecondTakeR {
		return fmt.Errorf("-tp-r=%.2f 必须大于当前生效的二段止盈阈值 second_take_r=%.2f，否则最终止盈 R 会被策略归一化回退为默认值", o.TPR, eff.SecondTakeR)
	}

	res, err := backtest.RunPortfolio(ds, pcfg)
	if err != nil {
		return fmt.Errorf("回测失败: %w", err)
	}

	generatedAt := time.Now()
	label := strings.TrimSpace(o.Label)
	if label == "" {
		label = defaultLabel(strategyID, len(entries) > 0, generatedAt)
	}
	mdPath, jsonPath, err := reportPaths(o.OutDir, label)
	if err != nil {
		return err
	}
	label, _ = sanitizeLabel(label)

	indexCode := strings.TrimSpace(cfg.Market.IndexCode)
	if indexCode == "" {
		indexCode = "sh000300"
	}
	dataStart, dataEnd := dataRange(data.Bars, data.Index, validCodes)
	barsPerStock := make(map[string]int, len(validCodes))
	for _, c := range validCodes {
		barsPerStock[c] = len(data.Bars[c])
	}
	dsMeta := datasetMeta{
		CachePath: o.CachePath, CacheSHA256: data.CacheSHA256, CacheBytes: data.CacheBytes, CacheReused: data.Reused,
		ConfigPath: o.ConfigPath, IndexCode: indexCode, IndexBars: len(data.Index),
		PoolConfigured: len(codes), StockCount: len(validCodes), Stocks: validCodes, BarsPerStock: barsPerStock,
		DataStart: dataStart, DataEnd: dataEnd, Warmup: effWarmup,
		BacktestStart: res.StartDate, BacktestEnd: res.EndDate, TradingDays: res.TradingDays,
	}
	benchmarkLabel := fmt.Sprintf("%d 只股票池等权买入持有（首日收盘等权建仓、不调仓、不计成本）", len(validCodes))
	benchmarkMethod := "benchmarkEquity：首日收盘等权买入并持有至回测结束；仅作等权基准，非沪深300等宽基指数"
	if res.BenchmarkMode == "index" {
		benchmarkLabel = fmt.Sprintf("指数 %s 买入持有（首日收盘归一化、不计成本）", indexCode)
		benchmarkMethod = "indexBenchmarkEquity：Dataset.Index 单指数收盘价归一化买入持有（宽基指数基准）"
	}
	execMeta := executionMeta{
		InitialCapital: o.StartCash, SlippageBps: execCfg.SlippageBps, MaxParticipationPct: execCfg.MaxParticipationPct,
		SignalTiming: "T 日收盘后生成 T+1 交易计划", FillTiming: "T+1 开盘价撮合（买入价上浮、卖出价下调滑点）",
		CommissionRate: matching.CommissionRate, MinCommission: matching.MinCommission,
		StampTaxRate: matching.StampTaxRate, TransferFeeRate: matching.TransferFeeRate,
		Benchmark: benchmarkLabel, BenchmarkMethod: benchmarkMethod,
	}
	view := viewStrategy(eff)
	paramsHash := paramsSHA256(view)
	plugin := strategy.ResolvePlugin(strategyID)
	overridesList := entries
	if overridesList == nil {
		overridesList = []overrideEntry{}
	}
	var refCmp *referenceComparison
	if p := strings.TrimSpace(o.Reference); p != "" {
		refCmp, err = loadReferenceComparison(p, res)
		if err != nil {
			return err
		}
	}
	var snap *codeSnapshot
	if p := strings.TrimSpace(o.Snapshot); p != "" {
		snap, err = loadCodeSnapshot(p)
		if err != nil {
			return err
		}
	}
	rep := &savedReport{
		PortfolioResult:     res,
		Label:               label,
		Title:               strings.TrimSpace(o.Title),
		GeneratedAt:         generatedAt.Format("2006-01-02 15:04:05 -07:00"),
		Generator:           generatorName,
		GeneratorVersion:    generatorVersion,
		StrategyRequested:   strategyRequested,
		StrategySource:      strategySource,
		StrategyName:        plugin.Name(),
		StrategyDescription: plugin.Description(),
		StrategyImpl:        fmt.Sprintf("pkg/strategy 内置插件 `%s`（Plugin.Apply 语义；%s）", strategyID, plugin.Name()),
		ParamsSHA256:        paramsHash,
		EffectiveStrategy:   view,
		Overrides:           overridesList,
		Dataset:             dsMeta,
		Execution:           execMeta,
		BaselineNote:        strings.TrimSpace(o.Note),
		KeyObservations:     append([]string(nil), o.Observations...),
		ReferenceComparison: refCmp,
		CodeSnapshot:        snap,
		ReproduceCommand:    reproduceCommand(o, strategyID, label),
		Disclaimer:          reportDisclaimer,
	}
	rep.Limitations = buildLimitations(dsMeta, view)

	if err := os.MkdirAll(filepath.Dir(mdPath), 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}
	jsonBytes, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化报告 JSON 失败: %w", err)
	}
	if err := os.WriteFile(jsonPath, append(jsonBytes, '\n'), 0644); err != nil {
		return fmt.Errorf("写 JSON 报告失败: %w", err)
	}
	md := buildReportMarkdown(rep)
	if err := os.WriteFile(mdPath, []byte(md), 0644); err != nil {
		return fmt.Errorf("写 Markdown 报告失败: %w", err)
	}

	// 控制台摘要（同时便于把命令输出留档）。
	if rep.Title != "" {
		fmt.Fprintf(stdout, "\n报告口径：%s\n", rep.Title)
	}
	fmt.Fprintf(stdout, "\n策略：%s（%s）｜参数 SHA-256：%s｜覆盖：%s\n", strategyID, plugin.Name(), paramsHash[:12], overrideSummary(entries))
	fmt.Fprintf(stdout, "生效参数：风险 %s｜初始止损 %s×ATR｜移动 %s×ATR｜止盈 %s/%s/%s｜时间止损 %d 日｜最低分 %s｜最大持仓 %d\n",
		fmtWeightPct(eff.RiskPerTradePct), fmtMult(eff.ATRStopMult), fmtMult(eff.ATRTrailMult),
		fmtR(eff.FirstTakeR), fmtR(eff.SecondTakeR), fmtR(eff.RunWinnerR), eff.TimeStopDays, fmtTrim(eff.MinScore, 2), eff.MaxPositions)
	fmt.Fprintf(stdout, "\n回测完成：%s ~ %s，%d 个交易日\n", res.StartDate, res.EndDate, res.TradingDays)
	fmt.Fprintf(stdout, "总收益 %s，年化 %s，最大回撤 %s，夏普 %s\n", fmtPct(res.TotalReturn), fmtPct(res.Annualized), fmtPct(res.MaxDrawdown), fmtTrim(res.Sharpe, 2))
	fmt.Fprintf(stdout, "基准收益 %s，超额 %s，交易 %d 笔，平仓 %d 笔，胜率 %s，盈亏比 %s，平均持有 %s 日，换手 %s 倍，拒绝 %d\n",
		fmtPct(res.BenchmarkReturn), fmtPct(res.ExcessReturn), res.TradeCount, res.ClosedTrades,
		fmtTrim(res.WinRate*100, 1)+"%", fmtProfitFactor(res.ProfitFactor), fmtTrim(res.AvgHoldDays, 1), fmtTrim(res.Turnover, 2), res.RejectCount)
	minHeld, maxHeld, n := backtest.TimeStopHeldDaysRange(res.RoundTrips)
	fmt.Fprintf(stdout, "时间止损 %d 笔（原因声明持有 %d~%d 日，早于阈值 %d 日违规 %d 笔）\n",
		n, minHeld, maxHeld, eff.TimeStopDays, backtest.TimeStopViolations(res.RoundTrips, eff.TimeStopDays))
	for _, y := range res.Yearly {
		fmt.Fprintf(stdout, "  %s: 策略 %s / 基准 %s（%d 交易日）\n", y.Year, fmtSignedPct(y.StrategyReturn), fmtSignedPct(y.BenchmarkReturn), y.Days)
	}
	for _, e := range res.ExitAttribution {
		fmt.Fprintf(stdout, "  %-8s n=%3d win=%5s avgRet=%s avgDays=%s\n", e.Reason, e.Count, fmtTrim(e.WinRate*100, 1)+"%", fmtSignedPct(e.AvgReturnPct), fmtTrim(e.AvgDays, 1))
	}
	if refCmp != nil {
		for _, m := range refCmp.Metrics {
			if m.Key == "total_return" || m.Key == "trade_count" || m.Key == "reject_count" {
				fmt.Fprintf(stdout, "参考对比 %s：当前 %s / 参考 %s（%s）\n", m.Label, fmtMetricValue(m.Kind, m.Current), fmtMetricValue(m.Kind, m.Reference), fmtMetricDelta(m.Kind, m.Delta))
			}
		}
	}
	fmt.Fprintf(stdout, "报告：%s\n      %s\n", mdPath, jsonPath)
	return nil
}

func overrideSummary(entries []overrideEntry) string {
	if len(entries) == 0 {
		return "无"
	}
	parts := make([]string, 0, len(entries))
	for _, e := range entries {
		parts = append(parts, fmt.Sprintf("%s=%s", e.Flag, fmtAnyValue(e.Value)))
	}
	return strings.Join(parts, ", ")
}

// reproduceCommand 生成可复现本次回测的完整命令（包含标签与显式覆盖项）。
func reproduceCommand(o *options, strategyID, label string) string {
	tokens := []string{"go", "run", "./cmd/backtest"}
	add := func(k, v string) { tokens = append(tokens, k, quoteArg(v)) }
	add("-config", o.ConfigPath)
	add("-cache", o.CachePath)
	tokens = append(tokens, "-reuse="+strconv.FormatBool(o.Reuse))
	add("-bars", strconv.Itoa(o.Bars))
	add("-warmup", strconv.Itoa(o.Warmup))
	add("-cash", strconv.FormatFloat(o.StartCash, 'f', -1, 64))
	add("-out", o.OutDir)
	add("-strategy", strategyID)
	add("-label", label)
	if o.Title != "" {
		add("-title", o.Title)
	}
	if o.Note != "" {
		add("-note", o.Note)
	}
	if o.Reference != "" {
		add("-reference", o.Reference)
	}
	if o.Snapshot != "" {
		add("-snapshot", o.Snapshot)
	}
	for _, obs := range o.Observations {
		add("-observation", obs)
	}
	if o.Risk > 0 {
		add("-risk", strconv.FormatFloat(o.Risk, 'f', -1, 64))
	}
	if o.MinScore > 0 {
		add("-min-score", strconv.FormatFloat(o.MinScore, 'f', -1, 64))
	}
	if o.MaxPos > 0 {
		add("-max-pos", strconv.Itoa(o.MaxPos))
	}
	if o.ATRStop > 0 {
		add("-atr-stop", strconv.FormatFloat(o.ATRStop, 'f', -1, 64))
	}
	if o.ATRTrail > 0 {
		add("-atr-trail", strconv.FormatFloat(o.ATRTrail, 'f', -1, 64))
	}
	if o.TPR > 0 {
		add("-tp-r", strconv.FormatFloat(o.TPR, 'f', -1, 64))
	}
	if o.TimeStop > 0 {
		add("-time-stop", strconv.Itoa(o.TimeStop))
	}
	return strings.Join(tokens, " ")
}

func quoteArg(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t\"'") {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return s
}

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

func sectorsOf(codes []string) map[string]string {
	m := map[string]string{
		"sh600519": "白酒", "sz000858": "白酒", "sh601318": "保险", "sh600036": "银行",
		"sz000001": "银行", "sh601398": "银行", "sh600276": "医药", "sz000333": "家电",
		"sz000651": "家电", "sz002594": "新能源车", "sz300750": "锂电", "sh600900": "电力",
		"sh601899": "有色", "sz002415": "安防", "sh600887": "食品饮料",
	}
	out := map[string]string{}
	for _, c := range codes {
		if s := m[c]; s != "" {
			out[c] = s
		} else {
			out[c] = "未分类:" + c
		}
	}
	return out
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
