package model

// ParamAIChange 描述 AI 参数体检给出的一处参数调整。
type ParamAIChange struct {
	Field         string `json:"field"`
	Label         string `json:"label"`
	Current       any    `json:"current"`
	Suggested     any    `json:"suggested"`
	CurrentText   string `json:"current_text"`
	SuggestedText string `json:"suggested_text"`
	Direction     string `json:"direction"` // up / down / change
	Reason        string `json:"reason,omitempty"`
}

// ParamAIDecision 是用户最近一次“参数AI自主决策”体检结果。
// Enabled 控制每日自动体检；Status: never / ok / need_change / error。
// Suggested 是完整的一套授权参数；Changes 仅列出达到显著阈值的差异。
type ParamAIDecision struct {
	UserID          int64           `json:"user_id,omitempty"`
	Enabled         bool            `json:"enabled"`
	LastAnalyzedDay string          `json:"last_analyzed_day,omitempty"`
	LastAnalyzedAt  string          `json:"last_analyzed_at,omitempty"`
	NextAnalyzeAt   string          `json:"next_analyze_at,omitempty"`
	Status          string          `json:"status"`
	Source          string          `json:"source,omitempty"` // llm / rules_fallback
	Model           string          `json:"model,omitempty"`
	Summary         string          `json:"summary,omitempty"`
	Reasons         []string        `json:"reasons"`
	Changes         []ParamAIChange `json:"changes"`
	Suggested       *Mandate        `json:"suggested,omitempty"`
	Metrics         map[string]any  `json:"metrics,omitempty"`
	CurrentVersion  int             `json:"current_version"`
	AppliedVersion  int             `json:"applied_version,omitempty"`
	AppliedAt       string          `json:"applied_at,omitempty"`
	Outdated        bool            `json:"outdated,omitempty"` // 当前授权版本已异于分析时版本（仅接口返回）
	UpdatedAt       string          `json:"updated_at,omitempty"`
}
