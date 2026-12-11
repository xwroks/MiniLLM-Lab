package main

import (
	"strings"
	"testing"
)

func TestAIOpportunityTradeUI(t *testing.T) {
	for _, required := range []string{
		"AI 机会榜",
		`id="oppStrip"`,
		`id="oppRefresh"`,
		`data-opp="core"`,
		"loadAIOpportunities",
		"setOppTab",
		"pickOppStock",
		"/api/ai/opportunities",
		".opp-card",
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("player page missing %q", required)
		}
	}
}
