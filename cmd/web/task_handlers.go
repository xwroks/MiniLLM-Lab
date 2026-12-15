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
	{"deposit", "完成注资", "当日完成一笔注资", 10},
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
	payload, err := a.tasksPayload(day)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, payload)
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
