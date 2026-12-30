package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/llm"
	"aiguling/pkg/loop"
	"aiguling/pkg/marketboard"
	"aiguling/pkg/opportunity"
)

const (
	opportunityQuantTTL          = 30 * time.Second
	opportunityLLMTTL            = 10 * time.Minute
	opportunityGlobalTTL         = 60 * time.Second
	opportunityGlobalFallbackTTL = 3 * time.Hour
	// 默认不再截断：全市场通过基础过滤的股票全部进入决策池，再由 provider 按账号资格过滤。
	// 必要时可用 AIGULING_OPPORTUNITY_UNIVERSE_LIMIT 显式设置上限（0=不截断）。
	opportunityUniverseDefaultLimit = 0
	opportunityUniverseMinLimit     = 0
	opportunityUniverseMaxLimit     = 6000
)

// cachedOpportunityUniverse 在全市场快照抓取失败时复用同一交易日内最近一次有效动态候选池，
// 避免回退到过小的管理员核心池导致策略池从百余只塌缩到十余只。
func cachedOpportunityUniverse(codes []string, cachedAt, now time.Time) []string {
	if len(codes) == 0 || cachedAt.IsZero() {
		return nil
	}
	age := now.Sub(cachedAt)
	if age < 0 {
		age = 0
	}
	if age > opportunityGlobalFallbackTTL {
		return nil
	}
	a, b := cachedAt.In(chinaTZ), now.In(chinaTZ)
	if a.Year() != b.Year() || a.YearDay() != b.YearDay() {
		return nil
	}
	return append([]string(nil), codes...)
}

type opportunityUserCache struct {
	At          time.Time
	Fingerprint string
	Result      opportunity.Result

	LLMReady       bool
	LLMModel       string
	LLMProvider    string
	LLMSource      string
	LLMError       string
	LLMRaw         string
	LLMAt          time.Time
	LLMFingerprint string
}

type opportunityCache struct {
	mu sync.Mutex

	global      *opportunity.Result
	globalCodes []string
	globalAt    time.Time
	globalAsOf  string
	globalErr   string

	users map[int64]*opportunityUserCache
}

func newOpportunityCache() *opportunityCache {
	return &opportunityCache{users: map[int64]*opportunityUserCache{}}
}

// dropUser 清理指定用户的 AI 机会缓存，避免注销/重置后长期占用内存。
func (c *opportunityCache) dropUser(uid int64) {
	c.mu.Lock()
	delete(c.users, uid)
	c.mu.Unlock()
}

type aiOpportunityMeta struct {
	Cached          bool   `json:"cached"`
	CacheAgeSec     int    `json:"cache_age_sec"`
	RefreshAfterSec int    `json:"refresh_after_sec"`
	LLMConfigured   bool   `json:"llm_configured"`
	LLMReady        bool   `json:"llm_ready"`
	LLMModel        string `json:"llm_model,omitempty"`
	LLMProvider     string `json:"llm_provider,omitempty"`
	LLMSource       string `json:"llm_source"` // user / global / none
	LLMError        string `json:"llm_error,omitempty"`
	CandidateLimit  int    `json:"candidate_limit"`
	ScopeVersion    string `json:"scope_version,omitempty"`
}

type aiOpportunityResponse struct {
	opportunity.Result
	Meta aiOpportunityMeta `json:"meta"`
}

// handleAIOpportunities 玩家端动态 AI 机会榜。候选来自全市场快照，按当前账号资格过滤。
func (a *app) handleAIOpportunities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]any{"error": "只支持 GET"})
		return
	}
	refresh := r.URL.Query().Get("refresh") == "1" && opportunityRefreshLimiter.allow(a.uid, 15*time.Second)
	res, meta, err := a.aiOpportunities(r.Context(), a.uid, a.scope, refresh)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, aiOpportunityResponse{Result: res, Meta: meta})
}

func (a *app) aiOpportunities(ctx context.Context, uid int64, scope *eligibility.Scope, refresh bool) (opportunity.Result, aiOpportunityMeta, error) {
	meta := aiOpportunityMeta{CandidateLimit: opportunity.DefaultCandidates}
	if scope != nil {
		meta.ScopeVersion = scope.Version
	}
	snap, err := a.market.Snapshot(ctx)
	if err != nil {
		return opportunity.Result{}, meta, fmt.Errorf("全市场快照不可用: %w", err)
	}
	fp := scopeFingerprint(scope)

	now := time.Now()
	a.oppCache.mu.Lock()
	entry := a.oppCache.users[uid]
	if entry != nil && !refresh && entry.Fingerprint == fp && now.Sub(entry.At) < opportunityQuantTTL {
		res := cloneOpportunityResult(entry.Result)
		meta.Cached = true
		meta.CacheAgeSec = int(now.Sub(entry.At).Seconds())
		meta.RefreshAfterSec = int(opportunityQuantTTL.Seconds())
		meta.LLMConfigured = entry.LLMSource != ""
		meta.LLMReady = entry.LLMReady
		meta.LLMModel = entry.LLMModel
		meta.LLMProvider = entry.LLMProvider
		meta.LLMSource = entry.LLMSource
		meta.LLMError = entry.LLMError
		a.oppCache.mu.Unlock()
		return res, meta, nil
	}
	a.oppCache.mu.Unlock()

	res := opportunity.Scan(snap, scope, opportunity.DefaultCandidates)
	if res.Universe == 0 {
		return res, meta, fmt.Errorf("全市场快照为空")
	}
	a.applyDeepScores(&res)

	var llmRaw string
	var llmAt time.Time
	var llmFP string
	var llmErr string

	client := a.currentLLMClient()
	if client == nil {
		res.Analysis = "quant"
		res.LLMError = ""
		meta.LLMSource = "none"
		meta.LLMConfigured = false
	} else {
		meta.LLMConfigured = true
		meta.LLMReady = true
		meta.LLMModel = client.Model
		meta.LLMProvider = client.Provider
		meta.LLMSource = "global"
		if a.l != nil && a.l.UserLLM() {
			meta.LLMSource = "user"
		}
		candFP := opportunityFingerprint(res.Candidates)

		a.oppCache.mu.Lock()
		if old := a.oppCache.users[uid]; old != nil {
			llmRaw, llmAt, llmFP, llmErr = old.LLMRaw, old.LLMAt, old.LLMFingerprint, old.LLMError
		}
		a.oppCache.mu.Unlock()

		if llmRaw != "" && llmFP == candFP && !refresh && now.Sub(llmAt) < opportunityLLMTTL {
			if n, aerr := opportunity.ApplyLLM(&res, llmRaw); aerr == nil && n > 0 {
				meta.LLMReady = true
			} else {
				res.LLMError = "LLM 缓存解析失败，已回退量化：" + oppErrText(aerr)
				meta.LLMReady = false
			}
		} else if llmErr != "" && llmFP == candFP && !refresh && now.Sub(llmAt) < 2*time.Minute {
			res.LLMError = llmErr
			meta.LLMReady = false
		} else {
			overview, oerr := a.market.Overview(ctx, scope)
			if oerr != nil {
				overview = marketOverviewFromSnapshot(snap)
			}
			system, user := opportunity.BuildPrompt(overview, res.Candidates)
			out, cerr := client.ChatCompletion(system, user)
			llmAt = time.Now()
			llmFP = candFP
			if cerr != nil {
				res.LLMError = "LLM 深析失败，已回退量化：" + cerr.Error()
				meta.LLMReady = false
				llmRaw, llmErr = "", res.LLMError
			} else if n, aerr := opportunity.ApplyLLM(&res, out); aerr != nil || n == 0 {
				res.LLMError = "LLM 结果无效，已回退量化：" + oppErrText(aerr)
				meta.LLMReady = false
				llmRaw, llmErr = "", res.LLMError
			} else {
				llmRaw, llmErr = out, ""
				meta.LLMReady = true
			}
		}
		meta.LLMError = res.LLMError
	}

	now = time.Now()
	a.oppCache.mu.Lock()
	n := &opportunityUserCache{
		At: now, Fingerprint: fp, Result: cloneOpportunityResult(res),
		LLMReady: meta.LLMReady, LLMModel: meta.LLMModel, LLMProvider: meta.LLMProvider,
		LLMSource: meta.LLMSource, LLMError: res.LLMError,
		LLMRaw: llmRaw, LLMAt: llmAt, LLMFingerprint: llmFP,
	}
	a.oppCache.users[uid] = n
	a.oppCache.mu.Unlock()

	meta.Cached = false
	meta.CacheAgeSec = 0
	meta.RefreshAfterSec = int(opportunityQuantTTL.Seconds())
	return res, meta, nil
}

func oppErrText(err error) string {
	if err == nil {
		return "未知错误"
	}
	return err.Error()
}

func (a *app) currentLLMClient() *llm.Client {
	if a.l != nil {
		return a.l.LLMClient()
	}
	// 没有绑定用户引擎的调用方（如后台/测试）也走同一个解析器，
	// 按同一份平台配置与用户选择得到客户端，不另建一套模型配置。
	if a.uid <= 0 || a.db == nil {
		return nil
	}
	var platformBudget *llm.Budget
	if a.mgr != nil {
		platformBudget = a.mgr.PlatformBudget()
	}
	res := loop.ResolveLLM(a.config(), a.db.LoadUserLLMForSelection(a.uid), platformBudget)
	return res.Client
}

func scopeFingerprint(s *eligibility.Scope) string {
	if s == nil {
		return "all"
	}
	return "v:" + s.Version + "|" + s.JSON()
}

func opportunityFingerprint(candidates []opportunity.Item) string {
	var b []byte
	for i := range candidates {
		b = append(b, candidates[i].Code...)
		b = append(b, '|')
	}
	if len(b) > 4096 {
		b = b[:4096]
	}
	return string(b)
}

func cloneOpportunityResult(in opportunity.Result) opportunity.Result {
	out := in
	out.Candidates = append([]opportunity.Item(nil), in.Candidates...)
	out.Picks = append([]opportunity.Item(nil), in.Picks...)
	return out
}

func marketOverviewFromSnapshot(snap *marketboard.Snapshot) marketboard.Overview {
	if snap == nil {
		return marketboard.Overview{}
	}
	out := marketboard.Overview{
		AsOf: snap.AsOf.Format(time.RFC3339), Source: snap.Source,
		Universe: snap.Universe, Expected: snap.Expected,
		Breadth: snap.Breadth, Liquidity: snap.Liquidity,
	}
	if snap.FlowCoverage > 0 {
		f := snap.Flow
		out.Flow = &f
	}
	return out
}

// opportunityUniverseLimit 返回当前选池上限，支持用 AIGULING_OPPORTUNITY_UNIVERSE_LIMIT 回退/扩档。
func opportunityUniverseLimit() int {
	limit := opportunityUniverseDefaultLimit
	if raw := os.Getenv("AIGULING_OPPORTUNITY_UNIVERSE_LIMIT"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	if limit < opportunityUniverseMinLimit {
		limit = opportunityUniverseMinLimit
	}
	if limit > opportunityUniverseMaxLimit {
		limit = opportunityUniverseMaxLimit
	}
	return limit
}

// dynamicOpportunityUniverse 供 AI 决策使用：全市场快照通过基础可交易性过滤后全部纳入，
// 不再按 320 只截断；各账号的交易资格过滤由 provider.Universe 在决策层完成。
// 扫描失败返回空，provider 会自动回退管理员核心池。
func (a *app) dynamicOpportunityUniverse() []string {
	now := time.Now()
	a.oppCache.mu.Lock()
	if a.oppCache.global != nil && now.Sub(a.oppCache.globalAt) < opportunityGlobalTTL {
		codes := append([]string(nil), a.oppCache.globalCodes...)
		a.oppCache.mu.Unlock()
		return codes
	}
	a.oppCache.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	start := time.Now()
	snap, err := a.market.Snapshot(ctx)
	var codes []string
	universeTotal := 0
	if err == nil && snap != nil {
		universeTotal = len(snap.Stocks)
		codes = opportunity.CandidateUniverseCodes(snap, opportunityUniverseLimit())
	}
	if err == nil && snap != nil {
		log.Printf("[选池] 全市场=%d 合格=%d 耗时=%s", universeTotal, len(codes), time.Since(start).Round(time.Millisecond))
	}
	if err != nil || len(codes) == 0 {
		a.oppCache.mu.Lock()
		a.oppCache.globalErr = ""
		if err != nil {
			a.oppCache.globalErr = err.Error()
		}
		cachedCodes := append([]string(nil), a.oppCache.globalCodes...)
		cachedAt := a.oppCache.globalAt
		a.oppCache.mu.Unlock()
		if fallback := cachedOpportunityUniverse(cachedCodes, cachedAt, now); len(fallback) > 0 {
			return fallback
		}
		if disk := loadUniverseDiskCache(now); len(disk) > 0 {
			return disk
		}
		return nil
	}

	a.oppCache.mu.Lock()
	a.oppCache.global = &opportunity.Result{}
	a.oppCache.globalCodes = append([]string(nil), codes...)
	a.oppCache.globalAt = time.Now()
	if snap != nil {
		a.oppCache.globalAsOf = snap.AsOf.Format(time.RFC3339)
	}
	a.oppCache.globalErr = ""
	a.oppCache.mu.Unlock()
	saveUniverseDiskCache(codes, time.Now())
	return codes
}

const universeDiskCacheFile = "data/opportunity_universe.json"

type universeDiskCache struct {
	SavedAt time.Time `json:"saved_at"`
	Codes   []string  `json:"codes"`
}

// loadUniverseDiskCache 在服务重启后的盘前/开盘快照失败窗口恢复上一交易日全市场候选池，
// 避免动态池为空时回退到管理员核心小池（历史上开盘池曾塌缩到 14–22 只）。
func loadUniverseDiskCache(now time.Time) []string {
	raw, err := os.ReadFile(universeDiskCacheFile)
	if err != nil {
		return nil
	}
	var rec universeDiskCache
	if err := json.Unmarshal(raw, &rec); err != nil || len(rec.Codes) == 0 {
		return nil
	}
	age := now.Sub(rec.SavedAt)
	if age < 0 || age > 36*time.Hour {
		return nil
	}
	return rec.Codes
}

func saveUniverseDiskCache(codes []string, now time.Time) {
	if len(codes) == 0 {
		return
	}
	raw, err := json.Marshal(universeDiskCache{SavedAt: now, Codes: codes})
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(universeDiskCacheFile), 0o755); err != nil {
		return
	}
	tmp := universeDiskCacheFile + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, universeDiskCacheFile)
}
