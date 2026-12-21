package config

import "strings"

// 平台模型目录与用户选择约定：
//   - 模型配置全部来自 config.json（管理端配置页输入并保存），代码不内置默认模型。
//   - user_llm.selected_model_id 为空表示使用平台默认模型；"self:<id>" 表示使用用户的某个自建模型
//     （"self" 兼容旧版）；其他值为平台模型目录中的 model.id。user_llm 也不预置任何默认模型值。
const (
	LLMSelectionSelf      = "self"
	LegacyPlatformModelID = "legacy"
)

// LLMModelConfig 平台模型目录中的单个模型配置。
// 凭据与模型标识字段默认全部为空，仅由管理员在配置页显式输入并写入 config.json。
type LLMModelConfig struct {
	ID              string  `json:"id"`
	Name            string  `json:"name,omitempty"`
	Note            string  `json:"note,omitempty"`
	Provider        string  `json:"provider"` // openai-compat / anthropic
	BaseURL         string  `json:"base_url"`
	APIKey          string  `json:"api_key"`
	ModelDeep       string  `json:"model_deep"`
	ReasoningEffort string  `json:"reasoning_effort,omitempty"`
	Enabled         bool    `json:"enabled"`
	UserSelectable  bool    `json:"user_selectable"`
	DailyBudgetUSD  float64 `json:"daily_budget_usd,omitempty"`
}

// DisplayName 返回后台配置的展示名；未填写时退回模型标识或稳定 id，不在代码中预置名称。
func (m LLMModelConfig) DisplayName() string {
	if n := strings.TrimSpace(m.Name); n != "" {
		return n
	}
	if n := strings.TrimSpace(m.ModelDeep); n != "" {
		return n
	}
	return m.ID
}

// EffectiveModels 返回当前生效的模型目录：优先 models；若未配置 models 但旧版单模型字段完整，
// 则把旧版已保存的值视作一个 id 为 legacy 的模型，仅用于兼容旧配置，不注入任何默认值。
func (c LLMConfig) EffectiveModels() []LLMModelConfig {
	if len(c.Models) > 0 {
		return append([]LLMModelConfig(nil), c.Models...)
	}
	if strings.TrimSpace(c.Provider) != "" && strings.TrimSpace(c.BaseURL) != "" &&
		strings.TrimSpace(c.APIKey) != "" && strings.TrimSpace(c.ModelDeep) != "" {
		return []LLMModelConfig{{
			ID: LegacyPlatformModelID, Name: strings.TrimSpace(c.ModelDeep),
			Provider: c.Provider, BaseURL: c.BaseURL, APIKey: c.APIKey, ModelDeep: c.ModelDeep,
			Enabled: c.Enabled, UserSelectable: true,
		}}
	}
	return nil
}

// FindPlatformModel 按 id 查找模型目录中的条目（不区分是否启用）。
func (c LLMConfig) FindPlatformModel(id string) (LLMModelConfig, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return LLMModelConfig{}, false
	}
	for _, m := range c.EffectiveModels() {
		if m.ID == id {
			return m, true
		}
	}
	return LLMModelConfig{}, false
}

// DefaultPlatformModel 返回平台默认模型：default_model_id 命中已启用模型时取它，
// 否则按目录顺序取第一个已启用模型。平台总开关关闭或无启用模型时返回 false。
func (c LLMConfig) DefaultPlatformModel() (LLMModelConfig, bool) {
	if !c.Enabled {
		return LLMModelConfig{}, false
	}
	models := c.EffectiveModels()
	if id := strings.TrimSpace(c.DefaultModelID); id != "" {
		for _, m := range models {
			if m.ID == id && m.Enabled {
				return m, true
			}
		}
	}
	for _, m := range models {
		if m.Enabled {
			return m, true
		}
	}
	return LLMModelConfig{}, false
}

// SelectablePlatformModels 返回允许玩家在设置页选择的平台模型（平台总开关开启且模型启用、允许选择）。
func (c LLMConfig) SelectablePlatformModels() []LLMModelConfig {
	if !c.Enabled {
		return nil
	}
	var out []LLMModelConfig
	for _, m := range c.EffectiveModels() {
		if m.Enabled && m.UserSelectable {
			out = append(out, m)
		}
	}
	return out
}

// ResolvePlatformModel 按用户选择解析平台模型：
//   - selected 为空：使用平台默认模型；
//   - selected 为可选的已启用模型：使用该模型；
//   - 选择失效（被禁用/删除/不再可由用户选择）或 "self"：回退平台默认模型。
//
// source 为 "selected"、"default" 或空；ok=false 表示当前没有可用平台模型。
func (c LLMConfig) ResolvePlatformModel(selected string) (model LLMModelConfig, source string, ok bool) {
	if !c.Enabled {
		return LLMModelConfig{}, "", false
	}
	selected = strings.TrimSpace(selected)
	if selected != "" && selected != LLMSelectionSelf {
		for _, m := range c.EffectiveModels() {
			if m.ID == selected && m.Enabled && m.UserSelectable {
				return m, "selected", true
			}
		}
	}
	m, ok := c.DefaultPlatformModel()
	if !ok {
		return LLMModelConfig{}, "", false
	}
	return m, "default", true
}

// NormalizeLLMForAdmin 返回管理端配置页使用的模型目录视图：旧版单模型字段完整但 models 为空时，
// 将已保存的旧值映射为一条 legacy 目录项，方便管理员在页面中继续编辑；不在代码中补任何字段值。
func NormalizeLLMForAdmin(c Config) Config {
	out := c.Clone()
	if len(out.LLM.Models) == 0 {
		if legacy := out.LLM.EffectiveModels(); len(legacy) == 1 && legacy[0].ID == LegacyPlatformModelID {
			out.LLM.Models = legacy
			if strings.TrimSpace(out.LLM.DefaultModelID) == "" {
				out.LLM.DefaultModelID = LegacyPlatformModelID
			}
		}
	}
	if len(out.LLM.Models) > 0 {
		// 模型目录已接管配置；清空旧单模型字段，避免同一凭据在配置中重复保存。
		// 保存时 mergeConfigSecrets 会按 legacy 模型 id 回填未改动的旧 Key。
		out.LLM.Provider = ""
		out.LLM.BaseURL = ""
		out.LLM.APIKey = ""
		out.LLM.ModelDeep = ""
	}
	return out
}

// ValidLLMModelID 校验模型 id：非空，字母数字开头，仅字母数字/下划线/连字符，长度 1–32，
// 且不能占用保留值 self（用户选择个人模型的标记）。id 是稳定标识，不是模型名/地址默认值。
func ValidLLMModelID(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" || id == LLMSelectionSelf || len(id) > 32 {
		return false
	}
	for i, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			if i == 0 && (r == '_' || r == '-') {
				return false
			}
			continue
		}
		return false
	}
	return true
}
