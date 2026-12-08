package model

// Entitlement 是用户某项交易能力的授权记录。
// 资格内核只读取此表；自动评估结果不会每天写回，避免资产波动导致权限闪烁。
type Entitlement struct {
	UserID     int64  `json:"user_id"`
	Capability string `json:"capability"`
	Status     string `json:"status"`
	Source     string `json:"source"`
	ValidFrom  string `json:"valid_from,omitempty"`
	ValidUntil string `json:"valid_until,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Evidence   string `json:"evidence,omitempty"`
	GrantedBy  int64  `json:"granted_by,omitempty"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// EligibilityEvent 是资格授予、撤销、申请、策略变更的审计流水。
type EligibilityEvent struct {
	ID           int64  `json:"id"`
	UserID       int64  `json:"user_id"`
	Capability   string `json:"capability"`
	Action       string `json:"action"`
	BeforeStatus string `json:"before_status,omitempty"`
	AfterStatus  string `json:"after_status,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Operator     string `json:"operator,omitempty"`
	SnapshotJSON string `json:"snapshot_json,omitempty"`
	CreatedAt    string `json:"created_at"`
}
