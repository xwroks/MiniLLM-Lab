package opportunity

import (
	"testing"
	"time"

	"aiguling/pkg/marketboard"
)

func TestShortTermCodesFiltersAndRanks(t *testing.T) {
	good := testStock("sh600519", "强势股")
	good.Price = 10.5
	good.Open = 10.0
	good.High = 10.6
	good.Low = 10.0
	good.Pct = 4.0
	good.VolumeRatio = 1.8
	good.Turnover = 6
	good.MainInflowRatio = 6
	hot := good
	hot.Code = "sz000001"
	hot.Name = "过热股"
	hot.Pct = 9.9
	hot.Price = 11
	st := good
	st.Code = "sz000002"
	st.Name = "ST测试"
	st.IsST = true
	weak := good
	weak.Code = "sz000003"
	weak.Name = "缩量弱势"
	weak.Pct = -7
	weak.Price = 9.5
	weak.High = 10.0
	weak.Low = 9.4
	weak.VolumeRatio = 0.5
	weak.MainInflowRatio = -6
	snap := &marketboard.Snapshot{AsOf: time.Now(), Stocks: []marketboard.Stock{good, hot, st, weak}}
	codes := ShortTermCodes(snap, 10)
	if len(codes) != 1 || codes[0] != "sh600519" {
		t.Fatalf("短线粗筛应只保留可交易强势股，实际=%v", codes)
	}
}

func TestShortTermScoreRejectsLimitUp(t *testing.T) {
	s := testStock("sh600000", "涨停测试")
	s.LimitUp = true
	if _, ok := ShortTermScore(&s); ok {
		t.Fatal("涨停股不应进入短线候选池")
	}
}
