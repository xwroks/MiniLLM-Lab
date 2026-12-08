package marketboard

// RulesVersion 是市场数据口径版本；口径或阈值变化时必须同步升级。
const RulesVersion = "market-rules-2026.12"

// RuleItem 是一个可展示、可追溯的指标口径。
type RuleItem struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Scope   string `json:"scope"`
	Formula string `json:"formula"`
	Sample  string `json:"sample"`
	Note    string `json:"note,omitempty"`
}

// RefreshRule 是一类数据的获取与刷新规定。
type RefreshRule struct {
	Dataset  string `json:"dataset"`
	Primary  string `json:"primary"`
	Fallback string `json:"fallback"`
	Trading  string `json:"trading"`
	Closed   string `json:"closed"`
	TTL      string `json:"ttl"`
	Degrade  string `json:"degrade"`
}

// Rules 返回市场数据指标字典。
func Rules() []RuleItem {
	return []RuleItem{
		{Key: "breadth", Name: "涨跌家数", Scope: "全市场快照", Formula: "up/down/flat 分别计数", Sample: "排除停牌与现价≤0；ST 计入", Note: "新股首日不计入涨跌停统计"},
		{Key: "limit", Name: "涨停/跌停", Scope: "全市场快照", Formula: "pct ≥ limit_pct-0.05pp（涨停）；pct ≤ -limit_pct+0.05pp（跌停）", Sample: "排除停牌与新股首日；ST 按 5%", Note: "按主板 10%、创业板/科创板 20%、北交所 30%"},
		{Key: "seal_rate", Name: "封板率", Scope: "全市场快照", Formula: "limit_up / (limit_up + broken) × 100%", Sample: "排除停牌与新股首日", Note: "盘中滚动，收盘后固定"},
		{Key: "median_pct", Name: "中位涨幅", Scope: "全市场快照", Formula: "样本 pct 的中位数", Sample: "排除停牌", Note: "比均值抗极值"},
		{Key: "amount", Name: "两市成交额", Scope: "全市场快照", Formula: "Σ amount，单位元", Sample: "全市场快照", Note: "页面换算为亿元，保留 1 位"},
		{Key: "liquidity_ratio", Name: "量能比", Scope: "全市场快照", Formula: "当日成交额 / 上一交易日成交额 - 1", Sample: "上一交易日取 market_daily", Note: "无上一交易日显示 --"},
		{Key: "temperature", Name: "市场温度", Scope: "全市场 + 6 指数", Formula: "宽度 35% + 涨停 25% + 指数 20% + 量能 20%，分位归一", Sample: "全市场快照与指数", Note: "固定权重，版本化后历史可复盘"},
		{Key: "completeness", Name: "快照完整率", Scope: "全市场快照", Formula: "universe / expected × 100%", Sample: "expected 取源站本次报告总量", Note: "低于 98% 标记 degraded"},
		{Key: "freshness", Name: "快照新鲜度", Scope: "全市场快照", Formula: "now - as_of 秒", Sample: "盘中 SLA 180 秒", Note: "超过 SLA 不显示实时"},
		{Key: "pool_coverage", Name: "核心池日线覆盖", Scope: "核心股票池", Formula: "有最新交易日 bar 的只数 / 池大小", Sample: "按交易日历计算", Note: "不使用自然日"},
		{Key: "pool_stale", Name: "核心池日线陈旧", Scope: "核心股票池", Formula: "最新交易日 - 该股最新 bar 日期 > 1 个交易日", Sample: "按交易日计算", Note: "长假不误判"},
	}
}

// RefreshMatrix 返回刷新矩阵。
func RefreshMatrix() []RefreshRule {
	return []RefreshRule{
		{Dataset: "全市场快照", Primary: "东方财富 push2", Fallback: "新浪全市场", Trading: "180 秒", Closed: "冻结收盘快照", TTL: "180 秒", Degrade: "保留上次 ≤10 分钟并标 stale"},
		{Dataset: "宽基指数", Primary: "东方财富", Fallback: "新浪", Trading: "14 秒", Closed: "60 秒", TTL: "14 秒", Degrade: "整包切备源"},
		{Dataset: "行业/概念板块", Primary: "东方财富", Fallback: "新浪板块", Trading: "30 秒", Closed: "5 分钟", TTL: "30 秒", Degrade: "标 degraded，不混算"},
		{Dataset: "榜单/全市场排序", Primary: "派生自快照", Fallback: "—", Trading: "15 秒重排", Closed: "同快照", TTL: "15 秒", Degrade: "快照陈旧时同步标陈旧"},
		{Dataset: "核心池日线", Primary: "gateway 多源", Fallback: "同左", Trading: "不盘中抓取", Closed: "T+1 15:30 增量", TTL: "当日", Degrade: "重试 3 次并告警"},
		{Dataset: "股票元数据", Primary: "同步任务", Fallback: "手工编辑", Trading: "每日 08:30", Closed: "同左", TTL: "24 小时", Degrade: "编辑需影响面确认与审计"},
		{Dataset: "公司行为", Primary: "东方财富数据中心", Fallback: "—", Trading: "每日 18:00", Closed: "同左", TTL: "24 小时", Degrade: "缺失进入质量告警"},
		{Dataset: "交易日历", Primary: "上证指数日线", Fallback: "—", Trading: "每日 15:30", Closed: "同左", TTL: "24 小时", Degrade: "缺口 >1 交易日告警"},
	}
}
