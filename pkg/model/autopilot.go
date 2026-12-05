package model

import "time"

// Mandate AI 自主交易授权（只描述授权，不描述运行状态）。
type Mandate struct {
	UserID            int64     `json:"user_id"`
	MaxTotalWeight    float64   `json:"max_total_weight"`     // 0~1
	MaxSingleWeight   float64   `json:"max_single_weight"`    // 0~1
	MaxPositions      int       `json:"max_positions"`        // 最大持仓只数
	MaxOrderAmount    float64   `json:"max_order_amount"`     // 单笔最大金额，0=不额外限制
	MaxDailyAmount    float64   `json:"max_daily_amount"`     // 每日最大成交额，0=不额外限制
	MaxDailyTrades    int       `json:"max_daily_trades"`     // 每日最大成交笔数
	MinCash           float64   `json:"min_cash"`             // 最低现金保留
	DailyLossLimitPct float64   `json:"daily_loss_limit_pct"` // 当日最大亏损比例，0.03=3%
	StopLossPct       float64   `json:"stop_loss_pct"`
	TakeProfitPct     float64   `json:"take_profit_pct"`
	CooldownMinutes   int       `json:"cooldown_minutes"`
	IntervalMinutes   int       `json:"interval_minutes"`
	Universe          []string  `json:"universe"` // 空=沿用全局候选池
	ExcludeST         bool      `json:"exclude_st"`
	LLMFallback       string    `json:"llm_fallback"` // rules / pause
	ResumeOnRestart   bool      `json:"resume_on_restart"`
	Version           int       `json:"version"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// AutoRuntime AI 自主运行状态与当日预算消耗。
type AutoRuntime struct {
	UserID            int64      `json:"user_id"`
	Status            string     `json:"status"` // disarmed / armed / paused / stopped
	PausedReason      string     `json:"paused_reason"`
	PausedUntil       *time.Time `json:"paused_until,omitempty"`
	LastRunAt         *time.Time `json:"last_run_at,omitempty"`
	NextRunAt         *time.Time `json:"next_run_at,omitempty"`
	Day               string     `json:"day"`
	DayStartEquity    float64    `json:"day_start_equity"`
	DayTrades         int        `json:"day_trades"`
	DayAmount         float64    `json:"day_amount"`
	DayPnl            float64    `json:"day_pnl"`
	ConsecutiveLosses int        `json:"consecutive_losses"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// AutoRun 一次自动运行审计。
type AutoRun struct {
	ID            int64      `json:"id"`
	UserID        int64      `json:"user_id"`
	PlanID        int64      `json:"plan_id"`
	Trigger       string     `json:"trigger"`
	Status        string     `json:"status"`
	MarketState   string     `json:"market_state"`
	DecisionsJSON string     `json:"decisions_json"`
	TradesJSON    string     `json:"trades_json"`
	RejectsJSON   string     `json:"rejects_json"`
	Error         string     `json:"error"`
	Summary       string     `json:"summary"`
	StartedAt     time.Time  `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
}

// ModeEvent 模式切换审计。
type ModeEvent struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	FromMode  string    `json:"from_mode"`
	ToMode    string    `json:"to_mode"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}
