package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// 每日任务与段位：任务判定放服务端，避免前端写死进度。
// 设计原则：只奖励一次/天；XP 累计不清零；段位只由 XP 决定，权限与排名不受影响。

type tierDef struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Icon string `json:"icon"`
	Min  int    `json:"min"`
}

var tierDefs = []tierDef{
	{"bronze", "青铜交易员", "🥉", 0},
	{"silver", "白银交易员", "🥈", 300},
	{"gold", "黄金交易员", "🥇", 900},
	{"platinum", "铂金操盘手", "💎", 2000},
	{"diamond", "钻石大师", "👑", 4500},
}

type dailyTaskDef struct {
	Key   string
	Title string
	Desc  string
	XP    int
}

var dailyTaskDefs = []dailyTaskDef{
	{"deposit", "完成注资", "累计投入任意金额", 10},
	{"trade", "今日完成一笔成交", "买入或卖出均可", 15},
	{"hold3", "持仓达到 3 只", "分散持仓，降低单票风险", 10},
	{"advice", "采纳一条 AI 建议", "在决策中心查看并采纳", 15},
	{"rank", "查看今日天梯", "进入天梯页查看当日排名", 10},
}

func (a *app) handleMeTasks(w http.ResponseWriter, r *http.Request) {
	day := time.Now().In(chinaTZ).Format("2006-01-02")
	if r.Method == http.MethodPost {
		var req struct {
			Action string `json:"action"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Action == "view_rank" {
			_, _ = a.db.AwardTask(a.uid, day, "rank", 10)
		} else {
			writeJSON(w, map[string]any{"error": "未知操作"})
			return
		}
	}

	posCount := 0
	invested := 0.0
	if a.acct != nil {
		posCount = len(a.acct.Positions)
		invested = a.acct.InvestedCapital
	}
	cond := map[string]bool{
		"deposit": invested > 0 || a.db.CountDeposits(a.uid) > 0,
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
			_, _ = a.db.AwardTask(a.uid, day, def.Key, def.XP)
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

	writeJSON(w, map[string]any{
		"ok": true, "date": day, "xp": xp, "tier": tierOut,
		"tasks": tasks, "done": doneCount, "total": len(dailyTaskDefs),
		"daily_xp": a.db.TaskAwardedXP(a.uid, day),
	})
}

func tierForXP(xp int) (tierDef, *tierDef) {
	cur := tierDefs[0]
	next := (*tierDef)(nil)
	for i := range tierDefs {
		if xp >= tierDefs[i].Min {
			cur = tierDefs[i]
			if i+1 < len(tierDefs) {
				next = &tierDefs[i+1]
			} else {
				next = nil
			}
		}
	}
	return cur, next
}
