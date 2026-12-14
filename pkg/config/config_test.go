package config

import "testing"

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

func TestApplyRiskLevel(t *testing.T) {
	base := DefaultConfig()
	balanced := ApplyRiskLevel(base, "balanced")
	if balanced.AI.RiskScale != 1.0 {
		t.Fatalf("balanced scale=%v", balanced.AI.RiskScale)
	}
	cons := ApplyRiskLevel(base, "conservative")
	if cons.AI.RiskScale >= 1.0 || cons.AI.MinCandidateScore <= base.AI.MinCandidateScore {
		t.Fatalf("conservative not tighter: scale=%v score=%v", cons.AI.RiskScale, cons.AI.MinCandidateScore)
	}
	aggr := ApplyRiskLevel(base, "aggressive")
	if aggr.AI.RiskScale <= 1.0 || aggr.AI.MinCandidateScore >= base.AI.MinCandidateScore {
		t.Fatalf("aggressive not looser: scale=%v score=%v", aggr.AI.RiskScale, aggr.AI.MinCandidateScore)
	}
	if aggr.AI.TimeStopDays < base.AI.TimeStopDays || cons.AI.TimeStopDays > base.AI.TimeStopDays {
		t.Fatalf("time stop not adjusted: cons=%d aggr=%d", cons.AI.TimeStopDays, aggr.AI.TimeStopDays)
	}
}
