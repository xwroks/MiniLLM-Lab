package eligibility

import (
	"strings"

	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
)

// Board 是交易板块统一枚举；未知板块默认拒绝，避免新板块静默放行。
type Board string

const (
	BoardMain    Board = "main"
	BoardGEM     Board = "gem"
	BoardSTAR    Board = "star"
	BoardBSE     Board = "bse"
	BoardETF     Board = "etf" // 场内基金（ETF / LOF）
	BoardCB      Board = "cb"  // 可转债
	BoardUnknown Board = "unknown"
)

// Capability 是可与板块绑定的交易能力。
type Capability string

const (
	CapMain Capability = "board_main"
	CapGEM  Capability = "board_gem"
	CapSTAR Capability = "board_star"
	CapBSE  Capability = "board_bse"
	CapETF  Capability = "board_etf"
	CapCB   Capability = "board_cb"
	CapST   Capability = "st"
)

// CapAll 是管理端展示用的伪能力，不是实际授权项。
const CapAll Capability = "all"

var capabilityLabels = map[Capability]string{
	CapMain: "主板",
	CapGEM:  "创业板",
	CapSTAR: "科创板",
	CapBSE:  "北交所",
	CapETF:  "ETF / LOF 场内基金",
	CapCB:   "可转债",
	CapST:   "ST / *ST 风险警示股",
	CapAll:  "全部板块",
}

// BoardLabel 返回中文板块名。
func BoardLabel(b Board) string {
	switch b {
	case BoardMain:
		return "主板"
	case BoardGEM:
		return "创业板"
	case BoardSTAR:
		return "科创板"
	case BoardBSE:
		return "北交所"
	case BoardETF:
		return "ETF / LOF"
	case BoardCB:
		return "可转债"
	default:
		return "未知板块"
	}
}

// CapabilityLabel 返回能力中文名。
func CapabilityLabel(c Capability) string {
	if v, ok := capabilityLabels[c]; ok {
		return v
	}
	return string(c)
}

// NormalizeCapability 统一接受 board_gem / gem / 创业板 等写法。
func NormalizeCapability(raw string) Capability {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "main", "board_main", "主板", "a股主板", "沪市主板", "深市主板":
		return CapMain
	case "gem", "board_gem", "创业板", "创业板板":
		return CapGEM
	case "star", "board_star", "科创板", "科创":
		return CapSTAR
	case "bse", "board_bse", "北交所", "北证":
		return CapBSE
	case "etf", "board_etf", "lof", "场内基金", "etf/lof", "基金":
		return CapETF
	case "cb", "board_cb", "可转债", "转债", "convertible":
		return CapCB
	case "st", "cap_st", "风险警示", "st股":
		return CapST
	case "all", "全部", "全部板块":
		return CapAll
	default:
		return Capability(s)
	}
}

// CapabilityBoard 返回能力对应板块。
func CapabilityBoard(c Capability) Board {
	switch c {
	case CapMain:
		return BoardMain
	case CapGEM:
		return BoardGEM
	case CapSTAR:
		return BoardSTAR
	case CapBSE:
		return BoardBSE
	case CapETF:
		return BoardETF
	case CapCB:
		return BoardCB
	default:
		return BoardUnknown
	}
}

// BoardCapability 返回板块对应能力。
func BoardCapability(b Board) Capability {
	switch b {
	case BoardMain:
		return CapMain
	case BoardGEM:
		return CapGEM
	case BoardSTAR:
		return CapSTAR
	case BoardBSE:
		return CapBSE
	case BoardETF:
		return CapETF
	case BoardCB:
		return CapCB
	default:
		return Capability("board_unknown")
	}
}

// BoardOfCode 按代码识别板块。支持 sh/sz/bj 前缀和裸 6 位代码。
// ETF / LOF / 可转债 走品种识别，其余按板块前缀。
func BoardOfCode(code string) Board {
	switch instrument.KindOf(code) {
	case instrument.KindETF, instrument.KindLOF:
		return BoardETF
	case instrument.KindCB:
		return BoardCB
	}
	c := strings.ToLower(strings.TrimSpace(code))
	c = strings.ReplaceAll(c, ".", "")
	switch {
	case strings.HasPrefix(c, "bj"):
		return BoardBSE
	case strings.HasPrefix(c, "sh688"), strings.HasPrefix(c, "sh689"):
		return BoardSTAR
	case strings.HasPrefix(c, "sz300"), strings.HasPrefix(c, "sz301"):
		return BoardGEM
	case strings.HasPrefix(c, "sh600"), strings.HasPrefix(c, "sh601"),
		strings.HasPrefix(c, "sh603"), strings.HasPrefix(c, "sh605"):
		return BoardMain
	case strings.HasPrefix(c, "sz000"), strings.HasPrefix(c, "sz001"),
		strings.HasPrefix(c, "sz002"), strings.HasPrefix(c, "sz003"):
		return BoardMain
	case strings.HasPrefix(c, "sh"), strings.HasPrefix(c, "sz"):
		return BoardUnknown
	}
	// 裸代码：按首位/前两位识别。
	switch {
	case len(c) == 6 && (strings.HasPrefix(c, "688") || strings.HasPrefix(c, "689")):
		return BoardSTAR
	case len(c) == 6 && (strings.HasPrefix(c, "300") || strings.HasPrefix(c, "301")):
		return BoardGEM
	case len(c) == 6 && (strings.HasPrefix(c, "920") || strings.HasPrefix(c, "43") ||
		strings.HasPrefix(c, "83") || strings.HasPrefix(c, "87")):
		return BoardBSE
	case len(c) == 6 && (strings.HasPrefix(c, "600") || strings.HasPrefix(c, "601") ||
		strings.HasPrefix(c, "603") || strings.HasPrefix(c, "605") ||
		strings.HasPrefix(c, "000") || strings.HasPrefix(c, "001") ||
		strings.HasPrefix(c, "002") || strings.HasPrefix(c, "003")):
		return BoardMain
	default:
		return BoardUnknown
	}
}

// BoardOfMeta 优先用库内 board 字段，缺失再按代码推断。
func BoardOfMeta(m model.StockMeta) Board {
	switch strings.ToLower(strings.TrimSpace(m.Board)) {
	case "main":
		return BoardMain
	case "gem":
		return BoardGEM
	case "star":
		return BoardSTAR
	case "bse":
		return BoardBSE
	}
	return BoardOfCode(m.Code)
}

// IsSTName 判断证券简称是否带风险警示前缀。
func IsSTName(name string) bool {
	n := strings.ToUpper(strings.TrimSpace(name))
	n = strings.ReplaceAll(n, " ", "")
	return strings.HasPrefix(n, "ST") || strings.HasPrefix(n, "*ST") ||
		strings.HasPrefix(n, "SST") || strings.HasPrefix(n, "S*ST")
}

// IndexBoard 宽基指数的可交易属性；未知指数返回 unknown，按市场背景处理。
func IndexBoard(name, code string) Board {
	n := strings.TrimSpace(name)
	switch {
	case strings.Contains(n, "创业板") || strings.HasPrefix(strings.ToLower(code), "sz399006"):
		return BoardGEM
	case strings.Contains(n, "科创") || strings.HasPrefix(strings.ToLower(code), "sh000688"):
		return BoardSTAR
	case strings.Contains(n, "北证") || strings.HasPrefix(strings.ToLower(code), "bj899050"):
		return BoardBSE
	default:
		return BoardUnknown
	}
}
