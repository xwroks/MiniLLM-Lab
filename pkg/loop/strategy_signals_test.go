package loop

import "testing"

func TestMarketSignalsIncludesMoneyFlow(t *testing.T) {
	l := &Loop{prov: &provider{}}
	l.prov.SetFlowProvider(func(code string) (float64, bool) {
		if code == "sh600000" {
			return 3.5, true
		}
		return 0, false
	})
	sig := l.marketSignals([]string{"sh600000", "sh600001"})
	if sig == nil || sig.MoneyFlowRatio["sh600000"] != 3.5 {
		t.Fatalf("expected flow ratio 3.5 for sh600000, got %+v", sig)
	}
	if _, ok := sig.MoneyFlowRatio["sh600001"]; ok {
		t.Fatalf("missing flow should be omitted: %+v", sig)
	}
}
