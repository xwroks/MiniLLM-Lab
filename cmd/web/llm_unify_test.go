package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"aiguling/pkg/config"
)

// TestAdminAndUserModelValidationShareRules 验证管理端平台模型与用户端自建模型使用同一套连接字段校验。
func TestAdminAndUserModelValidationShareRules(t *testing.T) {
	valid := config.LLMModelConfig{
		ID: "model-a", Name: "模型 A", Provider: "openai-compat",
		BaseURL: "https://llm.example/v1", APIKey: "saved-key", ModelDeep: "model-a",
		Enabled: true, UserSelectable: true,
	}
	if err := validateEnabledLLMModel(valid); err != nil {
		t.Fatalf("完整平台模型应通过: %v", err)
	}
	if err := validatePersonalLLMModel(valid.Provider, valid.BaseURL, valid.APIKey, valid.ModelDeep, 2, true); err != nil {
		t.Fatalf("完整自建模型应通过: %v", err)
	}
	for _, tc := range []struct {
		name string
		m    config.LLMModelConfig
		want string
	}{
		{"缺少协议", config.LLMModelConfig{ID: "a", BaseURL: "https://llm.example/v1", APIKey: "k", ModelDeep: "m", Enabled: true}, "接口协议"},
		{"缺少地址", config.LLMModelConfig{ID: "a", Provider: "openai-compat", APIKey: "k", ModelDeep: "m", Enabled: true}, "Base URL"},
		{"内网地址", config.LLMModelConfig{ID: "a", Provider: "openai-compat", BaseURL: "http://127.0.0.1:1/v1", APIKey: "k", ModelDeep: "m", Enabled: true}, "Base URL"},
		{"缺少 Key", config.LLMModelConfig{ID: "a", Provider: "openai-compat", BaseURL: "https://llm.example/v1", ModelDeep: "m", Enabled: true}, "API Key"},
		{"掩码 Key", config.LLMModelConfig{ID: "a", Provider: "openai-compat", BaseURL: "https://llm.example/v1", APIKey: "******", ModelDeep: "m", Enabled: true}, "API Key"},
		{"缺少模型名", config.LLMModelConfig{ID: "a", Provider: "openai-compat", BaseURL: "https://llm.example/v1", APIKey: "k", Enabled: true}, "模型名称"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			adminErr := validateEnabledLLMModel(tc.m)
			userErr := validatePersonalLLMModel(tc.m.Provider, tc.m.BaseURL, tc.m.APIKey, tc.m.ModelDeep, 2, true)
			if adminErr == nil || !strings.Contains(adminErr.Error(), tc.want) {
				t.Fatalf("管理端应拒绝并提示 %q，得到: %v", tc.want, adminErr)
			}
			if userErr == nil || !strings.Contains(userErr.Error(), tc.want) {
				t.Fatalf("用户端应共用同一规则并提示 %q，得到: %v", tc.want, userErr)
			}
		})
	}
	// 自建模型额外要求独立日预算；平台模型可复用共享预算（由 validateLLMConfig 校验）。
	if err := validatePersonalLLMModel(valid.Provider, valid.BaseURL, valid.APIKey, valid.ModelDeep, 0, true); err == nil || !strings.Contains(err.Error(), "每日预算") {
		t.Fatalf("自建模型缺少独立预算应拒绝: %v", err)
	}
}

type llmTestReply struct {
	title, summary string
}

// mockLLMServer 模拟 OpenAI 兼容端点，记录命中的请求，返回固定翻译 JSON。
func mockLLMServer(t *testing.T, reply llmTestReply) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	content := fmt.Sprintf(`{"title":%q,"summary":%q}`, reply.title, reply.summary)
	payload := fmt.Sprintf(`{"choices":[{"message":{"content":%q}}]}`, content)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func postNewsTranslate(t *testing.T, env *homeTestEnv, title, summary string) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"title": title, "summary": summary})
	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/news/translate", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(env.u1)})
	rec := httptest.NewRecorder()
	env.app.authGuard(http.HandlerFunc(env.app.handleNewsExtra))(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("translate status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode translate response: %v (%s)", err, rec.Body.String())
	}
	return out
}

// TestNewsTranslateUsesSameResolvedLLMAsAIDecisions 验证资讯翻译不再绕过统一解析：
// 管理员配置的平台模型目录与玩家选择的平台/自建模型，都通过 loop.ResolveLLM 得到的同一客户端调用。
func TestNewsTranslateUsesSameResolvedLLMAsAIDecisions(t *testing.T) {
	t.Setenv("AIGULING_ALLOW_PRIVATE_EGRESS", "1")
	t.Cleanup(func() { config.SetGlobal(config.DefaultConfig()) })

	t.Run("个人模型", func(t *testing.T) {
		platformSrv, platformHits := mockLLMServer(t, llmTestReply{title: "平台不该被调用", summary: "x"})
		personalSrv, personalHits := mockLLMServer(t, llmTestReply{title: "译题", summary: "译摘"})
		env := newHomeTestEnv(t)
		cfg := config.DefaultConfig()
		cfg.LLM = config.LLMConfig{
			Enabled: true, AllowUserOverride: true, TimeoutSec: 10, DailyBudgetUSD: 5,
			Priority: "llm_first", MaxToolRounds: 2, BudgetSeconds: 30, DefaultModelID: "model-a",
			Models: []config.LLMModelConfig{{
				ID: "model-a", Name: "平台 A", Provider: "openai-compat", BaseURL: platformSrv.URL,
				APIKey: "platform-key", ModelDeep: "pa", Enabled: true, UserSelectable: true, DailyBudgetUSD: 2,
			}},
		}
		env.app.applyRuntimeConfig(cfg)
		rec, out := doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
			fmt.Sprintf(`{"name":"我的模型","provider":"openai-compat","base_url":%q,"api_key":"personal-key","model_deep":"pm","daily_budget":2,"enabled":true}`, personalSrv.URL))
		if rec.Code != http.StatusOK || out["ok"] != true {
			t.Fatalf("保存个人模型失败: %s", rec.Body.String())
		}
		newsTranslateLimiter.reset(env.u1)
		got := postNewsTranslate(t, env, "Apple beats estimates", "Apple revenue rose")
		if got["engine"] != "llm" || got["title"] != "译题" || got["summary"] != "译摘" {
			t.Fatalf("翻译未使用已解析模型: %+v", got)
		}
		if atomic.LoadInt32(personalHits) != 1 || atomic.LoadInt32(platformHits) != 0 {
			t.Fatalf("应只命中用户当前选择的个人模型: personal=%d platform=%d", atomic.LoadInt32(personalHits), atomic.LoadInt32(platformHits))
		}
	})

	t.Run("平台模型选择", func(t *testing.T) {
		srvA, hitsA := mockLLMServer(t, llmTestReply{title: "A", summary: "A"})
		srvB, hitsB := mockLLMServer(t, llmTestReply{title: "B 译题", summary: "B 译摘"})
		env := newHomeTestEnv(t)
		cfg := config.DefaultConfig()
		cfg.LLM = config.LLMConfig{
			Enabled: true, AllowUserOverride: false, TimeoutSec: 10, DailyBudgetUSD: 5,
			Priority: "llm_first", MaxToolRounds: 2, BudgetSeconds: 30, DefaultModelID: "model-a",
			Models: []config.LLMModelConfig{
				{ID: "model-a", Name: "平台 A", Provider: "openai-compat", BaseURL: srvA.URL, APIKey: "key-a", ModelDeep: "pa", Enabled: true, UserSelectable: true, DailyBudgetUSD: 2},
				{ID: "model-b", Name: "平台 B", Provider: "openai-compat", BaseURL: srvB.URL, APIKey: "key-b", ModelDeep: "pb", Enabled: true, UserSelectable: true, DailyBudgetUSD: 2},
			},
		}
		env.app.applyRuntimeConfig(cfg)
		rec, out := doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/select", `{"model_id":"model-b"}`)
		if rec.Code != http.StatusOK || out["ok"] != true {
			t.Fatalf("选择平台模型失败: %s", rec.Body.String())
		}
		newsTranslateLimiter.reset(env.u1)
		got := postNewsTranslate(t, env, "Apple beats estimates", "Apple revenue rose")
		if got["engine"] != "llm" || got["title"] != "B 译题" || got["summary"] != "B 译摘" {
			t.Fatalf("翻译未使用玩家选择的平台模型: %+v", got)
		}
		if atomic.LoadInt32(hitsB) != 1 || atomic.LoadInt32(hitsA) != 0 {
			t.Fatalf("应只命中玩家选择的平台模型 B: b=%d a=%d", atomic.LoadInt32(hitsB), atomic.LoadInt32(hitsA))
		}
	})
}
