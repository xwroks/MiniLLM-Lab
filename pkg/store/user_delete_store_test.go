package store

import (
	"aiguling/pkg/model"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

// 确保 userDeleteTables / userPreservedTables 覆盖所有带 user_id 的业务表，
// 以后新增用户表时不会被彻底清除逻辑静默漏掉。
func TestUserDeleteTableCoverage(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "coverage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tables, err := db.DB().Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer tables.Close()
	known := map[string]bool{}
	for _, name := range userDeleteTables {
		known[name] = true
	}
	for _, name := range userPreservedTables {
		known[name] = true
	}
	var uncovered []string
	for tables.Next() {
		var table string
		if err := tables.Scan(&table); err != nil {
			t.Fatal(err)
		}
		rows, err := db.DB().Query(`PRAGMA table_info(` + table + `)`)
		if err != nil {
			t.Fatal(err)
		}
		var hasUserID bool
		for rows.Next() {
			var cid int
			var name, typ string
			var notNull, pk int
			var dflt any
			if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			if name == "user_id" {
				hasUserID = true
			}
		}
		rows.Close()
		if hasUserID && !known[table] {
			uncovered = append(uncovered, table)
		}
	}
	if err := tables.Err(); err != nil {
		t.Fatal(err)
	}
	sort.Strings(uncovered)
	if len(uncovered) > 0 {
		t.Fatalf("带 user_id 的表未登记删除策略: %v", uncovered)
	}
}

func TestSoftDeleteRestoreAndPurge(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "delete.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	admin, err := db.CreateUser("qa_admin", "x", "s", "qa_admin", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	u, err := db.CreateUser("qa_delete", "x", "s", "qa_delete", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.CreateUser("qa_other", "x", "s", "qa_other", "a2", "member")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`UPDATE accounts SET cash=100000 WHERE user_id=?`, u.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := db.DB().Exec(`INSERT INTO pending_orders(user_id,code,name,side,shares,limit_price,reason,status,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, u.ID, "600000", "浦发银行", "buy", 100, 10, "", "pending", now.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO daily_rankings(date,user_id,equity,prev_equity,net_flow,day_pnl,day_return,trades_count,rank,abnormal)
		VALUES('2026-12-04',?,100000,100000,0,0,0,0,1,0)`, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO daily_rankings(date,user_id,equity,prev_equity,net_flow,day_pnl,day_return,trades_count,rank,abnormal)
		VALUES('2026-12-04',?,90000,90000,0,0,0,0,2,0)`, other.ID); err != nil {
		t.Fatal(err)
	}

	result, err := db.SoftDeleteUser(u.ID, admin.ID, "qa_admin", "测试注销")
	if err != nil {
		t.Fatal(err)
	}
	if result.Counts["pending_orders_cancelled"] != 1 {
		t.Fatalf("pending cancelled=%v", result.Counts)
	}
	if got := db.ListMembers(); containsUser(got, u.ID) {
		t.Fatal("已注销用户仍出现在 ListMembers")
	}
	if got := db.ListDeletedMembers(); !containsUser(got, u.ID) {
		t.Fatal("已注销用户未出现在回收站列表")
	}
	var status string
	if err := db.DB().QueryRow(`SELECT status FROM users WHERE id=?`, u.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "deleted" {
		t.Fatalf("status=%s", status)
	}
	var pendingStatus string
	if err := db.DB().QueryRow(`SELECT status FROM pending_orders WHERE user_id=?`, u.ID).Scan(&pendingStatus); err != nil {
		t.Fatal(err)
	}
	if pendingStatus != "cancelled" {
		t.Fatalf("pending status=%s", pendingStatus)
	}
	var snapshot int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM ledger WHERE user_id=? AND date=?`, u.ID, now.Format("2006-01-02")).Scan(&snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot != 1 {
		t.Fatalf("final snapshot=%d", snapshot)
	}

	if _, err := db.RestoreUser(u.ID, admin.ID, "qa_admin"); err != nil {
		t.Fatal(err)
	}
	if got := db.ListMembers(); !containsUser(got, u.ID) {
		t.Fatal("恢复后用户未回到会员列表")
	}

	if _, err := db.SoftDeleteUser(u.ID, admin.ID, "qa_admin", "再次注销"); err != nil {
		t.Fatal(err)
	}
	res, err := db.PurgeUser(u.ID, admin.ID, "qa_admin", "测试彻底清除")
	if err != nil {
		t.Fatal(err)
	}
	if res.Mode != "purge" {
		t.Fatalf("mode=%s", res.Mode)
	}
	if _, err := db.GetUserByID(u.ID); err == nil {
		t.Fatal("彻底清除后用户仍存在")
	}
	var deleted int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM daily_rankings WHERE user_id=?`, u.ID).Scan(&deleted); err != nil {
		t.Fatal(err)
	}
	if deleted != 0 {
		t.Fatalf("daily_rankings remains=%d", deleted)
	}
	var rank int
	if err := db.DB().QueryRow(`SELECT rank FROM daily_rankings WHERE date='2026-12-04' AND user_id=?`, other.ID).Scan(&rank); err != nil {
		t.Fatal(err)
	}
	if rank != 1 {
		t.Fatalf("other rank=%d, want renumbered 1", rank)
	}
	var tombstoneUsername, mode string
	if err := db.DB().QueryRow(`SELECT username,mode FROM user_deletions WHERE user_id=?`, u.ID).Scan(&tombstoneUsername, &mode); err != nil {
		t.Fatal(err)
	}
	if tombstoneUsername != "" || mode != "purge" {
		t.Fatalf("tombstone username=%q mode=%q", tombstoneUsername, mode)
	}
	if got := len(db.ListMembersAll()); got != 1 {
		t.Fatalf("ListMembersAll=%d, want only other member", got)
	}
}

func containsUser(users []model.User, id int64) bool {
	for _, u := range users {
		if u.ID == id {
			return true
		}
	}
	return false
}
