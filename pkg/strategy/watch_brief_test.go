package strategy

import (
	"strings"
	"testing"
)

func TestPlanWatchBriefExcludesActedCandidates(t *testing.T) {
	p := &Plan{
		Params: Config{EnableT1Rotation: true},
		Candidates: []Candidate{
			{Code: "sh600000", Name: "浦发银行", Price: 9, Score: 60, Upside2Pct: 5, EV2: 0.06, RR2: 2.0, Entry: 8.9, EntryLow: 8.8},
			{Code: "sz002197", Name: "证通电子", Price: 10, Score: 35, Setup: "超跌反弹", Stop: 9.5, Target: 11, Upside2Pct: 39, EV2: -0.0014, RR2: 3.2, Entry: 9.85, EntryLow: 9.75, DayPos: 81},
		},
		Actions: []Action{{Code: "sh600000", Side: "buy"}},
	}
	brief := p.WatchBrief()
	if !strings.Contains(brief, "sz002197") {
		t.Fatalf("观察候选应包含未进入动作的 sz002197: %s", brief)
	}
	if strings.Contains(brief, "sh600000") {
		t.Fatalf("已进入草案动作的代码不应出现在观察候选: %s", brief)
	}
	if !strings.Contains(brief, "最多 1 只") {
		t.Fatalf("观察候选说明应写明最多 1 只: %s", brief)
	}
}

func TestPlanWatchBriefUsesWatchCandidatesWhenRankedEmpty(t *testing.T) {
	p := &Plan{
		Params: Config{EnableT1Rotation: true},
		WatchCandidates: []Candidate{{
			Code: "sz002197", Name: "证通电子", Price: 10, Score: 35, Stop: 9.5, Target: 11,
			Upside2Pct: 39, EV2: -0.0014, RR2: 3.2, Entry: 9.85, EntryLow: 9.75, DayPos: 81,
		}},
	}
	brief := p.WatchBrief()
	if !strings.Contains(brief, "sz002197") || !strings.Contains(brief, "观察候选") {
		t.Fatalf("正式候选为空时仍应输出熊市低吸观察候选: %s", brief)
	}
}