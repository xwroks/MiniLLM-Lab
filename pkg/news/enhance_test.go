package news

import (
	"strings"
	"testing"

	"aiguling/pkg/model"
)

func TestDecorateSortPinnedReadAndKey(t *testing.T) {
	it := model.NewsItem{Title: "央行政策引发市场暴跌", Category: "macro-policy", CategoryLabel: "宏观政策",
		Reliability: 96, Corroborated: 3, PublishedAt: "2026-12-08T10:00:00+08:00", SourceID: "sina-news"}
	read := ItemKey(it)
	feed := Feed{Items: []model.NewsItem{it}, Sections: []Section{{ID: "macro-policy", Title: "宏观", Items: []model.NewsItem{it}}}}
	out := Decorate(feed, nil, map[string]bool{read: true}, "latest", true, false)
	if len(out.Items) != 1 || out.Items[0].Key == "" || !out.Items[0].Read || !out.Items[0].Pinned {
		t.Fatalf("decorated=%+v", out.Items)
	}
	if out.Items[0].RiskLevel == "" {
		t.Fatal("政策关键字应产生风险/提示标签")
	}
	if out.Sort != "latest" || out.ReadCount != 1 {
		t.Fatalf("sort=%s read=%d", out.Sort, out.ReadCount)
	}
}

func TestBuildEventsGroupsByConceptWithoutStock(t *testing.T) {
	items := []model.NewsItem{
		{Title: "AI 算力需求增长", Category: "tech", CategoryLabel: "科技", Concepts: []string{"AI算力"}, PublishedAt: "2026-12-08T10:00:00+08:00"},
		{Title: "算力基础设施投资", Category: "tech", CategoryLabel: "科技", Concepts: []string{"AI算力"}, PublishedAt: "2026-12-08T11:00:00+08:00"},
	}
	events := BuildEvents(items, 10)
	if len(events) != 1 || events[0].Count != 2 {
		t.Fatalf("events=%+v", events)
	}
}

func TestExtractArticleTextPrefersParagraphs(t *testing.T) {
	raw := `<html><nav>A股 港股 美股</nav><p>第一段正文，包含市场信息与公司动态。</p><p>第二段正文，继续说明资金流向和风险提示。</p></html>`
	got := extractArticleText(raw)
	if strings.Contains(got, "A股 港股") {
		t.Fatalf("导航文本泄漏: %s", got)
	}
	if !strings.Contains(got, "第一段正文") || !strings.Contains(got, "第二段正文") {
		t.Fatalf("正文缺失: %s", got)
	}
}
