package loop

import (
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

// TestApplyExplicitAIParams 配置权威 A：
//   - 默认配置（未显式改 ai.*）下，结果与插件基线完全一致（不改线上行为）；
//   - 显式修改白名单字段（与默认值不同）后，在插件 Apply 之后覆盖插件硬编码值；
//   - 未显式修改的字段仍保持插件基线。
func TestApplyExplicitAIParams(t *testing.T) {
	baseCfg := config.DefaultConfig()
	pluginBase := strategy.ResolvePlugin("swing_v1").Apply(strategyParams(baseCfg))

	// 1) 默认配置：不覆盖任何字段。
	got := pluginBase
	applyExplicitAIParams(&got, baseCfg)
	if got != pluginBase {
		t.Fatalf("默认配置不应覆盖插件基线\n got=%+v\nwant=%+v", got, pluginBase)
	}

	// 2) 显式修改 min_candidate_score / time_stop_days / atr_stop_mult：
	//    插件 Apply 会把它们写回 54 / 10 / 1.6，显式覆盖必须生效。
	cfg := config.DefaultConfig()
	cfg.AI.MinCandidateScore = 61
	cfg.AI.TimeStopDays = 7
	cfg.AI.ATRStopMult = 2.2
	cfg.AI.TakeProfitR = 3.4
	cfg.AI.MaxSectorWeight = 0.25
	cfg.AI.MaxSectorCount = 2
	cfg.AI.RiskPerTradePct = 0.010

	sc := strategy.ResolvePlugin("swing_v1").Apply(strategyParams(cfg))
	applyExplicitAIParams(&sc, cfg)
	if sc.MinScore != 61 || sc.TimeStopDays != 7 || sc.ATRStopMult != 2.2 {
		t.Fatalf("显式覆盖未生效: MinScore=%v TimeStopDays=%v ATRStopMult=%v", sc.MinScore, sc.TimeStopDays, sc.ATRStopMult)
	}
	if sc.TakeProfitR != 3.4 || sc.MaxSectorWeight != 0.25 || sc.MaxSectorCount != 2 {
		t.Fatalf("其余白名单字段未覆盖: TakeProfitR=%v MaxSectorWeight=%v MaxSectorCount=%v", sc.TakeProfitR, sc.MaxSectorWeight, sc.MaxSectorCount)
	}
	if sc.RiskPerTradePct != 0.010 {
		t.Fatalf("RiskPerTradePct=%v want 0.010", sc.RiskPerTradePct)
	}
	// 3) 未显式修改的字段保持插件基线（swing_v1：ATRTrailMult 1.8、PartialTakePct 0.4、FastExitSeconds 20）。
	if sc.ATRTrailMult != pluginBase.ATRTrailMult || sc.PartialTakePct != pluginBase.PartialTakePct || sc.FastExitSeconds != pluginBase.FastExitSeconds {
		t.Fatalf("未修改字段被误改: ATRTrailMult=%v PartialTakePct=%v FastExitSeconds=%v", sc.ATRTrailMult, sc.PartialTakePct, sc.FastExitSeconds)
	}
	// 4) 非白名单字段（如 TopN）即使与默认不同也不覆盖策略参数。
	cfg2 := config.DefaultConfig()
	cfg2.AI.TopN = 9
	cfg2.AI.PartialTakePct = 0.6 // 兼容字段，不在白名单
	sc2 := strategy.ResolvePlugin("swing_v1").Apply(strategyParams(cfg2))
	before := sc2
	applyExplicitAIParams(&sc2, cfg2)
	if sc2 != before {
		t.Fatalf("非白名单字段不应影响策略参数")
	}
}
