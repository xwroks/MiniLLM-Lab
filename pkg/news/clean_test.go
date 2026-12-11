package news

import (
	"strings"
	"testing"
)

func TestCleanTextReplacement(t *testing.T) {
	s := "\uFFFD\uFFFD神州信息"
	got := cleanText(s)
	if strings.ContainsRune(got, '\uFFFD') {
		t.Fatalf("replacement rune remains: %q", got)
	}
	if got != "神州信息" {
		t.Fatalf("got=%q", got)
	}
}
