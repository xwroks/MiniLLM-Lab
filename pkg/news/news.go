package news

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"aiguling/pkg/model"
)

// Service 负责多源资讯抓取与聚合。
type Service struct {
	client *http.Client
}

// New 创建一个资讯服务；同一实例可复用于构建聚合快照。
func New() *Service {
	dialer := &net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp4", addr)
		},
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          16,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}
	return &Service{client: &http.Client{Timeout: 15 * time.Second, Transport: transport}}
}

// NewBuilder 语义化别名，便于上层表达「聚合构建器」。
func NewBuilder() *Service { return New() }

var legacyFeedCache struct {
	mu   sync.Mutex
	at   time.Time
	feed Feed
}

// Fetch 返回跨源聚合后的扁平资讯列表；供 AI 决策上下文等旧调用点复用。
func (s *Service) Fetch() []model.NewsItem {
	legacyFeedCache.mu.Lock()
	defer legacyFeedCache.mu.Unlock()
	if len(legacyFeedCache.feed.Items) > 0 && time.Since(legacyFeedCache.at) < 90*time.Second {
		return legacyFeedCache.feed.Items
	}
	feed := s.Build(context.Background())
	if len(feed.Items) > 0 {
		legacyFeedCache.feed, legacyFeedCache.at = feed, time.Now()
	}
	return feed.Items
}

// FetchWithSource 兼容旧接口：返回资讯与聚合来源标识。
func (s *Service) FetchWithSource() ([]model.NewsItem, string) {
	return s.Fetch(), "aggregated"
}

// FetchPreferred 兼容旧接口：按来源偏好过滤聚合结果。
func (s *Service) FetchPreferred(sourceID string) ([]model.NewsItem, string) {
	feed := s.Build(context.Background())
	if sourceID != "" {
		feed = FilterSources(feed, []string{sourceID})
	}
	if len(feed.Items) == 0 {
		return nil, ""
	}
	return feed.Items, "aggregated"
}
