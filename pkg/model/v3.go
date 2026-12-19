package model

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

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
	UserID      int64   `json:"user_id"`
	Enabled     bool    `json:"enabled"`
	Provider    string  `json:"provider"`
	BaseURL     string  `json:"base_url"`
	APIKey      string  `json:"-"`
	HasKey      bool    `json:"has_key"`
	ModelDeep   string  `json:"model_deep"`
	DailyBudget float64 `json:"daily_budget"`
	Mode        string  `json:"mode"` // advise / auto
	WebSearch   bool    `json:"web_search"`
	// SelectedModelID 用户选择的模型：空串=平台默认；self:<id>=指定自建模型；
	// self=旧版“我的模型”兼容值；其它为平台模型目录 id。
	// 仅保存玩家选择偏好，不包含任何模型配置/凭据；模型目录与参数由管理端配置页写入 config.json。
	SelectedModelID string `json:"selected_model_id"`
	// ReasoningEffort 为可选推理强度（low/medium/high；留空按最高档自动适配模型）；
	// MaxTokens/Temperature/TopP 为历史字段，仅为兼容数据库保留，不再参与配置与下发。
	ReasoningEffort string   `json:"reasoning_effort,omitempty"`
	MaxTokens       int      `json:"max_tokens,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
	TopP            *float64 `json:"top_p,omitempty"`
	// PersonalModelID/Name 是当前选中（或可回退）的成员自建模型元数据，供运行时解析与展示。
	PersonalModelID   string    `json:"personal_model_id,omitempty"`
	PersonalModelName string    `json:"personal_model_name,omitempty"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// UserPersonalLLM 会员自建的单个模型配置；一个用户可保存多个，并从中选择一个使用。
type UserPersonalLLM struct {
	ID          int64   `json:"id"`
	UserID      int64   `json:"user_id"`
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`
	BaseURL     string  `json:"base_url"`
	APIKey      string  `json:"-"`
	HasKey      bool    `json:"has_key"`
	ModelDeep   string  `json:"model_deep"`
	DailyBudget float64 `json:"daily_budget"`
	WebSearch   bool    `json:"web_search"`
	Enabled     bool    `json:"enabled"`
	// ReasoningEffort 为可选推理强度（low/medium/high；留空按最高档自动适配模型）；
	// MaxTokens/Temperature/TopP 为历史字段，仅为兼容数据库保留，不再参与配置与下发。
	ReasoningEffort string    `json:"reasoning_effort,omitempty"`
	MaxTokens       int       `json:"max_tokens,omitempty"`
	Temperature     *float64  `json:"temperature,omitempty"`
	TopP            *float64  `json:"top_p,omitempty"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// UserPersonalLLMSelection 生成玩家自建模型的选择值（稳定 id，而非模型名）。
func UserPersonalLLMSelection(id int64) string {
	return fmt.Sprintf("self:%d", id)
}

// IsUserPersonalLLMSelection 判断选择值是否指向玩家自建模型（含旧版 self 兼容值）。
func IsUserPersonalLLMSelection(selected string) bool {
	selected = strings.TrimSpace(selected)
	return selected == "self" || strings.HasPrefix(selected, "self:")
}

// UserPersonalLLMID 解析 self:<id>；"self" 返回 0,false（表示旧版默认个人模型选择）。
func UserPersonalLLMID(selected string) (int64, bool) {
	selected = strings.TrimSpace(selected)
	if !strings.HasPrefix(selected, "self:") {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(selected, "self:"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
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
	Source       string         `json:"source"` // preopen / intraday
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

// ReviewRejection 记录 LLM 复核决定被护栏拒绝的明细（W1-07 落库到 ai_traces.review_rejects_json）。
type ReviewRejection struct {
	Code       string  `json:"code"`
	Action     string  `json:"action"`
	Confidence float64 `json:"confidence"`
	Reason     string  `json:"reason"`
	Text       string  `json:"text,omitempty"`
}

// AITrace LLM 决策流水（可解释性）
type AITrace struct {
	ID            int64             `json:"id"`
	UserID        int64             `json:"user_id"`
	Date          string            `json:"date"`
	Model         string            `json:"model"`
	Mode          string            `json:"mode"`
	Rounds        int               `json:"rounds"`
	ToolCalls     []string          `json:"tool_calls"`
	PromptChars   int               `json:"prompt_chars"`
	OutTokens     int               `json:"out_tokens"`
	CostUSD       float64           `json:"cost_usd"`
	LatencyMS     int64             `json:"latency_ms"`
	Fallback      string            `json:"fallback"`
	Summary       string            `json:"summary"`
	RawJSON       string            `json:"raw_json"`
	PromptVersion string            `json:"prompt_version,omitempty"`
	PromptHash    string            `json:"prompt_hash,omitempty"`
	ReviewRejects []ReviewRejection `json:"review_rejects,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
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
