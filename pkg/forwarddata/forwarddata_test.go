package forwarddata

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "research.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func mustExec(t *testing.T, db *DB, q string, args ...any) {
	t.Helper()
	if err := db.Exec(context.Background(), q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

func seedCalendar(t *testing.T, db *DB, dates ...string) {
	t.Helper()
	for _, d := range dates {
		mustExec(t, db, `INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES(?,1,'test','test','2026-12-16 00:00:00') ON CONFLICT(date) DO UPDATE SET is_open=1`, d)
	}
}

func addSecurity(t *testing.T, db *DB, code, board string, limitPct float64, isST bool, listDate string) {
	t.Helper()
	ex := code[:2]
	code6 := code[2:]
	if board == "main" {
		limitPct = 0.10
	}
	mustExec(t, db, `INSERT INTO mkt_security(code,code6,exchange,board,name,list_date,status,is_st,limit_pct,updated_at) VALUES(?,?,?,?,?,?,'listed',?,?,?)`,
		code, code6, ex, board, "股"+code6, listDate, boolInt(isST), limitPct, "2026-12-16 00:00:00")
}

func addSnapshot(t *testing.T, db *DB, date, code string, open, high, low, closePx, prev, pct, vol, amount float64, isHalt bool) {
	t.Helper()
	mustExec(t, db, `INSERT INTO mkt_market_snapshot(date,code,name,open,high,low,close,prev_close,pct,volume,amount,turnover,is_halt,source,captured_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,1,?, 'test', '2026-12-16 15:36:00')`,
		date, code, "股"+code[2:], open, high, low, closePx, prev, pct, vol, amount, boolInt(isHalt))
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func gbk(t *testing.T, s string) []byte {
	t.Helper()
	b, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
	if err != nil {
		t.Fatalf("gbk encode: %v", err)
	}
	return b
}

// --- 解析器测试 ---

func TestParseSinaSectorsAndMembers(t *testing.T) {
	raw := gbk(t, `var S_Finance_bankuai_sinaindustry = {"new_t1":"new_t1,测试行业,3,10.0,0.1,1.50,1000,5000000,sh600001,2.0,10.5,2.00,甲股","new_t2":"new_t2,第二行业,2,9.0,-0.1,-0.50,800,3000000,bj920001,1.0,5.0,-1.00,北股"}`)
	rows, err := ParseSinaSectors(raw, "industry")
	if err != nil {
		t.Fatalf("parse sectors: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 boards, got %d", len(rows))
	}
	// 按 pct 降序
	if rows[0].Code != "new_t1" || rows[0].Name != "测试行业" || rows[0].Count != 3 || rows[0].Pct != 1.5 || rows[0].Amount != 5000000 {
		t.Fatalf("unexpected row0: %+v", rows[0])
	}
	if rows[0].LeaderCode != "sh600001" || rows[0].LeaderName != "甲股" || rows[0].LeaderPct != 2.0 {
		t.Fatalf("unexpected leader: %+v", rows[0])
	}
	if rows[1].LeaderCode != "bj920001" || rows[1].Pct != -0.5 {
		t.Fatalf("unexpected row1: %+v", rows[1])
	}
	// 成员解析
	membersRaw := []byte(`[{"symbol":"sh600001","code":"600001","name":"甲股"},{"symbol":"sz000002","code":"000002","name":"乙股"},{"symbol":"sh600001","code":"600001","name":"甲股"}]`)
	members, err := ParseSinaSectorMembers(membersRaw)
	if err != nil || len(members) != 2 || members[0] != "sh600001" || members[1] != "sz000002" {
		t.Fatalf("members=%v err=%v", members, err)
	}
}

func TestParseTencentMinute(t *testing.T) {
	raw := []byte(`{"code":0,"data":{"sh600001":{"data":{"date":"20261216","data":["0930 10.00 100 100000.00","0931 10.10 250 252500.00","0932 10.05 300 302000.00","1130 10.20 400 402000.00","1300 10.20 400 402000.00","1500 10.30 500 503000.00","1506 10.30 510 513000.00"]}}}}`)
	date, bars, st, err := ParseTencentMinute(raw, "sh600001", "2026-12-16")
	if err != nil {
		t.Fatalf("parse minute: %v", err)
	}
	if date != "2026-12-16" || len(bars) != 6 {
		t.Fatalf("date=%s bars=%d st=%+v", date, len(bars), st)
	}
	if st.AfterHours != 1 {
		t.Fatalf("after hours=%d", st.AfterHours)
	}
	b0, b1, b2 := bars[0], bars[1], bars[2]
	if b0.Open != 10.0 || b0.Close != 10.0 || b0.Volume != 10000 || b0.Amount != 100000 {
		t.Fatalf("bar0=%+v", b0)
	}
	if b1.Open != 10.0 || b1.Close != 10.10 || b1.High != 10.10 || b1.Low != 10.0 || b1.Volume != 15000 || b1.Amount != 152500 {
		t.Fatalf("bar1=%+v", b1)
	}
	if b2.Open != 10.10 || b2.Close != 10.05 || b2.High != 10.10 || b2.Low != 10.05 || b2.Volume != 5000 || b2.Amount != 49500 {
		t.Fatalf("bar2=%+v", b2)
	}
	// 13:00 行复刻 11:30 累计值 → 0 量
	if bars[4].BarTime != "13:00" || bars[4].Volume != 0 || bars[4].Amount != 0 {
		t.Fatalf("bar4=%+v", bars[4])
	}
	// 日期不符 → 报错
	if _, _, _, err := ParseTencentMinute(raw, "sh600001", "2026-12-17"); err == nil {
		t.Fatalf("expected date mismatch error")
	}
	// 北交所 3 字段行（无成交额）不报错
	bjRaw := []byte(`{"code":0,"data":{"bj920001":{"data":{"date":"20261216","data":["0930 9.69 96","0931 9.70 100"]}}}}`)
	if _, bjBars, _, err := ParseTencentMinute(bjRaw, "bj920001", "2026-12-16"); err != nil || len(bjBars) != 2 || bjBars[0].Amount != 0 {
		t.Fatalf("bj bars=%v err=%v", bjBars, err)
	}
}

func TestParseFFlowDayKline(t *testing.T) {
	raw := []byte(`{"rc":0,"data":{"code":"600001","name":"甲股","klines":["2026-12-15,20.0,-5.0,-15.0,10.0,10.0,2.0,-0.5,-1.5,1.0,1.0,10.0,0.5,0,0","2026-12-16,50.0,-10.0,-40.0,20.0,30.0,5.0,-1.0,-4.0,2.0,3.0,10.5,1.5,0,0"]}}`)
	rows, st, err := ParseFFlowDayKline(raw, "sh600001")
	if err != nil {
		t.Fatalf("parse fflow: %v", err)
	}
	if len(rows) != 2 || st.Rows != 2 || st.MainMismatch != 0 || st.RatioMismatch != 0 {
		t.Fatalf("rows=%d st=%+v", len(rows), st)
	}
	r := rows[1]
	if r.Date != "2026-12-16" || r.MainNet != 50 || r.SuperNet != 30 || r.BigNet != 20 || r.SmallNet != -10 || r.MidNet != -40 ||
		r.MainRatio != 5 || r.SuperRatio != 3 || r.BigRatio != 2 || r.MidRatio != -4 || r.SmallRatio != -1 || r.Close != 10.5 || r.PctChg != 1.5 {
		t.Fatalf("row mapping mismatch: %+v", r)
	}
	// 主力 ≠ 超大+大 → main_mismatch 计数
	bad := []byte(`{"rc":0,"data":{"code":"600001","klines":["2026-12-16,99.0,-10.0,-40.0,20.0,30.0,5.0,-1.0,-4.0,2.0,3.0,10.5,1.5,0,0"]}}`)
	if _, st2, err := ParseFFlowDayKline(bad, "sh600001"); err != nil || st2.MainMismatch != 1 {
		t.Fatalf("want main mismatch 1, got %+v err=%v", st2, err)
	}
	if _, _, err := ParseFFlowDayKline([]byte(`{"rc":0,"data":{"klines":[]}}`), "x"); err == nil {
		t.Fatalf("expected empty error")
	}
}

func TestTradingDayGuardAndLimits(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-15", "2026-12-16")
	td, err := db.TradingDay(context.Background(), "2026-12-16")
	if err != nil || !td.InCalendar || !td.IsOpen {
		t.Fatalf("calendar day: %+v err=%v", td, err)
	}
	td2, err := db.TradingDay(context.Background(), "2026-12-19") // 周六，未覆盖 → 工作日兜底为休市
	if err != nil || td2.InCalendar || td2.IsOpen {
		t.Fatalf("weekend fallback: %+v err=%v", td2, err)
	}
	td3, _ := db.TradingDay(context.Background(), "2026-12-21") // 周一，未覆盖 → 兜底开市 + warn 由调用方加
	if td3.InCalendar || !td3.IsOpen {
		t.Fatalf("weekday fallback: %+v", td3)
	}
	// 新股前 5 交易日无涨跌停
	openDates := []string{"2026-11-30", "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16"}
	if !IsNewNoLimit("2026-12-11", "2026-12-16", openDates) {
		t.Fatalf("new stock within 5 trading days should be no-limit")
	}
	if IsNewNoLimit("2026-12-01", "2026-12-16", openDates) {
		t.Fatalf("old stock must have limit")
	}
	sec := Security{Code: "sh600001", Board: "main", IsST: false}
	up, down, ok := LimitPrices(10.0, sec, false)
	if !ok || up != 11.0 || down != 9.0 {
		t.Fatalf("limit prices: %v %v %v", up, down, ok)
	}
	secST := Security{Code: "sh600001", Board: "main", IsST: true}
	up, down, _ = LimitPrices(10.0, secST, false)
	if up != 10.5 || down != 9.5 {
		t.Fatalf("ST limit prices: %v %v", up, down)
	}
	secGem := Security{Code: "sz300001", Board: "gem", LimitPct: 0.20}
	up, down, _ = LimitPrices(10.0, secGem, false)
	if up != 12.0 || down != 8.0 {
		t.Fatalf("gem limit prices: %v %v", up, down)
	}
}

// --- 板块采集 fake HTTP 端到端 + 幂等 ---

func TestCollectSectorsFakeHTTP(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-15", "2026-12-16")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sh600003", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "bj920001", "bse", 0.30, false, "2020-01-01")
	addSnapshot(t, db, "2026-12-16", "sh600001", 10, 10.5, 9.9, 10.2, 10.0, 2.0, 1000, 100000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 10, 10.2, 9.8, 9.9, 10.0, -1.0, 2000, 200000, false)
	addSnapshot(t, db, "2026-12-16", "sh600003", 10, 10.1, 9.9, 10.0, 10.0, 0, 500, 50000, false)
	addSnapshot(t, db, "2026-12-16", "bj920001", 5, 5.3, 5.0, 5.25, 5.0, 5.0, 100, 10000, false)

	mux := http.NewServeMux()
	mux.HandleFunc("/q/view/newSinaHy.php", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(gbk(t, `var X = {"new_t1":"new_t1,测试行业,3,10.0,0.1,1.50,1000,500000,sh600001,2.0,10.5,2.00,甲股"}`))
	})
	mux.HandleFunc("/q/view/newFLJK.php", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(gbk(t, `var Y = {"gn_t1":"gn_t1,测试概念,2,10.0,0.3,2.50,1000,600000,sh600001,2.0,10.5,2.00,甲股"}`))
	})
	mux.HandleFunc("/members", func(w http.ResponseWriter, r *http.Request) {
		node := r.URL.Query().Get("node")
		var list []map[string]string
		if node == "new_t1" {
			list = []map[string]string{{"symbol": "sh600001"}, {"symbol": "sz000002"}, {"symbol": "sh600003"}}
		} else {
			list = []map[string]string{{"symbol": "sh600001"}, {"symbol": "bj920001"}}
		}
		_ = json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("/dc", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"result":{"pages":1,"count":3,"data":[
			{"SECURITY_CODE":"600001","PRIME_INFLOW":100,"CLOSE_PRICE":10.2,"CHANGE_RATE":2.0},
			{"SECURITY_CODE":"000002","PRIME_INFLOW":-50,"CLOSE_PRICE":9.9,"CHANGE_RATE":-1.0},
			{"SECURITY_CODE":"600003","PRIME_INFLOW":20,"CLOSE_PRICE":10.0,"CHANGE_RATE":0.0}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	opt := SectorOptions{
		Date: "2026-12-16", OutDir: "", QPS: 2, Workers: 2, MaxAttempts: 1, IgnoreWindowGuard: true,
		SinaIndustryURL: srv.URL + "/q/view/newSinaHy.php",
		SinaConceptURL:  srv.URL + "/q/view/newFLJK.php?param=class",
		SinaMemberURL:   srv.URL + "/members",
		DatacenterURL:   srv.URL + "/dc",
		Logf:            func(string, ...any) {},
	}
	run, err := CollectSectors(context.Background(), db, opt)
	if err != nil {
		t.Fatalf("collect sectors: %v", err)
	}
	if run.DailyRows != 2 || run.MemberRows != 5 || run.IndustryDaily != 1 || run.ConceptDaily != 1 {
		t.Fatalf("run=%+v", run)
	}
	// 验证 industry 行
	var pct, amount, inflow, leaderPct float64
	var up, down, mcount int
	var leaderCode, leaderName, source string
	err = db.SQL.QueryRow(`SELECT pct,amount,main_inflow,up,down,member_count,leader_code,leader_name,leader_pct,source FROM mkt_sector_daily WHERE date=? AND sector_kind='industry' AND sector_code='new_t1'`, "2026-12-16").
		Scan(&pct, &amount, &inflow, &up, &down, &mcount, &leaderCode, &leaderName, &leaderPct, &source)
	if err != nil {
		t.Fatalf("query industry row: %v", err)
	}
	if pct != 1.5 || amount != 500000 || inflow != 70 || up != 1 || down != 1 || mcount != 3 || leaderCode != "sh600001" || leaderName != "甲股" || leaderPct != 2.0 {
		t.Fatalf("industry row mismatch: pct=%v amt=%v inflow=%v up=%d down=%d mc=%d leader=%s/%s/%v", pct, amount, inflow, up, down, mcount, leaderCode, leaderName, leaderPct)
	}
	if !strings.Contains(source, "sina:list") || !strings.Contains(source, "flow:eastmoney:datacenter") {
		t.Fatalf("source=%q", source)
	}
	// 验证 concept 行（含北交所成员）：
	err = db.SQL.QueryRow(`SELECT main_inflow,up,down,member_count FROM mkt_sector_daily WHERE date=? AND sector_kind='concept' AND sector_code='gn_t1'`, "2026-12-16").
		Scan(&inflow, &up, &down, &mcount)
	if err != nil || inflow != 100 || up != 2 || down != 0 || mcount != 2 {
		t.Fatalf("concept row: inflow=%v up=%d down=%d mc=%d err=%v", inflow, up, down, mcount, err)
	}
	// 幂等重跑：行数不累积，run 行仍 1 条。
	if _, err := CollectSectors(context.Background(), db, opt); err != nil {
		t.Fatalf("rerun: %v", err)
	}
	var dRows, mRows, runRows int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_sector_daily WHERE date='2026-12-16'`).Scan(&dRows)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_sector_member WHERE effective_from='2026-12-16'`).Scan(&mRows)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_run WHERE run_id='fwd-sector-20261216'`).Scan(&runRows)
	if dRows != 2 || mRows != 5 || runRows != 1 {
		t.Fatalf("idempotency: daily=%d member=%d run=%d", dRows, mRows, runRows)
	}
}

// --- 资金流 fake HTTP：pilot 字段/幂等/失败路径/forward ---

func TestCollectFlowFakeHTTP(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-15", "2026-12-16")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "bj920001", "bse", 0.30, false, "2020-01-01")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/qt/stock/fflow/daykline/get", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("secid") {
		case "1.600001":
			_, _ = w.Write([]byte(`{"rc":0,"data":{"code":"600001","name":"甲股","klines":[
				"2026-12-15,20.0,-5.0,-15.0,10.0,10.0,2.0,-0.5,-1.5,1.0,1.0,10.0,0.5,0,0",
				"2026-12-16,50.0,-10.0,-40.0,20.0,30.0,5.0,-1.0,-4.0,2.0,3.0,10.5,1.5,0,0"]}}`))
		default:
			_, _ = w.Write([]byte(`{"rc":0,"data":{"code":"000002","klines":[]}}`))
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	opt := FlowOptions{DB: db, Date: "2026-12-16", Mode: "backfill", OutDir: "", QPS: 2, Workers: 2, MaxAttempts: 1, BaseURL: srv.URL, SourceTag: "em_push2test", IgnoreWindowGuard: true, Logf: func(string, ...any) {}}
	run, err := CollectFlow(context.Background(), opt)
	if err != nil {
		t.Fatalf("collect flow: %v", err)
	}
	if run.OK != 1 || run.Failed != 1 || run.RowsTotal != 2 || run.TargetCodes != 2 {
		t.Fatalf("run=%+v", run)
	}
	var mainNet, superNet, bigNet, mainRatio, closePx, pctChg float64
	var source string
	if err := db.SQL.QueryRow(`SELECT main_net,super_net,big_net,main_ratio,close,pct_chg,source FROM mkt_fund_flow_daily WHERE date='2026-12-16' AND code='sh600001'`).
		Scan(&mainNet, &superNet, &bigNet, &mainRatio, &closePx, &pctChg, &source); err != nil {
		t.Fatalf("query flow row: %v", err)
	}
	if mainNet != 50 || superNet != 30 || bigNet != 20 || mainRatio != 5 || closePx != 10.5 || pctChg != 1.5 || source != "em_push2test" {
		t.Fatalf("flow row mismatch: main=%v super=%v big=%v ratio=%v close=%v pct=%v src=%s", mainNet, superNet, bigNet, mainRatio, closePx, pctChg, source)
	}
	// 失败分片应有记录且北交所未请求（只 2 个沪深 codes）。
	var failParts int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id=? AND status='failed'`, run.RunID).Scan(&failParts)
	if failParts != 1 {
		t.Fatalf("failed parts=%d", failParts)
	}
	var bjRows int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_fund_flow_daily WHERE code='bj920001'`).Scan(&bjRows)
	if bjRows != 0 {
		t.Fatalf("BSE should not be backfilled")
	}
	// 续跑：sh600001 已存在 → 跳过；只剩 sz000002 重试。
	opt.Resume = true
	run2, err := CollectFlow(context.Background(), opt)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if run2.SkippedResume != 1 || run2.OK != 0 || run2.Failed != 1 || run2.RowsTotal != 0 {
		t.Fatalf("resume run=%+v", run2)
	}
	// forward 模式：只写目标日 1 行。
	opt.Resume = false
	opt.Mode = "forward"
	opt.RunID = "fwd-fflow-20261216"
	run3, err := CollectFlow(context.Background(), opt)
	if err != nil {
		t.Fatalf("forward: %v", err)
	}
	if run3.OK != 1 || run3.RowsTargetDate != 1 || run3.Failed != 1 {
		t.Fatalf("forward run=%+v", run3)
	}
}

// --- 池内分钟 fake HTTP ---

func TestCollectFlowDailyFakeHTTP(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-16")
	for _, c := range []string{"sh600001", "sz000002", "sh600003", "sz300004", "sh600005"} {
		addSecurity(t, db, c, "main", 0.10, false, "2020-01-01")
	}
	addSecurity(t, db, "bj920001", "bse", 0.30, false, "2020-01-01")
	addSnapshot(t, db, "2026-12-16", "sh600001", 10, 10.6, 9.9, 10.5, 10.0, 5.0, 1000, 2000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 10, 10.2, 9.8, 10.0, 10.0, 0, 1000, 2000, false)
	addSnapshot(t, db, "2026-12-16", "sh600003", 10, 10.2, 9.8, 10.0, 10.0, 0, 1000, 2000, false)
	addSnapshot(t, db, "2026-12-16", "sz300004", 10, 10.2, 9.8, 10.0, 10.0, 0, 1000, 2000, false)
	addSnapshot(t, db, "2026-12-16", "sh600005", 10, 10.2, 9.8, 10.0, 10.0, 0, 1000, 2000, false)
	addSnapshot(t, db, "2026-12-16", "bj920001", 5, 5.2, 4.9, 5.1, 5.0, 2.0, 100, 100, false)
	mk := func(code, name string, mkt int, closePx, pct, main, sup, big, mid, small, mr, spr, br, midr, smr float64) map[string]any {
		return map[string]any{"f12": code, "f14": name, "f13": mkt, "f2": closePx, "f3": pct, "f6": 2000.0,
			"f62": main, "f66": sup, "f72": big, "f78": mid, "f84": small,
			"f184": mr, "f69": spr, "f75": br, "f81": midr, "f87": smr}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/qt/clist/get", func(w http.ResponseWriter, r *http.Request) {
		rows := []map[string]any{
			mk("600001", "甲股", 1, 10.5, 5.0, 100, 60, 40, -70, -30, 5.0, 3.0, 2.0, -3.5, -1.5), // accept
			mk("000002", "乙股", 0, 10.0, 0.0, 100, 60, 30, -70, -30, 5.0, 3.0, 2.0, -3.5, -1.5), // internal: main != super+big
			mk("600003", "丙股", 1, 10.0, 0.0, 100, 60, 40, -70, -30, 5.0, 3.0, 2.0, -3.5, -1.5), // datacenter mismatch
			mk("300004", "丁股", 0, 9.9, 0.0, 100, 60, 40, -70, -30, 5.0, 3.0, 2.0, -3.5, -1.5),  // snapshot close mismatch
			// 600005 缺失
			mk("920001", "北股", 0, 5.1, 2.0, 10, 0, 10, -10, 0, 0.5, 0, 0.5, -0.5, 0), // BSE excluded
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"total": len(rows), "diff": rows}})
	})
	mux.HandleFunc("/dc", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"result":{"pages":1,"count":3,"data":[
			{"SECURITY_CODE":"600001","PRIME_INFLOW":100,"SUPERDEAL_INFLOW":80,"SUPERDEAL_OUTFLOW":20,"BIGDEAL_INFLOW":50,"BIGDEAL_OUTFLOW":10,"CLOSE_PRICE":10.5,"CHANGE_RATE":5.0},
			{"SECURITY_CODE":"000002","PRIME_INFLOW":100,"SUPERDEAL_INFLOW":80,"SUPERDEAL_OUTFLOW":20,"BIGDEAL_INFLOW":50,"BIGDEAL_OUTFLOW":10,"CLOSE_PRICE":10.0,"CHANGE_RATE":0.0},
			{"SECURITY_CODE":"600003","PRIME_INFLOW":999,"SUPERDEAL_INFLOW":60,"SUPERDEAL_OUTFLOW":0,"BIGDEAL_INFLOW":40,"BIGDEAL_OUTFLOW":0,"CLOSE_PRICE":10.0,"CHANGE_RATE":0.0},
			{"SECURITY_CODE":"300004","PRIME_INFLOW":100,"SUPERDEAL_INFLOW":60,"SUPERDEAL_OUTFLOW":0,"BIGDEAL_INFLOW":40,"BIGDEAL_OUTFLOW":0,"CLOSE_PRICE":10.0,"CHANGE_RATE":0.0}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	run, err := CollectFlowDaily(context.Background(), FlowDailyOptions{
		DB: db, Date: "2026-12-16", OutDir: t.TempDir(), QPS: 2, MaxAttempts: 1, IgnoreWindowGuard: true,
		EMBaseURL: srv.URL, DatacenterURL: srv.URL + "/dc", SourceTag: "em_push2test", Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("flow daily: %v", err)
	}
	if run.Accepted != 1 || run.Written != 1 || run.RejectedInternal != 1 || run.RejectedDatacenter != 1 || run.RejectedSnapshot != 1 || run.RejectedMissing != 1 {
		t.Fatalf("run=%+v", run)
	}
	if run.DatacenterMatched != 1 || run.UniverseBSE != 1 || run.UniverseTarget != 5 {
		t.Fatalf("run=%+v", run)
	}
	var main, sup, big, mid, sm, mr float64
	var src string
	if err := db.SQL.QueryRow(`SELECT main_net,super_net,big_net,mid_net,small_net,main_ratio,source FROM mkt_fund_flow_daily WHERE date='2026-12-16' AND code='sh600001'`).
		Scan(&main, &sup, &big, &mid, &sm, &mr, &src); err != nil {
		t.Fatalf("query: %v", err)
	}
	if main != 100 || sup != 60 || big != 40 || mid != -70 || sm != -30 || mr != 5.0 || src != "em_push2test" {
		t.Fatalf("row mismatch: main=%v sup=%v big=%v mid=%v small=%v mr=%v src=%s", main, sup, big, mid, sm, mr, src)
	}
	var bse, total int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_fund_flow_daily WHERE code LIKE 'bj%'`).Scan(&bse)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_fund_flow_daily`).Scan(&total)
	if bse != 0 || total != 1 {
		t.Fatalf("bse=%d total=%d", bse, total)
	}
	// 幂等重跑：仍 1 行。
	if _, err := CollectFlowDaily(context.Background(), FlowDailyOptions{
		DB: db, Date: "2026-12-16", OutDir: t.TempDir(), QPS: 2, MaxAttempts: 1, IgnoreWindowGuard: true,
		EMBaseURL: srv.URL, DatacenterURL: srv.URL + "/dc", SourceTag: "em_push2test", Logf: func(string, ...any) {},
	}); err != nil {
		t.Fatalf("rerun: %v", err)
	}
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_fund_flow_daily`).Scan(&total)
	if total != 1 {
		t.Fatalf("idempotency total=%d", total)
	}
}

func TestCollectMinuteFakeHTTP(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-16")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sh600003", "main", 0.10, false, "2020-01-01")
	addSnapshot(t, db, "2026-12-16", "sh600001", 10, 10.2, 9.9, 10.1, 10.0, 1.0, 1000, 100000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 20, 20.2, 19.9, 20.1, 20.0, 0.5, 2000, 800000, false)
	addSnapshot(t, db, "2026-12-16", "sh600003", 5, 5, 5, 5, 5, 0, 0, 0, true) // 停牌 → 不入池

	// 池：成交额降序 → sz000002, sh600001；停牌排除。
	pool, err := SelectMinutePool(context.Background(), db, "2026-12-16", 800)
	if err != nil || len(pool) != 2 || pool[0].Code != "sz000002" || pool[1].Code != "sh600001" {
		t.Fatalf("pool=%v err=%v", pool, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/appstock/app/minute/query", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		rows := []string{"0930 10.00 100 100000.00", "0931 10.10 250 252500.00", "0932 10.05 300 302000.00", "1500 10.30 500 503000.00", "1506 10.30 510 513000.00"}
		if code == "sz000002" {
			rows = []string{"0930 20.00 50 100000.00", "0931 20.10 80 160800.00"}
		}
		arr, _ := json.Marshal(rows)
		fmt.Fprintf(w, `{"code":0,"data":{"%s":{"data":{"date":"20261216","data":%s}}}}`, code, string(arr))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	outDir := t.TempDir()
	opt := MinuteOptions{DB: db, Date: "2026-12-16", OutDir: outDir, PoolLimit: 800, QPS: 2, Workers: 2, MaxAttempts: 1, BaseURL: srv.URL + "/appstock/app/minute/query", IgnoreWindowGuard: true, Logf: func(string, ...any) {}}
	run, err := CollectMinute(context.Background(), opt)
	if err != nil {
		t.Fatalf("collect minute: %v", err)
	}
	if run.OK != 2 || run.Failed != 0 || run.CoveragePct != 100 || run.BarsTotal != 6 {
		t.Fatalf("run=%+v", run)
	}
	var bars int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_minute_bar WHERE trade_date='2026-12-16' AND code='sh600001'`).Scan(&bars)
	if bars != 4 {
		t.Fatalf("sh600001 bars=%d", bars)
	}
	var vol, amt float64
	_ = db.SQL.QueryRow(`SELECT volume,amount FROM mkt_minute_bar WHERE code='sh600001' AND bar_time='09:31'`).Scan(&vol, &amt)
	if vol != 15000 || amt != 152500 {
		t.Fatalf("09:31 vol=%v amt=%v", vol, amt)
	}
	var okParts int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id=? AND status='ok' AND raw_sha256<>''`, run.RunID).Scan(&okParts)
	if okParts != 2 {
		t.Fatalf("ok parts=%d", okParts)
	}
	// 幂等重跑 + resume：跳过全部；行数不翻倍。
	opt.Resume = true
	run2, err := CollectMinute(context.Background(), opt)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if run2.SkippedResume != 2 || run2.OK != 0 || run2.CoveragePct != 100 {
		t.Fatalf("resume run=%+v", run2)
	}
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_minute_bar WHERE trade_date='2026-12-16'`).Scan(&bars)
	if bars != 6 {
		t.Fatalf("bars after resume=%d", bars)
	}
}

// --- 盘中聚合/重放 ---

func TestIntradayReplayAndAggregate(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-15", "2026-12-16")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz300003", "gem", 0.20, false, "2020-01-01")
	addSecurity(t, db, "sh600004", "main", 0.10, false, "2020-01-01")
	// 600001 涨停；000002 跌停；300003 炸板（high 触及涨停但收低于涨停）；600004 停牌
	addSnapshot(t, db, "2026-12-16", "sh600001", 10.5, 11.0, 10.2, 11.0, 10.0, 10.0, 1000, 500000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 9.0, 9.1, 9.0, 9.0, 10.0, -10.0, 1000, 300000, false)
	addSnapshot(t, db, "2026-12-16", "sz300003", 11.0, 12.0, 10.8, 11.5, 10.0, 15.0, 1000, 200000, false)
	addSnapshot(t, db, "2026-12-16", "sh600004", 5, 5, 5, 5, 5.0, 0, 0, 0, true)
	// breadth 表（测试内建最小结构，与 research.db 一致）
	mustExec(t, db, `CREATE TABLE IF NOT EXISTS mkt_market_breadth_daily (date TEXT PRIMARY KEY, universe INTEGER, up INTEGER, down INTEGER, flat INTEGER, limit_up INTEGER, limit_down INTEGER, broken INTEGER, amount REAL, median_pct REAL, source TEXT)`)
	mustExec(t, db, `INSERT INTO mkt_market_breadth_daily(date,universe,up,down,flat,limit_up,limit_down,broken,amount,median_pct,source) VALUES('2026-12-16',4,2,1,0,1,1,1,1000000,10,'test')`)
	run, err := CollectIntraday(context.Background(), IntradayOptions{DB: db, Date: "2026-12-16", ReplayFromDB: true, TS: "15:00", DryRun: true, Logf: func(string, ...any) {}})
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	agg := run.LastAgg
	if agg == nil || agg.Universe != 4 || agg.Up != 2 || agg.Down != 1 || agg.Flat != 0 || agg.Halted != 1 || agg.LimitUp != 1 || agg.LimitDown != 1 || agg.Broken != 1 {
		t.Fatalf("agg=%+v", agg)
	}
	if agg.Amount != 1000000 || agg.MedianPct != 10 { // pcts: -10, 10, 15 → median 10
		t.Fatalf("amount=%v median=%v", agg.Amount, agg.MedianPct)
	}
	cmp := run.ReplayCompare
	if cmp == nil || !cmp.MatchUniverse || !cmp.MatchUpDownFlat || !cmp.MatchLimitPool || !cmp.MatchAmount || !cmp.MatchMedian {
		t.Fatalf("compare=%+v", cmp)
	}
	// 重放不得写库。
	var n int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_intraday_aggregate`).Scan(&n)
	if n != 0 {
		t.Fatalf("replay wrote rows: %d", n)
	}
	// 槽时间：共 82 个（09:30–11:30 41 个 + 13:00–15:00 41 个）。
	slots := IntradaySlots()
	if len(slots) != 82 || slots[0] != "09:30" || slots[40] != "11:30" || slots[41] != "13:00" || slots[81] != "15:00" {
		t.Fatalf("slots=%d first=%s mid=%s last=%s", len(slots), slots[0], slots[41], slots[len(slots)-1])
	}
}

// 休市日守卫：minute 必须在选池前按 mkt_trading_calendar 跳过（不报错、不抓取、不写库）。
func TestCollectMinuteGuardSkipsNonTradingDay(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-16")
	mustExec(t, db, `INSERT INTO mkt_trading_calendar(date,is_open,note,source,updated_at) VALUES('2026-12-19',0,'weekend','test','2026-12-16 00:00:00')`)
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.NotFound(w, r)
	}))
	defer srv.Close()
	run, err := CollectMinute(context.Background(), MinuteOptions{
		DB: db, Date: "2026-12-19", OutDir: t.TempDir(), PoolLimit: 800, QPS: 2, MaxAttempts: 1,
		BaseURL: srv.URL, FallbackBaseURL: srv.URL, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("rest day should skip, not error: %v", err)
	}
	if calls != 0 {
		t.Fatalf("rest day must not fetch: calls=%d", calls)
	}
	if len(run.Warnings) == 0 || !strings.Contains(run.Warnings[0], "non_trading_day:2026-12-19") {
		t.Fatalf("warnings=%v", run.Warnings)
	}
	if run.PoolSize != 0 || run.BarsTotal != 0 || run.Date != "2026-12-19" {
		t.Fatalf("run=%+v", run)
	}
	var rows, runs, parts int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_minute_bar WHERE trade_date='2026-12-19'`).Scan(&rows)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_run WHERE run_id='fwd-minute-20261219'`).Scan(&runs)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id='fwd-minute-20261219'`).Scan(&parts)
	if rows != 0 || runs != 0 || parts != 0 {
		t.Fatalf("rest day wrote DB: rows=%d runs=%d parts=%d", rows, runs, parts)
	}
}

// 分钟池回退：目标日快照缺失（分钟任务 15:12 早于 EOD 15:35）时用最近可得快照（T-1），并记录 refDate。
func TestSelectMinutePoolFallsBackToLatestSnapshot(t *testing.T) {
	db := testDB(t)
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "bj920001", "bse", 0.30, false, "2020-01-01")
	addSnapshot(t, db, "2026-12-16", "sh600001", 10, 10.6, 9.9, 10.5, 10.0, 5.0, 1000, 100000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 10, 10.2, 9.8, 9.9, 10.0, -1.0, 2000, 200000, false)
	addSnapshot(t, db, "2026-12-16", "bj920001", 5, 5.3, 5.0, 5.25, 5.0, 5.0, 100, 10000, false)
	// 12-17 15:12 时当日快照尚未生成 → 回退 12-16；仅沪深、按 amount 降序、剔除北交所。
	pool, ref, err := SelectMinutePoolWithRef(context.Background(), db, "2026-12-17", 800)
	if err != nil {
		t.Fatalf("fallback pool: %v", err)
	}
	if ref != "2026-12-16" || len(pool) != 2 || pool[0].Code != "sz000002" || pool[1].Code != "sh600001" || pool[0].Rank != 1 || pool[1].Rank != 2 {
		t.Fatalf("fallback ref=%s pool=%+v", ref, pool)
	}
	// 当日快照存在 → ref=当日（原行为）。
	pool2, ref2, err := SelectMinutePoolWithRef(context.Background(), db, "2026-12-16", 800)
	if err != nil || ref2 != "2026-12-16" || len(pool2) != 2 {
		t.Fatalf("same-day ref=%s pool=%d err=%v", ref2, len(pool2), err)
	}
	// 回退也无快照 → 空池、ref 为空（调用方报 pool empty）。
	pool3, ref3, err := SelectMinutePoolWithRef(context.Background(), db, "2026-12-15", 800)
	if err != nil || len(pool3) != 0 || ref3 != "2026-12-15" {
		t.Fatalf("no-snapshot ref=%s pool=%d err=%v", ref3, len(pool3), err)
	}
}

func TestIntradayOnceFakeHTTP(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-16")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/qt/clist/get", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"total":2,"diff":[
			{"f2":10.5,"f3":5.0,"f5":100,"f6":100000,"f12":"600001","f13":1,"f14":"甲股","f15":10.6,"f16":10.0,"f17":10.0,"f18":10.0},
			{"f2":9.8,"f3":-2.0,"f5":200,"f6":200000,"f12":"000002","f13":0,"f14":"乙股","f15":10.0,"f16":9.7,"f17":10.0,"f18":10.0}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	outDir := t.TempDir()
	run, err := CollectIntraday(context.Background(), IntradayOptions{
		DB: db, Date: "2026-12-16", TS: "10:00", Once: true, DryRun: true, AllowOutside: true,
		QPS: 2, MaxAttempts: 1, EMBaseURL: srv.URL, SinaBaseURL: srv.URL, OutDir: outDir, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("intraday once: %v", err)
	}
	if run.LastAgg == nil || run.LastAgg.TS != "10:00" || run.LastAgg.Session != "morning" || run.LastAgg.Universe != 2 || run.LastAgg.Up != 1 || run.LastAgg.Down != 1 {
		t.Fatalf("agg=%+v", run.LastAgg)
	}
	var n int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_intraday_aggregate`).Scan(&n)
	if n != 0 {
		t.Fatalf("dry-run wrote %d rows", n)
	}
	// 非 dry-run 写库（单槽，ts=10:03），并幂等覆盖。
	run2, err := CollectIntraday(context.Background(), IntradayOptions{
		DB: db, Date: "2026-12-16", TS: "10:03", Once: true, DryRun: false, AllowOutside: true,
		QPS: 2, MaxAttempts: 1, EMBaseURL: srv.URL, SinaBaseURL: srv.URL, OutDir: outDir, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("intraday once write: %v", err)
	}
	if run2.RowsTotal != 1 {
		t.Fatalf("rows=%d", run2.RowsTotal)
	}
	var up int
	_ = db.SQL.QueryRow(`SELECT up FROM mkt_intraday_aggregate WHERE date='2026-12-16' AND ts='10:03'`).Scan(&up)
	if up != 1 {
		t.Fatalf("db up=%d", up)
	}
}

// --- 竞价 ---

func TestAuctionProbeAndFallback(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-16", "2026-12-17")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSnapshot(t, db, "2026-12-16", "sh600001", 10, 10.2, 9.9, 10.1, 10.0, 1.0, 1000, 100000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 20, 20.2, 19.9, 20.1, 20.0, 0.5, 2000, 800000, false)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/qt/ulist.np/get", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"total":2,"diff":[
			{"f2":10.30,"f5":50,"f6":51500,"f12":"600001","f13":1,"f14":"甲股","f17":10.20,"f18":10.00},
			{"f2":20.10,"f5":20,"f6":40200,"f12":"000002","f13":0,"f14":"乙股","f17":20.00,"f18":20.00}]}}`))
	})
	mux.HandleFunc("/api/qt/clist/get", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"total":2,"diff":[
			{"f2":10.25,"f3":2.5,"f5":100,"f6":100000,"f12":"600001","f13":1,"f14":"甲股","f15":10.3,"f16":10.0,"f17":10.20,"f18":10.0},
			{"f2":20.05,"f3":0.25,"f5":200,"f6":200000,"f12":"000002","f13":0,"f14":"乙股","f15":20.1,"f16":19.9,"f17":20.00,"f18":20.0}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	outDir := t.TempDir()

	// 1) live 探针（dry-run，非竞价时段 → probe_outside_session，不落库）。
	run, err := CollectAuction(context.Background(), AuctionOptions{
		DB: db, Date: "2026-12-16", Mode: "live", PoolLimit: 10, TS: "16:30", DryRun: true,
		AllowOutside: true, QPS: 2, MaxAttempts: 1, EMBaseURL: srv.URL, OutDir: outDir, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("auction probe: %v", err)
	}
	if run.SamplesOK != 1 || run.RowsTotal != 2 || run.ValidPrice != 2 || run.PositiveVol != 2 || run.Samples != 1 {
		t.Fatalf("probe run=%+v", run)
	}
	var n int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_auction_snapshot`).Scan(&n)
	if n != 0 {
		t.Fatalf("dry-run wrote rows: %d", n)
	}
	// 2) open-fallback（2026-12-17，池取 12-16 快照）：写 2 行 09:30 开盘价，标注无竞价。
	fb, err := CollectAuction(context.Background(), AuctionOptions{
		DB: db, Date: "2026-12-17", Mode: "open-fallback", PoolLimit: 10,
		QPS: 2, MaxAttempts: 1, EMBaseURL: srv.URL, OutDir: outDir, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("fallback: %v", err)
	}
	if fb.RowsTotal != 2 || fb.PoolRefDate != "2026-12-16" || fb.SamplesOK != 1 {
		t.Fatalf("fallback run=%+v", fb)
	}
	var phase, src string
	var price float64
	err = db.SQL.QueryRow(`SELECT phase,price,source FROM mkt_auction_snapshot WHERE date='2026-12-17' AND code='sh600001'`).Scan(&phase, &price, &src)
	if err != nil || phase != "open_fallback" || price != 10.2 || !strings.Contains(src, "derived:open_price") {
		t.Fatalf("fallback row phase=%s price=%v src=%s err=%v", phase, price, src, err)
	}
	// 3) 有 live 行时默认跳过 fallback。
	mustExec(t, db, `INSERT INTO mkt_auction_snapshot(date,code,ts,phase,price,matched_vol,matched_amt,source,fetched_at) VALUES('2026-12-17','sh600001','09:23:00','call_auction',10.3,100,10000,'test','2026-12-17 09:23:00')`)
	skip, err := CollectAuction(context.Background(), AuctionOptions{
		DB: db, Date: "2026-12-17", Mode: "open-fallback", PoolLimit: 10,
		QPS: 2, MaxAttempts: 1, EMBaseURL: srv.URL, OutDir: outDir, Logf: func(string, ...any) {},
	})
	if err != nil || skip.Mode != "open_fallback_skipped_existing" {
		t.Fatalf("skip fallback: mode=%s err=%v", skip.Mode, err)
	}
}

// --- 新闻归档 fake HTTP ---

func TestCollectNewsFakeHTTP(t *testing.T) {
	db := testDB(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/comm/web/getNewsByColumns", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"list":[
			{"title":"东财标题1","summary":"东财摘要1","mediaName":"东方财富","showTime":"2026-12-16 16:00:00","uniqueUrl":"https://example.com/em1"},
			{"title":"东财标题2","summary":"东财摘要2","mediaName":"证券时报","showTime":"2099-01-01 00:00:00","uniqueUrl":"https://example.com/em2"}]}}`))
	})
	mux.HandleFunc("/api/zhibo/feed", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"data":{"feed":{"list":[
			{"rich_text":"【新浪快讯】测试摘要","create_time":"2026-12-16 16:01:00","docurl":"https://example.com/sina1","ext":"{\"stocks\":[{\"market\":\"cn\",\"symbol\":\"sh600001\",\"key\":\"甲股\"}]}"}]}}}}`))
	})
	mux.HandleFunc("/tapp/news/push/stock/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"list":[{"title":"同花顺标题","digest":"同花顺摘要","url":"https://example.com/ths1","ctime":"1765872000","tag":"","tags":[{"name":"公司"}],"stock":[{"name":"甲股","stockCode":"600001","stockMarket":"sh"}]}]}}`))
	})
	mux.HandleFunc("/api/ajax/getlistbycid", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"NewsTitle":"第一财经标题","NewsNotes":"第一财经摘要","NewsSource":"第一财经","CreateDate":"2026-12-16 16:02:00","NewsUrl":"https://example.com/yc1"}]`))
	})
	mux.HandleFunc("/apiv1/content/lives", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"items":[{"title":"","content_text":"华尔街见闻快讯内容测试。第二句话。","display_time":1765872000,"uri":"https://example.com/wscn1","global_channel_name":"全球"}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	opt := NewsOptions{
		DB: db, OutDir: t.TempDir(), QPS: 2, MaxAttempts: 1, DisableBody: true,
		EastmoneyURL: srv.URL + "/comm/web/getNewsByColumns?client=web&",
		SinaURL:      srv.URL + "/api/zhibo/feed?x=1",
		THSURL:       srv.URL + "/tapp/news/push/stock/?x=1",
		YicaiBase:    srv.URL + "/api/ajax/getlistbycid",
		WSCNBase:     srv.URL + "/apiv1/content/lives",
		Logf:         func(string, ...any) {},
	}
	run, err := CollectNews(context.Background(), opt)
	if err != nil {
		t.Fatalf("collect news: %v", err)
	}
	// 东财2 + 新浪1 + 同花顺1 + 一财1 + 见闻1 = 6
	if run.Polls != 1 || run.ItemsFetched != 11 || run.ItemsNew != 6 || run.ItemsToday != 6 || run.BodySkipped != 6 {
		t.Fatalf("run=%+v", run)
	}
	var cnt int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_news_item`).Scan(&cnt)
	if cnt != 6 {
		t.Fatalf("db count=%d", cnt)
	}
	// 校验 published_at ≤ fetched_at（未来时间被 clamp 并标记）。
	var pub, fetched, raw string
	err = db.SQL.QueryRow(`SELECT published_at,fetched_at,raw_json FROM mkt_news_item WHERE title='东财标题2'`).Scan(&pub, &fetched, &raw)
	if err != nil {
		t.Fatalf("query clamped item: %v", err)
	}
	if pub > fetched || !strings.Contains(raw, `"published_at_clamped":true`) {
		t.Fatalf("clamp failed: pub=%s fetched=%s raw=%s", pub, fetched, raw)
	}
	var pubAll int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_news_item WHERE published_at > fetched_at OR published_at=''`).Scan(&pubAll)
	if pubAll != 0 {
		t.Fatalf("published_at > fetched_at rows=%d", pubAll)
	}
	// 新浪关联股票落库。
	var stocks string
	_ = db.SQL.QueryRow(`SELECT stocks_json FROM mkt_news_item WHERE source_id='sina-news'`).Scan(&stocks)
	if !strings.Contains(stocks, "sh600001") {
		t.Fatalf("stocks_json=%s", stocks)
	}
	// 第二轮：全部已存在 → 新增 0，条目不重复。
	run2, err := CollectNews(context.Background(), opt)
	if err != nil {
		t.Fatalf("second poll: %v", err)
	}
	if run2.ItemsNew != 0 || run2.Polls != 1 {
		t.Fatalf("second poll run=%+v", run2)
	}
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_news_item`).Scan(&cnt)
	if cnt != 6 {
		t.Fatalf("db count after 2nd poll=%d", cnt)
	}
}

// --- 快照扩展字段（独立表）fake HTTP ---

func makeTencentLine(t *testing.T, code6, name, vr, date string) string {
	f := make([]string, 88)
	f[1] = name
	f[2] = code6
	f[3] = "10.50"
	f[4] = "10.00"
	f[5] = "10.10"
	f[30] = date + "150000"
	f[38] = "1.23"
	f[39] = "10.0"
	f[44] = "50.0"
	f[45] = "60.0"
	f[46] = "2.0"
	f[49] = vr
	return strings.Join(f, "~")
}

func TestCollectSnapshotExtFakeHTTP(t *testing.T) {
	db := testDB(t)
	seedCalendar(t, db, "2026-12-16")
	addSecurity(t, db, "sh600001", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "sz000002", "main", 0.10, false, "2020-01-01")
	addSecurity(t, db, "bj920001", "bse", 0.30, false, "2020-01-01")
	addSnapshot(t, db, "2026-12-16", "sh600001", 10, 10.6, 9.9, 10.5, 10.0, 5.0, 1000, 100000, false)
	addSnapshot(t, db, "2026-12-16", "sz000002", 10, 10.2, 9.8, 9.9, 10.0, -1.0, 2000, 200000, false)
	addSnapshot(t, db, "2026-12-16", "bj920001", 5, 5.3, 5.0, 5.25, 5.0, 5.0, 100, 10000, false)
	// 板块成分（新浪映射）：600001 行业+概念；000002 无行业；920001 无。
	mustExec(t, db, `INSERT INTO mkt_sector_member(sector_kind,sector_code,sector_name,code,effective_from,confidence,source,fetched_at) VALUES('industry','new_t1','测试行业','sh600001','2026-12-16','observed','test','2026-12-16 16:30:00')`)
	mustExec(t, db, `INSERT INTO mkt_sector_member(sector_kind,sector_code,sector_name,code,effective_from,confidence,source,fetched_at) VALUES('concept','gn_t1','测试概念','sh600001','2026-12-16','observed','test','2026-12-16 16:30:00')`)
	mustExec(t, db, `INSERT INTO mkt_sector_member(sector_kind,sector_code,sector_name,code,effective_from,confidence,source,fetched_at) VALUES('concept','gn_t2','第二概念','sh600001','2026-12-16','observed','test','2026-12-16 16:30:00')`)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dc" {
			_, _ = w.Write([]byte(`{"success":true,"result":{"pages":1,"count":2,"data":[
				{"SECURITY_CODE":"600001","PRIME_INFLOW":1000,"CLOSE_PRICE":10.5,"CHANGE_RATE":5.0},
				{"SECURITY_CODE":"000002","PRIME_INFLOW":-500,"CLOSE_PRICE":9.9,"CHANGE_RATE":-1.0}]}}`))
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/q=") {
			http.NotFound(w, r)
			return
		}
		codes := strings.Split(strings.TrimPrefix(r.URL.Path, "/q="), ",")
		var lines []string
		for _, c := range codes {
			vr := "0.81"
			if c == "sz000002" {
				vr = "1.10"
			}
			if c == "bj920001" {
				vr = "-"
			}
			prefix := c[:2]
			lines = append(lines, fmt.Sprintf(`v_%s="%s";`, c, makeTencentLine(t, c[2:], "股"+c[2:], vr, "20261216")))
			_ = prefix
		}
		body, _ := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(strings.Join(lines, "\n")))
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// Dry-run 契约：不写 DB（ext 行 / run 行 / parts 均 0）。修复前 FetchTencentQuotes 会无条件 UpsertPart 写 112 条 tencent 分片。
	if _, err := CollectSnapshotExt(context.Background(), EnrichOptions{
		DB: db, Date: "2026-12-16", OutDir: t.TempDir(), QPS: 2, MaxAttempts: 1, DryRun: true,
		TencentBase: srv.URL + "/q=", DatacenterURL: srv.URL + "/dc", IgnoreWindowGuard: true, Logf: func(string, ...any) {},
	}); err != nil {
		t.Fatalf("dry-run ext: %v", err)
	}
	var dryExt, dryRun, dryPart int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_market_snapshot_ext WHERE date='2026-12-16'`).Scan(&dryExt)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_run WHERE run_id='fwd-ext-20261216'`).Scan(&dryRun)
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM data_ingest_part WHERE run_id='fwd-ext-20261216'`).Scan(&dryPart)
	if dryExt != 0 || dryRun != 0 || dryPart != 0 {
		t.Fatalf("dry-run wrote DB: ext=%d run=%d part=%d", dryExt, dryRun, dryPart)
	}
	outDir := t.TempDir()
	run, err := CollectSnapshotExt(context.Background(), EnrichOptions{
		DB: db, Date: "2026-12-16", OutDir: outDir, QPS: 2, MaxAttempts: 1,
		TencentBase: srv.URL + "/q=", DatacenterURL: srv.URL + "/dc", IgnoreWindowGuard: true, Logf: func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("collect ext: %v", err)
	}
	if run.RowsUpserted != 3 || run.Coverage["volume_ratio"] != 2 || run.Coverage["industry"] != 1 || run.Coverage["concepts_json"] != 1 || run.Coverage["main_inflow"] != 2 {
		t.Fatalf("run=%+v coverage=%v", run, run.Coverage)
	}
	// 600001 全字段
	var vr float64
	var ind, con, flowJSON string
	var inflow, ratio float64
	err = db.SQL.QueryRow(`SELECT volume_ratio,industry,concepts_json,main_inflow,main_inflow_ratio,flow_json FROM mkt_market_snapshot_ext WHERE date='2026-12-16' AND code='sh600001'`).
		Scan(&vr, &ind, &con, &inflow, &ratio, &flowJSON)
	if err != nil || vr != 0.81 || ind != "测试行业" || !strings.Contains(con, "测试概念") || !strings.Contains(con, "第二概念") || inflow != 1000 || ratio != 1.0 || !strings.Contains(flowJSON, "PRIME_INFLOW") {
		t.Fatalf("600001 ext: vr=%v ind=%s con=%s inflow=%v ratio=%v flow=%s err=%v", vr, ind, con, inflow, ratio, flowJSON, err)
	}
	// 000002：行业/概念 NULL；量比 1.10；主力 -500，ratio = -500/200000*100 = -0.25
	var indNull *string
	err = db.SQL.QueryRow(`SELECT volume_ratio,industry,main_inflow,main_inflow_ratio FROM mkt_market_snapshot_ext WHERE date='2026-12-16' AND code='sz000002'`).
		Scan(&vr, &indNull, &inflow, &ratio)
	if err != nil || vr != 1.10 || indNull != nil || inflow != -500 || ratio != -0.25 {
		t.Fatalf("000002 ext: vr=%v ind=%v inflow=%v ratio=%v err=%v", vr, indNull, inflow, ratio, err)
	}
	// 920001：量比 NULL（腾讯返回 "-"），主力 NULL。
	var vrNull, inflowNull *float64
	err = db.SQL.QueryRow(`SELECT volume_ratio,main_inflow,industry FROM mkt_market_snapshot_ext WHERE date='2026-12-16' AND code='bj920001'`).Scan(&vrNull, &inflowNull, &indNull)
	if err != nil {
		t.Fatalf("920001 ext query: %v", err)
	}
	if vrNull != nil || inflowNull != nil || indNull != nil {
		t.Fatalf("920001 should be NULL: vr=%v inflow=%v ind=%v", vrNull, inflowNull, indNull)
	}
	// 原快照保持不变（行数/内容指纹）。
	var snapCount int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM mkt_market_snapshot WHERE date='2026-12-16' AND source='test'`).Scan(&snapCount)
	if snapCount != 3 {
		t.Fatalf("snapshot modified: %d", snapCount)
	}
	md := RenderEnrichmentMarkdown(run)
	if !strings.Contains(md, "mkt_market_snapshot_ext") || !strings.Contains(md, "tencent_qt") || !strings.Contains(md, "em_datacenter") {
		t.Fatalf("markdown missing expected sections")
	}
	files, _ := filepath.Glob(filepath.Join(outDir, "*.json"))
	_ = files
}

// --- 工具函数 ---

func TestNewsHelpers(t *testing.T) {
	if got := normalizeCNCode("600519"); got != "sh600519" {
		t.Fatalf("normalize: %s", got)
	}
	if got := normalizeCNCode("000001"); got != "sz000001" {
		t.Fatalf("normalize: %s", got)
	}
	if got := normalizeCNCode("920001"); got != "bj920001" {
		t.Fatalf("normalize: %s", got)
	}
	if got := normalizeCNCode("300750"); got != "sz300750" {
		t.Fatalf("normalize: %s", got)
	}
	if k1, k2 := newsItemKey("sina-news", "https://a.com/x?utm_source=1", "T", "", ""), newsItemKey("sina-news", "https://a.com/x", "T", "", ""); k1 != k2 {
		t.Fatalf("canonical url dedupe failed: %s != %s", k1, k2)
	}
	// 标题清洗
	if got := cleanNewsText("  <b>标题</b>&amp;摘要  "); got != "标题 &摘要" {
		t.Fatalf("clean: %q", got)
	}
	// 时间解析
	if at := parseNewsTime("2026-12-16 16:00:00"); at.IsZero() || at.Format("2006-01-02 15:04:05") != "2026-12-16 16:00:00" {
		t.Fatalf("parse time: %v", at)
	}
	if at := parseNewsTime("1765872000"); at.IsZero() {
		t.Fatalf("parse unix: %v", at)
	}
	_ = html.EscapeString
}

// 防止并发测试写同一 DB 的锁问题（所有测试独立 temp DB）。
var _ = sync.Mutex{}
var _ = time.Second
