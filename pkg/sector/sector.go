// Package sector 提供代码到行业/板块的归类，供组合风控与 AI 上下文共用。
package sector

import "strings"

var whitelist = map[string]string{
	"sh600519": "白酒", "sz000858": "白酒", "sh601318": "保险", "sh600036": "银行",
	"sz000001": "银行", "sh601398": "银行", "sh600276": "医药", "sz000333": "家电",
	"sz000651": "家电", "sz002594": "新能源车", "sz300750": "锂电", "sh600900": "电力",
	"sh601899": "有色", "sz002415": "安防", "sh600887": "食品饮料",
}

// Name 返回代码对应的行业或板块；未知代码按板块前缀归类，其余归为综合。
func Name(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	if s, ok := whitelist[c]; ok {
		return s
	}
	switch {
	case strings.HasPrefix(c, "sz30"):
		return "创业板"
	case strings.HasPrefix(c, "sh688"):
		return "科创板"
	default:
		return "综合"
	}
}
