package advice

import (
	"testing"
	"time"
)

func TestPreviewGate(t *testing.T) {
	s := &Service{previewed: map[int64]time.Time{}}
	if err := s.RequirePreview(1); err == nil {
		t.Fatal("未预览时应拒绝成交")
	}
	s.MarkPreview(1)
	if err := s.RequirePreview(1); err != nil {
		t.Fatalf("预览后应允许成交: %v", err)
	}
	s.ConsumePreview(1)
	if err := s.RequirePreview(1); err == nil {
		t.Fatal("预览凭证应一次性消费")
	}
	s.MarkPreview(2)
	s.mu.Lock()
	s.previewed[2] = time.Now().Add(-6 * time.Minute)
	s.mu.Unlock()
	if err := s.RequirePreview(2); err == nil {
		t.Fatal("超过 5 分钟的预览应失效")
	}
}
