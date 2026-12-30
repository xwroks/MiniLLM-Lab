package loop

import (
	"context"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestExperimentVariantStable(t *testing.T) {
	if v, _ := experimentVariant(9, "exec_v1", 0); v != "" {
		t.Fatalf("pct=0 should disable experiment, got %q", v)
	}
	if v, _ := experimentVariant(9, "", 50); v != "" {
		t.Fatalf("empty id should disable experiment, got %q", v)
	}
	v1, b1 := experimentVariant(9, "exec_v1", 50)
	v2, b2 := experimentVariant(9, "exec_v1", 50)
	if v1 != v2 || b1 != b2 {
		t.Fatalf("variant must be stable: %s/%d vs %s/%d", v1, b1, v2, b2)
	}
	if v1 != "limit" && v1 != "market" {
		t.Fatalf("unexpected variant %q", v1)
	}
	if v, _ := experimentVariant(9, "exec_v1", 100); v != "limit" {
		t.Fatalf("pct=100 should be limit, got %q", v)
	}
}

type cancelFakeGW struct {
	*fakeOrderGateway
	canceled []int64
	reasons  []string
}

func (g *cancelFakeGW) Cancel(uid, orderID int64, reason string) error {
	g.canceled = append(g.canceled, orderID)
	g.reasons = append(g.reasons, reason)
	return nil
}

func newReconcileLoop(orders []model.Order, gw *cancelFakeGW) *Loop {
	st := &pendingFakeStore{fakeLoopStore: &fakeLoopStore{}, pending: orders}
	return &Loop{uid: 9, store: st, orders: gw}
}

func TestReconcilePendingBuyOrders(t *testing.T) {
	snap := `{"signal_price":10,"stop":9.0,"atr":0.2,"variant":"limit"}`
	base := model.Order{ID: 7, Code: "sh600000", Side: "buy", Status: "submitted", OrderType: "limit", Actor: "ai_auto", Shares: 200, LimitPrice: 9.9, RiskJSON: snap}

	cases := []struct {
		name     string
		orders   []model.Order
		passed   []model.Decision
		quotes   map[string]model.Stock
		canceled bool
		reason   string
	}{
		{"signal gone", []model.Order{base}, nil, map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 9.95}}, true, "信号失效"},
		{"stop breached", []model.Order{base}, []model.Decision{{Code: "sh600000", Action: "buy", Shares: 200, Price: 9.9, LimitPrice: 9.9}}, map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 8.9}}, true, "止损位"},
		{"entry drift", []model.Order{base}, []model.Decision{{Code: "sh600000", Action: "buy", Shares: 200, Price: 9.6, LimitPrice: 9.5}}, map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 9.8}}, true, "买区漂移"},
		{"within tolerance keep", []model.Order{base}, []model.Decision{{Code: "sh600000", Action: "buy", Shares: 200, Price: 9.95, LimitPrice: 9.93}}, map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 9.97}}, false, ""},
		{"size shrink", []model.Order{base}, []model.Decision{{Code: "sh600000", Action: "buy", Shares: 100, Price: 9.95, LimitPrice: 9.92}}, map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 9.97}}, true, "仓位上限收紧"},
	}
	for _, tc := range cases {
		gw := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
		l := newReconcileLoop(tc.orders, gw)
		l.reconcilePendingBuyOrders(tc.passed, tc.quotes)
		if tc.canceled {
			if len(gw.canceled) != 1 || gw.canceled[0] != 7 {
				t.Fatalf("%s: expected cancel order 7, got %v", tc.name, gw.canceled)
			}
			if !strings.Contains(gw.reasons[0], tc.reason) {
				t.Fatalf("%s: reason want %q got %q", tc.name, tc.reason, gw.reasons[0])
			}
		} else if len(gw.canceled) != 0 {
			t.Fatalf("%s: expected keep, got cancel %v (%s)", tc.name, gw.canceled, gw.reasons)
		}
	}
}

func TestReconcileBuySignalGracePeriod(t *testing.T) {
	now := time.Now()
	snap := `{"signal_price":10,"stop":9.0,"atr":0.2,"variant":"limit"}`
	quotes := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 9.95}}
	// 冷却期内（自动执行间隔 15 分钟 → 宽限 60 分钟）：信号暂缺保留挂单
	recent := model.Order{ID: 71, Code: "sh600000", Side: "buy", Status: "submitted", OrderType: "limit",
		Actor: "ai_auto", Shares: 200, LimitPrice: 9.9, RiskJSON: snap, CreatedAt: now.Add(-10 * time.Minute)}
	gw := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l := newReconcileLoop([]model.Order{recent}, gw)
	l.reconcilePendingBuyOrders(nil, quotes)
	if len(gw.canceled) != 0 {
		t.Fatalf("冷却期内信号暂缺不应撤单，got %v (%v)", gw.canceled, gw.reasons)
	}
	// 冷却期内跌破信号止损位仍立即撤单
	qStop := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 8.95}}
	gwStop := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	ls := newReconcileLoop([]model.Order{recent}, gwStop)
	ls.reconcilePendingBuyOrders(nil, qStop)
	if len(gwStop.canceled) != 1 || !strings.Contains(gwStop.reasons[0], "止损位") {
		t.Fatalf("冷却期内跌破止损应撤单，got %v (%v)", gwStop.canceled, gwStop.reasons)
	}
	// 冷却期已过仍无买入信号：撤单
	old := recent
	old.ID, old.CreatedAt = 72, now.Add(-61*time.Minute)
	gw2 := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l2 := newReconcileLoop([]model.Order{old}, gw2)
	l2.reconcilePendingBuyOrders(nil, quotes)
	if len(gw2.canceled) != 1 || !strings.Contains(gw2.reasons[0], "冷却期") {
		t.Fatalf("冷却期过后信号失效应撤单，got %v (%v)", gw2.canceled, gw2.reasons)
	}
	// 宽限期随自动执行间隔放大（30 分钟间隔 → 60 分钟）
	old2 := recent
	old2.ID, old2.CreatedAt = 73, now.Add(-55*time.Minute)
	gw3 := &cancelFakeGW{fakeOrderGateway: &fakeOrderGateway{}}
	l3 := newReconcileLoop([]model.Order{old2}, gw3)
	l3.cfg.AutoExecute.IntervalMinutes = 30
	l3.reconcilePendingBuyOrders(nil, quotes)
	if len(gw3.canceled) != 0 {
		t.Fatalf("30 分钟间隔下 55 分钟仍在 60 分钟宽限期内，不应撤单，got %v (%v)", gw3.canceled, gw3.reasons)
	}
}

func TestRiskSnapshotJSONRoundTrip(t *testing.T) {
	raw := riskSnapshotJSON(model.Decision{
		Price: 10, OrderType: "limit", LimitPrice: 9.9, Stop: 9.2, Target: 11.5,
		EntryLow: 9.8, EntryHigh: 9.95, ATR: 0.25, ExperimentID: "exec_v1", Variant: "limit", Bucket: 12,
	})
	s := parseExecSnapshot(raw)
	if s.SignalPrice != 10 || s.Stop != 9.2 || s.Target != 11.5 || s.EntryLow != 9.8 || s.EntryHigh != 9.95 || s.ATR != 0.25 || s.Variant != "limit" || s.Bucket != 12 {
		t.Fatalf("snapshot mismatch: %+v raw=%s", s, raw)
	}
	_ = context.Background()
}
