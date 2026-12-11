// Package backtest 历史K线策略回测引擎
// 规则：MA20趋势 + 5日动量 + RSI(14) 修正合成评分（0~5），对照 AI 参数买卖
package backtest

import (
	"aiguling/pkg/config"
	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
	"math"
)

// Result 回测结果
type Result struct {
	Code        string        `json:"code"`
	Days        int           `json:"days"`
	Strategy    string        `json:"strategy"`
	Initial     float64       `json:"initial_cash"`
	Final       float64       `json:"final_assets"`
	ReturnPct   float64       `json:"return_pct"`
	MaxDrawdown float64       `json:"max_drawdown"` // 负值
	Trades      []TradePoint  `json:"trades"`
	Equity      []EquityPoint `json:"equity"`
	WinRate     float64       `json:"win_rate"`
	BuyCount    int           `json:"buy_count"`
	SellCount   int           `json:"sell_count"`
}

// TradePoint 回测交易点
type TradePoint struct {
	Date   string  `json:"date"`
	Side   string  `json:"side"`
	Price  float64 `json:"price"`
	Shares int     `json:"shares"`
	Reason string  `json:"reason"`
}

// EquityPoint 净值曲线点
type EquityPoint struct {
	Date   string  `json:"date"`
	Assets float64 `json:"assets"`
	Cash   float64 `json:"cash"`
}

// Run 在 bars 上执行回测（从后往前保留 days 根）
func Run(code string, bars []model.Bar, days int, strategy string, initial float64) Result {
	res := Result{Code: code, Initial: initial, Final: initial, Strategy: strategy}
	if len(bars) < 30 {
		res.Trades = []TradePoint{}
		res.Equity = []EquityPoint{}
		return res
	}
	if days > 0 && days < len(bars) {
		bars = bars[len(bars)-days:]
	}
	params := config.StrategyPresets(strategy)
	// 计算 MA5/MA20/RSI14
	n := len(bars)
	ma5 := ma(bars, 5)
	ma20 := ma(bars, 20)
	rsi14 := rsi(bars, 14)
	cash := initial
	shares := 0
	avgCost := 0.0
	peak := initial
	maxDD := 0.0
	closedWin, closedLoss := 0, 0
	buyCnt, sellCnt := 0, 0
	var trades []TradePoint
	var equity []EquityPoint
	for i := 14; i < n; i++ {
		b := bars[i]
		// 评分：趋势(MA20向上) + 动量(5日涨幅) + RSI 修正 → 0~5
		score := scoreOf(b, ma5, ma20, rsi14, i)
		// 卖出检查
		if shares > 0 {
			stop := avgCost*(1+params.StopLossPct) > b.Close
			take := avgCost*(1+params.TrailingTakeProfitPct) < b.Close
			if stop {
				cash += float64(shares) * b.Close
				trades = append(trades, TradePoint{b.Date, "sell", b.Close, shares, "止损"})
				sellCnt++
				if b.Close > avgCost {
					closedWin++
				} else {
					closedLoss++
				}
				shares = 0
				avgCost = 0
			} else if take {
				cash += float64(shares) * b.Close
				trades = append(trades, TradePoint{b.Date, "sell", b.Close, shares, "止盈"})
				sellCnt++
				closedWin++
				shares = 0
				avgCost = 0
			} else if score <= params.SellScore && i > 20 {
				cash += float64(shares) * b.Close
				trades = append(trades, TradePoint{b.Date, "sell", b.Close, shares, "趋势转弱"})
				sellCnt++
				if b.Close > avgCost {
					closedWin++
				} else {
					closedLoss++
				}
				shares = 0
				avgCost = 0
			}
		}
		// 买入检查（评分达标 + 现金充足）
		if shares == 0 && score >= params.BuyScore {
			// 按 20% 仓位买入，按品种整手
			lot := instrument.Lot(code)
			if lot <= 0 {
				lot = 100
			}
			alloc := cash * 0.2 / b.Close
			buyShares := int(alloc/float64(lot)) * lot
			if buyShares >= lot && float64(buyShares)*b.Close <= cash {
				cost := float64(buyShares) * b.Close
				cash -= cost
				shares = buyShares
				avgCost = b.Close
				trades = append(trades, TradePoint{b.Date, "buy", b.Close, buyShares, "评分达标"})
				buyCnt++
			}
		}
		assets := cash + float64(shares)*b.Close
		if assets > peak {
			peak = assets
		}
		if peak > 0 {
			dd := (assets - peak) / peak * 100
			if dd < maxDD {
				maxDD = dd
			}
		}
		equity = append(equity, EquityPoint{b.Date, assets, cash})
	}
	res.Final = cash + float64(shares)*bars[n-1].Close
	res.ReturnPct = (res.Final - initial) / initial * 100
	res.MaxDrawdown = maxDD
	res.BuyCount = buyCnt
	res.SellCount = sellCnt
	if closedWin+closedLoss > 0 {
		res.WinRate = float64(closedWin) / float64(closedWin+closedLoss) * 100
	}
	res.Trades = trades
	res.Equity = equity
	return res
}

func ma(bars []model.Bar, w int) []float64 {
	out := make([]float64, len(bars))
	for i := range bars {
		if i < w-1 {
			out[i] = 0
			continue
		}
		sum := 0.0
		for j := i - w + 1; j <= i; j++ {
			sum += bars[j].Close
		}
		out[i] = sum / float64(w)
	}
	return out
}

func rsi(bars []model.Bar, w int) []float64 {
	out := make([]float64, len(bars))
	for i := range bars {
		if i < w {
			out[i] = 50
			continue
		}
		gain, loss := 0.0, 0.0
		for j := i - w + 1; j <= i; j++ {
			chg := bars[j].Close - bars[j-1].Close
			if chg >= 0 {
				gain += chg
			} else {
				loss -= chg
			}
		}
		if loss == 0 {
			out[i] = 100
		} else {
			out[i] = 100 - 100/(1+gain/loss)
		}
	}
	return out
}

// Scores 计算每根K线的 0~5 综合评分，供单标的回测与跨标的参数进化复用。
func Scores(bars []model.Bar) []float64 {
	ma5 := ma(bars, 5)
	ma20 := ma(bars, 20)
	rsi14 := rsi(bars, 14)
	out := make([]float64, len(bars))
	for i := range bars {
		out[i] = scoreOf(bars[i], ma5, ma20, rsi14, i)
	}
	return out
}

func scoreOf(b model.Bar, ma5, ma20, rsi14 []float64, i int) float64 {
	score := 2.5
	// 趋势：MA20 上行
	if ma20[i] > 0 && i > 0 && ma20[i] > ma20[i-1] {
		score += 1.0
	} else {
		score -= 1.0
	}
	// 动量：5日涨幅
	if i >= 5 && b.Close > 0 {
		mom := (b.Close - ma5[i-5]) / ma5[i-5] * 100
		if mom > 3 {
			score += 1.0
		} else if mom > 1 {
			score += 0.5
		} else if mom < -3 {
			score -= 1.0
		} else if mom < -1 {
			score -= 0.5
		}
	}
	// RSI 修正：超买扣分，超卖加分（趋势确认后）
	r := rsi14[i]
	if r > 80 {
		score -= 1.0
	} else if r < 25 {
		score += 0.5
	}
	// 价格在 MA5 上方加分
	if ma5[i] > 0 && b.Close > ma5[i] {
		score += 0.5
	} else {
		score -= 0.5
	}
	return math.Max(0, math.Min(5, score))
}
