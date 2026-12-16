package strategy

// PassthroughPluginID 是回测/评估专用的隐藏插件 ID：当调用方已经按线上顺序计算好最终
// strategy.Config 时，用它作为 PortfolioConfig.StrategyID，使回测器的插件 Apply 不再改写参数。
// 该插件不进入 builtinPlugins，因此不会出现在 ListPlugins/PluginExists 或用户端策略列表中。
const PassthroughPluginID = "__passthrough_v1__"

type passthroughPlugin struct{}

func (passthroughPlugin) ID() string   { return PassthroughPluginID }
func (passthroughPlugin) Name() string { return "预计算参数直通（内部）" }
func (passthroughPlugin) Description() string {
	return "内部回测专用：直接使用调用方传入的最终策略参数，不应用任何插件预设。"
}

// Apply 原样返回参数，确保回测器不会二次改写已经计算好的风险画像。
func (passthroughPlugin) Apply(base Config) Config { return base }
