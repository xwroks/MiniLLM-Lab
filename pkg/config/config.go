package config

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

// AIParams AI 决策参数
type AIParams struct {
	TopN                  int     `json:"top_n"`
	BuyScore              float64 `json:"buy_score"`
	SellScore             float64 `json:"sell_score"`
	StopLossPct           float64 `json:"stop_loss_pct"`
	TrailingTakeProfitPct float64 `json:"trailing_take_profit_pct"`
	TrailingDrawdownPct   float64 `json:"trailing_drawdown_pct"`
	SentimentWeight       float64 `json:"sentiment_weight"`
	KlineDays             int     `json:"kline_days"`
	StopLossCooldownDays  int     `json:"stop_loss_cooldown_days"`
	Strategy              string  `json:"strategy"` // 策略插件 ID：swing_v1 / trend_v1 / defensive_v1；空或 custom 回退 swing_v1

	// 量化策略内核参数：候选评分、风险预算仓位与退出阶梯。
	RiskPerTradePct   float64 `json:"risk_per_trade_pct"`  // 单笔风险占权益比例
	RiskScale         float64 `json:"risk_scale"`          // 用户风险偏好缩放：保守<1，进取>1
	ATRStopMult       float64 `json:"atr_stop_mult"`       // 初始止损 ATR 倍数
	ATRTrailMult      float64 `json:"atr_trail_mult"`      // 移动止损 ATR 倍数
	TakeProfitR       float64 `json:"take_profit_r"`       // 分批止盈 R 倍数
	PartialTakePct    float64 `json:"partial_take_pct"`    // 分批止盈卖出比例
	TimeStopDays      int     `json:"time_stop_days"`      // 时间止损天数
	MaxSectorWeight   float64 `json:"max_sector_weight"`   // 单行业权重上限
	MaxSectorCount    int     `json:"max_sector_count"`    // 单行业最多持仓只数
	MinCandidateScore float64 `json:"min_candidate_score"` // 最低入选评分
	FastExitSeconds   int     `json:"fast_exit_seconds"`   // 盘中快速退出检查间隔
	// 执行择价 A/B 实验：ExecExperiment 为空表示关闭；Pct 为实验组（限价低吸）灰度比例 0-100，
	// 其余用户进入对照组（市价执行）；分组按 uid+实验ID 稳定哈希，不会逐轮漂移。
	ExecExperiment    string `json:"exec_experiment,omitempty"`
	ExecExperimentPct int    `json:"exec_experiment_pct,omitempty"`
}

// StrategyPresets 策略预设参数（保守/均衡/进取）
func StrategyPresets(name string) AIParams {
	switch name {
	case "conservative":
		return AIParams{TopN: 3, BuyScore: 3.6, SellScore: 1.6, StopLossPct: -0.03, TrailingTakeProfitPct: 0.12, TrailingDrawdownPct: 0.03, SentimentWeight: 0.30, KlineDays: 120, StopLossCooldownDays: 10}
	case "aggressive":
		return AIParams{TopN: 8, BuyScore: 2.4, SellScore: 0.8, StopLossPct: -0.08, TrailingTakeProfitPct: 0.25, TrailingDrawdownPct: 0.10, SentimentWeight: 0.15, KlineDays: 200, StopLossCooldownDays: 3}
	default: // balanced 均衡
		return AIParams{TopN: 5, BuyScore: 3.0, SellScore: 1.0, StopLossPct: -0.05, TrailingTakeProfitPct: 0.15, TrailingDrawdownPct: 0.05, SentimentWeight: 0.20, KlineDays: 160, StopLossCooldownDays: 5}
	}
}

// 风险风格（决策模式）沿用历史 risk_level 字段值，避免迁移数据库与接口。
// 风险模式偏积极，平衡模式居中，稳重模式最保守；具体约束同时作用于策略与选股范围。
const (
	RiskModeAggressive   = "aggressive"
	RiskModeBalanced     = "balanced"
	RiskModeConservative = "conservative"
)

// RiskProfile 是某一种风险风格对应的完整策略/风控画像。
// Tier: 1=风险模式，0=平衡模式，-1=稳重模式。
type RiskProfile struct {
	Key       string
	Label     string
	Summary   string
	Tier      int
	RiskScale float64
	// 评分/时间止损的相对调整，由 strategy.ApplyRiskMode 在插件 Apply 之后应用。
	MinScoreDelta float64
	TimeStopDelta int
	TimeStopCap   int
	// 策略/风控画像；零值表示不改写策略默认值。
	MaxPositions      int
	MinCashPct        float64
	MaxATRPct         float64
	MaxRet20          float64
	MinAmount         float64
	ATRStopMultScale  float64
	ATRTrailMultScale float64
	MaxSectorCount    int
	MaxSectorWeight   float64
	MaxPortfolioHeat  float64
	// StableFilter 为真时，稳重模式额外排除 ST、高风险板块及高估值/小市值标的。
	StableFilter bool
	MaxPE        float64
	MinTotalCap  float64
}

// NormalizeRiskLevel 把未知或空值归一到默认的平衡模式。
func NormalizeRiskLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case RiskModeAggressive:
		return RiskModeAggressive
	case RiskModeConservative:
		return RiskModeConservative
	default:
		return RiskModeBalanced
	}
}

// RiskProfileFor 返回指定风险风格的预设；未知值按平衡模式处理。
func RiskProfileFor(level string) RiskProfile {
	switch NormalizeRiskLevel(level) {
	case RiskModeAggressive:
		return RiskProfile{
			Key: RiskModeAggressive, Label: "风险模式", Tier: 1,
			Summary:   "可接受一定风险，提高风险预算与持仓弹性，追求更高收益",
			RiskScale: 1.15, MinScoreDelta: -3, TimeStopDelta: 2,
			MaxATRPct: 0.12, MaxRet20: 0.65, MinAmount: 5e7,
			ATRStopMultScale: 1.10, ATRTrailMultScale: 1.10,
		}
	case RiskModeConservative:
		return RiskProfile{
			Key: RiskModeConservative, Label: "稳重模式", Tier: -1,
			Summary:   "全部以稳为主，严选低风险标的并收紧仓位与回撤控制",
			RiskScale: 0.75, MinScoreDelta: 4, TimeStopCap: 8,
			MaxPositions: 6, MinCashPct: 0.10,
			MaxATRPct: 0.06, MaxRet20: 0.30, MinAmount: 1.5e8,
			ATRStopMultScale: 0.85, ATRTrailMultScale: 0.90,
			MaxSectorCount: 2, MaxSectorWeight: 0.28, MaxPortfolioHeat: 0.06,
			StableFilter: true, MaxPE: 50, MinTotalCap: 1e10,
		}
	default:
		return RiskProfile{
			Key: RiskModeBalanced, Label: "平衡模式", Tier: 0,
			Summary: "风险与稳重兼顾，默认推荐", RiskScale: 1.0,
		}
	}
}

// LLMConfig 平台商业大模型配置。
// 所有配置值均由管理端配置页输入并写入 config.json；代码与 DefaultConfig 不提供任何内置
// 服务商、接口地址、模型名称、API Key、预算或运行时调优默认值，零值表示管理员尚未填写。
// 玩家自接模型另有「设置 → AI 模型」页面显式输入并加密保存到 user_llm，同样不预置默认值。
type LLMConfig struct {
	Enabled bool `json:"enabled"`
	// Models 是平台可配置的模型目录；为空时兼容旧版单模型字段。
	Models            []LLMModelConfig `json:"models,omitempty"`
	DefaultModelID    string           `json:"default_model_id,omitempty"`
	Provider          string           `json:"provider"` // openai-compat / anthropic
	BaseURL           string           `json:"base_url"`
	APIKey            string           `json:"api_key"`
	ModelDeep         string           `json:"model_deep"`
	TimeoutSec        int              `json:"timeout_sec"`
	DailyBudgetUSD    float64          `json:"daily_budget_usd"`
	Priority          string           `json:"priority"` // llm_first / rule_only
	EvolveEnabled     bool             `json:"evolve_enabled"`
	EvolveTime        string           `json:"evolve_time"`
	AllowUserOverride bool             `json:"allow_user_override"` // 允许会员接入自己的模型
	MaxToolRounds     int              `json:"max_tool_rounds"`     // 单次决策最大工具轮次
	BudgetSeconds     int              `json:"budget_seconds"`      // 单轮决策硬超时（秒）
	Retry             int              `json:"retry"`               // 瞬时故障重试次数
	CircuitBreakFails int              `json:"circuit_break_fails"` // 连续失败多少轮后熔断
	CircuitBreakMin   int              `json:"circuit_break_min"`   // 熔断冷却分钟
	// LLM 复核护栏（P0-05/W1-07）：0 表示使用代码默认（最低置信度 0.5、单轮最多额外退出 2 只）。
	MinSellConfidence float64 `json:"min_sell_confidence"`       // LLM 提前退出最低置信度
	MaxExtraExits     int     `json:"max_extra_exits_per_round"` // 单轮 LLM 最多额外整仓退出只数
}

// MarketConfig 市场状态自适应
type MarketConfig struct {
	Enabled   bool   `json:"enabled"`
	IndexCode string `json:"index_code"`
}

// NotifyConfig 简报推送
type NotifyConfig struct {
	Enabled  bool   `json:"enabled"`
	Schedule string `json:"schedule"` // 每日定时推送时间 "15:05"，空则仅手动
	Wechat   struct {
		WebhookURL string `json:"webhook_url"`
	} `json:"wechat"`
	Feishu struct {
		WebhookURL string `json:"webhook_url"`
	} `json:"feishu"`
	Email struct {
		SMTPHost string `json:"smtp_host"`
		SMTPPort int    `json:"smtp_port"`
		Username string `json:"username"`
		Password string `json:"password"`
		From     string `json:"from"`
		To       string `json:"to"`
	} `json:"email"`
}

// AutoExecuteConfig 自动执行配置
type AutoExecuteConfig struct {
	Enabled         bool   `json:"enabled"`
	Time            string `json:"time"`                 // 兼容字段：每日定点执行时间，如 "14:50"（盘中循环开启时忽略）
	IntervalMinutes int    `json:"interval_minutes"`     // 盘中自动执行间隔（分钟），默认 30
	TradingDaysOnly bool   `json:"trading_days_only"`    // 仅交易日运行；成交类操作始终强制要求交易日
	MinInterval     int    `json:"min_interval_minutes"` // 自动执行最小间隔，默认 5，防止误配
}

// AdviceConfig AI 建议生成与有效期配置
type AdviceConfig struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"interval_minutes"` // 盘中建议生成间隔
	TTLMinutes      int  `json:"ttl_minutes"`      // 建议有效期
	MaxPending      int  `json:"max_pending"`      // 单用户最大待处理数
	PreopenEnabled  bool `json:"preopen_enabled"`  // 非交易时段是否生成盘前建议
}

// ExecutionConfig 模拟撮合参数：滑点与成交量参与率。
type ExecutionConfig struct {
	SlippageBps         float64 `json:"slippage_bps"`          // 单边滑点，5 = 万5
	MaxParticipationPct float64 `json:"max_participation_pct"` // 单笔不超过当日成交量的比例
}

// StorageConfig 主数据库存储配置。type 为空/sqlite 时回退 SQLite；mysql 时优先用 dsn，
// 否则由 host/port/user/password/database 组装连接串。
type StorageConfig struct {
	Type     string `json:"type"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"`
	Database string `json:"database,omitempty"`
	DSN      string `json:"dsn,omitempty"`
}

// GameConfig 游戏规则
type GameConfig struct {
	MaxCapital          float64 `json:"max_capital"`           // 单账户充值上限（默认 100 万）
	MinDeposit          float64 `json:"min_deposit"`           // 单次最低充值
	MinPositions        int     `json:"min_positions"`         // 持仓下限
	MaxPositions        int     `json:"max_positions"`         // 持仓上限
	EnforceMinPositions bool    `json:"enforce_min_positions"` // 常规卖出不得跌破下限（止损例外）
	MaxSingleWeight     float64 `json:"max_single_weight"`     // 单票最大权重（0.25）
	MaxUsers            int     `json:"max_users"`             // 注册用户上限（0=不限）
	StartDays           int     `json:"start_days"`            // 新用户首日不参与排行
}

// WebSearchConfig 互联网实时信息检索
type WebSearchConfig struct {
	Provider       string   `json:"provider"`      // builtin / tavily / serper / bocha / bing
	APIKey         string   `json:"api_key"`       // 非 builtin 需要
	MaxResults     int      `json:"max_results"`   // 每次返回条数
	RecencyHours   int      `json:"recency_hours"` // 时间窗口
	TrustedDomains []string `json:"trusted_domains"`
	TimeoutSec     int      `json:"timeout_sec"`
}

// RankConfig 排行榜
type RankConfig struct {
	SettleTime       string  `json:"settle_time"`         // 每日结算时刻，默认 15:05
	TopN             int     `json:"top_n"`               // 榜单展示条数
	MarkAbnormalPct  float64 `json:"mark_abnormal_pct"`   // 异常收益标记阈值
	MinEquityForRank float64 `json:"min_equity_for_rank"` // 上榜最低资产（0=不限）
}

// Account 会员账号
type Account struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"` // admin / user
	Enabled  bool   `json:"enabled"`
}

// AuthConfig 会员登录认证配置
type AuthConfig struct {
	Enabled       bool      `json:"enabled"`
	Username      string    `json:"username"` // 兼容旧配置：单账号
	Password      string    `json:"password"`
	TokenTTLHours int       `json:"token_ttl_hours"`
	Accounts      []Account `json:"accounts"` // 多账号（v1.4.1+），为空时回退单账号
}

// Config 运行时配置
type Config struct {
	MaxCapital   float64             `json:"max_capital"`
	MinPositions int                 `json:"min_positions"`
	MaxPositions int                 `json:"max_positions"`
	Pool         []string            `json:"pool"`
	Exclude      []string            `json:"exclude"`
	Watchlist    []string            `json:"watchlist"` // 自选股（独立于候选池）
	AI           AIParams            `json:"ai"`
	Market       MarketConfig        `json:"market"`
	Regimes      map[string]AIParams `json:"regimes"`
	LLM          LLMConfig           `json:"llm"`
	Notify       NotifyConfig        `json:"notify"`
	AutoExecute  AutoExecuteConfig   `json:"auto_execute"`
	Advice       AdviceConfig        `json:"advice"`
	Auth         AuthConfig          `json:"auth"`
	Game         GameConfig          `json:"game"`
	Execution    ExecutionConfig     `json:"execution"`
	WebSearch    WebSearchConfig     `json:"web_search"`
	Rank         RankConfig          `json:"rank"`
	Storage      StorageConfig       `json:"storage"`
}

// Clone 返回深拷贝，避免配置快照中的 slice/map 被调用方修改。
func (c Config) Clone() Config {
	out := c
	out.Pool = append([]string(nil), c.Pool...)
	out.Exclude = append([]string(nil), c.Exclude...)
	out.Watchlist = append([]string(nil), c.Watchlist...)
	out.LLM.Models = append([]LLMModelConfig(nil), c.LLM.Models...)
	out.Auth.Accounts = append([]Account(nil), c.Auth.Accounts...)
	out.WebSearch.TrustedDomains = append([]string(nil), c.WebSearch.TrustedDomains...)
	if c.Regimes != nil {
		out.Regimes = make(map[string]AIParams, len(c.Regimes))
		for k, v := range c.Regimes {
			out.Regimes[k] = v
		}
	}
	return out
}

var (
	mu     sync.RWMutex
	global *Config
)

// DefaultNames 股票代码到名称的默认映射
var DefaultNames = map[string]string{
	"sh600519": "贵州茅台", "sh601318": "中国平安", "sh600036": "招商银行",
	"sh601398": "工商银行", "sh600276": "恒瑞医药", "sz000858": "五粮液",
	"sz000333": "美的集团", "sz002594": "比亚迪", "sz300750": "宁德时代",
	"sz000001": "平安银行", "sh600900": "长江电力", "sh601899": "紫金矿业",
	"sz002415": "海康威视", "sh600887": "伊利股份", "sz000651": "格力电器",
	"sh000300": "沪深300",
}

// DefaultConfig 返回默认配置
func DefaultConfig() Config {
	return Config{
		MaxCapital:   1000000,
		MinPositions: 5,
		MaxPositions: 10,
		Pool: []string{
			"sh600519", "sh601318", "sh600036", "sh601398", "sh600276",
			"sz000858", "sz000333", "sz002594", "sz300750", "sz000001",
			"sh600900", "sh601899", "sz002415", "sh600887", "sz000651",
		},
		Exclude:   []string{},
		Watchlist: []string{},
		AI: AIParams{
			TopN: 5, BuyScore: 3.0, SellScore: 1.0, StopLossPct: -0.05,
			TrailingTakeProfitPct: 0.15, TrailingDrawdownPct: 0.05,
			SentimentWeight: 0.2, KlineDays: 60, StopLossCooldownDays: 3,
			RiskPerTradePct: 0.012, RiskScale: 1.0, ATRStopMult: 1.6, ATRTrailMult: 1.8,
			TakeProfitR: 2.8, PartialTakePct: 0.4, TimeStopDays: 10,
			MaxSectorWeight: 0.34, MaxSectorCount: 3, MinCandidateScore: 54,
			FastExitSeconds: 20, Strategy: "swing_v1",
		},
		Market: MarketConfig{Enabled: true, IndexCode: "sh000300"},
		Regimes: map[string]AIParams{
			"bull":     {TopN: 6, BuyScore: 2.5, SellScore: 1.5, StopLossPct: -0.06, SentimentWeight: 0.3},
			"bear":     {TopN: 4, BuyScore: 3.5, SellScore: 0.8, StopLossPct: -0.04, SentimentWeight: 0.1},
			"sideways": {TopN: 5, BuyScore: 3.0, SellScore: 1.0, StopLossPct: -0.05, SentimentWeight: 0.2},
		},
		// LLM 配置只能由管理端配置页输入并写入 config.json；默认全部留空/零值。
		LLM:         LLMConfig{},
		AutoExecute: AutoExecuteConfig{Enabled: true, Time: "14:50", IntervalMinutes: 15, TradingDaysOnly: true, MinInterval: 5},
		Advice:      AdviceConfig{Enabled: true, IntervalMinutes: 30, TTLMinutes: 30, MaxPending: 20, PreopenEnabled: true},
		Auth:        AuthConfig{Enabled: true, Username: "admin", Password: "", TokenTTLHours: 8},
		Game: GameConfig{
			MaxCapital: 1000000, MinDeposit: 10000, MinPositions: 5, MaxPositions: 10,
			EnforceMinPositions: true, MaxSingleWeight: 0.25, MaxUsers: 100, StartDays: 1,
		},
		Execution: ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01},
		WebSearch: WebSearchConfig{
			Provider: "builtin", MaxResults: 10, RecencyHours: 72, TimeoutSec: 20,
			TrustedDomains: []string{"csrc.gov.cn", "sse.com.cn", "szse.cn", "eastmoney.com", "cnstock.com", "cs.com.cn", "stcn.com", "sina.com.cn"},
		},
		Rank:    RankConfig{SettleTime: "15:05", TopN: 100, MarkAbnormalPct: 0.20, MinEquityForRank: 10000},
		Storage: StorageConfig{Type: "mysql", Host: "127.0.0.1", Port: 3306, User: "root", Database: "aiguling"},
	}
}

// ApplyRiskLevel 把用户风险风格映射为策略风险缩放（RiskScale）。
// 评分门槛、时间止损与其余选股/仓位/止损画像由 strategy.ApplyRiskMode 在插件 Apply
// 之后统一生效，避免被策略插件覆盖；本函数不改变 T+1、涨跌停、资格等硬规则。
func ApplyRiskLevel(c Config, level string) Config {
	c.AI.RiskScale = RiskProfileFor(level).RiskScale
	return c
}

// EffectiveExecution 返回生效的撮合参数，兼容旧配置缺省值。
func (c Config) EffectiveExecution() ExecutionConfig {
	e := c.Execution
	if e.SlippageBps <= 0 {
		e.SlippageBps = 5
	}
	if e.SlippageBps > 100 {
		e.SlippageBps = 100
	}
	if e.MaxParticipationPct <= 0 || e.MaxParticipationPct > 0.2 {
		e.MaxParticipationPct = 0.01
	}
	return e
}

// EffectiveGame 返回生效的游戏规则（兼容旧配置字段）
func (c Config) EffectiveGame() GameConfig {
	g := c.Game
	if g.MaxCapital <= 0 {
		g.MaxCapital = c.MaxCapital
	}
	if g.MaxCapital <= 0 {
		g.MaxCapital = 1000000
	}
	if g.MinPositions <= 0 {
		g.MinPositions = c.MinPositions
	}
	if g.MinPositions <= 0 {
		g.MinPositions = 5
	}
	if g.MaxPositions <= 0 {
		g.MaxPositions = c.MaxPositions
	}
	if g.MaxPositions <= 0 {
		g.MaxPositions = 10
	}
	if g.MinDeposit <= 0 {
		g.MinDeposit = 10000
	}
	if g.MaxSingleWeight <= 0 {
		g.MaxSingleWeight = 0.25
	}
	if g.StartDays < 0 {
		g.StartDays = 1
	}
	return g
}

// EffectiveAccounts 返回实际生效的账号列表（多账号优先，空则回退单账号）
func (c Config) EffectiveAccounts() []Account {
	if len(c.Auth.Accounts) > 0 {
		return c.Auth.Accounts
	}
	if c.Auth.Username != "" {
		return []Account{{Username: c.Auth.Username, Password: c.Auth.Password, Role: "admin", Enabled: true}}
	}
	return nil
}

// Load 从文件加载配置
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig(), err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return DefaultConfig(), err
	}
	d := DefaultConfig()
	// 兼容旧配置：缺少 advice 段或最小间隔时补默认值，避免建议功能静默失效。
	if c.Advice.IntervalMinutes <= 0 && c.Advice.TTLMinutes <= 0 && c.Advice.MaxPending <= 0 {
		c.Advice = d.Advice
	}
	if c.AutoExecute.MinInterval <= 0 {
		c.AutoExecute.MinInterval = d.AutoExecute.MinInterval
	}
	return c, nil
}

// Save 保存配置到文件（原子写）
func Save(path string, c Config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// EffectivePool 返回排除后的有效候选池
func (c Config) EffectivePool() []string {
	exclude := map[string]bool{}
	for _, e := range c.Exclude {
		exclude[e] = true
	}
	var result []string
	for _, s := range c.Pool {
		if !exclude[s] {
			result = append(result, s)
		}
	}
	return result
}

// SetGlobal 设置全局配置
func SetGlobal(c Config) {
	mu.Lock()
	defer mu.Unlock()
	global = &c
}

// GetGlobal 获取全局配置
func GetGlobal() Config {
	mu.RLock()
	defer mu.RUnlock()
	if global == nil {
		return DefaultConfig()
	}
	return *global
}

// EffectiveRank 返回生效的排行榜参数
func (c Config) EffectiveRank() RankConfig {
	r := c.Rank
	if r.SettleTime == "" {
		r.SettleTime = "15:05"
	}
	if r.TopN <= 0 {
		r.TopN = 100
	}
	if r.MarkAbnormalPct <= 0 {
		r.MarkAbnormalPct = 0.20
	}
	return r
}

// EffectiveWebSearch 返回生效的检索参数
func (c Config) EffectiveWebSearch() WebSearchConfig {
	w := c.WebSearch
	if w.Provider == "" {
		w.Provider = "builtin"
	}
	if w.MaxResults <= 0 {
		w.MaxResults = 10
	}
	if w.RecencyHours <= 0 {
		w.RecencyHours = 72
	}
	if w.TimeoutSec <= 0 {
		w.TimeoutSec = 20
	}
	return w
}
