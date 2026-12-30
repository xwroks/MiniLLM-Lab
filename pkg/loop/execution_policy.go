package loop

import (
	"math"
	"strings"
	"time"

	"aiguling/pkg/model"
)

// AI 自主操盘规范 v1.0 执行策略层（L2）：
//   - 买入默认限价低吸；综合信心 C 足够且未成交时，按 B1/B2/B3 阶梯小幅上浮追价，硬约束为额度/步长/冷却/次数/盈亏比/风险预算。
//   - 卖出默认 S0 限价高卖并逐级让价；趋势/止损/时间止损/高置信 LLM 退出走 S2 市价；S1 为关注级保护限价，超时升级市价。
// 本文件只负责行情与决策字段的纯计算；挂单撤换在 execution_quality.go 对账完成，所有风控闸门仍保留。

const (
	ExecPolicyVersion = "exec_norm_v1"

	// 阈值按量化评分分布校准（54–85 分映射到 0–1，置信度 0.85Q+0.15T 起）：
	// B1≈72分、B2≈76分、B3≈82分；避免旧阈值 0.70/0.82 使量化候选永久停留在 B0。
	execBuyB1Conf   = 0.48
	execBuyB2Conf   = 0.60
	execBuyB3Conf   = 0.70
	execBuyMinOdds  = 1.2
	execBuyB3Odds   = 1.0
	execBuyRiskMult = 1.2
	execBuyB3Risk   = 1.5
	execBuyCooldown = 5 * time.Minute
	execSellWait    = 10 * time.Minute

	// 高信心买入（B2/B3）限价挂单超过该时长仍未成交且已脱离买区 → 转保护限价兜底；
	// 信号短暂消失时的撤单冷却期按自动执行间隔动态计算（至少 60 分钟、两轮间隔、最多 120 分钟），
	// 避免盘中排名小幅波动把已挂出的有效限价买单过早撤掉。
	execBuyFallbackWait = 15 * time.Minute
	execBuyFallbackMin  = 60 * time.Minute
	execBuyFallbackMax  = 120 * time.Minute

	execS0StepATR = 0.15
	execS0MaxATR  = 0.35
	execS1MaxATR  = 0.60
	execS1MaxPct  = 0.02
	execS1StepATR = 0.25
)

var execChinaTZ = time.FixedZone("CST", 8*3600)

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func roundTick(x float64) float64 {
	return math.Round(x*100) / 100
}

// floorTick 向下取整到分，用于买入上浮上限，避免因四舍五入越过额度/盈亏比上限。
func floorTick(x float64) float64 {
	return math.Floor(x*100+1e-9) / 100
}

// bestAsk 返回对手方最优卖价（卖一价）；数据源未提供盘口时回退最新价。
func bestAsk(q model.Stock) float64 {
	if q.Ask1 > 0 {
		return q.Ask1
	}
	if q.Price > 0 {
		return q.Price
	}
	return 0
}

// bestBid 返回对手方最优买价（买一价）；数据源未提供盘口时返回 0，由调用方决定是否回退市价。
func bestBid(q model.Stock) float64 {
	if q.Bid1 > 0 {
		return q.Bid1
	}
	return 0
}

func atrOf(d model.Decision) float64 {
	a := d.ATR
	if a > 0 {
		return a
	}
	if d.Price > 0 {
		return d.Price * 0.01
	}
	if d.LimitPrice > 0 {
		return d.LimitPrice * 0.01
	}
	return 0.01
}

func signalKind(d model.Decision) string {
	if len(d.Signals) > 1 {
		return d.Signals[1]
	}
	return ""
}

func hasSignal(d model.Decision, name string) bool {
	for _, s := range d.Signals {
		if s == name {
			return true
		}
	}
	return false
}

// before1445CST 返回当前是否早于 14:45（A 股尾盘前，14:45 后不再新开高追/突破保护单）。
func before1445CST(t time.Time) bool {
	if t.IsZero() {
		return true
	}
	lt := t.In(execChinaTZ)
	return lt.Hour()*60+lt.Minute() < 14*60+45
}

// CalcExecutionConfidence 计算综合信心 C = 0.60Q + 0.25L + 0.15T。
// Q=量化评分归一（minScore–85 分映射到 0–1），L=LLM 复核信心（缺失回退 Q），
// T=盈亏比/日内位置/分时均价修正。量化候选无 LLM 复核时 C=0.85Q+0.15T，使 70–85 分候选可进 B1/B2。
// T+1 轮动模式下的强势确认/尾盘先手不再重罚日内高位与均价溢价，避免强势股被信心公式压回 B0 踏空。
func CalcExecutionConfidence(d model.Decision, minScore float64) float64 {
	if minScore <= 0 {
		minScore = 54
	}
	span := 85 - minScore
	if span <= 0 {
		span = 1
	}
	q := clamp01((d.Score - minScore) / span)
	l := d.Confidence
	if l <= 0 || l > 1 {
		l = q
	}
	odds := d.Odds
	if odds <= 0 && d.Price > 0 && d.Stop > 0 && d.Target > d.Price {
		risk := d.Price - d.Stop
		if risk > 0 {
			odds = (d.Target - d.Price) / risk
		}
	}
	tScore := clamp01((odds - 1.5) / (2.8 - 1.5))
	dayPos := d.DayPos
	if dayPos > 0 && dayPos <= 1 {
		dayPos *= 100
	}
	strongStyle := d.EntryStyle == "strong" || d.EntryStyle == "tail"
	if dayPos > 85 {
		if strongStyle {
			tScore *= 0.92
		} else {
			tScore *= 0.7
		}
	} else if dayPos > 0 && dayPos < 35 {
		tScore = math.Min(1, tScore*1.1)
	}
	if d.VWAP > 0 && d.Price > 0 && d.Price > d.VWAP*1.02 {
		if strongStyle {
			tScore *= 0.95
		} else {
			tScore *= 0.85
		}
	}
	return clamp01(0.60*q + 0.25*l + 0.15*tScore)
}

func buyHardCaps(d model.Decision, q model.Stock, p, minOdds, riskMult float64) float64 {
	capLimit := math.Inf(1)
	if q.LimitUp > 0 {
		capLimit = math.Min(capLimit, q.LimitUp)
	}
	if minOdds > 0 && d.Target > 0 && d.Stop > 0 && d.Target > d.Stop {
		// (Target - P) / (P - Stop) >= minOdds  =>  P <= (Target + minOdds*Stop)/(1+minOdds)
		capLimit = math.Min(capLimit, (d.Target+minOdds*d.Stop)/(1+minOdds))
	}
	if riskMult > 0 && d.Stop > 0 && p > d.Stop {
		capLimit = math.Min(capLimit, d.Stop+riskMult*(p-d.Stop))
	}
	return capLimit
}

func buyTierMaxSteps(tier string) int {
	switch tier {
	case "B1":
		return 1
	case "B2":
		return 2
	case "B3":
		return 1
	default:
		return 0
	}
}

// buyTierLimits 返回该档位的初始委托价与累计上限价（均已受盈亏比/风险/涨停硬约束）。
func buyTierLimits(d model.Decision, q model.Stock, tier string) (initial, maxLimit float64) {
	e := d.OriginalLimit
	if e <= 0 {
		e = d.LimitPrice
	}
	if e <= 0 {
		return 0, 0
	}
	a := atrOf(d)
	p := d.Price
	if p <= 0 {
		p = q.Price
	}
	if p <= 0 {
		p = e
	}
	switch tier {
	case "B1":
		maxLimit = math.Min(e+0.35*a, e*1.01)
		maxLimit = math.Min(maxLimit, buyHardCaps(d, q, p, execBuyMinOdds, execBuyRiskMult))
		maxLimit = floorTick(maxLimit)
		if maxLimit < floorTick(e) {
			maxLimit = floorTick(e)
		}
		initial = math.Min(p, e+0.15*a)
		if d.EntryStyle == "strong" || d.EntryStyle == "tail" {
			// 强势确认/尾盘先手：B1 也允许直接按卖一价小幅上浮，仍受累计上限与盈亏比硬约束。
			if ask := bestAsk(q); ask > initial {
				initial = math.Min(ask, maxLimit)
			}
		}
		if initial > maxLimit {
			initial = maxLimit
		}
	case "B2":
		maxLimit = math.Min(e+0.60*a, e*1.015)
		maxLimit = math.Min(maxLimit, buyHardCaps(d, q, p, execBuyMinOdds, execBuyRiskMult))
		maxLimit = floorTick(maxLimit)
		if maxLimit < floorTick(e) {
			maxLimit = floorTick(e)
		}
		initial = math.Min(p, e+0.35*a)
		// 高信心 B2：直接按当前卖一价挂可成交限价，不再等回踩；仍受累计追价上限与盈亏比/风险硬约束。
		if ask := bestAsk(q); ask > 0 {
			initial = math.Max(initial, ask)
		}
		if initial > maxLimit {
			initial = maxLimit
		}
	case "B3":
		ask := bestAsk(q)
		if ask <= 0 {
			ask = q.Price
		}
		base := math.Max(math.Max(p, q.Price), ask) + math.Max(a, p*0.02)
		maxLimit = math.Min(base, buyHardCaps(d, q, p, execBuyB3Odds, execBuyB3Risk))
		if q.LimitUp > 0 {
			maxLimit = math.Min(maxLimit, q.LimitUp)
		}
		maxLimit = floorTick(maxLimit)
		initial = maxLimit
	default:
		maxLimit = floorTick(e)
		initial = maxLimit
	}
	if initial < floorTick(e) && tier != "B3" {
		initial = floorTick(e)
	}
	if initial <= 0 {
		initial = floorTick(e)
	}
	initial = floorTick(initial)
	if initial > maxLimit {
		initial = maxLimit
	}
	return initial, maxLimit
}

func urgentBuyEligible(d model.Decision, q model.Stock, c float64, now time.Time) bool {
	if c < execBuyB3Conf || !before1445CST(now) {
		return false
	}
	e := d.OriginalLimit
	p := d.Price
	if e <= 0 || p <= 0 || q.Price <= 0 {
		return false
	}
	a := atrOf(d)
	if q.LimitUp > 0 && q.Price >= q.LimitUp-0.001 {
		return false
	}
	if d.VWAP > 0 && q.Price <= d.VWAP {
		return false
	}
	// 已明显脱离买区（超过 B2 累计上浮区），才允许突破保护限价。
	if q.Price < e+0.60*a {
		return false
	}
	// 当前价按目标/止损计算至少保留 1R 盈亏比，否则只做被动限价等待回踩。
	if d.Target > d.Stop && d.Stop > 0 {
		if q.Price > (d.Target+d.Stop)/2+1e-9 {
			return false
		}
	}
	return true
}

// applyExecutionPolicy 在执行前（风控闸门通过后）为决策补齐执行策略层档位、信心与委托价。
func (l *Loop) applyExecutionPolicy(passed []model.Decision, quotes map[string]model.Stock, now time.Time) []model.Decision {
	minScore := 54.0
	if l.cfg.AI.MinCandidateScore > 0 {
		minScore = l.cfg.AI.MinCandidateScore
	}
	for i := range passed {
		d := &passed[i]
		q, ok := quotes[d.Code]
		if !ok {
			continue
		}
		switch d.Action {
		case "buy":
			planBuyExecution(d, q, now, minScore)
		case "sell":
			planSellExecution(d, q, now)
		}
	}
	return passed
}

func planBuyExecution(d *model.Decision, q model.Stock, now time.Time, minScore float64) {
	if d.Action != "buy" || !strings.EqualFold(d.OrderType, "limit") || d.LimitPrice <= 0 {
		return
	}
	if d.ExecPolicy == ExecPolicyVersion && d.OriginalLimit > 0 {
		return
	}
	e := d.LimitPrice
	d.OriginalLimit = e
	if !q.Time.IsZero() {
		d.QuoteTS = q.Time.Format(time.RFC3339)
	}
	c := CalcExecutionConfidence(*d, minScore)
	d.ExecConfidence = c
	d.ExecPolicy = ExecPolicyVersion
	d.StepNo = 0
	switch {
	case c < execBuyB1Conf:
		d.ExecTier, d.MaxSteps, d.Urgency, d.ReasonCode = "B0", 0, 0, "BUY_PASSIVE"
	case c < execBuyB2Conf:
		d.ExecTier, d.MaxSteps, d.Urgency, d.ReasonCode = "B1", 1, 1, "BUY_WATCH"
	case urgentBuyEligible(*d, q, c, now):
		d.ExecTier, d.MaxSteps, d.Urgency, d.ReasonCode = "B3", 1, 2, "BUY_BREAKOUT_PROTECT"
	default:
		d.ExecTier, d.MaxSteps, d.Urgency, d.ReasonCode = "B2", 2, 1, "BUY_CHASE_READY"
	}
	initial, _ := buyTierLimits(*d, q, d.ExecTier)
	if initial <= 0 {
		initial = e
	}
	d.LimitPrice = initial
	a := atrOf(*d)
	d.ConcessionATR = math.Round(((initial-e)/a)*10000) / 10000
}

func sellPriceFloor(d model.Decision) float64 {
	floor := 0.0
	if d.CostBasis > 0 {
		floor = d.CostBasis * 1.002
	}
	if d.Stop > floor {
		floor = d.Stop
	}
	return floor
}

func planSellExecution(d *model.Decision, q model.Stock, now time.Time) {
	if d.Action != "sell" {
		return
	}
	if d.ExecPolicy == ExecPolicyVersion && d.ExecTier != "" {
		return
	}
	kind := signalKind(*d)
	a := atrOf(*d)
	d.ExecPolicy = ExecPolicyVersion
	d.StepNo = 0
	if !q.Time.IsZero() {
		d.QuoteTS = q.Time.Format(time.RFC3339)
	}
	tier := "S2"
	switch {
	case kind == "stop" || kind == "trend" || kind == "time":
		tier = "S2"
	case kind == "rotate" || kind == "rotate_time":
		// T+1 轮动换股/到期退出：先耐心限价卖高价，超时再升级，不轻易市价砸盘。
		tier = "S1"
	case hasSignal(*d, "AI复核") && kind == "exit":
		if d.Confidence >= 0.80 {
			tier = "S2"
		} else if d.Confidence >= 0.50 {
			tier = "S1"
		} else {
			tier = "S2"
		}
	case kind == "take":
		tier = "S0"
	default:
		tier = "S2"
	}
	if tier == "S2" {
		d.ExecTier, d.Urgency, d.MaxSteps = "S2", 2, 0
		d.ConcessionATR = 0
		// 紧急卖出：有盘口时直接按买一价挂可成交限价（吃对手方最高买单，避免市价滑点/冲击）；
		// 无盘口数据时回退市价单，确保止损/清仓优先成交。
		if bid := bestBid(q); bid > 0 {
			if q.Price > 0 && bid > q.Price {
				bid = q.Price
			}
			if q.LimitDown > 0 && bid < q.LimitDown {
				bid = q.LimitDown
			}
			bid = roundTick(bid)
			if bid > 0 {
				d.OrderType, d.LimitPrice, d.OriginalLimit = "limit", bid, bid
				d.ReasonCode = "SELL_URGENT_BID"
				return
			}
		}
		d.OrderType, d.LimitPrice, d.OriginalLimit = "market", 0, 0
		d.ReasonCode = "SELL_URGENT_MARKET"
		return
	}
	p := d.Price
	if p <= 0 {
		p = q.Price
	}
	if p <= 0 {
		p = q.Price
	}
	if tier == "S1" {
		limit := math.Max(q.Price-0.15*a, p-0.30*a)
		if q.LimitDown > 0 && limit < q.LimitDown {
			limit = q.LimitDown
		}
		if limit <= 0 {
			limit = q.Price
		}
		limit = roundTick(limit)
		d.ExecTier, d.Urgency, d.MaxSteps = "S1", 1, 2
		d.OrderType, d.LimitPrice, d.OriginalLimit = "limit", limit, limit
		d.ReasonCode = "SELL_WATCH_LIMIT"
		return
	}
	// S0：正常分批止盈，耐心挂高价等待；未成交后由对账逐级让价。
	limit := math.Max(q.Price+0.01, p+0.10*a)
	if d.Target > 0 && limit > d.Target {
		limit = d.Target
	}
	if q.LimitUp > 0 && limit > q.LimitUp {
		limit = q.LimitUp
	}
	if floor := sellPriceFloor(*d); floor > 0 && limit < floor {
		limit = floor
	}
	limit = roundTick(limit)
	if limit <= 0 {
		limit = roundTick(q.Price)
	}
	d.ExecTier, d.Urgency, d.MaxSteps = "S0", 0, 3
	d.OrderType, d.LimitPrice, d.OriginalLimit = "limit", limit, limit
	d.ReasonCode = "SELL_PROFIT_LIMIT"
}

func anchorBuyDecision(anchor model.Decision, d model.Decision) model.Decision {
	nd := d
	nd.Stop = anchor.Stop
	nd.Target = anchor.Target
	nd.ATR = anchor.ATR
	nd.EntryHigh = anchor.EntryHigh
	nd.Price = anchor.Price
	nd.OriginalLimit = anchor.OriginalLimit
	return nd
}

// repricePolicyBuy 对已挂 AI 限价买单按当前信心/档位做阶梯重报价。
// 价格锚定挂单时的原始 signal/买区/ATR/止损/目标，避免随行情漂移无限追高。
func repricePolicyBuy(d model.Decision, q model.Stock, snap execSnapshot, oldLimit float64, now, createdAt time.Time) (model.Decision, bool) {
	if snap.PolicyVersion != ExecPolicyVersion || d.ExecPolicy != ExecPolicyVersion {
		return d, false
	}
	// 已触发超时兜底的保护限价单只等待成交或收盘过期，不再参与阶梯重报价（避免被改回低价）。
	if snap.ReasonCode == "BUY_TIMEOUT_PROTECT" || d.ReasonCode == "BUY_TIMEOUT_PROTECT" {
		return d, false
	}
	anchor := d
	e := snap.OriginalLimit
	if e <= 0 {
		e = oldLimit
	}
	anchor.OriginalLimit = e
	anchor.LimitPrice = e
	if snap.ATR > 0 {
		anchor.ATR = snap.ATR
	}
	if snap.Stop > 0 {
		anchor.Stop = snap.Stop
	}
	if snap.Target > 0 {
		anchor.Target = snap.Target
	}
	if snap.SignalPrice > 0 {
		anchor.Price = snap.SignalPrice
	}
	if snap.EntryHigh > 0 {
		anchor.EntryHigh = snap.EntryHigh
	}
	a := atrOf(anchor)
	tol := math.Max(0.001*oldLimit, 0.02*a)
	if tol < 0.01 {
		tol = 0.01
	}
	tier := d.ExecTier
	if tier == "" {
		tier = "B0"
	}
	if tier == "B0" {
		low := floorTick(e)
		if oldLimit > low+tol {
			nd := anchorBuyDecision(anchor, d)
			nd.LimitPrice = low
			nd.OriginalLimit = e
			nd.StepNo = snap.StepNo
			nd.ExecTier = "B0"
			nd.MaxSteps = 0
			nd.Urgency = 0
			nd.ConcessionATR = 0
			nd.ReasonCode = "BUY_RETREAT_LOW_BID"
			return nd, true
		}
		return d, false
	}
	_, maxLimit := buyTierLimits(anchor, q, tier)
	if maxLimit <= 0 || math.IsNaN(maxLimit) || math.IsInf(maxLimit, 0) {
		return d, false
	}
	newLimit := floorTick(maxLimit)
	maxSteps := d.MaxSteps
	if maxSteps <= 0 {
		maxSteps = buyTierMaxSteps(tier)
	}
	if newLimit > oldLimit {
		if snap.StepNo >= maxSteps {
			return d, false
		}
		if !createdAt.IsZero() && now.Sub(createdAt) < execBuyCooldown {
			return d, false
		}
		stepCap := 0.20 * a
		if tier == "B3" {
			stepCap = math.Max(0, newLimit-oldLimit)
		}
		if newLimit > oldLimit+stepCap {
			newLimit = floorTick(oldLimit + stepCap)
		}
		if newLimit <= oldLimit+tol {
			return d, false
		}
		nd := anchorBuyDecision(anchor, d)
		nd.LimitPrice = newLimit
		nd.OriginalLimit = e
		nd.StepNo = snap.StepNo + 1
		nd.ExecTier = tier
		nd.MaxSteps = maxSteps
		nd.ConcessionATR = math.Round(((newLimit-e)/a)*10000) / 10000
		nd.ReasonCode = "BUY_STEP_UP"
		return nd, true
	}
	// 档位回落/上限收紧：只降不升，降低追价 concession，不消耗追价次数。
	if newLimit < oldLimit-tol {
		nd := anchorBuyDecision(anchor, d)
		nd.LimitPrice = newLimit
		nd.OriginalLimit = e
		nd.StepNo = snap.StepNo
		nd.ExecTier = tier
		nd.MaxSteps = maxSteps
		nd.ConcessionATR = math.Round(((newLimit-e)/a)*10000) / 10000
		nd.ReasonCode = "BUY_STEP_DOWN"
		return nd, true
	}
	return d, false
}

// buySignalGrace 返回 AI 买单在“最新决策暂时不含该标的”时的撤单冷却期：
// 取自动执行间隔的两倍（下限 60 分钟、上限 120 分钟），避免盘中单轮波动把有计划的高信心买单立刻撤掉。
func (l *Loop) buySignalGrace() time.Duration {
	iv := 15
	if l != nil && l.cfg.AutoExecute.IntervalMinutes > 0 {
		iv = l.cfg.AutoExecute.IntervalMinutes
	}
	g := time.Duration(iv*2) * time.Minute
	if g < execBuyFallbackMin {
		g = execBuyFallbackMin
	}
	if g > execBuyFallbackMax {
		g = execBuyFallbackMax
	}
	return g
}

// repriceBuyTimeoutFallback 买入挂单（B1/B2/B3）超时未成交且现价已脱离买区时，
// 转为一次性的“保护限价”兜底：B2/B3 用最高追价（1R 盈亏比、1.5×风险预算、涨停价硬约束），
// B1 用更紧的小幅上浮上限（min(1R, 1.2×风险预算, E+0.75×ATR)），避免中等信心单死等低吸价。
// 只要现价不超过该上限即可立即按现价成交；不满足约束、涨停封板、14:45 后或已兜底过则保持原挂单。
func repriceBuyTimeoutFallback(d model.Decision, q model.Stock, snap execSnapshot, oldLimit float64, now, createdAt time.Time) (model.Decision, bool) {
	if snap.PolicyVersion != ExecPolicyVersion || d.ExecPolicy != ExecPolicyVersion {
		return d, false
	}
	if snap.ReasonCode == "BUY_TIMEOUT_PROTECT" || d.ReasonCode == "BUY_TIMEOUT_PROTECT" {
		return d, false
	}
	tier := d.ExecTier
	if tier == "" {
		tier = snap.Tier
	}
	if tier != "B1" && tier != "B2" && tier != "B3" {
		return d, false
	}
	if createdAt.IsZero() || now.Sub(createdAt) < execBuyFallbackWait {
		return d, false
	}
	if !before1445CST(now) || q.Price <= 0 || oldLimit <= 0 {
		return d, false
	}
	if q.LimitUp > 0 && q.Price >= q.LimitUp-0.001 {
		return d, false
	}
	a := atrOf(d)
	if snap.ATR > 0 {
		a = snap.ATR
	}
	// 仍贴近买区/台阶内的价格先交由常规阶梯重报价；只有现价已明显脱离买区（≥0.5×ATR）才兜底。
	ref := oldLimit
	if snap.OriginalLimit > ref {
		ref = snap.OriginalLimit
	}
	if snap.EntryHigh > ref {
		ref = snap.EntryHigh
	}
	tol := math.Max(0.5*a, 0.005*ref)
	if tier == "B1" {
		tol = math.Max(0.25*a, 0.003*ref)
	}
	if tol < 0.01 {
		tol = 0.01
	}
	if q.Price <= ref+tol {
		return d, false
	}
	anchor := d
	e := snap.OriginalLimit
	if e <= 0 {
		e = oldLimit
	}
	anchor.OriginalLimit = e
	anchor.LimitPrice = e
	if snap.ATR > 0 {
		anchor.ATR = snap.ATR
	}
	if snap.Stop > 0 {
		anchor.Stop = snap.Stop
	}
	if snap.Target > 0 {
		anchor.Target = snap.Target
	}
	if snap.SignalPrice > 0 {
		anchor.Price = snap.SignalPrice
	}
	if snap.EntryHigh > 0 {
		anchor.EntryHigh = snap.EntryHigh
	}
	px := math.Max(q.Price, anchor.Price)
	capLimit := buyHardCaps(anchor, q, px, execBuyB3Odds, execBuyB3Risk)
	if tier == "B1" {
		capLimit = buyHardCaps(anchor, q, px, execBuyMinOdds, execBuyRiskMult)
		capLimit = math.Min(capLimit, e+0.75*a)
	}
	if q.LimitUp > 0 {
		capLimit = math.Min(capLimit, q.LimitUp)
	}
	var prot float64
	if math.IsInf(capLimit, 1) || math.IsNaN(capLimit) || capLimit <= q.Price {
		if !math.IsInf(capLimit, 1) && !math.IsNaN(capLimit) {
			return d, false
		}
		// 缺少止损/目标时退化为紧贴现价的保护限价（+max(0.01, 0.2ATR)）。
		prot = floorTick(q.Price + math.Max(0.01, 0.2*a))
		if q.LimitUp > 0 && prot > q.LimitUp {
			prot = floorTick(q.LimitUp)
		}
	} else {
		prot = floorTick(capLimit)
	}
	if prot <= 0 || prot+0.0001 < q.Price {
		return d, false
	}
	nd := anchorBuyDecision(anchor, d)
	nd.OrderType = "limit"
	nd.LimitPrice = prot
	nd.OriginalLimit = e
	nd.ExecTier = tier
	nd.Urgency = 2
	nd.StepNo = snap.StepNo + 1
	nd.ReasonCode = "BUY_TIMEOUT_PROTECT"
	nd.ConcessionATR = math.Round(((prot-e)/a)*10000) / 10000
	return nd, true
}

// repricePolicySell 对被动 S0/S1 限价卖单做耐心让价/超时升级；S2 市价不在这里处理（由对账撤旧单）。
func repricePolicySell(d model.Decision, q model.Stock, snap execSnapshot, oldLimit float64, now, createdAt time.Time) (model.Decision, bool) {
	if snap.PolicyVersion != ExecPolicyVersion || d.ExecPolicy != ExecPolicyVersion {
		return d, false
	}
	tier := d.ExecTier
	if tier == "" {
		return d, false
	}
	if tier == "S2" {
		return d, false
	}
	if createdAt.IsZero() {
		return d, false
	}
	if now.Sub(createdAt) < execSellWait {
		return d, false
	}
	a := d.ATR
	if snap.ATR > 0 {
		a = snap.ATR
	}
	if a <= 0 {
		a = math.Max(oldLimit*0.01, 0.01)
	}
	if tier == "S1" {
		if snap.StepNo < 1 {
			// 第一次检查周期让价一档（≤0.25A 且 ≤0.60A/2% 累计）。
			orig := snap.OriginalLimit
			if orig <= 0 {
				orig = oldLimit
			}
			maxDrop := math.Min(execS1MaxATR*a, orig*execS1MaxPct)
			floor := orig - maxDrop
			newLimit := math.Max(oldLimit-execS1StepATR*a, floor)
			if q.LimitDown > 0 && newLimit < q.LimitDown {
				newLimit = q.LimitDown
			}
			newLimit = roundTick(newLimit)
			if newLimit >= oldLimit-0.01 {
				return d, false
			}
			nd := anchorSellDecision(snap, d)
			nd.LimitPrice = newLimit
			nd.StepNo = snap.StepNo + 1
			nd.ConcessionATR = math.Round(((orig-newLimit)/a)*10000) / 10000
			nd.ReasonCode = "SELL_WATCH_STEP_DOWN"
			return nd, true
		}
		// 第二个检查周期仍未成交：升级 S2；有买一价时按买一价保护限价卖出，无盘口时回退市价。
		nd := anchorSellDecision(snap, d)
		nd.ExecTier, nd.Urgency, nd.MaxSteps = "S2", 2, 0
		nd.LimitPrice = 0
		if bid := bestBid(q); bid > 0 {
			if q.Price > 0 && bid > q.Price {
				bid = q.Price
			}
			if q.LimitDown > 0 && bid < q.LimitDown {
				bid = q.LimitDown
			}
			bid = roundTick(bid)
			if bid > 0 {
				nd.OrderType, nd.LimitPrice = "limit", bid
				nd.ReasonCode = "SELL_WATCH_TIMEOUT_BID"
				return nd, true
			}
		}
		nd.OrderType = "market"
		nd.ReasonCode = "SELL_WATCH_TIMEOUT_MARKET"
		return nd, true
	}
	if tier != "S0" {
		return d, false
	}
	if snap.StepNo >= 3 {
		return d, false
	}
	orig := snap.OriginalLimit
	if orig <= 0 {
		orig = oldLimit
	}
	floor := 0.0
	if snap.CostBasis > 0 {
		floor = snap.CostBasis * 1.002
	}
	if snap.Stop > floor {
		floor = snap.Stop
	}
	if maxDrop := orig - execS0MaxATR*a; maxDrop > floor {
		floor = maxDrop
	}
	candidate := oldLimit - execS0StepATR*a
	newLimit := math.Max(candidate, floor)
	newLimit = roundTick(newLimit)
	if newLimit >= oldLimit-0.009 {
		return d, false
	}
	nd := anchorSellDecision(snap, d)
	nd.LimitPrice = newLimit
	nd.OriginalLimit = orig
	nd.StepNo = snap.StepNo + 1
	nd.ConcessionATR = math.Round(((orig-newLimit)/a)*10000) / 10000
	nd.ReasonCode = "SELL_STEP_DOWN"
	return nd, true
}

func anchorSellDecision(snap execSnapshot, d model.Decision) model.Decision {
	nd := d
	if snap.OriginalLimit > 0 {
		nd.OriginalLimit = snap.OriginalLimit
	}
	if snap.ATR > 0 {
		nd.ATR = snap.ATR
	}
	if snap.CostBasis > 0 {
		nd.CostBasis = snap.CostBasis
	}
	if snap.Stop > 0 {
		nd.Stop = snap.Stop
	}
	if snap.Target > 0 {
		nd.Target = snap.Target
	}
	return nd
}
