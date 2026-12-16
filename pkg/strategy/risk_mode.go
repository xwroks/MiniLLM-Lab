package strategy

import "aiguling/pkg/config"

// ApplyRiskMode 按风险风格（风险模式/平衡模式/稳重模式）收紧或放宽策略画像。
// 它同时供实时引擎与历史回测使用，确保回测参数与线上一致。
func ApplyRiskMode(sc Config, mode string) Config {
	p := config.RiskProfileFor(mode)
	if p.Tier == 0 {
		return sc
	}
	if p.MaxPositions > 0 && sc.MaxPositions > p.MaxPositions {
		sc.MaxPositions = p.MaxPositions
	}
	if p.MinCashPct > 0 && sc.MinCashPct < p.MinCashPct {
		sc.MinCashPct = p.MinCashPct
	}
	if p.MaxATRPct > 0 {
		if (p.Tier < 0 && sc.MaxATRPct > p.MaxATRPct) || (p.Tier > 0 && sc.MaxATRPct < p.MaxATRPct) {
			sc.MaxATRPct = p.MaxATRPct
		}
	}
	if p.MaxRet20 > 0 {
		if (p.Tier < 0 && sc.MaxRet20 > p.MaxRet20) || (p.Tier > 0 && sc.MaxRet20 < p.MaxRet20) {
			sc.MaxRet20 = p.MaxRet20
		}
	}
	if p.MinAmount > 0 {
		if (p.Tier < 0 && sc.MinAmount < p.MinAmount) || (p.Tier > 0 && sc.MinAmount > p.MinAmount) {
			sc.MinAmount = p.MinAmount
		}
	}
	if p.ATRStopMultScale > 0 && sc.ATRStopMult > 0 {
		sc.ATRStopMult *= p.ATRStopMultScale
	}
	if p.ATRTrailMultScale > 0 && sc.ATRTrailMult > 0 {
		sc.ATRTrailMult *= p.ATRTrailMultScale
	}
	if p.MaxSectorCount > 0 && sc.MaxSectorCount > p.MaxSectorCount {
		sc.MaxSectorCount = p.MaxSectorCount
	}
	if p.MaxSectorWeight > 0 && sc.MaxSectorWeight > p.MaxSectorWeight {
		sc.MaxSectorWeight = p.MaxSectorWeight
	}
	if p.MaxPortfolioHeat > 0 && sc.MaxPortfolioHeat > p.MaxPortfolioHeat {
		sc.MaxPortfolioHeat = p.MaxPortfolioHeat
	}
	// 评分门槛与时间止损在策略插件 Apply 之后应用，确保三档差异不被插件默认值覆盖。
	if p.MinScoreDelta != 0 {
		sc.MinScore += p.MinScoreDelta
		if sc.MinScore < 35 {
			sc.MinScore = 35
		}
		if sc.MinScore > 80 {
			sc.MinScore = 80
		}
	}
	if p.TimeStopDelta != 0 {
		sc.TimeStopDays += p.TimeStopDelta
	}
	if p.TimeStopCap > 0 && (sc.TimeStopDays <= 0 || sc.TimeStopDays > p.TimeStopCap) {
		sc.TimeStopDays = p.TimeStopCap
	}
	if p.TimeStopDelta != 0 || p.TimeStopCap > 0 {
		if sc.TimeStopDays < 5 {
			sc.TimeStopDays = 5
		}
	}
	return sc
}
