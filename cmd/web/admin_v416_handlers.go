package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/order"
	"aiguling/pkg/store"
	qrcode "github.com/skip2/go-qrcode"
)

// ---- 治理参数（可配置告警阈值 / 强制2FA / 自动熔断） ----

type governanceSettings struct {
	Require2FA      bool    `json:"require_2fa"`
	BackupHours     int     `json:"alert_backup_hours"`
	FiveXXPct       float64 `json:"alert_5xx_pct"`
	FiveXXMinReq    int     `json:"alert_5xx_min_req"`
	IntervalSec     int     `json:"alert_interval_sec"`
	AutoCircuitMins int     `json:"alert_auto_circuit_minutes"`
}

func settingInt(s string, def int) int {
	if strings.TrimSpace(s) == "" {
		return def
	}
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return v
}

func settingFloat(s string, def float64) float64 {
	if strings.TrimSpace(s) == "" {
		return def
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return def
	}
	return v
}

func (a *app) governanceSettings() governanceSettings {
	g := governanceSettings{
		Require2FA:      a.db.AdminSetting("sec.require_2fa") == "1",
		BackupHours:     settingInt(a.db.AdminSetting("alert.backup_hours"), 48),
		FiveXXPct:       settingFloat(a.db.AdminSetting("alert.5xx_pct"), 5),
		FiveXXMinReq:    settingInt(a.db.AdminSetting("alert.5xx_min_req"), 20),
		IntervalSec:     settingInt(a.db.AdminSetting("alert.interval_sec"), 120),
		AutoCircuitMins: settingInt(a.db.AdminSetting("alert.auto_circuit_minutes"), 0),
	}
	if g.BackupHours < 1 || g.BackupHours > 720 {
		g.BackupHours = 48
	}
	if g.FiveXXPct <= 0 || g.FiveXXPct > 100 {
		g.FiveXXPct = 5
	}
	if g.FiveXXMinReq < 1 || g.FiveXXMinReq > 100000 {
		g.FiveXXMinReq = 20
	}
	if g.IntervalSec < 30 || g.IntervalSec > 3600 {
		g.IntervalSec = 120
	}
	if g.AutoCircuitMins < 0 || g.AutoCircuitMins > 240 {
		g.AutoCircuitMins = 0
	}
	return g
}

func (a *app) v46Governance(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, map[string]any{"settings": a.governanceSettings(), "circuit_active": a.ops.HaltReason() != ""})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if a.adminLevel != store.AdminLevelSuper {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "仅超级管理员可修改治理参数", "code": 403})
		return
	}
	var req struct {
		Require2FA      *bool    `json:"require_2fa"`
		BackupHours     *int     `json:"alert_backup_hours"`
		FiveXXPct       *float64 `json:"alert_5xx_pct"`
		FiveXXMinReq    *int     `json:"alert_5xx_min_req"`
		IntervalSec     *int     `json:"alert_interval_sec"`
		AutoCircuitMins *int     `json:"alert_auto_circuit_minutes"`
		AdminPassword   string   `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "保存治理参数需要输入当前管理员密码确认")
		return
	}
	old := a.governanceSettings()
	g := old
	if req.Require2FA != nil {
		g.Require2FA = *req.Require2FA
	}
	if req.BackupHours != nil {
		g.BackupHours = *req.BackupHours
	}
	if req.FiveXXPct != nil {
		g.FiveXXPct = *req.FiveXXPct
	}
	if req.FiveXXMinReq != nil {
		g.FiveXXMinReq = *req.FiveXXMinReq
	}
	if req.IntervalSec != nil {
		g.IntervalSec = *req.IntervalSec
	}
	if req.AutoCircuitMins != nil {
		g.AutoCircuitMins = *req.AutoCircuitMins
	}
	if g.BackupHours < 1 || g.BackupHours > 720 {
		writeJSON(w, map[string]any{"error": "备份告警小时数范围 1~720"})
		return
	}
	if g.FiveXXPct <= 0 || g.FiveXXPct > 100 {
		writeJSON(w, map[string]any{"error": "5xx 百分比阈值范围 0~100"})
		return
	}
	if g.FiveXXMinReq < 1 || g.FiveXXMinReq > 100000 {
		writeJSON(w, map[string]any{"error": "5xx 最小请求数范围 1~100000"})
		return
	}
	if g.IntervalSec < 30 || g.IntervalSec > 3600 {
		writeJSON(w, map[string]any{"error": "巡检间隔范围 30~3600 秒"})
		return
	}
	if g.AutoCircuitMins < 0 || g.AutoCircuitMins > 240 {
		writeJSON(w, map[string]any{"error": "自动熔断时长范围 0~240 分钟（0=关闭）"})
		return
	}
	requireVal := "0"
	if g.Require2FA {
		requireVal = "1"
	}
	_ = a.db.SetAdminSetting("sec.require_2fa", requireVal)
	_ = a.db.SetAdminSetting("alert.backup_hours", strconv.Itoa(g.BackupHours))
	_ = a.db.SetAdminSetting("alert.5xx_pct", strconv.FormatFloat(g.FiveXXPct, 'f', -1, 64))
	_ = a.db.SetAdminSetting("alert.5xx_min_req", strconv.Itoa(g.FiveXXMinReq))
	_ = a.db.SetAdminSetting("alert.interval_sec", strconv.Itoa(g.IntervalSec))
	_ = a.db.SetAdminSetting("alert.auto_circuit_minutes", strconv.Itoa(g.AutoCircuitMins))
	oldJ, _ := json.Marshal(old)
	newJ, _ := json.Marshal(g)
	a.auditV46(r, 0, "更新治理参数", "governance", "warn", "ok", string(oldJ), string(newJ), "更新强制2FA/告警阈值/自动熔断配置")
	writeJSON(w, map[string]any{"ok": true, "settings": g})
}

// ---- 细粒度定时熔断（用户/品种/板块） ----

func (a *app) v46Locks(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, map[string]any{"items": a.ops.ActiveLocks()})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Action        string `json:"action"` // add_user/add_symbol/add_sector/remove
		Kind          string `json:"kind"`
		Target        string `json:"target"`
		UserID        int64  `json:"user_id"`
		Code          string `json:"code"`
		Sector        string `json:"sector"`
		Minutes       int    `json:"minutes"`
		Reason        string `json:"reason"`
		AdminPassword string `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "调整临时熔断需要输入当前管理员密码确认")
		return
	}
	if req.Minutes <= 0 {
		req.Minutes = 30
	}
	if req.Minutes > 7*24*60 {
		writeJSON(w, map[string]any{"error": "单次临时锁定最长 7 天"})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员临时熔断"
	}
	switch req.Action {
	case "add_user":
		uid := req.UserID
		if uid <= 0 {
			uid, _ = strconv.ParseInt(strings.TrimSpace(req.Target), 10, 64)
		}
		u, err := a.db.GetUserByID(uid)
		if err != nil || u == nil || u.Role != "member" || u.Status == "deleted" {
			writeJSON(w, map[string]any{"error": "会员不存在"})
			return
		}
		a.ops.AddLock("user", strconv.FormatInt(uid, 10), req.Minutes, a.username, reason)
		a.stopUserAutomation(uid, "管理员临时锁定")
		canceled, _ := a.cancelAllPendingOrders(uid, "管理员临时锁定")
		_ = a.db.SetAdminSetting("locks", a.ops.ExportLocks())
		a.auditV46(r, uid, "临时熔断-用户", "risk", "danger", "ok", "", "", fmt.Sprintf("锁定用户 %s %d 分钟：%s，撤单 %d 笔", u.Username, req.Minutes, reason, canceled))
		writeJSON(w, map[string]any{"ok": true, "canceled_orders": canceled})
	case "add_symbol":
		code := normalizeBanCode(req.Code)
		if code == "" {
			code = normalizeBanCode(req.Target)
		}
		if code == "" {
			writeJSON(w, map[string]any{"error": "请指定证券代码"})
			return
		}
		a.ops.AddLock("symbol", code, req.Minutes, a.username, reason)
		_ = a.db.SetAdminSetting("locks", a.ops.ExportLocks())
		a.auditV46(r, 0, "临时熔断-品种", "risk", "warn", "ok", "", "", fmt.Sprintf("禁买 %s %d 分钟：%s", code, req.Minutes, reason))
		writeJSON(w, map[string]any{"ok": true, "code": code})
	case "add_sector":
		sec := strings.TrimSpace(req.Sector)
		if sec == "" {
			sec = strings.TrimSpace(req.Target)
		}
		if sec == "" {
			writeJSON(w, map[string]any{"error": "请指定板块名称"})
			return
		}
		a.ops.AddLock("sector", sec, req.Minutes, a.username, reason)
		_ = a.db.SetAdminSetting("locks", a.ops.ExportLocks())
		a.auditV46(r, 0, "临时熔断-板块", "risk", "warn", "ok", "", "", fmt.Sprintf("禁买板块 %s %d 分钟：%s", sec, req.Minutes, reason))
		writeJSON(w, map[string]any{"ok": true, "sector": sec})
	case "remove":
		kind, target := strings.TrimSpace(req.Kind), strings.TrimSpace(req.Target)
		if kind == "user" && req.UserID > 0 {
			target = strconv.FormatInt(req.UserID, 10)
		}
		if kind == "symbol" {
			target = normalizeBanCode(target)
		}
		if kind == "" || target == "" {
			writeJSON(w, map[string]any{"error": "缺少 kind/target"})
			return
		}
		if !a.ops.RemoveLock(kind, target) {
			writeJSON(w, map[string]any{"error": "未找到该锁定"})
			return
		}
		_ = a.db.SetAdminSetting("locks", a.ops.ExportLocks())
		a.auditV46(r, 0, "解除临时熔断", "risk", "warn", "ok", "", "", "解除 "+kind+"："+target)
		writeJSON(w, map[string]any{"ok": true})
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
	}
}

// ---- 批量操作 ----

func (a *app) forceCloseCore(uid int64, rawCode string, sharesReq int, reason string) (orderID int64, status string, sold int, avg float64, err error) {
	u, e := a.db.GetUserByID(uid)
	if e != nil || u == nil || u.Role != "member" || u.Status == "deleted" {
		return 0, "", 0, 0, fmt.Errorf("会员不存在")
	}
	code := normalizeBanCode(rawCode)
	if code == "" {
		return 0, "", 0, 0, fmt.Errorf("请指定证券代码")
	}
	loop := a.mgr.For(uid)
	lock := loop.AccountLock()
	lock.Lock()
	defer lock.Unlock()
	acct := loop.Account()
	if acct == nil {
		return 0, "", 0, 0, fmt.Errorf("账户不可用")
	}
	var pos *model.Position
	for i := range acct.Positions {
		p := &acct.Positions[i]
		if normalizeBanCode(p.Code) == code && p.Shares > 0 {
			pos = p
			break
		}
	}
	if pos == nil {
		return 0, "", 0, 0, fmt.Errorf("该会员未持有此证券")
	}
	sellable := pos.Shares
	today := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02")
	if pos.TodayBuyDate == today && pos.TodayBuyShares > 0 {
		sellable -= pos.TodayBuyShares
	}
	if sellable <= 0 {
		return 0, "", 0, 0, fmt.Errorf("今日买入股份受 T+1 限制，暂无可卖数量")
	}
	shares := sharesReq
	if shares <= 0 || shares > sellable {
		shares = sellable
	}
	scope := a.resolveScopeWithRetry(uid, u, acct, nil)
	ord, e := a.orders.Place(context.Background(), order.PlaceRequest{
		UserID: uid, Actor: "admin_force_close", Code: code, Side: "sell", Action: "close",
		OrderType: "market", Shares: shares, Reason: "管理员强制平仓：" + reason,
		IdempotencyKey: fmt.Sprintf("admin-bfc-%d-%d", uid, time.Now().UnixNano()),
		Scope:          scope, BypassBlock: true,
	})
	if e != nil {
		return 0, "", 0, 0, e
	}
	return ord.ID, ord.Status, shares, ord.AvgFillPrice, nil
}

func (a *app) v46Bulk(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Action        string `json:"action"`
		Confirm       string `json:"confirm"`
		Reason        string `json:"reason"`
		AdminPassword string `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "批量操作需要输入当前管理员密码确认")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员批量操作"
	}
	switch req.Action {
	case "cancel_all_pending":
		if a.orders == nil {
			writeJSON(w, map[string]any{"error": "订单服务未就绪"})
			return
		}
		pairs := a.db.PendingAllOrderIDs()
		okN, failN := 0, 0
		for _, p := range pairs {
			if err := a.orders.Cancel(p[0], p[1], "管理员批量撤单："+reason); err != nil {
				failN++
				continue
			}
			okN++
		}
		a.auditV46(r, 0, "批量撤销全部未成交订单", "order", "warn", "ok", "", fmt.Sprintf("成功%d 失败%d", okN, failN), reason)
		writeJSON(w, map[string]any{"ok": true, "total": len(pairs), "success": okN, "failed": failN})
	case "force_close_all":
		if strings.TrimSpace(req.Confirm) != "全部平仓" {
			writeJSON(w, map[string]any{"error": "高危操作：请在确认框输入“全部平仓”后再执行"})
			return
		}
		if a.orders == nil {
			writeJSON(w, map[string]any{"error": "订单服务未就绪"})
			return
		}
		if !a.tradingOpen() {
			writeJSON(w, map[string]any{"error": "当前非交易时段，无法批量强制平仓"})
			return
		}
		holds := a.db.AllPositionHoldings()
		okN, failN, skipped := 0, 0, 0
		var failed []string
		for _, h := range holds {
			oid, _, _, _, err := a.forceCloseCore(h.UserID, h.Code, 0, reason)
			if err != nil {
				if strings.Contains(err.Error(), "T+1") || strings.Contains(err.Error(), "未持有") {
					skipped++
				} else {
					failN++
				}
				if len(failed) < 8 {
					failed = append(failed, fmt.Sprintf("u%d/%s: %s", h.UserID, h.Code, err.Error()))
				}
				continue
			}
			_ = oid
			okN++
		}
		a.auditV46(r, 0, "批量强制平仓", "position", "danger", "ok", "", fmt.Sprintf("成功%d 跳过%d 失败%d", okN, skipped, failN), reason)
		writeJSON(w, map[string]any{"ok": true, "total": len(holds), "success": okN, "skipped": skipped, "failed": failN, "errors": failed})
	case "unfreeze_all":
		n, err := a.db.UnfreezeAllMembers()
		if err != nil {
			writeJSON(w, map[string]any{"error": "批量解冻失败：" + err.Error()})
			return
		}
		a.auditV46(r, 0, "批量解冻全部会员", "user", "warn", "ok", "", fmt.Sprintf("%d 人", n), reason)
		writeJSON(w, map[string]any{"ok": true, "unfrozen": n})
	case "resume_auto_all":
		if a.autopilot == nil {
			writeJSON(w, map[string]any{"error": "自动交易控制器未初始化"})
			return
		}
		armed, failed := 0, 0
		for _, u := range a.db.ListMembers() {
			if u.Status != "active" {
				continue
			}
			if a.db.LoadUserLLM(u.ID).Mode != "auto" {
				continue
			}
			if err := a.autopilot.Arm(u.ID, true); err != nil {
				failed++
				continue
			}
			armed++
		}
		a.auditV46(r, 0, "批量恢复自动交易", "ai_runtime", "warn", "ok", "", fmt.Sprintf("恢复%d 失败%d", armed, failed), reason)
		writeJSON(w, map[string]any{"ok": true, "armed": armed, "failed": failed})
	default:
		writeJSON(w, map[string]any{"error": "未知批量操作"})
	}
}

// ---- 双人复核审批 ----

var approvalEndpoints = map[string]string{
	"cash-adjust":     "资金调整",
	"config-rollback": "配置回滚",
	"force-close":     "强制平仓",
	"order-cancel":    "人工撤单",
	"backup-delete":   "删除备份",
}

type approvalPayload struct {
	Payload       json.RawMessage `json:"payload"`
	Summary       string          `json:"summary"`
	Reason        string          `json:"reason"`
	AdminPassword string          `json:"admin_password"`
}

func (a *app) v46Approvals(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, map[string]any{"items": a.db.ListAdminApprovals(), "endpoints": approvalEndpoints, "self_id": a.uid, "self_level": a.adminLevel})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Action        string          `json:"action"` // request / approve / reject
		ID            int64           `json:"id"`
		Endpoint      string          `json:"endpoint"`
		Payload       json.RawMessage `json:"payload"`
		Summary       string          `json:"summary"`
		Reason        string          `json:"reason"`
		Note          string          `json:"note"`
		AdminPassword string          `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	switch req.Action {
	case "request":
		ep := strings.TrimSpace(req.Endpoint)
		if _, ok := approvalEndpoints[ep]; !ok {
			writeJSON(w, map[string]any{"error": "该接口不在双人复核白名单内"})
			return
		}
		if len(bytes.TrimSpace(req.Payload)) == 0 || string(bytes.TrimSpace(req.Payload)) == "null" {
			req.Payload = json.RawMessage(`{}`)
		}
		var probe map[string]any
		if err := json.Unmarshal(req.Payload, &probe); err != nil {
			writeJSON(w, map[string]any{"error": "payload 必须为 JSON 对象"})
			return
		}
		if _, exists := probe["admin_password"]; exists {
			writeJSON(w, map[string]any{"error": "payload 中不得包含 admin_password"})
			return
		}
		summary := strings.TrimSpace(req.Summary)
		if summary == "" {
			summary = approvalEndpoints[ep]
		}
		id, err := a.db.CreateAdminApproval(&store.AdminApproval{
			Endpoint: ep, BodyJSON: string(req.Payload), Summary: summary, Reason: strings.TrimSpace(req.Reason),
			RequesterID: a.uid, Requester: a.username,
		})
		if err != nil {
			writeJSON(w, map[string]any{"error": "提交失败：" + err.Error()})
			return
		}
		a.auditV46(r, 0, "提交双人复核", "approval", "info", "ok", "", fmt.Sprintf("#%d %s", id, ep), summary+"："+req.Reason)
		writeJSON(w, map[string]any{"ok": true, "id": id})
	case "approve":
		if a.adminLevel != store.AdminLevelSuper {
			w.WriteHeader(http.StatusForbidden)
			writeJSON(w, map[string]any{"error": "仅超级管理员可审批通过", "code": 403})
			return
		}
		if !a.verifyAdminPassword(req.AdminPassword) {
			a.rejectNeedAdminPassword(w, "审批通过需要输入当前管理员密码确认")
			return
		}
		ap := a.db.GetAdminApproval(req.ID)
		if ap == nil {
			writeJSON(w, map[string]any{"error": "审批单不存在"})
			return
		}
		if ap.Status != "pending" {
			writeJSON(w, map[string]any{"error": "该审批单已处理：" + ap.Status})
			return
		}
		// 也禁止同一人用不同账号自审：申请人 ID 必须与审批人不同。
		if ap.RequesterID == a.uid {
			writeJSON(w, map[string]any{"error": "双人复核要求审批人与申请人不能为同一账号"})
			return
		}
		label, ok := approvalEndpoints[ap.Endpoint]
		if !ok {
			writeJSON(w, map[string]any{"error": "接口不在复核白名单"})
			return
		}
		// 将审批人密码注入请求体，复用原接口自身的二次密码校验与业务逻辑。
		body := map[string]any{}
		_ = json.Unmarshal([]byte(ap.BodyJSON), &body)
		body["admin_password"] = req.AdminPassword
		raw, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		fakeReq := httptest.NewRequest("POST", "/api/admin/v46/"+ap.Endpoint, bytes.NewReader(raw))
		fakeReq.Header.Set("Content-Type", "application/json")
		view := *a
		view.adminLevel = store.AdminLevelSuper
		view.username = a.username
		fakeReq = fakeReq.WithContext(context.WithValue(fakeReq.Context(), ctxKeyApp{}, &view))
		switch ap.Endpoint {
		case "cash-adjust":
			view.v46CashAdjust(rec, fakeReq)
		case "config-rollback":
			view.v46ConfigRollback(rec, fakeReq)
		case "force-close":
			view.v46ForceClose(rec, fakeReq)
		case "order-cancel":
			view.v46OrderCancel(rec, fakeReq)
		case "backup-delete":
			view.v46BackupDelete(rec, fakeReq)
		}
		result := strings.TrimSpace(rec.Body.String())
		var parsed map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &parsed)
		execOK := rec.Code >= 200 && rec.Code < 300 && parsed["error"] == nil && parsed["ok"] != false
		if execOK {
			a.db.DecideAdminApproval(ap.ID, "approved", a.uid, a.username, "ok", truncateRunes(result, 300))
			a.auditV46(r, 0, "双人复核通过并执行", "approval", "warn", "ok", ap.Status, "approved", fmt.Sprintf("#%d %s(%s) 申请人=%s 审批人=%s 结果=%s", ap.ID, ap.Endpoint, label, ap.Requester, a.username, truncateRunes(result, 200)))
			writeJSON(w, map[string]any{"ok": true, "status": "approved", "result": json.RawMessage(result)})
			return
		}
		msg := truncateRunes(result, 300)
		a.db.DecideAdminApproval(ap.ID, "failed", a.uid, a.username, "failed", msg)
		a.auditV46(r, 0, "双人复核执行失败", "approval", "warn", "fail", ap.Status, "failed", fmt.Sprintf("#%d %s 错误=%s", ap.ID, ap.Endpoint, msg))
		writeJSON(w, map[string]any{"ok": false, "status": "failed", "error": "下游执行失败：" + msg})
	case "reject":
		ap := a.db.GetAdminApproval(req.ID)
		if ap == nil {
			writeJSON(w, map[string]any{"error": "审批单不存在"})
			return
		}
		if ap.Status != "pending" {
			writeJSON(w, map[string]any{"error": "该审批单已处理：" + ap.Status})
			return
		}
		if a.adminLevel == store.AdminLevelViewer || (a.adminLevel == store.AdminLevelOps && ap.RequesterID == a.uid) {
			writeJSON(w, map[string]any{"error": "无权限驳回该审批单（viewer 不可写；ops 不可驳回自己提交的申请）"})
			return
		}
		note := strings.TrimSpace(req.Note)
		if !a.db.DecideAdminApproval(ap.ID, "rejected", a.uid, a.username, "rejected", note) {
			writeJSON(w, map[string]any{"error": "操作失败，请刷新重试"})
			return
		}
		a.auditV46(r, 0, "驳回双人复核", "approval", "info", "ok", "pending", "rejected", fmt.Sprintf("#%d %s 备注=%s", ap.ID, ap.Endpoint, note))
		writeJSON(w, map[string]any{"ok": true, "status": "rejected"})
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
	}
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// v46TwoFAQR 返回当前待启用 2FA 密钥的 otpauth 二维码 PNG。
func (a *app) v46TwoFAQR(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	secret, enabled := a.db.Admin2FAState(a.uid)
	if enabled {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "已启用 2FA，无需扫码"})
		return
	}
	if secret == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "请先生成 2FA 密钥"})
		return
	}
	png, err := qrcode.Encode(store.TOTPProvisionURI("AI股灵", a.username, secret), qrcode.Medium, 240)
	if err != nil {
		writeJSON(w, map[string]any{"error": "二维码生成失败"})
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}
