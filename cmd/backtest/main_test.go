package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func TestParseOptionsDefaultsAndOverrides(t *testing.T) {
	o, err := parseOptions(nil, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if o.OutDir != "docs/backtests" {
		t.Errorf("默认输出目录=%q，应为 docs/backtests（不得默认写 docs/V5.1.0_*）", o.OutDir)
	}
	if o.CachePath != "cache/backtest_dataset.json" || o.Warmup != 120 || o.Bars != 600 || !o.Reuse {
		t.Errorf("默认参数不符：%+v", o)
	}
	if o.Risk != 0 || o.MinScore != 0 || o.MaxPos != 0 || o.ATRStop != 0 || o.ATRTrail != 0 || o.TPR != 0 || o.TimeStop != 0 {
		t.Errorf("默认不应带任何覆盖 flag：%+v", o)
	}
	ov, entries, err := buildOverrides(o)
	if err != nil || ov != nil || len(entries) != 0 {
		t.Errorf("无 flag 时不应形成覆盖：ov=%+v entries=%v err=%v", ov, entries, err)
	}

	// 显式 flag 解析进 options，且只有 >0 才形成覆盖。
	args := []string{
		"-risk", "0.01", "-min-score", "58", "-max-pos", "8",
		"-atr-stop", "2.2", "-atr-trail", "3", "-tp-r", "2.5", "-time-stop", "60",
		"-label", "demo_label", "-strategy", "swing_v1", "-out", "tmp_out",
		"-observation", "观察一", "-observation", "观察二",
	}
	o, err = parseOptions(args, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("parseOptions(args): %v", err)
	}
	if o.Label != "demo_label" || o.StrategyID != "swing_v1" || o.OutDir != "tmp_out" {
		t.Errorf("显式 flag 未解析：%+v", o)
	}
	if len(o.Observations) != 2 || o.Observations[0] != "观察一" || o.Observations[1] != "观察二" {
		t.Errorf("-observation 可重复解析失败：%+v", o.Observations)
	}
	ov, entries, err = buildOverrides(o)
	if err != nil {
		t.Fatalf("buildOverrides: %v", err)
	}
	if ov == nil {
		t.Fatalf("显式覆盖 flag 未形成 override")
	}
	if ov.RiskPerTradePct != 0.01 || ov.MinScore != 58 || ov.MaxPositions != 8 ||
		ov.ATRStopMult != 2.2 || ov.ATRTrailMult != 3 || ov.TimeStopDays != 60 {
		t.Errorf("override 字段不符：%+v", *ov)
	}
	if ov.TakeProfitR != 2.5 || ov.RunWinnerR != 2.5 {
		t.Errorf("-tp-r 应同时覆盖 TakeProfitR 与 RunWinnerR：%+v", *ov)
	}
	if len(entries) != 8 {
		t.Errorf("override 条目数=%d want 8（-tp-r 对应 2 个字段）：%+v", len(entries), entries)
	}
	for _, e := range entries {
		if e.Flag == "" || e.Field == "" || e.Value == nil {
			t.Errorf("override 条目不完整：%+v", e)
		}
	}

	// 只有部分 flag 时仅形成对应覆盖。
	ov, entries, err = buildOverrides(&options{TimeStop: 4})
	if err != nil || ov == nil || ov.TimeStopDays != 4 || ov.ATRStopMult != 0 || len(entries) != 1 {
		t.Errorf("单 flag 覆盖不符：ov=%+v entries=%v err=%v", ov, entries, err)
	}

	// 非法值必须显式报错，而不是被策略归一化静默回退。
	if _, _, err := buildOverrides(&options{Risk: -0.01}); err == nil {
		t.Errorf("负 risk 应报错")
	}
	if _, _, err := buildOverrides(&options{Risk: 0.2}); err == nil {
		t.Errorf("risk>0.05 应报错（否则会被策略回退为默认 1.2%%）")
	}
	if _, _, err := buildOverrides(&options{ATRStop: -1}); err == nil {
		t.Errorf("负 atr-stop 应报错")
	}
	if _, err := parseOptions([]string{"-unknown-flag"}, &bytes.Buffer{}); err == nil {
		t.Errorf("未知 flag 应报错")
	}
}

func TestResolveStrategyID(t *testing.T) {
	id, src, req, err := resolveStrategyID("", "")
	if err != nil || id != "swing_v1" || src != "default" || req != "" {
		t.Errorf("默认解析=(%q,%q,%q,%v)", id, src, req, err)
	}
	id, src, req, err = resolveStrategyID("", "defensive_v1")
	if err != nil || id != "defensive_v1" || src != "config.ai.strategy" || req != "defensive_v1" {
		t.Errorf("config 解析=(%q,%q,%q,%v)", id, src, req, err)
	}
	id, src, req, err = resolveStrategyID("breakout_v1", "swing_v1")
	if err != nil || id != "breakout_v1" || src != "flag" || req != "breakout_v1" {
		t.Errorf("flag 解析=(%q,%q,%q,%v)", id, src, req, err)
	}
	if _, _, _, err := resolveStrategyID("no_such_plugin", ""); err == nil || !strings.Contains(err.Error(), "未知策略插件") {
		t.Errorf("未知插件应报错，实际 err=%v", err)
	}
}

func TestLabelSanitizeAndV510Protection(t *testing.T) {
	if got, err := sanitizeLabel("2026-12-16_swing_v1_baseline"); err != nil || got != "2026-12-16_swing_v1_baseline" {
		t.Errorf("合法 label 被拒：%q, %v", got, err)
	}
	for _, bad := range []string{"", "../escape", "a/b", "a\\b", "bad label", "..", ".hidden", "V5.1.0_BACKTEST", "v5.1.0_BACKTEST_REPORT", "中文标签"} {
		if _, err := sanitizeLabel(bad); err == nil {
			t.Errorf("非法/受保护 label %q 应被拒绝", bad)
		}
	}
	// 无论输出目录在哪，都不得生成 V5.1.0_* 命名。
	if _, _, err := reportPaths("docs", "V5.1.0_BACKTEST"); err == nil {
		t.Errorf("docs/V5.1.0_BACKTEST 应被拒绝")
	}
	if _, _, err := reportPaths("reports/sprint0/backtest", "v5.1.0_anything"); err == nil {
		t.Errorf("任意目录下的 v5.1.0_* 命名应被拒绝")
	}
	md, js, err := reportPaths("docs/backtests", "2026-12-16_swing_v1_baseline")
	if err != nil {
		t.Fatalf("reportPaths: %v", err)
	}
	if filepath.Base(md) != "2026-12-16_swing_v1_baseline.md" || filepath.Base(js) != "2026-12-16_swing_v1_baseline.json" {
		t.Errorf("输出路径不符：md=%q json=%q", md, js)
	}
	if filepath.Dir(md) != filepath.FromSlash("docs/backtests") {
		t.Errorf("输出目录不符：%q", filepath.Dir(md))
	}

	now := time.Date(2026, 12, 16, 11, 0, 0, 0, time.Local)
	if got := defaultLabel("swing_v1", false, now); got != "2026-12-16_swing_v1_baseline" {
		t.Errorf("默认 baseline label=%q", got)
	}
	if got := defaultLabel("swing_v1", true, now); got != "2026-12-16_swing_v1_override" {
		t.Errorf("默认 override label=%q", got)
	}
}

// buildTestWorkspace 生成最小配置 + 合成缓存，用于 cmd/backtest 端到端测试（不访问网络）。
func buildTestWorkspace(t *testing.T) (dir, cfgPath, cachePath string) {
	t.Helper()
	dir = t.TempDir()
	cfgPath = filepath.Join(dir, "config.json")
	cachePath = filepath.Join(dir, "dataset.json")

	cfg := map[string]any{
		"max_capital":   1_000_000,
		"min_positions": 1,
		"max_positions": 10,
		"pool":          []string{"sh600519", "sz000858", "sh601318"},
		"ai":            map[string]any{"strategy": "swing_v1"},
		"market":        map[string]any{"enabled": true, "index_code": "sh000300"},
		"execution":     map[string]any{"slippage_bps": 5, "max_participation_pct": 0.01},
	}
	cb, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, cb, 0644); err != nil {
		t.Fatal(err)
	}

	const total = 140
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.Local)
	codes := []string{"sh600519", "sz000858", "sh601318"}
	offsets := []float64{0, 0.6, 1.2}
	bars := map[string][]model.Bar{}
	var index []model.Bar
	for ci, code := range codes {
		list := make([]model.Bar, 0, total)
		for i := 0; i < total; i++ {
			d := start.AddDate(0, 0, i).Format("2006-01-02")
			px := 10 + 0.02*float64(i) + 0.35*math.Sin(float64(i)/1.7+offsets[ci])
			list = append(list, model.Bar{Date: d, Open: px * 0.998, High: px * 1.015, Low: px * 0.985, Close: px, Volume: 1_000_000})
		}
		bars[code] = list
	}
	for i := 0; i < total; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		px := 10 + 0.02*float64(i) + 0.35*math.Sin(float64(i)/1.7)
		index = append(index, model.Bar{Date: d, Open: px * 0.998, High: px * 1.015, Low: px * 0.985, Close: px, Volume: 10_000_000})
	}
	if err := writeJSON(cachePath, map[string]any{"bars": bars, "index": index}); err != nil {
		t.Fatal(err)
	}
	return dir, cfgPath, cachePath
}

type testFileResult struct {
	dir      string
	mdPath   string
	jsonPath string
	out      string
	rep      savedReport
}

func runTestCLI(t *testing.T, extraArgs ...string) testFileResult {
	t.Helper()
	dir, cfgPath, cachePath := buildTestWorkspace(t)
	outDir := filepath.Join(dir, "out")
	args := append([]string{
		"-config", cfgPath, "-cache", cachePath, "-reuse=true",
		"-warmup", "80", "-bars", "140", "-cash", "1000000",
		"-strategy", "swing_v1", "-out", outDir,
	}, extraArgs...)
	var stdout, stderr bytes.Buffer
	if err := run(args, &stdout, &stderr); err != nil {
		t.Fatalf("run(%v) failed: %v\nstderr=%s", args, err, stderr.String())
	}
	label := ""
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-label" {
			label = args[i+1]
		}
	}
	res := testFileResult{dir: dir, out: stdout.String()}
	res.mdPath = filepath.Join(outDir, label+".md")
	res.jsonPath = filepath.Join(outDir, label+".json")
	raw, err := os.ReadFile(res.jsonPath)
	if err != nil {
		t.Fatalf("读取 JSON 输出失败: %v\nstdout=%s", err, stdout.String())
	}
	if err := json.Unmarshal(raw, &res.rep); err != nil {
		t.Fatalf("解析 JSON 输出失败: %v", err)
	}
	return res
}

// TestCLIEndToEndOverridesAndReport 端到端验证：
//   - 默认无覆盖时使用 swing_v1 插件默认值，报告含全部必需字段；
//   - 显式覆盖使生效参数与回测结果改变，并被写入报告；
//   - 输出文件名由 label 决定，不写 V5.1.0_*。
func TestCLIEndToEndOverridesAndReport(t *testing.T) {
	def := runTestCLI(t, "-label", "t_default")
	ov := runTestCLI(t, "-label", "t_override",
		"-risk", "0.01", "-min-score", "58", "-max-pos", "8",
		"-atr-stop", "2.2", "-atr-trail", "3", "-tp-r", "2.5", "-time-stop", "60")

	// ---- 默认：与插件默认参数一致 ----
	if def.rep.StrategyID != "swing_v1" || def.rep.StrategySource != "flag" {
		t.Errorf("默认策略元信息不符：id=%q source=%q", def.rep.StrategyID, def.rep.StrategySource)
	}
	if len(def.rep.Overrides) != 0 {
		t.Errorf("默认运行不应有覆盖项：%+v", def.rep.Overrides)
	}
	if def.rep.EffectiveStrategy.ATRStopMult != 1.6 || def.rep.EffectiveStrategy.ATRTrailMult != 1.8 ||
		def.rep.EffectiveStrategy.TakeProfitR != 2.8 || def.rep.EffectiveStrategy.RunWinnerR != 2.8 ||
		def.rep.EffectiveStrategy.TimeStopDays != 10 || def.rep.EffectiveStrategy.MinScore != 54 ||
		def.rep.EffectiveStrategy.RiskPerTradePct != 0.012 || def.rep.EffectiveStrategy.MaxPositions != 10 ||
		def.rep.EffectiveStrategy.MaxSingleWeight != 0.18 || def.rep.EffectiveStrategy.MaxSectorWeight != 0.34 ||
		def.rep.EffectiveStrategy.MaxSectorCount != 3 || def.rep.EffectiveStrategy.FirstTakeR != 1.0 ||
		def.rep.EffectiveStrategy.SecondTakeR != 1.8 || def.rep.EffectiveStrategy.FirstTakePct != 0.3 ||
		def.rep.EffectiveStrategy.SecondTakePct != 0.3 || def.rep.EffectiveStrategy.BreakevenR != 0.7 ||
		def.rep.EffectiveStrategy.TrailActivateR != 0.9 {
		t.Errorf("默认生效参数未保持 swing_v1 插件默认值：%+v", def.rep.EffectiveStrategy)
	}
	if def.rep.ParamsSHA256 == "" || len(def.rep.ParamsSHA256) != 64 {
		t.Errorf("缺少参数 SHA-256：%q", def.rep.ParamsSHA256)
	}
	if def.rep.Dataset.CacheSHA256 == "" || len(def.rep.Dataset.CacheSHA256) != 64 {
		t.Errorf("缺少数据缓存 SHA-256：%q", def.rep.Dataset.CacheSHA256)
	}
	if def.rep.Dataset.StockCount != 3 || def.rep.Dataset.CacheReused != true || def.rep.Dataset.Warmup != 80 {
		t.Errorf("数据集元信息不符：%+v", def.rep.Dataset)
	}
	if def.rep.TradeCount == 0 || def.rep.ClosedTrades == 0 {
		t.Fatalf("合成数据默认配置未产生交易：trades=%d closed=%d\nstdout=%s", def.rep.TradeCount, def.rep.ClosedTrades, def.out)
	}
	if len(def.rep.Yearly) == 0 || len(def.rep.ExitAttribution) == 0 || def.rep.CostEstimate == nil {
		t.Errorf("缺少年度拆分/退出归因/成本估算：yearly=%d exits=%d cost=%v", len(def.rep.Yearly), len(def.rep.ExitAttribution), def.rep.CostEstimate)
	}
	defMD, err := os.ReadFile(def.mdPath)
	if err != nil {
		t.Fatalf("读取默认 md 失败: %v", err)
	}
	defText := string(defMD)
	for _, want := range []string{
		"# AI 股灵策略回测报告：`t_default`",
		"参数覆盖：无",
		"## 核心结果",
		"## 年度拆分",
		"## 退出原因归因",
		"## 成本粗估（估算值）",
		"## 已知限制",
		"## 免责声明",
		"## 复现命令",
		"swing_v1",
		def.rep.Dataset.CacheSHA256,
		"`atr_stop_mult` | 1.6",
		"`time_stop_days` | 持有 ≥10 日",
		"`run_winner_r` | 2.8R",
		"时间止损合规检查",
	} {
		if !strings.Contains(defText, want) {
			t.Errorf("默认报告缺少片段 %q", want)
		}
	}
	if strings.Contains(defText, "V5.1.0 策略回测报告") {
		t.Errorf("报告标题不应再硬编码 V5.1.0")
	}

	// ---- 覆盖：生效参数改变 ----
	if len(ov.rep.Overrides) != 8 {
		t.Errorf("覆盖条目数=%d want 8：%+v", len(ov.rep.Overrides), ov.rep.Overrides)
	}
	if ov.rep.EffectiveStrategy.RiskPerTradePct != 0.01 || ov.rep.EffectiveStrategy.MinScore != 58 ||
		ov.rep.EffectiveStrategy.MaxPositions != 8 || ov.rep.EffectiveStrategy.ATRStopMult != 2.2 ||
		ov.rep.EffectiveStrategy.ATRTrailMult != 3 || ov.rep.EffectiveStrategy.TakeProfitR != 2.5 ||
		ov.rep.EffectiveStrategy.RunWinnerR != 2.5 || ov.rep.EffectiveStrategy.TimeStopDays != 60 {
		t.Errorf("覆盖后生效参数不符：%+v", ov.rep.EffectiveStrategy)
	}
	// 未覆盖字段仍取插件默认。
	if ov.rep.EffectiveStrategy.FirstTakeR != 1.0 || ov.rep.EffectiveStrategy.BreakevenR != 0.7 ||
		ov.rep.EffectiveStrategy.MaxSingleWeight != 0.18 || ov.rep.EffectiveStrategy.Kind != "swing" {
		t.Errorf("覆盖破坏未覆盖的插件默认字段：%+v", ov.rep.EffectiveStrategy)
	}
	if ov.rep.ParamsSHA256 == def.rep.ParamsSHA256 {
		t.Errorf("覆盖后参数哈希不应与默认相同")
	}
	// 加与不加覆盖必须改变回测结果（至少一个核心指标不同）。
	same := ov.rep.TotalReturn == def.rep.TotalReturn && ov.rep.TradeCount == def.rep.TradeCount &&
		ov.rep.ClosedTrades == def.rep.ClosedTrades && ov.rep.Turnover == def.rep.Turnover
	if same {
		t.Errorf("显式覆盖未改变回测结果：default=%+v override=%+v", def.rep.PortfolioResult, ov.rep.PortfolioResult)
	}
	ovMD, err := os.ReadFile(ov.mdPath)
	if err != nil {
		t.Fatalf("读取覆盖 md 失败: %v", err)
	}
	ovText := string(ovMD)
	for _, want := range []string{
		"`-atr-stop` | `atr_stop_mult` | 2.2",
		"`-tp-r` | `take_profit_r` | 2.5",
		"`-tp-r` | `run_winner_r` | 2.5",
		"`-time-stop` | `time_stop_days` | 60",
		"`-min-score` | `min_score` | 58",
		"`-risk` | `risk_per_trade_pct` | 0.01",
		"`atr_stop_mult` | 2.2",
		"`time_stop_days` | 持有 ≥60 日",
		"`run_winner_r` | 2.5R",
		"-atr-stop 2.2",
		"-tp-r 2.5",
	} {
		if !strings.Contains(ovText, want) {
			t.Errorf("覆盖报告缺少片段 %q", want)
		}
	}
	if !strings.Contains(ov.out, "覆盖：-risk=0.01") {
		t.Errorf("stdout 未打印实际覆盖项：%s", ov.out)
	}
}

func TestCLIRejectsTPRBelowSecondTake(t *testing.T) {
	dir, cfgPath, cachePath := buildTestWorkspace(t)
	var stdout, stderr bytes.Buffer
	err := run([]string{
		"-config", cfgPath, "-cache", cachePath, "-reuse=true",
		"-warmup", "80", "-bars", "140", "-out", filepath.Join(dir, "out"),
		"-strategy", "swing_v1", "-label", "bad_tpr", "-tp-r", "1.5",
	}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "second_take_r") {
		t.Fatalf("-tp-r 低于二段止盈阈值应报错，实际 err=%v", err)
	}
}

func TestCLIProtectsV510Output(t *testing.T) {
	dir, cfgPath, cachePath := buildTestWorkspace(t)
	var stdout, stderr bytes.Buffer
	err := run([]string{
		"-config", cfgPath, "-cache", cachePath, "-reuse=true",
		"-warmup", "80", "-bars", "140", "-out", filepath.Join(dir, "out"),
		"-strategy", "swing_v1", "-label", "V5.1.0_BACKTEST",
	}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "V5.1.0") {
		t.Fatalf("V5.1.0_* 输出应被拒绝，实际 err=%v", err)
	}
	// 确认没有被写入。
	if _, statErr := os.Stat(filepath.Join(dir, "out", "V5.1.0_BACKTEST.md")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("受保护文件不应被创建")
	}
}

func TestEffectiveStrategyInCLIOverridesAfterPlugin(t *testing.T) {
	// 直接用 pkg/backtest 的 EffectiveStrategy 验证同一覆盖集，确保 CLI 与库语义一致。
	base := strategy.DefaultConfig()
	ov := &strategy.Config{RiskPerTradePct: 0.01, MinScore: 58, MaxPositions: 8, ATRStopMult: 2.2, ATRTrailMult: 3, TakeProfitR: 2.5, RunWinnerR: 2.5, TimeStopDays: 60}
	eff := backtest.EffectiveStrategy(backtest.PortfolioConfig{Strategy: base, StrategyID: "swing_v1", StrategyOverrides: ov})
	if eff.ATRStopMult != 2.2 || eff.TimeStopDays != 60 || eff.RunWinnerR != 2.5 || eff.ATRTrailMult != 3 || eff.RiskPerTradePct != 0.01 || eff.MinScore != 58 || eff.MaxPositions != 8 {
		t.Errorf("库层 EffectiveStrategy 覆盖不符：%+v", eff)
	}
	if eff.FirstTakeR != 1.0 || eff.BreakevenR != 0.7 {
		t.Errorf("库层覆盖破坏了插件其余默认字段：%+v", eff)
	}
}

func TestReferenceComparisonAndSnapshotRendering(t *testing.T) {
	dir := t.TempDir()
	refPath := filepath.Join(dir, "ref.json")
	ref := map[string]any{
		"label": "ref_label", "title": "评估参考/回归锚点（P0 前）",
		"strategy_id": "swing_v1", "generated_at": "2026-12-16 10:15:00 +08:00",
		"total_return": 0.0972, "benchmark_return": 0.1452, "excess_return": -0.048,
		"max_drawdown": 0.0806, "sharpe": 0.51, "trade_count": 499, "closed_trades": 299,
		"win_rate": 0.6187, "profit_factor": 1.18, "avg_hold_days": 12.6, "turnover": 64.43,
		"reject_count":     275,
		"exit_attribution": []map[string]any{{"reason": "时间止损", "count": 101}, {"reason": "策略止损", "count": 50}},
	}
	raw, _ := json.Marshal(ref)
	if err := os.WriteFile(refPath, raw, 0644); err != nil {
		t.Fatal(err)
	}
	cur := &backtest.PortfolioResult{
		StrategyID: "swing_v1", StartDate: "2024-12-18", EndDate: "2026-12-10", TradingDays: 480,
		InitialCapital: 1_000_000, FinalEquity: 1_103_015, TotalReturn: 0.1030, BenchmarkReturn: 0.1452,
		ExcessReturn: -0.0422, MaxDrawdown: 0.0787, Sharpe: 0.55, TradeCount: 522, ClosedTrades: 306,
		WinRate: 0.552, ProfitFactor: 1.18, AvgHoldDays: 11.7, Turnover: 69.19, RejectCount: 125,
		RoundTrips: []backtest.RoundTrip{
			{Reason: "时间止损：持有10日仅+0.1R", Days: 11},
			{Reason: "策略止损：现价10 跌破止损10.5", Days: 3},
		},
	}
	cmp, err := loadReferenceComparison(refPath, cur)
	if err != nil {
		t.Fatalf("loadReferenceComparison: %v", err)
	}
	if cmp.ReferenceLabel != "ref_label" || cmp.ReferenceStrategyID != "swing_v1" || cmp.ReferenceSHA256 == "" {
		t.Errorf("参考元信息不符：%+v", cmp)
	}
	byKey := map[string]metricDiff{}
	for _, m := range cmp.Metrics {
		byKey[m.Key] = m
	}
	if m := byKey["total_return"]; math.Abs(m.Delta-0.0058) > 1e-9 {
		t.Errorf("total_return delta=%.6f want 0.0058", m.Delta)
	}
	if m := byKey["trade_count"]; m.Delta != 23 || m.Current != 522 || m.Reference != 499 {
		t.Errorf("trade_count diff=%+v", m)
	}
	if m := byKey["time_stop_trades"]; m.Current != 1 || m.Reference != 101 || m.Delta != -100 {
		t.Errorf("time_stop_trades diff=%+v", m)
	}

	snapPath := filepath.Join(dir, "snapshot.json")
	snap := codeSnapshot{
		GeneratedAt: "2026-12-16 11:20:00 +08:00", GitHead: "5157006", GitBranch: "main",
		Scope: "pkg/risk/gate.go pkg/backtest/ cmd/backtest/", DiffFile: "reports/sprint0/backtest/code_snapshot.diff",
		DiffSHA256: "abc123", DiffStat: " pkg/risk/gate.go | 6 ++++--",
		Files:     []codeSnapshotFile{{Path: "pkg/risk/gate.go", SHA256: "deadbeef", Bytes: 10104, Tracked: true}},
		Untracked: []string{"pkg/backtest/analytics.go"},
		Note:      "快照说明",
	}
	sb, _ := json.Marshal(snap)
	if err := os.WriteFile(snapPath, sb, 0644); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadCodeSnapshot(snapPath)
	if err != nil || loaded.GitHead != "5157006" || loaded.DiffSHA256 != "abc123" {
		t.Fatalf("loadCodeSnapshot: %+v, %v", loaded, err)
	}

	rep := &savedReport{
		PortfolioResult: cur, Label: "main_label", Title: "P0-04a 语义修复后 · 当前规则基线",
		GeneratedAt: "2026-12-16 11:20:00 +08:00", Generator: generatorName, GeneratorVersion: generatorVersion,
		StrategyName: "短线波段", StrategySource: "flag", StrategyImpl: "pkg/strategy 内置插件",
		ParamsSHA256: "hash", EffectiveStrategy: viewStrategy(strategy.DefaultConfig()),
		Overrides: []overrideEntry{}, BaselineNote: "与评估参考（P0 前）差异：+9.72% → +10.30%；原因：P0-04a 让动能衰竭整仓退出正常放行。",
		KeyObservations:     []string{"动能衰竭退出：当前 58 笔 / -164,846 元，参考仅 3 笔 / -5,776 元。", "首处分歧 2024-12-24 后路径级联。"},
		ReferenceComparison: cmp, CodeSnapshot: loaded,
		Dataset:          datasetMeta{StockCount: 15, Stocks: []string{"sh600036"}, CachePath: "cache/backtest_dataset.json", CacheSHA256: "cachehash", DataStart: "2024-01-02", DataEnd: "2026-12-10", Warmup: 120, BacktestStart: "2024-12-18", BacktestEnd: "2026-12-10", TradingDays: 480, BarsPerStock: map[string]int{"sh600036": 600}, IndexCode: "sh000300", IndexBars: 600},
		Execution:        executionMeta{InitialCapital: 1_000_000, SlippageBps: 5, MaxParticipationPct: 0.01, Benchmark: "15 只股票池等权买入持有"},
		ReproduceCommand: "go run ./cmd/backtest -label main_label",
		Disclaimer:       reportDisclaimer,
	}
	rep.Limitations = buildLimitations(rep.Dataset, rep.EffectiveStrategy)
	md := buildReportMarkdown(rep)
	for _, want := range []string{
		"> **报告口径**：P0-04a 语义修复后 · 当前规则基线",
		"## 与评估参考（P0 前）差异",
		"| 区间收益 | 10.30% | 9.72% | +0.58pp |",
		"| 交易笔数 | 522 | 499 | +23 |",
		"与评估参考（P0 前）差异：+9.72% → +10.30%",
		"### 关键观察",
		"动能衰竭退出：当前 58 笔 / -164,846 元，参考仅 3 笔 / -5,776 元。",
		"首处分歧 2024-12-24 后路径级联。",
		"## 代码快照指纹",
		"Git HEAD：`5157006`",
		"diff SHA-256：`abc123`",
		"`pkg/risk/gate.go`",
		"`pkg/backtest/analytics.go`",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("报告缺少片段 %q", want)
		}
	}
	// 参考锚点口径（仅 note、无 reference）应出现「口径说明」而非对比表。
	rep2 := &savedReport{PortfolioResult: cur, Label: "ref_label", Title: "评估参考/回归锚点（P0 前）",
		GeneratedAt: "t", Generator: generatorName, GeneratorVersion: generatorVersion,
		StrategyName: "短线波段", EffectiveStrategy: viewStrategy(strategy.DefaultConfig()),
		Overrides: []overrideEntry{}, BaselineNote: "固定 HEAD gate 口径说明", Disclaimer: reportDisclaimer,
		ReproduceCommand: "go run ./cmd/backtest", Dataset: rep.Dataset, Execution: rep.Execution,
	}
	md2 := buildReportMarkdown(rep2)
	if !strings.Contains(md2, "## 口径说明") || strings.Contains(md2, "## 与评估参考（P0 前）差异") {
		t.Errorf("参考锚点报告章节不符")
	}
}
