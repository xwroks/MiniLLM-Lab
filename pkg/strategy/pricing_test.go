package strategy

import (
	"testing"
	"time"

	"aiguling/pkg/model"
)

func smartEntryFixture() (map[string]model.Stock, map[string][]model.Bar, []model.Bar) {
	bars := uptrend(120, 10, 0.03)
	bars[len(bars)-1].Close = 10 + float64(len(bars)-1)*0.03
	bars[len(bars)-1].High = bars[len(bars)-1].Close * 1.012
	bars[len(bars)-1].Low = bars[len(bars)-1].Close * 0.988
	bars[len(bars)-1].Volume = 3_000_000
	idx := uptrend(120, 3000, 3)
	idx[len(idx)-1].Close = 3000 + float64(len(idx)-1)*3
	last := bars[len(bars)-1]
	quotes := map[string]model.Stock{
		"sh600000": {
			Code: "sh600000", Name: "测试股", Price: last.Close, PrevClose: bars[len(bars)-2].Close,
			High: last.High, Low: last.Low, Amount: 2e9, Volume: 200_000_000, LimitUp: last.Close * 1.1,
		},
	}
	return quotes, map[string][]model.Bar{"sh600000": bars}, idx
}

func TestSwingPluginEmitsLimitEntryInBuyZone(t *testing.T) {
	quotes, bars, idx := smartEntryFixture()
	cfg := swingPlugin{}.Apply(DefaultConfig())
	plan := Analyze(&model.Account{Cash: 1_000_000}, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg)
	var cand *Candidate
	for i := range plan.Candidates {
		if plan.Candidates[i].Code == "sh600000" {
			cand = &plan.Candidates[i]
		}
	}
	if cand == nil {
		t.Fatal("expected candidate")
	}
	if cand.Odds <= 0 || cand.RoomPct <= 0 {
		t.Fatalf("expected odds/room computed: %+v", *cand)
	}
	var buy *Action
	for i := range plan.Actions {
		if plan.Actions[i].Side == "buy" {
			buy = &plan.Actions[i]
		}
	}
	if buy == nil {
		t.Fatalf("expected buy action, candidates=%+v notes=%v", plan.Candidates, plan.Notes)
	}
	if buy.OrderType != "limit" || buy.LimitPrice <= 0 {
		t.Fatalf("expected limit entry, got %+v", *buy)
	}
	if buy.LimitPrice >= buy.Price || buy.LimitPrice <= buy.Stop {
		t.Fatalf("limit %.2f must be below price %.2f and above stop %.2f", buy.LimitPrice, buy.Price, buy.Stop)
	}
	var dec *model.Decision
	for _, d := range plan.Decisions() {
		if d.Action == "buy" {
			dd := d
			dec = &dd
		}
	}
	if dec == nil || dec.OrderType != "limit" || dec.LimitPrice != buy.LimitPrice {
		t.Fatalf("decision must carry limit entry: %+v", dec)
	}
}

func TestTimingFiltersRejectHighDayPosAndSmallTicket(t *testing.T) {
	quotes, bars, idx := smartEntryFixture()
	cfg := swingPlugin{}.Apply(DefaultConfig())
	q := quotes["sh600000"]
	q.High = q.Price
	q.Low = q.Price * 0.995
	quotes["sh600000"] = q
	plan := Analyze(&model.Account{Cash: 1_000_000}, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg)
	for _, a := range plan.Actions {
		if a.Side == "buy" {
			t.Fatalf("day-high chase must be rejected when day_pos > MaxDayPos: %+v", a)
		}
	}
	quotes, bars, idx = smartEntryFixture()
	plan = Analyze(&model.Account{Cash: 100_000}, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg)
	for _, a := range plan.Actions {
		if a.Side == "buy" && float64(a.Shares)*a.Price < cfg.MinTicket {
			t.Fatalf("small ticket below MinTicket allowed: %+v", a)
		}
	}
}

func TestEntryZoneAndBearDipEligibility(t *testing.T) {
	c := Candidate{Price: 10, ATR: 0.3}
	entry, low := entryZone(c, 1.6*0.3, 0, 0.5)
	if entry <= 0 || entry >= c.Price || entry <= c.Price-1.6*0.3 {
		t.Fatalf("bad entry %.2f low %.2f", entry, low)
	}
	if low >= entry {
		t.Fatalf("low %.2f must be below entry %.2f", low, entry)
	}
	// 弱势分时应比强势分时要求更深回踩（或至少不更浅）；高波动买区更深。
	entryStrong, _ := entryZone(c, 1.6*0.3, 9.9, 0.8)
	entryWeak, _ := entryZone(c, 1.6*0.3, 9.9, 0.15)
	if entryStrong < entryWeak {
		t.Fatalf("strong intraday zone %.2f should not be deeper than weak %.2f", entryStrong, entryWeak)
	}
	m := Metrics{RSI: 28, MA20: 10.3, ATR: 0.3, Price: 9.5, Ret5: -0.06, VolRatio: 0.8}
	q := model.Stock{Price: 9.5, High: 9.6, Low: 9.3, Amount: 9.5e8, Volume: 1e8}
	if !bearDipEligible(m, q, 0.5, 9.4) {
		t.Fatal("oversold shrinking-volume dip with intraday support should be eligible")
	}
	if bearDipEligible(m, q, 0.9, 9.4) {
		t.Fatal("near day high must not be a dip entry")
	}
	if bearDipEligible(m, q, 0.5, 9.8) {
		t.Fatal("price below intraday VWAP must not be eligible")
	}
	// 打分制：6项仅满足3项（RSI/缩量/5日跌幅不达标）应拒绝
	weak := Metrics{RSI: 38, MA20: 10.3, ATR: 0.3, Price: 9.8, Ret5: -0.14, VolRatio: 1.3}
	if bearDipEligible(weak, q, 0.5, 9.4) {
		t.Fatal("only 3/6 conditions met should not be eligible")
	}
}

func TestLimitUpDefersFinalTakeProfit(t *testing.T) {
	cfg := DefaultConfig()
	pos := &model.Position{Code: "sh600000", Name: "测试", Shares: 1000, AvgCost: 10, HighSinceBuy: 13, BuyDate: "2026-01-05", TakeStage: 2, PartialTPDone: true}
	m := Metrics{ATR: 0.5, MA10: 12, MA20: 12, MA60: 11, Price: 13, High20: 13}
	q := model.Stock{Code: "sh600000", Price: 13, High: 13, Low: 12, LimitUp: 13}
	h, act := holdingPlan(pos, q, m, cfg, time.Date(2026, 1, 8, 10, 0, 0, 0, time.UTC))
	if act != nil {
		t.Fatalf("limit-up should defer final full take profit: %+v", *act)
	}
	if h.State != "持有" {
		t.Fatalf("state = %s", h.State)
	}
	q.LimitUp = 13.5
	_, act = holdingPlan(pos, q, m, cfg, time.Date(2026, 1, 8, 10, 0, 0, 0, time.UTC))
	if act == nil || act.Kind != "take" || act.Shares != 1000 {
		t.Fatalf("non-limit-up should take profit, got %+v", act)
	}
}
