package loop

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func newAccountTestLoop(t *testing.T) (*Loop, *store.UserStore) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "acct.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	u, err := db.CreateUser("acct_tester", "x", "s", "tester", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	us := db.User(u.ID)
	acct, err := us.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	return New(config.DefaultConfig(), nil, acct, us), us
}

func TestDepositAndWithdrawPersist(t *testing.T) {
	l, us := newAccountTestLoop(t)
	acct, err := l.Deposit(50000, 10000, 1000000)
	if err != nil {
		t.Fatalf("deposit: %v", err)
	}
	if acct.Cash != 50000 || acct.InvestedCapital != 50000 {
		t.Fatalf("after deposit cash=%.2f invested=%.2f", acct.Cash, acct.InvestedCapital)
	}
	loaded, err := us.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Cash != 50000 || loaded.InvestedCapital != 50000 {
		t.Fatalf("deposit not persisted: %+v", loaded)
	}
	if _, err := l.Deposit(500, 10000, 1000000); err == nil {
		t.Fatal("below-minimum deposit must fail")
	}
	after, err := l.Withdraw(20000)
	if err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	if after.Cash != 30000 || after.InvestedCapital != 30000 {
		t.Fatalf("after withdraw cash=%.2f invested=%.2f", after.Cash, after.InvestedCapital)
	}
}

func TestWithdrawRespectsPendingBuyFrozenCash(t *testing.T) {
	l, us := newAccountTestLoop(t)
	if _, err := l.Deposit(50000, 10000, 1000000); err != nil {
		t.Fatal(err)
	}
	order := &model.Order{
		Code: "sh600036", Name: "招商银行", Side: "buy", Action: "open",
		OrderType: "limit", Shares: 1000, LimitPrice: 20, Status: "submitted",
		FrozenCash: 20000, TimeInForce: "day",
	}
	if _, err := us.CreateOrder(order); err != nil {
		t.Fatalf("create pending order: %v", err)
	}
	_, err := l.Withdraw(40000)
	if err == nil || !strings.Contains(err.Error(), "在途冻结") {
		t.Fatalf("withdraw should respect frozen cash, err=%v", err)
	}
	if _, err := l.Withdraw(30000); err != nil {
		t.Fatalf("withdraw within available cash: %v", err)
	}
}

func TestConcurrentDepositWithdrawKeepsAccountConsistent(t *testing.T) {
	l, us := newAccountTestLoop(t)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = l.Deposit(10000, 10000, 10000000)
		}()
	}
	wg.Wait()
	acct, err := l.Withdraw(20000)
	if err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	if acct.Cash != 80000 || acct.InvestedCapital != 80000 {
		t.Fatalf("concurrent updates lost: cash=%.2f invested=%.2f", acct.Cash, acct.InvestedCapital)
	}
	loaded, err := us.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Cash != 80000 {
		t.Fatalf("persisted cash=%.2f, want 80000", loaded.Cash)
	}
}
