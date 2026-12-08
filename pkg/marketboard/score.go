package marketboard

import (
	"fmt"
	"sort"
	"strings"
)

// PrepareStocks 计算热度分与四类规则评分。列表拷贝后计算，避免影响原始快照。
func PrepareStocks(in []Stock) []Stock {
	out := make([]Stock, len(in))
	copy(out, in)
	ComputeHeat(out)
	for i := range out {
		prepareScores(&out[i])
	}
	return out
}

func prepareScores(s *Stock) {
	s.RiskScore, s.RiskTags = scoreRisk(s)
	s.ConfidenceScore = scoreConfidence(s)
	s.SpeculationScore = scoreSpeculation(s)
	s.LongScore = scoreLong(s)
}

func scoreRisk(s *Stock) (float64, []string) {
	score := 0.0
	reasons := make([]string, 0, 4)
	if s.IsST {
		score += 40
		reasons = append(reasons, "ST/退市风险")
	}
	if s.PE <= 0 || s.PE > 150 {
		score += 15
		if s.PE <= 0 {
			reasons = append(reasons, "PE≤0/亏损")
		} else {
			reasons = append(reasons, "PE>150")
		}
	}
	if s.Pct60 >= 80 {
		score += 15
		reasons = append(reasons, "60日涨幅≥80%")
	}
	if s.Turnover >= 20 {
		score += 15
		reasons = append(reasons, "换手≥20%")
	}
	if s.Amplitude >= 12 {
		score += 10
		reasons = append(reasons, "振幅≥12%")
	}
	if s.MainInflowRatio <= -5 {
		score += 10
		reasons = append(reasons, "主力净占比≤-5%")
	}
	if s.FloatCap > 0 && s.FloatCap <= 3e9 {
		score += 5
		reasons = append(reasons, "流通市值≤30亿")
	}
	if score > 100 {
		score = 100
	}
	return score, reasons
}

func scoreConfidence(s *Stock) float64 {
	score := 0.0
	if s.MainInflowRatio >= 3 {
		score += 20
	} else if s.MainInflowRatio > 0 {
		score += 10
	}
	if s.PE > 0 {
		switch {
		case s.PE <= 30:
			score += 20
		case s.PE <= 50:
			score += 10
		}
	}
	if s.PB > 0 && s.PB <= 3 {
		score += 10
	}
	if s.Pct >= -2 && s.Pct <= 5 {
		score += 15
	}
	if s.Turnover >= 2 && s.Turnover <= 10 {
		score += 15
	}
	if s.Pct60 >= -10 && s.Pct60 <= 30 {
		score += 15
	}
	if s.TotalCap >= 1e10 {
		score += 5
	}
	if score > 100 {
		score = 100
	}
	return score
}

func scoreSpeculation(s *Stock) float64 {
	score := 0.0
	if s.Amplitude >= 8 && s.Amplitude <= 20 {
		score += 20
	}
	if s.Turnover >= 10 && s.Turnover <= 30 {
		score += 20
	}
	if s.FloatCap > 0 && s.FloatCap <= 1e10 {
		score += 15
	}
	if s.Pct >= 3 {
		score += 15
	}
	if s.Speed >= 1 {
		score += 10
	}
	if len(s.Concepts) >= 3 {
		score += 10
	}
	if s.MainInflowRatio >= 0 {
		score += 10
	}
	if score > 100 {
		score = 100
	}
	return score
}

func scoreLong(s *Stock) float64 {
	score := 0.0
	switch {
	case s.TotalCap >= 1e11:
		score += 20
	case s.TotalCap >= 3e10:
		score += 15
	case s.TotalCap >= 1e10:
		score += 8
	}
	if s.PE > 0 {
		switch {
		case s.PE <= 20:
			score += 20
		case s.PE <= 30:
			score += 10
		}
	}
	if s.PB > 0 && s.PB <= 2 {
		score += 15
	} else if s.PB > 2 && s.PB <= 4 {
		score += 5
	}
	if s.Pct60 >= -20 && s.Pct60 <= 20 {
		score += 15
	}
	if s.Turnover <= 5 {
		score += 10
	}
	if s.MainInflowRatio >= 0 {
		score += 10
	}
	if stableIndustry(s.Industry) {
		score += 10
	}
	if score > 100 {
		score = 100
	}
	return score
}

func stableIndustry(industry string) bool {
	keywords := []string{"银行", "保险", "公用事业", "电力", "燃气", "水务", "食品饮料", "白酒", "医药", "医疗", "消费"}
	for _, k := range keywords {
		if strings.Contains(industry, k) {
			return true
		}
	}
	return false
}

// ScoreDetails 返回四类评分的分数和原因，供个股检查器展示。
func ScoreDetails(s Stock) map[string]ScoreDetail {
	return map[string]ScoreDetail{
		"risk":        {Score: s.RiskScore, Reasons: riskReasons(s)},
		"confidence":  {Score: s.ConfidenceScore, Reasons: confidenceReasons(s)},
		"speculation": {Score: s.SpeculationScore, Reasons: speculationReasons(s)},
		"long":        {Score: s.LongScore, Reasons: longReasons(s)},
	}
}

func riskReasons(s Stock) []string {
	out := make([]string, 0, len(s.RiskTags))
	for _, t := range s.RiskTags {
		out = append(out, t)
	}
	return out
}

func confidenceReasons(s Stock) []string {
	out := make([]string, 0, 3)
	if s.MainInflowRatio >= 3 {
		out = append(out, fmt.Sprintf("主力净占比 %.1f%%", s.MainInflowRatio))
	}
	if s.PE > 0 && s.PE <= 30 {
		out = append(out, fmt.Sprintf("PE %.1f", s.PE))
	}
	if s.Pct60 >= -10 && s.Pct60 <= 30 {
		out = append(out, fmt.Sprintf("60日 %+.1f%%", s.Pct60))
	}
	return out
}

func speculationReasons(s Stock) []string {
	out := make([]string, 0, 3)
	if s.Amplitude >= 8 {
		out = append(out, fmt.Sprintf("振幅 %.1f%%", s.Amplitude))
	}
	if s.Turnover >= 10 {
		out = append(out, fmt.Sprintf("换手 %.1f%%", s.Turnover))
	}
	if s.Speed >= 1 {
		out = append(out, fmt.Sprintf("涨速 %+.2f%%", s.Speed))
	}
	return out
}

func longReasons(s Stock) []string {
	out := make([]string, 0, 3)
	if s.TotalCap >= 1e10 {
		out = append(out, fmt.Sprintf("总市值 %.0f亿", s.TotalCap/1e8))
	}
	if s.PE > 0 && s.PE <= 30 {
		out = append(out, fmt.Sprintf("PE %.1f", s.PE))
	}
	if s.Pct60 >= -20 && s.Pct60 <= 20 {
		out = append(out, fmt.Sprintf("60日 %+.1f%%", s.Pct60))
	}
	return out
}

// ComputeHeat 按成交额、换手、涨速、主力净占比、量比的百分位计算热度分。
func ComputeHeat(stocks []Stock) {
	if len(stocks) == 0 {
		return
	}
	amount := rankValues(stocks, func(s Stock) float64 { return s.Amount })
	turnover := rankValues(stocks, func(s Stock) float64 { return s.Turnover })
	speed := rankValues(stocks, func(s Stock) float64 { return s.Speed })
	inflow := rankValues(stocks, func(s Stock) float64 { return s.MainInflowRatio })
	volRatio := rankValues(stocks, func(s Stock) float64 { return s.VolumeRatio })
	for i := range stocks {
		stocks[i].HeatScore = 0.35*amount[i] + 0.25*turnover[i] + 0.15*speed[i] + 0.15*inflow[i] + 0.10*volRatio[i]
	}
}

func rankValues(stocks []Stock, get func(Stock) float64) []float64 {
	type pair struct {
		v float64
		i int
	}
	pairs := make([]pair, len(stocks))
	for i, s := range stocks {
		pairs[i] = pair{v: get(s), i: i}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].v < pairs[j].v })
	out := make([]float64, len(stocks))
	for rank, p := range pairs {
		if len(pairs) == 1 {
			out[p.i] = 100
			continue
		}
		out[p.i] = float64(rank) / float64(len(pairs)-1) * 100
	}
	return out
}
