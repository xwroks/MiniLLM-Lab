package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRouteMetricsMiddlewareRecordsStatusAndLatency(t *testing.T) {
	m := newRouteMetrics()
	m.slow = 15 * time.Millisecond
	handler := m.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(25 * time.Millisecond)
		}
		if r.URL.Path == "/err" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ok?token=secret", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ok status=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/slow", nil))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/err", nil))

	snap := m.snapshot()
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Goroutines int `json:"goroutines"`
		Routes     map[string]struct {
			Requests int64   `json:"requests"`
			Errors   int64   `json:"errors"`
			Slow     int64   `json:"slow"`
			InFlight int64   `json:"in_flight"`
			AvgMs    float64 `json:"avg_ms"`
			MaxMs    float64 `json:"max_ms"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Goroutines <= 0 {
		t.Fatal("goroutines 应大于 0")
	}
	if got := parsed.Routes["GET /ok"].Requests; got != 1 {
		t.Fatalf("GET /ok requests=%d", got)
	}
	if got := parsed.Routes["GET /slow"]; got.Requests != 1 || got.Slow != 1 || got.MaxMs < 20 {
		t.Fatalf("慢请求指标异常: %+v", got)
	}
	if got := parsed.Routes["POST /err"]; got.Requests != 1 || got.Errors != 1 {
		t.Fatalf("错误请求指标异常: %+v", got)
	}
	// 查询参数不进入指标键，避免高基数与敏感信息进入观测数据。
	if _, ok := parsed.Routes["GET /ok?token=secret"]; ok {
		t.Fatal("指标键不应包含查询参数")
	}
}

func TestRouteMetricsReset(t *testing.T) {
	m := newRouteMetrics()
	h := m.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	if len(m.snapshot()["routes"].(map[string]any)) != 1 {
		t.Fatal("应有 1 条路由指标")
	}
	m.reset()
	if len(m.snapshot()["routes"].(map[string]any)) != 0 {
		t.Fatal("reset 后路由指标应清空")
	}
}

func TestAdminMetricsHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	handleAdminMetrics(rec, httptest.NewRequest(http.MethodGet, "/api/admin/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status=%d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"routes"`) || !strings.Contains(body, `"goroutines"`) {
		t.Fatalf("指标响应缺少字段: %s", body)
	}
	rec = httptest.NewRecorder()
	handleAdminMetrics(rec, httptest.NewRequest(http.MethodPost, "/api/admin/metrics", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d, want 405", rec.Code)
	}
}

func TestRouteMetricsHistogramAndPercentiles(t *testing.T) {
	m := newRouteMetrics()
	m.slow = time.Hour
	m.logf = func(string, ...any) {}

	// 100 次请求：50 次 5ms、25 次 30ms、20 次 300ms、5 次 15s。
	durations := make([]time.Duration, 0, 100)
	for i := 0; i < 50; i++ {
		durations = append(durations, 5*time.Millisecond)
	}
	for i := 0; i < 25; i++ {
		durations = append(durations, 30*time.Millisecond)
	}
	for i := 0; i < 20; i++ {
		durations = append(durations, 300*time.Millisecond)
	}
	for i := 0; i < 5; i++ {
		durations = append(durations, 15*time.Second)
	}
	base := time.Now()
	times := make([]time.Time, 0, len(durations)*2)
	cur := time.Duration(0)
	for _, d := range durations {
		times = append(times, base.Add(cur))
		cur += d
		times = append(times, base.Add(cur))
	}
	var mu sync.Mutex
	idx := 0
	m.now = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		if idx >= len(times) {
			return base
		}
		v := times[idx]
		idx++
		return v
	}
	h := m.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for range durations {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/hist", nil))
	}

	raw, err := json.Marshal(m.snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Routes map[string]struct {
			Requests        int64   `json:"requests"`
			AvgMs           float64 `json:"avg_ms"`
			MaxMs           float64 `json:"max_ms"`
			P50Ms           float64 `json:"p50_ms"`
			P95Ms           float64 `json:"p95_ms"`
			P99Ms           float64 `json:"p99_ms"`
			LatencyBoundsMs []int64 `json:"latency_bounds_ms"`
			LatencyCounts   []int64 `json:"latency_counts"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	r := parsed.Routes["GET /hist"]
	if r.Requests != 100 {
		t.Fatalf("requests=%d, want 100", r.Requests)
	}
	if r.AvgMs != 820 {
		t.Fatalf("avg_ms=%v, want 820", r.AvgMs)
	}
	if r.MaxMs != 15000 {
		t.Fatalf("max_ms=%v, want 15000", r.MaxMs)
	}
	if r.P50Ms != 10 || r.P95Ms != 500 || r.P99Ms != 15000 {
		t.Fatalf("percentiles p50=%v p95=%v p99=%v, want 10/500/15000", r.P50Ms, r.P95Ms, r.P99Ms)
	}
	wantBounds := []int64{10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000}
	wantCounts := []int64{50, 0, 25, 0, 0, 20, 0, 0, 0, 0, 5}
	if fmt.Sprint(r.LatencyBoundsMs) != fmt.Sprint(wantBounds) {
		t.Fatalf("bounds=%v, want %v", r.LatencyBoundsMs, wantBounds)
	}
	if fmt.Sprint(r.LatencyCounts) != fmt.Sprint(wantCounts) {
		t.Fatalf("counts=%v, want %v", r.LatencyCounts, wantCounts)
	}
}

func TestRequestIDMiddlewareReuseGenerateAndReject(t *testing.T) {
	m := newRouteMetrics()
	m.slow = time.Hour
	m.logf = func(string, ...any) {}

	var gotHeader, gotCtx string
	h := m.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get(requestIDHeader)
		gotCtx = requestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/rid", nil)
	req.Header.Set(requestIDHeader, "client-req-12345")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if gotHeader != "client-req-12345" || gotCtx != "client-req-12345" || rec.Header().Get(requestIDHeader) != "client-req-12345" {
		t.Fatalf("valid 请求 ID 未透传: handler=%q ctx=%q resp=%q", gotHeader, gotCtx, rec.Header().Get(requestIDHeader))
	}

	for _, bad := range []string{
		"short", "bad id with space", "abc\r\nX-Evil: 1", strings.Repeat("a", requestIDMaxLen+1),
	} {
		gotHeader, gotCtx = "", ""
		req := httptest.NewRequest(http.MethodGet, "/rid", nil)
		req.Header.Set(requestIDHeader, bad)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		generated := rec.Header().Get(requestIDHeader)
		if generated == "" || generated == strings.TrimSpace(bad) {
			t.Fatalf("非法请求 ID %q 未被替换: generated=%q", bad, generated)
		}
		if _, ok := normalizeRequestID(generated); !ok {
			t.Fatalf("生成的请求 ID 格式非法: %q", generated)
		}
		if gotHeader != generated || gotCtx != generated {
			t.Fatalf("生成请求 ID 未传入下游: header=%q ctx=%q want=%q", gotHeader, gotCtx, generated)
		}
	}

	// 未提供请求 ID 时自动生成。
	gotHeader, gotCtx = "", ""
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/rid", nil))
	generated := rec.Header().Get(requestIDHeader)
	if generated == "" || gotHeader != generated || gotCtx != generated || generated == "short" {
		t.Fatalf("自动生成请求 ID 异常: resp=%q header=%q ctx=%q", generated, gotHeader, gotCtx)
	}
}

func TestSlowRequestLogIncludesRequestID(t *testing.T) {
	m := newRouteMetrics()
	m.slow = 100 * time.Millisecond
	var logs []string
	m.logf = func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	}
	base := time.Now()
	calls := 0
	m.now = func() time.Time {
		calls++
		if calls == 1 {
			return base
		}
		return base.Add(250 * time.Millisecond)
	}
	h := m.middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	req := httptest.NewRequest(http.MethodPost, "/slow-path?secret=1", nil)
	req.Header.Set(requestIDHeader, "rid-slow-123456")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if len(logs) != 1 {
		t.Fatalf("slow logs=%d, want 1: %v", len(logs), logs)
	}
	line := logs[0]
	for _, want := range []string{
		"[慢请求]", "request_id=rid-slow-123456", "method=POST", "path=/slow-path",
		"status=201", "duration=250ms",
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("slow log missing %q: %s", want, line)
		}
	}
	if strings.Contains(line, "secret=1") {
		t.Fatalf("slow log 不应记录查询参数: %s", line)
	}
}

func TestSanitizeLogValueReplacesControlChars(t *testing.T) {
	if got := sanitizeLogValue("ok\nnext\r\t"); got != "ok?next??" {
		t.Fatalf("sanitizeLogValue=%q", got)
	}
	if got := sanitizeLogValue(""); got != "-" {
		t.Fatalf("empty sanitizeLogValue=%q", got)
	}
}
