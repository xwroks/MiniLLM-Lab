package loop

import (
	"fmt"
	"log"
	"math"
	"sort"
	"strings"

	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

// P2：AI 自主买入提案。
// 量化策略没有买入动作且账户无核心持仓（空仓，或仅持卫星仓且名额未满）时，允许 LLM 从本轮“观察候选”（未达到量化买入门槛的
// 排名候选）中提名最多 1 只小仓试探；系统按卫星仓单只上限重算股数、止损与限价，
// 并继续经过统一风控闸门、自动授权与执行层检查，模型不得自行给出股数或绕过硬约束。
const (
	aiBuyProposalMinConfidence = 0.65
	aiBuyProposalMaxPerRound   = 1
)

// appendAIBuyProposals 从本轮复核结果中提取观察候选的 AI 买入提案并生成可执行决策。
// draft 是 LLM 复核前的量化草案（用于排除草案已处理的代码），merged 是复核合并后的决策。
func appendAIBuyProposals(acct *model.Account, draft, merged, review []model.Decision, plan *strategy.Plan, quotes map[string]model.Stock, rejects []model.ReviewRejection) ([]model.Decision, []model.ReviewRejection) {
	if acct == nil || plan == nil || len(review) == 0 {
		return nil, rejects
	}
	candPool := plan.WatchCandidates
	if len(candPool) == 0 {
		candPool = plan.Candidates
	}
	if len(candPool) == 0 {
		return nil, rejects
	}
	satValue, allowed := aiSatelliteProposalBudget(acct, plan.Params)
	if !allowed {
		return nil, rejects
	}
	for _, d := range draft {
		if d.Action == "buy" {
			return nil, rejects
		}
	}
	for _, d := range merged {
		if d.Action == "buy" {
			return nil, rejects
		}
	}
	acted := map[string]bool{}
	for _, d := range draft {
		acted[strings.ToLower(strings.TrimSpace(d.Code))] = true
	}
	byCode := map[string]strategy.Candidate{}
	order := map[string]int{}
	for i, c := range candPool {
		code := strings.ToLower(strings.TrimSpace(c.Code))
		if code == "" || acted[code] || c.Price <= 0 {
			continue
		}
		if _, ok := byCode[code]; ok {
			continue
		}
		byCode[code] = c
		order[code] = i
	}
	if len(byCode) == 0 {
		return nil, rejects
	}
	type proposal struct {
		candidate strategy.Candidate
		review    model.Decision
		code      string
	}
	var proposals []proposal
	seen := map[string]bool{}
	for _, d := range review {
		code := strings.ToLower(strings.TrimSpace(d.Code))
		if d.Action != "buy" || seen[code] {
			continue
		}
		seen[code] = true
		c, ok := byCode[code]
		if !ok {
			continue // 观察候选之外的代码不进入 AI 提案
		}
		text := reviewThesisText(d)
		if why := buyVetoReason(d); why != "" {
			rejects = append(rejects, aiProposalReject(d, why, text))
			continue
		}
		if d.Confidence < aiBuyProposalMinConfidence {
			rejects = append(rejects, aiProposalReject(d, fmt.Sprintf("ai_buy_low_confidence<%.2f", aiBuyProposalMinConfidence), text))
			continue
		}
		if !aiProposalCandidateEligible(c, plan.Params) {
			rejects = append(rejects, aiProposalReject(d, "ai_buy_candidate_not_eligible", text))
			continue
		}
		if _, ok := quotes[c.Code]; !ok {
			rejects = append(rejects, aiProposalReject(d, "ai_buy_no_quote", text))
			continue
		}
		proposals = append(proposals, proposal{candidate: c, review: d, code: code})
	}
	if len(proposals) == 0 {
		return nil, rejects
	}
	sort.SliceStable(proposals, func(i, j int) bool {
		if math.Abs(proposals[i].review.Confidence-proposals[j].review.Confidence) > 1e-9 {
			return proposals[i].review.Confidence > proposals[j].review.Confidence
		}
		return order[proposals[i].code] < order[proposals[j].code]
	})
	for _, over := range proposals[aiBuyProposalMaxPerRound:] {
		rejects = append(rejects, aiProposalReject(over.review, fmt.Sprintf("ai_buy_over_cap=%d", aiBuyProposalMaxPerRound), reviewThesisText(over.review)))
	}
	chosen := proposals[0]
	q, ok := quotes[chosen.candidate.Code]
	if !ok || q.Price <= 0 {
		return nil, rejects
	}
	dec, ok := buildAIBuyDecision(acct, chosen.candidate, q, plan.Params, chosen.review, satValue)
	if !ok {
		rejects = append(rejects, aiProposalReject(chosen.review, "ai_buy_sizing_failed", reviewThesisText(chosen.review)))
		return nil, rejects
	}
	log.Printf("[AI自主提案] 观察候选升级小仓试探 code=%s name=%s confidence=%.2f shares=%d price=%.2f stop=%.2f limit=%.2f",
		dec.Code, dec.Name, dec.Confidence, dec.Shares, dec.Price, dec.Stop, dec.LimitPrice)
	return []model.Decision{dec}, rejects
}

func aiProposalCandidateEligible(c strategy.Candidate, cfg strategy.Config) bool {
	if cfg.EnableT1Rotation {
		// 与卫星仓同一门槛真源：不允许负 EV 或低分候选借 AI 提案绕过量化约束。
		minScore, minRR, minEV := cfg.SatelliteMinScore, cfg.SatelliteMinRR2, cfg.SatelliteMinEV2Pct
		if minScore <= 0 {
			minScore = 45
		}
		if minRR <= 0 {
			minRR = 1.5
		}
		if minEV <= 0 {
			minEV = 0.001
		}
		if c.Score < minScore || c.RR2 < minRR || c.EV2 < minEV {
			return false
		}
	}
	if cfg.MaxDayPos > 0 && c.DayPos > 0 && c.DayPos/100 > cfg.MaxDayPos {
		return false
	}
	if cfg.MinOdds > 0 && c.Odds > 0 && c.Odds < cfg.MinOdds {
		return false
	}
	return c.Price > 0
}

func aiProposalReject(d model.Decision, reason, text string) model.ReviewRejection {
	return model.ReviewRejection{
		Code:       strings.ToLower(strings.TrimSpace(d.Code)),
		Action:     "buy",
		Confidence: d.Confidence,
		Reason:     reason,
		Text:       reviewExcerpt(text, 160),
	}
}

// aiSatelliteProposalBudget 判断 AI 自主提案是否仍处于“无核心持仓”的卫星仓授权范围。
// 空仓或仅持有卫星仓且名额未满时允许提案；已有核心持仓、卫星名额已满或总持仓达上限时阻断。
// 旧持仓缺少 line 标签时沿用市值占比近似，与新持仓的显式 line 标签兼容。
func aiSatelliteProposalBudget(acct *model.Account, cfg strategy.Config) (satValue float64, allowed bool) {
	if acct == nil {
		return 0, false
	}
	maxPos := cfg.SatelliteMaxPositions
	if maxPos < 1 {
		maxPos = 1
	}
	equity := acct.TotalAssets()
	if equity <= 0 {
		equity = acct.Cash
	}
	singleWeight := cfg.SatelliteMaxWeight / float64(maxPos)
	if singleWeight <= 0 {
		singleWeight = 0.025
	}
	if cfg.MaxPositions > 0 && len(acct.Positions) >= cfg.MaxPositions {
		return 0, false
	}
	satCount := 0
	for i := range acct.Positions {
		p := &acct.Positions[i]
		val := p.MarketValue
		if val <= 0 {
			px := p.CurrentPrice
			if px <= 0 {
				px = p.AvgCost
			}
			val = float64(p.Shares) * px
		}
		line := strings.ToLower(strings.TrimSpace(p.Line))
		isSat := line == "satellite"
		if line == "" && equity > 0 && val/equity <= singleWeight*1.4 {
			isSat = true
		}
		if !isSat {
			return 0, false
		}
		satCount++
		satValue += val
	}
	if satCount >= maxPos {
		return 0, false
	}
	return satValue, true
}

// buildAIBuyDecision 按卫星仓单只上限和现有风控预算重算 AI 买入提案的股数、止损、目标与限价。
func buildAIBuyDecision(acct *model.Account, c strategy.Candidate, q model.Stock, cfg strategy.Config, rev model.Decision, satValue float64) (model.Decision, bool) {
	equity := acct.TotalAssets()
	if equity <= 0 {
		equity = acct.Cash
	}
	price := q.Price
	if price <= 0 {
		price = c.Price
	}
	if equity <= 0 || price <= 0 {
		return model.Decision{}, false
	}
	maxPos := cfg.SatelliteMaxPositions
	if maxPos < 1 {
		maxPos = 1
	}
	singleWeight := cfg.SatelliteMaxWeight / float64(maxPos)
	if singleWeight <= 0 {
		singleWeight = 0.025
	}
	room := equity * singleWeight
	if capLeft := equity*cfg.SatelliteMaxWeight - satValue; capLeft > 0 && capLeft < room {
		room = capLeft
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
	shares := int(room/price/100) * 100
	if shares <= 0 {
		// A 股整手约束：2.5% 单只额度不足 100 股时，允许按 1 手建仓，
		// 但总金额不得超过卫星仓 5% 总资金上限，避免高价股永远无法小仓试探。
		if maxTotal := equity*cfg.SatelliteMaxWeight - satValue; maxTotal > 0 && price*100 <= maxTotal+0.001 {
			shares = 100
		}
	}
	if shares <= 0 {
		return model.Decision{}, false
	}
	if maxHeat := equity * cfg.MaxPortfolioHeat; maxHeat > 0 {
		if riskShares := int(maxHeat/stopDist/100) * 100; riskShares < shares {
			shares = riskShares
		}
	}
	avail := acct.Cash - equity*cfg.MinCashPct
	if avail <= 0 {
		return model.Decision{}, false
	}
	if cashShares := int(avail/price/100) * 100; cashShares < shares {
		shares = cashShares
	}
	if shares <= 0 {
		return model.Decision{}, false
	}
	value := float64(shares) * price
	if value < cfg.SatelliteMinTicket || value < price*100 {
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
	reason := strings.TrimSpace(rev.Reason)
	if reason == "" {
		reason = "观察候选催化与量价确认"
	}
	dec := model.Decision{
		Code: c.Code, Name: c.Name, Action: "buy", Shares: shares, Price: price,
		Score: c.Score, Reason: "AI自主提案[观察候选]：" + aiTruncateText(reason, 120),
		Signals:    []string{"AI自主提案", "satellite", fmt.Sprintf("信心%.0f%%", rev.Confidence*100)},
		Confidence: rev.Confidence, LLMOverride: true, LLMReason: rev.LLMReason,
		Risk: rev.Risk, Invalidation: rev.Invalidation,
		Stop: stop, Target: target, EntryLow: c.EntryLow, EntryHigh: c.Entry,
		ATR: c.ATR, Odds: c.Odds, DayPos: c.DayPos, VWAP: c.VWAP,
		EntryStyle: c.EntryStyle, EV2: c.EV2, RR2: c.RR2, HorizonDays: cfg.HorizonDays,
	}
	if cfg.LimitEntry && c.Entry > 0 && c.Entry < price {
		dec.OrderType = "limit"
		dec.LimitPrice = math.Round(c.Entry*100) / 100
	}
	return dec, true
}

func aiTruncateText(s string, maxRunes int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxRunes {
		return string(r)
	}
	return string(r[:maxRunes]) + "…"
}
