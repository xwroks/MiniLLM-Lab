package opportunity

import (
	"context"
	"fmt"
	"testing"
	"time"

	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
)

type fakeBars map[string][]model.Bar

func (f fakeBars) GetBars(code string, count int) ([]model.Bar, error) {
	bars, ok := f[code]
	if !ok {
		return nil, fmt.Errorf("no bars for %s", code)
	}
	if len(bars) > count {
		bars = bars[len(bars)-count:]
	}
	return bars, nil
}

func deepBars() []model.Bar {
	out := make([]model.Bar, 0, 120)
	for i := 0; i < 120; i++ {
		close := 10 + float64(i)*0.06
		out = append(out, model.Bar{
			Date: time.Now().AddDate(0, 0, i-120).Format("2006-01-02"),
			Open: close - 0.04, High: close + 0.10, Low: close - 0.10,
			Close: close, Volume: 2_000_000,
		})
	}
	return out
}

func TestDeepScanCoversEligibleAndCountsFailures(t *testing.T) {
	snap := &marketboard.Snapshot{
		AsOf: time.Now(), Source: "test",
		Stocks: []marketboard.Stock{
			testStock("sh600519", "贵州茅台"),
			testStock("sz300750", "宁德时代"),
			testStock("sh600000", "ST测试"),
		},
	}
	snap.Stocks[2].IsST = true
	provider := fakeBars{"sh600519": deepBars(), "sz300750": deepBars()}
	// 让宁德时代失败，验证覆盖率与失败计数。
	delete(provider, "sz300750")

	res := DeepScan(context.Background(), snap, nil, provider, DeepOptions{Workers: 2})
	if res.Eligible != 2 || res.Analyzed != 1 || res.Failed != 1 {
		t.Fatalf("unexpected counts: %+v", res)
	}
	if res.CoveragePct != 50 || len(res.Items) != 1 || res.Items[0].Code != "sh600519" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.Items[0].Bars != 120 || res.Items[0].Score <= 0 {
		t.Fatalf("deep metrics missing: %+v", res.Items[0])
	}
}

func TestDeepScanMaxAnalyzeCapsRequests(t *testing.T) {
	snap := &marketboard.Snapshot{AsOf: time.Now(), Stocks: []marketboard.Stock{
		testStock("sh600519", "贵州茅台"),
		testStock("sz300750", "宁德时代"),
	}}
	provider := fakeBars{"sh600519": deepBars(), "sz300750": deepBars()}
	res := DeepScan(context.Background(), snap, nil, provider, DeepOptions{Workers: 1, MaxAnalyze: 1})
	if res.Eligible != 2 || res.Analyzed != 1 {
		t.Fatalf("MaxAnalyze 未限制分析数量: %+v", res)
	}
}

func TestDeepScanRespectsContextCancel(t *testing.T) {
	snap := &marketboard.Snapshot{AsOf: time.Now(), Stocks: []marketboard.Stock{testStock("sh600519", "贵州茅台")}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res := DeepScan(ctx, snap, nil, fakeBars{"sh600519": deepBars()}, DeepOptions{Workers: 1})
	if res.Analyzed != 0 {
		t.Fatalf("cancelled scan should not analyze: %+v", res)
	}
}
