package store

import (
	"encoding/json"
	"log"
	"math"
	"strings"
	"time"

	"aiguling/pkg/model"
)

type eqSnap struct {
	SignalPrice  float64 `json:"signal_price"`
	OrderType    string  `json:"order_type"`
	LimitPrice   float64 `json:"limit_price"`
	Stop         float64 `json:"stop"`
	Target       float64 `json:"target"`
	EntryLow     float64 `json:"entry_low"`
	EntryHigh    float64 `json:"entry_high"`
	ATR          float64 `json:"atr"`
	ExperimentID string  `json:"experiment_id"`
	Variant      string  `json:"variant"`
	Bucket       int     `json:"bucket"`
}

func parseEQSnap(raw string) eqSnap {
	var s eqSnap
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &s)
	}
	return s
}

// ExecQuality 聚合 [start,end] 闭区间内该用户 AI 自动订单的执行质量：
// 限价挂单成交率、买点价格改善（信号价 vs 成交价）、卖点改善、摩擦成本占比、
// 已实现 R / 计划目标 R、等待时长，以及按 A/B 实验变体的分组对比。
func (u *UserStore) ExecQuality(start, end string) model.ExecQualitySummary {
	out := model.ExecQualitySummary{
		Start: start, End: end,
		Groups: []model.ExecQualityGroup{}, Facts: []model.ExecQualityFact{},
		Opportunity: u.OpportunityMetrics(start, end),
	}
	if u == nil || u.db == nil || u.db.db == nil {
		return out
	}
	endNext := nextDayKey(end)
	rows, err := u.db.db.Query(orderSelect+`
		WHERE user_id=? AND COALESCE(actor,'')='ai_auto'
		  AND created_at>=? AND created_at<?
		ORDER BY created_at DESC, id DESC`, u.uid, start, endNext)
	if err != nil {
		log.Printf("exec quality orders query: %v", err)
		return out
	}
	var orders []model.Order
	for rows.Next() {
		if o, err := scanOrder(rows); err == nil && o != nil {
			orders = append(orders, *o)
		}
	}
	_ = rows.Close()
	if len(orders) == 0 {
		return out
	}

	// 成交按订单聚合（费用、成交额、已实现盈亏、最后成交时间）。
	type fillAgg struct {
		shares   int
		amount   float64
		fees     float64
		realized float64
		lastTime string
	}
	fills := map[int64]*fillAgg{}
	trows, err := u.db.db.Query(`
		SELECT COALESCE(order_id,0), shares, amount, commission, stamp_tax,
		       COALESCE(transfer_fee,0), COALESCE(realized_pnl,0), time
		FROM trades WHERE user_id=? AND time>=? AND time<? AND COALESCE(order_id,0)>0`,
		u.uid, start, endNext)
	if err == nil {
		for trows.Next() {
			var oid int64
			var shares int
			var amount, comm, stamp, transfer, pnl float64
			var ts string
			if err := trows.Scan(&oid, &shares, &amount, &comm, &stamp, &transfer, &pnl, &ts); err != nil {
				continue
			}
			a := fills[oid]
			if a == nil {
				a = &fillAgg{}
				fills[oid] = a
			}
			a.shares += shares
			a.amount += amount
			a.fees += comm + stamp + transfer
			a.realized += pnl
			if ts > a.lastTime {
				a.lastTime = ts
			}
		}
		_ = trows.Close()
	}

	// 决策记录价格兜底：历史订单无 risk_json 快照时用同链路同标的的决策价作为信号价。
	decisionPrice := map[string]float64{}
	drows, derr := u.db.db.Query(`
		SELECT COALESCE(trace_id,''), code, price FROM decisions
		WHERE kind='record' AND user_id=? AND ts>=? AND ts<? ORDER BY ts ASC`, u.uid, start, endNext)
	if derr == nil {
		for drows.Next() {
			var trace, code string
			var price float64
			if err := drows.Scan(&trace, &code, &price); err == nil && trace != "" && price > 0 {
				decisionPrice[trace+"|"+code] = price
			}
		}
		_ = drows.Close()
	}

	type acc struct {
		orders, filled, limitOrders, limitFilled int
		buyFilled, sellFilled                    int
		buyImpN, sellImpN                        int
		buyImpSum, sellImpSum                    float64
		frictionSum                              float64
		frictionN                                int
		rSum                                     float64
		rN                                       int
		targetRSum                               float64
		targetRN                                 int
		waitSum                                  float64
		waitN                                    int
		realized                                 float64
	}
	all := &acc{}
	byVariant := map[string]*acc{}

	for _, o := range orders {
		snap := parseEQSnap(o.RiskJSON)
		f := model.ExecQualityFact{
			OrderID: o.ID, Code: o.Code, Name: o.Name, Side: o.Side, Action: o.Action,
			OrderType: o.OrderType, Status: o.Status, TraceID: o.TraceID, StrategyID: o.StrategyID,
			ExperimentID: snap.ExperimentID, Variant: snap.Variant,
			CreatedAt: o.CreatedAt.Format("2006-01-02 15:04:05"), UpdatedAt: o.UpdatedAt.Format("2006-01-02 15:04:05"),
			Shares: o.Shares, FilledShares: o.FilledShares, SignalPrice: snap.SignalPrice,
			LimitPrice: o.LimitPrice, StopPrice: snap.Stop, TargetPrice: snap.Target,
			AvgFillPrice: o.AvgFillPrice,
		}
		if f.OrderType == "" {
			f.OrderType = snap.OrderType
		}
		if f.LimitPrice <= 0 {
			f.LimitPrice = snap.LimitPrice
		}
		if f.SignalPrice <= 0 {
			f.SignalPrice = decisionPrice[o.TraceID+"|"+o.Code]
		}
		if a := fills[o.ID]; a != nil {
			f.FilledShares = a.shares
			f.Amount = a.amount
			f.Fees = a.fees
			f.RealizedPnL = a.realized
			if f.AvgFillPrice <= 0 && a.shares > 0 && a.amount > 0 {
				f.AvgFillPrice = a.amount / float64(a.shares)
			}
		} else if f.FilledShares > 0 && f.AvgFillPrice > 0 {
			f.Amount = float64(f.FilledShares) * f.AvgFillPrice
		}
		// 等待时长：创建→最后成交（或终态更新）
		if f.FilledShares > 0 && fills[o.ID] != nil && fills[o.ID].lastTime != "" {
			if t, err := time.ParseInLocation("2006-01-02 15:04:05", fills[o.ID].lastTime, time.Local); err == nil {
				if w := int(t.Sub(o.CreatedAt).Seconds()); w > 0 {
					f.WaitSeconds = w
				}
			}
		} else if !o.UpdatedAt.IsZero() && o.UpdatedAt.After(o.CreatedAt) {
			if w := int(o.UpdatedAt.Sub(o.CreatedAt).Seconds()); w > 0 {
				f.WaitSeconds = w
			}
		}
		if f.FilledShares > 0 && f.AvgFillPrice > 0 && f.SignalPrice > 0 {
			if f.Side == "buy" {
				f.PriceImprovePct = (f.SignalPrice - f.AvgFillPrice) / f.SignalPrice * 100
			} else if f.Side == "sell" {
				f.PriceImprovePct = (f.AvgFillPrice - f.SignalPrice) / f.SignalPrice * 100
			}
		}
		if f.Amount > 0 && f.Fees > 0 {
			f.FrictionPct = f.Fees / f.Amount * 100
		}
		// 已实现 R：卖出已实现每股盈亏 / 计划每股风险（信号价−止损价）；目标 R：(目标价−信号价)/风险。
		if f.Side == "sell" && f.FilledShares > 0 && f.SignalPrice > 0 && f.StopPrice > 0 && f.SignalPrice > f.StopPrice {
			riskPS := f.SignalPrice - f.StopPrice
			// 优先用成交额口径的已实现盈亏（反映真实成本），回退 trades.realized_pnl
			pnlPS := 0.0
			if f.RealizedPnL != 0 {
				pnlPS = f.RealizedPnL / float64(f.FilledShares)
			} else if f.AvgFillPrice > 0 {
				pnlPS = f.AvgFillPrice - f.SignalPrice
			}
			f.RealizedR = pnlPS / riskPS
			if f.TargetPrice > f.SignalPrice {
				f.TargetR = (f.TargetPrice - f.SignalPrice) / riskPS
			}
		}

		variant := f.Variant
		if variant == "" {
			variant = "unassigned"
		}
		g := byVariant[variant]
		if g == nil {
			g = &acc{}
			byVariant[variant] = g
		}
		for _, a := range []*acc{all, g} {
			a.orders++
			if f.OrderType == "limit" {
				a.limitOrders++
			}
			if f.FilledShares > 0 {
				a.filled++
				if f.Side == "buy" {
					a.buyFilled++
				} else if f.Side == "sell" {
					a.sellFilled++
				}
				if f.OrderType == "limit" {
					a.limitFilled++
				}
				if f.Side == "buy" && f.SignalPrice > 0 {
					a.buyImpN++
					a.buyImpSum += f.PriceImprovePct
				}
				if f.Side == "sell" && f.SignalPrice > 0 {
					a.sellImpN++
					a.sellImpSum += f.PriceImprovePct
				}
				if f.FrictionPct > 0 {
					a.frictionSum += f.FrictionPct
					a.frictionN++
				}
				if f.WaitSeconds > 0 {
					a.waitSum += float64(f.WaitSeconds)
					a.waitN++
				}
			}
			if f.RealizedR != 0 {
				a.rSum += f.RealizedR
				a.rN++
			}
			if f.TargetR > 0 {
				a.targetRSum += f.TargetR
				a.targetRN++
			}
			a.realized += f.RealizedPnL
		}
		if f.FilledShares > 0 {
			out.TotalFees += f.Fees
			out.TotalAmount += f.Amount
			out.TotalRealizedPnL += f.RealizedPnL
		}
		switch o.Status {
		case "canceled":
			out.Canceled++
		case "expired", "rejected":
			out.Expired++
		case "submitted", "trigger_wait":
			out.Pending++
		}
		if f.ExperimentID != "" {
			out.HasExperiment = true
		}
		if len(out.Facts) < 40 {
			out.Facts = append(out.Facts, f)
		}
	}

	out.Orders = all.orders
	out.Filled = all.filled
	out.LimitOrders = all.limitOrders
	out.LimitFilled = all.limitFilled
	out.FillRatePct = pctOf(all.filled, all.orders)
	out.BuyFilled = all.buyFilled
	out.SellFilled = all.sellFilled
	out.LimitFillRatePct = pctOf(all.limitFilled, all.limitOrders)
	out.AvgBuyImprovePct = avgOf(all.buyImpSum, all.buyImpN)
	out.AvgSellImprovePct = avgOf(all.sellImpSum, all.sellImpN)
	out.FrictionPct = avgOf(all.frictionSum, all.frictionN)
	out.AvgRealizedR = avgOf(all.rSum, all.rN)
	out.AvgTargetR = avgOf(all.targetRSum, all.targetRN)
	out.AvgWaitSeconds = avgOf(all.waitSum, all.waitN)
	if out.AvgTargetR > 0 {
		out.RRealizationPct = out.AvgRealizedR / out.AvgTargetR * 100
	}
	order := []string{"limit", "market", "unassigned"}
	seen := map[string]bool{}
	appendGroup := func(v string) {
		if seen[v] {
			return
		}
		a := byVariant[v]
		if a == nil {
			return
		}
		seen[v] = true
		label := "未分组（历史/关闭实验）"
		if v == "limit" {
			label = "限价低吸（实验组）"
		} else if v == "market" {
			label = "市价基准（对照组）"
		}
		out.Groups = append(out.Groups, model.ExecQualityGroup{
			Variant: v, Label: label, Orders: a.orders, Filled: a.filled,
			LimitOrders: a.limitOrders, LimitFilled: a.limitFilled,
			FillRatePct:      pctOf(a.filled, a.orders),
			LimitFillRatePct: pctOf(a.limitFilled, a.limitOrders),
			AvgBuyImprovePct: avgOf(a.buyImpSum, a.buyImpN), AvgSellImprovePct: avgOf(a.sellImpSum, a.sellImpN),
			FrictionPct: avgOf(a.frictionSum, a.frictionN), AvgRealizedR: avgOf(a.rSum, a.rN),
			AvgWaitSeconds: avgOf(a.waitSum, a.waitN), TotalRealizedPnL: a.realized,
		})
	}
	for _, v := range order {
		appendGroup(v)
	}
	for v := range byVariant {
		appendGroup(v)
	}
	return out
}

// OpportunityMetrics 计算 [start,end] 闭区间 AI 自动交易的机会成本与执行摩擦指标：
//   - 未成交率：AI 委托中最终无任何成交的比例；
//   - 信号失效撤单率：因“信号失效/跌破信号止损位”被撤的委托占全部 AI 委托比例（订单事件口径）；
//   - 空仓时间占比：账本中收盘持仓为 0 的交易日占比（日频口径，非分钟级）；
//   - 错过候选后续收益：未完全成交且已撤单/过期的 AI 买单，其后第 1 个交易日收盘价相对委托参考价（信号价，缺省限价）的平均涨跌幅。
func (u *UserStore) OpportunityMetrics(start, end string) model.OpportunityCostMetrics {
	var out model.OpportunityCostMetrics
	if u == nil || u.db == nil || u.db.db == nil || start == "" || end == "" {
		return out
	}
	endNext := nextDayKey(end)
	type missBuy struct {
		code      string
		orderDate string
		refPrice  float64
	}
	var missed []missBuy
	rows, err := u.db.db.Query(`
		SELECT code, side, shares, filled_shares, status, limit_price, COALESCE(risk_json,''), created_at
		FROM orders WHERE user_id=? AND COALESCE(actor,'')='ai_auto' AND created_at>=? AND created_at<?
		ORDER BY id ASC`, u.uid, start, endNext)
	if err == nil {
		for rows.Next() {
			var code, side, status, riskJSON, createdAt string
			var shares, filled int
			var limitPrice float64
			if err := rows.Scan(&code, &side, &shares, &filled, &status, &limitPrice, &riskJSON, &createdAt); err != nil {
				continue
			}
			out.TotalOrders++
			if filled > 0 {
				out.FilledOrders++
			}
			// 仅买方未完全成交且已撤单/过期的委托计入“错过候选”样本。
			if side != "buy" || filled >= shares || (status != "canceled" && status != "expired") {
				continue
			}
			ref := parseEQSnap(riskJSON).SignalPrice
			if ref <= 0 {
				ref = limitPrice
			}
			if ref <= 0 {
				continue
			}
			orderDate := createdAt
			if len(orderDate) >= 10 {
				orderDate = orderDate[:10]
			}
			missed = append(missed, missBuy{code: code, orderDate: orderDate, refPrice: ref})
		}
		_ = rows.Close()
	}
	if out.TotalOrders > 0 {
		out.UnfilledRatePct = pctOf(out.TotalOrders-out.FilledOrders, out.TotalOrders)
	}

	// 信号失效/跌破信号止损撤单数（事件表 detail 口径）。
	srows, serr := u.db.db.Query(`
		SELECT COUNT(DISTINCT e.ref_id) FROM events e
		JOIN orders o ON o.id=e.ref_id
		WHERE o.user_id=? AND COALESCE(o.actor,'')='ai_auto' AND o.created_at>=? AND o.created_at<?
		  AND e.kind='order_event' AND e.status='canceled'
		  AND (e.detail LIKE '%信号失效%' OR e.detail LIKE '%跌破信号止损%')`, u.uid, start, endNext)
	if serr == nil {
		var n int
		if srows.Next() {
			if err := srows.Scan(&n); err == nil {
				out.SignalCancelOrders = n
				out.SignalCancelRatePct = pctOf(n, out.TotalOrders)
			}
		}
		_ = srows.Close()
	}

	// 空仓时间占比（收盘账本口径）。
	lrows, lerr := u.db.db.Query(`SELECT COUNT(1), COALESCE(SUM(CASE WHEN positions=0 THEN 1 ELSE 0 END),0) FROM ledger WHERE user_id=? AND date>=? AND date<=?`, u.uid, start, end)
	if lerr == nil {
		var days, idle int
		if lrows.Next() {
			if err := lrows.Scan(&days, &idle); err == nil {
				out.LedgerDays = days
				out.IdleDays = idle
				out.IdleDaysPct = pctOf(idle, days)
			}
		}
		_ = lrows.Close()
	}

	// 错过候选后续 1 个交易日收盘涨跌幅（相对委托参考价）。
	out.MissedBuyOrders = len(missed)
	sumRet, nRet := 0.0, 0
	for _, mb := range missed {
		var nextClose float64
		err := u.db.db.QueryRow(`SELECT close FROM market_daily WHERE code=? AND trade_date>? AND close>0 ORDER BY trade_date ASC LIMIT 1`, mb.code, mb.orderDate).Scan(&nextClose)
		if err != nil || nextClose <= 0 || mb.refPrice <= 0 {
			continue
		}
		sumRet += (nextClose - mb.refPrice) / mb.refPrice * 100
		nRet++
	}
	if nRet > 0 {
		out.MissedFollowReturnPct = math.Round(sumRet/float64(nRet)*100) / 100
	}
	return out
}

func pctOf(n, d int) float64 {
	if d <= 0 {
		return 0
	}
	return math.Round(float64(n)/float64(d)*10000) / 100
}

func avgOf(sum float64, n int) float64 {
	if n <= 0 {
		return 0
	}
	return math.Round(sum/float64(n)*10000) / 10000
}
