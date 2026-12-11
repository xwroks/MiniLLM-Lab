package strategy

import (
	"sort"
	"strings"

	"aiguling/pkg/model"
)

// DefaultPluginID 是未配置策略时使用的默认策略。
const DefaultPluginID = "trend_v1"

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

func (trendPlugin) ID() string          { return DefaultPluginID }
func (trendPlugin) Name() string        { return "趋势跟随" }
func (trendPlugin) Description() string { return "默认策略：趋势、动量、行业分散与 ATR 风控。" }
func (trendPlugin) Apply(base Config) Config {
	return base
}

type defensivePlugin struct{}

func (defensivePlugin) ID() string          { return "defensive_v1" }
func (defensivePlugin) Name() string        { return "防守低波" }
func (defensivePlugin) Description() string { return "提高入选分数、降低单票与单笔风险，适合弱市或影子观察。" }
func (defensivePlugin) Apply(base Config) Config {
	base.MinScore += 8
	base.MinCashPct += 0.10
	base.RiskPerTradePct *= 0.6
	base.MaxSingleWeight *= 0.6
	if base.MaxPositions > 2 {
		base.MaxPositions--
	}
	return base
}

var builtinPlugins = map[string]Plugin{
	"trend_v1":     trendPlugin{},
	"defensive_v1": defensivePlugin{},
}

// ResolvePlugin 解析策略 ID；空值、custom 或未知值回退默认策略。
func ResolvePlugin(id string) Plugin {
	id = strings.ToLower(strings.TrimSpace(id))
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
