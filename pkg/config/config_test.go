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
