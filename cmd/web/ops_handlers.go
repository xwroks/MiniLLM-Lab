package main

import (
	"net/http"
	"strconv"
	"strings"

	"aiguling/pkg/model"
)

// handleHealthFull 统一运行健康看板：库、行情源、调度租约、LLM、执行链、影子组合。
func (a *app) handleHealthFull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	writeJSON(w, a.db.OpsHealth(a.uid))
}

// handleJournal 交易日志：已平仓样本、胜率、盈亏与退出原因。
func (a *app) handleJournal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	limit := qInt(r, "limit", 100)
	list, sum, err := a.db.JournalFor(a.uid, limit)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "entries": list, "summary": sum})
}

// handleJournalReview 周度反思：本周/上周胜率、盈亏、持有周期与主要退出原因。
func (a *app) handleJournalReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	rev, err := a.db.User(a.uid).WeeklyReview()
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "review": rev})
}

// handleRiskProfiles 参数版本化：GET 列表，POST 新增，PUT 切换生效版本。
func (a *app) handleRiskProfiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := a.db.RiskProfiles()
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "profiles": list})
	case http.MethodPost:
		var p model.RiskProfile
		if err := decodeJSON(r, &p); err != nil || strings.TrimSpace(p.Version) == "" {
			writeJSON(w, map[string]any{"error": "参数错误：version 必填"})
			return
		}
		if err := a.db.SaveRiskProfile(&p); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.recordAudit(a.username, "新增参数版本", p.Version+" "+p.Name)
		writeJSON(w, map[string]any{"ok": true, "profile": p})
	case http.MethodPut:
		version := strings.TrimSpace(r.URL.Query().Get("version"))
		if version == "" {
			var body struct {
				Version string `json:"version"`
			}
			_ = decodeJSON(r, &body)
			version = body.Version
		}
		if version == "" {
			writeJSON(w, map[string]any{"error": "version 必填"})
			return
		}
		if err := a.db.ActivateRiskProfile(version); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		a.recordAudit(a.username, "切换参数版本", version)
		writeJSON(w, map[string]any{"ok": true, "active": version})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// handleJournalExport 导出交易日志为 CSV（Excel 可直接打开）。
func (a *app) handleJournalExport(w http.ResponseWriter, r *http.Request) {
	list, _, err := a.db.JournalFor(a.uid, 300)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="trade_journal.csv"`)
	_, _ = w.Write([]byte("\xEF\xBB\xBF日期,代码,名称,策略,入场,出场,MFE%,MAE%,盈亏,持有天数,退出原因,结果,链路\n"))
	for _, e := range list {
		line := strings.Join([]string{
			e.Date, e.Code, csvCell(e.Name), e.StrategyID,
			f2(e.EntryPrice), f2(e.ExitPrice), f2(e.MFE), f2(e.MAE), f2(e.PnL),
			strconv.Itoa(e.HoldDays), csvCell(e.ExitReason), e.Outcome, e.TraceID,
		}, ",")
		_, _ = w.Write([]byte(line + "\n"))
	}
}

func csvCell(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

func f2(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
