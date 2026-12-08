package eligibility

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestBoardOfCode(t *testing.T) {
	cases := map[string]Board{
		"sh600000": BoardMain, "sz000001": BoardMain, "sz002594": BoardMain,
		"sz300750": BoardGEM, "sz301001": BoardGEM,
		"sh688981": BoardSTAR, "sh689009": BoardSTAR,
		"bj430047": BoardBSE, "920001": BoardBSE,
		"sh000001": BoardUnknown, "sz399006": BoardUnknown,
	}
	for code, want := range cases {
		if got := BoardOfCode(code); got != want {
			t.Fatalf("BoardOfCode(%s)=%s want %s", code, got, want)
		}
	}
}

func TestScopeCheckSellOnly(t *testing.T) {
	s := &Scope{
		Boards:   map[Board]bool{BoardMain: true},
		SellOnly: map[string]bool{"sz300750": true},
	}
	if r := s.Check("sz300750", "宁德时代", "buy", true); r == nil || r.Code != "eligibility_denied" {
		t.Fatalf("buy sell-only should deny: %+v", r)
	}
	if r := s.Check("sz300750", "宁德时代", "sell", true); r != nil {
		t.Fatalf("sell sell-only should allow: %+v", r)
	}
	if r := s.Check("sh600000", "浦发银行", "buy", false); r != nil {
		t.Fatalf("main buy should allow: %+v", r)
	}
	if s.AllowsStock("sz300750", "宁德时代") {
		t.Fatal("sell-only stock must stay invisible")
	}
}

func TestServiceResolveGrantAndRevoke(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "elig.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("elig_user", "h", "s", "elig_user", "", "member")
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(db)
	acct := &model.Account{Positions: []model.Position{{Code: "sz300750", Name: "宁德时代", Shares: 100}}}
	scope, err := svc.Resolve(u.ID, u, acct, nil)
	if err != nil {
		t.Fatal(err)
	}
	if scope.AllowsBoard(BoardGEM) {
		t.Fatal("GEM should be denied before grant")
	}
	if !scope.SellOnly["sz300750"] {
		t.Fatal("held GEM position should be sell-only")
	}
	if r := scope.Check("sz300750", "宁德时代", "buy", true); r == nil {
		t.Fatal("buy should be denied")
	}
	if r := scope.Check("sz300750", "宁德时代", "sell", true); r != nil {
		t.Fatalf("sell should be allowed: %+v", r)
	}
	if _, err := svc.Grant(u.ID, "gem", "test grant", "admin", 30, "test"); err != nil {
		t.Fatal(err)
	}
	scope2, err := svc.Resolve(u.ID, u, acct, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !scope2.AllowsBoard(BoardGEM) {
		t.Fatal("GEM should be granted after admin grant")
	}
	if r := scope2.Check("sz300750", "宁德时代", "buy", true); r != nil {
		t.Fatalf("buy should be allowed after grant: %+v", r)
	}
	if _, err := svc.Revoke(u.ID, "gem", "test revoke", "admin"); err != nil {
		t.Fatal(err)
	}
	scope3, err := svc.Resolve(u.ID, u, acct, nil)
	if err != nil {
		t.Fatal(err)
	}
	if scope3.AllowsBoard(BoardGEM) || !scope3.SellOnly["sz300750"] {
		t.Fatal("revoke must return GEM to hidden and position to sell-only")
	}
}

func TestPolicyValidateAndDecode(t *testing.T) {
	p := DefaultPolicy()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.ExperienceDays[CapGEM] = -1
	if err := p.Validate(); err == nil {
		t.Fatal("negative experience must be rejected")
	}
	got, err := DecodePolicy(`{"preset":"strict"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Strict || got.ExperienceDays[CapGEM] != 730 {
		t.Fatalf("strict preset not applied: %+v", got)
	}
}
