package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlayerPageGzipETagAndNotModified(t *testing.T) {
	a := &app{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	a.handleIndex(rec, req)
	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", res.StatusCode)
	}
	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag")
	}
	if res.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding=%q, want gzip", res.Header.Get("Content-Encoding"))
	}
	zr, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	body, err := io.ReadAll(zr)
	_ = zr.Close()
	if err != nil {
		t.Fatalf("read gzip: %v", err)
	}
	bundle := buildPlayerPageBundle([]byte(renderPageTemplate(pageHTML)))
	if string(body) != string(bundle.HTML) {
		t.Fatal("gzip body does not match extracted player page")
	}
	if strings.Contains(string(body), "<style>") {
		t.Fatal("外部化后页面不应保留内联 style 块")
	}
	for _, want := range []string{
		`<link rel="stylesheet" href="/assets/player-`,
		`<script src="/assets/player-`,
	} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("外部化页面缺少资源引用：%q", want)
		}
	}
	csp := res.Header.Get("Content-Security-Policy")
	for _, want := range []string{
		"script-src 'self' 'unsafe-inline'",
		"style-src 'self' 'unsafe-inline'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
	} {
		if !strings.Contains(csp, want) {
			t.Fatalf("CSP 缺少 %q：%s", want, csp)
		}
	}

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("If-None-Match", etag)
	rec2 := httptest.NewRecorder()
	a.handleIndex(rec2, req2)
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("conditional status=%d, want 304", rec2.Code)
	}
	if rec2.Body.Len() != 0 {
		t.Fatalf("304 response must not have body, got %d bytes", rec2.Body.Len())
	}
	if strings.TrimSpace(rec2.Header().Get("ETag")) != etag {
		t.Fatal("304 must retain ETag")
	}
}

// 当前页面仍包含大量内联 onclick 与 style 属性，移除 CSP unsafe-inline 会破坏交互；
// 该测试记录现状，若未来完成内联事件/样式清理后可同步收紧 CSP。
func TestPlayerPageStillUsesInlineEventHandlers(t *testing.T) {
	raw := renderPageTemplate(pageHTML)
	if !strings.Contains(raw, "onclick=") || !strings.Contains(raw, `style="`) {
		t.Fatal("页面已无内联事件或样式属性，可评估移除 CSP unsafe-inline")
	}
}
