package gateway

import (
	"aiguling/pkg/instrument"
	"aiguling/pkg/model"
)

// normalizeQuoteLimits 按品种/板块/ST/上市首日规则重算单只行情的涨跌停价。
// 行情源目前统一按昨收×1.1/0.9 粗算，无法区分创业板/科创板(20%)、北交所(30%)、
// 可转债(20%/首日)、主板 ST(5%)；在网关返回前统一重算后，策略过滤、风控闸门、
// 撮合、订单校验与 UI 对所有行情消费方得到同一口径。
// 源层字段保留为缺省值：昨收缺失/异常（<=0）时不覆盖。
func normalizeQuoteLimits(code string, q model.Stock) model.Stock {
	if q.Code == "" {
		q.Code = code
	}
	if q.PrevClose <= 0 {
		return q
	}
	ruleCode := code
	if ruleCode == "" {
		ruleCode = q.Code
	}
	up, down := instrument.LimitPrices(ruleCode, q.Name, q.PrevClose)
	if up > 0 {
		q.LimitUp = up
	}
	if down > 0 {
		q.LimitDown = down
	}
	return q
}

// normalizeQuoteMap 原地重算一批行情的涨跌停价；key 为行情源返回的带市场前缀代码。
// 在 fetchQuotes 写入网关缓存与兜底快照前调用，因此缓存命中/陈旧兜底路径同样已归一化。
func normalizeQuoteMap(in map[string]model.Stock) {
	for k, q := range in {
		in[k] = normalizeQuoteLimits(k, q)
	}
}
