package main

import (
	"testing"
	"time"
)

func TestInContinuousTrading(t *testing.T) {
	day := func(h, m int) time.Time {
		return time.Date(2026, 12, 3, h, m, 0, 0, chinaTZ)
	}
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"盘前", day(9, 29), false},
		{"上午开盘", day(9, 30), true},
		{"上午收盘", day(11, 30), true},
		{"午休", day(11, 31), false},
		{"午后开盘前", day(12, 59), false},
		{"下午开盘", day(13, 0), true},
		{"下午收盘", day(15, 0), true},
		{"收盘后", day(15, 1), false},
		{"夜间", day(20, 30), false},
		{"UTC 02:00 对应北京 10:00", time.Date(2026, 12, 3, 2, 0, 0, 0, time.UTC), true},
	}
	for _, c := range cases {
		if got := inContinuousTrading(c.at); got != c.want {
			t.Errorf("%s: inContinuousTrading(%s)=%v, want %v", c.name, c.at.Format("15:04"), got, c.want)
		}
	}
}
