package main

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/marketboard"
)

func (a *app) handleAdminOpsDashboard(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	now := time.Now()
	writeJSON(w, a.db.AdminOpsDashboard(now.Format("2006-01-02"), now))
}

func (a *app) handleAdminOpsOverview(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	rangeKey := strings.TrimSpace(r.URL.Query().Get("range"))
	days := 7
	switch rangeKey {
	case "today":
		days = 1
	case "7d":
		days = 7
	case "30d":
		days = 30
	default:
		rangeKey = "7d"
	}
	now := time.Now()
	out := a.db.AdminOpsOverview(rangeKey, days, now.Format("2006-01-02"), now)
	if flow := a.marketFlowBrief(); flow != nil {
		out["market_flow"] = flow
	}
	writeJSON(w, out)
}

// marketFlowBrief 提炼全市场分档资金流摘要：优先用缓存快照逐票汇总，
// 逐票不可用时退回沪深大盘指数口径（带 4s 超时）；两者都不可用返回 nil，运营概览照常返回。
func (a *app) marketFlowBrief() map[string]any {
	if a.market == nil {
		return nil
	}
	snap := a.market.CachedSnapshot()
	var flow *marketboard.FundFlow
	coverage, universe := 0, 0
	source, asOf := "", ""
	if snap != nil {
		universe, source = snap.Universe, snap.Source
		asOf = snap.AsOf.Format("2006-01-02 15:04:05")
		if snap.FlowCoverage > 0 {
			f := snap.Flow
			flow, coverage = &f, snap.FlowCoverage
		}
	}
	if flow == nil {
		// 逐票资金流不可用时退回沪深大盘指数口径，并限制等待时间，避免拖慢运营概览。
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		amount := 0.0
		if snap != nil {
			// 指数口径只覆盖沪深两市，占比基数也只取沪深成交额，避免混入北交所导致占比偏低。
			amount = hsTurnover(snap.Stocks)
			if amount <= 0 {
				amount = snap.Liquidity.Amount
			}
		}
		flow = a.market.MarketFlow(ctx, amount)
		cancel()
		if flow == nil {
			return nil
		}
		source = "eastmoney-fflow"
		asOf = time.Now().Format("2006-01-02 15:04:05")
	}
	f := flow
	rows := make([]*marketboard.Stock, 0, 16)
	if snap != nil {
		for i := range snap.Stocks {
			if snap.Stocks[i].Flow != nil {
				rows = append(rows, &snap.Stocks[i])
			}
		}
	}
	in, out := flowLeaders(rows)
	return map[string]any{
		"main": f.Main, "super": f.Super, "big": f.Big, "mid": f.Mid, "small": f.Small,
		"main_ratio": f.MainRatio, "super_ratio": f.SuperRatio, "big_ratio": f.BigRatio,
		"mid_ratio": f.MidRatio, "small_ratio": f.SmallRatio,
		"amount": f.Amount, "coverage": coverage, "universe": universe,
		"source": source, "as_of": asOf, "scope": f.Scope,
		"top_in": in, "top_out": out,
	}
}

// flowLeader 是主力资金榜的一行；Pct 保留个股当日涨跌幅供后续扩展。
type flowLeader struct {
	Code  string  `json:"code"`
	Name  string  `json:"name"`
	Main  float64 `json:"main"`
	Ratio float64 `json:"ratio"`
	Pct   float64 `json:"pct"`
}

// hsTurnover 汇总沪深两市成交额，剔除北交所，保证指数口径下的占比基数一致。
func hsTurnover(stocks []marketboard.Stock) float64 {
	total := 0.0
	for i := range stocks {
		if st := &stocks[i]; st.Market == "sh" || st.Market == "sz" {
			total += st.Amount
		}
	}
	return total
}

// flowLeaders 生成净流入 / 净流出 Top 5：只收录对应符号的个股，
// 避免全市场普涨或普跌时把同向个股误列进另一侧榜单。
func flowLeaders(rows []*marketboard.Stock) ([]flowLeader, []flowLeader) {
	top := make([]flowLeader, 0, len(rows))
	for _, st := range rows {
		if st == nil || st.Flow == nil {
			continue
		}
		top = append(top, flowLeader{Code: st.Code6, Name: st.Name, Main: st.Flow.Main, Ratio: st.Flow.MainRatio, Pct: st.Pct})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].Main > top[j].Main })
	in := make([]flowLeader, 0, 5)
	for _, l := range top {
		if l.Main > 0 && len(in) < 5 {
			in = append(in, l)
		}
	}
	out := make([]flowLeader, 0, 5)
	for i := len(top) - 1; i >= 0 && len(out) < 5; i-- {
		if top[i].Main < 0 {
			out = append(out, top[i])
		}
	}
	return in, out
}

func (a *app) handleAdminOpsMarket(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminOpsMarket())
}

func (a *app) handleAdminOpsTrading(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	now := time.Now()
	writeJSON(w, a.db.AdminOpsTrading(now.Format("2006-01-02"), now))
}

func (a *app) handleAdminOpsAI(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminOpsAI(time.Now().Format("2006-01-02")))
}

func (a *app) handleAdminOpsRankings(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminOpsRankings())
}

func (a *app) handleAdminOpsAudit(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	action := strings.TrimSpace(r.URL.Query().Get("action"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	writeJSON(w, a.db.AdminOpsAudit(q, action, page, pageSize))
}
