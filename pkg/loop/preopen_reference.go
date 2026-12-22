package loop

import (
	"sort"
	"strings"

	"aiguling/pkg/model"
)

// enrichPreopenReferences 把 AI 复核给出的参考阶段、任务条件与失效条件，
// 回填到合并后的参考计划条目中。量化草案条目不直接携带 LLM 文案，
// 若不回填，非交易时段页面只剩策略理由，看不到下一交易日的验证条件。
func enrichPreopenReferences(decisions, review []model.Decision) []model.Decision {
	if len(decisions) == 0 || len(review) == 0 {
		return decisions
	}
	byKey := make(map[string]model.Decision, len(review))
	for _, r := range review {
		code := strings.ToLower(strings.TrimSpace(r.Code))
		action := strings.ToLower(strings.TrimSpace(r.Action))
		if code == "" || (action != "buy" && action != "sell") {
			continue
		}
		key := code + "|" + action
		if _, exists := byKey[key]; !exists {
			byKey[key] = r
		}
	}
	for i := range decisions {
		d := &decisions[i]
		code := strings.ToLower(strings.TrimSpace(d.Code))
		action := strings.ToLower(strings.TrimSpace(d.Action))
		r, ok := byKey[code+"|"+action]
		if !ok {
			continue
		}
		if d.Confidence <= 0 && r.Confidence > 0 {
			d.Confidence = r.Confidence
		}
		if d.RefPhase == "" {
			d.RefPhase = r.RefPhase
		}
		if d.RefCondition == "" {
			d.RefCondition = r.RefCondition
		}
		if d.Risk == "" {
			d.Risk = r.Risk
		}
		if d.Invalidation == "" {
			d.Invalidation = r.Invalidation
		}
	}
	return decisions
}

// orderPreopenReferences 将下一交易日参考任务整理为：
// 买入观察在前（按信心、量化评分排序），持仓卖出观察在后；同时写入任务序号。
// 这里只做展示/提示词排序，不改变任何交易执行逻辑。
func orderPreopenReferences(passed []model.Decision) []model.Decision {
	if len(passed) == 0 {
		return passed
	}
	buys := make([]model.Decision, 0, len(passed))
	sells := make([]model.Decision, 0, len(passed))
	for _, d := range passed {
		d.ReferenceOnly = true
		if d.Confidence <= 0 {
			if d.Action == "sell" {
				d.Confidence = 0.8
			} else {
				d.Confidence = d.Score / 100
				if d.Confidence < 0.35 {
					d.Confidence = 0.35
				}
				// 未经 AI 明确背书的量化候选，信心回退不高于 0.65，避免压过 AI 明确评估的候选。
				if d.Confidence > 0.65 {
					d.Confidence = 0.65
				}
			}
		}
		d.RefPhase = normalizeRefPhase(d.RefPhase)
		if strings.TrimSpace(d.RefCondition) == "" {
			if d.Action == "sell" {
				d.RefCondition = "开盘后结合实时行情、量能、板块与公告复核卖出条件；未确认前仅观察"
			} else {
				d.RefCondition = "开盘后结合实时行情、量能、板块与资讯复核买点条件；未确认前仅观察"
			}
		}
		switch d.Action {
		case "buy":
			buys = append(buys, d)
		case "sell":
			sells = append(sells, d)
		}
	}
	sort.SliceStable(buys, func(i, j int) bool {
		if buys[i].Confidence != buys[j].Confidence {
			return buys[i].Confidence > buys[j].Confidence
		}
		return buys[i].Score > buys[j].Score
	})
	sort.SliceStable(sells, func(i, j int) bool {
		if sells[i].Confidence != sells[j].Confidence {
			return sells[i].Confidence > sells[j].Confidence
		}
		return sells[i].Score > sells[j].Score
	})
	out := make([]model.Decision, 0, len(buys)+len(sells))
	out = append(out, buys...)
	out = append(out, sells...)
	for i := range out {
		out[i].RefOrder = i + 1
	}
	return out
}

func normalizeRefPhase(phase string) string {
	s := strings.TrimSpace(phase)
	switch {
	case s == "":
		return "开盘后验证"
	case strings.Contains(s, "竞价"):
		return "竞价"
	case strings.Contains(s, "开盘"):
		return "开盘30分钟"
	case strings.Contains(s, "回踩") || strings.Contains(s, "盘中"):
		return "盘中回踩"
	case strings.Contains(s, "尾盘"):
		return "尾盘确认"
	default:
		return "开盘后验证"
	}
}
