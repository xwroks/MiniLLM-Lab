package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/loop"
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
)

// validateLLMConfig 校验平台大模型配置：目录/旧版单模型、显式输入完整性、默认模型与预算。
// 所有模型值均由配置页保存，这里不补任何默认值。
func validateLLMConfig(l config.LLMConfig) error {
	if l.Provider != "" && !llm.ValidProvider(l.Provider) {
		return fmt.Errorf("LLM 接口协议无效")
	}
	if l.TimeoutSec != 0 && (l.TimeoutSec < 5 || l.TimeoutSec > 600) {
		return fmt.Errorf("LLM 超时必须在 5–600 秒")
	}
	if l.DailyBudgetUSD < 0 || math.IsNaN(l.DailyBudgetUSD) || math.IsInf(l.DailyBudgetUSD, 0) {
		return fmt.Errorf("LLM 日预算不能为负数或非法值")
	}
	if l.MaxToolRounds < 0 || l.MaxToolRounds > 20 {
		return fmt.Errorf("LLM 单次最大工具轮次必须在 0–20")
	}
	// 单轮硬超时上限 600s（含工具轮次、重试与收口共享预算），须小于 HTTP WriteTimeout 360s 不成立时
	// 仅做配置上限保护；线上推荐 240s，工具阶段预留 45s 收口，保证手动同步执行 /api/me/run-auto 不被提前断开。
	if l.BudgetSeconds < 0 || l.BudgetSeconds > 600 {
		return fmt.Errorf("LLM 单轮决策硬超时必须在 0–600 秒")
	}
	if l.Retry < 0 || l.Retry > 10 {
		return fmt.Errorf("LLM 重试次数必须在 0–10")
	}
	if l.CircuitBreakFails < 0 || l.CircuitBreakFails > 100 {
		return fmt.Errorf("LLM 熔断阈值必须在 0–100")
	}
	if l.CircuitBreakMin < 0 || l.CircuitBreakMin > 1440 {
		return fmt.Errorf("LLM 熔断冷却必须在 0–1440 分钟")
	}
	if math.IsNaN(l.MinSellConfidence) || math.IsInf(l.MinSellConfidence, 0) || l.MinSellConfidence < 0 || l.MinSellConfidence > 1 {
		return fmt.Errorf("LLM 提前退出最低置信度必须在 0–1")
	}
	if l.MaxExtraExits < 0 || l.MaxExtraExits > 5 {
		return fmt.Errorf("LLM 单轮最多额外退出只数必须在 0–5")
	}
	if l.EvolveEnabled {
		if _, err := time.Parse("15:04", l.EvolveTime); err != nil {
			return fmt.Errorf("LLM 进化触发时刻必须为 HH:MM")
		}
	}

	catalogMode := len(l.Models) > 0
	if catalogMode {
		if err := validateLLMModelCatalog(l); err != nil {
			return err
		}
	}

	if l.Enabled {
		if !catalogMode {
			// 旧版单模型字段兼容路径：行为与原校验保持一致。
			if err := loop.ValidateLLMModelConnection(l.Provider, l.BaseURL, l.APIKey, l.ModelDeep); err != nil {
				return fmt.Errorf("启用大模型时%v", err)
			}
			if l.TimeoutSec < 5 || l.TimeoutSec > 600 {
				return fmt.Errorf("启用大模型时超时必须在 5–600 秒")
			}
			if l.DailyBudgetUSD <= 0 {
				return fmt.Errorf("启用大模型时日预算必须大于 0")
			}
		} else {
			models := l.EffectiveModels()
			enabledCount, needSharedBudget := 0, false
			for _, m := range models {
				if !m.Enabled {
					continue
				}
				enabledCount++
				if err := validateEnabledLLMModel(m); err != nil {
					return err
				}
				if m.DailyBudgetUSD <= 0 {
					needSharedBudget = true
				}
			}
			if enabledCount == 0 {
				return fmt.Errorf("启用大模型时必须至少启用一个平台模型")
			}
			if needSharedBudget && l.DailyBudgetUSD <= 0 {
				return fmt.Errorf("启用大模型时：未设置独立日预算的模型需要平台共享日预算大于 0")
			}
			if id := strings.TrimSpace(l.DefaultModelID); id != "" {
				found, enabled := false, false
				for _, m := range models {
					if m.ID == id {
						found = true
						enabled = m.Enabled
						break
					}
				}
				if !found {
					return fmt.Errorf("LLM 默认模型 %s 不在模型目录中", id)
				}
				if !enabled {
					return fmt.Errorf("LLM 默认模型 %s 未启用", id)
				}
			}
			if l.TimeoutSec < 5 || l.TimeoutSec > 600 {
				return fmt.Errorf("启用大模型时超时必须在 5–600 秒")
			}
		}
		if l.Priority != "llm_first" && l.Priority != "rule_only" {
			return fmt.Errorf("启用大模型时必须选择决策优先")
		}
		if l.MaxToolRounds < 1 || l.MaxToolRounds > 20 {
			return fmt.Errorf("启用大模型时单次最大工具轮次必须在 1–20")
		}
		if l.CircuitBreakFails > 0 && l.CircuitBreakMin <= 0 {
			return fmt.Errorf("启用熔断时冷却分钟必须大于 0")
		}
	} else if l.AllowUserOverride {
		// 会员自接模型复用全局超时/轮次/决策优先，必须由配置页明确填写。
		if l.TimeoutSec < 5 || l.TimeoutSec > 600 {
			return fmt.Errorf("允许会员自接模型时超时必须在 5–600 秒")
		}
		if l.MaxToolRounds < 1 || l.MaxToolRounds > 20 {
			return fmt.Errorf("允许会员自接模型时单次最大工具轮次必须在 1–20")
		}
		if l.Priority != "llm_first" && l.Priority != "rule_only" {
			return fmt.Errorf("允许会员自接模型时必须选择决策优先")
		}
	}
	return nil
}

// validateLLMModelCatalog 校验模型目录结构（即使平台总开关关闭也可保存草稿，但启用条目必须完整）。
func validateLLMModelCatalog(l config.LLMConfig) error {
	seen := map[string]bool{}
	for i, m := range l.Models {
		id := strings.TrimSpace(m.ID)
		if !config.ValidLLMModelID(id) {
			return fmt.Errorf("LLM 模型目录第 %d 个模型 id 无效（需 1–32 位字母/数字/下划线/连字符，且不能为 self）", i+1)
		}
		if seen[id] {
			return fmt.Errorf("LLM 模型目录存在重复 id：%s", id)
		}
		seen[id] = true
		if m.Provider != "" && !llm.ValidProvider(m.Provider) {
			return fmt.Errorf("LLM 模型 %s 接口协议无效", id)
		}
		if b := strings.TrimSpace(m.BaseURL); b != "" {
			if err := netguard.ValidateEndpoint(b); err != nil {
				return fmt.Errorf("LLM 模型 %s 的 Base URL 无效: %w", id, err)
			}
		}
		if m.DailyBudgetUSD < 0 || math.IsNaN(m.DailyBudgetUSD) || math.IsInf(m.DailyBudgetUSD, 0) {
			return fmt.Errorf("LLM 模型 %s 的日预算不能为负数或非法值", id)
		}
		if err := llm.ValidateReasoningEffort(m.Provider, m.ModelDeep, m.ReasoningEffort); err != nil {
			return fmt.Errorf("LLM 模型 %s %v", id, err)
		}
		if m.Enabled {
			if err := validateEnabledLLMModel(m); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateEnabledLLMModel(m config.LLMModelConfig) error {
	id := strings.TrimSpace(m.ID)
	if err := loop.ValidateLLMModelConnection(m.Provider, m.BaseURL, m.APIKey, m.ModelDeep); err != nil {
		if strings.Contains(err.Error(), "API Key") {
			return fmt.Errorf("启用 LLM 模型 %s 时%v（修改模型 id 后旧 Key 不会自动迁移，请重新填写）", id, err)
		}
		return fmt.Errorf("启用 LLM 模型 %s 时%v", id, err)
	}
	return nil
}

// validatePersonalLLMModel 与平台模型共用同一套连接/字段校验；会员自建模型额外要求独立日预算。
// 保存其他字段时若模型未启用，仅校验已填写的接口协议，避免禁用草稿被阻断。
func validatePersonalLLMModel(provider, baseURL, apiKey, modelDeep string, dailyBudget float64, enabled bool) error {
	if enabled {
		if err := loop.ValidateLLMModelConnection(provider, baseURL, apiKey, modelDeep); err != nil {
			return err
		}
		if dailyBudget <= 0 {
			return fmt.Errorf("请填写大于 0 的每日预算")
		}
		return nil
	}
	if strings.TrimSpace(provider) != "" && !llm.ValidProvider(provider) {
		return fmt.Errorf("请选择有效的接口协议（openai-compat 或 anthropic）")
	}
	return nil
}

// validatePersonalLLMInferenceParams 校验推理强度是否属于当前模型支持的档位；
// 留空表示按该模型默认推荐档位执行，非法值拒绝。最大输出、温度、Top P 统一由大模型默认值决定。
func validatePersonalLLMInferenceParams(provider, model, effort string) error {
	return llm.ValidateReasoningEffort(provider, model, effort)
}

// effectivePlatformModel 返回当前启用的平台默认模型，且要求协议、地址、Key、模型名完整可用。
func effectivePlatformModel(cfg config.LLMConfig) (config.LLMModelConfig, bool) {
	m, ok := cfg.DefaultPlatformModel()
	if !ok || !loop.PlatformModelReady(cfg, m) {
		return config.LLMModelConfig{}, false
	}
	return m, true
}

// userLLMPayload 返回玩家端 AI 模型设置所需的数据：平台模型、玩家已保存的多个自建模型、
// 当前选择与实际生效状态。平台模型的协议/地址/密钥/内部模型名不下发；自建模型只下发给本人，
// 且不回传 API Key 明文。
func (a *app) userLLMPayload(ul model.UserLLM) map[string]any {
	cfg := a.config()
	selected := strings.TrimSpace(ul.SelectedModelID)
	personal := a.db.ListUserPersonalLLMs(ul.UserID)
	personalReady := func(m model.UserPersonalLLM) bool {
		return loop.PersonalModelReady(cfg.LLM.AllowUserOverride, m)
	}
	personalPayload := make([]map[string]any, 0, len(personal))
	readyPersonal := make([]model.UserPersonalLLM, 0, len(personal))
	for _, m := range personal {
		personalPayload = append(personalPayload, map[string]any{
			"id": m.ID, "name": m.Name, "provider": m.Provider,
			"base_url": m.BaseURL, "model_deep": m.ModelDeep, "has_key": m.HasKey,
			"daily_budget": m.DailyBudget, "web_search": m.WebSearch, "enabled": m.Enabled,
			"reasoning_effort": m.ReasoningEffort,
			"active":           false,
		})
		if personalReady(m) {
			readyPersonal = append(readyPersonal, m)
		}
	}
	markPersonalActive := func(id int64) (string, string, bool) {
		for _, m := range readyPersonal {
			if m.ID == id {
				for i := range personalPayload {
					if fmt.Sprint(personalPayload[i]["id"]) == fmt.Sprint(id) {
						personalPayload[i]["active"] = true
					}
				}
				return model.UserPersonalLLMSelection(m.ID), m.Name, true
			}
		}
		return "", "", false
	}
	defaultM, hasDefault := cfg.LLM.DefaultPlatformModel()
	defaultID, defaultName := "", ""
	if hasDefault {
		defaultID, defaultName = defaultM.ID, defaultM.DisplayName()
	}
	models := make([]map[string]any, 0)
	selectable := cfg.LLM.SelectablePlatformModels()
	for _, m := range selectable {
		models = append(models, map[string]any{
			"id": m.ID, "name": m.DisplayName(), "note": m.Note, "is_default": m.ID == defaultID,
		})
	}
	activeID, activeName, activeSource, selectionValid := "", "", "none", true
	setDefault := func() {
		if hasDefault {
			activeID, activeName, activeSource = defaultID, defaultName, "platform"
		}
	}
	fallbackPersonal := func() {
		if len(readyPersonal) > 0 {
			m := readyPersonal[0]
			activeID, activeName, activeSource = model.UserPersonalLLMSelection(m.ID), m.Name, "user"
		}
	}
	switch {
	case model.IsUserPersonalLLMSelection(selected):
		found := false
		if id, ok := model.UserPersonalLLMID(selected); ok {
			if aid, aname, ok := markPersonalActive(id); ok {
				activeID, activeName, activeSource = aid, aname, "user"
				found = true
			}
		} else if selected == "self" && len(readyPersonal) > 0 {
			m := readyPersonal[0]
			activeID, activeName, activeSource = model.UserPersonalLLMSelection(m.ID), m.Name, "user"
			markPersonalActive(m.ID)
			found = true
		}
		if !found {
			selectionValid = false
			setDefault()
			if activeSource == "none" {
				fallbackPersonal()
			}
		}
	case selected != "":
		found := false
		for _, m := range selectable {
			if m.ID == selected {
				activeID, activeName, activeSource = m.ID, m.DisplayName(), "platform"
				found = true
				break
			}
		}
		if !found {
			selectionValid = false
			setDefault()
			if activeSource == "none" {
				fallbackPersonal()
			}
		}
	default:
		setDefault()
		if activeSource == "none" {
			fallbackPersonal()
		}
	}
	return map[string]any{
		"enabled": ul.Enabled, "provider": ul.Provider, "base_url": ul.BaseURL,
		"model_deep": ul.ModelDeep, "has_key": ul.HasKey,
		"daily_budget": ul.DailyBudget, "web_search": ul.WebSearch,
		"reasoning_effort":  ul.ReasoningEffort,
		"allow_override":    cfg.LLM.AllowUserOverride,
		"selected_model_id": selected,
		"platform_enabled":  cfg.LLM.Enabled,
		"default_model_id":  defaultID, "default_model_name": defaultName,
		"models":          models,
		"personal_models": personalPayload,
		"active_model_id": activeID, "active_model_name": activeName,
		"active_source": activeSource, "selection_valid": selectionValid,
		"own_ready": len(readyPersonal) > 0,
	}
}
