package main

import (
	"strings"
	"testing"
)

func TestRiskModeUIPlayerPage(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		// AI 决策页：执行方式与风险风格分区
		`执行方式决定谁下单；风险风格决定选股、仓位与止损的激进程度`,
		`<div class="ai-mode-sub"><span>执行方式</span>`,
		`<div class="ai-mode-sub"><span>风险风格（三选一）</span>`,
		`id="aiModeTabs"`,
		`id="aiRiskSeg"`,
		`id="aiRiskHint"`,
		`id="riskSeg"`,
		`id="riskSegHint"`,
		`id="profileModeSeg"`,
		`id="mandateRiskHint"`,
		// 三选一按钮（AI 决策页）
		`<button type="button" data-r="aggressive" onclick="setRiskMode('aggressive')">风险模式</button>`,
		`<button type="button" data-r="balanced" class="on" onclick="setRiskMode('balanced')">平衡模式</button>`,
		`<button type="button" data-r="conservative" onclick="setRiskMode('conservative')">稳重模式</button>`,
		// 三选一按钮（设置页）
		`<button type="button" data-r="aggressive" onclick="pickRisk('aggressive')">风险模式</button>`,
		`<button type="button" data-r="balanced" class="on" onclick="pickRisk('balanced')">平衡模式</button>`,
		`<button type="button" data-r="conservative" onclick="pickRisk('conservative')">稳重模式</button>`,
		// 设置页文案
		`<label>风险风格</label>`,
		`<label>执行方式</label>`,
		`执行方式决定谁下单：AI建议由你逐条确认采纳，AI自主在授权范围内自动下单`,
		`稳重模式下 AI 自主授权上限自动收紧：总仓位≤60%、单票≤15%、持仓≤6只、日交易≤4笔、日亏损≤2%`,
		`授权里的“止损/止盈”仅记录、不参与执行，实际止损/止盈由策略 ATR/R 规则决定`,
		// JS 状态、常量与函数
		`riskSaved: 'balanced'`,
		`var RISK_MODE_INFO = {`,
		`aggressive: {name:'风险模式', desc:'可接受一定风险，提高风险预算与持仓弹性、放宽选股波动/涨幅限制，追求更高收益弹性。'}`,
		`balanced: {name:'平衡模式', desc:'风险与稳重兼顾，默认推荐。'}`,
		`conservative: {name:'稳重模式', desc:'全部以稳为主，回避 ST/高波动/高估值/小市值与高风险板块，降低仓位与持仓数、提高现金保留并收紧止损。'}`,
		`function applyRiskUI(r)`,
		`function pickRisk(r, silent)`,
		`function setRiskMode(r)`,
		`S.riskSaved = RISK_MODE_INFO[u.risk_level] ? u.risk_level : 'balanced';`,
		`pickRisk(S.riskSaved, true);`,
		`applyRiskUI(S.riskSaved || 'balanced');`,
		`await api('/api/me', {method:'POST', body:{risk_level:r}});`,
		`await loadMe();`,
		`await loadData(true);`,
		`await loadAutopilot();`,
		`renderAITab(true);`,
		`await loadAdvice();`,
		`var canceled = (res && res.canceled_orders) || 0;`,
		`toast('已切换为「' + RISK_MODE_INFO[r].name + '」' + (canceled ? '，已撤销 ' + canceled + ' 笔未成交买单' : ''));`,
		// 切换边界与授权提示
		`切换仅影响后续 AI 决策与新增委托，不强制平仓，不突破资格、T+1、涨跌停等硬约束。`,
		`切换为稳重模式时会自动撤销未成交买单；卖出挂单与已有持仓不受影响。`,
		`总仓位≤60%、单票≤15%、持仓≤6只、日交易≤4笔、日亏损≤2% 的授权上限已生效，保存后继续约束 AI 自主，不会停止运行`,
		`止损/止盈仅记录，不参与执行；实际止损/止盈由策略 ATR/R 规则决定`,
		`授权在合法范围内由你自行设置，模式只影响策略风险预算/选股`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("玩家端缺少 %q", want)
		}
	}
	// 设置页不再使用旧主标签/旧按钮文案。
	for _, forbidden := range []string{
		`<label>风险偏好</label>`,
		`<label>决策模式</label>`,
		`onclick="pickRisk('conservative')">稳健</button>`,
		`onclick="pickRisk('balanced')">均衡</button>`,
		`onclick="pickRisk('aggressive')">激进</button>`,
		// B2：授权止损/止盈仅记录、不参与执行，不得再宣称“已生效”。
		`止损≤5%、止盈≤15% 的授权上限已生效`,
		`止损≤5%、止盈≤15%；仍可设置得更保守`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("玩家端仍包含旧文案 %q", forbidden)
		}
	}
}

func TestRiskModeUIAdminPage(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`var RISK_LABELS={aggressive:'风险模式',balanced:'平衡模式',conservative:'稳重模式'};`,
		`<option value="aggressive">风险模式</option>`,
		`<option value="balanced">平衡模式</option>`,
		`<option value="conservative">稳重模式</option>`,
		`id="userRisk"`,
		`id="editRisk"`,
		`<th>风险风格</th>`,
		`data-struct="risk" onclick="ovStructTab('risk')">风险风格</button>`,
		`for="editRisk">风险风格</label>`,
		`昵称、头像、风险风格即时同步到用户端`,
		`risk:'风险风格'`,
		`暂无风险风格分布`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端缺少 %q", want)
		}
	}
	// 旧风险偏好文案与旧选项标签应已替换，旧 DB key 仍保留。
	for _, forbidden := range []string{
		`风险偏好`,
		`<option value="conservative">保守</option>`,
		`<option value="balanced">均衡</option>`,
		`<option value="aggressive">激进</option>`,
	} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("管理端仍包含旧文案 %q", forbidden)
		}
	}
	// 保持历史数据兼容：三个 DB key 仍出现在筛选与编辑控件中。
	for _, key := range []string{`value="aggressive"`, `value="balanced"`, `value="conservative"`} {
		if strings.Count(html, key) < 2 {
			t.Fatalf("管理端风险控件未保留旧 key %q（出现 %d 次）", key, strings.Count(html, key))
		}
	}
}
