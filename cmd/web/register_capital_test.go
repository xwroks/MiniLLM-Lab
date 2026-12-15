package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"aiguling/pkg/auth"
	"aiguling/pkg/config"
	"aiguling/pkg/loop"
	"aiguling/pkg/store"
)

func TestRegisterGrantsInitialCapital(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "register_capital.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.DefaultConfig()
	a := &app{
		db:     db,
		cfg:    &cfg,
		cfgMu:  &sync.RWMutex{},
		tokens: auth.NewTokenManager("register-capital-test", 1),
	}
	body := `{"username":"newbie_cap","password":"secret1","nickname":"新手"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/register", strings.NewReader(body))
	a.handleRegister(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("register status=%d body=%s", rec.Code, rec.Body.String())
	}
	u, err := db.GetUserByUsername("newbie_cap")
	if err != nil || u == nil {
		t.Fatalf("registered user missing: %v", err)
	}
	acct, err := db.User(u.ID).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if acct.Cash != newUserInitialCapital || acct.InvestedCapital != newUserInitialCapital || acct.InitialCapital != newUserInitialCapital {
		t.Fatalf("account cash=%.2f invested=%.2f initial=%.2f, want %.2f all",
			acct.Cash, acct.InvestedCapital, acct.InitialCapital, float64(newUserInitialCapital))
	}
	flows := db.User(u.ID).LoadFlows(10)
	if len(flows) != 1 || flows[0].Type != "deposit" || flows[0].Amount != newUserInitialCapital {
		t.Fatalf("flows=%+v, want one initial deposit", flows)
	}
	// 用户后续可通过资金管理继续追加资金。
	l := loop.New(cfg, nil, acct, db.User(u.ID))
	a.l = l
	a.store = db.User(u.ID)
	a.uid = u.ID
	a.username = u.Username
	rec = httptest.NewRecorder()
	a.handleFund(rec, httptest.NewRequest(http.MethodPost, "/api/fund", strings.NewReader(`{"amount":20000}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("top-up status=%d body=%s", rec.Code, rec.Body.String())
	}
	after, err := db.User(u.ID).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if after.Cash != newUserInitialCapital+20000 || after.InvestedCapital != newUserInitialCapital+20000 {
		t.Fatalf("after top-up cash=%.2f invested=%.2f", after.Cash, after.InvestedCapital)
	}
}

func TestCreateUserWithoutInitialCapitalKeepsEmptyAccount(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "register_no_capital.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := db.CreateUser("plain_admin", "x", "s", "管理员", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	acct, err := db.User(admin.ID).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if acct.Cash != 0 || acct.InvestedCapital != 0 {
		t.Fatalf("plain CreateUser must not fund account: %+v", acct)
	}
}
