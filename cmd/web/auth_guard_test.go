package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"aiguling/pkg/auth"
	"aiguling/pkg/config"
	"aiguling/pkg/engine"
	"aiguling/pkg/gateway"
	"aiguling/pkg/store"
)

// 管理端请求必须拿到共享行情网关，但不能创建管理员游戏引擎/账户。
func TestAdminGuardProvidesGatewayWithoutGameEngine(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "admin_guard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	admin, err := db.CreateUser("root_guard", "x", "s", "管理员", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	gw := gateway.New()
	mgr := engine.New(config.DefaultConfig(), gw, db)
	tm := auth.NewTokenManager("admin-guard-test", 8)
	tm.SetVersionResolver(db.TokenVersion)
	a := &app{db: db, mgr: mgr, adminTokens: tm, userLocks: &sync.Map{}}

	called := false
	h := a.adminAuthGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		c, _ := r.Context().Value(ctxKeyApp{}).(*app)
		if c == nil {
			t.Fatal("request app is nil")
		}
		if c.cache == nil {
			t.Fatal("admin request cache is nil")
		}
		if c.l != nil {
			t.Fatal("admin request must not create game engine")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "http://example.test/api/admin/status", nil)
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: tm.Issue(admin.ID)})
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !called {
		t.Fatal("admin handler not called")
	}
	if got := len(mgr.RunningLoops()); got != 0 {
		t.Fatalf("admin created %d game engines, want 0", got)
	}
}

func TestAdminGuardRejectsCrossPortMutation(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "admin_csrf.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := db.CreateUser("root_csrf", "x", "s", "管理员", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	gw := gateway.New()
	mgr := engine.New(config.DefaultConfig(), gw, db)
	tm := auth.NewTokenManager("admin-csrf-test", 8)
	tm.SetVersionResolver(db.TokenVersion)
	a := &app{db: db, mgr: mgr, adminTokens: tm, userLocks: &sync.Map{}}

	called := false
	h := a.adminAuthGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodPost, "http://example.test:8900/api/admin/v46/users", nil)
	req.Header.Set("Origin", "http://example.test:8800")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: tm.Issue(admin.ID)})
	rec := httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusForbidden || called {
		t.Fatalf("status=%d called=%v, want 403 without handler", rec.Code, called)
	}
}
