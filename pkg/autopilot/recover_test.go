package autopilot

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestRecoverForcesArmedWithMandate(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "recover.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.SaveMandate(1, &model.Mandate{UserID: 1, MaxPositions: 10, MaxDailyTrades: 20}); err != nil {
		t.Fatalf("save mandate: %v", err)
	}
	next := time.Now().Add(30 * time.Minute)
	if err := db.SaveAutoRuntime(1, &model.AutoRuntime{
		UserID: 1, Status: "paused", PausedReason: "服务重启后需人工恢复", NextRunAt: &next,
	}); err != nil {
		t.Fatalf("save runtime: %v", err)
	}

	c := New(db)
	rt, err := c.Recover(1)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if rt.Status != "armed" {
		t.Fatalf("status=%s, want armed", rt.Status)
	}
	if rt.PausedReason != "" || rt.PausedUntil != nil || rt.NextRunAt != nil {
		t.Fatalf("restart state not cleared: %+v", rt)
	}
}

func TestRecoverKeepsPausedWithoutMandate(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "recover-no-mandate.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.SaveAutoRuntime(2, &model.AutoRuntime{
		UserID: 2, Status: "paused", PausedReason: "用户主动暂停",
	}); err != nil {
		t.Fatalf("save runtime: %v", err)
	}

	c := New(db)
	rt, err := c.Recover(2)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if rt.Status != "paused" {
		t.Fatalf("status=%s, want paused without mandate", rt.Status)
	}
}
