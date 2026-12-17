package main

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestUIPagesUseSharedUIKit(t *testing.T) {
	for name, html := range map[string]string{"player": pageHTML, "admin": adminPageHTML} {
		if !strings.Contains(html, "{{UIKIT_CSS}}") {
			t.Fatalf("%s page does not include {{UIKIT_CSS}}", name)
		}
		if !strings.Contains(html, "{{UIKIT_JS}}") {
			t.Fatalf("%s page does not include {{UIKIT_JS}}", name)
		}
		if !strings.Contains(html, "<script>{{UIKIT_JS}}</script>") {
			t.Fatalf("%s page must wrap {{UIKIT_JS}} in a script tag", name)
		}
		rendered := renderPageTemplate(html)
		if strings.Contains(rendered, "{{UIKIT_CSS}}") || strings.Contains(rendered, "{{UIKIT_JS}}") || strings.Contains(rendered, "{{VERSION}}") {
			t.Fatalf("%s page template placeholders were not rendered", name)
		}
		if !strings.Contains(rendered, "AI股灵 UI Kit v1") {
			t.Fatalf("%s page does not render the shared UI kit", name)
		}
	}
	for _, required := range []string{
		"--ui-control-h:36px",
		"input[type=\"checkbox\"]",
		".btn.mini",
		".modal-actions button",
		".seg",
		"cursor:pointer",
		".field label",
		".ellipsis",
		"text-overflow:ellipsis",
	} {
		if !strings.Contains(uiKitCSS, required) {
			t.Fatalf("uiKitCSS missing %q", required)
		}
	}
	for _, required := range []string{
		"naturalWidths",
		"MutationObserver",
		"maxCol",
		"data-autofit",
		"text-overflow",
		"fitGrids",
		"chooseGridCols",
		"data-fit-cols",
		"sortHeaderInfo",
		"numericLike",
		"isNumericColumn",
		"prepareSortable",
		"toggleSort",
		"applySort",
		"aria-sort",
		"sessionStorage",
		"window.uiStockSuggestClose = hide;",
	} {
		if !strings.Contains(uiKitJS, required) {
			t.Fatalf("uiKitJS missing %q", required)
		}
	}
	for _, required := range []string{
		"th.ui-sortable",
		"data-sort-dir",
		"cursor:pointer",
	} {
		if !strings.Contains(uiKitCSS, required) {
			t.Fatalf("uiKitCSS missing sortable header rule %q", required)
		}
	}
	if !strings.Contains(uiKitJS, "scheduled = false; prepareSortable(); fitGrids(); fitAll();") {
		t.Fatal("uiKitJS schedule must prepare sortable tables before fitting")
	}
}

func TestUIPagesUseUnifiedControlClasses(t *testing.T) {
	inputRe := regexp.MustCompile(`(?i)<input\b[^>]*>`)
	selectRe := regexp.MustCompile(`(?i)<select\b[^>]*>`)
	textareaRe := regexp.MustCompile(`(?i)<textarea\b[^>]*>`)
	for name, html := range map[string]string{"player": pageHTML, "admin": adminPageHTML} {
		for _, tag := range inputRe.FindAllString(html, -1) {
			typ := ""
			if m := regexp.MustCompile(`(?i)type="([^"]*)"`).FindStringSubmatch(tag); len(m) == 2 {
				typ = strings.ToLower(m[1])
			}
			switch typ {
			case "checkbox":
				if !strings.Contains(tag, "ui-check") {
					t.Errorf("%s checkbox missing ui-check: %s", name, tag)
				}
			case "radio", "hidden", "range", "file", "color":
				continue
			default:
				if !regexp.MustCompile(`(?i)class="[^"]*\binput\b`).MatchString(tag) {
					t.Errorf("%s input missing .input: %s", name, tag)
				}
			}
		}
		for _, tag := range selectRe.FindAllString(html, -1) {
			if !regexp.MustCompile(`(?i)class="[^"]*\binput\b`).MatchString(tag) {
				t.Errorf("%s select missing .input: %s", name, tag)
			}
		}
		for _, tag := range textareaRe.FindAllString(html, -1) {
			if !regexp.MustCompile(`(?i)class="[^"]*\binput\b`).MatchString(tag) {
				t.Errorf("%s textarea missing .input: %s", name, tag)
			}
		}
	}
}

func TestTaskXpBadgeDoesNotReuseProgressBarClass(t *testing.T) {
	if !strings.Contains(pageHTML, ".task-row .task-xp{") ||
		!strings.Contains(pageHTML, "height:auto") ||
		!strings.Contains(pageHTML, "overflow:visible") {
		t.Fatal("task XP badge must use dedicated .task-xp styles without progress-bar height/clipping")
	}
	if strings.Contains(pageHTML, `<div class="xp">+`) {
		t.Fatal("task XP badge must not reuse global .xp progress-bar class")
	}
}

func TestMarketPageSizeControlNotClipped(t *testing.T) {
	if !strings.Contains(marketCSS, ".mkt-filter select.mkt-size{width:108px;min-width:108px") ||
		!strings.Contains(marketCSS, "padding-right:26px") {
		t.Fatal("market page-size select must reserve enough width for '100 条/页'")
	}
	if !strings.Contains(marketCSS, ".mkt-filter .mkt-reset{flex:none;min-width:52px;white-space:nowrap}") {
		t.Fatal("market reset button must not shrink or clip its label")
	}
	if !strings.Contains(marketHTML, `<option value="100">100 条/页</option>`) {
		t.Fatal("market page-size label must show the unit explicitly")
	}
}

func TestMarketManualLookupAndTitle(t *testing.T) {
	if !strings.Contains(marketHTML, `<h2>股市实时行情面板</h2>`) {
		t.Fatal("market page title must be 股市实时行情面板")
	}
	if !strings.Contains(marketHTML, `class="mkt-lookup"`) ||
		!strings.Contains(marketHTML, `id="mktLookupSearch"`) ||
		!strings.Contains(marketHTML, `data-stock-submit="marketLookupSubmit"`) ||
		!strings.Contains(marketHTML, `>查询</button>`) {
		t.Fatal("market page must expose a dedicated all-stock lookup module with query button")
	}
	if !strings.Contains(marketHTML, `id="mktLookupTable"`) ||
		!strings.Contains(marketHTML, `id="mktLookupPager"`) {
		t.Fatal("all-stock lookup must use its own result table and pager")
	}
	if !strings.Contains(marketJS, `function marketLookupSubmit()`) ||
		!strings.Contains(marketJS, `function marketRenderLookupRows(`) ||
		!strings.Contains(marketCSS, `.mkt-lookup`) {
		t.Fatal("market lookup handler, renderer or styles are missing")
	}
	if !strings.Contains(marketHTML, `data-stock-universe="all"`) ||
		!strings.Contains(marketJS, `p.push('universe=all')`) ||
		!strings.Contains(marketJS, `s.eligible !== false`) ||
		!strings.Contains(marketJS, `无资格`) {
		t.Fatal("all-stock lookup must query the full A-share universe and disable ineligible trading")
	}
	lookupPos := strings.Index(marketHTML, `class="card mkt-panel mkt-lookup-panel"`)
	rankPos := strings.Index(marketHTML, `<h3><span class="dot"></span>行情榜单</h3>`)
	if lookupPos < 0 || rankPos < 0 || lookupPos > rankPos {
		t.Fatal("all-stock lookup module must be placed before the market rank panel")
	}
	if !strings.Contains(marketCSS, `.mkt-main>.mkt-lookup-panel{order:2}`) ||
		!strings.Contains(marketCSS, `.mkt-main>.mkt-rank-panel{order:3}`) {
		t.Fatal("market panel visual order must keep lookup above rank")
	}
}

func TestMarketHotRankLimitIsConfigurable(t *testing.T) {
	if !strings.Contains(marketHTML, `id="mktHotLimit"`) ||
		!strings.Contains(marketHTML, `type="number"`) ||
		!strings.Contains(marketHTML, `max="200"`) {
		t.Fatal("market hot rank limit numeric input is missing")
	}
	if !strings.Contains(marketJS, `function marketHotLimitChange()`) ||
		!strings.Contains(marketJS, `function marketNormalizeHotLimit(`) ||
		!strings.Contains(marketJS, `mktState.hotLimit`) ||
		!strings.Contains(marketCSS, `.mkt-hot-size`) {
		t.Fatal("market hot rank limit handler or styles are missing")
	}
}

func TestNewsSectionInitialLimitFive(t *testing.T) {
	if !strings.Contains(pageHTML, "? 5 : total") {
		t.Fatal("news section cards must show five items before expansion")
	}
	if !strings.Contains(pageHTML, "newsExpand(") {
		t.Fatal("news section cards must keep the expand-remaining control")
	}
}

func TestHomeDashboardCommandDeck(t *testing.T) {
	for _, required := range []string{
		`id="homeSession"`,
		`id="homeIndex"`,
		`id="homeBreadth"`,
		`id="homeGauge"`,
		`id="homePulseStats"`,
		`id="homeAllocation"`,
		`id="homeOppList"`,
		`id="homeSectors"`,
		`id="homePos"`,
		`id="homeRaceTop"`,
		`id="homeCurveMetrics"`,
		`class="home-pulse-grid"`,
		`class="home-split"`,
		`function renderHomePulse()`,
		`function renderHomeAllocation(`,
		`function renderHomeSectors()`,
		`function renderHomeRace()`,
		`function renderHomeOpps()`,
		`function donutChart(`,
		`function gaugeChart(`,
		`var ov=pulse.overview||pulse;`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("home dashboard missing %q", required)
		}
	}
	if strings.Contains(pageHTML, `class="hero"`) {
		t.Fatal("old sparse home hero must not remain")
	}
	if !strings.Contains(pageHTML, ".home-opp-row{grid-template-columns:24px minmax(0,1fr) 65px 72px}") {
		t.Fatal("opportunity rows must keep a four-column compact layout on narrow screens")
	}
	if !strings.Contains(pageHTML, ".home-opp-action{display:none}") {
		t.Fatal("opportunity action badge must collapse on phone widths")
	}
	if !strings.Contains(pageHTML, ".screen.on.home-screen{display:flex;flex-direction:column}") {
		t.Fatal("home screen must override .screen.on display:block so cards stack in flex")
	}
	if !strings.Contains(pageHTML, "#s-home > .card,#s-home > .home-split{margin-bottom:var(--home-gap)}") {
		t.Fatal("home cards must use margin spacing for older Chromium without flex gap")
	}
}

func TestHomeSectorHeatShowsRicherIndustryData(t *testing.T) {
	for _, required := range []string{
		`id="homeSectorStats"`,
		`id="homeConcepts"`,
		`id="homeConceptMeta"`,
		`CONCEPT WIND / 概念风向`,
		`概念数据待同步`,
		`.home-sector-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:9px}`,
		`var top=sorted.slice(0,20);`,
		`var picked=top;`,
		`'<div class="st-sub"><span>成分 '`,
		`'<div class="st-leader"><span>'+logEsc(leaderText)`,
		`'<div class="st-flow"><span>成交 '`,
		`var rank=sorted.indexOf(x)+1;`,
		`var avgAmount=count>0?amount/count:0;`,
		`>超额 '+excessText`,
		`renderHomeConcepts()`,
		`api('/api/market/sectors?type=concept'`,
		`var top=arr.slice(0,12), bottom=arr.slice(-12).reverse();`,
		`.home-concept-strip{display:grid;grid-template-columns:repeat(auto-fit,minmax(188px,1fr));gap:6px;margin-top:6px}`,
		`.home-concept-card{padding:6px 8px;border:1px solid rgba(255,255,255,.08);border-radius:8px;background:rgba(255,255,255,.02);min-width:0}`,
		`'<div class="cc-sub"><span>'+(count>0?count+' 只成分':'成分 --')+'</span><span>成交 '`,
		`'<div class="cc-leader"><span>龙头 '+logEsc(leader||'--')`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("home sector heat missing %q", required)
		}
	}
	if strings.Contains(pageHTML, `id="homeSectorExtremes"`) {
		t.Fatal("home sector heat must only render the 12 hottest industries")
	}
}

func TestAdviceSummaryUsesTwoColumnsWithTenRowsCap(t *testing.T) {
	for _, required := range []string{
		`.advice-list{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 22px;align-items:start}`,
		`.advice-list.single{grid-template-columns:1fr}`,
		`.advice-col .advice-item:last-child{border-bottom:0;padding-bottom:1px}`,
		`@media(max-width:1100px){.advice-list{grid-template-columns:1fr;gap:0}}`,
		`var maxItems = 20`,
		`Math.min(10, Math.ceil(chunks.length / 2))`,
		`<div class="advice-col">`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("AI advice summary missing %q", required)
		}
	}
}

func TestHomeOppMetaShowsFullTags(t *testing.T) {
	for _, required := range []string{
		`.home-opp-name small{display:flex;align-items:center;flex-wrap:wrap;`,
		`.home-opp-meta .opp-tag{flex:none;white-space:nowrap}`,
		`.home-opp-meta .opp-tag{max-width:none;overflow:visible;text-overflow:clip`,
		`function fitHomeOppMeta()`,
		`window.addEventListener('resize', function(){scheduleHomeOppMetaFit();scheduleHomeOppHeightFit();});`,
		`x.industry||x.board||'--'`,
		`'PE '+fmt(x.pe,1)`,
		`'PB '+fmt(x.pb,2)`,
		`'换手 '+fmt(x.turnover,1)+'%'`,
		`'成交 '+fmtShort(x.amount)`,
		`'量比 '+fmt(x.volume_ratio,2)`,
		`'60日 '+pct(x.pct60)`,
		`'主力 '+pct(x.main_inflow_ratio)`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("AI opportunity meta missing %q", required)
		}
	}
	if strings.Contains(pageHTML, `opts[j].style.display='none'`) {
		t.Fatal("opportunity tags must not be hidden; wrap them instead of truncating")
	}
}

func TestHomeAllocationPanelShowsRiskAndHoldings(t *testing.T) {
	for _, required := range []string{
		`id="homeAllocKpis"`,
		`id="homeAllocHoldings"`,
		`<div class="home-alloc-columns">`,
		`.home-alloc-body{display:flex;align-items:stretch;gap:12px;min-height:148px}`,
		`.home-alloc-columns{flex:1;min-width:0;display:grid;grid-template-columns:minmax(0,1fr) 342px;column-gap:50px;align-items:stretch}`,
		`.home-alloc-columns{grid-template-columns:minmax(0,1fr) 280px;column-gap:40px}`,
		`.home-alloc-kpis{min-width:0;display:flex;flex-direction:column;justify-content:space-between;gap:0;margin-top:0;padding:0 0 0 14px;border-top:0;border-left:1px dashed var(--line);flex-wrap:nowrap}`,
		`.home-alloc-hold-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1px 12px}`,
		`.home-alloc-hold-card{display:grid;grid-template-columns:minmax(0,1fr) 42px 60px 48px`,
		`var rows=[];`,
		`var largestW=largest&&total>0?largest.pv/total*100:0;`,
		`持仓结构`,
		`最大单票`,
		`浮动盈亏`,
		`仓位使用`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("allocation panel missing %q", required)
		}
	}
	if strings.Index(pageHTML, `id="homeAllocKpis"`) > strings.Index(pageHTML, `id="homeAllocHoldings"`) {
		t.Fatal("allocation KPI column must sit inside the legend row before holdings")
	}
}

func TestHomeOpportunitiesShowFiftyDynamicRows(t *testing.T) {
	for _, required := range []string{
		`picks.slice(0,50).forEach(function(x,i){`,
		`Math.min(50,picks.length)+' 只 · '+mode+' · 每30秒刷新 · '+upd`,
		`function fitHomeOppListHeight()`,
		`.home-opp-card{display:flex;flex-direction:column;min-height:0;overflow:hidden}`,
		`.home-opp-list{display:flex;flex-direction:column;gap:3px;flex:1 1 auto;min-height:0;overflow-y:auto;overscroll-behavior:contain;padding-right:5px}`,
		`onclick="loadAIOpportunities(true)"`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Fatalf("home opportunities must show fifty refreshed rows in a fixed-height scroller, missing %q", required)
		}
	}
	if strings.Contains(pageHTML, `picks.slice(0,10)`) {
		t.Fatal("home opportunities must not cap the list at ten rows")
	}
}

func TestHomeAIBriefingRemoved(t *testing.T) {
	for _, forbidden := range []string{`home-ai-card`, `id="homeAI"`, `id="homeAIMeta"`, `function renderHomeAI(`, `AI BRIEFING / 作战简报`, `.home-ai-body{`} {
		if strings.Contains(pageHTML, forbidden) {
			t.Fatalf("home AI briefing component must be removed, still found %q", forbidden)
		}
	}
}

func TestHomeAllocationTextReadable(t *testing.T) {
	start := strings.Index(pageHTML, ".home-alloc-body{")
	if start < 0 {
		t.Fatal("allocation styles missing")
	}
	end := strings.Index(pageHTML[start:], ".home-alloc-empty{")
	if end < 0 {
		t.Fatal("allocation styles incomplete")
	}
	block := pageHTML[start : start+end+len(".home-alloc-empty{")]
	for _, tiny := range []string{"font-size:8px", "font-size:9px", "font-size:10px"} {
		if strings.Contains(block, tiny) {
			t.Fatalf("allocation panel still uses undersized %s", tiny)
		}
	}
	for _, readable := range []string{
		`font-size:11px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;line-height:1.3`,
		`.home-alloc-hold-w{font-size:11px`,
		`.home-alloc-hold-val{font-size:11px`,
		`.home-alloc-hold-pnl{font-size:11px`,
	} {
		if !strings.Contains(block, readable) {
			t.Fatalf("allocation panel missing readable type %q", readable)
		}
	}
}

func TestNewsFocusStripRemoved(t *testing.T) {
	if strings.Contains(pageHTML, `id="newsFocus"`) || strings.Contains(pageHTML, `.news-hot`) {
		t.Fatal("news focus card strip must be removed")
	}
	if !strings.Contains(pageHTML, `var statsHost = $('newsStats'), tabsHost = $('newsTabs'), secHost = $('newsSections');`) {
		t.Fatal("renderNews must not depend on the removed newsFocus host")
	}
}

func TestDataGridsUseAdaptiveTracks(t *testing.T) {
	if !strings.Contains(uiKitCSS, ".auto-grid") || !strings.Contains(uiKitCSS, "repeat(auto-fit,minmax(var(--auto-grid-min") {
		t.Fatal("uiKitCSS must provide the shared auto-grid primitive")
	}
	adaptive := regexp.MustCompile(`(?m)^\.(g4|g3|g2|news-grid|sector-grid)\{[^}]*repeat\(auto-fit`)
	for _, name := range []string{"g4", "g3", "g2", "news-grid", "sector-grid"} {
		if !adaptive.MatchString(pageHTML) {
			t.Errorf("%s must use auto-fit data tracks", name)
		}
	}
	for _, class := range []string{
		"mkt-index-grid auto-grid",
		"mkt-kpi-grid auto-grid",
		"mkt-sector-grid auto-grid",
		"mkt-radar-grid auto-grid",
	} {
		if !strings.Contains(marketHTML, class) {
			t.Errorf("marketHTML missing adaptive grid class %q", class)
		}
	}
	if !strings.Contains(pageHTML, "eligCards\" style=\"--auto-grid-min:300px") || !strings.Contains(pageHTML, "grid g2 auto-grid") {
		t.Fatal("eligibility cards must use the adaptive grid")
	}
	fixed := regexp.MustCompile(`(?m)^\.(mkt-index-grid|mkt-kpi-grid|mkt-sector-grid|mkt-radar-grid)\{[^}]*grid-template-columns`)
	if fixed.MatchString(marketCSS) {
		t.Fatal("market data grids must not declare fixed grid-template-columns")
	}
}

func TestHomeThemeSelectorKeepsOnlyApprovedThemes(t *testing.T) {
	for _, gone := range []string{`data-theme="2"`, `data-theme="4"`, `data-theme="5"`, `data-theme="7"`, `data-theme="8"`, `{n:2, name:'暗黑奇幻公会'`, `{n:4, name:'像素复古 8-bit'`, `{n:5, name:'蒸汽朋克交易所'`, `{n:7, name:'极简玻璃拟态'`, `{n:8, name:'末日废土电台'`} {
		if strings.Contains(pageHTML, gone) {
			t.Errorf("theme selector must remove %q", gone)
		}
	}
	for _, kept := range []string{`data-theme="1"`, `data-theme="3"`, `data-theme="6"`, `data-theme="9"`, `var THEME_ALLOWED = [1, 3, 6, 9];`, `if(THEME_ALLOWED.indexOf(n) < 0) n = 9;`, `.theme-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:7px}`, `<b>01 科幻战术指挥舱</b>`, `<b>02 国风武侠镖局</b>`, `<b>03 卡牌桌游大厅</b>`, `<b>04 深色 + Dark</b>`} {
		if !strings.Contains(pageHTML, kept) {
			t.Errorf("theme selector missing %q", kept)
		}
	}
}

func TestHomePositionsFollowCapitalPanel(t *testing.T) {
	capital := strings.Index(pageHTML, `<div class="card home-card home-alloc-card">`)
	positions := strings.Index(pageHTML, `<div class="card home-card home-pos-card">`)
	opps := strings.Index(pageHTML, `<div class="card home-card home-opp-card">`)
	if capital < 0 || positions < 0 || opps < 0 {
		t.Fatal("home dashboard must contain capital, positions and opportunities panels")
	}
	if !(capital < positions && positions < opps) {
		t.Fatalf("positions panel must sit after capital panel and before opportunities, got capital=%d positions=%d opps=%d", capital, positions, opps)
	}
}

func TestUIPagesDoNotInlineControlSizing(t *testing.T) {
	buttonRe := regexp.MustCompile(`(?i)<button\b[^>]*>`)
	visual := regexp.MustCompile(`(?i)(padding|font-size|background|border|color|height|width|border-radius)\s*:`)
	for name, html := range map[string]string{"player": pageHTML, "admin": adminPageHTML} {
		for _, tag := range buttonRe.FindAllString(html, -1) {
			style := regexp.MustCompile(`(?i)style="([^"]*)"`).FindStringSubmatch(tag)
			if len(style) == 2 && visual.MatchString(style[1]) {
				t.Errorf("%s button has inline visual sizing; use .btn/.mini: %s", name, tag)
			}
		}
	}
}

func TestAllPagesUseReadableFontSize(t *testing.T) {
	// 用户口径：最小 11px，辅助信息 11–12px，禁止 8–10px；正文与关键数字保持 12px 以上。
	const minFont = 11.0
	sizeRe := regexp.MustCompile(`font-size\s*:\s*([0-9]+(\.[0-9]+)?)px`)
	fontRe := regexp.MustCompile(`font\s*:\s*[^;{}"']*?([0-9]+(\.[0-9]+)?)px`)
	pages := map[string]string{
		"player":      pageHTML,
		"admin":       adminPageHTML,
		"market-css":  marketCSS,
		"market-html": marketHTML,
		"market-js":   marketJS,
		"ui-kit":      uiKitCSS,
		"page-loader": pageLoaderCSS,
	}
	for name, content := range pages {
		for _, re := range []*regexp.Regexp{sizeRe, fontRe} {
			for _, m := range re.FindAllStringSubmatch(content, -1) {
				v, err := strconv.ParseFloat(m[1], 64)
				if err != nil {
					continue
				}
				if v < minFont {
					t.Errorf("%s contains font size %.1fpx below the %.0fpx readability floor: %s", name, v, minFont, strings.TrimSpace(m[0]))
				}
			}
		}
	}
}

func TestTradeStockSearchReplacesWatchlist(t *testing.T) {
	if strings.Contains(pageHTML, `id="watchlist"`) {
		t.Fatal("trade page should not render the old watchlist strip")
	}
	for _, required := range []string{
		`id="tradeStockSearchBox"`,
		`id="tradeStockSearch"`,
		`id="tradePickResult"`,
		`data-stock-suggest="pick"`,
		`data-stock-universe="all"`,
		`data-stock-pick="tradeStockPick"`,
		`onclick="tradeStockSubmit()"`,
		`grid-template-columns:minmax(160px,auto) minmax(300px,38%) minmax(250px,1fr)`,
		`function tradeStockPick(item)`,
		`function tradeStockSubmit()`,
		`function renderTradeStockCard()`,
		`function tradeStockLoadDetail(code)`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Errorf("trade stock search missing %q", required)
		}
	}
	searchAt := strings.Index(pageHTML, `id="tradeStockSearchBox"`)
	chartAt := strings.Index(pageHTML, `<div class="trade-body">`)
	if searchAt < 0 || chartAt < 0 || searchAt > chartAt {
		t.Fatal("trade stock search must render above the K-line/trade area")
	}
}

func TestScrollbarsUseThemeStyle(t *testing.T) {
	for _, required := range []string{
		`scrollbar-color:var(--scroll-thumb) var(--scroll-track)`,
		`::-webkit-scrollbar-track{background:var(--scroll-track)`,
		`::-webkit-scrollbar-thumb{background:linear-gradient(180deg,var(--scroll-thumb-hover),var(--scroll-thumb))`,
		`::-webkit-scrollbar-button{display:none`,
		`body.theme-1{`,
		`--scroll-track:#04110b`,
		`body.theme-3{`,
		`--scroll-track:#e7dcc4`,
		`body.theme-6{`,
		`--scroll-track:#081510`,
		`body.theme-9{`,
		`--scroll-track:#060b12`,
	} {
		if !strings.Contains(pageHTML, required) {
			t.Errorf("scrollbar theme style missing %q", required)
		}
	}
	if strings.Contains(pageHTML, `::-webkit-scrollbar-thumb{background:rgba(90,150,220,.28)`) {
		t.Error("legacy unstyled scrollbar thumb still present")
	}
}

func TestMarketSidebarWidthExpandedFiftyPercent(t *testing.T) {
	for _, required := range []string{
		`.mkt-layout{display:grid;grid-template-columns:minmax(0,1fr) 552px;gap:12px;align-items:start}`,
		`.mkt-layout{grid-template-columns:minmax(0,1fr) 495px}`,
	} {
		if !strings.Contains(marketCSS, required) {
			t.Errorf("market sidebar width must grow 50%%, missing %q", required)
		}
	}
}
