package source

import (
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// EastmoneySource 东方财富行情源（第三备源）
// 实时行情使用批量列表接口，避免单只接口的限流问题。
type EastmoneySource struct {
	client *http.Client
}

func NewEastmoney() *EastmoneySource {
	return &EastmoneySource{client: &http.Client{Timeout: 6 * time.Second}}
}

func (s *EastmoneySource) Name() string { return "eastmoney" }

func (s *EastmoneySource) ChartPriority() int { return 0 }

const eastmoneyUT = "fa5fd1943c7b386f172d6893dbfba10b"

// FetchQuotes 批量获取实时行情
// 接口: https://push2.eastmoney.com/api/qt/ulist.np/get?secids=1.600036,0.000001
func (s *EastmoneySource) FetchQuotes(codes []string) (map[string]model.Stock, error) {
	if len(codes) == 0 {
		return map[string]model.Stock{}, nil
	}

	result := map[string]model.Stock{}
	for i := 0; i < len(codes); i += 50 {
		end := i + 50
		if end > len(codes) {
			end = len(codes)
		}
		batch := codes[i:end]

		secids := make([]string, 0, len(batch))
		for _, c := range batch {
			secid, err := eastmoneySecid(c)
			if err != nil {
				continue
			}
			secids = append(secids, secid)
		}
		if len(secids) == 0 {
			continue
		}

		q := url.Values{}
		q.Set("fltt", "1")
		q.Set("invt", "2")
		q.Set("fields", "f12,f13,f14,f2,f3,f4,f5,f6,f15,f16,f17,f18")
		q.Set("secids", strings.Join(secids, ","))
		q.Set("ut", eastmoneyUT)

		req, _ := http.NewRequest("GET", "https://push2.eastmoney.com/api/qt/ulist.np/get?"+q.Encode(), nil)
		req.Header.Set("Referer", "https://quote.eastmoney.com/")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		resp, err := s.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("eastmoney fetch: %w", err)
		}
		body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("eastmoney fetch: http %d", resp.StatusCode)
		}

		var payload struct {
			Data struct {
				Diff []map[string]any `json:"diff"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, fmt.Errorf("eastmoney decode: %w", err)
		}
		if len(payload.Data.Diff) == 0 {
			return nil, fmt.Errorf("eastmoney empty result")
		}

		for _, item := range payload.Data.Diff {
			code := emString(item["f12"])
			if code == "" {
				continue
			}
			market := int(emFloat(item["f13"]))
			prefix := "sz"
			if market == 1 {
				prefix = "sh"
			}
			fullCode := prefix + code

			price := emFloat(item["f2"]) / 100
			prevClose := emFloat(item["f18"]) / 100
			open := emFloat(item["f17"]) / 100
			high := emFloat(item["f15"]) / 100
			low := emFloat(item["f16"]) / 100
			changePct := emFloat(item["f3"]) / 100
			volume := int64(emFloat(item["f5"]) * 100) // 东财 f5 为手，统一为股
			amount := emFloat(item["f6"])

			// 停牌/无有效报价时跳过，交给下一源补齐
			if price <= 0 {
				continue
			}
			result[fullCode] = model.Stock{
				Code: fullCode, Name: emString(item["f14"]),
				Price: price, PrevClose: prevClose, Open: open,
				High: high, Low: low, Volume: volume, Amount: amount,
				ChangePct: changePct,
				LimitUp:   round2(prevClose * 1.1),
				LimitDown: round2(prevClose * 0.9),
				Time:      time.Now(),
			}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("eastmoney empty result")
	}
	return result, nil
}

func (s *EastmoneySource) FetchBars(code string, count int) ([]model.Bar, error) {
	return s.FetchChart(code, PeriodDay, count)
}

// FetchChart 东方财富支持分时（trends2）与日/周/月K（kline）。
func (s *EastmoneySource) FetchChart(code, period string, count int) ([]model.Bar, error) {
	secid, err := eastmoneySecid(code)
	if err != nil {
		return nil, err
	}
	switch NormalizePeriod(period) {
	case PeriodMinute:
		return s.fetchTrends(secid)
	case PeriodWeek:
		if count <= 0 {
			count = DefaultCount(PeriodWeek)
		}
		return s.fetchKline(secid, 102, count)
	case PeriodMonth:
		if count <= 0 {
			count = DefaultCount(PeriodMonth)
		}
		return s.fetchKline(secid, 103, count)
	default:
		if count <= 0 {
			count = DefaultCount(PeriodDay)
		}
		return s.fetchKline(secid, 101, count)
	}
}

func (s *EastmoneySource) fetchKline(secid string, klt, count int) ([]model.Bar, error) {
	q := url.Values{}
	q.Set("secid", secid)
	q.Set("fields1", "f1,f2,f3,f4,f5,f6")
	q.Set("fields2", "f51,f52,f53,f54,f55,f56,f57,f58")
	q.Set("klt", strconv.Itoa(klt))
	q.Set("fqt", "1")
	q.Set("beg", "0")
	q.Set("end", "20500101")
	q.Set("lmt", strconv.Itoa(count))
	u := "https://push2his.eastmoney.com/api/qt/stock/kline/get?" + q.Encode()
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("Referer", "https://quote.eastmoney.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("eastmoney kline: %w", err)
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("eastmoney kline: http %d", resp.StatusCode)
	}
	var payload struct {
		Data struct {
			Klines []string `json:"klines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("eastmoney kline decode: %w", err)
	}
	bars := make([]model.Bar, 0, len(payload.Data.Klines))
	for _, row := range payload.Data.Klines {
		f := strings.Split(row, ",")
		if len(f) < 6 {
			continue
		}
		// 日期, 开, 收, 高, 低, 成交量(手), 成交额, 振幅...
		vol := atof(f[5]) * 100
		b := model.Bar{
			Date: strings.TrimSpace(f[0]), Open: atof(f[1]), Close: atof(f[2]),
			High: atof(f[3]), Low: atof(f[4]), Volume: int64(vol),
		}
		if b.Close <= 0 {
			continue
		}
		bars = append(bars, b)
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("eastmoney kline empty")
	}
	return normalizeBars(bars), nil
}

func (s *EastmoneySource) fetchTrends(secid string) ([]model.Bar, error) {
	q := url.Values{}
	q.Set("secid", secid)
	q.Set("fields1", "f1,f2,f3,f4,f5,f6,f7,f8,f9,f10,f11,f12,f13")
	q.Set("fields2", "f51,f52,f53,f54,f55,f56,f57,f58")
	q.Set("iscr", "0")
	q.Set("ndays", "1")
	u := "https://push2his.eastmoney.com/api/qt/stock/trends2/get?" + q.Encode()
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("Referer", "https://quote.eastmoney.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("eastmoney trends: %w", err)
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("eastmoney trends: http %d", resp.StatusCode)
	}
	var payload struct {
		Data struct {
			Trends []string `json:"trends"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("eastmoney trends decode: %w", err)
	}
	bars := make([]model.Bar, 0, len(payload.Data.Trends))
	for _, row := range payload.Data.Trends {
		f := strings.Split(row, ",")
		if len(f) < 7 {
			continue
		}
		// 时间, 开, 收, 高, 低, 成交量(手), 成交额, 均价
		full := strings.TrimSpace(f[0])
		ts := full
		if len(ts) >= 16 {
			ts = ts[len(ts)-5:]
		}
		b := model.Bar{
			Date: ts, TradeDate: minuteTradeDate(full), Open: atof(f[1]), Close: atof(f[2]), High: atof(f[3]),
			Low: atof(f[4]), Volume: int64(atof(f[5]) * 100),
		}
		if len(f) > 7 {
			b.Avg = atof(f[7])
		}
		if b.Close <= 0 {
			continue
		}
		bars = append(bars, b)
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("eastmoney trends empty")
	}
	return bars, nil
}

func eastmoneySecid(code string) (string, error) {
	c := strings.ToLower(strings.TrimSpace(code))
	switch {
	case strings.HasPrefix(c, "sh") && len(c) == 8:
		return "1." + c[2:], nil
	case strings.HasPrefix(c, "sz") && len(c) == 8:
		return "0." + c[2:], nil
	case len(c) == 6:
		if c[0] == '6' || c[0] == '9' {
			return "1." + c, nil
		}
		return "0." + c, nil
	}
	return "", fmt.Errorf("unsupported code %q", code)
}

func emFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case json.Number:
		f, _ := x.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	default:
		return 0
	}
}

func emString(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}
