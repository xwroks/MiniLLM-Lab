package strategy

import (
	"sort"
	"strings"

	"aiguling/pkg/model"
)

// DefaultPluginID 是未配置策略时使用的默认策略：短线波段。
const DefaultPluginID = "swing_v1"

// Plugin 是策略插件的最小接口：只负责把基础参数调整为该策略的参数。
// 具体的候选、风控、下单仍由 Analyze 与统一订单网关完成，插件不能绕过风控。
type Plugin interface {
	ID() string
	Name() string
	Description() string
	Apply(base Config) Config
}

// PluginInfo 是给前端/管理端展示的策略元数据。
type PluginInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type trendPlugin struct{}

func (trendPlugin) ID() string   { return "trend_v1" }
func (trendPlugin) Name() string { return "趋势跟随" }
func (trendPlugin) Description() string {
	return "默认策略：趋势、动量、行业分散与 ATR 风控。"
}
func (trendPlugin) Apply(base Config) Config {
	base.Kind = KindTrend
	return base
}

// breakoutPlugin 突破策略：只在放量创 20 日新高时入场，用更宽的止损换取趋势空间。
type breakoutPlugin struct{}

func (breakoutPlugin) ID() string   { return "breakout_v1" }
func (breakoutPlugin) Name() string { return "放量突破" }
func (breakoutPlugin) Description() string {
	return "只买放量创20日新高的标的，止损更宽、目标更远，适合强势行情。"
}
func (breakoutPlugin) Apply(base Config) Config {
	base.Kind = KindBreakout
	base.MinScore += 3
	base.ATRStopMult = 2.6
	base.ATRTrailMult = 3.6
	base.TakeProfitR = 3.2
	base.TimeStopDays = 45
	base.MaxSectorCount = minInt(base.MaxSectorCount, 2)
	return base
}

// reversionPlugin 超跌反转：在长期趋势未破的前提下买短期超卖，目标一回到均线就分批兑现。
type reversionPlugin struct{}

func (reversionPlugin) ID() string   { return "reversion_v1" }
func (reversionPlugin) Name() string { return "超跌反转" }
func (reversionPlugin) Description() string {
	return "买上升趋势中的短期超卖，快进快出，适合震荡市。"
}
func (reversionPlugin) Apply(base Config) Config {
	base.Kind = KindReversion
	base.ATRStopMult = 1.8
	base.ATRTrailMult = 2.2
	base.TakeProfitR = 1.6
	base.TimeStopDays = 20
	base.PartialTakePct = 0.6
	base.RiskPerTradePct *= 0.8
	base.MinScore -= 2
	base.MaxSectorCount = minInt(base.MaxSectorCount, 2)
	return base
}

// dividendPlugin 低波红利：慢策略，靠低波动与稳定趋势取胜，换手最低。
type dividendPlugin struct{}

func (dividendPlugin) ID() string   { return "dividend_v1" }
func (dividendPlugin) Name() string { return "低波红利" }
func (dividendPlugin) Description() string {
	return "挑低波动、趋势稳定的标的，长持有、低频交易，适合弱市与防守。"
}
func (dividendPlugin) Apply(base Config) Config {
	base.Kind = KindDividend
	base.ATRStopMult = 2.8
	base.ATRTrailMult = 3.8
	base.TakeProfitR = 2.0
	base.TimeStopDays = 90
	base.PartialTakePct = 0.4
	base.RiskPerTradePct *= 0.7
	base.MaxPositions = minInt(base.MaxPositions, 8)
	base.MaxSectorCount = minInt(base.MaxSectorCount, 3)
	return base
}

// eventPlugin 事件脉冲：用量价异动代理事件冲击（无新闻 NLP 依赖），持有周期最短。
type eventPlugin struct{}

func (eventPlugin) ID() string   { return "event_v1" }
func (eventPlugin) Name() string { return "事件脉冲" }
func (eventPlugin) Description() string {
	return "捕捉放量急涨的量价异动，短持有、严止损，适合题材活跃期。"
}
func (eventPlugin) Apply(base Config) Config {
	base.Kind = KindEvent
	base.ATRStopMult = 1.8
	base.ATRTrailMult = 2.4
	base.TakeProfitR = 2.2
	base.TimeStopDays = 10
	base.PartialTakePct = 0.5
	base.RiskPerTradePct *= 0.6
	base.MaxSingleWeight *= 0.75
	base.MaxSectorCount = minInt(base.MaxSectorCount, 2)
	return base
}

// swingPlugin 短线波段：趋势/动量/回踩三选一，1R 起分段兑现，10 日不涨就换股。
// 这是面向“短期获利为主、投机与投资并存”的默认进攻插件。
type swingPlugin struct{}

func (swingPlugin) ID() string   { return "swing_v1" }
func (swingPlugin) Name() string { return "短线波段" }
func (swingPlugin) Description() string {
	return "趋势启动、放量突破、强势回踩三路选股；1R/1.8R/2.8R 三段兑现，10日不涨即换股。"
}
func (swingPlugin) Apply(base Config) Config {
	base.Kind = KindSwing
	base.MaxPositions = 10
	base.MaxSingleWeight = 0.18
	base.MaxSectorWeight = 0.34
	base.MaxSectorCount = 3
	base.MinCashPct = 0.03
	base.RiskPerTradePct = 0.012
	base.MaxPortfolioHeat = 0.08
	base.ATRStopMult = 1.6
	base.ATRTrailMult = 1.8
	base.TakeProfitR = 2.8
	base.PartialTakePct = 0.4
	base.FirstTakeR = 1.0
	base.SecondTakeR = 1.8
	base.FirstTakePct = 0.3
	base.SecondTakePct = 0.3
	base.BreakevenR = 0.7
	base.TrailActivateR = 0.9
	base.RunWinnerR = 2.8
	base.TimeStopDays = 10
	base.FastExitSeconds = 20
	base.MinScore = 54
	base.MinAmount = 8e7
	base.MaxATRPct = 0.12
	base.MaxRet20 = 0.55
	// 择价与择时增强：只做有空间的低吸（盈亏比≥1.5）、不追日内最高位、过滤碎单、以买区限价挂单。
	base.MinOdds = 1.5
	base.MaxDayPos = 0.92
	base.MinTicket = 6000
	base.LimitEntry = true
	base.BearDip = true
	return base
}

// t1RotationPlugin 是 T+1 日频轮动策略：面向全 A 股，以未来 1–2 个交易日获利空间和期望收益为核心，
// 支持 T+1 快打、T+2 不涨即卖、强势保留与机会成本换股；风控、T+1、涨跌停仍由统一闸门约束。
type t1RotationPlugin struct{}

func (t1RotationPlugin) ID() string   { return "t1_rotation_v2" }
func (t1RotationPlugin) Name() string { return "T+1短线动量轮动" }
func (t1RotationPlugin) Description() string {
	return "以未来1–2个交易日获利为第一目标：全市场短线形态直选（强趋势/突破/回踩/超跌反转），核心-机动-卫星三层分档建仓，T+1快打、T+2不涨即卖、强势保留与机会成本换股。"
}
func (t1RotationPlugin) Apply(base Config) Config {
	base = swingPlugin{}.Apply(base)
	base.EnableT1Rotation = true
	base.MaxPositions = 8
	base.MaxSingleWeight = 0.18
	base.MaxSectorWeight = 0.34
	base.MaxSectorCount = 3
	base.MinCashPct = 0.08
	base.RiskPerTradePct = 0.012
	base.MaxPortfolioHeat = 0.10
	base.ATRStopMult = 1.15
	base.ATRTrailMult = 1.0
	base.TakeProfitR = 1.8
	base.PartialTakePct = 0.5
	base.FirstTakeR = 0.8
	base.FirstTakePct = 0.5
	base.SecondTakeR = 1.6
	base.SecondTakePct = 0.5
	base.BreakevenR = 0.4
	base.TrailActivateR = 0.6
	base.RunWinnerR = 2.0
	base.TimeStopDays = 3
	base.FastExitSeconds = 20
	base.MinScore = 55
	base.MinAmount = 5e7
	base.MaxATRPct = 0.12
	base.MaxRet20 = 0.55
	base.MinOdds = 1.1
	base.MaxDayPos = 0.97
	base.MinTicket = 5000 // 主仓最小单笔 5000 元：兼容空头单票上限（授权10%×0.75=7.5%），避免小于最小单笔导致核心/机动仓全被跳过
	base.CoreMinWeight = 0.12
	base.CoreMaxWeight = 0.15
	base.LimitEntry = true
	base.BearDip = true
	base.TacticalMaxPositions = 3
	base.TacticalMaxWeight = 0.25
	base.TacticalRiskScale = 0.7
	base.TacticalMinScore = 48
	base.TacticalMinEV2Pct = 0.0005
	base.TacticalMinRR2 = 1.2
	base.HorizonDays = 2
	// 校准模型 2 日预测收益上限 3%；原 4% 核心门槛与模型口径冲突，只会在概率被截断时触发。
	// 净 EV 分层：核心 0.5%、机动 0.05%、卫星 0.1%（均为扣 0.15% 成本后）；
	// 卫星仓不再接受负 EV，短期获利优先要求每一层都具备正的模型期望收益。
	base.MinEV2Pct = 0.005
	base.MinRR2 = 1.3
	base.TacticalTargetPct = 0.035
	base.SwingTargetPct = 0.08
	base.MinStopPct = 0.02
	base.T2FailPct = 0.01
	base.HoldMinScore = 68
	base.HoldMinUpsidePct = 2.5
	base.MaxHoldDays = 3
	base.ReserveSlots = 1
	base.RotationEVGap = 0.003
	base.EnableDailySatellite = true
	base.SatelliteMaxWeight = 0.05
	base.SatelliteMaxPositions = 2
	base.SatelliteMinEV2Pct = 0.001
	base.SatelliteMinScore = 45
	base.SatelliteMinRR2 = 1.5
	base.SatelliteMinTicket = 1000
	return base
}

// swingV2Plugin 是 H1-2026-001（W2）研究候选策略：基线参数同 swing_v1，
// 仅启用预注册主假设 V4（连续分位形态门 SwingV2Variant=4）。未过 G2 不上线、不参与自动路由。
type swingV2Plugin struct{}

func (swingV2Plugin) ID() string   { return "swing_v2" }
func (swingV2Plugin) Name() string { return "短线波段v2（研究候选）" }
func (swingV2Plugin) Description() string {
	return "H1 预注册候选：形态门改为连续分位 F=0.6·pos20+0.4·volRank250≥0.80；仅研究/影子使用，未过 G2 不上线。"
}
func (swingV2Plugin) Apply(base Config) Config {
	base = swingPlugin{}.Apply(base)
	base.Experiment.SwingV2Variant = 4
	return base
}

type defensivePlugin struct{}

func (defensivePlugin) ID() string   { return "defensive_v1" }
func (defensivePlugin) Name() string { return "防守低波" }
func (defensivePlugin) Description() string {
	return "提高入选分数、降低单票与单笔风险，适合弱市或影子观察。"
}
func (defensivePlugin) Apply(base Config) Config {
	base.Kind = KindTrend
	base.MinScore += 8
	base.MinCashPct += 0.10
	base.RiskPerTradePct *= 0.6
	base.MaxSingleWeight *= 0.6
	base.MaxPortfolioHeat = 0.04
	if base.MaxPositions > 2 {
		base.MaxPositions--
	}
	return base
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var builtinPlugins = map[string]Plugin{
	"swing_v1":       swingPlugin{},
	"swing_v2":       swingV2Plugin{},
	"t1_rotation_v2": t1RotationPlugin{},
	"trend_v1":       trendPlugin{},
	"defensive_v1":   defensivePlugin{},
	"breakout_v1":    breakoutPlugin{},
	"reversion_v1":   reversionPlugin{},
	"dividend_v1":    dividendPlugin{},
	"event_v1":       eventPlugin{},
}

// ResolvePlugin 解析策略 ID；空值、custom 或未知值回退默认策略。
func ResolvePlugin(id string) Plugin {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == PassthroughPluginID {
		return passthroughPlugin{}
	}
	if id == "" || id == "custom" {
		return builtinPlugins[DefaultPluginID]
	}
	if p, ok := builtinPlugins[id]; ok {
		return p
	}
	return builtinPlugins[DefaultPluginID]
}

// PluginExists 判断是否为已注册插件。
func PluginExists(id string) bool {
	_, ok := builtinPlugins[strings.ToLower(strings.TrimSpace(id))]
	return ok
}

// ListPlugins 返回稳定排序的插件列表。
func ListPlugins() []PluginInfo {
	out := make([]PluginInfo, 0, len(builtinPlugins))
	for _, p := range builtinPlugins {
		out = append(out, PluginInfo{ID: p.ID(), Name: p.Name(), Description: p.Description()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// RunPlugin 运行指定插件；返回实际使用的插件 ID。
func RunPlugin(id string, acct *model.Account, quotes map[string]model.Stock, bars map[string][]model.Bar,
	indexBars []model.Bar, sectors map[string]string, cfg Config) (*Plan, string) {
	p := ResolvePlugin(id)
	return Analyze(acct, quotes, bars, indexBars, sectors, p.Apply(cfg)), p.ID()
}
