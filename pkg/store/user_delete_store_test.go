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
	if _, err := db.DB().Exec(`INSERT INTO pending_orders(user_id,code,name,side,shares,limit_price,reason,status,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, u.ID, "600000", "浦发银行", "buy", 100, 10, "", "pending", nowStr); err != nil {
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
	pf, err := db.DB().Exec(`INSERT INTO shadow_portfolios(user_id,initial_cash,cash,created_at,updated_at) VALUES(?,100000,100000,?,?)`, u.ID, nowStr, nowStr)
	if err != nil {
		t.Fatal(err)
	}
	pfID, _ := pf.LastInsertId()
	for _, q := range []string{
		`INSERT INTO shadow_positions(portfolio_id,code,updated_at) VALUES(` + itoa(pfID) + `,'600000','` + nowStr + `')`,
		`INSERT INTO shadow_trades(portfolio_id,code,side,shares,price,amount,created_at) VALUES(` + itoa(pfID) + `,'600000','buy',100,10,1000,'` + nowStr + `')`,
		`INSERT INTO shadow_equity(portfolio_id,date,cash,market_value,total_assets,created_at) VALUES(` + itoa(pfID) + `,'2026-12-04',100000,0,100000,'` + nowStr + `')`,
		`INSERT INTO shadow_runs(portfolio_id,date,created_at) VALUES(` + itoa(pfID) + `,'2026-12-04','` + nowStr + `')`,
	} {
		if _, err := db.DB().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	rec, err := db.DB().Exec(`INSERT INTO decision_records(dedupe_key,user_id,trade_date,ts,code,action,created_at)
		VALUES(?,?,?,?,?,?,?)`, "del-test-1", u.ID, "2026-12-04", nowStr, "600000", "buy", nowStr)
	if err != nil {
		t.Fatal(err)
	}
	recID, _ := rec.LastInsertId()
	if _, err := db.DB().Exec(`INSERT INTO decision_outcomes(record_id,horizon,evaluated_at) VALUES(?,5,?)`, recID, nowStr); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO llm_daily_spend(scope,day,spent_usd,updated_at) VALUES(?,?,?,?)`, "user:"+itoa(u.ID), "2026-12-04", 0.5, nowStr); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO user_deletions(user_id,username,mode,deleted_at) VALUES(?,?,'soft',?)`, u.ID, "qa_delete", nowStr); err != nil {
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
		"users":               `SELECT COUNT(1) FROM users WHERE id=?`,
		"accounts":            `SELECT COUNT(1) FROM accounts WHERE user_id=?`,
		"pending_orders":      `SELECT COUNT(1) FROM pending_orders WHERE user_id=?`,
		"daily_rankings":      `SELECT COUNT(1) FROM daily_rankings WHERE user_id=?`,
		"shadow_portfolios":   `SELECT COUNT(1) FROM shadow_portfolios WHERE user_id=?`,
		"decision_records":    `SELECT COUNT(1) FROM decision_records WHERE user_id=?`,
		"user_deletions":      `SELECT COUNT(1) FROM user_deletions WHERE user_id=?`,
		"audit_user":          `SELECT COUNT(1) FROM audit_logs WHERE user_id=?`,
		"audit_target":        `SELECT COUNT(1) FROM audit_logs WHERE target_user_id=?`,
		"llm_daily_spend":     `SELECT COUNT(1) FROM llm_daily_spend WHERE scope='user:'||?`,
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
		"shadow_positions":  `SELECT COUNT(1) FROM shadow_positions WHERE portfolio_id=?`,
		"shadow_trades":     `SELECT COUNT(1) FROM shadow_trades WHERE portfolio_id=?`,
		"shadow_equity":     `SELECT COUNT(1) FROM shadow_equity WHERE portfolio_id=?`,
		"shadow_runs":       `SELECT COUNT(1) FROM shadow_runs WHERE portfolio_id=?`,
		"decision_outcomes": `SELECT COUNT(1) FROM decision_outcomes WHERE record_id=?`,
	} {
		id := pfID
		if name == "decision_outcomes" {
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
	if err := db.DB().QueryRow(`SELECT rank FROM daily_rankings WHERE date='2026-12-04' AND user_id=?`, other.ID).Scan(&rank); err != nil {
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
