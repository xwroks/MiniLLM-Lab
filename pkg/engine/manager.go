// Package engine 管理每个会员独立的交易引擎（Loop）实例。
package engine

import (
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"aiguling/pkg/auth"
	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/llm"
	"aiguling/pkg/loop"
	"aiguling/pkg/model"
	"aiguling/pkg/shadow"
	"aiguling/pkg/store"
)

// Manager 引擎管理器
type Manager struct {
	mu        sync.Mutex
	cfg       config.Config
	gw        *gateway.Gateway
	db        *store.DB
	loops     map[int64]*loop.Loop
	lastUsed  map[int64]time.Time
	pins      map[int64]int
	now       func() time.Time
	universe  func() []string
	industry  func(string) string
	riskInfo  func(string) model.RiskInfo
	flowInfo  func(string) (float64, bool)
	scoreInfo func(string) (float64, float64, bool)
	orders    loop.OrderGateway
	shadow    *shadow.Service
	peakOf    func(uid int64) float64
	stopOf    func(code string) float64
	haltOf    func() string
	mandateOf func(uid int64) *model.Mandate

	platformBudget *llm.Budget
}

// New 创建管理器
func New(cfg config.Config, gw *gateway.Gateway, db *store.DB) *Manager {
	llm.SetBudgetStore(db)
	return &Manager{
		cfg: cfg, gw: gw, db: db, loops: map[int64]*loop.Loop{},
		lastUsed: map[int64]time.Time{}, pins: map[int64]int{}, now: time.Now,
		platformBudget: llm.NewScopedBudget("platform", cfg.LLM.DailyBudgetUSD),
	}
}

// DB 数据库
func (m *Manager) DB() *store.DB { return m.db }

// SetMandateProvider 注入各用户的 AI 自主授权读取函数；已创建与后续创建的引擎均生效。
func (m *Manager) SetMandateProvider(fn func(uid int64) *model.Mandate) {
	m.mu.Lock()
	m.mandateOf = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for uid, l := range loops {
		id := uid
		l.SetMandateProvider(func() *model.Mandate { return fn(id) })
	}
}

// SetUniverseProvider 设置全市场动态候选池。所有已创建和后续创建的引擎都会生效。
func (m *Manager) SetUniverseProvider(fn func() []string) {
	m.mu.Lock()
	m.universe = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetUniverseProvider(fn)
	}
}

// SetIndustryProvider 注入行业映射；所有已创建和后续创建的引擎都会生效。
func (m *Manager) SetIndustryProvider(fn func(string) string) {
	m.mu.Lock()
	m.industry = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetIndustryProvider(fn)
	}
}

// SetRiskInfoProvider 注入个股风险画像（PE/总市值），用于稳重模式过滤；所有已创建和后续创建的引擎生效。
func (m *Manager) SetRiskInfoProvider(fn func(string) model.RiskInfo) {
	m.mu.Lock()
	m.riskInfo = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetRiskInfoProvider(fn)
	}
}

// SetFlowProvider 注入个股主力资金净占比（%），用于策略资金流因子；所有已创建和后续创建的引擎生效。
func (m *Manager) SetFlowProvider(fn func(string) (float64, bool)) {
	m.mu.Lock()
	m.flowInfo = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetFlowProvider(fn)
	}
}

// SetScoreProvider 注入全市场中线趋势评分与投机热度，用于策略扩展因子；所有已创建和后续创建的引擎生效。
func (m *Manager) SetScoreProvider(fn func(string) (float64, float64, bool)) {
	m.mu.Lock()
	m.scoreInfo = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetScoreProvider(fn)
	}
}

// SetOrderGateway 注入统一订单网关，所有已创建和后续创建的引擎都会生效。
func (m *Manager) SetOrderGateway(gw loop.OrderGateway) {
	m.mu.Lock()
	m.orders = gw
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetOrderGateway(gw)
	}
}

// SetShadow 注入影子组合服务，所有已创建和后续创建的引擎都会生效。
func (m *Manager) SetShadow(s *shadow.Service) {
	m.mu.Lock()
	m.shadow = s
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetShadow(s)
	}
}

// Gateway 行情网关
func (m *Manager) Gateway() *gateway.Gateway { return m.gw }

// SetEquityPeakProvider 注入权益峰值（按用户），使 AI 闸门的回撤熔断与订单网关同口径。
func (m *Manager) SetEquityPeakProvider(fn func(uid int64) float64) {
	m.mu.Lock()
	m.peakOf = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for uid, l := range loops {
		id := uid
		l.SetEquityPeakProvider(func() float64 { return fn(id) })
	}
}

// SetStopDistanceProvider 注入按代码的止损距离（ATR 口径），供 6R 在险使用。
func (m *Manager) SetStopDistanceProvider(fn func(code string) float64) {
	m.mu.Lock()
	m.stopOf = fn
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for k, v := range m.loops {
		loops[k] = v
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetStopDistanceProvider(fn)
	}
}

// SetHaltProvider 把人工熔断开关下发到所有用户循环。
func (m *Manager) SetHaltProvider(fn func() string) {
	m.mu.Lock()
	m.haltOf = fn
	m.mu.Unlock()
	m.mu.Lock()
	loops := make([]*loop.Loop, 0, len(m.loops))
	for _, l := range m.loops {
		loops = append(loops, l)
	}
	m.mu.Unlock()
	for _, l := range loops {
		l.SetHaltProvider(fn)
	}
}

// For 返回（或创建）某用户的引擎
func (m *Manager) For(uid int64) *loop.Loop {
	m.mu.Lock()
	if l, ok := m.loops[uid]; ok {
		m.touchLocked(uid)
		m.mu.Unlock()
		return l
	}
	cfg := m.cfg
	universe := m.universe
	industry := m.industry
	riskInfo := m.riskInfo
	flowInfo := m.flowInfo
	scoreInfo := m.scoreInfo
	orders := m.orders
	shadowSvc := m.shadow
	peakOf := m.peakOf
	stopOf := m.stopOf
	haltOf := m.haltOf
	mandateOf := m.mandateOf
	platformBudget := m.platformBudget
	m.mu.Unlock()

	us := m.db.User(uid)
	acct, err := us.LoadAccount()
	if err != nil {
		log.Printf("[engine] 用户%d 加载账户失败: %v", uid, err)
		acct = &model.Account{Positions: []model.Position{}}
	}
	riskMode := config.RiskModeBalanced
	if u, err := m.db.GetUserByID(uid); err == nil && u != nil {
		cfg = config.ApplyRiskLevel(cfg, u.RiskLevel)
		riskMode = config.NormalizeRiskLevel(u.RiskLevel)
		log.Printf("[engine] 用户%d 风险模式=%s 风险缩放=%.2f", uid, u.RiskLevel, cfg.AI.RiskScale)
	}
	l := loop.New(cfg, m.gw, acct, us)
	l.SetUID(uid)
	l.SetRiskMode(riskMode)
	if riskInfo != nil {
		l.SetRiskInfoProvider(riskInfo)
	}
	if flowInfo != nil {
		l.SetFlowProvider(flowInfo)
	}
	if scoreInfo != nil {
		l.SetScoreProvider(scoreInfo)
	}
	if universe != nil {
		l.SetUniverseProvider(universe)
	}
	if industry != nil {
		l.SetIndustryProvider(industry)
	}
	if orders != nil {
		l.SetOrderGateway(orders)
	}
	if shadowSvc != nil {
		l.SetShadow(shadowSvc)
	}
	if peakOf != nil {
		l.SetEquityPeakProvider(func() float64 { return peakOf(uid) })
	}
	if stopOf != nil {
		l.SetStopDistanceProvider(stopOf)
	}
	if haltOf != nil {
		l.SetHaltProvider(haltOf)
	}
	if mandateOf != nil {
		l.SetMandateProvider(func() *model.Mandate { return mandateOf(uid) })
	}
	ul := m.db.LoadUserLLMForSelection(uid)
	mode := ul.Mode
	if mode == "" {
		mode = "advise"
	}
	l.SetMode(mode)
	l.SetPlatformBudget(platformBudget)
	l.SetUserLLM(ul)
	res := loop.ResolveLLM(cfg, ul, platformBudget)
	l.ConfigureLLM(cfg, res, mode)

	m.mu.Lock()
	if existing, ok := m.loops[uid]; ok {
		m.touchLocked(uid)
		m.mu.Unlock()
		return existing
	}
	if m.lastUsed == nil {
		m.lastUsed = map[int64]time.Time{}
	}
	m.loops[uid] = l
	m.touchLocked(uid)
	m.mu.Unlock()
	return l
}

// touchLocked 刷新用户引擎的最近访问时间；调用方必须持有 m.mu。
func (m *Manager) touchLocked(uid int64) {
	if m.lastUsed == nil {
		m.lastUsed = map[int64]time.Time{}
	}
	now := time.Now
	if m.now != nil {
		now = m.now
	}
	m.lastUsed[uid] = now()
}

// nowLocked 返回当前时间；调用方必须持有 m.mu。
func (m *Manager) nowLocked() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// SetClock 替换管理器使用的时钟（主要用于测试注入）；传 nil 恢复 time.Now。
func (m *Manager) SetClock(fn func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if fn == nil {
		fn = time.Now
	}
	m.now = fn
}

// LastUsed 返回指定用户引擎最近一次通过 For 访问的时间。
func (m *Manager) LastUsed(uid int64) (time.Time, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.lastUsed[uid]
	return t, ok
}

// Pin 标记用户引擎正被后台任务使用，期间 EvictIdle 不会回收该引擎；
// 必须与 Unpin 成对调用（通常用 defer）。
func (m *Manager) Pin(uid int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pins == nil {
		m.pins = map[int64]int{}
	}
	m.pins[uid]++
	m.touchLocked(uid)
}

// Unpin 释放一次后台任务占用；计数归零后允许空闲回收。
func (m *Manager) Unpin(uid int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := m.pins[uid] - 1; n > 0 {
		m.pins[uid] = n
	} else {
		delete(m.pins, uid)
	}
}

// EvictIdle 回收空闲超过 ttl 的用户引擎，返回被回收的用户 ID（升序）。
// 回收前会非阻塞尝试获取账户锁：若锁被占用，说明有执行/撮合/账户操作在途，
// 本轮跳过；下次回收再尝试。被 Pin 的后台任务占用中的引擎同样跳过。
// ttl<=0 时不回收。
func (m *Manager) EvictIdle(ttl time.Duration) []int64 {
	if ttl <= 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.nowLocked()
	var evicted []int64
	for uid, l := range m.loops {
		if m.pins[uid] > 0 {
			continue
		}
		used, ok := m.lastUsed[uid]
		if !ok || used.IsZero() || now.Sub(used) < ttl {
			continue
		}
		lock := l.AccountLock()
		if lock == nil || !lock.TryLock() {
			continue
		}
		delete(m.loops, uid)
		delete(m.lastUsed, uid)
		lock.Unlock()
		evicted = append(evicted, uid)
	}
	sort.Slice(evicted, func(i, j int) bool { return evicted[i] < evicted[j] })
	return evicted
}

// clients 解析用户当前应使用的模型（平台模型目录选择 / 平台默认 / 自接模型）。
func (m *Manager) clients(ul model.UserLLM) loop.LLMResolution {
	m.mu.Lock()
	cfg := m.cfg
	platformBudget := m.platformBudget
	m.mu.Unlock()
	return loop.ResolveLLM(cfg, ul, platformBudget)
}

// SetConfig 全量热更新
func (m *Manager) SetConfig(cfg config.Config) {
	m.mu.Lock()
	m.cfg = cfg
	platformBudget := m.platformBudget
	loops := make(map[int64]*loop.Loop, len(m.loops))
	for uid, l := range m.loops {
		loops[uid] = l
	}
	m.mu.Unlock()
	if platformBudget != nil {
		platformBudget.SetLimit(cfg.LLM.DailyBudgetUSD)
	}
	for uid, l := range loops {
		c := cfg
		riskMode := config.RiskModeBalanced
		if u, err := m.db.GetUserByID(uid); err == nil && u != nil {
			c = config.ApplyRiskLevel(c, u.RiskLevel)
			riskMode = config.NormalizeRiskLevel(u.RiskLevel)
		}
		if platformBudget != nil {
			l.SetPlatformBudget(platformBudget)
		}
		l.SetRiskMode(riskMode)
		l.SetConfig(c)
	}
}

// PlatformBudget 返回平台大模型共享的日预算；未使用平台模型时可能为空闲对象。
func (m *Manager) PlatformBudget() *llm.Budget { return m.platformBudget }

// Reload 重建某用户引擎（改模式 / 改 Key / 重置后调用）
func (m *Manager) Reload(uid int64) {
	m.mu.Lock()
	delete(m.loops, uid)
	delete(m.lastUsed, uid)
	m.mu.Unlock()
	m.For(uid)
}

// Drop 移除缓存
func (m *Manager) Drop(uid int64) {
	m.mu.Lock()
	delete(m.loops, uid)
	delete(m.lastUsed, uid)
	m.mu.Unlock()
}

// Config 当前配置
func (m *Manager) Config() config.Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg
}

// RunningLoops 当前已加载的引擎
func (m *Manager) RunningLoops() []*loop.Loop {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*loop.Loop, 0, len(m.loops))
	for _, l := range m.loops {
		out = append(out, l)
	}
	return out
}

// AutoUsers 处于 AI 自主模式的用户
func (m *Manager) AutoUsers() []*loop.Loop {
	var out []*loop.Loop
	for _, l := range m.RunningLoops() {
		if l.Mode() == "auto" {
			out = append(out, l)
		}
	}
	return out
}

// EnsureAdmin 确保存在管理员账号（首次启动）
func (m *Manager) EnsureAdmin(username, password string) error {
	if m.db.CountUsers() > 0 {
		return nil
	}
	if username == "" {
		username = "admin"
	}
	if password == "" {
		return fmt.Errorf("首次启动必须设置管理员密码（AIGULING_ADMIN_PASSWORD 或生成配置）")
	}
	hash, salt := auth.HashPassword(password)
	_, err := m.db.CreateUser(username, hash, salt, "管理员", "a0", "admin")
	return err
}
