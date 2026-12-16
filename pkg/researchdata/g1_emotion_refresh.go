package researchdata

// g1_emotion_refresh.go — task-25：12-16 ST 重导后仅刷新 emotion_summary 的 12-16 回归/检查（不重跑 3 年重建）。
// 3 年 breadth/limit pool 已在 task-19 重建且 12-16 为保留行（现经批准修正为 98 行）；本命令只重算：
//   - 12-16 快照派生回归（g1Regress1216：新 flags 下与库内行全字段一致，期望 34/37/27/55.74/42）；
//   - 12-16 涨停池对照（g1CheckLimitPool1216：board_diffs→0）；
//   - 采样/保留行计数/检查项文本；保留 12-09/12-15 生产基线回归与其余字段。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// RefreshEmotion1216 读取既有 emotion_summary.json，刷新 12-16 相关字段与检查项后写回。
func RefreshEmotion1216(ctx context.Context, opt EmotionOptions, summaryPath string, outPath string) (*EmotionSummary, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("refresh-emotion-1216: nil db")
	}
	if summaryPath == "" {
		summaryPath = "reports/g1/emotion_summary.json"
	}
	if outPath == "" {
		outPath = summaryPath
	}
	now := opt.Now
	if now == nil {
		now = time.Now
	}
	startT := time.Now()
	nowStr := now().In(g1CST()).Format("2006-01-02 15:04:05")
	if opt.EODManifestPath == "" {
		opt.EODManifestPath = "reports/p1/forward/eod_20261216_manifest.json"
	}
	b, err := os.ReadFile(summaryPath)
	if err != nil {
		return nil, fmt.Errorf("refresh-emotion-1216: read %s: %w", summaryPath, err)
	}
	var sum EmotionSummary
	if err := json.Unmarshal(b, &sum); err != nil {
		return nil, fmt.Errorf("refresh-emotion-1216: parse %s: %w", summaryPath, err)
	}
	sum.Now = nowStr
	// 历史重建计数保持/核对（3 年区间 2024-01-02..2026-12-15，不含 12-16）。
	if sum.BreadthRows == 0 {
		sum.BreadthRows, sum.BreadthStart, sum.BreadthEnd = 715, G1StartDate, G1EndDate
	}
	if sum.LimitPoolRows == 0 {
		var up, dn, br, total int
		_ = opt.DB.SQL.QueryRowContext(ctx, `SELECT COUNT(1),COALESCE(SUM(CASE WHEN kind='limit_up' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='limit_down' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='broken' THEN 1 ELSE 0 END),0) FROM mkt_limit_pool_daily WHERE date>=? AND date<=?`, G1StartDate, G1EndDate).Scan(&total, &up, &dn, &br)
		sum.LimitPoolRows, sum.LimitUpRows, sum.LimitDownRows, sum.BrokenRows = total, up, dn, br
	}
	sum.Preserved1216 = map[string]int{
		"limit_pool_rows": g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date=?`, G1AsOfDate),
		"breadth_rows":    g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_market_breadth_daily WHERE date=?`, G1AsOfDate),
	}
	// 采样 12-09 / 12-15 / 12-16（刷新为 DB 当前值）
	sum.Samples = sum.Samples[:0]
	for _, d := range []string{"2026-12-09", "2026-12-15", "2026-12-16"} {
		if ed, ok := g1BreadthRow(ctx, opt.DB, d); ok {
			sum.Samples = append(sum.Samples, ed)
		}
	}
	// 12-15 成交额（emotion-v1 prevAmount）
	var prevAmount float64
	if err := opt.DB.SQL.QueryRowContext(ctx, `SELECT amount FROM mkt_market_breadth_daily WHERE date='2026-12-15'`).Scan(&prevAmount); err != nil {
		return nil, fmt.Errorf("refresh-emotion-1216: 12-15 amount: %w", err)
	}
	// 12-16 快照派生回归
	if ed, ok := g1Regress1216(ctx, opt.DB, opt.EODManifestPath, prevAmount); ok {
		base, _ := g1BreadthRow(ctx, opt.DB, G1AsOfDate)
		snapHalt := g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_market_snapshot WHERE date=? AND is_halt=1`, G1AsOfDate)
		rg := EmotionRegression{Name: "snapshot-derived-1216", Date: G1AsOfDate, Rebuilt: ed, Base: map[string]any{
			"up": base.Up, "down": base.Down, "flat": base.Flat, "halted": snapHalt, "limit_up": base.LimitUp, "limit_down": base.LimitDown,
			"broken": base.Broken, "seal_rate": base.SealRate, "median_pct": base.MedianPct, "amount": base.Amount, "temperature": base.Temperature,
		}, Diffs: map[string]any{}}
		okAll := ed.Up == base.Up && ed.Down == base.Down && ed.Flat == base.Flat && ed.Halted == snapHalt &&
			ed.LimitUp == base.LimitUp && ed.LimitDown == base.LimitDown && ed.Broken == base.Broken &&
			ed.Temperature == base.Temperature && ed.MedianPct == base.MedianPct && ed.SealRate == base.SealRate && ed.Amount == base.Amount &&
			ed.LimitUp == 34 && ed.LimitDown == 37 && ed.Broken == 27 && ed.Temperature == 42 && ed.SealRate == 55.74
		rg.Diffs["temperature"] = ed.Temperature - base.Temperature
		rg.Diffs["limit_up"] = ed.LimitUp - base.LimitUp
		rg.Diffs["limit_down"] = ed.LimitDown - base.LimitDown
		rg.Diffs["broken"] = ed.Broken - base.Broken
		rg.Diffs["up"] = ed.Up - base.Up
		rg.Diffs["down"] = ed.Down - base.Down
		rg.Diffs["flat"] = ed.Flat - base.Flat
		rg.Diffs["halted"] = ed.Halted - snapHalt
		rg.Diffs["amount"] = ed.Amount - base.Amount
		if okAll {
			rg.Status = "pass"
			rg.Notes = []string{
				"用 mkt_market_snapshot 12-16（is_halt/limit_up/limit_down/broken/字段）+ EOD manifest 6 指数 + 12-15 成交额，按 emotion-v1 公式重算；与库内 12-16 行全字段一致（34/37/27、seal 55.74、temp 42）→ 公式实现校验通过。",
				"task-25 批准重导后：12-16 snapshot flags/pool/breadth 已按主板 ST 10% 板块带修正（legacy 38/42/27、temp 43 保留于旧快照 ds-20261216-237d2a44 与 eod_20261216_* 证据）；本回归证明修正后数据与 emotion-v1 自洽。",
			}
		} else {
			rg.Status = "warn"
			rg.Notes = []string{"12-16 重算与库内行存在差异，见 diffs（期望 34/37/27/55.74/42）。"}
		}
		sum.Regression1216 = &rg
	}
	// 12-16 涨停池对照
	lp := map[string]any{"checked": 0}
	if rows, ok := g1CheckLimitPool1216(ctx, opt.DB, "2026-12-15"); ok {
		lp = rows
	}
	sum.LimitPool1216 = lp
	// 12-16 三表一致性（新增检查 G1-EM-06）
	var sLU, sLD, sBR, pLU, pLD, pBR, bLU, bLD, bBR, bTemp int
	var bSeal float64
	_ = opt.DB.SQL.QueryRowContext(ctx, `SELECT COALESCE(SUM(limit_up),0),COALESCE(SUM(limit_down),0),COALESCE(SUM(broken),0) FROM mkt_market_snapshot WHERE date=?`, G1AsOfDate).Scan(&sLU, &sLD, &sBR)
	_ = opt.DB.SQL.QueryRowContext(ctx, `SELECT COALESCE(SUM(CASE WHEN kind='limit_up' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='limit_down' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN kind='broken' THEN 1 ELSE 0 END),0) FROM mkt_limit_pool_daily WHERE date=?`, G1AsOfDate).Scan(&pLU, &pLD, &pBR)
	_ = opt.DB.SQL.QueryRowContext(ctx, `SELECT limit_up,limit_down,broken,seal_rate,temperature FROM mkt_market_breadth_daily WHERE date=?`, G1AsOfDate).Scan(&bLU, &bLD, &bBR, &bSeal, &bTemp)
	tripleOK := sLU == pLU && pLU == bLU && sLD == pLD && pLD == bLD && sBR == pBR && pBR == bBR && sLU == 34 && sLD == 37 && sBR == 27 && bSeal == 55.74 && bTemp == 42

	// 更新检查项（保持 G1-EM-01/04 原样；刷新 02/03/05；追加 06）
	preserved := sum.Preserved1216["limit_pool_rows"]
	poolOK := preserved == 98 || preserved == 107
	for i := range sum.Checks {
		switch sum.Checks[i].ID {
		case "G1-EM-02":
			sum.Checks[i].Status = map[bool]string{true: "pass", false: "fail"}[poolOK]
			legacyNote := ""
			if preserved == 98 {
				legacyNote = "（stfix 重导后；legacy 107）"
			}
			sum.Checks[i].Observed = fmt.Sprintf("limit pool 历史重建 %d 行（up=%d/down=%d/broken=%d）；12-16 保留 %d 行%s", sum.LimitPoolRows, sum.LimitUpRows, sum.LimitDownRows, sum.BrokenRows, preserved, legacyNote)
			sum.Checks[i].Threshold = "12-16 保留行存在（stfix=98；legacy=107）"
		case "G1-EM-03":
			if sum.Regression1216 != nil {
				sum.Checks[i].Status = map[bool]string{true: "pass", false: "warn"}[sum.Regression1216.Status == "pass"]
				sum.Checks[i].Observed = fmt.Sprintf("12-16 快照派生重算 vs 库内：up %d/%d down %d/%d flat %d/%d limit_up %d/%d limit_down %d/%d broken %d/%d temp %d/%d seal %.2f/%.2f",
					sum.Regression1216.Rebuilt.Up, sum.Regression1216.Base["up"], sum.Regression1216.Rebuilt.Down, sum.Regression1216.Base["down"], sum.Regression1216.Rebuilt.Flat, sum.Regression1216.Base["flat"],
					sum.Regression1216.Rebuilt.LimitUp, sum.Regression1216.Base["limit_up"], sum.Regression1216.Rebuilt.LimitDown, sum.Regression1216.Base["limit_down"], sum.Regression1216.Rebuilt.Broken, sum.Regression1216.Base["broken"],
					sum.Regression1216.Rebuilt.Temperature, sum.Regression1216.Base["temperature"], sum.Regression1216.Rebuilt.SealRate, sum.Regression1216.Base["seal_rate"])
				sum.Checks[i].Threshold = "全字段一致（34/37/27、seal 55.74、temp 42；校验 emotion-v1 实现）"
			}
		case "G1-EM-05":
			emSetOK := lp["ok"] == true && lp["set_ok"] == true
			sum.Checks[i].Status = map[bool]string{true: "pass", false: "warn"}[emSetOK]
			sum.Checks[i].Observed = fmt.Sprintf("12-16 涨停池对照（保留 %d 行 vs 快照 flags+12-15 连板重建）：%v", preserved, lp)
			sum.Checks[i].Threshold = "集合一致（stfix 后 98 行、board_count 差异=0）；legacy 为 107 行/3 行 ST 差异"
		}
	}
	// 追加/更新 G1-EM-06
	em6 := G1QualityCheck{ID: "G1-EM-06", Status: map[bool]string{true: "pass", false: "fail"}[tripleOK],
		Observed:  fmt.Sprintf("12-16 三表一致性：snapshot flags=%d/%d/%d = pool=%d/%d/%d = breadth=%d/%d/%d；seal=%.2f、temp=%d（stfix 重导后）", sLU, sLD, sBR, pLU, pLD, pBR, bLU, bLD, bBR, bSeal, bTemp),
		Threshold: "三表计数一致且 34/37/27、55.74、42"}
	found := false
	for i := range sum.Checks {
		if sum.Checks[i].ID == "G1-EM-06" {
			sum.Checks[i] = em6
			found = true
		}
	}
	if !found {
		sum.Checks = append(sum.Checks, em6)
	}
	sum.ElapsedMS = time.Since(startT).Milliseconds()
	jb, err := json.MarshalIndent(sum, "", " ")
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll("reports/g1", 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(outPath, append(jb, '\n'), 0o644); err != nil {
		return nil, err
	}
	return &sum, nil
}
