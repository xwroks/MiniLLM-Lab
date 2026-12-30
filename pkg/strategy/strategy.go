// Package strategy 是 AI 股灵的确定性策略内核：
// 市场状态 → 候选评分 → 风险预算仓位 → 持仓退出阶梯。
// LLM 只负责复核与解释，不再直接决定股数与止损。
package strategy

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/regime"
)

// Regime 市场状态。
type Regime string

const (
	RegimeBull    Regime = "bull"
	RegimeNeutral Regime = "neutral"
	RegimeBear    Regime = "bear"
)

// 策略族：同一套引擎，不同的选股门槛、评分权重与退出节奏。
const (
	KindTrend     = "trend"
	KindBreakout  = "breakout"
	KindReversion = "reversion"
	KindDividend  = "dividend"
	KindEvent     = "event"
	KindSwing     = "swing"
)

// ExperimentConfig 是预注册研究实验开关集合（E2-2026-001 等）。
// 零值 = 现有线上默认行为；实验开关不进入默认参数视图/参数哈希，不得写入线上配置。
type ExperimentConfig struct {
	DisableKineticExit       bool    // V1：移除“动能衰竭”整仓退出
	KineticRequireLossR      float64 // V2：>0 时动能衰竭要求 profitR < -KineticRequireLossR
	TimeStopTradingDays      bool    // V3：时间止损按交易日而非自然日计数
	FreezeEntryR             bool    // V4：profitR 分母冻结为入场日风险
	DisableSub200PartialRule bool    // V5：解除 partialShares 的 <200 股早退保护（预期无影响）
	// H1-2026-001（W2）：入场形态条件变体。0=V0 基线；1=V1 突破确认；2=V2 动量确认；
	// 3=V3 回踩确认；4=V4 连续分位形态门（F=0.6*pos20+0.4*volRank250>=0.80）。
	SwingV2Variant int
	// SwingV2FThreshold 仅 V4 使用：F 阈值；0 表示预注册默认 0.80（用于预注册参数邻域 ±10%）。
	SwingV2FThreshold float64
}

// Config 策略参数；零值由 DefaultConfig 补齐。
type Config struct {
	Kind             string
	MaxPositions     int
	MaxSingleWeight  float64
	MaxTotalWeight   float64 // 总仓位硬上限（0=沿用市场状态 ExposureCap；>0 时与 ExposureCap 取小）
	MaxSectorWeight  float64
	MaxSectorCount   int
	MinCashPct       float64
	RiskPerTradePct  float64
	MaxPortfolioHeat float64
	ATRStopMult      float64
	ATRTrailMult     float64
	TakeProfitR      float64
	PartialTakePct   float64
	FirstTakeR       float64 // 首段止盈触发 R
	SecondTakeR      float64 // 二段止盈触发 R
	FirstTakePct     float64 // 首段卖出比例
	SecondTakePct    float64 // 二段卖出比例
	BreakevenR       float64 // 保本止损触发 R
	TrailActivateR   float64 // 移动止损启用 R
	RunWinnerR       float64 // 剩余仓位一次性兑现 R
	TimeStopDays     int
	FastExitSeconds  int
	MinScore         float64
	MinAmount        float64
	MinPrice         float64
	MaxATRPct        float64
	MaxRet20         float64
	TargetATRPct     float64 // 波动率目标：按候选 ATR% 缩放单笔风险
	MaxLiquidityPct  float64 // 单票不超过当日成交额比例，与撮合参与率同口径
	// 择价与择时增强（零值=关闭，由策略插件显式开启，保持既有测试/自定义配置默认行为不变）。
	MinOdds    float64 // 最低上方空间/止损距离（盈亏比下限），低于此值不买
	MaxDayPos  float64 // 日内位置上限（0.9=不追当日最高9%以上区间）
	MinTicket  float64 // 单笔最小成交金额（元），过滤碎单与高摩擦成本
	LimitEntry bool    // 买入以买区限价挂单（低吸），不再追市价
	BearDip    bool    // 空头状态允许受控超跌低吸试探仓
	// 多因子与双策略线增强（零值=关闭；DefaultConfig 默认开启核心增强）。
	SectorStrengthWeight float64 // 板块相对强度对评分的修正权重（±6 分上限量级）
	EnableTactical       bool    // 启用投机战术仓：动量/突破类标的独立风险预算与仓位上限
	TacticalMaxPositions int     // 战术仓最多同时持有的新开仓只数（0=默认 2）
	TacticalMaxWeight    float64 // 战术仓总市值占总资产上限（0=默认 0.20）
	TacticalRiskScale    float64 // 战术仓单笔风险缩放（0=默认 0.6）
	TacticalMinScore     float64 // 机动短线仓最低短线评分（T+1 轮动分层准入）
	TacticalMinEV2Pct    float64 // 机动短线仓 2 日期望收益下限（小数）
	TacticalMinRR2       float64 // 机动短线仓 2 日盈亏比下限
	ConvictionSizing     bool    // 按候选评分动态调整单笔风险（高信心略增、低分缩减）
	NewsWeight           float64 // 新闻情绪最大加减分（0=关闭；DefaultConfig 默认 6）
	FlowWeight           float64 // 主力资金净占比最大加减分（0=关闭；±5% 净占比对应满权重，DefaultConfig 默认 5）
	LongScoreWeight      float64 // 全市场中线趋势评分（0~100）最大加减分（0=关闭；默认 4）
	SpecWeight           float64 // 投机热度评分（0~100）仅作用于战术仓的最大加减分（0=关闭；默认 4）
	// 持仓动态管理：浮盈强趋势加仓（每个持仓周期最多一次）与趋势转弱减仓。
	EnablePyramiding bool
	PyramidMinR      float64 // 加仓启动浮盈 R（默认 0.5）
	PyramidRatio     float64 // 加仓股数占原持仓比例（默认 0.4）
	PyramidMaxDays   int     // 仅在建仓后 N 个自然日内允许加仓（默认 5）
	EnableWeakReduce bool
	WeakReduceRatio  float64 // 趋势转弱减仓比例（默认 0.5）
	// T+1 日频轮动增强（默认关闭；t1_rotation_v2 插件开启）：
	// 以未来 1–2 个交易日获利空间的期望收益为核心，支持 T+1 快打、T+2 不涨即卖、强势保留与机会成本换股。
	EnableT1Rotation  bool
	CoreMinWeight     float64 // 核心仓单票目标下限（0=默认0.12，硬上限仍受 MaxSingleWeight 约束）
	CoreMaxWeight     float64 // 核心仓单票目标上限（0=默认0.15，硬上限仍受 MaxSingleWeight 约束）
	HorizonDays       int     // 决策视野（交易日，默认 2）
	MinEV2Pct         float64 // 2日期望收益下限（小数，0.005=0.5%，与校准模型3%预测上限匹配）
	MinRR2            float64 // 2日盈亏比下限
	TacticalTargetPct float64 // 快打仓 2日目标空间
	SwingTargetPct    float64 // 主仓 2日目标空间
	MinStopPct        float64 // 止损距离下限（小数，0.02=2%）
	T2FailPct         float64 // T+2 仍未达到该浮盈则退出
	HoldMinScore      float64 // 保留仓最低 HoldScore
	HoldMinUpsidePct  float64 // 保留仓最低剩余2日空间（百分比，3=3%）
	MaxHoldDays       int     // 轮动仓最长持有交易日（强势保留可突破）
	ReserveSlots      int     // 每日预留机动名额
	RotationEVGap     float64 // 机会成本换股最小 EV2 差（小数）
	// 日频卫星仓（默认关闭；t1_rotation_v2 开启）：独立 5% 资金上限，用较低 EV 门槛维持每日参与，
	// 不改动核心仓与卫星仓的硬资金上限；分层阈值通过策略插件默认值调整。
	EnableDailySatellite  bool
	SatelliteMaxWeight    float64 // 卫星仓总资金上限（硬上限 5%）
	SatelliteMaxPositions int     // 卫星仓最多同时持有只数（默认 2）
	SatelliteMinEV2Pct    float64 // 卫星仓 2 日期望收益下限（小数，0.015=1.5%）
	SatelliteMinScore     float64 // 卫星仓最低评分
	SatelliteMinRR2       float64 // 卫星仓 2 日盈亏比下限
	SatelliteMinTicket    float64 // 卫星仓最小单笔金额
	// Experiment 仅用于预注册研究实验；零值 = 线上默认行为，不进入默认参数视图/哈希。
	Experiment ExperimentConfig
}

// DefaultConfig 返回短线优先、兼顾投机与投资的默认参数。
func DefaultConfig() Config {
	return Config{
		Kind:             KindSwing,
		MaxPositions:     10,
		MaxSingleWeight:  0.18,
		MaxSectorWeight:  0.34,
		MaxSectorCount:   3,
		MinCashPct:       0.03,
		RiskPerTradePct:  0.012,
		MaxPortfolioHeat: 0.08,
		ATRStopMult:      1.8,
		ATRTrailMult:     2.2,
		TakeProfitR:      2.0,
		PartialTakePct:   0.4,
		FirstTakeR:       1.0,
		SecondTakeR:      1.8,
		FirstTakePct:     0.3,
		SecondTakePct:    0.3,
		BreakevenR:       0.8,
		TrailActivateR:   1.0,
		RunWinnerR:       2.8,
		TimeStopDays:     15,
		FastExitSeconds:  30,
		MinScore:         55,
		MinAmount:        8e7,
		MinPrice:         2,
		MaxATRPct:        0.10,
		MaxRet20:         0.55,
		TargetATRPct:     0.035,
		MaxLiquidityPct:  0.01,
		// 多因子与双策略线增强
		SectorStrengthWeight: 0.12,
		EnableTactical:       true,
		TacticalMaxPositions: 2,
		TacticalMaxWeight:    0.20,
		TacticalRiskScale:    0.6,
		ConvictionSizing:     true,
		NewsWeight:           6,
		FlowWeight:           5,
		LongScoreWeight:      4,
		SpecWeight:           4,
		EnablePyramiding:     true,
		PyramidMinR:          0.5,
		PyramidRatio:         0.4,
		PyramidMaxDays:       5,
		EnableWeakReduce:     true,
		WeakReduceRatio:      0.5,
	}
}

func (c Config) normalized() Config {
	d := DefaultConfig()
	if strings.TrimSpace(c.Kind) == "" {
		c.Kind = d.Kind
	}
	if c.MaxPositions <= 0 {
		c.MaxPositions = d.MaxPositions
	}
	if c.MaxPortfolioHeat <= 0 || c.MaxPortfolioHeat > 0.5 {
		c.MaxPortfolioHeat = d.MaxPortfolioHeat
	}
	if c.MaxSingleWeight <= 0 || c.MaxSingleWeight > 1 {
		c.MaxSingleWeight = d.MaxSingleWeight
	}
	if c.MaxSectorWeight <= 0 || c.MaxSectorWeight > 1 {
		c.MaxSectorWeight = d.MaxSectorWeight
	}
	if c.MaxSectorCount <= 0 {
		c.MaxSectorCount = d.MaxSectorCount
	}
	if c.MinCashPct < 0 || c.MinCashPct >= 1 {
		c.MinCashPct = d.MinCashPct
	}
	if c.RiskPerTradePct <= 0 || c.RiskPerTradePct > 0.05 {
		c.RiskPerTradePct = d.RiskPerTradePct
	}
	if c.ATRStopMult <= 0 {
		c.ATRStopMult = d.ATRStopMult
	}
	if c.ATRTrailMult <= 0 {
		c.ATRTrailMult = d.ATRTrailMult
	}
	if c.TakeProfitR <= 0 {
		c.TakeProfitR = d.TakeProfitR
	}
	if c.PartialTakePct <= 0 || c.PartialTakePct >= 1 {
		c.PartialTakePct = d.PartialTakePct
	}
	if c.FirstTakeR <= 0 {
		c.FirstTakeR = d.FirstTakeR
	}
	if c.SecondTakeR <= c.FirstTakeR {
		c.SecondTakeR = d.SecondTakeR
	}
	if c.FirstTakePct <= 0 || c.FirstTakePct >= 1 {
		c.FirstTakePct = d.FirstTakePct
	}
	if c.SecondTakePct <= 0 || c.SecondTakePct >= 1 {
		c.SecondTakePct = d.SecondTakePct
	}
	if c.FirstTakePct+c.SecondTakePct >= 1 {
		c.FirstTakePct, c.SecondTakePct = d.FirstTakePct, d.SecondTakePct
	}
	if c.BreakevenR <= 0 {
		c.BreakevenR = d.BreakevenR
	}
	if c.TrailActivateR <= 0 {
		c.TrailActivateR = d.TrailActivateR
	}
	if c.RunWinnerR <= c.SecondTakeR {
		c.RunWinnerR = d.RunWinnerR
	}
	if c.TimeStopDays <= 0 {
		c.TimeStopDays = d.TimeStopDays
	}
	if c.FastExitSeconds <= 0 {
		c.FastExitSeconds = d.FastExitSeconds
	}
	if c.MinScore <= 0 {
		c.MinScore = d.MinScore
	}
	if c.MinAmount <= 0 {
		c.MinAmount = d.MinAmount
	}
	if c.MinPrice <= 0 {
		c.MinPrice = d.MinPrice
	}
	if c.MaxATRPct <= 0 {
		c.MaxATRPct = d.MaxATRPct
	}
	if c.MaxRet20 <= 0 {
		c.MaxRet20 = d.MaxRet20
	}
	if c.TargetATRPct <= 0 {
		c.TargetATRPct = d.TargetATRPct
	}
	if c.MaxLiquidityPct <= 0 || c.MaxLiquidityPct > 0.05 {
		c.MaxLiquidityPct = d.MaxLiquidityPct
	}
	if c.EnableT1Rotation {
		if c.CoreMinWeight <= 0 {
			c.CoreMinWeight = 0.12
		}
		if c.CoreMinWeight > c.MaxSingleWeight {
			c.CoreMinWeight = c.MaxSingleWeight
		}
		if c.CoreMaxWeight <= 0 {
			c.CoreMaxWeight = 0.15
		}
		if c.CoreMaxWeight > c.MaxSingleWeight {
			c.CoreMaxWeight = c.MaxSingleWeight
		}
		if c.CoreMaxWeight < c.CoreMinWeight {
			c.CoreMaxWeight = c.CoreMinWeight
		}
		if c.HorizonDays <= 0 {
			c.HorizonDays = 2
		}
		if c.MinEV2Pct <= 0 {
			c.MinEV2Pct = 0.005
		}
		if c.MinRR2 <= 0 {
			c.MinRR2 = 1.3
		}
		if c.TacticalMinScore <= 0 {
			c.TacticalMinScore = 48
		}
		if c.TacticalMinEV2Pct <= 0 {
			c.TacticalMinEV2Pct = 0.0005
		}
		if c.TacticalMinRR2 <= 0 {
			c.TacticalMinRR2 = 1.2
		}
		if c.TacticalTargetPct <= 0 {
			c.TacticalTargetPct = 0.035
		}
		if c.SwingTargetPct <= 0 {
			c.SwingTargetPct = 0.08
		}
		if c.MinStopPct <= 0 || c.MinStopPct > 0.10 {
			c.MinStopPct = 0.02
		}
		if c.T2FailPct <= 0 {
			c.T2FailPct = 0.01
		}
		if c.HoldMinScore <= 0 {
			c.HoldMinScore = 68
		}
		if c.HoldMinUpsidePct <= 0 {
			c.HoldMinUpsidePct = 2.5
		}
		if c.MaxHoldDays <= 0 {
			c.MaxHoldDays = 3
		}
		if c.ReserveSlots < 0 {
			c.ReserveSlots = 0
		}
		if c.RotationEVGap <= 0 {
			c.RotationEVGap = 0.003
		}
		if c.EnableDailySatellite {
			if c.SatelliteMaxWeight <= 0 || c.SatelliteMaxWeight > 0.05 {
				c.SatelliteMaxWeight = 0.05
			}
			if c.SatelliteMaxPositions <= 0 || c.SatelliteMaxPositions > 2 {
				c.SatelliteMaxPositions = 2
			}
			if c.SatelliteMinEV2Pct <= 0 {
				c.SatelliteMinEV2Pct = 0.001
			}
			if c.SatelliteMinScore <= 0 {
				c.SatelliteMinScore = 45
			}
			if c.SatelliteMinRR2 <= 0 {
				c.SatelliteMinRR2 = 1.5
			}
			if c.SatelliteMinTicket <= 0 {
				c.SatelliteMinTicket = 1000
			}
		}
	}
	return c
}

// Action 是一条可执行的策略动作。
type Action struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Side   string  `json:"side"` // buy / sell
	Shares int     `json:"shares"`
	Price  float64 `json:"price"`
	Reason string  `json:"reason"`
	Kind   string  `json:"kind"` // stop / trail / take / time / trend / entry
	Stop   float64 `json:"stop,omitempty"`
	Target float64 `json:"target,omitempty"`
	Score  float64 `json:"score,omitempty"`
	Sector string  `json:"sector,omitempty"`
	// 入场择价：limit 挂单价（低于现价的买区上沿），低吸成交减少追高与滑点。
	OrderType  string  `json:"order_type,omitempty"`
	LimitPrice float64 `json:"limit_price,omitempty"`
	EntryLow   float64 `json:"entry_low,omitempty"`
	EntryHigh  float64 `json:"entry_high,omitempty"`
	ATR        float64 `json:"atr,omitempty"`
	// 执行策略层需要的信号质量与持仓成本字段。
	Odds   float64 `json:"odds,omitempty"`
	DayPos float64 `json:"day_pos,omitempty"`
	VWAP   float64 `json:"vwap,omitempty"`
	Cost   float64 `json:"cost,omitempty"`
	Line   string  `json:"line,omitempty"` // core=核心投资式趋势仓 / tactical=投机战术仓
	// T+1 轮动执行字段。
	EntryStyle string  `json:"entry_style,omitempty"` // strong=强势确认 / pullback=回踩承接 / tail=尾盘先手
	EV2        float64 `json:"ev2,omitempty"`         // 2日期望收益率（小数）
	RR2        float64 `json:"rr2,omitempty"`         // 2日盈亏比
	Horizon    int     `json:"horizon,omitempty"`
}

// Holding 是持仓的策略状态，供 LLM 与 UI 展示。
type Holding struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Shares   int     `json:"shares"`
	Cost     float64 `json:"cost"`
	Price    float64 `json:"price"`
	ProfitR  float64 `json:"profit_r"`
	Stop     float64 `json:"stop"`
	Target   float64 `json:"target"`
	ATR      float64 `json:"atr"`
	DaysHeld int     `json:"days_held"`
	State    string  `json:"state"`
	// T+1 轮动持仓保留评估字段。
	HoldScore          float64 `json:"hold_score,omitempty"`
	RemainingUpsidePct float64 `json:"remaining_upside_pct,omitempty"`
	HoldEV2            float64 `json:"hold_ev2,omitempty"`
	Holdable           bool    `json:"holdable,omitempty"`
	ExpectedHoldDays   int     `json:"expected_hold_days,omitempty"`
}

// BriefCandidateLimit / WatchCandidateLimit 控制送入 LLM 的候选广度：
// 量化全市场扫描后给 AI 更多可选标的，同时不为全市场直接进入提示词付费。
const (
	BriefCandidateLimit = 20
	WatchCandidateLimit = 10
)

// Candidate 是量化候选。
type Candidate struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Sector string  `json:"sector"`
	Price  float64 `json:"price"`
	Score  float64 `json:"score"`
	ATR    float64 `json:"atr"`
	Stop   float64 `json:"stop"`
	Target float64 `json:"target"`
	Shares int     `json:"shares"`
	Setup  string  `json:"setup"`
	Reason string  `json:"reason"`
	Ret20  float64 `json:"ret20"`
	RSI    float64 `json:"rsi"`
	// 择价/择时增强字段：日内位置、分时均价、上方空间、盈亏比与低吸买区。
	DayPos   float64 `json:"day_pos,omitempty"`
	VWAP     float64 `json:"vwap,omitempty"`
	RoomPct  float64 `json:"room_pct,omitempty"`
	Odds     float64 `json:"odds,omitempty"`
	EntryLow float64 `json:"entry_low,omitempty"`
	Entry    float64 `json:"entry,omitempty"`
	// SectorRet 所属板块 20 日平均涨幅；Line 策略线（core/tactical）。
	SectorRet float64 `json:"sector_ret,omitempty"`
	Line      string  `json:"line,omitempty"`
	NewsScore float64 `json:"news_score,omitempty"`
	FlowRatio float64 `json:"flow_ratio,omitempty"` // 主力资金净占比（%）
	LongScore float64 `json:"long_score,omitempty"`
	SpecScore float64 `json:"spec_score,omitempty"`
	// T+1 轮动：2日目标空间、风险、盈亏比、达标概率与期望收益。
	EntryStyle  string  `json:"entry_style,omitempty"`
	Upside2Pct  float64 `json:"upside2_pct,omitempty"`
	Risk2Pct    float64 `json:"risk2_pct,omitempty"`
	RR2         float64 `json:"rr2,omitempty"`
	Prob2       float64 `json:"prob2,omitempty"`
	EV2         float64 `json:"ev2,omitempty"`
	HorizonDays int     `json:"horizon_days,omitempty"`
}

// FunnelStats 记录一轮全市场候选漏斗各环节剩余数量，随证据链落库以证明选池覆盖。
type FunnelStats struct {
	Universe int `json:"universe"`
	DataOK   int `json:"data_ok"`
	PriceATR int `json:"price_atr"`
	Amount   int `json:"amount"`
	LimitUp  int `json:"limit_up"`
	Kind     int `json:"kind"`
	BearDip  int `json:"bear_dip"`
	Ranked   int `json:"ranked"`
}

// Plan 是一次完整策略计划。
type Plan struct {
	Regime           Regime
	TraceID          string
	RegimeLabel      string
	RegimeConfidence float64
	Drivers          []string
	Exposure         float64
	Equity           float64
	Invested         float64
	Candidates       []Candidate
	// WatchCandidates 是未通过熊市低吸等量化准入门槛、但已完成评分的观察候选，
	// 仅供交易时段 AI 自主提案小仓试探与观察；不参与量化动作生成。
	WatchCandidates []Candidate
	Funnel          FunnelStats
	Holdings        []Holding
	Actions         []Action
	Notes           []string
	Params          Config
}

// Metrics 是单只股票的日线指标。
type Metrics struct {
	Bars     int
	Price    float64
	ATR      float64
	ATRPct   float64
	MA5      float64
	MA10     float64
	MA20     float64
	MA60     float64
	Slope20  float64
	Ret5     float64
	Ret20    float64
	Ret60    float64
	VolRatio float64
	RSI      float64
	High20   float64
	Low20    float64
	// VolRank250 当日量比（5/20）在过去 250 个交易日量比序列中的经验分位 ∈[0,1]；样本<20 时为 0。
	VolRank250 float64
}

// Compute 计算指标；bars 按时间升序，最后一根为最新。
// ATRPercent 返回最近收盘价口径的 ATR 百分比（14 日），用于风险单位/止损距离。
// bars 不足或无有效价格时返回 0。
func ATRPercent(bars []model.Bar, n int) float64 {
	if n <= 0 {
		n = 14
	}
	if len(bars) < n+1 {
		return 0
	}
	last := bars[len(bars)-1].Close
	if last <= 0 {
		return 0
	}
	a := atr(bars, n)
	if a <= 0 {
		return 0
	}
	return a / last
}

// StopDistancePercent 返回策略口径的止损距离：ATRStopMult × ATR%，并以 MaxATRPct 封顶。
// 返回 0 表示无法估算，调用方应回落到固定阈值。
func StopDistancePercent(bars []model.Bar, cfg Config) float64 {
	cfg = cfg.normalized()
	pct := ATRPercent(bars, 14) * cfg.ATRStopMult
	if pct <= 0 {
		return 0
	}
	if cfg.MaxATRPct > 0 && pct > cfg.MaxATRPct {
		pct = cfg.MaxATRPct
	}
	return pct
}

func Compute(bars []model.Bar) Metrics {
	m := Metrics{Bars: len(bars)}
	if len(bars) == 0 {
		return m
	}
	n := len(bars)
	m.Price = bars[n-1].Close
	m.MA5 = sma(bars, 5)
	m.MA10 = sma(bars, 10)
	m.MA20 = sma(bars, 20)
	m.MA60 = sma(bars, 60)
	if n >= 6 && bars[n-6].Close > 0 {
		m.Ret5 = m.Price/bars[n-6].Close - 1
	}
	if n >= 21 && bars[n-21].Close > 0 {
		m.Ret20 = m.Price/bars[n-21].Close - 1
	}
	if n >= 61 && bars[n-61].Close > 0 {
		m.Ret60 = m.Price/bars[n-61].Close - 1
	}
	if n >= 25 {
		prevMA := sma(bars[:n-5], 20)
		if prevMA > 0 {
			m.Slope20 = (m.MA20 - prevMA) / prevMA
		}
	}
	m.ATR = atr(bars, 14)
	if m.Price > 0 {
		m.ATRPct = m.ATR / m.Price
	}
	m.RSI = rsi(bars, 14)
	m.VolRatio = volumeRatio(bars, 5, 20)
	lo := n - 20
	if lo < 0 {
		lo = 0
	}
	m.High20 = bars[lo].High
	m.Low20 = bars[lo].Low
	if m.High20 <= 0 {
		m.High20 = bars[lo].Close
	}
	if m.Low20 <= 0 {
		m.Low20 = bars[lo].Close
	}
	for i := lo; i < n; i++ {
		if bars[i].High > m.High20 {
			m.High20 = bars[i].High
		}
		if bars[i].Low > 0 && bars[i].Low < m.Low20 {
			m.Low20 = bars[i].Low
		}
	}
	m.VolRank250 = volumeRank250(bars)
	return m
}

// volumeRank250 计算当日量比在过去至多 250 个交易日（含当日，仅用截至当日的数据）中的经验分位。
// 历史不足 20 个样本返回 0（H1 V4 视为不通过）。
func volumeRank250(bars []model.Bar) float64 {
	n := len(bars)
	if n < 25 {
		return 0
	}
	cur := volumeRatio(bars, 5, 20)
	if cur <= 0 {
		return 0
	}
	start := n - 250
	if start < 24 {
		start = 24
	}
	// 滑动窗口维护 short(5 日) 与 long(20 日，紧邻 short 之前) 量能均值，O(n) 且零分配。
	shortSum, longSum := 0.0, 0.0
	for i := start - 4; i <= start; i++ {
		shortSum += float64(bars[i].Volume)
	}
	for i := start - 24; i <= start-5; i++ {
		longSum += float64(bars[i].Volume)
	}
	total, le := 0, 0
	for i := start; i < n; i++ {
		if i > start {
			shortSum += float64(bars[i].Volume) - float64(bars[i-5].Volume)
			longSum += float64(bars[i-5].Volume) - float64(bars[i-25].Volume)
		}
		v := 1.0
		if longSum != 0 {
			v = (shortSum / 5) / (longSum / 20)
		}
		if v <= 0 {
			continue
		}
		total++
		if v <= cur {
			le++
		}
	}
	if total < 20 {
		return 0
	}
	return float64(le) / float64(total)
}

// DetectRegime 保留旧签名，内部委托 pkg/regime 的唯一实现。
func DetectRegime(indexBars []model.Bar, breadth float64) Regime {
	return Regime(regime.Detect(indexBars, breadth).State)
}

func (r Regime) exposureCap() float64 {
	switch r {
	case RegimeBull:
		return 0.85
	case RegimeBear:
		return 0.35
	default:
		return 0.65
	}
}

func (r Regime) riskFactor() float64 {
	switch r {
	case RegimeBull:
		return 1.2
	case RegimeBear:
		return 0.5
	default:
		return 1.0
	}
}

// PreferredPlugins 返回某行情下优先尝试的策略；顺序即回退顺序。
func PreferredPlugins(s regime.State) []string {
	switch s {
	case regime.Bull:
		return []string{"swing_v1", "breakout_v1", "trend_v1", "event_v1", "dividend_v1", "defensive_v1"}
	case regime.Bear:
		return []string{"defensive_v1", "dividend_v1", "trend_v1", "reversion_v1", "breakout_v1", "swing_v1"}
	default:
		return []string{"swing_v1", "reversion_v1", "trend_v1", "breakout_v1", "dividend_v1", "defensive_v1"}
	}
}

// Route 选择实际执行的策略：显式配置优先；auto 时按行情与置信度路由。
func Route(configured string, snap regime.Snapshot) string {
	id := strings.ToLower(strings.TrimSpace(configured))
	if id != "" && id != "auto" && id != "custom" {
		return ResolvePlugin(id).ID()
	}
	list := PreferredPlugins(snap.State)
	// 低置信度不再强制退回长持有防守：优先短线策略，但由行情仓位上限约束总风险。
	if snap.Confidence < 0.5 {
		for _, candidate := range []string{"swing_v1", "defensive_v1"} {
			if PluginExists(candidate) {
				return candidate
			}
		}
	}
	return ResolvePlugin(list[0]).ID()
}

// Analyze 生成组合计划。bars 必须包含持仓、候选池与指数。
func Analyze(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config) *Plan {
	return AnalyzeAt(acct, quotes, bars, indexBars, sectors, cfg, time.Now())
}

// AnalyzeAt 是 Analyze 的可注入时钟版本，供历史回测按交易日复现持有天数与过期规则。
// Signals 为策略内核可选的外部事件信号；零值/nil 表示无额外信息，不改变评分。
type Signals struct {
	// NewsSentiment 个股新闻情绪，取值 [-1,1]；正数利好、负数利空。
	NewsSentiment map[string]float64
	// MoneyFlowRatio 个股主力资金净流入占成交额比例（百分比，如 +3.2 表示净流入 3.2%）。
	MoneyFlowRatio map[string]float64
	// LongScore 全市场快照中线趋势评分（0~100）；SpecScore 投机热度评分（0~100）。
	LongScore map[string]float64
	SpecScore map[string]float64
}

// AnalyzeAt 无外部事件信号的确定性策略入口。
func AnalyzeAt(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, now time.Time) *Plan {
	return analyzeAt(acct, quotes, bars, indexBars, sectors, cfg, now, true, nil)
}

// AnalyzeSignalsAt 带新闻情绪等外部信号的策略入口；sig 为 nil 时与 AnalyzeAt 等价。
func AnalyzeSignalsAt(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, sig *Signals, now time.Time) *Plan {
	return analyzeAt(acct, quotes, bars, indexBars, sectors, cfg, now, true, sig)
}

// AnalyzeExitsAt 只计算持仓退出，不做候选排名与建仓。
// 供盘中 20 秒快速退出使用，避免每轮拉取全候选池 K 线。
func AnalyzeExitsAt(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, now time.Time) *Plan {
	return analyzeAt(acct, quotes, bars, indexBars, sectors, cfg, now, false, nil)
}

func analyzeAt(acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, now time.Time, withCandidates bool, sig *Signals) *Plan {
	cfg = cfg.normalized()
	p := &Plan{Equity: equity(acct, quotes), Params: cfg}
	if acct == nil {
		p.Regime = RegimeNeutral
		return p
	}
	for _, pos := range acct.Positions {
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			p.Invested += float64(pos.Shares) * q.Price
		} else {
			p.Invested += float64(pos.Shares) * pos.AvgCost
		}
	}

	snap := regime.Detect(indexBars, breadth(quotes))
	p.Regime = Regime(snap.State)
	p.RegimeLabel = snap.Label
	p.RegimeConfidence = snap.Confidence
	p.Drivers = append([]string(nil), snap.Drivers...)
	p.Exposure = snap.ExposureCap() // 总仓位上限（占总资产）
	if cfg.MaxTotalWeight > 0 && cfg.MaxTotalWeight < p.Exposure {
		p.Exposure = cfg.MaxTotalWeight // AI 自主授权总仓硬上限，与市场状态上限取小
	}

	sectorOf := func(code string) string {
		if sectors != nil {
			if s := strings.TrimSpace(sectors[code]); s != "" {
				return s
			}
		}
		return "其他"
	}

	// 1) 持仓退出阶梯
	exited := map[string]bool{}
	for i := range acct.Positions {
		pos := &acct.Positions[i]
		q, ok := quotes[pos.Code]
		if !ok || q.Price <= 0 {
			continue
		}
		// 入场、退出与组合在险统一使用 effectiveBars：主源下把当日未完成 bar 更新为实时快照，
		// 备源/盘前末根为昨日时不覆盖昨日 bar；q.Price 仍直接用于 R、止损与退出触发。
		m := Compute(effectiveBars(bars[pos.Code], q, now))
		ctx := holdContext{regime: p.Regime}
		if cfg.Experiment.TimeStopTradingDays || cfg.EnableT1Rotation {
			ctx.tradingDays = tradingDaysHeld(indexBars, pos.BuyDate, now)
			ctx.tradingDaysValid = len(indexBars) > 0
		}
		if cfg.Experiment.FreezeEntryR {
			ctx.entryRisk = entryRiskAt(bars[pos.Code], pos, cfg)
		}
		h, action := holdingPlanWith(pos, q, m, cfg, now, ctx)
		p.Holdings = append(p.Holdings, h)
		if action != nil {
			p.Actions = append(p.Actions, *action)
			if action.Shares >= pos.Shares {
				exited[pos.Code] = true
			}
		}
	}

	// 2) 候选评分与建仓
	if !withCandidates {
		return p
	}
	ranked := rankCandidates(p, acct, quotes, bars, indexBars, sectors, cfg, sectorOf, sig, now)
	p.Candidates = ranked

	// T+1 轮动：满仓时用机会成本换股，卖出可卖的最弱持仓，为高 EV2 候选腾出当日名额。
	if cfg.EnableT1Rotation && len(ranked) > 0 {
		if evict := rotationEviction(p, acct, quotes, ranked, cfg, now); evict != nil {
			p.Actions = append(p.Actions, *evict)
			p.Notes = append(p.Notes, fmt.Sprintf("机会成本换股：卖出 %s(%s)，为 2 日 EV 更高的候选腾出名额（%s）", evict.Name, evict.Code, evict.Reason))
		}
	}

	// 先模拟本轮退出：释放的现金、仓位与行业名额要能立即用于新开仓。
	exitedQty := map[string]int{}
	for _, a := range p.Actions {
		if a.Side == "sell" && a.Shares > 0 {
			exitedQty[a.Code] += a.Shares
		}
	}
	remaining := make([]model.Position, 0, len(acct.Positions))
	for _, pos := range acct.Positions {
		sh := pos.Shares - exitedQty[pos.Code]
		if sh <= 0 {
			continue
		}
		pos.Shares = sh
		remaining = append(remaining, pos)
	}
	effMax := cfg.MaxPositions
	if cfg.EnableT1Rotation && cfg.ReserveSlots > 0 {
		effMax = cfg.MaxPositions - cfg.ReserveSlots
		if effMax < 1 {
			effMax = 1
		}
	}
	slots := effMax - len(remaining)
	if slots <= 0 || (p.Regime == RegimeBear && !cfg.BearDip) {
		if p.Regime == RegimeBear && !cfg.BearDip {
			p.Notes = append(p.Notes, "空头状态：暂停新开仓，只执行持仓退出")
		}
		return p
	}
	if cfg.EnableT1Rotation {
		p.Notes = append(p.Notes, fmt.Sprintf("T+1 日频轮动：决策视野 %d 个交易日，2日期望收益≥%.1f%%、盈亏比≥%.1f；预留 %d 个机动名额", cfg.HorizonDays, cfg.MinEV2Pct*100, cfg.MinRR2, cfg.ReserveSlots))
	}
	bearDip := p.Regime == RegimeBear
	if bearDip {
		if cfg.EnableT1Rotation {
			p.Notes = append(p.Notes, "空头状态：短线动量/回踩/超跌分档控仓，风险预算×0.7，核心仓12%–15%、机动仓单只≤机动额度/只数")
		} else {
			p.Notes = append(p.Notes, "空头状态：允许受控低吸试探仓（6项条件满足4项，策略风险预算×0.65，核心目标仓位12%–15%）")
		}
	}

	capValue := p.Equity * cfg.MaxSingleWeight
	totalCap := p.Equity * cfg.MaxSectorWeight
	sectorCount := map[string]int{}
	sectorValue := map[string]float64{}
	simInvested := 0.0
	for i := range remaining {
		pos := &remaining[i]
		s := sectorOf(pos.Code)
		sectorCount[s]++
		value := float64(pos.Shares) * pos.AvgCost
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			value = float64(pos.Shares) * q.Price
		}
		sectorValue[s] += value
		simInvested += value
	}
	simCash := acct.Cash
	for _, a := range p.Actions {
		if a.Side == "sell" && a.Price > 0 {
			simCash += float64(a.Shares) * a.Price * 0.9985 // 扣佣金/印花税/过户费近似
		}
	}
	simPositions := len(remaining)
	// 组合在险：所有持仓的 ATR 止损距离之和；新开仓必须留出风险预算。
	simHeat := portfolioHeat(remaining, quotes, bars, cfg, now)
	riskPct := cfg.RiskPerTradePct * p.Regime.riskFactor()
	// 战术投机仓独立预算：最多 TacticalMaxPositions 只、总市值不超过总资产 TacticalMaxWeight、单笔风险缩放。
	tacticalMaxPos := cfg.TacticalMaxPositions
	if tacticalMaxPos <= 0 {
		tacticalMaxPos = 2
	}
	tacticalScale := cfg.TacticalRiskScale
	if tacticalScale <= 0 {
		tacticalScale = 0.6
	}
	tacticalMaxWeight := cfg.TacticalMaxWeight
	if tacticalMaxWeight <= 0 {
		tacticalMaxWeight = 0.20
	}
	tacticalCap := p.Equity * tacticalMaxWeight
	tacticalCount, tacticalValue := 0, 0.0

	for i := range ranked {
		c := &ranked[i]
		if slots <= 0 || simPositions >= effMax {
			break
		}
		line := c.Line
		if line == "" {
			line = "core"
		}
		if cfg.EnableT1Rotation {
			tier := rotationTier(*c, cfg)
			if tier == "" {
				continue
			}
			line = tier
			c.Line = tier
		} else if c.Score < cfg.MinScore {
			continue
		}
		// 择价硬门槛：不追当日最高位、上方空间/止损距离（盈亏比）不足不买。
		if cfg.MaxDayPos > 0 && c.DayPos > 0 && c.DayPos/100 > cfg.MaxDayPos {
			continue
		}
		if cfg.MinOdds > 0 && c.Odds > 0 && c.Odds < cfg.MinOdds {
			continue
		}
		if sectorCount[c.Sector] >= cfg.MaxSectorCount {
			continue
		}
		// 行业额度按“剩余空间”收缩，而不是整笔跳过：避免第一只占满后其余同行业标的全被拒。
		room := capValue
		if totalCap > 0 {
			left := totalCap - sectorValue[c.Sector]
			if left <= 0 {
				continue
			}
			if left < room {
				room = left
			}
		}
		if line == "tactical" {
			if !cfg.EnableTactical {
				continue
			}
			if tacticalCount >= tacticalMaxPos {
				continue
			}
			if tacticalCap > 0 {
				troom := tacticalCap - tacticalValue
				if troom <= 0 {
					continue
				}
				// 机动仓单只上限 = 机动总额度/最大只数，避免第一只机动仓吃掉全部战术额度。
				if singleCap := tacticalCap / float64(tacticalMaxPos); singleCap > 0 && singleCap < troom {
					troom = singleCap
				}
				if troom < room {
					room = troom
				}
			}
		} else if cfg.EnableT1Rotation && cfg.CoreMaxWeight > 0 {
			// 核心仓目标仓位 12%–15%：软上限 15%，硬上限仍为 MaxSingleWeight 18%。
			if croom := p.Equity * cfg.CoreMaxWeight; croom < room {
				room = croom
			}
		}
		q := quotes[c.Code]
		cRiskPct := riskPct
		if bearDip {
			// 空头下短线机会仍可参与，但风险预算压到 70%；核心仓目标仓位由下方 CoreMinWeight
			// 兜底到 12%，机动仓只吃机动额度/只数上限，均受总在险/现金/单票硬上限约束。
			cRiskPct = cfg.RiskPerTradePct * 0.7
		}
		atrPct := 0.0
		if c.Price > 0 {
			atrPct = c.ATR / c.Price
		}
		if cfg.TargetATRPct > 0 && atrPct > 0 {
			// 波动率目标：高波动标的自动缩risk，低波动标的适度放大，避免“越高波动越重仓”。
			volScale := clamp(cfg.TargetATRPct/atrPct, 0.65, 1.35)
			cRiskPct *= volScale
		}
		if line == "tactical" {
			cRiskPct *= tacticalScale
		}
		if cfg.ConvictionSizing && !bearDip {
			// 信心加权：高评分核心候选小幅提风险，低分候选缩减，避免高信念机会仓位不足。
			switch {
			case c.Score >= 80:
				cRiskPct *= 1.15
			case c.Score < 65:
				cRiskPct *= 0.85
			}
			if capRisk := cfg.RiskPerTradePct * 1.25; capRisk > 0 && cRiskPct > capRisk {
				cRiskPct = capRisk
			}
		}
		shares := sizePosition(q, c.ATR, p.Equity, simCash, cfg, cRiskPct)
		if shares <= 0 {
			continue
		}
		if line != "tactical" && cfg.EnableT1Rotation && cfg.CoreMinWeight > 0 && c.Price > 0 {
			// 核心仓目标下限 12%：风险预算缩得过小时补足到目标区间，硬约束在后续统一压回。
			minShares := int(math.Ceil(p.Equity*cfg.CoreMinWeight/c.Price/100)) * 100
			if shares < minShares {
				shares = minShares
			}
		}
		stopDist := stopDistance(c.Price, c.ATR, cfg)
		// 组合风险预算：不为单票突破总在险上限，必要时缩量而不是整笔丢弃。
		if p.Equity > 0 {
			allowed := p.Equity*cfg.MaxPortfolioHeat - simHeat
			if allowed <= 0 {
				continue
			}
			if riskAmt := float64(shares) * stopDist; riskAmt > allowed {
				shares = int(allowed/stopDist/100) * 100
				if shares <= 0 {
					continue
				}
			}
		}
		value := float64(shares) * c.Price
		if value > room {
			shares = int(room/c.Price/100) * 100
			value = float64(shares) * c.Price
		}
		if shares <= 0 {
			continue
		}
		if simCash-value < p.Equity*cfg.MinCashPct {
			continue
		}
		if p.Equity > 0 && (simInvested+value)/p.Equity > p.Exposure+0.0001 {
			continue
		}
		// 最小单笔金额与交易成本约束：滤掉费用占比过高的碎单。
		if cfg.MinTicket > 0 && value < cfg.MinTicket {
			continue
		}
		if value > 0 {
			expProfit := float64(shares) * cfg.TakeProfitR * stopDist
			roundTripCost := 10 + 2*value*0.00025 + value*0.0005 + value*0.00002 + value*0.001
			if expProfit < roundTripCost*1.5 {
				continue
			}
		}
		c.Shares = shares
		c.Stop = c.Price - stopDist
		if c.Stop <= 0 {
			c.Stop = c.Price * 0.92
		}
		c.Target = c.Price + cfg.TakeProfitR*(c.Price-c.Stop)
		lineLabel := "核心仓"
		if line == "tactical" {
			lineLabel = "战术仓"
		}
		reason := fmt.Sprintf("量化入选[%s]：%s，评分%.0f，%s", lineLabel, c.Setup, c.Score, c.Reason)
		if cfg.EnableT1Rotation {
			reason = fmt.Sprintf("量化入选[%s]：%s，评分%.0f，2日空间%.1f%% 盈亏比%.2f 期望%.2f%%，%s",
				lineLabel, c.Setup, c.Score, c.Upside2Pct, c.RR2, c.EV2*100, c.Reason)
		}
		act := Action{
			Code: c.Code, Name: c.Name, Side: "buy", Shares: shares, Price: c.Price,
			Reason: reason, Kind: "entry", Stop: c.Stop, Target: c.Target, Score: c.Score, Sector: c.Sector,
			EntryLow: c.EntryLow, EntryHigh: c.Entry, ATR: c.ATR,
			Odds: c.Odds, DayPos: c.DayPos, VWAP: c.VWAP, Line: line,
			EntryStyle: c.EntryStyle, EV2: c.EV2, RR2: c.RR2, Horizon: cfg.HorizonDays,
		}
		if cfg.LimitEntry && c.Entry > 0 && (c.Entry < c.Price || (cfg.EnableT1Rotation && (c.EntryStyle == "strong" || c.EntryStyle == "tail"))) {
			// 低吸以买区限价挂单；轮动强势/尾盘模式以现价限价起步，由执行层按信心阶梯小幅上浮。
			act.OrderType = "limit"
			act.LimitPrice = c.Entry
			switch {
			case cfg.EnableT1Rotation && c.EntryStyle == "strong":
				act.Reason = fmt.Sprintf("%s；强势确认限价%.2f起步，可按信心小幅上浮", reason, c.Entry)
			case cfg.EnableT1Rotation && c.EntryStyle == "tail":
				act.Reason = fmt.Sprintf("%s；尾盘先手限价%.2f，次日冲高兑现", reason, c.Entry)
			default:
				act.Reason = fmt.Sprintf("%s；买区%.2f-%.2f限价低吸，不追高", reason, c.EntryLow, c.Entry)
			}
		}
		p.Actions = append(p.Actions, act)
		simHeat += float64(shares) * stopDist
		simCash -= value
		simInvested += value
		simPositions++
		slots--
		sectorCount[c.Sector]++
		sectorValue[c.Sector] += value
		if line == "tactical" {
			tacticalCount++
			tacticalValue += value
		}
	}
	// 日频卫星仓：核心/机动仓都未出手时，用独立 <=5% 资金上限的次级机会维持每日参与。
	// 不改变核心仓门槛、不占用核心仓风险预算之外的额度；核心仓空仓且当日无核心买入时启用，
	// 熊市允许卫星仓接棒（不再用 !bearDip 禁用），但卫星持仓本身不视为核心仓持仓。
	if cfg.EnableDailySatellite && cfg.EnableT1Rotation && slots > 0 && simPositions < effMax && p.Equity > 0 {
		satMax := cfg.SatelliteMaxPositions
		if satMax < 1 {
			satMax = 1
		}
		singleWeight := cfg.SatelliteMaxWeight / float64(satMax)
		satCap := p.Equity * cfg.SatelliteMaxWeight
		satCount, satValue, coreHeld := satelliteHoldingStats(remaining, quotes, p.Equity, singleWeight)
		acted := map[string]bool{}
		coreBuys := 0
		for _, a := range p.Actions {
			if a.Side == "buy" {
				acted[a.Code] = true
				coreBuys++
			}
		}
		// 卫星仓是“核心仓空仓日/无核心信号日”的补充，不在核心仓已持仓或已出手时叠加低质量交易。
		if coreBuys > 0 || coreHeld {
			return p
		}
		for i := range ranked {
			if satCount >= satMax || slots <= 0 || simPositions >= effMax {
				break
			}
			c := &ranked[i]
			if acted[c.Code] || !satelliteCandidateEligible(*c, cfg) {
				continue
			}
			if sectorCount[c.Sector] >= cfg.MaxSectorCount {
				continue
			}
			room := p.Equity * singleWeight
			if left := satCap - satValue; left < room {
				room = left
			}
			if totalCap > 0 {
				if left := totalCap - sectorValue[c.Sector]; left < room {
					room = left
				}
			}
			if room <= 0 {
				continue
			}
			q := quotes[c.Code]
			if q.Price <= 0 {
				continue
			}
			shares := int(room/q.Price/100) * 100
			if shares <= 0 {
				continue
			}
			stopDist := stopDistance(c.Price, c.ATR, cfg)
			if allowed := p.Equity*cfg.MaxPortfolioHeat - simHeat; allowed <= 0 {
				continue
			} else if riskAmt := float64(shares) * stopDist; riskAmt > allowed {
				shares = int(allowed/stopDist/100) * 100
				if shares <= 0 {
					continue
				}
			}
			value := float64(shares) * c.Price
			if value < cfg.SatelliteMinTicket {
				continue
			}
			if simCash-value < p.Equity*cfg.MinCashPct {
				continue
			}
			if (simInvested+value)/p.Equity > p.Exposure+0.0001 {
				continue
			}
			c.Shares = shares
			c.Stop = c.Price - stopDist
			if c.Stop <= 0 {
				c.Stop = c.Price * 0.92
			}
			c.Target = c.Price + cfg.TakeProfitR*(c.Price-c.Stop)
			reason := fmt.Sprintf("日频卫星仓[%s]：%s，评分%.0f，2日空间%.1f%% 盈亏比%.2f 期望%.2f%%，独立%.1f%%资金上限",
				"卫星", c.Setup, c.Score, c.Upside2Pct, c.RR2, c.EV2*100, cfg.SatelliteMaxWeight*100)
			act := Action{
				Code: c.Code, Name: c.Name, Side: "buy", Shares: shares, Price: c.Price,
				Reason: reason, Kind: "entry", Stop: c.Stop, Target: c.Target, Score: c.Score, Sector: c.Sector,
				EntryLow: c.EntryLow, EntryHigh: c.Entry, ATR: c.ATR,
				Odds: c.Odds, DayPos: c.DayPos, VWAP: c.VWAP, Line: "satellite",
				EntryStyle: c.EntryStyle, EV2: c.EV2, RR2: c.RR2, Horizon: cfg.HorizonDays,
			}
			if cfg.LimitEntry && c.Entry > 0 && (c.Entry < c.Price || (c.EntryStyle == "strong" || c.EntryStyle == "tail")) {
				act.OrderType = "limit"
				act.LimitPrice = c.Entry
				switch c.EntryStyle {
				case "strong":
					act.Reason = fmt.Sprintf("%s；强势确认限价%.2f起步，可按信心小幅上浮", reason, c.Entry)
				case "tail":
					act.Reason = fmt.Sprintf("%s；尾盘先手限价%.2f，次日冲高兑现", reason, c.Entry)
				default:
					act.Reason = fmt.Sprintf("%s；买区%.2f-%.2f限价低吸，不追高", reason, c.EntryLow, c.Entry)
				}
			}
			p.Actions = append(p.Actions, act)
			acted[c.Code] = true
			simHeat += float64(shares) * stopDist
			simCash -= value
			simInvested += value
			simPositions++
			slots--
			sectorCount[c.Sector]++
			sectorValue[c.Sector] += value
			satCount++
			satValue += value
		}
		if satCount > 0 {
			p.Notes = append(p.Notes, fmt.Sprintf("日频卫星仓：独立 %.1f%% 资金上限、最多 %d 只，低 EV 门槛维持每日参与；核心仓门槛不变", cfg.SatelliteMaxWeight*100, satMax))
		}
	}
	return p
}

// satelliteCandidateEligible 判断候选是否进入日频卫星仓。
// 熊市实际候选评分常见 47–50、校准后净 EV 约 -0.3%~+0.1%，若沿用核心评分/正 EV 门槛会整日 0 买入；
// 卫星仓独立使用 45 分下限与 -0.3% 净 EV 下限（单只 2.5% 仓位，预期损耗上限约总资产 0.0075%），
// 仍保留 RR2≥1.8、日内位置与盈亏比过滤，由 EV 从高到低排序取前 2 只。
func satelliteCandidateEligible(c Candidate, cfg Config) bool {
	if c.Score < cfg.SatelliteMinScore {
		return false
	}
	if c.RR2 < cfg.SatelliteMinRR2 || c.EV2 < cfg.SatelliteMinEV2Pct {
		return false
	}
	if cfg.MaxDayPos > 0 && c.DayPos > 0 && c.DayPos/100 > cfg.MaxDayPos {
		return false
	}
	if cfg.MinOdds > 0 && c.Odds > 0 && c.Odds < cfg.MinOdds {
		return false
	}
	return true
}

// satelliteHoldingStats 将既有持仓归入卫星仓或核心仓：
// 优先使用成交时落库的显式策略线标签（line=satellite/core）；仅对旧持仓回退到
// “市值不超过卫星单只额度 1.4 倍”的保守近似，避免新仓被市值波动误判。
func satelliteHoldingStats(remaining []model.Position, quotes map[string]model.Stock, equity, singleWeight float64) (satCount int, satValue float64, coreHeld bool) {
	for i := range remaining {
		pos := &remaining[i]
		px := pos.AvgCost
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			px = q.Price
		}
		val := float64(pos.Shares) * px
		line := strings.ToLower(strings.TrimSpace(pos.Line))
		if line == "satellite" {
			satCount++
			satValue += val
			continue
		}
		if line != "" {
			coreHeld = true
			continue
		}
		if equity > 0 && singleWeight > 0 && val/equity <= singleWeight*1.4 {
			satCount++
			satValue += val
			continue
		}
		coreHeld = true
	}
	return satCount, satValue, coreHeld
}

// holdContext 携带实验开关需要的上下文（默认零值 = 现有行为）。
type holdContext struct {
	tradingDays      int     // V3：按 indexBars 计的持有交易日数
	tradingDaysValid bool    // indexBars 是否可用
	entryRisk        float64 // V4：入场日冻结 R；<=0 回退动态 R
	regime           Regime  // 统一校准 EV 使用的市场状态
}

// holdingPlan 保持既有签名：等价于零值实验上下文（默认路径逐字节不变）。
func holdingPlan(pos *model.Position, q model.Stock, m Metrics, cfg Config, now time.Time) (Holding, *Action) {
	return holdingPlanWith(pos, q, m, cfg, now, holdContext{})
}

func holdingPlanWith(pos *model.Position, q model.Stock, m Metrics, cfg Config, now time.Time, ctx holdContext) (Holding, *Action) {
	atr := m.ATR
	if atr <= 0 {
		atr = q.Price * 0.03
	}
	stop := pos.AvgCost - cfg.ATRStopMult*atr
	if stop <= 0 {
		stop = pos.AvgCost * 0.88
	}
	risk := pos.AvgCost - stop
	if risk < q.Price*0.015 {
		risk = q.Price * 0.015
		stop = pos.AvgCost - risk
	}
	if cfg.EnableT1Rotation {
		if sd := stopDistance(pos.AvgCost, atr, cfg); sd > 0 {
			stop = pos.AvgCost - sd
			risk = sd
		}
	}
	// V4：profitR 分母冻结为入场日 R；止损/移动止损/保本价格位仍按当前 ATR。
	riskDenom := risk
	if cfg.Experiment.FreezeEntryR && ctx.entryRisk > 0 {
		riskDenom = ctx.entryRisk
	}
	high := pos.HighSinceBuy
	if q.High > high {
		high = q.High
	}
	profitR := (q.Price - pos.AvgCost) / riskDenom
	// 趋势没走出来之前不启用移动止损，避免刚建仓就被正常波动扫掉。
	if high > pos.AvgCost && profitR >= cfg.TrailActivateR {
		trailMult := cfg.ATRTrailMult
		if profitR >= cfg.SecondTakeR {
			trailMult = math.Max(1.2, cfg.ATRTrailMult*0.7)
		}
		trail := high - trailMult*atr
		if trail > stop {
			stop = trail
		}
	}
	if profitR >= cfg.BreakevenR {
		be := pos.AvgCost * 1.002
		if be > stop {
			stop = be
		}
	}
	target := pos.AvgCost + cfg.TakeProfitR*riskDenom
	days := daysHeld(pos.BuyDate, now)
	timeStopDays := days
	if cfg.Experiment.TimeStopTradingDays && ctx.tradingDaysValid {
		timeStopDays = ctx.tradingDays
	}
	stage := pos.TakeStage
	if stage <= 0 && pos.PartialTPDone {
		stage = 1
	}
	h := Holding{
		Code: pos.Code, Name: pos.Name, Shares: pos.Shares, Cost: pos.AvgCost,
		Price: q.Price, ProfitR: round2(profitR), Stop: round2(stop), Target: round2(target),
		ATR: round2(atr), DaysHeld: days,
	}
	// 涨停封板时（有涨停价且现价触及涨停）不执行最后一段清仓，让利润奔跑，由移动止损保护。
	atLimitUp := q.LimitUp > 0 && q.Price >= q.LimitUp-0.001
	if cfg.EnableT1Rotation {
		return rotationHoldingPlan(pos, q, m, cfg, now, ctx, h, atr, stop, riskDenom, target, profitR, stage, atLimitUp)
	}
	if q.Price <= stop {
		h.State = "已触发止损"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("策略止损：现价%.2f 跌破止损%.2f（%+.1fR）", q.Price, stop, profitR),
			Kind:   "stop", Stop: stop,
		}
	}
	// 三段式兑现：1R 减 30%，1.8R 再减 30%，2.8R 全部落袋；剩余仓位用移动止损保护。
	if profitR >= cfg.RunWinnerR && pos.Shares > 0 && !atLimitUp {
		h.State = "全部止盈"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: fmt.Sprintf("分批止盈③：达到%.1fR，全部兑现%d股", profitR, pos.Shares),
			Kind:   "take", Stop: stop, Target: target,
		}
	}
	if stage < 1 && profitR >= cfg.FirstTakeR {
		if shares := partialSharesExp(pos.Shares, cfg.FirstTakePct, cfg.Experiment.DisableSub200PartialRule); shares > 0 {
			h.State = "首段止盈"
			return h, &Action{
				Code: pos.Code, Name: pos.Name, Side: "sell", Shares: shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
				Reason: fmt.Sprintf("分批止盈①：达到%.1fR，卖出%d股，剩余仓位上移止损", profitR, shares),
				Kind:   "take", Stop: stop, Target: target,
			}
		}
	}
	if stage < 2 && profitR >= cfg.SecondTakeR {
		if shares := partialSharesExp(pos.Shares, cfg.SecondTakePct, cfg.Experiment.DisableSub200PartialRule); shares > 0 {
			h.State = "二段止盈"
			return h, &Action{
				Code: pos.Code, Name: pos.Name, Side: "sell", Shares: shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
				Reason: fmt.Sprintf("分批止盈②：达到%.1fR，卖出%d股，剩余仓位跟踪止盈", profitR, shares),
				Kind:   "take", Stop: stop, Target: target,
			}
		}
	}
	if timeStopDays >= cfg.TimeStopDays && profitR < 0.5 {
		h.State = "时间止损"
		reason := fmt.Sprintf("时间止损：持有%d日仅%+.1fR，资金效率不足", days, profitR)
		if cfg.Experiment.TimeStopTradingDays {
			reason = fmt.Sprintf("时间止损：持有%d交易日仅%+.1fR，资金效率不足", timeStopDays, profitR)
		}
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: reason,
			Kind:   "time", Stop: stop,
		}
	}
	if m.MA60 > 0 && q.Price < m.MA60 && m.MA20 < m.MA60 && profitR < 0.2 {
		h.State = "趋势破位"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: "趋势破位：价格与MA20均跌破MA60",
			Kind:   "trend", Stop: stop,
		}
	}
	// V1：移除动能衰竭整仓退出；V2：仅在 profitR < -KineticRequireLossR 时触发（仍保留其余条件）。
	kineticTrigger := profitR < 0
	if cfg.Experiment.KineticRequireLossR > 0 {
		kineticTrigger = profitR < -cfg.Experiment.KineticRequireLossR
	}
	if !cfg.Experiment.DisableKineticExit && days >= 3 && kineticTrigger && m.MA10 > 0 && q.Price < m.MA10 && m.MA5 < m.MA10 {
		h.State = "动能衰竭"
		return h, &Action{
			Code: pos.Code, Name: pos.Name, Side: "sell", Shares: pos.Shares, Price: q.Price, Cost: pos.AvgCost, ATR: round2(atr),
			Reason: "动能衰竭：持有3日仍亏损且跌破MA10，短线逻辑失效",
			Kind:   "trend", Stop: stop,
		}
	}
	// 浮盈强趋势加仓（每个持仓周期最多一次）：只在核心趋势健康、尚未进入首段止盈前执行，
	// 加仓股数按原持仓比例计算，实际可成交性/单票权重/现金仍由风控闸门复核。
	if cfg.EnablePyramiding && pos.AddCount == 0 && stage == 0 && !atLimitUp &&
		profitR >= cfg.PyramidMinR && profitR < cfg.FirstTakeR &&
		m.MA20 > 0 && m.MA60 > 0 && q.Price > m.MA20 && m.MA20 > m.MA60 &&
		days <= maxInt(cfg.PyramidMaxDays, 1) {
		ratio := cfg.PyramidRatio
		if ratio <= 0 || ratio > 1 {
			ratio = 0.4
		}
		if addShares := pyramidShares(pos.Shares, ratio); addShares > 0 {
			h.State = "浮盈加仓"
			return h, &Action{
				Code: pos.Code, Name: pos.Name, Side: "buy", Shares: addShares, Price: q.Price,
				OrderType: "limit", LimitPrice: q.Price,
				Cost: pos.AvgCost, ATR: round2(atr), Score: 80, Stop: stop, Target: target,
				Reason: fmt.Sprintf("浮盈加仓：趋势健康（现价>MA20>MA60），浮盈%+.1fR，顺势加仓%d股", profitR, addShares),
				Kind:   "add",
			}
		}
	}
	// 趋势转弱减仓（每个持仓周期最多一次）：已有浮盈但跌破 MA10，先兑现一半降低回撤，
	// 避免利润全部回吐后被动止损；剩余仓位继续由止损/移动止损保护。
	if cfg.EnableWeakReduce && pos.ReduceCount == 0 && profitR > 0.2 &&
		m.MA10 > 0 && q.Price < m.MA10 && pos.Shares >= 200 {
		ratio := cfg.WeakReduceRatio
		if ratio <= 0 || ratio >= 1 {
			ratio = 0.5
		}
		if cut := partialSharesExp(pos.Shares, ratio, false); cut > 0 {
			h.State = "趋势减仓"
			return h, &Action{
				Code: pos.Code, Name: pos.Name, Side: "sell", Shares: cut, Price: q.Price, Cost: pos.AvgCost,
				ATR: round2(atr), Stop: stop, Target: target,
				Reason: fmt.Sprintf("趋势转弱减仓：浮盈%+.1fR但跌破MA10（%.2f），减仓%d股锁定利润", profitR, m.MA10, cut),
				Kind:   "reduce",
			}
		}
	}
	h.State = "持有"
	return h, nil
}

// pyramidShares 计算加仓股数：按整手取整，至少 100 股；比例无效时返回 0。
func pyramidShares(cur int, ratio float64) int {
	if cur <= 0 || ratio <= 0 {
		return 0
	}
	raw := int(float64(cur) * ratio)
	sh := (raw / 100) * 100
	if sh < 100 {
		sh = 100
	}
	return sh
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// partialShares 计算分批卖出股数：至少 100 股，且必须给剩余仓位留 100 股。
// 小于 200 股的持仓无法安全拆分，返回 0 交给后续全仓兑现逻辑。
func partialShares(total int, pct float64) int {
	return partialSharesExp(total, pct, false)
}

// partialSharesExp 为 V5 实验版本；disableSub200=false 时与旧 partialShares 完全等价。
func partialSharesExp(total int, pct float64, disableSub200 bool) int {
	if pct <= 0 || pct >= 1 {
		return 0
	}
	if !disableSub200 && total < 200 {
		return 0
	}
	shares := int(float64(total)*pct/100) * 100
	if shares < 100 {
		shares = 100
	}
	if total-shares < 100 {
		shares = total - 100
	}
	if shares < 0 {
		shares = 0
	}
	return shares
}

// tradingDaysHeld 返回 BuyDate 之后、now 所在交易日（含）之前的交易日根数（V3）。
func tradingDaysHeld(indexBars []model.Bar, buyDate string, now time.Time) int {
	buy := barTradingDate(buyDate)
	today := now.In(tradingTZ).Format("2006-01-02")
	if buy == "" || today == "" {
		return 0
	}
	n := 0
	for _, b := range indexBars {
		d := barTradingDate(b.Date)
		if d > buy && d <= today {
			n++
		}
	}
	return n
}

// entryRiskAt 用入场日（BuyDate 当日或之前最近 bar）的 ATR14 与收盘价计算冻结 R（V4）。
// 定义：R_entry = max(ATRStopMult*ATR_entry, entryClose*1.5%)；数据不足返回 0（回退动态 R）。
func entryRiskAt(bars []model.Bar, pos *model.Position, cfg Config) float64 {
	buy := barTradingDate(pos.BuyDate)
	if buy == "" || len(bars) == 0 {
		return 0
	}
	j := -1
	for i := range bars {
		if barTradingDate(bars[i].Date) <= buy {
			j = i
		} else {
			break
		}
	}
	if j < 0 {
		return 0
	}
	sub := bars[:j+1]
	if len(sub) > 260 {
		sub = sub[len(sub)-260:]
	}
	m := Compute(sub)
	if m.ATR <= 0 {
		return 0
	}
	entryClose := bars[j].Close
	if entryClose <= 0 {
		entryClose = pos.AvgCost
	}
	risk := cfg.ATRStopMult * m.ATR
	if floor := entryClose * 0.015; risk < floor {
		risk = floor
	}
	if risk <= 0 {
		return 0
	}
	return risk
}

// tradingTZ 是 A 股交易日口径的固定时区（UTC+8）；日期守卫统一按北京时间判断“今天”，
// 避免服务器本地时区差异把交易日记错一天。
var tradingTZ = time.FixedZone("CST", 8*3600)

// barTradingDate 返回日线所属交易日（YYYY-MM-DD）；容忍带时间后缀的日期串。
func barTradingDate(date string) string {
	d := strings.TrimSpace(date)
	if len(d) > 10 {
		d = d[:10]
	}
	return d
}

// quoteTradingDate 返回报价所属交易日：优先 q.Time（换算到北京时间），
// q.Time 为零值时回退传入的 now，再回退当前时间。
func quoteTradingDate(q model.Stock, now time.Time) string {
	t := q.Time
	if t.IsZero() {
		t = now
	}
	if t.IsZero() {
		t = time.Now()
	}
	return t.In(tradingTZ).Format("2006-01-02")
}

// effectiveBars 返回策略指标统一口径的日线：入场评分、持仓退出与组合在险共用同一 basis。
// 仅当最后一根日线的交易日与报价交易日一致时，才用实时报价覆盖该根的 Close/High/Low；
// 若末根是昨日（Sina/Sohu 备源或盘前未生成今日 bar），原样保留 bars，避免把今日实时价
// 写进昨日 bar 造成 MA/ATR/High20 窗口错位。实时价 q.Price 仍由调用方直接用于 R、止损与退出触发。
// 回测中 q.Time 为回测日 15:00、末根日期为回测日，且 q.Price/High/Low 与末根 bar 相同，
// 覆盖结果与原始末根逐值等价，因此回测指标不变。
func effectiveBars(bars []model.Bar, q model.Stock, now time.Time) []model.Bar {
	return withQuote(bars, q, now)
}

// withQuote 用实时价覆盖最后一根日线的收盘/最高/最低，仅当最后一根日线属于报价交易日；
// 日期不一致（末根为昨日）或 q 无有效价格时原样返回 bars，不修改昨日 bar。
func withQuote(bars []model.Bar, q model.Stock, now time.Time) []model.Bar {
	if len(bars) == 0 || q.Price <= 0 {
		return bars
	}
	if barTradingDate(bars[len(bars)-1].Date) != quoteTradingDate(q, now) {
		return bars
	}
	out := append([]model.Bar(nil), bars...)
	last := &out[len(out)-1]
	last.Close = q.Price
	if q.High > 0 && q.High > last.High {
		last.High = q.High
	}
	if q.Low > 0 && (last.Low <= 0 || q.Low < last.Low) {
		last.Low = q.Low
	}
	return out
}

// candidateLiquidityAmount 返回用于资格过滤和流动性评分的成交额：取当日累计成交额与
// 近 5 根日线成交额最大值，避免开盘初期累计成交额偏低误杀活跃股，盘前回退到昨日成交额。
func candidateLiquidityAmount(q model.Stock, bars []model.Bar) float64 {
	amt := q.Amount
	start := len(bars) - 5
	if start < 0 {
		start = 0
	}
	for i := start; i < len(bars); i++ {
		if bars[i].Close > 0 && bars[i].Volume > 0 {
			// 日线 Bar 不含成交额字段，Volume 单位为手（1 手=100 股），用收盘价×成交量×100 近似成交额。
			if barAmt := bars[i].Close * float64(bars[i].Volume) * 100; barAmt > amt {
				amt = barAmt
			}
		}
	}
	return amt
}

func rankCandidates(p *Plan, acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar, indexBars []model.Bar, sectors map[string]string, cfg Config, sectorOf func(string) string, sig *Signals, now time.Time) []Candidate {
	held := map[string]bool{}
	for _, pos := range acct.Positions {
		held[pos.Code] = true
	}
	idxRet20 := Compute(indexBars).Ret20
	sectorRet := sectorStrengthMap(quotes, bars, sectorOf, now)
	type raw struct {
		c Candidate
	}
	var list []raw
	var watchList []Candidate
	funnel := FunnelStats{Universe: len(quotes)}
	for code, q := range quotes {
		if held[code] || q.Price <= 0 {
			continue
		}
		m := Compute(effectiveBars(bars[code], q, now))
		if cfg.EnableT1Rotation {
			if m.Bars < 30 || m.MA20 <= 0 {
				continue
			}
		} else if m.Bars < 60 || m.MA20 <= 0 || m.MA60 <= 0 {
			continue
		}
		funnel.DataOK++
		if q.Price < cfg.MinPrice || m.ATRPct < 0.008 || m.ATRPct > cfg.MaxATRPct*1.15 {
			continue
		}
		funnel.PriceATR++
		// 流动性口径取当日累计成交额与近 5 根日线成交额的最大值：开盘初期当日累计额只有
		// 全天的一小部分，只用当日累计会把大多数活跃股错误挡在池外；盘前则自然回退到昨日成交额。
		liqAmount := candidateLiquidityAmount(q, bars[code])
		if liqAmount > 0 && liqAmount < cfg.MinAmount {
			continue
		}
		funnel.Amount++
		if q.LimitUp > 0 && q.Price >= q.LimitUp-0.001 {
			continue // 涨停不追
		}
		funnel.LimitUp++
		dayPos := intradayPos(q)
		vwap := intradayVWAP(q)
		if cfg.EnableT1Rotation {
			if !shortTermEligible(m, q, dayPos, vwap, cfg) {
				continue
			}
		} else if !kindEligible(cfg.Kind, m, q, cfg) {
			continue
		}
		funnel.Kind++
		// 熊市低吸未通过的候选不进入量化动作，但仍保留为观察候选，供交易时段 AI 自主提案小仓试探。
		// 轮动模式已用短线形态门替代熊市低吸门，不再把非超跌/非严格多头股全部降为观察。
		watchOnly := false
		if !cfg.EnableT1Rotation && p.Regime == RegimeBear && cfg.BearDip && !bearDipEligible(m, q, dayPos, vwap) {
			watchOnly = true
		} else {
			funnel.BearDip++
		}
		var score float64
		var setup, reason string
		if cfg.EnableT1Rotation {
			setup = shortTermSetup(m, q, dayPos, vwap)
			score, reason = scoreShortTerm(m, q, idxRet20, dayPos, vwap, liqAmount)
		} else {
			score, setup, reason = scoreByKind(cfg.Kind, m, q, idxRet20)
		}
		// 板块相对强度：同板块 20 日平均涨幅显著强于指数的候选加分，弱势板块减分。
		sec := sectorOf(code)
		sr, hasSector := sectorRet[sec]
		if cfg.SectorStrengthWeight > 0 && hasSector {
			sScore := clamp(50+(sr-idxRet20)*180, 0, 100)
			delta := (sScore - 50) * cfg.SectorStrengthWeight
			score = clamp(score+delta, 0, 100)
			reason = fmt.Sprintf("%s 板块强度%+.1f%%", reason, sr*100)
		}
		// 择价/择时：日内位置、分时均价溢价、冲高回落长上影、上方空间与盈亏比。
		stopDist := stopDistance(q.Price, m.ATR, cfg)
		room := upsideRoom(m, q.Price, m.ATR)
		odds := 0.0
		if stopDist > 0 {
			odds = room / stopDist
		}
		if cfg.MaxDayPos > 0 || cfg.MinOdds > 0 || cfg.LimitEntry {
			if cfg.EnableT1Rotation {
				// 轮动模式不惩罚强势日内位置：强势确认是 1–2 日溢价的重要来源，过热由 EV2/概率与执行层约束处理。
				score = adjustScoreForRotation(score, q, odds)
			} else {
				score = adjustScoreForTiming(score, q, dayPos, vwap, odds)
			}
			if odds > 0 {
				reason = fmt.Sprintf("%s 日内位%.0f%% 空间%.1f%% 盈亏比%.2f", reason, dayPos*100, room/q.Price*100, odds)
			}
		}
		// 新闻情绪：仅对可靠缓存的个股关联资讯做有限加减分，不因单条利空一票否决。
		newsScore := 0.0
		if sig != nil && cfg.NewsWeight > 0 {
			if s, ok := sig.NewsSentiment[strings.ToLower(code)]; ok && s != 0 {
				if s > 1 {
					s = 1
				} else if s < -1 {
					s = -1
				}
				newsScore = s
				score = clamp(score+s*cfg.NewsWeight, 0, 100)
				if s > 0 {
					reason = fmt.Sprintf("%s 新闻情绪%+.2f(利好)", reason, s)
				} else {
					reason = fmt.Sprintf("%s 新闻情绪%+.2f(利空)", reason, s)
				}
			}
		}
		// 主力资金净占比：±5% 对应满权重加减分；缺失/零值不参与，不做一票否决。
		flowRatio := 0.0
		if sig != nil && cfg.FlowWeight > 0 {
			if r, ok := sig.MoneyFlowRatio[strings.ToLower(code)]; ok && r != 0 {
				if r > 10 {
					r = 10
				} else if r < -10 {
					r = -10
				}
				flowRatio = r
				norm := r / 5
				if norm > 1 {
					norm = 1
				} else if norm < -1 {
					norm = -1
				}
				score = clamp(score+norm*cfg.FlowWeight, 0, 100)
				reason = fmt.Sprintf("%s 资金流%+.1f%%", reason, r)
			}
		}
		line := "core"
		if !cfg.EnableT1Rotation && cfg.EnableTactical && isTacticalSetup(setup, m) {
			line = "tactical"
		}
		// 中线趋势评分（0~100）与投机热度（仅战术仓）：作为外部分类评分，±50 中枢映射到 ±1 倍权重。
		longScore, specScore := 0.0, 0.0
		if sig != nil {
			if v, ok := sig.LongScore[strings.ToLower(code)]; ok && v > 0 && cfg.LongScoreWeight > 0 {
				longScore = v
				score = clamp(score+clamp((v-50)/50, -1, 1)*cfg.LongScoreWeight, 0, 100)
				reason = fmt.Sprintf("%s 中线评分%.0f", reason, v)
			}
			if line == "tactical" && cfg.SpecWeight > 0 {
				if v, ok := sig.SpecScore[strings.ToLower(code)]; ok && v > 0 {
					specScore = v
					score = clamp(score+clamp((v-50)/50, -1, 1)*cfg.SpecWeight, 0, 100)
					reason = fmt.Sprintf("%s 投机热度%.0f", reason, v)
				}
			}
		}
		score = clamp(score, 0, 100)
		c := Candidate{
			Code: code, Name: q.Name, Sector: sec, Price: q.Price,
			Score: round2(score), ATR: round2(m.ATR), Setup: setup, Reason: reason,
			Ret20: round2(m.Ret20 * 100), RSI: round2(m.RSI),
			DayPos: round2(dayPos * 100), VWAP: round2(vwap), Odds: round2(odds),
			RoomPct: round2(room / q.Price * 100), SectorRet: round2(sr * 100), Line: line,
			NewsScore: round2(newsScore), FlowRatio: round2(flowRatio),
			LongScore: round2(longScore), SpecScore: round2(specScore),
		}
		if cfg.EnableT1Rotation {
			upside2, risk2, rr2, prob2, ev2 := rotationEdge(m, q, round2(score), dayPos, vwap, stopDist, cfg, p.Regime, setup)
			c.Upside2Pct = round2(upside2 * 100)
			c.Risk2Pct = round2(risk2 * 100)
			c.RR2 = round2(rr2)
			c.Prob2 = round2(prob2 * 100)
			c.EV2 = math.Round(ev2*10000) / 10000
			c.Odds = round2(rr2)
			c.RoomPct = c.Upside2Pct
			c.Reason = fmt.Sprintf("%s 2日空间%.1f%% 概率%.0f%% EV%.2f%%", c.Reason, c.Upside2Pct, c.Prob2, c.EV2*100)
			c.Line = "core"
			if tier := rotationTier(c, cfg); tier != "" {
				c.Line = tier
			}
			applyRotationEntry(&c, m, q, stopDist, vwap, dayPos, now, cfg)
		} else if cfg.LimitEntry {
			c.Entry, c.EntryLow = entryZone(c, stopDist, vwap, dayPos)
		}
		if watchOnly {
			watchList = append(watchList, c)
			continue
		}
		list = append(list, raw{c})
		funnel.Ranked++
	}
	p.Funnel = funnel
	if cfg.EnableT1Rotation {
		p.Notes = append(p.Notes, fmt.Sprintf("候选漏斗：报价%d→数据%d→价格/波动%d→成交额%d→非涨停%d→短线形态%d→入池%d（核心/机动分层）",
			funnel.Universe, funnel.DataOK, funnel.PriceATR, funnel.Amount, funnel.LimitUp, funnel.Kind, funnel.Ranked))
	} else {
		p.Notes = append(p.Notes, fmt.Sprintf("候选漏斗：报价%d→数据%d→价格/波动%d→成交额%d→非涨停%d→形态%d→熊市低吸%d→入池%d",
			funnel.Universe, funnel.DataOK, funnel.PriceATR, funnel.Amount, funnel.LimitUp, funnel.Kind, funnel.BearDip, funnel.Ranked))
	}
	sort.SliceStable(list, func(i, j int) bool {
		if cfg.EnableT1Rotation {
			if math.Abs(list[i].c.EV2-list[j].c.EV2) > 0.0001 {
				return list[i].c.EV2 > list[j].c.EV2
			}
		}
		if math.Abs(list[i].c.Score-list[j].c.Score) > 0.001 {
			return list[i].c.Score > list[j].c.Score
		}
		return quotes[list[i].c.Code].Amount > quotes[list[j].c.Code].Amount
	})
	out := make([]Candidate, 0, len(list))
	for _, r := range list {
		out = append(out, r.c)
	}
	// 观察候选按与正式候选相同的 2 日 EV/评分口径排序，最多保留 8 只供 AI 小仓提案。
	sort.SliceStable(watchList, func(i, j int) bool {
		if cfg.EnableT1Rotation {
			if math.Abs(watchList[i].EV2-watchList[j].EV2) > 0.0001 {
				return watchList[i].EV2 > watchList[j].EV2
			}
		}
		if math.Abs(watchList[i].Score-watchList[j].Score) > 0.001 {
			return watchList[i].Score > watchList[j].Score
		}
		return quotes[watchList[i].Code].Amount > quotes[watchList[j].Code].Amount
	})
	if len(watchList) > 8 {
		watchList = watchList[:8]
	}
	p.WatchCandidates = watchList
	return out
}

// sectorStrengthMap 计算每个板块的 20 日平均涨幅（按池内有足够日线的标的等权平均）。
// 样本不足 21 根日线的标的跳过；板块无有效样本时不出现在结果中（不虚构强度）。
func sectorStrengthMap(quotes map[string]model.Stock, bars map[string][]model.Bar, sectorOf func(string) string, now time.Time) map[string]float64 {
	sum := map[string]float64{}
	cnt := map[string]int{}
	for code, q := range quotes {
		bs := bars[code]
		if len(bs) < 21 || q.Price <= 0 {
			continue
		}
		m := Compute(effectiveBars(bs, q, now))
		if m.Bars < 21 || m.Ret20 == 0 {
			continue
		}
		sec := sectorOf(code)
		sum[sec] += m.Ret20
		cnt[sec]++
	}
	out := make(map[string]float64, len(sum))
	for sec, v := range sum {
		if cnt[sec] > 0 {
			out[sec] = v / float64(cnt[sec])
		}
	}
	return out
}

// isTacticalSetup 判断候选是否归入投机战术仓：放量突破/量价脉冲/平台突破，或显著放量+短期动量。
func isTacticalSetup(setup string, m Metrics) bool {
	switch setup {
	case "放量突破", "量价脉冲", "平台突破":
		return true
	}
	return m.VolRatio >= 1.5 && m.Ret5 >= 0.02
}

// intradayPos 返回现价在当日最高—最低区间的位置 ∈[0,1]；区间无效时返回 0.5（中性）。
func intradayPos(q model.Stock) float64 {
	if q.Price <= 0 || q.High <= q.Low {
		return 0.5
	}
	return clamp((q.Price-q.Low)/(q.High-q.Low), 0, 1)
}

// intradayVWAP 用当日成交额/成交量估算分时均价，自动兼容 volume 为股或手两种口径。
func intradayVWAP(q model.Stock) float64 {
	if q.Volume <= 0 || q.Amount <= 0 || q.Price <= 0 {
		return 0
	}
	lo, hi := q.Price*0.7, q.Price*1.3
	if q.Low > 0 && q.Low*0.95 < lo {
		lo = q.Low * 0.95
	}
	if q.High > 0 && q.High*1.05 > hi {
		hi = q.High * 1.05
	}
	if avg := q.Amount / float64(q.Volume); avg >= lo && avg <= hi {
		return avg
	}
	if avg := q.Amount / (float64(q.Volume) * 100); avg >= lo && avg <= hi {
		return avg
	}
	return 0
}

// upsideRoom 估算上方获利空间：20日高点在上方 2% 以上时取该压力位距离，
// 否则视为突破/创新高形态，以 8% 或 2.8×ATR 的测量空间估计（不虚构具体压力价）。
func upsideRoom(m Metrics, price, atr float64) float64 {
	if price <= 0 {
		return 0
	}
	if m.High20 > price*1.02 {
		return m.High20 - price
	}
	return math.Max(price*0.08, 2.8*atr)
}

// adjustScoreForTiming 把择价/择时因素折进候选评分：不追日内高位、不追分时均价高溢价，偏好盈亏比高的低吸位。
func adjustScoreForTiming(score float64, q model.Stock, dayPos, vwap, odds float64) float64 {
	// 冲高回落长上影：现价明显低于当日高点且上影占振幅比例高，说明抛压重，降低追价评分。
	if q.High > q.Low && q.Price > 0 {
		upper := (q.High - q.Price) / (q.High - q.Low)
		if upper > 0.45 {
			score -= math.Min(5, (upper-0.45)*12)
		}
	}
	if dayPos > 0.85 {
		score -= (dayPos - 0.85) * 40
	}
	if dayPos < 0.35 {
		score += 2
	}
	if vwap > 0 && q.Price > vwap*1.02 {
		score -= math.Min(6, (q.Price/vwap-1-0.02)*150)
	}
	if odds > 0 {
		if odds < 1.2 {
			score -= (1.2 - odds) * 10
		} else if odds >= 1.8 {
			score += math.Min(3, (odds-1.8)*3)
		}
	}
	return clamp(score, 0, 100)
}

// entryZone 计算动态低吸买区：按 ATR% 决定回踩深度（低波动 0.20A、常规 0.35A、高波动 0.50A），
// 分时走强（日内位>0.65 且站上均价）时回踩深度减半，弱势/低位时略加深；分时均价明显低于现价时下移，
// 但不低于「止损上方 0.5×ATR」与「现价 - 0.95×ATR」，避免固定 -0.85%～-3.3% 买区长期等不到成交。
func entryZone(c Candidate, stopDist, vwap, dayPos float64) (entry, low float64) {
	px, atr := c.Price, c.ATR
	if px <= 0 || atr <= 0 || stopDist <= 0 {
		return 0, 0
	}
	stop := px - stopDist
	atrPct := atr / px
	pull := 0.35
	switch {
	case atrPct < 0.02:
		pull = 0.20
	case atrPct > 0.045:
		pull = 0.50
	}
	if dayPos > 0.65 && (vwap <= 0 || px > vwap) {
		pull *= 0.5 // 强势分时：买区上移，避免只挂深回踩
	} else if dayPos > 0 && dayPos < 0.25 {
		pull *= 1.1 // 弱势分时：等待更深回踩
	}
	entry = px - pull*atr
	if vwap > 0 && vwap < px-0.08*atr {
		if v := vwap - 0.12*atr; v < entry {
			entry = v
		}
	}
	floor := math.Max(stop+0.5*atr, px-0.95*atr)
	if entry < floor {
		entry = floor
	}
	if capPrice := px - 0.08*atr; entry > capPrice {
		entry = capPrice
	}
	if entry <= stop || entry <= 0 {
		return 0, 0
	}
	entry = math.Round(entry*100) / 100
	low = math.Round(math.Max(stop+0.3*atr, entry-0.35*atr)*100) / 100
	if low >= entry {
		low = math.Round((entry-0.01)*100) / 100
	}
	return entry, low
}

// strongTrendMetrics 判断强势趋势结构：均线多头排列、20 日相对强势、量能配合且未过度偏离 MA10。
// 用于 BearDip 不再一刀切排除强势股，以及 Swing 形态的强势趋势通道。
func strongTrendMetrics(m Metrics) bool {
	if m.MA5 <= 0 || m.MA10 <= 0 || m.MA20 <= 0 || m.MA60 <= 0 || m.ATR <= 0 {
		return false
	}
	if m.ATRPct < 0.008 || m.ATRPct > 0.12 {
		return false
	}
	if m.RSI < 50 || m.RSI > 86 || m.Ret20 < 0.05 || m.Ret20 > 1.20 {
		return false
	}
	if m.Price <= m.MA20 || m.Price > m.MA10+3.0*m.ATR {
		return false
	}
	return m.MA5 > m.MA10 && m.MA10 > m.MA20 && m.MA20 > m.MA60 && m.Slope20 > 0 && m.VolRatio >= 0.8
}

// bearDipEligible 空头状态下的候选资格：保留受控超跌低吸，同时放行强势趋势股。
// 强趋势股由风险预算 ×0.65、单票权重 ×0.75、EV2/评分与执行层约束控制追高风险，不再被 RSI≤40 误杀。
func bearDipEligible(m Metrics, q model.Stock, dayPos, vwap float64) bool {
	if strongTrendMetrics(m) && dayPos >= 0.15 && dayPos <= 0.96 && (vwap <= 0 || q.Price >= vwap*0.98) {
		return true
	}
	if m.MA20 <= 0 || m.ATR <= 0 || vwap <= 0 {
		return false
	}
	if m.RSI > 40 || m.Ret5 < -0.15 || q.Price < vwap*0.97 {
		return false
	}
	if dayPos > 0.88 || dayPos < 0.12 {
		return false // 不追日内高位，也不接仍在加速下坠的低位
	}
	score := 0
	if m.RSI <= 35 {
		score++
	}
	if m.Price <= m.MA20-1.0*m.ATR {
		score++
	}
	if m.VolRatio <= 1.15 {
		score++
	}
	if q.Price >= vwap*0.98 {
		score++
	}
	if dayPos >= 0.20 && dayPos <= 0.85 {
		score++
	}
	if m.Ret5 >= -0.12 {
		score++
	}
	return score >= 4
}

// kindEligible 按策略族执行硬过滤：同一套数据，不同族看不同的“入场前提”。
func kindEligible(kind string, m Metrics, q model.Stock, cfg Config) bool {
	switch kind {
	case KindBreakout:
		if m.High20 <= 0 || m.Price < m.High20*0.99 || m.VolRatio < 1.2 {
			return false
		}
		if m.MA20 <= m.MA60 || m.Ret20 > cfg.MaxRet20*1.3 || m.RSI > 90 {
			return false
		}
		return true
	case KindReversion:
		if m.Price >= m.MA20 || m.Price < m.MA60*0.96 {
			return false
		}
		if m.RSI > 45 || m.RSI < 20 || m.Ret5 > -0.01 || m.Ret20 < -0.28 {
			return false
		}
		return true
	case KindDividend:
		if m.ATRPct > 0.038 || m.MA60 <= 0 || m.Price < m.MA60*0.93 {
			return false
		}
		if math.Abs(m.Ret20) > 0.18 || m.RSI > 82 {
			return false
		}
		return true
	case KindEvent:
		if m.VolRatio < 1.6 || m.Ret5 < 0.015 || m.Price < m.MA20*0.98 {
			return false
		}
		if m.RSI > 85 || m.Ret20 > cfg.MaxRet20*1.5 {
			return false
		}
		return true
	case KindSwing:
		if m.MA20 <= 0 || m.MA60 <= 0 || m.ATRPct < 0.008 || m.ATRPct > cfg.MaxATRPct*1.1 {
			return false
		}
		// 强势趋势通道：均线多头 + 相对强势，放宽 20 日涨幅与 MA10 偏离的旧上限（仍拒绝 RSI>86/偏离>3ATR 的过热脉冲）。
		if cfg.Experiment.SwingV2Variant == 0 && strongTrendMetrics(m) {
			return true
		}
		if m.RSI > 84 || m.Ret20 > cfg.MaxRet20 {
			return false
		}
		if m.Price > m.MA10+2.2*m.ATR {
			return false // 短线也不追远离均线的脉冲
		}
		trendOK := m.MA20 > m.MA60*0.95 && m.Slope20 > -0.01
		momentumOK := m.VolRatio >= 0.9 && m.Ret5 > -0.04 && m.Price > m.MA20*0.95
		pullbackOK := m.Price >= m.MA20*0.95 && m.Price <= m.MA10+1.5*m.ATR && m.RSI >= 28 && m.RSI <= 72
		rangeOK := m.High20 > 0 && m.Price >= m.High20*0.98 && m.VolRatio >= 0.9
		oversoldOK := m.RSI <= 36 && m.Price >= m.MA60*0.97 && m.Ret5 < 0.01
		// H1-2026-001 预注册变体（SwingV2Variant 零值=基线，逐字节保持原逻辑）。
		switch cfg.Experiment.SwingV2Variant {
		case 1: // V1 突破确认收紧
			rangeOK = m.High20 > 0 && m.Price >= m.High20*1.00 && m.VolRatio >= 1.10
		case 2: // V2 动量确认收紧
			momentumOK = m.VolRatio >= 1.10 && m.Ret5 > 0 && m.Price > m.MA20
		case 3: // V3 回踩确认收紧
			pullbackOK = m.Price >= m.MA20*1.00 && m.Price <= m.MA10+1.0*m.ATR && m.RSI >= 35 && m.RSI <= 68
		case 4: // V4 连续分位形态门：F = 0.6*pos20 + 0.4*volRank250 >= 0.80（保留 trendOK）
			pos20 := 0.0
			if m.High20 > m.Low20 {
				pos20 = clamp((m.Price-m.Low20)/(m.High20-m.Low20), 0, 1)
			}
			f := 0.6*pos20 + 0.4*m.VolRank250
			thr := 0.80
			if cfg.Experiment.SwingV2FThreshold > 0 {
				thr = cfg.Experiment.SwingV2FThreshold
			}
			return trendOK && f >= thr
		}
		return trendOK && (momentumOK || pullbackOK || rangeOK || oversoldOK)
	default: // trend
		if m.Price < m.MA20 || m.MA20 < m.MA60 || m.Slope20 <= 0 {
			return false
		}
		if m.Ret20 > cfg.MaxRet20 || m.RSI > 88 {
			return false
		}
		if m.Price > m.MA10+2.5*m.ATR {
			return false // 过度偏离短期均线，不追高
		}
		return true
	}
}

// scoreByKind 按策略族给出评分与可解释标签。
func scoreByKind(kind string, m Metrics, q model.Stock, idxRet20 float64) (float64, string, string) {
	trendRaw := 0.0
	if m.Price > m.MA20 {
		trendRaw += 10
	}
	if m.MA20 > m.MA60 {
		trendRaw += 10
	}
	if m.Slope20 > 0 {
		trendRaw += 10
	}
	trend := trendRaw / 30 * 100
	mom := clamp(50+m.Ret20*120, 0, 100)
	mom5 := clamp(50+m.Ret5*260, 0, 100)
	rs := clamp(50+(m.Ret20-idxRet20)*180, 0, 100)
	vol := clamp(50+(m.VolRatio-1)*40, 0, 100)
	liq := 0.0
	if q.Amount > 0 {
		liq = clamp(35+18*math.Log10(q.Amount/5e7), 0, 100)
	}
	reason := fmt.Sprintf("20日%+.1f%% 量比%.2f RSI%.0f 波动%.1f%%", m.Ret20*100, m.VolRatio, m.RSI, m.ATRPct*100)

	switch kind {
	case KindBreakout:
		setupScore := 70.0
		if m.VolRatio >= 1.8 {
			setupScore = 96
		}
		score := trend*0.24 + mom*0.20 + rs*0.12 + vol*0.14 + liq*0.08 + setupScore*0.22
		return clamp(score-2, 0, 100), "放量突破", reason
	case KindReversion:
		// 超跌越深、越靠近长期均线，均值回归空间越大；但保留下跌趋势惩罚。
		oversold := clamp((50-m.RSI)*2.2, 0, 100)
		room := 0.0
		if m.MA20 > 0 && m.Price > 0 {
			room = clamp((m.MA20-m.Price)/m.ATR*25, 0, 100)
		}
		stab := 55.0
		if m.VolRatio < 0.85 {
			stab = 75 // 缩量下跌，抛压衰减
		}
		penalty := 0.0
		if m.Ret20 < -0.18 {
			penalty = 12
		}
		score := 35*0.12 + oversold*0.34 + room*0.22 + stab*0.22 + 60*0.10 - penalty
		return clamp(score, 0, 100), "超跌反转", reason
	case KindDividend:
		lowVol := clamp((0.045-m.ATRPct)/0.03*100, 0, 100)
		stable := clamp(100-math.Abs(m.Ret20)*450, 0, 100)
		score := trend*0.26 + lowVol*0.34 + stable*0.20 + liq*0.14 + rs*0.06
		return clamp(score, 0, 100), "低波红利", reason
	case KindEvent:
		pulse := clamp(vol*0.6+mom*0.4, 0, 100)
		score := trend*0.16 + pulse*0.40 + rs*0.14 + liq*0.10 + 70*0.20
		return clamp(score, 0, 100), "量价异动", reason
	case KindSwing:
		setup := "趋势启动"
		setupScore := 68.0
		if m.High20 > 0 && m.Price >= m.High20*0.99 && m.VolRatio >= 1.2 {
			setup, setupScore = "放量突破", 95
		} else if m.RSI <= 36 {
			setup, setupScore = "超跌反弹", 92
		} else if m.VolRatio >= 1.5 && m.Ret5 >= 0.02 {
			setup, setupScore = "量价脉冲", 90
		} else if m.MA10 > 0 && math.Abs(m.Price-m.MA10) <= 0.8*m.ATR && m.RSI >= 38 && m.RSI <= 68 {
			setup, setupScore = "强势回踩", 86
		} else if m.High20 > 0 && m.Price >= m.High20*0.98 {
			setup, setupScore = "平台突破", 82
		}
		penalty := 0.0
		// 强势趋势股的高 RSI/高 20 日涨幅是超额收益来源，不再重罚；
		// 只在极端过热（RSI>84、20 日翻倍、5 日急涨、ATR>9%）时温和扣分，风险交由止损距离与风险预算控制。
		if m.RSI > 84 {
			penalty += 5
		}
		if m.Ret20 > 0.70 {
			penalty += math.Min(10, (m.Ret20-0.70)*100)
		}
		if m.Ret5 > 0.18 {
			penalty += 6
		}
		if m.ATRPct > 0.09 {
			penalty += (m.ATRPct - 0.09) * 250
		}
		score := trend*0.18 + mom5*0.25 + rs*0.15 + vol*0.17 + liq*0.08 + setupScore*0.17 - penalty
		return clamp(score, 0, 100), setup, reason
	default:
		setup := "趋势跟随"
		setupScore := 55.0
		if m.High20 > 0 && m.Price >= m.High20*0.99 && m.VolRatio >= 1.2 {
			setup = "放量突破"
			setupScore = 95
		} else if m.MA20 > 0 && math.Abs(m.Price-m.MA20) <= 0.9*m.ATR && m.RSI >= 40 && m.RSI <= 68 {
			setup = "均线回踩"
			setupScore = 85
		}
		penalty := 0.0
		if m.ATRPct > 0.055 {
			penalty += (m.ATRPct - 0.055) * 400
		}
		if m.RSI > 78 {
			penalty += 8
		}
		if m.Ret5 > 0.12 {
			penalty += 8
		}
		score := trend*0.30 + mom*0.20 + rs*0.15 + vol*0.08 + liq*0.07 + setupScore*0.20 - penalty
		return clamp(score, 0, 100), setup, reason
	}
}

// portfolioHeat 用持仓的 ATR 止损距离计算组合在险（占权益比例）。
// 与入场评分、持仓退出使用同一 effectiveBars basis，避免主源未完成 bar 或备源昨日 bar 口径不一致。
func portfolioHeat(positions []model.Position, quotes map[string]model.Stock, bars map[string][]model.Bar, cfg Config, now time.Time) float64 {
	heat := 0.0
	for _, pos := range positions {
		q, ok := quotes[pos.Code]
		if !ok || q.Price <= 0 {
			continue
		}
		m := Compute(effectiveBars(bars[pos.Code], q, now))
		stopDist := stopDistance(q.Price, m.ATR, cfg)
		heat += float64(pos.Shares) * stopDist
	}
	return heat
}

func sizePosition(q model.Stock, atr, equity, cash float64, cfg Config, riskPct float64) int {
	if q.Price <= 0 || equity <= 0 {
		return 0
	}
	stopDist := stopDistance(q.Price, atr, cfg)
	byRisk := equity * riskPct / stopDist
	byWeight := equity * cfg.MaxSingleWeight / q.Price
	byCash := (cash - equity*cfg.MinCashPct) / q.Price
	byLiq := math.Inf(1)
	if q.Amount > 0 {
		liqPct := cfg.MaxLiquidityPct
		if liqPct <= 0 || liqPct > 0.05 {
			liqPct = 0.01
		}
		byLiq = q.Amount * liqPct / q.Price
	}
	n := math.Min(math.Min(byRisk, byWeight), math.Min(byCash, byLiq))
	return int(n/100) * 100
}

func breadth(quotes map[string]model.Stock) float64 {
	n, up := 0, 0
	for _, q := range quotes {
		if q.Price <= 0 || q.PrevClose <= 0 {
			continue
		}
		n++
		if q.Price > q.PrevClose {
			up++
		}
	}
	if n == 0 {
		return 0.5
	}
	return float64(up) / float64(n)
}

// Breadth 导出市场宽度，供循环层与 UI 复用同一口径。
func Breadth(quotes map[string]model.Stock) float64 { return breadth(quotes) }

func equity(acct *model.Account, quotes map[string]model.Stock) float64 {
	if acct == nil {
		return 0
	}
	total := acct.Cash
	for _, pos := range acct.Positions {
		if q, ok := quotes[pos.Code]; ok && q.Price > 0 {
			total += float64(pos.Shares) * q.Price
		} else {
			total += float64(pos.Shares) * pos.AvgCost
		}
	}
	return total
}

func positionShares(acct *model.Account, code string) int {
	for _, pos := range acct.Positions {
		if pos.Code == code {
			return pos.Shares
		}
	}
	return 0
}

func daysHeld(buyDate string, now time.Time) int {
	if buyDate == "" {
		return 0
	}
	t, err := time.ParseInLocation("2006-01-02", buyDate, time.Local)
	if err != nil {
		return 0
	}
	return int(now.Sub(t).Hours() / 24)
}

func sma(bars []model.Bar, n int) float64 {
	if len(bars) == 0 {
		return 0
	}
	if n > len(bars) {
		n = len(bars)
	}
	sum := 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		sum += bars[i].Close
	}
	return sum / float64(n)
}

func atr(bars []model.Bar, n int) float64 {
	if len(bars) < 2 {
		return 0
	}
	if n > len(bars)-1 {
		n = len(bars) - 1
	}
	sum := 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		tr := bars[i].High - bars[i].Low
		if bars[i-1].Close > 0 {
			tr = math.Max(tr, math.Abs(bars[i].High-bars[i-1].Close))
			tr = math.Max(tr, math.Abs(bars[i].Low-bars[i-1].Close))
		}
		sum += tr
	}
	return sum / float64(n)
}

func rsi(bars []model.Bar, n int) float64 {
	if len(bars) < n+1 {
		return 50
	}
	gain, loss := 0.0, 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		ch := bars[i].Close - bars[i-1].Close
		if ch > 0 {
			gain += ch
		} else {
			loss -= ch
		}
	}
	if loss == 0 {
		return 100
	}
	return 100 - 100/(1+gain/loss)
}

func volumeRatio(bars []model.Bar, short, long int) float64 {
	if len(bars) < short+long {
		return 1
	}
	s, l := 0.0, 0.0
	for i := len(bars) - short; i < len(bars); i++ {
		s += float64(bars[i].Volume)
	}
	for i := len(bars) - short - long; i < len(bars)-short; i++ {
		l += float64(bars[i].Volume)
	}
	if l == 0 {
		return 1
	}
	return (s / float64(short)) / (l / float64(long))
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Decisions 把计划转成统一决策；卖出在前，买入在后。
func (p *Plan) Decisions() []model.Decision {
	if p == nil {
		return nil
	}
	var out []model.Decision
	for _, a := range p.Actions {
		if a.Side != "sell" {
			continue
		}
		out = append(out, model.Decision{
			Code: a.Code, Name: a.Name, Action: "sell", Shares: a.Shares, Price: a.Price,
			Reason: a.Reason, Signals: []string{"策略", a.Kind}, Score: 100, TraceID: p.TraceID,
			Stop: a.Stop, Target: a.Target, CostBasis: a.Cost, ATR: a.ATR,
		})
	}
	for _, a := range p.Actions {
		if a.Side != "buy" {
			continue
		}
		sigs := []string{"策略", a.Kind}
		if a.Line != "" {
			sigs = append(sigs, a.Line)
		}
		out = append(out, model.Decision{
			Code: a.Code, Name: a.Name, Action: "buy", Shares: a.Shares, Price: a.Price,
			OrderType: a.OrderType, LimitPrice: a.LimitPrice,
			Reason: a.Reason, Signals: sigs, Score: a.Score, TraceID: p.TraceID,
			Risk: fmt.Sprintf("止损%.2f", a.Stop), Invalidation: fmt.Sprintf("跌破%.2f", a.Stop),
			Stop: a.Stop, Target: a.Target, EntryLow: a.EntryLow, EntryHigh: a.EntryHigh, ATR: a.ATR,
			Odds: a.Odds, DayPos: a.DayPos, VWAP: a.VWAP,
			EntryStyle: a.EntryStyle, EV2: a.EV2, RR2: a.RR2, HorizonDays: a.Horizon,
		})
	}
	return out
}

// Brief 生成给 LLM 的紧凑策略摘要。
func (p *Plan) Brief() string {
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "市场状态=%s 总资产=%.0f 已持仓=%.0f 目标仓位上限=%.0f%%\n", p.Regime, p.Equity, p.Invested, p.Exposure*100)
	if len(p.Holdings) > 0 {
		b.WriteString("持仓策略：\n")
		for _, h := range p.Holdings {
			if p.Params.EnableT1Rotation {
				fmt.Fprintf(&b, "- %s %s %d股 成本%.2f 现价%.2f %+.1fR 止损%.2f 目标%.2f 持有%d日 %s HoldScore%.0f 剩余2日空间%.1f%% 2日EV%.2f%%\n",
					h.Code, h.Name, h.Shares, h.Cost, h.Price, h.ProfitR, h.Stop, h.Target, h.DaysHeld, h.State,
					h.HoldScore, h.RemainingUpsidePct, h.HoldEV2*100)
				continue
			}
			fmt.Fprintf(&b, "- %s %s %d股 成本%.2f 现价%.2f %+.1fR 止损%.2f 目标%.2f 持有%d日 %s\n",
				h.Code, h.Name, h.Shares, h.Cost, h.Price, h.ProfitR, h.Stop, h.Target, h.DaysHeld, h.State)
		}
	}
	n := len(p.Candidates)
	if n > BriefCandidateLimit {
		n = BriefCandidateLimit
	}
	if n > 0 {
		b.WriteString("量化候选（按评分排序，股数已按风险预算算好）：\n")
		for i := 0; i < n; i++ {
			c := p.Candidates[i]
			if p.Params.EnableT1Rotation {
				fmt.Fprintf(&b, "- %s %s 评分%.0f %s 价%.2f 止损%.2f 目标%.2f 建议%d股 板块%s 2日空间%.1f%% 2日EV%.2f%% 盈亏比%.2f 胜率%.0f%% 买法%s 买区%.2f-%.2f 20日%+.1f%%\n",
					c.Code, c.Name, c.Score, c.Setup, c.Price, c.Stop, c.Target, c.Shares, c.Sector,
					c.Upside2Pct, c.EV2*100, c.RR2, c.Prob2, c.EntryStyle, c.EntryLow, c.Entry, c.Ret20)
				continue
			}
			fmt.Fprintf(&b, "- %s %s 评分%.0f %s 价%.2f 止损%.2f 目标%.2f 建议%d股 板块%s 20日%+.1f%% RSI%.0f 日内位%.0f%% 空间%.1f%% 盈亏比%.2f 买区%.2f-%.2f\n",
				c.Code, c.Name, c.Score, c.Setup, c.Price, c.Stop, c.Target, c.Shares, c.Sector, c.Ret20, c.RSI,
				c.DayPos, c.RoomPct, c.Odds, c.EntryLow, c.Entry)
		}
	}
	if len(p.Notes) > 0 {
		b.WriteString("约束：\n")
		for _, x := range p.Notes {
			b.WriteString("- " + x + "\n")
		}
	}
	return b.String()
}

// WatchBrief 输出未进入量化动作的观察候选，仅用于交易时段 AI 自主提案的小仓试探复核。
// 最多列 WatchCandidateLimit 只；股数、止损与限价由系统按卫星仓规则重算，不采用模型输出。
func (p *Plan) WatchBrief() string {
	if p == nil {
		return ""
	}
	pool := p.WatchCandidates
	if len(pool) == 0 {
		pool = p.Candidates
	}
	if len(pool) == 0 {
		return ""
	}
	acted := map[string]bool{}
	for _, a := range p.Actions {
		acted[strings.ToLower(strings.TrimSpace(a.Code))] = true
	}
	var b strings.Builder
	n := 0
	for _, c := range pool {
		if acted[strings.ToLower(strings.TrimSpace(c.Code))] || c.Price <= 0 {
			continue
		}
		if n == 0 {
			b.WriteString("【观察候选｜未达量化买入门槛，仅限 AI 自主提案小仓试探，最多 1 只，系统按卫星仓单只上限重算股数】\n")
		}
		n++
		if p.Params.EnableT1Rotation {
			fmt.Fprintf(&b, "- %s %s 评分%.0f %s 价%.2f 止损%.2f 目标%.2f 2日空间%.1f%% 2日EV%.2f%% 盈亏比%.2f 胜率%.0f%% 买法%s 买区%.2f-%.2f 日内位%.0f%% 20日%+.1f%%\n",
				c.Code, c.Name, c.Score, c.Setup, c.Price, c.Stop, c.Target,
				c.Upside2Pct, c.EV2*100, c.RR2, c.Prob2, c.EntryStyle, c.EntryLow, c.Entry, c.DayPos, c.Ret20)
		} else {
			fmt.Fprintf(&b, "- %s %s 评分%.0f %s 价%.2f 止损%.2f 目标%.2f 20日%+.1f%% 日内位%.0f%% 盈亏比%.2f 买区%.2f-%.2f\n",
				c.Code, c.Name, c.Score, c.Setup, c.Price, c.Stop, c.Target, c.Ret20, c.DayPos, c.Odds, c.EntryLow, c.Entry)
		}
		if n >= WatchCandidateLimit {
			break
		}
	}
	return b.String()
}

// Summary 生成适合“AI 建议摘要”展示的 10+ 条要点（分号分隔）。
func (p *Plan) Summary() string {
	if p == nil {
		return ""
	}
	var parts []string
	parts = append(parts, fmt.Sprintf("市场状态 %s，总仓位上限 %.0f%%", p.Regime, p.Exposure*100))
	investedPct := 0.0
	if p.Equity > 0 {
		investedPct = p.Invested / p.Equity * 100
	}
	parts = append(parts, fmt.Sprintf("当前持仓 %d 只，已投入 %.0f%%，总资产 %.0f 元", len(p.Holdings), investedPct, p.Equity))
	if len(p.Actions) > 0 {
		var exits, buys int
		var reasons []string
		for _, a := range p.Actions {
			if a.Side == "sell" {
				exits++
				if len(reasons) < 3 {
					reasons = append(reasons, fmt.Sprintf("%s %s", a.Name, a.Kind))
				}
			} else {
				buys++
			}
		}
		parts = append(parts, fmt.Sprintf("本轮策略动作：退出 %d 笔、新开仓 %d 笔", exits, buys))
		if len(reasons) > 0 {
			parts = append(parts, "退出原因："+strings.Join(reasons, "、"))
		}
	} else {
		parts = append(parts, "本轮无强制退出，继续按止损/止盈阶梯管理")
	}
	for i, h := range p.Holdings {
		if i >= 3 {
			break
		}
		parts = append(parts, fmt.Sprintf("持仓 %s %+.1fR，止损 %.2f，目标 %.2f，%s", h.Name, h.ProfitR, h.Stop, h.Target, h.State))
	}
	for i, c := range p.Candidates {
		if i >= 3 {
			break
		}
		if p.Params.EnableT1Rotation {
			parts = append(parts, fmt.Sprintf("候选 %s 2日EV %.2f%% 空间 %.1f%% 盈亏比 %.2f，%s，建议 %d 股", c.Name, c.EV2*100, c.Upside2Pct, c.RR2, c.Setup, c.Shares))
			continue
		}
		parts = append(parts, fmt.Sprintf("候选 %s 评分 %.0f，%s，建议 %d 股", c.Name, c.Score, c.Setup, c.Shares))
	}
	if p.Params.EnableT1Rotation {
		parts = append(parts, fmt.Sprintf("T+1日频轮动：视野%d个交易日，2日期望收益≥%.1f%%、盈亏比≥%.1f；T+1可卖、T+2不达预期即换股，仅强势保留仓可延长持有，满仓时按机会成本换股",
			p.Params.HorizonDays, p.Params.MinEV2Pct*100, p.Params.MinRR2))
	}
	parts = append(parts,
		fmt.Sprintf("单笔风险预算 %.1f%% 权益，止损距离 %.1f 倍 ATR", p.Params.RiskPerTradePct*100, p.Params.ATRStopMult),
		fmt.Sprintf("单票上限 %.0f%%，单行业上限 %.0f%% 且最多 %d 只", p.Params.MaxSingleWeight*100, p.Params.MaxSectorWeight*100, p.Params.MaxSectorCount),
		fmt.Sprintf("最多持仓 %d 只，现金至少保留 %.0f%%", p.Params.MaxPositions, p.Params.MinCashPct*100),
		fmt.Sprintf("止盈纪律：%.1fR 卖出 %.0f%%、%.1fR 再卖 %.0f%%、%.1fR 全部兑现剩余仓位；盈利达 %.1fR 后止损上移至保本，达 %.1fR 后按最高价回撤 %.1f 倍 ATR 移动止损",
			p.Params.FirstTakeR, p.Params.FirstTakePct*100, p.Params.SecondTakeR, p.Params.SecondTakePct*100, p.Params.RunWinnerR, p.Params.BreakevenR, p.Params.TrailActivateR, p.Params.ATRTrailMult),
		fmt.Sprintf("时间止损：持有满 %d 个自然日（非交易日）且浮盈<0.5R；趋势破位：现价与 MA20 均跌破 MA60 且 R<0.2；持仓不足 200 股不分段（%.1fR/%.1fR 不减仓，%.1fR 一次清仓）",
			p.Params.TimeStopDays, p.Params.FirstTakeR, p.Params.SecondTakeR, p.Params.RunWinnerR),
		fmt.Sprintf("盘中每 %d 秒独立检查止损，不等待下一轮模型决策", p.Params.FastExitSeconds),
	)
	for len(parts) < 10 {
		parts = append(parts, "执行顺序：先卖后买，所有订单仍须通过风控闸门")
	}
	return strings.Join(parts, "；")
}
