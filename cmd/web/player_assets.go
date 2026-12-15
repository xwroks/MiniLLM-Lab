package main

import (
	"bytes"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const (
	playerAssetPrefix   = "/assets/player-"
	playerAssetCSSType  = "text/css; charset=utf-8"
	playerAssetJSType   = "application/javascript; charset=utf-8"
	playerAssetCacheTTL = "public, max-age=31536000, immutable"
)

// playerAssetBlockRE 匹配玩家端渲染页中的内联 style 与 script 块。
// 带属性的 style/script（如已有 src、type=application/json、module 等）保持原样，
// 只抽取当前模板中的标准内联块，避免改变特殊脚本语义。
var playerAssetBlockRE = regexp.MustCompile(`(?is)<style\b([^>]*)>(.*?)</style>|<script\b([^>]*)>(.*?)</script>`)

type playerAsset struct {
	Path        string
	ContentType string
	Body        []byte
	Gzip        []byte
	ETag        string
}

type playerPageBundle struct {
	HTML        []byte
	Gzip        []byte
	ETag        string
	Assets      map[string]*playerAsset
	StylePaths  []string
	ScriptPaths []string
}

func newPlayerAsset(path, contentType string, content []byte) *playerAsset {
	body := append([]byte(nil), content...)
	return &playerAsset{
		Path:        path,
		ContentType: contentType,
		Body:        body,
		Gzip:        gzipPageBytes(body),
		ETag:        strongETag(body),
	}
}

// extractPlayerAssets 将渲染页中的标准内联 style/script 替换为内容哈希外部资源引用，
// 并保持它们在文档中的相对位置与执行顺序。返回的 HTML 不再包含被抽取的内联块。
func extractPlayerAssets(raw []byte) ([]byte, map[string]*playerAsset, []string, []string) {
	matches := playerAssetBlockRE.FindAllSubmatchIndex(raw, -1)
	if len(matches) == 0 {
		return append([]byte(nil), raw...), map[string]*playerAsset{}, nil, nil
	}
	assets := make(map[string]*playerAsset)
	var stylePaths, scriptPaths []string
	var out bytes.Buffer
	out.Grow(len(raw))
	last := 0
	for _, m := range matches {
		out.Write(raw[last:m[0]])
		if m[2] >= 0 { // style 分支：group1 = 属性，group2 = 内容
			attrs := strings.TrimSpace(string(raw[m[2]:m[3]]))
			if attrs != "" {
				out.Write(raw[m[0]:m[1]])
			} else {
				content := raw[m[4]:m[5]]
				path := playerAssetPrefix + playerContentHash(content) + ".css"
				if _, ok := assets[path]; !ok {
					assets[path] = newPlayerAsset(path, playerAssetCSSType, content)
				}
				stylePaths = append(stylePaths, path)
				out.WriteString(`<link rel="stylesheet" href="` + path + `">`)
			}
		} else { // script 分支：group3 = 属性，group4 = 内容
			attrs := strings.TrimSpace(string(raw[m[6]:m[7]]))
			if attrs != "" {
				out.Write(raw[m[0]:m[1]])
			} else {
				content := raw[m[8]:m[9]]
				path := playerAssetPrefix + playerContentHash(content) + ".js"
				if _, ok := assets[path]; !ok {
					assets[path] = newPlayerAsset(path, playerAssetJSType, content)
				}
				scriptPaths = append(scriptPaths, path)
				out.WriteString(`<script src="` + path + `"></script>`)
			}
		}
		last = m[1]
	}
	out.Write(raw[last:])
	return out.Bytes(), assets, stylePaths, scriptPaths
}

func buildPlayerPageBundle(raw []byte) *playerPageBundle {
	html, assets, stylePaths, scriptPaths := extractPlayerAssets(raw)
	return &playerPageBundle{
		HTML:        html,
		Gzip:        gzipPageBytes(html),
		ETag:        strongETag(html),
		Assets:      assets,
		StylePaths:  stylePaths,
		ScriptPaths: scriptPaths,
	}
}

// handlePlayerAsset 提供玩家端内容哈希静态资源；仅注册在玩家端口。
func (a *app) handlePlayerAsset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	bundle := playerPageCache.get(pageHTML)
	asset := bundle.Assets[r.URL.Path]
	if asset == nil {
		http.NotFound(w, r)
		return
	}
	setSecurityHeaders(w)
	w.Header().Set("Content-Type", asset.ContentType)
	w.Header().Set("Cache-Control", playerAssetCacheTTL)
	w.Header().Set("ETag", asset.ETag)
	w.Header().Set("Vary", "Accept-Encoding")
	if etagMatches(r.Header.Get("If-None-Match"), asset.ETag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := asset.Body
	if acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		body = asset.Gzip
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(body)
}
