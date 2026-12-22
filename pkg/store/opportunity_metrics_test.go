package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestOpportunityMetrics(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "opp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("opp_u", "h", "s", "机会成本用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	us := db.User(u.ID)
	day := time.Date(2026, 12, 21, 10, 0, 0, 0, time.Local)
	tx, err := db.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	// 1) 已成交 AI 买单
	filled := &model.Order{Code: "sz000001", Name: "平安银行", Side: "buy", Action: "open", OrderType: "market",
		Shares: 200, FilledShares: 200, AvgFillPrice: 10, Status: "filled", Actor: "ai_auto", StrategyID: "swing_v1",
		CreatedAt: day, UpdatedAt: day}
	if err := us.insertOrderRow(tx, filled, day); err != nil {
		t.Fatal(err)
	}
	// 2) 信号失效撤单的限价 AI 买单（未成交），参考价=信号价10.00，次日收盘10.50
	missed := &model.Order{Code: "sh600000", Name: "浦发银行", Side: "buy", Action: "open", OrderType: "limit",
		Shares: 300, LimitPrice: 9.8, Status: "canceled", Actor: "ai_auto", StrategyID: "swing_v1",
		RiskJSON: `{"signal_price":10}`, CreatedAt: day, UpdatedAt: day}
	if err := us.insertOrderRow(tx, missed, day); err != nil {
		t.Fatal(err)
	}
	if err := insertOrderEventRow(tx, missed.ID, "submitted", "canceled", "信号失效撤单：最新决策不再包含该标买入信号", day); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json) VALUES
		(?,?,?,?,?,?,?,?),(?,?,?,?,?,?,?,?)`, u.ID, "2026-12-21", 100000, 100000, 0, 0, 0, "[]", u.ID, "2026-12-22", 100000, 50000, 1, 0, 0, "[]"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`INSERT INTO market_daily(code,trade_date,open,high,low,close,volume,amount,adj_factor,source) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		"sh600000", "2026-12-22", 10.1, 10.6, 10.0, 10.5, 1000, 10000, 1, "test"); err != nil {
		t.Fatal(err)
	}
	got := us.OpportunityMetrics("2026-12-21", "2026-12-22")
	if got.TotalOrders != 2 || got.FilledOrders != 1 || got.UnfilledRatePct != 50 {
		t.Fatalf("orders metrics mismatch: %+v", got)
	}
	if got.SignalCancelOrders != 1 || got.SignalCancelRatePct != 50 {
		t.Fatalf("signal cancel metrics mismatch: %+v", got)
	}
	if got.LedgerDays != 2 || got.IdleDays != 1 || got.IdleDaysPct != 50 {
		t.Fatalf("idle metrics mismatch: %+v", got)
	}
	if got.MissedBuyOrders != 1 || got.MissedFollowReturnPct != 5 {
		t.Fatalf("missed follow return mismatch: %+v", got)
	}
}
