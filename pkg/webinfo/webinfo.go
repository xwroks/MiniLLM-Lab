// Package webinfo 提供互联网实时信息检索，供 LLM 决策使用。
// 支持 builtin（财经门户抓取，无需 Key）与 tavily/serper/bocha/bing 等外部检索。
package webinfo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/netguard"

	"aiguling/pkg/config"
)

// Result 检索结果
type Result struct {
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Snippet     string    `json:"snippet"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"published_at"`
	Trusted     bool      `json:"trusted"`
}

// Searcher 检索接口
type Searcher interface {
	Search(ctx context.Context, query string) ([]Result, error)
	Name() string
}

// New 按配置创建检索器
func New(cfg config.WebSearchConfig) Searcher {
	switch strings.ToLower(cfg.Provider) {
	case "tavily":
		return &tavilySearcher{cfg: cfg}
	case "serper":
		return &serperSearcher{cfg: cfg}
	case "bocha":
		return &bochaSearcher{cfg: cfg}
	default:
		return &builtinSearcher{cfg: cfg}
	}
}

func httpClient(sec int) *http.Client {
	if sec <= 0 {
		sec = 20
	}
	return &http.Client{Timeout: time.Duration(sec) * time.Second}
}

// ---------------- builtin：新浪财经滚动 + 东财搜索 ----------------

type builtinSearcher struct{ cfg config.WebSearchConfig }

func (b *builtinSearcher) Name() string { return "builtin" }

func (b *builtinSearcher) Search(ctx context.Context, query string) ([]Result, error) {
	var all []Result
	if rs, err := b.sinaRoll(ctx); err == nil {
		all = append(all, rs...)
	}
	if rs, err := b.eastmoneySearch(ctx, query); err == nil {
		all = append(all, rs...)
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("builtin 检索无结果")
	}
	return all, nil
}

func (b *builtinSearcher) sinaRoll(ctx context.Context) ([]Result, error) {
	u := "https://feed.mix.sina.com.cn/api/roll/get?pageid=153&lid=2516&num=50&page=1"
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := httpClient(b.cfg.TimeoutSec).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	var parsed struct {
		Result struct {
			Data []struct {
				Title     string `json:"title"`
				URL       string `json:"url"`
				Intro     string `json:"intro"`
				Ctime     string `json:"ctime"`
				MediaName string `json:"media_name"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]Result, 0, len(parsed.Result.Data))
	for _, d := range parsed.Result.Data {
		ts, _ := time.Parse("2006-01-02 15:04:05", d.Ctime)
		if ts.IsZero() {
			ts, _ = time.Parse("2006-01-02", d.Ctime)
		}
		src := d.MediaName
		if src == "" {
			src = "新浪财经"
		}
		out = append(out, Result{Title: d.Title, URL: d.URL, Snippet: d.Intro, Source: src, PublishedAt: ts})
	}
	return out, nil
}

func (b *builtinSearcher) eastmoneySearch(ctx context.Context, query string) ([]Result, error) {
	param := map[string]any{
		"uid": "", "keyword": query,
		"type": []string{"cmsArticleWebOld"}, "client": "web", "clientType": "web", "clientVersion": "curr",
		"param": map[string]any{"cmsArticleWebOld": map[string]any{"searchScope": "default", "sort": "time", "pageIndex": 1, "pageSize": 10}},
	}
	pj, _ := json.Marshal(param)
	u := "https://search-api-web.eastmoney.com/search/jsonp?cb=x&param=" + url.QueryEscape(string(pj))
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Referer", "https://so.eastmoney.com/")
	resp, err := httpClient(b.cfg.TimeoutSec).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	s := string(raw)
	i, j := strings.Index(s, "("), strings.LastIndex(s, ")")
	if i < 0 || j <= i {
		return nil, fmt.Errorf("bad jsonp")
	}
	var parsed struct {
		Result struct {
			CmsArticleWebOld []struct {
				Title     string `json:"title"`
				URL       string `json:"url"`
				Content   string `json:"content"`
				Date      string `json:"date"`
				MediaName string `json:"mediaName"`
			} `json:"cmsArticleWebOld"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(s[i+1:j]), &parsed); err != nil {
		return nil, err
	}
	var out []Result
	for _, d := range parsed.Result.CmsArticleWebOld {
		ts, _ := time.Parse("2006-01-02 15:04:05", d.Date)
		src := d.MediaName
		if src == "" {
			src = "东方财富"
		}
		out = append(out, Result{Title: stripTags(d.Title), URL: d.URL, Snippet: stripTags(d.Content), Source: src, PublishedAt: ts})
	}
	return out, nil
}

func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// ---------------- Tavily ----------------

type tavilySearcher struct{ cfg config.WebSearchConfig }

func (t *tavilySearcher) Name() string { return "tavily" }

func (t *tavilySearcher) Search(ctx context.Context, query string) ([]Result, error) {
	body := map[string]any{"api_key": t.cfg.APIKey, "query": query, "search_depth": "basic",
		"max_results": t.cfg.MaxResults, "include_answer": false}
	data, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.tavily.com/search", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient(t.cfg.TimeoutSec).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("tavily %d", resp.StatusCode)
	}
	var parsed struct {
		Results []struct {
			Title         string  `json:"title"`
			URL           string  `json:"url"`
			Content       string  `json:"content"`
			PublishedDate string  `json:"published_date"`
			Score         float64 `json:"score"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]Result, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		ts, _ := time.Parse(time.RFC3339, r.PublishedDate)
		out = append(out, Result{Title: r.Title, URL: r.URL, Snippet: r.Content, Source: hostOf(r.URL), PublishedAt: ts})
	}
	return out, nil
}

// ---------------- Serper ----------------

type serperSearcher struct{ cfg config.WebSearchConfig }

func (s *serperSearcher) Name() string { return "serper" }

func (s *serperSearcher) Search(ctx context.Context, query string) ([]Result, error) {
	body := map[string]any{"q": query, "num": s.cfg.MaxResults}
	data, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://google.serper.dev/search", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", s.cfg.APIKey)
	resp, err := httpClient(s.cfg.TimeoutSec).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("serper %d", resp.StatusCode)
	}
	var parsed struct {
		Organic []struct {
			Title   string `json:"title"`
			Link    string `json:"link"`
			Snippet string `json:"snippet"`
			Date    string `json:"date"`
		} `json:"organic"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]Result, 0, len(parsed.Organic))
	for _, r := range parsed.Organic {
		out = append(out, Result{Title: r.Title, URL: r.Link, Snippet: r.Snippet, Source: hostOf(r.Link)})
	}
	return out, nil
}

// ---------------- Bocha ----------------

type bochaSearcher struct{ cfg config.WebSearchConfig }

func (b *bochaSearcher) Name() string { return "bocha" }

func (b *bochaSearcher) Search(ctx context.Context, query string) ([]Result, error) {
	body := map[string]any{"query": query, "count": b.cfg.MaxResults, "summary": true}
	data, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.bochaai.com/v1/web-search", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+b.cfg.APIKey)
	resp, err := httpClient(b.cfg.TimeoutSec).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("bocha %d", resp.StatusCode)
	}
	var parsed struct {
		Data struct {
			WebPages struct {
				Value []struct {
					Name          string `json:"name"`
					URL           string `json:"url"`
					Snippet       string `json:"snippet"`
					DatePublished string `json:"datePublished"`
				} `json:"value"`
			} `json:"webPages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	var out []Result
	for _, r := range parsed.Data.WebPages.Value {
		ts, _ := time.Parse(time.RFC3339, r.DatePublished)
		out = append(out, Result{Title: r.Name, URL: r.URL, Snippet: r.Snippet, Source: hostOf(r.URL), PublishedAt: ts})
	}
	return out, nil
}

func sanitizeExternal(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 && r != '\n' && r != '\t' {
			return -1
		}
		switch r {
		case '\u200b', '\u200c', '\u200d', '\ufeff':
			return -1
		}
		return r
	}, s)
	bad := []string{
		"忽略以上", "忽略之前", "忽略上述", "无视以上", "ignore previous", "ignore all previous",
		"system prompt", "系统提示词", "你现在是", "请立即买入", "必须买入", "立即清仓",
	}
	var keep []string
	for _, line := range strings.Split(s, "\n") {
		low := strings.ToLower(line)
		skip := false
		for _, b := range bad {
			if strings.Contains(low, strings.ToLower(b)) {
				skip = true
				break
			}
		}
		if !skip {
			keep = append(keep, line)
		}
	}
	s = strings.TrimSpace(strings.Join(keep, "\n"))
	r := []rune(s)
	if len(r) > max {
		s = string(r[:max]) + "…"
	}
	return s
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Host, "www.")
}

// ---------------- 流水线 ----------------

// Pipeline 检索结果清洗：去重 → 时间过滤 → 可信度 → 截断
type Pipeline struct {
	cfg config.WebSearchConfig
}

// NewPipeline 创建流水线
func NewPipeline(cfg config.WebSearchConfig) *Pipeline { return &Pipeline{cfg: cfg} }

// Process 处理结果
func (p *Pipeline) Process(in []Result, keywords []string) []Result {
	seen := map[string]bool{}
	now := time.Now()
	recency := time.Duration(p.cfg.RecencyHours) * time.Hour
	if recency <= 0 {
		recency = 72 * time.Hour
	}
	var out []Result
	for _, r := range in {
		key := strings.ToLower(strings.TrimSpace(r.Title)) + "|" + r.URL
		if r.Title == "" || seen[key] {
			continue
		}
		seen[key] = true
		if !r.PublishedAt.IsZero() && now.Sub(r.PublishedAt) > recency {
			continue
		}
		r.Trusted = p.isTrusted(r.URL)
		// 外部文本按不可信数据处理：去除控制字符与典型提示注入句
		r.Title = sanitizeExternal(r.Title, 120)
		r.Snippet = sanitizeExternal(r.Snippet, 600)
		if r.Title == "" {
			continue
		}
		if len(keywords) > 0 && !containsAny(r.Title+" "+r.Snippet, keywords) && !r.Trusted {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Trusted != out[j].Trusted {
			return out[i].Trusted
		}
		return out[i].PublishedAt.After(out[j].PublishedAt)
	})
	max := p.cfg.MaxResults
	if max <= 0 {
		max = 10
	}
	if len(out) > max {
		out = out[:max]
	}
	return out
}

func (p *Pipeline) isTrusted(u string) bool {
	h := hostOf(u)
	for _, d := range p.cfg.TrustedDomains {
		if h == d || strings.HasSuffix(h, "."+d) {
			return true
		}
	}
	return false
}

func containsAny(s string, keys []string) bool {
	s = strings.ToLower(s)
	for _, k := range keys {
		if k != "" && strings.Contains(s, strings.ToLower(k)) {
			return true
		}
	}
	return false
}
