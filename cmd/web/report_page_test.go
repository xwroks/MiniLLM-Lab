package main

import (
	"strings"
	"testing"
)

// 玩家端「投资报表」页面结构回归：导航位置、关键容器、按需加载与导出入口。
func TestPlayerReportPageStructure(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	portfolio := strings.Index(html, `data-s="portfolio"`)
	report := strings.Index(html, `data-s="report"`)
	ai := strings.Index(html, `data-s="ai"`)
	if portfolio < 0 || report < 0 || ai < 0 || !(portfolio < report && report < ai) {
		t.Fatalf("报表导航必须位于持仓与 AI 之间: portfolio=%d report=%d ai=%d", portfolio, report, ai)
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
