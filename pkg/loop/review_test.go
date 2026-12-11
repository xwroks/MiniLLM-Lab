package loop

import (
	"testing"

	"aiguling/pkg/model"
)

func TestMergeStrategyReviewVetoesBuyKeepsStops(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 1000, CurrentPrice: 10},
		{Code: "sh600002", Shares: 500, CurrentPrice: 20},
	}}
	base := []model.Decision{
		{Code: "sh600000", Action: "buy", Shares: 300},
		{Code: "sh600001", Action: "sell", Shares: 1000, Reason: "策略止损：跌破止损", Signals: []string{"策略", "stop"}},
	}
	review := []model.Decision{
		{Code: "sh600000", Action: "hold", Reason: "业绩暴雷"},
		{Code: "sh600001", Action: "hold"}, // 不得否决硬止损
		{Code: "sh600002", Action: "sell", Reason: "行业政策转向"},
	}
	out := mergeStrategyReview(acct, base, review)
	var buy, stop, extra int
	for _, d := range out {
		switch {
		case d.Code == "sh600000" && d.Action == "buy":
			buy++
		case d.Code == "sh600001" && d.Action == "sell":
			stop++
		case d.Code == "sh600002" && d.Action == "sell":
			extra++
		}
	}
	if buy != 0 {
		t.Fatal("LLM hold should veto the strategy buy")
	}
	if stop != 1 {
		t.Fatal("hard stop must not be vetoed")
	}
	if extra != 1 {
		t.Fatal("LLM early exit should be added with full position")
	}
}

func TestMergeStrategyReviewNoReviewKeepsBase(t *testing.T) {
	base := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 100}}
	out := mergeStrategyReview(&model.Account{}, base, nil)
	if len(out) != 1 || out[0].Action != "buy" {
		t.Fatalf("no review should keep base, got %#v", out)
	}
}
