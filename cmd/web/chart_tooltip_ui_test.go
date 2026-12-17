package main

import (
	"strings"
	"testing"
)

// 管理端与用户端图表悬浮提示回归：所有图表具备 data-chart-tip 命中区，且提示样式随主题变量同步。
func TestAdminChartsHaveThemeSyncedTooltips(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	required := []string{
		`id="admtip"`,
		`#admtip{position:fixed`,
		`background:var(--panel2`,
		`color:var(--text`,
		`#admtip b{color:var(--acc`,
		`admTipFromEvent`,
		`data-chart-tip`,
		`chart-hit`,
		`function ovChartSVG(rows,key,color,chartWidth,label){`,
		`ovChartSVG(rows,m.key,m.color,chartWidth,m.label)`,
		`function ovSparkline(rows){`,
		`function ovDonut(rows,labelFn){`,
		`function mktSdChart(st){`,
		`function v46Spark(bars){`,
		`v46Spark(bars)`,
		`function arepEqChart(hostId,metaId,daily){`,
		`function arepPnlChart(hostId,daily){`,
		`function arepMonthChart(hostId,monthly){`,
		`data-chart-tip="'+esc(allTip)+'"`,
		`data-chart-tip="'+esc(tip)+'"`,
	}
	for _, want := range required {
		if !strings.Contains(html, want) {
			t.Errorf("管理端缺少主题化图表提示要素 %q", want)
		}
	}
	// 不应再依赖原生 <title> 做图表点提示（与主题样式不同步）
	for _, chartFn := range []string{"ovChartSVG", "ovSparkline", "arepEqChart", "arepPnlChart", "arepMonthChart"} {
		idx := strings.Index(html, "function "+chartFn+"(")
		if idx < 0 {
			t.Fatalf("未找到 %s", chartFn)
		}
		end := strings.Index(html[idx:], "\nfunction ")
		seg := html[idx:]
		if end > 0 {
			seg = html[idx : idx+end]
		}
		if strings.Contains(seg, "<title>") {
			t.Errorf("%s 仍使用原生 <title> 提示", chartFn)
		}
	}
}

func TestPlayerChartsHaveThemeSyncedTooltips(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	required := []string{
		`data-chart-tip`,
		`chartTipFromEvent`,
		`.chart-hit{fill:transparent;pointer-events:all;cursor:crosshair}`,
		`#tip .tv-sub{color:var(--tip-sub`,
		`body[class*="theme-"] #tip b{color:var(--text)}`,
		`body[class*="theme-"] #tip .tv-sub{color:var(--muted)}`,
		`function drawProofChart(list){`,
		`function donutChart(host,segs,opt){`,
		`function gaugeChart(host,score,color,label){`,
		`function drawDonut(cash, mv){`,
		`function repEquityChart(daily){`,
		`function repPnlChart(daily){`,
		`id="tierRing" style="--p:12" data-chart-tip=`,
		`ring2.setAttribute('data-chart-tip'`,
		`class="home-range" data-chart-tip=`,
		`data-chart-tip="' + logEsc(allTip) + '"`,
		`data-chart-tip="' + tip + '"/>`,
	}
	for _, want := range required {
		if !strings.Contains(html, want) {
			t.Errorf("玩家端缺少主题化图表提示要素 %q", want)
		}
	}
	// 折线图与 K 线提示文本使用主题化副文本样式，不再硬编码暗色
	if strings.Contains(html, `<span style="color:#7d8ca8">`) {
		t.Error("折线图提示仍硬编码暗色副文本颜色")
	}
	for _, chartFn := range []string{"repEquityChart", "repPnlChart"} {
		idx := strings.Index(html, "function "+chartFn+"(")
		if idx < 0 {
			t.Fatalf("未找到 %s", chartFn)
		}
		end := strings.Index(html[idx:], "\nfunction ")
		seg := html[idx:]
		if end > 0 {
			seg = html[idx : idx+end]
		}
		if strings.Contains(seg, "<title>") {
			t.Errorf("%s 仍使用原生 <title> 提示", chartFn)
		}
	}
}
