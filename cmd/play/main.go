package main

import (
	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/loop"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load("config.json")
	if err != nil {
		cfg = config.DefaultConfig()
		config.Save("config.json", cfg)
	}
	cache := gateway.New()
	st, err := store.OpenFromConfig(cfg, "data/aiguling.db")
	if err != nil {
		fmt.Println("数据库存储初始化失败:", err)
		os.Exit(1)
	}
	defer st.Close()
	store.MigrateJSONToSQLite(st, "data")
	acct, err := st.User(1).LoadAccount()
	if err != nil {
		fmt.Println("加载账户失败:", err)
		os.Exit(1)
	}
	l := loop.New(cfg, cache, acct, st.User(1))
	loop.SetupLLM(l, cfg.LLM, "data")

	fmt.Println("=== AI股灵 终端交互 ===")
	fmt.Printf("注资上限：%.0f元 | 持仓约束：%d-%d只 | 候选池：%d只 | LLM：%v\n",
		cfg.MaxCapital, cfg.MinPositions, cfg.MaxPositions, len(cfg.EffectivePool()), cfg.LLM.Enabled)
	fmt.Println("命令: fund <金额> | preview | exec | brief | status | quit")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		cmd := parts[0]
		switch cmd {
		case "quit", "exit":
			fmt.Println("再见")
			return
		case "fund":
			if len(parts) < 2 {
				fmt.Println("用法: fund <金额>")
				continue
			}
			var amt float64
			fmt.Sscanf(parts[1], "%f", &amt)
			if amt <= 0 {
				fmt.Println("金额必须大于0")
				continue
			}
			if acct.InvestedCapital+amt > cfg.MaxCapital {
				fmt.Printf("累计注资超过上限%.0f元（已注资%.0f元）\n", cfg.MaxCapital, acct.InvestedCapital)
				continue
			}
			acct.Cash += amt
			acct.InvestedCapital += amt
			acct.UpdatedAt = time.Now()
			st.User(1).SaveAccount(acct)
			fmt.Printf("注资成功：%.0f元，当前现金%.0f元\n", amt, acct.Cash)
		case "preview":
			decisions, state, err := l.Preview(ctx)
			if err != nil {
				fmt.Println("预览失败:", err)
				continue
			}
			fmt.Printf("\n市场状态: %s\n", state)
			fmt.Printf("生成 %d 条决策建议:\n", len(decisions))
			for i, d := range decisions {
				action := "买入"
				if d.Action == "sell" {
					action = "卖出"
				}
				fmt.Printf("  %d. [%s] %s(%s) %d股 @ %.2f 评分:%.2f - %s\n",
					i+1, action, d.Name, d.Code, d.Shares, d.Price, d.Score, d.Reason)
			}
		case "exec":
			decisions := l.LastDecisions()
			if len(decisions) == 0 {
				fmt.Println("请先 preview")
				continue
			}
			trades, err := l.Execute(ctx, decisions)
			if err != nil {
				fmt.Println("执行失败:", err)
				continue
			}
			fmt.Printf("执行完成，成交 %d 笔:\n", len(trades))
			for _, t := range trades {
				action := "买入"
				if t.Side == "sell" {
					action = "卖出"
				}
				fmt.Printf("  %s %s(%s) %d股 @ %.2f 金额%.2f\n",
					action, t.Name, t.Code, t.Shares, t.Price, t.Amount)
			}
			brief := l.GenerateBrief()
			l.NotifyBrief(brief)
			printBrief(brief)
		case "brief":
			brief := l.GenerateBrief()
			printBrief(brief)
		case "status":
			fmt.Printf("总资产: %.2f | 现金: %.2f | 持仓: %d只\n",
				acct.TotalAssets(), acct.Cash, acct.PositionCount())
			for _, p := range acct.Positions {
				fmt.Printf("  %s %s: %d股 成本%.2f 现价%.2f 盈亏%.2f(%.2f%%)\n",
					p.Code, p.Name, p.Shares, p.AvgCost, p.CurrentPrice, p.Profit, p.ProfitPct*100)
			}
		default:
			fmt.Println("未知命令。可用: fund/preview/exec/brief/status/quit")
		}
	}
}

func printBrief(b model.DaySummary) {
	fmt.Println("\n=== 每日简报 ===")
	fmt.Printf("日期: %s | 市场: %s\n", b.Date, b.MarketState)
	fmt.Printf("总资产: %.2f | 现金: %.2f | 持仓: %d只\n", b.TotalAssets, b.Cash, b.Positions)
	fmt.Printf("日盈亏: %.2f (%.2f%%)\n", b.DayProfit, b.DayProfitPct)
	fmt.Printf("AI点评: %s\n", b.AIComment)
}
