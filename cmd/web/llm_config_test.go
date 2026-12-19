package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aiguling/pkg/config"
)

func postMeLLM(t *testing.T, env *homeTestEnv, uid int64, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/me/llm", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
	rec := httptest.NewRecorder()
	env.app.authGuard(env.app.routeAPI("/api/me/llm"))(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestPlayerLLMPageContainsNoHardcodedModelConfig(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, forbidden := range []string{
		`placeholder="gpt-4o / deepseek-chat"`,
		`placeholder="https://api.openai.com/v1"`,
		`placeholder="sk-..."`,
		`llm.provider || 'openai-compat'`,
		`llm.daily_budget || 1`,
		`web_search !== false`,
		`id="llmBudget" value="1"`,
		`'*'.repeat(64)`,
		`model_light`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("玩家端代码仍写死大模型配置/默认值: %q", forbidden)
		}
	}
	for _, want := range []string{
		`<select class="input" id="llmProvider"><option value="">请选择接口协议</option>`,
		`id="llmModel" placeholder="请输入模型名称"`,
		`id="llmBase" placeholder="请输入接口 Base URL"`,
		`id="llmBudget" placeholder="请输入每日预算"`,
		`id="llmKey" type="password" autocomplete="off" placeholder="请输入 API Key"`,
		`<input class="ui-check" type="checkbox" id="llmWeb">`,
		`$('llmProvider').value = llm.provider || '';`,
		`$('llmBudget').value = llm.daily_budget > 0 ? llm.daily_budget : '';`,
		`$('llmWeb').checked = llm.web_search === true;`,
		`id="llmChoice"`,
		`id="llmModelCount"`, `id="llmPendingHint"`,
		`id="llmActiveStatus"`,
		`id="llmTabSelect"`, `id="llmTabAdd"`, `function llmTab(which){`,
		`onclick="llmTab('add')">大模型管理</button>`,
		`<span class="dot"></span>大模型管理</h3>`,
		`id="llmSelectBlock"`, `id="llmAddBlock"`, `id="llmOwnSelect"`,
		`id="llmFormTitle"`, `id="llmCancelEdit"`, `id="llmOwnNew"`, `id="llmOwnDelete"`,
		`id="llmName"`,
		`function renderLLM(llm){`,
		`function onLLMChoiceChange(){`,
		`function renderLLMPersonal(llm){`,
		`function renderLLMOwnOptions(llm){`,
		`function onLLMOwnSelect(value){`,
		`function editLLM(id){`,
		`async function saveLLMChoice(){`,
		`async function deleteLLM(){`,
		`/api/me/llm/personal`,
		`/api/me/llm/select`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("玩家端大模型配置页缺少显式输入/无预置校验: %q", want)
		}
	}
}

func TestMeLLMRequiresExplicitInputAndPreservesSavedKey(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.cfg.LLM.AllowUserOverride = true

	// 未配置时不得出现内置服务商/模型/预算/联网默认值。
	rec := env.do(t, env.u1, http.MethodGet, "/api/me")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/me: %d %s", rec.Code, rec.Body.String())
	}
	var me struct {
		LLM map[string]any `json:"llm"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me.LLM["provider"] != "" || me.LLM["model_deep"] != "" || me.LLM["daily_budget"] != float64(0) || me.LLM["web_search"] != false {
		t.Fatalf("新用户模型配置不应有默认值: %+v", me.LLM)
	}
	if _, ok := me.LLM["model_light"]; ok {
		t.Fatalf("响应不应再暴露未使用的 model_light 配置: %+v", me.LLM)
	}

	// 缺少接口协议。
	rec, out := postMeLLM(t, env, env.u1, `{"enabled":true,"base_url":"https://llm.example/v1","model_deep":"my-model","api_key":"my-key","daily_budget":2}`)
	if rec.Code != http.StatusOK || out["error"] == nil || !strings.Contains(out["error"].(string), "接口协议") {
		t.Fatalf("缺少协议应被拒绝: %s", rec.Body.String())
	}
	// 缺少预算（不得由后端补 1）。
	rec, out = postMeLLM(t, env, env.u1, `{"enabled":true,"provider":"openai-compat","base_url":"https://llm.example/v1","model_deep":"my-model","api_key":"my-key"}`)
	if rec.Code != http.StatusOK || out["error"] == nil || !strings.Contains(out["error"].(string), "每日预算") {
		t.Fatalf("缺少预算应被拒绝: %s", rec.Body.String())
	}
	// 缺少 API Key。
	rec, out = postMeLLM(t, env, env.u1, `{"enabled":true,"provider":"openai-compat","base_url":"https://llm.example/v1","model_deep":"my-model","daily_budget":2}`)
	if rec.Code != http.StatusOK || out["error"] == nil || !strings.Contains(out["error"].(string), "API Key") {
		t.Fatalf("缺少 API Key 应被拒绝: %s", rec.Body.String())
	}
	if got := env.db.LoadUserLLM(env.u1); got.Enabled || got.Provider != "" || got.HasKey {
		t.Fatalf("被拒绝的请求不得落库: %+v", got)
	}

	// 完整输入后保存到用户配置存储。
	rec, out = postMeLLM(t, env, env.u1, `{"enabled":true,"provider":"openai-compat","base_url":"https://llm.example/v1/","model_deep":"my-model","api_key":"my-key","daily_budget":2.5,"web_search":true}`)
	if rec.Code != http.StatusOK || out["ok"] != true || out["has_key"] != true {
		t.Fatalf("保存模型配置失败: %s", rec.Body.String())
	}
	got := env.db.LoadUserLLM(env.u1)
	if !got.Enabled || got.Provider != "openai-compat" || got.BaseURL != "https://llm.example/v1" ||
		got.ModelDeep != "my-model" || got.DailyBudget != 2.5 || !got.WebSearch || got.APIKey != "my-key" {
		t.Fatalf("保存后的模型配置不符: %+v", got)
	}

	// 留空 API Key 再次保存应保留旧 Key，只更新页面输入的其他字段。
	rec, out = postMeLLM(t, env, env.u1, `{"enabled":true,"provider":"anthropic","base_url":"https://llm.example/v2","model_deep":"my-model-2","daily_budget":3,"web_search":false}`)
	if rec.Code != http.StatusOK || out["ok"] != true || out["has_key"] != true {
		t.Fatalf("留空 Key 更新失败: %s", rec.Body.String())
	}
	got = env.db.LoadUserLLM(env.u1)
	if got.Provider != "anthropic" || got.BaseURL != "https://llm.example/v2" || got.ModelDeep != "my-model-2" ||
		got.DailyBudget != 3 || got.WebSearch || got.APIKey != "my-key" {
		t.Fatalf("留空 Key 时旧 Key 或字段更新错误: %+v", got)
	}
}

func TestValidateConfigLLMExplicitValues(t *testing.T) {
	// 未启用且未开放自接：零值配置合法（表示未配置，不注入默认值）。
	if err := validateConfig(config.DefaultConfig()); err != nil {
		t.Fatalf("默认零值 LLM 配置不应报错: %v", err)
	}
	// 启用但未填完整：拒绝。
	enabled := config.DefaultConfig()
	enabled.LLM = config.LLMConfig{Enabled: true}
	if err := validateConfig(enabled); err == nil || !strings.Contains(err.Error(), "接口协议") {
		t.Fatalf("启用 LLM 缺少配置应报错: %v", err)
	}
	// 启用且全部显式填写：通过。
	enabled.LLM = config.LLMConfig{
		Enabled: true, Provider: "openai-compat", BaseURL: "https://llm.example/v1",
		APIKey: "saved-key", ModelDeep: "saved-model", TimeoutSec: 60, DailyBudgetUSD: 5,
		Priority: "llm_first", MaxToolRounds: 6, BudgetSeconds: 90, Retry: 1,
		CircuitBreakFails: 3, CircuitBreakMin: 30,
	}
	if err := validateConfig(enabled); err != nil {
		t.Fatalf("完整显式配置应通过: %v", err)
	}
	// 启用熔断但冷却为 0：拒绝。
	badCircuit := enabled
	badCircuit.LLM.CircuitBreakMin = 0
	if err := validateConfig(badCircuit); err == nil || !strings.Contains(err.Error(), "冷却") {
		t.Fatalf("熔断冷却缺失应报错: %v", err)
	}
	// 开放会员自接时也必须显式提供全局运行参数。
	override := config.DefaultConfig()
	override.LLM.AllowUserOverride = true
	if err := validateConfig(override); err == nil {
		t.Fatal("开放会员自接但缺少超时/轮次/优先应报错")
	}
	override.LLM.TimeoutSec = 45
	override.LLM.MaxToolRounds = 5
	override.LLM.Priority = "rule_only"
	if err := validateConfig(override); err != nil {
		t.Fatalf("开放会员自接的完整运行参数应通过: %v", err)
	}
}

func TestAdminConfigPageExposesAllLLMFields(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`p:'llm.enabled'`, `p:'llm.timeout_sec'`, `p:'llm.daily_budget_usd'`,
		`p:'llm.allow_user_override'`, `p:'llm.budget_seconds'`, `p:'llm.retry'`,
		`p:'llm.circuit_break_fails'`, `p:'llm.circuit_break_min'`,
		`p:'llm.evolve_enabled'`, `p:'llm.evolve_time'`, `p:'llm.priority'`, `p:'llm.max_tool_rounds'`,
		`id="sysCfgLLMModels"`, `id="sysCfgLLMDefault"`, `id="sysCfgLLMAddModel"`,
		`data-llm-field="provider"`, `data-llm-field="base_url"`, `data-llm-field="api_key"`,
		`data-llm-field="model_deep"`, `data-llm-field="enabled"`, `data-llm-field="user_selectable"`,
		`data-llm-field="daily_budget_usd"`, `function sysCfgReadLLMModels(d)`,
		`function openLLMConfig()`, `id="aiLLMSummary"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("配置页缺少大模型配置项/说明: %q", want)
		}
	}
	for _, forbidden := range []string{
		`p:'llm.provider'`, `p:'llm.base_url'`, `p:'llm.api_key'`, `p:'llm.model_deep'`,
		`p:'llm.model_light'`, `p:'llm.decision_max_delta'`,
		`p:'llm.evolve_window_days'`, `p:'llm.evolve_val_days'`, `p:'llm.min_improve_pct'`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("配置页仍暴露已移除/无作用的大模型字段: %q", forbidden)
		}
	}
}
