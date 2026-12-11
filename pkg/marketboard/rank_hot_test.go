package marketboard

import (
	"context"
	"fmt"
	"testing"
	"time"

	"aiguling/pkg/eligibility"
)

func TestHotRankSupportsConfigurableSize(t *testing.T) {
	stocks := make([]Stock, 0, 220)
	for i := 0; i < 220; i++ {
		stocks = append(stocks, Stock{
			Code:      fmt.Sprintf("sh6%05d", i),
			Name:      fmt.Sprintf("测试%03d", i),
			HeatScore: float64(i + 1),
		})
	}
	s := NewServiceWithSource(nil, nil)
	s.snap = &Snapshot{AsOf: time.Now(), Stocks: stocks}
	sc := &eligibility.Scope{Boards: map[eligibility.Board]bool{eligibility.BoardMain: true}}

	for _, size := range []int{101, 200} {
		res, err := s.Rank(context.Background(), RankFilter{Tab: "hot", Page: 1, Size: size, Scope: sc})
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if res.Total != size || len(res.Rows) != size {
			t.Fatalf("size %d: total=%d rows=%d", size, res.Total, len(res.Rows))
		}
		if res.Rows[0].HeatScore != 220 {
			t.Fatalf("size %d first heat=%v", size, res.Rows[0].HeatScore)
		}
	}
}
