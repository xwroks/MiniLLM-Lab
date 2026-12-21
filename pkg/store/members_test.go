package store

import (
	"path/filepath"
	"testing"
)

func TestMembersAndRankingsExcludeAdmin(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "members.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	admin, err := db.CreateUser("qa_admin_x", "x", "s", "qa_admin_x", "a0", "admin")
	if err != nil {
		t.Fatal(err)
	}
	m1, err := db.CreateUser("qa_member_a", "x", "s", "qa_member_a", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateUser("qa_member_b", "x", "s", "qa_member_b", "a1", "user"); err != nil {
		t.Fatal(err)
	}

	if got := db.CountUsers(); got != 3 {
		t.Fatalf("CountUsers=%d, want 3", got)
	}
	if got := db.CountMembers(); got != 2 {
		t.Fatalf("CountMembers=%d, want 2", got)
	}
	if got := len(db.ListUsers()); got != 3 {
		t.Fatalf("ListUsers=%d, want 3", got)
	}
	members := db.ListMembers()
	if len(members) != 2 {
		t.Fatalf("ListMembers=%d, want 2", len(members))
	}
	for _, u := range members {
		if u.Role == "admin" || u.ID == admin.ID {
			t.Fatalf("admin leaked into members: %+v", u)
		}
	}

	// 历史遗留的 admin 榜单行即使存在，也不能通过榜单读取接口暴露。
	if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank)
		VALUES(?,'2026-12-04',200000,0,0,0,0,'[]',200000,1)`, admin.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank)
		VALUES(?,'2026-12-04',100000,0,0,0,0,'[]',100000,2)`, m1.ID); err != nil {
		t.Fatal(err)
	}
	rows := db.LoadRankings("2026-12-04", 10)
	if len(rows) != 1 || rows[0].UserID != m1.ID {
		t.Fatalf("rankings=%+v, want only member %d", rows, m1.ID)
	}
	if got := db.LoadUserRank("2026-12-04", admin.ID); got != nil {
		t.Fatalf("admin rank leaked: %+v", got)
	}

	// 只有 admin 行情的日期不能成为玩家可见的最新榜单日期。
	if _, err := db.DB().Exec(`INSERT INTO ledger(user_id,date,total_assets,cash,positions,day_profit,day_profit_pct,trades_json,prev_equity,rank)
		VALUES(?,'2026-12-05',300000,0,0,0,0,'[]',300000,1)`, admin.ID); err != nil {
		t.Fatal(err)
	}
	if got := db.LatestRankDate(); got != "2026-12-04" {
		t.Fatalf("LatestRankDate=%q, want 2026-12-04", got)
	}
}
