package loop

import (
	"testing"

	"aiguling/pkg/model"
)

func TestPreopenReferenceEnrichAndOrder(t *testing.T) {
	decisions := []model.Decision{
		{Code: "sh600001", Name: "卖出样本", Action: "sell", Shares: 100, Score: 100, Price: 10},
		{Code: "sh600002", Name: "低分买", Action: "buy", Shares: 100, Score: 60, Price: 10},
		{Code: "sh600003", Name: "高分买", Action: "buy", Shares: 100, Score: 90, Price: 12},
	}
	review := []model.Decision{
		{Code: "sh600003", Action: "buy", Confidence: 0.82, RefPhase: "盘中回踩", RefCondition: "回踩12.1不破且量能配合", Invalidation: "跌破11.5"},
		{Code: "sh600001", Action: "sell", Confidence: 0.76, RefPhase: "竞价", RefCondition: "竞价低开且板块走弱", Invalidation: "高开转强"},
	}
	enriched := enrichPreopenReferences(decisions, review)
	ordered := orderPreopenReferences(enriched)
	if len(ordered) != 3 {
		t.Fatalf("len=%d want 3", len(ordered))
	}
	if ordered[0].Code != "sh600003" || ordered[1].Code != "sh600002" || ordered[2].Code != "sh600001" {
		t.Fatalf("参考任务顺序错误: %+v", ordered)
	}
	for i, d := range ordered {
		if !d.ReferenceOnly {
			t.Fatalf("任务%d 未标记 ReferenceOnly", i+1)
		}
		if d.RefOrder != i+1 {
			t.Fatalf("任务%d RefOrder=%d", i+1, d.RefOrder)
		}
		if d.RefCondition == "" || d.RefPhase == "" {
			t.Fatalf("任务%d 缺少参考阶段或条件: %+v", i+1, d)
		}
	}
	if ordered[0].RefCondition != "回踩12.1不破且量能配合" || ordered[0].Invalidation != "跌破11.5" {
		t.Fatalf("AI 参考条件未回填: %+v", ordered[0])
	}
	if ordered[0].Confidence != 0.82 || ordered[1].Confidence < 0.35 || ordered[2].Confidence != 0.76 {
		t.Fatalf("信心回退或保留异常: %+v", ordered)
	}
}

func TestNormalizeRefPhase(t *testing.T) {
	cases := map[string]string{
		"竞价":     "竞价",
		"开盘30分钟": "开盘30分钟",
		"盘中回踩":   "盘中回踩",
		"尾盘确认":   "尾盘确认",
		"收盘前":    "开盘后验证",
		"":       "开盘后验证",
	}
	for in, want := range cases {
		if got := normalizeRefPhase(in); got != want {
			t.Fatalf("normalizeRefPhase(%q)=%q want %q", in, got, want)
		}
	}
}
