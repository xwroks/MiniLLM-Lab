package arena

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/store"
)

// 3 个账户构造已知收益，验证排序、出入金不放大收益、并列时交易少者在前
func TestSettleThreeAccountsReconcile(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "rank.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ids := make([]int64, 3)
	for i, name := range []string{"qa_a", "qa_b", "qa_c"} {
		u, err := db.CreateUser(name, "x", "s", name, "a1", "user")
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = u.ID
	}
	// 管理员即使有账户余额，也不应进入榜单或生成账本。
	admin, err := db.CreateUser("qa_admin", "x", "s", "qa_admin", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`UPDATE accounts SET cash=200000 WHERE user_id=?`, admin.ID); err != nil {
		t.Fatal(err)
	}
	// 昨日基准均为 10 万
	for _, id := range ids {
		if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json)
			VALUES(?, '2026-12-02', 100000, 100000, 0, 0, 0, '[]')`, id); err != nil {
			t.Fatal(err)
		}
	}
	// A：+10%；B：入金 5 万后 +5%（Dietz 分母 12.5 万，权益 15.625 万）；C：+5%，1 笔交易
	setCash := func(id int64, cash float64) {
		if _, err := db.DB().Exec(`UPDATE accounts SET cash=? WHERE user_id=?`, cash, id); err != nil {
			t.Fatal(err)
		}
	}
	setCash(ids[0], 110000)
	setCash(ids[1], 156250)
	setCash(ids[2], 105000)
	if _, err := db.DB().Exec(`INSERT INTO cash_ledger(user_id,type,amount,balance_after,ref_type,reason,created_at)
		VALUES(?, 'deposit', 50000, 156250, 'fund', 'qa', '2026-12-03T09:00:00+08:00')`, ids[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,reason,time)
		VALUES(?, 'sh600036', '招商银行', 'buy', 100, 40, 4000, 5, 0, 'qa', '2026-12-03T10:00:00+08:00')`, ids[2]); err != nil {
		t.Fatal(err)
	}

	e := New(db, nil, config.DefaultConfig())
	rows, err := e.Settle("2026-12-03")
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows=%d want 3", len(rows))
	}
	for _, row := range rows {
		if row.UserID == admin.ID {
			t.Fatal("admin must not appear in rankings")
		}
	}
	var adminLedger int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM ledger WHERE user_id=? AND date='2026-12-03'`, admin.ID).Scan(&adminLedger); err != nil {
		t.Fatal(err)
	}
	if adminLedger != 0 {
		t.Fatalf("admin ledger rows=%d, want 0", adminLedger)
	}
	// 榜单指标应写入结算日账本同一行，历史日期结算也必须写到传入日期。
	for _, id := range ids {
		var rank int
		if err := db.DB().QueryRow(`SELECT rank FROM ledger WHERE user_id=? AND date='2026-12-03'`, id).Scan(&rank); err != nil || rank <= 0 {
			t.Fatalf("user %d ledger ranking missing: rank=%d err=%v", id, rank, err)
		}
	}
	// A 10% 第一
	if rows[0].UserID != ids[0] || !near(rows[0].DayReturn, 10) {
		t.Fatalf("rank1=%+v", rows[0])
	}
	// B 5% 且入金未被算作收益
	if rows[1].UserID != ids[1] || !near(rows[1].DayReturn, 5) || rows[1].NetFlow != 50000 {
		t.Fatalf("rank2=%+v", rows[1])
	}
	// C 5%，但交易 1 笔，并列应排在 B 后
	if rows[2].UserID != ids[2] || !near(rows[2].DayReturn, 5) {
		t.Fatalf("rank3=%+v", rows[2])
	}
	if rows[1].Trades != 0 || rows[2].Trades != 1 {
		t.Fatalf("tie-break trades: b=%d c=%d", rows[1].Trades, rows[2].Trades)
	}
}

func near(a, b float64) bool {
	d := a - b
	return d < 1e-6 && d > -1e-6
}
