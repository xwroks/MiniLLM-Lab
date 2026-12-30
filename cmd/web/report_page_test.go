package main

import (
	"strings"
	"testing"
)

// 玩家端「投资报表」页面结构回归：导航位置、关键容器、按需加载与导出入口。
func TestPlayerReportPageStructure(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	trade := strings.Index(html, `data-s="trade"`)
	ai := strings.Index(html, `data-s="ai"`)
	interact := strings.Index(html, `data-s="interact"`)
	portfolio := strings.Index(html, `data-s="portfolio"`)
	report := strings.Index(html, `data-s="report"`)
	if trade < 0 || ai < 0 || interact < 0 || portfolio < 0 || report < 0 || !(trade < ai && ai < interact && interact < portfolio && portfolio < report) {
		t.Fatalf("导航顺序应为 交易<AI<交互<持仓<报表: trade=%d ai=%d interact=%d portfolio=%d report=%d", trade, ai, interact, portfolio, report)
	}
	for _, want := range []string{
		`<section class="screen" id="s-report">`,
		`id="repPresets"`,
		`id="repStart"`, `id="repEnd"`,
		`onclick="repQuery()"`, `onclick="repExportCSV()"`,
		`id="repKpis"`, `id="repEquityChart"`, `id="repPnlChart"`, `id="repPosBars"`,
		`rep-chart rep-chart-sm" id="repPnlChart"`,
		`.rep-chart svg{display:block;width:100%;height:230px}`,
		`.rep-chart.rep-chart-sm svg{height:180px}`,
		`role="img" aria-label="资产与累计收益走势"`,
		`role="img" aria-label="每日盈亏柱状图"`,
		`id="repDailyRows"`, `id="repMonthlyRows"`, `id="repStockRows"`, `id="repStrategyRows"`, `id="repFlowRows"`, `id="repHoldRows"`, `id="repNotes"`,
		`async function loadReport(){`,
		`function repPreset(r){`,
		`function repQuery(){`,
		`function repEquityChart(daily){`,
		`function repPnlChart(daily){`,
		`function repPosBars(positions, s){`,
		`function repExportCSV(){`,
		`if(s === 'report') loadReport();`,
		`qs = '/api/report?preset=all'`,
		`qs = '/api/report?start='`,
		`repRenderError(e)`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("玩家端报表页缺少 %q", want)
		}
	}
}

func TestPlayerProofAndRankPagesRemoved(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, gone := range []string{
		`id="s-proof"`, `id="s-rank"`, `data-s="proof"`, `data-s="rank"`,
		`function loadProof(`, `function markRankViewed(`, `查看天梯`, `完整榜单`,
	} {
		if strings.Contains(html, gone) {
			t.Errorf("证据页/天梯页残留 %q", gone)
		}
	}
	for _, keep := range []string{
		`function applyRankPayload(`, `function loadRank(){`, `api('/api/rank')`,
	} {
		if !strings.Contains(html, keep) {
			t.Errorf("其它模块引用的排名能力缺失 %q", keep)
		}
	}
}
