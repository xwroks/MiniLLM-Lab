package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/proof"
	"aiguling/pkg/regime"
	"aiguling/pkg/strategy"
)

// replayMildDownIndexBars 与 pkg/loop 背离场景同型：指数温和走弱（三因子 -50）。
// 搭配“核心池 15 只全跌 + 候选 60 只上涨”（宽度 0.8），全报价集 regime=neutral（legacy=sideways）；
// 而旧 provider.detectMarket 只看核心池会得到 bear——即 2026-12-16 10:44 轮的现场口径分歧。
func replayMildDownIndexBars() []model.Bar {
	bars := make([]model.Bar, 0, 120)
	for i := 0; i < 120; i++ {
		c := 4000.0 - float64(i)*3
		bars = append(bars, model.Bar{
			Date: time.Now().AddDate(0, 0, i-120).Format("2006-01-02"),
			Open: c, High: c * 1.002, Low: c * 0.998, Close: c, Volume: 1_000_000,
		})
	}
	return bars
}

func replayRoundQuotes() (all, core map[string]model.Stock) {
	all = map[string]model.Stock{}
	core = map[string]model.Stock{}
	for _, code := range config.DefaultConfig().Pool {
		q := model.Stock{Code: code, Name: "核心" + code, Price: 10, PrevClose: 10.2, High: 10.2, Low: 9.9, Amount: 1e7}
		all[code] = q
		core[code] = q
	}
	for i := 0; i < 60; i++ {
		code := fmt.Sprintf("sz002%03d", i)
		all[code] = model.Stock{Code: code, Name: "候选" + code, Price: 12, PrevClose: 11.8, High: 12.1, Low: 11.9, Amount: 2e9}
	}
	return all, core
}

// TestAutoRoundRecordStateConsistencyReplay 回放 10:44 型自动轮，验证记录链路的状态一致性：
//   - 全报价集 regime=neutral（legacy=sideways，允许买入 2 笔）→ 盘前计划/决策证据/候选证据/
//     auto_runs.market_state/summary 全部记 sideway，而不是旧核心池口径的 bear；
//   - bear 无买入轮（skipped）→ auto_runs.market_state 记 bear，且该轮无买入记录；
//   - 全局不变量：任何买入记录都不得标成 bear。
//
// 说明：本测试走 autoExecuteUserWithSlot 使用的同一组 helper（savePreopenPlan、recordDecisionEvidence、
// recordCandidateEvidence、BeginRun/lease.MarketState/FinishRun）与相同 summary 文本；未直接调用
// autoExecuteUserWithSlot 本身（其 tradingOpen() 依赖真实时钟，Preview 需要行情网关；Preview→state
// 的同源与 bear 拦截已由 pkg/loop TestPreviewStateFollowsPlanRegimeAcrossCoreAndUniverse 覆盖）。
func TestAutoRoundRecordStateConsistencyReplay(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.proof = proof.New(env.db)

	allQuotes, coreQuotes := replayRoundQuotes()
	indexBars := replayMildDownIndexBars()
	fullSnap := regime.Detect(indexBars, strategy.Breadth(allQuotes))
	state := fullSnap.Legacy()
	if fullSnap.State != regime.Neutral || state != "sideways" {
		t.Fatalf("回放场景构造错误: state=%s legacy=%s, want neutral/sideways", fullSnap.State, state)
	}
	oldCoreState := regime.Detect(indexBars, strategy.Breadth(coreQuotes)).Legacy()
	if oldCoreState == state {
		t.Fatalf("回放场景应复现口径分歧，但旧核心池=%s 与全量=%s 相同", oldCoreState, state)
	}
	if oldCoreState != "bear" {
		t.Fatalf("旧核心池口径=%s, want bear", oldCoreState)
	}

	decisions := []model.Decision{
		{Code: "sz002077", Name: "测试买入A", Action: "buy", Shares: 100, Price: 10, Reason: "趋势启动"},
		{Code: "sh603667", Name: "测试买入B", Action: "buy", Shares: 100, Price: 20, Reason: "趋势启动"},
	}
	trades := []model.Trade{
		{Code: "sz002077", Name: "测试买入A", Side: "buy", Shares: 100, Price: 10, Amount: 1000, Time: time.Now()},
		{Code: "sh603667", Name: "测试买入B", Side: "buy", Shares: 100, Price: 20, Amount: 2000, Time: time.Now()},
	}

	// 1) 盘前计划先落库（autoExecuteUserWithSlot 会复用最近未执行的盘前计划；此处单独验证 market_state）。
	planID, _ := env.app.savePreopenPlan(env.u1, decisions, state, "市场状态 neutral，总仓位上限 65%")
	// 1b) 盘前重跑生成空决策时，不得覆盖此前有效的待执行计划。
	emptyID, _ := env.app.savePreopenPlan(env.u1, nil, "bear", "空候选重跑")
	if emptyID == 0 || emptyID == planID {
		t.Fatalf("empty rerun should still be logged as a separate round: planID=%d emptyID=%d", planID, emptyID)
	}
	pending, err := env.db.User(env.u1).LatestPendingPreopenPlan()
	if err != nil || pending == nil || pending.ID != planID || len(pending.Decisions) != len(decisions) {
		t.Fatalf("empty rerun masked pending valid plan: pending=%+v err=%v wantPlan=%d", pending, err, planID)
	}
	plan, err := env.db.User(env.u1).LatestPreopenPlan()
	if err != nil || plan == nil || plan.ID != emptyID || len(plan.Decisions) != 0 {
		t.Fatalf("latest preopen round should be the empty rerun: plan=%+v err=%v wantID=%d", plan, err, emptyID)
	}
	if pending.MarketState != state {
		t.Fatalf("preopen_plans.market_state=%q, want %q", pending.MarketState, state)
	}

	// 2) 准备授权与 armed 状态并开启一轮（调用方传 tradingOpen=true，与交易时段 handler 调用一致）。
	if err := env.db.SaveMandate(env.u1, autopilot.DefaultMandate(env.u1)); err != nil {
		t.Fatalf("SaveMandate: %v", err)
	}
	now := time.Now()
	if err := env.db.SaveAutoRuntime(env.u1, &model.AutoRuntime{
		UserID: env.u1, Status: "armed", Day: now.In(chinaTZ).Format("2006-01-02"),
		DayStartEquity: 100000, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("SaveAutoRuntime: %v", err)
	}
	lease, err := env.app.autopilot.BeginRun(env.u1, "schedule", planID, true)
	if err != nil {
		t.Fatalf("BeginRun: %v", err)
	}
	if lease.MarketState != "" {
		t.Fatalf("BeginRun 后 market_state 应为空，实际 %q", lease.MarketState)
	}
	// autoExecuteUserWithSlot 在 Preview 返回 state 后写入租约，随后各结束路径统一落库。
	lease.MarketState = state
	traceID := fmt.Sprintf("T%d-replay-1044", env.u1)

	// 3) 候选证据 / 决策证据 / 自动运行记录（与 handler 相同的 helper 与参数顺序）。
	env.app.recordCandidateEvidence(env.u1, "auto", "schedule", "swing_v1", state, []strategy.Candidate{
		{Code: "sz002077", Name: "测试买入A", Price: 10, Score: 66, Setup: "趋势启动"},
		{Code: "sh603667", Name: "测试买入B", Price: 20, Score: 65, Setup: "趋势启动"},
	}, strategy.FunnelStats{Universe: 160, DataOK: 150, PriceATR: 130, Amount: 100, LimitUp: 96, Kind: 40, BearDip: 12, Ranked: 2})
	env.app.recordDecisionEvidence(env.u1, lease.RunID, traceID, "auto", "schedule", "swing_v1", state,
		decisions, decisions, nil)
	summary := fmt.Sprintf("市场=%s 决策=%d 成交=%d", lease.MarketState, len(decisions), len(trades))
	if err := env.app.autopilot.FinishRun(lease, "success", summary, "", decisions, trades, nil); err != nil {
		t.Fatalf("FinishRun success: %v", err)
	}
	if err := env.db.User(env.u1).MarkPreopenPlanExecuted(planID); err != nil {
		t.Fatalf("MarkPreopenPlanExecuted: %v", err)
	}

	// 4) 断言四类落库记录与 plan.Regime（legacy state）一致。
	runs := env.db.LoadAutoRuns(env.u1, 10)
	if len(runs) == 0 || runs[0].ID != lease.RunID {
		t.Fatalf("auto_runs 未记录本轮: %+v", runs)
	}
	run := runs[0]
	if run.Status != "success" || run.MarketState != state || run.Summary != summary {
		t.Fatalf("auto_runs 记录不一致: status=%q market_state=%q summary=%q, want success/%q/%q",
			run.Status, run.MarketState, run.Summary, state, summary)
	}
	if !strings.Contains(run.Summary, "市场="+state) || strings.Contains(run.Summary, "bear") {
		t.Fatalf("auto_runs.summary 未与 state 对齐: %q (state=%s)", run.Summary, state)
	}

	rows, err := env.db.DB().Query(`SELECT code,action,regime,gate_status,run_id FROM decisions
		WHERE kind='record' AND user_id=? AND source='schedule' AND trace_id=? ORDER BY code`, env.u1, traceID)
	if err != nil {
		t.Fatalf("查询 decisions: %v", err)
	}
	type decisionRow struct {
		code, action, regime, gateStatus string
		runID                            int64
	}
	var dRows []decisionRow
	for rows.Next() {
		var r decisionRow
		if err := rows.Scan(&r.code, &r.action, &r.regime, &r.gateStatus, &r.runID); err != nil {
			rows.Close()
			t.Fatalf("scan decisions: %v", err)
		}
		dRows = append(dRows, r)
	}
	rows.Close()
	if len(dRows) != 2 {
		t.Fatalf("decisions 买入记录=%d, want 2: %+v", len(dRows), dRows)
	}
	for _, r := range dRows {
		if r.action != "buy" || r.regime != state || r.gateStatus != "passed" || r.runID != lease.RunID {
			t.Fatalf("decisions 记录不一致: %+v, want action=buy regime=%s passed run=%d", r, state, lease.RunID)
		}
	}

	var candCount int
	if err := env.db.DB().QueryRow(`SELECT COUNT(*) FROM decisions
		WHERE kind='record' AND user_id=? AND source='schedule-cand' AND regime=?`, env.u1, state).Scan(&candCount); err != nil {
		t.Fatalf("查询候选证据: %v", err)
	}
	if candCount != 2 {
		t.Fatalf("候选证据 regime=%s 记录=%d, want 2", state, candCount)
	}

	// 盘前计划执行后 market_state 保持不变（空决策轮次仍存在，用最近有效计划核验）。
	planAfter, err := env.db.User(env.u1).LatestPreopenPlanWithDecisions()
	if err != nil || planAfter == nil || planAfter.ID != planID || planAfter.MarketState != state || !planAfter.Executed {
		t.Fatalf("preopen_plans 执行后状态异常: plan=%+v err=%v", planAfter, err)
	}

	// 5) 全局不变量：任何买入记录都不得标成 bear（本次回放买入记 sideway 而非旧口径 bear）。
	var buyRows, bearBuyRows int
	if err := env.db.DB().QueryRow(`SELECT COUNT(*), COALESCE(SUM(CASE WHEN regime='bear' THEN 1 ELSE 0 END),0)
		FROM decisions WHERE kind='record' AND user_id=? AND action='buy'`, env.u1).Scan(&buyRows, &bearBuyRows); err != nil {
		t.Fatalf("查询买入记录不变量: %v", err)
	}
	if buyRows != 2 || bearBuyRows != 0 {
		t.Fatalf("买入记录不变量失败: buys=%d bearBuys=%d", buyRows, bearBuyRows)
	}

	// 6) bear 无买入轮（skipped）：auto_runs.market_state 记 bear；该轮无买入记录/成交。
	lease2, err := env.app.autopilot.BeginRun(env.u1, "schedule", 0, true)
	if err != nil {
		t.Fatalf("BeginRun bear: %v", err)
	}
	lease2.MarketState = "bear"
	if err := env.app.autopilot.FinishRun(lease2, "skipped", "无通过授权的决策", "", nil, nil, nil); err != nil {
		t.Fatalf("FinishRun skipped: %v", err)
	}
	runs = env.db.LoadAutoRuns(env.u1, 10)
	if len(runs) < 2 || runs[0].ID != lease2.RunID || runs[0].Status != "skipped" || runs[0].MarketState != "bear" {
		t.Fatalf("bear 跳过轮 auto_runs 记录错误: %+v", runs)
	}
	var skipBuyRows int
	if err := env.db.DB().QueryRow(`SELECT COUNT(*) FROM decisions
		WHERE kind='record' AND user_id=? AND run_id=? AND action='buy'`, env.u1, lease2.RunID).Scan(&skipBuyRows); err != nil {
		t.Fatalf("查询 bear 轮买入记录: %v", err)
	}
	if skipBuyRows != 0 {
		t.Fatalf("bear 跳过轮不应出现买入记录: %d", skipBuyRows)
	}
}
