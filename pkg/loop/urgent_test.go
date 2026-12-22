package loop

import (
	"testing"

	"aiguling/pkg/model"
)

func TestUrgentExitDecisionsIncludesTakeProfit(t *testing.T) {
	in := []model.Decision{
		{Code: "sh600001", Action: "sell", Shares: 300, Reason: "分批止盈①", Signals: []string{"策略", "take"}},
		{Code: "sh600002", Action: "sell", Shares: 1000, Reason: "策略止损", Signals: []string{"策略", "stop"}},
		{Code: "sh600003", Action: "buy", Shares: 100, Signals: []string{"策略", "entry"}},
	}
	out := urgentExitDecisions(in)
	if len(out) != 2 {
		t.Fatalf("urgent exits=%d want 2", len(out))
	}
	if out[0].Code != "sh600001" || out[1].Code != "sh600002" {
		t.Fatalf("unexpected urgent exits: %+v", out)
	}
}

func TestPartialTakeStage(t *testing.T) {
	cases := map[string]int{
		"分批止盈①：达到1.0R": 1,
		"分批止盈②：达到1.8R": 2,
		"分批止盈③：达到2.8R": 0,
		"轮动锁利：达到1.0R":  1,
		"策略止损":         0,
	}
	for reason, want := range cases {
		if got := partialTakeStage(reason); got != want {
			t.Fatalf("partialTakeStage(%q)=%d want %d", reason, got, want)
		}
	}
}
