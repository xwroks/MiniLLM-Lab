package main

import (
	"fmt"
	"net/http"
	"time"

	"aiguling/pkg/order"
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
	l := risk.DefaultPortfolioLimits()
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
		"ok":             true,
		"equity":         equity,
		"peak_equity":    peak,
		"drawdown_pct":   risk.DrawdownPct(peak, equity),
		"heat_r":         risk.PortfolioHeatRAt(acct, l, stopOf),
		"max_risk_r":     l.MaxRiskR,
		"sector_weights": weights,
		"limits":         l,
		"risk_units":     a.riskUnitSize(),
	})
}

// handleOrders 玩家端订单查询与创建。
func (a *app) handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := a.orders.List(a.uid, qInt(r, "limit", 100))
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "orders": list, "trading_open": a.tradingOpen()})
	case http.MethodPost:
		if !a.ensureTradingOpen(w) {
			return
		}
		var req order.PlaceRequest
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, map[string]any{"error": "参数错误"})
			return
		}
		req.UserID = a.uid
		req.Actor = "human"
		req.StrategyID = ""
		req.Scope = a.scope
		if req.IdempotencyKey == "" {
			req.IdempotencyKey = fmt.Sprintf("manual-%d-%d", a.uid, time.Now().UnixNano())
		}
		o, err := a.orders.Place(r.Context(), req)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.recordAudit(a.username, "手工下单", fmt.Sprintf("%s %s %d股 %s", o.Side, o.Code, o.Shares, o.OrderType))
		writeJSON(w, map[string]any{"ok": true, "order": o})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// handleOrderPreview 下单前预览：费用、可用资金/持仓、风控拒绝原因。
func (a *app) handleOrderPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req order.PlaceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	req.UserID = a.uid
	req.Actor = "human"
	req.StrategyID = ""
	req.Scope = a.scope
	p, err := a.orders.Preview(r.Context(), req)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "preview": p, "trading_open": a.tradingOpen()})
}

// handleOrderBracket 玩家端 OCO 组合单：同时挂止损与止盈，一腿成交另一腿自动撤销。
func (a *app) handleOrderBracket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !a.ensureTradingOpen(w) {
		return
	}
	var req order.BracketRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	req.UserID = a.uid
	req.Actor = "human"
	req.StrategyID = ""
	req.Scope = a.scope
	stop, tp, err := a.orders.PlaceBracket(r.Context(), req)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.recordAudit(a.username, "组合单", fmt.Sprintf("%s %s %d股 止损%.3f 止盈%.3f", req.Side, req.Code, req.Shares, req.StopPrice, req.TakeProfitPrice))
	writeJSON(w, map[string]any{"ok": true, "stop": stop, "take_profit": tp})
}

// handleOrderCancel 撤销未完成订单。
func (a *app) handleOrderCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		ID     int64  `json:"id"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeJSON(w, map[string]any{"error": "订单号无效"})
		return
	}
	if req.Reason == "" {
		req.Reason = "用户撤单"
	}
	if err := a.orders.Cancel(a.uid, req.ID, req.Reason); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.recordAudit(a.username, "撤单", fmt.Sprintf("订单#%d %s", req.ID, req.Reason))
	writeJSON(w, map[string]any{"ok": true})
}
