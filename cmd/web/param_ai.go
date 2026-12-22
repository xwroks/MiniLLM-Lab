package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/paramai"
)

// param_ai.go 实现“参数AI自主决策”：
//   - 手动分析：综合当前账户、持仓、近30日交易表现、连续亏损、市场状态、上一份复盘与风险风格，
//     由大模型给出整套授权参数建议；大模型不可用时自动按规则基线兜底；
//   - 每日调度：每天 08:15 后为已启用该功能且已有授权的活跃用户体检一次；不合适时在界面提示；
//   - 应用建议：用户确认后通过授权控制器保存（递增版本，已启用状态下自动暂停要求重新确认）。

const paramAIDailyMinute = 8*60 + 15 // 每日 08:15 后执行当日参数体检

var (
	paramAIUserLocks sync.Map
	paramAITickBusy  atomic.Bool
)

func lockParamAI(uid int64) func() {
	v, _ := paramAIUserLocks.LoadOrStore(uid, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func nextParamAIAnalyzeAt(now time.Time) time.Time {
	n := now.In(chinaTZ)
	t := time.Date(n.Year(), n.Month(), n.Day(), 8, 15, 0, 0, chinaTZ)
	if !t.After(n) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

func paramAIDefaultDecision(uid int64) *model.ParamAIDecision {
	return &model.ParamAIDecision{
		UserID: uid, Enabled: true, Status: "never",
		Reasons: []string{}, Changes: []model.ParamAIChange{},
		NextAnalyzeAt: nextParamAIAnalyzeAt(time.Now()).Format(time.RFC3339),
	}
}

// buildParamAIContext 汇总当前系统所有与授权参数相关的事实。
func (a *app) buildParamAIContext(uid int64) paramai.Context {
	ctx := paramai.Context{}
	risk := config.RiskModeBalanced
	if u, err := a.db.GetUserByID(uid); err == nil && u != nil {
		risk = config.NormalizeRiskLevel(u.RiskLevel)
	}
	ctx.RiskLevel = risk
	if llmCfg := a.db.LoadUserLLM(uid); llmCfg.Mode != "" {
		ctx.Mode = llmCfg.Mode
	}

	raw, _ := a.db.LoadMandate(uid)
	ctx.HasMandate = raw != nil
	var cur model.Mandate
	if effective, _ := a.autopilot.Mandate(uid); effective != nil {
		cur = *effective
	} else {
		cur = *autopilot.ApplyRiskMode(autopilot.DefaultMandate(uid), risk)
		cur.Version = 0
	}
	ctx.Current = cur

	facts := paramai.Facts{}
	acct, err := a.db.User(uid).LoadAccount()
	if err == nil && acct != nil {
		if !acct.CreatedAt.IsZero() {
			ctx.AccountAgeDays = int(time.Since(acct.CreatedAt).Hours() / 24)
		} else {
			ctx.AccountAgeDays = -1
		}
		facts.Cash = acct.Cash
		facts.InitialCapital = acct.InitialCapital
		if facts.InitialCapital <= 0 {
			facts.InitialCapital = acct.InvestedCapital
		}
		var posValue, costBasis, maxPos float64
		for _, p := range acct.Positions {
			mv := p.MarketValue
			if mv <= 0 && p.CurrentPrice > 0 {
				mv = float64(p.Shares) * p.CurrentPrice
			}
			if mv <= 0 {
				mv = float64(p.Shares) * p.AvgCost
			}
			if mv > maxPos {
				maxPos = mv
			}
			posValue += mv
			costBasis += float64(p.Shares) * p.AvgCost
		}
		facts.PositionValue = posValue
		facts.PositionCount = len(acct.Positions)
		facts.TotalAssets = acct.Cash + posValue
		if facts.TotalAssets > 0 {
			facts.CashRatio = acct.Cash / facts.TotalAssets
			facts.MaxSinglePositionPct = maxPos / facts.TotalAssets
		}
		facts.UnrealizedPnL = posValue - costBasis
		if costBasis > 0 {
			facts.UnrealizedPnLPct = facts.UnrealizedPnL / costBasis
		}
		if facts.InitialCapital > 0 {
			facts.TotalReturnPct = (facts.TotalAssets - facts.InitialCapital) / facts.InitialCapital
		}
	}

	// 近 30 日成交表现（最近 100 条内，按成交时间过滤）。
	now := time.Now()
	cutoff := now.AddDate(0, 0, -30)
	trades := a.db.RecentTrades(uid, 100)
	var wins, losses float64
	var winCount, lossCount int
	for _, t := range trades {
		if !t.Time.IsZero() && t.Time.Before(cutoff) {
			continue
		}
		facts.Recent30DTrades++
		facts.Recent30DFees += t.Commission + t.StampTax + t.TransferFee
		if strings.EqualFold(t.Side, "sell") {
			facts.Recent30DSells++
			facts.Recent30DRealizedPnL += t.RealizedPnL
			if t.RealizedPnL > 0 {
				wins += t.RealizedPnL
				winCount++
			} else if t.RealizedPnL < 0 {
				losses += math.Abs(t.RealizedPnL)
				lossCount++
			}
		}
	}
	if facts.Recent30DSells > 0 {
		facts.WinRate = float64(winCount) / float64(facts.Recent30DSells)
	}
	if winCount > 0 {
		facts.AvgWin = wins / float64(winCount)
	}
	if lossCount > 0 {
		facts.AvgLoss = losses / float64(lossCount)
	}
	if winCount > 0 && lossCount > 0 {
		facts.ProfitFactor = wins / losses
	} else if winCount > 0 && lossCount == 0 {
		facts.ProfitFactor = 9.99
	}

	// 近30日成交归因按来源/策略拆分，纳入参数自动调优闭环。
	if rep, err := a.db.Attribution(uid, 30); err == nil && rep != nil {
		for i, row := range rep.Summary {
			if i >= 8 {
				break
			}
			facts.Attribution = append(facts.Attribution, paramai.AttributionStat{
				Actor: row.Actor, StrategyID: row.StrategyID, Trades: row.Trades, SellTrades: row.SellTrades,
				WinTrades: row.WinTrades, RealizedPnL: row.RealizedPnL, WinRate: row.WinRate,
			})
		}
	}

	if rt, err := a.autopilot.Runtime(uid); err == nil && rt != nil {
		facts.RuntimeStatus = rt.Status
		facts.DayTrades = rt.DayTrades
		facts.DayAmount = rt.DayAmount
		facts.DayPnL = rt.DayPnl
		facts.ConsecutiveLosses = rt.ConsecutiveLosses
	}

	// 行情判定与最近一份收盘复盘（若已生成）。
	if a.mgr != nil {
		if lp := a.mgr.For(uid); lp != nil {
			rg := lp.RegimeSnapshot()
			facts.MarketState = string(rg.State)
			facts.MarketLabel = rg.Label
			facts.MarketBreadth = rg.Breadth
			facts.MarketScore = rg.Score
			facts.MarketConfidence = rg.Confidence
			facts.MarketDrivers = append([]string(nil), rg.Drivers...)
			if facts.MarketState == "" {
				facts.MarketState = lp.MarketState()
			}
		}
	}
	if reviews := a.db.User(uid).ListDailyReviews(1); len(reviews) > 0 {
		rv := reviews[0]
		facts.ReviewBias = rv.Assessment.Bias
		facts.ReviewRisk = rv.Assessment.RiskLevel
		facts.ReviewSummary = rv.Summary
		if facts.MarketState == "" && facts.ReviewBias != "" {
			facts.MarketState = facts.ReviewBias
		}
	}
	ctx.Facts = facts
	return ctx
}

func factsToMetrics(ctx paramai.Context) map[string]any {
	b, _ := json.Marshal(ctx)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if m == nil {
		m = map[string]any{}
	}
	return m
}

func (a *app) llmForParamAI(uid int64) (client *llm.Client, modelName string, ok bool) {
	if a.mgr == nil {
		return nil, "", false
	}
	l := a.mgr.For(uid)
	if l == nil || !l.LLMEnabled() {
		return nil, "", false
	}
	c := l.LLMClient()
	if c == nil {
		return nil, "", false
	}
	return c, c.Model, true
}

// analyzeParamAI 执行一次参数体检并落库。大模型失败或未配置时回退规则模型。
func (a *app) analyzeParamAI(ctx context.Context, uid int64, trigger string) (*model.ParamAIDecision, error) {
	if a.db == nil || a.autopilot == nil {
		return nil, errors.New("参数 AI 决策服务暂不可用")
	}
	unlock := lockParamAI(uid)
	defer unlock()
	// 上下文取消时尽早退出（LLM 调用由客户端超时控制）。
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}

	pc := a.buildParamAIContext(uid)
	base := paramai.RuleRecommend(pc)
	res := base
	usedModel := ""
	usedLLM := false

	if client, modelName, ok := a.llmForParamAI(uid); ok {
		system, user := paramai.BuildPrompt(pc)
		out, err := runLLMWithRecover(client, system, user)
		if err == nil {
			parsed := paramai.ParseLLMResponse(out, pc)
			res = parsed
			if parsed.Source == "llm" {
				usedModel = modelName
				usedLLM = true
			}
		} else {
			log.Printf("[参数AI决策] 用户%d 大模型分析失败，降级规则: %v", uid, err)
			base.Reasons = append([]string{fmt.Sprintf("大模型分析不可用（%v），已按规则模型生成参数建议", err)}, base.Reasons...)
			res = base
		}
	} else {
		base.Reasons = append([]string{"当前未配置可用大模型，已按规则模型生成参数建议"}, base.Reasons...)
		res = base
	}
	if !usedLLM && res.Source == "llm" {
		res.Source = "rules_fallback"
	}

	now := time.Now()
	prev, _ := a.db.LoadParamAIDecision(uid)
	enabled := true
	appliedVersion := 0
	appliedAt := ""
	if prev != nil {
		enabled = prev.Enabled
		appliedVersion = prev.AppliedVersion
		appliedAt = prev.AppliedAt
	}
	dc := &model.ParamAIDecision{
		UserID:          uid,
		Enabled:         enabled,
		LastAnalyzedDay: now.In(chinaTZ).Format("2006-01-02"),
		LastAnalyzedAt:  now.Format(time.RFC3339),
		NextAnalyzeAt:   nextParamAIAnalyzeAt(now).Format(time.RFC3339),
		Status:          res.Status,
		Source:          res.Source,
		Model:           usedModel,
		Summary:         res.Summary,
		Reasons:         res.Reasons,
		Changes:         res.Changes,
		Suggested:       res.Suggested,
		Metrics:         factsToMetrics(pc),
		CurrentVersion:  pc.Current.Version,
		AppliedVersion:  appliedVersion,
		AppliedAt:       appliedAt,
		UpdatedAt:       now.Format(time.RFC3339),
	}
	if dc.Metrics == nil {
		dc.Metrics = map[string]any{}
	}
	dc.Metrics["trigger"] = trigger
	if err := a.db.SaveParamAIDecision(dc); err != nil {
		return nil, err
	}
	log.Printf("[参数AI决策] 用户%d 体检完成：%s（%s，变化%d项）", uid, dc.Summary, dc.Source, len(dc.Changes))
	return a.paramAIDecisionPayload(uid, dc), nil
}

// runLLMWithRecover 调用模型并捕获 panic，保证单次模型异常不会中断日调度。
func runLLMWithRecover(client *llm.Client, system, user string) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("模型调用异常: %v", r)
		}
	}()
	return client.ChatCompletion(system, user)
}

// paramAIDecisionPayload 返回带 NextAnalyzeAt / Outdated 的视图副本。
func (a *app) paramAIDecisionPayload(uid int64, dc *model.ParamAIDecision) *model.ParamAIDecision {
	if dc == nil {
		dc = paramAIDefaultDecision(uid)
	}
	out := *dc
	out.Reasons = append([]string(nil), dc.Reasons...)
	out.Changes = append([]model.ParamAIChange(nil), dc.Changes...)
	if out.NextAnalyzeAt == "" {
		out.NextAnalyzeAt = nextParamAIAnalyzeAt(time.Now()).Format(time.RFC3339)
	}
	curVer := 0
	if a.autopilot != nil {
		if m, _ := a.autopilot.Mandate(uid); m != nil {
			curVer = m.Version
		}
	}
	if out.LastAnalyzedDay != "" && out.CurrentVersion != curVer {
		out.Outdated = true
	}
	return &out
}

func (a *app) loadParamAIDecision(uid int64) *model.ParamAIDecision {
	dc, err := a.db.LoadParamAIDecision(uid)
	if err != nil || dc == nil {
		return paramAIDefaultDecision(uid)
	}
	return a.paramAIDecisionPayload(uid, dc)
}

func (a *app) paramAIPayload(uid int64) *model.ParamAIDecision {
	return a.loadParamAIDecision(uid)
}

var errParamAIStale = errors.New("当前授权已变更，AI 参数建议已过期，请重新分析后再应用")

// applyParamAI 应用最近一次 AI 参数建议：校验版本一致后保存授权，并标记已应用。
func (a *app) applyParamAI(uid int64) (*model.Mandate, *model.ParamAIDecision, error) {
	unlock := lockParamAI(uid)
	defer unlock()
	dc, err := a.db.LoadParamAIDecision(uid)
	if err != nil {
		return nil, nil, err
	}
	if dc == nil || dc.Suggested == nil {
		return nil, nil, errors.New("尚无 AI 参数建议，请先执行一次分析")
	}
	cur, _ := a.autopilot.Mandate(uid)
	curVer := 0
	if cur != nil {
		curVer = cur.Version
	}
	if dc.CurrentVersion != curVer {
		return nil, nil, errParamAIStale
	}
	saved, err := a.autopilot.SaveMandate(uid, dc.Suggested)
	if err != nil {
		return nil, nil, err
	}
	dc.CurrentVersion = saved.Version
	dc.AppliedVersion = saved.Version
	dc.AppliedAt = time.Now().Format(time.RFC3339)
	dc.Status = "ok"
	dc.Changes = []model.ParamAIChange{}
	if dc.Summary == "" {
		dc.Summary = "已应用 AI 参数建议，当前授权与账户、行情和风险风格匹配。"
	}
	dc.UpdatedAt = time.Now().Format(time.RFC3339)
	if err := a.db.SaveParamAIDecision(dc); err != nil {
		return saved, nil, err
	}
	return saved, a.paramAIDecisionPayload(uid, dc), nil
}

// handleMandateAI GET 查询体检状态；POST action=analyze / apply / enabled。
func (a *app) handleMandateAI(w http.ResponseWriter, r *http.Request) {
	if a.db == nil || a.autopilot == nil {
		writeJSON(w, map[string]any{"error": "参数 AI 决策服务暂不可用"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, map[string]any{"ok": true, "decision": a.paramAIPayload(a.uid)})
	case http.MethodPost:
		var req struct {
			Action  string `json:"action"`
			Enabled *bool  `json:"enabled"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, map[string]any{"error": "参数错误"})
			return
		}
		switch req.Action {
		case "analyze":
			if a.mgr != nil {
				a.mgr.Pin(a.uid)
				defer a.mgr.Unpin(a.uid)
			}
			dc, err := a.analyzeParamAI(r.Context(), a.uid, "manual")
			if err != nil {
				writeJSON(w, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "decision": dc})
		case "apply":
			// 旧版前端的兼容入口；新版界面通过「保存授权」提交 AI 回填值。
			saved, dc, err := a.applyParamAI(a.uid)
			if err != nil {
				code := ""
				if errors.Is(err, errParamAIStale) {
					code = "stale"
				}
				writeJSON(w, map[string]any{"error": err.Error(), "code": code})
				return
			}
			a.recordAudit(a.username, "参数AI决策", fmt.Sprintf("应用AI建议参数，授权版本 v%d", saved.Version))
			writeJSON(w, map[string]any{"ok": true, "mandate": saved, "summary": autopilot.Summary(saved), "decision": dc})
		case "enabled":
			if req.Enabled == nil {
				writeJSON(w, map[string]any{"error": "缺少 enabled 参数"})
				return
			}
			unlock := lockParamAI(a.uid)
			dc, err := a.db.LoadParamAIDecision(a.uid)
			if err != nil {
				unlock()
				writeJSON(w, map[string]any{"error": err.Error()})
				return
			}
			if dc == nil {
				dc = paramAIDefaultDecision(a.uid)
				dc.UpdatedAt = time.Now().Format(time.RFC3339)
			}
			dc.Enabled = *req.Enabled
			if err := a.db.SaveParamAIDecision(dc); err != nil {
				unlock()
				writeJSON(w, map[string]any{"error": err.Error()})
				return
			}
			unlock()
			writeJSON(w, map[string]any{"ok": true, "decision": a.paramAIDecisionPayload(a.uid, dc)})
		default:
			writeJSON(w, map[string]any{"error": "未知操作"})
		}
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// paramAILoop 每日参数体检调度：启动后每分钟检查，08:15 后对当日尚未体检的启用用户执行一次。
func (a *app) paramAILoop(ctx context.Context) {
	a.paramAITick(ctx)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		a.paramAITick(ctx)
	}
}

func (a *app) paramAITick(ctx context.Context) {
	if a.db == nil || a.autopilot == nil {
		return
	}
	nowCST := time.Now().In(chinaTZ)
	if nowCST.Hour()*60+nowCST.Minute() < paramAIDailyMinute {
		return
	}
	if !paramAITickBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer paramAITickBusy.Store(false)
		today := time.Now().In(chinaTZ).Format("2006-01-02")
		for _, u := range a.db.ListMembers() {
			if u.Status != "active" || ctx.Err() != nil {
				continue
			}
			dc, err := a.db.LoadParamAIDecision(u.ID)
			if err != nil {
				continue
			}
			if dc != nil {
				if !dc.Enabled || dc.LastAnalyzedDay == today {
					continue
				}
			} else {
				// 未开启过参数体检且尚未设置授权的用户不自动消耗模型调用；仅对有授权的老用户默认开启。
				if raw, _ := a.db.LoadMandate(u.ID); raw == nil {
					continue
				}
			}
			if a.mgr != nil {
				a.mgr.Pin(u.ID)
			}
			if _, err := a.analyzeParamAI(ctx, u.ID, "daily"); err != nil {
				log.Printf("[参数AI决策] 用户%d 每日体检失败: %v", u.ID, err)
			}
			if a.mgr != nil {
				a.mgr.Unpin(u.ID)
			}
		}
	}()
}
