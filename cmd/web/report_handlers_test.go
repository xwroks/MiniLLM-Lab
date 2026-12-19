package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"aiguling/pkg/store"
)

func TestReportResolveRange(t *testing.T) {
	start, end, preset, err := reportResolveRange("", "", "", "2026-12-17")
	if err != nil || start != "2026-11-18" || end != "2026-12-17" || preset != "custom" {
		t.Fatalf("default range: %s %s %s %v", start, end, preset, err)
	}
	start, end, preset, err = reportResolveRange("2026-12-01", "2026-12-10", "7", "2026-12-17")
	if err != nil || start != "2026-12-01" || end != "2026-12-10" || preset != "7" {
		t.Fatalf("explicit range: %s %s %s %v", start, end, preset, err)
	}
	_, _, _, err = reportResolveRange("2026-12-10", "2026-12-01", "", "2026-12-17")
	if err == nil || !strings.Contains(err.Error(), "不能晚于") {
		t.Fatalf("expected start>end error, got %v", err)
	}
	_, _, _, err = reportResolveRange("2026/12/01", "", "", "2026-12-17")
	if err == nil {
		t.Fatal("expected invalid date error")
	}
	start, end, preset, err = reportResolveRange("", "", "all", "2026-12-17")
	if err != nil || start != "" || end != "2026-12-17" || preset != "all" {
		t.Fatalf("all preset: %s %s %s %v", start, end, preset, err)
	}
	start, end, preset, err = reportResolveRange("", "", "7", "2026-12-17")
	if err != nil || start != "2026-12-11" || end != "2026-12-17" || preset != "7" {
		t.Fatalf("7-day preset: %s %s %s %v", start, end, preset, err)
	}
	start, end, _, err = reportResolveRange("", "", "90", "2026-12-17")
	if err != nil || start != "2026-09-19" || end != "2026-12-17" {
		t.Fatalf("90-day preset: %s %s %v", start, end, err)
	}
	// 结束日期晚于今日时收敛到今日
	_, end, _, err = reportResolveRange("2026-12-01", "2099-01-01", "", "2026-12-17")
	if err != nil || end != "2026-12-17" {
		t.Fatalf("future end must clamp to today: %s %v", end, err)
	}
}

func TestReportHandlerAggregatesLedgerFlowsTrades(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "report_api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("report_owner", "h", "s", "报表用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.CreateUser("report_other", "h", "s", "其他用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	raw := db.DB()
	ledger := func(uid int64, date string, total, cash float64, pos int) {
		if _, err := raw.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json)
			VALUES(?,?,?,?,?,0,0,'[]')`, uid, date, total, cash, pos); err != nil {
			t.Fatalf("insert ledger %s: %v", date, err)
		}
	}
	trade := func(uid int64, code, side string, shares int, price, amount, commission, stamp, transfer, cost, realized float64, ts, strategy string) {
		if _, err := raw.Exec(`INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,cost_basis,realized_pnl,time,reason,actor,strategy_id)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, uid, code, "测试股", side, shares, price, amount, commission, stamp, transfer, cost, realized, ts, "测试", "ai_auto", strategy); err != nil {
			t.Fatalf("insert trade %s: %v", ts, err)
		}
	}
	// 账本：12-01 10 万 → 12-02 10.1 万 → 12-03 10.05 万（当日注资 1000）
	ledger(u.ID, "2026-12-01", 100000, 100000, 0)
	ledger(u.ID, "2026-12-02", 101000, 101000, 0)
	ledger(u.ID, "2026-12-03", 100500, 100500, 0)
	// 其他用户数据不得串入
	ledger(other.ID, "2026-12-02", 500000, 500000, 0)

	// 12-01 买入（佣金 5）；12-02 卖出盈利 500；12-03 卖出亏损 -200；12-03 一笔无成本记录的卖出
	trade(u.ID, "sh600036", "buy", 200, 50, 10000, 5, 0, 0, 0, 0, "2026-12-01T10:00:00+08:00", "swing_v2")
	trade(u.ID, "sh600036", "sell", 100, 55, 5500, 5, 2.75, 0.03, 10000, 500, "2026-12-02T10:00:00+08:00", "swing_v2")
	trade(u.ID, "sz000001", "sell", 100, 9.8, 980, 5, 0.49, 0.01, 10000, -200, "2026-12-03T10:00:00+08:00", "pulse_v1")
	trade(u.ID, "sz000002", "sell", 100, 10, 1000, 5, 0.5, 0.01, 0, 0, "2026-12-03T11:00:00+08:00", "")
	trade(other.ID, "sz000858", "buy", 100, 100, 10000, 5, 0, 0, 10000, 0, "2026-12-02T10:00:00+08:00", "swing_v2")

	if _, err := raw.Exec(`INSERT INTO cash_ledger(user_id,type,amount,balance_after,ref_type,reason,created_at) VALUES(?,?,?,?, 'fund',?,?)`,
		u.ID, "deposit", 1000, 100500, "测试注资", "2026-12-03T09:00:00+08:00"); err != nil {
		t.Fatal(err)
	}

	a := &app{db: db, uid: u.ID}
	rec := httptest.NewRecorder()
	a.handleReport(rec, httptest.NewRequest(http.MethodGet, "/api/report?start=2026-12-01&end=2026-12-03", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got reportResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v body=%s", err, rec.Body.String())
	}
	if !got.OK || !got.HasData || got.Start != "2026-12-01" || got.End != "2026-12-03" || got.DataStart != "2026-12-01" || got.DataEnd != "2026-12-03" {
		t.Fatalf("unexpected header: %+v", got)
	}
	if len(got.Daily) != 3 {
		t.Fatalf("daily len=%d", len(got.Daily))
	}
	d1, d2, d3 := got.Daily[0], got.Daily[1], got.Daily[2]
	if math.Abs(d1.DayPnL) > 1e-6 || math.Abs(d1.CumReturnPct) > 1e-6 {
		t.Fatalf("first day baseline should be zero pnl: %+v", d1)
	}
	if math.Abs(d2.DayPnL-1000) > 1e-6 || math.Abs(d2.DayRetPct-1.0) > 1e-6 {
		t.Fatalf("d2 pnl/ret wrong: %+v", d2)
	}
	if math.Abs(d3.NetFlow-1000) > 1e-6 {
		t.Fatalf("d3 net_flow=%v", d3.NetFlow)
	}
	wantPnL3 := 100500.0 - 101000.0 - 1000.0
	wantRet3 := wantPnL3 / (101000.0 + 500.0) * 100
	if math.Abs(d3.DayPnL-wantPnL3) > 1e-6 || math.Abs(d3.DayRetPct-wantRet3) > 1e-6 {
		t.Fatalf("d3 must exclude deposit: pnl=%v ret=%v want pnl=%v ret=%v", d3.DayPnL, d3.DayRetPct, wantPnL3, wantRet3)
	}
	if d2.Trades != 1 || d3.Trades != 2 || math.Abs(d2.SellAmount-5500) > 1e-6 || math.Abs(d3.SellAmount-1980) > 1e-6 {
		t.Fatalf("daily trade agg wrong: d2=%+v d3=%+v", d2, d3)
	}

	sum := got.Summary
	if math.Abs(sum.PnL-(-500)) > 1e-6 || math.Abs(sum.NetFlow-1000) > 1e-6 {
		t.Fatalf("summary pnl/net_flow wrong: %+v", sum)
	}
	if sum.StartAssets != 100000 || sum.EndAssets != 100500 || sum.BaseAssets != 100000 {
		t.Fatalf("summary assets wrong: %+v", sum)
	}
	wantCum := (1.01*(1+wantRet3/100) - 1) * 100
	if math.Abs(sum.ReturnPct-wantCum) > 1e-6 {
		t.Fatalf("summary return_pct=%v want %v", sum.ReturnPct, wantCum)
	}
	if sum.MaxDrawdownPct <= 0 || math.Abs(sum.MaxDrawdownPct-(-wantRet3)) > 1e-6 {
		t.Fatalf("max drawdown=%v want %v", sum.MaxDrawdownPct, -wantRet3)
	}
	if math.Abs(sum.RealizedPnL-300) > 1e-6 {
		t.Fatalf("realized=%v want 300", sum.RealizedPnL)
	}
	if sum.BuyCount != 1 || sum.SellCount != 3 || sum.TradeCount != 4 {
		t.Fatalf("trade counts wrong: %+v", sum)
	}
	if sum.WinSells != 1 || sum.LossSells != 1 || sum.UnpricedSells != 1 || math.Abs(sum.WinRatePct-50) > 1e-6 {
		t.Fatalf("win stats wrong: %+v", sum)
	}
	if sum.ProfitFactor == nil || math.Abs(*sum.ProfitFactor-2.5) > 1e-6 {
		t.Fatalf("profit factor=%v want 2.5", sum.ProfitFactor)
	}
	if sum.WinDays != 1 || sum.LossDays != 1 || sum.FlatDays != 1 {
		t.Fatalf("day win/loss wrong: %+v", sum)
	}
	if sum.BestDayDate != "2026-12-02" || sum.WorstDayDate != "2026-12-03" {
		t.Fatalf("best/worst day wrong: %+v", sum)
	}
	// 费用：4 笔佣金 20 + 印花税 3.74 + 过户费 0.05
	wantFees := 20 + 2.75 + 0.49 + 0.5 + 0.03 + 0.01 + 0.01
	if math.Abs(sum.FeesTotal-wantFees) > 1e-6 {
		t.Fatalf("fees=%v want %v", sum.FeesTotal, wantFees)
	}
	if len(got.Stocks) != 3 || got.Stocks[0].Code != "sh600036" || math.Abs(got.Stocks[0].RealizedPnL-500) > 1e-6 {
		t.Fatalf("stocks wrong: %+v", got.Stocks)
	}
	for _, s := range got.Stocks {
		if s.Code == "sz000858" {
			t.Fatalf("leaked other user's stock: %+v", s)
		}
	}
	if len(got.Strategies) != 3 {
		t.Fatalf("strategies=%+v", got.Strategies)
	}
	if len(got.Flows) != 1 || got.Flows[0].Label != "注资" || got.Flows[0].Signed != 1000 {
		t.Fatalf("flows wrong: %+v", got.Flows)
	}
	if len(got.Monthly) != 1 || got.Monthly[0].Month != "2026-12" || math.Abs(got.Monthly[0].PnL-(-500)) > 1e-6 || math.Abs(got.Monthly[0].ReturnPct-wantCum) > 1e-6 {
		t.Fatalf("monthly wrong: %+v", got.Monthly)
	}
}

func TestReportHandlerPresetAllAndEmptyStates(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "report_empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("report_empty", "h", "s", "空报表用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	a := &app{db: db, uid: u.ID}
	get := func(q string) reportResponse {
		rec := httptest.NewRecorder()
		a.handleReport(rec, httptest.NewRequest(http.MethodGet, "/api/report"+q, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		var got reportResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		return got
	}
	got := get("?start=2026-12-01&end=2026-12-10")
	if got.HasData || len(got.Daily) != 0 || !strings.Contains(got.Hint, "还没有账本记录") {
		t.Fatalf("empty user wrong: %+v", got)
	}
	if got.Daily == nil || got.Monthly == nil || got.Stocks == nil || got.Flows == nil {
		t.Fatalf("empty lists must serialize as [] not null: %s", got.Hint)
	}

	if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json) VALUES(?,?,?,?,0,0,0,'[]')`,
		u.ID, "2026-12-05", 100000, 100000); err != nil {
		t.Fatal(err)
	}
	got = get("?preset=all")
	if !got.HasData || got.Start != "2026-12-05" || len(got.Daily) != 1 || got.Summary.PnL != 0 {
		t.Fatalf("preset=all wrong: %+v", got)
	}
	got = get("?start=2026-11-01&end=2026-11-10")
	if got.HasData || !strings.Contains(got.Hint, "2026-12-05") {
		t.Fatalf("out-of-range hint wrong: %+v", got)
	}

	rec := httptest.NewRecorder()
	a.handleReport(rec, httptest.NewRequest(http.MethodGet, "/api/report?start=2026-12-10&end=2026-12-01", nil))
	var bad map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &bad)
	if bad["error"] == nil {
		t.Fatalf("expected error for start>end: %s", rec.Body.String())
	}
}
