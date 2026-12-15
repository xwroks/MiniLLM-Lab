package llm

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestChatCompletionRejectsExhaustedBudget(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()

	budget := NewBudget(1)
	budget.Spend(1)
	c := NewClient("openai-compat", srv.URL, "k", "m", 5, budget)
	if _, err := c.ChatCompletion("s", "u"); err == nil {
		t.Fatal("expected exhausted budget error")
	}
	if hits != 0 {
		t.Fatalf("exhausted budget still called upstream: hits=%d", hits)
	}
}

func TestOpenAIChatWithoutBudgetDoesNotPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`))
	}))
	defer srv.Close()

	c := NewClient("openai-compat", srv.URL, "k", "m", 5, nil)
	got, err := c.ChatCompletion("s", "u")
	if err != nil {
		t.Fatalf("chat without budget failed: %v", err)
	}
	if got != "ok" {
		t.Fatalf("content=%q, want ok", got)
	}
}

func TestAnthropicChatRecordsBudget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":100,"output_tokens":50}}`))
	}))
	defer srv.Close()

	budget := NewBudget(1)
	c := NewClient("anthropic", srv.URL, "k", "m", 5, budget)
	if _, err := c.ChatCompletion("s", "u"); err != nil {
		t.Fatalf("anthropic chat failed: %v", err)
	}
	spent, _ := budget.Usage()
	if spent <= 0 {
		t.Fatalf("anthropic usage was not recorded: spent=%v", spent)
	}
}

type memBudgetStore struct {
	mu sync.Mutex
	m  map[string]float64
}

func (s *memBudgetStore) LLMSpend(scope, day string) (float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[scope+"|"+day], nil
}

func (s *memBudgetStore) SaveLLMSpend(scope, day string, spent float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]float64{}
	}
	s.m[scope+"|"+day] = spent
	return nil
}

func TestScopedBudgetPersistsAcrossClients(t *testing.T) {
	store := &memBudgetStore{m: map[string]float64{}}
	SetBudgetStore(store)
	t.Cleanup(func() { SetBudgetStore(nil) })

	scope := "test-scope"
	first := NewScopedBudget(scope, 2)
	first.Spend(0.25)

	second := NewScopedBudget(scope, 2)
	spent, limit := second.Usage()
	if spent != 0.25 || limit != 2 {
		t.Fatalf("restored budget=%.4f/%.2f, want 0.25/2", spent, limit)
	}
	if second.Exhausted() {
		t.Fatal("restored budget should not be exhausted")
	}
}

func TestBudgetSetLimitAndCanSpend(t *testing.T) {
	b := NewBudget(1)
	if !b.CanSpend(0.5) {
		t.Fatal("0.5 should fit in 1")
	}
	b.Spend(1.2)
	if !b.Exhausted() {
		t.Fatal("budget should be exhausted")
	}
	b.SetLimit(2)
	if b.Exhausted() {
		t.Fatal("increased limit should allow spending")
	}
}
