package notify

import (
	"aiguling/pkg/config"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

// Service 简报推送服务（微信/飞书/邮件）
type Service struct {
	cfg config.NotifyConfig
}

func New(cfg config.NotifyConfig) *Service {
	return &Service{cfg: cfg}
}

// ChannelResult 单渠道推送结果
type ChannelResult struct {
	Channel string
	Err     error
}

// Send 发送简报到所有已配置通道
func (s *Service) Send(title, content string) []error {
	results := s.SendWithDetail(title, content)
	var errs []error
	for _, r := range results {
		if r.Err != nil {
			errs = append(errs, r.Err)
		}
	}
	return errs
}

// SendWithDetail 返回各渠道逐一结果（供测试/日志）
func (s *Service) SendWithDetail(title, content string) []ChannelResult {
	results := []ChannelResult{}
	if !s.cfg.Enabled {
		return results
	}
	if s.cfg.Wechat.WebhookURL != "" {
		err := s.sendWechat(title, content)
		results = append(results, ChannelResult{"wechat", err})
	}
	if s.cfg.Feishu.WebhookURL != "" {
		err := s.sendFeishu(title, content)
		results = append(results, ChannelResult{"feishu", err})
	}
	if s.cfg.Email.SMTPHost != "" && s.cfg.Email.To != "" {
		err := s.sendEmail(title, content)
		results = append(results, ChannelResult{"email", err})
	}
	return results
}

func (s *Service) sendWechat(title, content string) error {
	body := map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]string{"content": "### " + title + "\n" + content},
	}
	return postJSON(s.cfg.Wechat.WebhookURL, body)
}

func (s *Service) sendFeishu(title, content string) error {
	body := map[string]any{
		"msg_type": "text",
		"content":  map[string]string{"text": title + "\n" + content},
	}
	return postJSON(s.cfg.Feishu.WebhookURL, body)
}

func (s *Service) sendEmail(title, content string) error {
	e := s.cfg.Email
	auth := smtp.PlainAuth("", e.Username, e.Password, e.SMTPHost)
	addr := fmt.Sprintf("%s:%d", e.SMTPHost, e.SMTPPort)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		e.From, e.To, title, content)
	return smtp.SendMail(addr, auth, e.From, strings.Split(e.To, ","), []byte(msg))
}

func postJSON(url string, body any) error {
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}
