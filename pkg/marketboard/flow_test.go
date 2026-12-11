package marketboard

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFlowFromMapParsesFiveTiers(t *testing.T) {
	item := map[string]any{
		"f12": "600000", "f14": "浦发银行", "f2": 10.0, "f6": 1e9,
		"f62": 1.2e8, "f66": 8e7, "f72": 4e7, "f78": -3e7, "f84": -9e7,
		"f184": 12.0, "f69": 8.0, "f75": 4.0, "f81": -3.0, "f87": -9.0,
	}
	s := stockFromMap(item, time.Now())
	if s.Flow == nil {
		t.Fatalf("应解析出分档资金流")
	}
	if s.Flow.Main != 1.2e8 || s.Flow.Super != 8e7 || s.Flow.Big != 4e7 || s.Flow.Mid != -3e7 || s.Flow.Small != -9e7 {
		t.Fatalf("分档金额解析错误：%+v", s.Flow)
	}
	if s.Flow.MainRatio != 12.0 || s.Flow.SmallRatio != -9.0 {
		t.Fatalf("分档占比解析错误：%+v", s.Flow)
	}
	if s.MainInflow != 1.2e8 || s.MainInflowRatio != 12.0 {
		t.Fatalf("兼容字段被破坏：%v / %v", s.MainInflow, s.MainInflowRatio)
	}
}

func TestFlowFromMapMissingSource(t *testing.T) {
	cases := []map[string]any{
		{"f12": "000001", "f2": 10.0},
		{"f12": "000001", "f2": 10.0, "f62": "-", "f66": nil, "f84": "--"},
	}
	for i, item := range cases {
		if s := stockFromMap(item, time.Now()); s.Flow != nil {
			t.Fatalf("case %d: 数据源不支持时应为 nil，实际 %+v", i, s.Flow)
		}
	}
}

func TestZeroFlowIsKeptAsZero(t *testing.T) {
	item := map[string]any{"f12": "000001", "f2": 10.0, "f62": 0.0, "f66": 0.0, "f72": 0.0, "f78": 0.0, "f84": 0.0}
	s := stockFromMap(item, time.Now())
	if s.Flow == nil {
		t.Fatalf("字段存在且为 0 时应保留零值，而不是当成缺失")
	}
	if s.Flow.Main != 0 {
		t.Fatalf("零值应为 0")
	}
}

func TestSumFlowSkipsMissingAndDerivesRatios(t *testing.T) {
	stocks := []Stock{
		{Amount: 6e8, Flow: &FundFlow{Main: 1.2e8, Super: 8e7, Big: 4e7, Mid: -3e7, Small: -9e7}},
		{Amount: 4e8, Flow: &FundFlow{Main: -2e7, Super: -1e7, Big: -1e7, Mid: 5e6, Small: 1.5e7}},
		{Amount: 3e8}, // 新浪兜底个股：无分档数据，不参与汇总
	}
	f, n := sumFlow(stocks)
	if n != 2 || f.Coverage != 2 {
		t.Fatalf("覆盖率应为 2，实际 %d / %d", n, f.Coverage)
	}
	if f.Amount != 1e9 {
		t.Fatalf("汇总基数应只含覆盖个股成交额 1e9，实际 %v", f.Amount)
	}
	if f.Main != 1e8 {
		t.Fatalf("主力合计错误：%v", f.Main)
	}
	if f.MainRatio < 9.99 || f.MainRatio > 10.01 {
		t.Fatalf("主力占比应按汇总成交额重算为 10%%，实际 %v", f.MainRatio)
	}
	if f.SmallRatio > -7.49 || f.SmallRatio < -7.51 {
		t.Fatalf("小单占比应为 -7.5%%，实际 %v", f.SmallRatio)
	}
}

func TestSumFlowAllMissing(t *testing.T) {
	f, n := sumFlow([]Stock{{Amount: 1e8}, {Amount: 2e8}})
	if n != 0 || f.Coverage != 0 {
		t.Fatalf("无分档数据时应返回 0 覆盖，实际 %d", n)
	}
	if f.Main != 0 || f.Amount != 0 {
		t.Fatalf("无分档数据时不应留下脏值：%+v", f)
	}
}

func TestStockJSONOmitsFlowWhenNil(t *testing.T) {
	b, err := json.Marshal(Stock{Code: "sz000001"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "fund_flow") {
		t.Fatalf("无分档数据时不应输出 fund_flow：%s", b)
	}
	withFlow, _ := json.Marshal(Stock{Code: "sz000001", Flow: &FundFlow{Main: 1}})
	if !strings.Contains(string(withFlow), `"fund_flow"`) {
		t.Fatalf("有分档数据时应输出 fund_flow：%s", withFlow)
	}
}

func TestSetRatiosGuardsZeroAmount(t *testing.T) {
	f := FundFlow{Main: 1e8}
	f.SetRatios()
	if f.MainRatio != 0 {
		t.Fatalf("成交额为 0 时不应产生占比，实际 %v", f.MainRatio)
	}
}
