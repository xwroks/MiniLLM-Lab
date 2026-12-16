package strategy

import "testing"

func TestRiskModeAppliesScoreAndTimeStopAfterPlugin(t *testing.T) {
	// swing_v1 保持自身默认基线 54 分 / 10 日（兼容既有回测与测试）。
	swing := ResolvePlugin("swing_v1").Apply(DefaultConfig())
	if swing.MinScore != 54 || swing.TimeStopDays != 10 {
		t.Fatalf("swing 默认基线被改写: score=%v timeStop=%d", swing.MinScore, swing.TimeStopDays)
	}
	// 三档风险风格在插件之后统一施加评分/时间止损差异，避免被插件覆盖。
	for _, tc := range []struct {
		mode  string
		score float64
		days  int
	}{
		{"aggressive", 51, 12},
		{"balanced", 54, 10},
		{"conservative", 58, 8},
	} {
		got := ApplyRiskMode(swing, tc.mode)
		if got.MinScore != tc.score || got.TimeStopDays != tc.days {
			t.Errorf("%s: score=%v timeStop=%d, want %v/%d", tc.mode, got.MinScore, got.TimeStopDays, tc.score, tc.days)
		}
	}
	// 对其他插件同样在插件 Apply 之后生效；稳重模式把插件固定的长周期时间止损收紧到 8 日，
	// 风险模式在插件基线上 +2 日且不套用旧的 20 日上限。
	breakout := ResolvePlugin("breakout_v1").Apply(DefaultConfig())
	if breakout.TimeStopDays != 45 {
		t.Fatalf("breakout 插件时间止损基线=%d, want 45", breakout.TimeStopDays)
	}
	stable := ApplyRiskMode(breakout, "conservative")
	if stable.TimeStopDays != 8 {
		t.Fatalf("稳重模式未收紧 breakout 时间止损: %d", stable.TimeStopDays)
	}
	risk := ApplyRiskMode(breakout, "aggressive")
	if risk.MinScore != breakout.MinScore-3 || risk.TimeStopDays != 47 {
		t.Fatalf("风险模式相对 breakout 的调整错误: score=%v timeStop=%d", risk.MinScore, risk.TimeStopDays)
	}
}
