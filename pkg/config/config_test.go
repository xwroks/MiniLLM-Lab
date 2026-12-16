package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestConfigCloneDeepCopiesSlices(t *testing.T) {
	orig := DefaultConfig()
	orig.Pool = []string{"sh600000"}
	orig.Watchlist = []string{"sz000001"}
	orig.Auth.Accounts = []Account{{Username: "admin", Password: "p1", Role: "admin", Enabled: true}}
	orig.WebSearch.TrustedDomains = []string{"example.com"}

	clone := orig.Clone()
	clone.Pool[0] = "sh600001"
	clone.Watchlist[0] = "sz000002"
	clone.Auth.Accounts[0].Password = "changed"
	clone.WebSearch.TrustedDomains[0] = "evil.example"

	if orig.Pool[0] != "sh600000" || orig.Watchlist[0] != "sz000001" {
		t.Fatal("Clone 未深拷贝配置切片")
	}
	if orig.Auth.Accounts[0].Password != "p1" {
		t.Fatal("Clone 未深拷贝 Auth.Accounts")
	}
	if orig.WebSearch.TrustedDomains[0] != "example.com" {
		t.Fatal("Clone 未深拷贝 TrustedDomains")
	}
}

func TestDefaultConfigHasNoDefaultPassword(t *testing.T) {
	if DefaultConfig().Auth.Password != "" {
		t.Fatal("默认配置不得内置管理员口令")
	}
}

func TestDefaultConfigHasNoLLMConfig(t *testing.T) {
	if got := DefaultConfig().LLM; !reflect.DeepEqual(got, LLMConfig{}) {
		t.Fatalf("默认配置不得内置任何大模型配置: %+v", got)
	}
}

func TestLoadDoesNotInjectLLMDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"llm":{"enabled":false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.LLM, LLMConfig{}) {
		t.Fatalf("加载旧配置不得补齐 LLM 默认值: %+v", c.LLM)
	}
}

func TestLLMConfigOnlyFromSavedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	base := DefaultConfig()
	base.LLM = LLMConfig{
		Enabled: true, Provider: "anthropic", BaseURL: "https://llm.example/v1",
		APIKey: "saved-key", ModelDeep: "saved-model", TimeoutSec: 45,
		DailyBudgetUSD: 3.5, Priority: "llm_first", EvolveEnabled: true, EvolveTime: "14:35",
		AllowUserOverride: true, MaxToolRounds: 7, BudgetSeconds: 75, Retry: 2,
		CircuitBreakFails: 4, CircuitBreakMin: 12,
	}
	if err := Save(path, base); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.LLM, base.LLM) {
		t.Fatalf("LLM 配置未能从配置文件完整回读: got=%+v want=%+v", got.LLM, base.LLM)
	}
}

func TestApplyRiskLevel(t *testing.T) {
	base := DefaultConfig()
	balanced := ApplyRiskLevel(base, "balanced")
	if balanced.AI.RiskScale != 1.0 {
		t.Fatalf("balanced scale=%v", balanced.AI.RiskScale)
	}
	cons := ApplyRiskLevel(base, "conservative")
	if cons.AI.RiskScale >= 1.0 {
		t.Fatalf("conservative scale=%v", cons.AI.RiskScale)
	}
	aggr := ApplyRiskLevel(base, "aggressive")
	if aggr.AI.RiskScale <= 1.0 {
		t.Fatalf("aggressive scale=%v", aggr.AI.RiskScale)
	}
	// 评分门槛与时间止损改由 strategy.ApplyRiskMode 在插件 Apply 之后统一应用，
	// ApplyRiskLevel 不再直接改动它们，避免被插件覆盖或重复调整。
	if cons.AI.MinCandidateScore != base.AI.MinCandidateScore || cons.AI.TimeStopDays != base.AI.TimeStopDays ||
		aggr.AI.MinCandidateScore != base.AI.MinCandidateScore || aggr.AI.TimeStopDays != base.AI.TimeStopDays {
		t.Fatalf("ApplyRiskLevel 不应直接调整评分/时间止损: cons=%+v aggr=%+v base=%+v", cons.AI, aggr.AI, base.AI)
	}
}

func TestRiskProfileModes(t *testing.T) {
	risk := RiskProfileFor("aggressive")
	if risk.Label != "风险模式" || risk.Tier != 1 || risk.StableFilter {
		t.Fatalf("风险模式画像错误: %+v", risk)
	}
	if risk.RiskScale != 1.15 || risk.MaxATRPct <= 0.10 || risk.MinAmount >= 8e7 {
		t.Fatalf("风险模式应放宽风险预算与选股波动/流动性: %+v", risk)
	}
	balanced := RiskProfileFor("balanced")
	if balanced.Label != "平衡模式" || balanced.Tier != 0 || balanced.StableFilter {
		t.Fatalf("平衡模式画像错误: %+v", balanced)
	}
	if RiskProfileFor("").Key != RiskModeBalanced || NormalizeRiskLevel("unknown") != RiskModeBalanced {
		t.Fatal("未知风险模式应回退平衡模式")
	}
	stable := RiskProfileFor("conservative")
	if stable.Label != "稳重模式" || stable.Tier != -1 || !stable.StableFilter {
		t.Fatalf("稳重模式画像错误: %+v", stable)
	}
	if stable.MaxPositions <= 0 || stable.MaxPositions >= 10 || stable.MinCashPct < 0.10 ||
		stable.MaxATRPct >= 0.10 || stable.MaxRet20 >= 0.55 || stable.MinAmount <= 8e7 {
		t.Fatalf("稳重模式应更严格: %+v", stable)
	}
	if stable.MaxPE <= 0 || stable.MinTotalCap <= 0 {
		t.Fatalf("稳重模式缺少估值/市值过滤参数: %+v", stable)
	}
	if NormalizeRiskLevel(" AGGRESSIVE ") != RiskModeAggressive || NormalizeRiskLevel("Conservative") != RiskModeConservative {
		t.Fatal("风险模式解析应忽略大小写与空白")
	}
}
