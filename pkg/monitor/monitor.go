package monitor

import (
	"aiguling/pkg/model"
)

// Monitor 持仓监控：止损、追踪止盈
type Monitor struct {
	StopLossPct        float64
	TrailingTakeProfit float64
	TrailingDrawdown   float64
}

func New(stopLoss, trailingTP, trailingDD float64) *Monitor {
	return &Monitor{StopLossPct: stopLoss, TrailingTakeProfit: trailingTP, TrailingDrawdown: trailingDD}
}

// Check 返回需要止损/止盈的卖出决策
func (m *Monitor) Check(acct *model.Account) []model.Decision {
	var sells []model.Decision
	for _, pos := range acct.Positions {
		if pos.AvgCost <= 0 {
			continue
		}
		pnlPct := (pos.CurrentPrice - pos.AvgCost) / pos.AvgCost
		// 固定止损
		if pnlPct <= m.StopLossPct && !pos.StopLossTriggered {
			sells = append(sells, model.Decision{
				Code: pos.Code, Name: pos.Name, Action: "sell",
				Shares: pos.Shares, Price: pos.CurrentPrice,
				Reason: "止损: 亏损" + pctStr(pnlPct),
			})
			continue
		}
		// 追踪止盈：盈利超过阈值后，从高点回撤超过 drawdown 则卖出
		if pos.HighSinceBuy > 0 && m.TrailingTakeProfit > 0 {
			highPnl := (pos.HighSinceBuy - pos.AvgCost) / pos.AvgCost
			drawdown := (pos.HighSinceBuy - pos.CurrentPrice) / pos.HighSinceBuy
			if highPnl >= m.TrailingTakeProfit && drawdown >= m.TrailingDrawdown {
				sells = append(sells, model.Decision{
					Code: pos.Code, Name: pos.Name, Action: "sell",
					Shares: pos.Shares, Price: pos.CurrentPrice,
					Reason: "追踪止盈: 高点回撤" + pctStr(drawdown),
				})
			}
		}
	}
	return sells
}

func pctStr(v float64) string {
	return formatFloat(v*100) + "%"
}
func formatFloat(v float64) string {
	return formatFloat2(v)
}
func formatFloat2(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := floatToStr(v)
	if neg {
		return "-" + s
	}
	return s
}
func floatToStr(v float64) string {
	return formatFloat3(v)
}
func formatFloat3(v float64) string {
	i := int(v*100 + 0.5)
	return intToStr(i/100) + "." + intToStr2(i%100)
}
func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		buf[i-1] = byte('0' + n%10)
		n /= 10
		i--
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
func intToStr2(n int) string {
	if n < 10 {
		return "0" + intToStr(n)
	}
	return intToStr(n)
}
