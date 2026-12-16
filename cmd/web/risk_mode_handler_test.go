package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/gateway"
	"aiguling/pkg/model"
	"aiguling/pkg/order"
)

func postRiskProfile(t *testing.T, env *homeTestEnv, uid int64, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://example.test/api/me", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(uid)})
	rec := httptest.NewRecorder()
	env.app.authGuard(env.app.routeAPI("/api/me"))(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestRiskModeUpdatePersistsAndReloadsEngine(t *testing.T) {
	env := newHomeTestEnv(t)
	if got := env.app.mgr.For(env.u1).RiskMode(); got != config.RiskModeBalanced {
		t.Fatalf("新用户默认风险模式=%q, want balanced", got)
	}

	rec, out := postRiskProfile(t, env, env.u1, `{"risk_level":"conservative"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("切换稳重模式失败: status=%d body=%s", rec.Code, rec.Body.String())
	}
	u, err := env.db.GetUserByID(env.u1)
	if err != nil || u.RiskLevel != config.RiskModeConservative {
		t.Fatalf("风险模式未持久化: user=%+v err=%v", u, err)
	}
	if got := env.app.mgr.For(env.u1).RiskMode(); got != config.RiskModeConservative {
		t.Fatalf("风险模式未即时下发到引擎: %q", got)
	}
	// 仅更新风险模式不应清空昵称/头像。
	if u.Nickname != "首页用户一" || u.Avatar != "a0" {
		t.Fatalf("风险模式更新误改资料: %+v", u)
	}

	// 非法值应被拒绝且不改变已保存的模式。
	rec, out = postRiskProfile(t, env, env.u1, `{"risk_level":"extreme"}`)
	if rec.Code != http.StatusOK || out["error"] == nil || !strings.Contains(out["error"].(string), "风险模式无效") {
		t.Fatalf("非法风险模式应返回错误: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if u, _ := env.db.GetUserByID(env.u1); u.RiskLevel != config.RiskModeConservative {
		t.Fatalf("非法请求不应改动风险模式: %q", u.RiskLevel)
	}

	rec, out = postRiskProfile(t, env, env.u1, `{"risk_level":"aggressive"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("切换风险模式失败: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := env.app.mgr.For(env.u1).RiskMode(); got != config.RiskModeAggressive {
		t.Fatalf("风险模式未下发到引擎: %q", got)
	}

	rec = env.do(t, env.u1, http.MethodGet, "/api/me")
	var me struct {
		User struct {
			RiskLevel string `json:"risk_level"`
		} `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatalf("GET /api/me decode: %v", err)
	}
	if me.User.RiskLevel != config.RiskModeAggressive {
		t.Fatalf("GET /api/me risk_level=%q, want aggressive", me.User.RiskLevel)
	}
}

func TestStableRiskModeCapsSavedMandate(t *testing.T) {
	env := newHomeTestEnv(t)
	if rec, out := postRiskProfile(t, env, env.u1, `{"risk_level":"conservative"}`); rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("切换稳重模式失败: %s", rec.Body.String())
	}
	body := `{"max_total_weight":0.95,"max_single_weight":0.30,"max_positions":9,"max_daily_trades":9,"daily_loss_limit_pct":0.06,"stop_loss_pct":0.12,"take_profit_pct":0.4,"min_cash":0,"cooldown_minutes":60,"interval_minutes":30,"exclude_st":true,"llm_fallback":"rules"}`
	req := httptest.NewRequest(http.MethodPut, "http://example.test/api/me/mandate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: playerCookie, Value: env.tokens.Issue(env.u1)})
	rec := httptest.NewRecorder()
	env.app.authGuard(env.app.routeAPI("/api/me/mandate"))(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("保存授权失败: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Mandate struct {
			MaxTotalWeight    float64 `json:"max_total_weight"`
			MaxSingleWeight   float64 `json:"max_single_weight"`
			MaxPositions      int     `json:"max_positions"`
			MaxDailyTrades    int     `json:"max_daily_trades"`
			DailyLossLimitPct float64 `json:"daily_loss_limit_pct"`
		} `json:"mandate"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("mandate decode: %v", err)
	}
	if resp.Mandate.MaxTotalWeight != 0.60 || resp.Mandate.MaxSingleWeight != 0.15 ||
		resp.Mandate.MaxPositions != 6 || resp.Mandate.MaxDailyTrades != 4 || resp.Mandate.DailyLossLimitPct != 0.02 {
		t.Fatalf("稳重模式授权未钳制: %+v", resp.Mandate)
	}
}

func createPendingOrderForTest(t *testing.T, env *homeTestEnv, uid int64, side, key string) *model.Order {
	t.Helper()
	o := &model.Order{
		UserID: uid, Actor: "ai_auto", StrategyID: "test", Code: "sh600036", Name: "招商银行",
		Side: side, Action: side, OrderType: "limit", Shares: 100, LimitPrice: 10,
		Status: "submitted", IdempotencyKey: key, Reason: "模式切换测试",
	}
	if side == "sell" {
		o.FrozenShares = 100
	} else {
		o.FrozenCash = 1000
	}
	got, err := env.db.User(uid).CreateOrder(o)
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	return got
}

func TestSwitchToStableCancelsPendingBuyOrdersOnly(t *testing.T) {
	env := newHomeTestEnv(t)
	env.app.orders = order.New(env.db, gateway.New(), env.app.cfg.EffectiveGame(), env.app.cfg.Execution)

	buy := createPendingOrderForTest(t, env, env.u1, "buy", "stable-switch-buy-1")
	sell := createPendingOrderForTest(t, env, env.u1, "sell", "stable-switch-sell-1")

	rec, out := postRiskProfile(t, env, env.u1, `{"risk_level":"conservative"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("切换稳重模式失败: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got, _ := out["canceled_orders"].(float64); got != 1 {
		t.Fatalf("切换稳重模式应撤销 1 笔未成交买单，canceled_orders=%v body=%s", out["canceled_orders"], rec.Body.String())
	}
	if after, err := env.db.User(env.u1).LoadOrder(buy.ID); err != nil || after.Status != "canceled" {
		t.Fatalf("未成交买单应被撤销: order=%+v err=%v", after, err)
	}
	if after, err := env.db.User(env.u1).LoadOrder(sell.ID); err != nil || after.Status != "submitted" {
		t.Fatalf("未成交卖单不应被撤销: order=%+v err=%v", after, err)
	}

	// 稳重模式内新增的挂单在切回平衡模式时不受影响。
	buy2 := createPendingOrderForTest(t, env, env.u1, "buy", "stable-switch-buy-2")
	rec, out = postRiskProfile(t, env, env.u1, `{"risk_level":"balanced"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("切回平衡模式失败: %s", rec.Body.String())
	}
	if got, _ := out["canceled_orders"].(float64); got != 0 {
		t.Fatalf("切回平衡模式不应撤销挂单，canceled_orders=%v", out["canceled_orders"])
	}
	if after, err := env.db.User(env.u1).LoadOrder(buy2.ID); err != nil || after.Status != "submitted" {
		t.Fatalf("切回平衡模式后挂单应保留: order=%+v err=%v", after, err)
	}

	// 再次进入稳重模式：撤销当前全部未成交买单，卖单继续保留。
	buy3 := createPendingOrderForTest(t, env, env.u1, "buy", "stable-switch-buy-3")
	rec, out = postRiskProfile(t, env, env.u1, `{"risk_level":"conservative"}`)
	if rec.Code != http.StatusOK || out["ok"] != true {
		t.Fatalf("再次切换稳重模式失败: %s", rec.Body.String())
	}
	if got, _ := out["canceled_orders"].(float64); got != 2 {
		t.Fatalf("再次切换稳重模式应撤销 2 笔未成交买单，canceled_orders=%v", out["canceled_orders"])
	}
	for _, id := range []int64{buy2.ID, buy3.ID} {
		if after, err := env.db.User(env.u1).LoadOrder(id); err != nil || after.Status != "canceled" {
			t.Fatalf("买单#%d 应被撤销: order=%+v err=%v", id, after, err)
		}
	}
	if after, err := env.db.User(env.u1).LoadOrder(sell.ID); err != nil || after.Status != "submitted" {
		t.Fatalf("卖单不应被模式切换撤销: order=%+v err=%v", after, err)
	}
}
