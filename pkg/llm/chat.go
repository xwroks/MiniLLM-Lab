package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"aiguling/pkg/netguard"
)

// Tool 工具定义（JSON Schema）
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema"`
}

// ToolCall 模型返回的工具调用
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Message 对话消息
type Message struct {
	Role       string     `json:"role"` // system / user / assistant / tool
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

// Usage token 消耗
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

// ChatResult 一次模型返回
type ChatResult struct {
	Content    string
	ToolCalls  []ToolCall
	Usage      Usage
	Raw        string
	StopReason string
}

// maxTokens 返回输出上限，避免推理型模型在 thinking 阶段耗尽预算后返回空 JSON。
func (c *Client) maxTokens() int {
	if c.MaxTokens > 0 {
		return c.MaxTokens
	}
	return 8192
}

// anthropicRequestLimits 计算 max_tokens 与扩展思考配置；开启思考时保证 max_tokens 大于 budget_tokens。
func (c *Client) anthropicRequestLimits() (int, map[string]any) {
	maxTokens := c.maxTokens()
	if c.isMiniMaxM4() || !c.isClaudeThinkingModel() {
		return maxTokens, nil
	}
	budget := c.anthropicThinkingBudget()
	if budget <= 0 {
		return maxTokens, nil
	}
	if maxTokens <= budget {
		maxTokens = budget + 1024
	}
	return maxTokens, map[string]any{"type": "enabled", "budget_tokens": budget}
}

// applyOpenAIParams 仅写入该模型支持的推理强度；温度、Top P、最大输出与不支持的字段均不传，使用模型默认值。
func (c *Client) applyOpenAIParams(body map[string]any) {
	if e := c.openAIReasoningEffort(); e != "" {
		body["reasoning_effort"] = e
	}
}

// applyAnthropicParams 写入 Anthropic 协议推理参数：MiniMax-M4 用 output_config.effort，Claude 用 thinking。
// 温度、Top P 不传，使用大模型自身默认值。
func (c *Client) applyAnthropicParams(body map[string]any, thinking map[string]any) {
	if c.isMiniMaxM4() {
		body["output_config"] = map[string]any{"effort": c.miniMaxEffort()}
		return
	}
	if thinking != nil {
		body["thinking"] = thinking
	}
}

func (c *Client) requestOutputLimit() int {
	if strings.EqualFold(c.Provider, "anthropic") {
		n, _ := c.anthropicRequestLimits()
		return n
	}
	return c.maxTokens()
}

// approxTokenCount 按字符类型粗略估算 token：ASCII 约 4 字符/token，CJK 等宽字符约 1 字符/token。
// 只用于调用前的保守预留；最终费用始终按服务端返回的真实 usage 结算。
func approxTokenCount(s string) int {
	ascii, wide := 0, 0
	for _, r := range s {
		if r < 128 {
			ascii++
		} else {
			wide++
		}
	}
	return (ascii+3)/4 + wide
}

const (
	chatPromptOverheadTokens  = 16
	chatMessageOverheadTokens = 8
	chatToolOverheadTokens    = 12
)

func estimateChatPromptTokens(system, user string) int {
	return approxTokenCount(system) + approxTokenCount(user) + chatPromptOverheadTokens
}

func estimateToolsPromptTokens(system string, msgs []Message, tools []Tool) int {
	total := approxTokenCount(system) + chatPromptOverheadTokens*2
	for _, m := range msgs {
		total += chatMessageOverheadTokens + approxTokenCount(m.Role) + approxTokenCount(m.Content) +
			approxTokenCount(m.Name) + approxTokenCount(m.ToolCallID)
		for _, tc := range m.ToolCalls {
			total += chatToolOverheadTokens + approxTokenCount(tc.Name) + approxTokenCount(tc.Arguments)
		}
	}
	if len(tools) > 0 {
		if data, err := json.Marshal(tools); err == nil {
			total += approxTokenCount(string(data)) + len(tools)*chatMessageOverheadTokens
		} else {
			for _, t := range tools {
				total += chatToolOverheadTokens + approxTokenCount(t.Name) + approxTokenCount(t.Description) + 32
			}
		}
	}
	return total
}

// ChatWithTools 支持函数调用的对话（OpenAI 兼容 / Anthropic）
func (c *Client) ChatWithTools(ctx context.Context, system string, msgs []Message, tools []Tool) (*ChatResult, error) {
	res, err := c.reserveBudget(estimateToolsPromptTokens(system, msgs, tools), c.requestOutputLimit())
	if err != nil {
		return nil, err
	}
	settled := false
	defer func() {
		if res != nil && !settled {
			res.Release()
		}
	}()
	var result *ChatResult
	if strings.EqualFold(c.Provider, "anthropic") {
		result, err = c.anthropicTools(ctx, system, msgs, tools)
	} else {
		result, err = c.openAITools(ctx, system, msgs, tools)
	}
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, fmt.Errorf("empty response")
	}
	settleReservation(res, result.Usage)
	settled = true
	return result, nil
}

func (c *Client) openAITools(ctx context.Context, system string, msgs []Message, tools []Tool) (*ChatResult, error) {
	type oaMsg struct {
		Role      string `json:"role"`
		Content   string `json:"content"`
		ToolCalls []struct {
			ID       string `json:"id"`
			Type     string `json:"type"`
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls,omitempty"`
		ToolCallID string `json:"tool_call_id,omitempty"`
	}
	out := make([]oaMsg, 0, len(msgs)+1)
	out = append(out, oaMsg{Role: "system", Content: system})
	for _, m := range msgs {
		om := oaMsg{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			om.ToolCalls = append(om.ToolCalls, struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			}{ID: tc.ID, Type: "function", Function: struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			}{Name: tc.Name, Arguments: tc.Arguments}})
		}
		out = append(out, om)
	}
	body := map[string]any{
		"model":    c.Model,
		"messages": out,
	}
	c.applyOpenAIParams(body)
	if len(tools) > 0 {
		defs := make([]map[string]any, 0, len(tools))
		for _, t := range tools {
			defs = append(defs, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name": t.Name, "description": t.Description, "parameters": t.Schema,
				},
			})
		}
		body["tools"] = defs
		body["tool_choice"] = "auto"
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimSuffix(c.BaseURL, "/")+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	c.applyProviderHeaders(req)
	resp, err := c.doRetry(req, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("LLM API %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage Usage `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("empty response")
	}
	r := &ChatResult{Content: parsed.Choices[0].Message.Content, Usage: parsed.Usage, Raw: string(raw), StopReason: parsed.Choices[0].FinishReason}
	for _, tc := range parsed.Choices[0].Message.ToolCalls {
		r.ToolCalls = append(r.ToolCalls, ToolCall{ID: tc.ID, Name: tc.Function.Name, Arguments: tc.Function.Arguments})
	}
	return r, nil
}

func (c *Client) anthropicTools(ctx context.Context, system string, msgs []Message, tools []Tool) (*ChatResult, error) {
	type block map[string]any
	var conv []map[string]any
	for _, m := range msgs {
		switch m.Role {
		case "assistant":
			var blocks []block
			if m.Content != "" {
				blocks = append(blocks, block{"type": "text", "text": m.Content})
			}
			for _, tc := range m.ToolCalls {
				var input any = map[string]any{}
				_ = json.Unmarshal([]byte(tc.Arguments), &input)
				blocks = append(blocks, block{"type": "tool_use", "id": tc.ID, "name": tc.Name, "input": input})
			}
			conv = append(conv, map[string]any{"role": "assistant", "content": blocks})
		case "tool":
			conv = append(conv, map[string]any{"role": "user", "content": []block{
				{"type": "tool_result", "tool_use_id": m.ToolCallID, "content": m.Content},
			}})
		default:
			conv = append(conv, map[string]any{"role": "user", "content": m.Content})
		}
	}
	maxTokens, thinking := c.anthropicRequestLimits()
	body := map[string]any{"model": c.Model, "system": system, "max_tokens": maxTokens, "messages": conv}
	c.applyAnthropicParams(body, thinking)
	if len(tools) > 0 {
		defs := make([]map[string]any, 0, len(tools))
		for _, t := range tools {
			defs = append(defs, map[string]any{"name": t.Name, "description": t.Description, "input_schema": t.Schema})
		}
		body["tools"] = defs
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimSuffix(c.BaseURL, "/")+"/v1/messages", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	c.applyProviderHeaders(req)
	resp, err := c.doRetry(req, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Anthropic API %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var parsed struct {
		Content []struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		StopReason string `json:"stop_reason"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	r := &ChatResult{Raw: string(raw), StopReason: parsed.StopReason}
	for _, b := range parsed.Content {
		switch b.Type {
		case "text":
			r.Content += b.Text
		case "tool_use":
			r.ToolCalls = append(r.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Arguments: string(b.Input)})
		}
	}
	r.Usage = Usage{PromptTokens: parsed.Usage.InputTokens, CompletionTokens: parsed.Usage.OutputTokens}
	return r, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
