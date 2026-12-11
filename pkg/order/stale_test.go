package order

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// staleQuotes 模拟"全部数据源失败、仅返回历史兜底快照"的行情网关。
type staleQuotes struct {
	*fakeQuotes
	at time.Time
}

func (s *staleQuotes) StaleMeta() (bool, time.Time) { return true, s.at }

func newStaleService(t *testing.T) (*Service, *store.DB, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "stale.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	u, err := db.CreateUser("stale_user", "h", "s", "stale_user", "", "member")
	if err != nil {
		t.Fatal(err)
	}
	acct := &model.Account{Cash: 100000, CreatedAt: time.Now(), UpdatedAt: time.Now(), Positions: []model.Position{}}
	if err := db.User(u.ID).SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	q := &staleQuotes{
		fakeQuotes: &fakeQuotes{q: model.Stock{Code: "sh600000", Name: "浦发银行", Price: 10, PrevClose: 10, LimitUp: 11, LimitDown: 9, Volume: 10_000_000}},
		at:         time.Now().Add(-3 * time.Minute),
	}
	svc := New(db, q, config.GameConfig{MinPositions: 1, MaxPositions: 10, MaxSingleWeight: 0.25},
		config.ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01})
	return svc, db, u.ID
}

func TestStaleQuoteBlocksPlaceAndPreview(t *testing.T) {
	svc, db, uid := newStaleService(t)
	req := PlaceRequest{UserID: uid, Actor: "human", Code: "sh600000", Side: "buy", Action: "open", OrderType: "market", Shares: 100}
	if _, err := svc.Place(context.Background(), req); err == nil {
		t.Fatal("行情过期时应拒绝下单")
	}
	if _, err := svc.Preview(context.Background(), req); err == nil {
		t.Fatal("行情过期时预览也应拒绝")
	}
	var n int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM orders WHERE user_id=?`, uid).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("过期行情不应产生订单，实际 %d 条", n)
	}
}

func TestFreshQuoteStillPlaces(t *testing.T) {
	svc, _, _, uid := testService(t)
	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Actor: "human", Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100,
	}); err != nil {
		t.Fatalf("未过期行情应正常下单: %v", err)
	}
}
