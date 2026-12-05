// Package advice 负责 AI 建议的生命周期：生成、去重、过期、预览与统计。
package advice

import (
	"fmt"
	"math"
	"sync"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

type Service struct {
	db *store.DB

	mu        sync.Mutex
	previewed map[int64]time.Time
}

func New(db *store.DB) *Service {
	return &Service{db: db, previewed: map[int64]time.Time{}}
}

// Expire 清理已到期建议。
func (s *Service) Expire(uid int64) {
	_ = s.db.ExpireAdviceBefore(uid, time.Now())
}

// SaveDecisions 将决策转换为建议；同一标的同方向已有 pending 时跳过。
// maxPending<=0 表示不限制。
func (s *Service) SaveDecisions(uid int64, ds []model.Decision, acct *model.Account, quotes map[string]model.Stock,
	source string, ttl time.Duration, maxPending int) ([]model.Advice, error) {
	s.Expire(uid)
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	if source == "" {
		source = "intraday"
	}
	if maxPending > 0 && len(s.db.LoadAdvice(uid, "pending", 200)) >= maxPending {
		return nil, fmt.Errorf("待处理建议已达上限 %d 条", maxPending)
	}
	batch := fmt.Sprintf("%d-%d", uid, time.Now().UnixNano())
	out := make([]model.Advice, 0, len(ds))
	for _, d := range ds {
		if d.Action != "buy" && d.Action != "sell" {
			continue
		}
		if s.db.CountPendingAdvice(uid, d.Code, d.Action) > 0 {
			continue
		}
		conf := d.Confidence
		if conf <= 0 {
			conf = 0.6
		}
		a := &model.Advice{
			UserID: uid, Date: time.Now().Format("2006-01-02"), Code: d.Code, Name: d.Name,
			Action: d.Action, Shares: d.Shares, Price: d.Price, Confidence: conf,
			Thesis: d.Reason, Risks: d.Risk, Invalidation: d.Invalidation,
			Status: "pending", BatchID: batch, Source: source, Priority: priority(d),
			ExpiresAt: time.Now().Add(ttl), Evidence: d.Signals,
			Impact: Impact(acct, quotes, d), CreatedAt: time.Now(),
		}
		id, err := s.db.SaveAdvice(a)
		if err != nil {
			return out, err
		}
		a.ID = id
		out = append(out, *a)
	}
	return out, nil
}

// Impact 估算建议执行后的现金、金额、权重变化。
func Impact(acct *model.Account, quotes map[string]model.Stock, d model.Decision) map[string]any {
	if acct == nil {
		return nil
	}
	price := d.Price
	if q, ok := quotes[d.Code]; ok && q.Price > 0 {
		price = q.Price
	}
	amount := float64(d.Shares) * price
	equity := acct.Cash
	var heldValue float64
	for _, p := range acct.Positions {
		v := float64(p.Shares) * p.AvgCost
		if q, ok := quotes[p.Code]; ok && q.Price > 0 {
			v = float64(p.Shares) * q.Price
		}
		equity += v
		if p.Code == d.Code {
			heldValue = v
		}
	}
	cashAfter := acct.Cash
	weightBefore := 0.0
	if equity > 0 {
		weightBefore = heldValue / equity
	}
	if d.Action == "buy" {
		cashAfter -= amount
	} else {
		cashAfter += amount
	}
	weightAfter := weightBefore
	if equity > 0 {
		if d.Action == "buy" {
			weightAfter = (heldValue + amount) / equity
		} else {
			weightAfter = math.Max(0, heldValue-amount) / equity
		}
	}
	fee := math.Max(5, amount*0.00025) + amount*0.00001
	if d.Action == "sell" {
		fee += amount * 0.0005
	}
	return map[string]any{
		"price": price, "amount": amount, "fee": fee, "cash_after": cashAfter,
		"equity": equity, "weight_before": weightBefore, "weight_after": weightAfter,
	}
}

// Stats 返回建议统计。
func (s *Service) Stats(uid int64) map[string]any { return s.db.AdviceStats(uid) }

// Preview 返回建议的下单预览与风险提示（不执行）。
func (s *Service) Preview(uid, id int64, acct *model.Account, quotes map[string]model.Stock) (map[string]any, error) {
	a, err := s.db.GetAdvice(uid, id)
	if err != nil {
		return nil, fmt.Errorf("建议不存在")
	}
	if a.Status != "pending" {
		return nil, fmt.Errorf("该建议已处理")
	}
	if !a.ExpiresAt.IsZero() && time.Now().After(a.ExpiresAt) {
		_ = s.db.SetAdviceDecision(uid, id, "expired", "已过期")
		return nil, fmt.Errorf("建议已过期")
	}
	impact := Impact(acct, quotes, model.Decision{Code: a.Code, Name: a.Name, Action: a.Action, Shares: a.Shares, Price: a.Price})
	warnings := []string{}
	cash, _ := impact["cash_after"].(float64)
	if cash < 0 {
		warnings = append(warnings, "成交后现金不足")
	}
	if q, ok := quotes[a.Code]; !ok || q.Price <= 0 {
		warnings = append(warnings, "当前无有效行情")
	}
	s.MarkPreview(id)
	return map[string]any{
		"advice": a, "impact": impact, "warnings": warnings,
		"requires_confirm": true,
		"expires_at":       a.ExpiresAt,
	}, nil
}

// MarkPreview 记录一次成功预览，accept 必须命中该记录，防止绕过预览直接成交。
func (s *Service) MarkPreview(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, t := range s.previewed {
		if now.Sub(t) > 5*time.Minute {
			delete(s.previewed, k)
		}
	}
	s.previewed[id] = now
}

// TakePreview 原子校验并消费预览凭证；并发请求只有一个能通过。
func (s *Service) TakePreview(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.previewed[id]
	if !ok || time.Since(t) > 5*time.Minute {
		return fmt.Errorf("请先预览建议并确认风险")
	}
	delete(s.previewed, id)
	return nil
}

// RequirePreview 校验建议在最近 5 分钟内被预览过。
func (s *Service) RequirePreview(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.previewed[id]
	if !ok || time.Since(t) > 5*time.Minute {
		return fmt.Errorf("请先预览建议并确认风险")
	}
	return nil
}

// ConsumePreview 成交成功后清除预览凭证，避免重复使用。
func (s *Service) ConsumePreview(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.previewed, id)
}

func priority(d model.Decision) int {
	p := 0
	if d.Confidence >= 0.8 {
		p += 2
	} else if d.Confidence >= 0.65 {
		p++
	}
	if d.Action == "sell" {
		p++
	}
	return p
}
