package instrument

import "testing"

func TestETFT0Subclasses(t *testing.T) {
	t0 := []string{"sh511010", "sh511880", "sh518880", "sh513100", "sz159920", "sz159934", "sz159941", "sz159001"}
	for _, c := range t0 {
		if !Of(c).T0 {
			t.Fatalf("%s 应支持 T+0", c)
		}
	}
	t1 := []string{"sh510300", "sh588000", "sz159915", "sz159949", "sh501050"}
	for _, c := range t1 {
		if Of(c).T0 {
			t.Fatalf("%s 应为 T+1", c)
		}
	}
}

func TestCBLimitFirstDay(t *testing.T) {
	if got := LimitPctFor("sh113050", "N某某转"); got != 0.573 {
		t.Fatalf("首日上行应 57.3%%，got %v", got)
	}
	if got := LimitPctDownFor("sh113050", "N某某转"); got != 0.433 {
		t.Fatalf("首日下行应 43.3%%，got %v", got)
	}
	if got := LimitPctFor("sh113050", "某某转债"); got != 0.20 {
		t.Fatalf("非首日应 20%%，got %v", got)
	}
	if got := LimitPctFor("sh600000", "N某某"); got != 0.10 {
		t.Fatalf("股票不受可转债首日规则影响，got %v", got)
	}
}

func TestEvaluateCB(t *testing.T) {
	closes := make([]float64, 30)
	for i := range closes {
		closes[i] = 14 // 转股价 10 → 140% ≥130%
	}
	rep := EvaluateCB(CBTerms{Code: "sh113050", ConversionPrice: 10, StockPrice: 14, BondPrice: 130, RemainingYears: 3}, closes)
	if len(rep.Events) != 4 { // 强赎 + 下修 + 回售 + 转股（后两条仅提示）
		t.Fatalf("事件数应为 3，got %d: %+v", len(rep.Events), rep.Events)
	}
	if !rep.Events[0].Triggered || rep.Events[0].Type != "redemption" {
		t.Fatalf("应触发强赎: %+v", rep.Events[0])
	}
	if rep.Events[1].Triggered {
		t.Fatalf("股价高于转股价时不应触发下修: %+v", rep.Events[1])
	}
	if rep.ConversionValue != 140 {
		t.Fatalf("转股价值应 140，got %v", rep.ConversionValue)
	}
	// 折价场景
	rep2 := EvaluateCB(CBTerms{ConversionPrice: 10, StockPrice: 14, BondPrice: 120}, closes)
	if rep2.PremiumPct >= 0 {
		t.Fatalf("120 元对应折价，got %v", rep2.PremiumPct)
	}
}
