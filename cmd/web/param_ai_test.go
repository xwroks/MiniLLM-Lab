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

// 玩家端授权弹窗必须包含“参数AI自主决策”入口与交互说明。
func TestPlayerPageParamAIPanelCopy(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		`参数AI自主决策`,
		`id="mdAIEnabled"`,
		`每日自动分析`,
		`重新分析`,
		`每天 08:15 自动体检一次`,
		`参数AI体检`,
		`查看并修改`,
		`/api/me/mandate/ai`,
		`核心授权边界`,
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
			t.Fatalf("玩家端缺少参数AI决策界面元素 %q", want)
		}
	}
	for _, gone := range []string{`应用AI建议`, `填入建议值（可微调）`, `AI 分析并生成参数`} {
		if strings.Contains(html, gone) {
			t.Fatalf("AI 自主授权界面应已移除冗余入口 %q", gone)
		}
	}
}

func TestParamAIStatusDefaultAndEnabledToggle(t *testing.T) {
	env := newHomeTestEnv(t)
	rec := env.do(t, env.u1, http.MethodGet, "/api/me/mandate/ai")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status=%d", rec.Code)
	}
	var got struct {
		OK       bool `json:"ok"`
		Decision struct {
			Enabled       bool   `json:"enabled"`
			Status        string `json:"status"`
			NextAnalyzeAt string `json:"next_analyze_at"`
		} `json:"decision"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.OK || !got.Decision.Enabled || got.Decision.Status != "never" || got.Decision.NextAnalyzeAt == "" {
		t.Fatalf("新用户默认参数AI状态不正确: %+v body=%s", got, rec.Body.String())
	}
	off := postParamAI(t, env, env.u1, `{"action":"enabled","enabled":false}`)
	dc, _ := off["decision"].(map[string]any)
	if dc == nil || dc["enabled"] != false {
		t.Fatalf("关闭每日体检未持久化: %+v", off)
	}
	on := postParamAI(t, env, env.u1, `{"action":"enabled","enabled":true}`)
	dc, _ = on["decision"].(map[string]any)
	if dc == nil || dc["enabled"] != true {
		t.Fatalf("开启每日体检未持久化: %+v", on)
	}
}

func TestParamAIAnalyzeStaleGuardAndApply(t *testing.T) {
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
	if len(changes) == 0 || dc["suggested"] == nil || dc["current_version"].(float64) != 1 {
		t.Fatalf("分析结果缺少变化/建议/版本: %+v", dc)
	}
	facts, _ := dc["metrics"].(map[string]any)["facts"].(map[string]any)
	if facts == nil || facts["market_state"] == nil {
		t.Fatalf("体检记录应包含事实快照: %+v", dc["metrics"])
	}

	// 用户手工改参数后旧建议必须过期，不能被应用。
	body2 := strings.Replace(body, `"max_total_weight":0.8`, `"max_total_weight":0.75`, 1)
	rec2, raw2 := putMandateForTest(t, env, env.u1, body2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("保存变更后的授权失败: %s", raw2)
	}
	stale := postParamAI(t, env, env.u1, `{"action":"apply"}`)
	if stale["code"] != "stale" || stale["error"] == nil {
		t.Fatalf("旧版本建议应拒绝应用: %+v", stale)
	}

	// 重新分析后应用：授权版本递增，且运行中的自动交易自动暂停等待重新确认。
	res2 := postParamAI(t, env, env.u1, `{"action":"analyze"}`)
	dc2, _ := res2["decision"].(map[string]any)
	if dc2 == nil || dc2["current_version"].(float64) != 2 {
		t.Fatalf("重新分析版本不正确: %+v", res2)
	}
	applied := postParamAI(t, env, env.u1, `{"action":"apply"}`)
	if applied["ok"] != true || applied["mandate"] == nil {
		t.Fatalf("应用 AI 建议失败: %+v", applied)
	}
	m, _ := applied["mandate"].(map[string]any)
	if m == nil || m["version"].(float64) != 3 {
		t.Fatalf("应用后授权版本应递增到3: %+v", applied["mandate"])
	}
	adc, _ := applied["decision"].(map[string]any)
	if adc == nil || adc["status"] != "ok" || adc["applied_version"].(float64) != 3 {
		t.Fatalf("应用后体检状态未更新: %+v", adc)
	}
	achanges, _ := adc["changes"].([]any)
	if len(achanges) != 0 {
		t.Fatalf("应用后变化列表应清空: %+v", adc["changes"])
	}
	rt, _ := env.app.autopilot.Runtime(env.u1)
	if rt == nil || rt.Status != "paused" || !strings.Contains(rt.PausedReason, "重新确认") {
		t.Fatalf("应用参数后原已启用状态应暂停等待重新确认: %+v", rt)
	}
	// 再次分析同一授权应判为合适。
	res3 := postParamAI(t, env, env.u1, `{"action":"analyze"}`)
	dc3, _ := res3["decision"].(map[string]any)
	if dc3 == nil || dc3["status"] != "ok" {
		t.Fatalf("应用后再次体检应为合适: %+v", res3)
	}
}
