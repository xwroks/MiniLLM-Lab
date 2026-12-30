package backtest

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func testDate(start time.Time, i int) string {
	return start.AddDate(0, 0, i).Format("2006-01-02")
}

// timeStopDataset 构造一段确定的合成日线：
//   - 前 121 根（下标 0..120）缓慢上涨，让 swing_v1 在预热结束后的首个交易日收盘产生买入信号；
//   - 下标 121 起价格横盘（Open=High=Low=Close），买入后既不会触发止损/止盈/趋势破位，
//     只会在持有天数达到 TimeStopDays 后触发时间止损。
//
// 数据日期固定在 2024 年，确保任何晚于 2024 年的真实系统时间都会让旧的 time.Now() 逻辑
// 立刻把 daysHeld 算成 700+ 日并提前触发时间止损，从而让回归测试在修复前稳定失败。
func timeStopDataset() Dataset {
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.Local)
	const total = 160
	const trendEnd = 120
	var bars, idx []model.Bar
	flatPrice := 0.0
	for i := 0; i < total; i++ {
		d := testDate(start, i)
		var b model.Bar
		switch {
		case i <= trendEnd:
			// 与既有测试类似的温和上涨+正弦波动：ATR% 落在 swing_v1 可入选区间内。
			px := 10 + 0.02*float64(i) + 0.35*math.Sin(float64(i)/1.7)
			b = model.Bar{Date: d, Open: px * 0.998, High: px * 1.015, Low: px * 0.985, Close: px, Volume: 1_000_000}
			flatPrice = px
		case i == trendEnd+1:
			// 买入日：开盘=前收，盘中回踩触发次日前置买区限价，收盘小幅高于成本（约 +0.3%，profitR 始终 <0.5R），
			// 不触发止盈/止损，且价格站在 MA10/MA20 上方，不触发趋势破位/动能衰竭。
			b = model.Bar{Date: d, Open: flatPrice, High: flatPrice * 1.005, Low: flatPrice * 0.95, Close: flatPrice * 1.003, Volume: 1000}
		default:
			// 横盘且缩量：无新候选（成交额低于 MinAmount），价格贴近限价买入成本，
			// 确保 profitR<0.5 从而只会在持有天数达到 TimeStopDays 后触发时间止损。
			px := flatPrice * 0.991
			b = model.Bar{Date: d, Open: px, High: px, Low: px, Close: px, Volume: 1000}
		}
		bars = append(bars, b)
		// 指数与个股同向，保证 regime 不因指数走弱而暂停开仓。
		idx = append(idx, model.Bar{Date: d, Open: b.Open, High: b.High, Low: b.Low, Close: b.Close, Volume: 10_000_000})
	}
	return Dataset{
		Codes:   []string{"sh600000"},
		Names:   map[string]string{"sh600000": "测试"},
		Bars:    map[string][]model.Bar{"sh600000": bars},
		Index:   idx,
		Sectors: map[string]string{"sh600000": "银行"},
	}
}

func runSyntheticSwing(t *testing.T, ds Dataset, overrides *strategy.Config) *PortfolioResult {
	t.Helper()
	res, err := RunPortfolio(ds, PortfolioConfig{
		StartCash: 1_000_000, Warmup: 120, SlippageBps: 5, MaxParticipationPct: 0.01,
		Strategy: strategy.DefaultConfig(), StrategyOverrides: overrides,
		StrategyID: "swing_v1", Game: config.DefaultConfig().EffectiveGame(),
	})
	if err != nil {
		t.Fatalf("RunPortfolio: %v", err)
	}
	return res
}

// TestTimeStopUsesBacktestClock 是 P0-01 回归测试：时间止损的 daysHeld 必须来自回测日 clock。
// 修复前（RunPortfolio 调用 strategy.RunPlugin → Analyze → time.Now()）该测试会因持仓仅 1 天
// 就触发“时间止损：持有 700+ 日”而失败；修复后只在持有满 TimeStopDays 后触发。
func TestTimeStopUsesBacktestClock(t *testing.T) {
	ds := timeStopDataset()
	eff := EffectiveStrategy(PortfolioConfig{Strategy: strategy.DefaultConfig(), StrategyID: "swing_v1"})
	threshold := eff.TimeStopDays
	res := runSyntheticSwing(t, ds, nil)

	if res.ClosedTrades == 0 {
		t.Fatalf("合成数据未产生任何平仓交易：trades=%d roundtrips=%d", res.TradeCount, res.ClosedTrades)
	}
	timeStops := 0
	for _, rt := range res.RoundTrips {
		if !strings.HasPrefix(rt.Reason, "时间止损") {
			continue
		}
		timeStops++
		held, ok := TimeStopHeldDays(rt.Reason)
		if !ok {
			t.Fatalf("时间止损原因无法解析持有天数: %q", rt.Reason)
		}
		if held < threshold {
			t.Errorf("时间止损早于阈值 %d 日：原因声明持有 %d 日（entry=%s exit=%s days=%d）reason=%q",
				threshold, held, rt.EntryDate, rt.ExitDate, rt.Days, rt.Reason)
		}
		if rt.Days < threshold {
			t.Errorf("时间止损 entry→exit 仅 %d 日，早于阈值 %d 日：entry=%s exit=%s reason=%q",
				rt.Days, threshold, rt.EntryDate, rt.ExitDate, rt.Reason)
		}
		// 合成数据总跨度仅 160 个自然日；旧逻辑按真实系统时间会算出 700+ 日。
		if rt.Days > 30 || held > 30 {
			t.Errorf("时间止损持有天数异常偏大（疑似使用系统时间）：days=%d held=%d entry=%s exit=%s reason=%q",
				rt.Days, held, rt.EntryDate, rt.ExitDate, rt.Reason)
		}
		if rt.Days != daysBetween(rt.EntryDate, rt.ExitDate) {
			t.Errorf("RoundTrip.Days=%d 与 entry/exit 日差 %d 不一致", rt.Days, daysBetween(rt.EntryDate, rt.ExitDate))
		}
		// 回测日 clock 必须落在数据区间内，而不是真实当前日期。
		if rt.ExitDate < "2024-01-01" || rt.ExitDate > "2024-12-31" {
			t.Errorf("退出日期 %s 不在合成数据区间 2024 年内", rt.ExitDate)
		}
	}
	if timeStops == 0 {
		t.Fatalf("合成数据未触发时间止损，无法验证时钟修复；roundtrips=%d", len(res.RoundTrips))
	}
	if v := TimeStopViolations(res.RoundTrips, threshold); v != 0 {
		t.Errorf("时间止损早于阈值违规 %d 笔（阈值 %d 日）", v, threshold)
	}
	minHeld, maxHeld, n := TimeStopHeldDaysRange(res.RoundTrips)
	if n == 0 || minHeld < threshold || maxHeld > 30 {
		t.Errorf("时间止损持有天数范围异常：min=%d max=%d n=%d threshold=%d", minHeld, maxHeld, n, threshold)
	}
}

// TestEffectiveStrategyMatchesSwingPlugin 验证 P0-02 的优先级：
// 默认无覆盖时 EffectiveStrategy 与旧 RunPlugin 内部的 plugin.Apply 完全一致；
// 显式覆盖在 plugin.Apply 之后生效，且不会破坏插件其余字段。
func TestEffectiveStrategyMatchesSwingPlugin(t *testing.T) {
	base := strategy.DefaultConfig()
	cfg := PortfolioConfig{Strategy: base, StrategyID: "swing_v1"}
	got := EffectiveStrategy(cfg)
	want := strategy.ResolvePlugin("swing_v1").Apply(base)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("默认生效参数与 plugin.Apply 不一致\n got=%+v\nwant=%+v", got, want)
	}
	// 当前线上 swing_v1 默认值必须由插件决定（而非 DefaultConfig 或 config.json）。
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"Kind", got.Kind, strategy.KindSwing},
		{"RiskPerTradePct", got.RiskPerTradePct, 0.012},
		{"ATRStopMult", got.ATRStopMult, 1.6},
		{"ATRTrailMult", got.ATRTrailMult, 1.8},
		{"TakeProfitR", got.TakeProfitR, 2.8},
		{"RunWinnerR", got.RunWinnerR, 2.8},
		{"FirstTakeR", got.FirstTakeR, 1.0},
		{"SecondTakeR", got.SecondTakeR, 1.8},
		{"FirstTakePct", got.FirstTakePct, 0.3},
		{"SecondTakePct", got.SecondTakePct, 0.3},
		{"PartialTakePct", got.PartialTakePct, 0.4},
		{"BreakevenR", got.BreakevenR, 0.7},
		{"TrailActivateR", got.TrailActivateR, 0.9},
		{"TimeStopDays", got.TimeStopDays, 10},
		{"MinScore", got.MinScore, 54.0},
		{"MaxPositions", got.MaxPositions, 10},
		{"MaxSingleWeight", got.MaxSingleWeight, 0.18},
		{"MaxSectorWeight", got.MaxSectorWeight, 0.34},
		{"MaxSectorCount", got.MaxSectorCount, 3},
		{"FastExitSeconds", got.FastExitSeconds, 20},
	}
	for _, c := range checks {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}

	// 零值覆盖项不应改变任何字段。
	gotEmpty := EffectiveStrategy(PortfolioConfig{Strategy: base, StrategyID: "swing_v1", StrategyOverrides: &strategy.Config{}})
	if !reflect.DeepEqual(gotEmpty, want) {
		t.Fatalf("空覆盖项改变了生效参数：%+v", gotEmpty)
	}

	// 显式覆盖必须覆盖插件硬编码值，同时保留未覆盖的插件默认值。
	ov := &strategy.Config{
		RiskPerTradePct: 0.01,
		MinScore:        58,
		MaxPositions:    8,
		ATRStopMult:     2.2,
		TakeProfitR:     2.5,
		RunWinnerR:      2.5,
		TimeStopDays:    60,
	}
	gotOv := EffectiveStrategy(PortfolioConfig{Strategy: base, StrategyID: "swing_v1", StrategyOverrides: ov})
	ovChecks := []struct {
		name string
		got  any
		want any
	}{
		{"RiskPerTradePct", gotOv.RiskPerTradePct, 0.01},
		{"MinScore", gotOv.MinScore, 58.0},
		{"MaxPositions", gotOv.MaxPositions, 8},
		{"ATRStopMult", gotOv.ATRStopMult, 2.2},
		{"TakeProfitR", gotOv.TakeProfitR, 2.5},
		{"RunWinnerR", gotOv.RunWinnerR, 2.5},
		{"TimeStopDays", gotOv.TimeStopDays, 60},
		// 未覆盖字段保持插件默认
		{"ATRTrailMult", gotOv.ATRTrailMult, 1.8},
		{"FirstTakePct", gotOv.FirstTakePct, 0.3},
		{"BreakevenR", gotOv.BreakevenR, 0.7},
		{"Kind", gotOv.Kind, strategy.KindSwing},
	}
	for _, c := range ovChecks {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("覆盖后 %s = %v, want %v", c.name, c.got, c.want)
		}
	}

	// 零值 Strategy 应回退到 DefaultConfig 再应用插件，与显式传 DefaultConfig 一致。
	gotZeroBase := EffectiveStrategy(PortfolioConfig{StrategyID: "swing_v1"})
	if !reflect.DeepEqual(gotZeroBase, want) {
		t.Fatalf("零值 Strategy 基线生效参数不一致：%+v", gotZeroBase)
	}
}

// TestOverridesChangeBacktestResult 证明覆盖项在插件 Apply 之后真正进入回测：
//   - 默认 swing_v1 时间止损为 10 日；
//   - 覆盖 TimeStopDays=4 后时间止损应提前到 4 日；
//   - 覆盖 MinScore=101 后不应再产生任何交易（插件默认 54 被覆盖）。
func TestOverridesChangeBacktestResult(t *testing.T) {
	ds := timeStopDataset()
	def := runSyntheticSwing(t, ds, nil)
	if def.TradeCount == 0 {
		t.Fatalf("默认配置未产生交易")
	}

	shortStop := runSyntheticSwing(t, ds, &strategy.Config{TimeStopDays: 4})
	if shortStop.TradeCount == 0 || shortStop.ClosedTrades == 0 {
		t.Fatalf("TimeStopDays=4 覆盖后无交易")
	}
	defMin, _, defN := TimeStopHeldDaysRange(def.RoundTrips)
	ovMin, ovMax, ovN := TimeStopHeldDaysRange(shortStop.RoundTrips)
	if defN == 0 || ovN == 0 {
		t.Fatalf("时间止损样本不足：default=%d override=%d; defaultRT=%v overrideRT=%v", defN, ovN, def.RoundTrips, shortStop.RoundTrips)
	}
	if defMin != 10 {
		t.Errorf("默认时间止损应在持有 10 日触发，实际 min=%d; roundTrips=%v", defMin, def.RoundTrips)
	}
	if ovMin != 4 {
		t.Errorf("TimeStopDays=4 覆盖后时间止损应在持有 4 日触发，实际 min=%d", ovMin)
	}
	if ovMax > 6 {
		t.Errorf("TimeStopDays=4 覆盖后仍出现过长持有：max=%d", ovMax)
	}
	if shortStop.AvgHoldDays >= def.AvgHoldDays {
		t.Errorf("TimeStopDays=4 后平均持有应更短：default=%.1f override=%.1f", def.AvgHoldDays, shortStop.AvgHoldDays)
	}
	if reflect.DeepEqual(def.RoundTrips, shortStop.RoundTrips) {
		t.Errorf("TimeStopDays 覆盖未改变 RoundTrips")
	}

	highScore := runSyntheticSwing(t, ds, &strategy.Config{MinScore: 101})
	if highScore.TradeCount != 0 || highScore.ClosedTrades != 0 {
		t.Errorf("MinScore=101 覆盖后不应有交易，实际 trades=%d closed=%d", highScore.TradeCount, highScore.ClosedTrades)
	}
}
