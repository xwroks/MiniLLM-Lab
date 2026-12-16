package loop

import (
	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/strategy"
)

// applyRiskModeStrategy 在策略插件与 RiskScale 缩放之后，落地风险风格的选股/仓位/止损画像。
// 平衡模式不改写任何参数；稳重模式只收紧；风险模式适度放宽选股波动/涨幅/流动性门槛。
func applyRiskModeStrategy(sc *strategy.Config, mode string) {
	if sc == nil {
		return
	}
	*sc = strategy.ApplyRiskMode(*sc, mode)
}

// filterStableBuys 对已通过统一风控闸门的决策再做风险风格过滤。
// 稳重模式下，任何来源（策略或 LLM 复核）的新增买入都必须满足稳定标的规则；卖出/持有不受影响。
func (l *Loop) filterStableBuys(quotes map[string]model.Stock, in []model.Decision) ([]model.Decision, []risk.Rejection) {
	if len(in) == 0 || l.prov.RiskMode() != config.RiskModeConservative {
		return in, nil
	}
	out := make([]model.Decision, 0, len(in))
	var rejected []risk.Rejection
	for _, d := range in {
		if d.Action == "buy" {
			name := d.Name
			if q, ok := quotes[d.Code]; ok && q.Name != "" {
				name = q.Name
			}
			if reason := l.prov.stableBuyBlockReason(d.Code, name); reason != "" {
				rejected = append(rejected, risk.Rejection{Code: d.Code, Action: d.Action, Reason: reason})
				continue
			}
		}
		out = append(out, d)
	}
	return out, rejected
}
