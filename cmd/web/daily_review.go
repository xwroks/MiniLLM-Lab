package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/dailyreview"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// daily_review.go 每日收盘复盘模块：
//   - 每日 15:35 后（及次日开盘前补跑）为所有活跃会员生成上一交易日复盘；
//   - 汇总当日交易、自主决策、证据链、AI 流水、运行日志与市场宽度；
//   - 生成下一交易日评估和先导上下文，由 Loop 在每次 LLM 决策前读取注入。

const dailyReviewMinute = 15*60 + 35 // 收盘后 15:35 生成（晚于 15:30 行情/日线落库）

// reviewTargetDate 返回当前应生成/补跑的复盘交易日。
func reviewTargetDate(db *store.DB, now time.Time) string {
	if db == nil {
		return ""
	}
	nowCST := now.In(chinaTZ)
	today := nowCST.Format("2006-01-02")
	if db.IsTradingDay(today) && nowCST.Hour()*60+nowCST.Minute() >= dailyReviewMinute {
		return today
	}
	for i := 1; i <= 20; i++ {
		d := nowCST.AddDate(0, 0, -i).Format("2006-01-02")
		if db.IsTradingDay(d) {
			return d
		}
	}
	return ""
}

func (a *app) dailyReviewLoop(ctx context.Context) {
	a.dailyReviewTick(ctx)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		a.dailyReviewTick(ctx)
	}
}

func (a *app) dailyReviewTick(ctx context.Context) {
	if a.db == nil {
		return
	}
	date := reviewTargetDate(a.db, time.Now())
	if date == "" {
		return
	}
	for _, u := range a.db.ListMembers() {
		if ctx.Err() != nil {
			return
		}
		if u.Status != "active" {
			continue
		}
		if a.db.User(u.ID).HasDailyReview(date) {
			continue
		}
		if _, err := a.generateDailyReview(u.ID, date, "auto", false); err != nil {
			log.Printf("[复盘] 用户%d %s 生成失败: %v", u.ID, date, err)
		}
	}
}

// generateDailyReview 构建并保存某用户某交易日复盘；force=false 时已存在则跳过。
func (a *app) generateDailyReview(uid int64, date, trigger string, force bool) (*model.DailyReview, error) {
	if a.db == nil {
		return nil, errDailyReviewUnavailable
	}
	us := a.db.User(uid)
	if !force && us.HasDailyReview(date) {
		if rv, err := us.LoadDailyReview(date); err == nil {
			return rv, nil
		}
	}
	cfg := config.DefaultConfig()
	if a.cfg != nil && a.cfgMu != nil {
		cfg = a.config()
	}
	game := cfg.EffectiveGame()
	rv, err := dailyreview.Build(a.db, uid, date, dailyreview.Options{
		IndexCode: cfg.Market.IndexCode, MinPositions: game.MinPositions, MaxPositions: game.MaxPositions,
		Now: time.Now(), Trigger: trigger, Force: force,
	})
	if err != nil {
		return nil, err
	}
	if err := us.SaveDailyReview(rv); err != nil {
		return nil, err
	}
	log.Printf("[复盘] 用户%d %s 生成完成：%s", uid, date, rv.Summary)
	return rv, nil
}

type dailyReviewUnavailableError struct{}

func (dailyReviewUnavailableError) Error() string { return "复盘存储不可用" }

var errDailyReviewUnavailable = dailyReviewUnavailableError{}

// handleDailyReview 玩家端 GET /api/daily-review?date=YYYY-MM-DD&limit=10
func (a *app) handleDailyReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]any{"ok": false, "error": "仅支持 GET"})
		return
	}
	if a.db == nil {
		writeJSON(w, map[string]any{"ok": false, "error": "复盘数据暂不可用"})
		return
	}
	us := a.db.User(a.uid)
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "日期格式应为 YYYY-MM-DD"})
			return
		}
		rv, err := us.LoadDailyReview(date)
		if err != nil || rv == nil {
			writeJSON(w, map[string]any{"ok": false, "date": date, "error": "该交易日复盘尚未生成"})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "date": date, "review": rv})
		return
	}
	limit := qInt(r, "limit", 10)
	items := us.ListDailyReviews(limit)
	out := map[string]any{"ok": true, "items": items}
	if len(items) > 0 {
		out["latest"] = items[0]
	}
	writeJSON(w, out)
}

// handleAdminDailyReviews 管理端 GET 列表 / POST 手动生成或补跑复盘。
func (a *app) handleAdminDailyReviews(w http.ResponseWriter, r *http.Request) {
	if a.db == nil {
		writeJSON(w, map[string]any{"ok": false, "error": "复盘数据暂不可用"})
		return
	}
	if r.Method == http.MethodPost {
		var req struct {
			Action string `json:"action"`
			UID    int64  `json:"uid"`
			Date   string `json:"date"`
			Force  bool   `json:"force"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "请求参数无效"})
			return
		}
		if req.Action != "" && req.Action != "generate" {
			writeJSON(w, map[string]any{"ok": false, "error": "不支持的操作"})
			return
		}
		date := strings.TrimSpace(req.Date)
		if date == "" {
			date = reviewTargetDate(a.db, time.Now())
		}
		if date == "" {
			writeJSON(w, map[string]any{"ok": false, "error": "未找到最近交易日"})
			return
		}
		if _, err := time.Parse("2006-01-02", date); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "日期格式应为 YYYY-MM-DD"})
			return
		}
		if !a.db.IsTradingDay(date) {
			writeJSON(w, map[string]any{"ok": false, "error": "非交易日不能生成复盘"})
			return
		}
		nowCST := time.Now().In(chinaTZ)
		today := nowCST.Format("2006-01-02")
		if date > today {
			writeJSON(w, map[string]any{"ok": false, "error": "不能生成未来日期的复盘"})
			return
		}
		if date == today && nowCST.Hour()*60+nowCST.Minute() < dailyReviewMinute {
			writeJSON(w, map[string]any{"ok": false, "error": "当日尚未收盘，不能生成收盘复盘"})
			return
		}
		targets := []int64{}
		if req.UID > 0 {
			if u, err := a.db.GetUserByID(req.UID); err != nil || u == nil {
				writeJSON(w, map[string]any{"ok": false, "error": "用户不存在"})
				return
			}
			targets = append(targets, req.UID)
		} else {
			for _, u := range a.db.ListMembers() {
				if u.Status == "active" {
					targets = append(targets, u.ID)
				}
			}
		}
		generated, skipped := 0, 0
		items := []map[string]any{}
		for _, uid := range targets {
			us := a.db.User(uid)
			if !req.Force && us.HasDailyReview(date) {
				skipped++
				continue
			}
			rv, err := a.generateDailyReview(uid, date, "manual", req.Force)
			if err != nil {
				log.Printf("[复盘] 管理端生成用户%d %s 失败: %v", uid, date, err)
				continue
			}
			generated++
			items = append(items, map[string]any{
				"user_id": uid, "date": rv.Date, "status": rv.Status, "summary": rv.Summary,
				"assessment": rv.Assessment,
			})
		}
		writeJSON(w, map[string]any{"ok": true, "date": date, "generated": generated, "skipped": skipped, "items": items})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]any{"ok": false, "error": "仅支持 GET/POST"})
		return
	}
	uid := int64(qInt(r, "uid", 0))
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "日期格式应为 YYYY-MM-DD"})
			return
		}
	}
	if r.URL.Query().Get("full") == "1" && uid > 0 && date != "" {
		rv, err := a.db.User(uid).LoadDailyReview(date)
		if err != nil || rv == nil {
			writeJSON(w, map[string]any{"ok": false, "error": "该复盘记录不存在"})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "review": rv})
		return
	}
	rows := a.db.AdminDailyReviews(uid, date, qInt(r, "limit", 60))
	for _, row := range rows {
		if raw, ok := row["assessment_json"].(string); ok && raw != "" {
			var a map[string]any
			if json.Unmarshal([]byte(raw), &a) == nil {
				row["assessment"] = a
			}
			delete(row, "assessment_json")
		}
	}
	writeJSON(w, map[string]any{"ok": true, "items": rows})
}

// parseIntQuery 保留给管理端筛选参数扩展使用。
func parseIntQuery(s string, def int64) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || v < 0 {
		return def
	}
	return v
}
