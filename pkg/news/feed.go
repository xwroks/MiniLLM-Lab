package news

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/model"
)

// Feed 是一次聚合后的资讯快照。
type Feed struct {
	Version      string           `json:"version"`
	GeneratedAt  string           `json:"generated_at"`
	RefreshSec   int              `json:"refresh_sec"`
	Sections     []Section        `json:"sections"`
	Channels     []Section        `json:"channels,omitempty"`
	Events       []EventCluster   `json:"events,omitempty"`
	Recommended  []model.NewsItem `json:"recommended,omitempty"`
	ReadCount    int              `json:"read_count,omitempty"`
	UnreadCount  int              `json:"unread_count,omitempty"`
	Personalized int              `json:"personalized_count,omitempty"`
	Sort         string           `json:"sort,omitempty"`
	Personal     bool             `json:"personal,omitempty"`
	UnreadOnly   bool             `json:"unread_only,omitempty"`
	Items        []model.NewsItem `json:"items"`
	Sources      []SourceStatus   `json:"sources"`
	Stats        Stats            `json:"stats"`
}

// Clone 深拷贝 Feed 的可变切片，避免 Decorate 修改全局缓存。
func Clone(f Feed) Feed {
	out := f
	out.Items = append([]model.NewsItem(nil), f.Items...)
	out.Sources = append([]SourceStatus(nil), f.Sources...)
	out.Sections = make([]Section, len(f.Sections))
	for i, s := range f.Sections {
		out.Sections[i] = s
		out.Sections[i].Items = append([]model.NewsItem(nil), s.Items...)
	}
	out.Channels = make([]Section, len(f.Channels))
	for i, s := range f.Channels {
		out.Channels[i] = s
		out.Channels[i].Items = append([]model.NewsItem(nil), s.Items...)
	}
	out.Events = make([]EventCluster, len(f.Events))
	for i, e := range f.Events {
		out.Events[i] = e
		out.Events[i].Items = append([]model.NewsItem(nil), e.Items...)
	}
	out.Recommended = append([]model.NewsItem(nil), f.Recommended...)
	return out
}

// EventCluster 是同一事件跨媒体、跨时间的演进簇。
type EventCluster struct {
	ID            string           `json:"id"`
	Title         string           `json:"title"`
	Category      string           `json:"category"`
	CategoryLabel string           `json:"category_label,omitempty"`
	FirstAt       string           `json:"first_at"`
	LastAt        string           `json:"last_at"`
	Count         int              `json:"count"`
	Sources       int              `json:"sources"`
	Sentiment     float64          `json:"sentiment"`
	Items         []model.NewsItem `json:"items"`
}

// Section 是一个资讯板块。
type Section struct {
	ID       string           `json:"id"`
	Title    string           `json:"title"`
	Subtitle string           `json:"subtitle"`
	Count    int              `json:"count"`
	Items    []model.NewsItem `json:"items"`
}

// Stats 是资讯页顶部统计口径。
type Stats struct {
	Total          int     `json:"total"`
	Sections       int     `json:"sections"`
	SourcesOK      int     `json:"sources_ok"`
	SourcesTotal   int     `json:"sources_total"`
	Fresh30m       int     `json:"fresh_30m"`
	Corroborated   int     `json:"corroborated"`
	AvgReliability float64 `json:"avg_reliability"`
	CoveragePct    float64 `json:"coverage_pct"`
	LatestAt       string  `json:"latest_at"`
}

// RefreshSec 是前台倒计时与后台巡检的统一间隔。
const RefreshSec = 60

// Build 并发抓取全部资讯源，完成标准化、分类、去重、可靠性评分和板块组装。
func (s *Service) Build(ctx context.Context) Feed {
	now := time.Now().In(cst)
	specs := sourceSpecs()
	results := make([]SourceStatus, len(specs))
	rawBySource := make([][]rawItem, len(specs))

	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, spec := range specs {
		wg.Add(1)
		go func(i int, spec SourceSpec) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			srcCtx, cancel := context.WithTimeout(ctx, 14*time.Second)
			defer cancel()
			start := time.Now()
			items, code, err := s.fetchProvider(srcCtx, spec)
			st := SourceStatus{
				SourceID: spec.ID, Name: spec.Name, Provider: spec.Provider,
				Tier: spec.Tier, TierLabel: spec.TierLabel,
				CheckedAt: time.Now().Format("2006-01-02 15:04:05"), StatusCode: code,
				LatencyMS: int(time.Since(start).Milliseconds()), Items: len(items),
			}
			if err != nil {
				st.Health = "error"
				st.Error = clip(err.Error(), 240)
			} else if len(items) == 0 {
				st.Health = "degraded"
				st.Error = "抓取成功但返回 0 条"
			} else {
				st.OK, st.Health = true, "ok"
				st.Items = len(items)
			}
			results[i], rawBySource[i] = st, items
		}(i, spec)
	}
	wg.Wait()
	sortStatuses(results)

	statusByID := map[string]SourceStatus{}
	for _, st := range results {
		statusByID[st.SourceID] = st
	}

	var all []model.NewsItem
	for i, spec := range specs {
		st := results[i]
		for _, raw := range rawBySource[i] {
			at := raw.PublishedAt
			if at.IsZero() {
				at = now.Add(-2 * time.Minute)
			}
			if now.Sub(at) > 72*time.Hour {
				continue
			}
			cat := classifyNews(raw.Title, raw.Summary, raw.Hint)
			meta := categoryMetaOf(cat)
			item := model.NewsItem{
				Title: raw.Title, Summary: raw.Summary, Source: raw.Source,
				Provider: raw.Provider, SourceID: spec.ID,
				Time: displayNewsTime(at), PublishedAt: at.Format(time.RFC3339),
				URL: raw.URL, Sentiment: sentimentOf(raw.Title + " " + raw.Summary),
				Category: meta.ID, CategoryLabel: meta.Title,
				Corroborated: 1, RelatedStocks: mergeStocks(raw.Stocks),
				Tags: appendUnique(nil, raw.Tags...),
			}
			score, tier, tierLabel := reliabilityScore(spec, raw.Source, at, st.OK, 1, now)
			item.Reliability, item.Tier, item.TierLabel = score, tier, tierLabel
			all = append(all, item)
		}
	}
	all = dedupeItems(all)
	for i := range all {
		spec, _ := specByID(all[i].SourceID)
		st := statusByID[all[i].SourceID]
		at, _ := time.Parse(time.RFC3339, all[i].PublishedAt)
		score, tier, tierLabel := reliabilityScore(spec, all[i].Source, at, st.OK, all[i].Corroborated, now)
		all[i].Reliability, all[i].Tier, all[i].TierLabel = score, tier, tierLabel
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Reliability != all[j].Reliability {
			return all[i].Reliability > all[j].Reliability
		}
		return all[i].PublishedAt > all[j].PublishedAt
	})

	feed := Feed{
		Version: "4.16", GeneratedAt: now.Format("2006-01-02 15:04:05"),
		RefreshSec: RefreshSec, Items: all, Sources: results,
	}
	used := map[string]bool{}
	for _, cat := range categoryOrder {
		meta := categoryMetaOf(cat)
		limit := 12
		candidates := all
		if cat == "china-market" {
			candidates = filterChinaMarket(all)
		} else if cat != "headline" {
			candidates = filterCategory(all, cat)
		}
		if cat != "headline" {
			candidates = excludeUsed(candidates, used)
		}
		items := takeDiverse(candidates, limit)
		if cat != "headline" {
			for _, it := range items {
				used[it.Title] = true
			}
		}
		feed.Sections = append(feed.Sections, Section{
			ID: meta.ID, Title: meta.Title, Subtitle: meta.Subtitle, Count: len(items), Items: items,
		})
	}
	feed.Stats = feedStats(feed, now)
	return feed
}

func filterCategory(items []model.NewsItem, cat string) []model.NewsItem {
	out := make([]model.NewsItem, 0, len(items))
	for _, it := range items {
		if it.Category == cat {
			out = append(out, it)
		}
	}
	return out
}

// filterChinaMarket 让 A 股板块同时覆盖「市场类」与「有 A 股关联标的」的资讯，
// 并补入标题/摘要直接指向 A 股交易与资金面的公司/行业资讯，避免板块候选过少。
func filterChinaMarket(items []model.NewsItem) []model.NewsItem {
	out := make([]model.NewsItem, 0, len(items))
	for _, it := range items {
		if it.Category == "china-market" {
			out = append(out, it)
			continue
		}
		if it.Category == "manufacturing" || it.Category == "finance-news" {
			// 制造业 / 财经信息是独立精选板块，避免被 A 股市场先消费掉。
			continue
		}
		if hasAShareStock(it.RelatedStocks) && it.Category != "macro-policy" && it.Category != "headline" {
			out = append(out, it)
			continue
		}
		if it.Category == "macro-policy" && hasCapitalMarketSignal(it.Title+" "+it.Summary) {
			out = append(out, it)
		}
	}
	return out
}

var capitalMarketSignals = []string{
	"资本市场", "稳市", "券商", "权益市场", "政策底", "a股", "沪指",
	"上证指数", "成交额", "北向资金", "涨停", "跌停", "龙虎榜",
}

func hasCapitalMarketSignal(text string) bool {
	text = strings.ToLower(text)
	for _, w := range capitalMarketSignals {
		if strings.Contains(text, w) {
			return true
		}
	}
	return false
}

func hasAShareStock(stocks []model.NewsStock) bool {
	for _, s := range stocks {
		if strings.HasPrefix(s.Code, "sh") || strings.HasPrefix(s.Code, "sz") || strings.HasPrefix(s.Code, "bj") {
			return true
		}
	}
	return false
}

func excludeUsed(items []model.NewsItem, used map[string]bool) []model.NewsItem {
	out := make([]model.NewsItem, 0, len(items))
	for _, it := range items {
		if !used[it.Title] {
			out = append(out, it)
		}
	}
	return out
}

func takeDiverse(items []model.NewsItem, limit int) []model.NewsItem {
	out := make([]model.NewsItem, 0, limit)
	mediaCount := map[string]int{}
	sourceCount := map[string]int{}
	maxMedia := 2
	maxSource := limit/2 + 1
	for _, it := range items {
		if mediaCount[it.Source] >= maxMedia || sourceCount[it.SourceID] >= maxSource {
			continue
		}
		out = append(out, it)
		mediaCount[it.Source]++
		sourceCount[it.SourceID]++
		if len(out) >= limit {
			return out
		}
	}
	return out
}

func feedStats(feed Feed, now time.Time) Stats {
	st := Stats{Total: len(feed.Items), Sections: len(feed.Sections), SourcesTotal: len(feed.Sources)}
	var sum float64
	for _, s := range feed.Sources {
		if s.OK {
			st.SourcesOK++
		}
	}
	if st.SourcesTotal > 0 {
		st.CoveragePct = float64(st.SourcesOK) / float64(st.SourcesTotal) * 100
	}
	for _, it := range feed.Items {
		sum += it.Reliability
		if it.Corroborated >= 2 {
			st.Corroborated++
		}
		if at, err := time.Parse(time.RFC3339, it.PublishedAt); err == nil && now.Sub(at) <= 30*time.Minute {
			st.Fresh30m++
		}
		if it.PublishedAt > st.LatestAt {
			st.LatestAt = it.PublishedAt
		}
	}
	if st.Total > 0 {
		st.AvgReliability = sum / float64(st.Total)
	}
	return st
}

func displayNewsTime(at time.Time) string {
	if at.IsZero() {
		return "刚刚"
	}
	local := at.In(cst)
	now := time.Now().In(cst)
	if local.Format("2006-01-02") == now.Format("2006-01-02") {
		return local.Format("15:04")
	}
	return local.Format("01-02 15:04")
}

// FilterSources 按用户选择的来源过滤板块与条目；ids 为空表示不过滤。
func FilterSources(feed Feed, ids []string) Feed {
	if len(ids) == 0 {
		return feed
	}
	allowed := map[string]bool{}
	for _, id := range ids {
		allowed[id] = true
	}
	feed.Items = filterItemsBySource(feed.Items, allowed)
	for i := range feed.Sections {
		feed.Sections[i].Items = filterItemsBySource(feed.Sections[i].Items, allowed)
		feed.Sections[i].Count = len(feed.Sections[i].Items)
	}
	feed.Recommended = filterItemsBySource(feed.Recommended, allowed)
	for i := range feed.Channels {
		feed.Channels[i].Items = filterItemsBySource(feed.Channels[i].Items, allowed)
		feed.Channels[i].Count = len(feed.Channels[i].Items)
	}
	events := make([]EventCluster, 0, len(feed.Events))
	for i := range feed.Events {
		feed.Events[i].Items = filterItemsBySource(feed.Events[i].Items, allowed)
		if len(feed.Events[i].Items) == 0 {
			continue
		}
		feed.Events[i].Count = len(feed.Events[i].Items)
		events = append(events, feed.Events[i])
	}
	feed.Events = events
	sources := make([]SourceStatus, 0, len(feed.Sources))
	for _, s := range feed.Sources {
		if allowed[s.SourceID] {
			sources = append(sources, s)
		}
	}
	feed.Sources = sources
	feed.Stats = feedStats(feed, time.Now().In(cst))
	return feed
}

func filterItemsBySource(items []model.NewsItem, allowed map[string]bool) []model.NewsItem {
	out := make([]model.NewsItem, 0, len(items))
	for _, it := range items {
		if allowed[it.SourceID] {
			out = append(out, it)
		}
	}
	return out
}

// Recalculate 在外部过滤后重算统计。feed.Items 是去重后的全量条目，
// 板块只保留各板块精选，不能用板块拼接反推总量。
func Recalculate(feed Feed) Feed {
	feed.Stats = feedStats(feed, time.Now().In(cst))
	return feed
}

// SourceSummary 返回一句来源可用性摘要，供日志和旧接口字段使用。
func SourceSummary(feed Feed) string {
	return fmt.Sprintf("%d/%d sources ok, %d items", feed.Stats.SourcesOK, feed.Stats.SourcesTotal, feed.Stats.Total)
}
