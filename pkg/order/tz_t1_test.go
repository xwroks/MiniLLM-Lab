package order

import (
	"testing"
	"time"

	"aiguling/pkg/model"
)

// TestOrderChinaDateHelpers 验证 A8：订单/GTC 到期/可用股数日期统一按北京时间。
func TestOrderChinaDateHelpers(t *testing.T) {
	if got := chinaDate(time.Date(2026, 12, 15, 15, 59, 0, 0, time.UTC)); got != "2026-12-15" {
		t.Fatalf("UTC 15:59 应为北京 12-15，got %q", got)
	}
	if got := chinaDate(time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC)); got != "2026-12-16" {
		t.Fatalf("UTC 16:00 应为北京 12-16，got %q", got)
	}
	// GTC 到期：北京 12-15 23:59 未到期；北京 12-16 00:00 过期。
	gtc := model.Order{TimeInForce: "gtc", ExpireDate: "2026-12-15"}
	if got := expireReason(gtc, time.Date(2026, 12, 15, 15, 59, 0, 0, time.UTC), false); got != "" {
		t.Fatalf("北京 12-15 23:59 不应过期，got %q", got)
	}
	if got := expireReason(gtc, time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC), false); got == "" {
		t.Fatal("北京 12-16 00:00 应到期")
	}
	day := model.Order{TimeInForce: "day"}
	if got := expireReason(day, time.Date(2026, 12, 15, 16, 30, 0, 0, time.UTC), true); got != "收盘未成交" {
		t.Fatalf("收盘后当日单应过期，got %q", got)
	}
}

func TestAvailableSharesUsesChinaDate(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{{
		Code: "sh600000", Shares: 200, TodayBuyDate: chinaDate(time.Now()), TodayBuyShares: 100,
	}}}
	if got := availableShares(acct, "sh600000"); got != 100 {
		t.Fatalf("当日买入 100 股应锁定，可用 100，got %d", got)
	}
	acct.Positions[0].TodayBuyDate = chinaDate(time.Now().AddDate(0, 0, -1))
	acct.Positions[0].TodayBuyShares = 0
	if got := availableShares(acct, "sh600000"); got != 200 {
		t.Fatalf("非当日买入应全部可用 200，got %d", got)
	}
}
