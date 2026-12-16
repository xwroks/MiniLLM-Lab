package researchdata

// g1_adj.go — P1-01b 复权因子与前后复权表。
//
// 权威口径（raw pre_close 唯一权威）：
//   - 复权事件日：t 日 prev_close_raw != pre_close(t)（二者均 >0；pre_close 为源提供的除权参考价）。
//   - adj[first]=1（锚定该票首根 bar：2024-01-02 已上市者即 2024-01-02，区间后上市者为上市首日）；
//     t>first: adj_t = adj_{t-1} × prev_close_raw(t-1) / pre_close(t)；非事件日 ratio=1（adj 不变）。
//   - 由此 qfq 收益率 ≡ pct_chg（收盘/除权参考价-1），除权日不再出现 raw 假跌/假涨；
//     后复权价 = raw × adj_t（基期前价格保持原始，除权后价格按累计因子放大）。
//   - 前复权 as-of = 2026-12-15（快照数据末日）：qfq_factor_t = adj_t / adj_last（该票最后一根 bar 的 adj；
//     对 2026-12-15 仍交易者即 adj_asof=2026-12-15，stale 票无后续事件故等价）；
//     qfq_price = raw × qfq_factor；qfq_volume = raw_volume / qfq_factor（保持成交额不变）；amount 不变。
//   - 东财公司行为仅作事件核对：命中 (code,ex_date) 的 derived 事件 verified=1；未命中→verified=0（累计到后续行）；
//     未命中事件仍按 raw pre_close 应用（raw 权威），并用腾讯 qfq 事件日收益抽样校验。
//   - ratio<1（pre_close>prev_close，5 例）按同一公式处理（使调整后收益≡pct_chg），单独列为异常审计。
//   - prev/pre 缺失或 <=0：不调整并计入 anomalies（本库实测 0 例）。

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	G1AdjMethod = "total_return_pre_close"
	G1QFQAsOf   = "2026-12-15" // 前复权基准日（快照历史区间末日）
	G1AdjSource = "derived:pre_close_ratio"
)

// AdjOptions 是 build-adj 的参数。
type AdjOptions struct {
	DB       *DB
	Start    string
	End      string
	WriteQFQ bool
	Now      func() time.Time
	Progress func(msg string)
}

// AdjEvent 是一条由 pre_close 推导的复权事件。
type AdjEvent struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PrevClose float64 `json:"prev_close"`
	PreClose  float64 `json:"pre_close"`
	Close     float64 `json:"close"`
	Ratio     float64 `json:"ratio"`
	PctChg    float64 `json:"pct_chg"`
	EMMatched bool    `json:"em_matched"`
}

// AdjAnomaly 记录 pre_close/prev_close 异常及处理。
type AdjAnomaly struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	Kind      string  `json:"kind"`
	PrevClose float64 `json:"prev_close"`
	PreClose  float64 `json:"pre_close"`
	Ratio     float64 `json:"ratio"`
	Action    string  `json:"action"`
}

// AdjSummary 汇总一次复权构建与核对。
type AdjSummary struct {
	Codes           int          `json:"codes"`
	Bars            int          `json:"bars"`
	Events          int          `json:"events"`
	EventCodes      int          `json:"event_codes"`
	EMMatched       int          `json:"em_matched"`
	EMUnmatched     int          `json:"em_unmatched"`
	TinyEvents      int          `json:"tiny_events_abs_ratio_le_0_0005"`
	RatioLt1        int          `json:"ratio_lt_1"`
	FirstEvent      string       `json:"first_event"`
	LastEvent       string       `json:"last_event"`
	AdjRows         int64        `json:"adj_rows"`
	BarUpdates      int64        `json:"bar_updates"`
	QFQRows         int64        `json:"qfq_rows"`
	MaxAdj          float64      `json:"max_adj_factor"`
	BaseDate        string       `json:"base_date"`
	AsOf            string       `json:"qfq_asof"`
	Method          string       `json:"method"`
	EMOnly          int          `json:"em_only_events"`
	EMOnlyNoBar     int          `json:"em_only_no_bar"`
	EMOnlyWithBar   int          `json:"em_only_with_bar"`
	EMOnlyWithBarEx []string     `json:"em_only_with_bar_sample,omitempty"`
	MaxReturnDiff   float64      `json:"max_abs_qfq_ret_minus_pct_pctpoints"`
	ReturnDiffOver  int          `json:"qfq_ret_diff_gt_0_05pp"`
	Unmatched       []AdjEvent   `json:"unmatched_events"`
	UnmatchedTotal  int          `json:"unmatched_total"`
	RatioLt1Events  []AdjEvent   `json:"ratio_lt_1_events"`
	Anomalies       []AdjAnomaly `json:"anomalies"`
	AnomalyTotal    int          `json:"anomaly_total"`
	ElapsedMS       int64        `json:"elapsed_ms"`
}

type g1BarRow struct {
	date                        string
	open, high, low, close, pre float64
	volume, amount, pct         float64
}

// BuildAdjFactors 计算全市场后复权累计因子，写 mkt_adj_factor、回填 mkt_daily_bar.adj_factor、
// 生成 mkt_daily_bar_qfq，并输出与东财公司行为/收益一致性的核对摘要。
func BuildAdjFactors(ctx context.Context, opt AdjOptions) (*AdjSummary, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("build-adj: nil db")
	}
	if opt.Start == "" {
		opt.Start = G1StartDate
	}
	if opt.End == "" {
		opt.End = G1EndDate
	}
	var err error
	if opt.Start, err = NormalizeDate(opt.Start); err != nil {
		return nil, err
	}
	if opt.End, err = NormalizeDate(opt.End); err != nil {
		return nil, err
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
	nowStr := now().Format("2006-01-02 15:04:05")
	emKeys, err := g1EMActionKeys(ctx, opt.DB)
	if err != nil {
		return nil, fmt.Errorf("build-adj: load em keys: %w", err)
	}
	sum := &AdjSummary{Method: G1AdjMethod, AsOf: G1QFQAsOf, BaseDate: G1StartDate}
	// 幂等：先把已有非 1 的 adj_factor 复位为 1，再按当前公式回填；仅更新 adj!=1 的行。
	if _, err := opt.DB.SQL.ExecContext(ctx, `UPDATE mkt_daily_bar SET adj_factor=1 WHERE adj_factor<>1`); err != nil {
		return nil, fmt.Errorf("build-adj: reset adj_factor: %w", err)
	}
	rowsQ, err := opt.DB.SQL.QueryContext(ctx, `SELECT code,date,open,high,low,close,pre_close,volume,amount,pct_chg FROM mkt_daily_bar
		WHERE date>=? AND date<=? ORDER BY code,date`, opt.Start, opt.End)
	if err != nil {
		return nil, fmt.Errorf("build-adj: query bars: %w", err)
	}
	defer rowsQ.Close()

	var buf []g1BarRow
	var curCode string
	codeCount := 0
	derived := map[string]bool{}
	firstEvent, lastEvent := "", ""

	txOpen := false
	var tx *sql.Tx
	var stAdj, stUpd, stQfq *sql.Stmt
	begin := func() error {
		if txOpen {
			return nil
		}
		var e error
		tx, e = opt.DB.SQL.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		if stAdj, e = tx.PrepareContext(ctx, `INSERT INTO mkt_adj_factor(code,date,adj_factor,method,base_date,source,verified,updated_at)
			VALUES(?,?,?,?,?,?,?,?)
			ON CONFLICT(code,date) DO UPDATE SET adj_factor=excluded.adj_factor, method=excluded.method, base_date=excluded.base_date,
				source=excluded.source, verified=excluded.verified, updated_at=excluded.updated_at`); e != nil {
			return e
		}
		if stUpd, e = tx.PrepareContext(ctx, `UPDATE mkt_daily_bar SET adj_factor=? WHERE code=? AND date=?`); e != nil {
			return e
		}
		if opt.WriteQFQ {
			if stQfq, e = tx.PrepareContext(ctx, `INSERT INTO mkt_daily_bar_qfq(code,date,open,high,low,close,volume,amount,adj_asof,source,fetched_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?)
				ON CONFLICT(code,date,adj_asof) DO UPDATE SET open=excluded.open, high=excluded.high, low=excluded.low, close=excluded.close,
					volume=excluded.volume, amount=excluded.amount, source=excluded.source, fetched_at=excluded.fetched_at`); e != nil {
				return e
			}
		}
		txOpen = true
		return nil
	}
	commit := func() error {
		if !txOpen {
			return nil
		}
		stAdj.Close()
		stUpd.Close()
		if stQfq != nil {
			stQfq.Close()
		}
		if e := tx.Commit(); e != nil {
			return e
		}
		txOpen = false
		tx, stAdj, stUpd, stQfq = nil, nil, nil, nil
		return nil
	}
	fail := func(e error) (*AdjSummary, error) {
		if txOpen {
			_ = tx.Rollback()
			txOpen = false
		}
		return nil, e
	}

	processCode := func(code string, rs []g1BarRow) error {
		if len(rs) == 0 {
			return nil
		}
		if err := begin(); err != nil {
			return err
		}
		n := len(rs)
		adj := make([]float64, n)
		verified := make([]bool, n)
		adj[0] = 1
		baseDate := rs[0].date
		cumVerified := true
		hasEvent := false
		for i := 0; i < n; i++ {
			if i > 0 {
				prevClose := rs[i-1].close
				pre := rs[i].pre
				r := 1.0
				if prevClose > 0 && pre > 0 && math.Abs(prevClose-pre) > 1e-9 {
					r = prevClose / pre
					if r > 20 || r < 0.05 {
						// 防数据异常放大：极值 ratio 不参与调整并留审计；本库实测 0 例。
						sum.Anomalies = append(sum.Anomalies, AdjAnomaly{Code: code, Date: rs[i].date, Kind: "suspicious_ratio_skipped",
							PrevClose: prevClose, PreClose: pre, Ratio: g1Round(r, 6), Action: "no_adjust"})
						sum.AnomalyTotal++
						r = 1.0
					}
				} else if prevClose <= 0 || pre <= 0 {
					sum.Anomalies = append(sum.Anomalies, AdjAnomaly{Code: code, Date: rs[i].date, Kind: "prev_or_pre_close_nonpositive",
						PrevClose: prevClose, PreClose: pre, Action: "no_adjust"})
					sum.AnomalyTotal++
				}
				adj[i] = adj[i-1] * r
				if r != 1.0 {
					ev := AdjEvent{Code: code, Date: rs[i].date, PrevClose: prevClose, PreClose: pre, Close: rs[i].close,
						Ratio: g1Round(r, 6), PctChg: rs[i].pct, EMMatched: emKeys[code+"|"+rs[i].date]}
					evKey := code + "|" + rs[i].date
					derived[evKey] = true
					hasEvent = true
					sum.Events++
					if ev.EMMatched {
						sum.EMMatched++
					} else {
						sum.EMUnmatched++
						cumVerified = false
						if len(sum.Unmatched) < 200 {
							sum.Unmatched = append(sum.Unmatched, ev)
						}
					}
					if math.Abs(r-1) <= 0.0005 {
						sum.TinyEvents++
					}
					if r < 1 {
						sum.RatioLt1++
						if len(sum.RatioLt1Events) < 50 {
							sum.RatioLt1Events = append(sum.RatioLt1Events, ev)
						}
						sum.Anomalies = append(sum.Anomalies, AdjAnomaly{Code: code, Date: rs[i].date, Kind: "pre_close_gt_prev_close",
							PrevClose: prevClose, PreClose: pre, Ratio: g1Round(r, 6), Action: "applied_as_pct_chg_basis"})
						sum.AnomalyTotal++
					}
					if firstEvent == "" || rs[i].date < firstEvent {
						firstEvent = rs[i].date
					}
					if rs[i].date > lastEvent {
						lastEvent = rs[i].date
					}
				}
			}
			verified[i] = cumVerified
		}
		if hasEvent {
			sum.EventCodes++
		}
		lastAdj := adj[n-1]
		if lastAdj > sum.MaxAdj {
			sum.MaxAdj = lastAdj
		}
		for i := 0; i < n; i++ {
			a8 := g1Round(adj[i], 8)
			ver := 0
			if verified[i] {
				ver = 1
			}
			if _, err := stAdj.ExecContext(ctx, code, rs[i].date, a8, G1AdjMethod, baseDate, G1AdjSource, ver, nowStr); err != nil {
				return fmt.Errorf("insert adj %s %s: %w", code, rs[i].date, err)
			}
			sum.AdjRows++
			if a8 != 1.0 {
				if _, err := stUpd.ExecContext(ctx, a8, code, rs[i].date); err != nil {
					return fmt.Errorf("update bar adj %s %s: %w", code, rs[i].date, err)
				}
				sum.BarUpdates++
			}
			if opt.WriteQFQ {
				qf := 1.0
				if lastAdj > 0 && adj[i] > 0 {
					qf = adj[i] / lastAdj
				}
				qOpen, qHigh, qLow, qClose, qVol := rs[i].open, rs[i].high, rs[i].low, rs[i].close, rs[i].volume
				if qf != 1.0 && qf > 0 {
					qOpen, qHigh, qLow, qClose = qOpen*qf, qHigh*qf, qLow*qf, qClose*qf
					qVol = qVol / qf
				}
				if _, err := stQfq.ExecContext(ctx, code, rs[i].date, qOpen, qHigh, qLow, qClose, qVol, rs[i].amount, G1QFQAsOf, G1AdjSource, nowStr); err != nil {
					return fmt.Errorf("insert qfq %s %s: %w", code, rs[i].date, err)
				}
				sum.QFQRows++
			}
			if i > 0 {
				prevClose := rs[i-1].close
				if prevClose > 0 && rs[i].close > 0 {
					adjRet := (rs[i].close*adj[i])/(prevClose*adj[i-1]) - 1
					diff := math.Abs(adjRet*100 - rs[i].pct)
					if diff > sum.MaxReturnDiff {
						sum.MaxReturnDiff = diff
					}
					if diff > 0.05 {
						sum.ReturnDiffOver++
					}
				}
			}
		}
		return nil
	}

	for rowsQ.Next() {
		var code, date string
		var open, high, low, closePx, pre, volume, amount, pct float64
		if err := rowsQ.Scan(&code, &date, &open, &high, &low, &closePx, &pre, &volume, &amount, &pct); err != nil {
			return fail(fmt.Errorf("build-adj: scan: %w", err))
		}
		if code != curCode {
			if curCode != "" {
				if err := processCode(curCode, buf); err != nil {
					return fail(err)
				}
				if codeCount%500 == 0 {
					progress(fmt.Sprintf("[adj] codes=%d bars=%d events=%d em_unmatched=%d", codeCount, sum.Bars, sum.Events, sum.EMUnmatched))
					if err := commit(); err != nil {
						return fail(err)
					}
				}
			}
			curCode = code
			buf = buf[:0]
			codeCount++
		}
		buf = append(buf, g1BarRow{date: date, open: open, high: high, low: low, close: closePx, pre: pre, volume: volume, amount: amount, pct: pct})
		sum.Bars++
	}
	if err := rowsQ.Err(); err != nil {
		return fail(fmt.Errorf("build-adj: rows: %w", err))
	}
	if curCode != "" {
		if err := processCode(curCode, buf); err != nil {
			return fail(err)
		}
	}
	if err := commit(); err != nil {
		return fail(fmt.Errorf("build-adj: commit: %w", err))
	}
	sum.Codes = codeCount
	sum.FirstEvent, sum.LastEvent = firstEvent, lastEvent
	// EM-only 事件对账：东财有 ex_date 但 raw pre_close 未体现（停牌无 bar / pre_close 约等于 prev_close / 其他）。
	for k := range emKeys {
		if derived[k] {
			continue
		}
		sum.EMOnly++
		parts := strings.SplitN(k, "|", 2)
		if len(parts) != 2 {
			continue
		}
		var one int
		_ = opt.DB.SQL.QueryRowContext(ctx, `SELECT 1 FROM mkt_daily_bar WHERE code=? AND date=?`, parts[0], parts[1]).Scan(&one)
		if one == 1 {
			sum.EMOnlyWithBar++
			if len(sum.EMOnlyWithBarEx) < 60 {
				sum.EMOnlyWithBarEx = append(sum.EMOnlyWithBarEx, k)
			}
		} else {
			sum.EMOnlyNoBar++
		}
	}
	sum.UnmatchedTotal = len(sum.Unmatched)
	sum.ElapsedMS = time.Since(startT).Milliseconds()
	return sum, nil
}
