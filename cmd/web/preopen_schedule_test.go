package main

import (
	"testing"
	"time"
)

func TestPreopenIntervalFloor(t *testing.T) {
	cases := []struct {
		iv   int
		want time.Duration
	}{
		{0, 60 * time.Minute},
		{-5, 60 * time.Minute},
		{15, 60 * time.Minute},
		{60, 60 * time.Minute},
		{90, 90 * time.Minute},
		{120, 120 * time.Minute},
	}
	for _, tc := range cases {
		if got := preopenInterval(tc.iv); got != tc.want {
			t.Errorf("preopenInterval(%d)=%v, want %v", tc.iv, got, tc.want)
		}
	}
}
