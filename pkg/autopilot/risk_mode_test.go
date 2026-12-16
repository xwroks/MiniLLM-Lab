package autopilot

import (
	"path/filepath"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/store"
)

func TestApplyRiskModeCapsStableMandate(t *testing.T) {
	base := DefaultMandate(7)
	base.MaxTotalWeight = 0.95
	base.MaxSingleWeight = 0.30
	base.MaxPositions = 9
	base.MaxDailyTrades = 9
	base.DailyLossLimitPct = 0.06
	base.StopLossPct = 0.12
	base.TakeProfitPct = 0.40

	for _, mode := range []string{config.RiskModeBalanced, config.RiskModeAggressive, ""} {
		got := ApplyRiskMode(base, mode)
		if got == nil || got.MaxTotalWeight != 0.95 || got.MaxSingleWeight != 0.30 || got.MaxPositions != 9 {
			t.Fatalf("模式 %q 不应改写授权: %+v", mode, got)
		}
	}
	stable := ApplyRiskMode(base, config.RiskModeConservative)
	if stable == nil {
		t.Fatal("稳重模式应返回授权副本")
	}
	if stable.MaxTotalWeight != stableMandateMaxTotalWeight || stable.MaxSingleWeight != stableMandateMaxSingleWeight ||
		stable.MaxPositions != stableMandateMaxPositions || stable.MaxDailyTrades != stableMandateMaxDailyTrades ||
		stable.DailyLossLimitPct != stableMandateDailyLossLimitPct || stable.StopLossPct != stableMandateStopLossPct ||
		stable.TakeProfitPct != stableMandateTakeProfitPct {
		t.Fatalf("稳重模式授权未收紧: %+v", stable)
	}
	if base.MaxTotalWeight != 0.95 {
		t.Fatal("ApplyRiskMode 不应修改调用方传入的原始授权")
	}
	// 用户手动设置得更保守时保留用户值，不再被“放宽”。
	tight := DefaultMandate(8)
	tight.MaxTotalWeight = 0.35
	tight.MaxSingleWeight = 0.10
	tight.MaxPositions = 3
	tight.MaxDailyTrades = 2
	tight.DailyLossLimitPct = 0.01
	tight.StopLossPct = 0.03
	tight.TakeProfitPct = 0.10
	got := ApplyRiskMode(tight, config.RiskModeConservative)
	if got.MaxTotalWeight != 0.35 || got.MaxSingleWeight != 0.10 || got.MaxPositions != 3 ||
		got.MaxDailyTrades != 2 || got.DailyLossLimitPct != 0.01 || got.StopLossPct != 0.03 || got.TakeProfitPct != 0.10 {
		t.Fatalf("稳重模式应保留更保守的手动参数: %+v", got)
	}
	if ApplyRiskMode(nil, config.RiskModeConservative) != nil {
		t.Fatal("nil 授权应返回 nil")
	}
}

func TestControllerMandateAppliesRiskModeCaps(t *testing.T) {
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "autopilot_risk.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	u, err := db.CreateUser("autopilot_risk_u", "h", "s", "风险模式用户", "a1", "member")
	if err != nil {
		t.Fatal(err)
	}
	// 直接写入一份较宽松的授权，模拟用户此前在平衡/风险模式下保存的配置。
	raw := DefaultMandate(u.ID)
	raw.MaxTotalWeight = 0.90
	raw.MaxSingleWeight = 0.25
	raw.MaxPositions = 9
	raw.MaxDailyTrades = 8
	raw.DailyLossLimitPct = 0.05
	if err := db.SaveMandate(u.ID, raw); err != nil {
		t.Fatal(err)
	}
	c := New(db)
	// 默认 balanced：原样返回。
	m, err := c.Mandate(u.ID)
	if err != nil || m == nil || m.MaxTotalWeight != 0.90 || m.MaxPositions != 9 {
		t.Fatalf("平衡模式不应改写授权: m=%+v err=%v", m, err)
	}
	if err := db.UpdateUserProfile(u.ID, u.Nickname, u.Avatar, config.RiskModeConservative); err != nil {
		t.Fatal(err)
	}
	m, err = c.Mandate(u.ID)
	if err != nil || m == nil {
		t.Fatalf("读取稳重模式授权失败: %v", err)
	}
	if m.MaxTotalWeight != 0.60 || m.MaxSingleWeight != 0.15 || m.MaxPositions != 6 ||
		m.MaxDailyTrades != 4 || m.DailyLossLimitPct != 0.02 {
		t.Fatalf("稳重模式生效授权未被收紧: %+v", m)
	}
	// 通过 SaveMandate 提交更宽松授权时也必须按稳重模式钳制后保存。
	req := DefaultMandate(u.ID)
	req.MaxTotalWeight = 0.95
	req.MaxSingleWeight = 0.30
	req.MaxPositions = 9
	req.DailyLossLimitPct = 0.06
	saved, err := c.SaveMandate(u.ID, req)
	if err != nil {
		t.Fatalf("SaveMandate: %v", err)
	}
	if saved.MaxTotalWeight != 0.60 || saved.MaxSingleWeight != 0.15 || saved.MaxPositions != 6 || saved.DailyLossLimitPct != 0.02 {
		t.Fatalf("SaveMandate 未按稳重模式钳制: %+v", saved)
	}
	stored, _ := db.LoadMandate(u.ID)
	if stored == nil || stored.MaxTotalWeight != 0.60 || stored.MaxPositions != 6 {
		t.Fatalf("落库授权未按稳重模式钳制: %+v", stored)
	}
}
