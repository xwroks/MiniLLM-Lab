package strategy

import (
	"math"
	"testing"

	"aiguling/pkg/model"
)

func TestSatelliteHoldingStatsUsesExplicitLine(t *testing.T) {
	quotes := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Price: 10},
		"sh600001": {Code: "sh600001", Price: 10},
	}
	// 显式 core 标签即使市值很小也阻断卫星仓。
	_, _, coreHeld := satelliteHoldingStats([]model.Position{{Code: "sh600000", Shares: 100, Line: "core"}}, quotes, 100000, 0.025)
	if !coreHeld {
		t.Fatal("explicit core line must block satellite")
	}
	// 显式 satellite 标签即使市值超过旧近似阈值也仍计入卫星仓。
	satCount, satValue, coreHeld := satelliteHoldingStats([]model.Position{{Code: "sh600000", Shares: 1000, Line: "satellite"}}, quotes, 100000, 0.025)
	if coreHeld || satCount != 1 || math.Abs(satValue-10000) > 1e-6 {
		t.Fatalf("explicit satellite line misclassified: count=%d value=%.2f core=%v", satCount, satValue, coreHeld)
	}
	// 旧持仓无标签时保留市值近似回退。
	satCount, _, coreHeld = satelliteHoldingStats([]model.Position{{Code: "sh600000", Shares: 100}}, quotes, 100000, 0.025)
	if coreHeld || satCount != 1 {
		t.Fatalf("legacy fallback misclassified: count=%d core=%v", satCount, coreHeld)
	}
}

func TestRotationHoldMetricsUsesCalibratedRegimeEV(t *testing.T) {
	cfg := Config{EnableT1Rotation: true, ATRStopMult: 2.5, MinStopPct: 0.02}
	pos := &model.Position{Code: "sh600000", AvgCost: 10, Shares: 100}
	q := model.Stock{Code: "sh600000", Price: 10.2, High: 10.3, Low: 9.9, Open: 10}
	m := Metrics{MA5: 10, MA10: 9.9, MA20: 9.8, MA60: 9.5, RSI: 58, VolRatio: 1.2, Ret5: 0.02, ATR: 0.25, High20: 10.4}
	_, _, bull := rotationHoldMetrics(pos, q, m, cfg, RegimeBull)
	_, _, bear := rotationHoldMetrics(pos, q, m, cfg, RegimeBear)
	if math.IsNaN(bull) || math.IsInf(bull, 0) || math.IsNaN(bear) || math.IsInf(bear, 0) {
		t.Fatalf("non-finite holdEV2 bull=%v bear=%v", bull, bear)
	}
	if math.Abs(bull-bear) < 1e-9 {
		t.Fatalf("holdEV2 should follow regime calibration, both=%v", bull)
	}
	if bull < -0.20 || bull > 0.20 {
		t.Fatalf("holdEV2 out of plausible bounds: %v", bull)
	}
}
