package loop

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strings"

	"aiguling/pkg/model"
)

// experimentVariant 返回执行择价 A/B 实验分组：limit=实验组（限价低吸）/ market=对照组（市价基准）。
// 分桶按 FNV-1a(uid|experiment_id)%100 稳定计算，同一用户在同一实验内不会逐轮漂移。
func experimentVariant(uid int64, expID string, pct int) (string, int) {
	expID = strings.TrimSpace(expID)
	if expID == "" || pct <= 0 {
		return "", -1
	}
	if pct > 100 {
		pct = 100
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(fmt.Sprintf("%d|%s", uid, expID)))
	bucket := int(h.Sum32() % 100)
	if bucket < pct {
		return "limit", bucket
	}
	return "market", bucket
}

// riskSnapshotJSON 序列化下单时的执行择价快照，写入 orders.risk_json，供成交质量复盘读取。
func riskSnapshotJSON(d model.Decision) string {
	snap := map[string]any{
		"signal_price": d.Price,
		"order_type":   d.OrderType,
	}
	if d.LimitPrice > 0 {
		snap["limit_price"] = d.LimitPrice
	}
	if d.Stop > 0 {
		snap["stop"] = d.Stop
	}
	if d.Target > 0 {
		snap["target"] = d.Target
	}
	if d.EntryLow > 0 {
		snap["entry_low"] = d.EntryLow
	}
	if d.EntryHigh > 0 {
		snap["entry_high"] = d.EntryHigh
	}
	if d.ATR > 0 {
		snap["atr"] = d.ATR
	}
	if d.ExperimentID != "" {
		snap["experiment_id"] = d.ExperimentID
		snap["variant"] = d.Variant
		snap["bucket"] = d.Bucket
	}
	if d.ExecPolicy != "" {
		snap["policy_version"] = d.ExecPolicy
		snap["tier"] = d.ExecTier
		snap["urgency"] = d.Urgency
		if d.ExecConfidence > 0 {
			snap["confidence"] = d.ExecConfidence
		} else if d.Confidence > 0 {
			snap["confidence"] = d.Confidence
		}
		if d.OriginalLimit > 0 {
			snap["original_limit"] = d.OriginalLimit
		}
		if d.LimitPrice > 0 {
			snap["new_limit"] = d.LimitPrice
		}
		snap["step_no"] = d.StepNo
		if d.MaxSteps > 0 {
			snap["max_steps"] = d.MaxSteps
		}
		if d.ConcessionATR != 0 {
			snap["concession_atr"] = d.ConcessionATR
		}
		if d.ReasonCode != "" {
			snap["reason_code"] = d.ReasonCode
		}
		if d.CostBasis > 0 {
			snap["cost_basis"] = d.CostBasis
		}
		if d.Target > 0 {
			snap["target"] = d.Target
		}
		if d.Stop > 0 {
			snap["stop"] = d.Stop
		}
		if d.QuoteTS != "" {
			snap["quote_ts"] = d.QuoteTS
		}
	}
	b, err := json.Marshal(snap)
	if err != nil {
		return ""
	}
	return string(b)
}

// execSnapshot 是 riskJSON 的反序列化视图（挂单对账与复盘共用口径）。
type execSnapshot struct {
	SignalPrice  float64 `json:"signal_price"`
	OrderType    string  `json:"order_type"`
	LimitPrice   float64 `json:"limit_price"`
	Stop         float64 `json:"stop"`
	Target       float64 `json:"target"`
	EntryLow     float64 `json:"entry_low"`
	EntryHigh    float64 `json:"entry_high"`
	ATR          float64 `json:"atr"`
	ExperimentID string  `json:"experiment_id"`
	Variant      string  `json:"variant"`
	Bucket       int     `json:"bucket"`
	// 执行策略层留痕（AI 自主操盘规范 v1.0）
	PolicyVersion string  `json:"policy_version,omitempty"`
	Tier          string  `json:"tier,omitempty"`
	Urgency       int     `json:"urgency,omitempty"`
	Confidence    float64 `json:"confidence,omitempty"`
	OriginalLimit float64 `json:"original_limit,omitempty"`
	NewLimit      float64 `json:"new_limit,omitempty"`
	StepNo        int     `json:"step_no,omitempty"`
	MaxSteps      int     `json:"max_steps,omitempty"`
	ConcessionATR float64 `json:"concession_atr,omitempty"`
	CostBasis     float64 `json:"cost_basis,omitempty"`
	ReasonCode    string  `json:"reason_code,omitempty"`
	QuoteTS       string  `json:"quote_ts,omitempty"`
}

func parseExecSnapshot(raw string) execSnapshot {
	var s execSnapshot
	if strings.TrimSpace(raw) == "" {
		return s
	}
	_ = json.Unmarshal([]byte(raw), &s)
	return s
}
