package marketboard

import (
	"context"
	"testing"
	"time"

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

func TestRankQueryAllCanBypassTradingScope(t *testing.T) {
	s := NewServiceWithSource(nil, nil)
	s.snap = &Snapshot{AsOf: time.Now(), Stocks: []Stock{
		{Code: "sh600519", Code6: "600519", Name: "贵州茅台", Price: 1500, Amount: 1},
		{Code: "sz300750", Code6: "300750", Name: "宁德时代", Price: 300, Amount: 2},
	}}
	sc := &eligibility.Scope{Boards: map[eligibility.Board]bool{eligibility.BoardMain: true}}

	scoped, err := s.Rank(context.Background(), RankFilter{Tab: "all", Query: "300750", Page: 1, Size: 50, Scope: sc})
	if err != nil {
		t.Fatal(err)
	}
	if scoped.Total != 0 {
		t.Fatalf("main-board scope should hide ChiNext stock, got %d", scoped.Total)
	}

	all, err := s.Rank(context.Background(), RankFilter{Tab: "all", Query: "300750", Page: 1, Size: 50})
	if err != nil {
		t.Fatal(err)
	}
	if all.Total != 1 || len(all.Rows) != 1 || all.Rows[0].Code != "sz300750" {
		t.Fatalf("unrestricted query should find ChiNext stock: %+v", all)
	}
}
