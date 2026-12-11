package eligibility

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Requirement 是单项交易能力的准入条件。
type Requirement struct {
	ExperienceDays int     `json:"experience_days"`
	MinAssets20d   float64 `json:"min_assets_20d"`
	RequireQuiz    bool    `json:"require_quiz"`
}

// Policy 是资格策略。策略版本变化会使前端资格提示刷新。
type Policy struct {
	Version             string                 `json:"version"`
	Preset              string                 `json:"preset"`
	ExperienceDays      map[Capability]int     `json:"experience_days"`
	MinAssets20d        map[Capability]float64 `json:"min_assets_20d"`
	RequireQuiz         map[Capability]bool    `json:"require_quiz"`
	DefaultValidDays    int                    `json:"default_valid_days"`
	Strict              bool                   `json:"strict"`
	Note                string                 `json:"note,omitempty"`
}

// DefaultPolicy 游戏默认口径：主板、ETF/LOF 无门槛（0 天 0 资产），
// 创业板 30 天 + 20 日日均 10 万，科创板/北交所 60 天 + 50 万，
// 可转债无资产门槛但必须完成风险确认（对应真实环境的债券适当性/风险揭示书）。
func DefaultPolicy() Policy {
	return Policy{
		Version:          "eligibility-2026.12.2",
		Preset:           "game",
		ExperienceDays:   map[Capability]int{CapMain: 0, CapGEM: 30, CapSTAR: 60, CapBSE: 60, CapETF: 0, CapCB: 0, CapST: 0},
		MinAssets20d:     map[Capability]float64{CapMain: 0, CapGEM: 100000, CapSTAR: 500000, CapBSE: 500000, CapETF: 0, CapCB: 0, CapST: 0},
		RequireQuiz:      map[Capability]bool{CapMain: false, CapGEM: true, CapSTAR: true, CapBSE: true, CapETF: false, CapCB: true, CapST: true},
		DefaultValidDays: 365,
		Strict:           false,
		Note:             "游戏默认口径：主板与 ETF/LOF 默认开通，可转债需风险确认，其余板块按游戏门槛授权。",
	}
}

// StrictPolicy 实盘参考口径：创业板 2 年 + 10 万，科创板/北交所 2 年 + 50 万。
func StrictPolicy() Policy {
	p := DefaultPolicy()
	p.Preset = "strict"
	p.Strict = true
	p.ExperienceDays[CapGEM] = 730
	p.ExperienceDays[CapSTAR] = 730
	p.ExperienceDays[CapBSE] = 730
	p.Note = "实盘参考口径：仅作为准入参考，不构成真实证券开户审核。"
	return p
}

// Normalize 填充缺失字段，保证策略可安全使用。
func (p Policy) Normalize() Policy {
	d := DefaultPolicy()
	if strings.TrimSpace(p.Version) == "" {
		p.Version = d.Version
	}
	if p.Preset == "" {
		p.Preset = d.Preset
	}
	if p.ExperienceDays == nil {
		p.ExperienceDays = map[Capability]int{}
	}
	if p.MinAssets20d == nil {
		p.MinAssets20d = map[Capability]float64{}
	}
	if p.RequireQuiz == nil {
		p.RequireQuiz = map[Capability]bool{}
	}
	for _, c := range []Capability{CapMain, CapGEM, CapSTAR, CapBSE, CapETF, CapCB, CapST} {
		if _, ok := p.ExperienceDays[c]; !ok {
			p.ExperienceDays[c] = d.ExperienceDays[c]
		}
		if _, ok := p.MinAssets20d[c]; !ok {
			p.MinAssets20d[c] = d.MinAssets20d[c]
		}
		if _, ok := p.RequireQuiz[c]; !ok {
			p.RequireQuiz[c] = d.RequireQuiz[c]
		}
	}
	if p.DefaultValidDays <= 0 {
		p.DefaultValidDays = d.DefaultValidDays
	}
	return p
}

// Validate 检查策略是否可执行。
func (p Policy) Validate() error {
	p = p.Normalize()
	if len(strings.TrimSpace(p.Version)) > 64 {
		return fmt.Errorf("策略版本号过长")
	}
	for c, days := range p.ExperienceDays {
		if days < 0 || days > 3650 {
			return fmt.Errorf("%s 交易经验天数超出范围 0-3650", CapabilityLabel(c))
		}
	}
	for c, v := range p.MinAssets20d {
		if v < 0 || v > 1e9 {
			return fmt.Errorf("%s 资产门槛超出范围", CapabilityLabel(c))
		}
	}
	if p.DefaultValidDays < 1 || p.DefaultValidDays > 3650 {
		return fmt.Errorf("默认有效期超出范围 1-3650 天")
	}
	return nil
}

func (p Policy) Requirement(c Capability) Requirement {
	p = p.Normalize()
	return Requirement{
		ExperienceDays: p.ExperienceDays[c],
		MinAssets20d:   p.MinAssets20d[c],
		RequireQuiz:    p.RequireQuiz[c],
	}
}

// DecodePolicy 兼容“空值→默认”“preset=game/strict”和完整 JSON。
func DecodePolicy(raw string) (Policy, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultPolicy(), nil
	}
	var p Policy
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return DefaultPolicy(), fmt.Errorf("策略 JSON 解析失败: %w", err)
	}
	if p.Preset == "strict" && p.ExperienceDays == nil && p.MinAssets20d == nil {
		return StrictPolicy(), nil
	}
	return p.Normalize(), nil
}

// EncodePolicy 序列化策略。
func EncodePolicy(p Policy) string {
	p = p.Normalize()
	b, _ := json.MarshalIndent(p, "", "  ")
	return string(b)
}
