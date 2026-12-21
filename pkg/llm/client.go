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
	// 输出上限仅作为 Anthropic 协议必填 max_tokens 的内部默认值；OpenAI 兼容协议不传 max_tokens，
	// 温度、Top P 也不再下发，全部交由大模型自身默认值决定。推理强度仍通过 ReasoningEffort 下发。
	ReasoningEffort string
	client          *http.Client
	// streamClient 专用于 SSE 流式调用：不设整段响应超时（长推理/工具流会超过普通请求超时），
	// 仅限制首包等待时间；流内空闲超时由 readAnthropicSSE 的空闲计时器负责。
	streamClient      *http.Client
	StreamIdleTimeout time.Duration
	budget            *Budget
	SessionID         string
}

const (
	defaultStreamHeaderTimeout = 45 * time.Second
	defaultStreamIdleTimeout   = 20 * time.Second
)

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
	if timeoutSec < 0 {
		timeoutSec = 0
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
	streamTransport := transport.Clone()
	streamTransport.ResponseHeaderTimeout = defaultStreamHeaderTimeout
	return &Client{
		Provider: provider, BaseURL: baseURL, APIKey: apiKey, Model: model,
		Timeout:           time.Duration(timeoutSec) * time.Second,
		MaxTokens:         8192,
		client:            &http.Client{Timeout: time.Duration(timeoutSec) * time.Second, Transport: transport},
		streamClient:      &http.Client{Transport: streamTransport},
		StreamIdleTimeout: defaultStreamIdleTimeout,
		budget:            budget,
		SessionID:         newSessionID(),
	}
}

// doRetry 对幂等的 LLM HTTP 调用做一次瞬时网络错误重试。
// TLS 握手超时、连接重置和短时超时常见于跨境线路，不应直接触发规则引擎降级。
func (c *Client) doRetry(req *http.Request, body []byte) (*http.Response, error) {
	return c.doRetryWith(c.client, req, body)
}

// doStreamRetry 与 doRetry 相同，但使用无整段超时的 streamClient（首包由 Transport 限制）。
func (c *Client) doStreamRetry(req *http.Request, body []byte) (*http.Response, error) {
	client := c.streamClient
	if client == nil {
		client = c.client
	}
	return c.doRetryWith(client, req, body)
}

func (c *Client) doRetryWith(client *http.Client, req *http.Request, body []byte) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		r := req.Clone(req.Context())
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(body)), nil
		}
		resp, err := client.Do(r)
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
	outputLimit := c.maxTokens()
	if c.Provider == "anthropic" {
		outputLimit, _ = c.anthropicRequestLimits()
	}
	res, err := c.reserveBudget(estimateChatPromptTokens(systemPrompt, userPrompt), outputLimit)
	if err != nil {
		return "", err
	}
	settled := false
	defer func() {
		if res != nil && !settled {
			res.Release()
		}
	}()
	var content string
	var usage Usage
	if c.Provider == "anthropic" {
		content, usage, err = c.anthropicChat(systemPrompt, userPrompt)
	} else {
		content, usage, err = c.openAIChat(systemPrompt, userPrompt)
	}
	if err != nil {
		return "", err
	}
	settleReservation(res, usage)
	settled = true
	return content, nil
}

func (c *Client) openAIChat(system, user string) (string, Usage, error) {
	url := c.BaseURL + "/chat/completions"
	body := map[string]any{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	c.applyOpenAIParams(body)
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	c.applyProviderHeaders(req)
	resp, err := c.doRetry(req, data)
	if err != nil {
		return "", Usage{}, err
	}
	defer resp.Body.Close()
	respData, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return "", Usage{}, fmt.Errorf("LLM API %d: %s", resp.StatusCode, string(respData))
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
		return "", Usage{}, err
	}
	if len(result.Choices) == 0 {
		return "", Usage{}, fmt.Errorf("empty response")
	}
	usage := Usage{PromptTokens: result.Usage.PromptTokens, CompletionTokens: result.Usage.CompletionTokens}
	return result.Choices[0].Message.Content, usage, nil
}

func (c *Client) anthropicChat(system, user string) (string, Usage, error) {
	url := c.BaseURL + "/v1/messages"
	maxTokens, thinking := c.anthropicRequestLimits()
	body := map[string]any{
		"model": c.Model, "system": system, "max_tokens": maxTokens,
		"messages": []map[string]string{{"role": "user", "content": user}},
	}
	c.applyAnthropicParams(body, thinking)
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	c.applyProviderHeaders(req)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := c.doRetry(req, data)
	if err != nil {
		return "", Usage{}, err
	}
	defer resp.Body.Close()
	respData, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return "", Usage{}, fmt.Errorf("Anthropic API %d: %s", resp.StatusCode, string(respData))
	}
	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	json.Unmarshal(respData, &result)
	if len(result.Content) == 0 {
		return "", Usage{}, fmt.Errorf("empty response")
	}
	usage := Usage{PromptTokens: result.Usage.InputTokens, CompletionTokens: result.Usage.OutputTokens}
	return result.Content[0].Text, usage, nil
}

// Budget 返回预算控制器
func (c *Client) Budget() *Budget { return c.budget }
