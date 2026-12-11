package order

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

type fakeQuotes struct {
	q model.Stock
}

func (f *fakeQuotes) GetQuote(code string) (model.Stock, error) {
	q := f.q
	q.Code = code
	if q.Name == "" {
		q.Name = "测试股"
	}
	return q, nil
}

func testService(t *testing.T) (*Service, *store.DB, *fakeQuotes, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "order.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	u, err := db.CreateUser("order_user", "h", "s", "order_user", "", "member")
	if err != nil {
		t.Fatal(err)
	}
	acct := &model.Account{Cash: 100000, CreatedAt: time.Now(), UpdatedAt: time.Now(), Positions: []model.Position{}}
	if err := db.User(u.ID).SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	q := &fakeQuotes{q: model.Stock{Code: "sh600000", Name: "浦发银行", Price: 10, PrevClose: 10, LimitUp: 11, LimitDown: 9, Volume: 10_000_000}}
	svc := New(db, q, config.GameConfig{
		MinPositions: 1, MaxPositions: 10, MaxSingleWeight: 0.25,
	}, config.ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01})
	return svc, db, q, u.ID
}

func TestMarketBuyCreatesPositionAndLot(t *testing.T) {
	svc, db, _, uid := testService(t)
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Actor: "human", Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "测试买入",
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "filled" || o.FilledShares != 100 {
		t.Fatalf("order=%+v", o)
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(acct.Positions) != 1 || acct.Positions[0].Shares != 100 {
		t.Fatalf("positions=%+v", acct.Positions)
	}
	if acct.Cash >= 100000 {
		t.Fatalf("cash not deducted: %.2f", acct.Cash)
	}
	var lots int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM position_lots WHERE user_id=? AND code=?`, uid, "sh600000").Scan(&lots); err != nil {
		t.Fatal(err)
	}
	if lots != 1 {
		t.Fatalf("lots=%d", lots)
	}
}

func TestLimitBuyPendingAndCancel(t *testing.T) {
	svc, db, _, uid := testService(t)
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.50, Shares: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "submitted" {
		t.Fatalf("order=%+v", o)
	}
	acct, _ := db.User(uid).LoadAccount()
	if acct.Cash != 100000 {
		t.Fatalf("pending order must not deduct cash: %.2f", acct.Cash)
	}
	if err := svc.Cancel(uid, o.ID, "测试撤单"); err != nil {
		t.Fatal(err)
	}
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.Status != "canceled" || got.FrozenCash != 0 {
		t.Fatalf("canceled order=%+v", got)
	}
}

func TestLimitBuyFillsWhenPriceCrosses(t *testing.T) {
	svc, db, q, uid := testService(t)
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.50, Shares: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	q.q.Price = 9.40
	svc.tick()
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.Status != "filled" || got.FilledShares != 100 {
		t.Fatalf("order after tick=%+v", got)
	}
	if got.AvgFillPrice != 9.40 {
		t.Fatalf("限价单应按不高于限价的最新价成交，实际 %.4f", got.AvgFillPrice)
	}
}

func TestConditionalStopBuyFreezesAndTriggers(t *testing.T) {
	svc, db, q, uid := testService(t)
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "stop", TriggerPrice: 10.60, Shares: 100, Reason: "突破买入",
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "trigger_wait" || o.TriggerType != "stop" || o.FrozenCash <= 0 {
		t.Fatalf("conditional order=%+v", o)
	}
	acct, _ := db.User(uid).LoadAccount()
	if acct.Cash != 100000 {
		t.Fatalf("条件单挂单不应直接扣款: %.2f", acct.Cash)
	}
	q.q.Price = 10.70
	svc.tick()
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.Status != "filled" || got.FilledShares != 100 {
		t.Fatalf("触发后订单=%+v", got)
	}
}

func TestConditionalTriggerRules(t *testing.T) {
	cases := []struct {
		side, typ string
		trigger   float64
		price     float64
		want      bool
	}{
		{"sell", "stop", 9.5, 9.4, true},
		{"sell", "stop", 9.5, 9.6, false},
		{"sell", "take_profit", 11, 11.1, true},
		{"sell", "take_profit", 11, 10.9, false},
		{"buy", "stop", 10.5, 10.6, true},
		{"buy", "take_profit", 9.5, 9.4, true},
	}
	for _, c := range cases {
		o := &model.Order{Side: c.side, TriggerType: c.typ, TriggerPrice: c.trigger}
		if got := triggered(o, c.price); got != c.want {
			t.Fatalf("%s/%s trigger=%.2f price=%.2f got=%v want=%v", c.side, c.typ, c.trigger, c.price, got, c.want)
		}
	}
}

func TestConditionalRequiresTriggerPrice(t *testing.T) {
	svc, _, _, uid := testService(t)
	_, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "reduce",
		OrderType: "stop", Shares: 100,
	})
	if err == nil {
		t.Fatal("缺少触发价应被拒绝")
	}
}

func TestConditionalCancelReleasesFreeze(t *testing.T) {
	svc, db, _, uid := testService(t)
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "stop", TriggerPrice: 10.60, Shares: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Cancel(uid, o.ID, "撤销条件单"); err != nil {
		t.Fatal(err)
	}
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.Status != "canceled" || got.FrozenCash != 0 {
		t.Fatalf("撤销后=%+v", got)
	}
}

func TestSellRecordsCostBasisAndRealizedPnL(t *testing.T) {
	svc, db, q, uid := testService(t)
	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "建仓",
	}); err != nil {
		t.Fatal(err)
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	for i := range acct.Positions {
		if acct.Positions[i].Code == "sh600000" {
			acct.Positions[i].TodayBuyShares = 0
		}
	}
	if err := db.User(uid).SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	q.q.Price = 11.00
	sell, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 100, Reason: "止盈",
	})
	if err != nil {
		t.Fatal(err)
	}
	trades, err := db.User(uid).TradesByOrderID(sell.ID)
	if err != nil || len(trades) != 1 {
		t.Fatalf("trades=%+v err=%v", trades, err)
	}
	tr := trades[0]
	if tr.CostBasis <= 1000 || tr.CostBasis > 1010 {
		t.Fatalf("cost basis=%.4f", tr.CostBasis)
	}
	if tr.RealizedPnL <= 80 {
		t.Fatalf("realized pnl=%.4f", tr.RealizedPnL)
	}
}

func TestAddNormalizedOnExistingPosition(t *testing.T) {
	svc, db, _, uid := testService(t)
	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "建仓",
	}); err != nil {
		t.Fatal(err)
	}
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.Action != "add" {
		t.Fatalf("已持仓再买应归一化为 add，实际 %s", o.Action)
	}
	acct, _ := db.User(uid).LoadAccount()
	if len(acct.Positions) != 1 || acct.Positions[0].Shares != 200 {
		t.Fatalf("positions=%+v", acct.Positions)
	}
}

func TestSellWithoutPositionRejected(t *testing.T) {
	svc, _, _, uid := testService(t)
	_, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "reduce",
		OrderType: "market", Shares: 100,
	})
	if err == nil {
		t.Fatal("sell without position must fail")
	}
}

func TestIdempotencyReturnsSameOrder(t *testing.T) {
	svc, db, _, uid := testService(t)
	req := PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, IdempotencyKey: "same-key",
	}
	a, err := svc.Place(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.Place(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("idempotency broken: %d vs %d", a.ID, b.ID)
	}
	var n int
	_ = db.DB().QueryRow(`SELECT COUNT(1) FROM orders WHERE user_id=?`, uid).Scan(&n)
	if n != 1 {
		t.Fatalf("orders=%d", n)
	}
}

func TestT1BlocksSameDaySell(t *testing.T) {
	svc, _, _, uid := testService(t)
	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100,
	}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "reduce",
		OrderType: "market", Shares: 100, Reason: "测试卖出",
	})
	if err == nil {
		t.Fatal("same-day sell must be blocked by T+1")
	}
}

// seedPosition 建仓 100 股并解除 T+1 锁定，供条件单测试使用。
func seedPosition(t *testing.T, svc *Service, db *store.DB, uid int64) {
	t.Helper()
	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "建仓",
	}); err != nil {
		t.Fatal(err)
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	for i := range acct.Positions {
		if acct.Positions[i].Code == "sh600000" {
			acct.Positions[i].TodayBuyShares = 0
		}
	}
	if err := db.User(uid).SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
}

func TestTrailingStopRatchetsUpAndTriggers(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedPosition(t, svc, db, uid)
	q.q.Price = 10
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "trailing_stop", TrailPct: 5, Shares: 100, Reason: "移动止损",
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "trigger_wait" || o.TriggerPrice != 9.5 {
		t.Fatalf("初始移动止损=%+v", o)
	}
	q.q.Price = 12
	svc.tick()
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.Status != "trigger_wait" || got.TriggerPrice != 11.4 || got.ExtremePrice != 12 {
		t.Fatalf("上移后=%+v", got)
	}
	q.q.Price = 11.3
	svc.tick()
	got, _ = db.User(uid).LoadOrder(o.ID)
	if got.Status != "filled" || got.FilledShares != 100 {
		t.Fatalf("触发后=%+v", got)
	}
}

func TestTrailingStopNeverMovesDown(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedPosition(t, svc, db, uid)
	q.q.Price = 10
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "trailing_stop", TrailPct: 5, Shares: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	q.q.Price = 11
	svc.tick()
	q.q.Price = 10.8
	svc.tick()
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.ExtremePrice != 11 || got.TriggerPrice != 10.45 {
		t.Fatalf("极值价不应回落=%+v", got)
	}
}

func TestTriggerProtectionWaitsForLimitPrice(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedPosition(t, svc, db, uid)
	q.q.Price = 10
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "stop", TriggerPrice: 9.5, LimitPrice: 9.4, Shares: 100, Reason: "止损带保护",
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != "trigger_wait" {
		t.Fatalf("条件单=%+v", o)
	}
	q.q.Price = 9.3
	svc.tick()
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.Status != "submitted" || got.FilledShares != 0 {
		t.Fatalf("保护价未满足应转限价挂单=%+v", got)
	}
	q.q.Price = 9.45
	svc.tick()
	got, _ = db.User(uid).LoadOrder(o.ID)
	if got.Status != "filled" {
		t.Fatalf("保护价满足后应成交=%+v", got)
	}
}

func TestBracketCancelsSiblingAfterFill(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedPosition(t, svc, db, uid)
	q.q.Price = 10
	stop, tp, err := svc.PlaceBracket(context.Background(), BracketRequest{
		PlaceRequest: PlaceRequest{
			UserID: uid, Code: "sh600000", Side: "sell", Action: "close", Shares: 100,
		},
		StopPrice: 9.5, TakeProfitPrice: 11,
	})
	if err != nil {
		t.Fatal(err)
	}
	if stop == nil || tp == nil || stop.OCOGroup == "" || stop.OCOGroup != tp.OCOGroup {
		t.Fatalf("组合单未绑定同一 OCO 组: stop=%+v tp=%+v", stop, tp)
	}
	q.q.Price = 11.2
	svc.tick()
	gotTP, _ := db.User(uid).LoadOrder(tp.ID)
	gotStop, _ := db.User(uid).LoadOrder(stop.ID)
	if gotTP.Status != "filled" {
		t.Fatalf("止盈腿应成交=%+v", gotTP)
	}
	if gotStop.Status != "canceled" {
		t.Fatalf("止损腿应自动撤销=%+v", gotStop)
	}
}

func TestGTCKeepsOrderUntilExpireDate(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 30, 0, 0, time.Local)
	day := model.Order{TimeInForce: "day"}
	if expireReason(day, now, true) == "" {
		t.Fatal("当日单收盘后应过期")
	}
	if expireReason(day, now, false) != "" {
		t.Fatal("交易时段内当日单不应过期")
	}
	gtc := model.Order{TimeInForce: "gtc", ExpireDate: "2026-12-20"}
	if expireReason(gtc, now, true) != "" {
		t.Fatal("未到期 GTC 单不应过期")
	}
	expired := model.Order{TimeInForce: "gtc", ExpireDate: "2026-12-01"}
	if expireReason(expired, now, false) == "" {
		t.Fatal("已到期 GTC 单应过期")
	}
}

func TestPlaceGTCSetsExpireDate(t *testing.T) {
	svc, db, _, uid := testService(t)
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.0, Shares: 100, TimeInForce: "gtc", GTCDays: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.TimeInForce != "gtc" || o.ExpireDate == "" {
		t.Fatalf("GTC 订单=%+v", o)
	}
	got, _ := db.User(uid).LoadOrder(o.ID)
	if got.ExpireDate != o.ExpireDate {
		t.Fatalf("到期日未落库=%+v", got)
	}
}
