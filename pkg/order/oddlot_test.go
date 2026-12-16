package order

import (
	"context"
	"strings"
	"testing"

	"aiguling/pkg/store"
)

// seedOddLotPosition 建立非整手持仓（模拟送转后 130 股）：先买 100 股生成持仓批次，
// 再把持仓与批次同步调整为 shares，并解除当日 T+1 锁定。
func seedOddLotPosition(t *testing.T, svc *Service, db *store.DB, uid int64, shares int) {
	t.Helper()
	if _, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
		OrderType: "market", Shares: 100, Reason: "建仓",
	}); err != nil {
		t.Fatal(err)
	}
	if shares == 100 {
		return
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	for i := range acct.Positions {
		if acct.Positions[i].Code == "sh600000" {
			acct.Positions[i].Shares = shares
			acct.Positions[i].MarketValue = float64(shares) * acct.Positions[i].CurrentPrice
			acct.Positions[i].TodayBuyShares = 0
		}
	}
	if err := db.User(uid).SaveAccount(acct); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`UPDATE position_lots SET shares=?, remaining=? WHERE user_id=? AND code=?`,
		shares, shares, uid, "sh600000"); err != nil {
		t.Fatal(err)
	}
}

func TestOddLotFullCloseSellFillsAllShares(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedOddLotPosition(t, svc, db, uid, 130)
	q.q.Price = 10.0

	o, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 130, Reason: "AI复核退出：跌破均线",
	})
	if err != nil {
		t.Fatalf("130 股全清卖出不应被整手校验拒绝: %v", err)
	}
	if o.Status != "filled" || o.FilledShares != 130 || o.Shares != 130 {
		t.Fatalf("130 股全清应一次成交 130 股，got %+v", o)
	}
	trades, err := db.User(uid).TradesByOrderID(o.ID)
	if err != nil || len(trades) != 1 || trades[0].Shares != 130 {
		t.Fatalf("成交记录应为 130 股: trades=%+v err=%v", trades, err)
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(acct.Positions) != 0 {
		t.Fatalf("全清后不应残留持仓: %+v", acct.Positions)
	}
	var lots int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM position_lots WHERE user_id=? AND code=? AND remaining>0`,
		uid, "sh600000").Scan(&lots); err != nil {
		t.Fatal(err)
	}
	if lots != 0 {
		t.Fatalf("全清后不应残留未结批次: %d", lots)
	}
}

func TestOddLotReduceThenTailClear(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedOddLotPosition(t, svc, db, uid, 130)
	q.q.Price = 10.0

	// 先卖 100 股（部分卖出仍整手），剩 30 股零股。
	o1, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "reduce",
		OrderType: "market", Shares: 100, Reason: "减仓",
	})
	if err != nil {
		t.Fatalf("部分卖 100 股失败: %v", err)
	}
	if o1.Status != "filled" || o1.FilledShares != 100 {
		t.Fatalf("部分卖应成交 100 股: %+v", o1)
	}
	acct, err := db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(acct.Positions) != 1 || acct.Positions[0].Shares != 30 {
		t.Fatalf("部分卖后应剩 30 股: %+v", acct.Positions)
	}

	// 剩余零股 30 股可一次性清仓。
	o2, err := svc.Place(context.Background(), PlaceRequest{
		UserID: uid, Code: "sh600000", Side: "sell", Action: "close",
		OrderType: "market", Shares: 30, Reason: "AI复核退出：清仓零股",
	})
	if err != nil {
		t.Fatalf("剩余 30 股零股清仓失败: %v", err)
	}
	if o2.Status != "filled" || o2.FilledShares != 30 {
		t.Fatalf("零股清仓应成交 30 股: %+v", o2)
	}
	acct, err = db.User(uid).LoadAccount()
	if err != nil {
		t.Fatal(err)
	}
	if len(acct.Positions) != 0 {
		t.Fatalf("零股清仓后不应残留持仓: %+v", acct.Positions)
	}
}

func TestOddLotPartialSellWithoutFullCloseRejected(t *testing.T) {
	svc, db, q, uid := testService(t)
	seedOddLotPosition(t, svc, db, uid, 130)
	q.q.Price = 10.0

	for _, shares := range []int{30, 120, 20} {
		_, err := svc.Place(context.Background(), PlaceRequest{
			UserID: uid, Code: "sh600000", Side: "sell", Action: "reduce",
			OrderType: "market", Shares: shares, Reason: "减仓",
		})
		if err == nil || !strings.Contains(err.Error(), "零股") {
			t.Fatalf("持有 130 股部分卖出 %d 股应被零股规则拒绝，got err=%v", shares, err)
		}
	}
	var sells int
	if err := db.DB().QueryRow(`SELECT COUNT(1) FROM orders WHERE user_id=? AND side='sell'`, uid).Scan(&sells); err != nil {
		t.Fatal(err)
	}
	if sells != 0 {
		t.Fatalf("被拒的零股部分卖不应生成订单，got %d", sells)
	}

	// 买入仍要求整手。
	for _, shares := range []int{150, 130} {
		_, err := svc.Place(context.Background(), PlaceRequest{
			UserID: uid, Code: "sh600000", Side: "buy", Action: "open",
			OrderType: "market", Shares: shares, Reason: "建仓",
		})
		if err == nil || !strings.Contains(err.Error(), "整数倍") {
			t.Fatalf("买入 %d 股应被整手校验拒绝，got err=%v", shares, err)
		}
	}
}
