package marketboard

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"github.com/mozillazg/go-pinyin"
	"golang.org/x/text/transform"
	"golang.org/x/text/width"

	"aiguling/pkg/eligibility"
)

// SuggestResult 是股票查询框的“匹配预估 + 近似对象”响应。
// Estimate 仅表示查询与标的的匹配置信度，不代表涨跌或收益预测。
type SuggestResult struct {
	Query   string        `json:"query"`
	AsOf    string        `json:"as_of"`
	Source  string        `json:"source"`
	Stale   bool          `json:"stale"`
	Exact   bool          `json:"exact"`
	Approx  bool          `json:"approx"`
	Message string        `json:"message"`
	Items   []SuggestItem `json:"items"`
}

// SuggestItem 是股票建议候选项。
type SuggestItem struct {
	Code      string   `json:"code"`
	Code6     string   `json:"code6"`
	Name      string   `json:"name"`
	Market    string   `json:"market"`
	Board     string   `json:"board"`
	Industry  string   `json:"industry"`
	Concepts  []string `json:"concepts,omitempty"`
	Price     float64  `json:"price"`
	Pct       float64  `json:"pct"`
	LimitPct  float64  `json:"limit_pct"`
	IsST      bool     `json:"is_st"`
	IsHalt    bool     `json:"is_halt"`
	IsNew     bool     `json:"is_new"`
	Tradable  bool     `json:"tradable"`
	Status    string   `json:"status"`
	MatchType string   `json:"match_type"`
	Match     string   `json:"match_label"`
	Estimate  int      `json:"estimate"`
	Strong    bool     `json:"strong"`
	Reason    string   `json:"reason"`
}

type suggestScore struct {
	score      int
	matchType  string
	matchLabel string
	reason     string
}

// Suggest 在完整全市场快照上做确定性匹配；玩家端传入 scope 后只返回当前账号可见标的。
func (s *Service) Suggest(ctx context.Context, query string, limit int, scopes ...*eligibility.Scope) (SuggestResult, error) {
	var scope *eligibility.Scope
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	if limit <= 0 {
		limit = 8
	}
	if limit > 12 {
		limit = 12
	}
	raw := strings.TrimSpace(query)
	q := normalizeSuggestQuery(raw)
	res := SuggestResult{Query: raw, Items: []SuggestItem{}}
	snap, err := s.Snapshot(ctx)
	if err != nil {
		return res, err
	}
	res.AsOf = snap.AsOf.Format("2006-01-02 15:04:05")
	res.Source = snap.Source
	res.Stale = snap.Stale

	all := snap.Stocks
	if scope != nil {
		filtered := make([]Stock, 0, len(all))
		for _, st := range all {
			if scope.AllowsStock(st.Code, st.Name) {
				filtered = append(filtered, st)
			}
		}
		all = filtered
	}
	if len(all) == 0 {
		res.Message = "当前账号暂无可匹配的股票"
		return res, nil
	}
	if q == "" {
		res.Message = "热门标的，输入代码、名称或拼音首字母可进一步缩小范围"
		items := make([]Stock, len(all))
		copy(items, all)
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Amount == items[j].Amount {
				return items[i].HeatScore > items[j].HeatScore
			}
			return items[i].Amount > items[j].Amount
		})
		for i := 0; i < len(items) && len(res.Items) < limit; i++ {
			res.Items = append(res.Items, toSuggestItem(items[i], suggestScore{score: 60, matchType: "hot", matchLabel: "热门", reason: "按成交额推荐"}))
		}
		return res, nil
	}

	type ranked struct {
		stock Stock
		match suggestScore
	}
	candidates := make([]ranked, 0, 24)
	for _, st := range all {
		m, ok := scoreStockSuggestion(st, q)
		if !ok {
			continue
		}
		candidates = append(candidates, ranked{stock: st, match: m})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.match.score != b.match.score {
			return a.match.score > b.match.score
		}
		if a.stock.Amount != b.stock.Amount {
			return a.stock.Amount > b.stock.Amount
		}
		return a.stock.HeatScore > b.stock.HeatScore
	})

	for i := 0; i < len(candidates) && len(res.Items) < limit; i++ {
		item := toSuggestItem(candidates[i].stock, candidates[i].match)
		res.Items = append(res.Items, item)
		if item.Estimate >= 100 {
			res.Exact = true
		}
	}
	if len(res.Items) == 0 {
		res.Message = "没有找到相近标的，可尝试 6 位代码、名称中的 2 个字或拼音首字母"
		return res, nil
	}
	if res.Exact {
		res.Message = "已找到精确标的；其余候选按匹配置信度排序"
	} else if len(res.Items) > 0 && res.Items[0].MatchType == "pinyin_exact" && res.Items[0].Estimate >= 95 {
		res.Items[0].Strong = true
		res.Approx = true
		res.Message = "拼音首字母完整命中，请确认候选标的"
	} else {
		res.Approx = true
		res.Message = "未找到精确匹配，以下为近似对象（按匹配预估排序）"
	}
	return res, nil
}

func toSuggestItem(st Stock, m suggestScore) SuggestItem {
	status := "可交易"
	tradable := true
	switch {
	case st.IsHalt || st.Price <= 0:
		status, tradable = "停牌/无现价", false
	case st.IsST:
		status, tradable = "ST 风险", false
	case st.IsNew:
		status = "新股"
	}
	return SuggestItem{
		Code: st.Code, Code6: st.Code6, Name: st.Name, Market: st.Market, Board: st.Board,
		Industry: st.Industry, Concepts: append([]string(nil), st.Concepts...),
		Price: st.Price, Pct: st.Pct, LimitPct: st.LimitPct,
		IsST: st.IsST, IsHalt: st.IsHalt, IsNew: st.IsNew,
		Tradable: tradable, Status: status,
		MatchType: m.matchType, Match: m.matchLabel, Estimate: m.score, Reason: m.reason,
	}
}

func scoreStockSuggestion(st Stock, q string) (suggestScore, bool) {
	name := cleanSuggestName(st.Name)
	digits := onlyDigits(q)
	letters := onlyLetters(q)

	// 代码：精确 > 前缀 > 包含 > 一位错码近似。
	if len(digits) == 6 {
		if digits == st.Code6 {
			return suggestScore{100, "exact_code", "精确代码", "6 位代码完全匹配"}, true
		}
		dist := levenshtein(digits, st.Code6)
		if dist <= 2 {
			score := 78 - (dist-1)*10
			return suggestScore{score, "near_code", "近似代码", "代码仅差 " + itoa(dist) + " 位"}, true
		}
	}
	if len(digits) >= 2 && strings.HasPrefix(st.Code6, digits) {
		score := 96
		if len(digits) < 4 {
			score = 92
		}
		return suggestScore{score, "code_prefix", "代码前缀", "代码以 " + digits + " 开头"}, true
	}
	if len(digits) >= 3 && strings.Contains(st.Code6, digits) {
		return suggestScore{84, "code_contains", "代码包含", "代码包含 " + digits}, true
	}

	// 名称：标准前缀/包含，兼容“股票/股份”等尾缀与全角字符。
	if q == name {
		return suggestScore{100, "exact_name", "精确名称", "名称完全匹配"}, true
	}
	if len([]rune(q)) >= 1 && strings.HasPrefix(name, q) {
		score := 94
		if len([]rune(q)) < 2 {
			score = 86
		}
		return suggestScore{score, "name_prefix", "名称前缀", "名称以“" + q + "”开头"}, true
	}
	if len([]rune(q)) >= 1 && strings.Contains(name, q) {
		score := 89
		if len([]rune(q)) < 2 {
			score = 82
		}
		return suggestScore{score, "name_contains", "名称包含", "名称包含“" + q + "”"}, true
	}
	if len([]rune(name)) >= 2 && strings.Contains(q, name) {
		return suggestScore{87, "name_contains_reverse", "名称命中", "查询包含完整名称“" + name + "”"}, true
	}

	// 拼音首字母：gzmt -> 贵州茅台，支持前缀与一位近似。
	if letters != "" && len(letters) <= 12 {
		ini := pinyinInitials(name)
		if ini != "" {
			if letters == ini {
				return suggestScore{97, "pinyin_exact", "拼音首字母", "拼音首字母完全匹配"}, true
			}
			if strings.HasPrefix(ini, letters) {
				score := 91
				if len(letters) < 3 {
					score = 85
				}
				return suggestScore{score, "pinyin_prefix", "拼音前缀", "拼音首字母以 " + letters + " 开头"}, true
			}
			if len(letters) >= 3 && strings.Contains(ini, letters) {
				return suggestScore{83, "pinyin_contains", "拼音包含", "拼音首字母包含 " + letters}, true
			}
			if len(letters) >= 4 && levenshtein(letters, ini) <= 1 {
				return suggestScore{74, "pinyin_near", "拼音近似", "拼音首字母仅差 1 位"}, true
			}
		}
	}

	// 中文错字/少字：按字符重合度与编辑距离给出近似候选。
	qRunes, nRunes := []rune(q), []rune(name)
	if len(qRunes) >= 2 && len(nRunes) >= 2 && mostlyChinese(qRunes) {
		dist := levenshteinRunes(qRunes, nRunes)
		if len(qRunes) < len(nRunes) {
			// 简称通常只覆盖长名称中的一段，按等长窗口找最小错字距离。
			for i := 0; i+len(qRunes) <= len(nRunes); i++ {
				if d := levenshteinRunes(qRunes, nRunes[i:i+len(qRunes)]); d < dist {
					dist = d
				}
			}
		}
		ratio := runeOverlapRatio(qRunes, nRunes)
		limit := 1
		if len(qRunes) >= 5 {
			limit = 2
		}
		// 两个字的股票简称允许一个字错位（如“矛台”->“茅台”），但仍要求至少一半字符命中。
		if len(qRunes) == 2 && ratio >= 0.5 {
			limit = 2
		}
		if dist <= limit {
			score := 82 - dist*9
			if len(qRunes) >= 4 {
				score += 3
			}
			return suggestScore{score, "name_near", "名称近似", "名称相近，错字/漏字 " + itoa(dist) + " 处"}, true
		}
		if ratio >= 0.66 {
			score := 58 + int(ratio*18)
			return suggestScore{score, "name_partial", "名称近似", "名称字符重合 " + itoa(int(ratio*100)) + "%"}, true
		}
	}

	// 行业/概念：允许“半导体”“白酒”等板块词直接定位到代表标的。
	if len([]rune(q)) >= 2 {
		if strings.Contains(strings.ToLower(st.Industry), q) {
			return suggestScore{62, "industry", "行业匹配", "所属行业：" + st.Industry}, true
		}
		for _, c := range st.Concepts {
			if strings.Contains(strings.ToLower(c), q) {
				return suggestScore{58, "concept", "概念匹配", "所属概念：" + c}, true
			}
		}
	}
	return suggestScore{}, false
}

func normalizeSuggestQuery(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if folded, _, err := transform.String(width.Fold, s); err == nil {
		s = folded
	}
	s = strings.ToLower(s)
	// 去掉常见尾缀，避免“贵州茅台股票/股份”被当成不同名称。
	for _, suffix := range []string{"股票", "股份", "证券", "有限公司"} {
		s = strings.TrimSuffix(s, suffix)
	}
	// 去掉交易所前缀、分隔符与空白，只保留汉字、字母、数字。
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if len(out) > 3 && (strings.HasPrefix(out, "sh") || strings.HasPrefix(out, "sz") || strings.HasPrefix(out, "bj")) {
		tail := out[2:]
		if len(tail) == 6 && onlyDigits(tail) == tail {
			out = tail
		}
	}
	return out
}

func cleanSuggestName(name string) string {
	n := strings.TrimSpace(name)
	upper := strings.ToUpper(n)
	for _, prefix := range []string{"*ST", "ST", "N", "C"} {
		if strings.HasPrefix(upper, prefix) && len([]rune(n)) > len([]rune(prefix))+1 {
			n = strings.TrimSpace(n[len(prefix):])
			break
		}
	}
	if folded, _, err := transform.String(width.Fold, n); err == nil {
		n = folded
	}
	return strings.ToLower(strings.TrimSpace(n))
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func onlyLetters(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func mostlyChinese(rs []rune) bool {
	n := 0
	for _, r := range rs {
		if unicode.Is(unicode.Han, r) {
			n++
		}
	}
	return n*2 >= len(rs)
}

func runeOverlapRatio(q, name []rune) float64 {
	if len(q) == 0 {
		return 0
	}
	set := make(map[rune]int, len(name))
	for _, r := range name {
		set[r]++
	}
	hit := 0
	for _, r := range q {
		if set[r] > 0 {
			hit++
			set[r]--
		}
	}
	return float64(hit) / float64(len(q))
}

// pinyinInitials 生成股票名称的拼音首字母（如 贵州茅台 -> gzmt）。
// 使用词库处理多音字，比按编码区间猜测更可靠。
func pinyinInitials(name string) string {
	args := pinyin.NewArgs()
	args.Style = pinyin.FirstLetter
	args.Heteronym = false
	parts := pinyin.LazyConvert(name, &args)
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		// LazyPinyin 对非汉字通常返回原字符，保留字母和数字即可。
		for _, r := range strings.ToLower(p) {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
				break
			}
		}
	}
	return b.String()
}

func levenshtein(a, b string) int {
	return levenshteinRunes([]rune(a), []rune(b))
}

func levenshteinRunes(a, b []rune) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := cur[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			cur[j] = m
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
