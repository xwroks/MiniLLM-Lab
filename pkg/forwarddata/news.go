package forwarddata

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/news"
)

const (
	defaultNewsEastmoneyURL = "https://np-listapi.eastmoney.com/comm/web/getNewsByColumns?client=web&biz=web_news_col&column=350&order=1&needInteractData=0&page_index=1&page_size=30&req_trace="
	defaultNewsSinaURL      = "https://zhibo.sina.com.cn/api/zhibo/feed?page=1&page_size=30&zhibo_id=152&tag_id=0&dire=f&dpc=1&type=0"
	defaultNewsTHSURL       = "https://news.10jqka.com.cn/tapp/news/push/stock/?page=1&tag=&track=website&pagesize=30"
	defaultNewsYicaiBase    = "https://www.yicai.com/api/ajax/getlistbycid"
	defaultNewsWSCNBase     = "https://api-one-wscn.awtmt.com/apiv1/content/lives"
)

// NewsStockRef 是新闻关联股票。
type NewsStockRef struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Board string `json:"board,omitempty"`
}

// NewsItem 是待归档新闻（对应 mkt_news_item 一行）。
type NewsItem struct {
	ItemKey     string         `json:"item_key"`
	SourceID    string         `json:"source_id"`
	SourceName  string         `json:"source_name"`
	URL         string         `json:"url"`
	Title       string         `json:"title"`
	Summary     string         `json:"summary"`
	Body        string         `json:"body"`
	PublishedAt string         `json:"published_at"`
	FetchedAt   string         `json:"fetched_at"`
	Stocks      []NewsStockRef `json:"stocks"`
	Tags        []string       `json:"tags"`
	Category    string         `json:"category"`
	RawJSON     string         `json:"raw_json"`
	ArchivedVia string         `json:"archived_via"`
}

// NewsSourceStat 是单源抓取状态。
type NewsSourceStat struct {
	SourceID  string `json:"source_id"`
	OK        bool   `json:"ok"`
	Items     int    `json:"items"`
	NewItems  int    `json:"new_items,omitempty"`
	Error     string `json:"error,omitempty"`
	LatencyMS int    `json:"latency_ms"`
}

// NewsOptions 是新闻归档采集参数。
type NewsOptions struct {
	DB          *DB
	OutDir      string
	Loop        bool
	Interval    time.Duration
	MaxPolls    int
	StopAt      string // HH:MM（CST），到达后本轮轮询结束；空=不限制
	BodyLimit   int
	QPS         float64
	MaxAttempts int
	DryRun      bool
	// 测试注入点（默认生产 URL）。
	EastmoneyURL string
	SinaURL      string
	THSURL       string
	YicaiBase    string
	WSCNBase     string
	DisableBody  bool
	Logf         func(format string, args ...any)
}

// NewsRun 是新闻归档运行汇总。
type NewsRun struct {
	RunID         string           `json:"run_id"`
	Date          string           `json:"date"`
	Source        string           `json:"source"`
	StartedAt     string           `json:"started_at"`
	FinishedAt    string           `json:"finished_at"`
	Polls         int              `json:"polls"`
	IntervalSec   int              `json:"interval_sec"`
	ItemsFetched  int              `json:"items_fetched"`
	ItemsNew      int              `json:"items_new"`
	ItemsExisting int              `json:"items_existing"`
	ItemsToday    int              `json:"items_today_in_db"`
	BodyOK        int              `json:"body_ok"`
	BodyFailed    int              `json:"body_failed"`
	BodySkipped   int              `json:"body_skipped"`
	LastPollAt    string           `json:"last_poll_at"`
	LastSources   []NewsSourceStat `json:"last_sources"`
	SourceErrors  map[string]int   `json:"source_errors"`
	Warnings      []string         `json:"warnings"`
	DryRun        bool             `json:"dry_run"`
}

type rawNewsItem struct {
	SourceID     string
	SourceName   string
	Provider     string
	URL          string
	Title        string
	Summary      string
	PublishedAt  time.Time
	PublishedRaw string
	Hint         string
	Stocks       []NewsStockRef
	Tags         []string
}

var (
	reNewsTag = regexp.MustCompile(`<[^>]+>`)
	reNewsWS  = regexp.MustCompile(`[\s\x{00a0}]+`)
)

func cleanNewsText(s string) string {
	s = html.UnescapeString(strings.TrimSpace(s))
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\uFFFD", "")
	s = reNewsTag.ReplaceAllString(s, " ")
	s = reNewsWS.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func splitFlashNews(text string) (string, string) {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "【") {
		if end := strings.Index(t, "】"); end > 1 {
			return cleanNewsText(t[1:end]), cleanNewsText(t[end+1:])
		}
	}
	if t == "" {
		return "", ""
	}
	title := t
	for _, sep := range []string{"。", "！", "？", "\n"} {
		if i := strings.Index(t, sep); i > 0 {
			title = t[:i]
			break
		}
	}
	runes := []rune(title)
	if len(runes) > 96 {
		title = string(runes[:96])
	}
	return cleanNewsText(title), t
}

func firstSentenceNews(s string, max int) string {
	s = strings.TrimSpace(s)
	for _, sep := range []string{"。", "！", "？", "\n", ". "} {
		if i := strings.Index(s, sep); i > 0 {
			s = s[:i]
			break
		}
	}
	runes := []rune(s)
	if len(runes) > max {
		s = string(runes[:max]) + "…"
	}
	return s
}

func parseNewsTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
		if n > 1e12 {
			return time.UnixMilli(n).In(cst)
		}
		return time.Unix(n, 0).In(cst)
	}
	localLayouts := []string{
		"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05",
		"2006/01/02 15:04:05", "2006/01/02 15:04", "01/02/2006 15:04:05", "1/2/2006 15:04:05",
	}
	for _, layout := range localLayouts {
		if at, err := time.ParseInLocation(layout, s, cst); err == nil {
			return at
		}
	}
	zoneLayouts := []string{"2006-01-02T15:04:05Z07:00", time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339}
	for _, layout := range zoneLayouts {
		if at, err := time.Parse(layout, s); err == nil {
			return at.In(cst)
		}
	}
	return time.Time{}
}

func newsBoardOf(code string) string {
	switch {
	case strings.HasPrefix(code, "sh68"):
		return "star"
	case strings.HasPrefix(code, "sh60"):
		return "main"
	case strings.HasPrefix(code, "sz30"):
		return "gem"
	case strings.HasPrefix(code, "sz00"):
		return "main"
	case strings.HasPrefix(code, "bj"):
		return "bse"
	}
	return ""
}

func fetchEastmoneyNews(ctx context.Context, f *Fetcher, target string) ([]rawNewsItem, error) {
	target += fmt.Sprintf("%d", time.Now().UnixMilli())
	res, err := f.Get(ctx, target, map[string]string{"Referer": "https://finance.eastmoney.com/"})
	if err != nil {
		return nil, err
	}
	var result struct {
		Data struct {
			List []struct {
				Title     string `json:"title"`
				Summary   string `json:"summary"`
				MediaName string `json:"mediaName"`
				ShowTime  string `json:"showTime"`
				UniqueURL string `json:"uniqueUrl"`
				URL       string `json:"url"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &result); err != nil {
		return nil, fmt.Errorf("eastmoney news decode: %w", err)
	}
	out := make([]rawNewsItem, 0, len(result.Data.List))
	for _, n := range result.Data.List {
		title := cleanNewsText(n.Title)
		if title == "" {
			continue
		}
		media := cleanNewsText(n.MediaName)
		if media == "" {
			media = "东方财富"
		}
		link := strings.TrimSpace(n.UniqueURL)
		if link == "" {
			link = strings.TrimSpace(n.URL)
		}
		out = append(out, rawNewsItem{
			SourceID: "eastmoney-news", SourceName: media, Provider: "东方财富财经要闻",
			URL: link, Title: title, Summary: cleanNewsText(n.Summary),
			PublishedAt: parseNewsTime(n.ShowTime), PublishedRaw: n.ShowTime, Hint: "headline",
		})
	}
	return out, nil
}

func fetchSinaNews(ctx context.Context, f *Fetcher, target string) ([]rawNewsItem, error) {
	res, err := f.Get(ctx, target, map[string]string{"Referer": "https://finance.sina.com.cn/7x24/"})
	if err != nil {
		return nil, err
	}
	var result struct {
		Result struct {
			Data struct {
				Feed struct {
					List []struct {
						RichText   string `json:"rich_text"`
						CreateTime string `json:"create_time"`
						DocURL     string `json:"docurl"`
						Ext        string `json:"ext"`
					} `json:"list"`
				} `json:"feed"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(res.Body, &result); err != nil {
		return nil, fmt.Errorf("sina news decode: %w", err)
	}
	out := make([]rawNewsItem, 0, len(result.Result.Data.Feed.List))
	for _, n := range result.Result.Data.Feed.List {
		title, summary := splitFlashNews(cleanNewsText(n.RichText))
		if title == "" {
			continue
		}
		var ext struct {
			Stocks []struct {
				Market string `json:"market"`
				Symbol string `json:"symbol"`
				Key    string `json:"key"`
			} `json:"stocks"`
		}
		_ = json.Unmarshal([]byte(n.Ext), &ext)
		stocks := make([]NewsStockRef, 0, len(ext.Stocks))
		for _, st := range ext.Stocks {
			if !strings.EqualFold(st.Market, "cn") && !strings.HasPrefix(strings.ToLower(st.Symbol), "sh") &&
				!strings.HasPrefix(strings.ToLower(st.Symbol), "sz") && !strings.HasPrefix(strings.ToLower(st.Symbol), "bj") {
				continue
			}
			code := normalizeCNCode(st.Symbol)
			if code == "" {
				continue
			}
			stocks = append(stocks, NewsStockRef{Code: code, Name: cleanNewsText(st.Key), Board: newsBoardOf(code)})
		}
		out = append(out, rawNewsItem{
			SourceID: "sina-news", SourceName: "新浪财经", Provider: "新浪财经 7x24",
			URL: strings.TrimSpace(n.DocURL), Title: title, Summary: summary,
			PublishedAt: parseNewsTime(n.CreateTime), PublishedRaw: n.CreateTime, Hint: "headline", Stocks: stocks,
		})
	}
	return out, nil
}

func fetchTHSNews(ctx context.Context, f *Fetcher, target string) ([]rawNewsItem, error) {
	res, err := f.Get(ctx, target, map[string]string{"Referer": "https://news.10jqka.com.cn/"})
	if err != nil {
		return nil, err
	}
	var result struct {
		Data struct {
			List []struct {
				Title  string `json:"title"`
				Digest string `json:"digest"`
				URL    string `json:"url"`
				CTime  string `json:"ctime"`
				Tag    string `json:"tag"`
				Tags   []struct {
					Name string `json:"name"`
				} `json:"tags"`
				Stock []struct {
					Name        string `json:"name"`
					StockCode   string `json:"stockCode"`
					StockMarket string `json:"stockMarket"`
				} `json:"stock"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &result); err != nil {
		return nil, fmt.Errorf("ths news decode: %w", err)
	}
	out := make([]rawNewsItem, 0, len(result.Data.List))
	for _, n := range result.Data.List {
		title := cleanNewsText(n.Title)
		if title == "" {
			continue
		}
		hint := "headline"
		for _, t := range n.Tags {
			switch t.Name {
			case "公告", "公司", "财报":
				hint = "company"
			}
		}
		if strings.Contains(n.Tag, "公告") {
			hint = "company"
		}
		stocks := make([]NewsStockRef, 0, len(n.Stock))
		for _, st := range n.Stock {
			code := normalizeCNCode(st.StockCode)
			if code == "" {
				continue
			}
			stocks = append(stocks, NewsStockRef{Code: code, Name: cleanNewsText(st.Name), Board: newsBoardOf(code)})
		}
		out = append(out, rawNewsItem{
			SourceID: "ths-news", SourceName: "同花顺财经", Provider: "同花顺财经",
			URL: strings.TrimSpace(n.URL), Title: title, Summary: cleanNewsText(n.Digest),
			PublishedAt: parseNewsTime(n.CTime), PublishedRaw: n.CTime, Hint: hint, Stocks: stocks,
		})
	}
	return out, nil
}

func fetchYicaiNews(ctx context.Context, f *Fetcher, base string) ([]rawNewsItem, error) {
	channels := []struct {
		CID  int
		Hint string
	}{{46, "macro-policy"}, {56, "global-market"}, {57, "industry"}, {58, "tech"}}
	out := make([]rawNewsItem, 0, 40)
	okCount := 0
	var lastErr error
	for _, ch := range channels {
		target := fmt.Sprintf("%s?cid=%d&page=1", base, ch.CID)
		res, err := f.Get(ctx, target, map[string]string{"Referer": "https://www.yicai.com/"})
		if err != nil {
			lastErr = err
			continue
		}
		var list []struct {
			Title      string `json:"NewsTitle"`
			Notes      string `json:"NewsNotes"`
			Source     string `json:"NewsSource"`
			CreateDate string `json:"CreateDate"`
			URL        string `json:"NewsUrl"`
			RelURL     string `json:"url"`
		}
		if err := json.Unmarshal(res.Body, &list); err != nil {
			lastErr = fmt.Errorf("yicai cid=%d decode: %w", ch.CID, err)
			continue
		}
		okCount++
		for _, n := range list {
			title := cleanNewsText(n.Title)
			if title == "" {
				continue
			}
			link := strings.TrimSpace(n.URL)
			if link == "" {
				link = strings.TrimSpace(n.RelURL)
			}
			if strings.HasPrefix(link, "/") {
				link = "https://www.yicai.com" + link
			}
			media := cleanNewsText(n.Source)
			if media == "" {
				media = "第一财经"
			}
			out = append(out, rawNewsItem{
				SourceID: "yicai-news", SourceName: media, Provider: "第一财经",
				URL: link, Title: title, Summary: cleanNewsText(n.Notes),
				PublishedAt: parseNewsTime(n.CreateDate), PublishedRaw: n.CreateDate, Hint: ch.Hint,
			})
		}
	}
	if okCount == 0 {
		if lastErr == nil {
			lastErr = fmt.Errorf("yicai all channels failed")
		}
		return nil, lastErr
	}
	return out, nil
}

func fetchWSCNNews(ctx context.Context, f *Fetcher, base string) ([]rawNewsItem, error) {
	channels := []struct {
		Name string
		Hint string
	}{{"global-channel", "global-market"}, {"a-stock-channel", "china-market"}, {"commodity-channel", "industry"}}
	out := make([]rawNewsItem, 0, 60)
	okCount := 0
	var lastErr error
	for _, ch := range channels {
		target := fmt.Sprintf("%s?channel=%s&client=pc&limit=20", base, ch.Name)
		res, err := f.Get(ctx, target, map[string]string{"Referer": "https://wallstreetcn.com/live/global"})
		if err != nil {
			lastErr = err
			continue
		}
		var result struct {
			Data struct {
				Items []struct {
					Title       string `json:"title"`
					ContentText string `json:"content_text"`
					DisplayTime int64  `json:"display_time"`
					URI         string `json:"uri"`
					ChannelName string `json:"global_channel_name"`
				} `json:"items"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body, &result); err != nil {
			lastErr = fmt.Errorf("wscn %s decode: %w", ch.Name, err)
			continue
		}
		okCount++
		for _, n := range result.Data.Items {
			content := cleanNewsText(n.ContentText)
			title := cleanNewsText(n.Title)
			if title == "" {
				title = firstSentenceNews(content, 96)
			}
			if title == "" {
				continue
			}
			chName := cleanNewsText(n.ChannelName)
			if chName == "" {
				chName = "华尔街见闻"
			}
			at := time.Time{}
			if n.DisplayTime > 0 {
				at = time.Unix(n.DisplayTime, 0).In(cst)
			}
			out = append(out, rawNewsItem{
				SourceID: "wscn-news", SourceName: "华尔街见闻", Provider: "华尔街见闻",
				URL: strings.TrimSpace(n.URI), Title: title, Summary: content,
				PublishedAt: at, PublishedRaw: strconv.FormatInt(n.DisplayTime, 10), Hint: ch.Hint, Tags: []string{chName},
			})
		}
	}
	if okCount == 0 {
		if lastErr == nil {
			lastErr = fmt.Errorf("wscn all channels failed")
		}
		return nil, lastErr
	}
	return out, nil
}

func newsCategory(hint, title, summary string) string {
	text := title + " " + summary
	switch {
	case hint == "china-market", hint == "global-market", hint == "macro-policy", hint == "industry", hint == "tech":
		return hint
	case hint == "company":
		return "company"
	}
	switch {
	case containsAny(text, []string{"央行", "国务院", "证监会", "财政部", "发改委", "政策", "会议", "关税", "美联储"}):
		return "macro-policy"
	case containsAny(text, []string{"涨停", "跌停", "A股", "沪指", "创业板", "科创板", "北向", "成交额", "主力资金"}):
		return "china-market"
	case containsAny(text, []string{"公告", "业绩", "财报", "回购", "增持", "减持", "中标", "合同", "营收", "净利"}):
		return "company"
	case containsAny(text, []string{"芯片", "半导体", "人工智能", "机器人", "新能源", "光伏", "锂电", "算力", "医药"}):
		return "industry"
	case containsAny(text, []string{"美股", "欧股", "原油", "黄金", "汇率", "美元", "海外", "日本", "欧洲"}):
		return "global-market"
	}
	return "headline"
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// newsItemKey 生成稳定去重键：优先 source+URL，其次 source+title+published_raw+summary。
func newsItemKey(sourceID, link, title, publishedRaw, summary string) string {
	var basis string
	if strings.TrimSpace(link) != "" {
		basis = "url:" + canonicalNewsURL(link)
	} else {
		basis = "title:" + title + "|" + publishedRaw + "|" + summary
	}
	h := sha1.Sum([]byte(sourceID + "|" + basis))
	return sourceID + ":" + hex.EncodeToString(h[:])[:20]
}

func canonicalNewsURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return strings.TrimSpace(raw)
	}
	u.Fragment = ""
	// 保留 query（部分站点靠 id 参数区分文章）；仅去掉常见跟踪参数。
	q := u.Query()
	for _, k := range []string{"req_trace", "utm_source", "utm_medium", "utm_campaign", "spm"} {
		q.Del(k)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// CollectNews 抓取 5 源第 1 页并归档到 mkt_news_item（item_key 去重、published_at≤fetched_at、正文降级可追踪）。
func CollectNews(ctx context.Context, opt NewsOptions) (*NewsRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectNews: nil db")
	}
	db := opt.DB
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
	}
	if opt.Interval <= 0 {
		opt.Interval = 90 * time.Second
	}
	if opt.BodyLimit < 0 {
		opt.BodyLimit = 0
	}
	qps := opt.QPS
	if qps <= 0 {
		qps = DefaultQPS
	}
	f, err := NewFetcher(qps, opt.MaxAttempts)
	if err != nil {
		return nil, err
	}
	f.Logf = logf
	emURL := opt.EastmoneyURL
	if emURL == "" {
		emURL = defaultNewsEastmoneyURL
	}
	sinaURL := opt.SinaURL
	if sinaURL == "" {
		sinaURL = defaultNewsSinaURL
	}
	thsURL := opt.THSURL
	if thsURL == "" {
		thsURL = defaultNewsTHSURL
	}
	yicaiBase := opt.YicaiBase
	if yicaiBase == "" {
		yicaiBase = defaultNewsYicaiBase
	}
	wscnBase := opt.WSCNBase
	if wscnBase == "" {
		wscnBase = defaultNewsWSCNBase
	}
	startedAt := NowStr()
	date := TodayCST()
	runID := "fwd-news-" + strings.ReplaceAll(date, "-", "")
	run := &NewsRun{
		RunID: runID, Date: date, Source: "eastmoney+sina+ths+yicai+wscn",
		StartedAt: startedAt, IntervalSec: int(opt.Interval.Seconds()),
		SourceErrors: map[string]int{}, Warnings: []string{}, DryRun: opt.DryRun,
	}
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: runID, Dataset: "news_item", Source: run.Source, Mode: "forward", StartedAt: startedAt, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	pollOnce := func(poll int) error {
		fetchedAt := NowStr()
		fetchedTime := NowCST()
		type srcDef struct {
			id    string
			fetch func() ([]rawNewsItem, error)
		}
		defs := []srcDef{
			{"eastmoney-news", func() ([]rawNewsItem, error) { return fetchEastmoneyNews(ctx, f, emURL) }},
			{"sina-news", func() ([]rawNewsItem, error) { return fetchSinaNews(ctx, f, sinaURL) }},
			{"ths-news", func() ([]rawNewsItem, error) { return fetchTHSNews(ctx, f, thsURL) }},
			{"yicai-news", func() ([]rawNewsItem, error) { return fetchYicaiNews(ctx, f, yicaiBase) }},
			{"wscn-news", func() ([]rawNewsItem, error) { return fetchWSCNNews(ctx, f, wscnBase) }},
		}
		stats := make([]NewsSourceStat, 0, len(defs))
		all := make([]rawNewsItem, 0, 150)
		for _, d := range defs {
			t0 := time.Now()
			items, err := d.fetch()
			st := NewsSourceStat{SourceID: d.id, Items: len(items), LatencyMS: int(time.Since(t0).Milliseconds())}
			if err != nil {
				st.Error = clipErr(err)
				run.SourceErrors[d.id]++
				run.Warnings = append(run.Warnings, fmt.Sprintf("poll%d %s: %s", poll, d.id, clipErr(err)))
			} else if len(items) == 0 {
				st.Error = "empty"
				run.SourceErrors[d.id]++
			} else {
				st.OK = true
				all = append(all, items...)
			}
			stats = append(stats, st)
		}
		// 构造 item 并去重。
		type pending struct {
			item   NewsItem
			raw    rawNewsItem
			rawMap map[string]any
			newRow bool
		}
		seen := map[string]bool{}
		var pendings []pending
		for _, r := range all {
			key := newsItemKey(r.SourceID, r.URL, r.Title, r.PublishedRaw, r.Summary)
			if seen[key] {
				continue
			}
			seen[key] = true
			pub := r.PublishedAt
			pubSource := "source"
			clamped := false
			if pub.IsZero() {
				pub = fetchedTime
				pubSource = "fallback_fetched_at"
			} else if pub.After(fetchedTime) {
				pub = fetchedTime
				pubSource = "source"
				clamped = true
			}
			pubStr := pub.In(cst).Format("2006-01-02 15:04:05")
			category := newsCategory(r.Hint, r.Title, r.Summary)
			rawMap := map[string]any{
				"provider": r.Provider, "hint": r.Hint, "published_raw": r.PublishedRaw,
				"published_at_source": pubSource, "published_at_clamped": clamped,
				"body_status": "pending", "item_sha256": sha256Hex([]byte(r.SourceID + "|" + r.Title + "|" + r.Summary + "|" + r.URL)),
				"fetched_run": runID,
			}
			pendings = append(pendings, pending{
				item: NewsItem{
					ItemKey: key, SourceID: r.SourceID, SourceName: r.SourceName, URL: r.URL,
					Title: r.Title, Summary: r.Summary, PublishedAt: pubStr, FetchedAt: fetchedAt,
					Stocks: r.Stocks, Tags: r.Tags, Category: category, ArchivedVia: "forward:list",
				},
				raw: r, rawMap: rawMap,
			})
		}
		// 查询已存在 item_key。
		existing := map[string]bool{}
		if !opt.DryRun {
			for _, p := range pendings {
				var k string
				err := db.SQL.QueryRowContext(ctx, `SELECT item_key FROM mkt_news_item WHERE item_key=?`, p.item.ItemKey).Scan(&k)
				if err == nil {
					existing[p.item.ItemKey] = true
				}
			}
		}
		// 新条目按发布时间倒序，补正文（限 BodyLimit 条；失败降级可追踪）。
		newCount := 0
		for i := range pendings {
			if existing[pendings[i].item.ItemKey] {
				continue
			}
			newCount++
		}
		bodyOK, bodyFailed, bodySkipped := 0, 0, 0
		if !opt.DisableBody && opt.BodyLimit > 0 && !opt.DryRun {
			// 按发布时间倒序挑前 BodyLimit 个有 http(s) URL 的新条目。
			order := make([]int, 0, len(pendings))
			for i := range pendings {
				if existing[pendings[i].item.ItemKey] {
					continue
				}
				order = append(order, i)
			}
			for i := 1; i < len(order); i++ {
				for j := i; j > 0 && pendings[order[j]].item.PublishedAt > pendings[order[j-1]].item.PublishedAt; j-- {
					order[j], order[j-1] = order[j-1], order[j]
				}
			}
			tried := 0
			for _, idx := range order {
				p := &pendings[idx]
				link := strings.TrimSpace(p.raw.URL)
				if tried >= opt.BodyLimit {
					p.rawMap["body_status"] = "skipped:body_limit"
					bodySkipped++
					continue
				}
				if !strings.HasPrefix(link, "http://") && !strings.HasPrefix(link, "https://") {
					p.rawMap["body_status"] = "skipped:no_http_url"
					bodySkipped++
					continue
				}
				tried++
				art, aerr := news.FetchArticle(ctx, link, p.item.Title)
				if aerr != nil {
					p.rawMap["body_status"] = "error"
					p.rawMap["body_error"] = clipErr(aerr)
					bodyFailed++
					continue
				}
				p.item.Body = art.Body
				p.item.ArchivedVia = "forward:list+body"
				p.rawMap["body_status"] = "ok"
				p.rawMap["body_word_count"] = art.WordCount
				bodyOK++
			}
		} else {
			for i := range pendings {
				if existing[pendings[i].item.ItemKey] {
					continue
				}
				pendings[i].rawMap["body_status"] = "skipped:disabled"
				bodySkipped++
			}
		}
		// 落库。
		inserted := 0
		if !opt.DryRun {
			err := db.withTx(ctx, func(tx *sqlTx) error {
				stmt, e := tx.PrepareContext(ctx, `INSERT INTO mkt_news_item(item_key,source_id,source_name,url,title,summary,body,published_at,fetched_at,stocks_json,tags_json,category,raw_json,archived_via)
					VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)
					ON CONFLICT(item_key) DO NOTHING`)
				if e != nil {
					return e
				}
				defer stmt.Close()
				for i := range pendings {
					p := &pendings[i]
					if existing[p.item.ItemKey] {
						continue
					}
					stocksJSON, _ := json.Marshal(p.item.Stocks)
					tagsJSON, _ := json.Marshal(p.item.Tags)
					if p.item.Stocks == nil {
						stocksJSON = []byte("[]")
					}
					if p.item.Tags == nil {
						tagsJSON = []byte("[]")
					}
					rawJSON, _ := json.Marshal(p.rawMap)
					res, e := stmt.ExecContext(ctx, p.item.ItemKey, p.item.SourceID, p.item.SourceName, p.item.URL, p.item.Title,
						p.item.Summary, p.item.Body, p.item.PublishedAt, p.item.FetchedAt, string(stocksJSON), string(tagsJSON),
						p.item.Category, string(rawJSON), p.item.ArchivedVia)
					if e != nil {
						return e
					}
					if n, _ := res.RowsAffected(); n > 0 {
						inserted++
					}
				}
				return nil
			})
			if err != nil {
				return fmt.Errorf("persist news: %w", err)
			}
		} else {
			inserted = newCount
		}
		if inserted < newCount {
			// 并发/重复轮询可能已被其他 poll 写入；按实际插入计数。
			for _, p := range pendings {
				if existing[p.item.ItemKey] {
					run.ItemsExisting++
				}
			}
		}
		for i := range stats {
			for _, p := range pendings {
				if p.item.SourceID == stats[i].SourceID {
					stats[i].NewItems++
				}
			}
		}
		run.Polls++
		run.ItemsFetched += len(all)
		run.ItemsNew += inserted
		run.LastPollAt = fetchedAt
		run.LastSources = stats
		run.BodyOK += bodyOK
		run.BodyFailed += bodyFailed
		run.BodySkipped += bodySkipped
		run.FinishedAt = NowStr()
		if !opt.DryRun {
			var todayCount int
			_ = db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM mkt_news_item WHERE fetched_at LIKE ?`, date+"%").Scan(&todayCount)
			run.ItemsToday = todayCount
			okSrc, failSrc := 0, 0
			for _, s := range stats {
				if s.OK {
					okSrc++
				} else {
					failSrc++
				}
			}
			status := "ok"
			if failSrc > 0 {
				if okSrc == 0 {
					status = "failed"
				} else {
					status = "partial"
				}
			}
			params, _ := json.Marshal(map[string]any{
				"polls": run.Polls, "interval_sec": run.IntervalSec, "last_poll_at": run.LastPollAt,
				"items_fetched": run.ItemsFetched, "items_new": run.ItemsNew, "items_today_in_db": todayCount,
				"body_ok": run.BodyOK, "body_failed": run.BodyFailed, "body_skipped": run.BodySkipped,
				"last_sources": stats, "source_errors": run.SourceErrors,
				"coverage_note": "5 源第 1 页；只前向（T0=2026-12-16 起）；正文异步降级",
			})
			_ = db.FinishRun(ctx, RunInfo{RunID: runID, Dataset: "news_item", Source: run.Source, Mode: "forward", Status: status, RowsOK: todayCount, RowsFail: failSrc, ParamsJSON: string(params), Error: strings.Join(lastErrors(stats), "; ")})
			if opt.OutDir != "" {
				_ = WriteJSONFile(opt.OutDir+"/news_"+strings.ReplaceAll(date, "-", "")+"_summary.json", run)
			}
		}
		logf("news poll#%d: fetched=%d new=%d today_in_db=%d body_ok=%d body_failed=%d body_skipped=%d sources_ok=%d/5", poll, len(all), inserted, run.ItemsToday, bodyOK, bodyFailed, bodySkipped, countOK(stats))
		return nil
	}
	polls := 1
	for p := 1; ; p++ {
		if err := pollOnce(p); err != nil {
			return run, err
		}
		if !opt.Loop || (opt.MaxPolls > 0 && p >= opt.MaxPolls) {
			break
		}
		if opt.StopAt != "" && NowCST().Format("15:04") >= opt.StopAt {
			logf("news: reached stop-at %s, exiting loop after %d polls", opt.StopAt, p)
			break
		}
		select {
		case <-ctx.Done():
			polls = p
			goto done
		case <-time.After(opt.Interval):
		}
		polls = p
	}
done:
	_ = polls
	return run, nil
}

func lastErrors(stats []NewsSourceStat) []string {
	var out []string
	for _, s := range stats {
		if !s.OK {
			out = append(out, s.SourceID+": "+s.Error)
		}
	}
	return out
}

func countOK(stats []NewsSourceStat) int {
	n := 0
	for _, s := range stats {
		if s.OK {
			n++
		}
	}
	return n
}

// 占位，避免 sync 未使用（后续可并发抓源）。
var _ = sync.Mutex{}
