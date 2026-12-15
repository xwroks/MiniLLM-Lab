package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"aiguling/pkg/eligibility"
	"aiguling/pkg/store"
)

func TestEligibilityUsersReportsUnclippedTotal(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "eligibility.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"elig_user_a", "elig_user_b"} {
		if _, err := db.CreateUser(name, "x", "s", name, "a1", "member"); err != nil {
			t.Fatal(err)
		}
	}
	a := &app{db: db, elig: eligibility.NewService(db)}
	rec := httptest.NewRecorder()
	a.handleAdminEligibility(rec, httptest.NewRequest(http.MethodGet, "/api/admin/eligibility/users?limit=1", nil))
	var out struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, rec.Body.String())
	}
	if out.Total != 2 || len(out.Items) != 1 {
		t.Fatalf("total=%d items=%d, want total=2 items=1", out.Total, len(out.Items))
	}
}
