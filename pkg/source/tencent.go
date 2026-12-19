package source

import (
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// TencentSource 腾讯行情源（主）
type TencentSource struct {
	client *http.Client
}

func NewTencent() *TencentSource {
	return &TencentSource{client: &http.Client{Timeout: 6 * time.Second}}
}

func (s *TencentSource) Name() string { return "tencent" }

func (s *TencentSource) ChartPriority() int { return 0 }

// FetchQuotes 批量获取实时行情
// 接口: http://qt.gtimg.cn/q=sh600519,sz000858
// 返回: v_sh600519="1~贵州茅台~600519~1688.00~1685.00~..."
func (s *TencentSource) FetchQuotes(codes []string) (map[string]model.Stock, error) {
	if len(codes) == 0 {
		return map[string]model.Stock{}, nil
	}
	// 分批，每批最多 50 只
	result := map[string]model.Stock{}
	for i := 0; i < len(codes); i += 50 {
		end := i + 50
		if end > len(codes) {
			end = len(codes)
		}
		batch := codes[i:end]
		url := "http://qt.gtimg.cn/q=" + strings.Join(batch, ",")
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Referer", "http://finance.qq.com")
		resp, err := s.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("tencent fetch: %w", err)
		}
		body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
		resp.Body.Close()
		// 腾讯接口返回 GBK 编码，转 UTF-8
		if decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(body); err == nil {
			body = decoded
		}
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || !strings.Contains(line, "=") {
				continue
			}
			// v_sh600519="..."
			idx := strings.Index(line, `"`)
			if idx < 0 {
				continue
			}
			content := line[idx+1:]
			content = strings.TrimSuffix(content, `";`)
			content = strings.TrimSuffix(content, `"`)
			fields := strings.Split(content, "~")
			if len(fields) < 33 {
				continue
			}
			code := fields[2]
			// 前缀：优先用请求列表中的市场前缀（指数如 sh000001 首位非 6/9，不能按数字猜）
			prefix := ""
			for _, reqCode := range batch {
				if strings.HasSuffix(reqCode, code) {
					prefix = reqCode[:2]
					break
				}
			}
			if prefix == "" {
				if strings.HasPrefix(code, "6") || strings.HasPrefix(code, "9") {
					prefix = "sh"
				} else {
					prefix = "sz"
				}
			}
			fullCode := prefix + code
			price, _ := strconv.ParseFloat(fields[3], 64)
			prevClose, _ := strconv.ParseFloat(fields[4], 64)
			open, _ := strconv.ParseFloat(fields[5], 64)
			vol, _ := strconv.ParseInt(fields[6], 10, 64)
			bid1, _ := strconv.ParseFloat(fields[9], 64)
			ask1, _ := strconv.ParseFloat(fields[19], 64)
			if bid1 < 0 {
				bid1 = 0
			}
			if ask1 < 0 {
				ask1 = 0
			}
			high, _ := strconv.ParseFloat(fields[33], 64)
			low, _ := strconv.ParseFloat(fields[34], 64)
			changePct, _ := strconv.ParseFloat(fields[32], 64)
			amount, _ := strconv.ParseFloat(fields[37], 64)
			// 腾讯成交量单位为手，统一换算为股，保证切源时量纲一致
			vol *= 100
			st := model.Stock{
				Code: fullCode, Name: fields[1], Price: price,
				PrevClose: prevClose, Open: open, High: high, Low: low,
				Volume: vol, Amount: amount * 10000, ChangePct: changePct,
				LimitUp:   round2(prevClose * 1.1),
				LimitDown: round2(prevClose * 0.9),
				Bid1:      bid1,
				Ask1:      ask1,
				Time:      time.Now(),
			}
			result[fullCode] = st
		}
	}
	return result, nil
}

// FetchBars 获取日K线（保留旧接口，内部走统一的图表接口）
func (s *TencentSource) FetchBars(code string, count int) ([]model.Bar, error) {
	return s.FetchChart(code, PeriodDay, count)
}

// FetchChart 支持分时、日K、周K、月K。分时来自腾讯当日分钟线，日/周/月来自前复权 K 线接口。
func (s *TencentSource) FetchChart(code, period string, count int) ([]model.Bar, error) {
	switch NormalizePeriod(period) {
	case PeriodMinute:
		return s.fetchMinute(code)
	case PeriodWeek:
		if count <= 0 {
			count = DefaultCount(PeriodWeek)
		}
		return s.fetchKline(code, "week", count)
	case PeriodMonth:
		if count <= 0 {
			count = DefaultCount(PeriodMonth)
		}
		return s.fetchKline(code, "month", count)
	default:
		if count <= 0 {
			count = DefaultCount(PeriodDay)
		}
		return s.fetchKline(code, "day", count)
	}
}

func (s *TencentSource) fetchKline(code, period string, count int) ([]model.Bar, error) {
	url := fmt.Sprintf("https://proxy.finance.qq.com/ifzqgtimg/appstock/app/newfqkline/get?param=%s,%s,,,%d,qfq", code, period, count)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Referer", "http://finance.qq.com")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	bars, err := parseTencentBars(string(body), period)
	if err != nil {
		return nil, err
	}
	return tailBars(normalizeBars(bars), count), nil
}

func (s *TencentSource) fetchMinute(code string) ([]model.Bar, error) {
	url := "https://web.ifzq.gtimg.cn/appstock/app/minute/query?code=" + code
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Referer", "http://finance.qq.com")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	return parseTencentMinute(body, code)
}

func parseTencentMinute(body []byte, code string) ([]model.Bar, error) {
	var payload struct {
		Code int `json:"code"`
		Data map[string]struct {
			Data struct {
				Data []string `json:"data"`
				Date string   `json:"date"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("tencent minute decode: %w", err)
	}
	entry, ok := payload.Data[code]
	if !ok {
		for _, v := range payload.Data {
			entry = v
			ok = true
			break
		}
	}
	if !ok || len(entry.Data.Data) == 0 {
		return nil, fmt.Errorf("tencent minute empty")
	}

	bars := make([]model.Bar, 0, len(entry.Data.Data))
	tradeDate := minuteTradeDate(entry.Data.Date)
	var prevClose float64
	var prevCumVol float64
	for _, row := range entry.Data.Data {
		fields := strings.Fields(strings.TrimSpace(row))
		if len(fields) < 4 || len(fields[0]) != 4 {
			continue
		}
		price := atof(fields[1])
		cumVol := atof(fields[2]) * 100 // 手 -> 股
		cumAmount := atof(fields[3])
		if price <= 0 {
			continue
		}
		open := prevClose
		if open <= 0 {
			open = price
		}
		high, low := price, price
		if open > high {
			high = open
		}
		if open < low {
			low = open
		}
		vol := cumVol - prevCumVol
		if vol < 0 {
			vol = 0
		}
		avg := 0.0
		if cumVol > 0 {
			avg = cumAmount / cumVol
		}
		hhmm := fields[0][:2] + ":" + fields[0][2:]
		if hhmm > "15:00" {
			continue
		}
		bars = append(bars, model.Bar{
			Date: hhmm, TradeDate: tradeDate, Open: roundTo(open, 2), High: roundTo(high, 2),
			Low: roundTo(low, 2), Close: roundTo(price, 2), Volume: int64(vol),
			Avg: roundTo(avg, 2),
		})
		prevClose = price
		prevCumVol = cumVol
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("tencent minute empty")
	}
	return bars, nil
}

func parseTencentBars(body, period string) ([]model.Bar, error) {
	// 腾讯返回 qfqday / qfqweek / qfqmonth 三种数组，按周期取对应字段。
	keys := []string{`"qfq` + period + `"`, `"` + period + `"`}
	if period == PeriodDay {
		keys = append(keys, `"day"`, `"qfqday"`)
	}
	dayIdx := -1
	for _, key := range keys {
		if idx := strings.Index(body, key); idx >= 0 {
			dayIdx = idx
			break
		}
	}
	if dayIdx < 0 {
		return nil, fmt.Errorf("tencent %s bars missing", period)
	}
	var bars []model.Bar
	start := strings.Index(body[dayIdx:], `[[`)
	if start < 0 {
		return bars, nil
	}
	start += dayIdx
	depth := 0
	end := start
	for i := start; i < len(body); i++ {
		if body[i] == '[' {
			depth++
		} else if body[i] == ']' {
			depth--
			if depth == 0 {
				end = i + 1
				break
			}
		}
	}
	arrayStr := body[start:end]
	// 解析每一行 ["2024-01-02","10.00","10.50","9.80","10.20","123456"]
	for _, line := range strings.Split(arrayStr, "],[") {
		line = strings.Trim(line, "[]")
		fields := strings.Split(line, ",")
		if len(fields) < 6 {
			continue
		}
		date := strings.Trim(fields[0], `"`)
		open, _ := strconv.ParseFloat(strings.Trim(fields[1], `"`), 64)
		close, _ := strconv.ParseFloat(strings.Trim(fields[2], `"`), 64)
		high, _ := strconv.ParseFloat(strings.Trim(fields[3], `"`), 64)
		low, _ := strconv.ParseFloat(strings.Trim(fields[4], `"`), 64)
		volF, _ := strconv.ParseFloat(strings.Trim(fields[5], `"`), 64)
		vol := int64(volF)
		bars = append(bars, model.Bar{
			Date: date, Open: open, Close: close, High: high, Low: low, Volume: vol,
		})
	}
	return bars, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
