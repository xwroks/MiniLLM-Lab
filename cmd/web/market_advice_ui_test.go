package main

import (
	"strings"
	"testing"
)

func TestMarketInspectorShowsInvestmentAdvice(t *testing.T) {
	for _, want := range []string{
		`.mkt-ins-advice{`,
		`.mkt-ins-advice.danger{`,
		`.mia-reasons{`,
		`function marketAdviceHtml(s){`,
		`marketAdviceHtml(s) +`,
		`投资建议`,
		`规则研判`,
		`操作提示`,
		`规则研判`,
	} {
		if !strings.Contains(marketCSS+marketJS, want) {
			t.Fatalf("个股检查器缺少投资建议展示：%q", want)
		}
	}
}

func TestMarketInspectorUsesCompactStructuredLayout(t *testing.T) {
	for _, want := range []string{
		`.mkt-panel.mkt-inspector{padding:12px 14px}`,
		`.mkt-ins-stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:5px;margin:8px 0}`,
		`.mkt-scores-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:3px 9px;margin-top:4px;align-items:start}`,
		`.mkt-ins-flow{margin:2px 0 4px;`,
		`.mkt-score .sr{font-size:12px;color:var(--dim);margin-top:3px;line-height:1.4;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}`,
		`'<div class="mkt-ins-stat"><span>最高 / 最低</span><b>'`,
		`'<div class="mkt-scores-grid">' +`,
		`title="' + mktEsc(reasonText) + '"`,
		`.mkt-ins-advice{margin:7px 0 9px;padding:8px 9px;`,
		`.mkt-f10{margin-top:10px;padding-top:8px;`,
	} {
		if !strings.Contains(marketCSS+marketJS, want) {
			t.Fatalf("个股检查器缺少紧凑布局实现：%q", want)
		}
	}
	for _, forbidden := range []string{
		`'<div class="mkt-ins-stat"><span>最高</span>`,
		`'<div class="mkt-ins-stat"><span>最低</span>`,
	} {
		if strings.Contains(marketJS, forbidden) {
			t.Fatalf("最高/最低应合并为同一格以保持两行四列：%q", forbidden)
		}
	}
}
