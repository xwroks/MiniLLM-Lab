package llm

import (
	"strings"

	"aiguling/pkg/reasoning"
)

// ReasoningProfiles 返回各模型家族支持的推理强度档位定义（供配置页动态渲染下拉框）。
func ReasoningProfiles() []reasoning.Spec {
	return reasoning.Profiles()
}

// ReasoningSpecFor 按协议与模型名称识别该模型支持的推理强度档位。
func ReasoningSpecFor(provider, model string) reasoning.Spec {
	return reasoning.SpecFor(provider, model)
}

// ValidateReasoningEffort 校验推理强度是否为当前模型支持的档位。
func ValidateReasoningEffort(provider, model, effort string) error {
	return reasoning.Validate(provider, model, effort)
}

func (c *Client) modelSpec() reasoning.Spec {
	return reasoning.SpecFor(c.Provider, c.Model)
}

func (c *Client) isMiniMaxM4() bool {
	return c.modelSpec().Key == "minimax-m4"
}

func (c *Client) isClaudeThinkingModel() bool {
	return c.modelSpec().Key == "claude"
}

func (c *Client) isDeepSeekEffortModel() bool {
	return c.modelSpec().Key == "deepseek"
}

func (c *Client) isGLMEffortModel() bool {
	return c.modelSpec().Key == "glm5"
}

func (c *Client) isOpenAIReasoningModel() (bool, string) {
	spec := c.modelSpec()
	if spec.Key == "openai-xhigh" || spec.Key == "openai-high" {
		return true, spec.Default
	}
	return false, ""
}

// reasoningLevel 返回当前模型实际生效的推理强度档位。
// 留空或历史非法值回退到该模型的默认推荐档位（最高档）。
func (c *Client) reasoningLevel() string {
	spec := reasoning.SpecFor(c.Provider, c.Model)
	v := strings.ToLower(strings.TrimSpace(c.ReasoningEffort))
	if v == "" {
		return spec.Default
	}
	if reasoning.HasOption(spec, v) {
		return v
	}
	return spec.Default
}

// openAIReasoningEffort 返回 OpenAI 兼容接口的 reasoning_effort 值。
// DeepSeek / GLM / OpenAI 推理模型分别使用各自实际支持的档位值。
func (c *Client) openAIReasoningEffort() string {
	switch c.modelSpec().Key {
	case "deepseek", "glm5", "openai-xhigh", "openai-high":
		return c.reasoningLevel()
	}
	return ""
}

// miniMaxEffort 返回 MiniMax-M4 的 output_config.effort 值。
func (c *Client) miniMaxEffort() string {
	return c.reasoningLevel()
}

// anthropicThinkingBudget 返回 Claude 扩展思考预算（tokens）。
func (c *Client) anthropicThinkingBudget() int {
	switch c.reasoningLevel() {
	case "low":
		return 1024
	case "medium":
		return 4096
	default:
		return 8192
	}
}
