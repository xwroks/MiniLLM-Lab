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
	mu         sync.Mutex
	at         time.Time
	feed       Feed
	refreshing bool
}

// Peek 返回缓存中的聚合资讯；maxAge<=0 表示只要存在缓存就返回。
// 未命中时立即返回 nil，不触发网络请求，供交易主循环等低延迟路径使用。
func (s *Service) Peek(maxAge time.Duration) []model.NewsItem {
	legacyFeedCache.mu.Lock()
	defer legacyFeedCache.mu.Unlock()
	if len(legacyFeedCache.feed.Items) == 0 {
		return nil
	}
	if maxAge > 0 && time.Since(legacyFeedCache.at) > maxAge {
		return nil
	}
	return append([]model.NewsItem(nil), legacyFeedCache.feed.Items...)
}

// RefreshAsync 在后台刷新聚合资讯缓存，已有刷新任务时直接返回，不阻塞调用方。
func (s *Service) RefreshAsync() {
	legacyFeedCache.mu.Lock()
	if legacyFeedCache.refreshing {
		legacyFeedCache.mu.Unlock()
		return
	}
	legacyFeedCache.refreshing = true
	legacyFeedCache.mu.Unlock()
	go func() {
		defer func() {
			legacyFeedCache.mu.Lock()
			legacyFeedCache.refreshing = false
			legacyFeedCache.mu.Unlock()
		}()
		_ = s.Fetch()
	}()
}

// Fetch 返回跨源聚合后的扁平资讯列表；供 AI 决策上下文等旧调用点复用。
func (s *Service) Fetch() []model.NewsItem {
	legacyFeedCache.mu.Lock()
	if len(legacyFeedCache.feed.Items) > 0 && time.Since(legacyFeedCache.at) < 90*time.Second {
		items := append([]model.NewsItem(nil), legacyFeedCache.feed.Items...)
		legacyFeedCache.mu.Unlock()
		return items
	}
	legacyFeedCache.mu.Unlock()
	feed := s.Build(context.Background())
	if len(feed.Items) > 0 {
		legacyFeedCache.mu.Lock()
		legacyFeedCache.feed, legacyFeedCache.at = feed, time.Now()
		legacyFeedCache.mu.Unlock()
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
