package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// secretDirOverride 允许调用方把密钥目录从数据库目录（历史行为）迁到独立目录。
// 为空时保持旧逻辑：与 SQLite 文件同目录。
var secretDirOverride string

// SetSecretDir 指定 secret.key 的存放目录，须在 OpenSQLite 之前调用。
func SetSecretDir(dir string) { secretDirOverride = dir }

// loadSecretKey 读取或生成本地密钥（默认 data/secret.key，可用 SetSecretDir 改到 secrets/），用于加密用户 API Key。
// 历史版本写入的是 64 字节 hex；当前同时兼容 hex 与 32 字节 raw，并始终写回 hex。
func loadSecretKey(dir string) ([]byte, []byte) {
	if secretDirOverride != "" {
		dir = secretDirOverride
	}
	path := filepath.Join(dir, "secret.key")
	if b, err := os.ReadFile(path); err == nil {
		// v4.1.0 及更早版本把 32 字节密钥编码成 64 字节 hex 写入，
		// 但旧进程实际用 b[:32]（前 32 个 hex 字符）作为 AES key。
		// 新进程主 key 用解码后的 32 字节 raw，同时保留 legacy 以解密旧数据。
		if len(b) >= 64 {
			if raw, decErr := hex.DecodeString(strings.TrimSpace(string(b[:64]))); decErr == nil && len(raw) == 32 {
				return raw, append([]byte(nil), b[:32]...)
			}
		}
		if len(b) >= 32 {
			return append([]byte(nil), b[:32]...), nil
		}
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		sum := sha256.Sum256([]byte("aiguling-local-fallback"))
		return sum[:], nil
	}
	_ = os.MkdirAll(dir, 0700)
	_ = os.WriteFile(path, []byte(hex.EncodeToString(b)), 0600)
	return b, nil
}

// EncryptSecret AES-GCM 加密，返回 base64
func (d *DB) EncryptSecret(plain string) string {
	if plain == "" {
		return ""
	}
	block, err := aes.NewCipher(d.secret)
	if err != nil {
		return ""
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return ""
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return ""
	}
	out := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(out)
}

func (d *DB) decryptWith(key, enc string) string {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return ""
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return ""
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil || len(raw) < gcm.NonceSize() {
		return ""
	}
	nonce, data := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return ""
	}
	return string(plain)
}

// DecryptSecret 解密 API Key；先试新 key，再回退 v4.1.0 旧 key。
func (d *DB) DecryptSecret(enc string) string {
	if enc == "" {
		return ""
	}
	if plain := d.decryptWith(string(d.secret), enc); plain != "" {
		return plain
	}
	if len(d.secretLegacy) > 0 {
		return d.decryptWith(string(d.secretLegacy), enc)
	}
	return ""
}
