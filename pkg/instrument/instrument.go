// Package instrument 统一识别可交易品种（股票 / ETF / LOF / 可转债），
// 并给出各自的最小交易单位、最小价格变动、涨跌停参考幅度、交易制度与费率。
// 该包不依赖其它业务包，供风控、撮合、订单网关、回测与 UI 共用。
package instrument

import "strings"

// Kind 是品种枚举。
type Kind string

const (
	KindStock Kind = "stock" // A 股股票
	KindETF   Kind = "etf"   // 交易型开放式指数基金
	KindLOF   Kind = "lof"   // 上市型开放式基金
	KindCB    Kind = "cb"    // 可转换公司债
	KindOther Kind = "other" // 无法识别
)

// Spec 是品种的交易规则快照。
type Spec struct {
	Code        string  `json:"code"`
	Kind        Kind    `json:"kind"`
	Label       string  `json:"label"`        // 中文品种名
	Unit        string  `json:"unit"`         // 数量单位：股 / 份 / 张
	Lot         int     `json:"lot"`          // 最小交易单位
	Tick        float64 `json:"tick"`         // 最小价格变动
	LimitPct    float64 `json:"limit_pct"`    // 涨跌停参考幅度（小数）
	StampTax    bool    `json:"stamp_tax"`    // 卖出是否收印花税
	TransferFee bool    `json:"transfer_fee"` // 是否收过户费
	T0          bool    `json:"t0"`           // 是否支持当日回转（T+0）
}

// 费率与单位常量。
const (
	StockLot = 100 // 股票/ETF/LOF 最小单位
	CBLot    = 10  // 可转债最小单位（10 张 = 1 手）
)

// normalize 统一代码写法：小写、去空格、去交易所后缀（.sh/.sz）。
func normalize(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	c = strings.ReplaceAll(c, " ", "")
	for _, suf := range []string{".sh", ".sz", ".bj", ".ss"} {
		if strings.HasSuffix(c, suf) {
			c = strings.TrimSuffix(c, suf)
		}
	}
	return c
}

// bare 返回 6 位数字代码（无交易所前缀）。
func bare(c string) string {
	if len(c) == 8 && (strings.HasPrefix(c, "sh") || strings.HasPrefix(c, "sz") || strings.HasPrefix(c, "bj")) {
		return c[2:]
	}
	return c
}

// exchangeFor 按 6 位裸代码首位推断交易所前缀。
func exchangeFor(b string) string {
	if len(b) != 6 {
		return ""
	}
	switch b[0] {
	case '5', '6', '9':
		return "sh"
	case '0', '1', '2', '3':
		return "sz"
	case '4', '8':
		return "bj"
	}
	return ""
}

// KindOf 按代码前缀识别品种；无法识别返回 KindOther。
func KindOf(code string) Kind {
	c := normalize(code)
	if len(c) == 6 {
		c = exchangeFor(c) + c
	}
	b := bare(c)
	if len(b) != 6 {
		return KindOther
	}
	switch {
	// 可转债：沪市 110/111/113/118，深市 123/127/128（含 125/126 历史代码）
	case strings.HasPrefix(c, "sh11") && (strings.HasPrefix(b, "110") || strings.HasPrefix(b, "111") ||
		strings.HasPrefix(b, "113") || strings.HasPrefix(b, "118")):
		return KindCB
	case strings.HasPrefix(c, "sz12") && (strings.HasPrefix(b, "123") || strings.HasPrefix(b, "127") ||
		strings.HasPrefix(b, "128") || strings.HasPrefix(b, "125") || strings.HasPrefix(b, "126")):
		return KindCB
	// ETF：沪市 51x/56x/588，深市 159
	case strings.HasPrefix(c, "sh") && (strings.HasPrefix(b, "51") || strings.HasPrefix(b, "56") || strings.HasPrefix(b, "58")):
		return KindETF
	case strings.HasPrefix(c, "sz") && strings.HasPrefix(b, "159"):
		return KindETF
	// LOF：沪市 50x，深市 16x
	case strings.HasPrefix(c, "sh") && strings.HasPrefix(b, "50"):
		return KindLOF
	case strings.HasPrefix(c, "sz") && strings.HasPrefix(b, "16"):
		return KindLOF
	}
	return KindStock
}

// Of 返回代码对应的完整交易规则。
func Of(code string) Spec {
	c := normalize(code)
	switch KindOf(c) {
	case KindETF:
		return Spec{Code: c, Kind: KindETF, Label: "ETF", Unit: "份", Lot: StockLot, Tick: 0.001,
			LimitPct: 0.10, StampTax: false, TransferFee: false, T0: etfT0(c)}
	case KindLOF:
		return Spec{Code: c, Kind: KindLOF, Label: "LOF", Unit: "份", Lot: StockLot, Tick: 0.001,
			LimitPct: 0.10, StampTax: false, TransferFee: false, T0: false}
	case KindCB:
		return Spec{Code: c, Kind: KindCB, Label: "可转债", Unit: "张", Lot: CBLot, Tick: 0.001,
			LimitPct: 0.20, StampTax: false, TransferFee: false, T0: true}
	case KindStock:
		limit := 0.10
		b := bare(c)
		if strings.HasPrefix(b, "300") || strings.HasPrefix(b, "301") || strings.HasPrefix(b, "688") || strings.HasPrefix(b, "689") {
			limit = 0.20
		}
		if strings.HasPrefix(b, "920") || strings.HasPrefix(b, "43") || strings.HasPrefix(b, "83") || strings.HasPrefix(b, "87") {
			limit = 0.30
		}
		return Spec{Code: c, Kind: KindStock, Label: "股票", Unit: "股", Lot: StockLot, Tick: 0.01,
			LimitPct: limit, StampTax: true, TransferFee: true, T0: false}
	default:
		return Spec{Code: c, Kind: KindOther, Label: "未知品种", Unit: "股", Lot: StockLot, Tick: 0.01,
			LimitPct: 0.10, StampTax: true, TransferFee: true, T0: false}
	}
}

// Lot 返回最小交易单位。
func Lot(code string) int { return Of(code).Lot }

// Tick 返回最小价格变动。
func Tick(code string) float64 { return Of(code).Tick }

// Unit 返回数量单位中文名。
func Unit(code string) string { return Of(code).Unit }

// IsT0 报告该品种是否支持当日回转交易。
func IsT0(code string) bool { return Of(code).T0 }

// RoundPrice 按品种最小价位取整。
func RoundPrice(code string, v float64) float64 {
	t := Tick(code)
	if t <= 0 {
		return v
	}
	// 用整数缩放规避浮点误差（0.001 → 1000）。
	scale := 1 / t
	return float64(int64(v*scale+0.5)) / scale
}

// Alphabet 返回"股/份/张"等量词，用于提示文案。
func Alphabet(code string) string { return Unit(code) }
