package order

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// controllableQuotes 用于并发测试：价格可切换，并可注入阻塞栅栏控制 GetQuote 的并发进入。
type controllableQuotes struct {
	mu    sync.RWMutex
	price float64
	gate  func(code string) error
}

func newControllableQuotes(price float64) *controllableQuotes {
	return &controllableQuotes{price: price}
}

func (q *controllableQuotes) GetQuote(code string) (model.Stock, error) {
	q.mu.RLock()
	price := q.price
	gate := q.gate
	q.mu.RUnlock()
	if gate != nil {
		if err := gate(code); err != nil {
			return model.Stock{}, err
		}
	}
	return model.Stock{
		Code: code, Name: "测试股", Price: price, PrevClose: 10,
		LimitUp: 11, LimitDown: 9, Volume: 10_000_000,
	}, nil
}

func (q *controllableQuotes) setPrice(price float64) {
	q.mu.Lock()
	q.price = price
	q.mu.Unlock()
}

func (q *controllableQuotes) setGate(fn func(string) error) {
	q.mu.Lock()
	q.gate = fn
	q.mu.Unlock()
}

func newConcurrencyEnv(t *testing.T, users int) (*Service, *store.DB, *controllableQuotes, []int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "order_concurrency.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	q := newControllableQuotes(10)
	svc := New(db, q, config.GameConfig{
		MinPositions: 1, MaxPositions: 10, MaxSingleWeight: 0.25,
	}, config.ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01})
	ids := make([]int64, 0, users)
	for i := 0; i < users; i++ {
		u, err := db.CreateUser(fmt.Sprintf("conc_user_%d", i), "h", "s", fmt.Sprintf("并发用户%d", i), "", "member")
		if err != nil {
			t.Fatal(err)
		}
		acct := &model.Account{Cash: 100000, CreatedAt: time.Now(), UpdatedAt: time.Now(), Positions: []model.Position{}}
		if err := db.User(u.ID).SaveAccount(acct); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, u.ID)
	}
	return svc, db, q, ids
}

func installAccountLocks(svc *Service, ids []int64) map[int64]*sync.Mutex {
	locks := make(map[int64]*sync.Mutex, len(ids))
	for _, uid := range ids {
		locks[uid] = &sync.Mutex{}
	}
	svc.SetAccountLocker(func(uid int64) *sync.Mutex {
		if lk := locks[uid]; lk != nil {
			return lk
		}
		return nil
	})
	return locks
}

func placePendingLimit(t *testing.T, svc *Service, uid int64) *model.Order {
	t.Helper()
	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "limit", LimitPrice: 9.5, Shares: 100, Reason: "并发测试挂单",
	})
	if err != nil {
		t.Fatalf("创建挂单失败: %v", err)
	}
	if o.Status != "submitted" {
		t.Fatalf("挂单状态=%s, want submitted", o.Status)
	}
	return o
}

func userOrderLockCount(svc *Service) int {
	svc.orderLocksMu.Lock()
	defer svc.orderLocksMu.Unlock()
	return len(svc.orderLocks)
}

func waitOrderLocksCleared(t *testing.T, svc *Service) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if n := userOrderLockCount(svc); n == 0 {
			return
		} else if time.Now().After(deadline) {
			t.Fatalf("用户订单锁条目未回收，剩余 %d 个", n)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// 不同用户的挂单在同一个 tick 内并行处理：若仍由全局锁或串行循环处理，
// 第一个用户的 GetQuote 阻塞时第二个用户不可能同时进入行情获取。
func TestTickProcessesDifferentUsersInParallel(t *testing.T) {
	svc, db, q, ids := newConcurrencyEnv(t, 2)
	installAccountLocks(svc, ids)
	orders := []*model.Order{placePendingLimit(t, svc, ids[0]), placePendingLimit(t, svc, ids[1])}
	q.setPrice(9.4)

	var calls atomic.Int32
	var arrivedOnce sync.Once
	arrived := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseGate := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseGate()
	q.setGate(func(string) error {
		if calls.Add(1) == 2 {
			arrivedOnce.Do(func() { close(arrived) })
		}
		select {
		case <-release:
			return nil
		case <-time.After(5 * time.Second):
			return fmt.Errorf("并发栅栏等待超时")
		}
	})

	tickDone := make(chan struct{})
	go func() {
		defer close(tickDone)
		svc.tick()
	}()
	defer func() {
		releaseGate()
		select {
		case <-tickDone:
		case <-time.After(3 * time.Second):
		}
	}()
	select {
	case <-arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("不同用户挂单未并行处理：第二个用户未在首个用户阻塞期间进入行情获取")
	}
	releaseGate()
	select {
	case <-tickDone:
	case <-time.After(5 * time.Second):
		t.Fatal("tick 未在超时内完成")
	}
	if calls.Load() < 2 {
		t.Fatalf("两个用户未同时进入行情获取: calls=%d", calls.Load())
	}
	for i, o := range orders {
		got, err := db.User(ids[i]).LoadOrder(o.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != "filled" {
			t.Fatalf("用户%d挂单状态=%s, want filled", ids[i], got.Status)
		}
	}
	waitOrderLocksCleared(t, svc)
}

// 同一用户的并发下单必须串行：第二个 Place 在第一个持有用户订单锁期间不能进入行情获取。
func TestSameUserPlacesSerialize(t *testing.T) {
	svc, db, q, ids := newConcurrencyEnv(t, 1)
	installAccountLocks(svc, ids)
	uid := ids[0]

	var mu sync.Mutex
	active, maxActive := 0, 0
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseGate := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseGate()
	q.setGate(func(string) error {
		mu.Lock()
		active++
		if active > maxActive {
			maxActive = active
		}
		mu.Unlock()
		entered <- struct{}{}
		<-release
		mu.Lock()
		active--
		mu.Unlock()
		return nil
	})

	started := make(chan struct{}, 2)
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			started <- struct{}{}
			_, err := svc.Place(context.Background(), PlaceRequest{
				UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
				OrderType: "market", Shares: 100, Reason: "并发买入",
			})
			results <- err
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("下单 goroutine 未启动")
		}
	}
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("首个下单未进入行情获取")
	}
	if n := userOrderLockCount(svc); n != 1 {
		t.Fatalf("同用户并发等待期间订单锁条目数=%d, want 1", n)
	}
	select {
	case <-entered:
		t.Fatal("同一用户的第二个下单在首个未完成时进入行情获取，用户订单锁未串行化")
	case <-time.After(200 * time.Millisecond):
	}
	releaseGate()
	for i := 0; i < 2; i++ {
		select {
		case err := <-results:
			if err != nil {
				t.Fatalf("并发下单失败: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("并发下单未完成")
		}
	}
	mu.Lock()
	gotMax := maxActive
	mu.Unlock()
	if gotMax != 1 {
		t.Fatalf("同一用户并发下单的最大并行度=%d, want 1", gotMax)
	}
	orders, err := db.User(uid).ListOrders(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 2 {
		t.Fatalf("订单数=%d, want 2", len(orders))
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(acct.Positions) != 1 || acct.Positions[0].Shares != 200 {
		t.Fatalf("并发成交后持仓异常: %+v", acct.Positions)
	}
	waitOrderLocksCleared(t, svc)
}

// 锁顺序验证：模拟 Loop.Execute 先持有账户锁，Worker 必须先请求账户锁、再取用户订单锁。
// 若 Worker 反序持有订单锁等待账户锁，同用户 Place 会被卡住并触发超时。
func TestWorkerLockOrderAccountBeforeUserOrder(t *testing.T) {
	svc, db, q, ids := newConcurrencyEnv(t, 1)
	uid := ids[0]
	pending := placePendingLimit(t, svc, uid)
	q.setPrice(9.4)

	accMu := &sync.Mutex{}
	tried := make(chan struct{}, 4)
	svc.SetAccountLocker(func(got int64) *sync.Mutex {
		select {
		case tried <- struct{}{}:
		default:
		}
		return accMu
	})

	accMu.Lock()
	locked := true
	unlockAcc := func() {
		if locked {
			locked = false
			accMu.Unlock()
		}
	}
	tickDone := make(chan struct{})
	go func() {
		defer close(tickDone)
		svc.tick()
	}()
	defer func() {
		unlockAcc()
		select {
		case <-tickDone:
		case <-time.After(3 * time.Second):
		}
	}()

	select {
	case <-tried:
	case <-time.After(2 * time.Second):
		t.Fatal("Worker 启动后未请求账户锁")
	}
	placeDone := make(chan error, 1)
	go func() {
		_, err := svc.Place(context.Background(), PlaceRequest{
			UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
			OrderType: "market", Shares: 100, Reason: "模拟 Loop.Execute 持账户锁下单",
		})
		placeDone <- err
	}()
	select {
	case err := <-placeDone:
		if err != nil {
			t.Fatalf("同用户 Place 在 Worker 等待账户锁时失败: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("同用户 Place 被阻塞：Worker 疑似反序持有订单锁等待账户锁")
	}
	unlockAcc()
	select {
	case <-tickDone:
	case <-time.After(3 * time.Second):
		t.Fatal("解锁账户锁后 tick 未完成")
	}
	got, err := db.User(uid).LoadOrder(pending.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "filled" {
		t.Fatalf("挂单最终状态=%s, want filled", got.Status)
	}
	waitOrderLocksCleared(t, svc)
}

// PlaceBracket 在用户订单锁内用 placeLocked 连续创建两腿；回归验证不会因重入锁死锁，且锁条目会后回收。
func TestPlaceBracketReentrantLockAndCleanup(t *testing.T) {
	svc, db, q, ids := newConcurrencyEnv(t, 1)
	uid := ids[0]
	seedPosition(t, svc, db, uid)
	q.setPrice(10)

	type bracketResult struct {
		stop, tp *model.Order
		err      error
	}
	done := make(chan bracketResult, 1)
	go func() {
		stop, tp, err := svc.PlaceBracket(context.Background(), BracketRequest{
			PlaceRequest:    PlaceRequest{UserID: uid, Code: "sh600000", Side: "sell", Action: "close", Shares: 100},
			StopPrice:       9.5,
			TakeProfitPrice: 11,
		})
		done <- bracketResult{stop: stop, tp: tp, err: err}
	}()
	var res bracketResult
	select {
	case res = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("PlaceBracket 超时，疑似重入用户订单锁死锁")
	}
	if res.err != nil {
		t.Fatalf("PlaceBracket 失败: %v", res.err)
	}
	if res.stop == nil || res.tp == nil || res.stop.OCOGroup == "" || res.stop.OCOGroup != res.tp.OCOGroup {
		t.Fatalf("OCO 组合单异常: stop=%+v tp=%+v", res.stop, res.tp)
	}
	waitOrderLocksCleared(t, svc)

	q.setPrice(11.2)
	svc.tick()
	gotTP, _ := db.User(uid).LoadOrder(res.tp.ID)
	gotStop, _ := db.User(uid).LoadOrder(res.stop.ID)
	if gotTP == nil || gotTP.Status != "filled" {
		t.Fatalf("止盈腿应成交: %+v", gotTP)
	}
	if gotStop == nil || gotStop.Status != "canceled" {
		t.Fatalf("止损腿应被 OCO 自动撤销: %+v", gotStop)
	}
	waitOrderLocksCleared(t, svc)
}
