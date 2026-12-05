package arena

import (
	"math"
	"testing"
)

func TestDietzReturn(t *testing.T) {
	cases := []struct {
		name          string
		equity, base  float64
		flow, wantPct float64
	}{
		{"无出入金上涨10%", 110000, 100000, 0, 10},
		{"无出入金下跌5%", 95000, 100000, 0, -5},
		{"当日入金50万不放大收益", 600000, 500000, 100000, 0},
		{"当日出金不放大亏损", 450000, 500000, -50000, 0},
		{"入金后盈利1万", 610000, 500000, 100000, 1.8181818},
	}
	for _, c := range cases {
		got := dietzReturn(c.equity, c.base, c.flow) * 100
		if math.Abs(got-c.wantPct) > 1e-4 {
			t.Errorf("%s: got %.6f%% want %.6f%%", c.name, got, c.wantPct)
		}
	}
}

func TestDietzZeroBase(t *testing.T) {
	if r := dietzReturn(100, 0, 0); r != 0 {
		t.Fatalf("zero base should return 0, got %v", r)
	}
}
