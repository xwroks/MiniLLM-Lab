package order

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func countOrderRows(t *testing.T, db *store.DB, table, where string, args ...any) int {
	t.Helper()
	if table == "fills" {
		table = "trades"
	}
	if table == "order_events" {
		table = "events"
		where = strings.ReplaceAll(where, "order_id=", "ref_id=")
		if where == "" {
			where = "kind='order_event'"
		} else {
			where = "kind='order_event' AND " + where
		}
	}
	q := "SELECT COUNT(1) FROM " + table
	if where != "" {
		q += " WHERE " + where
	}
	var n int
	if err := db.DB().QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func loadMemoryAccount(t *testing.T, db *store.DB, uid int64) *model.Account {
	t.Helper()
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if acct == nil {
		acct = &model.Account{Positions: []model.Position{}}
	}
	if acct.Positions == nil {
		acct.Positions = []model.Position{}
	}
	return acct
}

func installMemoryAccount(svc *Service, acct *model.Account) {
	svc.SetAccountProvider(func(int64) *model.Account { return acct })
}

func assertAccountUnchanged(t *testing.T, mem *model.Account, db *store.DB, uid int64, wantCash float64, wantPositions int) {
	t.Helper()
	if mem.Cash != wantCash || len(mem.Positions) != wantPositions {
		t.Fatalf("内存账户未回滚: cash=%.2f positions=%d, want cash=%.2f positions=%d",
			mem.Cash, len(mem.Positions), wantCash, wantPositions)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if dbAcct.Cash != wantCash || len(dbAcct.Positions) != wantPositions {
		t.Fatalf("数据库账户状态异常: cash=%.2f positions=%d, want cash=%.2f positions=%d",
			dbAcct.Cash, len(dbAcct.Positions), wantCash, wantPositions)
	}
}

func TestImmediateFillCommitsOrderAndAccountingAtomically(t *testing.T) {
	svc, db, _, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)

	order, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "原子成交测试", Actor: "tester",
	})
	if err != nil {
		t.Fatalf("立即成交失败: %v", err)
	}
	if order.ID <= 0 || order.Status != "filled" || order.FilledShares != 100 || order.FrozenCash != 0 || order.FrozenShares != 0 {
		t.Fatalf("返回订单状态异常: %+v", order)
	}
	loaded, err := db.User(uid).LoadOrder(order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Status != "filled" || loaded.FilledShares != 100 || loaded.AvgFillPrice <= 0 || loaded.FrozenCash != 0 {
		t.Fatalf("落库订单状态异常: %+v", loaded)
	}
	for _, tc := range []struct {
		table string
		want  int
	}{
		{"orders", 1},
		{"order_events", 2},
		{"trades", 1},
		{"fills", 1},
		{"position_lots", 1},
		{"cash_ledger", 1},
		{"ledger", 1},
	} {
		var got int
		if tc.table == "order_events" || tc.table == "fills" {
			got = countOrderRows(t, db, tc.table, "")
		} else {
			got = countOrderRows(t, db, tc.table, "user_id=?", uid)
		}
		if got != tc.want {
			t.Fatalf("%s 行数=%d, want %d", tc.table, got, tc.want)
		}
	}
	rows, err := db.DB().Query(`SELECT COALESCE(json_extract(payload_json,'$.from'),''), COALESCE(json_extract(payload_json,'$.to'),status), COALESCE(json_extract(payload_json,'$.detail'),detail) FROM events WHERE namespace='system' AND kind='order_event' AND ref_id=? ORDER BY id ASC`, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type event struct{ from, to, detail string }
	var events []event
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.from, &e.to, &e.detail); err != nil {
			t.Fatal(err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].from != "" || events[0].to != "submitted" || events[0].detail != "订单创建" ||
		events[1].from != "submitted" || events[1].to != "filled" || events[1].detail == "" {
		t.Fatalf("订单事件异常: %+v", events)
	}
	if len(events[1].detail) < len("成交 100 股") || events[1].detail[:len("成交 100 股")] != "成交 100 股" {
		t.Fatalf("成交事件详情异常: %q", events[1].detail)
	}
	trades, err := db.User(uid).TradesByOrderID(order.ID)
	if err != nil || len(trades) != 1 || trades[0].OrderID != order.ID || trades[0].Shares != 100 {
		t.Fatalf("成交回报异常: trades=%+v err=%v", trades, err)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if mem.Cash != dbAcct.Cash || mem.Cash >= 100000 || len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("内存账户与数据库不一致: mem=%+v db=%+v", mem, dbAcct)
	}
}

func TestImmediateFillFailureRollsBackAtomically(t *testing.T) {
	cases := []struct {
		name    string
		trigger string
		dropSQL string
	}{
		{
			name:    "trade_insert_failure",
			trigger: `CREATE TRIGGER fail_trade_insert BEFORE INSERT ON trades BEGIN SELECT RAISE(ABORT, 'injected trade failure'); END`,
			dropSQL: `DROP TRIGGER fail_trade_insert`,
		},
		{
			name:    "ledger_insert_failure",
			trigger: `CREATE TRIGGER fail_ledger_insert BEFORE INSERT ON ledger BEGIN SELECT RAISE(ABORT, 'injected ledger failure'); END`,
			dropSQL: `DROP TRIGGER fail_ledger_insert`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, db, _, uid := testService(t)
			mem := loadMemoryAccount(t, db, uid)
			installMemoryAccount(svc, mem)
			if _, err := db.DB().Exec(tc.trigger); err != nil {
				t.Fatalf("创建故障触发器失败: %v", err)
			}
			req := PlaceRequest{
				UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
				OrderType: "market", Shares: 100, Reason: "原子成交失败回滚",
				IdempotencyKey: "atomic-fail-" + tc.name,
			}
			if got, err := svc.Place(context.Background(), req); err == nil {
				t.Fatalf("注入故障后应立即成交失败，却返回订单: %+v", got)
			}
			for _, table := range []string{"orders", "order_events", "trades", "fills", "position_lots", "cash_ledger", "ledger"} {
				if n := countOrderRows(t, db, table, ""); n != 0 {
					t.Fatalf("失败事务回滚不完整：%s 仍残留 %d 行", table, n)
				}
			}
			assertAccountUnchanged(t, mem, db, uid, 100000, 0)

			// 故障解除后用同一幂等键重试：失败事务不应污染幂等键或留下半成品订单。
			if _, err := db.DB().Exec(tc.dropSQL); err != nil {
				t.Fatalf("移除故障触发器失败: %v", err)
			}
			retry, err := svc.Place(context.Background(), req)
			if err != nil {
				t.Fatalf("故障解除后重试失败: %v", err)
			}
			if retry.Status != "filled" || retry.FilledShares != 100 {
				t.Fatalf("重试订单状态异常: %+v", retry)
			}
			if n := countOrderRows(t, db, "orders", ""); n != 1 {
				t.Fatalf("重试后订单数=%d, want 1", n)
			}
			if n := countOrderRows(t, db, "trades", ""); n != 1 {
				t.Fatalf("重试后成交数=%d, want 1", n)
			}
			if n := countOrderRows(t, db, "fills", ""); n != 1 {
				t.Fatalf("重试后回报数=%d, want 1", n)
			}
			if n := countOrderRows(t, db, "position_lots", ""); n != 1 {
				t.Fatalf("重试后批次数=%d, want 1", n)
			}
			if n := countOrderRows(t, db, "cash_ledger", ""); n != 1 {
				t.Fatalf("重试后资金流水数=%d, want 1", n)
			}
			if n := countOrderRows(t, db, "ledger", ""); n != 1 {
				t.Fatalf("重试后账本数=%d, want 1", n)
			}
			dbAcct, err := db.User(uid).LoadAccount()
			if err != nil {
				t.Fatal(err)
			}
			if mem.Cash != dbAcct.Cash || mem.Cash >= 100000 || len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
				t.Fatalf("重试后内存/数据库账户不一致: mem=%+v db=%+v", mem, dbAcct)
			}
		})
	}
}

func TestImmediateFillIdempotencyUsesSingleAtomicCommit(t *testing.T) {
	svc, db, _, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	req := PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "幂等原子成交",
		IdempotencyKey: "atomic-idem-key",
	}
	first, err := svc.Place(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	cashAfterFirst := mem.Cash
	second, err := svc.Place(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.Status != "filled" || second.FilledShares != 100 {
		t.Fatalf("幂等返回订单异常: first=%+v second=%+v", first, second)
	}
	for _, tc := range []struct {
		table string
		want  int
	}{
		{"orders", 1}, {"order_events", 2}, {"trades", 1}, {"fills", 1},
		{"position_lots", 1}, {"cash_ledger", 1}, {"ledger", 1},
	} {
		where := "user_id=?"
		args := []any{uid}
		if tc.table == "order_events" || tc.table == "fills" {
			where = ""
			args = nil
		}
		if n := countOrderRows(t, db, tc.table, where, args...); n != tc.want {
			t.Fatalf("幂等重复下单后 %s 行数=%d, want %d", tc.table, n, tc.want)
		}
	}
	if mem.Cash != cashAfterFirst {
		t.Fatalf("幂等重复下单改变了内存账户: cash=%.2f, want %.2f", mem.Cash, cashAfterFirst)
	}
}

func TestPendingPlacePathRemainsNonFillingThenWorkerCommits(t *testing.T) {
	svc, db, q, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	// 挂单创建不应触碰 trades/ledger；即使用 trades 注入故障也必须能成功创建挂单。
	if _, err := db.DB().Exec(`CREATE TRIGGER fail_trade_insert_pending BEFORE INSERT ON trades BEGIN SELECT RAISE(ABORT, 'pending should not trade'); END`); err != nil {
		t.Fatal(err)
	}
	order, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.5, Shares: 100, Reason: "挂单路径不变",
		IdempotencyKey: "pending-path-key",
	})
	if err != nil {
		t.Fatalf("挂单创建失败: %v", err)
	}
	if order.Status != "submitted" || order.FrozenCash <= 0 || order.FilledShares != 0 {
		t.Fatalf("挂单状态异常: %+v", order)
	}
	if n := countOrderRows(t, db, "orders", "user_id=?", uid); n != 1 {
		t.Fatalf("挂单订单数=%d, want 1", n)
	}
	if n := countOrderRows(t, db, "order_events", "order_id=?", order.ID); n != 1 {
		t.Fatalf("挂单创建事件数=%d, want 1", n)
	}
	if n := countOrderRows(t, db, "trades", ""); n != 0 {
		t.Fatalf("挂单创建不应产生成交，实际 %d", n)
	}
	assertAccountUnchanged(t, mem, db, uid, 100000, 0)

	if _, err := db.DB().Exec(`DROP TRIGGER fail_trade_insert_pending`); err != nil {
		t.Fatal(err)
	}
	q.q.Price = 9.4
	svc.tick()
	got, err := db.User(uid).LoadOrder(order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "filled" || got.FilledShares != 100 || got.FrozenCash != 0 {
		t.Fatalf("挂单 Worker 成交异常: %+v", got)
	}
	if n := countOrderRows(t, db, "trades", ""); n != 1 {
		t.Fatalf("Worker 成交后 trades=%d, want 1", n)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if mem.Cash != dbAcct.Cash || len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("Worker 成交后内存/数据库账户不一致: mem=%+v db=%+v", mem, dbAcct)
	}
}

func TestImmediateFillCancelsOCOGroupAfterCommit(t *testing.T) {
	svc, db, _, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	sibling, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.5, Shares: 100, OCOGroup: "atomic-oco",
		Reason: "OCO 挂单腿",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sibling.Status != "submitted" {
		t.Fatalf("OCO 挂单腿状态异常: %+v", sibling)
	}
	filled, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, OCOGroup: "atomic-oco", Reason: "OCO 立即成交腿",
	})
	if err != nil {
		t.Fatal(err)
	}
	if filled.Status != "filled" || filled.FilledShares != 100 {
		t.Fatalf("OCO 立即成交腿状态异常: %+v", filled)
	}
	gotSibling, err := db.User(uid).LoadOrder(sibling.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotSibling.Status != "canceled" || gotSibling.FrozenCash != 0 {
		t.Fatalf("OCO 另一腿未被自动撤销: %+v", gotSibling)
	}
	if n := countOrderRows(t, db, "trades", "user_id=?", uid); n != 1 {
		t.Fatalf("OCO 立即成交后 trades=%d, want 1", n)
	}
}

func TestConcurrentAtomicPlacesKeepMemoryAccountConsistent(t *testing.T) {
	svc, db, _, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	const n = 5
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := svc.Place(context.Background(), PlaceRequest{
				UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
				OrderType: "market", Shares: 100, Reason: fmt.Sprintf("并发原子成交-%d", i),
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("并发立即成交失败: %v", err)
	}
	if got := countOrderRows(t, db, "orders", "user_id=?", uid); got != n {
		t.Fatalf("订单数=%d, want %d", got, n)
	}
	if got := countOrderRows(t, db, "trades", "user_id=?", uid); got != n {
		t.Fatalf("成交数=%d, want %d", got, n)
	}
	if got := countOrderRows(t, db, "fills", ""); got != n {
		t.Fatalf("回报数=%d, want %d", got, n)
	}
	if got := countOrderRows(t, db, "position_lots", "user_id=?", uid); got != n {
		t.Fatalf("批次数=%d, want %d", got, n)
	}
	if got := countOrderRows(t, db, "ledger", "user_id=?", uid); got != 1 {
		t.Fatalf("当日账本数=%d, want 1", got)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(mem.Positions) != 1 || mem.Positions[0].Shares != n*100 {
		t.Fatalf("并发后内存持仓异常: %+v", mem.Positions)
	}
	if mem.Cash != dbAcct.Cash || len(dbAcct.Positions) != 1 || dbAcct.Positions[0].Shares != n*100 {
		t.Fatalf("并发后内存/数据库账户不一致: mem=%+v db=%+v", mem, dbAcct)
	}
	if mem.Cash >= 100000 {
		t.Fatalf("并发成交未扣减现金: %.2f", mem.Cash)
	}
}

func TestPlaceFillRecordsConditionalTriggerEvent(t *testing.T) {
	svc, db, q, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	order := &model.Order{
		UserID: uid, Actor: "tester", Code: "sh600000", Name: "浦发银行",
		Side: "buy", Action: "open", OrderType: "stop", TriggerType: "stop",
		TriggerPrice: 10.6, Shares: 100, Status: "trigger_wait",
	}
	got, err := svc.placeFill(db.User(uid), mem, order, q.q, "trigger_wait", "触发价 10.600 已满足")
	if err != nil {
		t.Fatalf("条件单立即触发成交失败: %v", err)
	}
	if got.Status != "filled" || got.FilledShares != 100 {
		t.Fatalf("条件单立即成交状态异常: %+v", got)
	}
	rows, err := db.DB().Query(`SELECT COALESCE(json_extract(payload_json,'$.from'),''), COALESCE(json_extract(payload_json,'$.to'),status), COALESCE(json_extract(payload_json,'$.detail'),detail) FROM events WHERE namespace='system' AND kind='order_event' AND ref_id=? ORDER BY id ASC`, got.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type event struct{ from, to, detail string }
	var events []event
	for rows.Next() {
		var e event
		if err := rows.Scan(&e.from, &e.to, &e.detail); err != nil {
			t.Fatal(err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 ||
		events[0].from != "" || events[0].to != "trigger_wait" ||
		events[1].from != "trigger_wait" || events[1].to != "submitted" || events[1].detail != "触发价 10.600 已满足" ||
		events[2].from != "submitted" || events[2].to != "filled" {
		t.Fatalf("条件单立即成交事件序列异常: %+v", events)
	}
}

func TestWorkerFillFailureRestoresMemoryAccountAndRetries(t *testing.T) {
	svc, db, q, uid := testService(t)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	pending, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.5, Shares: 100, Reason: "Worker 失败回滚",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TRIGGER fail_worker_trade BEFORE INSERT ON trades BEGIN SELECT RAISE(ABORT, 'worker trade failure'); END`); err != nil {
		t.Fatal(err)
	}
	q.q.Price = 9.4
	svc.tick()
	got, err := db.User(uid).LoadOrder(pending.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "submitted" || got.FilledShares != 0 || got.FrozenCash <= 0 {
		t.Fatalf("Worker 成交失败后订单不应变为成交: %+v", got)
	}
	if n := countOrderRows(t, db, "trades", ""); n != 0 {
		t.Fatalf("Worker 失败后 trades=%d, want 0", n)
	}
	if n := countOrderRows(t, db, "fills", ""); n != 0 {
		t.Fatalf("Worker 失败后 fills=%d, want 0", n)
	}
	if n := countOrderRows(t, db, "position_lots", ""); n != 0 {
		t.Fatalf("Worker 失败后 position_lots=%d, want 0", n)
	}
	assertAccountUnchanged(t, mem, db, uid, 100000, 0)

	if _, err := db.DB().Exec(`DROP TRIGGER fail_worker_trade`); err != nil {
		t.Fatal(err)
	}
	svc.tick()
	final, err := db.User(uid).LoadOrder(pending.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "filled" || final.FilledShares != 100 {
		t.Fatalf("Worker 故障解除后重试成交失败: %+v", final)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if mem.Cash != dbAcct.Cash || len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("Worker 重试后内存/数据库账户不一致: mem=%+v db=%+v", mem, dbAcct)
	}
}

func TestImmediateSellFailureRollsBackLotsAndPosition(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedPosition(t, svc, db, uid)
	mem := loadMemoryAccount(t, db, uid)
	installMemoryAccount(svc, mem)
	beforeCash := mem.Cash
	if len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("建仓后内存持仓异常: %+v", mem.Positions)
	}
	if _, err := db.DB().Exec(`CREATE TRIGGER fail_sell_trade BEFORE INSERT ON trades BEGIN SELECT RAISE(ABORT, 'sell trade failure'); END`); err != nil {
		t.Fatal(err)
	}
	q.q.Price = 11
	req := PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 100, Reason: "卖出原子失败回滚",
		IdempotencyKey: "atomic-sell-fail",
	}
	if got, err := svc.Place(context.Background(), req); err == nil {
		t.Fatalf("卖出注入故障后应失败，却返回订单: %+v", got)
	}
	// 建仓阶段的订单/成交/批次均保留，但本次失败卖出不得新增任何行，也不得消耗批次。
	if n := countOrderRows(t, db, "orders", "user_id=?", uid); n != 1 {
		t.Fatalf("失败卖出后订单数=%d, want 1（仅建仓单）", n)
	}
	if n := countOrderRows(t, db, "trades", "user_id=?", uid); n != 1 {
		t.Fatalf("失败卖出后成交数=%d, want 1（仅建仓成交）", n)
	}
	if n := countOrderRows(t, db, "fills", ""); n != 1 {
		t.Fatalf("失败卖出后回报数=%d, want 1", n)
	}
	if n := countOrderRows(t, db, "order_events", ""); n != 2 {
		t.Fatalf("失败卖出后订单事件数=%d, want 2（仅建仓事件）", n)
	}
	if n := countOrderRows(t, db, "position_lots", "user_id=?", uid); n != 1 {
		t.Fatalf("失败卖出后批次数=%d, want 1", n)
	}
	var remaining int
	if err := db.DB().QueryRow(`SELECT remaining FROM position_lots WHERE user_id=? ORDER BY id LIMIT 1`, uid).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 100 {
		t.Fatalf("失败卖出后批次剩余=%d, want 100（批次消耗未回滚）", remaining)
	}
	dbAcct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if mem.Cash != beforeCash || len(mem.Positions) != 1 || mem.Positions[0].Shares != 100 {
		t.Fatalf("失败卖出后内存账户未回滚: mem=%+v", mem)
	}
	if dbAcct.Cash != beforeCash || len(dbAcct.Positions) != 1 || dbAcct.Positions[0].Shares != 100 {
		t.Fatalf("失败卖出后数据库账户异常: db=%+v", dbAcct)
	}

	if _, err := db.DB().Exec(`DROP TRIGGER fail_sell_trade`); err != nil {
		t.Fatal(err)
	}
	filled, err := svc.Place(context.Background(), req)
	if err != nil {
		t.Fatalf("故障解除后重试卖出失败: %v", err)
	}
	if filled.Status != "filled" || filled.FilledShares != 100 {
		t.Fatalf("重试卖出订单状态异常: %+v", filled)
	}
	if n := countOrderRows(t, db, "orders", "user_id=?", uid); n != 2 {
		t.Fatalf("重试卖出后订单数=%d, want 2", n)
	}
	if err := db.DB().QueryRow(`SELECT remaining FROM position_lots WHERE user_id=? ORDER BY id LIMIT 1`, uid).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("重试卖出后批次剩余=%d, want 0", remaining)
	}
	dbAcct, err = db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if mem.Cash != dbAcct.Cash || len(mem.Positions) != 0 || len(dbAcct.Positions) != 0 {
		t.Fatalf("重试卖出后内存/数据库账户不一致: mem=%+v db=%+v", mem, dbAcct)
	}
}
