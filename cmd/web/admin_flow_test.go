package main

import (
	"testing"

	"aiguling/pkg/marketboard"
)

// TestHSTurnoverExcludesBJ 指数口径的占比基数只能取沪深成交额，北交所不参与。
func TestHSTurnoverExcludesBJ(t *testing.T) {
	stocks := []marketboard.Stock{
		{Market: "sh", Amount: 100},
		{Market: "sz", Amount: 50},
		{Market: "bj", Amount: 30},
		{Market: "", Amount: 20},
	}
	if got := hsTurnover(stocks); got != 150 {
		t.Fatalf("沪深成交额应为 150，实际 %v", got)
	}
}

// TestFlowLeadersSplitBySign 净流入榜只收正值、净流出榜只收负值，且各自按幅度排序。
func TestFlowLeadersSplitBySign(t *testing.T) {
	rows := []*marketboard.Stock{
		{Code6: "600001", Flow: &marketboard.FundFlow{Main: 3}},
		{Code6: "600002", Flow: &marketboard.FundFlow{Main: -7}},
		{Code6: "600003", Flow: &marketboard.FundFlow{Main: 8}},
		{Code6: "600004", Flow: &marketboard.FundFlow{Main: -2}},
		{Code6: "600005", Flow: &marketboard.FundFlow{Main: 0}},
	}
	in, out := flowLeaders(rows)
	if len(in) != 2 || in[0].Code != "600003" || in[1].Code != "600001" {
		t.Fatalf("净流入榜错误：%+v", in)
	}
	if len(out) != 2 || out[0].Code != "600002" || out[1].Code != "600004" {
		t.Fatalf("净流出榜错误：%+v", out)
	}
}

// TestFlowLeadersCapFive 榜单最多 5 条。
func TestFlowLeadersCapFive(t *testing.T) {
	rows := make([]*marketboard.Stock, 0, 12)
	for i := 1; i <= 6; i++ {
		rows = append(rows, &marketboard.Stock{Flow: &marketboard.FundFlow{Main: float64(i)}})
		rows = append(rows, &marketboard.Stock{Flow: &marketboard.FundFlow{Main: float64(-i)}})
	}
	in, out := flowLeaders(rows)
	if len(in) != 5 || len(out) != 5 {
		t.Fatalf("榜单应截断为 5 条，实际 in=%d out=%d", len(in), len(out))
	}
	if in[0].Main != 6 || out[0].Main != -6 {
		t.Fatalf("排序错误：in[0]=%v out[0]=%v", in[0].Main, out[0].Main)
	}
}
