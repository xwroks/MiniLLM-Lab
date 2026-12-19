package main

import (
	"strings"
	"testing"
)

// 交互页市场脉搏：三段式结构化布局（情绪温度 / 涨跌宽度 / 成交与资金），不再重复展示同一批事实。
func TestInteractPulseStructuredLayout(t *testing.T) {
	for _, want := range []string{
		`class="side ix-pulse-meta" id="ixPulseMeta"`,
		`class="ix-pulse-grid"`,
		`class="ix-panel ix-mood-panel"`,
		`class="ix-panel ix-breadth-panel"`,
		`class="ix-panel ix-flow-panel"`,
		`id="ixBreadthNums"`,
		`id="ixLimitStats"`,
		`id="ixFlowFacts"`,
		`id="ixFlowTip"`,
		`function ixRegimeCN(r){`,
		`.ix-pulse-grid{display:grid;grid-template-columns:minmax(0,1.06fr) minmax(0,.94fr) minmax(0,.98fr);`,
		`.ix-pulse-grid{grid-template-columns:repeat(2,minmax(0,1fr))}`,
		`数据源未返回分档资金，主力 / 散户方向暂不可判断。`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("市场脉搏结构化布局缺少：%q", want)
		}
	}
	for _, forbidden := range []string{
		`id="ixPulseFacts"`,
		`id="ix-split"`,
	} {
		if strings.Contains(pageHTML, forbidden) {
			t.Errorf("市场脉搏仍保留重复旧结构：%q", forbidden)
		}
	}
}
