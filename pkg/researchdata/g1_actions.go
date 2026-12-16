package researchdata

// g1_actions.go — P1-01b G1：东财公司行为（RPT_SHAREBONUS_DET）全市场 bulk 采集/导入与入库。
// 关键事实（2026-12-16 实测）：东财 datacenter-web 分页 30 页×500=14,517 行（2024-01-02..2026-12-15）；
// 全部 ASSIGN_PROGRESS=实施分配；7 组完全重复行（按原始行去重后 14,510 个 (code,ex_date)）；
// 字段：PRETAX_BONUS_RMB=每 10 股税前现金（元），BONUS_IT_RATIO=每 10 股送转合计（股）。
// 口径：cash_per_share=PRETAX_BONUS_RMB/10；share_ratio=BONUS_IT_RATIO/10（送转合计）；每 (code,ex_date)
// 拆成 cash / bonus 两类行（PK 允许），并用 raw_json 保留去重后的东财原始行数组以便追溯。
// 注意：该接口覆盖分红送转（现金/送转），不覆盖配股/缩股/重整转增/换股等；此类事件由 raw pre_close
// 推导（见 g1_adj.go，raw pre_close 为权威）并用腾讯 qfq 事件日校验，缺口如实记录。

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
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	G1AsOfDate       = "2026-12-16"
	G1StartDate      = "2024-01-02"
	G1EndDate        = "2026-12-15"
	G1IndexCode      = "sh000300"
	G1SnapshotPrefix = "ds-20261216-"

	G1ActionsSource = "eastmoney:RPT_SHAREBONUS_DET"
	G1ActionsReport = "RPT_SHAREBONUS_DET"

	eastmoneyDatacenterURL = "https://datacenter-web.eastmoney.com/api/data/v1/get"
)

// G1CorePool 为 G1 回测/研究核心池 15 只（与 G0 基线、pkg/research 保持一致顺序）。
var G1CorePool = []string{
	"sh600036", "sh600276", "sh600519", "sh600887", "sh600900",
	"sh601318", "sh601398", "sh601899", "sz000001", "sz000333",
	"sz000651", "sz000858", "sz002415", "sz002594", "sz300750",
}

// ActionsOptions 是 collect-actions 的参数。
type ActionsOptions struct {
	DB          *DB
	From        string
	To          string
	FromJSON    string // 非空：从已保存的原始行 JSON 导入（离线可复现）；空：实时抓取
	OutDir      string // 原始证据落盘目录（reports/g1/raw）
	BaseURL     string
	PageSize    int
	QPS         float64
	MaxAttempts int
	HTTPClient  *http.Client
	Now         func() time.Time
	Sleep       func(time.Duration)
}

// ActionsSummary 汇总一次公司行为采集/导入。
type ActionsSummary struct {
	RunID            string   `json:"run_id"`
	Source           string   `json:"source"`
	From             string   `json:"from"`
	To               string   `json:"to"`
	Method           string   `json:"method"` // eastmoney-bulk-live | import-json
	Count            int      `json:"count"`
	Pages            int      `json:"pages"`
	RawRows          int      `json:"raw_rows"`
	DedupRows        int      `json:"dedup_rows"`
	DuplicateDropped int      `json:"duplicate_dropped"`
	InRangeRows      int      `json:"in_range_rows"`
	OutOfRangeRows   int      `json:"out_of_range_rows"`
	UnmappedRows     int      `json:"unmapped_rows"`
	Events           int      `json:"events"` // 唯一 (code, ex_date)
	CashEvents       int      `json:"cash_events"`
	BonusEvents      int      `json:"bonus_events"`
	BothEvents       int      `json:"both_events"`
	ActionRows       int      `json:"action_rows"` // 写入 mkt_corporate_action 行数
	RawFile          string   `json:"raw_file"`
	RawSHA256        string   `json:"raw_sha256"`
	ImportedFrom     string   `json:"imported_from,omitempty"`
	ImportedSHA256   string   `json:"imported_sha256,omitempty"`
	FetchedAt        string   `json:"fetched_at"`
	ElapsedMS        int64    `json:"elapsed_ms"`
	UnmappedSample   []string `json:"unmapped_sample,omitempty"`
}

type emShareBonusResp struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Result  *struct {
		Pages int              `json:"pages"`
		Count int              `json:"count"`
		Data  []map[string]any `json:"data"`
	} `json:"result"`
}

type emActionsPage struct {
	Page   int             `json:"page"`
	URL    string          `json:"url,omitempty"`
	SHA256 string          `json:"sha256"`
	Body   json.RawMessage `json:"body"`
}

type emActionsRaw struct {
	Source         string           `json:"source"`
	Report         string           `json:"report"`
	Filter         string           `json:"filter"`
	Sort           string           `json:"sort"`
	PageSize       int              `json:"page_size"`
	Count          int              `json:"count"`
	Pages          int              `json:"pages"`
	FetchedAt      string           `json:"fetched_at"`
	ImportedFrom   string           `json:"imported_from,omitempty"`
	ImportedSHA256 string           `json:"imported_sha256,omitempty"`
	PagesDetail    []emActionsPage  `json:"pages_detail,omitempty"`
	Rows           []map[string]any `json:"rows,omitempty"`
}

func g1SHA256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func g1Round(v float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return math.Round(v*p) / p
}

func defaultSleep(d time.Duration) { time.Sleep(d) }

func actionsFilter(from, to string) string {
	return fmt.Sprintf("(EX_DIVIDEND_DATE>='%s')(EX_DIVIDEND_DATE<='%s')", from, to)
}

// CollectActions 抓取/导入东财 RPT_SHAREBONUS_DET 并入库 mkt_corporate_action。
func CollectActions(ctx context.Context, opt ActionsOptions) (*ActionsSummary, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("collect-actions: nil db")
	}
	now := opt.Now
	if now == nil {
		now = time.Now
	}
	if opt.From == "" {
		opt.From = G1StartDate
	}
	if opt.To == "" {
		opt.To = G1EndDate
	}
	var err error
	if opt.From, err = NormalizeDate(opt.From); err != nil {
		return nil, err
	}
	if opt.To, err = NormalizeDate(opt.To); err != nil {
		return nil, err
	}
	if opt.OutDir == "" {
		opt.OutDir = "reports/g1/raw"
	}
	if opt.PageSize <= 0 {
		opt.PageSize = 500
	}
	if opt.QPS <= 0 {
		opt.QPS = 2
	}
	if opt.MaxAttempts <= 0 {
		opt.MaxAttempts = 3
	}
	if opt.BaseURL == "" {
		opt.BaseURL = eastmoneyDatacenterURL
	}
	if opt.Sleep == nil {
		opt.Sleep = defaultSleep
	}
	if opt.HTTPClient == nil {
		opt.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	start := now()
	raw := &emActionsRaw{
		Source: G1ActionsSource, Report: G1ActionsReport,
		Filter: actionsFilter(opt.From, opt.To), Sort: "EX_DIVIDEND_DATE desc",
		PageSize: opt.PageSize, FetchedAt: start.Format("2006-01-02 15:04:05"),
	}
	method := "eastmoney-bulk-live"
	if opt.FromJSON != "" {
		method = "import-json"
		b, err := os.ReadFile(opt.FromJSON)
		if err != nil {
			return nil, fmt.Errorf("collect-actions: read %s: %w", opt.FromJSON, err)
		}
		var imp emActionsRaw
		if err := json.Unmarshal(b, &imp); err != nil {
			return nil, fmt.Errorf("collect-actions: parse %s: %w", opt.FromJSON, err)
		}
		rows := imp.Rows
		if len(rows) == 0 {
			// 支持直接传东财单页响应 {"result":{"data":[...]}} 或数组。
			var arr []map[string]any
			if err := json.Unmarshal(b, &arr); err == nil {
				rows = arr
			} else {
				var one emShareBonusResp
				if err := json.Unmarshal(b, &one); err == nil && one.Result != nil {
					rows = one.Result.Data
					raw.Count = one.Result.Count
					raw.Pages = one.Result.Pages
				}
			}
		}
		if len(rows) == 0 {
			return nil, fmt.Errorf("collect-actions: %s 无 rows", opt.FromJSON)
		}
		raw.Rows = rows
		raw.ImportedFrom = filepath.ToSlash(opt.FromJSON)
		raw.ImportedSHA256 = g1SHA256Hex(b)
		if raw.Count == 0 {
			raw.Count = len(rows)
		}
		if raw.Pages == 0 {
			raw.Pages = (len(rows) + opt.PageSize - 1) / opt.PageSize
		}
	} else {
		// 实时抓取：逐页保存原始响应体（sha256）与解析后原始行。
		interval := time.Duration(float64(time.Second) / opt.QPS)
		var first *emShareBonusResp
		var firstBody []byte
		var firstURL string
		var lastReq time.Time
		for p := 1; ; p++ {
			q := url.Values{}
			q.Set("reportName", G1ActionsReport)
			q.Set("columns", "ALL")
			q.Set("filter", raw.Filter)
			q.Set("pageNumber", strconv.Itoa(p))
			q.Set("pageSize", strconv.Itoa(opt.PageSize))
			q.Set("sortColumns", "EX_DIVIDEND_DATE")
			q.Set("sortTypes", "-1")
			u := opt.BaseURL + "?" + q.Encode()
			var body []byte
			var err error
			for att := 1; att <= opt.MaxAttempts; att++ {
				if !lastReq.IsZero() {
					if wait := interval - time.Since(lastReq); wait > 0 {
						opt.Sleep(wait)
					}
				}
				body, err = g1HTTPGet(ctx, opt.HTTPClient, u)
				lastReq = time.Now()
				if err == nil {
					break
				}
				if att < opt.MaxAttempts {
					opt.Sleep(time.Duration(att) * 600 * time.Millisecond)
				}
			}
			if err != nil {
				return nil, fmt.Errorf("collect-actions: page %d: %w", p, err)
			}
			var resp emShareBonusResp
			if err := json.Unmarshal(body, &resp); err != nil {
				return nil, fmt.Errorf("collect-actions: page %d decode: %w", p, err)
			}
			if resp.Result == nil {
				return nil, fmt.Errorf("collect-actions: page %d empty result (success=%v msg=%s)", p, resp.Success, resp.Message)
			}
			if p == 1 {
				first, firstBody, firstURL = &resp, body, u
				raw.Count, raw.Pages = resp.Result.Count, resp.Result.Pages
				if raw.Pages <= 0 {
					raw.Pages = 1
				}
			}
			raw.PagesDetail = append(raw.PagesDetail, emActionsPage{Page: p, URL: u, SHA256: g1SHA256Hex(body), Body: json.RawMessage(body)})
			raw.Rows = append(raw.Rows, resp.Result.Data...)
			if p >= raw.Pages {
				break
			}
			_ = first
			_ = firstBody
			_ = firstURL
		}
	}
	if err := os.MkdirAll(opt.OutDir, 0o755); err != nil {
		return nil, fmt.Errorf("collect-actions: mkdir: %w", err)
	}
	rawName := "em_sharebonus_det_20261216.json"
	rawPath := filepath.Join(opt.OutDir, rawName)
	rawBytes, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	rawBytes = append(rawBytes, '\n')
	if err := os.WriteFile(rawPath, rawBytes, 0o644); err != nil {
		return nil, fmt.Errorf("collect-actions: write raw: %w", err)
	}
	rawSHA := g1SHA256Hex(rawBytes)
	nowStr := now().Format("2006-01-02 15:04:05")
	sum, err := g1IngestActions(ctx, opt.DB, raw, opt.From, opt.To, nowStr)
	if err != nil {
		return nil, err
	}
	sum.Method = method
	sum.RawFile = filepath.ToSlash(rawPath)
	sum.RawSHA256 = rawSHA
	sum.ImportedFrom = raw.ImportedFrom
	sum.ImportedSHA256 = raw.ImportedSHA256
	sum.FetchedAt = raw.FetchedAt
	sum.ElapsedMS = time.Since(start).Milliseconds()
	// data_ingest_run 运行记录
	params, _ := json.Marshal(map[string]any{
		"from": opt.From, "to": opt.To, "method": method, "count": raw.Count, "pages": raw.Pages,
		"raw_rows": sum.RawRows, "dedup_rows": sum.DedupRows, "duplicate_dropped": sum.DuplicateDropped,
		"in_range_rows": sum.InRangeRows, "out_of_range_rows": sum.OutOfRangeRows, "unmapped_rows": sum.UnmappedRows,
		"events": sum.Events, "action_rows": sum.ActionRows,
		"raw_file": sum.RawFile, "raw_sha256": rawSHA, "imported_from": raw.ImportedFrom, "imported_sha256": raw.ImportedSHA256,
		"fetched_at": raw.FetchedAt,
	})
	runID := "actions-" + opt.From + "-" + opt.To + "-eastmoney"
	if _, err := opt.DB.SQL.ExecContext(ctx, `INSERT INTO data_ingest_run(run_id,dataset,source,mode,params_json,started_at,finished_at,status,rows_ok,rows_fail,error)
		VALUES(?,?,?,?,?,?,?,?,?,0,'')
		ON CONFLICT(run_id) DO UPDATE SET params_json=excluded.params_json, finished_at=excluded.finished_at, status='ok', rows_ok=excluded.rows_ok`,
		runID, "corporate_action", "eastmoney", "backfill", string(params), nowStr, nowStr, "ok", sum.ActionRows); err != nil {
		return nil, fmt.Errorf("collect-actions: run record: %w", err)
	}
	sum.RunID = runID
	return sum, nil
}

func g1HTTPGet(ctx context.Context, client *http.Client, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AIguLing-ResearchData/1.0")
	req.Header.Set("Referer", "https://data.eastmoney.com/")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d (%d bytes)", resp.StatusCode, len(body))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, fmt.Errorf("empty body")
	}
	return body, nil
}

// emCodeFromRow 从东财行提取规范代码（sh/sz/bj + 6 位）。
func emCodeFromRow(row map[string]any) (string, bool) {
	raw := ""
	if v, ok := row["SECURITY_CODE"]; ok && v != nil {
		raw = g1AnyToString(v)
	}
	if raw == "" {
		if v, ok := row["SECUCODE"]; ok && v != nil {
			parts := strings.Split(g1AnyToString(v), ".")
			if len(parts) == 2 {
				suffix := strings.ToUpper(strings.TrimSpace(parts[1]))
				c6 := strings.TrimSpace(parts[0])
				if len(c6) == 6 {
					switch suffix {
					case "SH":
						raw = "sh" + c6
					case "SZ":
						raw = "sz" + c6
					case "BJ":
						raw = "bj" + c6
					}
					if raw != "" {
						if c, _, _, _, _, ok := ClassifyCode(raw); ok {
							return c, true
						}
					}
				}
			}
		}
	}
	raw = strings.TrimSpace(raw)
	for _, p := range []string{"sh", "sz", "bj"} {
		if strings.HasPrefix(strings.ToLower(raw), p) {
			if c, _, _, _, _, ok := ClassifyCode(strings.ToLower(raw)); ok {
				return c, true
			}
			return "", false
		}
	}
	if len(raw) > 6 {
		raw = raw[len(raw)-6:]
	}
	raw = strings.TrimLeft(raw, "0")
	if raw == "" {
		return "", false
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	c6 := fmt.Sprintf("%06s", raw)
	code := ""
	switch {
	case strings.HasPrefix(c6, "6"):
		code = "sh" + c6
	case strings.HasPrefix(c6, "0"), strings.HasPrefix(c6, "3"):
		code = "sz" + c6
	case strings.HasPrefix(c6, "900"):
		return "", false // 沪市 B 股（900xxx）不属 A 股研究范围
	case strings.HasPrefix(c6, "4"), strings.HasPrefix(c6, "8"), strings.HasPrefix(c6, "9"):
		code = "bj" + c6
	default:
		return "", false
	}
	if c, _, _, _, _, ok := ClassifyCode(code); ok {
		return c, true
	}
	return "", false
}

func g1AnyToString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if x == math.Trunc(x) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case json.Number:
		return x.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(x)
	}
}

func g1AnyToFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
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

func g1DatePart(v any) string {
	s := strings.TrimSpace(g1AnyToString(v))
	if len(s) >= 10 {
		s = s[:10]
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return ""
	}
	return s
}

type g1ActionAgg struct {
	cash10   float64
	bonus10  float64
	rows     []map[string]any
	record   string
	announce string
}

// g1IngestActions 把原始行聚合/去重后写入 mkt_corporate_action（单事务）。
func g1IngestActions(ctx context.Context, db *DB, raw *emActionsRaw, from, to, nowStr string) (*ActionsSummary, error) {
	seen := map[string]bool{}
	agg := map[string]*g1ActionAgg{}
	unmapped := []string{}
	sum := &ActionsSummary{From: from, To: to, RawRows: len(raw.Rows), Count: raw.Count, Pages: raw.Pages}
	for _, row := range raw.Rows {
		norm, _ := json.Marshal(row)
		k := string(norm)
		if seen[k] {
			sum.DuplicateDropped++
			continue
		}
		seen[k] = true
		sum.DedupRows++
		code, ok := emCodeFromRow(row)
		if !ok {
			sum.UnmappedRows++
			if len(unmapped) < 10 {
				unmapped = append(unmapped, k)
			}
			continue
		}
		ex := g1DatePart(row["EX_DIVIDEND_DATE"])
		if ex == "" {
			sum.UnmappedRows++
			if len(unmapped) < 10 {
				unmapped = append(unmapped, "no-ex-date:"+code)
			}
			continue
		}
		if ex < from || ex > to {
			sum.OutOfRangeRows++
			continue
		}
		sum.InRangeRows++
		key := code + "|" + ex
		a := agg[key]
		if a == nil {
			a = &g1ActionAgg{}
			agg[key] = a
		}
		cash10 := g1AnyToFloat(row["PRETAX_BONUS_RMB"])
		bonus10 := g1AnyToFloat(row["BONUS_IT_RATIO"])
		if cash10 < 0 {
			cash10 = 0
		}
		if bonus10 < 0 {
			bonus10 = 0
		}
		a.cash10 += cash10
		a.bonus10 += bonus10
		a.rows = append(a.rows, row)
		if d := g1DatePart(row["EQUITY_RECORD_DATE"]); d > a.record {
			a.record = d
		}
		for _, f := range []string{"NOTICE_DATE", "PLAN_NOTICE_DATE"} {
			if d := g1DatePart(row[f]); d > a.announce {
				a.announce = d
			}
		}
	}
	keys := make([]string, 0, len(agg))
	for k := range agg {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_corporate_action(code,ex_date,action_type,cash_per_share,share_ratio,record_date,announce_date,source,raw_json)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(code,ex_date,action_type,source) DO UPDATE SET
			cash_per_share=excluded.cash_per_share, share_ratio=excluded.share_ratio,
			record_date=excluded.record_date, announce_date=excluded.announce_date, raw_json=excluded.raw_json`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	for _, k := range keys {
		parts := strings.SplitN(k, "|", 2)
		code, ex := parts[0], parts[1]
		a := agg[k]
		rawJSON, _ := json.Marshal(a.rows)
		if a.cash10 > 0 {
			if _, err := stmt.ExecContext(ctx, code, ex, "cash", a.cash10/10.0, 0.0, a.record, a.announce, G1ActionsSource, string(rawJSON)); err != nil {
				return nil, fmt.Errorf("insert action %s %s cash: %w", code, ex, err)
			}
			sum.CashEvents++
			sum.ActionRows++
		}
		if a.bonus10 > 0 {
			if _, err := stmt.ExecContext(ctx, code, ex, "bonus", 0.0, a.bonus10/10.0, a.record, a.announce, G1ActionsSource, string(rawJSON)); err != nil {
				return nil, fmt.Errorf("insert action %s %s bonus: %w", code, ex, err)
			}
			sum.BonusEvents++
			sum.ActionRows++
		}
		if a.cash10 > 0 && a.bonus10 > 0 {
			sum.BothEvents++
		}
		sum.Events++
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("collect-actions commit: %w", err)
	}
	sum.UnmappedSample = unmapped
	return sum, nil
}

// g1EMActionKeys 读取 mkt_corporate_action 中的东财事件键（code|ex_date）。
func g1EMActionKeys(ctx context.Context, db *DB) (map[string]bool, error) {
	rows, err := db.SQL.QueryContext(ctx, `SELECT DISTINCT code, ex_date FROM mkt_corporate_action WHERE source=?`, G1ActionsSource)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var c, d string
		if err := rows.Scan(&c, &d); err != nil {
			return nil, err
		}
		out[c+"|"+d] = true
	}
	return out, rows.Err()
}
