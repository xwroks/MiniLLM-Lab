// Package arena 每日投资达人排行榜结算。
package arena

import (
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/datasync"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// Engine 结算器
type Engine struct {
	db  *store.DB
	gw  *gateway.Gateway
	cfg config.Config
}

// New 创建结算器
func New(db *store.DB, gw *gateway.Gateway, cfg config.Config) *Engine {
	cfg.Rank = cfg.EffectiveRank()
	return &Engine{db: db, gw: gw, cfg: cfg}
}

// Today 今日日期
func Today() string { return time.Now().Format("2006-01-02") }

// Settle 结算当日排行榜，返回榜单
func (e *Engine) Settle(date string) ([]model.RankRow, error) {
	if date == "" {
		date = Today()
	}
	users := e.db.ListMembers()
	var rows []model.RankRow

	for _, u := range users {
		// 管理员只负责管理，不进入排行榜，也不生成账户/账本等游戏数据。
		if u.Status != "active" || u.Role == "admin" {
			continue
		}
		us := e.db.User(u.ID)
		acct, err := us.LoadAccount()
		if err != nil {
			continue
		}
		// 用最新行情更新持仓市值
		codes := make([]string, 0, len(acct.Positions))
		for _, p := range acct.Positions {
			codes = append(codes, p.Code)
		}
		if len(codes) > 0 {
			if q, err := e.gw.GetQuotes(codes); err == nil {
				for i := range acct.Positions {
					p := &acct.Positions[i]
					if v, ok := q[p.Code]; ok && v.Price > 0 {
						p.CurrentPrice = v.Price
						p.MarketValue = float64(p.Shares) * v.Price
						p.Profit = (v.Price - p.AvgCost) * float64(p.Shares)
						if p.AvgCost > 0 {
							p.ProfitPct = (v.Price - p.AvgCost) / p.AvgCost * 100
						}
					}
				}
			}
		}
		// 应用当日除权除息（现金分红 / 送转股）
		_ = datasync.ApplyActions(e.db, u.ID, us, acct, date)
		// 结算时已将收盘价写入持仓，必须同步落库，避免 positions 缓存停留在盘中最后一轮。
		if err := us.SaveAccount(acct); err != nil {
			log.Printf("[排行榜] 用户%d 持仓缓存落库失败: %v", u.ID, err)
		}

		// 今日基准：昨日收盘资产（若今日已有记录则取前一条）
		days := us.RecentDays(2)
		prevEquity := 0.0
		for _, d := range days {
			if d.Date < date {
				prevEquity = d.TotalAssets
			}
		}
		// 今日净入金
		flow := 0.0
		for _, f := range us.LoadFlows(200) {
			if f.Time.Format("2006-01-02") == date {
				if f.Type == "deposit" {
					flow += f.Amount
				} else if f.Type == "withdraw" {
					flow -= f.Amount
				}
			}
		}
		tradesToday := 0
		tradesAll, _ := us.LoadTrades()
		for _, t := range tradesAll {
			if t.Time.Format("2006-01-02") == date {
				tradesToday++
			}
		}
		equity := acct.TotalAssets()

		base := prevEquity
		flowForRet := flow
		if base <= 0 {
			// 新用户（无昨日快照）：以累计入金为分母，初始入金不再重复计为当日现金流
			base = acct.InvestedCapital
			if base <= 0 {
				base = flow
			}
			flowForRet = 0
		}
		ret := dietzReturn(equity, base, flowForRet)
		// 写入结算日账本快照，供次日作为基准；榜单指标随后并入同一行 ledger。
		if date == Today() {
			_ = us.RecordDay(acct, nil)
		} else {
			_ = us.RecordDayAt(acct, date, equity-base-flowForRet, ret, nil)
		}
		// MarkAbnormalPct 是小数收益率阈值（0.20=20%）；DayReturn 另按百分数展示。
		abnormal := math.Abs(ret) > e.cfg.Rank.MarkAbnormalPct
		if equity < e.cfg.Rank.MinEquityForRank {
			continue
		}
		rows = append(rows, model.RankRow{
			Date: date, UserID: u.ID, Nickname: u.Nickname, Avatar: u.Avatar,
			Equity: equity, PrevEquity: base, NetFlow: flow, DayPnL: equity - base - flowForRet, DayReturn: ret * 100, Trades: tradesToday, Abnormal: abnormal,
		})
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if math.Abs(rows[i].DayReturn-rows[j].DayReturn) > 1e-9 {
			return rows[i].DayReturn > rows[j].DayReturn
		}
		if rows[i].Trades != rows[j].Trades {
			return rows[i].Trades < rows[j].Trades
		}
		return rows[i].UserID < rows[j].UserID
	})
	top := e.cfg.Rank.TopN
	if top <= 0 || top > len(rows) {
		top = len(rows)
	}
	for i := range rows {
		rows[i].Rank = i + 1
	}
	if err := e.db.ReplaceRankings(date, rows[:top]); err != nil {
		return nil, fmt.Errorf("写入榜单失败: %w", err)
	}
	return rows, nil
}

// dietzReturn Modified Dietz 日收益率（现金流按半日权重）
func dietzReturn(equity, base, flow float64) float64 {
	if base <= 0 {
		return 0
	}
	return (equity - base - flow) / (base + 0.5*flow)
}

// Board 读取榜单（date 为空取最新）
func (e *Engine) Board(date string) (string, []model.RankRow) {
	if date == "" {
		date = e.db.LatestRankDate()
	}
	if date == "" {
		return "", nil
	}
	return date, e.db.LoadRankings(date, e.cfg.Rank.TopN)
}
