package main

import (
	"net/http"
	"strings"

	"aiguling/pkg/marketboard"
)

// handleMoneyFlow 返回个股分档资金流：优先用全市场快照自带的逐票数据，
// 缺失时回退单票资金流接口。个股无分档数据时返回 available=false，不伪造 0。
func (a *app) handleMoneyFlow(w http.ResponseWriter, r *http.Request) {
	code := normalizeCode(strings.ToLower(strings.TrimSpace(r.URL.Query().Get("code"))))
	if code == "" {
		writeJSON(w, map[string]any{"available": false, "error": "缺少股票代码"})
		return
	}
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
	if cached != nil {
		cached.SetRatios()
		writeJSON(w, map[string]any{"available": true, "code": code, "flow": cached, "source": "snapshot"})
		return
	}
	f := a.market.StockFlow(r.Context(), code, amount, nil)
	if f == nil {
		writeJSON(w, map[string]any{"available": false, "code": code, "error": "当前数据源暂未返回该股票分档资金流"})
		return
	}
	f.SetRatios()
	writeJSON(w, map[string]any{"available": true, "code": code, "flow": f, "source": "stock-flow"})
}
