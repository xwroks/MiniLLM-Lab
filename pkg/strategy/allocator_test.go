package strategy

import "testing"

func TestSelectStrategyPrefersPositiveExcess(t *testing.T) {
	got := SelectStrategy([]StrategyStat{
		{ID: "trend_v1", ReturnPct: 4, BenchmarkReturn: 3, Samples: 5},
		{ID: "defensive_v1", ReturnPct: 2, BenchmarkReturn: 1, Samples: 5},
	})
	if got != "trend_v1" {
		t.Fatalf("got %s", got)
	}
}

func TestSelectStrategyFallsBackDefensiveWhenAllLose(t *testing.T) {
	got := SelectStrategy([]StrategyStat{
		{ID: "trend_v1", ReturnPct: -4, BenchmarkReturn: 1, Samples: 5},
	})
	if got != "defensive_v1" {
		t.Fatalf("got %s", got)
	}
}

func TestSelectStrategyNeedsSamples(t *testing.T) {
	got := SelectStrategy([]StrategyStat{{ID: "trend_v1", ReturnPct: 9, BenchmarkReturn: 0, Samples: 2}})
	if got != DefaultPluginID {
		t.Fatalf("got %s", got)
	}
}
