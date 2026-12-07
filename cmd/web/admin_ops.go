package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (a *app) handleAdminOpsDashboard(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	now := time.Now()
	writeJSON(w, a.db.AdminOpsDashboard(now.Format("2006-01-02"), now))
}

func (a *app) handleAdminOpsMarket(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminOpsMarket())
}

func (a *app) handleAdminOpsTrading(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	now := time.Now()
	writeJSON(w, a.db.AdminOpsTrading(now.Format("2006-01-02"), now))
}

func (a *app) handleAdminOpsAI(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminOpsAI(time.Now().Format("2006-01-02")))
}

func (a *app) handleAdminOpsRankings(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	writeJSON(w, a.db.AdminOpsRankings())
}

func (a *app) handleAdminOpsAudit(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w) {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	action := strings.TrimSpace(r.URL.Query().Get("action"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	writeJSON(w, a.db.AdminOpsAudit(q, action, page, pageSize))
}
