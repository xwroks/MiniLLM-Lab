package main

import (
	"strings"
	"testing"
)

// TestFundFlowUIWiring 锁定资金流在各端页面的展示位，避免后续改版把入口弄丢。
func TestFundFlowUIWiring(t *testing.T) {
	player := []string{
		`<div class="home-flow" id="homeFlow"></div>`,
		`function renderHomeFlow(ov)`,
		`renderHomeFlow(ov);`,
		`全市场资金流向`,
		`沪深大盘资金流向`,
		`占两市成交额`,
		`home-flow-bar '+(v>=0?'pos':'neg')`,
		`主力 / 超大 / 大 / 中 / 小单`,
		`marketFundFlowHtml(s)`,
		`tssFlowHtml(q.fund_flow)`,
		`'fund_flow','main_inflow','main_inflow_ratio'`,
		`.home-flow-grid{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));`,
		`.tss-flow{flex:1 1 100%;display:flex;gap:6px;flex-wrap:wrap;align-items:center}`,
	}
	for _, required := range player {
		if !strings.Contains(pageHTML, required) && !strings.Contains(marketCSS+marketHTML+marketJS, required) {
			t.Fatalf("玩家端资金流展示缺失 %q", required)
		}
	}
	admin := []string{
		`<div id="ovFlow">`,
		`<div id="ovFlowRank">`,
		`function ovRenderFlow(d)`,
		`ovRenderFlow(d);`,
		`全市场资金流`,
		`主力资金榜`,
		`function mktSdFlowBlock(s)`,
		`h+=mktSdFlowBlock(s);`,
		`<div class="ov-flow-axis"`,
		`指数口径 · 逐票资金流不可用`,
		`沪深成交额`,
		`.ov-row-flow{grid-template-columns:minmax(0,3fr) minmax(0,2fr)}`,
	}
	for _, required := range admin {
		if !strings.Contains(adminPageHTML, required) {
			t.Fatalf("管理端资金流展示缺失 %q", required)
		}
	}
}

// TestMarketFlowBriefSafeWithoutSnapshot 运营概览在行情未就绪时不能报错，只能少一块数据。
func TestMarketFlowBriefSafeWithoutSnapshot(t *testing.T) {
	a := &app{}
	if got := a.marketFlowBrief(); got != nil {
		t.Fatalf("行情服务缺失时应返回 nil，实际 %v", got)
	}
}
