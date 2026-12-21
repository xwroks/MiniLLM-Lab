package order

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// latestLedgerTrades 返回最新日账本 trades_json 中的成交列表，验证 Worker 续撮成交计入当日账本。
func latestLedgerTrades(t *testing.T, db *store.DB, uid int64) []model.Trade {
	t.Helper()
	var raw string
	if err := db.DB().QueryRow(`SELECT trades_json FROM ledger WHERE user_id=? ORDER BY date DESC LIMIT 1`, uid).Scan(&raw); err != nil {
		t.Fatalf("读取当日账本失败: %v", err)
	}
	var trades []model.Trade
	if err := json.Unmarshal([]byte(raw), &trades); err != nil {
		t.Fatalf("解析账本 trades_json 失败: %v", err)
	}
	return trades
}

// TestPartialMarketSellResumesInWorker 验证 A3 方案（市价余单续撮）：
// 200 股市价卖单因成交量参与率只成 100 股（partial，冻结 100 股），
// Worker 下一 tick 跳过 marketable 续撮剩余 100 股至全成；成交/回报/批次/事件与持仓均正确、不超卖。
func TestPartialMarketSellResumesInWorker(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedOddLotPosition(t, svc, db, uid, 200)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	q.q.Price = 10.0
	q.q.Volume = 10_000 // 参与率 1% → 每次最多成交 100 股

	first, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 200, Reason: "AI复核退出：跌破均线",
	})
	if err != nil {
		t.Fatalf("部分成交下单失败: %v", err)
	}
	if first.Status != "partial" || first.FilledShares != 100 || first.FrozenShares != 100 || first.FrozenCash != 0 {
		t.Fatalf("首次应部分成交 100/200 并冻结余量 100: %+v", first)
	}
	if len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("首次成交后持仓应剩 100: %+v", mem.Positions)
	}
	if trades, _ := db.User(uid).TradesByOrderID(first.ID); len(trades) != 1 || trades[0].Shares != 100 {
		t.Fatalf("首次成交应写 1 笔 100 股成交: %+v", trades)
	}

	// Worker 下一 tick 续撮剩余 100 股。
	svc.tick()
	final, err := db.User(uid).LoadOrder(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "filled" || final.FilledShares != 200 || final.FrozenShares != 0 || final.FrozenCash != 0 {
		t.Fatalf("Worker 续撮后订单应全成 200 且释放冻结: %+v", final)
	}
	if len(mem.Positions) != 0 {
		t.Fatalf("续撮完成后内存持仓应清空: %+v", mem.Positions)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(dbAcct.Positions) != 0 || dbAcct.Cash != mem.Cash {
		t.Fatalf("数据库持仓应清空且现金与内存一致: db=%+v mem.Cash=%.2f", dbAcct.Positions, mem.Cash)
	}
	trades, err := db.User(uid).TradesByOrderID(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, tr := range trades {
		total += tr.Shares
	}
	if len(trades) != 2 || total != 200 {
		t.Fatalf("两笔成交合计应=200 股: len=%d total=%d %+v", len(trades), total, trades)
	}
	var fillCount, fillShares int
	if err := db.DB().QueryRow(`SELECT COUNT(1), COALESCE(SUM(shares),0) FROM trades WHERE order_id=?`, first.ID).Scan(&fillCount, &fillShares); err != nil {
		t.Fatal(err)
	}
	if fillCount != 2 || fillShares != 200 {
		t.Fatalf("trades 应 2 笔成交合计 200 股: count=%d shares=%d", fillCount, fillShares)
	}
	// 当日账本 trades_json：种子买入 1 笔 + 续撮卖出 2 笔，合计卖出 200 股（Worker 后续成交计入账本）。
	ledgerTrades := latestLedgerTrades(t, db, uid)
	sellCount, sellShares := 0, 0
	for _, tr := range ledgerTrades {
		if tr.Side == "sell" {
			sellCount++
			sellShares += tr.Shares
		}
	}
	if sellCount != 2 || sellShares != 200 {
		t.Fatalf("当日账本应含 2 笔续撮卖出共 200 股: count=%d shares=%d total=%d", sellCount, sellShares, len(ledgerTrades))
	}
	var remainLots int
	if err := db.DB().QueryRow(`SELECT COALESCE(SUM(remaining),0) FROM position_lots WHERE user_id=? AND code=?`, uid, "sh600000").Scan(&remainLots); err != nil {
		t.Fatal(err)
	}
	if remainLots != 0 {
		t.Fatalf("清仓后批次剩余应为 0: %d", remainLots)
	}
	// 订单事件：创建→首次成交(partial)→续撮成交(filled)。
	rows, err := db.DB().Query(`SELECT COALESCE(json_extract(payload_json,'$.from'),''), COALESCE(json_extract(payload_json,'$.to'),status) FROM events WHERE namespace='system' AND kind='order_event' AND ref_id=? ORDER BY id ASC`, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var events [][2]string
	for rows.Next() {
		var from, to string
		if err := rows.Scan(&from, &to); err != nil {
			t.Fatal(err)
		}
		events = append(events, [2]string{from, to})
	}
	if len(events) != 3 || events[1] != [2]string{"submitted", "partial"} || events[2] != [2]string{"partial", "filled"} {
		t.Fatalf("订单事件状态迁移异常: %+v", events)
	}
	// 再 tick 不应产生重复成交（订单已 filled，不超卖）。
	svc.tick()
	if trades2, _ := db.User(uid).TradesByOrderID(first.ID); len(trades2) != 2 {
		t.Fatalf("全成后再次 tick 不应重复成交: %d", len(trades2))
	}
	if n := countOrderRows(t, db, "trades", "order_id=?", first.ID); n != 2 {
		t.Fatalf("trades 行数=%d want 2", n)
	}
}

// TestPartialMarketBuyResumesInWorkerAndKeepsT1 验证部分买入续撮、多批次/费用/冻结正确且 T+1 不被绕过。
func TestPartialMarketBuyResumesInWorkerAndKeepsT1(t *testing.T) {
	svc, db, q, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	q.q.Price = 10.0
	q.q.Volume = 10_000 // 每次最多成交 100 股
	beforeCash := mem.Cash

	first, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 200, Reason: "建仓",
	})
	if err != nil {
		t.Fatalf("部分买入失败: %v", err)
	}
	if first.Status != "partial" || first.FilledShares != 100 || first.FrozenCash != 1000 {
		t.Fatalf("首次应部分买入 100/200 并冻结余量资金 1000: %+v", first)
	}
	if len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("首次成交后持仓应 100: %+v", mem.Positions)
	}
	if mem.Cash >= beforeCash || math.Abs(mem.Cash-(beforeCash-1005.01)) > 1e-6 {
		t.Fatalf("首次成交现金扣减异常: before=%.2f after=%.2f", beforeCash, mem.Cash)
	}

	svc.tick()
	final, err := db.User(uid).LoadOrder(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "filled" || final.FilledShares != 200 || final.FrozenCash != 0 || final.FrozenShares != 0 {
		t.Fatalf("Worker 续撮后买单应全成 200: %+v", final)
	}
	if len(mem.Positions) != 1 || mem.Positions[0].Shares != 200 {
		t.Fatalf("续撮后持仓应 200: %+v", mem.Positions)
	}
	if mem.Positions[0].TodayBuyDate != chinaDate(time.Now()) || mem.Positions[0].TodayBuyShares != 200 {
		t.Fatalf("续撮后 T+1 标记应累计 200: %+v", mem.Positions[0])
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(dbAcct.Positions) != 1 || dbAcct.Positions[0].Shares != 200 || dbAcct.Cash != mem.Cash {
		t.Fatalf("数据库账户与内存不一致: db=%+v mem.Cash=%.2f", dbAcct, mem.Cash)
	}
	trades, err := db.User(uid).TradesByOrderID(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	totalShares, totalAmount := 0, 0.0
	for _, tr := range trades {
		totalShares += tr.Shares
		totalAmount += tr.Amount
	}
	if len(trades) != 2 || totalShares != 200 || totalAmount < 1999.99 || totalAmount > 2000.01 {
		t.Fatalf("两笔买入成交合计应 200 股/2000 元: len=%d shares=%d amount=%.2f", len(trades), totalShares, totalAmount)
	}
	ledgerTrades := latestLedgerTrades(t, db, uid)
	ledgerShares := 0
	for _, tr := range ledgerTrades {
		if tr.Side == "buy" {
			ledgerShares += tr.Shares
		}
	}
	if len(ledgerTrades) != 2 || ledgerShares != 200 {
		t.Fatalf("当日账本应含 2 笔续撮买入共 200 股: len=%d shares=%d", len(ledgerTrades), ledgerShares)
	}
	// 每笔买入各生成一个批次（两次 fill → 2 个 lot），合计 200 股可卖。
	var lotRows, lotShares int
	if err := db.DB().QueryRow(`SELECT COUNT(1), COALESCE(SUM(shares),0) FROM position_lots WHERE user_id=? AND code=? AND remaining>0`, uid, "sh600000").Scan(&lotRows, &lotShares); err != nil {
		t.Fatal(err)
	}
	if lotRows != 2 || lotShares != 200 {
		t.Fatalf("续撮买入应形成 2 个批次共 200 股: rows=%d shares=%d", lotRows, lotShares)
	}

	// 同日卖出仍受 T+1 拦截（续撮不得绕过 T+1）。
	_, err = svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "reduce",
		OrderType: "market", Shares: 100, Reason: "策略止损",
	})
	if err == nil || !strings.Contains(err.Error(), "T+1") {
		t.Fatalf("续撮买入后同日卖出应被 T+1 拒绝，got err=%v", err)
	}
}

// TestPartialMarketSellResumeRespectsLimitDown 验证余单续撮仍受跌停约束：
// 跌停时续撮被拒且不成交、不超卖；价格恢复后续撮完成。
func TestPartialMarketSellResumeRespectsLimitDown(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedOddLotPosition(t, svc, db, uid, 200)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	q.q.Price = 10.0
	q.q.Volume = 10_000

	first, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 200, Reason: "AI复核退出：跌破均线",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != "partial" || first.FilledShares != 100 {
		t.Fatalf("首次应部分成交 100: %+v", first)
	}

	// 跌停（9.00 = LimitDown）：Worker 续撮应被撮合拒单。
	q.q.Price = 9.0
	svc.tick()
	got, _ := db.User(uid).LoadOrder(first.ID)
	if got.Status != "partial" || got.FilledShares != 100 || got.FrozenShares != 100 {
		t.Fatalf("跌停续撮应被拒且保持 partial: %+v", got)
	}
	if trades, _ := db.User(uid).TradesByOrderID(first.ID); len(trades) != 1 {
		t.Fatalf("跌停续撮不应新增成交: %+v", trades)
	}
	if len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("跌停续撮后持仓应仍为 100: %+v", mem.Positions)
	}

	// 价格恢复：下一 tick 续撮剩余 100 股至全成。
	q.q.Price = 10.0
	svc.tick()
	final, _ := db.User(uid).LoadOrder(first.ID)
	if final.Status != "filled" || final.FilledShares != 200 || final.FrozenShares != 0 {
		t.Fatalf("价格恢复后应续撮至 200 全成: %+v", final)
	}
	if len(mem.Positions) != 0 {
		t.Fatalf("最终应清仓: %+v", mem.Positions)
	}
}

// TestPartialMarketSellResumeCannotOversell 验证续撮以当前可卖持仓为上限，不超卖。
func TestPartialMarketSellResumeCannotOversell(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedOddLotPosition(t, svc, db, uid, 200)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	q.q.Price = 10.0
	q.q.Volume = 10_000

	first, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 200, Reason: "AI复核退出：跌破均线",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != "partial" || len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("首次部分成交后应剩 100 股: order=%+v pos=%+v", first, mem.Positions)
	}

	// 模拟其他路径使持仓降至 50 股（批次同步降至 50），余单 100 股续撮时只能成交 50。
	mem.Positions[0].Shares = 50
	if err := db.User(uid).SaveAccount(mem); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`UPDATE position_lots SET remaining=50 WHERE user_id=? AND code=?`, uid, "sh600000"); err != nil {
		t.Fatal(err)
	}
	svc.tick()
	got, _ := db.User(uid).LoadOrder(first.ID)
	if got.FilledShares != 150 || got.Status != "partial" || got.FrozenShares != 50 {
		t.Fatalf("持仓缩至 50 后余单只能续撮 50（累计 150），不得超卖: %+v", got)
	}
	if len(mem.Positions) != 0 {
		t.Fatalf("持仓应已卖完: %+v", mem.Positions)
	}
	trades, _ := db.User(uid).TradesByOrderID(first.ID)
	total := 0
	for _, tr := range trades {
		total += tr.Shares
	}
	if len(trades) != 2 || total != 150 {
		t.Fatalf("累计成交应 150 股（100+50）: len=%d total=%d", len(trades), total)
	}
	// 再 tick：无持仓，续撮失败但不产生负持仓/超额成交。
	svc.tick()
	got2, _ := db.User(uid).LoadOrder(first.ID)
	if got2.FilledShares != 150 {
		t.Fatalf("无持仓时续撮不得再成交: %+v", got2)
	}
	if dbAcct, _ := db.User(uid).LoadAccount(); len(dbAcct.Positions) != 0 || dbAcct.Cash < 0 {
		t.Fatalf("账户不得出现负持仓/负现金: %+v", dbAcct)
	}
}

// TestWorkerFillObserverCountsContinuationOnly 验证 W1-04：挂单 Worker 续撮成交回调
// 只在续撮成交落库后触发（首次下单 placeFill 不触发），且携带订单来源 Actor 与续撮金额。
func TestWorkerFillObserverCountsContinuationOnly(t *testing.T) {
	svc, db, q, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	q.q.Price = 10.0
	q.q.Volume = 10_000 // 每次最多成交 100 股

	type seen struct {
		actor  string
		amount float64
		shares int
	}
	var got []seen
	svc.SetFillObserver(func(o model.Order, tr model.Trade) {
		got = append(got, seen{actor: o.Actor, amount: tr.Amount, shares: tr.Shares})
	})

	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Actor: "ai_auto", Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 200, Reason: "建仓",
	}); err != nil {
		t.Fatalf("部分买入失败: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("首次下单成交不应触发续撮回调: %+v", got)
	}
	svc.tick()
	if len(got) != 1 || got[0].actor != "ai_auto" || got[0].shares != 100 || math.Abs(got[0].amount-1000) > 0.01 {
		t.Fatalf("Worker 续撮应回调 1 次 ai_auto 100 股/约 1000 元: %+v", got)
	}
}
