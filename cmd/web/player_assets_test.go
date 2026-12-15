package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var playerAssetPathRE = regexp.MustCompile(`^/assets/player-[0-9a-f]{24}\.(css|js)$`)

func TestPlayerPageAssetsExtractInlineBlocks(t *testing.T) {
	raw := renderPageTemplate(pageHTML)
	bundle := buildPlayerPageBundle([]byte(raw))
	if got := len(bundle.StylePaths); got != 1 {
		t.Fatalf("CSS 资产数量=%d，want 1", got)
	}
	if got := len(bundle.ScriptPaths); got != 3 {
		t.Fatalf("JS 资产数量=%d，want 3（head 加载器、主脚本、UIKIT）", got)
	}
	if got := len(bundle.Assets); got != 4 {
		t.Fatalf("资产总数=%d，want 4", got)
	}
	for path, asset := range bundle.Assets {
		if !playerAssetPathRE.MatchString(path) {
			t.Fatalf("非法资产路径：%s", path)
		}
		if len(asset.Body) == 0 || len(asset.Gzip) == 0 {
			t.Fatalf("资产 %s 内容为空", path)
		}
		if asset.ETag != strongETag(asset.Body) {
			t.Fatalf("资产 %s ETag 不匹配", path)
		}
	}

	html := string(bundle.HTML)
	if len(bundle.HTML) >= len(raw)/2 {
		t.Fatalf("外部化后 HTML 仍过大：%d / %d", len(bundle.HTML), len(raw))
	}
	if strings.Contains(html, "<style>") {
		t.Fatal("HTML 仍保留内联 style 块")
	}
	scriptTagRE := regexp.MustCompile(`(?is)<script\b([^>]*)>`)
	scriptTags := scriptTagRE.FindAllStringSubmatch(html, -1)
	if len(scriptTags) != 3 {
		t.Fatalf("HTML script 标签数量=%d，want 3", len(scriptTags))
	}
	for _, m := range scriptTags {
		if !strings.Contains(m[1], `src="`) {
			t.Fatalf("HTML 存在未外部化的内联脚本：%s", m[0])
		}
	}
	if got := strings.Count(html, `<link rel="stylesheet" href="`+bundle.StylePaths[0]+`">`); got != 1 {
		t.Fatalf("样式引用数量=%d，want 1", got)
	}

	// 执行顺序与位置：加载器脚本在 head 内且位于样式链接之前；主脚本与 UIKIT 在 body 之后。
	loaderPos := strings.Index(html, `src="`+bundle.ScriptPaths[0]+`"`)
	linkPos := strings.Index(html, `href="`+bundle.StylePaths[0]+`"`)
	headEnd := strings.Index(html, "</head>")
	bodyPos := strings.Index(html, "<body")
	mainPos := strings.Index(html, `src="`+bundle.ScriptPaths[1]+`"`)
	uikitPos := strings.Index(html, `src="`+bundle.ScriptPaths[2]+`"`)
	if loaderPos < 0 || linkPos < 0 || mainPos < 0 || uikitPos < 0 {
		t.Fatal("HTML 缺少部分资产引用")
	}
	if loaderPos > linkPos || linkPos > headEnd || loaderPos > headEnd {
		t.Fatalf("head 资源顺序异常：loader=%d link=%d headEnd=%d", loaderPos, linkPos, headEnd)
	}
	if mainPos < bodyPos || uikitPos < mainPos {
		t.Fatalf("body 脚本顺序异常：body=%d main=%d uikit=%d", bodyPos, mainPos, uikitPos)
	}

	css := bundle.Assets[bundle.StylePaths[0]].Body
	loaderJS := bundle.Assets[bundle.ScriptPaths[0]].Body
	mainJS := bundle.Assets[bundle.ScriptPaths[1]].Body
	uikitJS := bundle.Assets[bundle.ScriptPaths[2]].Body
	for name, tc := range map[string]struct {
		body []byte
		want []string
	}{
		"css":    {css, []string{":root{", ".home-pulse-grid", "--bg0:#05080f", "#plMask", "页面数据加载遮罩"}},
		"loader": {loaderJS, []string{"window.PL", "pl-boot", "attempt < 3", "id = 'plMask'"}},
		"main":   {mainJS, []string{"async function enter(){", "async function doLogin(){", "var S = {"}},
		"uikit":  {uikitJS, []string{"__uiTableFitInit", "function numericLike("}},
	} {
		for _, want := range tc.want {
			if !strings.Contains(string(tc.body), want) {
				t.Fatalf("%s 资产缺少 %q", name, want)
			}
		}
	}
}

func TestExtractPlayerAssetsPreservesAttributedBlocks(t *testing.T) {
	raw := []byte(`<html><head><style>.a{color:red}</style>` +
		`<script src="/existing.js"></script>` +
		`<script type="application/json">{"a":1}</script>` +
		`</head><body><script>var a=1;</script></body></html>`)
	html, assets, styles, scripts := extractPlayerAssets(raw)
	if len(styles) != 1 || len(scripts) != 1 || len(assets) != 2 {
		t.Fatalf("styles=%d scripts=%d assets=%d，want 1/1/2", len(styles), len(scripts), len(assets))
	}
	out := string(html)
	for _, keep := range []string{`<script src="/existing.js"></script>`, `<script type="application/json">{"a":1}</script>`} {
		if !strings.Contains(out, keep) {
			t.Fatalf("带属性脚本不应被改写，缺少：%s", keep)
		}
	}
	if strings.Contains(out, "var a=1;") || strings.Contains(out, ".a{color:red}") {
		t.Fatal("标准内联块应被外部化")
	}
}

func TestPlayerAssetEndpointServesImmutableGzipAnd304(t *testing.T) {
	bundle := playerPageCache.get(pageHTML)
	css := bundle.Assets[bundle.StylePaths[0]]
	js := bundle.Assets[bundle.ScriptPaths[0]]
	a := &app{}

	// CSS：gzip + immutable + ETag。
	req := httptest.NewRequest(http.MethodGet, css.Path+"?v=1", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	a.handlePlayerAsset(rec, req)
	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("CSS status=%d", res.StatusCode)
	}
	if got := res.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/css") {
		t.Fatalf("CSS Content-Type=%q", got)
	}
	if got := res.Header.Get("Cache-Control"); got != playerAssetCacheTTL {
		t.Fatalf("CSS Cache-Control=%q", got)
	}
	if got := res.Header.Get("ETag"); got != css.ETag {
		t.Fatalf("CSS ETag=%q, want %q", got, css.ETag)
	}
	if got := res.Header.Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("CSS Content-Encoding=%q", got)
	}
	zr, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	gotCSS, err := io.ReadAll(zr)
	_ = zr.Close()
	if err != nil {
		t.Fatalf("read gzip: %v", err)
	}
	if string(gotCSS) != string(css.Body) {
		t.Fatal("CSS gzip 内容与资产正文不一致")
	}

	// JS：无 gzip 时返回原文与 Content-Length；条件请求返回 304。
	req = httptest.NewRequest(http.MethodGet, js.Path, nil)
	rec = httptest.NewRecorder()
	a.handlePlayerAsset(rec, req)
	res = rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("JS status=%d", res.StatusCode)
	}
	if got := res.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/javascript") {
		t.Fatalf("JS Content-Type=%q", got)
	}
	body, _ := io.ReadAll(res.Body)
	if string(body) != string(js.Body) {
		t.Fatal("JS 正文不一致")
	}
	if got := res.Header.Get("Content-Length"); got != strconv.Itoa(len(js.Body)) {
		t.Fatalf("JS Content-Length=%q", got)
	}

	req = httptest.NewRequest(http.MethodGet, js.Path, nil)
	req.Header.Set("If-None-Match", js.ETag)
	rec = httptest.NewRecorder()
	a.handlePlayerAsset(rec, req)
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("asset conditional status=%d body=%d", rec.Code, rec.Body.Len())
	}
	if strings.TrimSpace(rec.Header().Get("ETag")) != js.ETag {
		t.Fatal("asset 304 must retain ETag")
	}

	// HEAD、未知路径与方法限制。
	req = httptest.NewRequest(http.MethodHead, js.Path, nil)
	rec = httptest.NewRecorder()
	a.handlePlayerAsset(rec, req)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD status=%d body=%d", rec.Code, rec.Body.Len())
	}
	rec = httptest.NewRecorder()
	a.handlePlayerAsset(rec, httptest.NewRequest(http.MethodGet, "/assets/player-000000000000000000000000.js", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown asset status=%d, want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	a.handlePlayerAsset(rec, httptest.NewRequest(http.MethodPost, js.Path, nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST asset status=%d, want 405", rec.Code)
	}
}
