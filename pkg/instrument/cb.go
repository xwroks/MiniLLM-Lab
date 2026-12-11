package instrument

import (
	"fmt"
	"math"
)

// CBTerms 是可转债条款测算输入。转股价/正股价为必填，其余缺省按常见条款取值。
type CBTerms struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	ConversionPrice float64 `json:"conversion_price"` // 转股价
	StockPrice      float64 `json:"stock_price"`      // 正股价
	BondPrice       float64 `json:"bond_price"`       // 转债现价
	RemainingYears  int     `json:"remaining_years"`  // 剩余年限（回售条款判断）
	RedemptionRatio float64 `json:"redemption_ratio"` // 强赎触发线，默认 1.30
	RevisionRatio   float64 `json:"revision_ratio"`   // 下修触发线，默认 0.80
	PutRatio        float64 `json:"put_ratio"`        // 回售触发线，默认 0.70
}

// CBEvent 是一条条款状态。
type CBEvent struct {
	Type      string `json:"type"` // redemption/revision/put/conversion
	Label     string `json:"label"`
	Triggered bool   `json:"triggered"`
	Detail    string `json:"detail"`
	Window    string `json:"window"`
}

// CBReport 是条款测算结果。
type CBReport struct {
	Code            string    `json:"code"`
	ConversionValue float64   `json:"conversion_value"` // 转股价值（每 100 元面值）
	PremiumPct      float64   `json:"premium_pct"`      // 转股溢价率
	ParityPct       float64   `json:"parity_pct"`       // 纯债/转股比价参考（此处为转股价值/现价）
	Events          []CBEvent `json:"events"`
	Note            string    `json:"note"`
}

func cbRatio(v, def float64) float64 {
	if v <= 0 {
		return def
	}
	return v
}

// EvaluateCB 根据最近收盘价序列测算强赎/下修/回售/转股四条状态。
// 判定口径：连续 30 个交易日中至少 15 个交易日满足条件（常见条款写法）。
// 事件只做提示，不改变持仓数量与成本。
func EvaluateCB(t CBTerms, closes []float64) CBReport {
	rep := CBReport{Code: t.Code, Note: "条款判定为提示口径，实际以募集说明书与公司公告为准"}
	if t.ConversionPrice > 0 && t.StockPrice > 0 {
		rep.ConversionValue = 100.0 / t.ConversionPrice * t.StockPrice
		if t.BondPrice > 0 {
			rep.PremiumPct = (t.BondPrice - rep.ConversionValue) / rep.ConversionValue
			rep.ParityPct = rep.ConversionValue / t.BondPrice
		}
	}
	window := closes
	if len(window) > 30 {
		window = window[len(window)-30:]
	}
	count := func(fn func(float64) bool) int {
		n := 0
		for _, c := range window {
			if c > 0 && fn(c) {
				n++
			}
		}
		return n
	}
	redemptionRatio := cbRatio(t.RedemptionRatio, 1.30)
	revisionRatio := cbRatio(t.RevisionRatio, 0.80)
	putRatio := cbRatio(t.PutRatio, 0.70)
	windowTxt := fmt.Sprintf("%d/%d 个交易日", len(window), len(window))

	if t.ConversionPrice > 0 {
		line := t.ConversionPrice * redemptionRatio
		n := count(func(c float64) bool { return c >= line })
		rep.Events = append(rep.Events, CBEvent{
			Type: "redemption", Label: "强制赎回", Triggered: n >= 15,
			Window: windowTxt,
			Detail: fmt.Sprintf("正股价 ≥ 转股价×%.0f%%（%.2f 元）累计 %d 天，触发线 15 天", redemptionRatio*100, line, n),
		})

		line = t.ConversionPrice * revisionRatio
		n = count(func(c float64) bool { return c < line })
		rep.Events = append(rep.Events, CBEvent{
			Type: "revision", Label: "下修转股价", Triggered: n >= 15,
			Window: windowTxt,
			Detail: fmt.Sprintf("正股价 < 转股价×%.0f%%（%.2f 元）累计 %d 天，达到提议下修条件", revisionRatio*100, line, n),
		})

		line = t.ConversionPrice * putRatio
		n = count(func(c float64) bool { return c < line })
		putEligible := t.RemainingYears > 0 && t.RemainingYears <= 2
		detail := fmt.Sprintf("正股价 < 转股价×%.0f%%（%.2f 元）累计 %d 天", putRatio*100, line, n)
		if t.RemainingYears > 2 {
			detail += fmt.Sprintf("；剩余 %d 年，未进入最后两个计息年度", t.RemainingYears)
		}
		rep.Events = append(rep.Events, CBEvent{
			Type: "put", Label: "回售", Triggered: putEligible && n >= 15,
			Window: windowTxt, Detail: detail,
		})

		if rep.ConversionValue > 0 && t.BondPrice > 0 {
			conv := CBEvent{Type: "conversion", Label: "转股", Triggered: true, Window: "实时"}
			if rep.PremiumPct < 0 {
				conv.Detail = fmt.Sprintf("转股价值 %.2f 元高于转债价，折价 %.2f%%，转股后卖出正股需承担 T+1 隔夜风险",
					rep.ConversionValue, -rep.PremiumPct*100)
			} else {
				conv.Detail = fmt.Sprintf("转股价值 %.2f 元，溢价 %.2f%%，转股不划算", rep.ConversionValue, rep.PremiumPct*100)
			}
			rep.Events = append(rep.Events, conv)
		}
	}
	if math.IsNaN(rep.PremiumPct) || math.IsInf(rep.PremiumPct, 0) {
		rep.PremiumPct = 0
	}
	return rep
}
