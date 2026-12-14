// Package regime 是行情状态的唯一判定入口。
// UI、策略内核与 LLM 提示都读取同一份快照，避免“首页显示震荡、策略按多头加仓”。
package regime

import (
	"math"
	"time"

	"aiguling/pkg/model"
)

// State 行情状态。
type State string

const (
	Bull    State = "bull"
	Neutral State = "neutral"
	Bear    State = "bear"
)

// Snapshot 是一次行情判定结果：状态、置信度与可解释的驱动因子。
type Snapshot struct {
	State      State    `json:"state"`
	Label      string   `json:"label"`
	Price      float64  `json:"price"`
	MA20       float64  `json:"ma20"`
	MA60       float64  `json:"ma60"`
	Breadth    float64  `json:"breadth"`
	Score      float64  `json:"score"`
	Confidence float64  `json:"confidence"`
	Drivers    []string `json:"drivers"`
	At         time.Time `json:"at"`
}

// Legacy 映射到 UI 沿用的 bull/bear/sideways 三态。
func (s Snapshot) Legacy() string {
	switch s.State {
	case Bull:
		return "bull"
	case Bear:
		return "bear"
	default:
		return "sideways"
	}
}

// ExposureCap 总仓位上限（占总资产）。
func (s Snapshot) ExposureCap() float64 {
	switch s.State {
	case Bull:
		return 0.85
	case Bear:
		return 0.35
	default:
		return 0.65
	}
}

// RiskFactor 单笔风险缩放。
func (s Snapshot) RiskFactor() float64 {
	switch s.State {
	case Bull:
		return 1.2
	case Bear:
		return 0.5
	default:
		return 1.0
	}
}

// Detect 用指数日线与市场宽度给出唯一判定。
// 打分由四个同权因子组成，任一日线不足时退化为中性并降低置信度。
func Detect(indexBars []model.Bar, breadth float64) Snapshot {
	now := time.Now()
	s := Snapshot{State: Neutral, Label: "震荡·平衡", Breadth: breadth, At: now}
	if len(indexBars) < 20 {
		s.Confidence = 0.2
		s.Drivers = []string{"指数日线不足20根，按中性处理"}
		return s
	}
	price := indexBars[len(indexBars)-1].Close
	ma20 := sma(indexBars, 20)
	ma60 := sma(indexBars, 60)
	s.Price, s.MA20, s.MA60 = round2(price), round2(ma20), round2(ma60)

	score := 0.0
	if ma60 > 0 {
		// 因子1：价格相对 MA20
		if price > ma20 {
			score += 25
			s.Drivers = append(s.Drivers, "指数站上MA20")
		} else {
			score -= 25
			s.Drivers = append(s.Drivers, "指数跌破MA20")
		}
		// 因子2：均线排列
		if ma20 > ma60*1.01 {
			score += 25
			s.Drivers = append(s.Drivers, "MA20高于MA60")
		} else if ma20 < ma60*0.99 {
			score -= 25
			s.Drivers = append(s.Drivers, "MA20低于MA60")
		}
		// 因子3：指数20日动量
		if len(indexBars) >= 21 {
			prev := indexBars[len(indexBars)-21].Close
			if prev > 0 {
				mom := (price - prev) / prev
				switch {
				case mom > 0.03:
					score += 25
					s.Drivers = append(s.Drivers, "20日动量为正")
				case mom < -0.03:
					score -= 25
					s.Drivers = append(s.Drivers, "20日动量为负")
				}
			}
		}
	}
	// 因子4：市场宽度（上涨家数占比）
	if breadth > 0 {
		switch {
		case breadth >= 0.6:
			score += 25
			s.Drivers = append(s.Drivers, "多数标的上涨")
		case breadth <= 0.4:
			score -= 25
			s.Drivers = append(s.Drivers, "多数标的下跌")
		}
	}
	s.Score = round2(score)

	switch {
	case score >= 35:
		s.State, s.Label = Bull, "牛市·进攻"
	case score <= -35:
		s.State, s.Label = Bear, "熊市·防守"
	default:
		s.State, s.Label = Neutral, "震荡·平衡"
	}
	// 离分界线越远越可信；20 分以内视为摇摆。
	s.Confidence = math.Min(1, 0.4+math.Abs(score)/100)
	if math.Abs(score) < 20 {
		s.Drivers = append(s.Drivers, "信号分歧，按中性降低仓位")
	}
	if len(s.Drivers) == 0 {
		s.Drivers = []string{"无有效驱动因子"}
	}
	return s
}

func sma(bars []model.Bar, n int) float64 {
	if len(bars) == 0 {
		return 0
	}
	if len(bars) < n {
		n = len(bars)
	}
	sum := 0.0
	for i := len(bars) - n; i < len(bars); i++ {
		sum += bars[i].Close
	}
	return sum / float64(n)
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
