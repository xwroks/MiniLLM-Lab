package store

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestMergedSchemaHas23TablesAndNoLegacyTables(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "schema30.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var tables int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 23 {
		t.Fatalf("tables=%d want 23", tables)
	}
	for _, legacy := range []string{"daily_rankings", "admin_2fa", "daily_bars", "market_snapshots", "system_events", "admin_ops", "source_events", "user_states", "read_models", "daily_reviews", "llm_budgets", "schema_migrations"} {
		var n int
		if err := db.DB().QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name=?`, legacy).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("legacy table %s still exists", legacy)
		}
	}
	for _, col := range []string{"prev_equity", "net_flow", "day_return", "rank_day_pnl", "trades_count", "rank", "abnormal"} {
		ok, err := db.hasColumn("ledger", col)
		if err != nil || !ok {
			t.Fatalf("ledger missing column %s (ok=%v err=%v)", col, ok, err)
		}
	}
	for _, col := range []string{"totp_secret", "totp_enabled", "totp_updated_at", "totp_recovery_codes_json"} {
		ok, err := db.hasColumn("users", col)
		if err != nil || !ok {
			t.Fatalf("users missing column %s (ok=%v err=%v)", col, ok, err)
		}
	}
}

func TestAdmin2FAMergedIntoUsersRoundTrip(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "twofa.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	admin, err := db.CreateUser("qa_2fa_admin", "h", "s", "管理员", "a", "admin")
	if err != nil {
		t.Fatal(err)
	}
	secret := GenerateTOTPSecret()
	if err := db.SaveAdmin2FASecret(admin.ID, secret); err != nil {
		t.Fatal(err)
	}
	gotSecret, enabled := db.Admin2FAState(admin.ID)
	if gotSecret != secret || enabled {
		t.Fatalf("pending state secret=%q enabled=%v", gotSecret, enabled)
	}
	code, err := TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	codes, ok := db.EnableAdmin2FAWithRecovery(admin.ID, secret, code)
	if !ok || len(codes) != 8 {
		t.Fatalf("enable 2fa ok=%v codes=%d", ok, len(codes))
	}
	if !db.AdminTwoFAEnabled(admin.ID) || !db.VerifyAdminTOTP(admin.ID, code) {
		t.Fatal("2FA should be enabled and verifiable")
	}
	if got := db.AdminRecoveryRemaining(admin.ID); got != 8 {
		t.Fatalf("recovery remaining=%d want 8", got)
	}
	if !db.ConsumeAdminRecoveryCode(admin.ID, codes[0]) || db.ConsumeAdminRecoveryCode(admin.ID, codes[0]) {
		t.Fatal("recovery code should be one-time")
	}
	if got := db.AdminRecoveryRemaining(admin.ID); got != 7 {
		t.Fatalf("recovery remaining=%d want 7", got)
	}
	// 用户序列化不得包含 TOTP 秘密字段。
	raw, _ := json.Marshal(db.ListUsers())
	if strings.Contains(string(raw), secret) || strings.Contains(string(raw), "totp_secret") {
		t.Fatalf("user serialization leaked TOTP secret: %s", raw)
	}
	if err := db.DisableAdmin2FA(admin.ID); err != nil {
		t.Fatal(err)
	}
	if db.AdminTwoFAEnabled(admin.ID) {
		t.Fatal("2FA should be disabled")
	}
	if err := db.ResetAdmin2FA(admin.ID); err != nil {
		t.Fatal(err)
	}
	gotSecret, enabled = db.Admin2FAState(admin.ID)
	if gotSecret != "" || enabled || db.AdminRecoveryRemaining(admin.ID) != 0 {
		t.Fatalf("reset failed secret=%q enabled=%v", gotSecret, enabled)
	}
}

func TestRankingsMergedIntoLedgerPreservesLedgerFields(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "ranks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, _ := db.CreateUser("qa_rank_a", "h", "s", "甲", "a1", "member")
	b, _ := db.CreateUser("qa_rank_b", "h", "s", "乙", "a2", "member")
	date := "2026-12-20"
	for _, uid := range []int64{a.ID, b.ID} {
		if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json)
			VALUES(?,?,100000,100000,0,500,0.005,'[]')`, uid, date); err != nil {
			t.Fatal(err)
		}
	}
	rows := []model.RankRow{{
		Date: date, UserID: a.ID, Equity: 110000, PrevEquity: 100000, NetFlow: 5000,
		DayPnL: 4000, DayReturn: 4, Trades: 2, Rank: 1,
	}}
	if err := db.ReplaceRankings(date, rows); err != nil {
		t.Fatal(err)
	}
	var totalAssets, dayProfit, rankDayPnL, dayReturn float64
	var rank, tradesCount, abnormal int
	if err := db.DB().QueryRow(`SELECT total_assets,day_profit,rank_day_pnl,day_return,rank,trades_count,abnormal
		FROM ledger WHERE user_id=? AND date=?`, a.ID, date).Scan(&totalAssets, &dayProfit, &rankDayPnL, &dayReturn, &rank, &tradesCount, &abnormal); err != nil {
		t.Fatal(err)
	}
	if totalAssets != 110000 || dayProfit != 500 || rankDayPnL != 4000 || dayReturn != 4 || rank != 1 || tradesCount != 2 || abnormal != 0 {
		t.Fatalf("ledger row mismatch total=%v profit=%v rankPnl=%v ret=%v rank=%d trades=%d abnormal=%d",
			totalAssets, dayProfit, rankDayPnL, dayReturn, rank, tradesCount, abnormal)
	}
	got := db.LoadRankings(date, 10)
	if len(got) != 1 || got[0].UserID != a.ID || got[0].Equity != 110000 || got[0].DayPnL != 4000 || got[0].NetFlow != 5000 || got[0].Rank != 1 {
		t.Fatalf("loaded rankings=%+v", got)
	}
	if latest := db.LatestRankDate(); latest != date {
		t.Fatalf("latest rank date=%q want %q", latest, date)
	}
	// 该日重新结算为空榜时，旧榜单列清零，但账本快照仍保留。
	if err := db.ReplaceRankings(date, nil); err != nil {
		t.Fatal(err)
	}
	if got := db.LoadRankings(date, 10); len(got) != 0 {
		t.Fatalf("rankings after clear=%+v", got)
	}
	var ledgerCount int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM ledger WHERE date=?`, date).Scan(&ledgerCount); err != nil || ledgerCount != 2 {
		t.Fatalf("ledger rows after clear=%d err=%v", ledgerCount, err)
	}
}
