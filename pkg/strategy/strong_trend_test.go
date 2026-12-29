package strategy

import (
	"testing"

	"aiguling/pkg/model"
)

func strongTrendFixture() Metrics {
	return Metrics{
		Bars: 120, Price: 11.2, ATR: 0.25, ATRPct: 0.25 / 11.2,
		MA5: 10.9, MA10: 10.5, MA20: 10.1, MA60: 9.4, Slope20: 0.05,
		Ret5: 0.08, Ret20: 0.28, RSI: 68, VolRatio: 1.5, High20: 11.3, Low20: 9.0,
	}
}

func TestStrongTrendEligibleInSwingAndBear(t *testing.T) {
	m := strongTrendFixture()
	q := model.Stock{Code: "sz002139", Price: 11.2, High: 11.35, Low: 10.8, Amount: 2e9}
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	if !kindEligible(KindSwing, m, q, cfg) {
		t.Fatal("strong trend stock should pass swing eligibility")
	}
	if !bearDipEligible(m, q, 0.7, 11.0) {
		t.Fatal("strong trend stock should pass bear regime eligibility")
	}
	if bearDipEligible(m, q, 0.99, 11.0) {
		t.Fatal("near limit-up intraday position should not be chased")
	}
	if bearDipEligible(m, q, 0.7, 11.6) {
		t.Fatal("price below VWAP support should not be eligible")
	}
}

func TestStrongTrendScoreNotPenalized(t *testing.T) {
	m := strongTrendFixture()
	q := model.Stock{Code: "sz002139", Price: 11.2, High: 11.35, Low: 10.8, Amount: 2e9}
	score, setup, _ := scoreByKind(KindSwing, m, q, 0.02)
	if score < 75 {
		t.Fatalf("strong trend score = %.1f (%s), want >= 75", score, setup)
	}
	if setup != "放量突破" && setup != "平台突破" && setup != "量价脉冲" {
		t.Fatalf("strong trend setup = %s, want trend/breakout setup", setup)
	}
}
