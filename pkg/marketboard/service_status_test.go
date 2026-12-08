package marketboard

import (
	"testing"
	"time"
)

func TestStatusMarksSinaFallbackDegraded(t *testing.T) {
	s := &Service{}
	s.snap = &Snapshot{Source: "sina-market", Universe: 5940, AsOf: time.Now()}
	st := s.Status()
	if st.Health != "degraded" {
		t.Fatalf("health=%q want degraded", st.Health)
	}
	if st.Universe != 5940 || st.Expected != expectedUniverse {
		t.Fatalf("universe=%d expected=%d", st.Universe, st.Expected)
	}
	if st.Completeness <= 0 || st.Completeness > 100 {
		t.Fatalf("completeness=%v", st.Completeness)
	}
}

func TestStatusNilSnapshotIsUnknown(t *testing.T) {
	s := &Service{}
	st := s.Status()
	if st.Health != "unknown" || st.Expected != expectedUniverse {
		t.Fatalf("status=%+v", st)
	}
}

func TestNormalizeTabAllowsSearchAndRankAliases(t *testing.T) {
	cases := map[string]string{
		"": "hot", "daily": "hot", "gain": "gainers", "loss": "losers",
		"amount": "amount", "turnover": "turnover", "volratio": "volratio",
		"all": "all", "unknown": "all",
	}
	for in, want := range cases {
		if got := normalizeTab(in); got != want {
			t.Fatalf("normalizeTab(%q)=%q want %q", in, got, want)
		}
	}
}
