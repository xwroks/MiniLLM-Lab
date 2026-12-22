// Package order 提供统一的订单网关：AI、手工与风控退出共用同一套
// 预检、冻结、撮合、成交与审计链路。
package order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/instrument"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/risk"
	"aiguling/pkg/store"
)

// orderChinaTZ A 股交易日/T+1/挂单到期日期统一按北京时间（与 loop/risk/matching 一致）。
var orderChinaTZ = time.FixedZone("CST", 8*3600)

// chinaDate 返回 t 对应的北京时间日期（YYYY-MM-DD）。
func chinaDate(t time.Time) string { return t.In(orderChinaTZ).Format("2006-01-02") }

// PlaceRequest 是创建订单的统一入参。
type PlaceRequest struct {
	UserID         int64              `json:"-"`
	Actor          string             `json:"-"`
	StrategyID     string             `json:"strategy_id,omitempty"`
	TraceID        string             `json:"trace_id,omitempty"`
	Code           string             `json:"code"`
	Name           string             `json:"name,omitempty"`
	Side           string             `json:"side"`       // buy / sell
	Action         string             `json:"action"`     // open / add / reduce / close
	OrderType      string             `json:"order_type"` // market / limit / stop / take_profit / trailing_stop
	TriggerType    string             `json:"trigger_type,omitempty"`
	TriggerPrice   float64            `json:"trigger_price,omitempty"`
	Shares         int                `json:"shares"`
	LimitPrice     float64            `json:"limit_price,omitempty"` // 限价单委托价；条件单为触发后的限价保护
	Reason         string             `json:"reason,omitempty"`
	RiskJSON       string             `json:"risk_json,omitempty"` // 下单时的择价/风控快照（信号价、止损、目标、买区、实验分组）
	IdempotencyKey string             `json:"idempotency_key,omitempty"`
	Scope          *eligibility.Scope `json:"-"`
	// L1 增强
	TimeInForce string  `json:"time_in_force,omitempty"` // day / gtc
	GTCDays     int     `json:"gtc_days,omitempty"`      // GTC 有效天数，1-30，默认 30
	TrailPct    float64 `json:"trail_pct,omitempty"`     // 移动止损回撤百分比
	OCOGroup    string  `json:"oco_group,omitempty"`     // OCO 组标识
	// BypassBlock 仅管理端强制平仓等治理操作使用：跳过账号冻结封锁检查。
	BypassBlock bool `json:"-"`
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
	TimeInForce     string   `json:"time_in_force,omitempty"`
	ExpireDate      string   `json:"expire_date,omitempty"`
	TrailPct        float64  `json:"trail_pct,omitempty"`
	ProtectionPrice float64  `json:"protection_price,omitempty"`
}

// QuoteProvider 只暴露下单所需的最小行情能力，便于测试与替换数据源。
type QuoteProvider interface {
	GetQuote(code string) (model.Stock, error)
}

// staleChecker 是可选接口：行情网关在全源失败时返回带时间标记的历史快照。
type staleChecker interface {
	StaleMeta() (bool, time.Time)
}

// staleQuote 报告当前行情是否为过期兜底快照。
func (s *Service) staleQuote() (bool, time.Time) {
	if sc, ok := s.gw.(staleChecker); ok {
		return sc.StaleMeta()
	}
	return false, time.Time{}
}

// Service 是订单网关。
type Service struct {
	db      *store.DB
	gw      QuoteProvider
	game    config.GameConfig
	matcher *matching.Engine
	limit   *matching.Engine
	cfgMu   sync.RWMutex

	// 订单写入按用户串行化；锁顺序固定为：账户锁（Loop/Worker 持有）→ 用户订单锁。
	// orderLocks 仅在仍有持有者或等待者时保留条目，空载后自动回收。
	orderLocksMu sync.Mutex
	orderLocks   map[int64]*userOrderLock
	// dbWriteMu 只串行化订单服务对 SQLite 的写入，不覆盖行情获取与校验；
	// SQLite 为单写者，且 deferred 事务在并发写升级时可能立即返回 SQLITE_BUSY，
	// 因此在用户订单锁之内再以短临界区串行化 DB 写入，避免多用户并行撮合丢单。
	// 锁顺序：账户锁 → 用户订单锁 → dbWriteMu。
	dbWriteMu sync.Mutex

	accountFor     func(uid int64) *model.Account
	accountLockFor func(uid int64) *sync.Mutex
	tradingOpen    func() bool

	portfolio  risk.PortfolioLimits
	sectorOf   func(code string) string
	peakOf     func(uid int64) float64
	stopDistOf func(code string) float64
	haltOf     func() string
	blockOf    func(uid int64, code, side string) string

	// fillObserver 挂单 Worker 续撮成交回调（成交落库后调用，W1-04：累计当日自动成交笔数/金额）。
	fillObserver func(model.Order, model.Trade)
}

type userOrderLock struct {
	mu   sync.Mutex
	refs int
}

func (s *Service) lockUserOrder(uid int64) func() {
	s.orderLocksMu.Lock()
	if s.orderLocks == nil {
		s.orderLocks = map[int64]*userOrderLock{}
	}
	lk := s.orderLocks[uid]
	if lk == nil {
		lk = &userOrderLock{}
		s.orderLocks[uid] = lk
	}
	lk.refs++
	s.orderLocksMu.Unlock()

	lk.mu.Lock()
	return func() {
		lk.mu.Unlock()
		s.orderLocksMu.Lock()
		lk.refs--
		if lk.refs == 0 && s.orderLocks[uid] == lk {
			delete(s.orderLocks, uid)
		}
		s.orderLocksMu.Unlock()
	}
}

// withOrderWrite 在订单 DB 写锁内执行一次持久化操作；不得在回调内再调用 withOrderWrite。
func (s *Service) withOrderWrite(fn func() error) error {
	s.dbWriteMu.Lock()
	defer s.dbWriteMu.Unlock()
	return fn()
}

// SetPortfolioLimits 设置组合层风控阈值（6R、行业集中度、流动性、回撤熔断）。
func (s *Service) SetPortfolioLimits(l risk.PortfolioLimits) {
	s.cfgMu.Lock()
	s.portfolio = l
	s.cfgMu.Unlock()
}

// SetSectorProvider 注入行业归类函数。
func (s *Service) SetSectorProvider(fn func(code string) string) {
	s.cfgMu.Lock()
	s.sectorOf = fn
	s.cfgMu.Unlock()
}

// SetEquityPeakProvider 注入权益峰值函数（按用户），用于回撤熔断。
func (s *Service) SetEquityPeakProvider(fn func(uid int64) float64) {
	s.cfgMu.Lock()
	s.peakOf = fn
	s.cfgMu.Unlock()
}

// SetFillObserver 注入挂单 Worker 续撮成交回调：仅在订单已存在、由 Worker 续撮成交并落库后调用（W1-04）。
func (s *Service) SetFillObserver(fn func(model.Order, model.Trade)) {
	s.cfgMu.Lock()
	s.fillObserver = fn
	s.cfgMu.Unlock()
}

// SetConfig 热更新撮合与游戏规则参数，重建滑点/参与率引擎。
func (s *Service) SetConfig(game config.GameConfig, exec config.ExecutionConfig) {
	m := matching.NewWithConfig(matching.Config{SlippageBps: exec.SlippageBps, MaxParticipationPct: exec.MaxParticipationPct})
	l := matching.NewWithConfig(matching.Config{SlippageBps: 0, MaxParticipationPct: exec.MaxParticipationPct})
	s.cfgMu.Lock()
	s.game = game
	s.matcher = m
	s.limit = l
	s.cfgMu.Unlock()
}

// newGate 创建带组合风控的闸门。
func (s *Service) newGate(uid int64) *risk.Gate {
	s.cfgMu.RLock()
	game := s.game
	portfolio := s.portfolio
	sectorOf := s.sectorOf
	peakOf := s.peakOf
	stopDistOf := s.stopDistOf
	haltOf := s.haltOf
	s.cfgMu.RUnlock()

	gate := risk.New(game)
	gate.SetEligibilityScope(nil)
	if portfolio != (risk.PortfolioLimits{}) {
		gate.SetPortfolioLimits(portfolio)
	}
	if sectorOf != nil {
		gate.SetSectorProvider(sectorOf)
	}
	if peakOf != nil {
		peak := peakOf(uid)
		gate.SetEquityPeakProvider(func() float64 { return peak })
	}
	if stopDistOf != nil {
		gate.SetStopDistanceProvider(stopDistOf)
	}
	if haltOf != nil {
		gate.SetHaltProvider(haltOf)
	}
	return gate
}

// SetStopDistanceProvider 注入按代码的止损距离（ATR 口径），使 6R 在险与策略止损统一。
func (s *Service) SetStopDistanceProvider(fn func(code string) float64) {
	s.cfgMu.Lock()
	s.stopDistOf = fn
	s.cfgMu.Unlock()
}

// SetHaltProvider 注入人工熔断开关，禁止一切新开仓。
func (s *Service) SetHaltProvider(fn func() string) {
	s.cfgMu.Lock()
	s.haltOf = fn
	s.cfgMu.Unlock()
}

// New 创建订单服务。accountFor 用于后台 Worker 取得内存账户；
// tradingOpen 用于限制挂单只在交易时段撮合。
func New(db *store.DB, gw QuoteProvider, game config.GameConfig, exec config.ExecutionConfig) *Service {
	return &Service{
		db:         db,
		gw:         gw,
		game:       game,
		matcher:    matching.NewWithConfig(matching.Config{SlippageBps: exec.SlippageBps, MaxParticipationPct: exec.MaxParticipationPct}),
		limit:      matching.NewWithConfig(matching.Config{SlippageBps: 0, MaxParticipationPct: exec.MaxParticipationPct}),
		orderLocks: map[int64]*userOrderLock{},
	}
}

// SetAccountProvider 注入内存账户提供器。
func (s *Service) SetAccountProvider(fn func(uid int64) *model.Account) { s.accountFor = fn }

// SetAccountLocker 注入账户引擎锁提供器，让挂单撮合 Worker 与引擎执行按同一顺序串行化账户。
func (s *Service) SetAccountLocker(fn func(uid int64) *sync.Mutex) { s.accountLockFor = fn }

// SetTradingOpen 注入交易时段判断。
func (s *Service) SetTradingOpen(fn func() bool) { s.tradingOpen = fn }

// SetBlockProvider 注入账号/品种级交易封锁检查（账号冻结、管理员禁买品种/板块）；返回非空原因即拒绝下单。
func (s *Service) SetBlockProvider(fn func(uid int64, code, side string) string) { s.blockOf = fn }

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
	eff := effectiveAccountGroup(acct, pending, 0, req.OCOGroup)
	gate := s.newGate(req.UserID)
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
			RejectReason:  fmt.Sprintf("委托数量超过上限，可执行 %d %s", allowed, instrument.Unit(req.Code)),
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
	commission, transfer, stamp := matching.EstimateFees(req.Code, amount, req.Side)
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
		TimeInForce: req.TimeInForce, TrailPct: req.TrailPct,
		ExpireDate: expireDateOf(req), ProtectionPrice: protectionOf(req),
	}, nil
}

// expireDateOf 返回 GTC 订单的到期日；当日单返回空。
func expireDateOf(req PlaceRequest) string {
	if req.TimeInForce != "gtc" {
		return ""
	}
	days := req.GTCDays
	if days <= 0 || days > 30 {
		days = 30
	}
	return time.Now().In(orderChinaTZ).AddDate(0, 0, days).Format("2006-01-02")
}

// protectionOf 返回条件单的触发限价保护价。
func protectionOf(req PlaceRequest) float64 {
	if isConditional(req.OrderType) && req.LimitPrice > 0 {
		return req.LimitPrice
	}
	return 0
}

// Place 创建订单并尝试立即成交；限价单未触及时保留为挂单。
// 仅获取当前用户的订单锁；生产路径中 Loop.Execute 已持有账户锁，Worker 也先取账户锁再进入，
// 因此调用方若直接改动账户，必须自行持有账户锁，本方法不会重复获取账户锁以免与 Loop.Execute 死锁。
func (s *Service) Place(ctx context.Context, req PlaceRequest) (*model.Order, error) {
	unlock := s.lockUserOrder(req.UserID)
	defer unlock()
	return s.placeLocked(ctx, req)
}

// placeLocked 在已持有该用户订单锁的前提下创建订单。
func (s *Service) placeLocked(ctx context.Context, req PlaceRequest) (*model.Order, error) {
	if s.blockOf != nil && !req.BypassBlock {
		if msg := s.blockOf(req.UserID, req.Code, req.Side); msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
	}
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
	eff := effectiveAccountGroup(acct, pending, 0, req.OCOGroup)
	gate := s.newGate(req.UserID)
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
		// 买入委托在订单层遇到第二道风控收紧时按整手缩量，不再整单报错；
		// 与授权层保持同一口径，避免“已通过授权却因冻结现金/持仓上限差异被丢弃”。
		if req.Side != "buy" || allowed <= 0 {
			return nil, fmt.Errorf("委托数量超过上限，最多可执行 %d %s", allowed, instrument.Unit(req.Code))
		}
		log.Printf("[订单] 用户%d %s 买入委托按订单层风控缩量 %d→%d 股", req.UserID, req.Code, req.Shares, allowed)
		shrinkNote := fmt.Sprintf("订单层风控缩量至%d股", allowed)
		if req.Reason != "" {
			req.Reason += "；" + shrinkNote
		} else {
			req.Reason = shrinkNote
		}
		req.Shares = allowed
	}
	price := quote.Price
	if req.OrderType == "limit" {
		price = req.LimitPrice
	}
	if isConditional(req.OrderType) {
		price = req.TriggerPrice
	}
	initialStatus := "submitted"
	if isConditional(req.OrderType) {
		initialStatus = "trigger_wait"
	}
	order := &model.Order{
		UserID: req.UserID, Actor: req.Actor, StrategyID: req.StrategyID, TraceID: req.TraceID,
		Code: req.Code, Name: quote.Name, Side: req.Side, Action: req.Action, OrderType: req.OrderType, TriggerType: req.TriggerType, TriggerPrice: req.TriggerPrice,
		Shares: req.Shares, LimitPrice: req.LimitPrice, Status: initialStatus,
		Reason: req.Reason, RiskJSON: req.RiskJSON, IdempotencyKey: req.IdempotencyKey,
		TimeInForce: req.TimeInForce, OCOGroup: req.OCOGroup, TrailPct: req.TrailPct,
	}
	if req.TimeInForce == "gtc" {
		order.ExpireDate = time.Now().In(orderChinaTZ).AddDate(0, 0, req.GTCDays).Format("2006-01-02")
	}
	if req.TrailPct > 0 {
		order.ExtremePrice = quote.Price
	}
	if req.Side == "buy" {
		order.FrozenCash = float64(req.Shares)*price + estimateBuyFees(float64(req.Shares)*price)
	} else {
		order.FrozenShares = req.Shares
	}
	// 市价单立即成交；限价单只在当前价已触及委托价时成交；条件单满足触发条件才成交。
	shouldFill := req.OrderType == "market" || (req.OrderType == "limit" && marketable(req.Side, quote.Price, req.LimitPrice))
	if isConditional(req.OrderType) {
		shouldFill = triggered(order, quote.Price)
	}
	if shouldFill && isConditional(req.OrderType) && order.LimitPrice > 0 && !marketable(order.Side, quote.Price, order.LimitPrice) {
		// 触发但保护价未满足：转为限价挂单等待成交。
		shouldFill = false
	}
	if shouldFill {
		triggerDetail := ""
		if isConditional(req.OrderType) {
			triggerDetail = fmt.Sprintf("触发价 %.3f 已满足", req.TriggerPrice)
		}
		return s.placeFill(us, acct, order, quote, initialStatus, triggerDetail)
	}
	var createErr error
	_ = s.withOrderWrite(func() error {
		order, createErr = us.CreateOrder(order)
		return createErr
	})
	if createErr != nil {
		return nil, createErr
	}
	if isConditional(req.OrderType) && triggered(order, quote.Price) && order.LimitPrice > 0 {
		if err := s.withOrderWrite(func() error {
			return us.UpdateOrderStatus(order.ID, "trigger_wait", "submitted", fmt.Sprintf("触发价 %.3f 已满足，转限价 %.3f 挂单", req.TriggerPrice, order.LimitPrice))
		}); err != nil {
			return nil, err
		}
		order.Status = "submitted"
		return us.LoadOrder(order.ID)
	}
	return order, nil
}

// PlaceBracket 创建 OCO 组合单：同一标的、同一数量、同一方向的止损与止盈，任一成交另一自动撤销。
type BracketRequest struct {
	PlaceRequest
	StopPrice       float64 `json:"stop_price"`
	TakeProfitPrice float64 `json:"take_profit_price"`
}

// PlaceBracket 依次创建止损与止盈两条条件单，并绑定同一 OCO 组。
// 整个创建过程持有同一把用户订单锁，内部使用 placeLocked/cancelLocked 避免重入死锁；
// 若直接调用后立即可成交并改动内存账户，调用方需像调用 Place 一样自行持有账户锁。
func (s *Service) PlaceBracket(ctx context.Context, req BracketRequest) (*model.Order, *model.Order, error) {
	if req.StopPrice <= 0 || req.TakeProfitPrice <= 0 {
		return nil, nil, fmt.Errorf("组合单必须同时填写止损价与止盈价")
	}
	// 与 Worker/单腿下单共用同一把用户订单锁，避免两腿创建间隙被挂单撮合穿插；
	// 内部使用 placeLocked/cancelLocked，不能再次调用公开 Place/Cancel（会自锁）。
	unlock := s.lockUserOrder(req.UserID)
	defer unlock()
	group := fmt.Sprintf("oco-%d-%d", req.UserID, time.Now().UnixNano())
	base := req.PlaceRequest
	base.OCOGroup = group
	base.TriggerType = "stop"
	base.OrderType = "stop"
	base.TriggerPrice = req.StopPrice
	base.LimitPrice = 0
	base.IdempotencyKey = ""
	stop, err := s.placeLocked(ctx, base)
	if err != nil {
		return nil, nil, err
	}
	take := base
	take.OrderType = "take_profit"
	take.TriggerType = "take_profit"
	take.TriggerPrice = req.TakeProfitPrice
	take.OCOGroup = group
	// 止盈单与止损单共享同一组标识；止损单若已成交则不再创建止盈单。
	if stop.Status == "filled" || stop.Status == "partial" {
		return stop, nil, nil
	}
	tp, err := s.placeLocked(ctx, take)
	if err != nil {
		// 止盈单创建失败时撤销止损单，避免留下单边敞口。
		_ = s.cancelLocked(req.UserID, stop.ID, "组合单止盈腿创建失败，自动撤销止损腿")
		return nil, nil, err
	}
	return stop, tp, nil
}

// List 返回当前用户订单。
func (s *Service) List(uid int64, limit int) ([]model.Order, error) {
	return s.db.User(uid).ListOrders(limit)
}

// Cancel 撤单。
func (s *Service) Cancel(uid, orderID int64, reason string) error {
	unlock := s.lockUserOrder(uid)
	defer unlock()
	return s.cancelLocked(uid, orderID, reason)
}

func (s *Service) cancelLocked(uid, orderID int64, reason string) error {
	return s.withOrderWrite(func() error {
		return s.db.User(uid).CancelOrder(orderID, reason)
	})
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
		// 收盘后把当日未成交挂单过期，避免第二天按旧价成交；GTC 订单保留到到期日。
		if time.Now().In(orderChinaTZ).Hour() >= 15 {
			now := time.Now()
			all, _ := s.db.PendingOrdersAll()
			for _, o := range all {
				s.expirePendingOrder(o, now, true)
			}
		}
		return
	}
	all, err := s.db.PendingOrdersAll()
	if err != nil {
		return
	}
	if len(all) == 0 {
		return
	}
	// 按用户分组后并行处理：不同用户互不阻塞，同一用户仍按订单 ID 顺序串行执行。
	groups := make(map[int64][]model.Order)
	for _, o := range all {
		groups[o.UserID] = append(groups[o.UserID], o)
	}
	if len(groups) == 1 {
		for i := range all {
			s.processPendingOrder(all[i])
		}
		return
	}
	const pendingOrderWorkers = 8
	sem := make(chan struct{}, pendingOrderWorkers)
	var wg sync.WaitGroup
	for _, orders := range groups {
		orders := orders
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			for i := range orders {
				s.processPendingOrder(orders[i])
			}
		}()
	}
	wg.Wait()
}

// expirePendingOrder 在持有该用户订单锁的前提下把过期挂单置为 expired。
// 过期只更新订单状态与冻结字段，不改账户内存，因此不获取账户锁。
func (s *Service) expirePendingOrder(o model.Order, now time.Time, marketClosed bool) {
	reason := expireReason(o, now, marketClosed)
	if reason == "" {
		return
	}
	unlock := s.lockUserOrder(o.UserID)
	defer unlock()
	us := s.db.User(o.UserID)
	_ = s.withOrderWrite(func() error {
		return us.UpdateOrderStatus(o.ID, o.Status, "expired", reason)
	})
}

// processPendingOrder 处理一笔挂单。先取该用户引擎的账户锁，再取用户订单锁，
// 与 Loop.Execute（账户锁 → 用户订单锁）保持同一加锁顺序，避免挂单 Worker 与引擎并发写同一账户。
func (s *Service) processPendingOrder(o model.Order) {
	uid := o.UserID
	// 账号被冻结交易（或被风控封锁）时，挂单不再继续撮合。
	if s.blockOf != nil {
		if msg := s.blockOf(uid, o.Code, o.Side); msg != "" {
			return
		}
	}
	if s.accountLockFor != nil {
		if lock := s.accountLockFor(uid); lock != nil {
			lock.Lock()
			defer lock.Unlock()
		}
	}
	unlockOrder := s.lockUserOrder(uid)
	defer unlockOrder()

	// 重新读取订单后再决策：等锁期间订单可能已被取消、过期或由另一轮处理成交，
	// 避免基于 tick 开头的陈旧快照重复撮合或重复撤单。
	us := s.db.User(uid)
	fresh, err := us.LoadOrder(o.ID)
	if err != nil || fresh == nil {
		return
	}
	switch fresh.Status {
	case "trigger_wait", "submitted", "partial":
		o = *fresh
	default:
		return
	}
	if reason := expireReason(o, time.Now(), false); reason != "" {
		_ = s.withOrderWrite(func() error { return us.UpdateOrderStatus(o.ID, o.Status, "expired", reason) })
		return
	}
	acct, err := s.account(uid)
	if err != nil {
		return
	}
	quote, err := s.gw.GetQuote(o.Code)
	if err != nil || quote.Price <= 0 {
		return
	}
	if stale, _ := s.staleQuote(); stale {
		// 行情已过期（全部数据源失败，仅有历史兜底快照）：本轮不撮合，避免按旧价成交。
		return
	}
	if o.TrailPct > 0 && o.Status == "trigger_wait" {
		if updateTrail(&o, quote.Price) {
			_ = s.withOrderWrite(func() error { return us.UpdateOrderTrail(o.ID, o.TriggerPrice, o.ExtremePrice) })
		}
	}
	if isConditional(o.OrderType) && o.Status == "trigger_wait" {
		if !triggered(&o, quote.Price) {
			return
		}
		detail := fmt.Sprintf("触发价 %.3f 已满足", o.TriggerPrice)
		if o.LimitPrice > 0 {
			detail = fmt.Sprintf("触发价 %.3f 已满足，转限价 %.3f 挂单", o.TriggerPrice, o.LimitPrice)
		}
		if err := s.withOrderWrite(func() error {
			return us.UpdateOrderStatus(o.ID, "trigger_wait", "submitted", detail)
		}); err != nil {
			return
		}
		o.Status = "submitted"
		if o.LimitPrice > 0 && !marketable(o.Side, quote.Price, o.LimitPrice) {
			// 触发但保护价未满足：保留为限价挂单等待成交。
			return
		}
		if err := s.fill(us, acct, &o, quote); err != nil {
			log.Printf("[订单] 用户%d 订单%d 条件单触发撮合失败: %v", uid, o.ID, err)
		}
		return
	}
	// 市价单没有委托价约束：部分成交后的余单按最新行情续撮剩余数量（限价单/带保护价条件单
	// 仍需当前价触及委托价，保持既有挂单语义）。
	if o.OrderType != "market" && o.LimitPrice > 0 && !marketable(o.Side, quote.Price, o.LimitPrice) {
		return
	}
	if err := s.fill(us, acct, &o, quote); err != nil {
		log.Printf("[订单] 用户%d 订单%d 挂单撮合失败: %v", uid, o.ID, err)
	}
}

// expireReason 返回订单应过期的原因；空串表示保留。
// 当日单只在收盘后过期；GTC 单只在到期日之后过期。
func expireReason(o model.Order, now time.Time, marketClosed bool) string {
	today := chinaDate(now)
	if o.TimeInForce == "gtc" {
		if o.ExpireDate != "" && o.ExpireDate < today {
			return "GTC 到期未成交"
		}
		return ""
	}
	if marketClosed {
		return "收盘未成交"
	}
	return ""
}

// matchedFill 是撮合后的内存结果；数据库持久化由 CommitOrderFill / CreateOrderAndFill 完成。
type matchedFill struct {
	fill  *model.Fill
	trade model.Trade
	lot   *model.PositionLot
}

func snapshotAccount(acct *model.Account) *model.Account {
	if acct == nil {
		return nil
	}
	snap := *acct
	snap.Positions = append([]model.Position(nil), acct.Positions...)
	return &snap
}

func restoreAccount(acct, snap *model.Account) {
	if acct != nil && snap != nil {
		*acct = *snap
	}
}

// matchFill 在内存账户上完成撮合并生成成交、回报与批次，不写数据库。
func (s *Service) matchFill(acct *model.Account, order *model.Order, quote model.Stock) (*matchedFill, error) {
	var r matching.Result
	price := quote.Price
	if order.LimitPrice > 0 {
		if order.Side == "buy" && order.LimitPrice < price {
			price = order.LimitPrice
		}
		if order.Side == "sell" && order.LimitPrice > price {
			price = order.LimitPrice
		}
	}
	q := quote
	q.Price = price
	s.cfgMu.RLock()
	matcher := s.matcher
	limitMatcher := s.limit
	s.cfgMu.RUnlock()
	// 限价单与带触发限价保护的条件单都走无滑点的限价撮合。
	if order.LimitPrice > 0 {
		matcher = limitMatcher
	}
	if order.Side == "buy" {
		r = matcher.Buy(acct, q, order.Shares-order.FilledShares, order.Reason)
	} else {
		r = matcher.Sell(acct, q, order.Shares-order.FilledShares, order.Reason)
	}
	if !r.Success {
		return nil, fmt.Errorf("%s", r.Reason)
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
		today := time.Now().In(orderChinaTZ)
		lot = &model.PositionLot{
			UserID: order.UserID, Code: order.Code, BuyDate: chinaDate(today),
			AvailableDate: nextTradingDay(today).Format("2006-01-02"),
			Shares:        r.Trade.Shares, Remaining: r.Trade.Shares, CostPrice: r.Trade.Price,
			Fees:  r.Trade.Commission + fill.TransferFee + r.Trade.StampTax,
			Actor: order.Actor, StrategyID: order.StrategyID, OrderID: order.ID,
		}
	}
	return &matchedFill{fill: fill, trade: trade, lot: lot}, nil
}

// cancelOCOAfterFill 在一腿成交后撤销同组另一腿；与既有行为保持一致，撤销失败只忽略不阻断主成交。
func (s *Service) cancelOCOAfterFill(us *store.UserStore, order *model.Order) {
	if order == nil || order.OCOGroup == "" {
		return
	}
	_ = s.withOrderWrite(func() error {
		_, err := us.CancelOCOGroup(order.OCOGroup, order.ID, fmt.Sprintf("OCO 组 %s 另一腿已成交，自动撤销", order.OCOGroup))
		return err
	})
}

// fill 用于挂单/Worker 路径：订单已存在，成交与账户变更在一个事务内提交。
func (s *Service) fill(us *store.UserStore, acct *model.Account, order *model.Order, quote model.Stock) error {
	before := snapshotAccount(acct)
	matched, err := s.matchFill(acct, order, quote)
	if err != nil {
		return err
	}
	if err := s.withOrderWrite(func() error {
		return us.CommitOrderFill(acct, order, matched.fill, &matched.trade, matched.lot)
	}); err != nil {
		restoreAccount(acct, before)
		return err
	}
	s.cancelOCOAfterFill(us, order)
	s.cfgMu.RLock()
	obs := s.fillObserver
	s.cfgMu.RUnlock()
	if obs != nil {
		obs(*order, matched.trade)
	}
	return nil
}

// placeFill 用于立即成交的 Place 路径：建单（最终成交状态）、账户、持仓、成交、批次、
// 回报、事件、资金流水与当日账本在同一 SQLite 事务提交；失败时无半成品订单且回滚内存账户。
func (s *Service) placeFill(us *store.UserStore, acct *model.Account, order *model.Order, quote model.Stock, initialStatus, triggerDetail string) (*model.Order, error) {
	before := snapshotAccount(acct)
	matched, err := s.matchFill(acct, order, quote)
	if err != nil {
		restoreAccount(acct, before)
		return nil, err
	}
	if err := s.withOrderWrite(func() error {
		return us.CreateOrderAndFill(order, initialStatus, triggerDetail, acct, matched.fill, &matched.trade, matched.lot)
	}); err != nil {
		restoreAccount(acct, before)
		return nil, err
	}
	s.cancelOCOAfterFill(us, order)
	return us.LoadOrder(order.ID)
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
	case "market", "limit", "stop", "take_profit", "trailing_stop":
	default:
		return req, model.Stock{}, nil, fmt.Errorf("订单类型必须是 market、limit、stop、take_profit 或 trailing_stop")
	}
	if req.OrderType == "stop" || req.OrderType == "take_profit" {
		req.TriggerType = req.OrderType
		if req.TriggerPrice <= 0 {
			return req, model.Stock{}, nil, fmt.Errorf("条件单必须填写有效触发价")
		}
	}
	if req.OrderType == "trailing_stop" {
		req.TriggerType = "stop"
		if req.TrailPct <= 0 || req.TrailPct > 50 {
			return req, model.Stock{}, nil, fmt.Errorf("移动止损回撤比例需在 0 到 50 之间（单位：%%）")
		}
	}
	spec := instrument.Of(req.Code)
	if req.Shares <= 0 {
		return req, model.Stock{}, nil, fmt.Errorf("数量必须大于 0")
	}
	if req.Side == "buy" && req.Shares%spec.Lot != 0 {
		return req, model.Stock{}, nil, fmt.Errorf("买入数量必须为 %d %s的整数倍", spec.Lot, spec.Unit)
	}
	if req.OrderType == "limit" && req.LimitPrice <= 0 {
		return req, model.Stock{}, nil, fmt.Errorf("限价单必须填写有效价格")
	}
	switch strings.ToLower(strings.TrimSpace(req.TimeInForce)) {
	case "", "day":
		req.TimeInForce = "day"
	case "gtc":
		req.TimeInForce = "gtc"
		if req.GTCDays <= 0 || req.GTCDays > 30 {
			req.GTCDays = 30
		}
	default:
		return req, model.Stock{}, nil, fmt.Errorf("有效期必须是 day 或 gtc")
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
	if stale, at := s.staleQuote(); stale {
		// 全部数据源失败、仅有历史兜底快照时拒绝下单，避免按过期价格成交。
		return req, model.Stock{}, nil, fmt.Errorf("行情已过期（最近快照 %s），暂停下单，请稍后重试", at.Format("15:04:05"))
	}
	if req.OrderType == "trailing_stop" {
		// 移动止损：触发价由当前价与回撤比例推出，后续随极值价单向移动。
		req.TriggerPrice = trailingTrigger(req.Side, quote.Price, quote.Price, req.TrailPct)
		if quote.LimitDown > 0 && req.TriggerPrice < quote.LimitDown-0.0001 {
			return req, model.Stock{}, nil, fmt.Errorf("移动止损触发价低于跌停价 %.3f", quote.LimitDown)
		}
		if quote.LimitUp > 0 && req.TriggerPrice > quote.LimitUp+0.0001 {
			return req, model.Stock{}, nil, fmt.Errorf("移动止损触发价高于涨停价 %.3f", quote.LimitUp)
		}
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
	if isConditional(req.OrderType) && req.LimitPrice > 0 {
		// 触发限价保护：触发后按保护价挂限价，保护价必须比触发价更不利（成交才有可能）。
		if req.Side == "sell" && req.LimitPrice > req.TriggerPrice+0.0001 {
			return req, model.Stock{}, nil, fmt.Errorf("卖出保护价 %.3f 不得高于触发价 %.3f", req.LimitPrice, req.TriggerPrice)
		}
		if req.Side == "buy" && req.LimitPrice < req.TriggerPrice-0.0001 {
			return req, model.Stock{}, nil, fmt.Errorf("买入保护价 %.3f 不得低于触发价 %.3f", req.LimitPrice, req.TriggerPrice)
		}
		if quote.LimitUp > 0 && req.LimitPrice > quote.LimitUp+0.001 {
			return req, model.Stock{}, nil, fmt.Errorf("保护价高于涨停价 %.2f", quote.LimitUp)
		}
		if quote.LimitDown > 0 && req.LimitPrice < quote.LimitDown-0.001 {
			return req, model.Stock{}, nil, fmt.Errorf("保护价低于跌停价 %.2f", quote.LimitDown)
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
	// 卖出允许零股一次性清仓（送转等可能产生 130 股这类非整手持仓）；
	// 部分卖出仍须为最小交易单位整数倍，避免留下无法继续卖出的零股尾巴。
	if req.Side == "sell" && req.Shares%spec.Lot != 0 && req.Shares < held {
		return req, model.Stock{}, nil, fmt.Errorf("零股卖出须一次性清仓：卖出数量需为 %d %s的整数倍，或等于全部持仓 %d %s",
			spec.Lot, spec.Unit, held, spec.Unit)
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
	return effectiveAccountGroup(acct, pending, skipOrderID, "")
}

// effectiveAccountGroup 计算扣减挂单冻结后的可用账户；同一 OCO 组的挂单互斥，不重复冻结。
func effectiveAccountGroup(acct *model.Account, pending []model.Order, skipOrderID int64, skipGroup string) *model.Account {
	if acct == nil {
		return &model.Account{Positions: []model.Position{}}
	}
	cp := *acct
	cp.Positions = append([]model.Position(nil), acct.Positions...)
	for _, o := range pending {
		if o.ID == skipOrderID || o.Status == "filled" || o.Status == "canceled" || o.Status == "rejected" || o.Status == "expired" {
			continue
		}
		if skipGroup != "" && o.OCOGroup == skipGroup {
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
		if p.TodayBuyDate == chinaDate(time.Now()) {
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
	return orderType == "stop" || orderType == "take_profit" || orderType == "trailing_stop"
}

// trailingTrigger 计算移动止损触发价：卖出按极值价回撤，买入按极值价上浮。
func trailingTrigger(side string, extreme, price, pct float64) float64 {
	if extreme <= 0 || pct <= 0 {
		return 0
	}
	if side == "sell" {
		return round2(extreme * (1 - pct/100))
	}
	return round2(extreme * (1 + pct/100))
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// updateTrail 推进移动止损的极值价与触发价；只向有利方向移动。
func updateTrail(o *model.Order, price float64) bool {
	if o == nil || o.TrailPct <= 0 || price <= 0 {
		return false
	}
	extreme := o.ExtremePrice
	if extreme <= 0 {
		extreme = price
	}
	if o.Side == "sell" {
		if price > extreme {
			extreme = price
		}
	} else if price < extreme {
		extreme = price
	}
	trigger := trailingTrigger(o.Side, extreme, price, o.TrailPct)
	if trigger <= 0 {
		return false
	}
	if extreme == o.ExtremePrice && trigger == o.TriggerPrice {
		return false
	}
	o.ExtremePrice = extreme
	o.TriggerPrice = trigger
	return true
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
