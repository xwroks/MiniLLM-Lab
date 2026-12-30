package backtest

import (
	"math"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func TestQuotesAtConvertsLotsToShares(t *testing.T) {
	ds := Dataset{Codes: []string{"sh600000"}, Bars: map[string][]model.Bar{
		"sh600000": {
			{Date: "2026-12-09", Open: 10, High: 10.2, Low: 9.9, Close: 10, Volume: 100},
			{Date: "2026-12-10", Open: 10.1, High: 10.3, Low: 10, Close: 10.2, Volume: 120},
		},
	}, Index: []model.Bar{{Date: "2026-12-10"}}}
	barAt := map[string]map[string]int{"sh600000": {"2026-12-09": 0, "2026-12-10": 1}}
	q := quotesAt(ds, ds.Codes, barAt, "2026-12-10", false)["sh600000"]
	if q.Volume != 12000 {
		t.Fatalf("volume=%d want 12000 shares", q.Volume)
	}
	wantAmount := ((10.3 + 10.0 + 10.2) / 3) * 12000
	if math.Abs(q.Amount-wantAmount) > 0.01 {
		t.Fatalf("amount=%.2f want %.2f", q.Amount, wantAmount)
	}
}

func TestIndexBenchmarkEquityNormalizesAndCarriesForward(t *testing.T) {
	closes := map[string]float64{"2026-01-01": 4000, "2026-01-02": 4100, "2026-01-04": 4200}
	start, last, eq := indexBenchmarkEquity(closes, "2026-01-01", 100000, 0, 0)
	if start != 4000 || eq != 100000 {
		t.Fatalf("start=%.2f eq=%.2f", start, eq)
	}
	start, last, eq = indexBenchmarkEquity(closes, "2026-01-02", 100000, start, last)
	if math.Abs(eq-102500) > 0.01 {
		t.Fatalf("eq=%.2f want 102500", eq)
	}
	_, _, eq = indexBenchmarkEquity(closes, "2026-01-03", 100000, start, last)
	if math.Abs(eq-last) > 0.01 {
		t.Fatalf("missing index date should carry forward: %.2f vs %.2f", eq, last)
	}
}

func TestLimitFillQuoteRespectsPriceLimit(t *testing.T) {
	q := model.Stock{Code: "sh600000", Price: 10, Open: 10, High: 10.5, Low: 9.8}
	if got, ok := limitFillQuote(q, model.Decision{Action: "buy", OrderType: "limit", LimitPrice: 9.9}); !ok || math.Abs(got.Price-9.9) > 1e-9 {
		t.Fatalf("buy touch fill = %.2f,%v want 9.90,true", got.Price, ok)
	}
	if _, ok := limitFillQuote(q, model.Decision{Action: "buy", OrderType: "limit", LimitPrice: 9.5}); ok {
		t.Fatal("buy limit below day low should stay unfilled")
	}
	if got, ok := limitFillQuote(q, model.Decision{Action: "buy", OrderType: "limit", LimitPrice: 10.2}); !ok || math.Abs(got.Price-10) > 1e-9 {
		t.Fatalf("buy gap-down fill = %.2f,%v want open 10.00,true", got.Price, ok)
	}
	if got, ok := limitFillQuote(q, model.Decision{Action: "sell", OrderType: "limit", LimitPrice: 10.4}); !ok || math.Abs(got.Price-10.4) > 1e-9 {
		t.Fatalf("sell touch fill = %.2f,%v want 10.40,true", got.Price, ok)
	}
	if _, ok := limitFillQuote(q, model.Decision{Action: "sell", OrderType: "limit", LimitPrice: 10.8}); ok {
		t.Fatal("sell limit above day high should stay unfilled")
	}
}

func TestRunPortfolioProducesTrades(t *testing.T) {
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.Local)
	var bars, idx []model.Bar
	for i := 0; i < 200; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		px := 10 + float64(i)*0.03 + math.Sin(float64(i)/1.7)*0.35
		bars = append(bars, model.Bar{Date: d, Open: px * 0.99, High: px * 1.025, Low: px * 0.975, Close: px, Volume: 1_000_000})
		idx = append(idx, model.Bar{Date: d, Open: px, High: px, Low: px, Close: px, Volume: 1_000_000})
	}
	ds := Dataset{
		Codes: []string{"sh600000"}, Names: map[string]string{"sh600000": "测试"},
		Bars: map[string][]model.Bar{"sh600000": bars}, Index: idx,
		Sectors: map[string]string{"sh600000": "银行"},
	}
	cfg := strategy.DefaultConfig()
	cfg.MinScore = 40
	cfg.MinAmount = 1
	res, err := RunPortfolio(ds, PortfolioConfig{
		StartCash: 1_000_000, Warmup: 120, SlippageBps: 5, MaxParticipationPct: 0.01,
		Strategy: cfg, StrategyID: "defensive_v1", Game: config.DefaultConfig().EffectiveGame(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.StrategyID != "defensive_v1" {
		t.Fatalf("strategy id=%q", res.StrategyID)
	}
	if res.TradingDays != 80 {
		t.Fatalf("trading days=%d want 80", res.TradingDays)
	}
	if res.TradeCount == 0 {
		// 诊断：打印最后一天的候选与计划，便于定位过滤条件。
		last := bars[len(bars)-1].Date
		barAt := map[string]map[string]int{"sh600000": {}}
		for i, b := range bars {
			barAt["sh600000"][b.Date] = i
		}
		qs := quotesAt(ds, ds.Codes, barAt, last, false)
		plan := strategy.AnalyzeAt(&model.Account{Cash: 1_000_000, InitialCapital: 1_000_000}, qs, map[string][]model.Bar{"sh600000": bars}, idx, ds.Sectors, cfg, time.Now())
		m := strategy.Compute(bars)
		t.Fatalf("expected at least one trade; candidates=%d actions=%d notes=%v metrics=%+v quote=%+v", len(plan.Candidates), len(plan.Actions), plan.Notes, m, qs["sh600000"])
	}
	if res.FinalEquity <= 0 {
		t.Fatalf("final equity=%.2f", res.FinalEquity)
	}
}
