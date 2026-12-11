package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAttributionReportAggregatesActorAndCode(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "attr.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("attr_user", "h", "s", "attr_user", "", "member")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Format(time.RFC3339)
	_, err = db.DB().Exec(`INSERT INTO trades
		(user_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,cost_basis,realized_pnl,reason,actor,strategy_id,time)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?),
		       (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.ID, "sh600000", "浦发银行", "buy", 100, 10, 1000, 5, 0, 0.01, 0, 0, "建仓", "ai_auto", "trend", now,
		u.ID, "sh600000", "浦发银行", "sell", 100, 11, 1100, 5, 0.55, 0.01, 1005.01, 89.43, "止盈", "ai_auto", "trend", now)
	if err != nil {
		t.Fatal(err)
	}
	report, err := db.Attribution(u.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Summary) != 1 {
		t.Fatalf("summary=%+v", report.Summary)
	}
	r := report.Summary[0]
	if r.Actor != "ai_auto" || r.StrategyID != "trend" {
		t.Fatalf("row=%+v", r)
	}
	if r.Trades != 2 || r.SellTrades != 1 || r.WinTrades != 1 {
		t.Fatalf("counts=%+v", r)
	}
	if r.RealizedPnL < 89 || r.RealizedPnL > 90 {
		t.Fatalf("realized=%.4f", r.RealizedPnL)
	}
	if r.WinRate != 100 {
		t.Fatalf("winrate=%.2f", r.WinRate)
	}
	if len(report.ByCode) != 1 || report.ByCode[0].Code != "sh600000" {
		t.Fatalf("by_code=%+v", report.ByCode)
	}
	if report.Totals.Trades != 2 || report.Totals.RealizedPnL < 89 {
		t.Fatalf("totals=%+v", report.Totals)
	}
}
