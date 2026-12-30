package strategy

import (
	"fmt"
	"strings"
	"testing"
)

func TestPlanBriefCandidateLimitExpanded(t *testing.T) {
	p := &Plan{Params: Config{EnableT1Rotation: true}}
	for i := 0; i < BriefCandidateLimit+3; i++ {
		code := fmt.Sprintf("sh%06d", 600000+i)
		p.Candidates = append(p.Candidates, Candidate{Code: code, Name: code, Price: 10, Score: 70 - float64(i)})
	}
	brief := p.Brief()
	if !strings.Contains(brief, "sh600019") {
		t.Fatalf("前 %d 只候选应进入 Brief", BriefCandidateLimit)
	}
	if strings.Contains(brief, "sh600020") {
		t.Fatalf("第 %d 只以后候选不应进入 Brief", BriefCandidateLimit+1)
	}
}

func TestPlanWatchBriefCandidateLimit(t *testing.T) {
	p := &Plan{Params: Config{EnableT1Rotation: true}}
	for i := 0; i < WatchCandidateLimit+2; i++ {
		code := fmt.Sprintf("sz%06d", 1+i)
		p.WatchCandidates = append(p.WatchCandidates, Candidate{Code: code, Name: code, Price: 10, Score: 50})
	}
	brief := p.WatchBrief()
	if !strings.Contains(brief, "sz000010") {
		t.Fatalf("前 %d 只观察候选应进入 WatchBrief", WatchCandidateLimit)
	}
	if strings.Contains(brief, "sz000011") {
		t.Fatalf("第 %d 只以后观察候选不应进入 WatchBrief", WatchCandidateLimit+1)
	}
}
