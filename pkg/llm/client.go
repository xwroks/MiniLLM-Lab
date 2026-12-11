package llm

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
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
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	dialer := &net.Dialer{Timeout: 12 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   12 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &Client{
		Provider: provider, BaseURL: baseURL, APIKey: apiKey, Model: model,
		Timeout:   time.Duration(timeoutSec) * time.Second,
		MaxTokens: 8192,
		client:    &http.Client{Timeout: time.Duration(timeoutSec) * time.Second, Transport: transport},
		budget:    budget,
		SessionID: newSessionID(),
	}
}

// doRetry 对幂等的 LLM HTTP 调用做一次瞬时网络错误重试。
// TLS 握手超时、连接重置和短时超时常见于跨境线路，不应直接触发规则引擎降级。
func (c *Client) doRetry(req *http.Request, body []byte) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		r := req.Clone(req.Context())
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(body)), nil
		}
		resp, err := c.client.Do(r)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if attempt == 1 || req.Context().Err() != nil || !retryableNetworkError(err) {
			return nil, err
		}
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(600 * time.Millisecond):
		}
	}
	return nil, lastErr
}

func retryableNetworkError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, fatal := range []string{"context canceled", "context deadline exceeded", "x509:", "certificate", "unknown authority"} {
		if strings.Contains(msg, fatal) {
			return false
		}
	}
	for _, transient := range []string{
		"tls handshake timeout", "i/o timeout", "timeout",
		"connection reset by peer", "broken pipe", "unexpected eof", "eof",
		"server closed", "goaway", "connection refused",
	} {
		if strings.Contains(msg, transient) {
			return true
		}
	}
	return false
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
	resp, err := c.doRetry(req, data)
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
	resp, err := c.doRetry(req, data)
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
