package main

import (
	"sync"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/strategy"
)

// strategyParamsFor 把全局配置折算成策略参数（仅风险单位相关项）。
func strategyParamsFor(cfg config.Config) strategy.Config {
	sc := strategy.DefaultConfig()
	if cfg.AI.ATRStopMult > 0 {
		sc.ATRStopMult = cfg.AI.ATRStopMult
	}
	return sc
}

// riskUnitCache 提供按代码的止损距离（ATR 口径），供 6R 在险与回撤减半统一风险单位。
// 结果缓存 10 分钟，缺失/失败返回 0（调用方回落到阈值默认 8%）。
type riskUnitCache struct {
	mu    sync.Mutex
	gw    *gateway.Gateway
	cfg   strategy.Config
	ttl   time.Duration
	items map[string]riskUnitItem
}

type riskUnitItem struct {
	v  float64
	at time.Time
}

func newRiskUnitCache(gw *gateway.Gateway, cfg strategy.Config) *riskUnitCache {
	return &riskUnitCache{gw: gw, cfg: cfg, ttl: 10 * time.Minute, items: map[string]riskUnitItem{}}
}

// SetConfig 应用新的策略参数（ATRStopMult / MaxATRPct）。参数变化会清空缓存。
func (c *riskUnitCache) SetConfig(cfg strategy.Config) {
	c.mu.Lock()
	if cfg.ATRStopMult != c.cfg.ATRStopMult || cfg.MaxATRPct != c.cfg.MaxATRPct {
		c.items = map[string]riskUnitItem{}
	}
	c.cfg = cfg
	c.mu.Unlock()
}

// Get 返回该代码的止损距离（小数），0 表示无法估算。
func (c *riskUnitCache) Get(code string) float64 {
	if code == "" {
		return 0
	}
	c.mu.Lock()
	if it, ok := c.items[code]; ok && time.Since(it.at) < c.ttl {
		c.mu.Unlock()
		return it.v
	}
	cfg := c.cfg
	c.mu.Unlock()

	bars, err := c.gw.GetBars(code, 60)
	var v float64
	if err == nil && len(bars) > 15 {
		v = strategy.StopDistancePercent(bars, cfg)
	}
	c.mu.Lock()
	c.items[code] = riskUnitItem{v: v, at: time.Now()}
	// 简单容量控制，避免长跑内存无限增长。
	if len(c.items) > 4000 {
		cut := time.Now().Add(-c.ttl)
		for k, it := range c.items {
			if it.at.Before(cut) {
				delete(c.items, k)
			}
		}
	}
	c.mu.Unlock()
	return v
}

// Snapshot 返回缓存条目数（运维指标用）。
func (c *riskUnitCache) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}
