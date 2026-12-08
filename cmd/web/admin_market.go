package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/config"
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

// v46MarketPool 核心股票池健康列表。
func (a *app) v46MarketPool(w http.ResponseWriter, r *http.Request) {
	out := a.db.AdminMarketPool(r.URL.Query().Get("q"), r.URL.Query().Get("health"))
	out["meta"] = statusMeta(a.market.Status())
	out["rules_version"] = marketboard.RulesVersion
	writeJSON(w, out)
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
	cand["already_exists"] = a.db.AdminStockImpact(code)["exists"]
	cand["in_config_pool"] = containsCode(a.config().Pool, code)
	writeJSON(w, map[string]any{"valid": true, "candidate": cand, "warnings": warnings})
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
	cand, warnings, err := a.marketPoolCandidate(r.Context(), code)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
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
	writeJSON(w, map[string]any{"ok": true, "code": code, "meta": after})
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
	blocked := false
	if v, _ := numFloatAny(impact["positions"]); v > 0 {
		blocked = true
	}
	if v, _ := numFloatAny(impact["orders"]); v > 0 {
		blocked = true
	}
	if !req.Confirm {
		writeJSON(w, map[string]any{"need_confirm": true, "blocked": blocked, "impact": impact})
		return
	}
	if blocked {
		writeJSON(w, map[string]any{"error": "存在持仓或待成交挂单，禁止移出股票池"})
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
	writeJSON(w, map[string]any{"ok": true, "code": code, "watchlist_removed": watchRemoved})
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
	if st.IsST {
		warnings = append(warnings, "风险警示 ST")
	}
	if st.IsHalt {
		warnings = append(warnings, "当前停牌")
	}
	if st.IsNew {
		warnings = append(warnings, "新股/次新")
	}
	return map[string]any{
		"code": code, "name": st.Name, "board": board, "status": status,
		"limit_pct": limit, "is_st": st.IsST, "price": st.Price, "pct": st.Pct,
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

func defaultLimitPct(board string, isST bool) float64 {	switch board {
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
