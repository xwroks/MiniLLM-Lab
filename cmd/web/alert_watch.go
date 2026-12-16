package main

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/notify"
)

// 接口 5xx 窗口计数器：由 routeMetrics 中间件累加，告警巡检每个周期读取并清零。
var (
	apiWindowTotal atomic.Int64
	apiWindow5xx   atomic.Int64
)

func alertInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	}
	return 0
}

func alertFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

type watchAlert struct {
	Level    string
	Category string
	Title    string
	Detail   string
}

// runAlertWatch 阈值自动巡检：行情源连续失败、任务连续失败、备份超期、接口 5xx 错误率。
// 新告警落库后自动外呼已配置的通知通道（微信/飞书/邮件）。
func (a *app) runAlertWatch() {
	if a == nil || a.db == nil {
		return
	}
	gs := a.governanceSettings()
	now := time.Now()
	var list []watchAlert
	ov := a.db.AdminOpsOverview("7d", 7, now.Format("2006-01-02"), now)
	if fresh, ok := ov["freshness"].(map[string]any); ok && fresh != nil {
		total := alertInt(fresh["source_total"])
		healthy := alertInt(fresh["source_healthy"])
		failed := alertInt(fresh["source_failed"])
		if failed > 0 || (total > 0 && healthy < total) {
			lv := "warn"
			if failed > 0 {
				lv = "danger"
			}
			list = append(list, watchAlert{Level: lv, Category: "source", Title: "行情数据源连续失败",
				Detail: fmt.Sprintf("启用来源 %d 个，健康 %d 个，失败 %d 个，请检查数据源健康与网络连通性", total, healthy, failed)})
		}
		if jf := alertInt(fresh["job_failed_24h"]); jf > 0 {
			list = append(list, watchAlert{Level: "warn", Category: "job", Title: "后台任务连续失败",
				Detail: fmt.Sprintf("最近 24 小时内有 %d 个后台任务执行失败，请到任务中心查看详情", jf)})
		}
		if mb := alertInt(fresh["missing_bars"]); mb > 0 {
			list = append(list, watchAlert{Level: "warn", Category: "market", Title: "行情 K 线缺失",
				Detail: fmt.Sprintf("有 %d 只标的缺失最新交易日 K 线，数据完整度下降", mb)})
		}
	}
	backup := v46BackupSnapshot()
	if cnt := alertInt(backup["count"]); cnt == 0 {
		list = append(list, watchAlert{Level: "warn", Category: "backup", Title: "尚无可用数据库备份",
			Detail: "备份目录为空，建议立即在运维中心生成备份并检查自动备份任务"})
	} else if age := alertFloat(backup["age_hours"]); age > float64(gs.BackupHours) {
		list = append(list, watchAlert{Level: "warn", Category: "backup", Title: "数据库备份已超期",
			Detail: fmt.Sprintf("最近备份距今 %.1f 小时（阈值 %d 小时），请检查自动备份任务", age, gs.BackupHours)})
	}
	total := apiWindowTotal.Swap(0)
	e5 := apiWindow5xx.Swap(0)
	if total >= int64(gs.FiveXXMinReq) {
		rate := float64(e5) / float64(total) * 100
		if rate >= gs.FiveXXPct {
			list = append(list, watchAlert{Level: "danger", Category: "api", Title: "接口 5xx 错误率异常",
				Detail: fmt.Sprintf("巡检窗口内 %d/%d 个接口请求返回 5xx（%.1f%%，阈值 %.1f%%），请查看系统日志定位", e5, total, rate, gs.FiveXXPct)})
		}
	}
	created := make([]watchAlert, 0, len(list))
	for _, al := range list {
		if !a.db.AddAlertReport(al.Level, al.Category, al.Title, al.Detail) {
			continue
		}
		created = append(created, al)
		a.notifyWatchAlert(al)
	}
	// 告警阈值自动熔断：出现新的严重(danger)告警且开启自动熔断时，触发全停保护。
	if gs.AutoCircuitMins > 0 && a.ops != nil && a.ops.HaltReason() == "" {
		hasDanger := false
		var title string
		for _, al := range created {
			if al.Level == "danger" {
				hasDanger, title = true, al.Title
				break
			}
		}
		if hasDanger {
			a.ops.Lock(gs.AutoCircuitMins, "threshold-alert")
			canceled := 0
			if a.orders != nil {
				for _, p := range a.db.PendingBuyOrderIDs() {
					if err := a.orders.Cancel(p[0], p[1], "告警阈值自动熔断撤单"); err == nil {
						canceled++
					}
				}
			}
			stopped := 0
			for _, uid := range a.db.AutoActiveUserIDs() {
				a.stopUserAutomation(uid, "告警阈值自动熔断")
				stopped++
			}
			detail := fmt.Sprintf("新增强制告警「%s」触发自动全停 %d 分钟，撤销未成交买单 %d 笔，暂停自动交易 %d 户", title, gs.AutoCircuitMins, canceled, stopped)
			_ = a.db.User(1).AppendAudit(&model.AuditLog{User: "system", Action: "threshold_auto_circuit", Resource: "risk", Severity: "danger", Result: "ok", Detail: detail, CreatedAt: time.Now()})
			a.notifyWatchAlert(watchAlert{Level: "danger", Category: "risk", Title: "告警阈值触发自动全停熔断", Detail: detail})
		}
	}
}

// notifyWatchAlert 告警外呼：复用现有通知通道并落通知日志。
func (a *app) notifyWatchAlert(al watchAlert) {
	results := notify.New(a.config().Notify).SendWithDetail("[AI股灵告警] "+al.Title, al.Detail)
	for _, res := range results {
		st, d := "ok", ""
		if res.Err != nil {
			st, d = "fail", res.Err.Error()
		}
		_ = a.db.User(0).AppendNotifyLog(&model.NotifyLog{Channel: res.Channel, Title: "阈值告警外呼", Content: al.Title + "：" + al.Detail, Status: st, Detail: d, CreatedAt: time.Now()})
	}
	if len(results) > 0 {
		log.Printf("[告警外呼] %s → %d 个通道", al.Title, len(results))
	}
}

// alertWatchLoop 按治理参数中配置的间隔巡检阈值告警（每 30 秒检查一次是否到期）。
func (a *app) alertWatchLoop(ctx context.Context) {
	timer := time.NewTimer(90 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}
	a.runAlertWatch()
	lastRun := time.Now()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			interval := a.governanceSettings().IntervalSec
			if interval < 30 {
				interval = 30
			}
			if time.Since(lastRun) >= time.Duration(interval)*time.Second {
				lastRun = time.Now()
				a.runAlertWatch()
			}
		}
	}
}
