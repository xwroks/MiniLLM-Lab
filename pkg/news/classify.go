package news

import (
	"strings"
	"time"
)

type categoryMeta struct {
	ID       string
	Title    string
	Subtitle string
}

var categoryOrder = []string{"headline", "china-market", "macro-policy", "finance-news", "company", "global-market", "industry", "tech", "manufacturing"}

var categories = map[string]categoryMeta{
	"headline":      {"headline", "要闻", "市场必读 · 跨板块焦点"},
	"china-market":  {"china-market", "A 股市场", "沪深京指数 · 资金 · 交易主线"},
	"macro-policy":  {"macro-policy", "宏观政策", "央行 · 财政 · 监管 · 经济数据"},
	"finance-news":  {"finance-news", "财经信息", "银行 · 保险 · 券商 · 基金 · 理财 · 支付"},
	"company":       {"company", "公司公告", "业绩 · 公告 · 并购 · 股东动作"},
	"manufacturing": {"manufacturing", "制造业", "装备 · 汽车 · 家电 · 机械 · 材料 · 产能"},
	"industry":      {"industry", "行业产业", "产业链 · 供需 · 价格 · 景气"},
	"global-market": {"global-market", "全球市场", "美股 · 欧股 · 汇率 · 商品 · 债市"},
	"tech":          {"tech", "科技产业", "AI · 算力 · 芯片 · 6G · 机器人"},
}

var categoryKeywords = map[string][]string{
	"china-market": {
		"a股", "沪指", "上证指数", "深成指", "创业板指", "科创50", "北证50", "两市", "沪深", "大盘", "个股",
		"涨停", "跌停", "成交额", "主力资金", "北向资金", "券商", "公募", "基金", "股市", "a-share", "shanghai composite",
		"shenzhen", "china stocks", "hong kong stocks", "stock market", "equities",
	},
	"macro-policy": {
		"央行", "货币政策", "降准", "降息", "加息", "lpr", "cpi", "pmi", "gdp", "社融", "财政", "国务院",
		"政治局", "发改委", "工信部", "证监会", "交易所", "关税", "外汇", "人民币", "经济数据", "统计局",
		"inflation", "central bank", "federal reserve", "interest rate", "tariff", "trade talks", "economy", "gdp",
		"pmi", "cpi", "ppi", "treasury", "fiscal",
	},
	"finance-news": {
		"银行", "保险", "券商", "证券公司", "证券业", "基金", "信托", "理财", "资管", "资产管理", "金融监管",
		"金融科技", "消费金融", "财富管理", "投行", "经纪业务", "支付", "贷款", "存款", "债券承销", "承销",
		"金融", "长护险", "医保", "美银", "高盛", "摩根", "瑞银", "花旗", "汇丰",
		"bank", "banking", "insurance", "broker", "brokerage", "asset management", "wealth management",
		"fintech", "payment", "lending", "underwriting",
	},
	"company": {
		"公告", "财报", "业绩", "营收", "净利润", "亏损", "预增", "预亏", "股东", "增持", "减持", "回购", "分红",
		"重组", "并购", "收购", "ipo", "上市", "中标", "合同", "订单", "股权", "市值", "董事长", "董秘", "停牌",
		"公司", "股份", "集团", "签约", "销售", "销售额",
		"earnings", "revenue", "profit", "ipo", "merger", "acquisition", "buyback", "dividend", "shareholder",
		"company", "companies", "ceo",
	},
	"manufacturing": {
		"制造业", "制造", "工业", "工厂", "生产线", "产能", "装备", "机械设备", "机床", "工业母机", "数控",
		"机器人", "汽车", "新能源车", "家电", "电气", "造船", "船舶", "航空航天", "钢铁", "有色", "化工",
		"建材", "纺织", "轻工", "造纸", "包装", "模具", "铸造", "锻造", "焊接", "工业增加值", "出厂价格",
		"代工", "晶圆", "光伏组件", "工业互联网", "智能制造",
		"manufacturing", "factory", "industrial", "machinery", "automotive", "appliance", "steel",
		"chemical", "cement", "textile", "shipbuilding",
	},
	"industry": {
		"行业", "产业", "产业链", "芯片", "半导体", "光伏", "新能源", "锂电", "储能", "汽车", "医药", "地产", "消费", "军工", "有色", "钢铁", "煤炭", "化工", "农业", "食品", "白酒", "机器人", "电力", "算力",
		"industry", "energy", "automotive", "pharma", "retail", "housing", "oil", "copper", "lithium", "semiconductor",
	},
	"global-market": {
		"美股", "纳指", "道指", "标普", "纳斯达克", "道琼斯", "美联储", "欧股", "日经", "恒指", "港股", "外汇", "美元", "欧元",
		"日元", "原油", "黄金", "债券", "国债", "全球市场", "亚太", "英国", "欧洲", "日本", "wall street", "nasdaq",
		"dow", "s&p", "stocks", "markets", "oil", "gold", "dollar", "euro", "yen", "bond", "yield", "bitcoin",
	},
	"tech": {
		"科技", "人工智能", "大模型", "算力", "6g", "卫星互联网", "互联网", "数据要素", "软件", "云计算",
		"自动驾驶", "机器人", "芯片", "半导体", "ai", "artificial intelligence", "chip", "tech", "software", "cloud",
		"robot", "satellite", "data center",
	},
}

var officialMediaWords = []string{
	"工信部", "中国人民银行", "央行", "国务院", "证监会", "财政部", "发改委", "统计局", "交易所",
	"新华社", "人民日报", "央视", "证券时报", "上海证券报", "中国证券报", "证券日报", "经济日报",
	"人民政府", "商务部", "海关总署", "国家外汇管理局",
}

func classifyNews(title, summary, hint string) string {
	text := strings.ToLower(cleanText(title + " " + summary))
	titleText := strings.ToLower(cleanText(title))
	scores := map[string]float64{}
	if hint != "" {
		scores[hint] += 1.2
	}
	for cat, words := range categoryKeywords {
		for _, w := range words {
			word := strings.ToLower(w)
			if strings.Contains(titleText, word) {
				// 标题命中优先；摘要只在标题无信号时提供较弱证据，避免副文本把板块带偏。
				scores[cat] += 1.8
			} else if strings.Contains(text, word) {
				scores[cat] += 0.9
			}
		}
	}
	best := ""
	bestScore := 0.0
	for _, cat := range categoryOrder {
		if cat == "headline" {
			continue
		}
		if scores[cat] > bestScore {
			best, bestScore = cat, scores[cat]
		}
	}
	if best == "" || bestScore < 1.5 {
		return "headline"
	}
	return best
}

func categoryMetaOf(id string) categoryMeta {
	if m, ok := categories[id]; ok {
		return m
	}
	return categories["headline"]
}

func mediaIsOfficial(media string) bool {
	for _, w := range officialMediaWords {
		if strings.Contains(media, w) {
			return true
		}
	}
	return false
}

func mediaTier(spec SourceSpec, media string) (tier, label string, boost float64) {
	if mediaIsOfficial(media) {
		return "official", "官方/权威", 8
	}
	return spec.Tier, spec.TierLabel, 0
}

func reliabilityScore(spec SourceSpec, media string, published time.Time, ok bool, corroborated int, now time.Time) (float64, string, string) {
	tier, label, boost := mediaTier(spec, media)
	score := spec.BaseScore + boost
	if ok {
		score += 4
	} else {
		score -= 18
	}
	if !published.IsZero() {
		age := now.Sub(published)
		switch {
		case age <= 10*time.Minute:
			score += 6
		case age <= time.Hour:
			score += 3
		case age > 6*time.Hour:
			score -= 6
		}
	} else {
		score -= 3
	}
	if corroborated >= 3 {
		score += 8
	} else if corroborated == 2 {
		score += 5
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score, tier, label
}

func sentimentOf(text string) float64 {
	positive := []string{"涨", "利好", "增长", "突破", "创新高", "增持", "回购", "盈利", "超预期", "复苏", "rally", "surge", "beat"}
	negative := []string{"跌", "利空", "下降", "亏损", "减持", "处罚", "风险", "退市", "违约", "暴雷", "下调", "slump", "fall", "miss"}
	score := 0.0
	t := strings.ToLower(text)
	for _, w := range positive {
		if strings.Contains(t, w) {
			score += 0.15
		}
	}
	for _, w := range negative {
		if strings.Contains(t, w) {
			score -= 0.15
		}
	}
	if score > 1 {
		return 1
	}
	if score < -1 {
		return -1
	}
	return score
}
