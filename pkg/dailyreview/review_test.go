package dailyreview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestBuildDailyReviewFull(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "review_build.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("review_u", "h", "s", "复盘用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	uid := u.ID
	date, prevDate, nextDate := "2026-12-17", "2026-12-16", "2026-12-18"
	_ = db.SetCalendar(date, true, "")
	_ = db.SetCalendar(nextDate, true, "")

	us := db.User(uid)
	prevAcct := &model.Account{Cash: 100000, InvestedCapital: 100000, Positions: []model.Position{}}
	if err := us.SaveAccount(prevAcct); err != nil {
		t.Fatal(err)
	}
	if err := us.RecordDayAt(prevAcct, prevDate, 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	curAcct := &model.Account{Cash: 81500, InvestedCapital: 100000, Positions: []model.Position{{
		Code: "sh600036", Name: "招商银行", Shares: 1000, AvgCost: 19.5, CurrentPrice: 20,
		MarketValue: 20000, Profit: 500, ProfitPct: 0.025, BuyDate: "2026-12-10",
		TodayBuyShares: 200, TodayBuyDate: date,
	}}}
	if err := us.SaveAccount(curAcct); err != nil {
		t.Fatal(err)
	}
	if err := us.RecordDayAt(curAcct, date, 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveMarketDaily(store.MarketDailyStat{Date: prevDate, Up: 2000, Down: 2800, Flat: 200, LimitUp: 40, LimitDown: 8, Broken: 20, Amount: 8e11, Temperature: 45}); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveMarketDaily(store.MarketDailyStat{Date: date, Up: 3000, Down: 1800, Flat: 100, LimitUp: 80, LimitDown: 2, Broken: 12, Amount: 9e11, Temperature: 68}); err != nil {
		t.Fatal(err)
	}
	if err := us.AppendDecisions([]model.DecisionLog{
		{Date: date, Code: "sh600036", Name: "招商银行", Action: "buy", Shares: 200, Price: 20, Score: 88, Reason: "趋势突破", Executed: true, Mode: "auto", Status: "executed", CreatedAt: time.Date(2026, 12, 17, 10, 12, 0, 0, cst)},
		{Date: date, Code: "sz000001", Name: "平安银行", Action: "sell", Shares: 100, Price: 11, Score: 61, Reason: "止盈", Executed: false, Mode: "auto", Status: "rejected", CreatedAt: time.Date(2026, 12, 17, 14, 5, 0, 0, cst)},
	}); err != nil {
		t.Fatal(err)
	}
	if err := us.AppendPreopenPlan(&model.PreopenPlan{Date: date, MarketState: "中性", Summary: "盘前计划", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := db.AppendAITrace(&model.AITrace{UserID: uid, Date: date, Model: "deepseek-v4.1-flash", Mode: "auto", OutTokens: 321, CostUSD: 0.012, LatencyMS: 1200, Summary: "模型总结：趋势偏强"}); err != nil {
		t.Fatal(err)
	}
	raw := db.DB()
	if _, err := raw.Exec(`INSERT INTO events(namespace,kind,user_id,category,level,source_id,summary,detail,created_at) VALUES('system','system',?,?,?,?,?,?,?)`,
		uid, "system", "error", "loop", "测试错误日志", "", "2026-12-17 10:00:00"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,cost_basis,realized_pnl,time,reason,actor,strategy_id)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, uid, "sh600036", "招商银行", "buy", 200, 20, 4000, 5, 0, 0.02, 0, 0, "2026-12-17T10:13:00+08:00", "买入", "ai_auto", "swing_v2"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,cost_basis,realized_pnl,time,reason,actor,strategy_id)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, uid, "sz000001", "平安银行", "sell", 100, 11, 1100, 5, 0.55, 0.01, 1000, 500, "2026-12-17T14:06:00+08:00", "止盈", "ai_auto", "swing_v2"); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO decisions(kind,user_id,date,ts,code,name,action,source,gate_status,gate_reason,created_at)
		VALUES('record',?,?,?,?,?,?,?,?,?,?)`, uid, date, "2026-12-17T14:05:00+08:00", "sz000001", "平安银行", "sell", "auto", "rejected", "T+1 可卖不足", "2026-12-17T14:05:00+08:00"); err != nil {
		t.Fatal(err)
	}

	if _, err := raw.Exec(`INSERT INTO market_daily(trade_date,code,name,close,prev_close,pct,amount) VALUES(?,?,?,?,?,?,?)`,
		date, "sh600036", "招商银行", 20, 19.8, 1.0, 1e9); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO market_daily(trade_date,code,name,close,prev_close,pct,amount) VALUES(?,?,?,?,?,?,?)`,
		date, "sz000001", "平安银行", 11, 10.95, 0.5, 1e9); err != nil {
		t.Fatal(err)
	}
	// 同一标的重复卖出计划应去重，只保留一条代表决策
	if err := us.AppendDecisions([]model.DecisionLog{
		{Date: date, Code: "sz000001", Name: "平安银行", Action: "sell", Shares: 100, Price: 11, Executed: false, Mode: "auto", Status: "planned", CreatedAt: time.Date(2026, 12, 17, 9, 15, 0, 0, cst)},
	}); err != nil {
		t.Fatal(err)
	}

	rv, err := Build(db, uid, date, Options{IndexCode: "sh000300", MinPositions: 2, MaxPositions: 6, Now: time.Date(2026, 12, 17, 15, 36, 0, 0, cst), Trigger: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if rv.Status != "complete" || rv.NextTradingDate != nextDate {
		t.Fatalf("header mismatch: status=%s next=%s", rv.Status, rv.NextTradingDate)
	}
	if rv.Trading.TotalAssets != 101500 || rv.Trading.PrevAssets != 100000 || rv.Trading.DayPnL != 1500 || rv.Trading.DayRetPct != 1.5 {
		t.Fatalf("trading mismatch: %+v", rv.Trading)
	}
	if rv.Trading.TradeCount != 2 || rv.Trading.BuyCount != 1 || rv.Trading.SellCount != 1 || rv.Trading.RealizedPnL != 500 || rv.Trading.WinSells != 1 || rv.Trading.WinRatePct != 100 {
		t.Fatalf("trade metrics mismatch: %+v", rv.Trading)
	}
	if len(rv.Trading.Positions) != 1 || rv.Trading.Positions[0].ProfitPct != 2.5 || rv.Trading.Positions[0].SellableNext != 1000 || rv.Trading.Positions[0].TodayBuyShares != 200 {
		t.Fatalf("position snapshot mismatch: %+v", rv.Trading.Positions)
	}
	if rv.Decisions.Total != 3 || rv.Decisions.Executed != 1 || rv.Decisions.PreopenRounds != 1 || rv.Decisions.Rejected != 1 || rv.Decisions.TopRejects == nil || len(rv.Decisions.TopRejects) != 1 {
		t.Fatalf("decision review mismatch: %+v", rv.Decisions)
	}
	if rv.Data.Traces != 1 || rv.Data.TraceTokens != 321 || len(rv.Data.TraceModels) != 1 || rv.Data.TraceLatencyAvg != 1200 || rv.Logs.Errors != 1 {
		t.Fatalf("data/logs mismatch: %+v %+v", rv.Data, rv.Logs)
	}
	if rv.Data.EqualWeightCount != 2 || rv.Data.EqualWeightPct != 0.75 || len(rv.Data.DataGaps) != 0 {
		t.Fatalf("equal-weight fallback mismatch: %+v", rv.Data)
	}
	// 决策去重：sz000001 sell 两条重复流水只保留一条代表
	sellCount := 0
	for _, d := range rv.Decisions.TopDecisions {
		if d.Code == "sz000001" && d.Action == "sell" {
			sellCount++
		}
	}
	if sellCount != 1 {
		t.Fatalf("expected deduped sell decision, got %d: %+v", sellCount, rv.Decisions.TopDecisions)
	}
	if rv.Assessment.Bias != "bull" || rv.Assessment.BiasLabel != "偏多" || rv.Assessment.Score < 60 || rv.Assessment.RiskLevel != "low" {
		t.Fatalf("assessment mismatch: %+v", rv.Assessment)
	}
	joined := strings.Join(rv.Assessment.Constraints, "；")
	if !strings.Contains(joined, "T+1") || !strings.Contains(joined, "200") || !strings.Contains(joined, "1000") {
		t.Fatalf("T+1 constraint missing: %s", joined)
	}
	if len(rv.Assessment.Sellable) != 1 || rv.Assessment.Sellable[0].TodayBuy != 200 {
		t.Fatalf("sellable mismatch: %+v", rv.Assessment.Sellable)
	}
	if !strings.Contains(rv.PriorContext, "复盘交易日：2026-12-17") || !strings.Contains(rv.PriorContext, "先导支撑") || !strings.Contains(rv.PriorContext, "偏多") {
		t.Fatalf("prior context incomplete:\n%s", rv.PriorContext)
	}
	if len(rv.PriorContext) > 4000 {
		t.Fatalf("prior context too long: %d", len(rv.PriorContext))
	}
}

func TestBuildDailyReviewPartialData(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "review_partial.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("partial_u", "h", "s", "缺数用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	_ = db.SetCalendar("2026-12-18", true, "")
	rv, err := Build(db, u.ID, "2026-12-17", Options{Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if rv.Status != "partial" || len(rv.Data.DataGaps) < 2 {
		t.Fatalf("expected partial with gaps, got status=%s gaps=%v", rv.Status, rv.Data.DataGaps)
	}
	if rv.Assessment.Score != 50 || rv.Assessment.Bias != "neutral" || rv.Assessment.Confidence > 50 {
		t.Fatalf("degraded assessment wrong: %+v", rv.Assessment)
	}
	if rv.NextTradingDate != "2026-12-18" {
		t.Fatalf("next trading date=%s", rv.NextTradingDate)
	}
}

func TestBuildPriorContextFallback(t *testing.T) {
	rv := &model.DailyReview{
		Date: "2026-12-17", NextTradingDate: "2026-12-18", Status: "complete",
		Trading:    model.TradingReview{TotalAssets: 100000, DayPnL: 100, DayRetPct: 0.1},
		Decisions:  model.DecisionReview{Total: 2, Executed: 1},
		Assessment: model.NextDayAssessment{BiasLabel: "震荡", Score: 50, RiskLabel: "中", Constraints: []string{"T+1：下一交易日可卖"}, ActionPlan: []string{"观察开盘强度"}},
	}
	ctx := BuildPriorContext(rv)
	if !strings.Contains(ctx, "震荡") || !strings.Contains(ctx, "观察开盘强度") || !strings.Contains(ctx, "不是必须照搬") {
		t.Fatalf("unexpected context: %s", ctx)
	}
}
