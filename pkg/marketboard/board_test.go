package marketboard

import "testing"

func TestBoardOfCoversFundsAndBonds(t *testing.T) {
	cases := map[string]string{
		"510300": "ETF/LOF",
		"588000": "ETF/LOF",
		"159915": "ETF/LOF",
		"161725": "ETF/LOF",
		"113050": "可转债",
		"123456": "可转债",
		"600000": "主板",
		"300750": "创业板",
		"688111": "科创板",
	}
	for code, want := range cases {
		if got := boardOf(code, "sh"); got != want {
			t.Fatalf("%s 板块应为 %s，got %s", code, want, got)
		}
	}
}

func TestMatchBoardETFAndCB(t *testing.T) {
	if !matchBoard(Stock{Board: "ETF/LOF"}, "etf") || !matchBoard(Stock{Board: "ETF/LOF"}, "ETF/LOF") {
		t.Fatal("etf 过滤应命中 ETF/LOF")
	}
	if !matchBoard(Stock{Board: "可转债"}, "cb") || !matchBoard(Stock{Board: "可转债"}, "可转债") {
		t.Fatal("cb 过滤应命中可转债")
	}
	if matchBoard(Stock{Board: "主板"}, "etf") {
		t.Fatal("主板不应命中 etf")
	}
}

func TestLimitPctOfCB(t *testing.T) {
	if got := limitPctOf("可转债", false); got != 20 {
		t.Fatalf("可转债常态涨跌停应 20%%，got %v", got)
	}
	if got := limitPctOf("ETF/LOF", false); got != 10 {
		t.Fatalf("ETF 涨跌停应 10%%，got %v", got)
	}
}
