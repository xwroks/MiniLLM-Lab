package forwarddata

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	defaultEMClistBase  = "https://push2test.eastmoney.com"
	defaultSinaListBase = "https://vip.stock.finance.sina.com.cn"
	emUniverseFS        = "m:0+t:6,m:0+t:80,m:1+t:2,m:1+t:23,m:0+t:81+s:2048"
)

// QuoteRow 是全市场快照的一行（盘中聚合/竞价 fallback 用）。
type QuoteRow struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	PrevClose float64 `json:"prev_close"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Pct       float64 `json:"pct"`
	Volume    float64 `json:"volume"` // 股
	Amount    float64 `json:"amount"` // 元
}

// MarketFetch 是整市场拉取统计。
type MarketFetch struct {
	Source   string   `json:"source"`
	Pages    int      `json:"pages"`
	RowsRaw  int      `json:"rows_raw"`
	Matched  int      `json:"matched_universe"`
	Universe int      `json:"universe_size"`
	Requests int      `json:"requests"`
	SHAs     []string `json:"page_sha256"`
	Warnings []string `json:"warnings"`
}

func eastmoneyFullCode(code6 string, market float64) string {
	c := strings.TrimSpace(code6)
	if c == "" {
		return ""
	}
	switch {
	case strings.HasPrefix(c, "92"), strings.HasPrefix(c, "43"), strings.HasPrefix(c, "83"), strings.HasPrefix(c, "87"), strings.HasPrefix(c, "4"), strings.HasPrefix(c, "8"):
		return "bj" + c
	case strings.HasPrefix(c, "6"), strings.HasPrefix(c, "9"):
		return "sh" + c
	case strings.HasPrefix(c, "0"), strings.HasPrefix(c, "3"):
		return "sz" + c
	}
	if market == 1 {
		return "sh" + c
	}
	return "sz" + c
}

// FetchEastmoneyMarket 分页拉取东财全市场 clist（本机使用 push2test 镜像；只保留 universe 内代码，
// 过滤测试环境合成证券；真实沪深字段经 12-16 与快照/腾讯对账）。返回 matched 行数。
func FetchEastmoneyMarket(ctx context.Context, f *Fetcher, baseURL string, universe map[string]Security, logf func(string, ...any)) ([]QuoteRow, MarketFetch, error) {
	if baseURL == "" {
		baseURL = defaultEMClistBase
	}
	if logf == nil {
		logf = log.Printf
	}
	mf := MarketFetch{Source: "eastmoney:push2test:clist", Universe: len(universe), SHAs: []string{}, Warnings: []string{}}
	fields := "f2,f3,f5,f6,f12,f13,f14,f15,f16,f17,f18"
	rows := make([]QuoteRow, 0, len(universe))
	seen := map[string]bool{}
	page := 1
	pages := 1
	for page <= pages {
		u := fmt.Sprintf("%s/api/qt/clist/get?pn=%d&pz=100&po=1&np=1&fltt=2&invt=2&fid=f3&fs=%s&fields=%s&ut=%s",
			strings.TrimRight(baseURL, "/"), page, url.QueryEscape(emUniverseFS), fields, emFlowUT)
		res, err := f.Get(ctx, u, map[string]string{"Referer": "https://quote.eastmoney.com/"})
		mf.Requests++
		if err != nil {
			return rows, mf, fmt.Errorf("eastmoney market page %d: %w", page, err)
		}
		var payload struct {
			Data *struct {
				Total int              `json:"total"`
				Diff  []map[string]any `json:"diff"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body, &payload); err != nil {
			return rows, mf, fmt.Errorf("eastmoney market page %d decode: %w", page, err)
		}
		if payload.Data == nil {
			return rows, mf, fmt.Errorf("eastmoney market page %d: empty data", page)
		}
		if page == 1 {
			mf.Pages = (payload.Data.Total + 99) / 100
			if mf.Pages < 1 {
				mf.Pages = 1
			}
			if mf.Pages > 120 {
				mf.Warnings = append(mf.Warnings, fmt.Sprintf("total=%d pages capped 120", payload.Data.Total))
				mf.Pages = 120
			}
			pages = mf.Pages
		}
		mf.SHAs = append(mf.SHAs, res.SHA256)
		for _, item := range payload.Data.Diff {
			mf.RowsRaw++
			code6 := emText(item["f12"])
			code := eastmoneyFullCode(code6, emNum(item["f13"]))
			if code == "" {
				continue
			}
			if _, ok := universe[code]; !ok || seen[code] {
				continue
			}
			seen[code] = true
			price := emNum(item["f2"])
			prev := emNum(item["f18"])
			pct := emNum(item["f3"])
			if pct == 0 && price > 0 && prev > 0 {
				pct = Round2((price/prev - 1) * 100)
			}
			rows = append(rows, QuoteRow{
				Code: code, Name: emText(item["f14"]),
				Price: price, PrevClose: prev, Open: emNum(item["f17"]), High: emNum(item["f15"]), Low: emNum(item["f16"]),
				Pct: pct, Volume: emNum(item["f5"]) * 100, Amount: emNum(item["f6"]),
			})
		}
		page++
	}
	mf.Matched = len(rows)
	logf("market(eastmoney): pages=%d raw=%d matched=%d/%d", mf.Pages, mf.RowsRaw, mf.Matched, mf.Universe)
	return rows, mf, nil
}

// FetchSinaMarket 用新浪 hs_a + hs_bjs 分页拉取全市场（东财失败时兜底；与 EOD 兜底同源）。
func FetchSinaMarket(ctx context.Context, f *Fetcher, baseURL string, universe map[string]Security, logf func(string, ...any)) ([]QuoteRow, MarketFetch, error) {
	if baseURL == "" {
		baseURL = defaultSinaListBase
	}
	if logf == nil {
		logf = log.Printf
	}
	mf := MarketFetch{Source: "sina:hs_a+hs_bjs", Universe: len(universe), SHAs: []string{}, Warnings: []string{}}
	rows := make([]QuoteRow, 0, len(universe))
	seen := map[string]bool{}
	for _, node := range []struct {
		name  string
		pages int
	}{{"hs_a", 57}, {"hs_bjs", 4}} {
		for page := 1; page <= node.pages; page++ {
			u := fmt.Sprintf("%s/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=%d&num=100&sort=symbol&asc=1&node=%s&symbol=&_s_r_a=page", strings.TrimRight(baseURL, "/"), page, node.name)
			res, err := f.Get(ctx, u, map[string]string{"Referer": "https://finance.sina.com.cn/"})
			mf.Requests++
			if err != nil {
				if node.name == "hs_bjs" {
					mf.Warnings = append(mf.Warnings, "hs_bjs_failed:"+clipErr(err))
					break
				}
				return rows, mf, fmt.Errorf("sina market %s page %d: %w", node.name, page, err)
			}
			mf.SHAs = append(mf.SHAs, res.SHA256)
			var list []map[string]any
			if err := json.Unmarshal(res.Body, &list); err != nil {
				return rows, mf, fmt.Errorf("sina market %s page %d decode: %w", node.name, page, err)
			}
			if len(list) == 0 {
				break
			}
			for _, item := range list {
				mf.RowsRaw++
				code := normalizeCNCode(emText(item["symbol"]))
				if code == "" {
					code = normalizeCNCode(emText(item["code"]))
				}
				if code == "" || seen[code] {
					continue
				}
				if _, ok := universe[code]; !ok {
					continue
				}
				seen[code] = true
				price := emNum(item["trade"])
				prev := emNum(item["settlement"])
				pct := emNum(item["changepercent"])
				if pct == 0 && price > 0 && prev > 0 {
					pct = Round2((price/prev - 1) * 100)
				}
				rows = append(rows, QuoteRow{
					Code: code, Name: emText(item["name"]),
					Price: price, PrevClose: prev, Open: emNum(item["open"]), High: emNum(item["high"]), Low: emNum(item["low"]),
					Pct: pct, Volume: emNum(item["volume"]), Amount: emNum(item["amount"]),
				})
			}
			if len(list) < 100 {
				break
			}
		}
	}
	mf.Matched = len(rows)
	logf("market(sina): requests=%d raw=%d matched=%d/%d", mf.Requests, mf.RowsRaw, mf.Matched, mf.Universe)
	return rows, mf, nil
}

func emText(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		if x == math.Trunc(x) {
			return fmt.Sprintf("%.0f", x)
		}
		return fmt.Sprintf("%v", x)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func emNum(v any) float64 {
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
		f, err := parseFloat(x)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}

// IntradayAgg 是 mkt_intraday_aggregate 一行。
type IntradayAgg struct {
	Date       string  `json:"date"`
	TS         string  `json:"ts"`
	Session    string  `json:"session"`
	Universe   int     `json:"universe"`
	Up         int     `json:"up"`
	Down       int     `json:"down"`
	Flat       int     `json:"flat"`
	LimitUp    int     `json:"limit_up"`
	LimitDown  int     `json:"limit_down"`
	Broken     int     `json:"broken"`
	Amount     float64 `json:"amount"`
	MedianPct  float64 `json:"median_pct"`
	Halted     int     `json:"halted_excluded"`
	Source     string  `json:"source"`
	CapturedAt string  `json:"captured_at"`
}

// AggregateQuotes 把全市场快照聚合为盘中一行（快照口径；不落逐票）。
// 口径：universe=有效报价命中数；halted（成交量为 0 且成交额为 0）不计入 up/down/flat；
// up/down/flat 按 pct 符号；涨停/跌停/炸板按 board/ST 涨跌幅与 prev_close 规则近似（新股前 5 日无涨跌停）；
// median_pct 为剔除 halted 后的中位数；amount 为全量成交额之和。
func AggregateQuotes(date, ts, source, capturedAt string, rows []QuoteRow, secMap map[string]Security, openDates []string) IntradayAgg {
	agg := IntradayAgg{Date: date, TS: ts, Source: source, CapturedAt: capturedAt}
	if ts < "11:31" {
		agg.Session = "morning"
	} else {
		agg.Session = "afternoon"
	}
	var pcts []float64
	for _, r := range rows {
		if r.Price <= 0 {
			continue
		}
		agg.Universe++
		agg.Amount += r.Amount
		halted := r.Volume <= 0 && r.Amount <= 0
		if halted {
			agg.Halted++
		} else {
			switch {
			case r.Pct > 0:
				agg.Up++
			case r.Pct < 0:
				agg.Down++
			default:
				agg.Flat++
			}
			pcts = append(pcts, r.Pct)
		}
		// 涨跌停/炸板判定（仅非停牌、有效 prev_close）。
		if halted || r.PrevClose <= 0 {
			continue
		}
		sec := secMap[r.Code]
		noLimit := IsNewNoLimit(sec.ListDate, date, openDates)
		upPx, downPx, ok := LimitPrices(r.PrevClose, sec, noLimit)
		if !ok {
			continue
		}
		tol := 0.005
		switch {
		case r.Price >= upPx-tol:
			agg.LimitUp++
		case r.Price <= downPx+tol:
			agg.LimitDown++
		case r.High >= upPx-tol && r.Price < upPx-tol:
			agg.Broken++
		}
	}
	if len(pcts) > 0 {
		sort.Float64s(pcts)
		if len(pcts)%2 == 1 {
			agg.MedianPct = Round4(pcts[len(pcts)/2])
		} else {
			agg.MedianPct = Round4((pcts[len(pcts)/2-1] + pcts[len(pcts)/2]) / 2)
		}
	}
	agg.Amount = math.Round(agg.Amount)
	return agg
}

// IntradayOptions 是盘中 3 分钟聚合采集参数。
type IntradayOptions struct {
	DB           *DB
	OutDir       string
	Date         string
	TS           string // 单次模式：指定 ts（HH:MM）；空则用当前时间对齐到 3 分钟槽
	Once         bool
	Loop         bool
	DryRun       bool
	AllowOutside bool
	ReplayFromDB bool // 用 DB 中 date 的收盘快照重放聚合（只读验证，不落库）
	QPS          float64
	MaxAttempts  int
	EMBaseURL    string
	SinaBaseURL  string
	Logf         func(format string, args ...any)
}

// IntradayRun 是盘中采集汇总。
type IntradayRun struct {
	RunID         string         `json:"run_id"`
	Date          string         `json:"date"`
	Source        string         `json:"source"`
	Mode          string         `json:"mode"`
	StartedAt     string         `json:"started_at"`
	FinishedAt    string         `json:"finished_at"`
	ElapsedMS     int64          `json:"elapsed_ms"`
	SlotsOK       int            `json:"slots_ok"`
	SlotsFail     int            `json:"slots_fail"`
	SlotsMissed   int            `json:"slots_missed"`
	RowsTotal     int            `json:"rows_total"`
	Warnings      []string       `json:"warnings"`
	LastAgg       *IntradayAgg   `json:"last_agg,omitempty"`
	Aggs          []IntradayAgg  `json:"aggs,omitempty"`
	DryRun        bool           `json:"dry_run"`
	ReplayCompare *ReplayCompare `json:"replay_compare,omitempty"`
}

// ReplayCompare 是用 DB 收盘快照重放聚合与 mkt_market_breadth_daily 的对账。
type ReplayCompare struct {
	BreadthDate      string  `json:"breadth_date"`
	BreadthSource    string  `json:"breadth_source"`
	BreadthUniverse  int     `json:"breadth_universe"`
	BreadthUp        int     `json:"breadth_up"`
	BreadthDown      int     `json:"breadth_down"`
	BreadthFlat      int     `json:"breadth_flat"`
	BreadthHalted    int     `json:"breadth_halted"`
	BreadthLimitUp   int     `json:"breadth_limit_up"`
	BreadthLimitDown int     `json:"breadth_limit_down"`
	BreadthBroken    int     `json:"breadth_broken"`
	BreadthAmount    float64 `json:"breadth_amount"`
	BreadthMedianPct float64 `json:"breadth_median_pct"`
	AggAmount        float64 `json:"agg_amount"`
	AggMedianPct     float64 `json:"agg_median_pct"`
	MatchUniverse    bool    `json:"match_universe"`
	MatchUpDownFlat  bool    `json:"match_up_down_flat"`
	MatchLimitPool   bool    `json:"match_limit_pool"`
	MatchAmount      bool    `json:"match_amount"`
	MatchMedian      bool    `json:"match_median_pct"`
	Note             string  `json:"note"`
}

// IntradaySlots 返回一个交易日 09:30–11:30 / 13:00–15:00 的 3 分钟槽（HH:MM），共 82 个。
func IntradaySlots() []string {
	var out []string
	add := func(startMin, endMin int) {
		for m := startMin; m <= endMin; m += 3 {
			out = append(out, fmt.Sprintf("%02d:%02d", m/60, m%60))
		}
	}
	add(9*60+30, 11*60+30)
	add(13*60, 15*60)
	return out
}

func floorSlot(now time.Time) string {
	mins := now.Hour()*60 + now.Minute()
	mins -= mins % 3
	return fmt.Sprintf("%02d:%02d", mins/60, mins%60)
}

// InTradingSession 判断时刻是否处于连续竞价时段。
func InTradingSession(now time.Time) bool {
	hm := now.Format("15:04")
	return (hm >= "09:30" && hm <= "11:30") || (hm >= "13:00" && hm <= "15:00")
}

// CollectIntraday 运行盘中 3 分钟全市场聚合（每槽拉一次全市场快照→写 mkt_intraday_aggregate 一行；不落逐票）。
func CollectIntraday(ctx context.Context, opt IntradayOptions) (*IntradayRun, error) {
	if opt.DB == nil {
		return nil, fmt.Errorf("CollectIntraday: nil db")
	}
	db := opt.DB
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
	}
	if opt.Date == "" {
		opt.Date = TodayCST()
	}
	run := &IntradayRun{
		RunID: "fwd-intraday-" + strings.ReplaceAll(opt.Date, "-", ""), Date: opt.Date,
		Source: "eastmoney:push2test:clist|fallback:sina", StartedAt: NowStr(),
		Warnings: []string{}, DryRun: opt.DryRun,
	}
	t0 := time.Now()
	td, err := db.TradingDay(ctx, opt.Date)
	if err != nil {
		return nil, err
	}
	if !td.IsOpen {
		run.Mode = "skipped_non_trading_day"
		run.Warnings = append(run.Warnings, "non_trading_day:"+opt.Date+":"+td.Note)
		logf("intraday: %s 非交易日，跳过", opt.Date)
		return run, nil
	}
	if !td.InCalendar {
		run.Warnings = append(run.Warnings, "calendar_missing:"+opt.Date+":weekday_fallback")
	}
	universe, err := db.Universe(ctx)
	if err != nil {
		return nil, err
	}
	uni := make(map[string]Security, len(universe))
	for _, s := range universe {
		uni[s.Code] = s
	}
	openDates, _ := db.OpenDates(ctx)
	qps, _, err := NormalizeQPSWorkers(opt.QPS, 1)
	if err != nil {
		return nil, err
	}
	f, err := NewFetcher(qps, opt.MaxAttempts)
	if err != nil {
		return nil, err
	}
	f.Logf = logf
	emBase := opt.EMBaseURL
	if emBase == "" {
		emBase = defaultEMClistBase
	}
	sinaBase := opt.SinaBaseURL
	if sinaBase == "" {
		sinaBase = defaultSinaListBase
	}

	// 重放模式：用 DB 收盘快照验证聚合口径（只读，不写库）。
	if opt.ReplayFromDB {
		snapRows, serr := db.LoadSnapshot(ctx, opt.Date)
		if serr != nil {
			return nil, serr
		}
		qr := make([]QuoteRow, 0, len(snapRows))
		for _, r := range snapRows {
			qr = append(qr, QuoteRow{Code: r.Code, Name: r.Name, Price: r.Close, PrevClose: r.PrevClose, Open: r.Open, High: r.High, Low: r.Low, Pct: r.Pct, Volume: r.Volume, Amount: r.Amount})
		}
		ts := opt.TS
		if ts == "" {
			ts = "15:00"
		}
		agg := AggregateQuotes(opt.Date, ts, "replay:mkt_market_snapshot", NowStr(), qr, uni, openDates)
		run.Mode = "replay_from_db_snapshot"
		run.LastAgg = &agg
		run.Aggs = []IntradayAgg{agg}
		run.SlotsOK = 1
		run.RowsTotal = 1
		// 与 mkt_market_breadth_daily 对账。
		cmp := &ReplayCompare{BreadthDate: opt.Date, Note: "重放 = 2026-12-16 收盘快照（非盘中真实采样，不落库）；用于验证聚合口径与 EOD 宽度/涨停池一致"}
		var bUni, bUp, bDown, bFlat, bLU, bLD, bBr int
		var bAmt, bMed float64
		var bSrc string
		qerr := db.SQL.QueryRowContext(ctx, `SELECT universe,up,down,flat,limit_up,limit_down,broken,amount,median_pct,source FROM mkt_market_breadth_daily WHERE date=?`, opt.Date).
			Scan(&bUni, &bUp, &bDown, &bFlat, &bLU, &bLD, &bBr, &bAmt, &bMed, &bSrc)
		if qerr == nil {
			cmp.BreadthSource = bSrc
			cmp.BreadthUniverse, cmp.BreadthUp, cmp.BreadthDown, cmp.BreadthFlat = bUni, bUp, bDown, bFlat
			cmp.BreadthHalted = bUni - (bUp + bDown + bFlat)
			cmp.BreadthLimitUp, cmp.BreadthLimitDown, cmp.BreadthBroken = bLU, bLD, bBr
			cmp.BreadthAmount, cmp.BreadthMedianPct = bAmt, bMed
			cmp.AggAmount, cmp.AggMedianPct = agg.Amount, agg.MedianPct
			cmp.MatchUniverse = agg.Universe == bUni
			cmp.MatchUpDownFlat = agg.Up == bUp && agg.Down == bDown && agg.Flat == bFlat
			cmp.MatchLimitPool = agg.LimitUp == bLU && agg.LimitDown == bLD && agg.Broken == bBr
			cmp.MatchAmount = math.Abs(agg.Amount-bAmt) < 1000
			cmp.MatchMedian = math.Abs(agg.MedianPct-bMed) < 0.005
		} else {
			cmp.Note += "; breadth row missing: " + qerr.Error()
		}
		run.ReplayCompare = cmp
		run.FinishedAt = NowStr()
		run.ElapsedMS = time.Since(t0).Milliseconds()
		_ = json.Marshal
		return run, nil
	}

	// 单次/循环模式。
	var slots []string
	mode := "loop"
	if opt.Once || opt.TS != "" {
		mode = "once"
		ts := opt.TS
		if ts == "" {
			if !InTradingSession(NowCST()) && !opt.AllowOutside {
				run.Mode = "skipped_outside_session"
				run.Warnings = append(run.Warnings, "outside_trading_session:"+NowCST().Format("15:04:05"))
				run.FinishedAt = NowStr()
				return run, nil
			}
			ts = floorSlot(NowCST())
		}
		slots = []string{ts}
	} else if opt.Loop {
		// 守卫：当前时间已过 15:05 或早于 09:25 时记录跳过；早于 09:25 则等待。
		now := NowCST()
		hm := now.Format("15:04")
		if hm > "15:05" || hm < "09:20" {
			run.Mode = "skipped_outside_session"
			run.Warnings = append(run.Warnings, "outside_trading_window:"+now.Format("15:04:05"))
			run.FinishedAt = NowStr()
			return run, nil
		}
		for _, s := range IntradaySlots() {
			if s >= hm {
				slots = append(slots, s)
			}
		}
		if len(slots) == 0 {
			run.Mode = "skipped_outside_session"
			run.FinishedAt = NowStr()
			return run, nil
		}
	} else {
		return nil, fmt.Errorf("collect-intraday: 需要 --once / --loop / --replay-snapshot 之一（今天窗口已过，12-17 起 09:30 生效）")
	}
	run.Mode = mode
	if !opt.DryRun {
		if err := db.BeginRun(ctx, RunInfo{RunID: run.RunID, Dataset: "intraday_aggregate", Source: run.Source, Mode: "forward", StartedAt: run.StartedAt, ParamsJSON: "{}"}); err != nil {
			return nil, fmt.Errorf("begin run: %w", err)
		}
	}
	// 取每个槽：等待到槽时刻，拉全市场→聚合→落库。
	for _, slot := range slots {
		if mode == "loop" {
			tgt, perr := time.ParseInLocation("2006-01-02 15:04", opt.Date+" "+slot, cst)
			if perr == nil {
				now := NowCST()
				if now.After(tgt.Add(90 * time.Second)) {
					run.SlotsMissed++
					run.Warnings = append(run.Warnings, "slot_missed:"+slot)
					continue
				}
				if wait := time.Until(tgt); wait > 0 {
					timer := time.NewTimer(wait)
					select {
					case <-ctx.Done():
						timer.Stop()
						break
					case <-timer.C:
					}
				}
			}
		}
		qrows, mf, ferr := FetchEastmoneyMarket(ctx, f, emBase, uni, nil)
		source := mf.Source
		if ferr != nil || len(qrows) < len(uni)*8/10 {
			warn := ""
			if ferr != nil {
				warn = "eastmoney_market_failed:" + clipErr(ferr)
			} else {
				warn = fmt.Sprintf("eastmoney_market_incomplete:matched=%d/%d", len(qrows), len(uni))
			}
			run.Warnings = append(run.Warnings, warn)
			logf("intraday %s: %s -> fallback sina", slot, warn)
			srows, smf, serr := FetchSinaMarket(ctx, f, sinaBase, uni, nil)
			if serr != nil || len(srows) == 0 {
				run.SlotsFail++
				run.Warnings = append(run.Warnings, fmt.Sprintf("slot_failed:%s:%v", slot, serr))
				logf("intraday %s: sina fallback failed: %v", slot, serr)
				continue
			}
			qrows, mf = srows, smf
			source = mf.Source
		}
		agg := AggregateQuotes(opt.Date, slot, source, NowStr(), qrows, uni, openDates)
		run.LastAgg = &agg
		run.Aggs = append(run.Aggs, agg)
		run.SlotsOK++
		run.RowsTotal++
		if opt.DryRun {
			logf("intraday DRY-RUN slot=%s agg=%+v", slot, agg)
			continue
		}
		werr := db.withTx(ctx, func(tx *sqlTx) error {
			_, e := tx.ExecContext(ctx, `INSERT INTO mkt_intraday_aggregate(date,ts,session,universe,up,down,flat,limit_up,limit_down,broken,amount,median_pct,source,captured_at)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)
				ON CONFLICT(date,ts) DO UPDATE SET session=excluded.session,universe=excluded.universe,up=excluded.up,down=excluded.down,
				flat=excluded.flat,limit_up=excluded.limit_up,limit_down=excluded.limit_down,broken=excluded.broken,amount=excluded.amount,
				median_pct=excluded.median_pct,source=excluded.source,captured_at=excluded.captured_at`,
				agg.Date, agg.TS, agg.Session, agg.Universe, agg.Up, agg.Down, agg.Flat, agg.LimitUp, agg.LimitDown, agg.Broken, agg.Amount, agg.MedianPct, agg.Source, agg.CapturedAt)
			return e
		})
		if werr != nil {
			run.SlotsFail++
			run.Warnings = append(run.Warnings, "slot_persist_failed:"+slot+":"+clipErr(werr))
			continue
		}
		if !opt.DryRun {
			// 记录本槽原始分页 sha 作为证据。
			for i, sha := range mf.SHAs {
				_ = db.UpsertPart(ctx, Part{RunID: run.RunID, Code: fmt.Sprintf("intraday:%s:p%02d", slot, i+1), DateFrom: opt.Date, DateTo: opt.Date, Source: source, Rows: 100, RawSHA256: sha})
			}
		}
		logf("intraday slot=%s universe=%d up=%d down=%d flat=%d lu=%d ld=%d br=%d amount=%.0f median=%.2f source=%s", slot, agg.Universe, agg.Up, agg.Down, agg.Flat, agg.LimitUp, agg.LimitDown, agg.Broken, agg.Amount, agg.MedianPct, agg.Source)
	}
	run.FinishedAt = NowStr()
	run.ElapsedMS = time.Since(t0).Milliseconds()
	status := "ok"
	if run.SlotsFail > 0 {
		if run.SlotsOK == 0 {
			status = "failed"
		} else {
			status = "partial"
		}
	}
	if !opt.DryRun {
		_ = db.FinishRun(ctx, RunInfo{RunID: run.RunID, Dataset: "intraday_aggregate", Source: run.Source, Mode: "forward", Status: status, RowsOK: run.RowsTotal, RowsFail: run.SlotsFail, Error: strings.Join(run.Warnings, "; ")})
		if opt.OutDir != "" {
			_ = WriteJSONFile(opt.OutDir+"/intraday_"+strings.ReplaceAll(opt.Date, "-", "")+"_summary.json", run)
		}
	}
	return run, nil
}
