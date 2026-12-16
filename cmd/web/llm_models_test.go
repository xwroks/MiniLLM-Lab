package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aiguling/pkg/config"
)

func multiModelLLMConfig() config.LLMConfig {
	return config.LLMConfig{
		Enabled: true, AllowUserOverride: true, TimeoutSec: 30, DailyBudgetUSD: 5,
		Priority: "llm_first", MaxToolRounds: 4, BudgetSeconds: 60, Retry: 1,
		CircuitBreakFails: 2, CircuitBreakMin: 10, DefaultModelID: "model-a",
		Models: []config.LLMModelConfig{
			{ID: "model-a", Name: "模型 A", Note: "日常决策", Provider: "openai-compat", BaseURL: "https://a.example/v1", APIKey: "secret-a", ModelDeep: "ma", Enabled: true, UserSelectable: true, DailyBudgetUSD: 2},
			{ID: "model-b", Name: "模型 B", Note: "深度分析", Provider: "anthropic", BaseURL: "https://b.example/v1", APIKey: "secret-b", ModelDeep: "mb", Enabled: true, UserSelectable: true},
			{ID: "model-c", Name: "模型 C", Provider: "openai-compat", BaseURL: "https://c.example/v1", APIKey: "secret-c", ModelDeep: "mc", Enabled: false, UserSelectable: true},
		},
	}
}

func TestValidateConfigMultiModelCatalog(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.LLM = multiModelLLMConfig()
	if err := validateConfig(cfg); err != nil {
		t.Fatalf("完整多模型配置应通过: %v", err)
	}
	// 所有启用模型都有独立预算时，平台共享预算可为 0。
	cfg.LLM.DailyBudgetUSD = 0
	cfg.LLM.Models[0].DailyBudgetUSD = 2
	cfg.LLM.Models[1].DailyBudgetUSD = 2
	if err := validateConfig(cfg); err != nil {
		t.Fatalf("独立模型预算是够时共享预算可为 0: %v", err)
	}
	// 未配置独立预算时需要共享预算。
	cfg.LLM.Models[1].DailyBudgetUSD = 0
	if err := validateConfig(cfg); err == nil || !strings.Contains(err.Error(), "共享日预算") {
		t.Fatalf("缺少共享预算应报错: %v", err)
	}
	// 重复 id。
	bad := config.DefaultConfig()
	bad.LLM = multiModelLLMConfig()
	bad.LLM.Models[1].ID = "model-a"
	if err := validateConfig(bad); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("重复模型 id 应报错: %v", err)
	}
	// 启用模型缺字段。
	bad = config.DefaultConfig()
	bad.LLM = multiModelLLMConfig()
	bad.LLM.Models[1].APIKey = ""
	if err := validateConfig(bad); err == nil || !strings.Contains(err.Error(), "API Key") {
		t.Fatalf("启用模型缺 Key 应报错: %v", err)
	}
	bad.LLM.Models[1].APIKey = "******"
	if err := validateConfig(bad); err == nil || !strings.Contains(err.Error(), "API Key") {
		t.Fatalf("修改模型 id 后仅剩掩码 Key 应报错，避免把掩码存为真实密钥: %v", err)
	}
	// 默认模型指向禁用模型。
	bad = config.DefaultConfig()
	bad.LLM = multiModelLLMConfig()
	bad.LLM.DefaultModelID = "model-c"
	if err := validateConfig(bad); err == nil || !strings.Contains(err.Error(), "默认模型") {
		t.Fatalf("默认模型不可指向禁用模型: %v", err)
	}
	// 启用平台但没有任何启用模型。
	bad = config.DefaultConfig()
	bad.LLM = multiModelLLMConfig()
	for i := range bad.LLM.Models {
		bad.LLM.Models[i].Enabled = false
	}
	if err := validateConfig(bad); err == nil || !strings.Contains(err.Error(), "至少启用一个") {
		t.Fatalf("启用平台但无启用模型应报错: %v", err)
	}
	// 模型 id 不能占用 self。
	bad = config.DefaultConfig()
	bad.LLM = multiModelLLMConfig()
	bad.LLM.Models[0].ID = "self"
	if err := validateConfig(bad); err == nil {
		t.Fatal("模型 id=self 应被拒绝")
	}
}

func TestRedactAndMergeModelAPIKeys(t *testing.T) {
	old := config.DefaultConfig()
	old.LLM = multiModelLLMConfig()
	redacted := redactConfig(old)
	for i, m := range redacted.LLM.Models {
		if m.APIKey != "******" {
			t.Fatalf("模型 %d Key 未脱敏: %q", i, m.APIKey)
		}
	}
	old.LLM.APIKey = "legacy-secret"
	redacted.LLM.APIKey = "******"

	next := redacted
	next.LLM.Models = append([]config.LLMModelConfig(nil), redacted.LLM.Models...)
	next.LLM.Models[0].APIKey = "" // 未改动：应保留
	next.LLM.Models[1].APIKey = "new-b"
	next.LLM.Models = append(next.LLM.Models, config.LLMModelConfig{ID: "model-d", Name: "新模型", Enabled: false})
	merged := mergeConfigSecrets(old, next)
	if merged.LLM.Models[0].APIKey != "secret-a" {
		t.Fatalf("未改动模型 Key 未保留: %q", merged.LLM.Models[0].APIKey)
	}
	if merged.LLM.Models[1].APIKey != "new-b" {
		t.Fatalf("新 Key 应覆盖: %q", merged.LLM.Models[1].APIKey)
	}
	if merged.LLM.Models[3].APIKey != "" {
		t.Fatalf("新模型空 Key 不应被伪造: %q", merged.LLM.Models[3].APIKey)
	}

	// 旧版单模型迁移到 legacy 目录项时按旧字段回填 Key。
	legacy := config.DefaultConfig()
	legacy.LLM = config.LLMConfig{Enabled: true, Provider: "openai-compat", BaseURL: "https://old.example/v1", APIKey: "old-secret", ModelDeep: "old-model", DailyBudgetUSD: 1}
	normalized := config.NormalizeLLMForAdmin(legacy)
	normalized = redactConfig(normalized)
	merged = mergeConfigSecrets(legacy, normalized)
	if len(merged.LLM.Models) != 1 || merged.LLM.Models[0].ID != config.LegacyPlatformModelID || merged.LLM.Models[0].APIKey != "old-secret" {
		t.Fatalf("旧版 Key 未回填到 legacy 模型: %+v", merged.LLM.Models)
	}
}

func postMeLLMSelect(t *testing.T, env *homeTestEnv, uid int64, modelID string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"model_id": modelID})
	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/me/llm/select", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
	rec := httptest.NewRecorder()
	env.app.authGuard(env.app.routeAPI("/api/me/llm/select"))(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestMeLLMPlatformSelectionFlow(t *testing.T) {
	env := newHomeTestEnv(t)
	cfg := config.DefaultConfig()
	cfg.LLM = multiModelLLMConfig()
	*env.app.cfg = cfg

	rec := env.do(t, env.u1, http.MethodGet, "/api/me")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/me: %d %s", rec.Code, rec.Body.String())
	}
	var me struct {
		LLM struct {
			Models []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"models"`
			SelectedModelID string `json:"selected_model_id"`
			DefaultModelID  string `json:"default_model_id"`
			PlatformEnabled bool   `json:"platform_enabled"`
		} `json:"llm"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if !me.LLM.PlatformEnabled || me.LLM.DefaultModelID != "model-a" || len(me.LLM.Models) != 2 {
		t.Fatalf("玩家端平台模型 payload 错误: %+v", me.LLM)
	}
	for _, m := range me.LLM.Models {
		if m.ID == "model-c" {
			t.Fatal("禁用模型不得下发玩家端")
		}
	}

	rec, out := postMeLLMSelect(t, env, env.u1, "model-b")
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("选择平台模型失败: %s", rec.Body.String())
	}
	if got := env.db.LoadUserLLM(env.u1); got.SelectedModelID != "model-b" {
		t.Fatalf("模型选择未保存: %+v", got)
	}

	rec, out = postMeLLMSelect(t, env, env.u1, "model-c")
	if rec.Code != http.StatusOK || out["error"] == nil {
		t.Fatalf("不可选模型应被拒绝: %s", rec.Body.String())
	}
	rec, out = postMeLLMSelect(t, env, env.u1, config.LLMSelectionSelf)
	if rec.Code != http.StatusOK || out["error"] == nil || !strings.Contains(out["error"].(string), "我的模型") {
		t.Fatalf("未配置我的模型时选择 self 应被拒绝: %s", rec.Body.String())
	}

	rec, out = postMeLLM(t, env, env.u1, `{"enabled":true,"provider":"openai-compat","base_url":"https://own.example/v1","model_deep":"own-model","api_key":"own-key","daily_budget":3}`)
	if rec.Code != http.StatusOK || out["error"] != nil {
		t.Fatalf("保存我的模型失败: %s", rec.Body.String())
	}
	if got := env.db.LoadUserLLM(env.u1); got.SelectedModelID != config.LLMSelectionSelf {
		t.Fatalf("保存我的模型后应自动选择 self: %+v", got)
	}
	rec, out = postMeLLMSelect(t, env, env.u1, "")
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("切回平台默认失败: %s", rec.Body.String())
	}
	if got := env.db.LoadUserLLM(env.u1); got.SelectedModelID != "" {
		t.Fatalf("平台默认选择未保存: %+v", got)
	}
}
