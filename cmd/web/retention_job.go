package main

import (
	"context"
	"log"
	"time"
)

// retentionLoop 每日 03:30 清理超期运维日志，并压缩/控制数据库体积。
// 启动后延迟 2 分钟执行一次，避免与启动恢复任务争抢数据库。
func (a *app) retentionLoop(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(2 * time.Minute):
	}
	a.pruneOperationalDataOnce(time.Now())
	a.checkCapacityOnce()
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), 3, 30, 0, 0, now.Location())
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		a.pruneOperationalDataOnce(time.Now())
		a.checkCapacityOnce()
	}
}

func (a *app) pruneOperationalDataOnce(now time.Time) {
	if a.db == nil {
		return
	}
	removed, err := a.db.PruneOperationalData(now)
	if err != nil {
		log.Printf("[保留策略] 清理超期运维日志失败: %v", err)
		return
	}
	total := int64(0)
	for _, n := range removed {
		total += n
	}
	if total > 0 {
		log.Printf("[保留策略] 已清理超期运维日志 %d 条: %v", total, removed)
	}
}
