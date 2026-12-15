package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
)

// playerContentHash 返回内容前 12 字节的 SHA-256 十六进制摘要，用于资源文件名与 ETag。
func playerContentHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:12])
}

func strongETag(body []byte) string {
	return `"` + playerContentHash(body) + `"`
}

func gzipPageBytes(body []byte) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write(body)
	_ = zw.Close()
	return buf.Bytes()
}

func etagMatches(header, etag string) bool {
	return strings.TrimSpace(header) != "" && strings.Contains(header, etag)
}

// cachedPlayerPage 缓存一次渲染、资产抽取和压缩后的玩家端页面与外部资源。
type cachedPlayerPage struct {
	once   sync.Once
	bundle *playerPageBundle
}

func (c *cachedPlayerPage) get(tpl string) *playerPageBundle {
	c.once.Do(func() {
		raw := []byte(renderPageTemplate(tpl))
		c.bundle = buildPlayerPageBundle(raw)
	})
	return c.bundle
}

var playerPageCache cachedPlayerPage
