package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/datasync"
	"aiguling/pkg/model"
	"aiguling/pkg/notify"
)

// handleAdminV46 管理端 v4.6 查询与受控动作的统一入口。
// 所有写操作都必须落审计；不做物理删除。
func (a *app) handleAdminV46(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/admin/v46/")
	switch {
	case path == "users" && r.Method == "GET":
		a.v46Users(w, r)
	case path == "user360" && r.Method == "GET":
		a.v46User360(w, r)
	case path == "market" && r.Method == "GET":
		writeJSON(w, a.db.AdminMarketQuality())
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
	case path == "config-rollback" && r.Method == "POST":
		a.v46ConfigRollback(w, r)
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
	case path == "order-cancel" && r.Method == "POST":
		a.v46CancelOrder(w, r)
	case path == "orders-cancel-stale" && r.Method == "POST":
		a.v46CancelStale(w, r)
	case path == "cash-adjust" && r.Method == "POST":
		a.v46CashAdjust(w, r)
	case path == "user-action" && r.Method == "POST":
		a.v46UserAction(w, r)
	case path == "job" && r.Method == "POST":
		a.v46Job(w, r)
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
				if n, _ := issues["oversell_pending"].(int); n > 0 {
					a.db.AddAlert("danger", "order", "卖空冻结超持仓", fmt.Sprintf("%d 个用户/代码的卖单冻结超过持仓", n))
				}
				if n, _ := issues["frozen_over_cash"].(int); n > 0 {
					a.db.AddAlert("danger", "order", "挂单冻结超现金", fmt.Sprintf("%d 个账户的挂单冻结现金超过账户现金", n))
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

func (a *app) v46CancelOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeJSON(w, map[string]any{"error": "挂单 ID 无效"})
		return
	}
	if err := a.db.AdminCancelOrder(req.ID, a.username); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, 0, "管理端撤单", "pending_order", "warn", "ok", "", "", fmt.Sprintf("order_id=%d", req.ID))
	writeJSON(w, map[string]any{"ok": true})
}

func (a *app) v46CancelStale(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Minutes int `json:"minutes"`
	}
	_ = decodeJSON(r, &req)
	if req.Minutes < 1 {
		req.Minutes = 30
	}
	n := a.db.AdminCancelStaleOrders(req.Minutes, a.username)
	a.auditV46(r, 0, "批量撤超时挂单", "pending_order", "warn", "ok", "", "", fmt.Sprintf("minutes=%d count=%d", req.Minutes, n))
	writeJSON(w, map[string]any{"ok": true, "cancelled": n})
}

func (a *app) v46ConfigRollback(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ID <= 0 {
		writeJSON(w, map[string]any{"error": "版本 ID 无效"})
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
		UserID int64   `json:"user_id"`
		Amount float64 `json:"amount"`
		Reason string  `json:"reason"`
		Note   string  `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil || req.UserID <= 0 || req.Amount == 0 {
		writeJSON(w, map[string]any{"error": "参数错误"})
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
	if err := decodeJSON(r, &req); err != nil || req.UserID <= 0 {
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

func (a *app) v46Job(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type string `json:"type"`
	}
	_ = decodeJSON(r, &req)
	if req.Type == "" {
		req.Type = "manual_check"
	}
	id := a.db.CreateJob(req.Type, a.username, 1)
	if id <= 0 {
		writeJSON(w, map[string]any{"error": "任务创建失败"})
		return
	}
	a.db.UpdateJob(id, "success", 1, "管理端手工任务已登记", `{}`)
	a.auditV46(r, 0, "创建任务", "admin_job", "info", "ok", "", "", fmt.Sprintf("%s #%d", req.Type, id))
	writeJSON(w, map[string]any{"ok": true, "id": id})
}

func (a *app) auditV46(r *http.Request, target int64, action, resource, severity, result, before, after, detail string) {
	l := &model.AuditLog{
		User: a.username, ActorID: a.uid, TargetUserID: target, Action: action, Resource: resource,
		Severity: severity, Result: result, Detail: detail, BeforeJSON: before, AfterJSON: after,
		RequestID: fmt.Sprintf("v46-%d", time.Now().UnixNano()), IP: clientIP(r), UserAgent: r.UserAgent(),
		CreatedAt: time.Now(),
	}
	uid := a.uid
	if uid == 0 {
		uid = 1
	}
	_ = a.db.User(uid).AppendAudit(l)
}

func clientIP(r *http.Request) string {
	if x := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); x != "" {
		return strings.TrimSpace(strings.Split(x, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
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
	fmt.Fprintf(w, "## 交易\n\n- 今日成交：%v 笔\n- 今日成交额：¥%.2f\n- 待成交：%v\n- 冻结现金：¥%.2f\n\n",
		tradeSummary["today_trades"], toFloat(tradeSummary["today_turnover"]),
		tradeSummary["pending"], toFloat(tradeSummary["frozen_cash"]))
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
		sum := ""
		if b, err := os.ReadFile(full); err == nil {
			h := sha256.Sum256(b)
			sum = hex.EncodeToString(h[:])
		}
		items = append(items, map[string]any{"file": e.Name(), "size": info.Size(), "modified": info.ModTime().Format(time.RFC3339), "sha256": sum})
	}
	writeJSON(w, map[string]any{"items": items})
}

func (a *app) v46BackupDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		File string `json:"file"`
	}
	if err := decodeJSON(r, &req); err != nil || req.File == "" {
		writeJSON(w, map[string]any{"error": "文件名不能为空"})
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
		_ = cw.Write([]string{"id", "username", "nickname", "status", "mode", "cash", "equity", "positions", "last_login_at"})
		for _, m := range data["items"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["username"]), csvText(m["nickname"]), csvText(m["status"]), csvText(m["mode"]), csvText(m["cash"]), csvText(m["equity"]), csvText(m["positions"]), csvText(m["last_login_at"])})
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
		_ = cw.Write([]string{"id", "user_id", "username", "code", "side", "shares", "limit_price", "status", "frozen_cash", "frozen_shares", "created_at"})
		for _, m := range data["orders"].([]map[string]any) {
			_ = cw.Write([]string{csvText(m["id"]), csvText(m["user_id"]), csvText(m["username"]), csvText(m["code"]), csvText(m["side"]), csvText(m["shares"]), csvText(m["limit_price"]), csvText(m["status"]), csvText(m["frozen_cash"]), csvText(m["frozen_shares"]), csvText(m["created_at"])})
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
