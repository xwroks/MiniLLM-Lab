package opportunity

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"aiguling/pkg/charter"
	"aiguling/pkg/marketboard"
)

// LLMPick 是 LLM 必须返回的结构化结论。
type LLMPick struct {
	Code         string  `json:"code"`
	Score        float64 `json:"score"`
	Category     string  `json:"category"`
	Thesis       string  `json:"thesis"`
	Risks        string  `json:"risks"`
	ExpectedLow  float64 `json:"expected_low"`
	ExpectedHigh float64 `json:"expected_high"`
	Horizon      string  `json:"horizon"`
}

// BuildPrompt 生成全市场候选的 LLM 深析提示词。
func BuildPrompt(overview marketboard.Overview, candidates []Item) (string, string) {
	system := charter.Prompt() + "\n\n" + `你是 A 股交易研究助手，负责在量化初筛结果上做二次研判。
必须遵守：
1. 只能从给出的候选列表里选择，禁止编造、替换或推荐候选外的股票。
2. 决策排序：优先判断未来 1–2 个交易日的短期获利空间（量价、资金、催化、赔率），其次才参考中期趋势与估值；不得因长期估值低或故事好而推荐短期无催化的标的。
3. 不承诺收益；预期收益是研究区间，不是保证。
4. 输出严格 JSON，不要 Markdown、不要解释文字。
5. 返回 20–50 只；category 只能是 core（优选）、growth（预期收益）、watch（观察/高风险）。
6. 当前系统以 1–2 个交易日的短期获利为第一优先级，长期仅作次优参考；预期区间按 1–2 个交易日口径给出，不写长期持有建议。
JSON 结构：{"picks":[{"code":"sh600519","score":0-100,"category":"core","thesis":"一句话逻辑","risks":"一句话风险","expected_low":1.5,"expected_high":4.0,"horizon":"1–2 个交易日"}]}`

	var b strings.Builder
	b.WriteString("市场总纲：\n")
	b.WriteString(marketSummary(overview))
	b.WriteString("\n\n量化候选（按量化评分排序）：\n")
	for i := range candidates {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, FormatItemLine(candidates[i])))
	}
	b.WriteString("\n请只从以上候选选择，输出 JSON。")
	return system, b.String()
}

func marketSummary(o marketboard.Overview) string {
	parts := make([]string, 0, 6)
	parts = append(parts, fmt.Sprintf("时间 %s · %s · 快照 %s", o.AsOf, o.Session, o.Source))
	if len(o.Indexes) > 0 {
		idx := make([]string, 0, len(o.Indexes))
		for _, q := range o.Indexes {
			idx = append(idx, fmt.Sprintf("%s %.2f(%+.2f%%)", q.Name, q.Price, q.Pct))
		}
		parts = append(parts, "指数 "+strings.Join(idx, "；"))
	}
	parts = append(parts, fmt.Sprintf("涨跌 %d/%d/%d，涨停 %d 跌停 %d，温度 %d(%s)",
		o.Breadth.Up, o.Breadth.Down, o.Breadth.Flat, o.Breadth.LimitUp, o.Breadth.LimitDown, o.Temperature.Score, o.Temperature.Label))
	parts = append(parts, fmt.Sprintf("成交额 %.2f 亿，覆盖 %d/%d（%.1f%%）", o.Liquidity.Amount/1e8, o.Universe, o.Expected, o.Completeness))
	return strings.Join(parts, "\n")
}

// ApplyLLM 把模型返回的 JSON 覆盖到量化结果上。返回实际采纳的条数。
// 非法代码、重复代码、候选外代码会被丢弃；全部无效时返回错误，由调用方回退量化结果。
func ApplyLLM(res *Result, raw string) (int, error) {
	if res == nil {
		return 0, errors.New("empty result")
	}
	body := extractJSON(raw)
	if body == "" {
		return 0, errors.New("模型未返回 JSON")
	}
	var payload struct {
		Picks []LLMPick `json:"picks"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return 0, fmt.Errorf("模型 JSON 解析失败: %w", err)
	}
	if len(payload.Picks) == 0 {
		return 0, errors.New("模型未返回 picks")
	}

	byCode := make(map[string]*Item, len(res.Candidates)*2)
	for i := range res.Candidates {
		it := &res.Candidates[i]
		byCode[strings.ToLower(it.Code)] = it
		if it.Code6 != "" {
			byCode[strings.ToLower(it.Code6)] = it
		}
	}
	seen := map[string]bool{}
	applied := make([]Item, 0, len(payload.Picks))
	for _, p := range payload.Picks {
		code := NormalizeCode(p.Code)
		it := byCode[strings.ToLower(code)]
		if it == nil {
			it = byCode[strings.ToLower(strings.TrimSpace(p.Code))]
		}
		if it == nil || seen[it.Code] {
			continue
		}
		seen[it.Code] = true
		score := clamp(p.Score, 0, 100)
		if score == 0 {
			score = it.QuantScore
		}
		it.Score = round1(score)
		it.AIScore = round1(score)
		it.Source = "llm"
		if c := normalizeCategory(p.Category); c != "" {
			it.Category = c
		}
		applyCategory(it)
		if t := cleanText(p.Thesis); t != "" {
			it.Thesis = t
		}
		if r := cleanText(p.Risks); r != "" {
			it.Risks = r
		}
		if p.ExpectedLow > 0 && p.ExpectedHigh > p.ExpectedLow {
			it.ExpectedLow = round1(clamp(p.ExpectedLow, 0, 30))
			it.ExpectedHigh = round1(clamp(p.ExpectedHigh, 0, 40))
		}
		if h := cleanText(p.Horizon); h != "" {
			it.Horizon = h
		}
		applied = append(applied, *it)
	}
	if len(applied) == 0 {
		return 0, errors.New("模型返回的代码均不在候选中")
	}

	sort.SliceStable(res.Candidates, func(i, j int) bool {
		if res.Candidates[i].Score == res.Candidates[j].Score {
			return res.Candidates[i].QuantScore > res.Candidates[j].QuantScore
		}
		return res.Candidates[i].Score > res.Candidates[j].Score
	})
	res.Analysis = "llm"
	res.LLMError = ""
	res.Picks = append([]Item(nil), res.Candidates...)
	if len(res.Picks) > DefaultPicks {
		res.Picks = res.Picks[:DefaultPicks]
	}
	return len(applied), nil
}

func extractJSON(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return ""
	}
	return strings.TrimSpace(s[start : end+1])
}

func normalizeCategory(c string) string {
	switch strings.ToLower(strings.TrimSpace(c)) {
	case CategoryCore, "buy", "strong_buy", "优选", "ai优选":
		return CategoryCore
	case CategoryGrowth, "expected_return", "预期收益":
		return CategoryGrowth
	case CategoryWatch, "risk", "观察", "高风险":
		return CategoryWatch
	default:
		return ""
	}
}

func applyCategory(it *Item) {
	switch it.Category {
	case CategoryCore:
		it.Action = "可买入"
		if it.Horizon == "" {
			it.Horizon = "1–2 个交易日"
		}
	case CategoryGrowth:
		it.Action = "关注/分批"
		if it.Horizon == "" {
			it.Horizon = "2–5 个交易日"
		}
	default:
		it.Category = CategoryWatch
		it.Action = "观望"
		if it.Horizon == "" {
			it.Horizon = "观察"
		}
	}
}

func cleanText(v string) string {
	v = strings.TrimSpace(v)
	v = strings.ReplaceAll(v, "\n", " ")
	v = strings.ReplaceAll(v, "\r", "")
	if len([]rune(v)) > 90 {
		r := []rune(v)
		v = string(r[:90]) + "…"
	}
	return v
}
