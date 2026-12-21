package store

import (
	"testing"
	"time"
)

func TestAdminDecisionEffectUsesDecisionDate(t *testing.T) {
	db, _ := openV46TestDB(t)
	now := time.Now().Format(time.RFC3339)
	if _, err := db.db.Exec(`INSERT INTO decisions(kind,user_id,date,ts,code,name,action,shares,price,status,executed,created_at)
		VALUES('log',1,'2026-12-01','09:35','sh600519','贵州茅台','buy',100,100,'executed',1,?)`, now); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		date  string
		close float64
	}{
		{"2026-12-02", 110},
		{"2026-12-04", 120},
		{"2026-12-08", 130},
	} {
		if _, err := db.db.Exec(`INSERT INTO market_daily(trade_date,code,name,open,high,low,close,prev_close,pct,volume,amount,adj_factor,source,total_cap,float_cap,turnover,pe,industry)
			VALUES(?, 'sh600519','贵州茅台',?,?,?,?,100,0,0,0,1,'test',0,0,0,0,'')`, row.date, row.close, row.close, row.close, row.close); err != nil {
			t.Fatal(err)
		}
	}
	rows := db.AdminDecisionEffect(10)
	if len(rows) != 1 {
		t.Fatalf("AdminDecisionEffect rows=%d want 1", len(rows))
	}
	if got := rows[0]["c1_ret"]; got == nil {
		t.Fatalf("missing c1_ret: %+v", rows[0])
	}
}

func TestAdminRankCenterReviewsAndAnomalies(t *testing.T) {
	db, _ := openV46TestDB(t)
	if _, err := db.db.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank_day_pnl,day_return,trades_count,rank,abnormal)
		VALUES(1,'2026-12-01',100000,100000,0,0,0,'[]',100000,0,0,0,1,1)`); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveRankReview("2026-12-01", 1, "", "reviewed", "核对通过", "admin"); err != nil {
		t.Fatalf("SaveRankReview: %v", err)
	}
	out := db.AdminRankCenter("2026-12-01")
	anomalies, _ := out["anomalies"].([]map[string]any)
	if len(anomalies) != 1 {
		t.Fatalf("anomalies=%d want 1", len(anomalies))
	}
	if got := anomalies[0]["review_status"]; got != "reviewed" {
		t.Fatalf("review_status=%v want reviewed", got)
	}
	if got := anomalies[0]["review_note"]; got != "核对通过" {
		t.Fatalf("review_note=%v want 核对通过", got)
	}
	reviews, _ := out["reviews"].([]map[string]any)
	if len(reviews) != 1 {
		t.Fatalf("reviews=%d want 1", len(reviews))
	}
	if got := reviews[0]["note"]; got != "核对通过" {
		t.Fatalf("review note=%v want 核对通过", got)
	}
	if got := reviews[0]["reviewed_by"]; got != "admin" {
		t.Fatalf("reviewed_by=%v want admin", got)
	}
}