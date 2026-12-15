package main

import (
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/news"
)

func TestFilterNewsByPublishedSourcesZeroPublishedHidesAll(t *testing.T) {
	feed := news.Feed{
		Items: []model.NewsItem{
			{Title: "a", SourceID: "eastmoney-news"},
			{Title: "b", SourceID: "sina-news"},
		},
		Recommended: []model.NewsItem{{Title: "c", SourceID: "eastmoney-news"}},
	}
	out := filterNewsByPublishedSources(feed, nil)
	if len(out.Items) != 0 || len(out.Recommended) != 0 {
		t.Fatalf("零个已发布来源时不应返回任何资讯: items=%d recommended=%d", len(out.Items), len(out.Recommended))
	}
}

func TestFilterNewsByPublishedSourcesOnlyKeepsAllowed(t *testing.T) {
	feed := news.Feed{
		Items: []model.NewsItem{
			{Title: "a", SourceID: "eastmoney-news"},
			{Title: "b", SourceID: "sina-news"},
		},
	}
	out := filterNewsByPublishedSources(feed, []string{"sina-news"})
	if len(out.Items) != 1 || out.Items[0].SourceID != "sina-news" {
		t.Fatalf("应只保留已发布来源: %+v", out.Items)
	}
}
