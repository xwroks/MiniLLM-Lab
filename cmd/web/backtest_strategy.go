package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/backtest"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

// handleStrategyBacktest 用 P4 策略插件跑组合回测（单标的 + 指数基准）。
func (a *app) handleStrategyBacktest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	if !backtestLimiter.allow(a.uid, 10*time.Second) {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "回测请求过于频繁，请稍后再试", "code": 429})
		return
	}
	code := normalizeCode(r.URL.Query().Get("code"))
	if code == "" {
		writeJSON(w, map[string]any{"error": "缺少 code"})
		return
	}
	strategyID := strings.TrimSpace(r.URL.Query().Get("strategy_id"))
	if strategyID == "" {
		strategyID = a.config().AI.Strategy
	}
	if strings.EqualFold(strategyID, "auto") || strategyID == "custom" {
		strategyID = strategy.DefaultPluginID
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days < 30 {
		days = 120
	}
	if days > 500 {
		days = 500
	}
	cash, _ := strconv.ParseFloat(r.URL.Query().Get("cash"), 64)
	if cash <= 0 {
		cash = 100000
	}
	bars, err := a.cache.GetBars(code, days+180)
	if err != nil || len(bars) < 80 {
		writeJSON(w, map[string]any{"error": "K线数据不足，无法回测"})
		return
	}
	cfg := a.config()
	indexCode := cfg.Market.IndexCode
	if indexCode == "" {
		indexCode = "sh000300"
	}
	idx, err := a.cache.GetBars(indexCode, days+180)
	if err != nil || len(idx) < 80 {
		writeJSON(w, map[string]any{"error": "基准指数数据不足，无法回测"})
		return
	}
	exec := cfg.EffectiveExecution()
	res, err := backtest.RunPortfolio(backtest.Dataset{
		Codes:   []string{code},
		Names:   map[string]string{code: code},
		Bars:    map[string][]model.Bar{code: bars},
		Index:   idx,
		Sectors: map[string]string{code: "回测标的"},
	}, backtest.PortfolioConfig{
		StartCash: cash, Warmup: 60, StrategyID: strategyID,
		Strategy: strategy.DefaultConfig(), Game: cfg.EffectiveGame(),
		SlippageBps: exec.SlippageBps, MaxParticipationPct: exec.MaxParticipationPct,
	})
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "result": res})
}
