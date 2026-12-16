package researchdata

import (
	"context"
	"testing"
	"time"
)

func TestNewRateLimiter(t *testing.T) {
	l, err := NewRateLimiter(2)
	if err != nil {
		t.Fatalf("NewRateLimiter(2): %v", err)
	}
	if got := l.Interval(); got != 500*time.Millisecond {
		t.Errorf("interval = %v, want 500ms", got)
	}
	if _, err := NewRateLimiter(2.5); err == nil {
		t.Error("qps > 2 must be rejected")
	}
	l0, err := NewRateLimiter(0)
	if err != nil || l0.Interval() != 500*time.Millisecond {
		t.Errorf("qps 0 should default to 2 QPS: %v %v", l0, err)
	}
}

func TestNormalizeQPSWorkers(t *testing.T) {
	q, w, err := NormalizeQPSWorkers(0, 0)
	if err != nil || q != 2 || w != 2 {
		t.Errorf("defaults = (%v,%v,%v), want (2,2,nil)", q, w, err)
	}
	if _, _, err := NormalizeQPSWorkers(0, 3); err == nil {
		t.Error("workers > 2 must be rejected")
	}
	if _, _, err := NormalizeQPSWorkers(3, 1); err == nil {
		t.Error("qps > 2 must be rejected")
	}
}

func TestRateLimiterSpacing(t *testing.T) {
	l, err := NewRateLimiter(2) // 500ms slot
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 3; i++ {
		if err := l.Wait(ctx); err != nil {
			t.Fatalf("wait %d: %v", i, err)
		}
	}
	elapsed := time.Since(start)
	// 3 个令牌：第 1 个立即，第 2 个 +500ms，第 3 个 +500ms => 至少 ~900ms。
	if elapsed < 900*time.Millisecond {
		t.Errorf("3 waits took %v, expected >= ~1s at 2 QPS", elapsed)
	}
	if elapsed > 2*time.Second {
		t.Errorf("3 waits took %v, unexpectedly slow", elapsed)
	}
}

func TestRateLimiterContextCancel(t *testing.T) {
	l, _ := NewRateLimiter(2)
	ctx := context.Background()
	if err := l.Wait(ctx); err != nil { // 占用第一个槽，下一槽在 500ms 后
		t.Fatal(err)
	}
	cctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := l.Wait(cctx); err == nil {
		t.Fatal("expected context deadline error")
	}
	if d := time.Since(start); d > 300*time.Millisecond {
		t.Errorf("cancel not honored promptly: %v", d)
	}
}
