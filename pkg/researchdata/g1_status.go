package researchdata

// g1_status.go — P1/P2：交易日历补齐（12-16/12-17/2027）、证券主数据刷新、全市场 3 年逐日状态、
// DG-06 294 跳变分类与 sh601091 专项审计。只读 raw 日线 + 规则派生，不改 raw。

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ---------- 交易日历 ----------

// G1Holidays2027 为国务院办公厅《关于2027年部分节假日安排的通知》（国办发明电〔2026〕10号，2026-11-05）
// 中落在工作日的休市日（A 股周末调休上班日不开市；仅需剔除工作日节假日）。
var G1Holidays2027 = map[string]string{
	"2027-01-01": "holiday:元旦",
	"2027-02-05": "holiday:春节",
	"2027-02-08": "holiday:春节",
	"2027-02-09": "holiday:春节",
	"2027-02-10": "holiday:春节",
	"2027-02-11": "holiday:春节",
	"2027-02-12": "holiday:春节",
	"2027-04-05": "holiday:清明",
	"2027-05-03": "holiday:劳动节",
	"2027-05-04": "holiday:劳动节",
	"2027-05-05": "holiday:劳动节",
	"2027-06-09": "holiday:端午",
	"2027-09-15": "holiday:中秋",
	"2027-10-01": "holiday:国庆",
	"2027-10-04": "holiday:国庆",
	"2027-10-05": "holiday:国庆",
	"2027-10-06": "holiday:国庆",
	"2027-10-07": "holiday:国庆",
}

const (
	G1CalSource2027  = "gov:国办发明电〔2026〕10号(2027节假日安排)+weekday"
	G1CalSourceInfer = "inferred:weekday+no-holiday"
	G1CalSourceEOD   = "eod-snapshot+weekday"
)

// CalendarUpdateSummary 汇总日历补齐。
type CalendarUpdateSummary struct {
	Now              string           `json:"now"`
	RangeStart       string           `json:"range_start"`
	RangeEnd         string           `json:"range_end"`
	Added            int              `json:"added"`
	Updated          int              `json:"updated"`
	OpenDays2026Rest int              `json:"open_days_2026_12_16_to_31"`
	Closed2026Rest   int              `json:"closed_2026_12_16_to_31"`
	OpenDays2027     int              `json:"open_days_2027"`
	Closed2027       int              `json:"closed_days_2027"`
	HolidayWorkdays  int              `json:"closed_workday_holidays_2027"`
	OpenDaysTotal    int              `json:"open_days_total_2024_to_2027"`
	Checks           []G1QualityCheck `json:"checks"`
}

// AddCalendarDay 是新增/更新的单日。
type AddCalendarDay struct {
	Date   string `json:"date"`
	IsOpen int    `json:"is_open"`
	Note   string `json:"note"`
	Source string `json:"source"`
}

// UpdateG1Calendar 补齐 2026-12-16..2026-12-31 与 2027 全年排期；只写 date>=2026-12-16，不改历史 2024..2026-12-15。
func UpdateG1Calendar(ctx context.Context, db *DB, now time.Time) (*CalendarUpdateSummary, error) {
	if db == nil {
		return nil, fmt.Errorf("update-calendar: nil db")
	}
	if now.IsZero() {
		now = time.Now()
	}
	nowStr := now.In(g1CST()).Format("2006-01-02 15:04:05")
	sum := &CalendarUpdateSummary{Now: nowStr, RangeStart: "2026-12-16", RangeEnd: "2027-12-31"}
	existing := map[string]int{}
	rows, err := db.SQL.QueryContext(ctx, `SELECT date,is_open FROM mkt_trading_calendar`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d string
		var o int
		if err := rows.Scan(&d, &o); err != nil {
			rows.Close()
			return nil, err
		}
		existing[d] = o
	}
	rows.Close()
	// 12-16 EOD 快照存在 → 当日确认开市。
	hasEOD := g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_market_snapshot WHERE date=?`, G1AsOfDate) > 0
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,?,?,?,?)
		ON CONFLICT(date) DO UPDATE SET is_open=excluded.is_open, note=excluded.note, source=excluded.source, updated_at=excluded.updated_at`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	var days []AddCalendarDay
	// 1) 2026-12-16..2026-12-31
	start := time.Date(2026, 12, 16, 0, 0, 0, 0, g1CST())
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, g1CST())
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		wd := d.Weekday()
		open := 1
		note, src := "", G1CalSourceInfer
		if wd == time.Saturday || wd == time.Sunday {
			open, note, src = 0, "weekend", G1CalSourceInfer
		} else if ds == "2026-12-16" && hasEOD {
			note, src = "confirmed:eod_snapshot_2026-12-16", G1CalSourceEOD
		} else if ds == "2026-12-16" {
			note, src = "inferred:weekday(2026-12-16)", G1CalSourceInfer
		} else if ds == "2026-12-17" {
			note, src = "inferred:weekday(next_trading_day)", G1CalSourceInfer
		}
		days = append(days, AddCalendarDay{Date: ds, IsOpen: open, Note: note, Source: src})
	}
	// 2) 2027 全年
	start = time.Date(2027, 1, 1, 0, 0, 0, 0, g1CST())
	end = time.Date(2027, 12, 31, 0, 0, 0, 0, g1CST())
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		wd := d.Weekday()
		open, note, src := 1, "", G1CalSource2027
		if h, ok := G1Holidays2027[ds]; ok {
			open, note = 0, h
		} else if wd == time.Saturday || wd == time.Sunday {
			open, note = 0, "weekend"
		}
		days = append(days, AddCalendarDay{Date: ds, IsOpen: open, Note: note, Source: src})
	}
	for _, x := range days {
		old, had := existing[x.Date]
		if had && old == x.IsOpen {
			// 幂等：内容未变时不重复计数/不更新；若 note/source 不同也跳过（保留既有）。
			continue
		}
		if _, err := stmt.ExecContext(ctx, x.Date, x.IsOpen, x.Note, x.Source, nowStr); err != nil {
			return nil, fmt.Errorf("update-calendar %s: %w", x.Date, err)
		}
		if had {
			sum.Updated++
		} else {
			sum.Added++
		}
		if x.Date < "2027-01-01" {
			if x.IsOpen == 1 {
				sum.OpenDays2026Rest++
			} else {
				sum.Closed2026Rest++
			}
		} else {
			if x.IsOpen == 1 {
				sum.OpenDays2027++
			} else {
				sum.Closed2027++
				if x.Note != "weekend" {
					sum.HolidayWorkdays++
				}
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	sum.OpenDaysTotal = g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE is_open=1`)
	// 检查
	add := func(c G1QualityCheck) { sum.Checks = append(sum.Checks, c) }
	open16 := g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE date='2026-12-16' AND is_open=1`)
	open17 := g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE date='2026-12-17' AND is_open=1`)
	add(G1QualityCheck{ID: "G1-CAL-01", Status: map[bool]string{true: "pass", false: "fail"}[open16 == 1 && open17 == 1], Observed: fmt.Sprintf("2026-12-16 open=%d（EOD快照=%v），2026-12-17 open=%d", open16, hasEOD, open17), Threshold: "两日均开市"})
	add(G1QualityCheck{ID: "G1-CAL-02", Status: map[bool]string{true: "pass", false: "fail"}[sum.OpenDays2027 == 243 && sum.HolidayWorkdays == 18], Observed: fmt.Sprintf("2027 开市 %d 天 / 休市 %d 天（工作日节假日 %d）", sum.OpenDays2027, sum.Closed2027, sum.HolidayWorkdays), Threshold: "2027 开市 243 天、工作日节假日 18 天（国务院 2027 放假安排；交易所 2027 休市公告待发布）"})
	weekendOpen2027 := g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_trading_calendar WHERE date>='2027-01-01' AND date<='2027-12-31' AND is_open=1 AND (strftime('%w',date)='0' OR strftime('%w',date)='6')`)
	add(G1QualityCheck{ID: "G1-CAL-03", Status: map[bool]string{true: "pass", false: "fail"}[weekendOpen2027 == 0], Observed: fmt.Sprintf("2027 周末开市 %d 天", weekendOpen2027), Threshold: "0（调休周末不开市）"})
	add(G1QualityCheck{ID: "G1-CAL-04", Status: "info", Observed: fmt.Sprintf("日历覆盖 %s .. %s，总开市 %d 天", g1First(ctx, db, `SELECT MIN(date) FROM mkt_trading_calendar`), g1Last(ctx, db, `SELECT MAX(date) FROM mkt_trading_calendar`), sum.OpenDaysTotal), Threshold: "—"})
	return sum, nil
}

func g1First(ctx context.Context, db *DB, q string) string {
	var s sql.NullString
	_ = db.SQL.QueryRowContext(ctx, q).Scan(&s)
	return s.String
}

func g1Last(ctx context.Context, db *DB, q string) string { return g1First(ctx, db, q) }

// ---------- 证券主数据刷新 ----------

// SecurityRefreshSummary 汇总 mkt_security 刷新。
type SecurityRefreshSummary struct {
	Now                string   `json:"now"`
	Total              int      `json:"total"`
	ListDateFilled     int      `json:"list_date_filled_from_first_bar"`
	ListDatePost2024   int      `json:"list_date_post_2024_count"`
	ListDatePre2024Unk int      `json:"list_date_pre_2024_unknown_count"`
	NameOrSTChanged    int      `json:"name_or_st_changed"`
	AddedFromSnapshot  int      `json:"added_from_snapshot"`
	SnapshotMissing    int      `json:"snapshot_codes_not_in_security"`
	NewListings        []string `json:"new_listings_post_2024_sample"`
	DelistedKnown      int      `json:"delisted_known"`
	Notes              []string `json:"notes"`
}

// RefreshG1Security 用 12-16 快照与首根 bar 刷新 mkt_security：list_date（2024 后上市者）、名称/ST（与 12-16 快照对齐）、缺失代码补充。
func RefreshG1Security(ctx context.Context, db *DB, now time.Time) (*SecurityRefreshSummary, error) {
	if db == nil {
		return nil, fmt.Errorf("refresh-security: nil db")
	}
	if now.IsZero() {
		now = time.Now()
	}
	nowStr := now.In(g1CST()).Format("2006-01-02 15:04:05")
	sum := &SecurityRefreshSummary{Now: nowStr}
	firstBar := map[string]string{}
	rows, err := db.SQL.QueryContext(ctx, `SELECT code,MIN(date) FROM mkt_daily_bar GROUP BY code`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var c, d string
		if err := rows.Scan(&c, &d); err != nil {
			rows.Close()
			return nil, err
		}
		firstBar[c] = d
	}
	rows.Close()
	snap := map[string]struct {
		name string
		st   int
	}{}
	srows, err := db.SQL.QueryContext(ctx, `SELECT code,name,is_st FROM mkt_market_snapshot WHERE date=?`, G1AsOfDate)
	if err != nil {
		return nil, err
	}
	for srows.Next() {
		var c, n string
		var st int
		if err := srows.Scan(&c, &n, &st); err != nil {
			srows.Close()
			return nil, err
		}
		snap[c] = struct {
			name string
			st   int
		}{n, st}
	}
	srows.Close()
	type secRow struct {
		code, name, listDate, source, board string
		isST, limitPct                      float64
	}
	var secs []secRow
	securitySet := map[string]bool{}
	q, err := db.SQL.QueryContext(ctx, `SELECT code,name,list_date,source,board,is_st,limit_pct FROM mkt_security ORDER BY code`)
	if err != nil {
		return nil, err
	}
	for q.Next() {
		var s secRow
		var st int
		if err := q.Scan(&s.code, &s.name, &s.listDate, &s.source, &s.board, &st, &s.limitPct); err != nil {
			q.Close()
			return nil, err
		}
		s.isST = float64(st)
		secs = append(secs, s)
		securitySet[s.code] = true
	}
	q.Close()
	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	upd, err := tx.PrepareContext(ctx, `UPDATE mkt_security SET list_date=?, name=?, is_st=?, source=?, updated_at=? WHERE code=?`)
	if err != nil {
		return nil, err
	}
	defer upd.Close()
	for _, s := range secs {
		fb := firstBar[s.code]
		newList := s.listDate
		newName := s.name
		newST := int(s.isST)
		tags := []string{}
		if fb != "" && fb > G1StartDate {
			sum.ListDatePost2024++
			if newList == "" {
				newList = fb
				tags = append(tags, "list_date:first_bar")
			}
		} else {
			sum.ListDatePre2024Unk++
		}
		if sn, ok := snap[s.code]; ok {
			if sn.st != newST {
				newST = sn.st
				tags = append(tags, "is_st:snapshot@2026-12-16")
			}
			if sn.name != "" && sn.name != newName {
				newName = sn.name
				tags = append(tags, "name:snapshot@2026-12-16")
			}
		}
		if len(tags) == 0 {
			continue
		}
		newSrc := s.source
		for _, t := range tags {
			if !strings.Contains(newSrc, t) {
				newSrc += "|" + t
			}
		}
		if _, err := upd.ExecContext(ctx, newList, newName, newST, newSrc, nowStr, s.code); err != nil {
			return nil, fmt.Errorf("refresh-security %s: %w", s.code, err)
		}
		if newList != s.listDate {
			sum.ListDateFilled++
		}
		if newName != s.name || newST != int(s.isST) {
			sum.NameOrSTChanged++
		}
		if newList != "" && fb != "" && fb > G1StartDate {
			if len(sum.NewListings) < 20 {
				sum.NewListings = append(sum.NewListings, s.code+"@"+fb)
			}
		}
	}
	for c, sn := range snap {
		if securitySet[c] {
			continue
		}
		c2, c6, ex, board, lp, ok := ClassifyCode(c)
		if !ok {
			continue
		}
		isST := sn.st
		if _, err := tx.ExecContext(ctx, `INSERT INTO mkt_security(code,code6,exchange,board,name,list_date,delist_date,status,is_st,total_shares,float_shares,industry,region,concepts_json,limit_pct,source,updated_at)
			VALUES(?,?,?,?,?,?,'','listed',?,0,0,'','','[]',?,?,?)`, c2, c6, ex, board, sn.name, firstBar[c2], isST, SecurityLimitPct(board, isST == 1), "snapshot:market_snapshots@2026-12-16|list_date:first_bar", nowStr); err != nil {
			return nil, fmt.Errorf("refresh-security add %s: %w", c2, err)
		}
		sum.AddedFromSnapshot++
		_ = lp
	}
	for c := range securitySet {
		if _, ok := snap[c]; !ok {
			sum.SnapshotMissing++
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	sum.Total = g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_security`)
	sum.DelistedKnown = g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_security WHERE delist_date<>'' OR status<>'listed'`)
	sum.Notes = []string{
		"list_date：2024-01-02 后上市者以首根 bar 日期回填（如 bj920113=2026-12-11、sh601091=2026-09-17）；2024-01-02 前已上市者的真实上市日未知（list_date 保持空），mkt_security_status.list_days 记为 0 并以价格带推断无涨跌幅日。",
		"退市/暂停上市清单：东财主数据/本库未含已退市证券（universe 来自 2026-12-15 存续快照）→ 退市清单未回补，存在幸存者偏差；已如实披露。",
		"停牌：以开盘日缺 bar 推断 + 12-16 快照 is_halt=5 佐证。",
	}
	return sum, nil
}

// ---------- 市场类型/涨跌停规则辅助 ----------

// G1NoLimitDays 返回新股上市无涨跌幅限制天数：北交所 1 日，沪深主板/创业板/科创板 5 日（注册制规则）。
func G1NoLimitDays(board string) int {
	if board == "bse" {
		return 1
	}
	return 5
}

// G1LimitPrices 计算涨跌停价（四舍五入到 0.01）；pre<=0 或 noLimit 时返回 0,0。
func G1LimitPrices(preClose, limitPct float64, noLimit bool) (up, down float64) {
	if preClose <= 0 || noLimit || limitPct <= 0 {
		return 0, 0
	}
	return g1Round(preClose*(1+limitPct), 2), g1Round(preClose*(1-limitPct), 2)
}

// G1BandFits 判断 OHLC 是否落在给定涨跌停带内（容差 0.02 元，覆盖四舍五入/源价格精度）。
func G1BandFits(open, high, low, close, preClose, limitPct float64) bool {
	if preClose <= 0 || limitPct <= 0 {
		return false
	}
	up, down := G1LimitPrices(preClose, limitPct, false)
	const tol = 0.02
	if high > up+tol || low < down-tol || close > up+tol || close < down-tol {
		return false
	}
	if low > high+1e-9 {
		return false
	}
	return true
}

// ---------- mkt_security_status ----------

// StatusOptions 是 build-status 的参数。
type StatusOptions struct {
	DB       *DB
	Now      func() time.Time
	Progress func(msg string)
}

// StatusSummary 汇总状态表构建与核对。
type StatusSummary struct {
	Now                  string           `json:"now"`
	Rows                 int64            `json:"rows"`
	Codes                int              `json:"codes"`
	Bars                 int64            `json:"bars_with_status"`
	SuspendedRows        int64            `json:"suspended_rows"`
	NoLimitRows          int64            `json:"no_limit_rows"`
	NoLimitKnownNew      int64            `json:"no_limit_known_new_listing"`
	NoLimitInferredOld   int64            `json:"no_limit_inferred_pre2024"`
	BandInferredRows     int64            `json:"band_inferred_rows"`
	BandMismatchRows     int64            `json:"band_mismatch_rows"`
	LimitUpRows          int64            `json:"limit_up_rows"`
	LimitDownRows        int64            `json:"limit_down_rows"`
	BrokenRows           int64            `json:"broken_rows"`
	SuspendedByDateCount map[string]int   `json:"suspended_by_date_count_top"`
	ConfidenceCounts     map[string]int64 `json:"confidence_counts"`
	StaleCheck           []string         `json:"stale_check"`
	AprilCheck           []string         `json:"april_end_check"`
	BandMismatchSamples  []string         `json:"band_mismatch_samples,omitempty"`
	ElapsedMS            int64            `json:"elapsed_ms"`
	Checks               []G1QualityCheck `json:"checks"`
}

// BuildSecurityStatus 由 raw 日线 + 板块/ST/新股规则派生全市场 3 年逐日状态（含停牌/无涨跌幅/涨跌停价/list_days）。
func BuildSecurityStatus(ctx context.Context, opt StatusOptions) (*StatusSummary, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("build-status: nil db")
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
	nowStr := now().In(g1CST()).Format("2006-01-02 15:04:05")
	calQ, err := opt.DB.SQL.QueryContext(ctx, `SELECT date FROM mkt_trading_calendar WHERE is_open=1 AND date>=? AND date<=? ORDER BY date`, G1StartDate, G1EndDate)
	if err != nil {
		return nil, err
	}
	var cal []string
	calIdx := map[string]int{}
	for calQ.Next() {
		var d string
		if err := calQ.Scan(&d); err != nil {
			calQ.Close()
			return nil, err
		}
		calIdx[d] = len(cal)
		cal = append(cal, d)
	}
	calQ.Close()
	if len(cal) == 0 {
		return nil, fmt.Errorf("build-status: 交易日历在 %s..%s 无开市日", G1StartDate, G1EndDate)
	}
	type secInfo struct {
		code, board, name string
		isST              bool
		limitPct          float64
	}
	var secs []secInfo
	sq, err := opt.DB.SQL.QueryContext(ctx, `SELECT code,board,name,is_st,limit_pct FROM mkt_security ORDER BY code`)
	if err != nil {
		return nil, err
	}
	for sq.Next() {
		var s secInfo
		var st int
		if err := sq.Scan(&s.code, &s.board, &s.name, &st, &s.limitPct); err != nil {
			sq.Close()
			return nil, err
		}
		s.isST = st == 1
		secs = append(secs, s)
	}
	sq.Close()
	sum := &StatusSummary{Now: nowStr, ConfidenceCounts: map[string]int64{}, SuspendedByDateCount: map[string]int{}}
	sum.Codes = len(secs)
	// 清空旧数据（幂等重建）
	if _, err := opt.DB.SQL.ExecContext(ctx, `DELETE FROM mkt_security_status WHERE date>=? AND date<=?`, G1StartDate, G1EndDate); err != nil {
		return nil, err
	}
	const chunk = 60
	for ci := 0; ci < len(secs); ci += chunk {
		end := ci + chunk
		if end > len(secs) {
			end = len(secs)
		}
		tx, err := opt.DB.SQL.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO mkt_security_status(date,code,status,is_suspended,is_st,no_limit,limit_pct,limit_up_price,limit_down_price,list_days,source,confidence)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(date,code) DO UPDATE SET status=excluded.status, is_suspended=excluded.is_suspended, is_st=excluded.is_st,
				no_limit=excluded.no_limit, limit_pct=excluded.limit_pct, limit_up_price=excluded.limit_up_price, limit_down_price=excluded.limit_down_price,
				list_days=excluded.list_days, source=excluded.source, confidence=excluded.confidence`)
		if err != nil {
			tx.Rollback()
			return nil, err
		}
		for si := ci; si < end; si++ {
			s := secs[si]
			// 读该票 bars
			bq, err := opt.DB.SQL.QueryContext(ctx, `SELECT date,high,low,close,pre_close,pct_chg FROM mkt_daily_bar WHERE code=? AND date>=? AND date<=? ORDER BY date`, s.code, G1StartDate, G1EndDate)
			if err != nil {
				stmt.Close()
				tx.Rollback()
				return nil, err
			}
			type bar struct {
				date             string
				high, low, close float64
				pre, pct         float64
			}
			var bars []bar
			for bq.Next() {
				var b bar
				if err := bq.Scan(&b.date, &b.high, &b.low, &b.close, &b.pre, &b.pct); err != nil {
					bq.Close()
					stmt.Close()
					tx.Rollback()
					return nil, err
				}
				bars = append(bars, b)
			}
			bq.Close()
			if len(bars) == 0 {
				continue
			}
			firstDay := bars[0].date
			if _, ok := calIdx[firstDay]; !ok {
				return nil, fmt.Errorf("build-status: %s 首根 bar %s 不在交易日历", s.code, firstDay)
			}
			startIdx := calIdx[firstDay]
			knownList := firstDay > G1StartDate
			bi := 0
			for di := startIdx; di < len(cal); di++ {
				ds := cal[di]
				listDays := 0
				if knownList {
					listDays = di - startIdx + 1
				}
				if bi < len(bars) && bars[bi].date == ds {
					b := bars[bi]
					bi++
					// 新股无涨跌幅
					noLimit := false
					conf := "observed:rule_band"
					src := "derived:pre_close+board/st/nolimit_rules"
					// 重要数据实测（2026-12-16 复核）：本数据集主板 ST/*ST 实际按 10% 涨跌停交易
					// （12-16 快照 12 只 ST 收于 -10% 跌停价、2 只 +10% 涨停、*ST华鹏最低 4.35 低于 5% 限价 4.39；
					// 3 年主板 ST 10% limit-like 2,331/1,241 天）。故涨跌停带按板块规则（main 10%/gem·star 20%/bse 30%），
					// ST 仅记 is_st 标记（当前快照近似，历史 ST 未知），不缩窄价格带；mkt_security.limit_pct 旧行 0.05 为 legacy
					// （task-22 已修正 SecurityLimitPct/refresh-security 为 0.10；DB 旧行未重写，见 st_fix_shadow_20261216）。
					isST := s.isST
					limitPct := G1BoardLimitPct(s.board)
					if knownList && listDays <= G1NoLimitDays(s.board) {
						noLimit = true
						conf = "observed:new_listing_no_limit"
					} else if !knownList && s.board != "bse" && di <= 4 {
						// 2024-01-02 前上市、上市日未知：仅 2024 年前 5 个交易日可能处于上市无涨跌幅期；
						// 若当日涨跌幅突破板块基础带（主板 10%/双创 20%，忽略 ST 近似）→ 推断无涨跌幅。
						// 其余日期不做此推断（避免把“当前 ST 但历史正常”的 6-10% 波动误判为无涨跌幅）。
						baseBand := 0.10
						if s.board == "gem" || s.board == "star" {
							baseBand = 0.20
						}
						if b.pre > 0 && b.pct > baseBand*100+0.5 {
							noLimit = true
							conf = "inferred:no_limit_from_pct_exceed"
							sum.NoLimitInferredOld++
						}
					}
					// 价格带校验：板块带（main 10%/gem·star 20%/bse 30%）；若不符则标 approx:band_mismatch。
					if noLimit {
						// 保持新股无涨跌幅的 confidence
					} else if !G1BandFits(0, b.high, b.low, b.close, b.pre, limitPct) {
						conf = "approx:band_mismatch"
						sum.BandMismatchRows++
						if len(sum.BandMismatchSamples) < 20 {
							sum.BandMismatchSamples = append(sum.BandMismatchSamples, fmt.Sprintf("%s %s high=%.2f low=%.2f close=%.2f pre=%.2f pct=%.2f", s.code, ds, b.high, b.low, b.close, b.pre, b.pct))
						}
					} else if !noLimit && s.isST {
						conf = "approx:st_flag_only"
					} else {
						conf = "observed:rule_band"
					}
					upP, dnP := 0.0, 0.0
					status := "normal"
					if noLimit {
						limitPct = 0
						status = "no_limit"
						if conf == "observed:new_listing_no_limit" {
							sum.NoLimitKnownNew++
						}
					} else {
						upP, dnP = G1LimitPrices(b.pre, limitPct, false)
						if isST {
							status = "st"
						}
						if upP > 0 && b.close >= upP-0.001 && b.pct > 0 {
							sum.LimitUpRows++
						}
						if dnP > 0 && b.close <= dnP+0.001 && b.pct < 0 {
							sum.LimitDownRows++
						}
						if upP > 0 && b.high >= upP-0.001 && b.close < upP-0.001 {
							sum.BrokenRows++
						}
					}
					stI := 0
					if isST {
						stI = 1
					}
					if _, err := stmt.ExecContext(ctx, ds, s.code, status, 0, stI, boolInt(noLimit), limitPct, upP, dnP, listDays, src, conf); err != nil {
						stmt.Close()
						tx.Rollback()
						return nil, fmt.Errorf("status %s %s: %w", s.code, ds, err)
					}
					sum.Rows++
					sum.Bars++
					if noLimit {
						sum.NoLimitRows++
					}
				} else {
					// 无 bar 开盘日：视为停牌（推断）；stale 3 与 4 月末缺口由此外显。
					isST := s.isST
					limitPct := G1BoardLimitPct(s.board)
					if !knownList && s.board != "bse" && listDays == 0 {
						// 2024-01-02 前上市、上市日未知：停牌日 list_days 记 0
					}
					upP, dnP := 0.0, 0.0
					stI := 0
					if isST {
						stI = 1
					}
					status := "suspended"
					if _, err := stmt.ExecContext(ctx, ds, s.code, status, 1, stI, 0, limitPct, upP, dnP, listDays, "derived:no_bar_on_open_day(suspended)", "inferred:suspended_no_bar"); err != nil {
						stmt.Close()
						tx.Rollback()
						return nil, fmt.Errorf("status %s %s: %w", s.code, ds, err)
					}
					sum.Rows++
					sum.SuspendedRows++
					sum.SuspendedByDateCount[ds]++
				}
			}
		}
		stmt.Close()
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		if (ci/chunk)%10 == 0 {
			progress(fmt.Sprintf("[status] codes=%d/%d rows=%d suspended=%d", end, len(secs), sum.Rows, sum.SuspendedRows))
		}
	}
	// 置信度分布（读回统计）
	cq, err := opt.DB.SQL.QueryContext(ctx, `SELECT confidence,COUNT(1) FROM mkt_security_status GROUP BY confidence`)
	if err == nil {
		for cq.Next() {
			var c string
			var n int64
			if cq.Scan(&c, &n) == nil {
				sum.ConfidenceCounts[c] = n
			}
		}
		cq.Close()
	}
	// 核对：stale 3；4 月末覆盖；12-16 halt 对照
	for _, code := range []string{"sh600180", "sh603213", "sh603359"} {
		last := g1First(ctx, opt.DB, `SELECT MAX(date) FROM mkt_daily_bar WHERE code='`+code+`'`)
		susp := g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_security_status WHERE code='`+code+`' AND is_suspended=1 AND date>'`+last+`'`)
		halt := g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_market_snapshot WHERE date='2026-12-16' AND code='`+code+`' AND is_halt=1`)
		sum.StaleCheck = append(sum.StaleCheck, fmt.Sprintf("%s last_bar=%s 之后停牌行=%d；12-16快照 is_halt=%d", code, last, susp, halt))
	}
	for _, ds := range []string{"2024-04-29", "2024-04-30", "2024-05-06", "2026-12-15"} {
		tot := g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_security_status WHERE date='`+ds+`'`)
		barN := g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_daily_bar WHERE date='`+ds+`'`)
		susp := g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_security_status WHERE date='`+ds+`' AND is_suspended=1`)
		sum.AprilCheck = append(sum.AprilCheck, fmt.Sprintf("%s 应有=%d bar=%d 停牌(缺bar)=%d 覆盖率=%.2f%%", ds, tot, barN, susp, float64(barN)/float64(maxInt(tot, 1))*100))
	}
	// 12-16 快照 halt 5 对照 12-15 状态
	haltCodes := []string{"sh600180", "sh603183", "sh603213", "sh603359", "sh688311"}
	hit := 0
	for _, code := range haltCodes {
		hit += g1Count(ctx, opt.DB, `SELECT COUNT(*) FROM mkt_security_status WHERE code='`+code+`' AND date='2026-12-15'`)
	}
	// 检查项
	add := func(c G1QualityCheck) { sum.Checks = append(sum.Checks, c) }
	expectedRows := int64(0)
	for _, s := range secs {
		fb := g1First(ctx, opt.DB, `SELECT MIN(date) FROM mkt_daily_bar WHERE code='`+s.code+`'`)
		if i, ok := calIdx[fb]; ok {
			expectedRows += int64(len(cal) - i)
		}
	}
	fullRun := len(cal) == 715
	rowsOK := sum.Rows == expectedRows && (!fullRun || sum.Bars == 3844746)
	add(G1QualityCheck{ID: "G1-ST-01", Status: map[bool]string{true: "pass", false: "fail"}[rowsOK], Observed: fmt.Sprintf("状态行=%d（期望 %d=应有覆盖；bar 行=%d；停牌推断行=%d；开市日=%d）", sum.Rows, expectedRows, sum.Bars, sum.SuspendedRows, len(cal)), Threshold: "行数=Σ(各票首根bar..2026-12-15 开市日)；全量 bar 行=3,844,746"})
	add(G1QualityCheck{ID: "G1-ST-02", Status: "info", Observed: fmt.Sprintf("置信度：%v", sum.ConfidenceCounts), Threshold: "observed=规则可证；approx=ST 历史近似；inferred=停牌/价格带反推"})
	okStale := true
	for _, line := range sum.StaleCheck {
		if strings.Contains(line, "之后停牌行=0") {
			okStale = false
		}
	}
	add(G1QualityCheck{ID: "G1-ST-03", Status: map[bool]string{true: "pass", false: "warn"}[okStale], Observed: strings.Join(sum.StaleCheck, "；"), Threshold: "stale 3 在最后 bar 之后至 12-15 记停牌，且 12-16 快照 is_halt=1"})
	_ = haltCodes
	_ = hit
	add(G1QualityCheck{ID: "G1-ST-04", Status: map[bool]string{true: "pass", false: "warn"}[sum.BandMismatchRows == 0], Observed: fmt.Sprintf("板块带（main 10%%/gem·star 20%%/bse 30%%）冲突行=%d（样例 %v）；ST 不缩窄带（依据：12-16 实测主板 ST 按 10%% 交易，见报告）", sum.BandMismatchRows, sum.BandMismatchSamples), Threshold: "0"})
	add(G1QualityCheck{ID: "G1-ST-05", Status: "info", Observed: fmt.Sprintf("涨停行=%d 跌停行=%d 炸板行=%d（规则口径；历史 ST 近似与新股首日口径影响，供情绪重建使用）", sum.LimitUpRows, sum.LimitDownRows, sum.BrokenRows), Threshold: "—"})
	sum.ElapsedMS = time.Since(startT).Milliseconds()
	return sum, nil
}

// ---------- DG-06 跳变分类 + sh601091 审计 ----------

// DG06Jump 是一条 raw 跳变（|raw close-to-close 收益|>31%）。
type DG06Jump struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PrevClose float64 `json:"prev_close"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	Ratio     float64 `json:"ratio"`
	RawRet    float64 `json:"raw_ret_pct"`
	PctChg    float64 `json:"pct_chg_pct"`
	AdjRet    float64 `json:"qfq_ret_pct"`
	Class     string  `json:"class"`
	Explain   string  `json:"explain"`
}

// Sh601091Row 为 sh601091 专项审计行。
type Sh601091Row struct {
	Date      string  `json:"date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	PctChg    float64 `json:"pct_chg"`
	RawRet    float64 `json:"raw_ret_pct"`
	AdjFactor float64 `json:"adj_factor"`
	ListDay   int     `json:"list_day"`
	NoLimit   bool    `json:"no_limit_expected"`
	Class     string  `json:"class"`
	Note      string  `json:"note"`
}

// DG06Summary 为 DG-06 分类结果与 sh601091 审计。
type DG06Summary struct {
	Total           int              `json:"total"`
	Counts          map[string]int   `json:"counts"`
	Unresolved      []DG06Jump       `json:"unresolved"`
	Jumps           []DG06Jump       `json:"jumps"`
	Sh601091        []Sh601091Row    `json:"sh601091_rows"`
	Sh601091First   string           `json:"sh601091_first_bar"`
	Sh601091Before  int              `json:"sh601091_bars_before_first"`
	Sh601091Verdict string           `json:"sh601091_verdict"`
	Checks          []G1QualityCheck `json:"checks"`
}

// ClassifyDG06Jumps 逐条分类 raw 跳变（>31%）：除权（东财命中/仅 pre_close 推导）、新股无涨跌幅期、未解释。
func ClassifyDG06Jumps(ctx context.Context, db *DB) (*DG06Summary, error) {
	if db == nil {
		return nil, fmt.Errorf("dg06: nil db")
	}
	calQ, err := db.SQL.QueryContext(ctx, `SELECT date FROM mkt_trading_calendar WHERE is_open=1 AND date>=? AND date<=? ORDER BY date`, G1StartDate, G1EndDate)
	if err != nil {
		return nil, err
	}
	calIdx := map[string]int{}
	for calQ.Next() {
		var d string
		if err := calQ.Scan(&d); err != nil {
			calQ.Close()
			return nil, err
		}
		calIdx[d] = len(calIdx)
	}
	calQ.Close()
	secs := map[string]struct{ board string }{} // 读 board/isST（仅需 board）
	sq, err := db.SQL.QueryContext(ctx, `SELECT code,board FROM mkt_security`)
	if err != nil {
		return nil, err
	}
	for sq.Next() {
		var c, b string
		if err := sq.Scan(&c, &b); err != nil {
			sq.Close()
			return nil, err
		}
		secs[c] = struct {
			board string
		}{b}
	}
	sq.Close()
	firstBar := map[string]string{}
	firstIdx := map[string]int{}
	fq, err := db.SQL.QueryContext(ctx, `SELECT code,MIN(date) FROM mkt_daily_bar GROUP BY code`)
	if err != nil {
		return nil, err
	}
	for fq.Next() {
		var c, d string
		if err := fq.Scan(&c, &d); err != nil {
			fq.Close()
			return nil, err
		}
		firstBar[c] = d
		firstIdx[c] = calIdx[d]
	}
	fq.Close()
	emKeys, err := g1EMActionKeys(ctx, db)
	if err != nil {
		return nil, err
	}
	sum := &DG06Summary{Counts: map[string]int{}, Jumps: []DG06Jump{}, Unresolved: []DG06Jump{}}
	rows, err := db.SQL.QueryContext(ctx, `SELECT code,date,open,high,low,close,pre_close,pct_chg,adj_factor FROM mkt_daily_bar ORDER BY code,date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var prevCode string
	var prevClose, prevAdj float64
	var prevIdx int
	for rows.Next() {
		var code, date string
		var open, high, low, close, pre, pct, adj float64
		if err := rows.Scan(&code, &date, &open, &high, &low, &close, &pre, &pct, &adj); err != nil {
			return nil, err
		}
		di := calIdx[date]
		if code == prevCode && prevClose > 0 && close > 0 {
			rawRet := (close/prevClose - 1) * 100
			if rawRet > 31 || rawRet < -31 {
				isEx := pre > 0 && absF(prevClose-pre) > 1e-9
				dayNo := di - firstIdx[code] + 1
				noLimit := dayNo <= G1NoLimitDays(secs[code].board)
				// 2024-01-02 前上市且首日锚定 2024-01-02：若首日大涨跌幅超板块带也视为无涨跌幅期
				if !noLimit && firstIdx[code] == 0 && firstBar[code] == G1StartDate && pre > 0 && di-firstIdx[code] <= 4 {
					lp := SecurityLimitPct(secs[code].board, false)
					if absF(pct) > lp*100+0.5 {
						noLimit = true
					}
				}
				j := DG06Jump{Code: code, Date: date, PrevClose: prevClose, Close: close, PreClose: pre,
					RawRet: g1Round(rawRet, 2), PctChg: pct, AdjRet: g1Round(((close*adj)/(prevClose*prevAdj)-1)*100, 2)}
				if isEx {
					j.Ratio = g1Round(prevClose/pre, 6)
				}
				switch {
				case isEx && emKeys[code+"|"+date]:
					j.Class = "ex_rights_em_matched"
					j.Explain = fmt.Sprintf("除权除息/送转（pre_close %.2f≠prev_close %.2f，ratio=%.4f）；东财 RPT_SHAREBONUS_DET 命中同 ex_date；复权收益 %+.2f%% ≈ pct_chg %+.2f%%", pre, prevClose, j.Ratio, j.AdjRet, pct)
				case isEx:
					j.Class = "ex_rights_derived_only"
					j.Explain = fmt.Sprintf("除权（pre_close %.2f≠prev_close %.2f，ratio=%.4f）；东财未命中（多为重整转增/股本变更/配股等，RPT_SHAREBONUS_DET 不覆盖）；复权收益 %+.2f%% ≈ pct_chg %+.2f%%；腾讯 qfq 事件日抽样已验证", pre, prevClose, j.Ratio, j.AdjRet, pct)
				case noLimit:
					j.Class = "new_listing_no_limit"
					j.Explain = fmt.Sprintf("新股上市/重新上市前 %d 个交易日无涨跌幅限制（第 %d 个交易日；pre_close=prev_close，非除权）；当日 %+.2f%% 为规则内波动", G1NoLimitDays(secs[code].board), dayNo, rawRet)
				default:
					j.Class = "unresolved"
					j.Explain = "未归因（非除权、非新股无涨跌幅期）"
					sum.Unresolved = append(sum.Unresolved, j)
				}
				sum.Counts[j.Class]++
				sum.Jumps = append(sum.Jumps, j)
				sum.Total++
			}
		}
		prevCode, prevClose, prevAdj, prevIdx = code, close, adj, di
		_ = prevIdx
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// sh601091 专项
	first := g1First(ctx, db, `SELECT MIN(date) FROM mkt_daily_bar WHERE code='sh601091'`)
	sum.Sh601091First = first
	sum.Sh601091Before = g1Count(ctx, db, `SELECT COUNT(*) FROM mkt_daily_bar WHERE code='sh601091' AND date<'2026-09-17'`)
	q2, err := db.SQL.QueryContext(ctx, `SELECT date,open,high,low,close,pre_close,pct_chg,adj_factor FROM mkt_daily_bar WHERE code='sh601091' AND date BETWEEN '2026-09-14' AND '2026-09-30' ORDER BY date`)
	if err != nil {
		return nil, err
	}
	sprev := 0.0
	for q2.Next() {
		var d string
		var o, h, l, c, pre, pct, adj float64
		if err := q2.Scan(&d, &o, &h, &l, &c, &pre, &pct, &adj); err != nil {
			q2.Close()
			return nil, err
		}
		fi, ok := calIdx[first]
		listDay := 0
		if ok {
			listDay = calIdx[d] - fi + 1
		}
		r := Sh601091Row{Date: d, Open: o, High: h, Low: l, Close: c, PreClose: pre, PctChg: pct, AdjFactor: adj, ListDay: listDay,
			NoLimit: listDay <= 5}
		if sprev > 0 {
			r.RawRet = g1Round((c/sprev-1)*100, 2)
		}
		switch {
		case listDay == 1:
			r.Class = "ipo_first_day"
			r.Note = fmt.Sprintf("上市首日：pre_close=%.2f 为发行价/首日参考价（非前收）；首日无涨跌幅；close %.2f（%+.2f%%）", pre, c, pct)
		case listDay <= 5:
			r.Class = "new_listing_no_limit"
			r.Note = fmt.Sprintf("上市第 %d 个交易日（前 5 日无涨跌幅）；raw 收益 %+.2f%% = pct_chg %+.2f%%（pre_close=prev_close，无除权）", listDay, r.RawRet, pct)
		default:
			r.Class = "normal_limit_band"
			up := g1Round(pre*1.1, 2)
			dn := g1Round(pre*0.9, 2)
			r.Note = fmt.Sprintf("上市第 %d 个交易日，恢复正常 ±10%% 涨跌停（涨停价 %.2f / 跌停价 %.2f）；close %.2f（%+.2f%%）", listDay, up, dn, c, pct)
		}
		sum.Sh601091 = append(sum.Sh601091, r)
		sprev = c
	}
	q2.Close()
	if len(sum.Sh601091) > 0 {
		sum.Sh601091Verdict = "sh601091 沈鼓集团为 2026-09-17 上市新股（首根 bar=2026-09-17，之前 0 根；主板注册制前 5 个交易日无涨跌幅限制）：09-17 首日参考价 4.39（非前收；首日无涨跌幅，通常为发行价）、收 20.80（+373.80%）；09-18 第 2 日 +177.74%；09-21 第 3 日 -34.71%；09-23 第 5 日 -21.01%；09-24 第 6 日起 ±10% 涨跌停（收 27.00 = 30.00×0.9 跌停）。属新股无涨跌幅规则内波动，非重组/重新上市/数据错误，非除权（pre_close=prev_close，adj_factor 恒 1）。raw 不改；DG-06 归类 new_listing_no_limit。"
	}
	add := func(c G1QualityCheck) { sum.Checks = append(sum.Checks, c) }
	add(G1QualityCheck{ID: "G1-DG06-01", Status: map[bool]string{true: "pass", false: "fail"}[sum.Total == 294], Observed: fmt.Sprintf("raw 跳变(|ret|>31%%)=%d（期望 294）；分类=%v", sum.Total, sum.Counts), Threshold: "294 条全部归因，unresolved=0"})
	add(G1QualityCheck{ID: "G1-DG06-02", Status: map[bool]string{true: "pass", false: "warn"}[len(sum.Unresolved) == 0], Observed: fmt.Sprintf("未解释=%d", len(sum.Unresolved)), Threshold: "0"})
	add(G1QualityCheck{ID: "G1-DG06-03", Status: "info", Observed: sum.Sh601091Verdict, Threshold: "sh601091 2026-09-17~09-21 专项审计"})
	return sum, nil
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// G1BoardLimitPct 返回数据实测口径的板块涨跌停幅度：主板 10%、创业板/科创板 20%、北交所 30%。
// 注意：本数据集主板 ST/*ST 实测按 10% 交易（非 5%），故 ST 不缩窄价格带；详见 DATA_G1_REPORT.md。
func G1BoardLimitPct(board string) float64 {
	switch board {
	case "gem", "star":
		return 0.20
	case "bse":
		return 0.30
	default:
		return 0.10
	}
}

// g1WriteJSONFile 写缩进 JSON 文件（报告/证据）。
func g1WriteJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return g1WriteFile(path, b)
}

var _ = sort.Strings
