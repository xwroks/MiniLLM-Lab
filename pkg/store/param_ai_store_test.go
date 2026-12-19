package store

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/model"
)

func TestParamAIDecisionStoreRoundTrip(t *testing.T) {
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "param_ai.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("param_ai_owner", "h", "s", "参数AI用户", "a0", "member")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := db.LoadParamAIDecision(u.ID); err != nil || got != nil {
		t.Fatalf("无记录应返回 nil,nil: %v %+v", err, got)
	}
	dc := &model.ParamAIDecision{
		UserID: u.ID, Enabled: true, LastAnalyzedDay: "2026-12-18",
		LastAnalyzedAt: "2026-12-18T08:15:03+08:00", Status: "need_change",
		Source: "llm", Model: "test-model", Summary: "建议降低仓位",
		Reasons: []string{"弱市"}, Changes: []model.ParamAIChange{{Field: "max_total_weight", Label: "最大总仓位", Current: 0.8, Suggested: 0.65, CurrentText: "80%", SuggestedText: "65%", Direction: "down", Reason: "控制回撤"}},
		Suggested:      &model.Mandate{UserID: u.ID, MaxTotalWeight: 0.65, MaxSingleWeight: 0.15, MaxPositions: 5, MaxDailyTrades: 4, DailyLossLimitPct: 0.02, LLMFallback: "rules", ExcludeST: true},
		Metrics:        map[string]any{"facts": map[string]any{"market_state": "bear"}},
		CurrentVersion: 2, AppliedVersion: 0,
	}
	if err := db.SaveParamAIDecision(dc); err != nil {
		t.Fatal(err)
	}
	got, err := db.LoadParamAIDecision(u.ID)
	if err != nil || got == nil {
		t.Fatalf("读取失败: %v", err)
	}
	if !got.Enabled || got.Status != "need_change" || got.Source != "llm" || got.Summary != "建议降低仓位" {
		t.Fatalf("字段不一致: %+v", got)
	}
	if len(got.Changes) != 1 || got.Changes[0].Field != "max_total_weight" || got.Changes[0].SuggestedText != "65%" {
		t.Fatalf("变化列表不一致: %+v", got.Changes)
	}
	if got.Suggested == nil || got.Suggested.MaxTotalWeight != 0.65 || got.CurrentVersion != 2 {
		t.Fatalf("建议参数不一致: %+v", got)
	}
	if len(got.Reasons) != 1 || got.Reasons[0] != "弱市" || got.Metrics == nil {
		t.Fatalf("依据/指标不一致: %+v", got)
	}
	// 再次保存覆盖（模拟仅切换开关）。
	got.Enabled = false
	if err := db.SaveParamAIDecision(got); err != nil {
		t.Fatal(err)
	}
	again, _ := db.LoadParamAIDecision(u.ID)
	if again.Enabled {
		t.Fatal("enabled 未更新")
	}
}
