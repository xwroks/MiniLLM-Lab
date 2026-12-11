package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"aiguling/pkg/strategy"
)

type shadowCreateReq struct {
	Name          string  `json:"name"`
	StrategyID    string  `json:"strategy_id"`
	BenchmarkCode string  `json:"benchmark_code"`
	InitialCash   float64 `json:"initial_cash"`
}

// handleShadow 玩家端影子组合：GET 列表，POST 新建。
func (a *app) handleShadow(w http.ResponseWriter, r *http.Request) {
	if a.shadow == nil {
		writeJSON(w, map[string]any{"error": "影子组合服务未启用"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		list, err := a.shadow.List(a.uid)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "portfolios": list})
	case http.MethodPost:
		var req shadowCreateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, map[string]any{"error": "参数格式错误"})
			return
		}
		if req.InitialCash <= 0 {
			req.InitialCash = 100000
		}
		existing, _ := a.shadow.List(a.uid)
		if len(existing) >= 5 {
			writeJSON(w, map[string]any{"error": "最多创建 5 个影子组合"})
			return
		}
		p, err := a.shadow.Create(a.uid, strings.TrimSpace(req.Name), req.StrategyID,
			strings.TrimSpace(req.BenchmarkCode), req.InitialCash)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "portfolio": p})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// handleAdminShadow 管理端：全平台影子组合只读视图。
func (a *app) handleAdminShadow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	if a.shadow == nil {
		writeJSON(w, map[string]any{"error": "影子组合服务未启用"})
		return
	}
	list, err := a.shadow.AdminList()
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "portfolios": list})
}

// handleStrategies 玩家端：可用策略插件列表。
func (a *app) handleStrategies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	current := ""
	if a.cfg != nil {
		current = a.cfg.AI.Strategy
	}
	writeJSON(w, map[string]any{"ok": true, "current": strategy.ResolvePlugin(current).ID(),
		"plugins": strategy.ListPlugins()})
}
