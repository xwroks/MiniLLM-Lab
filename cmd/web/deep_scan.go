package main

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"aiguling/pkg/opportunity"
)

// deepScanStore 保存全市场深析结果，并落盘以便重启后直接复用。
type deepScanStore struct {
	mu       sync.RWMutex
	path     string
	running  bool
	started  time.Time
	finished time.Time
	err      string
	result   opportunity.DeepResult
}

func newDeepScanStore(path string) *deepScanStore {
	s := &deepScanStore{path: path}
	if raw, err := os.ReadFile(path); err == nil && len(raw) > 0 {
		var res opportunity.DeepResult
		if json.Unmarshal(raw, &res) == nil && len(res.Items) > 0 {
			s.result = res
			if t, err := time.Parse(time.RFC3339, res.GeneratedAt); err == nil {
				s.finished = t
			}
		}
	}
	return s
}

func (s *deepScanStore) begin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return false
	}
	s.running = true
	s.started = time.Now()
	s.err = ""
	return true
}

func (s *deepScanStore) finish(res opportunity.DeepResult, errText string) {
	s.mu.Lock()
	s.running = false
	s.finished = time.Now()
	s.err = errText
	if errText == "" {
		s.result = res
	}
	s.mu.Unlock()
	if errText == "" {
		s.persist(res)
	}
}

func (s *deepScanStore) persist(res opportunity.DeepResult) {
	if s.path == "" {
		return
	}
	raw, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		log.Printf("[深析] 创建目录失败: %v", err)
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		log.Printf("[深析] 写入缓存失败: %v", err)
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		log.Printf("[深析] 替换缓存失败: %v", err)
	}
}

func (s *deepScanStore) snapshot() (running bool, started, finished time.Time, errText string, res opportunity.DeepResult) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res = s.result
	res.Items = append([]opportunity.DeepItem(nil), s.result.Items...)
	return s.running, s.started, s.finished, s.err, res
}

// startDeepScan 启动一次异步全市场深析；limit=0 表示全量，max=0 表示分析全部合格标的。
func (a *app) startDeepScan(limit, max int) bool {
	if a.market == nil || a.mgr == nil || a.deep == nil {
		return false
	}
	if !a.deep.begin() {
		return false
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
		defer cancel()
		start := time.Now()
		snap, err := a.market.Snapshot(ctx)
		if err != nil || snap == nil {
			msg := "全市场快照不可用"
			if err != nil {
				msg += ": " + err.Error()
			}
			a.deep.finish(opportunity.DeepResult{}, msg)
			log.Printf("[深析] %s", msg)
			return
		}
		res := opportunity.DeepScan(ctx, snap, nil, a.mgr.Gateway(), opportunity.DeepOptions{
			Workers: 6, Limit: limit, MinBars: 60, MaxAnalyze: max,
		})
		if res.Analyzed == 0 {
			a.deep.finish(res, "没有可分析的标的（行情源为空或全部失败）")
			log.Printf("[深析] 无有效结果：eligible=%d failed=%d", res.Eligible, res.Failed)
			return
		}
		a.deep.finish(res, "")
		log.Printf("[深析] 完成：universe=%d eligible=%d analyzed=%d failed=%d coverage=%.1f%% elapsed=%s top=%d",
			res.Universe, res.Eligible, res.Analyzed, res.Failed, res.CoveragePct, time.Since(start).Round(time.Second), len(res.Items))
	}()
	return true
}

// deepScanLoop 每个交易日 15:10 后触发一次全市场深析。
func (a *app) deepScanLoop(ctx context.Context) {
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), 15, 10, 0, 0, now.Location())
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			if wd := time.Now().Weekday(); wd == time.Saturday || wd == time.Sunday {
				continue
			}
			if a.startDeepScan(0, 0) {
				log.Printf("[深析] 收盘批处理已触发")
			}
		}
	}
}

// applyDeepScores 把最近一次全市场深析结果融合进 AI 机会榜；超过 48 小时自动忽略。
func (a *app) applyDeepScores(res *opportunity.Result) {
	if a.deep == nil || res == nil {
		return
	}
	_, _, finished, _, deepRes := a.deep.snapshot()
	if len(deepRes.Items) == 0 || finished.IsZero() || time.Since(finished) > 48*time.Hour {
		return
	}
	byCode := make(map[string]opportunity.DeepItem, len(deepRes.Items))
	for _, it := range deepRes.Items {
		byCode[it.Code] = it
	}
	apply := func(items []opportunity.Item) {
		for i := range items {
			d, ok := byCode[items[i].Code]
			if !ok {
				continue
			}
			items[i].DeepScore = d.DeepScore
			items[i].DeepSetup = d.Setup
			// 深析分以趋势/动量/量能为核心（75%），快照基础分只保留 25%，避免低估值银行股长期霸榜。
			items[i].Score = round1Deep(items[i].QuantScore*0.25 + d.DeepScore*0.75)
			items[i].QuantScore = round1Deep(items[i].QuantScore)
		}
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Score != items[j].Score {
				return items[i].Score > items[j].Score
			}
			return items[i].Code < items[j].Code
		})
	}
	apply(res.Candidates)
	apply(res.Picks)
	if res.Analysis == "quant" {
		res.Analysis = "quant+deep"
	}
}

func round1Deep(v float64) float64 {
	return math.Round(v*10) / 10
}
