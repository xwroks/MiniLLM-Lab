package model

import "time"

// User 会员（玩家）
type User struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	Salt         string     `json:"-"`
	Nickname     string     `json:"nickname"`
	Avatar       string     `json:"avatar"`
	Role         string     `json:"role"`       // admin / member
	Status       string     `json:"status"`     // active / disabled
	RiskLevel    string     `json:"risk_level"` // conservative / balanced / aggressive
	CreatedAt    time.Time  `json:"created_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

// UserLLM 会员自接大模型配置
type UserLLM struct {
	UserID      int64     `json:"user_id"`
	Enabled     bool      `json:"enabled"`
	Provider    string    `json:"provider"`
	BaseURL     string    `json:"base_url"`
	APIKey      string    `json:"-"`
	HasKey      bool      `json:"has_key"`
	ModelDeep   string    `json:"model_deep"`
	ModelLight  string    `json:"model_light"`
	DailyBudget float64   `json:"daily_budget"`
	Mode        string    `json:"mode"` // manual / advise / auto
	WebSearch   bool      `json:"web_search"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RankRow 每日排行榜记录
type RankRow struct {
	Date       string  `json:"date"`
	UserID     int64   `json:"user_id"`
	Nickname   string  `json:"nickname"`
	Avatar     string  `json:"avatar"`
	Equity     float64 `json:"equity"`
	PrevEquity float64 `json:"prev_equity"`
	NetFlow    float64 `json:"net_flow"`
	DayPnL     float64 `json:"day_pnl"`
	DayReturn  float64 `json:"day_return"`
	Trades     int     `json:"trades_count"`
	Rank       int     `json:"rank"`
	Abnormal   bool    `json:"abnormal"`
}

// Advice AI 投资建议（advise 模式）
type Advice struct {
	ID           int64          `json:"id"`
	UserID       int64          `json:"user_id"`
	Date         string         `json:"date"`
	Code         string         `json:"code"`
	Name         string         `json:"name"`
	Action       string         `json:"action"` // buy / sell / hold
	Shares       int            `json:"shares"`
	Price        float64        `json:"price"`
	Confidence   float64        `json:"confidence"`
	Thesis       string         `json:"thesis"`
	Risks        string         `json:"risks"`
	Invalidation string         `json:"invalidation"`
	Status       string         `json:"status"` // pending / accepted / rejected / expired
	BatchID      string         `json:"batch_id"`
	Source       string         `json:"source"` // preopen / intraday / manual
	Priority     int            `json:"priority"`
	ExpiresAt    time.Time      `json:"expires_at"`
	Evidence     []string       `json:"evidence,omitempty"`
	Impact       map[string]any `json:"impact,omitempty"`
	DecidedAt    *time.Time     `json:"decided_at,omitempty"`
	ExecutedAt   *time.Time     `json:"executed_at,omitempty"`
	RejectReason string         `json:"reject_reason,omitempty"`
	Eligibility  string         `json:"eligibility,omitempty"` // historical_only：历史记录，当前不可交易
	OutcomePct   float64        `json:"outcome_pct,omitempty"`
	OutcomeState string         `json:"outcome_status,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}

// AITrace LLM 决策流水（可解释性）
type AITrace struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Date        string    `json:"date"`
	Model       string    `json:"model"`
	Mode        string    `json:"mode"`
	Rounds      int       `json:"rounds"`
	ToolCalls   []string  `json:"tool_calls"`
	PromptChars int       `json:"prompt_chars"`
	OutTokens   int       `json:"out_tokens"`
	CostUSD     float64   `json:"cost_usd"`
	LatencyMS   int64     `json:"latency_ms"`
	Fallback    string    `json:"fallback"`
	Summary     string    `json:"summary"`
	RawJSON     string    `json:"raw_json"`
	CreatedAt   time.Time `json:"created_at"`
}

// DailyBar 日线（落地仓库）
type DailyBar struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
	Amount    float64 `json:"amount"`
	AdjFactor float64 `json:"adj_factor"`
	Source    string  `json:"source"`
}

// StockMeta 证券主数据
type StockMeta struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Board    string  `json:"board"`     // main / gem / star / bse
	LimitPct float64 `json:"limit_pct"` // 0.10 / 0.20 / 0.30 / 0.05
	IsST     bool    `json:"is_st"`
	Status   string  `json:"status"` // normal / suspended / delisted
}

// CorporateAction 公司行为
type CorporateAction struct {
	Code         string  `json:"code"`
	ExDate       string  `json:"ex_date"`
	Type         string  `json:"type"` // dividend / split
	CashPerShare float64 `json:"cash_per_share"`
	ShareRatio   float64 `json:"share_ratio"` // 10送X → X/10
}

// SystemLog 运行日志（失败分类存储）
type SystemLog struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Category  string `json:"category"`
	Level     string `json:"level"`
	Source    string `json:"source"`
	Message   string `json:"message"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}
