package main

import (
	"strings"
	"testing"
)

func TestDecisionTraceSummaryStructuredFormat(t *testing.T) {
	for _, want := range []string{
		`.trace-label:after{content:"";flex:1;height:1px;background:linear-gradient(90deg,rgba(255,200,87,.28),transparent)}`,
		`.ts-grid{display:grid;gap:8px}`,
		`.ts-sec{padding:10px 12px 11px;border:1px solid rgba(86,140,210,.22);border-left:3px solid var(--cyan);border-radius:9px;`,
		`.ts-list{list-style:none;margin:0;padding:0;display:grid;gap:5px}`,
		`.ts-list li{display:flex;align-items:flex-start;gap:8px;`,
		`.ts-sec-decision .ts-dot{background:var(--gold);`,
		`.ts-sec-holding .ts-dot{background:#8fb4ff;`,
		`.ts-sec-risk .ts-dot{background:#ff9a76;`,
		`.ts-hl.ts-keep{color:var(--cyan);font-weight:700}`,
		`.ts-hl.ts-deny{color:var(--gold);font-weight:700}`,
		`.ts-hl.ts-risk{color:#ff8f9f;font-weight:700}`,
		`var TS_SECTION_META = {`,
		`market:{title:'市场环境', idx:'01', cls:'market'}`,
		`decision:{title:'候选与决策', idx:'02', cls:'decision'}`,
		`holding:{title:'持仓评估', idx:'03', cls:'holding'}`,
		`risk:{title:'仓位与风控', idx:'04', cls:'risk'}`,
		`other:{title:'其他要点', idx:'05', cls:'other'}`,
		`function traceSummaryClassify(c){`,
		`function traceSummarySplitLong(s){`,
		`function traceSummaryClauses(text){`,
		`function traceSummaryHighlight(s){`,
		`function traceSummaryHtml(text){`,
		`'<section class="ts-sec ts-sec-' + meta.cls + '">'`,
		`'<div class="ts-sec-head"><span class="ts-sec-idx">' + meta.idx + '</span><b>' + meta.title + '</b>'`,
		`'<ul class="ts-list">'`,
		`return '<li><span class="ts-dot"></span><div>' + traceSummaryHighlight(it) + '</div></li>';`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("决策摘要结构化展示缺少实现：%q", want)
		}
	}
}