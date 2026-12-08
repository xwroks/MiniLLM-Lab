package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSourceRegistrySeedAndPreferences(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "sources.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	all := db.ListDataSources("", "", false)
	if len(all) != 16 {
		t.Fatalf("seeded sources=%d, want 16", len(all))
	}
	counts := db.SourceCounts()
	if counts["total"].(int) != 11 {
		t.Fatalf("finance data sources=%v, want 11", counts["total"])
	}
	services := db.ServiceSourceCounts()
	if services["total"].(int) != 5 {
		t.Fatalf("service channels=%v, want 5", services["total"])
	}
	news := db.ListDataSources("news", "", true)
	if len(news) != 2 {
		t.Fatalf("news sources=%d, want 2", len(news))
	}
	market := db.ListDataSources("market", "", true)
	for _, s := range market {
		if s.UserSelectable != 0 {
			t.Fatalf("market source %s must not be user-selectable", s.ID)
		}
	}
	search := db.ListDataSources("search", "", true)
	if len(search) != 1 || search[0].Provider != "builtin" {
		t.Fatalf("P0 published search=%+v, want only builtin", search)
	}

	u, err := db.CreateUser("source_user", "h", "s", "来源用户", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SaveUserSourcePrefs(u.ID, "news", []string{"sina-news", "eastmoney-news"}); err != nil {
		t.Fatal(err)
	}
	prefs := db.ListUserSourcePrefs(u.ID, "news")
	if len(prefs) != 2 || prefs[0].SourceID != "sina-news" || prefs[1].Priority != 2 {
		t.Fatalf("prefs=%+v", prefs)
	}
	if err := db.SaveUserSourcePrefs(u.ID, "news", nil); err != nil {
		t.Fatal(err)
	}
	if got := db.ListUserSourcePrefs(u.ID, "news"); len(got) != 0 {
		t.Fatalf("reset prefs=%+v", got)
	}

	if err := db.AddSourceUsage(u.ID, "eastmoney-news", 3, 1, 0.01, 120); err != nil {
		t.Fatal(err)
	}
	if err := db.AddSourceUsage(u.ID, "eastmoney-news", 2, 0, 0.02, 80); err != nil {
		t.Fatal(err)
	}
	summary := db.SourceUsageSummary(u.ID)
	if got := summary["calls"].(int); got != 5 {
		t.Fatalf("calls=%d, want 5", got)
	}
	if got := summary["failures"].(int); got != 1 {
		t.Fatalf("failures=%d, want 1", got)
	}
	if items := summary["items"].([]map[string]any); len(items) == 0 {
		t.Fatal("usage items empty")
	}

	if err := db.SetDataSourcePublished("sina-news", false); err != nil {
		t.Fatal(err)
	}
	if got := db.ListDataSources("news", "", true); len(got) != 1 {
		t.Fatalf("published news=%d, want 1", len(got))
	}
	if err := db.UpdateDataSourceHealth("tencent-qfq", "degraded", 88, time.Now().Format("2006-01-02 15:04:05"), "timeout"); err != nil {
		t.Fatal(err)
	}
	if s, ok := db.GetDataSource("tencent-qfq"); !ok || s.Health != "degraded" || s.LatencyMS != 88 {
		t.Fatalf("health update=%+v ok=%v", s, ok)
	}
}

func TestDataSourceCRUDAndHealthSettings(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "source_crud.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	custom := DataSource{
		ID: "qa-source-1", Category: "search", Name: "验收测试源", Provider: "qa",
		Endpoint: "https://example.com", ProbePath: "/health", Status: "active",
		Priority: 99, Weight: 1, QuotaDaily: 10, QuotaNote: "测试用",
	}
	if err := db.CreateDataSource(custom); err != nil {
		t.Fatal(err)
	}
	got, ok := db.GetDataSource(custom.ID)
	if !ok || got.Name != custom.Name || got.ProbePath != "/health" || got.Endpoint != custom.Endpoint {
		t.Fatalf("created=%+v ok=%v", got, ok)
	}
	if IsBuiltinDataSource(custom.ID) {
		t.Fatal("custom source must not be builtin")
	}
	got.Name = "验收测试源-已改"
	got.Priority = 7
	got.Published = 1
	got.UserSelectable = 1
	if err := db.UpdateDataSource(got); err != nil {
		t.Fatal(err)
	}
	got, _ = db.GetDataSource(custom.ID)
	if got.Name != "验收测试源-已改" || got.Priority != 7 || got.Published != 1 || got.UserSelectable != 1 {
		t.Fatalf("updated=%+v", got)
	}

	if enabled, interval, last := db.SourceHealthSettings(); enabled || interval != 300 || last != "" {
		t.Fatalf("default health settings enabled=%v interval=%d last=%q", enabled, interval, last)
	}
	if err := db.SetSourceHealthSettings(true, 600); err != nil {
		t.Fatal(err)
	}
	if enabled, interval, _ := db.SourceHealthSettings(); !enabled || interval != 600 {
		t.Fatalf("health settings enabled=%v interval=%d", enabled, interval)
	}
	if err := db.MarkSourceHealthRun("2026-12-07 19:00:00"); err != nil {
		t.Fatal(err)
	}
	if _, _, last := db.SourceHealthSettings(); last != "2026-12-07 19:00:00" {
		t.Fatalf("last run=%q", last)
	}
	if err := db.AddSourceHealthCheck(SourceHealthCheck{
		SourceID: custom.ID, TriggerType: "manual", Health: "ok", StatusCode: 200, LatencyMS: 12,
		CheckedAt: "2026-12-07 19:00:00",
	}); err != nil {
		t.Fatal(err)
	}
	if checks := db.ListSourceHealthChecks(5); len(checks) != 1 || checks[0].SourceID != custom.ID || checks[0].Health != "ok" {
		t.Fatalf("checks=%+v", checks)
	}
	if err := db.DeleteDataSource(custom.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := db.GetDataSource(custom.ID); ok {
		t.Fatal("custom source should be deleted")
	}
	if checks := db.ListSourceHealthChecks(5); len(checks) != 0 {
		t.Fatalf("health checks should be removed: %+v", checks)
	}
}
