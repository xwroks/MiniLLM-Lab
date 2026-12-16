// Package research 是 P1-03 最小研究引擎：只读数据快照、复权数据集构建/校验、
// 预注册变体 runner、窗口指标与统计检验（Newey-West/块自助/PBO/deflated Sharpe）。
//
// 约束：只读 data/research.db 或派生快照；不写研究事实表/生产库/config/服务；
// 变体开关位于 strategy.ExperimentConfig（零值=线上默认行为）。
package research

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"aiguling/pkg/backtest"
	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

const (
	IndexCode      = "sh000300"
	AdjBaseDate    = "2024-01-02"
	DefaultStart   = "2024-01-02"
	DefaultEnd     = "2026-12-15"
	PriceDecimals  = 4
	VolumeUnit     = "手（100股）"
	G0CachePath    = "cache/backtest_dataset.json"
	SnapshotSchema = "research-dataset-v1"
)

// CorePool 为 P1-03/E2 预注册的 15 只核心蓝筹池（与 G0 基线一致）。
var CorePool = []string{
	"sh600036", "sh600276", "sh600519", "sh600887", "sh600900",
	"sh601318", "sh601398", "sh601899", "sz000001", "sz000333",
	"sz000651", "sz000858", "sz002415", "sz002594", "sz300750",
}

// SectorMap 与 cmd/backtest 的 sectorsOf 保持一致（保证 V0 与 G0 基线可比）。
var SectorMap = map[string]string{
	"sh600519": "白酒", "sz000858": "白酒", "sh601318": "保险", "sh600036": "银行",
	"sz000001": "银行", "sh601398": "银行", "sh600276": "医药", "sz000333": "家电",
	"sz000651": "家电", "sz002594": "新能源车", "sz300750": "锂电", "sh600900": "电力",
	"sh601899": "有色", "sz002415": "安防", "sh600887": "食品饮料",
}

// CacheFile 兼容 backtest 缓存布局（bars + index）。
type CacheFile struct {
	Bars  map[string][]model.Bar `json:"bars"`
	Index []model.Bar            `json:"index"`
}

// AdjRow 为单日复权因子（后复权累计因子 / 前复权因子）。
type AdjRow struct {
	Date      string  `json:"date"`
	AdjFactor float64 `json:"adj_factor"` // 后复权累计因子（基期 2024-01-02 = 1）
	QfqFactor float64 `json:"qfq_factor"` // 前复权因子 = AdjFactor / 末日因子
}

// ExRightEvent 为 pre_close 隐含的除权除息事件（|prev_close/pre_close-1|>0.05%）。
type ExRightEvent struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PrevClose float64 `json:"prev_close"`
	PreClose  float64 `json:"pre_close"`
	Ratio     float64 `json:"ratio"` // prev_close / pre_close（>1 表示除权除息/送转）
}

// QualityReport 为数据集质量门计数。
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

// DatasetManifest 是不可变数据集快照的 manifest；manifest_sha256 为去掉 snapshot_id/
// manifest_sha256 两字段后的规范化 JSON 的 SHA-256，可独立复算。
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

// sha256Hex 计算字节 SHA-256。
func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// sha256File 计算文件 SHA-256。
func sha256File(path string) (string, int64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	return sha256Hex(b), int64(len(b)), nil
}

func roundN(v float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return math.Round(v*p) / p
}

// canonicalManifestDigest 复算 manifest 指纹（忽略 snapshot_id/manifest_sha256）。
func canonicalManifestDigest(m DatasetManifest) (string, error) {
	c := m
	c.SnapshotID = ""
	c.ManifestSHA256 = ""
	// ExRights 与 Quality.Warnings 保持原始顺序；JSON 编码对结构体字段顺序稳定。
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return sha256Hex(b), nil
}

// ValidateSnapshot 只读校验快照：manifest 指纹、文件 SHA/行数、日期对齐、OHLC 合法性。
func ValidateSnapshot(dir string) (*DatasetManifest, *QualityReport, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, nil, fmt.Errorf("读取 manifest: %w", err)
	}
	var m DatasetManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, nil, fmt.Errorf("解析 manifest: %w", err)
	}
	digest, err := canonicalManifestDigest(m)
	if err != nil {
		return nil, nil, err
	}
	if digest != m.ManifestSHA256 {
		return nil, nil, fmt.Errorf("manifest_sha256 不匹配：记录=%s 复算=%s", m.ManifestSHA256, digest)
	}
	if !strings.HasPrefix(m.SnapshotID, "ds-") || !strings.HasSuffix(m.SnapshotID, digest[:8]) {
		return nil, nil, fmt.Errorf("snapshot_id=%s 与 manifest_sha256 前 8 位不一致", m.SnapshotID)
	}
	verify := func(rel, want string) ([]byte, error) {
		b, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return nil, err
		}
		if got := sha256Hex(b); got != want {
			return nil, fmt.Errorf("%s SHA-256 不匹配：记录=%s 实际=%s", rel, want, got)
		}
		return b, nil
	}
	qfqBytes, err := verify(m.QFQBarsFile, m.QFQBarsSHA256)
	if err != nil {
		return &m, nil, err
	}
	if _, err := verify(m.RawBarsFile, m.RawBarsSHA256); err != nil {
		return &m, nil, err
	}
	if _, err := verify(m.AdjFactorsFile, m.AdjFactorsSHA256); err != nil {
		return &m, nil, err
	}
	if _, err := verify(m.ExRightsFile, m.ExRightsSHA256); err != nil {
		return &m, nil, err
	}
	var cf CacheFile
	if err := json.Unmarshal(qfqBytes, &cf); err != nil {
		return &m, nil, fmt.Errorf("解析 qfq bars: %w", err)
	}
	q := &QualityReport{CodeCount: len(m.Codes), TradingDays: m.TradingDays}
	if len(cf.Index) != m.IndexRows {
		return &m, q, fmt.Errorf("index 行数=%d，manifest=%d", len(cf.Index), m.IndexRows)
	}
	idxDates := make([]string, len(cf.Index))
	for i, b := range cf.Index {
		idxDates[i] = b.Date
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < b.Low || b.Volume <= 0 {
			q.OHLCInvalid++
		}
	}
	if len(idxDates) == 0 {
		return &m, q, fmt.Errorf("index 为空")
	}
	for _, code := range m.Codes {
		bars := cf.Bars[code]
		if len(bars) != m.BarsPerCode {
			return &m, q, fmt.Errorf("%s 行数=%d，期望=%d", code, len(bars), m.BarsPerCode)
		}
		for i, b := range bars {
			q.RowsChecked++
			if b.Date != idxDates[i] {
				q.MissingDates++
			}
			if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 {
				q.NonPositive++
				continue
			}
			if b.High < math.Max(b.Open, b.Close) || b.Low > math.Min(b.Open, b.Close) || b.High < b.Low {
				q.OHLCInvalid++
			}
			if b.Volume <= 0 {
				q.NonPositive++
			}
		}
	}
	if err := q.checkAndAppend(); err != nil {
		return &m, q, err
	}
	return &m, q, nil
}

func (q *QualityReport) checkAndAppend() error {
	if q.OHLCInvalid > 0 || q.NonPositive > 0 || q.MissingDates > 0 || q.DuplicateKeys > 0 {
		return fmt.Errorf("质量门失败：ohlc_invalid=%d non_positive=%d missing=%d dup=%d", q.OHLCInvalid, q.NonPositive, q.MissingDates, q.DuplicateKeys)
	}
	return nil
}

// BuildAdjustedDataset 从 data/research.db（只读）构建 15 只核心池 + sh000300 复权数据集。
// 复权口径：后复权累计因子 adj_t = adj_{t-1} × prev_raw_close / pre_close（基期 2024-01-02=1）；
// 前复权因子 = adj_t / adj_last；前复权价 = raw × 因子（4 位小数），前复权量(手) = raw量(股) / 因子 / 100；
// 指数不平滑复权，量 /100 转手。输出目标目录（应不存在或为空）：
// bars_qfq.json / bars_raw.json / adj_factors.json / exrights_events.json / manifest.json。
func BuildAdjustedDataset(dbPath, outDir, start, end string) (*DatasetManifest, error) {
	if start == "" {
		start = DefaultStart
	}
	if end == "" {
		end = DefaultEnd
	}
	if _, err := os.Stat(outDir); err == nil {
		if entries, _ := os.ReadDir(outDir); len(entries) > 0 {
			return nil, fmt.Errorf("输出目录已存在且非空：%s", outDir)
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro&_pragma=busy_timeout(10000)")
	if err != nil {
		return nil, fmt.Errorf("只读打开 research.db: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	dbSHA, dbSize, err := sha256File(dbPath)
	if err != nil {
		return nil, fmt.Errorf("计算 research.db SHA: %w", err)
	}
	now := time.Now().In(time.FixedZone("CST", 8*3600))

	// 1) 交易日历/指数
	idxRows, err := db.Query(`SELECT date,open,high,low,close,volume FROM mkt_index_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, IndexCode, start, end)
	if err != nil {
		return nil, fmt.Errorf("查询指数: %w", err)
	}
	var index []model.Bar
	for idxRows.Next() {
		var d string
		var o, h, l, c, v float64
		if err := idxRows.Scan(&d, &o, &h, &l, &c, &v); err != nil {
			idxRows.Close()
			return nil, err
		}
		index = append(index, model.Bar{Date: d, Open: roundN(o, 4), High: roundN(h, 4), Low: roundN(l, 4), Close: roundN(c, 4), Volume: int64(math.Round(v / 100))})
	}
	idxRows.Close()
	if err := idxRows.Err(); err != nil {
		return nil, err
	}
	if len(index) == 0 {
		return nil, fmt.Errorf("指数 %s 在 %s..%s 无数据", IndexCode, start, end)
	}
	indexDates := make([]string, len(index))
	for i, b := range index {
		indexDates[i] = b.Date
	}

	// 2) 个股
	qfq := CacheFile{Bars: map[string][]model.Bar{}, Index: index}
	rawCF := CacheFile{Bars: map[string][]model.Bar{}, Index: index}
	adjOut := map[string][]AdjRow{}
	var events []ExRightEvent
	q := QualityReport{CodeCount: len(CorePool), TradingDays: len(index), GapTolerance: 0.05}
	totalRows := 0
	for _, code := range CorePool {
		rows, err := db.Query(`SELECT date,open,high,low,close,pre_close,volume FROM mkt_daily_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, code, start, end)
		if err != nil {
			return nil, fmt.Errorf("查询 %s: %w", code, err)
		}
		type rawRow struct {
			date                        string
			open, high, low, close, pre float64
			vol                         float64
		}
		var rs []rawRow
		for rows.Next() {
			var r rawRow
			if err := rows.Scan(&r.date, &r.open, &r.high, &r.low, &r.close, &r.pre, &r.vol); err != nil {
				rows.Close()
				return nil, err
			}
			rs = append(rs, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		if len(rs) != len(indexDates) {
			return nil, fmt.Errorf("%s 行数=%d 与指数交易日=%d 不一致", code, len(rs), len(indexDates))
		}
		adj := make([]float64, len(rs))
		adj[0] = 1
		for i := 1; i < len(rs); i++ {
			ratio := 1.0
			if rs[i-1].close > 0 && rs[i].pre > 0 {
				ratio = rs[i-1].close / rs[i].pre
			}
			if math.Abs(ratio-1) < 1e-9 {
				ratio = 1
			}
			adj[i] = adj[i-1] * ratio
			if math.Abs(ratio-1) > 0.0005 {
				events = append(events, ExRightEvent{Code: code, Date: rs[i].date, PrevClose: roundN(rs[i-1].close, 4), PreClose: roundN(rs[i].pre, 4), Ratio: roundN(ratio, 6)})
			}
		}
		lastAdj := adj[len(adj)-1]
		qRows := make([]model.Bar, len(rs))
		rRows := make([]model.Bar, len(rs))
		adjRows := make([]AdjRow, len(rs))
		for i, r := range rs {
			if r.date != indexDates[i] {
				return nil, fmt.Errorf("%s 日期错位：%s vs 指数 %s", code, r.date, indexDates[i])
			}
			qf := adj[i] / lastAdj
			qRows[i] = model.Bar{
				Date: r.date, Open: roundN(r.open*qf, 4), High: roundN(r.high*qf, 4),
				Low: roundN(r.low*qf, 4), Close: roundN(r.close*qf, 4),
				Volume: int64(math.Round(r.vol / qf / 100)),
			}
			rRows[i] = model.Bar{
				Date: r.date, Open: roundN(r.open, 2), High: roundN(r.high, 2),
				Low: roundN(r.low, 2), Close: roundN(r.close, 2),
				Volume: int64(math.Round(r.vol / 100)),
			}
			adjRows[i] = AdjRow{Date: r.date, AdjFactor: roundN(adj[i], 8), QfqFactor: roundN(qf, 8)}
		}
		qfq.Bars[code] = qRows
		rawCF.Bars[code] = rRows
		adjOut[code] = adjRows
		totalRows += len(qRows)
	}
	q.TotalRows = totalRows
	q.ExRightCount = len(events)
	q.RowsChecked = totalRows
	// OHLC 合法性（复权后）
	for _, code := range CorePool {
		for _, b := range qfq.Bars[code] {
			if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume <= 0 {
				q.NonPositive++
				continue
			}
			if b.High < math.Max(b.Open, b.Close) || b.Low > math.Min(b.Open, b.Close) || b.High < b.Low {
				q.OHLCInvalid++
			}
		}
	}
	if err := q.checkAndAppend(); err != nil {
		return nil, err
	}

	// 3) 写文件
	writeJSON := func(name string, v any) (string, string, error) {
		b, err := json.MarshalIndent(v, "", " ")
		if err != nil {
			return "", "", err
		}
		b = append(b, '\n')
		if err := os.WriteFile(filepath.Join(outDir, name), b, 0o644); err != nil {
			return "", "", err
		}
		return name, sha256Hex(b), nil
	}
	qfqName, qfqSHA, err := writeJSON("bars_qfq.json", qfq)
	if err != nil {
		return nil, err
	}
	rawName, rawSHA, err := writeJSON("bars_raw.json", rawCF)
	if err != nil {
		return nil, err
	}
	adjName, adjSHA, err := writeJSON("adj_factors.json", adjOut)
	if err != nil {
		return nil, err
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].Code != events[j].Code {
			return events[i].Code < events[j].Code
		}
		return events[i].Date < events[j].Date
	})
	exName, exSHA, err := writeJSON("exrights_events.json", events)
	if err != nil {
		return nil, err
	}
	m := DatasetManifest{
		Schema:           SnapshotSchema,
		BuiltAt:          now.Format("2006-01-02 15:04:05 -0700"),
		Source:           "self-built from data/research.db (read-only; data-spec P1-01b snapshot not yet delivered at build time)",
		SourceDB:         filepath.ToSlash(dbPath),
		SourceDBSIZE:     dbSize,
		SourceDBSHA256:   dbSHA,
		IndexCode:        IndexCode,
		Codes:            append([]string(nil), CorePool...),
		StartDate:        indexDates[0],
		EndDate:          indexDates[len(indexDates)-1],
		TradingDays:      len(indexDates),
		BarsPerCode:      len(indexDates),
		IndexRows:        len(index),
		TotalRows:        totalRows,
		Adjustment:       "前复权（总收益乘法复权，基准日=区间末日）",
		AdjMethod:        "adj_t = adj_{t-1} × prev_raw_close / pre_close (adj_first=1); qfq_factor=adj_t/adj_last; qfq_price=raw×qfq_factor; qfq_volume(手)=raw_volume(股)/qfq_factor/100; index volume(手)=raw_volume(股)/100",
		PriceDecimals:    PriceDecimals,
		VolumeUnit:       VolumeUnit,
		QFQBarsFile:      qfqName,
		QFQBarsSHA256:    qfqSHA,
		RawBarsFile:      rawName,
		RawBarsSHA256:    rawSHA,
		AdjFactorsFile:   adjName,
		AdjFactorsSHA256: adjSHA,
		ExRightsFile:     exName,
		ExRightsSHA256:   exSHA,
		ExRights:         events,
		Quality:          q,
		Notes: []string{
			"本快照由 backtest-fix 只读 data/research.db 自建（16:45 前若 data-spec P1-01b 快照/导出就绪则优先改用并回填）；未写 data/research.db 任何表。",
			"复权因子唯一来源为原始 pre_close；未用外部公司行为接口反推；事件阈值 |prev_close/pre_close-1|>0.05%。",
			"G0 旧缓存 cache/backtest_dataset.json 为旧数据源前复权（减法口径，基准 2026-12-10），其日收益与原始日线不一致；本快照改用乘法总收益复权，故 V0 与 G0 +10.30% 不可直接逐值比较（差异归因见 E2 报告）。",
			"幸存者偏差：仅当前 15 只核心池；不含退市/ST 历史；指数为 sh000300 原始收盘；日线近似、无涨跌停逐日状态。",
		},
	}
	digest, err := canonicalManifestDigest(m)
	if err != nil {
		return nil, err
	}
	m.ManifestSHA256 = digest
	m.SnapshotID = "ds-" + now.Format("20060102") + "-" + digest[:8]
	mb, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return nil, err
	}
	mb = append(mb, '\n')
	if err := os.WriteFile(filepath.Join(outDir, "manifest.json"), mb, 0o644); err != nil {
		return nil, err
	}
	return &m, nil
}

// LoadSnapshotDataset 加载快照为 backtest.Dataset（只读，不修改文件）。
func LoadSnapshotDataset(dir string) (backtest.Dataset, *DatasetManifest, error) {
	m, _, err := ValidateSnapshot(dir)
	if err != nil {
		return backtest.Dataset{}, m, err
	}
	b, err := os.ReadFile(filepath.Join(dir, m.QFQBarsFile))
	if err != nil {
		return backtest.Dataset{}, m, err
	}
	var cf CacheFile
	if err := json.Unmarshal(b, &cf); err != nil {
		return backtest.Dataset{}, m, err
	}
	ds := backtest.Dataset{Codes: append([]string(nil), CorePool...), Bars: cf.Bars, Index: cf.Index, Sectors: SectorMap, Names: map[string]string{}}
	for _, c := range CorePool {
		if _, ok := ds.Bars[c]; !ok {
			return backtest.Dataset{}, m, fmt.Errorf("快照缺少 %s", c)
		}
	}
	return ds, m, nil
}

// LoadCacheDataset 加载 backtest 缓存文件（如 G0 cache/backtest_dataset.json 或 bars_raw.json）。
func LoadCacheDataset(path string) (backtest.Dataset, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return backtest.Dataset{}, err
	}
	var cf CacheFile
	if err := json.Unmarshal(b, &cf); err != nil {
		return backtest.Dataset{}, err
	}
	return backtest.Dataset{Codes: append([]string(nil), CorePool...), Bars: cf.Bars, Index: cf.Index, Sectors: SectorMap, Names: map[string]string{}}, nil
}

// StrategyBaseline 复制 cmd/backtest.strategyParams 的口径（默认插件 Apply 后仍生效的字段）。
func StrategyBaseline(cfg config.Config) strategy.Config {
	sc := strategy.DefaultConfig()
	ai := cfg.AI
	if ai.RiskPerTradePct > 0 {
		sc.RiskPerTradePct = ai.RiskPerTradePct
	}
	if ai.ATRStopMult > 0 {
		sc.ATRStopMult = ai.ATRStopMult
	}
	if ai.ATRTrailMult > 0 {
		sc.ATRTrailMult = ai.ATRTrailMult
	}
	if ai.TakeProfitR > 0 {
		sc.TakeProfitR = ai.TakeProfitR
	}
	if ai.PartialTakePct > 0 && ai.PartialTakePct < 1 {
		sc.PartialTakePct = ai.PartialTakePct
	}
	if ai.TimeStopDays > 0 {
		sc.TimeStopDays = ai.TimeStopDays
	}
	if ai.MaxSectorWeight > 0 && ai.MaxSectorWeight <= 1 {
		sc.MaxSectorWeight = ai.MaxSectorWeight
	}
	if ai.MaxSectorCount > 0 {
		sc.MaxSectorCount = ai.MaxSectorCount
	}
	if ai.MinCandidateScore > 0 {
		sc.MinScore = ai.MinCandidateScore
	}
	if ai.FastExitSeconds > 0 {
		sc.FastExitSeconds = ai.FastExitSeconds
	}
	g := cfg.EffectiveGame()
	if g.MaxPositions > 0 && g.MaxPositions < sc.MaxPositions {
		sc.MaxPositions = g.MaxPositions
	}
	if g.MaxSingleWeight > 0 && g.MaxSingleWeight < sc.MaxSingleWeight {
		sc.MaxSingleWeight = g.MaxSingleWeight
	}
	return sc
}

// PortfolioConfigFor 返回与 cmd/backtest 对齐的组合配置（默认现金 100 万、预热 120、滑点 5bp、参与率 1%）。
func PortfolioConfigFor(cfg config.Config, slippageBps float64, exp strategy.ExperimentConfig) backtest.PortfolioConfig {
	if slippageBps < 0 {
		slippageBps = 5
	}
	return PortfolioConfigForOverride(cfg, slippageBps, strategy.Config{Experiment: exp})
}

// PortfolioConfigForOverride 在 PortfolioConfigFor 基础上叠加显式覆盖（邻域敏感性等）；
// 覆盖在 Plugin.Apply 之后生效，语义与 cmd/backtest 的 StrategyOverrides 一致。
func PortfolioConfigForOverride(cfg config.Config, slippageBps float64, ov strategy.Config) backtest.PortfolioConfig {
	if slippageBps < 0 {
		slippageBps = 5
	}
	o := ov
	return backtest.PortfolioConfig{
		StartCash:           1_000_000,
		Warmup:              120,
		SlippageBps:         slippageBps,
		MaxParticipationPct: 0.01,
		Strategy:            StrategyBaseline(cfg),
		StrategyOverrides:   &o,
		StrategyID:          "swing_v1",
		Game:                cfg.EffectiveGame(),
	}
}

// G0CacheDates 读取 G0 缓存并返回其日期区间（用于归因）。
func G0CacheDates(path string) (start, end string, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	var cf CacheFile
	if err := json.Unmarshal(b, &cf); err != nil {
		return "", "", err
	}
	if len(cf.Index) == 0 {
		return "", "", fmt.Errorf("empty index")
	}
	return cf.Index[0].Date, cf.Index[len(cf.Index)-1].Date, nil
}

// SnapshotCrossCheck 为自建 fallback 快照与 g1-data 正式快照的交叉核对结果。
type SnapshotCrossCheck struct {
	CheckedAt                 string   `json:"checked_at"`
	OurSnapshotID             string   `json:"our_snapshot_id"`
	OfficialSnapshotID        string   `json:"official_snapshot_id"`
	OfficialManifestSHA256    string   `json:"official_manifest_sha256"`
	OfficialDir               string   `json:"official_dir"`
	Codes                     int      `json:"codes"`
	Days                      int      `json:"days"`
	BarsCompared              int      `json:"bars_compared"`
	PriceMaxAbsDiff           float64  `json:"price_max_abs_diff"`
	VolumeMaxAbsDiff          int64    `json:"volume_max_abs_diff"`
	AdjFactorMaxAbsDiff       float64  `json:"adj_factor_max_abs_diff"`
	QfqFactorMaxAbsDiff       float64  `json:"qfq_factor_max_abs_diff"`
	BarsIdentical             bool     `json:"bars_identical"`
	RawBarsIdentical          bool     `json:"raw_bars_identical"`
	BarsWithinTolerance       bool     `json:"bars_within_rounding_tolerance"`
	AdjFactorsIdentical       bool     `json:"adj_factors_identical"`
	QfqFactorsWithinTolerance bool     `json:"qfq_factors_within_tolerance"`
	PriceTolerance            float64  `json:"price_tolerance"`
	VolumeTolerance           int64    `json:"volume_tolerance"`
	DiffBarsAny               int      `json:"diff_bars_any"`
	DiffBarsPrice             int      `json:"diff_bars_price"`
	DiffBarsVolume            int      `json:"diff_bars_volume"`
	CloseMaxAbsDiff           float64  `json:"close_max_abs_diff"`
	CloseDiffBars             int      `json:"close_diff_bars"`
	ReturnMaxAbsDiff          float64  `json:"return_max_abs_diff"`
	ReturnDiffDays            int      `json:"return_diff_days"`
	ReturnPairs               int      `json:"return_pairs"`
	IndexPriceMaxAbsDiff      float64  `json:"index_price_max_abs_diff"`
	IndexVolumeDiffBars       int      `json:"index_volume_diff_bars"`
	OfficialEventCount        int      `json:"official_exright_count"`
	OurEventCount             int      `json:"our_exright_count"`
	Notes                     []string `json:"notes"`
}

// Summary 返回交叉核对的一句话结果。
func (c *SnapshotCrossCheck) Summary() string {
	if c == nil {
		return ""
	}
	if c.BarsWithinTolerance && c.QfqFactorsWithinTolerance && c.AdjFactorsIdentical && c.RawBarsIdentical {
		return fmt.Sprintf("交叉核对通过（舍入容差内一致）：raw 逐值一致；adj 因子一致；qfq 因子最大差 %g；OHLC 最大差 %g、量最大差 %d 手；差异 bar %d/%d（价格 %d、量 %d），无缺失/超差。", c.QfqFactorMaxAbsDiff, c.PriceMaxAbsDiff, c.VolumeMaxAbsDiff, c.DiffBarsAny, c.BarsCompared, c.DiffBarsPrice, c.DiffBarsVolume)
	}
	return "交叉核对存在差异（详见 g1_crosscheck.json 与 notes），未据此改动变体/判定。"
}

// DetectOfficialSnapshot 在 data/snapshots 下自动查找 g1-data 正式快照目录
// （含 research_dataset/manifest.json 与 bars_qfq.json；或本身即 research_dataset）。
func DetectOfficialSnapshot() string {
	cands := []string{
		"data/snapshots/g1-latest/research_dataset",
		"data/snapshots/g1-latest",
	}
	if m, _ := filepath.Glob("data/snapshots/ds-*/research_dataset"); len(m) > 0 {
		sort.Sort(sort.Reverse(sort.StringSlice(m)))
		cands = append(cands, m...)
	}
	for _, c := range cands {
		if _, err := os.Stat(filepath.Join(c, "manifest.json")); err == nil {
			if _, err := os.Stat(filepath.Join(c, "bars_qfq.json")); err == nil {
				return filepath.ToSlash(c)
			}
		}
	}
	return ""
}

// CrossCheckSnapshots 逐 bar 对比自建快照与正式快照（前复权 OHLC、成交量、复权因子）。
// 不比较 manifest 文本（source/notes 可能不同），只比较数据与因子。
func CrossCheckSnapshots(ourDir, officialDir string) (*SnapshotCrossCheck, error) {
	load := func(dir string) (DatasetManifest, CacheFile, map[string][]AdjRow, error) {
		var m DatasetManifest
		var cf CacheFile
		adjs := map[string][]AdjRow{}
		mb, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
		if err != nil {
			return m, cf, adjs, err
		}
		if err := json.Unmarshal(mb, &m); err != nil {
			return m, cf, adjs, err
		}
		bb, err := os.ReadFile(filepath.Join(dir, m.QFQBarsFile))
		if err != nil {
			return m, cf, adjs, err
		}
		if err := json.Unmarshal(bb, &cf); err != nil {
			return m, cf, adjs, err
		}
		if ab, err := os.ReadFile(filepath.Join(dir, m.AdjFactorsFile)); err == nil {
			_ = json.Unmarshal(ab, &adjs)
		}
		return m, cf, adjs, nil
	}
	om, ocf, oadj, err := load(ourDir)
	if err != nil {
		return nil, fmt.Errorf("读取自建快照: %w", err)
	}
	fm, fcf, fadj, err := load(officialDir)
	if err != nil {
		return nil, fmt.Errorf("读取正式快照: %w", err)
	}
	cc := &SnapshotCrossCheck{
		CheckedAt: nowCST(), OurSnapshotID: om.SnapshotID, OfficialSnapshotID: fm.SnapshotID,
		OfficialManifestSHA256: fm.ManifestSHA256, OfficialDir: officialDir,
		OfficialEventCount: len(fm.ExRights), OurEventCount: len(om.ExRights),
		BarsIdentical: true, RawBarsIdentical: true, BarsWithinTolerance: true,
		AdjFactorsIdentical: true, QfqFactorsWithinTolerance: true,
		PriceTolerance: 0.0001, VolumeTolerance: 1,
	}
	idxBars := map[string][]model.Bar{}
	for _, code := range CorePool {
		ob := ocf.Bars[code]
		fb := fcf.Bars[code]
		if len(ob) == 0 || len(fb) == 0 {
			cc.BarsIdentical = false
			cc.BarsWithinTolerance = false
			cc.Notes = append(cc.Notes, fmt.Sprintf("%s 缺少数据（our=%d official=%d）", code, len(ob), len(fb)))
			continue
		}
		cc.Codes++
		if len(ob) > cc.Days {
			cc.Days = len(ob)
		}
		fbByDate := make(map[string]model.Bar, len(fb))
		for _, b := range fb {
			fbByDate[b.Date] = b
		}
		var prevO, prevF float64
		for _, o := range ob {
			f, ok := fbByDate[o.Date]
			if !ok {
				cc.BarsIdentical = false
				cc.BarsWithinTolerance = false
				cc.Notes = append(cc.Notes, fmt.Sprintf("%s 缺少 %s", code, o.Date))
				continue
			}
			cc.BarsCompared++
			pDiff, vDiff := false, false
			for _, d := range []float64{o.Open - f.Open, o.High - f.High, o.Low - f.Low, o.Close - f.Close} {
				a := d
				if a < 0 {
					a = -a
				}
				if a > cc.PriceMaxAbsDiff {
					cc.PriceMaxAbsDiff = a
				}
				if a > 1e-12 {
					pDiff = true
				}
			}
			dv := o.Volume - f.Volume
			if dv < 0 {
				dv = -dv
			}
			if dv > cc.VolumeMaxAbsDiff {
				cc.VolumeMaxAbsDiff = dv
			}
			if dv > 0 {
				vDiff = true
			}
			if pDiff {
				cc.DiffBarsPrice++
			}
			if vDiff {
				cc.DiffBarsVolume++
			}
			if pDiff || vDiff {
				cc.DiffBarsAny++
			}
			dc := o.Close - f.Close
			if dc < 0 {
				dc = -dc
			}
			if dc > cc.CloseMaxAbsDiff {
				cc.CloseMaxAbsDiff = dc
			}
			if dc > 1e-12 {
				cc.CloseDiffBars++
			}
			if prevO > 0 && prevF > 0 {
				ro := o.Close/prevO - 1
				rf := f.Close/prevF - 1
				dr := ro - rf
				if dr < 0 {
					dr = -dr
				}
				cc.ReturnPairs++
				if dr > cc.ReturnMaxAbsDiff {
					cc.ReturnMaxAbsDiff = dr
				}
				if dr > 0 {
					cc.ReturnDiffDays++
				}
			}
			prevO, prevF = o.Close, f.Close
		}
		// 复权因子
		oa := map[string]AdjRow{}
		for _, r := range oadj[code] {
			oa[r.Date] = r
		}
		fa := map[string]AdjRow{}
		for _, r := range fadj[code] {
			fa[r.Date] = r
		}
		if len(oa) == 0 || len(fa) == 0 {
			cc.AdjFactorsIdentical = false
			cc.QfqFactorsWithinTolerance = false
			cc.Notes = append(cc.Notes, fmt.Sprintf("%s 复权因子缺失（our=%d official=%d）", code, len(oa), len(fa)))
			continue
		}
		for d, v := range oa {
			fv, ok := fa[d]
			if !ok {
				cc.AdjFactorsIdentical = false
				cc.QfqFactorsWithinTolerance = false
				cc.Notes = append(cc.Notes, fmt.Sprintf("%s 因子缺少 %s", code, d))
				continue
			}
			da := v.AdjFactor - fv.AdjFactor
			if da < 0 {
				da = -da
			}
			dq := v.QfqFactor - fv.QfqFactor
			if dq < 0 {
				dq = -dq
			}
			if da > cc.AdjFactorMaxAbsDiff {
				cc.AdjFactorMaxAbsDiff = da
			}
			if dq > cc.QfqFactorMaxAbsDiff {
				cc.QfqFactorMaxAbsDiff = dq
			}
		}
		_ = idxBars
	}
	if cc.PriceMaxAbsDiff > 0 || cc.VolumeMaxAbsDiff > 0 {
		cc.BarsIdentical = false
	}
	if cc.PriceMaxAbsDiff > cc.PriceTolerance+1e-12 || cc.VolumeMaxAbsDiff > cc.VolumeTolerance {
		cc.BarsWithinTolerance = false
	}
	if cc.AdjFactorMaxAbsDiff > 1e-12 {
		cc.AdjFactorsIdentical = false
	}
	if cc.QfqFactorMaxAbsDiff > 1e-7 {
		cc.QfqFactorsWithinTolerance = false
	}
	// raw bars 逐值对比（g1 与自建均来自同一 research.db raw）
	loadRaw := func(dir string, m DatasetManifest) (CacheFile, error) {
		var cf CacheFile
		b, err := os.ReadFile(filepath.Join(dir, m.RawBarsFile))
		if err != nil {
			return cf, err
		}
		return cf, json.Unmarshal(b, &cf)
	}
	orc, e1 := loadRaw(ourDir, om)
	frc, e2 := loadRaw(officialDir, fm)
	if e1 != nil || e2 != nil {
		cc.RawBarsIdentical = false
		cc.Notes = append(cc.Notes, "raw bars 读取失败，未核对")
	} else {
		for _, code := range CorePool {
			fm2 := map[string]model.Bar{}
			for _, b := range frc.Bars[code] {
				fm2[b.Date] = b
			}
			for _, b := range orc.Bars[code] {
				x, ok := fm2[b.Date]
				if !ok || x.Open != b.Open || x.High != b.High || x.Low != b.Low || x.Close != b.Close || x.Volume != b.Volume {
					cc.RawBarsIdentical = false
					break
				}
			}
		}
	}
	// 指数（sh000300，不复权）逐值对比
	if len(ocf.Index) > 0 && len(fcf.Index) > 0 {
		fi := map[string]model.Bar{}
		for _, b := range fcf.Index {
			fi[b.Date] = b
		}
		for _, b := range ocf.Index {
			x, ok := fi[b.Date]
			if !ok {
				cc.IndexPriceMaxAbsDiff = 999
				continue
			}
			for _, d := range []float64{b.Open - x.Open, b.High - x.High, b.Low - x.Low, b.Close - x.Close} {
				if d < 0 {
					d = -d
				}
				if d > cc.IndexPriceMaxAbsDiff {
					cc.IndexPriceMaxAbsDiff = d
				}
			}
			if b.Volume != x.Volume {
				cc.IndexVolumeDiffBars++
			}
		}
	}
	return cc, nil
}
