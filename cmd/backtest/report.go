package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/strategy"
)

// overrideEntry 记录一条显式 CLI 覆盖，用于报告展示与 JSON 追溯。
type overrideEntry struct {
	Flag  string `json:"flag"`
	Field string `json:"field"`
	Value any    `json:"value"`
}

// strategyParamsView 是 strategy.Config 的 snake_case 报告视图，保证 JSON 字段稳定可读。
type strategyParamsView struct {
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

func viewStrategy(c strategy.Config) strategyParamsView {
	return strategyParamsView{
		Kind:             c.Kind,
		MaxPositions:     c.MaxPositions,
		MaxSingleWeight:  c.MaxSingleWeight,
		MaxSectorWeight:  c.MaxSectorWeight,
		MaxSectorCount:   c.MaxSectorCount,
		MinCashPct:       c.MinCashPct,
		RiskPerTradePct:  c.RiskPerTradePct,
		MaxPortfolioHeat: c.MaxPortfolioHeat,
		ATRStopMult:      c.ATRStopMult,
		ATRTrailMult:     c.ATRTrailMult,
		TakeProfitR:      c.TakeProfitR,
		PartialTakePct:   c.PartialTakePct,
		FirstTakeR:       c.FirstTakeR,
		SecondTakeR:      c.SecondTakeR,
		FirstTakePct:     c.FirstTakePct,
		SecondTakePct:    c.SecondTakePct,
		BreakevenR:       c.BreakevenR,
		TrailActivateR:   c.TrailActivateR,
		RunWinnerR:       c.RunWinnerR,
		TimeStopDays:     c.TimeStopDays,
		FastExitSeconds:  c.FastExitSeconds,
		MinScore:         c.MinScore,
		MinAmount:        c.MinAmount,
		MinPrice:         c.MinPrice,
		MaxATRPct:        c.MaxATRPct,
		MaxRet20:         c.MaxRet20,
		TargetATRPct:     c.TargetATRPct,
		MaxLiquidityPct:  c.MaxLiquidityPct,
	}
}

// paramsSHA256 返回生效参数的稳定 SHA-256（canonical snake_case JSON，字段顺序固定）。
func paramsSHA256(v strategyParamsView) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// datasetMeta 记录回测数据来源、范围与缓存指纹，保证报告可追溯。
type datasetMeta struct {
	CachePath      string         `json:"cache_path"`
	CacheSHA256    string         `json:"cache_sha256"`
	CacheBytes     int64          `json:"cache_bytes"`
	CacheReused    bool           `json:"cache_reused"`
	ConfigPath     string         `json:"config_path"`
	IndexCode      string         `json:"index_code"`
	IndexBars      int            `json:"index_bars"`
	PoolConfigured int            `json:"pool_configured"`
	StockCount     int            `json:"stock_count"`
	Stocks         []string       `json:"stocks"`
	BarsPerStock   map[string]int `json:"bars_per_stock"`
	DataStart      string         `json:"data_start"`
	DataEnd        string         `json:"data_end"`
	Warmup         int            `json:"warmup"`
	BacktestStart  string         `json:"backtest_start"`
	BacktestEnd    string         `json:"backtest_end"`
	TradingDays    int            `json:"trading_days"`
}

// executionMeta 记录撮合、费用与基准假设。
type executionMeta struct {
	InitialCapital      float64 `json:"initial_capital"`
	SlippageBps         float64 `json:"slippage_bps"`
	MaxParticipationPct float64 `json:"max_participation_pct"`
	SignalTiming        string  `json:"signal_timing"`
	FillTiming          string  `json:"fill_timing"`
	CommissionRate      float64 `json:"commission_rate"`
	MinCommission       float64 `json:"min_commission"`
	StampTaxRate        float64 `json:"stamp_tax_rate"`
	TransferFeeRate     float64 `json:"transfer_fee_rate"`
	Benchmark           string  `json:"benchmark"`
	BenchmarkMethod     string  `json:"benchmark_method"`
}

// codeSnapshotFile 是代码快照中的单文件指纹。
type codeSnapshotFile struct {
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
	Bytes   int64  `json:"bytes"`
	Tracked bool   `json:"tracked"`
}

// codeSnapshot 记录生成报告时的代码快照指纹（HEAD、diff 指纹、相关文件哈希）。
type codeSnapshot struct {
	GeneratedAt string             `json:"generated_at"`
	GitHead     string             `json:"git_head"`
	GitBranch   string             `json:"git_branch,omitempty"`
	Scope       string             `json:"scope"`
	DiffFile    string             `json:"diff_file"`
	DiffSHA256  string             `json:"diff_sha256"`
	DiffStat    string             `json:"diff_stat"`
	Files       []codeSnapshotFile `json:"files"`
	Untracked   []string           `json:"untracked_files"`
	Note        string             `json:"note,omitempty"`
}

// metricDiff 是两个回测口径之间的单项指标差异。
type metricDiff struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Kind      string  `json:"kind"` // pct | ratio | int
	Current   float64 `json:"current"`
	Reference float64 `json:"reference"`
	Delta     float64 `json:"delta"`
}

// referenceComparison 记录与参考回测（如评估参考/HEAD gate 锚点）的逐项对比。
type referenceComparison struct {
	ReferencePath        string       `json:"reference_path"`
	ReferenceSHA256      string       `json:"reference_sha256"`
	ReferenceLabel       string       `json:"reference_label"`
	ReferenceTitle       string       `json:"reference_title,omitempty"`
	ReferenceStrategyID  string       `json:"reference_strategy_id"`
	ReferenceGeneratedAt string       `json:"reference_generated_at"`
	Metrics              []metricDiff `json:"metrics"`
}

// savedReport 是落盘 JSON 的结构：内嵌 PortfolioResult 平铺指标字段（兼容旧消费者），
// 另附可复现所需的标签、生成时间、参数、数据哈希与限制说明。
type savedReport struct {
	*backtest.PortfolioResult
	Label               string               `json:"label"`
	Title               string               `json:"title,omitempty"`
	GeneratedAt         string               `json:"generated_at"`
	Generator           string               `json:"generator"`
	GeneratorVersion    string               `json:"generator_version"`
	StrategyRequested   string               `json:"strategy_requested"`
	StrategySource      string               `json:"strategy_source"`
	StrategyName        string               `json:"strategy_name"`
	StrategyDescription string               `json:"strategy_description"`
	StrategyImpl        string               `json:"strategy_impl"`
	ParamsSHA256        string               `json:"params_sha256"`
	EffectiveStrategy   strategyParamsView   `json:"effective_strategy"`
	Overrides           []overrideEntry      `json:"overrides"`
	Dataset             datasetMeta          `json:"dataset"`
	Execution           executionMeta        `json:"execution"`
	BaselineNote        string               `json:"baseline_note,omitempty"`
	KeyObservations     []string             `json:"key_observations,omitempty"`
	ReferenceComparison *referenceComparison `json:"reference_comparison,omitempty"`
	CodeSnapshot        *codeSnapshot        `json:"code_snapshot,omitempty"`
	ReproduceCommand    string               `json:"reproduce_command"`
	Limitations         []string             `json:"limitations"`
	Disclaimer          string               `json:"disclaimer"`
}

// 报告/文档中的统一免责声明。
const reportDisclaimer = "本报告仅用于内部研究与策略验收，是基于历史日线的日线级事后回测，不构成投资建议，不承诺任何未来收益；历史回测表现不代表未来表现。"

// buildLimitations 生成与本次数据范围相关的已知限制清单。
func buildLimitations(ds datasetMeta, eff strategyParamsView) []string {
	indexNote := ds.IndexCode
	if indexNote == "" {
		indexNote = "指数"
	}
	sample := "核心蓝筹"
	if len(ds.Stocks) > 0 {
		sample = ds.Stocks[0] + " 等"
	}
	return []string{
		fmt.Sprintf("样本仅覆盖 %d 只核心蓝筹（%s），非全市场样本，存在明显的选择偏差与幸存者偏差，结论不能外推到全 A 股或未来收益。", ds.StockCount, sample),
		fmt.Sprintf("回测区间仅 %s ~ %s（%d 个交易日），覆盖市况有限；属于样本内回测，未做 walk-forward、样本外或锁定 holdout 验证，也未做参数邻域稳健性检验。", ds.BacktestStart, ds.BacktestEnd, ds.TradingDays),
		"日线数据来自本地缓存，数据源的复权口径、停牌/退市处理未独立审计；无分钟线、集合竞价、盘口、资金流与历史 ST/退市样本。",
		"撮合以次日开盘价 + 固定滑点 + 成交量参与率上限近似，未建模冲击成本、排队、停牌与涨跌停打开过程；涨跌停/无报价按日线价格近似拒单，可能与真实成交存在偏差。",
		fmt.Sprintf("基准为 %d 只股票池的等权买入持有（首日收盘等权建仓、不调仓、不计成本），并非沪深300等宽基指数；%s 仅用于市况识别。", ds.StockCount, indexNote),
		"成本为按累计成交额与名义费率的一阶粗估，未逐笔核对最低佣金、买卖笔数结构与成交价滑点，和撮合层实际逐笔扣费可能存在差异。",
		fmt.Sprintf("时间止损（%d 日）、趋势破位、动能衰竭、分批止盈等均按日线收盘价近似判定，存在隔夜跳空与次日开盘滑点风险；实盘盘中 %d 秒快速退出在日线回测中不可复现。", eff.TimeStopDays, eff.FastExitSeconds),
		"参数为策略插件默认值或显式覆盖值，未做参数寻优；覆盖参数若与策略内部归一化规则冲突会被拒绝或回退（CLI 已做基础校验）。",
		"策略没有独立 semver，以 strategy_id + 生效参数 SHA-256 + 代码版本标识；后续策略代码或参数变更会改变回测结果。",
		"旧 docs/V5.1.0_BACKTEST* 报告生成于时钟缺陷与覆盖失效版本（且为旧策略参数/旧退出逻辑），与本报告口径不同，不可混用；本报告不会覆盖旧文件。",
	}
}

// ---- 文本格式化辅助 ----

func fmtTrim(v float64, decimals int) string {
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "-0" {
		return "0"
	}
	return s
}

func fmtPct(v float64) string {
	return fmt.Sprintf("%.2f%%", v*100)
}

// fmtRatePct 用于展示佣金/过户费等低费率，保留至 0.001% 精度避免四舍五入成 0.00%。
func fmtRatePct(v float64) string {
	return fmtTrim(v*100, 4) + "%"
}

func fmtSignedPct(v float64) string {
	return fmt.Sprintf("%+.2f%%", v*100)
}

func fmtWeightPct(v float64) string {
	return fmtTrim(v*100, 2) + "%"
}

func fmtR(v float64) string {
	return fmtTrim(v, 2) + "R"
}

func fmtMult(v float64) string {
	return fmtTrim(v, 2)
}

func fmtAmountSlim(v float64) string {
	return fmtTrim(v, 0)
}

// formatMoney 千分位整数金额。
func formatMoney(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%.0f", v)
	n := len(s)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	first := n % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(s[:first])
	for i := first; i < n; i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func fmtAnyValue(v any) string {
	switch x := v.(type) {
	case float64:
		return fmtTrim(x, 4)
	case int:
		return strconv.Itoa(x)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func kindLabel(kind string) string {
	switch kind {
	case strategy.KindSwing:
		return "swing（短线波段）"
	case strategy.KindTrend:
		return "trend（趋势跟随）"
	case strategy.KindBreakout:
		return "breakout（放量突破）"
	case strategy.KindReversion:
		return "reversion（超跌反转）"
	case strategy.KindDividend:
		return "dividend（低波红利）"
	case strategy.KindEvent:
		return "event（事件脉冲）"
	default:
		return kind
	}
}

func strategySourceLabel(src string) string {
	switch src {
	case "flag":
		return "-strategy 显式指定"
	case "config.ai.strategy":
		return "config.ai.strategy（未传 -strategy）"
	case "default":
		return "默认策略（未传 -strategy 且 config.ai.strategy 为空）"
	default:
		return src
	}
}

// buildReportMarkdown 生成完整 Markdown 报告。
func buildReportMarkdown(r *savedReport) string {
	if r == nil || r.PortfolioResult == nil {
		return "# AI 股灵策略回测报告\n\n（无结果数据）\n"
	}
	eff := r.EffectiveStrategy
	var b strings.Builder
	write := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	write("# AI 股灵策略回测报告：`%s`\n\n", r.Label)
	if r.Title != "" {
		write("> **报告口径**：%s\n\n", r.Title)
	}
	write("- 报告标签：`%s`\n", r.Label)
	write("- 生成时间：%s\n", r.GeneratedAt)
	write("- 生成器：`%s`（AI 股灵 v%s）\n", r.Generator, r.GeneratorVersion)
	write("- 策略：`%s`（%s）；生效参数 SHA-256：`%s`\n", r.StrategyID, r.StrategyName, r.ParamsSHA256)
	write("- 策略来源：%s", strategySourceLabel(r.StrategySource))
	if r.StrategyRequested != "" && r.StrategyRequested != r.StrategyID {
		write("（请求 `%s`，解析为 `%s`）", r.StrategyRequested, r.StrategyID)
	}
	write("\n")
	write("- 策略实现：%s\n", r.StrategyImpl)
	if len(r.Overrides) == 0 {
		write("- 参数覆盖：无（未传入任何覆盖 flag；全部取 `%s` 插件基线）\n", r.StrategyID)
	} else {
		var ov []string
		for _, e := range r.Overrides {
			ov = append(ov, fmt.Sprintf("`%s`→`%s`=%s", e.Flag, e.Field, fmtAnyValue(e.Value)))
		}
		write("- 参数覆盖：%s\n", strings.Join(ov, "；"))
	}
	write("- 数据缓存：`%s`（%d 字节，SHA-256 `%s`，reuse=%v）\n", r.Dataset.CachePath, r.Dataset.CacheBytes, r.Dataset.CacheSHA256, r.Dataset.CacheReused)
	write("- 数据区间：%s ~ %s（原始缓存区间；每只股票 %s 根，共 %d 只；指数 %s %d 根）\n",
		r.Dataset.DataStart, r.Dataset.DataEnd, barsRangeText(r.Dataset.BarsPerStock), r.Dataset.StockCount, r.Dataset.IndexCode, r.Dataset.IndexBars)
	write("- 回测区间：%s ~ %s，%d 个交易日；预热 %d 根日线\n", r.StartDate, r.EndDate, r.TradingDays, r.Dataset.Warmup)
	write("- 股票池（%d 只，配置池 %d 只）：%s\n", r.Dataset.StockCount, r.Dataset.PoolConfigured, strings.Join(r.Dataset.Stocks, "、"))
	write("- 初始资金：%s 元；期末权益：%s 元\n", formatMoney(r.InitialCapital), formatMoney(r.FinalEquity))
	write("- 基准：%s；%s 仅用于市况识别\n\n", r.Execution.Benchmark, r.Dataset.IndexCode)

	if r.ReferenceComparison != nil {
		rc := r.ReferenceComparison
		write("## 与评估参考（P0 前）差异\n\n")
		write("- 参考文件：`%s`（SHA-256 `%s`）\n", rc.ReferencePath, rc.ReferenceSHA256)
		write("- 参考标签：`%s`；参考策略：`%s`；参考生成时间：%s\n", rc.ReferenceLabel, rc.ReferenceStrategyID, rc.ReferenceGeneratedAt)
		if rc.ReferenceTitle != "" {
			write("- 参考口径：%s\n", rc.ReferenceTitle)
		}
		write("\n| 指标 | 当前口径 | 参考口径（P0 前） | 差异 |\n|---|---:|---:|---:|\n")
		for _, m := range rc.Metrics {
			write("| %s | %s | %s | %s |\n", m.Label, fmtMetricValue(m.Kind, m.Current), fmtMetricValue(m.Kind, m.Reference), fmtMetricDelta(m.Kind, m.Delta))
		}
		write("\n")
		if r.BaselineNote != "" {
			write("%s\n\n", r.BaselineNote)
		}
		writeKeyObservations(&b, r.KeyObservations)
		write("说明：当前口径与参考口径使用同一份数据缓存、同一回测器修复（时钟注入、参数覆盖、报告版本化）与同一策略参数（无覆盖）；差异原因见上段与代码快照指纹，不是策略参数寻优。\n\n")
	} else if r.BaselineNote != "" || len(r.KeyObservations) > 0 {
		write("## 口径说明\n\n")
		if r.BaselineNote != "" {
			write("%s\n\n", r.BaselineNote)
		}
		writeKeyObservations(&b, r.KeyObservations)
	}

	write("## 核心结果\n\n")
	write("| 指标 | 策略 | 等权基准 |\n|---|---:|---:|\n")
	write("| 区间收益 | %s | %s |\n", fmtPct(r.TotalReturn), fmtPct(r.BenchmarkReturn))
	write("| 年化收益 | %s | - |\n", fmtPct(r.Annualized))
	write("| 最大回撤 | %s | %s |\n", fmtPct(r.MaxDrawdown), fmtPct(r.BenchmarkMaxDD))
	write("| 夏普比率 | %s | - |\n", fmtTrim(r.Sharpe, 2))
	write("| 超额收益 | %s | - |\n", fmtPct(r.ExcessReturn))
	write("| 期末权益 | %s 元 | - |\n", formatMoney(r.FinalEquity))
	write("| 交易笔数（买卖合计） | %d | - |\n", r.TradeCount)
	write("| 已平仓笔数（RoundTrip） | %d | - |\n", r.ClosedTrades)
	write("| 胜率 | %s | - |\n", fmtTrim(r.WinRate*100, 1)+"%")
	write("| 盈亏比 | %s | - |\n", fmtProfitFactor(r.ProfitFactor))
	write("| 平均持有天数 | %s | - |\n", fmtTrim(r.AvgHoldDays, 1))
	write("| 换手倍数（累计成交额/平均权益） | %s 倍 | - |\n", fmtTrim(r.Turnover, 2))
	write("| 累计成交额 | %s 元 | - |\n", formatMoney(r.TurnoverAmount))
	write("| 风控/撮合拒绝 | %d | - |\n", r.RejectCount)
	write("| 时间止损早于阈值违规 | %d 笔 | - |\n\n", backtest.TimeStopViolations(r.RoundTrips, eff.TimeStopDays))

	write("## 参数覆盖与生效值\n\n")
	if len(r.Overrides) == 0 {
		write("本次未传入任何覆盖 flag，全部参数取自插件 `%s` 的 `Plugin.Apply` 基线。\n\n", r.StrategyID)
	} else {
		write("显式覆盖项（在 `Plugin.Apply` 之后应用，仅 >0 的显式 flag 生效）：\n\n")
		write("| Flag | 字段 | 覆盖值 |\n|---|---|---:|\n")
		for _, e := range r.Overrides {
			write("| `%s` | `%s` | %s |\n", e.Flag, e.Field, fmtAnyValue(e.Value))
		}
		write("\n")
	}
	write("参数优先级：`strategy.DefaultConfig` < 配置/调用基线 < `Plugin.Apply`（插件硬编码）< 显式覆盖。覆盖在插件之后生效，因此不会再被插件写回；默认无覆盖时与旧 `RunPlugin` 的插件语义一致。\n\n")

	write("### 仓位与风险参数\n\n| 参数 | 字段 | 生效值 |\n|---|---|---:|\n")
	write("| 策略族 | `kind` | %s |\n", kindLabel(eff.Kind))
	write("| 最大持仓数 | `max_positions` | %d 只 |\n", eff.MaxPositions)
	write("| 单票最大权重 | `max_single_weight` | %s |\n", fmtWeightPct(eff.MaxSingleWeight))
	write("| 单行业权重上限 | `max_sector_weight` | %s |\n", fmtWeightPct(eff.MaxSectorWeight))
	write("| 单行业最多持仓 | `max_sector_count` | %d 只 |\n", eff.MaxSectorCount)
	write("| 最低现金比例 | `min_cash_pct` | %s |\n", fmtWeightPct(eff.MinCashPct))
	write("| 单笔风险占权益 | `risk_per_trade_pct` | %s |\n", fmtWeightPct(eff.RiskPerTradePct))
	write("| 组合在险上限 | `max_portfolio_heat` | %s |\n", fmtWeightPct(eff.MaxPortfolioHeat))
	write("| 波动率目标 | `target_atr_pct` | %s（风险缩放 0.65–1.35） |\n", fmtWeightPct(eff.TargetATRPct))
	write("| 单票成交额占比上限 | `max_liquidity_pct` | %s |\n\n", fmtWeightPct(eff.MaxLiquidityPct))

	write("### 入场与评分参数\n\n| 参数 | 字段 | 生效值 |\n|---|---|---:|\n")
	write("| 最低入选评分 | `min_score` | %s |\n", fmtTrim(eff.MinScore, 2))
	write("| 最低成交额 | `min_amount` | %s 元 |\n", formatMoney(eff.MinAmount))
	write("| 最低价格 | `min_price` | %s 元 |\n", fmtTrim(eff.MinPrice, 2))
	write("| ATR%% 上限 | `max_atr_pct` | %s（硬过滤 ×1.1） |\n", fmtWeightPct(eff.MaxATRPct))
	write("| 20 日涨幅上限 | `max_ret20` | %s（硬过滤 ×1.0） |\n", fmtWeightPct(eff.MaxRet20))
	write("| 盘中快速退出间隔 | `fast_exit_seconds` | %d 秒（仅实盘/盘中；日线回测不体现） |\n\n", eff.FastExitSeconds)

	write("### 退出参数\n\n| 参数 | 字段 | 生效值 |\n|---|---|---:|\n")
	write("| 初始止损 ATR 倍数 | `atr_stop_mult` | %s |\n", fmtMult(eff.ATRStopMult))
	write("| 移动止损 ATR 倍数 | `atr_trail_mult` | %s |\n", fmtMult(eff.ATRTrailMult))
	write("| 首段止盈触发 R（①） | `first_take_r` | %s |\n", fmtR(eff.FirstTakeR))
	write("| 二段止盈触发 R（②） | `second_take_r` | %s |\n", fmtR(eff.SecondTakeR))
	write("| 首段卖出比例（①） | `first_take_pct` | %s |\n", fmtWeightPct(eff.FirstTakePct))
	write("| 二段卖出比例（②） | `second_take_pct` | %s |\n", fmtWeightPct(eff.SecondTakePct))
	write("| 清仓触发 R（③） | `run_winner_r` | %s |\n", fmtR(eff.RunWinnerR))
	write("| 目标价 R（候选/持仓目标） | `take_profit_r` | %s |\n", fmtR(eff.TakeProfitR))
	write("| 保本触发 R | `breakeven_r` | %s |\n", fmtR(eff.BreakevenR))
	write("| 移动止损启用 R | `trail_activate_r` | %s |\n", fmtR(eff.TrailActivateR))
	write("| 时间止损 | `time_stop_days` | 持有 ≥%d 日 |\n", eff.TimeStopDays)
	write("| 旧单段分批比例（仅展示） | `partial_take_pct` | %s（不参与当前三段止盈引擎的卖出决策） |\n\n", fmtWeightPct(eff.PartialTakePct))

	write("### 由生效参数确定的交易规则\n\n")
	write("- **仓位**：最多 %d 只；单票 ≤%s；单行业 ≤%s 且 ≤%d 只；保留 ≥%s 现金；单笔风险 %s；组合在险上限 %s；波动率目标 %s（缩放 0.65–1.35）。\n",
		eff.MaxPositions, fmtWeightPct(eff.MaxSingleWeight), fmtWeightPct(eff.MaxSectorWeight), eff.MaxSectorCount,
		fmtWeightPct(eff.MinCashPct), fmtWeightPct(eff.RiskPerTradePct), fmtWeightPct(eff.MaxPortfolioHeat), fmtWeightPct(eff.TargetATRPct))
	write("- **入场**：评分 ≥%s、成交额 ≥%s 元、价格 ≥%s 元、ATR%% ≤%s（硬过滤放宽至 ×1.1）、20 日涨幅 ≤%s，并满足所选策略族（%s）的硬过滤。\n",
		fmtTrim(eff.MinScore, 2), formatMoney(eff.MinAmount), fmtTrim(eff.MinPrice, 2), fmtWeightPct(eff.MaxATRPct), fmtWeightPct(eff.MaxRet20), kindLabel(eff.Kind))
	write("- **初始止损**：成本 − %s×ATR；风险距离不低于价格的 1.5%%。\n", fmtMult(eff.ATRStopMult))
	write("- **保本**：浮盈 ≥%s 时止损上移至 成本×1.002（若更高）。\n", fmtR(eff.BreakevenR))
	write("- **移动止损**：最高价 > 成本且浮盈 ≥%s 时，止损取 max(原止损, 最高价 − %s×ATR)；浮盈 ≥%s 后 trail 倍数 = max(1.2, %s×0.7 = %s)。\n",
		fmtR(eff.TrailActivateR), fmtMult(eff.ATRTrailMult), fmtR(eff.SecondTakeR), fmtMult(eff.ATRTrailMult), fmtMult(math.Max(1.2, eff.ATRTrailMult*0.7)))
	write("- **分批止盈**：浮盈达 %s 卖出 %s（①）；达 %s 再卖 %s（②）；达 %s 全部清仓（③）。\n",
		fmtR(eff.FirstTakeR), fmtWeightPct(eff.FirstTakePct), fmtR(eff.SecondTakeR), fmtWeightPct(eff.SecondTakePct), fmtR(eff.RunWinnerR))
	write("- **时间止损**：持有 ≥%d 日且浮盈 <%s 时退出。\n", eff.TimeStopDays, fmtR(0.5))
	write("- **趋势破位**：现价 < MA60、MA20 < MA60 且浮盈 <0.2R 时退出。\n")
	write("- **动能衰竭**：持有 ≥3 日、浮盈 <0 且现价 < MA10、MA5 < MA10 时退出。\n")
	write("- **目标价**：成本 + %s×风险距离（用于候选/持仓目标展示，不直接作为卖出触发）。\n\n", fmtR(eff.TakeProfitR))

	write("## 年度拆分\n\n")
	if len(r.Yearly) == 0 {
		write("（无年度数据）\n\n")
	} else {
		write("| 年份/区间 | 交易日 | 日期范围 | 策略收益 | 基准收益 | 超额 | 最大回撤 |\n|---|---:|---|---:|---:|---:|---:|\n")
		for _, y := range r.Yearly {
			write("| %s | %d | %s ~ %s | %s | %s | %s | %s |\n", y.Year, y.Days, y.StartDate, y.EndDate,
				fmtSignedPct(y.StrategyReturn), fmtSignedPct(y.BenchmarkReturn), fmtSignedPct(y.ExcessReturn), fmtPct(y.MaxDrawdown))
		}
		write("| 区间合计 | %d | %s ~ %s | %s | %s | %s | %s |\n\n", r.TradingDays, r.StartDate, r.EndDate,
			fmtSignedPct(r.TotalReturn), fmtSignedPct(r.BenchmarkReturn), fmtSignedPct(r.ExcessReturn), fmtPct(r.MaxDrawdown))
		write("口径：年度收益以上一年末净值为基数（首年以初始资金为基数），包含跨年首个交易日变动，因此各年收益复利后与区间总收益一致；年内最大回撤以年内高点（起点含上年末）计算。早期临时脚本 `reports/rule_evaluation/clockfix_stats.txt` 以每年首个交易日净值为基数，未计入跨年首日收益，故其 2025/2026 年度数字与采用本口径的同源回测不同；区间总收益、基准、回撤、夏普不受该年度口径影响。\n\n")
	}

	write("## 退出原因归因\n\n")
	if len(r.ExitAttribution) == 0 {
		write("（无已平仓交易）\n\n")
	} else {
		write("按 RoundTrip 的 `reason` 冒号前前缀分组（策略止损、分批止盈①②③、时间止损、趋势破位、动能衰竭等）：\n\n")
		write("| 退出原因 | 笔数 | 胜率 | 合计盈亏（元） | 平均盈亏（元） | 平均收益率 | 平均持有天数 | 入场→退出天数范围 |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
		var totalPnL, totalDays float64
		totalWins, totalCount := 0, 0
		for _, e := range r.ExitAttribution {
			write("| %s | %d | %s | %s | %s | %s | %s | %d~%d |\n", e.Reason, e.Count,
				fmtTrim(e.WinRate*100, 1)+"%", formatMoney(e.PnL), formatMoney(e.AvgPnL), fmtSignedPct(e.AvgReturnPct), fmtTrim(e.AvgDays, 1), e.MinDays, e.MaxDays)
			totalPnL += e.PnL
			totalDays += e.AvgDays * float64(e.Count)
			totalWins += e.Wins
			totalCount += e.Count
		}
		winRate := 0.0
		avgDays := 0.0
		if totalCount > 0 {
			winRate = float64(totalWins) / float64(totalCount)
			avgDays = totalDays / float64(totalCount)
		}
		write("| 合计 | %d | %s | %s | %s | - | %s | - |\n\n", totalCount, fmtTrim(winRate*100, 1)+"%", formatMoney(totalPnL),
			formatMoney(safeDiv(totalPnL, float64(totalCount))), fmtTrim(avgDays, 1))
	}
	minHeld, maxHeld, n := backtest.TimeStopHeldDaysRange(r.RoundTrips)
	violations := backtest.TimeStopViolations(r.RoundTrips, eff.TimeStopDays)
	write("时间止损合规检查（P0-01 时钟修复）：阈值 %d 日；时间止损 %d 笔；原因声明持有天数范围 %d~%d 日；早于阈值违规 **%d 笔**。",
		eff.TimeStopDays, n, minHeld, maxHeld, violations)
	if violations == 0 && n > 0 {
		write("说明 `daysHeld` 已按回测日 clock 计算，不再使用真实系统时间。")
	}
	write("对比：修复前旧回测（`time.Now()`）曾出现 466/561 笔时间止损、其中 434 笔实际持有 <10 日、原因文本出现“持有727日”的时钟错误。\n\n")

	write("## 成本粗估（估算值）\n\n")
	if r.CostEstimate == nil {
		write("（无成本估算）\n\n")
	} else {
		ce := r.CostEstimate
		write("| 项目 | 估算金额（元） | 口径 |\n|---|---:|---|\n")
		write("| 佣金 | %s | 累计成交额 × %s（双边；未计最低 %s 元） |\n", formatMoney(ce.Commission), fmtRatePct(ce.CommissionRate), formatMoney(5))
		write("| 过户费 | %s | 累计成交额 × %s（双边） |\n", formatMoney(ce.TransferFee), fmtRatePct(ce.TransferFeeRate))
		write("| 印花税 | %s | 卖出成交额 × %s（按成交额一半估算卖出） |\n", formatMoney(ce.StampTax), fmtRatePct(ce.StampTaxRate))
		write("| 滑点 | %s | 累计成交额 × %.1f bp（双边） |\n", formatMoney(ce.Slippage), ce.SlippageBps)
		write("| **合计** | **%s** | 约占初始资金 %s；加回估算成本后的区间收益约 %s |\n\n",
			formatMoney(ce.Total), fmtPct(ce.PctOfInitial), fmtSignedPct(ce.GrossReturnApprox))
		write("> 成本粗估口径：%s\n\n", ce.Note)
	}

	write("## 撮合、成本与基准假设\n\n")
	write("- **信号与成交**：%s；%s。回测已避免同一根 K 线偷价。\n", r.Execution.SignalTiming, r.Execution.FillTiming)
	write("- **滑点**：单边 %.1f bp（买入价上浮 / 卖出价下调）；**参与率上限**：单笔不超过当日成交量的 %s。\n", r.Execution.SlippageBps, fmtWeightPct(r.Execution.MaxParticipationPct))
	write("- **撮合层费用**：佣金 %s（最低 %s 元/笔）、过户费 %s（双边）、印花税 %s（仅股票卖出）；由 `pkg/matching` 逐笔计价。\n",
		fmtRatePct(r.Execution.CommissionRate), formatMoney(r.Execution.MinCommission), fmtRatePct(r.Execution.TransferFeeRate), fmtRatePct(r.Execution.StampTaxRate))
	write("- **拒单/部分成交**：涨跌停、无有效报价、成交量不足、现金不足、T+1 锁定等由撮合/风控层拒单或部分成交，并计入“风控/撮合拒绝”。\n")
	write("- **基准**：%s（%s）。\n", r.Execution.Benchmark, r.Execution.BenchmarkMethod)
	write("- **成本粗估**：见上节，为按换手与名义费率的一阶估算，不是逐笔精确费用。\n\n")

	if r.CodeSnapshot != nil {
		cs := r.CodeSnapshot
		write("## 代码快照指纹\n\n")
		write("- Git HEAD：`%s`", cs.GitHead)
		if cs.GitBranch != "" {
			write("（分支 `%s`）", cs.GitBranch)
		}
		write("\n- 快照生成时间：%s；范围：`%s`\n", cs.GeneratedAt, cs.Scope)
		write("- diff 文件：`%s`；diff SHA-256：`%s`\n", cs.DiffFile, cs.DiffSHA256)
		if strings.TrimSpace(cs.DiffStat) != "" {
			write("- `git diff --stat`：\n\n```\n%s\n```\n", strings.TrimSpace(cs.DiffStat))
		}
		if len(cs.Files) > 0 {
			write("\n| 文件 | 字节 | SHA-256 |\n|---|---:|---|\n")
			for _, f := range cs.Files {
				write("| `%s` | %d | `%s` |\n", f.Path, f.Bytes, f.SHA256)
			}
		}
		if len(cs.Untracked) > 0 {
			quoted := make([]string, len(cs.Untracked))
			for i, f := range cs.Untracked {
				quoted[i] = "`" + f + "`"
			}
			write("\n- 未跟踪（未提交）新增文件：%s\n", strings.Join(quoted, "、"))
		}
		if cs.Note != "" {
			write("\n%s\n", cs.Note)
		}
		write("\n")
	}

	write("## 已知限制\n\n")
	for i, s := range r.Limitations {
		write("%d. %s\n", i+1, s)
	}
	write("\n## 口径与版本说明\n\n")
	write("- 本报告由修复后的 `pkg/backtest` 生成：回测日 `clock = dateTime(date)` 显式注入 `strategy.AnalyzeAt`，`daysHeld` 不再回退到 `time.Now()`。\n")
	write("- 策略参数优先级：`strategy.DefaultConfig` < 配置/调用基线 < 插件 `Plugin.Apply` < 显式覆盖（`PortfolioConfig.StrategyOverrides`）；仅 >0 的显式 CLI flag 形成覆盖。\n")
	write("- 旧 `docs/V5.1.0_BACKTEST*` 报告生成于坏时钟与参数覆盖失效版本，且使用旧策略参数/旧退出逻辑，不可与本报告直接比较；本报告不覆盖旧文件。\n")
	write("- 策略无独立 semver，以 `strategy_id` + 生效参数 SHA-256 + 代码版本 v%s 标识。\n\n", r.GeneratorVersion)

	write("## 免责声明\n\n%s\n\n", r.Disclaimer)

	write("## 复现命令\n\n```bash\n%s\n```\n", r.ReproduceCommand)
	return b.String()
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func writeKeyObservations(b *strings.Builder, observations []string) {
	if len(observations) == 0 {
		return
	}
	b.WriteString("### 关键观察\n\n")
	for _, obs := range observations {
		fmt.Fprintf(b, "- %s\n", obs)
	}
	b.WriteString("\n")
}

func fmtProfitFactor(v float64) string {
	if math.IsInf(v, 1) {
		return "∞（无亏损交易）"
	}
	return fmtTrim(v, 2)
}

func fmtMetricValue(kind string, v float64) string {
	switch kind {
	case "pct":
		return fmtPct(v)
	case "int":
		return strconv.Itoa(int(math.Round(v)))
	default:
		return fmtTrim(v, 2)
	}
}

func fmtMetricDelta(kind string, d float64) string {
	switch kind {
	case "pct":
		return fmt.Sprintf("%+.2fpp", d*100)
	case "int":
		return fmt.Sprintf("%+d", int(math.Round(d)))
	default:
		return fmt.Sprintf("%+.2f", d)
	}
}

// referenceMetrics 是参考回测报告（savedReport JSON）中用于对比的字段子集。
type referenceMetrics struct {
	Label           string              `json:"label"`
	Title           string              `json:"title"`
	StrategyID      string              `json:"strategy_id"`
	GeneratedAt     string              `json:"generated_at"`
	TotalReturn     float64             `json:"total_return"`
	BenchmarkReturn float64             `json:"benchmark_return"`
	ExcessReturn    float64             `json:"excess_return"`
	MaxDrawdown     float64             `json:"max_drawdown"`
	Sharpe          float64             `json:"sharpe"`
	TradeCount      int                 `json:"trade_count"`
	ClosedTrades    int                 `json:"closed_trades"`
	WinRate         float64             `json:"win_rate"`
	ProfitFactor    float64             `json:"profit_factor"`
	AvgHoldDays     float64             `json:"avg_hold_days"`
	Turnover        float64             `json:"turnover"`
	RejectCount     int                 `json:"reject_count"`
	ExitAttribution []backtest.ExitStat `json:"exit_attribution"`
}

// loadReferenceComparison 读取参考回测 JSON 并生成逐指标对比（差异 = 当前 − 参考）。
func loadReferenceComparison(path string, cur *backtest.PortfolioResult) (*referenceComparison, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取参考报告 %s 失败: %w", path, err)
	}
	var ref referenceMetrics
	if err := json.Unmarshal(raw, &ref); err != nil {
		return nil, fmt.Errorf("解析参考报告 %s 失败: %w", path, err)
	}
	if ref.Label == "" && ref.TotalReturn == 0 && ref.TradeCount == 0 {
		return nil, fmt.Errorf("参考报告 %s 缺少可识别的回测指标", path)
	}
	curTimeStops := 0
	if _, _, n := backtest.TimeStopHeldDaysRange(cur.RoundTrips); n > 0 {
		curTimeStops = n
	}
	refTimeStops := 0
	for _, e := range ref.ExitAttribution {
		if e.Reason == "时间止损" {
			refTimeStops = e.Count
			break
		}
	}
	metrics := []metricDiff{
		{Key: "total_return", Label: "区间收益", Kind: "pct", Current: cur.TotalReturn, Reference: ref.TotalReturn, Delta: cur.TotalReturn - ref.TotalReturn},
		{Key: "benchmark_return", Label: "基准收益", Kind: "pct", Current: cur.BenchmarkReturn, Reference: ref.BenchmarkReturn, Delta: cur.BenchmarkReturn - ref.BenchmarkReturn},
		{Key: "excess_return", Label: "超额收益", Kind: "pct", Current: cur.ExcessReturn, Reference: ref.ExcessReturn, Delta: cur.ExcessReturn - ref.ExcessReturn},
		{Key: "max_drawdown", Label: "最大回撤", Kind: "pct", Current: cur.MaxDrawdown, Reference: ref.MaxDrawdown, Delta: cur.MaxDrawdown - ref.MaxDrawdown},
		{Key: "sharpe", Label: "夏普比率", Kind: "ratio", Current: cur.Sharpe, Reference: ref.Sharpe, Delta: cur.Sharpe - ref.Sharpe},
		{Key: "trade_count", Label: "交易笔数", Kind: "int", Current: float64(cur.TradeCount), Reference: float64(ref.TradeCount), Delta: float64(cur.TradeCount - ref.TradeCount)},
		{Key: "closed_trades", Label: "已平仓笔数", Kind: "int", Current: float64(cur.ClosedTrades), Reference: float64(ref.ClosedTrades), Delta: float64(cur.ClosedTrades - ref.ClosedTrades)},
		{Key: "win_rate", Label: "胜率", Kind: "pct", Current: cur.WinRate, Reference: ref.WinRate, Delta: cur.WinRate - ref.WinRate},
		{Key: "profit_factor", Label: "盈亏比", Kind: "ratio", Current: cur.ProfitFactor, Reference: ref.ProfitFactor, Delta: cur.ProfitFactor - ref.ProfitFactor},
		{Key: "avg_hold_days", Label: "平均持有天数", Kind: "ratio", Current: cur.AvgHoldDays, Reference: ref.AvgHoldDays, Delta: cur.AvgHoldDays - ref.AvgHoldDays},
		{Key: "turnover", Label: "换手倍数", Kind: "ratio", Current: cur.Turnover, Reference: ref.Turnover, Delta: cur.Turnover - ref.Turnover},
		{Key: "reject_count", Label: "风控/撮合拒绝", Kind: "int", Current: float64(cur.RejectCount), Reference: float64(ref.RejectCount), Delta: float64(cur.RejectCount - ref.RejectCount)},
		{Key: "time_stop_trades", Label: "时间止损笔数", Kind: "int", Current: float64(curTimeStops), Reference: float64(refTimeStops), Delta: float64(curTimeStops - refTimeStops)},
	}
	return &referenceComparison{
		ReferencePath:        filepath.ToSlash(path),
		ReferenceSHA256:      sha256Hex(raw),
		ReferenceLabel:       ref.Label,
		ReferenceTitle:       ref.Title,
		ReferenceStrategyID:  ref.StrategyID,
		ReferenceGeneratedAt: ref.GeneratedAt,
		Metrics:              metrics,
	}, nil
}

// loadCodeSnapshot 读取代码快照指纹 JSON。
func loadCodeSnapshot(path string) (*codeSnapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取代码快照 %s 失败: %w", path, err)
	}
	var cs codeSnapshot
	if err := json.Unmarshal(raw, &cs); err != nil {
		return nil, fmt.Errorf("解析代码快照 %s 失败: %w", path, err)
	}
	return &cs, nil
}

func barsRangeText(m map[string]int) string {
	minBars, maxBars := 0, 0
	for _, n := range m {
		if minBars == 0 || n < minBars {
			minBars = n
		}
		if n > maxBars {
			maxBars = n
		}
	}
	if minBars == maxBars {
		return strconv.Itoa(minBars)
	}
	return fmt.Sprintf("%d~%d", minBars, maxBars)
}

// sanitizeLabel 校验报告标签只允许安全字符，避免路径穿越与奇怪文件名。
func sanitizeLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return "", fmt.Errorf("报告标签不能为空")
	}
	if len(label) > 120 {
		return "", fmt.Errorf("报告标签过长（%d > 120）", len(label))
	}
	if strings.HasPrefix(label, ".") || strings.Contains(label, "..") {
		return "", fmt.Errorf("报告标签非法：%q", label)
	}
	for _, r := range label {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
		default:
			return "", fmt.Errorf("报告标签含非法字符 %q（仅允许字母、数字、_、-、.）", r)
		}
	}
	if strings.HasPrefix(strings.ToLower(label), "v5.1.0") {
		return "", fmt.Errorf("拒绝写入 V5.1.0_* 历史报告命名（label=%q）；请使用日期_策略_用途 形式", label)
	}
	return label, nil
}

// defaultLabel 生成安全默认标签：<运行日期>_<策略ID>_baseline 或 _override。
func defaultLabel(strategyID string, hasOverrides bool, now time.Time) string {
	kind := "baseline"
	if hasOverrides {
		kind = "override"
	}
	id := strategyID
	if id == "" {
		id = strategy.DefaultPluginID
	}
	return now.Format("2006-01-02") + "_" + id + "_" + kind
}

// reportPaths 校验标签并给出 md/json 输出路径。
func reportPaths(outDir, label string) (mdPath, jsonPath string, err error) {
	if strings.TrimSpace(outDir) == "" {
		return "", "", fmt.Errorf("输出目录不能为空")
	}
	label, err = sanitizeLabel(label)
	if err != nil {
		return "", "", err
	}
	mdPath = filepath.Join(outDir, label+".md")
	jsonPath = filepath.Join(outDir, label+".json")
	return mdPath, jsonPath, nil
}
