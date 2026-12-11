package strategy

import (
	"math"
	"testing"

	"aiguling/pkg/model"
)

func bars(n int, high, low, close float64) []model.Bar {
	out := make([]model.Bar, n)
	for i := range out {
		out[i] = model.Bar{High: high, Low: low, Close: close}
	}
	return out
}

func TestStopDistancePercentATRandCap(t *testing.T) {
	cfg := Config{ATRStopMult: 2, MaxATRPct: 0.10}
	// 振幅 1 元 / 价格 50 → ATR%=2%，止损距离 4%
	b := bars(20, 50.5, 49.5, 50)
	if got := StopDistancePercent(b, cfg); math.Abs(got-0.04) > 1e-9 {
		t.Fatalf("期望 4%%，got %v", got)
	}
	// 振幅 5 元 / 价格 50 → ATR%=10%，×2=20% 被封顶到 10%
	b2 := bars(20, 52.5, 47.5, 50)
	if got := StopDistancePercent(b2, cfg); math.Abs(got-0.10) > 1e-9 {
		t.Fatalf("应封顶 10%%，got %v", got)
	}
	// 数据不足返回 0（调用方回落 8%）
	if got := StopDistancePercent(bars(5, 52.5, 47.5, 50), cfg); got != 0 {
		t.Fatalf("数据不足应返回 0，got %v", got)
	}
}
