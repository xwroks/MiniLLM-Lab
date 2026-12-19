package loop

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/order"
	"aiguling/pkg/store"
)

type fakeMarketGW struct {
	quotes map[string]model.Stock
}

func (f *fakeMarketGW) GetQuotes(codes []string) (map[string]model.Stock, error) {
	out := make(map[string]model.Stock, len(codes))
	for _, c := range codes {
		if q, ok := f.quotes[c]; ok {
			out[c] = q
		}
	}
	return out, nil
}

func (f *fakeMarketGW) GetBars(code string, count int) ([]model.Bar, error) { return nil, nil }

type fakeOrderQuotes struct {
	quotes map[string]model.Stock
}

func (f *fakeOrderQuotes) GetQuote(code string) (model.Stock, error) {
	q, ok := f.quotes[code]
	if !ok {
		return model.Stock{}, fmt.Errorf("no quote for %s", code)
	}
	return q, nil
}

// TestLoopExecutePartialFillThenWorkerCompletesStage 是 A3 的跨层集成测试：
// Loop.Execute（真实 Gate/OrderGateway/order.Service/SQLite/撮合）因参与率只部分成交 100/200 股，
// 阶段②按已成交推进并落库；随后订单 Worker 下一 tick 续撮剩余 100 股至全成；
// 再下一轮同阶段 ② 被去重不再重复下单。验证订单/成交/fills/批次/账本/持仓/阶段跨层一致。
func TestLoopExecutePartialFillThenWorkerCompletesStage(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "loop_a3.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	u, err := db.CreateUser("loop_a3_user", "h", "s", "loop_a3_user", "", "member")
	if err != nil {
		t.Fatal(err)
	}
	uid := u.ID
	us := db.User(uid)

	acct := &model.Account{Cash: 0, Positions: []model.Position{{
		Code: "sh600000", Name: "测试", Shares: 700, AvgCost: 10, CurrentPrice: 10,
		BuyDate: "2020-01-01", HighSinceBuy: 10, MarketValue: 7000,
	}}}
	if err := us.SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO position_lots
		(user_id, code, buy_date, available_date, shares, remaining, cost_price, fees, actor, strategy_id, order_id, created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		uid, "sh600000", "2020-01-01", "2020-01-02", 700, 700, 10, 0, "seed", "swing_v1", 0, time.Now().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}

	quote := model.Stock{
		Code: "sh600000", Name: "测试", Price: 10, PrevClose: 10, LimitUp: 11, LimitDown: 9,
		Volume: 10_000, Amount: 1e7,
	}
	gw := &fakeMarketGW{quotes: map[string]model.Stock{"sh600000": quote}}
	cfg := config.DefaultConfig()
	cfg.Game = config.GameConfig{
		MaxCapital: 1000000, MinDeposit: 10000, MinPositions: 0, MaxPositions: 10,
		EnforceMinPositions: false, MaxSingleWeight: 1, MaxUsers: 100, StartDays: 1,
	}
	cfg.Execution = config.ExecutionConfig{SlippageBps: 0, MaxParticipationPct: 0.01} // 10_000×1% = 100 股/次

	l := New(cfg, nil, acct, us)
	l.SetUID(uid)
	l.gw = gw
	l.prov.gw = gw
	l.strategyID = "swing_v1"
	l.mode = "auto"
	svc := order.New(db, &fakeOrderQuotes{quotes: map[string]model.Stock{"sh600000": quote}}, cfg.Game, cfg.Execution)
	svc.SetAccountProvider(func(int64) *model.Account { return l.acct })
	svc.SetAccountLocker(func(int64) *sync.Mutex { return l.AccountLock() })
	svc.SetTradingOpen(func() bool { return true })
	l.SetOrderGateway(svc)

	decision := model.Decision{
		Code: "sh600000", Name: "测试", Action: "sell", Shares: 200,
		Reason: "分批止盈②：达到1.8R，卖出200股，剩余仓位跟踪止盈",
	}

	// 1) Loop.Execute：首次同步仅成交 100 股（partial），阶段②立即推进并随 SaveAccount 落库。
	trades, err := l.Execute(context.Background(), []model.Decision{decision})
	if err != nil {
		t.Fatalf("Execute 部分成交失败: %v", err)
	}
	if len(trades) != 1 || trades[0].Shares != 100 {
		t.Fatalf("Loop.Execute 同步回报应为 1 笔 100 股: %+v", trades)
	}
	dbAcct, err := us.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(dbAcct.Positions) != 1 || dbAcct.Positions[0].Shares != 600 {
		t.Fatalf("首次部分成交后持仓应 600: %+v", dbAcct.Positions)
	}
	if dbAcct.Positions[0].TakeStage != 2 || !dbAcct.Positions[0].PartialTPDone {
		t.Fatalf("部分成交应推进阶段②并落库: stage=%d done=%v", dbAcct.Positions[0].TakeStage, dbAcct.Positions[0].PartialTPDone)
	}
	pending, err := us.PendingOrders()
	if err != nil || len(pending) != 1 {
		t.Fatalf("应留 1 笔 partial 市价余单: pending=%+v err=%v", pending, err)
	}
	orderID := pending[0].ID
	if pending[0].Status != "partial" || pending[0].FilledShares != 100 || pending[0].FrozenShares != 100 || pending[0].OrderType != "market" {
		t.Fatalf("余单状态异常: %+v", pending[0])
	}

	// 2) 订单 Worker（真实 RunWorker 循环，2s tick）续撮剩余 100 股：订单全成 200、持仓 500、阶段仍为 2。
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		svc.RunWorker(workerCtx)
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if cur, err := us.LoadOrder(orderID); err == nil && cur != nil && cur.Status == "filled" {
			break
		}
		if time.Now().After(deadline) {
			cancelWorker()
			<-workerDone
			t.Fatalf("等待 Worker 续撮超时: %+v", pending[0])
		}
		time.Sleep(50 * time.Millisecond)
	}
	cancelWorker()
	<-workerDone
	got, err := us.LoadOrder(orderID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "filled" || got.FilledShares != 200 || got.FrozenShares != 0 {
		t.Fatalf("Worker 续撮后订单应全成 200: %+v", got)
	}
	dbAcct, err = us.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(dbAcct.Positions) != 1 || dbAcct.Positions[0].Shares != 500 || dbAcct.Positions[0].TakeStage != 2 {
		t.Fatalf("续撮后持仓应 500 且阶段保持 2: %+v", dbAcct.Positions)
	}
	if memPos := l.acct.Positions; len(memPos) != 1 || memPos[0].Shares != 500 {
		t.Fatalf("内存账户应同步为 500: %+v", memPos)
	}
	tradesDB, err := us.TradesByOrderID(orderID)
	if err != nil {
		t.Fatal(err)
	}
	totalTrades := 0
	for _, tr := range tradesDB {
		totalTrades += tr.Shares
	}
	if len(tradesDB) != 2 || totalTrades != 200 {
		t.Fatalf("跨层成交应为 2 笔合计 200 股: len=%d total=%d", len(tradesDB), totalTrades)
	}
	var fillCount, fillShares int
	if err := db.DB().QueryRow(`SELECT COUNT(1), COALESCE(SUM(shares),0) FROM trades WHERE order_id=?`, orderID).Scan(&fillCount, &fillShares); err != nil {
		t.Fatal(err)
	}
	if fillCount != 2 || fillShares != 200 {
		t.Fatalf("trades 应 2 笔成交合计 200: count=%d shares=%d", fillCount, fillShares)
	}
	var remainingLots int
	if err := db.DB().QueryRow(`SELECT COALESCE(SUM(remaining),0) FROM position_lots WHERE user_id=? AND code=?`, uid, "sh600000").Scan(&remainingLots); err != nil {
		t.Fatal(err)
	}
	if remainingLots != 500 {
		t.Fatalf("批次剩余应 500: %d", remainingLots)
	}
	// 当日账本应记录首次 + 续撮两笔卖出共 200 股。
	var raw string
	if err := db.DB().QueryRow(`SELECT trades_json FROM ledger WHERE user_id=? ORDER BY date DESC LIMIT 1`, uid).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var ledgerTrades []model.Trade
	if err := json.Unmarshal([]byte(raw), &ledgerTrades); err != nil {
		t.Fatal(err)
	}
	ledgerSellShares := 0
	for _, tr := range ledgerTrades {
		if tr.Side == "sell" {
			ledgerSellShares += tr.Shares
		}
	}
	if len(ledgerTrades) != 2 || ledgerSellShares != 200 {
		t.Fatalf("当日账本应含 2 笔卖出共 200 股: len=%d sellShares=%d", len(ledgerTrades), ledgerSellShares)
	}

	// 3) 下一轮同阶段②：应被阶段去重跳过，不再下重复卖单。
	dupTrades, err := l.Execute(context.Background(), []model.Decision{decision})
	if err != nil {
		t.Fatalf("重复阶段调用不应报错: %v", err)
	}
	if len(dupTrades) != 0 {
		t.Fatalf("同阶段②不应重复下单，got trades=%+v", dupTrades)
	}
	var orderCount int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM orders WHERE user_id=?`, uid).Scan(&orderCount); err != nil {
		t.Fatal(err)
	}
	if orderCount != 1 {
		t.Fatalf("同阶段不应新增订单，orders=%d", orderCount)
	}
}
