package main

import (
	"strings"
	"testing"
)

// 管理端刷新回归：legacy 子页刷新必须触发数据加载，刷新按钮必须刷新当前子页。
func TestAdminRefreshLoadsActiveTab(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`function loadLegacyView(v){`,
		`if(v==='overview')loadOverview();`,
		`else if(v==='trading')loadTrading();`,
		`else if(v==='ai')loadAI();`,
		`else if(v==='system')sysLoadOverview();`,
		`function v46ResolveRoute(v,t){`,
		`if(v==='sources'){if(t==='news'||t==='manage')return ['market','news'];return ['market','quality']}`,
		`if(v==='rankings')return ['operations','review'];`,
		`if(id==='legacy'){legacy.style.display='block';panel.classList.remove('on');panel.innerHTML='';loadLegacyView(v);return}`,
		`function refreshCurrent(){var v=state.view;if(v==='eligibility'){eligTab(state.eligTab||'policy');return}var btn=v46CurrentTab(v);if(!btn)return;v46Tab(v,btn.getAttribute('data-tab'),btn)}`,
		`if(v==='eligibility'&&(wantTab==='policy'||wantTab==='users'||wantTab==='events'))state.eligTab=wantTab;`,
		`v46SetUrl('eligibility',state.eligTab);`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端刷新逻辑缺少 %q", want)
		}
	}
}

func TestAdminTabLoadsAreGuardedAndAutoRefreshOnlyLegacy(t *testing.T) {
	html := renderPageTemplate(adminPageHTML)
	for _, want := range []string{
		`var seq=(v46State.loadSeq[v]||0)+1;v46State.loadSeq[v]=seq;`,
		`var guarded={get innerHTML(){return panel.innerHTML},set innerHTML(val){if((v46State.loadSeq[v]||0)===seq)panel.innerHTML=val}};`,
		`var b=v46CurrentTab('overview');if(b&&b.getAttribute('data-tab')!=='legacy')return;`,
		`showView(m[0],!!m[1]);`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("管理端刷新保护缺少 %q", want)
		}
	}
}
