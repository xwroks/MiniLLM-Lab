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
	if len(all) < 14 {
		t.Fatalf("seeded sources=%d, want >=14", len(all))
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
