package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
)

var (
	adminPageOnce sync.Once
	adminPageBody []byte
	adminPageGzip []byte
	adminPageETag string
)

func cachedAdminPage() (body, gz []byte, etag string) {
	adminPageOnce.Do(func() {
		adminPageBody = []byte(renderPageTemplate(adminPageHTML))
		sum := sha256.Sum256(adminPageBody)
		adminPageETag = `"` + hex.EncodeToString(sum[:12]) + `"`
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		_, _ = zw.Write(adminPageBody)
		_ = zw.Close()
		adminPageGzip = buf.Bytes()
	})
	return adminPageBody, adminPageGzip, adminPageETag
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		if strings.TrimSpace(strings.SplitN(part, ";", 2)[0]) == "gzip" {
			return true
		}
	}
	return false
}
