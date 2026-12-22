package strategy

import (
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestAnalyzeAtCapsExposureByMandateTotalWeight(t *testing.T) {
	acct := &model.Account{InitialCapital: 100000, Cash: 100000, Positions: []model.Position{}}
	cfg := DefaultConfig()
	cfg.MaxTotalWeight = 0.58
	plan := AnalyzeAt(acct, map[string]model.Stock{}, map[string][]model.Bar{}, nil, nil, cfg, time.Now())
	if plan == nil {
		t.Fatal("plan nil")
	}
	if plan.Exposure > 0.5801 {
		t.Fatalf("Exposure=%v want <=0.58 (授权总仓硬上限)", plan.Exposure)
	}
	if got := plan.Summary(); got == "" {
		t.Fatal("summary empty")
	}
}
