package loop

import (
	"context"
	"testing"

	"aiguling/pkg/matching"
	"aiguling/pkg/model"
)

type pendingFakeStore struct {
	*fakeLoopStore
	pending []model.Order
}

func (s *pendingFakeStore) PendingOrders() ([]model.Order, error) { return s.pending, nil }

func TestExecuteViaOrdersSkipsBuyWhenPendingOrderExists(t *testing.T) {
	base := &fakeLoopStore{}
	st := &pendingFakeStore{fakeLoopStore: base, pending: []model.Order{
		{ID: 1, Code: "sh600000", Side: "buy", Status: "submitted", OrderType: "limit"},
	}}
	gw := &fakeOrderGateway{}
	l := &Loop{
		acct: &model.Account{Cash: 100000}, orders: gw, uid: 9, strategyID: "swing_v1", mode: "auto",
		matcher: matching.NewWithConfig(matching.Config{}), store: st,
	}
	trades, err := l.executeViaOrders(context.Background(), []model.Decision{{
		Code: "sh600000", Action: "buy", Shares: 100, Price: 10, OrderType: "limit", LimitPrice: 9.9, Reason: "低吸", TraceID: "T-dup",
	}}, oddLotQuotes())
	if err != nil {
		t.Fatal(err)
	}
	if len(trades) != 0 || len(gw.reqs) != 0 {
		t.Fatalf("pending buy should block duplicate order: trades=%d reqs=%+v", len(trades), gw.reqs)
	}
	// 已终结挂单不阻止新委托
	st.pending = []model.Order{{ID: 2, Code: "sh600000", Side: "buy", Status: "filled"}}
	if _, err := l.executeViaOrders(context.Background(), []model.Decision{{
		Code: "sh600000", Action: "buy", Shares: 100, Price: 10, OrderType: "limit", LimitPrice: 9.9, Reason: "低吸", TraceID: "T-dup2",
	}}, oddLotQuotes()); err != nil {
		t.Fatal(err)
	}
	if len(gw.reqs) != 1 || gw.reqs[0].OrderType != "limit" || gw.reqs[0].LimitPrice != 9.9 {
		t.Fatalf("expected limit order to pass after previous filled: %+v", gw.reqs)
	}
}
