package opportunity

import (
	"testing"
	"time"

	"aiguling/pkg/marketboard"
)

func TestStrongTrendGoldRanksAboveLowGrowthValue(t *testing.T) {
	strong := testStock("sz002139", "强势趋势")
	strong.Pct60 = 72
	strong.Pct = 6.5
	strong.PE = 120
	strong.PB = 8
	strong.VolumeRatio = 2.1
	strong.MainInflowRatio = 6
	strong.Turnover = 9
	strong.ConfidenceScore = 45
	strong.LongScore = 35
	strong.RiskScore = 30
	strong.SpeculationScore = 75
	strong.Industry = "消费电子"

	value := testStock("sh600000", "低估值银行")
	value.Pct60 = 4
	value.Pct = 0.8
	value.PE = 6
	value.PB = 0.7
	value.VolumeRatio = 0.8
	value.MainInflowRatio = 0.5
	value.Turnover = 0.6
	value.ConfidenceScore = 82
	value.LongScore = 85
	value.RiskScore = 10
	value.SpeculationScore = 15
	value.Industry = "银行"

	snap := &marketboard.Snapshot{AsOf: time.Now(), Source: "test", Stocks: []marketboard.Stock{value, strong}}
	res := Scan(snap, nil, 30)
	if len(res.Candidates) < 2 {
		t.Fatalf("candidates=%d", len(res.Candidates))
	}
	var strongItem, valueItem Item
	for _, it := range res.Candidates {
		if it.Code == strong.Code {
			strongItem = it
		}
		if it.Code == value.Code {
			valueItem = it
		}
	}
	if strongItem.Code == "" || valueItem.Code == "" {
		t.Fatalf("missing candidate: strong=%v value=%v", strongItem.Code, valueItem.Code)
	}
	if strongItem.Category != CategoryGrowth {
		t.Fatalf("strong trend category=%s, want growth", strongItem.Category)
	}
	if strongItem.growthScore <= valueItem.growthScore {
		t.Fatalf("strong trend growth score %.1f <= value growth score %.1f", strongItem.growthScore, valueItem.growthScore)
	}
}

func TestCandidateUniverseCodesCoversAllBoards(t *testing.T) {
	main := testStock("sh600519", "主板")
	main.Pct60 = 90 // 旧短线粗筛会排除，但决策池不应排除强势股
	gem := testStock("sz300750", "创业板")
	star := testStock("sh688001", "科创板")
	st := testStock("sh600000", "ST测试")
	st.IsST = true
	halt := testStock("sh600001", "停牌")
	halt.IsHalt = true
	snap := &marketboard.Snapshot{AsOf: time.Now(), Stocks: []marketboard.Stock{main, gem, star, st, halt}}
	codes := CandidateUniverseCodes(snap, 0)
	if len(codes) != 3 {
		t.Fatalf("universe codes=%v, want 3 tradable stocks", codes)
	}
	seen := map[string]bool{}
	for _, c := range codes {
		seen[c] = true
	}
	if !seen[main.Code] || !seen[gem.Code] || !seen[star.Code] {
		t.Fatalf("universe missing board: %v", codes)
	}
}
