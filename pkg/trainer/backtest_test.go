package trainer

import (
	"testing"

	"aiguling/pkg/model"
)

func bars(n int, start float64, step float64) []model.Bar {
	out := make([]model.Bar, n)
	for i := 0; i < n; i++ {
		d := "2026-01-01"
		// 生成连续日期字符串仅用于排序，测试不校验真实日历。
		d = "d" + string(rune('A'+i/26)) + string(rune('A'+i%26))
		close := start + float64(i)*step
		out[i] = model.Bar{Date: d, Open: close, High: close * 1.01, Low: close * 0.99, Close: close, Volume: 10000}
	}
	return out
}

func TestBacktestProducesTradesAndMetrics(t *testing.T) {
	ds := map[string][]model.Bar{
		"sh600036": bars(80, 30, 0.25),
		"sz000001": bars(80, 12, 0.05),
	}
	res := Backtest(ds, Params{TopN: 1, BuyScore: 3, SellScore: 1, StopLossPct: -0.05})
	if res.Trades == 0 {
		t.Fatal("趋势数据下应产生交易，实际为 0")
	}
	if res.TotalReturn <= 0 {
		t.Fatalf("持续上涨数据应盈利，实际 %.4f", res.TotalReturn)
	}
	if res.MaxDrawdown < 0 || res.MaxDrawdown > 1 {
		t.Fatalf("回撤应在 0~1，实际 %.4f", res.MaxDrawdown)
	}
}

func TestBacktestEmpty(t *testing.T) {
	res := Backtest(nil, Params{TopN: 5, BuyScore: 3, SellScore: 1, StopLossPct: -0.05})
	if res.TotalReturn != 0 || res.Trades != 0 {
		t.Fatalf("空数据应返回零，实际 %+v", res)
	}
}
