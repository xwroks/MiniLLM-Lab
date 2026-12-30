package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/auth"
	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/datasync"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/loop"
	"aiguling/pkg/mode"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/store"
	"aiguling/pkg/strategy"
)

// heavyPlanSlots 限制全市场 120 只候选的重型计划并发。
// SQLite 单写者 + 图表源全局锁下，多用户同时开盘会产生数秒级写锁竞争；
// 只放行 3 路既保持吞吐，又避免 SQLITE_BUSY 丢证据。
var heavyPlanSlots = make(chan struct{}, 3)

func acquireHeavyPlanSlot(ctx context.Context) bool {
	select {
	case heavyPlanSlots <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func releaseHeavyPlanSlot() { <-heavyPlanSlots }

// tryAcquireHeavyPlanSlot 非阻塞尝试占用重型分析槽位，供后台定时调度使用：
// 槽位已满时跳过本轮，避免为每个用户都创建阻塞等待的 goroutine。
func tryAcquireHeavyPlanSlot() bool {
	select {
	case heavyPlanSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

// logFailure 写入专用日志表，按错误类型分类
func (a *app) logFailure(uid int64, source, msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	cat := store.ClassifyLog(msg)
	_ = a.db.AddSystemLog(uid, cat, "error", source, msg, msg, "")
}

// recordDecisionEvidence 把一轮决策（含被拒）写入决策留痕；任何失败都不影响交易主链。
// 该留痕同时供日复盘、执行质量与管理端统计读取，不再包含前向评估。
func (a *app) recordDecisionEvidence(uid, runID int64, traceID, mode, source, strategy, regime string,
	decisions, passed []model.Decision, rejects []risk.Rejection) {
	if a.db == nil || len(decisions) == 0 {
		return
	}
	status := make(map[string][2]string, len(decisions))
	for _, d := range passed {
		status[d.Code+"|"+d.Action] = [2]string{"passed", ""}
	}
	for _, r := range rejects {
		k := r.Code + "|" + r.Action
		if _, ok := status[k]; ok {
			continue
		}
		status[k] = [2]string{"rejected", r.Reason}
	}
	for _, d := range decisions {
		k := d.Code + "|" + d.Action
		if _, ok := status[k]; ok {
			continue
		}
		if mode == "advise" {
			status[k] = [2]string{"recorded", "建议模式，不自动成交"}
		} else if source == "preopen" {
			status[k] = [2]string{"planned", "盘前计划，待开盘由授权与风控复核"}
		} else {
			status[k] = [2]string{"rejected", "未通过组合约束或委托校验"}
		}
	}
	if _, err := a.db.RecordDecisions(uid, runID, traceID, mode, source, strategy, regime, decisions, status); err != nil {
		log.Printf("[留痕] 用户%d 决策写入失败: %v", uid, err)
	}
}

// recordCandidateEvidence 把本轮候选评分前 30 名写入决策留痕，供日复盘/管理端统计候选数量。
func (a *app) recordCandidateEvidence(uid int64, mode, source, strategy, regime string, cands []strategy.Candidate) {
	if a.db == nil {
		return
	}
	const topN = 30
	day := time.Now().In(chinaTZ).Format("2006-01-02")
	recs := make([]store.DecisionRecord, 0, topN)
	for i, c := range cands {
		if i >= topN || c.Code == "" || c.Price <= 0 {
			continue
		}
		recs = append(recs, store.DecisionRecord{
			UserID: uid, Mode: mode, Source: source + "-cand", Strategy: strategy, Regime: regime,
			TradeDate: day, Code: c.Code, Name: c.Name, Action: "watch", Price: c.Price, Score: c.Score,
			Signals: []string{c.Setup, c.Line}, Reason: c.Reason, GateStatus: "candidate",
			GateReason: fmt.Sprintf("评分候选，未进入可执行集合（EV2=%.2f%% RR2=%.2f）", c.EV2*100, c.RR2),
		})
	}
	if len(recs) == 0 {
		return
	}
	if _, err := a.db.RecordDecisionRecords(recs); err != nil {
		log.Printf("[留痕] 用户%d 候选写入失败: %v", uid, err)
	}
}

// saveAdvice 把 AI 建议落库（advise 模式），使用新生命周期服务。
func (a *app) saveAdvice(decisions []model.Decision, source string) {
	a.saveAdviceFor(a.uid, a.acct, decisions, source)
}

// saveAdviceFor 按用户落库建议，供后台建议循环复用，不依赖当前请求的用户上下文。
func (a *app) saveAdviceFor(uid int64, acct *model.Account, decisions []model.Decision, source string) {
	ttl := time.Duration(a.config().Advice.TTLMinutes) * time.Minute
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	maxPending := a.config().Advice.MaxPending
	if maxPending <= 0 {
		maxPending = 20
	}
	quotes, _ := a.mgr.Gateway().GetQuotes(a.effectivePool())
	_, err := a.adviceSvc.SaveDecisions(uid, decisions, acct, quotes, source,
		ttl, maxPending)
	if err != nil {
		a.logFailure(uid, "AI建议", err.Error())
	}
}

// handleMe 当前玩家档案
func (a *app) handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		u, err := a.db.GetUserByID(a.uid)
		if err != nil || u == nil {
			writeJSON(w, map[string]any{"error": "用户不存在"})
			return
		}
		var req struct {
			Nickname        *string `json:"nickname"`
			Avatar          *string `json:"avatar"`
			RiskLevel       *string `json:"risk_level"`
			CurrentPassword string  `json:"current_password"`
			Password        string  `json:"password"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, map[string]any{"error": "参数错误"})
			return
		}

		// 先完成全部校验，避免“资料已保存但密码校验失败”的部分更新。
		hasProfile := req.Nickname != nil || req.Avatar != nil || req.RiskLevel != nil
		nick, avatar, risk := u.Nickname, u.Avatar, u.RiskLevel
		if req.Nickname != nil {
			nick, err = normalizeNickname(*req.Nickname, u.Username)
			if err != nil {
				writeJSON(w, map[string]any{"error": err.Error()})
				return
			}
		}
		if req.Avatar != nil {
			if !validAvatar(*req.Avatar, u.Role == "admin") {
				writeJSON(w, map[string]any{"error": "头像无效"})
				return
			}
			avatar = *req.Avatar
		}
		if req.RiskLevel != nil {
			if !validRiskLevel(*req.RiskLevel) {
				writeJSON(w, map[string]any{"error": "风险模式无效"})
				return
			}
			risk = *req.RiskLevel
		}
		if req.Password != "" {
			if err := validatePassword(req.Password); err != nil {
				writeJSON(w, map[string]any{"error": err.Error()})
				return
			}
			if req.CurrentPassword == "" {
				writeJSON(w, map[string]any{"error": "请输入当前密码"})
				return
			}
			if !auth.VerifyPassword(req.CurrentPassword, u.PasswordHash, u.Salt) {
				writeJSON(w, map[string]any{"error": "当前密码错误"})
				return
			}
		}

		canceledOrders := 0
		if hasProfile {
			if err := a.db.UpdateUserProfile(u.ID, nick, avatar, risk); err != nil {
				writeJSON(w, map[string]any{"error": "保存失败: " + err.Error()})
				return
			}
			if switchingToStable(u.RiskLevel, risk) {
				canceledOrders, _ = a.cancelPendingBuyOrders(u.ID)
			}
			// 风险模式会改变策略风险预算、选股过滤与风控画像，必须重建该用户引擎，不能等下次进程重启。
			a.mgr.Reload(u.ID)
		}
		if req.Password != "" {
			hash, salt := auth.HashPassword(req.Password)
			// 改密与令牌版本递增放在同一事务中，防止旧令牌在异常时继续可用。
			if err := a.db.UpdateUserPasswordAndBumpTokenVersion(u.ID, hash, salt); err != nil {
				writeJSON(w, map[string]any{"error": "密码修改失败: " + err.Error()})
				return
			}
			a.tokens.RevokeUser(u.ID)
			setAuthCookie(w, r, playerCookie, a.tokens.Issue(u.ID), a.config().Auth.TokenTTLHours)
		}
		writeJSON(w, map[string]any{"ok": true, "canceled_orders": canceledOrders})
		return
	}
	u, err := a.db.GetUserByID(a.uid)
	if err != nil {
		writeJSON(w, map[string]any{"error": "用户不存在"})
		return
	}
	ul := a.db.LoadUserLLMForSelection(a.uid)
	g := a.config().EffectiveGame()
	var mandate any
	if m, err := a.autopilot.Mandate(a.uid); err == nil && m != nil {
		mandate = m
	}
	var autoStatus any
	if rt, err := a.autopilot.Runtime(a.uid); err == nil {
		autoStatus = rt
	}
	writeJSON(w, map[string]any{
		"user":      u,
		"mode":      ul.Mode,
		"mandate":   mandate,
		"autopilot": autoStatus,
		"advice": map[string]any{
			"enabled": a.config().Advice.Enabled, "ttl_minutes": a.config().Advice.TTLMinutes,
			"max_pending": a.config().Advice.MaxPending, "preopen_enabled": a.config().Advice.PreopenEnabled,
		},
		"llm": a.userLLMPayload(ul),
		"game": map[string]any{
			"max_capital": g.MaxCapital, "min_deposit": g.MinDeposit,
			"min_positions": g.MinPositions, "max_positions": g.MaxPositions,
			"max_single_weight": g.MaxSingleWeight, "max_users": g.MaxUsers,
			"settle_time": a.config().EffectiveRank().SettleTime, "top_n": a.config().EffectiveRank().TopN,
		},
		"account": a.acct,
		"version": appVersion,
	})
}

// handleMeLLM 玩家自接大模型配置
func (a *app) handleMeLLM(w http.ResponseWriter, r *http.Request) {
	ul := a.db.LoadUserLLMForSelection(a.uid)
	if r.Method == "GET" {
		writeJSON(w, a.userLLMPayload(ul))
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.config().LLM.AllowUserOverride {
		writeJSON(w, map[string]any{"error": "管理员未开放自接模型"})
		return
	}
	var req struct {
		Enabled     bool    `json:"enabled"`
		Provider    string  `json:"provider"`
		BaseURL     string  `json:"base_url"`
		APIKey      string  `json:"api_key"`
		ModelDeep   string  `json:"model_deep"`
		DailyBudget float64 `json:"daily_budget"`
		WebSearch   bool    `json:"web_search"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	req.Provider = strings.TrimSpace(req.Provider)
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	req.APIKey = strings.TrimSpace(req.APIKey)
	req.ModelDeep = strings.TrimSpace(req.ModelDeep)
	if req.DailyBudget < 0 {
		writeJSON(w, map[string]any{"error": "每日预算不能为负数"})
		return
	}
	effectiveKey := ul.APIKey
	if req.APIKey != "" && !strings.HasPrefix(req.APIKey, "****") {
		effectiveKey = req.APIKey
	}
	if err := validatePersonalLLMModel(req.Provider, req.BaseURL, effectiveKey, req.ModelDeep, req.DailyBudget, req.Enabled); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	ul.Enabled = req.Enabled
	ul.Provider = req.Provider
	ul.BaseURL = strings.TrimRight(req.BaseURL, "/")
	if effectiveKey != ul.APIKey {
		ul.APIKey = effectiveKey
	}
	if !req.Enabled && req.BaseURL == "" && req.ModelDeep == "" && req.APIKey == "" {
		ul.APIKey = "" // 显式清空未启用配置
		ul.Provider = ""
	}
	ul.ModelDeep = req.ModelDeep
	ul.DailyBudget = req.DailyBudget
	ul.WebSearch = req.WebSearch
	ul.HasKey = strings.TrimSpace(ul.APIKey) != ""
	// 保存可用自接模型即切到“我的模型”；关闭自接模型且原选择为 self 时回到平台默认。
	if ul.Enabled {
		ul.SelectedModelID = config.LLMSelectionSelf
	} else if strings.TrimSpace(ul.SelectedModelID) == config.LLMSelectionSelf {
		ul.SelectedModelID = ""
	}
	if err := a.db.SaveUserLLM(ul); err != nil {
		writeJSON(w, map[string]any{"error": "保存失败: " + err.Error()})
		return
	}
	a.mgr.Reload(a.uid)
	writeJSON(w, map[string]any{
		"ok": true, "msg": "模型配置已保存并生效", "has_key": ul.APIKey != "",
		"selected_model_id": ul.SelectedModelID, "llm": a.userLLMPayload(ul),
	})
}

// handleMeLLMSelect 玩家选择平台模型 / 平台默认 / 我的模型。
// 仅保存用户选择偏好（不包含任何模型配置或凭据），随后热重载该用户引擎。
func (a *app) handleMeLLMSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ModelID string `json:"model_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	modelID := strings.TrimSpace(req.ModelID)
	cfg := a.config()
	ul := a.db.LoadUserLLMForSelection(a.uid)
	switch {
	case modelID == "":
		if _, ok := cfg.LLM.DefaultPlatformModel(); !ok {
			writeJSON(w, map[string]any{"error": "平台未配置可用默认模型，请选择已开放的平台模型或「我的模型」"})
			return
		}
	case model.IsUserPersonalLLMSelection(modelID):
		if !cfg.LLM.AllowUserOverride {
			writeJSON(w, map[string]any{"error": "管理员未开放自接模型"})
			return
		}
		if id, ok := model.UserPersonalLLMID(modelID); ok {
			m, found := a.db.GetUserPersonalLLM(a.uid, id)
			if !found || !loop.PersonalModelReady(cfg.LLM.AllowUserOverride, m) {
				writeJSON(w, map[string]any{"error": "所选「我的模型」不可用或未启用"})
				return
			}
		} else if !loop.LegacyUserModelReady(cfg.LLM.AllowUserOverride, ul) {
			writeJSON(w, map[string]any{"error": "请先添加并保存一个可用的「我的模型」"})
			return
		}
	default:
		found := false
		for _, m := range cfg.LLM.SelectablePlatformModels() {
			if m.ID == modelID {
				found = true
				break
			}
		}
		if !found {
			writeJSON(w, map[string]any{"error": "所选平台模型不可用或未向玩家开放"})
			return
		}
	}
	if err := a.db.SetUserLLMSelection(a.uid, modelID); err != nil {
		writeJSON(w, map[string]any{"error": "保存模型选择失败: " + err.Error()})
		return
	}
	ul = a.db.LoadUserLLMForSelection(a.uid)
	a.mgr.Reload(a.uid)
	writeJSON(w, map[string]any{
		"ok": true, "msg": "模型选择已保存并生效",
		"selected_model_id": modelID, "llm": a.userLLMPayload(ul),
	})
}

// handleMeLLMPersonal 管理会员自己的多个模型：GET 列表 / POST 新增或更新 / DELETE 删除。
// 所有模型参数仅由会员在本页显式输入，API Key 加密保存；不预置任何默认模型。
func (a *app) handleMeLLMPersonal(w http.ResponseWriter, r *http.Request) {
	if !a.config().LLM.AllowUserOverride {
		writeJSON(w, map[string]any{"error": "管理员未开放自接模型"})
		return
	}
	writeCurrent := func() {
		ul := a.db.LoadUserLLMForSelection(a.uid)
		writeJSON(w, map[string]any{"ok": true, "llm": a.userLLMPayload(ul)})
	}
	switch r.Method {
	case http.MethodGet:
		writeCurrent()
	case http.MethodDelete:
		id, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("id")), 10, 64)
		if id <= 0 {
			writeJSON(w, map[string]any{"error": "无效的模型 id"})
			return
		}
		if err := a.db.DeleteUserPersonalLLM(a.uid, id); err != nil {
			writeJSON(w, map[string]any{"error": "删除失败: " + err.Error()})
			return
		}
		a.mgr.Reload(a.uid)
		writeCurrent()
	case http.MethodPost:
		var req struct {
			ID              int64   `json:"id"`
			Name            string  `json:"name"`
			Provider        string  `json:"provider"`
			BaseURL         string  `json:"base_url"`
			APIKey          string  `json:"api_key"`
			ModelDeep       string  `json:"model_deep"`
			DailyBudget     float64 `json:"daily_budget"`
			WebSearch       bool    `json:"web_search"`
			Enabled         bool    `json:"enabled"`
			MakeActive      bool    `json:"make_active"`
			ReasoningEffort string  `json:"reasoning_effort"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, map[string]any{"error": "参数错误"})
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		req.Provider = strings.TrimSpace(req.Provider)
		req.BaseURL = strings.TrimSpace(req.BaseURL)
		req.APIKey = strings.TrimSpace(req.APIKey)
		req.ModelDeep = strings.TrimSpace(req.ModelDeep)
		req.ReasoningEffort = strings.ToLower(strings.TrimSpace(req.ReasoningEffort))
		if err := validatePersonalLLMInferenceParams(req.Provider, req.ModelDeep, req.ReasoningEffort); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if req.Name == "" {
			req.Name = req.ModelDeep
		}
		if req.Name == "" {
			writeJSON(w, map[string]any{"error": "请填写模型名称或展示名称"})
			return
		}
		if req.DailyBudget < 0 {
			writeJSON(w, map[string]any{"error": "每日预算不能为负数"})
			return
		}
		if req.ID == 0 && len(a.db.ListUserPersonalLLMs(a.uid)) >= 20 {
			writeJSON(w, map[string]any{"error": "最多保存 20 个自建模型"})
			return
		}
		var old model.UserPersonalLLM
		if req.ID > 0 {
			var found bool
			old, found = a.db.GetUserPersonalLLM(a.uid, req.ID)
			if !found {
				writeJSON(w, map[string]any{"error": "模型不存在或无权操作"})
				return
			}
		}
		effectiveKey := old.APIKey
		if req.APIKey != "" && !strings.HasPrefix(req.APIKey, "****") {
			effectiveKey = req.APIKey
		}
		if err := validatePersonalLLMModel(req.Provider, req.BaseURL, effectiveKey, req.ModelDeep, req.DailyBudget, req.Enabled); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if req.Enabled && req.MakeActive == false && req.ID == 0 {
			// 新建可用模型默认切到它；用户仍可在上方下拉重新选择其他模型。
			req.MakeActive = true
		}
		id, err := a.db.SaveUserPersonalLLM(a.uid, model.UserPersonalLLM{
			ID: req.ID, Name: req.Name, Provider: req.Provider, BaseURL: strings.TrimRight(req.BaseURL, "/"),
			APIKey: effectiveKey, ModelDeep: req.ModelDeep, DailyBudget: req.DailyBudget,
			WebSearch: req.WebSearch, Enabled: req.Enabled,
			ReasoningEffort: req.ReasoningEffort,
		})
		if err != nil {
			writeJSON(w, map[string]any{"error": "保存失败: " + err.Error()})
			return
		}
		if req.MakeActive {
			if err := a.db.SetUserLLMSelection(a.uid, model.UserPersonalLLMSelection(id)); err != nil {
				writeJSON(w, map[string]any{"error": "保存模型选择失败: " + err.Error()})
				return
			}
		}
		a.mgr.Reload(a.uid)
		writeJSON(w, map[string]any{"ok": true, "id": id, "llm": a.userLLMPayload(a.db.LoadUserLLMForSelection(a.uid))})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleMeMode 切换决策模式；切入 AI 自主必须二次确认且已有授权。
func (a *app) handleMeMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Mode    string `json:"mode"`
		Confirm bool   `json:"confirm"`
		Reason  string `json:"reason"`
	}
	decodeJSON(r, &req)
	if !mode.Valid(req.Mode) {
		writeJSON(w, map[string]any{"error": "无效模式", "code": "invalid_mode"})
		return
	}
	if req.Mode == mode.Auto && !req.Confirm {
		writeJSON(w, map[string]any{"error": "切换 AI 自主需要确认授权范围", "code": "need_confirm"})
		return
	}
	if req.Mode == mode.Auto {
		m, err := a.autopilot.Mandate(a.uid)
		if err != nil || m == nil {
			writeJSON(w, map[string]any{"error": "请先设置 AI 自主授权", "code": "need_mandate"})
			return
		}
		// 允许进入未启用的自动页查看状态；真正的自动下单仍由 Runtime=armed 守卫。
	}
	old := a.db.LoadUserLLM(a.uid).Mode
	if err := a.db.SetUserMode(a.uid, req.Mode); err != nil {
		writeJSON(w, map[string]any{"error": "切换失败: " + err.Error()})
		return
	}
	a.l.SetMode(req.Mode)
	if old == mode.Auto && req.Mode != mode.Auto {
		_ = a.autopilot.Takeover(a.uid)
	}
	_ = a.db.AppendModeEvent(&model.ModeEvent{
		UserID: a.uid, FromMode: old, ToMode: req.Mode,
		Reason: strings.TrimSpace(req.Reason), CreatedAt: time.Now(),
	})
	writeJSON(w, map[string]any{"ok": true, "mode": req.Mode, "mode_name": mode.Name(req.Mode)})
}

// handleRank 投资达人榜
func (a *app) handleRank(w http.ResponseWriter, r *http.Request) {
	payload, _ := a.rankPayload(r.URL.Query().Get("date"))
	writeJSON(w, payload)
}

// handleTrace AI 决策流水
func (a *app) handleTrace(w http.ResponseWriter, r *http.Request) {
	payload, _ := a.tracePayload()
	writeJSON(w, payload)
}

// handleLogs 专用运行日志：分类查询与统计
func (a *app) handleLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	me, _ := a.db.GetUserByID(a.uid)
	all := q.Get("scope") == "all" && me != nil && me.Role == "admin"
	category := strings.TrimSpace(q.Get("category"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	logs := a.db.ListSystemLogs(a.uid, all, category, limit)
	stats := a.db.SystemLogStats(a.uid, all)
	total := 0
	for _, n := range stats {
		total += n
	}
	cats := []map[string]any{}
	for _, c := range []string{"llm_auth", "llm_session", "llm_rate", "llm_network", "llm_format", "llm_other", "data", "trade", "system"} {
		cats = append(cats, map[string]any{"key": c, "label": store.LogCategoryLabel(c), "count": stats[c]})
	}
	writeJSON(w, map[string]any{"logs": logs, "stats": stats, "total": total, "categories": cats, "scope": map[string]bool{"all": all}})
}

// handleGameInfo 游戏化常量（前端渲染用）
func (a *app) handleGameInfo(w http.ResponseWriter, r *http.Request) {
	g := a.config().EffectiveGame()
	writeJSON(w, map[string]any{
		"max_capital": g.MaxCapital, "min_deposit": g.MinDeposit,
		"min_positions": g.MinPositions, "max_positions": g.MaxPositions,
		"max_single_weight": g.MaxSingleWeight, "settle_time": a.config().EffectiveRank().SettleTime,
		"top_n": a.config().EffectiveRank().TopN, "version": appVersion,
	})
}

// activeAdminCount 返回当前启用状态的管理员数量，用于最后管理员保护。
func (a *app) activeAdminCount() int {
	n := 0
	for _, u := range a.db.ListUsers() {
		if u.Role == "admin" && u.Status == "active" {
			n++
		}
	}
	return n
}

// adminUserView 管理端会员列表字段。
func (a *app) adminUserView(u model.User) map[string]any {
	cash, equity, pos := a.db.AccountSnapshot(u.ID)
	llm := a.db.LoadUserLLM(u.ID)
	return map[string]any{
		"id": u.ID, "username": u.Username, "nickname": u.Nickname, "avatar": u.Avatar,
		"role": u.Role, "status": u.Status, "risk_level": u.RiskLevel,
		"created_at": u.CreatedAt, "last_login_at": u.LastLoginAt,
		"cash": cash, "equity": equity, "positions": pos,
		"mode": llm.Mode, "llm_enabled": llm.Enabled, "llm_has_key": llm.HasKey,
		"llm_budget": llm.DailyBudget,
	}
}

// handleAdminUserDetail 管理端会员详情：资料、资产、持仓和最近交易。
func (a *app) handleAdminUserDetail(w http.ResponseWriter, r *http.Request, id int64) {
	target, err := a.db.GetUserByID(id)
	if err != nil || target == nil {
		writeJSON(w, map[string]any{"error": "用户不存在"})
		return
	}
	if target.Role == "admin" {
		writeJSON(w, map[string]any{"error": "管理员账号不在会员管理中维护"})
		return
	}
	acct, err := a.db.User(id).LoadAccount()
	if err != nil {
		writeJSON(w, map[string]any{"error": "读取账户失败: " + err.Error()})
		return
	}
	llm := a.db.LoadUserLLM(id)
	writeJSON(w, map[string]any{
		"user": a.adminUserView(*target),
		"account": map[string]any{
			"cash": acct.Cash, "total_assets": acct.TotalAssets(), "total_cost": acct.TotalCost,
			"invested_capital": acct.InvestedCapital, "initial_capital": acct.InitialCapital,
			"positions": len(acct.Positions),
		},
		"positions":     acct.Positions,
		"recent_trades": a.db.RecentTrades(id, 12),
		"llm": map[string]any{
			"mode": llm.Mode, "enabled": llm.Enabled, "has_key": llm.HasKey,
			"daily_budget": llm.DailyBudget, "provider": llm.Provider,
			"selected_model_id": llm.SelectedModelID,
		},
		"deletion": a.db.UserDeletionInfo(id),
	})
}

// handleAdminUsers 管理端：会员列表与状态管理
func (a *app) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	me, _ := a.db.GetUserByID(a.uid)
	if me == nil || me.Role != "admin" {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "仅管理员可访问", "code": 403})
		return
	}
	if r.Method == "GET" {
		if raw := strings.TrimSpace(r.URL.Query().Get("id")); raw != "" {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				writeJSON(w, map[string]any{"error": "用户 ID 无效"})
				return
			}
			a.handleAdminUserDetail(w, r, id)
			return
		}
		var users []model.User
		switch r.URL.Query().Get("scope") {
		case "all":
			users = a.db.ListMembersAll()
		case "deleted":
			users = a.db.ListDeletedMembers()
		default:
			users = a.db.ListMembers()
		}
		out := make([]map[string]any, 0, len(users))
		for _, u := range users {
			out = append(out, a.adminUserView(u))
		}
		writeJSON(w, map[string]any{"users": out})
		return
	}
	var req struct {
		Action          string `json:"action"` // update / disable / enable / role / reset / password / delete / restore
		UserID          int64  `json:"user_id"`
		Username        string `json:"username"`
		Nickname        string `json:"nickname"`
		Avatar          string `json:"avatar"`
		RiskLevel       string `json:"risk_level"`
		Role            string `json:"role"`
		Pass            string `json:"password"`
		Mode            string `json:"mode"`
		ConfirmUsername string `json:"confirm_username"`
		Reason          string `json:"reason"`
		AdminPassword   string `json:"admin_password"`
	}
	// 管理变更串行化，避免两个并发降级/禁用绕过最后管理员检查。
	a.adminMu.Lock()
	defer a.adminMu.Unlock()
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	target, err := a.db.GetUserByID(req.UserID)
	if err != nil || target == nil {
		writeJSON(w, map[string]any{"error": "用户不存在"})
		return
	}
	// 三级权限：运营管理员（ops）可执行冻结/解冻/切换AI模式；其余会员管理动作仅超级管理员（super）可执行。
	if a.adminLevel == store.AdminLevelOps && req.Action != "freeze" && req.Action != "unfreeze" && req.Action != "set_mode" {
		w.WriteHeader(http.StatusForbidden)
		writeJSON(w, map[string]any{"error": "该会员管理操作仅超级管理员（super）可执行", "code": 403})
		return
	}
	var opResult any
	canceledOrders := 0
	auditTarget := req.UserID
	auditDetail := fmt.Sprintf("%s 用户#%d", req.Action, req.UserID)
	auditPartial := func(detail string) {
		a.auditV46(r, req.UserID, "会员管理", "user", "warn", "partial", "", "", detail)
	}
	switch req.Action {
	case "update":
		if target.Role == "admin" {
			writeJSON(w, map[string]any{"error": "管理员账号不在会员管理中编辑"})
			return
		}
		username, err := validateUsername(req.Username)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		nickname, err := normalizeNickname(req.Nickname, username)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if !validAvatar(req.Avatar, false) {
			writeJSON(w, map[string]any{"error": "头像无效"})
			return
		}
		if !validRiskLevel(req.RiskLevel) {
			writeJSON(w, map[string]any{"error": "风险模式无效"})
			return
		}
		usernameChanged := username != target.Username
		if err := a.db.UpdateUserAccount(req.UserID, username, nickname, req.Avatar, req.RiskLevel); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if usernameChanged {
			if err := a.db.BumpTokenVersion(req.UserID); err != nil {
				auditPartial(fmt.Sprintf("用户资料已更新但令牌版本提升失败: %v", err))
				writeJSON(w, map[string]any{"error": "提升令牌版本失败: " + err.Error()})
				return
			}
			a.tokens.RevokeUser(req.UserID)
			a.adminTokens.RevokeUser(req.UserID)
		}
		// 管理员把用户切到稳重模式时，同样撤销此前挂出的未成交买单。
		if switchingToStable(target.RiskLevel, req.RiskLevel) {
			canceledOrders, _ = a.cancelPendingBuyOrders(req.UserID)
		}
		// 管理员改风险档后立即重建该用户引擎，策略参数不用等重启。
		a.mgr.Reload(req.UserID)
	case "disable", "enable":
		if target.ID == a.uid {
			writeJSON(w, map[string]any{"error": "不能禁用自己"})
			return
		}
		if req.Action == "disable" && target.Role == "admin" && a.activeAdminCount() <= 1 {
			writeJSON(w, map[string]any{"error": "至少保留一名启用状态的管理员"})
			return
		}
		status := "active"
		if req.Action == "disable" {
			status = "disabled"
		}
		if err := a.db.SetUserStatus(req.UserID, status); err != nil {
			writeJSON(w, map[string]any{"error": "更新状态失败: " + err.Error()})
			return
		}
		if status == "disabled" {
			a.stopUserAutomation(req.UserID, "账号被管理员禁用")
			if err := a.db.BumpTokenVersion(req.UserID); err != nil {
				auditPartial(fmt.Sprintf("用户状态已更新为 disabled 但令牌版本提升失败: %v", err))
				writeJSON(w, map[string]any{"error": "提升令牌版本失败: " + err.Error()})
				return
			}
			a.tokens.RevokeUser(req.UserID)
			a.adminTokens.RevokeUser(req.UserID)
		}
	case "role":
		if req.Role != "admin" && req.Role != "member" {
			writeJSON(w, map[string]any{"error": "无效角色"})
			return
		}
		if target.Role == "admin" && req.Role == "member" && a.activeAdminCount() <= 1 {
			writeJSON(w, map[string]any{"error": "至少保留一名启用状态的管理员"})
			return
		}
		if err := a.db.SetUserRole(req.UserID, req.Role); err != nil {
			writeJSON(w, map[string]any{"error": "更新角色失败: " + err.Error()})
			return
		}
		if err := a.db.BumpTokenVersion(req.UserID); err != nil {
			auditPartial(fmt.Sprintf("用户角色已更新为 %s 但令牌版本提升失败: %v", req.Role, err))
			writeJSON(w, map[string]any{"error": "提升令牌版本失败: " + err.Error()})
			return
		}
		a.tokens.RevokeUser(req.UserID)
		a.adminTokens.RevokeUser(req.UserID)
	case "password":
		if err := validatePassword(req.Pass); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		hash, salt := auth.HashPassword(req.Pass)
		if err := a.db.UpdateUserPasswordAndBumpTokenVersion(req.UserID, hash, salt); err != nil {
			writeJSON(w, map[string]any{"error": "修改密码失败: " + err.Error()})
			return
		}
		a.tokens.RevokeUser(req.UserID)
		a.adminTokens.RevokeUser(req.UserID)
	case "reset":
		a.stopUserAutomation(req.UserID, "账户被管理员重置")
		if err := a.db.User(req.UserID).Reset(); err != nil {
			writeJSON(w, map[string]any{"error": "重置失败: " + err.Error()})
			return
		}
		if err := a.db.BumpTokenVersion(req.UserID); err != nil {
			auditPartial(fmt.Sprintf("用户业务数据已重置但令牌版本提升失败: %v", err))
			writeJSON(w, map[string]any{"error": "提升令牌版本失败: " + err.Error()})
			return
		}
		a.tokens.RevokeUser(req.UserID)
		a.adminTokens.RevokeUser(req.UserID)
		a.mgr.Reload(req.UserID)
	case "delete", "purge":
		mode := strings.TrimSpace(req.Mode)
		if req.Action == "purge" {
			mode = "purge"
		}
		if mode == "" {
			mode = "soft"
		}
		if mode != "soft" && mode != "purge" {
			writeJSON(w, map[string]any{"error": "删除模式无效"})
			return
		}
		if target.ID == a.uid {
			writeJSON(w, map[string]any{"error": "不能删除当前登录账号"})
			return
		}
		if target.Role == "admin" {
			writeJSON(w, map[string]any{"error": "管理员账号不能在此删除"})
			return
		}
		if strings.TrimSpace(req.ConfirmUsername) != target.Username {
			writeJSON(w, map[string]any{"error": "请输入完整用户名以确认"})
			return
		}
		if mode == "purge" {
			if target.Status != "deleted" {
				writeJSON(w, map[string]any{"error": "彻底清除前请先注销该会员"})
				return
			}
			if !auth.VerifyPassword(req.Pass, me.PasswordHash, me.Salt) {
				writeJSON(w, map[string]any{"error": "管理员密码错误"})
				return
			}
		} else if target.Status == "deleted" {
			writeJSON(w, map[string]any{"error": "用户已注销"})
			return
		}
		a.stopUserAutomation(req.UserID, "账号被管理员删除")
		result, err := a.db.PurgeUser(req.UserID, a.uid, me.Username, req.Reason)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.tokens.RevokeUser(req.UserID)
		a.adminTokens.RevokeUser(req.UserID)
		opResult = result
		// 账号及关联数据已全部清除；管理员操作审计不保留目标账号标识，避免产生新的残留。
		auditTarget = 0
		auditDetail = "注销并彻底清除会员账号及全部关联数据"
		if mode == "purge" {
			auditDetail = "彻底清除会员账号及全部关联数据"
		}
	case "restore":
		if target.Role == "admin" {
			writeJSON(w, map[string]any{"error": "管理员账号不能恢复为会员"})
			return
		}
		result, err := a.db.RestoreUser(req.UserID, a.uid, me.Username)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.tokens.RevokeUser(req.UserID)
		a.adminTokens.RevokeUser(req.UserID)
		a.mgr.Reload(req.UserID)
		opResult = result
		auditDetail = fmt.Sprintf("恢复会员 用户#%d", req.UserID)
	case "freeze", "unfreeze":
		if target.Role == "admin" {
			writeJSON(w, map[string]any{"error": "管理员账号不支持冻结交易"})
			return
		}
		if target.Status == "deleted" {
			writeJSON(w, map[string]any{"error": "已注销账号不可冻结/解冻"})
			return
		}
		if req.Action == "freeze" {
			// 冻结交易：可登录查看，但禁止一切下单/自动交易；自动交易停止并撤销全部未成交订单。
			a.stopUserAutomation(req.UserID, "账号被管理员冻结交易")
			n, errs := a.cancelAllPendingOrders(req.UserID, "管理员冻结交易，撤销未成交订单")
			canceledOrders = n
			if len(errs) > 0 {
				auditPartial(fmt.Sprintf("冻结交易时部分撤单失败: %s", strings.Join(errs, "; ")))
			}
			if err := a.db.SetUserStatus(req.UserID, "frozen"); err != nil {
				writeJSON(w, map[string]any{"error": "更新状态失败: " + err.Error()})
				return
			}
			auditDetail = fmt.Sprintf("冻结交易 用户#%d，撤销未成交订单 %d 笔", req.UserID, n)
		} else {
			if target.Status != "frozen" {
				writeJSON(w, map[string]any{"error": "该会员当前不是冻结状态"})
				return
			}
			if err := a.db.SetUserStatus(req.UserID, "active"); err != nil {
				writeJSON(w, map[string]any{"error": "更新状态失败: " + err.Error()})
				return
			}
			auditDetail = fmt.Sprintf("解冻交易 用户#%d", req.UserID)
		}
	case "set_mode":
		if target.Role != "member" {
			writeJSON(w, map[string]any{"error": "仅支持切换会员账号的 AI 模式"})
			return
		}
		if target.Status == "deleted" {
			writeJSON(w, map[string]any{"error": "已注销账号不可切换 AI 模式"})
			return
		}
		newMode := strings.TrimSpace(req.Mode)
		if newMode != mode.Auto && newMode != mode.Advise {
			writeJSON(w, map[string]any{"error": "AI 模式无效（auto/advise）"})
			return
		}
		oldMode := a.db.LoadUserLLM(req.UserID).Mode
		if oldMode == "" {
			oldMode = mode.Advise
		}
		if oldMode == newMode {
			writeJSON(w, map[string]any{"ok": true, "mode": newMode, "unchanged": true})
			return
		}
		if newMode == mode.Auto {
			if a.autopilot == nil {
				writeJSON(w, map[string]any{"error": "自动交易控制器未初始化"})
				return
			}
			if m, err := a.autopilot.Mandate(req.UserID); err != nil || m == nil {
				writeJSON(w, map[string]any{"error": "该会员尚未设置 AI 自主授权（Mandate），请先由会员本人完成授权设置后再切换为自动模式"})
				return
			}
		}
		if err := a.db.SetUserMode(req.UserID, newMode); err != nil {
			writeJSON(w, map[string]any{"error": "切换失败: " + err.Error()})
			return
		}
		a.mgr.For(req.UserID).SetMode(newMode)
		if oldMode == mode.Auto && newMode != mode.Auto && a.autopilot != nil {
			_ = a.autopilot.Takeover(req.UserID)
		}
		_ = a.db.AppendModeEvent(&model.ModeEvent{
			UserID: req.UserID, FromMode: oldMode, ToMode: newMode,
			Reason: "管理员切换AI模式：" + strings.TrimSpace(req.Reason), CreatedAt: time.Now(),
		})
		auditDetail = fmt.Sprintf("切换AI模式 用户#%d %s → %s", req.UserID, oldMode, newMode)
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
		return
	}
	a.auditV46(r, auditTarget, "会员管理", "user", "warn", "ok", "", "", auditDetail)
	resp := map[string]any{"ok": true}
	if opResult != nil {
		resp["result"] = opResult
	}
	if canceledOrders > 0 {
		resp["canceled_orders"] = canceledOrders
	}
	writeJSON(w, resp)
}

// rankSettleLoop 每日收盘后结算排行榜
func (a *app) rankSettleLoop(ctx context.Context) {
	for {
		now := time.Now()
		hh, mm := 15, 5
		if s := a.config().EffectiveRank().SettleTime; s != "" {
			parts := strings.Split(s, ":")
			if len(parts) == 2 {
				hh, _ = strconv.Atoi(parts[0])
				mm, _ = strconv.Atoi(parts[1])
			}
		}
		next := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
			date := time.Now().Format("2006-01-02")
			a.settleMu.Lock()
			rows, err := a.arena.Settle(date)
			a.settleMu.Unlock()
			if err != nil {
				log.Printf("[排行榜] 结算失败: %v", err)
			} else {
				a.refreshArenaAccounts(rows)
				a.syncAutoRuntimeClose(date)
				log.Printf("[排行榜] %s 结算完成，上榜 %d 人", date, len(rows))
			}
		}
	}
}

// syncAutoRuntimeClose 收盘结算后把自动交易的当日盈亏同步为账本口径，避免停留在盘中最后一轮。
func (a *app) syncAutoRuntimeClose(date string) {
	if a.autopilot == nil {
		return
	}
	for _, u := range a.db.ListMembers() {
		if u.Status != "active" || u.Role == "admin" {
			continue
		}
		var dayPnl float64
		found := false
		if d, ok := a.db.User(u.ID).LedgerByDate(date); ok {
			dayPnl = d.DayProfit
			found = true
		}
		if !found {
			continue
		}
		rt, err := a.autopilot.Runtime(u.ID)
		if err != nil || rt == nil || rt.Day != date || rt.DayStartEquity <= 0 {
			continue
		}
		_, _ = a.autopilot.UpdateRuntime(u.ID, func(r *model.AutoRuntime) {
			r.DayPnl = dayPnl
		})
	}
}

// autoExecuteLoop 自动调度：启动即跑首轮，之后每分钟检查一次；非交易时段做盘前分析，盘中按用户间隔执行。
func (a *app) autoExecuteLoop(ctx context.Context) {
	a.autoTick(ctx)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		a.autoTick(ctx)
	}
}

// autoFastExitLoop 盘中快速退出调度：默认每 45 秒检查一次止损/趋势破位/时间止损，
// 不调用 LLM，也不会被 Preview 的长时间模型调用阻塞。
func (a *app) autoFastExitLoop(ctx context.Context) {
	iv := a.config().AI.FastExitSeconds
	if iv <= 0 {
		iv = 45
	}
	if iv < 20 {
		iv = 20
	}
	if iv > 300 {
		iv = 300
	}
	a.fastExitTick(ctx)
	ticker := time.NewTicker(time.Duration(iv) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		a.fastExitTick(ctx)
	}
}

// adviceLoop AI 建议后台生成：进程启动即跑首轮，之后每分钟检查，按 advice.interval_minutes 节流。
func (a *app) adviceLoop(ctx context.Context) {
	a.adviceTick(ctx)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		a.adviceTick(ctx)
	}
}

type scheduleTarget struct {
	UID  int64
	Mode string
}

// activeScheduleTargets 返回状态为 active 的会员及其当前决策模式。
// 模式缺失时按 advise 处理，与 LoadUserLLM 默认值及 loadAutoLoops 保持一致。
// 后台调度按此列表按需 mgr.For(uid) 获取引擎，而不是依赖常驻的 RunningLoops。
func (a *app) activeScheduleTargets(wantMode string) []scheduleTarget {
	if a.db == nil {
		return nil
	}
	members := a.db.ListMembers()
	out := make([]scheduleTarget, 0, len(members))
	for _, u := range members {
		if u.Status != "active" {
			continue
		}
		m := a.db.LoadUserLLM(u.ID).Mode
		if m == "" {
			m = mode.Advise
		}
		if wantMode != "" && m != wantMode {
			continue
		}
		out = append(out, scheduleTarget{UID: u.ID, Mode: m})
	}
	return out
}

// adviceTick 为所有 advise 模式用户生成建议；盘中按间隔生成当日建议，
// 非交易时段仅允许在交易日固定窗口内生成下一交易日参考，其余时段不调用 LLM。
func (a *app) adviceTick(ctx context.Context) {
	cfg := a.config().Advice
	if !cfg.Enabled {
		return
	}
	now := time.Now()
	planMode := !a.tradingOpen()
	var windowStart time.Time
	var ok bool
	if planMode {
		if !cfg.PreopenEnabled {
			return
		}
		windowStart, ok = a.preopenScheduleWindow(now)
		if !ok {
			return
		}
	}
	iv := cfg.IntervalMinutes
	if iv <= 0 {
		iv = 30
	}
	for _, target := range a.activeScheduleTargets(mode.Advise) {
		uid := target.UID
		a.metaMu.Lock()
		busy := a.adviceBusy[uid]
		last := a.lastAdvice[uid]
		a.metaMu.Unlock()
		if busy || !adviceDue(planMode, last, now, windowStart, time.Duration(iv)*time.Minute) {
			continue
		}
		if !tryAcquireHeavyPlanSlot() {
			break
		}
		l := a.mgr.For(uid)
		if l == nil || l.Mode() != mode.Advise {
			releaseHeavyPlanSlot()
			continue
		}
		a.metaMu.Lock()
		if a.adviceBusy[uid] || !adviceDue(planMode, a.lastAdvice[uid], now, windowStart, time.Duration(iv)*time.Minute) {
			a.metaMu.Unlock()
			releaseHeavyPlanSlot()
			continue
		}
		a.lastAdvice[uid] = now
		a.adviceBusy[uid] = true
		a.metaMu.Unlock()
		go a.generateAdviceFor(ctx, l, true)
	}
}

// adviceDue 判断建议模式是否到达触发条件：盘中按间隔；非交易时段固定窗口内每用户每窗最多一次。
func adviceDue(planMode bool, last, now, windowStart time.Time, iv time.Duration) bool {
	if planMode {
		return last.IsZero() || last.Before(windowStart)
	}
	return last.IsZero() || now.Sub(last) >= iv
}

// generateAdviceFor 生成单个用户的一轮建议并落库；不执行任何成交。
func (a *app) generateAdviceFor(ctx context.Context, l *loop.Loop, slotHeld bool) {
	if slotHeld {
		defer releaseHeavyPlanSlot()
	}
	uid := l.UID()
	if a.mgr != nil {
		a.mgr.Pin(uid)
		defer a.mgr.Unpin(uid)
	}
	defer func() {
		a.metaMu.Lock()
		delete(a.adviceBusy, uid)
		a.metaMu.Unlock()
		if rec := recover(); rec != nil {
			log.Printf("[AI建议] 用户%d panic 已恢复: %v", uid, rec)
		}
	}()
	if !slotHeld {
		if !acquireHeavyPlanSlot(ctx) {
			return
		}
		defer releaseHeavyPlanSlot()
	}
	a.resolveEligibilityFor(l)
	planMode := !a.tradingOpen()
	prior := a.priorPlan(uid)
	var decisions []model.Decision
	var state string
	var err error
	if planMode {
		decisions, state, err = l.PreviewPlan(ctx, prior)
	} else {
		decisions, state, err = l.Preview(ctx, prior)
	}
	if err != nil {
		log.Printf("[AI建议] 用户%d 失败: %v", uid, err)
		a.logFailure(uid, "AI建议", err.Error())
		return
	}
	if t := l.LastTrace(); t != nil {
		t.UserID = uid
		a.db.AppendAITrace(t)
	}
	if fb := l.LastFallback(); fb != "" {
		a.logFailure(uid, "AI建议", fb)
	}
	source := "intraday"
	if planMode {
		source = "preopen"
	}
	a.recordCandidateEvidence(uid, "advise", source, l.StrategyName(), state, l.LastCandidates())
	a.recordDecisionEvidence(uid, 0, l.TraceID(), "advise", source, l.StrategyName(), state, decisions, nil, nil)
	a.saveAdviceFor(uid, l.Account(), decisions, source)
	log.Printf("[AI建议] 用户%d 来源=%s 市场=%s 生成%d条", uid, source, state, len(decisions))
}

func (a *app) fastExitTick(ctx context.Context) {
	if !a.tradingOpen() {
		return
	}
	ae := a.autoExecCfg()
	if !ae.Enabled {
		return
	}
	for _, target := range a.activeScheduleTargets(mode.Auto) {
		uid := target.UID
		rt, err := a.autopilot.Runtime(uid)
		if err != nil || rt == nil || rt.Status != "armed" {
			continue
		}
		a.metaMu.Lock()
		if a.fastExit[uid] {
			a.metaMu.Unlock()
			continue
		}
		a.metaMu.Unlock()
		l := a.mgr.For(uid)
		if l == nil || l.Mode() != mode.Auto {
			continue
		}
		a.metaMu.Lock()
		if a.fastExit[uid] {
			a.metaMu.Unlock()
			continue
		}
		a.fastExit[uid] = true
		a.metaMu.Unlock()
		go func(l *loop.Loop) {
			if a.mgr != nil {
				a.mgr.Pin(l.UID())
				defer a.mgr.Unpin(l.UID())
			}
			defer func() {
				a.metaMu.Lock()
				delete(a.fastExit, l.UID())
				a.metaMu.Unlock()
				if rec := recover(); rec != nil {
					log.Printf("[快速退出] 用户%d panic 已恢复: %v", l.UID(), rec)
				}
			}()
			a.resolveEligibilityFor(l)
			decisions, trades, err := l.FastExit(ctx)
			if err != nil {
				log.Printf("[快速退出] 用户%d 失败: %v", l.UID(), err)
				return
			}
			// 留痕口径与主决策轮一致：写 decision_logs + 证据链（source=fast_exit），任何失败不影响成交主链。
			if len(decisions) > 0 {
				uid := l.UID()
				trace := l.TraceID()
				if werr := writeDecisionLogs(a.db.User(uid), usernameForUID(a.db, uid),
					ExecutionSource{Mode: mode.Auto, Trigger: "fast_exit"}, trace, decisions, trades); werr != nil {
					log.Printf("[快速退出] 用户%d 决策流水写入失败: %v", uid, werr)
				}
				a.recordDecisionEvidence(uid, 0, trace, mode.Auto, "fast_exit", l.StrategyName(), l.MarketState(),
					decisions, l.LastPassed(), l.LastRejects())
			}
			if len(trades) > 0 {
				a.accumulateAutoTrades(l.UID(), trades)
				log.Printf("[快速退出] 用户%d 成交%d笔", l.UID(), len(trades))
			}
		}(l)
	}
}

func (a *app) autoTick(ctx context.Context) {
	ae := a.autoExecCfg()
	if !ae.Enabled {
		return
	}
	now := time.Now()
	iv := ae.IntervalMinutes
	if iv <= 0 {
		iv = 30
	}
	// 非交易时段只做盘前分析并落库，不产生任何成交。
	if !a.tradingOpen() {
		a.preopenTick(ctx, iv)
		return
	}
	for _, target := range a.activeScheduleTargets(mode.Auto) {
		uid := target.UID
		rt, err := a.autopilot.Runtime(uid)
		if err != nil || rt == nil || rt.Status != "armed" {
			continue
		}
		// 尊重用户授权里的运行间隔：NextRunAt 未到不启动新一轮。
		if rt.NextRunAt != nil && now.Before(*rt.NextRunAt) {
			continue
		}
		a.metaMu.Lock()
		last := a.lastAuto[uid]
		a.metaMu.Unlock()
		if now.Sub(last) < time.Duration(iv)*time.Minute {
			continue
		}
		if !tryAcquireHeavyPlanSlot() {
			break
		}
		l := a.mgr.For(uid)
		if l == nil || l.Mode() != mode.Auto {
			releaseHeavyPlanSlot()
			continue
		}
		a.metaMu.Lock()
		a.lastAuto[uid] = now
		a.metaMu.Unlock()
		go a.autoExecuteUserWithSlot(ctx, l, "schedule", true)
	}
}

// preopenMinIntervalMinutes 非交易时段盘前分析的最小间隔（P0-05b）。
//
// 现场证据（2026-12-15/16）：非交易时段沿用交易轮次的 15 分钟间隔，整夜重复生成
// 几乎相同的盘前计划（12-15 共 88 份、12-16 截至 09:23 已 37 份），每次 LLM 复核
// 平均 ~60s，既浪费又会让上一版计划反复进入下一轮上下文形成锚定。
// 因此盘前分析至少间隔 60 分钟；交易时段 autoTick 的轮次间隔不受此限制。
const preopenMinIntervalMinutes = 60

// preopenWindow 返回交易日非交易时段盘前分析的固定窗口：
// 收盘后 15:40-16:00（在 15:30 日线同步、15:35 每日复盘完成后生成次日计划）
// 与盘前 09:10-09:25（开盘前最终确认）。16:00 至次日 09:10 之间不再自动调用大模型；
// 非交易日全天由 tradingDayAt 拦截；用户手动“重新分析”不受窗口限制。
func preopenWindow(now time.Time) (time.Time, bool) {
	lt := now.In(chinaTZ)
	dayStart := time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, lt.Location())
	m := lt.Hour()*60 + lt.Minute()
	switch {
	case m >= 15*60+40 && m < 16*60:
		return dayStart.Add(15*time.Hour + 40*time.Minute), true
	case m >= 9*60+10 && m < 9*60+25:
		return dayStart.Add(9*time.Hour + 10*time.Minute), true
	default:
		return time.Time{}, false
	}
}

// tradingDayAt 判断指定时刻所在自然日是否为交易日（按库内交易日历，缺失时周一至周五兜底）。
func (a *app) tradingDayAt(now time.Time) bool {
	if a == nil || a.db == nil {
		return false
	}
	return a.db.IsTradingDay(now.In(chinaTZ).Format("2006-01-02"))
}

// preopenAutoWindow 返回自动盘前分析的窗口起点；非交易日或窗口外一律不自动触发。
func preopenAutoWindow(now time.Time, tradingDay bool) (time.Time, bool) {
	if !tradingDay {
		return time.Time{}, false
	}
	return preopenWindow(now)
}

// preopenScheduleWindow 在纯窗口判断外叠加交易日与收盘数据落定校验：
// 收盘后窗口要求库内交易日历已显式包含当日（15:30 日线同步完成后才会写入），
// 防止工作日节假日因缺少日历记录回退“周一至周五”而误触发 LLM。
func (a *app) preopenScheduleWindow(now time.Time) (time.Time, bool) {
	if !a.tradingDayAt(now) {
		return time.Time{}, false
	}
	windowStart, ok := preopenWindow(now)
	if !ok {
		return time.Time{}, false
	}
	if now.In(chinaTZ).Hour() >= 15 {
		if a.db == nil || !a.db.HasOpenCalendarDay(now.In(chinaTZ).Format("2006-01-02")) {
			return time.Time{}, false
		}
	}
	return windowStart, true
}

// preopenInterval 返回非交易时段盘前分析的两次触发最小间隔。
func preopenInterval(iv int) time.Duration {
	if iv < preopenMinIntervalMinutes {
		iv = preopenMinIntervalMinutes
	}
	return time.Duration(iv) * time.Minute
}

// inLunchBreak 返回当前是否处于 A 股午间休市（11:30–13:00）；午休不生成盘前计划，避免“午间计划等待开盘”与自动执行脱节。
func inLunchBreak(now time.Time) bool {
	lt := now.In(chinaTZ)
	m := lt.Hour()*60 + lt.Minute()
	return m >= 11*60+30 && m < 13*60
}

// preopenDue 判断本轮盘前分析是否到达间隔；同时参考内存时间与数据库最新计划时间，
// 避免服务重启后内存 lastPreopen 清零导致 60 分钟内重复触发大模型盘前分析。
func preopenDue(last, latest, now time.Time, minGap time.Duration) bool {
	ref := last
	if latest.After(ref) {
		ref = latest
	}
	return ref.IsZero() || now.Sub(ref) >= minGap
}

// preopenTick 非交易时段的盘前分析调度：仅交易日固定窗口运行，每窗最多一次；非交易日全天停止自动调用。
func (a *app) preopenTick(ctx context.Context, iv int) {
	now := time.Now()
	if inLunchBreak(now) {
		return
	}
	windowStart, ok := a.preopenScheduleWindow(now)
	if !ok {
		return
	}
	minGap := preopenInterval(iv)
	for _, target := range a.activeScheduleTargets(mode.Auto) {
		uid := target.UID
		rt, err := a.autopilot.Runtime(uid)
		if err != nil || rt == nil || rt.Status != "armed" {
			continue
		}
		a.metaMu.Lock()
		last := a.lastPreopen[uid]
		a.metaMu.Unlock()
		var latest time.Time
		if p, err := a.db.User(uid).LatestPreopenPlan(); err == nil && p != nil {
			latest = p.CreatedAt
			if !latest.Before(windowStart) {
				continue // 当前窗口已生成过盘前计划
			}
		}
		if !last.Before(windowStart) {
			continue // 进程内本窗口已触发过
		}
		if !preopenDue(last, latest, now, minGap) {
			continue
		}
		if !tryAcquireHeavyPlanSlot() {
			break
		}
		l := a.mgr.For(uid)
		if l == nil || l.Mode() != mode.Auto {
			releaseHeavyPlanSlot()
			continue
		}
		a.metaMu.Lock()
		a.lastPreopen[uid] = now
		a.metaMu.Unlock()
		go a.preopenAnalyzeUser(ctx, l, true)
	}
}

// preopenAnalyzeUser 一轮非交易时段参考分析：读取上一版参考任务，生成并存储下一交易日观察与条件参考。
func (a *app) preopenAnalyzeUser(ctx context.Context, l *loop.Loop, slotHeld bool) {
	if slotHeld {
		defer releaseHeavyPlanSlot()
	}
	if a.mgr != nil {
		a.mgr.Pin(l.UID())
		defer a.mgr.Unpin(l.UID())
	}
	if l.Mode() != "auto" || a.tradingOpen() || inLunchBreak(time.Now()) || !a.tradingDayAt(time.Now()) || !a.userActive(l.UID()) {
		return
	}
	a.resolveEligibilityFor(l)
	if !slotHeld {
		if !acquireHeavyPlanSlot(ctx) {
			return
		}
		defer releaseHeavyPlanSlot()
	}
	plan, _ := a.db.User(l.UID()).LatestPendingPreopenPlan()
	var prior []model.Decision
	if plan != nil && time.Since(plan.CreatedAt) <= 96*time.Hour {
		prior = plan.Decisions
	}
	decisions, state, err := l.PreviewPlan(ctx, prior)
	if err != nil {
		log.Printf("[盘前分析] 用户%d 失败: %v", l.UID(), err)
		a.logFailure(l.UID(), "盘前分析", err.Error())
		return
	}
	if plan != nil && plan.Date == time.Now().In(chinaTZ).Format("2006-01-02") && samePreopenDecisions(plan.Decisions, decisions) {
		log.Printf("[盘前参考] 用户%d 与当日上一版计划一致（%d条），跳过重复落库", l.UID(), len(decisions))
		return
	}
	if t := l.LastTrace(); t != nil {
		t.UserID = l.UID()
		a.db.AppendAITrace(t)
	}
	if fb := l.LastFallback(); fb != "" {
		a.logFailure(l.UID(), "盘前分析", fb)
	}
	a.recordCandidateEvidence(l.UID(), "auto", "preopen", l.StrategyName(), state, l.LastCandidates())
	a.recordDecisionEvidence(l.UID(), 0, l.TraceID(), "auto", "preopen", l.StrategyName(), state, decisions, nil, nil)
	a.savePreopenPlan(l.UID(), decisions, state, l.LastSummary())
	log.Printf("[盘前参考] 用户%d 市场=%s 生成%d条下一交易日观察与条件参考，已存储", l.UID(), state, len(decisions))
}

// samePreopenDecisions 判断两次盘前计划是否等价，避免每小时重复写入同一份计划与决策日志。
func samePreopenDecisions(a, b []model.Decision) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x.Code != y.Code || x.Action != y.Action || x.Shares != y.Shares ||
			x.Price != y.Price || x.Stop != y.Stop || x.Target != y.Target ||
			x.EntryLow != y.EntryLow || x.EntryHigh != y.EntryHigh ||
			x.LimitPrice != y.LimitPrice || x.Confidence != y.Confidence {
			return false
		}
	}
	return true
}

// savePreopenPlan 保存非交易时段参考分析与决策日志（executed=false），供下一轮参考和下一交易日开盘时作为非固定先导。
// 返回计划 ID 与创建时间，供前端把“已展示的参考”与后台最新参考对齐。
func (a *app) savePreopenPlan(uid int64, decisions []model.Decision, state, summary string) (int64, time.Time) {
	now := time.Now()
	us := a.db.User(uid)
	p := &model.PreopenPlan{
		UserID: uid, Date: now.In(chinaTZ).Format("2006-01-02"),
		MarketState: state, Summary: summary, Decisions: decisions, CreatedAt: now,
	}
	if err := us.AppendPreopenPlan(p); err != nil {
		log.Printf("[盘前参考] 用户%d 保存参考分析失败: %v", uid, err)
		return 0, now
	}
	if len(decisions) == 0 {
		return p.ID, now
	}
	logs := make([]model.DecisionLog, 0, len(decisions))
	for _, d := range decisions {
		reason := d.Reason
		if reason != "" {
			reason = "盘前参考 · " + reason
		}
		logs = append(logs, model.DecisionLog{
			Date: now.In(chinaTZ).Format("2006-01-02"), Code: d.Code, Name: d.Name, Action: d.Action,
			Shares: d.Shares, Price: d.Price, Score: d.Score, Signals: d.Signals,
			Reason: reason, LLMComment: summary, Executed: false, CreatedAt: now,
		})
	}
	if err := us.AppendDecisions(logs); err != nil {
		log.Printf("[盘前参考] 用户%d 保存参考决策日志失败: %v", uid, err)
	}
	return p.ID, now
}

// priorPlan 返回最近一轮未执行的盘前计划；超过 96 小时视为过期。
func (a *app) priorPlan(uid int64) []model.Decision {
	p, err := a.db.User(uid).LatestPendingPreopenPlan()
	if err != nil || p == nil || time.Since(p.CreatedAt) > 96*time.Hour {
		return nil
	}
	return p.Decisions
}

// preopenStatus 返回前端展示用的盘前分析状态。
func (a *app) preopenStatus(uid int64) map[string]any {
	us := a.db.User(uid)
	today := time.Now().In(chinaTZ).Format("2006-01-02")
	out := map[string]any{
		"active":       a.l != nil && a.l.Mode() == "auto" && a.config().AutoExecute.Enabled,
		"rounds_today": us.CountPreopenPlans(today),
	}
	p, err := us.LatestPreopenPlan()
	if err != nil || p == nil {
		return out
	}
	// 最近一轮若因模型失败落成空决策，展示上一版有效计划，避免 AI 自主页空白。
	if len(p.Decisions) == 0 {
		if prev, perr := us.LatestPreopenPlanWithDecisions(); perr == nil && prev != nil {
			out["latest_plan_id"] = p.ID
			out["latest_failed"] = true
			p = prev
		}
	}
	out["last_at"] = p.CreatedAt.Format(time.RFC3339)
	out["summary"] = p.Summary
	out["market_state"] = p.MarketState
	out["executed"] = p.Executed
	out["plan_id"] = p.ID
	out["reference_only"] = true
	// 当前计划自身的轮次（含历史同日计划），与顶部“今日总轮数”分开。
	out["round"] = us.CountPreopenPlansUntil(p.Date, p.ID)
	if !p.Executed {
		for i := range p.Decisions {
			p.Decisions[i].ReferenceOnly = true
		}
		out["decisions"] = p.Decisions
	}
	return out
}

// resolveEligibilityFor 为后台/无请求上下文的循环刷新资格快照。
// 解析失败时按 fail-closed 处理：禁止买入，只保留已持仓卖出。
func (a *app) resolveEligibilityFor(l *loop.Loop) *eligibility.Scope {
	uid := l.UID()
	u, _ := a.db.GetUserByID(uid)
	acct := l.AccountCopy()
	scope, err := a.elig.Resolve(uid, u, acct, nil)
	if err != nil {
		log.Printf("[资格] 用户%d 后台解析失败: %v", uid, err)
		scope = eligibility.DenyAll(uid, "deny_all")
		for _, p := range acct.Positions {
			scope.SellOnly[p.Code] = true
		}
	}
	l.SetEligibilityScope(scope)
	return scope
}

// autoExecuteUser 单用户自动决策闭环：授权校验 → 运行锁 → 决策 → 授权过滤 → 统一执行 → 审计。
func (a *app) autoExecuteUser(ctx context.Context, l *loop.Loop, trigger string) {
	a.autoExecuteUserWithSlot(ctx, l, trigger, false)
}

func (a *app) autoExecuteUserWithSlot(ctx context.Context, l *loop.Loop, trigger string, slotHeld bool) {
	if slotHeld {
		defer releaseHeavyPlanSlot()
	}
	if a.mgr != nil {
		a.mgr.Pin(l.UID())
		defer a.mgr.Unpin(l.UID())
	}
	if trigger == "" {
		trigger = "schedule"
	}
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("[自动执行] 用户%d panic 已恢复: %v", l.UID(), rec)
		}
	}()
	if !a.tradingOpen() {
		log.Printf("[自动执行] 用户%d 非交易时段，跳过执行", l.UID())
		return
	}
	if l.Mode() != mode.Auto {
		return
	}
	if !a.userActive(l.UID()) {
		return
	}
	a.resolveEligibilityFor(l)
	acct := l.AccountCopy()
	if acct.Cash <= 0 && len(acct.Positions) == 0 {
		return
	}
	if !slotHeld {
		if !acquireHeavyPlanSlot(ctx) {
			return
		}
		defer releaseHeavyPlanSlot()
	}
	quotes, _ := a.mgr.Gateway().GetQuotes(quoteUniverse(a.effectivePool(), acct))
	equity := autopilot.Equity(acct, quotes)
	if a.shadow != nil {
		if err := a.shadow.Ensure(l.UID(), equity); err != nil {
			log.Printf("[自动执行] 用户%d 初始化影子组合失败: %v", l.UID(), err)
		}
	}
	today := time.Now().In(chinaTZ).Format("2006-01-02")
	dayStart := equity
	if _, prev, ok := a.db.User(l.UID()).PrevLedgerAssets(today); ok && prev > 0 {
		dayStart = prev
	}
	rt, err := a.autopilot.UpdateRuntime(l.UID(), func(r *model.AutoRuntime) {
		if r.Day != today {
			r.Day = today
			r.DayStartEquity = dayStart
			r.DayTrades = 0
			r.DayAmount = 0
			r.DayPnl = 0
			r.ConsecutiveLosses = 0
		}
		if r.DayStartEquity <= 0 {
			r.DayStartEquity = dayStart
		}
		if r.DayStartEquity > 0 {
			r.DayPnl = equity - r.DayStartEquity
		}
	})
	if err != nil {
		log.Printf("[自动执行] 用户%d 读取运行状态失败: %v", l.UID(), err)
		return
	}
	m, err := a.autopilot.Mandate(l.UID())
	if err != nil {
		log.Printf("[自动执行] 用户%d 读取授权失败: %v", l.UID(), err)
		return
	}
	if err := autopilot.CheckRuntime(m, rt, time.Now(), a.tradingOpen()); err != nil {
		// 授权边界只跳过本轮，不修改 armed 状态；下一轮/次日自动重新判断，无需人工恢复。
		log.Printf("[自动执行] 用户%d 跳过: %v", l.UID(), err)
		return
	}
	plan, _ := a.db.User(l.UID()).LatestPendingPreopenPlan()
	var prior []model.Decision
	var planID int64
	if plan != nil && time.Since(plan.CreatedAt) <= 96*time.Hour {
		prior = plan.Decisions
		planID = plan.ID
	}
	lease, err := a.autopilot.BeginRun(l.UID(), trigger, planID, a.tradingOpen())
	if err != nil {
		log.Printf("[自动执行] 用户%d 获取运行锁失败: %v", l.UID(), err)
		return
	}
	decisions, state, err := l.Preview(ctx, prior)
	if err != nil {
		_ = a.autopilot.FinishRun(lease, "failed", "预览失败", err.Error(), nil, nil, nil)
		log.Printf("[自动执行] 用户%d 预览失败: %v", l.UID(), err)
		a.logFailure(l.UID(), "AI自动执行", err.Error())
		return
	}
	// state 与策略实际 plan.Regime 同源（legacy 三态 bull/bear/sideways）。
	// 写入租约后，本轮所有结束路径（成功/跳过/取消/失败/暂停）都会把它落库到 auto_runs.market_state。
	lease.MarketState = state
	if t := l.LastTrace(); t != nil {
		t.UserID = l.UID()
		a.db.AppendAITrace(t)
	}
	a.recordCandidateEvidence(l.UID(), "auto", trigger, l.StrategyName(), state, l.LastCandidates())
	if fb := l.LastFallback(); fb != "" {
		a.logFailure(l.UID(), "AI自动执行", fb)
		if m.LLMFallback == "pause" {
			// 模型失败只跳过本轮并保持 armed，等待下一轮自动重试，不暂停运行状态。
			_ = a.autopilot.FinishRun(lease, "skipped", "模型失败，本轮跳过", fb, decisions, nil, nil)
			return
		}
	}
	blocked, mandateRejects := autopilot.FilterDecisions(m, rt, acct, quotes, decisions)
	allRejects := append([]risk.Rejection{}, mandateRejects...)
	a.recordDecisionEvidence(l.UID(), lease.RunID, l.TraceID(), "auto", trigger, l.StrategyName(), state, decisions, blocked, allRejects)
	if len(blocked) == 0 {
		_ = a.autopilot.FinishRun(lease, "skipped", "无通过授权的决策", "", decisions, nil, allRejects)
		log.Printf("[自动执行] 用户%d 市场=%s 无通过授权的决策", l.UID(), state)
		return
	}
	// 预览可能耗时数十秒，真正下单前再次确认账号仍启用且授权仍处于 armed。
	if !a.userActive(l.UID()) {
		_ = a.autopilot.FinishRun(lease, "cancelled", "账号已禁用或删除", "", decisions, nil, allRejects)
		return
	}
	if rt2, err := a.autopilot.Runtime(l.UID()); err != nil || rt2 == nil || rt2.Status != "armed" {
		_ = a.autopilot.FinishRun(lease, "cancelled", "授权状态已变更", "", decisions, nil, allRejects)
		return
	}
	// 真正下单前再次确认仍在交易时段。
	if !a.tradingOpen() {
		_ = a.autopilot.FinishRun(lease, "skipped", "预览结束时已非交易时段", "", decisions, nil, allRejects)
		return
	}
	trades, err := a.executeDecisions(ctx, ExecutionScope{
		UID: l.UID(), Username: usernameForUID(a.db, l.UID()), L: l, Store: a.db.User(l.UID()), Acct: acct,
	}, ExecutionSource{Mode: mode.Auto, RunID: lease.RunID, Trigger: "schedule"}, blocked)
	// 执行层拒因（闸门/订单层）并入本轮审计，避免“通过授权但没下单”成为黑箱。
	if execRejects := l.LastRejects(); len(execRejects) > 0 {
		allRejects = append(allRejects, execRejects...)
	}
	if err != nil {
		_ = a.autopilot.FinishRun(lease, "failed", "执行失败", err.Error(), decisions, nil, allRejects)
		log.Printf("[自动执行] 用户%d 执行失败: %v", l.UID(), err)
		return
	}
	if plan != nil && len(trades) > 0 {
		if err := a.db.User(l.UID()).MarkPreopenPlanExecuted(plan.ID); err != nil {
			log.Printf("[自动执行] 用户%d 标记盘前计划失败: %v", l.UID(), err)
		}
	}
	if len(trades) > 0 {
		// 成交后账户已被 Loop.Execute 更新；必须用成交后的账户快照 + 最新行情算权益，
		// 否则 DayPnl / ConsecutiveLosses 会拿执行前权益做差，冷却判定失真。
		afterAcct := l.AccountCopy()
		afterEquity := a.equityOfAccount(afterAcct)
		_, _ = a.autopilot.UpdateRuntime(l.UID(), func(r *model.AutoRuntime) {
			r.DayTrades += len(trades)
			for _, t := range trades {
				r.DayAmount += t.Amount
			}
			if r.DayStartEquity > 0 {
				r.DayPnl = afterEquity - r.DayStartEquity
			}
			if afterEquity < r.DayStartEquity {
				r.ConsecutiveLosses++
			} else if afterEquity > r.DayStartEquity {
				r.ConsecutiveLosses = 0
			}
		})
		// 连续 3 轮净值下降后进入授权冷却，避免震荡市连续追单。
		if m != nil && m.CooldownMinutes > 0 {
			_, _ = a.autopilot.UpdateRuntime(l.UID(), func(r *model.AutoRuntime) {
				if r.ConsecutiveLosses >= 3 && (r.PausedUntil == nil || time.Now().After(*r.PausedUntil)) {
					until := time.Now().Add(time.Duration(m.CooldownMinutes) * time.Minute)
					r.PausedUntil = &until
					r.PausedReason = fmt.Sprintf("连续%d轮净值下降，冷却%d分钟", r.ConsecutiveLosses, m.CooldownMinutes)
					r.ConsecutiveLosses = 0
				}
			})
		}
	}
	_ = a.autopilot.FinishRun(lease, "success", fmt.Sprintf("市场=%s 决策=%d 成交=%d", state, len(blocked), len(trades)), "", blocked, trades, allRejects)
	log.Printf("[自动执行] 用户%d 市场=%s 决策=%d 成交=%d（盘前计划=%v）", l.UID(), state, len(blocked), len(trades), prior != nil)
}

// autoExecCfg 读取当前自动执行配置（线程安全）
func (a *app) autoExecCfg() config.AutoExecuteConfig {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.config().AutoExecute
}

// chinaTZ A股交易时段统一按北京时间判断，避免服务器时区不同导致守卫失效。
var chinaTZ = time.FixedZone("CST", 8*60*60)

// inContinuousTrading 判断是否处于A股连续竞价时段（9:30-11:30 / 13:00-15:00）
func inContinuousTrading(t time.Time) bool {
	t = t.In(chinaTZ)
	hm := t.Hour()*100 + t.Minute()
	return (hm >= 930 && hm <= 1130) || (hm >= 1300 && hm <= 1500)
}

// inTradingSession 判断当前是否处于A股交易时段。
// 交易日以库内真实交易日历为准（指数日线生成），无记录时回退周一~周五。
func (a *app) inTradingSession(t time.Time, tradingDaysOnly bool) bool {
	if tradingDaysOnly && !a.db.IsTradingDay(t.Format("2006-01-02")) {
		return false
	}
	return inContinuousTrading(t)
}

// tradingOpen 所有真实成交动作的统一守卫：交易日 + 连续竞价时段。
// 行情、K线、资讯、板块、财务与联网检索等只读能力不走此判断。
func (a *app) tradingOpen() bool {
	return a.inTradingSession(time.Now().In(chinaTZ), true)
}

// ensureTradingOpen 非交易时段拒绝成交类请求，并返回统一错误码供前端识别。
func (a *app) ensureTradingOpen(w http.ResponseWriter) bool {
	if a.tradingOpen() {
		return true
	}
	writeJSON(w, map[string]any{
		"error":        "非交易时段，仅可查看行情、K线、资讯与 AI 分析，不能下单或执行交易",
		"code":         "market_closed",
		"trading_open": false,
	})
	return false
}

// handleAuthUsers 兼容旧接口：转交管理端会员管理

// ---------------- 管理员：结算与数据同步 ----------------

func (a *app) handleAdminSettle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u, err := a.db.GetUserByID(a.uid)
	if err != nil || u == nil || u.Role != "admin" {
		http.Error(w, "仅管理员可触发结算", http.StatusForbidden)
		return
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	a.settleMu.Lock()
	rows, err := a.arena.Settle(date)
	a.settleMu.Unlock()
	if err != nil {
		a.db.RecordRankSettle(date, "failed", 0, err.Error(), a.username)
		a.recordAudit(a.username, "排行榜结算", fmt.Sprintf("日期=%s 失败=%v", date, err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.refreshArenaAccounts(rows)
	a.db.RecordRankSettle(date, "success", len(rows), "管理端手工结算", a.username)
	a.recordAudit(a.username, "排行榜结算", fmt.Sprintf("日期=%s 上榜=%d", date, len(rows)))
	writeJSON(w, map[string]any{"ok": true, "date": date, "settled": len(rows), "rows": rows})
}

// refreshArenaAccounts 结算落库后重建对应用户引擎，避免 Loop 继续使用旧账户缓存。
func (a *app) refreshArenaAccounts(rows []model.RankRow) {
	for _, row := range rows {
		if row.UserID > 0 {
			a.mgr.Reload(row.UserID)
		}
	}
}

func (a *app) startSync() (chan struct{}, bool) {
	a.syncState.mu.Lock()
	if a.syncState.running {
		a.syncState.mu.Unlock()
		return nil, false
	}
	a.syncState.running = true
	a.syncState.mu.Unlock()
	actor := a.username
	if actor == "" {
		actor = "system"
	}
	jobID := a.db.CreateJob("market_sync", actor, 3)
	a.db.UpdateJob(jobID, "running", 0, "行情、日历、公司行为同步中", `{}`)
	done := make(chan struct{})
	go func() {
		defer func() {
			a.syncState.mu.Lock()
			a.syncState.running = false
			a.syncState.mu.Unlock()
			close(done)
		}()
		a.syncMarketData()
		codes, bars := a.db.CountDailyBars()
		a.db.UpdateJob(jobID, "success", 3, fmt.Sprintf("完成：%d 支 / %d 根", codes, bars),
			fmt.Sprintf(`{"codes":%d,"bars":%d,"actions":%d}`, codes, bars, a.db.CountCorporateActions()))
	}()
	return done, true
}

func (a *app) handleAdminSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u, err := a.db.GetUserByID(a.uid)
	if err != nil || u == nil || u.Role != "admin" {
		http.Error(w, "仅管理员可触发同步", http.StatusForbidden)
		return
	}
	_, started := a.startSync()
	if !started {
		a.recordAudit(a.username, "行情同步", "已有同步任务在运行")
		writeJSON(w, map[string]any{"ok": true, "pending": true, "msg": "已有同步任务在运行"})
		return
	}
	a.recordAudit(a.username, "行情同步", "管理端触发全量同步（后台任务）")
	writeJSON(w, map[string]any{"ok": true, "pending": true, "msg": "同步已在后台开始，可在任务中心查看进度"})
}

// handleAdminStats 管理控制台概览

// syncMarketData 拉取候选池日线 + 交易日历 + 分红送配落库
func (a *app) syncMarketData() {
	t0 := time.Now()
	gw := a.mgr.Gateway()
	n, failed := datasync.SyncBars(a.db, gw, a.effectivePool(), 250)
	cal := datasync.SyncCalendar(a.db, gw)
	actN, actFail := datasync.SyncActions(a.db, a.effectivePool())
	codes, bars := a.db.CountDailyBars()
	log.Printf("[datasync] 完成：新增/更新 %d 根（失败 %d 支），日历 %d 天，公司行为 %d 条（失败 %d 支），库内 %d 支/%d 根，耗时 %s",
		n, failed, cal, actN, actFail, codes, bars, time.Since(t0).Round(time.Second))
}

func (a *app) dataSyncLoop(ctx context.Context) {
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), 15, 30, 0, 0, now.Location())
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
			done, started := a.startSync()
			if started && done != nil {
				select {
				case <-done:
				case <-time.After(3 * time.Minute):
				}
			}
			// 收盘快照与跨源对账：与行情主链解耦，失败只记日志。
			jobCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			a.captureMarketSnapshot(jobCtx)
			a.reconcileSnapshot(jobCtx)
			cancel()
		}
	}
} // handleRunAuto 立即执行一次 AI 自主决策（AI自主 模式手动触发）
func (a *app) handleRunAuto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !autoRunLimiter.allow(a.uid, 30*time.Second) {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "AI 自主执行过于频繁，请稍后再试", "code": 429})
		return
	}
	if !a.ensureTradingOpen(w) {
		return
	}
	if !a.autoExecCfg().Enabled {
		writeJSON(w, map[string]any{"error": "全局自动执行已关闭，当前仅保留 AI 建议模式", "code": "auto_disabled"})
		return
	}
	if a.l.Mode() != "auto" {
		writeJSON(w, map[string]any{"error": "当前不是 AI自主 模式，请先在决策模式中切换"})
		return
	}
	rt, err := a.autopilot.Runtime(a.uid)
	if err != nil || rt == nil || rt.Status != "armed" {
		writeJSON(w, map[string]any{"error": "AI 自主尚未启用或已暂停，请先完成授权并启用", "code": "not_armed"})
		return
	}
	beforeTrades, _ := a.db.User(a.uid).LoadTrades()
	a.autoExecuteUser(r.Context(), a.l, "manual")
	afterTrades, _ := a.db.User(a.uid).LoadTrades()
	writeJSON(w, map[string]any{"ok": true, "trades": len(afterTrades) - len(beforeTrades), "summary": "已按最新行情执行一轮 AI 自主决策"})
}
