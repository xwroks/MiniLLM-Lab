package loop

import (
	"testing"

	"aiguling/pkg/model"
)

func TestLLMReviewAddAndReduce(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{{Code: "sh600000", Name: "测试银行", Shares: 1000, AvgCost: 10, CurrentPrice: 12}}}
	out, _ := mergeStrategyReviewAudit(acct, nil, []model.Decision{
		{Code: "sh600000", Action: "add", Shares: 800, Confidence: 0.8, Reason: "趋势强化，放量突破"},
	}, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, "")
	if len(out) != 1 || out[0].Action != "buy" || out[0].Shares != 500 || out[0].Reason[:len("AI复核加仓")] != "AI复核加仓" {
		t.Fatalf("add should be capped to 50%% holding and converted to buy: %+v", out)
	}
	if len(out[0].Signals) != 2 || out[0].Signals[1] != "add" {
		t.Fatalf("add signal missing: %+v", out[0].Signals)
	}

	out, _ = mergeStrategyReviewAudit(acct, nil, []model.Decision{
		{Code: "sh600000", Action: "reduce", Shares: 400, Confidence: 0.7, Reason: "浮盈后跌破均线，先降仓锁定利润"},
	}, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, "")
	if len(out) != 1 || out[0].Action != "sell" || out[0].Shares != 400 || out[0].Signals[1] != "reduce" {
		t.Fatalf("reduce should stay partial sell: %+v", out)
	}

	// 低置信度 / 矛盾文字 / 与草案卖出冲突均应被拒绝。
	out, _ = mergeStrategyReviewAudit(acct, nil, []model.Decision{
		{Code: "sh600000", Action: "add", Shares: 100, Confidence: 0.4, Reason: "想加仓"},
		{Code: "sh600000", Action: "reduce", Shares: 100, Confidence: 0.4, Reason: "减仓"},
	}, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, "")
	if len(out) != 0 {
		t.Fatalf("low confidence add/reduce must be rejected: %+v", out)
	}
	base := []model.Decision{{Code: "sh600000", Action: "sell", Shares: 1000, Reason: "止损", Signals: []string{"策略", "stop"}}}
	out, _ = mergeStrategyReviewAudit(acct, base, []model.Decision{
		{Code: "sh600000", Action: "add", Shares: 100, Confidence: 0.9, Reason: "逆势加仓"},
		{Code: "sh600000", Action: "reduce", Shares: 100, Confidence: 0.9, Reason: "再减仓"},
	}, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, "")
	if len(out) != 1 || out[0].Action != "sell" || out[0].Signals[1] != "stop" {
		t.Fatalf("add/reduce must not conflict with strategy sell: %+v", out)
	}
}
