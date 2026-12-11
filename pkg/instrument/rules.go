package instrument

import "strings"

// etfT0 判断 ETF 是否属于 T+0 子类：债券、货币、黄金、跨境。
// 仅放开明确子类，避免把普通股票型 ETF（T+1）误判为 T+0。
func etfT0(c string) bool {
	b := bare(c)
	if len(b) != 6 {
		return false
	}
	if strings.HasPrefix(c, "sh") {
		// 511 债券/货币 ETF、518 黄金 ETF、513 跨境 ETF 均为 T+0。
		return strings.HasPrefix(b, "511") || strings.HasPrefix(b, "518") || strings.HasPrefix(b, "513")
	}
	if strings.HasPrefix(c, "sz") {
		switch b {
		// 货币 ETF
		case "159001", "159003", "159005":
			return true
		// 债券 ETF
		case "159926":
			return true
		// 黄金 ETF
		case "159934", "159937":
			return true
		// 跨境 ETF（恒生/纳指/日经/恒生科技）
		case "159920", "159941", "159866", "159742":
			return true
		}
	}
	return false
}

// IsFirstDayName 按简称识别上市首日：沪市新债首日冠 "N"，深市部分冠 "N"。
func IsFirstDayName(name string) bool {
	n := strings.TrimSpace(strings.ToUpper(name))
	return strings.HasPrefix(n, "N") && len([]rune(n)) > 1
}

// LimitPctFor 返回考虑上市首日特殊规则的涨跌停幅度。
// 可转债上市首日：沪市 ±57.3% / -43.3%，深市同口径，这里统一返回上行幅度。
func LimitPctFor(code, name string) float64 {
	sp := Of(code)
	if sp.Kind == KindCB && IsFirstDayName(name) {
		return 0.573
	}
	return sp.LimitPct
}

// LimitPctDownFor 返回下行幅度（可转债首日为 43.3%，其余与上行对称）。
func LimitPctDownFor(code, name string) float64 {
	if Of(code).Kind == KindCB && IsFirstDayName(name) {
		return 0.433
	}
	return LimitPctFor(code, name)
}
