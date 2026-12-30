package llmagent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aiguling/pkg/charter"
	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
	"aiguling/pkg/webinfo"
)

type fakeProvider struct{}

func (fakeProvider) Quotes(codes []string) map[string]model.Stock {
	m := map[string]model.Stock{}
	for _, c := range codes {
		m[c] = model.Stock{Code: c, Name: "招商银行", Price: 41.83, ChangePct: 1.19}
	}
	return m
}
func (fakeProvider) Bars(code string, limit int) []model.Bar {
	return []model.Bar{{Date: "2026-12-02", Open: 41, High: 42, Low: 40.5, Close: 41.83, Volume: 10000}}
}
func (fakeProvider) News(keyword string, limit int) []model.NewsItem {
	return []model.NewsItem{{Title: "测试新闻", Source: "test"}}
}
func (fakeProvider) Search(ctx context.Context, query string) ([]webinfo.Result, error) {
	return []webinfo.Result{{Title: "测试检索", URL: "https://example.com"}}, nil
}
func (fakeProvider) Universe() []string          { return []string{"sh600036"} }
func (fakeProvider) SectorOf(code string) string { return "银行" }
func (fakeProvider) MarketSnapshot() map[string]any {
	return map[string]any{"sh000001": map[string]any{"price": 3000.0}}
}

func TestSelectPromptUniverseCapsAndKeepsHeldAndMovers(t *testing.T) {
	codes := make([]string, 0, 200)
	quotes := map[string]model.Stock{}
	for i := 0; i < 200; i++ {
		c := "sh" + strings.Repeat("0", 5) + string(rune('0'+i%10))
		c = c + string(rune('a'+i/10))
		codes = append(codes, c)
		quotes[c] = model.Stock{Code: c, Amount: float64(i), ChangePct: float64(200 - i)}
	}
	held := map[string]bool{codes[0]: true}
	got := selectPromptUniverse(codes, quotes, held, 5)
	if len(got) != 5 {
		t.Fatalf("应截断为 5 只，实际 %d", len(got))
	}
	if got[0] != codes[0] {
		t.Fatalf("持仓应无条件保留在首位: %v", got)
	}
	foundMover := false
	for _, c := range got {
		if c == codes[1] {
			foundMover = true
		}
	}
	if !foundMover {
		t.Fatalf("涨幅优先样本应保留强势股: %v", got)
	}
}

func TestAgentToolCallThenDecision(t *testing.T) {
	round := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		round++
		w.Header().Set("Content-Type", "application/json")
		if round == 1 {
			// 校验工具定义确实随请求下发
			var req struct {
				Tools []any `json:"tools"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if len(req.Tools) < 7 {
				t.Errorf("expected >=7 tools, got %d", len(req.Tools))
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_quote","arguments":"{\"codes\":[\"sh600036\"]}"}}]}}],"usage":{"prompt_tokens":100,"completion_tokens":20}}`))
			return
		}
		// 校验工具结果已回传
		var req struct {
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		hasTool := false
		for _, m := range req.Messages {
			if m.Role == "tool" {
				hasTool = true
			}
		}
		if !hasTool {
			t.Errorf("second round missing tool message")
		}
		content := "```json\n{\"market_view\":\"银行偏强\",\"decisions\":[{\"code\":\"sh600036\",\"action\":\"buy\",\"shares\":100,\"confidence\":0.72,\"thesis\":\"现价41.83元 涨1.19%\",\"risks\":\"大盘回落\",\"invalidation\":\"跌破40元\"}],\"portfolio_note\":\"保持5成仓\"}\n```"
		b, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
			"usage":   map[string]any{"prompt_tokens": 200, "completion_tokens": 50},
		})
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	client := llm.NewClient("openai", srv.URL, "test-key", "mock-model", 5, nil)
	cfg := config.DefaultConfig()
	cfg.LLM.MaxToolRounds = 3
	ag := New(client, fakeProvider{}, cfg, webinfo.New(cfg.WebSearch))
	out, err := ag.Run(context.Background(), Input{UserID: 1, Acct: &model.Account{Cash: 500000, InvestedCapital: 500000}, Cfg: cfg, Mode: "auto"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.Rounds != 2 {
		t.Fatalf("rounds=%d want 2", out.Rounds)
	}
	if len(out.ToolCalls) != 1 || out.ToolCalls[0] != "get_quote" {
		t.Fatalf("tool calls=%v", out.ToolCalls)
	}
	if len(out.Decisions) != 1 {
		t.Fatalf("decisions=%d", len(out.Decisions))
	}
	d := out.Decisions[0]
	if d.Code != "sh600036" || d.Action != "buy" || d.Shares != 100 || !d.LLMOverride {
		t.Fatalf("unexpected decision: %+v", d)
	}
	if !strings.Contains(d.LLMReason, "跌破40元") {
		t.Fatalf("reason not merged: %s", d.LLMReason)
	}
	if !strings.Contains(out.Summary, "保持5成仓") {
		t.Fatalf("summary=%s", out.Summary)
	}
}

func TestAgentStrategyReviewBranch(t *testing.T) {
	var sawBrief, sawReviewPrompt bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		for _, m := range req.Messages {
			if strings.Contains(m.Content, "【量化策略草案｜系统主方案】") {
				sawBrief = true
			}
			if strings.Contains(m.Content, "量化策略复核官") {
				sawReviewPrompt = true
			}
		}
		content := `{"market_view":"按草案执行","decisions":[{"code":"sh600036","action":"hold","shares":0,"confidence":0.8,"thesis":"趋势未破","risks":"大盘回落","invalidation":"跌破40"}],"portfolio_note":"复核通过"}`
		b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}})
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	client := llm.NewClient("openai", srv.URL, "test-key", "mock-model", 5, nil)
	cfg := config.DefaultConfig()
	cfg.LLM.MaxToolRounds = 3 // 配置页显式提供；代码不再内置默认轮次
	ag := New(client, fakeProvider{}, cfg, webinfo.New(cfg.WebSearch))
	out, err := ag.Run(context.Background(), Input{
		UserID: 1, Acct: &model.Account{Cash: 500000, InvestedCapital: 500000},
		Cfg: cfg, Mode: "auto",
		StrategyBrief: "买入 sh600036 100股；止损 40.00；目标 45.00",
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !sawBrief || !sawReviewPrompt {
		t.Fatalf("prompt missing brief=%v review=%v", sawBrief, sawReviewPrompt)
	}
	if len(out.Decisions) != 1 || out.Decisions[0].Action != "hold" {
		t.Fatalf("unexpected decisions: %+v", out.Decisions)
	}
	// W1-07：提示词版本/哈希/字符数与 portfolio_note 随输出返回，供写入 ai_traces 与一致性校验。
	if out.PromptVersion != PromptVersion || len(out.PromptHash) != 16 || out.PromptChars <= 0 {
		t.Fatalf("prompt meta missing: version=%q hash=%q chars=%d", out.PromptVersion, out.PromptHash, out.PromptChars)
	}
	if out.PortfolioNote != "复核通过" {
		t.Fatalf("portfolio_note=%q want 复核通过", out.PortfolioNote)
	}
	if PromptHash("a") != PromptHash("a") || PromptHash("a") == PromptHash("b") {
		t.Fatalf("PromptHash 不稳定")
	}
}

func TestContextTextIncludesPriorPreopenPlan(t *testing.T) {
	cfg := config.DefaultConfig()
	ag := &Agent{cfg: cfg, dp: fakeProvider{}}
	txt := ag.contextText(Input{
		Acct: &model.Account{Positions: []model.Position{}},
		Cfg:  cfg, Mode: "auto",
		PriorPlan: []model.Decision{{
			Code: "sh600036", Name: "招商银行", Action: "buy", Shares: 200,
			Price: 40.52, LimitPrice: 40.30, Stop: 39.20, Target: 43.00,
			Confidence: 0.66, Reason: "盘前突破MA20", Risk: "大盘回落", Invalidation: "跌破40",
		}},
	})
	if !strings.Contains(txt, "【上一交易日参考计划｜仅供复核，不是固定指令】") {
		t.Fatalf("prior plan section missing: %s", txt)
	}
	if !strings.Contains(txt, "盘前突破MA20") || !strings.Contains(txt, "不要机械照搬") || !strings.Contains(txt, "参考条件") {
		t.Fatalf("prior plan content missing: %s", txt)
	}
	if !strings.Contains(txt, "参考价40.52") || !strings.Contains(txt, "买区限价40.30") || !strings.Contains(txt, "止损39.20") || !strings.Contains(txt, "目标43.00") {
		t.Fatalf("prior plan price fields missing: %s", txt)
	}
}

func TestPlanModeReferencePromptAndParse(t *testing.T) {
	cfg := config.DefaultConfig()
	ag := &Agent{cfg: cfg, dp: fakeProvider{}}
	ag.cur = Input{
		Cfg:           cfg,
		Mode:          "auto",
		PlanMode:      true,
		StrategyBrief: "市场状态=sideways",
		ReviewContext: "复盘交易日：2026-12-17",
	}
	prompt := ag.systemPrompt()
	for _, want := range []string{"下一交易日参考分析官", "不产生今日交易任务或决策", "最有信心、最有潜力", "ref_phase", "ref_condition", "不是恒定不变", "重新分析", "上一交易日复盘", "量化候选", "最多新增 2 只"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("PlanMode 提示词缺少 %q", want)
		}
	}
	if txt := ag.contextText(Input{Cfg: cfg, Mode: "auto", PlanMode: true, StrategyBrief: "市场状态=sideways", Acct: &model.Account{}}); !strings.Contains(txt, "量化候选") || !strings.Contains(txt, "最多新增 2 只") || !strings.Contains(txt, "confidence≥0.60") {
		t.Fatalf("PlanMode 上下文缺少草案无买入时的量化候选参考买入规则: %s", txt)
	}
	ag.cur.StrategyBrief = ""
	autoPrompt := ag.systemPrompt()
	if !strings.Contains(autoPrompt, "下一交易日参考分析引擎") || !strings.Contains(autoPrompt, "不执行任何交易") {
		t.Fatalf("PlanMode 自主提示词缺少参考语义: %s", autoPrompt)
	}
	retry := ag.retrySystemPrompt()
	if !strings.Contains(retry, "参考分析") || !strings.Contains(retry, "ref_condition") {
		t.Fatalf("PlanMode 重试提示词缺少参考字段: %s", retry)
	}
	content := `{"market_view":"下一交易日偏多","decisions":[{"code":"sh600036","action":"buy","shares":0,"confidence":0.72,"reference_only":true,"ref_phase":"盘中回踩","ref_condition":"回踩40.5不破且量能配合","thesis":"均线多头","risks":"大盘回落","invalidation":"跌破40"}],"portfolio_note":"等待开盘验证"}`
	dec, _, err := parseDecisions(content)
	if err != nil || len(dec) != 1 {
		t.Fatalf("parse reference decisions: dec=%+v err=%v", dec, err)
	}
	if !dec[0].ReferenceOnly || dec[0].RefPhase != "盘中回踩" || dec[0].RefCondition == "" {
		t.Fatalf("参考字段未解析: %+v", dec[0])
	}
}

func TestNonPlanPromptMentionsPriorReferenceRecheck(t *testing.T) {
	cfg := config.DefaultConfig()
	ag := &Agent{cfg: cfg, dp: fakeProvider{}}
	ag.cur = Input{Cfg: cfg, Mode: "auto", StrategyBrief: "市场状态=sideways"}
	segs := []string{ag.systemPrompt(), ag.retrySystemPrompt()}
	joined := strings.Join(segs, "\n")
	if !strings.Contains(ag.contextText(Input{Cfg: cfg, Acct: &model.Account{Positions: []model.Position{}}, PriorPlan: []model.Decision{{Code: "sh600036", Action: "buy"}}}), "不是固定指令") {
		t.Fatal("开盘决策上下文必须声明上一交易日参考计划不是固定指令")
	}
	if !strings.Contains(joined, "逐项验证") && !strings.Contains(joined, "重新分析") {
		t.Fatal("开盘提示词必须要求对上一交易日参考条件重新分析验证")
	}
}

func TestContextTextIncludesDailyReviewPrior(t *testing.T) {
	cfg := config.DefaultConfig()
	ag := &Agent{cfg: cfg, dp: fakeProvider{}}
	txt := ag.contextText(Input{
		Acct:          &model.Account{Positions: []model.Position{}},
		Cfg:           cfg,
		Mode:          "auto",
		ReviewContext: "复盘交易日：2026-12-17（下一交易日：2026-12-18）\n【次日市场评估】偏多 · 评分 74/100",
	})
	if !strings.Contains(txt, "【上一交易日复盘与次日评估｜先导支撑】") || !strings.Contains(txt, "复盘交易日：2026-12-17") {
		t.Fatalf("review prior missing: %s", txt)
	}
	if strings.Index(txt, "复盘交易日：2026-12-17") > strings.Index(txt, "【账户】") {
		t.Fatalf("review prior must precede account section: %s", txt)
	}
	ag.cur = Input{ReviewContext: "复盘先导"}
	if !strings.Contains(ag.systemPrompt(), "上一交易日复盘") {
		t.Fatal("system prompt must require absorbing daily review prior")
	}
	if !strings.Contains(ag.retrySystemPrompt(), "复盘先导") {
		t.Fatal("retry prompt must keep review prior hint")
	}
}

func TestContextTextIncludesMandate(t *testing.T) {
	cfg := config.DefaultConfig()
	ag := &Agent{cfg: cfg, dp: fakeProvider{}}
	m := &model.Mandate{MaxTotalWeight: 0.58, MaxSingleWeight: 0.15, MaxPositions: 5, MaxDailyTrades: 4, MinCash: 16000}
	txt := ag.contextText(Input{
		Acct: &model.Account{Positions: []model.Position{}}, Cfg: cfg, Mode: "auto", Mandate: m,
	})
	if !strings.Contains(txt, "【AI自主授权｜硬约束") || !strings.Contains(txt, "总仓位≤58%") || !strings.Contains(txt, "单票≤15%") || !strings.Contains(txt, "最多持仓5只") || !strings.Contains(txt, "最低现金保留16000.00元") {
		t.Fatalf("mandate context missing: %s", txt)
	}
	ag.cur = Input{Mandate: m, Cfg: cfg}
	if !strings.Contains(ag.systemPrompt(), "15%") || strings.Contains(ag.systemPrompt(), "25%") {
		t.Fatalf("system prompt must use mandate single weight: %s", ag.systemPrompt())
	}
}

func TestParseDecisionsContract(t *testing.T) {
	// 合法 JSON + 非法 action 过滤
	content := `{"market_view":"震荡","decisions":[
		{"code":"sh600036","action":"BUY","shares":100,"confidence":0.5,"thesis":"t","risks":"r","invalidation":"i"},
		{"code":"sz000001","action":"wait","shares":100,"confidence":0.5,"thesis":"t","risks":"r","invalidation":"i"},
		{"code":"","action":"sell","shares":100,"confidence":0.5,"thesis":"t","risks":"r","invalidation":"i"}
	]}`
	dec, summary, err := parseDecisions(content)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(dec) != 1 || dec[0].Action != "buy" || summary != "震荡" {
		t.Fatalf("unexpected: %+v %q", dec, summary)
	}
	// 非 JSON 必须报错，不能静默产出空决策
	if _, _, err := parseDecisions("我觉得可以买"); err == nil {
		t.Fatal("expected error for non-JSON output")
	}
}

func TestParseDecisionsSalvagesTruncatedJSON(t *testing.T) {
	content := `{"market_view":"防御","decisions":[
		{"code":"sh600036","action":"hold","shares":100,"confidence":0.6,"thesis":"银行","risks":"回落","invalidation":"破40"},
		{"code":"sh600519","action":"buy","shares":100,"confidence":0.7,"thesis":"消费`
	dec, summary, err := parseDecisions(content)
	if err != nil {
		t.Fatalf("parse truncated: %v", err)
	}
	if len(dec) != 1 || dec[0].Code != "sh600036" || summary != "防御" {
		t.Fatalf("unexpected salvage: %+v %q", dec, summary)
	}
}

func TestParseDecisionsEmpty(t *testing.T) {
	if _, _, err := parseDecisions(""); err == nil {
		t.Fatal("expected error for empty output")
	}
}

func TestSystemPromptContainsCharter(t *testing.T) {
	ag := &Agent{}
	for _, plan := range []bool{false, true} {
		ag.cur.PlanMode = plan
		if !strings.Contains(ag.systemPrompt(), charter.Objective) {
			t.Fatalf("PlanMode=%v 的系统提示词缺少核心目标", plan)
		}
	}
	if !strings.Contains(ag.retrySystemPrompt(), charter.Objective) {
		t.Fatal("重试提示词缺少核心目标")
	}
}

func TestShortTermPriorityInAllPrompts(t *testing.T) {
	cfg := config.DefaultConfig()
	ag := &Agent{cfg: cfg, dp: fakeProvider{}}
	cases := []struct {
		name string
		in   Input
	}{
		{"plan-review", Input{Cfg: cfg, PlanMode: true, StrategyBrief: "草案"}},
		{"plan-auto", Input{Cfg: cfg, PlanMode: true}},
		{"review", Input{Cfg: cfg, StrategyBrief: "草案"}},
		{"auto", Input{Cfg: cfg}},
	}
	for _, tc := range cases {
		ag.cur = tc.in
		p := ag.systemPrompt()
		for _, want := range []string{"短期（1–2个交易日）", "长期"} {
			if !strings.Contains(p, want) {
				t.Fatalf("%s prompt missing %q", tc.name, want)
			}
		}
	}
	if !strings.Contains(ag.retrySystemPrompt(), "短期（1–2个交易日）获利优先") {
		t.Fatal("retry prompt missing short-term priority")
	}
	ctx := ag.contextText(Input{Cfg: cfg, Acct: &model.Account{}, Mode: "auto"})
	if !strings.Contains(ctx, "【决策优先级】") || !strings.Contains(ctx, "短期（1–2个交易日）获利优先") {
		t.Fatalf("context missing decision priority: %s", ctx)
	}
}

func TestSystemPromptUsesDynamicStrategyRules(t *testing.T) {
	cfg := config.DefaultConfig()
	sc := strategy.ResolvePlugin("t1_rotation_v2").Apply(strategy.DefaultConfig())
	sc.MinEV2Pct = 0.0067
	sc.SatelliteMinEV2Pct = 0.0023
	ag := &Agent{cfg: cfg}
	ag.cur = Input{Cfg: cfg, StrategyBrief: "草案", ReviewRules: sc.ReviewRulesText()}
	p := ag.systemPrompt()
	for _, want := range []string{"核心仓：评分≥55、2日EV≥0.67%、盈亏比≥1.30", "日频卫星仓：评分≥45、2日EV≥0.23%、盈亏比≥1.50"} {
		if !strings.Contains(p, want) {
			t.Fatalf("review prompt missing dynamic rule %q: %s", want, p)
		}
	}
	for _, stale := range []string{"EV2<0.8%", "EV2≥-0.5%", "RR2≥1.8", "未达 4% 核心门槛"} {
		if strings.Contains(p, stale) {
			t.Fatalf("review prompt still contains stale hardcoded threshold %q", stale)
		}
	}
	if ag.strategyReviewRules() != sc.ReviewRulesText() {
		t.Fatal("strategy review rules not taken from Input.ReviewRules")
	}
}
