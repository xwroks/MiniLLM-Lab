package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"aiguling/pkg/store"
)

// seedAdminReportFixture 建立含 2 个会员 + 1 个管理员的最小报表数据集。
func seedAdminReportFixture(t *testing.T) (*store.DB, int64, int64, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "admin_report.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	uA, err := db.CreateUser("rep_a", "h", "s", "甲用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	uB, err := db.CreateUser("rep_b", "h", "s", "乙用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := db.CreateUser("rep_admin", "h", "s", "管理员", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	raw := db.DB()
	ledger := func(uid int64, date string, total, cash float64, pos int) {
		if _, err := raw.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json)
			VALUES(?,?,?,?,?,0,0,'[]')`, uid, date, total, cash, pos); err != nil {
			t.Fatalf("insert ledger %s: %v", date, err)
		}
	}
	trade := func(uid int64, code, side string, shares int, price, amount, commission, stamp, transfer, cost, realized float64, ts, strategy string) {
		if _, err := raw.Exec(`INSERT INTO trades(user_id,code,name,side,shares,price,amount,commission,stamp_tax,transfer_fee,cost_basis,realized_pnl,time,reason,actor,strategy_id,source)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, uid, code, "测试股", side, shares, price, amount, commission, stamp, transfer, cost, realized, ts, "测试原因", "ai_auto", strategy, "swing"); err != nil {
			t.Fatalf("insert trade %s: %v", ts, err)
		}
	}
	// 甲：12-01 10 万 → 12-02 10.1 万 → 12-03 10.05 万（当日注资 1000）
	ledger(uA.ID, "2026-12-01", 100000, 100000, 0)
	ledger(uA.ID, "2026-12-02", 101000, 101000, 0)
	ledger(uA.ID, "2026-12-03", 100500, 100500, 0)
	trade(uA.ID, "sh600036", "buy", 200, 50, 10000, 5, 0, 0, 0, 0, "2026-12-01T10:00:00+08:00", "swing_v2")
	trade(uA.ID, "sh600036", "sell", 100, 55, 5500, 5, 2.75, 0.03, 10000, 500, "2026-12-02T10:00:00+08:00", "swing_v2")
	trade(uA.ID, "sz000001", "sell", 100, 9.8, 980, 5, 0.49, 0.01, 10000, -200, "2026-12-03T10:00:00+08:00", "pulse_v1")
	trade(uA.ID, "sz000002", "sell", 100, 10, 1000, 5, 0.5, 0.01, 0, 0, "2026-12-03T11:00:00+08:00", "")
	// 乙：12-01 5 万 → 12-02 4.95 万 → 12-03 4.95 万
	ledger(uB.ID, "2026-12-01", 50000, 50000, 0)
	ledger(uB.ID, "2026-12-02", 49500, 49500, 0)
	ledger(uB.ID, "2026-12-03", 49500, 49500, 0)
	trade(uB.ID, "sz000858", "buy", 100, 100, 10000, 5, 0, 0, 10000, 0, "2026-12-02T10:00:00+08:00", "swing_v2")
	// 管理员数据：不得进入全站报表
	ledger(admin.ID, "2026-12-02", 999999, 999999, 0)
	if _, err := raw.Exec(`INSERT INTO cash_ledger(user_id,type,amount,balance_after,ref_type,reason,created_at) VALUES(?,?,?,?, 'fund',?,?)`,
		uA.ID, "deposit", 1000, 100500, "测试注资", "2026-12-03T09:00:00+08:00"); err != nil {
		t.Fatal(err)
	}
	return db, uA.ID, uB.ID, admin.ID
}

func TestAdminReportUsersAndUserReportMatchPlayer(t *testing.T) {
	db, uidA, _, adminID := seedAdminReportFixture(t)
	a := &app{db: db, uid: adminID}

	rec := httptest.NewRecorder()
	a.handleAdminV46(rec, httptest.NewRequest(http.MethodGet, "/api/admin/v46/reports/users", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("users status=%d body=%s", rec.Code, rec.Body.String())
	}
	var users struct {
		OK    bool             `json:"ok"`
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &users); err != nil {
		t.Fatal(err)
	}
	if !users.OK || len(users.Items) != 2 {
		t.Fatalf("members must be 2 (admin excluded): %+v", users)
	}
	for _, it := range users.Items {
		if int64(toFloat(it["id"])) == adminID {
			t.Fatalf("admin leaked into report users: %+v", it)
		}
	}

	// 管理端单用户报表必须与玩家端 /api/report 同口径
	rec = httptest.NewRecorder()
	a.handleAdminV46(rec, httptest.NewRequest(http.MethodGet, "/api/admin/v46/reports/user?uid="+itoa(uidA)+"&start=2026-12-01&end=2026-12-03", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("user report status=%d body=%s", rec.Code, rec.Body.String())
	}
	var adm adminUserReportResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &adm); err != nil {
		t.Fatal(err)
	}
	if !adm.OK || !adm.HasData || adm.User == nil || adm.User.Username != "rep_a" {
		t.Fatalf("admin user report header wrong: %+v", adm)
	}
	player := &app{db: db, uid: uidA}
	recP := httptest.NewRecorder()
	player.handleReport(recP, httptest.NewRequest(http.MethodGet, "/api/report?start=2026-12-01&end=2026-12-03", nil))
	var pl reportResponse
	if err := json.Unmarshal(recP.Body.Bytes(), &pl); err != nil {
		t.Fatal(err)
	}
	if math.Abs(adm.Summary.PnL-pl.Summary.PnL) > 1e-6 || math.Abs(adm.Summary.ReturnPct-pl.Summary.ReturnPct) > 1e-6 ||
		len(adm.Daily) != len(pl.Daily) || math.Abs(adm.Summary.RealizedPnL-300) > 1e-6 ||
		math.Abs(adm.Summary.MaxDrawdownPct-pl.Summary.MaxDrawdownPct) > 1e-6 {
		t.Fatalf("admin report diverges from player report: adm=%+v pl=%+v", adm.Summary, pl.Summary)
	}
	if len(adm.Stocks) != len(pl.Stocks) || len(adm.Strategies) != len(pl.Strategies) || len(adm.Flows) != len(pl.Flows) {
		t.Fatalf("admin report detail lists mismatch: %+v", adm)
	}

	// 不存在 / 管理员账号必须拒绝
	for _, uid := range []string{"", "0", "999999", itoa(adminID)} {
		rec = httptest.NewRecorder()
		a.handleAdminV46(rec, httptest.NewRequest(http.MethodGet, "/api/admin/v46/reports/user?uid="+uid, nil))
		var bad map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &bad)
		if bad["error"] == nil {
			t.Fatalf("uid=%q must be rejected: %s", uid, rec.Body.String())
		}
	}
}

func TestAdminReportOverviewAggregatesAllMembers(t *testing.T) {
	db, _, _, adminID := seedAdminReportFixture(t)
	a := &app{db: db, uid: adminID}
	rec := httptest.NewRecorder()
	a.handleAdminV46(rec, httptest.NewRequest(http.MethodGet, "/api/admin/v46/reports/overview?start=2026-12-01&end=2026-12-03", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got adminReportOverviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.OK || !got.HasData || len(got.Daily) != 3 || len(got.Users) != 2 || len(got.Monthly) != 1 {
		t.Fatalf("overview shape wrong: ok=%v has=%v daily=%d users=%d monthly=%d", got.OK, got.HasData, len(got.Daily), len(got.Users), len(got.Monthly))
	}
	if got.Summary.Members != 2 || got.Summary.ActiveUsers != 2 || got.Summary.TradingUsers != 2 {
		t.Fatalf("member counters wrong: %+v", got.Summary)
	}
	// 管理员 999999 不得进入全站资产或榜单
	if math.Abs(got.Daily[0].TotalAssets-150000) > 1e-6 || math.Abs(got.Daily[1].TotalAssets-150500) > 1e-6 || math.Abs(got.Daily[2].TotalAssets-150000) > 1e-6 {
		t.Fatalf("combined assets wrong: %+v", got.Daily)
	}
	if math.Abs(got.Daily[0].DayPnL) > 1e-6 || math.Abs(got.Daily[1].DayPnL-500) > 1e-6 || math.Abs(got.Daily[2].DayPnL-(-1500)) > 1e-6 {
		t.Fatalf("combined pnl wrong: %+v", got.Daily)
	}
	ret2 := 500.0 / 150000.0 * 100
	ret3 := -1500.0 / (150500.0 + 500.0) * 100
	if math.Abs(got.Daily[1].DayRetPct-ret2) > 1e-6 || math.Abs(got.Daily[2].DayRetPct-ret3) > 1e-6 {
		t.Fatalf("combined daily return wrong: d2=%v d3=%v", got.Daily[1].DayRetPct, got.Daily[2].DayRetPct)
	}
	wantCum := ((1+ret2/100)*(1+ret3/100) - 1) * 100
	if math.Abs(got.Summary.PnL-(-1000)) > 1e-6 || math.Abs(got.Summary.ReturnPct-wantCum) > 1e-6 || math.Abs(got.Summary.NetFlow-1000) > 1e-6 {
		t.Fatalf("combined summary wrong: %+v want cum=%v", got.Summary, wantCum)
	}
	if math.Abs(got.Summary.RealizedPnL-300) > 1e-6 || got.Summary.TradeCount != 5 || got.Summary.BuyCount != 2 || got.Summary.SellCount != 3 {
		t.Fatalf("combined trades wrong: %+v", got.Summary)
	}
	if got.Summary.ProfitUsers != 0 || got.Summary.LossUsers != 2 {
		t.Fatalf("profit/loss user counters wrong: %+v", got.Summary)
	}
	// 用户榜单：按区间盈亏降序，平手按 uid 升序；不得含管理员
	wantA := (1.01*(1-1500.0/101500.0) - 1) * 100
	for idx, u := range got.Users {
		if u.UID == adminID {
			t.Fatalf("admin leaked into users ranking: %+v", u)
		}
		if math.Abs(u.PnL-(-500)) > 1e-6 {
			t.Fatalf("user row wrong: %+v", u)
		}
		want := wantA
		if idx == 1 {
			want = -1
		}
		if math.Abs(u.ReturnPct-want) > 1e-6 {
			t.Fatalf("user row %d return_pct=%v want %v", idx, u.ReturnPct, want)
		}
	}
	if got.Users[0].UID > got.Users[1].UID {
		t.Fatalf("tie order must be uid asc: %+v", got.Users)
	}
	if math.Abs(got.Monthly[0].PnL-(-1000)) > 1e-6 || math.Abs(got.Monthly[0].ReturnPct-wantCum) > 1e-6 {
		t.Fatalf("combined monthly wrong: %+v", got.Monthly[0])
	}
}

func TestAdminReportTradesFiltersSummaryAndExport(t *testing.T) {
	db, uidA, uidB, adminID := seedAdminReportFixture(t)
	a := &app{db: db, uid: adminID}
	get := func(q string) map[string]any {
		rec := httptest.NewRecorder()
		a.handleAdminV46(rec, httptest.NewRequest(http.MethodGet, "/api/admin/v46/reports/trades"+q, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("trades status=%d body=%s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := get("?preset=all")
	if out["ok"] != true || int(toFloat(out["total"])) != 5 {
		t.Fatalf("all trades wrong: %+v", out)
	}
	sum := out["summary"].(map[string]any)
	if math.Abs(toFloat(sum["trade_count"])-5) > 1e-6 || math.Abs(toFloat(sum["buy_count"])-2) > 1e-6 || math.Abs(toFloat(sum["sell_count"])-3) > 1e-6 {
		t.Fatalf("trade summary counts wrong: %+v", sum)
	}
	if math.Abs(toFloat(sum["realized_pnl"])-300) > 1e-6 || math.Abs(toFloat(sum["buy_amount"])-20000) > 1e-6 || math.Abs(toFloat(sum["sell_amount"])-7480) > 1e-6 {
		t.Fatalf("trade summary amounts wrong: %+v", sum)
	}
	items := out["items"].([]any)
	if len(items) != 5 {
		t.Fatalf("items len=%d", len(items))
	}
	first := items[0].(map[string]any)
	for _, k := range []string{"id", "user_id", "username", "code", "side", "shares", "price", "amount", "commission", "stamp_tax", "transfer_fee", "realized_pnl", "strategy_id", "actor", "source", "reason", "time"} {
		if _, ok := first[k]; !ok {
			t.Fatalf("trade item missing %q: %+v", k, first)
		}
	}
	// 按用户
	out = get("?preset=all&uid=" + itoa(uidB))
	if int(toFloat(out["total"])) != 1 {
		t.Fatalf("uid filter wrong: %+v", out)
	}
	// 按方向
	out = get("?preset=all&side=sell")
	if int(toFloat(out["total"])) != 3 {
		t.Fatalf("side filter wrong: %+v", out)
	}
	// 按关键字（代码）
	out = get("?preset=all&q=600036")
	if int(toFloat(out["total"])) != 2 {
		t.Fatalf("keyword filter wrong: %+v", out)
	}
	// 按关键字（用户昵称）
	out = get("?preset=all&q=" + "%E4%B9%99%E7%94%A8%E6%88%B7")
	if int(toFloat(out["total"])) != 1 {
		t.Fatalf("nickname filter wrong: %+v", out)
	}
	// 分页
	out = get("?preset=all&page=2&page_size=2")
	if int(toFloat(out["total"])) != 5 || len(out["items"].([]any)) != 2 || int(toFloat(out["page"])) != 2 || int(toFloat(out["size"])) != 2 {
		t.Fatalf("pagination wrong: %+v", out)
	}
	// 导出（all=1）返回全部
	out = get("?preset=all&all=1&uid=" + itoa(uidA))
	if len(out["items"].([]any)) != 4 {
		t.Fatalf("export all wrong: len=%d", len(out["items"].([]any)))
	}
	// 日期区间外
	out = get("?start=2026-11-01&end=2026-11-10")
	if int(toFloat(out["total"])) != 0 {
		t.Fatalf("out-of-range trades must be 0: %+v", out)
	}
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }
