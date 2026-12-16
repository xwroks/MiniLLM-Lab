package loop

import (
	"context"
	"testing"

	"aiguling/pkg/model"
)

func partialTestAccount(shares, takeStage int) *model.Account {
	return &model.Account{Cash: 0, Positions: []model.Position{{
		Code: "sh600000", Name: "测试", Shares: shares, AvgCost: 10, CurrentPrice: 10,
		BuyDate: "2020-01-01", HighSinceBuy: 10, TakeStage: takeStage,
	}}}
}

// TestPartialFillAdvancesStageAndPreventsDuplicate 验证真实部分成交（0<Filled<d.Shares）时：
// ① 按已成交推进 TakeStage/PartialTPDone 并持久化；下一轮同阶段不再重复下单；下一阶段仍可下单。
func TestPartialFillAdvancesStageAndPreventsDuplicate(t *testing.T) {
	ctx := context.Background()
	quotes := oddLotQuotes()
	gw := &fakeOrderGateway{fillCap: 100}
	l, st := newExecuteLoop(partialTestAccount(700, 0), gw)

	take1 := model.Decision{Code: "sh600000", Name: "测试", Action: "sell", Shares: 200,
		Reason: "分批止盈①：达到1.0R，卖出200股，剩余仓位上移止损", TraceID: "T9-partial-1"}
	trades, err := l.executeViaOrders(ctx, []model.Decision{take1}, quotes)
	if err != nil {
		t.Fatal(err)
	}
	if len(trades) != 1 || trades[0].Shares != 100 {
		t.Fatalf("部分成交应回报 100 股: %+v", trades)
	}
	if len(gw.reqs) != 1 || gw.reqs[0].Shares != 200 || gw.reqs[0].Action != "reduce" {
		t.Fatalf("委托应为 200 股/reduce，got %+v", gw.reqs)
	}
	pos := l.acct.Positions[0]
	if pos.TakeStage != 1 || !pos.PartialTPDone {
		t.Fatalf("部分成交①应推进 TakeStage=1/PartialTPDone=true，got stage=%d done=%v", pos.TakeStage, pos.PartialTPDone)
	}
	if len(st.saved) != 1 {
		t.Fatalf("阶段推进后应保存账户 1 次，got %d", len(st.saved))
	}

	// 下一轮量化策略可能再次给出同一阶段 ①：应被去重，不再重复下卖单（余量由订单 Worker 续撮）。
	take1Next := take1
	take1Next.TraceID = "T9-partial-1b"
	trades, err = l.executeViaOrders(ctx, []model.Decision{take1Next}, quotes)
	if err != nil {
		t.Fatal(err)
	}
	if len(trades) != 0 || len(gw.reqs) != 1 {
		t.Fatalf("同阶段①不应重复下单: reqs=%d trades=%d", len(gw.reqs), len(trades))
	}

	// 下一阶段 ② 仍可正常下单并推进到 TakeStage=2。
	take2 := model.Decision{Code: "sh600000", Name: "测试", Action: "sell", Shares: 200,
		Reason: "分批止盈②：达到1.8R，卖出200股，剩余仓位跟踪止盈", TraceID: "T9-partial-2"}
	if _, err := l.executeViaOrders(ctx, []model.Decision{take2}, quotes); err != nil {
		t.Fatal(err)
	}
	if len(gw.reqs) != 2 || gw.reqs[1].Reason != take2.Reason {
		t.Fatalf("下一阶段②应正常下单，got %+v", gw.reqs)
	}
	if got := l.acct.Positions[0].TakeStage; got != 2 {
		t.Fatalf("②部分成交后 TakeStage 应=2，got %d", got)
	}
}

// TestPartialFillStageRules 覆盖“只对真实部分成交且仅对本单对应止盈阶段/止损标记推进”：
// ③全清、普通退出不设 stage；止损部分成交标记 StopLossTriggered；全成①仍按原逻辑推进。
func TestPartialFillStageRules(t *testing.T) {
	ctx := context.Background()
	quotes := oddLotQuotes()
	cases := []struct {
		name       string
		shares     int
		decision   model.Decision
		fillCap    int
		wantStage  int
		wantStop   bool
		wantSaved  int
		wantAction string
	}{
		{
			name: "③全清部分成交不设阶段", shares: 700,
			decision: model.Decision{Code: "sh600000", Name: "测试", Action: "sell", Shares: 700,
				Reason: "分批止盈③：达到2.8R，全部兑现700股", TraceID: "T9-r3"},
			fillCap: 100, wantStage: 0, wantStop: false, wantSaved: 0, wantAction: "close",
		},
		{
			name: "普通退出部分成交不设阶段", shares: 700,
			decision: model.Decision{Code: "sh600000", Name: "测试", Action: "sell", Shares: 200,
				Reason: "AI复核退出：跌破均线", TraceID: "T9-ordinary"},
			fillCap: 100, wantStage: 0, wantStop: false, wantSaved: 0, wantAction: "reduce",
		},
		{
			name: "止损部分成交标记已触发", shares: 700,
			decision: model.Decision{Code: "sh600000", Name: "测试", Action: "sell", Shares: 700,
				Reason: "策略止损：现价9.50 跌破止损9.60", TraceID: "T9-stop"},
			fillCap: 100, wantStage: 0, wantStop: true, wantSaved: 1, wantAction: "close",
		},
		{
			name: "全成①仍推进阶段1", shares: 700,
			decision: model.Decision{Code: "sh600000", Name: "测试", Action: "sell", Shares: 100,
				Reason: "分批止盈①：达到1.0R，卖出100股，剩余仓位上移止损", TraceID: "T9-full1"},
			fillCap: 0, wantStage: 1, wantStop: false, wantSaved: 1, wantAction: "reduce",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := &fakeOrderGateway{fillCap: c.fillCap}
			l, st := newExecuteLoop(partialTestAccount(c.shares, 0), gw)
			if _, err := l.executeViaOrders(ctx, []model.Decision{c.decision}, quotes); err != nil {
				t.Fatal(err)
			}
			if len(gw.reqs) != 1 || gw.reqs[0].Action != c.wantAction {
				t.Fatalf("req=%+v want action=%s", gw.reqs, c.wantAction)
			}
			pos := l.acct.Positions[0]
			if pos.TakeStage != c.wantStage {
				t.Errorf("TakeStage=%d want %d", pos.TakeStage, c.wantStage)
			}
			if pos.PartialTPDone != (c.wantStage > 0) {
				t.Errorf("PartialTPDone=%v want %v", pos.PartialTPDone, c.wantStage > 0)
			}
			if pos.StopLossTriggered != c.wantStop {
				t.Errorf("StopLossTriggered=%v want %v", pos.StopLossTriggered, c.wantStop)
			}
			if len(st.saved) != c.wantSaved {
				t.Errorf("SaveAccount 次数=%d want %d", len(st.saved), c.wantSaved)
			}
		})
	}
}
