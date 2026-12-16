package loop

import (
	"reflect"
	"strings"
	"testing"

	"aiguling/pkg/config"
	"aiguling/pkg/model"
	"aiguling/pkg/strategy"
)

func TestApplyRiskModeStrategy(t *testing.T) {
	base := strategy.DefaultConfig()

	balanced := base
	applyRiskModeStrategy(&balanced, config.RiskModeBalanced)
	if !reflect.DeepEqual(balanced, base) {
		t.Fatalf("平衡模式不应改写策略参数: %+v vs %+v", balanced, base)
	}

	stable := base
	applyRiskModeStrategy(&stable, config.RiskModeConservative)
	if stable.MaxPositions > 6 {
		t.Fatalf("稳重模式持仓上限=%d, want <=6", stable.MaxPositions)
	}
	if stable.MinCashPct < 0.10 || stable.MaxATRPct > 0.06 || stable.MaxRet20 > 0.30 || stable.MinAmount < 1.5e8 {
		t.Fatalf("稳重模式选股/现金约束未收紧: %+v", stable)
	}
	if stable.ATRStopMult >= base.ATRStopMult || stable.ATRTrailMult >= base.ATRTrailMult {
		t.Fatalf("稳重模式止损未收紧: base=%v/%v stable=%v/%v", base.ATRStopMult, base.ATRTrailMult, stable.ATRStopMult, stable.ATRTrailMult)
	}
	if stable.MaxSectorCount > 2 || stable.MaxSectorWeight > 0.28 || stable.MaxPortfolioHeat > 0.06 {
		t.Fatalf("稳重模式行业/组合风险未收紧: %+v", stable)
	}

	risk := base
	applyRiskModeStrategy(&risk, config.RiskModeAggressive)
	if risk.MaxATRPct < 0.12 || risk.MaxRet20 < 0.65 || risk.MinAmount > 5e7 {
		t.Fatalf("风险模式未放宽波动/涨幅/流动性门槛: %+v", risk)
	}
	if risk.ATRStopMult <= base.ATRStopMult || risk.ATRTrailMult <= base.ATRTrailMult {
		t.Fatalf("风险模式止损应更宽: base=%v/%v risk=%v/%v", base.ATRStopMult, base.ATRTrailMult, risk.ATRStopMult, risk.ATRTrailMult)
	}
}

func TestStableModeBlockReason(t *testing.T) {
	info := func(code string) model.RiskInfo {
		switch code {
		case "sh600519":
			return model.RiskInfo{Name: "贵州茅台", PE: 22, TotalCap: 2e12, OK: true}
		case "sz000001":
			return model.RiskInfo{Name: "平安银行", PE: 5, TotalCap: 2e11, OK: true}
		case "sh600001":
			return model.RiskInfo{Name: "ST示例", OK: true}
		case "sh600002":
			return model.RiskInfo{Name: "高估示例", PE: 88, TotalCap: 2e11, OK: true}
		case "sh600003":
			return model.RiskInfo{Name: "亏损示例", PE: -12, TotalCap: 2e11, OK: true}
		case "sh600004":
			return model.RiskInfo{Name: "小盘示例", PE: 20, TotalCap: 2e9, OK: true}
		}
		return model.RiskInfo{OK: false}
	}
	cases := []struct {
		name        string
		mode        string
		code        string
		quotedName  string
		wantBlocked bool
	}{
		{"主板稳健标的允许", config.RiskModeConservative, "sh600519", "贵州茅台", false},
		{"主板银行允许", config.RiskModeConservative, "sz000001", "平安银行", false},
		{"ST名称排除", config.RiskModeConservative, "sh600000", "ST风险", true},
		{"星ST名称排除", config.RiskModeConservative, "sh600000", "*ST风险", true},
		{"快照名称ST排除", config.RiskModeConservative, "sh600001", "正常名", true},
		{"创业板排除", config.RiskModeConservative, "sz300750", "宁德时代", true},
		{"科创板排除", config.RiskModeConservative, "sh688981", "中芯国际", true},
		{"北交所排除", config.RiskModeConservative, "bj430047", "诺思兰德", true},
		{"ETF允许", config.RiskModeConservative, "sh510300", "沪深300ETF", false},
		{"高估值排除", config.RiskModeConservative, "sh600002", "高估示例", true},
		{"亏损排除", config.RiskModeConservative, "sh600003", "亏损示例", true},
		{"小市值排除", config.RiskModeConservative, "sh600004", "小盘示例", true},
		{"无画像时按未知放行", config.RiskModeConservative, "sh600005", "未知示例", false},
		{"平衡模式不额外过滤", config.RiskModeBalanced, "sh600000", "ST风险", false},
		{"风险模式不额外过滤", config.RiskModeAggressive, "sz300750", "宁德时代", false},
	}
	for _, tc := range cases {
		got := stableModeBlockReason(tc.mode, tc.code, tc.quotedName, info) != ""
		if got != tc.wantBlocked {
			t.Errorf("%s: blocked=%v want %v reason=%q", tc.name, got, tc.wantBlocked,
				stableModeBlockReason(tc.mode, tc.code, tc.quotedName, info))
		}
	}
}

func TestProviderUniverseStableFilterAndLoopBuyFilter(t *testing.T) {
	riskInfo := func(code string) model.RiskInfo {
		switch code {
		case "sh600036":
			return model.RiskInfo{Name: "招商银行", PE: 6, TotalCap: 1e12, OK: true}
		case "sh600000":
			return model.RiskInfo{Name: "ST示例", PE: 10, TotalCap: 1e11, OK: true}
		case "sz300750":
			return model.RiskInfo{Name: "宁德时代", PE: 25, TotalCap: 1e12, OK: true}
		case "sh688981":
			return model.RiskInfo{Name: "中芯国际", PE: 60, TotalCap: 5e11, OK: true}
		case "sh600002":
			return model.RiskInfo{Name: "高估示例", PE: 80, TotalCap: 2e11, OK: true}
		default:
			return model.RiskInfo{Name: "普通主板", PE: 15, TotalCap: 2e11, OK: true}
		}
	}
	pool := []string{"sh600036", "sh600000", "sz300750", "sh688981", "sh600002", "sz000001"}
	p := &provider{
		cfg:      config.DefaultConfig(),
		universe: func() []string { return pool },
		riskInfo: riskInfo,
	}
	p.SetRiskMode(config.RiskModeConservative)
	got := p.Universe()
	if want := []string{"sh600036", "sz000001"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("稳重模式候选池=%v, want %v", got, want)
	}
	p.SetRiskMode(config.RiskModeBalanced)
	if got := p.Universe(); len(got) != len(pool) {
		t.Fatalf("平衡模式候选池不应被稳定模式规则过滤: %v", got)
	}

	l := &Loop{prov: p}
	l.SetRiskMode(config.RiskModeConservative)
	quotes := map[string]model.Stock{
		"sh600036": {Code: "sh600036", Name: "招商银行"},
		"sz300750": {Code: "sz300750", Name: "宁德时代"},
		"sh600000": {Code: "sh600000", Name: "ST示例"},
	}
	in := []model.Decision{
		{Code: "sz300750", Name: "宁德时代", Action: "buy"},
		{Code: "sh600036", Name: "招商银行", Action: "buy"},
		{Code: "sh600000", Name: "ST示例", Action: "sell"},
	}
	passed, rejected := l.filterStableBuys(quotes, in)
	if len(passed) != 2 || len(rejected) != 1 || rejected[0].Code != "sz300750" {
		t.Fatalf("稳重模式买入过滤错误: passed=%v rejected=%v", passed, rejected)
	}
	if !strings.Contains(rejected[0].Reason, "创业板") {
		t.Fatalf("拒绝原因应说明高风险板块: %q", rejected[0].Reason)
	}
	for _, d := range passed {
		if d.Action == "sell" && d.Code != "sh600000" {
			t.Fatalf("卖出决策不应被稳定模式过滤: %+v", d)
		}
	}
	// 平衡模式下同一批买入不再被稳定模式规则拦截。
	l.SetRiskMode(config.RiskModeBalanced)
	passed, rejected = l.filterStableBuys(quotes, in)
	if len(passed) != len(in) || len(rejected) != 0 {
		t.Fatalf("平衡模式不应追加稳定过滤: passed=%v rejected=%v", passed, rejected)
	}
}
