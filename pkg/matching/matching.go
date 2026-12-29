package matching

import (
	"fmt"
	"math"
	"strings"
	"time"

	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
)

const (
	CommissionRate  = 0.00025 // 佣金万2.5（股票 / ETF / LOF）
	MinCommission   = 5.0     // 最低佣金5元
	StampTaxRate    = 0.0005  // 印花税万5（仅股票卖出，2023-08-28 起）
	TransferFeeRate = 0.00001 // 过户费十万分之一（仅股票，沪深双边）
	BoardLot        = 100     // 股票/ETF/LOF 整手单位（兼容旧调用，品种手数请用 instrument.Lot）
	CBRate          = 0.0001  // 可转债佣金万1
	CBMinCommission = 1.0     // 可转债最低佣金1元
)

// LotOf 返回代码对应的最小交易单位。
func LotOf(code string) int { return instrument.Lot(code) }

// feesFor 按品种计算买入费用（佣金 + 过户费）。
func feesFor(code string, amount float64) (commission, transfer float64) {
	sp := instrument.Of(code)
	if sp.Kind == instrument.KindCB {
		c := amount * CBRate
		if c < CBMinCommission {
			c = CBMinCommission
		}
		return c, 0
	}
	c := amount * CommissionRate
	if c < MinCommission {
		c = MinCommission
	}
	if sp.TransferFee {
		return c, amount * TransferFeeRate
	}
	return c, 0
}

// EstimateFees 按品种与方向估算费用，供订单预览与前端提示复用。
// 返回 (佣金, 过户费, 印花税)。
func EstimateFees(code string, amount float64, side string) (commission, transfer, stamp float64) {
	if amount <= 0 {
		return 0, 0, 0
	}
	commission, transfer = feesFor(code, amount)
	if strings.EqualFold(side, "sell") {
		stamp = sellTax(code, amount)
	}
	return commission, transfer, stamp
}

// sellTax 返回卖出印花税（仅股票）。
func sellTax(code string, amount float64) float64 {
	if instrument.Of(code).StampTax {
		return amount * StampTaxRate
	}
	return 0
}

// Config 撮合参数。默认值偏保守：5bp 滑点、单笔不超过当日成交量的 1%。
type Config struct {
	SlippageBps         float64 `json:"slippage_bps"`
	MaxParticipationPct float64 `json:"max_participation_pct"`
}

// DefaultConfig 返回实盘模拟用的默认撮合参数。
func DefaultConfig() Config {
	return Config{SlippageBps: 5, MaxParticipationPct: 0.01}
}

// Result 撮合结果
type Result struct {
	Trade     model.Trade
	Success   bool
	Reason    string
	Requested int
	Partial   bool
}

// Engine 虚拟撮合引擎
type Engine struct {
	cfg Config
	now func() time.Time
}

// New 创建零滑点撮合引擎，保持旧调用方与历史单测的成交价语义。
func New() *Engine { return NewWithConfig(Config{}) }

// NewWithConfig 创建带滑点与成交量约束的撮合引擎。
func NewWithConfig(cfg Config) *Engine {
	return &Engine{cfg: cfg.normalized(), now: time.Now}
}

func (c Config) normalized() Config {
	if c.SlippageBps < 0 {
		c.SlippageBps = 0
	}
	if c.SlippageBps > 100 {
		c.SlippageBps = 100
	}
	if c.MaxParticipationPct < 0 {
		c.MaxParticipationPct = 0
	}
	if c.MaxParticipationPct > 0.2 {
		c.MaxParticipationPct = 0.2
	}
	return c
}

// SetClock 注入交易日时钟，供历史回测复现 T+1；传 nil 恢复系统时间。
func (e *Engine) SetClock(fn func() time.Time) {
	if fn == nil {
		e.now = time.Now
		return
	}
	e.now = fn
}

// chinaTZ A 股交易日/T+1 日期统一按北京时间；服务器时区不同不改变“当日”边界。
var chinaTZ = time.FixedZone("CST", 8*3600)

// today 返回当前 T+1 交易日日期：使用注入时钟（回测可控）后换算到北京时间。
func (e *Engine) today() string { return e.now().In(chinaTZ).Format("2006-01-02") }

// Buy 买入撮合
func (e *Engine) Buy(acct *model.Account, stock model.Stock, shares int, reason string) Result {
	sp := instrument.Of(stock.Code)
	lot := sp.Lot
	if lot <= 0 {
		lot = BoardLot
	}
	if shares <= 0 || shares%lot != 0 {
		return Result{Success: false, Reason: fmt.Sprintf("买入数量必须为%d%s的整数倍", lot, sp.Unit), Requested: shares}
	}
	// 涨停/无报价拒单
	if stock.Price <= 0 {
		return Result{Success: false, Reason: "当前无有效报价", Requested: shares}
	}
	if stock.LimitUp > 0 && stock.Price >= stock.LimitUp-sp.Tick/2 {
		return Result{Success: false, Reason: "涨停板无法买入", Requested: shares}
	}
	fill := e.buyFillPrice(stock)
	if fill <= 0 {
		return Result{Success: false, Reason: "买入价格无效", Requested: shares}
	}
	requested := shares
	shares = e.fillable(stock, shares, lot)
	if shares <= 0 {
		return Result{Success: false, Reason: "当日成交量不足，无法成交", Requested: shares}
	}
	// 现金不足时按实际费用逐手缩减，而不是直接拒单。
	for shares > 0 && e.buyCost(stock.Code, shares, fill) > acct.Cash+0.001 {
		shares -= lot
	}
	if shares <= 0 {
		return Result{Success: false, Reason: "现金不足", Requested: shares}
	}
	amount := float64(shares) * fill
	commission, transferFee := feesFor(stock.Code, amount)
	totalCost := amount + commission + transferFee

	// 扣现金
	acct.Cash -= totalCost

	// 更新持仓
	today := e.today()
	found := false
	for i := range acct.Positions {
		if acct.Positions[i].Code == stock.Code {
			p := &acct.Positions[i]
			totalShares := p.Shares + shares
			p.AvgCost = (float64(p.Shares)*p.AvgCost + float64(shares)*fill) / float64(totalShares)
			p.Shares = totalShares
			p.CurrentPrice = fill
			p.MarketValue = float64(p.Shares) * fill
			// 加仓视为新风险周期：允许再次分批止盈/止损。
			p.PartialTPDone = false
			p.TakeStage = 0
			p.StopLossTriggered = false
			if p.HighSinceBuy < fill {
				p.HighSinceBuy = fill
			}
			if p.BuyDate == "" {
				p.BuyDate = today
			}
			if p.Line == "" {
				p.Line = positionLineFromReason(reason)
			}
			// 记录当日新增股数，供 T+1 精确限制；加仓不改变原始建仓日。
			if p.TodayBuyDate != today {
				p.TodayBuyDate = today
				p.TodayBuyShares = 0
			}
			p.TodayBuyShares += shares
			found = true
			break
		}
	}
	if !found {
		acct.Positions = append(acct.Positions, model.Position{
			Code: stock.Code, Name: stock.Name, Shares: shares,
			AvgCost: fill, CurrentPrice: fill,
			MarketValue: float64(shares) * fill,
			BuyDate:     today, TodayBuyDate: today, TodayBuyShares: shares,
			HighSinceBuy: fill,
			Line:         positionLineFromReason(reason),
		})
	}
	acct.TotalCost += amount + transferFee
	acct.UpdatedAt = e.now()

	return Result{
		Success: true, Requested: requested, Partial: requested > shares,
		Reason: partialReason(reason, shares, requested),
		Trade: model.Trade{
			Code: stock.Code, Name: stock.Name, Side: "buy",
			Shares: shares, Price: fill, Amount: amount,
			Commission: commission + transferFee, Reason: partialReason(reason, shares, requested), Time: e.now(),
		},
	}
}

// positionLineFromReason 从委托原因识别策略线，供持仓持久化与后续核心/卫星隔离判断。
func positionLineFromReason(reason string) string {
	r := strings.ToLower(reason)
	if strings.Contains(r, "卫星") || strings.Contains(r, "satellite") || strings.Contains(r, "ai自主提案") {
		return "satellite"
	}
	if strings.Contains(r, "核心") || strings.Contains(r, "core") {
		return "core"
	}
	return ""
}

// Sell 卖出撮合
func (e *Engine) Sell(acct *model.Account, stock model.Stock, shares int, reason string) Result {
	sp := instrument.Of(stock.Code)
	if shares <= 0 {
		return Result{Success: false, Reason: "卖出数量必须大于0", Requested: shares}
	}
	if stock.Price <= 0 {
		return Result{Success: false, Reason: "当前无有效报价", Requested: shares}
	}
	// 跌停拒单：跌停价没有买盘，不能假设一定能卖出。
	if stock.LimitDown > 0 && stock.Price <= stock.LimitDown+sp.Tick/2 {
		return Result{Success: false, Reason: "跌停板无法卖出", Requested: shares}
	}

	// 查找持仓
	var pos *model.Position
	posIdx := -1
	for i := range acct.Positions {
		if acct.Positions[i].Code == stock.Code {
			pos = &acct.Positions[i]
			posIdx = i
			break
		}
	}
	if pos == nil {
		return Result{Success: false, Reason: "无持仓", Requested: shares}
	}
	// T+1 校验：仅当日新增股数被锁定。回测通过 SetClock 注入交易日。
	// 可转债支持 T+0 当日回转，不做锁定。
	today := e.today()
	locked := 0
	if sp.T0 {
		locked = 0
	} else if pos.TodayBuyDate == today {
		locked = pos.TodayBuyShares
	} else if pos.BuyDate == today && pos.TodayBuyShares == 0 {
		locked = pos.Shares
	}
	if locked > pos.Shares {
		locked = pos.Shares
	}
	sellable := pos.Shares - locked
	if sellable <= 0 {
		return Result{Success: false, Reason: fmt.Sprintf("T+1限制：当日买入%d股不可卖出", locked), Requested: shares}
	}
	if shares > sellable {
		shares = sellable
	}
	fill := e.sellFillPrice(stock)
	if fill <= 0 {
		return Result{Success: false, Reason: "卖出价格无效", Requested: shares}
	}
	requested := shares
	shares = e.fillable(stock, shares, sp.Lot)
	if shares <= 0 {
		return Result{Success: false, Reason: "当日成交量不足，无法成交", Requested: requested}
	}
	if shares > sellable {
		shares = sellable
	}

	amount := float64(shares) * fill
	commission, transferFee := feesFor(stock.Code, amount)
	stampTax := sellTax(stock.Code, amount)
	netProceeds := amount - commission - stampTax - transferFee

	acct.Cash += netProceeds
	pos.Shares -= shares
	if pos.Shares == 0 {
		// 移除持仓
		acct.Positions = append(acct.Positions[:posIdx], acct.Positions[posIdx+1:]...)
	} else {
		pos.MarketValue = float64(pos.Shares) * fill
		pos.CurrentPrice = fill
	}
	acct.UpdatedAt = e.now()

	return Result{
		Success: true, Requested: requested, Partial: requested > shares,
		Reason: partialReason(reason, shares, requested),
		Trade: model.Trade{
			Code: stock.Code, Name: stock.Name, Side: "sell",
			Shares: shares, Price: fill, Amount: amount,
			Commission: commission + transferFee, StampTax: stampTax,
			Reason: partialReason(reason, shares, requested), Time: e.now(),
		},
	}
}

// fillable 按当日成交量的参与率上限截断，返回整手单位。
func (e *Engine) fillable(stock model.Stock, requested, lot int) int {
	if requested <= 0 {
		return 0
	}
	if lot <= 0 {
		lot = BoardLot
	}
	if e.cfg.MaxParticipationPct <= 0 || stock.Volume <= 0 {
		return requested
	}
	maxShares := int(float64(stock.Volume) * e.cfg.MaxParticipationPct)
	maxShares = maxShares / lot * lot
	if maxShares < lot {
		return 0
	}
	if maxShares < requested {
		return maxShares
	}
	return requested
}

func (e *Engine) buyFillPrice(stock model.Stock) float64 {
	p := stock.Price * (1 + e.cfg.SlippageBps/10000)
	if stock.LimitUp > 0 && p > stock.LimitUp {
		p = stock.LimitUp
	}
	return roundPrice(stock.Code, p)
}

func (e *Engine) sellFillPrice(stock model.Stock) float64 {
	p := stock.Price * (1 - e.cfg.SlippageBps/10000)
	if stock.LimitDown > 0 && p < stock.LimitDown {
		p = stock.LimitDown
	}
	return roundPrice(stock.Code, p)
}

func (e *Engine) buyCost(code string, shares int, price float64) float64 {
	amount := float64(shares) * price
	commission, transfer := feesFor(code, amount)
	return amount + commission + transfer
}

func roundPrice(code string, v float64) float64 {
	sp := instrument.Of(code)
	if sp.Tick <= 0 {
		return math.Round(v*100) / 100
	}
	scale := 1 / sp.Tick
	return math.Round(v*scale) / scale
}

func partialReason(reason string, filled, requested int) string {
	if requested > 0 && filled < requested {
		return fmt.Sprintf("%s（部分成交 %d/%d）", reason, filled, requested)
	}
	return reason
}

// UpdatePrices 更新持仓最新价和盈亏
func (e *Engine) UpdatePrices(acct *model.Account, quotes map[string]model.Stock) {
	for i := range acct.Positions {
		p := &acct.Positions[i]
		if q, ok := quotes[p.Code]; ok {
			p.CurrentPrice = q.Price
			p.MarketValue = float64(p.Shares) * q.Price
			p.Profit = (q.Price - p.AvgCost) * float64(p.Shares)
			if p.AvgCost > 0 {
				p.ProfitPct = (q.Price - p.AvgCost) / p.AvgCost
			}
			if q.Price > p.HighSinceBuy {
				p.HighSinceBuy = q.Price
			}
		}
	}
}

func calcCommission(amount float64) float64 {
	c := amount * CommissionRate
	if c < MinCommission {
		return MinCommission
	}
	return c
}
