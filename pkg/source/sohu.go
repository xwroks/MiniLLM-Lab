package source

import (
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// SohuSource 搜狐证券行情源（第四备源）。
// 实时行情为 JSONP 页面，单只请求；日 K 使用 hisHq 接口。
type SohuSource struct {
	client *http.Client
}

func NewSohu() *SohuSource {
	return &SohuSource{client: &http.Client{Timeout: 2 * time.Second}}
}

func (s *SohuSource) Name() string { return "sohu" }

func (s *SohuSource) ChartPriority() int { return 2 }

func (s *SohuSource) FetchQuotes(codes []string) (map[string]model.Stock, error) {
	if len(codes) == 0 {
		return map[string]model.Stock{}, nil
	}

	type result struct {
		code  string
		stock model.Stock
		err   error
	}
	ch := make(chan result, len(codes))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for _, code := range codes {
		wg.Add(1)
		go func(code string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			q, err := s.fetchQuote(code)
			ch <- result{code: code, stock: q, err: err}
		}(code)
	}
	wg.Wait()
	close(ch)

	out := make(map[string]model.Stock, len(codes))
	var errs []string
	for r := range ch {
		if r.err != nil {
			errs = append(errs, r.code+": "+r.err.Error())
			continue
		}
		if r.stock.Price > 0 {
			out[r.code] = r.stock
		}
	}
	if len(out) == 0 {
		if len(errs) == 0 {
			errs = []string{"empty result"}
		}
		return nil, fmt.Errorf("sohu fetch: %s", strings.Join(errs, "; "))
	}
	return out, nil
}

func (s *SohuSource) fetchQuote(code string) (model.Stock, error) {
	kind, num, err := sohuCodeParts(code)
	if err != nil {
		return model.Stock{}, err
	}
	u := fmt.Sprintf("https://hq.stock.sohu.com/%s/%s/%s_%s-1.html", kind, last3(num), kind, num)
	body, err := s.get(u)
	if err != nil {
		return model.Stock{}, err
	}
	return parseSohuQuote(body, code)
}

// FetchBars 日 K（搜狐 hisHq，作为腾讯/新浪之后的备源）。
func (s *SohuSource) FetchBars(code string, count int) ([]model.Bar, error) {
	if count <= 0 {
		count = 120
	}
	kind, num, err := sohuCodeParts(code)
	if err != nil {
		return nil, err
	}
	start := time.Now().AddDate(-2, 0, 0).Format("20060102")
	end := time.Now().Format("20060102")
	u := fmt.Sprintf("https://q.stock.sohu.com/hisHq?code=%s_%s&start=%s&end=%s&stat=1&order=D&period=d&rt=json", kind, num, start, end)
	body, err := s.get(u)
	if err != nil {
		return nil, err
	}
	return parseSohuBars(body, count)
}

// FetchChart 搜狐支持日线；周线/月线由日线聚合，分时无数据。
func (s *SohuSource) FetchChart(code, period string, count int) ([]model.Bar, error) {
	switch NormalizePeriod(period) {
	case PeriodMinute:
		return nil, fmt.Errorf("sohu does not support minute bars")
	case PeriodWeek:
		if count <= 0 {
			count = DefaultCount(PeriodWeek)
		}
		daily, err := s.FetchBars(code, count*6)
		if err != nil {
			return nil, err
		}
		return aggregateBars(daily, PeriodWeek, count)
	case PeriodMonth:
		if count <= 0 {
			count = DefaultCount(PeriodMonth)
		}
		daily, err := s.FetchBars(code, count*23)
		if err != nil {
			return nil, err
		}
		return aggregateBars(daily, PeriodMonth, count)
	default:
		if count <= 0 {
			count = DefaultCount(PeriodDay)
		}
		return s.FetchBars(code, count)
	}
}

func (s *SohuSource) get(u string) ([]byte, error) {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://q.stock.sohu.com/")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	if !utf8.Valid(body) {
		if decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(body); err == nil {
			body = decoded
		}
	}
	return body, nil
}

func sohuCodeParts(code string) (kind, num string, err error) {
	c := strings.ToLower(strings.TrimSpace(code))
	if len(c) != 8 || (c[:2] != "sh" && c[:2] != "sz") {
		return "", "", fmt.Errorf("unsupported code %q", code)
	}
	prefix, num := c[:2], c[2:]
	// 上证 000xxx、深证 399xxx 走指数路径，其余走个股路径。
	if (prefix == "sh" && strings.HasPrefix(num, "000")) || (prefix == "sz" && strings.HasPrefix(num, "399")) {
		return "zs", num, nil
	}
	return "cn", num, nil
}

func last3(s string) string {
	if len(s) <= 3 {
		return s
	}
	return s[len(s)-3:]
}

func parseSohuQuote(body []byte, code string) (model.Stock, error) {
	a1, err := sohuField(body, "price_A1")
	if err != nil {
		return model.Stock{}, err
	}
	a2, err := sohuField(body, "price_A2")
	if err != nil {
		return model.Stock{}, err
	}
	tm, _ := sohuField(body, "time")
	if len(a1) < 5 || len(a2) < 13 {
		return model.Stock{}, fmt.Errorf("unexpected fields")
	}

	price := sohuFloat(a1[2])
	if price <= 0 {
		price = sohuFloat(a2[13])
	}
	prevClose := sohuFloat(a2[1])
	open := sohuFloat(a2[3])
	high := sohuFloat(a2[5])
	low := sohuFloat(a2[7])
	volume := int64(sohuFloat(a2[8]) * 100) // 搜狐为手，统一为股
	amount := sohuFloat(a2[12]) * 10000     // 万元 -> 元
	changePct := sohuPercent(a1[4])
	if changePct == 0 && prevClose > 0 {
		changePct = (price - prevClose) / prevClose * 100
	}

	q := model.Stock{
		Code: code, Name: a1[1],
		Price: price, PrevClose: prevClose, Open: open,
		High: high, Low: low, Volume: volume, Amount: amount,
		ChangePct: changePct,
		LimitUp:   round2(prevClose * 1.1),
		LimitDown: round2(prevClose * 0.9),
		Time:      sohuQuoteTime(tm),
	}
	if q.Price <= 0 {
		return model.Stock{}, fmt.Errorf("empty price")
	}
	return q, nil
}

// sohuField 从 JSONP 的 JS 对象中提取一维数组。
// 搜狐返回的是单引号 JS 对象（非严格 JSON），只取需要的简单数组，避免解析嵌套字段。
func sohuField(body []byte, key string) ([]string, error) {
	s := string(body)
	needles := []string{"'" + key + "':[", `"` + key + `":[`}
	for _, needle := range needles {
		idx := strings.Index(s, needle)
		if idx < 0 {
			continue
		}
		start := idx + len(needle) - 1
		end := strings.IndexByte(s[start:], ']')
		if end < 0 {
			return nil, fmt.Errorf("unterminated %s", key)
		}
		raw := s[start+1 : start+end]
		raw = strings.ReplaceAll(raw, "'", `"`)
		var arr []any
		if err := json.Unmarshal([]byte("["+raw+"]"), &arr); err != nil {
			return nil, fmt.Errorf("decode %s: %w", key, err)
		}
		out := make([]string, 0, len(arr))
		for _, v := range arr {
			out = append(out, fmt.Sprint(v))
		}
		return out, nil
	}
	return nil, fmt.Errorf("missing %s", key)
}

func parseSohuBars(body []byte, count int) ([]model.Bar, error) {
	var payload []struct {
		Status int        `json:"status"`
		Hq     [][]string `json:"hq"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if len(payload) == 0 || len(payload[0].Hq) == 0 {
		return nil, fmt.Errorf("empty bars")
	}
	bars := make([]model.Bar, 0, len(payload[0].Hq))
	for _, row := range payload[0].Hq {
		if len(row) < 8 {
			continue
		}
		closePx := sohuFloat(row[2])
		if row[0] == "" || closePx <= 0 {
			continue
		}
		bars = append(bars, model.Bar{
			Date: row[0], Open: sohuFloat(row[1]), Close: closePx,
			High: sohuFloat(row[6]), Low: sohuFloat(row[5]),
			Volume: int64(sohuFloat(row[7])),
		})
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("empty bars")
	}
	// 搜狐 hisHq 按时间倒序返回，统一转为升序，与腾讯/新浪一致。
	for i, j := 0, len(bars)-1; i < j; i, j = i+1, j-1 {
		bars[i], bars[j] = bars[j], bars[i]
	}
	if len(bars) > count {
		bars = bars[len(bars)-count:]
	}
	return bars, nil
}

func sohuFloat(v string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
	return f
}

func sohuPercent(v string) float64 {
	return sohuFloat(strings.TrimSuffix(strings.TrimSpace(v), "%"))
}

func sohuQuoteTime(parts []string) time.Time {
	if len(parts) < 6 {
		return time.Now()
	}
	nums := make([]int, 6)
	for i := 0; i < 6; i++ {
		nums[i], _ = strconv.Atoi(parts[i])
	}
	if nums[0] < 2000 {
		return time.Now()
	}
	t := time.Date(nums[0], time.Month(nums[1]), nums[2], nums[3], nums[4], nums[5], 0, time.FixedZone("CST", 8*3600))
	if t.IsZero() {
		return time.Now()
	}
	return t
}
