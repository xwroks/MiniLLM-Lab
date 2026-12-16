package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	requestIDHeader = "X-Request-ID"
	requestIDMinLen = 8
	requestIDMaxLen = 64
)

// latencyBucketBoundsMs 是固定延迟桶的上界（毫秒）；最后一个桶为所有超过最大上界的请求。
var latencyBucketBoundsMs = [...]int64{10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000}

// routeStat 保存单个路由的轻量运行指标；不引入第三方依赖，供管理端健康排查使用。
type routeStat struct {
	Requests     int64
	Errors       int64
	Slow         int64
	InFlight     int64
	TotalNs      int64
	MaxNs        int64
	LatencyCount [len(latencyBucketBoundsMs) + 1]int64
}

type routeMetrics struct {
	mu      sync.Mutex
	started time.Time
	routes  map[string]*routeStat
	slow    time.Duration
	now     func() time.Time
	logf    func(format string, args ...any)
}

func newRouteMetrics() *routeMetrics {
	return &routeMetrics{
		started: time.Now(),
		routes:  map[string]*routeStat{},
		slow:    1500 * time.Millisecond,
		now:     time.Now,
		logf:    log.Printf,
	}
}

type requestIDContextKey struct{}

// requestIDFromContext 返回本次 HTTP 请求的链路 ID（由指标中间件写入）。
func requestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	v, _ := ctx.Value(requestIDContextKey{}).(string)
	return v
}

var requestIDFallbackSeq atomic.Uint64

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err == nil {
		return hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("%x%x", time.Now().UnixNano(), requestIDFallbackSeq.Add(1))
}

// normalizeRequestID 仅接受 8..64 位字母、数字、点、下划线和连字符，避免日志注入与超长头部。
func normalizeRequestID(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) < requestIDMinLen || len(raw) > requestIDMaxLen {
		return "", false
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '.', c == '_', c == '-':
		default:
			return "", false
		}
	}
	return raw, true
}

func resolveRequestID(r *http.Request) string {
	if r != nil {
		for _, v := range r.Header.Values(requestIDHeader) {
			if id, ok := normalizeRequestID(v); ok {
				return id
			}
		}
	}
	return newRequestID()
}

func sanitizeLogValue(s string) string {
	if s == "" {
		return "-"
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			b.WriteByte('?')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func latencyBucketIndex(d time.Duration) int {
	for i, bound := range latencyBucketBoundsMs {
		if d <= time.Duration(bound)*time.Millisecond {
			return i
		}
	}
	return len(latencyBucketBoundsMs)
}

// percentileMs 从固定桶累计计数估算分位值（nearest-rank），返回命中桶的上界；
// 溢出桶使用本次观测到的最大耗时。桶边界估算不假设桶内分布。
func percentileMs(counts []int64, total int64, percent int, maxMs float64) float64 {
	if total <= 0 || percent <= 0 {
		return 0
	}
	rank := (total*int64(percent) + 99) / 100
	if rank < 1 {
		rank = 1
	}
	var cum int64
	for i, c := range counts {
		cum += c
		if cum >= rank {
			if i < len(latencyBucketBoundsMs) {
				return math.Round(float64(latencyBucketBoundsMs[i])*1000) / 1000
			}
			if maxMs > float64(latencyBucketBoundsMs[len(latencyBucketBoundsMs)-1]) {
				return math.Round(maxMs*1000) / 1000
			}
			return float64(latencyBucketBoundsMs[len(latencyBucketBoundsMs)-1])
		}
	}
	return float64(latencyBucketBoundsMs[len(latencyBucketBoundsMs)-1])
}

// middleware 记录请求计数、错误数、慢请求、平均/最大耗时、固定桶直方图与在途请求数，
// 并为每个请求生成/透传 X-Request-ID。不记录查询参数和用户身份，控制日志与指标基数。
func (m *routeMetrics) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := resolveRequestID(r)
		if r.Header == nil {
			r.Header = make(http.Header)
		}
		r.Header.Set(requestIDHeader, rid)
		r = r.WithContext(context.WithValue(r.Context(), requestIDContextKey{}, rid))
		w.Header().Set(requestIDHeader, rid)

		start := m.now()
		key := r.Method + " " + r.URL.Path
		m.mu.Lock()
		st := m.routes[key]
		if st == nil {
			st = &routeStat{}
			m.routes[key] = st
		}
		st.InFlight++
		m.mu.Unlock()

		rec := &statusResponseWriter{ResponseWriter: w}
		defer func() {
			dur := m.now().Sub(start)
			if dur < 0 {
				dur = 0
			}
			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			m.mu.Lock()
			st.InFlight--
			st.Requests++
			if status >= http.StatusBadRequest {
				st.Errors++
			}
			if dur >= m.slow {
				st.Slow++
			}
			st.TotalNs += dur.Nanoseconds()
			if ns := dur.Nanoseconds(); ns > st.MaxNs {
				st.MaxNs = ns
			}
			st.LatencyCount[latencyBucketIndex(dur)]++
			m.mu.Unlock()
			apiWindowTotal.Add(1)
			if status >= http.StatusInternalServerError {
				apiWindow5xx.Add(1)
			}
			if dur >= m.slow {
				m.logf("[慢请求] request_id=%s method=%s path=%s status=%d duration=%s", rid, sanitizeLogValue(r.Method), sanitizeLogValue(r.URL.Path), status, dur.Round(time.Millisecond))
			}
		}()
		next.ServeHTTP(rec, r)
	})
}

func (m *routeMetrics) snapshot() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	routes := make(map[string]any, len(m.routes))
	keys := make([]string, 0, len(m.routes))
	for k := range m.routes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		st := m.routes[k]
		avgMs := 0.0
		if st.Requests > 0 {
			avgMs = float64(st.TotalNs) / float64(st.Requests) / 1e6
		}
		maxMs := float64(st.MaxNs) / 1e6
		counts := append([]int64(nil), st.LatencyCount[:]...)
		bounds := append([]int64(nil), latencyBucketBoundsMs[:]...)
		routes[k] = map[string]any{
			"requests":          st.Requests,
			"errors":            st.Errors,
			"slow":              st.Slow,
			"in_flight":         st.InFlight,
			"avg_ms":            avgMs,
			"max_ms":            maxMs,
			"p50_ms":            percentileMs(counts, st.Requests, 50, maxMs),
			"p95_ms":            percentileMs(counts, st.Requests, 95, maxMs),
			"p99_ms":            percentileMs(counts, st.Requests, 99, maxMs),
			"latency_bounds_ms": bounds,
			"latency_counts":    counts,
		}
	}
	return map[string]any{
		"uptime_sec": int64(time.Since(m.started).Seconds()),
		"goroutines": runtime.NumGoroutine(),
		"routes":     routes,
	}
}

func (m *routeMetrics) reset() {
	m.mu.Lock()
	m.routes = map[string]*routeStat{}
	m.started = time.Now()
	m.mu.Unlock()
}

// statusResponseWriter 捕获响应状态码，并通过 Unwrap 保留 http.ResponseController 能力。
type statusResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusResponseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusResponseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

var serverMetrics = newRouteMetrics()

// withRouteMetrics 使用进程级指标收集器包装 HTTP 入口。
func withRouteMetrics(next http.Handler) http.Handler {
	return serverMetrics.middleware(next)
}

// handleAdminMetrics 暴露进程内路由指标，供管理端健康排查；必须置于管理端鉴权守卫之后。
func handleAdminMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, serverMetrics.snapshot())
}
