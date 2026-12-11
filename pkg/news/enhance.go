package news

import (
	"hash/fnv"
	"sort"
	"strings"
	"time"
	"unicode"

	"aiguling/pkg/model"
)

// conceptRules 把财经文本映射到可读的概念标签；只做轻量关键词识别，不臆造事实。
var conceptRules = []struct {
	Name  string
	Words []string
}{
	{"AI算力", []string{"ai", "人工智能", "算力", "大模型", "芯片", "gpu", "服务器", "数据中心"}},
	{"半导体", []string{"半导体", "芯片", "集成电路", "晶圆", "光刻", "存储"}},
	{"新能源", []string{"新能源", "光伏", "储能", "风电", "锂电", "电池", "充电桩"}},
	{"汽车", []string{"汽车", "车企", "智驾", "自动驾驶", "整车", "零部件"}},
	{"机器人", []string{"机器人", "人形机器人", "工业机器人", "减速器"}},
	{"医药", []string{"医药", "创新药", "医疗器械", "疫苗", "生物医药"}},
	{"消费", []string{"消费", "白酒", "食品", "家电", "零售", "旅游", "免税"}},
	{"金融", []string{"券商", "银行", "保险", "资本市场", "稳市", "基金"}},
	{"地产基建", []string{"地产", "房地产", "基建", "建筑", "水泥", "城投"}},
	{"军工", []string{"军工", "国防", "航天", "卫星", "导弹"}},
	{"资源", []string{"黄金", "铜", "稀土", "有色", "煤炭", "石油", "天然气"}},
	{"航运物流", []string{"航运", "港口", "集运", "物流", "运价"}},
	{"农业", []string{"农业", "种业", "生猪", "粮食", "大豆"}},
	{"传媒游戏", []string{"游戏", "传媒", "短剧", "影视", "广告"}},
	{"政策主题", []string{"政策", "会议", "十五五", "稳增长", "促消费", "出口", "关税"}},
}

var riskHighWords = []string{"爆雷", "退市", "立案", "调查", "处罚", "违约", "债务危机", "暴跌", "崩盘", "闪崩",
	"跌停", "制裁", "禁令", "战争", "袭击", "黑天鹅", "冻结", "破产", "亏损扩大", "下调评级"}
var riskMidWords = []string{"风险", "下滑", "下降", "减持", "质押", "解禁", "问询", "警示", "亏损", "承压",
	"波动", "停牌", "诉讼", "担保", "召回", "裁员"}

// ItemKey 是已读状态、正文缓存和去重使用的稳定键。
func ItemKey(it model.NewsItem) string {
	if strings.TrimSpace(it.Fingerprint) != "" {
		return it.Fingerprint
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.TrimSpace(it.URL + "|" + it.Title)))
	return formatUint(h.Sum64())
}

// Decorate 为用户生成个性化字段、风险提示、置顶标记，并按指定方式排序。
func Decorate(feed Feed, watchCodes []string, reads map[string]bool, sortMode string, personal, unreadOnly bool) Feed {
	watch := map[string]bool{}
	for _, c := range watchCodes {
		c = strings.TrimSpace(strings.ToLower(c))
		if c != "" {
			watch[c] = true
		}
	}
	if sortMode != "latest" && sortMode != "corroborated" && sortMode != "reliable" {
		sortMode = "reliable"
	}
	feed.Sort = sortMode
	feed.Personal = personal
	feed.UnreadOnly = unreadOnly

	decorateOne := func(it model.NewsItem) model.NewsItem {
		it.Concepts = conceptsOf(it.Title + " " + it.Summary)
		it.Lang = langOf(it.Title + " " + it.Summary)
		for _, s := range it.RelatedStocks {
			if watch[strings.ToLower(s.Code)] {
				it.Personalized = true
			}
		}
		it.RiskLevel, it.RiskLabel = riskOf(it.Title+" "+it.Summary, it.Sentiment)
		it.Pinned = it.Corroborated >= 2 && it.Reliability >= 95
		it.Key = ItemKey(it)
		it.Read = reads[it.Key]
		it.Relevance = relevanceOf(it)
		return it
	}
	feed.Items = decorateList(feed.Items, decorateOne)
	for i := range feed.Sections {
		feed.Sections[i].Items = decorateList(feed.Sections[i].Items, decorateOne)
		feed.Sections[i].Items = sortNews(feed.Sections[i].Items, sortMode, personal)
		if unreadOnly {
			feed.Sections[i].Items = unreadList(feed.Sections[i].Items)
		}
		feed.Sections[i].Count = len(feed.Sections[i].Items)
	}
	feed.Items = sortNews(feed.Items, sortMode, personal)
	if unreadOnly {
		feed.Items = unreadList(feed.Items)
	}
	feed.Events = BuildEvents(feed.Items, 10)
	feed.Channels = BuildChannels(feed.Items)
	feed.Recommended = Recommend(feed.Items, 8)
	feed.UnreadCount, feed.ReadCount, feed.Personalized = 0, 0, 0
	for _, it := range feed.Items {
		if it.Read {
			feed.ReadCount++
		} else {
			feed.UnreadCount++
		}
		if it.Personalized {
			feed.Personalized++
		}
	}
	feed.Stats.Total = len(feed.Items)
	return feed
}

func decorateList(items []model.NewsItem, fn func(model.NewsItem) model.NewsItem) []model.NewsItem {
	out := make([]model.NewsItem, len(items))
	for i, it := range items {
		out[i] = fn(it)
	}
	return out
}

func unreadList(items []model.NewsItem) []model.NewsItem {
	out := make([]model.NewsItem, 0, len(items))
	for _, it := range items {
		if !it.Read {
			out = append(out, it)
		}
	}
	return out
}

func sortNews(items []model.NewsItem, mode string, personal bool) []model.NewsItem {
	out := append([]model.NewsItem(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		if personal && a.Personalized != b.Personalized {
			return a.Personalized
		}
		switch mode {
		case "latest":
			if a.PublishedAt != b.PublishedAt {
				return a.PublishedAt > b.PublishedAt
			}
		case "corroborated":
			if a.Corroborated != b.Corroborated {
				return a.Corroborated > b.Corroborated
			}
			if a.Reliability != b.Reliability {
				return a.Reliability > b.Reliability
			}
		default:
			if a.Reliability != b.Reliability {
				return a.Reliability > b.Reliability
			}
		}
		return a.PublishedAt > b.PublishedAt
	})
	return out
}

func conceptsOf(text string) []string {
	low := strings.ToLower(text)
	out := make([]string, 0, 4)
	for _, rule := range conceptRules {
		for _, w := range rule.Words {
			if strings.Contains(low, w) {
				out = appendUnique(out, rule.Name)
				break
			}
		}
		if len(out) >= 4 {
			break
		}
	}
	return out
}

func riskOf(text string, sentiment float64) (string, string) {
	low := strings.ToLower(text)
	for _, w := range riskHighWords {
		if strings.Contains(low, w) {
			return "high", "高风险"
		}
	}
	for _, w := range riskMidWords {
		if strings.Contains(low, w) {
			return "medium", "风险提示"
		}
	}
	if sentiment <= -0.6 {
		return "high", "高风险"
	}
	if sentiment <= -0.35 {
		return "medium", "风险提示"
	}
	return "", ""
}

func relevanceOf(it model.NewsItem) float64 {
	score := it.Reliability * 0.35
	if it.Personalized {
		score += 45
	}
	if it.Category == "headline" {
		score += 8
	}
	if it.Corroborated >= 2 {
		score += float64(it.Corroborated) * 4
	}
	if it.RiskLevel == "high" {
		score += 6
	}
	if at, err := time.Parse(time.RFC3339, it.PublishedAt); err == nil && time.Since(at) <= 30*time.Minute {
		score += 8
	}
	return score
}

func langOf(text string) string {
	han, ascii := 0, 0
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			han++
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			ascii++
		}
	}
	if han > ascii {
		return "zh"
	}
	if ascii > 0 {
		return "en"
	}
	return "zh"
}

func Recommend(items []model.NewsItem, limit int) []model.NewsItem {
	if limit <= 0 {
		limit = 8
	}
	out := append([]model.NewsItem(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Read != out[j].Read {
			return !out[i].Read
		}
		return out[i].Relevance > out[j].Relevance
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// BuildChannels 生成公告、研报、宏观日历三个独立频道的精选流。
func BuildChannels(items []model.NewsItem) []Section {
	ann, research, calendar := make([]model.NewsItem, 0, 20), make([]model.NewsItem, 0, 20), make([]model.NewsItem, 0, 20)
	for _, it := range items {
		text := it.Title + " " + it.Summary
		if it.Category == "company" && containsAny(text, []string{"公告", "拟", "中标", "合同", "回购", "增持", "减持", "业绩", "财报", "分红", "定增", "重组", "收购", "签署", "发行", "退市", "停牌", "关联交易"}) {
			ann = append(ann, it)
		}
		if containsAny(text, []string{"研报", "评级", "目标价", "分析师", "券商", "机构", "上调", "下调", "买入", "首次覆盖", "业绩点评"}) {
			research = append(research, it)
		}
		if containsAny(text, []string{"公布", "发布", "数据", "统计局", "央行", "美联储", "会议", "决议", "CPI", "PPI", "PMI", "GDP", "非农", "利率", "预告", "将于", "日历", "关税"}) && (it.Category == "macro-policy" || it.Category == "global-market") {
			calendar = append(calendar, it)
		}
	}
	channels := []Section{
		{ID: "announcements", Title: "公告", Subtitle: "公司公告 · 资本动作", Count: 0, Items: takeDiverse(ann, 12)},
		{ID: "research", Title: "研报", Subtitle: "机构观点 · 评级与目标价", Count: 0, Items: takeDiverse(research, 12)},
		{ID: "macro-calendar", Title: "宏观日历", Subtitle: "数据发布 · 会议与政策节点", Count: 0, Items: takeDiverse(calendar, 12)},
	}
	for i := range channels {
		channels[i].Count = len(channels[i].Items)
	}
	return channels
}

// BuildEvents 把同一股票或同一主题的多条资讯聚成事件簇，按最近演进时间排序。
func BuildEvents(items []model.NewsItem, limit int) []EventCluster {
	if limit <= 0 {
		limit = 10
	}
	groups := map[string][]model.NewsItem{}
	for _, it := range items {
		key := eventKey(it)
		if key == "" {
			continue
		}
		groups[key] = append(groups[key], it)
	}
	out := make([]EventCluster, 0, len(groups))
	for key, list := range groups {
		if len(list) < 2 {
			continue
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].PublishedAt > list[j].PublishedAt })
		if len(list) > 6 {
			list = list[:6]
		}
		sources, sum := map[string]bool{}, 0.0
		for _, it := range list {
			sources[it.SourceID] = true
			sum += it.Sentiment
		}
		first, last := list[len(list)-1].PublishedAt, list[0].PublishedAt
		out = append(out, EventCluster{
			ID: stableID(key), Title: list[0].Title, Category: list[0].Category,
			CategoryLabel: list[0].CategoryLabel, FirstAt: first, LastAt: last,
			Count: len(list), Sources: len(sources), Sentiment: sum / float64(len(list)), Items: list,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastAt > out[j].LastAt })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func eventKey(it model.NewsItem) string {
	if len(it.RelatedStocks) > 0 {
		return "stock:" + strings.ToLower(it.RelatedStocks[0].Code)
	}
	if len(it.Concepts) > 0 {
		return "topic:" + it.Category + ":" + it.Concepts[0]
	}
	tokens := titleTokens(it.Title)
	if len(tokens) == 0 {
		return ""
	}
	return it.Category + ":" + strings.Join(tokens[:1], "|")
}

var titleStop = map[string]bool{"公司": true, "公告": true, "中国": true, "美国": true, "表示": true, "认为": true,
	"发布": true, "记者": true, "今日": true, "最新": true, "同比": true, "增长": true, "亿元": true, "万元": true}

func titleTokens(title string) []string {
	var runs []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			runs = append(runs, b.String())
			b.Reset()
		}
	}
	for _, r := range title {
		if unicode.Is(unicode.Han, r) || unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	out := make([]string, 0, 3)
	for _, s := range runs {
		s = strings.TrimSpace(strings.ToLower(s))
		if len([]rune(s)) < 2 || titleStop[s] {
			continue
		}
		out = append(out, s)
		if len(out) >= 3 {
			break
		}
	}
	return out
}

func stableID(s string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return formatUint(h.Sum64())
}

func containsAny(text string, words []string) bool {
	low := strings.ToLower(text)
	for _, w := range words {
		if strings.Contains(low, strings.ToLower(w)) {
			return true
		}
	}
	return false
}
