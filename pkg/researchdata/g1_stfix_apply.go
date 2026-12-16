package researchdata

// g1_stfix_apply.go — task-25：批准重导 12-16 后的确定性补丁（不重抓源、不覆盖 legacy EOD 证据）。
//
// 依据 task-22 影子预览（reports/g1/st_fix_shadow_20261216.json；Lead 独立复算一致）：
//  - 用当前库内 12-16 快照（5,580 行）+ legacy manifest 输入重新执行 ShadowSTFix（只读），要求与已批准 shadow 完全一致；
//  - 单事务应用：mkt_market_snapshot 11 行 flags；mkt_limit_pool_daily 12-16 旧 107 行→修正 98 行
//    （删 11、增 2、board_count 修正 3）；mkt_market_breadth_daily 1 行（34/37/27/55.74/42）；mkt_security 140 行
//    limit_pct 0.05→0.10；追加 data_ingest_run(eod-20261216-stfix, mode=recompute)；不改 data_ingest_part、不改 legacy 证据；
//  - 写 stfix 证据：eod_20261216_stfix_{manifest,quality.md,summary.json,patch.json} + reports/g1/st_fix_applied_20261216.json。
// 幂等：若检测到已应用状态（新值齐全 + run 行存在）直接返回 AlreadyApplied=true，不重复写。

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// STFixApplyResult 是确定性补丁执行结果。
type STFixApplyResult struct {
	Schema          string         `json:"schema"`
	AppliedAt       string         `json:"applied_at"`
	Date            string         `json:"date"`
	AlreadyApplied  bool           `json:"already_applied"`
	Rule            string         `json:"rule"`
	Backup          map[string]any `json:"backup"`
	ShadowSHA256    string         `json:"shadow_sha256"`
	LegacyManSHA    string         `json:"legacy_manifest_sha256"`
	StfixManSHA     string         `json:"stfix_manifest_file_sha256"`
	StfixSumSHA     string         `json:"stfix_summary_sha256"`
	RowsChanged     map[string]int `json:"rows_changed"`
	PreState        map[string]any `json:"pre_state"`
	PostState       map[string]any `json:"post_state"`
	PoolRemoved     []STFixPoolRow `json:"pool_removed"`
	PoolAdded       []STFixPoolRow `json:"pool_added"`
	PoolChanged     []STFixPoolRow `json:"pool_board_count_changed"`
	SecUpdated      int            `json:"sec_limit_pct_updated_rows"`
	RunParams       map[string]any `json:"run_params"`
	Files           map[string]any `json:"files"`
	LegacyPreserved []string       `json:"legacy_preserved"`
	Notes           []string       `json:"notes"`
}

func stfixSHAFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

type stfixRunState struct {
	SnapLU, SnapLD, SnapBR     int
	PoolRows                   int
	PoolCounts                 map[string]int
	BreadthLU, BreadthLD       int
	BreadthBR                  int
	BreadthSeal, BreadthTemp   float64
	BreadthTempInt             int
	SecMainST005, SecMainST010 int
	SecMainSTRows              int
	RunStfixExists             int
	RunLegacyMode              string
	RunLegacyStatus            string
	PartsTotal                 int
}

func stfixQueryState(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, date string) (*stfixRunState, error) {
	st := &stfixRunState{PoolCounts: map[string]int{}}
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(limit_up),0),COALESCE(SUM(limit_down),0),COALESCE(SUM(broken),0) FROM mkt_market_snapshot WHERE date=?`, date).Scan(&st.SnapLU, &st.SnapLD, &st.SnapBR); err != nil {
		return nil, fmt.Errorf("snapshot totals: %w", err)
	}
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date=?`, date).Scan(&st.PoolRows); err != nil {
		return nil, fmt.Errorf("pool rows: %w", err)
	}
	// 一次查询取三类计数。
	row := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN kind='limit_up' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='limit_down' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='broken' THEN 1 ELSE 0 END),0) FROM mkt_limit_pool_daily WHERE date=?`, date)
	var lu, ld, br int
	if err := row.Scan(&lu, &ld, &br); err != nil {
		return nil, fmt.Errorf("pool counts: %w", err)
	}
	st.PoolCounts = map[string]int{"limit_up": lu, "limit_down": ld, "broken": br}
	if err := q.QueryRowContext(ctx, `SELECT limit_up,limit_down,broken,seal_rate,temperature FROM mkt_market_breadth_daily WHERE date=?`, date).Scan(&st.BreadthLU, &st.BreadthLD, &st.BreadthBR, &st.BreadthSeal, &st.BreadthTempInt); err != nil {
		return nil, fmt.Errorf("breadth: %w", err)
	}
	st.BreadthTemp = float64(st.BreadthTempInt)
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN board='main' AND is_st=1 AND ABS(limit_pct-0.05)<1e-9 THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN board='main' AND is_st=1 AND ABS(limit_pct-0.10)<1e-9 THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN board='main' AND is_st=1 THEN 1 ELSE 0 END),0) FROM mkt_security`).Scan(&st.SecMainST005, &st.SecMainST010, &st.SecMainSTRows); err != nil {
		return nil, fmt.Errorf("mkt_security limit distribution: %w", err)
	}
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM data_ingest_run WHERE run_id='eod-20261216-stfix'`).Scan(&st.RunStfixExists)
	_ = q.QueryRowContext(ctx, `SELECT mode,status FROM data_ingest_run WHERE run_id='eod-20261216'`).Scan(&st.RunLegacyMode, &st.RunLegacyStatus)
	_ = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM data_ingest_part WHERE run_id='eod-20261216'`).Scan(&st.PartsTotal)
	return st, nil
}

func (s *stfixRunState) legacy() bool {
	return s.SnapLU == 38 && s.SnapLD == 42 && s.SnapBR == 27 &&
		s.PoolRows == 107 && s.PoolCounts["limit_up"] == 38 && s.PoolCounts["limit_down"] == 42 && s.PoolCounts["broken"] == 27 &&
		s.BreadthLU == 38 && s.BreadthLD == 42 && s.BreadthBR == 27 && s.BreadthSeal == 58.46 && s.BreadthTempInt == 43 &&
		s.SecMainST005 == 140 && s.RunStfixExists == 0
}

func (s *stfixRunState) fixed() bool {
	return s.SnapLU == 34 && s.SnapLD == 37 && s.SnapBR == 27 &&
		s.PoolRows == 98 && s.PoolCounts["limit_up"] == 34 && s.PoolCounts["limit_down"] == 37 && s.PoolCounts["broken"] == 27 &&
		s.BreadthLU == 34 && s.BreadthLD == 37 && s.BreadthBR == 27 && s.BreadthSeal == 55.74 && s.BreadthTempInt == 42 &&
		s.SecMainST010 == 140 && s.SecMainST005 == 0 && s.RunStfixExists == 1
}

func (s *stfixRunState) summary() map[string]any {
	return map[string]any{
		"snapshot_flags":  map[string]int{"limit_up": s.SnapLU, "limit_down": s.SnapLD, "broken": s.SnapBR},
		"limit_pool_rows": s.PoolRows, "limit_pool_counts": s.PoolCounts,
		"breadth":                map[string]any{"limit_up": s.BreadthLU, "limit_down": s.BreadthLD, "broken": s.BreadthBR, "seal_rate": s.BreadthSeal, "temperature": s.BreadthTempInt},
		"mkt_security_main_st":   map[string]int{"limit_pct_005": s.SecMainST005, "limit_pct_010": s.SecMainST010, "rows": s.SecMainSTRows},
		"run_eod_20261216_stfix": s.RunStfixExists, "legacy_run": s.RunLegacyMode + "/" + s.RunLegacyStatus, "legacy_parts": s.PartsTotal,
	}
}

type stfixOldPoolRow struct {
	Date, Code, Kind          string
	BoardCount                int
	FirstLimitAt, LastLimitAt string
	OpenTimes                 int
	Source, ComputedAt        string
}

type stfixSecRow struct {
	Code, Name string
	OldLimit   float64
	OldUpdated string
}

// ApplyEODSTFix 执行经批准的 12-16 ST 10% 确定性补丁（单事务）并写 stfix 证据。幂等：已应用则直接返回。
func ApplyEODSTFix(ctx context.Context, db *DB, date, shadowPath, legacyManifestPath, forwardDir, g1Dir, backupJSONPath string, now time.Time) (*STFixApplyResult, error) {
	if db == nil {
		return nil, fmt.Errorf("rederive-eod-stfix: nil db")
	}
	nowStr := now.In(g1CST()).Format("2006-01-02 15:04:05")
	res := &STFixApplyResult{Schema: "g1-stfix-applied-v1", AppliedAt: nowStr, Date: date,
		Rule:        "主板 ST/*ST 10% 板块带（含 ST 不缩窄带）；gem/star 20%；bse 30%；新股 no_limit 不变",
		RowsChanged: map[string]int{}, Files: map[string]any{}}
	// 1) 输入与指纹
	shadowSHA, err := stfixSHAFile(shadowPath)
	if err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: shadow %s: %w", shadowPath, err)
	}
	res.ShadowSHA256 = shadowSHA
	sb, err := os.ReadFile(shadowPath)
	if err != nil {
		return nil, err
	}
	var approved STFixShadow
	if err := json.Unmarshal(sb, &approved); err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: parse shadow: %w", err)
	}
	legacyManSHA, err := stfixSHAFile(legacyManifestPath)
	if err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: legacy manifest: %w", err)
	}
	res.LegacyManSHA = legacyManSHA
	if backupJSONPath != "" {
		if bb, e := os.ReadFile(backupJSONPath); e == nil {
			var bm map[string]any
			if json.Unmarshal(bb, &bm) == nil {
				res.Backup = bm
			}
		}
	}
	if res.Backup == nil {
		res.Backup = map[string]any{"note": "backup json 未找到；应按任务要求确认 backups/research_pre_stfix_20261216.db 存在"}
	}

	// 2) 当前状态检测（幂等）
	pre, err := stfixQueryState(ctx, db.SQL, date)
	if err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: pre state: %w", err)
	}
	res.PreState = pre.summary()
	if pre.fixed() {
		res.AlreadyApplied = true
		res.PostState = pre.summary()
		res.Notes = []string{"检测到已应用状态（新值齐全 + eod-20261216-stfix run 存在）→ 幂等跳过，不重复写。"}
		// 仍回填已存在的 stfix 文件清单
		for _, name := range []string{"eod_20261216_stfix_manifest.json", "eod_20261216_stfix_summary.json", "eod_20261216_stfix_patch.json", "eod_20261216_stfix_quality.md"} {
			p := filepath.Join(forwardDir, name)
			if sha, e := stfixSHAFile(p); e == nil {
				res.Files[name] = map[string]any{"path": p, "sha256": sha}
			}
		}
		return res, nil
	}
	if !pre.legacy() {
		return nil, fmt.Errorf("rederive-eod-stfix: 当前 12-16 状态既非 legacy 也非已应用 fixed（pre=%v）；拒绝写入", pre.summary())
	}

	// 3) 现场重算 shadow（只读查询）并与已批准 shadow 对比，防漂移
	live, err := ShadowSTFix(ctx, db.SQL, date, legacyManifestPath)
	if err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: live shadow: %w", err)
	}
	if live.Verification["all_ok"] != true {
		return nil, fmt.Errorf("rederive-eod-stfix: live shadow all_ok=false: %v", live.Verification["checks"])
	}
	if err := stfixCompareShadow(&approved, live); err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: shadow drift vs approved preview: %w", err)
	}
	// 4) 采集 pre-state 明细（用于回滚/证据）
	oldSnap := make([]map[string]any, 0, 11)
	for _, d := range live.DiffRows {
		var src, capAt string
		var name string
		var isST int
		if err := db.SQL.QueryRowContext(ctx, `SELECT name,is_st,source,captured_at FROM mkt_market_snapshot WHERE date=? AND code=?`, date, d.Code).Scan(&name, &isST, &src, &capAt); err != nil {
			return nil, fmt.Errorf("read snapshot %s: %w", d.Code, err)
		}
		oldSnap = append(oldSnap, map[string]any{
			"code": d.Code, "name": name, "is_st": isST, "close": d.Close, "prev_close": d.PrevClose, "high": d.High, "low": d.Low, "pct": d.Pct,
			"old_flags": map[string]int{"limit_up": d.OldFlags.LimitUp, "limit_down": d.OldFlags.LimitDown, "broken": d.OldFlags.Broken},
			"new_flags": map[string]int{"limit_up": d.NewFlags.LimitUp, "limit_down": d.NewFlags.LimitDown, "broken": d.NewFlags.Broken},
			"source":    src, "captured_at": capAt, "reason": d.Reason,
		})
	}
	oldPool := make([]stfixOldPoolRow, 0, 107)
	pq, err := db.SQL.QueryContext(ctx, `SELECT date,code,kind,board_count,first_limit_at,last_limit_at,open_times,source,computed_at FROM mkt_limit_pool_daily WHERE date=? ORDER BY code,kind`, date)
	if err != nil {
		return nil, err
	}
	for pq.Next() {
		var r stfixOldPoolRow
		if err := pq.Scan(&r.Date, &r.Code, &r.Kind, &r.BoardCount, &r.FirstLimitAt, &r.LastLimitAt, &r.OpenTimes, &r.Source, &r.ComputedAt); err != nil {
			pq.Close()
			return nil, err
		}
		oldPool = append(oldPool, r)
	}
	pq.Close()
	var oldBreadth map[string]any
	{
		var dt, fv, ca, src string
		var u, up, dn, fl, lu, ld, br, isEOD int
		var seal, med, amt float64
		var temp int
		if err := db.SQL.QueryRowContext(ctx, `SELECT date,universe,up,down,flat,limit_up,limit_down,broken,seal_rate,median_pct,amount,temperature,formula_version,is_eod,computed_at,source FROM mkt_market_breadth_daily WHERE date=?`, date).
			Scan(&dt, &u, &up, &dn, &fl, &lu, &ld, &br, &seal, &med, &amt, &temp, &fv, &isEOD, &ca, &src); err != nil {
			return nil, fmt.Errorf("read old breadth: %w", err)
		}
		oldBreadth = map[string]any{"date": dt, "universe": u, "up": up, "down": dn, "flat": fl, "limit_up": lu, "limit_down": ld, "broken": br,
			"seal_rate": seal, "median_pct": med, "amount": amt, "temperature": temp, "formula_version": fv, "is_eod": isEOD, "computed_at": ca, "source": src}
	}
	oldSec := make([]stfixSecRow, 0, 140)
	sq, err := db.SQL.QueryContext(ctx, `SELECT code,name,limit_pct,updated_at FROM mkt_security WHERE board='main' AND is_st=1 AND ABS(limit_pct-0.05)<1e-9 ORDER BY code`)
	if err != nil {
		return nil, err
	}
	for sq.Next() {
		var r stfixSecRow
		if err := sq.Scan(&r.Code, &r.Name, &r.OldLimit, &r.OldUpdated); err != nil {
			sq.Close()
			return nil, err
		}
		oldSec = append(oldSec, r)
	}
	sq.Close()
	if len(oldSnap) != 11 || len(oldPool) != 107 || len(oldSec) != 140 {
		return nil, fmt.Errorf("rederive-eod-stfix: 预检数量异常 oldSnap=%d oldPool=%d oldSec=%d（期望 11/107/140）", len(oldSnap), len(oldPool), len(oldSec))
	}

	// 5) 预计算新值（来自 live shadow，已与 approved 对齐）
	newSide, ok := live.Breadth["new_fixed"].(STFixBreadthSide)
	if !ok {
		return nil, fmt.Errorf("rederive-eod-stfix: live new_fixed missing")
	}
	newPool := live.LimitPool.NewRowsOrdered
	if len(newPool) != 98 {
		return nil, fmt.Errorf("rederive-eod-stfix: new pool rows=%d want 98", len(newPool))
	}
	srcTag := "derived:snapshot+rules(stfix-10pct-band)"

	// 6) 单事务应用
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// 6a) 11 行 snapshot flags（乐观锁：WHERE 旧 flags；校验 RowsAffected==1）
	updSnap := 0
	for _, d := range live.DiffRows {
		r, err := tx.ExecContext(ctx, `UPDATE mkt_market_snapshot SET limit_up=?,limit_down=?,broken=? WHERE date=? AND code=? AND limit_up=? AND limit_down=? AND broken=?`,
			d.NewFlags.LimitUp, d.NewFlags.LimitDown, d.NewFlags.Broken, date, d.Code, d.OldFlags.LimitUp, d.OldFlags.LimitDown, d.OldFlags.Broken)
		if err != nil {
			return nil, fmt.Errorf("update snapshot %s: %w", d.Code, err)
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return nil, fmt.Errorf("update snapshot %s: rows=%d want 1（并发或状态漂移）", d.Code, n)
		}
		updSnap++
	}
	// 6b) 涨停池：删旧 107 → 插新 98
	delRes, err := tx.ExecContext(ctx, `DELETE FROM mkt_limit_pool_daily WHERE date=?`, date)
	if err != nil {
		return nil, fmt.Errorf("delete pool: %w", err)
	}
	if n, _ := delRes.RowsAffected(); n != 107 {
		return nil, fmt.Errorf("delete pool rows=%d want 107", n)
	}
	insStmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_limit_pool_daily(date,code,kind,board_count,source,computed_at) VALUES(?,?,?,?,?,?)`)
	if err != nil {
		return nil, err
	}
	for _, r := range newPool {
		if _, err := insStmt.ExecContext(ctx, date, r.Code, r.Kind, r.NewBoardCount, srcTag, nowStr); err != nil {
			insStmt.Close()
			return nil, fmt.Errorf("insert pool %s %s: %w", r.Code, r.Kind, err)
		}
	}
	insStmt.Close()
	// 6c) breadth：仅更新 limit_up/limit_down/broken/seal_rate/temperature（其余字段不变）
	brRes, err := tx.ExecContext(ctx, `UPDATE mkt_market_breadth_daily SET limit_up=?,limit_down=?,broken=?,seal_rate=?,temperature=? WHERE date=?`,
		newSide.LimitUp, newSide.LimitDown, newSide.Broken, newSide.SealRate, newSide.Temperature, date)
	if err != nil {
		return nil, fmt.Errorf("update breadth: %w", err)
	}
	if n, _ := brRes.RowsAffected(); n != 1 {
		return nil, fmt.Errorf("update breadth rows=%d want 1", n)
	}
	// 6d) mkt_security：140 行主板 ST limit_pct 0.05→0.10（updated_at 更新为 nowStr）
	secRes, err := tx.ExecContext(ctx, `UPDATE mkt_security SET limit_pct=0.10, updated_at=? WHERE board='main' AND is_st=1 AND ABS(limit_pct-0.05)<1e-9`, nowStr)
	if err != nil {
		return nil, fmt.Errorf("update mkt_security: %w", err)
	}
	secUpd, _ := secRes.RowsAffected()
	if secUpd != 140 {
		return nil, fmt.Errorf("update mkt_security rows=%d want 140", secUpd)
	}
	// 6e) data_ingest_run 追加 stfix run（recompute；不改 data_ingest_part / legacy run）
	runParams := map[string]any{
		"date": date, "from_run_id": "eod-20261216", "rule": res.Rule,
		"shadow_file": shadowPath, "shadow_sha256": shadowSHA,
		"legacy_manifest": legacyManifestPath, "legacy_manifest_sha256": legacyManSHA,
		"backup": res.Backup, "applied_at": nowStr,
		"changes": map[string]any{
			"mkt_market_snapshot_flags":       len(live.DiffRows),
			"mkt_limit_pool_daily_delete":     len(oldPool),
			"mkt_limit_pool_daily_insert":     len(newPool),
			"mkt_market_breadth_daily_update": 1,
			"mkt_security_limit_pct_rows":     int(secUpd),
		},
		"old":  map[string]any{"snapshot_flags": map[string]int{"limit_up": 38, "limit_down": 42, "broken": 27}, "pool_rows": 107, "breadth": map[string]any{"limit_up": 38, "limit_down": 42, "broken": 27, "seal_rate": 58.46, "temperature": 43}},
		"new":  map[string]any{"snapshot_flags": map[string]int{"limit_up": newSide.LimitUp, "limit_down": newSide.LimitDown, "broken": newSide.Broken}, "pool_rows": len(newPool), "breadth": map[string]any{"limit_up": newSide.LimitUp, "limit_down": newSide.LimitDown, "broken": newSide.Broken, "seal_rate": newSide.SealRate, "temperature": newSide.Temperature}},
		"note": "确定性一致性补丁：不重抓源；legacy eod_20261216_* 证据与 data_ingest_part 保留；明细见 reports/g1/st_fix_applied_20261216.json 与 eod_20261216_stfix_patch.json",
	}
	pj, _ := json.Marshal(runParams)
	if _, err := tx.ExecContext(ctx, `INSERT INTO data_ingest_run(run_id,dataset,source,mode,params_json,started_at,finished_at,status,rows_ok,rows_fail,error)
		VALUES('eod-20261216-stfix','market_snapshot','derived:shadow+legacy-snapshot','recompute',?,?,?,'ok',?,0,'')`, string(pj), nowStr, nowStr, 5580); err != nil {
		return nil, fmt.Errorf("insert stfix run: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	res.RunParams = runParams
	res.SecUpdated = int(secUpd)
	res.RowsChanged = map[string]int{
		"mkt_market_snapshot_flags": updSnap, "mkt_limit_pool_daily_delete": len(oldPool), "mkt_limit_pool_daily_insert": len(newPool),
		"mkt_market_breadth_daily_update": 1, "mkt_security_limit_pct_rows": int(secUpd),
	}

	// 7) 校验 post-state
	post, err := stfixQueryState(ctx, db.SQL, date)
	if err != nil {
		return nil, fmt.Errorf("rederive-eod-stfix: post state: %w", err)
	}
	res.PostState = post.summary()
	if !post.fixed() {
		return nil, fmt.Errorf("rederive-eod-stfix: post-state 未达预期 fixed：%v", post.summary())
	}

	// 8) 写 stfix 证据
	if err := ensureDir(forwardDir); err != nil {
		return nil, err
	}
	if err := ensureDir(g1Dir); err != nil {
		return nil, err
	}
	// 8a) stfix manifest（基于 legacy manifest 的派生版本，摘要/计数/派生输入更新；legacy 文件不动）
	lb, err := os.ReadFile(legacyManifestPath)
	if err != nil {
		return nil, err
	}
	var man EODManifest
	if err := json.Unmarshal(lb, &man); err != nil {
		return nil, fmt.Errorf("parse legacy manifest: %w", err)
	}
	man.RunID = "eod-20261216-stfix"
	man.Mode = "recompute-stfix"
	man.StartedAt, man.FinishedAt = nowStr, nowStr
	man.ElapsedMS = 0
	if man.Counts == nil {
		man.Counts = map[string]int{}
	}
	man.Counts["limit_up"], man.Counts["limit_down"], man.Counts["broken"] = newSide.LimitUp, newSide.LimitDown, newSide.Broken
	man.LimitPoolCounts = map[string]int{"limit_up": newSide.LimitUp, "limit_down": newSide.LimitDown, "broken": newSide.Broken}
	man.LimitPoolRows = len(newPool)
	newB := man.Breadth
	newB.LimitUp, newB.LimitDown, newB.Broken = newSide.LimitUp, newSide.LimitDown, newSide.Broken
	newB.SealRate, newB.Temperature = newSide.SealRate, newSide.Temperature
	newB.ComputedAt = nowStr
	newB.Source = "derived:eod-snapshot(sina)+rules+stfix10"
	ti := map[string]any{}
	for k, v := range man.Breadth.TemperatureInput {
		ti[k] = v
	}
	ti["limit_up"] = newSide.LimitUp
	newB.TemperatureInput = ti
	man.Breadth = newB
	// 更新受影响检查项 + 追加 STFIX 检查
	for i := range man.Checks {
		switch man.Checks[i].ID {
		case "EOD-06":
			man.Checks[i].Observed = fmt.Sprintf("universe=%d up=%d down=%d flat=%d halted=%d missing=%d | breadth limit_up/down/broken=%d/%d/%d vs pool=%d/%d/%d",
				man.Breadth.Universe, man.Breadth.Up, man.Breadth.Down, man.Breadth.Flat, man.Breadth.Halted, man.Breadth.Missing,
				newSide.LimitUp, newSide.LimitDown, newSide.Broken, newSide.LimitUp, newSide.LimitDown, newSide.Broken)
		case "EOD-10":
			man.Checks[i].Observed = fmt.Sprintf("limit_up=%d limit_down=%d broken=%d st=%d new=%d halt=%d", newSide.LimitUp, newSide.LimitDown, newSide.Broken, man.Counts["st"], man.Counts["new"], man.HaltRows)
			man.Checks[i].Detail = "涨跌停=close vs round2(prev_close×(1±limit_pct))±0.001；limit_pct 按板块带（主板 10% 含 ST、双创 20%、北交所 30%；ST 仅标记不缩窄带，实测见 st_rule_audit）；新股前 5 日无涨跌停；stfix（task-25 批准重导）按 10% 板块带重算 flags/pool/breadth；legacy 证据保留"
		}
	}
	man.Checks = append(man.Checks,
		EODCheck{ID: "STFIX-01", Scope: "stfix", Status: "pass",
			Observed: fmt.Sprintf("主板 ST 10%% 板块带重算：11 行 flags（up 38→34/down 42→37/broken 27→27）、pool 107→98（删 11/增 2/board_count 修正 3）、breadth 38/42/27→34/37/27、seal 58.46→55.74、temp 43→42、mkt_security 140 行 limit_pct 0.05→0.10；与已批准 shadow 完全一致"),
			Detail:   "依据 reports/g1/st_fix_shadow_20261216.json（task-22）+ Lead 独立复算；确定性补丁，不重抓源；单事务应用"},
		EODCheck{ID: "STFIX-02", Scope: "stfix", Status: "pass",
			Observed: "legacy eod_20261216_{manifest,quality.md,summary.json,verify*} 与 data_ingest_part 原样保留；新证据 eod_20261216_stfix_*；run eod-20261216-stfix mode=recompute rows_ok=5580",
			Detail:   "legacy 文件 SHA 不变；stfix run 不写 data_ingest_part（原始分页 parts 属 legacy run）；明细见 eod_20261216_stfix_patch.json"},
	)
	man.Warnings = append(man.Warnings, "stfix（task-25 批准重导）：12-16 派生 flags/涨停池/breadth 按主板 ST 10% 板块带修正；EOD-03/07/08 继承 legacy（扩展字段覆盖/采集源回退/采集时日历未覆盖），legacy 证据保留不改。")
	man.DerivedNote += "；stfix（task-25 批准重导）：主板 ST/*ST 改 10% 板块带重算 flags/涨停池/breadth（不重抓源；legacy eod_20261216_* 保留）"
	man.Command += " ; rederive-eod-stfix --date " + date + " --st-fix"
	man.Idempotency += "；stfix：按 shadow 确定性补丁单事务应用（不重抓源；legacy 证据/parts 保留）"
	man.SummarySHA256 = ""
	core, _ := json.Marshal(man)
	sumSHA := SHA256Hex(core)
	man.SummarySHA256 = sumSHA
	res.StfixSumSHA = sumSHA
	mj, _ := json.MarshalIndent(man, "", "  ")
	manPath := filepath.Join(forwardDir, "eod_"+strings.ReplaceAll(date, "-", "")+"_stfix_manifest.json")
	if err := os.WriteFile(manPath, append(mj, '\n'), 0o644); err != nil {
		return nil, err
	}
	manFileSHA, _ := stfixSHAFile(manPath)
	res.StfixManSHA = manFileSHA

	// 8b) summary.json
	sum := map[string]any{
		"date": man.Date, "run_id": man.RunID, "mode": man.Mode, "source": man.SourceKind,
		"primary_error": man.PrimaryError, "fallback_used": man.FallbackUsed, "elapsed_ms": man.ElapsedMS,
		"universe": man.Universe, "snapshot_rows": man.SnapshotRows, "valid_rows": man.ValidRows, "missing_rows": man.MissingRows,
		"halt_rows": man.HaltRows, "ignored_rows": man.IgnoredRows, "counts": man.Counts, "field_stats": man.FieldStats,
		"breadth": man.Breadth, "limit_pool_counts": man.LimitPoolCounts, "limit_pool_rows": man.LimitPoolRows,
		"index_source": man.IndexSource, "requests": man.Requests, "raw_sha256": man.RawSHA256, "summary_sha256": man.SummarySHA256,
		"quality_overall": man.QualityOverall, "checks": man.Checks, "warnings": man.Warnings, "prev_amount": man.Breadth.PrevAmount,
	}
	sj, _ := json.MarshalIndent(sum, "", "  ")
	sumPath := filepath.Join(forwardDir, "eod_"+strings.ReplaceAll(date, "-", "")+"_stfix_summary.json")
	if err := os.WriteFile(sumPath, append(sj, '\n'), 0o644); err != nil {
		return nil, err
	}

	// 8c) patch.json（回滚/审计）
	removed := make([]map[string]any, 0, len(live.LimitPool.Removed))
	for _, r := range live.LimitPool.Removed {
		removed = append(removed, map[string]any{"code": r.Code, "name": r.Name, "kind": r.Kind, "old_board_count": r.OldBoardCount})
	}
	added := make([]map[string]any, 0, len(live.LimitPool.Added))
	for _, r := range live.LimitPool.Added {
		added = append(added, map[string]any{"code": r.Code, "name": r.Name, "kind": r.Kind, "new_board_count": r.NewBoardCount})
	}
	changed := make([]map[string]any, 0, len(live.LimitPool.BoardChanged))
	for _, r := range live.LimitPool.BoardChanged {
		changed = append(changed, map[string]any{"code": r.Code, "name": r.Name, "kind": r.Kind, "old_board_count": r.OldBoardCount, "new_board_count": r.NewBoardCount})
	}
	oldSecOut := make([]map[string]any, 0, len(oldSec))
	for _, r := range oldSec {
		oldSecOut = append(oldSecOut, map[string]any{"code": r.Code, "name": r.Name, "old_limit_pct": r.OldLimit, "new_limit_pct": 0.10})
	}
	oldPoolOut := make([]map[string]any, 0, len(oldPool))
	for _, r := range oldPool {
		oldPoolOut = append(oldPoolOut, map[string]any{"date": r.Date, "code": r.Code, "kind": r.Kind, "board_count": r.BoardCount,
			"first_limit_at": r.FirstLimitAt, "last_limit_at": r.LastLimitAt, "open_times": r.OpenTimes, "source": r.Source, "computed_at": r.ComputedAt})
	}
	patch := map[string]any{
		"schema": "g1-stfix-patch-v1", "date": date, "applied_at": nowStr, "rule": res.Rule,
		"from_run_id": "eod-20261216", "to_run_id": "eod-20261216-stfix", "mode": "recompute-stfix",
		"shadow":    map[string]any{"file": shadowPath, "sha256": shadowSHA},
		"legacy":    map[string]any{"manifest": legacyManifestPath, "manifest_sha256": legacyManSHA, "run_id": "eod-20261216", "evidence_preserved": true, "parts_preserved": pre.PartsTotal},
		"backup":    res.Backup,
		"pre_state": pre.summary(), "post_state": post.summary(),
		"snapshot_changes": oldSnap,
		"limit_pool":       map[string]any{"old_rows": oldPoolOut, "removed": removed, "added": added, "board_count_changed": changed, "new_rows_ordered": newPool, "new_source": srcTag, "new_computed_at": nowStr},
		"breadth":          map[string]any{"old": oldBreadth, "new": newSide, "unchanged_fields": "universe/up/down/flat/median_pct/amount/formula_version/is_eod/computed_at/source 不变"},
		"mkt_security":     map[string]any{"old_rows": oldSecOut, "updated_rows": int(secUpd), "new_limit_pct": 0.10},
		"run_params":       runParams,
		"rollback":         "停写后用 backups/research_pre_stfix_20261216.db 整体替换 data/research.db（并清理 -wal/-shm）；或按本 patch 的 old 值逐表恢复（snapshot 11 行 flags、pool 旧 107 行含 source/computed_at、breadth 1 行、mkt_security 140 行 limit_pct+updated_at）；旧快照 ds-20261216-237d2a44 与 legacy eod_20261216_* 保留可回退。",
		"notes": []string{
			"确定性补丁：不重抓源；行情输入仍为 legacy mkt_market_snapshot（仅修正 11 行 ST flags）与 legacy manifest 指数/prevAmount。",
			"与 task-22 影子预览逐项一致（live 重算校验）；行数变化：mkt_limit_pool_daily 89,596→89,587；mkt_market_snapshot 5,580 行不变；mkt_market_breadth_daily 716 行不变；mkt_security 5,580 行不变（140 行 limit_pct 更新）。",
			"data_ingest_part 未改；eod-20261216-stfix run 无 parts（原始分页 parts 属 legacy run eod-20261216，SHA 未变）。",
		},
	}
	pj2, _ := json.MarshalIndent(patch, "", "  ")
	patchPath := filepath.Join(forwardDir, "eod_"+strings.ReplaceAll(date, "-", "")+"_stfix_patch.json")
	if err := os.WriteFile(patchPath, append(pj2, '\n'), 0o644); err != nil {
		return nil, err
	}

	// 8d) quality.md（stfix）
	var qb strings.Builder
	fmt.Fprintf(&qb, "# EOD 2026-12-16 ST 10%% 修正重导质量说明（stfix，task-25 批准）\n\n")
	fmt.Fprintf(&qb, "> 生成：%s（Asia/Shanghai）｜来源：基于 legacy `eod_20261216_*` + `reports/g1/st_fix_shadow_20261216.json` 的**确定性一致性补丁**（不重抓源）；legacy 证据原样保留。\n\n", nowStr)
	fmt.Fprintf(&qb, "## 1. 变更摘要\n\n| 表 | 旧 | 新 | 说明 |\n|---|---|---|---|\n")
	fmt.Fprintf(&qb, "| mkt_market_snapshot (12-16) | flags 38/42/27 | **34/37/27** | 11 行主板 ST flags 修正（4 up→0、5 down→0、*ST联翔/*ST美丽 up→broken、ST沐邦/ST云动 broken→0） |\n")
	fmt.Fprintf(&qb, "| mkt_limit_pool_daily (12-16) | 107 行 | **98 行** | 删 11（全部 ST 误标）、增 2（*ST联翔/*ST美丽 broken）、board_count 修正 3（*ST发展 8→5、*ST华西 5→4、*ST正平 3→2） |\n")
	fmt.Fprintf(&qb, "| mkt_market_breadth_daily (12-16) | 38/42/27, seal 58.46, temp 43 | **34/37/27, seal 55.74, temp 42** | up/down/flat/halted/median/amount 不变 |\n")
	qb.WriteString("| mkt_security | 主板 ST 140 行 limit_pct=0.05 | **0.10** | 与实测 10% 板块带/修正后 EOD 统一 |\n")
	fmt.Fprintf(&qb, "| data_ingest_run | — | 新增 `eod-20261216-stfix`（mode=recompute, ok, 5580） | legacy `eod-20261216` 与 data_ingest_part 不改 |\n\n")
	fmt.Fprintf(&qb, "## 2. 质量门（stfix manifest checks）\n\n| 检查 | 状态 | 观测 |\n|---|---|---|\n")
	for _, c := range man.Checks {
		fmt.Fprintf(&qb, "| %s | %s | %s |\n", c.ID, strings.ToUpper(c.Status), mdEscape(c.Observed))
	}
	fmt.Fprintf(&qb, "\n- 总体：**%s**（EOD-03/07/08 继承 legacy：扩展字段覆盖/采集源回退/采集时日历未覆盖；ST 派生已修正）。\n", strings.ToUpper(man.QualityOverall))
	fmt.Fprintf(&qb, "- 详细逐行差异/旧值/回滚：`reports/g1/st_fix_applied_20261216.json`、`eod_20261216_stfix_patch.json`、`reports/g1/st_fix_shadow_20261216.{json,md}`。\n")
	fmt.Fprintf(&qb, "- 备份：`backups/research_pre_stfix_20261216.db`（sha256 见 `reports/g1/stfix_backup.json`）。\n")
	qPath := filepath.Join(forwardDir, "eod_"+strings.ReplaceAll(date, "-", "")+"_stfix_quality.md")
	if err := os.WriteFile(qPath, []byte(qb.String()), 0o644); err != nil {
		return nil, err
	}

	// 8e) reports/g1/st_fix_applied_20261216.json
	res.PoolRemoved = live.LimitPool.Removed
	res.PoolAdded = live.LimitPool.Added
	res.PoolChanged = live.LimitPool.BoardChanged
	res.LegacyPreserved = []string{
		"reports/p1/forward/eod_20261216_manifest.json", "reports/p1/forward/eod_20261216_quality.md", "reports/p1/forward/eod_20261216_summary.json",
		"reports/p1/forward/eod_20261216_verify.json", "reports/p1/forward/eod_20261216_verify.txt", "reports/p1/forward/eod_20261216.log",
		"reports/p1/forward/eod_20261216_run1.log", "reports/p1/forward/eod_20261216_verify_run1.json", "data_ingest_run eod-20261216", "data_ingest_part eod-*",
		"data/snapshots/ds-20261216-237d2a44（旧快照；g1-latest 将由 export-g1 更新）",
	}
	res.Files = map[string]any{
		"stfix_manifest":  map[string]any{"path": manPath, "sha256": manFileSHA},
		"stfix_summary":   map[string]any{"path": sumPath, "sha256": mustSHA(sumPath)},
		"stfix_patch":     map[string]any{"path": patchPath, "sha256": mustSHA(patchPath)},
		"stfix_quality":   map[string]any{"path": qPath, "sha256": mustSHA(qPath)},
		"shadow":          map[string]any{"path": shadowPath, "sha256": shadowSHA},
		"legacy_manifest": map[string]any{"path": legacyManifestPath, "sha256": legacyManSHA},
	}
	res.Notes = []string{
		"已按批准执行确定性补丁（不重抓源）；单事务提交；post-state 校验通过。",
		"legacy eod_20261216_* 与 data_ingest_part 未改；新证据为 eod_20261216_stfix_*。",
		"mkt_market_breadth_daily 仅更新 limit_up/limit_down/broken/seal_rate/temperature（computed_at/source 保持 legacy，表示其源于 legacy EOD 采集）。",
		"下一步：build-emotion --only-1216 刷新 12-16 回归 → export-g1 重导快照 → verify-g1 --full-hash / research.ValidateSnapshot → 更新审计/质量/报告。",
	}
	aj, _ := json.MarshalIndent(res, "", "  ")
	appliedPath := filepath.Join(g1Dir, "st_fix_applied_"+strings.ReplaceAll(date, "-", "")+".json")
	if err := os.WriteFile(appliedPath, append(aj, '\n'), 0o644); err != nil {
		return nil, err
	}
	res.Files["st_fix_applied"] = map[string]any{"path": appliedPath, "sha256": mustSHA(appliedPath)}
	return res, nil
}

func mustSHA(path string) string {
	s, err := stfixSHAFile(path)
	if err != nil {
		return ""
	}
	return s
}

// stfixCompareShadow 校验现场重算与已批准 shadow 的关键结果逐项一致（防漂移）。
func stfixCompareShadow(a, b *STFixShadow) error {
	// 用规范化 JSON 比较（批准 shadow 从文件反序列化后 map 值类型为 float64/map；现场重算为 int/struct；JSON 序列化后应逐字节一致）。
	cmp := func(name string, x, y any) error {
		norm := func(v any) (string, error) {
			b, e := json.Marshal(v)
			if e != nil {
				return "", e
			}
			var z any
			if e := json.Unmarshal(b, &z); e != nil {
				return "", e
			}
			b2, e := json.Marshal(z)
			return string(b2), e
		}
		xb, e1 := norm(x)
		yb, e2 := norm(y)
		if e1 != nil || e2 != nil {
			return fmt.Errorf("%s: marshal %v/%v", name, e1, e2)
		}
		if xb != yb {
			return fmt.Errorf("%s mismatch: approved=%s live=%s", name, clip(xb, 300), clip(yb, 300))
		}
		return nil
	}
	if err := cmp("diff_rows", a.DiffRows, b.DiffRows); err != nil {
		return err
	}
	if err := cmp("flags", a.Flags, b.Flags); err != nil {
		return err
	}
	if err := cmp("breadth.new_fixed", a.Breadth["new_fixed"], b.Breadth["new_fixed"]); err != nil {
		return err
	}
	if err := cmp("breadth.delta", a.Breadth["delta_new_minus_old"], b.Breadth["delta_new_minus_old"]); err != nil {
		return err
	}
	if err := cmp("limit_pool.removed", a.LimitPool.Removed, b.LimitPool.Removed); err != nil {
		return err
	}
	if err := cmp("limit_pool.added", a.LimitPool.Added, b.LimitPool.Added); err != nil {
		return err
	}
	if err := cmp("limit_pool.board_count_changed", a.LimitPool.BoardChanged, b.LimitPool.BoardChanged); err != nil {
		return err
	}
	if err := cmp("limit_pool.new_rows_ordered", a.LimitPool.NewRowsOrdered, b.LimitPool.NewRowsOrdered); err != nil {
		return err
	}
	if err := cmp("security_limit_pct", a.SecLimit, b.SecLimit); err != nil {
		return err
	}
	if a.LimitPool.OldRows != b.LimitPool.OldRows || a.LimitPool.NewRows != b.LimitPool.NewRows {
		return fmt.Errorf("limit pool rows mismatch: a=%d/%d b=%d/%d", a.LimitPool.OldRows, a.LimitPool.NewRows, b.LimitPool.OldRows, b.LimitPool.NewRows)
	}
	return nil
}

// StfixApplySummaryLine 返回 CLI 打印摘要（便于日志）。
func StfixApplySummaryLine(r *STFixApplyResult) string {
	if r == nil {
		return ""
	}
	keys := make([]string, 0, len(r.RowsChanged))
	for k := range r.RowsChanged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, r.RowsChanged[k]))
	}
	return fmt.Sprintf("applied=%v already=%v rows=[%s] sec_rows=%d stfix_manifest_sha=%s", !r.AlreadyApplied, r.AlreadyApplied, strings.Join(parts, " "), r.SecUpdated, r.StfixManSHA)
}
