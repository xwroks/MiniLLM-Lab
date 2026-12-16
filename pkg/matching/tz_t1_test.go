package matching

import (
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

// TestTodayUsesChinaTZ 验证 A8：撮合 T+1 日期优先使用注入时钟，但统一换算为北京时间日期。
func TestTodayUsesChinaTZ(t *testing.T) {
	e := New()
	e.SetClock(func() time.Time { return time.Date(2026, 12, 15, 15, 59, 0, 0, time.UTC) })
	if got := e.today(); got != "2026-12-15" {
		t.Fatalf("UTC 15:59 应为北京 12-15，got %q", got)
	}
	e.SetClock(func() time.Time { return time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC) })
	if got := e.today(); got != "2026-12-16" {
		t.Fatalf("UTC 16:00 应为北京 12-16，got %q", got)
	}
}

// TestT1BoundaryUsesChinaDate 验证 T+1 锁定以北京日期为界：
// 跨 UTC 零点但仍是同一北京交易日 → 仍锁定；跨北京零点（下一自然日）→ 解锁。
func TestT1BoundaryUsesChinaDate(t *testing.T) {
	e := NewWithConfig(Config{})
	stock := model.Stock{Code: "sh600000", Name: "测试", Price: 10, Volume: 1_000_000}
	acct := &model.Account{Cash: 100000}

	// 北京 2026-12-16 00:30（UTC 12-15 16:30）买入。
	e.SetClock(func() time.Time { return time.Date(2026, 12, 15, 16, 30, 0, 0, time.UTC) })
	if r := e.Buy(acct, stock, 100, "建仓"); !r.Success {
		t.Fatalf("买入失败: %s", r.Reason)
	}
	// 北京同日 09:00（UTC 12-16 01:00，UTC 已跨日）仍受 T+1 锁定。
	e.SetClock(func() time.Time { return time.Date(2026, 12, 16, 1, 0, 0, 0, time.UTC) })
	if r := e.Sell(acct, stock, 100, "止损"); r.Success || !strings.Contains(r.Reason, "T+1") {
		t.Fatalf("同一北京交易日应被 T+1 拦截: %+v", r)
	}
	// 北京次日 00:30（UTC 12-16 16:30）解锁。
	e.SetClock(func() time.Time { return time.Date(2026, 12, 16, 16, 30, 0, 0, time.UTC) })
	if r := e.Sell(acct, stock, 100, "止损"); !r.Success {
		t.Fatalf("北京次日应可卖出: %+v", r)
	}
}
