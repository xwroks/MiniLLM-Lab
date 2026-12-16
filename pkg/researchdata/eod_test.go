package researchdata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ---------- 测试夹具：EOD 小宇宙（6 只 + 日历/历史） ----------

var eodTestCodes = []string{"sh600001", "sz000001", "sz300001", "sh688001", "bj920001", "sh600002"}

type eodTestEnv struct {
	db       *DB
	now      time.Time
	pct60    string
	ytd      string
	universe []string
}

func eodSeedDB(t *testing.T) *eodTestEnv {
	t.Helper()
	db := openTestDB(t)
	env := &eodTestEnv{db: db, now: time.Date(2026, 12, 16, 15, 35, 0, 0, time.Local), universe: eodTestCodes}
	// 日历：2025-12-31 + 2026-09-01..2026-12-16 的工作日（含 12-16，日历已知）。
	opens := []string{"2025-12-31"}
	for d := time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local); !d.After(time.Date(2026, 12, 16, 0, 0, 0, 0, time.Local)); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			opens = append(opens, d.Format("2006-01-02"))
		}
	}
	prior := opens[:len(opens)-1] // 不含 12-16
	env.pct60 = prior[len(prior)-60]
	env.ytd = "2025-12-31"
	for _, d := range opens {
		if _, err := db.SQL.Exec(`INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,1,'test:open','test','2026-12-16 00:00:00')`, d); err != nil {
			t.Fatalf("insert calendar %s: %v", d, err)
		}
	}
	secs := []struct {
		code, name, board string
		limit             float64
	}{
		{"sh600001", "甲银行", "main", 0.10},
		{"sz000001", "乙银行", "main", 0.10},
		{"sz300001", "丙科技", "gem", 0.20},
		{"sh688001", "丁芯片", "star", 0.20},
		{"bj920001", "戊智造", "bse", 0.30},
		{"sh600002", "己材料", "main", 0.10},
	}
	for _, s := range secs {
		ex := s.code[:2]
		if _, err := db.SQL.Exec(`INSERT INTO mkt_security(code,code6,exchange,board,name,is_st,limit_pct,source,updated_at) VALUES(?,?,?,?,?,0,?,?,?)`,
			s.code, s.code[2:], ex, s.board, s.name, s.limit, "test", "2026-12-15 12:00:00"); err != nil {
			t.Fatalf("insert security %s: %v", s.code, err)
		}
	}
	insBar := func(code, date string, close, pre, pct, high, amount float64) {
		if _, err := db.SQL.Exec(`INSERT INTO mkt_daily_bar(code,date,open,high,low,close,pre_close,volume,amount,turnover,pct_chg,adj_factor,is_final,source,fetched_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,1,1,'test','2026-12-16 00:00:00')`,
			code, date, pre, high, pre, close, pre, 100000.0, amount, 1.0, pct); err != nil {
			t.Fatalf("insert bar %s %s: %v", code, date, err)
		}
	}
	for _, c := range eodTestCodes {
		insBar(c, env.ytd, 8.0, 8.0, 0, 8.0, 1e6)
		insBar(c, env.pct60, 10.0, 10.0, 0, 10.0, 1e6)
	}
	// 12-14 / 12-15：sz300001 两连板（用于 board_count=3 回溯）；12-15 全宇宙有额（前日成交额基准）。
	insBar("sz300001", "2026-12-14", 9.60, 8.00, 20.00, 9.60, 1e6)
	for _, c := range eodTestCodes {
		if c == "sz300001" {
			insBar(c, "2026-12-15", 11.52, 9.60, 20.00, 11.52, 1e6)
		} else {
			insBar(c, "2026-12-15", 10.00, 10.00, 0, 10.00, 1e6)
		}
	}
	return env
}

func emRow(code6, name string, close, prev, pct, open, high, low, volHands, amount float64) map[string]any {
	return map[string]any{
		"f2": close, "f3": pct, "f4": close - prev, "f5": volHands, "f6": amount, "f7": 2.0, "f8": 2.5,
		"f9": 15.0, "f10": 1.2, "f12": code6, "f13": 1, "f14": name, "f15": high, "f16": low, "f17": open,
		"f18": prev, "f20": 1e9, "f21": 8e8, "f22": 0.0, "f23": 1.5, "f24": 20.0, "f25": 5.0, "f26": 20200101,
		"f62": 1e6, "f66": 5e5, "f69": 1.0, "f72": 5e5, "f75": 1.0, "f78": 1e5, "f81": 1.0, "f84": 1e5, "f87": 1.0,
		"f100": "银行", "f102": "上海", "f103": "概念A,概念B", "f184": 3.5,
	}
}

// emTestRows 返回东财全市场行（6 只 A 股 + 1 只 ETF 用于 ignored 验证）。
func emTestRows() []map[string]any {
	return []map[string]any{
		emRow("600001", "甲银行", 11.00, 10.00, 10.00, 10.50, 11.00, 10.40, 1000, 1_100_000), // 主板涨停
		emRow("000001", "乙银行", 9.00, 10.00, -10.00, 9.50, 9.80, 8.90, 1000, 900_000),      // 主板跌停
		emRow("300001", "丙科技", 13.82, 11.52, 19.97, 11.50, 13.82, 11.00, 2000, 2_764_000), // 创业板涨停（两连板→3）
		emRow("688001", "丁芯片", 11.00, 10.00, 10.00, 10.20, 12.00, 10.00, 1000, 1_100_000), // 科创板触板未封→broken
		emRow("920001", "戊智造", 9.00, 10.00, -10.00, 9.50, 9.80, 8.90, 500, 450_000),       // 北交所 -10%（未跌停）
		emRow("600002", "己材料", 10.20, 10.00, 2.00, 10.00, 10.30, 9.90, 800, 816_000),      // 普通上涨
		emRow("600999", "非清单股", 4.00, 3.95, 1.27, 3.96, 4.01, 3.94, 10000, 4_000_000),     // 不在 mkt_security → ignored
	}
}

func emIndexRows() []map[string]any {
	mk := func(c6, name string, pct float64) map[string]any {
		return map[string]any{"f2": 3000.0, "f3": pct, "f4": 1.0, "f6": 1e11, "f12": c6, "f13": 1, "f14": name}
	}
	return []map[string]any{
		mk("000001", "上证指数", 0.30), mk("399001", "深证成指", 0.20), mk("399006", "创业板指", 0.50),
		mk("000688", "科创50", 0.10), mk("899050", "北证50", 0.40), mk("000300", "沪深300", 0.15),
	}
}

func newFakeEMServer(t *testing.T, failClist bool, rows []map[string]any, indexRows []map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/qt/clist/get"):
			if failClist {
				http.Error(w, "upstream reset", http.StatusBadGateway)
				return
			}
			total := len(rows) + 100 // 模拟多页总数；但 pn>1 不在此测试范围（返回同批会重复去重）
			_ = total
			// 单页模式：total 设为行数，避免请求第 2 页。
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"total": len(rows), "diff": rows}})
		case strings.HasPrefix(r.URL.Path, "/api/qt/ulist.np/get"):
			if failClist {
				http.Error(w, "upstream reset", http.StatusBadGateway)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"diff": indexRows}})
		default:
			http.NotFound(w, r)
		}
	}))
}

func sinaTestRows() []map[string]any {
	mk := func(symbol, name string, trade, prev, pct, open, high, low, vol, amount, per, pb, mktcap, nmc, turn float64) map[string]any {
		return map[string]any{
			"symbol": symbol, "code": symbol[2:], "name": name, "trade": fmt.Sprintf("%.3f", trade), "settlement": fmt.Sprintf("%.3f", prev),
			"changepercent": pct, "open": fmt.Sprintf("%.3f", open), "high": fmt.Sprintf("%.3f", high), "low": fmt.Sprintf("%.3f", low),
			"volume": vol, "amount": amount, "per": per, "pb": pb, "mktcap": mktcap, "nmc": nmc, "turnoverratio": turn,
		}
	}
	return []map[string]any{
		mk("sh600001", "甲银行", 11.0, 10.0, 10.0, 10.5, 11.0, 10.4, 100000, 1_100_000, 15, 1.5, 100000, 80000, 2.5),
		mk("sz000001", "乙银行", 9.0, 10.0, -10.0, 9.5, 9.8, 8.9, 100000, 900_000, 8, 0.8, 200000, 150000, 1.2),
		mk("sz300001", "丙科技", 13.82, 11.52, 19.97, 11.5, 13.82, 11.0, 200000, 2_764_000, 30, 3.0, 300000, 200000, 5.0),
		mk("sh688001", "丁芯片", 11.0, 10.0, 10.0, 10.2, 12.0, 10.0, 100000, 1_100_000, 40, 4.0, 400000, 300000, 4.0),
		mk("bj920001", "戊智造", 9.0, 10.0, -10.0, 9.5, 9.8, 8.9, 50000, 450_000, 20, 2.0, 100000, 50000, 3.0),
		mk("sh600002", "己材料", 10.2, 10.0, 2.0, 10.0, 10.3, 9.9, 80000, 816_000, 12, 1.2, 150000, 100000, 1.0),
	}
}

func sinaIndexBody() string {
	return "var hq_str_s_sh000001=\"IDX1,3380.00,10.00,0.30,123,456\";\n" +
		"var hq_str_s_sz399001=\"IDX2,10000.00,20.00,0.20,123,456\";\n" +
		"var hq_str_s_sz399006=\"IDX3,2000.00,10.00,0.50,123,456\";\n" +
		"var hq_str_s_sh000688=\"IDX4,800.00,1.00,0.10,123,456\";\n" +
		"var hq_str_s_bj899050=\"IDX5,1400.00,5.00,0.40,123,456\";\n" +
		"var hq_str_s_sh000300=\"IDX6,3900.00,6.00,0.15,123,456\";\n"
}

// ---------- 解析测试 ----------

func TestParseEODSources(t *testing.T) {
	rows := emTestRows()
	raw, _ := json.Marshal(map[string]any{"data": map[string]any{"total": 5937, "diff": rows}})
	qs, total, err := parseEastmoneyPage(raw)
	if err != nil || total != 5937 || len(qs) != 7 {
		t.Fatalf("parse em: n=%d total=%d err=%v", len(qs), total, err)
	}
	q := qs[0]
	if q.Code != "sh600001" || q.Volume != 100000 || q.Amount != 1_100_000 || q.PE != 15 || q.PB != 1.5 {
		t.Errorf("em q0=%+v", q)
	}
	if q.ListDate != "2020-01-01" || !q.HasListDate || !q.HasFlow || q.MainInflow != 1e6 || q.MainInflowRatio != 3.5 {
		t.Errorf("em q0 meta: %+v", q)
	}
	if q.Industry != "银行" || len(q.Concepts) != 2 || q.Concepts[0] != "概念A" {
		t.Errorf("em q0 concepts: %+v", q)
	}
	if qs[4].Code != "bj920001" {
		t.Errorf("bj code mapping: %s", qs[4].Code)
	}
	if qs[6].Code != "sh600999" {
		t.Errorf("ignored code mapping: %s", qs[6].Code)
	}
	// map 形态 diff。
	rawMap := []byte(`{"data":{"total":2,"diff":{"0":{"f12":"600001","f14":"甲","f2":1,"f3":2,"f5":1,"f6":2,"f18":1},"1":{"f12":"300001","f14":"乙","f2":2,"f3":3,"f5":1,"f6":2,"f18":2}}}}`)
	qs2, _, err := parseEastmoneyPage(rawMap)
	if err != nil || len(qs2) != 2 || qs2[0].Code != "sh600001" || qs2[1].Code != "sz300001" {
		t.Errorf("map diff: %v %+v", err, qs2)
	}
	// 新浪。
	sraw, _ := json.Marshal(sinaTestRows())
	ss, err := parseSinaPage(sraw)
	if err != nil || len(ss) != 6 {
		t.Fatalf("parse sina: n=%d err=%v", len(ss), err)
	}
	s := ss[2]
	if s.Code != "sz300001" || s.Volume != 200000 || s.TotalCap != 3e9 || s.FloatCap != 2e9 || s.PE != 30 || s.PB != 3.0 {
		t.Errorf("sina s2=%+v", s)
	}
	if s.Amount != 2764000 || s.Turnover != 5.0 {
		t.Errorf("sina units: %+v", s)
	}
	// 空页/null。
	if qs3, err := parseSinaPage([]byte("null")); err != nil || len(qs3) != 0 {
		t.Errorf("sina null: %v %d", err, len(qs3))
	}
	// 指数。
	iraw, _ := json.Marshal(map[string]any{"data": map[string]any{"diff": emIndexRows()}})
	iq, err := parseEastmoneyIndexes(iraw)
	if err != nil || len(iq) != 6 || iq[0].Code != "sh000001" || iq[1].Code != "sz399001" || iq[4].Code != "bj899050" {
		t.Errorf("indexes: %v %+v", err, iq)
	}
}

// ---------- 派生规则测试 ----------

func TestDeriveEODRules(t *testing.T) {
	hist := &eodHistory{
		PriorOpen:     []string{"2026-12-14", "2026-12-15"},
		CalendarStart: "2024-01-02",
		FirstBar:      map[string]string{"sh600001": "2024-01-02", "sz300001": "2026-12-14"},
	}
	universe := []eodSecurity{
		{Code: "sh600001", Name: "甲", Board: "main"},
		{Code: "sz300001", Name: "N丙", Board: "gem"},
		{Code: "sh688001", Name: "丁", Board: "star"},
		{Code: "bj920001", Name: "戊", Board: "bse"},
	}
	quotes := []eodQuote{
		{Code: "sh600001", Name: "甲", Source: EODSourceEastmoney, Close: 11.00, PrevClose: 10.00, Pct: 10.0, Open: 10.5, High: 11.0, Low: 10.4, Volume: 100000, Amount: 1_100_000, HasPct: true, PE: 15, PB: 1.5, TotalCap: 1e9, FloatCap: 8e8, Turnover: 2, VolumeRatio: 1, Pct60: 20, HasPct60: true, YTD: 5, HasYTD: true, Industry: "银行", Concepts: []string{"A"}, HasFlow: true},
		{Code: "sz300001", Name: "N丙", Source: EODSourceEastmoney, Close: 13.00, PrevClose: 10.00, Pct: 30.0, Open: 11, High: 13, Low: 11, Volume: 100000, Amount: 1_300_000, HasPct: true},
		{Code: "sh688001", Name: "丁", Source: EODSourceEastmoney, Close: 11.00, PrevClose: 10.00, Pct: 10.0, Open: 10.2, High: 12.00, Low: 10.0, Volume: 100000, Amount: 1_100_000, HasPct: true},
		// bj920001 缺失
	}
	der := deriveEOD("2026-12-16", "2026-12-16 15:35:00", universe, quotes, EODSourceEastmoney, hist)
	if len(der.Rows) != 4 || len(der.MissingCodes) != 1 || der.MissingCodes[0] != "bj920001" {
		t.Fatalf("rows=%d missing=%v", len(der.Rows), der.MissingCodes)
	}
	if der.Rows[3].Source != "missing" || der.Rows[3].IsHalt != 1 {
		t.Errorf("missing row=%+v", der.Rows[3])
	}
	if der.Counts["limit_up"] != 1 || der.Counts["broken"] != 1 || der.Counts["new"] != 1 || der.Counts["halt"] != 0 {
		t.Errorf("counts=%v want limit_up=1 broken=1 new=1 halt=0", der.Counts)
	}
	// 新股（N 前缀 + 首根 12-14 前 5 日）不计涨跌停：sz300001 必须无 limit 标记。
	if der.Rows[1].IsNew != 1 || der.Rows[1].LimitUp != 0 || der.Rows[1].LimitDown != 0 || der.Rows[1].Broken != 0 {
		t.Errorf("new stock limits: %+v", der.Rows[1])
	}
	if der.Rows[0].LimitUp != 1 || der.Rows[0].LimitDown != 0 {
		t.Errorf("main limit up: %+v", der.Rows[0])
	}
	if der.Rows[2].Broken != 1 || der.Rows[2].LimitUp != 0 {
		t.Errorf("star broken: %+v", der.Rows[2])
	}
	// 字段覆盖：pe/pb/flow 仅 1/4 存在。
	if der.FieldStats["pe"].Present != 1 || der.FieldStats["open"].Present != 3 {
		t.Errorf("field stats: pe=%+v open=%+v", der.FieldStats["pe"], der.FieldStats["open"])
	}
	// 涨停池：sz300001 新股不计；sh600001 limit_up；sh688001 broken。
	secMap := map[string]eodSecurity{}
	for _, s := range universe {
		secMap[s.Code] = s
	}
	lp := deriveEODLimitPool("2026-12-16", "2026-12-16 15:35:00", der, hist, secMap)
	if len(lp) != 2 {
		t.Fatalf("limit pool=%+v", lp)
	}
	for _, r := range lp {
		if r.Code == "sh600001" && (r.Kind != "limit_up" || r.BoardCount != 1) {
			t.Errorf("600001 pool=%+v", r)
		}
		if r.Code == "sh688001" && r.Kind != "broken" {
			t.Errorf("688001 pool=%+v", r)
		}
	}
	// 宽度。
	b := computeEODBreadth("2026-12-16", "2026-12-16 15:35:00", der.Rows, EODSourceEastmoney, []EODIndexQuote{{Pct: 0.5}, {Pct: 0.5}}, 0, "", 0)
	if b.Universe != 3 || b.Up != 3 || b.Down != 0 || b.Halted != 0 || b.LimitUp != 1 || b.Broken != 1 || b.Missing != 1 {
		t.Errorf("breadth=%+v", b)
	}
	if b.Temperature <= 0 || b.Temperature > 100 || b.SealRate != 50 {
		t.Errorf("temp=%d seal=%v", b.Temperature, b.SealRate)
	}
}

// ---------- 端到端：东财主源 + 幂等重跑 ----------

func TestCollectEODEastmoneyAndIdempotent(t *testing.T) {
	env := eodSeedDB(t)
	srv := newFakeEMServer(t, false, emTestRows(), emIndexRows())
	defer srv.Close()
	outDir := t.TempDir()
	now := env.now
	opt := EODOptions{
		DB: env.db, Date: "auto", OutDir: outDir, QPS: 2, Workers: 2, MaxAttempts: 2, RetryBase: time.Millisecond,
		Source: "auto", EastmoneyBase: srv.URL, HTTPClient: srv.Client(),
		Now: func() time.Time { return now }, Logf: quietLog,
	}
	res, err := CollectEOD(context.Background(), opt)
	if err != nil {
		t.Fatalf("CollectEOD: %v", err)
	}
	m := res.Manifest
	if m.SourceKind != EODSourceEastmoney || m.FallbackUsed {
		t.Errorf("source=%s fallback=%v", m.SourceKind, m.FallbackUsed)
	}
	if m.SnapshotRows != 6 || m.ValidRows != 6 || m.MissingRows != 0 || m.IgnoredRows != 1 || m.HaltRows != 0 {
		t.Errorf("rows: %+v", m)
	}
	if m.QualityOverall != "pass" {
		for _, c := range m.Checks {
			if c.Status != "pass" && c.Status != "info" {
				t.Errorf("unexpected %s %s: %s %s", c.Status, c.ID, c.Observed, c.Detail)
			}
		}
		t.Errorf("quality=%s want pass", m.QualityOverall)
	}
	if m.Counts["limit_up"] != 2 || m.Counts["limit_down"] != 1 || m.Counts["broken"] != 1 {
		t.Errorf("counts=%v", m.Counts)
	}
	// 涨停池：sz300001 两连板+当日=3；sh688001 broken。
	if m.LimitPoolCounts["limit_up"] != 2 || m.LimitPoolCounts["limit_down"] != 1 || m.LimitPoolCounts["broken"] != 1 {
		t.Errorf("pool counts=%v", m.LimitPoolCounts)
	}
	var bc int
	if err := env.db.SQL.QueryRow(`SELECT board_count FROM mkt_limit_pool_daily WHERE date='2026-12-16' AND code='sz300001' AND kind='limit_up'`).Scan(&bc); err != nil || bc != 3 {
		t.Errorf("sz300001 board_count=%d err=%v want 3", bc, err)
	}
	// 快照字段与派生。
	var closePx, pre, amt, pct60, ytd float64
	var src, concepts, flow string
	var lu, isNew int
	if err := env.db.SQL.QueryRow(`SELECT close,prev_close,amount,pct60,ytd,source,concepts_json,flow_json,limit_up,is_new FROM mkt_market_snapshot WHERE date='2026-12-16' AND code='sh600001'`).Scan(&closePx, &pre, &amt, &pct60, &ytd, &src, &concepts, &flow, &lu, &isNew); err != nil {
		t.Fatalf("snapshot row: %v", err)
	}
	if closePx != 11.0 || pre != 10.0 || amt != 1_100_000 || src != EODSourceEastmoney || !strings.Contains(concepts, "概念A") || !strings.Contains(flow, "f62") || lu != 1 || isNew != 0 {
		t.Errorf("snapshot 600001: close=%v pre=%v amt=%v src=%s concepts=%s flow=%s lu=%d new=%d", closePx, pre, amt, src, concepts, flow, lu, isNew)
	}
	if pct60 != 20.0 || ytd != 5.0 {
		t.Errorf("pct60/ytd=%v/%v", pct60, ytd)
	}
	// 宽度：universe=6 up=4 down=2 flat=0 halt=0；limit_up=2 down=1 broken=1；temperature 0..100。
	b := m.Breadth
	if b.Universe != 6 || b.Up != 4 || b.Down != 2 || b.Flat != 0 || b.Halted != 0 || b.LimitUp != 2 || b.LimitDown != 1 || b.Broken != 1 {
		t.Errorf("breadth=%+v", b)
	}
	if b.Temperature < 0 || b.Temperature > 100 || b.SealRate != 66.67 || b.PrevAmount != 6e6 {
		t.Errorf("breadth derived: temp=%d seal=%v prevAmt=%v", b.Temperature, b.SealRate, b.PrevAmount)
	}
	// DB 计数与 run/parts。
	count := func(q string) int {
		var n int
		if err := env.db.SQL.QueryRow(q).Scan(&n); err != nil {
			t.Fatalf("count %q: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM mkt_market_snapshot WHERE date='2026-12-16'`); n != 6 {
		t.Errorf("snapshot rows=%d", n)
	}
	if n := count(`SELECT COUNT(*) FROM mkt_market_breadth_daily WHERE date='2026-12-16'`); n != 1 {
		t.Errorf("breadth rows=%d", n)
	}
	if n := count(`SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date='2026-12-16'`); n != 4 {
		t.Errorf("limit pool rows=%d want 4", n)
	}
	var status, mode, srcRun string
	var rowsOK int
	if err := env.db.SQL.QueryRow(`SELECT status,mode,source,rows_ok FROM data_ingest_run WHERE run_id='eod-20261216'`).Scan(&status, &mode, &srcRun, &rowsOK); err != nil {
		t.Fatalf("run row: %v", err)
	}
	if status != "ok" || mode != "forward" || srcRun != EODSourceEastmoney || rowsOK != 6 {
		t.Errorf("run: status=%s mode=%s src=%s rows=%d", status, mode, srcRun, rowsOK)
	}
	if n := count(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id='eod-20261216' AND status='ok' AND raw_sha256<>''`); n != 1 {
		t.Errorf("parts ok with sha=%d want 1", n)
	}
	// 产物文件。
	for _, f := range []string{"eod_20261216_manifest.json", "eod_20261216_quality.md", "eod_20261216_summary.json"} {
		if _, err := os.Stat(filepath.Join(outDir, f)); err != nil {
			t.Errorf("missing artifact %s: %v", f, err)
		}
	}
	md, _ := os.ReadFile(filepath.Join(outDir, "eod_20261216_quality.md"))
	if !strings.Contains(string(md), "PASS") || !strings.Contains(string(md), "emotion-v1") || !strings.Contains(string(md), "字段缺失率") {
		t.Errorf("quality md missing expected content")
	}

	// 幂等重跑：推进 1 分钟再跑 → 行数不变、不重复、manifest 重写、parts 不累积。
	now = now.Add(time.Minute)
	res2, err := CollectEOD(context.Background(), opt)
	if err != nil {
		t.Fatalf("rerun: %v", err)
	}
	if res2.Manifest.SnapshotRows != 6 || res2.Manifest.QualityOverall != "pass" {
		t.Errorf("rerun manifest: rows=%d quality=%s", res2.Manifest.SnapshotRows, res2.Manifest.QualityOverall)
	}
	if n := count(`SELECT COUNT(*) FROM mkt_market_snapshot WHERE date='2026-12-16'`); n != 6 {
		t.Errorf("after rerun snapshot rows=%d", n)
	}
	if n := count(`SELECT COUNT(*) FROM mkt_limit_pool_daily WHERE date='2026-12-16'`); n != 4 {
		t.Errorf("after rerun limit pool rows=%d", n)
	}
	if n := count(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id='eod-20261216'`); n != 1 {
		t.Errorf("after rerun parts=%d want 1 (replace)", n)
	}
	var capAt string
	if err := env.db.SQL.QueryRow(`SELECT captured_at FROM mkt_market_snapshot WHERE date='2026-12-16' AND code='sh600001'`).Scan(&capAt); err != nil || capAt != "2026-12-16 15:36:00" {
		t.Errorf("captured_at=%q err=%v want 15:36:00 (rerun rewrite)", capAt, err)
	}
	if n := count(`SELECT COUNT(*) FROM data_ingest_run WHERE run_id='eod-20261216'`); n != 1 {
		t.Errorf("run rows=%d want 1", n)
	}
}

// ---------- 端到端：东财失败 → 新浪兜底 ----------

func TestCollectEODSinaFallback(t *testing.T) {
	env := eodSeedDB(t)
	em := newFakeEMServer(t, true, nil, nil)
	defer em.Close()
	sina := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "Market_Center.getHQNodeData"):
			_ = json.NewEncoder(w).Encode(sinaTestRows())
		case strings.HasPrefix(r.URL.Path, "/list="):
			_, _ = w.Write([]byte(sinaIndexBody()))
		default:
			http.NotFound(w, r)
		}
	}))
	defer sina.Close()
	outDir := t.TempDir()
	opt := EODOptions{
		DB: env.db, Date: "2026-12-16", OutDir: outDir, QPS: 2, Workers: 2, MaxAttempts: 2, RetryBase: time.Millisecond,
		Source: "auto", EastmoneyBase: em.URL, SinaListBase: sina.URL, SinaQuoteBase: sina.URL, HTTPClient: sina.Client(),
		Now: func() time.Time { return env.now }, Logf: quietLog,
	}
	res, err := CollectEOD(context.Background(), opt)
	if err != nil {
		t.Fatalf("CollectEOD fallback: %v", err)
	}
	m := res.Manifest
	if m.SourceKind != EODSourceSina || !m.FallbackUsed || m.PrimarySource != EODSourceEastmoney || m.PrimaryError == "" {
		t.Errorf("fallback meta: source=%s fallback=%v primary=%s err=%q", m.SourceKind, m.FallbackUsed, m.PrimarySource, m.PrimaryError)
	}
	if m.SnapshotRows != 6 || m.ValidRows != 6 || m.MissingRows != 0 || len(m.MissingCodes) != 0 {
		t.Errorf("rows=%d valid=%d missing=%d", m.SnapshotRows, m.ValidRows, m.MissingRows)
	}
	// 新浪字段：量比/行业/概念/资金流缺失；pct60/ytd 由历史计算。
	if m.FieldStats["volume_ratio"].Present != 0 || m.FieldStats["industry"].Present != 0 || m.FieldStats["concepts"].Present != 0 || m.FieldStats["flow"].Present != 0 {
		t.Errorf("sina ext fields should be 0: %+v", m.FieldStats)
	}
	if m.FieldStats["pct60"].Present != 6 || m.FieldStats["ytd"].Present != 6 || m.FieldStats["pe"].Present < 5 {
		t.Errorf("sina derived fields: pct60=%+v ytd=%+v pe=%+v", m.FieldStats["pct60"], m.FieldStats["ytd"], m.FieldStats["pe"])
	}
	if m.QualityOverall != "warn" {
		for _, c := range m.Checks {
			if c.Status != "pass" && c.Status != "info" {
				t.Logf("check %s %s: %s | %s", c.Status, c.ID, c.Observed, c.Detail)
			}
		}
		t.Errorf("quality=%s want warn (fallback/extension missing); warnings=%v", m.QualityOverall, m.Warnings)
	}
	// pct60 = 13.82/10.0-1 = 38.2%；ytd = 13.82/8.0-1 = 72.75%。
	var pct60, ytd float64
	var src string
	if err := env.db.SQL.QueryRow(`SELECT pct60,ytd,source FROM mkt_market_snapshot WHERE date='2026-12-16' AND code='sz300001'`).Scan(&pct60, &ytd, &src); err != nil {
		t.Fatalf("sina snapshot: %v", err)
	}
	if src != EODSourceSina || pct60 < 38.0 || pct60 > 38.4 || ytd < 72.5 || ytd > 73.0 {
		t.Errorf("sina derived: src=%s pct60=%.2f ytd=%.2f", src, pct60, ytd)
	}
	// 宽度/涨停池：up=4? 600001/300001/688001/600002 上涨(4)，000001/920001 下跌(2)；limit_up=2 down=1 broken=1。
	b := m.Breadth
	if b.Universe != 6 || b.Up != 4 || b.Down != 2 || b.Flat != 0 || b.Halted != 0 || b.LimitUp != 2 || b.LimitDown != 1 || b.Broken != 1 {
		t.Errorf("breadth=%+v", b)
	}
	// parts：1 个失败东财页 + 1 个 ok 新浪页（均带 raw sha 的 ok 分片）。
	var okParts, failParts int
	env.db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id='eod-20261216' AND status='ok' AND raw_sha256<>''`).Scan(&okParts)
	env.db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id='eod-20261216' AND status='failed'`).Scan(&failParts)
	if okParts != 1 || failParts < 1 {
		t.Errorf("parts ok=%d failed=%d", okParts, failParts)
	}
	var status, mode string
	env.db.SQL.QueryRow(`SELECT status,mode FROM data_ingest_run WHERE run_id='eod-20261216'`).Scan(&status, &mode)
	if status != "ok" || mode != "forward" {
		t.Errorf("run status=%s mode=%s", status, mode)
	}
	// 预留：日线（2026-12-16）未被写入（EOD 快照不污染 P1-01a raw 日线）。
	var n int
	env.db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_daily_bar WHERE date='2026-12-16'`).Scan(&n)
	if n != 0 {
		t.Errorf("mkt_daily_bar 2026-12-16 rows=%d want 0 (EOD 不写日线)", n)
	}
}

// 盘中保护：真实时钟 <15:05 时非 dry-run 必须拒绝（用 Now 注入 14:30 验证逻辑，不依赖真实时刻）。
func TestCollectEODRefusesIntraday(t *testing.T) {
	env := eodSeedDB(t)
	env.now = time.Date(2026, 12, 16, 14, 30, 0, 0, time.Local)
	srv := newFakeEMServer(t, false, emTestRows(), emIndexRows())
	defer srv.Close()
	_, err := CollectEOD(context.Background(), EODOptions{
		DB: env.db, Date: "auto", OutDir: t.TempDir(), QPS: 2, Workers: 2, MaxAttempts: 1,
		Source: "eastmoney", EastmoneyBase: srv.URL, HTTPClient: srv.Client(),
		Now: func() time.Time { return env.now }, Logf: quietLog,
	})
	if err == nil || !strings.Contains(err.Error(), "15:05") {
		t.Fatalf("expected intraday refusal, got %v", err)
	}
	var n int
	env.db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_market_snapshot`).Scan(&n)
	if n != 0 {
		t.Errorf("intraday refusal wrote %d snapshot rows", n)
	}
	// 非当日日期拒绝（实时源不可回补历史）。
	env.now = time.Date(2026, 12, 17, 15, 40, 0, 0, time.Local)
	_, err = CollectEOD(context.Background(), EODOptions{
		DB: env.db, Date: "2026-12-16", OutDir: t.TempDir(), QPS: 2, Workers: 2,
		Source: "eastmoney", EastmoneyBase: srv.URL, HTTPClient: srv.Client(),
		Now: func() time.Time { return env.now }, Logf: quietLog,
	})
	if err == nil || !strings.Contains(err.Error(), "只支持当日") {
		t.Fatalf("expected non-current date refusal, got %v", err)
	}
}
