package main

import (
	"os"
	"strings"
	"testing"
)

func TestAdminRefactorNavigation(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`var VIEWS=['overview','users','market','eligibility','trading','reports','ai','operations','audit','system'];`,
		`reports:[{id:'overview',label:'全站汇总'},{id:'user',label:'用户报表'},{id:'trades',label:'全部成交'},{id:'daily',label:'复盘'}],`,
		`reports:['报表中心','全站投资报表、单用户投资报表、全用户成交记录与复盘；支持筛选、对比与 CSV 导出。']`,
		`id="view-reports"`, `data-view="reports"`,
		`overview:[{id:'legacy',label:'运营总览'}],`,
		`users:[{id:'serverlist',label:'用户列表'}],`,
		`market:[{id:'cockpit',label:'市场驾驶舱'},{id:'all',label:'全市场浏览'},{id:'stocks',label:'股票池治理'},{id:'quality',label:'数据质量与来源'},{id:'news',label:'资讯来源'}],`,
		`operations:[{id:'legacy',label:'结算与同步'},{id:'review',label:'榜单与复核'},{id:'jobs',label:'任务中心'},{id:'backups',label:'备份管理'}],`,
		`audit:[{id:'auditv2',label:'操作审计'},{id:'logs',label:'系统日志'},{id:'security',label:'登录与会话'}],`,
		`system:[{id:'legacy',label:'系统状态'},{id:'config',label:'配置中心'},{id:'alerts',label:'告警中心'}]`,
		`if(v==='sources'){if(t==='news'||t==='manage')return ['market','news'];return ['market','quality']}`,
		`if(v==='rankings')return ['operations','review'];`,
		`if(v==='users'&&(t==='legacy'||t==='user360'))return ['users','serverlist'];`,
		`if(v==='system'&&t==='versions')return ['system','config'];`,
		`if(v==='system'&&t==='diagnostics')return ['system','legacy'];`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端新导航缺少 %q", want)
		}
	}
	for _, unwanted := range []string{
		`data-view="sources"`, `data-view="rankings"`,
		`function loadDashboard()`, `function loadMarket()`, `function loadAudit()`, `function loadRankings()`,
		`/api/admin/ops/ai`, `/api/admin/ops/trading`, `/api/admin/ops/rankings`, `/api/admin/ops/audit`,
		`/api/admin/users`, `data-tab=user360`, `data-tab=versions`, `data-tab=diagnostics`,
	} {
		if strings.Contains(html, unwanted) {
			t.Fatalf("管理端仍包含已清理内容 %q", unwanted)
		}
	}
}

func TestAdminConfigExposesEffectiveFields(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`p:'advice.enabled'`, `p:'advice.preopen_enabled'`,
		`p:'llm.allow_user_override'`, `p:'notify.enabled'`, `p:'notify.schedule'`,
		`p:'web_search.provider'`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("配置中心缺少实际生效配置 %q", want)
		}
	}
	for _, unwanted := range []string{
		`p:'llm.fallback_to_rules'`, `p:'ai.top_n'`, `p:'ai.buy_score'`, `p:'ai.sell_score'`,
	} {
		if strings.Contains(html, unwanted) {
			t.Fatalf("配置中心仍包含无运行作用或仅实验配置 %q", unwanted)
		}
	}
}

func TestAdminSourceNoOpControlsRemoved(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, unwanted := range []string{
		`id="srcFWeight"`, `id="srcFQuota"`, `id="srcFAccessTier"`, `id="srcFUnitCost"`, `id="srcFBillingNote"`,
	} {
		if strings.Contains(html, unwanted) {
			t.Fatalf("来源表单仍包含无效字段 %q", unwanted)
		}
	}
}

func TestAdminLegacyRoutesRemoved(t *testing.T) {
	raw, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	src := string(raw)
	for _, unwanted := range []string{
		`"/api/admin/stats"`, `"/api/admin/status"`, `"/api/admin/reset"`,
		`"/api/admin/ops/dashboard"`, `"/api/admin/ops/market"`, `"/api/admin/ops/ai"`,
		`"/api/admin/ops/trading"`, `"/api/admin/ops/rankings"`, `"/api/admin/ops/audit"`,
		`"/api/admin/deep-scan"`, `"/api/admin/audit"`, `"/api/admin/users"`, `"/api/risk/profiles"`,
		`"/api/auth/users"`, `"/api/config"`, `"/api/config/default"`, `"/api/audit"`,
		`"/api/notify/test"`, `"/api/notify/history"`, `"/api/backup"`, `"/api/status"`, `"/api/reset"`,
	} {
		if strings.Contains(src, unwanted) {
			t.Fatalf("main.go 仍注册或分发已删除路径 %q", unwanted)
		}
	}
}

func TestAdminMergedPagesUseModalsAndDrawers(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`id="user360Drawer"`, `id="user360Overlay"`, `function v46CloseUser360()`,
		`id="sysInfoModal"`, `function sysCfgOpenVersions()`, `function sysShowDiag()`,
		`async function v46DataQualityPanel(panel){`, `指标口径与刷新矩阵（只读）`,
		`策略评估：交易归因 / 影子组合（只读，点击展开）`,
		`/api/admin/v46/users/manage`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端合并页缺少 %q", want)
		}
	}
}
