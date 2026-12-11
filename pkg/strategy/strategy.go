// Package strategy 是 AI 股灵的确定性策略内核：
// 市场状态 → 候选评分 → 风险预算仓位 → 持仓退出阶梯。
// LLM 只负责复核与解释，不再直接决定股数与止损。
package strategy

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/model"
)

// Regime 市场状态。
type Regime string

const (
	RegimeBull    Regime = "bull"
	RegimeNeutral Regime = "neutral"
	RegimeBear    Regime = "bear"
)

// Config 策略参数；零值由 DefaultConfig 补齐。
type Config struct {
	MaxPositions    int
	MaxSingleWeight float64
	MaxSectorWeight float64
	MaxSectorCount  int
	MinCashPct      float64
	RiskPerTradePct float64
	ATRStopMult     float64
	ATRTrailMult    float64
	TakeProfitR     float64
	PartialTakePct  float64
	TimeStopDays    int
	FastExitSeconds int
	MinScore        float64
	MinAmount       float64
	MinPrice        float64
	MaxATRPct       float64
	MaxRet20        float64
}

// DefaultConfig 返回保守可执行的默认参数。
func DefaultConfig() Config {
	return Config{
		MaxPositions:    10,
		MaxSingleWeight: 0.20,
		MaxSectorWeight: 0.30,
		MaxSectorCount:  2,
		MinCashPct:      0.05,
		RiskPerTradePct: 0.010,
		ATRStopMult:     2.2,
		ATRTrailMult:    3.0,
		TakeProfitR:     2.5,
		PartialTakePct:  0.5,
		TimeStopDays:    60,
		FastExitSeconds: 45,
		MinScore:        58,
		MinAmount:       5e7,
		MinPrice:        2,
		MaxATRPct:       0.08,
		MaxRet20:        0.40,
	}
}

func (c Config) normalized() Config {
	d := DefaultConfig()
	if c.MaxPositions <= 0 {
		c.MaxPositions = d.MaxPositions
	}
	if c.MaxSingleWeight <= 0 || c.MaxSingleWeight > 1 {
		c.MaxSingleWeight = d.MaxSingleWeight
	}
	if c.MaxSectorWeight <= 0 || c.MaxSectorWeight > 1 {
		c.MaxSectorWeight = d.MaxSectorWeight
	}
	if c.MaxSectorCount <= 0 {
		c.MaxSectorCount = d.MaxSectorCount
	}
	if c.MinCashPct < 0 || c.MinCashPct >= 1 {
		c.MinCashPct = d.MinCashPct
	}
	if c.RiskPerTradePct <= 0 || c.RiskPerTradePct > 0.05 {
		c.RiskPerTradePct = d.RiskPerTradePct
	}
	if c.ATRStopMult <= 0 {
		c.ATRStopMult = d.ATRStopMult
	}
	if c.ATRTrailMult <= 0 {
		c.ATRTrailMult = d.ATRTrailMult
	}
	if c.TakeProfitR <= 0 {
		c.TakeProfitR = d.TakeProfitR
	}
	if c.PartialTakePct <= 0 || c.PartialTakePct >= 1 {
		c.PartialTakePct = d.PartialTakePct
	}
	if c.TimeStopDays <= 0 {
		c.TimeStopDays = d.TimeStopDays
	}
	if c.FastExitSeconds <= 0 {
		c.FastExitSeconds = d.FastExitSeconds
	}
	if c.MinScore <= 0 {
		c.MinScore = d.MinScore
	}
	if c.MinAmount <= 0 {
		c.MinAmount = d.MinAmount
	}
	if c.MinPrice <= 0 {
		c.MinPrice = d.MinPrice
	}
	if c.MaxATRPct <= 0 {
		c.MaxATRPct = d.MaxATRPct
	}
	if c.MaxRet20 <= 0 {
		c.MaxRet20 = d.MaxRet20
	}
	return c
}

// Action 是一条可执行的策略动作。
type Action struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Side   string  `json:"side"` // buy / sell
	Shares int     `json:"shares"`
	Price  float64 `json:"price"`
	Reason string  `json:"reason"`
	Kind   string  `json:"kind"` // stop / trail / take / time / trend / entry
	Stop   float64 `json:"stop,omitempty"`
	Target float64 `json:"target,omitempty"`
	Score  float64 `json:"score,omitempty"`
	Sector string  `json:"sector,omitempty"`
}

// Holding 是持仓的策略状态，供 LLM 与 UI 展示。
type Holding struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Shares   int     `json:"shares"`
	Cost     float64 `json:"cost"`
	Price    float64 `json:"price"`
	ProfitR  float64 `json:"profit_r"`
	Stop     float64 `json:"stop"`
	Target   float64 `json:"target"`
	ATR      float64 `json:"atr"`
	DaysHeld int     `json:"days_held"`
	State    string  `json:"state"`
}

// Candidate 是量化候选。
type Candidate struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Sector string  `json:"sector"`
	Price  float64 `json:"price"`
	Score  float64 `json:"score"`
	ATR    float64 `json:"atr"`
	Stop   float64 `json:"stop"`
	Target float64 `json:"target"`
	Shares int     `json:"shares"`
	Setup  string  `json:"setup"`
	Reason string  `json:"reason"`
	Ret20  float64 `json:"ret20"`
	RSI    float64 `json:"rsi"`
}

// Plan 是一次完整策略计划。
type Plan struct {
	Regime     Regime
	Exposure   float64
	Equity     float64
	Invested   float64
	Candidates []Candidate
	Holdings   []Holding
	Actions    []Action
	Notes      []string
	Params     Config
}

// Metrics 是单只股票的日线指标。
type Metrics struct {
	Bars     int
	Price    float64
	ATR      float64
	ATRPct   float64
	MA5      float64
	MA10     float64
	MA20     float64
	MA60     float64
	Slope20  float64
	Ret5     float64
	Ret20    float64
	Ret60    float64
	VolRatio float64
	RSI      float64
	High20   float64
	Low20    float64
}

// Compute 计算指标；bars 按时间升序，最后一根为最新。
// ATRPercent 返回最近收盘价口径的 ATR 百分比（14 日），用于风险单位/止损距离。
// bars 不足或无有效价格时返回 0。
func ATRPercent(bars []model.Bar, n int) float64 {
	if n <= 0 {
		n = 14
	}
	if len(bars) < n+1 {
		return 0
	}
	last := bars[len(bars)-1].Close
	if last <= 0 {
		return 0
	}
	a := atr(bars, n)
	if a <= 0 {
		return 0
	}
	return a / last
}

// StopDistancePercent 返回策略口径的止损距离：ATRStopMult × ATR%，并以 MaxATRPct 封顶。
// 返回 0 表示无法估算，调用方应回落到固定阈值。
func StopDistancePercent(bars []model.Bar, cfg Config) float64 {
	cfg = cfg.normalized()
	pct := ATRPercent(bars, 14) * cfg.ATRStopMult
	if pct <= 0 {
		return 0
	}
	if cfg.MaxATRPct > 0 && pct > cfg.MaxATRPct {
		pct = cfg.MaxATRPct
	}
	return pct
}

func Compute(bars []model.Bar) Metrics {	m := Metrics{Bars: len(bars)}
	if len(bars) == 0 {
		return m
	}
	n := len(bars)
	m.Price = bars[n-1].Close
	m.MA5 = sma(bars, 5)
	m.MA10 = sma(bars, 10)
	m.MA20 = sma(bars, 20)
	m.MA60 = sma(bars, 60)
	if n >= 6 && bars[n-6].Close > 0 {
		m.Ret5 = m.Price/bars[n-6].Close - 1
	}
	if n >= 21 && bars[n-21].Close > 0 {
		m.Ret20 = m.Price/bars[n-21].Close - 1
	}
	if n >= 61 && bars[n-61].Close > 0 {
		m.Ret60 = m.Price/bars[n-61].Close - 1
	}
	if n >= 25 {
		prevMA := sma(bars[:n-5], 20)
		if prevMA > 0 {
			m.Slope20 = (m.MA20 - prevMA) / prevMA
		}
	}
	m.ATR = atr(bars, 14)
	if m.Price > 0 {
		m.ATRPct = m.ATR / m.Price
	}
	m.RSI = rsi(bars, 14)
	m.VolRatio = volumeRatio(bars, 5, 20)
	lo := n - 20
	if lo < 0 {
		lo = 0
	}
	m.High20 = bars[lo].High
	m.Low20 = bars[lo].Low
	if m.High20 <= 0 {
		m.High20 = bars[lo].Close
	}
	if m.Low20 <= 0 {
		m.Low20 = bars[lo].Close
	}
	for i := lo; i < n; i++ {
		if bars[i].High > m.High20 {
			m.High20 = bars[i].High
		}
		if bars[i].Low > 0 && bars[i].Low < m.Low20 {
			m.Low20 = bars[i].Low
		}
	}
	return m
}

// DetectRegime 用指数日线与候选池上涨家数占比判断市场状态。
func DetectRegime(indexBars []model.Bar, breadth float64) Regime {
	if len(indexBars) < 60 {
		return RegimeNeutral
	}
	m := Compute(indexBars)
	if m.MA20 <= 0 || m.MA60 <= 0 {
		return RegimeNeutral
	}
	switch {
	case m.Price > m.MA20 && m.MA20 > m.MA60 && m.Slope20 > 0 && breadth >= 0.45:
		return RegimeBull
	case m.Price < m.MA20 && m.MA20 < m.MA60 && m.Slope20 < 0 && breadth < 0.55:
		return RegimeBear
	default:
		return RegimeNeutral
	}
}

func (r Regime) exposureCap() float64 {
	switch r {
	case RegimeBull:
		return 0.85
	case RegimeBear:
		return 0.35
	default:
		return 0.65
	}
}

func (r Regime) riskFactor() float64 {
	switch r {
	case RegimeBull:
		return 1.2
	case RegimeBear:
		return 0.5
	default:
		return 1.0
	}
}

// Analyze 生成组合计划。bars 必须包含持仓、候选池与指数。
func Analyze(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config) *Plan {
	return AnalyzeAt(acct, quotes, bars, indexBars, sectors, cfg, time.Now())
}

// AnalyzeAt 是 Analyze 的可注入时钟版本，供历史回测按交易日复现持有天数与过期规则。
func AnalyzeAt(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, now time.Time) *Plan {
	cfg = cfg.normalized()
	p := &Plan{Equity: equity(acct, quotes), Params: cfg}
	if acct == nil {
		p.Regime = RegimeNeutral
		return p
	}
	for _, pos := range acct.Positions {
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			p.Invested += float64(pos.Shares) * q.Price
		} else {
			p.Invested += float64(pos.Shares) * pos.AvgCost
		}
	}

	p.Regime = DetectRegime(indexBars, breadth(quotes))
	p.Exposure = p.Regime.exposureCap() // 总仓位上限（占总资产）

	sectorOf := func(code string) string {
		if sectors != nil {
			if s := strings.TrimSpace(sectors[code]); s != "" {
				return s
			}
		}
		return "其他"
	}

	// 1) 持仓退出阶梯
	exited := map[string]bool{}
	for i := range acct.Positions {
		pos := &acct.Positions[i]
		q, ok := quotes[pos.Code]
		if !ok || q.Price <= 0 {
			continue
		}
		m := Compute(bars[pos.Code])
		h, action := holdingPlan(pos, q, m, cfg, now)
		p.Holdings = append(p.Holdings, h)
		if action != nil {
			p.Actions = append(p.Actions, *action)
			if action.Shares >= pos.Shares {
				exited[pos.Code] = true
			}
		}
	}

	// 2) 候选评分与建仓
	ranked := rankCandidates(p, acct, quotes, bars, indexBars, sectors, cfg, sectorOf)
	p.Candidates = ranked

	// 先模拟本轮退出：释放的现金、仓位与行业名额要能立即用于新开仓。
	exitedQty := map[string]int{}
	for _, a := range p.Actions {
		if a.Side == "sell" && a.Shares > 0 {
			exitedQty[a.Code] += a.Shares
		}
	}
	remaining := make([]model.Position, 0, len(acct.Positions))
	for _, pos := range acct.Positions {
		sh := pos.Shares - exitedQty[pos.Code]
		if sh <= 0 {
			continue
		}
		pos.Shares = sh
		remaining = append(remaining, pos)
	}
	slots := cfg.MaxPositions - len(remaining)
	if slots <= 0 || p.Regime == RegimeBear {
		if p.Regime == RegimeBear {
			p.Notes = append(p.Notes, "空头状态：暂停新开仓，只执行持仓退出")
		}
		return p
	}

	capValue := p.Equity * cfg.MaxSingleWeight
	totalCap := p.Equity * cfg.MaxSectorWeight
	sectorCount := map[string]int{}
	sectorValue := map[string]float64{}
	simInvested := 0.0
	for i := range remaining {
		pos := &remaining[i]
		s := sectorOf(pos.Code)
		sectorCount[s]++
		value := float64(pos.Shares) * pos.AvgCost
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			value = float64(pos.Shares) * q.Price
		}
		sectorValue[s] += value
		simInvested += value
	}
	simCash := acct.Cash
	for _, a := range p.Actions {
		if a.Side == "sell" && a.Price > 0 {
			simCash += float64(a.Shares) * a.Price * 0.9985 // 扣佣金/印花税/过户费近似
		}
	}
	simPositions := len(remaining)
	riskPct := cfg.RiskPerTradePct * p.Regime.riskFactor()

	for i := range ranked {
		c := &ranked[i]
		if slots <= 0 || simPositions >= cfg.MaxPositions {
			break
		}
		if c.Score < cfg.MinScore {
			continue
		}
		if sectorCount[c.Sector] >= cfg.MaxSectorCount {
			continue
		}
		// 行业额度按“剩余空间”收缩，而不是整笔跳过：避免第一只占满后其余同行业标的全被拒。
		room := capValue
		if totalCap > 0 {
			left := totalCap - sectorValue[c.Sector]
			if left <= 0 {
				continue
			}
			if left < room {
				room = left
			}
		}
		q := quotes[c.Code]
		shares := sizePosition(q, c.ATR, p.Equity, simCash, cfg, riskPct)
		if shares <= 0 {
			continue
		}
		value := float64(shares) * c.Price
		if value > room {
			shares = int(room/c.Price/100) * 100
			value = float64(shares) * c.Price
		}
		if shares <= 0 {
			continue
		}
		if simCash-value < p.Equity*cfg.MinCashPct {
			continue
		}
		if p.Equity > 0 && (simInvested+value)/p.Equity > p.Exposure+0.0001 {
			continue
		}
		c.Shares = shares
		c.Stop = c.Price - cfg.ATRStopMult*c.ATR
		if c.Stop <= 0 {
			c.Stop = c.Price * 0.92
		}
		c.Target = c.Price + cfg.TakeProfitR*(c.Price-c.Stop)
		p.Actions = append(p.Actions, Action{
			Code: c.Code, Name: c.Name, Side: "buy", Shares: shares, Price: c.Price,
			Reason: fmt.Sprintf("量化入选：%s，评分%.0f，%s", c.Setup, c.Score, c.Reason),
			Kind:   "entry", Stop: c.Stop, Target: c.Target, Score: c.Score, Sector: c.Sector,
		})
		simCash -= value
		simInvested += value
		simPositions++
		slots--
		sectorCount[c.Sector]++
		sectorValue[c.Sector] += value
	}
	return p
}

func holdingPlan(pos *model.Position, q model.Stock, m Metrics, cfg Config, now time.Time) (Holding, *Action) {
	atr := m.ATR
	if atr <= 0 {
		atr = q.Price * 0.03
	}
	stop := pos.AvgCost - cfg.ATRStopMult*atr
	if stop <= 0 {
		stop = pos.AvgCost * 0.88
	}
	risk := pos.AvgCost - stop
	if risk < q.Price*0.015 {
		risk = q.Price * 0.015
		stop = pos.AvgCost - risk
	}
	high := pos.HighSinceBuy
	if q.High > high {
		high = q.High
	}
	if high > pos.AvgCost {
		trail := high - cfg.ATRTrailMult*atr
		if trail > stop {
			stop = trail
		}
	}
	profitR := (q.Price - pos.AvgCost) / risk
	if profitR >= 1 {
		be := pos.AvgCost * 1.002
		if be > stop {
			stop = be
		}
	}
	target := pos.AvgCost + cfg.TakeProfitR*risk
	days := daysHeld(pos.BuyDate, now)
	h := Holding{
		Code: pos.Code, Name: pos.Name, Shares: pos.Shares, Cost: pos.AvgCost,
		Price: q.Price, ProfitR: round2(profitR), Stop: round2(stop), Target: round2(target),
		ATR: round2(atr), DaysHeld: days,
	}
	switch {
	case q.Price <= stop:
		h.State = "已触发止损"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price,
			Reason: fmt.Sprintf("策略止损：现价%.2f 跌破止损%.2f（%+.1fR）", q.Price, stop, profitR),
			Kind:   "stop", Stop: stop,
		}
	case profitR >= cfg.TakeProfitR && !pos.PartialTPDone:
		shares := int(float64(pos.Shares)*cfg.PartialTakePct/100) * 100
		if shares >= 100 && shares < pos.Shares {
			h.State = "分批止盈"
			return h, &Action{
				Code: pos.Code, Name: pos.Name, Side: "sell", Shares: shares, Price: q.Price,
				Reason: fmt.Sprintf("分批止盈：达到%.1fR，卖出%d股，剩余仓位上移止损", profitR, shares),
				Kind:   "take", Stop: stop, Target: target,
			}
		}
	}
	if days >= cfg.TimeStopDays && profitR < 0.3 && m.MA20 > 0 && q.Price < m.MA20 {
		h.State = "时间止损"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price,
			Reason: fmt.Sprintf("时间止损：持有%d日仍低于MA20，累计%+.1fR", days, profitR),
			Kind:   "time", Stop: stop,
		}
	}
	if m.MA60 > 0 && q.Price < m.MA60 && m.MA20 < m.MA60 && profitR < 0 {
		h.State = "趋势破位"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price,
			Reason: "趋势破位：价格与MA20均跌破MA60",
			Kind:   "trend", Stop: stop,
		}
	}
	h.State = "持有"
	return h, nil
}

// withQuote 用实时价覆盖最后一根日线的收盘/最高/最低，让评分反映盘中变化。
func withQuote(bars []model.Bar, q model.Stock) []model.Bar {
	if len(bars) == 0 || q.Price <= 0 {
		return bars
	}
	out := append([]model.Bar(nil), bars...)
	last := &out[len(out)-1]
	last.Close = q.Price
	if q.High > 0 && q.High > last.High {
		last.High = q.High
	}
	if q.Low > 0 && (last.Low <= 0 || q.Low < last.Low) {
		last.Low = q.Low
	}
	return out
}

func rankCandidates(p *Plan, acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, sectorOf func(string) string) []Candidate {
	held := map[string]bool{}
	for _, pos := range acct.Positions {
		held[pos.Code] = true
	}
	idxRet20 := Compute(indexBars).Ret20
	type raw struct {
		c Candidate
	}
	var list []raw
	for code, q := range quotes {
		if held[code] || q.Price <= 0 {
			continue
		}
		m := Compute(withQuote(bars[code], q))
		if m.Bars < 60 || m.MA20 <= 0 || m.MA60 <= 0 {
			continue
		}
		if q.Price < cfg.MinPrice || m.ATRPct < 0.01 || m.ATRPct > cfg.MaxATRPct {
			continue
		}
		if q.Amount > 0 && q.Amount < cfg.MinAmount {
			continue
		}
		if q.LimitUp > 0 && q.Price >= q.LimitUp-0.001 {
			continue
		}
		if m.Price < m.MA20 || m.MA20 < m.MA60 || m.Slope20 <= 0 {
			continue
		}
		if m.Ret20 > cfg.MaxRet20 || m.RSI > 88 {
			continue
		}
		if m.Price > m.MA10+2.5*m.ATR {
			continue // 过度偏离短期均线，不追高
		}
		score, setup, reason := scoreCandidate(m, q, idxRet20)
		c := Candidate{
			Code: code, Name: q.Name, Sector: sectorOf(code), Price: q.Price,
			Score: round2(score), ATR: round2(m.ATR), Setup: setup, Reason: reason,
			Ret20: round2(m.Ret20 * 100), RSI: round2(m.RSI),
		}
		list = append(list, raw{c})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if math.Abs(list[i].c.Score-list[j].c.Score) > 0.001 {
			return list[i].c.Score > list[j].c.Score
		}
		return quotes[list[i].c.Code].Amount > quotes[list[j].c.Code].Amount
	})
	out := make([]Candidate, 0, len(list))
	for _, r := range list {
		out = append(out, r.c)
	}
	return out
}

func scoreCandidate(m Metrics, q model.Stock, idxRet20 float64) (float64, string, string) {
	trendRaw := 0.0
	if m.Price > m.MA20 {
		trendRaw += 10
	}
	if m.MA20 > m.MA60 {
		trendRaw += 10
	}
	if m.Slope20 > 0 {
		trendRaw += 10
	}
	trend := trendRaw / 30 * 100
	mom := clamp(50+m.Ret20*120, 0, 100)
	rs := clamp(50+(m.Ret20-idxRet20)*180, 0, 100)
	vol := clamp(50+(m.VolRatio-1)*40, 0, 100)
	liq := 0.0
	if q.Amount > 0 {
		liq = clamp(35+18*math.Log10(q.Amount/5e7), 0, 100)
	}
	setup := "趋势跟随"
	setupScore := 55.0
	if m.High20 > 0 && m.Price >= m.High20*0.99 && m.VolRatio >= 1.2 {
		setup = "放量突破"
		setupScore = 95
	} else if m.MA20 > 0 && math.Abs(m.Price-m.MA20) <= 0.9*m.ATR && m.RSI >= 40 && m.RSI <= 68 {
		setup = "均线回踩"
		setupScore = 85
	}
	penalty := 0.0
	if m.ATRPct > 0.055 {
		penalty += (m.ATRPct - 0.055) * 400
	}
	if m.RSI > 78 {
		penalty += 8
	}
	if m.Ret5 > 0.12 {
		penalty += 8
	}
	score := trend*0.30 + mom*0.20 + rs*0.15 + vol*0.08 + liq*0.07 + setupScore*0.20 - penalty
	score = clamp(score, 0, 100)
	reason := fmt.Sprintf("20日%+.1f%% 量比%.2f RSI%.0f 波动%.1f%%", m.Ret20*100, m.VolRatio, m.RSI, m.ATRPct*100)
	return score, setup, reason
}

func sizePosition(q model.Stock, atr, equity, cash float64, cfg Config, riskPct float64) int {
	if q.Price <= 0 || equity <= 0 {
		return 0
	}
	stopDist := cfg.ATRStopMult * atr
	if stopDist < q.Price*0.025 {
		stopDist = q.Price * 0.025
	}
	byRisk := equity * riskPct / stopDist
	byWeight := equity * cfg.MaxSingleWeight / q.Price
	byCash := (cash - equity*cfg.MinCashPct) / q.Price
	byLiq := math.Inf(1)
	if q.Amount > 0 {
		byLiq = q.Amount * 0.01 / q.Price // 不超过当日成交额的 1%
	}
	n := math.Min(math.Min(byRisk, byWeight), math.Min(byCash, byLiq))
	return int(n/100) * 100
}

func breadth(quotes map[string]model.Stock) float64 {
	n, up := 0, 0
	for _, q := range quotes {
		if q.Price <= 0 || q.PrevClose <= 0 {
			continue
		}
		n++
		if q.Price > q.PrevClose {
			up++
		}
	}
	if n == 0 {
		return 0.5
	}
	return float64(up) / float64(n)
}

func equity(acct *model.Account, quotes map[string]model.Stock) float64 {
	if acct == nil {
		return 0
	}
	total := acct.Cash
	for _, pos := range acct.Positions {
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			total += float64(pos.Shares) * q.Price
		} else {
			total += float64(pos.Shares) * pos.AvgCost
		}
	}
	return total
}

func positionShares(acct *model.Account, code string) int {
	for _, pos := range acct.Positions {
		if pos.Code == code {
			return pos.Shares
		}
	}
	return 0
}

func daysHeld(buyDate string, now time.Time) int {
	if buyDate == "" {
		return 0
	}
	t, err := time.ParseInLocation("2006-01-02", buyDate, time.Local)
	if err != nil {
		return 0
	}
	return int(now.Sub(t).Hours() / 24)
}

func sma(bars []model.Bar, n int) float64 {
	if len(bars) == 0 {
		return 0
	}
	if n > len(bars) {
		n = len(bars)
	}
	sum := 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		sum += bars[i].Close
	}
	return sum / float64(n)
}

func atr(bars []model.Bar, n int) float64 {
	if len(bars) < 2 {
		return 0
	}
	if n > len(bars)-1 {
		n = len(bars) - 1
	}
	sum := 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		tr := bars[i].High - bars[i].Low
		if bars[i-1].Close > 0 {
			tr = math.Max(tr, math.Abs(bars[i].High-bars[i-1].Close))
			tr = math.Max(tr, math.Abs(bars[i].Low-bars[i-1].Close))
		}
		sum += tr
	}
	return sum / float64(n)
}

func rsi(bars []model.Bar, n int) float64 {
	if len(bars) < n+1 {
		return 50
	}
	gain, loss := 0.0, 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		ch := bars[i].Close - bars[i-1].Close
		if ch > 0 {
			gain += ch
		} else {
			loss -= ch
		}
	}
	if loss == 0 {
		return 100
	}
	return 100 - 100/(1+gain/loss)
}

func volumeRatio(bars []model.Bar, short, long int) float64 {
	if len(bars) < short+long {
		return 1
	}
	s, l := 0.0, 0.0
	for i := len(bars) - short; i < len(bars); i++ {
		s += float64(bars[i].Volume)
	}
	for i := len(bars) - short - long; i < len(bars)-short; i++ {
		l += float64(bars[i].Volume)
	}
	if l == 0 {
		return 1
	}
	return (s / float64(short)) / (l / float64(long))
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Decisions 把计划转成统一决策；卖出在前，买入在后。
func (p *Plan) Decisions() []model.Decision {
	if p == nil {
		return nil
	}
	var out []model.Decision
	for _, a := range p.Actions {
		if a.Side != "sell" {
			continue
		}
		out = append(out, model.Decision{
			Code: a.Code, Name: a.Name, Action: "sell", Shares: a.Shares, Price: a.Price,
			Reason: a.Reason, Signals: []string{"策略", a.Kind}, Score: 100,
		})
	}
	for _, a := range p.Actions {
		if a.Side != "buy" {
			continue
		}
		out = append(out, model.Decision{
			Code: a.Code, Name: a.Name, Action: "buy", Shares: a.Shares, Price: a.Price,
			Reason: a.Reason, Signals: []string{"策略", a.Kind}, Score: a.Score,
			Risk: fmt.Sprintf("止损%.2f", a.Stop), Invalidation: fmt.Sprintf("跌破%.2f", a.Stop),
		})
	}
	return out
}

// Brief 生成给 LLM 的紧凑策略摘要。
func (p *Plan) Brief() string {
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "市场状态=%s 总资产=%.0f 已持仓=%.0f 目标仓位上限=%.0f%%\n", p.Regime, p.Equity, p.Invested, p.Exposure*100)
	if len(p.Holdings) > 0 {
		b.WriteString("持仓策略：\n")
		for _, h := range p.Holdings {
			fmt.Fprintf(&b, "- %s %s %d股 成本%.2f 现价%.2f %+.1fR 止损%.2f 目标%.2f 持有%d日 %s\n",
				h.Code, h.Name, h.Shares, h.Cost, h.Price, h.ProfitR, h.Stop, h.Target, h.DaysHeld, h.State)
		}
	}
	n := len(p.Candidates)
	if n > 12 {
		n = 12
	}
	if n > 0 {
		b.WriteString("量化候选（按评分排序，股数已按风险预算算好）：\n")
		for i := 0; i < n; i++ {
			c := p.Candidates[i]
			fmt.Fprintf(&b, "- %s %s 评分%.0f %s 价%.2f 止损%.2f 目标%.2f 建议%d股 板块%s 20日%+.1f%% RSI%.0f\n",
				c.Code, c.Name, c.Score, c.Setup, c.Price, c.Stop, c.Target, c.Shares, c.Sector, c.Ret20, c.RSI)
		}
	}
	if len(p.Notes) > 0 {
		b.WriteString("约束：\n")
		for _, x := range p.Notes {
			b.WriteString("- " + x + "\n")
		}
	}
	return b.String()
}

// Summary 生成适合“AI 建议摘要”展示的 10+ 条要点（分号分隔）。
func (p *Plan) Summary() string {
	if p == nil {
		return ""
	}
	var parts []string
	parts = append(parts, fmt.Sprintf("市场状态 %s，总仓位上限 %.0f%%", p.Regime, p.Exposure*100))
	investedPct := 0.0
	if p.Equity > 0 {
		investedPct = p.Invested / p.Equity * 100
	}
	parts = append(parts, fmt.Sprintf("当前持仓 %d 只，已投入 %.0f%%，总资产 %.0f 元", len(p.Holdings), investedPct, p.Equity))
	if len(p.Actions) > 0 {
		var exits, buys int
		var reasons []string
		for _, a := range p.Actions {
			if a.Side == "sell" {
				exits++
				if len(reasons) < 3 {
					reasons = append(reasons, fmt.Sprintf("%s %s", a.Name, a.Kind))
				}
			} else {
				buys++
			}
		}
		parts = append(parts, fmt.Sprintf("本轮策略动作：退出 %d 笔、新开仓 %d 笔", exits, buys))
		if len(reasons) > 0 {
			parts = append(parts, "退出原因："+strings.Join(reasons, "、"))
		}
	} else {
		parts = append(parts, "本轮无强制退出，继续按止损/止盈阶梯管理")
	}
	for i, h := range p.Holdings {
		if i >= 3 {
			break
		}
		parts = append(parts, fmt.Sprintf("持仓 %s %+.1fR，止损 %.2f，目标 %.2f，%s", h.Name, h.ProfitR, h.Stop, h.Target, h.State))
	}
	for i, c := range p.Candidates {
		if i >= 3 {
			break
		}
		parts = append(parts, fmt.Sprintf("候选 %s 评分 %.0f，%s，建议 %d 股", c.Name, c.Score, c.Setup, c.Shares))
	}
	parts = append(parts,
		fmt.Sprintf("单笔风险预算 %.1f%% 权益，止损距离 %.1f 倍 ATR", p.Params.RiskPerTradePct*100, p.Params.ATRStopMult),
		fmt.Sprintf("单票上限 %.0f%%，单行业上限 %.0f%% 且最多 %d 只", p.Params.MaxSingleWeight*100, p.Params.MaxSectorWeight*100, p.Params.MaxSectorCount),
		fmt.Sprintf("最多持仓 %d 只，现金至少保留 %.0f%%", p.Params.MaxPositions, p.Params.MinCashPct*100),
		fmt.Sprintf("止盈纪律：%.1fR 分批卖出 %.0f%%，跌破 %.1f 倍 ATR 移动止损", p.Params.TakeProfitR, p.Params.PartialTakePct*100, p.Params.ATRTrailMult),
		fmt.Sprintf("时间止损 %d 日；跌破 MA60 且 MA20 下穿 MA60 时趋势退出", p.Params.TimeStopDays),
		fmt.Sprintf("盘中每 %d 秒独立检查止损，不等待下一轮模型决策", p.Params.FastExitSeconds),
	)
	for len(parts) < 10 {
		parts = append(parts, "执行顺序：先卖后买，所有订单仍须通过风控闸门")
	}
	return strings.Join(parts, "；")
}
