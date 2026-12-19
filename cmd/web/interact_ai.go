package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"aiguling/pkg/insight"
	"aiguling/pkg/interactai"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

const interactToolResultMaxBytes = 8 << 10

type interactToolRun struct {
	client           *llm.Client
	system           string
	msgs             []llm.Message
	maxRounds        int
	forceFinalPrompt string
	toolNames        []string
	usage            llm.Usage
	rounds           int
}

func llmClientMeta(c *llm.Client) (modelName, provider string) {
	if c == nil {
		return "", ""
	}
	return strings.TrimSpace(c.Model), strings.TrimSpace(c.Provider)
}

// runInteractToolLoop 执行只读工具循环；最后 1 轮不带工具强制收口。
func (a *app) runInteractToolLoop(ctx context.Context, run *interactToolRun, in insight.Input, rep *insight.Report, uid int64, code string) (string, error) {
	rounds := run.maxRounds
	if rounds <= 0 {
		rounds = 1
	}
	var lastContent string
	for round := 0; round < rounds; round++ {
		run.rounds = round + 1
		tools := interactai.AskToolDefs()
		msgs := run.msgs
		if round == rounds-1 {
			tools = nil
			if run.forceFinalPrompt != "" {
				msgs = append(append([]llm.Message{}, msgs...), llm.Message{Role: "user", Content: run.forceFinalPrompt})
			}
		}
		res, err := run.client.ChatWithTools(ctx, run.system, msgs, tools)
		if err != nil {
			return "", err
		}
		run.usage.PromptTokens += res.Usage.PromptTokens
		run.usage.CompletionTokens += res.Usage.CompletionTokens
		if len(res.ToolCalls) == 0 {
			lastContent = strings.TrimSpace(res.Content)
			if lastContent != "" {
				return lastContent, nil
			}
			if round == rounds-1 {
				return "", fmt.Errorf("大模型返回空内容")
			}
			continue
		}
		if round == rounds-1 {
			// 最后一轮本不应该再返回工具调用；若模型仍返回，直接放弃本轮文本。
			return "", fmt.Errorf("大模型在收口轮仍请求工具")
		}
		run.msgs = append(run.msgs, llm.Message{Role: "assistant", Content: res.Content, ToolCalls: res.ToolCalls})
		for _, tc := range res.ToolCalls {
			run.toolNames = append(run.toolNames, tc.Name)
			out := a.execInteractToolTimeout(ctx, tc.Name, tc.Arguments, in, rep, uid, code)
			run.msgs = append(run.msgs, llm.Message{Role: "tool", ToolCallID: tc.ID, Name: tc.Name, Content: out})
		}
	}
	if lastContent != "" {
		return lastContent, nil
	}
	return "", fmt.Errorf("工具调用轮次结束但无最终回答")
}

func (a *app) execInteractToolTimeout(ctx context.Context, name, args string, in insight.Input, rep *insight.Report, uid int64, code string) string {
	ch := make(chan string, 1)
	go func() {
		ch <- a.execInteractTool(ctx, name, args, in, rep, uid, code)
	}()
	select {
	case out := <-ch:
		return clipTextBytes(out, interactToolResultMaxBytes)
	case <-time.After(2 * time.Second):
		return `{"error":"工具执行超时"}`
	case <-ctx.Done():
		return `{"error":"请求已取消"}`
	}
}

// execInteractTool 只读工具集合：不包含任何下单、改参、写库操作。
func (a *app) execInteractTool(ctx context.Context, name, args string, in insight.Input, rep *insight.Report, uid int64, code string) string {
	var p map[string]any
	_ = json.Unmarshal([]byte(args), &p)
	argCode := strings.TrimSpace(iaArgString(p, "code"))
	if argCode == "" {
		argCode = code
	}
	switch name {
	case "get_quote":
		codes := iaArgStrings(p, "codes")
		if len(codes) == 0 && argCode != "" {
			codes = []string{argCode}
		}
		if len(codes) > 8 {
			codes = codes[:8]
		}
		if len(codes) == 0 {
			return `{"error":"缺少股票代码"}`
		}
		out := make([]map[string]any, 0, len(codes))
		var missing []string
		for _, cd := range codes {
			if q, ok := in.Quotes[cd]; ok {
				out = append(out, quoteBrief(q))
			} else {
				missing = append(missing, cd)
			}
		}
		if len(missing) > 0 && a.mgr != nil && a.mgr.Gateway() != nil {
			if qs, err := a.mgr.Gateway().GetQuotes(missing); err == nil {
				for _, cd := range missing {
					if q, ok := qs[cd]; ok {
						out = append(out, quoteBrief(q))
					}
				}
			}
		}
		if len(out) == 0 {
			return `{"error":"未找到对应行情"}`
		}
		return iaJSON(map[string]any{"quotes": out})

	case "get_indicators":
		if argCode == "" {
			return `{"error":"缺少股票代码"}`
		}
		bars := in.Bars[argCode]
		if len(bars) < 5 && a.mgr != nil {
			if l := a.mgr.For(uid); l != nil {
				bars = l.Bars(argCode, 160)
			}
		}
		if len(bars) < 5 {
			return `{"error":"日线数据不足"}`
		}
		return iaJSON(calcIndicators(bars))

	case "get_flow":
		res := map[string]any{"market_flow": in.MarketFlow}
		if argCode != "" {
			res["code"] = argCode
			res["stock_flow"] = in.Flows[argCode]
		}
		return iaJSON(res)

	case "get_portfolio":
		positions := make([]map[string]any, 0, len(in.Positions))
		for _, pos := range in.Positions {
			positions = append(positions, map[string]any{
				"code": pos.Code, "name": pos.Name, "shares": pos.Shares,
				"avg_cost": pos.AvgCost, "current_price": pos.CurrentPrice, "profit_pct": pos.ProfitPct,
			})
		}
		return iaJSON(map[string]any{
			"cash": in.Cash, "equity": in.Equity, "mode": in.Mode, "strategy": in.Strategy,
			"regime": in.Regime, "autopilot": in.Autopilot, "position_count": len(positions), "positions": positions,
		})

	case "get_decisions":
		return iaJSON(map[string]any{
			"last_decisions": clipAnyJSON(in.Decisions, 2600),
			"rejects":        clipAnyJSON(in.Rejects, 1200),
			"candidates":     clipAnyJSON(in.Candidates, 1800),
			"holdings":       clipAnyJSON(in.Holdings, 1800),
		})

	case "get_forecast":
		if argCode == "" {
			return `{"error":"缺少股票代码"}`
		}
		if rep != nil && rep.Forecast != nil && rep.Forecast.Code == argCode {
			return iaJSON(rep.Forecast)
		}
		local := in
		if _, ok := local.Bars[argCode]; !ok && a.mgr != nil {
			if l := a.mgr.For(uid); l != nil {
				local.Bars = make(map[string][]model.Bar, len(in.Bars)+1)
				for k, v := range in.Bars {
					local.Bars[k] = v
				}
				local.Bars[argCode] = l.Bars(argCode, 160)
			}
		}
		if len(local.Bars[argCode]) < 21 {
			return `{"error":"日线不足 21 根，无法给出条件预测"}`
		}
		f := insight.ForecastFor(local, argCode)
		return iaJSON(f)

	case "get_news":
		if a.newsCache == nil || a.newsBuilder == nil {
			return `{"error":"资讯服务未启用"}`
		}
		kw := strings.ToLower(strings.TrimSpace(iaArgString(p, "keyword")))
		if kw == "" {
			kw = strings.ToLower(strings.TrimSpace(code))
		}
		limit := iaArgInt(p, "limit", 5)
		if limit <= 0 {
			limit = 5
		}
		if limit > 10 {
			limit = 10
		}
		feed := a.newsSnapshot(ctx, false)
		items := make([]map[string]any, 0, limit)
		for _, it := range feed.Items {
			if kw != "" && !newsItemMatch(it, kw) {
				continue
			}
			items = append(items, map[string]any{
				"title":   interactai.TruncateRunes(it.Title, 90),
				"summary": interactai.TruncateRunes(it.Summary, 120),
				"source":  it.Source,
				"time":    it.Time,
			})
			if len(items) >= limit {
				break
			}
		}
		return iaJSON(map[string]any{"keyword": kw, "items": items})

	case "get_sector":
		if argCode == "" {
			return `{"error":"缺少股票代码"}`
		}
		sector := ""
		if a.mgr != nil {
			if l := a.mgr.For(uid); l != nil {
				sector = strings.TrimSpace(l.SectorOf(argCode))
			}
		}
		name := ""
		if q, ok := in.Quotes[argCode]; ok {
			name = q.Name
		}
		related := make([]map[string]any, 0, 8)
		if sector != "" && a.mgr != nil {
			if l := a.mgr.For(uid); l != nil {
				for cd, q := range in.Quotes {
					if cd == argCode {
						continue
					}
					if strings.TrimSpace(l.SectorOf(cd)) == sector {
						related = append(related, map[string]any{"code": cd, "name": q.Name, "change_pct": q.ChangePct})
						if len(related) >= 8 {
							break
						}
					}
				}
			}
		}
		return iaJSON(map[string]any{"code": argCode, "name": name, "sector": sector, "related_quotes": related})
	}
	return `{"error":"unknown tool"}`
}

func quoteBrief(q model.Stock) map[string]any {
	return map[string]any{
		"code": q.Code, "name": q.Name, "price": q.Price, "change_pct": q.ChangePct,
		"open": q.Open, "high": q.High, "low": q.Low, "prev_close": q.PrevClose,
		"volume": q.Volume, "amount": q.Amount, "limit_up": q.LimitUp, "limit_down": q.LimitDown,
	}
}

func newsItemMatch(it model.NewsItem, kw string) bool {
	if strings.Contains(strings.ToLower(it.Title), kw) || strings.Contains(strings.ToLower(it.Summary), kw) {
		return true
	}
	for _, st := range it.RelatedStocks {
		if strings.Contains(strings.ToLower(st.Code), kw) || strings.Contains(strings.ToLower(st.Name), kw) {
			return true
		}
	}
	for _, tag := range it.Tags {
		if strings.Contains(strings.ToLower(tag), kw) {
			return true
		}
	}
	return false
}

func calcIndicators(bars []model.Bar) map[string]any {
	closes := make([]float64, 0, len(bars))
	for _, b := range bars {
		closes = append(closes, b.Close)
	}
	n := len(closes)
	price := closes[n-1]
	ma := func(k int) float64 { return iaMA(closes, k) }
	rsi := iaRSI14(closes)
	atr := iaATR14(bars)
	ret := func(k int) float64 {
		if n <= k || closes[n-1-k] <= 0 {
			return 0
		}
		return (price/closes[n-1-k] - 1) * 100
	}
	out := map[string]any{
		"code_date": bars[n-1].Date, "close": price,
		"ma5": iaRound2(ma(5)), "ma20": iaRound2(ma(20)), "ma60": iaRound2(ma(60)),
		"rsi14": iaRound2(rsi), "atr14": iaRound2(atr),
		"ret5_pct": iaRound2(ret(5)), "ret20_pct": iaRound2(ret(20)),
	}
	if price > 0 {
		out["atr_pct"] = iaRound2(atr / price * 100)
	}
	return out
}

func iaMA(closes []float64, k int) float64 {
	if k <= 0 || len(closes) < k {
		return 0
	}
	s := 0.0
	for _, c := range closes[len(closes)-k:] {
		s += c
	}
	return s / float64(k)
}

func iaRSI14(closes []float64) float64 {
	if len(closes) < 15 {
		return 50
	}
	gain, loss := 0.0, 0.0
	for i := len(closes) - 14; i < len(closes); i++ {
		d := closes[i] - closes[i-1]
		if d > 0 {
			gain += d
		} else {
			loss -= d
		}
	}
	if loss == 0 {
		if gain == 0 {
			return 50
		}
		return 100
	}
	rs := gain / loss
	return 100 - 100/(1+rs)
}

func iaATR14(bars []model.Bar) float64 {
	if len(bars) < 2 {
		return 0
	}
	start := len(bars) - 14
	if start < 1 {
		start = 1
	}
	sum, cnt := 0.0, 0
	for i := start; i < len(bars); i++ {
		prev := bars[i-1].Close
		tr := math.Max(bars[i].High-bars[i].Low, math.Max(math.Abs(bars[i].High-prev), math.Abs(bars[i].Low-prev)))
		sum += tr
		cnt++
	}
	if cnt == 0 {
		return 0
	}
	return sum / float64(cnt)
}

func iaRound2(v float64) float64 { return math.Round(v*100) / 100 }

func iaArgString(p map[string]any, k string) string {
	if v, ok := p[k].(string); ok {
		return v
	}
	return ""
}

func iaArgStrings(p map[string]any, k string) []string {
	var out []string
	if arr, ok := p[k].([]any); ok {
		for _, v := range arr {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	}
	return out
}

func iaArgInt(p map[string]any, k string, def int) int {
	switch v := p[k].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return def
}

func iaJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"序列化失败"}`
	}
	return clipTextBytes(string(b), interactToolResultMaxBytes)
}

func clipAnyJSON(v any, maxBytes int) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`null`)
	}
	s := clipTextBytes(string(b), maxBytes)
	if !json.Valid([]byte(s)) {
		b2, _ := json.Marshal(s)
		return json.RawMessage(b2)
	}
	return json.RawMessage(s)
}

func clipTextBytes(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// interactFacts 构造问盘面/条件预测共享的精简事实 JSON。
func interactFacts(rep *insight.Report, extra map[string]any) string {
	if rep == nil {
		return "{}"
	}
	facts := map[string]any{
		"generated_at": rep.GeneratedAt,
		"regime":       rep.Regime,
		"strategy":     rep.Strategy,
		"mode":         rep.Mode,
		"autopilot":    rep.Autopilot,
		"equity":       rep.Equity,
		"cash":         rep.Cash,
		"position_pct": rep.PositionPct,
		"as_of":        rep.AsOf,
		"stale":        rep.Stale,
		"trading":      rep.Trading,
		"pulse":        rep.Pulse,
		"ops":          limitSlice(rep.Ops, 6),
		"watch":        limitSlice(rep.Watch, 8),
		"rejects":      limitSlice(rep.Rejects, 6),
		"idle":         rep.Idle,
	}
	if rep.Forecast != nil {
		facts["forecast"] = rep.Forecast
	}
	for k, v := range extra {
		facts[k] = v
	}
	b, err := json.Marshal(facts)
	if err != nil {
		return "{}"
	}
	return clipTextBytes(string(b), 12000)
}

func limitSlice[T any](in []T, max int) []T {
	if max <= 0 || len(in) <= max {
		return in
	}
	return in[:max]
}

func interactInputHash(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:24]
}

func (a *app) recordInteractAI(uid int64, run store.InteractAIRun) {
	if a == nil || a.db == nil {
		return
	}
	run.UserID = uid
	_ = a.db.AddInteractAIRun(run)
}
