package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aiguling/pkg/auth"
	"aiguling/pkg/config"
	"aiguling/pkg/store"
)

func TestRegisterAttemptLimiterPerIP(t *testing.T) {
	old := registerAttempts
	registerAttempts = newLoginLimiter(registerMaxAttempts, registerAttemptLock)
	t.Cleanup(func() { registerAttempts = old })

	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/register", nil)
	req.RemoteAddr = "203.0.113.201:4321"
	for i := 0; i < registerMaxAttempts; i++ {
		if ok, _ := allowRegisterAttempt(req); !ok {
			t.Fatalf("第 %d 次注册尝试不应被限流", i+1)
		}
	}
	if ok, wait := allowRegisterAttempt(req); ok || wait <= 0 || wait > registerAttemptLock {
		t.Fatalf("达到阈值后应限流并返回合理等待时间: ok=%v wait=%s", ok, wait)
	}

	// 另一个来源 IP 不受影响。
	other := httptest.NewRequest(http.MethodPost, "http://example.test/api/register", nil)
	other.RemoteAddr = "203.0.113.202:4321"
	if ok, _ := allowRegisterAttempt(other); !ok {
		t.Fatal("不同来源 IP 应独立计数")
	}
}

func TestRegisterLimiterLockExpires(t *testing.T) {
	old := registerAttempts
	registerAttempts = newLoginLimiter(1, 5*time.Millisecond)
	t.Cleanup(func() { registerAttempts = old })
	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/register", nil)
	req.RemoteAddr = "203.0.113.203:4321"
	if ok, _ := allowRegisterAttempt(req); !ok {
		t.Fatal("首次尝试应允许")
	}
	if ok, _ := allowRegisterAttempt(req); ok {
		t.Fatal("达到阈值后应立即限流")
	}
	time.Sleep(15 * time.Millisecond)
	if ok, _ := allowRegisterAttempt(req); !ok {
		t.Fatal("锁定期结束后应恢复允许")
	}
}

func TestHandleRegisterRejectsAfterRateLimit(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "register_limit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.DefaultConfig()
	a := &app{
		db:     db,
		cfg:    &cfg,
		cfgMu:  &sync.RWMutex{},
		tokens: auth.NewTokenManager("register-limit-test", 1),
	}
	old := registerAttempts
	registerAttempts = newLoginLimiter(1, time.Minute)
	t.Cleanup(func() { registerAttempts = old })

	newReq := func(username string) *http.Request {
		body := `{"username":"` + username + `","password":"secret1","nickname":"测试"}`
		req := httptest.NewRequest(http.MethodPost, "/api/register", strings.NewReader(body))
		req.RemoteAddr = "203.0.113.211:4321"
		return req
	}
	rec := httptest.NewRecorder()
	a.handleRegister(rec, newReq("limit_first"))
	if rec.Code != http.StatusOK {
		t.Fatalf("首次注册 status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	a.handleRegister(rec, newReq("limit_second"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("超限注册 status=%d body=%s, want 429", rec.Code, rec.Body.String())
	}
	if _, err := db.GetUserByUsername("limit_second"); err == nil {
		t.Fatal("被限流的注册请求不应创建账号")
	}
}
