package main

import (
	"strings"
	"testing"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

// TestExperimentFieldsNotInDefaultParamsHash 证明实验开关不进入默认报告参数视图/参数哈希，
// 默认参数哈希仍为 G0/Wave2 基线的 19c3ddd654bc…；默认路径线上行为不变。
func TestExperimentFieldsNotInDefaultParamsHash(t *testing.T) {
	pcfg := backtest.PortfolioConfig{
		StartCash: 1_000_000, Warmup: 120, SlippageBps: 5,
		Strategy: strategy.DefaultConfig(), StrategyID: "swing_v1",
		Game: config.GameConfig{MinPositions: 5, MaxPositions: 10, EnforceMinPositions: true, MaxSingleWeight: 0.25},
	}
	eff := backtest.EffectiveStrategy(pcfg)
	v0 := viewStrategy(eff)
	h0 := paramsSHA256(v0)
	if !strings.HasPrefix(h0, "19c3ddd654bc") {
		t.Fatalf("default params hash changed: %s (want prefix 19c3ddd654bc)", h0)
	}
	pcfg.StrategyOverrides = &strategy.Config{Experiment: strategy.ExperimentConfig{
		DisableKineticExit: true, KineticRequireLossR: 1.0, TimeStopTradingDays: true, FreezeEntryR: true, DisableSub200PartialRule: true,
	}}
	eff2 := backtest.EffectiveStrategy(pcfg)
	v2 := viewStrategy(eff2)
	h2 := paramsSHA256(v2)
	if h0 != h2 {
		t.Fatalf("experiment flags leaked into params view/hash: %s vs %s", h0, h2)
	}
	if v0 != v2 {
		t.Fatalf("experiment flags changed strategyParamsView: %+v vs %+v", v0, v2)
	}
}
