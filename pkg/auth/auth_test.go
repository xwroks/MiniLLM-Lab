package auth

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
	hash, salt := HashPassword("admin123")
	if hash == "" || salt == "" {
		t.Fatal("empty hash/salt")
	}
	if !VerifyPassword("admin123", hash, salt) {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword("admin124", hash, salt) {
		t.Fatal("wrong password accepted")
	}
}

func TestTokenIssueParse(t *testing.T) {
	m := NewTokenManager("unit-test-secret", 8)
	tok := m.Issue(42)
	uid, ok := m.Parse(tok)
	if !ok || uid != 42 {
		t.Fatalf("parse failed uid=%d ok=%v", uid, ok)
	}
	if _, ok := m.Parse(tok + "x"); ok {
		t.Fatal("tampered token accepted")
	}
	m2 := NewTokenManager("other-secret", 8)
	if _, ok := m2.Parse(tok); ok {
		t.Fatal("token accepted by different secret")
	}
}

func TestTokenVersionInvalidatesAcrossRestart(t *testing.T) {
	m := NewTokenManager("unit-test-secret", 8)
	ver := int64(0)
	m.SetVersionResolver(func(uid int64) int64 { return ver })
	tok := m.Issue(9)
	if _, ok := m.Parse(tok); !ok {
		t.Fatal("令牌应有效")
	}
	ver = 1 // 模拟改密后重启：新进程只从库里读到版本 1
	m2 := NewTokenManager("unit-test-secret", 8)
	m2.SetVersionResolver(func(uid int64) int64 { return ver })
	if _, ok := m2.Parse(tok); ok {
		t.Fatal("旧版本令牌在重启后必须失效")
	}
	if _, ok := m2.Parse(m2.Issue(9)); !ok {
		t.Fatal("新版本令牌应有效")
	}
}

func TestTokenRevokeAndRevokeUser(t *testing.T) {
	m := NewTokenManager("unit-test-secret", 1)
	t1 := m.Issue(7)
	if uid, ok := m.Parse(t1); !ok || uid != 7 {
		t.Fatalf("新令牌应有效: uid=%d ok=%v", uid, ok)
	}
	m.Revoke(t1)
	if _, ok := m.Parse(t1); ok {
		t.Fatal("已吊销令牌不应通过")
	}

	t2 := m.Issue(7)
	t3 := m.Issue(7)
	m.RevokeUser(7)
	if _, ok := m.Parse(t2); ok {
		t.Fatal("RevokeUser 后旧令牌不应通过")
	}
	if _, ok := m.Parse(t3); ok {
		t.Fatal("RevokeUser 后所有旧令牌都不应通过")
	}
	if uid, ok := m.Parse(m.Issue(7)); !ok || uid != 7 {
		t.Fatal("吊销后新签发令牌应有效")
	}
}
