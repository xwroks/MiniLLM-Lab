// Package insight 把系统内部状态翻译成人能看懂的话：
// 为什么买、为什么卖、为什么不动、接下来什么条件会触发动作，以及当前的涨跌条件概率。
// 所有结论都来自给定数据，不做无根据的断言；预测一律是条件概率，不是保证。
package insight

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/strategy"
)

// FlowView 是东方财富口径的分档资金流（单位：元；比率为占成交额百分比）。
type FlowView struct {
	Main       float64 `json:"main"`
	Super      float64 `json:"super"`
	Big        float64 `json:"big"`
	Mid        float64 `json:"mid"`
	Small      float64 `json:"small"`
	MainRatio  float64 `json:"main_ratio"`
	SmallRatio float64 `json:"small_ratio"`
}

// Breadth 是全市场涨跌家数。
type Breadth struct {
	Up, Down, Flat, LimitUp, LimitDown int
	MedianPct                          float64
}

// Liquidity 是两市成交额与量比。
type Liquidity struct {
	Amount, PrevAmount, Ratio float64
}

// Input 是一次分析所需的全部事实。
type Input struct {
	Now        time.Time
	Regime     string
	Strategy   string
	Summary    string
	Equity     float64
	Cash       float64
	Positions  []model.Position
	Holdings   []strategy.Holding
	Decisions  []model.Decision
	Rejects    []risk.Rejection
	Candidates []strategy.Candidate
	Quotes     map[string]model.Stock
	Bars       map[string][]model.Bar
	Breadth    Breadth
	Liquidity  Liquidity
	MarketFlow *FlowView
	Flows      map[string]*FlowView
	GateReason string
	Mode       string
	Autopilot  string // armed / paused / off
	Trading    bool
	AsOf       time.Time
	Stale      bool
}

// Pulse 是市场脉搏。
type Pulse struct {
	Up         int      `json:"up"`
	Down       int      `json:"down"`
	Flat       int      `json:"flat"`
	LimitUp    int      `json:"limit_up"`
	LimitDown  int      `json:"limit_down"`
	UpRatio    float64  `json:"up_ratio"`
	Amount     float64  `json:"amount"`
	AmountRate float64  `json:"amount_rate"`
	MainNet    float64  `json:"main_net"`
	MainRatio  float64  `json:"main_ratio"`
	RetailNet  float64  `json:"retail_net"`
	Mood       int      `json:"mood"`
	MoodLabel  string   `json:"mood_label"`
	Regime     string   `json:"regime"`
	Verdict    string   `json:"verdict"`
	Facts      []string `json:"facts"`
}

// OpExplain 解释一条操作或一次“不操作”。
type OpExplain struct {
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Action        string   `json:"action"`
	Status        string   `json:"status"`
	Reason        string   `json:"reason"`
	Evidence      []string `json:"evidence"`
	Shares        int      `json:"shares"`
	Price         float64  `json:"price"`
	ProfitPct     float64  `json:"profit_pct"`
	Profit        float64  `json:"profit"`
	Weight        float64  `json:"weight"`
	Stop          float64  `json:"stop"`
	Target        float64  `json:"target"`
	StopDistPct   float64  `json:"stop_dist_pct"`
	RR            float64  `json:"rr"`
	Priority      int      `json:"priority"`
	NextCondition string   `json:"next_condition"`
}

// Factor 是条件预测里的单项依据及其对分数的贡献。
type Factor struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Weight float64 `json:"weight,omitempty"`
	Detail string  `json:"detail"`
}

// DataQuality 描述条件预测所用样本与数据完整度。
type DataQuality struct {
	Level   string   `json:"level"`
	Bars    int      `json:"bars"`
	HasFlow bool     `json:"has_flow"`
	Notes   []string `json:"notes,omitempty"`
}

// Forecast 是个股条件预测。
type Forecast struct {
	Version     string      `json:"version"`
	AsOf        string      `json:"as_of"`
	Code        string      `json:"code"`
	Name        string      `json:"name"`
	Price       float64     `json:"price"`
	ChangePct   float64     `json:"change_pct"`
	Up          int         `json:"up"`
	Flat        int         `json:"flat"`
	Down        int         `json:"down"`
	Score       float64     `json:"score"`
	Support     float64     `json:"support"`
	Resistance  float64     `json:"resistance"`
	Stop        float64     `json:"stop"`
	RR          float64     `json:"rr"`
	Confidence  string      `json:"confidence"`
	DataQuality DataQuality `json:"data_quality"`
	Factors     []Factor    `json:"factors"`
	Invalidate  []string    `json:"invalidate"`
	Basis       []string    `json:"basis"`
	Flow        *FlowView   `json:"flow"`
	Note        string      `json:"note"`
}

// Report 是交互页的整体负载。
type Report struct {
	GeneratedAt string      `json:"generated_at"`
	Regime      string      `json:"regime"`
	Strategy    string      `json:"strategy"`
	Mode        string      `json:"mode"`
	Autopilot   string      `json:"autopilot"`
	Equity      float64     `json:"equity"`
	Cash        float64     `json:"cash"`
	PositionPct float64     `json:"position_pct"`
	AsOf        string      `json:"as_of"`
	Stale       bool        `json:"stale"`
	Trading     bool        `json:"trading"`
	Freshness   string      `json:"freshness"`
	Pulse       Pulse       `json:"pulse"`
	Ops         []OpExplain `json:"ops"`
	Watch       []OpExplain `json:"watch"`
	Rejects     []string    `json:"rejects"`
	Idle        string      `json:"idle,omitempty"`
	Forecast    *Forecast   `json:"forecast,omitempty"`
}

// Build 生成交互页负载；code 非空时附带该股的条件预测。
func Build(in Input, code string) *Report {
	r := &Report{
		GeneratedAt: in.Now.Format("2006-01-02 15:04:05"),
		Regime:      in.Regime,
		Strategy:    in.Strategy,
		Mode:        in.Mode,
		Autopilot:   autopilotCN(in.Autopilot),
		Equity:      in.Equity,
		Cash:        in.Cash,
	}
	if r.Equity <= 0 {
		r.Equity = in.Cash
	}
	r.PositionPct = 0
	if r.Equity > 0 {
		r.PositionPct = (r.Equity - in.Cash) / r.Equity * 100
	}
	r.Stale, r.Trading = in.Stale, in.Trading
	switch {
	case in.AsOf.IsZero():
		r.Freshness = "行情快照时间未知"
	case in.Stale:
		r.AsOf = in.AsOf.Format("15:04:05")
		r.Freshness = "行情快照已标记过期，数据可能不是最新一笔"
	default:
		r.AsOf = in.AsOf.Format("15:04:05")
		age := int(in.Now.Sub(in.AsOf).Seconds())
		if age < 0 {
			age = 0
		}
		if age < 120 {
			r.Freshness = fmt.Sprintf("行情快照 %d 秒前", age)
		} else {
			r.Freshness = fmt.Sprintf("行情快照 %d 分 %d 秒前", age/60, age%60)
		}
	}
	r.Pulse = buildPulse(in)
	r.Ops = explainOps(in)
	r.Watch = explainWatch(in)
	r.Rejects = explainRejects(in)
	if len(in.Decisions) == 0 {
		r.Idle = "本轮还没有产生决策。常见原因按优先级：非交易时段 → 周期未到（默认 5 分钟）→ 自主授权未开启 → 交易资格/流动性过滤后没有可买标的 → 组合风险预算已满。空仓同样是有原因的决策，不是“系统没反应”。"
	}
	if code != "" {
		r.Forecast = ForecastFor(in, code)
	}
	return r
}

func autopilotCN(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "armed":
		return "自主交易已启用"
	case "paused":
		return "自主交易已暂停"
	case "stopped":
		return "自主交易已停止"
	case "disarmed":
		return "自主交易未启用"
	case "":
		return "未知"
	}
	return s
}

// JSON 返回给大模型阅读的紧凑事实（去掉与本轮问题无关的空字段）。
func (r *Report) JSON() string {
	b, err := json.Marshal(r)
	if err != nil {
		return "{}"
	}
	s := string(b)
	if len(s) > 6000 {
		s = s[:6000] + "…"
	}
	return s
}

func buildPulse(in Input) Pulse {
	p := Pulse{Up: in.Breadth.Up, Down: in.Breadth.Down, Flat: in.Breadth.Flat,
		LimitUp: in.Breadth.LimitUp, LimitDown: in.Breadth.LimitDown, Regime: in.Regime}
	total := p.Up + p.Down + p.Flat
	if total > 0 {
		p.UpRatio = float64(p.Up) / float64(total) * 100
	}
	p.Amount = in.Liquidity.Amount
	// Ratio 在不同数据源里既可能是倍数（1.06）也可能是缺失；统一按金额现算，避免把倍数当百分比。
	if in.Liquidity.PrevAmount > 0 && in.Liquidity.Amount > 0 {
		p.AmountRate = (in.Liquidity.Amount/in.Liquidity.PrevAmount - 1) * 100
	} else if in.Liquidity.Ratio > 0 {
		p.AmountRate = (in.Liquidity.Ratio - 1) * 100
	}
	if in.MarketFlow != nil {
		p.MainNet = in.MarketFlow.Main
		p.MainRatio = in.MarketFlow.MainRatio
		p.RetailNet = in.MarketFlow.Small
	}
	// 情绪分：涨跌家数 60% + 主力净流入方向 25% + 量能 15%，全部落在 0–100。
	mood := 50.0
	if total > 0 {
		mood += (p.UpRatio - 50) * 0.6
	}
	if in.MarketFlow != nil {
		switch {
		case in.MarketFlow.MainRatio > 1.5:
			mood += 12
		case in.MarketFlow.MainRatio > 0:
			mood += 6
		case in.MarketFlow.MainRatio < -1.5:
			mood -= 12
		case in.MarketFlow.MainRatio < 0:
			mood -= 6
		}
	}
	switch {
	case p.AmountRate > 10:
		mood += 5
	case p.AmountRate < -10:
		mood -= 5
	}
	p.Mood = int(math.Max(0, math.Min(100, mood)))
	p.MoodLabel = moodLabel(p.Mood)

	var facts []string
	if total > 0 {
		facts = append(facts, fmt.Sprintf("全市场 %d 涨 / %d 跌 / %d 平，涨停 %d 家、跌停 %d 家",
			p.Up, p.Down, p.Flat, p.LimitUp, p.LimitDown))
	}
	if p.Amount > 0 {
		if in.Liquidity.PrevAmount > 0 {
			facts = append(facts, fmt.Sprintf("两市成交额 %.0f 亿，较上一交易日 %+.1f%%", p.Amount/1e8, p.AmountRate))
		} else {
			facts = append(facts, fmt.Sprintf("两市成交额 %.0f 亿（上一交易日基数缺失，暂不显示量比）", p.Amount/1e8))
		}
	}
	if in.MarketFlow != nil {
		facts = append(facts, fmt.Sprintf("主力净流入 %+.1f 亿（占成交额 %+.2f%%），小单（散户）净流入 %+.1f 亿",
			p.MainNet/1e8, p.MainRatio, p.RetailNet/1e8))
	} else {
		facts = append(facts, "本次快照没有分档资金数据（数据源未返回），主力/散户判断暂不可用")
	}
	facts = append(facts, fmt.Sprintf("系统判定行情状态：%s，当前策略：%s", cnRegime(in.Regime), orDash(in.Strategy)))
	p.Facts = facts

	switch {
	case p.Mood >= 70:
		p.Verdict = "情绪偏热：上涨家数占优，但追高要防冲高回落，优先等回踩确认。"
	case p.Mood >= 55:
		p.Verdict = "情绪偏暖：赚钱效应尚可，可以按计划分批参与，但不追情绪高点。"
	case p.Mood >= 45:
		p.Verdict = "情绪中性：多空拉锯，指数与个股分化，适合小仓位试错而不是重仓押注。"
	case p.Mood >= 30:
		p.Verdict = "情绪偏冷：下跌家数占优，控制仓位、优先保住现金，等企稳信号。"
	default:
		p.Verdict = "情绪冰点：普跌格局，任何买入都需要更严格的确认条件和更小的仓位。"
	}
	return p
}

func moodLabel(v int) string {
	switch {
	case v >= 80:
		return "过热"
	case v >= 65:
		return "偏热"
	case v >= 50:
		return "中性偏暖"
	case v >= 35:
		return "偏冷"
	default:
		return "冰点"
	}
}

func cnRegime(r string) string {
	switch strings.ToLower(strings.TrimSpace(r)) {
	case "bull":
		return "多头（bull）"
	case "bear":
		return "空头（bear）"
	case "sideways":
		return "震荡（sideways）"
	case "":
		return "未知"
	}
	return r
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// explainOps 解释持仓与当轮决策的真实原因，并给出下一步触发条件。
func explainOps(in Input) []OpExplain {
	holding := map[string]strategy.Holding{}
	for _, h := range in.Holdings {
		holding[h.Code] = h
	}
	decByCode := map[string]model.Decision{}
	for _, d := range in.Decisions {
		decByCode[d.Code] = d
	}
	var out []OpExplain
	seen := map[string]bool{}
	for _, p := range in.Positions {
		op := OpExplain{Code: p.Code, Name: p.Name, Action: "持有", Status: "holding",
			Shares: p.Shares, Price: p.CurrentPrice, ProfitPct: p.ProfitPct, Profit: p.Profit, Priority: 3}
		if in.Equity > 0 {
			op.Weight = p.MarketValue / in.Equity * 100
		}
		if h, ok := holding[p.Code]; ok {
			op.Stop, op.Target = h.Stop, h.Target
			op.Evidence = append(op.Evidence, fmt.Sprintf("状态 %s，持有 %d 日，浮动 %+.2fR", orDash(h.State), h.DaysHeld, h.ProfitR))
		}
		if p.CurrentPrice > 0 && op.Stop > 0 {
			op.StopDistPct = (op.Stop/p.CurrentPrice - 1) * 100
		}
		if op.Stop > 0 && op.Target > 0 && p.CurrentPrice > op.Stop {
			op.RR = (op.Target - p.CurrentPrice) / (p.CurrentPrice - op.Stop)
		}
		if d, ok := decByCode[p.Code]; ok {
			if isSell(d.Action) {
				op.Action = "卖出"
				op.Status = "decided"
				op.Priority = 1
			}
			op.Reason = d.Reason
			if len(d.Signals) > 0 {
				op.Evidence = append(op.Evidence, "信号："+strings.Join(d.Signals, "、"))
			}
			if d.Score > 0 {
				op.Evidence = append(op.Evidence, fmt.Sprintf("评分 %.1f", d.Score))
			}
		}
		if op.Reason == "" {
			if _, ok := holding[p.Code]; ok {
				op.Reason = fallbackHoldReason(p, op.Stop, op.Target)
			} else {
				op.Reason = fmt.Sprintf("持仓成本 %.2f，现价 %.2f，浮动 %+.2f%%。本轮策略计划里没有该标的的止损/目标，系统不会凭猜测下单，等下一轮策略计算后再给出条件。",
					p.AvgCost, p.CurrentPrice, p.ProfitPct)
			}
		}
		op.NextCondition = nextCondition(op, p)
		out = append(out, op)
		seen[p.Code] = true
	}
	// 计划买入但尚未成交的标的也要能解释。
	for _, d := range in.Decisions {
		if seen[d.Code] || !isBuy(d.Action) {
			continue
		}
		op := OpExplain{Code: d.Code, Name: d.Name, Action: "买入", Status: "planned",
			Shares: d.Shares, Price: d.Price, Reason: d.Reason, Priority: 2}
		if len(d.Signals) > 0 {
			op.Evidence = append(op.Evidence, "信号："+strings.Join(d.Signals, "、"))
		}
		if d.Score > 0 {
			op.Evidence = append(op.Evidence, fmt.Sprintf("评分 %.1f（入选线由系统配置决定）", d.Score))
		}
		if f, ok := in.Flows[d.Code]; ok && f != nil {
			op.Evidence = append(op.Evidence, fmt.Sprintf("主力净流入占成交额 %+.2f%%", f.MainRatio))
		}
		op.NextCondition = "成交需要同时满足：交易时段、授权 armed、仓位与行业集中度未超限、价格未触及涨跌停。"
		out = append(out, op)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority < out[j].Priority
		}
		return math.Abs(out[i].Profit) > math.Abs(out[j].Profit)
	})
	return out
}

func fallbackHoldReason(p model.Position, stop, target float64) string {
	parts := []string{fmt.Sprintf("持仓成本 %.2f，现价 %.2f，浮动 %+.2f%%", p.AvgCost, p.CurrentPrice, p.ProfitPct)}
	if stop > 0 {
		parts = append(parts, fmt.Sprintf("系统止损位 %.2f（距现价 %+.1f%%）", stop, (stop/p.CurrentPrice-1)*100))
	}
	if target > 0 {
		parts = append(parts, fmt.Sprintf("目标位 %.2f（距现价 %+.1f%%）", target, (target/p.CurrentPrice-1)*100))
	}
	return strings.Join(parts, "；") + "。本轮策略未给出该标的的卖出信号，因此保持持有。"
}

func nextCondition(op OpExplain, p model.Position) string {
	if op.Status == "decided" && op.Action == "卖出" {
		return "该卖出指令已进入本轮决策，等风控与授权复核后按市价/限价撮合；若未成交则下轮重试，跌破止损位会转为止损单。"
	}
	if op.Stop > 0 && p.CurrentPrice > 0 {
		return fmt.Sprintf("跌破 %.2f 触发止损离场；触及 %.2f 考虑分批止盈；两者之间按持有处理。",
			op.Stop, op.Target)
	}
	if op.Stop <= 0 {
		return "系统尚未给出该标的的止损位：下一轮策略预览会把 ATR 止损写入计划，在此之前不会触发自动卖出。"
	}
	return "价格未触及系统止损/目标位，且策略没有新信号时继续持有。"
}

// explainWatch 解释候选池里“为什么没买”。
func explainWatch(in Input) []OpExplain {
	var out []OpExplain
	held := map[string]bool{}
	for _, p := range in.Positions {
		held[p.Code] = true
	}
	for _, c := range in.Candidates {
		if held[c.Code] {
			continue
		}
		if len(out) >= 8 {
			break
		}
		op := OpExplain{Code: c.Code, Name: c.Name, Action: "观察", Status: "candidate",
			Price: c.Price, Reason: c.Reason}
		op.Evidence = append(op.Evidence, fmt.Sprintf("评分 %.1f，形态 %s", c.Score, orDash(c.Setup)))
		if c.ATR > 0 {
			op.Evidence = append(op.Evidence, fmt.Sprintf("ATR %.2f（约 %.1f%% 波动）", c.ATR, c.ATR/c.Price*100))
		}
		if f, ok := in.Flows[c.Code]; ok && f != nil {
			op.Evidence = append(op.Evidence, fmt.Sprintf("主力净额 %+.0f 万，占成交额 %+.2f%%", f.Main/1e4, f.MainRatio))
		}
		switch {
		case c.Score < 58:
			op.NextCondition = fmt.Sprintf("评分 %.1f 未达到入选线，属于“看得见但不买”；只有评分抬升或入选线下调才会进入下单集合。", c.Score)
		default:
			op.NextCondition = "评分已达标，未买入通常是仓位/行业集中度/风险预算已满，或该标的当日被资格规则限制。"
		}
		out = append(out, op)
	}
	return out
}

func explainRejects(in Input) []string {
	var out []string
	for i, r := range in.Rejects {
		if i >= 8 {
			break
		}
		out = append(out, fmt.Sprintf("%s %s：%s", r.Code, actionCN(r.Action), r.Reason))
	}
	return out
}

func actionCN(a string) string {
	switch a {
	case "buy":
		return "买入"
	case "add":
		return "加仓"
	case "sell":
		return "卖出"
	case "reduce":
		return "减仓"
	case "close":
		return "清仓"
	case "hold":
		return "持有"
	case "watch":
		return "观察"
	}
	return a
}

func isBuy(a string) bool  { return a == "buy" || a == "add" }
func isSell(a string) bool { return a == "sell" || a == "reduce" || a == "close" }

// ForecastFor 给出个股的条件概率与关键价位。
func ForecastFor(in Input, code string) *Forecast {
	bars := in.Bars[code]
	q, ok := in.Quotes[code]
	f := &Forecast{Version: "quant-v1", Code: code, Price: q.Price, ChangePct: q.ChangePct, Flow: in.Flows[code]}
	if ok {
		f.Name = q.Name
	}
	if len(bars) > 0 {
		f.AsOf = bars[len(bars)-1].Date
	}
	f.DataQuality = DataQuality{Bars: len(bars), HasFlow: f.Flow != nil}
	if len(bars) < 21 {
		f.DataQuality.Level = "不足"
		f.DataQuality.Notes = []string{"日线不足 21 根"}
		f.Note = "日线不足 21 根，无法给出可靠的条件概率；请先补充历史行情。"
		f.Up, f.Flat, f.Down = 0, 100, 0
		return f
	}
	closes := make([]float64, 0, len(bars))
	for _, b := range bars {
		closes = append(closes, b.Close)
	}
	price := closes[len(closes)-1]
	if f.Price <= 0 {
		f.Price = price
	}
	ma5, ma20, ma60 := ma(closes, 5), ma(closes, 20), ma(closes, 60)
	rsi := rsi14(closes)
	atr := atr14(bars)
	score := 0.0
	var basis []string
	trend := 0.0
	if price > ma20 {
		trend += 1
		basis = append(basis, fmt.Sprintf("价格 %.2f 站在 MA20 %.2f 之上", price, ma20))
	} else {
		trend -= 1
		basis = append(basis, fmt.Sprintf("价格 %.2f 位于 MA20 %.2f 之下", price, ma20))
	}
	if ma5 > ma20 {
		trend += 0.8
		basis = append(basis, fmt.Sprintf("MA5 %.2f 高于 MA20，短期均线多头", ma5))
	} else {
		trend -= 0.5
		basis = append(basis, fmt.Sprintf("MA5 %.2f 低于 MA20，短期均线走弱", ma5))
	}
	if ma60 > 0 && ma20 > ma60 {
		trend += 0.6
		basis = append(basis, "中期均线（MA20>MA60）保持向上")
	} else if ma60 > 0 {
		trend -= 0.3
	}
	score += trend
	rsiScore := 0.0
	switch {
	case rsi >= 70:
		rsiScore = -0.8
		basis = append(basis, fmt.Sprintf("RSI14 %.1f 偏高，短线有回吐压力", rsi))
	case rsi <= 30:
		rsiScore = 0.6
		basis = append(basis, fmt.Sprintf("RSI14 %.1f 偏低，存在超跌反弹条件", rsi))
	default:
		basis = append(basis, fmt.Sprintf("RSI14 %.1f 处于中性区间", rsi))
	}
	score += rsiScore
	flowScore := 0.0
	if f.Flow != nil {
		switch {
		case f.Flow.MainRatio > 1:
			flowScore = 0.8
			basis = append(basis, fmt.Sprintf("主力净流入占成交额 %+.2f%%，资金面偏多", f.Flow.MainRatio))
		case f.Flow.MainRatio < -1:
			flowScore = -0.8
			basis = append(basis, fmt.Sprintf("主力净流出占成交额 %+.2f%%，资金面偏空", f.Flow.MainRatio))
		}
	}
	score += flowScore
	// 行情状态微调：空头里同样的技术形态成功率更低。
	regimeScore := 0.0
	switch strings.ToLower(in.Regime) {
	case "bear":
		regimeScore = -0.5
	case "bull":
		regimeScore = 0.4
	}
	score += regimeScore
	f.Factors = []Factor{
		{Name: "均线结构", Score: round1(trend), Weight: 1, Detail: "价格与 MA5/MA20/MA60 的相对位置"},
		{Name: "超买超卖", Score: round1(rsiScore), Weight: 1, Detail: fmt.Sprintf("RSI14 = %.1f", rsi)},
		{Name: "主力资金", Score: round1(flowScore), Weight: 1, Detail: flowDetail(f.Flow)},
		{Name: "行情状态", Score: round1(regimeScore), Weight: 1, Detail: cnRegime(in.Regime)},
	}
	f.Score = round1(score)
	up := 40 + score*6
	down := 32 - score*5
	if up < 15 {
		up = 15
	}
	if up > 75 {
		up = 75
	}
	if down < 12 {
		down = 12
	}
	if down > 60 {
		down = 60
	}
	if up+down > 92 {
		k := 92 / (up + down)
		up, down = up*k, down*k
	}
	// 波动率越高，方向判断越不可靠：把上涨/下跌概率向 50% 收缩，避免高波动股给出过度自信的数字。
	vol := 0.0
	if price > 0 {
		vol = atr / price
	}
	if vol > 0.07 {
		up = 50 + (up-50)*0.8
		down = 50 + (down-50)*0.8
	}
	f.Up, f.Down = int(math.Round(up)), int(math.Round(down))
	f.Flat = 100 - f.Up - f.Down
	if f.Flat < 0 {
		f.Flat = 0
	}
	f.Support = ma20
	if ma20 <= 0 {
		f.Support = price * 0.95
	}
	f.Resistance = price + 2*atr
	if atr <= 0 {
		f.Resistance = price * 1.05
	}
	f.Stop = price - 2*atr
	if f.Stop <= 0 {
		f.Stop = price * 0.92
	}
	if f.Price > f.Stop {
		f.RR = (f.Resistance - f.Price) / (f.Price - f.Stop)
	}
	switch {
	case len(bars) >= 120 && price > 0 && atr/price < 0.05:
		f.Confidence = "较高（120 根以上日线，波动率适中）"
	case len(bars) >= 60:
		f.Confidence = "中等（60 根以上日线）"
	default:
		f.Confidence = "偏低（历史样本不足，概率仅供参考）"
	}
	if f.Stop > 0 {
		f.Invalidate = append(f.Invalidate, fmt.Sprintf("收盘跌破 %.2f（参考止损）→ 多头结构判断失效", f.Stop))
	}
	if f.Support > 0 {
		f.Invalidate = append(f.Invalidate, fmt.Sprintf("收盘跌破 MA20 %.2f 且不能次日收回 → 趋势依据失效", f.Support))
	}
	if f.Flow != nil {
		f.Invalidate = append(f.Invalidate, "主力资金由净流入转为净流出超过成交额的 1% → 资金依据失效")
	} else {
		f.Invalidate = append(f.Invalidate, "资金面数据缺失，本预测只依赖价格结构，权重应下调")
	}
	if vol > 0 {
		f.Factors = append(f.Factors, Factor{Name: "波动率", Score: 0, Weight: 0, Detail: fmt.Sprintf("ATR/价格 = %.1f%%%s", vol*100, map[bool]string{true: "，已下调方向概率", false: ""}[vol > 0.07])})
	}
	switch {
	case len(bars) >= 120 && f.Flow != nil:
		f.DataQuality.Level = "高"
	case len(bars) >= 60:
		f.DataQuality.Level = "中"
	default:
		f.DataQuality.Level = "低"
	}
	if f.Flow == nil {
		f.DataQuality.Notes = append(f.DataQuality.Notes, "缺少主力资金分档数据")
	}
	if len(bars) < 60 {
		f.DataQuality.Notes = append(f.DataQuality.Notes, "日线少于 60 根")
	}
	if vol > 0.07 {
		f.DataQuality.Notes = append(f.DataQuality.Notes, "波动率偏高，方向概率已收缩")
	}
	f.Basis = basis
	f.Note = "概率由均线结构、RSI、ATR 与主力资金按固定权重折算，属于条件概率而非预测保证；触发条件失效时应立即放弃该判断。"
	return f
}

func flowDetail(f *FlowView) string {
	if f == nil {
		return "无分档资金数据"
	}
	return fmt.Sprintf("主力净额 %+.0f 万，占成交额 %+.2f%%", f.Main/1e4, f.MainRatio)
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func ma(v []float64, n int) float64 {
	if len(v) < n || n <= 0 {
		return 0
	}
	s := 0.0
	for _, x := range v[len(v)-n:] {
		s += x
	}
	return s / float64(n)
}

func rsi14(closes []float64) float64 {
	if len(closes) < 15 {
		return 50
	}
	gain, loss := 0.0, 0.0
	for i := len(closes) - 14; i < len(closes); i++ {
		d := closes[i] - closes[i-1]
		if d > 0 {
			gain += d
		} else {
			loss -= d
		}
	}
	if loss == 0 {
		return 100
	}
	rs := gain / loss
	return 100 - 100/(1+rs)
}

func atr14(bars []model.Bar) float64 {
	if len(bars) < 15 {
		return 0
	}
	sum := 0.0
	for i := len(bars) - 14; i < len(bars); i++ {
		h, l := bars[i].High, bars[i].Low
		pc := bars[i-1].Close
		tr := math.Max(h-l, math.Max(math.Abs(h-pc), math.Abs(l-pc)))
		sum += tr
	}
	return sum / 14
}

// AnswerRule 是不依赖大模型的规则问答，保证断网/未配模型时交互页仍然可用。
func AnswerRule(question string, in Input, code string) string {
	q := strings.ToLower(strings.TrimSpace(question))
	r := Build(in, code)
	var b strings.Builder
	switch {
	case strings.Contains(q, "预测") || strings.Contains(q, "涨") || strings.Contains(q, "跌") || strings.Contains(q, "走势"):
		if r.Forecast != nil {
			f := r.Forecast
			fmt.Fprintf(&b, "%s（%s）现在 %.2f，%+.2f%%。条件概率：上涨 %d%%、震荡 %d%%、下跌 %d%%。\n",
				f.Name, f.Code, f.Price, f.ChangePct, f.Up, f.Flat, f.Down)
			if len(f.Basis) > 0 {
				b.WriteString("依据：" + strings.Join(f.Basis, "；") + "。\n")
			}
			fmt.Fprintf(&b, "关键价位：支撑 %.2f、压力 %.2f、参考止损 %.2f。\n", f.Support, f.Resistance, f.Stop)
			b.WriteString(f.Note)
		} else {
			b.WriteString("请先在页面上选择一只股票（或输入代码），我再给出该股的条件概率。\n")
			b.WriteString(r.Pulse.Verdict)
		}
	case strings.Contains(q, "主力") || strings.Contains(q, "资金") || strings.Contains(q, "散户"):
		if r.Pulse.MainNet == 0 && r.Pulse.MainRatio == 0 {
			b.WriteString("本次快照没有分档资金数据（数据源未返回），主力与散户方向暂不可判断；不拿 0 当结论。\n")
		} else {
			b.WriteString(fmt.Sprintf("主力资金代表大单方向，散户看小单：当前主力净额 %+.1f 亿、小单 %+.1f 亿。资金流是同步指标，不等于后续涨跌，只用来判断“谁在承接”。\n",
				r.Pulse.MainNet/1e8, r.Pulse.RetailNet/1e8))
		}
		b.WriteString(strings.Join(r.Pulse.Facts, "；") + "。\n")
	case strings.Contains(q, "为什么") || strings.Contains(q, "复盘") || strings.Contains(q, "操作"):
		if len(r.Ops) == 0 {
			b.WriteString("当前没有持仓与决策记录。\n")
		}
		if r.Idle != "" {
			b.WriteString(r.Idle + "\n")
		}
		for _, op := range r.Ops {
			fmt.Fprintf(&b, "· %s %s：%s\n", op.Name, op.Action, op.Reason)
			if len(op.Evidence) > 0 {
				b.WriteString("  依据：" + strings.Join(op.Evidence, "；") + "\n")
			}
			b.WriteString("  下一步：" + op.NextCondition + "\n")
		}
		if len(r.Rejects) > 0 {
			b.WriteString("被拦截的动作：\n")
			for _, x := range r.Rejects {
				b.WriteString("· " + x + "\n")
			}
		}
	case strings.Contains(q, "大盘") || strings.Contains(q, "市场") || strings.Contains(q, "情绪"):
		b.WriteString(strings.Join(r.Pulse.Facts, "；") + "。\n")
		b.WriteString(fmt.Sprintf("情绪分 %d（%s）。%s\n", r.Pulse.Mood, r.Pulse.MoodLabel, r.Pulse.Verdict))
	case strings.Contains(q, "下一步") || strings.Contains(q, "计划") || strings.Contains(q, "仓位"):
		fmt.Fprintf(&b, "当前总资产 %.0f 元，现金 %.0f 元，仓位 %.1f%%，模式 %s，自主授权 %s。\n",
			r.Equity, r.Cash, r.PositionPct, orDash(r.Mode), orDash(r.Autopilot))
		if len(r.Watch) > 0 {
			b.WriteString("正在观察的候选：\n")
			for _, w := range r.Watch {
				fmt.Fprintf(&b, "· %s（评分 %.1f）：%s\n", w.Name, scoreOf(w), w.NextCondition)
			}
		}
		b.WriteString("执行顺序：策略打分 → 风控闸门（仓位/行业/风险预算）→ 授权（armed/冷却/日亏上限）→ 撮合。任何一环不通过都不会下单。\n")
	default:
		b.WriteString(strings.Join(r.Pulse.Facts, "；") + "。\n")
		if len(r.Ops) > 0 {
			b.WriteString("持仓方面：\n")
			for _, op := range r.Ops {
				if op.Status == "holding" {
					fmt.Fprintf(&b, "· %s：%s\n", op.Name, op.Reason)
				}
			}
		}
		b.WriteString("你可以问我：为什么现在持有/卖出某只股票、明天大概怎么走、主力在买什么、系统下一步会做什么。")
	}
	b.WriteString("\n（以上为系统内数据分析，不构成投资建议。）")
	return b.String()
}

func scoreOf(w OpExplain) float64 {
	for _, e := range w.Evidence {
		if strings.HasPrefix(e, "评分 ") {
			var v float64
			if _, err := fmt.Sscanf(e, "评分 %f", &v); err == nil {
				return v
			}
		}
	}
	return 0
}
