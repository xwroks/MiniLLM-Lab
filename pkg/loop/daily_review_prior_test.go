package loop

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestPriorReviewContextSelection(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "loop_review.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("loop_review_u", "h", "s", "复盘先导用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	us := db.User(u.ID)
	today := time.Now().Format("2006-01-02")
	prev := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	if err := us.SaveDailyReview(&model.DailyReview{Date: prev, Status: "complete", PriorContext: "PREV_REVIEW_CONTEXT"}); err != nil {
		t.Fatal(err)
	}
	l := &Loop{store: us}
	// 非盘前计划：严格读取今日之前的复盘
	ctx, date := l.priorReviewContext(false)
	if date != prev || !strings.Contains(ctx, "PREV_REVIEW_CONTEXT") {
		t.Fatalf("non-plan context mismatch: date=%s ctx=%q", date, ctx)
	}
	// 盘前计划：当日尚无复盘时回退上一交易日
	ctx, date = l.priorReviewContext(true)
	if date != prev || !strings.Contains(ctx, "PREV_REVIEW_CONTEXT") {
		t.Fatalf("plan fallback mismatch: date=%s ctx=%q", date, ctx)
	}
	// 盘前计划：盘后已生成当日复盘时优先使用当日复盘
	if err := us.SaveDailyReview(&model.DailyReview{Date: today, Status: "complete", PriorContext: "TODAY_REVIEW_CONTEXT"}); err != nil {
		t.Fatal(err)
	}
	ctx, date = l.priorReviewContext(true)
	if date != today || !strings.Contains(ctx, "TODAY_REVIEW_CONTEXT") {
		t.Fatalf("plan today's priority mismatch: date=%s ctx=%q", date, ctx)
	}
	// 非盘前计划依然不能把当天盘后复盘当成“上一交易日”
	ctx, date = l.priorReviewContext(false)
	if date != prev || !strings.Contains(ctx, "PREV_REVIEW_CONTEXT") {
		t.Fatalf("non-plan must ignore today's review: date=%s ctx=%q", date, ctx)
	}
}

func TestPriorReviewContextEmptyWithoutStore(t *testing.T) {
	l := &Loop{}
	if ctx, date := l.priorReviewContext(false); ctx != "" || date != "" {
		t.Fatalf("expected empty context, got date=%s ctx=%q", date, ctx)
	}
}
