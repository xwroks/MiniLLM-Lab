package strategy

import "sort"

// StrategyStat 是策略自动选择所需的影子表现样本。
type StrategyStat struct {
	ID              string
	ReturnPct       float64
	BenchmarkReturn float64
	Samples         int
}

// SelectStrategy 在 auto 模式下按影子超额收益选择策略。
// 规则：样本少于 3 个不参与；有正超额时选超额最高；全部跑输基准则切到防守低波。
func SelectStrategy(stats []StrategyStat) string {
	if len(stats) == 0 {
		return DefaultPluginID
	}
	eligible := make([]StrategyStat, 0, len(stats))
	for _, s := range stats {
		if s.Samples >= 3 {
			eligible = append(eligible, s)
		}
	}
	if len(eligible) == 0 {
		return DefaultPluginID
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		return eligible[i].ReturnPct-eligible[i].BenchmarkReturn >
			eligible[j].ReturnPct-eligible[j].BenchmarkReturn
	})
	best := eligible[0]
	if best.ReturnPct-best.BenchmarkReturn <= 0 {
		return "defensive_v1"
	}
	if best.ID == "" {
		return DefaultPluginID
	}
	return ResolvePlugin(best.ID).ID()
}
