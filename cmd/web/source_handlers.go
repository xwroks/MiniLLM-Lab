package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"aiguling/pkg/model"
	"aiguling/pkg/sourcehealth"
	"aiguling/pkg/store"
)

// handleAdminSources 管理端「数据与来源」统一入口。
// 路径：/api/admin/sources/{overview|registry|quotes|runs|entitlements|quality|health|create|update|delete|test|check-all|health-settings|action}
func (a *app) handleAdminSources(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/admin/sources/")
	switch {
	case path == "overview" && r.Method == http.MethodGet:
		a.srcAdminOverview(w, r)
	case path == "registry" && r.Method == http.MethodGet:
		category := strings.TrimSpace(r.URL.Query().Get("category"))
		scope := strings.TrimSpace(r.URL.Query().Get("scope"))
		items := a.db.ListDataSources(category, r.URL.Query().Get("q"), false)
		out := make([]map[string]any, 0, len(items))
		for _, s := range items {
			// 未指定分类时，默认只返回财经数据来源；AI/通知属于服务通道。
			// 显式 category 查询保留，供「资讯与检索」「AI 与通知」二级页使用。
			if category == "" {
				if scope == "service" && !sourceIsServiceCategory(s.Category) {
					continue
				}
				if scope != "all" && scope != "service" && !sourceIsDataCategory(s.Category) {
					continue
				}
			}
			out = append(out, sourceAdminMap(s))
		}
		writeJSON(w, map[string]any{"items": out, "total": len(out), "scope": scope, "category": category})
	case path == "quotes" && r.Method == http.MethodGet:
		a.srcAdminQuotes(w, r)
	case path == "runs" && r.Method == http.MethodGet:
		writeJSON(w, map[string]any{"items": a.db.AdminSourceRuns(qInt(r, "limit", 30))})
	case path == "entitlements" && r.Method == http.MethodGet:
		writeJSON(w, a.db.AdminSourceEntitlements())
	case path == "quality" && r.Method == http.MethodGet:
		a.srcAdminQuality(w, r)
	case path == "health" && r.Method == http.MethodGet:
		a.srcAdminHealthInfo(w, r)
	case path == "create" && r.Method == http.MethodPost:
		a.srcAdminSave(w, r, true)
	case path == "update" && r.Method == http.MethodPost:
		a.srcAdminSave(w, r, false)
	case path == "delete" && r.Method == http.MethodPost:
		a.srcAdminDelete(w, r)
	case path == "test" && r.Method == http.MethodPost:
		a.srcAdminTest(w, r)
	case path == "check-all" && r.Method == http.MethodPost:
		a.srcAdminCheckAll(w, r)
	case path == "health-settings" && r.Method == http.MethodPost:
		a.srcAdminHealthSettings(w, r)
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
	serviceCounts := a.db.ServiceSourceCounts()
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
	market := a.market.Status()
	if market.Health != "ok" && market.Health != "unknown" {
		unhealthy++
	}
	writeJSON(w, map[string]any{
		"version": appVersion, "counts": counts, "service_counts": serviceCounts, "gateway": snapshot,
		"market":      market,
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
		"counts": a.db.SourceCounts(), "service_counts": a.db.ServiceSourceCounts(),
		"generated_at": time.Now().Format("2006-01-02 15:04:05"),
	})
}

type sourcePayload struct {
	ID             string  `json:"id"`
	Category       string  `json:"category"`
	Name           string  `json:"name"`
	Provider       string  `json:"provider"`
	Endpoint       string  `json:"endpoint"`
	ProbePath      string  `json:"probe_path"`
	Status         string  `json:"status"`
	Priority       int     `json:"priority"`
	Weight         float64 `json:"weight"`
	QuotaDaily     int     `json:"quota_daily"`
	QuotaNote      string  `json:"quota_note"`
	AccessTier     string  `json:"access_tier"`
	UnitCost       float64 `json:"unit_cost"`
	BillingNote    string  `json:"billing_note"`
	Published      bool    `json:"published"`
	UserSelectable bool    `json:"user_selectable"`
}

var sourceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,63}$`)

func (a *app) srcAdminSave(w http.ResponseWriter, r *http.Request, create bool) {
	var p sourcePayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	var before store.DataSource
	var exists bool
	if !create {
		before, exists = a.db.GetDataSource(p.ID)
		if !exists {
			writeJSON(w, map[string]any{"error": "来源不存在"})
			return
		}
		if store.IsBuiltinDataSource(before.ID) {
			// 内置来源的接入身份不可改，避免改动后与实际调用链路不一致。
			p.ID, p.Category, p.Provider = before.ID, before.Category, before.Provider
			p.Endpoint, p.ProbePath = before.Endpoint, before.ProbePath
		} else {
			// 自定义来源接入后分类不可改，避免绕过 news/search 的用户可选约束。
			p.Category = before.Category
		}
	}
	if create && strings.TrimSpace(p.ID) == "" {
		p.ID = fmt.Sprintf("custom-%s-%d", p.Category, time.Now().UnixNano())
	}
	if err := normalizeSourcePayload(&p); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if create && !sourceIsDataCategory(p.Category) {
		writeJSON(w, map[string]any{"error": "数据来源仅允许行情/财经资讯/财经检索分类；AI 模型与通知属于服务通道"})
		return
	}
	if p.Published && !sourceCanPublish(before) {
		if create {
			writeJSON(w, map[string]any{"error": "新增来源先登记和测试；接入适配器后才能发布"})
			return
		}
		writeJSON(w, map[string]any{"error": "该来源尚未接入调用，不能发布；可先登记和测试"})
		return
	}
	if p.UserSelectable && !p.Published {
		writeJSON(w, map[string]any{"error": "用户可选来源必须已发布"})
		return
	}
	if p.UserSelectable && p.Category != "news" && p.Category != "search" {
		writeJSON(w, map[string]any{"error": "仅资讯与检索来源允许用户选择"})
		return
	}
	if p.Published && p.Status != "active" {
		writeJSON(w, map[string]any{"error": "停用来源不能发布"})
		return
	}
	s := store.DataSource{
		ID: p.ID, Category: p.Category, Name: p.Name, Provider: p.Provider,
		Endpoint: p.Endpoint, ProbePath: p.ProbePath, Status: p.Status,
		Priority: p.Priority, Weight: p.Weight, QuotaDaily: p.QuotaDaily,
		QuotaNote: p.QuotaNote, AccessTier: p.AccessTier, UnitCost: p.UnitCost, BillingNote: p.BillingNote,
		Published: boolToInt(p.Published), UserSelectable: boolToInt(p.UserSelectable),
	}
	if create {
		if _, ok := a.db.GetDataSource(s.ID); ok {
			writeJSON(w, map[string]any{"error": "来源 ID 已存在"})
			return
		}
		if err := a.db.CreateDataSource(s); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
	} else {
		// 保留原分类与健康状态；UpdateDataSource 只更新可编辑字段。
		s.Category = before.Category
		if err := a.db.UpdateDataSource(s); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
	}
	after, _ := a.db.GetDataSource(s.ID)
	beforeJSON, _ := json.Marshal(sourceAdminMap(before))
	afterJSON, _ := json.Marshal(sourceAdminMap(after))
	action := "更新数据来源"
	if create {
		action = "新增数据来源"
		beforeJSON = []byte(`{}`)
	}
	a.auditV46(r, 0, action, "data_source", "warn", "ok", string(beforeJSON), string(afterJSON), action+" "+s.ID)
	writeJSON(w, map[string]any{"ok": true, "item": sourceAdminMap(after), "created": create})
}

func normalizeSourcePayload(p *sourcePayload) error {
	p.ID = strings.TrimSpace(p.ID)
	p.Category = strings.TrimSpace(p.Category)
	p.Name = strings.TrimSpace(p.Name)
	p.Provider = strings.TrimSpace(p.Provider)
	p.Endpoint = strings.TrimSpace(p.Endpoint)
	p.ProbePath = strings.TrimSpace(p.ProbePath)
	p.Status = strings.TrimSpace(p.Status)
	p.QuotaNote = strings.TrimSpace(p.QuotaNote)
	p.AccessTier = strings.TrimSpace(strings.ToLower(p.AccessTier))
	p.BillingNote = strings.TrimSpace(p.BillingNote)
	if p.AccessTier == "" {
		p.AccessTier = "free"
	}
	switch p.AccessTier {
	case "free", "metered", "paid":
	default:
		return fmt.Errorf("访问层级只能是 free / metered / paid")
	}
	if p.UnitCost < 0 {
		p.UnitCost = 0
	}
	if p.UnitCost > 10000 {
		return fmt.Errorf("单次成本不能超过 10000")
	}
	if n := utf8.RuneCountInString(p.BillingNote); n > 200 {
		return fmt.Errorf("计费说明不能超过 200 字")
	}
	switch p.Category {
	case "market", "news", "search", "llm", "notify":
	default:
		return fmt.Errorf("来源分类无效")
	}
	if !sourceIDPattern.MatchString(p.ID) {
		return fmt.Errorf("来源 ID 只允许 3-64 位小写字母、数字、点、下划线或短横线")
	}
	if n := utf8.RuneCountInString(p.Name); n < 1 || n > 40 {
		return fmt.Errorf("来源名称需为 1-40 个字符")
	}
	if n := utf8.RuneCountInString(p.Provider); n < 1 || n > 40 {
		return fmt.Errorf("Provider 需为 1-40 个字符")
	}
	if n := utf8.RuneCountInString(p.QuotaNote); n > 200 {
		return fmt.Errorf("配额说明不能超过 200 字")
	}
	if p.Status == "" {
		p.Status = "active"
	}
	if p.Status != "active" && p.Status != "disabled" {
		return fmt.Errorf("状态只能是 active 或 disabled")
	}
	if p.Priority < 0 || p.Priority > 9999 {
		return fmt.Errorf("优先级需在 0-9999 之间")
	}
	if p.Weight <= 0 {
		p.Weight = 1
	}
	if p.Weight > 100 {
		p.Weight = 100
	}
	if p.QuotaDaily < 0 {
		p.QuotaDaily = 0
	}
	if p.QuotaDaily > 10000000 {
		p.QuotaDaily = 10000000
	}
	if p.ProbePath != "" && !strings.HasPrefix(p.ProbePath, "/") {
		return fmt.Errorf("探活路径必须以 / 开头")
	}
	if n := utf8.RuneCountInString(p.ProbePath); n > 200 {
		return fmt.Errorf("探活路径不能超过 200 字")
	}
	if p.Endpoint != "" {
		if _, err := sourcehealth.BuildURL(p.Endpoint, p.ProbePath); err != nil {
			return fmt.Errorf("端点校验失败: %w", err)
		}
	} else if p.ProbePath != "" {
		return fmt.Errorf("未配置端点时不能填写探活路径")
	}
	return nil
}

func (a *app) srcAdminDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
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
	if store.IsBuiltinDataSource(id) {
		writeJSON(w, map[string]any{"error": "内置来源不可删除，可停用或下架"})
		return
	}
	if before.Published == 1 {
		writeJSON(w, map[string]any{"error": "请先下架来源再删除"})
		return
	}
	if err := a.db.DeleteDataSource(id); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	beforeJSON, _ := json.Marshal(sourceAdminMap(before))
	a.auditV46(r, 0, "删除数据来源", "data_source", "warn", "ok", string(beforeJSON), `{}`, id)
	writeJSON(w, map[string]any{"ok": true, "id": id})
}

func (a *app) srcAdminHealthInfo(w http.ResponseWriter, r *http.Request) {
	auto, interval, lastRun := a.db.SourceHealthSettings()
	checks := a.db.ListSourceHealthChecks(20)
	names := map[string]string{}
	checkable := 0
	for _, s := range a.db.ListDataSources("", "", false) {
		names[s.ID] = s.Name
		if sourceCanTest(s) {
			checkable++
		}
	}
	items := make([]map[string]any, 0, len(checks))
	for _, c := range checks {
		items = append(items, map[string]any{
			"id": c.ID, "source_id": c.SourceID, "source_name": names[c.SourceID],
			"trigger_type": c.TriggerType, "health": c.Health, "health_label": healthLabel(c.Health),
			"status_code": c.StatusCode, "latency_ms": c.LatencyMS, "error": c.Error, "checked_at": c.CheckedAt,
		})
	}
	writeJSON(w, map[string]any{
		"settings":  map[string]any{"auto": auto, "interval_sec": interval, "last_run": lastRun},
		"checkable": checkable, "checks": items,
	})
}

func (a *app) srcAdminHealthSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled     bool `json:"enabled"`
		IntervalSec int  `json:"interval_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if req.IntervalSec < 60 || req.IntervalSec > 86400 {
		writeJSON(w, map[string]any{"error": "检查间隔需在 60-86400 秒之间"})
		return
	}
	if err := a.db.SetSourceHealthSettings(req.Enabled, req.IntervalSec); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if req.Enabled {
		_ = a.db.MarkSourceHealthRun("") // 下一次循环立即补一次
	}
	a.auditV46(r, 0, "更新来源健康检查设置", "data_source", "warn", "ok", "", fmt.Sprintf(`{"auto":%v,"interval_sec":%d}`, req.Enabled, req.IntervalSec), "source_health")
	writeJSON(w, map[string]any{"ok": true, "enabled": req.Enabled, "interval_sec": req.IntervalSec})
}

func (a *app) srcAdminTest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	s, ok := a.db.GetDataSource(req.ID)
	if !ok {
		writeJSON(w, map[string]any{"error": "来源不存在"})
		return
	}
	if !sourceCanTest(s) {
		writeJSON(w, map[string]any{"error": "该来源类型或端点不支持通用探活"})
		return
	}
	res := a.probeSourceSerialized(s, "manual")
	a.auditV46(r, 0, "测试数据来源", "data_source", "warn", "ok", "", fmt.Sprintf(`{"source_id":%q,"health":%q,"status_code":%d,"latency_ms":%d}`, s.ID, res.Health, res.StatusCode, res.LatencyMS), s.ID)
	out := map[string]any{
		"ok": res.OK, "source_id": s.ID, "name": s.Name, "health": res.Health,
		"health_label": healthLabel(res.Health), "status_code": res.StatusCode,
		"latency_ms": res.LatencyMS, "error": res.Error, "probed_url": res.ProbedURL, "checked_at": res.CheckedAt,
	}
	if res.Error != "" && !res.OK {
		out["error"] = res.Error
	}
	writeJSON(w, out)
}

func (a *app) srcAdminCheckAll(w http.ResponseWriter, r *http.Request) {
	results := a.runSourceHealthChecks("manual")
	okCount := 0
	for _, x := range results {
		if x.OK {
			okCount++
		}
	}
	a.auditV46(r, 0, "批量检查数据来源", "data_source", "warn", "ok", "", fmt.Sprintf(`{"checked":%d,"ok":%d}`, len(results), okCount), "source_health")
	writeJSON(w, map[string]any{"ok": true, "checked": len(results), "ok_count": okCount, "results": results})
}

func sourceCanPublish(s store.DataSource) bool {
	switch s.ID {
	case "tencent-qfq", "sina-qfq", "sohu-qfq", "eastmoney-qfq", "eastmoney-market",
		"eastmoney-news", "sina-news", "ths-news", "yicai-news", "wscn-news",
		"search-builtin",
		"llm-platform", "llm-personal",
		"notify-wechat", "notify-feishu", "notify-email":
		return true
	default:
		return false
	}
}

func sourceCanTest(s store.DataSource) bool {
	if strings.TrimSpace(s.Endpoint) == "" {
		return false
	}
	return sourceIsDataCategory(s.Category)
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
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
		if published {
			if !sourceCanPublish(before) {
				writeJSON(w, map[string]any{"error": "该来源尚未接入调用，不能发布；可先登记和测试"})
				return
			}
			if before.Status != "active" {
				writeJSON(w, map[string]any{"error": "停用来源不能发布"})
				return
			}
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
		// 网关尚未产生任何成功或失败记录时不写库，避免覆盖通用探活结果。
		if s.LastOK == "" && s.Failures == 0 && s.ChartFailures == 0 && s.CooldownUntil == "" {
			continue
		}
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
		"endpoint": s.Endpoint, "probe_path": s.ProbePath, "status": s.Status, "health": s.Health,
		"health_label": healthLabel(s.Health), "published": s.Published, "published_bool": s.Published == 1,
		"user_selectable": s.UserSelectable, "priority": s.Priority, "weight": s.Weight,
		"quota_daily": s.QuotaDaily, "quota_note": s.QuotaNote, "latency_ms": s.LatencyMS,
		"access_tier": s.AccessTier, "access_label": accessLabel(s.AccessTier),
		"unit_cost": s.UnitCost, "billing_note": s.BillingNote,
		"last_ok_at": s.LastOKAt, "last_error": s.LastError, "last_checked_at": s.LastCheckedAt,
		"updated_at": s.UpdatedAt, "builtin": store.IsBuiltinDataSource(s.ID),
		"publishable": sourceCanPublish(s), "testable": sourceCanTest(s),
		"data_source": sourceIsDataCategory(s.Category), "service": sourceIsServiceCategory(s.Category),
		"scope_label": sourceScopeLabel(s.Category),
	}
}

// 财经数据来源分类：行情与基础数据、财经资讯、财经检索。
var sourceDataCategories = map[string]bool{"market": true, "news": true, "search": true}

// 服务通道分类：AI 模型与通知，不计入数据来源目录。
var sourceServiceCategories = map[string]bool{"llm": true, "notify": true}

func sourceIsDataCategory(category string) bool {
	return sourceDataCategories[strings.TrimSpace(category)]
}

func sourceIsServiceCategory(category string) bool {
	return sourceServiceCategories[strings.TrimSpace(category)]
}

func sourceScopeLabel(category string) string {
	if sourceIsDataCategory(category) {
		return "财经数据"
	}
	if sourceIsServiceCategory(category) {
		return "服务通道"
	}
	return "未知"
}

func accessLabel(tier string) string {
	switch tier {
	case "paid":
		return "付费"
	case "metered":
		return "按量计费"
	default:
		return "免费"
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
	case "unconfigured":
		return "未配置"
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
	cfgLLM := a.config().LLM
	llmConfigured := cfgLLM.Enabled && strings.TrimSpace(cfgLLM.BaseURL) != "" && strings.TrimSpace(cfgLLM.APIKey) != ""
	llmModel := strings.TrimSpace(cfgLLM.ModelDeep)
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
		status, health := s.Status, s.Health
		// 平台默认模型未配置时如实标注，避免用户端显示“平台统一可用”却实际走规则引擎。
		if s.ID == "llm-platform" && !llmConfigured {
			status, health = "unconfigured", "unconfigured"
		}
		byCat[s.Category] = append(byCat[s.Category], map[string]any{
			"id": s.ID, "name": s.Name, "provider": s.Provider, "status": status,
			"health": health, "health_label": healthLabel(health),
			"latency_ms": s.LatencyMS, "selectable": s.UserSelectable == 1,
			"published": s.Published == 1, "selected": selected,
			"quota_daily": s.QuotaDaily, "quota_note": s.QuotaNote,
			"quota_used":  a.db.SourceUsageToday(s.ID),
			"access_tier": s.AccessTier, "access_label": accessLabel(s.AccessTier),
			"unit_cost": s.UnitCost, "billing_note": s.BillingNote,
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
		"llm_platform": map[string]any{
			"configured": llmConfigured, "enabled": cfgLLM.Enabled,
			"model": llmModel, "label": map[bool]string{true: "平台已配置", false: "未配置·规则引擎"}[llmConfigured],
		},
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
