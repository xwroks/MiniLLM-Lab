package sourcehealth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeHealth(t *testing.T) {
	t.Setenv("AIGULING_ALLOW_PRIVATE_EGRESS", "1")
	cases := []struct {
		name string
		code int
		want string
	}{
		{"ok", http.StatusOK, "ok"},
		{"degraded", http.StatusForbidden, "degraded"},
		{"error", http.StatusInternalServerError, "error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
			}))
			defer srv.Close()
			res := Probe(context.Background(), srv.URL, "/")
			if res.Health != tc.want {
				t.Fatalf("health=%q want=%q result=%+v", res.Health, tc.want, res)
			}
			if tc.want == "ok" && !res.OK {
				t.Fatalf("ok result should be OK: %+v", res)
			}
			if tc.want == "ok" && res.StatusCode != tc.code {
				t.Fatalf("status=%d want=%d", res.StatusCode, tc.code)
			}
		})
	}
}

func TestBuildURLValidation(t *testing.T) {
	good := []struct {
		endpoint string
		path     string
		want     string
	}{
		{"example.com", "/health", "https://example.com/health"},
		{"https://example.com/api", "health", "https://example.com/api/health"},
		{"https://example.com/api/", "/health", "https://example.com/api/health"},
	}
	for _, tc := range good {
		got, err := BuildURL(tc.endpoint, tc.path)
		if err != nil || got != tc.want {
			t.Fatalf("BuildURL(%q,%q)=%q,%v want %q", tc.endpoint, tc.path, got, err, tc.want)
		}
	}
	bad := []string{"file:///etc/passwd", "gopher://example.com", "http://127.0.0.1", "ftp://example.com"}
	for _, endpoint := range bad {
		if _, err := BuildURL(endpoint, ""); err == nil {
			t.Fatalf("应拒绝端点 %s", endpoint)
		}
	}
	if _, err := BuildURL("https://example.com", "https://evil.example"); err == nil {
		t.Fatal("应拒绝绝对探活路径")
	}
	if res := Probe(context.Background(), "", ""); res.Health != "error" {
		t.Fatalf("空端点应返回错误: %+v", res)
	}
}

func TestProbeRejectsPrivateAddressWhenNotAllowed(t *testing.T) {
	t.Setenv("AIGULING_ALLOW_PRIVATE_EGRESS", "0")
	res := Probe(context.Background(), "http://127.0.0.1:9/health", "")
	if res.Health != "error" || res.Error == "" {
		t.Fatalf("private endpoint should be rejected: %+v", res)
	}
}
