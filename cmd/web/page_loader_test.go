package main

import (
	"strings"
	"testing"
)

func TestPageLoaderInjectedIntoBothPages(t *testing.T) {
	cases := []struct {
		name string
		tpl  string
	}{
		{"玩家端", pageHTML},
		{"管理端", adminPageHTML},
	}
	for _, c := range cases {
		html := renderPageTemplate(c.tpl)
		for _, want := range []string{
			`#plMask`,     // 遮罩样式
			`plRetry`,     // 重试按钮
			`window.PL`,   // 对外 API
			`pl-boot`,     // 首屏隐藏类
			`PL.begin`,    // 切页时重新遮罩
			`attempt < 3`, // GET 三次重试
			`页面数据加载遮罩`,    // CSS 已注入
		} {
			if !strings.Contains(html, want) {
				t.Fatalf("%s 渲染结果缺少 %q", c.name, want)
			}
		}
		if strings.Contains(html, "{{PAGELOADER_JS}}") {
			t.Fatalf("%s 仍存在未替换的 {{PAGELOADER_JS}}", c.name)
		}
	}
}

func TestPlayerPageGatesEntryAndNavigation(t *testing.T) {
	html := renderPageTemplate(pageHTML)
	for _, want := range []string{
		`async function enter(){`,
		`if(window.PL)PL.end();`,
		`var PL_REMOTE_SCREENS = {market:1,news:1,ai:1,report:1};`,
		`function go(s){`,
		`PL.begin(!!PL_REMOTE_SCREENS[s])`,
		`if(window.PL)PL.reveal();`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("玩家端缺少 %q", want)
		}
	}
}

func TestAdminBootLoadsOnlyCurrentView(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	start := strings.Index(html, "async function bootConsole(){")
	end := strings.Index(html, "function refreshCurrent()")
	if start < 0 || end <= start {
		t.Fatal("管理端未找到 bootConsole/refreshCurrent")
	}
	boot := html[start:end]
	for _, forbidden := range []string{
		"await loadOverview()",
		"await loadUsers()",
		"await loadStatus()",
		"await loadConfig()",
	} {
		if strings.Contains(boot, forbidden) {
			t.Fatalf("管理端启动仍全量预加载：%q", forbidden)
		}
	}
	for _, want := range []string{
		"showView(v,true,true);",
		"refreshCurrent();",
	} {
		if !strings.Contains(boot, want) {
			t.Fatalf("管理端启动缺少按视图加载：%q", want)
		}
	}
}

func TestAdminPageGatesConsoleAndTabs(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`async function bootConsole(){`,
		`if(window.PL)PL.begin();`,
		`var PL_REMOTE_VIEWS={market:1};`,
		`function showView(v,skipRefresh,skipSave){if($('user360Drawer')&&$('user360Drawer').classList.contains('on'))v46CloseUser360();if(v==='sources')v='market';if(v==='rankings')v='operations';if(VIEWS.indexOf(v)<0)v='overview';if(window.PL)PL.begin(!!PL_REMOTE_VIEWS[v]);`,
		`function v46Tab(v,id,btn){`,
		`if(window.PL)PL.begin(!!PL_REMOTE_VIEWS[v]);`,
		`}finally{if(window.PL)PL.end()}`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端缺少 %q", want)
		}
	}
}
