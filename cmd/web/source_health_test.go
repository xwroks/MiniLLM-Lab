package main

import (
	"testing"
	"time"

	"aiguling/pkg/store"
)

func TestSourceCategoryScope(t *testing.T) {
	for _, c := range []string{"market", "news", "search"} {
		if !sourceIsDataCategory(c) || sourceIsServiceCategory(c) {
			t.Fatalf("%s 应为财经数据来源", c)
		}
	}
	for _, c := range []string{"llm", "notify"} {
		if sourceIsDataCategory(c) || !sourceIsServiceCategory(c) {
			t.Fatalf("%s 应为服务通道", c)
		}
	}
	if sourceIsDataCategory("weather") || sourceIsServiceCategory("weather") {
		t.Fatal("非财经分类不应被接受")
	}
}

func TestSourceAdminMapScope(t *testing.T) {
	data := sourceAdminMap(store.DataSource{ID: "eastmoney-news", Category: "news", Name: "财经资讯"})
	if data["data_source"] != true || data["service"] != false || data["scope_label"] != "财经数据" {
		t.Fatalf("财经数据来源 scope 标记错误: %+v", data)
	}
	svc := sourceAdminMap(store.DataSource{ID: "notify-feishu", Category: "notify", Name: "飞书"})
	if svc["data_source"] != false || svc["service"] != true || svc["scope_label"] != "服务通道" {
		t.Fatalf("服务通道 scope 标记错误: %+v", svc)
	}
}

func TestSourceCanPublishProtectsUnintegrated(t *testing.T) {
	if !sourceCanPublish(store.DataSource{ID: "tencent-qfq"}) {
		t.Fatal("内置行情源应允许发布")
	}
	if !sourceCanPublish(store.DataSource{ID: "search-builtin"}) {
		t.Fatal("内置检索应允许发布")
	}
	if sourceCanPublish(store.DataSource{ID: "custom-news-1"}) {
		t.Fatal("自定义来源首版不允许发布")
	}
	if sourceCanPublish(store.DataSource{ID: "search-tavily"}) {
		t.Fatal("未接入的商业检索不允许发布")
	}
}

func TestSourceCanTest(t *testing.T) {
	if sourceCanTest(store.DataSource{Category: "market"}) {
		t.Fatal("无端点的来源不应可测试")
	}
	if !sourceCanTest(store.DataSource{Category: "market", Endpoint: "qt.gtimg.cn"}) {
		t.Fatal("行情源应可测试")
	}
	if sourceCanTest(store.DataSource{Category: "llm", Endpoint: "api.example.com"}) {
		t.Fatal("LLM 来源不做通用 GET 探活")
	}
}

func TestNormalizeSourcePayload(t *testing.T) {
	p := sourcePayload{
		ID: "custom-news-1", Category: "news", Name: "示例资讯", Provider: "example",
		Endpoint: "example.com", ProbePath: "/health", Status: "active",
		Priority: 50, Weight: 1.5, QuotaDaily: 100, QuotaNote: "测试",
	}
	if err := normalizeSourcePayload(&p); err != nil {
		t.Fatalf("合法 payload 被拒绝: %v", err)
	}
	bad := []sourcePayload{
		{ID: "A", Category: "news", Name: "x", Provider: "p"},
		{ID: "custom-news-1", Category: "bad", Name: "x", Provider: "p"},
		{ID: "custom-news-1", Category: "news", Name: "", Provider: "p"},
		{ID: "custom-news-1", Category: "news", Name: "x", Provider: "p", ProbePath: "health"},
		{ID: "custom-news-1", Category: "news", Name: "x", Provider: "p", Endpoint: "127.0.0.1", ProbePath: "/"},
	}
	for i, b := range bad {
		if err := normalizeSourcePayload(&b); err == nil {
			t.Fatalf("非法 payload #%d 未被拒绝: %+v", i, b)
		}
	}
}

func TestHealthDue(t *testing.T) {
	if !healthDue("", 300) {
		t.Fatal("从未运行时应立即检查")
	}
	if healthDue(time.Now().Format("2006-01-02 15:04:05"), 3600) {
		t.Fatal("刚检查过不应立即重复")
	}
	old := time.Now().Add(-2 * time.Hour).Format("2006-01-02 15:04:05")
	if !healthDue(old, 300) {
		t.Fatal("超过间隔应到期")
	}
}
