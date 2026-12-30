package loop

import (
	"math"
	"sort"
	"strings"

	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

const (
	// preopenAIBuyRefMax 限制盘前参考计划中 AI 新增的买入观察数量，避免计划膨胀。
	preopenAIBuyRefMax = 2
	// preopenAIBuyRefMinConfidence 是 AI 从量化候选中提名下一交易日买入观察的最低信心。
	preopenAIBuyRefMinConfidence = 0.60
)

// appendPreopenBuyReferences 在非交易时段参考计划中合并 AI 提名的下一交易日买入观察。
//
// 量化草案没有可执行买入（例如熊市空仓、仓位/现金受限）时，LLM 仍可从
// Plan.Brief() 已展示的量化候选（前 strategy.BriefCandidateLimit 只）中提名最多 2 只作为参考观察。
// 这些条目仅写入 ReferenceOnly 参考计划，不进入实际执行；股数、买区、止损与
// 目标价由策略候选统一提供，不使用模型输出，也不占用真实资金/持仓额度。
func appendPreopenBuyReferences(acct *model.Account, decisions, review []model.Decision, plan *strategy.Plan, quotes map[string]model.Stock, rejects []model.ReviewRejection) ([]model.Decision, []model.ReviewRejection) {
	if plan == nil || len(review) == 0 {
		return decisions, rejects
	}
	noteReject := func(d model.Decision, reason, text string) {
		rejects = append(rejects, model.ReviewRejection{
			Code:       strings.ToLower(strings.TrimSpace(d.Code)),
			Action:     d.Action,
			Confidence: d.Confidence,
			Reason:     reason,
			Text:       reviewExcerpt(text, 160),
		})
	}

	// 草案已有可执行买入时，参考计划沿用草案买入，不再追加 AI 额外买入。
	for _, d := range decisions {
		if strings.EqualFold(strings.TrimSpace(d.Action), "buy") {
			return decisions, rejects
		}
	}

	// 只允许从 Brief 中列出的量化候选（最多前 strategy.BriefCandidateLimit 只）提名，避免模型凭记忆选股。
	limit := len(plan.Candidates)
	if limit > strategy.BriefCandidateLimit {
		limit = strategy.BriefCandidateLimit
	}
	candByCode := make(map[string]strategy.Candidate, limit)
	for i := 0; i < limit; i++ {
		c := plan.Candidates[i]
		code := strings.ToLower(strings.TrimSpace(c.Code))
		if code != "" {
			candByCode[code] = c
		}
	}
	if len(candByCode) == 0 {
		return decisions, rejects
	}

	held := make(map[string]bool, len(acct.Positions))
	if acct != nil {
		for _, p := range acct.Positions {
			held[strings.ToLower(strings.TrimSpace(p.Code))] = true
		}
	}
	inPlan := make(map[string]bool, len(decisions))
	for _, d := range decisions {
		inPlan[strings.ToLower(strings.TrimSpace(d.Code))] = true
	}
	hold := make(map[string]bool)
	for _, r := range review {
		if strings.EqualFold(strings.TrimSpace(r.Action), "hold") {
			hold[strings.ToLower(strings.TrimSpace(r.Code))] = true
		}
	}

	type buyNominee struct {
		cand strategy.Candidate
		rev  model.Decision
	}
	seen := make(map[string]int)
	nominees := make([]buyNominee, 0)
	for _, r := range review {
		if !strings.EqualFold(strings.TrimSpace(r.Action), "buy") {
			continue
		}
		code := strings.ToLower(strings.TrimSpace(r.Code))
		if code == "" {
			continue
		}
		cand, ok := candByCode[code]
		if !ok {
			noteReject(r, "preopen_ai_buy_not_in_quant_candidates", reviewThesisText(r))
			continue
		}
		if held[code] {
			noteReject(r, "preopen_ai_buy_already_held", reviewThesisText(r))
			continue
		}
		if inPlan[code] {
			noteReject(r, "preopen_ai_buy_conflict_existing_decision", reviewThesisText(r))
			continue
		}
		if hold[code] {
			noteReject(r, "preopen_ai_buy_vetoed_by_hold", reviewThesisText(r))
			continue
		}
		if why := buyVetoReason(r); why != "" {
			noteReject(r, "preopen_ai_buy_veto="+why, reviewThesisText(r))
			continue
		}
		if r.Confidence < preopenAIBuyRefMinConfidence {
			noteReject(r, "preopen_ai_buy_low_confidence<0.60", reviewThesisText(r))
			continue
		}
		if idx, exists := seen[code]; exists {
			if r.Confidence > nominees[idx].rev.Confidence {
				nominees[idx].rev = r
			}
			continue
		}
		seen[code] = len(nominees)
		nominees = append(nominees, buyNominee{cand: cand, rev: r})
	}
	sort.SliceStable(nominees, func(i, j int) bool {
		if nominees[i].rev.Confidence != nominees[j].rev.Confidence {
			return nominees[i].rev.Confidence > nominees[j].rev.Confidence
		}
		return nominees[i].cand.Score > nominees[j].cand.Score
	})
	if len(nominees) == 0 {
		return decisions, rejects
	}
	added := make([]model.Decision, 0, preopenAIBuyRefMax)
	for i, n := range nominees {
		if i >= preopenAIBuyRefMax {
			noteReject(n.rev, "preopen_ai_buy_over_cap=2", reviewThesisText(n.rev))
			continue
		}
		ref, ok := buildPreopenBuyReference(n.cand, quotes, n.rev, plan.Params)
		if !ok {
			noteReject(n.rev, "preopen_ai_buy_no_valid_quote", reviewThesisText(n.rev))
			continue
		}
		added = append(added, ref)
	}
	if len(added) == 0 {
		return decisions, rejects
	}
	out := make([]model.Decision, 0, len(decisions)+len(added))
	out = append(out, decisions...)
	out = append(out, added...)
	return out, rejects
}

func buildPreopenBuyReference(c strategy.Candidate, quotes map[string]model.Stock, rev model.Decision, cfg strategy.Config) (model.Decision, bool) {
	q := quotes[strings.ToLower(strings.TrimSpace(c.Code))]
	price := q.Price
	if price <= 0 {
		price = c.Price
	}
	if price <= 0 {
		return model.Decision{}, false
	}
	stop := c.Stop
	if stop <= 0 || stop >= price {
		if c.ATR > 0 {
			stop = price - math.Max(c.ATR*1.5, price*0.03)
		} else {
			stop = price * 0.94
		}
	}
	stopDist := price - stop
	if stopDist <= 0 {
		return model.Decision{}, false
	}
	target := c.Target
	if target <= price {
		tp := cfg.TakeProfitR
		if tp <= 0 {
			tp = 2.5
		}
		target = price + tp*stopDist
	}
	shares := c.Shares
	if shares <= 0 {
		shares = 100
	}
	name := c.Name
	if name == "" {
		name = q.Name
	}
	reason := strings.TrimSpace(rev.Reason)
	if reason == "" {
		reason = strings.TrimSpace(c.Reason)
	}
	if reason == "" {
		reason = "量化候选评分靠前，等待下一交易日量价确认"
	}
	horizon := c.HorizonDays
	if horizon <= 0 {
		horizon = cfg.HorizonDays
	}
	dec := model.Decision{
		Code: c.Code, Name: name, Action: "buy", Shares: shares, Price: roundRefPrice(price),
		Score: c.Score, Reason: "AI参考买入[量化候选]：" + aiTruncateText(reason, 120),
		Signals:    []string{"AI参考买入", "preopen", "reference"},
		Confidence: rev.Confidence, LLMOverride: true, LLMReason: rev.LLMReason,
		Risk: rev.Risk, Invalidation: rev.Invalidation,
		Stop: roundRefPrice(stop), Target: roundRefPrice(target), EntryLow: c.EntryLow, EntryHigh: c.Entry,
		ATR: c.ATR, Odds: c.Odds, DayPos: c.DayPos, VWAP: c.VWAP,
		EntryStyle: c.EntryStyle, EV2: c.EV2, RR2: c.RR2, HorizonDays: horizon,
		ReferenceOnly: true, RefPhase: rev.RefPhase, RefCondition: rev.RefCondition,
	}
	if cfg.LimitEntry && c.Entry > 0 && c.Entry < price {
		dec.OrderType = "limit"
		dec.LimitPrice = roundRefPrice(c.Entry)
	}
	return dec, true
}

func roundRefPrice(v float64) float64 {
	return math.Round(v*100) / 100
}
