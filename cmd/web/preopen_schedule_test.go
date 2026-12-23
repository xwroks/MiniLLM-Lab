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

func TestPreopenDueUsesPersistedPlanAfterRestart(t *testing.T) {
	now := time.Date(2026, 12, 23, 19, 20, 0, 0, time.FixedZone("CST", 8*3600))
	gap := 60 * time.Minute
	recent := now.Add(-20 * time.Minute)
	due := now.Add(-61 * time.Minute)
	cases := []struct {
		name   string
		last   time.Time
		latest time.Time
		want   bool
	}{
		{"restart recent persisted plan skips", time.Time{}, recent, false},
		{"restart old persisted plan runs", time.Time{}, due, true},
		{"no history runs first round", time.Time{}, time.Time{}, true},
		{"in-memory last recent skips", recent, time.Time{}, false},
		{"max of memory and persisted used", recent, due, false},
	}
	for _, tc := range cases {
		if got := preopenDue(tc.last, tc.latest, now, gap); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
