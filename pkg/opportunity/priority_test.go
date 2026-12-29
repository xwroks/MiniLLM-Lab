package opportunity

import (
	"strings"
	"testing"

	"aiguling/pkg/marketboard"
)

func TestBuildPromptShortTermPriority(t *testing.T) {
	sys, _ := BuildPrompt(marketboard.Overview{}, nil)
	for _, want := range []string{"1–2 个交易日", "短期", "优先", "长期"} {
		if !strings.Contains(sys, want) {
			t.Fatalf("prompt missing %q: %s", want, sys)
		}
	}
	if strings.Contains(sys, "3–10 个交易日") {
		t.Fatalf("prompt still uses old 3–10 horizon: %s", sys)
	}
}

func TestApplyLLMDefaultHorizonIsShortTerm(t *testing.T) {
	res := Scan(&marketboard.Snapshot{Stocks: []marketboard.Stock{testStock("sh600519", "贵州茅台")}}, nil, 30)
	raw := `{"picks":[{"code":"600519","score":91,"category":"core","thesis":"量价与资金共振","risks":"高位回落"}]}`
	if _, err := ApplyLLM(&res, raw); err != nil {
		t.Fatalf("ApplyLLM: %v", err)
	}
	if len(res.Picks) == 0 || res.Picks[0].Horizon != "1–2 个交易日" {
		t.Fatalf("default horizon=%q, want 1–2 个交易日", res.Picks[0].Horizon)
	}
}
