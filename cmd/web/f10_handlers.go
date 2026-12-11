package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// F10 资料的缓存分区。行情类按日刷新，公司概况变动极慢，可以放长。
const (
	f10KindFinancial = "financial"
	f10KindHolders   = "holders"
	f10KindHolderCnt = "holder_count"
	f10KindOrg       = "org"
	f10KindMainOp    = "main_op"
)

var f10TTL = map[string]time.Duration{
	f10KindFinancial: 12 * time.Hour,
	f10KindHolders:   12 * time.Hour,
	f10KindHolderCnt: 12 * time.Hour,
	f10KindOrg:       7 * 24 * time.Hour,
	f10KindMainOp:    24 * time.Hour,
}

// handleMarketF10 返回一只股票的 F10 资料：财务、十大股东、股东户数、公司概况、主营构成。
// 每个分区独立缓存、独立降级：某一块拿不到不影响其他块，过期缓存优先于报错。
func (a *app) handleMarketF10(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("code"))
	if raw == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "缺少 code"})
		return
	}
	code := normalizeCode(raw)
	if len(code) != 8 || !digitsOnly(code[2:]) {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]any{"error": "code 格式不合法"})
		return
	}
	if a.f10 == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, map[string]any{"error": "F10 数据源未初始化"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	// 同一标的串行加载，避免多标签页同时点开时并发穿透到东财。
	mu := a.f10Lock(code)
	mu.Lock()
	defer mu.Unlock()

	out := map[string]any{"code": code}
	errs := map[string]string{}
	loaders := a.f10Loaders()

	for kind, load := range loaders {
		if entry, ok := a.db.GetF10(code, kind); ok && time.Since(entry.FetchedAt) < f10TTL[kind] {
			var v any
			if err := json.Unmarshal(entry.Payload, &v); err == nil {
				out[kind] = v
				continue
			}
		}

		v, err := load(ctx, code)
		if err != nil {
			// 过期缓存兜底：宁可给旧资料，也不让整块空白。
			if entry, ok := a.db.GetF10(code, kind); ok {
				var prev any
				if json.Unmarshal(entry.Payload, &prev) == nil {
					out[kind] = prev
					errs[kind] = "使用过期缓存: " + err.Error()
					continue
				}
			}
			errs[kind] = err.Error()
			continue
		}
		if b, mErr := json.Marshal(v); mErr == nil {
			_ = a.db.PutF10(code, kind, b, time.Now())
		}
		out[kind] = v
	}

	if len(errs) > 0 {
		out["errors"] = errs
		out["partial"] = true
	}
	writeJSON(w, out)
}

// f10Loaders 返回各分区的取数函数。
func (a *app) f10Loaders() map[string]func(context.Context, string) (any, error) {
	return map[string]func(context.Context, string) (any, error){
		f10KindFinancial: func(ctx context.Context, code string) (any, error) {
			return a.f10.Financial(ctx, code, 4)
		},
		f10KindHolders: func(ctx context.Context, code string) (any, error) {
			return a.f10.TopHolders(ctx, code)
		},
		f10KindHolderCnt: func(ctx context.Context, code string) (any, error) {
			return a.f10.HolderCount(ctx, code)
		},
		f10KindOrg: func(ctx context.Context, code string) (any, error) {
			return a.f10.OrgInfo(ctx, code)
		},
		f10KindMainOp: func(ctx context.Context, code string) (any, error) {
			return a.f10.MainOp(ctx, code)
		},
	}
}

// f10Lock 取某只股票的加载锁，保证同标的串行。
func (a *app) f10Lock(code string) *sync.Mutex {
	if a.f10Mu == nil {
		a.f10Mu = &sync.Map{}
	}
	v, _ := a.f10Mu.LoadOrStore(code, &sync.Mutex{})
	return v.(*sync.Mutex)
}

func digitsOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
