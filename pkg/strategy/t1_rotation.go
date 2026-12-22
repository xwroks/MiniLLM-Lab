package strategy

import (
	"fmt"
	"math"
	"time"

	"aiguling/pkg/model"
)

// stopDistance 返回策略口径的止损距离：ATRStopMult × ATR，并施加最小止损百分比。
// 普通策略维持 2.5% 下限；T+1 轮动策略使用 cfg.MinStopPct（默认 2%）。
func stopDistance(price, atr float64, cfg Config) float64 {
	if price <= 0 {
		return 0
	}
	d := cfg.ATRStopMult * atr
	minPct := 0.025
	if cfg.EnableT1Rotation && cfg.MinStopPct > 0 {
		minPct = cfg.MinStopPct
	}
	if floor := price * minPct; d < floor {
		d = floor
	}
	return d
}

// rotationEdge 计算未来 1–2 个交易日的获利空间、风险、盈亏比、达标概率与期望收益。
// 不承诺收益；它是排序与准入门槛的统一口径，后续可用回测校准 Prob2。
func rotationEdge(m Metrics, q model.Stock, score, dayPos, vwap, stopDist float64, cfg Config) (upsidePct, riskPct, rr2, prob2, ev2 float64) {
	price := q.Price
	if price <= 0 {
		return
	}
	atr := m.ATR
	if atr <= 0 {
		atr = price * 0.03
	}
	if stopDist <= 0 {
		stopDist = stopDistance(price, atr, cfg)
	}
	riskPct = stopDist / price
	room := upsideRoom(m, price, atr)
	if maxRoom := math.Max(price*0.10, 3*atr); room > maxRoom {
		room = maxRoom
	}
	if room < 0 {
		room = 0
	}
	upsidePct = room / price
	if riskPct > 0 {
		rr2 = upsidePct / riskPct
	}
	baseP := 0.50 + (score-55)/100*0.30
	if dayPos > 0.85 {
		baseP -= 0.05
	}
	if vwap > 0 && price < vwap*0.98 {
		baseP -= 0.03
	}
	if atr/price > 0.06 {
		baseP -= 0.02
	}
	if m.VolRatio >= 1.2 {
		baseP += 0.02
	}
	if upsidePct > 0.055 {
		baseP -= math.Min(0.12, (upsidePct-0.055)/0.05*0.12)
	}
	prob2 = clamp(baseP, 0.35, 0.75)
	// 往返成本约 0.15%，直接从期望收益中扣除。
	ev2 = prob2*upsidePct - (1-prob2)*riskPct - 0.0015
	return
}

// adjustScoreForRotation 是轮动模式的择时修正：不惩罚日内强势位置与均价溢价，
// 只对明显长上影和盈亏比不足做有限扣分。
func adjustScoreForRotation(score float64, q model.Stock, odds float64) float64 {
	if q.High > q.Low && q.Price > 0 {
		upper := (q.High - q.Price) / (q.High - q.Low)
		if upper > 0.55 {
			score -= math.Min(4, (upper-0.55)*10)
		}
	}
	if odds > 0 {
		if odds < 1.2 {
			score -= (1.2 - odds) * 10
		} else if odds >= 2.0 {
			score += math.Min(3, (odds-2.0)*2)
		}
	}
	return clamp(score, 0, 100)
}

// rotationEntryStyle 选择 T+1 轮动买入模式：
// 尾盘先手（14:35 后）/ 强势确认（日内强、站上均价或临近突破）/ 回踩承接。
func rotationEntryStyle(m Metrics, q model.Stock, c Candidate, now time.Time) string {
	hm := 0
	if !now.IsZero() {
		lt := now.In(tradingTZ)
		hm = lt.Hour()*60 + lt.Minute()
	}
	if hm >= 14*60+35 && hm < 15*60 {
		return "tail"
	}
	if c.DayPos >= 55 && (c.VWAP <= 0 || c.Price >= c.VWAP) && (c.Score >= 58 || m.VolRatio >= 1.2) {
		return "strong"
	}
	if m.VolRatio >= 1.3 && m.High20 > 0 && c.Price >= m.High20*0.97 {
		return "strong"
	}
	return "pullback"
}

// applyRotationEntry 为轮动候选计算买区与入场风格：
// strong/tail 以现价作为初始限价，由执行层按信心 B1/B2/B3 小幅上浮；pullback 使用动态低吸买区。
func applyRotationEntry(c *Candidate, m Metrics, q model.Stock, stopDist, vwap, dayPos float64, now time.Time, cfg Config) {
	if c == nil {
		return
	}
	c.HorizonDays = cfg.HorizonDays
	c.EntryStyle = rotationEntryStyle(m, q, *c, now)
	if c.EntryStyle == "strong" || c.EntryStyle == "tail" {
		px := math.Round(c.Price*100) / 100
		low := math.Max(c.Price-stopDist+0.3*m.ATR, c.Price-0.35*math.Max(m.ATR, c.Price*0.01))
		low = math.Round(math.Min(low, px-0.01)*100) / 100
		if low <= 0 {
			low = math.Round(math.Max(c.Price*0.95, 0.01)*100) / 100
		}
		c.Entry = px
		c.EntryLow = low
		return
	}
	if cfg.LimitEntry {
		c.Entry, c.EntryLow = entryZone(*c, stopDist, vwap, dayPos)
	}
}

// rotationSellable 判断持仓是否已过 T+1；ctx 有交易日数据时优先用交易日数。
func rotationSellable(ctx holdContext, pos *model.Position, now time.Time) (bool, int) {
	if ctx.tradingDaysValid {
		return ctx.tradingDays >= 1, ctx.tradingDays
	}
	if pos == nil {
		return false, 0
	}
	today := now.In(tradingTZ).Format("2006-01-02")
	sellable := pos.BuyDate == "" || pos.BuyDate < today
	if pos.TodayBuyDate == today && pos.TodayBuyShares >= pos.Shares {
		sellable = false
	}
	return sellable, daysHeld(pos.BuyDate, now)
}

// rotationHoldMetrics 计算持仓的保留评分、剩余 2 日空间与估算的 2 日期望收益。
func rotationHoldMetrics(pos *model.Position, q model.Stock, m Metrics, cfg Config) (score, remainingPct, holdEV2 float64) {
	if pos == nil || q.Price <= 0 {
		return 0, 0, 0
	}
	atr := m.ATR
	if atr <= 0 {
		atr = q.Price * 0.03
	}
	room := upsideRoom(m, q.Price, atr)
	if capRoom := math.Max(q.Price*0.10, 3*atr); room > capRoom {
		room = capRoom
	}
	if room < 0 {
		room = 0
	}
	remainingPct = room / q.Price * 100
	s := 0.0
	if m.MA5 > 0 && q.Price > m.MA5 {
		s += 15
	} else {
		s -= 10
	}
	if m.MA5 > 0 && m.MA10 > 0 && m.MA5 > m.MA10 {
		s += 15
	} else {
		s -= 10
	}
	if m.MA10 > 0 && m.MA20 > 0 && m.MA10 > m.MA20 {
		s += 15
	} else {
		s -= 8
	}
	if m.MA20 > 0 && m.MA60 > 0 && m.MA20 > m.MA60 {
		s += 10
	} else {
		s -= 8
	}
	switch {
	case m.Ret5 > 0:
		s += 10
	case m.Ret5 < -0.04:
		s -= 10
	}
	if m.RSI >= 45 && m.RSI <= 75 {
		s += 10
	} else if m.RSI > 82 || m.RSI < 35 {
		s -= 8
	}
	if m.VolRatio >= 1.0 && m.VolRatio <= 2.5 {
		s += 10
	} else if m.VolRatio > 3.5 {
		s -= 5
	}
	if remainingPct >= 3 {
		s += 10
	} else if remainingPct < 1.5 {
		s -= 10
	}
	profitPct := (q.Price - pos.AvgCost) / pos.AvgCost * 100
	if profitPct > 0 {
		s += 5
	}
	if profitPct < -5 {
		s -= 10
	}
	if m.MA10 > 0 && q.Price < m.MA10 && profitPct < 0 {
		s -= 10
	}
	score = clamp(s, 0, 100)
	riskPct := stopDistance(q.Price, atr, cfg) / q.Price
	p2 := clamp(0.42+score/100*0.35, 0.35, 0.72)
	holdEV2 = p2*(remainingPct/100) - (1-p2)*riskPct - 0.0015
	return
}

// rotationHoldingPlan 是 T+1 轮动持仓的退出/保留决策：
//   - 当日买入锁定不卖；
//   - 达到 2 日目标或 ATR 止盈全卖；1R 先卖一半锁利；
//   - T+2 仍未达到最低浮盈、动能衰竭、趋势破位则退出；
//   - 仅当 HoldScore 与剩余 2 日空间均达标时保留，强势仓用移动止损保护。
func rotationHoldingPlan(pos *model.Position, q model.Stock, m Metrics, cfg Config, now time.Time, ctx holdContext, h Holding, atr, stop, riskDenom, target, profitR float64, stage int, atLimitUp bool) (Holding, *Action) {
	sellable, heldDays := rotationSellable(ctx, pos, now)
	holdScore, remPct, holdEV2 := rotationHoldMetrics(pos, q, m, cfg)
	h.HoldScore = round2(holdScore)
	h.RemainingUpsidePct = round2(remPct)
	h.HoldEV2 = math.Round(holdEV2*10000) / 10000
	h.Holdable = holdScore >= cfg.HoldMinScore && remPct >= cfg.HoldMinUpsidePct
	remainDays := cfg.HorizonDays - heldDays
	if remainDays < 1 {
		remainDays = 1
	}
	h.ExpectedHoldDays = remainDays
	profitPct := 0.0
	if pos.AvgCost > 0 {
		profitPct = (q.Price - pos.AvgCost) / pos.AvgCost * 100
	}
	if !sellable {
		if q.Price <= stop {
			h.State = "T+1锁定·明日止损"
		} else {
			h.State = "T+1锁定·持有观察"
		}
		return h, nil
	}
	if q.Price <= stop {
		h.State = "已触发止损"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("轮动止损：现价%.2f 跌破止损%.2f（%+.1fR）", q.Price, stop, profitR),
			Kind:   "stop", Stop: stop,
		}
	}
	// 达到 2R 或 2 日主目标空间：整仓兑现；涨停封板时让利润奔跑。
	if !atLimitUp && (profitR >= cfg.TakeProfitR || profitPct >= cfg.SwingTargetPct*100) {
		h.State = "目标兑现"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("轮动止盈：浮盈%+.1f%%（%+.1fR）达到 2 日目标，整仓兑现 %d 股", profitPct, profitR, pos.Shares),
			Kind:   "take", Stop: stop, Target: target,
		}
	}
	if stage < 1 && profitR >= cfg.FirstTakeR {
		if shares := partialSharesExp(pos.Shares, cfg.FirstTakePct, false); shares > 0 {
			h.State = "首段锁利"
			return h, &Action{
				Code: pos.Code, Name: pos.Name, Side: "sell", Shares: shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
				Reason: fmt.Sprintf("轮动锁利：浮盈%+.1f%%（%+.1fR），先卖 %d 股锁定利润，剩余仓位移动止损", profitPct, profitR, shares),
				Kind:   "take", Stop: stop, Target: target,
			}
		}
	}
	// T+2 仍未达到最低浮盈：短线逻辑失效，换股。
	if heldDays >= 2 && profitPct < cfg.T2FailPct*100 {
		h.State = "T+2未达预期"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("轮动时间退出：持有%d个交易日浮盈仅%+.1f%%，低于%.1f%%，卖出换股", heldDays, profitPct, cfg.T2FailPct*100),
			Kind:   "rotate_time", Stop: stop,
		}
	}
	// 盈利后跌破 MA5 且短均线转弱：高位兑现，不把利润拖回亏损。
	if profitPct >= 1.5 && m.MA5 > 0 && m.MA10 > 0 && q.Price < m.MA5 && m.MA5 < m.MA10 {
		h.State = "冲高回落"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("轮动兑现：浮盈%+.1f%%但跌破MA5（%.2f）且MA5<MA10，主动止盈", profitPct, m.MA10, m.MA5),
			Kind:   "take", Stop: stop, Target: target,
		}
	}
	if profitPct < 0 && m.MA5 > 0 && m.MA10 > 0 && q.Price < m.MA10 && m.MA5 < m.MA10 {
		h.State = "趋势破位"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: "轮动趋势破位：浮亏且跌破MA10、MA5<MA10，止损换股",
			Kind:   "trend", Stop: stop,
		}
	}
	if heldDays >= cfg.MaxHoldDays && !(holdScore >= cfg.HoldMinScore && remPct >= cfg.HoldMinUpsidePct) {
		h.State = "轮动到期"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("轮动到期：持有%d个交易日，HoldScore %.0f/剩余空间%.1f%%未达保留标准", heldDays, holdScore, remPct),
			Kind:   "rotate_time", Stop: stop,
		}
	}
	if h.Holdable {
		h.State = "强势保留"
	} else {
		h.State = "轮动持有"
	}
	_ = riskDenom
	return h, nil
}

// rotationEviction 在轮动模式满仓时寻找“最弱可卖持仓 vs 最强候选”的机会成本换股机会。
// 只换 HoldScore 偏低且 EV2 差距达到 RotationEVGap 的持仓；每次最多换 1 只，且严格尊重 T+1。
func rotationEviction(p *Plan, acct *model.Account, quotes map[string]model.Stock, ranked []Candidate, cfg Config, now time.Time) *Action {
	if p == nil || acct == nil || len(ranked) == 0 {
		return nil
	}
	effMax := cfg.MaxPositions - cfg.ReserveSlots
	if effMax < 1 {
		effMax = 1
	}
	// 已在本轮退出的数量
	soldQty := map[string]int{}
	for _, a := range p.Actions {
		if a.Side == "sell" && a.Shares > 0 {
			soldQty[a.Code] += a.Shares
		}
	}
	remCount := 0
	for i := range acct.Positions {
		if acct.Positions[i].Shares-soldQty[acct.Positions[i].Code] > 0 {
			remCount++
		}
	}
	if remCount < effMax {
		return nil // 有机动名额，无需换股
	}
	var best *Candidate
	for i := range ranked {
		c := &ranked[i]
		if c.Score < cfg.MinScore || c.EV2 < cfg.MinEV2Pct || c.RR2 < cfg.MinRR2 {
			continue
		}
		if c.DayPos > 0 && c.DayPos/100 > cfg.MaxDayPos {
			continue
		}
		if o := quotes[c.Code]; o.LimitUp > 0 && o.Price >= o.LimitUp-0.001 {
			continue
		}
		best = c
		break
	}
	if best == nil {
		return nil
	}
	holdMap := map[string]Holding{}
	for _, h := range p.Holdings {
		holdMap[h.Code] = h
	}
	var weak *model.Position
	var weakH Holding
	weakEV := math.Inf(1)
	for i := range acct.Positions {
		pos := &acct.Positions[i]
		left := pos.Shares - soldQty[pos.Code]
		if left <= 0 {
			continue
		}
		q, ok := quotes[pos.Code]
		if !ok || q.Price <= 0 {
			continue
		}
		sellable, _ := rotationSellable(holdContext{}, pos, now)
		if !sellable {
			continue
		}
		h, ok := holdMap[pos.Code]
		if !ok || h.HoldScore <= 0 {
			continue
		}
		if h.HoldScore >= cfg.HoldMinScore {
			continue // 强势保留仓不参与换股
		}
		if best.EV2-h.HoldEV2 < cfg.RotationEVGap {
			continue
		}
		if h.HoldEV2 < weakEV {
			weakEV = h.HoldEV2
			weak = pos
			weakH = h
		}
	}
	if weak == nil {
		return nil
	}
	shares := weak.Shares - soldQty[weak.Code]
	if shares <= 0 {
		return nil
	}
	q := quotes[weak.Code]
	return &Action{
		Code: weak.Code, Name: weak.Name, Side: "sell", Shares: shares, Price: q.Price, Cost: weak.AvgCost, ATR: weakH.ATR,
		Stop: weakH.Stop, Target: weakH.Target,
		Reason: fmt.Sprintf("机会成本换股：持仓HoldScore %.0f、2日EV %.2f%%，低于候选%s EV %.2f%%（差%.2f%%）",
			weakH.HoldScore, weakH.HoldEV2*100, best.Name, best.EV2*100, (best.EV2-weakH.HoldEV2)*100),
		Kind: "rotate",
	}
}
