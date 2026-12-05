package matching

import (
	"aiguling/pkg/model"
	"fmt"
	"time"
)

const (
	CommissionRate  = 0.00025 // 佣金万2.5
	MinCommission   = 5.0     // 最低佣金5元
	StampTaxRate    = 0.0005  // 印花税万5（仅卖出，2023-08-28 起）
	TransferFeeRate = 0.00001 // 过户费十万分之一（沪深双边）
	BoardLot        = 100     // 整手100股
)

// Result 撮合结果
type Result struct {
	Trade   model.Trade
	Success bool
	Reason  string
}

// Engine 虚拟撮合引擎
type Engine struct{}

func New() *Engine { return &Engine{} }

// Buy 买入撮合
func (e *Engine) Buy(acct *model.Account, stock model.Stock, shares int, reason string) Result {
	// 整手校验
	if shares <= 0 || shares%BoardLot != 0 {
		return Result{Success: false, Reason: fmt.Sprintf("买入数量必须为%d的整数倍", BoardLot)}
	}
	// 涨停拒单
	if stock.Price >= stock.LimitUp && stock.LimitUp > 0 {
		return Result{Success: false, Reason: "涨停板无法买入"}
	}
	// 价格为0（非交易时段/停牌）
	if stock.Price <= 0 {
		return Result{Success: false, Reason: "当前无有效报价"}
	}
	amount := float64(shares) * stock.Price
	commission := calcCommission(amount)
	transferFee := amount * TransferFeeRate
	totalCost := amount + commission + transferFee

	if acct.Cash < totalCost {
		return Result{Success: false, Reason: fmt.Sprintf("现金不足：需%.2f，可用%.2f", totalCost, acct.Cash)}
	}

	// 扣现金
	acct.Cash -= totalCost

	// 更新持仓
	today := time.Now().Format("2006-01-02")
	found := false
	for i := range acct.Positions {
		if acct.Positions[i].Code == stock.Code {
			p := &acct.Positions[i]
			totalShares := p.Shares + shares
			p.AvgCost = (float64(p.Shares)*p.AvgCost + float64(shares)*stock.Price) / float64(totalShares)
			p.Shares = totalShares
			p.CurrentPrice = stock.Price
			p.MarketValue = float64(p.Shares) * stock.Price
			if p.BuyDate == "" {
				p.BuyDate = today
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
			AvgCost: stock.Price, CurrentPrice: stock.Price,
			MarketValue: float64(shares) * stock.Price,
			BuyDate:     today, TodayBuyDate: today, TodayBuyShares: shares,
			HighSinceBuy: stock.Price,
		})
	}
	acct.TotalCost += amount + transferFee
	acct.UpdatedAt = time.Now()

	return Result{
		Success: true,
		Trade: model.Trade{
			Code: stock.Code, Name: stock.Name, Side: "buy",
			Shares: shares, Price: stock.Price, Amount: amount,
			Commission: commission + transferFee, Reason: reason, Time: time.Now(),
		},
	}
}

// Sell 卖出撮合
func (e *Engine) Sell(acct *model.Account, stock model.Stock, shares int, reason string) Result {
	if shares <= 0 {
		return Result{Success: false, Reason: "卖出数量必须大于0"}
	}
	// 跌停拒单
	if stock.Price <= stock.LimitDown && stock.LimitDown > 0 {
		return Result{Success: false, Reason: "跌停板无法卖出"}
	}
	if stock.Price <= 0 {
		return Result{Success: false, Reason: "当前无有效报价"}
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
		return Result{Success: false, Reason: "无持仓"}
	}
	// T+1 校验：仅当日新增股数被锁定，历史持仓可卖。
	today := time.Now().Format("2006-01-02")
	locked := 0
	if pos.TodayBuyDate == today {
		locked = pos.TodayBuyShares
	} else if pos.BuyDate == today && pos.TodayBuyShares == 0 {
		// 旧数据兜底：没有当日新增字段时，建仓日为今天视为全部锁定。
		locked = pos.Shares
	}
	if locked > pos.Shares {
		locked = pos.Shares
	}
	if shares > pos.Shares-locked {
		return Result{Success: false, Reason: fmt.Sprintf("T+1限制：可卖%d股，当日买入%d股", pos.Shares-locked, locked)}
	}
	if pos.Shares < shares {
		return Result{Success: false, Reason: fmt.Sprintf("持仓不足：持有%d股，卖出%d股", pos.Shares, shares)}
	}

	amount := float64(shares) * stock.Price
	commission := calcCommission(amount)
	stampTax := amount * StampTaxRate
	transferFee := amount * TransferFeeRate
	netProceeds := amount - commission - stampTax - transferFee

	acct.Cash += netProceeds
	pos.Shares -= shares
	if pos.Shares == 0 {
		// 移除持仓
		acct.Positions = append(acct.Positions[:posIdx], acct.Positions[posIdx+1:]...)
	} else {
		pos.MarketValue = float64(pos.Shares) * stock.Price
		pos.CurrentPrice = stock.Price
	}
	acct.UpdatedAt = time.Now()

	return Result{
		Success: true,
		Trade: model.Trade{
			Code: stock.Code, Name: stock.Name, Side: "sell",
			Shares: shares, Price: stock.Price, Amount: amount,
			Commission: commission + transferFee, StampTax: stampTax, Reason: reason, Time: time.Now(),
		},
	}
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
