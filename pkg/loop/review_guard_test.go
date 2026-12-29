package loop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"aiguling/pkg/model"
)

// 2026-12-16 09:47 现场 ai_traces.id=375 中 sz000858（五粮液）的原始复核文字。
const trace375Sz000858Thesis = "不列入本轮决策：草案“持有”，RSI72.7偏高但20日仅+5.6%、波动率1.5%，止损-4.4%在风险预算内，暂不提前退出"

// 同一 trace 中 sh603179（新泉股份）的正常提前退出文字（ai_traces.id=375）。
const trace375Sh603179Thesis = "草案给“持有”，但get_indicators显示RSI14=76.9、20日+19.6%、5日+10.4%、波动率6.15%，为组合内最过热品种；持有仅1日浮盈+7.32%，原始止损42.73距现价52.01约-17.8%，远超bear环境风险预算可承受范围；今日创业板指跌超1%、题材轮动以机器人/端侧AI为主，汽车零部件未在主线，按前次AI复核退出纪律（sh603662/sh603051/sh603667）沿用提前锁定盈利"

func decisionsFor(out []model.Decision, code, action string) []model.Decision {
	var got []model.Decision
	for _, d := range out {
		if d.Code == code && d.Action == action {
			got = append(got, d)
		}
	}
	return got
}

func sellsIn(out []model.Decision) []model.Decision {
	var got []model.Decision
	for _, d := range out {
		if d.Action == "sell" {
			got = append(got, d)
		}
	}
	return got
}

// 真实样本回放：trace 375 的五粮液自相矛盾 + 零置信度 sell 必须被拒绝，且不改变 base。
func TestReplayTrace375ContradictorySellRejected(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sz000858", Name: "五粮液", Shares: 100, AvgCost: 74.05, CurrentPrice: 74.18},
	}}
	base := []model.Decision{
		{Code: "sh600000", Action: "buy", Shares: 300, Reason: "量化草案买入", Signals: []string{"策略", "entry"}},
	}
	baseBefore := append([]model.Decision(nil), base...)
	incident := model.Decision{
		Code: "sz000858", Action: "sell", Shares: 100, Confidence: 0,
		Reason:    trace375Sz000858Thesis,
		LLMReason: trace375Sz000858Thesis + " | 风险:白酒板块短线情绪回落的可能性 | 失效:跌破74.18止损",
		Signals:   []string{"LLM", "信心0%"},
	}

	out := mergeStrategyReview(acct, base, []model.Decision{incident})
	if got := decisionsFor(out, "sz000858", "sell"); len(got) != 0 {
		t.Fatalf("trace 375 矛盾 sell 不应生效，got %#v", got)
	}
	if !reflect.DeepEqual(out, base) {
		t.Fatalf("被拒绝的 sell 不得改变 base:\n out =%#v\n base=%#v", out, base)
	}
	if !reflect.DeepEqual(base, baseBefore) {
		t.Fatalf("mergeStrategyReview 不得原地修改 base 切片: %#v", base)
	}

	// base 为“持有/无动作”（空）时同样不产生任何卖出。
	if outNil := mergeStrategyReview(acct, nil, []model.Decision{incident}); len(outNil) != 0 {
		t.Fatalf("空 base 下矛盾 sell 不应产生卖出，got %#v", outNil)
	}

	why := sellRejectReason(incident)
	if !strings.Contains(why, "confidence<=0") {
		t.Fatalf("应记录零置信度原因，got %q", why)
	}
	if !strings.Contains(why, "thesis_no_exit=") {
		t.Fatalf("应记录文字矛盾原因，got %q", why)
	}
}

// 真实样本回放（同日同 trace）：P1 收紧后，新泉股份的泛化过热/超仓提前退出与五粮液的矛盾退出均被拒绝。
func TestReplayTrace375GenericAndContradictoryExitsRejected(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh603179", Name: "新泉股份", Shares: 200, AvgCost: 48.42, CurrentPrice: 52.01},
		{Code: "sz000858", Name: "五粮液", Shares: 100, AvgCost: 74.05, CurrentPrice: 74.18},
	}}
	review := []model.Decision{
		{
			Code: "sh603179", Action: "sell", Shares: 120, Confidence: 0.68,
			Reason: trace375Sh603179Thesis,
			LLMReason: trace375Sh603179Thesis + " | 风险:100股仅约5200元，摩擦成本占比偏高；若次日继续缩量上攻则错失涨幅；公司层面未检索到利空公告，退出一处失误的程度可控" +
				" | 失效:若上午不跌破51.00且量比回落至0.2以下并重新站稳53.00，可改为尾盘再评估；收盘重回53.5以上视为误判，本次退出不成立",
			Signals: []string{"LLM", "信心68%"},
		},
		{
			Code: "sz000858", Action: "sell", Shares: 100, Confidence: 0,
			Reason:    trace375Sz000858Thesis,
			LLMReason: trace375Sz000858Thesis + " | 风险:白酒板块短线情绪回落的可能性 | 失效:跌破74.18止损",
			Signals:   []string{"LLM", "信心0%"},
		},
	}
	out := mergeStrategyReview(acct, nil, review)
	if got := decisionsFor(out, "sz000858", "sell"); len(got) != 0 {
		t.Fatalf("五粮液矛盾 sell 不应生效，got %#v", got)
	}
	if got := decisionsFor(out, "sh603179", "sell"); len(got) != 0 {
		t.Fatalf("新泉股份无证据泛化 sell 应被 P1 护栏拒绝，got %#v", got)
	}
	if len(out) != 0 {
		t.Fatalf("两条均应被拒，got %#v", out)
	}
}

// 正常 LLM sell：置信度达标、文字明确提前退出 → 整仓卖出，Reason 前缀“AI复核退出：”。
func TestMergeStrategyReviewNormalSellExitsFullPosition(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh603667", Name: "五洲新春", Shares: 100, CurrentPrice: 61.58},
	}}
	thesis := "RSI14=78.2、近5日+20.3%、20日+33.9%，高位放量长上影且已跌破MA10，建议提前退出"
	review := []model.Decision{{
		Code: "sh603667", Action: "sell", Shares: 1, Confidence: 0.7, Reason: thesis,
		LLMReason: thesis + " | 风险:题材继续发酵则错失涨幅 | 失效:放量收复66.85则重新评估",
	}}
	out := mergeStrategyReview(acct, nil, review)
	got := decisionsFor(out, "sh603667", "sell")
	if len(got) != 1 {
		t.Fatalf("正常 LLM sell 应生效 1 条，got %#v", out)
	}
	d := got[0]
	if d.Shares != 100 || d.Price != 61.58 {
		t.Fatalf("应整仓卖出（100 股 @61.58），got shares=%d price=%v", d.Shares, d.Price)
	}
	if d.Reason != "AI复核退出："+thesis {
		t.Fatalf("Reason 应以“AI复核退出：”为前缀，got %q", d.Reason)
	}
	if !reflect.DeepEqual(d.Signals, []string{"AI复核", "exit"}) {
		t.Fatalf("Signals 不符: %#v", d.Signals)
	}
}

// 置信度门槛：<=0、0.1、0.49 拒绝；0.5（阈值边界）、0.56（现场正常样本下界）、0.7 放行。
func TestSellConfidenceGate(t *testing.T) {
	const thesis = "RSI14=78.2、波动率5.5%，高位放量长上影且已跌破MA10，建议提前退出"
	cases := []struct {
		name       string
		conf       float64
		wantReject bool
		wantReason string
	}{
		{"zero", 0, true, "confidence<=0"},
		{"negative", -0.2, true, "confidence<=0"},
		{"low_0.1", 0.1, true, "confidence<0.5"},
		{"below_threshold_0.49", 0.49, true, "confidence<0.5"},
		{"threshold_0.5", 0.5, false, ""},
		{"min_real_normal_0.56", 0.56, false, ""},
		{"normal_0.7", 0.7, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			acct := &model.Account{Positions: []model.Position{
				{Code: "sh600001", Shares: 300, CurrentPrice: 10},
			}}
			d := model.Decision{Code: "sh600001", Action: "sell", Shares: 100, Confidence: tc.conf, Reason: thesis}
			why := sellRejectReason(d)
			if tc.wantReject && !strings.Contains(why, tc.wantReason) {
				t.Fatalf("sellRejectReason(%v)=%q, want contain %q", tc.conf, why, tc.wantReason)
			}
			if !tc.wantReject && why != "" {
				t.Fatalf("正常 sell（confidence=%v）不应被拒，reason=%q", tc.conf, why)
			}
			out := mergeStrategyReview(acct, nil, []model.Decision{d})
			got := decisionsFor(out, "sh600001", "sell")
			if tc.wantReject {
				if len(got) != 0 {
					t.Fatalf("confidence=%v 的 sell 应被拒绝，got %#v", tc.conf, got)
				}
				return
			}
			if len(got) != 1 || got[0].Shares != 300 {
				t.Fatalf("confidence=%v 的 sell 应整仓生效，got %#v", tc.conf, got)
			}
		})
	}
}

// 高置信度但文字明确“不退出/维持持有”的 sell 同样拒绝。
func TestMergeStrategyReviewHighConfidenceContradictorySellRejected(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 300, CurrentPrice: 10},
	}}
	base := []model.Decision{{Code: "sh600002", Action: "buy", Shares: 100, Reason: "量化草案买入"}}
	review := []model.Decision{{
		Code: "sh600001", Action: "sell", Shares: 300, Confidence: 0.8,
		Reason: "RSI72.7偏高但仍在风险预算内，暂不提前退出",
	}}
	out := mergeStrategyReview(acct, base, review)
	if got := decisionsFor(out, "sh600001", "sell"); len(got) != 0 {
		t.Fatalf("高置信度但文字“暂不提前退出”的 sell 应被拒绝，got %#v", got)
	}
	if !reflect.DeepEqual(out, base) {
		t.Fatalf("被拒绝的 sell 不得改变 base: out=%#v base=%#v", out, base)
	}
	if why := sellRejectReason(review[0]); !strings.Contains(why, "thesis_no_exit") || strings.Contains(why, "confidence") {
		t.Fatalf("应仅因文字矛盾被拒，got %q", why)
	}
}

// 明确“不退出”短语表：均应在高置信度下被拒绝。
func TestSellNoExitPhrasesRejected(t *testing.T) {
	theses := []string{
		trace375Sz000858Thesis,
		"不列入本轮决策：草案持有，暂不提前退出",
		"RSI72.7偏高，但暂不提前退出",
		"不提前退出，等待反弹",
		"暂不退出",
		"不建议退出，风险可控",
		"不卖出",
		"暂不卖出",
		"不建议卖出，继续观察",
		"维持持有",
		"维持持有，等待反弹",
		"继续持有",
		"继续持有，等待反弹",
		"不退出",
		"不纳入本轮决策",
		"无需退出",
		"不减持",
		"不减仓",
	}
	for _, thesis := range theses {
		d := model.Decision{Code: "sh600001", Action: "sell", Shares: 300, Confidence: 0.8, Reason: thesis}
		if why := sellRejectReason(d); why == "" {
			t.Errorf("矛盾 sell 应被拒绝: thesis=%q", thesis)
		}
		if !strings.Contains(sellRejectReason(d), "thesis_") {
			t.Errorf("拒绝原因应标记为文字矛盾: thesis=%q reason=%q", thesis, sellRejectReason(d))
		}
		acct := &model.Account{Positions: []model.Position{{Code: "sh600001", Shares: 300, CurrentPrice: 10}}}
		if out := mergeStrategyReview(acct, nil, []model.Decision{d}); len(out) != 0 {
			t.Errorf("矛盾 sell 不得进入 out: thesis=%q out=%#v", thesis, out)
		}
	}
}

// P1：提前退出必须给出可追溯重大负面证据或明确技术破位，泛化理由直接拒绝。
func TestSellGenericReasonRejected(t *testing.T) {
	theses := []string{
		"RSI14=78.2、波动率5.5%，高位放量长上影，建议提前退出",
		"市场转 bear、量比0.7偏低且个股过热，建议提前退出",
		"游资炒作涨幅过大，已明显过热，落袋为安",
		"维持持有，等待反弹",
	}
	for _, thesis := range theses {
		d := model.Decision{Code: "sh600001", Action: "sell", Shares: 300, Confidence: 0.8, Reason: thesis}
		if why := sellRejectReason(d); !strings.Contains(why, "no_traceable_exit_evidence") {
			t.Errorf("泛化提前退出理由应被拒: thesis=%q reason=%q", thesis, why)
		}
		acct := &model.Account{Positions: []model.Position{{Code: "sh600001", Shares: 300, CurrentPrice: 10}}}
		if out := mergeStrategyReview(acct, nil, []model.Decision{d}); len(out) != 0 {
			t.Errorf("无证据 sell 不得进入 out: thesis=%q out=%#v", thesis, out)
		}
	}
	// 重大负面证据与技术破位两类均放行。
	for _, thesis := range []string{
		"公告业绩预亏，公司下调全年业绩指引，提前退出",
		"放量跌破MA10与20日支撑，技术破位提前退出",
	} {
		d := model.Decision{Code: "sh600001", Action: "sell", Shares: 300, Confidence: 0.8, Reason: thesis}
		if why := sellRejectReason(d); why != "" {
			t.Errorf("有证据的 sell 不应被拒: thesis=%q reason=%q", thesis, why)
		}
	}
}

// 防误伤：正常 sell 文本（含“继续持有”比较句、“不宜继续持有”、“不排除/若…则”、
// “草案列为持有，但提前退出”等）必须放行。
func TestSellNormalPhrasesNotRejected(t *testing.T) {
	theses := []string{
		// 真实样本 trace 287 sh603662：含“兑现胜率高于继续持有”。
		"草案列为持有，但复核后决定提前退出：get_indicators显示RSI14=67.94、近5日+17.52%、近20日+28.13%、波动率5.85%；今日最高64.3后回落至63.13，量比0.70，属缩量滞涨；现价63.13仅比成本61.72高2.3%，目标价80.16隐含涨幅+27%，在bear市场下且已跌破MA10，兑现胜率高于继续持有。",
		// 真实样本 decision_logs.id=360：含“不宜继续持有”。
		"沿用前次退出计划：get_indicators显示RSI14=67.94、近5日+17.52%，bear状态下且已跌破MA10，不宜继续持有高波动题材仓，锁定+2.28%浮盈",
		// 真实样本 trace 274 sh603051：仅“先离场”，无“退出”字样。
		"草案标注入选日为“量价脉冲”高波动型，现价28.94已低于成本28.50上方但转跌-1.87%，bear环境下高波动小市值题材股回撤风险大，止损24.67距现价-14.7%过宽，且已跌破MA10，先离场控制单笔损失",
		// 真实样本 trace 310 sh603662：无显式“退出/卖出”动词，靠风险与超买。
		"量化工具确认RSI14=66.9、近5日+15.4%、近20日+25.8%、波动率5.9%；现价61.98仅浮盈+0.42%，价格贴近成本，但与MA20（53.84）偏离15%，意味着一旦回撤，会先损失全部浮盈；bear状态下且已跌破MA10，不宜为尚未实现的收益承担过大的波动风险。",
		// “维持持有”+明确退出意图，不矛盾。
		"草案维持持有，但RSI14=78.2、波动率5.5%，且已跌破MA10，建议提前退出",
		// “不排除/若…则”不是“不退出”。
		"不排除提前退出，当前已跌破MA10，若RSI继续走高则清仓",
		"若跌破MA5则提前退出，当前RSI14=78.2",
	}
	for _, thesis := range theses {
		d := model.Decision{Code: "sh600001", Action: "sell", Shares: 300, Confidence: 0.7, Reason: thesis}
		if why := sellRejectReason(d); why != "" {
			t.Errorf("正常 sell 被误伤: thesis=%q reason=%q", thesis, why)
		}
		acct := &model.Account{Positions: []model.Position{{Code: "sh600001", Shares: 300, CurrentPrice: 10}}}
		if out := mergeStrategyReview(acct, nil, []model.Decision{d}); len(decisionsFor(out, "sh600001", "sell")) != 1 {
			t.Errorf("正常 sell 应生效: thesis=%q out=%#v", thesis, out)
		}
	}
}

// 风险/失效段中的条件句不参与 sell 判定（真实样本风险常见“卖出将放弃…”“100股即清仓”）。
func TestSellRiskInvalidationSectionDoesNotFalseReject(t *testing.T) {
	thesis := "量化工具确认RSI14=66.9、近5日+15.4%、波动率5.9%；现价61.98仅浮盈+0.42%且已跌破MA10，bear状态下不宜承担过大波动风险。"
	d := model.Decision{
		Code: "sh603662", Action: "sell", Shares: 100, Confidence: 0.6, Reason: thesis,
		LLMReason: thesis + " | 风险:卖出将放弃潜在题材弹性；100股即清仓，组合降至5只 | 失效:若次日放量站上64.3则不追高；跌破MA5确认退出",
	}
	if why := sellRejectReason(d); why != "" {
		t.Fatalf("风险/失效段不应触发误拒，reason=%q", why)
	}
}

// buy 文字与“批准”矛盾 → 转为 hold 否决该笔买入；正常 buy 仍放行。
func TestMergeStrategyReviewContradictoryBuyVetoed(t *testing.T) {
	acct := &model.Account{}
	base := []model.Decision{
		{Code: "sh600000", Action: "buy", Shares: 300, Reason: "量化草案买入"},
		{Code: "sh600001", Action: "buy", Shares: 200, Reason: "量化草案买入"},
		{Code: "sh600002", Action: "buy", Shares: 100, Reason: "量化草案买入"},
	}
	baseBefore := append([]model.Decision(nil), base...)
	review := []model.Decision{
		{Code: "sh600000", Action: "buy", Confidence: 0.7, Reason: "基本面恶化，不建议买入"},
		{Code: "sh600001", Action: "buy", Confidence: 0.7, Reason: "风险过高，予以否决"},
		{Code: "sh600002", Action: "buy", Confidence: 0.7, Reason: "评分82居首，未检索到负面，批准买入"},
		// 草案外代码即使文字矛盾也不得新增买入。
		{Code: "sh600003", Action: "buy", Confidence: 0.8, Reason: "不建议买入"},
	}
	out := mergeStrategyReview(acct, base, review)
	if got := decisionsFor(out, "sh600000", "buy"); len(got) != 0 {
		t.Fatalf("“不建议买入”的 buy 应转为 hold 否决，got %#v", got)
	}
	if got := decisionsFor(out, "sh600001", "buy"); len(got) != 0 {
		t.Fatalf("“予以否决”的 buy 应转为 hold 否决，got %#v", got)
	}
	if got := decisionsFor(out, "sh600002", "buy"); len(got) != 1 {
		t.Fatalf("正常 buy 应放行，got %#v", out)
	}
	if got := decisionsFor(out, "sh600003", "buy"); len(got) != 0 {
		t.Fatalf("LLM 不得新增草案外买入，got %#v", got)
	}
	if len(out) != 1 || out[0].Code != "sh600002" {
		t.Fatalf("out 应仅保留 sh600002 买入，got %#v", out)
	}
	if !reflect.DeepEqual(base, baseBefore) {
		t.Fatalf("mergeStrategyReview 不得原地修改 base: %#v", base)
	}
}

// buy 矛盾/放行短语表；裸“否决/回避/放弃”排除“不因涨幅否决”“回避追高”等正常买入理由。
func TestBuyVetoReason(t *testing.T) {
	contradict := []string{
		"不建议买入",
		"不应买入，风险偏高",
		"该股业绩暴雷，否决",
		"风险收益不对称，回避",
		"放弃本次买入",
		"不买",
		"不批准该笔",
		"回避该股",
		"不予批准",
		"未检索到利好，否决",
		"风险不可控，建议回避",
		"风险不可控故否决",
	}
	for _, thesis := range contradict {
		d := model.Decision{Code: "sh600000", Action: "buy", Confidence: 0.7, Reason: thesis}
		if why := buyVetoReason(d); why == "" {
			t.Errorf("矛盾 buy 应被否决: thesis=%q", thesis)
		}
	}

	ok := []string{
		// 真实样本：normal buy 含“否决”但被“不因”否定。
		"评分81，量价脉冲，今日放量涨7.5%收12.19接近涨停，未检索到立案、减持、业绩暴雷等可追溯负面证据，故不因涨幅大否决",
		"评分79，量比2.45放量明显；尚未见重大负面公告，按规则不因涨幅否决，但信心下调",
		"评分77，量价脉冲，未检索到公司层面重大负面公告，按规则不因涨幅本身否决，批准买入但降低信心",
		"评分82居首，波动率仅1.7%最低，未检索到负面，批准买入",
		"高股息防御，回避追高，当前价位分批买入",
		"不放弃买入机会，批准",
		"未否决该买入，按草案执行",
		"不建议否决该买入，按草案执行",
		"草案为熊市受控低吸卫星仓，评分55≥45、盈亏比2.61≥1.8、2日EV-0.09%≥-0.5%，三项卫星门槛均满足，按规则不得仅因EV2为负否决；系统限价买区低吸，批准买入",
		"按规则不得因EV2为负而否决该卫星仓买入",
	}
	for _, thesis := range ok {
		d := model.Decision{Code: "sh600000", Action: "buy", Confidence: 0.7, Reason: thesis}
		if why := buyVetoReason(d); why != "" {
			t.Errorf("正常 buy 被误判为矛盾: thesis=%q reason=%q", thesis, why)
		}
	}
}

// buy 判定只看 thesis；LLMReason 的风险/失效段不参与，避免条件句误否决。
func TestBuyRiskInvalidationSectionDoesNotVeto(t *testing.T) {
	thesis := "未检索到重大负面证据，按规则不因涨幅大否决，批准买入"
	d := model.Decision{
		Code: "sh600000", Action: "buy", Confidence: 0.7, Reason: thesis,
		LLMReason: thesis + " | 风险:若跌破MA5则回避加仓；不放弃止损纪律 | 失效:跌破止损离场",
	}
	if why := buyVetoReason(d); why != "" {
		t.Fatalf("风险/失效段不应导致 buy 被否决，reason=%q", why)
	}
}

// hold 文字明确“建议卖出/应退出/清仓”时：保持 hold 否决买入、不新增卖出，仅记录日志。
func TestMergeStrategyReviewHoldContradictionKeepsVetoNoNewSell(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600002", Shares: 200, CurrentPrice: 20},
		{Code: "sh600003", Shares: 100, CurrentPrice: 10},
	}}
	base := []model.Decision{
		{Code: "sh600000", Action: "buy", Shares: 300, Reason: "量化草案买入"},
		{Code: "sh600002", Action: "buy", Shares: 100, Reason: "量化草案加仓"},
	}
	review := []model.Decision{
		{Code: "sh600000", Action: "hold", Confidence: 0.8, Reason: "建议卖出该股，清仓"},
		{Code: "sh600002", Action: "hold", Confidence: 0.8, Reason: "应退出，建议清仓"},
		{Code: "sh600003", Action: "hold", Confidence: 0.8, Reason: "继续持有，暂不卖出"},
	}
	out := mergeStrategyReview(acct, base, review)
	if len(out) != 0 {
		t.Fatalf("hold 应否决 base 买入且不得新增卖出，got %#v", out)
	}
	for _, code := range []string{"sh600000", "sh600002", "sh600003"} {
		if got := decisionsFor(out, code, "sell"); len(got) != 0 {
			t.Fatalf("hold 文字不得推断新增卖出 %s: %#v", code, got)
		}
	}
}

func TestHoldContradictionReason(t *testing.T) {
	contradict := []string{
		"建议卖出", "应卖出该股", "应当卖出，锁定利润", "清仓",
		"建议清仓离场", "应退出", "立即退出", "全仓卖出", "建议减持", "确认退出",
	}
	for _, thesis := range contradict {
		d := model.Decision{Code: "sh600000", Action: "hold", Confidence: 0.8, Reason: thesis}
		if why := holdContradictionReason(d); why == "" {
			t.Errorf("hold 文字含退出语义应被标记: thesis=%q", thesis)
		}
	}
	ok := []string{
		"继续持有，暂不卖出",
		"草案列持有，不提前卖出，维持草案持有",
		"草案建议0股，bear状态只执行持仓退出",
		"草案无卖出信号",
		"暂不清仓，继续持有",
		"不建议清仓，继续观察",
		"否决：公司有扇贝存货异常及证监会行政处罚历史，风险收益不匹配",
	}
	for _, thesis := range ok {
		d := model.Decision{Code: "sh600000", Action: "hold", Confidence: 0.8, Reason: thesis}
		if why := holdContradictionReason(d); why != "" {
			t.Errorf("正常 hold 不应被标记: thesis=%q reason=%q", thesis, why)
		}
	}
}

// 既有语义：LLM 不得否决策略硬止损；LLM 只能退出已持仓且未被策略卖出的代码；
// 重复/越界 sell 不覆盖策略卖单。
func TestMergeStrategyReviewKeepsHardStopsAndPositionScope(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 1000, CurrentPrice: 10},
		{Code: "sh600002", Shares: 500, CurrentPrice: 20},
	}}
	base := []model.Decision{
		{Code: "sh600000", Action: "buy", Shares: 300, Reason: "量化买入草案"},
		{Code: "sh600001", Action: "sell", Shares: 1000, Reason: "策略止损：跌破止损", Signals: []string{"策略", "stop"}},
	}
	review := []model.Decision{
		{Code: "sh600001", Action: "hold", Confidence: 0.9, Reason: "基本面尚可"},         // 不得否决硬止损
		{Code: "sh600001", Action: "sell", Confidence: 0.8, Reason: "复核也建议提前退出"},     // 不得覆盖策略卖单
		{Code: "sh600002", Action: "sell", Confidence: 0.7, Reason: "跌破MA10，建议提前退出"}, // 正常提前退出
		{Code: "sh600003", Action: "sell", Confidence: 0.8, Reason: "跌破MA10，建议提前退出"}, // 未持仓，忽略
	}
	out := mergeStrategyReview(acct, base, review)
	stops := decisionsFor(out, "sh600001", "sell")
	if len(stops) != 1 {
		t.Fatalf("策略硬止损应保留且不重复，got %#v", stops)
	}
	if stops[0].Reason != "策略止损：跌破止损" || !reflect.DeepEqual(stops[0].Signals, []string{"策略", "stop"}) {
		t.Fatalf("LLM 不得改写策略卖单，got %#v", stops[0])
	}
	if got := decisionsFor(out, "sh600003", "sell"); len(got) != 0 {
		t.Fatalf("LLM 不得卖出未持仓代码，got %#v", got)
	}
	extra := decisionsFor(out, "sh600002", "sell")
	if len(extra) != 1 || extra[0].Shares != 500 || !strings.HasPrefix(extra[0].Reason, "AI复核退出：") {
		t.Fatalf("LLM 应整仓卖出已持仓且未策略卖出的 sh600002，got %#v", extra)
	}
	if buys := decisionsFor(out, "sh600000", "buy"); len(buys) != 1 {
		t.Fatalf("无 hold 的 base 买入应保留，got %#v", out)
	}
}

// P1：Reason 为空时没有可追溯退出证据，默认拒绝（不再生成无依据的“AI复核提前退出”）。
func TestMergeStrategyReviewEmptyReasonRejected(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{{Code: "sh600001", Shares: 100, CurrentPrice: 10}}}
	review := []model.Decision{{Code: "sh600001", Action: "sell", Confidence: 0.7}}
	out := mergeStrategyReview(acct, nil, review)
	if got := decisionsFor(out, "sh600001", "sell"); len(got) != 0 {
		t.Fatalf("空 Reason 无退出证据应被拒绝，got %#v", got)
	}
	if why := sellRejectReason(review[0]); !strings.Contains(why, "no_traceable_exit_evidence") {
		t.Fatalf("应命中 no_traceable_exit_evidence，got %q", why)
	}
}

// 现场快照回归语料（2026-12-16 ai_traces.raw_json 可回收的 120 条复核决定：
// 31 sell / 58 buy / 31 hold）：
//   - P1 收紧后仅 5 条含可追溯证据/明确破位的 sell 放行并整仓生效；
//   - 其余 25 条旧版“RSI超买/bear/量比低/过热/放量长上影”泛化卖出被 no_traceable_exit_evidence 拦截；
//   - 事故样本 trace 375 sz000858（confidence=0、thesis“暂不提前退出”）同时命中零置信度与文字矛盾；
//   - 58 条 buy 零误判（含“不因涨幅/涨幅本身否决”等真实表述）；
//   - 31 条 hold 零误标记。
func TestReviewGuardCorpusMatchesSnapshot(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "llm_review_corpus.json"))
	if err != nil {
		t.Fatalf("读取回归语料失败: %v", err)
	}
	type corpusItem struct {
		Trace        int     `json:"trace"`
		Code         string  `json:"code"`
		Action       string  `json:"action"`
		Confidence   float64 `json:"confidence"`
		Thesis       string  `json:"thesis"`
		Risks        string  `json:"risks"`
		Invalidation string  `json:"invalidation"`
	}
	var items []corpusItem
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("解析回归语料失败: %v", err)
	}
	var nSell, nBuy, nHold, nSellRejected int
	for _, it := range items {
		d := model.Decision{
			Code: it.Code, Action: it.Action, Confidence: it.Confidence,
			Reason:    it.Thesis,
			LLMReason: it.Thesis + " | 风险:" + it.Risks + " | 失效:" + it.Invalidation,
			Signals:   []string{"LLM"},
		}
		switch it.Action {
		case "sell":
			nSell++
			why := sellRejectReason(d)
			isIncident := it.Trace == 375 && it.Code == "sz000858" && it.Confidence == 0
			if isIncident {
				nSellRejected++
				if why == "" || !strings.Contains(why, "confidence<=0") || !strings.Contains(why, "thesis_no_exit") {
					t.Errorf("事故样本应同时命中零置信度与文字矛盾，got %q", why)
				}
				acct := &model.Account{Positions: []model.Position{{Code: it.Code, Shares: 100, CurrentPrice: 74.18}}}
				if out := mergeStrategyReview(acct, nil, []model.Decision{d}); len(out) != 0 {
					t.Errorf("事故样本不得生效，got %#v", out)
				}
				continue
			}
			key := fmt.Sprintf("%d|%s|%.2f", it.Trace, it.Code, it.Confidence)
			evidenceAllowed := map[string]bool{
				"104|sh600036|0.62": true, // 持续低于MA20 + 证据支持
				"139|sh600036|0.62": true, // 持续低于MA20 + 主力净流出24.66亿
				"152|sh600036|0.56": true, // 低于MA20 + 可追溯数据
				"270|sh601318|0.62": true, // 跌破MA5与MA20
				"358|sh603051|0.70": true, // 跌破MA5
			}
			acct := &model.Account{Positions: []model.Position{{Code: it.Code, Shares: 100, CurrentPrice: 10}}}
			if !evidenceAllowed[key] {
				nSellRejected++
				if !strings.Contains(why, "no_traceable_exit_evidence") {
					t.Errorf("泛化卖出样本应被 no_traceable_exit_evidence 拦截: trace=%d code=%s conf=%.2f reason=%q",
						it.Trace, it.Code, it.Confidence, why)
				}
				if out := mergeStrategyReview(acct, nil, []model.Decision{d}); len(decisionsFor(out, it.Code, "sell")) != 0 {
					t.Errorf("泛化卖出样本不得生效: trace=%d code=%s out=%#v", it.Trace, it.Code, out)
				}
				continue
			}
			if why != "" {
				t.Errorf("有证据的 sell 样本被误拒: trace=%d code=%s conf=%.2f reason=%q thesis=%q",
					it.Trace, it.Code, it.Confidence, why, it.Thesis)
				continue
			}
			out := mergeStrategyReview(acct, nil, []model.Decision{d})
			got := decisionsFor(out, it.Code, "sell")
			if len(got) != 1 || got[0].Shares != 100 || !strings.HasPrefix(got[0].Reason, "AI复核退出：") {
				t.Errorf("有证据 sell 样本应整仓生效: trace=%d code=%s out=%#v", it.Trace, it.Code, out)
			}
		case "buy":
			nBuy++
			if why := buyVetoReason(d); why != "" {
				t.Errorf("正常 buy 样本被误判为矛盾: trace=%d code=%s reason=%q thesis=%q",
					it.Trace, it.Code, why, it.Thesis)
			}
		case "hold":
			nHold++
			if why := holdContradictionReason(d); why != "" {
				t.Errorf("正常 hold 样本被误标记: trace=%d code=%s reason=%q thesis=%q",
					it.Trace, it.Code, why, it.Thesis)
			}
		default:
			t.Errorf("语料含未知 action: %q (trace=%d code=%s)", it.Action, it.Trace, it.Code)
		}
	}
	if nSell != 31 || nBuy != 58 || nHold != 31 || nSellRejected != 26 {
		t.Fatalf("语料条数不符: sell=%d(应31) buy=%d(应58) hold=%d(应31) 拦截=%d(应26: 25泛化+1事故)",
			nSell, nBuy, nHold, nSellRejected)
	}
}

// P0-05c：单轮 LLM 额外整仓退出上限 2 只。
// 5 条有效 sell → 仅保留 confidence 最高的 2 条；同分保持 review 原顺序；
// 被拒的 3 条不进入 out、不改变 base；保留项整仓/市价/Reason 前缀正确。
func TestMergeStrategyReviewCapsLLMExitsAtTwo(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 100, CurrentPrice: 10},
		{Code: "sh600002", Shares: 200, CurrentPrice: 11},
		{Code: "sh600003", Shares: 300, CurrentPrice: 12},
		{Code: "sh600004", Shares: 400, CurrentPrice: 13},
		{Code: "sh600005", Shares: 500, CurrentPrice: 14},
	}}
	base := []model.Decision{
		{Code: "sh600010", Action: "buy", Shares: 300, Reason: "量化草案买入", Signals: []string{"策略", "entry"}},
	}
	baseBefore := append([]model.Decision(nil), base...)
	review := []model.Decision{
		{Code: "sh600001", Action: "sell", Confidence: 0.60, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600004", Action: "sell", Confidence: 0.90, Reason: "跌破MA10，建议提前退出"}, // 同分靠前
		{Code: "sh600003", Action: "sell", Confidence: 0.70, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600002", Action: "sell", Confidence: 0.90, Reason: "跌破MA10，建议提前退出"}, // 同分靠后
		{Code: "sh600005", Action: "sell", Confidence: 0.65, Reason: "跌破MA10，建议提前退出"},
	}
	out := mergeStrategyReview(acct, base, review)

	sells := sellsIn(out)
	if len(sells) != 2 {
		t.Fatalf("5 条有效 sell 应只保留 2 条，got %d: %#v", len(sells), sells)
	}
	// confidence 降序；0.90 同分时 sh600004 在 review 中先出现，应排在 sh600002 前。
	if sells[0].Code != "sh600004" || sells[1].Code != "sh600002" {
		t.Fatalf("应按 confidence 降序保留前 2（同分保持 review 原顺序），got [%s %s]", sells[0].Code, sells[1].Code)
	}
	for _, code := range []string{"sh600001", "sh600003", "sh600005"} {
		if got := decisionsFor(out, code, "sell"); len(got) != 0 {
			t.Fatalf("超出上限的 %s sell 应被拒绝，got %#v", code, got)
		}
	}
	// 保留项：整仓、持仓现价、AI复核退出前缀、强制市价。
	if sells[0].Shares != 400 || sells[0].Price != 13 || !strings.HasPrefix(sells[0].Reason, "AI复核退出：") {
		t.Fatalf("sh600004 决策字段不符: %#v", sells[0])
	}
	if sells[0].OrderType != "" || sells[0].LimitPrice != 0 {
		t.Fatalf("LLM 提前退出必须清空 OrderType/LimitPrice: %#v", sells[0])
	}
	// base 不被改变：买入保留，base 切片未被原地修改。
	if got := decisionsFor(out, "sh600010", "buy"); len(got) != 1 {
		t.Fatalf("base 买入应保留，got %#v", out)
	}
	if !reflect.DeepEqual(base, baseBefore) {
		t.Fatalf("mergeStrategyReview 不得原地修改 base: %#v", base)
	}
}

// 3 条有效 sell → 保留 confidence 最高的 2 条、拒绝最低 1 条并输出指定日志。
func TestMergeStrategyReviewCapThreeToTwoAndLog(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 100, CurrentPrice: 10},
		{Code: "sh600002", Shares: 200, CurrentPrice: 20},
		{Code: "sh600003", Shares: 300, CurrentPrice: 30},
	}}
	review := []model.Decision{
		{Code: "sh600001", Action: "sell", Confidence: 0.90, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600002", Action: "sell", Confidence: 0.60, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600003", Action: "sell", Confidence: 0.80, Reason: "跌破MA10，建议提前退出"},
	}
	var buf bytes.Buffer
	oldLog := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(oldLog)

	out := mergeStrategyReview(acct, nil, review)
	if sells := sellsIn(out); len(sells) != 2 {
		t.Fatalf("out 只应含 2 条卖出，got %#v", out)
	}
	if got := decisionsFor(out, "sh600001", "sell"); len(got) != 1 {
		t.Fatalf("0.90 的 sh600001 应保留，got %#v", out)
	}
	if got := decisionsFor(out, "sh600003", "sell"); len(got) != 1 {
		t.Fatalf("0.80 的 sh600003 应保留，got %#v", out)
	}
	if got := decisionsFor(out, "sh600002", "sell"); len(got) != 0 {
		t.Fatalf("0.60 的 sh600002 应被上限拒绝，got %#v", got)
	}
	logs := buf.String()
	if !strings.Contains(logs, "单轮降仓上限 2 只，拒绝额外复核退出") || !strings.Contains(logs, "code=sh600002") {
		t.Fatalf("应记录上限拒绝日志（含 code=sh600002），got %q", logs)
	}
	if strings.Contains(logs, "code=sh600001") || strings.Contains(logs, "code=sh600003") {
		t.Fatalf("保留项不应出现在上限拒绝日志，got %q", logs)
	}
}

// 2 条有效 sell → 全部保留（cap=2 不误伤）。
func TestMergeStrategyReviewCapTwoSellsKeepsBoth(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 100, CurrentPrice: 10},
		{Code: "sh600002", Shares: 200, CurrentPrice: 20},
	}}
	base := []model.Decision{{Code: "sh600010", Action: "buy", Shares: 100, Reason: "量化草案买入"}}
	review := []model.Decision{
		{Code: "sh600001", Action: "sell", Confidence: 0.60, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600002", Action: "sell", Confidence: 0.70, Reason: "跌破MA10，建议提前退出"},
	}
	out := mergeStrategyReview(acct, base, review)
	sells := sellsIn(out)
	if len(sells) != 2 {
		t.Fatalf("2 条有效 sell 应全部保留，got %#v", out)
	}
	if len(out) != 3 || out[0].Code != "sh600010" {
		t.Fatalf("base 买入应排在最前并保留，got %#v", out)
	}
	// 输出按 confidence 降序（稳定排序，确定性）。
	if out[1].Code != "sh600002" || out[2].Code != "sh600001" {
		t.Fatalf("LLM 卖出应按 confidence 降序输出，got [%s %s]", out[1].Code, out[2].Code)
	}
}

// 策略自身卖单（base）不受 2 只上限限制、不计入额度、原字段（含限价单字段）不变；
// 策略已有 2 条卖单时，LLM 仍可额外卖 2 只。
func TestMergeStrategyReviewStrategySellsNotCountedInCap(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 100, CurrentPrice: 10},
		{Code: "sh600002", Shares: 200, CurrentPrice: 20},
		{Code: "sh600003", Shares: 300, CurrentPrice: 30},
		{Code: "sh600004", Shares: 400, CurrentPrice: 40},
		{Code: "sh600005", Shares: 500, CurrentPrice: 50},
		{Code: "sh600006", Shares: 600, CurrentPrice: 60},
	}}
	base := []model.Decision{
		{Code: "sh600010", Action: "buy", Shares: 100, Reason: "量化草案买入"},
		{Code: "sh600001", Action: "sell", Shares: 100, Price: 10, Reason: "策略止损：跌破止损", Signals: []string{"策略", "stop"}, OrderType: "limit", LimitPrice: 9.95},
		{Code: "sh600002", Action: "sell", Shares: 200, Price: 20, Reason: "分批止盈②：达到1.8R", Signals: []string{"策略", "take"}},
	}
	baseBefore := append([]model.Decision(nil), base...)
	review := []model.Decision{
		// 策略已卖出的 sh600001：不占额度、不覆盖策略卖单（即使 confidence 最高）。
		{Code: "sh600001", Action: "sell", Confidence: 0.99, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600003", Action: "sell", Confidence: 0.70, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600004", Action: "sell", Confidence: 0.90, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600005", Action: "sell", Confidence: 0.80, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600006", Action: "sell", Confidence: 0.60, Reason: "跌破MA10，建议提前退出"},
	}
	out := mergeStrategyReview(acct, base, review)

	// 策略卖单：2 条均保留且字段不被 LLM 改写（sh600001 不重复、不出现“AI复核退出”）。
	stop := decisionsFor(out, "sh600001", "sell")
	if len(stop) != 1 || stop[0].Reason != "策略止损：跌破止损" || stop[0].OrderType != "limit" || stop[0].LimitPrice != 9.95 {
		t.Fatalf("策略卖单 sh600001 应原样保留且不重复，got %#v", stop)
	}
	take := decisionsFor(out, "sh600002", "sell")
	if len(take) != 1 || take[0].Reason != "分批止盈②：达到1.8R" {
		t.Fatalf("策略卖单 sh600002 应原样保留，got %#v", take)
	}
	// 策略已占 2 条卖单，LLM 仍可额外卖 2 只：有效候选 sh600003(.70)/sh600004(.90)/sh600005(.80)/sh600006(.60)
	// → 保留 sh600004(.90)、sh600005(.80)；拒绝 sh600003、sh600006。
	if got := decisionsFor(out, "sh600004", "sell"); len(got) != 1 || got[0].Shares != 400 {
		t.Fatalf("策略卖单不应占用上限，sh600004 应作为 LLM 额外退出生效，got %#v", out)
	}
	if got := decisionsFor(out, "sh600005", "sell"); len(got) != 1 || got[0].Shares != 500 {
		t.Fatalf("策略卖单不应占用上限，sh600005 应作为 LLM 额外退出生效，got %#v", out)
	}
	for _, code := range []string{"sh600003", "sh600006"} {
		if got := decisionsFor(out, code, "sell"); len(got) != 0 {
			t.Fatalf("超出 LLM 额外上限的 %s 应被拒，got %#v", code, got)
		}
	}
	// 总计：base 买入 1 + 策略卖单 2 + LLM 额外退出 2 = 5；base 切片未被原地修改。
	if len(out) != 5 {
		t.Fatalf("out 应为 1 买 + 2 策略卖 + 2 LLM 卖，got %d: %#v", len(out), out)
	}
	if got := decisionsFor(out, "sh600010", "buy"); len(got) != 1 {
		t.Fatalf("base 买入应保留，got %#v", out)
	}
	if !reflect.DeepEqual(base, baseBefore) {
		t.Fatalf("mergeStrategyReview 不得原地修改 base: %#v", base)
	}
}

// 重复 code 去重：同 code 保留 confidence 最高者、只占 1 个额度、只产生 1 条卖出；
// 重复出现不消耗额外名额（2 个不同 code 均保留）。
func TestMergeStrategyReviewCapDedupeCodes(t *testing.T) {
	t.Run("重复code只占一个额度且保留最高置信度", func(t *testing.T) {
		acct := &model.Account{Positions: []model.Position{
			{Code: "sh600001", Shares: 100, CurrentPrice: 10},
			{Code: "sh600002", Shares: 200, CurrentPrice: 20},
			{Code: "sh600003", Shares: 300, CurrentPrice: 30},
		}}
		review := []model.Decision{
			{Code: "sh600001", Action: "sell", Confidence: 0.60, Reason: "跌破MA10，建议提前退出"},
			{Code: "sh600001", Action: "sell", Confidence: 0.90, Reason: "跌破MA10，建议提前退出"},
			{Code: "sh600002", Action: "sell", Confidence: 0.80, Reason: "跌破MA10，建议提前退出"},
			{Code: "sh600003", Action: "sell", Confidence: 0.70, Reason: "跌破MA10，建议提前退出"},
		}
		out := mergeStrategyReview(acct, nil, review)
		one := decisionsFor(out, "sh600001", "sell")
		if len(one) != 1 || one[0].Confidence != 0.90 || one[0].Shares != 100 {
			t.Fatalf("sh600001 应去重为 1 条且保留 0.90 置信度，got %#v", one)
		}
		if len(decisionsFor(out, "sh600002", "sell")) != 1 {
			t.Fatalf("sh600002 应保留，got %#v", out)
		}
		if len(decisionsFor(out, "sh600003", "sell")) != 0 {
			t.Fatalf("去重后 3 个代码应取前 2，sh600003 应被拒，got %#v", out)
		}
		if len(out) != 2 {
			t.Fatalf("应只输出 2 条卖出，got %#v", out)
		}
	})

	t.Run("重复code不消耗额外名额", func(t *testing.T) {
		acct := &model.Account{Positions: []model.Position{
			{Code: "sh600001", Shares: 100, CurrentPrice: 10},
			{Code: "sh600002", Shares: 200, CurrentPrice: 20},
		}}
		review := []model.Decision{
			{Code: "sh600001", Action: "sell", Confidence: 0.90, Reason: "跌破MA10，建议提前退出"},
			{Code: "sh600001", Action: "sell", Confidence: 0.80, Reason: "跌破MA10，建议提前退出"},
			{Code: "sh600002", Action: "sell", Confidence: 0.70, Reason: "跌破MA10，建议提前退出"},
		}
		out := mergeStrategyReview(acct, nil, review)
		one := decisionsFor(out, "sh600001", "sell")
		if len(one) != 1 || one[0].Confidence != 0.90 {
			t.Fatalf("sh600001 应去重保留 0.90，got %#v", one)
		}
		if len(decisionsFor(out, "sh600002", "sell")) != 1 {
			t.Fatalf("重复 code 不应消耗名额，sh600002 应保留，got %#v", out)
		}
		if len(out) != 2 {
			t.Fatalf("去重后 2 个代码应全部保留，got %#v", out)
		}
	})
}

// P0-05c：LLM 提前退出强制市价（清空 OrderType/LimitPrice）；策略卖单原字段不动。
func TestMergeStrategyReviewForcesMarketOrderForLLMExit(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 100, CurrentPrice: 10},
		{Code: "sh600002", Shares: 200, CurrentPrice: 20},
		{Code: "sh600003", Shares: 300, CurrentPrice: 30},
	}}
	base := []model.Decision{
		{Code: "sh600001", Action: "sell", Shares: 100, Price: 10, OrderType: "limit", LimitPrice: 9.95,
			Reason: "策略止损：跌破止损", Signals: []string{"策略", "stop"}},
		{Code: "sh600010", Action: "buy", Shares: 100, OrderType: "limit", LimitPrice: 8.88, Reason: "量化草案买入"},
	}
	baseBefore := append([]model.Decision(nil), base...)
	review := []model.Decision{
		{Code: "sh600002", Action: "sell", Shares: 200, Confidence: 0.80, OrderType: "limit", LimitPrice: 21.5,
			Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600003", Action: "sell", Shares: 300, Confidence: 0.70, OrderType: "market", LimitPrice: 29.5,
			Reason: "跌破MA10，建议提前退出"},
	}
	out := mergeStrategyReview(acct, base, review)

	// 策略卖单/买单原字段保持不变（含限价字段）。
	stop := decisionsFor(out, "sh600001", "sell")
	if len(stop) != 1 || stop[0].OrderType != "limit" || stop[0].LimitPrice != 9.95 || stop[0].Shares != 100 {
		t.Fatalf("策略卖单原字段不得被改写，got %#v", stop)
	}
	buy := decisionsFor(out, "sh600010", "buy")
	if len(buy) != 1 || buy[0].OrderType != "limit" || buy[0].LimitPrice != 8.88 {
		t.Fatalf("base 买入原字段不得被改写，got %#v", buy)
	}
	// LLM 提前退出：无论模型输出 limit 还是残留 limit_price，均强制市价。
	for _, code := range []string{"sh600002", "sh600003"} {
		got := decisionsFor(out, code, "sell")
		if len(got) != 1 {
			t.Fatalf("LLM 提前退出 %s 应生效，got %#v", code, out)
		}
		d := got[0]
		if d.OrderType != "" || d.LimitPrice != 0 {
			t.Fatalf("LLM 提前退出 %s 必须清空 OrderType/LimitPrice，got order_type=%q limit_price=%v", code, d.OrderType, d.LimitPrice)
		}
		if !strings.HasPrefix(d.Reason, "AI复核退出：") {
			t.Fatalf("LLM 提前退出 %s Reason 前缀不符: %q", code, d.Reason)
		}
	}
	if !reflect.DeepEqual(base, baseBefore) {
		t.Fatalf("mergeStrategyReview 不得原地修改 base: %#v", base)
	}
}

// 稳定排序纯函数：confidence 降序，同分严格保持入参顺序；超出上限的按排序后顺序拒绝。
func TestSelectLLMExitsStableTieAndCap(t *testing.T) {
	in := []model.Decision{
		{Code: "sh600001", Confidence: 0.80},
		{Code: "sh600002", Confidence: 0.80},
		{Code: "sh600003", Confidence: 0.90},
		{Code: "sh600004", Confidence: 0.80},
	}
	kept, rejected := selectLLMExits(in)
	if len(kept) != 2 || kept[0].Code != "sh600003" || kept[1].Code != "sh600001" {
		t.Fatalf("kept 应为 [sh600003 .90, sh600001 .80(同分原序)]，got %#v", kept)
	}
	if len(rejected) != 2 || rejected[0].Code != "sh600002" || rejected[1].Code != "sh600004" {
		t.Fatalf("rejected 应为 [sh600002, sh600004]（同分保持原序），got %#v", rejected)
	}
	// 入参不被原地修改。
	if in[0].Code != "sh600001" || in[2].Code != "sh600003" {
		t.Fatalf("selectLLMExits 不得原地修改入参: %#v", in)
	}
}
