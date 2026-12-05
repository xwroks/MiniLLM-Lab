package loop

import (
	"context"
	"log"
	"sync"
	"time"
)

var evolveOnce sync.Once

// StartEvolveScheduler 启动每日自动进化调度（幂等）
func (l *Loop) StartEvolveScheduler(ctx context.Context, onEvolve func(context.Context) error) {
	evolveOnce.Do(func() {
		at := l.llmCfg.EvolveTime
		if at == "" {
			at = "15:05"
		}
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			lastDay := ""
			evolvedToday := ""
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					now := time.Now()
					day := now.Format("2006-01-02")
					if !l.EvolveEnabled() {
						continue
					}
					if day != lastDay {
						lastDay = day
						evolvedToday = ""
						if l.llm != nil {
							l.llm.Budget().ResetDay()
						}
					}
					if now.Format("15:04") == at && evolvedToday != day {
						evolvedToday = day
						log.Printf("[evolve] 触发每日自动进化 @ %s", now.Format("2006-01-02 15:04:05"))
						cctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
						if err := onEvolve(cctx); err != nil {
							log.Printf("[evolve] 自动进化失败: %v", err)
						}
						cancel()
					}
				}
			}
		}()
	})
}
