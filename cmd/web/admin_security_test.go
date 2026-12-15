package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminMutationOriginAllowed(t *testing.T) {
	newReq := func(origin, site string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "http://admin.test:8900/api/admin/v46/users", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		return req
	}
	if !adminMutationOriginAllowed(newReq("http://admin.test:8900", "same-origin")) {
		t.Fatal("same-origin mutation was rejected")
	}
	if adminMutationOriginAllowed(newReq("http://admin.test:8800", "same-site")) {
		t.Fatal("same-site cross-port mutation must be rejected")
	}
	if adminMutationOriginAllowed(newReq("https://evil.test", "cross-site")) {
		t.Fatal("cross-site mutation must be rejected")
	}
	if !adminMutationOriginAllowed(newReq("", "")) {
		t.Fatal("headerless non-browser client should remain usable")
	}
}

func TestAdminMutationOriginAllowsPublicAdminURL(t *testing.T) {
	t.Setenv("AIGULING_ADMIN_PUBLIC_URL", "https://admin.example.test")
	req := httptest.NewRequest(http.MethodPost, "http://internal:8900/api/admin/v46/users", nil)
	req.Header.Set("Origin", "https://admin.example.test")
	if !adminMutationOriginAllowed(req) {
		t.Fatal("configured public admin origin must be accepted")
	}
}

func TestClientIPIgnoresUntrustedForwardedFor(t *testing.T) {
	t.Setenv("AIGULING_TRUSTED_PROXIES", "")
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v46/audit", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.77")
	if got := clientIP(req); got != "203.0.113.5" {
		t.Fatalf("clientIP=%q, want direct peer", got)
	}
}

func TestClientIPTrustedProxyChain(t *testing.T) {
	t.Setenv("AIGULING_TRUSTED_PROXIES", "127.0.0.1,10.0.0.0/8")
	req := httptest.NewRequest(http.MethodGet, "/api/admin/v46/audit", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.10, 10.1.2.3")
	if got := clientIP(req); got != "198.51.100.10" {
		t.Fatalf("clientIP=%q, want leftmost untrusted client", got)
	}
}

func TestAdminPageGzipAndETag(t *testing.T) {
	a := &app{}
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	a.handleAdminIndex(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("status=%d encoding=%q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	_ = zr.Close()
	if !strings.Contains(string(body), "AI股灵 · 管理端") {
		t.Fatal("decompressed admin page is unexpected")
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	req2 := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req2.Header.Set("If-None-Match", etag)
	rec2 := httptest.NewRecorder()
	a.handleAdminIndex(rec2, req2)
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("conditional GET status=%d, want 304", rec2.Code)
	}
}
