package main

import (
	"strings"
	"sync"
	"time"
)

const (
	adminLoginMaxFails = 5
	adminLoginWindow   = 10 * time.Minute
	adminLoginLock     = 15 * time.Minute
)

type adminLoginAttempt struct {
	fails       int
	lastFail    time.Time
	lockedUntil time.Time
}

// adminLoginLimiter 是单进程内的账号级登录失败限流器。
// 计数键只用用户名（忽略大小写），不区分来源 IP，实现同一账号在任一客户端失败都累计。
type adminLoginLimiter struct {
	mu       sync.Mutex
	attempts map[string]*adminLoginAttempt
}

func newAdminLoginLimiter() *adminLoginLimiter {
	return &adminLoginLimiter{attempts: map[string]*adminLoginAttempt{}}
}

func loginKey(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func (l *adminLoginLimiter) check(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.attempts[key]
	if a == nil {
		return false, 0
	}
	now := time.Now()
	if a.lockedUntil.After(now) {
		return true, time.Until(a.lockedUntil)
	}
	if !a.lastFail.IsZero() && now.Sub(a.lastFail) > adminLoginWindow {
		delete(l.attempts, key)
	}
	return false, 0
}

func (l *adminLoginLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	a := l.attempts[key]
	if a == nil {
		a = &adminLoginAttempt{}
		l.attempts[key] = a
	}
	// 超过观察窗口后重新计数，避免旧失败永久累积。
	if !a.lastFail.IsZero() && now.Sub(a.lastFail) > adminLoginWindow {
		a.fails = 0
	}
	a.fails++
	a.lastFail = now
	if a.fails >= adminLoginMaxFails {
		a.lockedUntil = now.Add(adminLoginLock)
	}
	// 防止异常请求把内存打满；清理过期记录。
	if len(l.attempts) > 10000 {
		for k, v := range l.attempts {
			if v.lockedUntil.Before(now) && now.Sub(v.lastFail) > adminLoginWindow {
				delete(l.attempts, k)
			}
		}
	}
}

func (l *adminLoginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
