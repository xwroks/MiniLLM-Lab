package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aiguling/pkg/auth"
	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/engine"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// 认证守卫不再为每个请求预加载成交；/api/trades 必须自己按需加载并只返回当前用户成交。
func TestPlayerTradesHandlerLoadsOwnTradesOnDemand(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "trades_guard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	u, err := db.CreateUser("trades_owner", "h", "s", "交易用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.CreateUser("trades_other", "h", "s", "其他用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	commit := func(uid int64, code string) {
		us := db.User(uid)
		acct, err := us.LoadAccount()
		if err != nil {
			t.Fatal(err)
		}
		if acct == nil {
			acct = &model.Account{Positions: []model.Position{}}
		}
		tr := model.Trade{Code: code, Name: "测试股", Side: "buy", Shares: 100, Price: 10, Amount: 1000, Time: time.Now()}
		if err := us.CommitTrade(acct, []model.Trade{tr}); err != nil {
			t.Fatalf("CommitTrade(%d): %v", uid, err)
		}
	}
	commit(u.ID, "sh600036")
	commit(other.ID, "sz000001")

	gw := gateway.New()
	mgr := engine.New(config.DefaultConfig(), gw, db)
	tm := auth.NewTokenManager("trades-guard-test", 8)
	tm.SetVersionResolver(db.TokenVersion)
	a := &app{
		db: db, mgr: mgr, tokens: tm, userLocks: &sync.Map{},
		elig: eligibility.NewService(db), scopeCache: &sync.Map{},
	}
	h := a.authGuard(http.HandlerFunc(a.routeAPI("/api/trades")))

	req := httptest.NewRequest(http.MethodGet, "http://example.test/api/trades", nil)
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: tm.Issue(u.ID)})
	rec := httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "sh600036") {
		t.Fatalf("/api/trades 未返回当前用户成交: %s", body)
	}
	if strings.Contains(body, "sz000001") {
		t.Fatalf("/api/trades 泄漏了其他用户成交: %s", body)
	}
}
