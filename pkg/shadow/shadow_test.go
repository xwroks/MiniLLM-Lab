package shadow

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func testShadow(t *testing.T) (*Service, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "shadow.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return New(db, config.ExecutionConfig{}), 42
}

func TestShadowRunBuysAndDeduplicatesDaily(t *testing.T) {
	svc, uid := testShadow(t)
	p, err := svc.Create(uid, "测试影子", "trend_v1", "sh000300", 100000)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID == 0 {
		t.Fatal("portfolio id should be set")
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10}}
	decisions := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 1000, Reason: "测试买入"}}
	if err := svc.Run(uid, "trend_v1", decisions, q); err != nil {
		t.Fatal(err)
	}
	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || len(list[0].Positions) != 1 {
		t.Fatalf("expected one position, got %+v", list)
	}
	if list[0].Positions[0].Shares != 1000 {
		t.Fatalf("shares = %d", list[0].Positions[0].Shares)
	}
	if list[0].Cash >= 100000 {
		t.Fatalf("cash should be reduced: %f", list[0].Cash)
	}
	// 第二个交易日之前的同一天重复计划必须被忽略。
	if err := svc.Run(uid, "trend_v1", decisions, q); err != nil {
		t.Fatal(err)
	}
	list, _ = svc.List(uid)
	if list[0].Positions[0].Shares != 1000 {
		t.Fatalf("daily dedupe failed, shares = %d", list[0].Positions[0].Shares)
	}
}

func TestShadowSellRequiresTPlusOne(t *testing.T) {
	svc, uid := testShadow(t)
	if _, err := svc.Create(uid, "T+1", "trend_v1", "sh000300", 100000); err != nil {
		t.Fatal(err)
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10}}
	if err := svc.Run(uid, "trend_v1", []model.Decision{{Code: "sh600000", Action: "buy", Shares: 1000}}, q); err != nil {
		t.Fatal(err)
	}
	// 同一天卖出应被 T+1 限制拦截；先清掉当日运行记录模拟第二次执行。
	db := svc.db.DB()
	if _, err := db.Exec(`DELETE FROM shadow_runs`); err != nil {
		t.Fatal(err)
	}
	if err := svc.Run(uid, "trend_v1", []model.Decision{{Code: "sh600000", Action: "sell", Shares: 1000}}, q); err != nil {
		t.Fatal(err)
	}
	list, _ := svc.List(uid)
	if len(list[0].Positions) != 1 || list[0].Positions[0].Shares != 1000 {
		t.Fatalf("T+1 sell should not reduce position: %+v", list[0].Positions)
	}
}

func TestShadowCreateRejectsTooSmallCash(t *testing.T) {
	svc, uid := testShadow(t)
	if _, err := svc.Create(uid, "small", "", "", 100); err == nil {
		t.Fatal("expected error for cash below 10000")
	}
}

func TestMaxDrawdown(t *testing.T) {
	got := maxDrawdown([]EquityPoint{
		{TotalAssets: 110}, // 最新
		{TotalAssets: 120},
		{TotalAssets: 90},
		{TotalAssets: 100}, // 最早
	})
	if got < 9.9 || got > 10.1 {
		t.Fatalf("drawdown=%f", got)
	}
}
