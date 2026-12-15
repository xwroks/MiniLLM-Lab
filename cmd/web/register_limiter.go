package main

import (
	"net/http"
	"time"
)

const (
	registerMaxAttempts = 10
	registerAttemptLock = 10 * time.Minute
)

// registerAttempts 按来源 IP 限制未认证注册请求频率，避免批量注册与用户名探测。
// 复用登录限流器实现；单进程内有效，重启后计数清零。
var registerAttempts = newLoginLimiter(registerMaxAttempts, registerAttemptLock)

// allowRegisterAttempt 记录一次注册尝试；达到阈值后返回需等待的时间。
func allowRegisterAttempt(r *http.Request) (bool, time.Duration) {
	key := "register:" + clientIP(r)
	if locked, wait := registerAttempts.check(key); locked {
		return false, wait
	}
	registerAttempts.fail(key)
	return true, 0
}
