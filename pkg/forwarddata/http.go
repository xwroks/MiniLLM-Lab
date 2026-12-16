package forwarddata

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter 是进程内全局节拍限速器：任意连续请求起点间隔 ≥ interval（≤2 QPS）。
type RateLimiter struct {
	mu       sync.Mutex
	next     time.Time
	interval time.Duration
}

// NewRateLimiter 按 QPS 构造限速器；qps<=0 取默认 2；>2 拒绝。
func NewRateLimiter(qps float64) (*RateLimiter, error) {
	if qps <= 0 {
		qps = DefaultQPS
	}
	if qps > MaxQPS+1e-9 {
		return nil, fmt.Errorf("forwarddata: qps %.2f 超过源上限 %.1f", qps, MaxQPS)
	}
	return &RateLimiter{interval: time.Duration(float64(time.Second) / qps)}, nil
}

// Wait 阻塞到下一个可用时间片或 ctx 取消。
func (l *RateLimiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	slot := l.next
	if slot.Before(now) {
		slot = now
	}
	l.next = slot.Add(l.interval)
	l.mu.Unlock()

	wait := time.Until(slot)
	if wait <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// NormalizeQPSWorkers 校验并归一化限速/并发配置；并发上限 2、QPS 上限 2。
func NormalizeQPSWorkers(qps float64, workers int) (float64, int, error) {
	if qps <= 0 {
		qps = DefaultQPS
	}
	if qps > MaxQPS+1e-9 {
		return 0, 0, fmt.Errorf("forwarddata: qps %.2f 超过免费源上限 %.1f", qps, MaxQPS)
	}
	if workers <= 0 {
		workers = DefaultWorkers
	}
	if workers > MaxWorkers {
		return 0, 0, fmt.Errorf("forwarddata: workers %d 超过上限 %d", workers, MaxWorkers)
	}
	return qps, workers, nil
}

// DefaultUA 是采集器 User-Agent。
const DefaultUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) AIguLing-ForwardData/1.0"

// Fetcher 封装 HTTP 抓取：限速 + 重试退避 + 原始响应 SHA-256。
type Fetcher struct {
	Client      *http.Client
	Limiter     *RateLimiter
	MaxAttempts int
	RetryBase   time.Duration
	MaxBody     int64
	Logf        func(format string, args ...any)
}

// NewFetcher 构造抓取器（qps ≤2、尝试 3 次、退避 0.5s/1s/2s、单响应 ≤16MB）。
func NewFetcher(qps float64, maxAttempts int) (*Fetcher, error) {
	lim, err := NewRateLimiter(qps)
	if err != nil {
		return nil, err
	}
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	return &Fetcher{
		Client:      &http.Client{Timeout: 15 * time.Second},
		Limiter:     lim,
		MaxAttempts: maxAttempts,
		RetryBase:   500 * time.Millisecond,
		MaxBody:     16 << 20,
		Logf:        func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) },
	}, nil
}

// FetchResult 是一次成功抓取的结果（含原始响应 SHA-256）。
type FetchResult struct {
	Body     []byte
	Status   int
	SHA256   string
	Attempts int
	URL      string
	Elapsed  time.Duration
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Get 带重试的 GET（每次尝试前限速）。429/5xx/网络错误/EOF 重试；其余非 200 不重试。
func (f *Fetcher) Get(ctx context.Context, rawURL string, headers map[string]string) (FetchResult, error) {
	if f.Client == nil {
		f.Client = &http.Client{Timeout: 15 * time.Second}
	}
	if f.MaxAttempts <= 0 {
		f.MaxAttempts = 3
	}
	if f.RetryBase <= 0 {
		f.RetryBase = 500 * time.Millisecond
	}
	if f.MaxBody <= 0 {
		f.MaxBody = 16 << 20
	}
	start := time.Now()
	var lastErr error
	var lastStatus int
	for attempt := 1; attempt <= f.MaxAttempts; attempt++ {
		if attempt > 1 {
			backoff := f.RetryBase * time.Duration(1<<(attempt-2))
			if backoff > 4*time.Second {
				backoff = 4 * time.Second
			}
			select {
			case <-ctx.Done():
				return FetchResult{}, ctx.Err()
			case <-time.After(backoff):
			}
		}
		if f.Limiter != nil {
			if err := f.Limiter.Wait(ctx); err != nil {
				return FetchResult{}, err
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return FetchResult{}, fmt.Errorf("build request: %w", err)
		}
		req.Header.Set("User-Agent", DefaultUA)
		req.Header.Set("Accept", "application/json,text/plain,text/html,*/*")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := f.Client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request %s: %w", shortURL(rawURL), err)
			lastStatus = 0
			continue
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, f.MaxBody))
		resp.Body.Close()
		lastStatus = resp.StatusCode
		if rerr != nil {
			lastErr = fmt.Errorf("read %s: %w", shortURL(rawURL), rerr)
			continue
		}
		if resp.StatusCode == http.StatusOK {
			return FetchResult{Body: body, Status: resp.StatusCode, SHA256: sha256Hex(body), Attempts: attempt, URL: rawURL, Elapsed: time.Since(start)}, nil
		}
		lastErr = fmt.Errorf("http %d (%d bytes) %s", resp.StatusCode, len(body), shortURL(rawURL))
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			continue
		}
		// 4xx（除 429）不重试。
		break
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("request failed (status %d)", lastStatus)
	}
	return FetchResult{Status: lastStatus, Attempts: f.MaxAttempts, URL: rawURL, Elapsed: time.Since(start)}, lastErr
}

func shortURL(u string) string {
	if len(u) <= 120 {
		return u
	}
	return u[:117] + "..."
}

// GetJSON 抓取并返回响应体；不解析 JSON（调用方解析）。
func (f *Fetcher) GetJSON(ctx context.Context, rawURL string, headers map[string]string) (FetchResult, error) {
	if headers == nil {
		headers = map[string]string{}
	}
	if _, ok := headers["Accept"]; !ok {
		reqHeaders := make(map[string]string, len(headers)+1)
		for k, v := range headers {
			reqHeaders[k] = v
		}
		reqHeaders["Accept"] = "application/json,text/plain,*/*"
		headers = reqHeaders
	}
	return f.Get(ctx, rawURL, headers)
}

// evalURL 用于把 base+path 拼成 URL（测试可注入 fake base）。
func joinURL(base, path string) string {
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}
