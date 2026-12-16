// Package risk 风控闸门：LLM/玩家决策进入撮合前的最后一道硬约束。
// 规则引擎不再产生信号，只在此处与降级路径使用。
package risk

import (
	"fmt"
	"math"
	"sync"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/eligibility"
	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
)

// instrumentFees 返回该品种买入的佣金与过户费。
func instrumentFees(code string, amount float64) (commission, transfer float64) {
	sp := instrument.Of(code)
	if sp.Kind == instrument.KindCB {
		c := amount * 0.0001
		if c < 1 {
			c = 1
		}
		return c, 0
	}
	c := math.Max(amount*0.00025, 5)
	if sp.TransferFee {
		return c, amount * 0.00001
	}
	return c, 0
}

// Rejection 被拦截的决策
type Rejection struct {
	Code       string `json:"code"`
	Action     string `json:"action"`
	Reason     string `json:"reason"`
	Capability string `json:"capability,omitempty"`
}

// Gate 风控闸门
type Gate struct {
	cfg config.GameConfig

	mu         sync.RWMutex
	scope      *eligibility.Scope
	portfolio  PortfolioLimits
	sectorOf   func(code string) string
	peakEquity func() float64
	stopDist   func(code string) float64
	halt       func() string
}

// New 创建闸门
func New(cfg config.GameConfig) *Gate { return &Gate{cfg: cfg} }

// SetConfig 热更新
func (g *Gate) SetConfig(cfg config.GameConfig) { g.cfg = cfg }

// SetEligibilityScope 设置当前用户的交易资格快照；nil 表示不启用资格过滤（仅限未认证的内部调用）。
func (g *Gate) SetEligibilityScope(s *eligibility.Scope) {
	g.mu.Lock()
	g.scope = s
	g.mu.Unlock()
}

func (g *Gate) eligibility() *eligibility.Scope {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.scope
}

// Normalize 将数量向下取整到该品种最小交易单位（卖出允许零股清仓）。
func Normalize(code string, shares int, side string) int {
	if shares <= 0 {
		return 0
	}
	if side == "sell" {
		return shares
	}
	lot := instrument.Lot(code)
	if lot <= 0 {
		lot = 100
	}
	return (shares / lot) * lot
}

// Check 校验单条决策；返回可执行股数与拒绝原因（原因为空表示通过）
func (g *Gate) Check(acct *model.Account, quotes map[string]model.Stock, d model.Decision, boughtToday map[string]bool) (int, string) {
	return g.check(acct, quotes, d, boughtToday, false)
}

// check 是 Check 的内部实现；ignoreT1 仅用于盘前计划预览，执行时仍走完整校验。
// SetHaltProvider 注入人工熔断开关：返回非空原因时，所有新开仓/加仓一律拦截。
func (g *Gate) SetHaltProvider(fn func() string) {
	g.mu.Lock()
	g.halt = fn
	g.mu.Unlock()
}

func (g *Gate) haltReason() string {
	g.mu.RLock()
	fn := g.halt
	g.mu.RUnlock()
	if fn == nil {
		return ""
	}
	return fn()
}

func (g *Gate) check(acct *model.Account, quotes map[string]model.Stock, d model.Decision, boughtToday map[string]bool, ignoreT1 bool) (int, string) {
	if r := g.haltReason(); r != "" && d.Action == "buy" {
		return 0, "人工熔断：" + r
	}
	q, ok := quotes[d.Code]
	if !ok || q.Price <= 0 {
		return 0, "无有效行情"
	}
	shares := Normalize(d.Code, d.Shares, d.Action)
	if shares <= 0 {
		return 0, fmt.Sprintf("数量无效（买入需为 %d %s的整数倍）", instrument.Lot(d.Code), instrument.Unit(d.Code))
	}
	pos, has := findPos(acct, d.Code)
	name := q.Name
	if name == "" && has {
		name = pos.Name
	}
	if s := g.eligibility(); s != nil {
		if r := s.Check(d.Code, name, d.Action, has); r != nil {
			return 0, r.Message
		}
	}

	switch d.Action {
	case "buy":
		if !has && acct.PositionCount() >= g.cfg.MaxPositions {
			return 0, fmt.Sprintf("持仓已达上限%d只", g.cfg.MaxPositions)
		}
		if q.LimitUp > 0 && q.Price >= q.LimitUp-instrument.Tick(d.Code)/2 {
			return 0, "涨停不可买入"
		}
		amount := float64(shares) * q.Price
		commission, transfer := instrumentFees(d.Code, amount)
		if amount+commission+transfer > acct.Cash+0.001 {
			// 按可用资金缩减
			avail := acct.Cash - commission - transfer
			if avail <= 0 {
				return 0, "可用资金不足"
			}
			lot := instrument.Lot(d.Code)
			shares = int(avail/q.Price/float64(lot)) * lot
			if shares <= 0 {
				return 0, "可用资金不足一手"
			}
			amount = float64(shares) * q.Price
			commission, transfer = instrumentFees(d.Code, amount)
		}
		// 单票权重上限（按总资产）
		total := acct.TotalAssets()
		if total > 0 {
			newVal := float64(shares)*q.Price + commission
			if has {
				newVal += float64(pos.Shares) * q.Price
			}
			if newVal/total > g.cfg.MaxSingleWeight+0.0001 {
				return 0, fmt.Sprintf("单票权重超限（上限%.0f%%）", g.cfg.MaxSingleWeight*100)
			}
		}
		// 组合层风控：回撤熔断、6R 在险、行业集中度、流动性。
		if n, reason := g.checkPortfolio(acct, q, d, shares); reason != "" {
			return 0, reason
		} else if n > 0 {
			shares = n
		}
		return shares, ""

	case "sell":
		if !has {
			return 0, "无持仓"
		}
		// T+1 日期统一按北京时间（与 loop/order/matching 的 T+1 口径一致，避免非东八区 0 点错位）。
		today := time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02")
		locked := 0
		if instrument.IsT0(d.Code) {
			locked = 0 // 可转债 T+0
		} else if pos.TodayBuyDate == today {
			locked = pos.TodayBuyShares
		} else if !ignoreT1 && boughtToday[d.Code] {
			locked = pos.Shares
		}
		if locked > pos.Shares {
			locked = pos.Shares
		}
		if !ignoreT1 && shares > pos.Shares-locked {
			shares = pos.Shares - locked
			if shares <= 0 {
				return 0, "T+1限制：当日买入不可卖出"
			}
		}
		if shares > pos.Shares {
			shares = pos.Shares
		}
		if q.LimitDown > 0 && q.Price <= q.LimitDown+instrument.Tick(d.Code)/2 {
			return 0, "跌停不可卖出"
		}
		// 持仓下限：只拦“整仓清空”，部分减仓（分批止盈/风险收缩）始终允许；
		// 止损、止盈、时间止损、趋势破位、动能衰竭、AI复核退出等退出不受下限约束。
		// 注意：策略退出原因必须落在这里的豁免词内，否则持仓≤下限时会被误拦；
		// 新增策略退出原因时需同步此列表并补 gate_test.go。
		if g.cfg.EnforceMinPositions && acct.PositionCount() <= g.cfg.MinPositions && shares >= pos.Shares {
			exitReason := contains(d.Reason, "止损") || contains(d.Reason, "清仓") ||
				contains(d.Reason, "止盈") || contains(d.Reason, "时间") || contains(d.Reason, "破位") ||
				contains(d.Reason, "动能") || contains(d.Reason, "退出")
			if !exitReason {
				return 0, fmt.Sprintf("持仓不得低于下限%d只（策略止损/止盈/时间止损/趋势破位/动能衰竭/AI复核退出等退出豁免；部分减仓不受限）", g.cfg.MinPositions)
			}
		}
		return shares, ""
	}
	return 0, "未知动作"
}

// Filter 批量校验，返回通过项与被拒项（执行/当日建议使用，含 T+1）
func (g *Gate) Filter(acct *model.Account, quotes map[string]model.Stock, in []model.Decision, boughtToday map[string]bool) ([]model.Decision, []Rejection) {
	return g.filter(acct, quotes, in, boughtToday, false)
}

// FilterPlan 盘前计划批量校验：计划面向下一交易日，不套用当日 T+1；
// 其余资金、持仓、权重、涨跌停约束继续保留，真正执行时仍由 Filter 完整复核。
func (g *Gate) FilterPlan(acct *model.Account, quotes map[string]model.Stock, in []model.Decision) ([]model.Decision, []Rejection) {
	return g.filter(acct, quotes, in, nil, true)
}

func (g *Gate) filter(acct *model.Account, quotes map[string]model.Stock, in []model.Decision, boughtToday map[string]bool, ignoreT1 bool) ([]model.Decision, []Rejection) {
	// 先卖后买，买入时现金为卖出后的现金估算
	var passed []model.Decision
	var rejected []Rejection
	ordered := make([]model.Decision, 0, len(in))
	for _, d := range in {
		if d.Action == "sell" {
			ordered = append(ordered, d)
		}
	}
	for _, d := range in {
		if d.Action != "sell" {
			ordered = append(ordered, d)
		}
	}
	simCash := acct.Cash
	simAcct := *acct
	simAcct.Positions = append([]model.Position(nil), acct.Positions...)
	for _, d := range ordered {
		if d.Action == "hold" || d.Action == "" {
			continue
		}
		simAcct.Cash = simCash
		shares, reason := g.check(&simAcct, quotes, d, boughtToday, ignoreT1)
		if reason != "" {
			rejected = append(rejected, Rejection{Code: d.Code, Action: d.Action, Reason: reason})
			continue
		}
		d.Shares = shares
		if d.Price <= 0 {
			d.Price = quotes[d.Code].Price
		}
		q := quotes[d.Code]
		amount := float64(shares) * q.Price
		commission := math.Max(amount*0.00025, 5)
		transfer := amount * 0.00001
		switch d.Action {
		case "sell":
			// 卖出净回款：扣除佣金、印花税、过户费；同步扣减模拟持仓。
			simCash += amount - commission - amount*0.0005 - transfer
			for i := range simAcct.Positions {
				if simAcct.Positions[i].Code != d.Code {
					continue
				}
				if shares >= simAcct.Positions[i].Shares {
					simAcct.Positions = append(simAcct.Positions[:i], simAcct.Positions[i+1:]...)
				} else {
					simAcct.Positions[i].Shares -= shares
					simAcct.Positions[i].MarketValue = float64(simAcct.Positions[i].Shares) * q.Price
				}
				break
			}
		case "buy":
			// 买入从模拟现金扣款；同步增加模拟持仓，供后续买入检查权重与持仓数。
			simCash -= amount + commission + transfer
			found := false
			for i := range simAcct.Positions {
				if simAcct.Positions[i].Code == d.Code {
					simAcct.Positions[i].Shares += shares
					simAcct.Positions[i].MarketValue = float64(simAcct.Positions[i].Shares) * q.Price
					found = true
					break
				}
			}
			if !found {
				simAcct.Positions = append(simAcct.Positions, model.Position{
					Code: d.Code, Name: q.Name, Shares: shares, AvgCost: q.Price,
					CurrentPrice: q.Price, MarketValue: amount,
				})
			}
		}
		passed = append(passed, d)
	}
	return passed, rejected
}

func findPos(acct *model.Account, code string) (model.Position, bool) {
	for _, p := range acct.Positions {
		if p.Code == code {
			return p, true
		}
	}
	return model.Position{}, false
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
