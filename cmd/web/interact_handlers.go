package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/insight"
	"aiguling/pkg/interactai"
	"aiguling/pkg/llm"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// handleInteract 交互页数据：市场脉搏 + 操作解释 + 候选观察 + 可选个股条件预测。
func (a *app) handleInteract(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	rep := a.buildInteract(ctx, a.uid, code)
	if rep == nil {
		writeJSON(w, map[string]any{"error": "用户引擎未运行，无法读取账户与决策"})
		return
	}
	writeJSON(w, rep)
}

// handleInteractAsk 交互问答：大模型 + 只读工具 + 多轮上下文 + 校验降级。
func (a *app) handleInteractAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !interactAskLimiter.allow(a.uid, 5*time.Second) {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "提问过于频繁，请稍后再试", "code": 429})
		return
	}
	var req struct {
		Question string                      `json:"question"`
		Code     string                      `json:"code"`
		History  []interactai.HistoryMessage `json:"history"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "请求格式错误"})
		return
	}
	q := strings.TrimSpace(req.Question)
	if q == "" {
		writeJSON(w, map[string]any{"error": "问题不能为空"})
		return
	}
	if len([]rune(q)) > 500 {
		writeJSON(w, map[string]any{"error": "问题过长，请控制在 500 字以内"})
		return
	}
	history := interactai.NormalizeHistory(req.History)
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	code := pickCode(r, req.Code)
	in, rep := a.interactInput(ctx, a.uid, code)
	if rep == nil {
		writeJSON(w, map[string]any{"error": "用户引擎未运行"})
		return
	}
	facts := interactFacts(rep, map[string]any{"focus_code": code})
	inputHash := interactInputHash(code, q, facts)
	started := time.Now()
	fallback := func(reason string, src string, meta store.InteractAIRun) {
		ans := insight.AnswerRule(q, in, code)
		meta.Kind = "ask"
		meta.Code = code
		meta.PromptVersion = interactai.AskPromptVersion
		meta.InputHash = inputHash
		meta.Source = "rule"
		meta.ValidationState = "fallback"
		meta.Error = reason
		meta.LatencyMS = time.Since(started).Milliseconds()
		meta.ResultJSON = iaJSON(map[string]any{"answer": ans, "fallback_reason": reason})
		a.recordInteractAI(a.uid, meta)
		writeJSON(w, map[string]any{
			"answer": ans, "source": "rule", "model_name": meta.Model,
			"fallback_reason": reason, "refs": []string{},
			"generated_at": rep.GeneratedAt, "forecast": rep.Forecast,
		})
	}
	c := a.currentLLMClient()
	if c == nil {
		fallback("未配置可用大模型", "rule", store.InteractAIRun{})
		return
	}
	modelName, provider := llmClientMeta(c)
	meta := store.InteractAIRun{Model: modelName, Provider: provider}
	msgs := make([]llm.Message, 0, len(history)+1)
	for _, h := range history {
		msgs = append(msgs, llm.Message{Role: h.Role, Content: h.Content})
	}
	msgs = append(msgs, llm.Message{Role: "user", Content: interactai.AskUserPrompt(q, code, facts)})
	run := &interactToolRun{
		client: c, system: interactai.AskSystemPrompt(), msgs: msgs, maxRounds: 3,
		forceFinalPrompt: "工具调用预算已用完。请立即基于已获得的信息直接回答用户问题，不要再请求工具。",
	}
	ans, err := a.runInteractToolLoop(ctx, run, in, rep, a.uid, code)
	levels := map[string]float64{}
	if rep.Forecast != nil {
		levels["现价"] = rep.Forecast.Price
		levels["支撑"] = rep.Forecast.Support
		levels["压力"] = rep.Forecast.Resistance
		levels["止损"] = rep.Forecast.Stop
	}
	if err == nil {
		err = interactai.ValidateAnswer(ans)
	}
	if err == nil {
		err = interactai.ValidatePriceClaims(ans, levels)
	}
	if err != nil && run.rounds > 0 {
		// 一次无工具纠错重试：只修正格式/关键价位，不允许继续查工具拖延。
		fixMsgs := append([]llm.Message{}, run.msgs...)
		if strings.TrimSpace(ans) != "" {
			fixMsgs = append(fixMsgs, llm.Message{Role: "assistant", Content: interactai.TruncateRunes(ans, 1200)})
		}
		fixMsgs = append(fixMsgs, llm.Message{Role: "user", Content: "上一次回答未通过校验：" + err.Error() +
			"。请基于同一份事实重新直接回答，不要调用工具；关键价位必须与系统量化值一致，300 字以内。"})
		if res2, err2 := c.ChatWithTools(ctx, interactai.AskSystemPrompt(), fixMsgs, nil); err2 == nil {
			run.usage.PromptTokens += res2.Usage.PromptTokens
			run.usage.CompletionTokens += res2.Usage.CompletionTokens
			ans2 := strings.TrimSpace(res2.Content)
			if errV := interactai.ValidateAnswer(ans2); errV == nil {
				if errP := interactai.ValidatePriceClaims(ans2, levels); errP == nil {
					ans, err = ans2, nil
				} else {
					err = errP
				}
			} else {
				err = errV
			}
		}
	}
	meta.PromptTokens = run.usage.PromptTokens
	meta.CompletionTokens = run.usage.CompletionTokens
	meta.LatencyMS = time.Since(started).Milliseconds()
	if err != nil {
		fallback(interactai.TruncateRunes(err.Error(), 120), "rule", meta)
		return
	}
	refs := uniqueStrings(run.toolNames)
	meta.Kind = "ask"
	meta.Code = code
	meta.PromptVersion = interactai.AskPromptVersion
	meta.InputHash = inputHash
	meta.Source = "llm"
	meta.ValidationState = "ok"
	meta.ResultJSON = iaJSON(map[string]any{"answer": ans, "refs": refs, "rounds": run.rounds})
	a.recordInteractAI(a.uid, meta)
	writeJSON(w, map[string]any{
		"answer": ans, "source": "llm", "model_name": modelName, "refs": refs,
		"generated_at": rep.GeneratedAt, "forecast": rep.Forecast,
	})
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func pickCode(r *http.Request, body string) string {
	if c := strings.TrimSpace(body); c != "" {
		return c
	}
	return strings.TrimSpace(r.URL.Query().Get("code"))
}

// buildInteract 是对外与内部共用的入口。
func (a *app) buildInteract(ctx context.Context, uid int64, code string) *insight.Report {
	_, rep := a.interactInput(ctx, uid, code)
	return rep
}

// interactInput 收集事实并生成报告，同时返回事实本身供规则问答使用。
func (a *app) interactInput(ctx context.Context, uid int64, code string) (insight.Input, *insight.Report) {
	in := insight.Input{Now: time.Now(), Quotes: map[string]model.Stock{},
		Flows: map[string]*insight.FlowView{}, Bars: map[string][]model.Bar{}}
	l := a.mgr.For(uid)
	if l == nil {
		return in, nil
	}
	acct := l.AccountCopy()
	if acct != nil {
		in.Positions = acct.Positions
		in.Cash = acct.Cash
		in.Equity = acct.TotalAssets()
	}
	in.Mode = l.Mode()
	in.Strategy = l.StrategyName()
	in.Regime = l.RegimeSnapshot().Legacy()
	in.Trading = a.tradingOpen()
	in.Decisions = l.LastDecisions()
	in.Rejects = l.LastRejects()
	in.Candidates = l.LastCandidates()
	in.Holdings = l.LastHoldings()
	if a.autopilot != nil {
		if rt, err := a.autopilot.Runtime(uid); err == nil && rt != nil {
			in.Autopilot = rt.Status
		}
	}

	gw := a.mgr.Gateway()
	quotes, _ := gw.GetQuotes(a.effectivePool())
	in.Quotes = quotes

	if a.market != nil {
		snap := a.market.CachedSnapshot()
		// 缓存为空或涨跌家数还没算出来时，主动构建一次快照；失败就按“无数据”展示。
		if snap == nil || snap.Breadth.Up+snap.Breadth.Down+snap.Breadth.Flat == 0 {
			if s, err := a.market.Snapshot(ctx); err == nil && s != nil {
				snap = s
			}
		}
		if snap != nil {
			in.Stale = snap.Stale
			in.AsOf = snap.AsOf
			in.Breadth = insight.Breadth{Up: snap.Breadth.Up, Down: snap.Breadth.Down, Flat: snap.Breadth.Flat,
				LimitUp: snap.Breadth.LimitUp, LimitDown: snap.Breadth.LimitDown, MedianPct: snap.Breadth.MedianPct}
			in.Liquidity = insight.Liquidity{Amount: snap.Liquidity.Amount, PrevAmount: snap.Liquidity.PrevAmount, Ratio: snap.Liquidity.Ratio}
			if mf := a.market.MarketFlow(ctx, snap.Liquidity.Amount); mf != nil {
				in.MarketFlow = toFlowView(mf)
			} else if snap.Flow.Main != 0 || snap.Flow.MainRatio != 0 {
				// 全市场资金接口不可用时，退回快照内已汇总的分档资金。
				in.MarketFlow = toFlowView(&snap.Flow)
			}
			seen := map[string]bool{}
			for _, p := range in.Positions {
				seen[p.Code] = true
			}
			extra := 0
			for _, c := range in.Candidates {
				if extra >= 6 {
					break
				}
				if seen[c.Code] {
					continue
				}
				seen[c.Code] = true
				extra++
			}
			for cd := range seen {
				var cached *marketboard.FundFlow
				amount := 0.0
				if st, ok := snap.ByCode[cd]; ok && st != nil {
					cached = st.Flow
					amount = st.Amount
				}
				if f := a.market.StockFlow(ctx, cd, amount, cached); f != nil {
					in.Flows[cd] = toFlowView(f)
				}
			}
		}
	}
	for _, p := range in.Positions {
		in.Bars[p.Code] = l.Bars(p.Code, 160)
	}
	if code != "" {
		if _, ok := in.Bars[code]; !ok {
			in.Bars[code] = l.Bars(code, 160)
		}
	}
	a.fillSnapshotFallback(&in)
	rep := insight.Build(in, code)
	return in, rep
}

// fillSnapshotFallback 用库内日快照补上快照对象缺失的涨跌家数与上一交易日成交额，
// 避免成交额环比恒为 0、情绪分被“无数据”拉回中位。
func (a *app) fillSnapshotFallback(in *insight.Input) {
	db := a.db.DB()
	if db == nil {
		return
	}
	type dayAmt struct {
		date string
		amt  float64
		up, down, flat, lu, ld int
	}
	type dailyStat struct {
		Date        string  `json:"date"`
		Up          int     `json:"up"`
		Down        int     `json:"down"`
		Flat        int     `json:"flat"`
		LimitUp     int     `json:"limit_up"`
		LimitDown   int     `json:"limit_down"`
		Amount      float64 `json:"amount"`
	}
	var days []dayAmt
	rows, err := db.Query(`SELECT bucket_date,COALESCE(data_json,'{}') FROM app_state WHERE namespace='read.market_daily' AND owner_id=0 AND ref_key='' AND item_key='' ORDER BY bucket_date DESC LIMIT 2`)
	if err == nil {
		for rows.Next() {
			var date, raw string
			if rows.Scan(&date, &raw) == nil {
				var st dailyStat
				_ = json.Unmarshal([]byte(raw), &st)
				days = append(days, dayAmt{date: date, amt: st.Amount, up: st.Up, down: st.Down, flat: st.Flat, lu: st.LimitUp, ld: st.LimitDown})
			}
		}
		_ = rows.Close()
	}
	if len(days) == 0 {
		rows, err = db.Query(`SELECT trade_date, COALESCE(SUM(amount),0) FROM market_daily GROUP BY trade_date ORDER BY trade_date DESC LIMIT 2`)
		if err == nil {
			for rows.Next() {
				var d dayAmt
				if rows.Scan(&d.date, &d.amt) == nil {
					days = append(days, d)
				}
			}
			_ = rows.Close()
		}
	}
	if len(days) == 0 {
		return
	}
	if in.Liquidity.PrevAmount <= 0 && len(days) >= 2 && days[0].amt > 0 {
		in.Liquidity.PrevAmount = days[1].amt
		if in.Liquidity.Amount > 0 {
			in.Liquidity.Ratio = in.Liquidity.Amount / days[1].amt
		}
	}
	if in.Breadth.Up+in.Breadth.Down+in.Breadth.Flat == 0 {
		up := sql.NullInt64{Int64: int64(days[0].up), Valid: true}
		down := sql.NullInt64{Int64: int64(days[0].down), Valid: true}
		flat := sql.NullInt64{Int64: int64(days[0].flat), Valid: true}
		lu := sql.NullInt64{Int64: int64(days[0].lu), Valid: true}
		ld := sql.NullInt64{Int64: int64(days[0].ld), Valid: true}
		var statErr error
		if up.Int64+down.Int64+flat.Int64 == 0 {
			statErr = db.QueryRow(`SELECT SUM(CASE WHEN pct>0 THEN 1 ELSE 0 END), SUM(CASE WHEN pct<0 THEN 1 ELSE 0 END),
				SUM(CASE WHEN pct=0 THEN 1 ELSE 0 END), SUM(CASE WHEN pct>=9.8 THEN 1 ELSE 0 END), SUM(CASE WHEN pct<=-9.8 THEN 1 ELSE 0 END)
				FROM market_daily WHERE trade_date=?`, days[0].date).Scan(&up, &down, &flat, &lu, &ld)
		}
		if statErr == nil {
			in.Breadth.Up, in.Breadth.Down, in.Breadth.Flat = int(up.Int64), int(down.Int64), int(flat.Int64)
			in.Breadth.LimitUp, in.Breadth.LimitDown = int(lu.Int64), int(ld.Int64)
		}
	}
}

func toFlowView(f *marketboard.FundFlow) *insight.FlowView {
	if f == nil {
		return nil
	}
	return &insight.FlowView{Main: f.Main, Super: f.Super, Big: f.Big, Mid: f.Mid, Small: f.Small,
		MainRatio: f.MainRatio, SmallRatio: f.SmallRatio}
}
