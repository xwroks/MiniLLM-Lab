package main

import (
	"net/http"
	"strings"
	"testing"

	"aiguling/pkg/config"
)

func TestReasoningProfilesInjectedIntoBothPages(t *testing.T) {
	for name, tpl := range map[string]string{"玩家端": pageHTML, "管理端": adminPageHTML} {
		html := renderPageTemplate(tpl)
		for _, want := range []string{
			`var LLM_REASONING_PROFILES`,
			`"minimax-m4"`, `"output_config.effort"`, `"xhigh"`, `"none"`,
			`function llmReasoningSpecFor(`, `function llmReasoningRenderSelect(`,
		} {
			if !strings.Contains(html, want) {
				t.Fatalf("%s 缺少按模型识别的推理强度配置 %q", name, want)
			}
		}
		if strings.Contains(html, "{{LLM_REASONING_JS}}") {
			t.Fatalf("%s 未替换 {{LLM_REASONING_JS}}", name)
		}
	}
	admin := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`data-llm-field="reasoning_effort"`, `sysCfgLLMReasoningChanged(this)`,
		`reasoning_effort:text('reasoning_effort')`,
	} {
		if !strings.Contains(admin, want) {
			t.Fatalf("管理端平台模型配置缺少推理强度下拉 %q", want)
		}
	}
}

func TestPlatformModelReasoningEffortValidation(t *testing.T) {
	valid := config.DefaultConfig()
	valid.LLM = multiModelLLMConfig()
	valid.LLM.Models[0].ModelDeep = "deepseek-v4-pro"
	valid.LLM.Models[0].ReasoningEffort = "max"
	if err := validateConfig(valid); err != nil {
		t.Fatalf("平台模型合法推理强度应通过: %v", err)
	}
	bad := config.DefaultConfig()
	bad.LLM = multiModelLLMConfig()
	bad.LLM.Models[0].ModelDeep = "deepseek-v4-pro"
	bad.LLM.Models[0].ReasoningEffort = "medium"
	if err := validateConfig(bad); err == nil || !strings.Contains(err.Error(), "推理强度") {
		t.Fatalf("平台模型非法推理强度应拒绝: %v", err)
	}
}

func TestPersonalModelReasoningEffortPerModel(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.cfg.LLM.AllowUserOverride = true

	rec, out := doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"DS","provider":"openai-compat","base_url":"https://llm.example/v1","api_key":"k","model_deep":"deepseek-v4-pro","daily_budget":2,"enabled":true,"reasoning_effort":"none"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("DeepSeek none 档应允许: %s", rec.Body.String())
	}
	rec, out = doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"DS2","provider":"openai-compat","base_url":"https://llm.example/v1","api_key":"k","model_deep":"deepseek-v4-pro","daily_budget":2,"enabled":true,"reasoning_effort":"medium"}`)
	if out["error"] == nil || !strings.Contains(out["error"].(string), "推理强度") {
		t.Fatalf("DeepSeek 不支持 medium 应拒绝: %s", rec.Body.String())
	}
	rec, out = doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"GPT","provider":"openai-compat","base_url":"https://llm.example/v1","api_key":"k","model_deep":"gpt-5.2","daily_budget":2,"enabled":true,"reasoning_effort":"xhigh"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("GPT-5.2 xhigh 档应允许: %s", rec.Body.String())
	}
}
