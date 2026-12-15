package main

import (
	"net/http"
	"strings"

	"aiguling/pkg/marketboard"
)

// handleMoneyFlow 返回个股分档资金流：优先用全市场快照自带的逐票数据，
// 缺失时由 marketboard.StockFlowWithSource 统一执行单票主源 -> 新浪逐票四档兜底，
// 并返回 snapshot / stock-flow / sina-flow 来源标识。无数据时 available=false，不伪造 0。
func (a *app) handleMoneyFlow(w http.ResponseWriter, r *http.Request) {
	rawCode := strings.TrimSpace(r.URL.Query().Get("code"))
	if rawCode == "" {
		writeJSON(w, map[string]any{"available": false, "error": "缺少股票代码"})
		return
	}
	code := normalizeCode(strings.ToLower(rawCode))
	var cached *marketboard.FundFlow
	var amount float64
	if snap := a.market.CachedSnapshot(); snap != nil {
		if st, ok := snap.ByCode[code]; ok && st != nil {
			amount = st.Amount
			if st.Flow != nil {
				f := *st.Flow
				cached = &f
			}
		}
	}
	f, source := a.market.StockFlowWithSource(r.Context(), code, amount, cached)
	if f == nil {
		writeJSON(w, map[string]any{"available": false, "code": code, "error": "当前数据源暂未返回该股票分档资金流"})
		return
	}
	f.SetRatios()
	writeJSON(w, map[string]any{"available": true, "code": code, "flow": f, "source": source})
}
