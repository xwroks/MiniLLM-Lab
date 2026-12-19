package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestReviewTargetDate(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "review_target.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_ = db.SetCalendar("2026-12-17", true, "")
	_ = db.SetCalendar("2026-12-18", true, "")
	_ = db.SetCalendar("2026-12-19", false, "")
	_ = db.SetCalendar("2026-12-20", false, "")
	cst := time.FixedZone("CST", 8*3600)
	cases := []struct {
		now  time.Time
		want string
	}{
		{time.Date(2026, 12, 17, 15, 36, 0, 0, cst), "2026-12-17"}, // 收盘后生成当日
		{time.Date(2026, 12, 17, 15, 0, 0, 0, cst), "2026-12-16"},  // 未收盘 -> 上一交易日（无记录按周三）
		{time.Date(2026, 12, 18, 9, 0, 0, 0, cst), "2026-12-17"},   // 次日开盘前补跑上一交易日
		{time.Date(2026, 12, 19, 10, 0, 0, 0, cst), "2026-12-18"},  // 周六补周五
	}
	for _, c := range cases {
		if got := reviewTargetDate(db, c.now); got != c.want {
			t.Fatalf("target(%s)=%s want %s", c.now, got, c.want)
		}
	}
}

func TestDailyReviewHandlers(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "review_api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("review_api_u", "h", "s", "复盘接口用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	_ = db.SetCalendar("2026-12-17", true, "")
	_ = db.SetCalendar("2026-12-18", true, "")
	a := &app{db: db, uid: u.ID}
	if a.handlerFor("/api/daily-review") == nil || a.handlerFor("/api/admin/daily-reviews") == nil {
		t.Fatal("daily review routes are not registered")
	}

	// 未生成时明确返回错误
	rec := httptest.NewRecorder()
	a.handleDailyReview(rec, httptest.NewRequest(http.MethodGet, "/api/daily-review?date=2026-12-17", nil))
	var miss map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &miss)
	if miss["ok"] != false {
		t.Fatalf("expected missing review error, got %s", rec.Body.String())
	}

	// 管理端手动生成指定会员历史交易日复盘
	body := bytes.NewBufferString(`{"action":"generate","uid":` + reviewJSONInt(u.ID) + `,"date":"2026-12-17","force":true}`)
	rec = httptest.NewRecorder()
	a.handleAdminDailyReviews(rec, httptest.NewRequest(http.MethodPost, "/api/admin/daily-reviews", body))
	var gen struct {
		OK        bool             `json:"ok"`
		Generated int              `json:"generated"`
		Items     []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &gen); err != nil || !gen.OK || gen.Generated != 1 || len(gen.Items) != 1 {
		t.Fatalf("admin generate failed: code=%d body=%s err=%v", rec.Code, rec.Body.String(), err)
	}
	rv, err := db.User(u.ID).LoadDailyReview("2026-12-17")
	if err != nil || rv == nil || rv.NextTradingDate != "2026-12-18" {
		t.Fatalf("review not stored: %+v err=%v", rv, err)
	}

	// 玩家端读取单日复盘
	rec = httptest.NewRecorder()
	a.handleDailyReview(rec, httptest.NewRequest(http.MethodGet, "/api/daily-review?date=2026-12-17", nil))
	var got struct {
		OK     bool               `json:"ok"`
		Review *model.DailyReview `json:"review"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !got.OK || got.Review == nil || got.Review.Date != "2026-12-17" {
		t.Fatalf("player review fetch failed: %s err=%v", rec.Body.String(), err)
	}
	if !strings.Contains(got.Review.PriorContext, "复盘交易日：2026-12-17") {
		t.Fatalf("prior context missing: %s", got.Review.PriorContext)
	}

	// 玩家端最近列表
	rec = httptest.NewRecorder()
	a.handleDailyReview(rec, httptest.NewRequest(http.MethodGet, "/api/daily-review", nil))
	var list struct {
		OK     bool                `json:"ok"`
		Latest *model.DailyReview  `json:"latest"`
		Items  []model.DailyReview `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || !list.OK || list.Latest == nil || len(list.Items) != 1 {
		t.Fatalf("player review list failed: %s err=%v", rec.Body.String(), err)
	}

	// 管理端列表可筛会员与日期
	rec = httptest.NewRecorder()
	a.handleAdminDailyReviews(rec, httptest.NewRequest(http.MethodGet, "/api/admin/daily-reviews?uid="+reviewJSONInt(u.ID)+"&date=2026-12-17", nil))
	var adminList struct {
		OK    bool             `json:"ok"`
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &adminList); err != nil || !adminList.OK || len(adminList.Items) != 1 {
		t.Fatalf("admin list failed: %s err=%v", rec.Body.String(), err)
	}
	if _, ok := adminList.Items[0]["assessment"].(map[string]any); !ok {
		t.Fatalf("admin list missing parsed assessment: %+v", adminList.Items[0])
	}

	// 非交易日与未收盘保护
	rec = httptest.NewRecorder()
	a.handleAdminDailyReviews(rec, httptest.NewRequest(http.MethodPost, "/api/admin/daily-reviews", bytes.NewBufferString(`{"action":"generate","date":"2026-12-19"}`)))
	if !strings.Contains(rec.Body.String(), "非交易日") {
		t.Fatalf("expected non-trading-day rejection, got %s", rec.Body.String())
	}
	_ = db.SetCalendar("2099-01-01", true, "")
	rec = httptest.NewRecorder()
	a.handleAdminDailyReviews(rec, httptest.NewRequest(http.MethodPost, "/api/admin/daily-reviews", bytes.NewBufferString(`{"action":"generate","date":"2099-01-01"}`)))
	if !strings.Contains(rec.Body.String(), "未来日期") {
		t.Fatalf("expected future-date rejection, got %s", rec.Body.String())
	}
}

func reviewJSONInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
