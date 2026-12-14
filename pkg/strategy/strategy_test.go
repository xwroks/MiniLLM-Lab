package strategy

import (
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func uptrend(n int, start, step float64) []model.Bar {
	bars := make([]model.Bar, 0, n)
	for i := 0; i < n; i++ {
		c := start + float64(i)*step
		if i%6 == 5 {
			c *= 0.994 // 制造回踩，避免 RSI 恒为 100
		}
		bars = append(bars, model.Bar{
			Date: time.Now().AddDate(0, 0, i-n).Format("2006-01-02"),
			Open: c * 0.998, High: c * 1.012, Low: c * 0.988, Close: c, Volume: 1_000_000,
		})
	}
	return bars
}

func downtrend(n int, start, step float64) []model.Bar {
	bars := make([]model.Bar, 0, n)
	for i := 0; i < n; i++ {
		c := start - float64(i)*step
		bars = append(bars, model.Bar{
			Date: time.Now().AddDate(0, 0, i-n).Format("2006-01-02"),
			Open: c * 1.002, High: c * 1.012, Low: c * 0.988, Close: c, Volume: 1_000_000,
		})
	}
	return bars
}

func TestAnalyzeBuysTrendCandidateWithRiskSizing(t *testing.T) {
	bars := uptrend(120, 10, 0.03)
	bars[len(bars)-1].Close = 10 + float64(len(bars)-1)*0.03
	bars[len(bars)-1].High = bars[len(bars)-1].Close * 1.012
	bars[len(bars)-1].Low = bars[len(bars)-1].Close * 0.988
	bars[len(bars)-1].Volume = 3_000_000
	idx := uptrend(120, 3000, 3)
	idx[len(idx)-1].Close = 3000 + float64(len(idx)-1)*3
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close, High: last.High, Low: last.Low, Amount: 2e9, LimitUp: last.Close * 1.1},
	}
	acct := &model.Account{Cash: 1_000_000}
	plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, idx, map[string]string{"sh600000": "银行"}, DefaultConfig())
	if plan.Regime != RegimeBull {
		t.Fatalf("regime = %s, want bull", plan.Regime)
	}
	if len(plan.Candidates) == 0 {
		t.Fatal("expected at least one candidate")
	}
	var buy *Action
	for i := range plan.Actions {
		if plan.Actions[i].Side == "buy" {
			buy = &plan.Actions[i]
		}
	}
	if buy == nil {
		t.Fatal("expected a buy action")
	}
	if buy.Shares <= 0 || buy.Shares%100 != 0 {
		t.Fatalf("bad shares %d", buy.Shares)
	}
	if buy.Stop <= 0 || buy.Stop >= buy.Price {
		t.Fatalf("bad stop %.2f price %.2f", buy.Stop, buy.Price)
	}
	riskAmount := float64(buy.Shares) * (buy.Price - buy.Stop)
	if riskAmount > 1_000_000*DefaultConfig().RiskPerTradePct*1.25 {
		t.Fatalf("risk %.0f exceeds budget", riskAmount)
	}
}

func TestAnalyzeExitsAtSkipsCandidates(t *testing.T) {
	bars := uptrend(120, 10, 0.03)
	idx := uptrend(120, 3000, 3)
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close, High: last.High, Low: last.Low, Amount: 2e9},
	}
	plan := AnalyzeExitsAt(&model.Account{Cash: 1_000_000}, quotes,
		map[string][]model.Bar{"sh600000": bars}, idx, map[string]string{"sh600000": "银行"}, DefaultConfig(), time.Now())
	if len(plan.Candidates) != 0 {
		t.Fatalf("exit-only plan candidates=%d", len(plan.Candidates))
	}
	if len(plan.Actions) != 0 {
		t.Fatalf("exit-only plan actions=%d", len(plan.Actions))
	}
}

func TestSizePositionUsesConfiguredLiquidity(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxLiquidityPct = 0.002
	shares := sizePosition(model.Stock{Code: "sh600000", Price: 10, Amount: 1_000_000}, 0.25, 1_000_000, 1_000_000, cfg, cfg.RiskPerTradePct)
	if shares != 200 {
		t.Fatalf("流动性上限未生效: shares=%d", shares)
	}
}

func TestAnalyzeStopLossOnBrokenPosition(t *testing.T) {
	bars := downtrend(80, 12, 0.08)
	idx := downtrend(120, 3000, 3)
	quotes := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Name: "测试股", Price: 8.0, PrevClose: 8.2, High: 8.3, Low: 7.9, Amount: 8e8},
	}
	acct := &model.Account{Cash: 100_000, Positions: []model.Position{{
		Code: "sh600000", Name: "测试股", Shares: 1000, AvgCost: 10, CurrentPrice: 8,
		BuyDate: time.Now().AddDate(0, 0, -20).Format("2006-01-02"), HighSinceBuy: 12,
	}}}
	plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, idx, nil, DefaultConfig())
	found := false
	for _, a := range plan.Actions {
		if a.Side == "sell" && a.Shares == 1000 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected full stop sell, got %+v", plan.Actions)
	}
}

func TestAnalyzePartialTakeProfit(t *testing.T) {
	bars := make([]model.Bar, 0, 80)
	for i := 0; i < 80; i++ {
		bars = append(bars, model.Bar{Close: 10, High: 10.08, Low: 9.92, Open: 10, Volume: 1_000_000})
	}
	idx := uptrend(120, 3000, 3)
	quotes := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Name: "测试股", Price: 10.30, PrevClose: 10.2, High: 10.30, Low: 10.1, Amount: 1e9},
	}
	acct := &model.Account{Cash: 100_000, Positions: []model.Position{{
		Code: "sh600000", Name: "测试股", Shares: 1000, AvgCost: 10, CurrentPrice: 10.3,
		BuyDate: time.Now().AddDate(0, 0, -3).Format("2006-01-02"), HighSinceBuy: 10.3,
	}}}
	plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, idx, nil, DefaultConfig())
	for _, a := range plan.Actions {
		if a.Side == "sell" && a.Kind == "take" {
			if a.Shares != 300 {
				t.Fatalf("partial shares = %d, want 300 (first take 30%%)", a.Shares)
			}
			return
		}
	}
	t.Fatalf("expected partial take action, got %+v", plan.Actions)
}

func TestSwingThreeStageExit(t *testing.T) {
	bars := make([]model.Bar, 0, 80)
	for i := 0; i < 80; i++ {
		bars = append(bars, model.Bar{Close: 10, High: 10.08, Low: 9.92, Open: 10, Volume: 1_000_000})
	}
	idx := uptrend(120, 3000, 3)
	base := model.Position{Code: "sh600000", Name: "测试股", Shares: 1000, AvgCost: 10, BuyDate: time.Now().AddDate(0, 0, -3).Format("2006-01-02"), HighSinceBuy: 10}
	cases := []struct {
		name   string
		price  float64
		stage  int
		shares int
		want   int
	}{
		{"first", 10.30, 0, 1000, 300},
		{"second", 10.55, 1, 700, 200},
		{"run", 10.85, 2, 500, 500},
	}
	for _, tc := range cases {
		pos := base
		pos.TakeStage = tc.stage
		pos.Shares = tc.shares
		acct := &model.Account{Cash: 100_000, Positions: []model.Position{pos}}
		quotes := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "测试股", Price: tc.price, PrevClose: tc.price - 0.1, High: tc.price, Low: tc.price - 0.1, Amount: 1e9}}
		plan := Analyze(acct, quotes, map[string][]model.Bar{"sh600000": bars}, idx, nil, DefaultConfig())
		found := false
		for _, a := range plan.Actions {
			if a.Side == "sell" && a.Kind == "take" {
				found = true
				if a.Shares != tc.want {
					t.Fatalf("%s shares=%d want %d actions=%+v", tc.name, a.Shares, tc.want, plan.Actions)
				}
			}
		}
		if !found {
			t.Fatalf("%s: expected take action, got %+v", tc.name, plan.Actions)
		}
	}
}

func TestSwingEligibilityRelaxedButBounded(t *testing.T) {
	cfg := DefaultConfig()
	ok := Metrics{Bars: 80, Price: 99, ATR: 2, ATRPct: 0.02, MA10: 99, MA20: 100, MA60: 98, Slope20: 0.01,
		Ret5: -0.01, Ret20: 0.05, VolRatio: 1.0, RSI: 50, High20: 105}
	if !kindEligible(KindSwing, ok, model.Stock{Code: "sh600000", Amount: 1e9}, cfg) {
		t.Fatal("expected normal pullback to be eligible")
	}
	over := ok
	over.Price = 110 // 高于 MA10 + 2.2 ATR
	over.ATR = 2
	if kindEligible(KindSwing, over, model.Stock{Code: "sh600000", Amount: 1e9}, cfg) {
		t.Fatal("expected overextended stock to be rejected")
	}
	weak := ok
	weak.MA20 = 90 // 明显跌破 MA60，趋势条件不成立
	weak.Slope20 = -0.03
	weak.High20 = 130
	weak.Ret5 = -0.08
	weak.Price = 88
	weak.MA10 = 92
	if kindEligible(KindSwing, weak, model.Stock{Code: "sh600000", Amount: 1e9}, cfg) {
		t.Fatal("expected broken trend to be rejected")
	}
}

func TestAnalyzeBearRegimeBlocksNewBuys(t *testing.T) {
	bars := downtrend(120, 20, 0.05)
	idx := downtrend(120, 4000, 5)
	quotes := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Name: "测试股", Price: 14, PrevClose: 14.2, Amount: 1e9},
	}
	plan := Analyze(&model.Account{Cash: 1_000_000}, quotes, map[string][]model.Bar{"sh600000": bars}, idx, nil, DefaultConfig())
	if plan.Regime != RegimeBear {
		t.Fatalf("regime = %s, want bear", plan.Regime)
	}
	for _, a := range plan.Actions {
		if a.Side == "buy" {
			t.Fatalf("bear regime must not buy: %+v", a)
		}
	}
}

func TestSizingRespectsCashAndLot(t *testing.T) {
	cfg := DefaultConfig()
	shares := sizePosition(model.Stock{Code: "sh600000", Price: 50, Amount: 1e9}, 1.0, 100_000, 100_000, cfg, cfg.RiskPerTradePct)
	if shares%100 != 0 || shares <= 0 {
		t.Fatalf("shares=%d", shares)
	}
	if float64(shares)*50 > 100_000*cfg.MaxSingleWeight {
		t.Fatalf("weight cap breached: %d", shares)
	}
}

func TestPlanSummaryHasAtLeastTenPoints(t *testing.T) {
	p := &Plan{Regime: RegimeNeutral, Exposure: 0.65, Equity: 100000, Params: DefaultConfig()}
	got := p.Summary()
	if n := len(strings.Split(got, "；")); n < 10 {
		t.Fatalf("summary points = %d, want >= 10: %s", n, got)
	}
}
