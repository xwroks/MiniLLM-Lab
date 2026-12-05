package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HashPassword 生成 salt 与加盐哈希（PBKDF2 风格迭代 SHA-256）
func HashPassword(password string) (hash, salt string) {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	salt = hex.EncodeToString(b)
	return derive(password, salt), salt
}

func derive(password, salt string) string {
	sum := sha256.Sum256([]byte(salt + password))
	cur := sum[:]
	for i := 0; i < 100000; i++ {
		h := sha256.New()
		h.Write(cur)
		h.Write([]byte(salt))
		cur = h.Sum(nil)
	}
	return hex.EncodeToString(cur)
}

// VerifyPassword 校验密码（常量时间比较）
func VerifyPassword(password, hash, salt string) bool {
	got := derive(password, salt)
	return subtle.ConstantTimeCompare([]byte(got), []byte(hash)) == 1
}

// TokenManager 签发与校验 HMAC-SHA256 无状态令牌。
// 额外维护已签发令牌与吊销集合：登出、改密、禁用、重置后可立即失效旧令牌。
type TokenManager struct {
	secret []byte
	ttl    time.Duration

	mu      sync.Mutex
	issued  map[int64]map[string]time.Time
	owners  map[string]int64
	revoked map[string]time.Time

	// version 返回用户当前令牌版本；改密/禁用等操作递增后，旧令牌即使未过期也立即失效。
	version func(uid int64) int64
}

// SetVersionResolver 注入令牌版本读取函数（通常来自数据库）。
func (m *TokenManager) SetVersionResolver(fn func(uid int64) int64) {
	m.mu.Lock()
	m.version = fn
	m.mu.Unlock()
}

func (m *TokenManager) currentVersion(uid int64) int64 {
	m.mu.Lock()
	fn := m.version
	m.mu.Unlock()
	if fn == nil {
		return 0
	}
	return fn(uid)
}

// NewTokenManager 创建令牌管理器
func NewTokenManager(secret string, ttlHours int) *TokenManager {
	if ttlHours <= 0 {
		ttlHours = 8
	}
	if secret == "" {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		secret = base64.StdEncoding.EncodeToString(b)
	}
	return &TokenManager{
		secret:  []byte(secret),
		ttl:     time.Duration(ttlHours) * time.Hour,
		issued:  map[int64]map[string]time.Time{},
		owners:  map[string]int64{},
		revoked: map[string]time.Time{},
	}
}

// Issue 签发 token，载荷为 userID|exp|nonce。
// nonce 保证同一秒内重复签发也得到不同令牌，避免刚吊销的令牌被重新签发出来。
func (m *TokenManager) Issue(userID int64) string {
	exp := time.Now().Add(m.ttl).Unix()
	nonceBytes := make([]byte, 8)
	_, _ = rand.Read(nonceBytes)
	ver := m.currentVersion(userID)
	payload := fmt.Sprintf("%d|%d|%d|%s", userID, exp, ver, hex.EncodeToString(nonceBytes))
	token := payload + "|" + m.sign(payload)
	expiry := time.Unix(exp, 0)

	m.mu.Lock()
	m.cleanupLocked(time.Now())
	if m.issued[userID] == nil {
		m.issued[userID] = map[string]time.Time{}
	}
	m.issued[userID][token] = expiry
	m.owners[token] = userID
	m.mu.Unlock()
	return token
}

// Parse 校验 token 并返回 userID
func (m *TokenManager) Parse(token string) (int64, bool) {
	parts := strings.Split(token, "|")
	if len(parts) < 3 || len(parts) > 5 {
		return 0, false
	}
	// 兼容历史三段/四段令牌；当前为五段：uid|exp|version|nonce|sig。
	var payload string
	ver := int64(0)
	switch len(parts) {
	case 3:
		payload = parts[0] + "|" + parts[1]
	case 4:
		payload = parts[0] + "|" + parts[1] + "|" + parts[2]
	case 5:
		payload = parts[0] + "|" + parts[1] + "|" + parts[2] + "|" + parts[3]
		v, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || v < 0 {
			return 0, false
		}
		ver = v
	}
	if subtle.ConstantTimeCompare([]byte(m.sign(payload)), []byte(parts[len(parts)-1])) != 1 {
		return 0, false
	}
	uid, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || uid <= 0 {
		return 0, false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return 0, false
	}
	if m.version != nil && ver != m.currentVersion(uid) {
		return 0, false
	}
	m.mu.Lock()
	until, revoked := m.revoked[token]
	m.mu.Unlock()
	if revoked && time.Now().Before(until) {
		return 0, false
	}
	return uid, true
}

// Revoke 吊销单个令牌。
func (m *TokenManager) Revoke(token string) {
	if token == "" {
		return
	}
	m.mu.Lock()
	m.revoked[token] = time.Now().Add(m.ttl)
	m.mu.Unlock()
}

// RevokeUser 吊销某用户当前所有已签发令牌（登出所有设备/改密/禁用/重置）。
func (m *TokenManager) RevokeUser(uid int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for token, exp := range m.issued[uid] {
		until := exp
		if until.Before(now.Add(m.ttl)) {
			until = now.Add(m.ttl)
		}
		m.revoked[token] = until
		delete(m.owners, token)
	}
	delete(m.issued, uid)
	m.cleanupLocked(now)
}

func (m *TokenManager) cleanupLocked(now time.Time) {
	for token, until := range m.revoked {
		if !now.Before(until) {
			delete(m.revoked, token)
		}
	}
	for uid, tokens := range m.issued {
		for token, exp := range tokens {
			if !now.Before(exp) {
				delete(tokens, token)
				delete(m.owners, token)
			}
		}
		if len(tokens) == 0 {
			delete(m.issued, uid)
		}
	}
}

func (m *TokenManager) sign(payload string) string {
	h := hmac.New(sha256.New, m.secret)
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}
