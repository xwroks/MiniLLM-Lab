package main

import (
	"context"
	"strings"
	"testing"

	"aiguling/pkg/marketboard"
)

type fakeMarketFlowSource struct {
	flows map[string]*marketboard.FundFlow
}

func (f *fakeMarketFlowSource) List(context.Context, string, string, int, int, int) (marketboard.Page, error) {
	return marketboard.Page{
		Total: 1,
		Rows: []marketboard.Stock{{
			Code: "sh600000", Code6: "600000", Name: "浦发银行", Market: "sh", Board: "沪市主板",
			Price: 10, Amount: 1000,
		}},
	}, nil
}
func (f *fakeMarketFlowSource) Indexes(context.Context) ([]marketboard.IndexQuote, error) {
	return nil, nil
}
func (f *fakeMarketFlowSource) Sectors(context.Context, string) ([]marketboard.Sector, error) {
	return nil, nil
}
func (f *fakeMarketFlowSource) SourceName() string { return "sina-market" }
func (f *fakeMarketFlowSource) BulkStockFlow(context.Context, []string) (map[string]*marketboard.FundFlow, error) {
	return f.flows, nil
}

func TestAdminMarketFlowBriefUsesSinaFallback(t *testing.T) {
	src := &fakeMarketFlowSource{flows: map[string]*marketboard.FundFlow{
		"sh600000": {Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350},
	}}
	svc := marketboard.NewServiceWithSource(nil, src)
	if _, err := svc.Refresh(context.Background()); err != nil {
		t.Fatalf("refresh snapshot: %v", err)
	}
	a := &app{market: svc}
	got := a.marketFlowBrief()
	if got == nil {
		t.Fatal("管理端运营概览在快照无逐票资金流、东财不可用时，应回退新浪逐票四档")
	}
	if got["source"] != "sina-flow" {
		t.Fatalf("source=%v, want sina-flow", got["source"])
	}
	if got["main"] != 350.0 {
		t.Fatalf("main=%v, want 350", got["main"])
	}
	if scope, _ := got["scope"].(string); !strings.Contains(scope, "新浪逐票四档") {
		t.Fatalf("scope=%q", scope)
	}
	in, _ := got["top_in"].([]flowLeader)
	if len(in) != 1 || in[0].Code != "600000" {
		t.Fatalf("top_in=%+v", got["top_in"])
	}
}
