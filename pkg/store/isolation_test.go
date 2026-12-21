package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestResetRestoresNetCapital(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "reset.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("reset_user", "h", "s", "reset_user", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	st := db.User(u.ID)
	now := time.Now()
	if err := st.SaveAccount(&model.Account{
		Cash: 120000, TotalCost: 50000, InvestedCapital: 100000, InitialCapital: 100000,
		CreatedAt: now, UpdatedAt: now,
		Positions: []model.Position{{Code: "600000", Name: "测试股", Shares: 1000, AvgCost: 10, CurrentPrice: 12, MarketValue: 12000}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.AppendTrades([]model.Trade{{Code: "600000", Name: "测试股", Side: "buy", Shares: 1000, Price: 10, Amount: 10000, Time: now}}); err != nil {
		t.Fatal(err)
	}
	if err := st.Reset(); err != nil {
		t.Fatal(err)
	}
	got, err := st.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if got.Cash != 100000 || got.InvestedCapital != 100000 || got.InitialCapital != 100000 {
		t.Fatalf("reset capital = cash %.2f invested %.2f initial %.2f, want 100000 each", got.Cash, got.InvestedCapital, got.InitialCapital)
	}
	if len(got.Positions) != 0 {
		t.Fatalf("positions=%d, want 0", len(got.Positions))
	}
	var trades int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM trades WHERE user_id=?`, u.ID).Scan(&trades); err != nil {
		t.Fatal(err)
	}
	if trades != 0 {
		t.Fatalf("trades=%d, want 0", trades)
	}
}

func TestPurgeAdminGameDataKeepsMemberData(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "isolation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := db.CreateUser("isolation_admin", "h", "s", "管理员", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	member, err := db.CreateUser("isolation_member", "h", "s", "会员", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	adminStore := db.User(admin.ID)
	if err := adminStore.SaveAccount(&model.Account{
		Cash: 50000, InvestedCapital: 50000, InitialCapital: 50000, CreatedAt: now, UpdatedAt: now,
		Positions: []model.Position{{Code: "000001", Name: "管理员误入持仓", Shares: 100, AvgCost: 10, CurrentPrice: 10, MarketValue: 1000}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := adminStore.AppendTrades([]model.Trade{{Code: "000001", Side: "buy", Shares: 100, Price: 10, Amount: 1000, Time: now}}); err != nil {
		t.Fatal(err)
	}
	if err := db.ReplaceWatchlist(admin.ID, []string{"sh600000"}); err != nil {
		t.Fatal(err)
	}
	if err := db.MarkWatchlistInitialized(admin.ID); err != nil {
		t.Fatal(err)
	}
	memberStore := db.User(member.ID)
	if err := memberStore.SaveAccount(&model.Account{
		Cash: 100000, InvestedCapital: 100000, InitialCapital: 100000, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	if err := db.PurgeAdminGameData(); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`SELECT COUNT(1) FROM accounts WHERE user_id=?`,
		`SELECT COUNT(1) FROM positions WHERE user_id=?`,
		`SELECT COUNT(1) FROM trades WHERE user_id=?`,
	} {
		var n int
		if err := db.DB().QueryRow(q, admin.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("admin residual rows=%d for %s", n, q)
		}
	}
	var watch int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM app_state WHERE namespace='watchlist' AND bucket_date='1000-01-01' AND owner_id=?`, admin.ID).Scan(&watch); err != nil {
		t.Fatal(err)
	}
	if watch != 0 {
		t.Fatalf("admin watchlist rows=%d, want 0", watch)
	}
	if db.WatchlistInitialized(admin.ID) {
		t.Fatal("admin watchlist flag should be reset")
	}
	if _, err := db.GetUserByID(admin.ID); err != nil {
		t.Fatalf("admin account should remain: %v", err)
	}
	acct, err := memberStore.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if acct.Cash != 100000 {
		t.Fatalf("member cash=%.2f, want 100000", acct.Cash)
	}
}
