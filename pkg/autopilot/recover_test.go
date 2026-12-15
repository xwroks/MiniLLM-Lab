package autopilot

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestRecoverKeepsStoppedWithMandate(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "recover.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.SaveMandate(1, &model.Mandate{
		UserID: 1, MaxPositions: 10, MaxDailyTrades: 20, ResumeOnRestart: true,
	}); err != nil {
		t.Fatalf("save mandate: %v", err)
	}
	next := time.Now().Add(30 * time.Minute)
	if err := db.SaveAutoRuntime(1, &model.AutoRuntime{
		UserID: 1, Status: "stopped", PausedReason: "用户停止", NextRunAt: &next,
	}); err != nil {
		t.Fatalf("save runtime: %v", err)
	}

	c := New(db)
	rt, err := c.Recover(1)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if rt.Status != "stopped" {
		t.Fatalf("status=%s, want stopped", rt.Status)
	}
	if rt.PausedReason != "用户停止" || rt.NextRunAt == nil {
		t.Fatalf("stopped state was changed: %+v", rt)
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

func TestRecoverPausedKeepsState(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "recover-paused.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := db.SaveMandate(3, &model.Mandate{
		UserID: 3, MaxPositions: 10, MaxDailyTrades: 20, ResumeOnRestart: true,
	}); err != nil {
		t.Fatalf("save mandate: %v", err)
	}
	next := time.Now().Add(20 * time.Minute)
	until := time.Now().Add(10 * time.Minute)
	if err := db.SaveAutoRuntime(3, &model.AutoRuntime{
		UserID: 3, Status: "paused", PausedReason: "用户手动暂停",
		PausedUntil: &until, NextRunAt: &next,
	}); err != nil {
		t.Fatalf("save runtime: %v", err)
	}

	c := New(db)
	rt, err := c.Recover(3)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if rt.Status != "paused" || rt.PausedReason != "用户手动暂停" {
		t.Fatalf("paused state was changed: %+v", rt)
	}
	if rt.PausedUntil == nil || rt.NextRunAt == nil {
		t.Fatalf("paused timing was dropped: %+v", rt)
	}
}

func TestRecoverArmedHonorsResumeOnRestart(t *testing.T) {
	for _, tc := range []struct {
		name   string
		resume bool
		want   string
	}{
		{name: "resume enabled", resume: true, want: "armed"},
		{name: "resume disabled", resume: false, want: "paused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "recover-armed.db"))
			if err != nil {
				t.Fatalf("open db: %v", err)
			}
			defer db.Close()
			if err := db.SaveMandate(4, &model.Mandate{
				UserID: 4, MaxPositions: 10, MaxDailyTrades: 20,
				ResumeOnRestart: tc.resume,
			}); err != nil {
				t.Fatalf("save mandate: %v", err)
			}
			if err := db.SaveAutoRuntime(4, &model.AutoRuntime{UserID: 4, Status: "armed"}); err != nil {
				t.Fatalf("save runtime: %v", err)
			}
			c := New(db)
			rt, err := c.Recover(4)
			if err != nil {
				t.Fatalf("recover: %v", err)
			}
			if rt.Status != tc.want {
				t.Fatalf("status=%s, want %s", rt.Status, tc.want)
			}
			if tc.want == "paused" && rt.PausedReason == "" {
				t.Fatalf("paused reason missing: %+v", rt)
			}
		})
	}
}
