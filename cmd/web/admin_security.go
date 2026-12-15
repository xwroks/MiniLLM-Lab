package main

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const adminRequestMaxBytes = 4 << 20

func isSafeHTTPMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

// adminMutationOriginAllowed 拦截同站跨端口/跨站发起的浏览器写请求。
// 浏览器会为表单与 fetch 写请求带上 Origin/Referer/Sec-Fetch-Site；
// 同源管理端页面总是通过；非浏览器客户端 (curl/脚本) 无这些头时保持可用。
func adminMutationOriginAllowed(r *http.Request) bool {
	if site := strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")); site != "" {
		if site != "same-origin" && site != "none" {
			return false
		}
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		return originMatchesAdmin(origin, r)
	}
	if referer := strings.TrimSpace(r.Header.Get("Referer")); referer != "" {
		return originMatchesAdmin(referer, r)
	}
	return true
}

func originMatchesAdmin(raw string, r *http.Request) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	if public := strings.TrimSpace(os.Getenv("AIGULING_ADMIN_PUBLIC_URL")); public != "" {
		if pu, err := url.Parse(public); err == nil && pu.Scheme != "" && pu.Host != "" &&
			strings.EqualFold(u.Scheme, pu.Scheme) && strings.EqualFold(u.Host, pu.Host) {
			return true
		}
	}
	scheme := "http"
	if requestSecure(r) {
		scheme = "https"
	}
	return strings.EqualFold(u.Scheme, scheme) && strings.EqualFold(u.Host, r.Host)
}

func proxyTrusted(remoteIP string) bool {
	raw := strings.TrimSpace(os.Getenv("AIGULING_TRUSTED_PROXIES"))
	if raw == "" {
		return false
	}
	ip := net.ParseIP(strings.TrimSpace(remoteIP))
	if ip == nil {
		return false
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == ';'
	})
	for _, part := range parts {
		if strings.Contains(part, "/") {
			if _, cidr, err := net.ParseCIDR(part); err == nil && cidr.Contains(ip) {
				return true
			}
			continue
		}
		if p := net.ParseIP(part); p != nil && p.Equal(ip) {
			return true
		}
	}
	return false
}

// clientIP 默认只信任 TCP 对端地址；仅当来源在 AIGULING_TRUSTED_PROXIES 中时
// 才解析 X-Forwarded-For，并从右向左跳过可信代理，避免客户端伪造审计 IP。
func clientIP(r *http.Request) string {
	remote := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	if !proxyTrusted(remote) {
		return remote
	}
	forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
	if strings.TrimSpace(forwarded) == "" {
		return remote
	}
	parts := strings.Split(forwarded, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		ip := strings.TrimSpace(parts[i])
		if ip == "" {
			continue
		}
		if host, _, err := net.SplitHostPort(ip); err == nil {
			ip = host
		}
		if !proxyTrusted(ip) {
			return ip
		}
	}
	return remote
}
