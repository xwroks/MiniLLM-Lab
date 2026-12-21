package loop

import (
	"fmt"
	"strings"

	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
	"aiguling/pkg/webinfo"
)

// modelKeyMissing 把空值和下发用的掩码都视为“未配置真实密钥”。
func modelKeyMissing(v string) bool {
	v = strings.TrimSpace(v)
	return v == "" || v == "******"
}

// ValidateLLMModelConnection 校验单个可调用模型的公共字段（平台模型与用户自建模型共用）。
// 只校验连接与模型必填项；预算、启用状态由调用方按各自语义补充。
func ValidateLLMModelConnection(provider, baseURL, apiKey, modelDeep string) error {
	if !llm.ValidProvider(provider) {
		return fmt.Errorf("接口协议无效")
	}
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		return fmt.Errorf("Base URL 不能为空")
	}
	if err := netguard.ValidateEndpoint(baseURL); err != nil {
		return fmt.Errorf("Base URL 无效: %w", err)
	}
	if modelKeyMissing(apiKey) {
		return fmt.Errorf("API Key 不能为空")
	}
	if strings.TrimSpace(modelDeep) == "" {
		return fmt.Errorf("模型名称不能为空")
	}
	return nil
}

// PlatformModelReady 平台模型是否具备可调用配置（平台启用 + 模型启用 + 字段完整）。
func PlatformModelReady(cfg config.LLMConfig, m config.LLMModelConfig) bool {
	return cfg.Enabled && m.Enabled && llm.ValidProvider(m.Provider) &&
		!modelKeyMissing(m.APIKey) && strings.TrimSpace(m.BaseURL) != "" && strings.TrimSpace(m.ModelDeep) != ""
}

// PersonalModelReady 会员自建模型是否具备可调用配置（平台允许覆盖 + 模型启用 + 字段完整）。
func PersonalModelReady(allowOverride bool, m model.UserPersonalLLM) bool {
	return allowOverride && m.Enabled && llm.ValidProvider(m.Provider) &&
		!modelKeyMissing(m.APIKey) && strings.TrimSpace(m.BaseURL) != "" && strings.TrimSpace(m.ModelDeep) != ""
}

// LegacyUserModelReady 旧版单模型配置是否具备可调用配置（平台允许覆盖 + 启用 + 字段完整）。
func LegacyUserModelReady(allowOverride bool, ul model.UserLLM) bool {
	return allowOverride && ul.Enabled && llm.ValidProvider(ul.Provider) &&
		!modelKeyMissing(ul.APIKey) && strings.TrimSpace(ul.BaseURL) != "" && strings.TrimSpace(ul.ModelDeep) != ""
}

// newLLMClient 统一构造 LLM 客户端；平台模型、历史单模型与会员自建模型都经由此处，
// 保证调用代码、超时与预算作用域完全一致。
func newLLMClient(cfg config.LLMConfig, provider, baseURL, apiKey, modelDeep string, budget *llm.Budget) *llm.Client {
	return llm.NewClient(provider, baseURL, apiKey, modelDeep, cfg.TimeoutSec, budget)
}

// newPlatformClient 按平台模型配置构造客户端（含独立/共享预算作用域）。
func newPlatformClient(cfg config.LLMConfig, m config.LLMModelConfig, platformBudget *llm.Budget) *llm.Client {
	c := newLLMClient(cfg, m.Provider, m.BaseURL, m.APIKey, m.ModelDeep, platformModelBudget(m, platformBudget, cfg.DailyBudgetUSD))
	c.ReasoningEffort = strings.ToLower(strings.TrimSpace(m.ReasoningEffort))
	return c
}

// newPersonalClient 按会员自建模型配置构造客户端（用户预算作用域）。
func newPersonalClient(cfg config.LLMConfig, ul model.UserLLM) *llm.Client {
	budget := llm.NewScopedBudget(fmt.Sprintf("user:%d", ul.UserID), ul.DailyBudget)
	c := newLLMClient(cfg, ul.Provider, ul.BaseURL, ul.APIKey, ul.ModelDeep, budget)
	c.ReasoningEffort = strings.ToLower(strings.TrimSpace(ul.ReasoningEffort))
	return c
}

// cloneLLMClientWithTimeout 在全局超时热更新时重建客户端，保留原配置、推理强度、预算与 SessionID。
func cloneLLMClientWithTimeout(c *llm.Client, timeoutSec int) *llm.Client {
	if c == nil {
		return nil
	}
	next := newLLMClient(config.LLMConfig{TimeoutSec: timeoutSec}, c.Provider, c.BaseURL, c.APIKey, c.Model, c.Budget())
	next.ReasoningEffort = c.ReasoningEffort
	next.SessionID = c.SessionID
	return next
}

// LLMResolution 描述一次用户 LLM 解析结果：实际使用的模型、来源与预算。
// 用户选择来自 user_llm.selected_model_id：
//   - ""：优先平台默认模型；
//   - "self"：优先用户自接模型（须 allow_user_override 且配置完整）；
//   - 其它：平台模型目录中的 id（须启用且 user_selectable）。
//
// 选择失效（管理员禁用/删除模型）时回退平台默认模型；平台无可用模型时再尝试用户自接模型，
// 仍不可用则返回空，由调用方降级到本地规则引擎。
type LLMResolution struct {
	Client    *llm.Client
	Search    webinfo.Searcher
	FromUser  bool
	ModelID   string
	ModelName string
	Selected  string
	Source    string // user / platform / none
}

// platformModelBudget 返回平台模型预算：模型配置了独立日预算则使用
// platform_model:<id> 持久化作用域，否则复用平台共享预算（platform 作用域）。
func platformModelBudget(m config.LLMModelConfig, platformBudget *llm.Budget, globalLimit float64) *llm.Budget {
	if m.DailyBudgetUSD > 0 {
		return llm.NewScopedBudget("platform_model:"+m.ID, m.DailyBudgetUSD)
	}
	if platformBudget != nil {
		return platformBudget
	}
	return llm.NewScopedBudget("platform", globalLimit)
}

// ResolveLLM 按配置与用户选择解析当前应使用的 LLM 客户端。
func ResolveLLM(cfg config.Config, ul model.UserLLM, platformBudget *llm.Budget) LLMResolution {
	selected := strings.TrimSpace(ul.SelectedModelID)
	res := LLMResolution{Selected: selected, Source: "none"}
	searchFor := func() webinfo.Searcher {
		if ul.WebSearch {
			return webinfo.New(cfg.WebSearch)
		}
		return nil
	}
	ownReady := LegacyUserModelReady(cfg.LLM.AllowUserOverride, ul)
	buildOwn := func() bool {
		if !ownReady {
			return false
		}
		res.Client = newPersonalClient(cfg.LLM, ul)
		res.Search = searchFor()
		res.FromUser = true
		res.Source = "user"
		res.ModelID = ul.PersonalModelID
		if strings.TrimSpace(res.ModelID) == "" {
			res.ModelID = config.LLMSelectionSelf
		}
		res.ModelName = strings.TrimSpace(ul.PersonalModelName)
		if res.ModelName == "" {
			res.ModelName = ul.ModelDeep
		}
		return true
	}
	buildPlatform := func(m config.LLMModelConfig) bool {
		if !PlatformModelReady(cfg.LLM, m) {
			return false
		}
		res.Client = newPlatformClient(cfg.LLM, m, platformBudget)
		res.Search = searchFor()
		res.FromUser = false
		res.Source = "platform"
		res.ModelID = m.ID
		res.ModelName = m.DisplayName()
		return true
	}

	if model.IsUserPersonalLLMSelection(selected) {
		if buildOwn() {
			return res
		}
	}
	if selected != "" && !model.IsUserPersonalLLMSelection(selected) {
		if m, ok := cfg.LLM.FindPlatformModel(selected); ok && cfg.LLM.Enabled && m.Enabled && m.UserSelectable {
			if buildPlatform(m) {
				return res
			}
		}
	}
	// 空选择、或所选平台模型已失效：使用平台默认模型。
	if m, ok := cfg.LLM.DefaultPlatformModel(); ok {
		if buildPlatform(m) {
			return res
		}
	}
	// 兼容旧行为：平台未启用/无可用模型时，已配置且允许的自接模型仍可使用。
	if buildOwn() {
		return res
	}
	return LLMResolution{Selected: selected, Source: "none"}
}
