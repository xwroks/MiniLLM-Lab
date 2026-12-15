package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"aiguling/pkg/marketboard"
)

// playerMoneyFlowSource 是 /api/moneyflow 处理器测试用的可计数数据源。
type playerMoneyFlowSource struct {
	listPage     marketboard.Page
	primaryFlow  *marketboard.FundFlow
	primaryErr   error
	bulkFlows    map[string]*marketboard.FundFlow
	bulkErr      error
	primaryCalls int
	bulkCalls    int
}

func (s *playerMoneyFlowSource) List(context.Context, string, string, int, int, int) (marketboard.Page, error) {
	return s.listPage, nil
}

func (s *playerMoneyFlowSource) Indexes(context.Context) ([]marketboard.IndexQuote, error) {
	return nil, nil
}

func (s *playerMoneyFlowSource) Sectors(context.Context, string) ([]marketboard.Sector, error) {
	return nil, nil
}

func (s *playerMoneyFlowSource) StockFlow(context.Context, string) (*marketboard.FundFlow, error) {
	s.primaryCalls++
	return s.primaryFlow, s.primaryErr
}

func (s *playerMoneyFlowSource) BulkStockFlow(context.Context, []string) (map[string]*marketboard.FundFlow, error) {
	s.bulkCalls++
	return s.bulkFlows, s.bulkErr
}

type moneyFlowHandlerResponse struct {
	Available bool                  `json:"available"`
	Code      string                `json:"code"`
	Source    string                `json:"source"`
	Error     string                `json:"error"`
	Flow      *marketboard.FundFlow `json:"flow"`
}

func newPlayerMoneyFlowApp(t *testing.T, src *playerMoneyFlowSource) *app {
	t.Helper()
	svc := marketboard.NewServiceWithSource(nil, src)
	if src.listPage.Total > 0 {
		if _, err := svc.Refresh(context.Background()); err != nil {
			t.Fatalf("刷新快照失败: %v", err)
		}
	}
	return &app{market: svc}
}

func requestPlayerMoneyFlow(t *testing.T, a *app, query string) moneyFlowHandlerResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/moneyflow"+query, nil)
	rec := httptest.NewRecorder()
	a.handleMoneyFlow(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP status=%d, want 200", rec.Code)
	}
	var out moneyFlowHandlerResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("解析响应失败: %v; body=%s", err, rec.Body.String())
	}
	return out
}

func playerFlowTestPage(withFlow bool) marketboard.Page {
	st := marketboard.Stock{
		Code: "sh600000", Code6: "600000", Name: "浦发银行", Market: "sh", Board: "沪市主板",
		Price: 10, Amount: 1000,
	}
	if withFlow {
		st.Flow = &marketboard.FundFlow{Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350, Amount: 1000}
	}
	return marketboard.Page{Total: 1, Rows: []marketboard.Stock{st}}
}

func TestHandleMoneyFlowReportsPrimarySourceAndCaches(t *testing.T) {
	src := &playerMoneyFlowSource{
		listPage:    playerFlowTestPage(false),
		primaryFlow: &marketboard.FundFlow{Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350},
	}
	a := newPlayerMoneyFlowApp(t, src)

	got := requestPlayerMoneyFlow(t, a, "?code=600000")
	if !got.Available || got.Source != marketboard.FlowSourceStockFlow || got.Error != "" {
		t.Fatalf("主源响应错误: %+v", got)
	}
	if got.Code != "sh600000" || got.Flow == nil || got.Flow.Main != 350 || got.Flow.MainRatio != 35 {
		t.Fatalf("主源响应字段错误: %+v", got)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 0 {
		t.Fatalf("调用次数 primary=%d bulk=%d, want 1/0", src.primaryCalls, src.bulkCalls)
	}

	// 第二次请求复用 Service 缓存，来源保持 stock-flow，不重复抓取。
	got2 := requestPlayerMoneyFlow(t, a, "?code=sh600000")
	if got2.Source != marketboard.FlowSourceStockFlow || got2.Flow == nil || got2.Flow.Main != 350 {
		t.Fatalf("缓存响应错误: %+v", got2)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 0 {
		t.Fatalf("缓存命中后仍重复抓取: primary=%d bulk=%d", src.primaryCalls, src.bulkCalls)
	}
}

func TestHandleMoneyFlowFallsBackToSinaAndCachesSource(t *testing.T) {
	src := &playerMoneyFlowSource{
		listPage:   playerFlowTestPage(false),
		primaryErr: errors.New("eastmoney unavailable"),
		bulkFlows: map[string]*marketboard.FundFlow{
			"sh600000": {Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350},
		},
	}
	a := newPlayerMoneyFlowApp(t, src)

	got := requestPlayerMoneyFlow(t, a, "?code=600000")
	if !got.Available || got.Source != marketboard.FlowSourceSinaFlow || got.Error != "" {
		t.Fatalf("新浪兜底响应错误: %+v", got)
	}
	if got.Flow == nil || got.Flow.Main != 350 || got.Flow.MainRatio != 35 || got.Flow.Amount != 1000 {
		t.Fatalf("新浪兜底数据错误: %+v", got.Flow)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 1 {
		t.Fatalf("调用次数 primary=%d bulk=%d, want 1/1", src.primaryCalls, src.bulkCalls)
	}

	// 缓存命中后来源仍为 sina-flow，且不再触发主源/新浪抓取。
	got2 := requestPlayerMoneyFlow(t, a, "?code=sh600000")
	if got2.Source != marketboard.FlowSourceSinaFlow || got2.Flow == nil || got2.Flow.Main != 350 {
		t.Fatalf("新浪缓存响应错误: %+v", got2)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 1 {
		t.Fatalf("缓存命中后仍重复抓取: primary=%d bulk=%d", src.primaryCalls, src.bulkCalls)
	}
}

func TestHandleMoneyFlowReportsSnapshotSource(t *testing.T) {
	src := &playerMoneyFlowSource{listPage: playerFlowTestPage(true)}
	a := newPlayerMoneyFlowApp(t, src)

	got := requestPlayerMoneyFlow(t, a, "?code=600000")
	if !got.Available || got.Source != marketboard.FlowSourceSnapshot || got.Error != "" {
		t.Fatalf("快照来源响应错误: %+v", got)
	}
	if got.Code != "sh600000" || got.Flow == nil || got.Flow.Main != 350 || got.Flow.MainRatio != 35 {
		t.Fatalf("快照资金流字段错误: %+v", got)
	}
	if src.primaryCalls != 0 || src.bulkCalls != 0 {
		t.Fatalf("快照命中不应触发抓取: primary=%d bulk=%d", src.primaryCalls, src.bulkCalls)
	}
}

func TestHandleMoneyFlowKeepsUnavailableShape(t *testing.T) {
	src := &playerMoneyFlowSource{
		primaryErr: errors.New("eastmoney unavailable"),
		bulkErr:    errors.New("sina unavailable"),
	}
	a := newPlayerMoneyFlowApp(t, src)
	got := requestPlayerMoneyFlow(t, a, "?code=600000")
	if got.Available || got.Flow != nil || got.Source != "" {
		t.Fatalf("全部源失败时响应结构错误: %+v", got)
	}
	if got.Error != "当前数据源暂未返回该股票分档资金流" {
		t.Fatalf("error=%q", got.Error)
	}

	missing := requestPlayerMoneyFlow(t, a, "")
	if missing.Available || missing.Flow != nil || missing.Error != "缺少股票代码" {
		t.Fatalf("缺少代码响应错误: %+v", missing)
	}
}
