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

func TestPreopenWindowFixedSlots(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"overnight skipped", time.Date(2026, 12, 29, 3, 0, 0, 0, loc), false},
		{"preopen before window", time.Date(2026, 12, 29, 9, 9, 59, 0, loc), false},
		{"preopen start", time.Date(2026, 12, 29, 9, 10, 0, 0, loc), true},
		{"preopen last minute", time.Date(2026, 12, 29, 9, 24, 59, 0, loc), true},
		{"lunch skipped", time.Date(2026, 12, 29, 12, 0, 0, 0, loc), false},
		{"after close before window (datasync/review not done)", time.Date(2026, 12, 29, 15, 39, 59, 0, loc), false},
		{"after close start", time.Date(2026, 12, 29, 15, 40, 0, 0, loc), true},
		{"after close last minute", time.Date(2026, 12, 29, 15, 59, 59, 0, loc), true},
		{"16:00-09:10 night closed", time.Date(2026, 12, 29, 16, 0, 0, 0, loc), false},
		{"evening closed", time.Date(2026, 12, 29, 20, 0, 0, 0, loc), false},
	}
	for _, tc := range cases {
		if _, got := preopenWindow(tc.at); got != tc.want {
			t.Errorf("%s: preopenWindow(%v)=%v want %v", tc.name, tc.at, got, tc.want)
		}
	}
}

func TestPreopenAutoWindowStopsOnNonTradingDay(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	inWindow := time.Date(2026, 12, 29, 15, 45, 0, 0, loc)
	if _, ok := preopenAutoWindow(inWindow, false); ok {
		t.Fatal("非交易日不得自动触发盘前分析（收盘后窗口）")
	}
	if _, ok := preopenAutoWindow(inWindow, true); !ok {
		t.Fatal("交易日窗口内应允许触发")
	}
	outWindow := time.Date(2026, 12, 29, 18, 0, 0, 0, loc)
	if _, ok := preopenAutoWindow(outWindow, true); ok {
		t.Fatal("交易日窗口外不得自动触发")
	}
}

func TestAdviceDueWindowOncePerUser(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	windowStart := time.Date(2026, 12, 29, 15, 40, 0, 0, loc)
	now := time.Date(2026, 12, 29, 15, 50, 0, 0, loc)
	if !adviceDue(true, time.Time{}, now, windowStart, 30*time.Minute) {
		t.Fatal("本窗口尚未触发应允许")
	}
	if !adviceDue(true, windowStart.Add(-time.Hour), now, windowStart, 30*time.Minute) {
		t.Fatal("上一窗口时间应视为本窗口未触发")
	}
	if adviceDue(true, windowStart.Add(5*time.Minute), now, windowStart, 30*time.Minute) {
		t.Fatal("本窗口已触发过应跳过，即使配置间隔很短也不得重复")
	}
	if adviceDue(true, windowStart.Add(5*time.Minute), now, windowStart, time.Minute) {
		t.Fatal("非交易窗口每用户每窗最多一次")
	}
	if adviceDue(false, now.Add(-29*time.Minute), now, windowStart, 30*time.Minute) {
		t.Fatal("盘中未到间隔应跳过")
	}
	if !adviceDue(false, now.Add(-30*time.Minute), now, windowStart, 30*time.Minute) {
		t.Fatal("盘中到间隔后应允许触发")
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
