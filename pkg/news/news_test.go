package news

import (
	"testing"

	"aiguling/pkg/model"
)

func TestClassifyNewsBoard(t *testing.T) {
	cases := []struct {
		title string
		hint  string
		want  string
	}{
		{"央行宣布降准 0.5 个百分点", "headline", "macro-policy"},
		{"宁德时代公告：拟回购公司股份", "headline", "company"},
		{"纳指收涨 1.2%，美股芯片股走强", "headline", "global-market"},
		{"A 股两市成交额突破 1.8 万亿元", "headline", "china-market"},
		{"11月制造业PMI回升，工业增加值超预期", "headline", "manufacturing"},
		{"多家银行下调存款利率，券商板块走强", "headline", "finance-news"},
	}
	for _, c := range cases {
		got := classifyNews(c.title, "", c.hint)
		if got != c.want {
			t.Fatalf("classify %q = %s, want %s", c.title, got, c.want)
		}
	}
}

func TestCategoryOrder(t *testing.T) {
	want := []string{"headline", "china-market", "macro-policy", "finance-news", "company", "global-market", "industry", "tech", "manufacturing"}
	if len(categoryOrder) != len(want) {
		t.Fatalf("categoryOrder len=%d, want %d", len(categoryOrder), len(want))
	}
	for i, id := range want {
		if categoryOrder[i] != id {
			t.Fatalf("categoryOrder[%d]=%s, want %s", i, categoryOrder[i], id)
		}
	}
}

func TestDedupeCorroboratesMultipleSources(t *testing.T) {
	items := []model.NewsItem{
		{Title: "央行开展 5000 亿元 MLF 操作", SourceID: "eastmoney-news", Source: "东方财富"},
		{Title: "央行开展5000亿元MLF操作", SourceID: "sina-news", Source: "新浪财经"},
	}
	got := dedupeItems(items)
	if len(got) != 1 || got[0].Corroborated != 2 || got[0].Fingerprint == "" {
		t.Fatalf("dedupe got=%+v", got)
	}
}

func TestTakeDiverseEnforcesMediaCap(t *testing.T) {
	items := make([]model.NewsItem, 0, 10)
	for i := 0; i < 8; i++ {
		items = append(items, model.NewsItem{Title: "同一个媒体", Source: "同花顺", SourceID: "ths-news"})
	}
	for i := 0; i < 2; i++ {
		items = append(items, model.NewsItem{Title: "其他媒体", Source: "新浪财经", SourceID: "sina-news"})
	}
	got := takeDiverse(items, 12)
	if len(got) != 4 {
		t.Fatalf("diverse len=%d, want 4", len(got))
	}
	counts := map[string]int{}
	for _, it := range got {
		counts[it.Source]++
	}
	if counts["同花顺"] > 2 || counts["新浪财经"] > 2 {
		t.Fatalf("media cap violated: %+v", counts)
	}
}

func TestFilterSourcesKeepsPublishedOnly(t *testing.T) {
	feed := Feed{
		Items: []model.NewsItem{
			{Title: "A", SourceID: "sina-news"},
			{Title: "B", SourceID: "ths-news"},
		},
		Sections: []Section{{ID: "headline", Title: "要闻", Items: []model.NewsItem{
			{Title: "A", SourceID: "sina-news"},
			{Title: "B", SourceID: "ths-news"},
		}}},
	}
	got := FilterSources(feed, []string{"sina-news"})
	if len(got.Items) != 1 || got.Items[0].Title != "A" || len(got.Sections[0].Items) != 1 {
		t.Fatalf("filtered=%+v", got)
	}
	got = Recalculate(got)
	if got.Stats.Total != 1 {
		t.Fatalf("stats total=%d, want 1", got.Stats.Total)
	}
}
