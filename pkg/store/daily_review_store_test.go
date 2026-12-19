package store

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
)

func TestDailyReviewStoreRoundTrip(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "daily_review.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("review_owner", "h", "s", "复盘用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.CreateUser("review_other", "h", "s", "其他用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	us := db.User(u.ID)
	r1 := &model.DailyReview{
		Date: "2026-12-17", NextTradingDate: "2026-12-18", Status: "complete", Trigger: "auto",
		GeneratedAt: "2026-12-17 15:35:00", Summary: "第一日复盘",
		Trading:      model.TradingReview{TotalAssets: 101500, DayPnL: 1500, DayRetPct: 1.5},
		Decisions:    model.DecisionReview{Total: 3, Executed: 2, ModeCounts: map[string]int{"auto": 3}},
		Data:         model.DataReview{Traces: 2, TraceModels: []string{"deepseek-v4.1-flash"}},
		Logs:         model.LogReview{Total: 5, Errors: 1},
		Assessment:   model.NextDayAssessment{Bias: "bull", BiasLabel: "偏多", Score: 74, RiskLevel: "low"},
		PriorContext: "复盘先导上下文",
	}
	if err := us.SaveDailyReview(r1); err != nil {
		t.Fatal(err)
	}
	r2 := &model.DailyReview{Date: "2026-12-18", Status: "partial", Summary: "第二日复盘"}
	if err := us.SaveDailyReview(r2); err != nil {
		t.Fatal(err)
	}
	if !us.HasDailyReview("2026-12-17") || us.HasDailyReview("2026-12-16") {
		t.Fatal("HasDailyReview mismatch")
	}
	got, err := us.LoadDailyReview("2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != u.ID || got.Trading.DayPnL != 1500 || got.Assessment.Bias != "bull" || got.PriorContext != "复盘先导上下文" || got.Decisions.ModeCounts["auto"] != 3 {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
	before, err := us.LatestDailyReviewBefore("2026-12-19")
	if err != nil || before == nil || before.Date != "2026-12-18" {
		t.Fatalf("latest before mismatch: %+v err=%v", before, err)
	}
	before, err = us.LatestDailyReviewBefore("2026-12-17")
	if err == nil && before != nil {
		t.Fatal("LatestDailyReviewBefore must be strictly before date")
	}
	// 其他用户完全隔离
	if db.User(other.ID).HasDailyReview("2026-12-17") {
		t.Fatal("review leaked across users")
	}
	// 覆盖保存保持幂等且更新摘要
	r1.Summary = "重算复盘"
	if err := us.SaveDailyReview(r1); err != nil {
		t.Fatal(err)
	}
	again, _ := us.LoadDailyReview("2026-12-17")
	if again == nil || again.Summary != "重算复盘" {
		t.Fatalf("upsert failed: %+v", again)
	}
	list := us.ListDailyReviews(10)
	if len(list) != 2 || list[0].Date != "2026-12-18" {
		t.Fatalf("list order mismatch: %+v", list)
	}
	rows := db.AdminDailyReviews(u.ID, "2026-12-17", 10)
	if len(rows) != 1 || rows[0]["summary"] != "重算复盘" {
		t.Fatalf("admin list mismatch: %+v", rows)
	}
}
