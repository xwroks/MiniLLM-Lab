package main

import (
	"aiguling/pkg/config"
	"aiguling/pkg/evolve"
	"aiguling/pkg/gateway"
	"aiguling/pkg/loop"
	"aiguling/pkg/store"
	"context"
	"flag"
	"fmt"
	"log"
)

func main() {
	action := flag.String("action", "status", "操作: run/review/verify/status")
	flag.Parse()

	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatal("配置加载失败:", err)
	}

	ctx := context.Background()
	cache := gateway.New()
	st, err := store.OpenSQLite("data/aiguling.db")
	if err != nil {
		log.Fatal("SQLite 存储初始化失败:", err)
	}
	defer st.Close()
	store.MigrateJSONToSQLite(st, "data")
	acct, err := st.User(1).LoadAccount()
	if err != nil {
		log.Fatal("加载账户失败:", err)
	}
	l := loop.New(cfg, cache, acct, st.User(1))
	loop.SetupLLM(l, cfg.LLM, "data")

	ds, err := evolve.LoadBars(ctx, cfg.EffectivePool(), cfg.Market.IndexCode, 400, "data")
	if err != nil {
		log.Printf("K线数据加载失败: %v", err)
	}
	runner := evolve.New(l, st.User(1), ds, "config.json", cfg)

	switch *action {
	case "run":
		fmt.Println("=== 执行完整进化闭环 ===")
		summary, err := runner.RunFull(ctx)
		if err != nil {
			log.Fatal("进化失败:", err)
		}
		fmt.Println(summary)
	case "review":
		if !cfg.LLM.Enabled {
			fmt.Println("LLM 未启用。请设置 llm.enabled=true 并配置 api_key 后再执行复盘。")
			return
		}
		fmt.Println("=== LLM 复盘 ===")
		rr, err := runner.Review(ctx)
		if err != nil {
			log.Fatal("复盘失败:", err)
		}
		fmt.Printf("摘要: %s\n", rr.Summary)
		fmt.Printf("建议数: %d\n", len(rr.Suggestions))
	case "verify":
		fmt.Println("=== 回放验证 ===")
		accepted, err := runner.Verify(ctx)
		if err != nil {
			log.Fatal("验证失败:", err)
		}
		fmt.Printf("通过验证: %d 条\n", accepted)
		if runner.Best != nil && runner.BestRes != nil {
			fmt.Printf("最优参数: top_n=%d buy=%.2f sell=%.2f stop=%.2f | 收益 %.2f%% 回撤 %.2f%% 交易 %d 次\n",
				runner.Best.TopN, runner.Best.BuyScore, runner.Best.SellScore, runner.Best.StopLossPct,
				runner.BestRes.TotalReturn*100, runner.BestRes.MaxDrawdown*100, runner.BestRes.Trades)
		}
	case "status":
		fmt.Println("=== 进化状态 ===")
		fmt.Printf("LLM: %s/%s\n", cfg.LLM.Provider, cfg.LLM.ModelDeep)
		fmt.Printf("进化启用: %v | 触发时刻: %s\n", cfg.LLM.EvolveEnabled, cfg.LLM.EvolveTime)
		fmt.Printf("回放窗口: %d天 | 样本外: %d天 | 采纳门槛: %.2fpp\n",
			cfg.LLM.EvolveWindowDays, cfg.LLM.EvolveValDays, cfg.LLM.MinImprovePct)
	default:
		fmt.Println("用法: evolve -action run|review|verify|status")
	}
}
