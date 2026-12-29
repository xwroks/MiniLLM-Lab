package main

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/opportunity"
)

func TestApplyDeepScoresBlendsRecentResult(t *testing.T) {
	a := &app{deep: newDeepScanStore(filepath.Join(t.TempDir(), "deep.json"))}
	a.deep.result = opportunity.DeepResult{
		GeneratedAt: time.Now().Format(time.RFC3339),
		Items: []opportunity.DeepItem{{
			Code: "sh600000", Score: 80, DeepScore: 80, Setup: "趋势放量",
		}},
	}
	a.deep.finished = time.Now()
	res := opportunity.Result{
		Analysis: "quant",
		Candidates: []opportunity.Item{{
			Code: "sh600000", Score: 50, QuantScore: 50,
		}},
		Picks: []opportunity.Item{{
			Code: "sh600000", Score: 50, QuantScore: 50,
		}},
	}
	a.applyDeepScores(&res)
	if res.Analysis != "quant+deep" {
		t.Fatalf("analysis not marked: %s", res.Analysis)
	}
	if got := res.Candidates[0].Score; got != 72.5 {
		t.Fatalf("candidate score = %.1f, want 72.5", got)
	}
	if got := res.Candidates[0].DeepSetup; got != "趋势放量" {
		t.Fatalf("deep setup = %q", got)
	}
	if got := res.Picks[0].Score; got != 72.5 {
		t.Fatalf("pick score = %.1f, want 72.5", got)
	}
}

func TestApplyDeepScoresIgnoresStaleResult(t *testing.T) {
	a := &app{deep: newDeepScanStore(filepath.Join(t.TempDir(), "deep.json"))}
	a.deep.result = opportunity.DeepResult{
		GeneratedAt: time.Now().Add(-72 * time.Hour).Format(time.RFC3339),
		Items:       []opportunity.DeepItem{{Code: "sh600000", Score: 90}},
	}
	a.deep.finished = time.Now().Add(-72 * time.Hour)
	res := opportunity.Result{Candidates: []opportunity.Item{{Code: "sh600000", Score: 50}}, Analysis: "quant"}
	a.applyDeepScores(&res)
	if res.Candidates[0].Score != 50 || res.Analysis != "quant" {
		t.Fatalf("stale deep result should be ignored: %+v", res)
	}
}
