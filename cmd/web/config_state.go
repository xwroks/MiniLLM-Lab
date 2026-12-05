package main

import (
	"aiguling/pkg/config"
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

func (a *app) effectivePool() []string {
	return a.config().EffectivePool()
}
