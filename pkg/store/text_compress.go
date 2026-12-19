package store

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
	"strings"
)

const compressedTextPrefix = "gz:v1:"

// encodeLargeText 对较大的 JSON/原始响应做 gzip+base64 存储压缩；
// 小文本或压缩后反而变大时保持原文，兼容历史未压缩数据。
func encodeLargeText(s string) string {
	if len(s) < 512 || strings.HasPrefix(s, compressedTextPrefix) {
		return s
	}
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return s
	}
	if _, err := w.Write([]byte(s)); err != nil {
		_ = w.Close()
		return s
	}
	if err := w.Close(); err != nil {
		return s
	}
	encoded := compressedTextPrefix + base64.StdEncoding.EncodeToString(buf.Bytes())
	if len(encoded) >= len(s) {
		return s
	}
	return encoded
}

// decodeLargeText 解压 encodeLargeText 写入的文本；普通文本原样返回。
func decodeLargeText(s string) string {
	if !strings.HasPrefix(s, compressedTextPrefix) {
		return s
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(s, compressedTextPrefix))
	if err != nil {
		return s
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return s
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		return s
	}
	return string(out)
}
