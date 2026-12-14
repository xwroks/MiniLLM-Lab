package insight

import (
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/strategy"
)

func sampleInput() Input {
	bars := make([]model.Bar, 0, 80)
	px := 10.0
	for i := 0; i < 80; i++ {
		px += 0.05
		bars = append(bars, model.Bar{Date: time.Now().AddDate(0, 0, -80+i).Format("2006-01-02"),
			Open: px - 0.08, High: px + 0.12, Low: px - 0.12, Close: px, Volume: 1e6})
	}
	return Input{
		Now:      time.Now(),
		Regime:   "bull",
		Strategy: "trend",
		Equity:   100000,
		Cash:     40000,
		Positions: []model.Position{
			{Code: "sh600036", Name: "招商银行", Shares: 1000, AvgCost: 9.5, CurrentPrice: 10.5, ProfitPct: 10.5},
		},
		Holdings: []strategy.Holding{
			{Code: "sh600036", Name: "招商银行", Shares: 1000, Cost: 9.5, Price: 10.5, ProfitR: 1.2, Stop: 9.8, Target: 11.8, DaysHeld: 6, State: "running"},
		},
		Decisions: []model.Decision{
			{Code: "sh600036", Name: "招商银行", Action: "hold", Reason: "趋势未破，MA20 上方运行", Signals: []string{"ma20_up"}},
			{Code: "sz000858", Name: "五粮液", Action: "buy", Shares: 200, Price: 120, Score: 66, Reason: "突破平台且主力净流入"},
		},
		Rejects: []risk.Rejection{{Code: "sz000001", Action: "buy", Reason: "行业集中度超限"}},
		Candidates: []strategy.Candidate{
			{Code: "sh601318", Name: "中国平安", Price: 50, Score: 52, Setup: "pullback", Reason: "回踩 20 日线"},
		},
		Quotes: map[string]model.Stock{"sh600036": {Code: "sh600036", Name: "招商银行", Price: 10.5, ChangePct: 1.2}},
		Bars:   map[string][]model.Bar{"sh600036": bars},
		Breadth: Breadth{Up: 3200, Down: 1500, Flat: 300, LimitUp: 60, LimitDown: 5},
		Liquidity: Liquidity{Amount: 9000e8, PrevAmount: 8500e8, Ratio: 1.06},
		MarketFlow: &FlowView{Main: 120e8, MainRatio: 1.3, Small: -60e8},
		Flows:      map[string]*FlowView{"sh600036": {Main: 2e8, MainRatio: 2.4}},
		Autopilot:  "armed",
	}
}

func TestBuildPulseOpsAndForecast(t *testing.T) {
	in := sampleInput()
	r := Build(in, "sh600036")
	if r.Pulse.Up != 3200 || r.Pulse.Mood <= 50 {
		t.Fatalf("pulse 计算异常: %+v", r.Pulse)
	}
	if len(r.Ops) != 2 {
		t.Fatalf("应解释 1 条持仓 + 1 条计划买入，实际 %d", len(r.Ops))
	}
	var hold OpExplain
	for _, o := range r.Ops {
		if o.Code == "sh600036" {
			hold = o
		}
	}
	if hold.Stop != 9.8 || hold.Reason == "" || hold.NextCondition == "" {
		t.Fatalf("持仓解释缺少止损或原因: %+v", hold)
	}
	if len(r.Watch) != 1 || r.Watch[0].NextCondition == "" {
		t.Fatalf("候选观察解释异常: %+v", r.Watch)
	}
	f := r.Forecast
	if f == nil || f.Up+f.Flat+f.Down != 100 {
		t.Fatalf("概率必须合计 100: %+v", f)
	}
	if f.Up <= f.Down {
		t.Fatalf("上升趋势中上涨概率应高于下跌: %+v", f)
	}
	if f.Support <= 0 || f.Stop <= 0 || len(f.Basis) < 3 {
		t.Fatalf("关键价位或依据缺失: %+v", f)
	}
}

func TestAnswerRuleCoversIntents(t *testing.T) {
	in := sampleInput()
	for _, q := range []string{"为什么持有招商银行", "明天大盘怎么走", "主力在买什么", "系统下一步计划"} {
		if a := AnswerRule(q, in, "sh600036"); len([]rune(a)) < 40 {
			t.Fatalf("问题 %q 的回答过短: %q", q, a)
		}
	}
}