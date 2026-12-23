package store

import (
	"path/filepath"
	"testing"
	"time"

	"aiguling/pkg/model"
)

func TestOrderFilledAtWrittenOnFill(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "order_fill.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("order_fill_user", "h", "s", "成交用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	st := db.User(u.ID)
	now := time.Now()
	order := &model.Order{Code: "sh600000", Name: "浦发银行", Side: "buy", Action: "buy", Shares: 100, Status: "filled", FilledShares: 100, AvgFillPrice: 10}
	fill := &model.Fill{Shares: 100, Price: 10}
	trade := &model.Trade{Code: "sh600000", Name: "浦发银行", Side: "buy", Shares: 100, Price: 10, Amount: 1000, Reason: "test", Time: now}
	acct := &model.Account{Cash: 99000, InvestedCapital: 100000, InitialCapital: 100000, CreatedAt: now,
		Positions: []model.Position{{Code: "sh600000", Name: "浦发银行", Shares: 100, AvgCost: 10, CurrentPrice: 10, MarketValue: 1000, BuyDate: now.Format("2006-01-02")}}}
	if err := st.CreateOrderAndFill(order, "submitted", "", acct, fill, trade, nil); err != nil {
		t.Fatal(err)
	}
	var filledAt string
	if err := db.DB().QueryRow(`SELECT COALESCE(filled_at,'') FROM orders WHERE id=?`, order.ID).Scan(&filledAt); err != nil {
		t.Fatal(err)
	}
	if filledAt == "" {
		t.Fatal("完全成交订单 filled_at 不应为空")
	}

	// UpdateOrderStatus 的挂单成交路径同样补写 filled_at。
	o2, err := st.CreateOrder(&model.Order{Code: "sh600001", Name: "邯郸钢铁", Side: "buy", Action: "buy", Shares: 100, Status: "submitted"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateOrderStatus(o2.ID, "submitted", "filled", "成交"); err != nil {
		t.Fatal(err)
	}
	if err := db.DB().QueryRow(`SELECT COALESCE(filled_at,'') FROM orders WHERE id=?`, o2.ID).Scan(&filledAt); err != nil {
		t.Fatal(err)
	}
	if filledAt == "" {
		t.Fatal("UpdateOrderStatus 置 filled 后 filled_at 不应为空")
	}
}
