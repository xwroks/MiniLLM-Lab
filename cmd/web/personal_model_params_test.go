package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestPersonalModelInferenceParamsRoundTrip(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.cfg.LLM.AllowUserOverride = true

	// 旧客户端即使仍提交 max_tokens/temperature/top_p，后端也不再接收或回传。
	rec, out := doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"参数模型","provider":"anthropic","base_url":"https://llm.example/v1","api_key":"k","model_deep":"claude-sonnet-4-5","daily_budget":2,"enabled":true,"reasoning_effort":"high","max_tokens":16384,"temperature":0.6,"top_p":0.9}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("保存带推理强度的模型失败: %s", rec.Body.String())
	}
	llmPayload := out["llm"].(map[string]any)
	pm := llmPayload["personal_models"].([]any)[0].(map[string]any)
	if pm["reasoning_effort"] != "high" {
		t.Fatalf("返回的个人模型推理强度不一致: %+v", pm)
	}
	for _, k := range []string{"max_tokens", "temperature", "top_p"} {
		if _, ok := pm[k]; ok {
			t.Fatalf("返回的个人模型不应再包含 %s: %+v", k, pm)
		}
		if _, ok := llmPayload[k]; ok {
			t.Fatalf("顶层 LLM 载荷不应再包含 %s: %+v", k, llmPayload)
		}
	}
	saved := env.db.ListUserPersonalLLMs(env.u1)
	if len(saved) != 1 || saved[0].ReasoningEffort != "high" || saved[0].MaxTokens != 0 ||
		saved[0].Temperature != nil || saved[0].TopP != nil {
		t.Fatalf("落库推理参数应为仅保留 reasoning_effort: %+v", saved)
	}
	ul := env.db.LoadUserLLMForSelection(env.u1)
	if ul.ReasoningEffort != "high" || ul.MaxTokens != 0 || ul.Temperature != nil || ul.TopP != nil {
		t.Fatalf("运行时快照应为仅继承推理强度: %+v", ul)
	}

	// 编辑时清空推理强度应回到默认。
	id := int64(saved[0].ID)
	rec, out = doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"id":`+jsonInt(id)+`,"name":"参数模型","provider":"anthropic","base_url":"https://llm.example/v1","model_deep":"claude-sonnet-4-5","daily_budget":2,"enabled":true,"reasoning_effort":""}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("清空推理强度保存失败: %s", rec.Body.String())
	}
	cleared := env.db.ListUserPersonalLLMs(env.u1)[0]
	if cleared.ReasoningEffort != "" {
		t.Fatalf("清空后推理强度应回到默认: %+v", cleared)
	}
	if !cleared.HasKey {
		t.Fatalf("更新时未传 Key 应保留原 Key")
	}

	bad := `{"name":"坏参数","provider":"anthropic","base_url":"https://llm.example/v1","api_key":"k","model_deep":"d","daily_budget":2,"enabled":true,"reasoning_effort":"max"}`
	rec, out = doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal", bad)
	if out["error"] == nil {
		t.Fatalf("非法推理强度应拒绝: %s -> %s", bad, rec.Body.String())
	}
}

func TestLLMModelFormHasOnlyReasoningControl(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		`id="llmReasoning"`, `推理强度`, `reasoning_effort: reasoning`,
		`id="llmReasoningHint"`, `llmReasoningRenderSelect`, `var LLM_REASONING_PROFILES`,
		`按大模型自身默认值执行`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("玩家端模型表单缺少推理强度控件/说明 %q", want)
		}
	}
	for _, gone := range []string{
		`<select class="input" id="llmReasoning"><option value="low">`,
		`value="high" selected`, `高（最高·默认）`,
		`id="llmMaxTokens"`, `id="llmTemperature"`, `id="llmTopP"`,
		`最大输出 Token`, `温度（Temperature）`, `Top P</label>`,
		`max_tokens: maxTokens`, `temperature: temperature`, `top_p: topP`,
	} {
		if strings.Contains(html, gone) {
			t.Errorf("玩家端模型表单仍残留固定档位/已移除参数 %q", gone)
		}
	}
}
