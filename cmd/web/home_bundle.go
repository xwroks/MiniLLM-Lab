package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"aiguling/pkg/autopilot"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/model"
)

// homeBundleResponse 是 GET /api/home 的聚合响应。
// 每个业务段成功时与独立接口的 JSON 形状一致；失败时为 null，并在 errors 中以段名给出原因。
type homeBundleResponse struct {
	OK        bool              `json:"ok"`
	Ledger    any               `json:"ledger"`
	Watchlist any               `json:"watchlist"`
	Indexes   any               `json:"indexes"`
	Rank      any               `json:"rank"`
	Tasks     any               `json:"tasks"`
	Advice    any               `json:"advice"`
	Autopilot any               `json:"autopilot"`
	Trace     any               `json:"trace"`
	Trades    any               `json:"trades"`
	Errors    map[string]string `json:"errors"`
}

func (a *app) ledgerPayload() (any, error) {
	return a.store.RecentDays(30), nil
}

func (a *app) watchlistPayload() (any, error) {
	return a.watchlistDetail(a.uid), nil
}

func (a *app) indexesPayload() (any, error) {
	quotes, err := a.fetchQuotes([]string{"sh000001", "sz399001", "sz399006"})
	if err != nil {
		return nil, fmt.Errorf("指数获取失败: %w", err)
	}
	if a.scope != nil {
		for code, q := range quotes {
			name, _ := q["name"].(string)
			if board := eligibility.IndexBoard(name, code); board != eligibility.BoardUnknown && !a.scope.AllowsBoard(board) {
				delete(quotes, code)
			}
		}
	}
	return quotes, nil
}

func (a *app) rankPayload(date string) (any, error) {
	d, rows := a.arena.Board(date)
	var mine any
	if d != "" {
		mine = a.db.LoadUserRank(d, a.uid)
	}
	history := a.db.UserRankHistory(a.uid, 30)
	return map[string]any{
		"date": d, "rows": rows, "mine": mine, "history": history,
		"settle_time": a.config().EffectiveRank().SettleTime, "top_n": a.config().EffectiveRank().TopN,
		"min_equity": a.config().EffectiveRank().MinEquityForRank,
	}, nil
}

func (a *app) tasksPayload(day string) (any, error) {
	if day == "" {
		day = time.Now().In(chinaTZ).Format("2006-01-02")
	}
	posCount := 0
	if a.acct != nil {
		posCount = len(a.acct.Positions)
	}
	cond := map[string]bool{
		"deposit": a.db.HasUserFlowOn(a.uid, "deposit", day),
		"trade":   a.db.CountTradesOn(a.uid, day) > 0,
		"hold3":   posCount >= 3,
		"advice":  a.db.CountAcceptedAdviceOn(a.uid, day) > 0,
		"rank":    a.db.TaskDone(a.uid, day, "rank"),
	}

	tasks := make([]map[string]any, 0, len(dailyTaskDefs))
	doneCount := 0
	for _, def := range dailyTaskDefs {
		done := cond[def.Key]
		if done {
			a.awardTaskRetry(def.Key, day, def.XP)
			doneCount++
		}
		tasks = append(tasks, map[string]any{
			"key": def.Key, "title": def.Title, "desc": def.Desc, "xp": def.XP, "done": done,
		})
	}

	xp := a.db.UserXP(a.uid)
	tier, next := tierForXP(xp)
	progress := 100
	if next != nil && next.Min > tier.Min {
		progress = int(float64(xp-tier.Min) / float64(next.Min-tier.Min) * 100)
		if progress < 0 {
			progress = 0
		}
		if progress > 100 {
			progress = 100
		}
	}
	tierOut := map[string]any{"key": tier.Key, "name": tier.Name, "icon": tier.Icon, "min": tier.Min, "progress": progress}
	if next != nil {
		tierOut["next_name"] = next.Name
		tierOut["next_at"] = next.Min
		tierOut["xp_to_next"] = next.Min - xp
	}

	return map[string]any{
		"ok": true, "date": day, "xp": xp, "tier": tierOut,
		"tasks": tasks, "done": doneCount, "total": len(dailyTaskDefs),
		"daily_xp": a.db.TaskAwardedXP(a.uid, day),
	}, nil
}

// awardTaskRetry 重试写入任务奖励：buildHomeBundle 并行加载九个段，
// tasks 段与其它段的写事务可能短暂争用 SQLite；AwardTask 幂等（先查后插），
// 重试安全。最终失败只记录日志，不阻断首页其它段。
func (a *app) awardTaskRetry(key, day string, xp int) {
	var err error
	for i := 0; i < 5; i++ {
		if _, err = a.db.AwardTask(a.uid, day, key, xp); err == nil {
			return
		}
		time.Sleep(time.Duration(20*(i+1)) * time.Millisecond)
	}
	log.Printf("[首页聚合] 任务奖励写入失败 uid=%d day=%s key=%s: %v", a.uid, day, key, err)
}

func (a *app) advicePayload(status string, limit int) (any, error) {
	a.adviceSvc.Expire(a.uid)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	advices := a.db.LoadAdvice(a.uid, status, limit)
	if a.scope != nil {
		for i := range advices {
			held := false
			for _, p := range a.acct.Positions {
				if p.Code == advices[i].Code {
					held = true
					break
				}
			}
			if a.scope.Check(advices[i].Code, advices[i].Name, advices[i].Action, held) != nil {
				advices[i].Eligibility = "historical_only"
			}
		}
	}
	return map[string]any{
		"advices": advices,
		"stats":   a.adviceSvc.Stats(a.uid),
	}, nil
}

func (a *app) autopilotPayload() (any, error) {
	m, _ := a.autopilot.Mandate(a.uid)
	rt, err := a.autopilot.Runtime(a.uid)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ok": true, "mode": a.l.Mode(), "mandate": m, "summary": autopilot.Summary(m),
		"runtime": rt, "running": a.autopilot.Running(a.uid),
		"next_run_at": rt.NextRunAt, "last_run_at": rt.LastRunAt,
		"param_ai": a.paramAIPayload(a.uid),
	}, nil
}

func (a *app) tracePayload() (any, error) {
	return a.db.LoadAITraces(a.uid, 50), nil
}

func (a *app) tradesPayload() (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// 成交记录不再由认证守卫为所有请求预加载；此处按需读取当前用户成交。
	a.loadTrades()
	result := a.trades
	if len(result) > 100 {
		result = result[len(result)-100:]
	}
	reversed := make([]model.Trade, len(result))
	for i := range result {
		reversed[i] = result[len(result)-1-i]
	}
	return reversed, nil
}

// buildHomeBundle 并行执行九个首页数据段；单段失败或 panic 只记录到 errors，不影响其他段。
func (a *app) buildHomeBundle() *homeBundleResponse {
	out := &homeBundleResponse{OK: true, Errors: map[string]string{}}
	type segment struct {
		key    string
		load   func() (any, error)
		assign func(any)
	}
	segments := []segment{
		{"ledger", a.ledgerPayload, func(v any) { out.Ledger = v }},
		{"watchlist", a.watchlistPayload, func(v any) { out.Watchlist = v }},
		{"indexes", a.indexesPayload, func(v any) { out.Indexes = v }},
		{"rank", func() (any, error) { return a.rankPayload("") }, func(v any) { out.Rank = v }},
		{"tasks", func() (any, error) { return a.tasksPayload("") }, func(v any) { out.Tasks = v }},
		{"advice", func() (any, error) { return a.advicePayload("", 0) }, func(v any) { out.Advice = v }},
		{"autopilot", a.autopilotPayload, func(v any) { out.Autopilot = v }},
		{"trace", a.tracePayload, func(v any) { out.Trace = v }},
		{"trades", a.tradesPayload, func(v any) { out.Trades = v }},
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, seg := range segments {
		seg := seg
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if rec := recover(); rec != nil {
					log.Printf("[首页聚合] %s 段 panic: %v", seg.key, rec)
					mu.Lock()
					out.Errors[seg.key] = "内部错误"
					mu.Unlock()
				}
			}()
			v, err := seg.load()
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				out.Errors[seg.key] = err.Error()
				return
			}
			seg.assign(v)
		}()
	}
	wg.Wait()
	return out
}

func (a *app) handleHomeBundle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		writeJSON(w, map[string]any{"error": "method not allowed", "code": 405})
		return
	}
	writeJSON(w, a.buildHomeBundle())
}
