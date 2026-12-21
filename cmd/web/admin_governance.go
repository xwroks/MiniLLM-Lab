package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/auth"
	"aiguling/pkg/model"
	"aiguling/pkg/order"
	"aiguling/pkg/sector"
	"aiguling/pkg/store"
)

// adminPermissionDenied 管理端三级权限矩阵：
//   - super：全部允许
//   - viewer：只读（仅安全方法 GET/HEAD/OPTIONS）
//   - ops：允许日常运营与交易治理写操作，禁止超管专属路径
func adminPermissionDenied(level string, r *http.Request) string {
	level = store.NormalizeAdminLevel(level)
	if level == store.AdminLevelViewer {
		if !isSafeHTTPMethod(r.Method) {
			return "只读管理员（viewer）不允许执行写操作，请联系超级管理员"
		}
		return ""
	}
	if level == store.AdminLevelOps {
		p := r.URL.Path
		superOnly := []string{
			"/api/admin/config",
			"/api/admin/reset",
			"/api/admin/users",
			"/api/admin/backup",
			"/api/admin/v46/backup-delete",
			"/api/admin/v46/cash-adjust",
			"/api/admin/v46/config-rollback",
			"/api/admin/v46/admin-logout-all",
			"/api/admin/v46/admins",
			"/api/admin/v46/admin-level",
			"/api/admin/v46/bans",
			"/api/admin/eligibility/policy",
		}
		for _, sp := range superOnly {
			if p == sp || strings.HasPrefix(p, sp+"/") {
				return "该操作仅超级管理员（super）可执行"
			}
		}
	}
	return ""
}

// playerFrozenBlocked 冻结交易账号在玩家端被拦截的交易类请求（只读接口仍放行）。
func playerFrozenBlocked(r *http.Request) bool {
	if isSafeHTTPMethod(r.Method) {
		return false
	}
	p := r.URL.Path
	blocked := []string{"/api/orders", "/api/withdraw", "/api/me/run-auto", "/api/me/autopilot",
		"/api/me/mode", "/api/me/mandate", "/api/advice", "/api/evolve", "/api/backtest"}
	for _, b := range blocked {
		if p == b || strings.HasPrefix(p, b+"/") {
			return true
		}
	}
	return false
}

// verifyAdminPassword 敏感操作二次密码确认：校验当前登录管理员账号密码。
func (a *app) verifyAdminPassword(pwd string) bool {
	if strings.TrimSpace(pwd) == "" || a.uid <= 0 {
		return false
	}
	u, err := a.db.GetUserByID(a.uid)
	if err != nil || u == nil || u.Role != "admin" {
		return false
	}
	return auth.VerifyPassword(pwd, u.PasswordHash, u.Salt)
}

func (a *app) rejectNeedAdminPassword(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusForbidden)
	writeJSON(w, map[string]any{"error": msg, "code": "admin_password_required"})
}

// normalizeBanCode 规范化证券代码（带市场前缀）。
func normalizeBanCode(raw string) string {
	c := strings.ToLower(strings.TrimSpace(raw))
	if c == "" {
		return ""
	}
	if strings.HasPrefix(c, "sh") || strings.HasPrefix(c, "sz") || strings.HasPrefix(c, "bj") {
		return c
	}
	switch c[0] {
	case '6', '5', '9':
		return "sh" + c
	case '0', '1', '2', '3':
		return "sz" + c
	case '4', '8':
		return "bj" + c
	}
	return c
}

func splitCSV(v string) []string {
	out := []string{}
	for _, s := range strings.Split(v, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// symbolBlockReason 管理员配置的禁买品种/板块（仅拦买入，卖出平仓不受限）。
func (a *app) symbolBlockReason(code string) string {
	if a == nil || a.db == nil {
		return ""
	}
	code = normalizeBanCode(code)
	for _, c := range splitCSV(a.db.AdminSetting("bans.codes")) {
		if normalizeBanCode(c) == code {
			return "该品种已被管理员设置禁买：" + code
		}
	}
	if sec := strings.TrimSpace(sector.Name(code)); sec != "" {
		for _, s := range splitCSV(a.db.AdminSetting("bans.sectors")) {
			if strings.EqualFold(s, sec) {
				return "该板块已被管理员设置禁买：" + sec
			}
		}
	}
	return ""
}

// ---- 管理员账号与分级 ----

func (a *app) v46Admins(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	writeJSON(w, map[string]any{"items": a.db.ListAdminAccounts(), "self_id": a.uid, "self_level": a.adminLevel})
}

func (a *app) v46AdminLevel(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		UserID        int64  `json:"user_id"`
		Level         string `json:"level"`
		AdminPassword string `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if a.adminLevel != store.AdminLevelSuper {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "仅超级管理员可调整管理员等级", "code": 403})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "请输入当前管理员密码确认")
		return
	}
	lv := strings.TrimSpace(req.Level)
	if lv != store.AdminLevelSuper && lv != store.AdminLevelOps && lv != store.AdminLevelViewer {
		writeJSON(w, map[string]any{"error": "等级无效（super/ops/viewer）"})
		return
	}
	target, err := a.db.GetUserByID(req.UserID)
	if err != nil || target == nil || target.Role != "admin" || target.Status == "deleted" {
		writeJSON(w, map[string]any{"error": "管理员账号不存在"})
		return
	}
	before := a.db.AdminLevel(req.UserID)
	if before == store.AdminLevelSuper && lv != store.AdminLevelSuper {
		supers := 0
		for _, acc := range a.db.ListAdminAccounts() {
			if acc.Level == store.AdminLevelSuper && acc.Status == "active" {
				supers++
			}
		}
		if supers <= 1 {
			writeJSON(w, map[string]any{"error": "至少保留一名启用状态的超级管理员"})
			return
		}
	}
	if err := a.db.SetAdminLevel(req.UserID, lv, a.username); err != nil {
		writeJSON(w, map[string]any{"error": "保存失败: " + err.Error()})
		return
	}
	a.auditV46(r, req.UserID, "调整管理员等级", "admin_role", "warn", "ok", before, lv, "管理员 #"+strconv.FormatInt(req.UserID, 10)+" 等级 "+before+" → "+lv)
	writeJSON(w, map[string]any{"ok": true, "level": lv})
}

// ---- 审计哈希链导出与校验 ----

func (a *app) v46AuditVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	writeJSON(w, a.db.VerifyAuditChain())
}

func (a *app) v46AuditExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	rows := a.db.ListAuditExport(limit, strings.TrimSpace(r.URL.Query().Get("action")))
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	ts := time.Now().Format("20060102_150405")
	if format == "json" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=agl_audit_"+ts+".json")
		_ = json.NewEncoder(w).Encode(map[string]any{"exported_at": time.Now().Format(time.RFC3339), "count": len(rows), "items": rows})
		a.auditV46(r, 0, "导出审计日志", "audit", "info", "ok", "", "", fmt.Sprintf("导出 %d 条（JSON）", len(rows)))
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=agl_audit_"+ts+".csv")
	_, _ = w.Write([]byte("\xef\xbb\xbf"))
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "created_at", "user", "actor_id", "target_user_id", "action", "resource", "severity", "result", "detail", "ip", "request_id", "prev_hash", "row_hash"})
	for _, x := range rows {
		_ = cw.Write([]string{strconv.FormatInt(x.ID, 10), x.CreatedAt, x.User, strconv.FormatInt(x.ActorID, 10),
			strconv.FormatInt(x.TargetUserID, 10), x.Action, x.Resource, x.Severity, x.Result, x.Detail, x.IP, x.RequestID, x.PrevHash, x.RowHash})
	}
	cw.Flush()
	a.auditV46(r, 0, "导出审计日志", "audit", "info", "ok", "", "", fmt.Sprintf("导出 %d 条（CSV）", len(rows)))
}

// ---- 管理端撤单与强制平仓 ----

func (a *app) v46OrderCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		UserID        int64  `json:"user_id"`
		OrderID       int64  `json:"order_id"`
		Reason        string `json:"reason"`
		AdminPassword string `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "撤单需要输入当前管理员密码确认")
		return
	}
	if a.orders == nil {
		writeJSON(w, map[string]any{"error": "订单服务未就绪"})
		return
	}
	u, err := a.db.GetUserByID(req.UserID)
	if err != nil || u == nil || u.Role != "member" {
		writeJSON(w, map[string]any{"error": "会员不存在"})
		return
	}
	o, err := a.db.User(req.UserID).LoadOrder(req.OrderID)
	if err != nil || o == nil || o.UserID != req.UserID {
		writeJSON(w, map[string]any{"error": "订单不存在"})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员人工撤单"
	}
	if err := a.orders.Cancel(req.UserID, req.OrderID, "管理员撤单："+reason); err != nil {
		writeJSON(w, map[string]any{"error": "撤单失败：" + err.Error()})
		return
	}
	a.auditV46(r, req.UserID, "管理端撤单", "order", "warn", "ok", o.Status, "canceled", fmt.Sprintf("订单#%d %s %s reason=%s", o.ID, o.Code, o.Side, reason))
	writeJSON(w, map[string]any{"ok": true, "order_id": o.ID})
}

func (a *app) v46ForceClose(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		UserID        int64  `json:"user_id"`
		Code          string `json:"code"`
		Shares        int    `json:"shares"` // 0=全部可卖数量
		Reason        string `json:"reason"`
		AdminPassword string `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "强制平仓需要输入当前管理员密码确认")
		return
	}
	if a.orders == nil {
		writeJSON(w, map[string]any{"error": "订单服务未就绪"})
		return
	}
	if !a.tradingOpen() {
		writeJSON(w, map[string]any{"error": "当前非交易时段，无法强制平仓"})
		return
	}
	u, err := a.db.GetUserByID(req.UserID)
	if err != nil || u == nil || u.Role != "member" || u.Status == "deleted" {
		writeJSON(w, map[string]any{"error": "会员不存在"})
		return
	}
	code := normalizeBanCode(req.Code)
	if code == "" {
		writeJSON(w, map[string]any{"error": "请指定证券代码"})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员强制平仓"
	}
	loop := a.mgr.For(req.UserID)
	lock := loop.AccountLock()
	lock.Lock()
	defer lock.Unlock()
	acct := loop.Account()
	if acct == nil {
		writeJSON(w, map[string]any{"error": "账户不可用"})
		return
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
		writeJSON(w, map[string]any{"error": "该会员未持有此证券"})
		return
	}
	sellable := pos.Shares
	today := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02")
	if pos.TodayBuyDate == today && pos.TodayBuyShares > 0 {
		sellable -= pos.TodayBuyShares
	}
	if sellable <= 0 {
		writeJSON(w, map[string]any{"error": "今日买入股份受 T+1 限制，暂无可卖数量"})
		return
	}
	shares := req.Shares
	if shares <= 0 || shares > sellable {
		shares = sellable
	}
	scope := a.resolveScopeWithRetry(req.UserID, u, acct, nil)
	ord, err := a.orders.Place(context.Background(), order.PlaceRequest{
		UserID: req.UserID, Actor: "admin_force_close", Code: code, Side: "sell", Action: "close",
		OrderType: "market", Shares: shares, Reason: "管理员强制平仓：" + reason,
		IdempotencyKey: fmt.Sprintf("admin-fc-%d-%d", req.UserID, time.Now().UnixNano()),
		Scope:          scope, BypassBlock: true,
	})
	if err != nil {
		writeJSON(w, map[string]any{"error": "强制平仓失败：" + err.Error()})
		return
	}
	a.auditV46(r, req.UserID, "管理端强制平仓", "position", "warn", "ok", fmt.Sprintf("%s %d股", pos.Code, pos.Shares), fmt.Sprintf("卖出 %d股 订单#%d", shares, ord.ID), "原因："+reason)
	writeJSON(w, map[string]any{"ok": true, "order_id": ord.ID, "status": ord.Status, "shares": shares, "avg_fill_price": ord.AvgFillPrice})
}

// ---- 管理员 TOTP 2FA ----

func (a *app) v46TwoFA(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		secret, enabled := a.db.Admin2FAState(a.uid)
		out := map[string]any{"enabled": enabled, "recovery_remaining": a.db.AdminRecoveryRemaining(a.uid), "require_2fa": a.governanceSettings().Require2FA}
		if !enabled && secret != "" {
			out["pending_secret"] = secret
			out["otpauth"] = store.TOTPProvisionURI("AI股灵", a.username, secret)
		}
		writeJSON(w, out)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Action        string `json:"action"` // setup / enable / disable / reset_other
		Code          string `json:"code"`
		UserID        int64  `json:"user_id"`
		AdminPassword string `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	switch req.Action {
	case "setup":
		if !a.verifyAdminPassword(req.AdminPassword) {
			a.rejectNeedAdminPassword(w, "生成 2FA 密钥需要输入当前管理员密码确认")
			return
		}
		secret := store.GenerateTOTPSecret()
		if err := a.db.SaveAdmin2FASecret(a.uid, secret); err != nil {
			writeJSON(w, map[string]any{"error": "保存失败: " + err.Error()})
			return
		}
		a.auditV46(r, a.uid, "生成2FA密钥", "two_factor", "warn", "ok", "", "", "管理员生成 TOTP 密钥待启用")
		writeJSON(w, map[string]any{"ok": true, "secret": secret, "otpauth": store.TOTPProvisionURI("AI股灵", a.username, secret)})
	case "enable":
		secret, enabled := a.db.Admin2FAState(a.uid)
		if enabled {
			writeJSON(w, map[string]any{"error": "已启用 2FA"})
			return
		}
		if secret == "" {
			writeJSON(w, map[string]any{"error": "请先生成 2FA 密钥"})
			return
		}
		codes, ok := a.db.EnableAdmin2FAWithRecovery(a.uid, secret, req.Code)
		if !ok {
			writeJSON(w, map[string]any{"error": "动态验证码错误，请确认验证器已添加且时间同步"})
			return
		}
		a.auditV46(r, a.uid, "启用2FA", "two_factor", "warn", "ok", "disabled", "enabled", "管理员启用 TOTP 两步验证（已生成 8 个一次性恢复码）")
		writeJSON(w, map[string]any{"ok": true, "recovery_codes": codes})
	case "disable":
		if !a.verifyAdminPassword(req.AdminPassword) {
			a.rejectNeedAdminPassword(w, "关闭 2FA 需要输入当前管理员密码确认")
			return
		}
		if err := a.db.DisableAdmin2FA(a.uid); err != nil {
			writeJSON(w, map[string]any{"error": "关闭失败: " + err.Error()})
			return
		}
		_ = a.db.ResetAdmin2FA(a.uid)
		a.auditV46(r, a.uid, "关闭2FA", "two_factor", "warn", "ok", "enabled", "disabled", "管理员关闭 TOTP 两步验证并清空恢复码")
		writeJSON(w, map[string]any{"ok": true})
	case "reset_other":
		if a.adminLevel != store.AdminLevelSuper {
			w.WriteHeader(http.StatusForbidden)
			writeJSON(w, map[string]any{"error": "仅超级管理员可重置其他管理员的 2FA", "code": 403})
			return
		}
		if !a.verifyAdminPassword(req.AdminPassword) {
			a.rejectNeedAdminPassword(w, "重置他人 2FA 需要输入当前管理员密码确认")
			return
		}
		if req.UserID <= 0 {
			writeJSON(w, map[string]any{"error": "缺少 user_id"})
			return
		}
		if req.UserID == a.uid {
			writeJSON(w, map[string]any{"error": "重置自己的 2FA 请使用关闭功能"})
			return
		}
		tgt, err := a.db.GetUserByID(req.UserID)
		if err != nil || tgt == nil || tgt.Role != "admin" {
			writeJSON(w, map[string]any{"error": "管理员账号不存在"})
			return
		}
		if err := a.db.ResetAdmin2FA(req.UserID); err != nil {
			writeJSON(w, map[string]any{"error": "重置失败: " + err.Error()})
			return
		}
		a.auditV46(r, req.UserID, "超管重置他人2FA", "two_factor", "danger", "ok", "enabled", "disabled", "超级管理员重置账号 "+tgt.Username+" 的两步验证")
		writeJSON(w, map[string]any{"ok": true})
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
	}
}

// ---- 禁买品种/板块 ----

func (a *app) v46Bans(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, map[string]any{"codes": splitCSV(a.db.AdminSetting("bans.codes")), "sectors": splitCSV(a.db.AdminSetting("bans.sectors"))})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Codes         []string `json:"codes"`
		Sectors       []string `json:"sectors"`
		AdminPassword string   `json:"admin_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if a.adminLevel != store.AdminLevelSuper {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "仅超级管理员可调整禁买列表", "code": 403})
		return
	}
	if !a.verifyAdminPassword(req.AdminPassword) {
		a.rejectNeedAdminPassword(w, "保存禁买配置需要输入当前管理员密码确认")
		return
	}
	codes, sectors := []string{}, []string{}
	for _, c := range req.Codes {
		c = strings.TrimSpace(c)
		if c != "" {
			codes = append(codes, normalizeBanCode(c))
		}
	}
	for _, s := range req.Sectors {
		s = strings.TrimSpace(s)
		if s != "" {
			sectors = append(sectors, s)
		}
	}
	oldCodes := a.db.AdminSetting("bans.codes")
	oldSectors := a.db.AdminSetting("bans.sectors")
	_ = a.db.SetAdminSetting("bans.codes", strings.Join(codes, ","))
	_ = a.db.SetAdminSetting("bans.sectors", strings.Join(sectors, ","))
	a.auditV46(r, 0, "更新禁买配置", "trade_ban", "warn", "ok", oldCodes+" | "+oldSectors, strings.Join(codes, ",")+" | "+strings.Join(sectors, ","), "更新禁买品种/板块列表")
	writeJSON(w, map[string]any{"ok": true, "codes": codes, "sectors": sectors})
}
