package marketboard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aiguling/pkg/netguard"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// Source 是 marketboard 依赖的行情源抽象，便于单元测试替换。
type Source interface {
	List(ctx context.Context, fs, fid string, po, page, size int) (Page, error)
	Indexes(ctx context.Context) ([]IndexQuote, error)
	Sectors(ctx context.Context, kind string) ([]Sector, error)
}

// Page 是一页全市场列表结果。
type Page struct {
	Total int
	Rows  []Stock
}

const (
	eastmoneyBase = "https://push2.eastmoney.com"
	eastmoneyUT   = "fa5fd1943c7b386f172d6893dbfba10b"
	sinaListBase  = "https://vip.stock.finance.sina.com.cn"
	sinaQuoteBase = "https://hq.sinajs.cn"
	sinaTotal     = 5600
	// sinaFlowURL 是新浪个股四档资金流接口；东财 push2 被网络阻断时用于汇总全市场。
	sinaFlowURL       = "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/MoneyFlow.ssi_ssfx_flzjtj?daima="
	sinaFlowBatchSize = 100
	sinaFlowWorkers   = 6
	universeFS        = "m:0+t:6,m:0+t:80,m:1+t:2,m:1+t:23,m:0+t:81+s:2048"
	// 基金（ETF/LOF）与可转债独立列表，用于把品种纳入榜单与资金流。
	fundFS       = "b:MK0021,b:MK0022,b:MK0023,b:MK0024"
	bondFS       = "b:MK0354"
	stockFields  = "f2,f3,f4,f5,f6,f7,f8,f9,f10,f12,f13,f14,f15,f16,f17,f18,f20,f21,f22,f23,f24,f25,f26,f62,f66,f69,f72,f75,f78,f81,f84,f87,f100,f102,f103,f184"
	sectorFields = "f2,f3,f4,f6,f12,f14,f62,f104,f105,f128,f136,f140,f207,f208"
	indexFields  = "f2,f3,f4,f6,f12,f13,f14"
)

// Client 是东方财富公开行情列表的只读客户端。
type Client struct {
	base       string
	sinaList   string
	sinaQuote  string
	sinaFlow   string
	http       *http.Client
	lastSource atomic.Value
	// 东财全市场失败后短时熔断，避免半页东财、半页新浪混出不可用快照。
	sinaUntil atomic.Int64
	// 基金/可转债补充池，短时缓存避免榜单每次重拉。
	extraMu   sync.Mutex
	extraRows []Stock
	extraAt   time.Time
}

func NewClient() *Client {
	return NewClientWithBase(eastmoneyBase)
}

func NewClientWithBase(base string) *Client {
	c := &Client{
		base:      strings.TrimRight(base, "/"),
		sinaList:  sinaListBase,
		sinaQuote: sinaQuoteBase,
		sinaFlow:  sinaFlowURL,
		http:      &http.Client{Timeout: 8 * time.Second},
	}
	c.lastSource.Store("eastmoney-market")
	return c
}

// ExtraUniverse 拉取 ETF/LOF 与可转债列表，best-effort：失败返回已拿到的部分。
// 数据进入快照与榜单后，资金流按代码自动可用（flowSecid 支持 sh51/sz159/sh11x/sz12x）。
func (c *Client) ExtraUniverse(ctx context.Context) ([]Stock, error) {
	c.extraMu.Lock()
	defer c.extraMu.Unlock()
	if len(c.extraRows) > 0 && time.Since(c.extraAt) < 2*time.Minute {
		return c.extraRows, nil
	}
	var out []Stock
	var firstErr error
	for _, fs := range []string{fundFS, bondFS} {
		rows, err := c.listAllPages(ctx, fs, 12)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		out = append(out, rows...)
	}
	if len(out) == 0 {
		return nil, firstErr
	}
	c.extraRows, c.extraAt = out, time.Now()
	return out, nil
}

// listAllPages 顺序翻页拉取一个 fs 分组，最多 maxPages 页，单页失败即停。
func (c *Client) listAllPages(ctx context.Context, fs string, maxPages int) ([]Stock, error) {
	first, err := c.List(ctx, fs, "f12", 0, 1, 100)
	if err != nil {
		return nil, err
	}
	rows := PrepareStocks(first.Rows)
	pages := (first.Total + 99) / 100
	if pages > maxPages {
		pages = maxPages
	}
	for page := 2; page <= pages; page++ {
		p, err := c.List(ctx, fs, "f12", 0, page, 100)
		if err != nil {
			break
		}
		rows = append(rows, PrepareStocks(p.Rows)...)
	}
	return rows, nil
}

// SourceName 返回最近一次成功请求的数据源，供页面显示。
func (c *Client) SourceName() string {
	if v, ok := c.lastSource.Load().(string); ok && v != "" {
		return v
	}
	return "eastmoney-market"
}

// List 拉取一页全市场或板块列表；东方财富不可用时自动回退新浪全市场。
func (c *Client) List(ctx context.Context, fs, fid string, po, page, size int) (Page, error) {
	if fs == universeFS && time.Now().Unix() < c.sinaUntil.Load() {
		p, err := c.listSina(ctx, fid, po, page, size)
		if err == nil {
			c.lastSource.Store("sina-market")
			return p, nil
		}
		return Page{}, err
	}
	p, err := c.listEastmoney(ctx, fs, fid, po, page, size)
	if err == nil {
		c.lastSource.Store("eastmoney-market")
		return p, nil
	}
	if fs == universeFS {
		c.sinaUntil.Store(time.Now().Add(90 * time.Second).Unix())
		if p2, err2 := c.listSina(ctx, fid, po, page, size); err2 == nil {
			c.lastSource.Store("sina-market")
			return p2, nil
		} else {
			return Page{}, fmt.Errorf("eastmoney: %v; sina: %w", err, err2)
		}
	}
	return Page{}, err
}

func (c *Client) listEastmoney(ctx context.Context, fs, fid string, po, page, size int) (Page, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 100
	}
	if size > 100 {
		size = 100
	}
	raw := fmt.Sprintf("%s/api/qt/clist/get?pn=%d&pz=%d&po=%d&np=1&fltt=2&invt=2&fid=%s&fs=%s&fields=%s&ut=%s",
		c.base, page, size, po, url.QueryEscape(fid), fs, stockFields, eastmoneyUT)
	body, status, _, err := c.get(ctx, raw)
	if err != nil {
		return Page{}, err
	}
	if status != http.StatusOK {
		return Page{}, fmt.Errorf("eastmoney list http %d", status)
	}
	rows, total, err := decodeList(body)
	if err != nil {
		return Page{}, err
	}
	out := make([]Stock, 0, len(rows))
	for _, item := range rows {
		st := stockFromMap(item, time.Now())
		if st.Code == "" || st.Name == "" {
			continue
		}
		out = append(out, st)
	}
	return Page{Total: total, Rows: out}, nil
}

// Indexes 拉取 6 个宽基指数；东方财富不可用时自动回退新浪指数。
func (c *Client) Indexes(ctx context.Context) ([]IndexQuote, error) {
	out, err := c.indexesEastmoney(ctx)
	if err == nil {
		c.lastSource.Store("eastmoney-market")
		return out, nil
	}
	if out2, err2 := c.indexesSina(ctx); err2 == nil {
		c.lastSource.Store("sina-market")
		return out2, nil
	} else {
		return nil, fmt.Errorf("eastmoney: %v; sina: %w", err, err2)
	}
}

func (c *Client) indexesEastmoney(ctx context.Context) ([]IndexQuote, error) {
	secids := "1.000001,0.399001,0.399006,1.000688,0.899050,1.000300"
	raw := fmt.Sprintf("%s/api/qt/ulist.np/get?fltt=2&invt=2&secids=%s&fields=%s&ut=%s",
		c.base, secids, indexFields, eastmoneyUT)
	body, status, _, err := c.get(ctx, raw)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("eastmoney indexes http %d", status)
	}
	var payload struct {
		Data struct {
			Diff json.RawMessage `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode indexes: %w", err)
	}
	rows, err := decodeDiff(payload.Data.Diff)
	if err != nil {
		return nil, err
	}
	out := make([]IndexQuote, 0, len(rows))
	for _, item := range rows {
		code6 := textValue(item["f12"])
		if code6 == "" {
			continue
		}
		code := indexCode(code6, int(numValue(item["f13"])))
		out = append(out, IndexQuote{
			Code: code, Name: textValue(item["f14"]),
			Price: numValue(item["f2"]), Pct: numValue(item["f3"]),
			Change: numValue(item["f4"]), Amount: numValue(item["f6"]),
		})
	}
	return out, nil
}

// Sectors 拉取行业或概念板块；东方财富不可用时回退新浪板块列表。
func (c *Client) Sectors(ctx context.Context, kind string) ([]Sector, error) {
	out, err := c.sectorsEastmoney(ctx, kind)
	if err == nil {
		c.lastSource.Store("eastmoney-market")
		return out, nil
	}
	if out2, err2 := c.sectorsSina(ctx, kind); err2 == nil {
		c.lastSource.Store("sina-market")
		return out2, nil
	} else {
		return nil, fmt.Errorf("eastmoney: %v; sina: %w", err, err2)
	}
}

func (c *Client) sectorsEastmoney(ctx context.Context, kind string) ([]Sector, error) {
	fs := "m:90+t:2"
	if kind == "concept" {
		fs = "m:90+t:3"
	}
	seen := map[string]bool{}
	out := make([]Sector, 0, 200)
	for _, po := range []int{1, 0} {
		raw := fmt.Sprintf("%s/api/qt/clist/get?pn=1&pz=100&po=%d&np=1&fltt=2&invt=2&fid=f3&fs=%s&fields=%s&ut=%s",
			c.base, po, fs, sectorFields, eastmoneyUT)
		body, status, _, err := c.get(ctx, raw)
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("eastmoney sectors http %d", status)
		}
		rows, _, err := decodeListRaw(body)
		if err != nil {
			return nil, err
		}
		for _, item := range rows {
			code := textValue(item["f12"])
			if code == "" || seen[code] {
				continue
			}
			seen[code] = true
			out = append(out, Sector{
				Kind: kind, Code: code, Name: textValue(item["f14"]),
				Pct: numValue(item["f3"]), Amount: numValue(item["f6"]),
				MainInflow: numValue(item["f62"]),
				Up:         int(numValue(item["f104"])), Down: int(numValue(item["f105"])),
				Leader: textValue(item["f128"]), LeaderCode: textValue(item["f140"]),
				LeaderPct:    numValue(item["f136"]),
				SecondLeader: textValue(item["f207"]), SecondCode: textValue(item["f208"]),
			})
		}
	}
	return out, nil
}

const bseFS = "m:0+t:81+s:2048"

func (c *Client) bseEastmoney(ctx context.Context) ([]Stock, error) {
	first, err := c.listEastmoney(ctx, bseFS, "f12", 0, 1, 100)
	if err != nil {
		return nil, err
	}
	if first.Total <= 0 {
		return nil, fmt.Errorf("eastmoney bse total empty")
	}
	out := append([]Stock(nil), first.Rows...)
	pages := (first.Total + 99) / 100
	for page := 2; page <= pages; page++ {
		p, err := c.listEastmoney(ctx, bseFS, "f12", 0, page, 100)
		if err != nil {
			return nil, err
		}
		out = append(out, p.Rows...)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("eastmoney bse empty")
	}
	return out, nil
}

// FullSinaUniverse 一次性拉取新浪沪深 56 页并补北交所，用于东财分页混源时重建干净快照。
func (c *Client) FullSinaUniverse(ctx context.Context) ([]Stock, error) {
	const pages = 57
	type result struct {
		page int
		rows []Stock
		err  error
	}
	jobs := make(chan int)
	results := make(chan result, pages)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for page := range jobs {
				p, err := c.listSina(ctx, "f12", 0, page, 100)
				results <- result{page: page, rows: p.Rows, err: err}
			}
		}()
	}
	go func() {
		for page := 1; page <= pages; page++ {
			jobs <- page
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	byPage := make([][]Stock, pages+1)
	for r := range results {
		if r.err != nil {
			continue
		}
		byPage[r.page] = r.rows
	}
	// 并发抓取偶发限流会漏页，空页顺序补抓一轮。
	for page := 1; page <= 56; page++ {
		if len(byPage[page]) > 0 {
			continue
		}
		if p, err := c.listSina(ctx, "f12", 0, page, 100); err == nil {
			byPage[page] = p.Rows
		}
	}
	seen := map[string]bool{}
	out := make([]Stock, 0, 5600)
	for page := 1; page <= pages; page++ {
		for _, st := range byPage[page] {
			if st.Code == "" || seen[st.Code] {
				continue
			}
			seen[st.Code] = true
			out = append(out, st)
		}
	}
	if bse, err := c.BSE(ctx); err == nil {
		for _, st := range bse {
			if st.Code == "" || seen[st.Code] {
				continue
			}
			seen[st.Code] = true
			out = append(out, st)
		}
	}
	if len(out) < 5400 {
		return nil, fmt.Errorf("sina universe incomplete: %d", len(out))
	}
	c.lastSource.Store("sina-market")
	return out, nil
}

// BSE 拉取北交所节点；沪深全市场节点不含 920 开头的北交所股票。
// 优先使用东财仅北交所过滤，失败再走新浪 hs_bjs。
func (c *Client) BSE(ctx context.Context) ([]Stock, error) {
	if out, err := c.bseEastmoney(ctx); err == nil && len(out) > 0 {
		return out, nil
	}
	out := make([]Stock, 0, 400)
	for page := 1; page <= 6; page++ {
		raw := fmt.Sprintf("%s/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=%d&num=100&sort=symbol&asc=1&node=hs_bjs&symbol=&_s_r_a=page",
			c.sinaList, page)
		var rows []map[string]any
		var err error
		for try := 0; try < 3; try++ {
			var body []byte
			var status int
			body, status, _, err = c.get(ctx, raw)
			if err != nil {
				time.Sleep(250 * time.Millisecond)
				continue
			}
			if status != http.StatusOK {
				err = fmt.Errorf("sina bse http %d", status)
				time.Sleep(250 * time.Millisecond)
				continue
			}
			rows = nil
			if err = json.Unmarshal(body, &rows); err != nil {
				return nil, fmt.Errorf("decode sina bse: %w", err)
			}
			if len(rows) >= 100 || page > 4 {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			break
		}
		for _, item := range rows {
			st := stockFromSina(item, time.Now())
			if st.Code != "" && st.Name != "" {
				out = append(out, st)
			}
		}
		if len(rows) < 100 {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sina bse empty")
	}
	// BSE 不是独立数据源，仍由当前全市场源统一报告。
	return out, nil
}

// listSina 使用新浪全市场节点分页，作为东方财富 push2 不可用时的兜底。
func (c *Client) listSina(ctx context.Context, fid string, po, page, size int) (Page, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 100
	}
	sortKey, asc := "symbol", 1
	switch fid {
	case "f3":
		sortKey = "changepercent"
		if po == 1 {
			asc = 0
		}
	case "f6":
		sortKey, asc = "amount", 0
	case "f8":
		sortKey, asc = "turnoverratio", 0
	case "f10":
		sortKey, asc = "volume", 0
	case "f62":
		sortKey, asc = "amount", 0
	}
	raw := fmt.Sprintf("%s/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=%d&num=%d&sort=%s&asc=%d&node=hs_a&symbol=&_s_r_a=page",
		c.sinaList, page, size, sortKey, asc)
	var rows []map[string]any
	var err error
	for try := 0; try < 3; try++ {
		var body []byte
		var status int
		body, status, _, err = c.get(ctx, raw)
		if err != nil {
			if try < 2 {
				time.Sleep(250 * time.Millisecond)
				continue
			}
			return Page{}, err
		}
		if status != http.StatusOK {
			return Page{}, fmt.Errorf("sina list http %d", status)
		}
		rows = nil
		if err = json.Unmarshal(body, &rows); err != nil {
			return Page{}, fmt.Errorf("decode sina list: %w", err)
		}
		// 新浪限流时会对有效页返回 null/[] 或不足 100 条；沪深节点实际约 56 页。
		if len(rows) >= size || page > 56 {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	out := make([]Stock, 0, len(rows))
	for _, item := range rows {
		st := stockFromSina(item, time.Now())
		if st.Code == "" || st.Name == "" {
			continue
		}
		out = append(out, st)
	}
	return Page{Total: sinaTotal, Rows: out}, nil
}

func stockFromSina(item map[string]any, now time.Time) Stock {
	symbol := strings.ToLower(textValue(item["symbol"]))
	code6 := textValue(item["code"])
	if code6 == "" {
		code6 = strings.TrimLeft(symbol, "shzbj")
	}
	code6 = strings.TrimSpace(code6)
	market := "sh"
	if strings.HasPrefix(symbol, "sz") {
		market = "sz"
	} else if strings.HasPrefix(symbol, "bj") {
		market = "bj"
	}
	price := numValue(item["trade"])
	prev := numValue(item["settlement"])
	high := numValue(item["high"])
	low := numValue(item["low"])
	amplitude := 0.0
	if prev > 0 {
		amplitude = (high - low) / prev * 100
	}
	f13 := 0
	if market == "sh" {
		f13 = 1
	}
	return stockFromMap(map[string]any{
		"f2": price, "f3": numValue(item["changepercent"]), "f4": numValue(item["pricechange"]),
		"f5": numValue(item["volume"]) / 100, "f6": numValue(item["amount"]), "f7": amplitude,
		"f8": numValue(item["turnoverratio"]), "f9": numValue(item["per"]), "f10": 0,
		"f12": code6, "f13": f13, "f14": textValue(item["name"]),
		"f15": high, "f16": low, "f17": numValue(item["open"]), "f18": prev,
		"f20": numValue(item["mktcap"]) * 10000, "f21": numValue(item["nmc"]) * 10000,
		"f22": 0, "f23": numValue(item["pb"]), "f24": 0, "f25": 0, "f26": 0,
		// 新浪不提供分档资金流：这里不能塞 f62=0，否则会被当成“真实的 0 净流入”。
		"f100": "", "f102": "", "f103": "", "f184": 0,
	}, now)
}

func (c *Client) indexesSina(ctx context.Context) ([]IndexQuote, error) {
	type idx struct{ secid, code, name string }
	list := []idx{
		{"s_sh000001", "sh000001", "上证指数"},
		{"s_sz399001", "sz399001", "深证成指"},
		{"s_sz399006", "sz399006", "创业板指"},
		{"s_sh000688", "sh000688", "科创50"},
		{"s_bj899050", "bj899050", "北证50"},
		{"s_sh000300", "sh000300", "沪深300"},
	}
	ids := make([]string, 0, len(list))
	for _, it := range list {
		ids = append(ids, it.secid)
	}
	raw := fmt.Sprintf("%s/list=%s", c.sinaQuote, strings.Join(ids, ","))
	body, status, _, err := c.getSina(ctx, raw)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("sina indexes http %d", status)
	}
	out := make([]IndexQuote, 0, len(list))
	for _, it := range list {
		line := findSinaLine(body, it.secid)
		if line == "" {
			continue
		}
		p := strings.Split(line, ",")
		if len(p) < 4 {
			continue
		}
		q := IndexQuote{Code: it.code, Name: it.name,
			Price: atof(p[1]), Change: atof(p[2]), Pct: atof(p[3])}
		if len(p) > 5 {
			// 新浪沪/深/科创/沪深300 的成交额单位是万元；北证50 返回元。
			if strings.HasPrefix(it.code, "bj") {
				q.Amount = atof(p[5])
			} else {
				q.Amount = atof(p[5]) * 10000
			}
		}
		out = append(out, q)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sina indexes empty")
	}
	return out, nil
}

func (c *Client) getSina(ctx context.Context, raw string) ([]byte, int, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, 0, 0, err
	}
	req.Header.Set("Referer", "https://finance.sina.com.cn/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	start := time.Now()
	resp, err := c.http.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		return nil, 0, elapsed, err
	}
	defer resp.Body.Close()
	body, err := netguard.ReadBody(resp.Body, 4<<20)
	if err != nil {
		return nil, resp.StatusCode, elapsed, err
	}
	return body, resp.StatusCode, elapsed, nil
}

func findSinaLine(body []byte, secid string) string {
	text := string(body)
	key := `var hq_str_` + secid + `="`
	start := strings.Index(text, key)
	if start < 0 {
		return ""
	}
	start += len(key)
	end := strings.Index(text[start:], `"`)
	if end < 0 {
		return ""
	}
	return text[start : start+end]
}

func (c *Client) sectorsSina(ctx context.Context, kind string) ([]Sector, error) {
	raw := c.sinaList + "/q/view/newSinaHy.php"
	if kind == "concept" {
		raw = c.sinaList + "/q/view/newFLJK.php?param=class"
	}
	body, status, _, err := c.get(ctx, raw)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("sina sectors http %d", status)
	}
	if decoded, derr := simplifiedchinese.GBK.NewDecoder().Bytes(body); derr == nil {
		body = decoded
	}
	text := string(body)
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("sina sectors payload shape")
	}
	pairs := strings.Split(text[start+1:end], `","`)
	out := make([]Sector, 0, len(pairs))
	for _, pair := range pairs {
		pair = strings.Trim(pair, `"`)
		key, value, ok := strings.Cut(pair, `":"`)
		if !ok {
			continue
		}
		fields := strings.Split(value, ",")
		if len(fields) < 13 {
			continue
		}
		count := atoi(fields[2])
		if count <= 0 {
			continue
		}
		out = append(out, Sector{
			Kind: kind, Code: key, Name: fields[1], Count: count,
			Pct: atof(fields[5]), Amount: atof(fields[7]),
			Leader: fields[12], LeaderCode: fields[8], LeaderPct: atof(fields[11]),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sina sectors empty")
	}
	sortSectorsByPct(out)
	return out, nil
}

func sortSectorsByPct(items []Sector) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].Pct > items[j-1].Pct; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

func atof(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func atoi(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// SectorMembers 返回板块成分代码；东方财富用 b:BK 代码，新浪用 hangye/new/gn 节点。
func (c *Client) SectorMembers(ctx context.Context, code string) ([]string, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, fmt.Errorf("sector code empty")
	}
	if strings.HasPrefix(strings.ToUpper(code), "BK") {
		first, err := c.listEastmoney(ctx, "b:"+code, "f12", 1, 1, 100)
		if err != nil {
			return nil, err
		}
		out := make([]string, 0, first.Total)
		for _, st := range first.Rows {
			out = append(out, st.Code)
		}
		pages := (first.Total + 99) / 100
		for p := 2; p <= pages; p++ {
			page, err := c.listEastmoney(ctx, "b:"+code, "f12", 1, p, 100)
			if err != nil {
				return nil, err
			}
			for _, st := range page.Rows {
				out = append(out, st.Code)
			}
		}
		c.lastSource.Store("eastmoney-market")
		return out, nil
	}
	out := make([]string, 0, 200)
	for p := 1; p <= 10; p++ {
		raw := fmt.Sprintf("%s/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=%d&num=100&sort=symbol&asc=1&node=%s&symbol=&_s_r_a=page",
			c.sinaList, p, url.QueryEscape(code))
		body, status, _, err := c.get(ctx, raw)
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("sina sector members http %d", status)
		}
		var rows []map[string]any
		if err := json.Unmarshal(body, &rows); err != nil {
			return nil, fmt.Errorf("decode sina sector members: %w", err)
		}
		if len(rows) == 0 {
			break
		}
		for _, item := range rows {
			symbol := strings.ToLower(textValue(item["symbol"]))
			if symbol != "" {
				out = append(out, symbol)
			}
		}
		if len(rows) < 100 {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sina sector members empty")
	}
	c.lastSource.Store("sina-market")
	return out, nil
}

// Probe 验证全市场接口可用且 universe 足够大；主源不可用但备用源可用时标记 degraded。
func (c *Client) Probe(ctx context.Context) ProbeResult {
	res := ProbeResult{Health: "unknown", CheckedAt: time.Now().Format("2006-01-02 15:04:05")}
	start := time.Now()
	page, err := c.List(ctx, universeFS, "f3", 1, 1, 1)
	res.LatencyMS = int(time.Since(start).Milliseconds())
	res.ProbedURL = c.base + "/api/qt/clist/get?fs=" + universeFS
	if err != nil {
		res.Health = "error"
		res.Error = err.Error()
		return res
	}
	if page.Total < 4000 {
		res.Health = "degraded"
		res.Error = fmt.Sprintf("全市场数量异常：%d", page.Total)
		return res
	}
	res.OK = true
	res.Health = "ok"
	if c.SourceName() == "sina-market" {
		res.Health = "degraded"
		res.Error = "东方财富主源不可用，已切换新浪全市场备用源"
	}
	return res
}

func (c *Client) get(ctx context.Context, raw string) ([]byte, int, time.Duration, error) {
	var lastErr error
	var lastStatus int
	var lastElapsed time.Duration
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, 0, lastElapsed, ctx.Err()
			case <-time.After(time.Duration(attempt) * 180 * time.Millisecond):
			}
		}
		body, status, elapsed, err := c.getOnce(ctx, raw)
		lastStatus, lastElapsed = status, elapsed
		if err == nil && status == http.StatusOK {
			return body, status, elapsed, nil
		}
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, status, elapsed, ctx.Err()
			}
			continue
		}
		lastErr = fmt.Errorf("eastmoney http %d", status)
		if status != http.StatusTooManyRequests && status < 500 {
			return body, status, elapsed, lastErr
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("eastmoney empty response")
	}
	return nil, lastStatus, lastElapsed, lastErr
}

func (c *Client) getOnce(ctx context.Context, raw string) ([]byte, int, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, 0, 0, err
	}
	req.Header.Set("Referer", "https://quote.eastmoney.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json,text/plain,*/*")
	start := time.Now()
	resp, err := c.http.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		return nil, 0, elapsed, err
	}
	defer resp.Body.Close()
	body, err := netguard.ReadBody(resp.Body, 4<<20)
	if err != nil {
		return nil, resp.StatusCode, elapsed, err
	}
	return body, resp.StatusCode, elapsed, nil
}

func decodeList(body []byte) ([]map[string]any, int, error) {
	var payload struct {
		Data struct {
			Total int             `json:"total"`
			Diff  json.RawMessage `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, 0, fmt.Errorf("decode list: %w", err)
	}
	if payload.Data.Total <= 0 {
		return nil, 0, fmt.Errorf("eastmoney empty data")
	}
	rows, err := decodeDiff(payload.Data.Diff)
	if err != nil {
		return nil, 0, err
	}
	return rows, payload.Data.Total, nil
}

func decodeListRaw(body []byte) ([]map[string]any, int, error) {
	return decodeList(body)
}

func decodeDiff(raw json.RawMessage) ([]map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("empty diff")
	}
	var arr []map[string]any
	if err := json.Unmarshal(raw, &arr); err == nil {
		return arr, nil
	}
	var obj map[string]map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, fmt.Errorf("decode diff: %w", err)
	}
	// 老接口有时把 diff 包成 {"0": {...}}，按数字键排序保证稳定。
	keys := make([]int, 0, len(obj))
	for k := range obj {
		n, _ := strconv.Atoi(k)
		keys = append(keys, n)
	}
	sortInts(keys)
	out := make([]map[string]any, 0, len(keys))
	for _, k := range keys {
		if v, ok := obj[strconv.Itoa(k)]; ok {
			out = append(out, v)
		}
	}
	return out, nil
}

func stockFromMap(item map[string]any, now time.Time) Stock {
	code6 := textValue(item["f12"])
	name := textValue(item["f14"])
	price := numValue(item["f2"])
	market := marketOf(code6, int(numValue(item["f13"])))
	board := boardOf(code6, market)
	isST := isSTName(name)
	isNew := isNewName(name) || recentListing(int(numValue(item["f26"])), now)
	limitPct := limitPctOf(board, isST)
	s := Stock{
		Code: market + code6, Code6: code6, Name: name, Market: market, Board: board,
		Price: price, Pct: numValue(item["f3"]), Change: numValue(item["f4"]),
		Volume: int64(numValue(item["f5"])), Amount: numValue(item["f6"]),
		Amplitude: numValue(item["f7"]), Turnover: numValue(item["f8"]),
		PE: numValue(item["f9"]), PB: numValue(item["f23"]),
		VolumeRatio: numValue(item["f10"]), Speed: numValue(item["f22"]),
		High: numValue(item["f15"]), Low: numValue(item["f16"]),
		Open: numValue(item["f17"]), PrevClose: numValue(item["f18"]),
		TotalCap: numValue(item["f20"]), FloatCap: numValue(item["f21"]),
		Pct60: numValue(item["f24"]), YTD: numValue(item["f25"]),
		ListDate:   int(numValue(item["f26"])),
		MainInflow: numValue(item["f62"]), MainInflowRatio: numValue(item["f184"]),
		Industry: textValue(item["f100"]), Region: textValue(item["f102"]),
		Concepts: splitConcepts(textValue(item["f103"])),
		IsST:     isST, IsNew: isNew, IsHalt: price <= 0,
		LimitPct: limitPct,
	}
	if !s.IsNew && !s.IsHalt {
		s.LimitUp = s.Pct >= limitPct-0.05
		s.LimitDown = s.Pct <= -limitPct+0.05
		if s.PrevClose > 0 {
			highPct := (s.High - s.PrevClose) / s.PrevClose * 100
			s.Broken = highPct >= limitPct-0.05 && s.Pct < limitPct-0.3
		}
	}
	s.Flow = flowFromMap(item, s.Amount)
	prepareScores(&s)
	return s
}

// flowFieldKeys 是分档资金流字段，任一字段有值即认为该数据源支持资金流。
var flowFieldKeys = []string{"f62", "f66", "f72", "f78", "f84"}

func hasNumber(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		s := strings.TrimSpace(x)
		return s != "" && s != "-" && s != "--"
	default:
		return true
	}
}

// flowFromMap 解析东财 f62/f66/f72/f78/f84 与占比字段；数据源不支持时返回 nil。
func flowFromMap(item map[string]any, amount float64) *FundFlow {
	supported := false
	for _, k := range flowFieldKeys {
		if v, ok := item[k]; ok && hasNumber(v) {
			supported = true
			break
		}
	}
	if !supported {
		return nil
	}
	return &FundFlow{
		Main:       numValue(item["f62"]),
		Super:      numValue(item["f66"]),
		Big:        numValue(item["f72"]),
		Mid:        numValue(item["f78"]),
		Small:      numValue(item["f84"]),
		MainRatio:  numValue(item["f184"]),
		SuperRatio: numValue(item["f69"]),
		BigRatio:   numValue(item["f75"]),
		MidRatio:   numValue(item["f81"]),
		SmallRatio: numValue(item["f87"]),
	}
}

// flowSecid 把 sh600000 / sz000001 映射到东财 secid（沪=1，深=0）。
func flowSecid(code string) (string, bool) {
	code = strings.ToLower(strings.TrimSpace(code))
	if len(code) != 8 {
		return "", false
	}
	switch code[:2] {
	case "sh":
		return "1." + code[2:], true
	case "sz":
		return "0." + code[2:], true
	}
	return "", false
}

// flowKline 读取资金流接口最后一条记录。
// 东财字段顺序：f52 主力、f53 小单、f54 中单、f55 大单、f56 超大单（单位元）。
func (c *Client) flowKline(ctx context.Context, secid string) (*FundFlow, error) {
	u := c.base + "/api/qt/stock/fflow/kline/get?lmt=1&klt=1&secid=" + secid +
		"&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56&ut=" + eastmoneyUT
	body, status, _, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("eastmoney fflow http %d", status)
	}
	var payload struct {
		Data struct {
			Klines []string `json:"klines"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode eastmoney fflow: %w", err)
	}
	if len(payload.Data.Klines) == 0 {
		return nil, fmt.Errorf("eastmoney fflow empty")
	}
	last := payload.Data.Klines[len(payload.Data.Klines)-1]
	parts := strings.Split(last, ",")
	if len(parts) < 6 {
		return nil, fmt.Errorf("eastmoney fflow bad line: %s", last)
	}
	return &FundFlow{
		Main:  mustFloat(parts[1]),
		Small: mustFloat(parts[2]),
		Mid:   mustFloat(parts[3]),
		Big:   mustFloat(parts[4]),
		Super: mustFloat(parts[5]),
		Scope: "fflow",
	}, nil
}

func mustFloat(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

// StockFlow 按个股读取当日分档资金流；全市场列表接口不可用时的单票兜底。
func (c *Client) StockFlow(ctx context.Context, code string) (*FundFlow, error) {
	secid, ok := flowSecid(code)
	if !ok {
		return nil, fmt.Errorf("股票代码不支持资金流查询: %s", code)
	}
	return c.flowKline(ctx, secid)
}

// MarketFlow 汇总沪深两市大盘资金流（东财指数口径），用于列表接口不可用时的全市场概览。
func (c *Client) MarketFlow(ctx context.Context) (*FundFlow, error) {
	sum := &FundFlow{}
	got := 0
	var firstErr error
	for _, secid := range []string{"1.000001", "0.399001"} {
		f, err := c.flowKline(ctx, secid)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		sum.Main += f.Main
		sum.Super += f.Super
		sum.Big += f.Big
		sum.Mid += f.Mid
		sum.Small += f.Small
		got++
	}
	if got == 0 {
		return nil, firstErr
	}
	sum.Scope = "沪深大盘（指数口径）"
	return sum, nil
}

// sinaFlowRow 是新浪四档资金流接口的单只返回；数值字段为字符串。
type sinaFlowRow struct {
	Symbol string `json:"symbol"`
	R0In   string `json:"r0_in"`
	R0Out  string `json:"r0_out"`
	R0     string `json:"r0"`
	R1In   string `json:"r1_in"`
	R1Out  string `json:"r1_out"`
	R1     string `json:"r1"`
	R2In   string `json:"r2_in"`
	R2Out  string `json:"r2_out"`
	R2     string `json:"r2"`
	R3In   string `json:"r3_in"`
	R3Out  string `json:"r3_out"`
	R3     string `json:"r3"`
}

func sinaFlowNum(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// flow 把新浪 r0/r1/r2/r3 四档主动买卖额（超大/大/中/小）换算成分档净流向。
func (r sinaFlowRow) flow() *FundFlow {
	net := func(in, out string) (float64, bool) {
		vi, ok1 := sinaFlowNum(in)
		vo, ok2 := sinaFlowNum(out)
		if !ok1 || !ok2 {
			return 0, false
		}
		return vi - vo, true
	}
	super, ok0 := net(r.R0In, r.R0Out)
	big, ok1 := net(r.R1In, r.R1Out)
	mid, ok2 := net(r.R2In, r.R2Out)
	small, ok3 := net(r.R3In, r.R3Out)
	if !ok0 || !ok1 || !ok2 || !ok3 {
		return nil
	}
	amount := 0.0
	for _, s := range []string{r.R0, r.R1, r.R2, r.R3} {
		if v, ok := sinaFlowNum(s); ok {
			amount += v
		}
	}
	if amount <= 0 && super == 0 && big == 0 && mid == 0 && small == 0 {
		return nil
	}
	return &FundFlow{
		Main:   super + big,
		Super:  super,
		Big:    big,
		Mid:    mid,
		Small:  small,
		Amount: amount,
	}
}

// BulkStockFlow 批量读取多只个股的四档资金流，供东财不可用时汇总全市场。
// key 为带市场前缀的代码（如 sh600000）。部分批次失败时返回其余批次的结果。
func (c *Client) BulkStockFlow(ctx context.Context, codes []string) (map[string]*FundFlow, error) {
	uniq := make([]string, 0, len(codes))
	seen := make(map[string]bool, len(codes))
	for _, code := range codes {
		code = strings.ToLower(strings.TrimSpace(code))
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		uniq = append(uniq, code)
	}
	if len(uniq) == 0 {
		return map[string]*FundFlow{}, nil
	}
	chunks := make([][]string, 0, (len(uniq)+sinaFlowBatchSize-1)/sinaFlowBatchSize)
	for i := 0; i < len(uniq); i += sinaFlowBatchSize {
		end := i + sinaFlowBatchSize
		if end > len(uniq) {
			end = len(uniq)
		}
		chunks = append(chunks, uniq[i:end])
	}
	out := make(map[string]*FundFlow, len(uniq))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, sinaFlowWorkers)
	var firstErr error
	for _, chunk := range chunks {
		chunk := chunk
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			rows, err := c.fetchSinaFlowBatch(ctx, chunk)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			for _, row := range rows {
				if f := row.flow(); f != nil && row.Symbol != "" {
					out[strings.ToLower(row.Symbol)] = f
				}
			}
		}()
	}
	wg.Wait()
	if len(out) == 0 {
		if firstErr != nil {
			return nil, firstErr
		}
		return nil, fmt.Errorf("sina flow empty")
	}
	return out, nil
}

func (c *Client) fetchSinaFlowBatch(ctx context.Context, codes []string) ([]sinaFlowRow, error) {
	base := c.sinaFlow
	if base == "" {
		base = sinaFlowURL
	}
	reqCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, base+strings.Join(codes, ","), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("Referer", "https://finance.sina.com.cn")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sina flow http %d", resp.StatusCode)
	}
	body, err := netguard.ReadBody(resp.Body, 4<<20)
	if err != nil {
		return nil, err
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 || string(body) == "null" {
		return nil, nil
	}
	if body[0] == '[' {
		var rows []sinaFlowRow
		if err := json.Unmarshal(body, &rows); err != nil {
			return nil, fmt.Errorf("decode sina flow: %w", err)
		}
		return rows, nil
	}
	var row sinaFlowRow
	if err := json.Unmarshal(body, &row); err != nil {
		return nil, fmt.Errorf("decode sina flow: %w", err)
	}
	return []sinaFlowRow{row}, nil
}

func indexCode(code6 string, market int) string {
	switch {
	case strings.HasPrefix(code6, "899"):
		return "bj" + code6
	case strings.HasPrefix(code6, "399"):
		return "sz" + code6
	case market == 1:
		return "sh" + code6
	default:
		return "sz" + code6
	}
}

func marketOf(code6 string, f13 int) string {
	switch {
	case strings.HasPrefix(code6, "4"), strings.HasPrefix(code6, "8"), strings.HasPrefix(code6, "9"):
		return "bj"
	case strings.HasPrefix(code6, "6"):
		return "sh"
	case strings.HasPrefix(code6, "0"), strings.HasPrefix(code6, "3"):
		return "sz"
	}
	if f13 == 1 {
		return "sh"
	}
	return "sz"
}

func boardOf(code6, market string) string {
	switch {
	case market == "bj":
		return "北交所"
	case strings.HasPrefix(code6, "68"):
		return "科创板"
	case strings.HasPrefix(code6, "30"):
		return "创业板"
	case strings.HasPrefix(code6, "60"), strings.HasPrefix(code6, "00"):
		return "主板"
	// ETF/LOF：沪市 51x/56x/58x/50x，深市 159/16x
	case strings.HasPrefix(code6, "51"), strings.HasPrefix(code6, "56"), strings.HasPrefix(code6, "58"),
		strings.HasPrefix(code6, "50"), strings.HasPrefix(code6, "159"), strings.HasPrefix(code6, "16"):
		return "ETF/LOF"
	// 可转债：沪市 110/111/113/118，深市 123/125/126/127/128
	case strings.HasPrefix(code6, "110"), strings.HasPrefix(code6, "111"), strings.HasPrefix(code6, "113"),
		strings.HasPrefix(code6, "118"), strings.HasPrefix(code6, "123"), strings.HasPrefix(code6, "125"),
		strings.HasPrefix(code6, "126"), strings.HasPrefix(code6, "127"), strings.HasPrefix(code6, "128"):
		return "可转债"
	}
	return "主板"
}

func limitPctOf(board string, st bool) float64 {
	if board == "创业板" || board == "科创板" {
		return 20
	}
	if board == "北交所" {
		return 30
	}
	if board == "可转债" {
		return 20
	}
	if st {
		return 5
	}
	return 10
}

func isSTName(name string) bool {
	u := strings.ToUpper(strings.TrimSpace(name))
	return strings.Contains(u, "ST") || strings.Contains(name, "退")
}

func isNewName(name string) bool {
	n := strings.TrimSpace(name)
	return strings.HasPrefix(n, "N") || strings.HasPrefix(n, "C")
}

func recentListing(listDate int, now time.Time) bool {
	if listDate <= 0 {
		return false
	}
	t, err := time.ParseInLocation("20060102", strconv.Itoa(listDate), time.Local)
	if err != nil {
		return false
	}
	return now.Sub(t) < 60*24*time.Hour
}

func splitConcepts(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func numValue(v any) float64 {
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
		x = strings.TrimSpace(x)
		if x == "" || x == "-" || x == "--" {
			return 0
		}
		x = strings.ReplaceAll(x, ",", "")
		f, _ := strconv.ParseFloat(x, 64)
		return f
	default:
		return 0
	}
}

func textValue(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		if s == "-" || s == "--" {
			return ""
		}
		return s
	}
	return fmt.Sprint(v)
}

func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}
