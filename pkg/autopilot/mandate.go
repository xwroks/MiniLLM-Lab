// Package autopilot 负责 AI 自主模式的授权、运行状态与自动交易守卫。
package autopilot

import (
	"fmt"
	"math"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

// DefaultMandate 返回一套保守的默认授权。
func DefaultMandate(uid int64) *model.Mandate {
	return &model.Mandate{
		UserID:            uid,
		MaxTotalWeight:    0.80,
		MaxSingleWeight:   0.20,
		MaxPositions:      8,
		MaxOrderAmount:    0,
		MaxDailyAmount:    0,
		MaxDailyTrades:    8,
		MinCash:           0,
		DailyLossLimitPct: 0.03,
		StopLossPct:       0.08, // 仅记录/展示：不参与策略止损或闸门执行（实际由策略 ATR/R 规则决定）
		TakeProfitPct:     0.15, // 仅记录/展示：不参与策略止盈或闸门执行（实际由策略 ATR/R 规则决定）
		CooldownMinutes:   60,
		IntervalMinutes:   30,
		ExcludeST:         true,
		LLMFallback:       "rules",
		Version:           1,
		UpdatedAt:         time.Now(),
	}
}

// Normalize 修正空值和越界值，保证保存后的授权可执行。
func Normalize(m *model.Mandate) {
	if m == nil {
		return
	}
	if m.MaxTotalWeight <= 0 || m.MaxTotalWeight > 1 {
		m.MaxTotalWeight = 0.80
	}
	if m.MaxSingleWeight <= 0 || m.MaxSingleWeight > 1 {
		m.MaxSingleWeight = 0.20
	}
	if m.MaxSingleWeight > m.MaxTotalWeight {
		m.MaxSingleWeight = m.MaxTotalWeight
	}
	if m.MaxPositions <= 0 {
		m.MaxPositions = 8
	}
	if m.MaxDailyTrades <= 0 {
		m.MaxDailyTrades = 8
	}
	if m.DailyLossLimitPct <= 0 || m.DailyLossLimitPct > 1 {
		m.DailyLossLimitPct = 0.03
	}
	if m.StopLossPct <= 0 || m.StopLossPct > 0.5 {
		m.StopLossPct = 0.08
	}
	if m.TakeProfitPct <= 0 || m.TakeProfitPct > 2 {
		m.TakeProfitPct = 0.15
	}
	if m.CooldownMinutes < 0 {
		m.CooldownMinutes = 0
	}
	if m.IntervalMinutes < 5 {
		m.IntervalMinutes = 30
	}
	if m.LLMFallback != "pause" {
		m.LLMFallback = "rules"
	}
	for i, c := range m.Universe {
		m.Universe[i] = strings.TrimSpace(c)
	}
}

// 稳重模式下的授权硬上限：用户仍可把参数调得更保守，但不能超过以下风险帽。
// 平衡/风险模式不改写授权，用户可在合法范围内自行设置；硬性风控仍由守卫执行。
// 注意：StopLossPct/TakeProfitPct 仅记录、不参与执行；它们对应的 5%/15% 风险帽
// 只是保持旧字段值不超过帽值，不代表存在固定百分比止损/止盈兜底。
const (
	stableMandateMaxTotalWeight    = 0.60
	stableMandateMaxSingleWeight   = 0.15
	stableMandateMaxPositions      = 6
	stableMandateMaxDailyTrades    = 4
	stableMandateDailyLossLimitPct = 0.02
	stableMandateStopLossPct       = 0.05
	stableMandateTakeProfitPct     = 0.15
)

// ApplyRiskMode 返回按风险风格约束后的生效授权副本。
// 稳重模式只收紧风险帽；平衡模式与风险模式保持用户设置不变。
// 对 StopLossPct/TakeProfitPct 的 cap 仅用于兼容/展示（见 P0-04b B2：仅记录、不参与执行）；
// 实际止损/止盈由 pkg/strategy 的 ATR/R 规则决定，本函数不改变执行语义。
func ApplyRiskMode(m *model.Mandate, riskMode string) *model.Mandate {
	if m == nil {
		return nil
	}
	out := *m
	out.Universe = append([]string(nil), m.Universe...)
	if config.RiskProfileFor(riskMode).Tier >= 0 {
		return &out
	}
	capMax := func(v *float64, ceiling float64) {
		if *v <= 0 || *v > ceiling {
			*v = ceiling
		}
	}
	capInt := func(v *int, ceiling int) {
		if *v <= 0 || *v > ceiling {
			*v = ceiling
		}
	}
	capMax(&out.MaxTotalWeight, stableMandateMaxTotalWeight)
	capMax(&out.MaxSingleWeight, stableMandateMaxSingleWeight)
	if out.MaxSingleWeight > out.MaxTotalWeight {
		out.MaxSingleWeight = out.MaxTotalWeight
	}
	capInt(&out.MaxPositions, stableMandateMaxPositions)
	capInt(&out.MaxDailyTrades, stableMandateMaxDailyTrades)
	capMax(&out.DailyLossLimitPct, stableMandateDailyLossLimitPct)
	capMax(&out.StopLossPct, stableMandateStopLossPct)
	capMax(&out.TakeProfitPct, stableMandateTakeProfitPct)
	return &out
}

// Validate 返回授权错误；nil 表示可用。
func Validate(m *model.Mandate) error {
	if m == nil {
		return fmt.Errorf("尚未设置 AI 自主授权")
	}
	if m.MaxTotalWeight <= 0 || m.MaxTotalWeight > 1 {
		return fmt.Errorf("最大总仓位必须在 0~100%% 之间")
	}
	if m.MaxSingleWeight <= 0 || m.MaxSingleWeight > m.MaxTotalWeight {
		return fmt.Errorf("单票上限必须大于 0 且不超过总仓位")
	}
	if m.MaxPositions <= 0 {
		return fmt.Errorf("最大持仓只数必须大于 0")
	}
	if m.MaxDailyTrades <= 0 {
		return fmt.Errorf("每日最大成交笔数必须大于 0")
	}
	if m.DailyLossLimitPct <= 0 || m.DailyLossLimitPct > 1 {
		return fmt.Errorf("当日最大亏损比例必须在 0~100%% 之间")
	}
	if m.LLMFallback != "rules" && m.LLMFallback != "pause" {
		return fmt.Errorf("模型失败策略只能是 rules 或 pause")
	}
	return nil
}

// Summary 返回授权摘要，供 UI/日志展示。
// stop_loss_pct/take_profit_pct 原样返回以兼容旧前端/旧数据，但仅作记录，不参与执行。
func Summary(m *model.Mandate) map[string]any {
	if m == nil {
		return nil
	}
	return map[string]any{
		"max_total_weight":     m.MaxTotalWeight,
		"max_single_weight":    m.MaxSingleWeight,
		"max_positions":        m.MaxPositions,
		"max_order_amount":     m.MaxOrderAmount,
		"max_daily_amount":     m.MaxDailyAmount,
		"max_daily_trades":     m.MaxDailyTrades,
		"min_cash":             m.MinCash,
		"daily_loss_limit_pct": m.DailyLossLimitPct,
		"stop_loss_pct":        m.StopLossPct,
		"take_profit_pct":      m.TakeProfitPct,
		"cooldown_minutes":     m.CooldownMinutes,
		"interval_minutes":     m.IntervalMinutes,
		"universe":             m.Universe,
		"exclude_st":           m.ExcludeST,
		"llm_fallback":         m.LLMFallback,
		"resume_on_restart":    m.ResumeOnRestart,
		"version":              m.Version,
	}
}

// Equity 按行情估算总资产；行情缺失时回退持仓成本。
func Equity(acct *model.Account, quotes map[string]model.Stock) float64 {
	if acct == nil {
		return 0
	}
	total := acct.Cash
	for _, p := range acct.Positions {
		if q, ok := quotes[p.Code]; ok && q.Price > 0 {
			total += float64(p.Shares) * q.Price
		} else {
			total += float64(p.Shares) * p.AvgCost
		}
	}
	return total
}

// Amount 估算成交金额。
func Amount(d model.Decision, quotes map[string]model.Stock) float64 {
	price := d.Price
	if q, ok := quotes[d.Code]; ok && q.Price > 0 {
		price = q.Price
	}
	return math.Abs(float64(d.Shares) * price)
}
