package autopilot

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// 保存/重新生成授权参数不改变运行状态：已启用继续 armed，不暂停、不需要人工重新启用。
func TestSaveMandateKeepsArmedRunning(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "save_mandate_continue.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	u, err := db.CreateUser("mandate_continue", "h", "s", "持续运行", "a0", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	c := New(db)
	m := DefaultMandate(u.ID)
	if _, err := c.SaveMandate(u.ID, m); err != nil {
		t.Fatalf("save initial mandate: %v", err)
	}
	if err := c.Arm(u.ID, true); err != nil {
		t.Fatalf("Arm: %v", err)
	}
	m.MaxTotalWeight = 0.75
	m.MaxPositions = 6
	saved, err := c.SaveMandate(u.ID, m)
	if err != nil {
		t.Fatalf("SaveMandate update: %v", err)
	}
	if saved.Version != 2 || saved.MaxTotalWeight != 0.75 || saved.MaxPositions != 6 {
		t.Fatalf("更新授权未生效: %+v", saved)
	}
	rt, err := c.Runtime(u.ID)
	if err != nil {
		t.Fatalf("Runtime: %v", err)
	}
	if rt.Status != "armed" || rt.PausedReason != "" {
		t.Fatalf("保存参数后运行状态被改变: status=%s reason=%q", rt.Status, rt.PausedReason)
	}
}

// 历史版本因授权更新被自动暂停的账号，再次保存授权时自动恢复 armed。
func TestSaveMandateResumesLegacyAutoPaused(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "save_mandate_resume.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	u, err := db.CreateUser("mandate_legacy_paused", "h", "s", "历史自动暂停", "a0", "member")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	c := New(db)
	m := DefaultMandate(u.ID)
	if _, err := c.SaveMandate(u.ID, m); err != nil {
		t.Fatalf("save initial mandate: %v", err)
	}
	if err := c.db.SaveAutoRuntime(u.ID, &model.AutoRuntime{
		UserID: u.ID, Status: "paused", PausedReason: "授权已更新，请重新确认",
	}); err != nil {
		t.Fatalf("save runtime: %v", err)
	}
	m.MaxPositions = 7
	if _, err := c.SaveMandate(u.ID, m); err != nil {
		t.Fatalf("SaveMandate update: %v", err)
	}
	rt, err := c.Runtime(u.ID)
	if err != nil {
		t.Fatalf("Runtime: %v", err)
	}
	if rt.Status != "armed" || rt.PausedReason != "" {
		t.Fatalf("历史自动暂停未恢复: status=%s reason=%q", rt.Status, rt.PausedReason)
	}
}
