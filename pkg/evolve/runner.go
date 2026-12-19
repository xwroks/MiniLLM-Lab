package evolve

import (
	"context"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"strings"

	"aiguling/pkg/charter"
	"aiguling/pkg/config"
	"aiguling/pkg/loop"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
	"aiguling/pkg/trainer"
)

// Dataset 进化用数据集
type Dataset struct {
	Bars map[string][]model.Bar
}

// Runner 进化闭环 Runner
type Runner struct {
	Loop    *loop.Loop
	Store   store.Store
	Ds      *Dataset
	CfgPath string
	Cfg     config.Config
	Current trainer.Params
	Best    *trainer.Params
	BestRes *trainer.Result
}

// New 创建进化 Runner
func New(l *loop.Loop, st store.Store, ds *Dataset, cfgPath string, cfg config.Config) *Runner {
	return &Runner{
		Loop: l, Store: st, Ds: ds, CfgPath: cfgPath, Cfg: cfg,
		Current: trainer.Params{
			TopN: cfg.AI.TopN, BuyScore: cfg.AI.BuyScore, SellScore: cfg.AI.SellScore,
			StopLossPct: cfg.AI.StopLossPct, RebalanceDays: 5,
		},
	}
}

// LoadBars 从主数据库日线表加载真实K线；没有数据时返回错误，不再静默返回空集。
func LoadBars(ctx context.Context, cfg config.Config, pool []string, bench string, count int, dataDir string) (*Dataset, error) {
	db, err := store.OpenFromConfig(cfg, filepath.Join(dataDir, "aiguling.db"))
	if err != nil {
		return nil, fmt.Errorf("打开行情库失败: %w", err)
	}
	defer db.Close()
	codes := append([]string{}, pool...)
	if bench != "" {
		codes = append(codes, bench)
	}
	bars := db.LoadBarsForCodes(codes, count)
	if len(bars) == 0 {
		return nil, fmt.Errorf("日线表为空，请先在管理端执行行情同步")
	}
	return &Dataset{Bars: bars}, nil
}

// Review LLM 复盘
type ReviewResult struct {
	Summary     string
	Suggestions []trainer.Params
	Mistakes    []string
	Lesson      string
}

func (r *Runner) Review(ctx context.Context) (*ReviewResult, error) {
	if r.Loop.LLM() == nil {
		return nil, fmt.Errorf("LLM 未启用")
	}
	system := charter.Prompt() + "\n\n" + "你是A股量化策略进化助手。基于近期交易表现，提出参数优化建议。只输出JSON格式的参数建议。"
	user := fmt.Sprintf("当前参数: top_n=%d, buy_score=%.2f, sell_score=%.2f, stop_loss=%.2f",
		r.Current.TopN, r.Current.BuyScore, r.Current.SellScore, r.Current.StopLossPct)
	result, err := r.Loop.LLM().ChatCompletion(system, user)
	if err != nil {
		return nil, err
	}
	return &ReviewResult{Summary: result, Suggestions: []trainer.Params{r.Current}}, nil
}

// candidates 在当前参数附近做小步网格搜索，避免一次性跳到极端参数。
func (r *Runner) candidates() []trainer.Params {
	base := r.Current
	var out []trainer.Params
	for _, top := range []int{base.TopN - 2, base.TopN, base.TopN + 2} {
		if top < 1 || top > 20 {
			continue
		}
		for _, buy := range []float64{base.BuyScore - 0.5, base.BuyScore, base.BuyScore + 0.5} {
			for _, sell := range []float64{base.SellScore - 0.5, base.SellScore} {
				for _, sl := range []float64{base.StopLossPct - 0.02, base.StopLossPct, base.StopLossPct + 0.02} {
					p := trainer.Params{TopN: top, BuyScore: buy, SellScore: sell, StopLossPct: sl, RebalanceDays: 5}
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// Verify 回放验证候选参数。硬门槛：最大回撤不超过 35%，且收益优于当前参数。
func (r *Runner) Verify(ctx context.Context) (int, error) {
	if r.Ds == nil || len(r.Ds.Bars) == 0 {
		return 0, fmt.Errorf("没有可回测的K线数据")
	}
	base := trainer.Backtest(r.Ds.Bars, r.Current)
	best := base
	var bestP trainer.Params
	found := false
	passed := 0
	for _, p := range r.candidates() {
		res := trainer.Backtest(r.Ds.Bars, p)
		if math.IsNaN(res.TotalReturn) || math.IsInf(res.TotalReturn, 0) {
			continue
		}
		if res.MaxDrawdown > 0.35 {
			continue
		}
		passed++
		if res.TotalReturn > best.TotalReturn && res.Trades > 0 {
			best = res
			bestP = p
			found = true
		}
	}
	if !found {
		return passed, fmt.Errorf("无候选参数优于当前参数（基准收益 %.2f%%，回撤 %.2f%%）", base.TotalReturn*100, base.MaxDrawdown*100)
	}
	r.Best = &bestP
	r.BestRes = &best
	return passed, nil
}

// Adopt 采纳验证通过的参数并写回 config.json。
func (r *Runner) Adopt() (int, error) {
	if r.Best == nil {
		return 0, fmt.Errorf("没有通过验证的候选参数")
	}
	c, err := config.Load(r.CfgPath)
	if err != nil {
		return 0, err
	}
	c.AI.TopN = r.Best.TopN
	c.AI.BuyScore = r.Best.BuyScore
	c.AI.SellScore = r.Best.SellScore
	c.AI.StopLossPct = r.Best.StopLossPct
	if err := config.Save(r.CfgPath, c); err != nil {
		return 0, err
	}
	r.Cfg = c
	r.Current = *r.Best
	return 1, nil
}

// RunFull 执行完整进化闭环；无数据或无改进时返回非 nil 错误，避免“假成功”。
func (r *Runner) RunFull(ctx context.Context) (string, error) {
	var sb strings.Builder
	if c, err := config.Load(r.CfgPath); err == nil {
		r.Cfg = c
		r.Current = trainer.Params{
			TopN: c.AI.TopN, BuyScore: c.AI.BuyScore, SellScore: c.AI.SellScore,
			StopLossPct: c.AI.StopLossPct, RebalanceDays: 5,
		}
	}
	rr, err := r.Review(ctx)
	if err != nil {
		sb.WriteString(fmt.Sprintf("[evolve] LLM 复盘跳过: %v\n", err))
	} else if rr != nil {
		sb.WriteString(fmt.Sprintf("[evolve] LLM 复盘完成：%s\n", rr.Summary))
	}
	accepted, err := r.Verify(ctx)
	if err != nil {
		return sb.String(), err
	}
	sb.WriteString(fmt.Sprintf("[evolve] 回放验证：%d 条候选通过，最优收益 %.2f%%，最大回撤 %.2f%%\n",
		accepted, r.BestRes.TotalReturn*100, r.BestRes.MaxDrawdown*100))
	applied, err := r.Adopt()
	if err != nil {
		return sb.String(), err
	}
	sb.WriteString(fmt.Sprintf("[evolve] 已采纳 %d 组参数：top_n=%d buy=%.2f sell=%.2f stop=%.2f\n",
		applied, r.Current.TopN, r.Current.BuyScore, r.Current.SellScore, r.Current.StopLossPct))
	log.Printf("%s", sb.String())
	return sb.String(), nil
}
