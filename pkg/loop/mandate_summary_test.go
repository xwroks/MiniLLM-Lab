package loop

import (
	"context"
	"strings"
	"testing"

	"aiguling/pkg/model"
)

func TestAlignSummaryWithMandate(t *testing.T) {
	m := &model.Mandate{MaxTotalWeight: 0.58, MaxSingleWeight: 0.15, MaxPositions: 5, MaxDailyTrades: 4, MinCash: 16000}
	in := "批准3只限价低吸单，单票远低于18%上限，总仓位约50%低于65%上限；大盘上涨18%不相关"
	out := alignSummaryWithMandate(in, m)
	if !strings.Contains(out, "单票远低于15%上限") || !strings.Contains(out, "低于58%上限") {
		t.Fatalf("旧授权口径未校正: %s", out)
	}
	if !strings.Contains(out, "大盘上涨18%") {
		t.Fatalf("非授权语义的18%%被误改: %s", out)
	}
	// 授权与旧值一致时不改。
	same := alignSummaryWithMandate("单票18%上限，总仓65%上限", &model.Mandate{MaxSingleWeight: 0.18, MaxTotalWeight: 0.65})
	if same != "单票18%上限，总仓65%上限" {
		t.Fatalf("同值不应改写: %s", same)
	}
}

func TestExecutePersistsRefreshedPositionPrice(t *testing.T) {
	quotes := oddLotQuotes()
	q := quotes["sh600000"]
	q.Price = 11.5
	quotes["sh600000"] = q
	gw := &fakeOrderGateway{}
	l, st := newExecuteLoop(partialTestAccount(700, 0), gw)
	if _, err := l.executeViaOrders(context.Background(), nil, quotes); err != nil {
		t.Fatal(err)
	}
	if len(st.saved) != 1 {
		t.Fatalf("持仓现价变化应落库账户 1 次，got %d", len(st.saved))
	}
	if got := st.saved[0].Positions[0].CurrentPrice; got != 11.5 {
		t.Fatalf("落库现价=%v want 11.5", got)
	}
	// 现价未变化且无状态变化时不应重复写库。
	if _, err := l.executeViaOrders(context.Background(), nil, quotes); err != nil {
		t.Fatal(err)
	}
	if len(st.saved) != 1 {
		t.Fatalf("价格未变化不应重复写库，got %d", len(st.saved))
	}
}
