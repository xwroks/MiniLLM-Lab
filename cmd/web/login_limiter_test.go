package main

import "testing"

func TestLoginKeyNormalizesUsername(t *testing.T) {
	if got := loginKey("  Admin  "); got != "admin" {
		t.Fatalf("loginKey=%q, want admin", got)
	}
}

func TestAdminLoginLimiterLocksByAccount(t *testing.T) {
	l := newAdminLoginLimiter()
	key := loginKey("Admin")

	for i := 0; i < adminLoginMaxFails-1; i++ {
		l.fail(key)
	}
	if locked, _ := l.check(key); locked {
		t.Fatal("account locked before reaching max failures")
	}
	l.fail(key)
	locked, wait := l.check(key)
	if !locked {
		t.Fatal("account should be locked after max failures")
	}
	if wait <= 0 || wait > adminLoginLock {
		t.Fatalf("lock wait=%v, want (0,%v]", wait, adminLoginLock)
	}
	if locked, _ := l.check(loginKey("another")); locked {
		t.Fatal("another account must not be locked")
	}

	l.reset(key)
	if locked, _ := l.check(key); locked {
		t.Fatal("reset should clear account lock")
	}
}

func TestAdminLoginIPLimiterLocksAfterHigherThreshold(t *testing.T) {
	l := newAdminLoginIPLimiter()
	key := "ip:203.0.113.9"
	for i := 0; i < adminLoginIPMaxFails-1; i++ {
		l.fail(key)
	}
	if locked, _ := l.check(key); locked {
		t.Fatal("ip locked before reaching max failures")
	}
	l.fail(key)
	if locked, _ := l.check(key); !locked {
		t.Fatal("ip should be locked after max failures")
	}
}
