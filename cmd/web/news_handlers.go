package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/store"
)

// newsSnapshot 返回平台级聚合快照。单飞刷新，失败保留上一份可用快照。
func (a *app) newsSnapshot(ctx context.Context, force bool) news.Feed {
	c := a.newsCache
	c.mu.Lock()
	if !force && !c.at.IsZero() && time.Since(c.at) < time.Duration(news.RefreshSec)*time.Second {
		f := news.Clone(c.feed)
		c.mu.Unlock()
		return f
	}
	if c.refreshing {
		done := c.done
		c.mu.Unlock()
		select {
		case <-done:
		case <-ctx.Done():
		}
		c.mu.Lock()
		f := news.Clone(c.feed)
		c.mu.Unlock()
		return f
	}
	c.refreshing = true
	done := make(chan struct{})
	c.done = done
	c.mu.Unlock()

	f := a.newsBuilder.Build(ctx)

	c.mu.Lock()
	if len(f.Items) == 0 && len(c.feed.Items) > 0 {
		old := c.feed
		old.Stats = f.Stats
		f = old
	}
	c.feed = f
	c.at = time.Now()
	c.refreshing = false
	close(done)
	c.mu.Unlock()

	a.recordNewsSources(f.Sources)
	return news.Clone(f)
}

// newsRefreshLoop 每 60 秒刷新一次聚合快照并落来源健康流水。
func (a *app) newsRefreshLoop(ctx context.Context) {
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			f := a.newsSnapshot(context.Background(), true)
			if f.Stats.Total == 0 {
				log.Printf("[资讯] 聚合为空：%d/%d 来源可用", f.Stats.SourcesOK, f.Stats.SourcesTotal)
			}
			timer.Reset(time.Duration(news.RefreshSec) * time.Second)
		}
	}
}

func (a *app) recordNewsSources(sources []news.SourceStatus) {
	if len(sources) == 0 {
		return
	}
	for _, st := range sources {
		lastOK := st.CheckedAt
		if !st.OK {
			if old, ok := a.db.GetDataSource(st.SourceID); ok {
				lastOK = old.LastOKAt
			}
		}
		_ = a.db.UpdateDataSourceHealth(st.SourceID, st.Health, st.LatencyMS, lastOK, st.Error)
		_ = a.db.AddSourceHealthCheck(storeHealthCheck(st))
	}
	_ = a.db.PruneSourceHealthChecks(5000)
}

func storeHealthCheck(st news.SourceStatus) store.SourceHealthCheck {
	return store.SourceHealthCheck{
		SourceID: st.SourceID, TriggerType: "auto", Health: st.Health,
		StatusCode: st.StatusCode, LatencyMS: st.LatencyMS, Error: st.Error, CheckedAt: st.CheckedAt,
	}
}

// handleNews 返回多板块聚合资讯，并按来源发布状态、用户偏好和交易资格过滤。
// filterNewsByPublishedSources 只保留已发布且启用的资讯来源；没有已发布来源时返回空资讯，
// 避免 news.FilterSources 把空允许列表解释为“不过滤”。
func filterNewsByPublishedSources(feed news.Feed, ids []string) news.Feed {
	if len(ids) == 0 {
		ids = []string{"__none_published__"}
	}
	return news.FilterSources(feed, ids)
}

func (a *app) handleNews(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("force") == "1" && newsForceLimiter.allow(a.uid, 10*time.Second)
	feed := a.newsSnapshot(r.Context(), force)

	// 管理端下架的来源不进入用户端。
	published := make([]string, 0, 8)
	for _, s := range a.db.ListDataSources("news", "", true) {
		if s.Status == "active" {
			published = append(published, s.ID)
		}
	}
	feed = filterNewsByPublishedSources(feed, published)

	prefs := make([]string, 0, 8)
	for _, p := range a.db.ListUserSourcePrefs(a.uid, "news") {
		if p.Enabled == 1 {
			prefs = append(prefs, p.SourceID)
		}
	}
	preferredFallback := false
	if len(prefs) > 0 {
		base := news.Clone(feed)
		selected := news.FilterSources(news.Clone(base), prefs)
		selected = filterNewsForScope(selected, a.scope)
		if len(selected.Items) == 0 {
			fallback := filterNewsForScope(news.Clone(base), a.scope)
			if len(fallback.Items) > 0 {
				selected = fallback
				preferredFallback = true
			}
		}
		feed = selected
	} else {
		feed = filterNewsForScope(feed, a.scope)
	}
	feed = news.Recalculate(feed)
	watch := a.effectiveWatchlist(a.uid)
	reads := a.db.NewsReads(a.uid)
	sortMode := strings.TrimSpace(r.URL.Query().Get("sort"))
	if sortMode == "" {
		sortMode = "reliable"
	}
	personal := r.URL.Query().Get("personal") != "0"
	unreadOnly := r.URL.Query().Get("unread") == "1"
	feed = news.Decorate(feed, watch, reads, sortMode, personal, unreadOnly)
	cached := false
	if at, err := time.ParseInLocation("2006-01-02 15:04:05", feed.GeneratedAt, time.Local); err == nil {
		cached = time.Since(at) > 3*time.Second
	}
	writeJSON(w, struct {
		news.Feed
		Source            string `json:"source"`
		Preferred         string `json:"preferred"`
		PreferredFallback bool   `json:"preferred_fallback"`
		Cached            bool   `json:"cached"`
	}{
		Feed: feed, Source: "aggregated", Preferred: strings.Join(prefs, ","),
		PreferredFallback: preferredFallback, Cached: cached,
	})
}

// filterNewsForScope 隐藏当前账号无交易资格的关联股票；全部关联股票受限时整条隐藏。
func filterNewsForScope(feed news.Feed, scope *eligibility.Scope) news.Feed {
	if scope == nil {
		return feed
	}
	filterItem := func(it model.NewsItem) (model.NewsItem, bool) {
		if len(it.RelatedStocks) == 0 {
			return it, true
		}
		kept := make([]model.NewsStock, 0, len(it.RelatedStocks))
		for _, s := range it.RelatedStocks {
			if scope.AllowsStock(s.Code, s.Name) {
				kept = append(kept, s)
			}
		}
		if len(kept) == 0 {
			return it, false
		}
		it.RelatedStocks = kept
		return it, true
	}
	for i := range feed.Sections {
		out := make([]model.NewsItem, 0, len(feed.Sections[i].Items))
		for _, it := range feed.Sections[i].Items {
			if kept, ok := filterItem(it); ok {
				out = append(out, kept)
			}
		}
		feed.Sections[i].Items = out
		feed.Sections[i].Count = len(out)
	}
	out := make([]model.NewsItem, 0, len(feed.Items))
	for _, it := range feed.Items {
		if kept, ok := filterItem(it); ok {
			out = append(out, kept)
		}
	}
	feed.Items = out
	return feed
}

// newsSourceSummary 用于健康页/日志的简短摘要。
func newsSourceSummary(feed news.Feed) string {
	return fmt.Sprintf("%d/%d 来源可用，%d 条资讯", feed.Stats.SourcesOK, feed.Stats.SourcesTotal, feed.Stats.Total)
}
