package strategy

import (
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestSectorStrengthMapAveragesRet20(t *testing.T) {
	strong := uptrend(60, 10, 0.15)
	flat := uptrend(60, 10, 0.01)
	quotes := map[string]model.Stock{
		"sh600001": {Code: "sh600001", Price: strong[len(strong)-1].Close},
		"sh600002": {Code: "sh600002", Price: flat[len(flat)-1].Close},
	}
	bars := map[string][]model.Bar{"sh600001": strong, "sh600002": flat}
	sectorOf := func(code string) string { return "测试行业" }
	m := sectorStrengthMap(quotes, bars, sectorOf, time.Now())
	if m["测试行业"] <= 0 {
		t.Fatalf("expected positive sector strength, got %+v", m)
	}
}

func TestIsTacticalSetup(t *testing.T) {
	if !isTacticalSetup("放量突破", Metrics{}) {
		t.Fatal("放量突破 must be tactical")
	}
	if !isTacticalSetup("趋势回踩", Metrics{VolRatio: 1.6, Ret5: 0.03}) {
		t.Fatal("high volume + momentum must be tactical")
	}
	if isTacticalSetup("趋势回踩", Metrics{VolRatio: 1.1, Ret5: 0.01}) {
		t.Fatal("plain pullback should stay core")
	}
}

func TestTacticalPositionCap(t *testing.T) {
	quotes, bars, idx := smartEntryFixture()
	// 第二只同构标的
	last := bars["sh600000"][len(bars["sh600000"])-1]
	quotes["sh600001"] = model.Stock{
		Code: "sh600001", Name: "测试股2", Price: last.Close, PrevClose: bars["sh600000"][len(bars["sh600000"])-2].Close,
		High: last.High, Low: last.Low, Amount: 2e9, Volume: 200_000_000, LimitUp: last.Close * 1.1,
	}
	bars["sh600001"] = bars["sh600000"]
	cfg := DefaultConfig()
	cfg.EnableTactical = true
	cfg.TacticalMaxPositions = 1
	cfg.MaxPositions = 2
	cfg.MaxSectorCount = 5
	cfg.MaxSectorWeight = 1
	cfg.MinScore = 0
	plan := Analyze(&model.Account{Cash: 2_000_000}, quotes, bars, idx, map[string]string{"sh600000": "银行", "sh600001": "银行"}, cfg)
	tactical := 0
	for _, a := range plan.Actions {
		if a.Side == "buy" && a.Line == "tactical" {
			tactical++
		}
	}
	if tactical > 1 {
		t.Fatalf("tactical positions exceeded cap: %d actions=%+v", tactical, plan.Actions)
	}
}

func TestNewsSentimentAdjustsCandidateScore(t *testing.T) {
	quotes, bars, idx := smartEntryFixture()
	acct := &model.Account{Cash: 1_000_000}
	cfg := swingPlugin{}.Apply(DefaultConfig())
	base := Analyze(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg)
	if len(base.Candidates) == 0 {
		t.Fatal("expected base candidate")
	}
	baseScore := base.Candidates[0].Score
	up := AnalyzeSignalsAt(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg,
		&Signals{NewsSentiment: map[string]float64{"sh600000": 0.8}}, time.Now())
	down := AnalyzeSignalsAt(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg,
		&Signals{NewsSentiment: map[string]float64{"sh600000": -0.8}}, time.Now())
	if up.Candidates[0].Score <= baseScore || down.Candidates[0].Score >= baseScore {
		t.Fatalf("news sentiment not applied: base=%.2f up=%.2f down=%.2f", baseScore, up.Candidates[0].Score, down.Candidates[0].Score)
	}
	if !strings.Contains(up.Candidates[0].Reason, "利好") || !strings.Contains(down.Candidates[0].Reason, "利空") {
		t.Fatalf("reason missing news label: %q / %q", up.Candidates[0].Reason, down.Candidates[0].Reason)
	}
}

func TestMoneyFlowRatioAdjustsCandidateScore(t *testing.T) {
	quotes, bars, idx := smartEntryFixture()
	acct := &model.Account{Cash: 1_000_000}
	cfg := swingPlugin{}.Apply(DefaultConfig())
	base := Analyze(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg)
	baseScore := base.Candidates[0].Score
	in := AnalyzeSignalsAt(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg,
		&Signals{MoneyFlowRatio: map[string]float64{"sh600000": 4.0}}, time.Now())
	out := AnalyzeSignalsAt(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg,
		&Signals{MoneyFlowRatio: map[string]float64{"sh600000": -4.0}}, time.Now())
	if in.Candidates[0].Score <= baseScore || out.Candidates[0].Score >= baseScore {
		t.Fatalf("money flow not applied: base=%.2f in=%.2f out=%.2f", baseScore, in.Candidates[0].Score, out.Candidates[0].Score)
	}
	if !strings.Contains(in.Candidates[0].Reason, "资金流") || in.Candidates[0].FlowRatio != 4 {
		t.Fatalf("flow reason/field missing: %+v", in.Candidates[0])
	}
}

func TestLongScoreFactorAdjustsCandidateScore(t *testing.T) {
	quotes, bars, idx := smartEntryFixture()
	acct := &model.Account{Cash: 1_000_000}
	cfg := swingPlugin{}.Apply(DefaultConfig())
	base := Analyze(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg)
	up := AnalyzeSignalsAt(acct, quotes, bars, idx, map[string]string{"sh600000": "银行"}, cfg,
		&Signals{LongScore: map[string]float64{"sh600000": 85}}, time.Now())
	if up.Candidates[0].Score <= base.Candidates[0].Score || up.Candidates[0].LongScore != 85 {
		t.Fatalf("long score not applied: base=%.2f up=%.2f cand=%+v", base.Candidates[0].Score, up.Candidates[0].Score, up.Candidates[0])
	}
}

func TestHoldingPlanPyramidAddOnce(t *testing.T) {
	cfg := DefaultConfig()
	pos := &model.Position{Code: "sh600000", Name: "测试股", Shares: 1000, AvgCost: 10.0, BuyDate: time.Now().Format("2006-01-02")}
	q := model.Stock{Code: "sh600000", Name: "测试股", Price: 10.35, High: 10.4, Low: 10.1}
	m := Metrics{ATR: 0.2, MA20: 10.1, MA60: 9.6}
	_, act := holdingPlan(pos, q, m, cfg, time.Now())
	if act == nil || act.Kind != "add" || act.Side != "buy" || act.Shares != 400 {
		t.Fatalf("expected pyramid add 400 shares, got %+v", act)
	}
	pos.AddCount = 1
	_, act = holdingPlan(pos, q, m, cfg, time.Now())
	if act != nil && act.Kind == "add" {
		t.Fatalf("add must only fire once per holding cycle: %+v", act)
	}
}

func TestHoldingPlanWeakReduceOnce(t *testing.T) {
	cfg := DefaultConfig()
	pos := &model.Position{Code: "sh600000", Shares: 1000, AvgCost: 10.0, AddCount: 1, BuyDate: time.Now().Format("2006-01-02")}
	q := model.Stock{Code: "sh600000", Price: 10.25, High: 10.35, Low: 10.15}
	m := Metrics{ATR: 0.2, MA10: 10.5, MA20: 10.2, MA60: 9.8}
	_, act := holdingPlan(pos, q, m, cfg, time.Now())
	if act == nil || act.Kind != "reduce" || act.Side != "sell" || act.Shares != 500 {
		t.Fatalf("expected weak-trend reduce 500 shares, got %+v", act)
	}
	pos.ReduceCount = 1
	_, act = holdingPlan(pos, q, m, cfg, time.Now())
	if act != nil && act.Kind == "reduce" {
		t.Fatalf("reduce must only fire once per holding cycle: %+v", act)
	}
}
