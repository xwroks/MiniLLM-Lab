package gateway

import (
	"fmt"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/source"
)

func TestSaneQuoteRejectsImplausibleMove(t *testing.T) {
	base := model.Stock{Code: "sh600036", Price: 42, PrevClose: 42}
	if !saneQuote(base) {
		t.Fatal("normal quote should pass")
	}

	jump := model.Stock{Code: "sh600036", Price: 100, PrevClose: 42}
	if saneQuote(jump) {
		t.Fatal("price jumping 138% against prev close must be rejected")
	}

	aboveHigh := model.Stock{Code: "sh600036", Price: 50, PrevClose: 48, High: 46, Low: 44}
	if saneQuote(aboveHigh) {
		t.Fatal("price far above day high must be rejected")
	}

	belowLow := model.Stock{Code: "sh600036", Price: 40, PrevClose: 42, High: 44, Low: 43}
	if saneQuote(belowLow) {
		t.Fatal("price far below day low must be rejected")
	}
}

func TestKeepSaneDropsDirtyEntries(t *testing.T) {
	in := map[string]model.Stock{
		"sh600036": {Code: "sh600036", Price: 42, PrevClose: 42},
		"sz000001": {Code: "sz000001", Price: 120, PrevClose: 12},
		"sh601398": {Code: "sh601398", Price: 0, PrevClose: 9},
	}
	out, rejected := keepSane(in)
	if rejected != 2 {
		t.Fatalf("expected 2 rejected, got %d", rejected)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 surviving quote, got %d", len(out))
	}
}

func TestGatewayRejectsDirtySourceAndUsesNext(t *testing.T) {
	rec := &callRecorder{}
	dirty := &fakeSource{
		name:   "dirty",
		quotes: map[string]model.Stock{"sh600036": {Code: "sh600036", Price: 100, PrevClose: 42}},
		rec:    rec,
	}
	clean := &fakeSource{
		name:   "clean",
		quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)},
		rec:    rec,
	}
	g := newGateway([]source.Source{dirty, clean}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})
	g.ttl = 0

	quotes, err := g.GetQuotes([]string{"sh600036"})
	if err != nil {
		t.Fatal(err)
	}
	if quotes["sh600036"].Price != 42 {
		t.Fatalf("dirty source must not win, got %+v", quotes["sh600036"])
	}
	if rec.first() != "dirty" {
		t.Fatalf("dirty source should be tried first, got %q", rec.first())
	}
}

func TestGatewayStickySourceHoldsWithinThreshold(t *testing.T) {
	a := &fakeSource{name: "a", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}}
	b := &fakeSource{name: "b", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}}
	g := newGateway([]source.Source{a, b}, []time.Duration{100 * time.Millisecond, 120 * time.Millisecond})

	// 初始排序：a 更快。
	if got := g.orderedSources()[0].name; got != "a" {
		t.Fatalf("initial head should be a, got %q", got)
	}

	// 粘性指向 b：只慢 20%（在 30% 阈值内），b 应保持在队首。
	g.policy.markSticky("b")
	if got := g.orderedSources()[0].name; got != "b" {
		t.Fatalf("sticky source b should stay head, got %q", got)
	}

	// b 明显变慢（2 倍），粘性失效，a 重新夺位。
	for _, st := range g.sources {
		if st.name == "b" {
			st.mu.Lock()
			st.ewma = 200 * time.Millisecond
			st.mu.Unlock()
		}
	}
	if got := g.orderedSources()[0].name; got != "a" {
		t.Fatalf("slow sticky source should be replaced, got %q", got)
	}
}

func TestGatewayStaleFallbackKeepsPriceWhenAllSourcesFail(t *testing.T) {
	good := &fakeSource{name: "good", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 42)}}
	backup := &fakeSource{name: "backup", quotes: map[string]model.Stock{"sh600036": stock("sh600036", 41)}}
	g := newGateway([]source.Source{good, backup}, []time.Duration{10 * time.Millisecond, 20 * time.Millisecond})
	g.ttl = 0

	if _, err := g.GetQuotes([]string{"sh600036"}); err != nil {
		t.Fatal(err)
	}
	if stale, _ := g.StaleMeta(); stale {
		t.Fatal("fresh quote should not be marked stale")
	}

	good.err = fmt.Errorf("down")
	backup.err = fmt.Errorf("down")

	quotes, err := g.GetQuotes([]string{"sh600036"})
	if err != nil {
		t.Fatalf("stale fallback should swallow the error, got %v", err)
	}
	if quotes["sh600036"].Price != 42 {
		t.Fatalf("stale fallback should return last good price, got %+v", quotes["sh600036"])
	}
	if stale, _ := g.StaleMeta(); !stale {
		t.Fatal("fallback result should be marked stale")
	}
}

func TestTokenBucketSkipsWhenBudgetExhausted(t *testing.T) {
	p := newPolicy()
	for i := 0; i < int(sourceBurst); i++ {
		if !p.take("src", false) {
			t.Fatalf("burst request %d should pass", i+1)
		}
	}
	if p.take("src", false) {
		t.Fatal("request beyond burst should be skipped for a non-last source")
	}
}
