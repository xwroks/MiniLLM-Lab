package main

import (
	"net/http"
	"strings"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/marketboard"
)

// writeMarketSuggest 为玩家端与管理端提供同一套股票查询预估结果。
// scope 为 nil 时返回全市场（管理端）；玩家端传入当前账号资格范围。
func (a *app) writeMarketSuggest(w http.ResponseWriter, r *http.Request, scope *eligibility.Scope) {
	if a.market == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]any{"error": "行情面板服务未初始化", "code": 503})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := qInt(r, "limit", 8)
	res, err := a.market.Suggest(r.Context(), q, limit, scope)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, map[string]any{"error": "股票预估暂不可用: " + err.Error(), "code": 502})
		return
	}
	writeJSON(w, map[string]any{
		"result": res, "meta": statusMeta(a.market.Status()),
		"disclaimer": "匹配预估仅表示查询与标的的相似度，不构成投资建议",
	})
}

// handleMarket 是行情面板的只读接口入口。
// 路径：/api/market/{overview|rank|sectors|radar|stock}
func (a *app) handleMarket(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "只支持 GET", "code": 405})
		return
	}
	if a.market == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]any{"error": "行情面板服务未初始化", "code": 503})
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/market/")
	q := r.URL.Query()
	switch path {
	case "overview":
		o, err := a.market.Overview(r.Context(), a.scope)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			writeJSON(w, map[string]any{"error": "全市场行情暂不可用: " + err.Error(), "code": 502})
			return
		}
		writeJSON(w, map[string]any{"overview": o, "meta": overviewMeta(o), "disclaimer": "规则评分仅用于游戏研究，不构成投资建议"})
	case "rank":
		tab := q.Get("tab")
		if tab == "" {
			tab = "daily"
		}
		size := qInt(r, "size", 100)
		if tab == "all" && q.Get("size") == "" {
			size = 50
		}
		// 全市场查询专用：只读查询覆盖全部 A 股，不受交易资格过滤；其他榜单继续按资格范围。
		allUniverse := q.Get("universe") == "all" && tab == "all"
		scope := a.scope
		if allUniverse {
			scope = nil
		}
		f := marketboard.RankFilter{
			Tab: tab, Board: q.Get("board"), Query: q.Get("q"),
			SectorCode: q.Get("sector_code"),
			Sort:       q.Get("sort"), Order: q.Get("order"),
			Page: qInt(r, "page", 1), Size: size,
			ExST: q.Get("ex_st") != "0", ExNew: q.Get("ex_new") != "0", ExHalt: q.Get("ex_halt") != "0",
			Scope: scope,
		}
		if sector := strings.TrimSpace(q.Get("sector")); sector != "" {
			if q.Get("sector_type") == "concept" {
				f.Concept = sector
			} else {
				f.Industry = sector
			}
		}
		if f.Sort == "" && f.Tab == "all" {
			f.Sort = "amount"
			f.Order = "desc"
		}
		res, err := a.market.Rank(r.Context(), f)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			writeJSON(w, map[string]any{"error": "榜单暂不可用: " + err.Error(), "code": 502})
			return
		}
		res.Unrestricted = allUniverse
		for i := range res.Rows {
			res.Rows[i].Eligible = a.scope == nil || a.scope.AllowsStock(res.Rows[i].Code, res.Rows[i].Name)
		}
		writeJSON(w, map[string]any{"result": res, "meta": statusMeta(a.market.Status()), "disclaimer": "规则评分仅用于游戏研究，不构成投资建议"})
	case "sectors":
		kind := q.Get("type")
		if kind != "concept" {
			kind = "industry"
		}
		items, stale, at, err := a.market.Sectors(r.Context(), kind, a.scope)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			writeJSON(w, map[string]any{"error": "板块数据暂不可用: " + err.Error(), "code": 502})
			return
		}
		writeJSON(w, map[string]any{
			"type": kind, "items": items, "stale": stale,
			"as_of": at.Format("2006-01-02 15:04:05"), "source": a.market.SourceName(),
			"meta": statusMeta(a.market.Status()),
		})
	case "radar":
		kind := strings.TrimSpace(q.Get("type"))
		if kind == "" {
			kind = "risk"
		}
		switch kind {
		case "risk", "confidence", "speculation", "long":
		default:
			writeJSON(w, map[string]any{"error": "type 必须为 risk/confidence/speculation/long"})
			return
		}
		limit := qInt(r, "limit", 20)
		items, stale, err := a.market.Radar(r.Context(), kind, limit, a.scope)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			writeJSON(w, map[string]any{"error": "策略雷达暂不可用: " + err.Error(), "code": 502})
			return
		}
		writeJSON(w, map[string]any{"type": kind, "items": items, "stale": stale,
			"disclaimer": "规则评分仅用于游戏研究，不构成投资建议"})
	case "stock":
		code := strings.TrimSpace(q.Get("code"))
		if code == "" {
			writeJSON(w, map[string]any{"error": "缺少 code"})
			return
		}
		var detail marketboard.StockDetail
		var ok bool
		var err error
		if q.Get("universe") == "all" {
			// 全市场查询结果可查看全部 A 股详情；Tradeable 仍按当前账号资格判定。
			detail, ok, err = a.market.StockAny(r.Context(), code, a.scope)
		} else {
			detail, ok, err = a.market.Stock(r.Context(), code, a.scope)
		}
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			writeJSON(w, map[string]any{"error": "个股快照暂不可用: " + err.Error(), "code": 502})
			return
		}
		if !ok {
			norm := normalizeCode(code)
			name := config.DefaultNames[norm]
			if q.Get("universe") != "all" && a.scope != nil && !a.scope.AllowsStock(norm, name) {
				w.WriteHeader(http.StatusNotFound)
				writeJSON(w, map[string]any{"error": "该标的当前不可见：未开通对应板块交易资格", "code": "stock_not_visible"})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			writeJSON(w, map[string]any{"error": "未找到该股票", "code": 404})
			return
		}
		for _, c := range a.effectiveWatchlist(a.uid) {
			if sameMarketCode(c, detail.Code) {
				detail.Watchlisted = true
				break
			}
		}
		writeJSON(w, map[string]any{"stock": detail, "disclaimer": "规则评分仅用于游戏研究，不构成投资建议"})
	case "f10":
		a.handleMarketF10(w, r)
	case "suggest":
		scope := a.scope
		if q.Get("universe") == "all" {
			scope = nil
		}
		a.writeMarketSuggest(w, r, scope)
	default:
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "行情接口不存在", "code": 404})
	}
}

// sameMarketCode 兼容自选表里的 6 位代码与行情里的 sh/sz 前缀代码。
func sameMarketCode(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	a6, b6 := a, b
	if len(a6) > 6 {
		a6 = a6[len(a6)-6:]
	}
	if len(b6) > 6 {
		b6 = b6[len(b6)-6:]
	}
	return len(a6) == 6 && a6 == b6
}

func overviewMeta(o marketboard.Overview) map[string]any {
	return map[string]any{
		"as_of": o.AsOf, "snapshot_id": o.SnapshotID, "source": o.Source,
		"source_health": o.SourceHealth, "session": o.Session, "freshness_sec": o.FreshnessSec,
		"latency_ms": o.LatencyMS, "universe": o.Universe, "expected_universe": o.Expected,
		"completeness": o.Completeness, "stale": o.Stale, "rules_version": o.RulesVersion,
	}
}

func statusMeta(st marketboard.MarketStatus) map[string]any {
	return map[string]any{
		"as_of": st.AsOf, "snapshot_id": st.SnapshotID, "source": st.Source,
		"source_health": st.Health, "session": st.Session, "freshness_sec": st.FreshnessSec,
		"latency_ms": st.LatencyMS, "universe": st.Universe, "expected_universe": st.Expected,
		"completeness": st.Completeness, "stale": st.Stale, "rules_version": st.RulesVersion,
	}
}
