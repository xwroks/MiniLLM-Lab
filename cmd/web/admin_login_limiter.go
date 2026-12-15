package main

import (
	"strings"
	"sync"
	"time"
)

const (
	adminLoginMaxFails   = 5
	adminLoginIPMaxFails = 30
	adminLoginLock       = 15 * time.Minute
)

type adminLoginAttempt struct {
	fails       int
	lockedUntil time.Time
}

// adminLoginLimiter 是单进程内的账号级登录失败限流器。
// 计数键只用用户名（忽略大小写），不区分来源 IP，实现同一账号在任一客户端失败都累计。
type adminLoginLimiter struct {
	mu       sync.Mutex
	attempts map[string]*adminLoginAttempt
	maxFails int
	lock     time.Duration
}

func newAdminLoginLimiter() *adminLoginLimiter {
	return newLoginLimiter(adminLoginMaxFails, adminLoginLock)
}

func newAdminLoginIPLimiter() *adminLoginLimiter {
	return newLoginLimiter(adminLoginIPMaxFails, adminLoginLock)
}

func newLoginLimiter(maxFails int, lock time.Duration) *adminLoginLimiter {
	if maxFails < 1 {
		maxFails = 1
	}
	if lock <= 0 {
		lock = time.Minute
	}
	return &adminLoginLimiter{attempts: map[string]*adminLoginAttempt{}, maxFails: maxFails, lock: lock}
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
	// 锁定期已结束则从头计数；失败次数在成功登录前持续累计。
	if !a.lockedUntil.IsZero() {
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
	a.fails++
	if a.fails >= l.maxFails {
		a.lockedUntil = now.Add(l.lock)
	}
	// 防止异常请求把内存打满；清理已结束锁定的记录。
	if len(l.attempts) > 10000 {
		for k, v := range l.attempts {
			if !v.lockedUntil.IsZero() && !v.lockedUntil.After(now) {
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
