package loop

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func preopenBuyRefTestPlan(codes ...string) *strategy.Plan {
	cs := make([]strategy.Candidate, 0, len(codes))
	for i, code := range codes {
		cs = append(cs, strategy.Candidate{
			Code: code, Name: "候选" + code, Price: 3.38, Stop: 3.13, Target: 3.95, ATR: 0.12,
			Score: 68 - float64(i), RR2: 1.9, EV2: 0.012, Entry: 3.32, EntryLow: 3.25,
			Shares: 300, DayPos: 45, Odds: 1.9, EntryStyle: "pullback", HorizonDays: 2,
		})
	}
	return &strategy.Plan{
		Equity: 100000, Candidates: cs,
		Params: strategy.Config{
			LimitEntry: true, TakeProfitR: 2.5, HorizonDays: 2,
		},
	}
}

func TestPreopenBuyReferenceBuildsReferenceOnlyDecisionWithPrice(t *testing.T) {
	plan := preopenBuyRefTestPlan("sh601619")
	quotes := map[string]model.Stock{"sh601619": {Code: "sh601619", Name: "嘉泽新能", Price: 3.38}}
	review := []model.Decision{{
		Code: "sh601619", Action: "buy", Confidence: 0.62,
		Reason: "新能源板块回暖，回踩买区低吸", Risk: "板块回落", Invalidation: "跌破3.13",
		RefPhase: "盘中回踩", RefCondition: "回踩3.32不破且量能配合",
	}}
	got, rejects := appendPreopenBuyReferences(&model.Account{Cash: 68000}, nil, review, plan, quotes, nil)
	if len(got) != 1 || len(rejects) != 0 {
		t.Fatalf("应生成1条参考买入, got=%+v rejects=%+v", got, rejects)
	}
	d := got[0]
	if d.Action != "buy" || !d.ReferenceOnly {
		t.Fatalf("必须为参考买入: %+v", d)
	}
	if math.Abs(d.Price-3.38) > 1e-9 || math.Abs(d.LimitPrice-3.32) > 1e-9 || d.Shares != 300 {
		t.Fatalf("价格/限价/股数异常: %+v", d)
	}
	if d.Confidence != 0.62 || !strings.Contains(d.Reason, "AI参考买入[量化候选]") || d.RefPhase != "盘中回踩" {
		t.Fatalf("信心/理由/参考条件异常: %+v", d)
	}
	ordered := orderPreopenReferences(got)
	if ordered[0].RefOrder != 1 {
		t.Fatalf("参考任务序号应写入: %+v", ordered[0])
	}
}

func TestPreopenBuyReferenceUsesExpandedCandidateAllowlist(t *testing.T) {
	codes := make([]string, 0, strategy.BriefCandidateLimit+1)
	for i := 0; i < strategy.BriefCandidateLimit+1; i++ {
		codes = append(codes, fmt.Sprintf("sh%06d", 600000+i))
	}
	plan := preopenBuyRefTestPlan(codes...)
	inside, outside := codes[strategy.BriefCandidateLimit-1], codes[strategy.BriefCandidateLimit]
	quotes := map[string]model.Stock{
		inside:  {Code: inside, Price: 3.38},
		outside: {Code: outside, Price: 3.38},
	}
	review := []model.Decision{
		{Code: inside, Action: "buy", Confidence: 0.66, Reason: "在扩展候选范围内"},
		{Code: outside, Action: "buy", Confidence: 0.67, Reason: "超出范围"},
	}
	got, rejects := appendPreopenBuyReferences(&model.Account{}, nil, review, plan, quotes, nil)
	if len(got) != 1 || got[0].Code != inside {
		t.Fatalf("应接受第 %d 只候选并拒绝范围外候选: got=%+v", strategy.BriefCandidateLimit, got)
	}
	if len(rejects) == 0 || rejects[0].Reason != "preopen_ai_buy_not_in_quant_candidates" {
		t.Fatalf("范围外候选应记录拒绝原因: %+v", rejects)
	}
}

func TestPreopenBuyReferenceGuards(t *testing.T) {
	quotes := map[string]model.Stock{
		"sh601619": {Code: "sh601619", Name: "嘉泽新能", Price: 3.38},
		"sh600801": {Code: "sh600801", Name: "华新建材", Price: 29.44},
		"sz000001": {Code: "sz000001", Name: "平安银行", Price: 12.32},
	}
	t.Run("最多保留信心最高的2只", func(t *testing.T) {
		plan := preopenBuyRefTestPlan("sh601619", "sh600801", "sz000001")
		review := []model.Decision{
			{Code: "sh601619", Action: "buy", Confidence: 0.71, Reason: "A"},
			{Code: "sh600801", Action: "buy", Confidence: 0.68, Reason: "B"},
			{Code: "sz000001", Action: "buy", Confidence: 0.65, Reason: "C"},
		}
		got, rejects := appendPreopenBuyReferences(&model.Account{}, nil, review, plan, quotes, nil)
		if len(got) != 2 || got[0].Code != "sh601619" || got[1].Code != "sh600801" {
			t.Fatalf("应按信心取前2只, got=%+v", got)
		}
		found := false
		for _, r := range rejects {
			if r.Code == "sz000001" && r.Reason == "preopen_ai_buy_over_cap=2" {
				found = true
			}
		}
		if !found {
			t.Fatalf("超上限应记录拒绝原因: %+v", rejects)
		}
	})
	t.Run("不在量化候选列表不新增", func(t *testing.T) {
		plan := preopenBuyRefTestPlan("sh601619")
		review := []model.Decision{{Code: "sh600801", Action: "buy", Confidence: 0.75, Reason: "B"}}
		got, rejects := appendPreopenBuyReferences(&model.Account{}, nil, review, plan, quotes, nil)
		if len(got) != 0 || len(rejects) != 1 || rejects[0].Reason != "preopen_ai_buy_not_in_quant_candidates" {
			t.Fatalf("候选外买入应拒绝, got=%+v rejects=%+v", got, rejects)
		}
	})
	t.Run("信心低于0.60不新增", func(t *testing.T) {
		plan := preopenBuyRefTestPlan("sh601619")
		review := []model.Decision{{Code: "sh601619", Action: "buy", Confidence: 0.55, Reason: "A"}}
		got, rejects := appendPreopenBuyReferences(&model.Account{}, nil, review, plan, quotes, nil)
		if len(got) != 0 || len(rejects) != 1 || rejects[0].Reason != "preopen_ai_buy_low_confidence<0.60" {
			t.Fatalf("低信心应拒绝, got=%+v rejects=%+v", got, rejects)
		}
	})
	t.Run("草案已有买入不追加", func(t *testing.T) {
		plan := preopenBuyRefTestPlan("sh601619")
		base := []model.Decision{{Code: "sz000001", Action: "buy", Shares: 100, Price: 12.32}}
		review := []model.Decision{{Code: "sh601619", Action: "buy", Confidence: 0.75, Reason: "A"}}
		got, _ := appendPreopenBuyReferences(&model.Account{}, base, review, plan, quotes, nil)
		if len(got) != 1 || got[0].Code != "sz000001" {
			t.Fatalf("草案已有买入时不得追加: %+v", got)
		}
	})
	t.Run("已持仓不新增", func(t *testing.T) {
		plan := preopenBuyRefTestPlan("sh601619")
		acct := &model.Account{Positions: []model.Position{{Code: "sh601619", Shares: 100}}}
		review := []model.Decision{{Code: "sh601619", Action: "buy", Confidence: 0.75, Reason: "A"}}
		got, rejects := appendPreopenBuyReferences(acct, nil, review, plan, quotes, nil)
		if len(got) != 0 || len(rejects) != 1 || rejects[0].Reason != "preopen_ai_buy_already_held" {
			t.Fatalf("已持仓应拒绝, got=%+v rejects=%+v", got, rejects)
		}
	})
}
