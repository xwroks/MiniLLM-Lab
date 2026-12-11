package risk

import (
	"fmt"
	"math"

	"aiguling/pkg/model"
)

// PortfolioLimits 组合层风控阈值。零值字段表示关闭对应检查。
type PortfolioLimits struct {
	MaxRiskR        float64 // 组合在险上限（R 倍数），默认 6
	RiskPerTradePct float64 // 单笔风险预算占权益比例，默认 1%
	StopDistancePct float64 // 风险单位：止损距离百分比，默认 8%
	MaxSectorWeight float64 // 同行业权重上限，默认 40%
	MaxLiquidityPct float64 // 单笔占当日成交额上限，默认 1%
	DrawdownWarnPct float64 // 回撤预警线，默认 15%，触发后新开仓规模减半
	DrawdownStopPct float64 // 回撤熔断线，默认 20%，触发后禁止新开仓
}

// DefaultPortfolioLimits 返回默认组合风控阈值。
func DefaultPortfolioLimits() PortfolioLimits {
	return PortfolioLimits{
		MaxRiskR: 6, RiskPerTradePct: 0.01, StopDistancePct: 0.08,
		MaxSectorWeight: 0.40, MaxLiquidityPct: 0.01,
		DrawdownWarnPct: 15, DrawdownStopPct: 20,
	}
}

// SetPortfolioLimits 设置组合风控阈值。
func (g *Gate) SetPortfolioLimits(l PortfolioLimits) {
	g.mu.Lock()
	g.portfolio = l
	g.mu.Unlock()
}

// SetSectorProvider 注入行业归类函数；nil 表示关闭行业集中度检查。
func (g *Gate) SetSectorProvider(fn func(code string) string) {
	g.mu.Lock()
	g.sectorOf = fn
	g.mu.Unlock()
}

// SetEquityPeakProvider 注入权益峰值函数，用于回撤熔断；nil 表示关闭回撤检查。
func (g *Gate) SetEquityPeakProvider(fn func() float64) {
	g.mu.Lock()
	g.peakEquity = fn
	g.mu.Unlock()
}

func (g *Gate) portfolioState() (PortfolioLimits, func(string) string, func() float64) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.portfolio, g.sectorOf, g.peakEquity
}

// PositionRisk 返回单笔持仓的风险金额（按止损距离估算）。
func PositionRisk(marketValue float64, l PortfolioLimits) float64 {
	if marketValue <= 0 || l.StopDistancePct <= 0 {
		return 0
	}
	return marketValue * l.StopDistancePct
}

// PortfolioHeatR 返回组合当前在险 R 倍数（不含新单）。
func PortfolioHeatR(acct *model.Account, l PortfolioLimits) float64 {
	if acct == nil || l.RiskPerTradePct <= 0 {
		return 0
	}
	equity := acct.TotalAssets()
	if equity <= 0 {
		return 0
	}
	riskAmt := 0.0
	for _, p := range acct.Positions {
		mv := p.MarketValue
		if mv <= 0 && p.Shares > 0 {
			mv = float64(p.Shares) * p.CurrentPrice
		}
		riskAmt += PositionRisk(mv, l)
	}
	unit := equity * l.RiskPerTradePct
	if unit <= 0 {
		return 0
	}
	return riskAmt / unit
}

// DrawdownPct 返回当前权益相对峰值的回撤百分比；无峰值时返回 0。
func DrawdownPct(peak, equity float64) float64 {
	if peak <= 0 || equity <= 0 || equity >= peak {
		return 0
	}
	return (peak - equity) / peak * 100
}

// checkPortfolio 在买入前执行组合层风控，返回调整后的股数与拒绝原因。
// 顺序：回撤熔断 → 6R 在险 → 行业集中度 → 流动性。
func (g *Gate) checkPortfolio(acct *model.Account, q model.Stock, d model.Decision, shares int) (int, string) {
	l, sectorOf, peakOf := g.portfolioState()
	if shares <= 0 {
		return shares, ""
	}
	amount := float64(shares) * q.Price
	equity := acct.TotalAssets()

	// 1) 回撤熔断：≥熔断线禁止新开仓；≥预警线新开仓规模减半。
	if peakOf != nil && l.DrawdownStopPct > 0 {
		dd := DrawdownPct(peakOf(), equity)
		if dd >= l.DrawdownStopPct {
			return 0, fmt.Sprintf("回撤熔断：当前回撤 %.2f%% ≥ %.0f%%，暂停新开仓（仅允许减仓）", dd, l.DrawdownStopPct)
		}
		if l.DrawdownWarnPct > 0 && dd >= l.DrawdownWarnPct {
			half := (shares / 100 / 2) * 100
			if half <= 0 {
				return 0, fmt.Sprintf("回撤预警：当前回撤 %.2f%% ≥ %.0f%%，新开仓规模不足一手", dd, l.DrawdownWarnPct)
			}
			shares = half
			amount = float64(shares) * q.Price
		}
	}

	// 2) 6R 组合在险。
	if l.MaxRiskR > 0 && l.RiskPerTradePct > 0 && l.StopDistancePct > 0 && equity > 0 {
		unit := equity * l.RiskPerTradePct
		heat := PortfolioHeatR(acct, l) + PositionRisk(amount, l)/unit
		if heat > l.MaxRiskR+0.0001 {
			return 0, fmt.Sprintf("组合在险 %.2fR 超过上限 %.1fR", heat, l.MaxRiskR)
		}
	}

	// 3) 行业集中度（未知行业「综合」不计入，避免误伤）。
	if sectorOf != nil && l.MaxSectorWeight > 0 && equity > 0 {
		sec := sectorOf(d.Code)
		if sec != "" && sec != "综合" {
			sum := amount
			for _, p := range acct.Positions {
				if p.Code == d.Code || sectorOf(p.Code) != sec {
					continue
				}
				mv := p.MarketValue
				if mv <= 0 && p.Shares > 0 {
					mv = float64(p.Shares) * p.CurrentPrice
				}
				sum += mv
			}
			if sum/equity > l.MaxSectorWeight+0.0001 {
				return 0, fmt.Sprintf("行业集中度超限：%s 合计 %.0f%%（上限 %.0f%%）", sec, sum/equity*100, l.MaxSectorWeight*100)
			}
		}
	}

	// 4) 流动性：单笔金额不得超过当日成交额的一定比例。
	if l.MaxLiquidityPct > 0 {
		turnover := q.Amount
		if turnover <= 0 && q.Volume > 0 {
			turnover = float64(q.Volume) * q.Price
		}
		if turnover > 0 {
			cap := turnover * l.MaxLiquidityPct
			if amount > cap+0.01 {
				allowed := int(math.Floor(cap/q.Price/100)) * 100
				if allowed <= 0 {
					return 0, fmt.Sprintf("流动性不足：单笔金额超过当日成交额的 %.2f%%", l.MaxLiquidityPct*100)
				}
				shares = allowed
			}
		}
	}
	return shares, ""
}
