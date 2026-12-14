package main

import (
	"aiguling/pkg/config"
	"aiguling/pkg/risk"
)

// config 返回当前配置的深拷贝，避免请求副本/后台协程读取到正在被修改的 slice。
func (a *app) config() config.Config {
	a.cfgMu.RLock()
	defer a.cfgMu.RUnlock()
	return a.cfg.Clone()
}

// setConfig 原子替换配置快照。调用方负责持久化与通知 engine.Manager。
func (a *app) setConfig(c config.Config) {
	a.cfgMu.Lock()
	*a.cfg = c.Clone()
	a.cfgMu.Unlock()
}

// applyRuntimeConfig 将一个配置快照同步到所有常驻子系统：
// 配置副本、全局配置、用户循环、订单网关、风险单位缓存。
func (a *app) applyRuntimeConfig(c config.Config) {
	a.setConfig(c)
	config.SetGlobal(c)
	a.mgr.SetConfig(c)
	if a.orders != nil {
		a.orders.SetConfig(c.EffectiveGame(), c.EffectiveExecution())
		a.orders.SetPortfolioLimits(risk.PortfolioLimitsFromConfig(c))
	}
	if a.riskUnit != nil {
		a.riskUnit.SetConfig(strategyParamsFor(c))
	}
}

func (a *app) effectivePool() []string {
	return a.config().EffectivePool()
}
