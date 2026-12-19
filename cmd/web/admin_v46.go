package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/datasync"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/notify"
	"aiguling/pkg/store"
)

// handleAdminV46 管理端 v4.6 查询与受控动作的统一入口。
// 所有写操作都必须落审计；不做物理删除。
func (a *app) handleAdminV46(w http.ResponseWriter, r *http.Request) {
	// 统一使用请求视图：包含当前管理员 uid/username/adminLevel，便于权限矩阵与审计记录。
	if c, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && c != nil {
		a = c
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/admin/v46/")
	switch {
	case path == "admins" && r.Method == "GET":
		a.v46Admins(w, r)
	case path == "admin-level" && r.Method == "POST":
		a.v46AdminLevel(w, r)
	case path == "audit-export" && r.Method == "GET":
		a.v46AuditExport(w, r)
	case path == "audit-verify" && r.Method == "GET":
		a.v46AuditVerify(w, r)
	case path == "order-cancel" && r.Method == "POST":
		a.v46OrderCancel(w, r)
	case path == "force-close" && r.Method == "POST":
		a.v46ForceClose(w, r)
	case path == "twofa":
		a.v46TwoFA(w, r)
	case path == "bans":
		a.v46Bans(w, r)
	case path == "locks":
		a.v46Locks(w, r)
	case path == "bulk-op":
		a.v46Bulk(w, r)
	case path == "approvals":
		a.v46Approvals(w, r)
	case path == "governance":
		a.v46Governance(w, r)
	case path == "twofa-qr" && r.Method == "GET":
		a.v46TwoFAQR(w, r)
	case path == "users" && r.Method == "GET":
		a.v46Users(w, r)
	case path == "users/manage":
		if c, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && c != nil {
			c.handleAdminUsers(w, r)
		} else {
			a.handleAdminUsers(w, r)
		}
	case path == "user360" && r.Method == "GET":
		a.v46User360(w, r)
	case path == "market/cockpit" && r.Method == "GET":
		a.v46MarketCockpit(w, r)
	case path == "market/rank" && r.Method == "GET":
		a.v46MarketRank(w, r)
	case path == "market/stock" && r.Method == "GET":
		a.v46MarketStockDetail(w, r)
	case path == "market/suggest" && r.Method == "GET":
		a.writeMarketSuggest(w, r, nil)
	case path == "market/sectors" && r.Method == "GET":
		a.v46MarketSectors(w, r)
	case path == "market/quality" && r.Method == "GET":
		a.v46MarketQuality(w, r)
	case path == "market/rules" && r.Method == "GET":
		a.v46MarketRules(w, r)
	case path == "market/pool" && r.Method == "GET":
		a.v46MarketPool(w, r)
	case path == "market/pool/candidates" && r.Method == "GET":
		a.v46MarketPoolCandidates(w, r)
	case path == "market/pool/validate" && r.Method == "POST":
		a.v46MarketPoolValidate(w, r)
	case path == "market/pool/add" && r.Method == "POST":
		a.v46MarketPoolAdd(w, r)
	case path == "market/pool/delete" && r.Method == "POST":
		a.v46MarketPoolDelete(w, r)
	case path == "market/source-hits" && r.Method == "GET":
		a.v46MarketSourceHits(w, r)
	case path == "market/snapshot-refresh" && r.Method == "POST":
		a.v46MarketSnapshotRefresh(w, r)
	case path == "stock" && r.Method == "GET":
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			writeJSON(w, map[string]any{"error": "代码不能为空"})
			return
		}
		out := a.db.AdminStockDetail(code)
		out["impact"] = a.db.AdminStockImpact(code)
		writeJSON(w, out)
	case path == "stock-meta" && r.Method == "POST":
		a.v46StockMeta(w, r)
	case path == "sync-stock" && r.Method == "POST":
		a.v46SyncStock(w, r)
	case path == "trade" && r.Method == "GET":
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if id <= 0 {
			writeJSON(w, map[string]any{"error": "成交 ID 无效"})
			return
		}
		writeJSON(w, a.db.AdminTradeDetail(id))
	case path == "trading" && r.Method == "GET":
		a.v46Trading(w, r)
	case path == "reports/users" && r.Method == "GET":
		a.v46ReportsUsers(w, r)
	case path == "reports/overview" && r.Method == "GET":
		a.v46ReportOverview(w, r)
	case path == "reports/user" && r.Method == "GET":
		a.v46ReportUser(w, r)
	case path == "reports/trades" && r.Method == "GET":
		a.v46ReportTrades(w, r)
	case path == "ai" && r.Method == "GET":
		writeJSON(w, a.db.AdminAIQuality())
	case path == "ai-effect" && r.Method == "GET":
		writeJSON(w, map[string]any{"items": a.db.AdminDecisionEffect(200)})
	case path == "ranks" && r.Method == "GET":
		writeJSON(w, a.db.AdminRankCenter(r.URL.Query().Get("date")))
	case path == "audit" && r.Method == "GET":
		a.v46Audit(w, r)
	case path == "logs" && r.Method == "GET":
		a.v46Logs(w, r)
	case path == "logins" && r.Method == "GET":
		writeJSON(w, a.db.AdminLoginEvents(r.URL.Query().Get("q"), r.URL.Query().Get("status"), qInt(r, "page", 1), qInt(r, "page_size", 50)))
	case path == "jobs" && r.Method == "GET":
		writeJSON(w, map[string]any{"items": a.db.AdminJobs()})
	case path == "alerts" && r.Method == "GET":
		a.ensureV46Alerts()
		writeJSON(w, map[string]any{"items": a.db.AdminAlerts(r.URL.Query().Get("all") == "1")})
	case path == "config-versions" && r.Method == "GET":
		writeJSON(w, map[string]any{"items": a.db.AdminConfigVersions()})
	case path == "config-version" && r.Method == "GET":
		a.v46ConfigVersion(w, r)
	case path == "config-rollback" && r.Method == "POST":
		a.v46ConfigRollback(w, r)
	case path == "system-overview" && r.Method == "GET":
		a.v46SystemOverview(w, r)
	case path == "system-diagnostics" && r.Method == "GET":
		a.v46SystemDiagnostics(w, r)
	case path == "admin-logout-all" && r.Method == "POST":
		a.v46AdminLogoutAll(w, r)
	case path == "backups" && r.Method == "GET":
		a.v46Backups(w, r)
	case path == "daily-report" && r.Method == "GET":
		a.v46DailyReport(w, r)
	case path == "backup-delete" && r.Method == "POST":
		a.v46BackupDelete(w, r)
	case path == "export" && r.Method == "GET":
		a.v46Export(w, r)
	case path == "note" && r.Method == "POST":
		a.v46Note(w, r)
	case path == "alert" && r.Method == "POST":
		a.v46Alert(w, r)
	case path == "log-resolve" && r.Method == "POST":
		a.v46LogResolve(w, r)
	case path == "rank-review" && r.Method == "POST":
		a.v46RankReview(w, r)
	case path == "cash-adjust" && r.Method == "POST":
		a.v46CashAdjust(w, r)
	case path == "user-action" && r.Method == "POST":
		a.v46UserAction(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "v4.6 管理接口不存在"})
	}
}

// ensureV46Alerts 把只读体检结果沉淀为可关闭告警，避免每次刷新都重复插入。
func (a *app) ensureV46Alerts() {
	if q := a.db.AdminMarketQuality(); q != nil {
		if n, _ := q["missing"].(int); n > 0 {
			a.db.AddAlert("warn", "market", "市场日线缺失", fmt.Sprintf("%d 支股票没有日线数据", n))
		}
		if n, _ := q["bad_ohlc"].(int); n > 0 {
			a.db.AddAlert("danger", "market", "OHLC 数据非法", fmt.Sprintf("%d 根日线价格关系异常", n))
		}
	}
	if t := a.db.AdminTradeCenter(map[string]string{}, 1, 1); t != nil {
		if summary, ok := t["summary"].(map[string]any); ok {
			if issues, ok := summary["issues"].(map[string]any); ok {
				if n, _ := issues["negative_cash"].(int); n > 0 {
					a.db.AddAlert("danger", "fund", "账户现金为负", fmt.Sprintf("%d 个账户现金小于 0", n))
				}
			}
		}
	}
	if ai := a.db.AdminAIQuality(); ai != nil {
		if s, ok := ai["summary"].(map[string]any); ok {
			if n, _ := s["failed_traces"].(int); n > 0 {
				a.db.AddAlert("warn", "ai", "AI 轨迹失败/回退", fmt.Sprintf("%d 条轨迹存在失败或回退", n))
			}
		}
	}
}

func qInt(r *http.Request, key string, def int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return def
	}
	return n
}

func (a *app) v46Users(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.db.AdminUserListV46(
		r.URL.Query().Get("q"), r.URL.Query().Get("status"), r.URL.Query().Get("mode"),
		r.URL.Query().Get("risk"), r.URL.Query().Get("sort"), r.URL.Query().Get("order"),
		qInt(r, "page", 1), qInt(r, "page_size", 20),
	))
}

func (a *app) v46User360(w http.ResponseWriter, r *http.Request) {
	uid, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || uid <= 0 {
		writeJSON(w, map[string]any{"error": "用户 ID 无效"})
		return
	}
	u, err := a.db.GetUserByID(uid)
	if err != nil || u == nil {
		writeJSON(w, map[string]any{"error": "用户不存在"})
		return
	}
	if u.Role == "admin" {
		writeJSON(w, map[string]any{"error": "管理员账号不在会员中心维护"})
		return
	}
	if r.URL.Query().Get("compact") == "1" {
		writeJSON(w, a.db.AdminUser360Compact(uid))
		return
	}
	writeJSON(w, a.db.AdminUser360(uid))
}

func (a *app) v46Trading(w http.ResponseWriter, r *http.Request) {
	filters := map[string]string{
		"q": r.URL.Query().Get("q"), "source": r.URL.Query().Get("source"),
		"from": r.URL.Query().Get("from"), "to": r.URL.Query().Get("to"),
	}
	writeJSON(w, a.db.AdminTradeCenter(filters, qInt(r, "page", 1), qInt(r, "page_size", 20)))
}

func (a *app) v46Audit(w http.ResponseWriter, r *http.Request) {
	filters := map[string]string{
		"q": r.URL.Query().Get("q"), "action": r.URL.Query().Get("action"),
		"severity": r.URL.Query().Get("severity"), "target_user_id": r.URL.Query().Get("target_user_id"),
		"from": r.URL.Query().Get("from"), "to": r.URL.Query().Get("to"),
	}
	writeJSON(w, a.db.AdminAuditV2(filters, qInt(r, "page", 1), qInt(r, "page_size", 50)))
}

func (a *app) v46Logs(w http.ResponseWriter, r *http.Request) {
	filters := map[string]string{
		"q": r.URL.Query().Get("q"), "level": r.URL.Query().Get("level"),
		"category": r.URL.Query().Get("category"), "status": r.URL.Query().Get("status"),
	}
	writeJSON(w, a.db.AdminSystemLogsV46(filters, qInt(r, "page", 1), qInt(r, "page_size", 50)))
}

func (a *app) v46Note(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action  string `json:"action"`
		UserID  int64  `json:"user_id"`
		NoteID  int64  `json:"note_id"`
		Kind    string `json:"kind"`
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if req.UserID <= 0 {
		writeJSON(w, map[string]any{"error": "用户 ID 无效"})
		return
	}
	u, err := a.db.GetUserByID(req.UserID)
	if err != nil || u == nil || u.Role == "admin" {
		writeJSON(w, map[string]any{"error": "会员不存在"})
		return
	}
	if req.Action == "delete" {
		if req.NoteID <= 0 {
			writeJSON(w, map[string]any{"error": "备注 ID 无效"})
			return
		}
		if err := a.db.DeleteUserNote(req.UserID, req.NoteID); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.auditV46(r, req.UserID, "用户备注删除", "user_note", "warn", "ok", "", "", fmt.Sprintf("note_id=%d", req.NoteID))
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" || len([]rune(req.Content)) > 2000 {
		writeJSON(w, map[string]any{"error": "备注内容为空或超过 2000 字"})
		return
	}
	if req.Kind == "" {
		req.Kind = "note"
	}
	if err := a.db.AddUserNote(req.UserID, req.Kind, req.Content, a.username); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, req.UserID, "用户备注新增", "user_note", "info", "ok", "", "", req.Content)
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) v46Alert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action   string `json:"action"`
		ID       int64  `json:"id"`
		Level    string `json:"level"`
		Category string `json:"category"`
		Title    string `json:"title"`
		Detail   string `json:"detail"`
		Note     string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if req.Action == "notify" {
		al := a.db.AdminAlert(req.ID)
		title, _ := al["title"].(string)
		detail, _ := al["detail"].(string)
		status, _ := al["status"].(string)
		if title == "" {
			writeJSON(w, map[string]any{"error": "告警不存在"})
			return
		}
		if status != "open" {
			writeJSON(w, map[string]any{"error": "告警已关闭，不能重发"})
			return
		}
		results := notify.New(a.config().Notify).SendWithDetail("[AI股灵告警] "+title, detail)
		if len(results) == 0 {
			writeJSON(w, map[string]any{"error": "未配置可用的通知通道"})
			return
		}
		delivered := 0
		for _, res := range results {
			st, d := "ok", ""
			if res.Err != nil {
				st, d = "fail", res.Err.Error()
			} else {
				delivered++
			}
			_ = a.db.User(0).AppendNotifyLog(&model.NotifyLog{Channel: res.Channel, Title: "告警重发", Content: title, Status: st, Detail: d, CreatedAt: time.Now()})
		}
		a.auditV46(r, 0, "告警通知重发", "admin_alert", "warn", "ok", "", "", fmt.Sprintf("alert_id=%d channels=%d", req.ID, len(results)))
		writeJSON(w, map[string]any{"ok": true, "results": results, "delivered": delivered})
		return
	}
	if req.Action == "resolve" {
		if err := a.db.ResolveAlert(req.ID, a.username, req.Note); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.auditV46(r, 0, "告警关闭", "admin_alert", "info", "ok", "", "", fmt.Sprintf("alert_id=%d %s", req.ID, req.Note))
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	if req.Title == "" {
		writeJSON(w, map[string]any{"error": "标题不能为空"})
		return
	}
	if len([]rune(req.Title)) > 120 {
		writeJSON(w, map[string]any{"error": "标题不能超过 120 字"})
		return
	}
	if req.Level == "" {
		req.Level = "warn"
	}
	if req.Level != "info" && req.Level != "warn" && req.Level != "danger" {
		writeJSON(w, map[string]any{"error": "告警等级必须是 info/warn/danger"})
		return
	}
	if req.Category == "" {
		req.Category = "manual"
	}
	a.db.AddAlert(req.Level, req.Category, req.Title, req.Detail)
	a.auditV46(r, 0, "手工告警", "admin_alert", "warn", "ok", "", "", req.Title)
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) v46LogResolve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   int64  `json:"id"`
		Note string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if err := a.db.ResolveSystemLog(req.ID, a.username, req.Note); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, 0, "系统日志关闭", "system_log", "info", "ok", "", "", fmt.Sprintf("log_id=%d %s", req.ID, req.Note))
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) v46RankReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Date   string `json:"date"`
		UserID int64  `json:"user_id"`
		Code   string `json:"code"`
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if req.Date == "" || req.UserID <= 0 {
		writeJSON(w, map[string]any{"error": "日期与用户不能为空"})
		return
	}
	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		writeJSON(w, map[string]any{"error": "日期格式必须为 YYYY-MM-DD"})
		return
	}
	if req.Status == "" {
		req.Status = "reviewed"
	}
	if req.Status != "reviewed" && req.Status != "dismissed" && req.Status != "pending" {
		writeJSON(w, map[string]any{"error": "复核状态必须是 reviewed/dismissed/pending"})
		return
	}
	if err := a.db.SaveRankReview(req.Date, req.UserID, req.Code, req.Status, req.Note, a.username); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, req.UserID, "榜单异常复核", "rank_review", "warn", "ok", "", "", fmt.Sprintf("%s %s %s", req.Date, req.Code, req.Note))
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) v46ConfigVersion(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("id")), 10, 64)
	if id <= 0 {
		writeJSON(w, map[string]any{"error": "版本 ID 无效"})
		return
	}
	v := a.db.AdminConfigVersion(id)
	if len(v) == 0 {
		writeJSON(w, map[string]any{"error": "配置版本不存在"})
		return
	}
	writeJSON(w, v)
}

func (a *app) v46ConfigRollback(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID            int64  `json:"id"`
		AdminPassword string `json:"admin_password"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeJSON(w, map[string]any{"error": "版本 ID 无效"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "回滚配置需要输入当前管理员密码确认")
		return
	}
	v := a.db.AdminConfigVersion(req.ID)
	raw, _ := v["config_json"].(string)
	if strings.TrimSpace(raw) == "" {
		writeJSON(w, map[string]any{"error": "版本快照为空"})
		return
	}
	var nc config.Config
	if err := json.Unmarshal([]byte(raw), &nc); err != nil {
		writeJSON(w, map[string]any{"error": "快照解析失败: " + err.Error()})
		return
	}
	a.cfgSaveMu.Lock()
	defer a.cfgSaveMu.Unlock()
	old := a.config()
	nc = mergeConfigSecrets(old, nc)
	nc.Auth = old.Auth
	if err := validateConfig(nc); err != nil {
		writeJSON(w, map[string]any{"error": "配置校验失败：" + err.Error()})
		return
	}
	if b, err := json.Marshal(redactConfig(old)); err == nil {
		a.db.AddConfigVersion(string(b), a.username, "回滚前快照")
	}
	if err := config.Save("config.json", nc); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.setConfig(nc)
	config.SetGlobal(nc)
	a.mgr.SetConfig(nc)
	a.auditV46(r, 0, "回滚配置", "config", "warn", "ok", toJSON(redactConfig(old)), toJSON(redactConfig(nc)), fmt.Sprintf("version=%d", req.ID))
	writeJSON(w, map[string]any{"ok": true, "msg": "配置已回滚并热更新"})
}

func (a *app) v46SyncStock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Code) == "" {
		writeJSON(w, map[string]any{"error": "代码不能为空"})
		return
	}
	code := normalizeCode(req.Code)
	if len(code) != 8 {
		writeJSON(w, map[string]any{"error": "股票代码格式无效"})
		return
	}
	gw := a.mgr.Gateway()
	if gw == nil {
		writeJSON(w, map[string]any{"error": "行情网关未初始化"})
		return
	}
	a.syncState.mu.Lock()
	if a.syncState.running {
		a.syncState.mu.Unlock()
		writeJSON(w, map[string]any{"error": "已有同步任务进行中，请稍后再试"})
		return
	}
	a.syncState.running = true
	a.syncState.mu.Unlock()
	defer func() {
		a.syncState.mu.Lock()
		a.syncState.running = false
		a.syncState.mu.Unlock()
	}()
	bars, failed := datasync.SyncBars(a.db, gw, []string{code}, 250)
	actions, actFailed := datasync.SyncActions(a.db, []string{code})
	a.auditV46(r, 0, "定向同步", "market", "info", "ok", "", "", fmt.Sprintf("%s bars=%d failed=%d actions=%d act_failed=%d", code, bars, failed, actions, actFailed))
	writeJSON(w, map[string]any{"ok": true, "bars": bars, "failed": failed, "actions": actions, "action_failed": actFailed})
}

func (a *app) v46StockMeta(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code     string  `json:"code"`
		Name     string  `json:"name"`
		Board    string  `json:"board"`
		Status   string  `json:"status"`
		LimitPct float64 `json:"limit_pct"`
		IsST     *bool   `json:"is_st"`
		Confirm  bool    `json:"confirm"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Code) == "" {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	code := normalizeCode(req.Code)
	if len(code) != 8 {
		writeJSON(w, map[string]any{"error": "股票代码格式无效"})
		return
	}
	impact := a.db.AdminStockImpact(code)
	if !req.Confirm {
		writeJSON(w, map[string]any{"need_confirm": true, "impact": impact})
		return
	}
	before := a.db.AdminStockDetail(code)["meta"]
	beforeMap, _ := before.(map[string]any)
	if strings.TrimSpace(req.Name) == "" {
		req.Name, _ = beforeMap["name"].(string)
	}
	if strings.TrimSpace(req.Board) == "" {
		req.Board, _ = beforeMap["board"].(string)
		if req.Board == "" {
			req.Board = "main"
		}
	}
	if strings.TrimSpace(req.Status) == "" {
		req.Status, _ = beforeMap["status"].(string)
		if req.Status == "" {
			req.Status = "normal"
		}
	}
	if req.LimitPct <= 0 {
		if v, ok := numFloatAny(beforeMap["limit_pct"]); ok {
			req.LimitPct = v
		}
	}
	isST := false
	if req.IsST != nil {
		isST = *req.IsST
	} else if v, ok := numFloatAny(beforeMap["is_st"]); ok && v != 0 {
		isST = true
	}
	if err := a.db.AdminUpdateStockMeta(code, req.Name, req.Board, req.Status, req.LimitPct, isST); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	after := a.db.AdminStockDetail(code)["meta"]
	a.auditV46(r, 0, "编辑股票主数据", "stock_meta", "warn", "ok", toJSON(before), toJSON(after), code)
	writeJSON(w, map[string]any{"ok": true, "impact": impact})
}

// numFloatAny 兼容 JSON/SQLite 的数值类型。
func numFloatAny(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case []byte:
		f, err := strconv.ParseFloat(string(n), 64)
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(n, 64)
		return f, err == nil
	}
	return 0, false
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func (a *app) v46CashAdjust(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID        int64   `json:"user_id"`
		Amount        float64 `json:"amount"`
		Reason        string  `json:"reason"`
		Note          string  `json:"note"`
		AdminPassword string  `json:"admin_password"`
	}
	if err := decodeJSON(r, &req); err != nil || req.UserID <= 0 || req.Amount == 0 {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "资金调整需要输入当前管理员密码确认")
		return
	}
	u, err := a.db.GetUserByID(req.UserID)
	if err != nil || u == nil || u.Role == "admin" {
		writeJSON(w, map[string]any{"error": "会员不存在"})
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		writeJSON(w, map[string]any{"error": "必须填写调整原因"})
		return
	}
	if err := a.db.AdminAdjustCash(req.UserID, req.Amount, req.Reason, a.username); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, req.UserID, "资金调整", "account", "danger", "ok", "", "",
		fmt.Sprintf("amount=%.2f reason=%s note=%s", req.Amount, req.Reason, req.Note))
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) v46UserAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		UserID int64  `json:"user_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	// 批量暂停全部自动交易（全局熔断全停/一键止血）。
	if req.Action == "pause_all_ai" {
		ids := a.db.AutoActiveUserIDs()
		paused := 0
		for _, id := range ids {
			a.stopUserAutomation(id, "管理员批量暂停全部自动交易")
			paused++
		}
		a.auditV46(r, 0, "批量暂停自动交易", "ai_runtime", "danger", "ok", "", "", fmt.Sprintf("暂停 %d 个自动交易用户", paused))
		writeJSON(w, map[string]any{"ok": true, "paused": paused})
		return
	}
	if req.UserID <= 0 {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	u, err := a.db.GetUserByID(req.UserID)
	if err != nil || u == nil || u.Role == "admin" {
		writeJSON(w, map[string]any{"error": "会员不存在"})
		return
	}
	switch req.Action {
	case "force_logout":
		a.tokens.RevokeUser(req.UserID)
		a.adminTokens.RevokeUser(req.UserID)
		_ = a.db.BumpTokenVersion(req.UserID)
		a.auditV46(r, req.UserID, "强制下线", "session", "warn", "ok", "", "", u.Username)
	case "pause_ai":
		a.stopUserAutomation(req.UserID, "管理员暂停")
		a.auditV46(r, req.UserID, "暂停自动交易", "ai_runtime", "warn", "ok", "", "", u.Username)
	case "resume_ai":
		if a.autopilot == nil {
			writeJSON(w, map[string]any{"error": "自动交易控制器未初始化"})
			return
		}
		if err := a.autopilot.Arm(req.UserID, true); err != nil {
			writeJSON(w, map[string]any{"error": "恢复失败：" + err.Error()})
			return
		}
		a.auditV46(r, req.UserID, "恢复自动交易", "ai_runtime", "warn", "ok", "", "", u.Username)
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) auditV46(r *http.Request, target int64, action, resource, severity, result, before, after, detail string) {
	actor := a.username
	uid := a.uid
	if c, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && c != nil {
		if c.uid > 0 {
			uid = c.uid
		}
		if c.username != "" {
			actor = c.username
		}
	}
	l := &model.AuditLog{
		User: actor, ActorID: uid, TargetUserID: target, Action: action, Resource: resource,
		Severity: severity, Result: result, Detail: detail, BeforeJSON: before, AfterJSON: after,
		RequestID: fmt.Sprintf("v46-%d", time.Now().UnixNano()), IP: clientIP(r), UserAgent: r.UserAgent(),
		CreatedAt: time.Now(),
	}
	if uid == 0 {
		uid = 1
	}
	_ = a.db.User(uid).AppendAudit(l)
}

// v46Backups 备份列表：文件、大小、时间、SHA-256。
func (a *app) v46DailyReport(w http.ResponseWriter, r *http.Request) {
	users := a.db.AdminUserListV46("", "", "", "", "id", "asc", 1, 1)
	market := a.db.AdminMarketQuality()
	trade := a.db.AdminTradeCenter(map[string]string{}, 1, 1)
	ai := a.db.AdminAIQuality()
	rank := a.db.AdminRankCenter("")
	alerts := a.db.AdminAlerts(true)
	openAlerts := 0
	for _, x := range alerts {
		if fmt.Sprint(x["status"]) == "open" {
			openAlerts++
		}
	}
	report := map[string]any{
		"generated_at": time.Now().Format("2006-01-02 15:04:05"),
		"users":        users["total"], "market": market, "trading": trade["summary"],
		"ai": ai["summary"], "rank": rank["summary"], "open_alerts": openAlerts,
	}
	if r.URL.Query().Get("format") != "md" {
		writeJSON(w, report)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=agl_daily_"+time.Now().Format("20060102")+".md")
	fmt.Fprintf(w, "# AI股灵运营日报 %s\n\n", time.Now().Format("2006-01-02"))
	fmt.Fprintf(w, "- 会员数：%v\n", users["total"])
	fmt.Fprintf(w, "- 未关闭告警：%d\n\n", openAlerts)
	fmt.Fprintf(w, "## 市场\n\n- 股票元数据：%v\n- 有日线：%v\n- 覆盖率：%.1f%%\n- 缺失：%v\n- OHLC 非法：%v\n\n",
		market["total"], market["with_bars"], toFloat(market["coverage_pct"]), market["missing"], market["bad_ohlc"])
	tradeSummary, _ := trade["summary"].(map[string]any)
	aiSummary, _ := ai["summary"].(map[string]any)
	rankSummary, _ := rank["summary"].(map[string]any)
	if tradeSummary == nil {
		tradeSummary = map[string]any{}
	}
	if aiSummary == nil {
		aiSummary = map[string]any{}
	}
	if rankSummary == nil {
		rankSummary = map[string]any{}
	}
	fmt.Fprintf(w, "## 交易\n\n- 今日成交：%v 笔\n- 今日成交额：¥%.2f\n\n",
		tradeSummary["today_trades"], toFloat(tradeSummary["today_turnover"]))
	fmt.Fprintf(w, "## AI\n\n- 今日决策：%v\n- 今日执行：%v\n- 失败/回退：%v\n- 今日成本：$%.4f\n\n",
		aiSummary["today_decisions"], aiSummary["today_executed"],
		aiSummary["failed_traces"], toFloat(aiSummary["today_cost"]))
	fmt.Fprintf(w, "## 榜单\n\n- 日期：%v\n- 上榜：%v\n- 异常：%v\n", rankSummary["selected_date"],
		rankSummary["rows"], rankSummary["anomalies"])
}

func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

// v46SystemOverview 汇总运行状态、健康检查、资源占用、业务规模与备份信息。
func (a *app) v46SystemOverview(w http.ResponseWriter, r *http.Request) {
	cfg := a.config()
	stats := a.db.AdminSystemStats()
	now := time.Now()

	checks := make([]map[string]any, 0, 12)
	addCheck := func(id, label, status, detail string) {
		checks = append(checks, map[string]any{"id": id, "label": label, "status": status, "detail": detail})
	}

	addCheck("service", "服务进程", "ok", fmt.Sprintf("v%s · 已运行 %s", appVersion, time.Since(a.startedAt).Round(time.Second)))
	dbLabel := "SQLite 数据库"
	if a.db.IsMySQL() {
		dbLabel = "MySQL 数据库"
	}
	if err := a.db.AdminPing(); err != nil {
		addCheck("database", dbLabel, "danger", "连接失败："+err.Error())
	} else if a.db.IsMySQL() {
		addCheck("database", dbLabel, "ok", fmt.Sprintf("schema %v · %s", stats["schema_version"], a.dbPath))
	} else {
		addCheck("database", dbLabel, "ok", fmt.Sprintf("schema %v · %s", stats["schema_version"], v46HumanBytes(v46FileSize(a.dbPath))))
	}

	latestBar, _ := stats["latest_bar_date"].(string)
	latestDay, _ := stats["latest_trade_day"].(string)
	missingBars, _ := stats["missing_bars"].(int)
	switch {
	case latestBar == "":
		addCheck("freshness", "行情数据新鲜度", "danger", "daily_bars 为空，请先执行行情同步")
	case latestDay != "" && latestBar < latestDay:
		addCheck("freshness", "行情数据新鲜度", "danger", fmt.Sprintf("最新交易日 %s，K 线仅到 %s", latestDay, latestBar))
	default:
		age, ok := v46DayAge(latestBar, now)
		if ok && age > 5 {
			addCheck("freshness", "行情数据新鲜度", "warn", fmt.Sprintf("K 线最新 %s，距今 %d 天", latestBar, age))
		} else {
			detail := "K 线最新 " + latestBar
			if missingBars > 0 {
				detail += fmt.Sprintf(" · %d 支标的无日线", missingBars)
			}
			addCheck("freshness", "行情数据新鲜度", "ok", detail)
		}
	}

	latestCalendar, _ := stats["latest_calendar_date"].(string)
	if latestCalendar == "" {
		addCheck("calendar", "交易日历", "danger", "trading_calendar 为空，自动执行与结算无法判断交易日")
	} else if latestCalendar < now.AddDate(0, 0, -10).Format("2006-01-02") {
		addCheck("calendar", "交易日历", "warn", "最近日历日期 "+latestCalendar+"，建议同步")
	} else {
		addCheck("calendar", "交易日历", "ok", "已覆盖至 "+latestCalendar)
	}

	quoteOK := false
	quoteGateway := a.cache
	if quoteGateway == nil {
		quoteGateway = gateway.New()
	}
	quoteCh := make(chan bool, 1)
	go func() {
		ok := false
		defer func() {
			_ = recover()
			quoteCh <- ok
		}()
		quotes, err := quoteGateway.GetQuotes([]string{"sh600036"})
		ok = err == nil && len(quotes) > 0
	}()
	select {
	case quoteOK = <-quoteCh:
	case <-time.After(3 * time.Second):
	}
	if quoteOK {
		addCheck("quote", "行情接口", "ok", "腾讯行情可用（3 秒内返回）")
	} else {
		addCheck("quote", "行情接口", "warn", "行情接口 3 秒内未返回，盘中可能影响报价")
	}

	if cfg.LLM.Enabled {
		if m, ok := effectivePlatformModel(cfg.LLM); ok {
			enabled, selectable := 0, 0
			for _, item := range cfg.LLM.EffectiveModels() {
				if item.Enabled {
					enabled++
					if item.UserSelectable {
						selectable++
					}
				}
			}
			addCheck("llm", "AI 大模型", "ok", fmt.Sprintf("已启用 %d 个平台模型（%d 个可选）· 默认 %s · 平台共享预算 $%.2f/日", enabled, selectable, m.DisplayName(), cfg.LLM.DailyBudgetUSD))
		} else {
			addCheck("llm", "AI 大模型", "danger", "已启用但模型目录没有可用默认模型（需在配置页填写完整模型配置），决策会回退规则引擎")
		}
	} else {
		addCheck("llm", "AI 大模型", "info", "平台大模型未启用，玩家可使用自接模型或由规则引擎决策")
	}

	if cfg.Advice.Enabled {
		if cfg.Advice.TTLMinutes > 0 && cfg.Advice.IntervalMinutes > cfg.Advice.TTLMinutes {
			addCheck("advice", "AI 建议", "warn", fmt.Sprintf("生成间隔 %d 分钟大于有效期 %d 分钟，建议可能短暂断档", cfg.Advice.IntervalMinutes, cfg.Advice.TTLMinutes))
		} else {
			addCheck("advice", "AI 建议", "ok", fmt.Sprintf("每 %d 分钟生成 · 有效期 %d 分钟 · 最多 %d 条", cfg.Advice.IntervalMinutes, cfg.Advice.TTLMinutes, cfg.Advice.MaxPending))
		}
	} else {
		addCheck("advice", "AI 建议", "info", "已关闭")
	}

	if cfg.Notify.Enabled {
		channels := make([]string, 0, 3)
		if strings.TrimSpace(cfg.Notify.Wechat.WebhookURL) != "" {
			channels = append(channels, "微信")
		}
		if strings.TrimSpace(cfg.Notify.Feishu.WebhookURL) != "" {
			channels = append(channels, "飞书")
		}
		if strings.TrimSpace(cfg.Notify.Email.SMTPHost) != "" && strings.TrimSpace(cfg.Notify.Email.To) != "" {
			channels = append(channels, "邮件")
		}
		if len(channels) == 0 {
			addCheck("notify", "通知推送", "warn", "已启用但未配置任何有效通道")
		} else {
			addCheck("notify", "通知推送", "ok", "已配置："+strings.Join(channels, " / ")+" · "+cfg.Notify.Schedule)
		}
	} else {
		addCheck("notify", "通知推送", "info", "已关闭")
	}

	minInterval := cfg.AutoExecute.MinInterval
	if minInterval < 5 {
		minInterval = 5
	}
	if cfg.AutoExecute.Enabled {
		if cfg.AutoExecute.IntervalMinutes < minInterval {
			addCheck("auto", "全局自动调度", "danger", fmt.Sprintf("执行间隔 %d 分钟低于最小值 %d 分钟", cfg.AutoExecute.IntervalMinutes, minInterval))
		} else {
			addCheck("auto", "全局自动调度", "ok", fmt.Sprintf("开启 · 每 %d 分钟 · %s", cfg.AutoExecute.IntervalMinutes, map[bool]string{true: "仅交易日", false: "每天运行"}[cfg.AutoExecute.TradingDaysOnly]))
		}
	} else {
		addCheck("auto", "全局自动调度", "info", "已关闭，仅保留 AI 建议任务")
	}

	backup := v46BackupSnapshot()
	backupCount, _ := backup["count"].(int)
	if backupCount == 0 {
		addCheck("backup", "数据备份", "warn", "尚未发现自动备份或手工备份")
	} else {
		ageHours, _ := backup["age_hours"].(float64)
		switch {
		case ageHours > 24*30:
			addCheck("backup", "数据备份", "danger", fmt.Sprintf("最近备份 %.0f 天前，建议立即备份", ageHours/24))
		case ageHours > 24*7:
			addCheck("backup", "数据备份", "warn", fmt.Sprintf("最近备份 %.0f 天前", ageHours/24))
		default:
			addCheck("backup", "数据备份", "ok", fmt.Sprintf("最近备份 %.1f 小时前 · 共 %d 份", ageHours, backupCount))
		}
	}

	if err := validateConfig(cfg); err != nil {
		addCheck("config", "配置校验", "danger", err.Error())
	} else {
		addCheck("config", "配置校验", "ok", "当前 config.json 通过全部校验")
	}

	configVersions, _ := stats["config_versions"].(int)
	configVersion, _ := stats["config_version"].(int)
	if configVersions == 0 {
		addCheck("versions", "配置版本", "warn", "尚无版本快照，首次保存配置后自动留档")
	} else {
		addCheck("versions", "配置版本", "ok", fmt.Sprintf("v%d · 共 %d 个快照", configVersion, configVersions))
	}

	openAlerts, _ := stats["open_alerts"].(int)
	if openAlerts > 0 {
		addCheck("alerts", "未关闭告警", "warn", fmt.Sprintf("%d 条未关闭，请到告警处置处理", openAlerts))
	} else {
		addCheck("alerts", "未关闭告警", "ok", "无未关闭告警")
	}

	summary := map[string]int{"ok": 0, "warn": 0, "danger": 0, "info": 0}
	for _, c := range checks {
		if s, ok := c["status"].(string); ok {
			summary[s]++
		}
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	configAbs, _ := filepath.Abs("config.json")
	dbInfo := map[string]any{"schema_version": stats["schema_version"]}
	if a.db.IsMySQL() {
		dbInfo["path"] = a.dbPath
		dbInfo["size"] = int64(0)
		dbInfo["wal_size"] = int64(0)
		dbInfo["engine"] = "mysql"
	} else {
		dbAbs, _ := filepath.Abs(a.dbPath)
		dbInfo["path"] = dbAbs
		dbInfo["size"] = v46FileSize(a.dbPath)
		dbInfo["wal_size"] = v46FileSize(a.dbPath + "-wal")
		dbInfo["engine"] = "sqlite"
	}
	writeJSON(w, map[string]any{
		"generated_at": now.Format(time.RFC3339),
		"version":      appVersion,
		"checks":       checks,
		"summary":      summary,
		"stats":        stats,
		"backup":       backup,
		"config": map[string]any{
			"path":     configAbs,
			"size":     v46FileSize("config.json"),
			"modified": v46FileModified("config.json"),
			"versions": configVersions,
			"version":  configVersion,
			"last_at":  stats["config_version_at"],
		},
		"runtime": map[string]any{
			"version":    appVersion,
			"go_version": runtime.Version(),
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
			"pid":        os.Getpid(),
			"started_at": a.startedAt.Format(time.RFC3339),
			"uptime":     time.Since(a.startedAt).Round(time.Second).String(),
			"goroutines": runtime.NumGoroutine(),
			"heap_alloc": mem.HeapAlloc,
			"heap_sys":   mem.HeapSys,
			"num_gc":     mem.NumGC,
		},
		"db": dbInfo,
	})
}

// v46SystemDiagnostics 执行只读数据库体检并给出处置建议，不做 VACUUM/删除。
func (a *app) v46SystemDiagnostics(w http.ResponseWriter, r *http.Request) {
	diag := a.db.AdminDBDiagnostics()
	stats := a.db.AdminSystemStats()
	cfg := a.config()

	configErr := ""
	if err := validateConfig(cfg); err != nil {
		configErr = err.Error()
	}
	backup := v46BackupSnapshot()
	diag["checked_at"] = time.Now().Format(time.RFC3339)
	diag["app_version"] = appVersion
	diag["config_valid"] = configErr == ""
	diag["config_error"] = configErr
	diag["backup"] = backup
	diag["stats"] = stats
	diag["archive_batches"] = a.db.RecentArchiveBatches(10)

	hints := make([]string, 0, 10)
	if cap, ok := diag["capacity"].(store.DBCapacity); ok {
		for _, f := range store.EvaluateCapacity(cap, capacityThresholdsFromEnv()) {
			hints = append(hints, f.Title+"："+f.Detail)
		}
	}
	if ok, _ := diag["integrity_ok"].(bool); !ok {
		hints = append(hints, "数据库完整性检查未通过：先停止写入并复制数据库文件，再排查磁盘或索引损坏。")
	}
	if n, _ := diag["foreign_key_violations"].(int); n > 0 {
		hints = append(hints, fmt.Sprintf("存在 %d 条外键约束冲突，需要人工核对关联记录。", n))
	}
	if n, _ := diag["orphan_total"].(int); n > 0 {
		hints = append(hints, fmt.Sprintf("存在 %d 条孤儿记录（用户/股票元数据缺失），建议先备份再逐表核对。", n))
	}
	if f, _ := diag["fragmentation_pct"].(float64); f > 20 {
		if driver, _ := diag["storage_driver"].(string); driver == "mysql" {
			hints = append(hints, fmt.Sprintf("空闲页占比 %.1f%%，可在低峰期择机执行 OPTIMIZE TABLE 回收空间。", f))
		} else {
			hints = append(hints, fmt.Sprintf("空闲页占比 %.1f%%，可在停盘后择机执行 VACUUM 压缩数据库。", f))
		}
	}
	if configErr != "" {
		hints = append(hints, "当前配置未通过校验："+configErr+"；保存新配置前必须修正。")
	}
	if n, _ := backup["count"].(int); n == 0 {
		hints = append(hints, "尚未发现任何备份，建议立即在结算与同步页生成备份。")
	} else if h, _ := backup["age_hours"].(float64); h > 24*7 {
		hints = append(hints, fmt.Sprintf("最近备份已 %.1f 天前，建议立即生成新备份。", h/24))
	}
	if latestBar, _ := stats["latest_bar_date"].(string); latestBar == "" {
		hints = append(hints, "行情库为空，需先执行全量行情同步。")
	}
	if negativeCash, _ := stats["negative_cash"].(int); negativeCash > 0 {
		hints = append(hints, fmt.Sprintf("存在 %d 个负现金账户，需对账后再允许自动交易。", negativeCash))
	}
	diag["hints"] = hints
	writeJSON(w, diag)
}

func v46HumanBytes(n int64) string {
	if n <= 0 {
		return "0 B"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func v46FileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func v46FileModified(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return info.ModTime().Format(time.RFC3339)
}

func v46DayAge(day string, now time.Time) (int, bool) {
	t, err := time.ParseInLocation("2006-01-02", day, now.Location())
	if err != nil {
		return 0, false
	}
	days := int(now.Sub(t).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return days, true
}

// v46BackupSnapshot 同时识别自动备份 zip 与升级前手工 db 备份，返回最新一份及总量。
func v46BackupSnapshot() map[string]any {
	type source struct {
		path string
		kind string
		ext  string
	}
	sources := []source{
		{path: "backups", kind: "备份目录", ext: ".zip"},
		{path: filepath.Join("backups", "manual"), kind: "升级备份", ext: ".db"},
	}
	var latestPath, latestKind string
	var latestTime time.Time
	var latestSize int64
	count := 0
	var totalSize int64
	dirs := make([]map[string]any, 0, len(sources))
	for _, s := range sources {
		entries, err := os.ReadDir(s.path)
		if err != nil {
			continue
		}
		n := 0
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), s.ext) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			n++
			count++
			totalSize += info.Size()
			kind := s.kind
			if s.path == "backups" {
				if strings.HasPrefix(e.Name(), autoBackupPrefix) {
					kind = "自动备份"
				} else {
					kind = "手工备份"
				}
			}
			if info.ModTime().After(latestTime) {
				latestTime = info.ModTime()
				latestSize = info.Size()
				latestKind = kind
				latestPath = filepath.Join(s.path, e.Name())
			}
		}
		dirs = append(dirs, map[string]any{"path": s.path, "kind": s.kind, "count": n})
	}
	out := map[string]any{
		"count":      count,
		"total_size": totalSize,
		"dirs":       dirs,
	}
	if !latestTime.IsZero() {
		out["latest_path"] = latestPath
		out["latest_kind"] = latestKind
		out["latest_size"] = latestSize
		out["latest_at"] = latestTime.Format(time.RFC3339)
		out["age_hours"] = time.Since(latestTime).Hours()
	}
	return out
}

func (a *app) v46AdminLogoutAll(w http.ResponseWriter, r *http.Request) {
	uid := a.uid
	if c, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && c != nil && c.uid > 0 {
		uid = c.uid
	}
	if uid <= 0 {
		writeJSON(w, map[string]any{"error": "无法识别当前管理员"})
		return
	}
	ids := a.db.AdminUserIDs()
	if len(ids) == 0 {
		writeJSON(w, map[string]any{"error": "没有可处理的管理员账号"})
		return
	}
	for _, id := range ids {
		// 递增令牌版本可让重启前签发、但未记录在内存里的旧令牌也失效。
		if err := a.db.BumpTokenVersion(id); err != nil {
			writeJSON(w, map[string]any{"error": fmt.Sprintf("管理员 #%d 令牌版本更新失败：%v", id, err)})
			return
		}
		a.adminTokens.RevokeUser(id)
	}
	// 当前管理员重新签发，避免把自己也踢出。
	token := a.adminTokens.Issue(uid)
	setAuthCookie(w, r, adminCookie, token, a.config().Auth.TokenTTLHours)
	a.auditV46(r, 0, "强制管理端重新登录", "session", "warn", "ok", "", "", fmt.Sprintf("admins=%d，当前会话已续签", len(ids)))
	writeJSON(w, map[string]any{"ok": true, "admins": len(ids)})
}

func (a *app) v46Backups(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir("backups")
	if err != nil {
		writeJSON(w, map[string]any{"items": []any{}})
		return
	}
	items := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".zip") {
			continue
		}
		full := filepath.Join("backups", e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		kind := "manual"
		if strings.HasPrefix(e.Name(), autoBackupPrefix) {
			kind = "auto"
		}
		sum := ""
		if s, err := fileSHA256(full); err == nil {
			sum = s
		}
		items = append(items, map[string]any{"file": e.Name(), "kind": kind, "size": info.Size(), "modified": info.ModTime().Format(time.RFC3339), "sha256": sum})
	}
	writeJSON(w, map[string]any{"items": items})
}

func (a *app) v46BackupDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		File          string `json:"file"`
		AdminPassword string `json:"admin_password"`
	}
	if err := decodeJSON(r, &req); err != nil || req.File == "" {
		writeJSON(w, map[string]any{"error": "文件名不能为空"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "删除备份需要输入当前管理员密码确认")
		return
	}
	if filepath.Base(req.File) != req.File || !strings.HasSuffix(req.File, ".zip") {
		writeJSON(w, map[string]any{"error": "非法文件名"})
		return
	}
	full := filepath.Join("backups", req.File)
	info, err := os.Lstat(full)
	if err != nil {
		writeJSON(w, map[string]any{"error": "备份不存在"})
		return
	}
	if !info.Mode().IsRegular() {
		writeJSON(w, map[string]any{"error": "备份文件类型非法"})
		return
	}
	if err := os.Remove(full); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, 0, "删除备份", "backup", "warn", "ok", "", "", req.File)
	writeJSON(w, map[string]any{"ok": true})
}

// v46Export 导出 CSV；导出当前筛选结果，最多 200 行/类。
func (a *app) v46Export(w http.ResponseWriter, r *http.Request) {
	typ := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))
	switch typ {
	case "users", "trades", "audit", "orders", "logs", "ranks", "stocks":
	default:
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "不支持的导出类型"})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=agl_"+typ+"_"+time.Now().Format("20060102_150405")+".csv")
	cw := csv.NewWriter(w)
	defer cw.Flush()
	switch typ {
	case "users":
		data := a.db.AdminUserListV46(r.URL.Query().Get("q"), r.URL.Query().Get("status"), r.URL.Query().Get("mode"),
			r.URL.Query().Get("risk"), "id", "asc", 1, 200)
		_ = cw.Write([]string{"id", "username", "nickname", "status", "risk", "mode", "cash", "equity", "week_profit", "positions", "today_trades", "today_decisions", "last_login_at"})
		for _, m := range data["items"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["username"]), csvText(m["nickname"]), csvText(m["status"]), csvText(m["risk_level"]), csvText(m["mode"]), csvText(m["cash"]), csvText(m["equity"]), csvText(m["week_profit"]), csvText(m["positions"]), csvText(m["today_trades"]), csvText(m["today_decisions"]), csvText(m["last_login_at"])})
		}
	case "trades":
		data := a.db.AdminTradeCenter(map[string]string{
			"q": r.URL.Query().Get("q"), "from": r.URL.Query().Get("from"),
			"to": r.URL.Query().Get("to"), "source": r.URL.Query().Get("source"),
		}, 1, 200)
		_ = cw.Write([]string{"id", "user_id", "username", "code", "name", "side", "shares", "price", "amount", "source", "time"})
		for _, m := range data["items"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["user_id"]), csvText(m["username"]), csvText(m["code"]), csvText(m["name"]), csvText(m["side"]), csvText(m["shares"]), csvText(m["price"]), csvText(m["amount"]), csvText(m["source"]), csvText(m["time"])})
		}
	case "audit":
		data := a.db.AdminAuditV2(map[string]string{
			"q": r.URL.Query().Get("q"), "severity": r.URL.Query().Get("severity"),
			"from": r.URL.Query().Get("from"), "to": r.URL.Query().Get("to"),
			"target_user_id": r.URL.Query().Get("target_user_id"),
		}, 1, 200)
		_ = cw.Write([]string{"id", "user", "action", "severity", "result", "target_user_id", "detail", "created_at"})
		for _, m := range data["items"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["user"]), csvText(m["action"]), csvText(m["severity"]), csvText(m["result"]), csvText(m["target_user_id"]), csvText(m["detail"]), csvText(m["created_at"])})
		}
	case "orders":
		data := a.db.AdminTradeCenter(map[string]string{"q": r.URL.Query().Get("q")}, 1, 200)
		_ = cw.Write([]string{"id", "user_id", "username", "code", "side", "order_type", "trigger_type", "trigger_price", "action", "shares", "filled_shares", "avg_fill_price", "limit_price", "status", "frozen_cash", "frozen_shares", "actor", "created_at"})
		for _, m := range data["orders"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["user_id"]), csvText(m["username"]), csvText(m["code"]), csvText(m["side"]), csvText(m["order_type"]), csvText(m["trigger_type"]), csvText(m["trigger_price"]), csvText(m["action"]), csvText(m["shares"]), csvText(m["filled_shares"]), csvText(m["avg_fill_price"]), csvText(m["limit_price"]), csvText(m["status"]), csvText(m["frozen_cash"]), csvText(m["frozen_shares"]), csvText(m["source"]), csvText(m["created_at"])})
		}
	case "logs":
		data := a.db.AdminSystemLogsV46(map[string]string{
			"q": r.URL.Query().Get("q"), "level": r.URL.Query().Get("level"),
			"status": r.URL.Query().Get("status"), "category": r.URL.Query().Get("category"),
		}, 1, 200)
		_ = cw.Write([]string{"id", "level", "category", "source", "message", "detail", "resolved_at", "resolved_by", "created_at"})
		for _, m := range data["items"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["level"]), csvText(m["category"]), csvText(m["source"]), csvText(m["message"]), csvText(m["detail"]), csvText(m["resolved_at"]), csvText(m["resolved_by"]), csvText(m["created_at"])})
		}
	case "stocks":
		data := a.db.AdminMarketQuality()
		_ = cw.Write([]string{"code", "name", "board", "limit_pct", "is_st", "status", "latest_bar", "bar_count"})
		for _, m := range data["stocks"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["code"]), csvText(m["name"]), csvText(m["board"]), csvText(m["limit_pct"]), csvText(m["is_st"]), csvText(m["status"]), csvText(m["latest_bar"]), csvText(m["bar_count"])})
		}
	case "ranks":
		data := a.db.AdminRankCenter(r.URL.Query().Get("date"))
		_ = cw.Write([]string{"date", "rank", "user_id", "username", "equity", "day_return", "abnormal"})
		for _, m := range data["latest"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["date"]), csvText(m["rank"]), csvText(m["user_id"]), csvText(m["username"]), csvText(m["equity"]), csvText(m["day_return"]), csvText(m["abnormal"])})
		}
	}
}

// csvText 阻止 CSV 公式注入，同时保持数值列原样。
func csvText(v any) string {
	switch v.(type) {
	case int, int64, float64, float32:
		return fmt.Sprint(v)
	}
	s := fmt.Sprint(v)
	if s == "<nil>" {
		return ""
	}
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		return "'" + s
	}
	return s
}

// ensure json import used for future action payloads
var _ = json.Marshal
