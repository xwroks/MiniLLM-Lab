package research

import (
	"math"
	"sort"
	"strings"

	"aiguling/pkg/backtest"
	"aiguling/pkg/model"
)

// Window 定义评价窗口（dev/OOS/lockbox/full）；窗口边界按自然日期闭区间。
type Window struct {
	Name  string
	Start string
	End   string
}

// E2Windows 为预注册的窗口集合（顺序固定）。
var E2Windows = []Window{
	{Name: "dev", Start: "2024-01-02", End: "2025-06-30"},
	{Name: "oos", Start: "2025-07-01", End: "2026-06-30"},
	{Name: "lockbox", Start: "2026-07-01", End: "2026-12-15"},
	{Name: "full", Start: "2024-01-02", End: "2026-12-15"},
}

// ExitAgg 为窗口内按退出原因前缀聚合的统计。
type ExitAgg struct {
	Reason       string  `json:"reason"`
	Count        int     `json:"count"`
	PnL          float64 `json:"pnl"`
	WinRate      float64 `json:"win_rate"`
	AvgReturnPct float64 `json:"avg_return_pct"`
	AvgDays      float64 `json:"avg_days"`
}

// WindowMetrics 为某一窗口的成本后指标（收益率/回撤/风险调整/换手/退出归因）。
type WindowMetrics struct {
	Window               string    `json:"window"`
	RequestedStart       string    `json:"requested_start"`
	RequestedEnd         string    `json:"requested_end"`
	EffectiveStart       string    `json:"effective_start"`
	EffectiveEnd         string    `json:"effective_end"`
	Days                 int       `json:"days"`
	BaseEquity           float64   `json:"base_equity"`
	EndEquity            float64   `json:"end_equity"`
	TotalReturn          float64   `json:"total_return"`
	Annualized           float64   `json:"annualized_return"`
	BenchmarkPoolReturn  float64   `json:"benchmark_pool_return"`
	BenchmarkPoolAnn     float64   `json:"benchmark_pool_annualized"`
	BenchmarkHS300Return float64   `json:"benchmark_hs300_return"`
	BenchmarkHS300Ann    float64   `json:"benchmark_hs300_annualized"`
	ExcessPoolPeriod     float64   `json:"excess_pool_period"`
	ExcessHS300Period    float64   `json:"excess_hs300_period"`
	ExcessPoolAnn        float64   `json:"excess_pool_ann"`
	ExcessHS300Ann       float64   `json:"excess_hs300_ann"`
	MaxDrawdown          float64   `json:"max_drawdown"`
	BenchmarkPoolMaxDD   float64   `json:"benchmark_pool_max_dd"`
	BenchmarkHS300MaxDD  float64   `json:"benchmark_hs300_max_dd"`
	Sharpe               float64   `json:"sharpe"`
	Sortino              float64   `json:"sortino"`
	Calmar               float64   `json:"calmar"`
	ClosedTrades         int       `json:"closed_trades"`
	WinRate              float64   `json:"win_rate"`
	ProfitFactor         float64   `json:"profit_factor"`
	AvgHoldDays          float64   `json:"avg_hold_days"`
	TurnoverPeriod       float64   `json:"turnover_period"`
	TurnoverAnnualized   float64   `json:"turnover_annualized"`
	TurnoverAmountApprox float64   `json:"turnover_amount_approx"`
	TurnoverAmountExact  float64   `json:"turnover_amount_exact,omitempty"`
	TurnoverIsExact      bool      `json:"turnover_is_exact"`
	RejectCount          int       `json:"reject_count,omitempty"`
	ExitAttribution      []ExitAgg `json:"exit_attribution"`
}

type winCtx struct {
	firstIdx, lastIdx, prevIdx int
	dates                      []string
	baseEq, basePool, baseIdx  float64
}

func indexCloseMap(ds backtest.Dataset) map[string]float64 {
	m := make(map[string]float64, len(ds.Index))
	for _, b := range ds.Index {
		m[b.Date] = b.Close
	}
	return m
}

// windowIndices 定位窗口在 equity curve 上的 [first,last] 与基准（前一交易日或初始资金）。
func windowIndices(res *backtest.PortfolioResult, ds backtest.Dataset, w Window) (winCtx, bool) {
	c := winCtx{firstIdx: -1, lastIdx: -1, prevIdx: -1}
	if res == nil || len(res.EquityCurve) == 0 {
		return c, false
	}
	curve := res.EquityCurve
	for i := range curve {
		if curve[i].Date >= w.Start && c.firstIdx < 0 {
			c.firstIdx = i
		}
		if curve[i].Date <= w.End {
			c.lastIdx = i
		}
	}
	if c.firstIdx < 0 || c.lastIdx < c.firstIdx {
		return c, false
	}
	idxMap := indexCloseMap(ds)
	c.prevIdx = c.firstIdx - 1
	if c.prevIdx >= 0 {
		c.baseEq = curve[c.prevIdx].Equity
		c.basePool = curve[c.prevIdx].Benchmark
		c.baseIdx = idxMap[curve[c.prevIdx].Date]
	} else {
		c.baseEq = res.InitialCapital
		c.basePool = curve[c.firstIdx].Benchmark
		c.baseIdx = idxMap[curve[c.firstIdx].Date]
	}
	c.dates = make([]string, 0, c.lastIdx-c.firstIdx+1)
	for i := c.firstIdx; i <= c.lastIdx; i++ {
		c.dates = append(c.dates, curve[i].Date)
	}
	return c, true
}

func annualizeFromTotal(total float64, days int) float64 {
	if days <= 0 || total <= -1 {
		return -1
	}
	return math.Pow(1+total, 252/float64(days)) - 1
}

// ComputeWindowMetrics 计算单个窗口的成本后指标；基准为 15 只池等权（curve.Benchmark）与
// sh000300（ds.Index）。首窗口（无前一日）基准基点与首日对齐，避免把预热期算入；后续窗口
// 以上一交易日收盘为基点（首日收益计入）。
func ComputeWindowMetrics(res *backtest.PortfolioResult, ds backtest.Dataset, w Window) WindowMetrics {
	out := WindowMetrics{Window: w.Name, RequestedStart: w.Start, RequestedEnd: w.End}
	c, ok := windowIndices(res, ds, w)
	if !ok {
		return out
	}
	curve := res.EquityCurve
	idxMap := indexCloseMap(ds)
	out.EffectiveStart = curve[c.firstIdx].Date
	out.EffectiveEnd = curve[c.lastIdx].Date
	out.Days = c.lastIdx - c.firstIdx + 1
	out.BaseEquity = c.baseEq
	out.EndEquity = curve[c.lastIdx].Equity
	out.TotalReturn = out.EndEquity/c.baseEq - 1
	out.Annualized = annualizeFromTotal(out.TotalReturn, out.Days)
	out.BenchmarkPoolReturn = curve[c.lastIdx].Benchmark/c.basePool - 1
	out.BenchmarkPoolAnn = annualizeFromTotal(out.BenchmarkPoolReturn, out.Days)

	var prevIdxC float64
	if c.prevIdx >= 0 {
		prevIdxC = idxMap[curve[c.prevIdx].Date]
	} else {
		prevIdxC = c.baseIdx
	}
	lastIdxC := prevIdxC
	var rets, retsForSharpe, retsPool, retsIdx []float64
	peak, peakPool, peakIdx := c.baseEq, c.basePool, c.baseIdx
	sumAvg := 0.0
	endIdxC := c.baseIdx
	for i := c.firstIdx; i <= c.lastIdx; i++ {
		p := curve[i]
		ic := idxMap[p.Date]
		if ic <= 0 {
			ic = lastIdxC
		}
		var rEq, rPool, rIdx float64
		if i == c.firstIdx {
			if c.prevIdx >= 0 {
				rEq = p.Equity/c.baseEq - 1
				rPool = p.Benchmark/c.basePool - 1
				rIdx = ic/c.baseIdx - 1
			}
		} else {
			prev := curve[i-1]
			rEq = p.Equity/prev.Equity - 1
			rPool = p.Benchmark/prev.Benchmark - 1
			rIdx = ic/lastIdxC - 1
		}
		rets = append(rets, rEq)
		retsPool = append(retsPool, rPool)
		retsIdx = append(retsIdx, rIdx)
		if !(i == c.firstIdx && c.prevIdx < 0) {
			retsForSharpe = append(retsForSharpe, rEq)
		}
		if p.Equity > peak {
			peak = p.Equity
		}
		if d := (peak - p.Equity) / peak; d > out.MaxDrawdown {
			out.MaxDrawdown = d
		}
		if p.Benchmark > peakPool {
			peakPool = p.Benchmark
		}
		if d := (peakPool - p.Benchmark) / peakPool; d > out.BenchmarkPoolMaxDD {
			out.BenchmarkPoolMaxDD = d
		}
		if ic > peakIdx {
			peakIdx = ic
		}
		if d := (peakIdx - ic) / peakIdx; d > out.BenchmarkHS300MaxDD {
			out.BenchmarkHS300MaxDD = d
		}
		sumAvg += p.Equity
		lastIdxC = ic
		endIdxC = ic
	}
	out.BenchmarkHS300Return = endIdxC/c.baseIdx - 1
	out.BenchmarkHS300Ann = annualizeFromTotal(out.BenchmarkHS300Return, out.Days)
	out.ExcessPoolPeriod = out.TotalReturn - out.BenchmarkPoolReturn
	out.ExcessHS300Period = out.TotalReturn - out.BenchmarkHS300Return
	out.ExcessPoolAnn = out.Annualized - out.BenchmarkPoolAnn
	out.ExcessHS300Ann = out.Annualized - out.BenchmarkHS300Ann

	if len(retsForSharpe) > 1 {
		m, sd := meanStd(retsForSharpe)
		if sd > 0 {
			out.Sharpe = m / sd * math.Sqrt(252)
		}
		// Sortino：下行偏差（全样本负收益平方均值开方）
		down := 0.0
		for _, r := range retsForSharpe {
			if r < 0 {
				down += r * r
			}
		}
		down = math.Sqrt(down / float64(len(retsForSharpe)))
		if down > 0 {
			out.Sortino = m / down * math.Sqrt(252)
		}
	}
	if out.MaxDrawdown > 0 {
		out.Calmar = out.Annualized / out.MaxDrawdown
	}

	// 窗口内平仓交易与退出归因（按 ExitDate 归属）。
	type agg struct {
		n, wins  int
		pnl, ret float64
		days     float64
	}
	am := map[string]*agg{}
	startD, endD := out.EffectiveStart, out.EffectiveEnd
	for _, rt := range res.RoundTrips {
		if rt.ExitDate < startD || rt.ExitDate > endD {
			continue
		}
		out.ClosedTrades++
		if rt.PnL > 0 {
			out.WinRate++ // 临时计数
		}
		out.AvgHoldDays += float64(rt.Days)
		out.TurnoverAmountApprox += float64(rt.Shares) * (rt.EntryPrice + rt.ExitPrice)
		reason := rt.Reason
		if i := strings.Index(reason, "："); i > 0 {
			reason = reason[:i]
		}
		if reason == "" {
			reason = "未知"
		}
		a := am[reason]
		if a == nil {
			a = &agg{}
			am[reason] = a
		}
		a.n++
		a.pnl += rt.PnL
		a.ret += rt.ReturnPct
		a.days += float64(rt.Days)
		if rt.PnL > 0 {
			a.wins++
		}
	}
	if out.ClosedTrades > 0 {
		out.WinRate /= float64(out.ClosedTrades)
		out.AvgHoldDays /= float64(out.ClosedTrades)
	}
	// ProfitFactor 需盈亏金额，重新汇总。
	winsAmt, lossAmt := 0.0, 0.0
	for _, rt := range res.RoundTrips {
		if rt.ExitDate < startD || rt.ExitDate > endD {
			continue
		}
		if rt.PnL > 0 {
			winsAmt += rt.PnL
		} else if rt.PnL < 0 {
			lossAmt += -rt.PnL
		}
	}
	if lossAmt > 0 {
		out.ProfitFactor = winsAmt / lossAmt
	} else if winsAmt > 0 {
		out.ProfitFactor = math.Inf(1)
	}
	reasons := make([]string, 0, len(am))
	for r := range am {
		reasons = append(reasons, r)
	}
	sort.Slice(reasons, func(i, j int) bool {
		if am[reasons[i]].n != am[reasons[j]].n {
			return am[reasons[i]].n > am[reasons[j]].n
		}
		return reasons[i] < reasons[j]
	})
	for _, r := range reasons {
		a := am[r]
		ea := ExitAgg{Reason: r, Count: a.n, PnL: a.pnl}
		if a.n > 0 {
			ea.WinRate = float64(a.wins) / float64(a.n)
			ea.AvgReturnPct = a.ret / float64(a.n)
			ea.AvgDays = a.days / float64(a.n)
		}
		out.ExitAttribution = append(out.ExitAttribution, ea)
	}
	// 换手：全窗口（firstIdx=0 且 lastIdx=末点）用回测精确 TurnoverAmount；其余用逐笔近似。
	avgEq := sumAvg / float64(out.Days)
	isFull := c.firstIdx == 0 && c.lastIdx == len(curve)-1
	if isFull && res.TurnoverAmount > 0 {
		out.TurnoverIsExact = true
		out.TurnoverAmountExact = res.TurnoverAmount
		out.TurnoverAmountApprox = res.TurnoverAmount
		out.RejectCount = res.RejectCount
	} else {
		out.TurnoverAmountExact = 0
	}
	amt := out.TurnoverAmountApprox
	if avgEq > 0 {
		out.TurnoverPeriod = amt / avgEq
		out.TurnoverAnnualized = out.TurnoverPeriod * 252 / float64(out.Days)
	}
	return out
}

// WindowDailyReturns 返回窗口内每日策略收益（与 ComputeWindowMetrics 同基点口径）。
func WindowDailyReturns(res *backtest.PortfolioResult, ds backtest.Dataset, w Window) []float64 {
	c, ok := windowIndices(res, ds, w)
	if !ok {
		return nil
	}
	curve := res.EquityCurve
	idxMap := indexCloseMap(ds)
	var out []float64
	prevIdxC := 0.0
	if c.prevIdx >= 0 {
		prevIdxC = idxMap[curve[c.prevIdx].Date]
	}
	for i := c.firstIdx; i <= c.lastIdx; i++ {
		p := curve[i]
		var r float64
		if i == c.firstIdx {
			if c.prevIdx >= 0 {
				r = p.Equity/c.baseEq - 1
			}
		} else {
			r = p.Equity/curve[i-1].Equity - 1
		}
		out = append(out, r)
		_ = prevIdxC
	}
	return out
}

// WindowDailyExcess 返回窗口内每日超额：strategy daily return − benchmark daily return；
// benchmark = "hs300" 用 ds.Index 收盘，其余用 15 只池等权（curve.Benchmark）。
func WindowDailyExcess(res *backtest.PortfolioResult, ds backtest.Dataset, w Window, benchmark string) []float64 {
	c, ok := windowIndices(res, ds, w)
	if !ok {
		return nil
	}
	curve := res.EquityCurve
	idxMap := indexCloseMap(ds)
	var prevBench float64
	if strings.EqualFold(benchmark, "hs300") {
		if c.prevIdx >= 0 {
			prevBench = idxMap[curve[c.prevIdx].Date]
		} else {
			prevBench = c.baseIdx
		}
	} else {
		prevBench = c.basePool
	}
	out := make([]float64, 0, c.lastIdx-c.firstIdx+1)
	for i := c.firstIdx; i <= c.lastIdx; i++ {
		p := curve[i]
		var rEq, rBench float64
		if i == c.firstIdx {
			if c.prevIdx >= 0 {
				rEq = p.Equity/c.baseEq - 1
				if strings.EqualFold(benchmark, "hs300") {
					rBench = idxMap[p.Date]/c.baseIdx - 1
				} else {
					rBench = p.Benchmark/c.basePool - 1
				}
			}
		} else {
			prev := curve[i-1]
			rEq = p.Equity/prev.Equity - 1
			if strings.EqualFold(benchmark, "hs300") {
				rBench = idxMap[p.Date]/prevBench - 1
			} else {
				rBench = p.Benchmark/prev.Benchmark - 1
			}
		}
		out = append(out, rEq-rBench)
		if strings.EqualFold(benchmark, "hs300") {
			prevBench = idxMap[p.Date]
		}
	}
	return out
}

// SliceDataset 返回仅含 [start,end] 日期区间的新数据集（用于 G0 窗口归因重跑）。
func SliceDataset(ds backtest.Dataset, start, end string) backtest.Dataset {
	out := backtest.Dataset{Codes: append([]string(nil), ds.Codes...), Bars: map[string][]model.Bar{}, Index: nil, Sectors: ds.Sectors, Names: ds.Names}
	for _, c := range ds.Codes {
		for _, b := range ds.Bars[c] {
			if b.Date >= start && b.Date <= end {
				out.Bars[c] = append(out.Bars[c], b)
			}
		}
	}
	for _, b := range ds.Index {
		if b.Date >= start && b.Date <= end {
			out.Index = append(out.Index, b)
		}
	}
	return out
}
