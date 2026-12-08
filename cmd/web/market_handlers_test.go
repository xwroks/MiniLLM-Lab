package main

import "testing"

func TestSnapshotLimitFraction(t *testing.T) {
	cases := []struct{ in, want float64 }{
		{10, 0.10}, {20, 0.20}, {30, 0.30}, {5, 0.05}, {0.10, 0.10}, {0, 0},
	}
	for _, c := range cases {
		if got := snapshotLimitFraction(c.in); got != c.want {
			t.Fatalf("snapshotLimitFraction(%v)=%v want %v", c.in, got, c.want)
		}
	}
}

func TestSameMarketCodeAcceptsPrefixedAndBareCodes(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"sh600036", "600036", true},
		{"SZ002086", "sz002086", true},
		{"bj920992", "920992", true},
		{"600036", "600519", false},
		{"", "600036", false},
		{"sh600036", "", false},
	}
	for _, c := range cases {
		if got := sameMarketCode(c.a, c.b); got != c.want {
			t.Fatalf("sameMarketCode(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}
