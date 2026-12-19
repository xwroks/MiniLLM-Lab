package paramai

import (
	"testing"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

func TestRuleRecommendAttributionFeedback(t *testing.T) {
	cur := autopilot.DefaultMandate(1)
	base := Context{RiskLevel: config.RiskModeBalanced, Current: *cur, AccountAgeDays: 30, Facts: Facts{TotalAssets: 200000}}
	weak := base
	weak.Facts.Attribution = []AttributionStat{{Actor: "ai", StrategyID: "swing", Trades: 8, SellTrades: 8, WinTrades: 2, RealizedPnL: -1200, WinRate: 25}}
	strong := base
	strong.Facts.Attribution = []AttributionStat{{Actor: "ai", StrategyID: "swing", Trades: 8, SellTrades: 8, WinTrades: 6, RealizedPnL: 1800, WinRate: 75}}

	rb := RuleRecommend(base)
	rw := RuleRecommend(weak)
	rs := RuleRecommend(strong)
	if rw.Suggested.MaxDailyTrades >= rb.Suggested.MaxDailyTrades {
		t.Fatalf("weak AI attribution should reduce trade frequency: base=%d weak=%d", rb.Suggested.MaxDailyTrades, rw.Suggested.MaxDailyTrades)
	}
	if rs.Suggested.MaxDailyTrades <= rb.Suggested.MaxDailyTrades {
		t.Fatalf("strong AI attribution should allow more trade frequency: base=%d strong=%d", rb.Suggested.MaxDailyTrades, rs.Suggested.MaxDailyTrades)
	}
	_ = model.ParamAIChange{}
}
