package loop

import (
	"math"
	"strings"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func aiProposalTestPlan() *strategy.Plan {
	return &strategy.Plan{
		Equity: 100000, Exposure: 0.5,
		Params: strategy.Config{
			EnableT1Rotation:      true,
			SatelliteMaxWeight:    0.05,
			SatelliteMaxPositions: 2,
			SatelliteMinTicket:    1000,
			SatelliteMinScore:     45,
			SatelliteMinRR2:       1.5,
			SatelliteMinEV2Pct:    0.001,
			MaxPortfolioHeat:      0.10,
			MinCashPct:            0.08,
			LimitEntry:            true,
			HorizonDays:           2,
			TakeProfitR:           2.0,
			MaxDayPos:             0.95,
			MinOdds:               1.2,
		},
		Candidates: []strategy.Candidate{{
			Code: "sz002197", Name: "证通电子", Price: 10, Stop: 9.5, Target: 11, ATR: 0.3,
			Score: 46, RR2: 3.2, EV2: 0.0015, Entry: 9.85, EntryLow: 9.75,
			DayPos: 81, Odds: 3.2, EntryStyle: "pullback", Upside2Pct: 39,
		}},
	}
}

func TestAIBuyProposalBuildsSatelliteSizedLimitDecision(t *testing.T) {
	acct := &model.Account{Cash: 100000}
	plan := aiProposalTestPlan()
	review := []model.Decision{{
		Code: "sz002197", Action: "buy", Confidence: 0.70,
		Reason: "板块回暖且分时放量站上均价，低吸赔率可接受", Risk: "跌破止损", Invalidation: "跌破9.5",
		LLMReason: "板块回暖 | 风险:跌破止损 | 失效:跌破9.5",
	}}
	quotes := map[string]model.Stock{"sz002197": {Code: "sz002197", Name: "证通电子", Price: 10}}
	proposals, _ := appendAIBuyProposals(acct, nil, nil, review, plan, quotes, nil)
	if len(proposals) != 1 {
		t.Fatalf("应生成 1 条 AI 买入提案, got %d", len(proposals))
	}
	d := proposals[0]
	if d.Action != "buy" || d.Shares != 200 {
		t.Fatalf("应按卫星单只2.5%%上限计算 200 股, got action=%s shares=%d", d.Action, d.Shares)
	}
	if !d.LLMOverride || d.OrderType != "limit" || math.Abs(d.LimitPrice-9.85) > 1e-9 {
		t.Fatalf("应带 AI 标记与低吸限价 9.85, got override=%v type=%s limit=%.2f", d.LLMOverride, d.OrderType, d.LimitPrice)
	}
	if math.Abs(d.Stop-9.5) > 1e-9 || d.Target <= d.Price || d.Confidence != 0.70 {
		t.Fatalf("止损/目标/信心异常: %+v", d)
	}
	if !strings.Contains(d.Reason, "AI自主提案[观察候选]") || d.HorizonDays != 2 {
		t.Fatalf("理由或持有期标记异常: %+v", d)
	}
}

func TestAIBuyProposalAllowsOneLotWhenSingleWeightUnderOneLot(t *testing.T) {
	acct := &model.Account{Cash: 100000}
	plan := aiProposalTestPlan()
	plan.Candidates = []strategy.Candidate{{
		Code: "sz002352", Name: "顺丰控股", Price: 34.50, Stop: 32.90, Target: 38.0, ATR: 0.8,
		Score: 70, RR2: 3.78, EV2: 0.0062, Entry: 34.36, EntryLow: 34.14,
		DayPos: 16, Odds: 3.78, EntryStyle: "pullback", Upside2Pct: 12,
	}}
	review := []model.Decision{{Code: "sz002352", Action: "buy", Confidence: 0.67, Reason: "评分最高且缩量回踩MA5"}}
	quotes := map[string]model.Stock{"sz002352": {Code: "sz002352", Name: "顺丰控股", Price: 34.50}}
	got, rejects := appendAIBuyProposals(acct, nil, nil, review, plan, quotes, nil)
	if len(got) != 1 {
		t.Fatalf("高价股应按 1 手兜底生成提案, rejects=%+v", rejects)
	}
	if got[0].Shares != 100 || got[0].Price*float64(got[0].Shares) > 100000*0.05+0.001 {
		t.Fatalf("应 100 股且不超过卫星仓5%%总上限: %+v", got[0])
	}
	if got[0].OrderType != "limit" || math.Abs(got[0].LimitPrice-34.36) > 1e-9 {
		t.Fatalf("应使用观察候选买区限价 34.36: %+v", got[0])
	}
}

func TestAIBuyProposalGuards(t *testing.T) {
	quotes := map[string]model.Stock{"sz002197": {Code: "sz002197", Name: "证通电子", Price: 10}}
	review := []model.Decision{{Code: "sz002197", Action: "buy", Confidence: 0.72, Reason: "催化明确"}}

	t.Run("有核心持仓不提案", func(t *testing.T) {
		acct := &model.Account{Cash: 90000, Positions: []model.Position{{Code: "sh600000", Shares: 100, Line: "core"}}}
		if got, _ := appendAIBuyProposals(acct, nil, nil, review, aiProposalTestPlan(), quotes, nil); len(got) != 0 {
			t.Fatalf("有核心持仓时不得启用观察候选提案, got %+v", got)
		}
	})
	t.Run("仅卫星持仓且名额未满可再提案", func(t *testing.T) {
		acct := &model.Account{Cash: 90000, Positions: []model.Position{{Code: "sh600000", Shares: 100, MarketValue: 2000, Line: "satellite"}}}
		if got, rejects := appendAIBuyProposals(acct, nil, nil, review, aiProposalTestPlan(), quotes, nil); len(got) != 1 {
			t.Fatalf("仅1只卫星持仓且名额未满应允许再提案, got=%+v rejects=%+v", got, rejects)
		}
	})
	t.Run("卫星名额已满不提案", func(t *testing.T) {
		acct := &model.Account{Cash: 90000, Positions: []model.Position{
			{Code: "sh600000", Shares: 100, MarketValue: 2000, Line: "satellite"},
			{Code: "sh600001", Shares: 100, MarketValue: 2000, Line: "satellite"},
		}}
		if got, _ := appendAIBuyProposals(acct, nil, nil, review, aiProposalTestPlan(), quotes, nil); len(got) != 0 {
			t.Fatalf("卫星名额已满不得再提案, got %+v", got)
		}
	})
	t.Run("草案已有买入不提案", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		draft := []model.Decision{{Code: "sh600000", Action: "buy"}}
		if got, _ := appendAIBuyProposals(acct, draft, draft, review, aiProposalTestPlan(), quotes, nil); len(got) != 0 {
			t.Fatalf("草案已有买入时不得叠加观察候选提案, got %+v", got)
		}
	})
	t.Run("已进入草案动作的代码不算观察候选", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		draft := []model.Decision{{Code: "sz002197", Action: "sell"}}
		if got, _ := appendAIBuyProposals(acct, draft, draft, review, aiProposalTestPlan(), quotes, nil); len(got) != 0 {
			t.Fatalf("草案动作代码不得被观察候选提案覆盖, got %+v", got)
		}
	})
	t.Run("低信心拒绝", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		low := []model.Decision{{Code: "sz002197", Action: "buy", Confidence: 0.60, Reason: "试试"}}
		got, rejects := appendAIBuyProposals(acct, nil, nil, low, aiProposalTestPlan(), quotes, nil)
		if len(got) != 0 || len(rejects) == 0 || !strings.Contains(rejects[0].Reason, "ai_buy_low_confidence") {
			t.Fatalf("低信心应被拒, got=%+v rejects=%+v", got, rejects)
		}
	})
	t.Run("否决措辞拒绝", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		bad := []model.Decision{{Code: "sz002197", Action: "buy", Confidence: 0.8, Reason: "不建议买入，观望"}}
		if got, _ := appendAIBuyProposals(acct, nil, nil, bad, aiProposalTestPlan(), quotes, nil); len(got) != 0 {
			t.Fatalf("文字否决应被拦, got %+v", got)
		}
	})
	t.Run("单轮最多一只", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		plan := aiProposalTestPlan()
		plan.Candidates = append(plan.Candidates, strategy.Candidate{
			Code: "sz002198", Name: "测试二", Price: 10, Stop: 9.5, Target: 11, ATR: 0.3,
			Score: 47, RR2: 3.0, EV2: 0.0015, Entry: 9.9, DayPos: 50, Odds: 3.0,
		})
		two := []model.Decision{
			{Code: "sz002197", Action: "buy", Confidence: 0.70, Reason: "催化一"},
			{Code: "sz002198", Action: "buy", Confidence: 0.78, Reason: "催化二"},
		}
		qs := map[string]model.Stock{
			"sz002197": {Code: "sz002197", Price: 10}, "sz002198": {Code: "sz002198", Price: 10},
		}
		got, rejects := appendAIBuyProposals(acct, nil, nil, two, plan, qs, nil)
		if len(got) != 1 || got[0].Code != "sz002198" {
			t.Fatalf("应只取信心最高一只 sz002198, got %+v", got)
		}
		hasCap := false
		for _, r := range rejects {
			if strings.Contains(r.Reason, "ai_buy_over_cap") {
				hasCap = true
			}
		}
		if !hasCap {
			t.Fatalf("超限提案应记录 ai_buy_over_cap, rejects=%+v", rejects)
		}
	})
	t.Run("观察候选之外代码不提案", func(t *testing.T) {
		acct := &model.Account{Cash: 100000}
		other := []model.Decision{{Code: "sh600519", Action: "buy", Confidence: 0.9, Reason: "白酒"}}
		if got, _ := appendAIBuyProposals(acct, nil, nil, other, aiProposalTestPlan(), quotes, nil); len(got) != 0 {
			t.Fatalf("观察候选外代码不得提案, got %+v", got)
		}
	})
}
