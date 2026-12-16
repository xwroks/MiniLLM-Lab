package backtest

import (
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestYearlyBreakdownChainsAndCompounds(t *testing.T) {
	curve := []EquityPointV5{
		{Date: "2024-12-30", Equity: 1100, Benchmark: 1050},
		{Date: "2024-12-31", Equity: 1000, Benchmark: 1020},
		{Date: "2025-01-02", Equity: 1050, Benchmark: 1040},
		{Date: "2025-06-30", Equity: 950, Benchmark: 980},
		{Date: "2025-12-31", Equity: 1100, Benchmark: 1100},
		{Date: "2026-01-05", Equity: 1000, Benchmark: 1080},
		{Date: "2026-12-10", Equity: 990, Benchmark: 1000},
	}
	years := YearlyBreakdown(curve, 1000)
	if len(years) != 3 {
		t.Fatalf("years=%d want 3: %+v", len(years), years)
	}
	// 2024：以初始资金 1000 为基数；年内先涨到 1100 再回撤到 1000。
	y := years[0]
	if y.Year != "2024" || y.Days != 2 || y.StartDate != "2024-12-30" || y.EndDate != "2024-12-31" {
		t.Errorf("2024 meta=%+v", y)
	}
	if !almostEqual(y.StrategyReturn, 0, 1e-12) {
		t.Errorf("2024 strategy return=%.6f want 0", y.StrategyReturn)
	}
	if !almostEqual(y.BenchmarkReturn, 0.02, 1e-12) {
		t.Errorf("2024 benchmark return=%.6f want 0.02", y.BenchmarkReturn)
	}
	if !almostEqual(y.MaxDrawdown, 100.0/1100.0, 1e-12) {
		t.Errorf("2024 maxDD=%.6f want %.6f", y.MaxDrawdown, 100.0/1100.0)
	}
	// 2025：以上年末 1000 为基数，含 2025 首个交易日收益；最高 1050 后最低 950。
	y = years[1]
	if !almostEqual(y.StrategyReturn, 0.10, 1e-12) {
		t.Errorf("2025 strategy return=%.6f want 0.10", y.StrategyReturn)
	}
	if !almostEqual(y.BenchmarkReturn, 1100.0/1020.0-1, 1e-12) {
		t.Errorf("2025 benchmark return=%.6f want %.6f", y.BenchmarkReturn, 1100.0/1020.0-1)
	}
	if !almostEqual(y.MaxDrawdown, 100.0/1050.0, 1e-12) {
		t.Errorf("2025 maxDD=%.6f want %.6f", y.MaxDrawdown, 100.0/1050.0)
	}
	if y.Days != 3 || y.StartDate != "2025-01-02" || y.EndDate != "2025-12-31" {
		t.Errorf("2025 meta=%+v", y)
	}
	// 2026：以上年末 1100 为基数；从 1100 跌到 990。
	y = years[2]
	if !almostEqual(y.StrategyReturn, 990.0/1100.0-1, 1e-12) {
		t.Errorf("2026 strategy return=%.6f", y.StrategyReturn)
	}
	if !almostEqual(y.BenchmarkReturn, 1000.0/1100.0-1, 1e-12) {
		t.Errorf("2026 benchmark return=%.6f", y.BenchmarkReturn)
	}
	if !almostEqual(y.MaxDrawdown, 110.0/1100.0, 1e-12) {
		t.Errorf("2026 maxDD=%.6f want 0.1", y.MaxDrawdown)
	}
	// 各年收益复利应还原区间总收益（首点为初始资金，末点为 990）。
	comp := 1.0
	for _, y := range years {
		comp *= 1 + y.StrategyReturn
	}
	if !almostEqual(comp, 990.0/1000.0, 1e-12) {
		t.Errorf("compounded yearly returns=%.6f want 0.99", comp)
	}
	if got := YearlyBreakdown(nil, 1000); got != nil {
		t.Errorf("nil curve should return nil, got %v", got)
	}
}

func TestExitAttributionGroupsByReasonPrefix(t *testing.T) {
	rts := []RoundTrip{
		{Reason: "时间止损：持有10日仅+0.1R，资金效率不足", PnL: -100, ReturnPct: -0.01, Days: 11},
		{Reason: "时间止损：持有10日仅+0.2R，资金效率不足", PnL: -50, ReturnPct: -0.005, Days: 11},
		{Reason: "分批止盈①：达到1.0R，卖出100股，剩余仓位上移止损", PnL: 200, ReturnPct: 0.05, Days: 5},
		{Reason: "策略止损：现价10.00 跌破止损10.50（-1.0R）", PnL: -300, ReturnPct: -0.03, Days: 2},
		{Reason: "趋势破位：价格与MA20均跌破MA60", PnL: -80, ReturnPct: -0.01, Days: 4},
		{Reason: "动能衰竭：持有3日仍亏损且跌破MA10，短线逻辑失效", PnL: -20, ReturnPct: -0.002, Days: 5},
		{Reason: "分批止盈③：达到2.8R，全部兑现200股", PnL: 400, ReturnPct: 0.10, Days: 9},
		{Reason: "未知原因没有冒号", PnL: 0, ReturnPct: 0, Days: 3},
		{Reason: "", PnL: 0, ReturnPct: 0, Days: 0},
	}
	stats := ExitAttribution(rts)
	byReason := map[string]ExitStat{}
	for _, s := range stats {
		byReason[s.Reason] = s
	}
	ts, ok := byReason["时间止损"]
	if !ok {
		t.Fatalf("缺少时间止损分组：%+v", stats)
	}
	if ts.Count != 2 || ts.Wins != 0 || !almostEqual(ts.WinRate, 0, 1e-12) {
		t.Errorf("时间止损统计错误：%+v", ts)
	}
	if !almostEqual(ts.PnL, -150, 1e-9) || !almostEqual(ts.AvgPnL, -75, 1e-9) ||
		!almostEqual(ts.AvgReturnPct, -0.0075, 1e-12) || !almostEqual(ts.AvgDays, 11, 1e-12) ||
		ts.MinDays != 11 || ts.MaxDays != 11 {
		t.Errorf("时间止损聚合错误：%+v", ts)
	}
	if got := byReason["分批止盈①"]; got.Count != 1 || got.Wins != 1 || !almostEqual(got.WinRate, 1, 1e-12) {
		t.Errorf("分批止盈①统计错误：%+v", got)
	}
	for _, label := range []string{"策略止损", "趋势破位", "动能衰竭", "分批止盈③", "未知原因没有冒号", "未标注"} {
		if _, ok := byReason[label]; !ok {
			t.Errorf("缺少分组 %q：%+v", label, byReason)
		}
	}
	if len(stats) != 8 {
		t.Errorf("分组数=%d want 8", len(stats))
	}
	// 按笔数降序
	for i := 1; i < len(stats); i++ {
		if stats[i-1].Count < stats[i].Count {
			t.Errorf("未按笔数降序：%+v", stats)
		}
	}
	if stats[0].Reason != "时间止损" {
		t.Errorf("首组应为时间止损，实际 %q", stats[0].Reason)
	}
	if got := ExitAttribution(nil); len(got) != 0 {
		t.Errorf("nil round trips should return empty, got %v", got)
	}
}

func TestTimeStopHeldDaysAndViolations(t *testing.T) {
	if n, ok := TimeStopHeldDays("时间止损：持有10日仅+0.2R，资金效率不足"); !ok || n != 10 {
		t.Errorf("TimeStopHeldDays=%d,%v want 10,true", n, ok)
	}
	if _, ok := TimeStopHeldDays("策略止损：现价10.00 跌破止损10.50（-1.0R）"); ok {
		t.Errorf("非时间止损原因不应解析出持有天数")
	}
	if _, ok := TimeStopHeldDays("时间止损：持有零日"); ok {
		t.Errorf("非法格式不应解析成功")
	}

	rts := []RoundTrip{
		{Reason: "时间止损：持有9日仅+0.1R", Days: 10},  // 违规：声明持有 9 < 10
		{Reason: "时间止损：持有10日仅+0.1R", Days: 11}, // 正常
		{Reason: "时间止损：持有12日仅+0.2R", Days: 4},  // 违规：entry→exit 天数 4 < 10
		{Reason: "策略止损：现价10.00 跌破止损10.50", Days: 1},
	}
	if v := TimeStopViolations(rts, 10); v != 2 {
		t.Errorf("TimeStopViolations=%d want 2", v)
	}
	if v := TimeStopViolations(rts, 0); v != 0 {
		t.Errorf("threshold<=0 应返回 0，实际 %d", v)
	}
	minHeld, maxHeld, count := TimeStopHeldDaysRange(rts)
	if count != 3 || minHeld != 9 || maxHeld != 12 {
		t.Errorf("range=(%d,%d,%d) want (9,12,3)", minHeld, maxHeld, count)
	}
	// 修复时钟后的真实回测中，时间止损声明的持有天数必须 >= 阈值。
	clean := []RoundTrip{
		{Reason: "时间止损：持有10日仅+0.1R", Days: 11},
		{Reason: "时间止损：持有10日仅+0.2R", Days: 11},
	}
	if v := TimeStopViolations(clean, 10); v != 0 {
		t.Errorf("正常样本不应有违规，实际 %d", v)
	}
}

func TestEstimateCosts(t *testing.T) {
	ce := EstimateCosts(100_000_000, 1_000_000, 1_100_000, 5)
	if !almostEqual(ce.Commission, 25_000, 1e-6) {
		t.Errorf("commission=%.2f want 25000", ce.Commission)
	}
	if !almostEqual(ce.TransferFee, 1_000, 1e-6) {
		t.Errorf("transfer=%.2f want 1000", ce.TransferFee)
	}
	if !almostEqual(ce.StampTax, 25_000, 1e-6) {
		t.Errorf("stamp=%.2f want 25000", ce.StampTax)
	}
	if !almostEqual(ce.Slippage, 50_000, 1e-6) {
		t.Errorf("slippage=%.2f want 50000", ce.Slippage)
	}
	if !almostEqual(ce.Total, 101_000, 1e-6) {
		t.Errorf("total=%.2f want 101000", ce.Total)
	}
	if !almostEqual(ce.PctOfInitial, 0.101, 1e-12) {
		t.Errorf("pct=%.6f want 0.101", ce.PctOfInitial)
	}
	if !almostEqual(ce.GrossReturnApprox, 0.201, 1e-12) {
		t.Errorf("gross=%.6f want 0.201", ce.GrossReturnApprox)
	}
	if ce.Note == "" {
		t.Errorf("成本估算应带口径说明")
	}
	zero := EstimateCosts(0, 1_000_000, 1_100_000, 5)
	if zero.Total != 0 || !almostEqual(zero.GrossReturnApprox, 0.10, 1e-12) {
		t.Errorf("zero turnover estimate=%+v", zero)
	}
}
