package engine

import (
	"bytes"
	"log"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func newTestManager(t *testing.T) (*Manager, *store.DB) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "engine_manager.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mgr := New(config.DefaultConfig(), gateway.New(), db)
	return mgr, db
}

func TestManagerAppliesUserRiskModeToLoop(t *testing.T) {
	mgr, db := newTestManager(t)
	u := createFundedMember(t, db, "risk_mode_owner", 100000)
	if u.RiskLevel != "balanced" {
		t.Fatalf("新用户默认风险模式=%q, want balanced", u.RiskLevel)
	}
	if got := mgr.For(u.ID).RiskMode(); got != config.RiskModeBalanced {
		t.Fatalf("默认风险模式=%q, want balanced", got)
	}
	if err := db.UpdateUserProfile(u.ID, u.Nickname, u.Avatar, config.RiskModeConservative); err != nil {
		t.Fatal(err)
	}
	mgr.Reload(u.ID)
	if got := mgr.For(u.ID).RiskMode(); got != config.RiskModeConservative {
		t.Fatalf("稳重模式未下发到引擎: %q", got)
	}
	// 全局配置热更新后，应按用户风险模式重新应用，而不是退回全局默认。
	mgr.SetConfig(config.DefaultConfig())
	if got := mgr.For(u.ID).RiskMode(); got != config.RiskModeConservative {
		t.Fatalf("SetConfig 后风险模式丢失: %q", got)
	}
	if err := db.UpdateUserProfile(u.ID, u.Nickname, u.Avatar, config.RiskModeAggressive); err != nil {
		t.Fatal(err)
	}
	mgr.Reload(u.ID)
	if got := mgr.For(u.ID).RiskMode(); got != config.RiskModeAggressive {
		t.Fatalf("风险模式未下发到引擎: %q", got)
	}
}

func createFundedMember(t *testing.T, db *store.DB, name string, cash float64) *model.User {
	t.Helper()
	u, err := db.CreateUser(name, "h", "s", name, "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	acct := &model.Account{
		Cash: cash, InvestedCapital: cash, InitialCapital: cash,
		Positions: []model.Position{},
	}
	if err := db.User(u.ID).SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestManagerEvictIdleRecreatesLoopWithPersistedAccount(t *testing.T) {
	mgr, db := newTestManager(t)
	u := createFundedMember(t, db, "evict_owner", 1234)
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	mgr.SetClock(func() time.Time { return now })

	l1 := mgr.For(u.ID)
	if l1 == nil {
		t.Fatal("For 应创建 Loop")
	}
	if got := l1.Account().Cash; got != 1234 {
		t.Fatalf("初始账户现金=%v, want 1234", got)
	}
	if used, ok := mgr.LastUsed(u.ID); !ok || !used.Equal(now) {
		t.Fatalf("LastUsed=%v ok=%v, want %v", used, ok, now)
	}

	// 再次 For 命中已有引擎并刷新 lastUsed。
	now = now.Add(8 * time.Minute)
	l2 := mgr.For(u.ID)
	if l2 != l1 {
		t.Fatal("TTL 内重复 For 应返回同一 Loop")
	}
	if used, _ := mgr.LastUsed(u.ID); !used.Equal(now) {
		t.Fatalf("重复访问后 LastUsed=%v, want %v", used, now)
	}

	// 距首次访问已 13 分钟，但距最近访问仅 5 分钟，不应回收。
	now = now.Add(5 * time.Minute)
	if got := mgr.EvictIdle(10 * time.Minute); len(got) != 0 {
		t.Fatalf("最近访问未超 TTL 不应回收: %v", got)
	}
	if len(mgr.RunningLoops()) != 1 {
		t.Fatalf("Loop 数量=%d, want 1", len(mgr.RunningLoops()))
	}

	// 模拟业务写入账户并持久化，随后空闲超过 TTL。
	l1.Account().Cash = 2222
	if err := db.User(u.ID).SaveAccount(l1.Account()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(11 * time.Minute)
	got := mgr.EvictIdle(10 * time.Minute)
	if len(got) != 1 || got[0] != u.ID {
		t.Fatalf("EvictIdle=%v, want [%d]", got, u.ID)
	}
	if len(mgr.RunningLoops()) != 0 {
		t.Fatalf("回收后 Loop 数量=%d, want 0", len(mgr.RunningLoops()))
	}
	if _, ok := mgr.LastUsed(u.ID); ok {
		t.Fatal("回收后 LastUsed 应清理")
	}

	// 被回收用户再次访问时重建 Loop，并从数据库恢复账户状态。
	l3 := mgr.For(u.ID)
	if l3 == nil || l3 == l1 {
		t.Fatal("回收后 For 应创建新的 Loop")
	}
	if got := l3.Account().Cash; got != 2222 {
		t.Fatalf("重建后账户现金=%v, want 2222", got)
	}
	if ttl := mgr.EvictIdle(0); len(ttl) != 0 {
		t.Fatalf("ttl=0 不应回收: %v", ttl)
	}
	if ttl := mgr.EvictIdle(-time.Minute); len(ttl) != 0 {
		t.Fatalf("负 ttl 不应回收: %v", ttl)
	}
	if len(mgr.RunningLoops()) != 1 {
		t.Fatalf("ttl<=0 后 Loop 数量=%d, want 1", len(mgr.RunningLoops()))
	}
}

func TestManagerEvictIdleSkipsLockedLoop(t *testing.T) {
	mgr, db := newTestManager(t)
	u := createFundedMember(t, db, "locked_owner", 500)
	now := time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC)
	mgr.SetClock(func() time.Time { return now })
	l := mgr.For(u.ID)
	now = now.Add(time.Hour)

	lock := l.AccountLock()
	lock.Lock()
	locked := true
	defer func() {
		if locked {
			lock.Unlock()
		}
	}()

	done := make(chan []int64, 1)
	go func() { done <- mgr.EvictIdle(10 * time.Minute) }()
	select {
	case got := <-done:
		if len(got) != 0 {
			t.Fatalf("账户锁被占用时不应回收: %v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("EvictIdle 在锁被占用时发生阻塞")
	}
	if len(mgr.RunningLoops()) != 1 {
		t.Fatal("TryLock 失败后 Loop 应保留")
	}

	lock.Unlock()
	locked = false
	got := mgr.EvictIdle(10 * time.Minute)
	if len(got) != 1 || got[0] != u.ID {
		t.Fatalf("锁释放后应可回收: %v", got)
	}
}

func TestManagerEvictIdleSkipsPinnedLoop(t *testing.T) {
	mgr, db := newTestManager(t)
	u := createFundedMember(t, db, "pinned_owner", 500)
	now := time.Date(2026, 12, 15, 11, 30, 0, 0, time.UTC)
	mgr.SetClock(func() time.Time { return now })
	mgr.For(u.ID)
	now = now.Add(time.Hour)

	mgr.Pin(u.ID)
	if got := mgr.EvictIdle(10 * time.Minute); len(got) != 0 {
		t.Fatalf("Pin 期间不应回收: %v", got)
	}
	if len(mgr.RunningLoops()) != 1 {
		t.Fatal("Pin 期间 Loop 应保留")
	}
	// 嵌套 Pin 需要同样次数的 Unpin 才允许回收。
	mgr.Pin(u.ID)
	mgr.Unpin(u.ID)
	if got := mgr.EvictIdle(10 * time.Minute); len(got) != 0 {
		t.Fatalf("仍有一次 Pin 时不应回收: %v", got)
	}
	mgr.Unpin(u.ID)
	now = now.Add(11 * time.Minute)
	if got := mgr.EvictIdle(10 * time.Minute); len(got) != 1 || got[0] != u.ID {
		t.Fatalf("全部 Unpin 后应可回收: %v", got)
	}
}

func TestManagerEvictIdleOnlyExpiredAndSorted(t *testing.T) {
	mgr, db := newTestManager(t)
	u1 := createFundedMember(t, db, "evict_sort_1", 100)
	u2 := createFundedMember(t, db, "evict_sort_2", 100)
	u3 := createFundedMember(t, db, "evict_sort_3", 100)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	mgr.SetClock(func() time.Time { return now })

	mgr.For(u3.ID)
	mgr.For(u1.ID)
	// u2 最近访问，不应被回收。
	now = now.Add(6 * time.Minute)
	mgr.For(u2.ID)
	now = now.Add(6 * time.Minute) // u3/u1 空闲 12 分钟，u2 空闲 6 分钟

	got := mgr.EvictIdle(10 * time.Minute)
	if len(got) != 2 || got[0] != u1.ID || got[1] != u3.ID {
		t.Fatalf("EvictIdle=%v, want sorted [%d %d]", got, u1.ID, u3.ID)
	}
	if loops := mgr.RunningLoops(); len(loops) != 1 || loops[0].UID() != u2.ID {
		t.Fatalf("存活 Loop 不符: %d 个", len(loops))
	}
}

func TestManagerDropAndReloadClearLastUsed(t *testing.T) {
	mgr, db := newTestManager(t)
	u := createFundedMember(t, db, "drop_owner", 100)
	mgr.SetClock(func() time.Time { return time.Date(2026, 12, 15, 13, 0, 0, 0, time.UTC) })
	l := mgr.For(u.ID)
	mgr.Drop(u.ID)
	if _, ok := mgr.LastUsed(u.ID); ok {
		t.Fatal("Drop 后 LastUsed 应清理")
	}
	l2 := mgr.For(u.ID)
	if l2 == l {
		t.Fatal("Drop 后应创建新 Loop")
	}
	mgr.Reload(u.ID)
	if len(mgr.RunningLoops()) != 1 {
		t.Fatal("Reload 后应保留一个重建的 Loop")
	}
}

// 风险档的入选分/时间止损会被策略插件按风险模式覆盖，For 日志不得再把
// ApplyRiskLevel 之后的旧值（最低分=/时间止损=）当成生效值打印；只保留风险模式与缩放。
func TestManagerForLogOmitsOverriddenStrategyParams(t *testing.T) {
	mgr, db := newTestManager(t)
	u := createFundedMember(t, db, "log_owner", 100000)
	if err := db.UpdateUserProfile(u.ID, u.Nickname, u.Avatar, config.RiskModeConservative); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	oldWriter, oldFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	}()

	mgr.For(u.ID)
	out := buf.String()
	if !strings.Contains(out, "风险模式=conservative") {
		t.Fatalf("日志应包含风险模式: %q", out)
	}
	for _, banned := range []string{"最低分=", "时间止损="} {
		if strings.Contains(out, banned) {
			t.Fatalf("日志不应打印被策略插件覆盖的旧参数 %q: %q", banned, out)
		}
	}
}
