package main

import (
	"testing"
	"time"
)

func TestOpportunityUniverseLimitConfigurable(t *testing.T) {
	t.Setenv("AIGULING_OPPORTUNITY_UNIVERSE_LIMIT", "")
	if got := opportunityUniverseLimit(); got != 0 {
		t.Fatalf("default limit = %d, want 0 (all eligible)", got)
	}
	t.Setenv("AIGULING_OPPORTUNITY_UNIVERSE_LIMIT", "160")
	if got := opportunityUniverseLimit(); got != 160 {
		t.Fatalf("override limit = %d, want 160", got)
	}
	t.Setenv("AIGULING_OPPORTUNITY_UNIVERSE_LIMIT", "99999")
	if got := opportunityUniverseLimit(); got != opportunityUniverseMaxLimit {
		t.Fatalf("clamped limit = %d, want %d", got, opportunityUniverseMaxLimit)
	}
}

func TestCachedOpportunityUniverseFallback(t *testing.T) {
	now := time.Date(2026, 12, 29, 9, 29, 0, 0, chinaTZ)
	codes := []string{"sh600309", "sz002197"}

	got := cachedOpportunityUniverse(codes, now.Add(-61*time.Minute), now)
	if len(got) != len(codes) || got[0] != codes[0] {
		t.Fatalf("same-day fallback within TTL failed: %v", got)
	}
	got[0] = "changed"
	if codes[0] != "sh600309" {
		t.Fatalf("fallback must return a copy, mutated original: %v", codes)
	}
	if got := cachedOpportunityUniverse(codes, now.Add(-4*time.Hour), now); len(got) != 0 {
		t.Fatalf("fallback older than TTL should be rejected: %v", got)
	}
	yesterday := time.Date(2026, 12, 28, 23, 50, 0, 0, chinaTZ)
	if got := cachedOpportunityUniverse(codes, yesterday, now); len(got) != 0 {
		t.Fatalf("previous-day fallback should be rejected: %v", got)
	}
	if got := cachedOpportunityUniverse(nil, now.Add(-time.Minute), now); len(got) != 0 {
		t.Fatalf("empty cache should return nil: %v", got)
	}
}
