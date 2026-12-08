package main

import "testing"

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
