package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// P0-04a-A6 / P0-04b-B2：授权止损/止盈仅记录、不参与执行（零行为变化）。
// 页面不得再宣称“止损≤5%/止盈≤15% 已生效”，但字段仍须保存/回传以兼容旧数据。
func TestPlayerPageMandateStopTakeReadOnlyCopy(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		// 授权弹窗：输入框保留并标注“仅记录”，另有说明块解释实际由 ATR/R 规则决定。
		`id="mdStop"`,
		`id="mdTake"`,
		`止损 %（仅记录）`,
		`止盈 %（仅记录）`,
		`data-mandate-tip="stop"`,
		`data-mandate-tip="take"`,
		`仅记录，不参与执行；实际止损由策略 ATR/R 规则决定`,
		`仅记录，不参与执行；实际止盈由策略 ATR/R 规则决定`,
		`id="mandateStopTakeNote"`,
		`止损 / 止盈仅记录、不参与执行（仍随授权保存以兼容旧数据）`,
		`1.6×ATR 初始止损、1.0R/1.8R/2.8R 分段止盈、10 个自然日时间止损；&lt;200 股不参与分段止盈`,
		`授权里的“止损/止盈”仅记录、不参与执行，实际止损/止盈由策略 ATR/R 规则决定`,
		`止损/止盈仅记录，不参与执行；实际止损/止盈由策略 ATR/R 规则决定`,
		// 保存逻辑未改：仍会把 mdStop/mdTake 提交到授权接口。
		`stop_loss_pct: num('mdStop')/100`,
		`take_profit_pct: num('mdTake')/100`,
		// 下界豁免文案：策略止损规则与授权只读字段区分开。
		`现金、仓位、单票、每日额度与策略止损规则同时生效`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("玩家端缺少 %q", want)
		}
	}
	for _, forbidden := range []string{
		`止损≤5%、止盈≤15% 的授权上限已生效`,
		`止损≤5%、止盈≤15%；仍可设置得更保守`,
		`止损/清仓除外`,
		`止损/止盈/清仓除外`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("玩家端仍包含误导/旧文案 %q", forbidden)
		}
	}
}

// B1：配置页把 ai.* 策略参数标为 swing_v1 插件固定/默认生效值，并展示只读“当前生效值”，
// 同时移除旧默认值提示（2.2/3.0/2.5/0.5/60 日/0.30/45 秒等）；保存/读取逻辑不变。
func TestAdminConfigSwingV1EffectiveCopy(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		// 组级与字段级说明：策略插件权威 + 显式覆盖 + 只读生效值。
		`swing_v1 当前由策略插件固定/默认生效值`,
		`显式修改（与默认值不同）后覆盖插件基线并生效`,
		`当前生效值：`,
		`显式覆盖生效`,
		`策略固定`,
		`仅闸门生效`,
		`需重启生效`,
		`闸门硬上限`,
		`swing_v1 基线 54`,
		`1.6×ATR`,
		`1.8×ATR`,
		`2.8R（另有 1.0R 卖 30%、1.8R 再卖 30%`,
		`10 个自然日（非交易日；且 R<0.5 才触发）`,
		`200 股不参与分段止盈`,
		`1.0R 卖 30%、1.8R 卖 30%、2.8R 清剩余`,
		`策略行业上限固定 34%（稳重模式 28%）`,
		`调度器启动时读取（当前 20 秒；≤0 回退 45 秒）`,
		`豁免：策略止损/止盈/时间止损/趋势破位/动能衰竭/AI复核退出`,
		// 字段仍存在且保存/读取/预览逻辑未改。
		`p:'ai.strategy'`, `p:'ai.risk_per_trade_pct'`, `p:'ai.atr_stop_mult'`,
		`p:'ai.atr_trail_mult'`, `p:'ai.take_profit_r'`, `p:'ai.partial_take_pct'`,
		`p:'ai.time_stop_days'`, `p:'ai.max_sector_weight'`, `p:'ai.max_sector_count'`,
		`p:'ai.min_candidate_score'`, `p:'ai.fast_exit_seconds'`,
		`p:'game.max_positions'`, `p:'game.min_positions'`,
		`p:'game.enforce_min_positions'`, `p:'game.max_single_weight'`,
		`function sysCfgRead()`,
		`function sysCfgConfirmSave()`,
		`sysCfgSet(d,f.p,v)`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端配置页缺少 %q", want)
		}
	}
	for _, forbidden := range []string{
		// 旧默认值提示（与当前 swing_v1 生效值不符）。
		`默认 2.2`, `默认 3.0`, `默认 2.5R`, `默认 0.5，即卖出 50%`,
		`默认 60 日`, `默认 0.30`, `默认 45 秒`, `v5.1 量化内核`,
		// 与实际豁免不一致的旧文案。
		`止损与清仓例外`,
		// 不应再宣称本页 N 项全部“实际生效”。
		`项实际生效配置`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("管理端配置页仍包含旧/误导文案 %q", forbidden)
		}
	}
}

func putMandateForTest(t *testing.T, env *homeTestEnv, uid int64, body string) (*httptest.ResponseRecorder, []byte) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "http://example.test/api/me/mandate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
	rec := httptest.NewRecorder()
	env.app.authGuard(env.app.routeAPI("/api/me/mandate"))(rec, req)
	return rec, rec.Body.Bytes()
}

// B2 兼容性：止损/止盈字段仍可保存与读取；API 结构/摘要字段不变（只读展示而非删除字段）。
func TestMandateStopTakeFieldsStillPersist(t *testing.T) {
	env := newHomeTestEnv(t)
	body := `{"max_total_weight":0.8,"max_single_weight":0.2,"max_positions":8,"max_daily_trades":6,"daily_loss_limit_pct":0.05,"stop_loss_pct":0.12,"take_profit_pct":0.4,"min_cash":0,"cooldown_minutes":10,"interval_minutes":30,"exclude_st":true,"llm_fallback":"rules"}`
	rec, raw := putMandateForTest(t, env, env.u1, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("保存授权失败: status=%d body=%s", rec.Code, raw)
	}
	var resp struct {
		OK      bool `json:"ok"`
		Mandate struct {
			StopLossPct   float64 `json:"stop_loss_pct"`
			TakeProfitPct float64 `json:"take_profit_pct"`
		} `json:"mandate"`
		Summary map[string]any `json:"summary"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		t.Fatalf("保存响应解析失败: %v body=%s", err, raw)
	}
	if !resp.OK || resp.Mandate.StopLossPct != 0.12 || resp.Mandate.TakeProfitPct != 0.4 {
		t.Fatalf("止损/止盈字段应原样保存（仅记录），got ok=%v stop=%.2f take=%.2f",
			resp.OK, resp.Mandate.StopLossPct, resp.Mandate.TakeProfitPct)
	}
	if _, ok := resp.Summary["stop_loss_pct"]; !ok {
		t.Fatalf("授权摘要应保留 stop_loss_pct 字段（兼容旧前端）: %+v", resp.Summary)
	}
	if _, ok := resp.Summary["take_profit_pct"]; !ok {
		t.Fatalf("授权摘要应保留 take_profit_pct 字段（兼容旧前端）: %+v", resp.Summary)
	}

	getRec := env.do(t, env.u1, http.MethodGet, "/api/me/mandate")
	var got struct {
		Mandate struct {
			StopLossPct   float64 `json:"stop_loss_pct"`
			TakeProfitPct float64 `json:"take_profit_pct"`
		} `json:"mandate"`
		Summary map[string]any `json:"summary"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &got); err != nil {
		t.Fatalf("读取授权解析失败: %v body=%s", err, getRec.Body.String())
	}
	if got.Mandate.StopLossPct != 0.12 || got.Mandate.TakeProfitPct != 0.4 {
		t.Fatalf("读取授权应保留止损/止盈记录值，got stop=%.2f take=%.2f",
			got.Mandate.StopLossPct, got.Mandate.TakeProfitPct)
	}
	if _, ok := got.Summary["stop_loss_pct"]; !ok {
		t.Fatalf("GET 授权摘要应保留 stop_loss_pct 字段: %+v", got.Summary)
	}
}
