package model

import "time"

// Stock 实时行情
type Stock struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	PrevClose float64   `json:"prev_close"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Volume    int64     `json:"volume"`
	Amount    float64   `json:"amount"`
	ChangePct float64   `json:"change_pct"`
	LimitUp   float64   `json:"limit_up"`
	LimitDown float64   `json:"limit_down"`
	Bid1      float64   `json:"bid1,omitempty"` // 买一价（最高买入挂单）；数据源未提供时为 0
	Ask1      float64   `json:"ask1,omitempty"` // 卖一价（最低卖出挂单）；数据源未提供时为 0
	Time      time.Time `json:"time"`
}

// RiskInfo 是风险风格过滤可选的个股画像（来自全市场快照）。
// OK=false 表示当前没有可用画像，调用方应按“信息未知”放行，而不是误杀。
type RiskInfo struct {
	Name     string  `json:"name,omitempty"`
	PE       float64 `json:"pe,omitempty"`
	TotalCap float64 `json:"total_cap,omitempty"`
	OK       bool    `json:"ok,omitempty"`
}

// Bar 日K线
type Bar struct {
	Date      string  `json:"date"`
	TradeDate string  `json:"trade_date,omitempty"` // 分时柱所属交易日（YYYY-MM-DD），用于按日期精确匹配当日成交
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    int64   `json:"volume"`
	Avg       float64 `json:"avg,omitempty"` // 分时均价
}

// Position 持仓
type Position struct {
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Shares            int     `json:"shares"`
	AvgCost           float64 `json:"avg_cost"`
	CurrentPrice      float64 `json:"current_price"`
	MarketValue       float64 `json:"market_value"`
	Profit            float64 `json:"profit"`
	ProfitPct         float64 `json:"profit_pct"`
	BuyDate           string  `json:"buy_date"`
	BuyTime           string  `json:"buy_time,omitempty"` // 当前持仓周期首笔买入成交时间（YYYY-MM-DD HH:MM:SS）
	TodayBuyShares    int     `json:"today_buy_shares"`
	TodayBuyDate      string  `json:"today_buy_date"`
	HighSinceBuy      float64 `json:"high_since_buy"`
	PartialTPDone     bool    `json:"partial_tp_done,omitempty"` // 兼容旧数据；新逻辑使用 TakeStage
	TakeStage         int     `json:"take_stage,omitempty"`      // 0=未止盈 1=首段已止盈 2=二段已止盈
	AddCount          int     `json:"add_count,omitempty"`       // 本持仓周期已执行的策略加仓次数（默认最多 1 次）
	ReduceCount       int     `json:"reduce_count,omitempty"`    // 本持仓周期已执行的趋势转弱减仓次数（默认最多 1 次）
	StopLossTriggered bool    `json:"stop_loss_triggered"`
	Line              string  `json:"line,omitempty"` // 策略线：core=核心仓，satellite=日频卫星仓；空值兼容旧持仓
}

// Account 账户
type Account struct {
	Cash            float64    `json:"cash"`
	TotalCost       float64    `json:"total_cost"`
	InvestedCapital float64    `json:"invested_capital"`
	InitialCapital  float64    `json:"initial_capital"`
	Positions       []Position `json:"positions"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TotalAssets 总资产 = 现金 + 持仓市值
func (a *Account) TotalAssets() float64 {
	mv := 0.0
	for _, p := range a.Positions {
		mv += p.MarketValue
	}
	return a.Cash + mv
}

// PositionCount 持仓数量
func (a *Account) PositionCount() int {
	return len(a.Positions)
}

// Order 订单（v6 订单网关）
type Order struct {
	ID             int64   `json:"id"`
	UserID         int64   `json:"user_id,omitempty"`
	Actor          string  `json:"actor"`       // ai_auto / ai_advice / human / risk_exit
	StrategyID     string  `json:"strategy_id"` // 策略标识
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Side           string  `json:"side"`       // buy / sell
	Action         string  `json:"action"`     // open / add / reduce / close
	OrderType      string  `json:"order_type"` // market / limit / stop / take_profit / trailing_stop
	TriggerType    string  `json:"trigger_type,omitempty"`
	TriggerPrice   float64 `json:"trigger_price,omitempty"`
	ParentOrderID  int64   `json:"parent_order_id,omitempty"`
	Shares         int     `json:"shares"`
	LimitPrice     float64 `json:"limit_price,omitempty"`
	Status         string  `json:"status"`
	FilledShares   int     `json:"filled_shares"`
	AvgFillPrice   float64 `json:"avg_fill_price"`
	FrozenCash     float64 `json:"frozen_cash,omitempty"`
	FrozenShares   int     `json:"frozen_shares,omitempty"`
	IdempotencyKey string  `json:"idempotency_key,omitempty"`
	TraceID        string  `json:"trace_id,omitempty"` // 决策→订单→成交的统一链路 ID
	Reason         string  `json:"reason,omitempty"`
	RiskJSON       string  `json:"risk_json,omitempty"`
	// L1 条件单增强：有效期、OCO 组、移动止损与触发限价保护。
	TimeInForce  string    `json:"time_in_force,omitempty"` // day / gtc
	ExpireDate   string    `json:"expire_date,omitempty"`   // GTC 到期日 YYYY-MM-DD
	OCOGroup     string    `json:"oco_group,omitempty"`     // 同组互斥，一单成交其余自动撤
	TrailPct     float64   `json:"trail_pct,omitempty"`     // 移动止损回撤百分比
	ExtremePrice float64   `json:"extreme_price,omitempty"` // 移动止损跟踪的极值价
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// OrderEvent 订单状态事件，只追加不修改。
type OrderEvent struct {
	ID         int64     `json:"id"`
	OrderID    int64     `json:"order_id"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	Detail     string    `json:"detail,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Fill 成交回报。
type Fill struct {
	ID          int64     `json:"id"`
	OrderID     int64     `json:"order_id"`
	TradeID     int64     `json:"trade_id"`
	Shares      int       `json:"shares"`
	Price       float64   `json:"price"`
	Commission  float64   `json:"commission"`
	StampTax    float64   `json:"stamp_tax"`
	TransferFee float64   `json:"transfer_fee"`
	Slippage    float64   `json:"slippage"`
	QuoteJSON   string    `json:"quote_json,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// PositionLot 持仓批次，用于 T+1 可卖数量与成本归因。
type PositionLot struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Code          string    `json:"code"`
	BuyDate       string    `json:"buy_date"`
	AvailableDate string    `json:"available_date"`
	Shares        int       `json:"shares"`
	Remaining     int       `json:"remaining"`
	CostPrice     float64   `json:"cost_price"`
	Fees          float64   `json:"fees"`
	Actor         string    `json:"actor"`
	StrategyID    string    `json:"strategy_id"`
	OrderID       int64     `json:"order_id"`
	CreatedAt     time.Time `json:"created_at"`
}

// Trade 成交记录
type Trade struct {
	ID          int64     `json:"id,omitempty"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Side        string    `json:"side"`
	Shares      int       `json:"shares"`
	Price       float64   `json:"price"`
	Amount      float64   `json:"amount"`
	Commission  float64   `json:"commission"`
	StampTax    float64   `json:"stamp_tax"`
	TransferFee float64   `json:"transfer_fee,omitempty"`
	CostBasis   float64   `json:"cost_basis,omitempty"`
	RealizedPnL float64   `json:"realized_pnl,omitempty"`
	Reason      string    `json:"reason"`
	DecisionID  int64     `json:"decision_id,omitempty"`
	OrderID     int64     `json:"order_id,omitempty"`
	TraceID     string    `json:"trace_id,omitempty"`
	Source      string    `json:"source,omitempty"`
	Actor       string    `json:"actor,omitempty"`
	StrategyID  string    `json:"strategy_id,omitempty"`
	FeesJSON    string    `json:"fees_json,omitempty"`
	Slippage    float64   `json:"slippage,omitempty"`
	Time        time.Time `json:"time"`
}

// Decision AI 决策建议
type Decision struct {
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Action       string   `json:"action"` // buy / add / sell / reduce / hold（执行层归一为 buy/sell；kind 保存 add/reduce）
	OrderType    string   `json:"order_type,omitempty"`
	LimitPrice   float64  `json:"limit_price,omitempty"`
	Shares       int      `json:"shares"`
	Price        float64  `json:"price"`
	Score        float64  `json:"score"`
	Reason       string   `json:"reason"`
	Signals      []string `json:"signals"`
	LLMOverride  bool     `json:"llm_override"`
	LLMReason    string   `json:"llm_reason"`
	Confidence   float64  `json:"confidence"`
	Risk         string   `json:"risks,omitempty"`
	Invalidation string   `json:"invalidation,omitempty"`
	TraceID      string   `json:"trace_id,omitempty"`
	// 执行与择价快照：止损/目标/买区/ATR 与 A/B 实验分组，随订单写入 risk_json 供成交质量复盘。
	Stop         float64 `json:"stop,omitempty"`
	Target       float64 `json:"target,omitempty"`
	EntryLow     float64 `json:"entry_low,omitempty"`
	EntryHigh    float64 `json:"entry_high,omitempty"`
	ATR          float64 `json:"atr,omitempty"`
	ExperimentID string  `json:"experiment_id,omitempty"`
	Variant      string  `json:"variant,omitempty"`
	Bucket       int     `json:"bucket,omitempty"`
	// 执行策略层（AI 自主操盘规范 v1.0）：信心/紧急度、买价阶梯与挂单重报价留痕。
	Odds           float64 `json:"odds,omitempty"`
	DayPos         float64 `json:"day_pos,omitempty"`
	VWAP           float64 `json:"vwap,omitempty"`
	CostBasis      float64 `json:"cost_basis,omitempty"`
	ExecPolicy     string  `json:"exec_policy,omitempty"`
	ExecTier       string  `json:"exec_tier,omitempty"`
	Urgency        int     `json:"urgency,omitempty"`
	ExecConfidence float64 `json:"exec_confidence,omitempty"`
	OriginalLimit  float64 `json:"original_limit,omitempty"`
	StepNo         int     `json:"step_no,omitempty"`
	MaxSteps       int     `json:"max_steps,omitempty"`
	ConcessionATR  float64 `json:"concession_atr,omitempty"`
	ReasonCode     string  `json:"exec_reason,omitempty"`
	QuoteTS        string  `json:"quote_ts,omitempty"`
	// T+1 轮动：入场风格与 2 日期望收益快照，供执行层与复核审计使用。
	EntryStyle  string  `json:"entry_style,omitempty"`
	EV2         float64 `json:"ev2,omitempty"`
	RR2         float64 `json:"rr2,omitempty"`
	HorizonDays int     `json:"horizon_days,omitempty"`
	// 非交易时段参考计划：仅作下一交易日观察与任务条件参考，不是固定执行指令。
	ReferenceOnly bool   `json:"reference_only,omitempty"`
	RefOrder      int    `json:"ref_order,omitempty"`
	RefPhase      string `json:"ref_phase,omitempty"`
	RefCondition  string `json:"ref_condition,omitempty"`
}

// DaySummary 每日简报
type DaySummary struct {
	Date         string     `json:"date"`
	MarketState  string     `json:"market_state"`
	TotalAssets  float64    `json:"total_assets"`
	Cash         float64    `json:"cash"`
	Positions    int        `json:"positions"`
	DayProfit    float64    `json:"day_profit"`
	DayProfitPct float64    `json:"day_profit_pct"`
	Trades       []Trade    `json:"trades"`
	Decisions    []Decision `json:"decisions"`
	AIComment    string     `json:"ai_comment"`
	LLMComment   string     `json:"llm_comment"`
}

// LedgerDay 账本日记录
type LedgerDay struct {
	Date         string  `json:"date"`
	TotalAssets  float64 `json:"total_assets"`
	Cash         float64 `json:"cash"`
	Positions    int     `json:"positions"`
	DayProfit    float64 `json:"day_profit"`
	DayProfitPct float64 `json:"day_profit_pct"`
	Trades       []Trade `json:"trades"`
}

// NewsStock 是资讯关联的 A 股标的；Code 统一带 sh/sz/bj 前缀。
type NewsStock struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Board string `json:"board,omitempty"`
}

// NewsItem 新闻条目。
// Source 是原始媒体名，Provider 是数据通道名，两者分开便于来源核验与展示。
type NewsItem struct {
	Title         string      `json:"title"`
	Summary       string      `json:"summary,omitempty"`
	Source        string      `json:"source"`
	Provider      string      `json:"provider,omitempty"`
	SourceID      string      `json:"source_id,omitempty"`
	Time          string      `json:"time"`
	PublishedAt   string      `json:"published_at,omitempty"`
	URL           string      `json:"url"`
	Sentiment     float64     `json:"sentiment"` // -1 ~ 1
	Category      string      `json:"category,omitempty"`
	CategoryLabel string      `json:"category_label,omitempty"`
	Reliability   float64     `json:"reliability"`
	Tier          string      `json:"tier,omitempty"`
	TierLabel     string      `json:"tier_label,omitempty"`
	Corroborated  int         `json:"corroborated"`
	RelatedStocks []NewsStock `json:"related_stocks,omitempty"`
	Concepts      []string    `json:"concepts,omitempty"`
	Tags          []string    `json:"tags,omitempty"`
	Key           string      `json:"key,omitempty"`
	Fingerprint   string      `json:"fingerprint,omitempty"`
	Pinned        bool        `json:"pinned,omitempty"`
	RiskLevel     string      `json:"risk_level,omitempty"`
	RiskLabel     string      `json:"risk_label,omitempty"`
	Read          bool        `json:"read,omitempty"`
	Personalized  bool        `json:"personalized,omitempty"`
	Relevance     float64     `json:"relevance,omitempty"`
	Lang          string      `json:"lang,omitempty"`
}

// FundFlow 资金流水
type FundFlow struct {
	ID      int64     `json:"id"`
	Type    string    `json:"type"` // deposit / withdraw
	Amount  float64   `json:"amount"`
	Balance float64   `json:"balance"` // 操作后现金
	Reason  string    `json:"reason"`
	Time    time.Time `json:"time"`
}

// TradeCost 单笔交易成本拆分
type TradeCost struct {
	Commission float64 `json:"commission"`
	StampTax   float64 `json:"stamp_tax"`
	Transfer   float64 `json:"transfer"`
	Total      float64 `json:"total"`
}

// DecisionLog AI 决策记录（含依据快照/置信度/分歧标记）
type DecisionLog struct {
	ID             int64     `json:"id"`
	Date           string    `json:"date"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	Action         string    `json:"action"` // buy / sell / hold
	Shares         int       `json:"shares"`
	Price          float64   `json:"price"`
	Score          float64   `json:"score"` // 0~5 打分制
	Signals        []string  `json:"signals"`
	Reason         string    `json:"reason"`
	LLMComment     string    `json:"llm_comment"`
	PlayerOverride bool      `json:"player_override"` // 玩家干预分歧
	Executed       bool      `json:"executed"`
	Mode           string    `json:"mode"`
	AdviceID       int64     `json:"advice_id"`
	RunID          int64     `json:"run_id"`
	Status         string    `json:"status"`
	RiskJSON       string    `json:"risk_json"`
	TraceID        string    `json:"trace_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// JournalEntry 交易日志：把“为什么买、怎么卖、结果如何”固化成可复盘的记录。
type JournalEntry struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	TraceID    string    `json:"trace_id"`
	Date       string    `json:"date"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Side       string    `json:"side"`
	StrategyID string    `json:"strategy_id"`
	Thesis     string    `json:"thesis"`
	Shares     int       `json:"shares"`
	EntryPrice float64   `json:"entry_price"`
	ExitPrice  float64   `json:"exit_price"`
	MFE        float64   `json:"mfe"`
	MAE        float64   `json:"mae"`
	PnL        float64   `json:"pnl"`
	HoldDays   int       `json:"hold_days"`
	ExitReason string    `json:"exit_reason"`
	Outcome    string    `json:"outcome"` // win / loss / flat
	CreatedAt  time.Time `json:"created_at"`
}

// RiskProfile 是一组可版本化的风险参数；切换版本即可整体回滚。
// PreopenPlan 盘前分析计划：非交易时段每轮分析的完整决策快照。
// 它既是下一轮分析的思考条件，也是开盘后 AI 自主执行的上一版计划。
type PreopenPlan struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Date        string     `json:"date"`
	MarketState string     `json:"market_state"`
	Summary     string     `json:"summary"`
	Decisions   []Decision `json:"decisions"`
	Executed    bool       `json:"executed"`
	CreatedAt   time.Time  `json:"created_at"`
}

// NotifyLog 推送记录
type NotifyLog struct {
	ID        int64     `json:"id"`
	Channel   string    `json:"channel"` // wechat / feishu / email / console
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"` // ok / fail / skipped
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

// AuditLog 审计日志
type AuditLog struct {
	ID           int64     `json:"id"`
	User         string    `json:"user"`
	ActorID      int64     `json:"actor_id,omitempty"`
	TargetUserID int64     `json:"target_user_id,omitempty"`
	Action       string    `json:"action"`
	Resource     string    `json:"resource,omitempty"`
	Severity     string    `json:"severity,omitempty"`
	Result       string    `json:"result,omitempty"`
	Detail       string    `json:"detail"`
	BeforeJSON   string    `json:"before_json,omitempty"`
	AfterJSON    string    `json:"after_json,omitempty"`
	RequestID    string    `json:"request_id,omitempty"`
	IP           string    `json:"ip,omitempty"`
	UserAgent    string    `json:"user_agent,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	PrevHash     string    `json:"prev_hash,omitempty"`
	RowHash      string    `json:"row_hash,omitempty"`
}

// EvolveLog 进化闭环记录
type EvolveLog struct {
	ID        int64     `json:"id"`
	Date      string    `json:"date"`
	Summary   string    `json:"summary"`
	Accepted  int       `json:"accepted"`
	Applied   int       `json:"applied"`
	CreatedAt time.Time `json:"created_at"`
}
