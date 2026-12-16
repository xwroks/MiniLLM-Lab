package gateway

import (
	"math"
	"sync"
	"time"

	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
)

// 免费行情源的预算与协同参数。
const (
	// 单源稳态预算 2 QPS、突发 4 次。免费源普遍在 3~5 QPS 触发限流或封 IP。
	sourceQPS   = 2.0
	sourceBurst = 4.0
	// 粘性阈值：候选源需比当前在用的源快 30% 以上才夺位，避免逐次抖动着换源。
	stickyFactor = 1.3
	// 兜底快照的最大陈旧时间，超过后宁可直接报错也不返回过期价格。
	maxStaleAge = 15 * time.Minute
	// 仅剩最后一个可用源时，允许为等预算令牌付出的最长时间。
	lastSourceWait = 400 * time.Millisecond
	// 单只行情合法性阈值：A 股主板 10%、创业板/科创板 20%、北交所 30%，留 1 个点容差。
	maxDailyMovePct = 31.0
	// 价格与当日高低价的允许偏离，容忍上游高低价更新滞后。
	highLowTolerance = 0.02
)

// tokenBucket 是单源的令牌桶，用于把并发请求摊平成可控的调用频率。
type tokenBucket struct {
	tokens float64
	last   time.Time
}

// gatewayPolicy 集中管理三件事：单源预算、选源粘性、失败兜底快照。
type gatewayPolicy struct {
	mu         sync.Mutex
	buckets    map[string]*tokenBucket
	sticky     string
	lastGood   map[string]model.Stock
	lastGoodAt time.Time
	staleHits  int
}

func newPolicy() *gatewayPolicy {
	return &gatewayPolicy{buckets: map[string]*tokenBucket{}}
}

// take 申请一次调用预算。lastAvailable 表示当前源是最后一个可尝试的来源：
// 此时允许短暂等待令牌，否则直接跳过，把机会让给下一源。
func (p *gatewayPolicy) take(name string, lastAvailable bool) bool {
	now := time.Now()
	p.mu.Lock()
	b, ok := p.buckets[name]
	if !ok {
		b = &tokenBucket{tokens: sourceBurst, last: now}
		p.buckets[name] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.last = now
	if elapsed > 0 {
		b.tokens = math.Min(sourceBurst, b.tokens+elapsed*sourceQPS)
	}
	if b.tokens >= 1 {
		b.tokens--
		p.mu.Unlock()
		return true
	}
	need := (1 - b.tokens) / sourceQPS
	p.mu.Unlock()

	if !lastAvailable {
		return false
	}
	wait := time.Duration(need * float64(time.Second))
	if wait > lastSourceWait {
		return false
	}
	time.Sleep(wait)

	p.mu.Lock()
	b.tokens = 0
	b.last = time.Now()
	p.mu.Unlock()
	return true
}

// markSticky 记录最近一次真正服务成功的来源。
func (p *gatewayPolicy) markSticky(name string) {
	p.mu.Lock()
	p.sticky = name
	p.mu.Unlock()
}

// currentSticky 返回当前在用的来源名。
func (p *gatewayPolicy) currentSticky() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.sticky
}

// remember 保存最近一次完整成功的行情快照，供全源失败时兜底。
func (p *gatewayPolicy) remember(quotes map[string]model.Stock) {
	if len(quotes) == 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.lastGood == nil {
		p.lastGood = map[string]model.Stock{}
	}
	for k, v := range quotes {
		p.lastGood[k] = v
	}
	p.lastGoodAt = time.Now()
}

// stale 返回仍在容忍期内的历史快照，只读取请求里存在的代码。
func (p *gatewayPolicy) stale(codes []string) (map[string]model.Stock, time.Time, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.lastGood) == 0 || p.lastGoodAt.IsZero() {
		return nil, time.Time{}, false
	}
	if time.Since(p.lastGoodAt) > maxStaleAge {
		return nil, time.Time{}, false
	}
	out := make(map[string]model.Stock, len(codes))
	for _, c := range codes {
		if q, ok := p.lastGood[c]; ok {
			out[c] = q
			continue
		}
		for k, q := range p.lastGood {
			if trimMarket(k) == trimMarket(c) {
				out[c] = q
				break
			}
		}
	}
	if len(out) == 0 {
		return nil, time.Time{}, false
	}
	p.staleHits++
	return out, p.lastGoodAt, true
}

// saneQuote 判断单只行情是否可信（按 q.Code 识别品种/板块）。
func saneQuote(q model.Stock) bool {
	return saneQuoteFor(q.Code, q)
}

// saneQuoteFor 判断单只行情是否可信。价格缺失、相对昨收的涨跌幅越界、
// 或与当日高低价明显矛盾时判为脏数据，交由下一源复核。
// 常规容差 31% 覆盖主板/创业板/科创板/北交所；可转债上市首日 ±57.3%/-43.3%
// 需按品种幅度放宽，避免把首日真实波动误判为脏数据。
func saneQuoteFor(code string, q model.Stock) bool {
	if q.Price <= 0 {
		return false
	}
	if q.PrevClose > 0 {
		move := (q.Price/q.PrevClose - 1) * 100
		if code == "" {
			code = q.Code
		}
		tol := maxDailyMovePct
		if move >= 0 {
			if lim := instrument.LimitPctFor(code, q.Name)*100 + 1; lim > tol {
				tol = lim
			}
		} else {
			if lim := instrument.LimitPctDownFor(code, q.Name)*100 + 1; lim > tol {
				tol = lim
			}
		}
		if math.Abs(move) > tol {
			return false
		}
	}
	if q.Low > 0 && q.Price < q.Low*(1-highLowTolerance) {
		return false
	}
	if q.High > 0 && q.Price > q.High*(1+highLowTolerance) {
		return false
	}
	return true
}

// keepSane 过滤掉脏数据，返回可用条数与剔除条数。
func keepSane(in map[string]model.Stock) (map[string]model.Stock, int) {
	out := make(map[string]model.Stock, len(in))
	rejected := 0
	for k, v := range in {
		if saneQuoteFor(k, v) {
			out[k] = v
			continue
		}
		rejected++
	}
	return out, rejected
}
