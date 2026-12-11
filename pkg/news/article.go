package news

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"aiguling/pkg/netguard"
)

// Article 是资讯正文的抓取结果；抓取失败时调用方保留列表摘要。
type Article struct {
	Key       string `json:"key"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Summary   string `json:"summary"`
	Lang      string `json:"lang"`
	Source    string `json:"source,omitempty"`
	WordCount int    `json:"word_count"`
	FetchedAt string `json:"fetched_at"`
	Cached    bool   `json:"cached,omitempty"`
	Error     string `json:"error,omitempty"`
}

var (
	htmlBlockRe     = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>|<style[^>]*>.*?</style>|<noscript[^>]*>.*?</noscript>|<svg[^>]*>.*?</svg>|<iframe[^>]*>.*?</iframe>|<form[^>]*>.*?</form>|<header[^>]*>.*?</header>|<footer[^>]*>.*?</footer>|<nav[^>]*>.*?</nav>`)
	htmlParaRe      = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)
	htmlBlockTextRe = regexp.MustCompile(`(?is)<(article|section|div)[^>]*>(.*?)</(?:article|section|div)>`)
	htmlTagRe       = regexp.MustCompile(`(?is)<[^>]+>`)
	spaceRe         = regexp.MustCompile(`\s+`)
)

// FetchArticle 只抓取当前资讯列表中的 URL，避免用户传入任意地址造成 SSRF。
func FetchArticle(ctx context.Context, rawURL, title string) (Article, error) {
	if err := netguard.ValidateEndpoint(rawURL); err != nil {
		return Article{}, err
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Article{}, fmt.Errorf("仅支持 http/https 资讯链接")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return Article{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; AI股灵资讯阅读器/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Article{}, fmt.Errorf("正文抓取失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Article{}, fmt.Errorf("正文抓取 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Article{}, err
	}
	body := extractArticleText(string(data))
	if body == "" {
		return Article{}, fmt.Errorf("页面未提取到正文")
	}
	return Article{
		URL: rawURL, Title: title, Body: body, Summary: summarize(body, 220),
		Lang: langOf(title + " " + body), WordCount: utf8.RuneCountInString(body),
		FetchedAt: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func extractArticleText(raw string) string {
	raw = htmlBlockRe.ReplaceAllString(raw, " ")
	var b strings.Builder
	for _, p := range htmlParaRe.FindAllStringSubmatch(raw, -1) {
		t := cleanHTMLText(p[1])
		if len([]rune(t)) < 12 {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(t)
		if utf8.RuneCountInString(b.String()) > 6000 {
			break
		}
	}
	// 多数资讯站用 <p> 承载正文；若不足，再用 article/section/div 兜底。
	if utf8.RuneCountInString(b.String()) < 120 {
		b.Reset()
		for _, p := range htmlBlockTextRe.FindAllStringSubmatch(raw, -1) {
			t := cleanHTMLText(p[2])
			if len([]rune(t)) < 20 {
				continue
			}
			if b.Len() > 0 {
				b.WriteString("\n\n")
			}
			b.WriteString(t)
			if utf8.RuneCountInString(b.String()) > 6000 {
				break
			}
		}
	}
	if b.Len() == 0 {
		t := cleanHTMLText(raw)
		if len([]rune(t)) > 20 {
			b.WriteString(t)
		}
	}
	return strings.TrimSpace(b.String())
}

func cleanHTMLText(raw string) string {
	raw = html.UnescapeString(raw)
	raw = htmlTagRe.ReplaceAllString(raw, " ")
	raw = spaceRe.ReplaceAllString(raw, " ")
	return strings.TrimSpace(raw)
}

func summarize(text string, limit int) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	cut := string(runes[:limit])
	for _, sep := range []string{"。", "！", "？", "；", ".", "!", "?"} {
		if i := strings.LastIndex(cut, sep); i >= limit/2 {
			return strings.TrimSpace(cut[:i+len(sep)])
		}
	}
	return strings.TrimSpace(cut) + "…"
}

// TranslateGlossary 在未配置大模型时提供财经术语级降级翻译，明确标注为机器术语翻译。
func TranslateGlossary(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	replacements := []struct{ from, to string }{
		{"stock market", "股市"}, {"stock", "股票"}, {"shares", "股票"}, {"market", "市场"},
		{"investors", "投资者"}, {"investor", "投资者"}, {"trading", "交易"}, {"trade", "交易"},
		{"company", "公司"}, {"companies", "公司"}, {"earnings", "财报"}, {"revenue", "营收"},
		{"profit", "利润"}, {"loss", "亏损"}, {"growth", "增长"}, {"inflation", "通胀"},
		{"interest rate", "利率"}, {"central bank", "央行"}, {"federal reserve", "美联储"},
		{"oil", "原油"}, {"gold", "黄金"}, {"bond", "债券"}, {"yield", "收益率"},
		{"technology", "科技"}, {"artificial intelligence", "人工智能"}, {"AI", "人工智能"},
		{"semiconductor", "半导体"}, {"chip", "芯片"}, {"automaker", "汽车制造商"},
		{"tariff", "关税"}, {"sanction", "制裁"}, {"merger", "并购"}, {"acquisition", "收购"},
		{"up", "上涨"}, {"down", "下跌"}, {"rise", "上涨"}, {"fall", "下跌"}, {"surge", "大涨"},
		{"plunge", "暴跌"}, {"record", "创纪录"}, {"billion", "十亿"}, {"million", "百万"},
		{"U.S.", "美国"}, {"US", "美国"}, {"China", "中国"}, {"Chinese", "中国"},
	}
	out := text
	for _, r := range replacements {
		out = strings.ReplaceAll(out, r.from, r.to)
	}
	return out
}
