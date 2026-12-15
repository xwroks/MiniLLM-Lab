package marketboard

import (
	"context"
	"errors"
	"testing"
)

type stockFlowSourceStub struct {
	primaryFlow  *FundFlow
	primaryErr   error
	bulkFlows    map[string]*FundFlow
	bulkErr      error
	primaryCalls int
	bulkCalls    int
}

func (s *stockFlowSourceStub) List(context.Context, string, string, int, int, int) (Page, error) {
	return Page{}, nil
}

func (s *stockFlowSourceStub) Indexes(context.Context) ([]IndexQuote, error) {
	return nil, nil
}

func (s *stockFlowSourceStub) Sectors(context.Context, string) ([]Sector, error) {
	return nil, nil
}

func (s *stockFlowSourceStub) StockFlow(context.Context, string) (*FundFlow, error) {
	s.primaryCalls++
	return s.primaryFlow, s.primaryErr
}

func (s *stockFlowSourceStub) BulkStockFlow(context.Context, []string) (map[string]*FundFlow, error) {
	s.bulkCalls++
	return s.bulkFlows, s.bulkErr
}

func TestStockFlowWithSourceReportsPrimaryAndCachesSource(t *testing.T) {
	src := &stockFlowSourceStub{primaryFlow: &FundFlow{
		Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350,
	}}
	svc := NewServiceWithSource(nil, src)

	f, source := svc.StockFlowWithSource(context.Background(), "SH600000", 1000, nil)
	if source != FlowSourceStockFlow {
		t.Fatalf("source=%q, want %q", source, FlowSourceStockFlow)
	}
	if f == nil || f.Main != 350 || f.Amount != 1000 || f.MainRatio != 35 {
		t.Fatalf("主源资金流错误: %+v", f)
	}

	// 缓存命中时按新成交额重算占比，来源仍为 stock-flow，且不再次访问主源/兜底。
	f2, source2 := svc.StockFlowWithSource(context.Background(), "sh600000", 2000, nil)
	if source2 != FlowSourceStockFlow {
		t.Fatalf("缓存命中 source=%q, want %q", source2, FlowSourceStockFlow)
	}
	if f2 == nil || f2.Amount != 2000 || f2.MainRatio != 17.5 {
		t.Fatalf("缓存命中重算错误: %+v", f2)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 0 {
		t.Fatalf("调用次数 primary=%d bulk=%d, want 1/0", src.primaryCalls, src.bulkCalls)
	}
}

func TestStockFlowWithSourceFallsBackToSinaAndCachesSource(t *testing.T) {
	src := &stockFlowSourceStub{
		primaryErr: errors.New("eastmoney unavailable"),
		bulkFlows: map[string]*FundFlow{
			"sh600000": {Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350},
		},
	}
	svc := NewServiceWithSource(nil, src)

	f, source := svc.StockFlowWithSource(context.Background(), "sh600000", 1000, nil)
	if source != FlowSourceSinaFlow {
		t.Fatalf("source=%q, want %q", source, FlowSourceSinaFlow)
	}
	if f == nil || f.Main != 350 || f.Amount != 1000 || f.MainRatio != 35 {
		t.Fatalf("新浪兜底资金流错误: %+v", f)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 1 {
		t.Fatalf("调用次数 primary=%d bulk=%d, want 1/1", src.primaryCalls, src.bulkCalls)
	}

	// 缓存命中后不应再次打主源或新浪，且来源仍应报告 sina-flow。
	f2, source2 := svc.StockFlowWithSource(context.Background(), "sh600000", 2000, nil)
	if source2 != FlowSourceSinaFlow {
		t.Fatalf("缓存命中 source=%q, want %q", source2, FlowSourceSinaFlow)
	}
	if f2 == nil || f2.Amount != 2000 || f2.MainRatio != 17.5 {
		t.Fatalf("缓存命中重算错误: %+v", f2)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 1 {
		t.Fatalf("缓存命中后仍重复抓取: primary=%d bulk=%d", src.primaryCalls, src.bulkCalls)
	}
}

func TestStockFlowWithSourceSnapshotPassThrough(t *testing.T) {
	src := &stockFlowSourceStub{}
	svc := NewServiceWithSource(nil, src)
	cached := &FundFlow{Super: 200, Big: 150, Mid: -20, Small: -50, Main: 350, Amount: 1000}

	f, source := svc.StockFlowWithSource(context.Background(), "sh600000", 1000, cached)
	if source != FlowSourceSnapshot {
		t.Fatalf("source=%q, want %q", source, FlowSourceSnapshot)
	}
	if f != cached {
		t.Fatalf("快照资金流应原样透传: got=%p want=%p", f, cached)
	}
	if got := svc.StockFlow(context.Background(), "sh600000", 1000, cached); got != cached {
		t.Fatalf("StockFlow 兼容包装应返回快照资金流")
	}
	if src.primaryCalls != 0 || src.bulkCalls != 0 {
		t.Fatalf("快照命中不应触发抓取: primary=%d bulk=%d", src.primaryCalls, src.bulkCalls)
	}
}

func TestStockFlowWithSourceFailureCachesMiss(t *testing.T) {
	src := &stockFlowSourceStub{
		primaryErr: errors.New("eastmoney unavailable"),
		bulkErr:    errors.New("sina unavailable"),
	}
	svc := NewServiceWithSource(nil, src)

	f, source := svc.StockFlowWithSource(context.Background(), "sh600000", 1000, nil)
	if f != nil || source != "" {
		t.Fatalf("全部源失败时应返回 nil/空来源，got=%+v source=%q", f, source)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 1 {
		t.Fatalf("调用次数 primary=%d bulk=%d, want 1/1", src.primaryCalls, src.bulkCalls)
	}

	// 失败缓存命中：30s 内不重复打上游。
	f2, source2 := svc.StockFlowWithSource(context.Background(), "sh600000", 1000, nil)
	if f2 != nil || source2 != "" {
		t.Fatalf("失败缓存应返回 nil/空来源，got=%+v source=%q", f2, source2)
	}
	if src.primaryCalls != 1 || src.bulkCalls != 1 {
		t.Fatalf("失败缓存命中后仍重复抓取: primary=%d bulk=%d", src.primaryCalls, src.bulkCalls)
	}
}
