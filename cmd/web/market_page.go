package main

const marketCSS = `
/* ===== v4.12.1 A股实时行情面板 ===== */
.mkt-wrap{display:flex;flex-direction:column;gap:12px;min-width:0}
.mkt-top{display:flex;align-items:flex-end;justify-content:space-between;gap:16px}
.mkt-kicker{font-size:12px;letter-spacing:2px;color:var(--dim);margin-bottom:5px}
.mkt-top h2{font-size:24px;letter-spacing:.6px;line-height:1.15}
.mkt-top .hint{margin-top:5px}
.mkt-top-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap;justify-content:flex-end}
.mkt-cd{position:relative;display:inline-flex;align-items:center;gap:5px;height:26px;padding:0 10px;border:1px solid var(--line);border-radius:999px;font-size:12px;color:var(--muted);background:rgba(255,255,255,.03);overflow:hidden;white-space:nowrap}
.mkt-cd b{font-family:var(--mono);font-size:13px;font-weight:700;color:var(--cyan);min-width:18px;text-align:right;line-height:1}
.mkt-cd .u{font-size:12px;color:var(--dim)}
.mkt-cd .bar{position:absolute;left:0;bottom:0;height:2px;width:100%;background:linear-gradient(90deg,var(--cyan),var(--blue));transition:width .3s linear}
.mkt-cd.soon b{color:var(--gold)}
.mkt-cd.soon .bar{background:var(--gold)}
.mkt-live{display:inline-flex;align-items:center;gap:6px;height:26px;padding:0 9px;border:1px solid var(--line);border-radius:999px;font-size:12px;color:var(--muted);background:rgba(255,255,255,.03)}
.mkt-live i{width:6px;height:6px;border-radius:50%;background:var(--up);box-shadow:0 0 10px var(--up);animation:mktPulse 1.6s infinite}
.mkt-live.snapshot i{background:#ffbf69;box-shadow:0 0 10px #ffbf69;animation:none}
.mkt-live.stale i{background:#ff6b7a;box-shadow:0 0 10px #ff6b7a;animation:none}
@keyframes mktPulse{0%,100%{opacity:.45}50%{opacity:1}}
.mkt-index-grid{--auto-grid-min:190px;--auto-grid-gap:8px}
.mkt-index{padding:12px 13px;border:1px solid var(--line);border-radius:12px;background:linear-gradient(150deg,rgba(19,34,53,.86),rgba(9,17,29,.86));position:relative;overflow:hidden}
.mkt-index:after{content:"";position:absolute;right:-28px;top:-28px;width:72px;height:72px;border-radius:50%;background:rgba(55,226,255,.09);filter:blur(18px)}
.mkt-index .nm{display:flex;align-items:center;justify-content:space-between;font-family:"Microsoft YaHei","Noto Sans SC","PingFang SC",sans-serif;font-size:12px;color:var(--muted)}
.mkt-index .px{font-size:21px;font-weight:800;margin-top:6px;letter-spacing:.3px}
.mkt-index .sub{display:flex;justify-content:space-between;gap:6px;margin-top:4px;font-size:12px;color:var(--dim)}
.mkt-kpi-grid{--auto-grid-min:170px;--auto-grid-gap:8px}
.mkt-kpi{padding:13px 15px;border:1px solid var(--line);border-radius:12px;background:linear-gradient(160deg,rgba(17,29,47,.92),rgba(8,15,27,.9))}
.mkt-kpi .k{display:flex;justify-content:space-between;align-items:center;font-size:12px;letter-spacing:1px;color:var(--muted)}
.mkt-kpi .v{font-size:25px;font-weight:800;margin-top:7px;line-height:1}
.mkt-kpi .s{font-size:12px;color:var(--dim);margin-top:6px}
.mkt-kpi .bar{height:4px;border-radius:99px;background:rgba(255,255,255,.06);margin-top:10px;overflow:hidden}
.mkt-kpi .bar i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--cyan),var(--blue))}
.mkt-layout{display:grid;grid-template-columns:minmax(0,1fr) 552px;gap:12px;align-items:start}
.mkt-main{display:flex;flex-direction:column;gap:12px;min-width:0}
.mkt-main>.mkt-pulse-panel{order:1}
.mkt-main>.mkt-lookup-panel{order:2}
.mkt-main>.mkt-rank-panel{order:3}
.mkt-main>.mkt-sector-panel{order:4}
.mkt-main>.mkt-radar-panel{order:5}
.mkt-side{display:flex;flex-direction:column;gap:12px;position:sticky;top:0}
.mkt-panel{padding:14px 16px}
.mkt-panel-head{display:flex;align-items:center;gap:10px;margin-bottom:11px;flex-wrap:wrap}
.mkt-panel-head h3{margin:0}
.mkt-panel-head .sub{margin-left:auto;font-size:12px;color:var(--dim);font-weight:400}
.mkt-hot-limit{display:none;align-items:center;gap:5px;font-size:12px;color:var(--dim);white-space:nowrap;flex:none}
.mkt-hot-limit.on{display:inline-flex}
.mkt-hot-limit .cap{color:var(--muted)}
.mkt-hot-size{width:64px!important;min-width:64px!important;height:36px!important;min-height:36px!important;padding:0 7px!important;text-align:center;font-size:12px!important;flex:none}
.mkt-hot-limit .u{color:var(--muted);font-size:12px}
.mkt-filter .mkt-size.is-hidden{display:none!important}
.mkt-lookup-panel{margin-top:0}
.mkt-lookup-tools{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin:0 0 9px}
.mkt-lookup-tools .cap{font-size:12px;font-weight:700;letter-spacing:.6px;color:var(--cyan);white-space:nowrap}
.mkt-lookup-tools .spacer{flex:1}
.mkt-lookup-tools select.mkt-size{width:108px;min-width:108px;flex:0 0 108px;padding-right:26px}
.mkt-pulse-grid{display:grid;grid-template-columns:1.35fr 1fr 1fr;gap:12px;align-items:stretch}
.mkt-pulse-box{border:1px solid var(--line-soft);border-radius:10px;padding:10px 12px;background:rgba(255,255,255,.02)}
.mkt-pulse-box .cap{display:flex;justify-content:space-between;font-size:12px;color:var(--muted);margin-bottom:8px}
.mkt-breadth{display:flex;height:12px;border-radius:99px;overflow:hidden;background:rgba(255,255,255,.05)}
.mkt-breadth i{display:block;height:100%}
.mkt-breadth .u{background:linear-gradient(90deg,#ff4d6d,#ff8a5c)}
.mkt-breadth .f{background:#3a4b62}
.mkt-breadth .d{background:linear-gradient(90deg,#20d3a4,#4d8dff)}
.mkt-pulse-stats{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin-top:10px}
.mkt-pulse-stat{display:flex;justify-content:space-between;font-size:12px;color:var(--dim)}
.mkt-pulse-stat b{font-size:12px;color:var(--text);font-weight:700}
.mkt-temp{display:flex;align-items:center;gap:12px}
.mkt-temp-ring{width:72px;height:72px;flex:none;border-radius:50%;display:grid;place-items:center;border:1px solid rgba(55,226,255,.3);background:radial-gradient(circle,rgba(55,226,255,.12),transparent 65%)}
.mkt-temp-ring b{font-size:26px;line-height:1}
.mkt-temp-ring small{display:block;font-size:12px;color:var(--dim);margin-top:2px}
.mkt-temp .lbl{font-size:13px;font-weight:700}
.mkt-temp .hint{margin-top:4px}
.mkt-sector-tabs{margin:0 0 0 auto;padding:0;background:transparent;gap:4px}
.mkt-sector-tabs button{height:26px!important;min-height:26px!important;padding:0 9px!important;border:1px solid var(--line)!important;border-radius:6px!important;font-size:12px!important}
.mkt-sector-tabs button.on{border-color:rgba(55,226,255,.4)!important;background:rgba(55,226,255,.12)!important;color:var(--cyan)!important}
.mkt-sector-grid{--auto-grid-min:158px;--auto-grid-gap:7px}
.mkt-sector{text-align:left;border:1px solid var(--line-soft);border-radius:9px;padding:9px 10px;background:rgba(255,255,255,.025);cursor:pointer;transition:.15s;min-width:0}
.mkt-sector:hover{border-color:rgba(55,226,255,.38);background:rgba(55,226,255,.06)}
.mkt-sector.on{border-color:rgba(55,226,255,.55);box-shadow:inset 0 0 0 1px rgba(55,226,255,.15)}
.mkt-sector .h{display:flex;justify-content:space-between;gap:5px;align-items:baseline}
.mkt-sector .n{font-size:12px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-sector .p{font-size:13px;font-weight:800;white-space:nowrap}
.mkt-sector .s{display:flex;justify-content:space-between;gap:4px;margin-top:5px;font-size:12px;color:var(--dim)}
.mkt-tabs{margin:0 0 10px;padding:3px;background:rgba(255,255,255,.025);overflow:auto;scrollbar-width:none}
.mkt-tabs::-webkit-scrollbar{display:none}
.mkt-tabs button{flex:0 0 auto;height:30px!important;min-height:30px!important;padding:0 11px!important;border-radius:7px!important}
.mkt-tabs button.on{background:rgba(55,226,255,.14)!important;color:var(--cyan)!important;box-shadow:inset 0 0 0 1px rgba(55,226,255,.24)}
.mkt-hot-strip{display:flex;align-items:center;gap:6px;flex-wrap:wrap;margin:0 0 10px;min-height:22px}
.mkt-hot-strip .cap{font-size:12px;color:var(--dim);margin-right:2px}
.mkt-hot-strip .tag{cursor:pointer;border:1px solid var(--line);background:rgba(255,255,255,.035);color:var(--muted)}
.mkt-hot-strip .tag:hover{border-color:rgba(55,226,255,.42);color:var(--cyan)}
.mkt-lookup{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:9px 10px;margin:0 0 9px;border:1px solid rgba(55,226,255,.18);border-radius:9px;background:rgba(55,226,255,.035)}
.mkt-lookup .cap{font-size:12px;font-weight:700;letter-spacing:.6px;color:var(--cyan);white-space:nowrap}
.mkt-lookup .input{width:320px;min-width:220px;flex:0 1 320px}
.mkt-lookup .btn{flex:none;white-space:nowrap}
.mkt-lookup .hint{font-size:12px;color:var(--dim);margin-left:auto;text-align:right}
.mkt-filter{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-bottom:9px}
.mkt-filter .input{width:190px;flex:0 0 190px}
.mkt-filter select{width:110px;flex:0 0 110px}
.mkt-filter select.mkt-size{width:108px;min-width:108px;flex:0 0 108px;padding-right:26px}
.mkt-filter .mkt-reset{flex:none;min-width:52px;white-space:nowrap}
.mkt-filter label{display:inline-flex;align-items:center;gap:5px;font-size:12px;color:var(--muted);cursor:pointer;white-space:nowrap}
.mkt-filter .spacer{flex:1}
.mkt-table-wrap{border:1px solid var(--line-soft);border-radius:10px;overflow:auto;max-height:680px;background:rgba(5,11,20,.55)}
.mkt-table{width:100%;min-width:1040px;border-collapse:separate;border-spacing:0;table-layout:fixed}
.mkt-table th{position:sticky;top:0;z-index:2;background:#0b1727;color:var(--muted);font-size:12px;font-weight:600;letter-spacing:.4px;text-align:right;padding:9px 8px;border-bottom:1px solid var(--line);white-space:nowrap}
.mkt-table th:first-child,.mkt-table th:nth-child(2){text-align:left}
.mkt-table td{padding:8px;border-bottom:1px solid rgba(40,66,95,.34);font-size:12px;text-align:right;vertical-align:middle}
.mkt-table td:first-child,.mkt-table td:nth-child(2){text-align:left}
.mkt-table tbody tr{cursor:pointer;transition:background .12s}
.mkt-table tbody tr:hover{background:rgba(55,226,255,.055)}
.mkt-table tbody tr.on{background:rgba(55,226,255,.09)}
.mkt-table .rk{color:var(--dim);font-size:12px;width:38px}
.mkt-table .nm{font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-table .cd{font-size:12px;color:var(--dim);margin-top:2px}
.mkt-table .chg{font-weight:700}
.mkt-table .heat{display:inline-flex;align-items:center;gap:5px;justify-content:flex-end;white-space:nowrap}
.mkt-heat-bar{width:38px;height:4px;border-radius:99px;background:rgba(255,255,255,.08);overflow:hidden;display:inline-block}
.mkt-heat-bar i{display:block;height:100%;background:linear-gradient(90deg,var(--blue),var(--cyan));border-radius:99px}
.mkt-risk{display:inline-block;max-width:96px;font-size:12px;line-height:1.4;color:#ff9db0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-pager{display:flex;align-items:center;gap:6px;justify-content:space-between;margin-top:9px;flex-wrap:wrap}
.mkt-pager .meta{font-size:12px;color:var(--dim)}
.mkt-pager .pages{display:flex;gap:5px;align-items:center}
.mkt-pager button{height:26px!important;min-height:26px!important;padding:0 8px!important;font-size:12px!important}
.mkt-radar-grid{--auto-grid-min:210px;--auto-grid-gap:8px}
.mkt-radar{border:1px solid var(--line-soft);border-radius:10px;padding:10px 11px;background:rgba(255,255,255,.02);min-width:0}
.mkt-radar .rh{display:flex;justify-content:space-between;align-items:center;margin-bottom:7px}
.mkt-radar .rt{font-size:12px;font-weight:700}
.mkt-radar .rs{font-size:12px;color:var(--dim)}
.mkt-radar .rlist{display:flex;flex-direction:column;gap:1px}
.mkt-radar .ritem{display:flex;align-items:center;gap:7px;padding:4px 2px;border-radius:5px;cursor:pointer}
.mkt-radar .ritem:hover{background:rgba(55,226,255,.06)}
.mkt-radar .rk2{width:16px;font-size:12px;color:var(--dim);flex:none}
.mkt-radar .rn{font-size:12px;flex:1;min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-radar .rp{font-size:12px;font-weight:700;flex:none}
.mkt-radar .rb{font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-radar.risk .rt{color:#ff8fa3}.mkt-radar.conf .rt{color:var(--cyan)}.mkt-radar.spec .rt{color:var(--gold)}.mkt-radar.long .rt{color:var(--purple)}
.mkt-inspector{position:relative}
.mkt-panel.mkt-inspector{padding:12px 14px}
.mkt-inspector .mkt-panel-head{margin-bottom:8px}
.mkt-ins-empty{padding:20px 4px;text-align:center;color:var(--dim);font-size:12px;line-height:1.8}
.mkt-ins-head{display:flex;align-items:flex-start;justify-content:space-between;gap:8px}
.mkt-ins-name{font-size:16px;font-weight:800}
.mkt-ins-code{font-size:12px;color:var(--dim);margin-top:3px}
.mkt-ins-price{text-align:right}
.mkt-ins-price b{font-size:22px;line-height:1}
.mkt-ins-price span{display:block;font-size:12px;margin-top:3px}
.mkt-ins-stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:5px;margin:8px 0}
.mkt-ins-stat{padding:5px 7px;border:1px solid var(--line-soft);border-radius:7px;background:rgba(255,255,255,.02);min-width:0;overflow:hidden}
.mkt-ins-stat span{display:block;font-size:12px;line-height:1.25;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-ins-stat b{display:block;font-size:12px;line-height:1.25;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-ins-tags{display:flex;gap:4px;flex-wrap:wrap;margin:2px 0 8px}
.mkt-ins-advice{margin:7px 0 9px;padding:8px 9px;border:1px solid var(--line-soft);border-left:3px solid var(--muted);border-radius:9px;background:rgba(255,255,255,.022)}
.mkt-ins-advice.danger{border-left-color:#ff6b7a;background:linear-gradient(180deg,rgba(255,77,109,.08),rgba(255,255,255,.015))}
.mkt-ins-advice.warn{border-left-color:var(--gold);background:linear-gradient(180deg,rgba(255,200,87,.07),rgba(255,255,255,.015))}
.mkt-ins-advice.neutral{border-left-color:var(--cyan);background:linear-gradient(180deg,rgba(55,226,255,.05),rgba(255,255,255,.015))}
.mkt-ins-advice.good{border-left-color:var(--purple);background:linear-gradient(180deg,rgba(167,139,250,.08),rgba(255,255,255,.015))}
.mia-head{display:flex;align-items:baseline;gap:7px;flex-wrap:wrap;margin-bottom:3px}
.mia-kicker{font-size:11px;color:var(--dim);letter-spacing:1px}
.mia-head b{font-size:14px;font-weight:800;color:var(--text)}
.mia-head em{font-style:normal;font-size:11px;color:var(--dim)}
.mkt-ins-advice.danger .mia-head b{color:#ff9db0}
.mkt-ins-advice.warn .mia-head b{color:var(--gold)}
.mkt-ins-advice.neutral .mia-head b{color:var(--cyan)}
.mkt-ins-advice.good .mia-head b{color:var(--purple)}
.mia-line{font-size:12px;font-weight:600;color:#dbe9ff;line-height:1.5}
.mia-sum{font-size:12px;color:var(--muted);line-height:1.5;margin-top:2px}
.mia-reasons{list-style:none;margin:5px 0 0;padding:0;display:grid;gap:1px}
.mia-reasons li{position:relative;padding-left:11px;font-size:12px;color:var(--muted);line-height:1.45}
.mia-reasons li:before{content:'';position:absolute;left:0;top:.68em;width:4px;height:4px;border-radius:50%;background:var(--dim)}
.mia-action{display:flex;gap:8px;align-items:flex-start;margin-top:5px;padding-top:5px;border-top:1px dashed var(--line-soft);font-size:12px;line-height:1.45}
.mia-action b{flex:none;color:var(--gold);font-weight:600}
.mia-action span{color:var(--muted)}
.mia-note{font-size:11px;color:var(--dim);line-height:1.4;margin-top:3px}
.mkt-ins-flow{margin:2px 0 4px;border:1px solid var(--line-soft);border-radius:8px;padding:7px 9px;background:rgba(255,255,255,.018)}
.mkt-ins-flow .mif-h{display:flex;align-items:baseline;justify-content:space-between;gap:8px;font-size:12px;color:var(--muted);font-weight:600;margin-bottom:4px}
.mkt-ins-flow .mif-h em{font-style:normal;color:var(--dim);font-weight:400;font-size:12px}
.mkt-ins-flow .mif-row{display:grid;grid-template-columns:44px minmax(0,1fr) 76px 52px;align-items:center;gap:6px;font-size:12px;padding:1px 0}
.mkt-ins-flow .mif-row>span{color:var(--dim);white-space:nowrap}
.mkt-ins-flow .mif-bar{height:4px;border-radius:99px;background:rgba(255,255,255,.06);position:relative;overflow:hidden}
.mkt-ins-flow .mif-bar i{position:absolute;top:0;bottom:0;border-radius:99px}
.mkt-ins-flow .mif-bar i.up{left:50%;background:linear-gradient(90deg,rgba(255,107,122,.42),var(--up))}
.mkt-ins-flow .mif-bar i.down{right:50%;background:linear-gradient(270deg,rgba(32,211,164,.42),var(--down))}
.mkt-ins-flow .mif-bar u{position:absolute;left:50%;top:-1px;bottom:-1px;width:1px;background:rgba(255,255,255,.24)}
.mkt-ins-flow .mif-row b{font-weight:600;text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap}
.mkt-ins-flow .mif-row small{text-align:right;white-space:nowrap}
.mkt-f10{margin-top:10px;padding-top:8px;border-top:1px dashed var(--line-soft)}
.mkt-f10-h{font-size:12px;color:var(--muted);font-weight:700;margin-bottom:4px}
.mkt-f10-sub{font-size:12px;color:var(--dim);margin-bottom:4px}
.mkt-f10-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:5px;margin-bottom:6px}
.mkt-f10-grid div{padding:4px 6px;border:1px solid var(--line-soft);border-radius:6px;background:rgba(255,255,255,.02)}
.mkt-f10-grid span{display:block;font-size:12px;color:var(--dim)}
.mkt-f10-grid b{display:block;font-size:12px;margin-top:1px}
.mkt-f10-row{display:flex;justify-content:space-between;gap:8px;font-size:12px;color:var(--muted);padding:2px 0}
.mkt-f10-row b{font-weight:600;color:var(--text)}
.mkt-scores-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:3px 9px;margin-top:4px;align-items:start}
.mkt-score{min-width:0;padding:6px 8px;border:1px solid var(--line-soft);border-radius:8px;background:rgba(255,255,255,.018)}
.mkt-score .sh{display:flex;justify-content:space-between;gap:6px;font-size:12px;color:var(--muted);margin-bottom:3px}
.mkt-score .sh b{font-weight:700}
.mkt-score .sb{height:4px;border-radius:99px;background:rgba(255,255,255,.07);overflow:hidden}
.mkt-score .sb i{display:block;height:100%;border-radius:99px}
.mkt-score .sr{font-size:12px;color:var(--dim);margin-top:3px;line-height:1.4;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}
.mkt-ins-actions{display:flex;gap:6px;margin-top:9px}
.mkt-ins-actions .btn{flex:1}
.mkt-guide{padding:12px 14px}
.mkt-guide .gi{display:flex;gap:8px;align-items:flex-start;font-size:12px;color:var(--muted);line-height:1.6;margin-top:7px}
.mkt-guide .gi b{color:var(--cyan);flex:none}
.mkt-foot{display:flex;justify-content:space-between;gap:12px;flex-wrap:wrap;font-size:12px;color:var(--dim);padding:2px 2px 0;line-height:1.6}
.mkt-foot b{color:var(--muted);font-weight:400}
@media(max-width:1580px){
  .mkt-layout{grid-template-columns:minmax(0,1fr) 495px}
}
@media(max-width:1320px){
  .mkt-layout{grid-template-columns:1fr}
  .mkt-side{position:static;order:0;display:grid;grid-template-columns:1fr 1fr;align-items:start}
  .mkt-pulse-grid{grid-template-columns:1fr 1fr}
  .mkt-pulse-box:last-child{grid-column:1/-1}
}
@media(max-width:980px){
  .mkt-kpi-grid{--auto-grid-min:150px}
  .mkt-sector-grid{--auto-grid-min:146px}
  .mkt-radar-grid{--auto-grid-min:190px}
  .mkt-side{grid-template-columns:1fr}
  .mkt-top{align-items:flex-start;flex-direction:column}
  .mkt-top-actions{justify-content:flex-start}
  .mkt-lookup .input{flex:1 0 100%;width:100%}
  .mkt-lookup .hint{margin-left:0;text-align:left}
}
@media(max-width:620px){
  .mkt-index-grid{--auto-grid-min:158px}
  .mkt-kpi-grid{--auto-grid-min:132px}
  .mkt-sector-grid{--auto-grid-min:132px}
  .mkt-radar-grid{--auto-grid-min:300px}
  .mkt-ins-stats{grid-template-columns:repeat(2,minmax(0,1fr))}
}
`

const marketHTML = `
<section class="screen" id="s-market">
  <div class="mkt-wrap">
    <div class="mkt-top page-head ph-lg">
      <div class="ph-copy">
        <div class="mkt-kicker ph-kicker">MARKET / 全市场行情</div>
        <h2>股市实时行情面板</h2>
        <div class="hint ph-sub" id="mktMeta">正在连接全市场行情…</div>
      </div>
      <div class="mkt-top-actions ph-side">
        <span class="mkt-cd" id="mktCd" title="指数/榜单每 15 秒刷新；板块 30 秒、雷达 60 秒；手动刷新重新计时">
          <span>下次刷新</span><b id="mktCdNum">15</b><span class="u">s</span>
          <i class="bar" id="mktCdBar"></i>
        </span>
        <span class="mkt-live" id="mktLive"><i></i>连接中</span>
        <span class="tag" id="mktSource">数据源 --</span>
        <button class="btn btn-ghost mini" onclick="marketRefreshAll()">刷新全部</button>
      </div>
    </div>

    <div class="mkt-index-grid auto-grid" id="mktIndexes"><div class="hint">指数加载中…</div></div>
    <div class="mkt-kpi-grid auto-grid" id="mktKpis"></div>

    <div class="mkt-layout">
      <div class="mkt-main">
        <div class="card mkt-panel mkt-pulse-panel">
          <div class="mkt-panel-head"><h3><span class="dot"></span>市场脉搏</h3><span class="sub" id="mktPulseMeta">--</span></div>
          <div class="mkt-pulse-grid" id="mktPulse"><div class="hint">宽度与量能加载中…</div></div>
        </div>

        <div class="card mkt-panel mkt-sector-panel">
          <div class="mkt-panel-head">
            <h3><span class="dot"></span>板块热力</h3>
            <div class="tabs mkt-sector-tabs" id="mktSectorTabs">
              <button class="on" data-kind="industry" onclick="marketSetSectorKind('industry')">行业</button>
              <button data-kind="concept" onclick="marketSetSectorKind('concept')">概念</button>
            </div>
          </div>
          <div class="mkt-sector-grid auto-grid" id="mktSectorGrid"><div class="hint">板块加载中…</div></div>
        </div>

        <div class="card mkt-panel mkt-lookup-panel">
          <div class="mkt-panel-head">
            <h3><span class="dot"></span>全市场股票查询</h3>
            <span class="sub" id="mktLookupMeta">全量 A 股 · 不受交易资格限制</span>
          </div>
          <div class="mkt-lookup">
            <span class="cap">股票查询</span>
            <input class="input" id="mktLookupSearch" placeholder="代码 / 名称 / 拼音，如 600519、贵州茅台、gzmt" autocomplete="off" data-stock-suggest="filter" data-stock-universe="all" data-stock-submit="marketLookupSubmit" oninput="marketLookupInput()" onkeydown="marketLookupKey(event)">
            <button class="btn primary" onclick="marketLookupSubmit()">查询</button>
            <button class="btn" onclick="marketLookupClear()">清空</button>
            <span class="hint" id="mktLookupHint">输入关键词后查询；覆盖全部 A 股，是否可交易以详情为准</span>
          </div>
          <div class="mkt-lookup-tools">
            <span class="cap">查询结果</span>
            <span class="spacer"></span>
            <select class="mkt-size" id="mktLookupSize" onchange="marketLookupSizeChange()">
              <option value="50" selected>50 条/页</option>
              <option value="100">100 条/页</option>
            </select>
          </div>
          <div class="mkt-table-wrap">
            <table class="mkt-table">
              <thead><tr>
                <th style="width:38px">#</th><th style="width:136px">标的</th><th style="width:72px">现价</th><th style="width:72px">涨跌幅</th>
                <th style="width:86px">成交额</th><th style="width:64px">换手</th><th style="width:62px">量比</th><th style="width:64px">PE</th>
                <th style="width:86px">主力净占比</th><th style="width:92px">热度</th><th style="width:104px">风险标签</th><th style="width:108px">操作</th>
              </tr></thead>
              <tbody id="mktLookupTable"><tr><td colspan="12"><div class="empty"><b>尚未查询</b><span>输入代码、名称或拼音后点「查询」，结果按 50 条/页显示。</span></div></td></tr></tbody>
            </table>
          </div>
          <div class="mkt-pager" id="mktLookupPager"></div>
        </div>

        <div class="card mkt-panel mkt-rank-panel">
          <div class="mkt-panel-head">
            <h3><span class="dot"></span>行情榜单</h3>
            <label class="mkt-hot-limit" id="mktHotLimitWrap"><span class="cap">热度 TOP</span>
              <input class="mkt-hot-size" id="mktHotLimit" type="number" min="1" max="200" step="1" value="100" onchange="marketHotLimitChange()" onkeydown="marketHotLimitKey(event)">
              <span class="u">只</span>
            </label>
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
              <option value="100">100 条/页</option>
              <option value="50">50 条/页</option>
            </select>
            <button class="btn btn-ghost mini mkt-reset" onclick="marketResetFilters()">重置</button>
          </div>
          <div class="mkt-table-wrap">
            <table class="mkt-table">
              <thead><tr>
                <th style="width:38px">#</th><th style="width:136px">标的</th><th style="width:72px">现价</th><th style="width:72px">涨跌幅</th>
                <th style="width:86px">成交额</th><th style="width:64px">换手</th><th style="width:62px">量比</th><th style="width:64px">PE</th>
                <th style="width:86px">主力净占比</th><th style="width:92px">热度</th><th style="width:104px">风险标签</th><th style="width:108px">操作</th>
              </tr></thead>
              <tbody id="mktTable"><tr><td colspan="12"><div class="empty"><b>榜单加载中</b><span>正在读取全市场快照并按成交额排序…</span></div></td></tr></tbody>
            </table>
          </div>
          <div class="mkt-pager" id="mktPager"></div>
        </div>

        <div class="card mkt-panel mkt-radar-panel">
          <div class="mkt-panel-head"><h3><span class="dot"></span>四类策略雷达</h3><span class="sub">规则评分 · 非投资建议</span></div>
          <div class="mkt-radar-grid auto-grid" id="mktRadar"><div class="hint">雷达计算中…</div></div>
        </div>
      </div>

      <aside class="mkt-side">
        <div class="card mkt-panel mkt-inspector">
          <div class="mkt-panel-head"><h3><span class="dot"></span>个股检查器</h3><span class="sub" id="mktInsStamp">点击榜单查看</span></div>
          <div id="mktInsBody"><div class="mkt-ins-empty">从榜单、板块或热点追踪中选一只股票<br>查看价格、量能、四类评分与风险标签</div></div>
        </div>
        <div class="card mkt-panel mkt-guide">
          <div class="mkt-panel-head"><h3><span class="dot"></span>操作提示</h3></div>
          <div class="gi"><b>总纲</b><span>当前可见宽基指数决定市场方向，先看指数与温度，再看榜单。</span></div>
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
var mktState = { tab:'hot', page:1, size:100, hotLimit:100, board:'', sector:'', sectorCode:'', sectorType:'industry', exST:true, exNew:true, exHalt:true, hot:[], rows:[], total:0, overview:null, live:false, sectors:{industry:[],concept:[]}, radar:{risk:[],confidence:[],speculation:[],long:[]}, selected:'' };
var mktLookupState = { q:'', qLabel:'', raw:'', page:1, size:50, total:0, rows:[], loaded:false, loading:false, seq:0 };
var mktLookupSeq = 0;
var mktIns = null;
var mktTimer = null, mktTick = 0, mktBusy = false, mktRefreshAt = 0;
var MKT_REFRESH_SEC = 15;

function mktEsc(s){ return logEsc(s == null ? '' : String(s)); }
function mktNum(v, d){ return (v === null || v === undefined || isNaN(v)) ? '--' : fmt(v, d == null ? 2 : d); }
function mktShort(v){ return (v === null || v === undefined || !v) ? '--' : fmtShort(v); }
function mktPct(v){ if(v === null || v === undefined || isNaN(v)) return '--'; return (v > 0 ? '+' : '') + fmt(v, 2) + '%'; }
function mktCls(v){ return cls(v); }
function mktFlowMoney(v){ var n=Number(v)||0,a=Math.abs(n),s=n>0?'+':(n<0?'-':''); if(a>=1e8) return s+fmt(a/1e8,2)+'亿'; if(a>=1e4) return s+fmt(a/1e4,1)+'万'; return s+fmt(a,0); }
function marketFundFlowHtml(s){
  var h='<div class="mkt-ins-flow"><div class="mif-h"><span>资金流向</span><em>分档净额 · 占成交额</em></div>';
  var f=s&&s.fund_flow;
  if(!f) return h+'<div class="hint">当前数据源未提供分档资金流（新浪兜底或行情未就绪）</div></div>';
  var rows=[['主力','main'],['超大单','super'],['大单','big'],['中单','mid'],['小单','small']];
  var max=1; rows.forEach(function(r){ max=Math.max(max,Math.abs(Number(f[r[1]])||0)); });
  h+='<div class="mif-rows">'+rows.map(function(r){
    var v=Number(f[r[1]])||0,rt=Number(f[r[1]+'_ratio'])||0,w=Math.min(50,Math.abs(v)/max*50);
    var bar=v>=0?'<i class="up" style="width:'+w.toFixed(1)+'%"></i>':'<i class="down" style="width:'+w.toFixed(1)+'%"></i>';
    return '<div class="mif-row"><span>'+r[0]+'</span><div class="mif-bar"><u></u>'+bar+'</div><b class="'+mktCls(v)+'">'+mktFlowMoney(v)+'</b><small class="'+mktCls(rt)+'">'+mktPct(rt)+'</small></div>';
  }).join('')+'</div></div>';
  return h;
}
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
  var size = mktState.size;
  if(mktState.tab === 'hot' || mktState.tab === 'daily'){
    size = mktState.hotLimit || 100;
  }
  var p = ['tab=' + encodeURIComponent(mktState.tab), 'page=' + mktState.page, 'size=' + size];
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
  if(mktLookupState.loaded && mktLookupState.q) marketLookupLoad(true);
  mktTick++;
  if(mktTick % 2 === 0) marketLoadSectors();
  if(mktTick % 4 === 0) marketLoadRadar();
  marketCountdown();
}

var MKT_PREF_KEY = 'aiguling.market.filters.v1';
function mktLoadFilters(){
  try{
    var raw = localStorage.getItem(MKT_PREF_KEY); if(!raw){ marketSyncRankControls(); return; }
    var f = JSON.parse(raw) || {};
    if(f.tab && f.tab !== 'daily') mktState.tab = f.tab;
    mktState.board = f.board || '';
    mktState.exST = f.exST !== false;
    mktState.exNew = f.exNew !== false;
    mktState.exHalt = f.exHalt !== false;
    mktState.size = parseInt(f.size, 10) || 100;
    mktState.hotLimit = marketNormalizeHotLimit(f.hotLimit || 100);
    if($('mktBoard')) $('mktBoard').value = mktState.board;
    if($('mktExST')) $('mktExST').checked = mktState.exST;
    if($('mktExNew')) $('mktExNew').checked = mktState.exNew;
    if($('mktExHalt')) $('mktExHalt').checked = mktState.exHalt;
    if($('mktSize')) $('mktSize').value = String(mktState.size);
    if($('mktHotLimit')) $('mktHotLimit').value = String(mktState.hotLimit);
    document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === mktState.tab ? 'on' : ''; });
  }catch(e){}
  marketSyncRankControls();
}
function mktSaveFilters(){
  try{
    localStorage.setItem(MKT_PREF_KEY, JSON.stringify({tab:mktState.tab,board:mktState.board,exST:mktState.exST,exNew:mktState.exNew,exHalt:mktState.exHalt,size:mktState.size,hotLimit:mktState.hotLimit}));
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
  if(mktLookupState.loaded && mktLookupState.q) setTimeout(function(){ marketLookupLoad(true); }, 500);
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
  var lookup = (mktLookupState.loaded && mktLookupState.q) ? marketLookupLoad(true) : Promise.resolve();
  Promise.all([marketLoadOverview(), marketLoadRank(), marketLoadSectors(), marketLoadRadar(), lookup, mktIns ? marketInspect(mktIns.code, true, mktIns._all) : Promise.resolve()])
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
  if(!rows.length){ host.innerHTML = '<div class="empty"><b>暂无板块数据</b><span>数据源未返回该分类，稍后点「刷新全部」重试。</span></div>'; return; }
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
  document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === 'all' ? 'on' : ''; });
  marketSyncRankControls();
  mktSaveFilters();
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
    var tb = $('mktTable'); if(tb) tb.innerHTML = '<tr><td colspan="12"><div class="empty err"><b>榜单暂不可用</b><span>' + mktEsc(e.message) + ' · 可点「刷新全部」重试</span></div></td></tr>';
    marketRenderRankMeta({total:0});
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

function marketStockRowHTML(s, rank, res, allowAll){
  var heat = Math.max(0, Math.min(100, s.heat_score || 0));
  var canTrade = s.eligible !== false;
  var allView = allowAll ? 'true' : 'false';
  var action = '<button class="btn btn-ghost mini" onclick="marketInspect(\'' + s.code + '\', false, ' + allView + ')">详情</button>';
  if(canTrade){
    action += '<button class="btn btn-ghost mini" onclick="marketTrade(\'' + s.code + '\')">交易</button>';
  }else{
    action += '<button class="btn btn-ghost mini" disabled title="当前账号无该板块交易资格">无资格</button>';
  }
  return '<tr data-code="' + s.code + '" onclick="marketInspect(this.dataset.code, false, ' + allView + ')">' +
    '<td class="rk">' + rank + '</td>' +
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
    '<td><div style="display:flex;gap:4px;justify-content:flex-end" onclick="event.stopPropagation()">' + action + '</div></td></tr>';
}

function marketRenderRows(res){
  var host = $('mktTable'); if(!host) return;
  var rows = res.rows || [];
  if(!rows.length){ host.innerHTML = '<tr><td colspan="12"><div class="empty"><b>没有匹配的股票</b><span>试试放开 ST / 新股 / 停牌，或清除板块筛选。</span></div></td></tr>'; marketRenderPager(res); marketRenderRankMeta(res); return; }
  var h = '';
  rows.forEach(function(s, i){
    var rank = s.rank || ((res.page||1)-1)*(res.size||100)+i+1;
    h += marketStockRowHTML(s, rank, res, false);
  });
  host.innerHTML = h;
  marketRenderPager(res);
  marketRenderRankMeta(res);
}

function marketRenderRankMeta(res){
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

function marketSyncRankControls(){
  var hot = mktState.tab === 'hot' || mktState.tab === 'daily';
  var wrap = $('mktHotLimitWrap');
  if(wrap) wrap.classList.toggle('on', hot);
  var lim = $('mktHotLimit');
  if(lim) lim.value = String(mktState.hotLimit || 100);
  var size = $('mktSize');
  if(size) size.classList.toggle('is-hidden', hot);
}

function marketNormalizeHotLimit(v){
  v = parseInt(v, 10);
  if(!isFinite(v) || v < 1) return 100;
  if(v > 200) return 200;
  return v;
}

function marketHotLimitKey(e){
  if(e.key === 'Enter'){
    e.preventDefault();
    marketHotLimitChange();
    if(e.target && e.target.blur) e.target.blur();
  }
}

function marketHotLimitChange(){
  var v = marketNormalizeHotLimit($('mktHotLimit') && $('mktHotLimit').value);
  if($('mktHotLimit')) $('mktHotLimit').value = String(v);
  mktState.hotLimit = v;
  mktState.page = 1;
  mktSaveFilters();
  marketLoadRank();
}

function marketSetTab(tab){
  mktState.tab = tab;
  mktState.page = 1;
  mktState.sector = '';
  mktState.sectorCode = '';
  marketSyncRankControls();
  mktSaveFilters();
  marketRenderSectors();
  document.querySelectorAll('#mktTabs button').forEach(function(b){ b.className = b.getAttribute('data-tab') === tab ? 'on' : ''; });
  marketLoadRank();
}

function marketLookupHint(msg){
  var hint = $('mktLookupHint');
  if(!hint) return;
  hint.innerHTML = msg || '输入关键词后查询；覆盖全部 A 股，是否可交易以详情为准';
}

function marketLookupMeta(msg){
  var meta = $('mktLookupMeta');
  if(!meta) return;
  meta.innerHTML = msg || '全量 A 股 · 不受交易资格限制';
}

function marketLookupInput(){
  var raw = ($('mktLookupSearch') && $('mktLookupSearch').value || '').trim();
  if(raw) marketLookupHint('已输入关键词，按 Enter 或点击“查询”检索全部 A 股');
  else if(!mktLookupState.loaded) marketLookupHint('');
}

function marketLookupKey(e){
  if(e.key === 'Enter'){
    e.preventDefault();
    marketLookupSubmit();
  }
}

function marketLookupQueryURL(){
  var p = ['tab=all', 'page=' + mktLookupState.page, 'size=' + mktLookupState.size];
  if(mktLookupState.q) p.push('q=' + encodeURIComponent(mktLookupState.q));
  p.push('sort=amount');
  p.push('order=desc');
  p.push('ex_st=0');
  p.push('ex_new=0');
  p.push('ex_halt=0');
  p.push('universe=all');
  return '/api/market/rank?' + p.join('&');
}

async function marketLookupSubmit(){
  var raw = ($('mktLookupSearch') && $('mktLookupSearch').value || '').trim();
  if(!raw){
    toast('请输入股票代码、名称或拼音', true);
    if($('mktLookupSearch')) $('mktLookupSearch').focus();
    return;
  }
  if(window.uiStockSuggestClose) window.uiStockSuggestClose();
  var q = raw, label = '';
  // 拼音首字母不是行情快照字段，先经统一预估组件解析成代码；中文/代码查询保持原词。
  if(/^[a-z]+$/i.test(raw)){
    try{
      var sg = await api('/api/market/suggest?q=' + encodeURIComponent(raw) + '&limit=8&universe=all');
      var sr = sg.result || {};
      var top = (sr.items || [])[0];
      if(top && String(top.match_type || '').indexOf('pinyin') === 0 && (top.estimate || 0) >= 80){
        q = top.code6 || top.code;
        label = raw + ' → ' + top.name + (top.code6 ? ' ' + top.code6 : '');
      }
    }catch(e){}
  }
  mktLookupState.q = q;
  mktLookupState.qLabel = label;
  mktLookupState.raw = raw;
  mktLookupState.page = 1;
  mktLookupState.loaded = true;
  mktLookupState.rows = [];
  var tb = $('mktLookupTable');
  if(tb) tb.innerHTML = '<tr><td colspan="12"><div class="empty"><b>正在检索</b><span>覆盖全部 A 股，结果按匹配度返回。</span></div></td></tr>';
  var pager = $('mktLookupPager'); if(pager) pager.innerHTML = '';
  marketLookupHint(label ? '已识别：' + mktEsc(label) : '正在检索全部 A 股：' + mktEsc(raw));
  marketLookupMeta('查询中 · “' + mktEsc(label || raw) + '”');
  await marketLookupLoad();
}

async function marketLookupLoad(silent){
  if(!mktLookupState.q) return;
  var seq = ++mktLookupSeq;
  mktLookupState.loading = true;
  try{
    var r = await api(marketLookupQueryURL());
    if(seq !== mktLookupSeq) return;
    var res = r.result || {};
    mktLookupState.rows = res.rows || [];
    mktLookupState.total = res.total || 0;
    mktLookupState.loaded = true;
    marketRenderLookupRows(res);
  }catch(e){
    if(seq !== mktLookupSeq) return;
    mktLookupState.rows = [];
    mktLookupState.total = 0;
    var tb = $('mktLookupTable');
    if(tb) tb.innerHTML = '<tr><td colspan="12"><div class="empty err"><b>查询暂不可用</b><span>' + mktEsc(e.message) + ' · 可稍后重试</span></div></td></tr>';
    var pager = $('mktLookupPager'); if(pager) pager.innerHTML = '';
    marketLookupHint('查询失败，请稍后重试');
    marketLookupMeta('查询失败');
    if(!silent) toast(e.message || '查询失败', true);
  }finally{
    if(seq === mktLookupSeq) mktLookupState.loading = false;
  }
}

function marketRenderLookupRows(res){
  var host = $('mktLookupTable'); if(!host) return;
  var rows = res.rows || [];
  if(!rows.length){
    host.innerHTML = '<tr><td colspan="12"><div class="empty"><b>未找到匹配股票</b><span>试试代码、名称或拼音首字母，例如 600519 / 贵州茅台 / gzmt。</span></div></td></tr>';
    marketRenderLookupPager(res);
    marketLookupMeta('查询“' + mktEsc(mktLookupState.qLabel || mktLookupState.q) + '” · 0 只');
    marketLookupHint('没有匹配结果；查询覆盖全部 A 股，不受交易资格限制。');
    return;
  }
  var h = '';
  rows.forEach(function(s, i){
    var rank = s.rank || ((res.page||1)-1)*(res.size||mktLookupState.size)+i+1;
    h += marketStockRowHTML(s, rank, res, true);
  });
  host.innerHTML = h;
  marketRenderLookupPager(res);
  marketLookupMeta('查询“' + mktEsc(mktLookupState.qLabel || mktLookupState.q) + '” · ' + fmt(res.total || 0,0) + ' 只 · ' + (res.stale ? '<span class="down">延迟</span>' : '<span class="gold">快照</span>'));
  marketLookupHint('已覆盖全部 A 股；无资格标的仅可查看，不可交易。');
}

function marketRenderLookupPager(res){
  var host = $('mktLookupPager'); if(!host) return;
  res = res || {};
  var page = res.page || 1, size = res.size || mktLookupState.size || 50, total = res.total || 0;
  if(total <= 0){ host.innerHTML = ''; return; }
  var pages = Math.max(1, Math.ceil(total / size));
  var h = '<span class="meta">第 ' + page + ' / ' + pages + ' 页 · 共 ' + fmt(total,0) + ' 条</span><div class="pages">';
  h += '<button class="btn btn-ghost mini" ' + (page <= 1 ? 'disabled' : '') + ' onclick="marketLookupGoPage(' + (page-1) + ')">上一页</button>';
  var start = Math.max(1, page - 2), end = Math.min(pages, start + 4); start = Math.max(1, end - 4);
  for(var i = start; i <= end; i++){ h += '<button class="btn ' + (i === page ? 'primary' : 'btn-ghost') + ' mini" onclick="marketLookupGoPage(' + i + ')">' + i + '</button>'; }
  h += '<button class="btn btn-ghost mini" ' + (page >= pages ? 'disabled' : '') + ' onclick="marketLookupGoPage(' + (page+1) + ')">下一页</button></div>';
  host.innerHTML = h;
}

function marketLookupGoPage(p){
  if(p < 1 || !mktLookupState.q) return;
  mktLookupState.page = p;
  marketLookupLoad();
}

function marketLookupSizeChange(){
  mktLookupState.size = $('mktLookupSize') ? parseInt($('mktLookupSize').value, 10) || 50 : 50;
  mktLookupState.page = 1;
  if(mktLookupState.loaded && mktLookupState.q) marketLookupLoad();
}

function marketLookupClear(){
  if($('mktLookupSearch')) $('mktLookupSearch').value = '';
  mktLookupState = { q:'', qLabel:'', raw:'', page:1, size:mktLookupState.size || 50, total:0, rows:[], loaded:false, loading:false, seq:0 };
  mktLookupSeq++;
  var tb = $('mktLookupTable');
  if(tb) tb.innerHTML = '<tr><td colspan="12"><div class="empty"><b>尚未查询</b><span>输入代码、名称或拼音后点「查询」，结果按 50 条/页显示。</span></div></td></tr>';
  var pager = $('mktLookupPager'); if(pager) pager.innerHTML = '';
  marketLookupHint('');
  marketLookupMeta('');
}

function marketFilterChange(){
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
  mktState.board = ''; mktState.sector = ''; mktState.sectorCode = ''; mktState.tab = 'hot'; mktState.page = 1; mktState.size = 100; mktState.hotLimit = 100;
  mktState.exST = true; mktState.exNew = true; mktState.exHalt = true;
  if($('mktBoard')) $('mktBoard').value = '';
  if($('mktExST')) $('mktExST').checked = true;
  if($('mktExNew')) $('mktExNew').checked = true;
  if($('mktExHalt')) $('mktExHalt').checked = true;
  if($('mktSize')) $('mktSize').value = '100';
  if($('mktHotLimit')) $('mktHotLimit').value = '100';
  marketSyncRankControls();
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
    if(!items.length){ h += '<div class="empty"><b>暂无数据</b><span>当前筛选条件下没有可展示的标的。</span></div>'; }
    items.forEach(function(s){
      h += '<div class="ritem" onclick="marketInspect(\'' + s.code + '\')"><span class="rk2">' + s.rank + '</span><span class="rn">' + mktEsc(s.name) + '</span><span class="rp ' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</span><span class="rb">' + fmt(s.score,0) + '分</span></div>';
    });
    h += '</div></div>';
  });
  host.innerHTML = h;
}

async function marketInspect(code, quiet, allowAll){
  if(!code) return;
  var stamp = $('mktInsStamp'); if(stamp) stamp.innerText = '加载中…';
  try{
    var url = '/api/market/stock?code=' + encodeURIComponent(code);
    if(allowAll) url += '&universe=all';
    var r = await api(url);
    mktIns = r.stock;
    mktIns._all = !!allowAll;
    marketRenderInspector(mktIns);
    document.querySelectorAll('#mktTable tbody tr').forEach(function(tr){ tr.className = tr.getAttribute('data-code') === code ? 'on' : ''; });
  }catch(e){
    if(!quiet) toast(e.message || '个股快照加载失败', true);
    if(stamp) stamp.innerText = '加载失败 · 可刷新';
  }
}

function marketAdviceHtml(s){
  var a=s&&s.advice; if(!a) return '';
  var tone=['danger','warn','neutral','good'].indexOf(a.tone)>=0?a.tone:'neutral';
  var reasons=(a.reasons||[]).slice(0,5).map(function(x){ return '<li>'+mktEsc(x)+'</li>'; }).join('');
  return '<div class="mkt-ins-advice '+tone+'">'+
    '<div class="mia-head"><span class="mia-kicker">投资建议</span><b>'+mktEsc(a.label||'观望')+'</b><em>规则研判</em></div>'+
    (a.headline?'<div class="mia-line">'+mktEsc(a.headline)+'</div>':'')+
    (a.summary?'<div class="mia-sum">'+mktEsc(a.summary)+'</div>':'')+
    (reasons?'<ul class="mia-reasons">'+reasons+'</ul>':'')+
    (a.action?'<div class="mia-action"><b>操作提示</b><span>'+mktEsc(a.action)+'</span></div>':'')+
    (a.disclaimer?'<div class="mia-note">'+mktEsc(a.disclaimer)+'</div>':'')+
  '</div>';
}

function marketRenderInspector(s){
  var host = $('mktInsBody'); if(!host) return;
  var stamp = $('mktInsStamp'); if(stamp) stamp.innerText = s.tradeable ? '可交易' : '仅研究';
  var sd = s.score_details || {};
  function scoreBlock(key, label, color){
    var d = sd[key] || {};
    var reasonText = (d.reasons || []).join(' · ') || '—';
    return '<div class="mkt-score" title="' + mktEsc(reasonText) + '"><div class="sh"><span>' + label + '</span><b style="color:' + color + '">' + fmt(d.score || 0,0) + '</b></div><div class="sb"><i style="width:' + Math.max(2,Math.min(100,d.score || 0)) + '%;background:' + color + '"></i></div><div class="sr">' + mktEsc(reasonText) + '</div></div>';
  }
  var tags = '';
  (s.risk_tags || []).slice(0,5).forEach(function(t){ tags += '<span class="tag" style="border-color:rgba(255,77,109,.3);color:#ff9db0">' + mktEsc(t) + '</span>'; });
  if(!tags) tags = '<span class="tag" style="border-color:rgba(32,211,164,.3);color:var(--down)">未触发风险标签</span>';
  var conc = (s.concepts || []).slice(0,4).map(function(c){ return '<span class="tag">' + mktEsc(c) + '</span>'; }).join('');
  var h = '<div class="mkt-ins-head"><div><div class="mkt-ins-name">' + mktEsc(s.name) + '</div><div class="mkt-ins-code">' + mktEsc(s.code) + ' · ' + mktEsc(s.board || '') + (s.industry ? ' · ' + mktEsc(s.industry) : '') + '</div></div>' +
    '<div class="mkt-ins-price"><b class="' + mktCls(s.pct) + '">' + mktNum(s.price) + '</b><span class="' + mktCls(s.pct) + '">' + mktPct(s.pct) + '</span></div></div>' +
    '<div class="mkt-ins-tags">' + tags + conc + '</div>' +
    marketAdviceHtml(s) +
    '<div class="mkt-ins-stats">' +
      '<div class="mkt-ins-stat"><span>今开</span><b>' + mktNum(s.open) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>最高 / 最低</span><b>' + mktNum(s.high) + ' / ' + mktNum(s.low) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>成交额</span><b>' + mktShort(s.amount) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>换手率</span><b>' + (s.turnover ? fmt(s.turnover,1) + '%' : '--') + '</b></div>' +
      '<div class="mkt-ins-stat"><span>量比</span><b>' + (s.volume_ratio ? fmt(s.volume_ratio,2) : '--') + '</b></div>' +
      '<div class="mkt-ins-stat"><span>市盈率</span><b>' + (s.pe > 0 ? fmt(s.pe,1) : '--') + '</b></div>' +
      '<div class="mkt-ins-stat"><span>流通市值</span><b>' + mktShort(s.float_cap) + '</b></div>' +
      '<div class="mkt-ins-stat"><span>60日 / 年初</span><b class="' + mktCls(s.pct60) + '">' + mktPct(s.pct60) + ' / ' + mktPct(s.ytd) + '</b></div>' +
    '</div>' +
    marketFundFlowHtml(s) +
    '<div class="mkt-scores-grid">' +
      scoreBlock('risk','危险度','#ff8fa3') + scoreBlock('confidence','资金信心','#37e2ff') +
      scoreBlock('speculation','短线投机','#ffc857') + scoreBlock('long','长期持有','#a78bfa') +
    '</div>' +
    '<div class="mkt-ins-actions"><button class="btn ' + (s.watchlisted ? 'btn-primary' : 'btn-ghost') + ' mini" onclick="marketToggleWatch(\'' + s.code + '\')">' + (s.watchlisted ? '已在自选' : '＋ 加自选') + '</button>' +
      (s.tradeable ? '<button class="btn btn-primary mini" onclick="marketTrade(\'' + s.code + '\')">去交易</button>' : '<button class="btn mini" disabled title="当前账号无该板块交易资格">无交易资格</button>') + '</div>' +
    '<div class="mkt-f10" id="mktF10"><div class="mkt-f10-h">基本面资料</div><div class="hint">加载中…</div></div>';
  host.innerHTML = h;
  marketLoadF10(s.code);
}

async function marketLoadF10(code){
  var host = $('mktF10'); if(!host) return;
  try{
    var r = await api('/api/market/f10?code=' + encodeURIComponent(code));
    if(mktIns && mktIns.code !== code) return;
    if(!$('mktF10')) return;
    host.innerHTML = marketF10Html(r);
  }catch(e){
    if($('mktF10')) host.innerHTML = '<div class="mkt-f10-h">基本面资料</div><div class="hint">资料暂不可用</div>';
  }
}

function marketF10Html(r){
  function cell(label, val){ return '<div><span>' + label + '</span><b>' + val + '</b></div>'; }
  function row(label, val){ return '<div class="mkt-f10-row"><span>' + label + '</span><b>' + val + '</b></div>'; }
  var h = '<div class="mkt-f10-h">基本面资料</div>';
  var fin = (r.financial && r.financial[0]) || null;
  if(fin){
    var yoy = function(v){ return (v === null || v === undefined || isNaN(v)) ? '--' : '<span class="' + mktCls(v) + '">' + mktPct(v) + '</span>'; };
    h += '<div class="mkt-f10-sub">' + mktEsc(fin.report_name || fin.report_date || '') + ' · 财报口径</div>' +
      '<div class="mkt-f10-grid">' +
      cell('营业总收入', mktShort(fin.revenue)) + cell('营收同比', yoy(fin.revenue_yoy)) +
      cell('归母净利', mktShort(fin.net_profit)) + cell('净利同比', yoy(fin.net_profit_yoy)) +
      cell('ROE', fin.roe ? fmt(fin.roe,2) + '%' : '--') + cell('毛利率', fin.gross_margin ? fmt(fin.gross_margin,2) + '%' : '--') +
      cell('资产负债率', fin.debt_ratio ? fmt(fin.debt_ratio,2) + '%' : '--') + cell('每股收益', fin.eps ? fmt(fin.eps,2) + ' 元' : '--') +
      '</div>';
  }
  var holders = (r.holders || []).slice(0,3);
  if(holders.length){
    h += '<div class="mkt-f10-sub">十大股东（' + mktEsc(holders[0].end_date || '') + '）</div>';
    holders.forEach(function(x){ h += row(mktEsc(x.name), fmt(x.hold_ratio,2) + '%'); });
  }
  var hc = r.holder_count;
  if(hc && hc.holder_num){
    h += row('股东户数', (hc.holder_num || 0).toLocaleString('zh-CN') + (hc.change_ratio ? '（' + (hc.change_ratio > 0 ? '+' : '') + fmt(hc.change_ratio,2) + '%）' : ''));
  }
  var ops = (r.main_op || []).slice(0,3);
  if(ops.length){
    h += '<div class="mkt-f10-sub">主营构成</div>';
    ops.forEach(function(x){ h += row(mktEsc(x.item_name), fmt(x.income_ratio,1) + '%'); });
  }
  if(r.org && r.org.name){
    h += '<div class="mkt-f10-sub">' + mktEsc(r.org.name) + (r.org.chairman ? ' · 董事长 ' + mktEsc(r.org.chairman) : '') + '</div>';
  }
  if(r.partial) h += '<div class="hint">部分资料暂不可用</div>';
  return h;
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
