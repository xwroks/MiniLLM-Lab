package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// handleAdminSources 管理端「数据与来源」统一入口。
// 路径：/api/admin/sources/{overview|registry|quotes|runs|entitlements|quality|action}
func (a *app) handleAdminSources(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/admin/sources/")
	switch {
	case path == "overview" && r.Method == http.MethodGet:
		a.srcAdminOverview(w, r)
	case path == "registry" && r.Method == http.MethodGet:
		items := a.db.ListDataSources(r.URL.Query().Get("category"), r.URL.Query().Get("q"), false)
		out := make([]map[string]any, 0, len(items))
		for _, s := range items {
			out = append(out, sourceAdminMap(s))
		}
		writeJSON(w, map[string]any{"items": out, "total": len(out)})
	case path == "quotes" && r.Method == http.MethodGet:
		a.srcAdminQuotes(w, r)
	case path == "runs" && r.Method == http.MethodGet:
		writeJSON(w, map[string]any{"items": a.db.AdminSourceRuns(qInt(r, "limit", 30))})
	case path == "entitlements" && r.Method == http.MethodGet:
		writeJSON(w, a.db.AdminSourceEntitlements())
	case path == "quality" && r.Method == http.MethodGet:
		a.srcAdminQuality(w, r)
	case path == "action" && r.Method == http.MethodPost:
		a.srcAdminAction(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "数据来源接口不存在"})
	}
}

func (a *app) srcAdminOverview(w http.ResponseWriter, r *http.Request) {
	a.syncMarketSourceHealth()
	counts := a.db.SourceCounts()
	usage := a.db.AdminSourceUsage()
	snapshot := a.mgr.Gateway().SourceSnapshot()
	lastSource, lastAt, mixed := a.mgr.Gateway().LastQuoteMeta()
	runs := a.db.AdminSourceRuns(8)
	var lastSync map[string]any
	for _, job := range runs {
		if fmt.Sprint(job["type"]) == "market_sync" {
			lastSync = job
			break
		}
	}
	unhealthy := 0
	for _, s := range snapshot {
		if s.Failures > 0 || s.CooldownUntil != "" || s.ChartFailures > 0 {
			unhealthy++
		}
	}
	writeJSON(w, map[string]any{
		"version": appVersion, "counts": counts, "gateway": snapshot,
		"last_quote":  map[string]any{"source": lastSource, "at": fmtTimeValue(lastAt), "mixed": mixed},
		"usage_today": usage, "recent_runs": runs, "last_sync": lastSync,
		"unhealthy": unhealthy, "generated_at": time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (a *app) srcAdminQuotes(w http.ResponseWriter, r *http.Request) {
	a.syncMarketSourceHealth()
	items := a.db.ListDataSources("market", "", false)
	out := make([]map[string]any, 0, len(items))
	for _, s := range items {
		out = append(out, sourceAdminMap(s))
	}
	quality := a.db.AdminSourceQuality()
	writeJSON(w, map[string]any{
		"sources": out, "gateway": a.mgr.Gateway().SourceSnapshot(),
		"quality": quality, "last_quote": lastQuoteMap(a.mgr.Gateway().LastQuoteMeta()),
	})
}

func (a *app) srcAdminQuality(w http.ResponseWriter, r *http.Request) {
	q := a.db.AdminSourceQuality()
	writeJSON(w, map[string]any{
		"quality": q, "market": a.db.AdminMarketQuality(),
		"counts": a.db.SourceCounts(), "generated_at": time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (a *app) srcAdminAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action    string `json:"action"`
		ID        string `json:"id"`
		Published *bool  `json:"published"`
		Priority  *int   `json:"priority"`
		Quota     *int   `json:"quota"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	id := strings.TrimSpace(req.ID)
	before, ok := a.db.GetDataSource(id)
	if !ok {
		writeJSON(w, map[string]any{"error": "来源不存在"})
		return
	}
	var err error
	action := strings.TrimSpace(req.Action)
	switch action {
	case "publish", "unpublish":
		published := action == "publish"
		if req.Published != nil {
			published = *req.Published
		}
		if published && before.Category == "search" && before.Provider != "builtin" {
			writeJSON(w, map[string]any{"error": "该检索 Provider 尚未接入调用，P1 配置密钥后开放"})
			return
		}
		err = a.db.SetDataSourcePublished(id, published)
	case "priority":
		if req.Priority == nil {
			writeJSON(w, map[string]any{"error": "缺少优先级"})
			return
		}
		err = a.db.SetDataSourcePriority(id, *req.Priority)
	case "quota":
		if req.Quota == nil {
			writeJSON(w, map[string]any{"error": "缺少配额"})
			return
		}
		err = a.db.SetDataSourceQuota(id, *req.Quota, req.Note)
	default:
		writeJSON(w, map[string]any{"error": "不支持的动作"})
		return
	}
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	after, _ := a.db.GetDataSource(id)
	beforeJSON, _ := json.Marshal(sourceAdminMap(before))
	afterJSON, _ := json.Marshal(sourceAdminMap(after))
	a.auditV46(r, 0, "更新数据来源", "data_source", "warn", "ok", string(beforeJSON), string(afterJSON), action+" "+id)
	writeJSON(w, map[string]any{"ok": true, "item": sourceAdminMap(after)})
}

func (a *app) syncMarketSourceHealth() {
	for _, s := range a.mgr.Gateway().SourceSnapshot() {
		health := "unknown"
		if s.LastOK != "" {
			health = "ok"
		}
		if s.Failures > 0 || s.CooldownUntil != "" || s.ChartFailures > 0 {
			health = "degraded"
		}
		if s.LastOK == "" && s.Failures > 0 {
			health = "error"
		}
		latency := int(s.EWMAMs)
		if latency <= 0 {
			latency = int(s.ChartEWMAMs)
		}
		_ = a.db.UpdateDataSourceHealth(s.Name+"-qfq", health, latency, s.LastOK, s.LastError)
	}
}

func sourceAdminMap(s store.DataSource) map[string]any {
	return map[string]any{
		"id": s.ID, "category": s.Category, "name": s.Name, "provider": s.Provider,
		"endpoint": s.Endpoint, "status": s.Status, "health": s.Health,
		"health_label": healthLabel(s.Health), "published": s.Published, "published_bool": s.Published == 1,
		"user_selectable": s.UserSelectable, "priority": s.Priority, "weight": s.Weight,
		"quota_daily": s.QuotaDaily, "quota_note": s.QuotaNote, "latency_ms": s.LatencyMS,
		"last_ok_at": s.LastOKAt, "last_error": s.LastError, "last_checked_at": s.LastCheckedAt,
		"updated_at": s.UpdatedAt,
	}
}

func healthLabel(h string) string {
	switch h {
	case "ok":
		return "正常"
	case "degraded":
		return "降级"
	case "error":
		return "异常"
	default:
		return "待探测"
	}
}

func lastQuoteMap(source string, at time.Time, mixed bool) map[string]any {
	return map[string]any{"source": source, "at": fmtTimeValue(at), "mixed": mixed}
}

func fmtTimeValue(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// handleUserSources 用户端「数据与来源」入口。
// 路径：/api/sources/{catalog|preferences|usage|probe}
func (a *app) handleUserSources(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/sources/")
	switch {
	case path == "catalog" && r.Method == http.MethodGet:
		writeJSON(w, a.userSourceCatalog())
	case path == "preferences":
		if r.Method == http.MethodGet {
			writeJSON(w, map[string]any{"items": a.db.ListUserSourcePrefs(a.uid, "")})
			return
		}
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			a.saveUserSourcePrefs(w, r)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "请求方法不支持"})
	case path == "usage" && r.Method == http.MethodGet:
		writeJSON(w, a.db.SourceUsageSummary(a.uid))
	case path == "probe" && r.Method == http.MethodPost:
		// P0 只返回目录状态；真实外部探活在 v4.8.1 开放，避免用户触发平台外呼。
		var req struct {
			SourceID string `json:"source_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		s, ok := a.db.GetDataSource(req.SourceID)
		if !ok || s.Published != 1 {
			writeJSON(w, map[string]any{"error": "来源不可用"})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "source_id": s.ID, "health": s.Health, "probe_supported": false})
	default:
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "数据来源接口不存在"})
	}
}

func (a *app) userSourceCatalog() map[string]any {
	a.syncMarketSourceHealth()
	sources := a.db.ListDataSources("", "", true)
	prefs := a.db.ListUserSourcePrefs(a.uid, "")
	prefMap := map[string][]string{}
	for _, p := range prefs {
		prefMap[p.Category] = append(prefMap[p.Category], p.SourceID)
	}
	// 没有个人选择时，平台默认取该分类优先级最高的已发布可选来源。
	defaults := map[string]string{}
	for _, s := range sources {
		if s.UserSelectable == 1 {
			if defaults[s.Category] == "" {
				defaults[s.Category] = s.ID
			}
		}
	}
	byCat := map[string][]map[string]any{}
	for _, s := range sources {
		selected := false
		if s.UserSelectable == 1 {
			if ids, ok := prefMap[s.Category]; ok {
				for _, id := range ids {
					if id == s.ID {
						selected = true
					}
				}
			} else {
				selected = defaults[s.Category] == s.ID
			}
		}
		byCat[s.Category] = append(byCat[s.Category], map[string]any{
			"id": s.ID, "name": s.Name, "provider": s.Provider, "status": s.Status,
			"health": s.Health, "health_label": healthLabel(s.Health),
			"latency_ms": s.LatencyMS, "selectable": s.UserSelectable == 1,
			"published": s.Published == 1, "selected": selected,
			"quota_daily": s.QuotaDaily, "quota_note": s.QuotaNote,
		})
	}
	return map[string]any{
		"fairness": map[string]any{
			"market_locked": true,
			"note":          "行情、日 K、交易日历与公司行为由平台统一，用户不可切换，确保成交、结算与排名口径一致。",
		},
		"categories": []map[string]any{
			{"id": "market", "name": "行情与基础数据", "editable": false, "locked": true, "sources": byCat["market"]},
			{"id": "news", "name": "资讯来源", "editable": true, "locked": false, "sources": byCat["news"]},
			{"id": "search", "name": "检索来源", "editable": true, "locked": false, "sources": byCat["search"]},
			{"id": "llm", "name": "AI 模型", "editable": false, "locked": false, "sources": byCat["llm"]},
			{"id": "notify", "name": "通知渠道", "editable": false, "locked": false, "sources": byCat["notify"]},
		},
		"selected": prefMap, "defaults": defaults, "generated_at": time.Now().Format("2006-01-02 15:04:05"),
		"last_quote": lastQuoteMap(a.mgr.Gateway().LastQuoteMeta()),
	}
}

func (a *app) saveUserSourcePrefs(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Category  string   `json:"category"`
		SourceIDs []string `json:"source_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	category := strings.TrimSpace(req.Category)
	if category != "news" && category != "search" {
		writeJSON(w, map[string]any{"error": "该来源分类不允许用户切换"})
		return
	}
	allowed := map[string]bool{}
	for _, s := range a.db.ListDataSources(category, "", true) {
		if s.UserSelectable == 1 {
			allowed[s.ID] = true
		}
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(req.SourceIDs))
	for _, id := range req.SourceIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if !allowed[id] {
			writeJSON(w, map[string]any{"error": "来源未发布或不允许用户选择"})
			return
		}
		seen[id] = true
		clean = append(clean, id)
	}
	if err := a.db.SaveUserSourcePrefs(a.uid, category, clean); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	_ = a.db.User(a.uid).AppendAudit(&model.AuditLog{User: a.username, Action: "更新数据来源", Detail: category + ":" + strings.Join(clean, ","), CreatedAt: time.Now()})
	writeJSON(w, map[string]any{"ok": true, "category": category, "source_ids": clean})
}
