package datasync

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

func TestApplyActionsSplitAndDividendIdempotent(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	us := db.User(1)
	acct := &model.Account{Cash: 1000, InvestedCapital: 9000, Positions: []model.Position{
		{Code: "sh600036", Name: "招商银行", Shares: 200, AvgCost: 40, BuyDate: "2026-11-01"},
	}}
	if err := us.SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	// 10派5元 + 10送10
	if err := db.AddCorporateAction(model.CorporateAction{Code: "sh600036", ExDate: "2026-12-03", Type: "dividend", CashPerShare: 0.5}); err != nil {
		t.Fatal(err)
	}
	if err := db.AddCorporateAction(model.CorporateAction{Code: "sh600036", ExDate: "2026-12-03", Type: "split", ShareRatio: 1.0}); err != nil {
		t.Fatal(err)
	}

	got, err := us.LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	cash := ApplyActions(db, 1, us, got, "2026-12-03")
	if cash != 100 {
		t.Fatalf("cash delta=%v want 100", cash)
	}
	if got.Cash != 1100 {
		t.Fatalf("cash=%v want 1100", got.Cash)
	}
	if len(got.Positions) != 1 || got.Positions[0].Shares != 400 {
		t.Fatalf("shares=%+v want 400", got.Positions)
	}
	if got.Positions[0].AvgCost != 20 {
		t.Fatalf("avg cost=%v want 20", got.Positions[0].AvgCost)
	}

	// 重复结算不得二次分红/送转
	again, _ := us.LoadAccount()
	if c := ApplyActions(db, 1, us, again, "2026-12-03"); c != 0 {
		t.Fatalf("second apply cash=%v want 0", c)
	}
	if again.Cash != 1100 || again.Positions[0].Shares != 400 {
		t.Fatalf("idempotency broken: %+v", again)
	}
}
