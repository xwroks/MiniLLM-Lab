package opportunity

import (
	"math"
	"sort"
	"time"

	"aiguling/pkg/marketboard"
)

// ShortTermScore 评估一只股票未来 1–2 个交易日的短线候选资格与优先级（0–100）。
// 它只做全市场快照层的粗筛：强日内承接、温和放量、资金流入、不过热、可交易。
// 精细的 2 日空间/EV2 由策略层结合日线计算，避免用单一分数直接下单。
func ShortTermScore(s *marketboard.Stock) (float64, bool) {
	if s == nil || s.Code == "" || s.Price <= 0 {
		return 0, false
	}
	if s.IsST || s.IsNew || s.IsHalt || s.LimitUp || s.LimitDown || s.Broken {
		return 0, false
	}
	if s.Price < 2 {
		return 0, false
	}
	if s.Amount > 0 && s.Amount < 5e7 {
		return 0, false
	}
	if s.FloatCap > 0 && s.FloatCap < 5e8 {
		return 0, false
	}
	// 过热或破位不参与短线轮动。
	if s.Pct < -6.5 || s.Pct > 9.5 {
		return 0, false
	}
	if s.Pct60 > 65 || s.Pct60 < -35 {
		return 0, false
	}
	if s.Price <= 0 || s.PrevClose > 0 && s.Pct > 9.8 {
		return 0, false
	}
	score := 35.0
	// 日内位置：收在当日上半区、有承接，避免接飞刀。
	if s.High > s.Low && s.Price > 0 {
		pos := (s.Price - s.Low) / (s.High - s.Low)
		score += clampF(pos, 0, 1) * 22
		if pos < 0.35 {
			score -= 10
		}
	} else {
		score += 8
	}
	// 当日涨幅甜点区：0%～5% 强承接，不追涨停。
	switch {
	case s.Pct >= 0.5 && s.Pct <= 5:
		score += 14
	case s.Pct > 5 && s.Pct <= 7.5:
		score += 8
	case s.Pct >= -2 && s.Pct < 0.5:
		score += 5
	case s.Pct < -4:
		score -= 6
	}
	// 量比：1.0～2.8 温和放量最佳，过度放量扣分。
	switch {
	case s.VolumeRatio >= 1.1 && s.VolumeRatio <= 2.8:
		score += 12
	case s.VolumeRatio > 2.8 && s.VolumeRatio <= 4.5:
		score += 5
	case s.VolumeRatio > 4.5:
		score -= 4
	case s.VolumeRatio > 0 && s.VolumeRatio < 0.7:
		score -= 4
	}
	// 换手：3%～12% 活跃且不过热。
	switch {
	case s.Turnover >= 3 && s.Turnover <= 12:
		score += 8
	case s.Turnover > 12 && s.Turnover <= 18:
		score += 3
	case s.Turnover > 22:
		score -= 5
	}
	// 主力资金净流入。
	switch {
	case s.MainInflowRatio >= 5:
		score += 10
	case s.MainInflowRatio >= 2:
		score += 7
	case s.MainInflowRatio >= 0:
		score += 3
	case s.MainInflowRatio <= -5:
		score -= 8
	}
	// 60 日趋势：温和上行或超跌修复均可，过度透支扣分。
	switch {
	case s.Pct60 >= 0 && s.Pct60 <= 30:
		score += 10
	case s.Pct60 > 30 && s.Pct60 <= 50:
		score += 5
	case s.Pct60 >= -20 && s.Pct60 < 0:
		score += 4
	}
	// 投机热度只做小幅加权，避免题材垃圾股霸榜。
	if s.SpeculationScore > 0 {
		score += clampF(s.SpeculationScore/100, 0, 1) * 5
	}
	// 风险分高则扣分。
	if s.RiskScore > 60 {
		score -= clampF((s.RiskScore-60)/40, 0, 1) * 12
	}
	return clampF(score, 0, 100), true
}

// ShortTermCodes 对全市场快照做短线粗筛并返回前 limit 只代码（按短线分降序、成交额降序）。
func ShortTermCodes(snap *marketboard.Snapshot, limit int) []string {
	if snap == nil || len(snap.Stocks) == 0 || limit <= 0 {
		return nil
	}
	type scored struct {
		code  string
		score float64
		amt   float64
	}
	list := make([]scored, 0, 128)
	for i := range snap.Stocks {
		s := &snap.Stocks[i]
		if sc, ok := ShortTermScore(s); ok {
			list = append(list, scored{code: s.Code, score: sc, amt: s.Amount})
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if math.Abs(list[i].score-list[j].score) > 0.001 {
			return list[i].score > list[j].score
		}
		return list[i].amt > list[j].amt
	})
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]string, 0, len(list))
	for _, x := range list {
		out = append(out, x.code)
	}
	return out
}

// sessionLiquidityFloor 把全天 5000 万成交额门槛折算为当前时段应达到的累计成交额。
// 开盘初期快照的当日累计成交额只有全天的一小部分，若直接用全天门槛会把大多数
// 活跃股挡在决策池外（例如 09:45 仅剩 515 只）；盘前快照若带昨日全天成交额则直接按全天门槛判断。
func sessionLiquidityFloor(asOf time.Time, fullDay float64) float64 {
	if asOf.IsZero() {
		return fullDay
	}
	cst := time.FixedZone("CST", 8*3600)
	t := asOf.In(cst)
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return fullDay
	}
	hm := t.Hour()*60 + t.Minute()
	const (
		open      = 9*60 + 30
		morning   = 11*60 + 30
		afternoon = 13 * 60
		close     = 15 * 60
	)
	elapsed := 0
	switch {
	case hm < open:
		return fullDay
	case hm <= morning:
		elapsed = hm - open
	case hm < afternoon:
		elapsed = morning - open
	case hm <= close:
		elapsed = (morning - open) + (hm - afternoon)
	default:
		return fullDay
	}
	frac := float64(elapsed) / 240.0
	if frac < 0.06 {
		frac = 0.06
	}
	if frac > 1 {
		frac = 1
	}
	return fullDay * frac
}

// CandidateUniverseCodes 返回全市场通过基础可交易性过滤的全部代码，供决策层按账号资格二次过滤。
// limit<=0 表示不截断；显式设置上限时按成交额降序截取，仅作为回退/限流开关。
func CandidateUniverseCodes(snap *marketboard.Snapshot, limit int) []string {
	if snap == nil || len(snap.Stocks) == 0 {
		return nil
	}
	floor := sessionLiquidityFloor(snap.AsOf, 5e7)
	type entry struct {
		code string
		amt  float64
	}
	list := make([]entry, 0, len(snap.Stocks))
	for i := range snap.Stocks {
		s := &snap.Stocks[i]
		if !candidateWithAmountFloor(s, nil, floor) {
			continue
		}
		list = append(list, entry{code: s.Code, amt: s.Amount})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if math.Abs(list[i].amt-list[j].amt) > 0.001 {
			return list[i].amt > list[j].amt
		}
		return list[i].code < list[j].code
	})
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	out := make([]string, 0, len(list))
	for _, x := range list {
		out = append(out, x.code)
	}
	return out
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
