package strategy

import "fmt"

// ReviewRulesText 返回当前生效量化参数对应的复核门槛说明。
// LLM 提示词、复核说明与审计展示统一使用该文本，避免提示词手写阈值与策略配置脱节。
func (c Config) ReviewRulesText() string {
	c = c.normalized()
	return fmt.Sprintf("核心仓：评分≥%.0f、2日EV≥%.2f%%、盈亏比≥%.2f；持仓保留需 HoldScore≥%.0f 且剩余2日空间≥%.1f%%。"+
		"机动仓：评分≥%.0f、2日EV≥%.2f%%、盈亏比≥%.2f。"+
		"日频卫星仓：评分≥%.0f、2日EV≥%.2f%%、盈亏比≥%.2f，单只≤%.1f%%、总≤%.1f%%，仅在核心仓空仓日启用。"+
		"观察候选 AI 小仓提案沿用卫星仓评分/EV/盈亏比门槛，confidence≥0.65。",
		c.MinScore, c.MinEV2Pct*100, c.MinRR2, c.HoldMinScore, c.HoldMinUpsidePct,
		c.TacticalMinScore, c.TacticalMinEV2Pct*100, c.TacticalMinRR2,
		c.SatelliteMinScore, c.SatelliteMinEV2Pct*100, c.SatelliteMinRR2,
		c.SatelliteMaxWeight*100/float64(c.SatelliteMaxPositions), c.SatelliteMaxWeight*100)
}

// DefaultT1ReviewRules 返回默认 T+1 轮动插件的复核门槛说明，供未携带有效配置的测试/降级路径使用。
func DefaultT1ReviewRules() string {
	return ResolvePlugin("t1_rotation_v2").Apply(Config{}).ReviewRulesText()
}
