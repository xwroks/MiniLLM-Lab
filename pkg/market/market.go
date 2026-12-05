package market

import (
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
)

// State 市场状态
type State string

const (
	Bull     State = "bull"     // 牛市
	Bear     State = "bear"     // 熊市
	Sideways State = "sideways" // 震荡
)

// String 返回中文描述
func (s State) String() string {
	switch s {
	case Bull:
		return "牛市·进攻"
	case Bear:
		return "熊市·防守"
	default:
		return "震荡·平衡"
	}
}

// Detect 判断市场状态：基于指数收盘价与 MA20/MA60 的关系
func Detect(gw *gateway.Gateway, indexCode string) (State, float64, error) {
	bars, err := gw.GetBars(indexCode, 60)
	if err != nil || len(bars) < 20 {
		return Sideways, 0, err
	}
	price := bars[len(bars)-1].Close
	ma20 := sma(bars, 20)
	ma60 := sma(bars, 60)

	// 价格在 MA20 上方且 MA20 > MA60 → 牛市
	if price > ma20 && ma20 > ma60*1.01 {
		return Bull, price, nil
	}
	// 价格在 MA20 下方且 MA20 < MA60 → 熊市
	if price < ma20 && ma20 < ma60*0.99 {
		return Bear, price, nil
	}
	return Sideways, price, nil
}

// sma 简单移动平均线（取最后 n 根）
func sma(bars []model.Bar, n int) float64 {
	if len(bars) < n {
		n = len(bars)
	}
	sum := 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		sum += bars[i].Close
	}
	return sum / float64(n)
}
