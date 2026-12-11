package main

import (
	"testing"
	"time"

	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
)

func TestInTradingSession(t *testing.T) {
	day := func(h, m int) time.Time {
		return time.Date(2026, 12, 9, h, m, 0, 0, time.Local) // 周三
	}
	cases := []struct {
		at   time.Time
		want bool
	}{
		{day(9, 29), false},
		{day(9, 30), true},
		{day(11, 30), true},
		{day(11, 31), false},
		{day(12, 30), false},
		{day(13, 0), true},
		{day(15, 0), true},
		{day(15, 1), false},
		{time.Date(2026, 12, 12, 10, 0, 0, 0, time.Local), false}, // 周六
	}
	for _, c := range cases {
		if got := inTradingSession(c.at); got != c.want {
			t.Fatalf("inTradingSession(%s)=%v want %v", c.at.Format("01-02 15:04"), got, c.want)
		}
	}
}

func TestTopByAmount(t *testing.T) {
	stocks := []model.Stock{
		{Code: "sh600000", Price: 10, Amount: 1e8},
		{Code: "sz000001", Price: 12, Amount: 3e8},
		{Code: "sh600519", Price: 1200, Amount: 2e8},
		{Code: "bj920000", Price: 0, Amount: 9e8}, // 无成交价，剔除
		{Code: "", Price: 11, Amount: 5e8},        // 无代码，剔除
	}
	got := topByAmount(stocks, 2)
	if len(got) != 2 || got[0] != "sz000001" || got[1] != "sh600519" {
		t.Fatalf("unexpected top: %v", got)
	}
	if all := topByAmount(stocks, 10); len(all) != 3 {
		t.Fatalf("should keep 3 valid stocks, got %d", len(all))
	}
}

func TestSamplerPenalizesAfterThreeDeviations(t *testing.T) {
	q := newQuoteSampler()
	codes := make([]string, 0, 50)
	ours := map[string]model.Stock{}
	ref := map[string]model.Stock{}
	for i := 0; i < 50; i++ {
		code := "sh6000" + string(rune('0'+i%10)) + string(rune('0'+i/10))
		codes = append(codes, code)
		ours[code] = model.Stock{Code: code, Price: 10.0}
		ref[code] = model.Stock{Code: code, Price: 10.0}
	}
	// 10 只偏差 2%，超过 1% 阈值且超过 5 只触发线。
	for i := 0; i < 10; i++ {
		c := codes[i]
		ours[c] = model.Stock{Code: c, Price: 10.2}
	}

	for round := 1; round <= 3; round++ {
		out := q.evaluate("tencent", false, codes, ours, ref)
		if out.Paused != (round == 3) {
			t.Fatalf("round %d paused=%v want %v", round, out.Paused, round == 3)
		}
		if out.Deviated != 10 || out.Sampled != 50 {
			t.Fatalf("round %d dev=%d sampled=%d", round, out.Deviated, out.Sampled)
		}
	}

	// 恢复正常后连续计数清零。
	healthy := map[string]model.Stock{}
	for k := range ours {
		healthy[k] = model.Stock{Code: k, Price: 10.0}
	}
	if out := q.evaluate("tencent", false, codes, healthy, ref); out.Streak != 0 || out.Paused {
		t.Fatalf("healthy round should reset: %+v", out)
	}
}

func TestSamplerIgnoresMixedAndTinySamples(t *testing.T) {
	q := newQuoteSampler()
	codes := []string{"sh600519"}
	ours := map[string]model.Stock{"sh600519": model.Stock{Price: 10.0}}
	ref := map[string]model.Stock{"sh600519": model.Stock{Price: 11.0}}
	if out := q.evaluate("tencent", true, codes, ours, ref); out.Streak != 0 || out.Paused {
		t.Fatalf("mixed should not accumulate: %+v", out)
	}
	if out := q.evaluate("tencent", false, codes, ours, ref); out.Streak != 0 || out.Paused {
		t.Fatalf("tiny sample should not accumulate: %+v", out)
	}
}

func TestGatewayPenalize(t *testing.T) {
	g := gateway.New()
	if !g.Penalize("tencent", time.Minute) {
		t.Fatal("penalize tencent should hit")
	}
	if g.Penalize("unknown", time.Minute) {
		t.Fatal("penalize unknown should miss")
	}
	var found bool
	for _, info := range g.SourceSnapshot() {
		if info.Name == "tencent" {
			found = true
			if info.CooldownUntil == "" {
				t.Fatalf("cooldown not applied: %+v", info)
			}
			if info.LastError == "" {
				t.Fatalf("last_error not set: %+v", info)
			}
		}
	}
	if !found {
		t.Fatal("tencent source missing from snapshot")
	}
}
