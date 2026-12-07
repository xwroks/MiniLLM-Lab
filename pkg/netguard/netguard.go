// Package netguard 提供出站 URL 与响应体大小限制，降低 SSRF 与内存耗尽风险。
package netguard

import (
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
)

// MaxBody 是外部 HTTP 响应体的默认上限（8 MiB）。
const MaxBody int64 = 8 << 20

// ReadBody 最多读取 max 字节；超限返回错误而不是静默截断。
func ReadBody(r io.Reader, max int64) ([]byte, error) {
	if max <= 0 {
		max = MaxBody
	}
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("响应体超过 %d 字节上限", max)
	}
	return b, nil
}

// AllowPrivate 报告是否显式允许访问内网/回环地址（本地模型调试用）。
func AllowPrivate() bool {
	return strings.EqualFold(os.Getenv("AIGULING_ALLOW_PRIVATE_EGRESS"), "1")
}

// ValidateEndpoint 校验用户可配置的 HTTP 端点，阻止 file/gopher、内网与云元数据地址。
func ValidateEndpoint(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL 无效: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("只允许 http/https 端点")
	}
	if u.User != nil {
		return fmt.Errorf("URL 不允许携带用户信息")
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return fmt.Errorf("URL 缺少主机名")
	}
	if AllowPrivate() {
		return nil
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return fmt.Errorf("不允许访问本机或内网地址")
	}
	if ip := net.ParseIP(host); ip != nil && IsPrivateIP(ip) {
		return fmt.Errorf("不允许访问内网或保留地址")
	}
	return nil
}

// IsPrivateIP 报告 IP 是否属于回环、内网、链路本地、未指定或 CGNAT 地址。
// 供探活客户端在 DNS 解析后再次校验，避免域名解析到内网地址绕过字面量检查。
func IsPrivateIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	// 云元数据常用 169.254.169.254，已被 LinkLocal 覆盖；再挡 CGNAT。
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
		return true
	}
	return false
}
