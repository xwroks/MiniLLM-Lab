package main

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/insight"
	"aiguling/pkg/interactai"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

const interactForecastCacheTTL = 10 * time.Minute

type interactForecastCacheEntry struct {
	view      interactForecastAIView
	expiresAt time.Time
}

var interactForecastCache = struct {
	mu sync.Mutex
	m  map[string]interactForecastCacheEntry
}{m: map[string]interactForecastCacheEntry{}}

// interactForecastAIView 是大模型情景解读的 API 视图；不包含任何概率或关键价位字段。
type interactForecastAIView struct {
	Available      bool                          `json:"available"`
	Reason         string                        `json:"reason,omitempty"`
	ModelName      string                        `json:"model_name,omitempty"`
	GeneratedAt    string                        `json:"generated_at,omitempty"`
	Summary        string                        `json:"summary,omitempty"`
	Agreement      string                        `json:"agreement,omitempty"`
	Scenarios      *interactai.ForecastScenarios `json:"scenarios,omitempty"`
	Risks          []string                      `json:"risks,omitempty"`
	DataGaps       []string                      `json:"data_gaps,omitempty"`
	ConfidenceNote string                        `json:"confidence_note,omitempty"`
}

type interactForecastResp struct {
	Quant       *insight.Forecast      `json:"quant"`
	AI          interactForecastAIView `json:"ai"`
	Source      string                 `json:"source"`
	ModelName   string                 `json:"model_name"`
	Cached      bool                   `json:"cached"`
	GeneratedAt string                 `json:"generated_at"`
}

var forecastProbClaimRe = regexp.MustCompile(`(上涨|下跌|震荡|方向)概率[^0-9]{0,8}[0-9]|概率[^0-9]{0,4}[0-9]+(?:\.[0-9]+)?\s*%`)

func forecastAITextHasProbClaim(ai *interactai.ForecastAI) bool {
	if ai == nil {
		return false
	}
	parts := []string{ai.Summary, ai.ConfidenceNote,
		ai.Scenarios.Up.Trigger, ai.Scenarios.Up.Watch, ai.Scenarios.Up.Target, ai.Scenarios.Up.Invalidation,
		ai.Scenarios.Flat.Trigger, ai.Scenarios.Flat.Watch, ai.Scenarios.Flat.Target, ai.Scenarios.Flat.Invalidation,
		ai.Scenarios.Down.Trigger, ai.Scenarios.Down.Watch, ai.Scenarios.Down.Target, ai.Scenarios.Down.Invalidation}
	parts = append(parts, ai.Risks...)
	parts = append(parts, ai.DataGaps...)
	for _, s := range parts {
		if forecastProbClaimRe.MatchString(s) {
			return true
		}
	}
	return false
}

func interactForecastNewsBrief(a *app, code, name string) []map[string]any {
	if a == nil || a.newsCache == nil {
		return nil
	}
	keys := make([]string, 0, 2)
	if strings.TrimSpace(code) != "" {
		keys = append(keys, strings.ToLower(strings.TrimSpace(code)))
	}
	if strings.TrimSpace(name) != "" {
		keys = append(keys, strings.ToLower(strings.TrimSpace(name)))
	}
	if len(keys) == 0 {
		return nil
	}
	a.newsCache.mu.Lock()
	items := append([]model.NewsItem(nil), a.newsCache.feed.Items...)
	a.newsCache.mu.Unlock()
	out := make([]map[string]any, 0, 5)
	for _, it := range items {
		matched := false
		for _, k := range keys {
			if newsItemMatch(it, k) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		out = append(out, map[string]any{
			"title": interactai.TruncateRunes(it.Title, 90), "summary": interactai.TruncateRunes(it.Summary, 120),
			"source": it.Source, "time": it.Time,
		})
		if len(out) >= 5 {
			break
		}
	}
	return out
}

// handleInteractForecastAI 条件预测 AI 情景解读：量化结果独立返回，AI 失败仅降级 ai 区域。
func (a *app) handleInteractForecastAI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "请求格式错误"})
		return
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		writeJSON(w, map[string]any{"error": "缺少股票代码"})
		return
	}
	if len(code) > 16 {
		writeJSON(w, map[string]any{"error": "股票代码过长"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	in, rep := a.interactInput(ctx, a.uid, code)
	if rep == nil {
		writeJSON(w, map[string]any{"error": "用户引擎未运行"})
		return
	}
	quant := rep.Forecast
	if quant == nil || quant.Code != code {
		quant = insight.ForecastFor(in, code)
	}
	nowStr := time.Now().Format("2006-01-02 15:04:05")
	resp := interactForecastResp{Quant: quant, Source: "rule", GeneratedAt: nowStr}
	if quant == nil {
		resp.AI = interactForecastAIView{Available: false, Reason: "无法生成量化条件预测"}
		writeJSON(w, resp)
		return
	}
	if quant.DataQuality.Level == "不足" || len(in.Bars[code]) < 21 {
		resp.AI = interactForecastAIView{Available: false, Reason: "量化样本不足（日线少于 21 根），未调用大模型"}
		writeJSON(w, resp)
		return
	}
	var position any
	for _, p := range in.Positions {
		if p.Code == code {
			position = map[string]any{
				"code": p.Code, "name": p.Name, "shares": p.Shares, "avg_cost": p.AvgCost,
				"current_price": p.CurrentPrice, "profit_pct": p.ProfitPct,
			}
			break
		}
	}
	newsBrief := interactForecastNewsBrief(a, code, quant.Name)
	quantBrief := map[string]any{
		"code": quant.Code, "name": quant.Name, "price": round2(quant.Price), "change_pct": round2(quant.ChangePct),
		"up": quant.Up, "flat": quant.Flat, "down": quant.Down,
		"support": round2(quant.Support), "resistance": round2(quant.Resistance), "stop": round2(quant.Stop), "rr": round2(quant.RR),
		"confidence": quant.Confidence, "as_of": quant.AsOf, "factors": quant.Factors,
		"flow": quant.Flow, "data_quality": quant.DataQuality, "invalidate": quant.Invalidate,
	}
	p := rep.Pulse
	factsObj := map[string]any{
		"as_of": rep.AsOf, "stale": rep.Stale, "trading": rep.Trading,
		"regime": rep.Regime, "strategy": rep.Strategy, "mode": rep.Mode,
		"equity": rep.Equity, "cash": rep.Cash, "position_pct": rep.PositionPct,
		"market": map[string]any{
			"mood": p.Mood, "mood_label": p.MoodLabel, "up": p.Up, "down": p.Down, "flat": p.Flat,
			"limit_up": p.LimitUp, "limit_down": p.LimitDown, "amount": p.Amount, "verdict": p.Verdict,
		},
		"focus_code": code, "quant": quantBrief, "position": position, "news": newsBrief,
	}
	factsBytes, _ := json.Marshal(factsObj)
	facts := clipTextBytes(string(factsBytes), 6000)
	inputHash := interactInputHash(interactai.ForecastPromptVersion, code, facts)
	// 缓存键只使用稳定输入（量化结果、持仓、资讯），不包含生成时间，保证 10 分钟内可命中。
	cacheHash := interactInputHash(code, iaJSON(quant), iaJSON(position), iaJSON(newsBrief))
	cacheKey := interactInputHash(strings.TrimSpace(strings.Join([]string{iaInt64(a.uid), code, cacheHash}, "|")))
	now := time.Now()
	interactForecastCache.mu.Lock()
	if ent, ok := interactForecastCache.m[cacheKey]; ok && now.Before(ent.expiresAt) {
		view := ent.view
		interactForecastCache.mu.Unlock()
		resp.AI = view
		resp.Cached = true
		resp.ModelName = view.ModelName
		if view.Available {
			resp.Source = "llm"
		}
		writeJSON(w, resp)
		return
	}
	interactForecastCache.mu.Unlock()

	fallback := func(reason string, meta store.InteractAIRun) {
		meta.Kind = "forecast"
		meta.Code = code
		meta.PromptVersion = interactai.ForecastPromptVersion
		meta.InputHash = inputHash
		meta.Source = "rule"
		if meta.ValidationState == "" {
			meta.ValidationState = "fallback"
		}
		if meta.Error == "" {
			meta.Error = reason
		}
		meta.ResultJSON = iaJSON(map[string]any{"available": false, "reason": reason})
		a.recordInteractAI(a.uid, meta)
		resp.AI = interactForecastAIView{Available: false, Reason: reason}
		writeJSON(w, resp)
	}
	c := a.currentLLMClient()
	if c == nil {
		fallback("未配置可用大模型", store.InteractAIRun{})
		return
	}
	modelName, provider := llmClientMeta(c)
	started := time.Now()
	meta := store.InteractAIRun{Model: modelName, Provider: provider}
	msgs := []llm.Message{{Role: "user", Content: interactai.ForecastUserPrompt(facts)}}
	run := &interactToolRun{
		client: c, system: interactai.ForecastSystemPrompt(), msgs: msgs, maxRounds: 1,
		forceFinalPrompt: "请立即基于已有信息只输出严格 JSON 对象，不要调用工具、不要 Markdown 代码围栏。",
	}
	raw, err := a.runInteractToolLoop(ctx, run, in, rep, a.uid, code)
	meta.PromptTokens = run.usage.PromptTokens
	meta.CompletionTokens = run.usage.CompletionTokens
	meta.LatencyMS = time.Since(started).Milliseconds()
	var parsed *interactai.ForecastAI
	if err == nil {
		parsed, err = interactai.ParseForecastAI(raw)
	}
	if err == nil && forecastAITextHasProbClaim(parsed) {
		err = &forecastValidationError{msg: "大模型输出了新的概率数字，已拒绝（概率由量化引擎独占）"}
	}
	if err != nil {
		meta.ValidationState = "invalid"
		meta.Error = interactai.TruncateRunes(err.Error(), 180)
		fallback("AI 情景解读不可用："+interactai.TruncateRunes(err.Error(), 100), meta)
		return
	}
	view := interactForecastAIView{
		Available: true, ModelName: modelName, GeneratedAt: nowStr,
		Summary: parsed.Summary, Agreement: parsed.Agreement, Scenarios: &parsed.Scenarios,
		Risks: parsed.Risks, DataGaps: parsed.DataGaps, ConfidenceNote: parsed.ConfidenceNote,
	}
	meta.ValidationState = "ok"
	meta.Source = "llm"
	meta.ResultJSON = iaJSON(view)
	a.recordInteractAI(a.uid, meta)
	interactForecastCache.mu.Lock()
	interactForecastCache.m[cacheKey] = interactForecastCacheEntry{view: view, expiresAt: now.Add(interactForecastCacheTTL)}
	// 顺手清理过期项，防止缓存无限增长。
	for k, ent := range interactForecastCache.m {
		if now.After(ent.expiresAt) {
			delete(interactForecastCache.m, k)
		}
	}
	interactForecastCache.mu.Unlock()
	resp.AI = view
	resp.Source = "llm"
	resp.ModelName = modelName
	writeJSON(w, resp)
}

type forecastValidationError struct{ msg string }

func (e *forecastValidationError) Error() string { return e.msg }

func iaInt64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
