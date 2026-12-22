package model

// DailyReview 是单个用户在一个交易日收盘后的完整复盘记录。
// 它既归档当日交易、自主决策、数据与日志，也产出下一交易日评估和决策先导上下文。
type DailyReview struct {
	UserID          int64             `json:"user_id,omitempty"`
	Date            string            `json:"date"`
	NextTradingDate string            `json:"next_trading_date"`
	Status          string            `json:"status"` // complete / partial
	Trigger         string            `json:"trigger,omitempty"`
	GeneratedAt     string            `json:"generated_at"`
	Summary         string            `json:"summary"`
	Trading         TradingReview     `json:"trading"`
	Decisions       DecisionReview    `json:"decisions"`
	Data            DataReview        `json:"data"`
	Logs            LogReview         `json:"logs"`
	Assessment      NextDayAssessment `json:"assessment"`
	PriorContext    string            `json:"prior_context"`
}

type TradingReview struct {
	TotalAssets     float64          `json:"total_assets"`
	PrevAssets      float64          `json:"prev_assets"`
	Cash            float64          `json:"cash"`
	NetFlow         float64          `json:"net_flow"`
	DayPnL          float64          `json:"day_pnl"`
	DayRetPct       float64          `json:"day_ret_pct"`
	RealizedPnL     float64          `json:"realized_pnl"`
	Fees            float64          `json:"fees"`
	TradeCount      int              `json:"trade_count"`
	BuyCount        int              `json:"buy_count"`
	SellCount       int              `json:"sell_count"`
	BuyAmount       float64          `json:"buy_amount"`
	SellAmount      float64          `json:"sell_amount"`
	WinSells        int              `json:"win_sells"`
	LossSells       int              `json:"loss_sells"`
	WinRatePct      float64          `json:"win_rate_pct"`
	PositionCount   int              `json:"position_count"`
	InvestedCapital float64          `json:"invested_capital"`
	SnapshotAt      string           `json:"snapshot_at"`
	Positions       []ReviewPosition `json:"positions"`
	Trades          []ReviewTrade    `json:"trades"`
}

type ReviewPosition struct {
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Shares            int     `json:"shares"`
	AvgCost           float64 `json:"avg_cost"`
	CurrentPrice      float64 `json:"current_price"`
	MarketValue       float64 `json:"market_value"`
	Profit            float64 `json:"profit"`
	ProfitPct         float64 `json:"profit_pct"`
	BuyDate           string  `json:"buy_date"`
	TodayBuyShares    int     `json:"today_buy_shares"`
	TodayBuyDate      string  `json:"today_buy_date,omitempty"`
	SellableNext      int     `json:"sellable_next"`
	StopLossTriggered bool    `json:"stop_loss_triggered,omitempty"`
}

type ReviewTrade struct {
	ID          int64   `json:"id,omitempty"`
	Time        string  `json:"time"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Side        string  `json:"side"`
	Shares      int     `json:"shares"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
	Fees        float64 `json:"fees"`
	RealizedPnL float64 `json:"realized_pnl"`
	StrategyID  string  `json:"strategy_id,omitempty"`
	Source      string  `json:"source,omitempty"`
	DecisionID  int64   `json:"decision_id,omitempty"`
	Reason      string  `json:"reason,omitempty"`
}

type DecisionReview struct {
	Total          int                    `json:"total"`
	Buy            int                    `json:"buy"`
	Sell           int                    `json:"sell"`
	Hold           int                    `json:"hold"`
	Executed       int                    `json:"executed"`
	NotExecuted    int                    `json:"not_executed"`
	PlayerOverride int                    `json:"player_override"`
	ModeCounts     map[string]int         `json:"mode_counts"`
	RecordsTotal   int                    `json:"records_total"`
	Passed         int                    `json:"passed"`
	Rejected       int                    `json:"rejected"`
	Planned        int                    `json:"planned"`
	Recorded       int                    `json:"recorded"`
	Candidate      int                    `json:"candidate"`
	GateStatus     map[string]int         `json:"gate_status"`
	TopRejects     []ReviewReject         `json:"top_rejects"`
	RunsTotal      int                    `json:"runs_total"`
	RunsOK         int                    `json:"runs_ok"`
	RunsFailed     int                    `json:"runs_failed"`
	RunsSkipped    int                    `json:"runs_skipped"`
	PreopenRounds  int                    `json:"preopen_rounds"`
	Opportunity    OpportunityCostMetrics `json:"opportunity"`
	TopDecisions   []ReviewDecision       `json:"top_decisions"`
}

type ReviewReject struct {
	Code   string `json:"code"`
	Name   string `json:"name,omitempty"`
	Action string `json:"action"`
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

type ReviewDecision struct {
	ID        int64   `json:"id,omitempty"`
	CreatedAt string  `json:"created_at"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Action    string  `json:"action"`
	Shares    int     `json:"shares"`
	Price     float64 `json:"price"`
	Score     float64 `json:"score"`
	Executed  bool    `json:"executed"`
	Mode      string  `json:"mode,omitempty"`
	Status    string  `json:"status,omitempty"`
	TraceID   string  `json:"trace_id,omitempty"`
	Reason    string  `json:"reason,omitempty"`
}

type DataReview struct {
	Traces           int                `json:"traces"`
	TraceModels      []string           `json:"trace_models"`
	TraceTokens      int                `json:"trace_tokens"`
	TraceCostUSD     float64            `json:"trace_cost_usd"`
	TraceFallbacks   int                `json:"trace_fallbacks"`
	TraceLatencyAvg  int64              `json:"trace_latency_avg_ms"`
	TraceSummaries   []string           `json:"trace_summaries"`
	DecisionRecords  int                `json:"decision_records"`
	MarketStats      *MarketReviewStats `json:"market_stats,omitempty"`
	PrevMarketStats  *MarketReviewStats `json:"prev_market_stats,omitempty"`
	IndexCode        string             `json:"index_code,omitempty"`
	IndexClose       float64            `json:"index_close,omitempty"`
	IndexPrevClose   float64            `json:"index_prev_close,omitempty"`
	IndexPct         float64            `json:"index_pct,omitempty"`
	EqualWeightPct   float64            `json:"equal_weight_pct,omitempty"`
	EqualWeightCount int                `json:"equal_weight_count,omitempty"`
	DataGaps         []string           `json:"data_gaps"`
}

type MarketReviewStats struct {
	Date          string  `json:"date"`
	Up            int     `json:"up"`
	Down          int     `json:"down"`
	Flat          int     `json:"flat"`
	LimitUp       int     `json:"limit_up"`
	LimitDown     int     `json:"limit_down"`
	Broken        int     `json:"broken"`
	Amount        float64 `json:"amount"`
	Temperature   int     `json:"temperature"`
	BreadthPct    float64 `json:"breadth_pct"`
	BrokenRatePct float64 `json:"broken_rate_pct"`
}

type LogReview struct {
	Total        int            `json:"total"`
	Errors       int            `json:"errors"`
	Warns        int            `json:"warns"`
	ByCategory   map[string]int `json:"by_category"`
	RecentErrors []ReviewLog    `json:"recent_errors"`
}

type ReviewLog struct {
	Time     string `json:"time"`
	Category string `json:"category"`
	Level    string `json:"level"`
	Source   string `json:"source,omitempty"`
	Message  string `json:"message"`
}

type NextDayAssessment struct {
	Bias        string           `json:"bias"` // bull / neutral / bear
	BiasLabel   string           `json:"bias_label"`
	Score       int              `json:"score"`
	Confidence  int              `json:"confidence"`
	RiskLevel   string           `json:"risk_level"` // low / medium / high
	RiskLabel   string           `json:"risk_label"`
	Summary     string           `json:"summary"`
	KeyPoints   []string         `json:"key_points"`
	WatchItems  []string         `json:"watch_items"`
	Constraints []string         `json:"constraints"`
	ActionPlan  []string         `json:"action_plan"`
	Sellable    []ReviewSellable `json:"sellable"`
}

type ReviewSellable struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Shares   int    `json:"shares"`
	TodayBuy int    `json:"today_buy,omitempty"`
	BuyDate  string `json:"buy_date,omitempty"`
}
