package shadow

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/instrument"
	"aiguling/pkg/matching"
	"aiguling/pkg/model"
	"aiguling/pkg/regime"
	"aiguling/pkg/store"
	"aiguling/pkg/strategy"
)

// Portfolio 是影子组合的账户视图。
type Portfolio struct {
	ID               int64   `json:"id"`
	UserID           int64   `json:"user_id"`
	Username         string  `json:"username,omitempty"`
	Name             string  `json:"name"`
	StrategyID       string  `json:"strategy_id"`
	BenchmarkCode    string  `json:"benchmark_code"`
	InitialCash      float64 `json:"initial_cash"`
	Cash             float64 `json:"cash"`
	MarketValue      float64 `json:"market_value"`
	TotalAssets      float64 `json:"total_assets"`
	ReturnPct        float64 `json:"return_pct"`
	BenchmarkReturn  float64 `json:"benchmark_return"`
	ExcessReturn     float64 `json:"excess_return"`
	MaxDrawdown      float64 `json:"max_drawdown"`
	InformationRatio float64 `json:"information_ratio"`
	RealEquityStart  float64 `json:"real_equity_start"`
	RealTotalAssets  float64 `json:"real_total_assets"`
	RealReturnPct    float64 `json:"real_return_pct"`
	DeviationPct     float64 `json:"deviation_pct"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

// Position 是影子持仓。
type Position struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Shares          int     `json:"shares"`
	AvailableShares int     `json:"available_shares"`
	AvgCost         float64 `json:"avg_cost"`
	CurrentPrice    float64 `json:"current_price"`
	MarketValue     float64 `json:"market_value"`
	Profit          float64 `json:"profit"`
	ProfitPct       float64 `json:"profit_pct"`
}

// Trade 是影子成交。
type Trade struct {
	ID          int64   `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Side        string  `json:"side"`
	Shares      int     `json:"shares"`
	Price       float64 `json:"price"`
	Amount      float64 `json:"amount"`
	Commission  float64 `json:"commission"`
	StampTax    float64 `json:"stamp_tax"`
	TransferFee float64 `json:"transfer_fee"`
	RealizedPnL float64 `json:"realized_pnl"`
	Reason      string  `json:"reason"`
	CreatedAt   string  `json:"created_at"`
}

// EquityPoint 是影子组合每日净值。
type EquityPoint struct {
	Date        string  `json:"date"`
	Cash        float64 `json:"cash"`
	MarketValue float64 `json:"market_value"`
	TotalAssets float64 `json:"total_assets"`
	ReturnPct   float64 `json:"return_pct"`
}

// View 是带持仓/成交/净值的影子组合。
type View struct {
	Portfolio
	Positions []Position    `json:"positions"`
	Trades    []Trade       `json:"trades"`
	Equity    []EquityPoint `json:"equity"`
}

// Service 负责影子组合的创建、模拟成交与估值。
type Service struct {
	db      *store.DB
	matcher *matching.Engine
}

// New 创建影子组合服务。
func New(db *store.DB, exec config.ExecutionConfig) *Service {
	return &Service{db: db, matcher: matching.NewWithConfig(matching.Config{
		SlippageBps: exec.SlippageBps, MaxParticipationPct: exec.MaxParticipationPct,
	})}
}

// Ensure 为用户补齐全部内置策略的影子组合（幂等：按 strategy_id 逐个补缺）。
// 目的：auto 策略路由必须有可比样本，否则永远退回默认策略；
// 同时修复历史缺陷：旧实现“已有任一组合即直接返回”，导致老用户缺少新建/默认策略（如 swing_v1）
// 的组合，Run 按 strategy_id 匹配不到任何组合 → 影子组合 0 交易。
func (s *Service) Ensure(uid int64, initialCash float64) error {
	existing := map[string]bool{}
	rows, err := s.db.DB().Query(`SELECT strategy_id FROM shadow_portfolios WHERE user_id=?`, uid)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		existing[strings.ToLower(strings.TrimSpace(id))] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if initialCash < 10000 {
		initialCash = 1000000
	}
	for _, p := range strategy.ListPlugins() {
		if existing[p.ID] {
			continue
		}
		if _, err := s.Create(uid, "基准-"+p.Name, p.ID, "sh000300", initialCash); err != nil {
			return fmt.Errorf("初始化影子组合 %s: %w", p.ID, err)
		}
	}
	return nil
}

// Create 创建影子组合。
func (s *Service) Create(uid int64, name, strategyID, benchmark string, initialCash float64) (*Portfolio, error) {
	if initialCash < 10000 {
		return nil, fmt.Errorf("影子组合初始资金不能低于 10000 元")
	}
	if name == "" {
		name = "影子组合"
	}
	if benchmark == "" {
		benchmark = "sh000300"
	}
	p := strategy.ResolvePlugin(strategyID)
	now := time.Now().Format(time.RFC3339)
	realStart := s.realEquity(uid)
	res, err := s.db.DB().Exec(`INSERT INTO shadow_portfolios
		(user_id,name,strategy_id,benchmark_code,initial_cash,cash,real_equity_start,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, uid, name, p.ID(), benchmark, initialCash, initialCash, realStart, now, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Portfolio{ID: id, UserID: uid, Name: name, StrategyID: p.ID(), BenchmarkCode: benchmark,
		InitialCash: initialCash, Cash: initialCash, TotalAssets: initialCash,
		RealEquityStart: realStart, RealTotalAssets: realStart, CreatedAt: now, UpdatedAt: now}, nil
}

// List 返回用户影子组合。
func (s *Service) List(uid int64) ([]View, error) {
	rows, err := s.db.DB().Query(`SELECT id,user_id,name,strategy_id,benchmark_code,initial_cash,cash,real_equity_start,created_at,updated_at
		FROM shadow_portfolios WHERE user_id=? ORDER BY id DESC`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []View
	for rows.Next() {
		var p Portfolio
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.StrategyID, &p.BenchmarkCode,
			&p.InitialCash, &p.Cash, &p.RealEquityStart, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		v, err := s.detail(p)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

// AdminList 返回全平台影子组合。
func (s *Service) AdminList() ([]View, error) {
	rows, err := s.db.DB().Query(`SELECT p.id,p.user_id,COALESCE(u.nickname,u.username,''),p.name,p.strategy_id,p.benchmark_code,
		p.initial_cash,p.cash,p.real_equity_start,p.created_at,p.updated_at
		FROM shadow_portfolios p LEFT JOIN users u ON u.id=p.user_id ORDER BY p.id DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []View
	for rows.Next() {
		var p Portfolio
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Name, &p.StrategyID, &p.BenchmarkCode,
			&p.InitialCash, &p.Cash, &p.RealEquityStart, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		v, err := s.detail(p)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

func (s *Service) detail(p Portfolio) (*View, error) {
	v := &View{Portfolio: p}
	rows, err := s.db.DB().Query(`SELECT code,name,shares,today_buy_shares,avg_cost,current_price
		FROM shadow_positions WHERE portfolio_id=? ORDER BY code`, p.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var x Position
		var today int
		if err := rows.Scan(&x.Code, &x.Name, &x.Shares, &today, &x.AvgCost, &x.CurrentPrice); err != nil {
			rows.Close()
			return nil, err
		}
		x.AvailableShares = x.Shares - today
		if x.AvailableShares < 0 {
			x.AvailableShares = 0
		}
		x.MarketValue = float64(x.Shares) * x.CurrentPrice
		x.Profit = (x.CurrentPrice - x.AvgCost) * float64(x.Shares)
		if x.AvgCost > 0 {
			x.ProfitPct = (x.CurrentPrice - x.AvgCost) / x.AvgCost * 100
		}
		v.Positions = append(v.Positions, x)
		v.MarketValue += x.MarketValue
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	v.TotalAssets = p.Cash + v.MarketValue
	if p.InitialCash > 0 {
		v.ReturnPct = (v.TotalAssets - p.InitialCash) / p.InitialCash * 100
	}
	trows, err := s.db.DB().Query(`SELECT id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,realized_pnl,reason,created_at
		FROM shadow_trades WHERE portfolio_id=? ORDER BY id DESC LIMIT 50`, p.ID)
	if err != nil {
		return nil, err
	}
	for trows.Next() {
		var t Trade
		if err := trows.Scan(&t.ID, &t.Code, &t.Name, &t.Side, &t.Shares, &t.Price, &t.Amount,
			&t.Commission, &t.StampTax, &t.TransferFee, &t.RealizedPnL, &t.Reason, &t.CreatedAt); err != nil {
			trows.Close()
			return nil, err
		}
		v.Trades = append(v.Trades, t)
	}
	trows.Close()
	erows, err := s.db.DB().Query(`SELECT date,cash,market_value,total_assets,return_pct FROM shadow_equity
		WHERE portfolio_id=? ORDER BY date DESC LIMIT 30`, p.ID)
	if err != nil {
		return nil, err
	}
	for erows.Next() {
		var e EquityPoint
		if err := erows.Scan(&e.Date, &e.Cash, &e.MarketValue, &e.TotalAssets, &e.ReturnPct); err != nil {
			erows.Close()
			return nil, err
		}
		v.Equity = append(v.Equity, e)
	}
	erows.Close()
	if len(v.Equity) > 0 {
		v.TotalAssets = v.Equity[0].TotalAssets
		v.ReturnPct = v.Equity[0].ReturnPct
		v.MarketValue = v.Equity[0].MarketValue
	}
	v.BenchmarkReturn = s.benchmarkReturn(p.BenchmarkCode, p.CreatedAt)
	v.ExcessReturn = v.ReturnPct - v.BenchmarkReturn
	v.MaxDrawdown = maxDrawdown(v.Equity)
	v.InformationRatio = s.informationRatio(p.BenchmarkCode, p.CreatedAt, v.Equity)
	v.RealTotalAssets = s.realEquity(p.UserID)
	if p.RealEquityStart > 0 {
		v.RealReturnPct = (v.RealTotalAssets - p.RealEquityStart) / p.RealEquityStart * 100
		v.DeviationPct = v.ReturnPct - v.RealReturnPct
	}
	return v, nil
}

func maxDrawdown(points []EquityPoint) float64 {
	if len(points) < 2 {
		return 0
	}
	// points 按日期倒序；从旧到新计算峰值回撤。
	peak, worst := 0.0, 0.0
	for i := len(points) - 1; i >= 0; i-- {
		v := points[i].TotalAssets
		if v > peak {
			peak = v
		}
		if peak > 0 {
			dd := (peak - v) / peak * 100
			if dd > worst {
				worst = dd
			}
		}
	}
	return worst
}

func (s *Service) informationRatio(code, since string, points []EquityPoint) float64 {
	if len(points) < 4 || code == "" || len(since) < 10 {
		return 0
	}
	bars := map[string]float64{}
	rows, err := s.db.DB().Query(`SELECT date,close FROM daily_bars WHERE code=? AND date>=? ORDER BY date`, code, since[:10])
	if err != nil {
		return 0
	}
	for rows.Next() {
		var d string
		var c float64
		if rows.Scan(&d, &c) == nil {
			bars[d] = c
		}
	}
	rows.Close()
	var diffs []float64
	for i := len(points) - 1; i > 0; i-- {
		prev, cur := points[i], points[i-1]
		if prev.TotalAssets <= 0 {
			continue
		}
		b0, ok0 := bars[prev.Date]
		b1, ok1 := bars[cur.Date]
		if !ok0 || !ok1 || b0 <= 0 {
			continue
		}
		diffs = append(diffs, (cur.TotalAssets/prev.TotalAssets-1)-(b1/b0-1))
	}
	if len(diffs) < 3 {
		return 0
	}
	mean := 0.0
	for _, d := range diffs {
		mean += d
	}
	mean /= float64(len(diffs))
	variance := 0.0
	for _, d := range diffs {
		variance += (d - mean) * (d - mean)
	}
	variance /= float64(len(diffs) - 1)
	if variance <= 0 {
		return 0
	}
	return mean / math.Sqrt(variance) * math.Sqrt(252)
}

func (s *Service) realEquity(uid int64) float64 {
	var cash, mv float64
	_ = s.db.DB().QueryRow(`SELECT cash FROM accounts WHERE user_id=?`, uid).Scan(&cash)
	_ = s.db.DB().QueryRow(`SELECT COALESCE(SUM(market_value),0) FROM positions WHERE user_id=?`, uid).Scan(&mv)
	return cash + mv
}

func (s *Service) benchmarkReturn(code, since string) float64 {
	if code == "" || len(since) < 10 {
		return 0
	}
	day := time.Now().Format("2006-01-02")
	var start, end float64
	_ = s.db.DB().QueryRow(`SELECT close FROM daily_bars WHERE code=? AND date>=? ORDER BY date ASC LIMIT 1`, code, since[:10]).Scan(&start)
	_ = s.db.DB().QueryRow(`SELECT close FROM daily_bars WHERE code=? AND date<=? ORDER BY date DESC LIMIT 1`, code, day).Scan(&end)
	if start <= 0 || end <= 0 {
		return 0
	}
	return (end - start) / start * 100
}

// RecommendStrategy 在 auto 模式下按用户影子组合的近期表现选择策略。
func (s *Service) RecommendStrategy(uid int64, configured string) string {
	return s.RecommendStrategyFor(uid, configured, regime.Snapshot{State: regime.Neutral})
}

// RecommendStrategyFor 在 auto 模式下做行情感知的策略选择：
// 只在当前行情可用的策略里比较影子超额收益；没有样本时回退到路由表。
func (s *Service) RecommendStrategyFor(uid int64, configured string, snap regime.Snapshot) string {
	if strings.ToLower(strings.TrimSpace(configured)) != "auto" {
		return strategy.ResolvePlugin(configured).ID()
	}
	fallback := strategy.Route("auto", snap)
	list, err := s.List(uid)
	if err != nil || len(list) == 0 {
		return fallback
	}
	allowed := map[string]bool{}
	for _, id := range strategy.PreferredPlugins(snap.State)[:3] {
		allowed[id] = true
	}
	agg := map[string]strategy.StrategyStat{}
	for _, v := range list {
		if len(allowed) > 0 && !allowed[v.StrategyID] {
			continue
		}
		st := agg[v.StrategyID]
		st.ID = v.StrategyID
		st.ReturnPct += v.ReturnPct
		st.BenchmarkReturn += v.BenchmarkReturn
		if len(v.Equity) > 0 {
			st.Samples++
		}
		agg[v.StrategyID] = st
	}
	if len(agg) == 0 {
		return fallback
	}
	stats := make([]strategy.StrategyStat, 0, len(agg))
	for _, st := range agg {
		if st.Samples > 0 {
			st.ReturnPct /= float64(st.Samples)
			st.BenchmarkReturn /= float64(st.Samples)
		}
		stats = append(stats, st)
	}
	best := strategy.SelectStrategy(stats)
	if best == "" || !strategy.PluginExists(best) {
		return fallback
	}
	return best
}

// AccountFor 加载指定策略的影子组合账户（按需创建），供策略内核基于影子自身持仓生成决策；
// 这样多个候选策略可以在同一行情下独立演化，auto 策略选择不再因缺少对手样本而永远退回默认。
func (s *Service) AccountFor(uid int64, strategyID string, initialCash float64) (*model.Account, error) {
	pluginID := strategy.ResolvePlugin(strategyID).ID()
	var id int64
	var cash, initCash float64
	err := s.db.DB().QueryRow(`SELECT id,initial_cash,cash FROM shadow_portfolios WHERE user_id=? AND strategy_id=? ORDER BY id LIMIT 1`, uid, pluginID).Scan(&id, &initCash, &cash)
	if err == sql.ErrNoRows {
		if initialCash < 10000 {
			initialCash = 1000000
		}
		pl := strategy.ResolvePlugin(pluginID)
		p, cerr := s.Create(uid, "基准-"+pl.Name(), pluginID, "sh000300", initialCash)
		if cerr != nil {
			return nil, fmt.Errorf("创建影子组合 %s: %w", pluginID, cerr)
		}
		id, initCash, cash = p.ID, p.InitialCash, p.Cash
	} else if err != nil {
		return nil, err
	}
	acct := &model.Account{Cash: cash, InitialCapital: initCash, Positions: []model.Position{}}
	rows, err := s.db.DB().Query(`SELECT code,name,shares,today_buy_shares,today_buy_date,buy_date,avg_cost,current_price
		FROM shadow_positions WHERE portfolio_id=?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	nowDay := time.Now().Format("2006-01-02")
	for rows.Next() {
		var x model.Position
		var today, buyDate string
		if err := rows.Scan(&x.Code, &x.Name, &x.Shares, &x.TodayBuyShares, &today, &buyDate, &x.AvgCost, &x.CurrentPrice); err != nil {
			return nil, err
		}
		x.TodayBuyDate = today
		x.BuyDate = buyDate
		if today != nowDay {
			x.TodayBuyShares = 0
			x.TodayBuyDate = nowDay
		}
		x.MarketValue = float64(x.Shares) * x.CurrentPrice
		acct.Positions = append(acct.Positions, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return acct, nil
}

// Run 把同一策略的决策写入该用户的影子组合；每个组合每天只记录一次计划。
func (s *Service) Run(uid int64, strategyID string, decisions []model.Decision, quotes map[string]model.Stock) error {
	pluginID := strategy.ResolvePlugin(strategyID).ID()
	rows, err := s.db.DB().Query(`SELECT id,user_id,name,strategy_id,benchmark_code,initial_cash,cash,updated_at
		FROM shadow_portfolios WHERE user_id=? AND strategy_id=?`, uid, pluginID)
	if err != nil {
		return err
	}
	var list []Portfolio
	for rows.Next() {
		var p Portfolio
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.StrategyID, &p.BenchmarkCode, &p.InitialCash, &p.Cash, &p.UpdatedAt); err != nil {
			rows.Close()
			return err
		}
		list = append(list, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// 按需补建：用户尚无当前策略的影子组合时（老用户缺 swing_v1 等），立即创建并参与本轮，
	// 避免 Run 匹配不到组合而静默 0 交易。
	if len(list) == 0 {
		pl := strategy.ResolvePlugin(pluginID)
		created, err := s.Create(uid, "基准-"+pl.Name(), pluginID, "sh000300", 1000000)
		if err != nil {
			return fmt.Errorf("影子组合按需创建 %s: %w", pluginID, err)
		}
		list = append(list, *created)
	}
	for _, p := range list {
		if err := s.runOne(p, decisions, quotes); err != nil {
			return fmt.Errorf("影子组合 #%d: %w", p.ID, err)
		}
	}
	return nil
}

func (s *Service) runOne(p Portfolio, decisions []model.Decision, quotes map[string]model.Stock) error {
	tx, err := s.db.DB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	day := time.Now().Format("2006-01-02")
	var exists int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM shadow_runs WHERE portfolio_id=? AND date=? AND strategy_id=?`,
		p.ID, day, p.StrategyID).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}

	var cash float64
	if err := tx.QueryRow(`SELECT cash FROM shadow_portfolios WHERE id=?`, p.ID).Scan(&cash); err != nil {
		return err
	}
	acct := &model.Account{Cash: cash, Positions: []model.Position{}}
	rows, err := tx.Query(`SELECT code,name,shares,today_buy_shares,today_buy_date,buy_date,avg_cost,current_price
		FROM shadow_positions WHERE portfolio_id=?`, p.ID)
	if err != nil {
		return err
	}
	nowDay := time.Now().Format("2006-01-02")
	for rows.Next() {
		var x model.Position
		var today, buyDate string
		if err := rows.Scan(&x.Code, &x.Name, &x.Shares, &x.TodayBuyShares, &today, &buyDate, &x.AvgCost, &x.CurrentPrice); err != nil {
			rows.Close()
			return err
		}
		x.TodayBuyDate = today
		x.BuyDate = buyDate
		if today != nowDay {
			x.TodayBuyShares = 0
			x.TodayBuyDate = nowDay
		}
		x.MarketValue = float64(x.Shares) * x.CurrentPrice
		acct.Positions = append(acct.Positions, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	sorted := append([]model.Decision(nil), decisions...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return isSell(sorted[i].Action) && !isSell(sorted[j].Action)
	})
	for _, d := range sorted {
		q, ok := quotes[d.Code]
		if !ok || q.Price <= 0 || d.Shares <= 0 {
			continue
		}
		q.Code = d.Code
		lot := matching.LotOf(d.Code)
		avail := 0
		if isSell(d.Action) {
			held := positionShares(acct, d.Code)
			avail = held - todayBuyShares(acct, d.Code)
			if instrument.IsT0(d.Code) {
				avail = held // 可转债 T+0，当日买入可当日卖出
			}
			if avail <= 0 {
				continue
			}
		}
		// W1-08：卖出请求 ≥ 可卖数量时允许零股一次性清仓（如送转后的 130 股），
		// 部分卖出仍按最小交易单位向下取整，与实盘 pkg/loop、pkg/order 口径一致。
		var shares int
		if isSell(d.Action) && d.Shares >= avail {
			shares = avail
		} else {
			shares = d.Shares / lot * lot
		}
		if shares <= 0 {
			continue
		}
		if isSell(d.Action) {
			cost := float64(shares) * avgCost(acct, d.Code)
			r := s.matcher.Sell(acct, q, shares, d.Reason)
			if !r.Success {
				continue
			}
			amount := r.Trade.Amount
			transfer := amount * matching.TransferFeeRate
			commission := r.Trade.Commission - transfer
			if commission < 0 {
				commission = 0
			}
			realized := amount - r.Trade.Commission - r.Trade.StampTax - cost
			if _, err := tx.Exec(`INSERT INTO shadow_trades
				(portfolio_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,realized_pnl,reason,strategy_id,created_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				p.ID, r.Trade.Code, r.Trade.Name, "sell", r.Trade.Shares, r.Trade.Price, amount,
				commission, r.Trade.StampTax, transfer, realized, d.Reason, p.StrategyID, time.Now().Format(time.RFC3339)); err != nil {
				return err
			}
			continue
		}
		if d.Action == "buy" {
			r := s.matcher.Buy(acct, q, shares, d.Reason)
			if !r.Success {
				continue
			}
			amount := r.Trade.Amount
			transfer := amount * matching.TransferFeeRate
			commission := r.Trade.Commission - transfer
			if commission < 0 {
				commission = 0
			}
			if _, err := tx.Exec(`INSERT INTO shadow_trades
				(portfolio_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,realized_pnl,reason,strategy_id,created_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				p.ID, r.Trade.Code, r.Trade.Name, "buy", r.Trade.Shares, r.Trade.Price, amount,
				commission, r.Trade.StampTax, transfer, 0, d.Reason, p.StrategyID, time.Now().Format(time.RFC3339)); err != nil {
				return err
			}
		}
	}

	// 覆盖写回持仓。
	if _, err := tx.Exec(`DELETE FROM shadow_positions WHERE portfolio_id=?`, p.ID); err != nil {
		return err
	}
	mv := 0.0
	for _, x := range acct.Positions {
		if x.Shares <= 0 {
			continue
		}
		price := x.CurrentPrice
		if q, ok := quotes[x.Code]; ok && q.Price > 0 {
			price = q.Price
		}
		val := float64(x.Shares) * price
		mv += val
		if _, err := tx.Exec(`INSERT INTO shadow_positions
			(portfolio_id,code,name,shares,today_buy_shares,today_buy_date,buy_date,avg_cost,current_price,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?)`, p.ID, x.Code, x.Name, x.Shares, x.TodayBuyShares, x.TodayBuyDate, x.BuyDate, x.AvgCost, price, time.Now().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	total := acct.Cash + mv
	ret := 0.0
	if p.InitialCash > 0 {
		ret = (total - p.InitialCash) / p.InitialCash * 100
	}
	if _, err := tx.Exec(`UPDATE shadow_portfolios SET cash=?, updated_at=? WHERE id=?`,
		acct.Cash, time.Now().Format(time.RFC3339), p.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO shadow_equity(portfolio_id,date,cash,market_value,total_assets,return_pct,created_at)
		VALUES(?,?,?,?,?,?,?) ON CONFLICT(portfolio_id,date) DO UPDATE SET cash=excluded.cash,
		market_value=excluded.market_value,total_assets=excluded.total_assets,return_pct=excluded.return_pct,created_at=excluded.created_at`,
		p.ID, day, acct.Cash, mv, total, ret, time.Now().Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO shadow_runs(portfolio_id,date,strategy_id,plan_hash,created_at)
		VALUES(?,?,?,?,?)`, p.ID, day, p.StrategyID, planHash(decisions), time.Now().Format(time.RFC3339)); err != nil {
		return err
	}
	return tx.Commit()
}

func isSell(action string) bool { return action == "sell" || action == "reduce" || action == "close" }

func positionShares(a *model.Account, code string) int {
	for _, p := range a.Positions {
		if p.Code == code {
			return p.Shares
		}
	}
	return 0
}

func todayBuyShares(a *model.Account, code string) int {
	for _, p := range a.Positions {
		if p.Code == code {
			return p.TodayBuyShares
		}
	}
	return 0
}

func avgCost(a *model.Account, code string) float64 {
	for _, p := range a.Positions {
		if p.Code == code {
			return p.AvgCost
		}
	}
	return 0
}

func planHash(decisions []model.Decision) string {
	var b strings.Builder
	for _, d := range decisions {
		fmt.Fprintf(&b, "%s:%s:%d;", d.Code, d.Action, d.Shares)
	}
	if b.Len() == 0 {
		return "empty"
	}
	return b.String()
}

// Ping 检查表是否存在，供启动时快速诊断。
func (s *Service) Ping() error {
	var n int
	return s.db.DB().QueryRow(`SELECT COUNT(1) FROM shadow_portfolios`).Scan(&n)
}
