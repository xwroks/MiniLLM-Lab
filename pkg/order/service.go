// Package order 提供统一的订单网关：AI、手工与风控退出共用同一套
// 预检、冻结、撮合、成交与审计链路。
package order

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/store"
)

// PlaceRequest 是创建订单的统一入参。
type PlaceRequest struct {
	UserID         int64              `json:"-"`
	Actor          string             `json:"-"`
	StrategyID     string             `json:"strategy_id,omitempty"`
	Code           string             `json:"code"`
	Name           string             `json:"name,omitempty"`
	Side           string             `json:"side"`       // buy / sell
	Action         string             `json:"action"`     // open / add / reduce / close
	OrderType      string             `json:"order_type"` // market / limit / stop / take_profit
	TriggerType    string             `json:"trigger_type,omitempty"`
	TriggerPrice   float64            `json:"trigger_price,omitempty"`
	Shares         int                `json:"shares"`
	LimitPrice     float64            `json:"limit_price,omitempty"`
	Reason         string             `json:"reason,omitempty"`
	IdempotencyKey string             `json:"idempotency_key,omitempty"`
	Scope          *eligibility.Scope `json:"-"`
}

// Preview 是下单前预览。
type Preview struct {
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Side            string   `json:"side"`
	Action          string   `json:"action"`
	OrderType       string   `json:"order_type"`
	TriggerType     string   `json:"trigger_type,omitempty"`
	TriggerPrice    float64  `json:"trigger_price,omitempty"`
	Price           float64  `json:"price"`
	LimitPrice      float64  `json:"limit_price,omitempty"`
	Shares          int      `json:"shares"`
	AvailableCash   float64  `json:"available_cash"`
	AvailableShares int      `json:"available_shares"`
	MaxBuyShares    int      `json:"max_buy_shares"`
	MaxSellShares   int      `json:"max_sell_shares"`
	EstAmount       float64  `json:"est_amount"`
	EstCommission   float64  `json:"est_commission"`
	EstStampTax     float64  `json:"est_stamp_tax"`
	EstTransferFee  float64  `json:"est_transfer_fee"`
	EstTotal        float64  `json:"est_total"`
	Warnings        []string `json:"warnings,omitempty"`
	RejectReason    string   `json:"reject_reason,omitempty"`
}

// QuoteProvider 只暴露下单所需的最小行情能力，便于测试与替换数据源。
type QuoteProvider interface {
	GetQuote(code string) (model.Stock, error)
}

// Service 是订单网关。
type Service struct {
	db      *store.DB
	gw      QuoteProvider
	game    config.GameConfig
	matcher *matching.Engine
	limit   *matching.Engine
	mu      sync.Mutex

	accountFor  func(uid int64) *model.Account
	tradingOpen func() bool
}

// New 创建订单服务。accountFor 用于后台 Worker 取得内存账户；
// tradingOpen 用于限制挂单只在交易时段撮合。
func New(db *store.DB, gw QuoteProvider, game config.GameConfig, exec config.ExecutionConfig) *Service {
	return &Service{
		db:      db,
		gw:      gw,
		game:    game,
		matcher: matching.NewWithConfig(matching.Config{SlippageBps: exec.SlippageBps, MaxParticipationPct: exec.MaxParticipationPct}),
		limit:   matching.NewWithConfig(matching.Config{SlippageBps: 0, MaxParticipationPct: exec.MaxParticipationPct}),
	}
}

// SetAccountProvider 注入内存账户提供器。
func (s *Service) SetAccountProvider(fn func(uid int64) *model.Account) { s.accountFor = fn }

// SetTradingOpen 注入交易时段判断。
func (s *Service) SetTradingOpen(fn func() bool) { s.tradingOpen = fn }

func (s *Service) isOpen() bool {
	if s.tradingOpen == nil {
		return true
	}
	return s.tradingOpen()
}

func (s *Service) account(uid int64) (*model.Account, error) {
	if s.accountFor != nil {
		if acct := s.accountFor(uid); acct != nil {
			return acct, nil
		}
	}
	return s.db.User(uid).LoadAccount()
}

// Preview 校验并返回下单预览，不写库。
func (s *Service) Preview(ctx context.Context, req PlaceRequest) (*Preview, error) {
	req, quote, acct, err := s.validate(ctx, req)
	if err != nil {
		return nil, err
	}
	pending, _ := s.db.User(req.UserID).PendingOrders()
	eff := effectiveAccount(acct, pending, 0)
	gate := risk.New(s.game)
	gate.SetEligibilityScope(req.Scope)
	gateQuote := quote
	if req.Side == "buy" && isConditional(req.OrderType) {
		gateQuote.Price = req.TriggerPrice
	}
	dec := model.Decision{Code: req.Code, Name: quote.Name, Action: gateAction(req.Side), Shares: req.Shares, Price: gateQuote.Price, Reason: req.Reason}
	allowed, reason := gate.Check(eff, map[string]model.Stock{req.Code: gateQuote}, dec, nil)
	if reason != "" {
		return &Preview{Code: req.Code, Name: quote.Name, Side: req.Side, Action: req.Action, OrderType: req.OrderType,
			TriggerType: req.TriggerType, TriggerPrice: req.TriggerPrice, RejectReason: reason,
			AvailableCash: eff.Cash, AvailableShares: availableShares(eff, req.Code), Price: quote.Price}, nil
	}
	if req.Shares > allowed {
		return &Preview{Code: req.Code, Name: quote.Name, Side: req.Side, Action: req.Action, OrderType: req.OrderType,
			TriggerType: req.TriggerType, TriggerPrice: req.TriggerPrice,
			RejectReason:  fmt.Sprintf("委托数量超过上限，可执行 %d 股", allowed),
			AvailableCash: eff.Cash, AvailableShares: availableShares(eff, req.Code), Price: quote.Price}, nil
	}
	// 买入上限按资金/权重；卖出上限按可用持仓。
	maxBuy, maxSell := 0, 0
	if req.Side == "buy" {
		allowedMax, _ := gate.Check(eff, map[string]model.Stock{req.Code: gateQuote}, model.Decision{Code: req.Code, Name: quote.Name, Action: "buy", Shares: 1_000_000, Price: gateQuote.Price}, nil)
		maxBuy = allowedMax
	} else {
		maxSell = availableShares(eff, req.Code)
		if maxSell > 0 {
			if q, r := gate.Check(eff, map[string]model.Stock{req.Code: quote}, model.Decision{Code: req.Code, Name: quote.Name, Action: "sell", Shares: maxSell, Reason: "手工清仓"}, nil); r == "" {
				maxSell = q
			}
		}
	}
	price := quote.Price
	if req.OrderType == "limit" {
		price = req.LimitPrice
	}
	if isConditional(req.OrderType) {
		price = req.TriggerPrice
	}
	amount := float64(req.Shares) * price
	commission := matching.MinCommission
	if amount*matching.CommissionRate > commission {
		commission = amount * matching.CommissionRate
	}
	transfer := amount * matching.TransferFeeRate
	stamp := 0.0
	if req.Side == "sell" {
		stamp = amount * matching.StampTaxRate
	}
	total := amount + commission + transfer
	if req.Side == "sell" {
		total = amount - commission - transfer - stamp
	}
	return &Preview{
		Code: req.Code, Name: quote.Name, Side: req.Side, Action: req.Action, OrderType: req.OrderType,
		TriggerType: req.TriggerType, TriggerPrice: req.TriggerPrice,
		Price: quote.Price, LimitPrice: req.LimitPrice, Shares: req.Shares,
		AvailableCash: eff.Cash, AvailableShares: availableShares(eff, req.Code),
		MaxBuyShares: maxBuy, MaxSellShares: maxSell,
		EstAmount: amount, EstCommission: commission, EstStampTax: stamp, EstTransferFee: transfer, EstTotal: total,
	}, nil
}

// Place 创建订单并尝试立即成交；限价单未触及时保留为挂单。
func (s *Service) Place(ctx context.Context, req PlaceRequest) (*model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	req, quote, acct, err := s.validate(ctx, req)
	if err != nil {
		return nil, err
	}
	us := s.db.User(req.UserID)
	if req.IdempotencyKey != "" {
		if old, err := us.FindOrderByIdempotency(req.IdempotencyKey); err == nil && old != nil {
			return old, nil
		}
	}
	pending, _ := us.PendingOrders()
	eff := effectiveAccount(acct, pending, 0)
	gate := risk.New(s.game)
	gate.SetEligibilityScope(req.Scope)
	gateQuote := quote
	if req.Side == "buy" && isConditional(req.OrderType) {
		gateQuote.Price = req.TriggerPrice
	}
	dec := model.Decision{Code: req.Code, Name: quote.Name, Action: gateAction(req.Side), Shares: req.Shares, Price: gateQuote.Price, Reason: req.Reason}
	allowed, reason := gate.Check(eff, map[string]model.Stock{req.Code: gateQuote}, dec, nil)
	if reason != "" {
		return nil, fmt.Errorf("%s", reason)
	}
	if req.Shares > allowed {
		return nil, fmt.Errorf("委托数量超过上限，最多可执行 %d 股", allowed)
	}
	price := quote.Price
	if req.OrderType == "limit" {
		price = req.LimitPrice
	}
	if isConditional(req.OrderType) {
		price = req.TriggerPrice
	}
	status := "submitted"
	if isConditional(req.OrderType) {
		status = "trigger_wait"
	}
	order := &model.Order{
		UserID: req.UserID, Actor: req.Actor, StrategyID: req.StrategyID,
		Code: req.Code, Name: quote.Name, Side: req.Side, Action: req.Action, OrderType: req.OrderType,
		TriggerType: req.TriggerType, TriggerPrice: req.TriggerPrice,
		Shares: req.Shares, LimitPrice: req.LimitPrice, Status: status,
		Reason: req.Reason, IdempotencyKey: req.IdempotencyKey,
	}
	if req.Side == "buy" {
		order.FrozenCash = float64(req.Shares)*price + estimateBuyFees(float64(req.Shares)*price)
	} else {
		order.FrozenShares = req.Shares
	}
	order, err = us.CreateOrder(order)
	if err != nil {
		return nil, err
	}
	// 市价单立即成交；限价单只在当前价已触及委托价时成交；条件单满足触发条件才成交。
	shouldFill := req.OrderType == "market" || (req.OrderType == "limit" && marketable(req.Side, quote.Price, req.LimitPrice))
	if isConditional(req.OrderType) {
		shouldFill = triggered(order, quote.Price)
	}
	if shouldFill {
		if isConditional(req.OrderType) {
			if err := us.UpdateOrderStatus(order.ID, "trigger_wait", "submitted", fmt.Sprintf("触发价 %.3f 已满足", req.TriggerPrice)); err != nil {
				return nil, err
			}
			order.Status = "submitted"
		}
		if err := s.fill(us, acct, order, quote); err != nil {
			_ = us.UpdateOrderStatus(order.ID, order.Status, "rejected", err.Error())
			return nil, err
		}
		return us.LoadOrder(order.ID)
	}
	return order, nil
}

// List 返回当前用户订单。
func (s *Service) List(uid int64, limit int) ([]model.Order, error) {
	return s.db.User(uid).ListOrders(limit)
}

// Cancel 撤单。
func (s *Service) Cancel(uid, orderID int64, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.db.User(uid).CancelOrder(orderID, reason)
}

// RunWorker 每 2 秒撮合一次挂单；15:00 后未成交自动过期。
func (s *Service) RunWorker(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.tick()
		}
	}
}

func (s *Service) tick() {
	if !s.isOpen() {
		// 收盘后把当日未成交挂单过期，避免第二天按旧价成交。
		if time.Now().Hour() >= 15 {
			all, _ := s.db.PendingOrdersAll()
			for _, o := range all {
				_ = s.db.User(o.UserID).UpdateOrderStatus(o.ID, o.Status, "expired", "收盘未成交")
			}
		}
		return
	}
	all, err := s.db.PendingOrdersAll()
	if err != nil {
		return
	}
	for _, o := range all {
		s.mu.Lock()
		acct, err := s.account(o.UserID)
		if err != nil {
			s.mu.Unlock()
			continue
		}
		quote, err := s.gw.GetQuote(o.Code)
		if err != nil || quote.Price <= 0 {
			s.mu.Unlock()
			continue
		}
		if isConditional(o.OrderType) {
			if !triggered(&o, quote.Price) {
				s.mu.Unlock()
				continue
			}
			if err := s.db.User(o.UserID).UpdateOrderStatus(o.ID, "trigger_wait", "submitted", fmt.Sprintf("触发价 %.3f 已满足", o.TriggerPrice)); err != nil {
				s.mu.Unlock()
				continue
			}
			o.Status = "submitted"
			_ = s.fill(s.db.User(o.UserID), acct, &o, quote)
			s.mu.Unlock()
			continue
		}
		if !marketable(o.Side, quote.Price, o.LimitPrice) {
			s.mu.Unlock()
			continue
		}
		_ = s.fill(s.db.User(o.UserID), acct, &o, quote)
		s.mu.Unlock()
	}
}

func (s *Service) fill(us *store.UserStore, acct *model.Account, order *model.Order, quote model.Stock) error {
	var r matching.Result
	price := quote.Price
	if order.OrderType == "limit" && order.LimitPrice > 0 {
		if order.Side == "buy" && order.LimitPrice < price {
			price = order.LimitPrice
		}
		if order.Side == "sell" && order.LimitPrice > price {
			price = order.LimitPrice
		}
	}
	q := quote
	q.Price = price
	matcher := s.matcher
	if order.OrderType == "limit" {
		matcher = s.limit
	}
	if order.Side == "buy" {
		r = matcher.Buy(acct, q, order.Shares-order.FilledShares, order.Reason)
	} else {
		r = matcher.Sell(acct, q, order.Shares-order.FilledShares, order.Reason)
	}
	if !r.Success {
		return fmt.Errorf("%s", r.Reason)
	}
	prevFilled := order.FilledShares
	order.FilledShares += r.Trade.Shares
	if order.FilledShares > 0 {
		order.AvgFillPrice = (order.AvgFillPrice*float64(prevFilled) + r.Trade.Price*float64(r.Trade.Shares)) / float64(order.FilledShares)
	}
	if order.FilledShares >= order.Shares {
		order.Status = "filled"
		order.FrozenCash = 0
		order.FrozenShares = 0
	} else {
		order.Status = "partial"
		if order.Side == "buy" {
			order.FrozenCash = float64(order.Shares-order.FilledShares) * price
		} else {
			order.FrozenShares = order.Shares - order.FilledShares
		}
	}
	fill := &model.Fill{
		OrderID: order.ID, Shares: r.Trade.Shares, Price: r.Trade.Price,
		Commission: r.Trade.Commission, StampTax: r.Trade.StampTax,
		TransferFee: r.Trade.Amount * matching.TransferFeeRate,
		Slippage:    r.Trade.Price - quote.Price,
	}
	if b, err := json.Marshal(quote); err == nil {
		fill.QuoteJSON = string(b)
	}
	trade := r.Trade
	trade.TransferFee = fill.TransferFee
	trade.Actor = order.Actor
	trade.StrategyID = order.StrategyID
	trade.Source = order.Actor
	var lot *model.PositionLot
	if order.Side == "buy" {
		today := time.Now()
		lot = &model.PositionLot{
			UserID: order.UserID, Code: order.Code, BuyDate: today.Format("2006-01-02"),
			AvailableDate: nextTradingDay(today).Format("2006-01-02"),
			Shares:        r.Trade.Shares, Remaining: r.Trade.Shares, CostPrice: r.Trade.Price,
			Fees:  r.Trade.Commission + fill.TransferFee + r.Trade.StampTax,
			Actor: order.Actor, StrategyID: order.StrategyID, OrderID: order.ID,
		}
	}
	return us.CommitOrderFill(acct, order, fill, &trade, lot)
}

func (s *Service) validate(ctx context.Context, req PlaceRequest) (PlaceRequest, model.Stock, *model.Account, error) {
	req.Code = normalizeCode(req.Code)
	if req.Side != "buy" && req.Side != "sell" {
		return req, model.Stock{}, nil, fmt.Errorf("方向必须是 buy 或 sell")
	}
	if req.Action == "" {
		if req.Side == "buy" {
			req.Action = "open"
		} else {
			req.Action = "reduce"
		}
	}
	if req.OrderType == "" {
		req.OrderType = "market"
	}
	switch req.OrderType {
	case "market", "limit", "stop", "take_profit":
	default:
		return req, model.Stock{}, nil, fmt.Errorf("订单类型必须是 market、limit、stop 或 take_profit")
	}
	if req.OrderType == "stop" || req.OrderType == "take_profit" {
		req.TriggerType = req.OrderType
		if req.TriggerPrice <= 0 {
			return req, model.Stock{}, nil, fmt.Errorf("条件单必须填写有效触发价")
		}
	}
	if req.Shares <= 0 || req.Shares%matching.BoardLot != 0 {
		return req, model.Stock{}, nil, fmt.Errorf("数量必须为 %d 股的整数倍", matching.BoardLot)
	}
	if req.OrderType == "limit" && req.LimitPrice <= 0 {
		return req, model.Stock{}, nil, fmt.Errorf("限价单必须填写有效价格")
	}
	if eligibility.BoardOfCode(req.Code) == eligibility.BoardUnknown {
		return req, model.Stock{}, nil, fmt.Errorf("暂不支持该代码或品种")
	}
	if req.Actor == "" {
		req.Actor = "human"
	}
	quote, err := s.gw.GetQuote(req.Code)
	if err != nil || quote.Price <= 0 {
		return req, model.Stock{}, nil, fmt.Errorf("无法获取有效行情")
	}
	if isConditional(req.OrderType) {
		if quote.LimitUp > 0 && req.TriggerPrice > quote.LimitUp+0.0001 {
			return req, model.Stock{}, nil, fmt.Errorf("触发价高于涨停价 %.3f", quote.LimitUp)
		}
		if quote.LimitDown > 0 && req.TriggerPrice < quote.LimitDown-0.0001 {
			return req, model.Stock{}, nil, fmt.Errorf("触发价低于跌停价 %.3f", quote.LimitDown)
		}
		if req.TriggerPrice == quote.Price {
			return req, model.Stock{}, nil, fmt.Errorf("触发价不能等于当前价，请设置明确的止损/止盈价")
		}
		if req.OrderType == "stop" && req.Side == "sell" && req.TriggerPrice > quote.Price {
			return req, model.Stock{}, nil, fmt.Errorf("卖出止损触发价应低于当前价 %.3f", quote.Price)
		}
		if req.OrderType == "stop" && req.Side == "buy" && req.TriggerPrice < quote.Price {
			return req, model.Stock{}, nil, fmt.Errorf("买入止损触发价应高于当前价 %.3f", quote.Price)
		}
		if req.OrderType == "take_profit" && req.Side == "sell" && req.TriggerPrice < quote.Price {
			return req, model.Stock{}, nil, fmt.Errorf("卖出止盈触发价应高于当前价 %.3f", quote.Price)
		}
		if req.OrderType == "take_profit" && req.Side == "buy" && req.TriggerPrice > quote.Price {
			return req, model.Stock{}, nil, fmt.Errorf("买入止盈触发价应低于当前价 %.3f", quote.Price)
		}
	}
	if req.Name == "" {
		req.Name = quote.Name
	}
	if req.OrderType == "limit" {
		if quote.LimitUp > 0 && req.Side == "buy" && req.LimitPrice > quote.LimitUp+0.001 {
			return req, model.Stock{}, nil, fmt.Errorf("买入限价不能高于涨停价 %.2f", quote.LimitUp)
		}
		if quote.LimitDown > 0 && req.Side == "sell" && req.LimitPrice < quote.LimitDown-0.001 {
			return req, model.Stock{}, nil, fmt.Errorf("卖出限价不能低于跌停价 %.2f", quote.LimitDown)
		}
	}
	acct, err := s.account(req.UserID)
	if err != nil {
		return req, model.Stock{}, nil, err
	}
	held := 0
	for _, p := range acct.Positions {
		if p.Code == req.Code {
			held = p.Shares
			break
		}
	}
	if req.Side == "buy" {
		if held > 0 {
			req.Action = "add"
		} else {
			req.Action = "open"
		}
		if req.Reason == "" {
			if req.Action == "add" {
				req.Reason = "手工加仓"
			} else {
				req.Reason = "手工建仓"
			}
		}
	} else {
		if req.Action == "close" || req.Shares >= held {
			req.Action = "close"
		} else {
			req.Action = "reduce"
		}
		if req.Reason == "" {
			if req.Action == "close" {
				req.Reason = "手工清仓"
			} else {
				req.Reason = "手工减仓"
			}
		}
	}
	return req, quote, acct, nil
}

func gateAction(side string) string {
	if side == "sell" {
		return "sell"
	}
	return "buy"
}

func effectiveAccount(acct *model.Account, pending []model.Order, skipOrderID int64) *model.Account {
	if acct == nil {
		return &model.Account{Positions: []model.Position{}}
	}
	cp := *acct
	cp.Positions = append([]model.Position(nil), acct.Positions...)
	for _, o := range pending {
		if o.ID == skipOrderID || o.Status == "filled" || o.Status == "canceled" || o.Status == "rejected" || o.Status == "expired" {
			continue
		}
		if o.Side == "buy" {
			cp.Cash -= o.FrozenCash
		} else {
			for i := range cp.Positions {
				if cp.Positions[i].Code == o.Code {
					cp.Positions[i].Shares -= o.FrozenShares
					if cp.Positions[i].Shares < 0 {
						cp.Positions[i].Shares = 0
					}
				}
			}
		}
	}
	return &cp
}

func availableShares(acct *model.Account, code string) int {
	if acct == nil {
		return 0
	}
	for _, p := range acct.Positions {
		if p.Code != code {
			continue
		}
		locked := 0
		if p.TodayBuyDate == time.Now().Format("2006-01-02") {
			locked = p.TodayBuyShares
		}
		n := p.Shares - locked
		if n < 0 {
			return 0
		}
		return n
	}
	return 0
}

func isConditional(orderType string) bool {
	return orderType == "stop" || orderType == "take_profit"
}

// triggered 判断条件单是否达到触发价。
// 止损：卖出跌破触发价、买入突破触发价；止盈：卖出突破触发价、买入跌破触发价。
func triggered(o *model.Order, price float64) bool {
	if o == nil || o.TriggerPrice <= 0 {
		return false
	}
	if o.TriggerType == "stop" {
		if o.Side == "sell" {
			return price <= o.TriggerPrice
		}
		return price >= o.TriggerPrice
	}
	if o.TriggerType == "take_profit" {
		if o.Side == "sell" {
			return price >= o.TriggerPrice
		}
		return price <= o.TriggerPrice
	}
	return false
}

func marketable(side string, price, limit float64) bool {
	if limit <= 0 {
		return false
	}
	if side == "buy" {
		return price <= limit+0.0001
	}
	return price >= limit-0.0001
}

func estimateBuyFees(amount float64) float64 {
	commission := matching.MinCommission
	if amount*matching.CommissionRate > commission {
		commission = amount * matching.CommissionRate
	}
	return commission + amount*matching.TransferFeeRate
}

func nextTradingDay(t time.Time) time.Time {
	n := t.AddDate(0, 0, 1)
	for n.Weekday() == time.Saturday || n.Weekday() == time.Sunday {
		n = n.AddDate(0, 0, 1)
	}
	return n
}

func normalizeCode(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if len(s) == 6 {
		switch s[0] {
		case '6':
			return "sh" + s
		case '0', '3':
			return "sz" + s
		case '4', '8', '9':
			return "bj" + s
		}
	}
	return s
}
