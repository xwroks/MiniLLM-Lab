package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func postParamAI(t *testing.T, env *homeTestEnv, uid int64, body string) map[string]any {
	t.Helper()
	h := env.app.authGuard(http.HandlerFunc(env.app.routeAPI("/api/me/mandate/ai")))
	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/me/mandate/ai", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
	rec := httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/me/mandate/ai status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("响应解析失败: %v body=%s", err, rec.Body.String())
	}
	return out
}

// 玩家端授权弹窗只保留“重新分析”入口，不再展示每日自动分析和分析状态文案。
func TestPlayerPageParamAIPanelCopy(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		`id="aiParamPanel"`,
		`重新分析`,
		`/api/me/mandate/ai`,
		`高级设置（金额上限、执行节奏、股票池、容错）`,
		`.mandate-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}`,
		`.mandate-advanced summary::after{content:'展开'`,
		`data-mandate-tip="total"`,
		`data-mandate-tip="single"`,
		`data-mandate-tip="positions"`,
		`data-mandate-tip="trades"`,
		`data-mandate-tip="cash"`,
		`data-mandate-tip="loss"`,
		`data-mandate-tip="order"`,
		`data-mandate-tip="daily"`,
		`data-mandate-tip="stop"`,
		`data-mandate-tip="take"`,
		`data-mandate-tip="cool"`,
		`data-mandate-tip="interval"`,
		`data-mandate-tip="universe"`,
		`data-mandate-tip="fallback"`,
		`data-mandate-tip="exclude_st"`,
		`data-mandate-tip="resume"`,
		`function mandateTipHTML(el)`,
		`function openModal(html, cls, lockClose)`,
		`this.dataset.lockClose!=='1'`,
		`m.dataset.lockClose = lockClose ? '1' : '0'`,
		`m.dataset.lockClose!=='1'`,
		`<button class="primary" onclick="saveMandate()">保存授权</button></div>', '', true);`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("玩家端缺少参数AI分析界面元素 %q", want)
		}
	}
	for _, gone := range []string{
		`参数AI自主决策`,
		`id="mdAIEnabled"`,
		`每日自动分析</label>`,
		`每天 08:15 自动体检一次`,
		`查看分析依据`,
		`当前授权已变更，请点击「重新分析」生成最新建议`,
		`核心授权边界`,
		`应用AI建议`,
		`填入建议值（可微调）`,
		`AI 分析并生成参数`,
		`参数AI体检`,
		`查看并修改`,
		`ai-param-alert`,
		`promptParamAIOnce`,
		`agl_param_ai_prompt_`,
		`S.paramAI `,
		`if(r.param_ai)`,
		`mandate-section-title`,
	} {
		if strings.Contains(html, gone) {
			t.Fatalf("AI 自主授权界面应已移除冗余内容 %q", gone)
		}
	}
}

// 参数分析只保留手动 analyze，不再提供状态查询、每日开关与旧版 apply 接口。
func TestParamAIAnalyzeOnlyAPI(t *testing.T) {
	env := newHomeTestEnv(t)
	body := `{"max_total_weight":0.8,"max_single_weight":0.2,"max_positions":8,"max_daily_trades":6,"daily_loss_limit_pct":0.03,"stop_loss_pct":0.08,"take_profit_pct":0.15,"min_cash":0,"cooldown_minutes":60,"interval_minutes":30,"exclude_st":true,"llm_fallback":"rules"}`
	rec, raw := putMandateForTest(t, env, env.u1, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("保存初始授权失败: %s", raw)
	}
	if err := env.app.autopilot.Arm(env.u1, true); err != nil {
		t.Fatalf("Arm: %v", err)
	}

	res := postParamAI(t, env, env.u1, `{"action":"analyze"}`)
	dc, _ := res["decision"].(map[string]any)
	if dc == nil || dc["status"] != "need_change" || dc["source"] != "rules_fallback" {
		t.Fatalf("规则兜底分析结果异常: %+v", res)
	}
	changes, _ := dc["changes"].([]any)
	if len(changes) == 0 || dc["suggested"] == nil {
		t.Fatalf("分析结果缺少变化或建议: %+v", dc)
	}
	for _, gone := range []string{"enabled", "last_analyzed_day", "next_analyze_at", "outdated", "applied_version", "metrics", "current_version"} {
		if _, ok := dc[gone]; ok {
			t.Fatalf("分析响应不应包含已下线字段 %q: %+v", gone, dc)
		}
	}
	// 仅分析不落库、不修改授权、不暂停正在运行的自动交易。
	m, _ := env.app.autopilot.Mandate(env.u1)
	if m == nil || m.Version != 1 || m.MaxTotalWeight != 0.8 {
		t.Fatalf("分析不应修改授权: %+v", m)
	}
	rt, _ := env.app.autopilot.Runtime(env.u1)
	if rt == nil || rt.Status != "armed" {
		t.Fatalf("分析不应改变自动交易状态: %+v", rt)
	}

	getRec := env.do(t, env.u1, http.MethodGet, "/api/me/mandate/ai")
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/me/mandate/ai 应返回 405，实际=%d", getRec.Code)
	}
	for _, action := range []string{"enabled", "apply"} {
		out := postParamAI(t, env, env.u1, `{"action":"`+action+`"}`)
		if out["error"] == nil || out["error"] != "未知操作" {
			t.Fatalf("已下线操作 %s 应被拒绝: %+v", action, out)
		}
	}
}
