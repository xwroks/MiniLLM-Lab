package main

import (
	"sync"
	"time"
)

// manualPlanSlots 限制玩家手动触发的 AI 预览并发，避免占满后台建议/自动执行的重型计划槽位导致互相饿死。
var manualPlanSlots = make(chan struct{}, 2)

// cooldownLimiter 是按用户计的最低间隔，用于限制会触发 LLM / 全市场扫描 / 外部抓取的人工入口。
// 只记录“被允许执行”的时间点；被拒绝的请求不会延长下一次可执行时间。
type cooldownLimiter struct {
	mu   sync.Mutex
	last map[int64]time.Time
}

func newCooldownLimiter() *cooldownLimiter {
	return &cooldownLimiter{last: map[int64]time.Time{}}
}

func (l *cooldownLimiter) allow(uid int64, interval time.Duration) bool {
	if l == nil || interval <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if last, ok := l.last[uid]; ok && now.Sub(last) < interval {
		return false
	}
	l.last[uid] = now
	return true
}

func (l *cooldownLimiter) reset(uid int64) {
	if l == nil {
		return
	}
	l.mu.Lock()
	delete(l.last, uid)
	l.mu.Unlock()
}

var (
	previewLimiter            = newCooldownLimiter()
	autoRunLimiter            = newCooldownLimiter()
	opportunityRefreshLimiter = newCooldownLimiter()
	newsForceLimiter          = newCooldownLimiter()
	newsTranslateLimiter      = newCooldownLimiter()
	backtestLimiter           = newCooldownLimiter()
	interactAskLimiter        = newCooldownLimiter()
)
