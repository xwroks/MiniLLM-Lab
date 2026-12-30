package loop

import (
	"context"
	"fmt"
	"log"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/ai"
	"aiguling/pkg/config"
	"aiguling/pkg/dailyreview"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/gateway"
	"aiguling/pkg/llm"
	"aiguling/pkg/llmagent"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/notify"
	"aiguling/pkg/order"
	"aiguling/pkg/regime"
	"aiguling/pkg/risk"
	"aiguling/pkg/sector"
	"aiguling/pkg/shadow"
	"aiguling/pkg/store"
	"aiguling/pkg/strategy"
	"aiguling/pkg/webinfo"
)

// Loop 主循环：分析→决策→闸门→撮合→复盘→简报
type Loop struct {
	mu      sync.Mutex
	cfg     config.Config
	gw      marketGateway
	acct    *model.Account
	store   store.Store
	matcher *matching.Engine
	decider *ai.Decider
	notify  *notify.Service
	news    *news.Service

	llm            *llm.Client
	llmCfg         config.LLMConfig
	llmBudget      *llm.Budget
	platformBudget *llm.Budget
	userLLM        bool          // 当前 client 是否来自用户自接模型
	llmSelectedID  string        // 用户模型选择：""=平台默认 / self / 平台模型 id
	llmModelID     string        // 当前实际使用的模型 id（self 或平台模型 id）
	llmModelName   string        // 当前实际使用的模型展示名（写决策轨迹/日志）
	llmUser        model.UserLLM // 用户模型配置快照（用于平台配置热更新时回退自接模型）
	agent          *llmagent.Agent
	gate           *risk.Gate
	prov           *provider
	search         webinfo.Searcher

	mode           string // advise / auto
	riskMode       string // aggressive / balanced / conservative（风险风格）
	uid            int64
	strategyID     string
	expID          string     // 当前执行择价 A/B 实验 ID（空=关闭）
	expVariant     string     // limit=实验组（限价低吸）/ market=对照组（市价基准）
	expBucket      int        // 稳定分桶 0-99
	decideMu       sync.Mutex // 串行化“拉数据+LLM复核”，不阻塞盘中快速退出
	industry       func(string) string
	scopeMu        sync.RWMutex
	scope          *eligibility.Scope
	marketState    string
	lastRegime     regime.Snapshot
	lastDecisions  []model.Decision
	lastPassed     []model.Decision
	lastTrades     []model.Trade
	lastLLMComment string
	lastSummary    string
	lastFallback   string
	lastRejects    []risk.Rejection
	candidates     []strategy.Candidate
	funnel         strategy.FunnelStats
	holdings       []strategy.Holding
	lastTrace      *model.AITrace
	traceID        string
	llmFailStreak  int
	llmCooldown    time.Time

	orders OrderGateway
	shadow *shadow.Service
	// shadowEval 记录当日已跑过的影子挑战策略，避免同一策略每轮重复计算。
	shadowEval map[string]bool

	peakOf    func() float64        // 权益峰值（回撤熔断）
	stopOf    func(string) float64  // 按代码的止损距离（ATR 口径）
	haltOf    func() string         // 人工熔断原因（非空即禁止新开仓）
	mandateOf func() *model.Mandate // AI 自主授权提供者：策略 sizing 与授权上限保持一致
}

// OrderGateway 是 AI/风控退出共用的订单网关（由 pkg/order 实现）。
type OrderGateway interface {
	Place(ctx context.Context, req order.PlaceRequest) (*model.Order, error)
}

// newTraceID 生成本轮可贯穿「决策→订单→成交→日志」的链路标识。
func newTraceID(uid int64) string {
	return fmt.Sprintf("T%d-%s", uid, time.Now().Format("20060102-150405.000000"))
}

// TraceID 返回最近一轮的链路标识（供决策流水复用）。
func (l *Loop) TraceID() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.traceID
}

// SetOrderGateway 注入统一订单网关；为空时回退旧撮合路径。
func (l *Loop) SetOrderGateway(gw OrderGateway) {
	l.mu.Lock()
	l.orders = gw
	l.mu.Unlock()
}

// AccountLock 暴露账户引擎锁，供订单撮合 Worker 与引擎执行统一串行化账户读写。
// 调用方必须遵守与引擎一致的加锁顺序：先账户锁，再订单服务全局锁。
func (l *Loop) AccountLock() *sync.Mutex { return &l.mu }

// SetRiskMode 设置用户风险风格（风险模式/平衡模式/稳重模式），并同步到候选池过滤。
func (l *Loop) SetRiskMode(mode string) {
	m := config.NormalizeRiskLevel(mode)
	l.mu.Lock()
	l.riskMode = m
	l.mu.Unlock()
	l.prov.SetRiskMode(m)
}

// SetMandateProvider 注入 AI 自主授权读取函数，使策略单票/总仓上限、持仓只数与授权保持一致。
func (l *Loop) SetMandateProvider(fn func() *model.Mandate) {
	l.mu.Lock()
	l.mandateOf = fn
	l.mu.Unlock()
}

// currentMandate 读取当前 AI 自主授权（调用方不得持有 l.mu；provider 可能访问数据库）。
func (l *Loop) currentMandate() *model.Mandate {
	l.mu.Lock()
	fn := l.mandateOf
	l.mu.Unlock()
	if fn == nil {
		return nil
	}
	return fn()
}

var (
	reSummarySingle18 = regexp.MustCompile(`(单[票只股][^，。；;\n]{0,12}?)18%`)
	reSummaryTotal65  = regexp.MustCompile(`(总仓位?[^，。；;\n]{0,12}?)65%`)
)

// alignSummaryWithMandate 把 LLM 摘要中可能沿用的旧授权口径（单票18%/总仓65%）校正为当前授权值。
// 仅在授权值确实不同于旧值且摘要出现对应表述时替换，避免误伤其他百分比。
func alignSummaryWithMandate(s string, m *model.Mandate) string {
	if m == nil || strings.TrimSpace(s) == "" {
		return s
	}
	out := s
	if m.MaxSingleWeight > 0 && math.Abs(m.MaxSingleWeight-0.18) > 0.001 {
		out = reSummarySingle18.ReplaceAllString(out, fmt.Sprintf("${1}%.0f%%", m.MaxSingleWeight*100))
	}
	if m.MaxTotalWeight > 0 && math.Abs(m.MaxTotalWeight-0.65) > 0.001 {
		out = reSummaryTotal65.ReplaceAllString(out, fmt.Sprintf("${1}%.0f%%", m.MaxTotalWeight*100))
	}
	return out
}

// RiskMode 返回当前风险风格；空值按平衡模式处理。
func (l *Loop) RiskMode() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.riskMode == "" {
		return config.RiskModeBalanced
	}
	return l.riskMode
}

// SetRiskInfoProvider 注入全市场快照的风险画像（PE/总市值），供稳重模式进一步过滤。
func (l *Loop) SetRiskInfoProvider(fn func(string) model.RiskInfo) {
	l.prov.SetRiskInfoProvider(fn)
}

// SetFlowProvider 注入全市场快照的个股主力资金净占比（%），供策略资金流因子使用。
func (l *Loop) SetFlowProvider(fn func(string) (float64, bool)) {
	l.prov.SetFlowProvider(fn)
}

// SetScoreProvider 注入全市场快照的中线趋势评分与投机热度，供策略扩展因子使用。
func (l *Loop) SetScoreProvider(fn func(string) (longScore, specScore float64, ok bool)) {
	l.prov.SetScoreProvider(fn)
}

// SetShadow 注入影子组合服务；后续 AI 决策会同步写入默认策略的影子组合。
func (l *Loop) SetShadow(s *shadow.Service) {
	l.mu.Lock()
	l.shadow = s
	l.mu.Unlock()
}

// New 创建主循环
func New(cfg config.Config, gw *gateway.Gateway, acct *model.Account, st store.Store) *Loop {
	// 保持 nil 语义：未注入行情网关时接口字段也为 nil，避免 typed-nil 误判为可用。
	var data marketGateway
	if gw != nil {
		data = gw
	}
	p := &provider{cfg: cfg, gw: data, news: news.New()}
	return &Loop{
		cfg: cfg, gw: data, acct: acct, store: st,
		matcher: matching.NewWithConfig(matchingParams(cfg)), decider: ai.NewDecider(),
		notify: notify.New(cfg.Notify), news: p.news, prov: p,
		gate: newGate(cfg), mode: "advise",
		strategyID: strategy.ResolvePlugin(cfg.AI.Strategy).ID(),
	}
}

// SetEquityPeakProvider 注入权益峰值函数，使回撤熔断覆盖 AI 自主决策（与订单网关同口径）。
func (l *Loop) SetEquityPeakProvider(fn func() float64) {
	l.mu.Lock()
	l.peakOf = fn
	gate := l.gate
	l.mu.Unlock()
	if gate != nil {
		gate.SetEquityPeakProvider(fn)
	}
}

// SetStopDistanceProvider 注入按代码的止损距离，使 6R 在险与 ATR 止损同口径。
func (l *Loop) SetStopDistanceProvider(fn func(string) float64) {
	l.mu.Lock()
	l.stopOf = fn
	gate := l.gate
	l.mu.Unlock()
	if gate != nil {
		gate.SetStopDistanceProvider(fn)
	}
}

// SetHaltProvider 注入人工熔断开关，AI 与手工路径共用同一闸门。
func (l *Loop) SetHaltProvider(fn func() string) {
	l.mu.Lock()
	l.haltOf = fn
	gate := l.gate
	l.mu.Unlock()
	if gate != nil {
		gate.SetHaltProvider(fn)
	}
}

// applyGateProviders 在闸门重建后重新挂上外部注入的提供者（调用方须持有 l.mu）。
func (l *Loop) applyGateProviders(g *risk.Gate) {
	if g == nil {
		return
	}
	if l.peakOf != nil {
		g.SetEquityPeakProvider(l.peakOf)
	}
	if l.stopOf != nil {
		g.SetStopDistanceProvider(l.stopOf)
	}
	if l.haltOf != nil {
		g.SetHaltProvider(l.haltOf)
	}
}

// SetEligibilityScope 把用户资格快照下发到 LLM 候选池与风控闸门。
// 所有交易入口（AI 建议采纳、自动执行）都依赖此唯一闸门。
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

// SetUniverseProvider 设置动态候选池；返回为空时 provider 自动回退核心池。
func (l *Loop) SetUniverseProvider(fn func() []string) {
	l.prov.SetUniverseProvider(fn)
}

// SetIndustryProvider 注入行业映射（来自全市场快照）；缺失时回退内置分类。
func (l *Loop) SetIndustryProvider(fn func(string) string) {
	l.mu.Lock()
	l.industry = fn
	l.mu.Unlock()
}

// LLMClient 返回当前用户可用的 LLM 客户端（可能来自全局配置或用户自接模型）。
func (l *Loop) LLMClient() *llm.Client {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.llm
}

// UserLLM 返回当前客户端是否来自用户自接模型。
func (l *Loop) UserLLM() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.userLLM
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
	if mode == "advise" || mode == "auto" {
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
	l.strategyID = strategy.ResolvePlugin(cfg.AI.Strategy).ID()
	l.matcher = matching.NewWithConfig(matchingParams(cfg))
	l.notify = notify.New(cfg.Notify)
	l.gate = newGate(cfg)
	l.applyGateProviders(l.gate)
	l.prov.cfg = cfg
	l.prov.news = l.news
	// 全局 LLM 开关必须能作为 kill switch 生效；用户自接模型仅在允许覆盖时保留。
	keepUserLLM := l.userLLM && cfg.LLM.AllowUserOverride
	if keepUserLLM {
		// 用户自接模型：保留用户 client（用户端点/密钥/模型不跟随全局），但全局 LLM 运行参数
		// （优先级/模型名称展示/重试/熔断/超时等）热更新必须生效；平台 llm.enabled=false
		// 不得误杀用户模型（Enabled 固定 true），仅 allow_user_override=false 才走平台解析分支。
		l.llmCfg = cfg.LLM
		if l.llm != nil {
			l.llmCfg.Enabled = true
			l.llm = syncLLMClientTimeout(l.llm, cfg.LLM.TimeoutSec)
			l.llmBudget = l.llm.Budget()
			l.llmModelID = config.LLMSelectionSelf
			if l.llmModelName == "" {
				l.llmModelName = l.llm.Model
			}
		}
	} else {
		// 平台模型按用户选择偏好重新解析：模型目录/默认模型/独立预算/超时均热更新；
		// 若选中的平台模型被禁用或删除，ResolveLLM 会回退平台默认模型或规则引擎。
		ul := l.llmUser
		ul.SelectedModelID = l.llmSelectedID
		res := ResolveLLM(cfg, ul, l.platformBudget)
		l.llm = res.Client
		l.llmCfg = cfg.LLM
		l.userLLM = false
		l.llmModelID = res.ModelID
		l.llmModelName = res.ModelName
		if res.Client != nil {
			l.llmBudget = res.Client.Budget()
		} else {
			l.llmBudget = nil
		}
	}
	if l.llm != nil {
		l.agent = llmagent.New(l.llm, l.prov, cfg, l.search)
	} else {
		l.agent = nil
	}
}

// SetPlatformBudget 注入平台模型共享的日预算；由引擎管理器在创建/热更新时调用。
func (l *Loop) SetPlatformBudget(b *llm.Budget) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.platformBudget = b
}

// SetUserLLM 保存用户模型配置快照，供全局配置热更新时解析平台/自接回退。
func (l *Loop) SetUserLLM(ul model.UserLLM) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.llmUser = ul
}

// ConfigureLLM 绑定解析后的模型/检索/风控（由引擎管理器调用，含多模型选择信息）。
func (l *Loop) ConfigureLLM(cfg config.Config, res LLMResolution, mode string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	client := res.Client
	if client != nil {
		client = syncLLMClientTimeout(client, cfg.LLM.TimeoutSec)
	}
	modelID, modelName := res.ModelID, res.ModelName
	if client != nil {
		if modelID == "" {
			if res.FromUser {
				modelID = config.LLMSelectionSelf
			}
		}
		if modelName == "" {
			modelName = client.Model
		}
	}
	l.configureAILocked(cfg, client, res.Search, mode, res.FromUser, res.Selected, modelID, modelName, res.Source)
}

// ConfigureAI 绑定 LLM / 检索 / 风控（兼容单模型调用方与测试）。
func (l *Loop) ConfigureAI(cfg config.Config, client *llm.Client, search webinfo.Searcher, mode string, userLLM bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var modelID, modelName string
	if client != nil {
		client = syncLLMClientTimeout(client, cfg.LLM.TimeoutSec)
		modelName = client.Model
		if userLLM {
			modelID = config.LLMSelectionSelf
		}
	}
	l.configureAILocked(cfg, client, search, mode, userLLM, l.llmSelectedID, modelID, modelName, "")
}

func (l *Loop) configureAILocked(cfg config.Config, client *llm.Client, search webinfo.Searcher, mode string, userLLM bool, selected, modelID, modelName, source string) {
	l.cfg = cfg
	l.llm = client
	l.userLLM = userLLM
	l.llmCfg = cfg.LLM
	l.llmSelectedID = selected
	l.llmModelID = modelID
	l.llmModelName = modelName
	l.search = search
	l.gate = newGate(cfg)
	l.applyGateProviders(l.gate)
	l.prov.cfg = cfg
	l.prov.search = search
	if client != nil {
		if userLLM {
			// 用户自接模型时，即便平台 llm.enabled 关闭也视为启用（覆盖开关已在 ResolveLLM 校验）。
			l.llmCfg.Enabled = true
		} else {
			l.llmCfg.Enabled = cfg.LLM.Enabled
		}
		l.llmBudget = client.Budget()
		l.agent = llmagent.New(client, l.prov, cfg, search)
	} else {
		l.llmBudget = nil
		l.agent = nil
	}
	if mode != "" {
		l.mode = mode
	}
	_ = source
}

// llmTimeoutOf 直接使用配置页保存的超时秒数；0 表示不额外限制。
func llmTimeoutOf(timeoutSec int) time.Duration {
	if timeoutSec < 0 {
		timeoutSec = 0
	}
	return time.Duration(timeoutSec) * time.Second
}

// syncLLMClientTimeout 在全局 llm.timeout_sec 热更新后同步现有 client 超时；
// 保留 provider/baseURL/apiKey/model/SessionID 与预算指针，不改变用户自接模型身份。
func syncLLMClientTimeout(c *llm.Client, timeoutSec int) *llm.Client {
	if c == nil || c.Timeout == llmTimeoutOf(timeoutSec) {
		return c
	}
	return cloneLLMClientWithTimeout(c, timeoutSec)
}

// StrategyName 当前策略名（预设或自定义）
func (l *Loop) StrategyName() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.strategyID != "" {
		return l.strategyID
	}
	return strategy.ResolvePlugin(l.cfg.AI.Strategy).ID()
}

// activeStrategyID 读取当前策略 ID；调用方通常已持有 l.mu。
func (l *Loop) activeStrategyID() string {
	if l.strategyID != "" {
		return l.strategyID
	}
	return strategy.DefaultPluginID
}

// LLMEnabled LLM是否启用
func (l *Loop) LLMEnabled() bool { return l.llm != nil && l.llmCfg.Enabled }

// EvolveEnabled 进化是否启用
func (l *Loop) EvolveEnabled() bool { return l.llmCfg.EvolveEnabled && l.llm != nil }

// LLM 返回LLM客户端
func (l *Loop) LLM() *llm.Client { return l.llm }

// MarketState 返回当前市场状态
func (l *Loop) MarketState() string { return l.marketState }

// RegimeSnapshot 返回统一行情判定快照（供 UI/审计展示驱动因子）。
func (l *Loop) RegimeSnapshot() regime.Snapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lastRegime
}

// LastDecisions 返回最近决策
func (l *Loop) LastDecisions() []model.Decision { return l.lastDecisions }

// LastCandidates 返回最近一轮的候选评分（含未入选的），供证据链评估打分模型是否有效。
func (l *Loop) LastCandidates() []strategy.Candidate { return l.candidates }

// LastFunnel 返回最近一轮候选漏斗各环节计数，供证据链证明全市场覆盖。
func (l *Loop) LastFunnel() strategy.FunnelStats { return l.funnel }

// LastHoldings 返回最近一轮策略给出的持仓明细（含真实止损/目标位）。
func (l *Loop) LastHoldings() []strategy.Holding {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]strategy.Holding(nil), l.holdings...)
}

// Bars 返回标的日线，供只读分析使用。
func (l *Loop) Bars(code string, n int) []model.Bar { return l.prov.Bars(code, n) }

// SectorOf 返回股票所属行业，供交互页只读工具查询。
func (l *Loop) SectorOf(code string) string { return l.prov.SectorOf(code) }

// LastTrades 返回最近成交
func (l *Loop) LastTrades() []model.Trade { return l.lastTrades }

// LastSummary 最近一次 LLM 市场判断
func (l *Loop) LastSummary() string { return l.lastSummary }

// LastFallback 最近一次降级原因
func (l *Loop) LastFallback() string { return l.lastFallback }

// LastRejects 最近被风控拦截的决策
func (l *Loop) LastRejects() []risk.Rejection { return l.lastRejects }

// LastPassed 最近一次 Execute 通过闸门的决策（供快速退出等非主轮路径留痕）。
func (l *Loop) LastPassed() []model.Decision { return l.lastPassed }

// LastTrace 最近一次 LLM 调用记录
func (l *Loop) LastTrace() *model.AITrace { return l.lastTrace }

// Preview 生成今日决策（不执行）。
// prior 可选：上一轮盘前分析计划，会作为 LLM 的思考条件，而不是直接照搬执行。
func (l *Loop) Preview(ctx context.Context, prior ...[]model.Decision) ([]model.Decision, string, error) {
	return l.preview(ctx, false, prior...)
}

// PreviewPlan 生成非交易时段的下一交易日参考分析（不执行）：输出买入观察与持仓卖出关注及任务参考条件；
// 不套用当日 T+1，资金、持仓、权重、涨跌停等约束仍保留；下一交易日开盘后由 Preview 重新结合最新行情分析决策。
func (l *Loop) PreviewPlan(ctx context.Context, prior ...[]model.Decision) ([]model.Decision, string, error) {
	return l.preview(ctx, true, prior...)
}

func (l *Loop) preview(ctx context.Context, planMode bool, prior ...[]model.Decision) ([]model.Decision, string, error) {
	// 只串行化决策构建与 LLM 复核；不持有账户锁，避免阻塞盘中快速退出。
	l.decideMu.Lock()
	defer l.decideMu.Unlock()
	var priorPlan []model.Decision
	if len(prior) > 0 {
		priorPlan = prior[0]
	}
	l.mu.Lock()
	pool := append([]string(nil), l.cfg.EffectivePool()...)
	for _, p := range l.acct.Positions {
		pool = append(pool, p.Code)
	}
	l.mu.Unlock()
	quotes, err := l.gw.GetQuotes(pool)
	if err != nil && len(quotes) == 0 {
		return nil, "", err
	}

	l.mu.Lock()
	pricesChanged := false
	for i := range l.acct.Positions {
		if q, ok := quotes[l.acct.Positions[i].Code]; ok && q.Price > 0 && math.Abs(q.Price-l.acct.Positions[i].CurrentPrice) > 0.0001 {
			pricesChanged = true
			break
		}
	}
	l.matcher.UpdatePrices(l.acct, quotes)
	if pricesChanged {
		if err := l.store.SaveAccount(l.acct); err != nil {
			log.Printf("[账户缓存] 用户%d 预览刷新现价落库失败: %v", l.uid, err)
		}
	}
	acct := cloneAccount(l.acct)
	l.lastFallback = ""
	l.lastSummary = ""
	l.lastLLMComment = ""
	l.lastTrace = nil
	l.lastDecisions = nil
	l.mu.Unlock()

	// 1) 确定性策略内核：市场状态、候选评分、风险预算仓位、退出阶梯。
	// 市场状态由 buildPlan 基于完整报价集（候选池+持仓+核心池）唯一判定；Preview 返回的
	// state 与策略实际使用的 plan.Regime 同源（legacy 三态），不再预先用核心池单独判定。
	plan := l.buildPlan(acct, quotes, true, true)
	stateVal := "sideways"
	if plan != nil {
		stateVal = legacyRegime(plan.Regime)
	}
	decisions := plan.Decisions()
	draftDecisions := append([]model.Decision(nil), decisions...)
	// 执行择价 A/B 实验：同一用户稳定分组，随决策携带到订单 risk_json 快照，供事后质量对比。
	l.mu.Lock()
	expID, expVariant, expBucket := l.expID, l.expVariant, l.expBucket
	l.mu.Unlock()
	if expID != "" && expVariant != "" {
		for i := range decisions {
			decisions[i].ExperimentID = expID
			decisions[i].Variant = expVariant
			decisions[i].Bucket = expBucket
		}
	}
	strategySummary := planSummary(plan)
	l.mu.Lock()
	l.candidates = append([]strategy.Candidate(nil), plan.Candidates...)
	l.funnel = plan.Funnel
	l.holdings = append([]strategy.Holding(nil), plan.Holdings...)
	l.mu.Unlock()

	// 2) LLM 复核量化草案，并在无草案买入且空仓时从观察候选中自主提名最多 1 只小仓试探。
	brief := plan.Brief()
	if !planMode {
		brief += plan.WatchBrief()
	}
	review, portfolioNote := l.llmDecisions(ctx, acct, quotes, priorPlan, planMode, brief, plan.Params.ReviewRulesText())
	l.mu.Lock()
	llmCfg := l.cfg.LLM
	l.mu.Unlock()
	var reviewRejects []model.ReviewRejection
	decisions, reviewRejects = mergeStrategyReviewAudit(acct, decisions, review, reviewLimitsFromConfig(llmCfg), portfolioNote)
	var preopenAIRefs []model.Decision
	if !planMode {
		var aiProposals []model.Decision
		aiProposals, reviewRejects = appendAIBuyProposals(acct, draftDecisions, decisions, review, plan, quotes, reviewRejects)
		decisions = append(decisions, aiProposals...)
	}
	if planMode {
		decisions = enrichPreopenReferences(decisions, review)
		// 盘前参考计划允许 AI 从量化候选中提名下一交易日买入观察；
		// 仅作参考展示，不进入实际执行，因此不占用资金/持仓额度，在闸门后直接合并展示。
		preopenAIRefs, reviewRejects = appendPreopenBuyReferences(acct, decisions, review, plan, quotes, reviewRejects)
	}
	l.mu.Lock()
	if l.lastTrace != nil && len(reviewRejects) > 0 {
		l.lastTrace.ReviewRejects = reviewRejects
	}
	if l.lastSummary == "" {
		l.lastSummary = strategySummary
	}
	lastDecisions := decisions
	if len(preopenAIRefs) > 0 {
		lastDecisions = make([]model.Decision, 0, len(decisions)+len(preopenAIRefs))
		lastDecisions = append(lastDecisions, decisions...)
		lastDecisions = append(lastDecisions, preopenAIRefs...)
	}
	l.lastDecisions = lastDecisions // 供 UI 在闸门前展示本轮草案
	l.mu.Unlock()

	// 3) 统一风控闸门（真正执行时 Execute 会再次校验）。
	l.mu.Lock()
	defer l.mu.Unlock()
	var passed []model.Decision
	var rejected []risk.Rejection
	if planMode {
		passed, rejected = l.gate.FilterPlan(l.acct, quotes, decisions)
		if len(preopenAIRefs) > 0 {
			passed = append(passed, preopenAIRefs...)
		}
		passed = orderPreopenReferences(passed)
	} else {
		passed, rejected = l.gate.Filter(l.acct, quotes, decisions, l.boughtToday())
	}
	// 稳重模式：即使 LLM 复核新增了买入，也必须通过稳定模式标的过滤；卖出不受影响。
	passed, stableRejected := l.filterStableBuys(quotes, passed)
	rejected = append(rejected, stableRejected...)
	l.lastRejects = rejected
	l.lastDecisions = passed
	// 影子组合跟随 AI 本轮“通过风控的草案”更新；即使玩家选择仅建议、不真实下单，也能观察策略表现。
	// 非交易时段 planMode 只生成下一交易日参考，不写入当日影子记录。
	if !planMode {
		l.runShadow(passed, quotes)
	}
	return passed, stateVal, nil
}

// buildPlan 拉取候选池与持仓日线，运行确定性策略内核。调用方不得持有 l.mu。
// ensureUniverseQuotes=true 时补齐候选池行情：调用方通常只传核心池+持仓的 quotes，
// 若不补齐，扩展后的候选池只有 K 线没有行情，评分会被静默跳过。
// withCandidates=false 时只算持仓退出，不拉全候选池 K 线，供盘中快速退出使用。
func (l *Loop) buildPlan(acct *model.Account, quotes map[string]model.Stock, ensureUniverseQuotes, withCandidates bool) *strategy.Plan {
	l.mu.Lock()
	cfg := l.cfg
	riskMode := l.riskMode
	industry := l.industry
	shadowSvc := l.shadow
	mandateFn := l.mandateOf
	l.mu.Unlock()

	codes := make([]string, 0, 16)
	if withCandidates {
		codes = append(codes, l.prov.Universe()...)
	}
	for _, p := range acct.Positions {
		codes = append(codes, p.Code)
	}
	seen := map[string]bool{}
	unique := make([]string, 0, len(codes))
	for _, c := range codes {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		unique = append(unique, c)
	}
	scanStart := time.Now()
	bars := make(map[string][]model.Bar, len(unique))
	if len(unique) < 200 {
		for _, c := range unique {
			if b := l.prov.Bars(c, 120); len(b) > 0 {
				bars[c] = b
			}
		}
	} else {
		// 全市场选池展开后逐票 K 线改为小并发抓取；gateway 已按标的分锁，不同代码互不阻塞。
		const barWorkers = 4
		jobs := make(chan string)
		var mu sync.Mutex
		var wg sync.WaitGroup
		for w := 0; w < barWorkers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for c := range jobs {
					if b := l.prov.Bars(c, 120); len(b) > 0 {
						mu.Lock()
						bars[c] = b
						mu.Unlock()
					}
				}
			}()
		}
		for _, c := range unique {
			jobs <- c
		}
		close(jobs)
		wg.Wait()
	}
	if ensureUniverseQuotes {
		missing := make([]string, 0, len(bars))
		for c := range bars {
			if _, ok := quotes[c]; !ok {
				missing = append(missing, c)
			}
		}
		if len(missing) > 0 {
			if qs, err := l.gw.GetQuotes(missing); err == nil {
				for k, v := range qs {
					quotes[k] = v
				}
			}
		}
	}
	sectors := map[string]string{}
	for _, c := range codes {
		if industry != nil {
			if s := strings.TrimSpace(industry(c)); s != "" {
				sectors[c] = s
				continue
			}
		}
		s := l.prov.SectorOf(c)
		if s == "" || s == "综合" || s == "其他" {
			// 行业快照缺失时不要把大量标的强行归入同一行业，否则行业集中度会误杀买入。
			s = "未分类:" + c
		}
		sectors[c] = s
	}
	indexBars := l.prov.Bars(cfg.Market.IndexCode, 120)
	snap := regime.Detect(indexBars, strategy.Breadth(quotes))
	strategyID := strategy.Route(cfg.AI.Strategy, snap)
	if strings.EqualFold(strings.TrimSpace(cfg.AI.Strategy), "auto") && shadowSvc != nil {
		strategyID = shadowSvc.RecommendStrategyFor(l.uid, cfg.AI.Strategy, snap)
	}
	pluginID := strategy.ResolvePlugin(strategyID).ID()
	// 执行择价 A/B：实验组保留限价低吸，对照组按原市价路径执行；分组由 uid+实验ID 稳定哈希决定。
	expID := strings.TrimSpace(cfg.AI.ExecExperiment)
	expVariant, expBucket := experimentVariant(l.uid, expID, cfg.AI.ExecExperimentPct)
	sc := strategyConfigFor(cfg, riskMode, strategyID, expVariant)
	// 策略 sizing 与 AI 自主授权同源：单票上限/最大持仓只数不得超过授权，避免“策略按18%、授权按15%”脱节。
	if mandateFn != nil {
		if m := mandateFn(); m != nil {
			if m.MaxSingleWeight > 0 && m.MaxSingleWeight < sc.MaxSingleWeight {
				sc.MaxSingleWeight = m.MaxSingleWeight
			}
			if m.MaxPositions > 0 && m.MaxPositions < sc.MaxPositions {
				sc.MaxPositions = m.MaxPositions
			}
			if m.MaxTotalWeight > 0 {
				sc.MaxTotalWeight = m.MaxTotalWeight
			}
		}
	}
	// regime 真正接入策略风险预算：空头允许小仓试探（0.65×），震荡 0.90×，强势维持基准。
	applyRegimeRiskScale(&sc, string(snap.State))
	planStart := time.Now()
	var plan *strategy.Plan
	var sig *strategy.Signals
	now := planStart
	if withCandidates {
		if sc.NewsWeight > 0 || sc.FlowWeight > 0 || sc.LongScoreWeight > 0 || sc.SpecWeight > 0 {
			sig = l.marketSignals(codes)
		}
		plan = strategy.AnalyzeSignalsAt(acct, quotes, bars, indexBars, sectors, sc, sig, now)
	} else {
		plan = strategy.AnalyzeExitsAt(acct, quotes, bars, indexBars, sectors, sc, now)
	}
	trace := newTraceID(l.uid)
	if plan != nil {
		plan.TraceID = trace
	}
	l.mu.Lock()
	l.traceID = trace
	l.strategyID = pluginID
	l.expID, l.expVariant, l.expBucket = expID, expVariant, expBucket
	if plan != nil {
		legacy := legacyRegime(plan.Regime)
		l.marketState = legacy
		l.prov.state = legacy
		l.lastRegime = snap
	}
	// 指数点位与 plan.Regime 使用同一份 indexBars，供 provider.MarketSnapshot/UI 展示。
	if cfg.Market.Enabled && len(indexBars) > 0 {
		l.prov.index = indexBars[len(indexBars)-1].Close
	}
	l.mu.Unlock()
	if plan != nil && withCandidates {
		// 自进化闭环：auto 模式下让行情优先的候选策略也在自己的影子组合中独立演化，
		// 为 RecommendStrategyFor 提供可比的超额收益样本（每个策略每日最多运行一次）。
		if shadowSvc != nil && strings.EqualFold(strings.TrimSpace(cfg.AI.Strategy), "auto") {
			l.runShadowChallengers(shadowSvc, acct, quotes, bars, indexBars, sectors, cfg, riskMode, snap, pluginID, sig, plan.Equity)
		}
		log.Printf("[策略] 用户%d 插件=%s 行情=%s 池=%d 有K线=%d 评分候选=%d 动作=%d",
			l.uid, pluginID, legacyRegime(plan.Regime), len(seen), len(bars), len(plan.Candidates), len(plan.Actions))
	}
	if withCandidates {
		invalidQuotes := 0
		for _, c := range unique {
			if q, ok := quotes[c]; !ok || q.Price <= 0 {
				invalidQuotes++
			}
		}
		cands, acts := 0, 0
		if plan != nil {
			cands, acts = len(plan.Candidates), len(plan.Actions)
		}
		log.Printf("[扫描耗时] 用户%d 池=%d 有K线=%d K线缺失=%d 报价异常=%d K线耗时=%s 策略耗时=%s 候选=%d 动作=%d",
			l.uid, len(unique), len(bars), len(unique)-len(bars), invalidQuotes,
			planStart.Sub(scanStart).Round(time.Millisecond), time.Since(planStart).Round(time.Millisecond), cands, acts)
	}
	return plan
}

// applyRegimeRiskScale 按行情状态缩放策略风险预算：不再把 bear 一刀切禁买，而是
// 允许受控试探仓（配合 bearDip 4/6 打分）参与超跌修复；sideways 小幅收缩，bull 保持满额。
func applyRegimeRiskScale(sc *strategy.Config, state string) {
	if sc == nil {
		return
	}
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "bear":
		sc.RiskPerTradePct *= 0.65
		sc.MaxSingleWeight *= 0.75
		sc.MaxPortfolioHeat *= 0.70
	case "neutral", "sideways":
		sc.RiskPerTradePct *= 0.90
		sc.MaxSingleWeight *= 0.95
	}
}

// strategyConfigFor 统一生成指定策略插件/风控模式/执行实验下的最终策略配置。
func strategyConfigFor(cfg config.Config, riskMode, strategyID, expVariant string) strategy.Config {
	plugin := strategy.ResolvePlugin(strategyID)
	sc := plugin.Apply(strategyParams(cfg))
	// 执行择价 A/B：实验组保留限价低吸，对照组按原市价路径执行。
	if expVariant == "market" {
		sc.LimitEntry = false
	}
	// 配置权威 A：管理员显式改过的 ai.*（与默认值不同）在插件之后覆盖插件硬编码基线。
	applyExplicitAIParams(&sc, cfg)
	scale := cfg.AI.RiskScale
	if scale <= 0 {
		scale = 1
	}
	sc.RiskPerTradePct *= scale
	sc.MaxSingleWeight *= scale
	sc.MaxPortfolioHeat *= scale
	if sc.RiskPerTradePct > 0.02 {
		sc.RiskPerTradePct = 0.02
	}
	if sc.MaxSingleWeight > 0.22 {
		sc.MaxSingleWeight = 0.22
	}
	if sc.MaxPortfolioHeat > 0.10 {
		sc.MaxPortfolioHeat = 0.10
	}
	applyRiskModeStrategy(&sc, riskMode)
	return sc
}

// runShadowChallengers 让 auto 模式下的候选策略基于各自影子持仓生成决策并推进影子组合；
// 失败只记日志，不影响主策略交易。
func (l *Loop) runShadowChallengers(svc *shadow.Service, acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg config.Config, riskMode string, snap regime.Snapshot, activeID string, sig *strategy.Signals, equity float64) {
	if svc == nil || acct == nil {
		return
	}
	list := strategy.PreferredPlugins(snap.State)
	if len(list) > 3 {
		list = list[:3]
	}
	day := time.Now().Format("2006-01-02")
	for _, id := range list {
		id = strategy.ResolvePlugin(id).ID()
		if id == activeID {
			continue
		}
		key := day + "|" + id
		l.mu.Lock()
		if l.shadowEval == nil {
			l.shadowEval = map[string]bool{}
		}
		if l.shadowEval[key] {
			l.mu.Unlock()
			continue
		}
		l.shadowEval[key] = true
		l.mu.Unlock()
		sacct, err := svc.AccountFor(l.uid, id, equity)
		if err != nil {
			log.Printf("[shadow] 用户%d 候选策略%s 账户加载失败: %v", l.uid, id, err)
			continue
		}
		csc := strategyConfigFor(cfg, riskMode, id, "")
		p := strategy.AnalyzeSignalsAt(sacct, quotes, bars, indexBars, sectors, csc, sig, time.Now())
		if p == nil {
			continue
		}
		if err := svc.Run(l.uid, id, p.Decisions(), quotes); err != nil {
			log.Printf("[shadow] 用户%d 候选策略%s 影子更新失败: %v", l.uid, id, err)
		}
	}
}

// legacyRegime 把统一 regime 映射为 UI 沿用的 bull/bear/sideways。
func legacyRegime(r strategy.Regime) string {
	switch r {
	case strategy.RegimeBull:
		return "bull"
	case strategy.RegimeBear:
		return "bear"
	default:
		return "sideways"
	}
}

func matchingParams(cfg config.Config) matching.Config {
	e := cfg.EffectiveExecution()
	return matching.Config{SlippageBps: e.SlippageBps, MaxParticipationPct: e.MaxParticipationPct}
}

func strategyParams(cfg config.Config) strategy.Config {
	sc := strategy.DefaultConfig()
	ai := cfg.AI
	if ai.RiskPerTradePct > 0 {
		sc.RiskPerTradePct = ai.RiskPerTradePct
	}
	if ai.ATRStopMult > 0 {
		sc.ATRStopMult = ai.ATRStopMult
	}
	if ai.ATRTrailMult > 0 {
		sc.ATRTrailMult = ai.ATRTrailMult
	}
	if ai.TakeProfitR > 0 {
		sc.TakeProfitR = ai.TakeProfitR
	}
	if ai.PartialTakePct > 0 && ai.PartialTakePct < 1 {
		sc.PartialTakePct = ai.PartialTakePct
	}
	if ai.TimeStopDays > 0 {
		sc.TimeStopDays = ai.TimeStopDays
	}
	if ai.FastExitSeconds > 0 {
		sc.FastExitSeconds = ai.FastExitSeconds
	}
	if ai.MaxSectorWeight > 0 && ai.MaxSectorWeight <= 1 {
		sc.MaxSectorWeight = ai.MaxSectorWeight
	}
	if ai.MaxSectorCount > 0 {
		sc.MaxSectorCount = ai.MaxSectorCount
	}
	if ai.MinCandidateScore > 0 {
		sc.MinScore = ai.MinCandidateScore
	}
	if pct := cfg.EffectiveExecution().MaxParticipationPct; pct > 0 {
		sc.MaxLiquidityPct = pct
	}
	if g := cfg.EffectiveGame(); g.MaxPositions > 0 && g.MaxPositions < sc.MaxPositions {
		sc.MaxPositions = g.MaxPositions
	}
	if g := cfg.EffectiveGame(); g.MaxSingleWeight > 0 && g.MaxSingleWeight < sc.MaxSingleWeight {
		sc.MaxSingleWeight = g.MaxSingleWeight
	}
	return sc
}

func planSummary(p *strategy.Plan) string {
	if p == nil {
		return ""
	}
	return p.Summary()
}

func planBrief(p *strategy.Plan) string {
	if p == nil {
		return ""
	}
	b := p.Brief()
	if len(b) > 2000 {
		return b[:2000]
	}
	return b
}

// mergeStrategyReview 把 LLM 复核结果叠加到量化草案：
// buy=批准（股数仍用策略值）、hold=否决该笔买入、sell=对持仓提出提前退出；
// 草案内的止损/止盈/时间止损不可被否决，LLM 也不能新增草案外买入。
// P0-05：review 先经 review_guard.go 一致性校验——
//   - 自相矛盾/低置信度的 sell 拒绝，不进入 out、不改变 base；
//   - 文字与批准矛盾的 buy 转为 hold（否决该笔买入）；
//   - 文字建议卖出的 hold 仍只否决买入、不新增卖出，仅记日志。
//
// P0-05c：有效 LLM 额外整仓退出按 confidence 降序（同分保持 review 原顺序）最多保留
// maxLLMExtraExitsPerRound 只，其余拒绝并记日志；LLM 提前退出强制市价（清空
// OrderType/LimitPrice）。策略自身卖单/硬止损不受上限限制、不计入、原字段不变。
func mergeStrategyReview(acct *model.Account, base, review []model.Decision) []model.Decision {
	return mergeStrategyReviewWithLimits(acct, base, review, reviewLimits{
		MinSellConfidence: minLLMSellConfidence,
		MaxExtraExits:     maxLLMExtraExitsPerRound,
	})
}

// llmDecisions 调用 LLM Agent；失败时返回 nil 并设置降级原因。
// priorPlan 是上一轮盘前分析，作为本轮决策的显式思考条件传给模型。
func (l *Loop) llmDecisions(ctx context.Context, acct *model.Account, quotes map[string]model.Stock, priorPlan []model.Decision, planMode bool, brief, strategyRules string) ([]model.Decision, string) {
	l.mu.Lock()
	agent := l.agent
	enabled := agent != nil && l.llmCfg.Enabled && l.llmCfg.Priority == "llm_first"
	cfg := l.cfg
	uid := l.uid
	mode := l.mode
	modelName := l.llmModelName
	if modelName == "" {
		modelName = l.llmCfg.ModelDeep
	}
	cooling := time.Now().Before(l.llmCooldown)
	if cooling {
		l.lastFallback = fmt.Sprintf("LLM 连续失败已熔断，冷却至 %s，本轮直接执行量化策略", l.llmCooldown.Format("15:04"))
	}
	l.mu.Unlock()
	if !enabled {
		return nil, ""
	}
	if cooling {
		log.Printf("[LLM] 用户%d 处于失败熔断冷却期，跳过模型复核", uid)
		return nil, ""
	}
	start := time.Now()
	history := l.store.LoadDecisions(10)
	if len(priorPlan) > 0 {
		log.Printf("[LLM] 用户%d 使用盘前计划 %d 条作为本轮复核条件", uid, len(priorPlan))
	}
	reviewCtx, reviewDate := l.priorReviewContext(planMode)
	if reviewCtx != "" {
		log.Printf("[LLM] 用户%d 读取上一交易日复盘 %s 作为先导支撑", uid, reviewDate)
	}
	mandate := l.currentMandate()
	input := llmagent.Input{
		UserID: uid, Acct: acct, Cfg: cfg, Mode: mode, PlanMode: planMode, History: history,
		PriorPlan: priorPlan, ReviewContext: reviewCtx, Scope: l.EligibilityScope(), StrategyBrief: brief,
		ReviewRules: strategyRules, Mandate: mandate,
	}
	budget := time.Duration(cfg.LLM.BudgetSeconds) * time.Second
	var out *llmagent.Output
	var err error
	attempts := cfg.LLM.Retry + 1
	if attempts < 1 {
		attempts = 1
	}
	// 硬超时覆盖整轮（含工具轮次与收口）：重试共享同一预算，避免超过 HTTP WriteTimeout（360s）。
	roundCtx := ctx
	roundCancel := func() {}
	if budget > 0 {
		roundCtx, roundCancel = context.WithTimeout(ctx, budget)
	}
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			if roundCtx.Err() != nil {
				break
			}
			// 剩余预算不足 60s 时不再重开整轮，避免与收口/HTTP 超时冲突。
			if budget > 0 {
				if dl, ok := roundCtx.Deadline(); ok && time.Until(dl) < 60*time.Second {
					break
				}
			}
			// 已有部分轮次/工具结果时保留进度，不再从头重跑整轮 Agent。
			if out != nil && (out.Rounds > 0 || len(out.ToolCalls) > 0) {
				log.Printf("[LLM] 用户%d 已有部分进度（轮次=%d 工具=%d），不再整轮重试", uid, out.Rounds, len(out.ToolCalls))
				break
			}
		}
		out, err = agent.Run(roundCtx, input)
		if err == nil || !llmTransient(err) {
			break
		}
		log.Printf("[LLM] 用户%d 第%d次调用失败（瞬时故障，轮次=%d 工具=%d）: %v", uid, attempt+1, outRounds(out), outToolCount(out), err)
	}
	roundCancel()
	latency := time.Since(start).Milliseconds()
	if err != nil {
		l.mu.Lock()
		l.llmFailStreak++
		if cfg.LLM.CircuitBreakFails > 0 && cfg.LLM.CircuitBreakMin > 0 && l.llmFailStreak >= cfg.LLM.CircuitBreakFails {
			l.llmCooldown = time.Now().Add(time.Duration(cfg.LLM.CircuitBreakMin) * time.Minute)
			l.llmFailStreak = 0
		}
		l.mu.Unlock()
		log.Printf("[LLM] 复核失败，直接执行量化策略草案: %v（已执行轮次=%d 工具=%d 输出tokens=%d）", err, outRounds(out), outToolCount(out), outOutTokens(out))
		l.mu.Lock()
		l.lastFallback = "LLM复核失败，执行量化策略草案: " + err.Error()
		trace := &model.AITrace{
			UserID: uid, Date: time.Now().Format("2006-01-02"), Model: modelName,
			Mode: mode, LatencyMS: latency, Fallback: err.Error(), Summary: "LLM复核失败，已执行量化策略草案",
			PromptVersion: llmagent.PromptVersion,
			CreatedAt:     time.Now(),
		}
		// 失败时也落盘已完成的轮次/工具/usage，UI 不再显示 0/0/0。
		if out != nil {
			trace.Rounds = out.Rounds
			trace.ToolCalls = out.ToolCalls
			trace.PromptChars = out.PromptChars
			trace.OutTokens = out.Usage.CompletionTokens
			trace.CostUSD = float64(out.Usage.PromptTokens+out.Usage.CompletionTokens) / 1000 * 0.001
			if out.PromptVersion != "" {
				trace.PromptVersion = out.PromptVersion
			}
			trace.PromptHash = out.PromptHash
			if out.Raw != "" {
				trace.RawJSON = truncate(out.Raw, 4000)
			}
		}
		l.lastTrace = trace
		l.mu.Unlock()
		return nil, ""
	}
	summary := alignSummaryWithMandate(out.Summary, mandate)
	l.mu.Lock()
	l.llmFailStreak = 0
	l.lastSummary = summary
	l.lastLLMComment = summary
	l.lastTrace = &model.AITrace{
		UserID: uid, Date: time.Now().Format("2006-01-02"), Model: modelName,
		Mode: mode, Rounds: out.Rounds, ToolCalls: out.ToolCalls, PromptChars: out.PromptChars,
		OutTokens: out.Usage.CompletionTokens, CostUSD: float64(out.Usage.PromptTokens+out.Usage.CompletionTokens) / 1000 * 0.001,
		LatencyMS: latency, Summary: summary, RawJSON: truncate(out.Raw, 4000),
		PromptVersion: out.PromptVersion, PromptHash: out.PromptHash, CreatedAt: time.Now(),
	}
	l.mu.Unlock()
	for i := range out.Decisions {
		if out.Decisions[i].Name == "" {
			if q, ok := quotes[out.Decisions[i].Code]; ok {
				out.Decisions[i].Name = q.Name
			}
		}
	}
	return out.Decisions, out.PortfolioNote
}

func outRounds(out *llmagent.Output) int {
	if out == nil {
		return 0
	}
	return out.Rounds
}

func outToolCount(out *llmagent.Output) int {
	if out == nil {
		return 0
	}
	return len(out.ToolCalls)
}

func outOutTokens(out *llmagent.Output) int {
	if out == nil {
		return 0
	}
	return out.Usage.CompletionTokens
}

// priorReviewContext 读取上一交易日复盘先导上下文。
// 盘前计划模式优先使用当日已生成的复盘（盘后为下一交易日做计划）；其余场景严格取今日之前最近一份复盘。
func (l *Loop) priorReviewContext(planMode bool) (string, string) {
	if l.store == nil {
		return "", ""
	}
	today := time.Now().Format("2006-01-02")
	ctxFrom := func(r *model.DailyReview) string {
		if r == nil {
			return ""
		}
		if s := strings.TrimSpace(r.PriorContext); s != "" {
			return s
		}
		return dailyreview.BuildPriorContext(r)
	}
	if planMode {
		if loader, ok := l.store.(interface {
			LoadDailyReview(string) (*model.DailyReview, error)
		}); ok {
			if rv, err := loader.LoadDailyReview(today); err == nil && rv != nil {
				if s := ctxFrom(rv); s != "" {
					return s, rv.Date
				}
			}
		}
	}
	if loader, ok := l.store.(interface {
		LatestDailyReviewBefore(string) (*model.DailyReview, error)
	}); ok {
		if rv, err := loader.LatestDailyReviewBefore(today); err == nil && rv != nil {
			if s := ctxFrom(rv); s != "" {
				return s, rv.Date
			}
		}
	}
	return "", ""
}

// llmTransient 判断是否值得重试：鉴权/额度类错误不重试，超时与网络抖动重试。
func llmTransient(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	for _, hard := range []string{"401", "403", "invalid", "unauthorized", "insufficient", "quota", "余额", "密钥"} {
		if strings.Contains(s, hard) {
			return false
		}
	}
	return true
}

// chinaTZ A 股交易日/T+1 日期统一按北京时间；与 gate/matching/order 的 T+1 口径一致。
var chinaTZ = time.FixedZone("CST", 8*3600)

// chinaDate 返回 t 对应的北京时间日期（YYYY-MM-DD），供 T+1/当日买入判定使用。
func chinaDate(t time.Time) string { return t.In(chinaTZ).Format("2006-01-02") }

// boughtToday 返回当日（北京时间）买入的持仓代码集合；与 Gate.Check 的 T+1 日期口径一致。
func (l *Loop) boughtToday() map[string]bool {
	return boughtTodayAt(l.acct, time.Now())
}

// boughtTodayAt 是 boughtToday 的可注入时钟版本（now 可为任意时区，统一换算为北京时间日期）。
func boughtTodayAt(acct *model.Account, now time.Time) map[string]bool {
	today := chinaDate(now)
	out := map[string]bool{}
	if acct == nil {
		return out
	}
	for _, p := range acct.Positions {
		if p.BuyDate == today {
			out[p.Code] = true
		}
	}
	return out
}

// FastExit 盘中快速退出：不调用 LLM，只执行策略内核的紧急退出（止损/趋势破位/时间止损）。
// 与 Preview 的 decideMu 无关，因此不会被长时间 LLM 调用阻塞。
// 返回本轮紧急退出决策与成交，调用方负责把决策写入 decision_logs 与证据链（留痕口径与主轮一致）。
func (l *Loop) FastExit(ctx context.Context) ([]model.Decision, []model.Trade, error) {
	l.mu.Lock()
	quotes := map[string]model.Stock{}
	pool := make([]string, 0, len(l.acct.Positions))
	for _, p := range l.acct.Positions {
		pool = append(pool, p.Code)
	}
	qs, _ := l.gw.GetQuotes(pool)
	if len(qs) > 0 {
		quotes = qs
	}
	l.matcher.UpdatePrices(l.acct, quotes)
	acct := cloneAccount(l.acct)
	l.mu.Unlock()

	plan := l.buildPlan(acct, quotes, false, false)
	sells := urgentExitDecisions(plan.Decisions())
	if len(sells) == 0 {
		return nil, nil, nil
	}
	// 快速退出不经过挂单对账，避免只带卖单的轮次误撤正常限价买单。
	trades, err := l.execute(ctx, sells, false)
	return sells, trades, err
}

// urgentExitDecisions 挑出盘中必须立即处理的退出：止损、趋势破位、时间止损，
// 以及已经触发的分批止盈。分批止盈仍按计划股数执行，不会把半仓止盈误打成全仓。
func urgentExitDecisions(in []model.Decision) []model.Decision {
	var out []model.Decision
	for _, d := range in {
		if d.Action != "sell" {
			continue
		}
		kind := ""
		if len(d.Signals) > 1 {
			kind = d.Signals[1]
		}
		switch kind {
		case "stop", "trend", "time", "take":
			out = append(out, d)
		}
	}
	return out
}

// partialTakeStage 返回分批止盈所处阶段：①=1、②=2，③与其它退出返回 0。
func partialTakeStage(reason string) int {
	switch {
	case strings.Contains(reason, "分批止盈①"), strings.Contains(reason, "轮动锁利"):
		return 1
	case strings.Contains(reason, "分批止盈②"):
		return 2
	default:
		return 0
	}
}

// Execute 执行决策（先卖出后买入，确保现金充足）。
// 完整决策轮会同步对账当日 AI 挂单（信号失效撤单/买区漂移撤旧挂新）；快速退出走无对账路径。
func (l *Loop) Execute(ctx context.Context, decisions []model.Decision) ([]model.Trade, error) {
	return l.execute(ctx, decisions, true)
}

func (l *Loop) execute(ctx context.Context, decisions []model.Decision, reconcilePending bool) ([]model.Trade, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lastRejects = nil
	trace := l.traceID
	if trace == "" {
		trace = newTraceID(l.uid)
		l.traceID = trace
	}
	for i := range decisions {
		if decisions[i].TraceID == "" {
			decisions[i].TraceID = trace
		}
	}
	snaps := map[string]model.Position{}
	for _, p := range l.acct.Positions {
		snaps[p.Code] = p
	}
	pool := append([]string(nil), l.cfg.EffectivePool()...)
	for _, p := range l.acct.Positions {
		pool = append(pool, p.Code)
	}
	for _, d := range decisions {
		if d.Code != "" {
			pool = append(pool, d.Code)
		}
	}
	quotes, _ := l.gw.GetQuotes(pool)
	// 执行前再过一次闸门（防止调用方绕过）
	passed, rejected := l.gate.Filter(l.acct, quotes, decisions, l.boughtToday())
	passed = l.applyExecutionPolicy(passed, quotes, time.Now())
	passed, stableRejected := l.filterStableBuys(quotes, passed)
	rejected = append(rejected, stableRejected...)
	for i := range passed {
		if passed[i].TraceID == "" {
			passed[i].TraceID = trace
		}
	}
	if len(rejected) > 0 {
		l.lastRejects = rejected
	}
	l.lastPassed = append([]model.Decision(nil), passed...)
	if l.orders == nil {
		return nil, fmt.Errorf("订单网关未注入，禁止使用旧撮合路径下单")
	}
	if reconcilePending {
		l.reconcilePendingBuyOrders(passed, quotes)
	}
	return l.executeViaOrders(ctx, passed, quotes)
}

func (l *Loop) executeViaOrders(ctx context.Context, passed []model.Decision, quotes map[string]model.Stock) ([]model.Trade, error) {
	var trades []model.Trade
	snaps := map[string]model.Position{}
	for _, p := range l.acct.Positions {
		snaps[p.Code] = p
	}
	flagsChanged := false
	for i, d := range passed {
		if d.Action != "buy" && d.Action != "sell" {
			continue
		}
		q, ok := quotes[d.Code]
		if !ok || d.Shares <= 0 {
			continue
		}
		lot := matching.LotOf(d.Code)
		held := positionShares(l.acct, d.Code)
		shares := d.Shares / lot * lot
		if d.Action == "sell" {
			// 卖出全清（请求数量 ≥ 持仓）时按实际持仓全部卖出，允许零股一次性清仓
			// （送转等可能产生 130 股这类非整手持仓）；部分卖出仍按整手向下取整。
			shares = sellOrderShares(d.Shares, held, lot)
		}
		if shares <= 0 {
			continue
		}
		if d.Action == "sell" {
			// 分批止盈①/②已执行过则跳过，防止快速退出与主决策轮并发时重复减仓。
			if stage := partialTakeStage(d.Reason); stage > 0 {
				done := 0
				for j := range l.acct.Positions {
					if l.acct.Positions[j].Code == d.Code {
						done = l.acct.Positions[j].TakeStage
						break
					}
				}
				if done >= stage {
					continue
				}
			}
		}
		action := d.Action
		if action == "buy" {
			if held > 0 {
				action = "add"
			} else {
				action = "open"
			}
		} else if shares >= held {
			action = "close"
		} else {
			action = "reduce"
		}
		orderType := strings.ToLower(strings.TrimSpace(d.OrderType))
		if orderType != "limit" || d.LimitPrice <= 0 {
			orderType = "market"
		}
		// 挂单动态管理：同一标的已有未成交买单时不再重复挂单/追单，避免多轮决策叠加超配。
		if d.Action == "buy" && l.hasPendingBuyOrder(d.Code) {
			l.lastRejects = append(l.lastRejects, risk.Rejection{Code: d.Code, Action: d.Action, Reason: "已有同标的买入挂单未成交，等待回踩成交或收盘过期"})
			continue
		}
		// 卖单挂单管理：紧急市价卖出先撤掉旧被动限价卖单释放冻结股份；被动限价卖单同一标的只保留一笔。
		if d.Action == "sell" {
			if orderType == "market" {
				l.cancelPendingSellOrders(d.Code, "紧急卖出撤旧挂单")
			}
			if l.hasPendingSellOrder(d.Code) {
				l.lastRejects = append(l.lastRejects, risk.Rejection{Code: d.Code, Action: d.Action, Reason: "已有同标的卖出挂单未成交，等待成交或对账处理"})
				continue
			}
		}
		reason := d.Reason
		if reason == "" {
			reason = "AI " + map[string]string{"open": "建仓", "add": "加仓", "reduce": "减仓", "close": "清仓"}[action]
		}
		req := order.PlaceRequest{
			UserID: l.uid, Actor: "ai_auto", StrategyID: l.activeStrategyID(), TraceID: d.TraceID,
			Code: d.Code, Name: q.Name, Side: d.Action, Action: action,
			OrderType: orderType, Shares: shares, LimitPrice: d.LimitPrice, Reason: reason,
			RiskJSON:       riskSnapshotJSON(d),
			IdempotencyKey: fmt.Sprintf("ai-%s-%s-%s-%d", d.TraceID, d.Action, d.Code, i),
			Scope:          l.EligibilityScope(),
		}
		o, err := l.orders.Place(ctx, req)
		if err != nil {
			l.lastRejects = append(l.lastRejects, risk.Rejection{Code: d.Code, Action: d.Action, Reason: err.Error()})
			continue
		}
		if o.FilledShares <= 0 {
			continue
		}
		var stored []model.Trade
		if getter, ok := l.store.(interface {
			TradesByOrderID(int64) ([]model.Trade, error)
		}); ok {
			stored, _ = getter.TradesByOrderID(o.ID)
		}
		if len(stored) > 0 {
			trades = append(trades, stored...)
		} else {
			fillPrice := o.AvgFillPrice
			if fillPrice <= 0 {
				fillPrice = q.Price
			}
			amount := float64(o.FilledShares) * fillPrice
			commission := matching.MinCommission
			if amount*matching.CommissionRate > commission {
				commission = amount * matching.CommissionRate
			}
			stamp := 0.0
			if d.Action == "sell" {
				stamp = amount * matching.StampTaxRate
			}
			slippage := 0.0
			if orderType == "market" && q.Price > 0 {
				slippage = (fillPrice - q.Price) / q.Price
				if slippage < 0 {
					slippage = -slippage
				}
			}
			tr := model.Trade{
				Code: d.Code, Name: q.Name, Side: d.Action, Shares: o.FilledShares, Price: fillPrice,
				Amount: amount, Commission: commission, StampTax: stamp, Reason: reason,
				Source: "ai_auto", Actor: "ai_auto", StrategyID: l.activeStrategyID(), Slippage: slippage,
				OrderID: o.ID, TraceID: d.TraceID,
				Time: o.UpdatedAt,
			}
			if tr.Time.IsZero() {
				tr.Time = time.Now()
			}
			trades = append(trades, tr)
		}
		// 阶段/止损标记按“实际已成交”推进（此处已保证 FilledShares > 0）：
		//  - 全成（FilledShares >= d.Shares）：保持原逻辑，止损单标记触发、分批止盈①②③推进阶段；
		//  - 真实部分成交（0 < FilledShares < d.Shares）：止损单同样标记已触发；分批止盈
		//    仅推进本单对应的阶段（①②、非全清），避免下一轮重复下同阶段；③全清与普通卖单不设 stage。
		//    余量由订单 Worker 按市价续撮（见 pkg/order processPendingOrder）。
		if strings.HasPrefix(d.Reason, "止损") || strings.Contains(d.Reason, "策略止损") {
			for j := range l.acct.Positions {
				if l.acct.Positions[j].Code == d.Code {
					l.acct.Positions[j].StopLossTriggered = true
					flagsChanged = true
				}
			}
		}
		stage := 0
		if o.FilledShares >= d.Shares {
			if strings.HasPrefix(d.Reason, "分批止盈") || strings.Contains(d.Reason, "轮动锁利") {
				switch {
				case strings.Contains(d.Reason, "①"), strings.Contains(d.Reason, "轮动锁利"):
					stage = 1
				case strings.Contains(d.Reason, "②"):
					stage = 2
				case strings.Contains(d.Reason, "③"):
					stage = 2
				}
			}
		} else if action != "close" {
			stage = partialTakeStage(d.Reason)
		}
		if stage > 0 {
			for j := range l.acct.Positions {
				if l.acct.Positions[j].Code == d.Code {
					if stage > l.acct.Positions[j].TakeStage {
						l.acct.Positions[j].TakeStage = stage
					}
					l.acct.Positions[j].PartialTPDone = true
					flagsChanged = true
				}
			}
		}
		// 策略加仓/趋势减仓每个持仓周期只允许触发一次：按实际成交记录计数并落库，
		// 避免下一轮决策或重启后重复加仓/减仓。
		if action == "add" && o.FilledShares > 0 {
			for j := range l.acct.Positions {
				if l.acct.Positions[j].Code == d.Code {
					l.acct.Positions[j].AddCount++
					flagsChanged = true
					break
				}
			}
		}
		if action == "reduce" && o.FilledShares > 0 && d.Action == "sell" && strings.HasPrefix(d.Reason, "趋势转弱减仓") {
			for j := range l.acct.Positions {
				if l.acct.Positions[j].Code == d.Code {
					l.acct.Positions[j].ReduceCount++
					flagsChanged = true
					break
				}
			}
		}
	}
	pricesChanged := false
	for i := range l.acct.Positions {
		if q, ok := quotes[l.acct.Positions[i].Code]; ok && q.Price > 0 && math.Abs(q.Price-l.acct.Positions[i].CurrentPrice) > 0.0001 {
			pricesChanged = true
			break
		}
	}
	l.matcher.UpdatePrices(l.acct, quotes)
	if flagsChanged || pricesChanged {
		if err := l.store.SaveAccount(l.acct); err != nil {
			log.Printf("[账户缓存] 用户%d 保存账户/持仓最新价失败: %v", l.uid, err)
		}
	}
	l.lastTrades = trades
	l.recordJournal(trades, snaps, traceOf(passed))
	l.runShadow(passed, quotes)
	return trades, nil
}

// hasPendingBuyOrder 判断该用户是否已有同标的、未终结的买入挂单（限价/条件/部分成交）。
// Store 未提供挂单查询（如测试桩）时返回 false，保持原有行为。
func (l *Loop) hasPendingBuyOrder(code string) bool {
	type pendingStore interface {
		PendingOrders() ([]model.Order, error)
	}
	ps, ok := l.store.(pendingStore)
	if !ok {
		return false
	}
	list, err := ps.PendingOrders()
	if err != nil {
		return false
	}
	for _, o := range list {
		if o.Side != "buy" || o.Code != code {
			continue
		}
		switch o.Status {
		case "filled", "canceled", "rejected", "expired":
			continue
		default:
			return true
		}
	}
	return false
}

// sellOrderShares 计算卖出实际委托数量：请求数量达到持仓（全清）时按实际持仓全部卖出，
// 允许零股一次性清仓（如送转后的 130 股）；部分卖出仍按最小交易单位向下取整。
// 持仓/单位/数量无效时返回 0，由调用方跳过该决策。
func sellOrderShares(requested, held, lot int) int {
	if requested <= 0 || held <= 0 || lot <= 0 {
		return 0
	}
	if requested >= held {
		return held
	}
	return requested / lot * lot
}

// traceOf 取本批决策的链路标识（缺失时为空，写日志时跳过）。
func traceOf(ds []model.Decision) string {
	for _, d := range ds {
		if d.TraceID != "" {
			return d.TraceID
		}
	}
	return ""
}

// recordJournal 把卖出成交写入交易日志（含 MFE/MAE/持有天数/退出原因），
// 为周度复盘与策略晋级提供可统计样本。写入失败只记日志，不影响成交。
func (l *Loop) recordJournal(trades []model.Trade, snaps map[string]model.Position, trace string) {
	if len(trades) == 0 {
		return
	}
	journal, ok := l.store.(interface {
		AppendJournal([]model.JournalEntry) error
	})
	if !ok {
		return
	}
	var entries []model.JournalEntry
	for _, t := range trades {
		if t.Side != "sell" {
			continue
		}
		pos, held := snaps[t.Code]
		entry := t.Price
		shares := t.Shares
		holdDays := 0
		mfe, mae := 0.0, 0.0
		if held {
			entry = pos.AvgCost
			if pos.BuyDate != "" {
				if t0, err := time.Parse("2006-01-02", pos.BuyDate); err == nil {
					holdDays = int(time.Since(t0).Hours() / 24)
				}
			}
			if entry > 0 && pos.HighSinceBuy > 0 {
				mfe = (pos.HighSinceBuy - entry) / entry * 100
			}
			if bars := l.prov.Bars(t.Code, 120); entry > 0 && len(bars) > 0 {
				lowest := 0.0
				for _, b := range bars {
					if pos.BuyDate != "" && b.Date < pos.BuyDate {
						continue
					}
					if lowest == 0 || (b.Low > 0 && b.Low < lowest) {
						lowest = b.Low
					}
				}
				if lowest > 0 {
					mae = (lowest - entry) / entry * 100
				}
			}
		}
		pnl := t.RealizedPnL
		if pnl == 0 && entry > 0 {
			pnl = (t.Price-entry)*float64(shares) - t.Commission - t.StampTax
		}
		outcome := "flat"
		if pnl > 0 {
			outcome = "win"
		} else if pnl < 0 {
			outcome = "loss"
		}
		entries = append(entries, model.JournalEntry{
			TraceID: trace, Date: t.Time.Format("2006-01-02"), Code: t.Code, Name: t.Name, Side: "sell",
			StrategyID: t.StrategyID, Thesis: t.Reason, Shares: shares,
			EntryPrice: entry, ExitPrice: t.Price, MFE: round1(mfe), MAE: round1(mae),
			PnL: round2s(pnl), HoldDays: holdDays, ExitReason: t.Reason, Outcome: outcome,
			CreatedAt: time.Now(),
		})
	}
	if len(entries) == 0 {
		return
	}
	if err := journal.AppendJournal(entries); err != nil {
		log.Printf("[journal] 用户%d 交易日志写入失败: %v", l.uid, err)
	}
}

func round1(v float64) float64  { return float64(int(v*10+sign(v)*0.5)) / 10 }
func round2s(v float64) float64 { return float64(int(v*100+sign(v)*0.5)) / 100 }
func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func (l *Loop) runShadow(decisions []model.Decision, quotes map[string]model.Stock) {
	s := l.shadow
	if s == nil {
		return
	}
	if err := s.Run(l.uid, l.activeStrategyID(), decisions, quotes); err != nil {
		log.Printf("[shadow] 用户%d 影子组合更新失败: %v", l.uid, err)
	}
}

func positionShares(a *model.Account, code string) int {
	if a == nil {
		return 0
	}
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

// newGate 创建与订单网关同口径的风控闸门（组合 6R、行业集中度、流动性）。
func newGate(cfg config.Config) *risk.Gate {
	g := risk.New(cfg.EffectiveGame())
	g.SetPortfolioLimits(risk.PortfolioLimitsFromConfig(cfg))
	g.SetSectorProvider(sector.Name)
	return g
}
