package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestAdminOpsOverviewAggregatesRangeAndCoverage(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "overview.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	u, err := db.CreateUser("overview_member", "h", "s", "概览会员", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	today := now.Format("2006-01-02")
	st := db.User(u.ID)
	if err := st.SaveAccount(&model.Account{
		Cash: 90000, TotalCost: 10000, InvestedCapital: 100000, InitialCapital: 100000,
		CreatedAt: now, UpdatedAt: now,
		Positions: []model.Position{{Code: "sh600000", Name: "浦发银行", Shares: 1000, AvgCost: 10, CurrentPrice: 12, MarketValue: 12000, Profit: 2000, ProfitPct: 20, BuyDate: today}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.AppendTrades([]model.Trade{{Code: "sh600000", Name: "浦发银行", Side: "buy", Shares: 1000, Price: 10, Amount: 10000, Commission: 5, StampTax: 0, Reason: "测试", Time: now}}); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.DB().Exec(q, args...); err != nil {
			t.Fatalf("exec %s: %v", q, err)
		}
	}
	exec(`INSERT INTO decisions(kind,user_id,date,code,name,action,shares,price,score,mode,executed,status,reason,created_at) VALUES('log',?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, today, "sh600000", "浦发银行", "buy", 1000, 10, 0.8, "advise", 1, "ok", "测试决策", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO events(namespace,kind,user_id,title,status,source_id,detail,summary,created_at) VALUES('system','login',?,?,'success',?,'','',?)`,
		u.ID, u.Username, "127.0.0.1", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json) VALUES(?,?,?,?,?,?,?,?)`,
		u.ID, today, 102000, 90000, 1, 2000, 2, "[]")
	exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES(?,?,?,?,?,?)`, "sh600000", "浦发银行", "main", 0.1, 0, "normal")
	exec(`INSERT INTO market_daily(code,trade_date,open,high,low,close,volume,amount,adj_factor,source) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		"sh600000", today, 10, 12, 9.8, 12, 1000, 12000, 1, "test")
	exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,flag,data_json,created_at,updated_at) VALUES('read.calendar',0,?,'','',1,?,?,?)`, today, `{"note":"测试交易日"}`, now.Format(time.RFC3339), now.Format(time.RFC3339))

	overview := db.AdminOpsOverview("7d", 7, today, now)
	kpis, ok := overview["kpis"].(map[string]any)
	if !ok {
		t.Fatalf("missing kpis: %#v", overview)
	}
	if kpis["members"].(int) != 1 || kpis["active_accounts"].(int) != 1 || kpis["daily_active"].(int) != 1 {
		t.Fatalf("unexpected member/active kpis: %#v", kpis)
	}
	if kpis["equity"].(float64) != 102000 || kpis["today_trades"].(int) != 1 || kpis["today_decisions"].(int) != 1 {
		t.Fatalf("unexpected value kpis: %#v", kpis)
	}
	trends, ok := overview["trends"].([]map[string]any)
	if !ok || len(trends) != 7 {
		t.Fatalf("unexpected trends: %#v", overview["trends"])
	}
	if trends[len(trends)-1]["date"].(string) != today || trends[len(trends)-1]["daily_active"].(int) != 1 {
		t.Fatalf("unexpected last trend: %#v", trends[len(trends)-1])
	}
	freshness, ok := overview["freshness"].(map[string]any)
	if !ok || freshness["snapshot_users_today"].(int) != 1 || freshness["snapshot_coverage_pct"].(float64) != 100 {
		t.Fatalf("unexpected freshness: %#v", freshness)
	}
}

func TestAdminOpsOverviewLeavesMissingEquityNull(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "overview_null.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	u, err := db.CreateUser("overview_null_member", "h", "s", "快照缺失会员", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	today := "2026-12-09"
	now := time.Date(2026, 12, 9, 9, 0, 0, 0, time.Local)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.DB().Exec(q, args...); err != nil {
			t.Fatalf("exec %s: %v", q, err)
		}
	}
	exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json) VALUES(?,?,?,?,?,?,?,?)`,
		u.ID, "2026-12-08", 102000, 90000, 1, 2000, 2, "[]")

	overview := db.AdminOpsOverview("7d", 7, today, now)
	trends := overview["trends"].([]map[string]any)
	last := trends[len(trends)-1]
	if last["date"].(string) != today {
		t.Fatalf("unexpected last date: %#v", last)
	}
	if last["equity"] != nil || last["cash"] != nil || last["positions_value"] != nil {
		t.Fatalf("missing snapshot must be null, got %#v", last)
	}
	if last["snapshot_users"].(int) != 0 {
		t.Fatalf("missing snapshot users must be 0, got %#v", last)
	}
	var prior map[string]any
	for _, row := range trends {
		if row["date"].(string) == "2026-12-08" {
			prior = row
			break
		}
	}
	if prior == nil || prior["equity"].(float64) != 102000 || prior["snapshot_users"].(int) != 1 {
		t.Fatalf("unexpected prior snapshot: %#v", prior)
	}
	freshness := overview["freshness"].(map[string]any)
	if freshness["snapshot_users_today"].(int) != 0 || freshness["snapshot_coverage_pct"].(float64) != 0 {
		t.Fatalf("unexpected freshness: %#v", freshness)
	}
}

func TestAdminOpsQueriesReturnGameData(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "admin_ops.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	u, err := db.CreateUser("ops_member", "h", "s", "运营会员", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	today := now.Format("2006-01-02")
	st := db.User(u.ID)
	if err := st.SaveAccount(&model.Account{
		Cash: 90000, TotalCost: 10000, InvestedCapital: 100000, InitialCapital: 100000,
		CreatedAt: now, UpdatedAt: now,
		Positions: []model.Position{{Code: "sh600000", Name: "浦发银行", Shares: 1000, AvgCost: 10, CurrentPrice: 12, MarketValue: 12000, Profit: 2000, ProfitPct: 20, BuyDate: today}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.AppendTrades([]model.Trade{{Code: "sh600000", Name: "浦发银行", Side: "buy", Shares: 1000, Price: 10, Amount: 10000, Commission: 5, StampTax: 0, Reason: "测试", Time: now}}); err != nil {
		t.Fatal(err)
	}

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.DB().Exec(q, args...); err != nil {
			t.Fatalf("exec %s: %v", q, err)
		}
	}
	exec(`INSERT INTO orders(user_id,actor,code,name,side,action,order_type,shares,limit_price,status,reason,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, "human", "sh600000", "浦发银行", "buy", "open", "limit", 100, 11.5, "submitted", "挂单测试", now.Format(time.RFC3339), now.Format(time.RFC3339))
	exec(`INSERT INTO cash_ledger(user_id,type,amount,balance_after,ref_type,reason,created_at) VALUES(?,?,?,?, 'fund',?,?)`,
		u.ID, "deposit", 100000, 100000, "初始入金", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO decisions(kind,user_id,date,code,name,action,shares,price,score,mode,executed,status,reason,created_at) VALUES('log',?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, today, "sh600000", "浦发银行", "buy", 1000, 10, 0.8, "advise", 1, "ok", "测试决策", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO ai_runs(record_type,user_id,date,model,mode,rounds,prompt_chars,out_tokens,cost_usd,latency_ms,fallback,summary,created_at) VALUES('trace',?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, today, "test-model", "advise", 2, 1200, 300, 0.01, 800, "", "测试调用", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO auto_state(user_id,status,updated_at) VALUES(?,?,?)`, u.ID, "armed", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES(?,?,?,?,?,?)`, "sh600000", "浦发银行", "main", 0.1, 0, "normal")
	exec(`INSERT INTO market_daily(code,trade_date,open,high,low,close,volume,amount,adj_factor,source) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		"sh600000", today, 10, 12, 9.8, 12, 1000, 12000, 1, "test")
	exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,flag,data_json,created_at,updated_at) VALUES('read.calendar',0,?,'','',1,?,?,?)`, today, `{"note":"测试交易日"}`, now.Format(time.RFC3339), now.Format(time.RFC3339))
	exec(`INSERT INTO corporate_actions(code,ex_date,type,cash_per_share,share_ratio) VALUES(?,?,?,?,?)`, "sh600000", today, "cash", 0.1, 0)
	exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,net_flow,day_return,rank_day_pnl,trades_count,rank,abnormal) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, today, 102000, 0, 0, 2000, 0.02, "[]", 100000, 0, 2, 2000, 1, 1, 0)
	exec(`INSERT INTO audit_logs(user_id,"user",action,detail,created_at) VALUES(?,?,?,?,?)`,
		u.ID, "admin", "test_action", "测试审计", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO events(namespace,kind,user_id,category,level,source_id,summary,created_at) VALUES('system','system',?,?,?,?,?,?)`,
		0, "system", "error", "test", "测试错误", now.Format("2006-01-02 15:04:05"))

	dash := db.AdminOpsDashboard(today, now)
	if dash["members"].(int) != 1 || dash["today_trades"].(int) != 1 || dash["equity"].(float64) != 102000 {
		t.Fatalf("unexpected dashboard: %#v", dash)
	}
	market := db.AdminOpsMarket()
	if market["codes"].(int) != 1 || market["bars"].(int) != 1 || len(market["stocks"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected market: %#v", market)
	}
	if market["snapshot_latest"].(string) != "" || market["snapshot_days"].(int) != 0 {
		t.Fatalf("snapshot should be empty: %#v", market)
	}
	if _, err := db.SaveMarketSnapshot(today, []MarketSnapshotRow{{Code: "sh600000", Name: "浦发银行", Close: 10.1, PrevClose: 10.0, Pct: 1.0}}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SaveSourceAudit([]SourceAuditRow{{Date: today, Code: "sh600000", Field: "close", Ours: 10.1, Theirs: 10.0, Diff: 0.01}}); err != nil {
		t.Fatal(err)
	}
	market = db.AdminOpsMarket()
	if market["snapshot_latest"].(string) != today || market["snapshot_days"].(int) != 1 ||
		market["audit_codes"].(int) != 1 || market["audit_rows"].(int) != 1 {
		t.Fatalf("snapshot summary missing: %#v", market)
	}
	trading := db.AdminOpsTrading(today, now)
	if len(trading["trades"].([]map[string]any)) != 1 || len(trading["orders"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected trading: %#v", trading)
	}
	ai := db.AdminOpsAI(today)
	if len(ai["runtime"].([]map[string]any)) != 1 || len(ai["decisions"].([]map[string]any)) != 1 || len(ai["traces"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected ai: %#v", ai)
	}
	rank := db.AdminOpsRankings()
	if rank["latest_date"].(string) != today || rank["participants"].(int) != 1 {
		t.Fatalf("unexpected rankings: %#v", rank)
	}
	audit := db.AdminOpsAudit("测试", "test_action", 1, 10)
	if audit["total"].(int) != 1 || len(audit["rows"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected audit: %#v", audit)
	}
}
