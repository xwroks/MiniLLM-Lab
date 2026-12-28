package loop

import (
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

// W1-07：LLM 复核护栏阈值配置化（最低卖出置信度、单轮最多额外退出只数）。
func TestReviewLimitsFromConfigDefaults(t *testing.T) {
	lim := reviewLimitsFromConfig(config.LLMConfig{})
	if lim.MinSellConfidence != 0.5 || lim.MaxExtraExits != 2 {
		t.Fatalf("零值应回退默认 0.5/2, got %+v", lim)
	}
	lim = reviewLimitsFromConfig(config.LLMConfig{MinSellConfidence: 1.5, MaxExtraExits: 9})
	if lim.MinSellConfidence != 0.5 || lim.MaxExtraExits != 2 {
		t.Fatalf("越界值应回退默认 0.5/2, got %+v", lim)
	}
	lim = reviewLimitsFromConfig(config.LLMConfig{MinSellConfidence: 0.7, MaxExtraExits: 1})
	if lim.MinSellConfidence != 0.7 || lim.MaxExtraExits != 1 {
		t.Fatalf("显式配置未生效: %+v", lim)
	}
}

func TestMergeStrategyReviewConfigurableConfidenceAndCap(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 1000, CurrentPrice: 10},
		{Code: "sh600002", Shares: 1000, CurrentPrice: 10},
	}}
	review := []model.Decision{
		{Code: "sh600001", Action: "sell", Confidence: 0.68, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600002", Action: "sell", Confidence: 0.75, Reason: "公告业绩预亏，建议提前退出"},
	}

	// 默认（0.5 阈值、上限 2）：两只都通过。
	got := mergeStrategyReviewWithLimits(acct, nil, review, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2})
	if len(got) != 2 {
		t.Fatalf("默认应保留 2 条 LLM 退出，got %d", len(got))
	}
	// 配置最低置信度 0.7：0.68 被拒，只保留 0.75。
	got = mergeStrategyReviewWithLimits(acct, nil, review, reviewLimits{MinSellConfidence: 0.7, MaxExtraExits: 2})
	if len(got) != 1 || got[0].Code != "sh600002" {
		t.Fatalf("阈值 0.7 应只保留 sh600002, got %+v", got)
	}
	// 配置单轮上限 1：按置信度降序只保留 0.75。
	got = mergeStrategyReviewWithLimits(acct, nil, review, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 1})
	if len(got) != 1 || got[0].Code != "sh600002" {
		t.Fatalf("上限 1 应只保留 sh600002, got %+v", got)
	}
}
