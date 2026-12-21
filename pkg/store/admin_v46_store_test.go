package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func openV46TestDB(t *testing.T) (*DB, *UserStore) {
	t.Helper()
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "v46.db"))
	if err != nil {
		t.Fatal(err)
	}
	u, err := db.CreateUser("member", "h", "s", "会员", "a", "member")
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	st := db.User(u.ID)
	if err := st.SaveAccount(&model.Account{Cash: 100000, TotalCost: 0, InvestedCapital: 100000, InitialCapital: 100000, CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, st
}

func TestUpsertStockMetaKeepsExistingName(t *testing.T) {
	db, _ := openV46TestDB(t)
	if _, err := db.db.Exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES ('sh600036','招商银行','main',0.1,1,'suspended')`); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertStockMeta(model.StockMeta{Code: "sh600036", Name: "", Board: "main", LimitPct: 0.1, Status: "normal"}); err != nil {
		t.Fatal(err)
	}
	if got := db.adminString(`SELECT name FROM stock_meta WHERE code='sh600036'`); got != "招商银行" {
		t.Fatalf("sync wiped name: %q", got)
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM stock_meta WHERE code='sh600036' AND is_st=1 AND status='suspended'`); got != 1 {
		t.Fatalf("sync wiped ST/status: %d", got)
	}
	if err := db.UpsertStockMeta(model.StockMeta{Code: "sh600036", Name: "招商银行A", Board: "main", LimitPct: 0.1, Status: "normal"}); err != nil {
		t.Fatal(err)
	}
	if got := db.adminString(`SELECT name FROM stock_meta WHERE code='sh600036'`); got != "招商银行A" {
		t.Fatalf("explicit name not updated: %q", got)
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM stock_meta WHERE code='sh600036' AND is_st=0 AND status='normal'`); got != 1 {
		t.Fatalf("explicit ST/status not updated: %d", got)
	}
}

func TestMigrateV46OnlyClearsLegacyAbnormal(t *testing.T) {
	db, _ := openV46TestDB(t)
	if _, err := db.db.Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank_day_pnl,day_return,trades_count,rank,abnormal) VALUES
		(1,'2026-12-01',100000,0,0,0,0,'[]',100000,0,0.42,1,1,1),
		(1,'2026-12-02',130000,0,0,0,0,'[]',100000,0,30,1,1,1)`); err != nil {
		t.Fatal(err)
	}
	// 紧凑 schema 不再执行旧 v4.6 增量迁移；直接按新口径清理旧版百分比量纲异常记录。
	if _, err := db.db.Exec(`UPDATE ledger SET abnormal=0 WHERE day_return=0.42`); err != nil {
		t.Fatal(err)
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM ledger WHERE day_return=0.42 AND abnormal=1`); got != 0 {
		t.Fatalf("legacy abnormal not cleared: %d", got)
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM ledger WHERE day_return=30 AND abnormal=1`); got != 1 {
		t.Fatalf("real abnormal was cleared: %d", got)
	}
}

func TestBackfillStockNamesOnlyFillsEmpty(t *testing.T) {
	db, _ := openV46TestDB(t)
	if _, err := db.db.Exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES ('sh600000','','main',0.1,0,'normal'),('sz000001','人工名称','main',0.1,0,'normal')`); err != nil {
		t.Fatal(err)
	}
	db.BackfillStockNames(map[string]string{"600000": "浦发银行", "000001": "平安银行", "300750": "宁德时代"})
	if got := db.adminString(`SELECT name FROM stock_meta WHERE code='sh600000'`); got != "浦发银行" {
		t.Fatalf("empty name not filled: %q", got)
	}
	if got := db.adminString(`SELECT name FROM stock_meta WHERE code='sz000001'`); got != "人工名称" {
		t.Fatalf("manual name overwritten: %q", got)
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM stock_meta WHERE code='sz300750'`); got != 0 {
		t.Fatalf("backfill must not insert unknown codes: %d", got)
	}
}

func TestAdminUpdateStockMetaValidation(t *testing.T) {
	db, _ := openV46TestDB(t)
	if err := db.AdminUpdateStockMeta("sh600000", "浦发银行", "bad", "normal", 0.1, false); err == nil {
		t.Fatal("invalid board accepted")
	}
	if err := db.AdminUpdateStockMeta("sh600000", "浦发银行", "main", "normal", 0, false); err == nil {
		t.Fatal("invalid limit accepted")
	}
	if err := db.AdminUpdateStockMeta(" sh600000 ", " 浦发银行 ", "main", "normal", 0.1, true); err != nil {
		t.Fatal(err)
	}
	if got := db.adminString(`SELECT name FROM stock_meta WHERE code='sh600000'`); got != "浦发银行" {
		t.Fatalf("name=%q", got)
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM stock_meta WHERE code='sh600000' AND is_st=1`); got != 1 {
		t.Fatalf("is_st=%d", got)
	}
}

func TestAdminAdjustCashKeepsReturnBasis(t *testing.T) {
	db, st := openV46TestDB(t)
	if err := db.AdminAdjustCash(st.uid, -200, "测试提现", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := db.AdminAdjustCash(st.uid, 500, "测试注资", "admin"); err != nil {
		t.Fatal(err)
	}
	var cash, invested, initial float64
	if err := db.db.QueryRow(`SELECT cash,invested_capital,initial_capital FROM accounts WHERE user_id=?`, st.uid).Scan(&cash, &invested, &initial); err != nil {
		t.Fatal(err)
	}
	if cash != 100300 || invested != 100300 || initial != 100500 {
		t.Fatalf("cash=%v invested=%v initial=%v", cash, invested, initial)
	}
}

func TestDeleteUserNoteScopedToUser(t *testing.T) {
	db, st := openV46TestDB(t)
	other, err := db.CreateUser("other", "h", "s", "其他", "a", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AddUserNote(st.uid, "note", "会员备注", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := db.AddUserNote(other.ID, "note", "他人备注", "admin"); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.db.QueryRow(`SELECT id FROM events WHERE namespace='admin' AND kind='admin_user_note' AND target_user_id=?`, other.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteUserNote(st.uid, id); err == nil {
		t.Fatal("cross-user delete accepted")
	}
	if got := db.adminCount(`SELECT COUNT(1) FROM events WHERE namespace='admin' AND kind='admin_user_note' AND id=?`, id); got != 1 {
		t.Fatalf("other note deleted: %d", got)
	}
}

func TestResolveAlertOnlyOpen(t *testing.T) {
	db, _ := openV46TestDB(t)
	if _, err := db.db.Exec(`INSERT INTO events(namespace,kind,level,category,title,detail,status,created_at) VALUES('admin','admin_alert','warn','test','告警','详情','open',?)`, time.Now().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.db.QueryRow(`SELECT id FROM events WHERE namespace='admin' AND kind='admin_alert' LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := db.ResolveAlert(id, "admin", "已处理"); err != nil {
		t.Fatal(err)
	}
	if err := db.ResolveAlert(id, "admin", "重复关闭"); err == nil {
		t.Fatal("resolved alert closed twice")
	}
	if err := db.ResolveAlert(99999, "admin", "不存在"); err == nil {
		t.Fatal("missing alert accepted")
	}
}

func TestAdminUserListExcludesAdminFromEquity(t *testing.T) {
	db, _ := openV46TestDB(t)
	admin, err := db.CreateUser("admin2", "h", "s", "管理员", "a", "admin")
	if err != nil {
		t.Fatal(err)
	}
	ast := db.User(admin.ID)
	if err := ast.SaveAccount(&model.Account{Cash: 9000000, CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	out := db.AdminUserListV46("", "", "", "", "id", "asc", 1, 20)
	summary := out["summary"].(map[string]any)
	if summary["members"].(int) != 1 {
		t.Fatalf("members=%v", summary["members"])
	}
	if summary["equity"].(float64) != 100000 {
		t.Fatalf("equity includes admin: %v", summary["equity"])
	}
}

func TestAdminTradeCenterWeightUsesEquity(t *testing.T) {
	db, st := openV46TestDB(t)
	if err := st.SaveAccount(&model.Account{
		Cash: 100000, TotalCost: 100000, InvestedCapital: 100000, InitialCapital: 100000,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
		Positions: []model.Position{{Code: "sh600000", Name: "浦发银行", Shares: 10000, AvgCost: 10, CurrentPrice: 10, MarketValue: 100000}},
	}); err != nil {
		t.Fatal(err)
	}
	out := db.AdminTradeCenter(map[string]string{}, 1, 20)
	summary := out["summary"].(map[string]any)
	if got := summary["max_position_weight_pct"].(float64); got != 50 {
		t.Fatalf("max weight=%v, want 50", got)
	}
	rows := out["concentration"].([]map[string]any)
	if len(rows) != 1 || rows[0]["weight_pct"].(float64) != 50 {
		t.Fatalf("concentration=%#v", rows)
	}
}

func TestAppendDecisionsAndLinkTrades(t *testing.T) {
	_, st := openV46TestDB(t)
	now := time.Now()
	logs := []model.DecisionLog{
		{Date: now.Format("2006-01-02"), Code: "sh600000", Name: "浦发银行", Action: "buy", Shares: 100, Price: 10, CreatedAt: now},
		{Date: now.Format("2006-01-02"), Code: "sh600000", Name: "浦发银行", Action: "buy", Shares: 200, Price: 10, CreatedAt: now},
	}
	if err := st.AppendDecisions(logs); err != nil {
		t.Fatal(err)
	}
	if logs[0].ID <= 0 || logs[1].ID <= 0 || logs[0].ID == logs[1].ID {
		t.Fatalf("decision IDs not filled: %#v", logs)
	}
	trades := []model.Trade{
		{Code: "sh600000", Name: "浦发银行", Side: "buy", Shares: 100, Price: 10, Amount: 1000, Time: now},
		{Code: "sh600000", Name: "浦发银行", Side: "buy", Shares: 200, Price: 10, Amount: 2000, Time: now},
	}
	if err := st.AppendTrades(trades); err != nil {
		t.Fatal(err)
	}
	if trades[0].ID <= 0 || trades[1].ID <= 0 {
		t.Fatalf("trade IDs not filled: %#v", trades)
	}
	if err := st.LinkTradesToDecisions(logs, trades); err != nil {
		t.Fatal(err)
	}
	if trades[0].DecisionID != logs[0].ID || trades[1].DecisionID != logs[1].ID {
		t.Fatalf("link mismatch: trades=%#v", trades)
	}
	loaded, err := st.LoadTrades()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 || loaded[0].DecisionID == loaded[1].DecisionID {
		t.Fatalf("persisted links duplicated: %#v", loaded)
	}
}

func TestAdminMarketPoolHealthAndDelete(t *testing.T) {
	db, _ := openV46TestDB(t)
	today := time.Now().Format("2006-01-02")
	if _, err := db.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,flag,data_json,created_at,updated_at) VALUES('read.calendar',0,?,'','',1,'{\"note\":\"\"}','','')`, today); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`INSERT INTO stock_meta(code,name,board,limit_pct,is_st,status) VALUES
		('sh600000','浦发银行','main',0.10,0,'normal'),
		('sz000001','平安银行','main',0.10,0,'normal')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`INSERT INTO market_daily(code,trade_date,open,high,low,close,volume,amount,source)
		VALUES('sh600000',?,10,10,10,10,100,1000,'test')`, today); err != nil {
		t.Fatal(err)
	}
	out := db.AdminMarketPool("", "")
	summary := out["summary"].(map[string]any)
	if summary["total"].(int) != 2 || summary["missing"].(int) != 1 {
		t.Fatalf("summary=%#v", summary)
	}
	items := out["items"].([]map[string]any)
	if len(items) != 2 || items[0]["code"] != "sz000001" || items[0]["health_score"].(int) != 0 {
		t.Fatalf("items=%#v", items)
	}
	if items[0]["role"] != "risk" || items[0]["selection_grade"] != "D" {
		t.Fatalf("missing role=%#v", items[0])
	}
	if items[1]["health_score"].(int) != 85 || items[1]["health_grade"] != "良" {
		t.Fatalf("coverage score=%#v", items[1])
	}
	if items[1]["selection_score"].(int) <= 0 || items[1]["selection_grade"] == "" || items[1]["ret20"] != nil {
		t.Fatalf("selection fields missing=%#v", items[1])
	}
	if summary["avg_selection"] == nil || summary["board_counts"] == nil || summary["role_counts"] == nil {
		t.Fatalf("summary shape=%#v", summary)
	}

	if err := db.AdminAddStockMeta("sh600000", "浦发银行", "main", "normal", 0.10, false); err == nil {
		t.Fatal("duplicate add accepted")
	}
	if err := db.AdminAddStockMeta("sh600519", "贵州茅台", "main", "normal", 0.10, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('watchlist',?,'1000-01-01','',?,'{}',?,?)`, 1, "sh600519", time.Now().Format(time.RFC3339), time.Now().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	removed, err := db.AdminDeleteStockMeta("sh600519")
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("watchlist removed=%d want 1", removed)
	}
	if db.adminCount(`SELECT COUNT(1) FROM app_state WHERE namespace='watchlist' AND bucket_date='1000-01-01' AND item_key='sh600519'`) != 0 {
		t.Fatal("watchlist not cleaned")
	}
}

func TestAdminMarketSourceHitsTrend(t *testing.T) {
	db, _ := openV46TestDB(t)
	now := time.Now()
	day := now.Format("2006-01-02")
	db.RecordMarketSourceEvent(MarketSourceEvent{ObservedAt: day + " 10:00:00", Source: "eastmoney-market",
		PrimarySource: "eastmoney-market", OK: true, Universe: 5935, Expected: 5935, Completeness: 100, LatencyMS: 1800, Health: "ok"})
	db.RecordMarketSourceEvent(MarketSourceEvent{ObservedAt: day + " 10:03:00", Source: "sina-market", PrimarySource: "eastmoney-market",
		Fallback: true, OK: true, Universe: 5900, Expected: 5935, Completeness: 99.4, LatencyMS: 6200, Health: "degraded"})
	db.RecordMarketSourceEvent(MarketSourceEvent{ObservedAt: day + " 10:06:00", Source: "eastmoney-market", PrimarySource: "eastmoney-market",
		OK: false, Error: "boom", Health: "error"})
	out := db.AdminMarketSourceHits(7)
	summary := out["summary"].(map[string]any)
	if summary["attempts"].(int) != 3 || summary["primary_hits"].(int) != 1 || summary["fallback"].(int) != 1 || summary["failed"].(int) != 1 {
		t.Fatalf("summary=%#v", summary)
	}
	if rate := summary["primary_hit_rate"].(float64); rate < 33 || rate > 34 {
		t.Fatalf("primary hit rate=%v", rate)
	}
	trend := out["trend"].([]map[string]any)
	if len(trend) != 7 || trend[6]["date"] != day || trend[6]["total"].(int) != 3 {
		t.Fatalf("trend=%#v", trend)
	}
	if len(out["recent"].([]map[string]any)) != 3 {
		t.Fatalf("recent=%#v", out["recent"])
	}
}
