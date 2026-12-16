package researchdata

// g1_snapshot.go — G1 数据集导出、全库表指纹与 dataset_snapshot 冻结/校验。
//
// 目录契约（data/snapshots/<snapshot_id>/）：
//   - backtest_core15.json        前复权回测缓存（CacheFile：{bars:{code:[{date,open,high,low,close,volume}]},index:[...]}；
//                                 价格 4 位小数；volume 单位=手（100 股）；index 量=股/100；df 与 pkg/research.LoadSnapshotDataset 兼容）
//   - research_dataset/           与 backtest-fix `pkg/research` 兼容的数据集（bars_qfq.json/bars_raw.json/adj_factors.json/
//                                 exrights_events.json/manifest.json；manifest 为 research-dataset-v1 原始字段与 canonical digest）
//   - manifest.json               G1 冻结清单（schema=g1-dataset-snapshot-v1；含 as_of/coverage/exports/tables(行数+SHA)/
//                                 quality/limitations/reproduce_commands）
//   - data/snapshots/g1-latest/   稳定别名（最近一次成功导出的完整副本；backtest-fix 可直接读取）
// 指纹约定：manifest_sha256 = SHA-256(canonical JSON of manifest，置空 snapshot_id 与 manifest_sha256 两字段)；
//           snapshot_id = ds-20261216-<manifest_sha256[:8]>（as_of T0=2026-12-16 固定前缀，可独立复算）。
// 表内容 SHA：对表全部行按主键升序做确定性编码（值类型前缀+长度/最短浮点表示，0x1f 分列、0x1e 分行）后 SHA-256；
//            dataset_snapshot/data_quality_report 为治理表不参与表内容指纹（dataset_snapshot 自身即冻结记录）。

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	G1SnapshotSchema      = "g1-dataset-snapshot-v1"
	G1DatasetSchema       = "research-dataset-v1"
	G1PriceDecimals       = 4
	G1VolumeUnit          = "手（100股）"
	G1DatasetAdjMethod    = "adj_t = adj_{t-1} × prev_raw_close / pre_close (adj_first=1, 基期=该票首根bar；2024-01-02 已上市者即 2024-01-02); qfq_factor=adj_t/adj_last (as-of 2026-12-15); qfq_price=raw×qfq_factor(4位小数); qfq_volume(手)=raw_volume(股)/qfq_factor/100; index volume(手)=raw_volume(股)/100"
	G1DatasetAdjustment   = "前复权（总收益乘法复权，基准日=2026-12-15 快照历史末日）"
	G1CoreStart           = "2024-01-02"
	G1CoreEnd             = "2026-12-15"
	G1ExportBuiltAtFormat = "2006-01-02 15:04:05 -0700"
)

func g1CST() *time.Location { return time.FixedZone("CST", 8*3600) }

// ---------- 与 pkg/research/dataset.go 兼容的数据集结构（字段/顺序/标签逐字对齐） ----------

// G1Bar 与 model.Bar 的 JSON 布局一致（仅用于回测缓存导出/读取）。
type G1Bar struct {
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

// G1CacheFile 兼容 backtest 缓存布局（bars + index）。
type G1CacheFile struct {
	Bars  map[string][]G1Bar `json:"bars"`
	Index []G1Bar            `json:"index"`
}

// AdjRow 为单日复权因子（后复权累计因子 / 前复权因子）。
type AdjRow struct {
	Date      string  `json:"date"`
	AdjFactor float64 `json:"adj_factor"`
	QfqFactor float64 `json:"qfq_factor"`
}

// ExRightEvent 为 pre_close 隐含的除权除息事件。
type ExRightEvent struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PrevClose float64 `json:"prev_close"`
	PreClose  float64 `json:"pre_close"`
	Ratio     float64 `json:"ratio"`
}

// QualityReport 为数据集质量门计数（与 pkg/research 同名字段）。
type QualityReport struct {
	RowsChecked   int      `json:"rows_checked"`
	TotalRows     int      `json:"total_rows"`
	CodeCount     int      `json:"code_count"`
	TradingDays   int      `json:"trading_days"`
	MissingDates  int      `json:"missing_dates"`
	DuplicateKeys int      `json:"duplicate_keys"`
	OHLCInvalid   int      `json:"ohlc_invalid"`
	NonPositive   int      `json:"non_positive"`
	ExRightCount  int      `json:"exright_count"`
	GapTolerance  float64  `json:"gap_tolerance_pct"`
	Warnings      []string `json:"warnings"`
}

// DatasetManifest 为 research-dataset-v1 清单（canonical digest 规则同 pkg/research）。
type DatasetManifest struct {
	Schema           string         `json:"schema"`
	SnapshotID       string         `json:"snapshot_id"`
	BuiltAt          string         `json:"built_at"`
	Source           string         `json:"source"`
	SourceDB         string         `json:"source_db"`
	SourceDBSIZE     int64          `json:"source_db_bytes"`
	SourceDBSHA256   string         `json:"source_db_sha256"`
	IndexCode        string         `json:"index_code"`
	Codes            []string       `json:"codes"`
	StartDate        string         `json:"start_date"`
	EndDate          string         `json:"end_date"`
	TradingDays      int            `json:"trading_days"`
	BarsPerCode      int            `json:"bars_per_code"`
	IndexRows        int            `json:"index_rows"`
	TotalRows        int            `json:"total_rows"`
	Adjustment       string         `json:"adjustment"`
	AdjMethod        string         `json:"adj_method"`
	PriceDecimals    int            `json:"price_decimals"`
	VolumeUnit       string         `json:"volume_unit"`
	QFQBarsFile      string         `json:"qfq_bars_file"`
	QFQBarsSHA256    string         `json:"qfq_bars_sha256"`
	RawBarsFile      string         `json:"raw_bars_file"`
	RawBarsSHA256    string         `json:"raw_bars_sha256"`
	AdjFactorsFile   string         `json:"adj_factors_file"`
	AdjFactorsSHA256 string         `json:"adj_factors_sha256"`
	ExRightsFile     string         `json:"exrights_file"`
	ExRightsSHA256   string         `json:"exrights_sha256"`
	ExRights         []ExRightEvent `json:"exrights_events"`
	Quality          QualityReport  `json:"quality"`
	Notes            []string       `json:"notes"`
	ManifestSHA256   string         `json:"manifest_sha256"`
}

// ---------- G1 冻结清单 ----------

type G1File struct {
	Path   string `json:"path"`
	Role   string `json:"role"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type G1Table struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Rows   int64  `json:"rows"`
	SHA256 string `json:"sha256"`
}

type G1Coverage struct {
	AsOfTradeDate        string `json:"as_of_trade_date"`
	DataStart            string `json:"data_start"`
	DataEnd              string `json:"data_end"`
	UniverseCodes        int    `json:"universe_codes"`
	SecurityRows         int    `json:"security_rows"`
	DailyBarRows         int    `json:"daily_bar_rows"`
	DailyBarCodes        int    `json:"daily_bar_codes"`
	TradingDays          int    `json:"trading_days"`
	IndexRows            int    `json:"index_rows"`
	IndexCodes           int    `json:"index_codes"`
	CorporateActionRows  int    `json:"corporate_action_rows"`
	CorporateActionEvts  int    `json:"corporate_action_events"`
	AdjFactorRows        int    `json:"adj_factor_rows"`
	QFQRows              int    `json:"qfq_rows"`
	SecurityStatusRows   int    `json:"security_status_rows"`
	NameHistoryRows      int    `json:"name_history_rows"`
	CalendarRows         int    `json:"calendar_rows"`
	CalendarOpenDays     int    `json:"calendar_open_days"`
	ForwardSnapshotRows  int    `json:"forward_snapshot_rows"`
	ForwardBreadthRows   int    `json:"forward_breadth_rows"`
	ForwardLimitPoolRows int    `json:"forward_limit_pool_rows"`
	CorePoolBars         int    `json:"core_pool_bars"`
	IndexCoreBars        int    `json:"index_core_bars"`
	DatasetBars          int    `json:"dataset_bars"`
}

type G1QualityCheck struct {
	ID        string `json:"id"`
	Status    string `json:"status"` // pass|warn|fail|info
	Observed  string `json:"observed"`
	Threshold string `json:"threshold"`
	Detail    string `json:"detail,omitempty"`
}

// G1Manifest 是 dataset_snapshot 的冻结清单（DB manifest_json 与 snapshot 根 manifest.json 逐字节一致）。
type G1Manifest struct {
	Schema                string           `json:"schema"`
	SnapshotID            string           `json:"snapshot_id"`
	ManifestSHA256        string           `json:"manifest_sha256"`
	AsOfTradeDate         string           `json:"as_of_trade_date"`
	CoverageStart         string           `json:"coverage_start"`
	CoverageEnd           string           `json:"coverage_end"`
	BuiltAt               string           `json:"built_at"`
	Generator             string           `json:"generator"`
	DatasetManifestSHA256 string           `json:"dataset_manifest_sha256"`
	DatasetSnapshotID     string           `json:"dataset_snapshot_id"`
	CorePool              []string         `json:"core_pool"`
	IndexCode             string           `json:"index_code"`
	AdjMethod             string           `json:"adj_method"`
	QFQAsOf               string           `json:"qfq_asof"`
	Adj                   *AdjSummary      `json:"adj_summary,omitempty"`
	Coverage              G1Coverage       `json:"coverage"`
	Exports               []G1File         `json:"exports"`
	Tables                []G1Table        `json:"tables"`
	Checks                []G1QualityCheck `json:"quality_checks"`
	Overall               string           `json:"quality_overall"`
	Limitations           []string         `json:"limitations"`
	Notes                 []string         `json:"notes"`
	ReproduceCommands     []string         `json:"reproduce_commands"`
}

// G1ExportOptions 是 export-g1 的参数。
type G1ExportOptions struct {
	DB             *DB
	SnapRoot       string // data/snapshots
	ReportsDir     string // reports/g1
	AdjSummaryPath string
	BuiltAt        string
	Now            func() time.Time
	Progress       func(string)
}

// G1ExportResult 汇总一次导出/冻结。
type G1ExportResult struct {
	SnapshotID            string           `json:"snapshot_id"`
	DatasetSnapshotID     string           `json:"dataset_snapshot_id"`
	ManifestSHA256        string           `json:"manifest_sha256"`
	SnapshotDir           string           `json:"snapshot_dir"`
	LatestDir             string           `json:"latest_dir"`
	BacktestFile          string           `json:"backtest_file"`
	DatasetManifestSHA256 string           `json:"dataset_manifest_sha256"`
	Exports               []G1File         `json:"exports"`
	Tables                []G1Table        `json:"tables"`
	Coverage              G1Coverage       `json:"coverage"`
	Checks                []G1QualityCheck `json:"quality_checks"`
	Overall               string           `json:"quality_overall"`
	BuiltAt               string           `json:"built_at"`
	ElapsedMS             int64            `json:"elapsed_ms"`
}

// G1QualityFile 是 reports/g1/quality.json 的内容。
type G1QualityFile struct {
	SnapshotID  string           `json:"snapshot_id"`
	SnapshotDir string           `json:"snapshot_dir"`
	ManifestSHA string           `json:"manifest_sha256"`
	Overall     string           `json:"quality_overall"`
	Counts      map[string]int   `json:"counts"`
	Checks      []G1QualityCheck `json:"quality_checks"`
	Coverage    G1Coverage       `json:"coverage"`
	GeneratedAt string           `json:"generated_at"`
	GatePolicy  string           `json:"gate_policy"`
	Limitations []string         `json:"limitations"`
}

func g1SHAFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func g1WriteFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func g1DatasetManifestDigest(m DatasetManifest) (string, error) {
	c := m
	c.SnapshotID = ""
	c.ManifestSHA256 = ""
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return g1SHA256Hex(b), nil
}

// g1ManifestDigest 复算 G1 冻结清单指纹（置空 snapshot_id、manifest_sha256）。
func g1ManifestDigest(m G1Manifest) (string, error) {
	c := m
	c.SnapshotID = ""
	c.ManifestSHA256 = ""
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return g1SHA256Hex(b), nil
}

// g1BuildCoreDataset 从 mkt_daily_bar/mkt_index_bar 构建 15 只核心池 + sh000300 复权数据集文件内容。
func g1BuildCoreDataset(ctx context.Context, db *DB, builtAt string) (*G1CacheFile, *G1CacheFile, map[string][]AdjRow, []ExRightEvent, *QualityReport, []string, error) {
	// 指数
	idxRows, err := db.SQL.QueryContext(ctx, `SELECT date,open,high,low,close,volume FROM mkt_index_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, G1IndexCode, G1CoreStart, G1CoreEnd)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("export: query index: %w", err)
	}
	var index []G1Bar
	var indexDates []string
	for idxRows.Next() {
		var d string
		var o, h, l, c, v float64
		if err := idxRows.Scan(&d, &o, &h, &l, &c, &v); err != nil {
			idxRows.Close()
			return nil, nil, nil, nil, nil, nil, err
		}
		index = append(index, G1Bar{Date: d, Open: g1Round(o, G1PriceDecimals), High: g1Round(h, G1PriceDecimals), Low: g1Round(l, G1PriceDecimals), Close: g1Round(c, G1PriceDecimals), Volume: int64(math.Round(v / 100))})
		indexDates = append(indexDates, d)
	}
	idxRows.Close()
	if err := idxRows.Err(); err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	if len(index) == 0 {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("export: 指数 %s 在 %s..%s 无数据", G1IndexCode, G1CoreStart, G1CoreEnd)
	}
	qfq := &G1CacheFile{Bars: map[string][]G1Bar{}, Index: index}
	rawCF := &G1CacheFile{Bars: map[string][]G1Bar{}, Index: index}
	adjOut := map[string][]AdjRow{}
	var events []ExRightEvent
	q := &QualityReport{CodeCount: len(G1CorePool), TradingDays: len(indexDates), GapTolerance: 0.05, Warnings: []string{}}
	totalRows := 0
	for _, code := range G1CorePool {
		rows, err := db.SQL.QueryContext(ctx, `SELECT date,open,high,low,close,pre_close,volume,adj_factor FROM mkt_daily_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, code, G1CoreStart, G1CoreEnd)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("export: query %s: %w", code, err)
		}
		type rawRow struct {
			date                        string
			open, high, low, close, pre float64
			vol, adj                    float64
		}
		var rs []rawRow
		for rows.Next() {
			var r rawRow
			if err := rows.Scan(&r.date, &r.open, &r.high, &r.low, &r.close, &r.pre, &r.vol, &r.adj); err != nil {
				rows.Close()
				return nil, nil, nil, nil, nil, nil, err
			}
			rs = append(rs, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, nil, nil, nil, nil, nil, err
		}
		if len(rs) != len(indexDates) {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("export: %s 行数=%d 与指数交易日=%d 不一致", code, len(rs), len(indexDates))
		}
		// 以 mkt_daily_bar.adj_factor 为权威累计因子（已由 build-adj 回填）；若缺失则按 pre_close 现算兜底。
		adj := make([]float64, len(rs))
		adj[0] = 1
		if rs[0].adj > 0 && rs[0].adj != 1 {
			adj[0] = rs[0].adj
		}
		for i := 1; i < len(rs); i++ {
			if rs[i].adj > 0 {
				adj[i] = rs[i].adj
			} else {
				ratio := 1.0
				if rs[i-1].close > 0 && rs[i].pre > 0 && math.Abs(rs[i-1].close-rs[i].pre) > 1e-9 {
					ratio = rs[i-1].close / rs[i].pre
				}
				adj[i] = adj[i-1] * ratio
			}
			if rs[i-1].close > 0 && rs[i].pre > 0 && math.Abs(rs[i-1].close-rs[i].pre) > 1e-9 {
				ratio := rs[i-1].close / rs[i].pre
				events = append(events, ExRightEvent{Code: code, Date: rs[i].date, PrevClose: g1Round(rs[i-1].close, 4), PreClose: g1Round(rs[i].pre, 4), Ratio: g1Round(ratio, 6)})
			}
		}
		lastAdj := adj[len(adj)-1]
		qRows := make([]G1Bar, len(rs))
		rRows := make([]G1Bar, len(rs))
		adjRows := make([]AdjRow, len(rs))
		for i, r := range rs {
			if r.date != indexDates[i] {
				return nil, nil, nil, nil, nil, nil, fmt.Errorf("export: %s 日期错位 %s vs 指数 %s", code, r.date, indexDates[i])
			}
			qf := 1.0
			if lastAdj > 0 && adj[i] > 0 {
				qf = adj[i] / lastAdj
			}
			qfqVol := int64(math.Round(r.vol / qf / 100))
			qRows[i] = G1Bar{Date: r.date, Open: g1Round(r.open*qf, G1PriceDecimals), High: g1Round(r.high*qf, G1PriceDecimals), Low: g1Round(r.low*qf, G1PriceDecimals), Close: g1Round(r.close*qf, G1PriceDecimals), Volume: qfqVol}
			rRows[i] = G1Bar{Date: r.date, Open: g1Round(r.open, 2), High: g1Round(r.high, 2), Low: g1Round(r.low, 2), Close: g1Round(r.close, 2), Volume: int64(math.Round(r.vol / 100))}
			adjRows[i] = AdjRow{Date: r.date, AdjFactor: g1Round(adj[i], 8), QfqFactor: g1Round(qf, 8)}
			q.RowsChecked++
			if qRows[i].Open <= 0 || qRows[i].High <= 0 || qRows[i].Low <= 0 || qRows[i].Close <= 0 || qRows[i].Volume <= 0 {
				q.NonPositive++
				continue
			}
			if qRows[i].High < math.Max(qRows[i].Open, qRows[i].Close) || qRows[i].Low > math.Min(qRows[i].Open, qRows[i].Close) || qRows[i].High < qRows[i].Low {
				q.OHLCInvalid++
			}
		}
		qfq.Bars[code] = qRows
		rawCF.Bars[code] = rRows
		adjOut[code] = adjRows
		totalRows += len(qRows)
	}
	q.TotalRows = totalRows
	q.ExRightCount = len(events)
	sort.Slice(events, func(i, j int) bool {
		if events[i].Code != events[j].Code {
			return events[i].Code < events[j].Code
		}
		return events[i].Date < events[j].Date
	})
	if q.OHLCInvalid > 0 || q.NonPositive > 0 {
		return qfq, rawCF, adjOut, events, q, nil, fmt.Errorf("export: 数据集质量门失败 ohlc_invalid=%d non_positive=%d", q.OHLCInvalid, q.NonPositive)
	}
	return qfq, rawCF, adjOut, events, q, indexDates, nil
}

func g1DatasetBuiltAt(timeStr string) string {
	// builtAt 形如 "2026-12-16 17:05:00 +0800"；数据集快照 id 取日期部分 YYYYMMDD。
	if len(timeStr) >= 10 {
		d := strings.ReplaceAll(timeStr[:10], "-", "")
		if len(d) == 8 {
			return d
		}
	}
	return time.Now().In(g1CST()).Format("20060102")
}

// g1ValueEncode 是表内容指纹的确定性值编码。
func g1ValueEncode(v any) string {
	switch x := v.(type) {
	case nil:
		return "N"
	case int64:
		return "I" + strconv.FormatInt(x, 10)
	case float64:
		if math.IsNaN(x) {
			return "FNaN"
		}
		return "F" + strconv.FormatFloat(x, 'g', -1, 64)
	case string:
		return "S" + strconv.Itoa(len(x)) + ":" + x
	case []byte:
		return "B" + strconv.Itoa(len(x)) + ":" + hex.EncodeToString(x)
	case bool:
		if x {
			return "T1"
		}
		return "T0"
	default:
		return "X" + fmt.Sprintf("%T:%v", x, x)
	}
}

// g1HashTable 计算单表行数 + 确定性内容 SHA-256（按主键升序）。
func g1HashTable(ctx context.Context, db *DB, table string) (int64, string, error) {
	// 列与主键
	colsQ, err := db.SQL.QueryContext(ctx, `PRAGMA table_info("`+strings.ReplaceAll(table, `"`, `""`)+`")`)
	if err != nil {
		return 0, "", err
	}
	type colInfo struct {
		name string
		pk   int
	}
	var cols []colInfo
	for colsQ.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := colsQ.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			colsQ.Close()
			return 0, "", err
		}
		cols = append(cols, colInfo{name: name, pk: pk})
	}
	colsQ.Close()
	if err := colsQ.Err(); err != nil {
		return 0, "", err
	}
	if len(cols) == 0 {
		return 0, "", fmt.Errorf("hash table %s: no columns", table)
	}
	sel := make([]string, len(cols))
	for i, c := range cols {
		sel[i] = `"` + strings.ReplaceAll(c.name, `"`, `""`) + `"`
	}
	type pkCol struct {
		name string
		ord  int
	}
	var pks []pkCol
	for _, c := range cols {
		if c.pk > 0 {
			pks = append(pks, pkCol{name: c.name, ord: c.pk})
		}
	}
	sort.Slice(pks, func(i, j int) bool { return pks[i].ord < pks[j].ord })
	q := `SELECT ` + strings.Join(sel, ",") + ` FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`
	if len(pks) > 0 {
		ord := make([]string, len(pks))
		for i, p := range pks {
			ord[i] = `"` + strings.ReplaceAll(p.name, `"`, `""`) + `"`
		}
		q += ` ORDER BY ` + strings.Join(ord, ",")
	} else {
		q += ` ORDER BY rowid`
	}
	rows, err := db.SQL.QueryContext(ctx, q)
	if err != nil {
		return 0, "", err
	}
	defer rows.Close()
	h := sha256.New()
	h.Write([]byte("table:" + table + "\n"))
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	var n int64
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return 0, "", err
		}
		for i := range vals {
			h.Write([]byte(g1ValueEncode(vals[i])))
			h.Write([]byte{0x1f})
		}
		h.Write([]byte{0x1e})
		n++
	}
	if err := rows.Err(); err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

// g1HashTables 对全部 mkt_* 表 + 治理表（data_ingest_run/part）做行数与内容指纹。
// role：frozen=G1 冻结核心表（行数/内容须与快照一致）；forward=前向采集表（快照为时点值，后续可增长/更新）；
// governance=运行/审计表（追加）。verify-g1 对 frozen 严格校验，对 forward/governance 仅提示时点后变化。
func g1TableRole(name string) string {
	if strings.HasPrefix(name, "data_ingest_") {
		return "governance"
	}
	switch name {
	case "mkt_market_snapshot", "mkt_market_snapshot_ext", "mkt_market_breadth_daily", "mkt_limit_pool_daily",
		"mkt_sector_daily", "mkt_sector_member", "mkt_fund_flow_daily", "mkt_news_item",
		"mkt_minute_bar", "mkt_intraday_aggregate", "mkt_auction_snapshot":
		return "forward"
	}
	return "frozen"
}

func g1HashTables(ctx context.Context, db *DB, progress func(string)) ([]G1Table, error) {
	if progress == nil {
		progress = func(string) {}
	}
	names, err := db.SQL.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	var list []string
	for names.Next() {
		var n string
		if err := names.Scan(&n); err != nil {
			names.Close()
			return nil, err
		}
		if strings.HasPrefix(n, "mkt_") || n == "data_ingest_run" || n == "data_ingest_part" {
			list = append(list, n)
		}
	}
	names.Close()
	if err := names.Err(); err != nil {
		return nil, err
	}
	out := make([]G1Table, 0, len(list))
	for _, n := range list {
		role := g1TableRole(n)
		rows, sha, err := g1HashTable(ctx, db, n)
		if err != nil {
			return nil, fmt.Errorf("hash table %s: %w", n, err)
		}
		out = append(out, G1Table{Name: n, Role: role, Rows: rows, SHA256: sha})
		progress(fmt.Sprintf("[hash] %-30s rows=%-9d sha=%s", n, rows, sha[:16]))
	}
	return out, nil
}

func g1Count(ctx context.Context, db *DB, q string, args ...any) int {
	var n int
	if err := db.SQL.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

func g1Coverage(ctx context.Context, db *DB, dsBars, indexBars int) G1Coverage {
	return G1Coverage{
		AsOfTradeDate:        G1AsOfDate,
		DataStart:            G1StartDate,
		DataEnd:              G1EndDate,
		UniverseCodes:        g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_security`),
		SecurityRows:         g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_security`),
		DailyBarRows:         g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar`),
		DailyBarCodes:        g1Count(ctx, db, `SELECT COUNT(DISTINCT code) FROM mkt_daily_bar`),
		TradingDays:          g1Count(ctx, db, `SELECT COUNT(DISTINCT date) FROM mkt_daily_bar`),
		IndexRows:            g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_index_bar`),
		IndexCodes:           g1Count(ctx, db, `SELECT COUNT(DISTINCT code) FROM mkt_index_bar`),
		CorporateActionRows:  g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_corporate_action`),
		CorporateActionEvts:  g1Count(ctx, db, `SELECT COUNT(*) FROM (SELECT DISTINCT code, ex_date FROM mkt_corporate_action)`),
		AdjFactorRows:        g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_adj_factor`),
		QFQRows:              g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar_qfq`),
		SecurityStatusRows:   g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status`),
		NameHistoryRows:      g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_name_history`),
		CalendarRows:         g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_trading_calendar`),
		CalendarOpenDays:     g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE is_open=1`),
		ForwardSnapshotRows:  g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_market_snapshot WHERE date=?`, G1AsOfDate),
		ForwardBreadthRows:   g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_market_breadth_daily WHERE date=?`, G1AsOfDate),
		ForwardLimitPoolRows: g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date=?`, G1AsOfDate),
		CorePoolBars:         len(G1CorePool) * 0,
		IndexCoreBars:        indexBars,
		DatasetBars:          dsBars,
	}
}

// g1BuildChecks 生成 G1 质量门检查项（P1-01b 核心项；P2 任务追加状态/日历/情绪项）。
func g1BuildChecks(ctx context.Context, db *DB, cov G1Coverage, adj *AdjSummary) []G1QualityCheck {
	checks := []G1QualityCheck{}
	add := func(c G1QualityCheck) { checks = append(checks, c) }
	// G1-01 核心池+指数
	coreOK := cov.CorePoolBars == 0 // filled below
	_ = coreOK
	// 计算核心池 bar 数
	coreRows := 0
	for _, c := range G1CorePool {
		coreRows += g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code=? AND date>=? AND date<=?`, c, G1StartDate, G1EndDate)
	}
	coreBars := len(G1CorePool) * 715
	if coreRows == coreBars && cov.IndexCoreBars == 715 {
		add(G1QualityCheck{ID: "G1-01", Status: "pass", Observed: fmt.Sprintf("核心池 %d/%d 根（%d 只×715）；指数 sh000300 %d/715 根", coreRows, coreBars, len(G1CorePool), cov.IndexCoreBars), Threshold: "15/15 只、每只 715 根、指数 715 根"})
	} else {
		add(G1QualityCheck{ID: "G1-01", Status: "fail", Observed: fmt.Sprintf("核心池 %d 根；指数 %d 根", coreRows, cov.IndexCoreBars), Threshold: "核心池 15×715、指数 715"})
	}
	// G1-02 复权收益一致性
	if adj != nil {
		st := "pass"
		if adj.MaxReturnDiff > 0.05 || adj.ReturnDiffOver > 0 {
			st = "warn"
		}
		add(G1QualityCheck{ID: "G1-02", Status: st,
			Observed:  fmt.Sprintf("调整后收益 vs pct_chg：max|diff|=%.4fpp，>0.05pp 行数=%d（%d 行）", adj.MaxReturnDiff, adj.ReturnDiffOver, adj.Bars),
			Threshold: "max|qfq 收益 − pct_chg| ≤ 0.05pp 且超限 0 行",
			Detail:    "恒等式：qfq_t/qfq_{t-1} = close_t/pre_close_t = 1+pct_chg；误差仅来自源 pct_chg 两位小数舍入"})
		// G1-03 东财事件对账
		rate := 0.0
		if adj.Events > 0 {
			rate = float64(adj.EMMatched) / float64(adj.Events) * 100
		}
		st = "pass"
		if rate < 98 {
			st = "warn"
		}
		add(G1QualityCheck{ID: "G1-03", Status: st,
			Observed:  fmt.Sprintf("复权事件 %d；东财同 (code,ex_date) 命中 %d（%.2f%%）；未命中 %d；东财独有 %d（无 bar %d / 有 bar %d）；|ratio-1|≤0.05%% 微小事件 %d（均命中东财则验证 pre_close 舍入）", adj.Events, adj.EMMatched, rate, adj.EMUnmatched, adj.EMOnly, adj.EMOnlyNoBar, adj.EMOnlyWithBar, adj.TinyEvents),
			Threshold: "东财命中率 ≥98%（未命中不阻塞：raw pre_close 为权威并用腾讯 qfq 校验）",
			Detail:    "东财 RPT_SHAREBONUS_DET 覆盖分红送转；未命中多为重整转增/股本变更/配股等；东财独有且有 bar 多为微小股息致 pre_close 舍入等于 prev_close"})
		if adj.RatioLt1 > 0 {
			add(G1QualityCheck{ID: "G1-04", Status: "warn", Observed: fmt.Sprintf("pre_close>prev_close（ratio<1）事件 %d 例", adj.RatioLt1), Threshold: "审计提示：源 pre_close 与 prev_close 不一致", Detail: "按 pre_close 权威应用（使调整后收益≡pct_chg）；逐一列于 adj_summary.ratio_lt_1_events"})
		}
	} else {
		add(G1QualityCheck{ID: "G1-02", Status: "warn", Observed: "未提供 adj_summary（未运行 build-adj 或未找到摘要）", Threshold: "需要 reports/g1/adj_summary.json"})
	}
	// G1-05 复权表行数一致
	if cov.DailyBarRows == cov.AdjFactorRows && cov.DailyBarRows == cov.QFQRows && cov.DailyBarRows > 0 {
		add(G1QualityCheck{ID: "G1-05", Status: "pass", Observed: fmt.Sprintf("mkt_daily_bar=%d，mkt_adj_factor=%d，mkt_daily_bar_qfq=%d", cov.DailyBarRows, cov.AdjFactorRows, cov.QFQRows), Threshold: "三表行数一致"})
	} else {
		add(G1QualityCheck{ID: "G1-05", Status: "fail", Observed: fmt.Sprintf("bars=%d adj=%d qfq=%d", cov.DailyBarRows, cov.AdjFactorRows, cov.QFQRows), Threshold: "三表行数一致"})
	}
	// G1-06 公司行为
	if cov.CorporateActionRows > 0 && cov.CorporateActionEvts > 0 {
		add(G1QualityCheck{ID: "G1-06", Status: "pass", Observed: fmt.Sprintf("mkt_corporate_action=%d 行 / %d 个 (code,ex_date) 事件", cov.CorporateActionRows, cov.CorporateActionEvts), Threshold: ">0（2024-01-02..2026-12-15 全市场）"})
	} else {
		add(G1QualityCheck{ID: "G1-06", Status: "fail", Observed: "mkt_corporate_action 为空", Threshold: ">0"})
	}
	// G1-07 关键除权连续性（sz002594 2025-07-29）
	var a28, a29, raw28, raw29, pct29 float64
	_ = db.SQL.QueryRowContext(ctx, `SELECT close,adj_factor FROM mkt_daily_bar WHERE code='sz002594' AND date='2025-07-28'`).Scan(&raw28, &a28)
	_ = db.SQL.QueryRowContext(ctx, `SELECT close,pct_chg,adj_factor FROM mkt_daily_bar WHERE code='sz002594' AND date='2025-07-29'`).Scan(&raw29, &pct29, &a29)
	if raw28 > 0 && raw29 > 0 && a28 > 0 && a29 > 0 {
		c28 := raw28 * a28
		c29 := raw29 * a29
		adjRet := (c29/c28 - 1) * 100
		rawRet := (raw29/raw28 - 1) * 100
		st := "pass"
		if math.Abs(adjRet-pct29) > 0.05 || rawRet > -50 {
			st = "warn"
		}
		add(G1QualityCheck{ID: "G1-07", Status: st,
			Observed:  fmt.Sprintf("sz002594 2025-07-29：raw close %.2f→%.2f（raw %.2f%% 假跌）；adj_factor %.6f→%.6f（ratio %.6f）；复权收益 %+.3f%%；pct_chg %+.2f%%", raw28, raw29, rawRet, a28, a29, a29/a28, adjRet, pct29),
			Threshold: "复权收益与 pct_chg 差 ≤0.05pp 且 raw 假跌被消除（raw<-50%）",
			Detail:    "10送8转12派39.74元：pre_close=111.01，当日 ratio=337.00/111.01=3.035763；累计 adj=1.012309(2024-07-29)×3.035763=3.073129"})
	} else {
		add(G1QualityCheck{ID: "G1-07", Status: "fail", Observed: "无法读取 sz002594 2025-07-28/29 复权数据", Threshold: "数据存在"})
	}
	return checks
}

// g1Overall 汇总检查状态：fail > warn > pass。
func g1Overall(checks []G1QualityCheck) (string, map[string]int) {
	counts := map[string]int{"pass": 0, "warn": 0, "fail": 0, "info": 0}
	for _, c := range checks {
		counts[c.Status]++
	}
	if counts["fail"] > 0 {
		return "fail", counts
	}
	if counts["warn"] > 0 {
		return "warn", counts
	}
	return "pass", counts
}

func g1LoadAdjSummary(path string) *AdjSummary {
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var a AdjSummary
	if err := json.Unmarshal(b, &a); err != nil {
		return nil
	}
	return &a
}

func g1RoleOfExport(rel string) string {
	switch {
	case rel == "backtest_core15.json":
		return "backtest-cache-qfq-15core+sh000300"
	case rel == "research_dataset/bars_qfq.json":
		return "dataset-qfq-bars"
	case rel == "research_dataset/bars_raw.json":
		return "dataset-raw-bars"
	case rel == "research_dataset/adj_factors.json":
		return "dataset-adj-factors"
	case rel == "research_dataset/exrights_events.json":
		return "dataset-exrights-events"
	case rel == "research_dataset/manifest.json":
		return "dataset-manifest(research-dataset-v1)"
	default:
		return "export"
	}
}

// g1CopyDir 递归复制目录（用于 g1-latest 稳定别名）。
func g1CopyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		sp := filepath.Join(src, e.Name())
		dp := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := g1CopyDir(sp, dp); err != nil {
				return err
			}
			continue
		}
		b, err := os.ReadFile(sp)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dp, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// ExportG1Snapshot 导出 15 只核心池+sh000300 复权数据集、计算全库表指纹并冻结 dataset_snapshot。
func ExportG1Snapshot(ctx context.Context, opt G1ExportOptions) (*G1ExportResult, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("export-g1: nil db")
	}
	if opt.SnapRoot == "" {
		opt.SnapRoot = "data/snapshots"
	}
	if opt.ReportsDir == "" {
		opt.ReportsDir = "reports/g1"
	}
	now := opt.Now
	if now == nil {
		now = time.Now
	}
	progress := opt.Progress
	if progress == nil {
		progress = func(string) {}
	}
	startT := time.Now()
	builtAt := opt.BuiltAt
	if builtAt == "" {
		builtAt = now().In(g1CST()).Format(G1ExportBuiltAtFormat)
	}
	adj := g1LoadAdjSummary(opt.AdjSummaryPath)
	if err := os.MkdirAll(opt.SnapRoot, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(opt.ReportsDir, 0o755); err != nil {
		return nil, err
	}
	staging := filepath.Join(opt.SnapRoot, fmt.Sprintf(".staging-%d", time.Now().UnixNano()))
	dsDir := filepath.Join(staging, "research_dataset")
	if err := os.MkdirAll(dsDir, 0o755); err != nil {
		return nil, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(staging)
		}
	}()

	// 1) 构建数据集文件
	progress("[export] build core dataset from db ...")
	qfq, rawCF, adjOut, events, q, indexDates, err := g1BuildCoreDataset(ctx, opt.DB, builtAt)
	if err != nil {
		return nil, err
	}
	dsBars := q.TotalRows
	writeJSON := func(name string, v any) ([]byte, string, error) {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, "", err
		}
		b = append(b, '\n')
		if err := g1WriteFile(filepath.Join(staging, name), b); err != nil {
			return nil, "", err
		}
		return b, g1SHA256Hex(b), nil
	}
	_, qfqSHA, err := writeJSON("research_dataset/bars_qfq.json", qfq)
	if err != nil {
		return nil, err
	}
	_, rawSHA, err := writeJSON("research_dataset/bars_raw.json", rawCF)
	if err != nil {
		return nil, err
	}
	_, adjSHA, err := writeJSON("research_dataset/adj_factors.json", adjOut)
	if err != nil {
		return nil, err
	}
	_, exSHA, err := writeJSON("research_dataset/exrights_events.json", events)
	if err != nil {
		return nil, err
	}
	// backtest_core15.json 与 bars_qfq.json 同内容（回测直接消费）
	btBytes, btSHA, err := writeJSON("backtest_core15.json", qfq)
	if err != nil {
		return nil, err
	}
	if btSHA != qfqSHA {
		return nil, fmt.Errorf("export: backtest_core15 与 bars_qfq 指纹不一致")
	}
	_ = btBytes
	// 源库文件信息（研究库为 WAL 活跃库；文件 SHA 仅作导出时点参考，逻辑表内容以 tables[].sha256 为准）
	dbSHA, dbSize, err := g1SHAFile(opt.DB.Path)
	if err != nil {
		return nil, fmt.Errorf("export: hash db file: %w", err)
	}
	// 2) dataset manifest
	dsm := DatasetManifest{
		Schema:           G1DatasetSchema,
		BuiltAt:          builtAt,
		Source:           "g1-data export from data/research.db (P1-01b; total-return pre_close adjustment)",
		SourceDB:         filepath.ToSlash(opt.DB.Path),
		SourceDBSIZE:     dbSize,
		SourceDBSHA256:   dbSHA,
		IndexCode:        G1IndexCode,
		Codes:            append([]string(nil), G1CorePool...),
		StartDate:        indexDates[0],
		EndDate:          indexDates[len(indexDates)-1],
		TradingDays:      len(indexDates),
		BarsPerCode:      len(indexDates),
		IndexRows:        len(qfq.Index),
		TotalRows:        dsBars,
		Adjustment:       G1DatasetAdjustment,
		AdjMethod:        G1DatasetAdjMethod,
		PriceDecimals:    G1PriceDecimals,
		VolumeUnit:       G1VolumeUnit,
		QFQBarsFile:      "bars_qfq.json",
		QFQBarsSHA256:    qfqSHA,
		RawBarsFile:      "bars_raw.json",
		RawBarsSHA256:    rawSHA,
		AdjFactorsFile:   "adj_factors.json",
		AdjFactorsSHA256: adjSHA,
		ExRightsFile:     "exrights_events.json",
		ExRightsSHA256:   exSHA,
		ExRights:         events,
		Quality:          *q,
		Notes: []string{
			"G1 数据集快照（g1-data/task-19 正式导出）：15 只核心池 + sh000300，2024-01-02..2026-12-15 共 715 个交易日。",
			"复权口径：总收益乘法复权；唯一权威为原始日线 pre_close；adj_t=adj_{t-1}×prev_close_raw/pre_close（首根=1）；前复权 qfq_factor=adj_t/adj_last（as-of 2026-12-15）；前复权价=raw×factor（4 位小数）；前复权量(手)=raw量(股)/factor/100（保持成交额不变）。",
			"前复权收益率恒等于源 pct_chg（close/pre_close-1）；sz002594 2025-07-29 raw -66.94% 假跌已消除（qfq +0.37%，pct +0.37%）。",
			"指数 sh000300 不复权（价格原值 4 位小数）；量=股/100 手。",
			"东财 RPT_SHAREBONUS_DET 仅作事件核对，不反推因子；未命中事件仍按 raw pre_close 应用，见 reports/g1/adj_summary.json 与 DATA_G1_REPORT.md。",
			"rsync 说明：本目录为 G1 snapshot 的 research_dataset/ 子目录，字段与 pkg/research.ValidateSnapshot 兼容；同一 G1 快照根目录还含 backtest_core15.json 与 G1 manifest.json。",
		},
	}
	dsDigest, err := g1DatasetManifestDigest(dsm)
	if err != nil {
		return nil, err
	}
	dsm.ManifestSHA256 = dsDigest
	dsm.SnapshotID = "ds-" + g1DatasetBuiltAt(builtAt) + "-" + dsDigest[:8]
	dsmBytes, err := json.MarshalIndent(dsm, "", " ")
	if err != nil {
		return nil, err
	}
	dsmBytes = append(dsmBytes, '\n')
	if err := g1WriteFile(filepath.Join(dsDir, "manifest.json"), dsmBytes); err != nil {
		return nil, err
	}
	// 3) 表指纹
	tables, err := g1HashTables(ctx, opt.DB, progress)
	if err != nil {
		return nil, err
	}
	// 4) exports 清单（staging 下除根 manifest.json 之外全部文件）
	var exports []G1File
	err = filepath.Walk(staging, func(path string, info os.FileInfo, werr error) error {
		if werr != nil {
			return werr
		}
		if info.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(staging, path)
		if rerr != nil {
			return rerr
		}
		rel = filepath.ToSlash(rel)
		if rel == "manifest.json" {
			return nil
		}
		sha, n, herr := g1SHAFile(path)
		if herr != nil {
			return herr
		}
		exports = append(exports, G1File{Path: rel, Role: g1RoleOfExport(rel), SHA256: sha, Bytes: n})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(exports, func(i, j int) bool { return exports[i].Path < exports[j].Path })
	// 5) coverage + checks + manifest
	cov := g1Coverage(ctx, opt.DB, dsBars, len(qfq.Index))
	cov.CorePoolBars = 0
	for _, c := range G1CorePool {
		cov.CorePoolBars += g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code=? AND date>=? AND date<=?`, c, G1StartDate, G1EndDate)
	}
	checks := g1BuildChecks(ctx, opt.DB, cov, adj)
	overall, counts := g1Overall(checks)
	limitations := []string{
		"幸存者偏差：核心池 15 只为当前存续蓝筹（G0 基线同池），不含退市/ST 历史；不能外推全市场。",
		"公司行为：东财 RPT_SHAREBONUS_DET 覆盖分红送转；未覆盖配股/缩股/重整转增/换股等，仍由 raw pre_close 推导，未命中事件已在 adj_summary 列示（见 G1-03）。",
		"行业/概念、历史 ST/名称、停牌/退市清单、资金流/分钟/竞价：T0 前向或不可得；历史 ST/行业为当前快照近似（如有）。",
		"前复权为 as-of 2026-12-15（快照历史末日）口径；未来新增除权事件后历史前复权价会变，应使用 mkt_adj_factor/新快照重算。",
		"mkt_daily_bar.adj_factor/mkt_adj_factor 的 verified 字段表示事件是否与东财同 (code,ex_date) 对上（累计），不代表价格源二次校验；腾讯 qfq 抽样仅作事件日交叉验证（见报告）。",
		"研究库 data/research.db 为 WAL 活跃库（forward-data 并行前向写入）；冻结以 tables[] 内容 SHA 为准，源库文件 SHA 仅为导出时点参考。",
	}
	notes := []string{
		"snapshot 目录：data/snapshots/<snapshot_id>/；稳定别名：data/snapshots/g1-latest/。",
		"回测缓存 backtest_core15.json 与 research_dataset/bars_qfq.json 同内容；价格前复权 4 位小数、volume 手。",
		"G1 冻结清单 manifest_sha256 为 canonical digest（置空 snapshot_id/manifest_sha256 后 JSON 的 SHA-256）；snapshot_id 后缀即其前 8 位。",
		"dataset_snapshot 行 manifest_json 与快照根 manifest.json 逐字节一致。",
		"前向 T0 数据（mkt_market_snapshot/mkt_market_breadth_daily/mkt_limit_pool_daily 2026-12-16）为原样保留，不重写。",
	}
	cmds := []string{
		"go run ./cmd/researchdata collect-actions --db data/research.db --from 2024-01-02 --to 2026-12-15",
		"go run ./cmd/researchdata build-adj --db data/research.db",
		"go run ./cmd/researchdata export-g1 --db data/research.db --out data/snapshots --reports reports/g1",
		"go run ./cmd/researchdata verify-g1 --db data/research.db",
	}
	m := G1Manifest{
		Schema: G1SnapshotSchema, AsOfTradeDate: G1AsOfDate, CoverageStart: G1StartDate, CoverageEnd: G1AsOfDate,
		BuiltAt: builtAt, Generator: "cmd/researchdata export-g1 (g1-data/task-19)",
		DatasetManifestSHA256: dsDigest, DatasetSnapshotID: dsm.SnapshotID,
		CorePool: append([]string(nil), G1CorePool...), IndexCode: G1IndexCode,
		AdjMethod: G1AdjMethod, QFQAsOf: G1QFQAsOf, Adj: adj, Coverage: cov,
		Exports: exports, Tables: tables, Checks: checks, Overall: overall,
		Limitations: limitations, Notes: notes, ReproduceCommands: cmds,
	}
	digest, err := g1ManifestDigest(m)
	if err != nil {
		return nil, err
	}
	m.ManifestSHA256 = digest
	m.SnapshotID = G1SnapshotPrefix + digest[:8]
	// 清空 elapsed 等易变字段外的数值保持原样；Adj 指针原样保留（已验证可回读复算）。
	manBytes, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if err := g1WriteFile(filepath.Join(staging, "manifest.json"), manBytes); err != nil {
		return nil, err
	}
	// 6) 发布到最终 content-addressed 目录 + g1-latest
	finalDir := filepath.Join(opt.SnapRoot, m.SnapshotID)
	if err := os.RemoveAll(finalDir); err != nil {
		return nil, err
	}
	if err := os.Rename(staging, finalDir); err != nil {
		return nil, fmt.Errorf("export: publish %s: %w", finalDir, err)
	}
	cleanup = false
	latestDir := filepath.Join(opt.SnapRoot, "g1-latest")
	if err := os.RemoveAll(latestDir); err != nil {
		return nil, err
	}
	if err := g1CopyDir(finalDir, latestDir); err != nil {
		return nil, fmt.Errorf("export: publish g1-latest: %w", err)
	}
	// 7) dataset_snapshot upsert
	if _, err := opt.DB.SQL.ExecContext(ctx, `INSERT INTO dataset_snapshot(snapshot_id,name,spec_version,built_at,as_of_trade_date,coverage_start,coverage_end,manifest_json,manifest_sha256,export_path,notes)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(snapshot_id) DO UPDATE SET name=excluded.name, spec_version=excluded.spec_version, built_at=excluded.built_at,
			as_of_trade_date=excluded.as_of_trade_date, coverage_start=excluded.coverage_start, coverage_end=excluded.coverage_end,
			manifest_json=excluded.manifest_json, manifest_sha256=excluded.manifest_sha256, export_path=excluded.export_path, notes=excluded.notes`,
		m.SnapshotID, "G1 研究数据集冻结（15 核心池回测 + 全市场 raw/复权/状态/日历/指数 + T0 前向 EOD）", "g1-dataset-snapshot-v1",
		builtAt, G1AsOfDate, G1StartDate, G1AsOfDate, string(manBytes), digest, filepath.ToSlash(finalDir),
		fmt.Sprintf("datasets=%d; overall=%s; dataset_snapshot_id=%s; supersedes=按 built_at 最新", len(exports), overall, dsm.SnapshotID)); err != nil {
		return nil, fmt.Errorf("export: insert dataset_snapshot: %w", err)
	}
	// 旧快照行保留审计并标记被本快照取代（仅首次标记，保留链条）。
	if _, err := opt.DB.SQL.ExecContext(ctx, `UPDATE dataset_snapshot SET notes = notes || '; superseded_by=' || ?
		WHERE snapshot_id <> ? AND notes NOT LIKE '%superseded_by=%'`, m.SnapshotID, m.SnapshotID); err != nil {
		return nil, fmt.Errorf("export: mark superseded: %w", err)
	}
	// 8) reports/g1/quality.json
	qf := G1QualityFile{SnapshotID: m.SnapshotID, SnapshotDir: filepath.ToSlash(finalDir), ManifestSHA: digest, Overall: overall,
		Counts: counts, Checks: checks, Coverage: cov, GeneratedAt: now().In(g1CST()).Format("2006-01-02 15:04:05 -0700"),
		GatePolicy: "fail 阻断；warn 披露不阻断；pass 全过。G1 数据冻结以 manifest/表 SHA 为准。", Limitations: limitations}
	qb, _ := json.MarshalIndent(qf, "", " ")
	qb = append(qb, '\n')
	if err := g1WriteFile(filepath.Join(opt.ReportsDir, "quality.json"), qb); err != nil {
		return nil, err
	}
	res := &G1ExportResult{SnapshotID: m.SnapshotID, DatasetSnapshotID: dsm.SnapshotID, ManifestSHA256: digest,
		SnapshotDir: filepath.ToSlash(finalDir), LatestDir: filepath.ToSlash(latestDir),
		BacktestFile:          filepath.ToSlash(filepath.Join(finalDir, "backtest_core15.json")),
		DatasetManifestSHA256: dsDigest, Exports: exports, Tables: tables, Coverage: cov, Checks: checks, Overall: overall,
		BuiltAt: builtAt, ElapsedMS: time.Since(startT).Milliseconds()}
	sb, _ := json.MarshalIndent(res, "", " ")
	sb = append(sb, '\n')
	_ = g1WriteFile(filepath.Join(opt.ReportsDir, "export_summary.json"), sb)
	progress(fmt.Sprintf("[export] snapshot_id=%s overall=%s dir=%s", m.SnapshotID, overall, finalDir))
	return res, nil
}

// G1VerifyCheck 是 verify-g1 的单项结果。
type G1VerifyCheck struct {
	ID       string `json:"id"`
	OK       bool   `json:"ok"`
	Observed string `json:"observed"`
	Expected string `json:"expected,omitempty"`
}

// G1VerifyResult 是 verify-g1 的结果。
type G1VerifyResult struct {
	SnapshotID     string          `json:"snapshot_id"`
	ManifestSHA256 string          `json:"manifest_sha256"`
	SnapshotDir    string          `json:"snapshot_dir"`
	OK             bool            `json:"ok"`
	Checks         []G1VerifyCheck `json:"checks"`
}

// VerifyG1Snapshot 只读校验 dataset_snapshot（默认最新 built_at；可指定 snapshot_id）：
// 1) manifest_json 的 canonical digest/snapshot_id 一致性；2) 目录 manifest.json 与 DB manifest_json 逐字节一致；
// 3) exports 文件 SHA/字节数；4) tables 行数（--full-hash 时重算内容 SHA）；5) 关键文件存在。
func VerifyG1Snapshot(ctx context.Context, db *DB, snapshotID string, fullHash bool) (*G1VerifyResult, error) {
	if db == nil {
		return nil, fmt.Errorf("verify-g1: nil db")
	}
	res := &G1VerifyResult{}
	add := func(id string, ok bool, observed, expected string) {
		res.Checks = append(res.Checks, G1VerifyCheck{ID: id, OK: ok, Observed: observed, Expected: expected})
	}
	var sid, manJSON, manSHA, exportPath string
	var err error
	if snapshotID == "" {
		err = db.SQL.QueryRowContext(ctx, `SELECT snapshot_id, manifest_json, manifest_sha256, export_path FROM dataset_snapshot ORDER BY built_at DESC, snapshot_id DESC LIMIT 1`).Scan(&sid, &manJSON, &manSHA, &exportPath)
	} else {
		err = db.SQL.QueryRowContext(ctx, `SELECT snapshot_id, manifest_json, manifest_sha256, export_path FROM dataset_snapshot WHERE snapshot_id=?`, snapshotID).Scan(&sid, &manJSON, &manSHA, &exportPath)
	}
	if err != nil {
		return nil, fmt.Errorf("verify-g1: load dataset_snapshot: %w", err)
	}
	res.SnapshotID, res.ManifestSHA256, res.SnapshotDir = sid, manSHA, exportPath
	var m G1Manifest
	if err := json.Unmarshal([]byte(manJSON), &m); err != nil {
		return nil, fmt.Errorf("verify-g1: parse manifest_json: %w", err)
	}
	// 1) canonical digest
	dig, derr := g1ManifestDigest(m)
	if derr != nil {
		return nil, derr
	}
	add("manifest-digest", dig == m.ManifestSHA256 && dig == manSHA, fmt.Sprintf("recomputed=%s row=%s manifest=%s", dig[:16], manSHA[:16], m.ManifestSHA256[:16]), "三者一致")
	add("snapshot-id", m.SnapshotID == sid && strings.HasSuffix(sid, dig[:8]), fmt.Sprintf("id=%s digest[:8]=%s", sid, dig[:8]), "ds-...-<digest[:8]>")
	add("schema", m.Schema == G1SnapshotSchema, m.Schema, G1SnapshotSchema)
	// 2) root manifest file identical to DB manifest_json
	rootPath := filepath.Join(exportPath, "manifest.json")
	rb, rerr := os.ReadFile(rootPath)
	if rerr != nil {
		add("root-manifest-bytes", false, rerr.Error(), "可读")
	} else {
		add("root-manifest-bytes", string(rb) == manJSON, fmt.Sprintf("file=%d bytes db=%d bytes", len(rb), len(manJSON)), "逐字节一致")
	}
	// 3) exports sha
	badExports := 0
	for _, e := range m.Exports {
		p := filepath.Join(exportPath, filepath.FromSlash(e.Path))
		sha, n, herr := g1SHAFile(p)
		if herr != nil || sha != e.SHA256 || n != e.Bytes {
			badExports++
		}
	}
	add("exports-sha", badExports == 0 && len(m.Exports) > 0, fmt.Sprintf("%d/%d 文件 SHA/字节一致", len(m.Exports)-badExports, len(m.Exports)), "全部一致")
	btOK := false
	if sha, _, herr := g1SHAFile(filepath.Join(exportPath, "backtest_core15.json")); herr == nil && len(m.Exports) > 0 {
		for _, e := range m.Exports {
			if e.Path == "backtest_core15.json" && e.SHA256 == sha {
				btOK = true
			}
		}
	}
	add("backtest-core15", btOK, "data/snapshots/<id>/backtest_core15.json", "存在且 SHA 登记")
	// 4) tables row count (+ optional full hash)；frozen 严格，forward/governance 允许时点后增长（append/更新）。
	rowMismatch := 0
	forwardChanged := 0
	hashMismatch := 0
	var current []G1Table
	if fullHash {
		current, err = g1HashTables(ctx, db, nil)
		if err != nil {
			return nil, fmt.Errorf("verify-g1: rehash tables: %w", err)
		}
	}
	curMap := map[string]G1Table{}
	for _, t := range current {
		curMap[t.Name] = t
	}
	for _, t := range m.Tables {
		n := g1Count(ctx, db, `SELECT COUNT(*) FROM "`+strings.ReplaceAll(t.Name, `"`, `""`)+`"`)
		if int64(n) != t.Rows {
			if t.Role == "forward" || t.Role == "governance" {
				forwardChanged++
			} else {
				rowMismatch++
			}
		}
		if fullHash && int64(n) == t.Rows {
			ct, ok := curMap[t.Name]
			if !ok || ct.SHA256 != t.SHA256 || ct.Rows != t.Rows {
				if t.Role == "forward" || t.Role == "governance" {
					forwardChanged++
				} else {
					hashMismatch++
				}
			}
		}
	}
	add("tables-rows-frozen", rowMismatch == 0, fmt.Sprintf("%d 个冻结核心表行数%s；%d 个前向/治理表在快照后变化（时点快照预期）", len(m.Tables)-rowMismatch-forwardChanged, map[bool]string{true: "全部一致", false: fmt.Sprintf("有 %d 个不一致", rowMismatch)}[rowMismatch == 0], forwardChanged), "frozen 表行数一致；forward/governance 允许时点后变化")
	if fullHash {
		add("tables-content-sha-frozen", hashMismatch == 0, fmt.Sprintf("%d 个冻结表内容 SHA %s", len(m.Tables)-hashMismatch, map[bool]string{true: "全部一致", false: fmt.Sprintf("有 %d 个不一致", hashMismatch)}[hashMismatch == 0]), "frozen 表内容 SHA 一致")
	}
	// 5) overall
	res.OK = true
	for _, c := range res.Checks {
		if !c.OK {
			res.OK = false
		}
	}
	return res, nil
}
