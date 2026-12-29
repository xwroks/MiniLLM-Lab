package shadow

import (
	"path/filepath"
	"testing"
	"time"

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

func TestShadowEmptyPlanDoesNotCreateOrOverwriteDay(t *testing.T) {
	svc, uid := testShadow(t)
	if _, err := svc.Create(uid, "测试影子", "trend_v1", "sh000300", 100000); err != nil {
		t.Fatal(err)
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10}}
	decisions := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 1000, Reason: "测试买入"}}
	if err := svc.Run(uid, "trend_v1", decisions, q); err != nil {
		t.Fatal(err)
	}
	if err := svc.Run(uid, "trend_v1", nil, q); err != nil {
		t.Fatal(err)
	}
	var hash string
	var n int
	if err := svc.db.DB().QueryRow(`SELECT COUNT(1), COALESCE(MAX(plan_hash),'') FROM shadow_days`).Scan(&n, &hash); err != nil {
		t.Fatal(err)
	}
	if n != 1 || hash == "" || hash == "empty" {
		t.Fatalf("空计划不得新增或覆盖影子日记录: n=%d hash=%q", n, hash)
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
	if _, err := db.Exec(`DELETE FROM shadow_days`); err != nil {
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

// W1-09：旧实现“已有任一组合即直接返回”，老用户缺少 swing_v1 组合导致 Run 0 交易。
// Ensure 必须按 strategy_id 幂等补齐全部内置插件。
func TestEnsureBackfillsMissingStrategyPortfolios(t *testing.T) {
	svc, uid := testShadow(t)
	// 模拟历史状态：用户只有 trend_v1 一个组合。
	if _, err := svc.Create(uid, "基准-趋势跟随", "trend_v1", "sh000300", 100000); err != nil {
		t.Fatal(err)
	}
	if err := svc.Ensure(uid, 100000); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, v := range list {
		got[v.StrategyID]++
	}
	if got["swing_v1"] != 1 {
		t.Fatalf("缺少 swing_v1 影子组合: %v", got)
	}
	if got["trend_v1"] != 1 {
		t.Fatalf("已有组合不应重复创建: %v", got)
	}
	// 再次 Ensure 必须幂等。
	if err := svc.Ensure(uid, 100000); err != nil {
		t.Fatal(err)
	}
	list2, _ := svc.List(uid)
	if len(list2) != len(list) {
		t.Fatalf("Ensure 非幂等: %d -> %d", len(list), len(list2))
	}
}

// W1-09：用户尚无当前策略的影子组合时，Run 按需创建并执行本轮，而不是静默 0 交易。
func TestRunCreatesMissingPortfolioOnDemand(t *testing.T) {
	svc, uid := testShadow(t)
	if _, err := svc.Create(uid, "基准-放量突破", "breakout_v1", "sh000300", 100000); err != nil {
		t.Fatal(err)
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10}}
	decisions := []model.Decision{{Code: "sh600000", Action: "buy", Shares: 1000, Reason: "测试买入"}}
	if err := svc.Run(uid, "swing_v1", decisions, q); err != nil {
		t.Fatalf("Run: %v", err)
	}
	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	var swing *View
	for i := range list {
		if list[i].StrategyID == "swing_v1" {
			swing = &list[i]
		}
	}
	if swing == nil {
		t.Fatalf("Run 未按需创建 swing_v1 影子组合: %+v", list)
	}
	if len(swing.Positions) != 1 || swing.Positions[0].Shares != 1000 {
		t.Fatalf("swing_v1 影子组合未产生持仓: %+v", swing.Positions)
	}
}

// W1-08③：影子组合卖出全清允许零股一次性卖出（送转后 130 股），部分零股卖出仍被拒绝。
func TestShadowSellOddLotFullClear(t *testing.T) {
	svc, uid := testShadow(t)
	p, err := svc.Create(uid, "基准-趋势跟随", "trend_v1", "sh000300", 100000)
	if err != nil {
		t.Fatal(err)
	}
	// 直接写入 130 股非整手持仓（模拟送转后）。
	if _, err := svc.db.DB().Exec(`UPDATE shadow_portfolios SET positions_json=? WHERE id=?`,
		`[{"code":"sh600000","name":"浦发银行","shares":130,"today_buy_shares":0,"today_buy_date":"","buy_date":"2024-01-02","avg_cost":10,"current_price":10,"updated_at":"2026-12-16T09:00:00"}]`, p.ID); err != nil {
		t.Fatal(err)
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 11}}
	// 部分零股卖 30 股：截断为 0，不成交、不改动持仓。
	if err := svc.Run(uid, "trend_v1", []model.Decision{{Code: "sh600000", Action: "sell", Shares: 30, Reason: "测试部分零股"}}, q); err != nil {
		t.Fatal(err)
	}
	list, err := svc.List(uid)
	if err != nil || len(list) != 1 || len(list[0].Positions) != 1 || list[0].Positions[0].Shares != 130 {
		t.Fatalf("部分零股卖出不应改变持仓: %+v err=%v", list, err)
	}
	// 新的一天全清 200 股（≥持仓 130）→ 全部 130 股卖出。
	next := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 11}}
	if _, err := svc.db.DB().Exec(`UPDATE shadow_days SET date='2024-01-01' WHERE portfolio_id=?`, p.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Run(uid, "trend_v1", []model.Decision{{Code: "sh600000", Action: "sell", Shares: 200, Reason: "测试全清零股"}}, next); err != nil {
		t.Fatal(err)
	}
	list, err = svc.List(uid)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v err=%v", list, err)
	}
	if len(list[0].Positions) != 0 {
		t.Fatalf("全清后不应残留持仓: %+v", list[0].Positions)
	}
	if len(list[0].Trades) != 1 || list[0].Trades[0].Shares != 130 || list[0].Trades[0].Side != "sell" {
		t.Fatalf("全清应成交 130 股: %+v", list[0].Trades)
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

// 同一交易日出现新计划时必须追加成交并更新当日行，而不是因为已有记录直接跳过；
// 收盘重估后净值反映收盘价，且保留当日全部成交。
func TestShadowNewPlanSameDayAppendsAndCloseValuationUpdates(t *testing.T) {
	svc, uid := testShadow(t)
	p, err := svc.Create(uid, "同日更新", "trend_v1", "sh000300", 100000)
	if err != nil {
		t.Fatal(err)
	}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "浦发银行", Price: 10}}
	if err := svc.Run(uid, "trend_v1", []model.Decision{{Code: "sh600000", Action: "buy", Shares: 1000}}, q); err != nil {
		t.Fatal(err)
	}
	if err := svc.Run(uid, "trend_v1", []model.Decision{{Code: "sh600000", Action: "buy", Shares: 500}}, q); err != nil {
		t.Fatal(err)
	}
	list, err := svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || len(list[0].Positions) != 1 || list[0].Positions[0].Shares != 1500 {
		t.Fatalf("新计划未追加成交: %+v", list)
	}
	var dayRows int
	if err := svc.db.DB().QueryRow(`SELECT COUNT(1) FROM shadow_days WHERE portfolio_id=?`, p.ID).Scan(&dayRows); err != nil {
		t.Fatal(err)
	}
	if dayRows != 1 {
		t.Fatalf("同日应只有 1 行 shadow_days，实际 %d", dayRows)
	}
	if err := svc.CloseValuation(time.Now().Format("2006-01-02"), map[string]float64{"sh600000": 11}); err != nil {
		t.Fatal(err)
	}
	list, err = svc.List(uid)
	if err != nil {
		t.Fatal(err)
	}
	if len(list[0].Positions) != 1 || list[0].Positions[0].CurrentPrice != 11 {
		t.Fatalf("收盘价未写入持仓: %+v", list[0].Positions)
	}
	if len(list[0].Trades) != 2 {
		t.Fatalf("收盘重估不应丢失当日成交: %+v", list[0].Trades)
	}
	if len(list[0].Equity) != 1 || list[0].Equity[0].MarketValue != 16500 {
		t.Fatalf("收盘估值未更新: %+v", list[0].Equity)
	}
}
