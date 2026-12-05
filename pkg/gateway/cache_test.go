package gateway

import (
	"aiguling/pkg/model"
	"aiguling/pkg/source"
	"fmt"
	"sync"
	"testing"
	"time"
)

type callRecorder struct {
	mu    sync.Mutex
	order []string
}

func (r *callRecorder) add(name string) {
	r.mu.Lock()
	r.order = append(r.order, name)
	r.mu.Unlock()
}

func (r *callRecorder) reset() {
	r.mu.Lock()
	r.order = nil
	r.mu.Unlock()
}

func (r *callRecorder) first() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.order) == 0 {
		return ""
	}
	return r.order[0]
}

type fakeSource struct {
	name    string
	delay   time.Duration
	err     error
	quotes  map[string]model.Stock
	bars    []model.Bar
	barsErr error
	rec     *callRecorder
}

func (f *fakeSource) Name() string { return f.name }

func (f *fakeSource) FetchQuotes(codes []string) (map[string]model.Stock, error) {
	if f.rec != nil {
		f.rec.add(f.name)
	}
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	if f.err != nil {
		return nil, f.err
	}
	out := map[string]model.Stock{}
	for _, c := range codes {
		if q, ok := f.quotes[c]; ok {
			out[c] = q
		}
	}
	return out, nil
}

func (f *fakeSource) FetchBars(code string, count int) ([]model.Bar, error) {
	if f.barsErr != nil {
		return nil, f.barsErr
	}
	return f.bars, nil
}

func stock(code string, price float64) model.Stock {
	return model.Stock{Code: code, Name: code, Price: price, PrevClose: price}
}

func TestGatewayUsesFastestInitialSource(t *testing.T) {
	rec := &callRecorder{}
	slow := &fakeSource{name: "slow", delay: 30 * time.Millisecond, quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	fast := &fakeSource{name: "fast", delay: time.Millisecond, quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	g := newGateway([]source.Source{slow, fast}, []time.Duration{50 * time.Millisecond, 10 * time.Millisecond})
	g.ttl = 0

	if _, err := g.GetQuotes([]string{"sh600036"}); err != nil {
		t.Fatal(err)
	}
	if got := rec.first(); got != "fast" {
		t.Fatalf("initial priority should use fastest source, got %q", got)
	}
}

func TestGatewayReordersAfterSlowSuccess(t *testing.T) {
	rec := &callRecorder{}
	slow := &fakeSource{name: "slow", delay: 300 * time.Millisecond, quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	fast := &fakeSource{name: "fast", delay: time.Millisecond, quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	// 初始认为 slow 更快，但首次实测 300ms 后，下一轮应让 fast 先试。
	g := newGateway([]source.Source{slow, fast}, []time.Duration{time.Millisecond, 50 * time.Millisecond})
	g.ttl = 0

	if _, err := g.GetQuotes([]string{"sh600036"}); err != nil {
		t.Fatal(err)
	}
	if got := rec.first(); got != "slow" {
		t.Fatalf("first call should use initial fastest source, got %q", got)
	}
	rec.reset()
	if _, err := g.GetQuotes([]string{"sh600036"}); err != nil {
		t.Fatal(err)
	}
	if got := rec.first(); got != "fast" {
		t.Fatalf("after slow success, faster source should be promoted, got %q", got)
	}
}

func TestGatewayFailoverToNextSource(t *testing.T) {
	rec := &callRecorder{}
	primary := &fakeSource{name: "primary", err: fmt.Errorf("boom"), quotes: map[string]model.Stock{}, rec: rec}
	backup := &fakeSource{name: "backup", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	g := newGateway([]source.Source{primary, backup}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})
	g.ttl = 0

	quotes, err := g.GetQuotes([]string{"sh600036"})
	if err != nil {
		t.Fatal(err)
	}
	if quotes["sh600036"].Price != 42 {
		t.Fatalf("unexpected quote: %+v", quotes)
	}
	if rec.first() != "primary" {
		t.Fatalf("first attempt should be primary, got %q", rec.first())
	}

	// 主源进入冷却，下一轮不应再被优先尝试。
	rec.reset()
	if _, err := g.GetQuotes([]string{"sh600036"}); err != nil {
		t.Fatal(err)
	}
	if got := rec.first(); got != "backup" {
		t.Fatalf("cooling primary should be skipped, got %q", got)
	}
}

func TestGatewayMergesPartialResults(t *testing.T) {
	rec := &callRecorder{}
	a := &fakeSource{name: "a", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	b := &fakeSource{name: "b", quotes: map[string]model.Stock{"sz000001": stock("sz000001", 12)}, rec: rec}
	g := newGateway([]source.Source{a, b}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})
	g.ttl = 0

	quotes, err := g.GetQuotes([]string{"sh600036", "sz000001"})
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 2 {
		t.Fatalf("expected merged 2 quotes, got %d: %+v", len(quotes), quotes)
	}
}

func TestGatewayProbesRecoveredSource(t *testing.T) {
	rec := &callRecorder{}
	primary := &fakeSource{name: "primary", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}, rec: rec}
	backup := &fakeSource{name: "backup", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 41)}, rec: rec}
	g := newGateway([]source.Source{primary, backup}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})
	g.ttl = 0

	// 模拟主源失败后冷却已到期
	st := g.sources[0]
	st.mu.Lock()
	st.failures = 1
	st.cooldownUntil = time.Now().Add(-time.Second)
	st.mu.Unlock()

	quotes, err := g.GetQuotes([]string{"sh600036"})
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.first(); got != "primary" {
		t.Fatalf("expired cooldown should probe primary first, got %q", got)
	}
	if quotes["sh600036"].Price != 42 {
		t.Fatalf("expected primary quote 42, got %+v", quotes["sh600036"])
	}
}

func TestGatewayAllSourcesFail(t *testing.T) {
	a := &fakeSource{name: "a", err: fmt.Errorf("a down")}
	b := &fakeSource{name: "b", err: fmt.Errorf("b down")}
	g := newGateway([]source.Source{a, b}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})
	g.ttl = 0

	if _, err := g.GetQuotes([]string{"sh600036"}); err == nil {
		t.Fatal("expected error when all sources fail")
	}
}

func TestGatewayBarsFallback(t *testing.T) {
	a := &fakeSource{name: "a", barsErr: fmt.Errorf("bars down")}
	b := &fakeSource{name: "b", bars: []model.Bar{{Date: "2026-12-03", Close: 42}}}
	g := newGateway([]source.Source{a, b}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})

	bars, err := g.GetBars("sh600036", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 1 || bars[0].Close != 42 {
		t.Fatalf("unexpected bars: %+v", bars)
	}
}
