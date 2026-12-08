package marketboard

import (
	"testing"

	"aiguling/pkg/eligibility"
)

func TestScopeStocksFiltersInvisibleBoardsAndST(t *testing.T) {
	in := []Stock{
		{Code: "sh600000", Name: "浦发银行"},
		{Code: "sz300750", Name: "宁德时代"},
		{Code: "sh600001", Name: "ST测试"},
	}
	sc := &eligibility.Scope{Boards: map[eligibility.Board]bool{eligibility.BoardMain: true}}
	out := scopeStocks(in, sc)
	if len(out) != 1 || out[0].Code != "sh600000" {
		t.Fatalf("unexpected visible stocks: %+v", out)
	}
	if got := scopeStocks(in, nil); len(got) != 3 {
		t.Fatalf("nil scope should not filter, got %d", len(got))
	}
}

func TestPageRowsRespectsFilteredUniverse(t *testing.T) {
	var rows []Stock
	for i := 0; i < 20; i++ {
		rows = append(rows, Stock{Code: "sh6000" + string(rune('0'+i))})
	}
	sc := &eligibility.Scope{Boards: map[eligibility.Board]bool{eligibility.BoardMain: true}}
	filtered := scopeStocks(rows, sc)
	got := pageRows(filtered, 2, 5)
	if len(got) == 0 || got[0].Rank != 6 {
		t.Fatalf("page 2 must rank after filtering: %+v", got)
	}
}
