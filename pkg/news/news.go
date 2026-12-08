package news

import (
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Service 新闻服务（东财主源 + 新浪7x24备用）
type Service struct {
	client *http.Client
}

func New() *Service {
	return &Service{client: &http.Client{Timeout: 10 * time.Second}}
}

// Fetch 获取最新财经新闻（东财主源 + 新浪 7x24 备用）
func (s *Service) Fetch() []model.NewsItem {
	items, _ := s.FetchWithSource()
	return items
}

// FetchWithSource 返回新闻及实际命中的来源 ID，供数据来源用量与透明度展示。
func (s *Service) FetchWithSource() ([]model.NewsItem, string) {
	// 主源：东方财富财经要闻（需 req_trace 参数）
	trace := fmt.Sprintf("web_%d", time.Now().UnixMilli())
	url := "https://np-listapi.eastmoney.com/comm/web/getNewsByColumns?client=web&biz=web_news_col&column=350&order=1&needInteractData=0&page_index=1&page_size=10&req_trace=" + trace
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Referer", "https://finance.eastmoney.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := s.client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		data, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
		var result struct {
			Data struct {
				List []struct {
					Title     string `json:"title"`
					MediaName string `json:"media_name"`
					ShowTime  string `json:"show_time"`
					URL       string `json:"url"`
				} `json:"list"`
			} `json:"data"`
		}
		if json.Unmarshal(data, &result) == nil && len(result.Data.List) > 0 {
			var items []model.NewsItem
			for _, n := range result.Data.List {
				items = append(items, model.NewsItem{
					Title: n.Title, Source: n.MediaName, Time: n.ShowTime, URL: n.URL,
				})
			}
			return items, "eastmoney-news"
		}
	}
	// 备用源：新浪财经 7x24 快讯
	return s.fetchSina(), "sina-news"
}

// fetchSina 新浪财经 7x24 全球快讯
func (s *Service) fetchSina() []model.NewsItem {
	url := "https://zhibo.sina.com.cn/api/zhibo/feed?page=1&page_size=10&zhibo_id=152&tag_id=0&dire=f&dpc=1&type=0"
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	data, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	var result struct {
		Result struct {
			Data struct {
				Feed struct {
					List []struct {
						RichText   string `json:"rich_text"`
						CreateTime string `json:"create_time"`
						Tag        []struct {
							Name string `json:"name"`
						} `json:"tag"`
					} `json:"list"`
				} `json:"feed"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil
	}
	var items []model.NewsItem
	for _, n := range result.Result.Data.Feed.List {
		src := "新浪财经"
		if len(n.Tag) > 0 && n.Tag[0].Name != "" {
			src = "新浪财经·" + n.Tag[0].Name
		}
		items = append(items, model.NewsItem{
			Title: n.RichText, Source: src, Time: n.CreateTime,
		})
	}
	return items
}

// FetchPreferred 按用户选择的资讯来源优先抓取；选中源不可用时自动回退另一源。
// sourceID 为空表示使用平台默认顺序（东财优先）。
func (s *Service) FetchPreferred(sourceID string) ([]model.NewsItem, string) {
	if sourceID == "sina-news" {
		if items := s.fetchSina(); len(items) > 0 {
			return items, "sina-news"
		}
		return s.FetchWithSource()
	}
	return s.FetchWithSource()
}

// Sentiment 简单情绪分析（基于关键词）
func Sentiment(title string) float64 {
	positive := []string{"涨", "利好", "增长", "突破", "创新高", "增持", "回购", "盈利"}
	negative := []string{"跌", "利空", "下降", "亏损", "减持", "处罚", "风险", "退市"}
	score := 0.0
	for _, w := range positive {
		if contains(title, w) {
			score += 0.2
		}
	}
	for _, w := range negative {
		if contains(title, w) {
			score -= 0.2
		}
	}
	if score > 1 {
		score = 1
	}
	if score < -1 {
		score = -1
	}
	return score
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
