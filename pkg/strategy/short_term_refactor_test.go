package strategy

import (
	"strings"
	"testing"

	"aiguling/pkg/model"
)

func TestShortTermRotationBuysMomentumInBear(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	bars := uptrend(120, 10, 0.03)
	for i := range bars {
		bars[i].Volume = 4_000_000
	}
	bars[len(bars)-1].Volume = 6_500_000
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {
			Code: "sh600000", Name: "短线强势", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			High: last.Close * 1.008, Low: last.Close * 0.992,
			Volume: 6_500_000, Amount: last.Close * 6_500_000, LimitUp: last.Close * 1.1,
		},
	}
	idx := downtrend(120, 4000, 5)
	acct := &model.Account{Cash: 100_000}
	plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, idx, map[string]string{"sh600000": "银行"}, cfg)
	if plan.Regime != RegimeBear {
		t.Fatalf("regime=%s want bear", plan.Regime)
	}
	if len(plan.Candidates) == 0 {
		t.Fatalf("短线强势候选不应被熊市低吸门全部过滤，notes=%v", plan.Notes)
	}
	found := false
	for _, a := range plan.Actions {
		if a.Side != "buy" {
			continue
		}
		found = true
		if a.Line != "core" && a.Line != "tactical" {
			t.Fatalf("应进入核心或机动分层，实际=%+v", a)
		}
		if a.EV2 < 0.0005 || a.RR2 < 1.2 {
			t.Fatalf("短线入场 EV/RR 异常: ev=%.4f rr=%.2f", a.EV2, a.RR2)
		}
	}
	if !found {
		t.Fatalf("熊市短线强势股应生成买入动作，candidates=%+v notes=%v", plan.Candidates, plan.Notes)
	}
}

func TestShortTermRotationBuysWhenBearSingleCapBelowOldMinTicket(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	// 线上授权：单票上限 10%，空头再 ×0.75 后为 7.5%（约 7500 元），必须仍能开出核心/机动仓，
	// 而不是全部被 MinTicket 拦下退化到卫星仓。
	cfg.MaxSingleWeight = 0.10 * 0.75
	cfg.RiskPerTradePct *= 0.65
	cfg.MaxPortfolioHeat *= 0.70
	bars := uptrend(120, 10, 0.03)
	for i := range bars {
		bars[i].Volume = 4_000_000
	}
	bars[len(bars)-1].Volume = 6_500_000
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {
			Code: "sh600000", Name: "短线强势", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			High: last.Close * 1.008, Low: last.Close * 0.992,
			Volume: 6_500_000, Amount: last.Close * 6_500_000, LimitUp: last.Close * 1.1,
		},
	}
	acct := &model.Account{Cash: 100_000, Positions: []model.Position{{Code: "sz000888", Name: "峨眉山A", Shares: 100, AvgCost: 22.98, CurrentPrice: 22.55}}}
	plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, downtrend(120, 4000, 5), map[string]string{"sh600000": "银行", "sz000888": "旅游"}, cfg)
	found := false
	for _, a := range plan.Actions {
		if a.Side == "buy" && a.Code == "sh600000" {
			found = true
			if a.Line != "core" && a.Line != "tactical" {
				t.Fatalf("应进入核心/机动仓，实际 line=%s reason=%s", a.Line, a.Reason)
			}
			if float64(a.Shares)*a.Price < cfg.MinTicket {
				t.Fatalf("成交金额应满足最小单笔，shares=%d price=%.2f min=%.0f", a.Shares, a.Price, cfg.MinTicket)
			}
		}
	}
	if !found {
		t.Fatalf("空头单票 7.5%% 上限下应生成主仓买入，actions=%+v notes=%v", plan.Actions, plan.Notes)
	}
}

func TestRotationTierUsesShortTermThresholds(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	if got := rotationTier(Candidate{Score: 60, EV2: 0.006, RR2: 1.4}, cfg); got != "core" {
		t.Fatalf("核心门槛内应归 core，实际 %q", got)
	}
	if got := rotationTier(Candidate{Score: 50, EV2: 0.002, RR2: 1.25}, cfg); got != "tactical" {
		t.Fatalf("核心门槛外但机动门槛内应归 tactical，实际 %q", got)
	}
	if got := rotationTier(Candidate{Score: 40, EV2: 0.002, RR2: 1.25}, cfg); got != "" {
		t.Fatalf("评分不足不应入选，实际 %q", got)
	}
}

func TestRotationEdgeEVUsesCalibratedReturnDirectly(t *testing.T) {
	cfg := ResolvePlugin("t1_rotation_v2").Apply(DefaultConfig())
	q := model.Stock{Code: "sh600000", Price: 10}
	m := Metrics{ATR: 0.2, High20: 11.4, MA5: 10.1, MA10: 10.0, MA20: 9.8, MA60: 9.5, RSI: 60, Ret5: 0.03, VolRatio: 1.3}
	_, _, _, _, ev := rotationEdge(m, q, 72, 0.65, 9.9, 0.23, cfg, RegimeNeutral, "强势回踩")
	mu := calibratedExpectedRet2Pct(RegimeNeutral, 72, m, 0.65, "强势回踩")
	want := mu/100 - 0.0015
	if want > 0.08 {
		want = 0.08
	}
	if want < -0.05 {
		want = -0.05
	}
	if diff := ev - want; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("EV2 应直接等于校准收益-成本 %.6f，实际 %.6f", want, ev)
	}
}

func TestCandidateLiquidityUsesRecentBarAmount(t *testing.T) {
	q := model.Stock{Code: "sh600000", Amount: 8_000_000} // 开盘初期当日累计仅 800 万
	bars := []model.Bar{
		{Close: 10, Volume: 90_000},  // 90_000 手 × 100 × 10 元 = 9000 万
		{Close: 10, Volume: 100_000}, // 1 亿
	}
	got := candidateLiquidityAmount(q, bars)
	if got < 90_000_000 {
		t.Fatalf("应取昨日日线成交额近似值，实际 %.0f", got)
	}
}

func TestShortTermSetupRecognizesPullbackAndBreakout(t *testing.T) {
	m := Metrics{ATR: 0.2, MA5: 10.2, MA10: 10.0, MA20: 9.7, MA60: 9.2, RSI: 58, Ret5: 0.04, Ret20: 0.12, Slope20: 0.05, VolRatio: 1.4, High20: 10.5}
	q := model.Stock{Price: 10.1}
	if got := shortTermSetup(m, q, 0.6, 10.0); got == "" || strings.Contains(got, "无") {
		t.Fatalf("应识别短线形态，实际 %q", got)
	}
	m.High20 = 10.15
	if got := shortTermSetup(m, q, 0.6, 10.0); got != "放量突破" && got != "量价脉冲" {
		t.Fatalf("接近高点放量应识别为突破/脉冲，实际 %q", got)
	}
}