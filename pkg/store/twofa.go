package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// 管理员 TOTP 两步验证（RFC 6238，纯标准库实现，不引入外部依赖）。

// AdminTwoFAEnabled 该管理员是否已启用 TOTP。
func (d *DB) AdminTwoFAEnabled(uid int64) bool {
	var enabled int
	if err := d.db.QueryRow(`SELECT enabled FROM admin_2fa WHERE user_id=?`, uid).Scan(&enabled); err != nil {
		return false
	}
	return enabled != 0
}

// GenerateTOTPSecret 生成新的 base32 密钥（160 bit）。
func GenerateTOTPSecret() string {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		buf = []byte(fmt.Sprintf("agl-%d-fallback-secret-key", time.Now().UnixNano()))
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf)
}

// TOTPCode 计算 t 时刻的 6 位 TOTP 码。
func TOTPCode(secret string, t time.Time) (string, error) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.TrimRight(clean, "="))
	if err != nil {
		return "", err
	}
	counter := uint64(t.Unix() / 30)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	code := (binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff) % 1000000
	return fmt.Sprintf("%06d", code), nil
}

// VerifyTOTP 校验 TOTP 码，允许前后各 1 个时间窗口（±30s 时钟偏差）。
func VerifyTOTP(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	for _, delta := range []int{-1, 0, 1} {
		if want, err := TOTPCode(secret, now.Add(time.Duration(delta)*30*time.Second)); err == nil && want == code {
			return true
		}
	}
	return false
}

// Admin2FAState 返回当前 2FA 配置（secret 仅在启用时用于校验，不在接口中明文返回）。
func (d *DB) Admin2FAState(uid int64) (secret string, enabled bool) {
	var en int
	if err := d.db.QueryRow(`SELECT secret,enabled FROM admin_2fa WHERE user_id=?`, uid).Scan(&secret, &en); err != nil {
		return "", false
	}
	return secret, en != 0
}

// SaveAdmin2FASecret 保存临时/新密钥（尚未启用）。
func (d *DB) SaveAdmin2FASecret(uid int64, secret string) error {
	_, err := d.db.Exec(`INSERT INTO admin_2fa(user_id,secret,enabled,updated_at) VALUES(?,?,0,?)
		ON CONFLICT(user_id) DO UPDATE SET secret=excluded.secret, enabled=0, updated_at=excluded.updated_at`,
		uid, secret, time.Now().Format(time.RFC3339))
	return err
}

// EnableAdmin2FA 校验动态码后启用 2FA。
func (d *DB) EnableAdmin2FA(uid int64, secret, code string) bool {
	if !VerifyTOTP(secret, code, time.Now()) {
		return false
	}
	_, err := d.db.Exec(`INSERT INTO admin_2fa(user_id,secret,enabled,updated_at) VALUES(?,?,1,?)
		ON CONFLICT(user_id) DO UPDATE SET secret=excluded.secret, enabled=1, updated_at=excluded.updated_at`,
		uid, secret, time.Now().Format(time.RFC3339))
	return err == nil
}

// DisableAdmin2FA 关闭 2FA（需先通过密码确认由上层完成）。
func (d *DB) DisableAdmin2FA(uid int64) error {
	_, err := d.db.Exec(`UPDATE admin_2fa SET enabled=0, updated_at=? WHERE user_id=?`, time.Now().Format(time.RFC3339), uid)
	return err
}

// VerifyAdminTOTP 校验管理员动态码。
func (d *DB) VerifyAdminTOTP(uid int64, code string) bool {
	secret, enabled := d.Admin2FAState(uid)
	if !enabled || secret == "" {
		return false
	}
	return VerifyTOTP(secret, code, time.Now())
}

// TOTPProvisionURI 生成供验证器 App 扫码/手动添加的 otpauth URI。
func TOTPProvisionURI(issuer, account, secret string) string {
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		url.PathEscape(issuer), url.PathEscape(account), secret, url.QueryEscape(issuer))
}
