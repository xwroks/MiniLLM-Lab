package main

import (
	"strings"

	"aiguling/pkg/config"
	"aiguling/pkg/strategy"
)

// satelliteParamView 是管理端只读展示的卫星仓生效参数。
// 卫星仓不进入 AIParams / 参数AI 可调字段；硬顶 5% 与最多 2 只由策略层强制约束。
type satelliteParamView struct {
	StrategyID      string  `json:"strategy_id"`
	ActiveStrategy  string  `json:"active_strategy"`
	Enabled         bool    `json:"enabled"`
	MaxWeightPct    float64 `json:"max_weight_pct"`
	MaxPositions    int     `json:"max_positions"`
	MinEV2Pct       float64 `json:"min_ev2_pct"`
	MinScore        float64 `json:"min_score"`
	MinTicket       float64 `json:"min_ticket"`
	HardLimit       string  `json:"hard_limit"`
	ParamAIWritable bool    `json:"param_ai_writable"`
}

func buildSatelliteParamView(cfg config.Config) satelliteParamView {
	sc := strategy.ResolvePlugin("t1_rotation_v2").Apply(strategy.DefaultConfig())
	active := strings.TrimSpace(cfg.AI.Strategy)
	if active == "" {
		active = "swing_v1"
	}
	enabled := strings.EqualFold(active, "t1_rotation_v2") && sc.EnableDailySatellite
	return satelliteParamView{
		StrategyID:      "t1_rotation_v2",
		ActiveStrategy:  active,
		Enabled:         enabled,
		MaxWeightPct:    sc.SatelliteMaxWeight * 100,
		MaxPositions:    sc.SatelliteMaxPositions,
		MinEV2Pct:       sc.SatelliteMinEV2Pct * 100,
		MinScore:        sc.SatelliteMinScore,
		MinTicket:       sc.SatelliteMinTicket,
		HardLimit:       "资金上限 5% / 最多 2 只（不可被参数AI放宽）",
		ParamAIWritable: false,
	}
}
