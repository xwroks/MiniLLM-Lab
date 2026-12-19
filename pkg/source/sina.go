package source

import (
	"aiguling/pkg/model"
	"aiguling/pkg/netguard"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// SinaSource 新浪行情源（备）
type SinaSource struct {
	client *http.Client
}

func NewSina() *SinaSource {
	return &SinaSource{client: &http.Client{Timeout: 6 * time.Second}}
}

func (s *SinaSource) Name() string { return "sina" }

func (s *SinaSource) ChartPriority() int { return 1 }

// FetchQuotes 批量获取实时行情
// 接口: http://hq.sinajs.cn/list=sh600519,sz000858
// 返回: var hq_str_sh600519="贵州茅台,1688.00,1685.00,1686.00,...";
func (s *SinaSource) FetchQuotes(codes []string) (map[string]model.Stock, error) {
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
		url := "http://hq.sinajs.cn/list=" + strings.Join(batch, ",")
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("Referer", "http://finance.sina.com.cn")
		resp, err := s.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("sina fetch: %w", err)
		}
		body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
		resp.Body.Close()
		// 新浪接口返回 GBK 编码，转 UTF-8
		if decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(body); err == nil {
			body = decoded
		}
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(line)
			if !strings.Contains(line, `="`) {
				continue
			}
			// var hq_str_sh600519="..."
			codeStart := strings.Index(line, "hq_str_")
			if codeStart < 0 {
				continue
			}
			codeStart += 7
			codeEnd := strings.Index(line[codeStart:], `=`)
			if codeEnd < 0 {
				continue
			}
			fullCode := line[codeStart : codeStart+codeEnd]
			contentStart := strings.Index(line, `"`)
			contentEnd := strings.LastIndex(line, `"`)
			if contentStart < 0 || contentEnd <= contentStart {
				continue
			}
			content := line[contentStart+1 : contentEnd]
			fields := strings.Split(content, ",")
			if len(fields) < 32 {
				continue
			}
			name := fields[0]
			open, _ := strconv.ParseFloat(fields[1], 64)
			prevClose, _ := strconv.ParseFloat(fields[2], 64)
			price, _ := strconv.ParseFloat(fields[3], 64)
			high, _ := strconv.ParseFloat(fields[4], 64)
			low, _ := strconv.ParseFloat(fields[5], 64)
			bid1, _ := strconv.ParseFloat(fields[6], 64)
			ask1, _ := strconv.ParseFloat(fields[7], 64)
			if bid1 < 0 {
				bid1 = 0
			}
			if ask1 < 0 {
				ask1 = 0
			}
			vol, _ := strconv.ParseInt(fields[8], 10, 64)
			amount, _ := strconv.ParseFloat(fields[9], 64)
			changePct := 0.0
			if prevClose > 0 {
				changePct = (price - prevClose) / prevClose * 100
			}
			st := model.Stock{
				Code: fullCode, Name: name, Price: price,
				PrevClose: prevClose, Open: open, High: high, Low: low,
				Volume: vol, Amount: amount, ChangePct: changePct,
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

// FetchBars 获取日K线（腾讯主源失败时的新浪备源）
// 接口: https://money.finance.sina.com.cn/quotes_service/api/json_v2.php/CN_MarketData.getKLineData?symbol=sh600036&scale=240&ma=no&datalen=120
func (s *SinaSource) FetchBars(code string, count int) ([]model.Bar, error) {
	return s.FetchChart(code, PeriodDay, count)
}

// FetchChart 新浪提供日线/5分钟线；周线和月线由日线聚合，避免依赖额外接口。
func (s *SinaSource) FetchChart(code, period string, count int) ([]model.Bar, error) {
	switch NormalizePeriod(period) {
	case PeriodMinute:
		return s.fetchMinute(code)
	case PeriodWeek:
		if count <= 0 {
			count = DefaultCount(PeriodWeek)
		}
		daily, err := s.fetchDaily(code, count*6)
		if err != nil {
			return nil, err
		}
		return aggregateBars(daily, PeriodWeek, count)
	case PeriodMonth:
		if count <= 0 {
			count = DefaultCount(PeriodMonth)
		}
		daily, err := s.fetchDaily(code, count*23)
		if err != nil {
			return nil, err
		}
		return aggregateBars(daily, PeriodMonth, count)
	default:
		if count <= 0 {
			count = DefaultCount(PeriodDay)
		}
		return s.fetchDaily(code, count)
	}
}

func (s *SinaSource) fetchDaily(code string, count int) ([]model.Bar, error) {
	if count <= 0 {
		count = 120
	}
	url := fmt.Sprintf("https://money.finance.sina.com.cn/quotes_service/api/json_v2.php/CN_MarketData.getKLineData?symbol=%s&scale=240&ma=no&datalen=%d", code, count)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Referer", "https://finance.sina.com.cn")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sina bars: %w", err)
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	var rows []struct {
		Day    string `json:"day"`
		Open   string `json:"open"`
		High   string `json:"high"`
		Low    string `json:"low"`
		Close  string `json:"close"`
		Volume string `json:"volume"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("sina bars decode: %w", err)
	}
	bars := make([]model.Bar, 0, len(rows))
	for _, r := range rows {
		open, _ := strconv.ParseFloat(r.Open, 64)
		high, _ := strconv.ParseFloat(r.High, 64)
		low, _ := strconv.ParseFloat(r.Low, 64)
		close, _ := strconv.ParseFloat(r.Close, 64)
		vol, _ := strconv.ParseInt(r.Volume, 10, 64)
		if r.Day == "" || close <= 0 {
			continue
		}
		bars = append(bars, model.Bar{
			Date: r.Day, Open: open, High: high, Low: low, Close: close, Volume: vol,
		})
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("sina bars empty")
	}
	return normalizeBars(bars), nil
}

func (s *SinaSource) fetchMinute(code string) ([]model.Bar, error) {
	url := fmt.Sprintf("https://money.finance.sina.com.cn/quotes_service/api/json_v2.php/CN_MarketData.getKLineData?symbol=%s&scale=5&ma=no&datalen=96", code)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Referer", "https://finance.sina.com.cn")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sina minute: %w", err)
	}
	defer resp.Body.Close()
	body, _ := netguard.ReadBody(resp.Body, netguard.MaxBody)
	var rows []struct {
		Day    string `json:"day"`
		Open   string `json:"open"`
		High   string `json:"high"`
		Low    string `json:"low"`
		Close  string `json:"close"`
		Volume string `json:"volume"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("sina minute decode: %w", err)
	}
	type minuteRow struct {
		tradeDate, hm               string
		open, high, low, close, vol float64
	}
	parsed := make([]minuteRow, 0, len(rows))
	latest := ""
	for _, r := range rows {
		closePx, _ := strconv.ParseFloat(r.Close, 64)
		if closePx <= 0 || strings.TrimSpace(r.Day) == "" {
			continue
		}
		raw := strings.TrimSpace(r.Day)
		td := minuteTradeDate(raw)
		if td == "" {
			continue
		}
		hm := raw
		if idx := strings.LastIndex(raw, " "); idx >= 0 && len(raw) >= idx+6 {
			hm = raw[idx+1 : idx+6] // 2026-12-04 09:30:00 -> 09:30
		}
		vol, _ := strconv.ParseFloat(r.Volume, 64)
		parsed = append(parsed, minuteRow{tradeDate: td, hm: hm, open: atof(r.Open), high: atof(r.High),
			low: atof(r.Low), close: closePx, vol: vol})
		if td > latest {
			latest = td
		}
	}
	// 新浪 5 分钟线一次返回跨日数据；分时图只展示最新交易日，且均价仅按该日累计成交计算。
	bars := make([]model.Bar, 0, len(parsed))
	var cumVol, cumAmount float64
	for _, p := range parsed {
		if p.tradeDate != latest {
			continue
		}
		cumVol += p.vol
		cumAmount += p.close * p.vol
		avg := 0.0
		if cumVol > 0 {
			avg = cumAmount / cumVol
		}
		bars = append(bars, model.Bar{
			Date: p.hm, TradeDate: p.tradeDate, Open: p.open, High: p.high, Low: p.low,
			Close: p.close, Volume: int64(p.vol), Avg: roundTo(avg, 2),
		})
	}
	if len(bars) == 0 {
		return nil, fmt.Errorf("sina minute empty")
	}
	return bars, nil
}
