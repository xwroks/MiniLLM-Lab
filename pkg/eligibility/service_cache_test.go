package eligibility

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestServiceResolveCacheIsolationAndExpiry(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "elig_cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("elig_cache_user", "h", "s", "elig_cache_user", "", "member")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	until := now.Add(2 * time.Second)
	if _, err := db.UpsertEntitlement(model.Entitlement{
		UserID: u.ID, Capability: string(CapGEM), Status: "granted", Source: "admin",
		ValidFrom: now.Format(time.RFC3339), ValidUntil: until.Format(time.RFC3339),
		Reason: "cache expiry test", CreatedAt: now.Format(time.RFC3339),
	}); err != nil {
		t.Fatal(err)
	}
	svc := NewService(db)

	scope, err := svc.Resolve(u.ID, u, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !scope.AllowsBoard(BoardGEM) {
		t.Fatal("GEM should be allowed before entitlement expiry")
	}
	// 修改调用方拿到的 map 不应污染缓存中的基础结果。
	scope.Boards[BoardGEM] = false
	scope2, err := svc.Resolve(u.ID, u, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !scope2.AllowsBoard(BoardGEM) {
		t.Fatal("cached base scope must not be mutated by callers")
	}
	// 持仓变化不依赖基础资格缓存，应即时反映为仅可卖出。
	acct := &model.Account{Positions: []model.Position{
		{Code: "sz300750", Name: "宁德时代", Shares: 100},
		{Code: "sh688981", Name: "中芯国际", Shares: 100},
	}}
	scope3, err := svc.Resolve(u.ID, u, acct, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !scope3.AllowsBoard(BoardGEM) || scope3.SellOnly["sz300750"] || !scope3.SellOnly["sh688981"] {
		t.Fatal("sell-only must be computed from the current account even on a cache hit")
	}

	time.Sleep(time.Until(until) + 150*time.Millisecond)
	scope4, err := svc.Resolve(u.ID, u, acct, nil)
	if err != nil {
		t.Fatal(err)
	}
	if scope4.AllowsBoard(BoardGEM) {
		t.Fatal("expired entitlement must not stay allowed from cache")
	}
	if !scope4.SellOnly["sz300750"] || !scope4.SellOnly["sh688981"] {
		t.Fatal("expired/unentitled positions must become sell-only")
	}
}
