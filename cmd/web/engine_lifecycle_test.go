package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aiguling/pkg/mode"
	"aiguling/pkg/store"
)

// 后台调度目标来自活跃会员及其当前模式，不再依赖常驻 Loop 列表。
func TestActiveScheduleTargetsFiltersActiveMembersAndModes(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "schedule_targets.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	uAdv, err := db.CreateUser("sched_adv", "h", "s", "默认建议", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	uAuto, err := db.CreateUser("sched_auto", "h", "s", "自动", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetUserMode(uAuto.ID, mode.Auto); err != nil {
		t.Fatal(err)
	}
	uExplicitAdv, err := db.CreateUser("sched_explicit", "h", "s", "显式建议", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetUserMode(uExplicitAdv.ID, mode.Advise); err != nil {
		t.Fatal(err)
	}
	uDisabled, err := db.CreateUser("sched_disabled", "h", "s", "禁用", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetUserStatus(uDisabled.ID, "disabled"); err != nil {
		t.Fatal(err)
	}
	uDeleted, err := db.CreateUser("sched_deleted", "h", "s", "注销", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetUserStatus(uDeleted.ID, "deleted"); err != nil {
		t.Fatal(err)
	}
	uAdmin, err := db.CreateUser("sched_admin", "h", "s", "管理员", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetUserMode(uAdmin.ID, mode.Auto); err != nil {
		t.Fatal(err)
	}

	a := &app{db: db}
	adv := a.activeScheduleTargets(mode.Advise)
	if len(adv) != 2 || adv[0].UID != uAdv.ID || adv[1].UID != uExplicitAdv.ID {
		t.Fatalf("advise 目标=%+v, want [%d %d]", adv, uAdv.ID, uExplicitAdv.ID)
	}
	auto := a.activeScheduleTargets(mode.Auto)
	if len(auto) != 1 || auto[0].UID != uAuto.ID {
		t.Fatalf("auto 目标=%+v, want [%d]", auto, uAuto.ID)
	}
	all := a.activeScheduleTargets("")
	if len(all) != 3 || all[0].UID != uAdv.ID || all[1].UID != uAuto.ID || all[2].UID != uExplicitAdv.ID {
		t.Fatalf("全部活跃目标=%+v, want 3 个活跃会员", all)
	}
}

func sourceBlock(t *testing.T, src, start, end string) string {
	t.Helper()
	i := strings.Index(src, start)
	if i < 0 {
		t.Fatalf("v3_handlers.go 缺少起点：%q", start)
	}
	j := strings.Index(src[i:], end)
	if j < 0 {
		t.Fatalf("v3_handlers.go 缺少终点：%q", end)
	}
	return src[i : i+j]
}

// 定时调度必须按活跃会员/模式按需取 Loop，同时保留 heavy slot 保护。
func TestBackgroundTicksUseOnDemandLoops(t *testing.T) {
	raw, err := os.ReadFile("v3_handlers.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	cases := []struct {
		name       string
		start, end string
		wantTarget string
		wantSlot   bool
	}{
		{"adviceTick", "func (a *app) adviceTick(", "// generateAdviceFor ", "activeScheduleTargets(mode.Advise)", true},
		{"fastExitTick", "func (a *app) fastExitTick(", "func (a *app) autoTick(", "activeScheduleTargets(mode.Auto)", false},
		{"autoTick", "func (a *app) autoTick(", "// preopenTick ", "activeScheduleTargets(mode.Auto)", true},
		{"preopenTick", "func (a *app) preopenTick(", "// preopenAnalyzeUser ", "activeScheduleTargets(mode.Auto)", true},
	}
	for _, tc := range cases {
		block := sourceBlock(t, src, tc.start, tc.end)
		if !strings.Contains(block, tc.wantTarget) {
			t.Errorf("%s 未按模式获取活跃调度目标 %q", tc.name, tc.wantTarget)
		}
		if !strings.Contains(block, "a.mgr.For(uid)") {
			t.Errorf("%s 未按需调用 mgr.For(uid) 重建 Loop", tc.name)
		}
		if strings.Contains(block, "RunningLoops()") {
			t.Errorf("%s 仍依赖常驻 RunningLoops()，被回收用户将无法调度", tc.name)
		}
		if tc.wantSlot && !strings.Contains(block, "tryAcquireHeavyPlanSlot()") {
			t.Errorf("%s 缺少 heavy slot 保护", tc.name)
		}
	}
}
