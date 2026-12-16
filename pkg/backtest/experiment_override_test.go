package backtest

import (
	"reflect"
	"testing"

	"aiguling/pkg/strategy"
)

// TestExperimentOverrideOnlyTouchesExperiment 证明实验开关只写入 Experiment 字段，
// 不改变其余生效参数；默认（零值）与旧 EffectiveStrategy 完全一致。
func TestExperimentOverrideOnlyTouchesExperiment(t *testing.T) {
	base := PortfolioConfig{Strategy: strategy.DefaultConfig(), StrategyID: "swing_v1"}
	def := EffectiveStrategy(base)
	if def.Experiment != (strategy.ExperimentConfig{}) {
		t.Fatalf("default experiment must be zero: %+v", def.Experiment)
	}
	ov := base
	ov.StrategyOverrides = &strategy.Config{Experiment: strategy.ExperimentConfig{DisableKineticExit: true, TimeStopTradingDays: true}}
	got := EffectiveStrategy(ov)
	if !got.Experiment.DisableKineticExit || !got.Experiment.TimeStopTradingDays {
		t.Fatalf("experiment flags not copied: %+v", got.Experiment)
	}
	a, b := def, got
	a.Experiment, b.Experiment = strategy.ExperimentConfig{}, strategy.ExperimentConfig{}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("experiment override changed non-experiment strategy params:\ndef=%+v\ngot=%+v", a, b)
	}
	// 仅覆盖数值字段（如邻域）时仍按旧语义生效。
	ov2 := base
	ov2.StrategyOverrides = &strategy.Config{RiskPerTradePct: 0.0096}
	got2 := EffectiveStrategy(ov2)
	if got2.RiskPerTradePct != 0.0096 || got2.ATRStopMult != def.ATRStopMult || got2.Kind != def.Kind {
		t.Fatalf("numeric override semantics changed: %+v", got2)
	}
}
