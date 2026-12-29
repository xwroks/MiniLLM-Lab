package charter

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// TestObjectiveImmutable 是系统宪章的防篡改门禁。
// 任何对 Objective 的修改都必须失败，直到显式更新期望哈希并走代码评审。
func TestObjectiveImmutable(t *testing.T) {
	const want = "9afed0baac2a1aac799a0d14da7d1850fccb49a6eaea681cfc21c57c308ca3fe"
	sum := sha256.Sum256([]byte(Objective))
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("核心目标被修改，禁止提交。got=%s want=%s", got, want)
	}
}

func TestPromptContainsObjective(t *testing.T) {
	p := Prompt()
	if !strings.Contains(p, Objective) {
		t.Fatal("Prompt 必须完整包含核心目标")
	}
	if !strings.Contains(p, "不可修改") {
		t.Fatal("Prompt 必须标注不可修改")
	}
}
