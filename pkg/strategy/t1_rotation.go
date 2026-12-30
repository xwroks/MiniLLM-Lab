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

// calibratedExpectedRet2Pct 返回基于历史 2 日前瞻收益拟合的期望收益率（%）。
// 样本：cache/backtest_3y_top500.json（2023-07-04~2026-12-18，490 只，130,972 条候选），
// 口径：信号日收盘价 → 第 2 个交易日收盘价，未扣交易成本。报告见
// docs/backtests/2026-12-28_ev_calibration.md。
// 拟合优度 R²≈0.007 较低，但十分位预测与实现均值单调（验证用途，不承诺未来收益）。
func calibratedExpectedRet2Pct(regime Regime, score float64, m Metrics, dayPos float64, setup string) float64 {
	beta := [25]float64{
		0.0537, 0.6628, 0.3971, -0.0809, -0.0545,
		0.1322, 0.1975, 0.3737, 0.3377, 0.0899, -0.5371,
		-0.3282, -0.4896, -0.5556, -0.5301,
		-0.0391, 0.0325, 0.1252,
		0.2107, 0.1721, -0.0846, 0.2179, 0.5708,
		0.1844, -0.1188,
	}
	var f [25]float64
	f[0] = 1
	bull, bear := 0.0, 0.0
	if regime == RegimeBull {
		bull = 1
	} else if regime == RegimeBear {
		bear = 1
	}
	f[1], f[2] = bull, bear
	s := (score - 65) / 10
	f[3], f[4] = s, s*s
	v := m.VolRatio
	switch {
	case v >= 3.0:
		f[10] = 1
	case v >= 2.0:
		f[9] = 1
	case v >= 1.5:
		f[8] = 1
	case v >= 1.2:
		f[7] = 1
	case v >= 1.0:
		f[6] = 1
	case v >= 0.8:
		f[5] = 1
	}
	d := dayPos * 100
	switch {
	case d >= 80:
		f[14] = 1
	case d >= 60:
		f[13] = 1
	case d >= 40:
		f[12] = 1
	case d >= 20:
		f[11] = 1
	}
	ret := m.Ret20 * 100
	f[15] = math.Max(-10, math.Min(50, ret)) / 10
	f[16] = math.Max(0, math.Min(40, ret-5)) / 10
	f[17] = math.Max(1, math.Min(10, m.ATRPct*100)) / 5
	switch setup {
	case "趋势启动":
		f[18] = 1
	case "量价脉冲":
		f[19] = 1
	case "超跌反弹":
		f[20] = 1
	case "平台突破":
		f[21] = 1
	case "放量突破":
		f[22] = 1
	}
	f[23] = bull * s
	if bull > 0 && v >= 1.2 {
		f[24] = 1
	}
	mu := 0.0
	for i := range beta {
		mu += beta[i] * f[i]
	}
	return math.Max(-1.5, math.Min(3.0, mu))
}

// rotationEdge 计算未来 1–2 个交易日的获利空间、风险、盈亏比、达标概率与期望收益。
// EV2 直接采用历史 2 日收益校准模型的预测值并扣除 0.15% 往返成本；
// 不再由截断概率反推 EV（旧口径在概率触及 0.95 上限时会制造虚高 EV，导致 4% 硬门槛几乎永不触发）。
func rotationEdge(m Metrics, q model.Stock, score, dayPos, vwap, stopDist float64, cfg Config, regime Regime, setup string) (upsidePct, riskPct, rr2, prob2, ev2 float64) {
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
	muPct := calibratedExpectedRet2Pct(regime, score, m, dayPos, setup)
	if upsidePct+riskPct > 0 {
		// 等效胜率仅用于展示与持仓比较，不参与 EV2 反推，避免概率截断制造虚假高 EV。
		prob2 = clamp((muPct/100+riskPct)/(upsidePct+riskPct), 0.05, 0.95)
	} else {
		prob2 = 0.5
	}
	// 往返成本约 0.15%，直接从校准期望收益中扣除。
	ev2 = math.Max(-0.05, math.Min(0.08, muPct/100-0.0015))
	return
}

// shortTermSetup 识别 1–2 日短线交易形态。它不要求 60 日均线多头或中期估值条件，
// 只围绕“未来 1–2 个交易日有资金承接与上行弹性”判断，牛熊通用（仓位由行情与分层控制）。
func shortTermSetup(m Metrics, q model.Stock, dayPos, vwap float64) string {
	if q.Price <= 0 || m.ATR <= 0 || m.MA20 <= 0 {
		return ""
	}
	atr := m.ATR
	// 强趋势/放量突破/量价脉冲/强势回踩：均线短多排列且未极端偏离。
	if m.MA5 > 0 && m.MA10 > 0 && m.MA5 >= m.MA10 && m.MA10 >= m.MA20*0.995 &&
		q.Price >= m.MA5*0.97 && m.RSI >= 45 && m.RSI <= 88 && m.Ret5 > 0 && m.VolRatio >= 0.8 {
		if m.High20 > 0 && q.Price >= m.High20*0.98 && m.VolRatio >= 1.15 {
			return "放量突破"
		}
		if m.VolRatio >= 1.4 && m.Ret5 >= 0.03 {
			return "量价脉冲"
		}
		if q.Price <= m.MA5+0.9*atr {
			return "强势回踩"
		}
		return "趋势启动"
	}
	// 平台突破：接近 20 日高点且量能确认。
	if m.High20 > 0 && q.Price >= m.High20*0.96 && m.VolRatio >= 1.0 && m.RSI >= 45 && m.RSI <= 88 {
		return "平台突破"
	}
	// 强势回踩：MA20 向上，价格回到 MA10 附近但未破位。
	if m.MA10 > 0 && m.Slope20 > 0 && q.Price >= m.MA20 &&
		q.Price >= m.MA10-1.8*atr && q.Price <= m.MA10+1.4*atr &&
		m.RSI >= 35 && m.RSI <= 78 && m.Ret5 >= -0.04 {
		return "强势回踩"
	}
	// 量价脉冲：5 日动量确认、站上 MA20 且量能配合。
	if m.Ret5 >= 0.02 && m.Ret20 >= 0 && q.Price > m.MA20 && m.VolRatio >= 1.0 && m.RSI >= 45 && m.RSI <= 88 {
		return "量价脉冲"
	}
	// 超跌反弹：只接纳已出现当日承接的超跌，不接加速下坠。
	if m.RSI <= 38 && q.Price >= m.MA20*0.94 && dayPos >= 0.15 && (vwap <= 0 || q.Price >= vwap*0.98) {
		return "超跌反弹"
	}
	return ""
}

// shortTermEligible 是 T+1 轮动模式的候选资格硬门槛，替代通用 swing 形态门与熊市低吸门。
// 熊市不再把非超跌/非严格 60 日均线多头股全部降为观察，而是用短线形态 + 后续分层仓位控制风险。
func shortTermEligible(m Metrics, q model.Stock, dayPos, vwap float64, cfg Config) bool {
	if m.Bars < 30 || m.MA20 <= 0 || m.ATR <= 0 {
		return false
	}
	if m.ATRPct < 0.008 || m.ATRPct > cfg.MaxATRPct*1.15 {
		return false
	}
	if m.RSI > 90 || m.RSI < 18 || q.Price < m.MA20*0.90 {
		return false
	}
	if m.MA10 > 0 && q.Price > m.MA10+5.0*m.ATR {
		return false // 极端偏离不追
	}
	if q.PrevClose > 0 && q.Price/q.PrevClose-1 >= 0.095 {
		return false // 接近涨停不追
	}
	return shortTermSetup(m, q, dayPos, vwap) != ""
}

// scoreShortTerm 计算短线综合评分（0–100）：5 日动量/当日承接/量能/形态/相对强度为主，
// 长期趋势仅保留小权重（7%），不再让估值、60 日趋势或中期波动率主导短线排序。
func scoreShortTerm(m Metrics, q model.Stock, idxRet20, dayPos, vwap, liqAmount float64) (float64, string) {
	mom5 := clamp(50+m.Ret5*350, 0, 100)
	mom20 := clamp(50+m.Ret20*140, 0, 100)
	rs := clamp(50+(m.Ret20-idxRet20)*180, 0, 100)
	volScore := clamp(50+(m.VolRatio-1)*45, 0, 100)
	posScore := clamp(dayPos*100, 0, 100)
	todayPct := 0.0
	if q.PrevClose > 0 && q.Price > 0 {
		todayPct = (q.Price/q.PrevClose - 1) * 100
	}
	dayScore := clamp(50+todayPct*10, 0, 100)
	if todayPct > 7.5 {
		dayScore -= (todayPct - 7.5) * 8
	}
	trendRaw := 0.0
	if m.Price > m.MA20 {
		trendRaw += 12
	}
	if m.MA5 > 0 && m.MA10 > 0 && m.MA5 > m.MA10 {
		trendRaw += 12
	}
	if m.MA10 > 0 && m.MA10 > m.MA20 {
		trendRaw += 12
	}
	if m.MA20 > 0 && m.MA60 > 0 && m.MA20 > m.MA60 {
		trendRaw += 8
	}
	if m.Slope20 > 0 {
		trendRaw += 8
	}
	trendScore := clamp(trendRaw/52*100, 0, 100)
	liqScore := 50.0
	if liqAmount > 0 {
		liqScore = clamp(35+18*math.Log10(liqAmount/5e7), 0, 100)
	}
	setup := shortTermSetup(m, q, dayPos, vwap)
	setupScore := 72.0
	switch setup {
	case "放量突破":
		setupScore = 95
	case "量价脉冲":
		setupScore = 92
	case "强势回踩":
		setupScore = 88
	case "平台突破":
		setupScore = 85
	case "趋势启动":
		setupScore = 82
	case "超跌反弹":
		setupScore = 76
	}
	score := mom5*0.22 + dayScore*0.12 + mom20*0.08 + rs*0.12 + volScore*0.15 +
		posScore*0.10 + setupScore*0.14 + trendScore*0.04 + liqScore*0.03
	reason := fmt.Sprintf("5日%+.1f%% 当日%+.1f%% 20日%+.1f%% 量比%.2f 日内位%.0f%% RSI%.0f 波动%.1f%%",
		m.Ret5*100, todayPct, m.Ret20*100, m.VolRatio, dayPos*100, m.RSI, m.ATRPct*100)
	return clamp(score, 0, 100), reason
}

// rotationTier 按短线优先级把候选分为核心/机动两层；不满足核心门槛但达标机动线的候选
// 不再被整笔丢弃，而是以 TacticalMaxWeight 内的小仓位参与。卫星层在 analyzeAt 末尾兜底。
func rotationTier(c Candidate, cfg Config) string {
	if c.Score >= cfg.MinScore && c.EV2 >= cfg.MinEV2Pct && c.RR2 >= cfg.MinRR2 {
		return "core"
	}
	if cfg.EnableTactical && c.Score >= cfg.TacticalMinScore && c.EV2 >= cfg.TacticalMinEV2Pct && c.RR2 >= cfg.TacticalMinRR2 {
		return "tactical"
	}
	return ""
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
// holdEV2 与候选 EV2 共用 25 维校准期望收益模型，再折算为“触达剩余空间/触发止损”的
// 两日盈亏概率，避免旧固定胜率公式系统性高估持仓 EV、导致换仓阈值失真。
func rotationHoldMetrics(pos *model.Position, q model.Stock, m Metrics, cfg Config, regime Regime) (score, remainingPct, holdEV2 float64) {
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
	if riskPct <= 0 {
		riskPct = 0.02
	}
	muPct := calibratedExpectedRet2Pct(regime, score, m, intradayPos(q), holdSetup(m, q))
	if muPct > remainingPct {
		muPct = remainingPct
	}
	if floor := -riskPct * 100; muPct < floor {
		muPct = floor
	}
	holdEV2 = math.Max(-0.05, math.Min(0.08, muPct/100-0.0015))
	return
}

// holdSetup 将持仓量价特征映射到校准模型使用的 setup 分组。
func holdSetup(m Metrics, q model.Stock) string {
	switch {
	case m.High20 > 0 && q.Price >= m.High20*0.985 && m.VolRatio >= 1.2:
		return "放量突破"
	case m.RSI > 0 && m.RSI <= 38 && q.Price < m.MA10:
		return "超跌反弹"
	case m.VolRatio >= 1.5 && m.Ret5 >= 0.02:
		return "量价脉冲"
	case m.High20 > 0 && q.Price >= m.High20*0.97:
		return "平台突破"
	default:
		return "强势回踩"
	}
}

// rotationHoldingPlan 是 T+1 轮动持仓的退出/保留决策：
//   - 当日买入锁定不卖；
//   - 达到 2 日目标或 ATR 止盈全卖；1R 先卖一半锁利；
//   - T+2 仍未达到最低浮盈、动能衰竭、趋势破位则退出；
//   - 仅当 HoldScore 与剩余 2 日空间均达标时保留，强势仓用移动止损保护。
func rotationHoldingPlan(pos *model.Position, q model.Stock, m Metrics, cfg Config, now time.Time, ctx holdContext, h Holding, atr, stop, riskDenom, target, profitR float64, stage int, atLimitUp bool) (Holding, *Action) {
	sellable, heldDays := rotationSellable(ctx, pos, now)
	holdScore, remPct, holdEV2 := rotationHoldMetrics(pos, q, m, cfg, ctx.regime)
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
	// 达标兑现：核心仓 2 日主目标采用 SwingTargetPct（默认 8%）或 TakeProfitR；
	// 机动/卫星仓采用更快的 TacticalTargetPct（默认 3.5%）/1.2R，优先锁短利。
	takeR := cfg.TakeProfitR
	targetPct := cfg.SwingTargetPct * 100
	line := pos.Line
	if line == "tactical" || line == "satellite" {
		takeR = math.Min(cfg.TakeProfitR, 1.2)
		if cfg.TacticalTargetPct > 0 {
			targetPct = cfg.TacticalTargetPct * 100
		}
	}
	if !atLimitUp && (profitR >= takeR || profitPct >= targetPct) {
		h.State = "目标兑现"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("轮动止盈：浮盈%+.1f%%（%+.1fR）达到短线目标，整仓兑现 %d 股", profitPct, profitR, pos.Shares),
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
			Reason: fmt.Sprintf("轮动兑现：浮盈%+.1f%%但跌破MA5（%.2f）且MA5<MA10，主动止盈", profitPct, m.MA5),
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
