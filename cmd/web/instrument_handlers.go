package main

import (
	"net/http"
	"strconv"
	"strings"

	"aiguling/pkg/instrument"
)

// handleInstrumentSpec 返回任意代码的品种规则；可转债可附带条款测算。
// 参数：code[,name,conv,stock_price,bond_price,years]
func (a *app) handleInstrumentSpec(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	code := strings.TrimSpace(q.Get("code"))
	if code == "" {
		writeJSON(w, map[string]any{"error": "缺少 code"})
		return
	}
	name := strings.TrimSpace(q.Get("name"))
	sp := instrument.Of(code)
	out := map[string]any{
		"ok":             true,
		"spec":           sp,
		"limit_pct":      instrument.LimitPctFor(code, name),
		"limit_down_pct": instrument.LimitPctDownFor(code, name),
		"first_day":      sp.Kind == instrument.KindCB && instrument.IsFirstDayName(name),
	}
	qf := func(key string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSpace(q.Get(key)), 64)
		return v
	}
	if sp.Kind == instrument.KindCB && qf("conv") > 0 {
		out["cb"] = instrument.EvaluateCB(instrument.CBTerms{
			Code:            code,
			Name:            name,
			ConversionPrice: qf("conv"),
			StockPrice:      qf("stock_price"),
			BondPrice:       qf("bond_price"),
			RemainingYears:  qInt(r, "years", 0),
		}, nil)
	}
	writeJSON(w, out)
}
