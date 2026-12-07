// Package sourcehealth 提供数据来源的通用连通性探活。
// 只发起有超时、无重定向跟随、响应体限读的 GET 请求，并在 DNS 解析后再次阻止内网地址。
package sourcehealth

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"aiguling/pkg/netguard"
)

// Result 是一次来源探活的结构化结果。
type Result struct {
	OK         bool   `json:"ok"`
	Health     string `json:"health"`
	StatusCode int    `json:"status_code"`
	LatencyMS  int    `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
	ProbedURL  string `json:"probed_url,omitempty"`
	CheckedAt  string `json:"checked_at"`
}

// Probe 对 endpoint（可带 probePath）执行一次 GET 探活。
// 2xx/3xx 为正常；400/401/403/404/405/429 视为端点可达但受限，标记降级；其余为异常。
func Probe(ctx context.Context, endpoint, probePath string) Result {
	res := Result{Health: "unknown", CheckedAt: time.Now().Format("2006-01-02 15:04:05")}
	target, err := BuildURL(endpoint, probePath)
	if err != nil {
		res.Health = "error"
		res.Error = err.Error()
		return res
	}
	res.ProbedURL = target
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		res.Health = "error"
		res.Error = "构造请求失败: " + err.Error()
		return res
	}
	req.Header.Set("User-Agent", "AIguLing-SourceHealth/4.9")
	req.Header.Set("Accept", "*/*")
	start := time.Now()
	resp, err := newClient().Do(req)
	res.LatencyMS = int(time.Since(start).Milliseconds())
	if err != nil {
		res.Health = "error"
		// TCP/TLS 已建立但应用层未在时限内返回响应头，说明端点可达但当前路径受限。
		if strings.Contains(err.Error(), "timeout awaiting response headers") {
			res.Health = "degraded"
		}
		res.Error = clip(err.Error(), 240)
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	res.StatusCode = resp.StatusCode
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 400:
		res.OK = true
		res.Health = "ok"
	case resp.StatusCode == http.StatusBadRequest,
		resp.StatusCode == http.StatusUnauthorized,
		resp.StatusCode == http.StatusForbidden,
		resp.StatusCode == http.StatusNotFound,
		resp.StatusCode == http.StatusMethodNotAllowed,
		resp.StatusCode == http.StatusTooManyRequests:
		res.Health = "degraded"
		res.Error = fmt.Sprintf("HTTP %d（端点可达，但路径或鉴权受限）", resp.StatusCode)
	default:
		res.Health = "error"
		res.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return res
}

// BuildURL 把来源 endpoint 与可选探活路径组合成受 netguard 校验的绝对 URL。
func BuildURL(endpoint, probePath string) (string, error) {
	raw := strings.TrimSpace(endpoint)
	if raw == "" {
		return "", fmt.Errorf("该来源未配置可测试端点")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("端点 URL 无效: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("只允许 http/https 端点")
	}
	if u.Host == "" {
		return "", fmt.Errorf("端点缺少主机名")
	}
	if p := strings.TrimSpace(probePath); p != "" {
		if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
			return "", fmt.Errorf("探活路径必须是相对路径")
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		u.Path = path.Join(u.Path, p)
	}
	target := u.String()
	if err := netguard.ValidateEndpoint(target); err != nil {
		return "", err
	}
	return target, nil
}

func newClient() *http.Client {
	dialer := &net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		// 不使用环境代理，避免代理绕过目标地址校验。
		Proxy:                 nil,
		DialContext:           guardedDial(dialer),
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 5 * time.Second,
		IdleConnTimeout:       15 * time.Second,
	}
	return &http.Client{
		Timeout:   7 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// 不跟随跳转，3xx 仅作为端点可达处理，避免被重定向到内网。
			return http.ErrUseLastResponse
		},
	}
}

func guardedDial(dialer *net.Dialer) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if !netguard.AllowPrivate() {
			host, _, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			for _, ip := range ips {
				if netguard.IsPrivateIP(ip.IP) {
					return nil, fmt.Errorf("目标解析到内网或保留地址 %s", ip.IP)
				}
			}
		}
		return dialer.DialContext(ctx, network, addr)
	}
}

func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= max {
		return s
	}
	return string([]rune(s)[:max]) + "…"
}
