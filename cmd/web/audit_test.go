package main

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/store"
)

func TestRecordAuditPlayerAndAdmin(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("alice", "h", "s", "Alice", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}

	player := &app{db: db, uid: u.ID, username: u.Username, store: db.User(u.ID)}
	player.recordAudit(u.Username, "trade", "buy 600000")
	logs := db.User(u.ID).LoadAudit(10)
	if len(logs) != 1 || logs[0].Action != "trade" {
		t.Fatalf("player audit not recorded: %+v", logs)
	}

	admin := &app{db: db, username: "admin"}
	admin.recordAudit("admin", "会员管理", "update 用户#1")
	all := db.LoadAllAudit(10)
	found := false
	for _, l := range all {
		if l.User == "admin" && l.Action == "会员管理" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("admin audit not recorded: %+v", all)
	}
}
