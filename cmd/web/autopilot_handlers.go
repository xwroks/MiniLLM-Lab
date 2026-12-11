package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/mode"
	"aiguling/pkg/model"
)

// handleMandate 读取/保存 AI 自主授权。
func (a *app) handleMandate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		m, err := a.autopilot.Mandate(a.uid)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		def := autopilot.DefaultMandate(a.uid)
		writeJSON(w, map[string]any{"mandate": m, "default": def,
			"summary": autopilot.Summary(m)})
	case "POST", "PUT":
		var m model.Mandate
		if err := decodeJSON(r, &m); err != nil {
			writeJSON(w, map[string]any{"error": "参数错误"})
			return
		}
		saved, err := a.autopilot.SaveMandate(a.uid, &m)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "mandate": saved, "summary": autopilot.Summary(saved)})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// handleAutopilot 读取/操作自动交易状态。
func (a *app) handleAutopilot(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		a.writeAutopilotStatus(w)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Action  string `json:"action"`
		Confirm bool   `json:"confirm"`
		Reason  string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	var err error
	switch req.Action {
	case "arm":
		err = a.autopilot.Arm(a.uid, req.Confirm)
	case "pause":
		if strings.TrimSpace(req.Reason) == "" {
			req.Reason = "用户手动暂停"
		}
		err = a.autopilot.Pause(a.uid, req.Reason)
	case "resume":
		err = a.autopilot.Resume(a.uid)
	case "stop":
		if strings.TrimSpace(req.Reason) == "" {
			req.Reason = "用户停止自动交易"
		}
		err = a.autopilot.Stop(a.uid, req.Reason)
	case "takeover":
		err = a.autopilot.Takeover(a.uid)
		if err == nil {
			old := a.db.LoadUserLLM(a.uid).Mode
			_ = a.db.SetUserMode(a.uid, mode.Advise)
			a.l.SetMode(mode.Advise)
			_ = a.db.AppendModeEvent(&model.ModeEvent{UserID: a.uid, FromMode: old, ToMode: mode.Advise, Reason: "人工接管"})
		}
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
		return
	}
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.writeAutopilotStatus(w)
}

func (a *app) writeAutopilotStatus(w http.ResponseWriter) {
	m, _ := a.autopilot.Mandate(a.uid)
	rt, err := a.autopilot.Runtime(a.uid)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{
		"ok": true, "mode": a.l.Mode(), "mandate": m, "summary": autopilot.Summary(m),
		"runtime": rt, "running": a.autopilot.Running(a.uid),
		"next_run_at": rt.NextRunAt, "last_run_at": rt.LastRunAt,
	})
}

func (a *app) handleAutopilotRuns(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	writeJSON(w, map[string]any{"runs": a.db.LoadAutoRuns(a.uid, limit)})
}

func (a *app) handleAdviceStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"stats": a.adviceSvc.Stats(a.uid)})
}

// handleAdvice AI 建议：GET 列表；POST preview / accept / reject。
func (a *app) handleAdvice(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		a.adviceSvc.Expire(a.uid)
		status := r.URL.Query().Get("status")
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 200 {
			limit = 50
		}
		advices := a.db.LoadAdvice(a.uid, status, limit)
		if a.scope != nil {
			for i := range advices {
				held := false
				for _, p := range a.acct.Positions {
					if p.Code == advices[i].Code {
						held = true
						break
					}
				}
				if a.scope.Check(advices[i].Code, advices[i].Name, advices[i].Action, held) != nil {
					advices[i].Eligibility = "historical_only"
				}
			}
		}
		writeJSON(w, map[string]any{
			"advices": advices,
			"stats":   a.adviceSvc.Stats(a.uid),
		})
		return
	}
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		ID     int64  `json:"id"`
		Action string `json:"action"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	adv, err := a.db.GetAdvice(a.uid, req.ID)
	if err != nil {
		writeJSON(w, map[string]any{"error": "建议不存在"})
		return
	}
	if adv.Status != "pending" {
		writeJSON(w, map[string]any{"error": "该建议已处理", "code": "not_pending"})
		return
	}
	if a.scope != nil {
		held := false
		for _, p := range a.acct.Positions {
			if p.Code == adv.Code {
				held = true
				break
			}
		}
		if r := a.scope.Check(adv.Code, adv.Name, adv.Action, held); r != nil {
			w.WriteHeader(http.StatusForbidden)
			writeJSON(w, map[string]any{"error": r.Message, "code": r.Code, "capability": r.Capability, "stock": r.Stock})
			return
		}
	}
	switch req.Action {
	case "reject":
		reason := strings.TrimSpace(req.Reason)
		if reason == "" {
			reason = "用户忽略"
		}
		if err := a.db.SetAdviceDecision(a.uid, req.ID, "rejected", reason); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "status": "rejected"})
	case "preview":
		quotes, _ := a.cache.GetQuotes([]string{adv.Code})
		p, err := a.adviceSvc.Preview(a.uid, req.ID, a.acct, quotes)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, p)
	case "accept":
		if !a.ensureTradingOpen(w) {
			return
		}
		// 采纳前重新读取并校验有效期，避免前端缓存过期建议。
		adv, err = a.db.GetAdvice(a.uid, req.ID)
		if err != nil || adv.Status != "pending" {
			writeJSON(w, map[string]any{"error": "建议已处理或已过期", "code": "not_pending"})
			return
		}
		if !adv.ExpiresAt.IsZero() && time.Now().After(adv.ExpiresAt) {
			_ = a.db.SetAdviceDecision(a.uid, req.ID, "expired", "已过期")
			writeJSON(w, map[string]any{"error": "建议已过期", "code": "expired"})
			return
		}
		if err := a.adviceSvc.TakePreview(adv.ID); err != nil {
			writeJSON(w, map[string]any{"error": err.Error(), "code": "preview_required"})
			return
		}
		dec := model.Decision{Code: adv.Code, Name: adv.Name, Action: adv.Action,
			Shares: adv.Shares, Price: adv.Price, Reason: "采纳AI建议：" + adv.Thesis,
			Confidence: adv.Confidence, Risk: adv.Risks, Invalidation: adv.Invalidation}
		trades, err := a.executeDecisions(r.Context(), ExecutionScope{
			UID: a.uid, Username: a.username, L: a.l, Store: a.store, Acct: a.acct,
		}, ExecutionSource{
			Mode: mode.Advise, Trigger: "advice", AdviceID: adv.ID,
		}, []model.Decision{dec})
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		if len(trades) == 0 {
			writeJSON(w, map[string]any{"error": "风控未通过或当前无法成交，建议仍保留"})
			return
		}
		if err := a.db.MarkAdviceExecuted(a.uid, req.ID); err != nil {
			writeJSON(w, map[string]any{"error": "已成交但建议状态更新失败: " + err.Error()})
			return
		}
		a.adviceSvc.ConsumePreview(adv.ID)
		a.recordAudit(a.username, "采纳建议", fmt.Sprintf("%s %s %d股", adv.Action, adv.Code, adv.Shares))
		writeJSON(w, map[string]any{"ok": true, "trades": trades, "status": "accepted"})
	default:
		writeJSON(w, map[string]any{"error": "未知操作"})
	}
}
