package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// 构造 v2 单账户库，验证迁移后余额、持仓、流水逐笔对账
func TestMigrateV2Reconcile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v2.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	ddl := []string{
		`CREATE TABLE accounts(id INTEGER PRIMARY KEY, cash REAL, total_cost REAL, invested_capital REAL, created_at TEXT, updated_at TEXT)`,
		`CREATE TABLE positions(id INTEGER PRIMARY KEY, code TEXT, name TEXT, shares INTEGER, avg_cost REAL, buy_date TEXT)`,
		`CREATE TABLE trades(id INTEGER PRIMARY KEY, code TEXT, name TEXT, side TEXT, shares INTEGER, price REAL, amount REAL, commission REAL, stamp_tax REAL, reason TEXT, time TEXT)`,
		`INSERT INTO accounts(id,cash,total_cost,invested_capital,created_at,updated_at) VALUES(1,12345.67,8000,50000,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`,
		`INSERT INTO positions(id,code,name,shares,avg_cost,buy_date) VALUES(1,'sh600036','招商银行',200,40,'2026-01-02')`,
		`INSERT INTO trades(id,code,name,side,shares,price,amount,commission,stamp_tax,reason,time) VALUES(1,'sh600036','招商银行','buy',200,40,8000,5,0,'建仓','2026-01-02T10:00:00Z')`,
	}
	for _, q := range ddl {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("seed %s: %v", q[:40], err)
		}
	}
	raw.Close()

	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatalf("open/migrate: %v", err)
	}
	defer db.Close()

	acct, err := db.User(1).LoadAccount()
	if err != nil {
		t.Fatalf("load account: %v", err)
	}
	if acct.Cash != 12345.67 || acct.TotalCost != 8000 || acct.InvestedCapital != 50000 {
		t.Fatalf("account mismatch: %+v", acct)
	}
	if len(acct.Positions) != 1 || acct.Positions[0].Code != "sh600036" || acct.Positions[0].Shares != 200 || acct.Positions[0].AvgCost != 40 {
		t.Fatalf("position mismatch: %+v", acct.Positions)
	}
	var cnt int
	var code string
	var shares int
	if err := db.db.QueryRow(`SELECT COUNT(*), code, shares FROM trades WHERE user_id=1 GROUP BY code`).Scan(&cnt, &code, &shares); err != nil {
		t.Fatalf("trades: %v", err)
	}
	if cnt != 1 || code != "sh600036" || shares != 200 {
		t.Fatalf("trade mismatch: cnt=%d code=%s shares=%d", cnt, code, shares)
	}
}
