package main

import (
	"net/http"

	"aiguling/pkg/risk"
	"aiguling/pkg/sector"
)

// handlePortfolioRisk 返回当前用户的组合风控快照：在险 R、回撤、行业权重与阈值。
func (a *app) handlePortfolioRisk(w http.ResponseWriter, r *http.Request) {
	acct := a.mgr.For(a.uid).Account()
	if acct == nil {
		writeJSON(w, map[string]any{"error": "账户不存在"})
		return
	}
	l := risk.PortfolioLimitsFromConfig(a.config())
	peak, _ := a.db.User(a.uid).PeakEquity()
	if acct.InitialCapital > peak {
		peak = acct.InitialCapital
	}
	equity := acct.TotalAssets()
	weights := map[string]float64{}
	for _, p := range acct.Positions {
		mv := p.MarketValue
		if mv <= 0 && p.Shares > 0 {
			mv = float64(p.Shares) * p.CurrentPrice
		}
		weights[sector.Name(p.Code)] += mv
	}
	if equity > 0 {
		for k, v := range weights {
			weights[k] = v / equity
		}
	}
	stopOf := func(code string) float64 {
		if a.riskUnit == nil {
			return 0
		}
		return a.riskUnit.Get(code)
	}
	writeJSON(w, map[string]any{
		"ok":                 true,
		"equity":             equity,
		"peak_equity":        peak,
		"drawdown_pct":       risk.DrawdownPct(peak, equity),
		"heat_r":             risk.PortfolioHeatRAt(acct, l, stopOf),
		"max_risk_r":         l.MaxRiskR,
		"warn_effective_pct": effectiveDrawdownWarnPct(l),
		"sector_weights":     weights,
		"limits":             l,
		"risk_units":         a.riskUnitSize(),
	})
}

// handleOrders 玩家端订单只读查询。手工下单已下线，所有订单由 AI 决策产生。
func (a *app) handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]any{"ok": false, "error": "手工下单已下线，订单只能由 AI 决策产生", "code": "manual_disabled"})
		return
	}
	list, err := a.orders.List(a.uid, qInt(r, "limit", 100))
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "orders": list, "trading_open": a.tradingOpen()})
}
