package llm

import "strings"

// reasoningLevel 归一化用户选择的推理强度；留空/非法值按「最高档」处理。
func (c *Client) reasoningLevel() string {
	switch strings.ToLower(strings.TrimSpace(c.ReasoningEffort)) {
	case "low", "medium", "high":
		return strings.ToLower(strings.TrimSpace(c.ReasoningEffort))
	default:
		return "high"
	}
}

func modelKey(c *Client) string {
	return strings.ToLower(strings.TrimSpace(c.Model))
}

// isMiniMaxM4 判断是否 MiniMax-M4（官方或经 Anthropic 兼容网关接入）：
// M4 默认开启 thinking 且无法关闭，用 output_config.effort 控制档位（low/medium/high/xhigh/max），
// 不识别 Anthropic 的 thinking.budget_tokens，也不接受 reasoning_effort。
func (c *Client) isMiniMaxM4() bool {
	m := modelKey(c)
	return strings.Contains(m, "minimax") && strings.Contains(m, "m4")
}

// isClaudeThinkingModel 判断是否为支持扩展思考的 Claude 模型（3.7 及 4 系以后）。
func (c *Client) isClaudeThinkingModel() bool {
	m := modelKey(c)
	if !strings.Contains(m, "claude") {
		return false
	}
	for _, old := range []string{"claude-3-", "claude-2", "claude-instant", "claude-1"} {
		if strings.Contains(m, old) {
			return false
		}
	}
	return true
}

// isDeepSeekEffortModel DeepSeek V4 / Flash 系支持 reasoning_effort：none/low/high/max（high 为常规默认，max 为最高档）。
func (c *Client) isDeepSeekEffortModel() bool {
	m := modelKey(c)
	return strings.Contains(m, "deepseek") && (strings.Contains(m, "v4") || strings.Contains(m, "flash"))
}

// isGLMEffortModel GLM-5 系支持 reasoning_effort：low/high/max。
func (c *Client) isGLMEffortModel() bool {
	m := modelKey(c)
	return strings.Contains(m, "glm-5") || strings.Contains(m, "glm5")
}

// isOpenAIReasoningModel 判断 OpenAI 推理模型及其支持的最高档位。
// o 系与 GPT-5/5.1 支持到 high；GPT-5.2+ / codex-max 支持到 xhigh；GPT-6/5.6 的 max 仅 Responses API 可用，此处仍用 xhigh。
func (c *Client) isOpenAIReasoningModel() (bool, string) {
	m := modelKey(c)
	switch {
	case strings.Contains(m, "gpt-5.2") || strings.Contains(m, "gpt-5.4") || strings.Contains(m, "gpt-5.5") ||
		strings.Contains(m, "gpt-5.6") || strings.Contains(m, "gpt-6") || strings.Contains(m, "codex-max"):
		return true, "xhigh"
	case strings.Contains(m, "gpt-5"):
		return true, "high"
	case strings.Contains(m, "o1") || strings.Contains(m, "o3") || strings.Contains(m, "o4"):
		return true, "high"
	default:
		return false, ""
	}
}

// openAIReasoningEffort 返回 OpenAI 兼容协议实际下发的 reasoning_effort；
// 空串表示该模型不支持/未识别此参数，保持不传，避免触发 400。
func (c *Client) openAIReasoningEffort() string {
	level := c.reasoningLevel()
	if c.isDeepSeekEffortModel() || c.isGLMEffortModel() {
		switch level {
		case "low":
			return "low"
		case "medium":
			return "high"
		default:
			return "max"
		}
	}
	if ok, highest := c.isOpenAIReasoningModel(); ok {
		if level == "high" {
			return highest
		}
		return level
	}
	return ""
}

// miniMaxEffort 返回 MiniMax-M4 的 output_config.effort；最高档为 max。
func (c *Client) miniMaxEffort() string {
	switch c.reasoningLevel() {
	case "low":
		return "low"
	case "medium":
		return "medium"
	default:
		return "max"
	}
}

// anthropicThinkingBudget 返回 Claude 扩展思考预算；默认最高档 high。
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