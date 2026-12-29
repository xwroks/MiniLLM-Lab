package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/paramai"
)

// param_ai.go 实现授权弹窗的“重新分析”：
// 综合当前账户、持仓、近30日交易表现、连续亏损、市场状态、上一份复盘与风险风格，
// 由大模型给出整套授权参数建议；大模型不可用时按规则基线兜底。
// 分析结果仅用于回填表单，由用户确认后通过“保存授权”生效，不落库、不自动应用。

var paramAIUserLocks sync.Map

func lockParamAI(uid int64) func() {
	v, _ := paramAIUserLocks.LoadOrStore(uid, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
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

// analyzeParamAI 执行一次参数分析，返回建议参数供前端回填表单。大模型失败或未配置时回退规则模型。
func (a *app) analyzeParamAI(ctx context.Context, uid int64) (paramai.Result, error) {
	if a.db == nil || a.autopilot == nil {
		return paramai.Result{}, errors.New("参数 AI 分析服务暂不可用")
	}
	unlock := lockParamAI(uid)
	defer unlock()
	// 上下文取消时尽早退出（LLM 调用由客户端超时控制）。
	if ctx != nil && ctx.Err() != nil {
		return paramai.Result{}, ctx.Err()
	}

	pc := a.buildParamAIContext(uid)
	base := paramai.RuleRecommend(pc)
	res := base
	usedLLM := false

	if client, _, ok := a.llmForParamAI(uid); ok {
		system, user := paramai.BuildPrompt(pc)
		out, err := runLLMWithRecover(client, system, user)
		if err == nil {
			parsed := paramai.ParseLLMResponse(out, pc)
			res = parsed
			if parsed.Source == "llm" {
				usedLLM = true
			}
		} else {
			log.Printf("[参数AI分析] 用户%d 大模型分析失败，降级规则: %v", uid, err)
			base.Reasons = append([]string{fmt.Sprintf("大模型分析不可用（%v），已按规则模型生成参数建议", err)}, base.Reasons...)
			res = base
		}
	} else {
		base.Reasons = append([]string{"当前未配置可用大模型，已按规则模型生成参数建议"}, base.Reasons...)
		res = base
	}
	if !usedLLM {
		if res.Source == "llm" {
			res.Source = "rules_fallback"
		}
		reason := ""
		if len(res.Reasons) > 0 {
			reason = res.Reasons[0]
		}
		log.Printf("[参数AI分析] 用户%d 使用规则回退：%s", uid, reason)
	}
	if res.Reasons == nil {
		res.Reasons = []string{}
	}
	if res.Changes == nil {
		res.Changes = []model.ParamAIChange{}
	}
	log.Printf("[参数AI分析] 用户%d 分析完成：%s（%s，变化%d项）", uid, res.Summary, res.Source, len(res.Changes))
	return res, nil
}

// runLLMWithRecover 调用模型并捕获 panic，保证单次模型异常不会中断接口请求。
func runLLMWithRecover(client *llm.Client, system, user string) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("模型调用异常: %v", r)
		}
	}()
	return client.ChatCompletion(system, user)
}

// handleMandateAI POST action=analyze：按当前账户与行情生成授权参数建议，供弹窗回填。
func (a *app) handleMandateAI(w http.ResponseWriter, r *http.Request) {
	if a.db == nil || a.autopilot == nil {
		writeJSON(w, map[string]any{"error": "参数 AI 分析服务暂不可用"})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Action string `json:"action"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	if req.Action != "analyze" {
		writeJSON(w, map[string]any{"error": "未知操作"})
		return
	}
	if a.mgr != nil {
		a.mgr.Pin(a.uid)
		defer a.mgr.Unpin(a.uid)
	}
	res, err := a.analyzeParamAI(r.Context(), a.uid)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "decision": res})
}
