package order

import (
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
)

func TestSetConfigHotUpdatesGameAndMatcher(t *testing.T) {
	s := New(nil, nil, config.GameConfig{MaxPositions: 5, MaxSingleWeight: 0.20}, config.ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01})
	oldMatcher := s.matcher
	s.SetConfig(config.GameConfig{MaxPositions: 9, MaxSingleWeight: 0.15}, config.ExecutionConfig{SlippageBps: 12, MaxParticipationPct: 0.02})
	if s.game.MaxPositions != 9 || s.game.MaxSingleWeight != 0.15 {
		t.Fatalf("game 未热更新: %+v", s.game)
	}
	if s.matcher == oldMatcher {
		t.Fatal("matcher 未重建")
	}
}

func TestNewGateUsesLatestGameLimits(t *testing.T) {
	s := New(nil, nil, config.GameConfig{MaxPositions: 5, MaxSingleWeight: 0.20}, config.ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01})
	s.SetConfig(config.GameConfig{MaxPositions: 2, MaxSingleWeight: 0.20}, config.ExecutionConfig{SlippageBps: 5, MaxParticipationPct: 0.01})
	acct := &model.Account{Cash: 1_000_000, Positions: []model.Position{
		{Code: "sh600000", Shares: 100, CurrentPrice: 10},
		{Code: "sh600001", Shares: 100, CurrentPrice: 10},
	}}
	q := model.Stock{Code: "sh600002", Name: "测试", Price: 10, Amount: 1e9}
	n, reason := s.newGate(1).Check(acct, map[string]model.Stock{q.Code: q}, model.Decision{Code: q.Code, Action: "buy", Shares: 100}, nil)
	if n != 0 || reason != "持仓已达上限2只" {
		t.Fatalf("新配置未生效: n=%d reason=%q", n, reason)
	}
}
