package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/insight"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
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

// handleInteractAsk 交互问答：优先大模型，失败或未配置时用规则回答，绝不返回空。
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
		Question string `json:"question"`
		Code     string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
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
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	code := pickCode(r, req.Code)
	in, rep := a.interactInput(ctx, a.uid, code)
	if rep == nil {
		writeJSON(w, map[string]any{"error": "用户引擎未运行"})
		return
	}
	if l := a.mgr.For(a.uid); l != nil {
		if c := l.LLM(); c != nil {
			sys := "你是 AI 股灵的盘面交互助手。只能依据给定事实回答，不得编造价格、资金或持仓数据；" +
				"涨跌判断必须写成条件概率并给出触发条件；不确定就说不确定。禁止承诺收益。回答 300 字以内，用中文，先结论后依据。"
			user := "用户问题：" + q + "\n\n以下为系统事实（JSON）：\n" + rep.JSON() + "\n\n请基于以上事实回答。"
			if ans, err := c.ChatCompletion(sys, user); err == nil && strings.TrimSpace(ans) != "" {
				writeJSON(w, map[string]any{
					"answer": strings.TrimSpace(ans), "source": "llm",
					"generated_at": rep.GeneratedAt, "forecast": rep.Forecast,
				})
				return
			}
		}
	}
	writeJSON(w, map[string]any{
		"answer": insight.AnswerRule(q, in, code), "source": "rule",
		"generated_at": rep.GeneratedAt, "forecast": rep.Forecast,
	})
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
	}
	var days []dayAmt
	rows, err := db.Query(`SELECT date, COALESCE(SUM(amount),0) FROM market_snapshots GROUP BY date ORDER BY date DESC LIMIT 2`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var d dayAmt
			if rows.Scan(&d.date, &d.amt) == nil {
				days = append(days, d)
			}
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
		var up, down, flat, lu, ld sql.NullInt64
		if err := db.QueryRow(`SELECT SUM(CASE WHEN pct>0 THEN 1 ELSE 0 END), SUM(CASE WHEN pct<0 THEN 1 ELSE 0 END),
			SUM(CASE WHEN pct=0 THEN 1 ELSE 0 END), SUM(CASE WHEN pct>=9.8 THEN 1 ELSE 0 END), SUM(CASE WHEN pct<=-9.8 THEN 1 ELSE 0 END)
			FROM market_snapshots WHERE date=?`, days[0].date).Scan(&up, &down, &flat, &lu, &ld); err == nil {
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
