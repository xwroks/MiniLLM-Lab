package main

import (
	"strings"
	"testing"
)

// 分时图必须把当日买卖成交标注到对应分钟：含时间标签、方向颜色、图例与悬停明细。
func TestMinuteChartShowsTradeMarkers(t *testing.T) {
	for _, want := range []string{
		`function minuteTradeMarkers(bars, trades){`,
		`drawKline(k.bars || [], period, k.prev_close, k.trades || []);`,
		`drawKline(S.kline.bars, S.kline.period || S.chartPeriod, S.kline.prev_close || 0, S.kline.trades || []);`,
		`if(period === 'minute') return drawMinuteChart(bars, prevClose || 0, trades || []);`,
		`function drawMinuteChart(bars, prevClose, trades){`,
		`var marks = minuteTradeMarkers(bars, trades);`,
		`var txt = (m.side === 'sell' ? '卖 ' : '买 ') + m.time;`,
		`class="m-mark m-' + m.side + '"`,
		`(m.side === 'sell' ? '卖点 ' : '买点 ') + m.time`,
		`<span><i style="background:var(--up)"></i>买点</span>`,
		`<span><i style="background:var(--down)"></i>卖点</span>`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("分时图买卖点标注缺少：%q", want)
		}
	}
}