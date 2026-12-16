package loop

import (
	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

// applyExplicitAIParams 落实“配置权威 A”：管理员在 ai.* 显式修改（与 DefaultConfig 不同）的
// 安全子集，在插件 Apply 之后覆盖插件硬编码基线；未修改的字段仍以插件基线为准。
//
// 背景：swing_v1 插件 Apply 会把 MinScore/TimeStopDays/ATR 倍数等全部写回硬编码值，
// 导致管理端 ai.* 配置“改了不生效”。本函数只作用于下方白名单字段，不触碰
// T+1、涨跌停、资格、费用等硬规则，也不改变风险模式 ApplyRiskMode 的后续收紧/放宽。
// 判定口径：cfg.AI 字段值与 config.DefaultConfig().AI 不同且为正数 → 视为显式覆盖。
func applyExplicitAIParams(sc *strategy.Config, cfg config.Config) {
	if sc == nil {
		return
	}
	def := config.DefaultConfig().AI
	ai := cfg.AI
	if ai.MinCandidateScore > 0 && ai.MinCandidateScore != def.MinCandidateScore {
		sc.MinScore = ai.MinCandidateScore
	}
	if ai.TimeStopDays > 0 && ai.TimeStopDays != def.TimeStopDays {
		sc.TimeStopDays = ai.TimeStopDays
	}
	if ai.ATRStopMult > 0 && ai.ATRStopMult != def.ATRStopMult {
		sc.ATRStopMult = ai.ATRStopMult
	}
	if ai.ATRTrailMult > 0 && ai.ATRTrailMult != def.ATRTrailMult {
		sc.ATRTrailMult = ai.ATRTrailMult
	}
	if ai.TakeProfitR > 0 && ai.TakeProfitR != def.TakeProfitR {
		sc.TakeProfitR = ai.TakeProfitR
	}
	if ai.MaxSectorWeight > 0 && ai.MaxSectorWeight <= 1 && ai.MaxSectorWeight != def.MaxSectorWeight {
		sc.MaxSectorWeight = ai.MaxSectorWeight
	}
	if ai.MaxSectorCount > 0 && ai.MaxSectorCount != def.MaxSectorCount {
		sc.MaxSectorCount = ai.MaxSectorCount
	}
	if ai.FastExitSeconds > 0 && ai.FastExitSeconds != def.FastExitSeconds {
		sc.FastExitSeconds = ai.FastExitSeconds
	}
	if ai.RiskPerTradePct > 0 && ai.RiskPerTradePct != def.RiskPerTradePct {
		sc.RiskPerTradePct = ai.RiskPerTradePct
	}
}
