package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func doJSON(t *testing.T, env *homeTestEnv, uid int64, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, "http://example.test"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
	rec := httptest.NewRecorder()
	routePath := strings.SplitN(path, "?", 2)[0]
	env.app.authGuard(http.HandlerFunc(env.app.routeAPI(routePath)))(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestUserCanSaveMultiplePersonalModelsAndSelectOne(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.cfg.LLM.AllowUserOverride = true

	rec, out := doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"模型一","provider":"openai-compat","base_url":"https://llm.example/v1","api_key":"key-1","model_deep":"deep-1","daily_budget":2,"enabled":true}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("新增第一个模型失败: %s", rec.Body.String())
	}
	llm1 := out["llm"].(map[string]any)
	if len(llm1["personal_models"].([]any)) != 1 || !strings.HasPrefix(llm1["selected_model_id"].(string), "self:") {
		t.Fatalf("第一个模型保存/自动选择异常: %+v", llm1)
	}
	if strings.Contains(rec.Body.String(), "key-1") || strings.Contains(rec.Body.String(), `"api_key"`) {
		t.Fatalf("响应未脱敏 API Key: %s", rec.Body.String())
	}

	rec, out = doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"模型二","provider":"anthropic","base_url":"https://llm.example/v2","api_key":"key-2","model_deep":"deep-2","daily_budget":3,"enabled":true}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("新增第二个模型失败: %s", rec.Body.String())
	}
	llm2 := out["llm"].(map[string]any)
	personal, _ := llm2["personal_models"].([]any)
	if len(personal) != 2 {
		t.Fatalf("应保存两个个人模型: %+v", llm2)
	}
	second := personal[1].(map[string]any)
	if second["name"] != "模型二" || second["has_key"] != true || second["active"] != true {
		t.Fatalf("第二个模型字段/激活状态异常: %+v", second)
	}
	selectedSecond := llm2["selected_model_id"].(string)

	rec, out = doJSON(t, env, env.u1, http.MethodGet, "/api/me/llm/personal", "")
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("读取个人模型失败: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "key-2") || strings.Contains(rec.Body.String(), `"api_key"`) {
		t.Fatalf("列表响应未脱敏 API Key: %s", rec.Body.String())
	}

	first := personal[0].(map[string]any)
	firstID := int64(first["id"].(float64))
	rec, out = doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/select",
		`{"model_id":"self:`+jsonInt(firstID)+`"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("选择第一个个人模型失败: %s", rec.Body.String())
	}
	selected := out["llm"].(map[string]any)
	if selected["selected_model_id"] != "self:"+jsonInt(firstID) || selected["active_source"] != "user" {
		t.Fatalf("个人模型选择未生效: %+v", selected)
	}
	if selected["selected_model_id"] == selectedSecond {
		t.Fatalf("选择没有从第二个切换到第一个")
	}

	rec, out = doJSON(t, env, env.u1, http.MethodDelete, "/api/me/llm/personal?id="+jsonInt(firstID), "")
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("删除个人模型失败: %s", rec.Body.String())
	}
	after := out["llm"].(map[string]any)
	if after["selected_model_id"] != "" || len(after["personal_models"].([]any)) != 1 {
		t.Fatalf("删除当前模型后应清空选择并保留另一个: %+v", after)
	}
}

func TestPersonalModelRejectsIncompleteEnabledConfig(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.cfg.LLM.AllowUserOverride = true
	rec, out := doJSON(t, env, env.u1, http.MethodPost, "/api/me/llm/personal",
		`{"name":"缺 Key","provider":"openai-compat","base_url":"https://llm.example/v1","model_deep":"deep","daily_budget":2,"enabled":true}`)
	if rec.Code != http.StatusOK || out["error"] == nil || !strings.Contains(out["error"].(string), "API Key") {
		t.Fatalf("启用模型缺 Key 应拒绝: %s", rec.Body.String())
	}
	if got := env.db.ListUserPersonalLLMs(env.u1); len(got) != 0 {
		t.Fatalf("被拒绝的模型不得落库: %+v", got)
	}
}

func jsonInt(v int64) string {
	return strconv.FormatInt(v, 10)
}
