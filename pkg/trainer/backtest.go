package trainer

import (
	"sort"

	"aiguling/pkg/backtest"
	"aiguling/pkg/model"
)

type Params struct {
	TopN          int
	BuyScore      float64
	SellScore     float64
	StopLossPct   float64
	RebalanceDays int
}

type Result struct {
	TotalReturn  float64
	AnnualReturn float64
	MaxDrawdown  float64
	SharpeRatio  float64
	Trades       int
	WinRate      float64
}

type scored struct {
	code  string
	score float64
	price float64
}

type series struct {
	scores []float64
	prices []float64
	index  map[string]int
}

// Backtest 跨标的组合回测。评分复用 pkg/backtest 的 0~5 综合评分，
// 使进化参数与实际策略使用同一量纲；同时纳入止损，避免止损参数无效。
func Backtest(bars map[string][]model.Bar, params Params) Result {
	cash := 1000000.0
	initCash := cash
	positions := map[string]int{}
	avgCost := map[string]float64{}
	trades := 0
	peak := cash
	maxDD := 0.0
	if params.TopN < 1 {
		params.TopN = 1
	}

	dateSet := map[string]bool{}
	all := map[string]*series{}
	for code, cb := range bars {
		if len(cb) == 0 {
			continue
		}
		sort.Slice(cb, func(i, j int) bool { return cb[i].Date < cb[j].Date })
		s := &series{scores: backtest.Scores(cb), index: make(map[string]int, len(cb))}
		for i, b := range cb {
			s.index[b.Date] = i
			s.prices = append(s.prices, b.Close)
			dateSet[b.Date] = true
		}
		all[code] = s
	}

	dates := make([]string, 0, len(dateSet))
	for d := range dateSet {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	for _, date := range dates {
		var cands []scored
		for code, s := range all {
			i, ok := s.index[date]
			if !ok {
				continue
			}
			cands = append(cands, scored{code, s.scores[i], s.prices[i]})
		}
		sort.Slice(cands, func(i, j int) bool { return cands[i].score > cands[j].score })

		// 卖出：先止损，再趋势转弱。
		for code, shares := range positions {
			i, ok := all[code].index[date]
			if !ok {
				continue
			}
			price := all[code].prices[i]
			stop := params.StopLossPct < 0 && price <= avgCost[code]*(1+params.StopLossPct)
			weak := all[code].scores[i] < params.SellScore
			if !stop && !weak {
				continue
			}
			cash += float64(shares) * price
			if price > 0 {
				trades++
			}
			delete(positions, code)
			delete(avgCost, code)
		}

		budget := cash / float64(params.TopN)
		buyCount := 0
		for _, c := range cands {
			if buyCount >= params.TopN {
				break
			}
			if _, held := positions[c.code]; held {
				continue
			}
			if c.score < params.BuyScore || c.price <= 0 {
				continue
			}
			shares := int(budget/c.price/100) * 100
			if shares < 100 {
				continue
			}
			cost := float64(shares) * c.price
			if cash < cost {
				continue
			}
			cash -= cost
			positions[c.code] = shares
			avgCost[c.code] = c.price
			buyCount++
			trades++
		}

		total := cash
		for code, shares := range positions {
			i, ok := all[code].index[date]
			if ok {
				total += float64(shares) * all[code].prices[i]
			}
		}
		if total > peak {
			peak = total
		}
		if peak > 0 {
			if dd := (peak - total) / peak; dd > maxDD {
				maxDD = dd
			}
		}
	}

	// 最后一个交易日收盘强制平仓，避免持仓按成本或旧价估算。
	if len(dates) > 0 {
		last := dates[len(dates)-1]
		for code, shares := range positions {
			i, ok := all[code].index[last]
			if ok {
				cash += float64(shares) * all[code].prices[i]
			}
		}
	}
	totalReturn := (cash - initCash) / initCash
	return Result{
		TotalReturn:  totalReturn,
		AnnualReturn: totalReturn,
		MaxDrawdown:  maxDD,
		Trades:       trades,
		WinRate:      0.5,
	}
}
