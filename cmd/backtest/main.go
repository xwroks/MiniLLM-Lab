// Command backtest 用真实日线跑 v5 组合策略回测并输出报告。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func main() {
	cfgPath := flag.String("config", "config.json", "配置文件")
	barsCount := flag.Int("bars", 600, "每只股票拉取日线根数")
	warmup := flag.Int("warmup", 120, "回测预热根数")
	startCash := flag.Float64("cash", 1_000_000, "初始资金")
	outDir := flag.String("out", "docs", "报告输出目录")
	cachePath := flag.String("cache", "cache/backtest_dataset.json", "日线缓存文件")
	reuse := flag.Bool("reuse", true, "复用已有日线缓存")
	risk := flag.Float64("risk", 0, "覆盖单笔风险比例，0=用配置")
	minScore := flag.Float64("min-score", 0, "覆盖最低入选评分，0=用配置")
	maxPos := flag.Int("max-pos", 0, "覆盖最大持仓数，0=用配置")
	atrStop := flag.Float64("atr-stop", 0, "覆盖初始止损 ATR 倍数，0=用配置")
	tpR := flag.Float64("tp-r", 0, "覆盖分批止盈 R 倍数，0=用配置")
	timeStop := flag.Int("time-stop", 0, "覆盖时间止损天数，0=用配置")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}
	codes := cfg.EffectivePool()
	if len(codes) == 0 {
		fmt.Fprintln(os.Stderr, "候选池为空")
		os.Exit(1)
	}
	bars := map[string][]model.Bar{}
	var indexBars []model.Bar
	if *reuse && fileExists(*cachePath) {
		var cached struct {
			Bars  map[string][]model.Bar `json:"bars"`
			Index []model.Bar            `json:"index"`
		}
		if err := readJSON(*cachePath, &cached); err == nil && len(cached.Index) > 0 {
			bars, indexBars = cached.Bars, cached.Index
			fmt.Printf("复用日线缓存：%s（%d 只 + %s）\n", *cachePath, len(bars), cfg.Market.IndexCode)
		}
	}
	if len(indexBars) == 0 {
		gw := gateway.New()
		fmt.Printf("拉取真实日线：%d 只股票 + %s，每只 %d 根\n", len(codes), cfg.Market.IndexCode, *barsCount)
		for i, code := range codes {
			b, err := gw.GetBars(code, *barsCount)
			if err != nil || len(b) == 0 {
				fmt.Printf("  [%d/%d] %s 失败: %v\n", i+1, len(codes), code, err)
				continue
			}
			bars[code] = b
			fmt.Printf("  [%d/%d] %s %d 根 %s~%s\n", i+1, len(codes), code, len(b), b[0].Date, b[len(b)-1].Date)
		}
		indexBars, err = gw.GetBars(cfg.Market.IndexCode, *barsCount)
		if err != nil || len(indexBars) == 0 {
			fmt.Fprintf(os.Stderr, "指数日线失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  %s %d 根 %s~%s\n", cfg.Market.IndexCode, len(indexBars), indexBars[0].Date, indexBars[len(indexBars)-1].Date)
		_ = os.MkdirAll(filepath.Dir(*cachePath), 0755)
		_ = writeJSON(*cachePath, map[string]any{"bars": bars, "index": indexBars})
	}

	// 只保留指数交易日历内、且有足够历史的数据。
	validCodes := make([]string, 0, len(codes))
	for _, code := range codes {
		if len(bars[code]) >= *warmup+20 {
			validCodes = append(validCodes, code)
		}
	}
	if len(validCodes) == 0 {
		fmt.Fprintln(os.Stderr, "没有股票具备足够日线")
		os.Exit(1)
	}
	sort.Strings(validCodes)

	ds := backtest.Dataset{
		Codes: validCodes, Names: config.DefaultNames, Bars: bars,
		Index: indexBars, Sectors: sectorsOf(validCodes),
	}
	sp := strategyParams(cfg)
	if *risk > 0 {
		sp.RiskPerTradePct = *risk
	}
	if *minScore > 0 {
		sp.MinScore = *minScore
	}
	if *maxPos > 0 {
		sp.MaxPositions = *maxPos
	}
	if *atrStop > 0 {
		sp.ATRStopMult = *atrStop
	}
	if *tpR > 0 {
		sp.TakeProfitR = *tpR
	}
	if *timeStop > 0 {
		sp.TimeStopDays = *timeStop
	}
	res, err := backtest.RunPortfolio(ds, backtest.PortfolioConfig{
		StartCash: *startCash, Warmup: *warmup,
		SlippageBps:         cfg.EffectiveExecution().SlippageBps,
		MaxParticipationPct: cfg.EffectiveExecution().MaxParticipationPct,
		Strategy:            sp, Game: cfg.EffectiveGame(),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "回测失败: %v\n", err)
		os.Exit(1)
	}
	res.EquityCurve = downsample(res.EquityCurve, 260)

	if err := os.MkdirAll(*outDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建输出目录失败: %v\n", err)
		os.Exit(1)
	}
	jsonPath := filepath.Join(*outDir, "V5.1.0_BACKTEST.json")
	mdPath := filepath.Join(*outDir, "V5.1.0_BACKTEST_REPORT.md")
	if err := writeJSON(jsonPath, res); err != nil {
		fmt.Fprintf(os.Stderr, "写 JSON 失败: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(mdPath, []byte(reportMarkdown(res, validCodes, *warmup, sp, cfg)), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "写报告失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\n回测完成：%s ~ %s，%d 个交易日\n", res.StartDate, res.EndDate, res.TradingDays)
	fmt.Printf("总收益 %.2f%%，年化 %.2f%%，最大回撤 %.2f%%，夏普 %.2f\n", res.TotalReturn*100, res.Annualized*100, res.MaxDrawdown*100, res.Sharpe)
	fmt.Printf("基准收益 %.2f%%，超额 %.2f%%，交易 %d 笔，胜率 %.1f%%，盈亏比 %.2f\n", res.BenchmarkReturn*100, res.ExcessReturn*100, res.TradeCount, res.WinRate*100, res.ProfitFactor)
	fmt.Printf("报告：%s\n", mdPath)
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

func downsample(in []backtest.EquityPointV5, max int) []backtest.EquityPointV5 {
	if len(in) <= max {
		return in
	}
	out := make([]backtest.EquityPointV5, 0, max)
	step := float64(len(in)-1) / float64(max-1)
	for i := 0; i < max; i++ {
		out = append(out, in[int(float64(i)*step)])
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

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func reportMarkdown(r *backtest.PortfolioResult, codes []string, warmup int, sp strategy.Config, cfg config.Config) string {
	return fmt.Sprintf(`# AI 股灵 v5.1.0 策略回测报告

- 生成时间：%s
- 数据区间：%s ~ %s
- 交易日：%d
- 股票池：%d 只（%s）
- 预热：%d 根日线
- 撮合：信号收盘生成，下一交易日开盘成交；单边滑点 %.0f bp；单笔成交量参与率 %.1f%%
- 初始资金：%.0f 元

## 核心结果

| 指标 | 策略 | 等权基准 |
|---|---:|---:|
| 区间收益 | %.2f%% | %.2f%% |
| 年化收益 | %.2f%% | - |
| 最大回撤 | %.2f%% | %.2f%% |
| 夏普比率 | %.2f | - |
| 超额收益 | %.2f%% | - |
| 交易笔数 | %d | - |
| 已平仓笔数 | %d | - |
| 胜率 | %.1f%% | - |
| 盈亏比 | %.2f | - |
| 平均持有天数 | %.1f | - |
| 换手倍数 | %.2f | - |
| 风控/撮合拒绝 | %d | - |

## 策略参数

| 参数 | 生效值 |
|---|---:|
| 单笔风险占权益 | %.2f%% |
| 初始止损 ATR 倍数 | %.1f |
| 移动止损 ATR 倍数 | %.1f |
| 分批止盈 R | %.1f |
| 分批止盈比例 | %.0f%% |
| 时间止损 | %d 日 |
| 最低入选评分 | %.0f |
| 单票最大权重 | %.0f%% |
| 单行业权重上限 | %.0f%% |
| 单行业最多持仓 | %d |

## 说明

本报告只使用真实历史日线做事后回测，不代表未来收益。回测已避免同一根 K 线偷价：收盘后生成信号，下一交易日开盘撮合；成交含滑点、佣金、印花税与过户费。跌停/涨停/成交量不足会在撮合层拒单或部分成交。

## 复现

`+"```"+`
go run .\cmd\backtest -config config.json -bars 600 -warmup %d
`+"```"+`
`, time.Now().Format("2006-01-02 15:04"), r.StartDate, r.EndDate, r.TradingDays, len(codes), codes[0]+" ... "+codes[len(codes)-1], warmup,
		cfg.EffectiveExecution().SlippageBps, cfg.EffectiveExecution().MaxParticipationPct*100,
		r.InitialCapital,
		r.TotalReturn*100, r.BenchmarkReturn*100,
		r.Annualized*100,
		r.MaxDrawdown*100, r.BenchmarkMaxDD*100,
		r.Sharpe,
		r.ExcessReturn*100,
		r.TradeCount, r.ClosedTrades, r.WinRate*100, r.ProfitFactor, r.AvgHoldDays, r.Turnover, r.RejectCount,
		sp.RiskPerTradePct*100, sp.ATRStopMult, sp.ATRTrailMult, sp.TakeProfitR, sp.PartialTakePct*100, sp.TimeStopDays, sp.MinScore,
		sp.MaxSingleWeight*100, sp.MaxSectorWeight*100, sp.MaxSectorCount,
		warmup)
}
