package ai

import (
	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"sort"
	"time"
)

// Decider 决策生成器
type Decider struct {
	scorer *Scorer
}

func NewDecider() *Decider { return &Decider{scorer: NewScorer()} }

// Generate 生成今日决策建议（默认使用管理员核心池）。
func (d *Decider) Generate(acct *model.Account, gw *gateway.Gateway, cfg config.Config, marketState string) []model.Decision {
	return d.GenerateWithPool(acct, gw, cfg, marketState, cfg.EffectivePool())
}

// GenerateWithPool 使用指定候选池生成决策；空池时回退核心池。
func (d *Decider) GenerateWithPool(acct *model.Account, gw *gateway.Gateway, cfg config.Config, marketState string, pool []string) []model.Decision {
	if len(pool) == 0 {
		pool = cfg.EffectivePool()
	}
	params := cfg.AI
	if cfg.Market.Enabled {
		if p, ok := cfg.Regimes[marketState]; ok {
			params = p
		}
	}
	var decisions []model.Decision
	held := map[string]bool{}
	for _, p := range acct.Positions {
		held[p.Code] = true
	}

	// 1. 持仓股的卖出决策（跳过T+1和会导致持仓低于下限的非止损卖出）
	today := time.Now().Format("2006-01-02")
	for _, pos := range acct.Positions {
		if pos.BuyDate == today {
			continue // T+1：当日买入不可卖出
		}
		bars, err := gw.GetBars(pos.Code, 60)
		if err != nil {
			continue
		}
		score := d.scorer.Score(pos.Code, pos.Name, bars)
		if score.SellScore >= params.SellScore {
			// 非止损卖出时检查持仓下限
			if acct.PositionCount() <= cfg.MinPositions {
				continue
			}
			decisions = append(decisions, model.Decision{
				Code: pos.Code, Name: pos.Name, Action: "sell",
				Shares: pos.Shares, Price: pos.CurrentPrice,
				Score: score.SellScore, Reason: "卖出信号: " + joinSignals(score.Signals),
				Signals: score.Signals,
			})
		}
	}

	// 2. 候选池买入决策（评分排序取 top_n，持仓低于下限时降低门槛）
	type cand struct {
		code, name string
		score      ScoreResult
	}
	var cands []cand
	var all []cand
	buyThreshold := params.BuyScore
	// 持仓低于下限时，降低买入门槛以尽快达到下限
	if acct.PositionCount() < cfg.MinPositions {
		buyThreshold = params.BuyScore * 0.6
	}
	quotes, _ := gw.GetQuotes(pool)
	for _, code := range pool {
		if held[code] {
			continue
		}
		bars, err := gw.GetBars(code, 60)
		if err != nil {
			continue
		}
		name := config.DefaultNames[code]
		if q := quotes[code]; q.Name != "" {
			name = q.Name
		}
		if name == "" {
			name = code
		}
		s := d.scorer.Score(code, name, bars)
		all = append(all, cand{code, name, s})
		if s.BuyScore >= buyThreshold {
			cands = append(cands, cand{code, name, s})
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].score.BuyScore > cands[j].score.BuyScore })
	// 建仓保底：持仓不足下限时，按评分从高到低补足候选（多取 2 只以抵消高价股买不起的情况）
	if need := cfg.MinPositions - acct.PositionCount(); need > 0 && len(cands) < need {
		sort.Slice(all, func(i, j int) bool { return all[i].score.BuyScore > all[j].score.BuyScore })
		in := map[string]bool{}
		for _, c := range cands {
			in[c.code] = true
		}
		for _, c := range all {
			if in[c.code] {
				continue
			}
			cands = append(cands, c)
			in[c.code] = true
			if len(cands) >= need+2 {
				break
			}
		}
	}

	slots := cfg.MaxPositions - acct.PositionCount()
	if slots <= 0 {
		return decisions
	}
	if slots > params.TopN {
		slots = params.TopN
	}
	buyBudget := acct.Cash / float64(slots)
	count := 0
	for _, cd := range cands {
		if count >= params.TopN {
			break
		}
		if acct.PositionCount()+count >= cfg.MaxPositions {
			break
		}
		q, ok := quotes[cd.code]
		if !ok || q.Price <= 0 {
			continue
		}
		shares := int(buyBudget/q.Price/100) * 100
		if shares < 100 {
			continue
		}
		decisions = append(decisions, model.Decision{
			Code: cd.code, Name: cd.name, Action: "buy",
			Shares: shares, Price: q.Price,
			Score: cd.score.BuyScore, Reason: "买入信号: " + joinSignals(cd.score.Signals),
			Signals: cd.score.Signals,
		})
		count++
	}
	return decisions
}

func joinSignals(sigs []string) string {
	r := ""
	for i, s := range sigs {
		if i > 0 {
			r += ","
		}
		r += s
	}
	return r
}
