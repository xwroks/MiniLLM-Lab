package instrument

import (
	"math"
	"strings"
)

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

// IsSTName 判断证券简称是否属于风险警示板（ST/*ST/SST/S*ST）。
// 只按简称前缀判断，避免把名称中间含 "ST" 字母的正常证券误判为 ST；
// 兼容除权除息前缀（XD/XR/DR）与未股改前缀（S），新股首日 "N"/"C" 前缀不在此列。
func IsSTName(name string) bool {
	n := strings.TrimSpace(strings.ToUpper(strings.ReplaceAll(name, "＊", "*")))
	if n == "" {
		return false
	}
	for _, p := range []string{"XD", "XR", "DR"} {
		if strings.HasPrefix(n, p) && len(n) > len(p) {
			n = strings.TrimSpace(n[len(p):])
			break
		}
	}
	// 未股改前缀 S（SST/S*ST）；"ST" 本身不以 S 单前缀处理。
	if strings.HasPrefix(n, "S") && !strings.HasPrefix(n, "ST") {
		n = strings.TrimPrefix(n, "S")
	}
	if strings.HasPrefix(n, "*ST") {
		return len([]rune(n)) > 3
	}
	return strings.HasPrefix(n, "ST") && len([]rune(n)) > 2
}

// LimitPctFor 返回考虑品种与上市首日特殊规则的涨跌停幅度（上行）。
// 可转债上市首日：沪市 +57.3% / -43.3%，深市同口径，这里统一返回上行幅度；
// 主板（含 ST/*ST）统一 10%，创业板/科创板（含 ST）20%、北交所（含 ST）30%。
// W1-08 口径：以研究库实测口径为准——2026-12-16 修正后 ST 涨跌停池均值
// 涨停 +10.06% / 跌停 −9.93%、主板 ST 失配 0 行（5% 旧口径失配 11 行），
// 故主板 ST 不再单独 5%，与 researchdata.SecurityLimitPct 对齐。
// 未覆盖：新股上市首日/前 5 日无涨跌幅或特殊安排、退市整理期、ETF/LOF 子类差异等。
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

// LimitPrices 按品种/板块/ST 与上市首日规则计算涨跌停价：
// 前收盘价 ×(1±幅度) 按交易所口径四舍五入至该品种最小价位（股票/ETF/LOF 0.01，可转债 0.001）。
// 用整数 tick 运算规避二进制浮点误差（如 10.30×1.05 应取 10.82）。
// 前收盘价无效（<=0）时返回 0, 0，调用方应保留原有缺省值。
func LimitPrices(code, name string, prevClose float64) (up, down float64) {
	if prevClose <= 0 {
		return 0, 0
	}
	tick := Tick(code)
	if tick <= 0 {
		tick = 0.01
	}
	scale := int64(math.Round(1 / tick))
	if scale <= 0 {
		return 0, 0
	}
	base := int64(math.Round(prevClose * float64(scale)))
	if base <= 0 {
		return 0, 0
	}
	up = float64(roundPctTicks(base, LimitPctFor(code, name), false)) / float64(scale)
	down = float64(roundPctTicks(base, LimitPctDownFor(code, name), true)) / float64(scale)
	return up, down
}

// roundPctTicks 计算 base×(1±pct) 四舍五入后的 tick 数（pct 按万分位整数参与运算）。
func roundPctTicks(base int64, pct float64, down bool) int64 {
	const scale = 10000
	p := int64(math.Round(pct * scale))
	if p < 0 {
		p = 0
	}
	if p > scale {
		p = scale
	}
	var num int64
	if down {
		num = base * (scale - p)
	} else {
		num = base * (scale + p)
	}
	return (num + scale/2) / scale
}
