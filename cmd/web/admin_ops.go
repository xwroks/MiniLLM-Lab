package main

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/marketboard"
	"aiguling/pkg/risk"
	"aiguling/pkg/sector"
)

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
// 逐票不可用时退回沪深大盘指数口径或新浪逐票四档汇总（带 8s 超时）；都不可用返回 nil，运营概览照常返回。
func (a *app) marketFlowBrief() map[string]any {
	if a.market == nil {
		return nil
	}
	snap := a.market.CachedSnapshot()
	var flow *marketboard.FundFlow
	var sinaFlows map[string]*marketboard.FundFlow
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
	trySina := func(ctx context.Context) {
		if sf, flows := a.market.SinaMarketFlow(ctx, snap.Stocks); sf != nil {
			flow, sinaFlows = sf, flows
			source = "sina-flow"
			asOf = time.Now().Format("2006-01-02 15:04:05")
			coverage = sf.Coverage
			universe = len(snap.Stocks)
		}
	}
	if flow == nil && snap != nil {
		// 逐票资金流不可用时，优先尝试新浪逐票四档（快照已回退新浪时跳过必败的东财接口），
		// 否则先试东财指数口径；两者都不可用返回 nil，运营概览照常返回。
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		if snap.Source != marketboard.SourceID {
			trySina(ctx)
		}
		if flow == nil {
			// 指数口径只覆盖沪深两市，占比基数也只取沪深成交额，避免混入北交所导致占比偏低。
			amount := hsTurnover(snap.Stocks)
			if amount <= 0 {
				amount = snap.Liquidity.Amount
			}
			if mf := a.market.MarketFlow(ctx, amount); mf != nil {
				flow = mf
				source = "eastmoney-fflow"
				asOf = time.Now().Format("2006-01-02 15:04:05")
			} else if snap.Source == marketboard.SourceID {
				trySina(ctx)
			}
		}
		cancel()
	}
	if flow == nil && snap == nil {
		// 无缓存快照时仍尝试东财指数口径，保留原有兜底行为。
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		flow = a.market.MarketFlow(ctx, 0)
		cancel()
		if flow == nil {
			return nil
		}
		source = "eastmoney-fflow"
		asOf = time.Now().Format("2006-01-02 15:04:05")
	}
	if flow == nil {
		return nil
	}
	f := flow
	rows := make([]*marketboard.Stock, 0, 16)
	if snap != nil {
		if len(sinaFlows) > 0 {
			for i := range snap.Stocks {
				sf := sinaFlows[strings.ToLower(snap.Stocks[i].Code)]
				if sf == nil {
					continue
				}
				st := snap.Stocks[i]
				st.Flow = sf
				rows = append(rows, &st)
			}
		} else {
			for i := range snap.Stocks {
				if snap.Stocks[i].Flow != nil {
					rows = append(rows, &snap.Stocks[i])
				}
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

// handleAdminOpsRisk 汇总全站组合风控状态：在险 R、回撤、熔断/预警用户与行业集中度。
func (a *app) handleAdminOpsRisk(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	// 与下单网关共用当前生效配置（含参数版本覆盖后的 AI 段），避免面板口径落后于实际执行。
	l := risk.PortfolioLimitsFromConfig(a.config())
	warnPct := effectiveDrawdownWarnPct(l)
	stopOf := func(code string) float64 {
		if a.riskUnit == nil {
			return 0
		}
		return a.riskUnit.Get(code)
	}
	type row struct {
		UserID    int64   `json:"user_id"`
		Username  string  `json:"username"`
		Nickname  string  `json:"nickname"`
		Equity    float64 `json:"equity"`
		Peak      float64 `json:"peak_equity"`
		Drawdown  float64 `json:"drawdown_pct"`
		HeatR     float64 `json:"heat_r"`
		Positions int     `json:"positions"`
		TopSector string  `json:"top_sector"`
		TopWeight float64 `json:"top_sector_weight"`
		Status    string  `json:"status"`
	}
	users := a.db.ListUsers()
	rows := make([]row, 0, len(users))
	sumHeat, maxHeat, ddWarn, ddStop := 0.0, 0.0, 0, 0
	for _, u := range users {
		if u.Role == "admin" || u.Status == "deleted" {
			continue
		}
		acct, err := a.db.User(u.ID).LoadAccount()
		if err != nil || acct == nil {
			continue
		}
		if len(acct.Positions) == 0 && acct.Cash <= 0 {
			continue
		}
		peak, _ := a.db.User(u.ID).PeakEquity()
		if acct.InitialCapital > peak {
			peak = acct.InitialCapital
		}
		equity := acct.TotalAssets()
		dd := risk.DrawdownPct(peak, equity)
		heat := risk.PortfolioHeatRAt(acct, l, stopOf)
		sectorSum := map[string]float64{}
		for _, p := range acct.Positions {
			mv := p.MarketValue
			if mv <= 0 && p.Shares > 0 {
				mv = float64(p.Shares) * p.CurrentPrice
			}
			sectorSum[sector.Name(p.Code)] += mv
		}
		topSec, topVal := "", 0.0
		for s, v := range sectorSum {
			if v > topVal {
				topSec, topVal = s, v
			}
		}
		topWeight := 0.0
		if equity > 0 {
			topWeight = topVal / equity
		}
		status := "normal"
		if dd >= l.DrawdownStopPct {
			status = "stop"
			ddStop++
		} else if warnPct > 0 && dd >= warnPct {
			status = "warn"
			ddWarn++
		}
		if heat > l.MaxRiskR {
			if status == "normal" {
				status = "heat"
			}
		}
		sumHeat += heat
		if heat > maxHeat {
			maxHeat = heat
		}
		rows = append(rows, row{
			UserID: u.ID, Username: u.Username, Nickname: u.Nickname, Equity: equity,
			Peak: peak, Drawdown: dd, HeatR: heat, Positions: len(acct.Positions),
			TopSector: topSec, TopWeight: topWeight, Status: status,
		})
	}
	avgHeat := 0.0
	if len(rows) > 0 {
		avgHeat = sumHeat / float64(len(rows))
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].HeatR > rows[j].HeatR })
	totalAccounts := len(rows)
	if len(rows) > 50 {
		rows = rows[:50]
	}
	writeJSON(w, map[string]any{
		"ok": true, "accounts": totalAccounts, "rows_shown": len(rows), "avg_heat_r": avgHeat, "max_heat_r": maxHeat,
		"warn_users": ddWarn, "stop_users": ddStop, "limits": l,
		"warn_threshold_pct": warnPct, "risk_units": a.riskUnitSize(), "rows": rows,
	})
}

// effectiveDrawdownWarnPct 返回面板用于“预警”标记的实际回撤阈值：
// 若显式预警线开启则用它，否则用连续缩量起点；两者都关闭则返回 0。
func effectiveDrawdownWarnPct(l risk.PortfolioLimits) float64 {
	if l.DrawdownWarnPct > 0 {
		return l.DrawdownWarnPct
	}
	if l.DrawdownScaleStartPct > 0 {
		return l.DrawdownScaleStartPct
	}
	return 0
}

func (a *app) riskUnitSize() int {
	if a.riskUnit == nil {
		return 0
	}
	return a.riskUnit.Size()
}
