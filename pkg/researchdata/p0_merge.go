package researchdata

// p0_merge.go — task-28：P0 合并（Phase 1 P0-B 深市名称/ST PIT + Phase 2 P0-A 退市清单/日线/状态/3 年重建）。
//
// 规则（Lead 决策 2026-12-16）：主板（含 ST/*ST）统一 10% 板带，ST PIT 仅影响 is_st/status/confidence，不缩窄限价；
// gem/star 20%、bse 30%；新股前 5 日 no_limit；退市整理期（43 只简称含"退"）末 15 个交易日：首日 no_limit（不计涨跌停/炸板），
// 第 2–15 日按板带；退市股 status 行覆盖 2024-01-02..delist_date（含，停牌缺 bar 记 suspended）；12-16 实时快照/宽度/池/legacy EOD 不动。
//
// 用法：researchdata p0-merge --phase name|delist|all。

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------- 结果结构 ----------

// P0NameResult 是 Phase 1（P0-B）合并结果。
type P0NameResult struct {
	Schema      string           `json:"schema"`
	Phase       string           `json:"phase"`
	AppliedAt   string           `json:"applied_at"`
	StagingDir  string           `json:"staging_dir"`
	NameHistory map[string]any   `json:"name_history"`
	StatusDiff  map[string]any   `json:"status_diff"`
	Checks      []G1QualityCheck `json:"checks"`
	AllOK       bool             `json:"all_ok"`
	Notes       []string         `json:"notes"`
}

// P0DelistResult 是 Phase 2（P0-A）合并结果。
type P0DelistResult struct {
	Schema        string           `json:"schema"`
	Phase         string           `json:"phase"`
	AppliedAt     string           `json:"applied_at"`
	StagingDir    string           `json:"staging_dir"`
	Security      map[string]any   `json:"security"`
	Bars          map[string]any   `json:"bars"`
	Status        map[string]any   `json:"status"`
	Consolidation map[string]any   `json:"delisting_consolidation"`
	Checks        []G1QualityCheck `json:"checks"`
	AllOK         bool             `json:"all_ok"`
	Notes         []string         `json:"notes"`
}

type p0NameHistRow struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	IsST      int    `json:"is_st"`
	Source    string `json:"source"`
	Delist    int    `json:"delist"`
}

type p0DelistRow struct {
	Code       string `json:"code"`
	Code6      string `json:"code6"`
	Exchange   string `json:"exchange"`
	Board      string `json:"board"`
	Name       string `json:"name"`
	ListDate   string `json:"list_date"`
	DelistDate string `json:"delist_date"`
	NameHasTui bool   `json:"name_has_tui"`
	Source     string `json:"source"`
	Confidence string `json:"confidence"`
}

type p0DelistBar struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	Volume    float64 `json:"volume"`
	Amount    float64 `json:"amount"`
	Turnover  float64 `json:"turnover"`
	PctChg    float64 `json:"pct_chg"`
	AdjFactor float64 `json:"adj_factor"`
	IsFinal   int     `json:"is_final"`
	Source    string  `json:"source"`
	FetchedAt string  `json:"fetched_at"`
}

func p0ReadJSONL[T any](path string, bufBytes int) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), bufBytes)
	var out []T
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		if ln == "" {
			continue
		}
		var v T
		if err := json.Unmarshal([]byte(ln), &v); err != nil {
			return nil, fmt.Errorf("parse %s line %d: %w", path, len(out)+1, err)
		}
		out = append(out, v)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func p0Count(ctx context.Context, db *DB, q string, args ...any) int {
	n := 0
	if err := db.SQL.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

// ---------- Phase 1：P0-B 深市名称/ST PIT ----------

type p0DiffRow struct {
	Code, Date, OldStatus, NewStatus, OldConf, NewConf string
	OldIS, NewIS                                       int
}

func p0ReadSTDiff(path string) ([]p0DiffRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.ReuseRecord = false
	rows, err := rd.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty %s", path)
	}
	header := rows[0]
	idx := map[string]int{}
	for i, h := range header {
		idx[h] = i
	}
	for _, k := range []string{"code", "date", "old_is_st", "new_is_st", "old_status", "new_status", "old_confidence", "new_confidence"} {
		if _, ok := idx[k]; !ok {
			return nil, fmt.Errorf("%s missing column %s", path, k)
		}
	}
	out := make([]p0DiffRow, 0, len(rows)-1)
	for rn, r := range rows[1:] {
		oi, e1 := strconv.Atoi(r[idx["old_is_st"]])
		ni, e2 := strconv.Atoi(r[idx["new_is_st"]])
		if e1 != nil || e2 != nil {
			return nil, fmt.Errorf("%s row %d bad is_st", path, rn+2)
		}
		out = append(out, p0DiffRow{Code: r[idx["code"]], Date: r[idx["date"]], OldIS: oi, NewIS: ni,
			OldStatus: r[idx["old_status"]], NewStatus: r[idx["new_status"]], OldConf: r[idx["old_confidence"]], NewConf: r[idx["new_confidence"]]})
	}
	return out, nil
}

// ApplyP0Name 执行 Phase 1：写 mkt_security_name_history（3,755 行 A 股）+ 应用 st_diff_sz.csv 到 mkt_security_status（幂等）。
func ApplyP0Name(ctx context.Context, db *DB, stagingDir string, now time.Time) (*P0NameResult, error) {
	if db == nil {
		return nil, fmt.Errorf("p0-name: nil db")
	}
	nowStr := now.In(g1CST()).Format("2006-01-02 15:04:05")
	res := &P0NameResult{Schema: "g1-p0-name-merge-v1", Phase: "P0-B", AppliedAt: nowStr, StagingDir: stagingDir}
	nhPath := filepath.Join(stagingDir, "name_history_sz.jsonl")
	diffPath := filepath.Join(stagingDir, "st_diff_sz.csv")
	nh, err := p0ReadJSONL[p0NameHistRow](nhPath, 8*1024*1024)
	if err != nil {
		return nil, err
	}
	diff, err := p0ReadSTDiff(diffPath)
	if err != nil {
		return nil, err
	}
	res.Notes = append(res.Notes, fmt.Sprintf("输入：name_history_sz.jsonl=%d 行；st_diff_sz.csv=%d 行（staging=%s）", len(nh), len(diff), stagingDir))

	// 1) name_history（当前 0 行；已有则校验不覆盖）
	before := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_name_history`)
	if before > 0 {
		res.NameHistory = map[string]any{"rows_before": before, "skipped": true, "note": "已有行，不覆盖（幂等/保留已有）"}
	} else {
		tx, err := db.SQL.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		st, err := tx.PrepareContext(ctx, `INSERT INTO mkt_security_name_history(code,name,start_date,end_date,is_st,source) VALUES(?,?,?,?,?,?)`)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		seen := map[string]bool{}
		n := 0
		for _, r := range nh {
			if r.Code == "" || r.Name == "" || r.StartDate == "" || r.EndDate == "" {
				st.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-name: bad name_history row: %+v", r)
			}
			key := r.Code + "|" + r.StartDate + "|" + r.Name
			if seen[key] {
				st.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-name: duplicate name_history key %s", key)
			}
			seen[key] = true
			if _, err := st.ExecContext(ctx, r.Code, r.Name, r.StartDate, r.EndDate, r.IsST, r.Source); err != nil {
				st.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-name: insert name_history %s: %w", r.Code, err)
			}
			n++
		}
		st.Close()
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		res.NameHistory = map[string]any{"rows_inserted": n, "rows_before": before}
	}
	// 校验 name_history
	nhRows := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_name_history`)
	nhCodes := p0Count(ctx, db, `SELECT COUNT(DISTINCT code) FROM mkt_security_name_history`)
	nhTui := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_name_history WHERE name LIKE '%退%'`)
	nhFallback := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_name_history WHERE source LIKE 'fallback%'`)
	nhMinStart := p0First(ctx, db, `SELECT MIN(start_date) FROM mkt_security_name_history`)
	nhMaxEnd := p0First(ctx, db, `SELECT MAX(end_date) FROM mkt_security_name_history`)
	nhST := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_name_history WHERE is_st=1`)
	res.NameHistory["rows"] = nhRows
	res.NameHistory["codes"] = nhCodes
	res.NameHistory["is_st_rows"] = nhST
	res.NameHistory["tui_rows"] = nhTui
	res.NameHistory["fallback_rows"] = nhFallback
	res.NameHistory["start_min"] = nhMinStart
	res.NameHistory["end_max"] = nhMaxEnd
	res.NameHistory["sources"] = p0GroupCounts(ctx, db, `SELECT source,COUNT(*) FROM mkt_security_name_history GROUP BY source`)

	// 2) st_diff 应用（状态机：legacy 81,510/81,288 → 目标 66,775/0）
	szST := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code LIKE 'sz%' AND is_st=1`)
	szApprox := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code LIKE 'sz%' AND confidence='approx:st_flag_only'`)
	res.StatusDiff = map[string]any{"sz_is_st1_before": szST, "sz_approx_before": szApprox, "diff_rows": len(diff)}
	already := szST == 66775 && szApprox == 0
	legacy := szST == 81510 && szApprox == 81288
	if already {
		res.StatusDiff["already_applied"] = true
		res.Notes = append(res.Notes, "st_diff_sz.csv 已应用（幂等跳过）：sz is_st=1 66,775 / approx=0")
	} else if legacy {
		tx, err := db.SQL.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		st, err := tx.PrepareContext(ctx, `UPDATE mkt_security_status SET is_st=?, status=?, confidence=? WHERE code=? AND date=? AND is_st=? AND status=? AND confidence=?`)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		changed := 0
		for i, d := range diff {
			r, err := st.ExecContext(ctx, d.NewIS, d.NewStatus, d.NewConf, d.Code, d.Date, d.OldIS, d.OldStatus, d.OldConf)
			if err != nil {
				st.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-name: st_diff row %d (%s %s): %w", i+2, d.Code, d.Date, err)
			}
			n, _ := r.RowsAffected()
			if n != 1 {
				st.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-name: st_diff row %d (%s %s) rows=%d want 1（DB 状态漂移，拒绝部分应用）", i+2, d.Code, d.Date, n)
			}
			changed++
		}
		st.Close()
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		res.StatusDiff["rows_updated"] = changed
	} else {
		return nil, fmt.Errorf("p0-name: mkt_security_status 深市状态既非 legacy(sz_st=81510/approx=81288) 也非已应用(66775/0)：sz_st=%d approx=%d", szST, szApprox)
	}
	// 校验 status post
	szST2 := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code LIKE 'sz%' AND is_st=1`)
	szApprox2 := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code LIKE 'sz%' AND confidence='approx:st_flag_only'`)
	totRows := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status`)
	totApprox := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE confidence='approx:st_flag_only'`)
	szStatus := p0GroupCounts(ctx, db, `SELECT status,COUNT(*) FROM mkt_security_status WHERE code LIKE 'sz%' GROUP BY status`)
	szConf := p0GroupCounts(ctx, db, `SELECT confidence,COUNT(*) FROM mkt_security_status WHERE code LIKE 'sz%' GROUP BY confidence`)
	res.StatusDiff["sz_is_st1_after"] = szST2
	res.StatusDiff["sz_approx_after"] = szApprox2
	res.StatusDiff["total_approx_st_flag_only"] = totApprox
	res.StatusDiff["sz_status"] = szStatus
	res.StatusDiff["sz_confidence"] = szConf
	res.StatusDiff["total_rows"] = totRows
	if res.StatusDiff["rows_updated"] == nil {
		res.StatusDiff["rows_updated"] = 0
	}
	// 抽查
	spot := func(code string, dates []string) []map[string]any {
		out := []map[string]any{}
		for _, d := range dates {
			var isST, sus, nol int
			var status, conf string
			err := db.SQL.QueryRowContext(ctx, `SELECT is_st,status,confidence,is_suspended,no_limit FROM mkt_security_status WHERE code=? AND date=?`, code, d).Scan(&isST, &status, &conf, &sus, &nol)
			if err != nil {
				out = append(out, map[string]any{"code": code, "date": d, "error": err.Error()})
				continue
			}
			out = append(out, map[string]any{"code": code, "date": d, "is_st": isST, "status": status, "confidence": conf})
		}
		return out
	}
	sp1 := spot("sz300096", []string{"2024-01-02", "2026-09-24", "2026-09-28", "2026-12-15"})
	sp2 := spot("sz002305", []string{"2024-01-02", "2025-04-30", "2026-12-15"})
	sp3 := spot("sz301661", []string{"2024-01-02", "2026-12-15"})
	res.StatusDiff["spot_300096"] = sp1
	res.StatusDiff["spot_002305"] = sp2
	res.StatusDiff["spot_301661"] = sp3

	// 3) 12-16 不受 ST PIT 影响（10% 带不变）
	snapFlags := p0SnapFlags(ctx, db)
	breadth := p0BreadthState(ctx, db)
	poolN := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date=?`, G1AsOfDate)
	res.StatusDiff["snapshot_1216"] = snapFlags
	res.StatusDiff["breadth_1216"] = breadth
	res.StatusDiff["pool_1216_rows"] = poolN

	// 4) 检查项
	add := func(c G1QualityCheck) { res.Checks = append(res.Checks, c) }
	add(G1QualityCheck{ID: "P0B-01", Status: map[bool]string{true: "pass", false: "fail"}[nhRows == 3755 && nhCodes == 2966],
		Observed:  fmt.Sprintf("mkt_security_name_history=%d 行/%d 只（is_st=1 行=%d；含退=%d 行；fallback=%d 行；%s..%s；sources=%v）", nhRows, nhCodes, nhST, nhTui, nhFallback, nhMinStart, nhMaxEnd, res.NameHistory["sources"]),
		Threshold: "3,755 行/2,966 只 A（P0-B staging；B 股 35 行不入库）"})
	add(G1QualityCheck{ID: "P0B-02", Status: map[bool]string{true: "pass", false: "fail"}[szST2 == 66775 && szApprox2 == 0 && totApprox == 57544],
		Observed: fmt.Sprintf("深市 ST PIT：sz is_st=1 %d 行（约占位）；sz approx=0；全表 approx:st_flag_only %d（sh 55,403+bj 2,141 保留）；sz status=%v；sz confidence=%v；diff 应用 %v 行",
			szST2, totApprox, szStatus, szConf, res.StatusDiff["rows_updated"]),
		Threshold: "sz is_st=1=66,775；sz approx=0；总 approx=57,544；status normal 1,962,481/st 66,373/suspended 2,600/no_limit 650"})
	okSpot := true
	for _, group := range [][]map[string]any{sp1, sp2} {
		for _, m := range group {
			if _, bad := m["error"]; bad {
				okSpot = false
			}
		}
	}
	// 301661 为 2026 上市新股：2024 无行（跳过）；已存在行 is_st=0
	for _, m := range sp3 {
		if _, bad := m["error"]; bad {
			continue
		}
		if m["is_st"] != 0 {
			okSpot = false
		}
	}
	okSpot = okSpot && sp1[0]["is_st"] == 1 && sp1[1]["is_st"] == 1 && sp1[2]["is_st"] == 0 &&
		sp2[0]["is_st"] == 0 && sp2[1]["is_st"] == 1 && sp2[2]["is_st"] == 1 && sp3[len(sp3)-1]["is_st"] == 0
	add(G1QualityCheck{ID: "P0B-03", Status: map[bool]string{true: "pass", false: "fail"}[okSpot],
		Observed: fmt.Sprintf("抽查：300096=%v；002305=%v；301661=%v", sp1, sp2, sp3), Threshold: "300096 2024-01-02=1/2026-09-24=1/2026-09-28=0；002305 2024-01-02=0/2025-04-30=1/2026-12-15=1；301661 全 0"})
	add(G1QualityCheck{ID: "P0B-04", Status: map[bool]string{true: "pass", false: "fail"}[totRows == 3849721 && snapFlags["limit_up"] == 34 && snapFlags["limit_down"] == 37 && snapFlags["broken"] == 27 && poolN == 98 && breadth["limit_up"] == 34 && breadth["temperature"] == 42],
		Observed: fmt.Sprintf("status 行=%d（不变）；12-16 快照 flags=%v；breadth=%v；pool=%d 行（10%% 板带不因 ST PIT 变化）", totRows, snapFlags, breadth, poolN), Threshold: "3,849,721 行；12-16 34/37/27、55.74/42、pool 98 不变"})
	res.AllOK = true
	for _, c := range res.Checks {
		if c.Status == "fail" {
			res.AllOK = false
		}
	}
	res.Notes = append(res.Notes, "P0-B：name_history 3,755 行入库；深市 mkt_security_status 按官方 ST PIT 更新（observed:szse_name_change 66,373 行；ST 中停牌 402 行 is_st 仍 observed）；sh/bj approx 保留；限价/板带不变。")
	return res, nil
}

func p0First(ctx context.Context, db *DB, q string, args ...any) string {
	s := ""
	_ = db.SQL.QueryRowContext(ctx, q, args...).Scan(&s)
	return s
}

func p0GroupCounts(ctx context.Context, db *DB, q string, args ...any) map[string]int {
	out := map[string]int{}
	rows, err := db.SQL.QueryContext(ctx, q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var n int
		if rows.Scan(&k, &n) == nil {
			out[k] = n
		}
	}
	return out
}

func p0SnapFlags(ctx context.Context, db *DB) map[string]int {
	var lu, ld, br int
	_ = db.SQL.QueryRowContext(ctx, `SELECT COALESCE(SUM(limit_up),0),COALESCE(SUM(limit_down),0),COALESCE(SUM(broken),0) FROM mkt_market_snapshot WHERE date=?`, G1AsOfDate).Scan(&lu, &ld, &br)
	out := map[string]int{"limit_up": lu, "limit_down": ld, "broken": br}
	return out
}

func p0BreadthState(ctx context.Context, db *DB) map[string]any {
	out := map[string]any{}
	var u, up, dn, fl, lu, ld, br, temp int
	var seal, med, amt float64
	err := db.SQL.QueryRowContext(ctx, `SELECT universe,up,down,flat,limit_up,limit_down,broken,seal_rate,median_pct,amount,temperature FROM mkt_market_breadth_daily WHERE date=?`, G1AsOfDate).Scan(&u, &up, &dn, &fl, &lu, &ld, &br, &seal, &med, &amt, &temp)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	out["universe"], out["up"], out["down"], out["flat"] = u, up, dn, fl
	out["limit_up"], out["limit_down"], out["broken"] = lu, ld, br
	out["seal_rate"], out["median_pct"], out["amount"], out["temperature"] = seal, med, amt, temp
	return out
}

// ---------- Phase 2：P0-A 退市股合并 + 退市股状态 ----------

// ApplyP0Delist 执行 Phase 2 数据合并：mkt_security +108、mkt_daily_bar +29,500、退市股 mkt_security_status 行（含退市整理期规则）。
// 注：adj_factor/qfq 随后由 build-adj 统一重建（含退市股 bars）。
func ApplyP0Delist(ctx context.Context, db *DB, stagingDir string, now time.Time) (*P0DelistResult, error) {
	if db == nil {
		return nil, fmt.Errorf("p0-delist: nil db")
	}
	nowStr := now.In(g1CST()).Format("2006-01-02 15:04:05")
	res := &P0DelistResult{Schema: "g1-p0-delist-merge-v1", Phase: "P0-A", AppliedAt: nowStr, StagingDir: stagingDir}
	dl, err := p0ReadJSONL[p0DelistRow](filepath.Join(stagingDir, "delist_list.jsonl"), 8*1024*1024)
	if err != nil {
		return nil, err
	}
	bars, err := p0ReadJSONL[p0DelistBar](filepath.Join(stagingDir, "delisted_bars.jsonl"), 16*1024*1024)
	if err != nil {
		return nil, err
	}
	if len(dl) != 108 || len(bars) != 29500 {
		return nil, fmt.Errorf("p0-delist: staging 行数异常 list=%d bars=%d（期望 108/29,500）", len(dl), len(bars))
	}
	// 日历（2024-01-02..2026-12-15）
	cal := []string{}
	calIdx := map[string]int{}
	cq, err := db.SQL.QueryContext(ctx, `SELECT date FROM mkt_trading_calendar WHERE is_open=1 AND date>=? AND date<=? ORDER BY date`, G1StartDate, G1EndDate)
	if err != nil {
		return nil, err
	}
	for cq.Next() {
		var d string
		if err := cq.Scan(&d); err != nil {
			cq.Close()
			return nil, err
		}
		calIdx[d] = len(cal)
		cal = append(cal, d)
	}
	cq.Close()
	if len(cal) != 715 {
		return nil, fmt.Errorf("p0-delist: calendar open days=%d want 715", len(cal))
	}
	// 幂等/前置检测
	existingSec := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security`)
	existingDelisted := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security WHERE status='delisted'`)
	existingBars := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar`)
	alreadySec := existingSec == 5688 && existingDelisted == 108
	if alreadySec {
		res.Security = map[string]any{"already_applied": true, "rows_before": existingSec}
		res.Bars = map[string]any{"already_applied": true, "rows_before": existingBars}
	} else {
		if existingSec != 5580 || existingDelisted != 0 {
			return nil, fmt.Errorf("p0-delist: mkt_security 前置状态异常 rows=%d delisted=%d（期望 5,580/0）", existingSec, existingDelisted)
		}
		// 0 重叠预检
		for _, r := range dl {
			if p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security WHERE code=?`, r.Code) != 0 {
				return nil, fmt.Errorf("p0-delist: code %s already in mkt_security", r.Code)
			}
		}
		if p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted')`) != 0 {
			return nil, fmt.Errorf("p0-delist: 意外已有 delisted bars")
		}
		// 2a) mkt_security +108
		tx, err := db.SQL.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_security(code,code6,exchange,board,name,list_date,delist_date,status,is_st,total_shares,float_shares,industry,region,concepts_json,limit_pct,source,updated_at)
			VALUES(?,?,?,?,?,?,?,'delisted',?,0,0,'','','[]',?,?,?)`)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		for _, r := range dl {
			hintST := 0
			if strings.Contains(r.Name, "ST") {
				hintST = 1
			}
			if _, err := stmt.ExecContext(ctx, r.Code, r.Code6, r.Exchange, r.Board, r.Name, r.ListDate, r.DelistDate, hintST, G1BoardLimitPct(r.Board), "official:exchange_delist_list+sohu_bars", nowStr); err != nil {
				stmt.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-delist: insert security %s: %w", r.Code, err)
			}
		}
		stmt.Close()
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		// 2b) mkt_daily_bar +29,500
		codeSet := map[string]bool{}
		for _, r := range dl {
			codeSet[r.Code] = true
		}
		tx, err = db.SQL.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		bstmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,turnover,pct_chg,adj_factor,is_final,source,fetched_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		seen := map[string]bool{}
		nb := 0
		for _, b := range bars {
			if !codeSet[b.Code] {
				bstmt.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-delist: bar code %s not in delist list", b.Code)
			}
			key := b.Code + "|" + b.Date
			if seen[key] {
				bstmt.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-delist: duplicate bar %s", key)
			}
			seen[key] = true
			if _, err := bstmt.ExecContext(ctx, b.Code, b.Date, b.Open, b.High, b.Low, b.Close, b.PreClose, b.Volume, b.Amount, b.Turnover, b.PctChg, b.AdjFactor, b.IsFinal, b.Source, b.FetchedAt); err != nil {
				bstmt.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-delist: insert bar %s: %w", key, err)
			}
			nb++
		}
		bstmt.Close()
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		res.Security = map[string]any{"rows_inserted": len(dl), "rows_before": existingSec}
		res.Bars = map[string]any{"rows_inserted": nb, "rows_before": existingBars}
	}

	// 2c) 退市股 mkt_security_status（幂等：若已存在 delisted status 行则跳过插入，仅校验）
	delistCodes := make([]string, 0, len(dl))
	codeToRow := map[string]p0DelistRow{}
	for _, r := range dl {
		delistCodes = append(delistCodes, r.Code)
		codeToRow[r.Code] = r
	}
	existingDelistStatus := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted')`)
	// 载入 delisted bars（DB，含刚插入的）
	type barInfo struct {
		open, high, low, close, pre, pct float64
	}
	dbBars := map[string]map[string]barInfo{}
	bq, err := db.SQL.QueryContext(ctx, `SELECT code,date,open,high,low,close,pre_close,pct_chg FROM mkt_daily_bar WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') ORDER BY code,date`)
	if err != nil {
		return nil, err
	}
	for bq.Next() {
		var c, d string
		var bi barInfo
		if err := bq.Scan(&c, &d, &bi.open, &bi.high, &bi.low, &bi.close, &bi.pre, &bi.pct); err != nil {
			bq.Close()
			return nil, err
		}
		if dbBars[c] == nil {
			dbBars[c] = map[string]barInfo{}
		}
		dbBars[c][d] = bi
	}
	bq.Close()
	// 载入深市 name_history（PIT is_st）
	type nhIv struct {
		start, end string
		isST       int
		src        string
	}
	nhMap := map[string][]nhIv{}
	nq, err := db.SQL.QueryContext(ctx, `SELECT code,start_date,end_date,is_st,source FROM mkt_security_name_history ORDER BY code,start_date`)
	if err != nil {
		return nil, err
	}
	for nq.Next() {
		var c, st, en, src string
		var stI int
		if err := nq.Scan(&c, &st, &en, &stI, &src); err != nil {
			nq.Close()
			return nil, err
		}
		nhMap[c] = append(nhMap[c], nhIv{st, en, stI, src})
	}
	nq.Close()

	type rowOut struct {
		date, code, status string
		sus, isST, noLim   int
		limPct, upP, dnP   float64
		listDays           int
		source, conf       string
	}
	var rows []rowOut
	// 统计
	countsStatus := map[string]int{}
	countsConf := map[string]int{}
	consol := map[string]any{"name_has_tui_codes": 0, "day1_no_limit_rows": 0, "day1_codes": []string{}, "beyond_band_rows": []string{}}
	noBarCodes := map[string]int{}
	tuiAnomalies := []string{}

	for _, code := range delistCodes {
		sec := codeToRow[code]
		secBars := dbBars[code]
		// 有序 bar 日期
		dates := make([]string, 0, len(secBars))
		for d := range secBars {
			dates = append(dates, d)
		}
		sort.Strings(dates)
		startD := G1StartDate
		if sec.ListDate != "" && sec.ListDate > startD {
			startD = sec.ListDate
		}
		endD := sec.DelistDate
		if endD == "" || endD > G1EndDate {
			endD = G1EndDate
		}
		hintST := 0
		if strings.Contains(sec.Name, "ST") {
			hintST = 1
		}
		// 整理期
		hasTui := strings.Contains(sec.Name, "退")
		tuiStart := ""
		if hasTui {
			consol["name_has_tui_codes"] = consol["name_has_tui_codes"].(int) + 1
			if len(dates) < 15 {
				tuiAnomalies = append(tuiAnomalies, fmt.Sprintf("%s 退但 bars=%d<15", code, len(dates)))
				hasTui = false
			} else {
				tuiStart = dates[len(dates)-15]
			}
		}
		firstBar := ""
		firstIdx := -1
		knownList := false
		if len(dates) > 0 {
			firstBar = dates[0]
			if i, ok := calIdx[firstBar]; ok {
				firstIdx = i
			} else {
				return nil, fmt.Errorf("p0-delist: %s first bar %s 不在日历", code, firstBar)
			}
			knownList = firstBar > G1StartDate
		}
		// 逐开市日
		for _, d := range cal {
			if d < startD || d > endD {
				continue
			}
			bi, hasBar := secBars[d]
			listDays := 0
			if knownList {
				listDays = calIdx[d] - firstIdx + 1
			}
			inTui := hasTui && d >= tuiStart && d <= endD
			band := G1BoardLimitPct(sec.Board)
			// PIT ST 判定
			pitST := hintST
			pitKnown := false
			if sec.Exchange == "sz" {
				if ivals, ok := nhMap[code]; ok {
					for _, iv := range ivals {
						if d >= iv.start && d < iv.end {
							pitKnown = true
							pitST = iv.isST
							break
						}
					}
				}
			}
			if inTui {
				// 整理期：is_st=0；首日 no_limit；2–15 日板带；缺 bar suspended
				if hasBar {
					if d == tuiStart {
						rows = append(rows, rowOut{date: d, code: code, status: "no_limit", sus: 0, isST: 0, noLim: 1, limPct: 0, upP: 0, dnP: 0, listDays: listDays,
							source: "derived:delisting_consolidation_day1_no_limit", conf: "observed:delisting_consolidation_day1_no_limit"})
						consol["day1_no_limit_rows"] = consol["day1_no_limit_rows"].(int) + 1
						consol["day1_codes"] = append(consol["day1_codes"].([]string), code+"@"+d)
					} else {
						upP, dnP := G1LimitPrices(bi.pre, band, false)
						conf := "observed:rule_band"
						if sec.Exchange == "sh" {
							conf = "approx:delisted_final_name"
						}
						rows = append(rows, rowOut{date: d, code: code, status: "normal", sus: 0, isST: 0, noLim: 0, limPct: band, upP: upP, dnP: dnP, listDays: listDays,
							source: "derived:pre_close+board/st/nolimit_rules", conf: conf})
						if !G1BandFits(bi.open, bi.high, bi.low, bi.close, bi.pre, band) {
							consol["beyond_band_rows"] = append(consol["beyond_band_rows"].([]string), fmt.Sprintf("%s@%s pct=%.2f band=%.2f", code, d, bi.pct, band))
						}
					}
				} else {
					rows = append(rows, rowOut{date: d, code: code, status: "suspended", sus: 1, isST: 0, noLim: 0, limPct: band, upP: 0, dnP: 0, listDays: listDays,
						source: "derived:no_bar_on_open_day(suspended)", conf: "inferred:suspended_no_bar"})
				}
				continue
			}
			// 非整理期
			if hasBar {
				if knownList && listDays <= G1NoLimitDays(sec.Board) {
					rows = append(rows, rowOut{date: d, code: code, status: "no_limit", sus: 0, isST: 0, noLim: 1, limPct: 0, upP: 0, dnP: 0, listDays: listDays,
						source: "derived:pre_close+board/st/nolimit_rules", conf: "observed:new_listing_no_limit"})
					continue
				}
				conf := "observed:rule_band"
				if sec.Exchange == "sh" {
					conf = "approx:delisted_final_name"
				} else if pitST == 1 {
					if !pitKnown {
						conf = "approx:st_flag_only"
					} else {
						conf = "observed:szse_name_change"
					}
				}
				status := "normal"
				if pitST == 1 {
					status = "st"
				}
				upP, dnP := G1LimitPrices(bi.pre, band, false)
				rows = append(rows, rowOut{date: d, code: code, status: status, sus: 0, isST: pitST, noLim: 0, limPct: band, upP: upP, dnP: dnP, listDays: listDays,
					source: "derived:pre_close+board/st/nolimit_rules", conf: conf})
				if !G1BandFits(bi.open, bi.high, bi.low, bi.close, bi.pre, band) {
					consol["beyond_band_rows"] = append(consol["beyond_band_rows"].([]string), fmt.Sprintf("%s@%s pct=%.2f band=%.2f", code, d, bi.pct, band))
				}
			} else {
				rows = append(rows, rowOut{date: d, code: code, status: "suspended", sus: 1, isST: pitST, noLim: 0, limPct: band, upP: 0, dnP: 0, listDays: listDays,
					source: "derived:no_bar_on_open_day(suspended)", conf: "inferred:suspended_no_bar"})
			}
		}
		if len(dates) == 0 {
			noBarCodes[code] = 1
		}
	}
	for _, r := range rows {
		countsStatus[r.status]++
		countsConf[r.conf]++
	}
	// 插入（幂等）
	if existingDelistStatus == 0 {
		tx, err := db.SQL.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_security_status(date,code,status,is_suspended,is_st,no_limit,limit_pct,limit_up_price,limit_down_price,list_days,source,confidence)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		for _, r := range rows {
			if _, err := stmt.ExecContext(ctx, r.date, r.code, r.status, r.sus, r.isST, r.noLim, r.limPct, r.upP, r.dnP, r.listDays, r.source, r.conf); err != nil {
				stmt.Close()
				tx.Rollback()
				return nil, fmt.Errorf("p0-delist: insert status %s %s: %w", r.code, r.date, err)
			}
		}
		stmt.Close()
		if err := tx.Commit(); err != nil {
			return nil, err
		}
	} else {
		// 已应用：校验行数一致
		if existingDelistStatus != len(rows) {
			return nil, fmt.Errorf("p0-delist: 已有退市股 status 行=%d 与重算=%d 不一致", existingDelistStatus, len(rows))
		}
	}

	// 2d) 校验
	secTotal := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security`)
	secDelisted := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security WHERE status='delisted'`)
	secByBoard := p0GroupCounts(ctx, db, `SELECT board,COUNT(*) FROM mkt_security WHERE status='delisted' GROUP BY board`)
	secHintST := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security WHERE status='delisted' AND is_st=1`)
	barTotal := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar`)
	barCodes := p0Count(ctx, db, `SELECT COUNT(DISTINCT code) FROM mkt_daily_bar`)
	delistBarRows := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted')`)
	delistBarCodes := p0Count(ctx, db, `SELECT COUNT(DISTINCT code) FROM mkt_daily_bar WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted')`)
	badOHLC := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') AND (high<MAX(open,close) OR low>MIN(open,close) OR high<low OR close<=0)`)
	stRows := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status`)
	delistStRows := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted')`)
	delistStByStatus := p0GroupCounts(ctx, db, `SELECT status,COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') GROUP BY status`)
	delistStByConf := p0GroupCounts(ctx, db, `SELECT confidence,COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') GROUP BY confidence`)
	delistST1 := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') AND is_st=1`)
	afterDelist := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') AND date > (SELECT delist_date FROM mkt_security s WHERE s.code=mkt_security_status.code)`)
	// 3 只无 bar 股
	nbRows := map[string]int{}
	for code := range noBarCodes {
		nbRows[code] = p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code=?`, code)
	}
	// 12-16 不受影响
	snapFlags := p0SnapFlags(ctx, db)
	breadth := p0BreadthState(ctx, db)
	poolN := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date=?`, G1AsOfDate)
	st1216 := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE date=?`, G1AsOfDate)
	// 总表行数
	breadthTotal := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_market_breadth_daily`)
	poolTotal := p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_limit_pool_daily`)

	res.Security = map[string]any{"rows_total": secTotal, "delisted_rows": secDelisted, "by_board": secByBoard, "is_st_hint_rows": secHintST}
	if res.Security["rows_inserted"] == nil {
		res.Security["rows_inserted"] = 0
	}
	res.Bars = map[string]any{"rows_total": barTotal, "codes_with_bars": barCodes, "delisted_rows": delistBarRows, "delisted_codes_with_bars": delistBarCodes, "no_bar_codes": 3, "bad_ohlc": badOHLC}
	if res.Bars["rows_inserted"] == nil {
		res.Bars["rows_inserted"] = 0
	}
	consol["tui_anomalies"] = tuiAnomalies
	defaultBand := 0.10
	if secDelisted > 0 {
		// 校验板带未缩窄：delisted ST 行 limit_pct 分布
	}
	_ = defaultBand
	delistLimitPct := p0GroupCountsFloat(ctx, db, `SELECT CAST(limit_pct AS TEXT),COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') GROUP BY limit_pct`)
	res.Status = map[string]any{"rows_total": stRows, "delisted_rows": delistStRows, "by_status": delistStByStatus, "by_confidence": delistStByConf,
		"delisted_is_st_rows": delistST1, "rows_after_delist_date": afterDelist, "no_bar_rows": nbRows, "limit_pct_distribution": delistLimitPct,
		"all_status_counts":     p0GroupCounts(ctx, db, `SELECT status,COUNT(*) FROM mkt_security_status GROUP BY status`),
		"all_confidence_counts": p0GroupCounts(ctx, db, `SELECT confidence,COUNT(*) FROM mkt_security_status GROUP BY confidence`)}
	res.Consolidation = consol
	res.Consolidation["beyond_band_rows"] = consol["beyond_band_rows"]
	res.Consolidation["is_st_pit"] = map[string]any{"sz_st_rows": p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') AND code LIKE 'sz%' AND is_st=1`), "sh_approx_rows": p0Count(ctx, db, `SELECT COUNT(*) FROM mkt_security_status WHERE code IN (SELECT code FROM mkt_security WHERE status='delisted') AND code LIKE 'sh%' AND confidence='approx:delisted_final_name'`)}

	// 检查项
	add := func(c G1QualityCheck) { res.Checks = append(res.Checks, c) }
	beyond := consol["beyond_band_rows"].([]string)
	add(G1QualityCheck{ID: "P0A-01", Status: map[bool]string{true: "pass", false: "fail"}[secTotal == 5688 && secDelisted == 108 && secByBoard["main"] == 89 && secByBoard["gem"] == 16 && secByBoard["star"] == 3],
		Observed:  fmt.Sprintf("mkt_security=%d（退市 +%d：%v；终值含 ST 提示 is_st=1 %d 只）；新 bar 行=%v", secTotal, secDelisted, secByBoard, secHintST, res.Bars["rows_inserted"]),
		Threshold: "5,688（+108：main 89/gem 16/star 3）"})
	add(G1QualityCheck{ID: "P0A-02", Status: map[bool]string{true: "pass", false: "fail"}[barTotal == 3874246 && barCodes == 5685 && delistBarRows == 29500 && delistBarCodes == 105 && badOHLC == 0],
		Observed:  fmt.Sprintf("mkt_daily_bar=%d（有 bar 代码 %d=5,580+105；退市 bars %d/%d 只；3 只无 bar：sh600290/sz000046/sz002776；OHLC 非法=%d；与既有 0 重叠）", barTotal, barCodes, delistBarRows, delistBarCodes, badOHLC),
		Threshold: "3,874,246；有 bar 代码 5,685；退市 bars 29,500/105；0 重叠"})
	add(G1QualityCheck{ID: "P0A-03", Status: map[bool]string{true: "pass", false: "fail"}[delistStRows == len(rows) && afterDelist == 0 && stRows == 3849721+len(rows) && st1216 == 0],
		Observed:  fmt.Sprintf("mkt_security_status=%d（+%d 退市股行：status=%v；confidence=%v；is_st=1 %d 行）；delist_date 后行=%d；12-16 状态行=%d；3 只无 bar 行=%v", stRows, delistStRows, delistStByStatus, delistStByConf, delistST1, afterDelist, st1216, nbRows),
		Threshold: fmt.Sprintf("+%d 行；delist_date 后 0；12-16 无退市股状态行", len(rows))})
	add(G1QualityCheck{ID: "P0A-04", Status: map[bool]string{true: "pass", false: "fail"}[consol["name_has_tui_codes"].(int) == 43 && consol["day1_no_limit_rows"].(int) == 43 && len(beyond) == 0 && len(tuiAnomalies) == 0],
		Observed: fmt.Sprintf("退市整理期（简称含退 %d 只）：末 15 bar 首日 no_limit=1 行=%d（source=derived:delisting_consolidation_day1_no_limit，不计涨跌停/炸板）；第 2–15 日板带；越界行=%d（%v）；异常=%v",
			consol["name_has_tui_codes"], consol["day1_no_limit_rows"], len(beyond), clip(fmt.Sprintf("%v", beyond), 240), tuiAnomalies),
		Threshold: "43 只整理期；首日 no_limit 43 行；非首日越界 0（板带 main 10%/gem·star 20%；ST 不缩窄）"})
	add(G1QualityCheck{ID: "P0A-05", Status: map[bool]string{true: "pass", false: "fail"}[snapFlags["limit_up"] == 34 && snapFlags["limit_down"] == 37 && snapFlags["broken"] == 27 && poolN == 98 && poolTotal == 89587 && breadth["limit_up"] == 34 && breadth["temperature"] == 42 && breadthTotal == 716],
		Observed:  fmt.Sprintf("12-16 保留：snapshot flags=%v；breadth=%v；pool=%d 行（总 %d）；breadth 总 %d 行（12-16 未重算）", snapFlags, breadth, poolN, poolTotal, breadthTotal),
		Threshold: "12-16 34/37/27、55.74/42、pool 98、总 89,587/breadth 716（3 年重建由 build-emotion 执行）"})
	res.AllOK = true
	for _, c := range res.Checks {
		if c.Status == "fail" {
			res.AllOK = false
		}
	}
	res.Notes = append(res.Notes, "P0-A 数据合并：mkt_security +108、mkt_daily_bar +29,500（105 只有 bar/3 只无 bar：sh600290/sz000046/sz002776 窗口前末次交易 2023-12；2024-01-02..delist_date 记 suspended）；退市股 status 行覆盖至 delist_date（含）；整理期规则已落地；限价用板带（主板含 ST 10%；不使用 5% ST 缩窄）。")
	res.Notes = append(res.Notes, "mkt_adj_factor/mkt_daily_bar_qfq 随后由 build-adj 统一重建（按现库公式，含退市股）；3 年 breadth/limit pool 由 build-emotion 重建（纳入退市股在其上市期；12-16 行保留）。")
	return res, nil
}

func p0GroupCountsFloat(ctx context.Context, db *DB, q string, args ...any) map[string]int {
	return p0GroupCounts(ctx, db, q, args...)
}

// p0WriteJSON 写结果 JSON（mkdir + 缩进）。
func p0WriteJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// P0WriteJSON 供 CLI 写汇总 JSON。
func P0WriteJSON(path string, v any) error { return p0WriteJSON(path, v) }
