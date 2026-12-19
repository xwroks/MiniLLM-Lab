package store

import "time"

// InteractAIRun 记录交互页大模型调用（问盘面/条件预测）的审计信息。
type InteractAIRun struct {
	UserID           int64
	Code             string
	Kind             string // ask | forecast
	Model            string
	Provider         string
	PromptVersion    string
	InputHash        string
	Source           string // llm | rule | cache
	LatencyMS        int64
	PromptTokens     int
	CompletionTokens int
	ValidationState  string // ok | invalid | error | fallback
	Error            string
	ResultJSON       string
	CreatedAt        time.Time
}

// AddInteractAIRun 写入一条交互页大模型审计记录；调用方失败时忽略错误，避免影响主响应。
func (d *DB) AddInteractAIRun(r InteractAIRun) error {
	at := r.CreatedAt
	if at.IsZero() {
		at = time.Now()
	}
	_, err := d.db.Exec(`INSERT INTO ai_runs
		(record_type,user_id,date,code,kind,model,provider,prompt_version,input_hash,source,latency_ms,prompt_tokens,completion_tokens,validation_state,error,result_json,created_at)
		VALUES ('interact',?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.UserID, at.Format("2006-01-02"), r.Code, r.Kind, r.Model, r.Provider, r.PromptVersion, r.InputHash, r.Source,
		r.LatencyMS, r.PromptTokens, r.CompletionTokens, r.ValidationState, truncateStoreText(r.Error, 500),
		truncateStoreText(r.ResultJSON, 16000), at.Format(time.RFC3339))
	return err
}

func truncateStoreText(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut]
}
