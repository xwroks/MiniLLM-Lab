package main

import (
	"strings"
	"testing"
)

// 持仓明细必须展示每只股票的买入时间（精确到分钟），并兼容仅存在 buy_date 的历史数据。
func TestPositionDetailShowsBuyTime(t *testing.T) {
	for _, want := range []string{
		`<th>标的</th><th>买入时间</th><th class="num">持股</th>`,
		`<th class="num">仓位占比</th><th>买入时间</th>`,
		`p.buy_time ? String(p.buy_time).slice(0,16) : (p.buy_date || '--')`,
		`<span>买入</span><b>`,
		`repEsc(p.buy_time ? String(p.buy_time).slice(0, 16) : (p.buy_date || '--'))`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("持仓明细买入时间展示缺少：%q", want)
		}
	}
}
