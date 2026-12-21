package llm

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"aiguling/pkg/store"
)

// 压力测试说明：
// - 使用同一 SQLite 文件上的两套独立 *store.DB 句柄（各 8 连接池）+ 多个 Budget 实例，
//   比单进程内单 Budget 更接近“Reload 前后实例并存 / 多进程共享同一库”的账本竞争。
// - 主用例持续采样共享账本，要求任意采样点 spent + 未过期预留 <= 应用上限。
// - 直接 Spend 是旧的“不做上限拒绝”的记账入口；主用例为计划内 20×$0.25=$5.00 的
//   直接 Spend 预留 headroom：Budget 预留上限设为 75，应用总上限按 80 校验，
//   因此无论直接 Spend 何时发生，spent+未过期预留都不超过 80（见报告边界）。
// - 本文件只做验证，不修改生产代码；所有时间通过 budgetNow 注入，避免真实等待跨天/过期。

const (
	stressMixedWorkers     = 16
	stressMixedIterations  = 30
	stressMixedDirectOps   = 20
	stressMixedDirectUSD   = 0.25
	stressMixedAppLimit    = 80.0
	stressMixedReserveLim  = stressMixedAppLimit - stressMixedDirectOps*stressMixedDirectUSD
	stressMonitorInterval  = time.Millisecond
	stressBatchWaitTimeout = 120 * time.Second
)

func openStressBudgetDBs(t *testing.T) (*store.DB, *store.DB) {
	t.Helper()
	prevNow := budgetNow
	prevTTL := reservationTTL
	path := filepath.Join(t.TempDir(), "llm_budget_stress.db")
	db1, err := store.OpenSQLite(path)
	if err != nil {
		t.Fatalf("open db1: %v", err)
	}
	db2, err := store.OpenSQLite(path)
	if err != nil {
		_ = db1.Close()
		t.Fatalf("open db2: %v", err)
	}
	t.Cleanup(func() {
		budgetNow = prevNow
		reservationTTL = prevTTL
		_ = db1.Close()
		_ = db2.Close()
	})
	// 先预热预留表，避免把首次 CREATE TABLE 的 DDL 竞争混入并发压测。
	if _, _, err := db1.BudgetState("warmup", "2026-01-01", time.Now()); err != nil {
		t.Fatalf("warmup schema: %v", err)
	}
	return db1, db2
}

func stressNewBudgets(scope string, limit float64, dbs ...*store.DB) []*Budget {
	budgets := make([]*Budget, 0, len(dbs)*2)
	for _, db := range dbs {
		budgets = append(budgets, newBudget(scope, limit, db), newBudget(scope, limit, db))
	}
	return budgets
}

func isStressBudgetRejection(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "LLM 日预算已用尽") || strings.Contains(msg, "LLM 日预算不足")
}

type stressInvariantMonitor struct {
	stop chan struct{}
	done chan struct{}

	mu         sync.Mutex
	violations []string
	errors     []string
	samples    int64
	maxSeen    float64
}

func startStressInvariantMonitor(dbs []*store.DB, scope string, dayFn func() string, limit float64) *stressInvariantMonitor {
	m := &stressInvariantMonitor{
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go func() {
		defer close(m.done)
		ticker := time.NewTicker(stressMonitorInterval)
		defer ticker.Stop()
		idx := 0
		for {
			select {
			case <-m.stop:
				return
			case <-ticker.C:
				db := dbs[idx%len(dbs)]
				idx++
				spent, reserved, err := db.BudgetState(scope, dayFn(), budgetNow())
				m.mu.Lock()
				if err != nil {
					m.errors = append(m.errors, fmt.Sprintf("BudgetState: %v", err))
					m.mu.Unlock()
					continue
				}
				m.samples++
				total := spent + reserved
				if total > m.maxSeen {
					m.maxSeen = total
				}
				if total > limit+1e-6 {
					m.violations = append(m.violations,
						fmt.Sprintf("spent=%.6f reserved=%.6f total=%.6f > limit=%.6f", spent, reserved, total, limit))
				}
				m.mu.Unlock()
			}
		}
	}()
	return m
}

func (m *stressInvariantMonitor) Stop() {
	close(m.stop)
	<-m.done
}

func (m *stressInvariantMonitor) Results() (samples int64, maxSeen float64, violations, errors []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.samples, m.maxSeen, append([]string(nil), m.violations...), append([]string(nil), m.errors...)
}

func waitStressWG(t *testing.T, wg *sync.WaitGroup, label string) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(stressBatchWaitTimeout):
		t.Fatalf("%s 超过 %s 未完成，疑似死锁或长时间 SQLite 锁等待", label, stressBatchWaitTimeout)
	}
}

// TestStressSharedBudgetConcurrentMixedOps 是主压测：
// 两套 DB 句柄、六个 Budget 实例、12 个 worker 并发混合 Reserve/Settle/Release/保留的
// 幂等调用及计划内直接 Spend；后台持续采样不变量，最后核对精确落账。
func TestStressSharedBudgetConcurrentMixedOps(t *testing.T) {
	db1, db2 := openStressBudgetDBs(t)
	fixed := time.Date(2026, 6, 1, 10, 0, 0, 0, time.Local)
	budgetNow = func() time.Time { return fixed }

	const scope = "stress-mixed-scope"
	day := fixed.Format("2006-01-02")
	budgets := stressNewBudgets(scope, stressMixedReserveLim, db1, db2)
	mon := startStressInvariantMonitor([]*store.DB{db1, db2}, scope, func() string { return day }, stressMixedAppLimit)

	var (
		counters    stressCounters
		directSlots int64
		errMu       sync.Mutex
		workerErrs  []string
	)
	recordErr := func(msg string) {
		errMu.Lock()
		workerErrs = append(workerErrs, msg)
		errMu.Unlock()
	}
	takeDirectSlot := func() bool {
		for {
			cur := atomic.LoadInt64(&directSlots)
			if cur >= stressMixedDirectOps {
				return false
			}
			if atomic.CompareAndSwapInt64(&directSlots, cur, cur+1) {
				return true
			}
		}
	}

	expectedCh := make(chan float64, stressMixedWorkers)
	startCh := make(chan struct{})
	var wg sync.WaitGroup
	start := time.Now()
	for w := 0; w < stressMixedWorkers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			<-startCh
			rng := rand.New(rand.NewSource(int64(20260601 + w)))
			expected := 0.0
			for iter := 0; iter < stressMixedIterations; iter++ {
				b := budgets[(w+iter)%len(budgets)]
				// 在循环中段尝试直接 Spend；32 次尝试竞争 20 个槽位，保证计划内
				// 20 笔全部发生，并与在途预留/Settle/Release 混合。
				if (iter == 3 || iter == 17) && takeDirectSlot() {
					b.Spend(stressMixedDirectUSD)
					atomic.AddInt64(&counters.directSpends, 1)
					expected += stressMixedDirectUSD
					continue
				}

				amount := 0.5 + 4.5*rng.Float64()
				atomic.AddInt64(&counters.reserveAttempts, 1)
				res, err := b.Reserve(amount)
				if err != nil {
					if isStressBudgetRejection(err) {
						atomic.AddInt64(&counters.reserveRejected, 1)
						time.Sleep(time.Duration(1+rng.Intn(2)) * time.Millisecond)
						continue
					}
					atomic.AddInt64(&counters.storageErrors, 1)
					recordErr(fmt.Sprintf("worker%d iter%d reserve: %v", w, iter, err))
					continue
				}
				if res == nil {
					atomic.AddInt64(&counters.storageErrors, 1)
					recordErr(fmt.Sprintf("worker%d iter%d reserve returned nil reservation", w, iter))
					continue
				}
				atomic.AddInt64(&counters.reserveSuccess, 1)
				if hold := time.Duration(rng.Intn(4)) * time.Millisecond; hold > 0 {
					time.Sleep(hold)
				}
				// 55% 成功结算（故意附带重复 Settle / Settle 后 Release），
				// 其余模拟失败/取消释放（部分延迟释放、重复 Release / Release 后 Settle）。
				if rng.Float64() < 0.55 {
					// 实际 usage 约 10%~40% 的预留额，使预算在压测过程中
					// 逐步消耗并出现真实拒绝，同时保留足够多次结算样本。
					actual := amount * (0.10 + 0.30*rng.Float64())
					res.Settle(actual)
					atomic.AddInt64(&counters.settles, 1)
					expected += actual
					if rng.Float64() < 0.25 {
						res.Settle(actual)
						atomic.AddInt64(&counters.duplicateSettles, 1)
					}
					if rng.Float64() < 0.15 {
						res.Release()
						atomic.AddInt64(&counters.releaseAfterSettle, 1)
					}
				} else {
					if rng.Float64() < 0.8 {
						if d := time.Duration(rng.Intn(3)) * time.Millisecond; d > 0 {
							time.Sleep(d)
						}
					} else {
						time.Sleep(2 * time.Millisecond) // 模拟慢取消
					}
					res.Release()
					atomic.AddInt64(&counters.releases, 1)
					if rng.Float64() < 0.3 {
						res.Release()
						atomic.AddInt64(&counters.duplicateReleases, 1)
					}
					if rng.Float64() < 0.2 {
						res.Settle(amount * 0.5)
						atomic.AddInt64(&counters.settleAfterRelease, 1)
					}
				}
			}
			expectedCh <- expected
		}(w)
	}
	close(startCh)
	waitStressWG(t, &wg, "mixed stress workers")
	mon.Stop()
	elapsed := time.Since(start)
	close(expectedCh)

	expectedTotal := 0.0
	for v := range expectedCh {
		expectedTotal += v
	}
	samples, maxSeen, violations, monErrs := mon.Results()
	errMu.Lock()
	gotErrs := append([]string(nil), workerErrs...)
	errMu.Unlock()

	spent, reserved, err := db2.BudgetState(scope, day, budgetNow())
	if err != nil {
		t.Fatalf("final BudgetState: %v", err)
	}
	rows := storedReservationCount(t, db1, scope, 0)
	reserveAttempts := atomic.LoadInt64(&counters.reserveAttempts)
	reserveSuccess := atomic.LoadInt64(&counters.reserveSuccess)
	reserveRejected := atomic.LoadInt64(&counters.reserveRejected)
	directOps := atomic.LoadInt64(&counters.directSpends)
	settles := atomic.LoadInt64(&counters.settles)
	releases := atomic.LoadInt64(&counters.releases)
	dupSettles := atomic.LoadInt64(&counters.duplicateSettles)
	dupReleases := atomic.LoadInt64(&counters.duplicateReleases)
	releaseAfterSettle := atomic.LoadInt64(&counters.releaseAfterSettle)
	settleAfterRelease := atomic.LoadInt64(&counters.settleAfterRelease)
	totalOps := reserveAttempts + directOps + settles + releases + dupSettles + dupReleases + releaseAfterSettle + settleAfterRelease
	opsPerSec := 0.0
	if sec := elapsed.Seconds(); sec > 0 {
		opsPerSec = float64(totalOps) / sec
	}
	t.Logf("STRESS mixed workers=%d iterations=%d db_handles=2 budgets=%d app_limit=%0.2f reserve_limit=%0.2f direct_spend_planned=%0.2f total_ops=%d reserve_attempts=%d reserve_success=%d reserve_rejected=%d direct_spend_ops=%d settles=%d releases=%d duplicate_settle=%d duplicate_release=%d release_after_settle=%d settle_after_release=%d storage_errors=%d elapsed=%s ops_per_sec=%0.0f peak_committed=%0.6f monitor_samples=%d invariant_violations=%d leftover_rows=%d final_spent=%0.6f expected_spent=%0.6f",
		stressMixedWorkers, stressMixedIterations, len(budgets),
		stressMixedAppLimit, stressMixedReserveLim, stressMixedDirectOps*stressMixedDirectUSD,
		totalOps, reserveAttempts, reserveSuccess, reserveRejected,
		directOps, settles, releases,
		dupSettles, dupReleases,
		releaseAfterSettle, settleAfterRelease,
		atomic.LoadInt64(&counters.storageErrors)+int64(len(gotErrs)), elapsed.Round(time.Millisecond), opsPerSec,
		maxSeen, samples, len(violations), rows, spent, expectedTotal)

	if len(gotErrs) > 0 {
		t.Fatalf("worker storage errors (%d): %v", len(gotErrs), gotErrs[0])
	}
	if atomic.LoadInt64(&counters.storageErrors) != 0 {
		t.Fatalf("storage errors=%d, want 0", atomic.LoadInt64(&counters.storageErrors))
	}
	if len(monErrs) > 0 {
		t.Fatalf("invariant monitor errors (%d): %v", len(monErrs), monErrs[0])
	}
	if len(violations) > 0 {
		t.Fatalf("invariant violated (%d): %v", len(violations), violations[0])
	}
	if got := atomic.LoadInt64(&counters.directSpends); got != stressMixedDirectOps {
		t.Fatalf("direct spends=%d, want %d", got, stressMixedDirectOps)
	}
	if rows != 0 {
		t.Fatalf("leftover reservation rows=%d, want 0", rows)
	}
	if reserved != 0 {
		t.Fatalf("final reserved=%.9f, want 0", reserved)
	}
	if math.Abs(spent-expectedTotal) > 1e-6 {
		t.Fatalf("final spent=%.9f, expected=%.9f (duplicate/missing settlement?)", spent, expectedTotal)
	}
	if spent > stressMixedAppLimit+1e-9 {
		t.Fatalf("final spent=%.6f exceeds app limit %.6f", spent, stressMixedAppLimit)
	}
	if samples == 0 {
		t.Fatal("invariant monitor took no samples")
	}
}

// stressCounters 汇总压测中的成功/拒绝/幂等调用计数。
type stressCounters struct {
	reserveAttempts    int64
	reserveSuccess     int64
	reserveRejected    int64
	directSpends       int64
	settles            int64
	releases           int64
	duplicateSettles   int64
	duplicateReleases  int64
	releaseAfterSettle int64
	settleAfterRelease int64
	storageErrors      int64
}

type stressBatchResult struct {
	reservations []*Reservation
	success      int64
	rejected     int64
	storageErrs  []string
	elapsed      time.Duration
}

// reserveBatch 并发发起一次固定金额的 Reserve；用于跨天/过期阶段的可控并发。
func reserveBatch(budgets []*Budget, workers int, amount float64) stressBatchResult {
	var res stressBatchResult
	var mu sync.Mutex
	var wg sync.WaitGroup
	start := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			b := budgets[w%len(budgets)]
			r, err := b.Reserve(amount)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if isStressBudgetRejection(err) {
					res.rejected++
					return
				}
				res.storageErrs = append(res.storageErrs, fmt.Sprintf("worker%d: %v", w, err))
				return
			}
			if r == nil {
				res.storageErrs = append(res.storageErrs, fmt.Sprintf("worker%d: nil reservation", w))
				return
			}
			res.success++
			res.reservations = append(res.reservations, r)
		}(w)
	}
	wg.Wait()
	res.elapsed = time.Since(start)
	return res
}

// TestStressSharedBudgetCrossDayRollover 验证跨天并发：
// 两套 DB 句柄 + 多 Budget；前一日未结算预留跨过午夜后继续占用次日容量，
// 结算记入结算当日，同时验证两套句柄看到一致状态与持久化。
func TestStressSharedBudgetCrossDayRollover(t *testing.T) {
	db1, db2 := openStressBudgetDBs(t)
	day1Time := time.Date(2026, 6, 1, 23, 59, 30, 0, time.Local)
	budgetNow = func() time.Time { return day1Time }

	const (
		scope = "stress-crossday-scope"
		limit = 12.0
	)
	budgets := stressNewBudgets(scope, limit, db1, db2) // 4 个 Budget 实例，分属两套 DB 句柄
	day1 := day1Time.Format("2006-01-02")
	mon := startStressInvariantMonitor([]*store.DB{db1, db2}, scope, func() string { return budgetNow().Format("2006-01-02") }, limit)

	day1Batch := reserveBatch(budgets, 8, 1.5)
	if len(day1Batch.storageErrs) > 0 || day1Batch.success != 8 || day1Batch.rejected != 0 {
		mon.Stop()
		t.Fatalf("day1 batch success=%d rejected=%d errs=%v, want 8/0/no storage error", day1Batch.success, day1Batch.rejected, day1Batch.storageErrs)
	}
	mon.Stop()

	spentDay1BeforeSettle, reservedDay1, err := db2.BudgetState(scope, day1, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if spentDay1BeforeSettle != 0 || math.Abs(reservedDay1-12.0) > 1e-9 {
		t.Fatalf("day1 committed state spent=%.6f reserved=%.6f, want 0/12", spentDay1BeforeSettle, reservedDay1)
	}

	// 前一日结算 4 笔，其余 4 笔（共 6.0）跨日继续在途。
	for i := 0; i < 4; i++ {
		day1Batch.reservations[i].Settle(0.5)
	}
	day2Time := time.Date(2026, 6, 2, 0, 0, 10, 0, time.Local)
	budgetNow = func() time.Time { return day2Time }
	day2 := day2Time.Format("2006-01-02")

	if spent, _ := budgets[0].Usage(); spent != 0 {
		t.Fatalf("budget day2 usage reset spent=%.6f, want 0", spent)
	}
	if got := budgets[0].Reserved(); math.Abs(got-6.0) > 1e-9 {
		t.Fatalf("cross-day budget reserved=%.6f, want 6.0", got)
	}
	spentDay2Committed, reservedDay2Committed, err := db1.BudgetState(scope, day2, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if spentDay2Committed != 0 || math.Abs(reservedDay2Committed-6.0) > 1e-9 {
		t.Fatalf("day2 state before new reserve spent=%.6f reserved=%.6f, want 0/6", spentDay2Committed, reservedDay2Committed)
	}

	// 次日容量 12 - 6 = 6；8 个 worker 各 1.0 并发抢占，应恰好 6 成功、2 拒绝。
	mon = startStressInvariantMonitor([]*store.DB{db1, db2}, scope, func() string { return budgetNow().Format("2006-01-02") }, limit)
	day2Batch := reserveBatch(budgets, 12, 1.0)
	mon.Stop()
	if len(day2Batch.storageErrs) > 0 {
		t.Fatalf("day2 reserve storage errors: %v", day2Batch.storageErrs)
	}
	if day2Batch.success != 6 || day2Batch.rejected != 6 {
		t.Fatalf("day2 batch success=%d rejected=%d, want 6/6", day2Batch.success, day2Batch.rejected)
	}

	// 结算：跨日带入 2 笔（0.4×2），次日新单 2 笔（0.5×2），其余释放。
	for i := 4; i < 6; i++ {
		day1Batch.reservations[i].Settle(0.4)
	}
	for i := 0; i < 2; i++ {
		day2Batch.reservations[i].Settle(0.5)
	}
	for i := 6; i < 8; i++ {
		day1Batch.reservations[i].Release()
	}
	for i := 2; i < len(day2Batch.reservations); i++ {
		day2Batch.reservations[i].Release()
	}
	spentDay2, reservedDay2, err := db2.BudgetState(scope, day2, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	wantDay2Spent := 0.8 + 1.0 // 跨日带入 2×0.4 + 当日新单 2×0.5
	if math.Abs(spentDay2-wantDay2Spent) > 1e-9 || reservedDay2 != 0 {
		t.Fatalf("final day2 spent=%.6f reserved=%.6f, want %.6f/0", spentDay2, reservedDay2, wantDay2Spent)
	}
	if got, err := db1.LLMSpend(scope, day1); err != nil || math.Abs(got-2.0) > 1e-9 {
		t.Fatalf("persisted day1 spend=%.6f err=%v, want 2.0", got, err)
	}
	if got, err := db2.LLMSpend(scope, day2); err != nil || math.Abs(got-wantDay2Spent) > 1e-9 {
		t.Fatalf("persisted day2 spend=%.6f err=%v, want %.6f", got, err, wantDay2Spent)
	}
	if got := budgets[1].Day; got != day2 {
		t.Fatalf("budget day=%s, want %s", got, day2)
	}
	t.Logf("STRESS crossday db_handles=2 budgets=%d day1_success=%d day1_rejected=%d day2_success=%d day2_rejected=%d day1_spent=2.000000 day2_spent=%.6f reserved=%.6f elapsed_day1=%s elapsed_day2=%s",
		len(budgets), day1Batch.success, day1Batch.rejected, day2Batch.success, day2Batch.rejected,
		spentDay2, reservedDay2, day1Batch.elapsed.Round(time.Millisecond), day2Batch.elapsed.Round(time.Millisecond))
}

// TestStressSharedBudgetExpiredReservationReuse 验证过期预留：
// 4 笔在途预留跨过 TTL 后被视为失效（模拟崩溃/失联调用），容量可被新并发请求复用；
// 同时结算发生在 TTL 内的 4 笔，验证 spent 与 reserved 不变量。
func TestStressSharedBudgetExpiredReservationReuse(t *testing.T) {
	db1, db2 := openStressBudgetDBs(t)
	t0 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.Local)
	budgetNow = func() time.Time { return t0 }
	const (
		scope = "stress-expiry-scope"
		limit = 8.0
	)
	budgets := stressNewBudgets(scope, limit, db1, db2)
	day := t0.Format("2006-01-02")
	mon := startStressInvariantMonitor([]*store.DB{db1, db2}, scope, func() string { return day }, limit)

	first := reserveBatch(budgets, 8, 1.0)
	mon.Stop()
	if len(first.storageErrs) > 0 || first.success != 8 || first.rejected != 0 {
		t.Fatalf("first batch success=%d rejected=%d errs=%v, want 8/0", first.success, first.rejected, first.storageErrs)
	}
	// 4 笔立即结算（仍在 TTL 内），另 4 笔不结算，作为过期失联预留。
	for i := 0; i < 4; i++ {
		first.reservations[i].Settle(0.3)
	}
	spentBeforeExpiry, reservedBeforeExpiry, err := db1.BudgetState(scope, day, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spentBeforeExpiry-1.2) > 1e-9 || math.Abs(reservedBeforeExpiry-4.0) > 1e-9 {
		t.Fatalf("before expiry spent=%.6f reserved=%.6f, want 1.2/4.0", spentBeforeExpiry, reservedBeforeExpiry)
	}

	// 注入时钟推进 20 分钟（TTL 15 分钟），4 笔失联预留过期失效。
	expiredAt := t0.Add(20 * time.Minute)
	budgetNow = func() time.Time { return expiredAt }
	spentExpired, reservedExpired, err := db2.BudgetState(scope, day, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spentExpired-1.2) > 1e-9 || reservedExpired != 0 {
		t.Fatalf("after expiry spent=%.6f reserved=%.6f, want 1.2/0", spentExpired, reservedExpired)
	}

	// 过期容量被复用：当前可用 8 - 1.2 = 6.8，8 个 1.0 并发只能成功 6 个。
	mon = startStressInvariantMonitor([]*store.DB{db1, db2}, scope, func() string { return day }, limit)
	reuse := reserveBatch(budgets, 8, 1.0)
	mon.Stop()
	if len(reuse.storageErrs) > 0 {
		t.Fatalf("reuse batch storage errors: %v", reuse.storageErrs)
	}
	if reuse.success != 6 || reuse.rejected != 2 {
		t.Fatalf("reuse batch success=%d rejected=%d, want 6/2", reuse.success, reuse.rejected)
	}
	spentAfterReuse, reservedAfterReuse, err := db1.BudgetState(scope, day, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spentAfterReuse-1.2) > 1e-9 || math.Abs(reservedAfterReuse-6.0) > 1e-9 {
		t.Fatalf("after reuse spent=%.6f reserved=%.6f, want 1.2/6.0", spentAfterReuse, reservedAfterReuse)
	}
	for _, r := range reuse.reservations {
		r.Release()
	}
	spentFinal, reservedFinal, err := db2.BudgetState(scope, day, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spentFinal-1.2) > 1e-9 || reservedFinal != 0 {
		t.Fatalf("final spent=%.6f reserved=%.6f, want 1.2/0", spentFinal, reservedFinal)
	}
	// 4 条过期行仍在库中（按设计保留 24 小时供迟到结算，不参与占用）。
	expiredRows := storedReservationCount(t, db1, scope, expiredAt.UnixNano())
	if expiredRows != 4 {
		t.Fatalf("expired rows=%d, want 4", expiredRows)
	}
	t.Logf("STRESS expiry ttl_default=15m clock_advance=20m first_success=%d first_rejected=%d expired_abandoned=4 reuse_success=%d reuse_rejected=%d expired_rows_kept=%d final_spent=%.6f final_reserved=%.6f",
		first.success, first.rejected, reuse.success, reuse.rejected, expiredRows, spentFinal, reservedFinal)
}

// storedReservationCount 统计 llm_budgets.reservations_json 中的预留条数；
// expiredAt>0 时仅统计 expires_at <= expiredAt 的过期预留。
func storedReservationCount(t *testing.T, db *store.DB, scope string, expiredAt int64) int {
	t.Helper()
	rows, err := db.DB().Query(`SELECT json_extract(data_json,'$.reservations') FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND ref_key=? AND item_key=''`, scope)
	if err != nil {
		t.Fatalf("query llm_budget app_state: %v", err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var list []struct {
			ExpiresAt int64 `json:"expires_at"`
		}
		_ = json.Unmarshal([]byte(raw), &list)
		for _, r := range list {
			if expiredAt <= 0 || r.ExpiresAt <= expiredAt {
				count++
			}
		}
	}
	return count
}
