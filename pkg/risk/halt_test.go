package risk

import (
	"strings"
	"testing"

	"aiguling/pkg/model"
)

func TestHaltProviderBlocksBuysOnly(t *testing.T) {
	g := pgate()
	g.SetHaltProvider(func() string { return "演练锁定" })
	acct := &model.Account{Cash: 100000, Positions: []model.Position{{Code: "sh600000", Shares: 1000, AvgCost: 10, CurrentPrice: 10, MarketValue: 10000, TodayBuyShares: 0}}}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10, Amount: 1e9}}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); !strings.Contains(msg, "人工熔断") {
		t.Fatalf("熔断期买入应被拦截，got %q", msg)
	}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 100}, nil); msg != "" || n != 100 {
		t.Fatalf("熔断期卖出应放行: n=%d msg=%s", n, msg)
	}
	g.SetHaltProvider(func() string { return "" })
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); msg != "" {
		t.Fatalf("解除熔断后应放行，got %s", msg)
	}
}
