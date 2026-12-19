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
		`var head = (m.side === 'sell' ? '卖 ' : '买 ') + m.label;`,
		`var txt = head + ' · ' + priceTxt;`,
		`if(d !== chartDay) return; // 非本交易日成交不画到当前分时图上`,
		`label: hm, date: chartDay,`,
		`历史买卖点见日K/周K/月K`,
		`font-size="12" font-weight="800"`,
		`r="10" fill="' + col + '" fill-opacity=".24"`,
		`class="m-mark m-' + m.side + '"`,
		`(m.side === 'sell' ? '卖点 ' : '买点 ') + m.label`,
		`<span><i style="background:var(--up)"></i>买点</span>`,
		`<span><i style="background:var(--down)"></i>卖点</span>`,
		`return drawCandleChart(bars, period || 'day', trades || []);`,
		`function candleTradeMarkers(bars, period, trades){`,
		`if(period === 'day'){`,
		`if(dates[i] === d){ idx = i; break; }`,
		`var marks = candleTradeMarkers(bars, period, trades || []);`,
		`var head = (m.side === 'sell' ? '卖 ' : '买 ') + m.date.slice(5) + ' ' + m.time;`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("图表买卖点标注缺少：%q", want)
		}
	}
	// 分时图不得再把最近交易日的历史买卖点回退画到当前交易日分时上
	for _, banned := range []string{
		`var useDay = byDay[today]`,
		`无当日成交，标注最近交易日买卖点`,
	} {
		if strings.Contains(pageHTML, banned) {
			t.Errorf("分时图仍存在历史买卖点回退逻辑：%q", banned)
		}
	}
}
