// Package dailyreview 构建每日收盘复盘：汇总当日交易、自主决策、数据与日志，
// 形成下一交易日市场评估与可直接注入决策提示词的先导上下文。
package dailyreview

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

var cst = time.FixedZone("Asia/Shanghai", 8*3600)

type Options struct {
	IndexCode    string
	MinPositions int
	MaxPositions int
	Now          time.Time
	Trigger      string
	Force        bool
}

// Build 生成指定用户指定交易日的复盘记录。纯本地汇总，不发起网络请求。
func Build(db *store.DB, uid int64, date string, opt Options) (*model.DailyReview, error) {
	if db == nil {
		return nil, fmt.Errorf("复盘存储不可用")
	}
	us := db.User(uid)
	now := opt.Now
	if now.IsZero() {
		now = time.Now()
	}
	genAt := now.In(cst).Format("2006-01-02 15:04:05")
	nextDay := db.NextTradingDay(date)

	r := &model.DailyReview{
		UserID:          uid,
		Date:            date,
		NextTradingDate: nextDay,
		Status:          "complete",
		Trigger:         opt.Trigger,
		GeneratedAt:     genAt,
		Trading: model.TradingReview{
			SnapshotAt: genAt, Positions: []model.ReviewPosition{}, Trades: []model.ReviewTrade{},
		},
		Decisions: model.DecisionReview{
			ModeCounts: map[string]int{}, GateStatus: map[string]int{},
			TopRejects: []model.ReviewReject{}, TopDecisions: []model.ReviewDecision{},
		},
		Data: model.DataReview{
			TraceModels: []string{}, TraceSummaries: []string{}, DataGaps: []string{},
		},
		Logs: model.LogReview{ByCategory: map[string]int{}, RecentErrors: []model.ReviewLog{}},
		Assessment: model.NextDayAssessment{
			KeyPoints: []string{}, WatchItems: []string{}, Constraints: []string{},
			ActionPlan: []string{}, Sellable: []model.ReviewSellable{},
		},
	}
	gaps := []string{}

	// ---- 账户与账本 ----
	ledger, hasLedger := us.LedgerByDate(date)
	_, prevAssets, hasPrevAssets := us.PrevLedgerAssets(date)
	acct, acctErr := us.LoadAccount()
	if acctErr != nil || acct == nil {
		acct = &model.Account{Positions: []model.Position{}}
		gaps = append(gaps, "账户/持仓快照读取失败")
	}
	trades := us.ReportTrades(date, date)
	flows := us.ReportFlows(date, date)
	netFlow := 0.0
	for _, f := range flows {
		switch f.Type {
		case "deposit":
			netFlow += f.Amount
		case "withdraw":
			netFlow -= f.Amount
		}
	}

	tr := &r.Trading
	if hasLedger {
		tr.TotalAssets = ledger.TotalAssets
		tr.Cash = ledger.Cash
		tr.PositionCount = ledger.Positions
	} else {
		tr.TotalAssets = acct.TotalAssets()
		tr.Cash = acct.Cash
		tr.PositionCount = acct.PositionCount()
		gaps = append(gaps, "缺少当日账本快照，账户指标使用当前快照")
		r.Status = "partial"
	}
	tr.PrevAssets = prevAssets
	tr.NetFlow = netFlow
	tr.InvestedCapital = acct.InvestedCapital
	if hasLedger && hasPrevAssets && prevAssets > 0 {
		tr.DayPnL = tr.TotalAssets - prevAssets - netFlow
		denom := prevAssets + 0.5*netFlow
		if denom > 0 {
			tr.DayRetPct = tr.DayPnL / denom * 100
		}
	} else if hasLedger {
		tr.DayPnL = ledger.DayProfit
		tr.DayRetPct = ledger.DayProfitPct * 100
	}

	// ---- 持仓（记录当时快照；下一交易日起全部为可卖数量，T+1 仅限制买入当日）----
	for _, p := range acct.Positions {
		rp := model.ReviewPosition{
			Code: p.Code, Name: p.Name, Shares: p.Shares, AvgCost: p.AvgCost,
			CurrentPrice: p.CurrentPrice, MarketValue: p.MarketValue, Profit: p.Profit,
			ProfitPct: p.ProfitPct * 100, BuyDate: p.BuyDate, TodayBuyShares: p.TodayBuyShares,
			TodayBuyDate: p.TodayBuyDate, SellableNext: p.Shares, StopLossTriggered: p.StopLossTriggered,
		}
		tr.Positions = append(tr.Positions, rp)
	}
	sort.Slice(tr.Positions, func(i, j int) bool {
		if tr.Positions[i].MarketValue != tr.Positions[j].MarketValue {
			return tr.Positions[i].MarketValue > tr.Positions[j].MarketValue
		}
		return tr.Positions[i].Code < tr.Positions[j].Code
	})

	// ---- 成交汇总 ----
	for i, t := range trades {
		fees := t.Commission + t.StampTax + t.TransferFee
		tr.TradeCount++
		tr.Fees += fees
		switch t.Side {
		case "buy":
			tr.BuyCount++
			tr.BuyAmount += t.Amount
		case "sell":
			tr.SellCount++
			tr.SellAmount += t.Amount
			tr.RealizedPnL += t.RealizedPnL
			if t.CostBasis > 0 {
				switch {
				case t.RealizedPnL > 0:
					tr.WinSells++
				case t.RealizedPnL < 0:
					tr.LossSells++
				}
			}
		}
		if i < 50 {
			tr.Trades = append(tr.Trades, model.ReviewTrade{
				ID: t.ID, Time: t.Time.In(cst).Format("15:04:05"), Code: t.Code, Name: t.Name, Side: t.Side,
				Shares: t.Shares, Price: t.Price, Amount: t.Amount, Fees: fees, RealizedPnL: t.RealizedPnL,
				StrategyID: t.StrategyID, Source: t.Source, DecisionID: t.DecisionID, Reason: truncate(t.Reason, 80),
			})
		}
	}
	if tr.WinSells+tr.LossSells > 0 {
		tr.WinRatePct = float64(tr.WinSells) / float64(tr.WinSells+tr.LossSells) * 100
	}

	// ---- 自主决策流水 / 运行 / 盘前计划 ----
	logsList := us.DecisionsOn(date)
	dr := &r.Decisions
	dr.PreopenRounds = us.PreopenCountOn(date)
	allDecisions := make([]model.ReviewDecision, 0, len(logsList))
	for _, d := range logsList {
		dr.Total++
		switch d.Action {
		case "buy":
			dr.Buy++
		case "sell":
			dr.Sell++
		default:
			dr.Hold++
		}
		if d.Executed {
			dr.Executed++
		} else {
			dr.NotExecuted++
		}
		if d.PlayerOverride {
			dr.PlayerOverride++
		}
		if d.Mode != "" {
			dr.ModeCounts[d.Mode]++
		}
		allDecisions = append(allDecisions, model.ReviewDecision{
			ID: d.ID, CreatedAt: d.CreatedAt.In(cst).Format("15:04:05"), Code: d.Code, Name: d.Name,
			Action: d.Action, Shares: d.Shares, Price: d.Price, Score: d.Score, Executed: d.Executed,
			Mode: d.Mode, Status: d.Status, TraceID: d.TraceID, Reason: truncate(d.Reason, 160),
		})
	}
	dr.TopDecisions = selectKeyDecisions(allDecisions, 20)
	recTotal, gateStats, _, _, rejects := us.DecisionRecordStatsOn(date)
	dr.RecordsTotal = recTotal
	dr.GateStatus = gateStats
	dr.Passed = gateStats["passed"]
	dr.Rejected = gateStats["rejected"] + gateStats["blocked"]
	dr.Planned = gateStats["planned"]
	dr.Recorded = gateStats["recorded"]
	dr.Candidate = gateStats["candidate"]
	dr.TopRejects = rejects
	dr.Opportunity = us.OpportunityMetrics(date, date)
	runs := us.AutoRunsOn(date, 200)
	dr.RunsTotal = len(runs)
	for _, run := range runs {
		switch run.Status {
		case "success", "done", "completed":
			dr.RunsOK++
		case "failed", "error":
			dr.RunsFailed++
		case "skipped", "stale":
			dr.RunsSkipped++
		}
	}

	// ---- AI 流水 ----
	traces := us.TracesOn(date)
	da := &r.Data
	da.DecisionRecords = recTotal
	da.Traces = len(traces)
	modelsSeen := map[string]bool{}
	summarySeen := map[string]bool{}
	var latencySum int64
	for _, t := range traces {
		if t.Model != "" && !modelsSeen[t.Model] {
			modelsSeen[t.Model] = true
			da.TraceModels = append(da.TraceModels, t.Model)
		}
		da.TraceTokens += t.OutTokens
		da.TraceCostUSD += t.CostUSD
		if strings.TrimSpace(t.Fallback) != "" {
			da.TraceFallbacks++
		}
		latencySum += t.LatencyMS
		if s := strings.TrimSpace(t.Summary); s != "" && !summarySeen[s] && len(da.TraceSummaries) < 5 {
			summarySeen[s] = true
			da.TraceSummaries = append(da.TraceSummaries, truncate(s, 140))
		}
	}
	sort.Strings(da.TraceModels)
	if len(traces) > 0 {
		da.TraceLatencyAvg = latencySum / int64(len(traces))
	}

	// ---- 运行日志 ----
	sl := us.SystemLogsOn(date, 1000)
	lg := &r.Logs
	lg.Total = len(sl)
	for _, x := range sl {
		if x.Category != "" {
			lg.ByCategory[x.Category]++
		}
		lvl := strings.ToLower(x.Level)
		if lvl == "error" || lvl == "fatal" {
			lg.Errors++
			if len(lg.RecentErrors) < 10 {
				lg.RecentErrors = append(lg.RecentErrors, model.ReviewLog{
					Time: x.CreatedAt, Category: x.Category, Level: x.Level, Source: x.Source,
					Message: truncate(x.Message, 180),
				})
			}
		} else if lvl == "warn" || lvl == "warning" {
			lg.Warns++
		}
	}

	// ---- 市场数据 ----
	var ms, prevMs *model.MarketReviewStats
	if s, ok := db.MarketDailyByDate(date); ok {
		v := marketStats(s)
		ms = &v
		da.MarketStats = ms
	} else {
		gaps = append(gaps, "缺少当日市场宽度统计")
		r.Status = "partial"
	}
	if s, ok := db.MarketDailyBefore(date); ok {
		v := marketStats(s)
		prevMs = &v
		da.PrevMarketStats = prevMs
	}
	if strings.TrimSpace(opt.IndexCode) != "" {
		bars := db.LoadDailyBars(opt.IndexCode, 60)
		var latest, prev *model.DailyBar
		for i := range bars {
			if bars[i].Date > date {
				continue
			}
			prev = latest
			latest = &bars[i]
		}
		da.IndexCode = opt.IndexCode
		if latest != nil {
			da.IndexClose = latest.Close
			if latest.Date != date {
				gaps = append(gaps, "指数日线未更新至当日（最新 "+latest.Date+"）")
			}
			if prev != nil && prev.Close > 0 {
				da.IndexPrevClose = prev.Close
				da.IndexPct = (latest.Close - prev.Close) / prev.Close * 100
			}
		}
	}
	if da.IndexClose <= 0 {
		if avg, cnt, ok := db.MarketSnapshotEqualWeight(date); ok {
			da.EqualWeightPct = avg
			da.EqualWeightCount = cnt
		} else if strings.TrimSpace(opt.IndexCode) != "" {
			gaps = append(gaps, "缺少指数日线数据")
		}
	}
	da.DataGaps = gaps

	// ---- 下一交易日评估 ----
	assess := buildAssessment(r, ms, prevMs, opt)
	r.Assessment = assess
	r.Summary = assess.Summary
	r.PriorContext = BuildPriorContext(r)
	return r, nil
}

func marketStats(s store.MarketDailyStat) model.MarketReviewStats {
	total := s.Up + s.Down + s.Flat
	breadth := 0.0
	if total > 0 {
		breadth = float64(s.Up) / float64(total) * 100
	}
	brokenRate := 0.0
	if s.LimitUp+s.Broken > 0 {
		brokenRate = float64(s.Broken) / float64(s.LimitUp+s.Broken) * 100
	}
	return model.MarketReviewStats{
		Date: s.Date, Up: s.Up, Down: s.Down, Flat: s.Flat, LimitUp: s.LimitUp, LimitDown: s.LimitDown,
		Broken: s.Broken, Amount: s.Amount, Temperature: s.Temperature,
		BreadthPct: breadth, BrokenRatePct: brokenRate,
	}
}

func buildAssessment(r *model.DailyReview, ms, prev *model.MarketReviewStats, opt Options) model.NextDayAssessment {
	a := model.NextDayAssessment{
		Score: 50, Bias: "neutral", BiasLabel: "震荡", RiskLevel: "medium", RiskLabel: "中",
		KeyPoints: []string{}, WatchItems: []string{}, Constraints: []string{}, ActionPlan: []string{},
		Sellable: []model.ReviewSellable{},
	}
	score := 50.0
	signals := 0
	if ms != nil {
		signals += 2
		score += (ms.BreadthPct - 50) * 0.4
		diff := float64(ms.LimitUp - ms.LimitDown)
		score += math.Max(-12, math.Min(12, diff*1.5))
		if ms.BrokenRatePct > 25 {
			score -= math.Min(12, (ms.BrokenRatePct-25)*0.35)
		} else if ms.LimitUp+ms.Broken > 0 {
			score += 2
		}
		if ms.Temperature > 0 {
			signals++
			score += clamp((float64(ms.Temperature)-50)*0.15, -8, 8)
		}
		if prev != nil && prev.BreadthPct > 0 {
			signals++
			score += clamp((ms.BreadthPct-prev.BreadthPct)*0.12, -5, 5)
		}
	}
	marketPct := 0.0
	hasMarketMove := false
	if r.Data.IndexPrevClose > 0 && r.Data.IndexClose > 0 {
		marketPct = r.Data.IndexPct
		hasMarketMove = true
	} else if r.Data.EqualWeightCount > 0 {
		marketPct = r.Data.EqualWeightPct
		hasMarketMove = true
	}
	if hasMarketMove {
		signals += 2
		score += clamp(marketPct*4, -12, 12)
	}
	score = clamp(score, 0, 100)
	a.Score = int(math.Round(score))
	switch {
	case score >= 60:
		a.Bias, a.BiasLabel = "bull", "偏多"
	case score <= 40:
		a.Bias, a.BiasLabel = "bear", "偏空"
	default:
		a.Bias, a.BiasLabel = "neutral", "震荡"
	}

	highRisk := score <= 30 || (ms != nil && (ms.LimitDown >= 10 || ms.BrokenRatePct >= 35)) || (hasMarketMove && marketPct <= -2)
	midRisk := score < 45 || (ms != nil && (ms.LimitDown >= 3 || ms.BrokenRatePct >= 20)) || (hasMarketMove && marketPct <= -1)
	switch {
	case highRisk:
		a.RiskLevel, a.RiskLabel = "high", "高"
	case midRisk:
		a.RiskLevel, a.RiskLabel = "medium", "中"
	default:
		a.RiskLevel, a.RiskLabel = "low", "低"
	}
	conf := 25 + signals*10
	if r.Status == "partial" {
		conf -= 10
	}
	if len(r.Data.DataGaps) > 0 {
		conf -= 5
	}
	a.Confidence = int(math.Max(15, math.Min(90, float64(conf))))

	// 要点
	if ms != nil {
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("市场宽度：上涨 %d / 下跌 %d / 平盘 %d，上涨占比 %.1f%%", ms.Up, ms.Down, ms.Flat, ms.BreadthPct))
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("涨跌停：涨停 %d / 跌停 %d，炸板 %d（炸板率 %.1f%%），情绪温度 %d", ms.LimitUp, ms.LimitDown, ms.Broken, ms.BrokenRatePct, ms.Temperature))
		if prev != nil && prev.Date != "" {
			delta := ms.BreadthPct - prev.BreadthPct
			a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("宽度较上一交易日（%s）变化 %+.1f 个百分点", prev.Date, delta))
		}
	} else {
		a.KeyPoints = append(a.KeyPoints, "当日市场宽度统计缺失，次日情绪判断置信度下降")
	}
	if r.Data.IndexClose > 0 {
		label := r.Data.IndexCode
		switch strings.ToLower(label) {
		case "sh000300":
			label = "沪深300"
		case "sh000001":
			label = "上证指数"
		case "sz399001":
			label = "深证成指"
		case "sz399006":
			label = "创业板指"
		}
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("%s：收盘 %.2f，涨跌幅 %+.2f%%", label, r.Data.IndexClose, r.Data.IndexPct))
	} else if r.Data.EqualWeightCount > 0 {
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("全市场等权平均涨跌幅：%+.2f%%（样本 %d 只）", r.Data.EqualWeightPct, r.Data.EqualWeightCount))
	}
	tr := r.Trading
	a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("账户：总资产 %.2f 元，当日盈亏 %+.2f 元（%+.2f%%），现金 %.2f 元", tr.TotalAssets, tr.DayPnL, tr.DayRetPct, tr.Cash))
	a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("交易：%d 笔（买 %d / 卖 %d），已实现盈亏 %+.2f 元，费用 %.2f 元", tr.TradeCount, tr.BuyCount, tr.SellCount, tr.RealizedPnL, tr.Fees))
	dr := r.Decisions
	a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("自主决策：共 %d 条（买 %d / 卖 %d / 观望 %d），已执行 %d 条；盘前计划 %d 轮；运行 %d 次（成功 %d / 失败 %d）", dr.Total, dr.Buy, dr.Sell, dr.Hold, dr.Executed, dr.PreopenRounds, dr.RunsTotal, dr.RunsOK, dr.RunsFailed))
	if dr.Rejected > 0 {
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("证据链拦截/拒绝 %d 条，主要原因为风控或资格约束", dr.Rejected))
	}
	op := dr.Opportunity
	if op.TotalOrders > 0 {
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("执行质量：AI 委托 %d 笔，成交 %d 笔，未成交率 %.1f%%，信号失效撤单率 %.1f%%（%d 笔）",
			op.TotalOrders, op.FilledOrders, op.UnfilledRatePct, op.SignalCancelRatePct, op.SignalCancelOrders))
		if op.MissedBuyOrders > 0 {
			a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("机会成本：未成交/过期买单 %d 笔，错过候选后续 1 日平均涨跌 %+.2f%%", op.MissedBuyOrders, op.MissedFollowReturnPct))
		}
	}
	if op.LedgerDays > 0 {
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("空仓时间占比 %.1f%%（%d/%d 个交易日收盘空仓，日频口径）", op.IdleDaysPct, op.IdleDays, op.LedgerDays))
	}
	if r.Data.Traces > 0 || r.Logs.Errors > 0 {
		a.KeyPoints = append(a.KeyPoints, fmt.Sprintf("模型与日志：AI 流水 %d 次、降级 %d 次；运行日志 %d 条，其中错误 %d 条", r.Data.Traces, r.Data.TraceFallbacks, r.Logs.Total, r.Logs.Errors))
	}
	if len(r.Data.DataGaps) > 0 {
		a.KeyPoints = append(a.KeyPoints, "数据缺口："+strings.Join(r.Data.DataGaps, "；"))
	}

	// 可卖与约束（T+1：今日买入下一交易日可卖）
	todayBoughtShares := 0
	for _, p := range tr.Positions {
		a.Sellable = append(a.Sellable, model.ReviewSellable{
			Code: p.Code, Name: p.Name, Shares: p.Shares, TodayBuy: p.TodayBuyShares, BuyDate: p.BuyDate,
		})
		todayBoughtShares += p.TodayBuyShares
	}
	if len(a.Sellable) == 0 {
		a.Constraints = append(a.Constraints, "T+1：当前无可卖持仓")
	} else if todayBoughtShares > 0 {
		a.Constraints = append(a.Constraints, fmt.Sprintf("T+1：今日买入 %d 股下一交易日可卖出，下一交易日全部持仓共 %d 股可卖", todayBoughtShares, totalSellable(a.Sellable)))
	} else {
		a.Constraints = append(a.Constraints, fmt.Sprintf("T+1：下一交易日全部持仓共 %d 股可卖", totalSellable(a.Sellable)))
	}
	if tr.TotalAssets > 0 {
		cashPct := tr.Cash / tr.TotalAssets * 100
		a.Constraints = append(a.Constraints, fmt.Sprintf("仓位约束：当前持仓 %d 只，现金占比 %.1f%%", len(tr.Positions), cashPct))
	}
	if opt.MinPositions > 0 || opt.MaxPositions > 0 {
		a.Constraints = append(a.Constraints, fmt.Sprintf("持仓数量目标：%d~%d 只（下限为软目标，风控降仓优先）", opt.MinPositions, opt.MaxPositions))
	}
	if a.RiskLevel == "high" {
		a.Constraints = append(a.Constraints, "风险等级高：优先控制新开仓与追高，严格执行止损/破位退出")
		a.ActionPlan = append(a.ActionPlan, "开盘先核验指数与市场宽度是否继续走弱；若继续恶化，以减仓和防守为主，不主动扩大仓位")
	} else if a.RiskLevel == "medium" {
		a.Constraints = append(a.Constraints, "风险等级中：控制单笔仓位，优先低吸分批而非追涨")
		a.ActionPlan = append(a.ActionPlan, "结合开盘竞价与分时强弱，按量化草案与复核结果执行，单轮最多按策略上限交易")
	} else {
		a.Constraints = append(a.Constraints, "风险等级低：可按策略计划执行，但仍受单票权重与现金约束")
		a.ActionPlan = append(a.ActionPlan, "市场环境相对友好，可按策略计划低吸核心池候选，同时保留止损纪律")
	}
	if r.Logs.Errors > 0 || r.Data.TraceFallbacks > 0 {
		a.Constraints = append(a.Constraints, "先检查前一交易日错误日志与模型降级原因，确认数据/模型链恢复后再扩大操作")
	}
	if dr.RunsFailed > 0 {
		a.Constraints = append(a.Constraints, fmt.Sprintf("前一交易日自主运行失败 %d 次，先核对失败原因再恢复自动执行", dr.RunsFailed))
	}
	if op.TotalOrders >= 3 && op.UnfilledRatePct >= 60 {
		a.Constraints = append(a.Constraints, fmt.Sprintf("AI 挂单未成交率 %.1f%% 偏高：下一交易日复核买区/让价档位与信号时效，避免只挂不成交", op.UnfilledRatePct))
	}
	if op.MissedBuyOrders >= 2 && op.MissedFollowReturnPct >= 2 {
		a.Constraints = append(a.Constraints, fmt.Sprintf("错过候选后续 1 日平均涨 +%.2f%%：低吸未成交时，高信心/强信号可按阶梯规则果断小幅追价", op.MissedFollowReturnPct))
	}

	// 关注列表
	for i, p := range tr.Positions {
		if i >= 8 {
			break
		}
		note := fmt.Sprintf("持仓 %s %s：%d 股，浮盈 %+.2f%%", p.Code, p.Name, p.Shares, p.ProfitPct)
		if p.TodayBuyShares > 0 {
			note += fmt.Sprintf("（今日买入 %d 股，下一交易日可卖）", p.TodayBuyShares)
		}
		if p.StopLossTriggered {
			note += " [已触发止损标记]"
		}
		a.WatchItems = append(a.WatchItems, note)
	}
	for i := len(dr.TopDecisions) - 1; i >= 0 && len(a.WatchItems) < 12; i-- {
		d := dr.TopDecisions[i]
		if d.Action == "buy" || d.Action == "sell" {
			a.WatchItems = append(a.WatchItems, fmt.Sprintf("前日决策 %s %s：%s %d 股（执行=%v，状态=%s）", d.Code, d.Name, d.Action, d.Shares, d.Executed, d.Status))
		}
	}
	if len(a.WatchItems) == 0 {
		a.WatchItems = append(a.WatchItems, "暂无持仓与前日交易决策，下一交易日以市场评估和候选池信号为主")
	}
	if len(a.ActionPlan) < 2 {
		a.ActionPlan = append(a.ActionPlan, "将本复盘作为先导条件，结合当日实时行情、资讯与量化草案再决策；不得机械照搬前日结论")
	}

	a.Summary = fmt.Sprintf("市场%s（评分 %d，置信度 %d%%，风险%s）；账户当日 %+.2f 元（%+.2f%%），成交 %d 笔，已实现 %+.2f 元；自主决策 %d 条、执行 %d 条。下一交易日%s，%s。",
		a.BiasLabel, a.Score, a.Confidence, a.RiskLabel, tr.DayPnL, tr.DayRetPct, tr.TradeCount, tr.RealizedPnL, dr.Total, dr.Executed, a.BiasLabel, a.ActionPlan[0])
	return a
}

func totalSellable(list []model.ReviewSellable) int {
	n := 0
	for _, x := range list {
		n += x.Shares
	}
	return n
}

// BuildPriorContext 将复盘记录压缩为下一交易日决策提示词的先导上下文。
func BuildPriorContext(r *model.DailyReview) string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "复盘交易日：%s（下一交易日：%s，复盘状态：%s）\n", r.Date, r.NextTradingDate, r.Status)
	if a := r.Assessment; a.Score > 0 || a.BiasLabel != "" {
		fmt.Fprintf(&b, "【次日市场评估】%s · 评分 %d/100 · 置信度 %d%% · 风险等级%s\n", a.BiasLabel, a.Score, a.Confidence, a.RiskLabel)
	}
	if ms := r.Data.MarketStats; ms != nil {
		fmt.Fprintf(&b, "【市场数据】涨 %d / 跌 %d / 平 %d，涨停 %d / 跌停 %d / 炸板 %d（炸板率 %.1f%%），温度 %d，成交额 %.0f 亿；上涨占比 %.1f%%\n",
			ms.Up, ms.Down, ms.Flat, ms.LimitUp, ms.LimitDown, ms.Broken, ms.BrokenRatePct, ms.Temperature, ms.Amount/1e8, ms.BreadthPct)
	}
	if r.Data.IndexClose > 0 {
		fmt.Fprintf(&b, "【指数】%s 收盘 %.2f（%+.2f%%）\n", r.Data.IndexCode, r.Data.IndexClose, r.Data.IndexPct)
	} else if r.Data.EqualWeightCount > 0 {
		fmt.Fprintf(&b, "【全市场】等权平均涨跌幅 %+.2f%%（样本 %d 只）\n", r.Data.EqualWeightPct, r.Data.EqualWeightCount)
	}
	tr := r.Trading
	fmt.Fprintf(&b, "【账户与交易】总资产 %.2f 元，当日盈亏 %+.2f 元（%+.2f%%），现金 %.2f 元；成交 %d 笔（买%d/卖%d），已实现 %+.2f 元，胜率 %.1f%%，费用 %.2f 元\n",
		tr.TotalAssets, tr.DayPnL, tr.DayRetPct, tr.Cash, tr.TradeCount, tr.BuyCount, tr.SellCount, tr.RealizedPnL, tr.WinRatePct, tr.Fees)
	if len(tr.Positions) > 0 {
		b.WriteString("【持仓快照】")
		for i, p := range tr.Positions {
			if i >= 10 {
				fmt.Fprintf(&b, " 等 %d 只", len(tr.Positions))
				break
			}
			if i > 0 {
				b.WriteString("；")
			}
			fmt.Fprintf(&b, "%s %s %d股 浮盈%+.2f%%", p.Code, p.Name, p.Shares, p.ProfitPct)
			if p.TodayBuyShares > 0 {
				fmt.Fprintf(&b, "（今日买%d股，次日可卖）", p.TodayBuyShares)
			}
		}
		b.WriteString("\n")
	}
	dr := r.Decisions
	fmt.Fprintf(&b, "【自主决策】%d 条（买%d/卖%d/观望%d），执行 %d 条，证据链 passed=%d rejected=%d planned=%d；盘前计划 %d 轮；运行 %d 次（成功%d/失败%d）\n",
		dr.Total, dr.Buy, dr.Sell, dr.Hold, dr.Executed, dr.Passed, dr.Rejected, dr.Planned, dr.PreopenRounds, dr.RunsTotal, dr.RunsOK, dr.RunsFailed)
	op := dr.Opportunity
	if op.TotalOrders > 0 || op.LedgerDays > 0 {
		fmt.Fprintf(&b, "【执行质量与机会成本】AI委托 %d 笔（成交 %d），未成交率 %.1f%%，信号失效撤单率 %.1f%%；空仓时间占比 %.1f%%（%d/%d 交易日收盘空仓）",
			op.TotalOrders, op.FilledOrders, op.UnfilledRatePct, op.SignalCancelRatePct, op.IdleDaysPct, op.IdleDays, op.LedgerDays)
		if op.MissedBuyOrders > 0 {
			fmt.Fprintf(&b, "；未成交/过期买单 %d 笔，错过候选后续 1 日平均涨跌 %+.2f%%", op.MissedBuyOrders, op.MissedFollowReturnPct)
		}
		b.WriteString("\n")
	}
	if len(dr.TopRejects) > 0 {
		b.WriteString("【主要拒绝/拦截】")
		for i, x := range dr.TopRejects {
			if i >= 4 {
				break
			}
			if i > 0 {
				b.WriteString("；")
			}
			fmt.Fprintf(&b, "%s %s %s×%d", x.Code, x.Action, truncate(x.Reason, 40), x.Count)
		}
		b.WriteString("\n")
	}
	if len(dr.TopDecisions) > 0 {
		b.WriteString("【前日关键决策】")
		start := len(dr.TopDecisions) - 6
		if start < 0 {
			start = 0
		}
		for i := start; i < len(dr.TopDecisions); i++ {
			d := dr.TopDecisions[i]
			if i > start {
				b.WriteString("；")
			}
			fmt.Fprintf(&b, "%s %s %s %d股 执行=%v 状态=%s", d.CreatedAt, d.Code, d.Action, d.Shares, d.Executed, d.Status)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "【数据与日志】AI 流水 %d 次（降级 %d、平均延迟 %dms、模型 %s）；运行日志 %d 条，错误 %d 条，警告 %d 条\n",
		r.Data.Traces, r.Data.TraceFallbacks, r.Data.TraceLatencyAvg, strings.Join(r.Data.TraceModels, ","), r.Logs.Total, r.Logs.Errors, r.Logs.Warns)
	if len(r.Data.TraceSummaries) > 0 {
		fmt.Fprintf(&b, "【前日模型摘要】%s\n", truncate(r.Data.TraceSummaries[len(r.Data.TraceSummaries)-1], 200))
	}
	if len(r.Assessment.Constraints) > 0 {
		fmt.Fprintf(&b, "【次日约束】%s\n", strings.Join(r.Assessment.Constraints, "；"))
	}
	if len(r.Assessment.ActionPlan) > 0 {
		fmt.Fprintf(&b, "【次日计划要点】%s\n", strings.Join(r.Assessment.ActionPlan, "；"))
	}
	if len(r.Assessment.WatchItems) > 0 {
		fmt.Fprintf(&b, "【关注事项】%s\n", strings.Join(r.Assessment.WatchItems, "；"))
	}
	if len(r.Data.DataGaps) > 0 {
		fmt.Fprintf(&b, "【数据缺口】%s\n", strings.Join(r.Data.DataGaps, "；"))
	}
	b.WriteString("以上为上一交易日复盘先导支撑，不是必须照搬的指令；请结合当日实时行情、资讯、持仓与量化草案，自主判断沿用、修正或推翻。\n")
	return b.String()
}

// selectKeyDecisions 按 (code, action) 去重，优先保留已执行、其次保留最新一条，再按时间升序返回最多 max 条。
// 盘前复盘会为同一标的反复产出未执行计划，去重可避免先导上下文被重复流水占满。
func selectKeyDecisions(all []model.ReviewDecision, max int) []model.ReviewDecision {
	if len(all) == 0 {
		return []model.ReviewDecision{}
	}
	type key struct{ code, action string }
	best := map[key]int{}
	order := []key{}
	for i, d := range all {
		k := key{d.Code, d.Action}
		if idx, ok := best[k]; ok {
			cur := all[idx]
			replace := false
			if d.Executed && !cur.Executed {
				replace = true
			} else if d.Executed == cur.Executed && (d.CreatedAt > cur.CreatedAt || (d.CreatedAt == cur.CreatedAt && d.ID > cur.ID)) {
				replace = true
			}
			if replace {
				best[k] = i
			}
			continue
		}
		best[k] = i
		order = append(order, k)
	}
	out := make([]model.ReviewDecision, 0, len(order))
	for _, k := range order {
		out = append(out, all[best[k]])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		return out[i].ID < out[j].ID
	})
	if max > 0 && len(out) > max {
		out = out[len(out)-max:]
	}
	return out
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
