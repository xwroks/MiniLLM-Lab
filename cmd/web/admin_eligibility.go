package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/model"
)

// handleAdminEligibility 管理端资格策略与用户授权入口。
// 路径：/api/admin/eligibility/{policy|users|grant|revoke|events|impact}
func (a *app) handleAdminEligibility(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	if a.elig == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]any{"error": "资格服务未初始化", "code": "eligibility_unavailable"})
		return
	}
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/eligibility/"), "/")
	switch path {
	case "policy":
		a.adminEligibilityPolicy(w, r)
	case "users":
		a.adminEligibilityUsers(w, r)
	case "grant":
		a.adminEligibilityGrant(w, r, false)
	case "revoke":
		a.adminEligibilityGrant(w, r, true)
	case "events":
		a.adminEligibilityEvents(w, r)
	case "impact":
		a.adminEligibilityImpact(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "资格接口不存在", "code": 404})
	}
}

func (a *app) adminEligibilityPolicy(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		p := a.elig.Policy()
		writeJSON(w, map[string]any{
			"policy": p, "presets": []map[string]any{
				{"key": "game", "label": "游戏默认", "policy": eligibility.DefaultPolicy()},
				{"key": "strict", "label": "实盘参考", "policy": eligibility.StrictPolicy()},
			},
			"items": []map[string]any{
				{"capability": eligibility.CapGEM, "label": "创业板", "experience_days": p.ExperienceDays[eligibility.CapGEM], "min_assets_20d": p.MinAssets20d[eligibility.CapGEM], "require_quiz": p.RequireQuiz[eligibility.CapGEM]},
				{"capability": eligibility.CapSTAR, "label": "科创板", "experience_days": p.ExperienceDays[eligibility.CapSTAR], "min_assets_20d": p.MinAssets20d[eligibility.CapSTAR], "require_quiz": p.RequireQuiz[eligibility.CapSTAR]},
				{"capability": eligibility.CapBSE, "label": "北交所", "experience_days": p.ExperienceDays[eligibility.CapBSE], "min_assets_20d": p.MinAssets20d[eligibility.CapBSE], "require_quiz": p.RequireQuiz[eligibility.CapBSE]},
				{"capability": eligibility.CapETF, "label": "ETF / LOF", "experience_days": p.ExperienceDays[eligibility.CapETF], "min_assets_20d": p.MinAssets20d[eligibility.CapETF], "require_quiz": p.RequireQuiz[eligibility.CapETF]},
				{"capability": eligibility.CapCB, "label": "可转债", "experience_days": p.ExperienceDays[eligibility.CapCB], "min_assets_20d": p.MinAssets20d[eligibility.CapCB], "require_quiz": p.RequireQuiz[eligibility.CapCB]},
				{"capability": eligibility.CapST, "label": "ST / *ST", "experience_days": p.ExperienceDays[eligibility.CapST], "min_assets_20d": p.MinAssets20d[eligibility.CapST], "require_quiz": p.RequireQuiz[eligibility.CapST]},
			},
		})
	case http.MethodPost:
		var req struct {
			Preset string              `json:"preset"`
			Policy *eligibility.Policy `json:"policy"`
			Reason string              `json:"reason"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, map[string]any{"error": "参数错误", "code": 400})
			return
		}
		var p eligibility.Policy
		switch {
		case strings.TrimSpace(req.Preset) == "strict":
			p = eligibility.StrictPolicy()
		case strings.TrimSpace(req.Preset) == "game":
			p = eligibility.DefaultPolicy()
		case req.Policy != nil:
			p = *req.Policy
		default:
			writeJSON(w, map[string]any{"error": "缺少 policy 或 preset", "code": 400})
			return
		}
		if err := a.elig.SetPolicy(p, a.username, req.Reason); err != nil {
			writeJSON(w, map[string]any{"error": err.Error(), "code": "eligibility_policy_invalid"})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "policy": a.elig.Policy()})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
	}
}

func (a *app) adminEligibilityUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	limit := qInt(r, "limit", 100)
	if limit <= 0 || limit > 300 {
		limit = 100
	}
	users := a.db.ListUsers()
	out := make([]map[string]any, 0, len(users))
	counts := map[string]int{"granted": 0, "eligible": 0, "quiz_required": 0, "denied": 0, "restricted": 0}
	total := 0
	for _, u := range users {
		if u.Role == "admin" {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(u.Username+" "+u.Nickname), q) {
			continue
		}
		acct, _ := a.db.User(u.ID).LoadAccount()
		caps, cur, err := a.elig.Capabilities(u.ID, &u, acct, nil)
		if err != nil {
			continue
		}
		statuses := map[string]any{}
		allowed := []string{}
		restricted := false
		for _, c := range caps {
			statuses[string(c.Key)] = map[string]any{"status": c.Status, "allowed": c.Allowed, "label": c.Label, "valid_until": c.ValidUntil, "reason": c.Reason}
			if c.Allowed {
				allowed = append(allowed, c.Label)
			} else {
				restricted = true
			}
		}
		if statusFilter != "" {
			if statusFilter == "restricted" && !restricted {
				continue
			} else if statusFilter != "restricted" && !strings.Contains(strings.ToLower(strings.Join(allowed, ",")), statusFilter) && !strings.Contains(strings.ToLower(mustJSON(statuses)), statusFilter) {
				continue
			}
		}
		total++
		for _, c := range caps {
			counts[c.Status]++
		}
		if restricted {
			counts["restricted"]++
		}
		row := map[string]any{
			"user_id": u.ID, "username": u.Username, "nickname": u.Nickname, "status": u.Status,
			"created_at": u.CreatedAt, "current": cur, "capabilities": statuses,
			"allowed": allowed, "restricted": restricted,
		}
		if len(out) < limit {
			out = append(out, row)
		}
	}
	writeJSON(w, map[string]any{"items": out, "counts": counts, "total": total, "limit": limit, "policy": a.elig.Policy()})
}

func (a *app) adminEligibilityGrant(w http.ResponseWriter, r *http.Request, revoke bool) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	var req struct {
		UserID     int64  `json:"user_id"`
		Capability string `json:"capability"`
		Reason     string `json:"reason"`
		ValidDays  int    `json:"valid_days"`
		Evidence   string `json:"evidence"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 {
		writeJSON(w, map[string]any{"error": "参数错误：user_id 必填", "code": 400})
		return
	}
	u, err := a.db.GetUserByID(req.UserID)
	if err != nil || u == nil {
		writeJSON(w, map[string]any{"error": "用户不存在", "code": 404})
		return
	}
	var view *eligibility.CapabilityView
	if revoke {
		view, err = a.elig.Revoke(req.UserID, req.Capability, req.Reason, a.username)
	} else {
		view, err = a.elig.Grant(req.UserID, req.Capability, req.Reason, a.username, req.ValidDays, req.Evidence)
	}
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error(), "code": "eligibility_admin_denied"})
		return
	}
	if revoke {
		// 撤销后立即停机，防止旧快照的自动交易继续执行；用户重新开启自动模式时会重新解析资格。
		a.stopUserAutomation(req.UserID, "交易资格被撤销")
	}
	a.refreshUserEligibilityScope(req.UserID)
	writeJSON(w, map[string]any{"ok": true, "capability": view, "user_id": req.UserID})
}

// refreshUserEligibilityScope 在管理端授权变更后立即刷新该用户 Loop 的资格快照。
func (a *app) refreshUserEligibilityScope(uid int64) {
	u, err := a.db.GetUserByID(uid)
	if err != nil || u == nil {
		return
	}
	us := a.db.User(uid)
	acct, _ := us.LoadAccount()
	trades, _ := us.LoadTrades()
	scope, err := a.elig.Resolve(uid, u, acct, trades)
	if err != nil {
		scope = eligibility.DenyAll(uid, "admin_refresh_deny")
	}
	if l := a.mgr.For(uid); l != nil {
		l.SetEligibilityScope(scope)
	}
}

func (a *app) adminEligibilityEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	uid := int64(0)
	if v := strings.TrimSpace(r.URL.Query().Get("user_id")); v != "" {
		uid, _ = strconv.ParseInt(v, 10, 64)
	}
	var events []model.EligibilityEvent
	var err error
	if uid > 0 {
		events, err = a.db.EligibilityEvents(uid, qInt(r, "limit", 100))
	} else {
		events, err = a.db.EligibilityEventsGlobal(qInt(r, "limit", 100))
	}
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error(), "code": 500})
		return
	}
	writeJSON(w, map[string]any{"items": events})
}

func (a *app) adminEligibilityImpact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	caps := []eligibility.Capability{eligibility.CapGEM, eligibility.CapSTAR, eligibility.CapBSE, eligibility.CapETF, eligibility.CapCB, eligibility.CapST}
	type capCount struct {
		granted, eligible, denied int
	}
	byCap := make(map[eligibility.Capability]*capCount, len(caps))
	for _, c := range caps {
		byCap[c] = &capCount{}
	}
	users := a.db.ListUsers()
	for _, u := range users {
		if u.Role == "admin" {
			continue
		}
		acct, _ := a.db.User(u.ID).LoadAccount()
		views, _, err := a.elig.Capabilities(u.ID, &u, acct, nil)
		if err != nil {
			continue
		}
		for _, v := range views {
			st := byCap[v.Key]
			if st == nil {
				continue
			}
			switch v.Status {
			case "granted":
				st.granted++
			case "eligible", "quiz_required":
				st.eligible++
			default:
				st.denied++
			}
		}
	}
	out := make([]map[string]any, 0, len(caps))
	for _, c := range caps {
		st := byCap[c]
		req := a.elig.Policy().Requirement(c)
		out = append(out, map[string]any{
			"capability": c, "label": eligibility.CapabilityLabel(c), "requirement": req,
			"granted": st.granted, "eligible": st.eligible, "denied": st.denied,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i]["label"].(string) < out[j]["label"].(string) })
	writeJSON(w, map[string]any{"items": out})
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
