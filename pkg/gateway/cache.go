package gateway

import (
	"aiguling/pkg/model"
	"aiguling/pkg/source"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Gateway 行情网关：多免费源动态排序 + 失败顺位切换 + 内存缓存。
// 默认源：腾讯、新浪、东方财富；初始权重按实测延迟设置，运行中按 EWMA 自动调序。
type Gateway struct {
	sources []*sourceState
	fetchMu sync.Mutex

	mu              sync.RWMutex
	quotes          map[string]model.Stock
	quoteTime       time.Time
	lastQuoteSource string
	lastQuoteMixed  bool
	bars            map[string][]model.Bar
	barsTime        map[string]time.Time
	charts          map[string]chartCache
	chartLocks      sync.Map   // key(code|period) -> *sync.Mutex，按标的并发抓取，互不阻塞
	probeMu         sync.Mutex // 图表源探测串行化，避免冷启动并发重复探测
	chartProbeAt    time.Time
	ttl             time.Duration

	policy  *gatewayPolicy
	staleAt time.Time
}

type chartCache struct {
	bars    []model.Bar
	at      time.Time
	source  string
	latency time.Duration
}

// SourceInfo 是行情源运行状态的只读快照，供管理端「数据与来源」展示。
// 不暴露源对象、密钥或内部请求细节。
type SourceInfo struct {
	Name          string `json:"name"`
	EWMAMs        int64  `json:"ewma_ms"`
	Failures      int    `json:"failures"`
	CooldownUntil string `json:"cooldown_until,omitempty"`
	Probe         bool   `json:"probe"`
	LastError     string `json:"last_error,omitempty"`
	LastOK        string `json:"last_ok,omitempty"`
	ChartEWMAMs   int64  `json:"chart_ewma_ms"`
	ChartFailures int    `json:"chart_failures"`
	ChartCooldown string `json:"chart_cooldown,omitempty"`
	BudgetDrops   int    `json:"budget_drops"`
}

type sourceState struct {
	src  source.Source
	name string

	mu            sync.Mutex
	ewma          time.Duration
	failures      int
	cooldownUntil time.Time
	probe         bool
	lastErr       string
	lastOK        time.Time

	chartEWMA     time.Duration
	chartFailures int
	chartCooldown time.Time

	budgetDrops int
}

const (
	defaultQuoteTTL     = 10 * time.Second
	quoteAttemptTimeout = 1500 * time.Millisecond
	chartAttemptTimeout = 4 * time.Second
	minuteChartTTL      = 4 * time.Second
	klineChartTTL       = 10 * time.Minute
	chartProbeInterval  = 3 * time.Minute
)

func NormalizePeriod(period string) string { return source.NormalizePeriod(period) }

func DefaultChartCount(period string) int { return source.DefaultCount(period) }

func New() *Gateway {
	return newGateway(
		[]source.Source{
			source.NewTencent(),
			source.NewSina(),
			source.NewSohu(),
			source.NewEastmoney(),
		},
		[]time.Duration{
			24 * time.Millisecond,  // 腾讯：实测中位 24ms
			28 * time.Millisecond,  // 新浪：实测中位 26ms
			80 * time.Millisecond,  // 搜狐：实测 68-120ms
			160 * time.Millisecond, // 东方财富：实测 160-220ms
		},
	)
}

func newGateway(sources []source.Source, initial []time.Duration) *Gateway {
	g := &Gateway{
		quotes:   map[string]model.Stock{},
		bars:     map[string][]model.Bar{},
		barsTime: map[string]time.Time{},
		charts:   map[string]chartCache{},
		ttl:      defaultQuoteTTL,
		policy:   newPolicy(),
	}
	for i, src := range sources {
		init := 50 * time.Millisecond
		if i < len(initial) && initial[i] > 0 {
			init = initial[i]
		}
		g.sources = append(g.sources, &sourceState{
			src:  src,
			name: src.Name(),
			ewma: init,
		})
	}
	return g
}

// GetQuotes 获取实时行情（带缓存）。
// 每次刷新按当前实测延迟从快到慢尝试，单源失败/超时/空结果自动切下一源。
func (g *Gateway) GetQuotes(codes []string) (map[string]model.Stock, error) {
	codes = uniqueCodes(codes)
	if len(codes) == 0 {
		return map[string]model.Stock{}, nil
	}
	if cached, ok := g.cachedQuotes(codes); ok {
		return cached, nil
	}

	// 同一时刻只允许一个刷新，避免多个页面请求同时打满免费源。
	g.fetchMu.Lock()
	defer g.fetchMu.Unlock()

	if cached, ok := g.cachedQuotes(codes); ok {
		return cached, nil
	}

	quotes, err := g.fetchQuotes(codes)
	if len(quotes) == 0 {
		// 全源失败时回退到最近一次成功快照：宁可给出带时间标记的旧价，也不让页面空白。
		if stale, at, ok := g.policy.stale(codes); ok {
			g.mu.Lock()
			g.staleAt = at
			g.mu.Unlock()
			return stale, nil
		}
		return nil, err
	}

	g.mu.Lock()
	for k, v := range quotes {
		g.quotes[k] = v
	}
	g.quoteTime = time.Now()
	g.staleAt = time.Time{}
	g.mu.Unlock()
	g.policy.remember(quotes)
	return quotes, nil
}

// StaleMeta 报告最近一次返回是否为历史兜底快照，以及该快照的时间。
func (g *Gateway) StaleMeta() (bool, time.Time) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return !g.staleAt.IsZero(), g.staleAt
}

func (g *Gateway) cachedQuotes(codes []string) (map[string]model.Stock, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if len(g.quotes) == 0 || time.Since(g.quoteTime) >= g.ttl {
		return nil, false
	}
	result := make(map[string]model.Stock, len(codes))
	for _, c := range codes {
		q, ok := g.quotes[c]
		if !ok {
			return nil, false
		}
		result[c] = q
	}
	return result, true
}

func (g *Gateway) fetchQuotes(codes []string) (map[string]model.Stock, error) {
	remaining := append([]string(nil), codes...)
	result := make(map[string]model.Stock, len(codes))
	var errs []string
	used := make([]string, 0, 2)

	ordered := g.orderedSources()
	attempts := 0
	for _, st := range ordered {
		attempts++
		if len(remaining) == 0 {
			break
		}
		// 预算守卫：非最后可用源时，令牌不足直接让位，避免把免费源打满。
		if !g.policy.take(st.name, attempts == len(ordered)) {
			st.dropBudget()
			errs = append(errs, st.name+": budget skip")
			continue
		}

		quotes, elapsed, err := st.fetchQuotes(remaining)
		if err != nil {
			st.failure(err)
			errs = append(errs, st.name+": "+err.Error())
			continue
		}

		clean, rejected := keepSane(quotes)
		if rejected > 0 {
			errs = append(errs, fmt.Sprintf("%s: %d 条脏数据已剔除", st.name, rejected))
		}
		// 源层涨跌停价统一按昨收×1.1/0.9 粗算；在写入缓存/兜底快照前按品种规则重算，
		// 保证后续缓存命中、陈旧兜底与所有消费方口径一致（见 limits.go）。
		normalizeQuoteMap(clean)

		found := 0
		for _, req := range remaining {
			if q, ok := quoteForCode(clean, req); ok && q.Price > 0 {
				result[req] = q
				found++
			}
		}
		if found == 0 {
			st.failure(fmt.Errorf("empty result"))
			errs = append(errs, st.name+": empty result")
			continue
		}
		st.success(elapsed)
		g.policy.markSticky(st.name)
		used = append(used, st.name)
		remaining = removeCodes(remaining, result)
	}

	if len(result) == 0 {
		if len(errs) == 0 {
			errs = []string{"no available source"}
		}
		return nil, fmt.Errorf("all quote sources failed: %s", strings.Join(errs, "; "))
	}
	g.mu.Lock()
	g.lastQuoteSource = strings.Join(used, ",")
	g.lastQuoteMixed = len(used) > 1
	g.quoteTime = time.Now()
	g.mu.Unlock()
	return result, nil
}

// LastQuoteMeta 返回最近一次实时行情刷新使用的源。
func (g *Gateway) LastQuoteMeta() (source string, at time.Time, mixed bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.lastQuoteSource, g.quoteTime, g.lastQuoteMixed
}

// SourceSnapshot 返回所有行情源的 EWMA、失败次数和冷却状态。
func (g *Gateway) SourceSnapshot() []SourceInfo {
	out := make([]SourceInfo, 0, len(g.sources))
	for _, st := range g.sources {
		st.mu.Lock()
		info := SourceInfo{
			Name:          st.name,
			EWMAMs:        st.ewma.Milliseconds(),
			Failures:      st.failures,
			Probe:         st.probe,
			LastError:     st.lastErr,
			ChartEWMAMs:   st.chartEWMA.Milliseconds(),
			ChartFailures: st.chartFailures,
			BudgetDrops:   st.budgetDrops,
		}
		if !st.lastOK.IsZero() {
			info.LastOK = st.lastOK.Format("2006-01-02 15:04:05")
		}
		if !st.cooldownUntil.IsZero() {
			info.CooldownUntil = st.cooldownUntil.Format("2006-01-02 15:04:05")
		}
		if !st.chartCooldown.IsZero() {
			info.ChartCooldown = st.chartCooldown.Format("2006-01-02 15:04:05")
		}
		st.mu.Unlock()
		out = append(out, info)
	}
	return out
}

type rankedSource struct {
	st        *sourceState
	score     time.Duration
	available bool
	probe     bool
	cooldown  time.Time
}

func (g *Gateway) orderedSources() []*sourceState {
	now := time.Now()
	items := make([]rankedSource, 0, len(g.sources))
	for _, st := range g.sources {
		score, available, probe, cooldown := st.snapshot(now)
		items = append(items, rankedSource{st: st, score: score, available: available, probe: probe, cooldown: cooldown})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].probe != items[j].probe {
			return items[i].probe
		}
		if items[i].available != items[j].available {
			return items[i].available
		}
		if !items[i].available {
			// 全部冷却时，优先尝试最早恢复的源。
			return items[i].cooldown.Before(items[j].cooldown)
		}
		return items[i].score < items[j].score
	})
	out := make([]*sourceState, 0, len(items))
	for _, item := range g.preferSticky(items) {
		out = append(out, item.st)
	}
	return out
}

// preferSticky 在排序后维持选源粘性：只有当最快源比当前在用的源快 30% 以上时才夺位，
// 避免网络抖动导致每次刷新都在两个源之间来回切换。冷却恢复的探测源不受粘性影响。
func (g *Gateway) preferSticky(items []rankedSource) []rankedSource {
	if len(items) < 2 {
		return items
	}
	cur := g.policy.currentSticky()
	if cur == "" {
		return items
	}
	idx := -1
	for i := range items {
		if items[i].st.name == cur && items[i].available && !items[i].probe {
			idx = i
			break
		}
	}
	if idx <= 0 {
		return items
	}
	head := items[0]
	if head.probe || !head.available || head.score <= 0 {
		return items
	}
	if items[idx].score > time.Duration(float64(head.score)*stickyFactor) {
		return items
	}
	out := make([]rankedSource, 0, len(items))
	out = append(out, items[idx])
	for i, it := range items {
		if i != idx {
			out = append(out, it)
		}
	}
	return out
}

// Penalize 由外部质检（如盘中抽样）判定某源输出异常时，强制冷却一段时间。
// 冷却期内该源不会被选中，到期后自动恢复参与排序；返回是否命中该源。
func (g *Gateway) Penalize(name string, d time.Duration) bool {
	if d <= 0 {
		return false
	}
	until := time.Now().Add(d)
	found := false
	for _, st := range g.sources {
		if st.name != name {
			continue
		}
		st.mu.Lock()
		if until.After(st.cooldownUntil) {
			st.cooldownUntil = until
		}
		st.probe = false
		st.lastErr = "外部质检：连续偏差"
		st.mu.Unlock()
		found = true
	}
	return found
}

func (s *sourceState) dropBudget() {
	s.mu.Lock()
	s.budgetDrops++
	s.mu.Unlock()
}

func (s *sourceState) snapshot(now time.Time) (time.Duration, bool, bool, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Before(s.cooldownUntil) {
		return 0, false, false, s.cooldownUntil
	}
	// 冷却结束：半开探测一次。成功则恢复，失败则继续退避。
	if s.failures > 0 && !s.cooldownUntil.IsZero() {
		s.probe = true
		s.cooldownUntil = time.Time{}
	}
	probe := s.probe
	score := s.ewma
	if score <= 0 {
		score = 50 * time.Millisecond
	}
	if s.failures > 0 {
		score += time.Duration(s.failures) * 250 * time.Millisecond
	}
	return score, true, probe, time.Time{}
}

func (s *sourceState) success(elapsed time.Duration) {
	if elapsed <= 0 {
		elapsed = time.Millisecond
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ewma <= 0 {
		s.ewma = elapsed
	} else {
		// EWMA 0.7/0.3：平滑抖动，避免单次快慢导致频繁切源。
		s.ewma = time.Duration(float64(s.ewma)*0.7 + float64(elapsed)*0.3)
	}
	s.failures = 0
	s.cooldownUntil = time.Time{}
	s.probe = false
	s.lastErr = ""
	s.lastOK = time.Now()
}

func (s *sourceState) failure(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures++
	backoff := 5 * time.Second
	for i := 1; i < s.failures && i < 4; i++ {
		backoff *= 2
	}
	if backoff > 30*time.Second {
		backoff = 30 * time.Second
	}
	s.cooldownUntil = time.Now().Add(backoff)
	s.probe = false
	s.lastErr = err.Error()
}

func (s *sourceState) fetchQuotes(codes []string) (map[string]model.Stock, time.Duration, error) {
	start := time.Now()
	type result struct {
		quotes  map[string]model.Stock
		elapsed time.Duration
		err     error
	}
	ch := make(chan result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- result{elapsed: time.Since(start), err: fmt.Errorf("panic: %v", r)}
			}
		}()
		quotes, err := s.src.FetchQuotes(codes)
		ch <- result{quotes: quotes, elapsed: time.Since(start), err: err}
	}()

	select {
	case r := <-ch:
		return r.quotes, r.elapsed, r.err
	case <-time.After(quoteAttemptTimeout):
		return nil, time.Since(start), fmt.Errorf("timeout after %s", quoteAttemptTimeout)
	}
}

// GetQuote 获取单只股票行情
func (g *Gateway) GetQuote(code string) (model.Stock, error) {
	quotes, err := g.GetQuotes([]string{code})
	if err != nil {
		return model.Stock{}, err
	}
	if q, ok := quotes[code]; ok {
		return q, nil
	}
	return model.Stock{}, nil
}

// GetBars 获取日K线（兼容旧调用，实际走动态最优图表源）
func (g *Gateway) GetBars(code string, count int) ([]model.Bar, error) {
	bars, _, _, err := g.GetChart(code, source.PeriodDay, count)
	return bars, err
}

// GetChart 获取指定周期 K 线/分时。首次请求会并发探测各图表源并选择最快成功者，
// 之后按实测延迟排序；每隔一段时间重新探测，网络变化时自动切换。
// 返回 bars、实际数据源名称、源内耗时。
func (g *Gateway) GetChart(code, period string, count int) ([]model.Bar, string, time.Duration, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	period = source.NormalizePeriod(period)
	if code == "" {
		return nil, "", 0, fmt.Errorf("missing code")
	}
	if count <= 0 {
		count = source.DefaultCount(period)
	}
	key := code + "|" + period

	ttl := klineChartTTL
	if period == source.PeriodMinute {
		ttl = minuteChartTTL
	}
	if bars, src, latency, ok := g.cachedChart(key, count, ttl); ok {
		return bars, src, latency, nil
	}

	keyLock := g.chartKeyLock(key)
	keyLock.Lock()
	defer keyLock.Unlock()
	if bars, src, latency, ok := g.cachedChart(key, count, ttl); ok {
		return bars, src, latency, nil
	}
	if !g.hasChartSources() {
		if period != source.PeriodDay {
			return nil, "", 0, fmt.Errorf("no chart source available")
		}
		for _, st := range g.orderedSources() {
			bars, err := st.src.FetchBars(code, count)
			if err != nil || len(bars) == 0 {
				continue
			}
			bars = tailBars(bars, count)
			g.storeChart(key, bars, st.name, 0)
			return bars, st.name, 0, nil
		}
		return nil, "", 0, fmt.Errorf("no chart source available")
	}

	// 首次或到期：并发探测所有支持图表的源，取最快成功结果。
	// 探测阶段全局串行，数据抓取阶段按 key 并发，避免 1800 只股票被全局锁串行拖到分钟级。
	g.probeMu.Lock()
	g.mu.RLock()
	probe := g.chartProbeAt.IsZero() || time.Since(g.chartProbeAt) >= chartProbeInterval
	g.mu.RUnlock()
	if probe {
		bars, src, latency, err := g.raceChart(code, period, count)
		if err == nil && len(bars) > 0 {
			g.mu.Lock()
			g.chartProbeAt = time.Now()
			g.mu.Unlock()
			g.probeMu.Unlock()
			g.storeChart(key, bars, src, latency)
			return bars, src, latency, nil
		}
		// 探测失败则退化为按已测延迟顺序尝试。
	}
	g.probeMu.Unlock()

	var errs []string
	for _, st := range g.orderedChartSources() {
		cs, ok := st.src.(source.ChartSource)
		if !ok {
			continue
		}
		bars, elapsed, err := st.fetchChart(cs, code, period, count)
		if err != nil || len(bars) == 0 {
			if err == nil {
				err = fmt.Errorf("empty result")
			}
			st.chartFailure(err)
			errs = append(errs, st.name+": "+err.Error())
			continue
		}
		st.chartSuccess(elapsed)
		bars = tailBars(bars, count)
		g.storeChart(key, bars, st.name, elapsed)
		return bars, st.name, elapsed, nil
	}
	if len(errs) == 0 {
		errs = []string{"no chart source available"}
	}
	return nil, "", 0, fmt.Errorf("all chart sources failed: %s", strings.Join(errs, "; "))
}

func (g *Gateway) chartKeyLock(key string) *sync.Mutex {
	v, _ := g.chartLocks.LoadOrStore(key, &sync.Mutex{})
	return v.(*sync.Mutex)
}

func (g *Gateway) hasChartSources() bool {
	for _, st := range g.sources {
		if _, ok := st.src.(source.ChartSource); ok {
			return true
		}
	}
	return false
}

func chartPriority(src source.Source) int {
	if p, ok := src.(source.ChartPriority); ok {
		return p.ChartPriority()
	}
	return 50
}

func (g *Gateway) cachedChart(key string, count int, ttl time.Duration) ([]model.Bar, string, time.Duration, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	c, ok := g.charts[key]
	if !ok || len(c.bars) == 0 || time.Since(c.at) >= ttl {
		return nil, "", 0, false
	}
	return tailBars(c.bars, count), c.source, c.latency, true
}

func (g *Gateway) storeChart(key string, bars []model.Bar, src string, latency time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.charts[key] = chartCache{bars: bars, at: time.Now(), source: src, latency: latency}
}

func tailBars(bars []model.Bar, count int) []model.Bar {
	if count > 0 && len(bars) > count {
		return bars[len(bars)-count:]
	}
	return bars
}

type chartResult struct {
	bars    []model.Bar
	source  string
	latency time.Duration
	err     error
}

// raceChart 并发请求最高优先级图表源，取第一个成功结果；其余结果丢弃但会记录延迟用于排序。
func (g *Gateway) raceChart(code, period string, count int) ([]model.Bar, string, time.Duration, error) {
	best := 1 << 30
	for _, st := range g.sources {
		if _, ok := st.src.(source.ChartSource); ok {
			if p := chartPriority(st.src); p < best {
				best = p
			}
		}
	}
	candidates := make([]*sourceState, 0, len(g.sources))
	for _, st := range g.sources {
		if _, ok := st.src.(source.ChartSource); ok && chartPriority(st.src) == best {
			candidates = append(candidates, st)
		}
	}
	if len(candidates) == 0 {
		return nil, "", 0, fmt.Errorf("no chart source")
	}
	ch := make(chan chartResult, len(candidates))
	for _, st := range candidates {
		go func(st *sourceState) {
			cs := st.src.(source.ChartSource)
			bars, elapsed, err := st.fetchChart(cs, code, period, count)
			if err == nil && len(bars) == 0 {
				err = fmt.Errorf("empty result")
			}
			if err != nil {
				st.chartFailure(err)
			} else {
				st.chartSuccess(elapsed)
			}
			ch <- chartResult{bars: bars, source: st.name, latency: elapsed, err: err}
		}(st)
	}
	var lastErr error
	for i := 0; i < len(candidates); i++ {
		r := <-ch
		if r.err == nil && len(r.bars) > 0 {
			return tailBars(r.bars, count), r.source, r.latency, nil
		}
		if r.err != nil {
			lastErr = r.err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("empty chart result")
	}
	return nil, "", 0, lastErr
}

func (g *Gateway) orderedChartSources() []*sourceState {
	now := time.Now()
	type ranked struct {
		st        *sourceState
		score     time.Duration
		available bool
		priority  int
	}
	items := make([]ranked, 0, len(g.sources))
	for _, st := range g.sources {
		if _, ok := st.src.(source.ChartSource); !ok {
			continue
		}
		score, available := st.chartSnapshot(now)
		items = append(items, ranked{st: st, score: score, available: available, priority: chartPriority(st.src)})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].available != items[j].available {
			return items[i].available
		}
		if items[i].priority != items[j].priority {
			return items[i].priority < items[j].priority
		}
		return items[i].score < items[j].score
	})
	out := make([]*sourceState, 0, len(items))
	for _, item := range items {
		out = append(out, item.st)
	}
	return out
}

func (s *sourceState) chartSnapshot(now time.Time) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.Before(s.chartCooldown) {
		return 0, false
	}
	score := s.chartEWMA
	if score <= 0 {
		score = 180 * time.Millisecond
	}
	if s.chartFailures > 0 {
		score += time.Duration(s.chartFailures) * 300 * time.Millisecond
	}
	return score, true
}

func (s *sourceState) chartSuccess(elapsed time.Duration) {
	if elapsed <= 0 {
		elapsed = time.Millisecond
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.chartEWMA <= 0 {
		s.chartEWMA = elapsed
	} else {
		s.chartEWMA = time.Duration(float64(s.chartEWMA)*0.6 + float64(elapsed)*0.4)
	}
	s.chartFailures = 0
	s.chartCooldown = time.Time{}
}

func (s *sourceState) chartFailure(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = err
	s.chartFailures++
	backoff := 10 * time.Second
	for i := 1; i < s.chartFailures && i < 4; i++ {
		backoff *= 2
	}
	if backoff > time.Minute {
		backoff = time.Minute
	}
	s.chartCooldown = time.Now().Add(backoff)
}

func (s *sourceState) fetchChart(cs source.ChartSource, code, period string, count int) ([]model.Bar, time.Duration, error) {
	start := time.Now()
	type result struct {
		bars    []model.Bar
		elapsed time.Duration
		err     error
	}
	ch := make(chan result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- result{elapsed: time.Since(start), err: fmt.Errorf("panic: %v", r)}
			}
		}()
		bars, err := cs.FetchChart(code, period, count)
		ch <- result{bars: bars, elapsed: time.Since(start), err: err}
	}()
	select {
	case r := <-ch:
		return r.bars, r.elapsed, r.err
	case <-time.After(chartAttemptTimeout):
		return nil, time.Since(start), fmt.Errorf("timeout after %s", chartAttemptTimeout)
	}
}

// Refresh 强制刷新行情缓存
func (g *Gateway) Refresh(codes []string) error {
	g.mu.Lock()
	g.quoteTime = time.Time{}
	g.mu.Unlock()
	_, err := g.GetQuotes(codes)
	return err
}

func quoteForCode(quotes map[string]model.Stock, code string) (model.Stock, bool) {
	if q, ok := quotes[code]; ok {
		return q, true
	}
	want := trimMarket(code)
	for k, q := range quotes {
		if trimMarket(k) == want {
			return q, true
		}
	}
	return model.Stock{}, false
}

func removeCodes(codes []string, found map[string]model.Stock) []string {
	out := codes[:0]
	for _, c := range codes {
		if _, ok := found[c]; !ok {
			out = append(out, c)
		}
	}
	return out
}

func uniqueCodes(codes []string) []string {
	seen := make(map[string]struct{}, len(codes))
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out
}

func trimMarket(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	return strings.TrimPrefix(strings.TrimPrefix(code, "sh"), "sz")
}
