package main

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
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

// v46MarketStockDetail 返回全市场单只股票的只读详情：快照、评分拆解、
// 近 250 日复权日线（用于技术面分析）与平台影响面。不会进入交易链路。
func (a *app) v46MarketStockDetail(w http.ResponseWriter, r *http.Request) {
	code := normalizeCode(r.URL.Query().Get("code"))
	if !validStockCode(code) {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "股票代码格式无效", "code": 400})
		return
	}
	detail, ok, err := a.market.StockAny(r.Context(), code)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, map[string]any{"error": "个股快照暂不可用: " + err.Error(), "code": 502})
		return
	}
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "未找到该股票", "code": 404})
		return
	}
	bars := []model.Bar{}
	chartSource, chartErr := "", ""
	chartLatency := int64(0)
	chartCache := a.cache
	if chartCache == nil && a.mgr != nil {
		chartCache = a.mgr.Gateway()
	}
	if chartCache == nil {
		chartErr = "行情网关未初始化"
	} else if b, src, latency, cErr := chartCache.GetChart(code, "day", 250); cErr == nil {
		bars, chartSource, chartLatency = b, src, latency.Milliseconds()
		if len(bars) == 0 {
			chartErr = "行情源未返回日线"
		}
	} else {
		chartErr = cErr.Error()
	}
	writeJSON(w, map[string]any{
		"stock":         detail.Stock,
		"score_details": detail.ScoreDetails,
		"tradeable":     detail.Tradeable,
		"chart": map[string]any{
			"bars": bars, "source": chartSource, "latency_ms": chartLatency, "error": chartErr,
		},
		"impact":       a.db.AdminStockImpact(code),
		"pool_health":  a.db.AdminStockHealth(code),
		"meta":         statusMeta(a.market.Status()),
		"generated_at": nowString(),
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

// v46MarketPool 核心股票池健康列表：评分、角色、结构、数量口径与当前快照价格。
func (a *app) v46MarketPool(w http.ResponseWriter, r *http.Request) {
	out := a.db.AdminMarketPool(r.URL.Query().Get("q"), r.URL.Query().Get("health"))
	st := a.market.Status()
	out["meta"] = statusMeta(st)
	out["rules_version"] = marketboard.RulesVersion
	out["session"] = st.Session
	out["freshness_sec"] = st.FreshnessSec
	out["stale"] = st.Stale
	out["quote_as_of"] = st.AsOf
	out["quote_source"] = st.Source
	if snap, err := a.market.Snapshot(r.Context()); err == nil && snap != nil {
		out["quote_as_of"] = snap.AsOf.Format("2006-01-02 15:04:05")
		out["quote_source"] = snap.Source
		if items, ok := out["items"].([]map[string]any); ok {
			for _, item := range items {
				code := strings.ToLower(fmt.Sprint(item["code"]))
				if s, ok := snap.ByCode[code]; ok && s != nil {
					item["price"] = s.Price
					item["pct"] = s.Pct
					item["change"] = s.Change
					item["amount"] = s.Amount
					item["turnover"] = s.Turnover
					item["pe"] = s.PE
					item["industry"] = s.Industry
					item["quote_ok"] = true
				}
			}
		}
	}
	writeJSON(w, out)
}

// poolQuantity 返回当前池数量口径；数量只作为运营约束，不改变交易资格。
func (a *app) poolQuantity() map[string]any {
	out := a.db.AdminMarketPool("", "")
	s := out["summary"].(map[string]any)
	total, _ := numFloatAny(s["total"])
	state := "target"
	switch {
	case int(total) < store.MarketPoolMin:
		state = "under_min"
	case int(total) < store.MarketPoolTarget:
		state = "under"
	case int(total) > store.MarketPoolMax:
		state = "over_max"
	case int(total) > store.MarketPoolSoftMax:
		state = "over_soft"
	}
	return map[string]any{
		"total": int(total), "target": store.MarketPoolTarget, "min": store.MarketPoolMin,
		"max": store.MarketPoolMax, "soft_max": store.MarketPoolSoftMax,
		"gap": store.MarketPoolTarget - int(total), "state": state,
	}
}

func poolAdmissionChecks(cand map[string]any) []map[string]any {
	blocked := func(v any) bool { return fmt.Sprint(v) == "true" }
	return []map[string]any{
		{"key": "snapshot", "label": "全市场快照命中", "status": "pass", "detail": "代码、名称、板块来自当前快照"},
		{"key": "tradeable", "label": "可交易状态", "status": map[bool]string{true: "block", false: "pass"}[blocked(cand["is_st"]) || blocked(cand["is_halt"]) || fmt.Sprint(cand["status"]) == "suspended"], "detail": "非 ST、非停牌、现价 > 0"},
		{"key": "new", "label": "上市时间", "status": map[bool]string{true: "warn", false: "pass"}[blocked(cand["is_new"])], "detail": "新股历史短，入池后需观察日线积累"},
		{"key": "bars", "label": "日线同步", "status": "pending", "detail": "新增后由定时任务补齐；缺失时健康分记 0"},
	}
}

// v46MarketPoolCandidates 基于当前全市场快照做轻量初筛；不替代入池校验。
func (a *app) v46MarketPoolCandidates(w http.ResponseWriter, r *http.Request) {
	snap, err := a.market.Snapshot(r.Context())
	if err != nil || snap == nil {
		writeJSON(w, map[string]any{"error": "全市场快照暂不可用，无法生成候选"})
		return
	}
	pool := a.db.AdminMarketPool("", "")
	inPool := map[string]bool{}
	if items, ok := pool["items"].([]map[string]any); ok {
		for _, item := range items {
			inPool[strings.ToLower(fmt.Sprint(item["code"]))] = true
		}
	}
	limit := qInt(r, "limit", 10)
	if limit < 4 {
		limit = 4
	}
	if limit > 20 {
		limit = 20
	}
	type rec struct {
		score   int
		grade   string
		reasons []string
		risk    string
		stock   *marketboard.Stock
	}
	list := make([]rec, 0, 32)
	for _, s := range snap.Stocks {
		code := strings.ToLower(s.Code)
		if inPool[code] || s.IsST || s.IsHalt || s.IsNew || s.Price <= 0 || s.Amount < 5e7 || s.LimitUp {
			continue
		}
		score := 0
		liq := 0
		switch {
		case s.Amount >= 1e9:
			liq = 40
		case s.Amount >= 5e8:
			liq = 36
		case s.Amount >= 2e8:
			liq = 30
		case s.Amount >= 1e8:
			liq = 24
		default:
			liq = 16
		}
		score += liq
		mom := 4
		switch {
		case s.Pct >= 1 && s.Pct < 4:
			mom = 20
		case s.Pct >= 0 && s.Pct < 1:
			mom = 16
		case s.Pct >= 4 && s.Pct < 7:
			mom = 14
		case s.Pct >= 7 && s.Pct < 9.5:
			mom = 8
		case s.Pct > -2 && s.Pct < 0:
			mom = 10
		}
		score += mom
		turn := 5
		switch {
		case s.Turnover >= 3 && s.Turnover <= 12:
			turn = 15
		case s.Turnover >= 1 && s.Turnover < 3:
			turn = 11
		case s.Turnover > 12 && s.Turnover <= 20:
			turn = 9
		case s.Turnover >= 0.5 && s.Turnover < 1:
			turn = 7
		case s.Turnover > 20:
			turn = 4
		}
		score += turn
		val := 0
		switch {
		case s.PE > 0 && s.PE <= 15:
			val = 10
		case s.PE > 15 && s.PE <= 30:
			val = 9
		case s.PE > 30 && s.PE <= 50:
			val = 6
		case s.PE > 50 && s.PE <= 100:
			val = 3
		}
		score += val
		stable := 6
		switch {
		case s.Amplitude >= 2 && s.Amplitude <= 7:
			stable = 10
		case s.Amplitude >= 1 && s.Amplitude < 2:
			stable = 8
		case s.Amplitude > 7 && s.Amplitude <= 10:
			stable = 5
		case s.Amplitude > 10:
			stable = 2
		}
		score += stable
		flow := 0
		if s.MainInflowRatio > 3 {
			flow = 5
		} else if s.MainInflowRatio > 0 {
			flow = 3
		}
		score += flow
		grade := "D"
		switch {
		case score >= 85:
			grade = "A"
		case score >= 70:
			grade = "B"
		case score >= 55:
			grade = "C"
		}
		reasons := []string{
			fmt.Sprintf("成交额 %.1f 亿", s.Amount/1e8),
			fmt.Sprintf("涨幅 %+.1f%%", s.Pct),
			fmt.Sprintf("换手 %.1f%%", s.Turnover),
		}
		if s.MainInflowRatio > 0 {
			reasons = append(reasons, fmt.Sprintf("主力净流入 %+.1f%%", s.MainInflowRatio))
		}
		if s.PE > 0 {
			reasons = append(reasons, fmt.Sprintf("PE %.1f", s.PE))
		}
		risk := ""
		switch {
		case s.Pct >= 7:
			risk = "日内偏热"
		case s.Amplitude > 10:
			risk = "波动偏大"
		case s.Turnover > 20:
			risk = "换手过热"
		}
		list = append(list, rec{score: score, grade: grade, reasons: reasons, risk: risk, stock: &s})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].stock.Amount > list[j].stock.Amount
	})
	if len(list) > limit {
		list = list[:limit]
	}
	items := make([]map[string]any, 0, len(list))
	for i, x := range list {
		items = append(items, map[string]any{
			"rank": i + 1, "code": x.stock.Code, "name": x.stock.Name, "board": x.stock.Board,
			"price": x.stock.Price, "pct": x.stock.Pct, "change": x.stock.Change,
			"amount": x.stock.Amount, "turnover": x.stock.Turnover, "pe": x.stock.PE,
			"industry": x.stock.Industry, "amplitude": x.stock.Amplitude,
			"score": x.score, "grade": x.grade, "reasons": strings.Join(x.reasons, " · "),
			"risk": x.risk,
		})
	}
	writeJSON(w, map[string]any{
		"items": items, "limit": limit, "universe": snap.Universe,
		"as_of": snap.AsOf.Format("2006-01-02 15:04:05"), "source": snap.Source,
		"session": a.market.Status().Session, "rules_version": marketboard.RulesVersion,
		"note": "快照初筛，仅用于发现候选；入池前仍需通过校验与日线同步。",
	})
}

// v46MarketPoolValidate 校验待加入标的；必须在当前全市场快照中真实存在。
func (a *app) v46MarketPoolValidate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	code, err := normalizePoolCode(req.Code)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	cand, warnings, err := a.marketPoolCandidate(r.Context(), code)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	exists := a.db.AdminStockImpact(code)["exists"]
	cand["already_exists"] = exists
	cand["in_config_pool"] = containsCode(a.config().Pool, code)
	qty := a.poolQuantity()
	checks := poolAdmissionChecks(cand)
	if v, _ := numFloatAny(exists); v != 0 {
		checks = append(checks, map[string]any{"key": "duplicate", "label": "重复代码", "status": "block", "detail": "已在核心股票池"})
	}
	if total, _ := numFloatAny(qty["total"]); int(total) >= store.MarketPoolMax {
		checks = append(checks, map[string]any{"key": "quota", "label": "数量上限", "status": "block", "detail": fmt.Sprintf("当前 %d / 上限 %d", int(total), store.MarketPoolMax)})
	} else if int(total) >= store.MarketPoolSoftMax {
		checks = append(checks, map[string]any{"key": "quota", "label": "精简提示", "status": "warn", "detail": fmt.Sprintf("当前 %d / 软上限 %d，建议先精简", int(total), store.MarketPoolSoftMax)})
	} else if int(total) >= store.MarketPoolTarget {
		checks = append(checks, map[string]any{"key": "quota", "label": "目标已达", "status": "warn", "detail": fmt.Sprintf("当前 %d / 目标 %d，新增将超过目标", int(total), store.MarketPoolTarget)})
	} else {
		checks = append(checks, map[string]any{"key": "quota", "label": "数量余量", "status": "pass", "detail": fmt.Sprintf("当前 %d / 目标 %d", int(total), store.MarketPoolTarget)})
	}
	writeJSON(w, map[string]any{"valid": true, "candidate": cand, "warnings": warnings, "checks": checks, "quantity": qty})
}

// v46MarketPoolAdd 新增核心池标的，并同步配置池，保证 AI/同步/行情范围一致。
func (a *app) v46MarketPoolAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code     string  `json:"code"`
		Name     string  `json:"name"`
		Board    string  `json:"board"`
		Status   string  `json:"status"`
		LimitPct float64 `json:"limit_pct"`
		IsST     *bool   `json:"is_st"`
		Confirm  bool    `json:"confirm"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	code, err := normalizePoolCode(req.Code)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if v, _ := numFloatAny(a.db.AdminStockImpact(code)["exists"]); v != 0 {
		writeJSON(w, map[string]any{"error": "已在股票池"})
		return
	}
	qty := a.poolQuantity()
	if total, _ := numFloatAny(qty["total"]); int(total) >= store.MarketPoolMax {
		writeJSON(w, map[string]any{"error": fmt.Sprintf("股票池已达硬上限 %d 只，请先移出标的后再新增", store.MarketPoolMax), "quantity": qty})
		return
	}
	cand, warnings, err := a.marketPoolCandidate(r.Context(), code)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if req.IsST != nil && *req.IsST {
		writeJSON(w, map[string]any{"error": "ST 标的不进入核心股票池"})
		return
	}
	if strings.TrimSpace(req.Status) == "suspended" {
		writeJSON(w, map[string]any{"error": "停牌标的暂不进入核心股票池"})
		return
	}
	if !req.Confirm {
		writeJSON(w, map[string]any{"need_confirm": true, "candidate": cand, "warnings": warnings})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprint(cand["name"])
	}
	board := strings.TrimSpace(req.Board)
	if board == "" {
		board = fmt.Sprint(cand["board"])
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = fmt.Sprint(cand["status"])
	}
	limit := snapshotLimitFraction(req.LimitPct)
	if limit <= 0 {
		if v, ok := numFloatAny(cand["limit_pct"]); ok {
			limit = snapshotLimitFraction(v)
		}
	}
	isST := false
	if req.IsST != nil {
		isST = *req.IsST
	} else if v, ok := cand["is_st"].(bool); ok {
		isST = v
	}
	if err := a.db.AdminAddStockMeta(code, name, board, status, limit, isST); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if err := a.v46SetPoolMembership(code, true); err != nil {
		_, _ = a.db.AdminDeleteStockMeta(code)
		writeJSON(w, map[string]any{"error": "股票池已加入但配置池保存失败: " + err.Error()})
		return
	}
	after := a.db.AdminStockDetail(code)["meta"]
	a.auditV46(r, 0, "新增股票池标的", "stock_meta", "warn", "ok", "", toJSON(after), code)
	writeJSON(w, map[string]any{"ok": true, "code": code, "meta": after, "quantity": a.poolQuantity()})
}

// v46MarketPoolDelete 移出核心池；有持仓/挂单时直接拒绝。
func (a *app) v46MarketPoolDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code    string `json:"code"`
		Confirm bool   `json:"confirm"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	code, err := normalizePoolCode(req.Code)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	impact := a.db.AdminStockImpact(code)
	if v, _ := numFloatAny(impact["exists"]); v == 0 {
		writeJSON(w, map[string]any{"error": "标的不在股票池"})
		return
	}
	qty := a.poolQuantity()
	if total, _ := numFloatAny(qty["total"]); int(total) <= store.MarketPoolMin {
		writeJSON(w, map[string]any{"error": fmt.Sprintf("股票池已到下限 %d 只，请先补池后再移出", store.MarketPoolMin), "quantity": qty})
		return
	}
	blocked := false
	if v, _ := numFloatAny(impact["positions"]); v > 0 {
		blocked = true
	}
	if v, _ := numFloatAny(impact["orders"]); v > 0 {
		blocked = true
	}
	if !req.Confirm {
		writeJSON(w, map[string]any{"need_confirm": true, "blocked": blocked, "impact": impact, "quantity": qty})
		return
	}
	if blocked {
		writeJSON(w, map[string]any{"error": "存在持仓，禁止移出股票池"})
		return
	}
	before := a.db.AdminStockDetail(code)["meta"]
	if err := a.v46SetPoolMembership(code, false); err != nil {
		writeJSON(w, map[string]any{"error": "配置池保存失败: " + err.Error()})
		return
	}
	watchRemoved, err := a.db.AdminDeleteStockMeta(code)
	if err != nil {
		_ = a.v46SetPoolMembership(code, true)
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	a.auditV46(r, 0, "移出股票池标的", "stock_meta", "warn", "ok", toJSON(before), "", code)
	writeJSON(w, map[string]any{"ok": true, "code": code, "watchlist_removed": watchRemoved, "quantity": a.poolQuantity()})
}

// v46MarketSourceHits 源命中率 7 日趋势与最近抓取事件。
func (a *app) v46MarketSourceHits(w http.ResponseWriter, r *http.Request) {
	days := qInt(r, "days", 7)
	out := a.db.AdminMarketSourceHits(days)
	alerts := []map[string]any{}
	openAlerts := 0
	for _, al := range a.db.AdminAlerts(false) {
		if fmt.Sprint(al["category"]) == "market" {
			openAlerts++
			if len(alerts) < 5 {
				alerts = append(alerts, al)
			}
		}
	}
	out["alerts"] = alerts
	out["open_alerts"] = openAlerts
	writeJSON(w, out)
}

// v46MarketSnapshotRefresh 手动重试全市场快照，失败也落事件并产生告警。
func (a *app) v46MarketSnapshotRefresh(w http.ResponseWriter, r *http.Request) {
	snap, err := a.market.Refresh(r.Context())
	if err != nil {
		writeJSON(w, map[string]any{"error": "快照刷新失败: " + err.Error(), "meta": statusMeta(a.market.Status())})
		return
	}
	st := a.market.Status()
	a.auditV46(r, 0, "手动刷新全市场快照", "market", "info", "ok", "", "", snap.Source)
	writeJSON(w, map[string]any{"ok": true, "meta": statusMeta(st), "source": snap.Source,
		"universe": snap.Universe, "expected": snap.Expected, "latency_ms": snap.LatencyMS,
		"as_of": snap.AsOf.Format("2006-01-02 15:04:05")})
}

// marketPoolCandidate 从全市场快照读取代码、名称、板块与默认涨跌停。
func (a *app) marketPoolCandidate(ctx context.Context, code string) (map[string]any, []string, error) {
	detail, ok, err := a.market.Stock(ctx, code)
	if err != nil {
		return nil, nil, fmt.Errorf("全市场快照不可用，无法校验: %w", err)
	}
	if !ok {
		return nil, nil, fmt.Errorf("当前全市场快照未找到 %s，禁止加入股票池", code)
	}
	st := detail.Stock
	if st.IsST {
		return nil, nil, fmt.Errorf("ST 标的不进入核心股票池")
	}
	if st.IsHalt {
		return nil, nil, fmt.Errorf("停牌标的暂不进入核心股票池")
	}
	if st.Price <= 0 {
		return nil, nil, fmt.Errorf("当前快照无有效价格，禁止加入股票池")
	}
	board := boardCodeFromLabel(st.Board)
	if board == "" {
		board = inferBoard(code)
	}
	// 全市场快照的 LimitPct 为百分数（如 10/20），stock_meta 存小数（0.10/0.20）。
	limit := snapshotLimitFraction(st.LimitPct)
	if limit <= 0 {
		limit = defaultLimitPct(board, st.IsST)
	}
	status := "normal"
	if st.IsHalt {
		status = "suspended"
	}
	warnings := []string{}
	if st.IsNew {
		warnings = append(warnings, "新股/次新，历史日线不足，入池后需观察")
	}
	return map[string]any{
		"code": code, "name": st.Name, "board": board, "status": status,
		"limit_pct": limit, "is_st": st.IsST, "is_new": st.IsNew, "price": st.Price, "pct": st.Pct,
		"market": st.Market, "industry": st.Industry, "is_halt": st.IsHalt,
	}, warnings, nil
}

// v46SetPoolMembership 原子更新配置池；加入时解除排除，移出时同步清理排除。
func (a *app) v46SetPoolMembership(code string, add bool) error {
	a.cfgSaveMu.Lock()
	defer a.cfgSaveMu.Unlock()
	c := a.config()
	changed := false
	if add {
		if !containsCode(c.Pool, code) {
			c.Pool = append(c.Pool, code)
			changed = true
		}
		if containsCode(c.Exclude, code) {
			c.Exclude = removeCode(c.Exclude, code)
			changed = true
		}
	} else {
		if containsCode(c.Pool, code) {
			c.Pool = removeCode(c.Pool, code)
			changed = true
		}
		if containsCode(c.Exclude, code) {
			c.Exclude = removeCode(c.Exclude, code)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	if err := config.Save("config.json", c); err != nil {
		return err
	}
	a.setConfig(c)
	config.SetGlobal(c)
	a.mgr.SetConfig(c)
	return nil
}

func normalizePoolCode(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", fmt.Errorf("代码不能为空")
	}
	if strings.HasPrefix(s, "sh") || strings.HasPrefix(s, "sz") || strings.HasPrefix(s, "bj") {
		if len(s) != 8 {
			return "", fmt.Errorf("代码格式应为 sh/sz/bj + 6 位数字")
		}
	} else {
		if len(s) != 6 {
			return "", fmt.Errorf("代码格式应为 6 位数字或带交易所前缀")
		}
		switch s[0] {
		case '6', '9':
			if strings.HasPrefix(s, "92") {
				s = "bj" + s
			} else {
				s = "sh" + s
			}
		case '0', '1', '2', '3':
			s = "sz" + s
		case '4', '8':
			s = "bj" + s
		default:
			return "", fmt.Errorf("无法识别交易所前缀")
		}
	}
	digits := s[2:]
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return "", fmt.Errorf("代码必须为数字")
		}
	}
	return s, nil
}

func inferBoard(code string) string {
	digits := code
	if len(code) == 8 {
		digits = code[2:]
	}
	switch {
	case strings.HasPrefix(code, "bj"):
		return "bse"
	case strings.HasPrefix(digits, "688"), strings.HasPrefix(digits, "689"):
		return "star"
	case strings.HasPrefix(digits, "300"), strings.HasPrefix(digits, "301"):
		return "gem"
	default:
		return "main"
	}
}

func boardCodeFromLabel(label string) string {
	switch strings.TrimSpace(label) {
	case "主板":
		return "main"
	case "创业板":
		return "gem"
	case "科创板":
		return "star"
	case "北交所":
		return "bse"
	}
	return ""
}

// snapshotLimitFraction 将快照中的百分数涨跌停(10/20)转为小数(0.10/0.20)；已是小数的原样返回。
func snapshotLimitFraction(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v > 1 {
		return v / 100
	}
	return v
}

func defaultLimitPct(board string, isST bool) float64 {
	switch board {
	case "bse":
		return 0.30
	case "star", "gem":
		return 0.20
	}
	if isST {
		return 0.05
	}
	return 0.10
}

func containsCode(list []string, code string) bool {
	for _, v := range list {
		if v == code {
			return true
		}
	}
	return false
}

func removeCode(list []string, code string) []string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		if v != code {
			out = append(out, v)
		}
	}
	return out
}

func nowString() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
