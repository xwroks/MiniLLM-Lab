package loop

import (
	"testing"
	"time"

	"aiguling/pkg/model"
)

// TestChinaDateBoundary 验证 A8：T+1/“当日”日期统一按北京时间，不随服务器本地时区漂移。
func TestChinaDateBoundary(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{"UTC 15:59 仍为北京当日", time.Date(2026, 12, 15, 15, 59, 0, 0, time.UTC), "2026-12-15"},
		{"UTC 16:00 进入北京次日", time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), "2026-12-16"},
		{"UTC 16:30 北京 00:30", time.Date(2026, 12, 15, 16, 30, 0, 0, time.UTC), "2026-12-16"},
		{"美东 12-15 17:00 = 北京 12-16 06:00", time.Date(2026, 12, 15, 17, 0, 0, 0, time.FixedZone("EST", -5*3600)), "2026-12-16"},
		{"北京时区零点", time.Date(2026, 12, 16, 0, 0, 0, 0, time.FixedZone("CST", 8*3600)), "2026-12-16"},
	}
	for _, c := range cases {
		if got := chinaDate(c.now); got != c.want {
			t.Errorf("%s: chinaDate(%v)=%q want %q", c.name, c.now, got, c.want)
		}
	}
}

// TestBoughtTodayUsesChinaDate 验证 boughtToday 的“当日”按北京时间判定（含跨 UTC 零点边界）。
func TestBoughtTodayUsesChinaDate(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600000", BuyDate: "2026-12-16"},
		{Code: "sz000001", BuyDate: "2026-12-15"},
	}}

	// UTC 12-15 16:30 = 北京 12-16 00:30：按北京日期“今天”是 12-16，仅 sh600000 属当日买入。
	got := boughtTodayAt(acct, time.Date(2026, 12, 15, 16, 30, 0, 0, time.UTC))
	if !got["sh600000"] || got["sz000001"] {
		t.Fatalf("北京 12-16 00:30 应只把 BuyDate=12-16 视为当日: %v", got)
	}
	// UTC 12-15 15:30 = 北京 12-15 23:30：仅 sz000001 属当日买入。
	got = boughtTodayAt(acct, time.Date(2026, 12, 15, 15, 30, 0, 0, time.UTC))
	if got["sh600000"] || !got["sz000001"] {
		t.Fatalf("北京 12-15 23:30 应只把 BuyDate=12-15 视为当日: %v", got)
	}
	if len(boughtTodayAt(nil, time.Now())) != 0 {
		t.Fatal("nil 账户应返回空集合")
	}
}

func TestLoopBoughtTodayUsesChinaDateNow(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600000", BuyDate: chinaDate(time.Now())},
		{Code: "sz000001", BuyDate: chinaDate(time.Now().AddDate(0, 0, -1))},
	}}
	l := &Loop{acct: acct}
	got := l.boughtToday()
	if !got["sh600000"] || got["sz000001"] {
		t.Fatalf("boughtToday 应按北京当日筛选: %v", got)
	}
}
