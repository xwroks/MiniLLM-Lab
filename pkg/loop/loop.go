package loop

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/ai"
	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/gateway"
	"aiguling/pkg/llm"
	"aiguling/pkg/llmagent"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/monitor"
	"aiguling/pkg/news"
	"aiguling/pkg/notify"
	"aiguling/pkg/risk"
	"aiguling/pkg/store"
	"aiguling/pkg/webinfo"
)

// Loop 主循环：分析→决策→闸门→撮合→复盘→简报
type Loop struct {
	mu      sync.Mutex
	cfg     config.Config
	gw      *gateway.Gateway
	acct    *model.Account
	store   store.Store
	matcher *matching.Engine
	decider *ai.Decider
	monitor *monitor.Monitor
	notify  *notify.Service
	news    *news.Service

	llm       *llm.Client
	llmCfg    config.LLMConfig
	llmBudget *llm.Budget
	userLLM   bool // 当前 client 是否来自用户自接模型
	agent     *llmagent.Agent
	gate      *risk.Gate
	prov      *provider
	search    webinfo.Searcher

	mode           string // manual / advise / auto
	uid            int64
	scopeMu        sync.RWMutex
	scope          *eligibility.Scope
	marketState    string
	lastDecisions  []model.Decision
	lastTrades     []model.Trade
	lastLLMComment string
	lastSummary    string
	lastFallback   string
	lastRejects    []risk.Rejection
	lastTrace      *model.AITrace
}

// New 创建主循环
func New(cfg config.Config, gw *gateway.Gateway, acct *model.Account, st store.Store) *Loop {
	p := &provider{cfg: cfg, gw: gw, news: news.New()}
	return &Loop{
		cfg: cfg, gw: gw, acct: acct, store: st,
		matcher: matching.New(), decider: ai.NewDecider(),
		monitor: monitor.New(cfg.AI.StopLossPct, cfg.AI.TrailingTakeProfitPct, cfg.AI.TrailingDrawdownPct),
		notify:  notify.New(cfg.Notify), news: p.news, prov: p,
		gate: risk.New(cfg.EffectiveGame()), mode: "manual",
	}
}

// SetEligibilityScope 把用户资格快照下发到 LLM 候选池与风控闸门。
// 所有交易入口（手动、挂单、AI 建议采纳、自动执行）都依赖此唯一闸门。
func (l *Loop) SetEligibilityScope(s *eligibility.Scope) {
	l.scopeMu.Lock()
	l.scope = s
	l.scopeMu.Unlock()
	l.gate.SetEligibilityScope(s)
	l.prov.SetEligibilityScope(s)
}

// EligibilityScope 返回当前用户资格快照。
func (l *Loop) EligibilityScope() *eligibility.Scope {
	l.scopeMu.RLock()
	defer l.scopeMu.RUnlock()
	return l.scope
}

// RefreshPrices 用最新行情刷新持仓现价/市值/盈亏，并返回账户快照。
func (l *Loop) RefreshPrices(qs map[string]model.Stock) *model.Account {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.acct.Positions {
		q, ok := qs[l.acct.Positions[i].Code]
		if !ok {
			continue
		}
		p := &l.acct.Positions[i]
		p.CurrentPrice = q.Price
		p.MarketValue = float64(p.Shares) * q.Price
		p.Profit = p.MarketValue - float64(p.Shares)*p.AvgCost
		p.ProfitPct = 0
		if p.AvgCost > 0 {
			p.ProfitPct = (q.Price - p.AvgCost) / p.AvgCost
		}
	}
	return cloneAccount(l.acct)
}

// AccountCopy 返回账户快照，供后台调度做授权过滤，避免与 Loop 内成交并发读写同一份账户。
func (l *Loop) AccountCopy() *model.Account {
	l.mu.Lock()
	defer l.mu.Unlock()
	return cloneAccount(l.acct)
}

// Account 返回账户
func (l *Loop) Account() *model.Account { return l.acct }

// Config 返回配置
func (l *Loop) Config() config.Config { return l.cfg }

// UID 用户 ID
func (l *Loop) UID() int64 { return l.uid }

// SetUID 绑定用户
func (l *Loop) SetUID(uid int64) { l.uid = uid }

// SetMode 设置决策模式
func (l *Loop) SetMode(mode string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if mode == "manual" || mode == "advise" || mode == "auto" {
		l.mode = mode
	}
}

// Mode 当前决策模式
func (l *Loop) Mode() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.mode
}

// SetConfig 更新配置
func (l *Loop) SetConfig(cfg config.Config) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cfg = cfg
	l.monitor = monitor.New(cfg.AI.StopLossPct, cfg.AI.TrailingTakeProfitPct, cfg.AI.TrailingDrawdownPct)
	l.notify = notify.New(cfg.Notify)
	l.gate = risk.New(cfg.EffectiveGame())
	l.prov.cfg = cfg
	l.prov.news = l.news
	// 全局 LLM 开关必须能作为 kill switch 生效；用户自接模型仅在允许覆盖时保留。
	keepUserLLM := l.userLLM && cfg.LLM.AllowUserOverride
	if !keepUserLLM {
		if cfg.LLM.Enabled && cfg.LLM.APIKey != "" && cfg.LLM.BaseURL != "" && cfg.LLM.ModelDeep != "" {
			budget := llm.NewBudget(cfg.LLM.DailyBudgetUSD)
			l.llm = llm.NewClient(cfg.LLM.Provider, cfg.LLM.BaseURL, cfg.LLM.APIKey, cfg.LLM.ModelDeep, cfg.LLM.TimeoutSec, budget)
			l.llmBudget = budget
			l.llmCfg = cfg.LLM
			l.userLLM = false
		} else {
			l.llm = nil
			l.llmBudget = nil
			l.llmCfg = cfg.LLM
			l.userLLM = false
		}
	}
	if l.llm != nil {
		l.agent = llmagent.New(l.llm, l.prov, cfg, l.search)
	} else {
		l.agent = nil
	}
}

// ConfigureAI 绑定 LLM / 检索 / 风控（由引擎管理器调用）
func (l *Loop) ConfigureAI(cfg config.Config, client *llm.Client, search webinfo.Searcher, mode string, userLLM bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cfg = cfg
	l.llm = client
	l.userLLM = userLLM
	l.llmCfg = cfg.LLM
	l.search = search
	l.gate = risk.New(cfg.EffectiveGame())
	l.prov.cfg = cfg
	l.prov.search = search
	if client != nil {
		// 用户自接模型时，即便全局 LLM 关闭也视为启用（覆盖开关已在 engine.clients 校验）
		l.llmCfg.Enabled = true
		l.agent = llmagent.New(client, l.prov, cfg, search)
	} else {
		l.agent = nil
	}
	if mode != "" {
		l.mode = mode
	}
}

// StrategyName 当前策略名（预设或自定义）
func (l *Loop) StrategyName() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cfg.AI.Strategy != "" {
		return l.cfg.AI.Strategy
	}
	return "custom"
}

// LLMEnabled LLM是否启用
func (l *Loop) LLMEnabled() bool { return l.llm != nil && l.llmCfg.Enabled }

// EvolveEnabled 进化是否启用
func (l *Loop) EvolveEnabled() bool { return l.llmCfg.EvolveEnabled && l.llm != nil }

// LLM 返回LLM客户端
func (l *Loop) LLM() *llm.Client { return l.llm }

// MarketState 返回当前市场状态
func (l *Loop) MarketState() string { return l.marketState }

// LastDecisions 返回最近决策
func (l *Loop) LastDecisions() []model.Decision { return l.lastDecisions }

// LastTrades 返回最近成交
func (l *Loop) LastTrades() []model.Trade { return l.lastTrades }

// LastSummary 最近一次 LLM 市场判断
func (l *Loop) LastSummary() string { return l.lastSummary }

// LastFallback 最近一次降级原因
func (l *Loop) LastFallback() string { return l.lastFallback }

// LastRejects 最近被风控拦截的决策
func (l *Loop) LastRejects() []risk.Rejection { return l.lastRejects }

// LastTrace 最近一次 LLM 调用记录
func (l *Loop) LastTrace() *model.AITrace { return l.lastTrace }

// Preview 生成今日决策（不执行）。
// prior 可选：上一轮盘前分析计划，会作为 LLM 的思考条件，而不是直接照搬执行。
func (l *Loop) Preview(ctx context.Context, prior ...[]model.Decision) ([]model.Decision, string, error) {
	return l.preview(ctx, false, prior...)
}

// PreviewPlan 生成盘前计划（不执行）：计划面向下一交易日，不套用当日 T+1；
// 资金、持仓、权重、涨跌停等约束仍保留，真正执行时由 Execute 再完整校验。
func (l *Loop) PreviewPlan(ctx context.Context, prior ...[]model.Decision) ([]model.Decision, string, error) {
	return l.preview(ctx, true, prior...)
}

func (l *Loop) preview(ctx context.Context, planMode bool, prior ...[]model.Decision) ([]model.Decision, string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var priorPlan []model.Decision
	if len(prior) > 0 {
		priorPlan = prior[0]
	}
	pool := l.cfg.EffectivePool()
	quotes, err := l.gw.GetQuotes(pool)
	if err != nil && len(quotes) == 0 {
		return nil, "", err
	}
	l.matcher.UpdatePrices(l.acct, quotes)
	l.prov.detectMarket()
	stateVal := l.prov.state
	if stateVal == "" {
		stateVal = "sideways"
	}
	l.marketState = stateVal

	l.lastFallback = ""
	l.lastSummary = ""
	l.lastTrace = nil
	l.lastDecisions = nil
	decisions := l.llmDecisions(ctx, quotes, priorPlan, planMode)
	llmActive := l.agent != nil && l.llmCfg.Enabled && l.llmCfg.Priority != "rule_only" && l.mode != "manual"
	if l.lastFallback != "" || !llmActive {
		// 降级/未配置 LLM：规则引擎
		if l.mode != "manual" {
			decisions = l.decider.Generate(l.acct, l.gw, l.cfg, stateVal)
		}
	}
	// 止损/止盈始终由监控器补充（风控性质，不受决策模式影响）
	decisions = append(decisions, l.monitor.Check(l.acct)...)

	var passed []model.Decision
	var rejected []risk.Rejection
	if planMode {
		passed, rejected = l.gate.FilterPlan(l.acct, quotes, decisions)
	} else {
		passed, rejected = l.gate.Filter(l.acct, quotes, decisions, l.boughtToday())
	}
	l.lastRejects = rejected
	l.lastDecisions = passed
	return passed, stateVal, nil
}

// llmDecisions 调用 LLM Agent；失败时返回 nil 并设置降级原因。
// priorPlan 是上一轮盘前分析，作为本轮决策的显式思考条件传给模型。
func (l *Loop) llmDecisions(ctx context.Context, quotes map[string]model.Stock, priorPlan []model.Decision, planMode bool) []model.Decision {
	enabled := l.agent != nil && l.llmCfg.Enabled && l.llmCfg.Priority != "rule_only" && l.mode != "manual"
	if !enabled {
		return nil
	}
	start := time.Now()
	history := l.store.LoadDecisions(10)
	if len(priorPlan) > 0 {
		log.Printf("[LLM] 用户%d 使用盘前计划 %d 条作为本轮决策条件", l.uid, len(priorPlan))
	}
	out, err := l.agent.Run(ctx, llmagent.Input{
		UserID: l.uid, Acct: l.acct, Cfg: l.cfg, Mode: l.mode, PlanMode: planMode, History: history,
		PriorPlan: priorPlan, Scope: l.EligibilityScope(),
	})
	latency := time.Since(start).Milliseconds()
	if err != nil {
		log.Printf("[LLM] 决策失败，降级规则引擎: %v", err)
		l.lastFallback = err.Error()
		l.lastTrace = &model.AITrace{
			UserID: l.uid, Date: time.Now().Format("2006-01-02"), Model: l.llmCfg.ModelDeep,
			Mode: l.mode, LatencyMS: latency, Fallback: err.Error(), Summary: "LLM 失败，已降级规则引擎",
			CreatedAt: time.Now(),
		}
		return nil
	}
	l.lastSummary = out.Summary
	l.lastLLMComment = out.Summary
	l.lastTrace = &model.AITrace{
		UserID: l.uid, Date: time.Now().Format("2006-01-02"), Model: l.llmCfg.ModelDeep,
		Mode: l.mode, Rounds: out.Rounds, ToolCalls: out.ToolCalls,
		OutTokens: out.Usage.CompletionTokens, CostUSD: float64(out.Usage.PromptTokens+out.Usage.CompletionTokens) / 1000 * 0.001,
		LatencyMS: latency, Summary: out.Summary, RawJSON: truncate(out.Raw, 4000), CreatedAt: time.Now(),
	}
	// 持仓股补全名称
	for i := range out.Decisions {
		if out.Decisions[i].Name == "" {
			if q, ok := quotes[out.Decisions[i].Code]; ok {
				out.Decisions[i].Name = q.Name
			}
		}
	}
	return out.Decisions
}

func (l *Loop) boughtToday() map[string]bool {
	today := time.Now().Format("2006-01-02")
	out := map[string]bool{}
	for _, p := range l.acct.Positions {
		if p.BuyDate == today {
			out[p.Code] = true
		}
	}
	return out
}

// CheckDecision 只做风控校验，不执行；供手动下单预览与建议采纳前复核使用。
func (l *Loop) CheckDecision(d model.Decision) (int, string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	quotes, err := l.gw.GetQuotes([]string{d.Code})
	if err != nil && len(quotes) == 0 {
		return 0, "无法获取行情", err
	}
	shares, reason := l.gate.Check(l.acct, quotes, d, l.boughtToday())
	return shares, reason, nil
}

// Execute 执行决策（先卖出后买入，确保现金充足）
func (l *Loop) Execute(ctx context.Context, decisions []model.Decision) ([]model.Trade, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	backup := cloneAccount(l.acct)
	frozenCash, frozenShares := pendingFrozen(l.store.LoadOrders())
	if l.acct.Cash < frozenCash {
		return nil, fmt.Errorf("挂单冻结现金 %.2f 超过账户现金 %.2f，已阻止自动交易", frozenCash, l.acct.Cash)
	}
	for code, fs := range frozenShares {
		if positionShares(l.acct, code) < fs {
			return nil, fmt.Errorf("%s 挂单冻结 %d 股超过持仓，已阻止自动交易", code, fs)
		}
	}
	pool := append([]string(nil), l.cfg.EffectivePool()...)
	for _, p := range l.acct.Positions {
		pool = append(pool, p.Code)
	}
	quotes, _ := l.gw.GetQuotes(pool)
	// 执行前再过一次闸门（防止调用方绕过）
	passed, rejected := l.gate.Filter(l.acct, quotes, decisions, l.boughtToday())
	if len(rejected) > 0 {
		l.lastRejects = rejected
	}
	var trades []model.Trade
	for _, d := range passed {
		if d.Action != "sell" {
			continue
		}
		q, ok := quotes[d.Code]
		if !ok {
			continue
		}
		r := l.matcher.Sell(l.acct, q, d.Shares, d.Reason)
		if r.Success {
			r.Trade.Source = "ai_auto"
			trades = append(trades, r.Trade)
			// 止损卖出成功后打标，避免同一仓位在后续轮次反复触发；部分成交也生效。
			if strings.HasPrefix(d.Reason, "止损") {
				for i := range l.acct.Positions {
					if l.acct.Positions[i].Code == d.Code {
						l.acct.Positions[i].StopLossTriggered = true
					}
				}
			}
		}
	}
	for _, d := range passed {
		if d.Action != "buy" {
			continue
		}
		q, ok := quotes[d.Code]
		if !ok {
			continue
		}
		r := l.matcher.Buy(l.acct, q, d.Shares, d.Reason)
		if r.Success {
			r.Trade.Source = "ai_auto"
			trades = append(trades, r.Trade)
		}
	}
	if l.acct.Cash < frozenCash {
		*l.acct = *backup
		return nil, fmt.Errorf("自动成交将占用挂单冻结资金（冻结 %.2f，成交后现金 %.2f），本轮已回滚", frozenCash, l.acct.Cash)
	}
	for code, fs := range frozenShares {
		if positionShares(l.acct, code) < fs {
			*l.acct = *backup
			return nil, fmt.Errorf("自动成交将占用 %s 挂单冻结股份（冻结 %d 股），本轮已回滚", code, fs)
		}
	}
	l.lastTrades = trades
	l.matcher.UpdatePrices(l.acct, quotes)
	if len(trades) > 0 {
		if err := l.store.CommitTrade(l.acct, trades); err != nil {
			*l.acct = *backup
			return trades, fmt.Errorf("保存成交失败: %w", err)
		}
	} else if err := l.store.SaveAccount(l.acct); err != nil {
		*l.acct = *backup
		return trades, fmt.Errorf("保存账户失败: %w", err)
	}
	return trades, nil
}

// pendingFrozen 汇总待成交挂单占用的现金与按代码冻结的股份。
func pendingFrozen(orders []model.PendingOrder) (float64, map[string]int) {
	cash := 0.0
	shares := map[string]int{}
	for _, o := range orders {
		if o.Status != "pending" {
			continue
		}
		if o.Side == "buy" {
			cash += o.FrozenCash
		} else if o.Side == "sell" {
			shares[o.Code] += o.FrozenShares
		}
	}
	return cash, shares
}

func positionShares(a *model.Account, code string) int {
	for _, p := range a.Positions {
		if p.Code == code {
			return p.Shares
		}
	}
	return 0
}

func cloneAccount(a *model.Account) *model.Account {
	if a == nil {
		return &model.Account{Positions: []model.Position{}}
	}
	out := *a
	out.Positions = append([]model.Position(nil), a.Positions...)
	return &out
}

// GenerateBrief 生成每日简报
func (l *Loop) GenerateBrief() model.DaySummary {
	l.mu.Lock()
	defer l.mu.Unlock()
	days := l.store.RecentDays(2)
	dayProfit := 0.0
	dayProfitPct := 0.0
	if len(days) >= 2 {
		dayProfit = days[len(days)-1].TotalAssets - days[len(days)-2].TotalAssets
		if days[len(days)-2].TotalAssets > 0 {
			dayProfitPct = dayProfit / days[len(days)-2].TotalAssets * 100
		}
	}
	return model.DaySummary{
		Date:         time.Now().Format("2006-01-02"),
		MarketState:  l.marketState,
		TotalAssets:  l.acct.TotalAssets(),
		Cash:         l.acct.Cash,
		Positions:    l.acct.PositionCount(),
		DayProfit:    dayProfit,
		DayProfitPct: dayProfitPct,
		Trades:       l.lastTrades,
		Decisions:    l.lastDecisions,
		AIComment:    fmt.Sprintf("市场状态: %s，持仓%d只，现金%.0f元", l.marketState, l.acct.PositionCount(), l.acct.Cash),
		LLMComment:   l.lastLLMComment,
	}
}

// NotifyBrief 生成并推送简报
func (l *Loop) NotifyBrief(brief model.DaySummary) {
	content := fmt.Sprintf("总资产: %.2f\n现金: %.2f\n持仓: %d只\n日盈亏: %.2f (%.2f%%)\n成交: %d笔",
		brief.TotalAssets, brief.Cash, brief.Positions, brief.DayProfit, brief.DayProfitPct, len(brief.Trades))
	l.NotifySend("AI股灵每日简报", content)
}

// NotifySend 推送并返回各渠道结果
func (l *Loop) NotifySend(title, content string) []notify.ChannelResult {
	return l.notify.SendWithDetail(title, content)
}

// ManualTrade 玩家手动交易
func (l *Loop) ManualTrade(ctx context.Context, code, side string, shares int) (*model.Trade, error) {
	return l.tradeMeta(ctx, code, side, shares, 0, "玩家手动", 0, 0, "manual")
}

// TradeAt 按指定价格成交
func (l *Loop) TradeAt(ctx context.Context, code, side string, shares int, price float64, reason string) (*model.Trade, error) {
	return l.tradeMeta(ctx, code, side, shares, price, reason, 0, 0, "manual")
}

// TradeAtMeta 带决策/挂单来源的成交，用于管理端交易链路对账。
func (l *Loop) TradeAtMeta(ctx context.Context, code, side string, shares int, price float64, reason string, decisionID, orderID int64, source string) (*model.Trade, error) {
	return l.tradeMeta(ctx, code, side, shares, price, reason, decisionID, orderID, source)
}

func (l *Loop) trade(ctx context.Context, code, side string, shares int, price float64, reason string) (*model.Trade, error) {
	return l.tradeMeta(ctx, code, side, shares, price, reason, 0, 0, "manual")
}

func (l *Loop) tradeMeta(ctx context.Context, code, side string, shares int, price float64, reason string, decisionID, orderID int64, source string) (*model.Trade, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	backup := cloneAccount(l.acct)
	quotes, _ := l.gw.GetQuotes([]string{code})
	q, ok := quotes[code]
	if !ok {
		return nil, fmt.Errorf("无法获取 %s 行情", code)
	}
	if price > 0 {
		q.Price = price
	}
	// 风控闸门
	shares, reasonText := l.gate.Check(l.acct, quotes, model.Decision{Code: code, Action: side, Shares: shares, Reason: reason}, l.boughtToday())
	if reasonText != "" {
		return nil, fmt.Errorf("%s", reasonText)
	}
	var r matching.Result
	if side == "buy" {
		r = l.matcher.Buy(l.acct, q, shares, reason)
	} else {
		r = l.matcher.Sell(l.acct, q, shares, reason)
	}
	if !r.Success {
		return nil, fmt.Errorf("%s", r.Reason)
	}
	r.Trade.DecisionID = decisionID
	r.Trade.OrderID = orderID
	r.Trade.Source = source
	l.matcher.UpdatePrices(l.acct, quotes)
	if err := l.store.CommitTrade(l.acct, []model.Trade{r.Trade}); err != nil {
		*l.acct = *backup
		return nil, fmt.Errorf("保存成交失败: %w", err)
	}
	return &r.Trade, nil
}

// GetLastBrief 获取最新简报
func (l *Loop) GetLastBrief() model.DaySummary {
	return l.GenerateBrief()
}

// GetStats 统计指标
func (l *Loop) GetStats() map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	days := l.store.RecentDays(30)
	stats := map[string]any{
		"total_days": len(days), "win_days": 0, "loss_days": 0,
		"max_drawdown": 0.0, "total_return": 0.0, "avg_daily": 0.0,
	}
	if len(days) == 0 {
		return stats
	}
	peak := days[0].TotalAssets
	totalPnl := 0.0
	for _, d := range days {
		if d.DayProfit > 0 {
			stats["win_days"] = stats["win_days"].(int) + 1
		} else if d.DayProfit < 0 {
			stats["loss_days"] = stats["loss_days"].(int) + 1
		}
		totalPnl += d.DayProfit
		if d.TotalAssets > peak {
			peak = d.TotalAssets
		}
		if peak > 0 {
			dd := (peak - d.TotalAssets) / peak
			if dd > stats["max_drawdown"].(float64) {
				stats["max_drawdown"] = dd
			}
		}
	}
	invested := l.acct.InvestedCapital
	if invested > 0 {
		stats["total_return"] = (l.acct.TotalAssets() - invested) / invested
	}
	stats["avg_daily"] = totalPnl / float64(len(days))
	stats["win_rate"] = 0.0
	if stats["win_days"].(int)+stats["loss_days"].(int) > 0 {
		stats["win_rate"] = float64(stats["win_days"].(int)) / float64(stats["win_days"].(int)+stats["loss_days"].(int))
	}
	return stats
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

var _ = strings.TrimSpace
