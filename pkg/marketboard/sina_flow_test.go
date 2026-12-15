package marketboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSinaFlowRowMapping(t *testing.T) {
	row := sinaFlowRow{
		Symbol: "sh600000",
		R0In:   "300", R0Out: "100", R0: "400",
		R1In: "200", R1Out: "50", R1: "250",
		R2In: "80", R2Out: "100", R2: "180",
		R3In: "20", R3Out: "70", R3: "90",
	}
	f := row.flow()
	if f == nil {
		t.Fatal("有效四档数据不应返回 nil")
	}
	if f.Super != 200 || f.Big != 150 || f.Mid != -20 || f.Small != -50 || f.Main != 350 {
		t.Fatalf("分档换算错误: %+v", f)
	}
	if f.Amount != 920 {
		t.Fatalf("amount=%v, want 920", f.Amount)
	}
	if got := (sinaFlowRow{R0In: "", R0Out: "1"}).flow(); got != nil {
		t.Fatalf("缺字段应返回 nil，got %+v", got)
	}
	zero := sinaFlowRow{
		R0In: "0", R0Out: "0", R0: "0",
		R1In: "0", R1Out: "0", R1: "0",
		R2In: "0", R2Out: "0", R2: "0",
		R3In: "0", R3Out: "0", R3: "0",
	}
	if got := zero.flow(); got != nil {
		t.Fatalf("全零数据不应伪造资金流，got %+v", got)
	}
}

func TestBulkStockFlowFetchesSinaBatches(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		codes := strings.Split(r.URL.Query().Get("daima"), ",")
		if len(codes) > sinaFlowBatchSize {
			http.Error(w, "too many codes", http.StatusBadRequest)
			return
		}
		rows := make([]map[string]any, 0, len(codes))
		for _, code := range codes {
			rows = append(rows, map[string]any{
				"symbol": code,
				"r0_in":  "300", "r0_out": "100", "r0": "400",
				"r1_in": "200", "r1_out": "50", "r1": "250",
				"r2_in": "80", "r2_out": "100", "r2": "180",
				"r3_in": "20", "r3_out": "70", "r3": "90",
			})
		}
		_ = json.NewEncoder(w).Encode(rows)
	}))
	defer srv.Close()

	c := NewClientWithBase("http://127.0.0.1:1")
	c.sinaFlow = srv.URL + "/flow?daima="
	c.http = srv.Client()
	flows, err := c.BulkStockFlow(context.Background(), []string{"SH600000", "sz000001", "sh600000"})
	if err != nil {
		t.Fatalf("BulkStockFlow: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls=%d, want 1", calls.Load())
	}
	if len(flows) != 2 {
		t.Fatalf("flows=%d, want 2: %+v", len(flows), flows)
	}
	if f := flows["sh600000"]; f == nil || f.Main != 350 {
		t.Fatalf("sh600000 flow=%+v", f)
	}
}

func TestBulkStockFlowReturnsErrorWhenAllBatchesFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c := NewClientWithBase("http://127.0.0.1:1")
	c.sinaFlow = srv.URL + "/flow?daima="
	c.http = srv.Client()
	if _, err := c.BulkStockFlow(context.Background(), []string{"sh600000"}); err == nil {
		t.Fatal("全部批次失败时应返回错误")
	}
}

type fakeSinaFlowSource struct {
	calls int
	flows map[string]*FundFlow
}

func (f *fakeSinaFlowSource) List(context.Context, string, string, int, int, int) (Page, error) {
	return Page{}, nil
}
func (f *fakeSinaFlowSource) Indexes(context.Context) ([]IndexQuote, error) { return nil, nil }
func (f *fakeSinaFlowSource) Sectors(context.Context, string) ([]Sector, error) {
	return nil, nil
}
func (f *fakeSinaFlowSource) BulkStockFlow(context.Context, []string) (map[string]*FundFlow, error) {
	f.calls++
	return f.flows, nil
}

func TestOverviewFallsBackToSinaBulkFlowAndCaches(t *testing.T) {
	src := &fakeSinaFlowSource{flows: map[string]*FundFlow{
		"sh600000": {Super: 100, Big: 50, Mid: -20, Small: -30, Main: 150},
		"sz000001": {Super: 200, Big: 100, Mid: -50, Small: -60, Main: 300},
	}}
	svc := NewServiceWithSource(nil, src)
	svc.snap = &Snapshot{
		Stocks: []Stock{{Code: "sh600000", Amount: 1000}, {Code: "sz000001", Amount: 2000}},
		AsOf:   time.Now(), Source: "sina-market", Universe: 2, Expected: 2,
		Breadth: Breadth{Up: 1, Down: 1}, Liquidity: Liquidity{Amount: 3000},
	}
	defer func() { svc.snap = nil }()
	o, err := svc.Overview(context.Background())
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if o.Flow == nil {
		t.Fatal("东财不可用且快照无逐票资金流时，应回退新浪逐票四档汇总")
	}
	if o.Flow.Coverage != 2 || o.Flow.Main != 450 || o.Flow.Amount != 3000 {
		t.Fatalf("兜底汇总错误: %+v", o.Flow)
	}
	if !strings.Contains(o.Flow.Scope, "新浪逐票四档") {
		t.Fatalf("scope=%q, want 新浪逐票四档", o.Flow.Scope)
	}
	if src.calls != 1 {
		t.Fatalf("首次 Overview 应触发一次批量抓取，calls=%d", src.calls)
	}
	if _, err := svc.Overview(context.Background()); err != nil {
		t.Fatalf("second Overview: %v", err)
	}
	if src.calls != 1 {
		t.Fatalf("同周期内应复用缓存，calls=%d", src.calls)
	}
}

func TestStockFlowFallsBackToSina(t *testing.T) {
	src := &fakeSinaFlowSource{flows: map[string]*FundFlow{
		"sh600000": {Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350},
	}}
	svc := NewServiceWithSource(nil, src)
	f := svc.StockFlow(context.Background(), "SH600000", 1000, nil)
	if f == nil {
		t.Fatal("单票资金流应回退新浪四档")
	}
	if f.Main != 350 || f.MainRatio != 35 || f.Amount != 1000 {
		t.Fatalf("fallback flow=%+v", f)
	}
	if src.calls != 1 {
		t.Fatalf("calls=%d, want 1", src.calls)
	}
}
