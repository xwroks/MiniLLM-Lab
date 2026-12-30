package opportunity

import (
	"testing"
	"time"

	"aiguling/pkg/marketboard"
)

func TestCandidateUniverseCodesUsesSessionLiquidityFloor(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	stock := marketboard.Stock{
		Code: "sh600000", Name: "测试股", Price: 10, FloatCap: 1e9, Amount: 10_000_000,
	}
	at := func(h, m int) *marketboard.Snapshot {
		return &marketboard.Snapshot{
			AsOf:   time.Date(2026, 12, 30, h, m, 0, 0, cst),
			Stocks: []marketboard.Stock{stock},
		}
	}
	if codes := CandidateUniverseCodes(at(9, 45), 0); len(codes) != 1 {
		t.Fatalf("09:45 当日累计1000万应通过时段折算门槛，实际=%v", codes)
	}
	if codes := CandidateUniverseCodes(at(15, 0), 0); len(codes) != 0 {
		t.Fatalf("收盘后全天1000万低于5000万门槛应被过滤，实际=%v", codes)
	}
	stock.Amount = 60_000_000
	if codes := CandidateUniverseCodes(at(9, 20), 0); len(codes) != 1 {
		t.Fatalf("盘前快照带昨日全天成交额时按全天门槛通过，实际=%v", codes)
	}
	stock.Amount = 10_000_000
	if codes := CandidateUniverseCodes(at(9, 20), 0); len(codes) != 0 {
		t.Fatalf("盘前成交额不足全天门槛应被过滤，实际=%v", codes)
	}
}