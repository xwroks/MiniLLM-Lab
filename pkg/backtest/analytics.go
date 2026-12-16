package backtest

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"aiguling/pkg/matching"
)

// YearStat 单个自然年的表现拆分。
// 口径：以上一年末净值（首年用初始资金）为基数，到该年最后一个交易日收盘；
// 各年收益复利后与区间总收益一致。最大回撤按年内净值相对年内高点（起点含上年末）计算。
type YearStat struct {
	Year            string  `json:"year"`
	Days            int     `json:"days"`
	StartDate       string  `json:"start_date"`
	EndDate         string  `json:"end_date"`
	StrategyReturn  float64 `json:"strategy_return"`
	BenchmarkReturn float64 `json:"benchmark_return"`
	ExcessReturn    float64 `json:"excess_return"`
	MaxDrawdown     float64 `json:"max_drawdown"`
}

// ExitStat 按退出原因（Reason 冒号前的前缀）聚合的归因统计。
type ExitStat struct {
	Reason       string  `json:"reason"`
	Count        int     `json:"count"`
	Wins         int     `json:"wins"`
	WinRate      float64 `json:"win_rate"`
	PnL          float64 `json:"pnl"`
	AvgPnL       float64 `json:"avg_pnl"`
	AvgReturnPct float64 `json:"avg_return_pct"`
	AvgDays      float64 `json:"avg_days"`
	MinDays      int     `json:"min_days"`
	MaxDays      int     `json:"max_days"`
}

// CostEstimate 按累计成交额与名义费率做的一阶成本粗估（非逐笔精确费用）。
type CostEstimate struct {
	TurnoverAmount    float64 `json:"turnover_amount"`
	CommissionRate    float64 `json:"commission_rate"`
	TransferFeeRate   float64 `json:"transfer_fee_rate"`
	StampTaxRate      float64 `json:"stamp_tax_rate"`
	SlippageBps       float64 `json:"slippage_bps"`
	Commission        float64 `json:"commission_estimate"`
	TransferFee       float64 `json:"transfer_fee_estimate"`
	StampTax          float64 `json:"stamp_tax_estimate"`
	Slippage          float64 `json:"slippage_estimate"`
	Total             float64 `json:"total_estimate"`
	PctOfInitial      float64 `json:"pct_of_initial"`
	GrossReturnApprox float64 `json:"gross_return_approx"`
	Note              string  `json:"note"`
}

// YearlyBreakdown 按自然年拆分净值曲线。
func YearlyBreakdown(curve []EquityPointV5, initial float64) []YearStat {
	if len(curve) == 0 {
		return nil
	}
	if initial <= 0 {
		initial = curve[0].Equity
	}
	if initial <= 0 {
		return nil
	}
	prevEquity := initial
	prevBench := initial
	out := make([]YearStat, 0, 4)
	for i := 0; i < len(curve); {
		year := curve[i].Date
		if len(year) > 4 {
			year = year[:4]
		}
		j := i
		for j+1 < len(curve) {
			y := curve[j+1].Date
			if len(y) > 4 {
				y = y[:4]
			}
			if y != year {
				break
			}
			j++
		}
		last := curve[j]
		st := YearStat{
			Year:      year,
			Days:      j - i + 1,
			StartDate: curve[i].Date,
			EndDate:   last.Date,
		}
		if prevEquity > 0 {
			st.StrategyReturn = last.Equity/prevEquity - 1
		}
		if prevBench > 0 {
			st.BenchmarkReturn = last.Benchmark/prevBench - 1
		}
		st.ExcessReturn = st.StrategyReturn - st.BenchmarkReturn
		peak := prevEquity
		for k := i; k <= j; k++ {
			eq := curve[k].Equity
			if eq > peak {
				peak = eq
			}
			if peak > 0 {
				dd := (peak - eq) / peak
				if dd > st.MaxDrawdown {
					st.MaxDrawdown = dd
				}
			}
		}
		prevEquity = last.Equity
		prevBench = last.Benchmark
		out = append(out, st)
		i = j + 1
	}
	return out
}

// ExitAttribution 按退出原因前缀聚合 RoundTrip；按笔数降序、原因升序排列。
func ExitAttribution(rts []RoundTrip) []ExitStat {
	groups := map[string][]RoundTrip{}
	for _, rt := range rts {
		key := exitReasonLabel(rt.Reason)
		groups[key] = append(groups[key], rt)
	}
	out := make([]ExitStat, 0, len(groups))
	for label, list := range groups {
		st := ExitStat{Reason: label, Count: len(list)}
		var pnl, ret, days float64
		minDays, maxDays := 0, 0
		for i, rt := range list {
			pnl += rt.PnL
			ret += rt.ReturnPct
			days += float64(rt.Days)
			if rt.PnL > 0 {
				st.Wins++
			}
			if i == 0 || rt.Days < minDays {
				minDays = rt.Days
			}
			if i == 0 || rt.Days > maxDays {
				maxDays = rt.Days
			}
		}
		st.PnL = pnl
		st.AvgPnL = pnl / float64(len(list))
		st.AvgReturnPct = ret / float64(len(list))
		st.AvgDays = days / float64(len(list))
		st.WinRate = float64(st.Wins) / float64(len(list))
		st.MinDays = minDays
		st.MaxDays = maxDays
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Reason < out[j].Reason
	})
	return out
}

// exitReasonLabel 取策略退出原因的前缀，例如 "时间止损：持有10日..." -> "时间止损"。
func exitReasonLabel(reason string) string {
	r := strings.TrimSpace(reason)
	if r == "" {
		return "未标注"
	}
	for _, sep := range []string{"：", ":"} {
		if i := strings.Index(r, sep); i > 0 {
			r = strings.TrimSpace(r[:i])
			break
		}
	}
	if r == "" {
		return "未标注"
	}
	return r
}

var timeStopHeldRe = regexp.MustCompile(`持有(\d+)日`)

// TimeStopHeldDays 解析时间止损原因中声明的持有天数（"持有N日"）。
func TimeStopHeldDays(reason string) (int, bool) {
	m := timeStopHeldRe.FindStringSubmatch(reason)
	if len(m) != 2 {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return n, true
}

// TimeStopViolations 统计时间止损早于阈值的天数违规笔数：原因声明的持有天数
// 或 RoundTrip 的 entry→exit 天数小于 thresholdDays 即记为违规。
func TimeStopViolations(rts []RoundTrip, thresholdDays int) int {
	if thresholdDays <= 0 {
		return 0
	}
	v := 0
	for _, rt := range rts {
		if !strings.HasPrefix(rt.Reason, "时间止损") {
			continue
		}
		held, ok := TimeStopHeldDays(rt.Reason)
		if !ok {
			held = rt.Days
		}
		if held < thresholdDays || rt.Days < thresholdDays {
			v++
		}
	}
	return v
}

// TimeStopHeldDaysRange 返回时间止损记录中原因文本声明的持有天数范围。
func TimeStopHeldDaysRange(rts []RoundTrip) (minDays, maxDays, count int) {
	for _, rt := range rts {
		if !strings.HasPrefix(rt.Reason, "时间止损") {
			continue
		}
		n, ok := TimeStopHeldDays(rt.Reason)
		if !ok {
			n = rt.Days
		}
		if count == 0 || n < minDays {
			minDays = n
		}
		if count == 0 || n > maxDays {
			maxDays = n
		}
		count++
	}
	return minDays, maxDays, count
}

// EstimateCosts 按累计成交额与名义费率粗估佣金、过户费、印花税与滑点成本。
// 假设：佣金双边、过户费双边、印花税仅卖出（按买卖各半估算）、滑点双边；
// 忽略最低佣金 5 元与逐笔买卖结构，仅用于量级参考。
func EstimateCosts(turnoverAmount, initialCapital, finalEquity, slippageBps float64) *CostEstimate {
	if turnoverAmount < 0 {
		turnoverAmount = 0
	}
	ce := &CostEstimate{
		TurnoverAmount:  turnoverAmount,
		CommissionRate:  matching.CommissionRate,
		TransferFeeRate: matching.TransferFeeRate,
		StampTaxRate:    matching.StampTaxRate,
		SlippageBps:     slippageBps,
	}
	ce.Commission = turnoverAmount * matching.CommissionRate
	ce.TransferFee = turnoverAmount * matching.TransferFeeRate
	ce.StampTax = turnoverAmount * 0.5 * matching.StampTaxRate
	ce.Slippage = turnoverAmount * slippageBps / 10000
	ce.Total = ce.Commission + ce.TransferFee + ce.StampTax + ce.Slippage
	if initialCapital > 0 {
		ce.PctOfInitial = ce.Total / initialCapital
		ce.GrossReturnApprox = (finalEquity+ce.Total)/initialCapital - 1
	}
	ce.Note = "按累计成交额×名义费率的一阶粗估：佣金/过户费双边、印花税卖出单边（按成交额一半估算）、滑点双边；未计最低佣金5元与逐笔结构，且成交额已按含滑点成交价统计，故仅供量级参考。"
	return ce
}
