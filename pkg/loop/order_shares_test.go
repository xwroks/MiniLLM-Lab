package loop

import (
	"context"
	"testing"

	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/order"
	"aiguling/pkg/store"
)

// fakeLoopStore 仅实现 Loop 记账用到的 SaveAccount；其余 store.Store 方法由嵌入的 nil 接口占位，
// TradesByOrderID/AppendJournal 不在 Store 接口中，类型断言为 false，不会触发 nil 调用。
type fakeLoopStore struct {
	store.Store
	saved []*model.Account
}

func (f *fakeLoopStore) SaveAccount(a *model.Account) error {
	cp := *a
	cp.Positions = append([]model.Position(nil), a.Positions...)
	f.saved = append(f.saved, &cp)
	return nil
}

type fakeOrderGateway struct {
	reqs    []order.PlaceRequest
	fillCap int // >0 时每次最多成交 fillCap 股（模拟参与率/成交量截断）
}

func (f *fakeOrderGateway) Place(ctx context.Context, req order.PlaceRequest) (*model.Order, error) {
	f.reqs = append(f.reqs, req)
	filled := req.Shares
	if f.fillCap > 0 && filled > f.fillCap {
		filled = f.fillCap
	}
	status := "filled"
	if filled < req.Shares {
		status = "partial"
	}
	return &model.Order{
		ID: int64(len(f.reqs)), Code: req.Code, Name: req.Name, Side: req.Side, Action: req.Action,
		Shares: req.Shares, FilledShares: filled, AvgFillPrice: 10, Status: status,
	}, nil
}

func newExecuteLoop(acct *model.Account, gw OrderGateway) (*Loop, *fakeLoopStore) {
	st := &fakeLoopStore{}
	return &Loop{
		acct: acct, orders: gw, uid: 9, strategyID: "swing_v1", mode: "auto",
		matcher: matching.NewWithConfig(matching.Config{}),
		store:   st,
	}, st
}

func TestSellOrderShares(t *testing.T) {
	cases := []struct {
		name                       string
		requested, held, lot, want int
	}{
		{"130股全清", 130, 130, 100, 130},
		{"130股部分卖100", 100, 130, 100, 100},
		{"130股请求120", 120, 130, 100, 100},
		{"200股全清", 200, 200, 100, 200},
		{"200股部分卖100", 100, 200, 100, 100},
		{"请求超过持仓按全清", 150, 130, 100, 130},
		{"仅剩30股零股全清", 30, 30, 100, 30},
		{"持有130仅请求30零股", 30, 130, 100, 0},
		{"可转债13张全清", 13, 13, 10, 13},
		{"可转债13张部分卖10", 10, 13, 10, 10},
		{"无持仓", 100, 0, 100, 0},
		{"数量为0", 0, 130, 100, 0},
		{"单位无效", 130, 130, 0, 0},
		{"持仓30请求20", 20, 30, 100, 0},
	}
	for _, c := range cases {
		if got := sellOrderShares(c.requested, c.held, c.lot); got != c.want {
			t.Errorf("%s: sellOrderShares(%d,%d,%d)=%d want %d", c.name, c.requested, c.held, c.lot, got, c.want)
		}
	}
}

func oddLotAccount(shares int) *model.Account {
	return &model.Account{Cash: 0, Positions: []model.Position{{
		Code: "sh600000", Name: "测试", Shares: shares, AvgCost: 10, CurrentPrice: 10,
		BuyDate: "2020-01-01", HighSinceBuy: 10,
	}}}
}

func oddLotQuotes() map[string]model.Stock {
	return map[string]model.Stock{
		"sh600000": {Code: "sh600000", Name: "测试", Price: 10, PrevClose: 10, LimitUp: 11, LimitDown: 9, Volume: 10_000_000},
	}
}

// TestExecuteViaOrdersFullCloseOddLot 端到端验证 executeViaOrders：130 股持仓收到全清决策时，
// 送往订单网关的是 130 股（而不是被整手截断成 100 股），动作归为 close。
func TestExecuteViaOrdersFullCloseOddLot(t *testing.T) {
	gw := &fakeOrderGateway{}
	l, _ := newExecuteLoop(oddLotAccount(130), gw)
	trades, err := l.executeViaOrders(context.Background(), []model.Decision{{
		Code: "sh600000", Name: "测试", Action: "sell", Shares: 130,
		Reason: "AI复核退出：跌破均线", TraceID: "T9-oddlot",
	}}, oddLotQuotes())
	if err != nil {
		t.Fatal(err)
	}
	if len(gw.reqs) != 1 {
		t.Fatalf("应下 1 笔卖单，got %d", len(gw.reqs))
	}
	req := gw.reqs[0]
	if req.Shares != 130 || req.Action != "close" || req.Side != "sell" {
		t.Fatalf("130 股全清应下单 130 股/close/sell，got shares=%d action=%s side=%s", req.Shares, req.Action, req.Side)
	}
	if len(trades) != 1 || trades[0].Shares != 130 {
		t.Fatalf("成交应为 130 股: %+v", trades)
	}
}

func TestExecuteViaOrdersTailClearAndPartial(t *testing.T) {
	t.Run("剩余30股零股全清", func(t *testing.T) {
		gw := &fakeOrderGateway{}
		l, _ := newExecuteLoop(oddLotAccount(30), gw)
		if _, err := l.executeViaOrders(context.Background(), []model.Decision{{
			Code: "sh600000", Action: "sell", Shares: 30, Reason: "AI复核退出：清仓零股", TraceID: "T9-tail",
		}}, oddLotQuotes()); err != nil {
			t.Fatal(err)
		}
		if len(gw.reqs) != 1 || gw.reqs[0].Shares != 30 || gw.reqs[0].Action != "close" {
			t.Fatalf("30 股零股全清应下单 30 股/close，got %+v", gw.reqs)
		}
	})

	t.Run("130股部分卖120股截为100股", func(t *testing.T) {
		gw := &fakeOrderGateway{}
		l, st := newExecuteLoop(oddLotAccount(130), gw)
		if _, err := l.executeViaOrders(context.Background(), []model.Decision{{
			Code: "sh600000", Action: "sell", Shares: 120,
			Reason: "分批止盈①：达到1.0R，卖出100股，剩余仓位上移止损", TraceID: "T9-partial",
		}}, oddLotQuotes()); err != nil {
			t.Fatal(err)
		}
		if len(gw.reqs) != 1 || gw.reqs[0].Shares != 100 || gw.reqs[0].Action != "reduce" {
			t.Fatalf("130 股部分卖 120 应截为 100 股/reduce，got %+v", gw.reqs)
		}
		// 部分成交应按已成交阶段推进：① 成交部分即标记 TakeStage=1 并持久化。
		if got := l.acct.Positions[0].TakeStage; got != 1 || !l.acct.Positions[0].PartialTPDone {
			t.Fatalf("部分成交①应推进阶段: TakeStage=%d PartialTPDone=%v", got, l.acct.Positions[0].PartialTPDone)
		}
		if len(st.saved) != 1 {
			t.Fatalf("阶段推进应保存账户 1 次，got %d", len(st.saved))
		}
	})

	t.Run("买入仍按整手向下取整", func(t *testing.T) {
		gw := &fakeOrderGateway{}
		l, _ := newExecuteLoop(&model.Account{Cash: 100000}, gw)
		if _, err := l.executeViaOrders(context.Background(), []model.Decision{{
			Code: "sh600000", Action: "buy", Shares: 150, Reason: "建仓", TraceID: "T9-buy",
		}}, oddLotQuotes()); err != nil {
			t.Fatal(err)
		}
		if len(gw.reqs) != 1 || gw.reqs[0].Shares != 100 || gw.reqs[0].Action != "open" || gw.reqs[0].Side != "buy" {
			t.Fatalf("买入 150 股应整手取整为 100 股/open，got %+v", gw.reqs)
		}
	})
}
