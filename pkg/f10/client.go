// Package f10 用纯 Go 实现东方财富 F10 数据的取数：财务主要指标、十大（流通）股东、
// 股东户数、公司概况、主营构成、板块成分与交易日历。
//
// 设计取向：只依赖东财公开 JSON 接口，不引入 Python。调用方需自行做频率控制，
// 本包只保证单次请求的超时、响应体上限与解析正确性。
package f10

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/netguard"
)

const (
	datacenterBase = "https://datacenter-web.eastmoney.com"
	push2Base      = "https://push2.eastmoney.com"
	push2HistBase  = "https://push2his.eastmoney.com"

	// 东财前端固定使用的公开 ut 令牌，不是用户凭证。
	eastmoneyUT = "fa5fd1943c7b386f172d6893dbfba10b"
	refererURL  = "https://data.eastmoney.com/"
	userAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AIguLing-F10/4.22"
)

// Client 是 F10 取数客户端，零值不可用，请用 New 构造。
type Client struct {
	http       *http.Client
	datacenter string
	push2      []string
	push2hist  string

	mu       sync.Mutex
	push2OK  string // 最近一次成功的行情分片，优先复用
	push2Set bool   // 是否已由 Option 显式配置分片
}

// Option 用于覆盖默认配置，主要给测试注入 httptest 地址。
type Option func(*Client)

// WithHTTPClient 注入自定义 HTTP 客户端。
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithDatacenterBase 覆盖行情资料接口地址。
func WithDatacenterBase(base string) Option {
	return func(c *Client) { c.datacenter = strings.TrimRight(base, "/") }
}

// WithPush2Base 覆盖板块接口地址；首次调用会清空内置分片，重复调用则追加多个分片做故障切换。
func WithPush2Base(base string) Option {
	return func(c *Client) {
		if !c.push2Set {
			c.push2 = nil
			c.push2Set = true
		}
		c.push2 = append(c.push2, strings.TrimRight(base, "/"))
	}
}

// WithPush2Hosts 一次性配置多个行情分片，按顺序尝试。
func WithPush2Hosts(hosts ...string) Option {
	return func(c *Client) {
		c.push2 = nil
		c.push2Set = true
		for _, h := range hosts {
			c.push2 = append(c.push2, strings.TrimRight(h, "/"))
		}
	}
}

// WithPush2HistBase 覆盖K线接口地址。
func WithPush2HistBase(base string) Option {
	return func(c *Client) { c.push2hist = strings.TrimRight(base, "/") }
}

// New 构造默认客户端，单次请求 8 秒超时。
func New(opts ...Option) *Client {
	c := &Client{
		http:       &http.Client{Timeout: 8 * time.Second},
		datacenter: datacenterBase,
		push2: []string{
			"https://push2.eastmoney.com",
			"https://push2delay.eastmoney.com",
			"https://push2his.eastmoney.com",
		},
		push2hist: push2HistBase,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Financial 返回最近若干期财务主要指标，按报告期倒序。limit<=0 时取 4 期。
func (c *Client) Financial(ctx context.Context, code string, limit int) ([]FinancialReport, error) {
	sec, err := secucode(code)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 4
	}
	rows, err := c.datacenterRows(ctx, "RPT_F10_FINANCE_MAINFINADATA", `(SECUCODE="`+sec+`")`, "REPORT_DATE", "-1", limit)
	if err != nil {
		return nil, err
	}
	out := make([]FinancialReport, 0, len(rows))
	for _, r := range rows {
		out = append(out, FinancialReport{
			ReportDate:   dateOnly(text(r, "REPORT_DATE")),
			ReportName:   text(r, "REPORT_DATE_NAME"),
			EPS:          num(r, "EPSJB"),
			BPS:          num(r, "BPS"),
			Revenue:      num(r, "TOTALOPERATEREVE"),
			RevenueYoY:   num(r, "TOTALOPERATEREVETZ"),
			NetProfit:    num(r, "PARENTNETPROFIT"),
			NetProfitYoY: num(r, "PARENTNETPROFITTZ"),
			DeductProfit: num(r, "KCFJCXSYJLR"),
			ROE:          num(r, "ROEJQ"),
			GrossMargin:  num(r, "XSMLL"),
			NetMargin:    num(r, "XSJLL"),
			DebtRatio:    num(r, "ZCFZL"),
			CashPerShare: num(r, "MGJYXJJE"),
			TotalAssets:  num(r, "TOTAL_ASSETS_PK"),
			TotalEquity:  num(r, "TOTAL_EQUITY_PK"),
			TotalShare:   num(r, "TOTAL_SHARE"),
		})
	}
	return out, nil
}

// TopHolders 返回十大股东（最近一期，按名次升序）。
func (c *Client) TopHolders(ctx context.Context, code string) ([]Holder, error) {
	return c.holders(ctx, "RPT_F10_EH_HOLDERS", code, "HOLD_NUM_RATIO")
}

// FreeHolders 返回十大流通股东（最近一期，按名次升序）。
func (c *Client) FreeHolders(ctx context.Context, code string) ([]Holder, error) {
	return c.holders(ctx, "RPT_F10_EH_FREEHOLDERS", code, "FREE_HOLDNUM_RATIO")
}

func (c *Client) holders(ctx context.Context, report, code, ratioKey string) ([]Holder, error) {
	sec, err := secucode(code)
	if err != nil {
		return nil, err
	}
	rows, err := c.datacenterRows(ctx, report, `(SECUCODE="`+sec+`")`, "END_DATE,HOLDER_RANK", "-1,1", 20)
	if err != nil {
		return nil, err
	}
	out := make([]Holder, 0, len(rows))
	latest := ""
	for _, r := range rows {
		d := dateOnly(text(r, "END_DATE"))
		if latest == "" {
			latest = d
		}
		// 接口按 END_DATE 倒序返回多个报告期，只保留最新一期，避免拼出两期混排的十大股东。
		if d != latest {
			break
		}
		out = append(out, Holder{
			EndDate:   d,
			Rank:      int(num(r, "HOLDER_RANK")),
			Name:      text(r, "HOLDER_NAME"),
			HoldNum:   num(r, "HOLD_NUM"),
			HoldRatio: num(r, ratioKey),
			Change:    text(r, "HOLD_NUM_CHANGE"),
			Type:      text(r, "HOLDER_TYPE"),
			MarketCap: num(r, "HOLDER_MARKET_CAP"),
		})
	}
	return out, nil
}

// HolderCount 返回最新一期股东户数。
func (c *Client) HolderCount(ctx context.Context, code string) (HolderCount, error) {
	sec, err := secucode(code)
	if err != nil {
		return HolderCount{}, err
	}
	rows, err := c.datacenterRows(ctx, "RPT_HOLDERNUMLATEST", `(SECUCODE="`+sec+`")`, "", "", 1)
	if err != nil {
		return HolderCount{}, err
	}
	if len(rows) == 0 {
		return HolderCount{}, fmt.Errorf("f10: %s 无股东户数数据", code)
	}
	r := rows[0]
	return HolderCount{
		EndDate:      dateOnly(text(r, "END_DATE")),
		HolderNum:    int64(num(r, "HOLDER_NUM")),
		PrevNum:      int64(num(r, "PRE_HOLDER_NUM")),
		Change:       int64(num(r, "HOLDER_NUM_CHANGE")),
		ChangeRatio:  num(r, "HOLDER_NUM_RATIO"),
		AvgMarketCap: num(r, "AVG_MARKET_CAP"),
		AvgHoldNum:   num(r, "AVG_HOLD_NUM"),
		ClosePrice:   num(r, "CLOSE_PRICE"),
	}, nil
}

// OrgInfo 返回公司概况。
func (c *Client) OrgInfo(ctx context.Context, code string) (OrgInfo, error) {
	sec, err := secucode(code)
	if err != nil {
		return OrgInfo{}, err
	}
	rows, err := c.datacenterRows(ctx, "RPT_F10_BASIC_ORGINFO", `(SECUCODE="`+sec+`")`, "", "", 1)
	if err != nil {
		return OrgInfo{}, err
	}
	if len(rows) == 0 {
		return OrgInfo{}, fmt.Errorf("f10: %s 无公司概况数据", code)
	}
	r := rows[0]
	return OrgInfo{
		Name:         text(r, "ORG_NAME"),
		NameEn:       text(r, "ORG_NAME_EN"),
		FormerName:   text(r, "FORMERNAME"),
		Industry:     text(r, "EM2016"),
		CSRCIndustry: text(r, "INDUSTRYCSRC1"),
		Chairman:     text(r, "CHAIRMAN"),
		LegalPerson:  text(r, "LEGAL_PERSON"),
		Secretary:    text(r, "SECRETARY"),
		Tel:          text(r, "ORG_TEL"),
		Email:        text(r, "ORG_EMAIL"),
		Website:      text(r, "ORG_WEB"),
		Address:      text(r, "ADDRESS"),
		RegAddress:   text(r, "REG_ADDRESS"),
	}, nil
}

// MainOp 返回最近一期主营构成。
func (c *Client) MainOp(ctx context.Context, code string) ([]MainOp, error) {
	sec, err := secucode(code)
	if err != nil {
		return nil, err
	}
	rows, err := c.datacenterRows(ctx, "RPT_F10_FN_MAINOP", `(SECUCODE="`+sec+`")`, "REPORT_DATE,RANK", "-1,1", 50)
	if err != nil {
		return nil, err
	}
	out := make([]MainOp, 0, len(rows))
	latest := ""
	for _, r := range rows {
		d := dateOnly(text(r, "REPORT_DATE"))
		if latest == "" {
			latest = d
		}
		// 主营构成按报告期返回多期数据，只保留最新一期。
		if d != latest {
			break
		}
		out = append(out, MainOp{
			ReportDate:  d,
			ItemType:    text(r, "MAINOP_TYPE"),
			ItemName:    text(r, "ITEM_NAME"),
			Income:      num(r, "MAIN_BUSINESS_INCOME"),
			IncomeRatio: num(r, "MBI_RATIO"),
			GrossRatio:  num(r, "GROSS_RPOFIT_RATIO"),
		})
	}
	return out, nil
}

// BoardMembers 拉取板块成分股的一页。board 形如 BK0475。
// 该接口在部分网络下不可达，调用方需把错误当作「能力暂不可用」处理。
func (c *Client) BoardMembers(ctx context.Context, board string, page, size int) (BoardPage, error) {
	board = strings.TrimSpace(strings.ToUpper(board))
	if !strings.HasPrefix(board, "BK") {
		return BoardPage{}, fmt.Errorf("f10: 板块代码需形如 BK0475，收到 %q", board)
	}
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 100
	}
	q := url.Values{}
	q.Set("pn", strconv.Itoa(page))
	q.Set("pz", strconv.Itoa(size))
	q.Set("po", "1")
	q.Set("np", "1")
	q.Set("fltt", "2")
	q.Set("invt", "2")
	q.Set("fid", "f3")
	q.Set("fs", "b:"+board)
	q.Set("fields", "f12,f14,f2,f3,f20,f9,f23")
	q.Set("ut", eastmoneyUT)

	body, err := c.fetchBoard(ctx, q)
	if err != nil {
		return BoardPage{}, err
	}
	return parseBoard(body, board)
}

// fetchBoard 在多个行情分片之间顺序切换：先用上次成功的分片，失败再换下一个。
// 东财分片存在按地域/运营商选择性不可达的情况，多分片能把「整块能力不可用」压到单次超时。
func (c *Client) fetchBoard(ctx context.Context, q url.Values) ([]byte, error) {
	hosts := c.boardHosts()
	var lastErr error
	for _, host := range hosts {
		body, err := c.get(ctx, host+"/api/qt/clist/get?"+q.Encode())
		if err != nil {
			lastErr = err
			continue
		}
		c.markBoardHost(host)
		return body, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("无可用行情分片")
	}
	return nil, fmt.Errorf("f10: 板块成分全部分片失败: %w", lastErr)
}

func (c *Client) boardHosts() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.push2)+1)
	if c.push2OK != "" {
		out = append(out, c.push2OK)
	}
	for _, h := range c.push2 {
		if h != c.push2OK {
			out = append(out, h)
		}
	}
	return out
}

func (c *Client) markBoardHost(host string) {
	c.mu.Lock()
	c.push2OK = host
	c.mu.Unlock()
}

func parseBoard(body []byte, board string) (BoardPage, error) {
	var resp struct {
		Data *struct {
			Total int `json:"total"`
			Diff  []struct {
				Code  string          `json:"f12"`
				Name  string          `json:"f14"`
				Price json.RawMessage `json:"f2"`
				Pct   json.RawMessage `json:"f3"`
				Cap   json.RawMessage `json:"f20"`
				PE    json.RawMessage `json:"f9"`
				PB    json.RawMessage `json:"f23"`
			} `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return BoardPage{}, fmt.Errorf("f10: 板块成分解析失败: %w", err)
	}
	if resp.Data == nil {
		return BoardPage{}, fmt.Errorf("f10: 板块 %s 无成分数据", board)
	}
	out := BoardPage{Board: board, Total: resp.Data.Total, Members: make([]BoardMember, 0, len(resp.Data.Diff))}
	for _, d := range resp.Data.Diff {
		out.Members = append(out.Members, BoardMember{
			Code:      marketCode(d.Code),
			Name:      d.Name,
			Price:     rawNum(d.Price),
			ChangePct: rawNum(d.Pct),
			TotalCap:  rawNum(d.Cap),
			PE:        rawNum(d.PE),
			PB:        rawNum(d.PB),
		})
	}
	return out, nil
}

// TradeDates 返回 [from, to] 区间内的 A 股交易日（YYYY-MM-DD）。
// 以上证指数日线是否存在作为交易日判据，天然规避节假日。
func (c *Client) TradeDates(ctx context.Context, from, to string) ([]string, error) {
	beg, err := compactDate(from)
	if err != nil {
		return nil, err
	}
	ends, err := compactDate(to)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("secid", "1.000001")
	q.Set("klt", "101")
	q.Set("fqt", "0")
	q.Set("beg", beg)
	q.Set("end", ends)
	q.Set("fields1", "f1,f2,f3")
	q.Set("fields2", "f51,f53")
	q.Set("ut", eastmoneyUT)

	body, err := c.get(ctx, c.push2hist+"/api/qt/stock/kline/get?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data *struct {
			Klines []string `json:"klines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("f10: 交易日历解析失败: %w", err)
	}
	if resp.Data == nil {
		return nil, fmt.Errorf("f10: 交易日历区间 %s~%s 无数据", from, to)
	}
	out := make([]string, 0, len(resp.Data.Klines))
	for _, k := range resp.Data.Klines {
		if i := strings.IndexByte(k, ','); i > 0 {
			out = append(out, k[:i])
		}
	}
	return out, nil
}

// datacenterRows 调用东财数据中心通用接口，返回每条记录的原始字段。
func (c *Client) datacenterRows(ctx context.Context, report, filter, sortColumns, sortTypes string, pageSize int) ([]map[string]json.RawMessage, error) {
	if pageSize <= 0 || pageSize > 500 {
		pageSize = 20
	}
	q := url.Values{}
	q.Set("reportName", report)
	q.Set("columns", "ALL")
	q.Set("filter", filter)
	q.Set("pageNumber", "1")
	q.Set("pageSize", strconv.Itoa(pageSize))
	q.Set("source", "WEB")
	q.Set("client", "WEB")
	if sortColumns != "" {
		q.Set("sortColumns", sortColumns)
		q.Set("sortTypes", sortTypes)
	}

	body, err := c.get(ctx, c.datacenter+"/api/data/v1/get?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var resp struct {
		Code    int    `json:"code"`
		Success bool   `json:"success"`
		Message string `json:"message"`
		Result  *struct {
			Data []map[string]json.RawMessage `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("f10: %s 解析失败: %w", report, err)
	}
	if resp.Code != 0 || !resp.Success {
		return nil, fmt.Errorf("f10: %s 返回失败 code=%d msg=%s", report, resp.Code, resp.Message)
	}
	if resp.Result == nil || len(resp.Result.Data) == 0 {
		return nil, fmt.Errorf("f10: %s 无数据（filter=%s）", report, filter)
	}
	return resp.Result.Data, nil
}

func (c *Client) get(ctx context.Context, raw string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, fmt.Errorf("f10: 构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", refererURL)
	req.Header.Set("Accept", "*/*")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("f10: 请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("f10: HTTP %d", resp.StatusCode)
	}
	body, err := netguard.ReadBody(resp.Body, 4<<20)
	if err != nil {
		return nil, fmt.Errorf("f10: 读取响应失败: %w", err)
	}
	return body, nil
}

// secucode 把 sh600519 / 600519 / 600519.SH 统一成 600519.SH。
func secucode(code string) (string, error) {
	raw := strings.ToLower(strings.TrimSpace(code))
	raw = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(raw, "sh"), "sz"), "bj")
	raw = strings.ReplaceAll(raw, ".", "")
	if len(raw) < 6 {
		return "", fmt.Errorf("f10: 证券代码不合法 %q", code)
	}
	num := raw[:6]
	suffix := "SH"
	switch {
	case strings.HasPrefix(num, "6"), strings.HasPrefix(num, "9"):
		suffix = "SH"
	case strings.HasPrefix(num, "0"), strings.HasPrefix(num, "3"):
		suffix = "SZ"
	case strings.HasPrefix(num, "4"), strings.HasPrefix(num, "8"):
		suffix = "BJ"
	default:
		return "", fmt.Errorf("f10: 无法判断市场 %q", code)
	}
	return num + "." + suffix, nil
}

// marketCode 把东财返回的纯数字代码补回 sh/sz/bj 前缀，与行情层保持一致。
func marketCode(code string) string {
	switch {
	case strings.HasPrefix(code, "6"), strings.HasPrefix(code, "9"):
		return "sh" + code
	case strings.HasPrefix(code, "0"), strings.HasPrefix(code, "3"):
		return "sz" + code
	default:
		return "bj" + code
	}
}

func num(m map[string]json.RawMessage, key string) float64 {
	return rawNum(m[key])
}

func rawNum(raw json.RawMessage) float64 {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if s == "" || s == "null" || s == "-" {
		return 0
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return v
	}
	// 东财偶发用「—」「不适用」占位，统一按 0 处理。
	return 0
}

func text(m map[string]json.RawMessage, key string) string {
	s := strings.TrimSpace(string(m[key]))
	s = strings.Trim(s, `"`)
	if s == "null" {
		return ""
	}
	return s
}

func dateOnly(s string) string {
	if i := strings.IndexByte(s, ' '); i > 0 {
		return s[:i]
	}
	return s
}

func compactDate(s string) (string, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), "-", "")
	if len(s) != 8 {
		return "", fmt.Errorf("f10: 日期需形如 2026-01-01，收到 %q", s)
	}
	if _, err := strconv.Atoi(s); err != nil {
		return "", fmt.Errorf("f10: 日期不合法 %q", s)
	}
	return s, nil
}
