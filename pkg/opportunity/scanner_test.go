package opportunity

import (
	"testing"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/marketboard"
)

func testStock(code, name string) marketboard.Stock {
	return marketboard.Stock{
		Code: code, Code6: code[2:], Name: name, Board: "主板", Market: "SH",
		Price: 10, Pct: 1.2, Change: 0.12, Amount: 1.2e9, FloatCap: 8e9,
		Turnover: 3.2, PE: 18, PB: 2.1, VolumeRatio: 1.5, Pct60: 12,
		MainInflowRatio: 3.2, ConfidenceScore: 82, LongScore: 76, RiskScore: 18,
		SpeculationScore: 35, Industry: "食品饮料",
	}
}

func TestScanFullMarketFiltersAndRanks(t *testing.T) {
	snap := &marketboard.Snapshot{
		AsOf: time.Now(), Source: "test",
		Stocks: []marketboard.Stock{
			testStock("sh600519", "贵州茅台"),
			testStock("sz300750", "宁德时代"),
			testStock("sh600000", "ST测试"),
			testStock("sh600001", "停牌测试"),
			testStock("sh600002", "低成交"),
			testStock("sh600003", "涨停测试"),
		},
	}
	snap.Stocks[2].IsST = true
	snap.Stocks[3].IsHalt = true
	snap.Stocks[4].Amount = 1e6
	snap.Stocks[5].LimitUp = true

	scope := &eligibility.Scope{Boards: map[eligibility.Board]bool{
		eligibility.BoardMain: true,
	}}
	res := Scan(snap, scope, 30)
	if res.Universe != 6 {
		t.Fatalf("universe=%d", res.Universe)
	}
	if res.Eligible != 1 {
		t.Fatalf("eligible=%d, want 1", res.Eligible)
	}
	if len(res.Candidates) != 1 || res.Candidates[0].Code != "sh600519" {
		t.Fatalf("candidates=%+v", res.Candidates)
	}
	if len(res.Picks) != 1 || res.Picks[0].Category != CategoryCore {
		t.Fatalf("picks=%+v", res.Picks)
	}
	// 候选不能来自固定自选池：这里的数据是全新代码，仍应进入机会池。
	if res.Candidates[0].Score <= 0 {
		t.Fatalf("score=%v", res.Candidates[0].Score)
	}
}

func TestScanCandidateAndPickLimits(t *testing.T) {
	stocks := make([]marketboard.Stock, 0, 70)
	for i := 0; i < 70; i++ {
		s := testStock("sh6005", "测试")
		s.Code = "sh6005" + string(rune('0'+i/10)) + string(rune('0'+i%10))
		s.Code6 = s.Code[2:]
		s.Name = "测试" + s.Code6
		s.Amount = 1e9 + float64(i)*1e6
		stocks = append(stocks, s)
	}
	res := Scan(&marketboard.Snapshot{AsOf: time.Now(), Stocks: stocks}, nil, 60)
	if len(res.Candidates) != 60 {
		t.Fatalf("candidates=%d, want 60", len(res.Candidates))
	}
	if len(res.Picks) != DefaultPicks {
		t.Fatalf("picks=%d, want %d", len(res.Picks), DefaultPicks)
	}
	for i := 1; i < len(res.Candidates); i++ {
		if res.Candidates[i].Score > res.Candidates[i-1].Score {
			t.Fatalf("not sorted at %d", i)
		}
	}
}

func TestApplyLLMOverlaysAndRejectsUnknown(t *testing.T) {
	res := Scan(&marketboard.Snapshot{AsOf: time.Now(), Stocks: []marketboard.Stock{
		testStock("sh600519", "贵州茅台"),
	}}, nil, 30)
	raw := `{"picks":[{"code":"600519","score":91,"category":"core","thesis":"估值与资金共振","risks":"消费恢复不及预期","expected_low":2,"expected_high":5.5,"horizon":"1–3 个月"}]}`
	n, err := ApplyLLM(&res, raw)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if res.Analysis != "llm" || len(res.Picks) != 1 {
		t.Fatalf("analysis=%s picks=%d", res.Analysis, len(res.Picks))
	}
	if res.Picks[0].Source != "llm" || res.Picks[0].Score != 91 {
		t.Fatalf("pick=%+v", res.Picks[0])
	}

	bad := Scan(&marketboard.Snapshot{AsOf: time.Now(), Stocks: []marketboard.Stock{
		testStock("sh600519", "贵州茅台"),
	}}, nil, 30)
	if _, err := ApplyLLM(&bad, `{"picks":[{"code":"sz000001","score":88,"category":"core"}]}`); err == nil {
		t.Fatal("expected unknown-code error")
	}
	if bad.Analysis != "quant" {
		t.Fatalf("analysis=%s", bad.Analysis)
	}
}
