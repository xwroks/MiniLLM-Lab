package main

import (
	"context"
	"sync"
	"time"

	"aiguling/pkg/marketboard"
	"aiguling/pkg/news"
	"aiguling/pkg/sourcehealth"
	"aiguling/pkg/store"
)

type sourceCheckResult struct {
	SourceID   string `json:"source_id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	OK         bool   `json:"ok"`
	Health     string `json:"health"`
	StatusCode int    `json:"status_code"`
	LatencyMS  int    `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
	ProbedURL  string `json:"probed_url,omitempty"`
	CheckedAt  string `json:"checked_at"`
}

// sourceHealthLoop 每 15 秒检查一次设置；达到间隔后才真正发起自动探活。
// 默认关闭，避免未配置端点时产生无意义外呼；管理端开启后立即补跑一次。
func (a *app) sourceHealthLoop(ctx context.Context) {
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			enabled, interval, lastRun := a.db.SourceHealthSettings()
			if enabled && healthDue(lastRun, interval) {
				a.runSourceHealthChecks("auto")
				_ = a.db.MarkSourceHealthRun(time.Now().Format("2006-01-02 15:04:05"))
			}
			timer.Reset(15 * time.Second)
		}
	}
}

func healthDue(lastRun string, intervalSec int) bool {
	if lastRun == "" {
		return true
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", lastRun, time.Local)
	if err != nil {
		return true
	}
	return time.Since(t) >= time.Duration(intervalSec)*time.Second
}

// runSourceHealthChecks 并发探活所有可测试来源，最多 3 个并发，避免长时间阻塞。
func (a *app) runSourceHealthChecks(trigger string) []sourceCheckResult {
	if a.healthMu != nil {
		a.healthMu.Lock()
		defer a.healthMu.Unlock()
	}
	all := a.db.ListDataSources("", "", false)
	sources := make([]store.DataSource, 0, len(all))
	for _, s := range all {
		if sourceCanTest(s) {
			if trigger == "auto" && s.Status != "active" {
				continue
			}
			sources = append(sources, s)
		}
	}
	out := make([]sourceCheckResult, len(sources))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)
	for i, s := range sources {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, s store.DataSource) {
			defer wg.Done()
			defer func() { <-sem }()
			res := a.probeSource(s, trigger)
			out[i] = sourceCheckResult{
				SourceID: s.ID, Name: s.Name, Category: s.Category,
				OK: res.OK, Health: res.Health, StatusCode: res.StatusCode,
				LatencyMS: res.LatencyMS, Error: res.Error, ProbedURL: res.ProbedURL,
				CheckedAt: res.CheckedAt,
			}
		}(i, s)
	}
	wg.Wait()
	_ = a.db.PruneSourceHealthChecks(5000)
	return out
}

// probeSourceSerialized 让单源手动测试与自动/全量检查互斥。
func (a *app) probeSourceSerialized(s store.DataSource, trigger string) sourcehealth.Result {
	if a.healthMu != nil {
		a.healthMu.Lock()
		defer a.healthMu.Unlock()
	}
	return a.probeSource(s, trigger)
}

// probeSource 执行一次探活，并把结果写入来源健康字段与流水。
func (a *app) probeSource(s store.DataSource, trigger string) sourcehealth.Result {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	var res sourcehealth.Result
	if s.ID == marketboard.SourceID && a.market != nil {
		p := a.market.Probe(ctx)
		res = sourcehealth.Result{
			OK: p.OK, Health: p.Health, StatusCode: p.StatusCode,
			LatencyMS: p.LatencyMS, Error: p.Error, ProbedURL: p.ProbedURL, CheckedAt: p.CheckedAt,
		}
	} else if news.IsSourceID(s.ID) && a.newsBuilder != nil {
		p, err := a.newsBuilder.FetchSource(ctx, s.ID)
		res = sourcehealth.Result{
			OK: p.OK, Health: p.Health, StatusCode: p.StatusCode, LatencyMS: p.LatencyMS,
			Error: p.Error, ProbedURL: "https://" + s.Endpoint, CheckedAt: p.CheckedAt,
		}
		if err != nil && res.Error == "" {
			res.Error = err.Error()
		}
	} else {
		res = sourcehealth.Probe(ctx, s.Endpoint, s.ProbePath)
	}
	lastOK := s.LastOKAt
	if res.OK {
		lastOK = res.CheckedAt
	}
	_ = a.db.UpdateDataSourceHealth(s.ID, res.Health, res.LatencyMS, lastOK, res.Error)
	_ = a.db.AddSourceHealthCheck(store.SourceHealthCheck{
		SourceID: s.ID, TriggerType: trigger, Health: res.Health,
		StatusCode: res.StatusCode, LatencyMS: res.LatencyMS, Error: res.Error, CheckedAt: res.CheckedAt,
	})
	return res
}
