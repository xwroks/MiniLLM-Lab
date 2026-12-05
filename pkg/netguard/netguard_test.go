package netguard

import (
	"bytes"
	"strings"
	"testing"
)

func TestValidateEndpointRejectsInternal(t *testing.T) {
	bad := []string{
		"http://127.0.0.1:8080",
		"http://localhost:11434/v1",
		"http://169.254.169.254/latest/meta-data",
		"http://10.0.0.8/v1",
		"http://192.168.1.2/v1",
		"file:///etc/passwd",
		"gopher://example.com",
	}
	for _, u := range bad {
		if err := ValidateEndpoint(u); err == nil {
			t.Fatalf("应当拒绝 %s", u)
		}
	}
	good := []string{"https://api.deepseek.com/v1", "http://example.com/v1"}
	for _, u := range good {
		if err := ValidateEndpoint(u); err != nil {
			t.Fatalf("应当允许 %s: %v", u, err)
		}
	}
}

func TestReadBodyLimit(t *testing.T) {
	b, err := ReadBody(strings.NewReader("hello"), 8)
	if err != nil || string(b) != "hello" {
		t.Fatalf("b=%q err=%v", b, err)
	}
	if _, err := ReadBody(bytes.NewReader(make([]byte, 9)), 8); err == nil {
		t.Fatal("超限响应应报错")
	}
}
