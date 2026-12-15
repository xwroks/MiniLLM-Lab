package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"aiguling/pkg/proof"
	"aiguling/pkg/store"
)

// TestProofHandlerReturnsSummary 校验证据中心接口能返回可解析的 JSON，且字段口径齐全。
func TestProofHandlerReturnsSummary(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "proof_api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := &app{db: db, proof: proof.New(db)}
	a.uid = 7

	rec := httptest.NewRecorder()
	a.handleProof(rec, httptest.NewRequest(http.MethodGet, "/api/proof?days=30", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	for _, k := range []string{"records", "evaluated", "verdict", "by_horizon", "signal", "shadow", "rows"} {
		if _, ok := got[k]; !ok {
			t.Fatalf("missing field %s in %s", k, rec.Body.String())
		}
	}
	if got["verdict"] != "无样本" {
		t.Fatalf("empty db verdict=%v", got["verdict"])
	}
}

func TestProofHandlerIgnoresPlayerEvaluateFlag(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "proof_api_evaluate.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := &app{db: db, proof: proof.New(db)}
	a.uid = 7

	rec := httptest.NewRecorder()
	a.handleProof(rec, httptest.NewRequest(http.MethodGet, "/api/proof?days=30&evaluate=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if _, hasVerdict := got["verdict"]; !hasVerdict {
		t.Fatalf("expected summary response, got %s", rec.Body.String())
	}
	if ok, _ := got["ok"].(bool); ok {
		t.Fatalf("player evaluate must not trigger re-evaluation: %s", rec.Body.String())
	}
}
