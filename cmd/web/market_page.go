package main

const marketCSS = `
/* ===== v4.12.1 A股实时行情面板 ===== */
.mkt-wrap{display:flex;flex-direction:column;gap:12px;min-width:0}
.mkt-top{display:flex;align-items:flex-end;justify-content:space-between;gap:16px}
.mkt-kicker{font-size:10px;letter-spacing:2px;color:var(--dim);margin-bottom:5px}
.mkt-top h2{font-size:24px;letter-spacing:.6px;line-height:1.15}
.mkt-top .hint{margin-top:5px}
.mkt-top-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap;justify-content:flex-end}
.mkt-cd{position:relative;display:inline-flex;align-items:center;gap:5px;height:26px;padding:0 10px;border:1px solid var(--line);border-radius:999px;font-size:10px;color:var(--muted);background:rgba(255,255,255,.03);overflow:hidden;white-space:nowrap}
.mkt-cd b{font-family:var(--mono);font-size:13px;font-weight:700;color:var(--cyan);min-width:18px;text-align:right;line-height:1}
.mkt-cd .u{font-size:10px;color:var(--dim)}
.mkt-cd .bar{position:absolute;left:0;bottom:0;height:2px;width:100%;background:linear-gradient(90deg,var(--cyan),var(--blue));transition:width .3s linear}
.mkt-cd.soon b{color:var(--gold)}
.mkt-cd.soon .bar{background:var(--gold)}
.mkt-live{display:inline-flex;align-items:center;gap:6px;height:26px;padding:0 9px;border:1px solid var(--line);border-radius:999px;font-size:10px;color:var(--muted);background:rgba(255,255,255,.03)}
.mkt-live i{width:6px;height:6px;border-radius:50%;background:var(--up);box-shadow:0 0 10px var(--up);animation:mktPulse 1.6s infinite}
.mkt-live.snapshot i{background:#ffbf69;box-shadow:0 0 10px #ffbf69;animation:none}
.mkt-live.stale i{background:#ff6b7a;box-shadow:0 0 10px #ff6b7a;animation:none}
@keyframes mktPulse{0%,100%{opacity:.45}50%{opacity:1}}
.mkt-index-grid{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:8px}
.mkt-index{padding:12px 13px;border:1px solid var(--line);border-radius:12px;background:linear-gradient(150deg,rgba(19,34,53,.86),rgba(9,17,29,.86));position:relative;overflow:hidden}
.mkt-index:after{content:"";position:absolute;right:-28px;top:-28px;width:72px;height:72px;border-radius:50%;background:rgba(55,226,255,.09);filter:blur(18px)}
.mkt-index .nm{display:flex;align-items:center;justify-content:space-between;font-family:"Microsoft YaHei","Noto Sans SC","PingFang SC",sans-serif;font-size:12px;color:var(--muted)}
.mkt-index .px{font-size:21px;font-weight:800;margin-top:6px;letter-spacing:.3px}
.mkt-index .sub{display:flex;justify-content:space-between;gap:6px;margin-top:4px;font-size:10px;color:var(--dim)}
.mkt-kpi-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px}
.mkt-kpi{padding:13px 15px;border:1px solid var(--line);border-radius:12px;background:linear-gradient(160deg,rgba(17,29,47,.92),rgba(8,15,27,.9))}
.mkt-kpi .k{display:flex;justify-content:space-between;align-items:center;font-size:10px;letter-spacing:1px;color:var(--muted)}
.mkt-kpi .v{font-size:25px;font-weight:800;margin-top:7px;line-height:1}
.mkt-kpi .s{font-size:10px;color:var(--dim);margin-top:6px}
.mkt-kpi .bar{height:4px;border-radius:99px;background:rgba(255,255,255,.06);margin-top:10px;overflow:hidden}
.mkt-kpi .bar i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--cyan),var(--blue))}
.mkt-layout{display:grid;grid-template-columns:minmax(0,1fr) 368px;gap:12px;align-items:start}
.mkt-main{display:flex;flex-direction:column;gap:12px;min-width:0}
.mkt-main>.mkt-panel:nth-child(1){order:1}
.mkt-main>.mkt-panel:nth-child(3){order:2}
.mkt-main>.mkt-panel:nth-child(2){order:3}
.mkt-main>.mkt-panel:nth-child(4){order:4}
.mkt-side{display:flex;flex-direction:column;gap:12px;position:sticky;top:0}
.mkt-panel{padding:14px 16px}
.mkt-panel-head{display:flex;align-items:center;gap:10px;margin-bottom:11px;flex-wrap:wrap}
.mkt-panel-head h3{margin:0}
.mkt-panel-head .sub{margin-left:auto;font-size:10px;color:var(--dim);font-weight:400}
.mkt-pulse-grid{display:grid;grid-template-columns:1.35fr 1fr 1fr;gap:12px;align-items:stretch}
.mkt-pulse-box{border:1px solid var(--line-soft);border-radius:10px;padding:10px 12px;background:rgba(255,255,255,.02)}
.mkt-pulse-box .cap{display:flex;justify-content:space-between;font-size:10px;color:var(--muted);margin-bottom:8px}
.mkt-breadth{display:flex;height:12px;border-radius:99px;overflow:hidden;background:rgba(255,255,255,.05)}
.mkt-breadth i{display:block;height:100%}
.mkt-breadth .u{background:linear-gradient(90deg,#ff4d6d,#ff8a5c)}
.mkt-breadth .f{background:#3a4b62}
.mkt-breadth .d{background:linear-gradient(90deg,#20d3a4,#4d8dff)}
.mkt-pulse-stats{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin-top:10px}
.mkt-pulse-stat{display:flex;justify-content:space-between;font-size:10px;color:var(--dim)}
.mkt-pulse-stat b{font-size:12px;color:var(--text);font-weight:700}
.mkt-temp{display:flex;align-items:center;gap:12px}
.mkt-temp-ring{width:72px;height:72px;flex:none;border-radius:50%;display:grid;place-items:center;border:1px solid rgba(55,226,255,.3);background:radial-gradient(circle,rgba(55,226,255,.12),transparent 65%)}
.mkt-temp-ring b{font-size:26px;line-height:1}
.mkt-temp-ring small{display:block;font-size:9px;color:var(--dim);margin-top:2px}
.mkt-temp .lbl{font-size:13px;font-weight:700}
.mkt-temp .hint{margin-top:4px}
.mkt-sector-tabs{margin:0 0 0 auto;padding:0;background:transparent;gap:4px}
.mkt-sector-tabs button{height:26px!important;min-height:26px!important;padding:0 9px!important;border:1px solid var(--line)!important;border-radius:6px!important;font-size:10px!important}
.mkt-sector-tabs button.on{border-color:rgba(55,226,255,.4)!important;background:rgba(55,226,255,.12)!important;color:var(--cyan)!important}
.mkt-sector-grid{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:7px}
.mkt-sector{text-align:left;border:1px solid var(--line-soft);border-radius:9px;padding:9px 10px;background:rgba(255,255,255,.025);cursor:pointer;transition:.15s;min-width:0}
.mkt-sector:hover{border-color:rgba(55,226,255,.38);background:rgba(55,226,255,.06)}
.mkt-sector.on{border-color:rgba(55,226,255,.55);box-shadow:inset 0 0 0 1px rgba(55,226,255,.15)}
.mkt-sector .h{display:flex;justify-content:space-between;gap:5px;align-items:baseline}
.mkt-sector .n{font-size:12px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-sector .p{font-size:13px;font-weight:800;white-space:nowrap}
.mkt-sector .s{display:flex;justify-content:space-between;gap:4px;margin-top:5px;font-size:9px;color:var(--dim)}
.mkt-tabs{margin:0 0 10px;padding:3px;background:rgba(255,255,255,.025);overflow:auto;scrollbar-width:none}
.mkt-tabs::-webkit-scrollbar{display:none}
.mkt-tabs button{flex:0 0 auto;height:30px!important;min-height:30px!important;padding:0 11px!important;border-radius:7px!important}
.mkt-tabs button.on{background:rgba(55,226,255,.14)!important;color:var(--cyan)!important;box-shadow:inset 0 0 0 1px rgba(55,226,255,.24)}
.mkt-hot-strip{display:flex;align-items:center;gap:6px;flex-wrap:wrap;margin:0 0 10px;min-height:22px}
.mkt-hot-strip .cap{font-size:10px;color:var(--dim);margin-right:2px}
.mkt-hot-strip .tag{cursor:pointer;border:1px solid var(--line);background:rgba(255,255,255,.035);color:var(--muted)}
.mkt-hot-strip .tag:hover{border-color:rgba(55,226,255,.42);color:var(--cyan)}
.mkt-filter{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-bottom:9px}
.mkt-filter .input{width:190px;flex:0 0 190px}
.mkt-filter select{width:110px;flex:0 0 110px}
.mkt-filter select.mkt-size{width:76px;flex:0 0 76px}
.mkt-filter label{display:inline-flex;align-items:center;gap:5px;font-size:10px;color:var(--muted);cursor:pointer;white-space:nowrap}
.mkt-filter .spacer{flex:1}
.mkt-table-wrap{border:1px solid var(--line-soft);border-radius:10px;overflow:auto;max-height:680px;background:rgba(5,11,20,.55)}
.mkt-table{width:100%;min-width:1040px;border-collapse:separate;border-spacing:0;table-layout:fixed}
.mkt-table th{position:sticky;top:0;z-index:2;background:#0b1727;color:var(--muted);font-size:10px;font-weight:600;letter-spacing:.4px;text-align:right;padding:9px 8px;border-bottom:1px solid var(--line);white-space:nowrap}
.mkt-table th:first-child,.mkt-table th:nth-child(2){text-align:left}
.mkt-table td{padding:8px;border-bottom:1px solid rgba(40,66,95,.34);font-size:11px;text-align:right;vertical-align:middle}
.mkt-table td:first-child,.mkt-table td:nth-child(2){text-align:left}
.mkt-table tbody tr{cursor:pointer;transition:background .12s}
.mkt-table tbody tr:hover{background:rgba(55,226,255,.055)}
.mkt-table tbody tr.on{background:rgba(55,226,255,.09)}
.mkt-table .rk{color:var(--dim);font-size:10px;width:38px}
.mkt-table .nm{font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-table .cd{font-size:9px;color:var(--dim);margin-top:2px}
.mkt-table .chg{font-weight:700}
.mkt-table .heat{display:inline-flex;align-items:center;gap:5px;justify-content:flex-end;white-space:nowrap}
.mkt-heat-bar{width:38px;height:4px;border-radius:99px;background:rgba(255,255,255,.08);overflow:hidden;display:inline-block}
.mkt-heat-bar i{display:block;height:100%;background:linear-gradient(90deg,var(--blue),var(--cyan));border-radius:99px}
.mkt-risk{display:inline-block;max-width:96px;font-size:9px;line-height:1.4;color:#ff9db0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-pager{display:flex;align-items:center;gap:6px;justify-content:space-between;margin-top:9px;flex-wrap:wrap}
.mkt-pager .meta{font-size:10px;color:var(--dim)}
.mkt-pager .pages{display:flex;gap:5px;align-items:center}
.mkt-pager button{height:26px!important;min-height:26px!important;padding:0 8px!important;font-size:10px!important}
.mkt-radar-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px}
.mkt-radar{border:1px solid var(--line-soft);border-radius:10px;padding:10px 11px;background:rgba(255,255,255,.02);min-width:0}
.mkt-radar .rh{display:flex;justify-content:space-between;align-items:center;margin-bottom:7px}
.mkt-radar .rt{font-size:12px;font-weight:700}
.mkt-radar .rs{font-size:9px;color:var(--dim)}
.mkt-radar .rlist{display:flex;flex-direction:column;gap:1px}
.mkt-radar .ritem{display:flex;align-items:center;gap:7px;padding:4px 2px;border-radius:5px;cursor:pointer}
.mkt-radar .ritem:hover{background:rgba(55,226,255,.06)}
.mkt-radar .rk2{width:16px;font-size:9px;color:var(--dim);flex:none}
.mkt-radar .rn{font-size:11px;flex:1;min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-radar .rp{font-size:11px;font-weight:700;flex:none}
.mkt-radar .rb{font-size:9px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-radar.risk .rt{color:#ff8fa3}.mkt-radar.conf .rt{color:var(--cyan)}.mkt-radar.spec .rt{color:var(--gold)}.mkt-radar.long .rt{color:var(--purple)}
.mkt-inspector{position:relative}
.mkt-ins-empty{padding:20px 4px;text-align:center;color:var(--dim);font-size:11px;line-height:1.8}
.mkt-ins-head{display:flex;align-items:flex-start;justify-content:space-between;gap:8px}
.mkt-ins-name{font-size:17px;font-weight:800}
.mkt-ins-code{font-size:10px;color:var(--dim);margin-top:3px}
.mkt-ins-price{text-align:right}
.mkt-ins-price b{font-size:24px;line-height:1}
.mkt-ins-price span{display:block;font-size:11px;margin-top:3px}
.mkt-ins-stats{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;margin:12px 0}
.mkt-ins-stat{padding:7px 8px;border:1px solid var(--line-soft);border-radius:7px;background:rgba(255,255,255,.02)}
.mkt-ins-stat span{display:block;font-size:9px;color:var(--dim)}
.mkt-ins-stat b{display:block;font-size:11px;margin-top:3px}
.mkt-ins-tags{display:flex;gap:4px;flex-wrap:wrap;margin:2px 0 10px}
.mkt-score{margin-top:9px}
.mkt-score .sh{display:flex;justify-content:space-between;font-size:10px;color:var(--muted);margin-bottom:4px}
.mkt-score .sh b{font-weight:700}
.mkt-score .sb{height:5px;border-radius:99px;background:rgba(255,255,255,.07);overflow:hidden}
.mkt-score .sb i{display:block;height:100%;border-radius:99px}
.mkt-score .sr{font-size:9px;color:var(--dim);margin-top:4px;line-height:1.55;max-height:28px;overflow:hidden}
.mkt-ins-actions{display:flex;gap:7px;margin-top:13px}
.mkt-ins-actions .btn{flex:1}
.mkt-guide{padding:12px 14px}
.mkt-guide .gi{display:flex;gap:8px;align-items:flex-start;font-size:10px;color:var(--muted);line-height:1.6;margin-top:7px}
.mkt-guide .gi b{color:var(--cyan);flex:none}
.mkt-foot{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;font-size:10px;color:var(--dim);padding:2px 2px 0;line-height:1.6}
.mkt-foot b{color:var(--muted);font-weight:400}
@media(max-width:1580px){
  .mkt-index-grid{grid-template-columns:repeat(3,minmax(0,1fr))}
  .mkt-layout{grid-template-columns:minmax(0,1fr) 330px}
  .mkt-sector-grid{grid-template-columns:repeat(4,minmax(0,1fr))}
}
@media(max-width:1320px){
  .mkt-layout{grid-template-columns:1fr}
  .mkt-side{position:static;order:0;display:grid;grid-template-columns:1fr 1fr;align-items:start}
  .mkt-pulse-grid{grid-template-columns:1fr 1fr}
  .mkt-pulse-box:last-child{grid-column:1/-1}
}
@media(max-width:980px){
  .mkt-kpi-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .mkt-sector-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .mkt-radar-grid{grid-template-columns:1fr}
  .mkt-side{grid-template-columns:1fr}
  .mkt-top{align-items:flex-start;flex-direction:column}
  .mkt-top-actions{justify-content:flex-start}
  .mkt-filter .input{flex:1 0 100%;width:100%}
}
`

const marketHTML = `
<section class="screen" id="s-market">
  <div class="mkt-wrap">
    <div class="mkt-top">
      <div>
        <div class="mkt-kicker">A-SHARE LIVE OPERATIONS · MARKET COCKPIT</div>
        <h2>A股实时行情面板</h2>
        <div class="hint" id="mktMeta">正在连接全市场行情…</div>
      </div>
      <div class="mkt-top-actions">
        <span class="mkt-cd" id="mktCd" title="指数/榜单每 15 秒刷新；板块 30 秒、雷达 60 秒；手动刷新重新计时">
          <span>下次刷新</span><b id="mktCdNum">15</b><span class="u">s</span>
          <i class="bar" id="mktCdBar"></i>
        </span>
        <span class="mkt-live" id="mktLive"><i></i>连接中</span>
        <span class="tag" id="mktSource">数据源 --</span>
        <button class="btn btn-ghost mini" onclick="marketRefreshAll()">刷新全部</button>
      </div>
    </div>

    <div class="mkt-index-grid" id="mktIndexes"><div class="hint">指数加载中…</div></div>
    <div class="mkt-kpi-grid" id="mktKpis"></div>

    <div class="mkt-layout">
      <div class="mkt-main">
        <div class="card mkt-panel">
          <div class="mkt-panel-head"><h3><span class="dot"></span>市场脉搏</h3><span class="sub" id="mktPulseMeta">--</span></div>
          <div class="mkt-pulse-grid" id="mktPulse"><div class="hint">宽度与量能加载中…</div></div>
        </div>

        <div class="card mkt-panel">
          <div class="mkt-panel-head">
            <h3><span class="dot"></span>板块热力</h3>
            <div class="tabs mkt-sector-tabs" id="mktSectorTabs">
              <button class="on" data-kind="industry" onclick="marketSetSectorKind('industry')">行业</button>
              <button data-kind="concept" onclick="marketSetSectorKind('concept')">概念</button>
            </div>
          </div>
          <div class="mkt-sector-grid" id="mktSectorGrid"><div class="hint">板块加载中…</div></div>
        </div>

        <div class="card mkt-panel">
          <div class="mkt-panel-head">
            <h3><span class="dot"></span>行情榜单</h3>
            <span class="sub" id="mktRankMeta">--</span>
            <button class="btn btn-ghost mini" onclick="marketLoadRank()">刷新榜单</button>
          </div>
          <div class="tabs mkt-tabs" id="mktTabs">
            <button class="on" data-tab="hot" onclick="marketSetTab('hot')">热度榜</button>
            <button data-tab="gainers" onclick="marketSetTab('gainers')">涨幅榜</button>
            <button data-tab="losers" onclick="marketSetTab('losers')">跌幅榜</button>
            <button data-tab="amount" onclick="marketSetTab('amount')">成交额</button>
            <button data-tab="turnover" onclick="marketSetTab('turnover')">换手率</button>
            <button data-tab="volratio" onclick="marketSetTab('volratio')">量比</button>
            <button data-tab="all" onclick="marketSetTab('all')">全市场</button>
          </div>
          <div class="mkt-hot-strip" id="mktHotStrip"><span class="cap">热点追踪</span><span class="hint">榜单加载中…</span></div>
          <div class="mkt-filter">
            <input class="input" id="mktSearch" placeholder="搜索代码 / 名称 / 行业 / 概念" autocomplete="off" oninput="marketSearchInput()">
            <select id="mktBoard" onchange="marketFilterChange()">
              <option value="">全部市场</option>
              <option value="sh">沪市</option>
              <option value="sz">深市</option>
              <option value="main" data-board-scope="main">主板</option>
              <option value="gem" data-board-scope="gem">创业板</option>
              <option value="star" data-board-scope="star">科创板</option>
              <option value="bse" data-board-scope="bse">北交所</option>
            </select>
            <label><input type="checkbox" id="mktExST" checked onchange="marketFilterChange()">排除 ST</label>
            <label><input type="checkbox" id="mktExNew" checked onchange="marketFilterChange()">排除新股</label>
            <label><input type="checkbox" id="mktExHalt" checked onchange="marketFilterChange()">排除停牌</label>
            <span class="spacer"></span>
            <select class="mkt-size" id="mktSize" onchange="marketFilterChange()">
              <option value="100">100 条</option>
              <option value="50">50 条</option>
            </select>
            <button class="btn btn-ghost mini" onclick="marketResetFilters()">重置</button>
          </div>
          <div class="mkt-table-wrap">
            <table class="mkt-table">
              <thead><tr>
                <th style="width:38px">#</th><th style="width:136px">标的</th><th style="width:72px">现价</th><th style="width:72px">涨跌幅</th>
                <th style="width:86px">成交额</th><th style="width:64px">换手</th><th style="width:62px">量比</th><th style="width:64px">PE</th>
                <th style="width:86px">主力净占比</th><th style="width:92px">热度</th><th style="width:104px">风险标签</th><th style="width:108px">操作</th>
              </tr></thead>
              <tbody id="mktTable"><tr><td colspan="12" class="hint">全市场榜单加载中…</td></tr></tbody>
            </table>
          </div>
          <div class="mkt-pager" id="mktPager"></div>
        </div>

        <div class="card mkt-panel">
          <div class="mkt-panel-head"><h3><span class="dot"></span>四类策略雷达</h3><span class="sub">规则评分 · 非投资建议</span></div>
          <div class="mkt-radar-grid" id="mktRadar"><div class="hint">雷达计算中…</div></div>
        </div>
      </div>

      <aside class="mkt-side">
        <div class="card mkt-panel mkt-inspector">
          <div class="mkt-panel-head"><h3><span class="dot"></span>个股检查器</h3><span class="sub" id="mktInsStamp">点击榜单查看</span></div>
          <div id="mktInsBody"><div class="mkt-ins-empty">从榜单、板块或热点追踪中选一只股票<br>查看价格、量能、四类评分与风险标签</div></div>
        </div>
        <div class="card mkt-panel mkt-guide">
          <div class="mkt-panel-head"><h3><span class="dot"></span>操作提示</h3></div>
          <div class="gi"><b>总纲</b><span>6 大宽基指数决定市场方向，先看指数与温度，再看榜单。</span></div>
          <div class="gi"><b>主次</b><span>热度榜是综合热度，涨幅/跌幅榜看情绪，成交额/换手/量比看资金活跃度。</span></div>
          <div class="gi"><b>风险</b><span>危险雷达只做风险提示；ST、新股、停牌默认排除，可在筛选栏临时放开。</span></div>
          <div class="gi"><b>数据</b><span>全市场快照约 3 分钟刷新，指数/榜单约 15 秒轮询；主源不可用时自动切换备用源。</span></div>
        </div>
      </aside>
    </div>

    <div class="mkt-foot" id="mktFoot">
      <span>数据：东方财富 / 新浪财经公开行情 · 仅用于游戏内研究</span>
      <span id="mktFootMeta">--</span>
    </div>
  </div>
</section>
`

const marketJS = `
/* ==================== v4.12.1 行情面板 ==================== */
var mktState = { tab:'hot', page:1, size:100, q:'', board:'', sector:'', sectorCode:'', sectorType:'industry', exST:true, exNew:true, exHalt:true, hot:[], rows:[], total:0, overview:null, live:false, sectors:{industry:[],concept:[]}, radar:{risk:[],confidence:[],speculation:[],long:[]}, selected:'' };
var mktIns = null;
var mktTimer = null, mktTick = 0, mktSearchTimer = null, mktBusy = false, mktRefreshAt = 0;
var MKT_REFRESH_SEC = 15;

function mktEsc(s){ return logEsc(s == null ? '' : String(s)); }
function mktNum(v, d){ return (v === null || v === undefined || isNaN(v)) ? '--' : fmt(v, d == null ? 2 : d); }
function mktShort(v){ return (v === null || v === undefined || !v) ? '--' : fmtShort(v); }
function mktPct(v){ if(v === null || v === undefined || isNaN(v)) return '--'; return (v > 0 ? '+' : '') + fmt(v, 2) + '%'; }
function mktCls(v){ return cls(v); }
function mktSourceName(s){
  if(s === 'sina-market') return '新浪备用';
  if(s === 'eastmoney-market') return '东方财富';
  return s || '多源行情';
}
function mktTabName(t){
  var m = {hot:'热度榜', daily:'热度榜', gainers:'涨幅榜', losers:'跌幅榜', amount:'成交额榜', turnover:'换手率榜', volratio:'量比榜', all:'全市场'};
  return m[t] || t;
}
function mktSectorLabel(){
  return mktState.sector ? (mktState.sectorType === 'concept' ? '概念 · ' : '行业 · ') + mktState.sector : '';
}
function mktBuildRankQuery(){
  var p = ['tab=' + encodeURIComponent(mktState.tab), 'page=' + mktState.page, 'size=' + mktState.size];
  if(mktState.q) p.push('q=' + encodeURIComponent(mktState.q));
  if(mktState.board) p.push('board=' + encodeURIComponent(mktState.board));
  if(mktState.sectorCode) p.push('sector_code=' + encodeURIComponent(mktState.sectorCode));
  else if(mktState.sector){ p.push('sector=' + encodeURIComponent(mktState.sector)); p.push('sector_type=' + mktState.sectorType); }
  p.push('ex_st=' + (mktState.exST ? '1' : '0'));
  p.push('ex_new=' + (mktState.exNew ? '1' : '0'));
  p.push('ex_halt=' + (mktState.exHalt ? '1' : '0'));
  if(mktState.tab === 'all'){ p.push('sort=amount'); p.push('order=desc'); }
  return '/api/market/rank?' + p.join('&');
}

function marketCountdown(){
  var box = $('mktCd'), num = $('mktCdNum'), bar = $('mktCdBar');
  if(!num) return;
  var left = Math.max(0, Math.ceil((mktRefreshAt - Date.now()) / 1000));
  if(S.screen !== 'market' || document.hidden){
    num.innerText = '--';
    if(bar) bar.style.width = '100%';
    if(box) box.classList.remove('soon');
    return;
  }
  num.innerText = left;
  if(bar) bar.style.width = Math.min(100, Math.max(0, left * 100 / MKT_REFRESH_SEC)) + '%';
  if(box) box.classList.toggle('soon', left <= 3);
}
function marketResetCountdown(){
  mktRefreshAt = Date.now() + MKT_REFRESH_SEC * 1000;
  marketCountdown();
}
function marketAutoRefresh(){
  if(S.screen !== 'market' || document.hidden) return;
  mktRefreshAt = Date.now() + MKT_REFRESH_SEC * 1000;
  marketLoadOverview();
  marketLoadRank(true);
  mktTick++;
  if(mktTick % 2 === 0) marketLoadSectors();
  if(mktTick % 4 === 0) marketLoadRadar();
  marketCountdown();
}

var MKT_PREF_KEY = 'aiguling.market.filters.v1';
function mktLoadFilters(){
  try{
    var raw = localStorage.getItem(MKT_PREF_KEY); if(!raw) return;
    var f = JSON.parse(raw) || {};
    if(f.tab && f.tab !== 'daily') mktState.tab = f.tab;
    mktState.board = f.board || '';
    mktState.exST = f.exST !== false;
    mktState.exNew = f.exNew !== false;
    mktState.exHalt = f.exHalt !== false;
    mktState.size = parseInt(f.size, 10) || 100;
    if($('mktBoard')) $('mktBoard').value = mktState.board;
    if($('mktExST')) $('mktExST').checked = mktState.exST;
    if($('mktExNew')) $('mktExNew').checked = mktState.exNew;
    if($('mktExHalt')) $('mktExHalt').checked = mktState.exHalt;
    if($('mktSize')) $('mktSize').value = String(mktState.size);
    document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === mktState.tab ? 'on' : ''; });
  }catch(e){}
}
function mktSaveFilters(){
  try{
    localStorage.setItem(MKT_PREF_KEY, JSON.stringify({tab:mktState.tab,board:mktState.board,exST:mktState.exST,exNew:mktState.exNew,exHalt:mktState.exHalt,size:mktState.size}));
  }catch(e){}
}
function marketEnter(){
  mktLoadFilters();
  if(typeof applyEligibilityToUI === 'function') applyEligibilityToUI();
  var stagger = mktTick++ % 2;
  marketResetCountdown();
  setTimeout(function(){ marketLoadOverview(); }, stagger * 120);
  setTimeout(function(){ marketLoadRank(); }, 100 + stagger * 120);
  setTimeout(function(){ marketLoadSectors(); }, 220 + stagger * 120);
  setTimeout(function(){ marketLoadRadar(); }, 340 + stagger * 120);
  if(!mktTimer){
    mktTimer = setInterval(function(){
      marketCountdown();
      if(S.screen !== 'market' || document.hidden) return;
      if(Date.now() >= mktRefreshAt) marketAutoRefresh();
    }, 1000);
  }
}

async function marketLoadAll(){
  await Promise.all([marketLoadOverview(), marketLoadRank(), marketLoadSectors(), marketLoadRadar()]);
}

function marketRefreshAll(){
  if(mktBusy){ return; }
  mktBusy = true;
  marketResetCountdown();
  Promise.all([marketLoadOverview(), marketLoadRank(), marketLoadSectors(), marketLoadRadar(), mktIns ? marketInspect(mktIns.code, true) : Promise.resolve()])
    .then(function(){ toast('行情已刷新'); })
    .catch(function(e){ toast(e.message || '刷新失败', true); })
    .finally(function(){ mktBusy = false; });
}

async function marketLoadOverview(){
  try{
    var r = await api('/api/market/overview');
    mktState.overview = r.overview;
    marketRenderOverview(r.overview);
  }catch(e){
    var meta = $('mktMeta'); if(meta) meta.innerHTML = '<span class="down">全市场行情暂不可用：' + mktEsc(e.message) + '</span>';
    var idx = $('mktIndexes'); if(idx && !mktState.overview) idx.innerHTML = '<div class="hint">指数暂不可用，稍后自动重试。</div>';
  }
}

function mktSessionName(s){
  var m = {preopen:'盘前', call_auction:'集合竞价', morning:'上午盘', lunch:'午休', afternoon:'下午盘', closed:'已收盘', non_trading_day:'非交易日'};
  return m[s] || (s || '--');
}
function mktFreshText(sec){
  var n = Number(sec);
  if(!isFinite(n) || n < 0) return '--';
  if(n < 60) return n + ' 秒';
  if(n < 3600) return Math.floor(n / 60) + ' 分 ' + (n % 60) + ' 秒';
  return Math.floor(n / 3600) + ' 时 ' + Math.floor((n % 3600) / 60) + ' 分';
}
function marketRenderOverview(o){
  if(!o) return;
  var fresh = Number(o.freshness_sec || 0);
  var session = o.session || '';
  var inTrading = session === 'morning' || session === 'afternoon' || session === 'call_auction';
  var live = !o.stale && o.source_health !== 'degraded' && inTrading && fresh <= 180;
  mktState.live = live;
  var liveEl = $('mktLive');
  if(liveEl){
    liveEl.className = 'mkt-live' + (live ? '' : (fresh > 600 || o.stale ? ' stale' : ' snapshot'));
    liveEl.innerHTML = '<i></i>' + (live ? 'LIVE' : (inTrading ? '快照' : '收盘'));
  }
  var health = live ? '<span class="up">实时</span>' : (o.stale ? '<span class="down">陈旧</span>' : '<span class="gold">快照 / 延迟</span>');
  var src = $('mktSource'); if(src) src.innerHTML = '数据源 ' + mktEsc(mktSourceName(o.source)) + ' · ' + health;
  var meta = $('mktMeta');
  var cov = o.expected_universe ? ' / ' + fmt(o.expected_universe, 0) + ' 只 · 完整度 ' + fmt(o.completeness || 0, 1) + '%' : ' 只';
  if(meta) meta.innerHTML = '覆盖 <b>' + fmt(o.universe, 0) + '</b>' + cov + ' · 数据时间 <b>' + mktEsc(o.as_of || '--') + '</b>' + ' · 新鲜度 <b>' + mktEsc(mktFreshText(o.freshness_sec)) + '</b>' + ' · ' + mktEsc(mktSessionName(o.session)) + (o.stale ? ' · <span class="down">使用延迟快照</span>' : '');
  var foot = $('mktFootMeta'); if(foot) foot.innerText = '数据时间 ' + (o.as_of || '--') + ' · 全市场 ' + fmt(o.universe, 0) + ' 只 · ' + mktSessionName(o.session);
  marketRenderIndexes(o.indexes || []);
  marketRenderKpis(o);
  marketRenderPulse(o);
}

function marketRenderIndexes(list){
  var host = $('mktIndexes'); if(!host) return;
  if(!list.length){ host.innerHTML = '<div class="hint">指数暂不可用</div>'; return; }
  var h = '';
  list.forEach(function(q){
    h += '<div class="mkt-index"><div class="nm"><span>' + mktEsc(q.name) + '</span><span class="' + mktCls(q.pct) + '">' + mktPct(q.pct) + '</span></div>' +
      '<div class="px num ' + mktCls(q.pct) + '">' + mktNum(q.price) + '</div>' +
      '<div class="sub"><span>涨跌 ' + (q.change > 0 ? '+' : '') + mktNum(q.change) + '</span><span>额 ' + mktShort(q.amount) + '</span></div></div>';
  });
  host.innerHTML = h;
}

function marketRenderKpis(o){
  var host = $('mktKpis'); if(!host) return;
  var b = o.breadth || {}, t = o.temperature || {}, l = o.liquidity || {};
  var noPrev = !(Number(l.prev_amount) > 0);
  var liqSub = noPrev ? '较昨日 -- · 上一交易日缺失' : '较昨日 ' + (l.ratio >= 0 ? '+' : '') + fmt(l.ratio || 0,1) + '% · 昨日 ' + mktShort(l.prev_amount);
  var ratio = b.ratio ? b.ratio : (b.up + b.down > 0 ? b.up / (b.up + b.down) * 100 : 0);
  var h = '';
  h += '<div class="mkt-kpi"><div class="k"><span>上涨 / 下跌</span><span class="muted">宽度</span></div><div class="v"><span class="up">' + fmt(b.up,0) + '</span><small class="muted"> / </small><span class="down">' + fmt(b.down,0) + '</span></div><div class="s">平盘 ' + fmt(b.flat,0) + ' · 涨跌比 ' + fmt(ratio,2) + ' 倍</div><div class="bar"><i style="width:' + Math.max(2,Math.min(100,ratio)) + '%"></i></div></div>';
  h += '<div class="mkt-kpi"><div class="k"><span>涨停 / 跌停</span><span class="muted">情绪</span></div><div class="v"><span class="up">' + fmt(b.limit_up,0) + '</span><small class="muted"> / </small><span class="down">' + fmt(b.limit_down,0) + '</span></div><div class="s">炸板 ' + fmt(b.broken,0) + ' · 封板率 ' + fmt(b.seal_rate,1) + '%</div><div class="bar"><i style="width:' + Math.max(2,Math.min(100,b.seal_rate || 0)) + '%"></i></div></div>';
  h += '<div class="mkt-kpi"><div class="k"><span>两市成交额</span><span class="muted">量能</span></div><div class="v num">' + mktShort(l.amount) + '</div><div class="s">' + liqSub + '</div><div class="bar"><i style="width:' + Math.max(2,Math.min(100,noPrev?50:50 + (l.ratio || 0) * 2)) + '%"></i></div></div>';
  h += '<div class="mkt-kpi"><div class="k"><span>情绪温度</span><span class="muted">0–100</span></div><div class="v"><span class="' + (t.score >= 60 ? 'up' : (t.score <= 40 ? 'down' : 'gold')) + '">' + fmt(t.score,0) + '</span><small class="muted"> / 100</small></div><div class="s">' + mktEsc(t.label || '--') + ' · 中位涨幅 ' + mktPct(b.median_pct) + '</div><div class="bar"><i style="width:' + Math.max(2,Math.min(100,t.score || 0)) + '%"></i></div></div>';
  host.innerHTML = h;
}

function marketRenderPulse(o){
  var host = $('mktPulse'); if(!host) return;
  var b = o.breadth || {}, l = o.liquidity || {}, t = o.temperature || {};
  var total = (b.up || 0) + (b.down || 0) + (b.flat || 0);
  var upW = total ? b.up / total * 100 : 0, downW = total ? b.down / total * 100 : 0, flatW = Math.max(0, 100 - upW - downW);
  var h = '';
  h += '<div class="mkt-pulse-box"><div class="cap"><span>涨跌分布</span><span>' + fmt(total,0) + ' 只</span></div>' +
    '<div class="mkt-breadth"><i class="u" style="width:' + upW.toFixed(2) + '%"></i><i class="f" style="width:' + flatW.toFixed(2) + '%"></i><i class="d" style="width:' + downW.toFixed(2) + '%"></i></div>' +
    '<div class="mkt-pulse-stats"><div class="mkt-pulse-stat"><span>上涨</span><b class="up">' + fmt(b.up,0) + '</b></div><div class="mkt-pulse-stat"><span>下跌</span><b class="down">' + fmt(b.down,0) + '</b></div><div class="mkt-pulse-stat"><span>涨停</span><b class="up">' + fmt(b.limit_up,0) + '</b></div><div class="mkt-pulse-stat"><span>跌停</span><b class="down">' + fmt(b.limit_down,0) + '</b></div></div></div>';
  h += '<div class="mkt-pulse-box"><div class="cap"><span>量能与封板</span><span>' + (Number(l.prev_amount) > 0 ? (l.ratio >= 0 ? '放量' : '缩量') : '量能 --') + '</span></div>' +
    '<div class="mkt-pulse-stats"><div class="mkt-pulse-stat"><span>成交额</span><b>' + mktShort(l.amount) + '</b></div><div class="mkt-pulse-stat"><span>量能比</span><b class="' + (Number(l.prev_amount) > 0 ? mktCls(l.ratio) : '') + '">' + (Number(l.prev_amount) > 0 ? ((l.ratio >= 0 ? '+' : '') + fmt(l.ratio || 0,1) + '%') : '--') + '</b></div>' +
    '<div class="mkt-pulse-stat"><span>炸板</span><b class="gold">' + fmt(b.broken,0) + '</b></div><div class="mkt-pulse-stat"><span>封板率</span><b>' + fmt(b.seal_rate,1) + '%</b></div>' +
    '<div class="mkt-pulse-stat"><span>涨跌比</span><b>' + fmt(b.ratio || 0,2) + ' 倍</b></div><div class="mkt-pulse-stat"><span>中位涨幅</span><b class="' + mktCls(b.median_pct) + '">' + mktPct(b.median_pct) + '</b></div></div></div>';
  h += '<div class="mkt-pulse-box"><div class="cap"><span>市场温度</span><span>规则合成</span></div><div class="mkt-temp"><div class="mkt-temp-ring"><div style="text-align:center"><b>' + fmt(t.score,0) + '</b><small>/100</small></div></div><div><div class="lbl ' + (t.score >= 60 ? 'up' : (t.score <= 40 ? 'down' : 'gold')) + '">' + mktEsc(t.label || '--') + '</div><div class="hint">指数均值、涨跌比、涨停强度、量能四项加权</div></div></div></div>';
  host.innerHTML = h;
  var pm = $('mktPulseMeta'); if(pm) pm.innerText = '数据时间 ' + (o.as_of || '--') + ' · ' + mktSessionName(o.session) + ' · 新鲜度 ' + mktFreshText(o.freshness_sec);
}

async function marketLoadSectors(){
  var kind = mktState.sectorType;
  try{
    var r = await api('/api/market/sectors?type=' + kind);
    mktState.sectors[kind] = r.items || [];
    marketRenderSectors();
  }catch(e){
    var host = $('mktSectorGrid'); if(host) host.innerHTML = '<div class="hint">板块数据暂不可用：' + mktEsc(e.message) + '</div>';
  }
}

function marketSetSectorKind(kind){
  mktState.sectorType = kind;
  document.querySelectorAll('#mktSectorTabs button').forEach(function(b){ b.className = b.getAttribute('data-kind') === kind ? 'on' : ''; });
  if(mktState.sector && kind === 'concept' && mktState.sector.indexOf('行业') === 0) mktState.sector = '';
  marketLoadSectors();
}

function marketRenderSectors(){
  var host = $('mktSectorGrid'); if(!host) return;
  var rows = (mktState.sectors[mktState.sectorType] || []).slice(0, 30);
  if(!rows.length){ host.innerHTML = '<div class="hint">暂无板块数据</div>'; return; }
  var h = '';
  rows.forEach(function(s){
    var updown = (s.up || s.down) ? ('<span class="up">涨 ' + s.up + '</span><span class="down">跌 ' + s.down + '</span>') : '<span>' + (s.count || 0) + ' 只</span>';
    h += '<div class="mkt-sector' + (mktState.sectorCode === s.code ? ' on' : '') + '" data-code="' + mktEsc(s.code) + '" data-name="' + mktEsc(s.name) + '" onclick="marketSelectSector(this.dataset.code,this.dataset.name)">' +
      '<div class="h"><span class="n">' + mktEsc(s.name) + '</span><span class="p ' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</span></div>' +
      '<div class="s">' + updown + '<span>' + mktEsc(s.leader || '') + '</span></div></div>';
  });
  host.innerHTML = h;
}

function marketSelectSector(code, name){
  if(mktState.sectorCode === code){
    mktState.sector = '';
    mktState.sectorCode = '';
  } else {
    mktState.sector = name;
    mktState.sectorCode = code;
  }
  mktState.tab = 'all';
  mktState.page = 1;
  mktState.q = '';
  var search = $('mktSearch'); if(search) search.value = '';
  document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === 'all' ? 'on' : ''; });
  marketRenderSectors();
  marketLoadRank();
  setTimeout(function(){var tabs = $('mktTabs'); var panel = tabs && tabs.closest ? tabs.closest('.mkt-panel') : null; if(panel && panel.scrollIntoView) panel.scrollIntoView({block:'start', behavior:'smooth'});}, 60);
}

async function marketLoadRank(silent){
  try{
    var r = await api(mktBuildRankQuery());
    var res = r.result || {};
    mktState.rows = res.rows || [];
    mktState.total = res.total || 0;
    mktState.rankMeta = res;
    marketRenderRows(res);
    if(mktState.tab === 'daily'){
      mktState.hot = (res.rows || []).slice(0, 8);
      marketRenderHot();
    }
  }catch(e){
    mktState.rows = [];
    mktState.total = 0;
    mktState.rankMeta = null;
    if(!silent) toast(e.message || '榜单加载失败', true);
    var tb = $('mktTable'); if(tb) tb.innerHTML = '<tr><td colspan="12" class="hint">榜单暂不可用：' + mktEsc(e.message) + '</td></tr>';
    var meta = $('mktRankMeta'); if(meta) meta.innerHTML = '<span class="down">加载失败</span>';
    marketRenderPager({page:mktState.page,size:mktState.size,total:0});
  }
}

function marketRenderHot(){
  var host = $('mktHotStrip'); if(!host) return;
  var h = '<span class="cap">热点追踪</span>';
  (mktState.hot || []).forEach(function(s){
    h += '<span class="tag" onclick="marketInspect(\'' + s.code + '\')">' + mktEsc(s.name) + ' <b class="' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</b></span>';
  });
  host.innerHTML = h + '<span class="hint" id="mktHotHint">点击查看检查器</span>';
}

function marketRenderRows(res){
  var host = $('mktTable'); if(!host) return;
  var rows = res.rows || [];
  if(!rows.length){ host.innerHTML = '<tr><td colspan="12" class="hint">当前筛选下没有股票，试试放开 ST/新股/停牌或清除板块筛选。</td></tr>'; marketRenderPager(res); return; }
  var h = '';
  rows.forEach(function(s, i){
    var heat = Math.max(0, Math.min(100, s.heat_score || 0));
    h += '<tr data-code="' + s.code + '" onclick="marketInspect(this.dataset.code)">' +
      '<td class="rk">' + (s.rank || ((res.page||1)-1)*(res.size||100)+i+1) + '</td>' +
      '<td><div class="nm">' + mktEsc(s.name) + '</div><div class="cd">' + mktEsc(s.code) + ' · ' + mktEsc(s.board || s.market) + '</div></td>' +
      '<td class="num ' + mktCls(s.pct) + '">' + mktNum(s.price) + '</td>' +
      '<td><span class="chg ' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</span></td>' +
      '<td class="num">' + mktShort(s.amount) + '</td>' +
      '<td class="num">' + (s.turnover > 0 ? fmt(s.turnover,1) + '%' : '--') + '</td>' +
      '<td class="num">' + (s.volume_ratio > 0 ? fmt(s.volume_ratio,2) : '--') + '</td>' +
      '<td class="num">' + (s.pe > 0 ? fmt(s.pe,1) : '--') + '</td>' +
      '<td class="num ' + mktCls(s.main_inflow_ratio) + '">' + (s.main_inflow_ratio ? mktPct(s.main_inflow_ratio) : '--') + '</td>' +
      '<td><span class="heat"><span class="mkt-heat-bar"><i style="width:' + heat.toFixed(0) + '%"></i></span><span class="num">' + fmt(heat,0) + '</span></span></td>' +
      '<td><span class="mkt-risk" title="' + mktEsc((s.risk_tags || []).join(' / ')) + '">' + mktEsc((s.risk_tags || [])[0] || '') + '</span></td>' +
      '<td><div style="display:flex;gap:4px;justify-content:flex-end" onclick="event.stopPropagation()">' +
        '<button class="btn btn-ghost mini" onclick="marketInspect(\'' + s.code + '\')">详情</button>' +
        '<button class="btn btn-ghost mini" onclick="marketTrade(\'' + s.code + '\')">交易</button></div></td></tr>';
  });
  host.innerHTML = h;
  marketRenderPager(res);
  var meta = $('mktRankMeta');
  if(meta) meta.innerHTML = mktTabName(res.tab || mktState.tab) + ' · ' + fmt(res.total || 0,0) + ' 只 · ' + (res.stale ? '<span class="down">延迟</span>' : (mktState.live ? '<span class="up">实时</span>' : '<span class="gold">快照</span>')) + (mktState.sector ? ' · ' + mktEsc(mktSectorLabel()) : '');
}

function marketRenderPager(res){
  var host = $('mktPager'); if(!host) return;
  res = res || {};
  var page = res.page || 1, size = res.size || mktState.size || 100, total = res.total || 0;
  var pages = Math.max(1, Math.ceil(total / size));
  var h = '<span class="meta">第 ' + page + ' / ' + pages + ' 页 · 共 ' + fmt(total,0) + ' 条</span><div class="pages">';
  h += '<button class="btn btn-ghost mini" ' + (page <= 1 ? 'disabled' : '') + ' onclick="marketGoPage(' + (page-1) + ')">上一页</button>';
  var start = Math.max(1, page - 2), end = Math.min(pages, start + 4); start = Math.max(1, end - 4);
  for(var i = start; i <= end; i++){ h += '<button class="btn ' + (i === page ? 'primary' : 'btn-ghost') + ' mini" onclick="marketGoPage(' + i + ')">' + i + '</button>'; }
  h += '<button class="btn btn-ghost mini" ' + (page >= pages ? 'disabled' : '') + ' onclick="marketGoPage(' + (page+1) + ')">下一页</button></div>';
  host.innerHTML = h;
}

function marketGoPage(p){
  if(p < 1) return;
  mktState.page = p;
  marketLoadRank();
}

function marketSetTab(tab){
  mktState.tab = tab;
  mktState.page = 1;
  // 页签视为一次新的榜单视图：搜索词与板块筛选同时清空，避免组合出空结果。
  mktState.q = '';
  mktState.sector = '';
  mktState.sectorCode = '';
  var search = $('mktSearch'); if(search) search.value = '';
  mktSaveFilters();
  marketRenderSectors();
  document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === tab ? 'on' : ''; });
  marketLoadRank();
}

function marketSearchInput(){
  clearTimeout(mktSearchTimer);
  mktSearchTimer = setTimeout(function(){
    mktState.q = ($('mktSearch') && $('mktSearch').value || '').trim();
    mktState.page = 1;
    if(mktState.q){
      mktState.tab = 'all';
      mktState.sector = '';
      mktState.sectorCode = '';
      marketRenderSectors();
      document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === 'all' ? 'on' : ''; });
    }
    mktSaveFilters();
    marketLoadRank();
  }, 380);
}

function marketFilterChange(){
  mktState.q = ($('mktSearch') && $('mktSearch').value || '').trim();
  mktState.board = $('mktBoard') ? $('mktBoard').value : '';
  mktState.exST = $('mktExST') ? $('mktExST').checked : true;
  mktState.exNew = $('mktExNew') ? $('mktExNew').checked : true;
  mktState.exHalt = $('mktExHalt') ? $('mktExHalt').checked : true;
  mktState.size = $('mktSize') ? parseInt($('mktSize').value, 10) || 100 : 100;
  mktState.page = 1;
  mktSaveFilters();
  marketLoadRank();
}

function marketResetFilters(){
  mktState.q = ''; mktState.board = ''; mktState.sector = ''; mktState.sectorCode = ''; mktState.tab = 'hot'; mktState.page = 1; mktState.size = 100;
  mktState.exST = true; mktState.exNew = true; mktState.exHalt = true;
  if($('mktSearch')) $('mktSearch').value = '';
  if($('mktBoard')) $('mktBoard').value = '';
  if($('mktExST')) $('mktExST').checked = true;
  if($('mktExNew')) $('mktExNew').checked = true;
  if($('mktExHalt')) $('mktExHalt').checked = true;
  if($('mktSize')) $('mktSize').value = '100';
  document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === 'hot' ? 'on' : ''; });
  mktSaveFilters();
  marketRenderSectors();
  marketLoadRank();
}

async function marketLoadRadar(){
  try{
    var kinds = ['risk','confidence','speculation','long'];
    var arr = await Promise.all(kinds.map(function(k){ return api('/api/market/radar?type=' + k + '&limit=6'); }));
    kinds.forEach(function(k, i){ mktState.radar[k] = (arr[i] && arr[i].items) || []; });
    marketRenderRadar();
  }catch(e){
    var host = $('mktRadar'); if(host) host.innerHTML = '<div class="hint">策略雷达暂不可用：' + mktEsc(e.message) + '</div>';
  }
}

function marketRenderRadar(){
  var host = $('mktRadar'); if(!host) return;
  var conf = [
    {k:'risk', cls:'risk', title:'危险股票预估', sub:'风险分越高越危险'},
    {k:'confidence', cls:'conf', title:'资金信心预估', sub:'资金 + 估值 + 趋势'},
    {k:'speculation', cls:'spec', title:'短线投机预估', sub:'振幅 + 换手 + 热度'},
    {k:'long', cls:'long', title:'长期持有预估', sub:'市值 + 估值 + 稳定'}
  ];
  var h = '';
  conf.forEach(function(c){
    var items = (mktState.radar[c.k] || []).slice(0, 6);
    h += '<div class="mkt-radar ' + c.cls + '"><div class="rh"><span class="rt">' + c.title + '</span><span class="rs">' + c.sub + '</span></div><div class="rlist">';
    if(!items.length){ h += '<div class="hint">暂无数据</div>'; }
    items.forEach(function(s){
      h += '<div class="ritem" onclick="marketInspect(\'' + s.code + '\')"><span class="rk2">' + s.rank + '</span><span class="rn">' + mktEsc(s.name) + '</span><span class="rp ' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</span><span class="rb">' + fmt(s.score,0) + '分</span></div>';
    });
    h += '</div></div>';
  });
  host.innerHTML = h;
}

async function marketInspect(code, quiet){
  if(!code) return;
  var stamp = $('mktInsStamp'); if(stamp) stamp.innerText = '加载中…';
  try{
    var r = await api('/api/market/stock?code=' + encodeURIComponent(code));
    mktIns = r.stock;
    marketRenderInspector(mktIns);
    document.querySelectorAll('#mktTable tbody tr').forEach(function(tr){ tr.className = tr.getAttribute('data-code') === code ? 'on' : ''; });
  }catch(e){
    if(!quiet) toast(e.message || '个股快照加载失败', true);
    if(stamp) stamp.innerText = '加载失败';
  }
}

function marketRenderInspector(s){
  var host = $('mktInsBody'); if(!host) return;
  var stamp = $('mktInsStamp'); if(stamp) stamp.innerText = s.tradeable ? '可交易' : '仅研究';
  var sd = s.score_details || {};
  function scoreBlock(key, label, color){
    var d = sd[key] || {};
    return '<div class="mkt-score"><div class="sh"><span>' + label + '</span><b style="color:' + color + '">' + fmt(d.score || 0,0) + '</b></div><div class="sb"><i style="width:' + Math.max(2,Math.min(100,d.score || 0)) + '%;background:' + color + '"></i></div><div class="sr">' + mktEsc((d.reasons || []).join(' · ') || '—') + '</div></div>';
  }
  var tags = '';
  (s.risk_tags || []).slice(0,5).forEach(function(t){ tags += '<span class="tag" style="border-color:rgba(255,77,109,.3);color:#ff9db0">' + mktEsc(t) + '</span>'; });
  if(!tags) tags = '<span class="tag" style="border-color:rgba(32,211,164,.3);color:var(--down)">未触发风险标签</span>';
  var conc = (s.concepts || []).slice(0,4).map(function(c){ return '<span class="tag">' + mktEsc(c) + '</span>'; }).join('');
  var h = '<div class="mkt-ins-head"><div><div class="mkt-ins-name">' + mktEsc(s.name) + '</div><div class="mkt-ins-code">' + mktEsc(s.code) + ' · ' + mktEsc(s.board || '') + (s.industry ? ' · ' + mktEsc(s.industry) : '') + '</div></div>' +
    '<div class="mkt-ins-price"><b class="' + mktCls(s.pct) + '">' + mktNum(s.price) + '</b><span class="' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</span></div></div>' +
    '<div class="mkt-ins-tags">' + tags + conc + '</div>' +
    '<div class="mkt-ins-stats">' +
      '<div class="mkt-ins-stat"><span>今开</span><b>' + mktNum(s.open) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>最高</span><b>' + mktNum(s.high) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>最低</span><b>' + mktNum(s.low) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>成交额</span><b>' + mktShort(s.amount) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>换手率</span><b>' + (s.turnover ? fmt(s.turnover,1) + '%' : '--') + '</b></div>' +
      '<div class="mkt-ins-stat"><span>量比</span><b>' + (s.volume_ratio ? fmt(s.volume_ratio,2) : '--') + '</b></div>' +
      '<div class="mkt-ins-stat"><span>市盈率</span><b>' + (s.pe > 0 ? fmt(s.pe,1) : '--') + '</b></div>' +
      '<div class="mkt-ins-stat"><span>流通市值</span><b>' + mktShort(s.float_cap) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>60日 / 年初</span><b class="' + mktCls(s.pct60) + '">' + mktPct(s.pct60) + ' / ' + mktPct(s.ytd) + '</b></div>' +
    '</div>' +
    scoreBlock('risk','危险度','#ff8fa3') + scoreBlock('confidence','资金信心','#37e2ff') + scoreBlock('speculation','短线投机','#ffc857') + scoreBlock('long','长期持有','#a78bfa') +
    '<div class="mkt-ins-actions"><button class="btn ' + (s.watchlisted ? 'btn-primary' : 'btn-ghost') + ' mini" onclick="marketToggleWatch(\'' + s.code + '\')">' + (s.watchlisted ? '已在自选' : '＋ 加自选') + '</button><button class="btn btn-primary mini" onclick="marketTrade(\'' + s.code + '\')">去交易</button></div>';
  host.innerHTML = h;
}

async function marketToggleWatch(code){
  if(!mktIns || mktIns.code !== code) return;
  var action = mktIns.watchlisted ? 'remove' : 'add';
  try{
    var r = await api('/api/watchlist', {method:'POST', body:{code:code, action:action}});
    S.watchlist = r.watchlist || [];
    S.watchlistLoaded = true;
    (S.watchlist || []).forEach(function(q){ if(q && q.code) S.quotes[q.code] = q; });
    mktIns.watchlisted = action === 'add';
    marketRenderInspector(mktIns);
    renderWatchlist();
    toast(action === 'add' ? '已加入自选' : '已移除自选');
  }catch(e){ toast(e.message || '自选操作失败', true); }
}

function marketTrade(code){
  if(typeof pickStock === 'function'){ pickStock(code); }
}
`
