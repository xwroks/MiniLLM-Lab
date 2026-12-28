package loop

import (
	"strings"
	"testing"

	"aiguling/pkg/model"
)

// W1-07：portfolio_note 与 decisions 一致性校验。
// 现场事故复现：note 称“decisions 仅含新泉股份提前退出”，却同时输出五粮液 sell。
func TestMergeStrategyReviewPortfolioNoteExclusiveMismatch(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sz000858", Name: "五粮液", Shares: 100, CurrentPrice: 120},
		{Code: "sh603179", Name: "新泉股份", Shares: 100, CurrentPrice: 40},
	}}
	review := []model.Decision{
		{Code: "sz000858", Name: "五粮液", Action: "sell", Confidence: 0.70, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh603179", Name: "新泉股份", Action: "sell", Confidence: 0.72, Reason: "公告业绩预亏，建议提前退出"},
	}
	note := "decisions 仅含新泉股份提前退出"
	got, rejects := mergeStrategyReviewAudit(acct, nil, review, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, note)
	if len(got) != 1 || got[0].Code != "sh603179" {
		t.Fatalf("应只保留 note 中列明的新泉股份, got %+v", got)
	}
	found := false
	for _, r := range rejects {
		if r.Code == "sz000858" && strings.Contains(r.Reason, "portfolio_note_exclusive_mismatch") {
			found = true
		}
	}
	if !found {
		t.Fatalf("五粮液 sell 应记录 portfolio_note_exclusive_mismatch 拒绝明细, got %+v", rejects)
	}
}

func TestMergeStrategyReviewPortfolioNoteNoExitRejectsAllSells(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Name: "浦发银行", Shares: 1000, CurrentPrice: 10},
	}}
	review := []model.Decision{
		{Code: "sh600001", Name: "浦发银行", Action: "sell", Confidence: 0.8, Reason: "跌破MA10，建议提前退出"},
	}
	got, rejects := mergeStrategyReviewAudit(acct, nil, review, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 2}, "本轮无卖出，继续持有")
	if len(got) != 0 {
		t.Fatalf("note 声明无卖出时 sell 应全部拒绝, got %+v", got)
	}
	if len(rejects) != 1 || !strings.Contains(rejects[0].Reason, "portfolio_note_no_exit") {
		t.Fatalf("应记录 portfolio_note_no_exit 拒绝明细, got %+v", rejects)
	}
}

func TestMergeStrategyReviewAuditRecordsGuardAndCapRejects(t *testing.T) {
	acct := &model.Account{Positions: []model.Position{
		{Code: "sh600001", Shares: 1000, CurrentPrice: 10},
		{Code: "sh600002", Shares: 1000, CurrentPrice: 10},
		{Code: "sh600003", Shares: 1000, CurrentPrice: 10},
	}}
	review := []model.Decision{
		{Code: "sh600001", Action: "sell", Confidence: 0.1, Reason: "暂不提前退出"},
		{Code: "sh600002", Action: "sell", Confidence: 0.72, Reason: "跌破MA10，建议提前退出"},
		{Code: "sh600003", Action: "sell", Confidence: 0.80, Reason: "公告业绩预亏，建议提前退出"},
	}
	got, rejects := mergeStrategyReviewAudit(acct, nil, review, reviewLimits{MinSellConfidence: 0.5, MaxExtraExits: 1}, "")
	if len(got) != 1 || got[0].Code != "sh600003" {
		t.Fatalf("上限 1 应按置信度保留 sh600003, got %+v", got)
	}
	reasons := map[string]string{}
	for _, r := range rejects {
		reasons[r.Code] = r.Reason
	}
	if reasons["sh600001"] == "" || !strings.Contains(reasons["sh600001"], "confidence<0.50") {
		t.Fatalf("sh600001 应记录低置信度拒绝: %+v", reasons)
	}
	if !strings.Contains(reasons["sh600002"], "over_cap=1") {
		t.Fatalf("sh600002 应记录 over_cap 拒绝: %+v", reasons)
	}
}
