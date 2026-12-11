package strategy

import "testing"

func TestPluginRegistryResolvesAndAdjusts(t *testing.T) {
	if len(ListPlugins()) < 2 {
		t.Fatalf("plugins=%+v", ListPlugins())
	}
	if got := ResolvePlugin("").ID(); got != DefaultPluginID {
		t.Fatalf("empty id=%s", got)
	}
	if got := ResolvePlugin("unknown").ID(); got != DefaultPluginID {
		t.Fatalf("unknown id=%s", got)
	}
	def := ResolvePlugin("defensive_v1")
	base := DefaultConfig()
	got := def.Apply(base)
	if got.MinScore <= base.MinScore {
		t.Fatalf("defensive MinScore=%.2f base=%.2f", got.MinScore, base.MinScore)
	}
	if got.MaxSingleWeight >= base.MaxSingleWeight {
		t.Fatalf("defensive MaxSingleWeight=%.2f base=%.2f", got.MaxSingleWeight, base.MaxSingleWeight)
	}
	if !PluginExists("trend_v1") || PluginExists("nope") {
		t.Fatal("PluginExists mismatch")
	}
}
