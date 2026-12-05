package matching

import (
	"math"
	"testing"

	"aiguling/pkg/model"
)

func TestBuyFeesAndCash(t *testing.T) {
	e := New()
	acct := &model.Account{Cash: 10000}
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10}
	r := e.Buy(acct, stock, 100, "test")
	if !r.Success {
		t.Fatalf("buy rejected: %s", r.Reason)
	}
	// 1000 元：佣金 5（最低）+ 过户费 0.01
	if math.Abs(acct.Cash-8994.99) > 0.001 {
		t.Fatalf("cash=%v want 8994.99", acct.Cash)
	}
	p := acct.Positions[0]
	if p.Shares != 100 || math.Abs(p.AvgCost-10) > 0.001 {
		t.Fatalf("position=%+v", p)
	}
}

func TestSellFees(t *testing.T) {
	e := New()
	acct := &model.Account{Cash: 0, Positions: []model.Position{{Code: "sh600000", Name: "测试", Shares: 100, AvgCost: 10, BuyDate: "2020-01-01"}}}
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10}
	r := e.Sell(acct, stock, 100, "test")
	if !r.Success {
		t.Fatalf("sell rejected: %s", r.Reason)
	}
	// 卖出 1000：佣金 5 + 印花税 0.5 + 过户费 0.01（万5印花税）
	if math.Abs(acct.Cash-994.49) > 0.001 {
		t.Fatalf("cash=%v want 994.49", acct.Cash)
	}
	if len(acct.Positions) != 0 {
		t.Fatal("position not cleared")
	}
}
