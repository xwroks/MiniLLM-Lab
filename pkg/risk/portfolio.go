package risk

import (
	"fmt"
	"math"

	"aiguling/pkg/config"
	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
)

// PortfolioLimits 组合层风控阈值。零值字段表示关闭对应检查。
type PortfolioLimits struct {
	MaxRiskR              float64 `json:"max_risk_r"`               // 组合在险上限（R 倍数），默认 6
	RiskPerTradePct       float64 `json:"risk_per_trade_pct"`       // 单笔风险预算占权益比例，默认 1%
	StopDistancePct       float64 `json:"stop_distance_pct"`        // 风险单位：止损距离百分比，默认 8%
	MaxSectorWeight       float64 `json:"max_sector_weight"`        // 同行业权重上限，默认 40%
	MaxLiquidityPct       float64 `json:"max_liquidity_pct"`        // 单笔占当日成交额上限，默认 1%
	DrawdownWarnPct       float64 `json:"drawdown_warn_pct"`        // 回撤预警线，默认 15%，触发后新开仓规模减半
	DrawdownStopPct       float64 `json:"drawdown_stop_pct"`        // 回撤熔断线，默认 20%，触发后禁止新开仓
	DrawdownScaleStartPct float64 `json:"drawdown_scale_start_pct"` // 回撤连续缩量起点，默认 0（关闭）；>0 时在起点与熔断线之间线性缩量
}

// DefaultPortfolioLimits 返回默认组合风控阈值。
func DefaultPortfolioLimits() PortfolioLimits {
	return PortfolioLimits{
		MaxRiskR: 6, RiskPerTradePct: 0.01, StopDistancePct: 0.08,
		MaxSectorWeight: 0.40, MaxLiquidityPct: 0.01,
		DrawdownWarnPct: 15, DrawdownStopPct: 20,
	}
}

// PortfolioLimitsFromConfig 按全局配置生成组合风控阈值，使策略、撮合和订单网关同口径。
func PortfolioLimitsFromConfig(cfg config.Config) PortfolioLimits {
	l := DefaultPortfolioLimits()
	if cfg.AI.RiskPerTradePct > 0 {
		l.RiskPerTradePct = cfg.AI.RiskPerTradePct
	}
	if cfg.AI.MaxSectorWeight > 0 && cfg.AI.MaxSectorWeight <= 1 {
		l.MaxSectorWeight = cfg.AI.MaxSectorWeight
	}
	if pct := cfg.EffectiveExecution().MaxParticipationPct; pct > 0 {
		l.MaxLiquidityPct = pct
	}
	// 默认启用连续缩量：5% 回撤开始线性降风险，20% 熔断。
	l.DrawdownWarnPct = 0
	l.DrawdownScaleStartPct = 5
	return l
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

// SetStopDistanceProvider 注入按代码的止损距离（小数）；nil 或返回 0 时回落到阈值默认值。
// 用于让 6R 在险与策略 ATR 止损同口径。
func (g *Gate) SetStopDistanceProvider(fn func(code string) float64) {
	g.mu.Lock()
	g.stopDist = fn
	g.mu.Unlock()
}

func (g *Gate) portfolioState() (PortfolioLimits, func(string) string, func() float64) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.portfolio, g.sectorOf, g.peakEquity
}

// stopDistanceOf 返回该标的的风险单位（止损距离）；缺失时用阈值默认值。
func (g *Gate) stopDistanceOf(code string, l PortfolioLimits) float64 {
	g.mu.RLock()
	fn := g.stopDist
	g.mu.RUnlock()
	if fn != nil {
		if v := fn(code); v > 0 {
			return v
		}
	}
	return l.StopDistancePct
}

// PositionRisk 返回单笔持仓的风险金额（按止损距离估算）。
func PositionRisk(marketValue float64, l PortfolioLimits) float64 {
	return PositionRiskAt(marketValue, l.StopDistancePct)
}

// PositionRiskAt 按指定止损距离估算风险金额。
func PositionRiskAt(marketValue, stopDistance float64) float64 {
	if marketValue <= 0 || stopDistance <= 0 {
		return 0
	}
	return marketValue * stopDistance
}

// PortfolioHeatR 返回组合当前在险 R 倍数（不含新单）。
func PortfolioHeatR(acct *model.Account, l PortfolioLimits) float64 {
	return PortfolioHeatRAt(acct, l, nil)
}

// PortfolioHeatRAt 按可选的按代码止损距离计算组合在险；dist 为空或返回 0 时用 l.StopDistancePct。
func PortfolioHeatRAt(acct *model.Account, l PortfolioLimits, dist func(code string) float64) float64 {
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
		d := l.StopDistancePct
		if dist != nil {
			if v := dist(p.Code); v > 0 {
				d = v
			}
		}
		riskAmt += PositionRiskAt(mv, d)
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
	lot := instrument.Lot(q.Code)
	if lot <= 0 {
		lot = 100
	}

	// 1) 回撤熔断：≥熔断线禁止新开仓；≥预警线新开仓规模减半。
	if peakOf != nil && l.DrawdownStopPct > 0 {
		dd := DrawdownPct(peakOf(), equity)
		if dd >= l.DrawdownStopPct {
			return 0, fmt.Sprintf("回撤熔断：当前回撤 %.2f%% ≥ %.0f%%，暂停新开仓（仅允许减仓）", dd, l.DrawdownStopPct)
		}
		// 连续缩量：回撤越深，新开仓越小，避免“15% 才突然减半”的跳变。
		if l.DrawdownScaleStartPct > 0 && l.DrawdownStopPct > l.DrawdownScaleStartPct && dd > l.DrawdownScaleStartPct {
			ratio := (dd - l.DrawdownScaleStartPct) / (l.DrawdownStopPct - l.DrawdownScaleStartPct)
			scale := 1 - 0.6*ratio
			if scale < 0.4 {
				scale = 0.4
			}
			scaled := int(float64(shares)*scale/float64(lot)) * lot
			if scaled < shares {
				if scaled <= 0 {
					return 0, fmt.Sprintf("回撤缩量：当前回撤 %.2f%%，新开仓规模不足一手", dd)
				}
				shares = scaled
				amount = float64(shares) * q.Price
			}
		}
		if l.DrawdownWarnPct > 0 && dd >= l.DrawdownWarnPct {
			half := shares / lot / 2 * lot
			if half <= 0 {
				return 0, fmt.Sprintf("回撤预警：当前回撤 %.2f%% ≥ %.0f%%，新开仓规模不足一手", dd, l.DrawdownWarnPct)
			}
			shares = half
			amount = float64(shares) * q.Price
		}
	}

	// 2) 6R 组合在险（风险单位优先取标的 ATR 止损距离）。
	if l.MaxRiskR > 0 && l.RiskPerTradePct > 0 && equity > 0 {
		unit := equity * l.RiskPerTradePct
		dist := g.stopDistanceOf(q.Code, l)
		heat := PortfolioHeatRAt(acct, l, func(c string) float64 { return g.stopDistanceOf(c, l) }) + PositionRiskAt(amount, dist)/unit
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
				allowed := int(math.Floor(cap/q.Price/float64(lot))) * lot
				if allowed <= 0 {
					return 0, fmt.Sprintf("流动性不足：单笔金额超过当日成交额的 %.2f%%", l.MaxLiquidityPct*100)
				}
				shares = allowed
			}
		}
	}
	return shares, ""
}
