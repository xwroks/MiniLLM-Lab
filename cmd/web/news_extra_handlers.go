package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/news"
	"aiguling/pkg/store"
)

// handleNewsExtra 提供正文、已读、翻译与推荐/事件/频道接口。
func (a *app) handleNewsExtra(w http.ResponseWriter, r *http.Request) {
	if v, ok := r.Context().Value(ctxKeyApp{}).(*app); ok && v != nil {
		a = v
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/news/")
	switch path {
	case "article":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			writeJSON(w, map[string]any{"error": "请求方法不支持"})
			return
		}
		a.newsArticle(w, r)
	case "read":
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			writeJSON(w, map[string]any{"error": "请求方法不支持"})
			return
		}
		a.newsMarkRead(w, r)
	case "reads":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			writeJSON(w, map[string]any{"error": "请求方法不支持"})
			return
		}
		reads := a.db.NewsReads(a.uid)
		keys := make([]string, 0, len(reads))
		for k := range reads {
			keys = append(keys, k)
		}
		writeJSON(w, map[string]any{"items": keys, "count": len(keys)})
	case "translate":
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			writeJSON(w, map[string]any{"error": "请求方法不支持"})
			return
		}
		a.newsTranslate(w, r)
	case "extras":
		feed := a.newsSnapshot(r.Context(), false)
		feed = filterNewsForScope(feed, a.scope)
		feed = news.Recalculate(feed)
		feed = news.Decorate(feed, a.effectiveWatchlist(a.uid), a.db.NewsReads(a.uid), "reliable", true, false)
		writeJSON(w, map[string]any{"events": feed.Events, "channels": feed.Channels, "recommended": feed.Recommended})
	default:
		w.WriteHeader(http.StatusNotFound)
		writeJSON(w, map[string]any{"error": "资讯接口不存在"})
	}
}

func (a *app) findNewsItem(key, rawURL string) (model.NewsItem, bool) {
	key, rawURL = strings.TrimSpace(key), strings.TrimSpace(rawURL)
	feed := a.newsSnapshot(context.Background(), false)
	for _, it := range feed.Items {
		if key != "" && news.ItemKey(it) == key {
			return it, true
		}
		if rawURL != "" && it.URL == rawURL {
			return it, true
		}
	}
	return model.NewsItem{}, false
}

func (a *app) newsItemAllowed(it model.NewsItem) bool {
	if len(it.RelatedStocks) == 0 || a.scope == nil {
		return true
	}
	for _, s := range it.RelatedStocks {
		if a.scope.AllowsStock(s.Code, s.Name) {
			return true
		}
	}
	return false
}

func (a *app) newsArticle(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.URL.Query().Get("key"))
	rawURL := strings.TrimSpace(r.URL.Query().Get("url"))
	it, ok := a.findNewsItem(key, rawURL)
	if !ok {
		writeJSON(w, map[string]any{"ok": false, "error": "资讯条目不存在，可能已过期"})
		return
	}
	if !a.newsItemAllowed(it) {
		writeJSON(w, map[string]any{"ok": false, "error": "该资讯关联股票不在当前交易资格范围"})
		return
	}
	key = news.ItemKey(it)
	if cached, ok := a.db.GetNewsArticle(key); ok && cached.URL == it.URL {
		writeJSON(w, map[string]any{"ok": true, "article": cached, "cached": true})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	art, err := news.FetchArticle(ctx, it.URL, it.Title)
	if err != nil {
		// 抓取失败时仍返回列表摘要，不阻断阅读；明确标记降级。
		writeJSON(w, map[string]any{"ok": true, "article": store.NewsArticle{
			Key: key, URL: it.URL, Title: it.Title, Body: it.Summary, Summary: it.Summary,
			Lang: it.Lang, Source: it.Source, FetchedAt: time.Now().Format("2006-01-02 15:04:05"),
		}, "degraded": true, "warning": err.Error()})
		return
	}
	art.Key, art.Source = key, it.Source
	_ = a.db.SaveNewsArticle(store.NewsArticle{
		Key: art.Key, URL: art.URL, Title: art.Title, Body: art.Body, Summary: art.Summary,
		Lang: art.Lang, Source: art.Source, FetchedAt: art.FetchedAt,
	})
	writeJSON(w, map[string]any{"ok": true, "article": art})
}

func (a *app) newsMarkRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key  string   `json:"key"`
		Keys []string `json:"keys"`
		Read *bool    `json:"read"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	read := true
	if req.Read != nil {
		read = *req.Read
	}
	if strings.TrimSpace(req.Key) != "" {
		req.Keys = append(req.Keys, req.Key)
	}
	for _, k := range req.Keys {
		if err := a.db.MarkNewsRead(a.uid, k, read); err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
	}
	writeJSON(w, map[string]any{"ok": true, "read": read, "count": len(req.Keys)})
}

func (a *app) newsTranslate(w http.ResponseWriter, r *http.Request) {
	if !newsTranslateLimiter.allow(a.uid, 10*time.Second) {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]any{"error": "翻译请求过于频繁，请稍后再试", "code": 429})
		return
	}
	var req struct {
		Title   string `json:"title"`
		Summary string `json:"summary"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeJSON(w, map[string]any{"error": "参数错误"})
		return
	}
	req.Title, req.Summary = strings.TrimSpace(req.Title), strings.TrimSpace(req.Summary)
	if req.Title == "" && req.Summary == "" {
		writeJSON(w, map[string]any{"error": "缺少翻译文本"})
		return
	}
	// 控制单次翻译输入，避免把长文/异常报文直接送入模型。
	if rs := []rune(req.Title); len(rs) > 240 {
		req.Title = string(rs[:240])
	}
	if rs := []rune(req.Summary); len(rs) > 3000 {
		req.Summary = string(rs[:3000])
	}
	engine, title, summary, warn := a.translateNews(req.Title, req.Summary)
	writeJSON(w, map[string]any{"ok": true, "engine": engine, "title": title, "summary": summary, "warning": warn})
}

func (a *app) translateNews(title, summary string) (string, string, string, string) {
	cfg := a.config()
	if cfg.LLM.Enabled && strings.TrimSpace(cfg.LLM.BaseURL) != "" && strings.TrimSpace(cfg.LLM.APIKey) != "" && strings.TrimSpace(cfg.LLM.ModelDeep) != "" {
		var budget *llm.Budget
		if a.mgr != nil {
			budget = a.mgr.PlatformBudget()
		}
		client := llm.NewClient(cfg.LLM.Provider, cfg.LLM.BaseURL, cfg.LLM.APIKey, cfg.LLM.ModelDeep, 8, budget)
		prompt := "把下面的财经资讯翻译成简体中文，保留专有名词、数字和股票代码，只输出 JSON：{\"title\":\"...\",\"summary\":\"...\"}。\n标题：" + title + "\n摘要：" + summary
		out, err := client.ChatCompletion("你是严谨的财经资讯翻译，不添加原文没有的事实。", prompt)
		if err == nil {
			var parsed struct{ Title, Summary string }
			if json.Unmarshal([]byte(strings.Trim(out, " \n`")), &parsed) == nil && parsed.Title != "" {
				return "llm", parsed.Title, parsed.Summary, ""
			}
		}
		return "glossary", news.TranslateGlossary(title), news.TranslateGlossary(summary), "大模型翻译暂不可用，已降级为财经术语翻译"
	}
	return "glossary", news.TranslateGlossary(title), news.TranslateGlossary(summary), "平台未配置大模型，当前为财经术语降级翻译"
}
