package paramai

import (
	"encoding/json"
	"strings"
	"testing"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

func baseCtx(risk string) Context {
	m := *autopilot.DefaultMandate(1)
	m.Universe = []string{"sh600036", "sz000001"}
	m.ResumeOnRestart = true
	return Context{
		RiskLevel: risk, Mode: "auto", HasMandate: true, AccountAgeDays: 30,
		Current: m,
		Facts: Facts{
			TotalAssets: 100000, Cash: 70000, CashRatio: 0.7, PositionValue: 30000,
			PositionCount: 3, UnrealizedPnLPct: 0.02, Recent30DSells: 6,
			Recent30DTrades: 12, WinRate: 0.6, ProfitFactor: 1.5, Recent30DRealizedPnL: 1200,
			MarketState: "bull", MarketLabel: "偏多",
		},
	}
}

func TestRuleRecommendRespectsConservativeCaps(t *testing.T) {
	ctx := baseCtx(config.RiskModeConservative)
	ctx.Facts.MarketState = "bear"
	ctx.Facts.WinRate = 0.3
	ctx.Facts.ProfitFactor = 0.6
	ctx.Facts.Recent30DRealizedPnL = -800
	ctx.Facts.ConsecutiveLosses = 3
	ctx.Facts.UnrealizedPnLPct = -0.12
	ctx.Facts.PositionValue = 30000

	r := RuleRecommend(ctx)
	if r.Suggested == nil {
		t.Fatal("no suggestion")
	}
	s := r.Suggested
	if s.MaxTotalWeight > 0.60 || s.MaxSingleWeight > 0.15 || s.MaxPositions > 6 || s.MaxDailyTrades > 4 || s.DailyLossLimitPct > 0.02 {
		t.Fatalf("突破稳重模式上限: %+v", s)
	}
	if err := autopilot.Validate(s); err != nil {
		t.Fatalf("建议参数不可用: %v", err)
	}
	if s.MaxSingleWeight > s.MaxTotalWeight {
		t.Fatalf("单票上限超过总仓位: %+v", s)
	}
	if s.MinCash <= ctx.Current.MinCash {
		t.Fatalf("弱市/回撤下应提高最低现金: got %v", s.MinCash)
	}
	if s.ExcludeST != true {
		t.Fatal("必须排除 ST")
	}
	if len(s.Universe) != 2 || s.Universe[0] != "sh600036" {
		t.Fatalf("股票池不应被改动: %+v", s.Universe)
	}
	if !s.ResumeOnRestart {
		t.Fatal("重启恢复开关不应被改动")
	}
	if r.Status != "need_change" || len(r.Changes) == 0 {
		t.Fatalf("应识别出显著变化: %+v", r)
	}
}

func TestRuleRecommendStableWhenAlreadyMatched(t *testing.T) {
	ctx := baseCtx(config.RiskModeBalanced)
	r1 := RuleRecommend(ctx)
	ctx2 := ctx
	ctx2.Current = *r1.Suggested
	r2 := RuleRecommend(ctx2)
	if len(r2.Changes) != 0 || r2.Status != "ok" {
		t.Fatalf("同一事实重复体检不应制造变化: %+v", r2.Changes)
	}
}

func TestParseLLMResponseAppliesCapsAndPreservesUserControls(t *testing.T) {
	ctx := baseCtx(config.RiskModeConservative)
	ctx.Current.StopLossPct = 0.05
	ctx.Current.TakeProfitPct = 0.12
	// 模型尝试突破稳重模式硬帽、修改股票池和重启开关；必须被钳制/保留。
	payload := `{
		"summary":"弱市收紧仓位",
		"needs_change":true,
		"reasons":["行情偏弱","近期回撤"],
		"changes":[{"field":"max_total_weight","reason":"降低总仓位"}],
		"suggested":{"max_total_weight":0.95,"max_single_weight":0.4,"max_positions":9,"max_daily_trades":8,
		"max_order_amount":-5,"max_daily_amount":0,"min_cash":12000,"daily_loss_limit_pct":0.05,
		"stop_loss_pct":0.02,"take_profit_pct":0.3,"cooldown_minutes":80,"interval_minutes":40,
		"universe":["sz000002"],"exclude_st":false,"llm_fallback":"pause","resume_on_restart":false}
	}`
	r := ParseLLMResponse("```json\n"+payload+"\n```", ctx)
	if r.Source != "llm" {
		t.Fatalf("应使用大模型结果: %+v", r)
	}
	s := r.Suggested
	if s.MaxTotalWeight > 0.60 || s.MaxSingleWeight > 0.15 || s.MaxPositions > 6 || s.MaxDailyTrades > 4 || s.DailyLossLimitPct > 0.02 {
		t.Fatalf("未按稳重模式钳制: %+v", s)
	}
	if s.MaxOrderAmount != 0 {
		t.Fatalf("负数金额应清零: %v", s.MaxOrderAmount)
	}
	if len(s.Universe) != 2 || s.Universe[0] != "sh600036" {
		t.Fatalf("股票池应保留当前值: %+v", s.Universe)
	}
	if !s.ExcludeST || !s.ResumeOnRestart {
		t.Fatalf("ST 排除与重启恢复应保留: %+v", s)
	}
	if s.LLMFallback != "pause" {
		t.Fatalf("合法失败策略应被接受: %s", s.LLMFallback)
	}
	if r.Status != "need_change" || len(r.Changes) == 0 {
		t.Fatalf("应产生变化列表: %+v", r)
	}
	if r.Changes[0].Reason == "" {
		t.Fatalf("变化项应带理由: %+v", r.Changes[0])
	}
	if err := autopilot.Validate(s); err != nil {
		t.Fatalf("解析后参数不可用: %v", err)
	}
}

func TestParseLLMResponseFallsBackOnBadJSON(t *testing.T) {
	ctx := baseCtx(config.RiskModeBalanced)
	r := ParseLLMResponse("模型繁忙，未返回结构化内容", ctx)
	if r.Source != "rules_fallback" || r.Suggested == nil {
		t.Fatalf("应回退规则模型: %+v", r)
	}
	if err := autopilot.Validate(r.Suggested); err != nil {
		t.Fatalf("回退参数不可用: %v", err)
	}
	if len(r.Reasons) == 0 || !strings.Contains(r.Reasons[0], "大模型分析不可用") {
		t.Fatalf("应说明回退原因: %+v", r.Reasons)
	}
}

func TestDiffThresholdsIgnoreTinyNoise(t *testing.T) {
	a := *autopilot.DefaultMandate(1)
	b := a
	b.MaxTotalWeight = a.MaxTotalWeight - 0.02 // 2pp < 3pp 阈值
	if ch := Diff(a, b); len(ch) != 0 {
		t.Fatalf("微调不应触发调整提示: %+v", ch)
	}
	b.MaxTotalWeight = a.MaxTotalWeight - 0.05
	ch := Diff(a, b)
	if len(ch) != 1 || ch[0].Field != "max_total_weight" || ch[0].Direction != "down" || ch[0].SuggestedText != "75%" {
		t.Fatalf("显著变化描述不正确: %+v", ch)
	}
	raw, _ := json.Marshal(ch[0])
	if !strings.Contains(string(raw), "max_total_weight") {
		t.Fatalf("变化 JSON 异常: %s", raw)
	}
}

var _ = model.Mandate{}

func TestBuildPromptContainsShortTermPriority(t *testing.T) {
	sys, _ := BuildPrompt(Context{})
	for _, want := range []string{"短期（1–2个交易日）获利", "长期（数周至数月）获利", "不得因长期保守偏好"} {
		if !strings.Contains(sys, want) {
			t.Fatalf("paramai prompt missing %q", want)
		}
	}
}
