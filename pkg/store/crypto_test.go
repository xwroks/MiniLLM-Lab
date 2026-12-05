package store

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// encryptWith 用指定 key 复现 v4.1.0 旧进程的密文格式。
func encryptWith(t *testing.T, key []byte, plain string) string {
	t.Helper()
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), nil))
}

func TestLoadSecretKeyLegacyCompatibility(t *testing.T) {
	dir := t.TempDir()
	raw := bytes.Repeat([]byte{0x2a}, 32)
	hexKey := hex.EncodeToString(raw)
	if err := os.WriteFile(filepath.Join(dir, "secret.key"), []byte(hexKey), 0600); err != nil {
		t.Fatal(err)
	}
	key, legacy := loadSecretKey(dir)
	if len(key) != 32 || len(legacy) != 32 {
		t.Fatalf("key lengths = %d/%d", len(key), len(legacy))
	}
	if bytes.Equal(key, legacy) {
		t.Fatal("新 key 不应等于旧 v4.1.0 的 b[:32] key")
	}
	if string(legacy) != hexKey[:32] {
		t.Fatalf("legacy key mismatch: %q", string(legacy))
	}
	d := &DB{secret: key, secretLegacy: legacy}
	oldCipher := encryptWith(t, legacy, "sk-old-key")
	if got := d.DecryptSecret(oldCipher); got != "sk-old-key" {
		t.Fatalf("旧密文应可回退解密，got=%q", got)
	}
	newCipher := d.EncryptSecret("sk-new-key")
	if got := d.DecryptSecret(newCipher); got != "sk-new-key" {
		t.Fatalf("新密文解密失败，got=%q", got)
	}
}
