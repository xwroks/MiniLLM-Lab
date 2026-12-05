package llm

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/netguard"
)

// Client LLM 客户端（OpenAI 兼容 + Anthropic）
type Client struct {
	Provider  string
	BaseURL   string
	APIKey    string
	Model     string
	Timeout   time.Duration
	MaxTokens int
	client    *http.Client
	budget    *Budget
	SessionID string
}

// Budget 日预算控制
type Budget struct {
	DailyLimitUSD float64
	SpentToday    float64
	Day           string
}

func NewBudget(limit float64) *Budget {
	return &Budget{DailyLimitUSD: limit, Day: time.Now().Format("2006-01-02")}
}

func (b *Budget) ResetDay() {
	today := time.Now().Format("2006-01-02")
	if b.Day != today {
		b.Day = today
		b.SpentToday = 0
	}
}

func (b *Budget) CanSpend(usd float64) bool {
	b.ResetDay()
	if b.DailyLimitUSD <= 0 {
		return true
	}
	return b.SpentToday+usd <= b.DailyLimitUSD
}

func (b *Budget) Spend(usd float64) { b.SpentToday += usd }

func newSessionID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// isOpenCode OpenCode Go/Zen 网关要求会话头与自有 User-Agent
func (c *Client) isOpenCode() bool {
	return strings.Contains(strings.ToLower(c.BaseURL), "opencode.ai")
}

func (c *Client) applyProviderHeaders(req *http.Request) {
	if c.isOpenCode() {
		id := c.SessionID
		if id == "" {
			id = newSessionID()
			c.SessionID = id
		}
		req.Header.Set("x-opencode-session", id)
		req.Header.Set("User-Agent", "AI股灵/3.0")
	}
}

func NewClient(provider, baseURL, apiKey, model string, timeoutSec int, budget *Budget) *Client {
	return &Client{
		Provider: provider, BaseURL: baseURL, APIKey: apiKey, Model: model,
		Timeout:   time.Duration(timeoutSec) * time.Second,
		MaxTokens: 8192,
		client:    &http.Client{Timeout: time.Duration(timeoutSec) * time.Second},
		budget:    budget,
		SessionID: newSessionID(),
	}
}

// ChatCompletion 发送聊天补全请求
func (c *Client) ChatCompletion(systemPrompt, userPrompt string) (string, error) {
	if c.Provider == "anthropic" {
		return c.anthropicChat(systemPrompt, userPrompt)
	}
	return c.openAIChat(systemPrompt, userPrompt)
}

func (c *Client) openAIChat(system, user string) (string, error) {
	url := c.BaseURL + "/chat/completions"
	body := map[string]any{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": 0.3,
	}
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	c.applyProviderHeaders(req)
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respData, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("LLM API %d: %s", resp.StatusCode, string(respData))
	}
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("empty response")
	}
	// 估算费用（简化：$0.001/1K tokens）
	cost := float64(result.Usage.PromptTokens+result.Usage.CompletionTokens) / 1000 * 0.001
	c.budget.Spend(cost)
	return result.Choices[0].Message.Content, nil
}

func (c *Client) anthropicChat(system, user string) (string, error) {
	url := c.BaseURL + "/v1/messages"
	body := map[string]any{
		"model": c.Model, "system": system, "max_tokens": 2048,
		"messages": []map[string]string{{"role": "user", "content": user}},
	}
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	c.applyProviderHeaders(req)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respData, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("Anthropic API %d: %s", resp.StatusCode, string(respData))
	}
	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	json.Unmarshal(respData, &result)
	if len(result.Content) == 0 {
		return "", fmt.Errorf("empty response")
	}
	return result.Content[0].Text, nil
}

// Budget 返回预算控制器
func (c *Client) Budget() *Budget { return c.budget }
