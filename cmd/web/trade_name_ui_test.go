package main

import (
	"strings"
	"testing"
)

// 交易页当前标的必须显示中文名称：缺失时从多源名称缓存解析并异步拉取个股详情补齐。
func TestTradeHeaderShowsStockName(t *testing.T) {
	for _, want := range []string{
		`function stockKnownName(code){`,
		`function stockEnsureName(code){`,
		`var nm = stockKnownName(code);`,
		`$('tradeName').innerText = nm || code || '--';`,
		`if(code && !nm) stockEnsureName(code);`,
		`if(q.name){ S.stockNames = S.stockNames || {}; S.stockNames[code] = q.name; }`,
		`kt.innerText = q.name + ' · ' + klinePeriodLabel(S.chartPeriod || 'minute');`,
		`$('klineTitle').innerText = (stockKnownName(code) || code) + ' · ' + label;`,
		`$('klineTitle').innerText = (stockKnownName(code) || q.name || k.name || code) + ' · ' + label;`,
		`if(k.name){ S.stockNames = S.stockNames || {}; if(!S.stockNames[code]) S.stockNames[code] = k.name; }`,
		`logEsc(stockKnownName(code) || code)`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Errorf("交易页标的名称解析缺少：%q", want)
		}
	}
	if strings.Contains(pageHTML, `$('tradeName').innerText = q.name || code || '--';`) {
		t.Errorf("交易页标题仍只回退到股票编号")
	}
}
