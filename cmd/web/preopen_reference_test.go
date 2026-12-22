package main

import (
	"strings"
	"testing"
)

func TestPlayerPagePreopenReferenceCopy(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		"下一交易日买入观察",
		"持仓卖出观察",
		"参考任务 ",
		"参考条件",
		"非固定指令，仅供下一交易日观察参考",
		"盘前参考分析第 ",
		"仅提供下一交易日观察与任务参考条件",
		"下一交易日观察与条件参考，非执行指令",
		"function decisionsHtml(ds, opts)",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("玩家端缺少非交易时段参考分析元素 %q", want)
		}
	}
	for _, gone := range []string{
		"开盘后结合最新行情执行",
		"开盘后自动结合盘前计划与最新分析执行",
		"已存为盘前计划",
	} {
		if strings.Contains(html, gone) {
			t.Fatalf("玩家端仍保留旧盘前执行文案 %q", gone)
		}
	}
}
