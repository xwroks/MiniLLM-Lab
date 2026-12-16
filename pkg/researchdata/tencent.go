package researchdata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// TencentKlineBaseURL 是腾讯前复权/指数 K 线接口；P1-01 仅作为指数源的回退（Sohu 无 sh000985）。
const TencentKlineBaseURL = "https://proxy.finance.qq.com/ifzqgtimg/appstock/app/newfqkline/get"

// TencentFallbackFetcher 是可选的指数回退源能力（Sohu 无 sh000985 时使用腾讯 K 线）。
type TencentFallbackFetcher interface {
	FetchTencentKline(ctx context.Context, code, start, end string) ([]byte, error)
}

// FetchTencentKline 抓取腾讯 K 线原始响应；start/end 为 YYYY-MM-DD，count 为回看根数上限。
// 实测（2026-12-16）：param=sh000985,day,2024-01-02,2026-12-15,800,qfq 返回 800 行（含区间前 85 行），
// 区间内 715 行与 Sohu 交易日完全一致。
func (f *HTTPFetcher) FetchTencentKline(ctx context.Context, code, start, end string) ([]byte, error) {
	base := TencentKlineBaseURL
	// 980/800 根足以覆盖 3 年（715 交易日）；腾讯单次上限实测约 641（股票）~800（指数带区间）。
	param := fmt.Sprintf("%s,day,%s,%s,800,qfq", code, start, end)
	u := base + "?param=" + url.QueryEscape(param)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("tencent: build request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AIguLing-ResearchData/1.0")
	req.Header.Set("Referer", "http://finance.qq.com")
	client := f.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: request %s: %w", code, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("tencent: read %s: %w", code, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tencent: %s http %d (%d bytes)", code, resp.StatusCode, len(body))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("tencent: %s empty body", code)
	}
	return body, nil
}

// ParseTencentKline 解析腾讯 K 线原始 JSON（仅用于指数回退）。
// 行格式（实测）：[date, open, close, high, low, volume(手), {}, field7, amount(万元), ...]
// 注意：字段顺序与 Sohu 不同（Sohu 为 open, close, change, pct, low, high, vol, amount）。
// 本函数返回升序、过滤到 [start,end] 的 Bar；pre_close 取前一行 close（响应含区间前 85 行可覆盖首日），
// 首行无前值则 pre_close=0、pct=0；volume 手×100→股，amount 万元×10000→元；source=tencent。
func ParseTencentKline(code string, raw []byte, start, end, fetchedAt string) ([]Bar, ParseStats, error) {
	var st ParseStats
	start, err := NormalizeDate(start)
	if err != nil {
		return nil, st, err
	}
	end, err = NormalizeDate(end)
	if err != nil {
		return nil, st, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, st, fmt.Errorf("tencent parse %s: empty body", code)
	}
	var payload struct {
		Code int `json:"code"`
		Data map[string]struct {
			Day    [][]json.RawMessage `json:"day"`
			QfqDay [][]json.RawMessage `json:"qfqday"`
		} `json:"data"`
	}
	if err := json.Unmarshal(trimmed, &payload); err != nil {
		return nil, st, fmt.Errorf("tencent parse %s: decode: %w", code, err)
	}
	entry, ok := payload.Data[code]
	if !ok {
		for _, v := range payload.Data {
			entry, ok = v, true
			break
		}
	}
	rows := entry.Day
	if len(entry.QfqDay) > 0 {
		rows = entry.QfqDay
	}
	if !ok || len(rows) == 0 {
		return nil, st, fmt.Errorf("tencent parse %s: empty klines", code)
	}
	st.TotalRows = len(rows)
	type rawRow struct {
		date          string
		open, closePx float64
		high, low     float64
		volHands      float64
		amtWan        float64
	}
	all := make([]rawRow, 0, len(rows))
	for _, row := range rows {
		if len(row) < 6 {
			st.Skipped++
			continue
		}
		date, derr := NormalizeDate(rawToString(row[0]))
		if derr != nil {
			st.Skipped++
			continue
		}
		open, okO := parseNum(rawToString(row[1]))
		closePx, okC := parseNum(rawToString(row[2]))
		high, okH := parseNum(rawToString(row[3]))
		low, okL := parseNum(rawToString(row[4]))
		vol, okV := parseNum(rawToString(row[5]))
		if !okO || !okC || !okH || !okL || !okV || open <= 0 || closePx <= 0 || high < low || low <= 0 {
			st.Skipped++
			continue
		}
		amt := 0.0
		if len(row) > 8 {
			if v, oka := parseNum(rawToString(row[8])); oka {
				amt = v
			}
		}
		all = append(all, rawRow{date: date, open: open, closePx: closePx, high: high, low: low, volHands: vol, amtWan: amt})
	}
	if len(all) == 0 {
		return nil, st, fmt.Errorf("tencent parse %s: no valid row", code)
	}
	// 转升序（腾讯返回升序；稳健起见排序）。
	sortBarsByDate(all, func(r rawRow) string { return r.date })
	out := make([]Bar, 0, len(all))
	prevClose := 0.0
	for _, r := range all {
		pre := prevClose
		pct := 0.0
		if pre > 0 {
			pct = (r.closePx/pre - 1) * 100
		}
		if r.date >= start && r.date <= end {
			b := Bar{
				Code: code, Date: r.date,
				Open: round4(r.open), High: round4(r.high), Low: round4(r.low), Close: round4(r.closePx),
				PreClose:  round4(pre),
				Volume:    round4(r.volHands * 100),
				Amount:    round2(r.amtWan * 10000),
				Turnover:  0,
				PctChg:    round4(pct),
				Source:    "tencent",
				FetchedAt: fetchedAt,
			}
			out = append(out, b)
		}
		prevClose = r.closePx
	}
	if len(out) == 0 {
		return nil, st, fmt.Errorf("tencent parse %s: no row in [%s,%s]", code, start, end)
	}
	st.Rows = len(out)
	return out, st, nil
}

func sortBarsByDate[T any](rows []T, key func(T) string) {
	// 插入排序（行数 ~800，且源已基本有序；避免引入 sort 闭包开销/依赖）。
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && key(rows[j]) < key(rows[j-1]); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}
