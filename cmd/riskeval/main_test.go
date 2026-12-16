package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

func TestModeStrategyPipeline(t *testing.T) {
	cfg := config.DefaultConfig()
	cases := []struct {
		mode             string
		wantRiskScale    float64
		wantPluginScore  float64
		wantPluginStop   int
		wantRiskPerTrade float64
		wantSingleWeight float64
		wantHeat         float64
		wantATRStop      float64
		wantATRTrail     float64
		wantMaxPositions int
		wantMinCash      float64
		wantMinAmount    float64
		wantMaxATRPct    float64
		wantMaxRet20     float64
		wantTargetScore  float64
		wantTargetStop   int
		wantSectorCount  int
		wantSectorWeight float64
	}{
		{
			mode: config.RiskModeAggressive, wantRiskScale: 1.15, wantPluginScore: 54, wantPluginStop: 10,
			wantRiskPerTrade: 0.0138, wantSingleWeight: 0.207, wantHeat: 0.092,
			wantATRStop: 1.76, wantATRTrail: 1.98, wantMaxPositions: 10, wantMinCash: 0.03,
			wantMinAmount: 5e7, wantMaxATRPct: 0.12, wantMaxRet20: 0.65,
			wantTargetScore: 51, wantTargetStop: 12, wantSectorCount: 3, wantSectorWeight: 0.34,
		},
		{
			mode: config.RiskModeBalanced, wantRiskScale: 1.0, wantPluginScore: 54, wantPluginStop: 10,
			wantRiskPerTrade: 0.012, wantSingleWeight: 0.18, wantHeat: 0.08,
			wantATRStop: 1.6, wantATRTrail: 1.8, wantMaxPositions: 10, wantMinCash: 0.03,
			wantMinAmount: 8e7, wantMaxATRPct: 0.12, wantMaxRet20: 0.55,
			wantTargetScore: 54, wantTargetStop: 10, wantSectorCount: 3, wantSectorWeight: 0.34,
		},
		{
			mode: config.RiskModeConservative, wantRiskScale: 0.75, wantPluginScore: 54, wantPluginStop: 10,
			wantRiskPerTrade: 0.009, wantSingleWeight: 0.135, wantHeat: 0.06,
			wantATRStop: 1.36, wantATRTrail: 1.62, wantMaxPositions: 6, wantMinCash: 0.10,
			wantMinAmount: 1.5e8, wantMaxATRPct: 0.06, wantMaxRet20: 0.30,
			wantTargetScore: 58, wantTargetStop: 8, wantSectorCount: 2, wantSectorWeight: 0.28,
		},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			modeCfg := config.ApplyRiskLevel(cfg, tc.mode)
			if !almostEqual(modeCfg.AI.RiskScale, tc.wantRiskScale) {
				t.Fatalf("ApplyRiskLevel RiskScale=%v want %v", modeCfg.AI.RiskScale, tc.wantRiskScale)
			}
			// ApplyRiskLevel 只设置 RiskScale，不再修改评分/时间止损。
			if !almostEqual(modeCfg.AI.MinCandidateScore, cfg.AI.MinCandidateScore) {
				t.Fatalf("ApplyRiskLevel 不应修改 MinCandidateScore: got %v want %v", modeCfg.AI.MinCandidateScore, cfg.AI.MinCandidateScore)
			}
			if modeCfg.AI.TimeStopDays != cfg.AI.TimeStopDays {
				t.Fatalf("ApplyRiskLevel 不应修改 TimeStopDays: got %d want %d", modeCfg.AI.TimeStopDays, cfg.AI.TimeStopDays)
			}
			ms, err := buildModeStrategy(cfg, tc.mode, "swing_v1")
			if err != nil {
				t.Fatal(err)
			}
			if !almostEqual(ms.ModeCfg.AI.RiskScale, tc.wantRiskScale) || !almostEqual(ms.ModeCfg.AI.MinCandidateScore, cfg.AI.MinCandidateScore) || ms.ModeCfg.AI.TimeStopDays != cfg.AI.TimeStopDays {
				t.Fatalf("modeCfg 被重复应用或错误: scale=%v score=%v stop=%d", ms.ModeCfg.AI.RiskScale, ms.ModeCfg.AI.MinCandidateScore, ms.ModeCfg.AI.TimeStopDays)
			}
			// 关键顺序：strategyParams 基线为配置默认值；swing_v1 插件恢复默认 54/10；
			// 评分/时间止损差值由 strategy.ApplyRiskMode 在插件之后施加。
			if !almostEqual(ms.Base.MinScore, 54) || ms.Base.TimeStopDays != 10 {
				t.Fatalf("strategyParams 基线 MinScore/TimeStopDays=%.0f/%d want 54/10", ms.Base.MinScore, ms.Base.TimeStopDays)
			}
			if !almostEqual(ms.PluginApplied.MinScore, tc.wantPluginScore) || ms.PluginApplied.TimeStopDays != tc.wantPluginStop {
				t.Fatalf("swing_v1 插件基线应为 54/10，实际 %.0f/%d", ms.PluginApplied.MinScore, ms.PluginApplied.TimeStopDays)
			}
			if !almostEqual(ms.TargetMinScore, tc.wantTargetScore) || ms.TargetTimeStopDays != tc.wantTargetStop {
				t.Fatalf("风险画像目标 MinScore/TimeStopDays=%.0f/%d want %.0f/%d", ms.TargetMinScore, ms.TargetTimeStopDays, tc.wantTargetScore, tc.wantTargetStop)
			}
			// 插件 Apply 与手算一致；隐藏 passthrough 插件必须原样返回最终参数且不暴露。
			if got := strategy.ResolvePlugin("swing_v1").Apply(ms.Base); got != ms.PluginApplied {
				t.Fatalf("swing_v1.Apply 与管线中间结果不一致:\nwant=%+v\ngot =%+v", ms.PluginApplied, got)
			}
			if strategy.PluginExists(strategy.PassthroughPluginID) {
				t.Fatal("passthrough 插件不应通过 PluginExists 暴露")
			}
			for _, info := range strategy.ListPlugins() {
				if info.ID == strategy.PassthroughPluginID {
					t.Fatalf("passthrough 插件不应出现在 ListPlugins: %+v", info)
				}
			}
			pass := strategy.ResolvePlugin(strategy.PassthroughPluginID)
			if pass.ID() != strategy.PassthroughPluginID {
				t.Fatalf("passthrough ID=%q want %q", pass.ID(), strategy.PassthroughPluginID)
			}
			if got := pass.Apply(ms.Final); got != ms.Final {
				t.Fatalf("passthrough 插件不应修改最终参数:\nwant=%+v\ngot =%+v", ms.Final, got)
			}
			checkFloat := func(name string, got, want float64) {
				t.Helper()
				if !almostEqual(got, want) {
					t.Fatalf("%s=%v want %v", name, got, want)
				}
			}
			checkFloat("RiskPerTradePct", ms.Final.RiskPerTradePct, tc.wantRiskPerTrade)
			checkFloat("MaxSingleWeight", ms.Final.MaxSingleWeight, tc.wantSingleWeight)
			checkFloat("MaxPortfolioHeat", ms.Final.MaxPortfolioHeat, tc.wantHeat)
			checkFloat("ATRStopMult", ms.Final.ATRStopMult, tc.wantATRStop)
			checkFloat("ATRTrailMult", ms.Final.ATRTrailMult, tc.wantATRTrail)
			checkFloat("MinCashPct", ms.Final.MinCashPct, tc.wantMinCash)
			checkFloat("MinAmount", ms.Final.MinAmount, tc.wantMinAmount)
			checkFloat("MaxATRPct", ms.Final.MaxATRPct, tc.wantMaxATRPct)
			checkFloat("MaxRet20", ms.Final.MaxRet20, tc.wantMaxRet20)
			checkFloat("MinScore", ms.Final.MinScore, tc.wantTargetScore)
			checkFloat("MaxSectorWeight", ms.Final.MaxSectorWeight, tc.wantSectorWeight)
			if ms.Final.MaxPositions != tc.wantMaxPositions || ms.Final.TimeStopDays != tc.wantTargetStop || ms.Final.MaxSectorCount != tc.wantSectorCount {
				t.Fatalf("最终参数错误: maxPos=%d timeStop=%d sectorCount=%d", ms.Final.MaxPositions, ms.Final.TimeStopDays, ms.Final.MaxSectorCount)
			}
		})
	}
}

func TestModeTargetsForPluginsAndClamps(t *testing.T) {
	cfg := config.DefaultConfig()
	// breakout_v1：插件 Apply 后基线 MinScore=54+3=57、TimeStopDays=45；
	// 风险模式 57-3=54 / 45+2=47；平衡模式保持 57/45；稳重模式 57+4=61 / cap 8。
	breakoutCases := []struct {
		mode      string
		wantScore float64
		wantStop  int
	}{
		{config.RiskModeAggressive, 54, 47},
		{config.RiskModeBalanced, 57, 45},
		{config.RiskModeConservative, 61, 8},
	}
	for _, tc := range breakoutCases {
		t.Run("breakout/"+tc.mode, func(t *testing.T) {
			modeCfg := config.ApplyRiskLevel(cfg, tc.mode)
			if modeCfg.AI.MinCandidateScore != cfg.AI.MinCandidateScore || modeCfg.AI.TimeStopDays != cfg.AI.TimeStopDays {
				t.Fatalf("ApplyRiskLevel 不应修改评分/时间止损: %.0f/%d", modeCfg.AI.MinCandidateScore, modeCfg.AI.TimeStopDays)
			}
			ms, err := buildModeStrategy(cfg, tc.mode, "breakout_v1")
			if err != nil {
				t.Fatal(err)
			}
			if !almostEqual(ms.Base.MinScore, 54) || ms.Base.TimeStopDays != 10 {
				t.Fatalf("strategyParams 基线应保持配置默认 54/10，实际 %.0f/%d", ms.Base.MinScore, ms.Base.TimeStopDays)
			}
			if !almostEqual(ms.PluginApplied.MinScore, 57) || ms.PluginApplied.TimeStopDays != 45 {
				t.Fatalf("breakout_v1 插件基线应为 57/45，实际 %.0f/%d", ms.PluginApplied.MinScore, ms.PluginApplied.TimeStopDays)
			}
			if !almostEqual(ms.TargetMinScore, tc.wantScore) || ms.TargetTimeStopDays != tc.wantStop {
				t.Fatalf("目标 %.0f/%d want %.0f/%d", ms.TargetMinScore, ms.TargetTimeStopDays, tc.wantScore, tc.wantStop)
			}
			if !almostEqual(ms.Final.MinScore, tc.wantScore) || ms.Final.TimeStopDays != tc.wantStop {
				t.Fatalf("最终 %.0f/%d want %.0f/%d", ms.Final.MinScore, ms.Final.TimeStopDays, tc.wantScore, tc.wantStop)
			}
		})
	}

	// clamp 规则：MinScore 35..80；TimeStopDays 下限 5、稳重 cap 8、无 20 日上限；平衡模式不施加差值/上限。
	base := strategy.DefaultConfig()
	clampCases := []struct {
		name      string
		mode      string
		inScore   float64
		inStop    int
		wantScore float64
		wantStop  int
	}{
		{"风险模式评分下限", config.RiskModeAggressive, 36, 12, 35, 14},
		{"风险模式时间止损下限", config.RiskModeAggressive, 54, 3, 51, 5},
		{"风险模式无20日上限", config.RiskModeAggressive, 54, 60, 51, 62},
		{"稳重模式评分上限", config.RiskModeConservative, 78, 10, 80, 8},
		{"稳重模式时间止损下限", config.RiskModeConservative, 54, 2, 58, 5},
		{"稳重模式时间止损cap8", config.RiskModeConservative, 54, 30, 58, 8},
		{"平衡模式保持插件基线", config.RiskModeBalanced, 34, 2, 34, 2},
	}
	for _, tc := range clampCases {
		t.Run("clamp/"+tc.name, func(t *testing.T) {
			sc := base
			sc.MinScore = tc.inScore
			sc.TimeStopDays = tc.inStop
			score, stop := computeRiskTargets(sc, tc.mode)
			if !almostEqual(score, tc.wantScore) || stop != tc.wantStop {
				t.Fatalf("computeRiskTargets=%.0f/%d want %.0f/%d", score, stop, tc.wantScore, tc.wantStop)
			}
			got := strategy.ApplyRiskMode(sc, tc.mode)
			if !almostEqual(got.MinScore, tc.wantScore) || got.TimeStopDays != tc.wantStop {
				t.Fatalf("ApplyRiskMode=%.0f/%d want %.0f/%d", got.MinScore, got.TimeStopDays, tc.wantScore, tc.wantStop)
			}
		})
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// 测试工作目录为 cmd/riskeval。
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func TestRunProducesConsistentReports(t *testing.T) {
	root := repoRoot(t)
	cachePath := filepath.Join(root, "cache", "backtest_dataset.json")
	configPath := filepath.Join(root, "config.json")
	if _, err := os.Stat(cachePath); err != nil {
		t.Skipf("缓存不存在，跳过集成回测: %v", err)
	}
	if _, err := os.Stat(configPath); err != nil {
		t.Skipf("配置不存在，跳过集成回测: %v", err)
	}
	tmp := t.TempDir()
	mdPath := filepath.Join(tmp, "RISK_MODE_BACKTEST.md")
	jsonPath := filepath.Join(tmp, "risk_mode_backtest.json")
	if err := run([]string{"-cache", cachePath, "-config", configPath, "-out", mdPath, "-json", jsonPath}, io.Discard, io.Discard); err != nil {
		t.Fatalf("run() 失败: %v", err)
	}
	rep, md := readReportAndMarkdown(t, mdPath, jsonPath)
	validateReport(t, rep, md, cachePath)
}

func TestCheckedInReportMatchesJSON(t *testing.T) {
	root := repoRoot(t)
	mdPath := filepath.Join(root, "docs", "RISK_MODE_BACKTEST.md")
	jsonPath := filepath.Join(root, "docs", "risk_mode_backtest.json")
	if _, err := os.Stat(mdPath); err != nil {
		t.Skipf("未生成 Markdown 报告，跳过: %v", err)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Skipf("未生成 JSON 报告，跳过: %v", err)
	}
	rep, md := readReportAndMarkdown(t, mdPath, jsonPath)
	cachePath := rep.Data.CachePath
	if !filepath.IsAbs(cachePath) {
		cachePath = filepath.Join(root, cachePath)
	}
	validateReport(t, rep, md, cachePath)
}

func readReportAndMarkdown(t *testing.T, mdPath, jsonPath string) (*report, string) {
	t.Helper()
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	var rep report
	if err := json.Unmarshal(raw, &rep); err != nil {
		t.Fatalf("JSON 报告无法解析: %v", err)
	}
	mdRaw, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatal(err)
	}
	return &rep, string(mdRaw)
}

func validateReport(t *testing.T, rep *report, md, cachePath string) {
	t.Helper()
	if rep.SchemaVersion != schemaVersion {
		t.Fatalf("schema_version=%q", rep.SchemaVersion)
	}
	if len(rep.Runs) != 4 {
		t.Fatalf("runs=%d, want 4", len(rep.Runs))
	}
	wantKeys := []string{"risk", "balanced", "stable", "stable_ex_chinext"}
	for i, key := range wantKeys {
		if rep.Runs[i].Key != key {
			t.Fatalf("run[%d].key=%q want %q", i, rep.Runs[i].Key, key)
		}
	}
	// 数据 SHA 必须与实际缓存一致；干净 worktree 验证场景可能不含 gitignored 缓存，此时跳过缓存文件校验。
	if cacheRaw, err := os.ReadFile(cachePath); err == nil {
		if got := sha256Hex(cacheRaw); rep.Data.CacheSHA256 != got {
			t.Fatalf("cache sha=%q want %q", rep.Data.CacheSHA256, got)
		}
		if rep.Data.CacheBytes != int64(len(cacheRaw)) {
			t.Fatalf("cache bytes=%d want %d", rep.Data.CacheBytes, len(cacheRaw))
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	} else {
		t.Logf("缓存文件不存在，跳过缓存 SHA/字节核对（仍校验报告内部一致性）: %s", cachePath)
	}
	if rep.Data.StockCount != 15 || len(rep.Data.Stocks) != 15 {
		t.Fatalf("stock count=%d/%d, want 15", rep.Data.StockCount, len(rep.Data.Stocks))
	}
	if rep.Data.Warmup != warmupBars || rep.Execution.InitialCapital != startCash {
		t.Fatalf("warmup/cash 不一致: %d/%v", rep.Data.Warmup, rep.Execution.InitialCapital)
	}
	// 三组 15 只运行 + 一个 14 只变体；区间必须完全一致。
	wantStocks := []int{15, 15, 15, 14}
	for i, run := range rep.Runs {
		if run.StockCount != wantStocks[i] {
			t.Fatalf("run %s stock_count=%d want %d", run.Key, run.StockCount, wantStocks[i])
		}
		if run.Metrics.StartDate != rep.Data.BacktestStart || run.Metrics.EndDate != rep.Data.BacktestEnd || run.Metrics.TradingDays != rep.Data.TradingDays {
			t.Fatalf("run %s 区间不一致: %s~%s/%d", run.Key, run.Metrics.StartDate, run.Metrics.EndDate, run.Metrics.TradingDays)
		}
		if run.Metrics.TradingDays != 480 || rep.Data.BacktestStart != "2024-12-18" || rep.Data.BacktestEnd != "2026-12-10" {
			t.Fatalf("回测区间异常: %s~%s/%d", rep.Data.BacktestStart, rep.Data.BacktestEnd, rep.Data.TradingDays)
		}
		if run.Metrics.InitialCapital != startCash {
			t.Fatalf("run %s initial capital=%v", run.Key, run.Metrics.InitialCapital)
		}
		// 非有限数值会破坏 JSON 可消费性；仅盈亏比允许 nil（∞）。
		checkFinite := func(name string, v float64) {
			t.Helper()
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("run %s %s 非有限: %v", run.Key, name, v)
			}
		}
		checkFinite("total_return", run.Metrics.TotalReturn)
		checkFinite("annualized", run.Metrics.Annualized)
		checkFinite("max_drawdown", run.Metrics.MaxDrawdown)
		checkFinite("sharpe", run.Metrics.Sharpe)
		checkFinite("win_rate", run.Metrics.WinRate)
		checkFinite("turnover", run.Metrics.Turnover)
		checkFinite("avg_hold_days", run.Metrics.AvgHoldDays)
		checkFinite("benchmark_return", run.Metrics.BenchmarkReturn)
		checkFinite("excess_return", run.Metrics.ExcessReturn)
		checkFinite("common_benchmark_return", run.Metrics.CommonBenchmarkReturn)
		checkFinite("excess_vs_common_benchmark", run.Metrics.ExcessVsCommonBenchmark)
		if run.Metrics.ProfitFactor != nil {
			checkFinite("profit_factor", *run.Metrics.ProfitFactor)
		}
	}
	// 15 只运行基准必须一致；变体自身基准为 14 只，必须显著不同（基准口径变化）。
	bench := rep.Runs[0].Metrics.BenchmarkReturn
	for _, idx := range []int{1, 2} {
		if !almostEqual(rep.Runs[idx].Metrics.BenchmarkReturn, bench) {
			t.Fatalf("run %s benchmark=%v want %v", rep.Runs[idx].Key, rep.Runs[idx].Metrics.BenchmarkReturn, bench)
		}
	}
	if almostEqual(rep.Runs[3].Metrics.BenchmarkReturn, bench) {
		t.Fatal("稳重剔除变体基准应因股票池变化而不同（14 只等权）")
	}
	if !almostEqual(rep.Runs[3].Metrics.CommonBenchmarkReturn, bench) {
		t.Fatalf("变体公共基准=%v want %v", rep.Runs[3].Metrics.CommonBenchmarkReturn, bench)
	}
	for _, run := range rep.Runs {
		if !almostEqual(run.Metrics.CommonBenchmarkReturn, bench) {
			t.Fatalf("run %s common benchmark=%v want %v", run.Key, run.Metrics.CommonBenchmarkReturn, bench)
		}
		if !almostEqual(run.Metrics.ExcessVsCommonBenchmark, run.Metrics.TotalReturn-bench) {
			t.Fatalf("run %s excess vs common=%v", run.Key, run.Metrics.ExcessVsCommonBenchmark)
		}
	}
	// 变体股票池必须剔除 sz300750；其余三个 15 只均包含。
	if len(rep.Runs[3].ExcludedCodes) != 1 || rep.Runs[3].ExcludedCodes[0] != "sz300750" {
		t.Fatalf("变体剔除标的=%v", rep.Runs[3].ExcludedCodes)
	}
	for i := 0; i < 3; i++ {
		if len(rep.Runs[i].ExcludedCodes) != 0 {
			t.Fatalf("run %s 不应剔除标的", rep.Runs[i].Key)
		}
		found := false
		for _, c := range rep.Runs[i].Universe {
			if c == "sz300750" {
				found = true
			}
		}
		if !found {
			t.Fatalf("run %s 股票池应包含 sz300750", rep.Runs[i].Key)
		}
	}
	for _, c := range rep.Runs[3].Universe {
		if c == "sz300750" {
			t.Fatal("变体股票池不应包含 sz300750")
		}
	}
	// 核心证据：swing_v1 插件基线 54/10 经风险画像得到目标，并与最终生效一致。
	wantPluginScores := []float64{54, 54, 54, 54}
	wantPluginStops := []int{10, 10, 10, 10}
	wantMinScores := []float64{51, 54, 58, 58}
	wantTimeStops := []int{12, 10, 8, 8}
	for i, run := range rep.Runs {
		if !almostEqual(run.ModeParams.PluginMinScore, wantPluginScores[i]) || run.ModeParams.PluginTimeStopDays != wantPluginStops[i] {
			t.Fatalf("run %s 插件基线=%v/%d want %v/%d", run.Key, run.ModeParams.PluginMinScore, run.ModeParams.PluginTimeStopDays, wantPluginScores[i], wantPluginStops[i])
		}
		if !almostEqual(run.ModeParams.TargetMinScore, wantMinScores[i]) ||
			!almostEqual(run.EffectiveStrategy.MinScore, wantMinScores[i]) {
			t.Fatalf("run %s min_score 目标/生效=%v/%v want %v", run.Key, run.ModeParams.TargetMinScore, run.EffectiveStrategy.MinScore, wantMinScores[i])
		}
		if run.ModeParams.TargetTimeStopDays != wantTimeStops[i] || run.EffectiveStrategy.TimeStopDays != wantTimeStops[i] {
			t.Fatalf("run %s time_stop_days 目标/生效=%d/%d want %d", run.Key, run.ModeParams.TargetTimeStopDays, run.EffectiveStrategy.TimeStopDays, wantTimeStops[i])
		}
	}
	notes := strings.Join(rep.Pipeline.Notes, "\n")
	if !strings.Contains(notes, "插件 Apply 后基线经风险画像得到目标") || !strings.Contains(notes, "ApplyRiskLevel 仅设置 RiskScale") || strings.Contains(notes, "不一致") {
		t.Fatalf("pipeline.notes 参数核对异常: %v", rep.Pipeline.Notes)
	}
	lims := strings.Join(rep.Limitations, "\n")
	if strings.Contains(lims, "覆盖部分基线") || strings.Contains(lims, "未最终生效") || !strings.Contains(lims, "ApplyRiskLevel 仅设置 RiskScale") || !strings.Contains(lims, "MinScore 35..80") {
		t.Fatalf("limitations 未反映最新架构: %v", rep.Limitations)
	}
	conclusions := strings.Join(rep.Conclusions, "\n")
	if !strings.Contains(conclusions, "min_score") || !strings.Contains(conclusions, "time_stop") || !strings.Contains(conclusions, "ApplyRiskMode") {
		t.Fatalf("结论未说明评分/时间止损参数差异: %v", rep.Conclusions)
	}
	if len(rep.Conclusions) < 4 || len(rep.Limitations) < 8 {
		t.Fatalf("结论/限制数量不足: %d/%d", len(rep.Conclusions), len(rep.Limitations))
	}
	assertMarkdownMatchesJSON(t, rep, md)
}

// assertMarkdownMatchesJSON 独立按 JSON 数值格式化并核对 Markdown 指标表，确保两者数字一致。
func assertMarkdownMatchesJSON(t *testing.T, rep *report, md string) {
	t.Helper()
	cellsByLabel := parseMarkdownMetricRows(t, md)
	labels := []string{
		"区间收益", "年化收益", "最大回撤", "夏普比率", "胜率", "盈亏比",
		"交易笔数", "平仓笔数", "换手倍数（累计成交额/平均权益）", "平均持有天数",
		"基准收益（各自口径）", "基准最大回撤（各自口径）", "超额收益（各自口径）",
		"15 只等权基准收益（统一口径）", "相对 15 只等权基准超额（统一口径）",
		"期末权益", "风控/撮合拒绝次数",
	}
	for _, label := range labels {
		cells, ok := cellsByLabel[label]
		if !ok {
			t.Errorf("Markdown 指标表缺行: %q", label)
			continue
		}
		if len(cells) != 1+len(rep.Runs) {
			t.Fatalf("Markdown 行 %q 列数=%d want %d", label, len(cells), 1+len(rep.Runs))
		}
		for i, run := range rep.Runs {
			want := expectedMetricCell(label, run.Metrics)
			if cells[i+1] != want {
				t.Errorf("Markdown 与 JSON 不一致: 行=%q 列=%s json=%s markdown=%s", label, run.Key, want, cells[i+1])
			}
		}
	}
	// 关键区间、数据指纹、配置指纹和声明应出现在 Markdown 文本中。
	for _, want := range []string{
		rep.Data.CacheSHA256, rep.Config.SHA256, rep.Data.BacktestStart, rep.Data.BacktestEnd,
		"基准口径说明", "限制与边界", "复现", "不构成投资建议", "无 LLM", "PE>50",
		"插件 Apply 后基线最低分", "风险画像目标最低分", "MinScore 35..80",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown 缺少关键内容 %q", want)
		}
	}
}

func parseMarkdownMetricRows(t *testing.T, md string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "| ") || !strings.HasSuffix(line, " |") {
			continue
		}
		parts := strings.Split(strings.Trim(line, "|"), "|")
		cells := make([]string, len(parts))
		for i, p := range parts {
			cells[i] = strings.TrimSpace(p)
		}
		if len(cells) == 5 {
			// 五列表格：参数表与指标表都以首列标签索引；只记录指标表所需的标签。
			out[cells[0]] = cells
		}
	}
	return out
}

func expectedMetricCell(label string, m metricsView) string {
	sp := func(v float64) string { return sprintfSignedPct(v) }
	switch label {
	case "区间收益":
		return sp(m.TotalReturn)
	case "年化收益":
		return sp(m.Annualized)
	case "最大回撤":
		return sprintfPct(m.MaxDrawdown)
	case "夏普比率":
		return strconv.FormatFloat(m.Sharpe, 'f', 2, 64)
	case "胜率":
		return sprintfPct(m.WinRate)
	case "盈亏比":
		if m.ProfitFactor == nil {
			return "∞（无亏损平仓）"
		}
		return strconv.FormatFloat(*m.ProfitFactor, 'f', 2, 64)
	case "交易笔数":
		return strconv.Itoa(m.TradeCount)
	case "平仓笔数":
		return strconv.Itoa(m.ClosedTrades)
	case "换手倍数（累计成交额/平均权益）":
		return strconv.FormatFloat(m.Turnover, 'f', 2, 64) + " 倍"
	case "平均持有天数":
		return strconv.FormatFloat(m.AvgHoldDays, 'f', 1, 64) + " 天"
	case "基准收益（各自口径）":
		return sp(m.BenchmarkReturn)
	case "基准最大回撤（各自口径）":
		return sprintfPct(m.BenchmarkMaxDrawdown)
	case "超额收益（各自口径）":
		return sp(m.ExcessReturn)
	case "15 只等权基准收益（统一口径）":
		return sp(m.CommonBenchmarkReturn)
	case "相对 15 只等权基准超额（统一口径）":
		return sp(m.ExcessVsCommonBenchmark)
	case "期末权益":
		return testMoney(m.FinalEquity)
	case "风控/撮合拒绝次数":
		return strconv.Itoa(m.RejectCount)
	}
	return ""
}

func sprintfSignedPct(v float64) string {
	return fmt.Sprintf("%+.2f%%", v*100)
}

func sprintfPct(v float64) string {
	return fmt.Sprintf("%.2f%%", v*100)
}

func testMoney(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := strconv.FormatFloat(v, 'f', 2, 64)
	intPart := s
	frac := ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], s[i:]
	}
	var b strings.Builder
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	out := "¥" + b.String() + frac
	if neg {
		out = "-" + out
	}
	return out
}
