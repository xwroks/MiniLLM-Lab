package risk

import (
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

// TestT1LockUsesChinaDate 验证 A8：闸门 T+1 锁定的“today”按北京时间日期比较。
func TestT1LockUsesChinaDate(t *testing.T) {
	g := New(config.GameConfig{MinPositions: 0, MaxPositions: 10, MaxSingleWeight: 1})
	china := time.FixedZone("CST", 8*3600)
	today := time.Now().In(china).Format("2006-01-02")
	acct := &model.Account{Positions: []model.Position{{
		Code: "sh600000", Name: "测试", Shares: 200, AvgCost: 10, CurrentPrice: 10,
		BuyDate: "2020-01-01", TodayBuyDate: today, TodayBuyShares: 100,
	}}}
	q := map[string]model.Stock{"sh600000": {Code: "sh600000", Name: "测试", Price: 10}}
	d := model.Decision{Code: "sh600000", Action: "sell", Shares: 200, Reason: "策略止损"}
	if n, msg := g.Check(acct, q, d, nil); msg != "" || n != 100 {
		t.Fatalf("北京时间当日买入 100 股应锁定，仅可卖 100: n=%d msg=%q", n, msg)
	}
	acct.Positions[0].TodayBuyDate = time.Now().In(china).AddDate(0, 0, -1).Format("2006-01-02")
	acct.Positions[0].TodayBuyShares = 0
	if n, msg := g.Check(acct, q, d, nil); msg != "" || n != 200 {
		t.Fatalf("非当日（北京时间昨日）持仓应可全卖: n=%d msg=%q", n, msg)
	}
}
