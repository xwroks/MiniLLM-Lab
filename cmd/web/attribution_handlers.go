package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// handleAttribution 玩家端：我的成交归因。
func (a *app) handleAttribution(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	report, err := a.db.Attribution(a.uid, qInt(r, "days", 30))
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "report": report})
}

// handleAdminAttribution 管理端：全平台成交归因，可用 format=csv 导出。
func (a *app) handleAdminAttribution(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	report, err := a.db.AdminAttribution(qInt(r, "days", 30))
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	if strings.EqualFold(r.URL.Query().Get("format"), "csv") {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=attribution_%s.csv", time.Now().Format("20060102")))
		_, _ = w.Write([]byte("\xEF\xBB\xBF" + report.AttributionCSV()))
		return
	}
	writeJSON(w, map[string]any{"ok": true, "report": report})
}
