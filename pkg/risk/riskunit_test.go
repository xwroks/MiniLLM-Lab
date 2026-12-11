package risk

import (
	"math"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

// 6R 在险应使用注入的 ATR 止损距离而不是固定 8%。
func TestHeatRUsesStopDistanceProvider(t *testing.T) {
	l := DefaultPortfolioLimits()
	acct := &model.Account{
		Cash: 100000, InitialCapital: 200000,
		Positions: []model.Position{{Code: "sh600000", Shares: 10000, AvgCost: 10, CurrentPrice: 10, MarketValue: 100000}},
	}
	// 固定 8%：100000*0.08=8000；R 单位=200000*1%=2000 → 4R
	if got := PortfolioHeatR(acct, l); math.Abs(got-4) > 1e-6 {
		t.Fatalf("固定 8%% 口径应 4R，got %v", got)
	}
	// ATR 口径 4%：100000*0.04=4000 → 2R
	dist := func(code string) float64 {
		if code == "sh600000" {
			return 0.04
		}
		return 0
	}
	if got := PortfolioHeatRAt(acct, l, dist); math.Abs(got-2) > 1e-6 {
		t.Fatalf("ATR 4%% 口径应 2R，got %v", got)
	}
}

// 回撤预警减半应按品种最小单位取整（可转债 10 张）。
func TestDrawdownHalfUsesInstrumentLot(t *testing.T) {
	g := pgate()
	g.SetEquityPeakProvider(func() float64 { return 120000 }) // 回撤 16.7%
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh113050": {Code: "sh113050", Price: 100, Amount: 1e9}}
	n, msg := g.Check(acct, q, model.Decision{Code: "sh113050", Action: "buy", Shares: 30}, nil)
	if msg != "" {
		t.Fatalf("不应拒绝: %s", msg)
	}
	if n != 10 {
		t.Fatalf("30 张减半后应取整到 10 张，got %d", n)
	}
}

// 闸门注入 ATR 止损距离后，同样仓位应算出更低的在险并可放行。
func TestGateStopDistanceProviderLowersHeat(t *testing.T) {
	base := DefaultPortfolioLimits()
	acct := &model.Account{
		Cash: 50000, InitialCapital: 200000,
		Positions: []model.Position{
			{Code: "sh600000", Shares: 4000, AvgCost: 25, CurrentPrice: 25, MarketValue: 100000},
			{Code: "sh600001", Shares: 2000, AvgCost: 25, CurrentPrice: 25, MarketValue: 50000},
		},
	}
	// 固定 8% → 150000*0.08 / (200000*1%) = 6R
	if heat := PortfolioHeatR(acct, base); math.Abs(heat-6) > 1e-6 {
		t.Fatalf("固定口径应 6R，got %v", heat)
	}
	g := New(config.GameConfig{MinPositions: 1, MaxPositions: 20, MaxSingleWeight: 1})
	g.SetPortfolioLimits(base)
	g.SetStopDistanceProvider(func(code string) float64 { return 0.02 }) // 2%
	heat := PortfolioHeatRAt(acct, base, func(code string) float64 { return 0.02 })
	if math.Abs(heat-1.5) > 1e-6 {
		t.Fatalf("2%% 口径应 1.5R，got %v", heat)
	}
	if n, msg := g.Check(acct, map[string]model.Stock{"sh600002": {Code: "sh600002", Price: 20, Amount: 1e8}},
		model.Decision{Code: "sh600002", Action: "buy", Shares: 100}, nil); msg != "" || n != 100 {
		t.Fatalf("低风险单位下应放行 100 股: n=%d msg=%s", n, msg)
	}
}
