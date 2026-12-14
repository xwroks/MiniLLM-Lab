package main

import (
	"net/http"
	"strconv"
)

// handleProof 证据中心：把决策留痕、前向收益、影子组合放在同一份可复核口径里。
func (a *app) handleProof(w http.ResponseWriter, r *http.Request) {
	if a.proof == nil {
		writeJSON(w, map[string]any{"error": "证据服务未启用"})
		return
	}
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 7 && n <= 365 {
			days = n
		}
	}
	if r.URL.Query().Get("evaluate") == "1" {
		if n, err := a.proof.Evaluate(2000); err == nil {
			writeJSON(w, map[string]any{"ok": true, "evaluated": n})
			return
		}
	}
	sum, err := a.proof.Summary(a.uid, days)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, sum)
}
