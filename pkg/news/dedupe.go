package news

import (
	"hash/fnv"
	"sort"
	"strings"
	"unicode"

	"aiguling/pkg/model"
)

type newsCluster struct {
	item      model.NewsItem
	sourceIDs map[string]bool
	media     map[string]bool
}

func dedupeItems(items []model.NewsItem) []model.NewsItem {
	clusters := make([]*newsCluster, 0, len(items))
	byFingerprint := map[string]*newsCluster{}
	for _, it := range items {
		it.Fingerprint = fingerprintTitle(it.Title)
		if fp, ok := byFingerprint[it.Fingerprint]; ok {
			mergeCluster(fp, it)
			continue
		}
		if existing := findSimilar(clusters, it.Title); existing != nil {
			mergeCluster(existing, it)
			continue
		}
		c := &newsCluster{
			item:      it,
			sourceIDs: map[string]bool{it.SourceID: true},
			media:     map[string]bool{it.Source: true},
		}
		clusters = append(clusters, c)
		byFingerprint[it.Fingerprint] = c
	}
	out := make([]model.NewsItem, 0, len(clusters))
	for _, c := range clusters {
		c.item.Corroborated = len(c.sourceIDs)
		if c.item.Corroborated >= 2 {
			c.item.Tags = appendUnique(c.item.Tags, "多源核验")
		}
		out = append(out, c.item)
	}
	return out
}

func findSimilar(clusters []*newsCluster, title string) *newsCluster {
	for _, c := range clusters {
		if titleSimilarity(c.item.Title, title) >= 0.62 {
			return c
		}
	}
	return nil
}

func mergeCluster(c *newsCluster, next model.NewsItem) {
	c.sourceIDs[next.SourceID] = true
	c.media[next.Source] = true
	if betterPrimary(c.item, next) {
		old := c.item
		c.item = next
		c.item.Summary = longerText(old.Summary, next.Summary)
		c.item.RelatedStocks = mergeStocks(append(old.RelatedStocks, next.RelatedStocks...))
		c.item.Tags = mergeTags(old.Tags, next.Tags)
		if c.item.URL == "" {
			c.item.URL = old.URL
		}
	} else {
		c.item.Summary = longerText(c.item.Summary, next.Summary)
		c.item.RelatedStocks = mergeStocks(append(c.item.RelatedStocks, next.RelatedStocks...))
		c.item.Tags = mergeTags(c.item.Tags, next.Tags)
		if c.item.URL == "" {
			c.item.URL = next.URL
		}
	}
	c.item.Corroborated = len(c.sourceIDs)
}

func betterPrimary(a, b model.NewsItem) bool {
	if b.Reliability > a.Reliability+0.01 {
		return true
	}
	if b.Reliability < a.Reliability-0.01 {
		return false
	}
	return b.PublishedAt > a.PublishedAt
}

func fingerprintTitle(title string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(normalizeTitle(title)))
	return formatUint(h.Sum64())
}

func formatUint(v uint64) string {
	const digits = "0123456789abcdef"
	if v == 0 {
		return "0"
	}
	buf := make([]byte, 0, 16)
	for v > 0 {
		buf = append(buf, digits[v%16])
		v /= 16
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}

func normalizeTitle(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func titleSimilarity(a, b string) float64 {
	na, nb := normalizeTitle(a), normalizeTitle(b)
	if na == "" || nb == "" {
		return 0
	}
	if na == nb {
		return 1
	}
	if len(na) < 8 || len(nb) < 8 {
		return 0
	}
	ga, gb := bigrams(na), bigrams(nb)
	if len(ga) == 0 || len(gb) == 0 {
		return 0
	}
	inter := 0
	union := len(ga)
	for g := range gb {
		if ga[g] {
			inter++
		} else {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func bigrams(s string) map[string]bool {
	runes := []rune(s)
	out := map[string]bool{}
	for i := 0; i+1 < len(runes); i++ {
		out[string(runes[i:i+2])] = true
	}
	return out
}

func longerText(a, b string) string {
	if len([]rune(b)) > len([]rune(a)) {
		return b
	}
	return a
}

func appendUnique(in []string, values ...string) []string {
	seen := map[string]bool{}
	for _, v := range in {
		seen[v] = true
	}
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			continue
		}
		in = append(in, v)
		seen[v] = true
	}
	return in
}

func mergeTags(a, b []string) []string {
	return appendUnique(a, b...)
}

func mergeStocks(in []model.NewsStock) []model.NewsStock {
	seen := map[string]bool{}
	var out []model.NewsStock
	for _, s := range in {
		if s.Code == "" || seen[s.Code] {
			continue
		}
		seen[s.Code] = true
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}
