package model

// ParamAIChange 描述 AI 参数分析给出的一处参数调整。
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
