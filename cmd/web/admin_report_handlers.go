package main

import (
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// admin_report_handlers.go 管理端「报表中心」：全站汇总、单用户报表、全用户成交记录。
// 口径与玩家端 /api/report 保持一致（Modified Dietz 日收益 + TWR + 剔除出入金回撤），
// 仅把作用域从「当前登录用户」扩展为「任意会员 / 全体会员」。全部只读。

type adminReportUserBrief struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Status   string `json:"status"`
}

type adminUserReportResponse struct {
	reportResponse
	User *adminReportUserBrief `json:"user,omitempty"`
}

type adminReportSummary struct {
	reportSummary
	Members      int `json:"members"`
	ActiveUsers  int `json:"active_users"`
	TradingUsers int `json:"trading_users"`
	ProfitUsers  int `json:"profit_users"`
	LossUsers    int `json:"loss_users"`
}

type adminReportUserRow struct {
	UID                int64   `json:"uid"`
	Username           string  `json:"username"`
	Nickname           string  `json:"nickname"`
	Status             string  `json:"status"`
	HasData            bool    `json:"has_data"`
	Days               int     `json:"days"`
	DataStart          string  `json:"data_start"`
	DataEnd            string  `json:"data_end"`
	StartAssets        float64 `json:"start_assets"`
	EndAssets          float64 `json:"end_assets"`
	NetFlow            float64 `json:"net_flow"`
	PnL                float64 `json:"pnl"`
	ReturnPct          float64 `json:"return_pct"`
	RealizedPnL        float64 `json:"realized_pnl"`
	UnrealizedPnL      float64 `json:"unrealized_pnl"`
	FeesTotal          float64 `json:"fees_total"`
	TradeCount         int     `json:"trade_count"`
	BuyAmount          float64 `json:"buy_amount"`
	SellAmount         float64 `json:"sell_amount"`
	WinRatePct         float64 `json:"win_rate_pct"`
	DecidedSells       int     `json:"decided_sells"`
	MaxDrawdownPct     float64 `json:"max_drawdown_pct"`
	CurrentTotalAssets float64 `json:"current_total_assets"`
	CurrentCash        float64 `json:"current_cash"`
	CurrentMarketValue float64 `json:"current_market_value"`
	PositionCount      int     `json:"position_count"`
}

type adminReportOverviewResponse struct {
	OK          bool                 `json:"ok"`
	Start       string               `json:"start"`
	End         string               `json:"end"`
	Today       string               `json:"today"`
	Preset      string               `json:"preset"`
	GeneratedAt string               `json:"generated_at"`
	HasData     bool                 `json:"has_data"`
	Hint        string               `json:"hint,omitempty"`
	DataStart   string               `json:"data_start"`
	DataEnd     string               `json:"data_end"`
	Summary     adminReportSummary   `json:"summary"`
	Daily       []reportDaily        `json:"daily"`
	Monthly     []reportMonthly      `json:"monthly"`
	Users       []adminReportUserRow `json:"users"`
	Notes       []string             `json:"notes"`
}

func (a *app) adminReportToday() string { return time.Now().In(chinaTZ).Format("2006-01-02") }

// v46ReportsUsers 报表中心会员下拉：全部未注销会员（不含管理员）。
func (a *app) v46ReportsUsers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"ok": true, "items": a.db.AdminReportMembers()})
}

// v46ReportUser 单个会员的完整投资报表（与玩家端 /api/report 同结构）。
func (a *app) v46ReportUser(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	uid, err := strconv.ParseInt(strings.TrimSpace(q.Get("uid")), 10, 64)
	if err != nil || uid <= 0 {
		writeJSON(w, map[string]any{"ok": false, "error": "缺少有效的用户 ID"})
		return
	}
	brief := a.db.AdminReportUserBrief(uid)
	if len(brief) == 0 {
		writeJSON(w, map[string]any{"ok": false, "error": "会员不存在或已注销"})
		return
	}
	today := a.adminReportToday()
	start, end, preset, err := reportResolveRange(q.Get("start"), q.Get("end"), q.Get("preset"), today)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	rep := a.buildReportWithAccount(uid, nil, nil, start, end, preset, today)
	out := adminUserReportResponse{reportResponse: *rep, User: &adminReportUserBrief{
		ID:       uid,
		Username: toString(brief["username"]),
		Nickname: toString(brief["nickname"]),
		Status:   toString(brief["status"]),
	}}
	writeJSON(w, out)
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// v46ReportOverview 全站汇总报表：按会员逐人生成报表后聚合成平台组合视图。
func (a *app) v46ReportOverview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	today := a.adminReportToday()
	start, end, preset, err := reportResolveRange(q.Get("start"), q.Get("end"), q.Get("preset"), today)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, a.buildAdminReportOverview(start, end, preset, today))
}

type adminAggDay struct {
	date     string
	pnl      float64
	flow     float64
	prevEq   float64
	trades   int
	buys     int
	sells    int
	buyAmt   float64
	sellAmt  float64
	realized float64
	fees     float64
}

// buildAdminReportOverview 聚合成全站报表：
//   - 日盈亏 = 各会员当日盈亏之和；日收益率分母 = 各会员期初资产之和 + 0.5×全站净流入；
//   - 全站资产曲线按会员前值/最新账本资产向前填充，未产生账本的会员不凭空贡献收益；
//   - 累计收益率按全站日收益率链式相乘（TWR），最大回撤基于全站净值曲线；
//   - 交易笔数、费用、已实现盈亏、胜率等按会员汇总。
func (a *app) buildAdminReportOverview(start, end, preset, today string) *adminReportOverviewResponse {
	resp := &adminReportOverviewResponse{
		OK: true, Start: start, End: end, Today: today, Preset: preset,
		GeneratedAt: time.Now().In(chinaTZ).Format("2006-01-02 15:04:05"),
		Daily:       []reportDaily{}, Monthly: []reportMonthly{}, Users: []adminReportUserRow{},
	}
	resp.Notes = []string{
		"全站汇总 = 全部未注销会员的个人报表聚合，管理员账号不计入。",
		"日收益率采用 Modified Dietz（现金流按半日权重），累计收益率按日链式相乘（TWR），最大回撤基于剔除出入金后的净值曲线。",
		"已实现盈亏取卖出成交 realized_pnl（已扣佣金/印花税/过户费并结转成本）；未实现盈亏为当前持仓浮盈，不属于区间专属。",
		"若某会员在区间首日之前已有账本，首日收益以期初资产为基准；新加入且无前值的会员首日盈亏记为 0，次日开始计入收益。",
	}
	if a.db == nil {
		resp.Hint = "报表数据暂不可用"
		return resp
	}
	members := a.db.AdminReportMembers()
	resp.Summary.Members = len(members)

	n := len(members)
	reports := make([]*reportResponse, n)
	userDays := make([]map[string]reportDaily, n)
	lastAssets := make([]float64, n)
	lastCash := make([]float64, n)
	lastPos := make([]int, n)
	daySet := map[string]*adminAggDay{}
	dateList := []string{}
	resp.Users = make([]adminReportUserRow, 0, n)

	var sum reportSummary
	activeUsers, profitUsers, lossUsers, tradingUsers := 0, 0, 0, 0
	for i, m := range members {
		uid := int64(toFloat(m["id"]))
		rep := a.buildReportWithAccount(uid, nil, nil, start, end, preset, today)
		reports[i] = rep
		userDays[i] = make(map[string]reportDaily, len(rep.Daily))
		for _, d := range rep.Daily {
			userDays[i][d.Date] = d
		}
		if len(rep.Daily) > 0 && rep.Daily[0].PrevEquity > 0 {
			lastAssets[i] = rep.Daily[0].PrevEquity
		}
		for _, d := range rep.Daily {
			ag := daySet[d.Date]
			if ag == nil {
				ag = &adminAggDay{date: d.Date}
				daySet[d.Date] = ag
				dateList = append(dateList, d.Date)
			}
			ag.pnl += d.DayPnL
			ag.flow += d.NetFlow
			ag.prevEq += d.PrevEquity
			ag.trades += d.Trades
			ag.buys += d.BuyCount
			ag.sells += d.SellCount
			ag.buyAmt += d.BuyAmount
			ag.sellAmt += d.SellAmount
			ag.realized += d.RealizedPnL
			ag.fees += d.Fees
		}
		if rep.DataStart != "" && (resp.DataStart == "" || rep.DataStart < resp.DataStart) {
			resp.DataStart = rep.DataStart
		}
		if rep.DataEnd > resp.DataEnd {
			resp.DataEnd = rep.DataEnd
		}

		s := rep.Summary
		row := adminReportUserRow{
			UID: uid, Username: toString(m["username"]), Nickname: toString(m["nickname"]), Status: toString(m["status"]),
			HasData: rep.HasData, Days: s.Days, DataStart: rep.DataStart, DataEnd: rep.DataEnd,
			StartAssets: s.StartAssets, EndAssets: s.EndAssets, NetFlow: s.NetFlow, PnL: s.PnL, ReturnPct: s.ReturnPct,
			RealizedPnL: s.RealizedPnL, UnrealizedPnL: s.UnrealizedPnL, FeesTotal: s.FeesTotal,
			TradeCount: s.TradeCount, BuyAmount: s.BuyAmount, SellAmount: s.SellAmount,
			WinRatePct: s.WinRatePct, DecidedSells: s.WinSells + s.LossSells, MaxDrawdownPct: s.MaxDrawdownPct,
			CurrentTotalAssets: s.CurrentTotalAssets, CurrentCash: s.CurrentCash, CurrentMarketValue: s.CurrentMarketValue,
			PositionCount: s.PositionCount,
		}
		resp.Users = append(resp.Users, row)

		sum.UnrealizedPnL += s.UnrealizedPnL
		sum.FeesTotal += s.FeesTotal
		sum.FeesCommission += s.FeesCommission
		sum.FeesStamp += s.FeesStamp
		sum.FeesTransfer += s.FeesTransfer
		sum.TradeCount += s.TradeCount
		sum.BuyCount += s.BuyCount
		sum.SellCount += s.SellCount
		sum.BuyAmount += s.BuyAmount
		sum.SellAmount += s.SellAmount
		sum.Turnover += s.Turnover
		sum.WinSells += s.WinSells
		sum.LossSells += s.LossSells
		sum.FlatSells += s.FlatSells
		sum.UnpricedSells += s.UnpricedSells
		sum.WinSum += s.WinSum
		sum.LossSum += s.LossSum
		sum.MaxWin = math.Max(sum.MaxWin, s.MaxWin)
		sum.MaxLoss = math.Min(sum.MaxLoss, s.MaxLoss)
		sum.RealizedPnL += s.RealizedPnL
		sum.CurrentTotalAssets += s.CurrentTotalAssets
		sum.CurrentCash += s.CurrentCash
		sum.CurrentMarketValue += s.CurrentMarketValue
		sum.PositionCount += s.PositionCount
		sum.InvestedCapital += s.InvestedCapital
		sum.InitialCapital += s.InitialCapital
		if rep.HasData {
			activeUsers++
			if s.PnL > 1e-9 {
				profitUsers++
			} else if s.PnL < -1e-9 {
				lossUsers++
			}
		}
		if s.TradeCount > 0 {
			tradingUsers++
		}
	}

	// 排序：有账本数据的会员按区间盈亏降序，其余按用户 ID 升序。
	sort.SliceStable(resp.Users, func(i, j int) bool {
		a, b := resp.Users[i], resp.Users[j]
		if a.HasData != b.HasData {
			return a.HasData
		}
		if a.HasData && math.Abs(a.PnL-b.PnL) > 1e-9 {
			return a.PnL > b.PnL
		}
		return a.UID < b.UID
	})

	sort.Strings(dateList)

	// 组合日序列：会员资产/现金/持仓按最新值向前填充，盈亏取各会员当日之和。
	nv, peak, maxDD := 1.0, 1.0, 0.0
	var totalPnL, totalFlow float64
	var winDays, lossDays, flatDays int
	bestPnL, worstPnL := 0.0, 0.0
	bestDate, worstDate := "", ""
	var firstBase float64
	for di, date := range dateList {
		ag := daySet[date]
		assets, cash := 0.0, 0.0
		posCount := 0
		for i := 0; i < n; i++ {
			if d, ok := userDays[i][date]; ok {
				lastAssets[i] = d.TotalAssets
				lastCash[i] = d.Cash
				lastPos[i] = d.Positions
			}
			assets += lastAssets[i]
			cash += lastCash[i]
			posCount += lastPos[i]
		}
		ret := 0.0
		denom := ag.prevEq + 0.5*ag.flow
		if denom > 0 {
			ret = ag.pnl / denom
		}
		if di == 0 {
			firstBase = ag.prevEq
			if firstBase <= 0 {
				firstBase = assets
			}
		}
		nv *= 1 + ret
		if nv > peak {
			peak = nv
		}
		ddPct := 0.0
		if peak > 0 {
			ddPct = (nv/peak - 1) * 100
		}
		if ddPct < maxDD {
			maxDD = ddPct
		}
		row := reportDaily{
			Date: date, TotalAssets: assets, Cash: cash, Positions: posCount,
			DayPnL: ag.pnl, DayRetPct: ret * 100, CumReturnPct: (nv - 1) * 100, DrawdownPct: ddPct,
			NetFlow: ag.flow, Trades: ag.trades, BuyCount: ag.buys, SellCount: ag.sells,
			BuyAmount: ag.buyAmt, SellAmount: ag.sellAmt, Turnover: ag.buyAmt + ag.sellAmt,
			RealizedPnL: ag.realized, Fees: ag.fees,
		}
		resp.Daily = append(resp.Daily, row)
		totalPnL += ag.pnl
		totalFlow += ag.flow
		if di == 0 || ag.pnl > bestPnL {
			bestPnL, bestDate = ag.pnl, date
		}
		if di == 0 || ag.pnl < worstPnL {
			worstPnL, worstDate = ag.pnl, date
		}
		switch {
		case ag.pnl > 1e-9:
			winDays++
		case ag.pnl < -1e-9:
			lossDays++
		default:
			flatDays++
		}
	}
	resp.HasData = len(resp.Daily) > 0
	resp.Monthly = buildReportMonthly(resp.Daily)

	sum.Days = len(resp.Daily)
	if resp.HasData {
		sum.StartAssets = resp.Daily[0].TotalAssets
		sum.EndAssets = resp.Daily[len(resp.Daily)-1].TotalAssets
	}
	sum.BaseAssets = firstBase
	sum.NetFlow = totalFlow
	sum.PnL = totalPnL
	sum.ReturnPct = (nv - 1) * 100
	sum.MaxDrawdownPct = -maxDD * 100
	sum.WinDays, sum.LossDays, sum.FlatDays = winDays, lossDays, flatDays
	if decided := winDays + lossDays; decided > 0 {
		sum.DayWinRatePct = float64(winDays) / float64(decided) * 100
	}
	sum.BestDayDate, sum.BestDayPnL = bestDate, bestPnL
	sum.WorstDayDate, sum.WorstDayPnL = worstDate, worstPnL
	if sum.Days > 0 {
		sum.AvgDailyPnL = totalPnL / float64(sum.Days)
	}
	if decided := sum.WinSells + sum.LossSells; decided > 0 {
		sum.WinRatePct = float64(sum.WinSells) / float64(decided) * 100
	}
	if sum.WinSells > 0 {
		sum.AvgWin = sum.WinSum / float64(sum.WinSells)
	}
	if sum.LossSells > 0 {
		sum.AvgLoss = sum.LossSum / float64(sum.LossSells)
	}
	if sum.LossSum < 0 {
		pf := sum.WinSum / math.Abs(sum.LossSum)
		sum.ProfitFactor = &pf
	}
	resp.Summary = adminReportSummary{reportSummary: sum}
	resp.Summary.Members = n
	resp.Summary.ActiveUsers = activeUsers
	resp.Summary.TradingUsers = tradingUsers
	resp.Summary.ProfitUsers = profitUsers
	resp.Summary.LossUsers = lossUsers
	if preset == "all" && resp.DataStart != "" {
		resp.Start = resp.DataStart
	}
	if !resp.HasData {
		if resp.DataStart == "" {
			resp.Hint = "还没有任何会员产生账本记录。"
		} else {
			resp.Hint = "该区间没有账本记录，全站账本数据范围为 " + resp.DataStart + " ~ " + resp.DataEnd + "。"
		}
	}
	return resp
}

// v46ReportTrades 全用户成交记录（分页 + 汇总），支持用户/方向/关键字/日期筛选与整批导出。
func (a *app) v46ReportTrades(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	today := a.adminReportToday()
	start, end, preset, err := reportResolveRange(q.Get("start"), q.Get("end"), q.Get("preset"), today)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	filters := map[string]string{"uid": q.Get("uid"), "side": q.Get("side"), "q": q.Get("q"), "from": start, "to": end}
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	if q.Get("all") == "1" {
		page, size = 1, 20000
	}
	res := a.db.AdminReportTrades(filters, page, size)
	res["ok"] = true
	res["start"] = start
	res["end"] = end
	res["preset"] = preset
	res["generated_at"] = time.Now().In(chinaTZ).Format("2006-01-02 15:04:05")
	writeJSON(w, res)
}
