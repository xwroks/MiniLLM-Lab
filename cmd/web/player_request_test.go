package main

import (
	"strings"
	"testing"
)

func playerBlock(t *testing.T, start, end string) string {
	t.Helper()
	i := strings.Index(pageHTML, start)
	if i < 0 {
		t.Fatalf("玩家页面脚本缺少起始标记：%q", start)
	}
	j := strings.Index(pageHTML[i:], end)
	if j < 0 {
		t.Fatalf("玩家页面脚本缺少结束标记：%q", end)
	}
	return pageHTML[i : i+j]
}

func TestPlayerAPIGetDedupeTimeoutAndClone(t *testing.T) {
	block := playerBlock(t, "var API_TIMEOUT_MS = 30000;", "/* ==================== 登录 / 创角 ==================== */")
	for _, want := range []string{
		"var API_TIMEOUT_MS = 30000;",
		"var apiInflight = Object.create(null);",
		"function cloneJSON(v){",
		"function cloneApiError(err){",
		"new AbortController()",
		"init.signal = controller.signal;",
		"opts.timeoutMs",
		"Promise.race([req, new Promise(function(_, reject){",
		"if(res.status === 401){ logout(true); throw new Error('登录已过期'); }",
		"if(opts.background) init.plIgnore = true;",
		"var dedupe = method === 'GET' && !opts.body && !opts.noDedupe;",
		"var base = dedupe ? apiInflight[path] : null;",
		"apiInflight[path] = base;",
		"if(apiInflight[path] === base) delete apiInflight[path];",
		"return dedupe ? cloneJSON(js) : js;",
		"if(dedupe) throw cloneApiError(err);",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("api() 缺少去重/超时/克隆实现：%q", want)
		}
	}
	// 401 必须在读取响应体与正常数据返回之前处理，保持原有登出语义。
	if strings.Index(block, "if(res.status === 401){ logout(true); throw new Error('登录已过期'); }") >
		strings.Index(block, "var js = await res.json()") {
		t.Fatal("401 处理必须位于读取响应体之前")
	}
	// 写请求不得去重：去重条件明确限定 GET 且无 body。
	if strings.Contains(block, "apiInflight[path] = base") && !strings.Contains(block, "method === 'GET' && !opts.body") {
		t.Fatal("GET 去重条件必须排除 POST/PUT 等写请求")
	}
}

func TestPlayerLongRunningRequestsKeepExplicitTimeout(t *testing.T) {
	for _, want := range []string{
		"api('/api/interact/ask', {method:'POST', body:{question:q, code:code, history:history}, timeoutMs:120000})",
		"api('/api/interact/forecast', {method:'POST', body:{code:code}, timeoutMs:120000})",
		"api('/api/ai/opportunities' + (force ? '?refresh=1' : ''), {background:true, timeoutMs:120000})",
		"api('/api/preview', {method:'POST', body:{}, timeoutMs:240000})",
		"api('/api/me/run-auto', {method:'POST', body:{}, timeoutMs:240000})",
		"api('/api/news/translate', {method:'POST', body:{title:n.title || '', summary:(S.newsModalArticleData && S.newsModalArticleData.summary) || n.summary || ''}, timeoutMs:120000})",
	} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("长耗时 AI/资讯请求缺少显式超时：%q", want)
		}
	}
}

func TestPlayerEnterAndBundleAvoidDuplicateLedger(t *testing.T) {
	enter := playerBlock(t, "async function enter(){", "/* ==================== 数据加载 ==================== */")
	for _, want := range []string{
		"var bootLoads = [loadEligibility().then(function(){ return loadData(); })];",
		"if(bootScreen !== 'home') bootLoads.push(loadLedger());",
		"await Promise.all(bootLoads);",
		"await loadHomeBundle(false);",
		"var bootJobs = [loadTrades()];",
		"if(bootScreen === 'trade') bootJobs.push(loadWatchlist());",
		"await Promise.all(bootJobs);",
		"startPolling();",
	} {
		if !strings.Contains(enter, want) {
			t.Fatalf("enter() 缺少并行加载或轮询启动：%q", want)
		}
	}
	if strings.Contains(enter, "setInterval(") {
		t.Fatal("enter() 不应再直接注册周期轮询，应统一走 startPolling()")
	}
	if got := strings.Count(enter, "loadLedger()"); got != 1 {
		t.Fatalf("enter() 应只加载一次账本，实际出现 %d 次", got)
	}

	bundle := playerBlock(t, "// 首页才需要的重数据；其它页面刷新时不再全量预取。", "function ensureHomeBundle(){")
	for _, want := range []string{
		"async function loadHomeBundle(ledgerAlreadyLoaded){",
		"var newsJob = loadNews();",
		"api('/api/home', {timeoutMs: 60000})",
		"var failed = applyHomeBundlePayload(bundle);",
		"legacyHomeLoader(key)",
		"if(!ledgerAlreadyLoaded) fallbackJobs.push(loadLedger());",
		"await Promise.all(fallbackJobs.map(",
	} {
		if !strings.Contains(bundle, want) {
			t.Fatalf("loadHomeBundle() 缺少聚合/回退实现：%q", want)
		}
	}
	if strings.Contains(bundle, "var jobs = [loadLedger()") {
		t.Fatal("loadHomeBundle() 不应无条件再次加载账本")
	}
	if strings.Contains(bundle, "var jobs = [loadWatchlist()") {
		t.Fatal("正常路径不应再逐项请求首页数据，只有聚合失败时的显式回退分支")
	}
	ensure := playerBlock(t, "function ensureHomeBundle(){", "// 首页的账本、天梯")
	if !strings.Contains(ensure, "loadHomeBundle();") {
		t.Fatal("从其它页面首次进入首页时应调用 loadHomeBundle() 以按需刷新账本")
	}
}

func TestPlayerHomeBundleAggregateHelpers(t *testing.T) {
	block := playerBlock(t, "var HOME_SECTION_KEYS = ", "// 首页才需要的重数据；其它页面刷新时不再全量预取。")
	for _, want := range []string{
		"var HOME_SECTION_KEYS = ['ledger','watchlist','indexes','rank','tasks','advice','autopilot','trace','trades'];",
		"function applyHomeBundlePayload(bundle){",
		"var errors = bundle.errors || {};",
		"run('ledger', applyLedgerPayload);",
		"run('watchlist', applyWatchlistPayload);",
		"run('indexes', applyIndexesPayload);",
		"run('rank', applyRankPayload);",
		"run('tasks', applyTasksPayload);",
		"run('advice', applyAdvicePayload);",
		"run('autopilot', applyAutopilotPayload);",
		"run('trace', function(list){ applyTracesPayload(list, false); });",
		"run('trades', applyTradesPayload);",
		"function legacyHomeLoader(key){",
		"case 'ledger': return loadLedger();",
		"case 'trades': return loadTrades();",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("首页聚合落地/回退 helper 缺少实现：%q", want)
		}
	}
	// 九个段都应有 apply helper，避免只接聚合却仍只刷新部分 S 字段。
	for _, fn := range []string{
		"function applyWatchlistPayload(",
		"function applyLedgerPayload(",
		"function applyTradesPayload(",
		"function applyIndexesPayload(",
		"function applyRankPayload(",
		"function applyTasksPayload(",
		"function applyAdvicePayload(",
		"function applyAutopilotPayload(",
		"function applyTracesPayload(",
	} {
		if !strings.Contains(pageHTML, fn) {
			t.Fatalf("缺少聚合段落地函数：%s", fn)
		}
	}
}

func TestPlayerRefreshAllParallelizesRequests(t *testing.T) {
	block := playerBlock(t, "async function refreshAll(){", "// 首页才需要的重数据；其它页面刷新时不再全量预取。")
	for _, want := range []string{
		"var klineCode = S.code || (S.data && S.data.quotes ? Object.keys(S.data.quotes)[0] : 'sh600036');",
		"var jobs = [loadLedger(), loadWatchlist(), loadIndexes(), loadRank(), loadTasks(),",
		"loadNews(), loadAdvice(), loadAutopilot(), loadTraces(), loadKline(klineCode), loadTrades()];",
		"await Promise.all(jobs.map(function(p){ return (p && p.catch) ? p.catch(function(){}) : p; }));",
		"renderAssetCurve();",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("refreshAll() 缺少并行请求编排：%q", want)
		}
	}
	if strings.Contains(block, "await loadLedger();") || strings.Contains(block, "await loadTrades();") {
		t.Fatal("refreshAll() 仍存在串行 await 的独立请求")
	}
}

func TestPlayerPollingUsesUnifiedGuard(t *testing.T) {
	poll := playerBlock(t, "// 统一轮询调度：", "async function enter(){")
	for _, want := range []string{
		"var pollers = Object.create(null);",
		"function pollEvery(key, ms, task){",
		"if(pollers[key]) return;",
		"if(document.visibilityState === 'hidden') return;",
		"if(state.running) return;",
		"state.timer = setInterval(tick, ms);",
		"function startPolling(){",
		"if(pollingStarted) return;",
		"pollEvery('newsTick', 1000, newsTick);",
		"pollEvery('data', 20000, function(){ return loadData(true); });",
		"pollEvery('opportunities', 30000,",
		"pollEvery('homeMarket', 60000,",
		"pollEvery('homeData', 60000,",
		"pollEvery('traces', 5000,",
	} {
		if !strings.Contains(poll, want) {
			t.Fatalf("统一轮询保护缺少实现或频率：%q", want)
		}
	}
	for _, old := range []string{
		"setInterval(newsTick, 1000);",
		"setInterval(function(){ if(document.visibilityState !== 'hidden') loadData(true); }, 20000);",
		"setInterval(function(){ if(document.visibilityState !== 'hidden' && (S.screen === 'home' || S.screen === 'trade')) loadAIOpportunities(false); }, 30000);",
		"setInterval(function(){ if(document.visibilityState !== 'hidden' && S.screen === 'home') loadHomeMarket(false); }, 60000);",
		"setInterval(function(){ if(document.visibilityState !== 'hidden' && S.screen === 'home') refreshHomeData(false); }, 60000);",
		"setInterval(function(){ if(document.visibilityState !== 'hidden' && S.screen === 'ai') loadTraces(true); }, 5000);",
	} {
		if strings.Contains(pageHTML, old) {
			t.Fatalf("旧的裸轮询 setInterval 仍未移除：%q", old)
		}
	}
}
