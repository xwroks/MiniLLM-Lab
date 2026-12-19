package main

import (
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/model"
)

// report_handlers.go 玩家端「个人投资与回报结算报表」。
// 口径：
//   - 区间盈亏 = 相邻账本日总资产变动 − 当日净流入（仅 deposit/withdraw 视为本金出入金）；
//   - 日收益率采用 Modified Dietz（现金流按半日权重），累计收益率按日链式相乘（TWR）；
//   - 最大回撤基于剔除出入金后的净值曲线；
//   - 已实现盈亏取卖出成交的 realized_pnl（已扣佣金/印花税/过户费并结转持仓成本）；
//   - 未实现盈亏为当前实时持仓浮盈，单独列示，不属于区间专属。

type reportResponse struct {
	OK          bool                     `json:"ok"`
	Start       string                   `json:"start"`
	End         string                   `json:"end"`
	Today       string                   `json:"today"`
	Preset      string                   `json:"preset"`
	GeneratedAt string                   `json:"generated_at"`
	HasData     bool                     `json:"has_data"`
	Hint        string                   `json:"hint,omitempty"`
	DataStart   string                   `json:"data_start"`
	DataEnd     string                   `json:"data_end"`
	Summary     reportSummary            `json:"summary"`
	Daily       []reportDaily            `json:"daily"`
	Monthly     []reportMonthly          `json:"monthly"`
	Stocks      []reportStock            `json:"stocks"`
	Strategies  []reportStrategy         `json:"strategies"`
	Flows       []reportFlow             `json:"flows"`
	Positions   []reportPosition         `json:"positions"`
	ExecQuality model.ExecQualitySummary `json:"exec_quality"`
	Notes       []string                 `json:"notes"`
}

type reportSummary struct {
	Days               int      `json:"days"`
	StartAssets        float64  `json:"start_assets"`
	EndAssets          float64  `json:"end_assets"`
	BaseAssets         float64  `json:"base_assets"`
	NetFlow            float64  `json:"net_flow"`
	PnL                float64  `json:"pnl"`
	ReturnPct          float64  `json:"return_pct"`
	RealizedPnL        float64  `json:"realized_pnl"`
	UnrealizedPnL      float64  `json:"unrealized_pnl"`
	FeesTotal          float64  `json:"fees_total"`
	FeesCommission     float64  `json:"fees_commission"`
	FeesStamp          float64  `json:"fees_stamp"`
	FeesTransfer       float64  `json:"fees_transfer"`
	TradeCount         int      `json:"trade_count"`
	BuyCount           int      `json:"buy_count"`
	SellCount          int      `json:"sell_count"`
	BuyAmount          float64  `json:"buy_amount"`
	SellAmount         float64  `json:"sell_amount"`
	Turnover           float64  `json:"turnover"`
	WinSells           int      `json:"win_sells"`
	LossSells          int      `json:"loss_sells"`
	FlatSells          int      `json:"flat_sells"`
	UnpricedSells      int      `json:"unpriced_sells"`
	WinRatePct         float64  `json:"win_rate_pct"`
	WinSum             float64  `json:"win_sum"`
	LossSum            float64  `json:"loss_sum"`
	AvgWin             float64  `json:"avg_win"`
	AvgLoss            float64  `json:"avg_loss"`
	ProfitFactor       *float64 `json:"profit_factor"`
	MaxWin             float64  `json:"max_win"`
	MaxLoss            float64  `json:"max_loss"`
	WinDays            int      `json:"win_days"`
	LossDays           int      `json:"loss_days"`
	FlatDays           int      `json:"flat_days"`
	DayWinRatePct      float64  `json:"day_win_rate_pct"`
	BestDayDate        string   `json:"best_day_date"`
	BestDayPnL         float64  `json:"best_day_pnl"`
	WorstDayDate       string   `json:"worst_day_date"`
	WorstDayPnL        float64  `json:"worst_day_pnl"`
	MaxDrawdownPct     float64  `json:"max_drawdown_pct"`
	AvgDailyPnL        float64  `json:"avg_daily_pnl"`
	CurrentTotalAssets float64  `json:"current_total_assets"`
	CurrentCash        float64  `json:"current_cash"`
	CurrentMarketValue float64  `json:"current_market_value"`
	PositionCount      int      `json:"position_count"`
	InvestedCapital    float64  `json:"invested_capital"`
	InitialCapital     float64  `json:"initial_capital"`
}

type reportDaily struct {
	Date         string  `json:"date"`
	TotalAssets  float64 `json:"total_assets"`
	Cash         float64 `json:"cash"`
	Positions    int     `json:"positions"`
	DayPnL       float64 `json:"day_pnl"`
	DayRetPct    float64 `json:"day_ret_pct"`
	CumReturnPct float64 `json:"cum_return_pct"`
	DrawdownPct  float64 `json:"drawdown_pct"`
	NetFlow      float64 `json:"net_flow"`
	Trades       int     `json:"trades"`
	BuyCount     int     `json:"buy_count"`
	SellCount    int     `json:"sell_count"`
	BuyAmount    float64 `json:"buy_amount"`
	SellAmount   float64 `json:"sell_amount"`
	Turnover     float64 `json:"turnover"`
	RealizedPnL  float64 `json:"realized_pnl"`
	Fees         float64 `json:"fees"`
	PrevEquity   float64 `json:"-"` // 仅服务端聚合使用：该日收益分母的期初资产（无前值基准时为 0）
}

type reportMonthly struct {
	Month       string  `json:"month"`
	Days        int     `json:"days"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	StartAssets float64 `json:"start_assets"`
	EndAssets   float64 `json:"end_assets"`
	NetFlow     float64 `json:"net_flow"`
	PnL         float64 `json:"pnl"`
	ReturnPct   float64 `json:"return_pct"`
	Trades      int     `json:"trades"`
	BuyAmount   float64 `json:"buy_amount"`
	SellAmount  float64 `json:"sell_amount"`
	RealizedPnL float64 `json:"realized_pnl"`
	Fees        float64 `json:"fees"`
	WinDays     int     `json:"win_days"`
	LossDays    int     `json:"loss_days"`
}

type reportStock struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Buys        int     `json:"buys"`
	Sells       int     `json:"sells"`
	Trades      int     `json:"trades"`
	BuyShares   int     `json:"buy_shares"`
	SellShares  int     `json:"sell_shares"`
	BuyAmount   float64 `json:"buy_amount"`
	SellAmount  float64 `json:"sell_amount"`
	RealizedPnL float64 `json:"realized_pnl"`
	WinSells    int     `json:"win_sells"`
	LossSells   int     `json:"loss_sells"`
	WinRatePct  float64 `json:"win_rate_pct"`
	Fees        float64 `json:"fees"`
	LastTime    string  `json:"last_time"`
}

type reportStrategy struct {
	Strategy    string  `json:"strategy"`
	Actor       string  `json:"actor"`
	Trades      int     `json:"trades"`
	Buys        int     `json:"buys"`
	Sells       int     `json:"sells"`
	BuyAmount   float64 `json:"buy_amount"`
	SellAmount  float64 `json:"sell_amount"`
	RealizedPnL float64 `json:"realized_pnl"`
	WinSells    int     `json:"win_sells"`
	LossSells   int     `json:"loss_sells"`
	WinRatePct  float64 `json:"win_rate_pct"`
	Fees        float64 `json:"fees"`
}

type reportFlow struct {
	ID      int64   `json:"id"`
	Time    string  `json:"time"`
	Type    string  `json:"type"`
	Label   string  `json:"label"`
	Amount  float64 `json:"amount"`
	Signed  float64 `json:"signed"`
	Balance float64 `json:"balance"`
	Reason  string  `json:"reason"`
}

type reportPosition struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Shares       int     `json:"shares"`
	AvgCost      float64 `json:"avg_cost"`
	CurrentPrice float64 `json:"current_price"`
	MarketValue  float64 `json:"market_value"`
	Profit       float64 `json:"profit"`
	ProfitPct    float64 `json:"profit_pct"`
	WeightPct    float64 `json:"weight_pct"`
	BuyDate      string  `json:"buy_date"`
	BuyTime      string  `json:"buy_time,omitempty"`
}

type repDayAgg struct {
	trades, buys, sells             int
	buyAmt, sellAmt, fees, realized float64
	win, loss, flat, unpriced       int
}

// handleReport GET /api/report?start=YYYY-MM-DD&end=YYYY-MM-DD（或 preset=all）
func (a *app) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	q := r.URL.Query()
	today := time.Now().In(chinaTZ).Format("2006-01-02")
	start, end, preset, err := reportResolveRange(q.Get("start"), q.Get("end"), q.Get("preset"), today)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error(), "code": 400})
		return
	}
	writeJSON(w, a.buildReport(start, end, preset, today))
}

// reportResolveRange 解析并校验查询区间；默认最近 30 天（含今日），结束日不晚于今日。
func reportResolveRange(startRaw, endRaw, presetRaw, today string) (start, end, preset string, err error) {
	startRaw = strings.TrimSpace(startRaw)
	endRaw = strings.TrimSpace(endRaw)
	preset = strings.ToLower(strings.TrimSpace(presetRaw))
	switch preset {
	case "7", "30", "90", "all":
	default:
		preset = "custom"
	}
	end = today
	if endRaw != "" {
		t, perr := time.Parse("2006-01-02", endRaw)
		if perr != nil {
			return "", "", preset, reportRangeError("结束日期格式应为 YYYY-MM-DD")
		}
		if es := t.Format("2006-01-02"); es < today {
			end = es
		}
	}
	if preset == "all" {
		return "", end, preset, nil
	}
	if startRaw != "" {
		t, perr := time.Parse("2006-01-02", startRaw)
		if perr != nil {
			return "", "", preset, reportRangeError("开始日期格式应为 YYYY-MM-DD")
		}
		start = t.Format("2006-01-02")
	}
	if start == "" {
		days := 30
		switch preset {
		case "7":
			days = 7
		case "90":
			days = 90
		}
		et, _ := time.Parse("2006-01-02", end)
		start = et.AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	}
	if start > end {
		return "", "", preset, reportRangeError("开始日期不能晚于结束日期")
	}
	return start, end, preset, nil
}

type reportRangeError string

func (e reportRangeError) Error() string { return string(e) }

func (a *app) buildReport(start, end, preset, today string) *reportResponse {
	return a.buildReportWithAccount(a.uid, a.acct, a.mu, start, end, preset, today)
}

// buildReportWithAccount 按指定用户构建投资报表。
// acct 非空时作为实时账户快照（玩家端请求上下文中的内存账户）；
// 为空时从数据库加载该用户最新账户与持仓（管理端跨用户查询）。
func (a *app) buildReportWithAccount(uid int64, acct *model.Account, mu *sync.Mutex, start, end, preset, today string) *reportResponse {
	resp := &reportResponse{
		OK: true, Start: start, End: end, Today: today, Preset: preset,
		GeneratedAt: time.Now().In(chinaTZ).Format("2006-01-02 15:04:05"),
		Daily:       []reportDaily{}, Monthly: []reportMonthly{}, Stocks: []reportStock{},
		Strategies: []reportStrategy{}, Flows: []reportFlow{}, Positions: []reportPosition{},
	}
	if a.db == nil {
		resp.Hint = "报表数据暂不可用"
		return resp
	}
	us := a.db.User(uid)
	dataStart, dataEnd := us.LedgerDateRange()
	resp.DataStart, resp.DataEnd = dataStart, dataEnd
	if preset == "all" {
		if dataStart != "" {
			start = dataStart
		} else {
			start = end
		}
	}
	if start == "" {
		start = end
	}
	resp.Start, resp.End = start, end

	days := us.ReportLedgerDays(start, end)
	_, prevAssets, hasPrev := us.PrevLedgerAssets(start)
	trades := us.ReportTrades(start, end)
	flows := us.ReportFlows(start, end)
	resp.ExecQuality = us.ExecQuality(start, end)

	resp.Notes = []string{
		"区间盈亏 = 相邻账本日总资产变动 − 当日净流入（注资/提现）",
		"日收益率采用 Modified Dietz（日现金流按半日权重），累计收益率按日链式相乘（时间加权 TWR）",
		"最大回撤基于剔除出入金后的净值曲线；已实现盈亏取卖出成交的 realized_pnl（已扣佣金/印花税/过户费并结转成本）",
		"当前持仓浮盈为实时快照，不属于区间专属；账本日首日无前值基准时以当日资产作为起点、当日收益记 0",
	}

	// ---- 资金流水 ----
	flowByDate := map[string]float64{}
	netFlowTotal := 0.0
	for _, f := range flows {
		d := f.Time.Format("2006-01-02")
		signed := f.Amount
		switch f.Type {
		case "deposit":
			flowByDate[d] += f.Amount
			netFlowTotal += f.Amount
		case "withdraw":
			flowByDate[d] -= f.Amount
			netFlowTotal -= f.Amount
			signed = -f.Amount
		}
		resp.Flows = append(resp.Flows, reportFlow{
			ID: f.ID, Time: f.Time.Format("2006-01-02 15:04:05"), Type: f.Type,
			Label: reportFlowLabel(f.Type), Amount: f.Amount, Signed: signed,
			Balance: f.Balance, Reason: f.Reason,
		})
	}

	// ---- 成交聚合 ----
	dayAggs := map[string]*repDayAgg{}
	getDay := func(d string) *repDayAgg {
		if dayAggs[d] == nil {
			dayAggs[d] = &repDayAgg{}
		}
		return dayAggs[d]
	}
	stockMap := map[string]*reportStock{}
	stratMap := map[string]*reportStrategy{}

	var buyCount, sellCount, winSells, lossSells, flatSells, unpricedSells int
	var buyAmount, sellAmount, feesCommission, feesStamp, feesTransfer, feesTotal float64
	var realizedTotal, winSum, lossSum, maxWin, maxLoss float64
	for i := range trades {
		t := &trades[i]
		fees := t.Commission + t.StampTax + t.TransferFee
		tday := t.Time.Format("2006-01-02")
		ag := getDay(tday)
		ag.trades++
		ag.fees += fees
		feesCommission += t.Commission
		feesStamp += t.StampTax
		feesTransfer += t.TransferFee
		feesTotal += fees

		// 个股 / 策略分组
		st := stockMap[t.Code]
		if st == nil {
			st = &reportStock{Code: t.Code, Name: t.Name}
			stockMap[t.Code] = st
		}
		if t.Name != "" {
			st.Name = t.Name
		}
		stratKey := strings.TrimSpace(t.StrategyID) + "\x00" + strings.TrimSpace(t.Actor)
		sg := stratMap[stratKey]
		if sg == nil {
			sname := strings.TrimSpace(t.StrategyID)
			if sname == "" {
				sname = "未标注策略"
			}
			sg = &reportStrategy{Strategy: sname, Actor: strings.TrimSpace(t.Actor)}
			stratMap[stratKey] = sg
		}
		st.Trades++
		sg.Trades++
		st.Fees += fees
		sg.Fees += fees
		last := t.Time.Format("2006-01-02 15:04")
		if last > st.LastTime {
			st.LastTime = last
		}

		switch t.Side {
		case "buy":
			ag.buys++
			ag.buyAmt += t.Amount
			buyCount++
			buyAmount += t.Amount
			st.Buys++
			st.BuyShares += t.Shares
			st.BuyAmount += t.Amount
			sg.Buys++
			sg.BuyAmount += t.Amount
		case "sell":
			ag.sells++
			ag.sellAmt += t.Amount
			ag.realized += t.RealizedPnL
			sellCount++
			sellAmount += t.Amount
			realizedTotal += t.RealizedPnL
			st.Sells++
			st.SellShares += t.Shares
			st.SellAmount += t.Amount
			st.RealizedPnL += t.RealizedPnL
			sg.Sells++
			sg.SellAmount += t.Amount
			sg.RealizedPnL += t.RealizedPnL
			if t.CostBasis > 0 {
				if t.RealizedPnL > 0 {
					ag.win++
					st.WinSells++
					sg.WinSells++
					winSells++
					winSum += t.RealizedPnL
					if t.RealizedPnL > maxWin {
						maxWin = t.RealizedPnL
					}
				} else if t.RealizedPnL < 0 {
					ag.loss++
					st.LossSells++
					sg.LossSells++
					lossSells++
					lossSum += t.RealizedPnL
					if t.RealizedPnL < maxLoss {
						maxLoss = t.RealizedPnL
					}
				} else {
					ag.flat++
					flatSells++
				}
			} else {
				ag.unpriced++
				unpricedSells++
			}
		}
	}

	// ---- 日度净值、收益与回撤 ----
	prevEquity, hasPrevEquity := prevAssets, hasPrev
	nv, peak, maxDD := 1.0, 1.0, 0.0
	var sumPnL float64
	var winDays, lossDays, flatDays int
	bestDate, worstDate := "", ""
	bestPnL, worstPnL := math.Inf(-1), math.Inf(1)
	daily := make([]reportDaily, 0, len(days))
	for _, d := range days {
		flow := flowByDate[d.Date]
		pnl, ret := 0.0, 0.0
		if hasPrevEquity && prevEquity > 0 {
			pnl = d.TotalAssets - prevEquity - flow
			denom := prevEquity + 0.5*flow
			if denom > 0 {
				ret = pnl / denom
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
		ag := dayAggs[d.Date]
		if ag == nil {
			ag = &repDayAgg{}
		}
		baseEq := 0.0
		if hasPrevEquity {
			baseEq = prevEquity
		}
		row := reportDaily{
			Date: d.Date, TotalAssets: d.TotalAssets, Cash: d.Cash, Positions: d.Positions,
			DayPnL: pnl, DayRetPct: ret * 100, CumReturnPct: (nv - 1) * 100, DrawdownPct: ddPct,
			NetFlow: flow, Trades: ag.trades, BuyCount: ag.buys, SellCount: ag.sells,
			BuyAmount: ag.buyAmt, SellAmount: ag.sellAmt, Turnover: ag.buyAmt + ag.sellAmt,
			RealizedPnL: ag.realized, Fees: ag.fees, PrevEquity: baseEq,
		}
		daily = append(daily, row)
		sumPnL += pnl
		if pnl > bestPnL {
			bestPnL, bestDate = pnl, d.Date
		}
		if pnl < worstPnL {
			worstPnL, worstDate = pnl, d.Date
		}
		switch {
		case pnl > 1e-9:
			winDays++
		case pnl < -1e-9:
			lossDays++
		default:
			flatDays++
		}
		prevEquity = d.TotalAssets
		hasPrevEquity = true
	}
	resp.Daily = daily
	resp.HasData = len(daily) > 0

	// ---- 实时账户快照 ----
	var curCash, curInvested, curInitial float64
	var curPositions []model.Position
	if mu != nil {
		mu.Lock()
	}
	if acct != nil {
		curCash = acct.Cash
		curInvested = acct.InvestedCapital
		curInitial = acct.InitialCapital
		curPositions = append(curPositions, acct.Positions...)
	}
	if mu != nil {
		mu.Unlock()
	}
	if acct == nil {
		if la, err := a.db.User(uid).LoadAccount(); err == nil && la != nil {
			curCash = la.Cash
			curInvested = la.InvestedCapital
			curInitial = la.InitialCapital
			curPositions = append(curPositions, la.Positions...)
		}
	}
	curMV, curUnreal := 0.0, 0.0
	for _, p := range curPositions {
		curMV += p.MarketValue
		curUnreal += p.Profit
	}
	curTotal := curCash + curMV
	for _, p := range curPositions {
		w := 0.0
		if curTotal > 0 {
			w = p.MarketValue / curTotal * 100
		}
		// loop 持仓的 ProfitPct 为小数（0.014 = 1.4%），这里统一换算成百分数口径。
		pp := p.ProfitPct
		if p.AvgCost > 0 && p.CurrentPrice > 0 {
			pp = (p.CurrentPrice - p.AvgCost) / p.AvgCost * 100
		} else {
			pp = pp * 100
		}
		resp.Positions = append(resp.Positions, reportPosition{
			Code: p.Code, Name: p.Name, Shares: p.Shares, AvgCost: p.AvgCost, CurrentPrice: p.CurrentPrice,
			MarketValue: p.MarketValue, Profit: p.Profit, ProfitPct: pp, WeightPct: w, BuyDate: p.BuyDate,
			BuyTime: us.PositionBuyTime(p.Code, p.Shares),
		})
	}
	sort.SliceStable(resp.Positions, func(i, j int) bool {
		return resp.Positions[i].MarketValue > resp.Positions[j].MarketValue
	})

	// ---- 月度汇总 ----
	resp.Monthly = buildReportMonthly(daily)

	// ---- 个股 / 策略 排行 ----
	for _, st := range stockMap {
		decided := st.WinSells + st.LossSells
		if decided > 0 {
			st.WinRatePct = float64(st.WinSells) / float64(decided) * 100
		}
		resp.Stocks = append(resp.Stocks, *st)
	}
	sort.SliceStable(resp.Stocks, func(i, j int) bool {
		if math.Abs(resp.Stocks[i].RealizedPnL-resp.Stocks[j].RealizedPnL) > 1e-9 {
			return resp.Stocks[i].RealizedPnL > resp.Stocks[j].RealizedPnL
		}
		if math.Abs(resp.Stocks[i].BuyAmount-resp.Stocks[j].BuyAmount) > 1e-9 {
			return resp.Stocks[i].BuyAmount > resp.Stocks[j].BuyAmount
		}
		return resp.Stocks[i].Code < resp.Stocks[j].Code
	})
	for _, sg := range stratMap {
		decided := sg.WinSells + sg.LossSells
		if decided > 0 {
			sg.WinRatePct = float64(sg.WinSells) / float64(decided) * 100
		}
		resp.Strategies = append(resp.Strategies, *sg)
	}
	sort.SliceStable(resp.Strategies, func(i, j int) bool {
		if math.Abs(resp.Strategies[i].RealizedPnL-resp.Strategies[j].RealizedPnL) > 1e-9 {
			return resp.Strategies[i].RealizedPnL > resp.Strategies[j].RealizedPnL
		}
		return resp.Strategies[i].Trades > resp.Strategies[j].Trades
	})

	// ---- 摘要 ----
	sum := &resp.Summary
	sum.Days = len(daily)
	sum.NetFlow = netFlowTotal
	sum.BaseAssets = prevAssets
	if len(daily) > 0 {
		sum.StartAssets = daily[0].TotalAssets
		sum.EndAssets = daily[len(daily)-1].TotalAssets
		sum.PnL = sumPnL
		sum.ReturnPct = (nv - 1) * 100
		sum.MaxDrawdownPct = -maxDD
		if sum.Days > 0 {
			sum.AvgDailyPnL = sumPnL / float64(sum.Days)
		}
		sum.BestDayDate, sum.BestDayPnL = bestDate, bestPnL
		sum.WorstDayDate, sum.WorstDayPnL = worstDate, worstPnL
	} else {
		sum.BaseAssets = prevAssets
	}
	if sum.BaseAssets <= 0 && len(daily) > 0 {
		sum.BaseAssets = daily[0].TotalAssets
	}
	sum.RealizedPnL = realizedTotal
	sum.UnrealizedPnL = curUnreal
	sum.FeesTotal, sum.FeesCommission, sum.FeesStamp, sum.FeesTransfer = feesTotal, feesCommission, feesStamp, feesTransfer
	sum.TradeCount = len(trades)
	sum.BuyCount, sum.SellCount = buyCount, sellCount
	sum.BuyAmount, sum.SellAmount = buyAmount, sellAmount
	sum.Turnover = buyAmount + sellAmount
	sum.WinSells, sum.LossSells, sum.FlatSells, sum.UnpricedSells = winSells, lossSells, flatSells, unpricedSells
	sum.WinSum, sum.LossSum = winSum, lossSum
	if decided := winSells + lossSells; decided > 0 {
		sum.WinRatePct = float64(winSells) / float64(decided) * 100
	}
	if winSells > 0 {
		sum.AvgWin = winSum / float64(winSells)
	}
	if lossSells > 0 {
		sum.AvgLoss = lossSum / float64(lossSells)
	}
	if lossSum < 0 {
		pf := winSum / math.Abs(lossSum)
		sum.ProfitFactor = &pf
	}
	// lossSum==0 且存在盈利卖出时 ProfitFactor 为 null，前端显示 ∞；无卖出则显示 --。
	sum.MaxWin, sum.MaxLoss = maxWin, maxLoss
	sum.WinDays, sum.LossDays, sum.FlatDays = winDays, lossDays, flatDays
	if decidedDays := winDays + lossDays; decidedDays > 0 {
		sum.DayWinRatePct = float64(winDays) / float64(decidedDays) * 100
	}
	sum.CurrentTotalAssets, sum.CurrentCash, sum.CurrentMarketValue = curTotal, curCash, curMV
	sum.PositionCount = len(curPositions)
	sum.InvestedCapital, sum.InitialCapital = curInvested, curInitial

	if len(daily) == 0 {
		switch {
		case dataStart == "":
			resp.Hint = "还没有账本记录：产生首笔成交或次日资产快照后会自动生成报表。"
		default:
			resp.Hint = "该区间没有账本记录。你的账本数据范围为 " + dataStart + " ~ " + dataEnd + "，请调整起止日期或选择「全部」。"
		}
	}
	return resp
}

func reportFlowLabel(t string) string {
	switch t {
	case "deposit":
		return "注资"
	case "withdraw":
		return "提现"
	case "dividend":
		return "分红"
	default:
		if t == "" {
			return "其他"
		}
		return t
	}
}

// buildReportMonthly 将日度序列按月聚合：收益率为当月日收益率的链式乘积，
// 期初资产取当月首日资产，期末资产取当月末日资产。
func buildReportMonthly(daily []reportDaily) []reportMonthly {
	type repMonthAgg struct {
		row    reportMonthly
		nvMult float64
	}
	monthOrder := []string{}
	monthMap := map[string]*repMonthAgg{}
	for _, d := range daily {
		if len(d.Date) < 7 {
			continue
		}
		ym := d.Date[:7]
		ma := monthMap[ym]
		if ma == nil {
			ma = &repMonthAgg{row: reportMonthly{Month: ym, StartAssets: d.TotalAssets, StartDate: d.Date}, nvMult: 1}
			monthMap[ym] = ma
			monthOrder = append(monthOrder, ym)
		}
		m := &ma.row
		m.Days++
		m.EndDate = d.Date
		m.EndAssets = d.TotalAssets
		m.NetFlow += d.NetFlow
		m.PnL += d.DayPnL
		m.Trades += d.Trades
		m.BuyAmount += d.BuyAmount
		m.SellAmount += d.SellAmount
		m.RealizedPnL += d.RealizedPnL
		m.Fees += d.Fees
		if d.DayPnL > 1e-9 {
			m.WinDays++
		} else if d.DayPnL < -1e-9 {
			m.LossDays++
		}
		ma.nvMult *= 1 + d.DayRetPct/100
	}
	out := []reportMonthly{}
	for _, ym := range monthOrder {
		ma := monthMap[ym]
		ma.row.ReturnPct = (ma.nvMult - 1) * 100
		out = append(out, ma.row)
	}
	return out
}
