package main

import (
	"encoding/json"
	"net/http"

	"aiguling/pkg/model"
)

// ensureTradesLoaded 按需加载当前用户成交，供资格中心视图计算使用。
func (a *app) ensureTradesLoaded() {
	if a.store == nil {
		return
	}
	a.loadTrades()
}

// handleMeEligibility 用户端资格中心：返回各板块状态、门槛、当前资产/经验与申请入口。
func (a *app) handleMeEligibility(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	if a.elig == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]any{"error": "资格服务未初始化", "code": "eligibility_unavailable"})
		return
	}
	a.ensureTradesLoaded()
	switch r.Method {
	case http.MethodGet:
		caps, cur, err := a.elig.Capabilities(a.uid, a.user, a.acct, a.trades)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			writeJSON(w, map[string]any{"error": "读取交易资格失败: " + err.Error(), "code": "eligibility_error"})
			return
		}
		scope, _ := a.elig.Resolve(a.uid, a.user, a.acct, a.trades)
		events, _ := a.db.EligibilityEvents(a.uid, 20)
		p := a.elig.Policy()
		writeJSON(w, map[string]any{
			"user_id": a.uid, "capabilities": caps, "current": cur,
			"scope": scope, "boards": scope.Visibility(), "events": events,
			"policy":     map[string]any{"version": p.Version, "preset": p.Preset, "note": p.Note},
			"disclaimer": "资格仅用于游戏内模拟交易，不构成真实证券开户或投资建议",
		})
	case http.MethodPost:
		// POST 仅用于风险确认后申请，避免前端把 GET 缓存当成授权。
		writeJSON(w, map[string]any{"error": "请使用 /api/me/eligibility/apply 提交申请", "code": 405})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
	}
}

// handleMeEligibilityApply 用户申请板块资格；符合条件并确认风险后即时授予。
func (a *app) handleMeEligibilityApply(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	a.ensureTradesLoaded()
	var req struct {
		Capability string `json:"capability"`
		Confirm    bool   `json:"confirm_risk"`
		Reason     string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误", "code": 400})
		return
	}
	view, err := a.elig.Apply(a.uid, req.Capability, req.Confirm, req.Reason, a.user, a.acct, a.trades)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error(), "code": "eligibility_apply_denied", "capability": view})
		return
	}
	scope, _ := a.elig.Resolve(a.uid, a.user, a.acct, a.trades)
	a.l.SetEligibilityScope(scope)
	caps, cur, _ := a.elig.Capabilities(a.uid, a.user, a.acct, a.trades)
	writeJSON(w, map[string]any{"ok": true, "capability": view, "capabilities": caps, "current": cur, "scope": scope})
}

// handleMeEligibilityQuiz 记录风险揭示确认，不授予资格；用于 ST 或申请前确认。
func (a *app) handleMeEligibilityQuiz(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	a.ensureTradesLoaded()
	p := a.elig.Policy()
	if err := a.db.SetRiskQuiz(a.uid, p.Version); err != nil {
		writeJSON(w, map[string]any{"error": "保存风险确认失败: " + err.Error(), "code": 500})
		return
	}
	_ = a.db.AppendEligibilityEvent(model.EligibilityEvent{
		UserID: a.uid, Action: "quiz", AfterStatus: "confirmed", Reason: "用户确认风险揭示",
		Operator: a.username, SnapshotJSON: p.Version,
	})
	caps, cur, _ := a.elig.Capabilities(a.uid, a.user, a.acct, a.trades)
	writeJSON(w, map[string]any{"ok": true, "capabilities": caps, "current": cur})
}
