package matching

import (
	"math"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestSlippageAndPartialFill(t *testing.T) {
	e := NewWithConfig(Config{SlippageBps: 10, MaxParticipationPct: 0.01})
	acct := &model.Account{Cash: 100000}
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10, Volume: 50000, LimitUp: 11, LimitDown: 9}
	// 10bp 买方滑点 -> 10.01；成交量 5 万 × 1% = 500 股，申请 1000 股只能部分成交。
	r := e.Buy(acct, stock, 1000, "建仓")
	if !r.Success {
		t.Fatalf("buy rejected: %s", r.Reason)
	}
	if !r.Partial || r.Trade.Shares != 500 || math.Abs(r.Trade.Price-10.01) > 0.001 {
		t.Fatalf("partial=%v shares=%d price=%.4f reason=%s", r.Partial, r.Trade.Shares, r.Trade.Price, r.Reason)
	}
	if !strings.Contains(r.Reason, "部分成交 500/1000") {
		t.Fatalf("reason=%s", r.Reason)
	}
}

func TestSellSlippageAndLimitDown(t *testing.T) {
	e := NewWithConfig(Config{SlippageBps: 10, MaxParticipationPct: 0})
	acct := &model.Account{Cash: 0, Positions: []model.Position{{Code: "sh600000", Shares: 1000, AvgCost: 10, BuyDate: "2020-01-01"}}}
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10, Volume: 100000, LimitUp: 11, LimitDown: 9}
	r := e.Sell(acct, stock, 500, "止盈")
	if !r.Success || math.Abs(r.Trade.Price-9.99) > 0.001 {
		t.Fatalf("sell price=%.4f success=%v reason=%s", r.Trade.Price, r.Success, r.Reason)
	}
	stock.Price = 9
	r = e.Sell(acct, stock, 100, "止损")
	if r.Success || !strings.Contains(r.Reason, "跌停") {
		t.Fatalf("limit down should reject: %+v", r)
	}
}

func TestSellPartialFill(t *testing.T) {
	e := NewWithConfig(Config{SlippageBps: 0, MaxParticipationPct: 0.01})
	acct := &model.Account{Positions: []model.Position{{Code: "sh600000", Shares: 1000, AvgCost: 10, BuyDate: "2020-01-01"}}}
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10, Volume: 50000, LimitDown: 9}
	r := e.Sell(acct, stock, 1000, "策略止损")
	if !r.Success || !r.Partial || r.Trade.Shares != 500 || r.Trade.Shares >= r.Requested {
		t.Fatalf("partial sell result=%+v", r)
	}
	if acct.Positions[0].Shares != 500 {
		t.Fatalf("remaining=%d", acct.Positions[0].Shares)
	}
}

func TestBuyLimitUpRejected(t *testing.T) {
	e := New()
	acct := &model.Account{Cash: 100000}
	stock := model.Stock{Code: "sh600000", Price: 11, LimitUp: 11}
	if r := e.Buy(acct, stock, 100, "追涨"); r.Success || !strings.Contains(r.Reason, "涨停") {
		t.Fatalf("expected limit-up reject, got %+v", r)
	}
}

func TestT1UsesInjectedClock(t *testing.T) {
	e := New()
	day1 := time.Date(2026, 12, 10, 10, 0, 0, 0, time.Local)
	e.SetClock(func() time.Time { return day1 })
	acct := &model.Account{Cash: 100000}
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10, Volume: 100000}
	if r := e.Buy(acct, stock, 100, "建仓"); !r.Success {
		t.Fatalf("buy failed: %s", r.Reason)
	}
	if r := e.Sell(acct, stock, 100, "止损"); r.Success || !strings.Contains(r.Reason, "T+1") {
		t.Fatalf("same-day sell should be T+1 blocked: %+v", r)
	}
	day2 := day1.AddDate(0, 0, 1)
	e.SetClock(func() time.Time { return day2 })
	acct.Positions[0].TodayBuyDate = day1.Format("2006-01-02")
	if r := e.Sell(acct, stock, 100, "止损"); !r.Success {
		t.Fatalf("next-day sell failed: %s", r.Reason)
	}
}
