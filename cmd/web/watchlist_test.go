package main

import (
	"sync"
	"testing"

	"aiguling/pkg/config"
)

func TestValidStockCode(t *testing.T) {
	ok := []string{"sh600036", "sz000001", "bj430047"}
	for _, c := range ok {
		if !validStockCode(c) {
			t.Fatalf("应接受 %s", c)
		}
	}
	bad := []string{"", "600036", "sh60003", "sh6000366", "xx600036", "sh60003a"}
	for _, c := range bad {
		if validStockCode(c) {
			t.Fatalf("应拒绝 %s", c)
		}
	}
}

func TestWatchlistDefaultsPreferConfiguredThenPool(t *testing.T) {
	a := &app{cfgMu: &sync.RWMutex{}, cfg: &config.Config{
		Watchlist: []string{"sh600519"},
		Pool:      []string{"sh600036", "sz000001"},
	}}
	if got := a.watchlistDefaults(); len(got) != 1 || got[0] != "sh600519" {
		t.Fatalf("configured watchlist=%v", got)
	}
	a.cfg.Watchlist = nil
	a.cfg.Pool = []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9"}
	got := a.watchlistDefaults()
	if len(got) != 8 || got[7] != "s8" {
		t.Fatalf("pool fallback=%v", got)
	}
	got[0] = "mutated"
	if a.cfg.Pool[0] != "s1" {
		t.Fatal("默认自选必须返回副本")
	}
}
