package ai

import (
	"aiguling/pkg/model"
	"math"
)

type ScoreResult struct {
	Code      string
	Name      string
	BuyScore  float64
	SellScore float64
	Signals   []string
}

type Scorer struct{}

func NewScorer() *Scorer { return &Scorer{} }

func (s *Scorer) Score(code, name string, bars []model.Bar) ScoreResult {
	r := ScoreResult{Code: code, Name: name}
	if len(bars) < 20 {
		r.Signals = []string{"K线不足"}
		return r
	}
	n := len(bars)
	c := make([]float64, n)
	for i, b := range bars {
		c[i] = b.Close
	}
	price := c[n-1]
	ma5, ma10, ma20 := sma(c, 5), sma(c, 10), sma(c, 20)
	ma60 := sma(c, min(60, n))
	rsi := rsi(c, 14)
	vr := volRatio(bars)
	md, sg, hist := macd(c)
	buy, sell := 0.0, 0.0
	if ma5 > ma10 && ma10 > ma20 {
		buy += 1.5
		r.Signals = append(r.Signals, "均线多头")
	} else if ma5 < ma10 && ma10 < ma20 {
		sell += 1.5
		r.Signals = append(r.Signals, "均线空头")
	}
	if price > ma20 {
		buy += 1.0
		r.Signals = append(r.Signals, "站上MA20")
	} else {
		sell += 1.0
		r.Signals = append(r.Signals, "跌破MA20")
	}
	if ma20 > ma60 {
		buy += 0.5
	} else {
		sell += 0.5
	}
	if rsi < 30 {
		buy += 1.5
		r.Signals = append(r.Signals, "RSI超卖")
	} else if rsi > 70 {
		sell += 1.5
		r.Signals = append(r.Signals, "RSI超买")
	}
	if hist > 0 && md > sg {
		buy += 1.0
		r.Signals = append(r.Signals, "MACD金叉")
	} else if hist < 0 && md < sg {
		sell += 1.0
		r.Signals = append(r.Signals, "MACD死叉")
	}
	if vr > 1.5 && price > c[n-2] {
		buy += 0.5
		r.Signals = append(r.Signals, "放量上涨")
	} else if vr > 1.5 && price < c[n-2] {
		sell += 0.5
		r.Signals = append(r.Signals, "放量下跌")
	}
	r.BuyScore = math.Round(buy*100) / 100
	r.SellScore = math.Round(sell*100) / 100
	return r
}
func sma(d []float64, n int) float64 {
	if len(d) < n {
		n = len(d)
	}
	s := 0.0
	for i := len(d) - n; i < len(d); i++ {
		s += d[i]
	}
	return s / float64(n)
}
func ema(d []float64, n int) []float64 {
	if len(d) == 0 {
		return nil
	}
	k := 2.0 / float64(n+1)
	r := make([]float64, len(d))
	r[0] = d[0]
	for i := 1; i < len(d); i++ {
		r[i] = d[i]*k + r[i-1]*(1-k)
	}
	return r
}
func macd(c []float64) (float64, float64, float64) {
	e12 := ema(c, 12)
	e26 := ema(c, 26)
	dif := make([]float64, len(c))
	for i := range c {
		dif[i] = e12[i] - e26[i]
	}
	dea := ema(dif, 9)
	n := len(c) - 1
	return dif[n], dea[n], (dif[n] - dea[n]) * 2
}
func rsi(c []float64, p int) float64 {
	if len(c) < p+1 {
		return 50
	}
	g, l := 0.0, 0.0
	for i := len(c) - p; i < len(c); i++ {
		ch := c[i] - c[i-1]
		if ch > 0 {
			g += ch
		} else {
			l -= ch
		}
	}
	if l == 0 {
		return 100
	}
	return 100 - 100/(1+g/l)
}
func volRatio(b []model.Bar) float64 {
	if len(b) < 25 {
		return 1.0
	}
	n := len(b)
	r := 0.0
	for i := n - 5; i < n; i++ {
		r += float64(b[i].Volume)
	}
	p := 0.0
	for i := n - 25; i < n-5; i++ {
		p += float64(b[i].Volume)
	}
	if p == 0 {
		return 1.0
	}
	return (r / 5) / (p / 20)
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
