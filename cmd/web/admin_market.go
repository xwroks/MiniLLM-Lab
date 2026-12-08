package main

import (
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/marketboard"
)

// v46MarketCockpit 汇总驾驶舱数据；所有派生指标来自同一份快照。
func (a *app) v46MarketCockpit(w http.ResponseWriter, r *http.Request) {
	o, err := a.market.Overview(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, map[string]any{"error": "市场快照暂不可用: " + err.Error(), "code": 502})
		return
	}
	st := a.market.Status()
	leaders, leaderErr := a.market.Leaders(r.Context(), 5)
	if leaderErr != nil {
		leaders = map[string][]marketboard.Stock{}
	}

	industry, _, _, indErr := a.market.Sectors(r.Context(), "industry")
	if indErr != nil {
		industry = nil
	}
	concept, _, _, conErr := a.market.Sectors(r.Context(), "concept")
	if conErr != nil {
		concept = nil
	}
	if len(industry) > 8 {
		industry = industry[:8]
	}
	if len(concept) > 6 {
		concept = concept[:6]
	}

	q := a.db.AdminMarketQuality()
	pool := map[string]any{
		"scope": q["scope"], "total": q["total"], "with_bars": q["with_bars"],
		"coverage_pct": q["coverage_pct"], "missing": q["missing"], "stale": q["stale"],
		"latest_trade_day": q["latest_trade_day"], "latest_bar": q["latest_bar"],
		"bad_ohlc": q["bad_ohlc"], "zero_volume": q["zero_volume"],
	}
	writeJSON(w, map[string]any{
		"overview": o, "status": st, "meta": statusMeta(st),
		"sectors": map[string]any{"industry": industry, "concept": concept},
		"leaders": leaders, "pool": pool, "rules_version": marketboard.RulesVersion,
		"now": nowString(),
	})
}

// v46MarketRank 提供管理端全市场检索、排序与分页。
func (a *app) v46MarketRank(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tab := strings.TrimSpace(q.Get("tab"))
	if tab == "" {
		tab = "all"
	}
	size := qInt(r, "size", 50)
	if size < 10 || size > 200 {
		size = 50
	}
	f := marketboard.RankFilter{
		Tab: tab, Board: q.Get("board"), Query: strings.TrimSpace(q.Get("q")),
		SectorCode: q.Get("sector_code"), Sort: q.Get("sort"), Order: q.Get("order"),
		Page: qInt(r, "page", 1), Size: size,
		ExST: q.Get("ex_st") != "0", ExNew: q.Get("ex_new") != "0", ExHalt: q.Get("ex_halt") != "0",
	}
	if sector := strings.TrimSpace(q.Get("sector")); sector != "" {
		if q.Get("sector_type") == "concept" {
			f.Concept = sector
		} else {
			f.Industry = sector
		}
	}
	if f.Sort == "" && f.Tab == "all" {
		f.Sort, f.Order = "amount", "desc"
	}
	res, err := a.market.Rank(r.Context(), f)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, map[string]any{"error": "榜单暂不可用: " + err.Error(), "code": 502})
		return
	}
	writeJSON(w, map[string]any{"result": res, "meta": statusMeta(a.market.Status()),
		"disclaimer": "规则评分仅用于游戏研究，不构成投资建议"})
}

// v46MarketSectors 返回行业/概念板块列表。
func (a *app) v46MarketSectors(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("type")
	if kind != "concept" {
		kind = "industry"
	}
	items, stale, at, err := a.market.Sectors(r.Context(), kind)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, map[string]any{"error": "板块数据暂不可用: " + err.Error(), "code": 502})
		return
	}
	writeJSON(w, map[string]any{"type": kind, "items": items, "stale": stale,
		"as_of": at.Format("2006-01-02 15:04:05"), "meta": statusMeta(a.market.Status())})
}

// v46MarketQuality 返回两域质量：核心池日线 + 全市场快照。
func (a *app) v46MarketQuality(w http.ResponseWriter, r *http.Request) {
	q := a.db.AdminMarketQuality()
	q["universe"] = statusMeta(a.market.Status())
	q["rules_version"] = marketboard.RulesVersion
	writeJSON(w, q)
}

// v46MarketRules 返回指标字典、刷新矩阵与规则版本。
func (a *app) v46MarketRules(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"rules_version": marketboard.RulesVersion,
		"rules":         marketboard.Rules(),
		"refresh":       marketboard.RefreshMatrix(),
		"session":       a.market.Status().Session,
		"now":           nowString(),
	})
}

func nowString() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
