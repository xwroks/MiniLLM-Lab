// Package paramai 实现授权弹窗的“重新分析”：根据账户、持仓、近期交易表现、回撤、
// 市场状态与风险风格，为 AI 自主授权生成一套完整参数建议，并计算与当前值的显著差异。
package paramai

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/charter"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

// Facts 是参与参数决策的全部系统事实快照。
type Facts struct {
	TotalAssets          float64           `json:"total_assets"`
	Cash                 float64           `json:"cash"`
	CashRatio            float64           `json:"cash_ratio"`
	PositionValue        float64           `json:"position_value"`
	PositionCount        int               `json:"position_count"`
	MaxSinglePositionPct float64           `json:"max_single_position_pct"`
	UnrealizedPnL        float64           `json:"unrealized_pnl"`
	UnrealizedPnLPct     float64           `json:"unrealized_pnl_pct"`
	InitialCapital       float64           `json:"initial_capital"`
	TotalReturnPct       float64           `json:"total_return_pct"`
	Recent30DTrades      int               `json:"recent_30d_trades"`
	Recent30DSells       int               `json:"recent_30d_sells"`
	Recent30DRealizedPnL float64           `json:"recent_30d_realized_pnl"`
	Recent30DFees        float64           `json:"recent_30d_fees"`
	WinRate              float64           `json:"win_rate"`
	ProfitFactor         float64           `json:"profit_factor"`
	AvgWin               float64           `json:"avg_win"`
	AvgLoss              float64           `json:"avg_loss"`
	RuntimeStatus        string            `json:"runtime_status"`
	DayTrades            int               `json:"day_trades"`
	DayAmount            float64           `json:"day_amount"`
	DayPnL               float64           `json:"day_pnl"`
	ConsecutiveLosses    int               `json:"consecutive_losses"`
	MarketState          string            `json:"market_state"`
	MarketLabel          string            `json:"market_label"`
	MarketBreadth        float64           `json:"market_breadth"`
	MarketScore          float64           `json:"market_score"`
	MarketConfidence     float64           `json:"market_confidence"`
	MarketDrivers        []string          `json:"market_drivers,omitempty"`
	ReviewBias           string            `json:"review_bias,omitempty"`
	ReviewRisk           string            `json:"review_risk,omitempty"`
	ReviewSummary        string            `json:"review_summary,omitempty"`
	Attribution          []AttributionStat `json:"attribution,omitempty"`
}

// AttributionStat 是近 30 日按来源/策略拆分的实盘归因摘要，用于参数自动调优闭环。
type AttributionStat struct {
	Actor       string  `json:"actor"`
	StrategyID  string  `json:"strategy_id"`
	Trades      int     `json:"trades"`
	SellTrades  int     `json:"sell_trades"`
	WinTrades   int     `json:"win_trades"`
	RealizedPnL float64 `json:"realized_pnl"`
	WinRate     float64 `json:"win_rate"`
}

// Context 是参数 AI 决策输入。
type Context struct {
	RiskLevel      string        `json:"risk_level"`
	Mode           string        `json:"mode"`
	HasMandate     bool          `json:"has_mandate"`
	AccountAgeDays int           `json:"account_age_days"`
	Current        model.Mandate `json:"current_mandate"`
	Facts          Facts         `json:"facts"`
}

// Result 是一次参数决策结果。
type Result struct {
	Summary   string                `json:"summary"`
	Reasons   []string              `json:"reasons"`
	Suggested *model.Mandate        `json:"suggested"`
	Changes   []model.ParamAIChange `json:"changes"`
	Status    string                `json:"status"` // ok / need_change
	Source    string                `json:"source"` // llm / rules_fallback
}

func normRisk(s string) string { return config.NormalizeRiskLevel(s) }

func roundTo(v, step float64) float64 {
	if step <= 0 {
		return v
	}
	return math.Round(v/step) * step
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func roundMoney(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v >= 10000 {
		return math.Round(v/100) * 100
	}
	if v >= 1000 {
		return math.Round(v/10) * 10
	}
	return math.Round(v)
}

// RuleRecommend 是不依赖大模型的确定性基线决策（也用于 LLM 不可用/失败时兜底）。
// 逻辑与 AI 操盘规范一致：先按风险风格给定基准，再按市场状态、近期胜率/盈亏、
// 连续亏损、回撤与现金充裕度平滑调节，最后统一经过授权归一化与稳重模式硬帽。
func RuleRecommend(ctx Context) Result {
	cur := ctx.Current
	risk := normRisk(ctx.RiskLevel)
	f := ctx.Facts
	reasons := []string{}

	total, single, positions, trades, lossLimit, cashRatio, cooldown, interval, stop, take := 0.0, 0.0, 0, 0, 0.0, 0.0, 0, 0, 0.0, 0.0
	switch risk {
	case config.RiskModeConservative:
		total, single, positions, trades, lossLimit, cashRatio, cooldown, interval, stop, take = 0.50, 0.15, 5, 3, 0.015, 0.15, 60, 30, 0.05, 0.12
		reasons = append(reasons, "风险风格为稳重模式，以回撤控制与现金缓冲优先")
	case config.RiskModeAggressive:
		total, single, positions, trades, lossLimit, cashRatio, cooldown, interval, stop, take = 0.90, 0.22, 8, 8, 0.04, 0.05, 30, 20, 0.09, 0.20
		reasons = append(reasons, "风险风格为风险模式，在硬约束内保留较高仓位与交易弹性")
	default:
		total, single, positions, trades, lossLimit, cashRatio, cooldown, interval, stop, take = 0.75, 0.18, 6, 5, 0.025, 0.10, 45, 30, 0.07, 0.15
		reasons = append(reasons, "风险风格为平衡模式，保持仓位、频率与现金缓冲的均衡")
	}

	switch strings.ToLower(f.MarketState) {
	case "bear":
		total *= 0.65
		single *= 0.75
		positions -= 2
		trades -= 1
		cashRatio += 0.05
		lossLimit *= 0.80
		cooldown += 15
		reasons = append(reasons, "行情判定为弱势（bear），主动压缩总仓位与单票敞口并提高现金缓冲")
	case "neutral", "sideways":
		total *= 0.90
		single *= 0.92
		positions -= 1
		cashRatio += 0.03
		reasons = append(reasons, "行情判定为震荡（neutral），适度收紧仓位并多留现金")
	case "bull":
		reasons = append(reasons, "行情判定为强势（bull），维持风险风格基准敞口")
	}

	weakPerformance := f.Recent30DSells >= 5 && (f.WinRate < 45 || (f.ProfitFactor > 0 && f.ProfitFactor < 0.85))
	strongPerformance := f.Recent30DSells >= 5 && f.WinRate >= 55 && f.ProfitFactor >= 1.3 &&
		f.Recent30DRealizedPnL > 0 && strings.ToLower(f.MarketState) != "bear"
	if weakPerformance {
		total -= 0.10
		single -= 0.02
		trades -= 1
		cashRatio += 0.03
		cooldown += 15
		reasons = append(reasons, fmt.Sprintf("近30日卖出胜率 %.1f%%、盈亏比 %.2f 偏弱，降低仓位与交易频率", f.WinRate*100, f.ProfitFactor))
	} else if strongPerformance {
		total += 0.05
		single += 0.02
		trades += 1
		reasons = append(reasons, fmt.Sprintf("近30日卖出胜率 %.1f%%、盈亏比 %.2f 且实现盈利，小幅提高仓位与交易弹性", f.WinRate*100, f.ProfitFactor))
	}
	if f.Recent30DSells >= 3 && f.Recent30DRealizedPnL < 0 {
		total -= 0.05
		lossLimit *= 0.85
		reasons = append(reasons, "近30日已实现亏损，收紧当日亏损上限")
	}
	// 实盘归因反馈：单独评估 AI 来源的卖出胜率与已实现盈亏，表现差收紧频率/现金，表现好且行情非弱势时小幅放宽。
	if len(f.Attribution) > 0 {
		aiSells, aiWins := 0, 0
		aiPnL := 0.0
		for _, at := range f.Attribution {
			if strings.EqualFold(strings.TrimSpace(at.Actor), "human") {
				continue
			}
			aiSells += at.SellTrades
			aiWins += at.WinTrades
			aiPnL += at.RealizedPnL
		}
		if aiSells >= 5 {
			wr := float64(aiWins) / float64(aiSells) * 100
			if wr < 45 || aiPnL < 0 {
				trades--
				cashRatio += 0.02
				cooldown += 10
				reasons = append(reasons, fmt.Sprintf("AI策略归因偏弱：近30日%d笔卖出胜率%.1f%%、已实现%.0f元，降低交易频率并提高现金缓冲", aiSells, wr, aiPnL))
			} else if wr >= 55 && aiPnL > 0 && strings.ToLower(f.MarketState) != "bear" {
				trades++
				reasons = append(reasons, fmt.Sprintf("AI策略归因良好：近30日%d笔卖出胜率%.1f%%、已实现%.0f元，在非弱势行情小幅提高交易弹性", aiSells, wr, aiPnL))
			}
		}
	}
	if f.ConsecutiveLosses >= 2 {
		total -= 0.10
		trades -= 1
		cooldown += 15
		reasons = append(reasons, fmt.Sprintf("当前连续亏损 %d 次，进入防守状态", f.ConsecutiveLosses))
	}
	if f.UnrealizedPnLPct <= -0.08 && f.PositionValue > 0 {
		total -= 0.12
		single -= 0.03
		lossLimit *= 0.75
		cashRatio += 0.05
		reasons = append(reasons, fmt.Sprintf("持仓浮亏 %.1f%%，优先降低风险敞口并提高现金比例", f.UnrealizedPnLPct*100))
	}
	if f.TotalAssets > 0 && f.TotalAssets < 50000 {
		positions = minInt(positions, 4)
		reasons = append(reasons, "账户规模较小，限制最大持仓只数以控制单票与分散度")
	}
	if ctx.AccountAgeDays >= 0 && ctx.AccountAgeDays < 3 && ctx.HasMandate {
		total -= 0.05
		reasons = append(reasons, "账户运行时间较短，先以较保守仓位积累样本")
	}

	total = clamp(roundTo(total, 0.01), 0.10, 1.0)
	single = clamp(roundTo(single, 0.01), 0.03, total)
	positions = clampInt(positions, 1, 12)
	trades = clampInt(trades, 1, 20)
	lossLimit = clamp(roundTo(lossLimit, 0.005), 0.005, 0.10)
	cooldown = clampInt(cooldown, 0, 240)
	interval = clampInt(interval, 5, 240)
	stop = clamp(roundTo(stop, 0.005), 0.01, 0.30)
	take = clamp(roundTo(take, 0.01), 0.02, 1.0)
	cashRatio = clamp(cashRatio, 0.0, 0.60)

	// 机会成本保护：账户高度空仓、持仓极少且当日零成交时，不允许继续收紧仓位/单票/交易次数与现金线；
	// 对平衡/风险模式给出最低参与额度，避免“越谨慎越不交易”的死循环。
	oppProtect := risk != config.RiskModeConservative && f.CashRatio >= 0.60 && f.DayTrades == 0 && f.PositionCount <= 2
	if oppProtect {
		floored := false
		if total < 0.65 {
			total = 0.65
			floored = true
		}
		if single < 0.18 {
			single = math.Min(total, 0.18)
			floored = true
		}
		if positions < 6 {
			positions = 6
			floored = true
		}
		if trades < 5 {
			trades = 5
			floored = true
		}
		if cashRatio > 0.10 {
			cashRatio = 0.10
			floored = true
		}
		if floored {
			reasons = append(reasons, fmt.Sprintf("机会成本保护：现金比例%.0f%%、持仓%d只、当日0成交，禁止继续收紧仓位/频率，并恢复最低参与额度（总仓≥65%%、单票≥18%%、持仓≥6只、日笔数≥5）", f.CashRatio*100, f.PositionCount))
		}
	}

	sug := cur
	sug.MaxTotalWeight = total
	sug.MaxSingleWeight = single
	sug.MaxPositions = positions
	sug.MaxDailyTrades = trades
	sug.DailyLossLimitPct = lossLimit
	sug.CooldownMinutes = cooldown
	sug.IntervalMinutes = interval
	sug.StopLossPct = stop
	sug.TakeProfitPct = take
	sug.ExcludeST = true
	sug.LLMFallback = cur.LLMFallback
	if sug.LLMFallback != "rules" && sug.LLMFallback != "pause" {
		sug.LLMFallback = "rules"
	}
	if f.TotalAssets > 0 {
		targetCash := roundMoney(f.TotalAssets * cashRatio)
		if targetCash > sug.MinCash {
			sug.MinCash = targetCash
		}
		if oppProtect {
			ceilCash := roundMoney(f.TotalAssets * 0.10)
			if sug.MinCash > ceilCash {
				sug.MinCash = ceilCash
			}
		}
	}
	if sug.MinCash < 0 || math.IsNaN(sug.MinCash) {
		sug.MinCash = 0
	}
	if sug.MaxOrderAmount < 0 || math.IsNaN(sug.MaxOrderAmount) {
		sug.MaxOrderAmount = 0
	}
	if sug.MaxDailyAmount < 0 || math.IsNaN(sug.MaxDailyAmount) {
		sug.MaxDailyAmount = 0
	}
	sug.Universe = append([]string(nil), cur.Universe...)
	autopilot.Normalize(&sug)
	if capped := autopilot.ApplyRiskMode(&sug, risk); capped != nil {
		sug = *capped
	}
	return MakeResult(cur, sug, "", reasons, nil, "rules_fallback")
}

// MakeResult 计算显著差异、状态与展示用文本。
func MakeResult(current, suggested model.Mandate, summary string, reasons []string, changeReasons map[string]string, source string) Result {
	changes := Diff(current, suggested)
	for i := range changes {
		if r := strings.TrimSpace(changeReasons[changes[i].Field]); r != "" {
			changes[i].Reason = r
		}
	}
	status := "ok"
	if len(changes) > 0 {
		status = "need_change"
	}
	if len(changes) > 0 {
		sort.SliceStable(changes, func(i, j int) bool {
			return fieldOrder(changes[i].Field) < fieldOrder(changes[j].Field)
		})
	}
	if reasons == nil {
		reasons = []string{}
	}
	if strings.TrimSpace(summary) == "" {
		if status == "need_change" {
			summary = fmt.Sprintf("当前参数有 %d 项与系统现状不匹配，建议按 AI 参数调整。", len(changes))
		} else {
			summary = "当前授权参数与账户、行情和风险风格匹配，暂无需调整。"
		}
	}
	out := Result{Summary: summary, Reasons: reasons, Suggested: &suggested, Changes: changes, Status: status, Source: source}
	return out
}

func fieldOrder(f string) int {
	order := []string{"max_total_weight", "max_single_weight", "max_positions", "max_daily_trades",
		"max_order_amount", "max_daily_amount", "min_cash", "daily_loss_limit_pct", "stop_loss_pct",
		"take_profit_pct", "cooldown_minutes", "interval_minutes", "universe", "exclude_st", "llm_fallback", "resume_on_restart"}
	for i, k := range order {
		if k == f {
			return i
		}
	}
	return len(order)
}

func fmtMoney(v float64) string {
	if v <= 0 {
		return "不限"
	}
	return "¥" + strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func fmtPct(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v*100), "0"), ".") + "%"
}

// Diff 只输出达到显著阈值的字段变化，避免每日体检制造无意义抖动。
func Diff(cur, sug model.Mandate) []model.ParamAIChange {
	out := []model.ParamAIChange{}
	addF := func(field, label string, a, b, threshold float64, text func(float64) string) {
		if math.Abs(a-b)+1e-12 < threshold {
			return
		}
		dir := "change"
		if b > a {
			dir = "up"
		} else if b < a {
			dir = "down"
		}
		out = append(out, model.ParamAIChange{Field: field, Label: label, Current: a, Suggested: b,
			CurrentText: text(a), SuggestedText: text(b), Direction: dir})
	}
	addI := func(field, label string, a, b int, text func(int) string) {
		if a == b {
			return
		}
		dir := "change"
		if b > a {
			dir = "up"
		} else {
			dir = "down"
		}
		out = append(out, model.ParamAIChange{Field: field, Label: label, Current: a, Suggested: b,
			CurrentText: text(a), SuggestedText: text(b), Direction: dir})
	}
	addF("max_total_weight", "最大总仓位", cur.MaxTotalWeight, sug.MaxTotalWeight, 0.03, fmtPct)
	addF("max_single_weight", "单票上限", cur.MaxSingleWeight, sug.MaxSingleWeight, 0.02, fmtPct)
	addI("max_positions", "最大持仓数", cur.MaxPositions, sug.MaxPositions, func(v int) string { return fmt.Sprintf("%d 只", v) })
	addI("max_daily_trades", "每日最大笔数", cur.MaxDailyTrades, sug.MaxDailyTrades, func(v int) string { return fmt.Sprintf("%d 笔", v) })
	addF("max_order_amount", "单笔最大金额", cur.MaxOrderAmount, sug.MaxOrderAmount, 100, fmtMoney)
	addF("max_daily_amount", "每日最大金额", cur.MaxDailyAmount, sug.MaxDailyAmount, 100, fmtMoney)
	addF("min_cash", "最低现金", cur.MinCash, sug.MinCash, 100, fmtMoney)
	addF("daily_loss_limit_pct", "当日亏损上限", cur.DailyLossLimitPct, sug.DailyLossLimitPct, 0.005, fmtPct)
	addF("stop_loss_pct", "止损（仅记录）", cur.StopLossPct, sug.StopLossPct, 0.01, fmtPct)
	addF("take_profit_pct", "止盈（仅记录）", cur.TakeProfitPct, sug.TakeProfitPct, 0.01, fmtPct)
	addI("cooldown_minutes", "冷却分钟", cur.CooldownMinutes, sug.CooldownMinutes, func(v int) string { return fmt.Sprintf("%d 分钟", v) })
	addI("interval_minutes", "执行间隔", cur.IntervalMinutes, sug.IntervalMinutes, func(v int) string { return fmt.Sprintf("%d 分钟", v) })
	cu, su := strings.Join(cur.Universe, ","), strings.Join(sug.Universe, ",")
	if cu != su {
		dir := "change"
		if cur.Universe == nil && sug.Universe != nil {
			dir = "down"
		}
		ct, st := cu, su
		if ct == "" {
			ct = "全市场"
		}
		if st == "" {
			st = "全市场"
		}
		out = append(out, model.ParamAIChange{Field: "universe", Label: "股票池", Current: cur.Universe, Suggested: sug.Universe,
			CurrentText: ct, SuggestedText: st, Direction: dir})
	}
	if cur.ExcludeST != sug.ExcludeST {
		out = append(out, model.ParamAIChange{Field: "exclude_st", Label: "排除 ST/*ST", Current: cur.ExcludeST, Suggested: sug.ExcludeST,
			CurrentText: yesNo(cur.ExcludeST), SuggestedText: yesNo(sug.ExcludeST), Direction: "change"})
	}
	if cur.LLMFallback != sug.LLMFallback {
		out = append(out, model.ParamAIChange{Field: "llm_fallback", Label: "模型失败策略", Current: cur.LLMFallback, Suggested: sug.LLMFallback,
			CurrentText: fallbackText(cur.LLMFallback), SuggestedText: fallbackText(sug.LLMFallback), Direction: "change"})
	}
	if cur.ResumeOnRestart != sug.ResumeOnRestart {
		out = append(out, model.ParamAIChange{Field: "resume_on_restart", Label: "重启后自动恢复", Current: cur.ResumeOnRestart, Suggested: sug.ResumeOnRestart,
			CurrentText: yesNo(cur.ResumeOnRestart), SuggestedText: yesNo(sug.ResumeOnRestart), Direction: "change"})
	}
	return out
}

func yesNo(b bool) string {
	if b {
		return "是"
	}
	return "否"
}

func fallbackText(s string) string {
	if s == "pause" {
		return "立即暂停"
	}
	return "降级规则引擎"
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// BuildPrompt 构造发送给大模型的系统提示与事实输入。
func BuildPrompt(ctx Context) (system, user string) {
	system = charter.Prompt() + "\n\n" + `你是《AI股灵》的首席交易风控官与量化交易员。请根据系统提供的全套事实（风险风格、账户与持仓、近期交易胜率/盈亏比、策略与来源归因、连续亏损、回撤、运行状态、市场状态与上一份复盘），对“AI 自主交易授权参数”做每日体检并决定最优参数。

必须遵守：
0. 决策排序：优先服务短期（1–2个交易日）获利，其次兼顾长期（数周至数月）获利；在生存与回撤约束内，为捕捉短期机会保留合理的交易频率与仓位弹性，不得因长期保守偏好把参数压到无法参与短期机会。
1. 生存优先、控制回撤；稳重模式/风险模式对应的硬上限不得突破。
2. 盈利稳定且行情偏强时可适度提高仓位/交易频率，以服务短期获利优先目标；连续亏损、浮亏扩大、行情偏弱时必须收紧敞口、提高现金缓冲。
3. 单票上限不得大于总仓位；参数调整应平滑、有依据，不要极端跳变，也不要每天无意义地微调。
4. stop_loss_pct / take_profit_pct 仅记录、不参与执行，也要给出与风险风格匹配的合理值。
5. universe 必须保持当前股票池不变；exclude_st 必须为 true；resume_on_restart 必须保持当前值；llm_fallback 只能是 rules 或 pause。
6. 若当前参数仍合适，needs_change=false，suggested 保持当前值；否则给出完整 suggested 参数，并在 changes 中为每个变化字段给出简短理由。
7. 必须结合 facts.attribution 的实盘归因（AI 策略 vs 人工来源的卖出胜率与已实现盈亏）：AI 策略归因持续偏弱时收紧交易频率、现金缓冲与仓位；归因良好且非弱势行情时可小幅提高交易弹性；人工表现显著优于 AI 时以控敞口、降低频率为先。

只输出一个 JSON 对象，不要 Markdown 代码块或解释文字。结构：
{"summary":"一句话结论","needs_change":true,"reasons":["依据1","依据2"],"changes":[{"field":"max_total_weight","reason":"..."}],"suggested":{"max_total_weight":0.75,"max_single_weight":0.15,"max_positions":6,"max_daily_trades":5,"max_order_amount":0,"max_daily_amount":0,"min_cash":5000,"daily_loss_limit_pct":0.025,"stop_loss_pct":0.07,"take_profit_pct":0.15,"cooldown_minutes":45,"interval_minutes":30,"universe":[],"exclude_st":true,"llm_fallback":"rules","resume_on_restart":false}}

数值范围：max_total_weight 0.1~1；max_single_weight 0.03~max_total_weight；max_positions 1~12；max_daily_trades 1~20；金额类 >=0；daily_loss_limit_pct 0.005~0.1；stop_loss_pct 0.01~0.3；take_profit_pct 0.02~1；cooldown_minutes 0~240；interval_minutes 5~240。所有比例用小数（如 75% 写 0.75）。`
	b, _ := json.Marshal(ctx)
	user = "请基于以下系统事实输出参数体检 JSON：\n" + string(b)
	return system, user
}

type llmSuggested struct {
	MaxTotalWeight    *float64 `json:"max_total_weight"`
	MaxSingleWeight   *float64 `json:"max_single_weight"`
	MaxPositions      *int     `json:"max_positions"`
	MaxDailyTrades    *int     `json:"max_daily_trades"`
	MaxOrderAmount    *float64 `json:"max_order_amount"`
	MaxDailyAmount    *float64 `json:"max_daily_amount"`
	MinCash           *float64 `json:"min_cash"`
	DailyLossLimitPct *float64 `json:"daily_loss_limit_pct"`
	StopLossPct       *float64 `json:"stop_loss_pct"`
	TakeProfitPct     *float64 `json:"take_profit_pct"`
	CooldownMinutes   *int     `json:"cooldown_minutes"`
	IntervalMinutes   *int     `json:"interval_minutes"`
	LLMFallback       *string  `json:"llm_fallback"`
}

type llmChange struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type llmOutput struct {
	Summary     string        `json:"summary"`
	NeedsChange bool          `json:"needs_change"`
	Reasons     []string      `json:"reasons"`
	Changes     []llmChange   `json:"changes"`
	Suggested   *llmSuggested `json:"suggested"`
}

func extractJSONObject(content string) (string, error) {
	s := strings.TrimSpace(content)
	if i := strings.Index(s, "```"); i >= 0 {
		rest := s[i+3:]
		if j := strings.Index(rest, "\n"); j >= 0 {
			rest = rest[j+1:]
		}
		if k := strings.Index(rest, "```"); k >= 0 {
			s = rest[:k]
		}
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return "", fmt.Errorf("模型返回中缺少 JSON 对象")
	}
	return strings.TrimSpace(s[start : end+1]), nil
}

// ParseLLMResponse 解析模型输出，合并到当前授权并做范围钳制、稳重模式硬帽与差异计算。
// 模型未明确给出的字段沿用当前值；股票池与重启恢复开关始终保留用户当前设置。
func ParseLLMResponse(content string, ctx Context) Result {
	raw, err := extractJSONObject(content)
	if err != nil {
		return fallbackFromError(ctx, err)
	}
	var lo llmOutput
	if err := json.Unmarshal([]byte(raw), &lo); err != nil {
		return fallbackFromError(ctx, fmt.Errorf("模型输出不是合法 JSON: %v", err))
	}
	cur := ctx.Current
	risk := normRisk(ctx.RiskLevel)
	sug := cur
	if lo.Suggested != nil {
		s := lo.Suggested
		if s.MaxTotalWeight != nil {
			sug.MaxTotalWeight = clamp(roundTo(*s.MaxTotalWeight, 0.01), 0.10, 1.0)
		}
		if s.MaxSingleWeight != nil {
			sug.MaxSingleWeight = clamp(roundTo(*s.MaxSingleWeight, 0.01), 0.03, sug.MaxTotalWeight)
		}
		if s.MaxPositions != nil {
			sug.MaxPositions = clampInt(*s.MaxPositions, 1, 12)
		}
		if s.MaxDailyTrades != nil {
			sug.MaxDailyTrades = clampInt(*s.MaxDailyTrades, 1, 20)
		}
		if s.MaxOrderAmount != nil {
			sug.MaxOrderAmount = math.Max(0, *s.MaxOrderAmount)
		}
		if s.MaxDailyAmount != nil {
			sug.MaxDailyAmount = math.Max(0, *s.MaxDailyAmount)
		}
		if s.MinCash != nil {
			sug.MinCash = math.Max(0, *s.MinCash)
		}
		if s.DailyLossLimitPct != nil {
			sug.DailyLossLimitPct = clamp(roundTo(*s.DailyLossLimitPct, 0.005), 0.005, 0.10)
		}
		if s.StopLossPct != nil {
			sug.StopLossPct = clamp(roundTo(*s.StopLossPct, 0.005), 0.01, 0.30)
		}
		if s.TakeProfitPct != nil {
			sug.TakeProfitPct = clamp(roundTo(*s.TakeProfitPct, 0.01), 0.02, 1.0)
		}
		if s.CooldownMinutes != nil {
			sug.CooldownMinutes = clampInt(*s.CooldownMinutes, 0, 240)
		}
		if s.IntervalMinutes != nil {
			sug.IntervalMinutes = clampInt(*s.IntervalMinutes, 5, 240)
		}
		if s.LLMFallback != nil && (*s.LLMFallback == "rules" || *s.LLMFallback == "pause") {
			sug.LLMFallback = *s.LLMFallback
		}
	}
	// 硬性保留：股票池、ST 过滤、重启恢复由用户控制，避免模型误改。
	sug.Universe = append([]string(nil), cur.Universe...)
	sug.ExcludeST = true
	sug.ResumeOnRestart = cur.ResumeOnRestart
	if sug.LLMFallback != "rules" && sug.LLMFallback != "pause" {
		sug.LLMFallback = "rules"
	}
	// 金额类若模型输出 NaN/Inf 或负数，清理。
	for _, ptr := range []*float64{&sug.MaxOrderAmount, &sug.MaxDailyAmount, &sug.MinCash} {
		if math.IsNaN(*ptr) || math.IsInf(*ptr, 0) || *ptr < 0 {
			*ptr = 0
		}
	}
	autopilot.Normalize(&sug)
	if capped := autopilot.ApplyRiskMode(&sug, risk); capped != nil {
		sug = *capped
	}
	if err := autopilot.Validate(&sug); err != nil {
		return fallbackFromError(ctx, err)
	}
	reasons := make([]string, 0, len(lo.Reasons))
	for _, r := range lo.Reasons {
		if t := strings.TrimSpace(r); t != "" {
			reasons = append(reasons, t)
		}
	}
	if len(reasons) == 0 {
		reasons = []string{"AI 已结合账户、近期表现与市场状态完成参数体检"}
	}
	changeReasons := map[string]string{}
	for _, c := range lo.Changes {
		if t := strings.TrimSpace(c.Reason); t != "" {
			changeReasons[c.Field] = t
		}
	}
	res := MakeResult(cur, sug, strings.TrimSpace(lo.Summary), reasons, changeReasons, "llm")
	if len(res.Changes) > 0 && len(changeReasons) == 0 {
		// 模型没有给逐项理由时，为每项用通用说明兜底。
		for i := range res.Changes {
			if res.Changes[i].Reason == "" {
				res.Changes[i].Reason = "按当前风险风格、账户状态与行情由 AI 综合评估调整"
			}
		}
	}
	return res
}

func fallbackFromError(ctx Context, err error) Result {
	r := RuleRecommend(ctx)
	r.Reasons = append([]string{fmt.Sprintf("大模型分析不可用（%s），已按规则模型生成参数建议", err.Error())}, r.Reasons...)
	return r
}
