package main

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthCookieIsHttpOnlyAndStrict(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "http://example.test/api/login", nil)
	setAuthCookie(rr, req, playerCookie, "tok-123", 8)
	res := rr.Result()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies=%d", len(cookies))
	}
	c := cookies[0]
	if c.Name != playerCookie || c.Value != "tok-123" {
		t.Fatalf("cookie=%+v", c)
	}
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie flags=httpOnly:%v sameSite:%v", c.HttpOnly, c.SameSite)
	}
	if c.Secure {
		t.Fatal("http 请求不应设置 Secure，否则本地调试无法回传")
	}
	if c.MaxAge != 8*3600 {
		t.Fatalf("maxAge=%d", c.MaxAge)
	}
}

func TestAuthCookieSecureUnderTLS(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "https://example.test/api/login", nil)
	req.TLS = &tls.ConnectionState{}
	setAuthCookie(rr, req, adminCookie, "tok-456", 8)
	c := rr.Result().Cookies()[0]
	if !c.Secure {
		t.Fatal("HTTPS 下 Cookie 必须带 Secure")
	}
}

func TestClearAuthCookieExpires(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "http://example.test/api/logout", nil)
	clearAuthCookie(rr, req, playerCookie)
	c := rr.Result().Cookies()[0]
	if c.MaxAge >= 0 || c.Value != "" || !c.HttpOnly {
		t.Fatalf("clear cookie=%+v", c)
	}
}

func TestAuthTokenPrefersCookieOverHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "http://example.test/api/me", nil)
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: "cookie-token"})
	req.Header.Set("X-Auth-Token", "header-token")
	if got := authTokenFromRequest(req, playerCookie); got != "cookie-token" {
		t.Fatalf("got=%q", got)
	}
	req2 := httptest.NewRequest("GET", "http://example.test/api/me", nil)
	req2.Header.Set("X-Auth-Token", "header-token")
	if got := authTokenFromRequest(req2, playerCookie); got != "header-token" {
		t.Fatalf("header fallback got=%q", got)
	}
}
