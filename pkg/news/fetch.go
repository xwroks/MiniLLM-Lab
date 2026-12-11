package news

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
)

var (
	reHTMLTag = regexp.MustCompile(`<[^>]+>`)
	reSpace   = regexp.MustCompile(`[\s\x{00a0}]+`)
	cst       = time.FixedZone("CST", 8*3600)
)

func readLimited(r interface{ Read(p []byte) (int, error) }) ([]byte, error) {
	return netguard.ReadBody(r, netguard.MaxBody)
}

func (s *Service) fetchEastmoney(ctx context.Context, spec SourceSpec) ([]rawItem, int, error) {
	trace := fmt.Sprintf("web_%d", time.Now().UnixMilli())
	target := "https://np-listapi.eastmoney.com/comm/web/getNewsByColumns?client=web&biz=web_news_col&column=350&order=1&needInteractData=0&page_index=1&page_size=30&req_trace=" + trace
	data, code, err := s.get(ctx, target, map[string]string{"Referer": "https://finance.eastmoney.com/"})
	if err != nil {
		return nil, code, err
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
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, code, fmt.Errorf("解析东方财富资讯失败: %w", err)
	}
	out := make([]rawItem, 0, len(result.Data.List))
	for _, n := range result.Data.List {
		title := cleanText(n.Title)
		if title == "" {
			continue
		}
		media := cleanText(n.MediaName)
		if media == "" {
			media = "东方财富"
		}
		link := strings.TrimSpace(n.UniqueURL)
		if link == "" {
			link = strings.TrimSpace(n.URL)
		}
		at := parseNewsTime(n.ShowTime)
		out = append(out, rawItem{
			Title: title, Summary: cleanText(n.Summary), Source: media, SourceID: spec.ID,
			Provider: spec.Name, URL: link, PublishedAt: at, Hint: "headline",
		})
	}
	return out, code, nil
}

func (s *Service) fetchSina(ctx context.Context, spec SourceSpec) ([]rawItem, int, error) {
	target := "https://zhibo.sina.com.cn/api/zhibo/feed?page=1&page_size=30&zhibo_id=152&tag_id=0&dire=f&dpc=1&type=0"
	data, code, err := s.get(ctx, target, map[string]string{"Referer": "https://finance.sina.com.cn/7x24/"})
	if err != nil {
		return nil, code, err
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
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, code, fmt.Errorf("解析新浪资讯失败: %w", err)
	}
	out := make([]rawItem, 0, len(result.Result.Data.Feed.List))
	for _, n := range result.Result.Data.Feed.List {
		title, summary := splitFlash(cleanText(n.RichText))
		if title == "" {
			continue
		}
		link := strings.TrimSpace(n.DocURL)
		var ext struct {
			Stocks []struct {
				Market string `json:"market"`
				Symbol string `json:"symbol"`
				Key    string `json:"key"`
			} `json:"stocks"`
		}
		_ = json.Unmarshal([]byte(n.Ext), &ext)
		stocks := make([]model.NewsStock, 0, len(ext.Stocks))
		for _, st := range ext.Stocks {
			if !strings.EqualFold(st.Market, "cn") && !strings.HasPrefix(strings.ToLower(st.Symbol), "sh") &&
				!strings.HasPrefix(strings.ToLower(st.Symbol), "sz") && !strings.HasPrefix(strings.ToLower(st.Symbol), "bj") {
				continue
			}
			code := normalizeCNCode(st.Symbol)
			if code == "" {
				continue
			}
			stocks = append(stocks, model.NewsStock{Code: code, Name: cleanText(st.Key), Board: boardOf(code)})
		}
		out = append(out, rawItem{
			Title: title, Summary: summary, Source: "新浪财经", SourceID: spec.ID,
			Provider: spec.Name, URL: link, PublishedAt: parseNewsTime(n.CreateTime), Hint: "headline", Stocks: stocks,
		})
	}
	return out, code, nil
}

func (s *Service) fetchTHS(ctx context.Context, spec SourceSpec) ([]rawItem, int, error) {
	target := "https://news.10jqka.com.cn/tapp/news/push/stock/?page=1&tag=&track=website&pagesize=30"
	data, code, err := s.get(ctx, target, map[string]string{"Referer": "https://news.10jqka.com.cn/"})
	if err != nil {
		return nil, code, err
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
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, code, fmt.Errorf("解析同花顺资讯失败: %w", err)
	}
	out := make([]rawItem, 0, len(result.Data.List))
	for _, n := range result.Data.List {
		title := cleanText(n.Title)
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
		at := parseUnixTime(n.CTime)
		stocks := make([]model.NewsStock, 0, len(n.Stock))
		for _, st := range n.Stock {
			code := normalizeCNCode(st.StockCode)
			if code == "" {
				continue
			}
			stocks = append(stocks, model.NewsStock{Code: code, Name: cleanText(st.Name), Board: boardOf(code)})
		}
		out = append(out, rawItem{
			Title: title, Summary: cleanText(n.Digest), Source: "同花顺财经", SourceID: spec.ID,
			Provider: spec.Name, URL: strings.TrimSpace(n.URL), PublishedAt: at, Hint: hint, Stocks: stocks,
		})
	}
	return out, code, nil
}

func (s *Service) fetchYicai(ctx context.Context, spec SourceSpec) ([]rawItem, int, error) {
	channels := []struct {
		CID  int
		Hint string
	}{
		{46, "macro-policy"},
		{56, "global-market"},
		{57, "industry"},
		{58, "tech"},
	}
	out := make([]rawItem, 0, 40)
	lastCode := 0
	var lastErr error
	okCount := 0
	for _, ch := range channels {
		target := fmt.Sprintf("https://www.yicai.com/api/ajax/getlistbycid?cid=%d&page=1", ch.CID)
		data, code, err := s.get(ctx, target, map[string]string{"Referer": "https://www.yicai.com/"})
		lastCode = code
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
		if err := json.Unmarshal(data, &list); err != nil {
			lastErr = fmt.Errorf("解析第一财经 cid=%d 失败: %w", ch.CID, err)
			continue
		}
		okCount++
		for _, n := range list {
			title := cleanText(n.Title)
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
			media := cleanText(n.Source)
			if media == "" {
				media = "第一财经"
			}
			out = append(out, rawItem{
				Title: title, Summary: cleanText(n.Notes), Source: media, SourceID: spec.ID,
				Provider: spec.Name, URL: link, PublishedAt: parseNewsTime(n.CreateDate), Hint: ch.Hint,
			})
		}
	}
	if okCount == 0 {
		if lastErr == nil {
			lastErr = fmt.Errorf("第一财经全部频道抓取失败")
		}
		return nil, lastCode, lastErr
	}
	return out, lastCode, nil
}

func (s *Service) fetchWSCN(ctx context.Context, spec SourceSpec) ([]rawItem, int, error) {
	channels := []struct {
		Name string
		Hint string
	}{
		{"global-channel", "global-market"},
		{"a-stock-channel", "china-market"},
		{"commodity-channel", "industry"},
	}
	out := make([]rawItem, 0, 60)
	lastCode := 0
	var lastErr error
	okCount := 0
	for _, ch := range channels {
		target := fmt.Sprintf("https://api-one-wscn.awtmt.com/apiv1/content/lives?channel=%s&client=pc&limit=20", ch.Name)
		data, code, err := s.get(ctx, target, map[string]string{"Referer": "https://wallstreetcn.com/live/global"})
		lastCode = code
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
		if err := json.Unmarshal(data, &result); err != nil {
			lastErr = fmt.Errorf("解析华尔街见闻 %s 失败: %w", ch.Name, err)
			continue
		}
		okCount++
		for _, n := range result.Data.Items {
			content := cleanText(n.ContentText)
			title := cleanText(n.Title)
			if title == "" {
				title = firstSentence(content, 96)
			}
			if title == "" {
				continue
			}
			chName := cleanText(n.ChannelName)
			if chName == "" {
				chName = "华尔街见闻"
			}
			out = append(out, rawItem{
				Title: title, Summary: content, Source: "华尔街见闻", SourceID: spec.ID,
				Provider: spec.Name, URL: strings.TrimSpace(n.URI), PublishedAt: time.Unix(n.DisplayTime, 0).In(cst),
				Hint: ch.Hint, Tags: []string{chName},
			})
		}
	}
	if okCount == 0 {
		if lastErr == nil {
			lastErr = fmt.Errorf("华尔街见闻全部频道抓取失败")
		}
		return nil, lastCode, lastErr
	}
	return out, lastCode, nil
}

func cleanText(s string) string {
	s = html.UnescapeString(strings.TrimSpace(s))
	// 上游偶发夹带非法 UTF-8 字节；JSON 编码会把它变成 U+FFFD，必须在入库前清掉。
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\uFFFD", "")
	s = reHTMLTag.ReplaceAllString(s, " ")
	s = reSpace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func splitFlash(text string) (string, string) {
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "【") {
		if end := strings.Index(t, "】"); end > 1 {
			return cleanText(t[1:end]), cleanText(t[end+1:])
		}
	}
	if t == "" {
		return "", ""
	}
	title := firstSentence(t, 96)
	return title, t
}

func firstSentence(s string, max int) string {
	s = strings.TrimSpace(s)
	for _, sep := range []string{"。", "！", "？", "\n", ". "} {
		if i := strings.Index(s, sep); i > 0 {
			s = s[:i]
			break
		}
	}
	return clip(s, max)
}

func parseUnixTime(s string) time.Time {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n <= 0 {
		return time.Time{}
	}
	return time.Unix(n, 0).In(cst)
}

func parseNewsTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
		return time.Unix(n, 0).In(cst)
	}
	localLayouts := []string{
		"2006-01-02 15:04:05", "2006-01-02 15:04",
		"2006-01-02T15:04:05", "01/02/2006 15:04:05", "1/2/2006 15:04:05",
	}
	for _, layout := range localLayouts {
		if at, err := time.ParseInLocation(layout, s, cst); err == nil {
			return at
		}
	}
	zoneLayouts := []string{
		"2006-01-02T15:04:05Z07:00", time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339,
	}
	for _, layout := range zoneLayouts {
		if at, err := time.Parse(layout, s); err == nil {
			return at.In(cst)
		}
	}
	return time.Time{}
}

func normalizeCNCode(raw string) string {
	c := strings.ToLower(strings.TrimSpace(raw))
	c = strings.TrimPrefix(c, "sh")
	c = strings.TrimPrefix(c, "sz")
	c = strings.TrimPrefix(c, "bj")
	c = strings.ReplaceAll(c, ".", "")
	if len(c) != 6 {
		return ""
	}
	for _, r := range c {
		if r < '0' || r > '9' {
			return ""
		}
	}
	switch {
	case strings.HasPrefix(c, "6"):
		return "sh" + c
	case strings.HasPrefix(c, "0"), strings.HasPrefix(c, "3"):
		return "sz" + c
	case strings.HasPrefix(c, "4"), strings.HasPrefix(c, "8"), strings.HasPrefix(c, "9"):
		return "bj" + c
	default:
		return ""
	}
}

func boardOf(code string) string {
	return string(eligibility.BoardOfCode(code))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func sortStatuses(in []SourceStatus) {
	sort.Slice(in, func(i, j int) bool {
		pi, _ := specByID(in[i].SourceID)
		pj, _ := specByID(in[j].SourceID)
		return pi.Priority < pj.Priority
	})
}
