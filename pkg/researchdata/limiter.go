package researchdata

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// RateLimiter 是进程内全局节拍限速器：每个请求占一个时间片。
// interval=500ms 时任意连续请求起点间隔 ≥500ms，即 ≤2 QPS（并发下同样生效）。
type RateLimiter struct {
	mu       sync.Mutex
	next     time.Time
	interval time.Duration
}

// NewRateLimiter 按 QPS 构造限速器；0 取默认 2 QPS；>MaxQPS 拒绝。
func NewRateLimiter(qps float64) (*RateLimiter, error) {
	if qps <= 0 {
		qps = DefaultQPS
	}
	if qps > MaxQPS {
		return nil, fmt.Errorf("researchdata: qps %.2f 超过源上限 %.1f", qps, MaxQPS)
	}
	return &RateLimiter{interval: time.Duration(float64(time.Second) / qps)}, nil
}

// Interval 返回节拍间隔（测试用）。
func (l *RateLimiter) Interval() time.Duration { return l.interval }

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

// NormalizeQPSWorkers 校验并归一化并发/限速配置；并发上限 2、QPS 上限 2。
func NormalizeQPSWorkers(qps float64, workers int) (float64, int, error) {
	if qps <= 0 {
		qps = DefaultQPS
	}
	if qps > MaxQPS {
		return 0, 0, fmt.Errorf("researchdata: qps %.2f 超过免费源上限 %.1f", qps, MaxQPS)
	}
	if workers <= 0 {
		workers = MaxWorkers
	}
	if workers > MaxWorkers {
		return 0, 0, fmt.Errorf("researchdata: workers %d 超过上限 %d", workers, MaxWorkers)
	}
	return qps, workers, nil
}
