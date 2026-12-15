package main

import (
	"strings"
	"testing"
	"time"
)

func TestPlayerRoutesExcludeLegacyExecute(t *testing.T) {
	src := loadRouteSource(t)
	blocks := reRouteBlock.FindAllStringSubmatch(src, -1)
	if len(blocks) != 2 {
		t.Fatalf("预期解析到 2 个端口白名单块，实际 %d", len(blocks))
	}
	if strings.Contains(blocks[0][1], `"/api/execute"`) {
		t.Fatal("/api/execute 不得注册在玩家端口")
	}
	if strings.Contains(src, `case "/api/execute":`) {
		t.Fatal("handlerFor 中不应再保留 /api/execute 分派")
	}
}

func TestCooldownLimiterPerUser(t *testing.T) {
	l := newCooldownLimiter()
	if !l.allow(1, time.Minute) {
		t.Fatal("first call should be allowed")
	}
	if l.allow(1, time.Minute) {
		t.Fatal("second call within cooldown should be rejected")
	}
	if !l.allow(2, time.Minute) {
		t.Fatal("other user must not be affected")
	}
	l.reset(1)
	if !l.allow(1, time.Minute) {
		t.Fatal("reset should clear cooldown")
	}
}

func TestCalcTodayPnl(t *testing.T) {
	cases := []struct {
		name                    string
		equity, prev, invested  float64
		netFlow                 float64
		wantPnl, wantPct, wantB float64
	}{
		{"有昨日快照并扣除当日入金", 110000, 100000, 90000, 5000, 5000, 5, 100000},
		{"有昨日快照并加回当日提现", 95000, 100000, 90000, -5000, 0, 0, 100000},
		{"首个交易日按累计投入", 105000, 0, 100000, 3000, 5000, 5, 100000},
		{"无任何基准", 0, 0, 0, 0, 0, 0, 0},
	}
	for _, tc := range cases {
		pnl, pct, base := calcTodayPnl(tc.equity, tc.prev, tc.invested, tc.netFlow)
		if pnl != tc.wantPnl || pct != tc.wantPct || base != tc.wantB {
			t.Errorf("%s: got pnl=%.2f pct=%.2f base=%.2f, want %.2f/%.2f/%.2f",
				tc.name, pnl, pct, base, tc.wantPnl, tc.wantPct, tc.wantB)
		}
	}
}

func TestDecisionTraceScrollingAndLiveAppend(t *testing.T) {
	for _, want := range []string{
		`.trace-scroll{max-height:clamp(560px,92vh,1120px);overflow-y:auto;`,
		`<div id="aiTabTraces" class="trace-scroll"></div>`,
		`function traceItemHtml(t){`,
		`data-trace-id="`,
		`function updateTracesLive(list){`,
		`host.insertAdjacentHTML('afterbegin', traceItemHtml(fresh[i]));`,
		`pollEvery('traces', 5000, function(){ if(S.screen === 'ai') return loadTraces(true); });`,
		`async function loadTraces(silent){`,
		`if(silent && sig === S.tracesSig) return;`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("AI 决策流水缺少滚动/自动追加实现：%q", want)
		}
	}
}

func TestHomePositionsAndRaceUseScrollContainers(t *testing.T) {
	for _, want := range []string{
		`.home-pos-table{max-height:clamp(260px,38vh,440px);overflow:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}`,
		`.home-rank-scroll{max-height:clamp(120px,18vh,220px);overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}`,
		`.home-task-list{display:grid;gap:2px;max-height:clamp(120px,24vh,240px);overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}`,
		`<div class="home-rank-list home-rank-scroll" id="homeRankList"></div>`,
		`var keepTop=host.scrollTop, keepLeft=host.scrollLeft;`,
		`var listTop=list.scrollTop;`,
		`var taskTop=tl.scrollTop;`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("首页持仓/天梯滚动容器缺少实现：%q", want)
		}
	}
	for _, forbidden := range []string{
		`ps.slice(0,6).forEach`,
		`rows.slice(0,3).map`,
		`另有 '+(ps.length-6)+' 只持仓`,
	} {
		if strings.Contains(pageHTML, forbidden) {
			t.Fatalf("首页内容仍被截断：%q", forbidden)
		}
	}
}

func TestHomePulseUsesCompactLayout(t *testing.T) {
	for _, want := range []string{
		`.home-pulse-grid{display:grid;grid-template-columns:minmax(0,1.35fr) minmax(180px,.55fr) minmax(180px,.6fr) minmax(220px,.72fr);gap:12px;align-items:stretch}`,
		`.home-index-card{display:flex;flex-direction:column;justify-content:center;padding:8px 9px;`,
		`.home-viz-card{border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.018);padding:8px 12px;`,
		`.home-breadth-body{width:100%;display:flex;align-items:center;justify-content:center;gap:12px}`,
		`<div class="home-breadth-body">`,
		`class="home-viz-host home-breadth-host" id="homeBreadth"`,
		`.home-pulse-stats .hp{display:flex;align-items:baseline;gap:5px;`,
		`{size:82,stroke:9,center:`,
		`var W=148,H=72,cx=74,cy=60,r=50;`,
	} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("今日市场脉搏缺少紧凑布局实现：%q", want)
		}
	}
}
