package loop

import (
	"testing"

	"aiguling/pkg/model"
)

func TestPendingFrozenOnlyPending(t *testing.T) {
	orders := []model.PendingOrder{
		{Side: "buy", Status: "pending", FrozenCash: 1200.5},
		{Side: "buy", Status: "filled", FrozenCash: 9999},
		{Side: "sell", Status: "pending", Code: "sh600000", FrozenShares: 300},
		{Side: "sell", Status: "pending", Code: "sh600000", FrozenShares: 200},
		{Side: "sell", Status: "cancelled", Code: "sh600000", FrozenShares: 100},
	}
	cash, shares := pendingFrozen(orders)
	if cash != 1200.5 || shares["sh600000"] != 500 {
		t.Fatalf("cash=%v shares=%v", cash, shares)
	}
	acct := &model.Account{Positions: []model.Position{{Code: "sh600000", Shares: 800}}}
	if positionShares(acct, "sh600000") != 800 || positionShares(acct, "sz000001") != 0 {
		t.Fatal("positionShares mismatch")
	}
}
