package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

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
	exec(`INSERT INTO pending_orders(user_id,code,name,side,shares,limit_price,reason,status,created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		u.ID, "sh600000", "浦发银行", "buy", 100, 11.5, "挂单测试", "pending", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO fund_flows(user_id,type,amount,balance,reason,created_at) VALUES(?,?,?,?,?,?)`,
		u.ID, "deposit", 100000, 100000, "初始入金", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO decision_logs(user_id,date,code,name,action,shares,price,score,mode,executed,status,reason,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, today, "sh600000", "浦发银行", "buy", 1000, 10, 0.8, "advise", 1, "ok", "测试决策", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO ai_traces(user_id,date,model,mode,rounds,prompt_chars,out_tokens,cost_usd,latency_ms,fallback,summary,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, today, "test-model", "advise", 2, 1200, 300, 0.01, 800, "", "测试调用", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO auto_runtime(user_id,status,updated_at) VALUES(?,?,?)`, u.ID, "armed", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES(?,?,?,?,?,?)`, "sh600000", "浦发银行", "main", 0.1, 0, "normal")
	exec(`INSERT INTO daily_bars(code,date,open,high,low,close,volume,amount,adj_factor,source) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		"sh600000", today, 10, 12, 9.8, 12, 1000, 12000, 1, "test")
	exec(`INSERT INTO trading_calendar(date,is_open,note) VALUES(?,?,?)`, today, 1, "测试交易日")
	exec(`INSERT INTO corporate_actions(code,ex_date,type,cash_per_share,share_ratio) VALUES(?,?,?,?,?)`, "sh600000", today, "cash", 0.1, 0)
	exec(`INSERT INTO daily_rankings(date,user_id,equity,prev_equity,net_flow,day_pnl,day_return,trades_count,rank,abnormal) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		today, u.ID, 102000, 100000, 0, 2000, 2, 1, 1, 0)
	exec(`INSERT INTO audit_logs(user_id,"user",action,detail,created_at) VALUES(?,?,?,?,?)`,
		u.ID, "admin", "test_action", "测试审计", now.Format("2006-01-02 15:04:05"))
	exec(`INSERT INTO system_logs(user_id,category,level,source,message,created_at) VALUES(?,?,?,?,?,?)`,
		0, "system", "error", "test", "测试错误", now.Format("2006-01-02 15:04:05"))

	dash := db.AdminOpsDashboard(today, now)
	if dash["members"].(int) != 1 || dash["today_trades"].(int) != 1 || dash["equity"].(float64) != 102000 {
		t.Fatalf("unexpected dashboard: %#v", dash)
	}
	market := db.AdminOpsMarket()
	if market["codes"].(int) != 1 || market["bars"].(int) != 1 || len(market["stocks"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected market: %#v", market)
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
