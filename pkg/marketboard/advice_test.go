package marketboard

import (
	"strings"
	"testing"
)

func TestBuildAdviceForHighValuationOutflowStock(t *testing.T) {
	detail := StockDetail{
		Stock: Stock{
			Code: "sz003040", Name: "楚天龙", Price: 11.52, Pct: -9.93,
			PE: 576, PB: 4, Turnover: 12.4, Amplitude: 8.7, FloatCap: 5.263e9,
			RiskScore: 15, ConfidenceScore: 15, SpeculationScore: 65, LongScore: 30,
			RiskTags: []string{"PE>150"},
			Amount:   6.68e8,
			Flow:     &FundFlow{Main: -65438000, MainRatio: -9.8, Amount: 6.68e8},
		},
		Tradeable: true,
	}
	a := BuildAdvice(detail)
	if a == nil {
		t.Fatal("应生成投资建议")
	}
	if a.Level != "avoid" || a.Label != "回避" || a.Tone != "danger" {
		t.Fatalf("高估值+主力流出应回避，got level=%s label=%s tone=%s", a.Level, a.Label, a.Tone)
	}
	if !strings.Contains(strings.Join(a.Reasons, " "), "主力资金净流出") {
		t.Fatalf("建议理由应引用资金流：%v", a.Reasons)
	}
	if a.Action == "" || a.Headline == "" || a.Summary == "" {
		t.Fatalf("建议缺少明确结论：%+v", a)
	}
	if !strings.Contains(a.Disclaimer, "不构成投资建议") {
		t.Fatalf("缺少风险声明：%q", a.Disclaimer)
	}
}

func TestBuildAdviceForStrongFundamentalsAndFlow(t *testing.T) {
	detail := StockDetail{
		Stock: Stock{
			Code: "sh600036", Name: "招商银行", Price: 42.58, Pct: 2.1, PE: 20, PB: 1.5,
			Turnover: 3.2, Amplitude: 3.1, FloatCap: 8e10, TotalCap: 1.1e11,
			Pct60: 10, YTD: 20, RiskScore: 10, ConfidenceScore: 85, SpeculationScore: 20,
			LongScore: 75, Industry: "银行", Amount: 1.2e9,
			Flow: &FundFlow{Main: 5e7, MainRatio: 4.0, Amount: 1.2e9},
		},
		Tradeable: true,
	}
	a := BuildAdvice(detail)
	if a == nil {
		t.Fatal("应生成投资建议")
	}
	if a.Level != "strong" || a.Label != "重点关注" {
		t.Fatalf("强势评分应重点关注，got level=%s label=%s", a.Level, a.Label)
	}
}

func TestBuildAdviceWithoutFlowStillGivesConclusion(t *testing.T) {
	detail := StockDetail{
		Stock: Stock{
			Code: "sz000001", Name: "平安银行", Price: 10, Pct: 0.5, PE: 35,
			RiskScore: 40, ConfidenceScore: 50, SpeculationScore: 40, LongScore: 50,
		},
		Tradeable: true,
	}
	a := BuildAdvice(detail)
	if a == nil {
		t.Fatal("缺少分档资金流时仍应给出结论")
	}
	if !strings.Contains(strings.Join(a.Reasons, " "), "分档资金流暂不可用") {
		t.Fatalf("应明确资金流缺失：%v", a.Reasons)
	}
}

func TestBuildAdviceBlocksHaltedAndMarksIneligibleStocks(t *testing.T) {
	halt := BuildAdvice(StockDetail{
		Stock: Stock{Code: "sh600000", Name: "浦发银行", Price: 0, IsHalt: true},
	})
	if halt == nil || halt.Level != "blocked" || halt.Label != "不可交易" {
		t.Fatalf("停牌股应返回不可交易：%+v", halt)
	}
	ineligible := BuildAdvice(StockDetail{
		Stock:     Stock{Code: "sz300001", Name: "特锐德", Price: 20},
		Tradeable: false,
	})
	if ineligible == nil || ineligible.Level == "blocked" {
		t.Fatalf("无资格股仍应给出研判，并标注仅研究：%+v", ineligible)
	}
	if !strings.Contains(ineligible.Summary+ineligible.Action, "交易资格") {
		t.Fatalf("无资格股需明确注明仅可研究：%+v", ineligible)
	}
}
