// Package verify 用 Tushare 免费日线对账本系统落库的收盘快照。
// 只在配置了 token 时启用，不承担主链路，任何失败都不影响行情与撮合。
package verify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"aiguling/pkg/netguard"
)

const defaultBase = "https://api.tushare.pro"

// DailyBar 是 Tushare 返回的一只股票当日日线（仅取对账需要的字段）。
type DailyBar struct {
	Code      string // 归一化为 sh600519
	TradeDate string // 2026-12-09
	Close     float64
	PrevClose float64
	PctChg    float64
}

// Client 是 Tushare HTTP 客户端；token 为空时 Enabled() 为 false。
type Client struct {
	token string
	base  string
	http  *http.Client
}

// Option 覆盖默认配置，测试用。
type Option func(*Client)

// WithBase 覆盖接口地址。
func WithBase(base string) Option { return func(c *Client) { c.base = strings.TrimRight(base, "/") } }

// WithHTTPClient 注入 HTTP 客户端。
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// New 构造客户端。token 传入空串即视为未启用。
func New(token string, opts ...Option) *Client {
	c := &Client{
		token: strings.TrimSpace(token),
		base:  defaultBase,
		http:  &http.Client{Timeout: 10 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Enabled 报告是否配置了 token。
func (c *Client) Enabled() bool { return c != nil && c.token != "" }

// Daily 拉取指定交易日全市场日线，按归一化代码索引。
// tradeDate 形如 2026-12-09；Tushare 当日数据通常在收盘后一小时内可用，取不到时返回空表。
func (c *Client) Daily(ctx context.Context, tradeDate string) (map[string]DailyBar, error) {
	if !c.Enabled() {
		return nil, fmt.Errorf("tushare: 未配置 token")
	}
	date := strings.ReplaceAll(tradeDate, "-", "")
	if len(date) != 8 {
		return nil, fmt.Errorf("tushare: 交易日不合法 %q", tradeDate)
	}

	body, err := c.call(ctx, "daily", map[string]string{"trade_date": date},
		"ts_code,trade_date,close,pre_close,pct_chg")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data *struct {
			Fields []string        `json:"fields"`
			Items  [][]interface{} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("tushare: 解析失败: %w", err)
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("tushare: 返回错误 code=%d msg=%s", resp.Code, resp.Msg)
	}
	if resp.Data == nil || len(resp.Data.Items) == 0 {
		return map[string]DailyBar{}, nil
	}

	idx := map[string]int{}
	for i, f := range resp.Data.Fields {
		idx[f] = i
	}
	get := func(item []interface{}, field string) interface{} {
		i, ok := idx[field]
		if !ok || i >= len(item) {
			return nil
		}
		return item[i]
	}

	out := make(map[string]DailyBar, len(resp.Data.Items))
	for _, item := range resp.Data.Items {
		ts := text(get(item, "ts_code"))
		code := marketCode(ts)
		if code == "" {
			continue
		}
		out[code] = DailyBar{
			Code:      code,
			TradeDate: text(get(item, "trade_date")),
			Close:     number(get(item, "close")),
			PrevClose: number(get(item, "pre_close")),
			PctChg:    number(get(item, "pct_chg")),
		}
	}
	return out, nil
}

func (c *Client) call(ctx context.Context, apiName string, params map[string]string, fields string) ([]byte, error) {
	payload := map[string]any{
		"api_name": apiName,
		"token":    c.token,
		"params":   params,
		"fields":   fields,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("tushare: 构造请求失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("tushare: 构造请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tushare: 请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tushare: HTTP %d", resp.StatusCode)
	}
	body, err := netguard.ReadBody(resp.Body, 8<<20)
	if err != nil {
		return nil, fmt.Errorf("tushare: 读取响应失败: %w", err)
	}
	return body, nil
}

// Mismatch 是一条收盘价对账差异。
type Mismatch struct {
	Code   string
	Field  string
	Ours   float64
	Theirs float64
	Diff   float64 // 相对偏差，0.01 表示 1%
}

// Compare 比较本地快照与 Tushare 日线。仅当两边收盘价都有效且相对偏差超过
// tolerance（如 0.005 表示 0.5%）时记为差异。
func Compare(ours []MarketRow, theirs map[string]DailyBar, tolerance float64) []Mismatch {
	return CompareField(ours, theirs, tolerance, "close")
}

// CompareField 同 Compare，但可指定差异字段名，便于区分不同校验源
// （如 close_tushare / close_tencent）。
func CompareField(ours []MarketRow, theirs map[string]DailyBar, tolerance float64, field string) []Mismatch {
	if tolerance <= 0 {
		tolerance = 0.005
	}
	if field == "" {
		field = "close"
	}
	var out []Mismatch
	for _, row := range ours {
		bar, ok := theirs[row.Code]
		if !ok || bar.Close <= 0 || row.Close <= 0 {
			continue
		}
		diff := math.Abs(row.Close/bar.Close - 1)
		if diff > tolerance {
			out = append(out, Mismatch{
				Code:   row.Code,
				Field:  field,
				Ours:   row.Close,
				Theirs: bar.Close,
				Diff:   diff,
			})
		}
	}
	return out
}

// MarketRow 是本系统写入快照的最小集合，避免 verify 反向依赖 store。
type MarketRow struct {
	Code  string
	Close float64
}

// marketCode 把 600519.SH 转成 sh600519；无法识别时返回空串。
func marketCode(ts string) string {
	ts = strings.TrimSpace(strings.ToUpper(ts))
	parts := strings.Split(ts, ".")
	if len(parts) != 2 || len(parts[0]) != 6 {
		return ""
	}
	switch parts[1] {
	case "SH":
		return "sh" + parts[0]
	case "SZ":
		return "sz" + parts[0]
	case "BJ":
		return "bj" + parts[0]
	default:
		return ""
	}
}

func text(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func number(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case json.Number:
		f, _ := x.Float64()
		return f
	default:
		return 0
	}
}
