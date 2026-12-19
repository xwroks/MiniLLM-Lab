package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestDailyReviewUIEntries(t *testing.T) {
	for _, want := range []string{
		`id="dailyReviewCard"`, `id="drDateSel"`, `id="drBody"`, `class="ph-side dr-controls"`,
		`id="s-daily"`, `data-s="daily"`, `if(s === 'daily') loadDailyReview();`,
		`function drRender(rv){`, `async function loadDailyReview(date){`, `function drToggleList(btn, id){`,
		`class="dr-hero"`, `dr-verdict`, `dr-main-grid`, `dr-list-2col`, `drTagOf`,
		`id="drArchiveList"`, `async function loadReviewArchive(){`, `function openDailyReview(date){`,
		`/api/daily-review?date=`, `/api/daily-review?limit=15`,
		`复盘`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("玩家端缺少界面元素 %q", want)
		}
	}
	for _, want := range []string{
		`{id:'daily',label:'复盘'}`,
		`daily:v46DailyReviewPanel`,
		`function v46DailyReviewPanel(panel){`,
		`/api/admin/daily-reviews?full=1&uid=`,
		`v46DrGenerateAll()`,
	} {
		if !strings.Contains(adminPageHTML, want) {
			t.Errorf("管理端缺少界面元素 %q", want)
		}
	}
}

func TestAdminDailyReviewDetailAPI(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "review_detail.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("review_detail_u", "h", "s", "详情用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	us := db.User(u.ID)
	if err := us.SaveDailyReview(&model.DailyReview{
		Date: "2026-12-17", NextTradingDate: "2026-12-18", Status: "complete",
		Summary: "复盘摘要", PriorContext: "先导上下文",
		Assessment: model.NextDayAssessment{BiasLabel: "偏多", Score: 65, KeyPoints: []string{"要点A"}},
	}); err != nil {
		t.Fatal(err)
	}
	a := &app{db: db}
	rec := httptest.NewRecorder()
	a.handleAdminDailyReviews(rec, httptest.NewRequest(http.MethodGet, "/api/admin/daily-reviews?full=1&uid="+strconv.FormatInt(u.ID, 10)+"&date=2026-12-17", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"prior_context":"先导上下文"`) || !strings.Contains(rec.Body.String(), `"summary":"复盘摘要"`) {
		t.Fatalf("detail api mismatch: %s", rec.Body.String())
	}
}
