package researchdata

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// SnapshotData 是从只读备份快照读出的股票清单与核心池。
type SnapshotData struct {
	Info       SnapshotInfo `json:"info"`
	Securities []Security   `json:"-"`
	CorePool   []string     `json:"core_pool"`
	Excluded   []string     `json:"excluded_list,omitempty"`
}

// ClassifyCode 按代码前缀判断是否 A 股（sh60x/68x、sz00x/30x、bj 全量）并给出板块与涨跌停幅度。
// 非股票代码（指数 sh000xxx/sz399xxx/bj899xxx、基金/债券等）返回 ok=false。
func ClassifyCode(raw string) (code, code6, exchange, board string, limitPct float64, ok bool) {
	c := strings.ToLower(strings.TrimSpace(raw))
	if len(c) != 8 {
		return "", "", "", "", 0, false
	}
	ex, num := c[:2], c[2:]
	for _, r := range num {
		if r < '0' || r > '9' {
			return "", "", "", "", 0, false
		}
	}
	switch ex {
	case "sh":
		switch {
		case strings.HasPrefix(num, "60"):
			return c, num, ex, "main", 0.10, true
		case strings.HasPrefix(num, "68"):
			return c, num, ex, "star", 0.20, true
		}
	case "sz":
		switch {
		case strings.HasPrefix(num, "00"):
			return c, num, ex, "main", 0.10, true
		case strings.HasPrefix(num, "30"):
			// 含创业板 300/301/302...（如 sz302132 中航成飞）
			return c, num, ex, "gem", 0.20, true
		}
	case "bj":
		// 北交所股票：43/83/87/92 等；899xxx 为北证指数（如 bj899050），排除。
		if strings.HasPrefix(num, "899") {
			return c, num, ex, "", 0, false
		}
		switch num[0] {
		case '4', '8', '9':
			return c, num, ex, "bse", 0.30, true
		}
	}
	return c, num, ex, "", 0, false
}

// IsSTName 按证券简称判断 ST/*ST/退市整理（仅当前名称口径；历史 ST 待公司行为/公告阶段）。
func IsSTName(name string) bool {
	u := strings.ToUpper(strings.TrimSpace(name))
	u = strings.ReplaceAll(u, " ", "")
	return strings.HasPrefix(u, "ST") || strings.HasPrefix(u, "*ST") ||
		strings.HasPrefix(u, "SST") || strings.HasPrefix(u, "S*ST") || strings.Contains(name, "退")
}

// SecurityLimitPct 按板块返回涨跌停幅度（小数）。
//
// 实测口径（2026-12-16，证据 reports/g1/st_rule_audit.json）：本数据集主板 ST/*ST 实际按 10% 涨跌停交易
// （12-16 快照 12 只 ST 收于 -10% 跌停价、2 只 +10% 涨停；*ST华鹏最低 4.35 低于 5% 限价 4.39；
// 3 年主板 ST 10% 限价命中 2,331/1,241 次）。故主板统一 10%（含 ST）：ST 仅作 is_st 标记/名称口径，
// 不缩窄价格带；创业板/科创板 20%（含 ST）、北交所 30%。isST 保留以兼容调用签名，不再改变结果。
// 历史口径（主板 ST 5%）于 task-22 修正（原规则导致 12-16 11 行 ST 涨跌停/炸板标记误标）。
func SecurityLimitPct(board string, isST bool) float64 {
	_ = isST
	switch board {
	case "gem", "star":
		return 0.20
	case "bse":
		return 0.30
	default:
		return 0.10
	}
}

// ReadSnapshot 只读打开备份快照（SQLite mode=ro&immutable=1），读取最新 market_snapshots 的股票清单与 stock_meta 核心池。
func ReadSnapshot(path string) (*SnapshotData, error) {
	abs := path
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("read snapshot %s: %w", path, err)
	}
	sum := sha256.Sum256(raw)
	db, err := OpenReadOnlySnapshot(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	var latest string
	if err := db.QueryRow(`SELECT COALESCE(MAX(trade_date),'') FROM market_daily`).Scan(&latest); err != nil {
		return nil, fmt.Errorf("snapshot latest date: %w", err)
	}
	if latest == "" {
		return nil, fmt.Errorf("snapshot: market_snapshots 为空")
	}
	rows, err := db.Query(`SELECT code, name FROM market_daily WHERE trade_date=? ORDER BY code`, latest)
	if err != nil {
		return nil, fmt.Errorf("snapshot rows: %w", err)
	}
	defer rows.Close()
	secs := make([]Security, 0, 6000)
	excluded := make([]string, 0)
	byBoard := map[string]int{}
	for rows.Next() {
		var code, name string
		if err := rows.Scan(&code, &name); err != nil {
			return nil, err
		}
		c, c6, ex, board, _, ok := ClassifyCode(code)
		if !ok {
			excluded = append(excluded, code)
			continue
		}
		isST := IsSTName(name)
		secs = append(secs, Security{
			Code: c, Code6: c6, Exchange: ex, Board: board, Name: name,
			IsST: isST, LimitPct: SecurityLimitPct(board, isST),
			Source: "snapshot:market_snapshots@" + latest,
		})
		byBoard[board]++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(secs, func(i, j int) bool { return secs[i].Code < secs[j].Code })

	// 核心池：快照库中 stock_meta（15 只），仅用于 pilot 分层抽取，不写入研究主数据。
	core := make([]string, 0, 20)
	if cr, err := db.Query(`SELECT code FROM stock_meta ORDER BY code`); err == nil {
		for cr.Next() {
			var c string
			if cr.Scan(&c) == nil {
				core = append(core, strings.ToLower(strings.TrimSpace(c)))
			}
		}
		cr.Close()
	}

	info := SnapshotInfo{
		Path: path, SHA256: hex.EncodeToString(sum[:]), Bytes: int64(len(raw)),
		AsOfDate: latest, TotalRows: len(secs) + len(excluded), Kept: len(secs),
		Excluded: len(excluded), CorePool: len(core),
	}
	return &SnapshotData{Info: info, Securities: secs, CorePool: core, Excluded: excluded}, nil
}

// SeedSecurities 把快照股票清单幂等写入 mkt_security，并记录 data_ingest_run。
func SeedSecurities(ctx context.Context, db *DB, snap *SnapshotData, now time.Time) (SeedSummary, error) {
	if snap == nil {
		return SeedSummary{}, fmt.Errorf("seed: nil snapshot")
	}
	runID := "seed-" + snap.Info.AsOfDate + "-snapshot"
	ts := now.Format("2006-01-02 15:04:05")
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return SeedSummary{}, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_security
		(code,code6,exchange,board,name,list_date,delist_date,status,is_st,total_shares,float_shares,industry,region,concepts_json,limit_pct,source,updated_at)
		VALUES(?,?,?,?,?,'','','listed',?,0,0,'','','[]',?,?,?)
		ON CONFLICT(code) DO UPDATE SET
			code6=excluded.code6, exchange=excluded.exchange, board=excluded.board,
			name=excluded.name, is_st=excluded.is_st, limit_pct=excluded.limit_pct,
			source=excluded.source, updated_at=excluded.updated_at`)
	if err != nil {
		return SeedSummary{}, err
	}
	defer stmt.Close()
	byBoard := map[string]int{}
	stCount := 0
	for _, s := range snap.Securities {
		if _, err := stmt.ExecContext(ctx, s.Code, s.Code6, s.Exchange, s.Board, s.Name, boolInt(s.IsST), s.LimitPct, s.Source, ts); err != nil {
			return SeedSummary{}, fmt.Errorf("seed %s: %w", s.Code, err)
		}
		byBoard[s.Board]++
		if s.IsST {
			stCount++
		}
	}
	params, _ := json.Marshal(map[string]any{
		"snapshot_sha256": snap.Info.SHA256, "snapshot_bytes": snap.Info.Bytes,
		"snapshot_date": snap.Info.AsOfDate, "kept": snap.Info.Kept, "excluded": snap.Info.Excluded,
	})
	_, err = tx.ExecContext(ctx, `INSERT INTO data_ingest_run(run_id,dataset,source,mode,params_json,started_at,finished_at,status,rows_ok,rows_fail,error)
		VALUES(?,?,?,?,?,?,?,?,?,0,'')
		ON CONFLICT(run_id) DO UPDATE SET finished_at=excluded.finished_at, status='ok', rows_ok=excluded.rows_ok, params_json=excluded.params_json`,
		runID, "security", "snapshot", "backfill", string(params), ts, ts, "ok", len(snap.Securities))
	if err != nil {
		return SeedSummary{}, err
	}
	if err := tx.Commit(); err != nil {
		return SeedSummary{}, err
	}
	return SeedSummary{
		SnapshotDate: snap.Info.AsOfDate, SnapshotSHA: snap.Info.SHA256,
		Total: snap.Info.TotalRows, Kept: len(snap.Securities), Excluded: len(snap.Excluded),
		ByBoard: byBoard, ST: stCount, CorePool: len(snap.CorePool),
		ExcludedList: snap.Excluded, RunID: runID,
	}, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
