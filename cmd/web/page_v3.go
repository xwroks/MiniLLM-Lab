package main

// v3 游戏化单页应用（零构建、纯内联 HTML/CSS/JS）
const pageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>AI股灵 · 投资达人</title>
<style>
:root{
  --bg0:#05080f; --bg1:#0a1120; --bg2:#0e1728;
  --panel:rgba(16,26,44,.78); --panel2:rgba(22,34,56,.65);
  --line:rgba(86,140,210,.18); --line2:rgba(86,140,210,.32);
  --cyan:#37e2ff; --blue:#4d8dff; --gold:#ffc857; --purple:#a78bfa;
  --up:#ff4d6d; --down:#20d3a4; --text:#e9f1ff; --muted:#7d8ca8; --dim:#54627c;
  --r:14px;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{
  background:
    radial-gradient(1200px 600px at 15% -10%,rgba(55,226,255,.10),transparent 60%),
    radial-gradient(900px 500px at 110% 10%,rgba(167,139,250,.10),transparent 60%),
    linear-gradient(180deg,#05080f,#070d17 45%,#05080f);
  color:var(--text);
  font-family:"PingFang SC","Microsoft YaHei",-apple-system,Segoe UI,sans-serif;
  font-size:14px; overflow:hidden;
}
:focus{outline:none}
:focus-visible{outline:1px solid rgba(55,226,255,.55);outline-offset:2px}
body:before{
  content:"";position:fixed;inset:0;pointer-events:none;opacity:.35;
  background-image:linear-gradient(rgba(80,140,200,.05) 1px,transparent 1px),linear-gradient(90deg,rgba(80,140,200,.05) 1px,transparent 1px);
  background-size:44px 44px;
  mask-image:radial-gradient(ellipse at 50% 0%,#000 30%,transparent 80%);
}
::-webkit-scrollbar{width:6px;height:6px}
::-webkit-scrollbar-thumb{background:rgba(90,150,220,.28);border-radius:99px}
.num{font-variant-numeric:tabular-nums;font-feature-settings:"tnum";letter-spacing:.2px}
.up{color:var(--up)} .down{color:var(--down)} .flat{color:#8fa3c0} .muted{color:var(--muted)} .gold{color:var(--gold)}

/* ---------- 登录 / 创角 ---------- */
#gate{position:fixed;inset:0;display:flex;align-items:center;justify-content:center;z-index:50;
  background:radial-gradient(900px 600px at 50% 10%,rgba(55,226,255,.12),transparent 70%),#05080f}
.gate-card{width:440px;padding:32px;border-radius:22px;background:linear-gradient(180deg,rgba(18,30,50,.95),rgba(10,17,30,.98));
  border:1px solid var(--line2);box-shadow:0 30px 80px rgba(0,0,0,.6),0 0 60px rgba(55,226,255,.06)}
.gate-logo{display:flex;align-items:center;gap:12px;margin-bottom:6px}
.gate-logo .orb{width:44px;height:44px;border-radius:14px;background:conic-gradient(from 210deg,#37e2ff,#4d8dff,#a78bfa,#37e2ff);
  box-shadow:0 0 26px rgba(55,226,255,.5);display:grid;place-items:center;font-weight:800;color:#04121c;font-size:18px}
.gate-logo h1{font-size:22px;letter-spacing:2px}
.gate-sub{color:var(--muted);font-size:12px;letter-spacing:3px;margin:2px 0 22px 56px}
.tabs{display:flex;gap:8px;margin-bottom:18px;background:rgba(255,255,255,.03);padding:4px;border-radius:12px}
.tabs button{flex:1;padding:9px;border:0;background:transparent;color:var(--muted);border-radius:9px;cursor:pointer;font-size:13px}
.tabs button.on{background:rgba(55,226,255,.14);color:var(--cyan);box-shadow:inset 0 0 0 1px rgba(55,226,255,.25)}
.field{margin-bottom:12px}
.field label{display:block;font-size:11px;color:var(--muted);margin-bottom:6px;letter-spacing:1px}
.input{width:100%;padding:11px 13px;border-radius:10px;border:1px solid var(--line);background:rgba(6,12,22,.8);
  color:var(--text);font-size:13px;outline:none;transition:.2s}
.input:focus{border-color:rgba(55,226,255,.55);box-shadow:0 0 0 3px rgba(55,226,255,.08)}
.btn{border:0;border-radius:10px;padding:11px 18px;font-size:13px;cursor:pointer;transition:.18s;font-weight:600}
.btn-primary{background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;box-shadow:0 8px 24px rgba(55,226,255,.22)}
.btn-primary:hover{filter:brightness(1.08);transform:translateY(-1px)}
.btn-ghost{background:rgba(255,255,255,.04);color:var(--text);border:1px solid var(--line)}
.btn-ghost:hover{border-color:var(--line2);background:rgba(55,226,255,.06)}
.btn-danger{background:rgba(255,77,109,.14);color:#ff8fa3;border:1px solid rgba(255,77,109,.3)}
.full{width:100%}
.avatars{display:flex;gap:8px;flex-wrap:wrap}
.avatar-opt{width:42px;height:42px;border-radius:12px;display:grid;place-items:center;font-size:20px;cursor:pointer;
  background:rgba(255,255,255,.04);border:1px solid var(--line);transition:.15s}
.avatar-opt.on{border-color:var(--cyan);background:rgba(55,226,255,.12);box-shadow:0 0 16px rgba(55,226,255,.25)}
.range{width:100%;accent-color:#37e2ff}
.hint{font-size:11px;color:var(--dim);line-height:1.6}
.gate-msg{font-size:12px;color:#ff8fa3;min-height:16px;margin-top:8px}

/* ---------- 布局 ---------- */
#shell{display:none;height:100vh;grid-template-columns:88px 1fr;grid-template-rows:58px minmax(0,1fr)}
#shell.on{display:grid}
header{grid-column:1/3;display:flex;align-items:center;padding:0 18px;gap:18px;
  background:linear-gradient(180deg,rgba(10,18,32,.95),rgba(8,14,26,.86));border-bottom:1px solid var(--line);z-index:10}
.brand{display:flex;align-items:center;gap:8px;width:214px;flex:none}
.brand .orb{width:30px;height:30px;border-radius:9px;background:conic-gradient(from 200deg,#37e2ff,#4d8dff,#a78bfa,#37e2ff);
  display:grid;place-items:center;font-weight:900;color:#04121c;font-size:13px;box-shadow:0 0 18px rgba(55,226,255,.45)}
.brand b{font-size:15px;letter-spacing:1px;white-space:nowrap}
.ver{font-size:9px;padding:2px 5px;border-radius:4px;background:rgba(55,226,255,.12);color:var(--cyan);border:1px solid rgba(55,226,255,.25)}
.hud-stats{display:flex;gap:26px;flex:1}
.hud-item .k{font-size:10px;color:var(--muted);letter-spacing:1px}
.hud-item .v{font-size:17px;font-weight:700;margin-top:2px}
.hud-item .v small{font-size:11px;font-weight:500;margin-left:5px}
.hud-right{display:flex;align-items:center;gap:12px}
.countdown{font-size:11px;color:var(--muted);padding:5px 9px;border-radius:8px;background:rgba(255,255,255,.03);border:1px solid var(--line)}
.countdown b{color:var(--gold);font-size:12px}
.mode-chip{font-size:11px;padding:5px 10px;border-radius:99px;border:1px solid rgba(55,226,255,.3);background:rgba(55,226,255,.1);color:var(--cyan);cursor:pointer}
.player{display:flex;align-items:center;gap:9px;padding:5px 10px 5px 6px;border-radius:99px;background:rgba(255,255,255,.03);border:1px solid var(--line)}
.player .av{width:30px;height:30px;border-radius:50%;display:grid;place-items:center;background:linear-gradient(135deg,#1b2b46,#0f1a2d);font-size:16px;border:1px solid var(--line2)}
.player .nm{font-size:12px;line-height:1.3}
.player .lv{font-size:9px;color:var(--gold)}

nav{grid-row:2;grid-column:1;display:flex;flex-direction:column;align-items:center;gap:6px;padding:14px 0;
  background:linear-gradient(180deg,rgba(10,18,32,.9),rgba(7,12,22,.9));border-right:1px solid var(--line);z-index:9}
.nav-item{width:64px;padding:9px 0 7px;border-radius:12px;display:flex;flex-direction:column;align-items:center;gap:4px;cursor:pointer;
  color:var(--muted);transition:.16s;border:1px solid transparent}
.nav-item svg{width:21px;height:21px;stroke:currentColor;fill:none;stroke-width:1.6}
.nav-item span{font-size:10px;letter-spacing:.5px}
.nav-item:hover{color:#cfe6ff;background:rgba(55,226,255,.05)}
.nav-item.on{color:var(--cyan);background:linear-gradient(180deg,rgba(55,226,255,.14),rgba(55,226,255,.04));border-color:rgba(55,226,255,.22);
  box-shadow:0 0 22px rgba(55,226,255,.12) inset}
.nav-sep{flex:1}
.nav-item.exit{color:#ff8fa3}

main{grid-row:2;grid-column:2;overflow-y:auto;min-height:0;padding:20px 24px 40px;position:relative}
.screen{display:none;animation:fade .28s ease}
.screen.on{display:block}
@keyframes fade{from{transform:translateY(8px)}to{transform:none}}

.card{background:linear-gradient(180deg,var(--panel),rgba(11,19,33,.82));border:1px solid var(--line);border-radius:var(--r);
  padding:16px 18px;position:relative;overflow:hidden}
.card:before{content:"";position:absolute;inset:0;border-radius:var(--r);pointer-events:none;
  background:linear-gradient(120deg,rgba(55,226,255,.06),transparent 40%)}
.card h3{font-size:13px;font-weight:600;letter-spacing:1px;color:#cfe2ff;display:flex;align-items:center;gap:8px;margin-bottom:12px}
.card h3 .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan)}
.card h3 .more{margin-left:auto;font-size:11px;color:var(--muted);cursor:pointer;font-weight:400}
.card h3 .more + .more{margin-left:0}
.grid{display:grid;gap:14px}
.g4{grid-template-columns:repeat(4,1fr)}
.g3{grid-template-columns:repeat(3,1fr)}
.g2{grid-template-columns:repeat(2,1fr)}
.g-2-1{grid-template-columns:2fr 1fr}
.g-1-2{grid-template-columns:1fr 2fr}
.g-3-1{grid-template-columns:3fr 1fr}
.mt14{margin-top:14px}

/* KPI */
.kpi{padding:14px 16px}
.kpi .k{font-size:11px;color:var(--muted);letter-spacing:1px;display:flex;align-items:center;gap:6px}
.kpi .v{font-size:24px;font-weight:800;margin-top:7px;letter-spacing:.5px}
.kpi .s{font-size:11px;color:var(--dim);margin-top:4px}
.kpi .glow{position:absolute;right:-20px;top:-20px;width:90px;height:90px;border-radius:50%;filter:blur(24px);opacity:.35}
.kpi.cyan .glow{background:#37e2ff} .kpi.gold .glow{background:#ffc857}
.kpi.up .glow{background:#ff4d6d} .kpi.purple .glow{background:#a78bfa}

/* hero */
.hero{display:grid;grid-template-columns:1.15fr .85fr;gap:16px;padding:20px 22px;
  background:linear-gradient(115deg,rgba(20,38,64,.9),rgba(10,18,32,.88) 60%),radial-gradient(500px 200px at 90% 0%,rgba(55,226,255,.14),transparent)}
.hero h2{font-size:20px;letter-spacing:1px;margin-bottom:6px}
.hero p{font-size:12px;color:var(--muted);line-height:1.7;max-width:520px}
.hero .cta{display:flex;gap:10px;margin-top:16px}
.hero-right{border-left:1px dashed rgba(90,140,200,.22);padding-left:18px;display:flex;flex-direction:column;justify-content:center}
.tier{display:flex;align-items:center;gap:10px}
.tier .badge{width:46px;height:46px;border-radius:50%;display:grid;place-items:center;font-size:20px;
  background:radial-gradient(circle at 35% 30%,rgba(255,200,87,.35),rgba(255,200,87,.06));border:1px solid rgba(255,200,87,.4);box-shadow:0 0 24px rgba(255,200,87,.18)}
.tier b{font-size:15px}
.xp{height:6px;border-radius:99px;background:rgba(255,255,255,.06);margin-top:12px;overflow:hidden}
.xp i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#ffc857,#ff9f43)}
.xp-label{display:flex;justify-content:space-between;font-size:10px;color:var(--dim);margin-top:5px}

/* 行情条 */
.quote-row{display:grid;grid-template-columns:repeat(3,1fr);gap:10px}
.quote-card{padding:11px 13px;border-radius:12px;background:rgba(255,255,255,.025);border:1px solid var(--line);cursor:default}
.quote-card .top{display:flex;justify-content:space-between;font-size:11px;color:var(--muted)}
.quote-card .p{font-size:18px;font-weight:700;margin-top:4px}

/* 表格 */
table{width:100%;border-collapse:collapse;font-size:12px}
th{text-align:right;font-weight:500;color:var(--dim);font-size:10px;letter-spacing:1px;padding:7px 6px;border-bottom:1px solid var(--line)}
th:first-child,td:first-child{text-align:left}
td{padding:9px 6px;border-bottom:1px solid rgba(86,140,210,.08)}
tr:last-child td{border-bottom:0}
tbody tr{transition:.12s}
tbody tr:hover{background:rgba(55,226,255,.04)}
.code{font-size:10px;color:var(--dim);margin-top:2px}
.tag{font-size:9px;padding:2px 6px;border-radius:4px;background:rgba(255,255,255,.06);color:var(--muted);border:1px solid var(--line)}
.tag.up{background:rgba(255,77,109,.12);border-color:rgba(255,77,109,.25)}
.tag.down{background:rgba(32,211,164,.12);border-color:rgba(32,211,164,.25)}
.chg{display:inline-block;min-width:62px;text-align:center;padding:3px 7px;border-radius:6px;font-weight:600}
.chg.up{background:rgba(255,77,109,.14)} .chg.down{background:rgba(32,211,164,.14)}

/* 热力 */
.heat{display:grid;grid-template-columns:repeat(5,1fr);gap:8px}
.heat-cell{border-radius:10px;padding:10px;cursor:pointer;border:1px solid transparent;transition:.15s}
.heat-cell:hover{transform:translateY(-2px);border-color:rgba(255,255,255,.18)}
.heat-cell .n{font-size:12px;font-weight:600}
.heat-cell .c{font-size:10px;opacity:.7;margin-top:2px}
.heat-cell .v{font-size:15px;font-weight:800;margin-top:6px}

/* 交易 */
.trade-wrap{display:grid;grid-template-columns:210px 1fr 268px;gap:14px;align-items:start}
.watchlist{max-height:620px;overflow-y:auto}
.wl-item{display:flex;justify-content:space-between;align-items:center;padding:8px 9px;border-radius:8px;cursor:pointer;transition:.12s}
.wl-item:hover{background:rgba(55,226,255,.06)}
.wl-item.on{background:linear-gradient(90deg,rgba(55,226,255,.14),transparent);box-shadow:inset 2px 0 0 var(--cyan)}
.wl-item .l .n{font-size:12px}
.wl-item .l .c{font-size:9px;color:var(--dim)}
.wl-item .r{text-align:right}
.wl-item .r .p{font-size:12px;font-weight:600}
.wl-item .r .g{font-size:10px}
.chart-host{position:relative;width:100%;height:430px;cursor:crosshair}
.chart-legend{display:flex;gap:14px;font-size:10px;color:var(--muted);margin-bottom:6px;flex-wrap:wrap}
.chart-legend i{display:inline-block;width:12px;height:2px;margin-right:5px;vertical-align:middle}
.order-panel .row{display:flex;gap:8px;margin-bottom:10px}
.order-panel .row>*{flex:1}
.shares-input{display:flex;align-items:center;gap:6px}
.shares-input button{width:32px;height:34px;border-radius:8px;border:1px solid var(--line);background:rgba(255,255,255,.04);color:var(--text);cursor:pointer}
.shares-input input{flex:1;text-align:center}
.quick{display:grid;grid-template-columns:repeat(4,1fr);gap:6px;margin-bottom:10px}
.quick button{padding:7px;font-size:11px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer}
.quick button:hover{color:var(--cyan);border-color:rgba(55,226,255,.35)}
.buy-btn{background:linear-gradient(135deg,#ff4d6d,#e0244a);color:#fff}
.sell-btn{background:linear-gradient(135deg,#20d3a4,#12a87f);color:#04140f}
.btn:disabled{opacity:.4;cursor:not-allowed;filter:saturate(.35)}
.market-gate{display:flex;align-items:flex-start;gap:8px;padding:9px 11px;border-radius:9px;border:1px solid rgba(55,226,255,.22);background:rgba(55,226,255,.06);font-size:11px;color:var(--muted);line-height:1.55;margin-bottom:12px}
.market-gate b{color:var(--cyan);white-space:nowrap}
.market-gate.closed{border-color:rgba(255,200,87,.32);background:rgba(255,200,87,.06)}
.market-gate.closed b{color:var(--gold)}
.order-info{font-size:11px;color:var(--muted);line-height:1.9;margin-top:10px;padding-top:10px;border-top:1px dashed var(--line)}

/* ---------- 交易页：一主两辅 + 底部 Dock ---------- */
.task-chip{display:flex;align-items:center;gap:8px;min-width:138px;padding:5px 9px;border-radius:10px;
  border:1px solid rgba(255,200,87,.26);background:rgba(255,200,87,.06);cursor:pointer;transition:.18s}
.task-chip:hover{background:rgba(255,200,87,.12);border-color:rgba(255,200,87,.45)}
.task-chip .ti{width:24px;height:24px;border-radius:7px;display:grid;place-items:center;background:rgba(255,200,87,.15);color:var(--gold);font-size:12px}
.task-chip b{display:block;font-size:10px;color:var(--gold);line-height:1.2}
.task-chip small{display:block;font-size:9px;color:var(--dim);margin-top:2px}
.task-chip .tp{width:44px;height:3px;border-radius:99px;background:rgba(255,255,255,.08);overflow:hidden;margin-left:auto}
.task-chip .tp i{display:block;height:100%;width:66%;background:linear-gradient(90deg,var(--gold),#ff9f43)}

#s-trade{min-height:0}
#s-trade.on{display:flex;flex-direction:column;height:calc(100vh - 118px);min-height:720px}
#s-trade .trade-body{flex:1;min-height:0}
.trade-head{display:grid;grid-template-columns:minmax(210px,1.1fr) auto minmax(300px,1fr) auto;
  align-items:center;gap:18px;padding:2px 2px 12px;border-bottom:1px solid var(--line);margin-bottom:10px}
.trade-kicker{font-size:9px;color:var(--dim);letter-spacing:1.5px;margin-bottom:5px}
.trade-name{display:flex;align-items:baseline;gap:8px}
.trade-name h2{font-size:24px;letter-spacing:1px;line-height:1.1}
.trade-name span{font-size:10px;color:var(--muted);white-space:nowrap}
.trade-quote{display:flex;align-items:baseline;gap:8px;white-space:nowrap}
.trade-quote strong{font-size:34px;line-height:1;font-weight:800;font-variant-numeric:tabular-nums;letter-spacing:-.5px}
.trade-quote .trade-chg{font-size:11px;padding:3px 7px;border-radius:5px;background:rgba(255,255,255,.04);font-variant-numeric:tabular-nums}
.trade-quote small{font-size:9px;color:var(--dim)}
.trade-stats{display:grid;grid-template-columns:repeat(4,minmax(54px,1fr));gap:5px 12px;font-size:10px;color:var(--dim)}
.trade-stats span{display:block;font-size:9px;color:var(--dim);letter-spacing:.5px}
.trade-stats b{display:block;margin-top:2px;font-size:11px;color:var(--text);font-weight:500;font-variant-numeric:tabular-nums}
.trade-actions{display:flex;gap:6px;justify-content:flex-end}
.trade-actions button{padding:6px 10px;font-size:10px;border-radius:7px;border:1px solid var(--line);
  background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer;white-space:nowrap}
.trade-actions button:hover{color:var(--cyan);border-color:rgba(55,226,255,.35)}
.watchstrip{display:flex;gap:6px;overflow-x:auto;padding:0 2px 8px;margin-bottom:2px;scrollbar-width:thin}
.wl-item{min-width:112px;padding:7px 9px;border:1px solid var(--line);border-radius:8px;
  background:rgba(255,255,255,.02);display:flex;justify-content:space-between;align-items:center;gap:8px;flex:0 0 auto;cursor:pointer}
.wl-item:hover{background:rgba(55,226,255,.06);border-color:rgba(55,226,255,.22)}
.wl-item.on{background:linear-gradient(90deg,rgba(55,226,255,.14),rgba(55,226,255,.03));border-color:rgba(55,226,255,.34);
  box-shadow:inset 0 -2px 0 var(--cyan)}
.wl-item .l .n{font-size:11px;white-space:nowrap}
.wl-item .l .c{font-size:9px;color:var(--dim);margin-top:2px}
.wl-item .r .p{font-size:11px;font-weight:600;white-space:nowrap}
.wl-item .r .g{font-size:9px;margin-top:2px;white-space:nowrap}
.trade-body{display:grid;grid-template-columns:minmax(0,1fr) 340px;gap:12px;align-items:stretch;min-height:0}
.trade-main{display:flex;flex-direction:column;gap:10px;min-width:0;min-height:0}
.chart-card{display:flex;flex-direction:column;min-height:0;flex:1;padding:12px 14px 10px}
.chart-card-head{display:flex;align-items:center;gap:8px;margin-bottom:4px;min-width:0}
.chart-card-head .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan);flex:none}
.chart-card-title{font-size:12px;font-weight:600;letter-spacing:.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.chart-card-meta{font-size:9px;color:var(--dim);white-space:nowrap;margin-left:4px}
.tf-tabs{display:flex;gap:3px;margin-left:auto}
.tf-tabs button{padding:4px 7px;font-size:9px;border:1px solid transparent;border-radius:5px;background:transparent;color:var(--muted);cursor:pointer}
.tf-tabs button.on{color:var(--cyan);background:rgba(55,226,255,.1);border-color:rgba(55,226,255,.25)}
.chart-card .chart-legend{margin-bottom:2px}
.chart-card .chart-host{flex:1;height:auto;min-height:300px}
.chart-card #klineHint{flex:none;font-size:9px;margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.trade-dock{flex:none;height:190px;padding:8px 10px 6px;display:flex;flex-direction:column;min-height:0}
.dock-tabs{display:flex;gap:4px;border-bottom:1px solid var(--line);padding-bottom:5px;flex:none}
.dock-tabs button{padding:4px 9px;font-size:10px;border:1px solid transparent;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer}
.dock-tabs button.on{color:var(--cyan);background:rgba(55,226,255,.1);border-color:rgba(55,226,255,.22)}
.dock-tabs button span{font-size:9px;color:var(--dim);margin-left:3px}
.dock-pane{display:none;flex:1;min-height:0;overflow:auto;padding-top:6px}
.dock-pane.on{display:block}
.dock-pane table{font-size:10px}
.dock-pane th{padding:4px 5px;font-size:9px}
.dock-pane td{padding:5px 5px;font-size:10px}
.pos-grid{display:flex;gap:8px;overflow-x:auto;overflow-y:hidden;height:100%;padding-bottom:2px}
.pos-mini{flex:0 0 238px;padding:8px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.02);min-width:0}
.pos-mini .pn{font-size:11px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.pos-mini .pc{font-size:9px;color:var(--dim);margin-top:2px}
.pos-mini .pv{display:flex;justify-content:space-between;font-size:9px;color:var(--muted);margin-top:7px}
.pos-mini .pv b{color:var(--text);font-weight:500}
.pos-mini .pp{font-size:10px;margin-top:5px}
.news-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:8px}
.news-mini{padding:8px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.02)}
.news-mini .nn{font-size:10px;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.news-mini .nv{font-size:14px;font-weight:700;margin-top:3px}
.news-mini .nc{font-size:9px;margin-top:2px}
.ach-grid{display:grid;grid-template-columns:1fr 1fr;gap:7px}
.ach{padding:7px 9px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.02);display:flex;align-items:center;gap:7px}
.ach .ai{width:22px;height:22px;border-radius:6px;display:grid;place-items:center;background:rgba(255,200,87,.12);color:var(--gold);font-size:11px}
.ach.done{border-color:rgba(55,226,255,.24);background:rgba(55,226,255,.05)}
.ach.done .ai{background:rgba(55,226,255,.14);color:var(--cyan)}
.ach b{display:block;font-size:10px;font-weight:500}
.ach small{display:block;font-size:9px;color:var(--dim);margin-top:2px}
.news-list{display:flex;flex-direction:column;gap:8px}
.donut-legend{display:flex;justify-content:center;flex-wrap:wrap;gap:14px;margin-top:2px;font-size:10px;color:var(--dim)}
.donut-legend span{display:inline-flex;align-items:center;gap:5px}
.donut-legend i{width:8px;height:8px;border-radius:2px;display:inline-block}
.curve-empty{height:180px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px;text-align:center;color:var(--dim)}
.curve-empty b{font-size:12px;color:var(--muted);font-weight:600}
.curve-empty small{font-size:10px;line-height:1.6;max-width:280px}
.news-item{display:block;padding:12px 14px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.02);cursor:pointer;transition:background .15s,border-color .15s;color:inherit;text-decoration:none}
.news-item:hover{background:rgba(55,226,255,.05);border-color:rgba(55,226,255,.32)}
.news-item .nt{font-size:13px;color:var(--text);line-height:1.65}
.news-item .meta{display:flex;gap:12px;margin-top:6px;font-size:10px;color:var(--dim)}
.news-item .meta b{color:var(--muted);font-weight:500}
.news-empty{padding:26px 8px;text-align:center;color:var(--dim);font-size:12px}
.sector-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(190px,1fr));gap:10px}
.sector-card{padding:12px 13px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.025)}
.sector-card .sc-head{display:flex;align-items:center;justify-content:space-between;gap:8px}
.sector-card .sc-name{font-size:12px;font-weight:600}
.sector-card .sc-pct{font:700 15px var(--mono)}
.sector-card .sc-sub{margin-top:6px;font-size:10px;color:var(--dim);display:flex;gap:8px}
.task-row{display:flex;align-items:flex-start;gap:10px;padding:11px 12px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.02);margin-bottom:8px}
.task-row.done{border-color:rgba(55,226,255,.28);background:rgba(55,226,255,.05)}
.task-row .tk{width:22px;height:22px;border-radius:6px;display:grid;place-items:center;background:rgba(255,200,87,.14);color:var(--gold);font-size:12px;flex:none}
.task-row.done .tk{background:rgba(55,226,255,.14);color:var(--cyan)}
.task-row .tb{flex:1;min-width:0}
.task-row .tb b{display:block;font-size:12px;font-weight:600}
.task-row .tb small{display:block;font-size:10px;color:var(--dim);margin-top:3px}
.task-row .xp{font:600 11px var(--mono);color:var(--gold);white-space:nowrap}
.inspector{padding:0;display:flex;flex-direction:column;min-height:0;overflow:hidden}
.inspector-tabs{display:flex;gap:4px;padding:6px;border-bottom:1px solid var(--line);background:rgba(8,14,26,.45);flex:none}
.inspector-tabs button{flex:1;padding:7px 6px;font-size:10px;border:1px solid transparent;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer}
.inspector-tabs button.on{color:var(--cyan);background:rgba(55,226,255,.12);border-color:rgba(55,226,255,.24)}
.inspector-pane{display:none;padding:11px 13px 13px;overflow-y:auto;min-height:0;flex:1}
.inspector-pane.on{display:block}
.inspector-pane .market-gate{margin-bottom:10px}
.inspector-pane .order-panel-title{font-size:11px;color:var(--muted);margin-bottom:8px;letter-spacing:.5px}
.book-grid{display:grid;grid-template-columns:1fr 1fr;gap:7px}
.book-item{padding:8px 9px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.02)}
.book-item span{display:block;font-size:9px;color:var(--dim)}
.book-item b{display:block;font-size:12px;font-weight:600;margin-top:3px;font-variant-numeric:tabular-nums}
.book-note{font-size:9px;color:var(--dim);line-height:1.7;margin-top:10px;padding:8px;border:1px dashed var(--line);border-radius:7px}
.trade-ai-summary{padding:9px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(55,226,255,.04);
  font-size:11px;line-height:1.7;color:#cfe2ff;margin-bottom:9px}
.advice-rendered{font-size:11px;line-height:1.65}
.ai-advice-box{padding:12px 14px;border:1px solid var(--line);border-radius:12px;
  background:linear-gradient(180deg,rgba(255,255,255,.035),rgba(255,255,255,.012));margin-bottom:12px}
.advice-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:7px;padding-bottom:6px;border-bottom:1px dashed var(--line)}
.advice-head b{font-size:11px;font-weight:600;color:var(--text);letter-spacing:.5px}
.advice-head span{flex:none;font-size:8px;color:var(--muted);border:1px solid var(--line);border-radius:99px;padding:2px 6px}
.advice-list{display:grid;gap:0}
.advice-item{display:grid;grid-template-columns:20px minmax(0,1fr);gap:6px;align-items:center;padding:5px 0;border-bottom:1px solid var(--line)}
.advice-item:last-child{border-bottom:0;padding-bottom:1px}
.advice-no{width:18px;height:18px;border-radius:5px;display:grid;place-items:center;margin-top:0;
  background:var(--soft-bg);border:1px solid var(--line);color:var(--cyan);font-size:8px;font-weight:600;font-variant-numeric:tabular-nums}
.advice-item.risk .advice-no{color:var(--gold);border-color:rgba(255,200,87,.38)}
.advice-text{min-width:0;font-size:11px;line-height:1.5;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.adv-num{color:var(--gold);font-weight:600;font-variant-numeric:tabular-nums}
.adv-key{color:var(--cyan);font-weight:600}
.adv-riskword{color:var(--gold);font-weight:600}
.trade-ai-actions{display:flex;gap:6px;margin:8px 0 10px}
.trade-ai-actions button{flex:1;padding:7px;font-size:10px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text);cursor:pointer}
.trade-ai-actions button.primary{border:0;background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;font-weight:600}
.trade-ai-list{display:flex;flex-direction:column;gap:6px}
.trade-ai-item{padding:7px 8px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.02);font-size:10px;line-height:1.5}
.trade-ai-item .tai{display:flex;align-items:center;gap:5px;margin-bottom:3px}
.trade-ai-item .tai b{font-size:10px}.trade-ai-item .tai span{font-size:9px;color:var(--dim);margin-left:auto}
.trade-ai-item p{margin:0;color:var(--muted);font-size:9px;line-height:1.55;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}


/* AI */
.mode-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}
.mode-card{padding:16px;border-radius:14px;border:1px solid var(--line);background:rgba(255,255,255,.02);cursor:pointer;transition:.16s}
.mode-card:hover{border-color:var(--line2);background:rgba(55,226,255,.04)}
.mode-card.on{border-color:rgba(55,226,255,.55);background:linear-gradient(160deg,rgba(55,226,255,.14),rgba(55,226,255,.03));box-shadow:0 0 30px rgba(55,226,255,.1)}
.mode-card .ic{font-size:22px}
.mode-card b{display:block;margin:8px 0 5px;font-size:14px}
.mode-card p{font-size:11px;color:var(--muted);line-height:1.65}
.mode-tabs-card{padding:12px 14px}
.ai-mode-head{display:flex;align-items:center;gap:8px;font-size:12px;font-weight:600;letter-spacing:.5px;color:#cfe2ff;margin-bottom:9px}.ai-mode-head .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan)}
.ai-mode-tabs{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}
.ai-mode-tab{display:flex;align-items:center;gap:9px;min-width:0;padding:10px 12px;border-radius:10px;
  border:1px solid var(--line);background:rgba(255,255,255,.02);color:var(--text);text-align:left;cursor:pointer;
  font-family:inherit;transition:.16s}
.ai-mode-tab:hover{border-color:var(--line2);background:rgba(55,226,255,.04)}
.ai-mode-tab.on{border-color:rgba(55,226,255,.55);background:linear-gradient(160deg,rgba(55,226,255,.14),rgba(55,226,255,.03));
  box-shadow:inset 0 -2px 0 var(--cyan),0 0 22px rgba(55,226,255,.08)}
.ai-mode-tab .ic{font-size:17px;flex:none}
.ai-mode-tab .tx{min-width:0;display:block}
.ai-mode-tab b{display:block;font-size:12px;line-height:1.3}
.ai-mode-tab small{display:block;margin-top:3px;font-size:9px;line-height:1.4;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media(max-width:720px){.ai-mode-tabs{grid-template-columns:1fr}.ai-mode-tab small{white-space:normal}}
.ai-tab-cols{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:14px;align-items:start;margin-top:14px}
.ai-tab-cols > .card{min-width:0}
@media(max-width:820px){.ai-tab-cols{grid-template-columns:minmax(0,1fr)}}
.auto-status{display:flex;flex-wrap:wrap;align-items:center;gap:8px;padding:10px 12px;border:1px solid var(--line);border-radius:10px;
  background:rgba(55,226,255,.035);margin-bottom:12px;font-size:10px}
.auto-status .st{display:inline-flex;align-items:center;gap:5px;padding:3px 8px;border-radius:99px;border:1px solid var(--line);font-weight:600}
.auto-status .st.armed{color:#42e6a4;border-color:rgba(66,230,164,.4);background:rgba(66,230,164,.08)}
.auto-status .st.paused{color:var(--gold);border-color:rgba(255,200,87,.4);background:rgba(255,200,87,.08)}
.auto-status .st.stopped,.auto-status .st.disarmed{color:var(--muted);background:rgba(255,255,255,.03)}
.auto-status .st.running{color:var(--cyan);border-color:rgba(55,226,255,.4)}
.auto-status .metric{color:var(--muted);white-space:nowrap}
.auto-status .metric b{color:var(--text);font-weight:600}
.auto-actions{display:flex;flex-wrap:wrap;gap:6px;margin-left:auto}
.auto-actions button{padding:5px 9px;font-size:9px;border-radius:6px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text);cursor:pointer}
.auto-actions button.primary{border-color:rgba(55,226,255,.4);color:var(--cyan);background:rgba(55,226,255,.08)}
.auto-actions button.danger{border-color:rgba(255,107,133,.35);color:#ff9aae;background:rgba(255,107,133,.07)}
.advice-toolbar{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:8px;font-size:9px;color:var(--muted)}
.advice-toolbar b{color:var(--text);font-size:10px}
.advice-toolbar .pill{padding:2px 7px;border:1px solid var(--line);border-radius:99px;background:rgba(255,255,255,.02)}
.advice-line{display:grid;grid-template-columns:auto minmax(0,1fr) auto;align-items:center;gap:7px;padding:7px 2px;
  border-bottom:1px solid var(--line);cursor:pointer;min-width:0}
.advice-line:last-child{border-bottom:0}
.advice-line:hover{background:rgba(55,226,255,.04)}
.advice-line .tag{flex:none}
.advice-line .main{min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;font-size:10px;color:var(--muted)}
.advice-line .main b{color:var(--text);font-size:11px;margin-right:4px}
.advice-line .meta{flex:none;font-size:8px;color:var(--dim);white-space:nowrap}
.advice-line .meta .conf{color:var(--cyan)}
.modal-mask{position:fixed;inset:0;z-index:80;background:rgba(3,7,15,.72);backdrop-filter:blur(5px);display:none;align-items:center;justify-content:center;padding:18px}
.modal-mask.on{display:flex}
.modal-card{width:min(680px,96vw);max-height:88vh;overflow:auto;border:1px solid var(--line2);border-radius:14px;
  background:linear-gradient(180deg,#0c1626,#08111f);box-shadow:0 20px 70px rgba(0,0,0,.55);padding:16px}
.modal-card h4{margin:0 0 10px;font-size:13px;color:var(--text);display:flex;align-items:center;gap:7px}
.modal-card h4 .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan)}
.modal-close{margin-left:auto;border:0;background:transparent;color:var(--muted);cursor:pointer;font-size:16px;line-height:1}
.modal-body{font-size:11px;line-height:1.7;color:var(--muted)}
.modal-actions{display:flex;justify-content:flex-end;gap:8px;margin-top:14px;padding-top:12px;border-top:1px solid var(--line)}
.modal-actions button{padding:7px 13px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text);cursor:pointer;font-size:10px}
.modal-actions button.primary{border:0;background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;font-weight:700}
.modal-actions button.danger{border-color:rgba(255,77,109,.42);background:rgba(255,77,109,.1);color:#ff9f9f}
.modal-card.confirm-card{width:min(520px,94vw);padding:18px 20px}
.confirm-head{display:flex;align-items:flex-start;gap:12px}
.confirm-ic{flex:none;width:38px;height:38px;border-radius:11px;display:grid;place-items:center;font-size:11px;font-weight:800;letter-spacing:.5px;
  color:var(--cyan);background:var(--soft-bg,rgba(55,226,255,.08));border:1px solid var(--line2)}
.confirm-ic.danger{color:var(--up);border-color:var(--up);background:rgba(255,77,109,.08)}
.confirm-copy{flex:1;min-width:0}
.confirm-kicker{font-size:8px;letter-spacing:1.6px;color:var(--dim);text-transform:uppercase;margin-bottom:3px}
.confirm-copy h4{margin:0 0 6px;font-size:14px;font-weight:700;color:var(--text);display:block}
.confirm-text{font-size:11px;line-height:1.75;color:var(--muted)}
.confirm-detail{display:grid;gap:6px;margin-top:11px;padding:9px 10px;border:1px solid var(--line);border-radius:8px;
  background:var(--soft-bg,rgba(255,255,255,.03));font-size:10px;line-height:1.5;color:var(--muted)}
.confirm-detail span{display:flex;align-items:baseline;gap:7px}
.confirm-detail b{flex:none;color:var(--text);font-weight:600}
.preview-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:7px;margin:8px 0}
.preview-grid .kv{padding:7px 8px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.02)}
.preview-grid .kv span{display:block;font-size:8px;color:var(--dim)}
.preview-grid .kv b{display:block;font-size:12px;margin-top:2px;color:var(--text);font-variant-numeric:tabular-nums}
.preview-warn{padding:7px 9px;border:1px solid rgba(255,200,87,.35);border-radius:7px;background:rgba(255,200,87,.07);color:var(--gold);font-size:9px;margin-top:6px}
.mandate-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}
.mandate-grid label{display:block;font-size:9px;color:var(--muted)}
.mandate-grid input,.mandate-grid select{width:100%;margin-top:4px;padding:7px 8px;border:1px solid var(--line);border-radius:6px;
  background:rgba(255,255,255,.03);color:var(--text);font-size:10px;box-sizing:border-box}
.mandate-grid .full{grid-column:1/-1}
.check-line{display:flex;align-items:center;gap:6px;font-size:9px;color:var(--muted);margin-top:8px}
.check-line input{width:auto;margin:0}
@media(max-width:720px){.preview-grid,.mandate-grid{grid-template-columns:1fr}}
.decision{padding:12px 14px;border-radius:12px;border:1px solid var(--line);background:rgba(255,255,255,.02);margin-bottom:10px}
.decision .head{display:flex;align-items:center;gap:8px}
.decision .head b{font-size:13px}
.decision .conf{margin-left:auto;font-size:10px;color:var(--gold)}
.decision .reason{font-size:11px;color:var(--muted);line-height:1.7;margin-top:7px}
.decision .risk{font-size:10px;color:#ff9f9f;margin-top:5px}
.decision .dsec{display:grid;grid-template-columns:62px minmax(0,1fr);gap:8px;align-items:start;margin-top:7px}
.decision .dsec .lb{font-size:9px;line-height:1.7;text-align:center;border-radius:4px;padding:1px 3px;
  color:var(--cyan);border:1px solid rgba(55,226,255,.2);background:rgba(55,226,255,.06);white-space:nowrap}
.decision .dsec .lb.ai{color:#b9c9ff;border-color:rgba(150,170,255,.24);background:rgba(150,170,255,.06)}
.decision .dsec .lb.risk{color:#ff9f9f;border-color:rgba(255,120,120,.26);background:rgba(255,120,120,.06)}
.decision .dsec .lb.invalid{color:var(--gold);border-color:rgba(255,200,87,.28);background:rgba(255,200,87,.06)}
.decision .dsec .reason{margin:0}
.decision .dsec .risk{margin:0;line-height:1.65}
.decision .invalid{font-size:10px;color:var(--gold);line-height:1.65;margin:0}
.decision .act{display:flex;gap:8px;margin-top:9px}
.decision .act button{font-size:11px;padding:6px 12px}
.decision .act .btn-primary:disabled{background:rgba(255,255,255,.04);color:var(--dim);border:1px solid var(--line);
  box-shadow:none;opacity:1;filter:none;cursor:not-allowed}
.trace{font-size:11px;color:var(--muted);padding:9px 0;border-bottom:1px dashed rgba(86,140,210,.12);line-height:1.6}
.trace b{color:#cfe2ff}

/* 天梯 */
.podium{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;align-items:end;margin-bottom:16px}
.pod{padding:14px;border-radius:14px;text-align:center;border:1px solid var(--line);background:rgba(255,255,255,.025);position:relative}
.pod.first{background:linear-gradient(180deg,rgba(255,200,87,.16),rgba(255,200,87,.02));border-color:rgba(255,200,87,.45);padding-top:22px}
.pod .medal{font-size:26px}
.pod .nm{font-size:13px;font-weight:700;margin-top:6px}
.pod .ret{font-size:20px;font-weight:800;margin-top:4px}
.pod .eq{font-size:10px;color:var(--dim);margin-top:3px}
.myrank{display:flex;align-items:center;gap:18px;padding:16px 20px;border-radius:14px;
  background:linear-gradient(100deg,rgba(55,226,255,.12),rgba(77,141,255,.04));border:1px solid rgba(55,226,255,.28)}
.myrank .rk{font-size:34px;font-weight:900;color:var(--cyan);text-shadow:0 0 20px rgba(55,226,255,.4)}
.myrank .meta{font-size:11px;color:var(--muted);line-height:1.8}
.bars{display:flex;gap:4px;align-items:flex-end;height:44px}
.bars i{flex:1;border-radius:2px 2px 0 0;background:linear-gradient(180deg,#37e2ff,rgba(55,226,255,.2))}

/* 设置 */
.form-grid{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.avatar-pick{display:flex;gap:8px;flex-wrap:wrap}
.seg{display:flex;gap:6px;background:rgba(255,255,255,.03);padding:3px;border-radius:9px}
.seg button{flex:1;padding:7px;font-size:11px;border:0;background:transparent;color:var(--muted);border-radius:7px;cursor:pointer}
.seg button.on{background:rgba(55,226,255,.16);color:var(--cyan)}
/* 设置分页 */
.set-tabs{display:flex;gap:4px;padding:4px;margin-bottom:14px;border:1px solid var(--line);border-radius:12px;
  background:linear-gradient(180deg,rgba(13,23,40,.92),rgba(8,14,25,.92));overflow-x:auto}
.set-tabs button{flex:1;min-width:92px;padding:9px 10px;border:0;border-radius:9px;background:transparent;
  color:var(--muted);font-size:12px;cursor:pointer;white-space:nowrap;transition:.16s}
.set-tabs button:hover{color:#cfe6ff;background:rgba(55,226,255,.05)}
.set-tabs button.on{color:var(--cyan);background:linear-gradient(180deg,rgba(55,226,255,.16),rgba(55,226,255,.05));
  box-shadow:0 0 18px rgba(55,226,255,.1) inset}
.set-pane{display:none}
.set-pane.on{display:block;animation:fade .24s ease}
/* 数据与来源 */
.src-user-grid{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.src-user-card{border:1px solid var(--line);border-radius:12px;padding:13px;background:rgba(255,255,255,.02)}
.src-user-card h4{margin:0 0 4px;font-size:13px;color:#e4f4ff;display:flex;align-items:center;gap:7px}
.src-user-card h4 .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan);flex:none}
.src-user-card .sub{font-size:10px;color:var(--muted);line-height:1.6;margin-bottom:9px}
.src-user-list{display:flex;flex-direction:column;gap:6px}
.src-user-item{display:flex;align-items:center;gap:8px;padding:7px 8px;border:1px solid var(--line);border-radius:8px;background:rgba(0,0,0,.12);font-size:11px;color:#b9cfe3}
.src-user-item .nm{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.src-user-item .st{font-size:9px;color:#8fa3c0;white-space:nowrap}
.src-user-item input{appearance:none;-webkit-appearance:none;width:15px;height:15px;border:1px solid #2a5570;border-radius:4px;background:#081421;position:relative;flex:0 0 auto;cursor:pointer}
.src-user-item input:checked{background:#123b35;border-color:var(--cyan)}
.src-user-item input:checked:after{content:"";position:absolute;left:4px;top:1px;width:4px;height:8px;border:solid #8cf3d9;border-width:0 2px 2px 0;transform:rotate(45deg)}
.src-lock-note{display:flex;gap:7px;align-items:flex-start;padding:8px 9px;border:1px solid rgba(255,191,105,.28);border-radius:8px;background:rgba(255,191,105,.06);color:#d8bb8a;font-size:10px;line-height:1.6}
.src-usage-line{display:flex;justify-content:space-between;gap:10px;padding:7px 0;border-bottom:1px solid rgba(255,255,255,.06);font-size:11px;color:#b9cfe3}
.src-usage-line:last-child{border-bottom:0}
.src-usage-line b{font-family:var(--mono);color:#e4f4ff}
.src-usage-total{display:flex;justify-content:space-between;align-items:baseline;margin-bottom:8px;color:#8fa3c0;font-size:11px}
.src-usage-total b{font:600 22px var(--mono);color:var(--cyan)}
.src-ai-strip{display:flex;gap:6px;flex-wrap:wrap;align-items:center;padding:8px 10px;margin:0 0 12px;border:1px solid rgba(55,226,255,.16);border-radius:10px;background:linear-gradient(90deg,rgba(55,226,255,.07),rgba(55,226,255,.015));font-size:10px;color:#9fb6cd}
.src-ai-strip .src-chip{display:inline-flex;align-items:center;gap:6px;padding:3px 8px;border:1px solid rgba(55,226,255,.12);border-radius:7px;background:rgba(5,16,26,.42);white-space:nowrap}
.src-ai-strip .src-chip i{font-style:normal;color:#6f8ba4;font-size:9px}
.src-ai-strip .src-chip b{color:#d6ecff;font-weight:500}
.src-ai-strip .src-chip em{font-style:normal;color:#7f9ab0;font-size:9px}
.src-ai-strip b{color:#cfeaff;font-weight:500}
.src-ai-strip .sep{color:#38546d}
@media(max-width:700px){.src-user-grid{grid-template-columns:1fr}}
/* 日志 */
.log-cats{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:8px}
.log-cats button{padding:6px 10px;font-size:11px;border-radius:8px;border:1px solid var(--line);
  background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer}
.log-cats button.on{color:var(--cyan);border-color:rgba(55,226,255,.35);background:rgba(55,226,255,.12)}
.log-scope{padding:5px 10px;font-size:11px;border-radius:8px;border:1px solid var(--line);
  background:transparent;color:var(--muted);cursor:pointer}
.log-list{display:flex;flex-direction:column;gap:8px;max-height:56vh;overflow-y:auto}
.log-row{border:1px solid var(--line);border-left:3px solid #6b7a90;border-radius:10px;
  padding:10px 12px;background:rgba(255,255,255,.02)}
.log-row.auth{border-left-color:#ff6b85}.log-row.session{border-left-color:#ffc46b}
.log-row.rate{border-left-color:#c9a7ff}.log-row.network{border-left-color:#55c8ff}
.log-row.format{border-left-color:#ff9f6b}.log-row.data{border-left-color:#20d3a4}
.log-row.trade{border-left-color:#7ee787}
.log-head{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.log-cat{font-size:10px;padding:2px 7px;border-radius:5px;background:rgba(255,255,255,.06);border:1px solid var(--line)}
.log-src{font-size:10px;color:var(--muted)}
.log-time{font-size:10px;color:var(--muted);margin-left:auto}
.log-msg{margin-top:6px;font-size:12px;line-height:1.55;color:#dbe8ff;word-break:break-all}
.log-row details{margin-top:6px}.log-row summary{font-size:10px;color:var(--muted);cursor:pointer}
.log-row pre{margin:6px 0 0;padding:8px;border-radius:7px;background:#070d18;border:1px solid var(--line);
  font-size:10px;color:#a9bdd8;white-space:pre-wrap;word-break:break-all;max-height:220px;overflow:auto}
.log-kpi .v{font-size:22px;font-weight:700;margin-top:4px}
.log-empty{padding:24px;text-align:center;color:var(--muted);font-size:12px}

/* toast & tooltip */
#tip{position:fixed;z-index:99;pointer-events:none;display:none;min-width:120px;padding:8px 10px;border-radius:8px;
  background:rgba(8,14,26,.96);border:1px solid rgba(55,226,255,.3);box-shadow:0 10px 30px rgba(0,0,0,.5);font-size:11px;line-height:1.7;color:#dbe9ff}
#tip b{color:#fff}
#toast{position:fixed;right:24px;bottom:26px;z-index:100;display:flex;flex-direction:column;gap:8px}
.toast{padding:11px 16px;border-radius:10px;background:rgba(10,20,34,.95);border:1px solid rgba(55,226,255,.3);font-size:12px;
  box-shadow:0 12px 30px rgba(0,0,0,.4);animation:slide .25s ease}
.toast.err{border-color:rgba(255,77,109,.5);color:#ffb3c0}
@keyframes slide{from{opacity:0;transform:translateX(20px)}to{opacity:1;transform:none}}

@media(max-width:1280px){
  .g4{grid-template-columns:repeat(2,1fr)}
  .hud-stats{gap:16px}
  main{padding:16px 18px 32px}
}
@media(max-width:1024px){
  #shell{grid-template-columns:72px 1fr}
  .brand{width:auto}
  .brand b{display:none}
  .countdown{display:none}
  .g3,.g-2-1,.g-1-2,.g-3-1{grid-template-columns:1fr}
  .g2{grid-template-columns:1fr}
}
@media(max-width:980px){
  .g4{grid-template-columns:repeat(2,1fr)}
  .trade-wrap{grid-template-columns:1fr}
  .watchlist{display:flex;overflow-x:auto;max-height:none;gap:6px}
  .wl-item{min-width:140px}
  .heat{grid-template-columns:repeat(3,1fr)}
}
@media(max-width:1280px){
  .task-chip{display:none}
  .trade-head{grid-template-columns:minmax(170px,1fr) auto minmax(220px,1fr);gap:12px}
  .trade-stats{grid-column:1/-1;grid-row:2;grid-template-columns:repeat(4,minmax(54px,1fr))}
  .trade-actions{grid-column:3;grid-row:1}
  .trade-body{grid-template-columns:minmax(0,1fr) 320px}
}
@media(max-width:980px){
  #s-trade.on{height:auto;min-height:0}
  .trade-head{grid-template-columns:minmax(0,1fr) auto;gap:8px 12px}
  .trade-name h2{font-size:22px}
  .trade-quote{grid-column:1/-1;grid-row:2;justify-content:flex-start}
  .trade-quote strong{font-size:30px}
  .trade-stats{grid-column:1/-1;grid-row:3;grid-template-columns:repeat(4,1fr);order:4}
  .trade-actions{grid-column:2;grid-row:1}
  .trade-body{grid-template-columns:1fr}
  .chart-card .chart-host{min-height:300px}
  .trade-dock{height:210px}
  .inspector{min-height:460px}
  .news-grid{grid-template-columns:repeat(2,1fr)}
}
@media(prefers-reduced-motion:reduce){
  *,*:before,*:after{animation-duration:.001ms!important;animation-iteration-count:1!important;transition-duration:.001ms!important}
}
html.reduce-motion *,html.reduce-motion *:before,html.reduce-motion *:after{animation:none!important;transition:none!important}

/* ==================== 主题系统 ==================== */
body.theme-switching *,body.theme-switching *:before,body.theme-switching *:after{transition:none!important;animation:none!important}
body[class*="theme-"]{
  background:var(--theme-bg);
  background-color:var(--bg0);
  color:var(--text);
  font-family:var(--theme-font);
  transition:none;
}
body[class*="theme-"]:before{
  background-image:var(--theme-grid);
  opacity:var(--theme-grid-opacity,.22);
}
body[class*="theme-"] header{
  background:var(--header-bg);
  border-color:var(--line);
}
body[class*="theme-"] nav{
  background:var(--nav-bg);
  border-color:var(--line);
}
body[class*="theme-"] .card{
  background:var(--card-bg);
  border-color:var(--line);
  box-shadow:var(--card-shadow,0 10px 26px rgba(0,0,0,.18));
}
body[class*="theme-"] .card:before{background:var(--card-sheen)}
body[class*="theme-"] .card h3,
body[class*="theme-"] .trade-name h2,
body[class*="theme-"] .chart-card-title{color:var(--text)}
body[class*="theme-"] .hero{background:var(--hero-bg)}
body[class*="theme-"] #gate{background:var(--gate-bg)}
body[class*="theme-"] .gate-card{background:var(--gate-card);border-color:var(--line2)}
body[class*="theme-"] .input{background:var(--input-bg);border-color:var(--line);color:var(--text)}
body[class*="theme-"] .brand .orb,
body[class*="theme-"] .gate-logo .orb{background:var(--accent-grad);color:var(--accent-ink);box-shadow:0 0 22px var(--accent-shadow)}
body[class*="theme-"] .btn-primary,
body[class*="theme-"] .trade-ai-actions button.primary{background:var(--accent-grad);color:var(--accent-ink);box-shadow:var(--accent-shadow)}
body[class*="theme-"] .btn-ghost,
body[class*="theme-"] .quick button,
body[class*="theme-"] .shares-input button,
body[class*="theme-"] .trade-actions button,
body[class*="theme-"] .trade-ai-actions button:not(.primary),
body[class*="theme-"] .tf-tabs button,
body[class*="theme-"] .dock-tabs button,
body[class*="theme-"] .inspector-tabs button{
  background:var(--soft-bg);border-color:var(--line);color:var(--text);
}
body[class*="theme-"] .btn-ghost:hover,
body[class*="theme-"] .quick button:hover,
body[class*="theme-"] .trade-actions button:hover{background:var(--soft-bg);border-color:var(--line2);color:var(--cyan)}
body[class*="theme-"] .buy-btn{background:var(--up);color:#fff}
body[class*="theme-"] .sell-btn{background:var(--down);color:#06140f}
body[class*="theme-"] .countdown,
body[class*="theme-"] .player,
body[class*="theme-"] .quote-card,
body[class*="theme-"] .wl-item,
body[class*="theme-"] .pos-mini,
body[class*="theme-"] .news-mini,
body[class*="theme-"] .ach,
body[class*="theme-"] .book-item,
body[class*="theme-"] .trade-ai-item,
body[class*="theme-"] .mode-card,
body[class*="theme-"] .decision,
body[class*="theme-"] .pod,
body[class*="theme-"] .theme-pick{
  background:var(--soft-bg);border-color:var(--line);
}
body[class*="theme-"] .wl-item.on,
body[class*="theme-"] .mode-card.on{
  background:var(--soft-bg);border-color:var(--line2);box-shadow:inset 0 -2px 0 var(--cyan);
}
body[class*="theme-"] .set-tabs button:hover,
body[class*="theme-"] .nav-item:hover{color:var(--text);background:var(--soft-bg)}
body[class*="theme-"] .set-tabs button.on,
body[class*="theme-"] .seg button.on,
body[class*="theme-"] .tabs button.on,
body[class*="theme-"] .nav-item.on,
body[class*="theme-"] .tf-tabs button.on,
body[class*="theme-"] .dock-tabs button.on,
body[class*="theme-"] .inspector-tabs button.on{
  background:var(--soft-bg);color:var(--cyan);border-color:var(--line2);
}
body[class*="theme-"] .trade-ai-summary,
body[class*="theme-"] .trace b,
body[class*="theme-"] .log-msg{color:var(--text)}
body.theme-3 #homeAI div,
body.theme-3 #aiSummary div{color:var(--text)!important}
body[class*="theme-"] .market-gate,
body[class*="theme-"] .trade-ai-summary,
body[class*="theme-"] .task-chip{background:var(--soft-bg);border-color:var(--line)}
body[class*="theme-"] .inspector-tabs{background:var(--soft-bg)}
body[class*="theme-"] .set-tabs{background:var(--soft-bg)}
body[class*="theme-"] .set-tabs button.on{box-shadow:inset 0 0 0 1px var(--line2)}
body[class*="theme-"] .task-chip .ti{background:var(--soft-bg);color:var(--gold)}
body[class*="theme-"] td{border-bottom-color:var(--line)}
body[class*="theme-"] .log-row pre{background:var(--input-bg);border-color:var(--line)}
body[class*="theme-"] #tip,
body[class*="theme-"] .toast{background:var(--gate-card);border-color:var(--line2);color:var(--text)}
body.theme-7 header,
body.theme-7 .card,
body.theme-7 .gate-card{backdrop-filter:blur(18px)}
body[class*="theme-"] .modal-mask{background:rgba(3,7,15,.58)}
body.theme-3 .modal-mask{background:rgba(58,44,28,.34)}
body[class*="theme-"] .modal-card{background:var(--gate-card);border-color:var(--line2);color:var(--text);box-shadow:var(--card-shadow,0 22px 70px rgba(0,0,0,.42))}
body[class*="theme-"] .modal-body{color:var(--muted)}
body[class*="theme-"] .modal-actions{border-top-color:var(--line)}
body[class*="theme-"] .modal-actions button{background:var(--soft-bg);border-color:var(--line);color:var(--text)}
body[class*="theme-"] .modal-actions button.primary{background:var(--accent-grad);border-color:transparent;color:var(--accent-ink);box-shadow:var(--accent-shadow)}
body[class*="theme-"] .modal-actions button.danger{background:transparent;border-color:var(--up);color:var(--up)}
body[class*="theme-"] .mandate-grid input,
body[class*="theme-"] .mandate-grid select{background:var(--input-bg);border-color:var(--line);color:var(--text)}
body.theme-7 .modal-card{backdrop-filter:blur(22px)}

/* 01 科幻战术指挥舱 */
body.theme-1{
  --bg0:#040b09;--bg1:#071511;--bg2:#0a1d17;
  --panel:rgba(7,21,17,.82);--panel2:rgba(10,29,23,.68);
  --line:rgba(99,255,176,.18);--line2:rgba(99,255,176,.34);
  --cyan:#63ffb0;--blue:#58a6ff;--gold:#ffbd5c;--purple:#a78bfa;
  --up:#ff5d73;--down:#22d3a5;--text:#d8ffe9;--muted:#6f9d88;--dim:#4f7564;--r:7px;
  --theme-bg:radial-gradient(1000px 560px at 16% -10%,rgba(99,255,176,.12),transparent 62%),radial-gradient(900px 500px at 100% 0%,rgba(88,166,255,.08),transparent 62%),linear-gradient(180deg,#040b09,#06120e 50%,#040b09);
  --theme-grid:repeating-linear-gradient(0deg,transparent 0 3px,rgba(99,255,176,.032) 3px 4px);--theme-grid-opacity:.32;
  --header-bg:linear-gradient(180deg,rgba(7,21,17,.98),rgba(4,14,11,.92));
  --nav-bg:linear-gradient(180deg,rgba(7,21,17,.96),rgba(4,12,9,.97));
  --card-bg:linear-gradient(180deg,rgba(7,21,17,.94),rgba(5,16,12,.9));
  --card-sheen:linear-gradient(120deg,rgba(99,255,176,.07),transparent 42%);
  --input-bg:#04110d;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(99,255,176,.12),transparent 70%),#040b09;
  --gate-card:linear-gradient(180deg,rgba(8,26,20,.97),rgba(4,12,9,.98));
  --hero-bg:linear-gradient(115deg,rgba(9,32,24,.94),rgba(4,15,11,.92)),radial-gradient(500px 200px at 90% 0%,rgba(99,255,176,.14),transparent);
  --soft-bg:rgba(99,255,176,.055);--accent-grad:linear-gradient(135deg,#63ffb0,#2fd6a0);--accent-ink:#03120c;
  --accent-shadow:0 8px 24px rgba(99,255,176,.18);--theme-font:"Microsoft YaHei","PingFang SC",sans-serif;
}
body.theme-1 header{border-left:3px solid var(--cyan)}

/* 02 暗黑奇幻公会 */
body.theme-2{
  --bg0:#0b0712;--bg1:#140d21;--bg2:#1b102c;
  --panel:rgba(20,13,33,.9);--panel2:rgba(27,16,44,.72);
  --line:#4b3463;--line2:#6e4d8c;
  --cyan:#d8b46a;--blue:#a77cff;--gold:#f0c96a;--purple:#a77cff;
  --up:#e35d6a;--down:#4fbf9f;--text:#efe4ff;--muted:#a18ab8;--dim:#75618c;--r:12px;
  --theme-bg:radial-gradient(circle at 18% 0%,#241238 0,transparent 38%),radial-gradient(circle at 86% 100%,#2a153b 0,transparent 42%),#0b0712;
  --theme-grid:radial-gradient(rgba(216,180,106,.08) .5px,transparent .6px);--theme-grid-opacity:.2;
  --header-bg:linear-gradient(180deg,rgba(26,16,42,.98),rgba(15,9,25,.94));
  --nav-bg:linear-gradient(180deg,rgba(20,13,33,.97),rgba(12,8,20,.98));
  --card-bg:linear-gradient(180deg,rgba(22,14,36,.95),rgba(15,9,25,.92));
  --card-sheen:linear-gradient(120deg,rgba(216,180,106,.07),transparent 44%);
  --input-bg:#0e0918;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(167,124,255,.18),transparent 70%),#0b0712;
  --gate-card:linear-gradient(180deg,rgba(27,16,44,.97),rgba(13,8,22,.98));
  --hero-bg:linear-gradient(115deg,rgba(33,20,47,.95),rgba(15,9,25,.92)),radial-gradient(500px 200px at 90% 0%,rgba(216,180,106,.12),transparent);
  --soft-bg:rgba(216,180,106,.07);--accent-grad:linear-gradient(135deg,#d8b46a,#a77cff);--accent-ink:#150d22;
  --accent-shadow:0 8px 24px rgba(216,180,106,.16);--theme-font:"KaiTi","STKaiti","Microsoft YaHei",serif;
}
body.theme-2 header{border-top:2px solid #7f5f2e}

/* 03 国风武侠镖局 */
body.theme-3{
  --bg0:#e9dfc9;--bg1:#f4ecd9;--bg2:#efe4ce;
  --panel:#f4ecd9;--panel2:#efe4ce;
  --line:#c8b795;--line2:#b9a782;
  --cyan:#9e2f24;--blue:#3a6f8f;--gold:#a97622;--purple:#3a6f8f;
  --up:#b83a2e;--down:#2f7d62;--text:#241d15;--muted:#7d6b52;--dim:#a08c70;--r:3px;
  --theme-bg:radial-gradient(circle at 12% 8%,rgba(120,80,40,.08),transparent 30%),radial-gradient(circle at 90% 80%,rgba(120,80,40,.07),transparent 35%),#e9dfc9;
  --theme-grid:radial-gradient(#8b7354 .5px,transparent .6px);--theme-grid-opacity:.24;
  --header-bg:#f2e8d4;--nav-bg:#e8dcc4;--card-bg:#f8f1e1;
  --card-sheen:linear-gradient(120deg,rgba(158,47,36,.035),transparent 42%);
  --input-bg:#f7f0de;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(158,47,36,.1),transparent 70%),#e9dfc9;
  --gate-card:#f4ecd9;--hero-bg:linear-gradient(115deg,#f8f1e1,#efe4ce),radial-gradient(500px 200px at 90% 0%,rgba(158,47,36,.06),transparent);
  --soft-bg:rgba(158,47,36,.06);--accent-grad:linear-gradient(135deg,#9e2f24,#7b2119);--accent-ink:#fdf4df;
  --accent-shadow:0 4px 0 #6e1f18;--theme-font:"Songti SC","SimSun","Microsoft YaHei",serif;
}
body.theme-3 header{border-top:2px solid #3b2a1a;border-bottom:1px solid #b9a782}
body.theme-3 .card h3,body.theme-3 .brand b,body.theme-3 .hud-item .v,body.theme-3 .player .nm,body.theme-3 .trade-name h2{color:#241d15}
body.theme-3 .nav-item{color:#7d6b52}
body.theme-3 .nav-item:hover{color:#241d15;background:rgba(158,47,36,.06)}
body.theme-3 .nav-item.on{color:#9e2f24;background:rgba(158,47,36,.08);border-color:rgba(158,47,36,.22)}
body.theme-3 .mode-chip{color:#9e2f24;background:rgba(158,47,36,.08);border-color:rgba(158,47,36,.28)}
body.theme-3 .countdown b,body.theme-3 .player .lv{color:#9e2f24}
body.theme-3 .tabs{background:rgba(120,90,50,.08)}
body.theme-3 .tabs button.on{color:#9e2f24;background:rgba(158,47,36,.1);box-shadow:inset 0 0 0 1px rgba(158,47,36,.25)}
body.theme-3 .brand .ver{color:#9e2f24;background:rgba(158,47,36,.08);border-color:rgba(158,47,36,.22)}
body.theme-3 .chart-card-head .dot,body.theme-3 .card h3 .dot{background:#9e2f24;box-shadow:none}
body.theme-3 .task-chip{border-color:rgba(169,118,34,.3);background:rgba(169,118,34,.07)}
body.theme-3 .set-tabs button:hover{color:#241d15;background:rgba(158,47,36,.05)}

/* 04 像素复古 8-bit */
body.theme-4{
  --bg0:#070714;--bg1:#0d0d22;--bg2:#16163a;
  --panel:#0d0d22;--panel2:#16163a;
  --line:#3b3b7a;--line2:#5a5aa0;
  --cyan:#00f0ff;--blue:#00b0ff;--gold:#ffe600;--purple:#ff2e88;
  --up:#ff3860;--down:#00e676;--text:#f4f0ff;--muted:#8b8bc0;--dim:#62629a;--r:0px;
  --theme-bg:linear-gradient(rgba(0,240,255,.035) 1px,transparent 1px),linear-gradient(90deg,rgba(0,240,255,.035) 1px,transparent 1px),radial-gradient(circle at 50% 0%,#14143a 0,transparent 55%);
  --theme-grid:linear-gradient(rgba(0,240,255,.045) 1px,transparent 1px),linear-gradient(90deg,rgba(0,240,255,.045) 1px,transparent 1px);
  --theme-grid-opacity:.45;
  --header-bg:#0d0d22;--nav-bg:#090916;--card-bg:#0d0d22;
  --card-sheen:linear-gradient(120deg,rgba(0,240,255,.05),transparent 40%);
  --input-bg:#09091a;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(0,240,255,.12),transparent 70%),#070714;
  --gate-card:#0d0d22;--hero-bg:#0d0d22;--soft-bg:#141432;
  --accent-grad:linear-gradient(135deg,#00f0ff,#00b0ff);--accent-ink:#070714;
  --accent-shadow:4px 4px 0 #ff2e88;--theme-font:"Fixedsys","Terminal","Consolas","Courier New",monospace;
}
body.theme-4 *{border-radius:0!important}
body.theme-4 header{border-bottom:3px solid var(--cyan);box-shadow:4px 4px 0 var(--purple)}
body.theme-4 .card{border:2px solid var(--line);box-shadow:4px 4px 0 #000}
body.theme-4 .brand b{text-shadow:2px 2px 0 #ff2e88}
body.theme-4 .trade-name h2{text-shadow:3px 3px 0 #3b2b7a}
body.theme-4 .btn-primary,body.theme-4 .trade-ai-actions button.primary{border:2px solid #000;box-shadow:4px 4px 0 #000}

/* 05 蒸汽朋克交易所 */
body.theme-5{
  --bg0:#17100c;--bg1:#21160f;--bg2:#2a1c12;
  --panel:rgba(33,22,15,.92);--panel2:rgba(42,28,18,.75);
  --line:#5a3a23;--line2:#7f552d;
  --cyan:#d99a4e;--blue:#62c4b4;--gold:#e0b35a;--purple:#62c4b4;
  --up:#e05a3a;--down:#4fbf9f;--text:#f1dfc5;--muted:#a08162;--dim:#7a6048;--r:6px;
  --theme-bg:radial-gradient(circle at 80% 10%,rgba(160,100,50,.14),transparent 30%),radial-gradient(circle at 10% 90%,rgba(80,120,120,.08),transparent 32%),#17100c;
  --theme-grid:repeating-linear-gradient(0deg,transparent 0 4px,rgba(217,154,78,.025) 4px 5px);--theme-grid-opacity:.28;
  --header-bg:linear-gradient(180deg,rgba(38,25,17,.98),rgba(24,16,11,.94));
  --nav-bg:linear-gradient(180deg,rgba(33,22,15,.97),rgba(20,13,9,.98));
  --card-bg:linear-gradient(180deg,rgba(35,23,16,.95),rgba(24,16,11,.92));
  --card-sheen:linear-gradient(120deg,rgba(217,154,78,.07),transparent 44%);
  --input-bg:#17100c;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(217,154,78,.14),transparent 70%),#17100c;
  --gate-card:linear-gradient(180deg,rgba(42,28,18,.97),rgba(22,14,10,.98));
  --hero-bg:linear-gradient(115deg,rgba(48,31,20,.95),rgba(23,15,10,.92)),radial-gradient(500px 200px at 90% 0%,rgba(217,154,78,.12),transparent);
  --soft-bg:rgba(217,154,78,.07);--accent-grad:linear-gradient(135deg,#d99a4e,#b98245);--accent-ink:#1a110b;
  --accent-shadow:0 8px 24px rgba(217,154,78,.16);--theme-font:"Georgia","KaiTi","Microsoft YaHei",serif;
}
body.theme-5 header{border-top:3px solid #b98245}
body.theme-5 nav{position:relative;overflow:hidden}
body.theme-5 nav:after{content:"⚙";position:absolute;right:-18px;bottom:30px;font-size:110px;color:rgba(217,154,78,.045);pointer-events:none}

/* 06 卡牌桌游大厅 */
body.theme-6{
  --bg0:#0c1b16;--bg1:#10241d;--bg2:#153027;
  --panel:rgba(16,36,29,.92);--panel2:rgba(21,48,39,.74);
  --line:#2f5a49;--line2:#4b7b64;
  --cyan:#e5b95c;--blue:#6aa9e0;--gold:#f0c96a;--purple:#d96b5f;
  --up:#e35d6a;--down:#4fbf9f;--text:#f4ead2;--muted:#9bb5a5;--dim:#6f8a78;--r:14px;
  --theme-bg:radial-gradient(circle at 50% 20%,#1b3c2f 0,transparent 55%),#0c1b16;
  --theme-grid:radial-gradient(rgba(229,185,92,.06) .5px,transparent .6px);--theme-grid-opacity:.2;
  --header-bg:linear-gradient(180deg,rgba(20,45,36,.98),rgba(12,28,23,.95));
  --nav-bg:linear-gradient(180deg,rgba(16,36,29,.97),rgba(9,22,18,.98));
  --card-bg:linear-gradient(180deg,rgba(18,40,32,.95),rgba(11,27,22,.93));
  --card-sheen:linear-gradient(120deg,rgba(229,185,92,.08),transparent 42%);
  --input-bg:#0e211b;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(229,185,92,.14),transparent 70%),#0c1b16;
  --gate-card:linear-gradient(180deg,rgba(21,48,39,.97),rgba(9,22,18,.98));
  --hero-bg:linear-gradient(115deg,rgba(27,60,47,.95),rgba(9,22,18,.92)),radial-gradient(500px 200px at 90% 0%,rgba(229,185,92,.12),transparent);
  --soft-bg:rgba(229,185,92,.07);--accent-grad:linear-gradient(135deg,#e5b95c,#c49a3f);--accent-ink:#173027;
  --accent-shadow:0 8px 24px rgba(229,185,92,.16);--theme-font:"Microsoft YaHei","PingFang SC",sans-serif;
}
body.theme-6 header{border-top:3px solid #b58b3d}
body.theme-6 .card{border-color:#2f5a49;box-shadow:0 8px 24px rgba(0,0,0,.28)}

/* 07 极简玻璃拟态 */
body.theme-7{
  --bg0:#07111f;--bg1:#0b1a31;--bg2:#07101d;
  --panel:rgba(13,26,46,.62);--panel2:rgba(20,38,66,.54);
  --line:rgba(150,200,255,.18);--line2:rgba(150,200,255,.32);
  --cyan:#70e1ff;--blue:#7aa7ff;--gold:#ffd166;--purple:#a78bfa;
  --up:#ff6b8a;--down:#4de3b0;--text:#eaf3ff;--muted:#8ea6c8;--dim:#5f7899;--r:18px;
  --theme-bg:radial-gradient(circle at 75% 12%,rgba(112,225,255,.16),transparent 30%),radial-gradient(circle at 16% 86%,rgba(167,139,250,.14),transparent 34%),linear-gradient(135deg,#07111f,#0b1a31 55%,#07101d);
  --theme-grid:linear-gradient(rgba(140,190,255,.035) 1px,transparent 1px),linear-gradient(90deg,rgba(140,190,255,.035) 1px,transparent 1px);--theme-grid-opacity:.26;
  --header-bg:linear-gradient(180deg,rgba(13,26,46,.7),rgba(9,20,37,.62));
  --nav-bg:linear-gradient(180deg,rgba(11,22,40,.62),rgba(7,16,30,.58));
  --card-bg:rgba(13,26,46,.58);
  --card-sheen:linear-gradient(120deg,rgba(112,225,255,.06),transparent 44%);
  --input-bg:rgba(8,18,34,.55);--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(112,225,255,.17),transparent 70%),#07111f;
  --gate-card:linear-gradient(180deg,rgba(15,31,54,.8),rgba(8,18,34,.78));
  --hero-bg:linear-gradient(115deg,rgba(20,42,70,.72),rgba(8,18,34,.7)),radial-gradient(500px 200px at 90% 0%,rgba(112,225,255,.16),transparent);
  --soft-bg:rgba(110,170,255,.08);--accent-grad:linear-gradient(135deg,#70e1ff,#8e9dff);--accent-ink:#06121f;
  --accent-shadow:0 10px 24px rgba(112,225,255,.18);--theme-font:"Microsoft YaHei","PingFang SC",sans-serif;
  --card-shadow:0 18px 44px rgba(0,0,0,.24);
}
body.theme-7 .card,
body.theme-7 header,
body.theme-7 .gate-card{border-color:rgba(150,200,255,.2)}

/* 08 末日废土电台 */
body.theme-8{
  --bg0:#18120e;--bg1:#221812;--bg2:#2a1d15;
  --panel:rgba(34,24,18,.94);--panel2:rgba(42,29,21,.78);
  --line:#4b3425;--line2:#6d4a2f;
  --cyan:#d8753f;--blue:#8aa9b8;--gold:#c7d36f;--purple:#c7d36f;
  --up:#d95a45;--down:#9fbf6a;--text:#ecdfc9;--muted:#9b8067;--dim:#75604c;--r:2px;
  --theme-bg:radial-gradient(circle at 20% 0%,rgba(216,117,63,.11),transparent 32%),repeating-linear-gradient(0deg,rgba(255,255,255,.014) 0 1px,transparent 1px 4px),#18120e;
  --theme-grid:repeating-linear-gradient(0deg,rgba(255,255,255,.02) 0 1px,transparent 1px 4px);--theme-grid-opacity:.3;
  --header-bg:linear-gradient(180deg,rgba(38,27,20,.98),rgba(22,15,11,.96));
  --nav-bg:linear-gradient(180deg,rgba(32,23,17,.97),rgba(18,12,9,.98));
  --card-bg:linear-gradient(180deg,rgba(36,26,19,.95),rgba(22,15,11,.93));
  --card-sheen:linear-gradient(120deg,rgba(216,117,63,.08),transparent 42%);
  --input-bg:#1c140f;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(216,117,63,.14),transparent 70%),#18120e;
  --gate-card:linear-gradient(180deg,rgba(42,29,21,.97),rgba(22,15,11,.98));
  --hero-bg:linear-gradient(115deg,rgba(48,34,24,.95),rgba(22,15,11,.92)),radial-gradient(500px 200px at 90% 0%,rgba(216,117,63,.12),transparent);
  --soft-bg:rgba(216,117,63,.075);--accent-grad:linear-gradient(135deg,#d8753f,#b95d2f);--accent-ink:#160d09;
  --accent-shadow:0 8px 24px rgba(216,117,63,.16);--theme-font:"Microsoft YaHei","PingFang SC",sans-serif;
}
body.theme-8 header{border-top:3px solid #d8753f;box-shadow:inset 0 3px 0 rgba(0,0,0,.3)}
body.theme-8 .card{border:2px solid var(--line);box-shadow:inset 0 0 0 1px #2a1d15}
body.theme-8:after{content:"";position:fixed;inset:0;z-index:60;pointer-events:none;opacity:.055;
  background:repeating-linear-gradient(0deg,transparent 0 2px,rgba(255,255,255,.8) 2px 3px)}

/* 09 深色 + Dark */
body.theme-9{
  --bg0:#05070b;--bg1:#0a1018;--bg2:#111826;
  --panel:rgba(13,19,28,.92);--panel2:rgba(20,29,41,.74);
  --line:rgba(120,170,220,.18);--line2:rgba(120,170,220,.36);
  --cyan:#6fb6ff;--blue:#7aa7ff;--gold:#f3c26b;--purple:#b391ff;
  --up:#ff6b84;--down:#43d9a3;--text:#e8eef7;--muted:#8b9bb0;--dim:#5f7085;--r:11px;
  --theme-bg:radial-gradient(900px 520px at 12% -8%,rgba(79,140,255,.16),transparent 60%),radial-gradient(800px 440px at 100% 6%,rgba(179,145,255,.08),transparent 60%),linear-gradient(180deg,#05070b,#0a1018 52%,#06090e);
  --theme-grid:linear-gradient(rgba(130,180,230,.035) 1px,transparent 1px),linear-gradient(90deg,rgba(130,180,230,.035) 1px,transparent 1px);--theme-grid-opacity:.22;
  --header-bg:linear-gradient(180deg,rgba(10,16,24,.98),rgba(5,8,13,.94));
  --nav-bg:linear-gradient(180deg,rgba(9,14,22,.97),rgba(5,8,13,.98));
  --card-bg:linear-gradient(180deg,rgba(13,19,28,.94),rgba(8,12,18,.92));
  --card-sheen:linear-gradient(120deg,rgba(111,182,255,.07),transparent 42%);
  --input-bg:#080d14;--gate-bg:radial-gradient(900px 600px at 50% 0%,rgba(79,140,255,.18),transparent 70%),#05070b;
  --gate-card:linear-gradient(180deg,rgba(14,21,31,.97),rgba(6,10,16,.98));
  --hero-bg:linear-gradient(115deg,rgba(18,28,42,.96),rgba(7,11,17,.92)),radial-gradient(500px 200px at 90% 0%,rgba(111,182,255,.12),transparent);
  --soft-bg:rgba(111,182,255,.065);--accent-grad:linear-gradient(135deg,#4f8cff,#6fb6ff);--accent-ink:#04101f;
  --accent-shadow:0 8px 28px rgba(79,140,255,.22);--theme-font:"Microsoft YaHei","PingFang SC",sans-serif;
  --card-shadow:0 18px 44px rgba(0,0,0,.4);
}
body.theme-9 header{border-bottom:1px solid rgba(111,182,255,.24);box-shadow:0 8px 28px rgba(0,0,0,.28)}
body.theme-9 nav{border-right:1px solid rgba(120,170,220,.16)}
body.theme-9 .card{border-color:rgba(120,170,220,.16);box-shadow:var(--card-shadow)}
body.theme-9 .kpi .glow{opacity:.16;filter:blur(30px)}

/* 主题选择器 */
.theme-pick{margin:4px 0 16px;padding:12px;border:1px solid var(--line);border-radius:12px}
.theme-pick-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:9px;font-size:11px;color:var(--muted)}
.theme-pick-head b{font-size:11px;color:var(--cyan);font-weight:600}
.theme-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:7px}
.theme-tile{position:relative;display:flex;align-items:center;gap:7px;min-width:0;padding:7px;border:1px solid var(--line);
  border-radius:9px;background:var(--soft-bg);color:var(--text);cursor:pointer;text-align:left;font-family:inherit;transition:.16s}
.theme-tile:hover{border-color:var(--line2);transform:translateY(-1px)}
.theme-tile.on{border-color:var(--cyan);box-shadow:0 0 0 1px var(--cyan),0 6px 18px rgba(0,0,0,.16)}
.theme-swatch{width:31px;height:31px;border-radius:7px;flex:none;border:1px solid rgba(255,255,255,.18);position:relative;overflow:hidden}
.theme-swatch:after{content:"";position:absolute;left:4px;right:4px;bottom:4px;height:4px;border-radius:2px;background:rgba(255,255,255,.55)}
.theme-meta{min-width:0}
.theme-meta b{display:block;font-size:10px;line-height:1.2;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.theme-meta small{display:block;font-size:8px;color:var(--muted);margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.theme-check{position:absolute;right:5px;top:4px;font-size:9px;color:var(--cyan);display:none}
.theme-tile.on .theme-check{display:block}
.ts1{background:linear-gradient(135deg,#04100c,#63ffb0)}
.ts2{background:linear-gradient(135deg,#140d21,#d8b46a)}
.ts3{background:linear-gradient(135deg,#e9dfc9,#9e2f24)}
.ts4{background:linear-gradient(135deg,#0d0d22,#00f0ff 55%,#ff2e88)}
.ts5{background:linear-gradient(135deg,#21160f,#d99a4e)}
.ts6{background:linear-gradient(135deg,#0c1b16,#e5b95c)}
.ts7{background:linear-gradient(135deg,#07111f,#70e1ff 55%,#a78bfa)}
.ts8{background:linear-gradient(135deg,#18120e,#d8753f)}
.ts9{background:linear-gradient(135deg,#05070b,#4f8cff 55%,#6fb6ff)}
@media(max-width:980px){.theme-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:560px){.theme-grid{grid-template-columns:1fr}}
{{UIKIT_CSS}}
{{MARKET_CSS}}
</style>
</head>
<body class="theme-9">

<!-- ================= 登录 / 创角 ================= -->
<div id="gate">
  <div class="gate-card">
    <div class="gate-logo"><div class="orb">灵</div><h1>AI股灵</h1></div>
    <div class="gate-sub">INVESTMENT ARENA · v{{VERSION}}</div>
    <div class="tabs">
      <button class="on" onclick="gateTab(0)">登录</button>
      <button onclick="gateTab(1)">创建帐号</button>
    </div>
    <div id="gateLogin">
      <div class="field"><label>账号</label><input class="input" id="lgUser" placeholder="用户名"></div>
      <div class="field"><label>密码</label><input class="input" id="lgPass" type="password" placeholder="密码" onkeydown="if(event.key==='Enter')doLogin()"></div>
      <button class="btn btn-primary full" onclick="doLogin()">进入交易大厅</button>
      <div class="gate-msg" id="lgMsg"></div>
    </div>
    <div id="gateReg" style="display:none">
      <div class="field"><label>用户名</label><input class="input" id="rgUser" placeholder="3位以上"></div>
      <div class="field"><label>密码</label><input class="input" id="rgPass" type="password" placeholder="6位以上"></div>
      <div class="field"><label>确认密码</label><input class="input" id="rgPass2" type="password" placeholder="再次输入密码"></div>
      <div class="field"><label>昵称</label><input class="input" id="rgNick" placeholder="你的战场代号"></div>
      <div class="hint" style="margin:4px 0 14px;line-height:1.8">创建后进入设置：在「角色资料」设置头像与决策模式，在「资金管理」设置初始资金。</div>
      <button class="btn btn-primary full" onclick="doRegister()">创建帐号并入场</button>
      <div class="gate-msg" id="rgMsg"></div>
    </div>
  </div>
</div>

<!-- ================= 主界面 ================= -->
<div id="shell">
  <header>
    <div class="brand"><div class="orb">灵</div><b>AI股灵</b><span class="ver">v{{VERSION}}</span></div>
    <div class="hud-stats">
      <div class="hud-item"><div class="k">总资产</div><div class="v num" id="hudEquity">--</div></div>
      <div class="hud-item"><div class="k">今日盈亏</div><div class="v num" id="hudPnl">--</div></div>
      <div class="hud-item"><div class="k">可用现金</div><div class="v num" id="hudCash">--</div></div>
      <div class="hud-item"><div class="k">持仓</div><div class="v num" id="hudPos">--</div></div>
    </div>
    <div class="task-chip" onclick="openTasksModal()" title="查看今日任务与段位">
      <div class="ti">✦</div>
      <div><b>今日任务 0/5</b><small>加载中…</small></div>
      <div class="tp"><i style="width:0%"></i></div>
    </div>
    <div class="hud-right">
      <div class="countdown">距结算 <b id="cdText">--:--:--</b></div>
      <div class="mode-chip" id="hudMode" onclick="go('ai')">建议模式</div>
      <div class="player" onclick="go('settings')">
        <div class="av" id="hudAvatar">🦊</div>
        <div><div class="nm" id="hudName">玩家</div><div class="lv" id="hudTier">青铜交易员</div></div>
      </div>
    </div>
  </header>

  <nav>
    <div class="nav-item on" data-s="home" onclick="go('home')">
      <svg viewBox="0 0 24 24"><path d="M3 11l9-8 9 8v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z"/></svg><span>大厅</span></div>
    <div class="nav-item" data-s="market" onclick="go('market')">
      <svg viewBox="0 0 24 24"><path d="M3 17l5-6 4 3 5-7 4 3"/><path d="M3 21h18"/></svg><span>行情</span></div>
    <div class="nav-item" data-s="news" onclick="go('news')">
      <svg viewBox="0 0 24 24"><path d="M4 5h13v14H6a2 2 0 0 1-2-2z"/><path d="M17 8h3v9a2 2 0 0 1-2 2H8"/><path d="M7 9h7M7 12h7M7 15h4"/></svg><span>资讯</span></div>
    <div class="nav-item" data-s="trade" onclick="go('trade')">
      <svg viewBox="0 0 24 24"><path d="M7 4v16M7 8l-3-3M7 8l3-3M17 20V4M17 16l3 3M17 16l-3 3"/></svg><span>交易</span></div>
    <div class="nav-item" data-s="portfolio" onclick="go('portfolio')">
      <svg viewBox="0 0 24 24"><rect x="3" y="6" width="18" height="14" rx="2"/><path d="M8 6V4h8v2M3 12h18"/></svg><span>持仓</span></div>
    <div class="nav-item" data-s="ai" onclick="go('ai')">
      <svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="4"/><path d="M9 9h.01M15 9h.01M9 15h6"/></svg><span>AI</span></div>
    <div class="nav-item" data-s="rank" onclick="go('rank')">
      <svg viewBox="0 0 24 24"><path d="M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0z"/><path d="M7 6H4a3 3 0 0 0 3 3M17 6h3a3 3 0 0 1-3 3"/></svg><span>天梯</span></div>
    <div class="nav-item" data-s="logs" onclick="go('logs')">
      <svg viewBox="0 0 24 24"><path d="M6 3h9l4 4v14H6z"/><path d="M14 3v5h5M9 12h7M9 16h7"/></svg><span>日志</span></div>
    <div class="nav-item" data-s="settings" onclick="go('settings')">
      <svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3"/><path d="M19 12a7 7 0 0 0-.1-1l2-1.5-2-3.4-2.3 1a7 7 0 0 0-1.7-1L14.5 3h-4l-.4 2.6a7 7 0 0 0-1.7 1l-2.3-1-2 3.4L6 11a7 7 0 0 0 0 2l-2 1.5 2 3.4 2.3-1a7 7 0 0 0 1.7 1l.4 2.6h4l.4-2.6a7 7 0 0 0 1.7-1l2.3 1 2-3.4-2-1.5c.1-.3.1-.7.1-1z"/></svg><span>设置</span></div>
    <div class="nav-item exit" onclick="logout()">
      <svg viewBox="0 0 24 24"><path d="M15 4h4v16h-4M10 17l5-5-5-5M15 12H3"/></svg><span>退出</span></div>
  </nav>

  <main id="main">
    <!-- ========== 大厅 ========== -->
    <section class="screen on" id="s-home">
      <div class="card hero">
        <div>
          <h2 id="heroTitle">欢迎回来，玩家</h2>
          <p id="heroDesc">这里是你的投资战场。行情与真实 A 股同步，每天 15:05 结算天梯排名。</p>
          <div class="cta">
            <button class="btn btn-primary" onclick="go('trade')">进入交易</button>
            <button class="btn btn-ghost" onclick="askAI()">让 AI 给建议</button>
          </div>
        </div>
        <div class="hero-right">
          <div class="tier"><div class="badge" id="tierIcon">🥉</div>
            <div><b id="tierName">青铜交易员</b><div class="hint" id="tierTip">累计盈利解锁更高段位</div></div></div>
          <div class="xp"><i id="xpBar" style="width:12%"></i></div>
          <div class="xp-label"><span>赛季进度</span><span id="xpTxt">--</span></div>
        </div>
      </div>

      <div class="grid g4 mt14">
        <div class="card kpi cyan"><div class="glow"></div><div class="k">总资产</div><div class="v num" id="kEquity">--</div><div class="s" id="kEquitySub">现金 + 持仓市值</div></div>
        <div class="card kpi gold"><div class="glow"></div><div class="k">今日盈亏</div><div class="v num" id="kPnl">--</div><div class="s" id="kPnlSub">较昨日收盘</div></div>
        <div class="card kpi purple"><div class="glow"></div><div class="k">累计收益率</div><div class="v num" id="kReturn">--</div><div class="s">对累计投入本金</div></div>
        <div class="card kpi up"><div class="glow"></div><div class="k">天梯排名</div><div class="v num" id="kRank">--</div><div class="s" id="kRankSub">每日 15:05 结算</div></div>
      </div>

      <div class="grid g-2-1 mt14">
        <div class="card">
          <h3><span class="dot"></span>资产曲线 <span class="more" onclick="go('portfolio')">持仓详情 →</span></h3>
          <div class="chart-host" id="assetCurve" style="height:200px"></div>
        </div>
        <div class="card">
          <h3><span class="dot"></span>大盘指数</h3>
          <div id="homeIndex" class="quote-row" style="grid-template-columns:1fr"></div>
        </div>
      </div>

      <div class="grid g2 mt14">
        <div class="card">
          <h3><span class="dot"></span>今日主线 · 持仓</h3>
          <div id="homePos"><div class="hint">暂无持仓</div></div>
        </div>
        <div class="card">
          <h3><span class="dot"></span>AI 今日观点 <span class="more" onclick="go('ai')">决策中心 →</span></h3>
          <div id="homeAI" class="hint">点击「让 AI 给建议」生成今日决策。</div>
        </div>
      </div>
    </section>

    <!-- ========== 行情面板 ========== -->
    {{MARKET_HTML}}

    <!-- ========== 资讯 ========== -->
    <section class="screen" id="s-news">
      <div class="card">
        <h3><span class="dot"></span>财经资讯 <span class="more" id="newsMeta">加载中…</span>
          <button class="btn btn-ghost mini" style="margin-left:8px" onclick="loadNews(true)">刷新</button>
        </h3>
        <div class="src-ai-strip" id="newsSourceChips" style="margin-bottom:12px"></div>
        <div class="news-list" id="newsList"><div class="news-empty">正在拉取最新财经资讯…</div></div>
        <div class="hint" style="margin-top:12px">资讯由平台已发布的财经来源提供，来源偏好可在「设置 → 数据与来源」调整；标题点击打开原文。</div>
      </div>
    </section>

    <!-- ========== 交易 ========== -->
    <section class="screen" id="s-trade">
      <div class="trade-head">
        <div>
          <div class="trade-kicker">交易大厅 / 沪深市场 / 实时行情</div>
          <div class="trade-name"><h2 id="tradeName">--</h2><span id="tradeCode">--</span></div>
        </div>
        <div class="trade-quote">
          <strong id="tradePrice">--</strong>
          <span class="trade-chg flat" id="tradeChg">--</span>
          <small id="tradeSub">--</small>
        </div>
        <div class="trade-stats">
          <div><span>今开</span><b id="tradeOpen">--</b></div>
          <div><span>最高</span><b id="tradeHigh">--</b></div>
          <div><span>最低</span><b id="tradeLow">--</b></div>
          <div><span>成交额</span><b id="tradeAmount">--</b></div>
        </div>
        <div class="trade-actions">
          <button onclick="refreshAll()">刷新行情</button>
          <button onclick="go('ai')">AI 决策</button>
        </div>
      </div>
      <div class="watchstrip" id="watchlist"></div>
      <div class="trade-body">
        <div class="trade-main">
          <div class="card chart-card">
            <div class="chart-card-head">
              <span class="dot"></span>
              <span class="chart-card-title" id="klineTitle">K线分析</span>
              <span class="chart-card-meta" id="klineMeta"></span>
              <div class="tf-tabs">
                <button class="on" data-period="minute" onclick="setKlinePeriod('minute')">分时</button>
                <button data-period="day" onclick="setKlinePeriod('day')">日K</button>
                <button data-period="week" onclick="setKlinePeriod('week')">周K</button>
                <button data-period="month" onclick="setKlinePeriod('month')">月K</button>
              </div>
            </div>
            <div class="chart-legend" id="chartLegend"></div>
            <div class="chart-host" id="klineHost"></div>
            <div class="hint" id="klineHint"></div>
          </div>
          <div class="card trade-dock">
            <div class="dock-tabs">
              <button class="on" data-dock="positions" onclick="setTradeDock('positions')">持仓 <span id="dockPosCount">0</span></button>
              <button data-dock="trades" onclick="setTradeDock('trades')">成交</button>
              <button data-dock="news" onclick="setTradeDock('news')">资讯</button>
              <button data-dock="achievements" onclick="setTradeDock('achievements')">成就</button>
            </div>
            <div class="dock-pane on" id="dock-positions"><div class="pos-grid" id="tradePositions"></div></div>
            <div class="dock-pane" id="dock-trades">
              <table><thead><tr><th>时间</th><th>标的</th><th>方向</th><th>数量</th><th>价格</th><th>金额</th><th>原因</th></tr></thead>
              <tbody id="tradeHistory"></tbody></table>
            </div>
            <div class="dock-pane" id="dock-news"><div class="news-grid" id="tradeNews"></div></div>
            <div class="dock-pane" id="dock-achievements"><div class="ach-grid" id="tradeAchievements"></div></div>
          </div>
        </div>
        <aside class="card order-panel inspector">
          <div class="inspector-tabs">
            <button class="on" data-pane="order" onclick="setInspector('order')">下单</button>
            <button data-pane="book" onclick="setInspector('book')">盘口</button>
            <button data-pane="ai" onclick="setInspector('ai')">AI</button>
          </div>
          <div class="inspector-pane on" id="pane-order">
            <div class="market-gate" id="marketGate"><b>交易时段</b><span>交易日 9:30–11:30 / 13:00–15:00 可下单</span></div>
            <div class="order-panel-title">模拟交易 · T+1</div>
            <div class="field"><label>标的</label><input class="input" id="ordCode" readonly></div>
            <div class="row">
              <div class="field" style="margin:0"><label>现价</label><input class="input num" id="ordPrice" readonly></div>
              <div class="field" style="margin:0"><label>涨跌幅</label><input class="input num" id="ordChg" readonly></div>
            </div>
            <div class="field" style="margin-top:10px"><label>数量（股，100 的整数倍）</label>
              <div class="shares-input">
                <button onclick="stepShares(-100)">−</button>
                <input class="input num" id="ordShares" value="100" onchange="syncAmount()">
                <button onclick="stepShares(100)">＋</button>
              </div>
            </div>
            <div class="quick">
              <button onclick="pctShares(25)">25%</button><button onclick="pctShares(50)">50%</button>
              <button onclick="pctShares(75)">75%</button><button onclick="pctShares(100)">100%</button>
            </div>
            <div class="hint" id="ordAmount" style="margin-bottom:10px">预计金额 ——</div>
            <div class="row">
              <button class="btn buy-btn" id="tradeBuy" onclick="submitTrade('buy')">买入</button>
              <button class="btn sell-btn" id="tradeSell" onclick="submitTrade('sell')">卖出</button>
            </div>
            <div class="order-info">
              <div>可用现金 <b class="num" id="ordCash">--</b></div>
              <div>持有 <b class="num" id="ordHold">--</b></div>
              <div id="ordEligHint" class="hint" style="display:none;color:#ffb4c2"></div>
              <div>费用：佣金万2.5（最低5元）+ 印花税万5（卖出）+ 过户费0.001%</div>
              <div>规则：T+1，涨跌停不可成交</div>
            </div>
          </div>
          <div class="inspector-pane" id="pane-book">
            <div class="order-panel-title">Level-1 快照</div>
            <div class="book-grid">
              <div class="book-item"><span>今开</span><b id="bookOpen">--</b></div>
              <div class="book-item"><span>昨收</span><b id="bookPrev">--</b></div>
              <div class="book-item"><span>最高</span><b id="bookHigh">--</b></div>
              <div class="book-item"><span>最低</span><b id="bookLow">--</b></div>
              <div class="book-item"><span>成交量</span><b id="bookVol">--</b></div>
              <div class="book-item"><span>成交额</span><b id="bookAmount">--</b></div>
            </div>
            <div class="book-note">五档盘口未接入 Level-2 行情；当前仅展示 Level-1 快照。接入持牌行情后，可在此扩展买卖五档、逐笔成交与委托队列。</div>
          </div>
          <div class="inspector-pane" id="pane-ai">
            <div class="trade-ai-summary" id="tradeAiSummary">尚未生成 AI 建议。点击下方按钮生成，或进入决策中心查看完整分析。</div>
            <div class="trade-ai-actions">
              <button class="primary" onclick="askAI()">生成建议</button>
              <button onclick="go('ai')">决策中心</button>
            </div>
            <div class="trade-ai-list" id="tradeAiDecisions"></div>
          </div>
        </aside>
      </div>
    </section>

    <!-- ========== 持仓 ========== -->
    <section class="screen" id="s-portfolio">
      <div class="grid g4">
        <div class="card kpi cyan"><div class="k">持仓市值</div><div class="v num" id="pfValue">--</div></div>
        <div class="card kpi gold"><div class="k">持仓成本</div><div class="v num" id="pfCost">--</div></div>
        <div class="card kpi up"><div class="k">浮动盈亏</div><div class="v num" id="pfProfit">--</div></div>
        <div class="card kpi purple"><div class="k">仓位</div><div class="v num" id="pfPos">--</div></div>
      </div>
      <div class="card mt14">
        <h3><span class="dot"></span>持仓明细 <span class="more">红涨绿跌</span></h3>
        <table><thead><tr><th>标的</th><th>持股</th><th>成本</th><th>现价</th><th>市值</th><th>盈亏</th><th>盈亏率</th><th></th></tr></thead>
        <tbody id="posTable"></tbody></table>
      </div>
      <div class="grid g2 mt14">
        <div class="card"><h3><span class="dot"></span>资产构成</h3><div id="allocDonut" style="height:220px"></div></div>
        <div class="card"><h3><span class="dot"></span>历史成交</h3>
          <div style="max-height:220px;overflow-y:auto"><table><thead><tr><th>时间</th><th>标的</th><th>方向</th><th>数量</th><th>价格</th></tr></thead><tbody id="pfTrades"></tbody></table></div>
        </div>
      </div>
    </section>

    <!-- ========== AI ========== -->
    <section class="screen" id="s-ai">
      <div class="card mode-tabs-card">
        <div class="ai-mode-head"><span class="dot"></span>决策模式</div>
        <div class="ai-mode-tabs" id="aiModeTabs">
          <button type="button" class="ai-mode-tab" data-m="manual" onclick="setMode('manual')">
            <span class="ic">🎮</span><span class="tx"><b>手动交易</b><small>自己决定买卖，AI 不干预</small></span>
          </button>
          <button type="button" class="ai-mode-tab" data-m="advise" onclick="setMode('advise')">
            <span class="ic">🧠</span><span class="tx"><b>AI 建议</b><small>AI 给建议，你逐条采纳</small></span>
          </button>
          <button type="button" class="ai-mode-tab" data-m="auto" onclick="setMode('auto')">
            <span class="ic">🤖</span><span class="tx"><b>AI 自主</b><small>AI 全权决策并自动下单</small></span>
          </button>
        </div>
      </div>
      <div class="src-ai-strip" id="aiSourceStrip"><span>数据来源加载中…</span></div>
      <div id="aiTabContent"></div>
    </section>

    <!-- ========== 日志 ========== -->
    <section class="screen" id="s-logs">
      <div class="grid g4" id="logStats"></div>
      <div class="card mt14">
        <h3><span class="dot"></span>失败日志 <span class="more" onclick="loadLogs()">刷新</span></h3>
        <div class="hint" style="margin-bottom:10px">AI 调用失败按错误类型归档；超长报文可展开查看原文。</div>
        <div class="log-cats" id="logCats"></div>
        <div id="logScopeWrap" style="display:none;margin:8px 0 4px">
          <button class="log-scope" id="logScope" onclick="toggleLogScope()">范围：仅我的</button>
        </div>
        <div id="logList" class="log-list"></div>
      </div>
    </section>

    <!-- ========== 天梯 ========== -->
    <section class="screen" id="s-rank">
      <div class="card">
        <h3><span class="dot"></span>投资达人榜 <span class="more" id="rankDate"></span></h3>
        <div class="myrank">
          <div class="rk" id="myRankNo">--</div>
          <div class="meta" id="myRankMeta">今日尚未结算，15:05 后生成排名</div>
          <div style="margin-left:auto;text-align:right">
            <div class="hint">近 30 日排名</div><div class="bars" id="rankBars"></div></div>
        </div>
        <div class="podium mt14" id="podium"></div>
        <table><thead><tr><th>名次</th><th>玩家</th><th>总资产</th><th>今日收益</th><th>成交</th></tr></thead>
        <tbody id="rankTable"></tbody></table>
        <div class="hint" style="margin-top:12px">规则：按当日收益率排名（Modified Dietz 剔除出入金）；收益率相同则成交次数少者优先；异常收益会被标记。</div>
      </div>
    </section>

    <!-- ========== 设置 ========== -->
    <section class="screen" id="s-settings">
      <div class="set-tabs" id="settingsTabs">
        <button class="on" data-tab="profile" onclick="setSettingTab('profile')">角色资料</button>
        <button data-tab="fund" onclick="setSettingTab('fund')">资金管理</button>
        <button data-tab="llm" onclick="setSettingTab('llm')">AI 模型</button>
        <button data-tab="sources" onclick="setSettingTab('sources')">数据与来源</button>
        <button data-tab="eligibility" onclick="setSettingTab('eligibility')">交易资格</button>
        <button data-tab="system" onclick="setSettingTab('system')">系统设置</button>
      </div>

      <div class="set-pane on" id="set-profile">
        <div class="card">
          <h3><span class="dot"></span>角色资料</h3>
          <div class="field"><label>昵称</label><input class="input" id="stNick"></div>
          <div class="field"><label>头像</label><div class="avatar-pick" id="stAvatars">
            <div class="avatar-opt" id="stAvatarAdmin" data-a="a0" style="display:none">👑</div>
            <div class="avatar-opt" data-a="a1">🦊</div><div class="avatar-opt" data-a="a2">🐼</div>
            <div class="avatar-opt" data-a="a3">🦅</div><div class="avatar-opt" data-a="a4">🐺</div>
            <div class="avatar-opt" data-a="a5">🐯</div><div class="avatar-opt" data-a="a6">🦁</div>
          </div></div>
          <div class="field"><label>风险偏好</label>
            <div class="seg" id="riskSeg">
              <button data-r="conservative" onclick="pickRisk('conservative')">稳健</button>
              <button data-r="balanced" class="on" onclick="pickRisk('balanced')">均衡</button>
              <button data-r="aggressive" onclick="pickRisk('aggressive')">激进</button>
            </div></div>
          <div class="field"><label>决策模式</label>
            <div class="seg" id="profileModeSeg">
              <button data-m="manual" onclick="setMode('manual')">手动交易</button>
              <button data-m="advise" onclick="setMode('advise')">AI建议</button>
              <button data-m="auto" onclick="setMode('auto')">AI自主</button>
            </div>
            <div class="hint" style="margin-top:6px">AI 自主切换需确认；自动交易还受授权与运行状态约束。</div>
          </div>
          <div class="row" style="display:flex;gap:8px">
            <button class="btn btn-ghost" onclick="saveProfile()">保存资料</button>
            <button class="btn btn-ghost" onclick="changePwd()">修改密码</button>
          </div>
        </div>
      </div>

      <div class="set-pane" id="set-fund">
        <div class="card">
          <h3><span class="dot"></span>资金管理</h3>
          <div class="hint" id="fundIntro" style="margin-bottom:10px;line-height:1.8">注册后在此设置初始资金；后续可继续追加。初始资金计入累计投入，不参与收益排名。</div>
          <div class="field"><label id="fundLabel">初始资金 / 追加注资（单次 ≥ 1 万，累计上限 100 万）</label>
            <input class="input num" id="fundAmt" value="100000"></div>
          <div style="display:flex;gap:8px">
            <button class="btn btn-primary" id="fundBtn" onclick="doFund()">确认注资</button>
            <button class="btn btn-ghost" onclick="doWithdraw()">提现</button>
          </div>
          <div class="hint" style="margin-top:14px;line-height:2">
            累计投入 <b id="stInvested">--</b><br>
            可用现金 <b id="stCash">--</b><br>
            注资不影响排名计算（已剔除出入金）
          </div>
        </div>
      </div>

      <div class="set-pane" id="set-llm">
        <div class="card">
          <h3><span class="dot"></span>AI 模型 <span class="more" id="llmStatus">未配置</span></h3>
        <div class="hint" style="margin-bottom:12px">接入你自己的大模型，AI 决策时使用此配置；Key 加密保存于本机服务端数据库，不会回传给模型供应商之外的第三方。</div>
        <div class="form-grid">
          <div class="field"><label>服务商</label>
            <select class="input" id="llmProvider"><option value="openai-compat">OpenAI 兼容</option><option value="anthropic">Anthropic</option></select></div>
          <div class="field"><label>模型</label><input class="input" id="llmModel" placeholder="gpt-4o / deepseek-chat"></div>
          <div class="field"><label>Base URL</label><input class="input" id="llmBase" placeholder="https://api.openai.com/v1"></div>
          <div class="field"><label>每日预算（USD）</label><input class="input num" id="llmBudget" value="1"></div>
        </div>
        <div class="field"><label>API Key</label><input class="input" id="llmKey" type="password" autocomplete="off" placeholder="sk-..."></div>
        <label class="hint" style="display:flex;gap:8px;align-items:center;margin-bottom:10px">
          <input class="ui-check" type="checkbox" id="llmWeb" checked> 允许联网检索资讯</label>
        <button class="btn btn-primary" onclick="saveLLM()">保存并生效</button>
        </div>
      </div>

      <div class="set-pane" id="set-sources">
        <div class="card">
          <h3><span class="dot"></span>数据与来源 <span class="more" id="srcUserUpdated">平台统一口径</span></h3>
          <div class="hint" style="margin-bottom:12px;line-height:1.8">行情、日 K、交易日历与公司行为由平台统一，用户只能查看；财经资讯与财经检索可在管理端已发布范围内选择。数据来源仅限股市、金融、财经及影响这些数据变化的信息，你的选择不会影响成交、结算和排名。</div>
          <div class="src-user-grid" id="srcUserCards"><div class="hint">加载中…</div></div>
          <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:12px">
            <button class="btn btn-primary" onclick="saveSourcePrefs()">保存来源选择</button>
            <button class="btn btn-ghost" onclick="resetSourcePrefs()">恢复平台默认</button>
            <button class="btn btn-ghost" onclick="loadUserSources()">刷新</button>
          </div>
        </div>
      </div>

      <div class="set-pane" id="set-eligibility">
        <div class="card">
          <h3><span class="dot"></span>交易资格 <span class="more" onclick="loadEligibility()">刷新</span></h3>
          <div class="hint" style="line-height:1.8;margin-bottom:10px">按当前账号的交易经验与 20 日日均资产计算。未具备资格的板块不会出现在行情、榜单、搜索、AI 候选池与交易入口；已持仓但资格失效的标的仅可卖出。</div>
          <div class="grid g3" id="eligSummary"></div>
        </div>
        <div class="grid g2" id="eligCards" style="margin-top:14px"></div>
        <div class="card mt14">
          <h3><span class="dot"></span>资格流水</h3>
          <div class="hint" style="margin-bottom:8px">仅展示最近 20 条申请、授予、撤销与风险确认记录。</div>
          <table><thead><tr><th>时间</th><th>能力</th><th>动作</th><th>变更</th><th>原因</th></tr></thead>
          <tbody id="eligEvents"><tr><td colspan="5" class="hint">加载中…</td></tr></tbody></table>
        </div>
      </div>

      <div class="set-pane" id="set-system">
        <div class="card">
          <h3><span class="dot"></span>系统设置</h3>
        <div class="theme-pick">
          <div class="theme-pick-head"><span>界面主题</span><b id="themeNow">深色 + Dark</b></div>
          <div class="theme-grid" id="themeGrid">
            <button class="theme-tile" data-theme="1" onclick="setTheme(1)"><span class="theme-swatch ts1"></span><span class="theme-meta"><b>01 科幻战术指挥舱</b><small>战术 HUD · 荧光绿</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="2" onclick="setTheme(2)"><span class="theme-swatch ts2"></span><span class="theme-meta"><b>02 暗黑奇幻公会</b><small>暗紫 · 鎏金</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="3" onclick="setTheme(3)"><span class="theme-swatch ts3"></span><span class="theme-meta"><b>03 国风武侠镖局</b><small>宣纸 · 朱砂</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="4" onclick="setTheme(4)"><span class="theme-swatch ts4"></span><span class="theme-meta"><b>04 像素复古 8-bit</b><small>街机 · 霓虹</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="5" onclick="setTheme(5)"><span class="theme-swatch ts5"></span><span class="theme-meta"><b>05 蒸汽朋克交易所</b><small>黄铜 · 齿轮</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="6" onclick="setTheme(6)"><span class="theme-swatch ts6"></span><span class="theme-meta"><b>06 卡牌桌游大厅</b><small>绿呢 · 牌桌</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="7" onclick="setTheme(7)"><span class="theme-swatch ts7"></span><span class="theme-meta"><b>07 极简玻璃拟态</b><small>玻璃 · 流光</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="8" onclick="setTheme(8)"><span class="theme-swatch ts8"></span><span class="theme-meta"><b>08 末日废土电台</b><small>锈色 · 电台</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile on" data-theme="9" onclick="setTheme(9)"><span class="theme-swatch ts9"></span><span class="theme-meta"><b>09 深色 + Dark</b><small>曜石 · 冷蓝</small></span><span class="theme-check">✓</span></button>
          </div>
        </div>
        <div class="form-grid">
          <div class="field"><label>界面动效</label>
            <div class="seg" id="motionSeg"><button data-v="1" class="on" onclick="setMotion(1)">开启</button><button data-v="0" onclick="setMotion(0)">关闭</button></div></div>
        </div>
        </div>
      </div>
    </section>
  </main>
</div>

<div id="tip"></div>
<div id="toast"></div>
<div id="aglModal" class="modal-mask" onclick="if(event.target===this)closeModal()">
  <div class="modal-card" id="aglModalCard"></div>
</div>

<script>
/* ==================== 基础 ==================== */
var S = {
  me: null, data: null, quotes: {}, kline: null, code: '', mode: 'advise',
  watchlist: [], watchlistLoaded: false,
  chartPeriod: 'minute', klineSeq: 0, sourceCatalog: null, sourceUsage: null,
  avatarPick: 'a1', risk: 'balanced', autoOn: 0, indexes: {}, tradingOpen: null,
  logCat: '', logAll: false, logData: null, setTab: 'profile',
  tradeDock: 'positions', inspector: 'order', lastDecisions: [], lastSummary: '', preopen: null,
  preopenShownPlan: null, lastDecisionsSource: '', screen: 'home', scrollPos: {},
  aiTab: 'auto', advices: [], traces: [],
  mandate: null, autopilot: null, adviceStats: null, autoTickTimer: null, pendingOrder: null,
  elig: null, tradeSellOnly: false,
  aiData: {
    manual: {summary:'', decisions:[], meta:''},
    advise: {summary:'', decisions:[], meta:''},
    auto: {summary:'', decisions:[], meta:''}
  }
};
try{ S.setTab = sessionStorage.getItem('agl_setting_tab') || S.setTab; }catch(e){}

function $(id){ return document.getElementById(id); }
function fmt(n, d){
  if(n === null || n === undefined || isNaN(n)) return '--';
  d = (d === undefined) ? 2 : d;
  return Number(n).toLocaleString('zh-CN', {minimumFractionDigits:d, maximumFractionDigits:d});
}
function fmtShort(n){
  if(n === null || n === undefined) return '--';
  var a = Math.abs(n);
  if(a >= 1e8) return (n/1e8).toFixed(2) + '亿';
  if(a >= 1e4) return (n/1e4).toFixed(2) + '万';
  return fmt(n, 0);
}
function pct(n){ if(n===null||n===undefined) return '--'; return (n>=0?'+':'') + Number(n).toFixed(2) + '%'; }
function cls(n){ if(Math.abs(n) < 0.0000001) return 'flat'; return n >= 0 ? 'up' : 'down'; }
function toast(msg, isErr){
  var d = document.createElement('div');
  d.className = 'toast' + (isErr ? ' err' : '');
  d.innerText = msg;
  $('toast').appendChild(d);
  setTimeout(function(){ d.remove(); }, 3200);
}
function tipShow(html, x, y){
  var t = $('tip');
  t.innerHTML = html; t.style.display = 'block';
  var w = t.offsetWidth, h = t.offsetHeight;
  var left = x + 16, top = y + 14;
  if(left + w > window.innerWidth - 12) left = x - w - 16;
  if(top + h > window.innerHeight - 12) top = y - h - 14;
  t.style.left = left + 'px'; t.style.top = top + 'px';
}
function tipHide(){ $('tip').style.display = 'none'; }
function openModal(html, cls){
  var m = $('aglModal'); if(!m) return;
  var pending = S.confirmResolve;
  if(pending){ S.confirmResolve = null; pending(false); }
  var card = $('aglModalCard');
  card.className = 'modal-card' + (cls ? ' ' + cls : '');
  card.innerHTML = html;
  m.classList.add('on');
}
function closeModal(){
  var m=$('aglModal'); if(m) m.classList.remove('on');
  var pending=S.confirmResolve; S.confirmResolve=null;
  if(pending) pending(false);
}
function confirmChoice(ok){
  var pending=S.confirmResolve; S.confirmResolve=null;
  var m=$('aglModal'); if(m) m.classList.remove('on');
  if(pending) pending(!!ok);
}
function uiConfirm(opt){
  opt = opt || {};
  return new Promise(function(resolve){
    var title = opt.title || '请确认';
    var body = opt.body || '';
    var detail = opt.detail || '';
    var okText = opt.confirmText || '确定';
    var cancelText = opt.cancelText || '取消';
    var icon = opt.icon || '!';
    var cls = opt.danger ? 'danger' : '';
    openModal(
      '<div class="confirm-head">' +
        '<div class="confirm-ic ' + cls + '">' + icon + '</div>' +
        '<div class="confirm-copy">' +
          '<div class="confirm-kicker">' + (opt.kicker || '操作确认') + '</div>' +
          '<h4>' + title + '</h4>' +
          '<div class="confirm-text">' + body + '</div>' +
          (detail ? '<div class="confirm-detail">' + detail + '</div>' : '') +
        '</div>' +
      '</div>' +
      '<div class="modal-actions"><button onclick="confirmChoice(false)">' + cancelText + '</button>' +
      '<button class="' + (opt.danger ? 'danger' : 'primary') + '" onclick="confirmChoice(true)">' + okText + '</button></div>',
      'confirm-card'
    );
    S.confirmResolve = resolve;
  });
}
document.addEventListener('keydown', function(e){
  if(e.key === 'Escape'){
    var m=$('aglModal');
    if(m && m.classList.contains('on')) closeModal();
  }
});
function modalError(e){ closeModal(); toast(e && e.message ? e.message : '操作失败', true); }

async function api(path, opts){
  opts = opts || {};
  var headers = {'Content-Type':'application/json'};
  var res = await fetch(path, {method: opts.method || 'GET', headers: headers, credentials:'same-origin', body: opts.body ? JSON.stringify(opts.body) : null});
  if(res.status === 401){ logout(true); throw new Error('登录已过期'); }
  var js = await res.json().catch(function(){ return {}; });
  if(js && js.error){
    var err = new Error(js.error); err.code = js.code; err.data = js; throw err;
  }
  return js;
}

/* ==================== 登录 / 创角 ==================== */
function gateTab(i){
  var bs = document.querySelectorAll('.tabs button');
  for(var k=0;k<bs.length;k++) bs[k].className = (k===i?'on':'');
  $('gateLogin').style.display = i===0?'block':'none';
  $('gateReg').style.display = i===1?'block':'none';
}
async function doLogin(){
  try{
    var r = await fetch('/api/login', {method:'POST', credentials:'same-origin', headers:{'Content-Type':'application/json'},
      body: JSON.stringify({username: $('lgUser').value.trim(), password: $('lgPass').value})}).then(function(x){return x.json();});
    if(r.error){ $('lgMsg').innerText = r.error; return; }
    enter();
  }catch(e){ $('lgMsg').innerText = '登录失败：' + e.message; }
}

async function doRegister(){
  try{
    var pass = $('rgPass').value, pass2 = $('rgPass2').value;
    var user = $('rgUser').value.trim();
    if(user.length < 3){ $('rgMsg').innerText = '用户名至少3位'; return; }
    if(pass.length < 6){ $('rgMsg').innerText = '密码至少6位'; return; }
    if(pass2 !== pass){ $('rgMsg').innerText = '两次输入的密码不一致'; return; }
    var r = await fetch('/api/register', {method:'POST', credentials:'same-origin', headers:{'Content-Type':'application/json'},
      body: JSON.stringify({
        username: user, password: pass,
        nickname: $('rgNick').value.trim() || user
      })}).then(function(x){return x.json();});
    if(r.error){ $('rgMsg').innerText = r.error; return; }
    await enter();
    go('settings');
    setSettingTab('profile');
    toast('帐号已创建：请设置头像、决策模式和初始资金');
  }catch(e){ $('rgMsg').innerText = '创建失败：' + e.message; }
}

async function logout(silent){
  try{ await fetch('/api/logout', {method:'POST', credentials:'same-origin'}); }catch(e){}
  $('shell').className = ''; $('gate').style.display = 'flex';
  if(!silent) toast('已退出');
}

async function enter(){
  $('gate').style.display = 'none';
  $('shell').className = 'on';
  await loadMe();
  await loadEligibility();
  await loadData();
  await refreshAll();
  restoreNavState();
  startClock();
  setInterval(function(){ loadData(true); }, 20000);
}

/* ==================== 数据加载 ==================== */
async function loadMe(){
  S.me = await api('/api/me');
  S.mode = S.me.mode || 'advise';
  S.mandate = S.me.mandate || null;
  S.autopilot = S.me.autopilot || null;
  var u = S.me.user;
  $('hudName').innerText = u.nickname || u.username;
  $('hudAvatar').innerText = avatarEmoji(u.avatar);
  $('stNick').value = u.nickname || '';
  S.risk = u.risk_level || 'balanced';
  if($('stAvatarAdmin')) $('stAvatarAdmin').style.display = u.role === 'admin' ? 'grid' : 'none';
  pickRisk(S.risk, true);
  pickAvatar(u.avatar);
  setModeUI(S.mode);
  var llm = S.me.llm || {};
  $('llmProvider').value = llm.provider || 'openai-compat';
  $('llmBase').value = llm.base_url || '';
  $('llmModel').value = llm.model_deep || '';
  $('llmBudget').value = llm.daily_budget || 1;
  $('llmWeb').checked = llm.web_search !== false;
  $('llmKey').placeholder = llm.has_key ? '*'.repeat(64) : 'sk-...';
  $('llmStatus').innerText = llm.has_key ? '已配置 API Key' + (llm.enabled?'（已启用）':'（未启用）') : '未配置 API Key';
  $('stInvested').innerText = '¥' + fmt(S.me.account.invested_capital, 0);
  $('stCash').innerText = '¥' + fmt(S.me.account.cash, 0);
}

function avatarEmoji(a){
  var m = {a0:'👑',a1:'🦊',a2:'🐼',a3:'🦅',a4:'🐺',a5:'🐯',a6:'🦁'};
  return m[a] || '🦊';
}

async function loadData(quiet){
  try{
    var d = await api('/api/data');
    S.data = d; S.quotes = d.quotes || {};
    S.tradingOpen = d.trading_open !== false;
    S.preopen = d.preopen || null;
    var acct = d.account || {positions:[]};
    var eq = d.total_assets || 0;
    $('hudEquity').innerHTML = '¥' + fmt(eq, 0);
    updateHudPnl();
    $('hudCash').innerText = '¥' + fmt(acct.cash || 0, 0);
    $('hudPos').innerHTML = (acct.positions || []).length + '<small class="muted">/10</small>';
    $('hudMode').innerText = modeName(S.mode);
    renderHome(); renderTradePanel(); renderPortfolio();
    applyPreopenStatus(S.preopen);
  }catch(e){ if(!quiet) toast(e.message, true); }
}

function updateHudPnl(){
  var el = $('hudPnl'); if(!el) return;
  var dp = 0;
  if(S.ledger && S.ledger.length > 1){
    dp = S.ledger[S.ledger.length-1].total_assets - S.ledger[S.ledger.length-2].total_assets;
  }
  el.innerHTML = '<span class="' + cls(dp) + '">' + (dp>=0?'+':'') + fmt(dp, 0) + '</span>';
}

function clockHM(iso){
  if(!iso) return '--';
  try{ return new Date(iso).toLocaleTimeString('zh-CN', {hour:'2-digit', minute:'2-digit'}); }catch(e){ return '--'; }
}

// 盘前分析结果落到 AI 自主 tab 与全局摘要，开盘前可直接看到 AI 的上一版计划。
function applyPreopenStatus(p){
  if(!p || !p.decisions || !p.decisions.length) return;
  // 同一份盘前计划不重复覆盖；但新一轮计划到达时必须刷新摘要与计划卡。
  var shown = p.plan_id ? String(p.plan_id) : (p.last_at || '');
  if(shown && S.preopenShownPlan === shown) return;
  if(shown) S.preopenShownPlan = shown;
  var round = p.round || p.rounds_today || 1;
  var meta = '盘前分析第 ' + round + ' 轮' + (p.last_at ? ' · ' + clockHM(p.last_at) : '') + ' · 开盘后结合最新行情执行';
  if(p.latest_failed) meta += ' · 最新一轮无有效决策，显示上一版计划';
  S.aiData.auto.summary = p.summary || '';
  S.aiData.auto.decisions = p.decisions || [];
  S.aiData.auto.meta = meta;
  if(S.mode === 'auto'){
    S.lastSummary = S.aiData.auto.summary;
    S.lastDecisions = S.aiData.auto.decisions;
    S.lastDecisionsSource = 'preopen';
    renderTradeAI();
  }
  if(S.aiTab === 'auto' && S.screen === 'ai') renderAITab(false);
}

async function loadWatchlist(){
  try{
    var arr = await api('/api/watchlist');
    S.watchlist = arr || [];
    S.watchlistLoaded = true;
    (S.watchlist || []).forEach(function(q){ if(q && q.code) S.quotes[q.code] = q; });
  }catch(e){ S.watchlist = S.watchlist || []; }
}

async function refreshAll(){
  try{ S.ledger = await api('/api/ledger'); }catch(e){ S.ledger = []; }
  updateHudPnl();
  try{ await loadWatchlist(); }catch(e){}
  try{ S.indexes = await api('/api/indexes'); }catch(e){}
  try{ renderAssetCurve(); }catch(e){}
  try{ await loadRank(); }catch(e){}
  try{ await loadTasks(); }catch(e){}
  try{ await loadNews(); }catch(e){}
  try{ await loadAdvice(); }catch(e){}
  try{ await loadAutopilot(); }catch(e){}
  try{ await loadTraces(); }catch(e){}
  try{ await loadKline(S.code || (S.data && S.data.quotes ? Object.keys(S.data.quotes)[0] : 'sh600036')); }catch(e){}
  try{ renderWatchlist(); }catch(e){}
  try{ S.trades = await api('/api/trades'); }catch(e){ S.trades = S.trades || []; }
  try{ $('kRank').innerText = S.myRank ? ('#' + S.myRank.rank) : '--'; }catch(e){}
  renderHome();
  updateTier();
  try{ renderTradePanel(); }catch(e){}
  try{ renderAITab(false); }catch(e){}
}

/* ==================== 导航 / 刷新状态 ==================== */
var NAV_KEY = 'agl_nav_v1', SCROLL_KEY = 'agl_scroll_v1';
var scrollRestoreSeq = 0;

function readNavScreen(){
  try{
    var s = sessionStorage.getItem(NAV_KEY) || 'home';
    return $('s-' + s) ? s : 'home';
  }catch(e){ return 'home'; }
}
function readScrollMap(){
  try{
    var o = JSON.parse(sessionStorage.getItem(SCROLL_KEY) || '{}');
    return (o && typeof o === 'object') ? o : {};
  }catch(e){ return {}; }
}
function saveScroll(s){
  var m = $('main');
  if(!m) return;
  s = s || S.screen || 'home';
  S.scrollPos[s] = m.scrollTop;
  try{ sessionStorage.setItem(SCROLL_KEY, JSON.stringify(S.scrollPos)); }catch(e){}
}
function restoreScroll(s){
  var pos = Math.max(0, Number(S.scrollPos[s]) || 0);
  var seq = ++scrollRestoreSeq;
  var tries = 0;
  function apply(){
    if(seq !== scrollRestoreSeq || S.screen !== s) return;
    var m = $('main');
    if(!m) return;
    m.scrollTop = pos;
    tries++;
    // 页面内容异步渲染时，滚动高度可能暂时不够，短时间内重试直到到位。
    if(tries < 40 && Math.abs(m.scrollTop - pos) > 2){
      setTimeout(apply, 100);
    }
  }
  requestAnimationFrame(apply);
}
function runScreenLoaders(s){
  if(s === 'rank'){ loadRank(); markRankViewed(); }
  if(s === 'trade'){ setTimeout(redrawKline, 30); setTimeout(redrawKline, 260); }
  if(s === 'logs') loadLogs();
  if(s === 'ai'){ loadAdvice(); loadTraces(); loadAISourceStrip(); }
  if(s === 'portfolio') renderPortfolio();
  if(s === 'settings'){ loadMe(); setSettingTab(S.setTab || 'profile'); }
  if(s === 'market'){ marketEnter(); }
  if(s === 'news') loadNews();
}
function activateScreen(s, load){
  if(!$('s-' + s)) s = 'home';
  document.querySelectorAll('.screen').forEach(function(x){ x.className = 'screen'; });
  var sec = $('s-' + s); if(sec) sec.className = 'screen on';
  document.querySelectorAll('.nav-item').forEach(function(x){ x.className = 'nav-item' + (x.dataset.s === s ? ' on' : ''); });
  S.screen = s;
  try{ sessionStorage.setItem(NAV_KEY, s); }catch(e){}
  if(load) runScreenLoaders(s);
}
function go(s){
  saveScroll(S.screen);
  tipHide();
  activateScreen(s, true);
  restoreScroll(S.screen);
}
function restoreNavState(){
  var s = readNavScreen();
  activateScreen(s, false);
  runScreenLoaders(S.screen);
  restoreScroll(S.screen);
}

/* ==================== 设置分页 ==================== */
var THEMES = [
  {n:1, name:'科幻战术指挥舱', desc:'战术 HUD · 荧光绿'},
  {n:2, name:'暗黑奇幻公会', desc:'暗紫 · 鎏金'},
  {n:3, name:'国风武侠镖局', desc:'宣纸 · 朱砂'},
  {n:4, name:'像素复古 8-bit', desc:'街机 · 霓虹'},
  {n:5, name:'蒸汽朋克交易所', desc:'黄铜 · 齿轮'},
  {n:6, name:'卡牌桌游大厅', desc:'绿呢 · 牌桌'},
  {n:7, name:'极简玻璃拟态', desc:'玻璃 · 流光'},
  {n:8, name:'末日废土电台', desc:'锈色 · 电台'},
  {n:9, name:'深色 + Dark', desc:'曜石 · 冷蓝'}
];
function themeInfo(n){
  for(var i=0;i<THEMES.length;i++){ if(THEMES[i].n === n) return THEMES[i]; }
  return THEMES[8];
}
function applyTheme(n, persist){
  n = parseInt(n, 10);
  if(!(n >= 1 && n <= 9)) n = 9;
  var body = document.body;
  clearTimeout(window.__themeSwitchTimer);
  body.classList.add('theme-switching');
  for(var i=1;i<=9;i++) body.classList.remove('theme-' + i);
  body.classList.add('theme-' + n);
  var info = themeInfo(n);
  var now = $('themeNow');
  if(now) now.innerText = info.name;
  var tiles = document.querySelectorAll('#themeGrid .theme-tile');
  for(var j=0;j<tiles.length;j++){
    tiles[j].classList.toggle('on', parseInt(tiles[j].dataset.theme, 10) === n);
  }
  if(persist !== false) localStorage.setItem('agl_theme', String(n));
  window.__themeSwitchTimer = setTimeout(function(){ body.classList.remove('theme-switching'); }, 120);
}
function setTheme(n){
  applyTheme(n, true);
  toast('已切换主题：' + themeInfo(n).name);
}
function setSettingTab(tab){
  var allowed = ['profile','fund','llm','sources','eligibility','system'];
  if(allowed.indexOf(tab) < 0) tab = 'profile';
  S.setTab = tab;
  try{ sessionStorage.setItem('agl_setting_tab', tab); }catch(e){}
  document.querySelectorAll('#settingsTabs button').forEach(function(b){
    b.className = (b.dataset.tab === tab) ? 'on' : '';
  });
  document.querySelectorAll('.set-pane').forEach(function(p){ p.classList.remove('on'); });
  var pane = $('set-' + tab);
  if(pane) pane.classList.add('on');
  if(tab === 'sources') loadUserSources();
  if(tab === 'eligibility') loadEligibility();
}

/* ==================== 交易资格 ==================== */
var ELIG_LABELS = {granted:'已开通', eligible:'可申请', quiz_required:'待风险确认', denied:'未达标', pending:'审核中', revoked:'已撤销', expired:'已过期'};
var ELIG_CLASS = {granted:'up', eligible:'', quiz_required:'', denied:'down', pending:'', revoked:'down', expired:'down'};
function eligMoney(v){ return '¥' + fmt(v || 0, 0); }
function eligStatusTag(s){
  var label = ELIG_LABELS[s] || s;
  return '<span class="tag ' + (ELIG_CLASS[s] || '') + '">' + logEsc(label) + '</span>';
}
function renderEligibility(){
  var e = S.elig; if(!e) return;
  var cur = e.current || {};
  var sum = $('eligSummary');
  if(sum){
    sum.innerHTML =
      '<div class="card" style="padding:14px"><div class="hint">交易经验</div><b style="font-size:22px">' + (cur.experience_days || 0) + ' 天</b></div>' +
      '<div class="card" style="padding:14px"><div class="hint">20 日日均资产</div><b style="font-size:22px">' + eligMoney(cur.assets_20d) + '</b><div class="hint">' + (cur.assets_provisional ? '样本不足，按当前资产估算' : '用于板块门槛') + '</div></div>' +
      '<div class="card" style="padding:14px"><div class="hint">当前总资产</div><b style="font-size:22px">' + eligMoney(cur.equity) + '</b><div class="hint">风险确认版本：' + logEsc(cur.risk_quiz_version || '未确认') + '</div></div>';
  }
  var box = $('eligCards');
  if(box){
    var caps = e.capabilities || [];
    box.innerHTML = caps.map(function(c){
      var req = c.requirement || {};
      var btn = '';
      if(c.status === 'eligible' || c.status === 'quiz_required'){
        btn = '<button class="btn btn-primary" onclick="applyEligibility(\'' + logEsc(c.key) + '\')">' + (c.status === 'quiz_required' ? '确认风险并申请' : '申请开通') + '</button>';
      } else if(c.status === 'granted'){
        btn = '<span class="hint">' + (c.valid_until ? '有效期至 ' + logEsc(c.valid_until.slice(0,10)) : '长期有效') + '</span>';
      } else {
        btn = '<button class="btn btn-ghost" disabled>暂不可申请</button>';
      }
      var reqText = [];
      if(req.experience_days > 0) reqText.push('经验 ' + req.experience_days + ' 天');
      if(req.min_assets_20d > 0) reqText.push('20 日日均 ' + eligMoney(req.min_assets_20d));
      if(req.require_quiz) reqText.push('需风险确认');
      if(!reqText.length) reqText.push('无门槛');
      var shortfalls = (c.shortfalls || []).map(function(x){ return '<div class="hint">· ' + logEsc(x) + '</div>'; }).join('');
      return '<div class="card" style="padding:16px"><div style="display:flex;align-items:center;justify-content:space-between;gap:8px"><b>' + logEsc(c.label) + '</b>' + eligStatusTag(c.status) + '</div>' +
        '<div class="hint" style="margin:8px 0 4px;line-height:1.7">门槛：' + reqText.join(' · ') + '</div>' +
        (c.reason ? '<div class="hint">' + logEsc(c.reason) + '</div>' : '') + shortfalls +
        '<div style="margin-top:10px">' + btn + '</div></div>';
    }).join('');
  }
  var ev = $('eligEvents');
  if(ev){
    var rows = (e.events || []).map(function(x){
      return '<tr><td>' + logEsc((x.created_at || '').replace('T',' ').slice(0,19)) + '</td><td>' + logEsc(x.capability || '-') +
        '</td><td>' + logEsc(x.action || '-') + '</td><td>' + logEsc((x.before_status || '-') + ' → ' + (x.after_status || '-')) +
        '</td><td>' + logEsc(x.reason || '-') + '</td></tr>';
    }).join('');
    ev.innerHTML = rows || '<tr><td colspan="5" class="hint">暂无记录</td></tr>';
  }
}
async function loadEligibility(){
  try{
    S.elig = await api('/api/me/eligibility');
    renderEligibility();
    applyEligibilityToUI();
  }catch(e){
    var box = $('eligCards');
    if(box) box.innerHTML = '<div class="card hint">资格加载失败：' + logEsc(e.message) + '</div>';
  }
}
async function applyEligibility(key){
  if(!confirm('确认已完成风险揭示，并申请开通该板块交易资格？')) return;
  try{
    var r = await api('/api/me/eligibility/apply', {method:'POST', body:{capability:key, confirm_risk:true, reason:'用户主动申请'}});
    S.elig = {capabilities:r.capabilities, current:r.current, scope:r.scope, boards:(r.scope||{}).boards};
    var ev = await api('/api/me/eligibility').catch(function(){ return null; });
    if(ev){ S.elig = ev; }
    renderEligibility(); applyEligibilityToUI();
    toast('资格已更新：' + key);
  }catch(e){ toast(e.message, true); }
}
function applyEligibilityToUI(){
  var scope = S.elig && S.elig.scope;
  var b = scope && scope.boards ? scope.boards : {};
  document.querySelectorAll('[data-board-scope]').forEach(function(el){
    var key = el.getAttribute('data-board-scope');
    var allowed = b[key] === true;
    var hidden = !!(key && key !== 'all' && !allowed);
    el.style.display = hidden ? 'none' : '';
    if(hidden && el.tagName === 'OPTION' && el.parentNode && el.parentNode.value === key){
      el.parentNode.value = '';
    }
  });
  var board = $('mktBoard');
  if(board && board.value && board.value !== 'all' && b[board.value] !== true){ board.value = ''; }
}

/* ==================== 大厅 ==================== */
function renderHome(){
  var d = S.data; if(!d) return;
  var acct = d.account || {positions:[]};
  var eq = d.total_assets || 0;
  var invested = acct.invested_capital || 0;
  var ret = invested > 0 ? (eq - invested) / invested * 100 : 0;
  var dp = 0, dpp = 0;
  if(S.ledger && S.ledger.length > 1){
    var last = S.ledger[S.ledger.length-1], prev = S.ledger[S.ledger.length-2];
    dp = last.total_assets - prev.total_assets;
    dpp = prev.total_assets ? dp / prev.total_assets * 100 : 0;
  }
  $('kEquity').innerText = '¥' + fmt(eq, 0);
  $('kEquitySub').innerText = '现金 ¥' + fmtShort(acct.cash||0) + ' · 持仓 ' + (acct.positions||[]).length + ' 只';
  $('kPnl').innerHTML = '<span class="' + cls(dp) + '">' + (dp>=0?'+':'') + fmt(dp, 0) + '</span>';
  $('kPnlSub').innerHTML = '<span class="' + cls(dp) + '">' + pct(dpp) + '</span> 较昨日';
  $('kReturn').innerHTML = '<span class="' + cls(ret) + '">' + pct(ret) + '</span>';
  var h = new Date().getHours();
  $('heroTitle').innerText = (h < 11 ? '早上好，' : h < 14 ? '午间好，' : h < 18 ? '下午好，' : '晚上好，') + (S.me ? S.me.user.nickname : '玩家');
  $('heroDesc').innerText = '账户 ' + (acct.positions||[]).length + ' 只持仓 · 可用现金 ¥' + fmtShort(acct.cash||0) +
    ' · 当前「' + modeName(S.mode) + '」模式。' + (S.mode==='auto' ? 'AI 会在盘中按间隔自主决策。' : '行情与真实 A 股实时同步。');

  // 指数
  var idx = S.indexes || {};
  var keys = Object.keys(idx).slice(0, 3);
  var html = '';
  keys.forEach(function(k){
    var q = idx[k]; if(!q) return;
    html += '<div class="quote-card" style="margin-bottom:8px"><div class="top"><span>' + logEsc(q.name) + '</span><span class="' + cls(q.change_pct) + '">' + pct(q.change_pct) + '</span></div>' +
      '<div class="p num ' + cls(q.change_pct) + '">' + fmt(q.price, 2) + '</div></div>';
  });
  $('homeIndex').innerHTML = html || '<div class="hint">行情加载中…</div>';

  // 持仓
  var ps = acct.positions || [];
  if(!ps.length){ $('homePos').innerHTML = '<div class="hint">暂无持仓，去交易大厅建仓 →</div>'; }
  else{
    var hh = '<table><tbody>';
    ps.slice(0,5).forEach(function(p){
      var q = S.quotes[p.code] || {};
      var pr = q.price ? (q.price - p.avg_cost) * p.shares : (p.profit || 0);
      hh += '<tr><td><div>' + logEsc(p.name||q.name||p.code) + '</div><div class="code">' + logEsc(p.code) + '</div></td>' +
        '<td class="num">' + fmt(q.price || p.current_price) + '</td>' +
        '<td class="num ' + cls(pr) + '">' + (pr>=0?'+':'') + fmt(pr,0) + '</td></tr>';
    });
    $('homePos').innerHTML = hh + '</tbody></table>';
  }

  if(S.lastSummary){
    $('homeAI').innerHTML = adviceHtml(S.lastSummary);
  }
}

function renderAssetCurve(){
  var host = $('assetCurve'); if(!host) return;
  var pts = (S.ledger || []).map(function(d){ return {x: d.date, y: d.total_assets}; });
  if(pts.length < 2){
    var n = pts.length;
    host.innerHTML = '<div class="curve-empty"><b>资产曲线待生成</b><small>按交易日日切记录绘制，至少需要 2 天；当前已有 ' + n + ' 天记录。</small></div>';
    return;
  }
  lineChart(host, pts, {height:200, color:'#37e2ff', prefix:'¥'});
}

/* ==================== 通用折线图 ==================== */
function lineChart(host, pts, opt){
  opt = opt || {};
  var W = host.clientWidth || 600, H = opt.height || 180;
  var padL = 10, padR = 10, padT = 14, padB = 22;
  var ys = pts.map(function(p){ return p.y; });
  var mn = Math.min.apply(null, ys), mx = Math.max.apply(null, ys);
  if(mx === mn){ mx += 1; mn -= 1; }
  var span = (mx - mn) * 0.12; mn -= span; mx += span;
  var iw = W - padL - padR, ih = H - padT - padB;
  var X = function(i){ return padL + (pts.length===1?iw/2:i/(pts.length-1)*iw); };
  var Y = function(v){ return padT + (1 - (v-mn)/(mx-mn)) * ih; };
  var line = '', area = '', i;
  for(i=0;i<pts.length;i++){
    line += (i===0?'M':'L') + X(i).toFixed(1) + ' ' + Y(pts[i].y).toFixed(1);
  }
  area = line + 'L' + X(pts.length-1) + ' ' + (H-padB) + 'L' + X(0) + ' ' + (H-padB) + 'Z';
  var gid = 'lg' + Math.random().toString(36).slice(2,7);
  var svg = '<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" style="display:block">' +
    '<defs><linearGradient id="' + gid + '" x1="0" y1="0" x2="0" y2="1">' +
    '<stop offset="0" stop-color="' + (opt.color||'#37e2ff') + '" stop-opacity=".28"/>' +
    '<stop offset="1" stop-color="' + (opt.color||'#37e2ff') + '" stop-opacity="0"/></linearGradient></defs>';
  for(i=0;i<=3;i++){
    var gy = padT + ih/3*i;
    svg += '<line x1="' + padL + '" y1="' + gy + '" x2="' + (W-padR) + '" y2="' + gy + '" stroke="rgba(86,140,210,.12)" stroke-dasharray="3 4"/>';
  }
  svg += '<path d="' + area + '" fill="url(#' + gid + ')"/>';
  svg += '<path d="' + line + '" fill="none" stroke="' + (opt.color||'#37e2ff') + '" stroke-width="1.8" stroke-linejoin="round"/>';
  svg += '<g id="lhover" style="display:none"><line y1="' + padT + '" y2="' + (H-padB) + '" stroke="rgba(55,226,255,.45)" stroke-dasharray="3 3"/>' +
    '<circle r="3.5" fill="' + (opt.color||'#37e2ff') + '" stroke="#04121c" stroke-width="1.5"/></g>';
  svg += '</svg>';
  host.innerHTML = svg;
  var svgEl = host.querySelector('svg'), hg = host.querySelector('#lhover');
  var vline = hg.querySelector('line'), dot = hg.querySelector('circle');
  host.onmousemove = function(e){
    var r = svgEl.getBoundingClientRect();
    var x = (e.clientX - r.left) / r.width * W;
    var idx = Math.round((x - padL) / (iw || 1) * (pts.length-1));
    idx = Math.max(0, Math.min(pts.length-1, idx));
    var px = X(idx), py = Y(pts[idx].y);
    hg.style.display = '';
    vline.setAttribute('x1', px); vline.setAttribute('x2', px);
    dot.setAttribute('cx', px); dot.setAttribute('cy', py);
    var txt = '<b>' + (opt.prefix||'') + fmt(pts[idx].y, 0) + '</b><br><span style="color:#7d8ca8">' + pts[idx].x + '</span>';
    tipShow(txt, e.clientX, e.clientY);
  };
  host.onmouseleave = function(){ hg.style.display = 'none'; tipHide(); };
}

/* ==================== 行情 ==================== */
function renderMarket(){
  var idx = S.indexes || {};
  var h = '';
  Object.keys(idx).slice(0,3).forEach(function(k){
    var q = idx[k];
    h += '<div class="quote-card"><div class="top"><span>' + logEsc(q.name) + '</span><span class="' + cls(q.change_pct) + '">' + pct(q.change_pct) + '</span></div>' +
      '<div class="p num ' + cls(q.change_pct) + '">' + fmt(q.price,2) + '</div>' +
      '<div class="hint">成交额 ' + fmtShort(q.amount) + '</div></div>';
  });
  $('marketIndexes').innerHTML = h;

  var quotes = S.quotes || {};
  var arr = Object.keys(quotes).map(function(k){ return quotes[k]; });
  arr.sort(function(a,b){ return (b.change_pct||0) - (a.change_pct||0); });
  var hh = '';
  arr.forEach(function(q){
    var inten = Math.min(0.42, Math.abs(q.change_pct||0)/12);
    var bg = (q.change_pct>=0 ? 'rgba(255,77,109,' : 'rgba(32,211,164,') + inten.toFixed(2) + ')';
    hh += '<div class="heat-cell" style="background:' + bg + ';border-color:rgba(255,255,255,.06)" onclick="pickStock(\'' + q.code + '\')">' +
      '<div class="n">' + logEsc(q.name) + '</div><div class="c">' + logEsc(q.code) + '</div>' +
      '<div class="v num">' + fmt(q.price,2) + '</div><div class="c">' + pct(q.change_pct) + '</div></div>';
  });
  $('heatGrid').innerHTML = hh || '<div class="hint">行情加载中…</div>';
  renderMarketTable();
  if(S.sectors && S.sectors.length) renderSectors();
}

async function loadSectors(){
  try{
    var r = await api('/api/sectors');
    S.sectors = r.sectors || r || [];
    renderSectors();
  }catch(e){
    var g = $('sectorGrid'); if(g) g.innerHTML = '<div class="hint">板块数据暂不可用</div>';
  }
}

function renderSectors(){
  var host = $('sectorGrid'); if(!host) return;
  var rows = (S.sectors || []).slice().sort(function(a,b){ return (b.avg_pct||0)-(a.avg_pct||0); });
  if(!rows.length){ host.innerHTML = '<div class="hint">暂无板块数据</div>'; return; }
  var h = '';
  rows.forEach(function(s){
    h += '<div class="sector-card" onclick="filterSector(\'' + logEsc(s.sector) + '\')" style="cursor:pointer">' +
      '<div class="sc-head"><span class="sc-name">' + logEsc(s.sector) + '</span>' +
      '<span class="sc-pct ' + cls(s.avg_pct) + '">' + pct(s.avg_pct) + '</span></div>' +
      '<div class="sc-sub"><span>' + (s.count||0) + ' 只</span><span class="up">涨 ' + (s.up||0) + '</span><span class="down">跌 ' + (s.down||0) + '</span></div></div>';
  });
  host.innerHTML = h;
  var stamp = $('sectorStamp');
  if(stamp) stamp.innerText = '更新于 ' + new Date().toLocaleTimeString('zh-CN', {hour:'2-digit', minute:'2-digit'});
}

function filterSector(name){
  var codes = (S.sectors || []).filter(function(s){ return s.sector === name; })[0];
  if(!codes || !codes.stocks) return;
  var first = codes.stocks[0];
  var code = typeof first === 'string' ? first : (first && first.code);
  if(code && !/^(sh|sz|bj)/.test(code)){
    var quotes = S.quotes || {};
    var keys = Object.keys(quotes);
    for(var i=0;i<keys.length;i++){ if(quotes[keys[i]].name === code){ code = keys[i]; break; } }
  }
  if(code) pickStock(code);
}

function renderMarketTable(){
  var quotes = S.quotes || {};
  var arr = S.watchlistLoaded ? (S.watchlist || []).map(function(q){ return quotes[q.code] || q; })
                              : Object.keys(quotes).map(function(k){ return quotes[k]; });
  var h = '';
  arr.forEach(function(q){
    h += '<tr><td><div>' + logEsc(q.name || q.code) + '</div><div class="code">' + logEsc(q.code) + '</div></td>' +
      '<td class="num">' + fmt(q.price,2) + '</td>' +
      '<td><span class="chg ' + cls(q.change_pct) + '">' + pct(q.change_pct) + '</span></td>' +
      '<td class="num">' + fmt(q.high,2) + '</td><td class="num">' + fmt(q.low,2) + '</td>' +
      '<td class="num">' + fmtShort(q.amount) + '</td>' +
      '<td><div style="display:flex;gap:6px;justify-content:flex-end">' +
        '<button class="btn btn-ghost mini" onclick="pickStock(\'' + q.code + '\')">交易</button>' +
        '<button class="btn btn-ghost mini" onclick="removeWatchlist(\'' + q.code + '\')">移除</button>' +
      '</div></td></tr>';
  });
  $('marketTable').innerHTML = h || '<tr><td colspan="7" class="hint">自选股为空，点击右上角「添加自选」开始。</td></tr>';
  $('marketStamp').innerText = '更新 ' + new Date().toLocaleTimeString('zh-CN');
}

function openWatchlistModal(){
  openModal('<h4><span class="dot"></span>添加自选股<button class="modal-close" onclick="closeModal()">×</button></h4>' +
    '<div class="modal-body"><label>股票代码<input class="input" id="wlCode" placeholder="如 600036 / sz000001" autocomplete="off"></label>' +
    '<div class="preview-warn" style="margin-top:10px">支持 sh / sz / bj 前缀或 6 位数字，自动补全交易所。自选股按账号独立保存。</div></div>' +
    '<div class="modal-actions"><button onclick="closeModal()">取消</button><button class="primary" onclick="addWatchlist()">添加</button></div>');
  setTimeout(function(){ var el=$('wlCode'); if(el) el.focus(); }, 30);
}

async function addWatchlist(){
  var el = $('wlCode');
  var code = (el && el.value || '').trim();
  if(!code){ toast('请输入股票代码', true); return; }
  try{
    var r = await api('/api/watchlist',{method:'POST',body:{code:code,action:'add'}});
    S.watchlist = r.watchlist || [];
    S.watchlistLoaded = true;
    (S.watchlist || []).forEach(function(q){ if(q && q.code) S.quotes[q.code] = q; });
    closeModal(); renderWatchlist(); toast('已添加 ' + code.toUpperCase());
  }catch(e){ modalError(e); }
}

async function removeWatchlist(code){
  var ok = await uiConfirm({title:'移除自选股', body:'确认从自选股移除 ' + logEsc(code) + '？', confirmText:'移除', danger:true});
  if(!ok) return;
  try{
    var r = await api('/api/watchlist',{method:'POST',body:{code:code,action:'remove'}});
    S.watchlist = r.watchlist || [];
    S.watchlistLoaded = true;
    renderWatchlist(); toast('已移除 ' + code.toUpperCase());
  }catch(e){ toast(e.message, true); }
}

/* ==================== 交易 ==================== */
function renderWatchlist(){
  var quotes = S.quotes || {};
  var h = '';
  (S.watchlist || []).forEach(function(q){
    var k = q.code;
    var x = quotes[k] || q;
    h += '<div class="wl-item' + (S.code===k?' on':'') + '" onclick="pickStock(\'' + k + '\')">' +
      '<div class="l"><div class="n">' + logEsc(x.name || k) + '</div><div class="c">' + logEsc(k) + '</div></div>' +
      '<div class="r"><div class="p num">' + fmt(x.price,2) + '</div><div class="g ' + cls(x.change_pct) + '">' + pct(x.change_pct) + '</div></div></div>';
  });
  var host = $('watchlist');
  if(!host) return;
  var keep = host.scrollLeft;
  host.innerHTML = h || '<div class="hint">自选股为空，请在行情页添加</div>';
  host.scrollLeft = keep;
}

function pickStock(code){
  S.code = code;
  var so = !!(S.elig && S.elig.scope && S.elig.scope.sell_only && S.elig.scope.sell_only[code]);
  S.tradeSellOnly = so;
  go('trade');
  renderWatchlist();
  loadKline(code);
  var q = S.quotes[code] || {};
  $('ordCode').value = q.name ? (q.name + ' ' + code) : code;
  $('ordPrice').value = q.price ? fmt(q.price,2) : '--';
  $('ordChg').value = q.change_pct !== undefined ? pct(q.change_pct) : '--';
  $('ordChg').className = 'input num ' + cls(q.change_pct||0);
  $('ordShares').value = 100;
  renderTradeHeader();
  renderOrderBook();
  syncAmount();
}

function klinePeriodLabel(p){
  return {minute:'分时',day:'日K',week:'周K',month:'月K'}[p] || '分时';
}
function klineSourceName(s){
  return {tencent:'腾讯',eastmoney:'东方财富',sina:'新浪',sohu:'搜狐'}[s] || s || '--';
}
function renderKlineLegend(period){
  var el = $('chartLegend');
  if(!el) return;
  if(period === 'minute'){
    el.innerHTML = '<span><i style="background:var(--cyan,#37e2ff)"></i>价格线</span>' +
      '<span><i style="background:var(--gold)"></i>均价</span>' +
      '<span><i style="background:var(--blue)"></i>昨收</span>' +
      '<span><i style="background:var(--dim)"></i>成交量</span>' +
      '<span style="margin-left:auto">5 秒自动刷新 · 鼠标悬停查看明细</span>';
  }else{
    el.innerHTML = '<span><i style="background:var(--up)"></i>阳线</span><span><i style="background:var(--down)"></i>阴线</span>' +
      '<span><i style="background:var(--gold)"></i>MA5</span><span><i style="background:var(--blue)"></i>MA20</span>' +
      '<span style="margin-left:auto">鼠标悬停查看明细</span>';
  }
}
function setKlinePeriod(p){
  p = p || 'minute';
  S.chartPeriod = p;
  document.querySelectorAll('.tf-tabs button').forEach(function(b){
    b.classList.toggle('on', (b.getAttribute('data-period') || '') === p);
  });
  var code = S.code || (S.data && S.data.quotes ? Object.keys(S.data.quotes)[0] : 'sh600036');
  loadKline(code, {period:p});
}

async function loadKline(code, opts){
  opts = opts || {};
  if(!code) code = S.code || 'sh600036';
  var period = opts.period || S.chartPeriod || 'minute';
  S.code = code; S.chartPeriod = period;
  var seq = ++S.klineSeq;
  var q = S.quotes[code] || {};
  $('ordCode').value = q.name ? (q.name + ' ' + code) : code;
  if(q.price){ $('ordPrice').value = fmt(q.price,2); $('ordChg').value = pct(q.change_pct||0); $('ordChg').className='input num '+cls(q.change_pct||0); }
  $('ordCash').innerText = '¥' + fmt(S.data ? S.data.account.cash : 0, 2);
  var hold = 0, pos = (S.data && S.data.account.positions) || [];
  pos.forEach(function(p){ if(p.code === code) hold = p.shares; });
  $('ordHold').innerText = hold + ' 股';
  renderTradeHeader();
  renderOrderBook();
  var label = klinePeriodLabel(period);
  $('klineTitle').innerText = (q.name || code) + ' · ' + label;
  if(!opts.silent){
    $('klineMeta').innerText = '加载中…';
    $('klineHint').innerText = '正在从最快数据源获取' + label + '…';
  }
  try{
    var k = await api('/api/kline?code=' + encodeURIComponent(code) + '&period=' + period);
    if(seq !== S.klineSeq) return;
    k.period = k.period || period;
    k.prev_close = k.prev_close || q.prev_close || 0;
    S.kline = k;
    document.querySelectorAll('.tf-tabs button').forEach(function(b){
      b.classList.toggle('on', (b.getAttribute('data-period') || '') === period);
    });
    renderKlineLegend(period);
    $('klineTitle').innerText = (q.name || k.name || code) + ' · ' + label;
    var adjust = period === 'minute' ? '今日分时' : '前复权';
    var unit = period === 'minute' ? ' 点' : ' 根';
    $('klineMeta').innerText = adjust + ' · ' + ((k.bars || []).length) + unit;
    var lat = k.latency_ms ? (Math.round(k.latency_ms) + 'ms') : '缓存';
    var ts = k.updated_at ? new Date(k.updated_at).toLocaleTimeString('zh-CN') : new Date().toLocaleTimeString('zh-CN');
    $('klineHint').innerText = '数据源 ' + klineSourceName(k.source) + ' · ' + lat + ' · ' + ts;
    drawKline(k.bars || [], period, k.prev_close);
    renderCodeTrades(k.trades || []);
  }catch(e){
    if(seq !== S.klineSeq) return;
    if(!opts.silent){
      $('klineHost').innerHTML = '<div class="hint">K线加载失败：' + logEsc(e.message) + '</div>';
      $('klineMeta').innerText = '加载失败';
    }
    $('klineHint').innerText = 'K线加载失败：' + e.message;
  }
  syncAmount();
}

function redrawKline(){
  if(!S.kline || !S.kline.bars || !S.kline.bars.length) return;
  var sec = $('s-trade');
  if(!sec || !sec.classList.contains('on')) return;
  var host = $('klineHost');
  if(!host || host.clientWidth < 80) return;
  drawKline(S.kline.bars, S.kline.period || S.chartPeriod, S.kline.prev_close || 0);
}

function drawKline(bars, period, prevClose){
  if(period === 'minute') return drawMinuteChart(bars, prevClose || 0);
  return drawCandleChart(bars);
}

function drawMinuteChart(bars, prevClose){
  var host = $('klineHost');
  if(!bars || !bars.length){ host.innerHTML = '<div class="hint">暂无分时数据</div>'; return; }
  var W = host.clientWidth || 640, H = host.clientHeight || 430;
  var padL = 8, padR = 58, padT = 12, volH = 58, gap = 10, padB = 20;
  var priceH = H - padT - volH - gap - padB;
  var mn = Infinity, mx = -Infinity, vmax = 0;
  bars.forEach(function(b){
    if(b.close < mn) mn = b.close;
    if(b.close > mx) mx = b.close;
    if(b.avg && b.avg < mn) mn = b.avg;
    if(b.avg && b.avg > mx) mx = b.avg;
    if(b.volume > vmax) vmax = b.volume;
  });
  if(prevClose > 0){ if(prevClose < mn) mn = prevClose; if(prevClose > mx) mx = prevClose; }
  var span = (mx - mn) * 0.08 || Math.max(0.01, mx * 0.005);
  mn -= span; mx += span;
  var n = bars.length;
  var stepX = n > 1 ? (W - padL - padR) / (n - 1) : 0;
  var X = function(i){ return padL + stepX * i; };
  var Y = function(v){ return padT + (1 - (v-mn)/(mx-mn)) * priceH; };
  var VY = function(v){ return padT + priceH + gap + (1 - (vmax?v/vmax:0)) * volH; };
  var cs = getComputedStyle(document.body);
  var colorVar = function(name, fallback){ var v = cs.getPropertyValue(name).trim(); return v || fallback; };
  var cUp = colorVar('--up', '#ff4d6d'), cDown = colorVar('--down', '#20d3a4');
  var cGold = colorVar('--gold', '#ffc857'), cBlue = colorVar('--blue', '#4d8dff');
  var cCyan = colorVar('--cyan', '#37e2ff'), cDim = colorVar('--dim', '#54627c');
  var svg = '<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" style="display:block">';
  svg += '<defs><linearGradient id="mfill" x1="0" y1="0" x2="0" y2="1">' +
    '<stop offset="0%" stop-color="' + cCyan + '" stop-opacity=".25"/>' +
    '<stop offset="100%" stop-color="' + cCyan + '" stop-opacity="0"/></linearGradient></defs>';
  var i;
  for(i=0;i<=4;i++){
    var gy = padT + priceH/4*i;
    var val = mx - (mx-mn)/4*i;
    svg += '<line x1="' + padL + '" y1="' + gy + '" x2="' + (W-padR) + '" y2="' + gy + '" stroke="' + cDim + '" stroke-opacity=".18" stroke-dasharray="2 4"/>';
    svg += '<text x="' + (W-padR+6) + '" y="' + (gy+3) + '" fill="' + cDim + '" font-size="9">' + val.toFixed(2) + '</text>';
  }
  if(prevClose > 0 && prevClose > mn && prevClose < mx){
    var py = Y(prevClose);
    svg += '<line x1="' + padL + '" y1="' + py + '" x2="' + (W-padR) + '" y2="' + py + '" stroke="' + cBlue + '" stroke-opacity=".5" stroke-dasharray="4 4"/>';
    svg += '<text x="' + (W-padR+6) + '" y="' + (py+3) + '" fill="' + cBlue + '" font-size="9">昨收</text>';
  }
  var pricePath = '', avgPath = '', avgStarted = false;
  bars.forEach(function(b, idx){
    pricePath += (idx ? 'L' : 'M') + X(idx).toFixed(1) + ' ' + Y(b.close).toFixed(1);
    if(b.avg && b.avg > 0){
      avgPath += (avgStarted ? 'L' : 'M') + X(idx).toFixed(1) + ' ' + Y(b.avg).toFixed(1);
      avgStarted = true;
    }
  });
  svg += '<path d="' + pricePath + ' L ' + X(n-1).toFixed(1) + ' ' + (padT+priceH) + ' L ' + X(0).toFixed(1) + ' ' + (padT+priceH) + ' Z" fill="url(#mfill)"/>';
  svg += '<path d="' + pricePath + '" fill="none" stroke="' + cCyan + '" stroke-width="1.6" stroke-linejoin="round"/>';
  if(avgPath) svg += '<path d="' + avgPath + '" fill="none" stroke="' + cGold + '" stroke-width="1.1" opacity=".9"/>';
  var volW = Math.max(1, Math.min(7, stepX*0.62));
  bars.forEach(function(b, idx){
    var prev = idx ? bars[idx-1].close : prevClose;
    var col = (prev > 0 && b.close < prev) ? cDown : cUp;
    var vy = VY(b.volume);
    svg += '<rect x="' + (X(idx)-volW/2) + '" y="' + vy + '" width="' + volW + '" height="' + Math.max(0, (padT+priceH+gap+volH-vy)) + '" fill="' + col + '" opacity=".35"/>';
  });
  svg += '<line x1="' + padL + '" y1="' + (padT+priceH+gap) + '" x2="' + (W-padR) + '" y2="' + (padT+priceH+gap) + '" stroke="' + cBlue + '" stroke-opacity=".28"/>';
  var markIdx = [];
  [0, 0.25, 0.5, 0.75, 1].forEach(function(frac){
    var idx = Math.round((n-1)*frac);
    if(idx >= 0 && idx < n && markIdx.indexOf(idx) < 0) markIdx.push(idx);
  });
  markIdx.forEach(function(idx){
    var tx = X(idx), anchor = idx === 0 ? 'start' : (idx === n-1 ? 'end' : 'middle');
    var label = (bars[idx].date || '').slice(-5);
    svg += '<text x="' + tx + '" y="' + (H-5) + '" text-anchor="' + anchor + '" fill="' + cDim + '" font-size="9">' + label + '</text>';
  });
  svg += '<g id="kx" style="display:none">' +
    '<line id="kxv" y1="' + padT + '" y2="' + (H-padB) + '" stroke="' + cBlue + '" stroke-opacity=".55" stroke-dasharray="3 3"/>' +
    '<line id="kxh" x1="' + padL + '" x2="' + (W-padR) + '" stroke="' + cBlue + '" stroke-opacity=".35" stroke-dasharray="3 3"/>' +
    '<circle id="kxd" r="3" fill="' + cGold + '" stroke="' + cGold + '" stroke-width="1.5"/>' +
    '<rect id="kxlabel" x="0" y="0" width="56" height="16" rx="3" fill="' + cDim + '" stroke="' + cGold + '" style="display:none"/>' +
    '<text id="kxt" font-size="9" fill="#fff" style="display:none"></text></g>';
  svg += '</svg>';
  host.innerHTML = svg;

  var svgEl = host.querySelector('svg');
  var g = host.querySelector('#kx'), vline = host.querySelector('#kxv'), hline = host.querySelector('#kxh'), dot = host.querySelector('#kxd');
  var lb = host.querySelector('#kxlabel'), lt = host.querySelector('#kxt');
  host.onmousemove = function(e){
    var r = svgEl.getBoundingClientRect();
    var sx = r.width / W, sy = r.height / H;
    var mxp = (e.clientX - r.left) / sx;
    var myp = (e.clientY - r.top) / sy;
    if(mxp < padL || mxp > W-padR) { tipHide(); return; }
    var idx = stepX > 0 ? Math.round((mxp - padL) / stepX) : 0;
    idx = Math.max(0, Math.min(n-1, idx));
    var b = bars[idx];
    g.style.display = '';
    vline.setAttribute('x1', X(idx)); vline.setAttribute('x2', X(idx));
    hline.setAttribute('y1', myp); hline.setAttribute('y2', myp);
    dot.setAttribute('cx', X(idx)); dot.setAttribute('cy', Y(b.close));
    var priceVal = mx - (myp - padT) / priceH * (mx-mn);
    var ly = Math.max(padT, Math.min(padT+priceH-16, myp-8));
    lb.setAttribute('x', W-padR+2); lb.setAttribute('y', ly);
    lb.style.display = '';
    lt.setAttribute('x', W-padR+6); lt.setAttribute('y', ly+11);
    lt.textContent = priceVal.toFixed(2);
    lt.style.display = '';
    var chg = prevClose > 0 ? (b.close-prevClose)/prevClose*100 : 0;
    var html = '<b>' + b.date + '</b><br>' +
      '价 ' + fmt(b.close,2) + '　均 ' + fmt(b.avg || '--',2) + '<br>' +
      '涨跌 <span class="' + cls(chg) + '">' + pct(chg) + '</span><br>' +
      '量 ' + fmtShort(b.volume);
    tipShow(html, e.clientX, e.clientY);
  };
  host.onmouseleave = function(){ g.style.display='none'; lb.style.display='none'; lt.style.display='none'; tipHide(); };
}

function drawCandleChart(bars){
  var host = $('klineHost');
  if(!bars.length){ host.innerHTML = '<div class="hint">暂无数据</div>'; return; }
  var W = host.clientWidth || 640, H = host.clientHeight || 430;
  var padL = 8, padR = 54, padT = 12, volH = 62, gap = 10, padB = 18;
  var priceH = H - padT - volH - gap - padB;
  var mn = Infinity, mx = -Infinity, vmax = 0;
  bars.forEach(function(b){ if(b.low < mn) mn = b.low; if(b.high > mx) mx = b.high; if(b.volume > vmax) vmax = b.volume; });
  var span = (mx - mn) * 0.06 || 1; mn -= span; mx += span;
  var n = bars.length, step = (W - padL - padR) / n, bw = Math.max(1.4, Math.min(9, step*0.62));
  var X = function(i){ return padL + step*i + step/2; };
  var Y = function(v){ return padT + (1 - (v-mn)/(mx-mn)) * priceH; };
  var VY = function(v){ return padT + priceH + gap + (1 - (vmax?v/vmax:0)) * volH; };
  var cs = getComputedStyle(document.body);
  var colorVar = function(name, fallback){ var v = cs.getPropertyValue(name).trim(); return v || fallback; };
  var cUp = colorVar('--up', '#ff4d6d'), cDown = colorVar('--down', '#20d3a4');
  var cGold = colorVar('--gold', '#ffc857'), cBlue = colorVar('--blue', '#4d8dff');
  var cDim = colorVar('--dim', '#54627c');
  var svg = '<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" style="display:block">';
  var i;
  for(i=0;i<=4;i++){
    var gy = padT + priceH/4*i;
    var val = mx - (mx-mn)/4*i;
    svg += '<line x1="' + padL + '" y1="' + gy + '" x2="' + (W-padR) + '" y2="' + gy + '" stroke="' + cDim + '" stroke-opacity=".18" stroke-dasharray="2 4"/>';
    svg += '<text x="' + (W-padR+6) + '" y="' + (gy+3) + '" fill="' + cDim + '" font-size="9">' + val.toFixed(2) + '</text>';
  }
  // 蜡烛
  bars.forEach(function(b, idx){
    var up = b.close >= b.open;
    var col = up ? cUp : cDown;
    var x = X(idx);
    svg += '<line x1="' + x + '" y1="' + Y(b.high) + '" x2="' + x + '" y2="' + Y(b.low) + '" stroke="' + col + '" stroke-width="1"/>';
    var y1 = Y(Math.max(b.open,b.close)), y2 = Y(Math.min(b.open,b.close));
    svg += '<rect x="' + (x-bw/2) + '" y="' + y1 + '" width="' + bw + '" height="' + Math.max(1,(y2-y1)) + '" fill="' + col + '" opacity=".92"/>';
    svg += '<rect x="' + (x-bw/2) + '" y="' + VY(b.volume) + '" width="' + bw + '" height="' + (padT+priceH+gap+volH-VY(b.volume)) + '" fill="' + col + '" opacity=".35"/>';
  });
  // MA
  function ma(period, color){
    var d = '', started = false;
    for(var j=period-1;j<bars.length;j++){
      var s = 0;
      for(var k=j-period+1;k<=j;k++) s += bars[k].close;
      var v = s/period;
      d += (started?'L':'M') + X(j).toFixed(1) + ' ' + Y(v).toFixed(1);
      started = true;
    }
    return '<path d="' + d + '" fill="none" stroke="' + color + '" stroke-width="1.2" opacity=".9"/>';
  }
  svg += ma(5, cGold) + ma(20, cBlue);
  svg += '<line x1="' + padL + '" y1="' + (padT+priceH+gap) + '" x2="' + (W-padR) + '" y2="' + (padT+priceH+gap) + '" stroke="' + cBlue + '" stroke-opacity=".28"/>';
  // 十字线（跟随鼠标，不吸附）
  svg += '<g id="kx" style="display:none">' +
    '<line id="kxv" y1="' + padT + '" y2="' + (H-padB) + '" stroke="' + cBlue + '" stroke-opacity=".55" stroke-dasharray="3 3"/>' +
    '<line id="kxh" x1="' + padL + '" x2="' + (W-padR) + '" stroke="' + cBlue + '" stroke-opacity=".35" stroke-dasharray="3 3"/>' +
    '<circle id="kxd" r="3" fill="' + cGold + '" stroke="' + cGold + '" stroke-width="1.5"/>' +
    '<rect id="kxlabel" x="0" y="0" width="56" height="16" rx="3" fill="' + cDim + '" stroke="' + cGold + '" style="display:none"/>' +
    '<text id="kxt" font-size="9" fill="#fff" style="display:none"></text></g>';
  svg += '</svg>';
  host.innerHTML = svg;

  var svgEl = host.querySelector('svg');
  var g = host.querySelector('#kx'), vline = host.querySelector('#kxv'), hline = host.querySelector('#kxh'), dot = host.querySelector('#kxd');
  var lb = host.querySelector('#kxlabel'), lt = host.querySelector('#kxt');
  host.onmousemove = function(e){
    var r = svgEl.getBoundingClientRect();
    var sx = r.width / W, sy = r.height / H;
    var mxp = (e.clientX - r.left) / sx;
    var myp = (e.clientY - r.top) / sy;
    if(mxp < padL || mxp > W-padR) { tipHide(); return; }
    var idx = Math.floor((mxp - padL) / step);
    idx = Math.max(0, Math.min(n-1, idx));
    var b = bars[idx];
    // 精确跟随指针，不做吸附
    g.style.display = '';
    vline.setAttribute('x1', mxp); vline.setAttribute('x2', mxp);
    hline.setAttribute('y1', myp); hline.setAttribute('y2', myp);
    dot.setAttribute('cx', mxp); dot.setAttribute('cy', myp);
    // 价格轴标签跟随
    var priceVal = mx - (myp - padT) / priceH * (mx-mn);
    var ly = Math.max(padT, Math.min(padT+priceH-16, myp-8));
    lb.setAttribute('x', W-padR+2); lb.setAttribute('y', ly);
    lb.style.display = '';
    lt.setAttribute('x', W-padR+6); lt.setAttribute('y', ly+11);
    lt.textContent = priceVal.toFixed(2);
    lt.style.display = '';
    var chg = b.open ? (b.close-b.open)/b.open*100 : 0;
    var html = '<b>' + b.date + '</b><br>' +
      '开 ' + fmt(b.open,2) + '　高 ' + fmt(b.high,2) + '<br>' +
      '低 ' + fmt(b.low,2) + '　收 ' + fmt(b.close,2) + '<br>' +
      '涨跌 <span class="' + cls(chg) + '">' + pct(chg) + '</span><br>' +
      '量 ' + fmtShort(b.volume);
    tipShow(html, e.clientX, e.clientY);
  };
  host.onmouseleave = function(){ g.style.display='none'; lb.style.display='none'; lt.style.display='none'; tipHide(); };
}

function renderCodeTrades(trades){
  var h = '';
  trades.slice(-12).reverse().forEach(function(t){
    h += '<tr><td>' + logEsc((t.time||'').slice(5,16).replace('T',' ')) + '</td><td>' + logEsc(t.name||t.code) + '</td>' +
      '<td class="' + (t.side==='buy'?'up':'down') + '">' + (t.side==='buy'?'买入':'卖出') + '</td>' +
      '<td class="num">' + t.shares + '</td><td class="num">' + fmt(t.price,2) + '</td>' +
      '<td class="num">' + fmt(t.amount,0) + '</td><td class="hint">' + logEsc(t.reason||'') + '</td></tr>';
  });
  $('tradeHistory').innerHTML = h || '<tr><td colspan="7" class="hint">暂无成交</td></tr>';
}

function renderTradePanel(){
  renderWatchlist();
  renderTradingGate();
  renderTradeHeader();
  renderTradePositions();
  renderTradeNews();
  renderTradeAchievements();
  renderOrderBook();
  renderTradeAI();
}

function currentQuote(){ return (S.quotes && S.code && S.quotes[S.code]) || {}; }

function renderTradeHeader(){
  var q = currentQuote(), code = S.code || '';
  $('tradeName').innerText = q.name || code || '--';
  var mkt = code.indexOf('sh') === 0 ? 'SH' : (code.indexOf('sz') === 0 ? 'SZ' : '');
  $('tradeCode').innerText = code ? (code.replace(/^(sh|sz)/, '') + (mkt ? ' · ' + mkt : '')) : '--';
  var p = q.change_pct;
  $('tradePrice').innerText = q.price ? fmt(q.price, 2) : '--';
  $('tradePrice').className = 'num ' + (p === undefined ? 'flat' : cls(p));
  $('tradeChg').innerText = p === undefined ? '--' : pct(p);
  $('tradeChg').className = 'trade-chg ' + (p === undefined ? 'flat' : cls(p));
  $('tradeSub').innerText = q.prev_close ? ('昨收 ' + fmt(q.prev_close, 2)) : '--';
  $('tradeOpen').innerText = q.open ? fmt(q.open, 2) : '--';
  $('tradeHigh').innerText = q.high ? fmt(q.high, 2) : '--';
  $('tradeLow').innerText = q.low ? fmt(q.low, 2) : '--';
  $('tradeAmount').innerText = q.amount ? ('¥' + fmtShort(q.amount)) : '--';
  var acct = S.data && S.data.account;
  if(acct){
    $('ordCash').innerText = '¥' + fmt(acct.cash || 0, 2);
    var hold = 0;
    (acct.positions || []).forEach(function(p){ if(p.code === code) hold = p.shares; });
    $('ordHold').innerText = hold + ' 股';
  }
}

function renderOrderBook(){
  var q = currentQuote();
  if(!q || q.price === undefined){ return; }
  $('bookOpen').innerText = q.open ? fmt(q.open, 2) : '--';
  $('bookPrev').innerText = q.prev_close ? fmt(q.prev_close, 2) : '--';
  $('bookHigh').innerText = q.high ? fmt(q.high, 2) : '--';
  $('bookLow').innerText = q.low ? fmt(q.low, 2) : '--';
  $('bookVol').innerText = q.volume ? fmtShort(q.volume) : '--';
  $('bookAmount').innerText = q.amount ? ('¥' + fmtShort(q.amount)) : '--';
}

function renderTradePositions(){
  var ps = (S.data && S.data.account && S.data.account.positions) || [];
  var count = $('dockPosCount'); if(count) count.innerText = ps.length;
  var h = '';
  ps.forEach(function(p){
    var q = S.quotes[p.code] || {};
    var price = q.price || p.current_price || p.avg_cost || 0;
    var profit = (price - p.avg_cost) * p.shares;
    var pp = p.avg_cost ? (price - p.avg_cost) / p.avg_cost * 100 : 0;
    h += '<div class="pos-mini"><div class="pn">' + logEsc(p.name || q.name || p.code) + '</div>' +
      '<div class="pc">' + logEsc(p.code) + '</div>' +
      '<div class="pv"><span>持仓</span><b>' + p.shares + ' 股</b></div>' +
      '<div class="pv"><span>现价</span><b>' + fmt(price, 2) + '</b></div>' +
      '<div class="pp ' + cls(profit) + '">' + (profit >= 0 ? '+' : '') + fmt(profit, 0) + ' · ' + pct(pp) + '</div></div>';
  });
  $('tradePositions').innerHTML = h || '<div class="hint">暂无持仓，去上方自选池选择标的开始交易。</div>';
}

function renderTradeNews(){
  var items = (S.news || []).slice(0, 4);
  var h = '';
  items.forEach(function(n){
    var t = logEsc(n.title || '');
    h += '<div class="news-mini" ' + (n.url ? ('onclick="window.open(\'' + logEsc(n.url) + '\',\'_blank\')" style="cursor:pointer"') : '') + '>' +
      '<div class="nn">' + t + '</div>' +
      '<div class="nc" style="color:var(--dim);font-size:10px">' + logEsc(n.source || '') + ' · ' + logEsc(n.time || '') + '</div></div>';
  });
  if(!h) h = '<div class="hint" style="grid-column:1/-1">资讯加载中，可前往「资讯」页查看全部。</div>';
  else h += '<div class="hint" style="grid-column:1/-1;padding-top:2px">实时财经资讯摘要 · 点击打开原文</div>';
  $('tradeNews').innerHTML = h;
}

function renderTradeAchievements(){
  var d = S.data || {};
  var ps = (d.account && d.account.positions) || [];
  var invested = (d.account && d.account.invested_capital) || 0;
  var ret = invested > 0 ? (d.total_assets - invested) / invested * 100 : 0;
  var tradeCount = (S.trades || []).length;
  var items = [
    {i:'①', t:'首次建仓', s: ps.length ? '已完成' : '等待第一笔买入', ok: ps.length > 0},
    {i:'②', t:'持仓 3 只', s: ps.length >= 3 ? '已完成' : ('当前 ' + ps.length + ' 只'), ok: ps.length >= 3},
    {i:'③', t:'累计成交', s: tradeCount + ' 笔', ok: tradeCount > 0},
    {i:'④', t:'赛季收益', s: pct(ret), ok: ret > 0}
  ];
  var h = '';
  items.forEach(function(x){
    h += '<div class="ach ' + (x.ok ? 'done' : '') + '"><div class="ai">' + x.i + '</div>' +
      '<div><b>' + x.t + '</b><small>' + x.s + '</small></div></div>';
  });
  $('tradeAchievements').innerHTML = h;
}

function renderTradeAI(){
  var summary = S.lastSummary || '';
  $('tradeAiSummary').innerHTML = summary ? adviceHtml(summary) : '尚未生成 AI 建议。点击下方按钮生成，或进入决策中心查看完整分析。';
  var ds = S.lastDecisions || [];
  var h = '';
  ds.slice(0, 4).forEach(function(d){
    h += '<div class="trade-ai-item"><div class="tai">' +
      '<span class="tag ' + (d.action === 'buy' ? 'up' : 'down') + '">' + (d.action === 'buy' ? '买入' : '卖出') + '</span>' +
      '<b>' + logEsc(d.name || d.code) + '</b><span>信心 ' + Math.round((d.confidence || 0.6) * 100) + '%</span></div>' +
      '<p>' + logEsc(d.reason || d.llm_reason || '') + '</p></div>';
  });
  $('tradeAiDecisions').innerHTML = h || '<div class="hint">暂无待执行决策；生成建议后会在这里显示摘要。</div>';
}

function setTradeDock(name){
  var allowed = ['positions', 'trades', 'news', 'achievements'];
  if(allowed.indexOf(name) < 0) name = 'positions';
  S.tradeDock = name;
  document.querySelectorAll('.dock-tabs button').forEach(function(b){ b.className = b.dataset.dock === name ? 'on' : ''; });
  document.querySelectorAll('.dock-pane').forEach(function(p){ p.className = 'dock-pane' + (p.id === 'dock-' + name ? ' on' : ''); });
  if(name === 'positions') renderTradePositions();
  if(name === 'news') renderTradeNews();
  if(name === 'achievements') renderTradeAchievements();
}

function setInspector(name){
  var allowed = ['order', 'book', 'ai'];
  if(allowed.indexOf(name) < 0) name = 'order';
  S.inspector = name;
  document.querySelectorAll('.inspector-tabs button').forEach(function(b){ b.className = b.dataset.pane === name ? 'on' : ''; });
  document.querySelectorAll('.inspector-pane').forEach(function(p){ p.className = 'inspector-pane' + (p.id === 'pane-' + name ? ' on' : ''); });
  if(name === 'book') renderOrderBook();
  if(name === 'ai') renderTradeAI();
}


function renderTradingGate(){
  var open = S.tradingOpen !== false;
  var p = S.preopen || {};
  var closedText = '行情、K线、资讯与 AI 分析正常可用；买入、卖出、执行决策、采纳建议已暂停';
  if(p.active){
    closedText = p.rounds_today
      ? ('AI 盘前分析已运行 ' + p.rounds_today + ' 轮' + (p.last_at ? ' · 最近 ' + clockHM(p.last_at) : '') + '；开盘后自动结合盘前计划与最新分析执行')
      : 'AI 盘前分析已启动，等待首轮结果；开盘后自动结合计划与最新分析执行';
  }
  var gate = $('marketGate');
  if(gate){
    gate.className = 'market-gate' + (open ? '' : ' closed');
    gate.innerHTML = open
      ? '<b>交易中</b><span>交易日 9:30–11:30 / 13:00–15:00，可正常下单</span>'
      : '<b>非交易时段</b><span>' + closedText + '</span>';
  }
  var buy = $('tradeBuy'), sell = $('tradeSell');
  if(buy){ buy.disabled = !open || S.tradeSellOnly; buy.title = S.tradeSellOnly ? '该标的当前资格已失效，仅可卖出' : ''; }
  if(sell) sell.disabled = !open;
  var eh = $('ordEligHint');
  if(eh){
    eh.style.display = S.tradeSellOnly ? '' : 'none';
    eh.innerText = S.tradeSellOnly ? '当前资格已失效：仅可卖出，禁止买入或加仓。' : '';
  }
  var aiGate = $('aiGate');
  if(aiGate){
    aiGate.style.display = open ? 'none' : '';
    aiGate.innerHTML = open ? '' : '<b>非交易时段</b><span>' + closedText + '</span>';
  }
  var autoRun = $('autoRunLink');
  if(autoRun){ autoRun.textContent = open ? '立即执行 →' : '非交易时段不可执行'; autoRun.style.opacity = open ? '' : '.45'; autoRun.style.pointerEvents = open ? '' : 'none'; autoRun.style.cursor = open ? 'pointer' : 'not-allowed'; autoRun.title = open ? '' : '非交易时段不可执行'; }
}

function canTrade(){ return S.tradingOpen !== false; }

function stepShares(n){
  var el = $('ordShares');
  var v = Math.max(100, (+el.value||0) + n);
  el.value = v; syncAmount();
}
function pctShares(p){
  var q = S.quotes[S.code] || {};
  var price = q.price || 0;
  if(!price) return;
  var acct = S.data ? S.data.account : {cash:0, positions:[]};
  var shares = 0;
  if(p==100 && (+$('ordShares').value||0) > 0){
    // 卖出场景：用持仓
  }
  var hold = 0;
  (acct.positions||[]).forEach(function(x){ if(x.code===S.code) hold = x.shares; });
  var isSell = hold > 0 && p===100;
  var budget = isSell ? hold*price : acct.cash*(p/100)*0.98;
  shares = Math.floor(budget/price/100)*100;
  if(shares < 100) shares = 100;
  if(isSell && hold < shares) shares = hold;
  $('ordShares').value = shares;
  syncAmount();
}
function syncAmount(){
  var q = S.quotes[S.code] || {};
  var sh = +$('ordShares').value || 0;
  var amt = sh * (q.price || 0);
  var fee = Math.max(5, amt*0.00025) + amt*0.00001 + (amt*0.001);
  $('ordAmount').innerHTML = '预计金额 <b class="num">¥' + fmt(amt,0) + '</b> · 费用约 ¥' + fmt(Math.max(5,amt*0.00025)+amt*0.00001,2);
}

async function showOrderPreview(o){
  try{
    var r = await api('/api/trade/preview', {method:'POST', body:{code:o.code, side:o.side, shares:o.shares, price:o.price||0}});
    S.pendingOrder = o;
    var ok = !!r.allowed && canTrade();
    openModal('<h4><span class="dot"></span>下单预览 · ' + (o.side==='buy'?'买入':'卖出') + ' ' + logEsc(r.name||o.code) +
      '<button class="modal-close" onclick="closeModal()">×</button></h4>' +
      '<div class="modal-body"><div class="preview-grid">' +
      '<div class="kv"><span>代码</span><b>' + logEsc(r.code||o.code) + '</b></div>' +
      '<div class="kv"><span>数量 / 价格</span><b>' + (r.shares||o.shares) + ' 股 @ ' + fmt(r.price||0,2) + '</b></div>' +
      '<div class="kv"><span>预计金额</span><b>¥' + fmt(r.amount||0,0) + '</b></div>' +
      '<div class="kv"><span>预计费用</span><b>¥' + fmt(r.fee||0,2) + '</b></div>' +
      '<div class="kv"><span>成交后现金</span><b class="' + ((r.cash_after||0)<0?'down':'') + '">¥' + fmt(r.cash_after||0,0) + '</b></div>' +
      '<div class="kv"><span>仓位变化</span><b>' + ((r.weight_before||0)*100).toFixed(1) + '% → ' + ((r.weight_after||0)*100).toFixed(1) + '%</b></div></div>' +
      (ok ? '<div class="preview-warn" style="border-color:rgba(55,226,255,.3);background:rgba(55,226,255,.05);color:var(--cyan)">预览不执行交易；确认后进入统一风控与执行。</div>'
          : '<div class="preview-warn">' + logEsc(r.reason || (canTrade()?'风控未通过':'非交易时段')) + '</div>') +
      '</div><div class="modal-actions"><button onclick="closeModal()">取消</button>' +
      '<button class="primary" onclick="confirmPreviewOrder()"' + (ok?'':' disabled') + '>确认' + (o.side==='buy'?'买入':'卖出') + '</button></div>');
  }catch(e){ modalError(e); }
}
async function confirmPreviewOrder(){
  var o = S.pendingOrder; if(!o) return;
  closeModal();
  try{
    if(o.mode === 'decision'){
      var r = await api('/api/execute', {method:'POST', body:{decisions:[o.decision]}});
      toast('执行完成，成交 ' + (r.trades||[]).length + ' 笔');
    }else{
      var q = await api('/api/trade', {method:'POST', body:{code:o.code, side:o.side, shares:o.shares}});
      toast((o.side==='buy'?'买入':'卖出') + '成功：' + q.trade.name + ' ' + q.trade.shares + '股 @' + fmt(q.trade.price,2));
    }
    S.pendingOrder = null;
    await loadData(true); await refreshAll(); await loadKline(o.code);
  }catch(e){ toast(e.message, true); }
}

async function submitTrade(side){
  if(!canTrade()){ toast('非交易时段，仅可查看行情与分析，不能下单', true); return; }
  if(!S.code){ toast('请先选择标的', true); return; }
  var sh = +$('ordShares').value || 0;
  if(sh <= 0 || sh % 100 !== 0){ toast('数量必须为100的整数倍', true); return; }
  await showOrderPreview({code:S.code, side:side, shares:sh, mode:'trade'});
}

/* ==================== 持仓 ==================== */
function renderPortfolio(){
  var d = S.data; if(!d) return;
  var acct = d.account || {positions:[]};
  var ps = acct.positions || [];
  var mv = 0, cost = 0;
  ps.forEach(function(p){ mv += (p.market_value || p.shares*(S.quotes[p.code]?S.quotes[p.code].price:p.current_price)); cost += p.shares*p.avg_cost; });
  $('pfValue').innerText = '¥' + fmt(mv,0);
  $('pfCost').innerText = '¥' + fmt(cost,0);
  var pf = mv - cost;
  $('pfProfit').innerHTML = '<span class="' + cls(pf) + '">' + (pf>=0?'+':'') + fmt(pf,0) + '</span>';
  var posPct = d.total_assets ? mv/d.total_assets*100 : 0;
  $('pfPos').innerHTML = posPct.toFixed(1) + '%<small style="font-size:11px;color:#7d8ca8"> / 目标 50-90%</small>';
  var h = '';
  ps.forEach(function(p){
    var q = S.quotes[p.code] || {};
    var price = q.price || p.current_price || p.avg_cost;
    var val = price*p.shares;
    var profit = (price - p.avg_cost)*p.shares;
    var pp = p.avg_cost ? (price-p.avg_cost)/p.avg_cost*100 : 0;
    var soMap = (S.elig && S.elig.scope && S.elig.scope.sell_only) || {};
    var sellOnly = !!soMap[p.code];
    h += '<tr><td><div>' + logEsc(p.name||q.name) + (sellOnly ? ' <span class="tag down">仅可卖出</span>' : '') + '</div><div class="code">' + logEsc(p.code) + '</div></td>' +
      '<td class="num">' + p.shares + '</td><td class="num">' + fmt(p.avg_cost,2) + '</td>' +
      '<td class="num">' + fmt(price,2) + '</td><td class="num">' + fmt(val,0) + '</td>' +
      '<td class="num ' + cls(profit) + '">' + (profit>=0?'+':'') + fmt(profit,0) + '</td>' +
      '<td><span class="chg ' + cls(pp) + '">' + pct(pp) + '</span></td>' +
      '<td><button class="btn btn-ghost mini" onclick="pickStock(\'' + p.code + '\')">' + (sellOnly ? '卖出' : '交易') + '</button></td></tr>';
  });
  $('posTable').innerHTML = h || '<tr><td colspan="8" class="hint">暂无持仓</td></tr>';
  var all = (S.trades || []);
  var th = '';
  all.slice(-30).reverse().forEach(function(t){
    th += '<tr><td>' + logEsc((t.time||'').slice(5,16).replace('T',' ')) + '</td><td>' + logEsc(t.name||t.code) + '</td>' +
      '<td class="' + (t.side==='buy'?'up':'down') + '">' + (t.side==='buy'?'买':'卖') + '</td>' +
      '<td class="num">' + t.shares + '</td><td class="num">' + fmt(t.price,2) + '</td></tr>';
  });
  $('pfTrades').innerHTML = th || '<tr><td colspan="5" class="hint">暂无</td></tr>';
  drawDonut(acct.cash||0, mv);
}

function drawDonut(cash, mv){
  var host = $('allocDonut');
  var total = cash + mv || 1;
  var segs = [{v:cash, c:'#4d8dff', n:'现金'}, {v:mv, c:'#ffc857', n:'持仓'}];
  var W = host.clientWidth || 320, H = 200, cx = W/2, cy = 96, r = 70, ir = 50;
  var svg = '<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '">';
  var a0 = -Math.PI/2;
  segs.forEach(function(s){
    var ang = s.v/total * Math.PI*2;
    var a1 = a0 + ang;
    var large = ang > Math.PI ? 1 : 0;
    var x0 = cx + Math.cos(a0)*r, y0 = cy + Math.sin(a0)*r;
    var x1 = cx + Math.cos(a1)*r, y1 = cy + Math.sin(a1)*r;
    var xi1 = cx + Math.cos(a1)*ir, yi1 = cy + Math.sin(a1)*ir;
    var xi0 = cx + Math.cos(a0)*ir, yi0 = cy + Math.sin(a0)*ir;
    if(ang > 0.001){
      svg += '<path d="M' + x0 + ' ' + y0 + ' A' + r + ' ' + r + ' 0 ' + large + ' 1 ' + x1 + ' ' + y1 +
        ' L' + xi1 + ' ' + yi1 + ' A' + ir + ' ' + ir + ' 0 ' + large + ' 0 ' + xi0 + ' ' + yi0 + ' Z" fill="' + s.c + '" opacity=".85"/>';
    }
    a0 = a1;
  });
  svg += '<text x="' + cx + '" y="' + (cy-4) + '" text-anchor="middle" fill="#7d8ca8" font-size="10">现金占比</text>';
  svg += '<text x="' + cx + '" y="' + (cy+18) + '" text-anchor="middle" fill="#e9f1ff" font-size="18" font-weight="700">' + (cash/total*100).toFixed(0) + '%</text>';
  svg += '</svg>';
  host.innerHTML = svg + '<div class="donut-legend">' +
    '<span><i style="background:#4d8dff"></i>现金 ¥' + fmtShort(cash) + '（' + (cash/total*100).toFixed(0) + '%）</span>' +
    '<span><i style="background:#ffc857"></i>持仓 ¥' + fmtShort(mv) + '（' + (mv/total*100).toFixed(0) + '%）</span></div>';
}

/* ==================== AI ==================== */
function modeName(m){ return m==='auto'?'AI自主':(m==='advise'?'AI建议':'手动'); }
function adviceHtml(raw){
  var text = String(raw === null || raw === undefined ? '' : raw).trim();
  if(!text) return '';
  var chunks = [];
  text.split(/\n+/).forEach(function(line){
    line.split(/[。；]/).forEach(function(part){
      part = part.trim();
      if(part.length > 1) chunks.push(part + '。');
    });
  });
  if(!chunks.length) chunks = [text];
  var h = '<div class="advice-rendered"><div class="advice-head"><b>AI 建议摘要</b><span>共 ' + chunks.length + ' 个要点</span></div><div class="advice-list">';
  chunks.forEach(function(s, i){
    var risk = /(风险|回撤|止损|跌破|触发|上限|invalidation|减仓)/i.test(s);
    var body = logEsc(s)
      .replace(/([+\-−]?\d[\d,]*(?:\.\d+)?%)/g, '<span class="adv-num">$1</span>')
      .replace(/(买入|加仓|增持|减仓|卖出|止损|观察|暂不纳入|维持)/g, '<span class="adv-key">$1</span>')
      .replace(/(风险|跌破|触发|上限|invalidation)/gi, '<span class="adv-riskword">$1</span>');
    h += '<div class="advice-item' + (risk ? ' risk' : '') + '">' +
      '<span class="advice-no">' + String(i + 1).padStart(2, '0') + '</span>' +
      '<div class="advice-text">' + body + '</div></div>';
  });
  return h + '</div></div>';
}
function setModeUI(m){
  S.aiTab = m;
  document.querySelectorAll('.ai-mode-tab').forEach(function(x){
    x.classList.toggle('on', x.dataset.m === m);
    x.setAttribute('aria-selected', x.dataset.m === m ? 'true' : 'false');
  });
  document.querySelectorAll('#profileModeSeg button').forEach(function(x){
    x.classList.toggle('on', x.dataset.m === m);
    x.setAttribute('aria-pressed', x.dataset.m === m ? 'true' : 'false');
  });
  $('hudMode').innerText = modeName(m);
}

function autoStateLabel(st){
  return {armed:'已启用',paused:'已暂停',stopped:'已停止',disarmed:'未授权',running:'运行中'}[st] || '未授权';
}
function renderAutoStatus(){
  var host = $('autoStatus'); if(!host) return;
  var rt = S.autopilot || {status:'disarmed'};
  var m = S.mandate || null;
  var st = rt.status || 'disarmed';
  var pnl = +rt.day_pnl || 0;
  var actions = '';
  if(!m){
    actions = '<button class="primary" onclick="openMandate()">设置授权</button>';
  }else if(st === 'armed'){
    actions = '<button onclick="pauseAuto()">暂停</button><button class="danger" onclick="stopAuto()">停止</button><button onclick="takeoverAuto()">接管</button>';
  }else if(st === 'paused'){
    actions = '<button class="primary" onclick="resumeAuto()">恢复</button><button class="danger" onclick="stopAuto()">停止</button><button onclick="takeoverAuto()">接管</button>';
  }else if(st === 'stopped' || st === 'disarmed'){
    actions = '<button class="primary" onclick="armAuto()">启用</button><button onclick="openMandate()">授权设置</button>';
  }else{
    actions = '<button class="danger" onclick="takeoverAuto()">接管</button>';
  }
  var next = rt.next_run_at ? new Date(rt.next_run_at).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit'}) : '--';
  var last = rt.last_run_at ? new Date(rt.last_run_at).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit'}) : '--';
  host.innerHTML =
    '<span class="st ' + st + '">● ' + autoStateLabel(st) + '</span>' +
    '<span class="metric">授权 <b>' + (m ? ('v' + (m.version||1)) : '未设置') + '</b></span>' +
    '<span class="metric">今日 <b>' + (rt.day_trades||0) + '</b> 笔 / <b>¥' + fmtShort(rt.day_amount||0) + '</b></span>' +
    '<span class="metric">当日盈亏 <b class="' + cls(pnl) + '">' + (pnl>=0?'+':'') + fmt(pnl,0) + '</b></span>' +
    '<span class="metric">上次 ' + last + ' · 下次 ' + next + '</span>' +
    '<span class="auto-actions">' + actions + '</span>' +
    (rt.paused_reason ? '<div class="hint" style="flex-basis:100%;margin-top:2px;color:var(--gold)">暂停原因：' + logEsc(rt.paused_reason) + '</div>' : '');
}
async function loadAutopilot(){
  try{
    var r = await api('/api/me/autopilot');
    S.autopilot = r.runtime || null; S.mandate = r.mandate || null;
    if(S.aiTab === 'auto') renderAutoStatus();
  }catch(e){}
}
async function armAuto(){
  if(!S.mandate){ openMandate(); return; }
  var ok = await uiConfirm({
    kicker:'自动交易',
    title:'启用 AI 自主？',
    body:'启用后，AI 将在授权范围内自动下单，并持续受运行状态与风控约束。',
    detail:'<span><b>授权边界</b>未设置或超出授权范围的委托不会执行</span>' +
      '<span><b>风控约束</b>现金、仓位、单票、每日额度与止损规则同时生效</span>' +
      '<span><b>随时接管</b>可暂停、恢复、停止或人工接管</span>',
    confirmText:'确认启用',
    icon:'AI'
  });
  if(!ok) return;
  try{ await api('/api/me/autopilot',{method:'POST',body:{action:'arm',confirm:true}}); await loadAutopilot(); toast('AI 自主已启用'); }
  catch(e){ modalError(e); }
}
async function pauseAuto(){
  try{ await api('/api/me/autopilot',{method:'POST',body:{action:'pause',reason:'用户手动暂停'}}); await loadAutopilot(); toast('已暂停，只停止新单，不清仓'); }
  catch(e){ modalError(e); }
}
async function resumeAuto(){
  try{ await api('/api/me/autopilot',{method:'POST',body:{action:'resume'}}); await loadAutopilot(); toast('AI 自主已恢复'); }
  catch(e){ modalError(e); }
}
async function stopAuto(){
  var ok = await uiConfirm({
    kicker:'运行控制',
    title:'停止 AI 自主？',
    body:'停止后不会自动恢复，需要重新启用才能自动交易。',
    detail:'<span><b>已有持仓</b>保留，不会因停止而自动清仓</span>' +
      '<span><b>运行状态</b>停止后所有自动委托立即失效</span>',
    confirmText:'确认停止',
    icon:'■',
    danger:true
  });
  if(!ok) return;
  try{ await api('/api/me/autopilot',{method:'POST',body:{action:'stop',reason:'用户停止'}}); await loadAutopilot(); toast('AI 自主已停止'); }
  catch(e){ modalError(e); }
}
async function takeoverAuto(){
  var ok = await uiConfirm({
    kicker:'人工接管',
    title:'立即接管 AI 自主？',
    body:'接管会立即停止 AI 自主并切回手动交易。',
    detail:'<span><b>已有持仓</b>保留，不会自动清仓</span>' +
      '<span><b>后续操作</b>所有交易由你手动确认</span>',
    confirmText:'确认接管',
    icon:'人',
    danger:true
  });
  if(!ok) return;
  try{ await api('/api/me/autopilot',{method:'POST',body:{action:'takeover'}}); await loadMe(); await loadData(true); renderAITab(true); toast('已人工接管，当前为手动交易'); }
  catch(e){ modalError(e); }
}
function openMandate(){
  api('/api/me/mandate').then(function(r){
    var m = r.mandate || r.default || {};
    var pctv = function(v){ return Math.round((+v||0)*1000)/10; };
    openModal('<h4><span class="dot"></span>AI 自主授权 <button class="modal-close" onclick="closeModal()">×</button></h4>' +
      '<div class="modal-body">授权是 AI 自主交易的硬边界，保存后需重新启用。' +
      '<div class="mandate-grid" style="margin-top:8px">' +
      '<label>最大总仓位 %<input class="input" id="mdTotal" type="number" min="1" max="100" value="' + pctv(m.max_total_weight) + '"></label>' +
      '<label>单票上限 %<input class="input" id="mdSingle" type="number" min="1" max="100" value="' + pctv(m.max_single_weight) + '"></label>' +
      '<label>最大持仓数<input class="input" id="mdPos" type="number" min="1" max="30" value="' + (m.max_positions||8) + '"></label>' +
      '<label>每日最大笔数<input class="input" id="mdTrades" type="number" min="1" max="100" value="' + (m.max_daily_trades||6) + '"></label>' +
      '<label>单笔最大金额 ¥<input class="input" id="mdOrder" type="number" min="0" value="' + (m.max_order_amount||0) + '"></label>' +
      '<label>每日最大金额 ¥<input class="input" id="mdDaily" type="number" min="0" value="' + (m.max_daily_amount||0) + '"></label>' +
      '<label>最低现金 ¥<input class="input" id="mdCash" type="number" min="0" value="' + (m.min_cash||0) + '"></label>' +
      '<label>当日亏损上限 %<input class="input" id="mdLoss" type="number" min="0.5" max="100" step="0.5" value="' + pctv(m.daily_loss_limit_pct) + '"></label>' +
      '<label>止损 %<input class="input" id="mdStop" type="number" min="0.5" max="50" step="0.5" value="' + pctv(m.stop_loss_pct) + '"></label>' +
      '<label>止盈 %<input class="input" id="mdTake" type="number" min="0.5" max="200" step="0.5" value="' + pctv(m.take_profit_pct) + '"></label>' +
      '<label>冷却分钟<input class="input" id="mdCool" type="number" min="0" value="' + (m.cooldown_minutes||0) + '"></label>' +
      '<label>执行间隔 分钟<input class="input" id="mdInterval" type="number" min="5" value="' + (m.interval_minutes||30) + '"></label>' +
      '<label class="full">股票池（逗号分隔，留空=全市场）<input class="input" id="mdUniverse" value="' + logEsc((m.universe||[]).join(',')) + '"></label>' +
      '<label>模型失败策略<select class="input" id="mdFallback"><option value="rules"' + (m.llm_fallback==='rules'?' selected':'') + '>降级规则引擎</option><option value="pause"' + (m.llm_fallback==='pause'?' selected':'') + '>立即暂停</option></select></label>' +
      '</div>' +
      '<label class="check-line"><input class="ui-check" id="mdST" type="checkbox"' + (m.exclude_st!==false?' checked':'') + '>排除 ST / *ST</label>' +
      '<label class="check-line"><input class="ui-check" id="mdResume" type="checkbox"' + (m.resume_on_restart?' checked':'') + '>服务重启后自动恢复（不推荐）</label>' +
      '<div class="preview-warn" style="margin-top:10px">卖出止损不受单票仓位限制；所有买入仍受现金、总仓位、单票和每日金额约束。</div></div>' +
      '<div class="modal-actions"><button onclick="closeModal()">取消</button><button class="primary" onclick="saveMandate()">保存授权</button></div>');
  }).catch(modalError);
}
async function saveMandate(){
  var num = function(id){ return +($(id) ? $(id).value : 0) || 0; };
  var body = {
    max_total_weight: num('mdTotal')/100, max_single_weight: num('mdSingle')/100,
    max_positions: num('mdPos'), max_daily_trades: num('mdTrades'),
    max_order_amount: num('mdOrder'), max_daily_amount: num('mdDaily'), min_cash: num('mdCash'),
    daily_loss_limit_pct: num('mdLoss')/100, stop_loss_pct: num('mdStop')/100,
    take_profit_pct: num('mdTake')/100, cooldown_minutes: num('mdCool'), interval_minutes: num('mdInterval'),
    universe: ($('mdUniverse').value||'').split(',').map(function(x){return x.trim();}).filter(Boolean),
    exclude_st: $('mdST').checked, llm_fallback: $('mdFallback').value,
    resume_on_restart: $('mdResume').checked, version: (S.mandate && S.mandate.version) || 0
  };
  try{
    await api('/api/me/mandate',{method:'PUT',body:body});
    closeModal(); await loadAutopilot(); toast('授权已保存，请重新启用 AI 自主');
  }catch(e){ modalError(e); }
}
async function setMode(m){
  if(m !== 'manual' && m !== 'advise' && m !== 'auto') return;
  if(S.mode === m){ setModeUI(m); renderAITab(false); return; }
  var body = {mode:m};
  if(m === 'auto'){
    var ok = await uiConfirm({
      kicker:'模式切换',
      title:'切换到「AI 自主」？',
      body:'AI 自主会在授权范围内自动下单，并持续受运行状态与风控约束。',
      detail:'<span><b>自动执行</b>只在授权范围内下单，不会越权</span>' +
        '<span><b>风控约束</b>现金、仓位、单票、每日额度与止损规则同时生效</span>' +
        '<span><b>运行控制</b>可随时暂停、恢复、停止或人工接管</span>',
      confirmText:'确认切换',
      icon:'AI'
    });
    if(!ok) return;
    body.confirm = true;
  }
  try{
    await api('/api/me/mode', {method:'POST', body:body});
    S.mode = m; setModeUI(m);
    await loadMe(); await loadData(true); await loadAutopilot();
    renderAITab(true);
    toast('已切换为「' + modeName(m) + '」模式');
  }catch(e){
    if(e.code === 'need_mandate'){ toast('请先设置并启用 AI 自主授权', true); openMandate(); }
    else toast(e.message, true);
  }
}

async function askAI(){
  try{
    toast('AI 正在分析行情与资讯…');
    var r = await api('/api/preview', {method:'POST', body:{}});
    var m = r.mode || S.mode;
    var d = S.aiData[m] || (S.aiData[m] = {summary:'', decisions:[], meta:''});
    d.summary = r.summary || '';
    d.decisions = r.decisions || [];
    d.meta = '市场状态：' + (r.market_state||'--') + ' · 模式：' + modeName(m) +
      (r.trading_open === false ? ' · 非交易时段（仅供分析，不可执行）' : '') +
      (r.fallback ? ' · 降级：' + r.fallback : '');
    S.lastSummary = d.summary;
    S.lastDecisions = d.decisions;
    S.lastDecisionsSource = m;
    if(r.preopen_saved && r.plan_id) S.preopenShownPlan = String(r.plan_id);
    if(m === 'advise') await loadAdvice();
    if(S.mode === m && $('aiTabContent')){
      S.aiTab = m; setModeUI(m); renderAITab(false);
    }else if($('aiTabContent')){
      renderAITab(false);
    }
    renderTradeAI();
    toast('已生成 ' + (r.decisions||[]).length + ' 条决策' + (r.preopen_saved ? '，已存为盘前计划' : ''));
  }catch(e){ toast(e.message, true); }
}

async function runAuto(){
  if(!canTrade()){ toast('非交易时段，仅可查看行情与分析，不能执行 AI 自主交易', true); return; }
  try{
    toast('AI 正在决策并下单…');
    var r = await api('/api/me/run-auto', {method:'POST', body:{}});
    toast(r.summary || '执行完成');
    var d = S.aiData.auto;
    d.summary = r.summary || 'AI 自主执行完成';
    d.decisions = [];
    d.meta = 'AI 自主执行 · ' + new Date().toLocaleTimeString('zh-CN', {hour:'2-digit', minute:'2-digit'});
    S.lastSummary = d.summary;
    S.lastDecisions = d.decisions;
    S.lastDecisionsSource = 'auto';
    await refreshAll();
    try{ await loadAutopilot(); }catch(e){}
    if(S.aiTab === 'auto') renderAITab(false);
  }catch(e){ toast(e.message, true); }
}

function decisionText(d){
  var reason = String(d.reason || '').trim();
  var ai = String(d.llm_reason || '').trim();
  var risk = String(d.risks || '').trim();
  var invalid = String(d.invalidation || '').trim();
  var extra = ai;
  var mr = ai.match(/\|\s*风险\s*[:：]\s*([\s\S]*?)(?=\|\s*失效\s*[:：]|$)/);
  var mi = ai.match(/\|\s*失效\s*[:：]\s*([\s\S]*)$/);
  if(mr){
    if(!risk) risk = mr[1].trim();
    extra = ai.slice(0, mr.index).trim();
  }
  if(mi){
    if(!invalid) invalid = mi[1].trim();
    extra = extra.replace(/\|\s*失效\s*[:：][\s\S]*$/, '').trim();
  }
  // 旧数据把 thesis 同时写进 reason 和 llm_reason；去掉重复，只保留真正不同的 AI 补充。
  if(reason && extra.indexOf(reason) === 0) extra = extra.slice(reason.length).trim();
  if(reason && extra.replace(/\s+/g, '') === reason.replace(/\s+/g, '')) extra = '';
  return {reason: reason, extra: extra, risk: risk, invalid: invalid};
}

function decisionsHtml(ds){
  if(!ds || !ds.length) return '<div class="hint">当前无操作建议（可能已满仓或行情不适合）。</div>';
  var h = '';
  ds.forEach(function(d, i){
    var f = decisionText(d);
    h += '<div class="decision"><div class="head">' +
      '<span class="tag ' + (d.action==='buy'?'up':'down') + '">' + (d.action==='buy'?'买入':'卖出') + '</span>' +
      '<b>' + logEsc(d.name||d.code) + '</b><span class="muted">' + logEsc(d.code) + '</span>' +
      '<span class="conf">信心 ' + Math.round((d.confidence||0.6)*100) + '%</span></div>' +
      '<div class="dsec"><span class="lb">决策依据</span><div class="reason">' + logEsc(f.reason || '—') + '</div></div>' +
      (f.extra ? '<div class="dsec"><span class="lb ai">AI 补充</span><div class="reason">' + logEsc(f.extra) + '</div></div>' : '') +
      (f.risk ? '<div class="dsec"><span class="lb risk">风险</span><div class="risk">' + logEsc(f.risk) + '</div></div>' : '') +
      (f.invalid ? '<div class="dsec"><span class="lb invalid">失效条件</span><div class="invalid">' + logEsc(f.invalid) + '</div></div>' : '') +
      '<div class="hint" style="margin-top:7px">' + d.shares + ' 股 @ ' + fmt(d.price||0,2) + '</div>' +
      '<div class="act"><button class="btn btn-primary" onclick="execOne(' + i + ')"' +
      (canTrade() ? '' : ' disabled title="非交易时段不可执行"') + '>执行</button>' +
      '<button class="btn btn-ghost" onclick="this.closest(\'.decision\').style.opacity=.4">忽略</button></div></div>';
  });
  return h;
}

function adviceListHtml(list){
  if(!list || !list.length) return '<div class="hint" style="padding:16px 0;text-align:center">暂无待处理建议。点击「重新生成」让 AI 分析行情。</div>';
  var h = '';
  list.forEach(function(a){
    var left = '待确认';
    if(a.expires_at){
      var ms = new Date(a.expires_at).getTime() - Date.now();
      if(ms > 0) left = Math.max(1, Math.ceil(ms/60000)) + ' 分钟';
      else left = '已过期';
    }
    var hist = a.eligibility === 'historical_only';
    h += '<div class="advice-line" ' + (hist ? '' : 'onclick="openAdvicePreview(' + a.id + ')"') + '>' +
      '<span class="tag ' + (a.action==='buy'?'up':'down') + '">' + (a.action==='buy'?'买':'卖') + '</span>' +
      '<span class="main"><b>' + logEsc(a.name||a.code) + '</b><span class="muted">' + logEsc(a.code) + '</span> · ' + logEsc(a.thesis||'') + '</span>' +
      '<span class="meta">' + (hist ? '<span class="tag down">历史·不可交易</span> ' : '') + '<span class="conf">' + Math.round((a.confidence||0.6)*100) + '%</span> · ' + (a.shares||0) + '股 · ' + left + '</span></div>';
  });
  return h;
}

function tracesHtml(list, mode){
  var arr = (list || []).filter(function(t){ return String(t.mode || '') === mode; });
  if(!arr.length) return '<div class="hint">该模式暂无 AI 调用记录。</div>';
  var h = '';
  arr.forEach(function(t){
    var who = t.model || (t.fallback ? '降级·规则引擎' : ((t.rounds||0) > 0 ? '大模型' : '规则引擎'));
    var when = traceTime(t);
    h += '<div class="trace"><b>' + logEsc(when) + ' · ' + logEsc(modeName(t.mode)) + '</b> · ' + logEsc(who) +
      '<br>轮次 ' + (t.rounds||0) + ' · 工具 ' + ((t.tool_calls||[]).length) + ' · 耗时 ' + (t.latency_ms||0) + 'ms' +
      ' · 输出 ' + (t.out_tokens||0) + ' tokens' +
      (t.fallback ? '<br><span style="color:#ffb3c0">降级：' + logEsc(t.fallback) + '</span>' : '') +
      (t.summary ? '<br>' + logEsc(t.summary) : '') + '</div>';
  });
  return h;
}

// 三个决策模式各自一页：AI 建议 + 决策流水均按模式隔离。
function renderAITab(resetScroll){
  var host = $('aiTabContent'); if(!host) return;
  var tab = S.aiTab || S.mode || 'auto';
  var gate = '';
  var left = '';
  if(tab === 'auto'){
    gate = '<div class="market-gate" id="aiGate" style="display:none"></div>';
    left = '<div class="card">' +
      '<h3><span class="dot"></span>AI 建议 <span class="more" id="autoRunLink" onclick="runAuto()">立即执行 →</span> <span class="more" onclick="askAI()">重新生成 →</span></h3>' +
      '<div id="autoStatus" class="auto-status"></div>' +
      '<div class="ai-advice-box"><div id="aiTabSummary" class="hint"></div></div><div id="aiTabDecisions"></div></div>';
  }else if(tab === 'advise'){
    var st = S.adviceStats || {};
    left = '<div class="card"><h3><span class="dot"></span>AI 建议 <span class="more">' + (S.advices||[]).length + ' 条待处理</span> <span class="more" onclick="askAI()">重新生成 →</span></h3>' +
      '<div class="advice-toolbar"><span class="pill">待确认 ' + (st.pending||0) + '</span><span class="pill">今日生成 ' + (st.today||0) + '</span>' +
      '<span class="pill">采纳率 ' + (st.accept_rate===undefined?'--':Math.round((st.accept_rate||0)*100)+'%') + '</span>' +
      '<span style="margin-left:auto">点击任意建议查看预览与风险</span></div>' +
      '<div class="ai-advice-box"><div id="aiTabAdvice"></div></div></div>';
  }else{
    left = '<div class="card"><h3><span class="dot"></span>AI 建议 <span class="more" onclick="askAI()">生成参考建议 →</span></h3>' +
      '<div class="ai-advice-box"><div id="aiTabSummary" class="hint"></div></div><div id="aiTabDecisions"></div></div>';
  }
  var right = '<div class="card"><h3><span class="dot"></span>决策流水 <span class="more" onclick="loadTraces()">刷新 →</span></h3>' +
    '<div id="aiTabTraces"></div></div>';
  host.innerHTML = gate + '<div class="ai-tab-cols">' + left + right + '</div>';
  if(tab === 'advise'){
    $('aiTabAdvice').innerHTML = adviceListHtml(S.advices);
  }else{
    var d = S.aiData[tab] || {summary:'', decisions:[], meta:''};
    var hasData = !!(d.summary || (d.decisions && d.decisions.length));
    if(tab === 'manual' && !hasData){
      $('aiTabSummary').innerHTML = '<div class="hint" style="padding:12px 0">手动交易模式下 AI 不主动干预。点击「生成参考建议」可获取一份仅供查看的分析。</div>';
      $('aiTabDecisions').innerHTML = '';
    }else{
      $('aiTabSummary').innerHTML = (d.summary ? adviceHtml(d.summary) : '<span class="hint">暂无分析摘要。</span>') +
        (d.meta ? '<div class="hint" style="margin-top:6px">' + d.meta + '</div>' : '');
      $('aiTabDecisions').innerHTML = decisionsHtml(d.decisions || []);
    }
    window.__decisions = d.decisions || [];
    S.lastDecisions = d.decisions || [];
    S.lastDecisionsSource = tab;
    try{ renderTradeAI(); }catch(e){}
  }
  $('aiTabTraces').innerHTML = tracesHtml(S.traces, tab);
  if(tab === 'auto') renderAutoStatus();
  if($('aiGate')) renderTradingGate();
  if(resetScroll && $('main')) $('main').scrollTop = 0;
}

async function execOne(i){
  if(!canTrade()){ toast('非交易时段，仅可查看行情与分析，不能执行决策', true); return; }
  if(S.aiTab !== 'manual'){ toast(S.aiTab==='advise'?'请点击建议查看预览并确认':'请使用「立即执行」由 AI 自主执行', true); return; }
  var ds = window.__decisions || [];
  var d = ds[i]; if(!d) return;
  await showOrderPreview({code:d.code, side:d.action, shares:d.shares, price:d.price, mode:'decision', decision:d});
}

async function loadAdvice(){
  try{
    var r = await api('/api/advice');
    S.advices = r.advices || [];
    S.adviceStats = r.stats || null;
    if(S.aiTab === 'advise') renderAITab(false);
  }catch(e){}
}

async function openAdvicePreview(id){
  try{
    var r = await api('/api/advice', {method:'POST', body:{id:id, action:'preview'}});
    var a = r.advice || {};
    var im = r.impact || {};
    var warn = (r.warnings||[]).map(function(w){ return '<div class="preview-warn">' + logEsc(w) + '</div>'; }).join('');
    var exp = a.expires_at ? new Date(a.expires_at).toLocaleString('zh-CN') : '--';
    openModal('<h4><span class="dot"></span>建议预览 · ' + (a.action==='buy'?'买入':'卖出') + ' ' + logEsc(a.name||a.code) +
      '<button class="modal-close" onclick="closeModal()">×</button></h4>' +
      '<div class="modal-body"><div class="preview-grid">' +
      '<div class="kv"><span>代码</span><b>' + logEsc(a.code||'') + '</b></div>' +
      '<div class="kv"><span>数量 / 价格</span><b>' + (a.shares||0) + ' 股 @ ' + fmt(a.price||im.price||0,2) + '</b></div>' +
      '<div class="kv"><span>预计金额</span><b>¥' + fmt(im.amount||0,0) + '</b></div>' +
      '<div class="kv"><span>预计费用</span><b>¥' + fmt(im.fee||0,2) + '</b></div>' +
      '<div class="kv"><span>成交后现金</span><b class="' + ((im.cash_after||0)<0?'down':'') + '">¥' + fmt(im.cash_after||0,0) + '</b></div>' +
      '<div class="kv"><span>仓位变化</span><b>' + ((im.weight_before||0)*100).toFixed(1) + '% → ' + ((im.weight_after||0)*100).toFixed(1) + '%</b></div>' +
      '<div class="kv"><span>信心</span><b>' + Math.round((a.confidence||0.6)*100) + '%</b></div>' +
      '<div class="kv"><span>有效期至</span><b style="font-size:10px">' + exp + '</b></div></div>' +
      '<div style="margin-top:8px"><b style="color:var(--text)">依据</b><br>' + logEsc(a.thesis||'—') + '</div>' +
      (a.risks ? '<div style="margin-top:6px"><b style="color:var(--gold)">风险</b><br>' + logEsc(a.risks) + '</div>' : '') +
      (a.invalidation ? '<div style="margin-top:6px"><b style="color:var(--dim)">失效条件</b><br>' + logEsc(a.invalidation) + '</div>' : '') +
      warn + '<div class="preview-warn" style="border-color:rgba(55,226,255,.3);background:rgba(55,226,255,.05);color:var(--cyan)">预览不执行任何交易；确认后才进入统一执行与二次风控。</div></div>' +
      '<div class="modal-actions"><button onclick="rejectAdvice(' + id + ');closeModal()">忽略</button><button onclick="closeModal()">取消</button>' +
      '<button class="primary" onclick="confirmAdvice(' + id + ')"' + (canTrade()?'':' disabled title="非交易时段不可执行"') + '>确认采纳并成交</button></div>');
  }catch(e){ modalError(e); }
}
async function confirmAdvice(id){
  if(!canTrade()){ toast('非交易时段，不能采纳交易建议', true); return; }
  try{
    var r = await api('/api/advice', {method:'POST', body:{id:id, action:'accept'}});
    closeModal();
    toast('已采纳并成交 ' + (r.trades||[]).length + ' 笔');
    await loadData(true); await refreshAll();
  }catch(e){ modalError(e); }
}
function acceptAdvice(id){ return openAdvicePreview(id); }
async function rejectAdvice(id){
  try{ await api('/api/advice', {method:'POST', body:{id:id, action:'reject'}}); loadAdvice(); }catch(e){ toast(e.message,true); }
}

/* ==================== 日志 ==================== */
var LOG_LABEL = {llm_auth:'模型鉴权',llm_session:'会话路由',llm_rate:'限流配额',llm_network:'网络超时',
  llm_format:'输出格式',llm_other:'模型其他',data:'数据同步',trade:'交易执行',system:'系统异常'};
var LOG_CLASS = {llm_auth:'auth',llm_session:'session',llm_rate:'rate',llm_network:'network',
  llm_format:'format',llm_other:'other',data:'data',trade:'trade',system:'other'};
function logEsc(s){
  return String(s === null || s === undefined ? '' : s).replace(/[&<>"']/g, function(c){
    return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];
  });
}
function logTime(s){
  s = String(s || '').replace('T', ' ');
  return s.length > 19 ? s.slice(0, 19) : s;
}
function traceTime(t){
  var raw = String((t && t.created_at) || '').replace('T', ' ');
  var m = raw.match(/(\d{4}-\d{2}-\d{2})\s+(\d{2}:\d{2}:\d{2})/);
  if(m) return m[1] + ' ' + m[2];
  return String((t && t.date) || '');
}
async function loadLogs(cat){
  if(cat !== undefined) S.logCat = cat;
  var q = '/api/logs?limit=200';
  if(S.logCat) q += '&category=' + encodeURIComponent(S.logCat);
  if(S.logAll) q += '&scope=all';
  try{
    var r = await api(q);
    S.logData = r;
    var s = r.stats || {}, total = r.total || 0;
    var other = total - (s.llm_session||0) - (s.llm_auth||0);
    if(other < 0) other = 0;
    $('logStats').innerHTML =
      '<div class="card log-kpi"><div class="hint">失败总数</div><div class="v">' + total + '</div></div>' +
      '<div class="card log-kpi"><div class="hint">会话路由</div><div class="v" style="color:#ffc46b">' + (s.llm_session||0) + '</div></div>' +
      '<div class="card log-kpi"><div class="hint">模型鉴权</div><div class="v" style="color:#ff6b85">' + (s.llm_auth||0) + '</div></div>' +
      '<div class="card log-kpi"><div class="hint">其他异常</div><div class="v" style="color:#9fb3cc">' + other + '</div></div>';
    var cats = '<button class="' + (S.logCat===''?'on':'') + '" onclick="loadLogs(\'\')">全部 ' + total + '</button>';
    (r.categories||[]).forEach(function(c){
      if(!c.count) return;
      cats += '<button class="' + (S.logCat===c.key?'on':'') + '" onclick="loadLogs(\'' + c.key + '\')">' +
        logEsc(c.label) + ' ' + c.count + '</button>';
    });
    $('logCats').innerHTML = cats;
    var isAdmin = S.me && S.me.user && S.me.user.role === 'admin';
    $('logScopeWrap').style.display = isAdmin ? 'block' : 'none';
    $('logScope').innerText = '范围：' + (S.logAll ? '全部玩家' : '仅我的');
    var h = '';
    (r.logs||[]).forEach(function(x){
      var cls = LOG_CLASS[x.category] || 'other';
      var label = LOG_LABEL[x.category] || x.category;
      var msg = logEsc(x.message);
      h += '<div class="log-row ' + cls + '">' +
        '<div class="log-head"><span class="log-cat">' + logEsc(label) + '</span>' +
        '<span class="log-src">' + logEsc(x.source) + ' · 用户' + x.user_id + '</span>' +
        '<span class="log-time">' + logEsc(logTime(x.created_at)) + '</span></div>' +
        '<div class="log-msg">' + msg + '</div>' +
        (x.detail && x.detail !== x.message ? '<details><summary>原始报文</summary><pre>' + logEsc(x.detail) + '</pre></details>' : '') +
        '</div>';
    });
    $('logList').innerHTML = h || '<div class="log-empty">暂无该类失败记录</div>';
  }catch(e){ toast(e.message, true); }
}
function toggleLogScope(){
  S.logAll = !S.logAll;
  loadLogs();
}

async function loadTraces(){
  try{
    var list = await api('/api/trace');
    S.traces = list || [];
    if($('aiTabContent')) renderAITab(false);
  }catch(e){}
}

async function saveLLM(){
  try{
    var entered = $('llmKey').value.trim();
    var r = await api('/api/me/llm', {method:'POST', body:{
      enabled: true, provider: $('llmProvider').value, base_url: $('llmBase').value.trim(),
      api_key: entered, model_deep: $('llmModel').value.trim(),
      model_light: $('llmModel').value.trim(), daily_budget: +$('llmBudget').value || 1,
      web_search: $('llmWeb').checked
    }});
    $('llmKey').value = '';
    $('llmKey').placeholder = r.has_key ? '*'.repeat(64) : 'sk-...';
    if(S.me && S.me.llm) S.me.llm.has_key = !!r.has_key;
    $('llmStatus').innerText = '已保存并即时生效';
    toast('模型配置已生效');
  }catch(e){ toast(e.message, true); }
}

/* ==================== 数据与来源 ==================== */
function srcCat(id){
  var cats = (S.sourceCatalog && S.sourceCatalog.categories) || [];
  for(var i=0;i<cats.length;i++){ if(cats[i].id===id) return cats[i]; }
  return null;
}
function srcUserStatus(s){
  if(!s || s.published===false) return '已下架';
  if(s.status==='unconfigured' || s.health==='unconfigured') return '未配置';
  if(s.health==='ok') return '正常';
  if(s.health==='degraded') return '延迟';
  if(s.health==='error') return '异常';
  return '可用';
}
function srcQuoteName(src){
  var m={tencent:'腾讯行情',sina:'新浪行情',sohu:'搜狐行情',eastmoney:'东方财富行情',
    'eastmoney-news':'东方财富资讯','sina-news':'新浪财经','search-builtin':'内置检索'};
  var k=String(src||'').split(',')[0];
  return m[k]||k||'平台统一';
}
function srcSourceRows(cat, checkbox){
  var rows = (cat && cat.sources) || [];
  if(!rows.length) return '<div class="hint">暂无已发布来源</div>';
  return rows.map(function(s){
    var box = checkbox ? '<input class="ui-check" type="checkbox" data-src-cat="'+logEsc(cat.id)+'" data-src-id="'+logEsc(s.id)+'"'+(s.selected?' checked':'')+'>' : '';
    return '<label class="src-user-item">'+box+'<span class="nm">'+logEsc(s.name)+'</span><span class="st">'+logEsc(srcUserStatus(s))+'</span></label>';
  }).join('');
}
function srcCatBlock(id, title, sub, checkbox){
  var cat = srcCat(id);
  if(!cat) return '';
  return '<div class="src-user-card"><h4><span class="dot"></span>'+logEsc(title)+'</h4><div class="sub">'+logEsc(sub)+'</div><div class="src-user-list">'+srcSourceRows(cat, checkbox)+'</div></div>';
}
async function loadUserSources(){
  try{
    var r = await Promise.all([api('/api/sources/catalog'), api('/api/sources/usage')]);
    S.sourceCatalog = r[0]; S.sourceUsage = r[1];
    var host = $('srcUserCards'); if(!host) return;
    var market = srcCat('market');
    var usage = S.sourceUsage || {};
    var usageRows = (usage.items||[]).map(function(x){return '<div class="src-usage-line"><span>'+logEsc(x.name||x.source_id)+'</span><b>'+fmt(x.calls||0,0)+' 次</b></div>'}).join('');
    var html = '';
    html += '<div class="src-user-card"><h4><span class="dot"></span>行情与基础数据</h4><div class="sub">平台统一行情、日 K、交易日历与公司行为，只读展示，不能切换。</div><div class="src-user-list">'+(market&&market.sources||[]).map(function(s){return '<div class="src-user-item"><span class="nm">'+logEsc(s.name)+'</span><span class="st">已启用</span></div>'}).join('')+'</div><div class="src-lock-note" style="margin-top:8px"><span>🔒</span><span>'+logEsc((S.sourceCatalog.fairness||{}).note||'平台统一口径')+'</span></div></div>';
    html += srcCatBlock('news','资讯来源','选择你希望优先使用的资讯来源；平台会保留备用源。', true);
    html += srcCatBlock('search','检索来源','选择 AI 联网检索的优先来源；仅显示管理端已发布项。', true);
    var llm = srcCat('llm'), notify = srcCat('notify');
    html += '<div class="src-user-card"><h4><span class="dot"></span>服务通道</h4><div class="sub">AI 模型与通知渠道不属于财经数据来源，由平台统一配置；个人模型在「AI 模型」中维护。</div><div class="src-user-list">'+(llm&&llm.sources||[]).map(function(s){return '<div class="src-user-item"><span class="nm">'+logEsc(s.name)+'</span><span class="st">'+logEsc(srcUserStatus(s))+'</span></div>'}).join('')+(notify&&notify.sources||[]).map(function(s){return '<div class="src-user-item"><span class="nm">'+logEsc(s.name)+'</span><span class="st">平台统一</span></div>'}).join('')+'</div><button class="btn btn-ghost" style="margin-top:8px" onclick="setSettingTab(\'llm\')">前往 AI 模型 →</button></div>';
    html += '<div class="src-user-card"><h4><span class="dot"></span>我的用量</h4><div class="src-usage-total"><span>今日调用</span><b>'+fmt(usage.calls||0,0)+'</b></div><div class="src-user-list">'+(usageRows||'<div class="hint">今天暂无用量记录</div>')+'</div><div class="sub" style="margin-top:8px">失败 '+fmt(usage.failures||0,0)+' 次 · 成本 $'+fmt(usage.cost||0,4)+'</div></div>';
    host.innerHTML = html;
    if($('srcUserUpdated')) $('srcUserUpdated').innerText = '更新于 ' + (S.sourceCatalog.generated_at || '--');
  }catch(e){ var host2=$('srcUserCards'); if(host2) host2.innerHTML='<div class="hint" style="color:#ff9ba5">'+logEsc(e.message)+'</div>'; }
}
async function saveSourcePrefs(){
  try{
    var cats = ['news','search'];
    for(var i=0;i<cats.length;i++){
      var cat = cats[i];
      var boxes = document.querySelectorAll('input[data-src-cat="'+cat+'"]');
      var ids = [];
      boxes.forEach(function(b){ if(b.checked) ids.push(b.getAttribute('data-src-id')); });
      if(!ids.length){ toast('「'+cat+'」至少选择一个来源，或点恢复默认', true); return; }
      await api('/api/sources/preferences', {method:'PUT', body:{category:cat, source_ids:ids}});
    }
    await loadUserSources();
    await loadAISourceStrip();
    toast('来源选择已保存');
  }catch(e){ toast(e.message, true); }
}
async function resetSourcePrefs(){
  if(!confirm('恢复平台默认来源？你的个人资讯/检索选择将被清除。')) return;
  try{
    await api('/api/sources/preferences', {method:'PUT', body:{category:'news', source_ids:[]}});
    await api('/api/sources/preferences', {method:'PUT', body:{category:'search', source_ids:[]}});
    await loadUserSources(); await loadAISourceStrip(); toast('已恢复平台默认来源');
  }catch(e){ toast(e.message, true); }
}
function srcSelectedNames(catId){
  var cat = srcCat(catId); if(!cat) return '平台默认';
  var names = (cat.sources||[]).filter(function(s){return s.selected}).map(function(s){return s.name});
  return names.length ? names.join(' / ') : '平台默认';
}
async function loadAISourceStrip(){
  var host = $('aiSourceStrip'); if(!host) return;
  try{
    if(!S.sourceCatalog) S.sourceCatalog = await api('/api/sources/catalog');
    var q = S.sourceCatalog.last_quote || {};
    var quote = q.source ? srcQuoteName(q.source) : '平台统一';
    var qstate = q.source ? (q.mixed ? '多源混合' : '实时') : '待调用';
    var llm = srcCat('llm'); var model = (llm&&llm.sources&&llm.sources[0])||null;
    var personal = !!(S.me && S.me.llm && S.me.llm.enabled && S.me.llm.has_key);
    var platform = S.sourceCatalog.llm_platform || {};
    var modelLabel, modelState;
    if(personal){
      modelLabel = '我的大模型'; modelState = '个人配置';
    }else if(platform.configured){
      modelLabel = platform.model || '平台默认大模型'; modelState = '已配置';
    }else{
      modelLabel = '规则引擎'; modelState = '未配置大模型';
    }
    host.innerHTML = '<span class="src-chip"><i>行情</i><b>'+logEsc(quote)+'</b><em>'+logEsc(qstate)+'</em></span>'+
      '<span class="src-chip"><i>资讯</i><b>'+logEsc(srcSelectedNames('news'))+'</b></span>'+
      '<span class="src-chip"><i>检索</i><b>'+logEsc(srcSelectedNames('search'))+'</b></span>'+
      '<span class="src-chip"><i>模型</i><b>'+logEsc(modelLabel)+'</b><em>'+logEsc(modelState)+'</em></span>';
  }catch(e){ host.innerHTML='<span>数据来源状态暂不可用</span>'; }
}

/* ==================== 资讯 ==================== */
function renderNews(){
  var items = S.news || [];
  var host = $('newsList'); if(!host) return;
  if(!items.length){
    host.innerHTML = '<div class="news-empty">暂无可用资讯，点击右上「刷新」重试。</div>';
    return;
  }
  var h = '';
  items.forEach(function(n){
    var title = logEsc(n.title || '（无标题）');
    var time = logEsc(n.time || '');
    var src = logEsc(n.source || srcQuoteName(S.newsSource) || '资讯');
    var inner = '<div class="nt">' + title + '</div><div class="meta"><b>' + src + '</b>' + (time ? '<span>' + time + '</span>' : '') + '</div>';
    h += n.url
      ? '<a class="news-item" href="' + logEsc(n.url) + '" target="_blank" rel="noopener noreferrer">' + inner + '</a>'
      : '<div class="news-item">' + inner + '</div>';
  });
  host.innerHTML = h;
}

async function loadNews(force){
  var stamp = $('newsMeta');
  try{
    var r = await api('/api/news');
    S.news = r.items || [];
    S.newsSource = r.source || '';
    S.newsPreferred = r.preferred || '';
    if(stamp) stamp.innerText = (r.source ? ('来源：' + (srcQuoteName(r.source) || r.source)) : '暂无来源') + ' · ' + new Date().toLocaleTimeString('zh-CN');
    var chips = $('newsSourceChips');
    if(chips){
      if(!S.sourceCatalog) S.sourceCatalog = await api('/api/sources/catalog');
      var cat = srcCat('news');
      var rows = (cat && cat.sources) || [];
      chips.innerHTML = rows.map(function(s){
        return '<span class="src-chip"><i>' + (s.selected ? '优先' : '备用') + '</i><b>' + logEsc(s.name) + '</b><em>' + logEsc(srcUserStatus(s)) + '</em></span>';
      }).join('') || '<span>未配置资讯来源</span>';
    }
    renderNews();
    try{ renderTradeNews(); }catch(e){}
  }catch(e){
    if(stamp) stamp.innerText = '加载失败';
    var host = $('newsList'); if(host) host.innerHTML = '<div class="news-empty">' + logEsc(e.message) + '</div>';
  }
}

/* ==================== 每日任务与段位 ==================== */
function tierIconOf(key){
  var icons = {bronze:'🥉',silver:'🥈',gold:'🥇',platinum:'💎',diamond:'👑'};
  return icons[key] || '🥉';
}

function renderTaskChip(){
  var t = S.tasks; if(!t) return;
  var chip = document.querySelector('.task-chip'); if(!chip) return;
  var done = t.done || 0, total = t.total || 5;
  var firstUndone = (t.tasks || []).filter(function(x){ return !x.done; })[0];
  var b = chip.querySelector('b'), small = chip.querySelector('small'), bar = chip.querySelector('.tp i');
  if(b) b.innerText = '今日任务 ' + done + '/' + total;
  if(small) small.innerText = firstUndone ? firstUndone.title : '今日任务已全部完成';
  if(bar) bar.style.width = Math.round(done/total*100) + '%';
}

function openTasksModal(){
  var t = S.tasks || {tasks:[],done:0,total:5,xp:0,tier:{}};
  var tg = t.tier || {};
  var h = '<h4><span class="dot"></span>今日任务<button class="modal-close" onclick="closeModal()">×</button></h4><div class="modal-body">' +
    '<div class="hint" style="margin-bottom:12px">' + (tg.name || '青铜交易员') + ' · 累计 ' + (t.xp||0) + ' XP' +
    (tg.next_name ? ('（距' + tg.next_name + '还需 ' + (tg.xp_to_next||0) + ' XP）') : '（已达最高段位）') + '</div>';
  (t.tasks || []).forEach(function(x){
    h += '<div class="task-row ' + (x.done?'done':'') + '"><div class="tk">' + (x.done?'✓':'○') + '</div>' +
      '<div class="tb"><b>' + logEsc(x.title) + '</b><small>' + logEsc(x.desc) + '</small></div>' +
      '<div class="xp">+' + x.xp + ' XP</div></div>';
  });
  h += '<div class="hint">任务每日 00:00 重置；XP 累计决定段位，不影响交易权限与排名。</div></div>' +
    '<div class="modal-actions"><button onclick="closeModal()">关闭</button><button class="primary" onclick="closeModal();go(\'rank\')">查看天梯</button></div>';
  openModal(h);
}

async function loadTasks(){
  try{
    S.tasks = await api('/api/me/tasks');
    renderTaskChip();
    if(typeof updateTier === 'function') updateTier();
  }catch(e){}
}

async function markRankViewed(){
  try{
    S.tasks = await api('/api/me/tasks', {method:'POST', body:{action:'view_rank'}});
    renderTaskChip(); updateTier();
  }catch(e){}
}

/* ==================== 天梯 ==================== */
async function loadRank(){
  try{
    var r = await api('/api/rank');
    S.myRank = r.mine;
    $('rankDate').innerText = r.date ? (r.date + ' 榜单') : '等待首次结算';
    if(r.mine){
      $('myRankNo').innerText = '#' + r.mine.rank;
      $('myRankMeta').innerHTML = '今日收益 <b class="' + cls(r.mine.day_return) + '">' + pct(r.mine.day_return) + '</b> · 总资产 ¥' + fmt(r.mine.equity,0) +
        '<br>成交 ' + r.mine.trades_count + ' 笔' + (r.mine.abnormal ? ' · <span style="color:#ffb3c0">异常收益标记</span>' : '');
    }else{
      $('myRankNo').innerText = '--';
      $('myRankMeta').innerHTML = '今日尚未结算，15:05 后生成排名<br>上榜条件：资产 ≥ ¥' + fmt((r.min_equity||0),0);
    }
    var rows = r.rows || [];
    var podCols = Math.max(1, Math.min(3, rows.length));
    $('podium').style.gridTemplateColumns = 'repeat(' + podCols + ',1fr)';
    var pod = '';
    var medals = ['🥇','🥈','🥉'];
    rows.slice(0,3).forEach(function(x, i){
      pod += '<div class="pod ' + (i===0?'first':'') + '"><div class="medal">' + medals[i] + '</div>' +
        '<div class="nm">' + logEsc(x.nickname||('玩家'+x.user_id)) + (x.user_id===S.me.user.id?' <span class="tag">我</span>':'') + '</div>' +
        '<div class="ret ' + cls(x.day_return) + '">' + pct(x.day_return) + '</div>' +
        '<div class="eq">¥' + fmtShort(x.equity) + ' · ' + x.trades_count + ' 笔</div></div>';
    });
    $('podium').innerHTML = pod || '<div class="hint" style="grid-column:1/-1;text-align:center;padding:20px">今日尚无上榜玩家，15:05 结算后生成榜单</div>';
    var th = '';
    rows.forEach(function(x){
      th += '<tr><td>' + (x.rank<=3 ? medals[x.rank-1] : x.rank) + '</td>' +
        '<td>' + logEsc(x.nickname||('玩家'+x.user_id)) + (x.user_id===S.me.user.id?' <span class="tag">我</span>':'') + '</td>' +
        '<td class="num">¥' + fmt(x.equity,0) + '</td>' +
        '<td><span class="chg ' + cls(x.day_return) + '">' + pct(x.day_return) + '</span></td>' +
        '<td class="num">' + x.trades_count + '</td></tr>';
    });
    $('rankTable').innerHTML = th || '<tr><td colspan="5" class="hint">暂无上榜数据</td></tr>';
    // 历史
    var hist = r.history || [];
    var bh = '';
    var maxR = 1;
    hist.forEach(function(h){ if(h.rank > maxR) maxR = h.rank; });
    hist.slice(-14).forEach(function(h){
      var hgt = Math.max(6, 100 - (h.rank-1)/Math.max(1,maxR-1)*80);
      bh += '<i style="height:' + hgt + '%" title="' + logEsc(h.date) + ' 第' + h.rank + '名"></i>';
    });
    $('rankBars').innerHTML = bh;
  }catch(e){}
}

/* ==================== 设置 ==================== */
function pickRisk(r, silent){
  S.risk = r;
  document.querySelectorAll('#riskSeg button').forEach(function(b){ b.className = (b.dataset.r===r?'on':''); });
}
function pickAvatar(a){
  var opts = document.querySelectorAll('#stAvatars .avatar-opt');
  var chosen = null;
  opts.forEach(function(x){
    var on = x.dataset.a === a;
    x.className = 'avatar-opt' + (on ? ' on' : '');
    if(on) chosen = x;
  });
  if(!chosen && opts.length){
    chosen = document.querySelector('#stAvatars .avatar-opt[data-a="a1"]') || opts[0];
    chosen.className = 'avatar-opt on';
  }
  S.avatarPick = chosen ? chosen.dataset.a : (a || 'a1');
}
document.querySelectorAll('#stAvatars .avatar-opt').forEach(function(el){
  el.onclick = function(){ pickAvatar(el.dataset.a); };
});
async function saveProfile(){
  try{
    var pick = document.querySelector('#stAvatars .on');
    if(!pick && S.avatarPick) pick = document.querySelector('#stAvatars .avatar-opt[data-a="' + S.avatarPick + '"]');
    var avatar = pick ? pick.dataset.a : (S.avatarPick || 'a1');
    await api('/api/me', {method:'POST', body:{nickname:$('stNick').value.trim(), avatar:avatar, risk_level:S.risk}});
    toast('资料已保存'); await loadMe();
  }catch(e){ toast(e.message, true); }
}
async function changePwd(){
  var cur = prompt('输入当前密码');
  if(cur === null || cur === '') return;
  var p = prompt('输入新密码（6-128位）');
  if(p === null || p === '') return;
  if(p.length < 6){ toast('密码至少6位', true); return; }
  var p2 = prompt('再次输入新密码');
  if(p2 === null) return;
  if(p2 !== p){ toast('两次输入的密码不一致', true); return; }
  try{
    await api('/api/me', {method:'POST', body:{current_password:cur, password:p}});
    toast('密码已修改，其他设备已退出登录');
  }catch(e){ toast(e.message,true); }
}
async function doFund(){
  var amt = +$('fundAmt').value || 0;
  try{ await api('/api/fund', {method:'POST', body:{amount:amt}}); toast('注资成功'); await loadMe(); await loadData(true); await refreshAll(); }
  catch(e){ toast(e.message, true); }
}
async function doWithdraw(){
  var amt = +$('fundAmt').value || 0;
  try{ await api('/api/withdraw', {method:'POST', body:{amount:amt}}); toast('提现成功'); await loadMe(); await loadData(true); await refreshAll(); }
  catch(e){ toast(e.message, true); }
}
function setMotion(on){
  localStorage.setItem('agl_motion', on ? '1' : '0');
  document.documentElement.classList.toggle('reduce-motion', !on);
  var seg = $('motionSeg');
  if(seg){ seg.querySelectorAll('button').forEach(function(x){ x.className = (+x.dataset.v === on ? 'on' : ''); }); }
}

/* ==================== 时钟 / 段位 ==================== */
function startClock(){
  setInterval(tickClock, 1000); tickClock();
}
function tickClock(){
  var now = new Date();
  var t = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 15, 5, 0);
  if(t <= now) t = new Date(t.getTime() + 86400000);
  var d = Math.floor((t-now)/1000);
  var hh = String(Math.floor(d/3600)).padStart(2,'0');
  var mm = String(Math.floor(d%3600/60)).padStart(2,'0');
  var ss = String(d%60).padStart(2,'0');
  $('cdText').innerText = hh + ':' + mm + ':' + ss;
}
function updateTier(){
  var t = S.tasks;
  if(t && t.tier){
    $('tierIcon').innerText = tierIconOf(t.tier.key);
    $('tierName').innerText = t.tier.name;
    $('hudTier').innerText = t.tier.name;
    $('xpBar').style.width = (t.tier.progress || 0) + '%';
    $('xpTxt').innerText = 'XP ' + (t.xp || 0) + ' · 今日 +' + (t.daily_xp || 0);
    $('tierTip').innerText = t.tier.next_name ? ('距 ' + t.tier.next_name + ' 还需 ' + (t.tier.xp_to_next || 0) + ' XP') : '已达最高段位';
    $('kRankSub').innerText = (S.myRank ? '当前第 ' + S.myRank.rank + ' 名' : '每日 15:05 结算');
    return;
  }
  var eq = S.data ? S.data.total_assets : 0;
  var invested = S.me ? S.me.account.invested_capital : 0;
  var ret = invested > 0 ? (eq-invested)/invested : 0;
  var tiers = [
    {n:'青铜交易员', i:'🥉', min:-1},
    {n:'白银交易员', i:'🥈', min:0.03},
    {n:'黄金交易员', i:'🥇', min:0.08},
    {n:'铂金操盘手', i:'💎', min:0.15},
    {n:'钻石大师', i:'👑', min:0.30}
  ];
  var cur = tiers[0];
  for(var k=0;k<tiers.length;k++){ if(ret >= tiers[k].min) cur = tiers[k]; }
  $('tierIcon').innerText = cur.i;
  $('tierName').innerText = cur.n;
  $('hudTier').innerText = cur.n;
  var next = tiers[Math.min(tiers.length-1, tiers.indexOf(cur)+1)];
  var prog = next === cur ? 100 : Math.max(3, Math.min(100, (ret - cur.min)/(next.min-cur.min)*100));
  $('xpBar').style.width = prog.toFixed(0) + '%';
  $('xpTxt').innerText = ret >= 0 ? ('收益 ' + pct(ret*100)) : '待盈利';
  $('tierTip').innerText = next === cur ? '已达最高段位' : ('距 ' + next.n + ' 还需 ' + pct((next.min-ret)*100));
  $('kRankSub').innerText = (S.myRank ? '当前第 ' + S.myRank.rank + ' 名' : '每日 15:05 结算');
}

/* ==================== 启动 ==================== */
var klineResizeTimer = 0;
function scheduleKlineRedraw(){
  clearTimeout(klineResizeTimer);
  klineResizeTimer = setTimeout(redrawKline, 60);
}
window.addEventListener('resize', scheduleKlineRedraw);
if(window.ResizeObserver){
  new ResizeObserver(scheduleKlineRedraw).observe($('klineHost'));
}
renderKlineLegend('minute');
setInterval(function(){
  if(S.chartPeriod !== 'minute' || !S.code) return;
  var sec = $('s-trade');
  if(!sec || !sec.classList.contains('on') || document.visibilityState === 'hidden') return;
  loadKline(S.code, {period:'minute', silent:true});
}, 5000);
if(window.history && 'scrollRestoration' in history) history.scrollRestoration = 'manual';
S.scrollPos = readScrollMap();
(function initNavPersistence(){
  var m = $('main');
  if(m){
    var timer = 0;
    m.addEventListener('scroll', function(){
      clearTimeout(timer);
      timer = setTimeout(function(){ saveScroll(S.screen); }, 120);
    }, {passive:true});
  }
  // 用户主动滚动时取消尚未完成的还原，避免把页面拽回去。
  ['wheel','touchmove'].forEach(function(ev){
    document.addEventListener(ev, function(e){ if(e.isTrusted) scrollRestoreSeq++; }, {passive:true});
  });
  window.addEventListener('beforeunload', function(){ saveScroll(S.screen); });
  window.addEventListener('pagehide', function(){ saveScroll(S.screen); });
})();
applyTheme(parseInt(localStorage.getItem('agl_theme') || '9', 10), false);
setMotion(localStorage.getItem('agl_motion') === '0' ? 0 : 1);
(async function(){
  try{
    var s = await api('/api/session');
    if(s && s.logged_in) await enter();
  }catch(e){}
})();
{{MARKET_JS}}
</script>
<script>{{UIKIT_JS}}</script>
</body>
</html>`
