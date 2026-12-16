package researchdata

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SohuBaseURL 是搜狐 hisHq 接口；可在测试中覆盖（HTTPFetcher.BaseURL）。
const SohuBaseURL = "https://q.stock.sohu.com/hisHq"

// HTTPFetcher 通过 HTTP 抓取搜狐 hisHq 原始响应；单次请求。
type HTTPFetcher struct {
	Client  *http.Client
	BaseURL string
}

// NewHTTPFetcher 构造默认抓取器（20s 超时，浏览器 UA + 搜狐 Referer）。
func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{
		Client:  &http.Client{Timeout: 20 * time.Second},
		BaseURL: SohuBaseURL,
	}
}

// FetchHisHq 发起 1 次 GET，返回原始响应体（不在此处解析/重试/限速；重试与限速由管线负责）。
func (f *HTTPFetcher) FetchHisHq(ctx context.Context, remoteCode, start, end string) ([]byte, error) {
	base := f.BaseURL
	if base == "" {
		base = SohuBaseURL
	}
	// start/end: YYYY-MM-DD -> YYYYMMDD（Sohu 接受两种写法，这里用紧凑格式）。
	u := fmt.Sprintf("%s?code=%s&start=%s&end=%s&stat=1&order=D&period=d&rt=json",
		base, remoteCode, strings.ReplaceAll(start, "-", ""), strings.ReplaceAll(end, "-", ""))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("sohu: build request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AIguLing-ResearchData/1.0")
	req.Header.Set("Referer", "https://q.stock.sohu.com/")
	client := f.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sohu: request %s: %w", remoteCode, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("sohu: read %s: %w", remoteCode, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sohu: %s http %d (%d bytes)", remoteCode, resp.StatusCode, len(body))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("sohu: %s empty body", remoteCode)
	}
	return body, nil
}

// SohuRemoteCode 把统一代码映射为搜狐接口代码：
//   - 股票/北交所：sh600519 -> cn_600519；bj920002 -> cn_920002（探针 2026-12-16 验证可用）
//   - 指数：sh000300 -> zs_000300；sz399001 -> zs_399001；bj899050 -> zs_899050（按 zs_ 规则，待验证）
func SohuRemoteCode(code string, index bool) (string, error) {
	c := strings.ToLower(strings.TrimSpace(code))
	if len(c) != 8 {
		return "", fmt.Errorf("researchdata: 非法代码 %q（需 sh/sz/bj + 6 位）", code)
	}
	switch c[:2] {
	case "sh", "sz", "bj":
	default:
		return "", fmt.Errorf("researchdata: 不支持的市场前缀 %q", code)
	}
	for _, r := range c[2:] {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("researchdata: 非法代码 %q", code)
		}
	}
	if index {
		return "zs_" + c[2:], nil
	}
	return "cn_" + c[2:], nil
}

// NormalizeDate 归一化 YYYYMMDD / YYYY-MM-DD -> YYYY-MM-DD。
func NormalizeDate(s string) (string, error) {
	t := strings.TrimSpace(s)
	if len(t) == 8 && !strings.Contains(t, "-") {
		t = t[:4] + "-" + t[4:6] + "-" + t[6:]
	}
	d, err := time.Parse("2006-01-02", t)
	if err != nil {
		return "", fmt.Errorf("researchdata: 非法日期 %q（需 YYYY-MM-DD 或 YYYYMMDD）", s)
	}
	return d.Format("2006-01-02"), nil
}

type sohuEnvelope struct {
	Status int                 `json:"status"`
	Code   string              `json:"code"`
	Hq     [][]json.RawMessage `json:"hq"`
}

func rawToString(r json.RawMessage) string {
	s := strings.TrimSpace(string(r))
	if s == "" || s == "null" {
		return ""
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var out string
		if json.Unmarshal(r, &out) == nil {
			return out
		}
	}
	return strings.Trim(s, `"`)
}

func parseNum(s string) (float64, bool) {
	t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	t = strings.ReplaceAll(t, ",", "")
	if t == "" || t == "-" || t == "--" {
		return 0, false
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// ParseSohuHisHq 解析搜狐 hisHq 原始 JSON：
//
//	行格式（实测 11 列）：[date, open, close, change, pct%, low, high, volume(手), amount(万元), turnover%, extra]
//	顺序：源返回倒序（新→旧）；本函数统一转为升序并过滤到 [start,end]。
//	单位换算：volume 手×100 -> 股；amount 万元×10000 -> 元；change = close - 前收（元）。
//	pre_close = close - change（若 change 不可用则用 close/(1+pct/100) 推算）。
//	非法/越界行计入 Skipped；若区间内无有效行返回错误。
func ParseSohuHisHq(code string, raw []byte, start, end, fetchedAt string) ([]Bar, ParseStats, error) {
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
		return nil, st, fmt.Errorf("sohu parse %s: empty body", code)
	}
	// 兼容部分错误/空返回：{"code":...,"hq":[]} 或 [{"hq":[]}]
	var env sohuEnvelope
	if trimmed[0] == '[' {
		var arr []sohuEnvelope
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return nil, st, fmt.Errorf("sohu parse %s: decode: %w", code, err)
		}
		if len(arr) > 0 {
			env = arr[0]
		}
	} else if trimmed[0] == '{' {
		if err := json.Unmarshal(trimmed, &env); err != nil {
			return nil, st, fmt.Errorf("sohu parse %s: decode: %w", code, err)
		}
	} else {
		return nil, st, fmt.Errorf("sohu parse %s: unexpected body prefix %q", code, string(trimmed[:min(16, len(trimmed))]))
	}
	st.TotalRows = len(env.Hq)
	if len(env.Hq) == 0 {
		return nil, st, fmt.Errorf("sohu parse %s: empty hq", code)
	}

	byDate := make(map[string]Bar, len(env.Hq))
	for _, row := range env.Hq {
		if len(row) < 10 {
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
		change, okCh := parseNum(rawToString(row[3]))
		pct, okP := parseNum(rawToString(row[4]))
		low, okL := parseNum(rawToString(row[5]))
		high, okH := parseNum(rawToString(row[6]))
		volHands, okV := parseNum(rawToString(row[7]))
		amtWan, okA := parseNum(rawToString(row[8]))
		turnover, _ := parseNum(rawToString(row[9]))
		if !okO || !okC || !okL || !okH || !okV || !okA {
			st.Skipped++
			continue
		}
		if open <= 0 || closePx <= 0 || low <= 0 || high <= 0 || high < low {
			st.Skipped++
			continue
		}
		if date < start || date > end {
			st.Skipped++
			continue
		}
		preClose := 0.0
		if okCh {
			preClose = closePx - change
		}
		if preClose <= 0 && okP {
			preClose = closePx / (1 + pct/100)
		}
		pctChg := pct
		if !okP && preClose > 0 {
			pctChg = (closePx/preClose - 1) * 100
		}
		b := Bar{
			Code: code, Date: date,
			Open: round4(open), High: round4(high), Low: round4(low), Close: round4(closePx),
			PreClose:  round4(preClose),
			Volume:    round4(volHands * 100), // 手 -> 股
			Amount:    round2(amtWan * 10000), // 万元 -> 元
			Turnover:  round4(turnover),
			PctChg:    round4(pctChg),
			Source:    SourceSohu,
			FetchedAt: fetchedAt,
		}
		if _, dup := byDate[date]; dup {
			st.Duplicates++
		}
		byDate[date] = b
	}
	if len(byDate) == 0 {
		return nil, st, fmt.Errorf("sohu parse %s: no valid row in [%s,%s] (total=%d skipped=%d)", code, start, end, st.TotalRows, st.Skipped)
	}
	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	out := make([]Bar, 0, len(dates))
	for _, d := range dates {
		out = append(out, byDate[d])
	}
	st.Rows = len(out)
	return out, st, nil
}

// SHA256Hex 返回原始响应的 SHA-256 十六进制（证据链）。
func SHA256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
