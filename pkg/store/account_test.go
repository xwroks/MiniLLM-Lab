package store

import (
	"path/filepath"
	"testing"
)

func TestUpdateUserPasswordAndBumpTokenVersion(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "account.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("alice", "old-hash", "old-salt", "alice", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateUserPasswordAndBumpTokenVersion(u.ID, "new-hash", "new-salt"); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetUserByID(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PasswordHash != "new-hash" || got.Salt != "new-salt" {
		t.Fatalf("password not updated: hash=%q salt=%q", got.PasswordHash, got.Salt)
	}
	var version int64
	if err := db.DB().QueryRow(`SELECT token_version FROM users WHERE id=?`, u.ID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 1 {
		t.Fatalf("token_version=%d, want 1", version)
	}
	if err := db.UpdateUserPasswordAndBumpTokenVersion(999999, "x", "y"); err == nil {
		t.Fatal("updating a missing user should fail")
	}
}

func TestUpdateUserAccount(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "account-profile.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	alice, err := db.CreateUser("alice", "h", "s", "Alice", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := db.CreateUser("bob", "h", "s", "Bob", "a2", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateUserAccount(alice.ID, "alice_new", "新昵称", "a6", "aggressive"); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetUserByID(alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "alice_new" || got.Nickname != "新昵称" || got.Avatar != "a6" || got.RiskLevel != "aggressive" {
		t.Fatalf("profile not updated: %+v", got)
	}
	if err := db.UpdateUserAccount(alice.ID, bob.Username, "x", "a1", "balanced"); err == nil {
		t.Fatal("duplicate username should fail")
	}
	if err := db.UpdateUserAccount(999999, "ghost", "x", "a1", "balanced"); err == nil {
		t.Fatal("missing user should fail")
	}
}
