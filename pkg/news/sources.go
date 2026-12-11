package news

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
)

// SourceSpec 是一条资讯通道的静态元数据；来源健康与可靠性运行时计算。
type SourceSpec struct {
	ID        string
	Name      string
	Provider  string
	Tier      string
	TierLabel string
	BaseScore float64
	Endpoint  string
	Priority  int
}

// SourceStatus 是一次抓取的来源健康快照。
type SourceStatus struct {
	SourceID    string  `json:"source_id"`
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`
	Tier        string  `json:"tier"`
	TierLabel   string  `json:"tier_label"`
	OK          bool    `json:"ok"`
	Health      string  `json:"health"`
	Items       int     `json:"items"`
	StatusCode  int     `json:"status_code"`
	LatencyMS   int     `json:"latency_ms"`
	Error       string  `json:"error,omitempty"`
	CheckedAt   string  `json:"checked_at"`
	QuotaDaily  int     `json:"quota_daily,omitempty"`
	QuotaUsed   int     `json:"quota_used,omitempty"`
	UnitCost    float64 `json:"unit_cost,omitempty"`
	AccessTier  string  `json:"access_tier,omitempty"`
	BillingNote string  `json:"billing_note,omitempty"`
}

type rawItem struct {
	Title       string
	Summary     string
	Source      string // 原始媒体名
	SourceID    string
	Provider    string
	URL         string
	PublishedAt time.Time
	Hint        string
	Stocks      []model.NewsStock
	Tags        []string
}

func sourceSpecs() []SourceSpec {
	return []SourceSpec{
		{ID: "eastmoney-news", Name: "东方财富财经要闻", Provider: "eastmoney", Tier: "portal", TierLabel: "财经门户", BaseScore: 74, Endpoint: "np-listapi.eastmoney.com", Priority: 10},
		{ID: "sina-news", Name: "新浪财经 7x24", Provider: "sina", Tier: "portal", TierLabel: "财经门户", BaseScore: 74, Endpoint: "zhibo.sina.com.cn", Priority: 20},
		{ID: "ths-news", Name: "同花顺财经", Provider: "ths", Tier: "financial", TierLabel: "财经数据", BaseScore: 82, Endpoint: "news.10jqka.com.cn", Priority: 30},
		{ID: "yicai-news", Name: "第一财经", Provider: "yicai", Tier: "financial", TierLabel: "权威财经", BaseScore: 84, Endpoint: "www.yicai.com", Priority: 40},
		{ID: "wscn-news", Name: "华尔街见闻", Provider: "wscn", Tier: "financial", TierLabel: "财经快讯", BaseScore: 81, Endpoint: "api-one-wscn.awtmt.com", Priority: 50},
	}
}

// SourceIDs 返回全部真实接入的资讯来源 ID。
func SourceIDs() []string {
	specs := sourceSpecs()
	out := make([]string, 0, len(specs))
	for _, s := range specs {
		out = append(out, s.ID)
	}
	return out
}

// IsSourceID 判断来源是否为资讯来源。
func IsSourceID(id string) bool {
	id = strings.TrimSpace(id)
	for _, s := range sourceSpecs() {
		if s.ID == id {
			return true
		}
	}
	return false
}

func specByID(id string) (SourceSpec, bool) {
	id = strings.TrimSpace(id)
	for _, s := range sourceSpecs() {
		if s.ID == id {
			return s, true
		}
	}
	return SourceSpec{}, false
}

// FetchSource 只抓一条来源，供管理端「测试」使用；返回真实抓取状态。
func (s *Service) FetchSource(ctx context.Context, id string) (SourceStatus, error) {
	spec, ok := specByID(id)
	if !ok {
		return SourceStatus{}, fmt.Errorf("未知资讯来源")
	}
	return s.fetchOne(ctx, spec)
}

func (s *Service) fetchOne(ctx context.Context, spec SourceSpec) (SourceStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	start := time.Now()
	items, code, err := s.fetchProvider(ctx, spec)
	st := SourceStatus{
		SourceID: spec.ID, Name: spec.Name, Provider: spec.Provider,
		Tier: spec.Tier, TierLabel: spec.TierLabel,
		CheckedAt: time.Now().Format("2006-01-02 15:04:05"), StatusCode: code,
		LatencyMS: int(time.Since(start).Milliseconds()), Items: len(items),
	}
	if err != nil {
		st.Health = "error"
		st.Error = clip(err.Error(), 240)
		return st, err
	}
	if len(items) == 0 {
		st.Health = "degraded"
		st.Error = "抓取成功但返回 0 条"
		return st, nil
	}
	st.OK = true
	st.Health = "ok"
	return st, nil
}

func (s *Service) fetchProvider(ctx context.Context, spec SourceSpec) ([]rawItem, int, error) {
	switch spec.Provider {
	case "eastmoney":
		return s.fetchEastmoney(ctx, spec)
	case "sina":
		return s.fetchSina(ctx, spec)
	case "ths":
		return s.fetchTHS(ctx, spec)
	case "yicai":
		return s.fetchYicai(ctx, spec)
	case "wscn":
		return s.fetchWSCN(ctx, spec)
	default:
		return nil, 0, fmt.Errorf("未接入的资讯 provider: %s", spec.Provider)
	}
}

func (s *Service) get(ctx context.Context, target string, headers map[string]string) ([]byte, int, error) {
	if err := validateURL(target); err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json,text/xml,application/xml,text/html,*/*")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := readLimited(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return data, resp.StatusCode, nil
}

func validateURL(target string) error {
	if !strings.HasPrefix(target, "https://") && !strings.HasPrefix(target, "http://") {
		return fmt.Errorf("非法地址")
	}
	return netguard.ValidateEndpoint(target)
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
