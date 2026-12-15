package main

import (
	"encoding/json"
	"strings"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/risk"
)

func TestEffectiveDrawdownWarnPct(t *testing.T) {
	if got := effectiveDrawdownWarnPct(risk.PortfolioLimits{DrawdownWarnPct: 12, DrawdownScaleStartPct: 5}); got != 12 {
		t.Fatalf("explicit warn=%v, want 12", got)
	}
	if got := effectiveDrawdownWarnPct(risk.PortfolioLimits{DrawdownWarnPct: 0, DrawdownScaleStartPct: 5}); got != 5 {
		t.Fatalf("scale-start warn=%v, want 5", got)
	}
	if got := effectiveDrawdownWarnPct(risk.PortfolioLimits{}); got != 0 {
		t.Fatalf("disabled warn=%v, want 0", got)
	}
}

func TestPortfolioLimitsJSONUsesSnakeCaseKeys(t *testing.T) {
	l := risk.PortfolioLimitsFromConfig(config.DefaultConfig())
	raw, err := json.Marshal(l)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, key := range []string{`"max_risk_r"`, `"drawdown_stop_pct"`, `"drawdown_scale_start_pct"`, `"risk_per_trade_pct"`} {
		if !strings.Contains(s, key) {
			t.Fatalf("limits json missing %s: %s", key, s)
		}
	}
	if strings.Contains(s, "DrawdownStopPct") {
		t.Fatalf("limits json leaked Go field name: %s", s)
	}
}
