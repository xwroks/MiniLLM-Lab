package llm

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"aiguling/pkg/store"
)

func TestBudgetReserveConcurrentNoOvercommit(t *testing.T) {
	b := NewBudget(1)
	const workers = 12
	var wg sync.WaitGroup
	var mu sync.Mutex
	reservations := make([]*Reservation, 0, 3)
	failures := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := b.Reserve(0.3)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failures++
				return
			}
			reservations = append(reservations, r)
		}()
	}
	wg.Wait()
	if len(reservations) != 3 || failures != workers-3 {
		t.Fatalf("reservations=%d failures=%d, want 3/%d", len(reservations), failures, workers-3)
	}
	if got := b.Reserved(); math.Abs(got-0.9) > 1e-9 {
		t.Fatalf("reserved=%.6f, want 0.9", got)
	}
	if b.Exhausted() {
		t.Fatal("0.9 reserved of 1.0 should not be exhausted")
	}
	for _, r := range reservations {
		r.Release()
	}
	if got := b.Reserved(); got != 0 {
		t.Fatalf("reserved after release=%v, want 0", got)
	}
	if spent, _ := b.Usage(); spent != 0 {
		t.Fatalf("spent=%v, want 0", spent)
	}
	r, err := b.Reserve(1.0)
	if err != nil {
		t.Fatalf("released capacity should be reusable: %v", err)
	}
	r.Release()
}

func TestBudgetReservationLifecycleAndLimitUpdate(t *testing.T) {
	b := NewBudget(1)
	r, err := b.Reserve(0.6)
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if b.Exhausted() {
		t.Fatal("0.6 reserved of 1.0 should not be exhausted")
	}
	if b.CanSpend(0.5) {
		t.Fatal("CanSpend must account for outstanding reservation")
	}
	if !b.CanSpend(0.4) {
		t.Fatal("0.4 should fit after 0.6 reservation")
	}
	r.Settle(0.2)
	r.Settle(0.9) // repeated settle must be ignored
	r.Release()   // release after settle must be ignored
	spent, limit := b.Usage()
	if spent != 0.2 || limit != 1 {
		t.Fatalf("usage=%.6f/%.2f, want 0.2/1", spent, limit)
	}
	if got := b.Reserved(); got != 0 {
		t.Fatalf("reserved=%v, want 0 after settle", got)
	}

	r2, err := b.Reserve(0.7)
	if err != nil {
		t.Fatalf("reserve 0.7: %v", err)
	}
	b.SetLimit(0.5)
	if !b.Exhausted() {
		t.Fatal("spent+reserved above lowered limit should be exhausted")
	}
	if _, err := b.Reserve(0.01); err == nil {
		t.Fatal("new reservation must be rejected while over lowered limit")
	}
	r2.Settle(0.1)
	spent, limit = b.Usage()
	if math.Abs(spent-0.3) > 1e-12 || limit != 0.5 {
		t.Fatalf("usage after settle=%.6f/%.2f, want 0.3/0.5", spent, limit)
	}
	if got := b.Reserved(); got != 0 {
		t.Fatalf("reserved=%v, want 0", got)
	}
	if b.Exhausted() {
		t.Fatal("0.3 spent of 0.5 should not be exhausted")
	}
	b.SetLimit(0.2)
	if !b.Exhausted() {
		t.Fatal("limit below spent should be exhausted")
	}
}

func TestBudgetReserveExhaustedErrorMatchesOriginalStyle(t *testing.T) {
	b := NewBudget(1)
	b.Spend(1)
	if _, err := b.Reserve(0.01); err == nil {
		t.Fatal("reserve on exhausted budget must fail")
	} else if !strings.Contains(err.Error(), "LLM 日预算已用尽") {
		t.Fatalf("unexpected exhausted error: %v", err)
	}
}

func TestChatCompletionConcurrentReservationPreventsOvercommit(t *testing.T) {
	const maxOut = 100
	est := estimatedReserveUSD(estimateChatPromptTokens("s", "u"), maxOut)
	budget := NewBudget(est * 1.5)

	var hits int32
	started := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			close(started)
			<-release
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":10}}`))
	}))
	defer srv.Close()

	c := NewClient("openai-compat", srv.URL, "k", "m", 5, budget)
	c.MaxTokens = maxOut
	type callResult struct {
		content string
		err     error
	}
	firstCh := make(chan callResult, 1)
	go func() {
		content, err := c.ChatCompletion("s", "u")
		firstCh <- callResult{content: content, err: err}
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("first request did not reach provider")
	}

	secondCh := make(chan callResult, 1)
	go func() {
		content, err := c.ChatCompletion("s", "u")
		secondCh <- callResult{content: content, err: err}
	}()
	select {
	case res := <-secondCh:
		if res.err == nil {
			t.Fatal("second concurrent call should be rejected by reservation")
		}
		if !strings.Contains(res.err.Error(), "LLM 日预算") {
			t.Fatalf("unexpected budget error: %v", res.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second concurrent call did not return budget error")
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("second call must not reach provider, hits=%d", got)
	}

	close(release)
	select {
	case res := <-firstCh:
		if res.err != nil {
			t.Fatalf("first call failed: %v", res.err)
		}
		if res.content != "ok" {
			t.Fatalf("first content=%q, want ok", res.content)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first call did not finish")
	}

	wantOne := usageCostUSD(Usage{PromptTokens: 10, CompletionTokens: 10})
	spent, _ := budget.Usage()
	if math.Abs(spent-wantOne) > 1e-12 {
		t.Fatalf("spent=%.9f, want %.9f", spent, wantOne)
	}
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after success=%v, want 0", got)
	}

	// 成功结算后仍有余额，下一轮调用应恢复可用。
	content, err := c.ChatCompletion("s", "u")
	if err != nil {
		t.Fatalf("call after settlement failed: %v", err)
	}
	if content != "ok" {
		t.Fatalf("content=%q, want ok", content)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("hits=%d, want 2", got)
	}
	spent, _ = budget.Usage()
	if math.Abs(spent-2*wantOne) > 1e-12 {
		t.Fatalf("spent after second success=%.9f, want %.9f", spent, 2*wantOne)
	}
}

func TestChatWithToolsReservesSettlesAndReleasesOnFailure(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"upstream boom"}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"tool-ok","tool_calls":[{"id":"c1","type":"function","function":{"name":"lookup","arguments":"{\"q\":1}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`))
	}))
	defer srv.Close()

	budget := NewBudget(1)
	c := NewClient("openai-compat", srv.URL, "k", "m", 5, budget)
	c.MaxTokens = 100
	tools := []Tool{{Name: "lookup", Description: "look up", Schema: map[string]any{"type": "object"}}}
	msgs := []Message{{Role: "user", Content: "hi"}}

	if _, err := c.ChatWithTools(context.Background(), "sys", msgs, tools); err == nil {
		t.Fatal("expected upstream error")
	}
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after failure=%v, want 0", got)
	}
	if spent, _ := budget.Usage(); spent != 0 {
		t.Fatalf("spent after failure=%v, want 0", spent)
	}

	res, err := c.ChatWithTools(context.Background(), "sys", msgs, tools)
	if err != nil {
		t.Fatalf("ChatWithTools success failed: %v", err)
	}
	if res.Content != "tool-ok" || len(res.ToolCalls) != 1 || res.ToolCalls[0].Name != "lookup" {
		t.Fatalf("unexpected result: %+v", res)
	}
	want := usageCostUSD(Usage{PromptTokens: 100, CompletionTokens: 50})
	spent, _ := budget.Usage()
	if math.Abs(spent-want) > 1e-12 {
		t.Fatalf("spent=%.9f, want %.9f", spent, want)
	}
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after success=%v, want 0", got)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("hits=%d, want 2", got)
	}
}

func TestChatWithToolsRejectsBindingBudgetBeforeUpstream(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()

	budget := NewBudget(1e-6)
	c := NewClient("openai-compat", srv.URL, "k", "m", 5, budget)
	c.MaxTokens = 100
	_, err := c.ChatWithTools(context.Background(), "s", []Message{{Role: "user", Content: "u"}}, nil)
	if err == nil {
		t.Fatal("expected budget error before upstream call")
	}
	if !strings.Contains(err.Error(), "LLM 日预算") {
		t.Fatalf("unexpected budget error: %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("upstream hits=%d, want 0", got)
	}
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved=%v, want 0", got)
	}
}

func TestAnthropicChatWithToolsReservesAndSettles(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"anthropic-ok"},{"type":"tool_use","id":"t1","name":"lookup","input":{"q":1}}],"usage":{"input_tokens":80,"output_tokens":20},"stop_reason":"tool_use"}`))
	}))
	defer srv.Close()

	budget := NewBudget(1)
	c := NewClient("anthropic", srv.URL, "k", "m", 5, budget)
	c.MaxTokens = 100
	tools := []Tool{{Name: "lookup", Description: "look up", Schema: map[string]any{"type": "object"}}}
	res, err := c.ChatWithTools(context.Background(), "sys", []Message{{Role: "user", Content: "hi"}}, tools)
	if err != nil {
		t.Fatalf("anthropic tools call failed: %v", err)
	}
	if res.Content != "anthropic-ok" || len(res.ToolCalls) != 1 || res.ToolCalls[0].Name != "lookup" {
		t.Fatalf("unexpected anthropic tools result: %+v", res)
	}
	want := usageCostUSD(Usage{PromptTokens: 80, CompletionTokens: 20})
	spent, _ := budget.Usage()
	if math.Abs(spent-want) > 1e-12 {
		t.Fatalf("spent=%.9f, want %.9f", spent, want)
	}
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after success=%v, want 0", got)
	}
}

func TestChatWithToolsCancellationReleasesReservation(t *testing.T) {
	started := make(chan struct{})
	unblock := make(chan struct{})
	var unblockOnce sync.Once
	releaseServer := func() { unblockOnce.Do(func() { close(unblock) }) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-started:
		default:
			close(started)
		}
		<-unblock
	}))
	defer srv.Close()
	defer releaseServer()

	budget := NewBudget(1)
	c := NewClient("openai-compat", srv.URL, "k", "m", 5, budget)
	c.MaxTokens = 100
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := c.ChatWithTools(ctx, "sys", []Message{{Role: "user", Content: "hi"}}, nil)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("provider was not reached")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected cancellation error")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ChatWithTools did not return after cancel")
	}
	releaseServer()
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after cancel=%v, want 0", got)
	}
	if spent, _ := budget.Usage(); spent != 0 {
		t.Fatalf("spent after cancel=%v, want 0", spent)
	}
}

func TestChatCompletionFailureReleasesReservation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`bad gateway`))
	}))
	defer srv.Close()
	budget := NewBudget(1)
	c := NewClient("openai-compat", srv.URL, "k", "m", 5, budget)
	c.MaxTokens = 100
	if _, err := c.ChatCompletion("s", "u"); err == nil {
		t.Fatal("expected HTTP error")
	}
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after HTTP failure=%v, want 0", got)
	}
	if spent, _ := budget.Usage(); spent != 0 {
		t.Fatalf("spent after HTTP failure=%v, want 0", spent)
	}
}

type panicRoundTripper struct{}

func (panicRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	panic("provider transport panic")
}

func TestChatCompletionPanicReleasesReservation(t *testing.T) {
	budget := NewBudget(1)
	c := NewClient("openai-compat", "http://provider.invalid", "k", "m", 5, budget)
	c.MaxTokens = 100
	c.client.Transport = panicRoundTripper{}
	func() {
		defer func() {
			if rec := recover(); rec == nil {
				t.Fatal("expected provider panic to propagate")
			}
		}()
		_, _ = c.ChatCompletion("s", "u")
	}()
	if got := budget.Reserved(); got != 0 {
		t.Fatalf("reserved after panic=%v, want 0", got)
	}
	if spent, _ := budget.Usage(); spent != 0 {
		t.Fatalf("spent after panic=%v, want 0", spent)
	}
}

func TestBudgetCrossDayReservationsAndPersistence(t *testing.T) {
	prevNow := budgetNow
	prevStore := currentBudgetStore()
	store := &memBudgetStore{m: map[string]float64{}}
	budgetNow = func() time.Time { return time.Date(2026, 1, 1, 23, 59, 0, 0, time.Local) }
	SetBudgetStore(store)
	t.Cleanup(func() {
		budgetNow = prevNow
		SetBudgetStore(prevStore)
	})

	const scope = "cross-day-scope"
	day1 := "2026-01-01"
	day2 := "2026-01-02"
	b := NewScopedBudget(scope, 1.0)
	resA, err := b.Reserve(0.6)
	if err != nil {
		t.Fatalf("reserve A: %v", err)
	}
	resB, err := b.Reserve(0.3)
	if err != nil {
		t.Fatalf("reserve B: %v", err)
	}

	// 跨到次日：未完成预留仍计入次日容量，避免旧请求结算前重复占用。
	budgetNow = func() time.Time { return time.Date(2026, 1, 2, 0, 1, 0, 0, time.Local) }
	if got := b.Reserved(); math.Abs(got-0.9) > 1e-9 {
		t.Fatalf("reserved across midnight=%.6f, want 0.9", got)
	}
	if b.Day != day2 {
		t.Fatalf("day=%s, want %s", b.Day, day2)
	}
	if _, err := b.Reserve(0.2); err == nil {
		t.Fatal("new-day reservation must account for old-day in-flight reservations")
	}

	resA.Settle(0.2)
	spent, _ := b.Usage()
	if math.Abs(spent-0.2) > 1e-12 {
		t.Fatalf("spent after cross-day settle=%.6f, want 0.2", spent)
	}
	if got := b.Reserved(); math.Abs(got-0.3) > 1e-12 {
		t.Fatalf("reserved after settling A=%.6f, want 0.3", got)
	}
	if got, err := store.LLMSpend(scope, day2); err != nil || math.Abs(got-0.2) > 1e-12 {
		t.Fatalf("persisted day2 spend=%.6f err=%v, want 0.2", got, err)
	}
	if got, _ := store.LLMSpend(scope, day1); got != 0 {
		t.Fatalf("day1 persisted spend=%.6f, want 0", got)
	}

	resB.Release()
	if got := b.Reserved(); got != 0 {
		t.Fatalf("reserved after release B=%v, want 0", got)
	}
	// 次日剩余额度恢复，并且新预算实例能从存储恢复实际消费。
	if r, err := b.Reserve(0.5); err != nil {
		t.Fatalf("reserve after release failed: %v", err)
	} else {
		r.Release()
	}
	restored := NewScopedBudget(scope, 1.0)
	spent, limit := restored.Usage()
	if math.Abs(spent-0.2) > 1e-12 || limit != 1.0 {
		t.Fatalf("restored usage=%.6f/%.2f, want 0.2/1.0", spent, limit)
	}
}

func useSharedBudgetDB(t *testing.T) *store.DB {
	t.Helper()
	prevNow := budgetNow
	prevStore := currentBudgetStore()
	prevTTL := reservationTTL
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "llm_shared_budget.db"))
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	SetBudgetStore(db)
	t.Cleanup(func() {
		SetBudgetStore(prevStore)
		budgetNow = prevNow
		reservationTTL = prevTTL
		_ = db.Close()
	})
	return db
}

func TestSharedBudgetTwoInstancesConcurrentReserve(t *testing.T) {
	db := useSharedBudgetDB(t)
	const scope = "shared-concurrent"
	b1 := NewScopedBudget(scope, 1.0)
	b2 := NewScopedBudget(scope, 1.0)

	type outcome struct {
		budget *Budget
		res    *Reservation
		err    error
	}
	const workers = 12
	out := make(chan outcome, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		b := b1
		if i%2 == 1 {
			b = b2
		}
		go func() {
			defer wg.Done()
			r, err := b.Reserve(0.3)
			out <- outcome{budget: b, res: r, err: err}
		}()
	}
	wg.Wait()
	close(out)

	got := make([]outcome, 0, 3)
	rejected := 0
	for o := range out {
		if o.err != nil {
			if !strings.Contains(o.err.Error(), "LLM 日预算已用尽") && !strings.Contains(o.err.Error(), "LLM 日预算不足") {
				t.Fatalf("unexpected non-budget error: %v", o.err)
			}
			rejected++
			continue
		}
		if o.res == nil {
			t.Fatal("nil reservation without error")
		}
		got = append(got, o)
	}
	if len(got) != 3 || rejected != 9 {
		t.Fatalf("reservations=%d rejected=%d, want 3/9", len(got), rejected)
	}
	for _, b := range []*Budget{b1, b2} {
		if reserved := b.Reserved(); math.Abs(reserved-0.9) > 1e-9 {
			t.Fatalf("shared reserved=%.6f, want 0.9", reserved)
		}
		if spent, _ := b.Usage(); spent != 0 {
			t.Fatalf("shared spent=%.6f, want 0", spent)
		}
		if b.Exhausted() {
			t.Fatal("0.9/1.0 shared reservations should not be exhausted")
		}
	}
	for _, o := range got {
		o.res.Settle(0.1)
	}
	for _, b := range []*Budget{b1, b2} {
		if spent, _ := b.Usage(); math.Abs(spent-0.3) > 1e-12 {
			t.Fatalf("shared spent after settle=%.6f, want 0.3", spent)
		}
		if reserved := b.Reserved(); reserved != 0 {
			t.Fatalf("shared reserved after settle=%.6f, want 0", reserved)
		}
	}
	if got, err := db.LLMSpend(scope, b1.Day); err != nil || math.Abs(got-0.3) > 1e-12 {
		t.Fatalf("persisted shared spend=%.6f err=%v, want 0.3", got, err)
	}
}

func TestSharedBudgetVisibilityReleaseAndFallback(t *testing.T) {
	db := useSharedBudgetDB(t)
	const scope = "shared-visibility"
	b1 := NewScopedBudget(scope, 1.0)
	b2 := NewScopedBudget(scope, 1.0)

	r, err := b1.Reserve(0.6)
	if err != nil {
		t.Fatalf("reserve b1: %v", err)
	}
	if got := b2.Reserved(); math.Abs(got-0.6) > 1e-9 {
		t.Fatalf("b2 reserved=%.6f, want 0.6", got)
	}
	if b2.CanSpend(0.5) {
		t.Fatal("b2 CanSpend must account for b1 reservation")
	}
	if !b2.CanSpend(0.4) {
		t.Fatal("b2 CanSpend(0.4) should fit")
	}
	r.Release()
	r.Release()
	if got := b2.Reserved(); got != 0 {
		t.Fatalf("b2 reserved after release=%.6f, want 0", got)
	}

	r2, err := b2.Reserve(0.6)
	if err != nil {
		t.Fatalf("b2 reserve after release: %v", err)
	}
	if got := b1.Reserved(); math.Abs(got-0.6) > 1e-9 {
		t.Fatalf("b1 reserved=%.6f, want 0.6", got)
	}
	r2.Settle(0.25)
	if spent, _ := b1.Usage(); math.Abs(spent-0.25) > 1e-12 {
		t.Fatalf("b1 spent after b2 settle=%.6f, want 0.25", spent)
	}
	if got := b2.Reserved(); got != 0 {
		t.Fatalf("reserved after settle=%.6f, want 0", got)
	}
	b1.Spend(0.05)
	if spent, _ := b2.Usage(); math.Abs(spent-0.30) > 1e-12 {
		t.Fatalf("b2 spent after b1 direct Spend=%.6f, want 0.30", spent)
	}
	if got, err := db.LLMSpend(scope, b1.Day); err != nil || math.Abs(got-0.30) > 1e-12 {
		t.Fatalf("db spend=%.6f err=%v, want 0.30", got, err)
	}

	// 非 ReservationStore 的旧 BudgetStore 回退到进程内预留语义。
	mem := &memBudgetStore{m: map[string]float64{}}
	SetBudgetStore(mem)
	fb := NewScopedBudget("fallback-scope", 1.0)
	r3, err := fb.Reserve(0.4)
	if err != nil {
		t.Fatalf("fallback reserve: %v", err)
	}
	if got := fb.Reserved(); math.Abs(got-0.4) > 1e-9 {
		t.Fatalf("fallback reserved=%.6f, want 0.4", got)
	}
	if fb.CanSpend(0.7) {
		t.Fatal("fallback CanSpend must account for local reservation")
	}
	r3.Settle(0.1)
	if spent, _ := fb.Usage(); math.Abs(spent-0.1) > 1e-12 {
		t.Fatalf("fallback spent=%.6f, want 0.1", spent)
	}
	if got, _ := mem.LLMSpend("fallback-scope", fb.Day); math.Abs(got-0.1) > 1e-12 {
		t.Fatalf("fallback persisted spend=%.6f, want 0.1", got)
	}
}

func TestSharedBudgetCrossDayReservationsAndPersistence(t *testing.T) {
	db := useSharedBudgetDB(t)
	budgetNow = func() time.Time { return time.Date(2026, 1, 1, 23, 59, 0, 0, time.Local) }
	const scope = "shared-crossday"
	day2 := "2026-01-02"
	b1 := NewScopedBudget(scope, 1.0)
	b2 := NewScopedBudget(scope, 1.0)
	rA, err := b1.Reserve(0.6)
	if err != nil {
		t.Fatalf("reserve A: %v", err)
	}
	rB, err := b1.Reserve(0.3)
	if err != nil {
		t.Fatalf("reserve B: %v", err)
	}
	if _, err := b2.Reserve(0.2); err == nil {
		t.Fatal("0.9 reserved must block 0.2")
	}

	budgetNow = func() time.Time { return time.Date(2026, 1, 2, 0, 1, 0, 0, time.Local) }
	if got := b2.Reserved(); math.Abs(got-0.9) > 1e-9 {
		t.Fatalf("cross-day reserved=%.6f, want 0.9", got)
	}
	if _, err := b2.Reserve(0.2); err == nil {
		t.Fatal("new-day reservation must account for old-day in-flight reservations")
	}
	rA.Settle(0.2)
	if spent, _ := b2.Usage(); math.Abs(spent-0.2) > 1e-12 {
		t.Fatalf("cross-day spent=%.6f, want 0.2", spent)
	}
	if got, _ := db.LLMSpend(scope, day2); math.Abs(got-0.2) > 1e-12 {
		t.Fatalf("persisted day2 spend=%.6f, want 0.2", got)
	}
	if got, _ := db.LLMSpend(scope, "2026-01-01"); got != 0 {
		t.Fatalf("persisted day1 spend=%.6f, want 0", got)
	}
	rB.Release()
	if got := b2.Reserved(); got != 0 {
		t.Fatalf("reserved after release=%.6f, want 0", got)
	}
	restored := NewScopedBudget(scope, 1.0)
	if spent, _ := restored.Usage(); math.Abs(spent-0.2) > 1e-12 {
		t.Fatalf("restored shared spend=%.6f, want 0.2", spent)
	}
	r, err := restored.Reserve(0.5)
	if err != nil {
		t.Fatalf("reserve after release: %v", err)
	}
	r.Release()
}

func TestSharedBudgetExpiredReservationIgnored(t *testing.T) {
	useSharedBudgetDB(t)
	reservationTTL = 30 * time.Millisecond
	const scope = "shared-expiry"
	b1 := NewScopedBudget(scope, 1.0)
	b2 := NewScopedBudget(scope, 1.0)
	rA, err := b1.Reserve(0.6)
	if err != nil {
		t.Fatalf("reserve A: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	if got := b2.Reserved(); got != 0 {
		t.Fatalf("expired reservation still counted: %.6f", got)
	}
	rB, err := b2.Reserve(0.6)
	if err != nil {
		t.Fatalf("reserve after expiry: %v", err)
	}
	if got := b1.Reserved(); math.Abs(got-0.6) > 1e-9 {
		t.Fatalf("new reservation visible=%.6f, want 0.6", got)
	}
	// 过期预留仍可回写真实 usage，不会重复占用/漏记账。
	rA.Settle(0.1)
	if spent, _ := b2.Usage(); math.Abs(spent-0.1) > 1e-12 {
		t.Fatalf("late settle spent=%.6f, want 0.1", spent)
	}
	rB.Release()
}

func TestSharedBudgetClientsAcrossInstancesPreventOvercommit(t *testing.T) {
	db := useSharedBudgetDB(t)
	const maxOut = 100
	est := estimatedReserveUSD(estimateChatPromptTokens("s", "u"), maxOut)
	limit := est * 1.5
	const scope = "shared-llm-client"
	b1 := NewScopedBudget(scope, limit)
	b2 := NewScopedBudget(scope, limit)

	var hits int32
	started := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			close(started)
			<-release
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":10}}`))
	}))
	defer srv.Close()

	c1 := NewClient("openai-compat", srv.URL, "k", "m", 5, b1)
	c1.MaxTokens = maxOut
	c2 := NewClient("openai-compat", srv.URL, "k", "m", 5, b2)
	c2.MaxTokens = maxOut

	firstCh := make(chan error, 1)
	go func() {
		_, err := c1.ChatCompletion("s", "u")
		firstCh <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("first shared client call did not reach provider")
	}
	secondCh := make(chan error, 1)
	go func() {
		_, err := c2.ChatCompletion("s", "u")
		secondCh <- err
	}()
	select {
	case err := <-secondCh:
		if err == nil || (!strings.Contains(err.Error(), "LLM 日预算已用尽") && !strings.Contains(err.Error(), "LLM 日预算不足")) {
			t.Fatalf("second client across budget instance should be blocked, err=%v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second shared client call did not return budget error")
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("second shared client reached provider: hits=%d", got)
	}
	close(release)
	select {
	case err := <-firstCh:
		if err != nil {
			t.Fatalf("first shared client call failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first shared client call did not finish")
	}
	wantSpend := usageCostUSD(Usage{PromptTokens: 10, CompletionTokens: 10})
	for _, b := range []*Budget{b1, b2} {
		if spent, _ := b.Usage(); math.Abs(spent-wantSpend) > 1e-12 {
			t.Fatalf("shared client spent=%.9f, want %.9f", spent, wantSpend)
		}
		if got := b.Reserved(); got != 0 {
			t.Fatalf("shared client reserved after settle=%v", got)
		}
	}
	if got, err := db.LLMSpend(scope, b1.Day); err != nil || math.Abs(got-wantSpend) > 1e-12 {
		t.Fatalf("persisted shared client spend=%.9f err=%v, want %.9f", got, err, wantSpend)
	}
}

func TestSharedBudgetClientFailureReleasesStoredReservation(t *testing.T) {
	db := useSharedBudgetDB(t)
	const scope = "shared-client-failure"
	b := NewScopedBudget(scope, 1.0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"provider down"}`))
	}))
	defer srv.Close()
	c := NewClient("openai-compat", srv.URL, "k", "m", 5, b)
	c.MaxTokens = 100
	if _, err := c.ChatCompletion("s", "u"); err == nil {
		t.Fatal("expected provider failure")
	}
	if got := b.Reserved(); got != 0 {
		t.Fatalf("shared reserved after failure=%.6f, want 0", got)
	}
	spent, reserved, err := db.BudgetState(scope, b.Day, budgetNow())
	if err != nil {
		t.Fatal(err)
	}
	if spent != 0 || reserved != 0 {
		t.Fatalf("shared ledger after failure spent=%.6f reserved=%.6f, want 0/0", spent, reserved)
	}
}
