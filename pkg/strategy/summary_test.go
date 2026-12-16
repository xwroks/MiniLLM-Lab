package strategy

import (
	"strings"
	"testing"
)

// TestSummaryMatchesExitRules 锁定 Summary 文案与 holdingPlan 实际规则一致：
// 三段止盈 1.0R/1.8R/2.8R 卖 30%/30%/剩余（不是 2.8R 卖 40%）；
// 趋势破位含 R<0.2；时间止损为自然日（非交易日）；<200 股不分段。
func TestSummaryMatchesExitRules(t *testing.T) {
	cfg := ResolvePlugin("swing_v1").Apply(DefaultConfig())
	p := &Plan{Regime: RegimeNeutral, Exposure: 0.65, Equity: 100000, Params: cfg}
	got := p.Summary()

	wants := []string{
		"1.0R 卖出 30%",
		"1.8R 再卖 30%",
		"2.8R 全部兑现剩余仓位",
		"时间止损：持有满 10 个自然日（非交易日）",
		"趋势破位：现价与 MA20 均跌破 MA60 且 R<0.2",
		"持仓不足 200 股不分段",
		"1.0R/1.8R 不减仓，2.8R 一次清仓",
	}
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("summary missing %q:\n%s", want, got)
		}
	}
	for _, stale := range []string{
		"2.8R 分批卖出 40%",
		"分批卖出 40%",
		"跌破 MA60 且 MA20 下穿 MA60 时趋势退出",
	} {
		if strings.Contains(got, stale) {
			t.Errorf("summary still contains stale wording %q:\n%s", stale, got)
		}
	}
	if n := len(strings.Split(got, "；")); n < 10 {
		t.Fatalf("summary points = %d, want >= 10: %s", n, got)
	}
}

// TestDefaultConfigSummaryHasAtLeastTenPoints 确认默认配置（非 swing 插件基线）仍满足摘要条数要求。
func TestDefaultConfigSummaryHasAtLeastTenPoints(t *testing.T) {
	p := &Plan{Regime: RegimeNeutral, Exposure: 0.65, Equity: 100000, Params: DefaultConfig()}
	got := p.Summary()
	if n := len(strings.Split(got, "；")); n < 10 {
		t.Fatalf("summary points = %d, want >= 10: %s", n, got)
	}
	if !strings.Contains(got, "1.0R 卖出 30%") || !strings.Contains(got, "不足 200 股不分段") {
		t.Fatalf("default summary missing exit rules: %s", got)
	}
}
