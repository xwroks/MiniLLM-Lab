package store

import (
	"aiguling/pkg/model"
	"path/filepath"
	"sort"
	"strconv"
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
	for _, name := range userSpecialDeleteTables {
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

func TestSoftDeletePurgesAllData(t *testing.T) {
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
	nowStr := "2026-12-04T10:00:00+08:00"
	if _, err := db.DB().Exec(`INSERT INTO orders(user_id,actor,code,name,side,action,order_type,shares,limit_price,status,reason,created_at,updated_at)
		VALUES(?,'human',?,?,?,'open','limit',?,?,'submitted','',?,?)`, u.ID, "sh600000", "浦发银行", "buy", 100, 10, nowStr, nowStr); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank)
		VALUES(?,'2026-12-04',100000,0,0,0,0,'[]',100000,1)`, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank)
		VALUES(?,'2026-12-04',90000,0,0,0,0,'[]',90000,2)`, other.ID); err != nil {
		t.Fatal(err)
	}
	pf, err := db.DB().Exec(`INSERT INTO shadow_portfolios(user_id,initial_cash,cash,created_at,updated_at) VALUES(?,100000,100000,?,?)`, u.ID, nowStr, nowStr)
	if err != nil {
		t.Fatal(err)
	}
	pfID, _ := pf.LastInsertId()
	if _, err := db.DB().Exec(`INSERT INTO shadow_days(portfolio_id,date,cash,market_value,total_assets,trades_json,created_at,updated_at)
		VALUES(?,'2026-12-04',100000,0,100000,'[]',?,?)`, pfID, nowStr, nowStr); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`UPDATE shadow_portfolios SET positions_json=? WHERE id=?`,
		`[{"code":"sh600000","shares":100}]`, pfID); err != nil {
		t.Fatal(err)
	}
	rec, err := db.DB().Exec(`INSERT INTO decisions(kind,dedupe_key,user_id,date,ts,code,action,outcomes_json,created_at)
		VALUES('record',?,?,?,?,?,?,'[]',?)`, "del-test-1", u.ID, "2026-12-04", nowStr, "sh600000", "buy", nowStr)
	if err != nil {
		t.Fatal(err)
	}
	recID, _ := rec.LastInsertId()
	if _, err := db.DB().Exec(`INSERT INTO app_state(namespace,owner_id,bucket_date,ref_key,item_key,data_json,created_at,updated_at) VALUES('llm_budget',0,?,?,'',?,?,?)`, "2026-12-04", "user:"+itoa(u.ID), `{"spent_usd":0.5,"reservations":[]}`, nowStr, nowStr); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO events(namespace,kind,user_id,title,status,detail,created_at) VALUES('system','user_deletion',?,?,'soft','',?)`, u.ID, "qa_delete", nowStr); err != nil {
		t.Fatal(err)
	}
	if err := db.User(u.ID).AppendAudit(&model.AuditLog{User: "qa_delete", Action: "login", Detail: "登录成功", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := db.User(admin.ID).AppendAudit(&model.AuditLog{User: "qa_admin", ActorID: admin.ID, TargetUserID: u.ID, Action: "会员管理", Detail: "管理 qa_delete", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := db.User(admin.ID).AppendAudit(&model.AuditLog{User: "qa_admin", ActorID: admin.ID, Action: "系统", Detail: "无关审计", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	result, err := db.SoftDeleteUser(u.ID, admin.ID, "qa_admin", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "purged" || result.Mode != "purge" {
		t.Fatalf("result=%+v", result)
	}
	if _, err := db.GetUserByID(u.ID); err == nil {
		t.Fatal("注销后用户仍存在")
	}
	if got := db.ListMembersAll(); len(got) != 1 || got[0].ID != other.ID {
		t.Fatalf("注销后仍残留会员: %+v", got)
	}
	checks := map[string]string{
		"users":             `SELECT COUNT(1) FROM users WHERE id=?`,
		"accounts":          `SELECT COUNT(1) FROM accounts WHERE user_id=?`,
		"orders":            `SELECT COUNT(1) FROM orders WHERE user_id=?`,
		"ledger":            `SELECT COUNT(1) FROM ledger WHERE user_id=?`,
		"shadow_portfolios": `SELECT COUNT(1) FROM shadow_portfolios WHERE user_id=?`,
		"decisions":         `SELECT COUNT(1) FROM decisions WHERE user_id=?`,
		"user_deletions":    `SELECT COUNT(1) FROM events WHERE namespace='system' AND kind='user_deletion' AND user_id=?`,
		"audit_user":        `SELECT COUNT(1) FROM audit_logs WHERE user_id=?`,
		"audit_target":      `SELECT COUNT(1) FROM audit_logs WHERE target_user_id=?`,
		"llm_budgets":       `SELECT COUNT(1) FROM app_state WHERE namespace='llm_budget' AND owner_id=0 AND ref_key='user:'||?`,
	}
	for name, q := range checks {
		var n int
		if err := db.DB().QueryRow(q, u.ID).Scan(&n); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if n != 0 {
			t.Fatalf("%s remains=%d", name, n)
		}
	}
	for name, q := range map[string]string{
		"shadow_days": `SELECT COUNT(1) FROM shadow_days WHERE portfolio_id=?`,
		"decisions":   `SELECT COUNT(1) FROM decisions WHERE id=?`,
	} {
		id := pfID
		if name == "decisions" {
			id = recID
		}
		var n int
		if err := db.DB().QueryRow(q, id).Scan(&n); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if n != 0 {
			t.Fatalf("%s remains=%d", name, n)
		}
	}
	var rank, neutralAudits int
	if err := db.DB().QueryRow(`SELECT rank FROM ledger WHERE date='2026-12-04' AND user_id=?`, other.ID).Scan(&rank); err != nil {
		t.Fatal(err)
	}
	if rank != 1 {
		t.Fatalf("other rank=%d, want renumbered 1", rank)
	}
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM audit_logs`).Scan(&neutralAudits); err != nil {
		t.Fatal(err)
	}
	if neutralAudits != 1 {
		t.Fatalf("unrelated audit logs=%d, want 1", neutralAudits)
	}
	if rep := db.VerifyAuditChain(); !rep.OK {
		t.Fatalf("audit chain broken: %+v", rep)
	}
	if _, err := db.SoftDeleteUser(u.ID, admin.ID, "qa_admin", ""); err == nil {
		t.Fatal("重复注销应返回用户不存在")
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

func containsUser(users []model.User, id int64) bool {
	for _, u := range users {
		if u.ID == id {
			return true
		}
	}
	return false
}
