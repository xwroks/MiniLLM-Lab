package risk

import (
	"strings"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/model"
)

func gate() *Gate {
	g := New(config.GameConfig{MinPositions: 5, MaxPositions: 10, MaxSingleWeight: 0.25, EnforceMinPositions: true})
	return g
}

func TestRejectOddLot(t *testing.T) {
	g := gate()
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 150}, nil)
	if msg != "" || n != 100 {
		t.Fatalf("odd lot should normalize to 100, got n=%d msg=%s", n, msg)
	}
}

func TestSellBelowMinPositionsAllowsPartialRejectFull(t *testing.T) {
	g := gate()
	pos := []model.Position{}
	for i := 0; i < 5; i++ {
		pos = append(pos, model.Position{Code: "sh60000" + string(rune('0'+i)), Shares: 200, AvgCost: 10, CurrentPrice: 10})
	}
	acct := &model.Account{Cash: 0, Positions: pos}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 100}, nil); msg != "" || n != 100 {
		t.Fatalf("partial reduce should pass, got n=%d msg=%s", n, msg)
	}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 200}, nil); msg == "" {
		t.Fatal("full liquidation below min positions should be rejected")
	}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 200, Reason: "策略止损"}, nil); msg != "" || n != 200 {
		t.Fatalf("stop-loss full exit should pass, got n=%d msg=%s", n, msg)
	}
}

// 动能衰竭（策略原因文本不含“止损/止盈/时间/破位/退出”）同样是策略整仓退出，
// 持仓≤下限时不得被持仓下限误拦。
func TestMomentumExhaustionFullExitAllowedBelowMinPositions(t *testing.T) {
	g := gate()
	pos := []model.Position{}
	for i := 0; i < 5; i++ {
		pos = append(pos, model.Position{Code: "sh60000" + string(rune('0'+i)), Shares: 200, AvgCost: 10, CurrentPrice: 10})
	}
	acct := &model.Account{Cash: 0, Positions: pos}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	d := model.Decision{Code: "sh600000", Action: "sell", Shares: 200, Reason: "动能衰竭：持有3日仍亏损且跌破MA10，短线逻辑失效"}
	if n, msg := g.Check(acct, q, d, nil); msg != "" || n != 200 {
		t.Fatalf("momentum exhaustion full exit should pass below min positions, got n=%d msg=%s", n, msg)
	}
}

// 下限拒绝文案必须列全豁免项（止损/止盈/时间/趋势/破位/动能/AI复核退出），
// 与 gate.go 的豁免关键词保持一致，避免运营/用户看到“止损/止盈/清仓除外”的旧文案。
func TestMinPositionsRejectMessageListsAllExemptions(t *testing.T) {
	g := gate()
	pos := []model.Position{}
	for i := 0; i < 5; i++ {
		pos = append(pos, model.Position{Code: "sh60000" + string(rune('0'+i)), Shares: 200, AvgCost: 10, CurrentPrice: 10})
	}
	acct := &model.Account{Cash: 0, Positions: pos}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 200, Reason: "普通调仓：按计划降低集中度"}, nil)
	if n != 0 || !strings.Contains(msg, "持仓不得低于下限5只") {
		t.Fatalf("普通整仓卖出应被下限拦截，got n=%d msg=%q", n, msg)
	}
	for _, want := range []string{"策略止损", "止盈", "时间止损", "趋势破位", "动能衰竭", "AI复核退出", "部分减仓不受限"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("下限拒绝文案缺少豁免项 %q: %q", want, msg)
		}
	}
}

// 策略退出与 AI 复核退出均因“退出/止损/止盈/时间/破位/动能”豁免词放行；普通整仓卖出仍受限。
func TestMinPositionsExitExemptionKeywordsStayConsistent(t *testing.T) {
	g := gate()
	pos := []model.Position{}
	for i := 0; i < 5; i++ {
		pos = append(pos, model.Position{Code: "sh60000" + string(rune('0'+i)), Shares: 200, AvgCost: 10, CurrentPrice: 10})
	}
	acct := &model.Account{Cash: 0, Positions: pos}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	for _, reason := range []string{
		"策略止损：现价跌破止损",
		"分批止盈①：达到1.0R，卖出100股",
		"时间止损：持有10日仅-0.5R",
		"趋势破位：价格与MA20均跌破MA60",
		"动能衰竭：持有3日仍亏损且跌破MA10",
		"AI复核退出：草案持有但认为风险偏高",
	} {
		if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 200, Reason: reason}, nil); msg != "" || n != 200 {
			t.Fatalf("退出理由 %q 应豁免下限，got n=%d msg=%q", reason, n, msg)
		}
	}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 200, Reason: "普通整仓卖出"}, nil); msg == "" {
		t.Fatal("无豁免词的整仓卖出在持仓≤下限时应被拒绝")
	}
	// 部分减仓始终不受下限约束（含无豁免词）。
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "sell", Shares: 100, Reason: "普通减仓"}, nil); msg != "" || n != 100 {
		t.Fatalf("部分减仓不应受下限约束，got n=%d msg=%q", n, msg)
	}
}

func TestMaxSingleWeight(t *testing.T) {
	g := gate()
	acct := &model.Account{Cash: 100000}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	_, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 5000}, nil)
	if msg == "" {
		t.Fatal("single-name weight cap should reject")
	}
}

func TestMaxPositionsOnlyBlocksNewCode(t *testing.T) {
	g := New(config.GameConfig{MinPositions: 1, MaxPositions: 2, MaxSingleWeight: 1})
	acct := &model.Account{Cash: 100000, Positions: []model.Position{
		{Code: "sh600000", Shares: 100, AvgCost: 10, CurrentPrice: 10},
		{Code: "sh600001", Shares: 100, AvgCost: 10, CurrentPrice: 10},
	}}
	q := map[string]model.Stock{
		"sh600000": {Code: "sh600000", Price: 10},
		"sh600002": {Code: "sh600002", Price: 10},
	}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sh600002", Action: "buy", Shares: 100}, nil); msg == "" {
		t.Fatal("满仓后买入新股票应被拒绝")
	}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); msg != "" || n != 100 {
		t.Fatalf("已有持仓加仓不应被持仓数量上限拒绝: n=%d msg=%s", n, msg)
	}
}

func TestFilterPlanBypassesTodayT1(t *testing.T) {
	g := gate()
	pos := []model.Position{}
	for i := 0; i < 6; i++ {
		pos = append(pos, model.Position{
			Code: "sh60000" + string(rune('0'+i)), Shares: 200, AvgCost: 10, CurrentPrice: 10,
		})
	}
	acct := &model.Account{Cash: 0, Positions: pos}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Price: 10}}
	d := model.Decision{Code: "sh600000", Action: "sell", Shares: 100}

	if passed, rejected := g.Filter(acct, q, []model.Decision{d}, map[string]bool{"sh600000": true}); len(passed) != 0 || len(rejected) == 0 {
		t.Fatalf("normal filter should reject today-bought sell: passed=%d rejected=%d", len(passed), len(rejected))
	}
	if passed, rejected := g.FilterPlan(acct, q, []model.Decision{d}); len(passed) != 1 || len(rejected) != 0 {
		t.Fatalf("plan filter should allow next-session sell: passed=%d rejected=%d", len(passed), len(rejected))
	}
}

func TestFilterUsesSellProceedsForBuy(t *testing.T) {
	g := New(config.GameConfig{MinPositions: 1, MaxPositions: 10, MaxSingleWeight: 1})
	acct := &model.Account{
		Cash: 12064,
		Positions: []model.Position{
			{Code: "sh600036", Name: "招商银行", Shares: 600, AvgCost: 42.20, CurrentPrice: 42.18, MarketValue: 25308},
			{Code: "sh600900", Name: "长江电力", Shares: 3000, AvgCost: 30.91, CurrentPrice: 31.15, MarketValue: 93450},
		},
	}
	q := map[string]model.Stock{
		"sh600036": {Code: "sh600036", Price: 42.18},
		"sh600900": {Code: "sh600900", Price: 31.15},
	}
	in := []model.Decision{
		{Code: "sh600036", Action: "sell", Shares: 600},
		{Code: "sh600900", Action: "buy", Shares: 400},
	}
	for name, filter := range map[string]func(*model.Account, map[string]model.Stock, []model.Decision, map[string]bool) ([]model.Decision, []Rejection){
		"execute": g.Filter,
		"plan": func(a *model.Account, qs map[string]model.Stock, ds []model.Decision, _ map[string]bool) ([]model.Decision, []Rejection) {
			return g.FilterPlan(a, qs, ds)
		},
	} {
		passed, rejected := filter(acct, q, in, nil)
		if len(rejected) != 0 {
			t.Fatalf("%s: unexpected rejects: %+v", name, rejected)
		}
		var buy *model.Decision
		for i := range passed {
			if passed[i].Code == "sh600900" {
				buy = &passed[i]
			}
		}
		if buy == nil || buy.Shares != 400 {
			t.Fatalf("%s: buy should use sell proceeds and keep 400 shares, got %+v", name, buy)
		}
	}
}

func TestEligibilityGateBlocksBuyAndAllowsSellOnly(t *testing.T) {
	g := New(config.GameConfig{MinPositions: 1, MaxPositions: 10, MaxSingleWeight: 1})
	g.SetEligibilityScope(&eligibility.Scope{
		Boards:   map[eligibility.Board]bool{eligibility.BoardMain: true},
		SellOnly: map[string]bool{"sz300750": true},
	})
	acct := &model.Account{
		Cash: 100000,
		Positions: []model.Position{
			{Code: "sz300750", Name: "宁德时代", Shares: 100, AvgCost: 10, CurrentPrice: 10},
		},
	}
	q := map[string]model.Stock{
		"sz300750": {Code: "sz300750", Name: "宁德时代", Price: 10},
		"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10},
	}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sz300750", Action: "buy", Shares: 100}, nil); msg == "" {
		t.Fatal("GEM buy should be blocked by eligibility")
	}
	if _, msg := g.Check(acct, q, model.Decision{Code: "sz300750", Action: "sell", Shares: 100}, nil); msg != "" {
		t.Fatal("sell-only holding should be allowed to sell")
	}
	if n, msg := g.Check(acct, q, model.Decision{Code: "sh600000", Action: "buy", Shares: 100}, nil); msg != "" || n != 100 {
		t.Fatalf("main buy should pass: n=%d msg=%s", n, msg)
	}
}
