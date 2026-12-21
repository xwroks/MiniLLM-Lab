package store

import (
	"math"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"aiguling/pkg/llm"
)

var _ llm.ReservationStore = (*DB)(nil)

func openLLMBudgetTestDB(t *testing.T, name string) *DB {
	t.Helper()
	db, err := OpenSQLite(filepath.Join(t.TempDir(), name))
	if err != nil {
		t.Fatalf("OpenSQLite(%s): %v", name, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestLLMBudgetStoreConcurrentReserveSettleRelease(t *testing.T) {
	db := openLLMBudgetTestDB(t, "llm_budget_concurrent.db")
	now := time.Now()
	expires := now.Add(10 * time.Minute)
	const (
		scope = "platform"
		day   = "2026-06-01"
	)

	type result struct {
		id  string
		err error
	}
	var wg sync.WaitGroup
	results := make(chan result, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, _, _, err := db.ReserveLLM(scope, day, 1.0, 0.3, now, expires)
			results <- result{id: id, err: err}
		}()
	}
	wg.Wait()
	close(results)

	ids := make([]string, 0, 3)
	rejected := 0
	for r := range results {
		if r.err != nil {
			t.Fatalf("reserve returned storage error: %v", r.err)
		}
		if r.id != "" {
			ids = append(ids, r.id)
		} else {
			rejected++
		}
	}
	if len(ids) != 3 || rejected != 9 {
		t.Fatalf("reservations=%d rejected=%d, want 3/9", len(ids), rejected)
	}
	spent, reserved, err := db.BudgetState(scope, day, now)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(reserved-0.9) > 1e-9 || spent != 0 {
		t.Fatalf("state spent=%.6f reserved=%.6f, want 0/0.9", spent, reserved)
	}

	// 结算一条（重复结算幂等），其余释放（重复释放幂等）。
	if err := db.SettleLLM(scope, day, ids[0], 0.12, now); err != nil {
		t.Fatal(err)
	}
	if err := db.SettleLLM(scope, day, ids[0], 0.12, now); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids[1:] {
		if err := db.ReleaseLLM(scope, id); err != nil {
			t.Fatal(err)
		}
		if err := db.ReleaseLLM(scope, id); err != nil {
			t.Fatal(err)
		}
	}
	spent, reserved, err = db.BudgetState(scope, day, now)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spent-0.12) > 1e-12 || reserved != 0 {
		t.Fatalf("after settle/release spent=%.6f reserved=%.6f, want 0.12/0", spent, reserved)
	}
	if got, err := db.LLMSpend(scope, day); err != nil || math.Abs(got-0.12) > 1e-12 {
		t.Fatalf("LLMSpend=%.6f err=%v, want 0.12", got, err)
	}
	id, _, _, err := db.ReserveLLM(scope, day, 1.0, 0.8, now, expires)
	if err != nil || id == "" {
		t.Fatalf("released capacity should be reusable: id=%q err=%v", id, err)
	}
	if err := db.ReleaseLLM(scope, id); err != nil {
		t.Fatal(err)
	}
}

func TestLLMBudgetStoreCrossHandleExpiryAndCrossDay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "llm_budget_shared.db")
	db1, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db1.Close()
	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()

	const scope = "shared-scope"
	now := time.Date(2026, 6, 1, 23, 59, 0, 0, time.Local)
	day1, day2 := "2026-06-01", "2026-06-02"
	expires := now.Add(15 * time.Minute)

	id1, _, _, err := db1.ReserveLLM(scope, day1, 1.0, 0.6, now, expires)
	if err != nil || id1 == "" {
		t.Fatalf("db1 reserve: id=%q err=%v", id1, err)
	}
	id2, spent, reserved, err := db2.ReserveLLM(scope, day1, 1.0, 0.5, now, expires)
	if err != nil {
		t.Fatal(err)
	}
	if id2 != "" || spent != 0 || math.Abs(reserved-0.6) > 1e-9 {
		t.Fatalf("second handle must see first reservation: id=%q spent=%.4f reserved=%.4f", id2, spent, reserved)
	}
	// 过期后不再占用容量，即使原预留行仍在库中等待结算或清理。
	later := expires.Add(time.Second)
	spent, reserved, err = db2.BudgetState(scope, day2, later)
	if err != nil {
		t.Fatal(err)
	}
	if spent != 0 || reserved != 0 {
		t.Fatalf("expired reservation counted: spent=%.4f reserved=%.4f", spent, reserved)
	}
	id3, _, _, err := db2.ReserveLLM(scope, day2, 1.0, 0.8, later, later.Add(10*time.Minute))
	if err != nil || id3 == "" {
		t.Fatalf("capacity after expiry should be reusable: id=%q err=%v", id3, err)
	}
	// 旧预留仍可在过期后按真实 usage 回写，并记入结算当日。
	if err := db1.SettleLLM(scope, day2, id1, 0.25, later); err != nil {
		t.Fatal(err)
	}
	spent, reserved, err = db2.BudgetState(scope, day2, later)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spent-0.25) > 1e-12 || math.Abs(reserved-0.8) > 1e-9 {
		t.Fatalf("after late settle spent=%.6f reserved=%.6f, want 0.25/0.8", spent, reserved)
	}
	if got, _ := db1.LLMSpend(scope, day1); got != 0 {
		t.Fatalf("day1 settled spend=%.6f, want 0", got)
	}
	if err := db2.ReleaseLLM(scope, id3); err != nil {
		t.Fatal(err)
	}
	if err := db2.AddLLMSpend(scope, day2, 0.1, later); err != nil {
		t.Fatal(err)
	}
	if spent, reserved, err = db1.BudgetState(scope, day2, later); err != nil || math.Abs(spent-0.35) > 1e-12 || reserved != 0 {
		t.Fatalf("after AddLLMSpend spent=%.6f reserved=%.6f err=%v", spent, reserved, err)
	}
}

func TestLLMBudgetStoreIdempotentAndExpiredCleanup(t *testing.T) {
	db := openLLMBudgetTestDB(t, "llm_budget_cleanup.db")
	const scope = "cleanup-scope"
	day := "2026-06-03"
	now := time.Now()

	if err := db.SettleLLM(scope, day, "missing-id", 0.5, now); err != nil {
		t.Fatalf("settle missing reservation must be idempotent: %v", err)
	}
	if err := db.ReleaseLLM(scope, "missing-id"); err != nil {
		t.Fatalf("release missing reservation must be idempotent: %v", err)
	}
	if spent, reserved, err := db.BudgetState(scope, day, now); err != nil || spent != 0 || reserved != 0 {
		t.Fatalf("missing settle/release changed state: spent=%.4f reserved=%.4f err=%v", spent, reserved, err)
	}
	// 远早于当前时间过期的预留会在下一次预留时被清理；较近过期的仅忽略占用。
	oldExpired := now.Add(-25 * time.Hour)
	if id, _, _, err := db.ReserveLLM(scope, day, 1.0, 0.4, now, oldExpired); err != nil || id == "" {
		t.Fatalf("reserve past-expiry: id=%q err=%v", id, err)
	}
	id, _, _, err := db.ReserveLLM(scope, day, 1.0, 0.6, now, now.Add(time.Minute))
	if err != nil || id == "" {
		t.Fatalf("reserve after expired cleanup: id=%q err=%v", id, err)
	}
	var count int
	if err := db.db.QueryRow(`SELECT COALESCE(SUM(json_array_length(json_extract(data_json,'$.reservations'))),0) FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND ref_key=? AND item_key=''`, scope).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expired reservations should be cleaned, count=%d want 1", count)
	}
	if err := db.ReleaseLLM(scope, id); err != nil {
		t.Fatal(err)
	}
}

func TestLLMBudgetStoreTwoHandlesConcurrentNoOvercommit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "llm_budget_two_handles.db")
	db1, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db1.Close()
	db2, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()

	now := time.Now()
	expires := now.Add(10 * time.Minute)
	const scope, day = "two-handle", "2026-06-04"
	handles := []*DB{db1, db2}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ids := []string{}
	storageErrs := []error{}
	for i := 0; i < 12; i++ {
		wg.Add(1)
		db := handles[i%len(handles)]
		go func() {
			defer wg.Done()
			id, _, _, err := db.ReserveLLM(scope, day, 1.0, 0.3, now, expires)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				storageErrs = append(storageErrs, err)
				return
			}
			if id != "" {
				ids = append(ids, id)
			}
		}()
	}
	wg.Wait()
	if len(storageErrs) > 0 {
		t.Fatalf("concurrent reserve storage errors: %v", storageErrs)
	}
	if len(ids) != 3 {
		t.Fatalf("two handles overcommitted: reservations=%d, want 3", len(ids))
	}
	spent, reserved, err := db1.BudgetState(scope, day, now)
	if err != nil || spent != 0 || math.Abs(reserved-0.9) > 1e-9 {
		t.Fatalf("state spent=%.4f reserved=%.4f err=%v", spent, reserved, err)
	}
	for _, id := range ids {
		if err := db2.ReleaseLLM(scope, id); err != nil {
			t.Fatal(err)
		}
	}
}
