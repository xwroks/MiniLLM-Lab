package matching

import (
	"math"
	"testing"

	"aiguling/pkg/model"
)

// 可转债：10 张为最小单位、0.001 价位、无印花税/过户费、T+0 当日可卖。
func TestCBTLotAndT0(t *testing.T) {
	e := New()
	acct := &model.Account{Cash: 100000}
	stock := model.Stock{Code: "sh113050", Name: "测试转债", Price: 120.123, Volume: 1e7}

	// 非 10 整数倍拒单
	if r := e.Buy(acct, stock, 15, "test"); r.Success {
		t.Fatalf("15 张应被拒绝: %s", r.Reason)
	}
	r := e.Buy(acct, stock, 10, "test")
	if !r.Success {
		t.Fatalf("买入 10 张失败: %s", r.Reason)
	}
	// 成交价按 0.001 取整（New() 不启用滑点）
	if math.Abs(r.Trade.Price-120.123) > 1e-9 {
		t.Fatalf("price=%v want 120.123", r.Trade.Price)
	}
	amount := r.Trade.Amount
	if math.Abs(amount-1201.23) > 0.01 {
		t.Fatalf("amount=%v", amount)
	}
	// 费用仅佣金（万1，最低 1 元），无印花税/过户费
	if math.Abs(r.Trade.Commission-1) > 1e-9 {
		t.Fatalf("commission=%v want 1", r.Trade.Commission)
	}
	// T+0：当日买入即可卖出
	sell := e.Sell(acct, stock, 10, "test")
	if !sell.Success {
		t.Fatalf("可转债 T+0 卖出失败: %s", sell.Reason)
	}
	if sell.Trade.StampTax != 0 {
		t.Fatalf("可转债不应收印花税: %v", sell.Trade.StampTax)
	}
}

// ETF：100 份起、无印花税与过户费、仍受 T+1 限制。
func TestETFLotAndFees(t *testing.T) {
	e := New()
	acct := &model.Account{Cash: 100000}
	stock := model.Stock{Code: "sh510300", Name: "300ETF", Price: 4.001, Volume: 1e8}
	if r := e.Buy(acct, stock, 150, "test"); r.Success {
		t.Fatalf("150 份应被拒绝: %s", r.Reason)
	}
	r := e.Buy(acct, stock, 100, "test")
	if !r.Success {
		t.Fatalf("买入 ETF 失败: %s", r.Reason)
	}
	// 100 份 * 4.001 = 400.1，佣金最低 5 元，无过户费
	if math.Abs(r.Trade.Commission-5) > 1e-9 {
		t.Fatalf("commission=%v want 5（不含过户费）", r.Trade.Commission)
	}
	if math.Abs(acct.Cash-(100000-400.1-5)) > 0.01 {
		t.Fatalf("cash=%v want %v", acct.Cash, 100000-400.1-5)
	}
	// ETF 为 T+1：当日买入当日卖出被拒
	if s := e.Sell(acct, stock, 100, "test"); s.Success {
		t.Fatal("ETF 当日买入不应允许当日卖出")
	}
}
