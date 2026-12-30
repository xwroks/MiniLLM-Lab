package main

// v3 游戏化单页应用（零构建、纯内联 HTML/CSS/JS）
const pageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>AI股灵 · 投资达人</title>
<script>{{PAGELOADER_JS}}</script>
<style>
:root{
  --bg0:#05080f; --bg1:#0a1120; --bg2:#0e1728;
  --panel:rgba(16,26,44,.78); --panel2:rgba(22,34,56,.65);
  --line:rgba(86,140,210,.18); --line2:rgba(86,140,210,.32);
  --cyan:#37e2ff; --blue:#4d8dff; --gold:#ffc857; --purple:#a78bfa;
  --up:#ff4d6d; --down:#20d3a4; --text:#e9f1ff; --muted:#7d8ca8; --dim:#54627c;
  --scroll-track:#070d17; --scroll-thumb:#3b78a8; --scroll-thumb-hover:#6fb6ff; --scroll-border:rgba(111,182,255,.38);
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
::-webkit-scrollbar{width:8px;height:8px;background:transparent}
::-webkit-scrollbar-track{background:var(--scroll-track);border-radius:99px;box-shadow:inset 0 0 0 1px var(--scroll-border)}
::-webkit-scrollbar-thumb{background:linear-gradient(180deg,var(--scroll-thumb-hover),var(--scroll-thumb));border-radius:99px;border:1px solid var(--scroll-border);min-height:36px}
::-webkit-scrollbar-thumb:hover{background:var(--scroll-thumb-hover);box-shadow:0 0 8px var(--scroll-border)}
::-webkit-scrollbar-button{display:none;width:0;height:0}
::-webkit-scrollbar-corner{background:var(--scroll-track)}
@supports not selector(::-webkit-scrollbar){
  *{scrollbar-width:thin;scrollbar-color:var(--scroll-thumb) var(--scroll-track)}
}
.num{font-variant-numeric:tabular-nums;font-feature-settings:"tnum";letter-spacing:.2px}
/* ==================== 统一信息设计系统 ==================== */
.page-lead{display:flex;align-items:flex-start;gap:12px;flex-wrap:wrap;margin-bottom:2px}
.page-lead .pl-main{flex:1;min-width:240px}
.page-lead .pl-title{font-size:16px;font-weight:700;letter-spacing:.4px;color:#e6f1ff}
.page-lead .pl-sub{font-size:11px;color:var(--muted);margin-top:4px;line-height:1.6}
.page-lead .pl-side{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.badge{display:inline-flex;align-items:center;gap:5px;padding:3px 9px;border-radius:999px;font-size:11px;
  line-height:1.5;border:1px solid transparent;white-space:nowrap}
.badge.b-ok{color:#7ef0cf;background:rgba(32,211,164,.12);border-color:rgba(32,211,164,.3)}
.badge.b-warn{color:#ffd98a;background:rgba(255,200,87,.12);border-color:rgba(255,200,87,.3)}
.badge.b-bad{color:#ff9fb0;background:rgba(255,77,109,.12);border-color:rgba(255,77,109,.3)}
.badge.b-info{color:#9fdcff;background:rgba(55,226,255,.1);border-color:rgba(55,226,255,.28)}
.badge.b-mute{color:#9fb0c8;background:rgba(120,160,210,.1);border-color:rgba(120,160,210,.2)}
.sec-head{display:flex;align-items:baseline;gap:10px;flex-wrap:wrap;margin-bottom:10px}
.sec-head h3{margin:0!important}
.sec-head .sub{font-size:11px;color:var(--muted);line-height:1.6}
.sec-head .side{margin-left:auto;display:flex;gap:8px;align-items:center;font-size:11px;color:var(--muted)}
.tbl-wrap{overflow:auto;border-radius:10px;border:1px solid rgba(120,160,210,.12);max-height:460px}
.tbl-wrap table{margin:0}
.tbl-wrap thead th{position:sticky;top:0;z-index:2;background:#0b1524}
.tbl-wrap tbody tr:nth-child(even){background:rgba(120,160,210,.028)}
.tbl-wrap tbody tr:hover{background:rgba(55,226,255,.06)}
/* 空表（整行 colspan 占位）不显示无意义的横向滚动条 */
.tbl-wrap:has(tbody td[colspan]){overflow:hidden}
.tbl th.sortable{cursor:pointer;user-select:none}
.tbl th.sortable:hover{color:var(--cyan)}
.tbl th .caret{font-size:11px;opacity:.5;margin-left:3px}
.tbl th.on .caret{opacity:1;color:var(--cyan)}
.tbl td.num,.tbl th.num{text-align:right;font-variant-numeric:tabular-nums;white-space:nowrap}
.tbl td.txt{max-width:320px;white-space:normal;line-height:1.6}
.tbl .sub{display:block;font-size:11px;color:var(--muted);margin-top:2px;font-weight:400}
.empty{padding:22px 14px;text-align:center;font-size:12px;color:var(--muted);line-height:1.8}
.sk{position:relative;overflow:hidden;background:rgba(120,160,210,.1);border-radius:8px;min-height:12px}
.sk:after{content:"";position:absolute;inset:0;transform:translateX(-100%);
  background:linear-gradient(90deg,transparent,rgba(55,226,255,.14),transparent);animation:sk 1.3s infinite}
@keyframes sk{to{transform:translateX(100%)}}
.mini-bar{height:6px;border-radius:99px;background:rgba(120,160,210,.14);overflow:hidden}
.mini-bar i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--cyan),var(--blue))}
.stack{display:flex;height:9px;border-radius:99px;overflow:hidden;background:rgba(120,160,210,.14)}
.stack i{display:block;height:100%}
.formats{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:10px}
.formats .fmt{padding:11px 12px;border-radius:10px;background:rgba(255,255,255,.025);border:1px solid rgba(120,160,210,.14)}
.formats .fmt b{display:block;font-size:12px;color:#d6e6fb;margin-bottom:4px}
.formats .fmt span{font-size:11px;color:var(--muted);line-height:1.7}

/* ---------- 证据中心 ---------- */
.proof-hero{padding:18px 20px;border-radius:14px;border:1px solid rgba(120,160,210,.18);
  background:linear-gradient(120deg,rgba(20,38,64,.85),rgba(10,18,32,.9) 62%)}
.proof-hero.ok{border-color:rgba(32,211,164,.34);background:linear-gradient(120deg,rgba(16,48,44,.8),rgba(10,18,32,.9) 62%)}
.proof-hero.warn{border-color:rgba(255,200,87,.34);background:linear-gradient(120deg,rgba(52,42,18,.7),rgba(10,18,32,.9) 62%)}
.proof-hero.bad{border-color:rgba(255,77,109,.34);background:linear-gradient(120deg,rgba(52,20,28,.72),rgba(10,18,32,.9) 62%)}
.proof-hero .ph-top{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.proof-hero .ph-title{font-size:14px;font-weight:700;color:#e6f1ff}
.proof-hero .ph-note{font-size:12px;color:#b8c9e0;line-height:1.75;margin-top:8px;max-width:960px}
.proof-kpi{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-top:14px}
.proof-kpi .pk{padding:10px 12px;border-radius:10px;background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.14)}
.proof-kpi .pk .k{font-size:11px;color:var(--muted);letter-spacing:.6px}
.proof-kpi .pk .v{font-size:21px;font-weight:800;margin-top:4px;font-variant-numeric:tabular-nums}
.proof-kpi .pk .s{font-size:11px;color:var(--muted);margin-top:3px;line-height:1.5}
.proof-method{margin-top:12px;font-size:11px;color:var(--muted);line-height:1.8}
.proof-method summary{cursor:pointer;color:#9fdcff;font-size:11px;outline:none}
.proof-chart{position:relative;margin-top:6px}
.proof-chart svg{display:block;width:100%;height:150px}
.proof-legend{display:flex;gap:16px;flex-wrap:wrap;font-size:11px;color:var(--muted);margin-top:6px}
.proof-legend i{display:inline-block;width:9px;height:9px;border-radius:3px;margin-right:5px;vertical-align:-1px}
.proof-tabs{display:flex;gap:6px;flex-wrap:wrap;margin-bottom:10px}
.proof-tabs button{padding:5px 11px;border-radius:8px;font-size:11px;cursor:pointer;color:#9fb4d0;
  background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.16)}
.proof-tabs button.on{color:#06121d;background:linear-gradient(135deg,#37e2ff,#4d8dff);border-color:transparent;font-weight:700}
.proof-signal{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px}
.proof-signal .ps{padding:10px 12px;border-radius:10px;background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.14)}
.proof-signal .ps .k{font-size:11px;color:var(--muted)}
.proof-signal .ps .v{font-size:19px;font-weight:800;margin-top:4px}
.proof-filters{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin-bottom:10px}
.proof-filters .input{height:32px;padding:0 10px;font-size:12px;width:190px}
.proof-filters select{height:32px;border-radius:8px;background:rgba(6,12,22,.9);color:var(--text);
  border:1px solid var(--line);font-size:12px;padding:0 8px;outline:none}
.proof-filters .btn{padding:6px 12px;font-size:12px}
.proof-filters .cnt{margin-left:auto;font-size:11px;color:var(--muted)}
@media (max-width:1080px){
  .proof-kpi{grid-template-columns:repeat(2,minmax(0,1fr))}
  .proof-signal{grid-template-columns:repeat(2,minmax(0,1fr))}
}

/* ---------- 投资报表页 ---------- */
.rep-toolbar{display:flex;flex-direction:column;gap:10px;padding:14px 18px}
.rep-range{display:flex;gap:10px;flex-wrap:wrap;align-items:center}
.rep-presets{display:flex;gap:4px;background:rgba(120,160,210,.08);padding:3px;border-radius:10px;border:1px solid var(--line)}
.rep-presets button{padding:6px 12px;font-size:12px;border:0;background:transparent;color:var(--muted);border-radius:8px;cursor:pointer;white-space:nowrap}
.rep-presets button:hover{color:var(--text)}
.rep-presets button.on{background:rgba(55,226,255,.16);color:var(--cyan);font-weight:700}
body.theme-3 .rep-presets button.on{background:rgba(158,47,36,.1);color:var(--cyan)}
.rep-date{display:flex;align-items:center;gap:6px;font-size:12px;color:var(--muted)}
.rep-date .input{height:32px;padding:0 8px;font-size:12px;width:136px}
.rep-range .btn{padding:6px 12px;font-size:12px}
.rep-range-meta{display:flex;gap:6px 18px;flex-wrap:wrap;font-size:11px;color:var(--muted);align-items:center;line-height:1.7}
.rep-range-meta b{color:var(--text);font-weight:600}
.rep-kpi{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px}
.rep-kpi .pk{padding:14px 16px;border-radius:14px;background:var(--panel);border:1px solid var(--line);position:relative;overflow:hidden}
.rep-kpi .pk .k{font-size:11px;color:var(--muted);letter-spacing:.6px;display:flex;align-items:center;gap:6px}
.rep-kpi .pk .v{font-size:22px;font-weight:800;margin-top:6px;font-variant-numeric:tabular-nums;letter-spacing:.3px;white-space:nowrap;color:var(--text)}
.rep-kpi .pk .v small{font-size:12px;font-weight:600;margin-left:3px;color:var(--muted)}
.rep-kpi .pk .s{font-size:11px;color:var(--dim);margin-top:5px;line-height:1.55}
.rep-kpi .pk:after{content:"";position:absolute;right:-24px;top:-24px;width:86px;height:86px;border-radius:50%;filter:blur(24px);opacity:.2;background:var(--cyan);pointer-events:none}
.rep-kpi .pk.up:after{background:var(--up)}
.rep-kpi .pk.down:after{background:var(--down)}
.rep-kpi .pk.gold:after{background:var(--gold)}
.rep-kpi .pk.purple:after{background:var(--purple)}
.rep-chart{position:relative;margin-top:4px;min-height:180px}
.rep-chart svg{display:block;width:100%;height:230px}
.rep-chart.rep-chart-sm{min-height:180px}
.rep-chart.rep-chart-sm svg{height:180px}
.rep-legend{display:flex;gap:16px;flex-wrap:wrap;font-size:11px;color:var(--muted);margin-top:8px}
.rep-legend i{display:inline-block;width:9px;height:9px;border-radius:3px;margin-right:5px;vertical-align:-1px}
.rep-two{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:14px}
.rep-pos-list{display:flex;flex-direction:column;gap:9px;margin-top:4px}
.rep-pos-row{display:grid;grid-template-columns:minmax(110px,1.05fr) minmax(80px,1.35fr) minmax(92px,auto);gap:10px;align-items:center;font-size:12px}
.rep-pos-name{display:flex;flex-direction:column;gap:2px;min-width:0}
.rep-pos-name b{font-weight:600;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.rep-pos-name span{font-size:11px;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.rep-pos-track{height:10px;border-radius:6px;background:rgba(120,160,210,.14);position:relative;overflow:hidden}
.rep-pos-bar{position:absolute;top:0;bottom:0;left:0;border-radius:6px;background:linear-gradient(90deg,rgba(255,77,109,.5),var(--up))}
.rep-pos-bar.loss{background:linear-gradient(90deg,rgba(32,211,164,.5),var(--down))}
.rep-pos-val{font-size:12px;font-variant-numeric:tabular-nums;text-align:right;white-space:nowrap;line-height:1.45}
.rep-pos-val small{display:block;font-size:11px;color:var(--muted)}
.rep-note{font-size:11px;color:var(--muted);line-height:1.9;margin-top:10px}
.rep-note b{color:var(--cyan);font-weight:600}
.rep-empty{padding:26px 14px;text-align:center;font-size:12px;color:var(--muted);line-height:1.8}
.rep-scroll{max-height:430px}
.rep-tbl-sub{display:block;font-size:11px;color:var(--muted);margin-top:2px}
@media (max-width:1180px){
  .rep-kpi{grid-template-columns:repeat(2,minmax(0,1fr))}
  .rep-two{grid-template-columns:minmax(0,1fr)}
}

/* ---------- 复盘 ---------- */
.dr-head{display:flex;align-items:flex-start;justify-content:space-between;gap:12px 16px;flex-wrap:wrap;margin-bottom:14px}
.dr-head-main{display:flex;align-items:baseline;gap:6px 10px;flex-wrap:wrap;min-width:0}
.dr-head-main h3{margin:0;font-size:15px;display:inline-flex;align-items:center;gap:8px;color:var(--text);white-space:nowrap}
.dr-head-main h3 .dot{width:7px;height:7px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan)}
.dr-head-main .sub{font-size:11px;color:var(--muted);line-height:1.6}
.dr-controls{display:flex;align-items:center;gap:8px;flex-shrink:0}
.dr-controls label{display:flex;align-items:center;gap:6px;font-size:11px;color:var(--muted);margin:0}
.dr-controls select{height:34px;min-width:190px;padding:0 10px;font-size:12px;border-radius:10px}
.dr-controls .dr-refresh{height:34px;padding:0 12px;font-size:12px;border-radius:10px;white-space:nowrap}
.dr-hero{display:grid;grid-template-columns:minmax(0,1.55fr) minmax(300px,.85fr);gap:12px}
.dr-panel{background:var(--panel2);border:1px solid var(--line);border-radius:14px;padding:14px 16px;min-width:0}
.dr-eyebrow{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:11px;color:var(--muted);letter-spacing:.4px}
.dr-badge{display:inline-flex;align-items:center;padding:2px 8px;border-radius:99px;font-size:11px;line-height:1.5;color:var(--cyan);background:var(--panel);border:1px solid var(--line)}
.dr-badge.warn{color:var(--gold)}
.dr-summary-text{margin-top:8px;font-size:13px;line-height:1.85;color:var(--text);word-break:break-word}
.dr-gap{margin-top:8px;font-size:11px;line-height:1.7;color:var(--gold)}
.dr-market{display:flex;flex-wrap:wrap;gap:6px 8px;margin-top:12px}
.dr-chip{display:inline-flex;align-items:center;gap:5px;padding:3px 9px;border-radius:8px;background:var(--panel);border:1px solid var(--line);font-size:11px;color:var(--muted);line-height:1.55;white-space:nowrap}
.dr-chip b{font-weight:700;color:var(--text);font-variant-numeric:tabular-nums}
.dr-chip.up b{color:var(--up)}
.dr-chip.down b{color:var(--down)}
.dr-verdict{position:relative;overflow:hidden}
.dr-verdict:after{content:"";position:absolute;right:-34px;top:-34px;width:130px;height:130px;border-radius:50%;filter:blur(30px);opacity:.2;background:var(--cyan);pointer-events:none}
.dr-verdict.up:after{background:var(--up)}
.dr-verdict.down:after{background:var(--down)}
.dr-verdict.gold:after{background:var(--gold)}
.dr-verdict-top{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:11px;color:var(--muted);position:relative;z-index:1}
.dr-verdict-main{display:flex;align-items:baseline;gap:10px;margin-top:8px;position:relative;z-index:1}
.dr-verdict-main>b{font-size:25px;font-weight:800;line-height:1.2;color:var(--text);letter-spacing:.5px}
.dr-verdict.up .dr-verdict-main>b{color:var(--up)}
.dr-verdict.down .dr-verdict-main>b{color:var(--down)}
.dr-verdict.gold .dr-verdict-main>b{color:var(--gold)}
.dr-score{margin-left:auto;font-size:12px;color:var(--muted);white-space:nowrap;font-variant-numeric:tabular-nums}
.dr-score b{font-size:22px;font-weight:800;color:var(--text);margin-right:2px}
.dr-score small{font-size:11px}
.dr-meter{height:6px;border-radius:99px;background:var(--panel);border:1px solid var(--line);overflow:hidden;margin:10px 0;position:relative;z-index:1}
.dr-meter i{display:block;height:100%;border-radius:99px;background:var(--cyan)}
.dr-verdict.up .dr-meter i{background:var(--up)}
.dr-verdict.down .dr-meter i{background:var(--down)}
.dr-verdict.gold .dr-meter i{background:var(--gold)}
.dr-verdict-meta{display:flex;flex-wrap:wrap;gap:6px 16px;font-size:11px;color:var(--muted);position:relative;z-index:1}
.dr-verdict-meta b{color:var(--text);font-weight:700}
.dr-risk.high{color:var(--down)}
.dr-risk.mid{color:var(--gold)}
.dr-risk.low{color:var(--cyan)}
.dr-kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px;margin-top:12px}
.dr-kpi{padding:12px 14px;border-radius:13px;background:var(--panel);border:1px solid var(--line);position:relative;overflow:hidden;min-width:0}
.dr-kpi:after{content:"";position:absolute;right:-26px;top:-26px;width:84px;height:84px;border-radius:50%;filter:blur(24px);opacity:.18;background:var(--cyan);pointer-events:none}
.dr-kpi.up:after{background:var(--up)}
.dr-kpi.down:after{background:var(--down)}
.dr-kpi .k{font-size:11px;color:var(--muted);letter-spacing:.5px;position:relative;z-index:1}
.dr-kpi .v{font-size:20px;font-weight:800;margin-top:5px;line-height:1.3;white-space:nowrap;color:var(--text);font-variant-numeric:tabular-nums;position:relative;z-index:1}
.dr-kpi.up .v{color:var(--up)}
.dr-kpi.down .v{color:var(--down)}
.dr-kpi .s{font-size:11px;color:var(--dim);margin-top:4px;line-height:1.55;position:relative;z-index:1}
.dr-ribbon{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px}
.dr-stat{display:inline-flex;align-items:baseline;gap:6px;padding:5px 10px;border-radius:9px;background:var(--panel);border:1px solid var(--line);font-size:11px;color:var(--muted);line-height:1.6;min-width:0}
.dr-stat em{font-style:normal;color:var(--muted);white-space:nowrap}
.dr-stat b{color:var(--text);font-weight:700;white-space:nowrap}
.dr-stat small{font-size:11px;color:var(--dim);white-space:nowrap}
.dr-stat.dr-model{max-width:100%}
.dr-stat.dr-model b{max-width:260px;overflow:hidden;text-overflow:ellipsis;display:inline-block;vertical-align:bottom}
.dr-main-grid{display:grid;grid-template-columns:minmax(0,1.12fr) minmax(0,.88fr);gap:12px;margin-top:12px;align-items:start}
.dr-side-stack{display:flex;flex-direction:column;gap:12px;min-width:0}
.dr-sec{background:var(--panel);border:1px solid var(--line);border-radius:14px;padding:14px 16px;min-width:0}
.dr-sec-h{display:flex;align-items:center;gap:8px;margin-bottom:10px;font-size:13px;font-weight:700;color:var(--text)}
.dr-sec-h .dot{flex:0 0 auto;width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 8px var(--cyan)}
.dr-sec-h .dot.gold{background:var(--gold);box-shadow:none}
.dr-sec-h .dot.warn{background:var(--gold);box-shadow:none;border-radius:2px;transform:rotate(45deg)}
.dr-sec-h .dot.purple{background:var(--purple);box-shadow:none}
.dr-sec-h .cnt{margin-left:auto;font-size:11px;font-weight:600;color:var(--muted);background:var(--panel2);border:1px solid var(--line);border-radius:99px;padding:1px 8px;line-height:1.6}
.dr-empty-inline{font-size:12px;color:var(--muted);line-height:1.8;padding:4px 0}
.dr-list{display:flex;flex-direction:column;gap:6px}
.dr-list.dr-list-2col{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px 10px}
.dr-list.collapsed .dr-item:nth-child(n+7){display:none}
.dr-item{display:flex;align-items:flex-start;gap:8px;padding:7px 9px;border-radius:9px;background:var(--panel2);border:1px solid var(--line);font-size:12px;line-height:1.7;color:var(--text);word-break:break-word;min-width:0}
.dr-item .dr-txt{min-width:0;flex:1}
.dr-dot{flex:0 0 auto;width:19px;height:19px;margin-top:1px;border-radius:6px;display:inline-flex;align-items:center;justify-content:center;font-size:11px;font-weight:700;color:var(--cyan);background:var(--panel);border:1px solid var(--line);font-variant-numeric:tabular-nums}
.dr-dot.gold{color:var(--gold)}
.dr-dot.warn{color:var(--gold)}
.dr-tag{flex:0 0 auto;margin-top:1px;padding:0 6px;font-size:11px;line-height:19px;border-radius:6px;background:var(--panel);border:1px solid var(--line);color:var(--muted);white-space:nowrap}
.dr-tag.hold{color:var(--cyan)}
.dr-tag.prev{color:var(--gold)}
.dr-tag.t1{color:var(--purple)}
.dr-tag.next{color:var(--cyan)}
.dr-more{margin-top:8px;padding:5px 10px;border-radius:8px;border:1px solid var(--line);background:var(--panel2);color:var(--muted);font-size:11px;line-height:1.5;cursor:pointer}
.dr-more:hover{color:var(--text);border-color:var(--cyan)}
.dr-foot{display:flex;flex-wrap:wrap;gap:6px 16px;margin-top:12px;padding-top:10px;border-top:1px dashed var(--line);font-size:11px;color:var(--dim);line-height:1.6}
@media (max-width:1180px){
  .dr-hero{grid-template-columns:minmax(0,1fr)}
  .dr-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}
  .dr-main-grid{grid-template-columns:minmax(0,1fr)}
  .dr-list.dr-list-2col{grid-template-columns:minmax(0,1fr)}
}
@media (max-width:680px){
  .dr-kpis{grid-template-columns:minmax(0,1fr)}
  .dr-controls{width:100%}
  .dr-controls label{flex:1;min-width:0}
  .dr-controls select{flex:1;min-width:0;width:100%}
}

.dr-archive-list{display:flex;flex-direction:column;gap:6px}
.dr-archive-row{display:grid;grid-template-columns:100px 150px minmax(0,1fr) auto;align-items:center;gap:10px;width:100%;padding:9px 11px;border:1px solid var(--line);border-radius:10px;background:var(--panel2);color:var(--text);font-size:12px;line-height:1.6;text-align:left;cursor:pointer}
.dr-archive-row:hover{border-color:var(--cyan)}
.dr-archive-date{font-family:var(--mono);font-size:11px;color:var(--muted);white-space:nowrap}
.dr-archive-bias{font-weight:700;white-space:nowrap;font-size:12px}
.dr-archive-bias.up{color:var(--up)}
.dr-archive-bias.down{color:var(--down)}
.dr-archive-bias.gold{color:var(--gold)}
.dr-archive-sum{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:var(--muted);font-size:11px}
.dr-archive-go{color:var(--cyan);font-size:11px;white-space:nowrap}
@media (max-width:760px){
  .dr-archive-row{grid-template-columns:minmax(0,1fr) auto}
  .dr-archive-sum{display:none}
}
/* ---------- 交互页 ---------- */
.ix-status{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:10px 14px;border-radius:12px;
  background:rgba(255,255,255,.028);border:1px solid rgba(120,160,210,.16);font-size:11px;color:#a9bdd8}
.ix-status .sp{color:var(--dim)}
.ix-stale{margin-top:10px;padding:9px 12px;border-radius:10px;font-size:12px;line-height:1.65;color:#ffd98a;
  background:rgba(255,200,87,.08);border:1px solid rgba(255,200,87,.28)}
.ix-lead{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px}
.ix-lead .cell{position:relative;min-width:0;padding:13px 15px 12px 16px;border-radius:12px;overflow:hidden;
  background:linear-gradient(180deg,rgba(255,255,255,.042),rgba(255,255,255,.016));border:1px solid rgba(120,160,210,.15)}
.ix-lead .cell:before{content:"";position:absolute;left:0;top:12px;bottom:12px;width:2px;border-radius:2px;background:var(--cyan);opacity:.7}
.ix-lead .cell:nth-child(2):before{background:var(--purple)}
.ix-lead .cell:nth-child(3):before{background:var(--gold)}
.ix-lead .cell:nth-child(4):before{background:var(--blue)}
.ix-lead .k{font-size:11px;color:var(--muted);letter-spacing:.6px}
.ix-lead .v{font-size:23px;font-weight:800;line-height:1.15;margin-top:5px;font-variant-numeric:tabular-nums;letter-spacing:-.2px}
.ix-lead .s{font-size:11px;color:var(--muted);margin-top:4px;line-height:1.5}
.ix-ask{display:flex;gap:10px;margin-top:12px}
.ix-ask .input{flex:1;min-width:0}
.ix-ask .btn{white-space:nowrap;min-width:88px}
.ix-chips{display:flex;flex-wrap:wrap;gap:8px;margin-top:10px}
.ix-chips span{padding:6px 11px;border-radius:999px;font-size:11px;cursor:pointer;color:#a9bdd8;
  background:rgba(55,226,255,.06);border:1px solid rgba(55,226,255,.18);transition:.15s}
.ix-chips span:hover{color:var(--cyan);border-color:rgba(55,226,255,.45);background:rgba(55,226,255,.12)}
.ix-thread{margin-top:14px;display:flex;flex-direction:column;gap:10px;max-height:420px;overflow:auto;padding-right:4px}
.ix-msg{padding:12px 14px;border-radius:12px;font-size:12.5px;line-height:1.8;white-space:pre-wrap}
.ix-msg.q{align-self:flex-end;max-width:78%;background:rgba(55,226,255,.1);border:1px solid rgba(55,226,255,.26)}
.ix-msg.a{align-self:stretch;background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.16);white-space:normal}
.ix-msg .meta{display:flex;gap:8px;align-items:center;margin-bottom:6px;font-size:11px;color:var(--muted)}
.ix-msg .meta .badge{padding:2px 7px}
.ix-ans{display:flex;flex-direction:column;gap:8px;min-width:0;line-height:1.75;white-space:normal}
.ix-ans-concl{position:relative;padding:10px 12px;border:1px solid rgba(55,226,255,.3);border-left:3px solid var(--cyan);border-radius:9px;
  background:linear-gradient(135deg,rgba(55,226,255,.11),rgba(77,141,255,.035));color:var(--text);font-size:13px;font-weight:600;line-height:1.75;word-break:break-word}
.ix-ans-tag{display:inline-flex;align-items:center;margin-right:7px;padding:1px 7px;border-radius:99px;font-size:11px;font-weight:700;
  line-height:1.65;vertical-align:1px;color:#04121c;background:linear-gradient(135deg,#37e2ff,#4d8dff)}
.ix-ans-lead{padding:9px 12px;border-left:3px solid var(--cyan);border-radius:0 8px 8px 0;background:rgba(55,226,255,.07);color:var(--text);font-weight:600}
.ix-ans-sec{display:flex;align-items:center;gap:7px;margin-top:2px;font-size:11.5px;font-weight:700;color:var(--cyan);letter-spacing:.04em;line-height:1.6}
.ix-ans-sec:before{content:'';width:3px;height:12px;border-radius:2px;background:var(--cyan);box-shadow:0 0 8px rgba(55,226,255,.35)}
.ix-ans-sec:after{content:'';flex:1;height:1px;background:linear-gradient(90deg,var(--line),transparent)}
.ix-ans-steps,.ix-ans-bullets{display:flex;flex-direction:column;gap:6px;margin:0;padding:0;list-style:none}
.ix-ans-steps{counter-reset:ixstep}
.ix-ans-steps li,.ix-ans-bullets li{display:flex;align-items:flex-start;gap:8px;margin:0;color:var(--text);font-size:12.5px;line-height:1.72;word-break:break-word}
.ix-ans-steps li{counter-increment:ixstep}
.ix-ans-steps li:before{content:counter(ixstep);flex:0 0 auto;min-width:18px;height:18px;margin-top:2px;border-radius:6px;display:inline-flex;align-items:center;justify-content:center;
  font-size:11px;font-weight:700;color:var(--cyan);background:rgba(55,226,255,.09);border:1px solid rgba(55,226,255,.24);font-variant-numeric:tabular-nums}
.ix-ans-bullets li:before{content:'';flex:0 0 auto;width:5px;height:5px;margin:9px 6px 0 4px;border-radius:50%;background:var(--cyan);box-shadow:0 0 6px rgba(55,226,255,.4)}
.ix-ans-body{flex:1;min-width:0}
.ix-ans-p{margin:0;color:var(--text);font-size:12.5px;line-height:1.75;white-space:normal;word-break:break-word}
.ix-ans-sub{margin-top:3px;padding-left:2px;color:var(--muted);font-size:11.5px;line-height:1.65}
.ix-ans-p.ix-ans-disclaimer{padding-top:2px;color:var(--muted);font-size:11.5px;line-height:1.65}
.ix-ans-note{display:flex;align-items:flex-start;gap:8px;padding:9px 11px;border:1px solid rgba(255,200,87,.22);border-left:3px solid var(--gold);border-radius:9px;
  background:rgba(255,200,87,.065);color:var(--text);font-size:12px;line-height:1.72;word-break:break-word}
.ix-ans-note .ix-ans-tag{flex:0 0 auto;margin:2px 0 0;color:var(--gold);background:rgba(255,200,87,.12);border:1px solid rgba(255,200,87,.28)}
.ix-ans-note.risk{border-color:rgba(255,77,109,.24);border-left-color:var(--up);background:rgba(255,77,109,.06)}
.ix-ans-note.risk .ix-ans-tag{color:var(--up);background:rgba(255,77,109,.1);border-color:rgba(255,77,109,.3)}
.ix-ans strong{color:var(--cyan);font-weight:700}
.ix-ans-concl strong{color:var(--text)}
.ix-ans-wait{color:var(--muted);font-size:12px;line-height:1.7;white-space:pre-wrap}
.ix-ans-wait.ix-ans-err{color:var(--up)}
body[class*="theme-"] .ix-ans-concl{background:var(--soft-bg)}
body[class*="theme-"] .ix-ans-tag{background:var(--accent-grad);color:var(--accent-ink)}
body[class*="theme-"] .ix-ans-note{background:var(--soft-bg)}
body[class*="theme-"] .ix-ans-note .ix-ans-tag{background:rgba(255,200,87,.12);color:var(--gold);border-color:rgba(255,200,87,.28)}
body[class*="theme-"] .ix-ans-note.risk .ix-ans-tag{background:rgba(255,77,109,.1);color:var(--up);border-color:rgba(255,77,109,.3)}
body.theme-3 .ix-ans-note{background:rgba(169,118,34,.08)}
body.theme-3 .ix-ans-note .ix-ans-tag{color:#8a5a12;background:rgba(169,118,34,.1);border-color:rgba(169,118,34,.3)}
.ix-pulse-meta{flex-wrap:wrap;justify-content:flex-end}
.ix-pulse-meta .badge{padding:2px 8px;font-size:11px;line-height:1.5}
.ix-pulse-grid{display:grid;grid-template-columns:minmax(0,1.06fr) minmax(0,.94fr) minmax(0,.98fr);gap:12px;margin-top:12px;align-items:stretch}
.ix-panel{display:flex;flex-direction:column;min-width:0;padding:14px 15px;border-radius:12px;
  background:rgba(255,255,255,.022);border:1px solid rgba(120,160,210,.14)}
.ix-panel-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:11px;min-height:18px}
.ix-panel-title{font-size:13px;font-weight:700;color:var(--text);letter-spacing:.2px;white-space:nowrap}
.ix-panel-note{font-size:11px;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ix-warn-text{color:#d6b98a}
.ix-mood{flex:1;display:flex;flex-direction:column;justify-content:center}
.ix-mood-main{display:flex;align-items:flex-end;justify-content:space-between;gap:10px}
.ix-mood-main b{font-size:40px;line-height:1;font-weight:800;color:var(--cyan);font-variant-numeric:tabular-nums;letter-spacing:-1px}
.ix-mood-side{display:flex;align-items:center;gap:8px;padding-bottom:4px;min-width:0}
.ix-mood-side small{font-size:11px;color:var(--muted);white-space:nowrap}
.ix-mood-bar{position:relative;height:10px;border-radius:99px;overflow:hidden;margin-top:10px;background:rgba(120,160,210,.14)}
.ix-mood-bar i{position:relative;display:block;height:100%;width:0;border-radius:99px;transition:width .5s ease;
  background:linear-gradient(90deg,#4d8dff,#37e2ff 45%,#a78bfa)}
.ix-mood-scale{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:2px;margin-top:7px;font-size:11px;line-height:1.35;color:var(--muted)}
.ix-mood-scale span{white-space:normal;word-break:keep-all}
.ix-mood-scale span:nth-child(1){text-align:left}
.ix-mood-scale span:nth-child(5){text-align:right}
.ix-mood-scale span:not(:first-child):not(:last-child){text-align:center}
.ix-verdict{margin-top:13px;padding:10px 12px;border-radius:10px;font-size:12px;line-height:1.7;color:#d6e3f5;
  display:flex;align-items:flex-start;gap:8px;background:linear-gradient(180deg,rgba(167,139,250,.1),rgba(167,139,250,.03));
  border:1px solid rgba(167,139,250,.24)}
.ix-verdict-k{flex:0 0 auto;margin-top:1px;padding:1px 6px;border-radius:5px;font-size:11px;font-weight:700;line-height:1.6;
  color:var(--purple);background:rgba(167,139,250,.14);white-space:nowrap}
.ix-verdict-t{min-width:0}
.ix-breadth-nums{display:grid;grid-template-columns:repeat(auto-fit,minmax(112px,1fr));gap:8px}
.ix-bnum{min-width:0;padding:8px 10px 7px;border-radius:9px;background:rgba(255,255,255,.026);border:1px solid rgba(120,160,210,.12)}
.ix-bnum .k{display:flex;align-items:center;gap:5px;font-size:11px;color:var(--muted);line-height:1.4}
.ix-bnum .k i{display:inline-block;width:6px;height:6px;border-radius:50%;flex:none}
.ix-bnum b{display:block;margin-top:3px;font-size:20px;line-height:1.15;font-weight:800;font-variant-numeric:tabular-nums}
.ix-bnum small{display:block;margin-top:2px;font-size:11px;line-height:1.4;color:var(--muted);font-variant-numeric:tabular-nums}
.ix-bnum.up .k i{background:var(--up)} .ix-bnum.up b{color:var(--up)}
.ix-bnum.flat .k i{background:#7f8ea8} .ix-bnum.flat b{color:#aebbd0}
.ix-bnum.down .k i{background:var(--down)} .ix-bnum.down b{color:var(--down)}
.ix-breadth-bar{margin-top:11px}
.ix-breadth-bar .stack{height:10px;border-radius:99px}
.ix-breadth-extra{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-top:11px;padding-top:10px;
  border-top:1px dashed rgba(120,160,210,.16);font-size:11px;color:var(--muted);line-height:1.5}
.ix-limit-chip{display:inline-flex;align-items:center;gap:4px;padding:2px 8px;border-radius:6px;font-size:11px;white-space:nowrap;
  background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.14)}
.ix-limit-chip.up b{color:var(--up)} .ix-limit-chip.down b{color:var(--down)}
.ix-metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(112px,1fr));gap:8px}
.ix-met{min-width:0;padding:8px 10px 7px;border-radius:9px;background:rgba(255,255,255,.026);border:1px solid rgba(120,160,210,.12)}
.ix-met .k{font-size:11px;color:var(--muted);line-height:1.4;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ix-met .v{display:block;margin-top:3px;font-size:17px;line-height:1.2;font-weight:800;font-variant-numeric:tabular-nums;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ix-met .s{display:block;margin-top:2px;font-size:11px;line-height:1.45;color:var(--muted);font-variant-numeric:tabular-nums;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ix-flow-tip{margin-top:11px;padding-top:10px;border-top:1px dashed rgba(120,160,210,.16);
  font-size:11px;line-height:1.6;color:#d6b98a;min-height:18px}
.ix-ops{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;margin-top:12px}
.ix-op{padding:13px 14px 12px;border-radius:12px;background:rgba(255,255,255,.025);border:1px solid rgba(120,160,210,.14);
  border-left:3px solid rgba(120,160,210,.35)}
.ix-op.p1{border-left-color:var(--down)}
.ix-op.p2{border-left-color:var(--up)}
.ix-op.p3{border-left-color:var(--cyan)}
.ix-op .hd{display:flex;justify-content:space-between;align-items:center;gap:8px}
.ix-op .nm{font-weight:600;font-size:13px}
.ix-op .nm small{font-weight:400;color:var(--muted);margin-left:6px;font-size:11px}
.ix-op .rs{margin-top:8px;font-size:12px;line-height:1.75;color:#c6d4e6}
.ix-op .ev{margin-top:7px;font-size:11px;line-height:1.85;color:var(--muted)}
.ix-op .chips{display:flex;gap:6px;flex-wrap:wrap;margin-top:8px}
.ix-op .chips span{font-size:11px;padding:2px 7px;border-radius:6px;background:rgba(120,160,210,.1);color:#a9bdd8}
.ix-op .chips span.warn{background:rgba(255,200,87,.12);color:#ffd98a}
.ix-op .chips span.bad{background:rgba(255,77,109,.12);color:#ff9fb0}
.ix-op .nx{margin-top:9px;padding-top:8px;border-top:1px dashed rgba(120,160,210,.16);font-size:11px;line-height:1.75;color:#93a8c4}
.ix-range{margin-top:10px}
.ix-range .rx-top{display:flex;justify-content:space-between;align-items:baseline;gap:10px;font-size:11px;line-height:1.5;color:var(--muted)}
.ix-range .rx-top span{white-space:nowrap;min-width:0}
.ix-range .rx-top .lo{text-align:left}
.ix-range .rx-top .hi{text-align:right}
.ix-range .rx-top b{font-weight:600;color:#c6d4e6;margin-left:4px;font-variant-numeric:tabular-nums}
.ix-range .rx-track{position:relative;height:16px;margin-top:2px}
.ix-range .rail{position:absolute;left:0;right:0;top:6px;height:4px;border-radius:99px;background:rgba(120,160,210,.18)}
.ix-range .zone{position:absolute;top:6px;height:4px;border-radius:99px;background:linear-gradient(90deg,rgba(255,77,109,.55),rgba(55,226,255,.5))}
.ix-range .mk{position:absolute;top:0;width:2px;height:16px;background:#e9f1ff;border-radius:2px;box-shadow:0 0 6px rgba(233,241,255,.5);transform:translateX(-1px)}
.ix-watch{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.ix-watch .w{padding:11px 12px;border-radius:10px;background:rgba(255,255,255,.025);border:1px solid rgba(120,160,210,.14)}
.ix-watch .w .hd{display:flex;justify-content:space-between;gap:8px;font-size:12px}
.ix-watch .w .rs{margin-top:6px;font-size:11px;color:var(--muted);line-height:1.7}
.ix-watch .w .nx{margin-top:6px;font-size:11px;color:#93a8c4;line-height:1.7}
.ix-forecast{margin-top:12px}
.ix-fc-head{display:flex;justify-content:space-between;align-items:baseline;gap:12px;flex-wrap:wrap}
.ix-fc-head .nm{font-size:14px;font-weight:700}
.ix-fc-head .nm small{font-size:11px;color:var(--muted);font-weight:400;margin-left:6px}
.ix-prob{display:grid;grid-template-columns:repeat(3,1fr);gap:10px;margin-top:12px}
.ix-prob div{padding:10px 12px;border-radius:10px;background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.14)}
.ix-prob .k{font-size:11px;color:var(--muted)}
.ix-prob b{display:block;font-size:21px;margin-top:3px;font-variant-numeric:tabular-nums}
.ix-pbar{display:flex;height:10px;border-radius:99px;overflow:hidden;margin-top:10px;background:rgba(120,160,210,.12)}
.ix-pbar i{height:100%}
.ix-price{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-top:12px}
.ix-price div{padding:9px 11px;border-radius:9px;background:rgba(255,255,255,.025);border:1px solid rgba(120,160,210,.12)}
.ix-price .k{font-size:11px;color:var(--muted)}
.ix-price b{display:block;margin-top:3px;font-size:13px;font-variant-numeric:tabular-nums}
.ix-basis{margin-top:12px;font-size:11.5px;line-height:1.9;color:#b7c8e0}
.ix-basis .fb{display:flex;align-items:center;gap:8px}
.ix-basis .fb i{display:inline-block;width:64px;height:5px;border-radius:99px;background:rgba(120,160,210,.16);overflow:hidden}
.ix-basis .fb i b{display:block;height:100%;border-radius:99px}
.ix-note{margin-top:9px;font-size:11px;line-height:1.7;color:var(--muted)}
.ix-inv{margin-top:10px;padding:10px 12px;border-radius:9px;font-size:11px;line-height:1.8;color:#ffd98a;
  background:rgba(255,200,87,.06);border:1px solid rgba(255,200,87,.2)}
.ix-ai{margin-top:12px;padding:12px 14px;border-radius:11px;background:rgba(167,139,250,.045);border:1px solid rgba(167,139,250,.22);font-size:12px;line-height:1.75}
.ix-ai:empty{display:none}
.ix-ai-head{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:8px;font-size:11px;color:var(--muted)}
.ix-ai-head b{font-size:12.5px;color:var(--text);margin-right:2px}
.ix-ai-sum{margin:4px 0 10px;color:#dce7f7;line-height:1.8}
.ix-ai-sc{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:9px}
.ix-ai-sc .sc{padding:10px 11px;border-radius:9px;background:rgba(255,255,255,.03);border:1px solid rgba(120,160,210,.14);min-width:0}
.ix-ai-sc .sc.up{border-top:2px solid var(--up)}
.ix-ai-sc .sc.flat{border-top:2px solid #6f7f99}
.ix-ai-sc .sc.down{border-top:2px solid var(--down)}
.ix-ai-sc .sc h4{margin:0 0 6px;font-size:12px;font-weight:700}
.ix-ai-sc .sc p{margin:4px 0 0;font-size:11.5px;line-height:1.7;color:#c6d4e6;word-break:break-word}
.ix-ai-sc .sc p em{font-style:normal;color:var(--muted);margin-right:4px}
.ix-ai-lists{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:9px;margin-top:10px}
.ix-ai-list{padding:9px 11px;border-radius:9px;background:rgba(255,255,255,.025);border:1px solid rgba(120,160,210,.12);font-size:11.5px;line-height:1.75;color:#c6d4e6}
.ix-ai-list b{display:block;margin-bottom:3px;font-size:11px;color:#ffd98a}
.ix-ai-note{margin-top:9px;font-size:11px;line-height:1.7;color:var(--muted)}
.ix-ai-off{padding:10px 12px;border-radius:9px;font-size:11.5px;line-height:1.7;color:#d6b98a;background:rgba(255,200,87,.055);border:1px solid rgba(255,200,87,.2)}
.ix-msg .meta .ix-fb{margin-left:auto;color:#d6b98a;font-size:11px;text-align:right}
.ix-msg .refs{margin-top:6px;font-size:11px;color:var(--muted)}
@media (max-width:900px){
  .ix-ai-sc{grid-template-columns:1fr}
  .ix-ai-lists{grid-template-columns:1fr}
}
.ix-rejects{margin-top:12px;font-size:11.5px;line-height:1.9;color:#d2a0a9}
@media (max-width:1180px){
  .ix-ops{grid-template-columns:1fr}
  .ix-watch{grid-template-columns:1fr}
  .ix-pulse-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .ix-mood-panel{grid-column:1/-1}
  .ix-lead{grid-template-columns:repeat(2,minmax(0,1fr))}
  .ix-price{grid-template-columns:repeat(2,minmax(0,1fr))}
}
@media (max-width:720px){
  .ix-pulse-grid{grid-template-columns:1fr}
  .ix-mood-panel{grid-column:auto}
  .ix-lead{grid-template-columns:repeat(2,minmax(0,1fr))}
  .ix-mood-main b{font-size:34px}
}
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
.field label{display:block;font-size:12px;color:var(--muted);margin-bottom:6px;letter-spacing:1px}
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
.hint{font-size:12px;color:var(--dim);line-height:1.7}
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
.ver{font-size:12px;padding:2px 5px;border-radius:4px;background:rgba(55,226,255,.12);color:var(--cyan);border:1px solid rgba(55,226,255,.25)}
.hud-stats{display:flex;gap:26px;flex:1}
.hud-item .k{font-size:12px;color:var(--muted);letter-spacing:1px}
.hud-item .v{font-size:17px;font-weight:700;margin-top:2px}
.hud-item .v small{font-size:12px;font-weight:500;margin-left:5px}
.hud-right{display:flex;align-items:center;gap:12px}
.countdown{font-size:12px;color:var(--muted);padding:5px 9px;border-radius:8px;background:rgba(255,255,255,.03);border:1px solid var(--line)}
.countdown b{color:var(--gold);font-size:12px}
.mode-chip{font-size:12px;padding:5px 10px;border-radius:99px;border:1px solid rgba(55,226,255,.3);background:rgba(55,226,255,.1);color:var(--cyan);cursor:pointer}
.player{display:flex;align-items:center;gap:9px;padding:5px 10px 5px 6px;border-radius:99px;background:rgba(255,255,255,.03);border:1px solid var(--line)}
.player .av{width:30px;height:30px;border-radius:50%;display:grid;place-items:center;background:linear-gradient(135deg,#1b2b46,#0f1a2d);font-size:16px;border:1px solid var(--line2)}
.player .nm{font-size:12px;line-height:1.3}
.player .lv{font-size:12px;color:var(--gold)}

nav{grid-row:2;grid-column:1;display:flex;flex-direction:column;align-items:center;gap:6px;padding:14px 0;
  background:linear-gradient(180deg,rgba(10,18,32,.9),rgba(7,12,22,.9));border-right:1px solid var(--line);z-index:9}
.nav-item{width:64px;padding:9px 0 7px;border-radius:12px;display:flex;flex-direction:column;align-items:center;gap:4px;cursor:pointer;
  color:var(--muted);transition:.16s;border:1px solid transparent}
.nav-item svg{width:21px;height:21px;stroke:currentColor;fill:none;stroke-width:1.6}
.nav-item span{font-size:12px;letter-spacing:.5px}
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
.card h3{font-size:14px;font-weight:700;letter-spacing:.3px;color:#dbe9fb;display:flex;align-items:center;gap:8px;margin-bottom:10px}
.card h3 .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan)}
.card h3 .more{margin-left:auto;font-size:11px;color:var(--muted);cursor:pointer;font-weight:400}
.card h3 .more:hover{color:var(--cyan)}
.card h3 .more + .more{margin-left:0}
.grid{display:grid;gap:14px}
.g4{grid-template-columns:repeat(auto-fit,minmax(190px,1fr))}
.g3{grid-template-columns:repeat(auto-fit,minmax(240px,1fr))}
.g2{grid-template-columns:repeat(auto-fit,minmax(300px,1fr))}
.g-2-1{grid-template-columns:2fr 1fr}
.g-1-2{grid-template-columns:1fr 2fr}
.g-3-1{grid-template-columns:3fr 1fr}
.mt14{margin-top:14px}

/* KPI */
.kpi{padding:14px 16px}
.kpi .k{font-size:11px;color:var(--muted);letter-spacing:.6px;display:flex;align-items:center;gap:6px}
.kpi .v{font-size:24px;font-weight:800;margin-top:7px;letter-spacing:.5px}
.kpi .s{font-size:12px;color:var(--dim);margin-top:4px}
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
.xp-label{display:flex;justify-content:space-between;font-size:12px;color:var(--dim);margin-top:5px}

/* 行情条 */
.quote-row{display:grid;grid-template-columns:repeat(3,1fr);gap:10px}
.quote-card{padding:11px 13px;border-radius:12px;background:rgba(255,255,255,.025);border:1px solid var(--line);cursor:default}
.quote-card .top{display:flex;justify-content:space-between;font-size:12px;color:var(--muted)}
.quote-card .p{font-size:18px;font-weight:700;margin-top:4px}

/* 表格 */
table{width:100%;border-collapse:collapse;font-size:12px}
th{text-align:right;font-weight:500;color:var(--dim);font-size:11px;letter-spacing:.6px;padding:8px 7px;border-bottom:1px solid var(--line);background:rgba(10,17,28,.55);white-space:nowrap}
th:first-child,td:first-child{text-align:left}
td{padding:9px 7px;border-bottom:1px solid rgba(86,140,210,.08);line-height:1.6;vertical-align:middle}
tr:last-child td{border-bottom:0}
tbody tr{transition:.12s}
tbody tr:hover{background:rgba(55,226,255,.04)}
.code{font-size:12px;color:var(--dim);margin-top:2px}
.tag{font-size:12px;padding:2px 6px;border-radius:4px;background:rgba(255,255,255,.06);color:var(--muted);border:1px solid var(--line)}
.tag.up{background:rgba(255,77,109,.12);border-color:rgba(255,77,109,.25)}
.tag.down{background:rgba(32,211,164,.12);border-color:rgba(32,211,164,.25)}
.chg{display:inline-block;min-width:62px;text-align:center;padding:3px 7px;border-radius:6px;font-weight:600}
.chg.up{background:rgba(255,77,109,.14)} .chg.down{background:rgba(32,211,164,.14)}

/* 热力 */
.heat{display:grid;grid-template-columns:repeat(5,1fr);gap:8px}
.heat-cell{border-radius:10px;padding:10px;cursor:pointer;border:1px solid transparent;transition:.15s}
.heat-cell:hover{transform:translateY(-2px);border-color:rgba(255,255,255,.18)}
.heat-cell .n{font-size:12px;font-weight:600}
.heat-cell .c{font-size:12px;opacity:.7;margin-top:2px}
.heat-cell .v{font-size:15px;font-weight:800;margin-top:6px}

/* 交易 */
.trade-wrap{display:grid;grid-template-columns:210px 1fr 268px;gap:14px;align-items:start}
.watchlist{max-height:620px;overflow-y:auto}
.wl-item{display:flex;justify-content:space-between;align-items:center;padding:8px 9px;border-radius:8px;cursor:pointer;transition:.12s}
.wl-item:hover{background:rgba(55,226,255,.06)}
.wl-item.on{background:linear-gradient(90deg,rgba(55,226,255,.14),transparent);box-shadow:inset 2px 0 0 var(--cyan)}
.wl-item .l .n{font-size:12px}
.wl-item .l .c{font-size:12px;color:var(--dim)}
.wl-item .r{text-align:right}
.wl-item .r .p{font-size:12px;font-weight:600}
.wl-item .r .g{font-size:12px}
.chart-host{position:relative;width:100%;height:430px;cursor:crosshair}
.chart-legend{display:flex;gap:14px;font-size:12px;color:var(--muted);margin-bottom:6px;flex-wrap:wrap}
.chart-legend i{display:inline-block;width:12px;height:2px;margin-right:5px;vertical-align:middle}
.order-panel .row{display:flex;gap:8px;margin-bottom:10px}
.order-panel .row>*{flex:1}
.shares-input{display:flex;align-items:center;gap:6px}
.shares-input button{width:32px;height:34px;border-radius:8px;border:1px solid var(--line);background:rgba(255,255,255,.04);color:var(--text);cursor:pointer}
.shares-input input{flex:1;text-align:center}
.quick{display:grid;grid-template-columns:repeat(4,1fr);gap:6px;margin-bottom:10px}
.quick button{padding:7px;font-size:12px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer}
.quick button:hover{color:var(--cyan);border-color:rgba(55,226,255,.35)}
.buy-btn{background:linear-gradient(135deg,#ff4d6d,#e0244a);color:#fff}
.sell-btn{background:linear-gradient(135deg,#20d3a4,#12a87f);color:#04140f}
.btn:disabled{opacity:.4;cursor:not-allowed;filter:saturate(.35)}
.market-gate{display:flex;align-items:flex-start;gap:8px;padding:9px 11px;border-radius:9px;border:1px solid rgba(55,226,255,.22);background:rgba(55,226,255,.06);font-size:12px;color:var(--muted);line-height:1.55;margin-bottom:12px}
.market-gate b{color:var(--cyan);white-space:nowrap}
.market-gate.closed{border-color:rgba(255,200,87,.32);background:rgba(255,200,87,.06)}
.market-gate.closed b{color:var(--gold)}
.order-info{font-size:12px;color:var(--muted);line-height:1.9;margin-top:10px;padding-top:10px;border-top:1px dashed var(--line)}
.mo-box{margin-top:12px;padding-top:12px;border-top:1px dashed var(--line)}
.mo-tabs{display:grid;grid-template-columns:1fr 1fr;gap:6px;margin-bottom:9px}
.mo-tabs button{padding:7px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--muted);font-size:12px;cursor:pointer}
.mo-tabs button.on[data-side="buy"]{background:rgba(255,92,122,.14);border-color:rgba(255,92,122,.55);color:#ff8a9d}
.mo-tabs button.on[data-side="sell"]{background:rgba(45,212,160,.12);border-color:rgba(45,212,160,.5);color:#63e6bd}
.mo-row{display:grid;grid-template-columns:44px 1fr auto;align-items:center;gap:6px;margin-bottom:7px;font-size:12px;color:var(--dim)}
.mo-row select,.mo-row input{width:100%;padding:6px 7px;border-radius:6px;border:1px solid var(--line);background:rgba(0,0,0,.22);color:var(--text);font-size:12px}
.mo-actions{display:grid;grid-template-columns:1fr 1fr;gap:6px;margin-top:8px}
.mo-actions button{padding:7px;border-radius:7px;font-size:12px;cursor:pointer;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text)}
.mo-actions button.primary{border:0;background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;font-weight:700}
.mo-result{margin-top:8px;font-size:12px;line-height:1.7;color:var(--muted);word-break:break-all}
.mo-result.bad{color:#ff8a9d}.mo-result.good{color:#63e6bd}
.order-tag{display:inline-block;padding:1px 6px;border-radius:4px;font-size:11px;line-height:1.6;margin-left:4px}
.order-tag.new,.order-tag.submitted{background:rgba(55,226,255,.12);color:#68e8ff}
.order-tag.trigger_wait{background:rgba(255,180,84,.14);color:#ffc46b}
.order-tag.partial{background:rgba(255,193,92,.12);color:#ffd27a}
.order-tag.filled{background:rgba(45,212,160,.12);color:#63e6bd}
.order-tag.canceled,.order-tag.expired,.order-tag.rejected{background:rgba(255,255,255,.06);color:var(--dim)}

/* ---------- 交易页：一主两辅 + 底部 Dock ---------- */
.task-chip{display:flex;align-items:center;gap:8px;min-width:138px;padding:5px 9px;border-radius:10px;
  border:1px solid rgba(255,200,87,.26);background:rgba(255,200,87,.06);cursor:pointer;transition:.18s}
.task-chip:hover{background:rgba(255,200,87,.12);border-color:rgba(255,200,87,.45)}
.task-chip .ti{width:24px;height:24px;border-radius:7px;display:grid;place-items:center;background:rgba(255,200,87,.15);color:var(--gold);font-size:12px}
.task-chip b{display:block;font-size:12px;color:var(--gold);line-height:1.2}
.task-chip small{display:block;font-size:12px;color:var(--dim);margin-top:2px}
.task-chip .tp{width:44px;height:3px;border-radius:99px;background:rgba(255,255,255,.08);overflow:hidden;margin-left:auto}
.task-chip .tp i{display:block;height:100%;width:66%;background:linear-gradient(90deg,var(--gold),#ff9f43)}

#s-trade{min-height:0}
#s-trade.on{display:flex;flex-direction:column;height:auto;min-height:calc(100vh - 118px)}
#s-trade .trade-body{flex:1;min-height:0}
.trade-head{display:grid;grid-template-columns:minmax(210px,1.1fr) auto minmax(300px,1fr) auto;
  align-items:center;gap:18px;padding:2px 2px 12px;border-bottom:1px solid var(--line);margin-bottom:10px}
.trade-kicker{font-size:12px;color:var(--dim);letter-spacing:1.5px;margin-bottom:5px}
.trade-name{display:flex;align-items:baseline;gap:8px}
.trade-name h2{font-size:24px;letter-spacing:1px;line-height:1.1}
.trade-name span{font-size:12px;color:var(--muted);white-space:nowrap}
.trade-quote{display:flex;align-items:baseline;gap:8px;white-space:nowrap}
.trade-quote strong{font-size:34px;line-height:1;font-weight:800;font-variant-numeric:tabular-nums;letter-spacing:-.5px}
.trade-quote .trade-chg{font-size:12px;padding:3px 7px;border-radius:5px;background:rgba(255,255,255,.04);font-variant-numeric:tabular-nums}
.trade-quote small{font-size:12px;color:var(--dim)}
.trade-stats{display:grid;grid-template-columns:repeat(4,minmax(54px,1fr));gap:5px 12px;font-size:12px;color:var(--dim)}
.trade-stats span{display:block;font-size:12px;color:var(--dim);letter-spacing:.5px}
.trade-stats b{display:block;margin-top:2px;font-size:12px;color:var(--text);font-weight:500;font-variant-numeric:tabular-nums}
.trade-actions{display:flex;gap:6px;justify-content:flex-end}
.trade-actions button{padding:6px 10px;font-size:12px;border-radius:7px;border:1px solid var(--line);
  background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer;white-space:nowrap}
.trade-actions button:hover{color:var(--cyan);border-color:rgba(55,226,255,.35)}
.watchstrip{display:flex;gap:6px;overflow-x:auto;padding:0 2px 8px;margin-bottom:2px}
/* AI 机会榜：全市场扫描结果，与“我的自选”分离 */
.trade-opps{margin:0 0 10px;padding:10px 12px;border:1px solid var(--line);border-radius:12px;
  background:linear-gradient(180deg,rgba(55,226,255,.055),rgba(255,255,255,.012));min-width:0}
.opp-head{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:8px}
.opp-title{font-size:12px;font-weight:700;letter-spacing:.5px;color:var(--text);display:flex;align-items:center;gap:6px}
.opp-title .dot{width:6px;height:6px;border-radius:50%;background:var(--gold);box-shadow:0 0 10px var(--gold);flex:none}
.opp-meta{font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:300px}
.opp-tabs{display:flex;gap:4px;margin-left:auto;flex-wrap:wrap}
.opp-tab{padding:4px 9px;font-size:12px;border-radius:99px;border:1px solid var(--line);
  background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer;white-space:nowrap}
.opp-tab:hover{color:var(--cyan);border-color:rgba(55,226,255,.35)}
.opp-tab.on{color:var(--cyan);border-color:rgba(55,226,255,.35);background:rgba(55,226,255,.12)}
.opp-refresh{padding:4px 9px;font-size:12px;border-radius:99px;border:1px solid var(--line);
  background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer;white-space:nowrap}
.opp-refresh:hover{color:var(--gold);border-color:rgba(255,191,90,.35)}
.opp-refresh:disabled{opacity:.5;cursor:wait}
.opp-strip{display:flex;gap:8px;overflow-x:auto;padding:0 1px 2px;min-height:92px}
.opp-card{flex:0 0 176px;padding:8px 10px;border:1px solid var(--line);border-radius:9px;
  background:rgba(255,255,255,.025);cursor:pointer;transition:.15s;min-width:0}
.opp-card:hover{background:rgba(55,226,255,.07);border-color:rgba(55,226,255,.3);transform:translateY(-1px)}
.opp-card.on{border-color:rgba(55,226,255,.45);box-shadow:inset 0 -2px 0 var(--cyan)}
.opp-card .ot{display:flex;align-items:center;gap:5px;min-width:0}
.opp-card .on-name{font-size:12px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.opp-card .on-code{font-size:12px;color:var(--dim);white-space:nowrap}
.opp-card .os{margin-left:auto;font-size:12px;color:var(--gold);border:1px solid rgba(255,191,90,.28);
  border-radius:99px;padding:1px 5px;white-space:nowrap}
.opp-card .op{display:flex;align-items:baseline;gap:6px;margin:5px 0 3px}
.opp-card .op b{font-size:13px;font-variant-numeric:tabular-nums}
.opp-card .op span{font-size:12px}
.opp-card .or{font-size:12px;line-height:1.45;color:var(--muted);display:-webkit-box;
  -webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}
.opp-card .of{display:flex;align-items:center;gap:4px;margin-top:5px;min-width:0}
.opp-tag{font-size:12px;color:var(--dim);border:1px solid var(--line);border-radius:4px;padding:1px 4px;
  white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:76px}
.opp-card .of .cat{margin-left:auto;font-size:12px;color:var(--cyan);white-space:nowrap}
.opp-empty{font-size:12px;color:var(--dim);padding:10px 2px}
.opp-stale{font-size:12px;color:var(--gold);margin-left:2px}
.watchstrip-head{display:flex;align-items:center;gap:7px;padding:0 2px 5px}
.watchstrip-head b{font-size:12px;color:var(--muted);font-weight:600;letter-spacing:.4px}
.watchstrip-head .hint{margin-left:auto;font-size:12px}
/* 交易页股票查询：替代“我的自选”条 */
.trade-stock-search{display:grid;grid-template-columns:minmax(160px,auto) minmax(300px,38%) minmax(250px,1fr);
  align-items:center;gap:10px;padding:9px 12px;margin:0 0 9px;border:1px solid var(--line);border-radius:12px;
  background:linear-gradient(180deg,rgba(55,226,255,.045),rgba(255,255,255,.012));min-width:0}
.tss-title{display:flex;align-items:center;gap:6px;min-width:0}
.tss-title .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan);flex:none}
.tss-title b{font-size:12px;font-weight:700;letter-spacing:.5px;color:var(--text);white-space:nowrap}
.tss-title small{font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.tss-field{display:flex;gap:6px;min-width:0}
.tss-field .input{height:34px;min-width:0;flex:1;font-size:12px}
.tss-field .btn{height:34px;padding:0 12px;white-space:nowrap}
.tss-selected{display:flex;flex-wrap:wrap;align-items:center;gap:6px 8px;min-width:0;min-height:34px;padding:5px 9px;
  border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.025)}
.tss-selected.empty{color:var(--dim);font-size:12px}
.tss-pick-main{min-width:0;display:flex;align-items:center;gap:5px;flex:1}
.tss-pick-main b{font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.tss-code{font-size:12px;color:var(--dim);white-space:nowrap}
.tss-badge{font-size:12px;border:1px solid var(--line);border-radius:99px;padding:1px 5px;white-space:nowrap}
.tss-badge.ok{color:var(--cyan);border-color:rgba(55,226,255,.3);background:rgba(55,226,255,.08)}
.tss-badge.warn{color:var(--gold);border-color:rgba(255,191,90,.3);background:rgba(255,191,90,.08)}
.tss-pick-main small{font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.tss-quote{display:flex;align-items:baseline;gap:5px;white-space:nowrap}
.tss-quote b{font-size:12px;font-variant-numeric:tabular-nums}
.tss-quote span{font-size:12px}
.tss-flow{flex:1 1 100%;display:flex;gap:6px;flex-wrap:wrap;align-items:center}
.tss-flow .tsf{display:inline-flex;align-items:baseline;gap:4px;font-size:12px;border:1px solid var(--line);border-radius:7px;padding:1px 7px;background:rgba(255,255,255,.02);white-space:nowrap}
.tss-flow .tsf i{font-style:normal;color:var(--dim)}
.tss-flow .tsf b{font-weight:600;font-variant-numeric:tabular-nums}
.tss-flow .tsf em{font-style:normal;color:var(--dim);font-size:12px}
@media (max-width:1180px){
  .trade-stock-search{grid-template-columns:minmax(150px,auto) minmax(240px,1fr)}
  .tss-field{max-width:600px}
  .tss-selected{grid-column:1/-1;height:auto;min-height:30px;padding:5px 9px}
}
@media (max-width:860px){
  .trade-stock-search{grid-template-columns:1fr}
  .tss-field{max-width:none}
  .tss-selected{grid-column:auto}
}

.wl-item{min-width:112px;padding:7px 9px;border:1px solid var(--line);border-radius:8px;
  background:rgba(255,255,255,.02);display:flex;justify-content:space-between;align-items:center;gap:8px;flex:0 0 auto;cursor:pointer}
.wl-item:hover{background:rgba(55,226,255,.06);border-color:rgba(55,226,255,.22)}
.wl-item.on{background:linear-gradient(90deg,rgba(55,226,255,.14),rgba(55,226,255,.03));border-color:rgba(55,226,255,.34);
  box-shadow:inset 0 -2px 0 var(--cyan)}
.wl-item .l .n{font-size:12px;white-space:nowrap}
.wl-item .l .c{font-size:12px;color:var(--dim);margin-top:2px}
.wl-item .r .p{font-size:12px;font-weight:600;white-space:nowrap}
.wl-item .r .g{font-size:12px;margin-top:2px;white-space:nowrap}
.trade-body{display:grid;grid-template-columns:minmax(0,1fr) 340px;gap:12px;align-items:stretch;min-height:0}
.trade-main{display:flex;flex-direction:column;gap:10px;min-width:0;min-height:0}
.chart-card{display:flex;flex-direction:column;min-height:0;flex:1;padding:12px 14px 10px}
.chart-card-head{display:flex;align-items:center;gap:8px;margin-bottom:4px;min-width:0}
.chart-card-head .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan);flex:none}
.chart-card-title{font-size:12px;font-weight:600;letter-spacing:.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.chart-card-meta{font-size:12px;color:var(--dim);white-space:nowrap;margin-left:4px}
.tf-tabs{display:flex;gap:3px;margin-left:auto}
.tf-tabs button{padding:4px 7px;font-size:12px;border:1px solid transparent;border-radius:5px;background:transparent;color:var(--muted);cursor:pointer}
.tf-tabs button.on{color:var(--cyan);background:rgba(55,226,255,.1);border-color:rgba(55,226,255,.25)}
.chart-card .chart-legend{margin-bottom:2px}
.chart-card .chart-host{flex:1 1 0;height:auto;min-height:220px}
.chart-card #klineHint{flex:none;font-size:12px;line-height:18px;min-height:18px;margin-top:4px;padding-bottom:1px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.trade-dock{flex:none;height:190px;padding:8px 10px 6px;display:flex;flex-direction:column;min-height:0}
.dock-tabs{display:flex;gap:4px;border-bottom:1px solid var(--line);padding-bottom:5px;flex:none}
.dock-tabs button{padding:4px 9px;font-size:12px;border:1px solid transparent;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer}
.dock-tabs button.on{color:var(--cyan);background:rgba(55,226,255,.1);border-color:rgba(55,226,255,.22)}
.dock-tabs button span{font-size:12px;color:var(--dim);margin-left:3px}
.dock-pane{display:none;flex:1;min-height:0;overflow:auto;padding-top:6px}
.dock-pane.on{display:block}
.dock-pane table{font-size:12px}
.dock-pane th{padding:4px 5px;font-size:12px}
.dock-pane td{padding:5px 5px;font-size:12px}
.pos-grid{display:flex;gap:8px;overflow-x:auto;overflow-y:hidden;height:100%;padding-bottom:2px}
.pos-mini{flex:0 0 238px;padding:8px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.02);min-width:0}
.pos-mini .pn{font-size:12px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.pos-mini .pc{font-size:12px;color:var(--dim);margin-top:2px}
.pos-mini .pv{display:flex;justify-content:space-between;font-size:12px;color:var(--muted);margin-top:7px}
.pos-mini .pv b{color:var(--text);font-weight:500}
.pos-mini .pp{font-size:12px;margin-top:5px}
.news-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(250px,1fr));gap:8px}
.news-mini{padding:8px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.02)}
.news-mini .nn{font-size:12px;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.news-mini .nv{font-size:14px;font-weight:700;margin-top:3px}
.news-mini .nc{font-size:12px;margin-top:2px}
.ach-grid{display:grid;grid-template-columns:1fr 1fr;gap:7px}
.ach{padding:7px 9px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.02);display:flex;align-items:center;gap:7px}
.ach .ai{width:22px;height:22px;border-radius:6px;display:grid;place-items:center;background:rgba(255,200,87,.12);color:var(--gold);font-size:12px}
.ach.done{border-color:rgba(55,226,255,.24);background:rgba(55,226,255,.05)}
.ach.done .ai{background:rgba(55,226,255,.14);color:var(--cyan)}
.ach b{display:block;font-size:12px;font-weight:500}
.ach small{display:block;font-size:12px;color:var(--dim);margin-top:2px}
.news-list{display:flex;flex-direction:column;gap:8px}
/* 资讯中心 v4.16：统一卡片、工具条与自适应栅格 */
.news-shell{display:flex;flex-direction:column;gap:14px}
.news-head{display:flex;align-items:flex-start;justify-content:space-between;gap:16px;padding:18px 20px;
  background:linear-gradient(120deg,rgba(55,226,255,.07),transparent 42%),linear-gradient(180deg,var(--panel),rgba(11,19,33,.82))}
.news-head-copy{min-width:0}
.news-kicker{font:600 12px var(--mono);letter-spacing:1.6px;color:var(--cyan);text-transform:uppercase}
.news-head h2{margin:6px 0 5px;font-size:24px;letter-spacing:.5px;line-height:1.15}
.news-head p{margin:0;color:var(--muted);font-size:12px;line-height:1.6}
.news-head-actions{display:flex;align-items:center;gap:8px;flex:none;padding-top:2px}
.news-countdown{display:inline-flex;align-items:center;gap:6px;padding:7px 10px;border:1px solid rgba(55,226,255,.24);
  border-radius:999px;background:rgba(55,226,255,.07);color:var(--cyan);font:600 12px var(--mono);white-space:nowrap}
.news-countdown:before{content:"";width:6px;height:6px;border-radius:50%;background:currentColor;box-shadow:0 0 8px currentColor}
.news-stats{--auto-grid-min:190px}
.news-stats .kpi{padding:13px 15px}
.news-stats .kpi .v{font-size:22px}
.news-main{padding:14px 16px 16px}
.news-toolbar{display:flex;flex-direction:column;align-items:stretch;gap:9px;margin-bottom:12px;padding-bottom:11px;border-bottom:1px solid var(--line)}
.news-tabs{display:flex;align-items:center;gap:5px;flex-wrap:wrap;width:100%;min-width:0}
.news-tabs button{border:1px solid var(--line);background:var(--soft-bg,rgba(255,255,255,.03));color:var(--muted);height:var(--ui-control-h-xs);border-radius:var(--ui-radius-xs);padding:0 11px;font-size:12px;cursor:pointer;transition:.16s;white-space:nowrap}
.news-tabs button:hover{color:var(--text);border-color:var(--line2);background:var(--soft-bg)}
.news-tabs button.on{color:var(--cyan);border-color:rgba(55,226,255,.34);background:rgba(55,226,255,.1);box-shadow:0 0 0 1px rgba(55,226,255,.08) inset}
.news-tabs button:focus-visible,.news-row:focus-visible{outline:2px solid rgba(55,226,255,.55);outline-offset:2px}
.news-tabs button b{font:600 12px var(--mono);color:var(--dim);margin-left:5px}
.news-tabs button.on b{color:var(--cyan)}
.news-search{flex:1 1 auto;width:auto;max-width:420px;min-width:180px}
.news-grid{--auto-grid-min:360px}
.news-sec{padding:0;overflow:hidden;display:flex;flex-direction:column;min-width:0}
.news-sec-head{display:flex;align-items:center;gap:8px;padding:13px 15px;border-bottom:1px solid var(--line);
  background:linear-gradient(90deg,rgba(55,226,255,.045),transparent 60%)}
.news-sec-head h3{margin:0;font-size:13px;display:flex;align-items:center;gap:7px}
.news-sec-head .news-sec-count{font:600 12px var(--mono);color:var(--cyan);border:1px solid rgba(55,226,255,.2);border-radius:999px;padding:1px 7px}
.news-sec-head .news-sec-sub{margin-left:auto;font-size:12px;color:var(--dim);white-space:nowrap}
.news-sec-list{display:flex;flex-direction:column;min-height:0}
.news-sec-more{padding:9px 15px;border-top:1px dashed var(--line);display:flex;justify-content:center}
.news-sec-more .btn{font-size:12px;padding:6px 12px}
.news-row{display:block;padding:11px 15px;border-bottom:1px solid rgba(86,140,210,.1);color:inherit;text-decoration:none;transition:background .16s}
.news-row:last-child{border-bottom:0}
.news-row:hover{background:rgba(55,226,255,.045)}
.news-row .nr-top{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-bottom:5px}
.news-row .nr-cat{font-size:12px;color:var(--muted);border:1px solid var(--line);border-radius:4px;padding:1px 5px}
.news-row .nr-tier{font-size:12px;color:var(--gold);background:rgba(255,200,87,.08);border:1px solid rgba(255,200,87,.18);border-radius:4px;padding:1px 5px}
.news-row .nr-time{margin-left:auto;font-size:12px;color:var(--dim);white-space:nowrap}
.news-row .nr-title{font-size:12px;line-height:1.55;color:var(--text);font-weight:600;overflow:hidden;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}
.news-row .nr-sum{margin-top:4px;font-size:12px;line-height:1.55;color:var(--muted);overflow:hidden;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}
.news-row .nr-foot{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-top:6px;font-size:12px;color:var(--dim)}
.news-row .nr-source{color:#9fc3e8}
.news-row .nr-rel{padding:1px 5px;border-radius:4px;border:1px solid var(--line);font-variant-numeric:tabular-nums}
.news-row .nr-rel.hi{color:var(--cyan);border-color:rgba(55,226,255,.25);background:rgba(55,226,255,.06)}
.news-row .nr-rel.mid{color:var(--gold);border-color:rgba(255,200,87,.22);background:rgba(255,200,87,.06)}
.news-row .nr-rel.lo{color:#ff8fa3;border-color:rgba(255,77,109,.22);background:rgba(255,77,109,.06)}
.news-row .nr-corr{color:var(--purple,#a78bfa)}
.news-row .nr-stock{font-size:12px;color:var(--muted);border:1px dashed var(--line);border-radius:4px;padding:1px 4px;white-space:nowrap}
.news-row .nr-concept{font-size:12px;color:#9fc3e8;border:1px solid rgba(77,141,255,.24);background:rgba(77,141,255,.06);border-radius:4px;padding:1px 5px}
.news-row .nr-senti{font-size:12px;color:var(--dim);font-variant-numeric:tabular-nums}
.news-empty-card{padding:28px 14px;text-align:center;color:var(--dim);font-size:12px;line-height:1.7}
.news-source-card{padding:14px 16px}
.news-src-head{display:flex;align-items:center;gap:8px;margin-bottom:10px}
.news-src-head h3{margin:0;font-size:13px}
.news-src-head .news-src-sub{margin-left:auto;color:var(--dim);font-size:12px}
.news-src-grid{--auto-grid-min:210px}
.news-src{padding:10px 11px;border:1px solid var(--line);border-radius:9px;background:var(--soft-bg,rgba(255,255,255,.022));min-width:0}
.news-src .ns-top{display:flex;align-items:center;gap:6px;min-width:0}
.news-src .ns-top b{font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.news-src .ns-dot{width:6px;height:6px;border-radius:50%;flex:none;background:#ff4d6d;box-shadow:0 0 6px rgba(255,77,109,.5)}
.news-src .ns-dot.ok{background:var(--cyan);box-shadow:0 0 6px rgba(55,226,255,.5)}
.news-src .ns-meta{margin-top:5px;font-size:12px;color:var(--dim);display:flex;gap:7px;flex-wrap:wrap}
.news-src .ns-bar{height:4px;border-radius:99px;background:rgba(255,255,255,.06);margin-top:8px;overflow:hidden}
.news-src .ns-bar i{display:block;height:100%;background:linear-gradient(90deg,var(--cyan),#4d8dff);border-radius:99px}
.news-src .ns-err{margin-top:5px;font-size:12px;color:#ff8fa3;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.news-src .ns-quota{margin-top:6px;display:flex;align-items:center;gap:6px;font-size:12px;color:var(--dim)}
.news-src .ns-quota .nsq-track{flex:1;height:3px;border-radius:99px;background:rgba(255,255,255,.06);overflow:hidden}
.news-src .ns-quota .nsq-track i{display:block;height:100%;background:var(--gold);border-radius:99px}
.news-src .ns-tier{font-size:12px;padding:1px 5px;border-radius:4px;border:1px solid var(--line);color:var(--muted)}
.news-src .ns-tier.paid{color:var(--gold);border-color:rgba(255,200,87,.28);background:rgba(255,200,87,.07)}
/* 资讯 P1/P2：工具条、事件、推荐、频道与正文 */
.news-controls{display:flex;align-items:center;gap:8px;flex-wrap:nowrap;width:100%}
.news-select{height:var(--ui-control-h-xs);padding:0 8px;font-size:12px;width:128px;color:var(--text);background:var(--input-bg,rgba(255,255,255,.04));border:1px solid var(--line);border-radius:var(--ui-radius-xs)}
.news-toggle{display:inline-flex;align-items:center;gap:5px;height:var(--ui-control-h-xs);padding:0 8px;border:1px solid var(--line);border-radius:var(--ui-radius-xs);background:var(--soft-bg,rgba(255,255,255,.03));font-size:12px;color:var(--muted);cursor:pointer;user-select:none;white-space:nowrap}
.news-toggle input{width:12px;height:12px;accent-color:var(--cyan);cursor:pointer}
.news-toggle:hover{color:var(--text);border-color:var(--line2)}
.news-status{display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin:-2px 0 11px;font-size:12px;color:var(--dim)}
.news-status b{color:var(--cyan);font-weight:600}
.news-insight{--auto-grid-min:430px}
.news-panel{padding:13px 15px}
.news-panel .np-head{display:flex;align-items:center;gap:7px;margin-bottom:10px;padding-bottom:8px;border-bottom:1px solid var(--line)}
.news-panel .np-head h3{margin:0;font-size:12px}
.news-panel .np-sub{margin-left:auto;font-size:12px;color:var(--dim)}
.news-event{display:grid;grid-template-columns:8px minmax(0,1fr) auto;gap:9px;padding:8px 0;border-bottom:1px solid rgba(86,140,210,.1)}
.news-event:last-child{border-bottom:0}
.news-event .ne-dot{width:7px;height:7px;border-radius:50%;margin-top:5px;background:var(--cyan);box-shadow:0 0 7px rgba(55,226,255,.45)}
.news-event .ne-title{font-size:12px;font-weight:600;line-height:1.5;color:var(--text);overflow:hidden;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}
.news-event .ne-meta{margin-top:3px;font-size:12px;color:var(--dim);display:flex;gap:6px;flex-wrap:wrap}
.news-event .ne-time{font:500 12px var(--mono);color:var(--dim);white-space:nowrap;padding-top:2px}
.news-reco{display:flex;flex-direction:column}
.news-reco-row{display:flex;align-items:flex-start;gap:8px;padding:7px 0;border-bottom:1px solid rgba(86,140,210,.1);cursor:pointer}
.news-reco-row:last-child{border-bottom:0}
.news-reco-row .nrr-no{font:700 12px var(--mono);color:var(--gold);padding-top:2px;min-width:16px}
.news-reco-row .nrr-title{font-size:12px;line-height:1.5;color:var(--text);overflow:hidden;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}
.news-reco-row .nrr-meta{margin-top:3px;font-size:12px;color:var(--dim);display:flex;gap:6px;flex-wrap:wrap}
.news-channels-card{padding:14px 16px}
.news-channel-grid{--auto-grid-min:280px}
.news-channel{padding:10px 12px;border:1px solid var(--line);border-radius:9px;background:var(--soft-bg,rgba(255,255,255,.022));min-width:0}
.news-channel .nc-head{display:flex;align-items:center;gap:6px;margin-bottom:6px}
.news-channel .nc-head b{font-size:12px}
.news-channel .nc-head span{margin-left:auto;font:600 12px var(--mono);color:var(--cyan)}
.news-channel .nc-row{padding:4px 0;border-bottom:1px dashed rgba(86,140,210,.12);font-size:12px;line-height:1.5;color:var(--muted);cursor:pointer}
.news-channel .nc-row:last-child{border-bottom:0}
.news-channel .nc-row:hover{color:var(--cyan)}
.news-channel .nc-row time{font:500 12px var(--mono);color:var(--dim);margin-right:5px}
.news-row .nr-flag{font-size:12px;padding:1px 5px;border-radius:4px;border:1px solid var(--line);color:var(--dim)}
.news-row .nr-flag.pin{color:var(--cyan);border-color:rgba(55,226,255,.24);background:rgba(55,226,255,.07)}
.news-row .nr-flag.risk{color:#ff9f9f;border-color:rgba(255,77,109,.28);background:rgba(255,77,109,.08)}
.news-row .nr-flag.read{color:var(--dim);border-style:dashed}
.news-row.unread .nr-title{color:#fff}
.news-row.read{opacity:.78}
.news-row.read .nr-title{font-weight:500}
.news-row .nr-open{margin-left:auto;font-size:12px;color:var(--dim);border:1px solid var(--line);border-radius:4px;padding:1px 5px;white-space:nowrap}
.news-row .nr-open:hover{color:var(--cyan);border-color:rgba(55,226,255,.28)}
.news-article-modal{width:min(820px,96vw)}
.news-article-modal .na-meta{display:flex;align-items:center;gap:7px;flex-wrap:wrap;margin-bottom:10px;font-size:12px;color:var(--dim)}
.news-article-modal .na-title{font-size:17px;line-height:1.45;margin:0 0 9px;color:var(--text)}
.news-article-modal .na-sum{padding:9px 11px;border:1px solid rgba(55,226,255,.18);border-radius:8px;background:rgba(55,226,255,.05);font-size:12px;line-height:1.7;color:#cfe2ff;margin-bottom:12px}
.news-article-modal .na-body{font-size:12px;line-height:1.85;color:var(--text);white-space:pre-wrap;max-height:48vh;overflow:auto;padding-right:4px}
.news-article-modal .na-warn{font-size:12px;color:var(--gold);margin-top:8px;line-height:1.6}
.news-article-modal .na-actions{display:flex;gap:8px;flex-wrap:wrap;margin-top:14px;padding-top:12px;border-top:1px solid var(--line)}
.news-article-modal .na-actions .btn{font-size:12px;padding:6px 12px}
@media(min-width:900px) and (max-width:1700px){
  .news-src-grid{--auto-grid-min:240px}
  .news-grid>.news-sec:last-child:nth-child(3n+1){grid-column:1/-1}
}
@media(max-width:900px){.news-head{flex-direction:column}.news-head-actions{padding-top:0}.news-grid{--auto-grid-min:100%}.news-search{width:100%;max-width:none}.news-controls{width:100%;flex-wrap:wrap}.news-select{flex:1;width:auto}.news-insight{--auto-grid-min:100%}.news-channel-grid{--auto-grid-min:100%}}
.news-empty{padding:26px 8px;text-align:center;color:var(--dim);font-size:12px}
.donut-legend{display:flex;justify-content:center;flex-wrap:wrap;gap:14px;margin-top:2px;font-size:12px;color:var(--dim)}
.donut-legend span{display:inline-flex;align-items:center;gap:5px}
.donut-legend i{width:8px;height:8px;border-radius:2px;display:inline-block}
.curve-empty{height:180px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:8px;text-align:center;color:var(--dim)}
.curve-empty b{font-size:12px;color:var(--muted);font-weight:600}
.curve-empty small{font-size:12px;line-height:1.6;max-width:280px}
.news-item{display:block;padding:12px 14px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.02);cursor:pointer;transition:background .15s,border-color .15s;color:inherit;text-decoration:none}
.news-item:hover{background:rgba(55,226,255,.05);border-color:rgba(55,226,255,.32)}
.news-item .nt{font-size:13px;color:var(--text);line-height:1.65}
.news-item .meta{display:flex;gap:12px;margin-top:6px;font-size:12px;color:var(--dim)}
.news-item .meta b{color:var(--muted);font-weight:500}
.news-empty{padding:26px 8px;text-align:center;color:var(--dim);font-size:12px}
.sector-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(190px,1fr));gap:10px}
.sector-card{padding:12px 13px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.025)}
.sector-card .sc-head{display:flex;align-items:center;justify-content:space-between;gap:8px}
.sector-card .sc-name{font-size:12px;font-weight:600}
.sector-card .sc-pct{font:700 15px var(--mono)}
.sector-card .sc-sub{margin-top:6px;font-size:12px;color:var(--dim);display:flex;gap:8px}
.task-row{display:flex;align-items:flex-start;gap:10px;padding:11px 12px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.02);margin-bottom:8px}
.task-row.done{border-color:rgba(55,226,255,.28);background:rgba(55,226,255,.05)}
.task-row .tk{width:22px;height:22px;border-radius:6px;display:grid;place-items:center;background:rgba(255,200,87,.14);color:var(--gold);font-size:12px;flex:none}
.task-row.done .tk{background:rgba(55,226,255,.14);color:var(--cyan)}
.task-row .tb{flex:1;min-width:0}
.task-row .tb b{display:block;font-size:12px;font-weight:600}
.task-row .tb small{display:block;font-size:12px;color:var(--dim);margin-top:3px}
.task-row .task-xp{flex:none;align-self:center;display:inline-flex;align-items:center;height:auto;margin-left:auto;padding:4px 8px;border:1px solid rgba(255,200,87,.22);border-radius:7px;background:rgba(255,200,87,.08);font:600 12px var(--mono);color:var(--gold);white-space:nowrap;overflow:visible}
.task-row.done .task-xp{color:var(--cyan);border-color:rgba(55,226,255,.22);background:rgba(55,226,255,.06)}
.inspector{padding:0;display:flex;flex-direction:column;min-height:0;overflow:hidden}
.inspector-tabs{display:flex;gap:4px;padding:6px;border-bottom:1px solid var(--line);background:rgba(8,14,26,.45);flex:none}
.inspector-tabs button{flex:1;padding:7px 6px;font-size:12px;border:1px solid transparent;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer}
.inspector-tabs button.on{color:var(--cyan);background:rgba(55,226,255,.12);border-color:rgba(55,226,255,.24)}
.inspector-pane{display:none;padding:11px 13px 13px;overflow-y:auto;min-height:0;flex:1}
.inspector-pane.on{display:block}
.inspector-pane .market-gate{margin-bottom:10px}
.inspector-pane .order-panel-title{font-size:12px;color:var(--muted);margin-bottom:8px;letter-spacing:.5px}
.book-grid{display:grid;grid-template-columns:1fr 1fr;gap:7px}
.book-item{padding:8px 9px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.02)}
.book-item span{display:block;font-size:12px;color:var(--dim)}
.book-item b{display:block;font-size:12px;font-weight:600;margin-top:3px;font-variant-numeric:tabular-nums}
.book-note{font-size:12px;color:var(--dim);line-height:1.7;margin-top:10px;padding:8px;border:1px dashed var(--line);border-radius:7px}
.book-flow{margin-top:10px;padding:9px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(55,226,255,.03)}
.book-flow-head{display:flex;align-items:baseline;gap:6px;margin-bottom:6px}
.book-flow-head b{font-size:12px;color:var(--text)}
.book-flow-head span{margin-left:auto;font-size:11px;color:var(--dim)}
.book-flow-row{display:grid;grid-template-columns:52px 1fr 48px;align-items:center;gap:6px;font-size:11px;line-height:1.9}
.book-flow-row i{font-style:normal;color:var(--dim)}
.book-flow-row b{font-weight:600;text-align:right;font-variant-numeric:tabular-nums}
.book-flow-row small{text-align:right;color:var(--dim);font-variant-numeric:tabular-nums}
.trade-ai-summary{padding:9px 10px;border:1px solid var(--line);border-radius:8px;background:rgba(55,226,255,.04);
  font-size:12px;line-height:1.7;color:#cfe2ff;margin-bottom:9px}
.advice-rendered{font-size:12px;line-height:1.65}
.ai-advice-box{padding:12px 14px;border:1px solid var(--line);border-radius:12px;
  background:linear-gradient(180deg,rgba(255,255,255,.035),rgba(255,255,255,.012));margin-bottom:12px}
.advice-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:7px;padding-bottom:6px;border-bottom:1px dashed var(--line)}
.advice-head b{font-size:12px;font-weight:600;color:var(--text);letter-spacing:.5px}
.advice-head span{flex:none;font-size:12px;color:var(--muted);border:1px solid var(--line);border-radius:99px;padding:2px 6px}
.advice-list{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 22px;align-items:start}
.advice-list.single{grid-template-columns:1fr}
.advice-col{min-width:0}
.advice-item{display:grid;grid-template-columns:20px minmax(0,1fr);gap:6px;align-items:start;padding:5px 0;border-bottom:1px solid var(--line)}
.advice-col .advice-item:last-child{border-bottom:0;padding-bottom:1px}
.advice-no{width:18px;height:18px;border-radius:5px;display:grid;place-items:center;margin-top:0;
  background:var(--soft-bg);border:1px solid var(--line);color:var(--cyan);font-size:12px;font-weight:600;font-variant-numeric:tabular-nums}
.advice-item.risk .advice-no{color:var(--gold);border-color:rgba(255,200,87,.38)}
.advice-text{min-width:0;font-size:12px;line-height:1.5;color:var(--text);white-space:normal;overflow:visible;text-overflow:clip;overflow-wrap:anywhere}
@media(max-width:1100px){.advice-list{grid-template-columns:1fr;gap:0}}
.adv-num{color:var(--gold);font-weight:600;font-variant-numeric:tabular-nums}
.adv-key{color:var(--cyan);font-weight:600}
.adv-riskword{color:var(--gold);font-weight:600}
.trade-ai-actions{display:flex;gap:6px;margin:8px 0 10px}
.trade-ai-actions button{flex:1;padding:7px;font-size:12px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text);cursor:pointer}
.trade-ai-actions button.primary{border:0;background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;font-weight:600}
.trade-ai-list{display:flex;flex-direction:column;gap:6px}
.trade-ai-item{padding:7px 8px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.02);font-size:12px;line-height:1.5}
.trade-ai-item .tai{display:flex;align-items:center;gap:5px;margin-bottom:3px}
.trade-ai-item .tai b{font-size:12px}.trade-ai-item .tai span{font-size:12px;color:var(--dim);margin-left:auto}
.trade-ai-item p{margin:0;color:var(--muted);font-size:12px;line-height:1.55;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}


/* AI */
.mode-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}
.mode-card{padding:16px;border-radius:14px;border:1px solid var(--line);background:rgba(255,255,255,.02);cursor:pointer;transition:.16s}
.mode-card:hover{border-color:var(--line2);background:rgba(55,226,255,.04)}
.mode-card.on{border-color:rgba(55,226,255,.55);background:linear-gradient(160deg,rgba(55,226,255,.14),rgba(55,226,255,.03));box-shadow:0 0 30px rgba(55,226,255,.1)}
.mode-card .ic{font-size:22px}
.mode-card b{display:block;margin:8px 0 5px;font-size:14px}
.mode-card p{font-size:12px;color:var(--muted);line-height:1.65}
.mode-tabs-card{padding:12px 14px}
.ai-mode-head{display:flex;align-items:center;gap:8px;font-size:12px;font-weight:600;letter-spacing:.5px;color:#cfe2ff;margin-bottom:9px}.ai-mode-head .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan)}
.ai-mode-tabs{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}
.ai-mode-tab{display:flex;align-items:center;gap:9px;min-width:0;padding:10px 12px;border-radius:10px;
  border:1px solid var(--line);background:rgba(255,255,255,.02);color:var(--text);text-align:left;cursor:pointer;
  font-family:inherit;transition:.16s}
.ai-mode-tab:hover{border-color:var(--line2);background:rgba(55,226,255,.04)}
.ai-mode-tab.on{border-color:rgba(55,226,255,.55);background:linear-gradient(160deg,rgba(55,226,255,.14),rgba(55,226,255,.03));
  box-shadow:inset 0 -2px 0 var(--cyan),0 0 22px rgba(55,226,255,.08)}
.ai-mode-tab .ic{font-size:17px;flex:none}
.ai-mode-tab .tx{min-width:0;display:block}
.ai-mode-tab b{display:block;font-size:12px;line-height:1.3}
.ai-mode-tab small{display:block;margin-top:3px;font-size:12px;line-height:1.4;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media(max-width:720px){.ai-mode-tabs{grid-template-columns:1fr}.ai-mode-tab small{white-space:normal}}
.ai-mode-summary{margin:0 0 9px;font-size:12px;line-height:1.65;color:var(--muted)}
.ai-mode-sub{display:flex;align-items:baseline;justify-content:space-between;gap:8px;flex-wrap:wrap;margin:10px 0 6px;font-size:12px;font-weight:600;letter-spacing:.3px;color:#cfe2ff}
.ai-mode-sub small{font-size:12px;font-weight:400;letter-spacing:0;line-height:1.5;color:var(--dim)}
.ai-risk-seg{margin-top:2px}
.ai-risk-hint{margin-top:7px;font-size:12px;line-height:1.65;color:var(--muted)}
.ai-mode-note{margin-top:6px;font-size:12px;line-height:1.6;color:var(--dim)}
.ai-tab-cols{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:14px;align-items:start;margin-top:14px}
.ai-tab-cols > .card{min-width:0}
@media(max-width:1100px){.ai-tab-cols{grid-template-columns:minmax(0,1fr)}}
.auto-status{display:flex;flex-wrap:wrap;align-items:center;gap:12px 20px;padding:16px 20px;border:1px solid var(--line);border-radius:14px;
  background:rgba(55,226,255,.035);margin-bottom:14px;font-size:14px;min-height:76px;box-shadow:0 6px 18px rgba(0,0,0,.16)}
.auto-status .st{display:inline-flex;align-items:center;gap:7px;padding:7px 14px;border-radius:999px;border:1px solid var(--line);font-weight:700;font-size:14px;line-height:1}
.auto-status .st.armed{color:#42e6a4;border-color:rgba(66,230,164,.4);background:rgba(66,230,164,.08)}
.auto-status .st.paused{color:var(--gold);border-color:rgba(255,200,87,.4);background:rgba(255,200,87,.08)}
.auto-status .st.stopped,.auto-status .st.disarmed{color:var(--muted);background:rgba(255,255,255,.03)}
.auto-status .st.running{color:var(--cyan);border-color:rgba(55,226,255,.4)}
.auto-status .metric{color:var(--muted);white-space:nowrap;font-size:14px;line-height:1.5}
.auto-status .metric b{color:var(--text);font-weight:700;font-size:15px}
.auto-status .auto-actions{gap:10px}
.auto-status .auto-actions button{box-sizing:border-box;height:36px!important;min-height:36px!important;padding:0 16px!important;font-size:14px!important;font-weight:600;border-radius:10px!important;line-height:1}
.auto-status .auto-actions button:hover{border-color:var(--line2);background:rgba(55,226,255,.08)}
.auto-actions{display:flex;flex-wrap:wrap;gap:6px;margin-left:auto}
.auto-actions button{padding:5px 9px;font-size:12px;border-radius:6px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text);cursor:pointer}
.auto-actions button.primary{border-color:rgba(55,226,255,.4);color:var(--cyan);background:rgba(55,226,255,.08)}
.auto-actions button.danger{border-color:rgba(255,107,133,.35);color:#ff9aae;background:rgba(255,107,133,.07)}
.advice-toolbar{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:8px;font-size:12px;color:var(--muted)}
.advice-toolbar b{color:var(--text);font-size:12px}
.advice-toolbar .pill{padding:2px 7px;border:1px solid var(--line);border-radius:99px;background:rgba(255,255,255,.02)}
.advice-line{display:grid;grid-template-columns:auto minmax(0,1fr) auto;align-items:center;gap:7px;padding:7px 2px;
  border-bottom:1px solid var(--line);cursor:pointer;min-width:0}
.advice-line:last-child{border-bottom:0}
.advice-line:hover{background:rgba(55,226,255,.04)}
.advice-line .tag{flex:none}
.advice-line .main{min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;font-size:12px;color:var(--muted)}
.advice-line .main b{color:var(--text);font-size:12px;margin-right:4px}
.advice-line .meta{flex:none;font-size:12px;color:var(--dim);white-space:nowrap}
.advice-line .meta .conf{color:var(--cyan)}
.modal-mask{position:fixed;inset:0;z-index:80;background:rgba(3,7,15,.72);backdrop-filter:blur(5px);display:none;align-items:center;justify-content:center;padding:18px}
.modal-mask.on{display:flex}
.modal-card{width:min(680px,96vw);max-height:88vh;overflow:auto;border:1px solid var(--line2);border-radius:14px;
  background:linear-gradient(180deg,#0c1626,#08111f);box-shadow:0 20px 70px rgba(0,0,0,.55);padding:16px}
.modal-card h4{margin:0 0 10px;font-size:13px;color:var(--text);display:flex;align-items:center;gap:7px}
.modal-card h4 .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan)}
.modal-close{margin-left:auto;border:0;background:transparent;color:var(--muted);cursor:pointer;font-size:16px;line-height:1}
.modal-body{font-size:12px;line-height:1.7;color:var(--muted)}
.modal-actions{display:flex;justify-content:flex-end;gap:8px;margin-top:14px;padding-top:12px;border-top:1px solid var(--line)}
.modal-actions button{padding:7px 13px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);color:var(--text);cursor:pointer;font-size:12px}
.modal-actions button.primary{border:0;background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;font-weight:700}
.modal-actions button.danger{border-color:rgba(255,77,109,.42);background:rgba(255,77,109,.1);color:#ff9f9f}
.modal-card.confirm-card{width:min(520px,94vw);padding:18px 20px}
.confirm-head{display:flex;align-items:flex-start;gap:12px}
.confirm-ic{flex:none;width:38px;height:38px;border-radius:11px;display:grid;place-items:center;font-size:12px;font-weight:800;letter-spacing:.5px;
  color:var(--cyan);background:var(--soft-bg,rgba(55,226,255,.08));border:1px solid var(--line2)}
.confirm-ic.danger{color:var(--up);border-color:var(--up);background:rgba(255,77,109,.08)}
.confirm-copy{flex:1;min-width:0}
.confirm-kicker{font-size:12px;letter-spacing:1.6px;color:var(--dim);text-transform:uppercase;margin-bottom:3px}
.confirm-copy h4{margin:0 0 6px;font-size:14px;font-weight:700;color:var(--text);display:block}
.confirm-text{font-size:12px;line-height:1.75;color:var(--muted)}
.confirm-detail{display:grid;gap:6px;margin-top:11px;padding:9px 10px;border:1px solid var(--line);border-radius:8px;
  background:var(--soft-bg,rgba(255,255,255,.03));font-size:12px;line-height:1.5;color:var(--muted)}
.confirm-detail span{display:flex;align-items:baseline;gap:7px}
.confirm-detail b{flex:none;color:var(--text);font-weight:600}
.preview-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:7px;margin:8px 0}
.preview-grid .kv{padding:7px 8px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.02)}
.preview-grid .kv span{display:block;font-size:12px;color:var(--dim)}
.preview-grid .kv b{display:block;font-size:12px;margin-top:2px;color:var(--text);font-variant-numeric:tabular-nums}
.preview-warn{padding:7px 9px;border:1px solid rgba(255,200,87,.35);border-radius:7px;background:rgba(255,200,87,.07);color:var(--gold);font-size:12px;margin-top:6px}
.mandate-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}
.mandate-grid label{display:block;font-size:12px;color:var(--muted)}
.mandate-grid input,.mandate-grid select{width:100%;margin-top:4px;padding:7px 8px;border:1px solid var(--line);border-radius:6px;
  background:rgba(255,255,255,.03);color:var(--text);font-size:12px;box-sizing:border-box}
.mandate-grid .full{grid-column:1/-1}
.check-line{display:flex;align-items:center;gap:6px;font-size:12px;color:var(--muted);margin-top:8px}
.check-line input{width:auto;margin:0}
.ai-param-actions{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin:0 0 10px}
.ai-param-actions button{padding:6px 11px;border-radius:7px;border:1px solid var(--line);background:rgba(255,255,255,.03);
  color:var(--text);cursor:pointer;font-size:12px}
.ai-param-actions button.primary{border:0;background:linear-gradient(135deg,#37e2ff,#4d8dff);color:#04121c;font-weight:700}
.ai-param-actions button:disabled{opacity:.55;cursor:wait}
.mandate-advanced{margin-top:12px;padding-top:10px;border-top:1px solid var(--line)}
.mandate-advanced summary{display:flex;align-items:center;gap:6px;cursor:pointer;font-size:13px;font-weight:700;color:var(--text);user-select:none;list-style:none;padding:9px 12px;border:1px solid var(--line2);border-left:3px solid var(--cyan);border-radius:8px;background:var(--soft-bg,rgba(55,226,255,.07));transition:border-color .16s,background .16s}
.mandate-advanced summary:hover{border-color:var(--cyan);border-left-color:var(--cyan);background:var(--soft-bg,rgba(55,226,255,.12))}
.mandate-advanced summary::-webkit-details-marker{display:none}
.mandate-advanced summary::before{content:'▸';color:var(--cyan);font-size:12px;flex:none}
.mandate-advanced[open] summary::before{content:'▾'}
.mandate-advanced summary::after{content:'展开';margin-left:auto;flex:none;font-size:11px;font-weight:500;color:var(--cyan);border:1px solid var(--line2);border-radius:999px;padding:1px 7px;line-height:1.5}
.mandate-advanced[open] summary::after{content:'收起'}
.mandate-advanced-body{margin-top:8px}
body[class*="theme-"] .ai-param-actions button{background:var(--soft-bg);border-color:var(--line);color:var(--text)}
body[class*="theme-"] .ai-param-actions button.primary{background:var(--accent-grad);border-color:transparent;color:var(--accent-ink)}
@media(max-width:720px){.preview-grid,.mandate-grid{grid-template-columns:1fr}}
.decision{padding:12px 14px;border-radius:12px;border:1px solid var(--line);background:rgba(255,255,255,.02);margin-bottom:10px}
.decision .head{display:flex;align-items:center;gap:8px}
.decision .head b{font-size:13px}
.decision .conf{margin-left:auto;font-size:12px;color:var(--gold)}
.decision .reason{font-size:12px;color:var(--muted);line-height:1.7;margin-top:7px}
.decision .risk{font-size:12px;color:#ff9f9f;margin-top:5px}
.decision.ref-only{border-color:rgba(167,139,250,.26);background:rgba(167,139,250,.035)}
.ref-group-title{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin:10px 0 7px;font-size:12px;font-weight:600;color:var(--text)}
.ref-group-title:first-child{margin-top:0}
.ref-group-title span{font-size:11px;font-weight:400;color:var(--muted)}
.ref-task{font-size:11px;color:var(--cyan);border:1px solid rgba(55,226,255,.24);background:rgba(55,226,255,.06);border-radius:4px;padding:1px 5px;white-space:nowrap}
.ref-foot{font-size:11px;color:var(--muted);line-height:1.6;margin-top:7px;padding-top:6px;border-top:1px dashed var(--line)}
.decision .dsec{display:grid;grid-template-columns:62px minmax(0,1fr);gap:8px;align-items:start;margin-top:7px}
.decision .dsec .lb{font-size:12px;line-height:1.7;text-align:center;border-radius:4px;padding:1px 3px;
  color:var(--cyan);border:1px solid rgba(55,226,255,.2);background:rgba(55,226,255,.06);white-space:nowrap}
.decision .dsec .lb.ai{color:#b9c9ff;border-color:rgba(150,170,255,.24);background:rgba(150,170,255,.06)}
.decision .dsec .lb.risk{color:#ff9f9f;border-color:rgba(255,120,120,.26);background:rgba(255,120,120,.06)}
.decision .dsec .lb.invalid{color:var(--gold);border-color:rgba(255,200,87,.28);background:rgba(255,200,87,.06)}
.decision .dsec .reason{margin:0}
.decision .dsec .risk{margin:0;line-height:1.65}
.decision .invalid{font-size:12px;color:var(--gold);line-height:1.65;margin:0}
.decision .act{display:flex;gap:8px;margin-top:9px}
.decision .act button{font-size:12px;padding:6px 12px}
.decision .act .btn-primary:disabled{background:rgba(255,255,255,.04);color:var(--dim);border:1px solid var(--line);
  box-shadow:none;opacity:1;filter:none;cursor:not-allowed}
.trace{display:block;font-size:12px;color:var(--muted);padding:14px 16px;margin:10px 0;border:1px solid rgba(86,140,210,.18);
  border-left:3px solid rgba(55,226,255,.55);border-radius:12px;line-height:1.7;
  background:linear-gradient(180deg,rgba(16,30,50,.72),rgba(10,19,33,.58))}
.trace:first-child{margin-top:2px}
.trace-scroll{max-height:clamp(560px,92vh,1120px);overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}
.trace-warn{border-left-color:rgba(255,120,120,.8);background:linear-gradient(180deg,rgba(45,20,28,.55),rgba(22,12,18,.5))}
.trace-head{display:flex;flex-wrap:wrap;align-items:center;gap:8px;margin-bottom:10px}
.trace-time{font-size:13px;font-weight:700;color:#e6f2ff;letter-spacing:.2px}
.trace-tag{font-size:11px;line-height:1.5;padding:2px 8px;border-radius:999px;color:var(--cyan);
  border:1px solid rgba(55,226,255,.24);background:rgba(55,226,255,.07);white-space:nowrap}
.trace-model{font-size:12px;color:#9fb3cc;min-width:0;overflow-wrap:anywhere}
.trace-metrics{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:10px}
.trace-chip{display:inline-flex;align-items:baseline;gap:5px;padding:4px 8px;border-radius:7px;
  background:rgba(255,255,255,.035);border:1px solid rgba(255,255,255,.07)}
.trace-chip i{font-style:normal;font-size:11px;color:var(--dim)}
.trace-chip b{font-size:12px;font-weight:700;color:#dbe9ff}
.trace-alert{display:flex;gap:6px;align-items:flex-start;padding:8px 10px;margin-top:2px;border-radius:8px;
  color:#ffb3c0;font-size:12px;line-height:1.7;background:rgba(255,120,120,.07);border:1px solid rgba(255,120,120,.18)}
.trace-alert b{color:#ff8fa3;white-space:nowrap}
.trace-summary{padding-top:12px;margin-top:2px;border-top:1px dashed rgba(86,140,210,.18)}
.trace-label{display:flex;align-items:center;gap:8px;font-size:11px;color:var(--gold);letter-spacing:1px;margin-bottom:8px}
.trace-label:after{content:"";flex:1;height:1px;background:linear-gradient(90deg,rgba(255,200,87,.28),transparent)}
.ts-grid{display:grid;gap:8px}
.ts-sec{padding:10px 12px 11px;border:1px solid rgba(86,140,210,.22);border-left:3px solid var(--cyan);border-radius:9px;background:rgba(255,255,255,.022);min-width:0}
.ts-sec-head{display:flex;align-items:center;gap:7px;margin-bottom:7px}
.ts-sec-idx{font-size:11px;font-weight:700;line-height:1;color:var(--cyan);opacity:.72;letter-spacing:.5px;font-variant-numeric:tabular-nums}
.ts-sec-head b{font-size:12.5px;line-height:1.4;color:#e6f2ff;letter-spacing:.3px}
.ts-sec-count{margin-left:auto;font-size:11px;line-height:1.4;color:var(--muted);white-space:nowrap}
.ts-list{list-style:none;margin:0;padding:0;display:grid;gap:5px}
.ts-list li{display:flex;align-items:flex-start;gap:8px;margin:0;padding:0;font-size:13px;line-height:1.78;color:#c9d8ea;overflow-wrap:anywhere}
.ts-list li > div{min-width:0;flex:1}
.ts-dot{width:5px;height:5px;margin-top:8px;border-radius:50%;flex:none;background:var(--cyan);box-shadow:0 0 0 3px rgba(55,226,255,.08)}
.ts-sec-decision{border-left-color:var(--gold)}
.ts-sec-decision .ts-sec-idx{color:var(--gold)}
.ts-sec-decision .ts-dot{background:var(--gold);box-shadow:0 0 0 3px rgba(255,200,87,.1)}
.ts-sec-holding{border-left-color:#6ea2ff}
.ts-sec-holding .ts-sec-idx{color:#8fb4ff}
.ts-sec-holding .ts-dot{background:#8fb4ff;box-shadow:0 0 0 3px rgba(110,162,255,.1)}
.ts-sec-risk{border-left-color:#ff9a76}
.ts-sec-risk .ts-sec-idx{color:#ffb096}
.ts-sec-risk .ts-dot{background:#ff9a76;box-shadow:0 0 0 3px rgba(255,154,118,.1)}
.ts-sec-other{border-left-color:#9aa8bf}
.ts-sec-other .ts-sec-idx{color:#b4c0d6}
.ts-sec-other .ts-dot{background:#9aa8bf;box-shadow:0 0 0 3px rgba(154,168,191,.1)}
.ts-hl{background:none;color:inherit;font-weight:600}
.ts-hl.ts-num{color:#eaf4ff;font-weight:700;font-variant-numeric:tabular-nums}
.ts-hl.ts-keep{color:var(--cyan);font-weight:700}
.ts-hl.ts-deny{color:var(--gold);font-weight:700}
.ts-hl.ts-risk{color:#ff8f9f;font-weight:700}
@media(max-width:820px){
  .trace{padding:12px 12px;margin:9px 0}
  .ts-sec{padding:9px 10px 10px}
  .ts-list li{font-size:12.5px;line-height:1.75}
}

/* 天梯 */
.podium{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;align-items:end;margin-bottom:16px}
.pod{padding:14px;border-radius:14px;text-align:center;border:1px solid var(--line);background:rgba(255,255,255,.025);position:relative}
.pod.first{background:linear-gradient(180deg,rgba(255,200,87,.16),rgba(255,200,87,.02));border-color:rgba(255,200,87,.45);padding-top:22px}
.pod .medal{font-size:26px}
.pod .nm{font-size:13px;font-weight:700;margin-top:6px}
.pod .ret{font-size:20px;font-weight:800;margin-top:4px}
.pod .eq{font-size:12px;color:var(--dim);margin-top:3px}
.myrank{display:flex;align-items:center;gap:18px;padding:16px 20px;border-radius:14px;
  background:linear-gradient(100deg,rgba(55,226,255,.12),rgba(77,141,255,.04));border:1px solid rgba(55,226,255,.28)}
.myrank .rk{font-size:34px;font-weight:900;color:var(--cyan);text-shadow:0 0 20px rgba(55,226,255,.4)}
.myrank .meta{font-size:12px;color:var(--muted);line-height:1.8}
.bars{display:flex;gap:4px;align-items:flex-end;height:44px}
.bars i{flex:1;border-radius:2px 2px 0 0;background:linear-gradient(180deg,#37e2ff,rgba(55,226,255,.2))}

/* 设置 */
.form-grid{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.avatar-pick{display:flex;gap:8px;flex-wrap:wrap}
.seg{display:flex;gap:6px;background:rgba(255,255,255,.03);padding:3px;border-radius:9px}
.seg button{flex:1;padding:7px;font-size:12px;border:0;background:transparent;color:var(--muted);border-radius:7px;cursor:pointer}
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
/* AI 模型 */
.llm-hint-warn{color:#ffd98a}
.llm-current-card{display:flex;align-items:center;justify-content:space-between;gap:16px;padding:16px 18px;
  border:1px solid rgba(55,226,255,.28);border-radius:14px;
  background:radial-gradient(120% 180% at 0% 0%,rgba(55,226,255,.15),transparent 56%),
    linear-gradient(150deg,rgba(11,28,43,.96),rgba(8,19,31,.96))}
.llm-current-main{display:flex;flex-direction:column;gap:5px;min-width:0}
.llm-current-kicker{font-size:11px;color:#86b8d8;letter-spacing:.08em}
.llm-current-main strong{font-size:18px;line-height:1.35;color:#eafcff;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.llm-current-note{font-size:12px;color:var(--muted);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.llm-current-orb{display:flex;align-items:center;justify-content:center;flex:none;width:44px;height:44px;border-radius:50%;
  color:var(--cyan);font-size:22px;border:1px solid rgba(55,226,255,.38);background:rgba(55,226,255,.08);
  box-shadow:0 0 24px rgba(55,226,255,.18)}
.llm-picker-head{display:flex;align-items:flex-start;justify-content:space-between;gap:12px;margin:18px 0 10px}
.llm-picker-head h4{margin:0 0 4px;font-size:13px;color:#e4f4ff}
.llm-picker-count{flex:none;font-size:11px;color:#8fb9d6;border:1px solid var(--line);border-radius:999px;
  padding:4px 9px;background:rgba(255,255,255,.02);white-space:nowrap}
.llm-choice-row{display:block;margin-top:4px}
.llm-choice-row .field{min-width:0}
.llm-choice-actions{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin-top:10px}
.llm-pending-hint{margin-top:0;min-width:0}
.llm-own-picker{margin-bottom:12px}
.llm-edit-panel{border-top:1px solid var(--line);padding-top:14px}
.llm-edit-head{display:flex;align-items:center;justify-content:space-between;gap:10px;margin-bottom:10px}
.llm-edit-head h4{margin:0;font-size:13px;color:#e4f4ff}
.llm-tabs{margin-bottom:12px}
.llm-tab-pane{display:none}
.llm-tab-pane.on{display:block;animation:fade .24s ease}
@media (max-width:720px){
  .llm-current-main strong{font-size:16px}
  .llm-picker-head{flex-direction:column;align-items:flex-start}
}
/* 数据与来源 */
.src-user-grid{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.src-user-card{border:1px solid var(--line);border-radius:12px;padding:13px;background:rgba(255,255,255,.02)}
.src-user-card h4{margin:0 0 4px;font-size:13px;color:#e4f4ff;display:flex;align-items:center;gap:7px}
.src-user-card h4 .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan);flex:none}
.src-user-card .sub{font-size:12px;color:var(--muted);line-height:1.6;margin-bottom:9px}
.src-user-list{display:flex;flex-direction:column;gap:6px}
.src-user-item{display:flex;align-items:center;gap:8px;padding:7px 8px;border:1px solid var(--line);border-radius:8px;background:rgba(0,0,0,.12);font-size:12px;color:#b9cfe3}
.src-user-item .nm{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.src-user-item .st{font-size:12px;color:#8fa3c0;white-space:nowrap}
.src-user-item input{appearance:none;-webkit-appearance:none;width:15px;height:15px;border:1px solid #2a5570;border-radius:4px;background:#081421;position:relative;flex:0 0 auto;cursor:pointer}
.src-user-item input:checked{background:#123b35;border-color:var(--cyan)}
.src-user-item input:checked:after{content:"";position:absolute;left:4px;top:1px;width:4px;height:8px;border:solid #8cf3d9;border-width:0 2px 2px 0;transform:rotate(45deg)}
.src-lock-note{display:flex;gap:7px;align-items:flex-start;padding:8px 9px;border:1px solid rgba(255,191,105,.28);border-radius:8px;background:rgba(255,191,105,.06);color:#d8bb8a;font-size:12px;line-height:1.6}
.src-usage-line{display:flex;justify-content:space-between;gap:10px;padding:7px 0;border-bottom:1px solid rgba(255,255,255,.06);font-size:12px;color:#b9cfe3}
.src-usage-line:last-child{border-bottom:0}
.src-usage-line b{font-family:var(--mono);color:#e4f4ff}
.src-usage-total{display:flex;justify-content:space-between;align-items:baseline;margin-bottom:8px;color:#8fa3c0;font-size:12px}
.src-usage-total b{font:600 22px var(--mono);color:var(--cyan)}
.src-ai-strip{display:flex;gap:6px;flex-wrap:wrap;align-items:center;padding:8px 10px;margin:0 0 12px;border:1px solid rgba(55,226,255,.16);border-radius:10px;background:linear-gradient(90deg,rgba(55,226,255,.07),rgba(55,226,255,.015));font-size:12px;color:#9fb6cd}
.src-ai-strip .src-chip{display:inline-flex;align-items:center;gap:6px;padding:3px 8px;border:1px solid rgba(55,226,255,.12);border-radius:7px;background:rgba(5,16,26,.42);white-space:nowrap}
.src-ai-strip .src-chip i{font-style:normal;color:#6f8ba4;font-size:12px}
.src-ai-strip .src-chip b{color:#d6ecff;font-weight:500}
.src-ai-strip .src-chip em{font-style:normal;color:#7f9ab0;font-size:12px}
.src-ai-strip b{color:#cfeaff;font-weight:500}
.src-ai-strip .sep{color:#38546d}
@media(max-width:700px){.src-user-grid{grid-template-columns:1fr}}
/* 日志 */
.log-cats{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:8px}
.log-cats button{padding:6px 10px;font-size:12px;border-radius:8px;border:1px solid var(--line);
  background:rgba(255,255,255,.03);color:var(--muted);cursor:pointer}
.log-cats button.on{color:var(--cyan);border-color:rgba(55,226,255,.35);background:rgba(55,226,255,.12)}
.log-scope{padding:5px 10px;font-size:12px;border-radius:8px;border:1px solid var(--line);
  background:transparent;color:var(--muted);cursor:pointer}
.log-list{display:flex;flex-direction:column;gap:8px;max-height:56vh;overflow-y:auto}
.log-row{border:1px solid var(--line);border-left:3px solid #6b7a90;border-radius:10px;
  padding:10px 12px;background:rgba(255,255,255,.02)}
.log-row.auth{border-left-color:#ff6b85}.log-row.session{border-left-color:#ffc46b}
.log-row.rate{border-left-color:#c9a7ff}.log-row.network{border-left-color:#55c8ff}
.log-row.format{border-left-color:#ff9f6b}.log-row.data{border-left-color:#20d3a4}
.log-row.trade{border-left-color:#7ee787}
.log-head{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.log-cat{font-size:12px;padding:2px 7px;border-radius:5px;background:rgba(255,255,255,.06);border:1px solid var(--line)}
.log-src{font-size:12px;color:var(--muted)}
.log-time{font-size:12px;color:var(--muted);margin-left:auto}
.log-msg{margin-top:6px;font-size:12px;line-height:1.55;color:#dbe8ff;word-break:break-all}
.log-row details{margin-top:6px}.log-row summary{font-size:12px;color:var(--muted);cursor:pointer}
.log-row pre{margin:6px 0 0;padding:8px;border-radius:7px;background:#070d18;border:1px solid var(--line);
  font-size:12px;color:#a9bdd8;white-space:pre-wrap;word-break:break-all;max-height:220px;overflow:auto}
.log-kpi .v{font-size:22px;font-weight:700;margin-top:4px}
.log-empty{padding:24px;text-align:center;color:var(--muted);font-size:12px}

/* toast & tooltip */
#tip{position:fixed;z-index:99;pointer-events:none;display:none;min-width:120px;max-width:320px;padding:8px 10px;border-radius:8px;
  background:var(--tip-bg,rgba(8,14,26,.96));border:1px solid var(--tip-line,rgba(55,226,255,.3));box-shadow:0 10px 30px rgba(0,0,0,.5);font-size:12px;line-height:1.7;color:var(--tip-text,#dbe9ff)}
#tip b{color:var(--tip-strong,#fff)}
#tip .tv-sub{color:var(--tip-sub,#8ea6c8)}
.chart-hit{fill:transparent;pointer-events:all;cursor:crosshair}
.chart-tip-host{cursor:crosshair}
#toast{position:fixed;right:24px;bottom:26px;z-index:100;display:flex;flex-direction:column;gap:8px}
.toast{padding:11px 16px;border-radius:10px;background:rgba(10,20,34,.95);border:1px solid rgba(55,226,255,.3);font-size:12px;
  box-shadow:0 12px 30px rgba(0,0,0,.4);animation:slide .25s ease}
.toast.err{border-color:rgba(255,77,109,.5);color:#ffb3c0}
@keyframes slide{from{opacity:0;transform:translateX(20px)}to{opacity:1;transform:none}}

@media(max-width:1280px){
  .hud-stats{gap:16px}
  main{padding:16px 18px 32px}
}
@media(max-width:1024px){
  #shell{grid-template-columns:72px 1fr}
  .brand{width:auto}
  .brand b{display:none}
  .countdown{display:none}
  .g-2-1,.g-1-2,.g-3-1{grid-template-columns:1fr}
}
@media(max-width:980px){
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
body[class*="theme-"] .log-msg{color:var(--text)}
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
body[class*="theme-"] #tip b{color:var(--text)}
body[class*="theme-"] #tip .tv-sub{color:var(--muted)}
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
  --scroll-track:#04110b;--scroll-thumb:#2fd6a0;--scroll-thumb-hover:#63ffb0;--scroll-border:rgba(99,255,176,.38);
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
  --scroll-track:#e7dcc4;--scroll-thumb:#b07a3e;--scroll-thumb-hover:#9e2f24;--scroll-border:rgba(158,47,36,.3);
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
  --scroll-track:#081510;--scroll-thumb:#b58b3d;--scroll-thumb-hover:#e5b95c;--scroll-border:rgba(229,185,92,.38);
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
  --scroll-track:#060b12;--scroll-thumb:#3f74c8;--scroll-thumb-hover:#6fb6ff;--scroll-border:rgba(111,182,255,.38);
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
.theme-pick-head{display:flex;align-items:center;justify-content:space-between;margin-bottom:9px;font-size:12px;color:var(--muted)}
.theme-pick-head b{font-size:12px;color:var(--cyan);font-weight:600}
.theme-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:7px}
.theme-tile{position:relative;display:flex;align-items:center;gap:7px;min-width:0;padding:7px;border:1px solid var(--line);
  border-radius:9px;background:var(--soft-bg);color:var(--text);cursor:pointer;text-align:left;font-family:inherit;transition:.16s}
.theme-tile:hover{border-color:var(--line2);transform:translateY(-1px)}
.theme-tile.on{border-color:var(--cyan);box-shadow:0 0 0 1px var(--cyan),0 6px 18px rgba(0,0,0,.16)}
.theme-swatch{width:31px;height:31px;border-radius:7px;flex:none;border:1px solid rgba(255,255,255,.18);position:relative;overflow:hidden}
.theme-swatch:after{content:"";position:absolute;left:4px;right:4px;bottom:4px;height:4px;border-radius:2px;background:rgba(255,255,255,.55)}
.theme-meta{min-width:0}
.theme-meta b{display:block;font-size:12px;line-height:1.2;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.theme-meta small{display:block;font-size:12px;color:var(--muted);margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.theme-check{position:absolute;right:5px;top:4px;font-size:12px;color:var(--cyan);display:none}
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
/* ==================== 大厅 · 投资指挥舱 ==================== */
#s-home{--home-gap:12px;--home-radius:14px}
.home-screen{display:flex;flex-direction:column;min-width:0}
/* .screen.on 的 display:block 优先级更高，必须显式恢复 flex，否则卡片贴在一起 */
.screen.on.home-screen{display:flex;flex-direction:column}
/* 不用 flex gap：兼容旧版 Chromium，避免 gap 不生效导致卡片贴住 */
#s-home > .card,#s-home > .home-split{margin-bottom:var(--home-gap)}
#s-home > :last-child{margin-bottom:0}
.home-card{padding:18px 20px;overflow:hidden}
.home-card>*{position:relative;z-index:1}
.home-head{display:flex;align-items:flex-start;justify-content:space-between;gap:12px;margin-bottom:12px}
.home-head-copy{min-width:0}
.home-kicker{font-size:12px;letter-spacing:1.8px;color:var(--dim);font-weight:600;text-transform:uppercase}
.home-head-title{font-size:14px;font-weight:700;color:#dcecff;display:flex;align-items:center;gap:7px;margin-top:3px;letter-spacing:.3px}
.home-head-title .dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan);flex:none}
.home-head-note{font-size:12px;color:var(--muted);text-align:right;line-height:1.6;max-width:42%}
.home-head-note b{color:var(--text);font-weight:600}
.home-head-link{font-size:12px;color:var(--cyan);cursor:pointer;white-space:nowrap;background:none;border:0;padding:2px;font-family:inherit}
.home-head-link:hover{text-decoration:underline}

/* hero */
.home-hero{display:grid;grid-template-columns:minmax(0,1.55fr) minmax(310px,.82fr);gap:20px;padding:20px 22px;
  background:linear-gradient(112deg,rgba(17,38,64,.96),rgba(8,16,29,.94) 62%),radial-gradient(620px 260px at 96% -10%,rgba(55,226,255,.18),transparent);}
.home-hero:after{content:"";position:absolute;right:-110px;top:-150px;width:420px;height:420px;border:1px solid rgba(55,226,255,.12);border-radius:50%;box-shadow:0 0 0 22px rgba(55,226,255,.025),0 0 0 54px rgba(55,226,255,.018);pointer-events:none}
.home-hero-copy,.home-hero-aside{position:relative;z-index:1;min-width:0}
.home-eyebrow{display:flex;align-items:center;gap:8px;flex-wrap:wrap;font-size:12px;color:var(--dim)}
.home-session{display:inline-flex;align-items:center;gap:6px;padding:4px 8px;border-radius:99px;border:1px solid rgba(32,211,164,.28);background:rgba(32,211,164,.07);color:var(--down);font-size:12px;font-weight:600}
.home-session i{width:6px;height:6px;border-radius:50%;background:currentColor;box-shadow:0 0 8px currentColor}
.home-session.closed{border-color:rgba(255,200,87,.25);background:rgba(255,200,87,.06);color:var(--gold)}
.home-session.closed i{box-shadow:none;opacity:.65}
.home-session.preopen{border-color:rgba(167,139,250,.28);background:rgba(167,139,250,.08);color:var(--purple)}
.home-date{letter-spacing:.4px}
.home-mode-tag{margin-left:auto;padding:3px 8px;border:1px solid var(--line);border-radius:6px;color:var(--muted);background:rgba(255,255,255,.03)}
.home-greeting h2{font-size:23px;line-height:1.25;letter-spacing:.6px;margin:10px 0 5px}
.home-greeting p{font-size:12px;color:var(--muted);line-height:1.65;max-width:620px}
.home-money{display:grid;grid-template-columns:minmax(0,1.15fr) minmax(280px,.85fr);gap:14px;align-items:stretch;margin-top:16px}
.home-equity{padding:12px 0 0;min-width:0}
.home-equity .he-k{font-size:12px;letter-spacing:1.6px;color:var(--dim);font-weight:600}
.home-equity .he-v{font-size:34px;line-height:1.12;font-weight:800;letter-spacing:.4px;margin-top:4px;color:#f1f7ff}
.home-equity .he-s{font-size:12px;color:var(--muted);margin-top:5px}
.home-money-side{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:7px;border-left:1px dashed rgba(90,140,200,.22);padding-left:14px}
.home-mini-stat{padding:9px 10px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.025);min-width:0}
.home-mini-stat span{display:block;font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-mini-stat b{display:block;font-size:15px;line-height:1.25;margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-mini-stat small{display:block;font-size:12px;color:var(--dim);line-height:1.35;margin-top:3px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-top:15px}
.home-actions .btn{font-size:12px;padding:8px 13px}
.home-actions .home-action-note{margin-left:auto;font-size:12px;color:var(--dim)}
.home-hero-aside{border-left:1px dashed rgba(90,140,200,.22);padding-left:18px;display:flex;flex-direction:column;justify-content:space-between;gap:12px}
.home-level{display:flex;align-items:center;gap:15px;min-width:0}
.home-ring{--p:12;width:116px;height:116px;flex:none;border-radius:50%;display:grid;place-items:center;position:relative;
  background:conic-gradient(var(--gold) calc(var(--p) * 1%),rgba(255,255,255,.08) 0);box-shadow:0 0 32px rgba(255,200,87,.08)}
.home-ring:after{content:"";position:absolute;inset:5px;border-radius:50%;background:var(--bg1);border:1px solid rgba(255,255,255,.07)}
.home-ring-core{position:relative;z-index:1;width:78%;height:78%;border-radius:50%;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;background:radial-gradient(circle at 40% 30%,rgba(255,200,87,.12),rgba(8,16,29,.96))}
.home-ring-core #tierIcon{font-size:24px;line-height:1}
.home-ring-core b{display:block;font-size:12px;color:var(--gold);margin-top:4px;font-weight:600;white-space:nowrap}
.home-level-copy{min-width:0;flex:1}
.home-level-copy .kicker{font-size:12px;letter-spacing:1.5px;color:var(--dim)}
.home-level-copy b#tierName{display:block;font-size:17px;letter-spacing:.4px;margin-top:3px}
.home-level-copy p#tierTip{font-size:12px;color:var(--muted);line-height:1.5;margin:5px 0 0}
.home-xp{height:5px;border-radius:99px;background:rgba(255,255,255,.07);overflow:hidden;margin-top:10px}
.home-xp i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--gold),#ff9f43);transition:width .35s}
.home-xp-label{display:flex;justify-content:space-between;gap:8px;font-size:12px;color:var(--dim);margin-top:4px}
.home-xp-label span:last-child{color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-aside-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:7px}
.home-aside-mini{padding:7px 8px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.022);min-width:0;cursor:default}
.home-aside-mini span{display:block;font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-aside-mini b{display:block;font-size:12px;margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-aside-mini.tap{cursor:pointer}
.home-aside-mini.tap:hover{border-color:rgba(55,226,255,.32);background:rgba(55,226,255,.05)}

/* market pulse */
.home-pulse-grid{display:grid;grid-template-columns:minmax(0,1.35fr) minmax(180px,.55fr) minmax(180px,.6fr) minmax(220px,.72fr);gap:12px;align-items:stretch}
.home-index-strip{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px;min-width:0}
.home-index-card{display:flex;flex-direction:column;justify-content:center;padding:8px 9px;border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.02);min-width:0}
.home-index-card .hi-top{display:flex;align-items:center;justify-content:space-between;gap:6px;font-size:12px;color:var(--muted);white-space:nowrap;overflow:hidden}
.home-index-card .hi-top b{font-size:12px;font-weight:600;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-index-card .hi-price{display:flex;align-items:baseline;gap:7px;margin-top:4px}
.home-index-card .hi-price b{font-size:16px;line-height:1.2}
.home-index-card .hi-price span{font-size:12px;font-weight:600}
.home-range{height:4px;border-radius:99px;background:rgba(255,255,255,.08);position:relative;margin-top:7px;overflow:visible}
.home-range i{position:absolute;left:0;top:0;bottom:0;border-radius:99px;background:linear-gradient(90deg,rgba(55,226,255,.35),var(--cyan));opacity:.6}
.home-range b{position:absolute;top:-2px;width:2px;height:8px;border-radius:2px;background:#fff;box-shadow:0 0 5px rgba(255,255,255,.7)}
.home-index-card .hi-meta{display:flex;justify-content:space-between;gap:4px;font-size:12px;color:var(--dim);margin-top:5px;white-space:nowrap;overflow:hidden}
.home-viz-card{border:1px solid var(--line);border-radius:10px;background:rgba(255,255,255,.018);padding:8px 12px;min-width:0;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:2px}
.home-viz-card .viz-k{font-size:12px;letter-spacing:1px;color:var(--dim);align-self:flex-start}
.home-viz-host{width:100%;display:flex;justify-content:center;min-height:0;align-items:center}
.home-breadth-body{width:100%;display:flex;align-items:center;justify-content:center;gap:12px}
.home-breadth-host{width:auto;flex:0 0 82px}
.home-breadth-legend{width:auto;flex:1 1 auto;max-width:112px;min-width:0;display:grid;gap:2px;margin-top:0}
.home-breadth-legend .bl-row{display:grid;grid-template-columns:8px 1fr auto;align-items:center;gap:4px;font-size:12px;color:var(--muted);line-height:1.3}
.home-breadth-legend .bl-row i{width:6px;height:6px;border-radius:2px;background:currentColor}
.home-breadth-legend .bl-row b{font-size:12px;color:var(--text);font-weight:600}
.home-gauge-host{width:100%;min-height:0;display:flex;justify-content:center}
.home-gauge-label{display:flex;align-items:center;justify-content:center;gap:5px;font-size:12px;color:var(--muted)}
.home-gauge-label b{font-size:12px;color:var(--gold)}
.home-pulse-stats{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;min-width:0;align-content:start}
.home-pulse-stats .hp{display:flex;align-items:baseline;gap:5px;padding:7px 9px;border:1px solid var(--line);border-radius:9px;background:rgba(255,255,255,.018);min-width:0;overflow:hidden}
.home-pulse-stats .hp span{font-size:12px;color:var(--dim);white-space:nowrap;flex:none}
.home-pulse-stats .hp b{font-size:13px;white-space:nowrap}
.home-pulse-stats .hp small{font-size:12px;color:var(--dim);white-space:nowrap;flex:none}

/* market fund flow */
.home-flow{margin-top:14px;border-top:1px solid var(--line);padding-top:12px}
.home-flow-head{display:flex;align-items:baseline;justify-content:space-between;gap:10px;flex-wrap:wrap;margin-bottom:9px}
.home-flow-title{display:flex;align-items:baseline;gap:8px;min-width:0}
.home-flow-title b{font-size:13px;font-weight:600;color:var(--text);letter-spacing:.5px}
.home-flow-title span{font-size:12px;color:var(--dim);letter-spacing:1px}
.home-flow-sum{font-size:12px;color:var(--muted);line-height:1.6}
.home-flow-sum b{font-size:13px;font-weight:600}
.home-flow-grid{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:10px}
.home-flow-cell{border:1px solid var(--line);border-radius:9px;background:rgba(255,255,255,.018);padding:9px 10px;min-width:0}
.home-flow-cell .hf-k{display:flex;align-items:baseline;justify-content:space-between;gap:6px;font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden}
.home-flow-cell .hf-k b{font-size:12px;font-weight:500;color:var(--muted)}
.home-flow-cell .hf-v{display:flex;align-items:baseline;gap:6px;margin-top:5px;font-size:14px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-flow-cell .hf-v small{font-size:12px;font-weight:400}
.home-flow-bar{height:5px;border-radius:99px;background:rgba(255,255,255,.06);margin-top:8px;position:relative;overflow:hidden}
.home-flow-bar.pos{background:linear-gradient(90deg,rgba(255,255,255,.025) 0 49.5%,rgba(255,107,122,.09) 50% 100%)}
.home-flow-bar.neg{background:linear-gradient(90deg,rgba(32,211,164,.09) 0 50%,rgba(255,255,255,.025) 50.5% 100%)}
.home-flow-bar i{position:absolute;top:0;bottom:0;border-radius:99px}
.home-flow-bar i.up{left:50%;background:linear-gradient(90deg,rgba(255,107,122,.45),var(--up))}
.home-flow-bar i.down{right:50%;background:linear-gradient(270deg,rgba(32,211,164,.45),var(--down))}
.home-flow-bar u{position:absolute;left:50%;top:-2px;bottom:-2px;width:1px;background:rgba(255,255,255,.5)}
.home-flow-bar u:after{content:'';position:absolute;left:-2px;top:50%;width:5px;height:5px;margin-top:-2.5px;border-radius:50%;background:rgba(255,255,255,.6)}
@media(max-width:1400px){.home-flow-grid{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:760px){.home-flow-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}

/* split panels */
.home-split{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:var(--home-gap);align-items:start}
.home-split>.home-card{min-width:0}
.home-curve-metrics{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:6px;margin-bottom:8px}
.home-metric{padding:7px 9px;border:1px solid var(--line);border-radius:8px;background:rgba(255,255,255,.018);min-width:0}
.home-metric span{display:block;font-size:12px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-metric b{display:block;font-size:13px;margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-chart-shell{height:244px;position:relative;border:1px solid rgba(86,140,210,.10);border-radius:10px;background:linear-gradient(180deg,rgba(55,226,255,.025),transparent 65%);padding:4px 2px 0}
.home-chart-shell .chart-host{height:100%}
.home-alloc-body{display:flex;align-items:stretch;gap:12px;min-height:148px}
.home-alloc-donut{width:142px;height:142px;flex:none;align-self:center}
.home-alloc-columns{flex:1;min-width:0;display:grid;grid-template-columns:minmax(0,1fr) 342px;column-gap:50px;align-items:stretch}
.home-alloc-legend{min-width:0;display:flex;flex-direction:column;justify-content:space-between;gap:0}
.home-alloc-row{display:grid;grid-template-columns:8px minmax(0,1fr) auto;gap:6px;align-items:center;font-size:12px;color:var(--muted);padding:4px 0;border-bottom:1px solid rgba(86,140,210,.08)}
.home-alloc-row:last-child{border-bottom:0;padding-bottom:0}
.home-alloc-row i{width:7px;height:7px;border-radius:2px;background:currentColor}
.home-alloc-row b{display:block;color:var(--text);font-size:12px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-alloc-row small{display:block;color:var(--dim);font-size:12px;margin-top:1px;line-height:1.25}
.home-alloc-row em{font-style:normal;font-size:12px;color:var(--text);font-weight:600}
.home-alloc-note{font-size:12px;color:var(--dim);line-height:1.55;margin-top:6px;padding-top:6px;border-top:1px dashed var(--line)}
.home-alloc-note b{color:var(--muted);font-weight:600}
.home-alloc-kpis{min-width:0;display:flex;flex-direction:column;justify-content:space-between;gap:0;margin-top:0;padding:0 0 0 14px;border-top:0;border-left:1px dashed var(--line);flex-wrap:nowrap}
.home-alloc-kpi{flex:1;display:grid;grid-template-columns:minmax(0,1fr) auto;grid-template-rows:auto auto;align-content:center;column-gap:8px;min-width:0;padding:3px 0;border:0;border-bottom:1px solid rgba(86,140,210,.08);background:none}
.home-alloc-kpi:last-child{border-bottom:0}
.home-alloc-kpi span{grid-row:1/3;align-self:center;display:block;font-size:11px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;line-height:1.3}
.home-alloc-kpi b{grid-column:2;grid-row:1;display:block;font-size:12px;color:var(--text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;text-align:right;line-height:1.35}
.home-alloc-kpi small{grid-column:2;grid-row:2;display:block;font-size:11px;color:var(--muted);margin-left:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;text-align:right;line-height:1.3}
.home-alloc-holdings{margin-top:5px;padding-top:5px;border-top:1px dashed var(--line)}
.home-alloc-hold-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:2px}
.home-alloc-hold-head b{font-size:11px;color:var(--muted);font-weight:600;letter-spacing:.4px}
.home-alloc-hold-head span{font-size:11px;color:var(--dim)}
.home-alloc-hold-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1px 12px}
.home-alloc-hold-card{display:grid;grid-template-columns:minmax(0,1fr) 42px 60px 48px;gap:5px;align-items:center;min-width:0;padding:3px 0;border-bottom:1px solid rgba(86,140,210,.08)}
.home-alloc-hold-card:last-child{border-bottom:0}
.home-alloc-hold-name{min-width:0}
.home-alloc-hold-name b{display:inline;font-size:11px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-alloc-hold-name small{display:inline;font-size:11px;color:var(--dim);margin-left:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-alloc-hold-w{font-size:11px;color:var(--muted);text-align:right;white-space:nowrap}
.home-alloc-hold-val{font-size:11px;color:var(--text);text-align:right;white-space:nowrap}
.home-alloc-hold-pnl{font-size:11px;text-align:right;white-space:nowrap}
.home-alloc-empty{font-size:11px;color:var(--dim);padding:5px 0}

/* opportunity */
.home-opp-card{display:flex;flex-direction:column;min-height:0;overflow:hidden}
.home-opp-list{display:flex;flex-direction:column;gap:3px;flex:1 1 auto;min-height:0;overflow-y:auto;overscroll-behavior:contain;padding-right:5px}
.home-opp-row{display:grid;grid-template-columns:24px minmax(0,1.18fr) 72px 82px 72px;gap:8px;align-items:center;padding:8px 7px;border-bottom:1px solid rgba(86,140,210,.08);border-radius:7px;cursor:pointer;transition:.14s;min-width:0}
.home-opp-row:last-child{border-bottom:0}
.home-opp-row:hover{background:rgba(55,226,255,.045)}
.home-opp-rank{font-size:12px;color:var(--dim);font-weight:700;text-align:center}
.home-opp-name{min-width:0}
.home-opp-name b{display:block;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-opp-name small{display:flex;align-items:center;flex-wrap:wrap;font-size:12px;color:var(--dim);margin-top:3px;white-space:normal;overflow:visible;text-overflow:clip;line-height:1.5}
.home-opp-meta .opp-tag{flex:none;white-space:nowrap}
.home-opp-meta .opp-tag{max-width:none;overflow:visible;text-overflow:clip;padding:1px 5px;margin:0 6px 3px 0}
.home-opp-meta .opp-tag.opt{color:var(--muted)}
.home-opp-meta .opp-tag + .opp-tag:before{content:"·";color:rgba(125,140,168,.55);margin:0 5px}
.home-opp-meta .opp-tag + .opp-tag:before{content:none;margin:0}
.home-opp-price{text-align:right;white-space:nowrap}
.home-opp-price b{display:block;font-size:12px}
.home-opp-price span{display:block;font-size:12px;margin-top:2px}
.home-opp-score{min-width:0}
.home-opp-score .score-top{display:flex;align-items:center;justify-content:flex-end;gap:4px;font-size:12px;color:var(--muted)}
.home-opp-score .score-top b{font-size:12px;color:var(--cyan);font-weight:700}
.home-opp-score .score-track{height:4px;border-radius:99px;background:rgba(255,255,255,.07);overflow:hidden;margin-top:4px}
.home-opp-score .score-track i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--cyan),var(--blue))}
.home-opp-exp{text-align:right;white-space:nowrap;font-size:12px;color:var(--muted)}
.home-opp-exp b{display:block;font-size:12px;color:var(--up);font-weight:600;margin-bottom:2px}
.home-opp-exp span{font-size:12px;color:var(--dim)}
.home-opp-action{text-align:right;white-space:nowrap}
.home-opp-action .badge{display:inline-block;padding:3px 6px;border-radius:5px;font-size:12px;border:1px solid rgba(55,226,255,.22);background:rgba(55,226,255,.06);color:var(--cyan)}
.home-opp-action .badge.growth{border-color:rgba(255,200,87,.25);background:rgba(255,200,87,.06);color:var(--gold)}
.home-opp-action .badge.watch{border-color:var(--line);background:rgba(255,255,255,.03);color:var(--muted)}
.home-empty{min-height:160px;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:6px;text-align:center;padding:16px;border:1px dashed rgba(86,140,210,.18);border-radius:10px;background:rgba(255,255,255,.012)}
.home-empty .he-icon{width:34px;height:34px;border-radius:50%;display:grid;place-items:center;border:1px solid var(--line);background:rgba(55,226,255,.05);color:var(--cyan);font-size:16px}
.home-empty b{font-size:12px;color:var(--text)}
.home-empty span{font-size:12px;color:var(--dim);line-height:1.6;max-width:300px}
.home-empty button{margin-top:2px;font-size:12px;padding:5px 10px}

/* sector heat */
.home-sector-stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px;margin-bottom:9px}
.home-sector-stats .ss{padding:6px 8px;border:1px solid rgba(255,255,255,.07);border-radius:7px;background:rgba(255,255,255,.018);min-width:0}
.home-sector-stats .ss span{display:block;font-size:11px;color:var(--dim);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-sector-stats .ss b{display:block;font-size:12px;font-weight:700;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-sector-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:9px}
.home-sector-tile{padding:8px 9px;border:1px solid rgba(255,255,255,.08);border-radius:8px;min-width:0;cursor:default;display:flex;flex-direction:column;gap:3px}
.home-sector-tile .st-top{display:flex;justify-content:space-between;gap:5px;align-items:baseline;min-width:0}
.home-sector-tile .st-name{font-size:12px;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-sector-tile .st-pct{font-size:12px;font-weight:700;white-space:nowrap}
.home-sector-tile .st-sub{display:flex;justify-content:space-between;gap:6px;font-size:11px;color:var(--muted);min-width:0}
.home-sector-tile .st-sub span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-sector-tile .st-leader{display:flex;justify-content:space-between;gap:5px;font-size:11px;color:var(--muted);min-width:0}
.home-sector-tile .st-leader span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-sector-tile .st-leader b{font-weight:600;white-space:nowrap}
.home-sector-tile .st-flow{display:flex;justify-content:space-between;gap:5px;font-size:11px;color:var(--dim);min-width:0}
.home-sector-tile .st-flow span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-sector-tile .st-flow b{font-weight:600;white-space:nowrap}
.home-concept-head{display:flex;justify-content:space-between;gap:8px;align-items:center;margin-top:10px;padding-top:8px;border-top:1px dashed var(--line);font-size:11px;color:var(--dim)}
.home-concept-head b{font-size:11px;font-weight:600;color:var(--muted)}
.home-concept-strip{display:grid;grid-template-columns:repeat(auto-fit,minmax(188px,1fr));gap:6px;margin-top:6px}
.home-concept-card{padding:6px 8px;border:1px solid rgba(255,255,255,.08);border-radius:8px;background:rgba(255,255,255,.02);min-width:0}
.home-concept-card .cc-top{display:flex;align-items:baseline;justify-content:space-between;gap:6px}
.home-concept-card .cc-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-size:12px;font-weight:600;color:var(--text)}
.home-concept-card .cc-top b{flex:none;font-size:12px;font-variant-numeric:tabular-nums}
.home-concept-card .cc-sub{display:flex;justify-content:space-between;gap:6px;margin-top:3px;font-size:11px;color:var(--dim)}
.home-concept-card .cc-sub span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-concept-card .cc-leader{display:flex;justify-content:space-between;gap:6px;margin-top:2px;font-size:11px;color:var(--muted)}
.home-concept-card .cc-leader span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-concept-card .cc-leader b{flex:none;font-variant-numeric:tabular-nums}
.home-sector-note{font-size:11px;color:var(--dim);margin-top:8px;line-height:1.5}

/* positions */
.home-pos-summary{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:8px}
.home-pos-summary .ps{flex:1;min-width:95px;padding:6px 8px;border:1px solid var(--line);border-radius:7px;background:rgba(255,255,255,.018)}
.home-pos-summary .ps span{display:block;font-size:12px;color:var(--dim)}
.home-pos-summary .ps b{display:block;font-size:12px;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-pos-table{max-height:clamp(260px,38vh,440px);overflow:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}
.home-pos-table table{min-width:430px}
.home-pos-table th,.home-pos-table td{padding:6px 4px}
.home-pos-table .name b{font-size:12px;font-weight:500;white-space:nowrap}
.home-pos-table .name small{display:block;font-size:12px;color:var(--dim);margin-top:1px}
.home-pos-table .weight-cell{min-width:78px}
.home-pos-table .weight-cell .home-weight{height:3px;border-radius:99px;background:rgba(255,255,255,.07);margin-top:3px;overflow:hidden}
.home-pos-table .weight-cell .home-weight i{display:block;height:100%;border-radius:99px;background:var(--cyan);opacity:.72}
.home-pos-table .profit{font-weight:600;white-space:nowrap}

/* race */
.home-race-top{display:flex;align-items:center;gap:10px;padding:8px 9px;border:1px solid var(--line);border-radius:9px;background:linear-gradient(120deg,rgba(255,200,87,.08),rgba(255,255,255,.015));margin-bottom:8px}
.home-rank-badge{width:42px;height:42px;border-radius:50%;display:grid;place-items:center;border:1px solid rgba(255,200,87,.35);background:radial-gradient(circle at 35% 30%,rgba(255,200,87,.28),rgba(255,200,87,.04));font-size:17px;flex:none}
.home-race-top .rc-copy{min-width:0}
.home-race-top .rc-copy b{display:block;font-size:12px}
.home-race-top .rc-copy small{display:block;font-size:12px;color:var(--muted);margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.home-rank-list{display:flex;flex-direction:column;gap:1px}
.home-rank-scroll{max-height:clamp(120px,18vh,220px);overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}
.home-rank-row{display:grid;grid-template-columns:20px 1fr auto;align-items:center;gap:6px;font-size:12px;padding:3px 2px;color:var(--muted);min-width:0}
.home-rank-row .rk{color:var(--dim);font-size:12px}
.home-rank-row .rn{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-rank-row .rr{font-weight:600;white-space:nowrap}
.home-task-box{margin-top:9px;padding-top:8px;border-top:1px dashed var(--line)}
.home-task-head{display:flex;justify-content:space-between;align-items:center;gap:6px;font-size:12px;color:var(--muted);margin-bottom:5px}
.home-task-head b{font-size:12px;color:var(--text)}
.home-task-progress{height:4px;border-radius:99px;background:rgba(255,255,255,.07);overflow:hidden;margin-bottom:6px}
.home-task-progress i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--cyan),var(--purple));transition:width .35s}
.home-task-list{display:grid;gap:2px;max-height:clamp(120px,24vh,240px);overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-right:4px}
.home-task-row{display:grid;grid-template-columns:14px minmax(0,1fr) auto;align-items:center;gap:5px;font-size:12px;color:var(--dim);min-width:0}
.home-task-row .tk{color:var(--muted);font-size:12px}
.home-task-row.done .tk{color:var(--down)}
.home-task-row span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.home-task-row b{font-size:12px;color:var(--dim);font-weight:500;white-space:nowrap}


@media(max-width:1440px){
  .home-alloc-columns{grid-template-columns:minmax(0,1fr) 280px;column-gap:40px}
  .home-pulse-grid{grid-template-columns:minmax(0,1.3fr) minmax(180px,.55fr) minmax(180px,.6fr) minmax(215px,.72fr)}
  .home-hero{grid-template-columns:minmax(0,1.45fr) minmax(290px,.8fr)}
}
@media(max-width:1220px){
  .home-pulse-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .home-index-strip{grid-column:1/-1}
  .home-pulse-stats{grid-column:1/-1;grid-template-columns:repeat(6,minmax(0,1fr))}
  .home-hero{grid-template-columns:minmax(0,1fr)}
  .home-hero-aside{border-left:0;border-top:1px dashed rgba(90,140,200,.22);padding-left:0;padding-top:14px;display:grid;grid-template-columns:minmax(220px,1fr) minmax(250px,1fr);align-items:center}
  .home-level{align-self:center}
  .home-aside-grid{grid-template-columns:repeat(4,minmax(0,1fr))}
}
@media(max-width:1080px){
  .home-split{grid-template-columns:minmax(0,1fr)}
  .home-alloc-body{min-height:128px}
  .home-money{grid-template-columns:1fr}
  .home-money-side{border-left:0;border-top:1px dashed rgba(90,140,200,.22);padding-left:0;padding-top:10px}
}
@media(max-width:880px){
  .home-money{grid-template-columns:1fr}
  .home-money-side{border-left:0;border-top:1px dashed rgba(90,140,200,.22);padding-left:0;padding-top:10px}
  .home-pulse-grid{grid-template-columns:1fr 1fr}
  .home-index-strip{grid-column:1/-1}
  .home-pulse-stats{grid-column:1/-1;grid-template-columns:repeat(3,minmax(0,1fr))}
  .home-hero-aside{grid-template-columns:1fr}
  .home-aside-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .home-curve-metrics{grid-template-columns:repeat(2,minmax(0,1fr))}
  .home-opp-row{grid-template-columns:24px minmax(0,1fr) 65px 72px}
  .home-opp-score{display:none}
  .home-sector-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .home-sector-stats{grid-template-columns:repeat(2,minmax(0,1fr))}
}
@media(max-width:620px){
  .home-card{padding:13px 13px}
  .home-hero{padding:16px 14px}
  .home-money-side{grid-template-columns:repeat(2,minmax(0,1fr))}
  .home-pulse-grid{grid-template-columns:1fr}
  .home-pulse-stats{grid-template-columns:repeat(2,minmax(0,1fr))}
  .home-index-strip{grid-template-columns:1fr}
  .home-opp-row{grid-template-columns:20px minmax(0,1fr) 70px}
  .home-opp-score{display:none}
  .home-opp-action{display:none}
  .home-alloc-body{flex-direction:column;align-items:flex-start}
  .home-alloc-donut{width:128px;height:128px;align-self:center}
  .home-alloc-columns{width:100%;display:flex;flex-direction:column;gap:10px}
  .home-alloc-hold-grid{grid-template-columns:1fr}
  .home-alloc-hold-card{grid-template-columns:minmax(0,1fr) 36px 54px 44px}
  .home-alloc-kpis{width:100%;min-width:0;flex:none;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 14px;padding:8px 0 0;border-left:0;border-top:1px dashed var(--line)}
  .home-alloc-kpi{border-bottom:0;padding:4px 0}
  .home-sector-grid{grid-template-columns:1fr 1fr}
  .home-alloc-legend{width:100%}
  .home-head-note{max-width:48%;font-size:12px}
}

/* ===== 页面级标题与空态（v7.5.0 全站统一） ===== */
.page-head{display:flex;align-items:flex-end;gap:16px;flex-wrap:wrap;padding:2px 2px 12px;border-bottom:1px solid var(--line);margin-bottom:14px}
.page-head .ph-copy{flex:1;min-width:260px}
.page-head .ph-kicker{font-size:11px;color:var(--dim);letter-spacing:1.6px;margin-bottom:4px}
.page-head h2{font-size:18px;font-weight:800;letter-spacing:.4px;margin:0;color:#eaf3ff}
.page-head .ph-sub{font-size:11px;color:var(--muted);line-height:1.75;margin-top:5px;max-width:960px}
.page-head .ph-side{margin-left:auto;display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.empty b{display:block;font-size:12px;color:#cfe1f6;margin-bottom:3px}
.empty span{display:block;font-size:11px;line-height:1.7;color:var(--muted)}
.empty.err b{color:#ffb0b8}
.empty.err span{color:#e79aa2}

/* 窄屏卡片头：说明独占一行，避免与右侧操作区互相挤压（v7.6.2） */
@media(max-width:1180px){
  .sec-head{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:3px 10px;align-items:start}
  .sec-head h3{grid-column:1;grid-row:1}
  .sec-head .side{grid-column:2;grid-row:1}
  .sec-head .sub{grid-column:1/-1;grid-row:2}
}

/* 页头尺寸变体与 cockpit 适配（v7.6.0） */
.page-head.ph-lg h2{font-size:22px}
.mkt-top.page-head h2,.news-head.page-head h2{font-size:24px}
.home-pagehead{border-bottom:0;padding:0;margin-bottom:0;align-items:flex-start}
.home-pagehead .ph-copy{min-width:0}
.home-pagehead .ph-side{margin-left:0}
.home-pagehead .home-eyebrow{letter-spacing:0}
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
      <div class="hint" style="margin:4px 0 14px;line-height:1.8">创建后自动发放 10 万初始资金；进入设置可配置头像、决策模式，并在「资金管理」继续追加资金。</div>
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
    <div class="nav-item" data-s="ai" onclick="go('ai')">
      <svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="4"/><path d="M9 9h.01M15 9h.01M9 15h6"/></svg><span>AI</span></div>
    <div class="nav-item" data-s="portfolio" onclick="go('portfolio')">
      <svg viewBox="0 0 24 24"><rect x="3" y="6" width="18" height="14" rx="2"/><path d="M8 6V4h8v2M3 12h18"/></svg><span>持仓</span></div>
    <div class="nav-item" data-s="report" onclick="go('report')">
      <svg viewBox="0 0 24 24"><path d="M4 20V4M4 20h16"/><path d="M8 16v-5M12 16V8M16 16v-3"/></svg><span>报表</span></div>
    <div class="nav-item" data-s="daily" onclick="go('daily')">
      <svg viewBox="0 0 24 24"><rect x="5" y="4" width="14" height="16" rx="2"/><path d="M9 3v3M15 3v3M8 10h8M8 14h8M8 18h5"/></svg><span>复盘</span></div>
    <div class="nav-item" data-s="interact" onclick="go('interact')">
      <svg viewBox="0 0 24 24"><path d="M4 5h16v11H9l-5 4z"/><path d="M8 9h8M8 12h5"/></svg><span>交互</span></div>
    <div class="nav-item" data-s="proof" onclick="go('proof')">
      <svg viewBox="0 0 24 24"><path d="M5 3h9l5 5v13H5z"/><path d="M14 3v5h5M8 13l2.5 2.5L16 10"/></svg><span>证据</span></div>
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
    <section class="screen on home-screen" id="s-home">
      <div class="card home-hero">
        <div class="home-hero-copy">
          <div class="page-head home-pagehead">
            <div class="ph-copy">
              <div class="home-eyebrow ph-kicker">
                <span class="home-session" id="homeSession"><i></i><span id="homeSessionText">读取中</span></span>
                <span class="home-date" id="homeDate">--</span>
              </div>
              <div class="home-greeting">
                <h2 id="heroTitle">欢迎回来，玩家</h2>
                <p class="ph-sub" id="heroDesc">这里是你的投资战场。行情与真实 A 股同步，每天 15:05 结算天梯排名。</p>
              </div>
            </div>
            <div class="ph-side"><span class="home-mode-tag" id="homeModeTag">建议模式</span></div>
          </div>
          <div class="home-money">
            <div class="home-equity">
              <div class="he-k">总资产 / TOTAL EQUITY</div>
              <div class="he-v num" id="kEquity">--</div>
              <div class="he-s" id="kEquitySub">现金 + 持仓市值</div>
            </div>
            <div class="home-money-side">
              <div class="home-mini-stat"><span>今日盈亏</span><b class="num" id="kPnl">--</b><small id="kPnlSub">较昨日收盘</small></div>
              <div class="home-mini-stat"><span>累计收益率</span><b class="num" id="kReturn">--</b><small>对累计投入本金</small></div>
              <div class="home-mini-stat"><span>天梯排名</span><b class="num" id="kRank">--</b><small id="kRankSub">每日 15:05 结算</small></div>
            </div>
          </div>
          <div class="home-actions">
            <button class="btn btn-primary" onclick="go('trade')">进入交易</button>
            <button class="btn btn-ghost" onclick="go('ai')">AI 决策中心</button>
            <button class="btn btn-ghost" onclick="askAI()">生成今日建议</button>
            <span class="home-action-note">行情只读 · 交易需在交易页确认</span>
          </div>
        </div>
        <div class="home-hero-aside">
          <div class="home-level">
            <div class="home-ring" id="tierRing" style="--p:12" data-chart-tip="段位进度 · 加载中…">
              <div class="home-ring-core"><span id="tierIcon">🥉</span><small>赛季</small></div>
            </div>
            <div class="home-level-copy">
              <div class="kicker">赛季段位 / SEASON</div>
              <b id="tierName">青铜交易员</b>
              <p id="tierTip">累计盈利解锁更高段位</p>
              <div class="home-xp"><i id="xpBar" style="width:12%"></i></div>
              <div class="home-xp-label"><span>赛季进度</span><span id="xpTxt">--</span></div>
            </div>
          </div>
          <div class="home-aside-grid">
            <div class="home-aside-mini tap" onclick="openTasksModal()"><span>今日任务</span><b id="homeHeroTasks">0/5</b></div>
            <div class="home-aside-mini"><span>天梯排名</span><b id="homeHeroRank">--</b></div>
            <div class="home-aside-mini"><span>持仓占用</span><b id="homeHeroPosition">--</b></div>
            <div class="home-aside-mini"><span>下次结算</span><b>15:05</b></div>
          </div>
        </div>
      </div>

      <div class="card home-card home-pulse">
        <div class="home-head">
          <div class="home-head-copy">
            <div class="home-kicker">MARKET PULSE / 市场全景</div>
            <div class="home-head-title"><span class="dot"></span>今日市场脉搏</div>
          </div>
          <div class="home-head-note"><b id="homeMarketSession">闭市</b> · <span id="homeMarketMeta">数据加载中…</span></div>
        </div>
        <div class="home-pulse-grid">
          <div class="home-index-strip" id="homeIndex"></div>
          <div class="home-viz-card">
            <div class="viz-k">涨跌分布 / BREADTH</div>
            <div class="home-breadth-body">
              <div class="home-viz-host home-breadth-host" id="homeBreadth"></div>
              <div class="home-breadth-legend" id="homeBreadthLegend"></div>
            </div>
          </div>
          <div class="home-viz-card">
            <div class="viz-k">市场温度 / CLIMATE</div>
            <div class="home-gauge-host" id="homeGauge"></div>
            <div class="home-gauge-label">温度 <b id="homeTempLabel">--</b></div>
          </div>
          <div class="home-pulse-stats" id="homePulseStats"></div>
        </div>
        <div class="home-flow" id="homeFlow"></div>
      </div>

      <div class="home-split">
        <div class="card home-card home-curve-card">
          <div class="home-head">
            <div class="home-head-copy">
              <div class="home-kicker">NET ASSET / 资产轨迹</div>
              <div class="home-head-title"><span class="dot"></span>资产曲线</div>
            </div>
            <div class="home-head-note">按交易日日切记录 · <span id="homeCurveDays">--</span></div>
          </div>
          <div class="home-curve-metrics" id="homeCurveMetrics"></div>
          <div class="home-chart-shell"><div class="chart-host" id="assetCurve"></div></div>
        </div>
        <div class="card home-card home-alloc-card">
          <div class="home-head">
            <div class="home-head-copy">
              <div class="home-kicker">CAPITAL MIX / 资金结构</div>
              <div class="home-head-title"><span class="dot"></span>现金与持仓</div>
            </div>
            <div class="home-head-note" id="homeAllocMeta">--</div>
          </div>
          <div class="home-alloc-body">
            <div class="home-alloc-donut" id="homeAllocation"></div>
            <div class="home-alloc-columns">
              <div class="home-alloc-legend" id="homeAllocLegend"></div>
              <div class="home-alloc-kpis" id="homeAllocKpis"></div>
            </div>
          </div>
          <div class="home-alloc-holdings" id="homeAllocHoldings"></div>
          <div class="home-alloc-note" id="homeAllocNote">--</div>
        </div>
      </div>

      <div class="home-split">
        <div class="card home-card home-pos-card">
          <div class="home-head">
            <div class="home-head-copy">
              <div class="home-kicker">POSITIONS / 账户持仓</div>
              <div class="home-head-title"><span class="dot"></span>持仓雷达</div>
            </div>
            <div class="home-head-note" id="homePosMeta">--</div>
          </div>
          <div class="home-pos-summary" id="homePosSummary"></div>
          <div class="home-pos-table" id="homePos"><div class="home-empty"><b>暂无持仓</b><span>先在 AI 今日优选或交易页选择标的。</span></div></div>
        </div>
        <div class="card home-card home-race-card">
          <div class="home-head">
            <div class="home-head-copy">
              <div class="home-kicker">RANK & QUESTS / 赛季进度</div>
              <div class="home-head-title"><span class="dot"></span>天梯与今日任务</div>
            </div>
            <div class="home-head-note"><button class="home-head-link" onclick="go('rank')">完整榜单 →</button></div>
          </div>
          <div class="home-race-top" id="homeRaceTop"></div>
          <div class="home-rank-list home-rank-scroll" id="homeRankList"></div>
          <div class="home-task-box">
            <div class="home-task-head"><b>今日任务</b><span id="homeTaskDone">0/5</span></div>
            <div class="home-task-progress"><i id="homeTaskBar" style="width:0%"></i></div>
            <div class="home-task-list" id="homeTaskList"></div>
          </div>
        </div>
      </div>


      <div class="home-split">
        <div class="card home-card home-opp-card">
          <div class="home-head">
            <div class="home-head-copy">
              <div class="home-kicker">AI OPPORTUNITIES / 全市场扫描</div>
              <div class="home-head-title"><span class="dot"></span>AI 今日优选</div>
            </div>
            <div class="home-head-note"><span id="homeOppMeta">正在扫描全市场…</span> <button class="home-head-link" onclick="loadAIOpportunities(true)" title="按最新行情与 AI 分析刷新 50 只优选">刷新</button></div>
          </div>
          <div class="home-opp-list" id="homeOppList"></div>
        </div>
        <div class="card home-card home-sector-card">
          <div class="home-head">
            <div class="home-head-copy">
              <div class="home-kicker">SECTOR HEAT / 行业风向</div>
              <div class="home-head-title"><span class="dot"></span>行业温度</div>
            </div>
            <div class="home-head-note" id="homeSectorMeta">数据加载中…</div>
          </div>
          <div class="home-sector-stats" id="homeSectorStats"></div>
          <div class="home-sector-grid" id="homeSectors"></div>
          <div class="home-concept-head"><span>CONCEPT WIND / 概念风向</span><b id="homeConceptMeta">--</b></div>
          <div class="home-concept-strip" id="homeConcepts"></div>
          <div class="home-sector-note">色块深浅代表行业平均涨跌幅；按平均涨幅从高到低展示前 20 个热门行业，卡片补充排名、成分家数、平均成分成交额、领涨龙头、龙头超额与成交额。</div>
        </div>
      </div>

      </section>

    <!-- ========== 行情面板 ========== -->
    {{MARKET_HTML}}

    <!-- ========== 资讯 ========== -->
    <section class="screen" id="s-news">
      <div class="news-shell">
        <div class="card news-head page-head ph-lg">
          <div class="news-head-copy ph-copy">
            <div class="news-kicker ph-kicker">MARKET INTELLIGENCE / 多源实时聚合</div>
            <h2>资讯中心</h2>
            <p class="ph-sub">全国中文财经媒体 · 板块分层 · 多源核验 · 来源可靠性巡检</p>
          </div>
          <div class="news-head-actions ph-side">
            <span class="news-countdown" id="newsCountdown">--:--</span>
            <button class="btn btn-ghost mini" onclick="loadNews(true)">立即刷新</button>
          </div>
        </div>
        <div class="auto-grid news-stats" id="newsStats"></div>
        <div class="card news-main">
          <div class="sec-head"><h3><span class="dot"></span>资讯流</h3>
            <span class="sub">按可靠性、时效或多源确认排序；自选股相关优先，点标题在站内阅读。</span></div>
          <div class="news-toolbar">
            <div class="news-tabs" id="newsTabs"></div>
            <div class="news-controls">
              <select class="input news-select" id="newsSort" onchange="newsSetSort(this.value)" title="排序方式">
                <option value="reliable">最可靠优先</option>
                <option value="latest">最新优先</option>
                <option value="corroborated">多源确认优先</option>
              </select>
              <label class="news-toggle"><input type="checkbox" class="ui-check" id="newsPersonal" checked onchange="newsToggle('personal',this.checked)">自选优先</label>
              <label class="news-toggle"><input type="checkbox" class="ui-check" id="newsUnread" onchange="newsToggle('unread',this.checked)">只看未读</label>
              <div class="news-search"><input class="input" id="newsSearch" placeholder="搜索标题、摘要、媒体或股票" oninput="newsOnSearch(this.value)"></div>
            </div>
          </div>
          <div class="news-status" id="newsStatus"></div>
          <div class="auto-grid news-grid" id="newsSections"><div class="hint">正在拉取多源资讯…</div></div>
        </div>
        <div class="auto-grid news-insight" id="newsInsight">
          <div class="card news-panel news-events-panel" id="newsEvents"></div>
          <div class="card news-panel news-reco-panel" id="newsRecommended"></div>
        </div>
        <div class="card news-channels-card" id="newsChannelsCard">
          <div class="news-src-head"><h3><span class="dot"></span>独立频道</h3><span class="news-src-sub">公告 / 研报 / 宏观日历</span></div>
          <div class="auto-grid news-channel-grid" id="newsChannels"><div class="hint">正在整理独立频道…</div></div>
        </div>
        <div class="card news-source-card" id="newsSourcePanel"></div>
        <div class="hint">资讯来自平台已发布来源，可在「设置 → 数据与来源」调整偏好；点击标题在站内阅读正文与摘要，原文链接保留在弹窗内。可靠性由来源层级与多源核验综合计算。</div>
      </div>
    </section>

    <!-- ========== 交易 ========== -->
    <section class="screen" id="s-trade">
      <div class="page-head ph-lg">
        <div class="ph-copy">
          <div class="ph-kicker">TRADE / 交易执行</div>
          <h2>交易大厅</h2>
          <div class="ph-sub">行情只读；买卖由 AI 决策执行。建议模式需你确认，自主模式按策略、风控与授权自动下单，每笔都留痕。</div>
        </div>
        <div class="ph-side"><span class="badge b-mute">T+1 · 涨跌停不可成交</span><button class="btn btn-ghost mini" onclick="refreshAll()">刷新行情</button></div>
      </div>
      <div class="trade-head">
        <div>
          <div class="trade-kicker">SELECTED / 当前标的</div>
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
          <button onclick="go('ai')">AI 决策</button>
        </div>
      </div>
      <div class="trade-opps" id="tradeOpps">
        <div class="opp-head">
          <div class="opp-title"><span class="dot"></span>AI 机会榜</div>
          <span class="opp-meta" id="oppMeta">全市场扫描中…</span>
          <div class="opp-tabs">
            <button class="opp-tab on" data-opp="all" onclick="setOppTab('all')">全部</button>
            <button class="opp-tab" data-opp="core" onclick="setOppTab('core')">优选</button>
            <button class="opp-tab" data-opp="growth" onclick="setOppTab('growth')">预期收益</button>
            <button class="opp-tab" data-opp="watch" onclick="setOppTab('watch')">观察</button>
          </div>
          <button class="opp-refresh" id="oppRefresh" onclick="loadAIOpportunities(true)">刷新</button>
        </div>
        <div class="opp-strip" id="oppStrip"><div class="opp-empty">正在读取全市场机会…</div></div>
      </div>
      <div class="trade-stock-search" id="tradeStockSearchBox">
        <div class="tss-title"><span class="dot"></span><b>股票查询</b><small>全市场 A 股 · 代码 / 名称 / 拼音</small></div>
        <div class="tss-field">
          <input class="input" id="tradeStockSearch" placeholder="输入代码、名称或拼音，如 600519 / 贵州茅台 / gzmt" autocomplete="off" data-stock-suggest="pick" data-stock-universe="all" data-stock-pick="tradeStockPick" onkeydown="tradeStockKeydown(event)">
          <button class="btn primary" type="button" onclick="tradeStockSubmit()">查询</button>
        </div>
        <div class="tss-selected empty" id="tradePickResult"><span>输入并选中股票，联动下方 K 线</span></div>
      </div>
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
              <button data-dock="orders" onclick="setTradeDock('orders')">委托</button>
              <button data-dock="news" onclick="setTradeDock('news')">资讯</button>
              <button data-dock="achievements" onclick="setTradeDock('achievements')">成就</button>
            </div>
            <div class="dock-pane on" id="dock-positions"><div class="pos-grid" id="tradePositions"></div></div>
            <div class="dock-pane" id="dock-trades">
              <div class="tbl-wrap" style="max-height:240px"><table class="tbl"><thead><tr><th>时间</th><th>标的</th><th>方向</th><th class="num">数量</th><th class="num">价格</th><th class="num">金额</th><th>原因</th></tr></thead>
              <tbody id="tradeHistory"></tbody></table></div>
            </div>
            <div class="dock-pane" id="dock-orders">
              <div class="tbl-wrap" style="max-height:240px"><table class="tbl"><thead><tr><th>时间</th><th>标的</th><th>方向</th><th>类型</th><th class="num">委托</th><th class="num">成交</th><th>状态</th><th></th></tr></thead>
              <tbody id="tradeOrders"></tbody></table></div>
            </div>
            <div class="dock-pane" id="dock-news"><div class="news-grid" id="tradeNews"></div></div>
            <div class="dock-pane" id="dock-achievements"><div class="ach-grid" id="tradeAchievements"></div></div>
          </div>
        </div>
        <aside class="card order-panel inspector">
          <div class="inspector-tabs">
            <button class="on" data-pane="book" onclick="setInspector('book')">盘口</button>
            <button data-pane="ai" onclick="setInspector('ai')">AI</button>
          </div>
          <div class="inspector-pane on" id="pane-book">
            <div class="market-gate" id="marketGate"><b>交易时段</b><span>交易日 9:30–11:30 / 13:00–15:00</span></div>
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
            <div class="book-flow" id="tradeFlow"><div class="hint">正在读取分档资金流…</div></div>
            <div class="order-info" style="margin-top:12px">
              <div>可用现金 <b class="num" id="ordCash">--</b></div>
              <div>持有 <b class="num" id="ordHold">--</b></div>
              <div>交易由 AI 决策执行：AI 建议模式需确认，AI 自主模式按策略自动执行</div>
              <div>费用：佣金万2.5（最低5元）+ 印花税万5（卖出）+ 过户费0.001%</div>
              <div>规则：T+1，涨跌停不可成交</div>
            </div>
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
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">PORTFOLIO / 账户与风险</div>
          <h2>持仓与风控</h2>
          <div class="ph-sub">市值、成本、浮盈与组合在险放在一张表里；影子组合和回测只用模拟资金，用来验证策略，不占用真仓。</div>
        </div>
        <div class="ph-side">
          <span class="badge b-mute">T+1 · 红涨绿跌</span>
          <button class="btn btn-ghost mini" onclick="refreshAll()">刷新</button>
        </div>
      </div>
      <div class="grid g4">
        <div class="card kpi cyan"><div class="k">持仓市值</div><div class="v num" id="pfValue">--</div></div>
        <div class="card kpi gold"><div class="k">持仓成本</div><div class="v num" id="pfCost">--</div></div>
        <div class="card kpi up"><div class="k">浮动盈亏</div><div class="v num" id="pfProfit">--</div></div>
        <div class="card kpi purple"><div class="k">仓位</div><div class="v num" id="pfPos">--</div></div>
      </div>
      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>组合风控</h3>
          <span class="sub">6R 在险按标的 ATR 止损距离计量；回撤熔断对所有下单入口生效。</span>
          <span class="side" id="prNote">6R 在险 · 回撤熔断 · ATR 风险单位</span></div>
        <div class="grid g4" id="prKpis">
          <div class="card kpi cyan"><div class="k">组合在险</div><div class="v num" id="prHeat">--</div></div>
          <div class="card kpi gold"><div class="k">当前回撤</div><div class="v num" id="prDD">--</div></div>
          <div class="card kpi purple"><div class="k">权益峰值</div><div class="v num" id="prPeak">--</div></div>
          <div class="card kpi up"><div class="k">最大行业</div><div class="v num" id="prSector">--</div></div>
        </div>
        <div class="hint" id="prHint" style="margin-top:10px">组合风控对所有下单入口生效：超过熔断线禁止新开仓，预警线新开仓减半，6R 在险按标的 ATR 止损距离计量。</div>
      </div>
      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>持仓明细</h3>
          <span class="sub">成本为摊薄成本；盈亏率按持仓成本计算，未扣浮动手续费；买入时间为当前持仓周期首笔买入成交时间。</span>
          <span class="side">红涨绿跌</span></div>
        <div class="tbl-wrap">
          <table class="tbl"><thead><tr><th>标的</th><th>买入时间</th><th class="num">持股</th><th class="num">成本</th><th class="num">现价</th><th class="num">市值</th><th class="num">盈亏</th><th class="num">盈亏率</th><th></th></tr></thead>
          <tbody id="posTable"></tbody></table>
        </div>
      </div>
      <div class="grid g2 mt14">
        <div class="card"><div class="sec-head"><h3><span class="dot"></span>资产构成</h3><span class="sub">现金与各标的市值占比</span></div><div id="allocDonut" style="height:220px"></div></div>
        <div class="card"><div class="sec-head"><h3><span class="dot"></span>历史成交</h3><span class="sub">最近 30 笔，按时间倒序</span></div>
          <div class="tbl-wrap" style="max-height:220px"><table class="tbl"><thead><tr><th>时间</th><th>标的</th><th>方向</th><th class="num">数量</th><th class="num">价格</th></tr></thead><tbody id="pfTrades"></tbody></table></div>
        </div>
      </div>
      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>交易归因</h3>
          <span class="sub">按来源与策略拆分已实现盈亏，胜率只统计卖出。</span>
          <span class="side" id="attrMeta">近30日 · 已实现盈亏</span></div>
        <div class="grid g4" id="attrSummary"></div>
        <div class="tbl-wrap mt14"><table class="tbl"><thead><tr><th>来源 / 策略</th><th>成交</th><th>买入额</th><th>卖出额</th><th>费用</th><th>已实现盈亏</th><th>胜率</th></tr></thead><tbody id="attrRows"><tr><td colspan="7"><div class="empty"><b>加载中</b><span>正在汇总近 30 日已实现盈亏…</span></div></td></tr></tbody></table></div>
        <div class="hint" id="attrNote" style="margin-top:10px"></div>
      </div>
      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>影子组合</h3>
          <span class="sub">复用 AI 策略与实时行情，只记录模拟成交与净值，不占用真仓、不影响风控。</span>
          <span class="side">0 元真实资金 · 独立模拟盘</span></div>
        <div id="shadowList"><div class="empty"><b>加载中</b><span>正在读取影子组合净值…</span></div></div>
        <div class="mt14" style="display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:10px">
          <input class="input" id="shadowName" placeholder="组合名称" maxlength="20">
          <select class="input" id="shadowStrategy"></select>
          <input class="input" id="shadowBenchmark" value="sh000300" placeholder="基准代码">
          <input class="input" id="shadowCash" type="number" min="10000" step="10000" value="100000" placeholder="初始资金">
        </div>
        <div class="mt14"><button class="btn btn-primary" onclick="createShadow()">新建影子组合</button><span class="hint" id="shadowTip" style="margin-left:10px"></span></div>
      </div>
      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>策略回测</h3>
          <span class="sub">在历史 K 线上按同一套风控、手数、费用与 T+1 规则回测，并给出基准对比。</span>
          <span class="side">单标的 · 组合规则 · 含基准</span></div>
        <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:10px">
          <input class="input" id="btCode" value="sh600036" placeholder="股票代码">
          <select class="input" id="btStrategy"></select>
          <input class="input" id="btDays" type="number" min="30" max="500" value="120" placeholder="回测天数">
          <input class="input" id="btCash" type="number" min="10000" step="10000" value="100000" placeholder="初始资金">
        </div>
        <div class="mt14"><button class="btn btn-ghost" onclick="runStrategyBacktest()">开始回测</button><span class="hint" id="btTip" style="margin-left:10px"></span></div>
        <div class="grid g4 mt14" id="btResult"></div>
      </div>
    </section>

    <!-- ========== 复盘 ========== -->
    <section class="screen" id="s-daily">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">DAILY REVIEW / 收盘复盘与次日先导</div>
          <h2>复盘</h2>
          <div class="ph-sub">每个交易日收盘后自动归档当日交易、自主决策、数据与日志，形成下一交易日评估与先导支撑；下一交易日先读取此记录再结合实时情报决策。</div>
        </div>
        <div class="ph-side dr-controls">
          <label><span>交易日</span><select class="input" id="drDateSel" onchange="drPick(this.value)" title="选择复盘交易日"></select></label>
          <button class="btn btn-ghost dr-refresh" onclick="loadDailyReview()" title="刷新复盘">↻ 刷新</button>
        </div>
      </div>
      <div class="card" id="dailyReviewCard">
        <div id="drBody"><div class="empty"><b>加载中</b><span>正在读取复盘…</span></div></div>
      </div>
    </section>

    <!-- ========== 投资报表 ========== -->
    <section class="screen" id="s-report">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">REPORT / 投资与回报结算</div>
          <h2>投资报表</h2>
          <div class="ph-sub">按时间区间汇总资产走势、区间收益、已实现与浮动盈亏、交易胜率、费用与回撤；收益口径已剔除出入金影响。</div>
        </div>
        <div class="ph-side">
          <span class="badge b-mute">时间加权 · 剔出入金</span>
          <button class="btn btn-ghost mini" onclick="loadReport()">刷新</button>
        </div>
      </div>

      <div class="card rep-toolbar">
        <div class="rep-range">
          <div class="rep-presets" id="repPresets">
            <button data-r="7" onclick="repPreset(7)">近7日</button>
            <button data-r="30" onclick="repPreset(30)">近30日</button>
            <button data-r="90" onclick="repPreset(90)">近90日</button>
            <button data-r="all" onclick="repPreset('all')">全部</button>
          </div>
          <label class="rep-date"><span>开始</span><input type="date" id="repStart" class="input" onchange="repDateEdited()"></label>
          <label class="rep-date"><span>结束</span><input type="date" id="repEnd" class="input" onchange="repDateEdited()"></label>
          <button class="btn btn-primary" onclick="repQuery()">查询</button>
          <button class="btn btn-ghost" onclick="repExportCSV()">导出 CSV</button>
        </div>
        <div class="rep-range-meta" id="repRangeMeta"><span>正在读取报表…</span></div>
      </div>

      <div class="card mt14" id="dailyReviewArchive">
        <div class="sec-head"><h3><span class="dot"></span>复盘归档</h3>
          <span class="sub">按交易日查看历史复盘摘要与次日评估；完整复盘、操作计划与约束请进入「复盘」页面。</span>
          <span class="side"><button class="btn btn-ghost mini" onclick="openDailyReview('')">进入复盘 →</button></span></div>
        <div id="drArchiveList"><div class="hint">加载中…</div></div>
      </div>

      <div class="rep-kpi mt14" id="repKpis"></div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>资产与累计收益走势</h3>
          <span class="sub">左轴：每日总资产（元）；右轴：剔除出入金后的累计收益率（TWR）</span>
          <span class="side" id="repEquityMeta"></span></div>
        <div class="rep-chart" id="repEquityChart"></div>
        <div class="rep-legend">
          <span><i style="background:var(--cyan)"></i>总资产（元）</span>
          <span><i style="background:var(--gold)"></i>累计收益率（%）</span>
        </div>
      </div>

      <div class="rep-two mt14">
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>每日盈亏</h3>
            <span class="sub">已剔除当日出入金；红盈绿亏</span></div>
          <div class="rep-chart rep-chart-sm" id="repPnlChart"></div>
        </div>
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>持仓浮盈分布</h3>
            <span class="sub">当前实时持仓，不属于区间专属</span>
            <span class="side" id="repPosMeta"></span></div>
          <div class="rep-pos-list" id="repPosBars"></div>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>日度结算明细</h3>
          <span class="sub">每个账本日的资产、盈亏、净流入、成交与费用</span>
          <span class="side">点击数字列标题可排序</span></div>
        <div class="tbl-wrap rep-scroll">
          <table class="tbl"><thead><tr>
            <th>日期</th><th class="num">总资产</th><th class="num">当日盈亏</th><th class="num">当日收益率</th><th class="num">累计收益率</th><th class="num">回撤</th><th class="num">净流入</th><th class="num">成交笔数</th><th class="num">买入额</th><th class="num">卖出额</th><th class="num">已实现盈亏</th><th class="num">费用</th>
          </tr></thead><tbody id="repDailyRows"><tr><td colspan="12"><div class="empty"><b>加载中</b><span>正在汇总每日结算…</span></div></td></tr></tbody></table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>月度汇总</h3>
          <span class="sub">按自然月聚合区间内的账本日</span></div>
        <div class="tbl-wrap">
          <table class="tbl"><thead><tr>
            <th>月份</th><th class="num">账本天数</th><th class="num">期初资产</th><th class="num">期末资产</th><th class="num">净流入</th><th class="num">区间盈亏</th><th class="num">收益率</th><th class="num">成交笔数</th><th class="num">已实现盈亏</th><th class="num">费用</th><th class="num">盈利天数</th><th class="num">亏损天数</th>
          </tr></thead><tbody id="repMonthlyRows"></tbody></table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>个股收益排行</h3>
          <span class="sub">区间内成交按标的汇总；胜率只统计有成本记录的卖出</span></div>
        <div class="tbl-wrap rep-scroll">
          <table class="tbl"><thead><tr>
            <th>代码</th><th>名称</th><th class="num">买入次数</th><th class="num">卖出次数</th><th class="num">买入额</th><th class="num">卖出额</th><th class="num">已实现盈亏</th><th class="num">胜率</th><th class="num">费用</th><th>最近成交</th>
          </tr></thead><tbody id="repStockRows"></tbody></table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>策略与来源归因</h3>
          <span class="sub">按策略 + 执行者拆分区间成交与已实现盈亏</span></div>
        <div class="tbl-wrap">
          <table class="tbl"><thead><tr>
            <th>策略</th><th>执行者</th><th class="num">成交笔数</th><th class="num">买入额</th><th class="num">卖出额</th><th class="num">已实现盈亏</th><th class="num">胜率</th><th class="num">费用</th>
          </tr></thead><tbody id="repStrategyRows"></tbody></table>
        </div>
      </div>

      <div class="card mt14" id="repExecCard">
        <div class="sec-head"><h3><span class="dot"></span>执行质量与择价复盘</h3>
          <span class="sub">AI 自动订单：挂单成交率、买点价格改善（正值=买得更低/卖得更高）、摩擦成本、已实现 R 与执行分组对比</span></div>
        <div class="rep-kpi" id="repExecKpis"></div>
        <div class="tbl-wrap mt14">
          <table class="tbl"><thead><tr>
            <th>执行分组</th><th class="num">订单数</th><th class="num">成交率</th><th class="num">限价成交率</th><th class="num">买点改善</th><th class="num">卖点改善</th><th class="num">摩擦成本</th><th class="num">已实现 R</th><th class="num">平均等待</th><th class="num">已实现盈亏</th>
          </tr></thead><tbody id="repExecGroupRows"></tbody></table>
        </div>
        <div class="tbl-wrap mt14 rep-scroll">
          <table class="tbl"><thead><tr>
            <th>最近 AI 订单</th><th>标的</th><th>方向</th><th>类型</th><th class="num">信号价</th><th class="num">限价/止损</th><th class="num">成交价</th><th class="num">价格改善</th><th class="num">费用占比</th><th class="num">已实现R</th><th>状态</th>
          </tr></thead><tbody id="repExecOrderRows"></tbody></table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>资金流水</h3>
          <span class="sub">区间内注资/提现等本金变动；不计入投资收益</span></div>
        <div class="tbl-wrap">
          <table class="tbl"><thead><tr>
            <th>时间</th><th>类型</th><th class="num">金额</th><th class="num">操作后现金</th><th>备注</th>
          </tr></thead><tbody id="repFlowRows"></tbody></table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>当前持仓</h3>
          <span class="sub">实时快照，按市值降序</span><span class="side" id="repHoldMeta"></span></div>
        <div class="tbl-wrap rep-scroll">
          <table class="tbl"><thead><tr>
            <th>代码</th><th>名称</th><th class="num">持股</th><th class="num">成本</th><th class="num">现价</th><th class="num">市值</th><th class="num">浮盈</th><th class="num">浮盈率</th><th class="num">仓位占比</th><th>买入时间</th>
          </tr></thead><tbody id="repHoldRows"></tbody></table>
        </div>
      </div>

      <div class="rep-note" id="repNotes"></div>
    </section>

    <!-- ========== AI ========== -->
    <section class="screen" id="s-ai">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">AI DECISION / 决策与执行</div>
          <h2>AI 决策中心</h2>
          <div class="ph-sub">建议模式只产出可采纳的决策；自主模式按策略、风控与授权自动下单。每笔决策都会留痕，可在「证据」页复盘。</div>
        </div>
        <div class="ph-side"><span class="badge b-mute">决策留痕 · 可回溯</span></div>
      </div>
      <div class="card mode-tabs-card">
        <div class="ai-mode-head"><span class="dot"></span>决策模式</div>
        <div class="hint ai-mode-summary">执行方式决定谁下单；风险风格决定选股、仓位与止损的激进程度。</div>
        <div class="ai-mode-sub"><span>执行方式</span><small>AI建议由你逐条确认；AI自主在授权范围内自动下单</small></div>
        <div class="ai-mode-tabs" id="aiModeTabs">
          <button type="button" class="ai-mode-tab" data-m="advise" onclick="setMode('advise')">
            <span class="ic">🧠</span><span class="tx"><b>AI 建议</b><small>AI 给建议，你逐条采纳</small></span>
          </button>
          <button type="button" class="ai-mode-tab" data-m="auto" onclick="setMode('auto')">
            <span class="ic">🤖</span><span class="tx"><b>AI 自主</b><small>AI 全权决策并自动下单</small></span>
          </button>
        </div>
        <div class="ai-mode-sub"><span>风险风格（三选一）</span><small>切换即时生效，仅影响后续 AI 决策与新增委托</small></div>
        <div class="seg ai-risk-seg" id="aiRiskSeg" role="group" aria-label="风险风格">
          <button type="button" data-r="aggressive" onclick="setRiskMode('aggressive')">风险模式</button>
          <button type="button" data-r="balanced" class="on" onclick="setRiskMode('balanced')">平衡模式</button>
          <button type="button" data-r="conservative" onclick="setRiskMode('conservative')">稳重模式</button>
        </div>
        <div class="ai-risk-hint" id="aiRiskHint">风险与稳重兼顾，默认推荐。</div>
        <div class="ai-mode-note">切换仅影响后续 AI 决策与新增委托，不强制平仓，不突破资格、T+1、涨跌停等硬约束。切换为稳重模式时会自动撤销未成交买单；卖出挂单与已有持仓不受影响。</div>
      </div>
      <div class="src-ai-strip" id="aiSourceStrip"><span>数据来源加载中…</span></div>
      <div id="aiTabContent"></div>
    </section>

    <!-- ========== 日志 ========== -->
    <section class="screen" id="s-logs">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">SYSTEM LOGS / 故障排查</div>
          <h2>运行日志</h2>
          <div class="ph-sub">AI 调用失败按错误类型归档，保留可展开的原始报文；只影响提示与降级，不改变已成交订单。</div>
        </div>
        <div class="ph-side"><span class="badge b-mute">最近 200 条</span></div>
      </div>
      <div class="grid g4" id="logStats"></div>
      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>失败日志</h3>
          <span class="sub">分类统计与明细同源；范围可切换「仅我的 / 全部用户」。</span>
          <span class="side"><button class="btn btn-ghost mini" onclick="loadLogs()">刷新</button></span></div>
        <div class="log-cats" id="logCats"></div>
        <div id="logScopeWrap" style="display:none;margin:8px 0 4px">
          <button class="log-scope" id="logScope" onclick="toggleLogScope()">范围：仅我的</button>
        </div>
        <div id="logList" class="log-list"></div>
      </div>
    </section>

    <!-- ========== 交互 ========== -->
    <section class="screen" id="s-interact">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">INTERACT / 盘面问答</div>
          <h2>交互</h2>
          <div class="ph-sub">用自然语言问持仓、买卖原因、主力与散户、条件预测；回答只引用系统内事实，不编造数据。</div>
        </div>
        <div class="ph-side"><span id="ixModeTag" class="badge b-mute">读取中</span></div>
      </div>
      <div class="card">
        <div class="sec-head"><h3><span class="dot"></span>问盘面</h3>
          <span class="sub">支持快捷问题；多轮上下文最多 12 条消息；大模型可调用只读工具，失败自动降级为本地规则并标注原因。</span></div>
        <div class="ix-status" id="ixStatus"><span>正在读取行情与账户…</span></div>
        <div id="ixStale"></div>
        <div class="ix-ask">
          <input id="ixQ" class="input" placeholder="例：现在为什么持有这些股票？明天大盘怎么走？主力在买什么？" onkeydown="if(event.key==='Enter'){askInteract();}">
          <button class="btn btn-primary" id="ixAskBtn" onclick="askInteract()">提问</button>
        </div>
        <div class="ix-chips">
          <span onclick="ixQuick('现在为什么持有这些股票？')">为什么持有</span>
          <span onclick="ixQuick('今天大盘和情绪怎么样？')">今天情绪</span>
          <span onclick="ixQuick('主力资金在买还是卖？散户呢？')">主力与散户</span>
          <span onclick="ixQuick('系统下一步准备做什么？')">下一步计划</span>
          <span onclick="ixQuick('有哪些候选被拦下了，为什么？')">被拦下的机会</span>
        </div>
        <div class="ix-thread" id="ixThread"><div class="empty">还没有提问。点上面的快捷问题，或直接输入你想知道的。</div></div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>市场脉搏 · 情绪与信心</h3>
          <span class="sub">情绪分 = 涨跌宽度 60% + 主力方向 25% + 量能 15%</span>
          <span class="side ix-pulse-meta" id="ixPulseMeta"></span></div>
        <div class="ix-lead" id="ixLead"></div>
        <div class="ix-pulse-grid">
          <section class="ix-panel ix-mood-panel">
            <div class="ix-panel-head"><span class="ix-panel-title">情绪温度</span><span class="ix-panel-note">综合市场强弱</span></div>
            <div class="ix-mood">
              <div class="ix-mood-main">
                <b id="ixMoodVal">--</b>
                <div class="ix-mood-side"><span id="ixMoodLabel"></span><small>/ 100</small></div>
              </div>
              <div class="ix-mood-bar"><i id="ixMoodBar"></i></div>
              <div class="ix-mood-scale" aria-hidden="true">
                <span>冰点 ≤34</span><span>偏冷 35–49</span><span>中性 50–64</span><span>偏热 65–79</span><span>过热 ≥80</span>
              </div>
            </div>
            <div class="ix-verdict"><span class="ix-verdict-k">操作含义</span><span class="ix-verdict-t" id="ixVerdict">--</span></div>
          </section>
          <section class="ix-panel ix-breadth-panel">
            <div class="ix-panel-head"><span class="ix-panel-title">涨跌宽度</span><span class="ix-panel-note" id="ixBreadthRatio">--</span></div>
            <div class="ix-breadth-nums" id="ixBreadthNums"></div>
            <div class="ix-breadth-bar"><div class="stack" id="ixBreadthBar"></div></div>
            <div class="ix-breadth-extra" id="ixLimitStats"></div>
          </section>
          <section class="ix-panel ix-flow-panel">
            <div class="ix-panel-head"><span class="ix-panel-title">成交与资金</span><span class="ix-panel-note" id="ixFlowNote">全市场</span></div>
            <div class="ix-metrics" id="ixFlowFacts"></div>
            <div class="ix-flow-tip" id="ixFlowTip"></div>
          </section>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>操作复盘：为什么这样操作</h3>
          <span class="sub">按优先级排序：卖出 &gt; 买入 &gt; 持有；止损/目标位来自策略计划，不是事后估计</span></div>
        <div class="ix-ops" id="ixOps"></div>
        <div class="ix-rejects" id="ixRejects"></div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>条件预测</h3>
          <span class="sub">量化五因子：均线结构 / RSI / 主力资金 / 行情状态 / 波动率；AI 仅生成情景与触发条件，不改写概率和关键价位</span></div>
        <div class="ix-ask">
          <input id="ixCode" class="input" placeholder="输入代码、名称或拼音，如 600519 / 贵州茅台 / gzmt" autocomplete="off" data-stock-suggest="pick" data-stock-universe="all" data-stock-pick="ixCodePicked" onkeydown="ixCodeKeydown(event)">
          <button class="btn btn-ghost" onclick="ixForecast()">分析</button>
        </div>
        <div id="ixForecast" class="ix-forecast"><div class="empty">输入代码后给出上涨/震荡/下跌的条件概率、关键价位、因子贡献与失效条件。</div></div>
        <div id="ixForecastAI" class="ix-ai"></div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>候选观察：为什么没买</h3>
          <span class="sub">候选池看得见但未必买：这里说明卡在评分线、仓位/行业上限，还是资格规则。</span></div>
        <div class="ix-watch" id="ixWatch"></div>
      </div>
    </section>

    <!-- ========== 证据中心 ========== -->
    <section class="screen" id="s-proof">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">PROOF / 决策验证</div>
          <h2>证据中心</h2>
          <div class="ph-sub">用 T+1 / T+3 / T+5 前向收益检验每条决策；区间跨 0 或样本不足时只作观察，不据此改策略。</div>
        </div>
        <div class="ph-side"><button class="btn btn-ghost mini" onclick="loadProof()">刷新</button></div>
      </div>
      <div class="proof-hero" id="proofHero">
        <div class="ph-top">
          <span class="badge b-mute" id="proofVerdictBadge">读取中</span>
          <span class="badge b-info" id="proofSampleBadge">样本 --</span>
        </div>
        <div class="ph-note" id="proofVerdictNote">正在读取决策留痕与 T+1 / T+3 / T+5 前向收益…</div>
        <div class="proof-kpi" id="proofKpi"></div>
        <details class="proof-method"><summary>口径与置信区间说明（点开）</summary>
          <div id="proofMethod" style="margin-top:6px"></div>
        </details>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>日度稳定性</h3>
          <span class="sub">按决策日聚合：柱=当日平均超额，线=累计平均超额。单日样本可能很小，看趋势、不看单点。</span></div>
        <div class="proof-chart" id="proofChart"></div>
        <div class="proof-legend"><span><i style="background:#37e2ff"></i>累计平均超额</span><span><i style="background:#a78bfa"></i>当日平均超额</span><span><i style="background:#54627c"></i>零轴</span></div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>口径统计</h3>
          <span class="sub">T+1 为主口径。区间跨 0 时不能宣称有超额；样本 &lt; 30 只作初步观察。</span></div>
        <div class="tbl-wrap">
          <table class="tbl">
            <thead><tr><th>口径</th><th class="num">样本</th><th class="num">命中率</th><th class="num">95% 区间</th><th class="num">平均收益</th><th class="num">平均超额</th><th class="num">超额 ±CI</th><th class="num">t 值</th></tr></thead>
            <tbody id="proofHorizon"></tbody>
          </table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>分维度归因</h3>
          <span class="sub">同一批样本换维度切分；样本不足的组合只作观察，不据此改策略。</span></div>
        <div class="proof-tabs" id="proofTabs">
          <button data-d="action" class="on" onclick="proofTab('action')">按动作</button>
          <button data-d="regime" onclick="proofTab('regime')">按行情</button>
          <button data-d="gate" onclick="proofTab('gate')">按闸门</button>
          <button data-d="source" onclick="proofTab('source')">按来源</button>
          <button data-d="strategy" onclick="proofTab('strategy')">按策略</button>
        </div>
        <div class="tbl-wrap" style="max-height:360px">
          <table class="tbl">
            <thead><tr><th>分组</th><th class="num">样本</th><th class="num">命中率</th><th class="num">95% 区间</th><th class="num">平均收益</th><th class="num">平均超额</th><th class="num">t 值</th><th class="num">评价</th></tr></thead>
            <tbody id="proofDim"></tbody>
          </table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>打分有效性（信号检验）</h3>
          <span class="sub">用候选样本的 T+1 超额检验评分模型：IC 接近 0 说明评分对涨跌没有预测力。</span></div>
        <div class="proof-signal" id="proofSignal"></div>
        <div class="hint" id="proofSignalNote" style="margin-top:10px"></div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>影子组合对照</h3>
          <span class="sub">同一策略在后台的纸面账户，用来把“策略能力”和“风控严格度”分开看。</span></div>
        <div class="tbl-wrap" style="max-height:300px">
          <table class="tbl">
            <thead><tr><th>组合</th><th>策略</th><th class="num">净值</th><th class="num">收益</th><th class="num">最大回撤</th><th class="num">成交</th><th class="num">净值天数</th></tr></thead>
            <tbody id="proofShadow"></tbody>
          </table>
        </div>
      </div>

      <div class="card mt14">
        <div class="sec-head"><h3><span class="dot"></span>决策流水</h3>
          <span class="sub">被拒决策同样计入统计，“为什么不买”和“买了赚没赚”都能回溯。</span></div>
        <div class="proof-filters">
          <input id="proofSearch" class="input" placeholder="搜索代码/名称/理由" oninput="renderProofRows()">
          <select id="proofAction" class="input" onchange="renderProofRows()"><option value="">全部动作</option></select>
          <select id="proofGate" class="input" onchange="renderProofRows()"><option value="">全部闸门</option></select>
          <select id="proofSort" class="input" onchange="renderProofRows()">
            <option value="date">按日期</option><option value="score">按评分</option><option value="alpha">按 T+1 超额</option>
          </select>
          <button class="btn btn-ghost" onclick="proofExport()">导出 CSV</button>
          <span class="cnt" id="proofCount"></span>
        </div>
        <div class="tbl-wrap" style="max-height:520px">
          <table class="tbl">
            <thead><tr><th>日期</th><th>标的</th><th>动作</th><th>来源</th><th class="num">评分</th><th>闸门</th><th class="num">T+1</th><th class="num">T+3</th><th class="num">T+5</th><th>理由</th></tr></thead>
            <tbody id="proofRows"></tbody>
          </table>
        </div>
      </div>
    </section>

    <!-- ========== 天梯 ========== -->
    <section class="screen" id="s-rank">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">LEADERBOARD / 赛季排名</div>
          <h2>天梯榜</h2>
          <div class="ph-sub">按当日收益率排名，Modified Dietz 剔除出入金；异常收益会被标记，不参与正常名次解释。</div>
        </div>
        <div class="ph-side"><span class="badge b-info" id="rankDate">--</span></div>
      </div>
      <div class="card">
        <div class="sec-head"><h3><span class="dot"></span>投资达人榜</h3>
          <span class="sub">每日 15:05 结算；收益率相同则成交次数少者优先。</span></div>
        <div class="myrank">
          <div class="rk" id="myRankNo">--</div>
          <div class="meta" id="myRankMeta">今日尚未结算，15:05 后生成排名</div>
          <div style="margin-left:auto;text-align:right">
            <div class="hint">近 30 日排名</div><div class="bars" id="rankBars"></div></div>
        </div>
        <div class="podium mt14" id="podium"></div>
        <div class="tbl-wrap"><table class="tbl"><thead><tr><th class="num">名次</th><th>玩家</th><th class="num">总资产</th><th class="num">今日收益</th><th class="num">成交</th></tr></thead>
        <tbody id="rankTable"></tbody></table></div>
        <div class="hint" style="margin-top:12px">规则：按当日收益率排名（Modified Dietz 剔除出入金）；收益率相同则成交次数少者优先；异常收益会被标记。</div>
      </div>
    </section>

    <!-- ========== 设置 ========== -->
    <section class="screen" id="s-settings">
      <div class="page-head">
        <div class="ph-copy">
          <div class="ph-kicker">SETTINGS / 账户配置</div>
          <h2>设置</h2>
          <div class="ph-sub">资料、资金、模型、数据来源、交易资格与主题都在这里；各页签按保存按钮生效，影响下一次决策与下单。</div>
        </div>
        <div class="ph-side"><span class="badge b-mute">修改即生效</span></div>
      </div>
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
          <div class="sec-head"><h3><span class="dot"></span>角色资料</h3>
            <span class="sub">昵称、头像与风险风格会影响展示、选股与后续策略参数，不改变已有持仓。</span></div>
          <div class="field"><label>昵称</label><input class="input" id="stNick"></div>
          <div class="field"><label>头像</label><div class="avatar-pick" id="stAvatars">
            <div class="avatar-opt" id="stAvatarAdmin" data-a="a0" style="display:none">👑</div>
            <div class="avatar-opt" data-a="a1">🦊</div><div class="avatar-opt" data-a="a2">🐼</div>
            <div class="avatar-opt" data-a="a3">🦅</div><div class="avatar-opt" data-a="a4">🐺</div>
            <div class="avatar-opt" data-a="a5">🐯</div><div class="avatar-opt" data-a="a6">🦁</div>
          </div></div>
          <div class="field"><label>风险风格</label>
            <div class="seg" id="riskSeg" role="group" aria-label="风险风格">
              <button type="button" data-r="aggressive" onclick="pickRisk('aggressive')">风险模式</button>
              <button type="button" data-r="balanced" class="on" onclick="pickRisk('balanced')">平衡模式</button>
              <button type="button" data-r="conservative" onclick="pickRisk('conservative')">稳重模式</button>
            </div>
            <div class="hint" id="riskSegHint" style="margin-top:6px">风险与稳重兼顾，默认推荐。</div>
            <div class="hint" style="margin-top:4px">选择后点击下方「保存资料」生效；也可在「AI 决策中心」即时切换。</div>
            <div class="hint" style="margin-top:4px">稳重模式下 AI 自主授权上限自动收紧：总仓位≤60%、单票≤15%、持仓≤6只、日交易≤4笔、日亏损≤2%；仍可设置得更保守。授权里的“止损/止盈”仅记录、不参与执行，实际止损/止盈由策略 ATR/R 规则决定。切换为稳重模式时会自动撤销未成交买单；卖出挂单与已有持仓不受影响。</div>
          </div>
          <div class="field"><label>执行方式</label>
            <div class="seg" id="profileModeSeg">
              <button data-m="advise" onclick="setMode('advise')">AI建议</button>
              <button data-m="auto" onclick="setMode('auto')">AI自主</button>
            </div>
            <div class="hint" style="margin-top:6px">执行方式决定谁下单：AI建议由你逐条确认采纳，AI自主在授权范围内自动下单；切换 AI 自主需确认，并受授权与运行状态约束。风险风格决定选股、仓位与止损的激进程度。</div>
          </div>
          <div class="row" style="display:flex;gap:8px">
            <button class="btn btn-ghost" onclick="saveProfile()">保存资料</button>
            <button class="btn btn-ghost" onclick="changePwd()">修改密码</button>
          </div>
        </div>
      </div>

      <div class="set-pane" id="set-fund">
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>资金管理</h3>
            <span class="sub">注资计入累计投入但不参与收益排名；提现受可用现金与在途资金约束。</span></div>
          <div class="hint" id="fundIntro" style="margin-bottom:10px;line-height:1.8">新用户注册即获得 10 万初始资金；下方输入框用于继续追加注资。初始资金计入累计投入，不参与收益排名。</div>
          <div class="field"><label id="fundLabel" for="fundAmt">追加注资金额（元，单次 ≥ 1 万，累计上限 100 万）</label>
            <input class="input num" id="fundAmt" type="number" min="10000" step="10000" placeholder="请输入追加金额（最低 10,000 元）"></div>
          <div style="display:flex;gap:8px">
            <button class="btn btn-primary" id="fundBtn" onclick="doFund()">确认注资</button>
            <button class="btn btn-ghost" onclick="doWithdraw()">提现</button>
          </div>
          <div class="hint" style="margin-top:14px;line-height:2">
            初始资金 <b id="stInitial">--</b><br>
            累计投入 <b id="stInvested">--</b><br>
            可用现金 <b id="stCash">--</b><br>
            注资不影响排名计算（已剔除出入金）
          </div>
        </div>
      </div>

      <div class="set-pane" id="set-llm">
        <div class="set-tabs llm-tabs" role="tablist" aria-label="AI 模型">
          <button type="button" id="llmTabSelect" class="on" role="tab" aria-selected="true" onclick="llmTab('select')">选择大模型</button>
          <button type="button" id="llmTabAdd" role="tab" aria-selected="false" onclick="llmTab('add')">大模型管理</button>
        </div>

        <div class="llm-tab-pane on" id="llmSelectBlock">
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>选择大模型</h3>
            <span class="sub">选择用于 AI 决策的模型；平台模型由管理员统一配置，也可以切换到自己保存的模型。无可用模型时自动降级到本地规则。</span>
            <span class="side" id="llmStatus">未配置</span></div>
          <div class="llm-current-card">
            <div class="llm-current-main">
              <span class="llm-current-kicker">当前生效模型</span>
              <strong id="llmActiveStatus">读取中…</strong>
              <span class="llm-current-note" id="llmActiveMeta">正在读取模型状态</span>
            </div>
            <span class="llm-current-orb" aria-hidden="true">◎</span>
          </div>
          <div class="llm-picker-head">
            <div><h4>可用模型</h4><div class="hint" id="llmChoiceHint">正在读取可用模型…</div></div>
            <span class="llm-picker-count" id="llmModelCount">--</span>
          </div>
          <div class="llm-choice-row">
            <div class="field"><label for="llmChoice">选择模型</label>
              <select class="input" id="llmChoice" onchange="onLLMChoiceChange()"></select></div>
          </div>
          <div class="llm-choice-actions">
            <button class="btn btn-primary" id="llmChoiceSave" onclick="saveLLMChoice()">应用此模型</button>
            <div class="hint llm-pending-hint" id="llmPendingHint">选择模型后点击应用</div>
          </div>
        </div>
        </div>

        <div class="llm-tab-pane" id="llmAddBlock">
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>大模型管理</h3>
            <span class="sub">保存自己的模型后，可在上方「选择大模型」中切换使用。</span>
            <span class="side"><button class="btn btn-ghost mini" id="llmOwnNew" onclick="newLLM()">新增模型</button></span></div>
          <div class="hint" id="llmOwnHint" style="margin-bottom:10px">正在读取我的模型配置…</div>
          <div class="field llm-own-picker"><label for="llmOwnSelect">选择已保存的模型</label>
            <select class="input" id="llmOwnSelect" onchange="onLLMOwnSelect(this.value)"></select></div>
          <div class="hint" style="margin-bottom:12px">默认不显示任何模型数据；从下拉框选择已保存模型后才载入对应配置，点击右上角「新增模型」可新建。</div>
          <div class="llm-edit-panel">
            <div class="llm-edit-head">
              <h4 id="llmFormTitle">新增我的大模型</h4>
              <button class="btn btn-ghost mini" id="llmCancelEdit" onclick="newLLM()" style="display:none">取消编辑</button>
            </div>
            <div class="form-grid">
              <div class="field"><label>展示名称</label><input class="input" id="llmName" placeholder="给这个模型起个名字（可选）"></div>
              <div class="field"><label>接口协议</label>
                <select class="input" id="llmProvider"><option value="">请选择接口协议</option><option value="openai-compat">OpenAI 兼容</option><option value="anthropic">Anthropic</option></select></div>
              <div class="field"><label>模型</label><input class="input" id="llmModel" placeholder="请输入模型名称"></div>
              <div class="field"><label>Base URL</label><input class="input" id="llmBase" placeholder="请输入接口 Base URL"></div>
              <div class="field"><label>每日预算（USD）</label><input class="input num" id="llmBudget" placeholder="请输入每日预算"></div>
              <div class="field"><label for="llmReasoning">推理强度</label>
                <select class="input" id="llmReasoning" disabled><option value="">填写模型后自动识别</option></select>
                <div class="hint" id="llmReasoningHint" style="margin-top:4px">系统按当前模型自动识别可选推理强度档位。</div></div>
            </div>
            <div class="hint" style="margin-bottom:10px;line-height:1.75">推理强度下拉框会按模型自动识别：同一平台不同模型的支持档位不同（如 MiniMax-M4 支持 low/medium/high/xhigh/max，DeepSeek V4/Flash 支持 none/low/high/max，GLM-5 支持 low/high/max，GPT-5.2+/codex-max 支持 low/medium/high/xhigh，Claude 使用 thinking.budget_tokens）；默认档位为各模型最高档。不支持推理强度的模型保持不传。最大输出、温度、Top P 均不配置，按大模型自身默认值执行。</div>
            <div class="field"><label>API Key</label><input class="input" id="llmKey" type="password" autocomplete="off" placeholder="请输入 API Key"></div>
            <label class="hint" style="display:flex;gap:8px;align-items:center;margin-bottom:10px">
              <input class="ui-check" type="checkbox" id="llmWeb"> 允许联网检索资讯</label>
            <div class="row" style="display:flex;gap:8px;flex-wrap:wrap;align-items:center">
              <button class="btn btn-primary" onclick="saveLLM()">保存我的模型</button>
              <button class="btn btn-ghost" id="llmOwnDelete" onclick="deleteLLM()" style="display:none">删除当前模型</button>
            </div>
          </div>
        </div>
        </div>
      </div>

      <div class="set-pane" id="set-sources">
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>数据与来源</h3>
            <span class="sub">行情与日历由平台统一；资讯可在已发布来源里选择，不影响成交、结算与排名。</span>
            <span class="side" id="srcUserUpdated">平台统一口径</span></div>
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
          <div class="sec-head"><h3><span class="dot"></span>交易资格</h3>
            <span class="sub">按交易经验与 20 日日均资产计算；未开通的板块不会进入候选池与买入入口。</span>
            <span class="side"><button class="btn btn-ghost mini" onclick="loadEligibility()">刷新</button></span></div>
          <div class="hint" style="line-height:1.8;margin-bottom:10px">按当前账号的交易经验与 20 日日均资产计算。未具备资格的板块不会出现在行情、榜单、搜索、AI 候选池与交易入口；已持仓但资格失效的标的仅允许 AI 卖出。</div>
          <div class="grid g3" id="eligSummary"></div>
        </div>
        <div class="grid g2 auto-grid" id="eligCards" style="--auto-grid-min:300px;--auto-grid-gap:14px;margin-top:14px"></div>
        <div class="card mt14">
          <div class="sec-head"><h3><span class="dot"></span>资格流水</h3>
            <span class="sub">仅展示最近 20 条申请、授予、撤销与风险确认记录。</span></div>
          <div class="tbl-wrap"><table class="tbl"><thead><tr><th>时间</th><th>能力</th><th>动作</th><th>变更</th><th>原因</th></tr></thead>
          <tbody id="eligEvents"><tr><td colspan="5"><div class="empty"><b>加载中</b><span>正在读取最近 20 条资格记录…</span></div></td></tr></tbody></table></div>
        </div>
      </div>

      <div class="set-pane" id="set-system">
        <div class="card">
          <div class="sec-head"><h3><span class="dot"></span>系统设置</h3>
            <span class="sub">主题与动效只影响显示，不改变数据与决策结果。</span></div>
        <div class="theme-pick">
          <div class="theme-pick-head"><span>界面主题</span><b id="themeNow">深色 + Dark</b></div>
          <div class="theme-grid" id="themeGrid">
            <button class="theme-tile" data-theme="1" onclick="setTheme(1)"><span class="theme-swatch ts1"></span><span class="theme-meta"><b>01 科幻战术指挥舱</b><small>战术 HUD · 荧光绿</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="3" onclick="setTheme(3)"><span class="theme-swatch ts3"></span><span class="theme-meta"><b>02 国风武侠镖局</b><small>宣纸 · 朱砂</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile" data-theme="6" onclick="setTheme(6)"><span class="theme-swatch ts6"></span><span class="theme-meta"><b>03 卡牌桌游大厅</b><small>绿呢 · 牌桌</small></span><span class="theme-check">✓</span></button>
            <button class="theme-tile on" data-theme="9" onclick="setTheme(9)"><span class="theme-swatch ts9"></span><span class="theme-meta"><b>04 深色 + Dark</b><small>曜石 · 冷蓝</small></span><span class="theme-check">✓</span></button>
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
<div id="aglModal" class="modal-mask" onclick="if(event.target===this&&this.dataset.lockClose!=='1')closeModal()">
  <div class="modal-card" id="aglModalCard"></div>
</div>

<script>
/* ==================== 基础 ==================== */
var S = {
  me: null, data: null, quotes: {}, kline: null, code: '', mode: 'advise',
  watchlist: [], watchlistLoaded: false,
  chartPeriod: 'minute', klineSeq: 0, sourceCatalog: null, sourceUsage: null,
  avatarPick: 'a1', risk: 'balanced', riskSaved: 'balanced', autoOn: 0, indexes: {}, tradingOpen: null,
  logCat: '', logAll: false, logData: null, setTab: 'profile',
  tradeDock: 'positions', inspector: 'order', lastDecisions: [], lastSummary: '', preopen: null,
  preopenShownPlan: null, lastDecisionsSource: '', screen: 'home', scrollPos: {},
  aiTab: 'auto', advices: [], traces: [],
  mandate: null, autopilot: null, adviceStats: null, autoTickTimer: null,
  paramAILoading: false,
  elig: null, tradeSellOnly: false, tradeViewOnly: false, tradePickEstimate: 0,
  aiOpp: null, aiOppTab: 'all', aiOppMeta: null, aiOppLoading: false, stockNames: {}, nameReq: {},
  homeLoaded: false, homeLoading: false,
  homeMarket: null, homeSectors: [], homeConcepts: [], homeMktAt: 0, homeMktLoading: false,
  rankRows: [], rankDate: '', rankMinEquity: 0,
  aiData: {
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
function uiEmpty(title, sub){
  return '<div class="empty"><b>' + title + '</b>' + (sub ? '<span>' + sub + '</span>' : '') + '</div>';
}
function uiEmptyRow(cols, title, sub){
  return '<tr><td colspan="' + cols + '">' + uiEmpty(title, sub) + '</td></tr>';
}
function uiError(what, err){
  return '<div class="empty err"><b>' + what + '加载失败</b><span>' + logEsc(err || '未知错误') + ' · 可点右上刷新重试</span></div>';
}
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
function tipHide(){ var t=$('tip'); if(t){t.style.display = 'none'; t.innerHTML='';} chartTipActive=null; }
var chartTipActive=null;
function chartTipFromEvent(e){
  var n=e.target;
  if(!n||!n.closest) return null;
  return n.closest('[data-chart-tip]')||n.closest('[data-mandate-tip]');
}
function chartTipHTML(el){
  if(el.hasAttribute && el.hasAttribute('data-mandate-tip') && typeof mandateTipHTML === 'function') return mandateTipHTML(el);
  return el.getAttribute('data-chart-tip')||'';
}
document.addEventListener('mouseover', function(e){
  var el=chartTipFromEvent(e); if(!el) return;
  chartTipActive=el; tipShow(chartTipHTML(el), e.clientX, e.clientY);
});
document.addEventListener('mousemove', function(e){
  if(!chartTipActive) return;
  if(!document.body.contains(chartTipActive)){ tipHide(); return; }
  tipShow(chartTipHTML(chartTipActive), e.clientX, e.clientY);
});
document.addEventListener('mouseout', function(e){
  var el=chartTipFromEvent(e); if(!el) return;
  if(e.relatedTarget && el.contains && el.contains(e.relatedTarget)) return;
  tipHide();
});
function openModal(html, cls, lockClose){
  var m = $('aglModal'); if(!m) return;
  var pending = S.confirmResolve;
  if(pending){ S.confirmResolve = null; pending(false); }
  var card = $('aglModalCard');
  card.className = 'modal-card' + (cls ? ' ' + cls : '');
  card.innerHTML = html;
  m.dataset.lockClose = lockClose ? '1' : '0';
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
    if(m && m.classList.contains('on') && m.dataset.lockClose!=='1') closeModal();
  }
});
function modalError(e){ closeModal(); toast(e && e.message ? e.message : '操作失败', true); }

var API_TIMEOUT_MS = 30000;
var apiInflight = Object.create(null);
function cloneJSON(v){
  if(v === null || typeof v !== 'object') return v;
  if(typeof structuredClone === 'function'){
    try{ return structuredClone(v); }catch(e){}
  }
  try{ return JSON.parse(JSON.stringify(v)); }catch(e){ return v; }
}
function cloneApiError(err){
  if(!err || typeof err !== 'object') return err;
  var out = new Error(err.message || '请求失败');
  out.name = err.name || 'Error';
  if(err.code !== undefined) out.code = err.code;
  if(err.timeoutMs !== undefined) out.timeoutMs = err.timeoutMs;
  if(err.data !== undefined) out.data = cloneJSON(err.data);
  return out;
}
function apiTimeoutError(ms){
  var sec = Math.max(1, Math.round(ms / 1000));
  var err = new Error('请求超时（' + sec + '秒），请稍后重试');
  err.code = 'timeout';
  err.timeoutMs = ms;
  return err;
}
async function apiRequest(path, opts, method){
  var headers = {'Content-Type':'application/json'};
  var init = {method: method, headers: headers, credentials:'same-origin', body: opts.body ? JSON.stringify(opts.body) : null};
  // 背景数据不参与首屏加载遮罩的 inflight 计数。
  if(opts.background) init.plIgnore = true;
  var timeoutMs = (opts.timeoutMs === 0) ? 0 : (Number(opts.timeoutMs) > 0 ? Number(opts.timeoutMs) : API_TIMEOUT_MS);
  var controller = (typeof AbortController === 'function') ? new AbortController() : null;
  if(controller) init.signal = controller.signal;
  var timer = null, timedOut = false;
  var req = fetch(path, init);
  if(timeoutMs > 0){
    if(controller){
      timer = setTimeout(function(){
        timedOut = true;
        try{ controller.abort(); }catch(e){}
      }, timeoutMs);
    }else{
      req = Promise.race([req, new Promise(function(_, reject){
        timer = setTimeout(function(){ timedOut = true; reject(apiTimeoutError(timeoutMs)); }, timeoutMs);
      })]);
    }
  }
  try{
    var res = await req;
    if(res.status === 401){ logout(true); throw new Error('登录已过期'); }
    var js = await res.json().catch(function(){ return {}; });
    if(timedOut) throw apiTimeoutError(timeoutMs);
    if(js && js.error){
      var err = new Error(js.error); err.code = js.code; err.data = js; throw err;
    }
    return js;
  }catch(err){
    if(timedOut) throw apiTimeoutError(timeoutMs);
    throw err;
  }finally{
    if(timer) clearTimeout(timer);
  }
}
async function api(path, opts){
  opts = opts || {};
  var method = String(opts.method || 'GET').toUpperCase();
  // 只对无请求体的 GET 做同 URL 进行中请求去重；POST/PUT 等写请求永不合并。
  var dedupe = method === 'GET' && !opts.body && !opts.noDedupe;
  var base = dedupe ? apiInflight[path] : null;
  if(!base){
    base = apiRequest(path, opts, method);
    if(dedupe){
      apiInflight[path] = base;
      var settle = function(){
        if(apiInflight[path] === base) delete apiInflight[path];
      };
      base.then(settle, settle);
    }
  }
  try{
    var js = await base;
    // 同一 URL 的并发 GET 只发一次网络请求，但每个调用方拿到独立副本，避免共享可变响应对象。
    return dedupe ? cloneJSON(js) : js;
  }catch(err){
    if(dedupe) throw cloneApiError(err);
    throw err;
  }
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
    window.__aglFrozen = !!r.frozen;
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
    toast('帐号已创建：已发放 10 万初始资金，可在设置中追加资金');
  }catch(e){ $('rgMsg').innerText = '创建失败：' + e.message; }
}

async function logout(silent){
  try{ await fetch('/api/logout', {method:'POST', credentials:'same-origin'}); }catch(e){}
  // 整页重载：清空所有轮询定时器与上一位用户的内存状态，避免换号后串数据。
  try{ sessionStorage.setItem('agl_flash', silent ? '登录已过期，请重新登录' : '已退出'); }catch(e){}
  window.location.reload();
}

// 统一轮询调度：页面不可见时跳过；同一 key 只保留一个定时器，且上一次任务结束后才允许下一轮。
var pollers = Object.create(null);
var pollingStarted = false;
function pollEvery(key, ms, task){
  if(pollers[key]) return;
  var state = {timer: null, running: false};
  pollers[key] = state;
  function tick(){
    if(document.visibilityState === 'hidden') return;
    if(state.running) return;
    state.running = true;
    var out;
    try{ out = task(); }catch(e){ state.running = false; return; }
    if(out && typeof out.then === 'function'){
      out.then(function(){ state.running = false; }, function(){ state.running = false; });
    }else{
      state.running = false;
    }
  }
  state.timer = setInterval(tick, ms);
}
function startPolling(){
  if(pollingStarted) return;
  pollingStarted = true;
  pollEvery('newsTick', 1000, newsTick);
  pollEvery('data', 20000, function(){ return loadData(true); });
  pollEvery('opportunities', 30000, function(){ if(S.screen === 'home' || S.screen === 'trade') return loadAIOpportunities(false); });
  pollEvery('homeMarket', 60000, function(){ if(S.screen === 'home') return loadHomeMarket(false); });
  pollEvery('homeData', 60000, function(){ if(S.screen === 'home') return refreshHomeData(false); });
  pollEvery('traces', 5000, function(){ if(S.screen === 'ai') return loadTraces(true); });
}

async function enter(){
  if(window.PL)PL.begin();
  $('gate').style.display = 'none';
  $('shell').className = 'on';
  showFrozenNotice();
  await loadMe();
  var bootScreen = readNavScreen();
  var bootLoads = [loadEligibility().then(function(){ return loadData(); })];
  // 首页账本随 /api/home 聚合返回，避免首屏重复加载；其它页面仍需单独加载账本。
  if(bootScreen !== 'home') bootLoads.push(loadLedger());
  await Promise.all(bootLoads);
  if(bootScreen === 'home'){
    await loadHomeBundle(false);
  }else if(bootScreen === 'trade' || bootScreen === 'portfolio'){
    var bootJobs = [loadTrades()];
    if(bootScreen === 'trade') bootJobs.push(loadWatchlist());
    await Promise.all(bootJobs);
  }else if(bootScreen === 'market'){
    await loadIndexes();
  }
  restoreNavState();
  startClock();
  startPolling();
  if(window.PL)PL.end();
}

/* ==================== 数据加载 ==================== */
function showFrozenNotice(){
  if(!window.__aglFrozen){ var old=document.getElementById('aglFrozenBanner'); if(old) old.remove(); return; }
  if(document.getElementById('aglFrozenBanner')) return;
  var d=document.createElement('div');
  d.id='aglFrozenBanner';
  d.style.cssText='position:sticky;top:0;z-index:9999;padding:10px 16px;background:#3a2a08;border-bottom:1px solid #8a6516;color:#ffd98a;font-size:13px;line-height:1.6;text-align:center;font-weight:600';
  d.innerText='账号交易已冻结：仍可查看数据，但不能下单、自动交易或调整资金，请联系管理员解冻。';
  document.body.insertBefore(d, document.body.firstChild);
}
async function loadMe(){
  S.me = await api('/api/me');
  S.mode = S.me.mode || 'advise';
  S.mandate = S.me.mandate || null;
  S.autopilot = S.me.autopilot || null;
  var u = S.me.user;
  $('hudName').innerText = u.nickname || u.username;
  $('hudAvatar').innerText = avatarEmoji(u.avatar);
  $('stNick').value = u.nickname || '';
  S.riskSaved = RISK_MODE_INFO[u.risk_level] ? u.risk_level : 'balanced';
  S.risk = S.riskSaved;
  if($('stAvatarAdmin')) $('stAvatarAdmin').style.display = u.role === 'admin' ? 'grid' : 'none';
  pickRisk(S.riskSaved, true);
  pickAvatar(u.avatar);
  setModeUI(S.mode);
  renderLLM(S.me.llm || {});
  if($('stInitial')) $('stInitial').innerText = '¥' + fmt(S.me.account.initial_capital || S.me.account.invested_capital || 0, 0);
  $('stInvested').innerText = '¥' + fmt(S.me.account.invested_capital, 0);
  $('stCash').innerText = '¥' + fmt(S.me.account.cash, 0);
}

/* ==================== AI 模型（平台模型选择 + 我的模型） ==================== */
function llmSelfLabel(llm){
  var deep = String((llm && llm.model_deep) || '').trim();
  if(llm && llm.own_ready === true && deep) return '我的模型（' + deep + '）';
  return '我的模型（未配置）';
}
var LLM_OWN_ID = 0;
var LLM_OWN_HAS_KEY = false;
function llmTab(which){
  var add = which === 'add';
  if($('llmTabSelect')){
    $('llmTabSelect').classList.toggle('on', !add);
    $('llmTabSelect').setAttribute('aria-selected', add ? 'false' : 'true');
  }
  if($('llmTabAdd')){
    $('llmTabAdd').classList.toggle('on', add);
    $('llmTabAdd').setAttribute('aria-selected', add ? 'true' : 'false');
  }
  if($('llmSelectBlock')) $('llmSelectBlock').classList.toggle('on', !add);
  if($('llmAddBlock')) $('llmAddBlock').classList.toggle('on', add);
}
function llmPersonalByID(llm, id){
  var list = (llm && Array.isArray(llm.personal_models)) ? llm.personal_models : [];
  for(var i = 0; i < list.length; i++){ if(Number(list[i] && list[i].id) === Number(id)) return list[i]; }
  return null;
}
function llmSetSelectVal(el, val){
  if(!el) return;
  var s = (val === null || val === undefined) ? '' : String(val);
  el.value = s;
  if(el.value !== s && s !== ''){
    var opt = document.createElement('option');
    opt.value = s; opt.textContent = s + '（已保存）';
    el.appendChild(opt);
    el.value = s;
  }
}
function llmFillOwnForm(llm, id){
  var m = id ? llmPersonalByID(llm, id) : null;
  var nameEl = $('llmName');
  if(nameEl) nameEl.value = m ? (m.name || '') : '';
  var prov = m ? (m.provider || '') : '';
  var modelName = m ? (m.model_deep || '') : '';
  $('llmProvider').value = prov;
  $('llmBase').value = m ? (m.base_url || '') : '';
  $('llmModel').value = modelName;
  $('llmBudget').value = m && m.daily_budget > 0 ? m.daily_budget : '';
  if(typeof llmReasoningRenderSelect === 'function'){
    llmReasoningRenderSelect($('llmReasoning'), prov, modelName, m ? (m.reasoning_effort || '') : '', $('llmReasoningHint'));
  }
  $('llmWeb').checked = !!(m && m.web_search);
  $('llmKey').value = '';
  LLM_OWN_HAS_KEY = !!(m && m.has_key);
  $('llmKey').placeholder = LLM_OWN_HAS_KEY ? '已保存，留空不修改' : '请输入 API Key';
  if($('llmFormTitle')) $('llmFormTitle').innerText = m ? ('编辑我的大模型：' + String(m.name || m.model_deep || '')) : '新增我的大模型';
  if($('llmCancelEdit')) $('llmCancelEdit').style.display = m ? '' : 'none';
  if($('llmOwnDelete')){
    $('llmOwnDelete').disabled = !m;
    $('llmOwnDelete').style.display = m ? '' : 'none';
  }
}
function llmReasoningInputsChanged(){
  var p = $('llmProvider'), m = $('llmModel'), r = $('llmReasoning'), h = $('llmReasoningHint');
  if(typeof llmReasoningRenderSelect !== 'function') return;
  llmReasoningRenderSelect(r, p ? p.value : '', m ? m.value.trim() : '', r ? r.value : '', h);
}
(function(){
  var p = $('llmProvider'), m = $('llmModel');
  if(p) p.addEventListener('change', llmReasoningInputsChanged);
  if(m) m.addEventListener('input', llmReasoningInputsChanged);
})();
function llmProviderLabel(p){
  if(p === 'openai-compat') return 'OpenAI 兼容';
  if(p === 'anthropic') return 'Anthropic';
  return String(p || '未设置协议');
}
function renderLLMOwnOptions(llm){
  var sel = $('llmOwnSelect');
  if(!sel) return;
  var list = Array.isArray(llm.personal_models) ? llm.personal_models : [];
  sel.innerHTML = '';
  var placeholder = document.createElement('option');
  placeholder.value = '';
  placeholder.textContent = list.length ? '请选择我的模型' : '暂无已保存模型，点击右上角新增';
  sel.appendChild(placeholder);
  for(var i = 0; i < list.length; i++){
    var m = list[i] || {};
    var id = Number(m.id) || 0;
    if(!id) continue;
    var opt = document.createElement('option');
    opt.value = 'self:' + id;
    var label = String(m.name || m.model_deep || ('模型 ' + id));
    if(m.enabled === false) label += '（未启用）';
    if(m.active === true) label += ' · 使用中';
    opt.textContent = label;
    sel.appendChild(opt);
  }
  sel.value = LLM_OWN_ID && llmPersonalByID(llm, LLM_OWN_ID) ? ('self:' + LLM_OWN_ID) : '';
}
function renderLLMPersonal(llm){
  llm = llm || {};
  var candidate = 0;
  if(LLM_OWN_ID && llmPersonalByID(llm, LLM_OWN_ID)) candidate = LLM_OWN_ID;
  LLM_OWN_ID = candidate;
  renderLLMOwnOptions(llm);
  llmFillOwnForm(llm, candidate);
}
function onLLMOwnSelect(value){
  if(!value){ newLLM(); return; }
  var id = 0;
  if(String(value).indexOf('self:') === 0) id = Number(String(value).slice(5)) || 0;
  if(!id || !llmPersonalByID((S.me && S.me.llm) || {}, id)){ newLLM(); return; }
  LLM_OWN_ID = id;
  llmFillOwnForm((S.me && S.me.llm) || {}, id);
}
function editLLM(id){
  id = Number(id) || 0;
  if(!llmPersonalByID((S.me && S.me.llm) || {}, id)){ toast('模型不存在或已删除', true); return; }
  LLM_OWN_ID = id;
  if($('llmOwnSelect')) $('llmOwnSelect').value = 'self:' + id;
  llmFillOwnForm((S.me && S.me.llm) || {}, id);
  if($('llmName')) $('llmName').focus();
}
function newLLM(){
  LLM_OWN_ID = 0;
  if($('llmOwnSelect')) $('llmOwnSelect').value = '';
  llmFillOwnForm({}, 0);
  if($('llmName')) $('llmName').focus();
}
function llmFallbackChoice(llm, values){
  var activeID = String((llm && llm.active_model_id) || '');
  var activeSource = String((llm && llm.active_source) || 'none');
  if(activeSource === 'platform'){
    if(values.indexOf('') >= 0) return '';
    if(activeID && values.indexOf(activeID) >= 0) return activeID;
  }
  if(activeSource === 'user' && activeID && values.indexOf(activeID) >= 0) return activeID;
  if(activeSource === 'user' && values.indexOf('self') >= 0) return 'self';
  if(values.indexOf('') >= 0) return '';
  if(values.indexOf('self') >= 0) return 'self';
  return values.length ? values[0] : '';
}
var LLM_ACTIVE_CHOICE = '';
var LLM_HAS_CHOICE = false;
function llmSelectedLabel(){
  var select = $('llmChoice');
  if(!select || select.selectedIndex < 0) return '';
  var opt = select.options[select.selectedIndex];
  return opt ? opt.textContent : '';
}
function updateLLMPendingUI(){
  var select = $('llmChoice');
  var btn = $('llmChoiceSave');
  var hint = $('llmPendingHint');
  if(!select || !btn) return;
  var value = select.value;
  var same = value === LLM_ACTIVE_CHOICE;
  if(!LLM_HAS_CHOICE){
    if(hint) hint.innerText = '暂时没有可用的模型';
    btn.disabled = true;
    btn.innerText = '暂无可用模型';
    return;
  }
  btn.disabled = same;
  btn.innerText = same ? '当前使用中' : '应用此模型';
  if(hint){
    if(same) hint.innerText = '当前已在使用此模型';
    else hint.innerText = '待应用：' + (llmSelectedLabel() || '所选模型');
  }
}
function onLLMChoiceChange(){
  updateLLMPendingUI();
}
function renderLLM(llm){
  llm = llm || {};
  var hasKey = llm.has_key === true;
  // 我的模型表单：只回填服务端返回的已保存值，不预置任何默认值。
  $('llmProvider').value = llm.provider || '';
  $('llmBase').value = llm.base_url || '';
  $('llmModel').value = llm.model_deep || '';
  $('llmBudget').value = llm.daily_budget > 0 ? llm.daily_budget : '';
  $('llmWeb').checked = llm.web_search === true;
  $('llmKey').placeholder = hasKey ? '已保存，留空不修改' : '请输入 API Key';
  $('llmStatus').innerText = hasKey ? '已配置 API Key' + (llm.enabled ? '（已启用）' : '（未启用）') : '未配置 API Key';

  // 平台模型下拉：完全由后端返回的模型目录动态生成，页面不写死任何模型或默认值。
  var models = Array.isArray(llm.models) ? llm.models : [];
  var personalModels = Array.isArray(llm.personal_models) ? llm.personal_models : [];
  var defaultName = String(llm.default_model_name || '').trim();
  var allowOverride = llm.allow_override === true;
  var ownReady = llm.own_ready === true;
  var platformEnabled = llm.platform_enabled !== false;
  var selected = String(llm.selected_model_id || '');
  var select = $('llmChoice');
  var saveBtn = $('llmChoiceSave');
  var hint = $('llmChoiceHint');
  var active = $('llmActiveStatus');

  var platformOpts = [];
  if(defaultName) platformOpts.push({value:'', text:'平台默认', detail:'跟随管理员默认模型（' + defaultName + '）', kind:'平台'});
  for(var i = 0; i < models.length; i++){
    var m = models[i] || {};
    var mid = String(m.id || '');
    if(!mid) continue;
    platformOpts.push({value:mid, text:String(m.name || mid), detail:String(m.note || '平台开放模型'), kind:'平台'});
  }
  var personalOpts = [];
  if(allowOverride){
    for(var p = 0; p < personalModels.length; p++){
      var pm = personalModels[p] || {};
      if(pm.enabled !== true || pm.has_key !== true) continue;
      var pid = Number(pm.id) || 0;
      if(!pid || !pm.provider || !pm.base_url || !pm.model_deep) continue;
      personalOpts.push({value:'self:' + pid, text:String(pm.name || pm.model_deep),
        detail:llmProviderLabel(pm.provider) + ' · ' + String(pm.model_deep || ''), kind:'我的'});
    }
    // 旧版单模型兼容值：新版本已迁移为 personal_models，仅在尚无目录记录时保留。
    if(!personalModels.length && llm.has_key === true && llm.model_deep){
      personalOpts.push({value:'self', text:llmSelfLabel(llm), detail:'旧版单模型配置', kind:'我的'});
    }
  }

  var groups = [];
  if(platformOpts.length) groups.push({label:'平台模型', items:platformOpts});
  if(personalOpts.length) groups.push({label:'我的模型', items:personalOpts});
  var opts = [];
  for(var g = 0; g < groups.length; g++) opts = opts.concat(groups[g].items);
  var values = opts.map(function(o){ return o.value; });
  var platformAvailable = platformEnabled && (!!defaultName || models.length > 0);
  var hasChoice = opts.length > 0;

  if(select){
    select.innerHTML = '';
    for(var gi = 0; gi < groups.length; gi++){
      var group = document.createElement('optgroup');
      group.label = groups[gi].label;
      for(var j = 0; j < groups[gi].items.length; j++){
        var item = groups[gi].items[j];
        var opt = document.createElement('option');
        opt.value = item.value;
        opt.textContent = item.text;
        group.appendChild(opt);
      }
      select.appendChild(group);
    }
    select.disabled = !hasChoice;
    if(hasChoice){
      select.value = values.indexOf(selected) >= 0 ? selected : llmFallbackChoice(llm, values);
    }
  }
  if(saveBtn) saveBtn.disabled = !hasChoice;

  var activeSource = String(llm.active_source || 'none');
  var activeID = String(llm.active_model_id || '');
  var activeChoice = '';
  if(activeSource === 'user' && activeID && values.indexOf(activeID) >= 0) activeChoice = activeID;
  else if(activeSource === 'platform'){
    if(activeID && values.indexOf(activeID) >= 0) activeChoice = activeID;
    else if(values.indexOf('') >= 0) activeChoice = '';
  }
  LLM_HAS_CHOICE = hasChoice;
  LLM_ACTIVE_CHOICE = activeChoice;
  if($('llmModelCount')) $('llmModelCount').innerText = hasChoice ? (values.length + ' 个可用') : '暂无可用';
  updateLLMPendingUI();

  if(active){
    var activeName = String(llm.active_model_name || '').trim();
    if(activeSource === 'platform'){
      active.innerText = (activeName || '平台默认模型') + '（平台）';
    }else if(activeSource === 'user'){
      active.innerText = (activeName || '我的模型') + '（我的模型）';
    }else{
      active.innerText = '规则引擎（未配置可用模型）';
    }
    if($('llmActiveMeta')){
      if(activeSource === 'platform') $('llmActiveMeta').innerText = platformEnabled ? '来自平台模型目录' : '平台模型未启用，当前回退到平台默认或本地规则';
      else if(activeSource === 'user') $('llmActiveMeta').innerText = '来自你保存的我的模型';
      else $('llmActiveMeta').innerText = '未配置可用模型，将使用本地规则引擎';
    }
    if($('llmStatus')){
      if(activeSource === 'platform') $('llmStatus').innerText = '平台模型：' + (activeName || '平台默认');
      else if(activeSource === 'user') $('llmStatus').innerText = '我的模型' + (hasKey ? '（已配置）' : '（未配置）');
      else $('llmStatus').innerText = '规则引擎（未配置可用模型）';
    }
  }

  var hints = [];
  var hintWarn = false;
  var selectedInOptions = values.indexOf(selected) >= 0;
  if(!platformAvailable){
    hintWarn = true;
    hints.push(platformEnabled ? '当前无平台模型可用。' : '平台模型未启用，当前无平台模型可用。');
    if(allowOverride){
      if(ownReady){
        hints.push(selected === '' ? '平台默认不可用，已回退至「我的模型」。' : '当前使用「我的模型」。');
      }else{
        hints.push('「我的模型」尚未配置完整，当前将使用本地规则引擎，请在下方完善并保存。');
      }
    }else{
      hints.push('管理员未开放「我的模型」，当前将使用本地规则引擎。');
    }
  }
  if(llm.selection_valid === false){
    hintWarn = true;
    if(selected === 'self' && allowOverride && !ownReady){
      hints.push('原选择「我的模型」已失效，已回退至当前生效模型；请先在下方保存完整的「我的模型」配置，或改选平台模型。');
    }else if(hasChoice){
        hints.push('原选择已失效，已回退至当前生效模型；已保留可回退的选项，确认后点击「应用此模型」即可。');
    }else{
      hints.push('原选择已失效，当前没有可用的回退模型。');
    }
  }else if(!selectedInOptions && selected !== ''){
    hintWarn = true;
    hints.push(hasChoice ? '原选择不在可选范围内，已回退至当前生效模型；请确认后保存。' : '原选择不在可选范围内，当前没有可用的回退模型。');
  }
  if(!hints.length){
    if(!allowOverride){
      hints.push('当前仅可选择管理员已开放的平台模型；点击模型卡片后应用生效。');
    }else{
      hints.push('点击模型卡片选择，再点击「应用此模型」立即生效；平台模型由管理员统一配置，仅显示已开放模型。');
    }
  }
  if(hint){
    hint.innerText = hints.join(' ');
    hint.className = 'hint' + (hintWarn ? ' llm-hint-warn' : '');
  }

  var ownHint = $('llmOwnHint');
  if(ownHint){
    if(!allowOverride){
      ownHint.innerText = '管理员未开放「我的模型」，当前仅可使用平台模型。';
      ownHint.className = 'hint llm-hint-warn';
    }else if(personalModels.length){
      ownHint.innerText = '已保存 ' + personalModels.length + ' 个自建模型；可在上方「选择大模型」中切换使用，或在这里新增、编辑、删除。';
      ownHint.className = 'hint';
    }else if(hasKey || llm.provider || llm.base_url || llm.model_deep){
      ownHint.innerText = '我的模型配置不完整；请补齐接口协议、模型、Base URL、每日预算与 API Key 并保存，保存后会自动切换为「我的模型」。';
      ownHint.className = 'hint';
    }else{
      ownHint.innerText = '尚未配置「我的模型」；请显式填写接口协议、模型、Base URL、每日预算与 API Key 并保存，保存后会自动切换为「我的模型」。';
      ownHint.className = 'hint';
    }
  }
  renderLLMPersonal(llm);
}

function avatarEmoji(a){
  var m = {a0:'👑',a1:'🦊',a2:'🐼',a3:'🦅',a4:'🐺',a5:'🐯',a6:'🦁'};
  return m[a] || '🦊';
}

async function loadData(quiet){
  try{
    var d = await api('/api/data');
    var q = d.quotes || {};
    // 机会榜选中的股票不在自选池里，轮询 /api/data 不能把它的盘口快照丢掉。
    if(S.code && !q[S.code] && S.quotes && S.quotes[S.code]) q[S.code] = S.quotes[S.code];
    S.data = d; S.quotes = q;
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
  if(S.data && S.data.today_pnl !== undefined && S.data.today_pnl !== null){
    dp = Number(S.data.today_pnl) || 0;
  }else if(S.ledger && S.ledger.length > 1){
    dp = S.ledger[S.ledger.length-1].total_assets - S.ledger[S.ledger.length-2].total_assets;
  }
  el.innerHTML = '<span class="' + cls(dp) + '">' + (dp>=0?'+':'') + fmt(dp, 0) + '</span>';
}

function clockHM(iso){
  if(!iso) return '--';
  try{ return new Date(iso).toLocaleTimeString('zh-CN', {hour:'2-digit', minute:'2-digit'}); }catch(e){ return '--'; }
}

// 非交易时段参考分析结果落到 AI 自主 tab 与全局摘要：展示下一交易日观察清单与任务参考条件，不是固定指令。
function applyPreopenStatus(p){
  if(!p || !p.decisions || !p.decisions.length) return;
  // 同一份盘前参考不重复覆盖；但新一轮参考到达时必须刷新摘要与参考卡。
  var shown = p.plan_id ? String(p.plan_id) : (p.last_at || '');
  if(shown && S.preopenShownPlan === shown) return;
  if(shown) S.preopenShownPlan = shown;
  var round = p.round || p.rounds_today || 1;
  var meta = '盘前参考分析第 ' + round + ' 轮' + (p.last_at ? ' · ' + clockHM(p.last_at) : '') + ' · 仅作下一交易日观察与条件参考，开盘后结合当日行情与资讯重新决策';
  if(p.latest_failed) meta += ' · 最新一轮无有效参考，显示上一版参考';
  S.aiData.auto.summary = p.summary || '';
  S.aiData.auto.decisions = p.decisions || [];
  S.aiData.auto.meta = meta;
  if(S.mode === 'auto'){
    S.lastSummary = S.aiData.auto.summary;
    S.lastSummaryAt = Date.now();
    S.lastDecisions = S.aiData.auto.decisions;
    S.lastDecisionsSource = 'preopen';
    S.lastDecisionsLive = true;
    renderTradeAI();
  }
  if(S.aiTab === 'auto' && S.screen === 'ai') renderAITab(false);
}

function applyWatchlistPayload(arr){
  S.watchlist = arr || [];
  S.watchlistLoaded = true;
  S.quotes = S.quotes || {};
  (S.watchlist || []).forEach(function(q){ if(q && q.code) S.quotes[q.code] = q; });
}
async function loadWatchlist(){
  try{ applyWatchlistPayload(await api('/api/watchlist')); }
  catch(e){ S.watchlist = S.watchlist || []; }
}

function applyLedgerPayload(list){
  S.ledger = list || [];
  updateHudPnl();
}
async function loadLedger(){
  try{ applyLedgerPayload(await api('/api/ledger')); }
  catch(e){ S.ledger = S.ledger || []; updateHudPnl(); }
}
function applyTradesPayload(list){ S.trades = list || []; }
async function loadTrades(){
  try{ applyTradesPayload(await api('/api/trades')); }
  catch(e){ S.trades = S.trades || []; }
}
function applyIndexesPayload(indexes){
  S.indexes = indexes || {};
  try{ renderAssetCurve(); }catch(e){}
}
async function loadIndexes(){
  try{ applyIndexesPayload(await api('/api/indexes')); }
  catch(e){ S.indexes = S.indexes || {}; try{ renderAssetCurve(); }catch(e2){} }
}

async function refreshAll(){
  var klineCode = S.code || (S.data && S.data.quotes ? Object.keys(S.data.quotes)[0] : 'sh600036');
  // 独立数据请求并行发出；渲染统一放到全部数据就绪之后，保留原有渲染依赖（账本/指数/行情/榜单等）。
  var jobs = [loadLedger(), loadWatchlist(), loadIndexes(), loadRank(), loadTasks(),
    loadNews(), loadAdvice(), loadAutopilot(), loadTraces(), loadKline(klineCode), loadTrades()];
  await Promise.all(jobs.map(function(p){ return (p && p.catch) ? p.catch(function(){}) : p; }));
  try{ renderWatchlist(); }catch(e){}
  try{ $('kRank').innerText = S.myRank ? ('#' + S.myRank.rank) : '--'; }catch(e){}
  renderHome();
  updateTier();
  try{ renderAssetCurve(); }catch(e){}
  try{ renderTradePanel(); }catch(e){}
  try{ renderAITab(false); }catch(e){}
  try{ loadHomeMarket(false); }catch(e){}
}

var HOME_SECTION_KEYS = ['ledger','watchlist','indexes','rank','tasks','advice','autopilot','trace','trades'];
// 把 /api/home 的成功段写回原有 S 字段；单段应用失败时返回 failed，由调用方逐项回退。
function applyHomeBundlePayload(bundle){
  var errors = bundle.errors || {};
  var failed = {};
  function run(key, fn){
    if(errors[key] || bundle[key] === undefined || bundle[key] === null){
      failed[key] = errors[key] || '数据缺失';
      return;
    }
    try{ fn(bundle[key]); }
    catch(e){ failed[key] = (e && e.message) ? e.message : String(e); }
  }
  run('ledger', applyLedgerPayload);
  run('watchlist', applyWatchlistPayload);
  run('indexes', applyIndexesPayload);
  run('rank', applyRankPayload);
  run('tasks', applyTasksPayload);
  run('advice', applyAdvicePayload);
  run('autopilot', applyAutopilotPayload);
  run('trace', function(list){ applyTracesPayload(list, false); });
  run('trades', applyTradesPayload);
  HOME_SECTION_KEYS.forEach(function(k){
    if(!failed[k] && (errors[k] || bundle[k] === undefined || bundle[k] === null)) failed[k] = errors[k] || '数据缺失';
  });
  return failed;
}
// 单段回退：仅对聚合中失败/缺失的段调用原逐项 loader。
function legacyHomeLoader(key){
  switch(key){
    case 'ledger': return loadLedger();
    case 'watchlist': return loadWatchlist();
    case 'indexes': return loadIndexes();
    case 'rank': return loadRank();
    case 'tasks': return loadTasks();
    case 'advice': return loadAdvice();
    case 'autopilot': return loadAutopilot();
    case 'trace': return loadTraces();
    case 'trades': return loadTrades();
  }
  return null;
}

// 首页才需要的重数据；其它页面刷新时不再全量预取。
async function loadHomeBundle(ledgerAlreadyLoaded){
  if(S.homeLoading) return;
  S.homeLoading = true;
  try{
    // 资讯保持独立请求，与聚合并行，不阻塞首页其余数据。
    var newsJob = loadNews();
    var bundle = null;
    try{
      bundle = await api('/api/home', {timeoutMs: 60000});
      if(!bundle || bundle.ok !== true) throw new Error('首页聚合数据格式异常');
    }catch(e){ bundle = null; }
    var fallbackJobs = [];
    if(bundle){
      var failed = applyHomeBundlePayload(bundle);
      Object.keys(failed).forEach(function(key){
        if(key === 'ledger' && ledgerAlreadyLoaded) return;
        var job = legacyHomeLoader(key);
        if(job) fallbackJobs.push(job);
      });
    }else{
      // 聚合请求整体失败：回退旧逐项加载路径，保持首页功能可用。
      fallbackJobs = [loadWatchlist(), loadIndexes(), loadRank(), loadTasks(),
        loadAdvice(), loadAutopilot(), loadTraces(), loadTrades()];
      if(!ledgerAlreadyLoaded) fallbackJobs.push(loadLedger());
    }
    fallbackJobs.unshift(Promise.resolve(newsJob));
    await Promise.all(fallbackJobs.map(function(p){ return (p && p.catch) ? p.catch(function(){}) : p; }));
    try{ await loadKline(S.code || (S.data && S.data.quotes ? Object.keys(S.data.quotes)[0] : 'sh600036')); }catch(e){}
    try{ renderWatchlist(); }catch(e){}
    renderHome();
    updateTier();
    try{ renderTradePanel(); }catch(e){}
    try{ renderAITab(false); }catch(e){}
    S.homeLoaded = true;
    S.homeDataAt = Date.now();
    loadAIOpportunities(false);
    loadHomeMarket(true);
  }finally{
    S.homeLoading = false;
  }
}
function ensureHomeBundle(){
  if(!S.homeLoaded && !S.homeLoading) loadHomeBundle();
}

// 首页的账本、天梯、任务与 AI 观点只在首次登录加载过一次；回到首页时按 60 秒节流刷新。
async function refreshHomeData(force){
  if(!S.homeLoaded || S.homeLoading) return;
  if(!force && S.homeDataAt && Date.now() - S.homeDataAt < 60000) return;
  S.homeDataAt = Date.now();
  try{
    await Promise.all([loadLedger(), loadRank(), loadTasks(), loadAdvice(), loadAutopilot(), loadTraces()]
      .map(function(p){ return (p && p.catch) ? p.catch(function(){}) : p; }));
    renderHome();
    updateTier();
  }catch(e){}
}

async function loadHomeMarket(force){
  if(S.homeMktLoading) return;
  if(!force && S.homeMktAt && Date.now()-S.homeMktAt < 60000) return;
  S.homeMktLoading=true;
  try{
    var arr=await Promise.all([
      api('/api/market/overview', {background:true}).catch(function(){return null;}),
      api('/api/market/sectors?type=industry', {background:true}).catch(function(){return null;}),
      api('/api/market/sectors?type=concept', {background:true}).catch(function(){return null;})
    ]);
    if(arr[0]){
      var ov=arr[0].overview||arr[0];
      ov.meta=ov.meta||{as_of:ov.as_of,session:ov.session,source:ov.source,universe:ov.universe,completeness:ov.completeness,freshness_sec:ov.freshness_sec,source_health:ov.source_health};
      S.homeMarket=ov;
    }
    if(arr[1]) S.homeSectors=(arr[1].items||[]);
    if(arr[2]) S.homeConcepts=(arr[2].items||[]);
    S.homeMktAt=Date.now();
    renderHomePulse();
    renderHomeSectors();
  }finally{
    S.homeMktLoading=false;
  }
}

/* ==================== 导航 / 刷新状态 ==================== */
var NAV_KEY = 'agl_nav_v1', SCROLL_KEY = 'agl_scroll_v1';
var PL_REMOTE_SCREENS = {market:1,news:1,ai:1,report:1};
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
  if(s === 'home'){ ensureHomeBundle(); refreshHomeData(false); }
  if(s === 'rank'){ loadRank(); markRankViewed(); }
  if(s === 'trade'){
    if(!S.watchlistLoaded) loadWatchlist();
    var code = S.code || (S.data && S.data.quotes ? Object.keys(S.data.quotes)[0] : 'sh600036');
    if(!S.kline || S.kline.code !== code || S.kline.period !== (S.chartPeriod || 'minute')){
      try{ loadKline(code); }catch(e){}
    }
    setTimeout(redrawKline, 30); setTimeout(redrawKline, 260);
  }
  if(s === 'logs') loadLogs();
  if(s === 'proof') loadProof();
  if(s === 'daily') loadDailyReview();
  if(s === 'report') loadReport();
  if(s === 'interact') loadInteract();
  if(s === 'ai'){ applyRiskUI(S.riskSaved || 'balanced'); loadAdvice(); loadTraces(); loadAISourceStrip(); loadAutopilot(); }
  if(s === 'portfolio'){ renderPortfolio(); loadAttribution(); loadShadow(); loadShadowStrategies(); loadPortfolioRisk(); }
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
  if(s === 'home') scheduleHomeOppHeightFit();
}
function go(s){
  if(window.PL)PL.begin(!!PL_REMOTE_SCREENS[s]);
  saveScroll(S.screen);
  tipHide();
  activateScreen(s, true);
  restoreScroll(S.screen);
  if(window.PL)PL.end();
}
function restoreNavState(){
  var s = readNavScreen();
  if(window.PL)PL.begin(!!PL_REMOTE_SCREENS[s]);
  activateScreen(s, false);
  runScreenLoaders(S.screen);
  restoreScroll(S.screen);
  if(window.PL)PL.end();
}

/* ==================== 设置分页 ==================== */
/* ==================== 证据中心 ==================== */
var PROOF = {d:null, tab:'action', rows:[]};
function proofEsc(s){
  return String(s === null || s === undefined ? '' : s).replace(/[&<>"']/g, function(c){
    return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];
  });
}
function proofPct(v, d){
  if(v === null || v === undefined || isNaN(v)) return '<span class="muted">--</span>';
  var n = Number(v), cls = n > 0 ? 'up' : (n < 0 ? 'down' : 'flat');
  return '<span class="' + cls + ' num">' + (n > 0 ? '+' : '') + n.toFixed(d === undefined ? 2 : d) + '%</span>';
}
function proofNum(v, d){
  if(v === null || v === undefined || isNaN(v)) return '<span class="muted">--</span>';
  return '<span class="num">' + Number(v).toFixed(d === undefined ? 2 : d) + '</span>';
}
function proofCI(s){
  if(!s || !s.samples) return '<span class="muted">--</span>';
  return '<span class="num">' + Number(s.hit_lower || 0).toFixed(1) + '–' + Number(s.hit_upper || 0).toFixed(1) + '%</span>';
}
function proofGrade(s){
  if(!s || !s.samples) return '<span class="badge b-mute">无样本</span>';
  if(s.samples < 30) return '<span class="badge b-mute">样本不足</span>';
  if(Math.abs(s.t_stat || 0) >= 2) return '<span class="badge b-ok">统计显著</span>';
  return '<span class="badge b-warn">未显著</span>';
}
function proofVerdictClass(v){
  if(!v) return '';
  if(v.indexOf('证伪') >= 0) return 'bad';
  if(v.indexOf('显著') >= 0) return 'ok';
  if(v.indexOf('初步') >= 0) return 'warn';
  return '';
}
function loadProof(){
  api('/api/proof').then(renderProof).catch(function(e){ toast(e.message, true); });
}
function renderProof(d){
  if(!d) return;
  PROOF.d = d;
  var hero = $('proofHero');
  if(hero) hero.className = 'proof-hero ' + proofVerdictClass(d.verdict);
  var vb = $('proofVerdictBadge');
  if(vb) vb.innerHTML = proofEsc(d.verdict || '无结论');
  var sb = $('proofSampleBadge');
  if(sb) sb.innerHTML = '主口径 T+' + (d.main_horizon || 1) + ' · n=' + ((d.main && d.main.samples) || 0);
  var vn = $('proofVerdictNote');
  if(vn) vn.innerText = d.verdict_note || '';
  var method = $('proofMethod');
  if(method) method.innerText = d.method || '';

  var m = d.main || {};
  var kpi = [
    ['决策记录', d.records, '含被拒与候选', 'cyan'],
    ['已评估结果', d.evaluated, '每条最多 3 个口径', 'purple'],
    ['覆盖交易日', d.coverage_days + ' / ' + d.trading_days, '覆盖率 ' + Number(d.coverage_rate || 0).toFixed(0) + '%', 'gold'],
    ['主口径命中率', (m.samples ? Number(m.hit_rate || 0).toFixed(1) + '%' : '--'), m.samples ? ('95% 区间 ' + Number(m.hit_lower || 0).toFixed(1) + '–' + Number(m.hit_upper || 0).toFixed(1) + '%') : '暂无样本', 'up']
  ];
  var kb = $('proofKpi');
  if(kb) kb.innerHTML = kpi.map(function(x){
    return '<div class="pk"><div class="k">' + x[0] + '</div><div class="v ' + x[3] + '">' + x[1] +
      '</div><div class="s">' + proofEsc(x[2]) + '</div></div>';
  }).join('');

  var h = $('proofHorizon');
  if(h){
    h.innerHTML = (d.by_horizon && d.by_horizon.length) ? d.by_horizon.map(function(s){
      return '<tr><td><b>' + proofEsc(s.key) + '</b>' + (s.key === 'T+' + (d.main_horizon || 1) ? ' <span class="badge b-info">主口径</span>' : '') +
        '</td><td class="num">' + s.samples + '</td><td class="num">' + Number(s.hit_rate || 0).toFixed(1) + '%</td><td class="num">' + proofCI(s) +
        '</td><td>' + proofPct(s.avg_ret) + '</td><td>' + proofPct(s.avg_alpha) + '</td><td>' + proofNum(s.avg_alpha, 2) +
        ' <span class="muted" style="font-size:11px">±' + Number(s.alpha_ci || 0).toFixed(2) + '</span></td><td class="num">' +
        Number(s.t_stat || 0).toFixed(2) + '</td></tr>';
    }).join('') : '<tr><td colspan="8" class="empty">还没有已评估结果：需要至少一个后续交易日收盘价。</td></tr>';
  }

  ['action','regime','gate','source','strategy'].forEach(function(k){
    var btn = document.querySelector('#proofTabs button[data-d="' + k + '"]');
    if(btn) btn.className = (k === PROOF.tab ? 'on' : '');
  });
  renderProofDim();

  var sg = d.signal || {};
  var sbox = $('proofSignal');
  if(sbox){
    var icCls = Math.abs(sg.ic || 0) >= 0.1 ? 'up' : 'muted';
    var spCls = (sg.spread || 0) > 0 ? 'up' : ((sg.spread || 0) < 0 ? 'down' : 'muted');
    sbox.innerHTML = [
      ['候选样本', sg.samples || 0, '有 T+1 结果的候选', 'muted'],
      ['IC（分数 vs 超额）', Number(sg.ic || 0).toFixed(3), Math.abs(sg.ic || 0) >= 0.1 ? '有信息量' : '接近 0 = 无信息量', icCls],
      ['顶/底分组差', (Number(sg.spread || 0) > 0 ? '+' : '') + Number(sg.spread || 0).toFixed(2) + '%', '高分 1/3 − 低分 1/3', spCls],
      ['结论', (sg.samples || 0) < 30 ? '样本不足' : (Math.abs(sg.ic || 0) >= 0.1 ? '有初步预测力' : '未见预测力'), '样本门槛 30', 'muted']
    ].map(function(x){
      return '<div class="ps"><div class="k">' + x[0] + '</div><div class="v ' + x[3] + '">' + proofEsc(x[1]) + '</div><div class="s muted" style="font-size:11px">' + proofEsc(x[2]) + '</div></div>';
    }).join('');
  }
  var sn = $('proofSignalNote');
  if(sn) sn.innerText = sg.note || '暂无候选评分样本。';

  var sh = $('proofShadow');
  if(sh){
    sh.innerHTML = (d.shadow && d.shadow.length) ? d.shadow.map(function(x){
      return '<tr><td>' + proofEsc(x.name) + '</td><td class="muted">' + proofEsc(x.strategy) + '</td><td class="num">' +
        fmtShort(x.total_assets) + '</td><td>' + proofPct(x.return_pct) + '</td><td class="down num">' +
        Number(x.max_drawdown || 0).toFixed(2) + '%</td><td class="num">' + x.trades + '</td><td class="num">' + x.equity_days + '</td></tr>';
    }).join('') : '<tr><td colspan="7" class="empty">尚无影子组合。</td></tr>';
  }

  PROOF.rows = d.rows || [];
  var acts = {}, gates = {};
  PROOF.rows.forEach(function(r){ acts[r.action] = 1; gates[r.gate_status] = 1; });
  var sa = $('proofAction');
  if(sa && sa.options.length <= 1){
    Object.keys(acts).forEach(function(a){ var o = document.createElement('option'); o.value = a; o.text = a; sa.appendChild(o); });
  }
  var sgl = $('proofGate');
  if(sgl && sgl.options.length <= 1){
    Object.keys(gates).forEach(function(g){ var o = document.createElement('option'); o.value = g; o.text = g; sgl.appendChild(o); });
  }
  drawProofChart(d.daily || []);
  renderProofRows();
}
function proofTab(k){
  PROOF.tab = k;
  ['action','regime','gate','source','strategy'].forEach(function(x){
    var btn = document.querySelector('#proofTabs button[data-d="' + x + '"]');
    if(btn) btn.className = (x === k ? 'on' : '');
  });
  renderProofDim();
}
function renderProofDim(){
  var d = PROOF.d; if(!d) return;
  var map = {action:d.by_action, regime:d.by_regime, gate:d.by_gate, source:d.by_source, strategy:d.by_strategy};
  var list = map[PROOF.tab] || [];
  var el = $('proofDim'); if(!el) return;
  el.innerHTML = list.length ? list.map(function(s){
    var grade = s.samples < 30 ? '<span class="badge b-mute">样本不足</span>' :
      (Math.abs(s.t_stat || 0) >= 2 ? '<span class="badge b-ok">显著</span>' : '<span class="badge b-warn">未显著</span>');
    return '<tr><td>' + proofEsc(s.key) + '</td><td class="num">' + s.samples + '</td><td class="num">' +
      Number(s.hit_rate || 0).toFixed(1) + '%</td><td class="num">' + proofCI(s) + '</td><td>' + proofPct(s.avg_ret) +
      '</td><td>' + proofPct(s.avg_alpha) + '</td><td class="num">' + Number(s.t_stat || 0).toFixed(2) + '</td><td class="num">' + grade + '</td></tr>';
  }).join('') : '<tr><td colspan="8" class="empty">该维度暂无样本。</td></tr>';
}
function drawProofChart(list){
  var box = $('proofChart'); if(!box) return;
  if(!list.length){
    box.innerHTML = '<div class="empty">暂无日度数据：至少需要一天的 T+1 结果。</div>';
    return;
  }
  var W = 860, H = 150, pad = 8;
  var bars = list.map(function(x){ return Number(x.avg_alpha || 0); });
  var cums = list.map(function(x){ return Number(x.cum_alpha || 0); });
  var lo = Math.min(0, Math.min.apply(null, bars), Math.min.apply(null, cums));
  var hi = Math.max(0, Math.max.apply(null, bars), Math.max.apply(null, cums));
  if(hi - lo < 0.2){ hi += 0.1; lo -= 0.1; }
  var span = hi - lo;
  function y(v){ return pad + (hi - v) / span * (H - pad * 2); }
  var step = (W - pad * 2) / Math.max(1, list.length);
  var bw = Math.max(3, Math.min(18, step * 0.55));
  var svg = '<svg viewBox="0 0 ' + W + ' ' + H + '" preserveAspectRatio="none">';
  svg += '<line x1="0" y1="' + y(0).toFixed(1) + '" x2="' + W + '" y2="' + y(0).toFixed(1) + '" stroke="#54627c" stroke-width="1" stroke-dasharray="4 4"/>';
  bars.forEach(function(v, i){
    var cx = pad + step * i + step / 2;
    var top = Math.min(y(v), y(0)), hh = Math.max(1, Math.abs(y(v) - y(0)));
    var color = v >= 0 ? 'rgba(255,77,109,.55)' : 'rgba(32,211,164,.55)';
    svg += '<rect x="' + (cx - bw / 2).toFixed(1) + '" y="' + top.toFixed(1) + '" width="' + bw.toFixed(1) + '" height="' + hh.toFixed(1) + '" fill="' + color + '"/>';
  });
  var pts = cums.map(function(v, i){ return (pad + step * i + step / 2).toFixed(1) + ',' + y(v).toFixed(1); }).join(' ');
  svg += '<polyline points="' + pts + '" fill="none" stroke="#37e2ff" stroke-width="2" stroke-linejoin="round"/>';
  list.forEach(function(x, i){
    var dt = String(x.date || x.trade_date || '').slice(0, 10) || ('第 ' + (i + 1) + ' 日');
    var tip = '<b>' + logEsc(dt) + '</b><br>日均超额 ' + proofPct(bars[i]) + '<br>累计超额 ' + proofPct(cums[i]);
    svg += '<rect class="chart-hit" x="' + (pad + step * i).toFixed(1) + '" y="0" width="' + Math.max(1, step).toFixed(1) + '" height="' + H + '" data-chart-tip="' + logEsc(tip) + '"></rect>';
  });
  svg += '</svg>';
  box.innerHTML = svg;
}
function renderProofRows(){
  var el = $('proofRows'); if(!el) return;
  var q = ($('proofSearch') && $('proofSearch').value || '').trim().toLowerCase();
  var act = ($('proofAction') && $('proofAction').value) || '';
  var gate = ($('proofGate') && $('proofGate').value) || '';
  var sort = ($('proofSort') && $('proofSort').value) || 'date';
  var list = (PROOF.rows || []).filter(function(r){
    if(act && r.action !== act) return false;
    if(gate && r.gate_status !== gate) return false;
    if(q){
      var hay = ((r.code || '') + ' ' + (r.name || '') + ' ' + (r.reason || '')).toLowerCase();
      if(hay.indexOf(q) < 0) return false;
    }
    return true;
  });
  list.sort(function(a, b){
    if(sort === 'score') return (b.score || 0) - (a.score || 0);
    if(sort === 'alpha'){
      var ao = (a.outcomes && a.outcomes['1']) ? a.outcomes['1'].alpha_pct : -999;
      var bo = (b.outcomes && b.outcomes['1']) ? b.outcomes['1'].alpha_pct : -999;
      return bo - ao;
    }
    return String(b.trade_date || '').localeCompare(String(a.trade_date || '')) || (b.id || 0) - (a.id || 0);
  });
  var cnt = $('proofCount');
  if(cnt) cnt.innerText = '显示 ' + list.length + ' / ' + (PROOF.rows || []).length + ' 条（最多 200 条）';
  el.innerHTML = list.length ? list.slice(0, 200).map(function(r){
    var o = r.outcomes || {};
    var gcls = r.gate_status === 'rejected' ? 'muted' : (r.gate_status === 'passed' ? 'up' : 'flat');
    return '<tr><td class="num">' + proofEsc(r.trade_date) + '</td><td><b>' + proofEsc(r.name || r.code) +
      '</b><span class="sub">' + proofEsc(r.code) + '</span></td><td>' + proofEsc(r.action) + '</td><td class="muted">' +
      proofEsc(r.source || '--') + '</td><td class="num">' + Number(r.score || 0).toFixed(1) + '</td><td class="' + gcls + '">' +
      proofEsc(r.gate_status || '--') + (r.gate_reason ? '<span class="sub">' + proofEsc(r.gate_reason) + '</span>' : '') +
      '</td><td>' + proofAlpha(o['1']) + '</td><td>' + proofAlpha(o['3']) + '</td><td>' + proofAlpha(o['5']) +
      '</td><td class="txt muted">' + proofEsc((r.reason || '').slice(0, 110)) + '</td></tr>';
  }).join('') : '<tr><td colspan="10" class="empty">没有符合条件的记录。</td></tr>';
}
function proofAlpha(o){
  if(!o) return '<span class="muted">待评估</span>';
  return proofPct(o.alpha_pct) + '<span class="sub">' + (o.hit ? '命中' : '未中') + '</span>';
}
function proofExport(){
  var rows = [['日期','代码','名称','动作','来源','策略','评分','闸门','闸门原因','T+1超额','T+1命中','T+3超额','T+5超额','理由']];
  (PROOF.rows || []).forEach(function(r){
    var o = r.outcomes || {};
    rows.push([r.trade_date, r.code, r.name, r.action, r.source, r.strategy, r.score, r.gate_status, r.gate_reason,
      o['1'] ? o['1'].alpha_pct : '', o['1'] ? o['1'].hit : '', o['3'] ? o['3'].alpha_pct : '', o['5'] ? o['5'].alpha_pct : '', r.reason]);
  });
  var csv = rows.map(function(x){
    return x.map(function(v){ var s = String(v === null || v === undefined ? '' : v); return '"' + s.replace(/"/g, '""') + '"'; }).join(',');
  }).join('\r\n');
  var blob = new Blob(['\ufeff' + csv], {type: 'text/csv;charset=utf-8'});
  var a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = '决策证据_' + new Date().toISOString().slice(0, 10) + '.csv';
  document.body.appendChild(a); a.click(); document.body.removeChild(a);
  setTimeout(function(){ URL.revokeObjectURL(a.href); }, 1000);
}

/* ==================== 交互页 ==================== */
var IX = {data:null, busy:false, thread:[], code:'', forecastSeq:0};
var IX_TOOL_NAMES = {get_quote:'行情',get_indicators:'指标',get_flow:'资金',get_portfolio:'持仓',get_decisions:'决策',get_forecast:'预测',get_news:'资讯',get_sector:'板块'};
function ixEsc(s){
  return String(s === null || s === undefined ? '' : s).replace(/[&<>"']/g, function(c){
    return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];
  });
}
function ixMoney(v){
  if(v === null || v === undefined || isNaN(v)) return '--';
  var n = Math.abs(Number(v));
  if(n >= 1e8) return (Number(v)/1e8).toFixed(2) + ' 亿';
  if(n >= 1e4) return (Number(v)/1e4).toFixed(0) + ' 万';
  return Number(v).toFixed(0);
}
function ixPct(v, d){
  if(v === null || v === undefined || isNaN(v)) return '<span class="muted">--</span>';
  var n = Number(v), cls = n > 0 ? 'up' : (n < 0 ? 'down' : 'flat');
  return '<span class="' + cls + ' num">' + (n > 0 ? '+' : '') + n.toFixed(d === undefined ? 2 : d) + '%</span>';
}
function ixRegimeCN(r){
  var s = String(r || '').trim().toLowerCase();
  if(s === 'bull') return '多头（bull）';
  if(s === 'bear') return '空头（bear）';
  if(s === 'sideways') return '震荡（sideways）';
  return s || '';
}
function loadInteract(){
  return api('/api/interact').then(renderInteract).catch(function(e){ toast(e.message, true); });
}
function renderInteract(d){
  if(!d || !d.pulse) return;
  IX.data = d;
  var p = d.pulse;
  var tag = $('ixModeTag');
  if(tag){
    tag.className = 'badge ' + (d.autopilot && (d.autopilot.indexOf('已启用') >= 0 || d.autopilot.indexOf('运行中') >= 0) ? 'b-ok' : 'b-warn');
    tag.innerText = d.autopilot || '授权未知';
  }
  var st = $('ixStatus');
  if(st){
    st.innerHTML = [
      '<span class="badge b-info">' + ixEsc(d.regime || '--') + '</span>',
      '<span class="sp">·</span><span>' + (d.trading ? '交易时段' : '非交易时段') + '</span>',
      '<span class="sp">·</span><span>数据 ' + ixEsc(d.generated_at || '--') + '</span>',
      '<span class="sp">·</span><span>' + ixEsc(d.freshness || '') + '</span>',
      '<span class="sp">·</span><span>策略 ' + ixEsc(d.strategy || '--') + '</span>',
      '<span class="sp">·</span><span>模式 ' + ixEsc(d.mode || '--') + '</span>'
    ].join('');
  }
  var stale = $('ixStale');
  if(stale) stale.innerHTML = d.stale ? '<div class="ix-stale">行情快照被标记为过期：下面的价格、涨跌家数与资金流可能不是最新，请以券商行情为准。</div>' : '';

  var noFlow = (p.main_net === 0 && p.main_ratio === 0 && p.retail_net === 0);
  var lead = [
    ['总资产', fmtShort(d.equity), '现金 ' + fmtShort(d.cash), 'cyan'],
    ['仓位', Number(d.position_pct || 0).toFixed(1) + '%', '现金 ' + (100 - Number(d.position_pct || 0)).toFixed(1) + '%', 'purple'],
    ['本轮决策', (d.ops || []).length + ' 条', (d.watch || []).length + ' 个候选观察', 'gold'],
    ['主力净额', noFlow ? '--' : ixMoney(p.main_net),
      noFlow ? '分档资金暂未返回' : '占成交额 ' + Number(p.main_ratio || 0).toFixed(2) + '%',
      noFlow ? 'muted' : (p.main_net > 0 ? 'up' : (p.main_net < 0 ? 'down' : 'flat'))]
  ];
  var lb = $('ixLead');
  if(lb) lb.innerHTML = lead.map(function(x){
    return '<div class="cell"><div class="k">' + x[0] + '</div><div class="v ' + x[3] + '">' + x[1] + '</div><div class="s">' + ixEsc(x[2]) + '</div></div>';
  }).join('');

  var pm = $('ixPulseMeta');
  if(pm){
    var rg = ixRegimeCN(d.regime || p.regime || '');
    pm.innerHTML = (rg ? '<span class="badge b-info">' + ixEsc(rg) + '</span>' : '') +
      (d.strategy ? '<span class="badge b-mute">策略 ' + ixEsc(d.strategy) + '</span>' : '');
  }

  var mv = $('ixMoodVal'), mb = $('ixMoodBar'), ml = $('ixMoodLabel');
  if(mv) mv.innerText = (p.mood === null || p.mood === undefined) ? '--' : p.mood;
  if(ml) ml.innerHTML = p.mood_label ? '<span class="badge ' + (p.mood >= 65 ? 'b-ok' : (p.mood >= 35 ? 'b-warn' : 'b-bad')) + '">' + ixEsc(p.mood_label) + '</span>' : '';
  if(mb) mb.style.width = Math.max(2, Math.min(100, Number(p.mood) || 0)) + '%';

  var total = (p.up || 0) + (p.down || 0) + (p.flat || 0);
  var breadthPct = function(n){ return total ? (Number(n || 0) / total * 100).toFixed(1) + '%' : '--'; };
  var bn = $('ixBreadthNums');
  if(bn){
    if(!total){
      bn.innerHTML = '<div class="ix-bnum flat" style="grid-column:1/-1"><div class="k"><i></i>暂无全市场涨跌家数</div><b>--</b></div>';
    } else {
      bn.innerHTML =
        '<div class="ix-bnum up"><div class="k"><i></i>上涨</div><b>' + p.up + '</b><small>占比 ' + breadthPct(p.up) + '</small></div>' +
        '<div class="ix-bnum flat"><div class="k"><i></i>平盘</div><b>' + p.flat + '</b><small>占比 ' + breadthPct(p.flat) + '</small></div>' +
        '<div class="ix-bnum down"><div class="k"><i></i>下跌</div><b>' + p.down + '</b><small>占比 ' + breadthPct(p.down) + '</small></div>';
    }
  }
  if($('ixBreadthRatio')) $('ixBreadthRatio').innerText = total ? '上涨占比 ' + breadthPct(p.up) : '暂无数据';
  var bb = $('ixBreadthBar');
  if(bb){
    if(!total){ bb.innerHTML = '<i style="width:100%;background:rgba(120,160,210,.16)"></i>'; }
    else{
      bb.innerHTML = '<i style="width:' + (p.up / total * 100).toFixed(2) + '%;background:var(--up)"></i>' +
        '<i style="width:' + (p.flat / total * 100).toFixed(2) + '%;background:#6f7f99"></i>' +
        '<i style="width:' + (p.down / total * 100).toFixed(2) + '%;background:var(--down)"></i>';
    }
  }
  var ls = $('ixLimitStats');
  if(ls){
    if(total || p.limit_up || p.limit_down){
      ls.innerHTML = '<span class="ix-limit-chip up">涨停 <b>' + Number(p.limit_up || 0) + '</b> 家</span>' +
        '<span class="ix-limit-chip down">跌停 <b>' + Number(p.limit_down || 0) + '</b> 家</span>' +
        (p.down ? '<span style="margin-left:auto">涨跌比 ' + (p.up / p.down).toFixed(2) + '</span>' : '');
    } else {
      ls.innerHTML = '<span>暂无涨跌停统计</span>';
    }
  }
  var ff = $('ixFlowFacts');
  if(ff){
    var amtVal = p.amount ? (p.amount / 1e8).toFixed(0) + ' 亿' : '--';
    var amtRateCls = p.amount_rate > 0 ? 'up' : (p.amount_rate < 0 ? 'down' : 'flat');
    var amtSub = p.amount
      ? (p.amount_rate ? '较上日 <b class="' + amtRateCls + '">' + (p.amount_rate > 0 ? '+' : '') + Number(p.amount_rate).toFixed(1) + '%</b>' : '较上日 --')
      : '暂无成交额';
    var mainVal = noFlow ? '--' : ixMoney(p.main_net);
    var mainCls = noFlow ? 'muted' : (p.main_net > 0 ? 'up' : (p.main_net < 0 ? 'down' : 'flat'));
    var mainSub = noFlow ? '暂不可用' : '占成交额 ' + Number(p.main_ratio || 0).toFixed(2) + '%';
    var retailVal = noFlow ? '--' : ixMoney(p.retail_net);
    var retailCls = noFlow ? 'muted' : (p.retail_net > 0 ? 'up' : (p.retail_net < 0 ? 'down' : 'flat'));
    var retailSub = noFlow ? '暂不可用' : (p.retail_net > 0 ? '散户净流入' : (p.retail_net < 0 ? '散户净流出' : '散户持平'));
    ff.innerHTML =
      '<div class="ix-met"><span class="k">两市成交额</span><b class="v">' + amtVal + '</b><span class="s">' + amtSub + '</span></div>' +
      '<div class="ix-met"><span class="k">主力净额</span><b class="v ' + mainCls + '">' + mainVal + '</b><span class="s">' + mainSub + '</span></div>' +
      '<div class="ix-met"><span class="k">小单净额</span><b class="v ' + retailCls + '">' + retailVal + '</b><span class="s">' + retailSub + '</span></div>';
  }
  var fn = $('ixFlowNote');
  if(fn){ fn.innerText = noFlow ? '分档资金缺失' : '全市场 · 主力 / 小单'; fn.className = 'ix-panel-note' + (noFlow ? ' ix-warn-text' : ''); }
  var ft = $('ixFlowTip');
  if(ft) ft.innerHTML = noFlow ? '数据源未返回分档资金，主力 / 散户方向暂不可判断。' : '';
  var vd = $('ixVerdict');
  if(vd) vd.innerText = p.verdict || '--';

  var ops = $('ixOps');
  if(ops){
    ops.innerHTML = (d.ops && d.ops.length) ? d.ops.map(renderOpCard).join('') :
      '<div class="empty">当前没有持仓或待执行指令。' + (d.idle ? '<br>' + ixEsc(d.idle) : '') + '</div>';
  }
  var rj = $('ixRejects');
  if(rj) rj.innerHTML = (d.rejects && d.rejects.length) ? '本轮被风控/授权拦下：<br>' + d.rejects.map(function(x){ return '· ' + ixEsc(x); }).join('<br>') : '';

  var w = $('ixWatch');
  if(w){
    w.innerHTML = (d.watch && d.watch.length) ? d.watch.map(function(o){
      return '<div class="w"><div class="hd"><b>' + ixEsc(o.name || o.code) + '</b><span class="badge b-warn">观察</span></div>' +
        '<div class="rs">' + ixEsc(o.reason) + '</div>' +
        ((o.evidence && o.evidence.length) ? '<div class="rs">' + o.evidence.map(ixEsc).join(' · ') + '</div>' : '') +
        '<div class="nx">' + ixEsc(o.next_condition) + '</div></div>';
    }).join('') : '<div class="empty">候选池为空：本轮没有标的通过硬性资格与流动性筛选。</div>';
  }
  if(d.forecast) renderForecast(d.forecast);
}
function renderOpCard(o){
  var cls = o.priority === 1 ? 'p1' : (o.priority === 2 ? 'p2' : 'p3');
  var badge = o.action === '卖出' ? 'b-bad' : (o.action === '买入' ? 'b-info' : 'b-mute');
  var chips = [];
  if(o.weight) chips.push('仓位 ' + Number(o.weight).toFixed(1) + '%');
  if(o.profit) chips.push((o.profit > 0 ? '浮盈 ' : '浮亏 ') + ixMoney(Math.abs(o.profit)));
  if(o.stop_dist_pct) chips.push('距止损 ' + Number(o.stop_dist_pct).toFixed(1) + '%');
  if(o.rr) chips.push('盈亏比 ' + Number(o.rr).toFixed(2));
  var range = '';
  if(o.stop > 0 && o.target > o.stop && o.price > 0){
    var pos = (o.price - o.stop) / (o.target - o.stop) * 100;
    pos = Math.max(2, Math.min(98, pos));
    range = '<div class="ix-range">' +
      '<div class="rx-top"><span class="lo">止损<b>' + Number(o.stop).toFixed(2) + '</b></span>' +
      '<span class="hi">目标<b>' + Number(o.target).toFixed(2) + '</b></span></div>' +
      '<div class="rx-track"><div class="rail"></div>' +
      '<div class="zone" style="left:' + pos.toFixed(1) + '%;right:0"></div>' +
      '<div class="mk" style="left:' + pos.toFixed(1) + '%"></div></div></div>';
  }
  return '<div class="ix-op ' + cls + '"><div class="hd"><div class="nm">' + ixEsc(o.name || o.code) +
    '<small>' + ixEsc(o.code) + '</small></div><span class="badge ' + badge + '">' + ixEsc(o.action) + '</span></div>' +
    '<div class="rs">' + ixEsc(o.reason) + '</div>' +
    (chips.length ? '<div class="chips">' + chips.map(function(c){ return '<span>' + ixEsc(c) + '</span>'; }).join('') + '</div>' : '') +
    range +
    ((o.evidence && o.evidence.length) ? '<div class="ev">' + o.evidence.map(ixEsc).join(' · ') + '</div>' : '') +
    '<div class="nx">下一步：' + ixEsc(o.next_condition) + '</div></div>';
}
function renderForecast(f){
  var box = $('ixForecast'); if(!box || !f) return;
  if(!f.up && !f.down && f.note){
    box.innerHTML = '<div class="empty">' + ixEsc(f.note) + '</div>';
    return;
  }
  var conf = f.confidence || '';
  var confCls = conf.indexOf('较高') === 0 ? 'b-ok' : (conf.indexOf('中等') === 0 ? 'b-warn' : 'b-mute');
  var dq = f.data_quality || {};
  var dqCls = dq.level === '高' ? 'b-ok' : (dq.level === '中' ? 'b-warn' : 'b-mute');
  var dqBadge = dq.level ? '<span class="badge ' + dqCls + '">数据质量 ' + ixEsc(dq.level) + (dq.bars ? ' · ' + dq.bars + '根' : '') + '</span>' : '';
  var dqNotes = (dq.notes && dq.notes.length) ? '<div class="ix-note">数据说明：' + dq.notes.map(ixEsc).join('；') + '</div>' : '';
  var factors = (f.factors || []).map(function(x){
    var w = Math.min(100, Math.abs(x.score) / 2 * 100);
    var color = x.score > 0 ? 'var(--up)' : (x.score < 0 ? 'var(--down)' : '#54627c');
    return '<div class="fb"><span style="width:64px">' + ixEsc(x.name) + '</span><i><b style="width:' + w.toFixed(0) + '%;background:' + color + '"></b></i>' +
      '<span class="' + (x.score > 0 ? 'up' : (x.score < 0 ? 'down' : 'muted')) + ' num" style="width:44px">' + (x.score > 0 ? '+' : '') + Number(x.score).toFixed(1) +
      '</span><span class="muted" style="font-size:11px">' + ixEsc(x.detail) + '</span></div>';
  }).join('');
  box.innerHTML = '<div class="ix-fc-head"><div class="nm">' + ixEsc(f.name || '') + '<small>' + ixEsc(f.code) + '</small></div>' +
    '<div>' + ixPct(f.change_pct) + ' <span class="muted" style="font-size:11px">现价 ' + Number(f.price || 0).toFixed(2) + '</span> ' +
    '<span class="badge ' + confCls + '">可信度 ' + ixEsc(conf.replace(/（.*/, '')) + '</span> ' + dqBadge + '</div></div>' +
    '<div class="ix-pbar"><i style="width:' + f.up + '%;background:var(--up)"></i><i style="width:' + f.flat + '%;background:#54627c"></i><i style="width:' + f.down + '%;background:var(--down)"></i></div>' +
    '<div class="ix-prob"><div><div class="k">上涨</div><b class="up">' + f.up + '%</b></div><div><div class="k">震荡</div><b class="flat">' + f.flat + '%</b></div><div><div class="k">下跌</div><b class="down">' + f.down + '%</b></div></div>' +
    '<div class="ix-price"><div><div class="k">支撑（MA20）</div><b>' + Number(f.support || 0).toFixed(2) + '</b></div><div><div class="k">压力（+2ATR）</div><b>' + Number(f.resistance || 0).toFixed(2) +
    '</b></div><div><div class="k">参考止损</div><b class="down">' + Number(f.stop || 0).toFixed(2) + '</b></div><div><div class="k">盈亏比</div><b>' + Number(f.rr || 0).toFixed(2) + '</b></div></div>' +
    '<div class="ix-basis">' + factors + '</div>' +
    ((f.invalidate && f.invalidate.length) ? '<div class="ix-inv"><b>失效条件</b><br>' + f.invalidate.map(ixEsc).join('<br>') + '</div>' : '') +
    dqNotes +
    '<div class="ix-note">' + ixEsc(f.note || '') + (f.version ? ' <span class="muted">· ' + ixEsc(f.version) + (f.as_of ? ' · 数据截至 ' + ixEsc(f.as_of) : '') + '</span>' : '') + '</div>';
}
function renderForecastAI(ai, cached){
  var box = $('ixForecastAI'); if(!box) return;
  if(!ai || !ai.available){
    var why = (ai && ai.reason) ? ai.reason : 'AI 情景解读暂不可用';
    box.innerHTML = '<div class="ix-ai-off">AI 情景解读不可用：' + ixEsc(why) + '。上方量化概率与关键价位不受影响。</div>';
    return;
  }
  var agreeCls = ai.agreement === 'agree' ? 'b-ok' : 'b-warn';
  var agreeTxt = ai.agreement === 'agree' ? '与量化结论一致' : '与量化结论分歧';
  var scDefs = [['up','上涨情景','上涨'],['flat','震荡情景','震荡'],['down','下跌情景','下跌']];
  var scHtml = scDefs.map(function(x){
    var s = (ai.scenarios && ai.scenarios[x[0]]) || {};
    return '<div class="sc ' + x[0] + '"><h4>' + x[1] + '</h4>' +
      '<p><em>触发</em>' + ixEsc(s.trigger || '--') + '</p>' +
      '<p><em>观察</em>' + ixEsc(s.watch || '--') + '</p>' +
      '<p><em>目标</em>' + ixEsc(s.target || '--') + '</p>' +
      '<p><em>失效</em>' + ixEsc(s.invalidation || '--') + '</p></div>';
  }).join('');
  var risks = (ai.risks || []).filter(function(x){ return String(x || '').trim(); });
  var gaps = (ai.data_gaps || []).filter(function(x){ return String(x || '').trim(); });
  var lists = '';
  if(risks.length || gaps.length){
    lists = '<div class="ix-ai-lists">' +
      (risks.length ? '<div class="ix-ai-list"><b>关键风险</b>' + risks.map(function(x){ return '· ' + ixEsc(x); }).join('<br>') + '</div>' : '') +
      (gaps.length ? '<div class="ix-ai-list"><b>数据缺口</b>' + gaps.map(function(x){ return '· ' + ixEsc(x); }).join('<br>') + '</div>' : '') +
      '</div>';
  }
  box.innerHTML = '<div class="ix-ai-head"><b>AI 情景解读</b>' +
    '<span class="badge ' + agreeCls + '">' + agreeTxt + '</span>' +
    (ai.model_name ? '<span>模型 ' + ixEsc(ai.model_name) + '</span>' : '') +
    (ai.generated_at ? '<span>' + ixEsc(ai.generated_at) + '</span>' : '') +
    (cached ? '<span class="badge b-mute">缓存</span>' : '') + '</div>' +
    (ai.summary ? '<div class="ix-ai-sum">' + ixEsc(ai.summary) + '</div>' : '') +
    '<div class="ix-ai-sc">' + scHtml + '</div>' + lists +
    (ai.confidence_note ? '<div class="ix-ai-note">' + ixEsc(ai.confidence_note) + '</div>' : '') +
    '<div class="ix-ai-note">概率与关键价位由量化引擎计算，AI 仅补充情景、触发条件与风险，不改写基础数值。</div>';
}
function ixLoadForecastAI(code, seq){
  var box = $('ixForecastAI'); if(!box) return;
  box.innerHTML = '<div class="ix-ai-off">AI 情景解读生成中…（量化结果已先行展示）</div>';
  api('/api/interact/forecast', {method:'POST', body:{code:code}, timeoutMs:120000}).then(function(d){
    if(seq !== IX.forecastSeq) return;
    renderForecastAI(d && d.ai, d && d.cached);
  }).catch(function(e){
    if(seq !== IX.forecastSeq) return;
    box.innerHTML = '<div class="ix-ai-off">AI 情景解读暂不可用：' + ixEsc(e.message || '请求失败') + '。上方量化概率与关键价位不受影响。</div>';
  });
}
function ixCodePicked(item){
  if(!item){ return; }
  var code = tradeFullCode(item.code || item.code6);
  if(!code){ toast('无法识别该股票代码', true); return; }
  var input = $('ixCode');
  if(input) input.value = code;
  if(typeof window.uiStockSuggestClose === 'function') window.uiStockSuggestClose();
  ixForecast();
}
function ixCodeKeydown(e){
  if(!e || e.key !== 'Enter' || e.defaultPrevented) return;
  e.preventDefault();
  ixForecast();
}
function ixForecast(){
  var raw = ($('ixCode') && $('ixCode').value || '').trim();
  if(!raw){ toast('请输入股票代码、名称或拼音', true); return; }
  var code = tradeFullCode(raw);
  if(!code){
    toast('请从下拉提示中选择股票，或输入 6 位股票代码', true);
    if(typeof window.uiStockSuggestClose === 'function') window.uiStockSuggestClose();
    return;
  }
  if($('ixCode') && $('ixCode').value !== code) $('ixCode').value = code;
  if(typeof window.uiStockSuggestClose === 'function') window.uiStockSuggestClose();
  IX.code = code;
  var seq = ++IX.forecastSeq;
  var aiBox = $('ixForecastAI');
  if(aiBox) aiBox.innerHTML = '';
  api('/api/interact?code=' + encodeURIComponent(code)).then(function(d){
    if(seq !== IX.forecastSeq) return;
    renderInteract(d);
    if(!d.forecast){
      toast('该代码暂无行情数据', true);
      return;
    }
    ixLoadForecastAI(code, seq);
  }).catch(function(e){ toast(e.message, true); });
}
function ixQuick(q){
  if($('ixQ')) $('ixQ').value = q;
  askInteract();
}
function ixPush(q, a, source, at, meta){
  meta = meta || {};
  IX.thread.push({q:q, a:a, source:source, at:at, model:meta.model || '', refs:meta.refs || [], fallback:meta.fallback || ''});
  if(IX.thread.length > 12) IX.thread.shift();
  renderThread();
}
function ixInline(s){
  return ixEsc(s).replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>');
}
function ixNormLine(s){
  return s.replace(/^\*\*([^*\n]{1,14}?)\s*[：:]\*\*\s*(.*)$/, '$1：$2')
    .replace(/^\*\*([^*\n]{1,14}?)\*\*\s*[：:]\s*(.*)$/, '$1：$2');
}
function ixFormatAnswer(raw){
  var text = String(raw === null || raw === undefined ? '' : raw).replace(/\r\n?/g, '\n').replace(/\u00a0/g, ' ');
  if(!text.trim()) return '';
  var lines = text.split('\n');
  var blocks = [], para = [], list = null, listType = '';
  function flushPara(){
    if(!para.length) return;
    var joined = para.join('<br>');
    var disc = /不构成(?:任何)?(?:投资建议|收益承诺|买卖建议)/.test(joined) && joined.length < 120 && joined.indexOf('：') < 0 && joined.indexOf(':') < 0;
    blocks.push({t: disc ? 'disc' : 'p', html: ixInline(joined)});
    para = [];
  }
  function flushList(){
    if(list && list.items.length) blocks.push(list);
    list = null; listType = '';
  }
  function ensureList(kind){
    if(list && listType === kind) return list;
    flushList();
    listType = kind;
    list = {t:'list', kind:kind, items:[]};
    return list;
  }
  function noteInfo(label){
    if(/风险|注意|免责/.test(label)) return {tag:'风险提示', cls:' risk'};
    if(label === '另提示' || label === '提示') return {tag:'提示', cls:''};
    return {tag:'说明', cls:''};
  }
  for(var i=0;i<lines.length;i++){
    var rawLine = lines[i], line = rawLine.trim();
    if(!line){ flushPara(); flushList(); continue; }
    if(list && /^\s+\S/.test(rawLine)){
      list.items[list.items.length-1] += '<div class="ix-ans-sub">' + ixInline(line) + '</div>';
      continue;
    }
    line = ixNormLine(line);
    var nm = line.match(/^(\d{1,2})[.．]\s+(.+)$/) || line.match(/^(\d{1,2})[、)）]\s*(.+)$/);
    if(nm){
      flushPara();
      var nl = ensureList('ol');
      nl.items.push(ixInline(nm[2]));
      continue;
    }
    var bm = line.match(/^[·•]\s*(.+)$/) || line.match(/^[-*]\s+(.+)$/);
    if(bm){
      flushPara();
      var bl = ensureList('ul');
      bl.items.push(ixInline(bm[1]));
      continue;
    }
    var cm = line.match(/^(结论|核心结论|一句话结论)\s*[：:]\s*(.*)$/);
    if(cm){
      flushPara(); flushList();
      var ct = cm[2].trim();
      if(!ct){
        var cj = i + 1;
        while(cj < lines.length && !lines[cj].trim()) cj++;
        if(cj < lines.length){ ct = lines[cj].trim(); i = cj; }
      }
      if(ct) blocks.push({t:'concl', label: cm[1] === '核心结论' ? '核心结论' : '结论', html: ixInline(ct)});
      continue;
    }
    var tm = line.match(/^(需要说明的是|补充说明|说明|另提示|风险提示|风险|提示|注意事项|注意|免责声明)\s*[：:]\s*(.*)$/);
    if(tm){
      flushPara(); flushList();
      var ni = noteInfo(tm[1]), body = tm[2].trim();
      if(!body){
        var parts = [], tj = i + 1;
        while(tj < lines.length){
          var ts = lines[tj].trim();
          if(!ts) break;
          if(/^(?:结论|核心结论|依据|分析依据|判断依据|数据依据|原因|理由|要点|关键点|操作建议|后续观察|下一步)\s*[：:]/.test(ts)) break;
          if(/^\d{1,2}[.．]\s+/.test(ts) || /^\d{1,2}[、)）]/.test(ts) || /^[·•]\s*/.test(ts) || /^[-*]\s+/.test(ts)) break;
          parts.push(ts); tj++;
        }
        body = parts.join('<br>');
        i = tj - 1;
      }
      if(body) blocks.push({t:'note', cls:ni.cls, tag:ni.tag, html: ixInline(body)});
      continue;
    }
    var hm = line.match(/^(依据|分析依据|判断依据|数据依据|原因|理由|要点|关键点|操作建议|后续观察|下一步)\s*[：:]\s*(.*)$/);
    if(hm){
      flushPara(); flushList();
      blocks.push({t:'sec', html: ixEsc(hm[1])});
      if(hm[2].trim()) blocks.push({t:'p', html: ixInline(hm[2].trim())});
      continue;
    }
    var mh = line.match(/^#{1,4}\s+(.+)$/);
    if(mh){
      flushPara(); flushList();
      blocks.push({t:'sec', html: ixInline(mh[1])});
      continue;
    }
    flushList();
    para.push(line);
  }
  flushPara(); flushList();
  if(!blocks.length) return '';
  var hasConcl = blocks.some(function(b){ return b.t === 'concl'; });
  var firstIsP = blocks[0].t === 'p';
  return blocks.map(function(b){
    if(b.t === 'concl') return '<div class="ix-ans-concl"><span class="ix-ans-tag">' + ixEsc(b.label) + '</span><span>' + b.html + '</span></div>';
    if(b.t === 'sec') return '<div class="ix-ans-sec">' + b.html + '</div>';
    if(b.t === 'note') return '<div class="ix-ans-note' + b.cls + '"><span class="ix-ans-tag">' + ixEsc(b.tag) + '</span><div class="ix-ans-body">' + b.html + '</div></div>';
    if(b.t === 'list'){
      var cls = b.kind === 'ol' ? 'ix-ans-steps' : 'ix-ans-bullets';
      var tag = b.kind === 'ol' ? 'ol' : 'ul';
      return '<' + tag + ' class="' + cls + '">' + b.items.map(function(it){ return '<li><div class="ix-ans-body">' + it + '</div></li>'; }).join('') + '</' + tag + '>';
    }
    if(b.t === 'disc') return '<p class="ix-ans-p ix-ans-disclaimer">' + b.html + '</p>';
    var lead = (!hasConcl && firstIsP && b === blocks[0]) ? ' ix-ans-lead' : '';
    return '<p class="ix-ans-p' + lead + '">' + b.html + '</p>';
  }).join('');
}
function renderThread(){
  var box = $('ixThread'); if(!box) return;
  if(!IX.thread.length){
    box.innerHTML = '<div class="empty">还没有提问。点上面的快捷问题，或直接输入你想知道的。</div>';
    return;
  }
  box.innerHTML = IX.thread.map(function(m){
    var tag = !m.source ? '<span class="badge b-mute">查询中</span>' :
      (m.source === 'llm' ? '<span class="badge b-info">大模型</span>' :
      (m.source === 'error' ? '<span class="badge b-bad">失败</span>' : '<span class="badge b-mute">本地规则</span>'));
    var model = (m.source === 'llm' && m.model) ? '<span>' + ixEsc(m.model) + '</span>' : '';
    var fb = m.fallback ? '<span class="ix-fb">降级：' + ixEsc(m.fallback) + '</span>' : '';
    var toolNames = (m.refs || []).map(function(x){ return IX_TOOL_NAMES[x] || x; });
    var refs = (m.source === 'llm' && toolNames.length) ? '<div class="refs">已查：' + ixEsc(toolNames.join('、')) + '</div>' : '';
    var body = !m.source ? '<div class="ix-ans-wait">' + ixEsc(m.a) + '</div>' :
      (m.source === 'error' ? '<div class="ix-ans-wait ix-ans-err">' + ixEsc(m.a) + '</div>' :
      '<div class="ix-ans">' + (ixFormatAnswer(m.a) || ixEsc(m.a)) + '</div>');
    return '<div class="ix-msg q">' + ixEsc(m.q) + '</div>' +
      '<div class="ix-msg a"><div class="meta">' + tag + model + '<span>' + ixEsc(m.at || '') + '</span>' + fb + '</div>' + body + refs + '</div>';
  }).join('');
  box.scrollTop = box.scrollHeight;
}
function askInteract(){
  if(IX.busy) return;
  var q = ($('ixQ') && $('ixQ').value || '').trim();
  if(!q){ toast('请输入问题', true); return; }
  var btn = $('ixAskBtn'), rawCode = ($('ixCode') && $('ixCode').value || '').trim(), code = tradeFullCode(rawCode) || rawCode;
  var history = [];
  IX.thread.forEach(function(m){
    if(!m.q || !m.a || !m.source || m.source === 'error' || m.source === '') return;
    history.push({role:'user', content:String(m.q).slice(0, 950)});
    history.push({role:'assistant', content:String(m.a).slice(0, 950)});
  });
  history = history.slice(-12);
  if($('ixQ')) $('ixQ').value = '';
  IX.busy = true;
  if(btn){ btn.disabled = true; btn.innerText = '思考中'; }
  IX.thread.push({q:q, a:'正在读取持仓、决策与资金流事实，必要时调用只读工具…', source:'', at:''});
  renderThread();
  api('/api/interact/ask', {method:'POST', body:{question:q, code:code, history:history}, timeoutMs:120000}).then(function(d){
    IX.thread.pop();
    ixPush(q, d.answer || '', d.source, d.generated_at, {model:d.model_name, refs:d.refs, fallback:d.fallback_reason});
    if(d.forecast) renderForecast(d.forecast);
  }).catch(function(e){
    IX.thread.pop();
    ixPush(q, '回答失败：' + e.message, 'error', '');
  }).then(function(){
    IX.busy = false;
    if(btn){ btn.disabled = false; btn.innerText = '提问'; }
    if($('ixQ')) $('ixQ').focus();
  });
}

var THEMES = [
  {n:1, name:'科幻战术指挥舱', desc:'战术 HUD · 荧光绿'},
  {n:3, name:'国风武侠镖局', desc:'宣纸 · 朱砂'},
  {n:6, name:'卡牌桌游大厅', desc:'绿呢 · 牌桌'},
  {n:9, name:'深色 + Dark', desc:'曜石 · 冷蓝'}
];
var THEME_ALLOWED = [1, 3, 6, 9];
function themeInfo(n){
  for(var i=0;i<THEMES.length;i++){ if(THEMES[i].n === n) return THEMES[i]; }
  return THEMES[THEMES.length-1];
}
function applyTheme(n, persist){
  n = parseInt(n, 10);
  if(THEME_ALLOWED.indexOf(n) < 0) n = 9;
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
  try{ if(typeof repRedrawCharts === 'function') repRedrawCharts(); }catch(e){}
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
    ev.innerHTML = rows || uiEmptyRow(5, '暂无资格记录', '申请、授予、撤销与风险确认都会留痕。');
  }
}
async function loadEligibility(){
  try{
    S.elig = await api('/api/me/eligibility');
    renderEligibility();
    applyEligibilityToUI();
  }catch(e){
    var box = $('eligCards');
    if(box) box.innerHTML = '<div class="card">' + uiError('交易资格', e.message) + '</div>';
  }
}
async function applyEligibility(key){
  var ok = await uiConfirm({
    kicker:'交易资格',
    title:'申请开通该板块交易资格？',
    body:'确认已完成风险揭示后，系统将按当前交易经验与 20 日日均资产校验资格。',
    detail:'<span><b>能力</b>' + logEsc(key) + '</span>',
    confirmText:'确认申请',
    icon:'✓'
  });
  if(!ok) return;
  try{
    var r = await api('/api/me/eligibility/apply', {method:'POST', body:{capability:key, confirm_risk:true, reason:'用户主动申请'}});
    S.elig = {capabilities:r.capabilities, current:r.current, scope:r.scope, boards:(r.scope||{}).boards};
    var ev = await api('/api/me/eligibility').catch(function(){ return null; });
    if(ev){ S.elig = ev; }
    renderEligibility(); applyEligibilityToUI();
    toast('资格已更新：' + key);
  }catch(e){ toast(e.message, true); }
}
async function loadPortfolioRisk(){
  try{
    var d = await api('/api/risk/portfolio');
    var lim = d.limits || {};
    var heat = Number(d.heat_r || 0), maxR = Number(d.max_risk_r || 6);
    var dd = Number(d.drawdown_pct || 0);
    var warnLine = Number(lim.drawdown_warn_pct || 0), scaleStart = Number(lim.drawdown_scale_start_pct || 0);
    var warn = Number(d.warn_effective_pct || 0) || warnLine || scaleStart || 15;
    var stop = Number(lim.drawdown_stop_pct || 20);
    if($('prHeat')){ $('prHeat').innerText = heat.toFixed(2) + 'R / ' + maxR.toFixed(0) + 'R';
      $('prHeat').style.color = heat > maxR ? '#ff9ba5' : ''; }
    if($('prDD')){ $('prDD').innerText = dd.toFixed(2) + '%';
      $('prDD').style.color = dd >= stop ? '#ff9ba5' : (dd >= warn ? '#ffd28a' : ''); }
    if($('prPeak')) $('prPeak').innerText = '¥' + fmt(Number(d.peak_equity || 0), 0);
    var w = d.sector_weights || {}, topK = '', topV = 0;
    for(var k in w){ if(Number(w[k]) > topV){ topK = k; topV = Number(w[k]); } }
    if($('prSector')) $('prSector').innerText = topK ? (topK + ' ' + (topV*100).toFixed(1) + '%') : '--';
    var ddRule = warnLine > 0 ? ('回撤 ' + warnLine.toFixed(0) + '% 减半 / ' + stop.toFixed(0) + '% 熔断')
      : (scaleStart > 0 ? ('回撤 ' + scaleStart.toFixed(0) + '% 起逐步缩量 / ' + stop.toFixed(0) + '% 熔断') : ('回撤 ' + stop.toFixed(0) + '% 熔断'));
    if($('prNote')) $('prNote').innerText = ddRule;
    if($('prHint')) $('prHint').innerText = dd >= stop ? '当前已触发回撤熔断：仅允许减仓，禁止新开仓。'
      : (dd >= warn ? (warnLine > 0 ? '当前处于回撤预警：新开仓规模自动减半。' : '当前处于回撤缩量区间：新开仓规模自动缩小。')
      : '组合风控对所有下单入口生效；6R 在险按标的 ATR 止损距离计量（缺失时回落到 8%）。');
  }catch(e){ if($('prHint')) $('prHint').innerText = '组合风控加载失败：' + e.message + ' · 可点刷新重试'; }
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
  if(S.code){
    var q = S.quotes[S.code] || {};
    S.tradeViewOnly = !tradeStockCanTrade(S.code, q);
    renderTradingGate();
    renderTradeStockCard();
  }
}

/* ==================== 大厅 ==================== */
function homeSessionInfo(){
  var meta=(S.homeMarket&&S.homeMarket.meta)||{};
  var s=meta.session||'';
  if(s==='open') return {cls:'',text:'交易中'};
  if(s==='preopen') return {cls:'preopen',text:'盘前'};
  if(s==='lunch'||s==='break') return {cls:'closed',text:'午间休市'};
  if(s==='closed'||s==='afterhours') return {cls:'closed',text:'已收盘'};
  if(s==='holiday') return {cls:'closed',text:'休市'};
  if(S.tradingOpen===true) return {cls:'',text:'交易中'};
  return {cls:'closed',text:S.tradingOpen===false?'已收盘':'行情加载中'};
}

function homePosValue(p){
  var q=(S.quotes||{})[p.code]||{};
  var price=Number(q.price||p.current_price||0);
  return Number(p.market_value||(price*Number(p.shares||0))||0);
}

function homePosProfit(p, q){
  q=q||((S.quotes||{})[p.code]||{});
  var price=Number(q.price||p.current_price||0);
  if(price && p.avg_cost) return (price-Number(p.avg_cost||0))*Number(p.shares||0);
  return Number(p.profit||0);
}

function renderHome(){
  var d=S.data; if(!d) return;
  var acct=d.account||{positions:[]};
  var eq=Number(d.total_assets||0);
  var invested=Number(acct.invested_capital||0);
  var ret=invested>0?(eq-invested)/invested*100:0;
  var dp=0,dpp=0;
  if(S.data && S.data.today_pnl !== undefined && S.data.today_pnl !== null){
    dp=Number(S.data.today_pnl)||0;
    dpp=Number(S.data.today_pnl_pct)||0;
  }else if(S.ledger&&S.ledger.length>1){
    var last=S.ledger[S.ledger.length-1],prev=S.ledger[S.ledger.length-2];
    dp=Number(last.total_assets||0)-Number(prev.total_assets||0);
    dpp=Number(prev.total_assets||0)?dp/Number(prev.total_assets||0)*100:0;
  }
  var ps=acct.positions||[];
  var h=new Date().getHours();
  $('heroTitle').innerText=(h<11?'早上好，':h<14?'午间好，':h<18?'下午好，':'晚上好，')+(S.me&&S.me.user?S.me.user.nickname:'玩家');
  $('heroDesc').innerText='账户 '+(ps.length||0)+' 只持仓 · 可用现金 ¥'+fmtShort(acct.cash||0)+' · 当前「'+modeName(S.mode)+'」模式。'+
    (S.tradingOpen?'行情实时刷新，盘中可执行交易。':'已收盘，行情为最新快照，交易计划可先准备。');
  $('homeDate').innerText=new Date().toLocaleDateString('zh-CN',{month:'2-digit',day:'2-digit',weekday:'short'});
  $('homeModeTag').innerText=modeName(S.mode);
  var sess=homeSessionInfo();
  var hs=$('homeSession'); if(hs) hs.className='home-session '+sess.cls;
  var hst=$('homeSessionText'); if(hst) hst.innerText=sess.text;
  $('kEquity').innerText='¥'+fmt(eq,0);
  $('kEquitySub').innerText='现金 ¥'+fmtShort(acct.cash||0)+' · 持仓 '+ps.length+' 只';
  $('kPnl').className='num '+cls(dp);
  $('kPnl').innerText=(dp>=0?'+':'')+fmt(dp,0);
  $('kPnlSub').innerHTML='<span class="'+cls(dpp)+'">'+pct(dpp)+'</span> 较昨日';
  $('kReturn').className='num '+cls(ret);
  $('kReturn').innerText=pct(ret);
  $('kRank').innerText=S.myRank?('#'+S.myRank.rank):'--';
  $('homeHeroRank').innerText=S.myRank?('#'+S.myRank.rank):'待结算';
  $('homeHeroTasks').innerText=S.tasks?((S.tasks.done||0)+'/'+(S.tasks.total||5)):'--';
  $('homeHeroPosition').innerText=ps.length+'/'+((d.config&&d.config.max_positions)||10);
  renderHomePulse();
  renderHomeAllocation(acct);
  renderHomePositions(acct);
  renderHomeRace();
  renderHomeOpps();
  renderHomeSectors();
  renderAssetCurve();
}

function flowMoney(v){
  var n=Number(v)||0,a=Math.abs(n),s=n>0?'+':(n<0?'-':'');
  if(a>=1e8) return s+fmt(a/1e8,2)+'亿';
  if(a>=1e4) return s+fmt(a/1e4,1)+'万';
  return s+fmt(a,0);
}
function renderHomeFlow(ov){
  var host=$('homeFlow'); if(!host) return;
  var f=ov&&ov.fund_flow;
  var isIndexScope=!!(f&&f.scope&&String(f.scope).indexOf('指数口径')>=0);
  var flowTitle=isIndexScope?'沪深大盘资金流向':'全市场资金流向';
  var head='<div class="home-flow-head"><div class="home-flow-title"><b>'+flowTitle+'</b><span>主力 / 超大 / 大 / 中 / 小单</span></div>';
  if(!f||(!Number(f.coverage)&&!f.scope)){
    host.innerHTML=head+'<div class="home-flow-sum">当前数据源暂未返回分档资金流，系统会自动重试；如持续为空请稍后刷新</div></div>';
    return;
  }
  var main=Number(f.main)||0;
  var hasAmt=Number(f.amount)>0;
  var ratioLabel=isIndexScope?'占两市成交额':'占成交额';
  var cover=f.scope?logEsc(f.scope):('覆盖 '+fmt(f.coverage,0)+' / '+fmt(f.universe||0,0)+' 只');
  var sum=head+'<div class="home-flow-sum">主力净'+(main>=0?'流入':'流出')+' <b class="'+cls(main)+'">'+flowMoney(Math.abs(main))+'</b> · '+ratioLabel+' <b class="'+cls(Number(f.main_ratio)||0)+'">'+(hasAmt?pct(Number(f.main_ratio)||0):'--')+'</b> · '+cover+'</div></div>';
  var cells=[['main','主力','超大+大'],['super','超大单','单笔≥100万'],['big','大单','20-100万'],['mid','中单','4-20万'],['small','小单','散户']];
  var max=1;
  cells.forEach(function(c){max=Math.max(max,Math.abs(Number(f[c[0]])||0))});
  var grid=cells.map(function(c){
    var v=Number(f[c[0]])||0,r=Number(f[c[0]+'_ratio'])||0,w=Math.min(50,Math.abs(v)/max*50);
    var bar=v>=0?'<i class="up" style="width:'+w.toFixed(1)+'%"></i>':'<i class="down" style="width:'+w.toFixed(1)+'%"></i>';
    var cellTip = '<b>' + c[1] + '</b><br>净额：' + flowMoney(v) + '<br>' + ratioLabel + '：' + (hasAmt ? pct(r) : '--');
    return '<div class="home-flow-cell" data-chart-tip="' + logEsc(cellTip) + '"><div class="hf-k"><b>'+c[1]+'</b><span>'+c[2]+'</span></div>'+
      '<div class="hf-v"><span class="'+cls(v)+'">'+flowMoney(v)+'</span><small class="'+cls(r)+'">'+(hasAmt?pct(r):'--')+'</small></div>'+
      '<div class="home-flow-bar '+(v>=0?'pos':'neg')+'"><u></u>'+bar+'</div></div>';
  }).join('');
  host.innerHTML=sum+'<div class="home-flow-grid">'+grid+'</div>';
}
function renderHomePulse(){
  if(!$('homeIndex')) return;
  var pulse=S.homeMarket||{};
  var ov=pulse.overview||pulse;
  var meta=pulse.meta||{};
  var sess=homeSessionInfo();
  var hs=$('homeSession'); if(hs) hs.className='home-session '+sess.cls;
  var hst=$('homeSessionText'); if(hst) hst.innerText=sess.text;
  var ms=$('homeMarketSession'); if(ms) ms.innerText=sess.text;
  var asOf=meta.as_of||'';
  var hm=asOf?asOf.slice(11,16):'--';
  var fresh=Number(meta.freshness_sec||0);
  var freshTxt=fresh>60?(fresh/60).toFixed(1)+' 分钟':(fresh>0?fresh+' 秒':'实时');
  var src=meta.source||'market';
  var universe=meta.universe||meta.expected_universe||0;
  var mm=$('homeMarketMeta');
  if(mm) mm.innerText='快照 '+hm+' · 覆盖 '+fmt(universe,0)+' 只 · 延迟 '+freshTxt+' · '+src;

  var idxs=(ov.indexes||[]).slice();
  if(!idxs.length){
    idxs=Object.keys(S.indexes||{}).map(function(k){ return S.indexes[k]; });
  }
  var idxHtml='';
  idxs.slice(0,3).forEach(function(x){
    var q=(S.indexes||{})[x.code]||{};
    var pctVal=(x.pct!==undefined && x.pct!==null)?Number(x.pct):Number(x.change_pct||0);
    var price=Number(x.price||q.price||0);
    var changeVal=(x.change!==undefined && x.change!==null)?Number(x.change):(price&&q.prev_close?price-Number(q.prev_close):0);
    var low=Number(q.low||0), high=Number(q.high||0);
    var range=high>low?Math.max(0,Math.min(100,(price-low)/(high-low)*100)):0;
    var amp=high>low?((high-low)/(Number(q.prev_close||price||1))*100):0;
    var amt=Number(x.amount||q.amount||0);
    idxHtml+='<div class="home-index-card">'+
      '<div class="hi-top"><b>'+logEsc(x.name||q.name||x.code)+'</b><span class="'+cls(pctVal)+'">'+pct(pctVal)+'</span></div>'+
      '<div class="hi-price"><b class="num">'+fmt(price,2)+'</b><span class="'+cls(changeVal)+'">'+(changeVal>=0?'+':'')+fmt(changeVal,2)+'</span></div>'+
      (high>low?'<div class="home-range" data-chart-tip="'+logEsc('<b>'+logEsc(x.name||q.name||x.code)+'</b><br>最新 '+fmt(price,2)+' · 振幅 '+fmt(amp,2)+'%<br>区间位置 '+range.toFixed(1)+'%（低 '+fmt(low,2)+' / 高 '+fmt(high,2)+'）')+'"><i style="width:'+range.toFixed(1)+'%"></i><b style="left:'+range.toFixed(1)+'%"></b></div>':'<div class="home-range" style="opacity:.2"></div>')+
      '<div class="hi-meta"><span>振幅 '+fmt(amp,2)+'%</span><span>额 '+fmtShort(amt)+'</span></div></div>';
  });
  $('homeIndex').innerHTML=idxHtml||'<div class="home-empty"><b>指数行情待加载</b><span>行情服务恢复后自动刷新。</span></div>';

  var b=ov.breadth||{};
  var up=Number(b.up||0), down=Number(b.down||0), flat=Number(b.flat||0);
  var total=up+down+flat;
  var ratio=Number(b.ratio||0);
  var breadthHost=$('homeBreadth');
  var legend=$('homeBreadthLegend');
  if(!total){
    if(breadthHost) breadthHost.innerHTML='<div class="home-empty" style="min-height:88px;padding:8px"><b>涨跌分布待加载</b></div>';
    if(legend) legend.innerHTML='<div class="bl-row"><span style="color:var(--dim)">暂无全市场宽度数据</span></div>';
  }else{
    donutChart(breadthHost,[
      {label:'上涨',value:up,color:'var(--up)'},
      {label:'下跌',value:down,color:'var(--down)'},
      {label:'平盘',value:flat,color:'var(--dim)'}
    ],{size:82,stroke:9,center:(ratio>0?ratio*100:up/total*100).toFixed(1)+'%',sub:'涨跌比',title:'全市场涨跌分布'});
    if(legend){
      legend.innerHTML= [
        ['上涨',up,'var(--up)'],['下跌',down,'var(--down)'],['平盘',flat,'var(--dim)']
      ].map(function(r){
        return '<div class="bl-row"><i style="color:'+r[2]+'"></i><span>'+r[0]+'</span><b>'+fmt(r[1],0)+'</b></div>';
      }).join('');
    }
  }

  var temp=ov.temperature||{};
  var score=Number(temp.score);
  var gauge=$('homeGauge');
  if(gauge){
    if(isNaN(score)){
      gauge.innerHTML='<div class="home-empty" style="min-height:70px;padding:6px"><b>温度待加载</b></div>';
    }else{
      var gc=score>=60?'var(--up)':(score>=40?'var(--gold)':'var(--cyan)');
      gaugeChart(gauge,score,gc,temp.label||'');
    }
  }
  var tl=$('homeTempLabel'); if(tl) tl.innerText=temp.label||'--';

  var stats=$('homePulseStats');
  if(stats){
    var liq=ov.liquidity||{};
    stats.innerHTML=[
      ['上涨',fmt(up,0),'up','家'],
      ['下跌',fmt(down,0),'down','家'],
      ['涨停',fmt(b.limit_up||0,0),'up','只'],
      ['跌停',fmt(b.limit_down||0,0),'down','只'],
      ['成交额',fmtShort(liq.amount||0),'',''],
      ['封板率',fmt(b.seal_rate||0,1)+'%','gold','']
    ].map(function(x){
      return '<div class="hp"><span>'+x[0]+'</span><b class="'+(x[2]||'')+'">'+x[1]+'</b><small>'+(x[3]||'')+'</small></div>';
    }).join('');
  }
  renderHomeFlow(ov);
}

function renderHomeAllocation(acct){
  acct=acct||((S.data&&S.data.account)||{positions:[]});
  var ps=acct.positions||[];
  var mv=0,cost=0,profit=0;
  var rows=[];
  ps.forEach(function(p){
    var pv=homePosValue(p);
    var pr=homePosProfit(p);
    mv+=pv;
    cost+=Number(p.avg_cost||0)*Number(p.shares||0);
    profit+=pr;
    rows.push({p:p,pv:pv,pr:pr});
  });
  var cash=Number(acct.cash||0);
  var total=cash+mv;
  var pctMv=total>0?mv/total*100:0;
  var pctCash=total>0?cash/total*100:0;
  var profitPct=cost>0?profit/cost*100:0;
  var maxPos=Number((S.data&&S.data.config&&S.data.config.max_positions)||10)||10;
  var top=rows.slice().sort(function(a,b){ return b.pv-a.pv; });
  var largest=top[0];
  var largestW=largest&&total>0?largest.pv/total*100:0;
  var host=$('homeAllocation');
  var legend=$('homeAllocLegend');
  var kpis=$('homeAllocKpis');
  var holdings=$('homeAllocHoldings');
  if(!host) return;
  if(total<=0){
    host.innerHTML='<div class="home-empty" style="min-height:140px;padding:10px"><div class="he-icon">¥</div><b>账户待注资</b><span>资金到账后显示现金与持仓占比。</span><button class="btn btn-ghost" onclick="go(\'settings\')">去资金管理</button></div>';
    if(legend) legend.innerHTML='<div class="home-alloc-row"><i style="color:var(--cyan)"></i><div><b>持仓市值</b><small>0 只持仓</small></div><em>--</em></div>'+
      '<div class="home-alloc-row"><i style="color:var(--gold)"></i><div><b>可用现金</b><small>现金仓位</small></div><em>--</em></div>';
    if(kpis) kpis.innerHTML='';
    if(holdings) holdings.innerHTML='';
  }else{
    donutChart(host,[
      {label:'持仓',value:mv,color:'var(--cyan)'},
      {label:'现金',value:cash,color:'var(--gold)'}
    ],{size:142,stroke:14,center:Math.round(pctMv)+'%',sub:'持仓占比',money:true,title:'资产配置'});
    if(legend){
      legend.innerHTML='<div class="home-alloc-row"><i style="color:var(--cyan)"></i><div><b>持仓市值</b><small>'+ps.length+' 只 · '+fmt(pctMv,1)+'%</small></div><em>¥'+fmtShort(mv)+'</em></div>'+
        '<div class="home-alloc-row"><i style="color:var(--gold)"></i><div><b>可用现金</b><small>现金仓位 '+fmt(pctCash,1)+'%</small></div><em>¥'+fmtShort(cash)+'</em></div>'+
        '<div class="home-alloc-row"><i style="color:'+(profit>=0?'var(--up)':'var(--down)')+'"></i><div><b>浮动盈亏</b><small>持仓成本 ¥'+fmtShort(cost)+'</small></div><em class="'+cls(profit)+'">'+(profit>=0?'+':'')+'¥'+fmt(profit,0)+'</em></div>'+
        '<div class="home-alloc-row"><i style="color:var(--blue)"></i><div><b>最大单票</b><small>'+(largest?logEsc(largest.p.name||largest.p.code):'暂无持仓')+'</small></div><em>'+fmt(largestW,1)+'%</em></div>';
    }
    if(kpis){
      kpis.innerHTML='<div class="home-alloc-kpi"><span>浮动盈亏</span><b class="'+cls(profit)+'">'+(profit>=0?'+':'')+'¥'+fmt(profit,0)+'</b><small class="'+cls(profit)+'">'+(profit>=0?'+':'')+fmt(profitPct,1)+'%</small></div>'+
        '<div class="home-alloc-kpi"><span>持仓成本</span><b>¥'+fmtShort(cost)+'</b><small>已投入本金</small></div>'+
        '<div class="home-alloc-kpi"><span>最大单票</span><b>'+(largest?logEsc(largest.p.name||largest.p.code):'暂无')+'</b><small>占总资产 '+fmt(largestW,1)+'%</small></div>'+
        '<div class="home-alloc-kpi"><span>仓位使用</span><b>'+ps.length+' / '+maxPos+'</b><small>持仓仓位 '+fmt(pctMv,1)+'%</small></div>';
    }
    if(holdings){
      if(top.length){
        var h='<div class="home-alloc-hold-head"><b>持仓结构</b><span>按市值排序 · 前 '+Math.min(4,top.length)+' 只</span></div><div class="home-alloc-hold-grid">';
        top.slice(0,4).forEach(function(x){
          var p=x.p, pv=x.pv, pr=x.pr;
          var w=mv>0?pv/mv*100:0;
          h+='<div class="home-alloc-hold-card">'+
            '<div class="home-alloc-hold-name"><b>'+logEsc(p.name||p.code)+'</b><small>'+logEsc(p.code)+'</small></div>'+
            '<div class="home-alloc-hold-w">'+fmt(w,1)+'%</div>'+
            '<div class="home-alloc-hold-val">¥'+fmtShort(pv)+'</div>'+
            '<div class="home-alloc-hold-pnl '+cls(pr)+'">'+(pr>=0?'+':'')+fmt(pr,0)+'</div></div>';
        });
        h+='</div>';
        if(top.length>4) h+='<div class="home-alloc-hold-head"><span>另有 '+(top.length-4)+' 只，查看持仓页获取完整明细</span></div>';
        holdings.innerHTML=h;
      }else{
        holdings.innerHTML='<div class="home-alloc-hold-head"><b>持仓结构</b><span>当前空仓</span></div><div class="home-alloc-empty">现金等待配置，暂无持仓明细。</div>';
      }
    }
  }
  var meta=$('homeAllocMeta'); if(meta) meta.innerText='总资产 ¥'+fmtShort(total)+' · '+(ps.length?ps.length+' 只持仓':'空仓');
  var note=$('homeAllocNote');
  if(note){
    note.innerHTML=total>0
      ?('当前仓位 <b>'+fmt(pctMv,1)+'%</b>，现金 <b>'+fmt(pctCash,1)+'%</b>；最大单票 <b>'+(largest?logEsc(largest.p.name||largest.p.code)+' '+fmt(largestW,1)+'%':'--')+'</b>。'+(largestW>25?'集中度偏高，注意单一标的回撤。':'分散度可控，继续关注仓位变化。')+' <span class="home-head-link" onclick="go(\'portfolio\')">查看持仓 →</span>')
      :('还没有资金与持仓，先完成注资再开始第一笔交易。 <span class="home-head-link" onclick="go(\'settings\')">资金管理 →</span>');
  }
}

function renderHomePositions(acct){
  acct=acct||((S.data&&S.data.account)||{positions:[]});
  var ps=acct.positions||[];
  var mv=0,cost=0,profit=0;
  ps.forEach(function(p){
    mv+=homePosValue(p);
    cost+=Number(p.avg_cost||0)*Number(p.shares||0);
    profit+=homePosProfit(p);
  });
  var eq=Number((S.data&&S.data.total_assets)||0);
  var weight=eq>0?mv/eq*100:0;
  var summary=$('homePosSummary');
  if(summary){
    summary.innerHTML='<div class="ps"><span>持仓市值</span><b>¥'+fmtShort(mv)+'</b></div>'+
      '<div class="ps"><span>浮动盈亏</span><b class="'+cls(profit)+'">'+(profit>=0?'+':'')+fmt(profit,0)+'</b></div>'+
      '<div class="ps"><span>持仓仓位</span><b>'+fmt(weight,1)+'%</b></div>'+
      '<div class="ps"><span>持仓数量</span><b>'+ps.length+' / '+((S.data&&S.data.config&&S.data.config.max_positions)||10)+'</b></div>';
  }
  var m=$('homePosMeta');
  if(m) m.innerText=(ps.length?'持仓 '+ps.length+' 只 · 市值 ¥'+fmtShort(mv):'空仓 · 可用现金 ¥'+fmtShort(acct.cash||0));
  var host=$('homePos'); if(!host) return;
  if(!ps.length){
    host.innerHTML='<div class="home-empty"><div class="he-icon">◎</div><b>暂无持仓</b><span>从 AI 今日优选或交易页选择标的，建立第一笔仓位后这里会显示实时权重。</span><button class="btn btn-ghost" onclick="go(\'trade\')">去交易页 →</button></div>';
    return;
  }
  var h='<table><thead><tr><th>标的</th><th>现价</th><th>涨跌</th><th>市值</th><th>权重</th><th>浮盈</th></tr></thead><tbody>';
  ps.forEach(function(p){
    var q=(S.quotes||{})[p.code]||{};
    var price=Number(q.price||p.current_price||0);
    var pv=homePosValue(p);
    var pr=homePosProfit(p,q);
    var w=mv>0?pv/mv*100:0;
    var pp=Number(p.profit_pct||0);
    h+='<tr onclick="pickStock(\''+logEsc(p.code)+'\')" style="cursor:pointer">'+
      '<td class="name"><b>'+logEsc(p.name||q.name||p.code)+'</b><small>'+logEsc(p.code)+'</small></td>'+
      '<td class="num">'+fmt(price,2)+'</td>'+
      '<td class="'+(q.change_pct!==undefined?cls(q.change_pct):'flat')+'">'+(q.change_pct!==undefined?pct(q.change_pct):'--')+'</td>'+
      '<td class="num">¥'+fmtShort(pv)+'</td>'+
      '<td class="weight-cell"><div>'+fmt(w,1)+'%</div><div class="home-weight"><i style="width:'+Math.min(100,w).toFixed(1)+'%"></i></div></td>'+
      '<td class="profit '+cls(pr)+'">'+(pr>=0?'+':'')+fmt(pr,0)+'</td></tr>';
  });
  h+='</tbody></table>';
  var keepTop=host.scrollTop, keepLeft=host.scrollLeft;
  host.innerHTML=h;
  host.scrollTop=keepTop; host.scrollLeft=keepLeft;
}

function renderHomeRace(){
  var rows=S.rankRows||[];
  var my=S.myRank;
  var top=$('homeRaceTop');
  if(top){
    var rank=my?('#'+my.rank):'--';
    var sub=my?('收益 '+pct(my.day_return)+' · 成交 '+my.trades_count+' 笔'):('每日 15:05 结算'+((S.rankMinEquity)?(' · 门槛 ¥'+fmtShort(S.rankMinEquity)):''));
    top.innerHTML='<div class="home-rank-badge">'+(my?rank:'⌁')+'</div><div class="rc-copy"><b>'+(my?'今日第 '+my.rank+' 名':'今日尚未上榜')+'</b><small>'+sub+'</small></div>';
  }
  var list=$('homeRankList');
  if(list){
    var medals=['🥇','🥈','🥉'];
    var listTop=list.scrollTop;
    list.innerHTML=rows.map(function(x,i){
      return '<div class="home-rank-row"><span class="rk">'+(medals[i]||(i+1))+'</span><span class="rn">'+logEsc(x.nickname||('玩家'+x.user_id))+(x.user_id===((S.me&&S.me.user&&S.me.user.id)||0)?' · 我':'')+'</span><span class="rr '+cls(x.day_return)+'">'+pct(x.day_return)+'</span></div>';
    }).join('')||'<div class="home-rank-row"><span class="rn">今日榜单待结算</span></div>';
    list.scrollTop=listTop;
  }
  var t=S.tasks;
  var done=t?(t.done||0):0,total=t?(t.total||5):5;
  var doneEl=$('homeTaskDone'); if(doneEl) doneEl.innerText=done+'/'+total;
  var bar=$('homeTaskBar'); if(bar) bar.style.width=(total?done/total*100:0)+'%';
  var tl=$('homeTaskList');
  if(tl){
    var taskTop=tl.scrollTop;
    tl.innerHTML=((t&&t.tasks)||[]).map(function(x){
      return '<div class="home-task-row '+(x.done?'done':'')+'"><span class="tk">'+(x.done?'✓':'○')+'</span><span>'+logEsc(x.title)+'</span><b>+'+x.xp+' XP</b></div>';
    }).join('')||'<div class="home-task-row"><span>任务加载中…</span></div>';
    tl.scrollTop=taskTop;
  }
  var hh=$('homeHeroTasks'); if(hh) hh.innerText=t?done+'/'+total:'--';
}


function renderHomeOpps(){
  var host=$('homeOppList'); if(!host) return;
  var metaEl=$('homeOppMeta');
  var d=S.aiOpp||{};
  var picks=(d.picks&&d.picks.length?d.picks:(d.candidates||[]));
  var m=S.aiOppMeta||{};
  var mode=m.llm_ready?'AI 深析':'量化初筛';
  var upd=d.as_of?clockHM(d.as_of):'--';
  if(metaEl) metaEl.innerText=(d.eligible?('可交易 '+fmt(d.eligible,0)+' 只 · '):'')+Math.min(50,picks.length)+' 只 · '+mode+' · 每30秒刷新 · '+upd;
  if(!picks.length){
    host.innerHTML='<div class="home-empty"><b>'+(S.aiOppLoading?'AI 正在扫描全市场…':'暂无可交易机会')+'</b><span>机会榜每 30 秒刷新，优先展示评分与预期收益靠前的标的。</span></div>';
    return;
  }
  var h='';
  picks.slice(0,50).forEach(function(x,i){
    var cat=x.category==='growth'?'预期收益':x.category==='watch'?'观察':'优选';
    var clsBadge=x.category==='growth'?'growth':x.category==='watch'?'watch':'';
    var exp=(x.expected_low!==undefined&&x.expected_high!==undefined)?('预期 +'+fmt(x.expected_low,1)+'%~+'+fmt(x.expected_high,1)+'%'):'预期 --';
    var baseTags=[x.code6||x.code, x.industry||x.board||'--', x.horizon||'--'];
    var optTags=[{k:'exp',v:exp}];
    if(Number(x.pe)>0) optTags.push({k:'pe',v:'PE '+fmt(x.pe,1)});
    if(Number(x.pb)>0) optTags.push({k:'pb',v:'PB '+fmt(x.pb,2)});
    if(Number(x.turnover)>0) optTags.push({k:'to',v:'换手 '+fmt(x.turnover,1)+'%'});
    if(Number(x.amount)>0) optTags.push({k:'amt',v:'成交 '+fmtShort(x.amount)});
    if(Number(x.volume_ratio)>0) optTags.push({k:'vr',v:'量比 '+fmt(x.volume_ratio,2)});
    if(x.pct60!==undefined&&x.pct60!==null&&Number(x.pct60)!==0) optTags.push({k:'p60',v:'60日 '+pct(x.pct60)});
    var flowNote='';
    if(x.fund_flow&&typeof x.fund_flow==='object'){
      var ff=x.fund_flow;
      optTags.push({k:'flow',v:'主力 '+flowMoney(ff.main)});
      if(Number(ff.small)) optTags.push({k:'retail',v:'散户 '+flowMoney(ff.small)});
      flowNote='\n资金：主力 '+flowMoney(ff.main)+'（'+pct(Number(ff.main_ratio)||0)+'）｜超大 '+flowMoney(ff.super)+'｜大单 '+flowMoney(ff.big)+'｜中单 '+flowMoney(ff.mid)+'｜小单 '+flowMoney(ff.small);
    }else if(x.main_inflow_ratio!==undefined&&x.main_inflow_ratio!==null&&Number(x.main_inflow_ratio)!==0){optTags.push({k:'flow',v:'主力 '+pct(x.main_inflow_ratio)});}
    var meta='';
    baseTags.forEach(function(v){ meta+='<span class="opp-tag">'+logEsc(v)+'</span>'; });
    optTags.forEach(function(o){ meta+='<span class="opp-tag opt" data-opt="'+o.k+'">'+logEsc(o.v)+'</span>'; });
    var tip=(x.name||'')+' '+(x.thesis||'')+(x.risks?'\n风险：'+x.risks:'')+flowNote;
    h+='<div class="home-opp-row" onclick="pickOppStock(\''+logEsc(x.code)+'\')" title="'+logEsc(tip)+'">'+
      '<div class="home-opp-rank">'+String(i+1).padStart(2,'0')+'</div>'+
      '<div class="home-opp-name"><b>'+logEsc(x.name||x.code)+'</b><small class="home-opp-meta">'+meta+'</small></div>'+
      '<div class="home-opp-price"><b class="num">'+fmt(x.price,2)+'</b><span class="'+cls(x.pct)+'">'+pct(x.pct)+'</span></div>'+
      '<div class="home-opp-score"><div class="score-top"><span>评分</span><b>'+fmt(x.score,0)+'</b></div><div class="score-track"><i style="width:'+Math.max(0,Math.min(100,Number(x.score||0))).toFixed(1)+'%"></i></div></div>'+
      '<div class="home-opp-action"><span class="badge '+clsBadge+'">'+logEsc(cat)+'</span></div></div>';
  });
  host.innerHTML=h;
  scheduleHomeOppMetaFit();
  scheduleHomeOppHeightFit();
}

function fitHomeOppMeta(){
  document.querySelectorAll('#homeOppList .home-opp-meta').forEach(function(box){
    var tags=box.querySelectorAll('.opp-tag');
    for(var i=0;i<tags.length;i++) tags[i].style.display='';
  });
}
var homeOppMetaTimer=0;
function scheduleHomeOppMetaFit(){
  if(homeOppMetaTimer) clearTimeout(homeOppMetaTimer);
  homeOppMetaTimer=setTimeout(function(){homeOppMetaTimer=0;fitHomeOppMeta();},80);
}
var homeOppHeightTimer=0;
function fitHomeOppListHeight(){
  var host=$('homeOppList'); if(!host) return;
  var card=host.closest('.home-opp-card'); if(!card) return;
  var rows=host.querySelectorAll('.home-opp-row'); if(!rows.length) return;
  var hostRect=host.getBoundingClientRect(), cardRect=card.getBoundingClientRect();
  if(hostRect.width<1||cardRect.width<1) return;
  var cs=getComputedStyle(card);
  var head=card.querySelector('.home-head');
  var headH=head?head.getBoundingClientRect().height:0;
  var headMargin=head?(parseFloat(getComputedStyle(head).marginBottom)||0):0;
  var padTop=parseFloat(cs.paddingTop)||0, padBottom=parseFloat(cs.paddingBottom)||0;
  var last10=rows[Math.min(rows.length,10)-1];
  var list10=last10.getBoundingClientRect().bottom-hostRect.top+4;
  var current10=padTop+headH+headMargin+list10+padBottom;
  var sector=document.querySelector('.home-sector-card');
  var sectorH=0;
  if(sector){
    var sr=sector.getBoundingClientRect(), scs=getComputedStyle(sector), contentBottom=0;
    Array.prototype.forEach.call(sector.children,function(el){
      var r=el.getBoundingClientRect();
      if(r.height>0) contentBottom=Math.max(contentBottom,r.bottom-sr.top);
    });
    sectorH=contentBottom+(parseFloat(scs.paddingBottom)||0);
  }
  var target=Math.max(current10||0,sectorH||0,420);
  if(target>1600) target=1600;
  if(Math.abs((cardRect.height||0)-target)>1) card.style.height=target+'px';
}
function scheduleHomeOppHeightFit(){
  if(homeOppHeightTimer) clearTimeout(homeOppHeightTimer);
  homeOppHeightTimer=setTimeout(function(){homeOppHeightTimer=0;fitHomeOppListHeight();},90);
}
window.addEventListener('resize', function(){scheduleHomeOppMetaFit();scheduleHomeOppHeightFit();});
window.addEventListener('resize', function(){if(typeof repScheduleRedraw === 'function') repScheduleRedraw();});

function renderHomeSectors(){
  var host=$('homeSectors'); if(!host) return;
  var items=S.homeSectors||[];
  if(!items.length){
    host.innerHTML='<div class="home-empty" style="grid-column:1/-1;min-height:160px"><b>行业数据待加载</b><span>行业行情快照恢复后自动刷新。</span></div>';
    var stats0=$('homeSectorStats'); if(stats0) stats0.innerHTML='';
    var sm0=$('homeSectorMeta'); if(sm0) sm0.innerText='暂无行业快照';
    renderHomeConcepts();
    return;
  }
  var sorted=items.slice().sort(function(a,b){return Number(b.pct||0)-Number(a.pct||0);});
  var top=sorted.slice(0,20);
  var picked=top;
  var maxAbs=1, sum=0, upCount=0, downCount=0;
  items.forEach(function(x){
    var p=Number(x.pct||0);
    maxAbs=Math.max(maxAbs,Math.abs(p));
    sum+=p;
    if(p>0.0000001) upCount++; else if(p<-0.0000001) downCount++;
  });
  var avg=sum/items.length;
  var maxPct=Number((sorted[0]||{}).pct||0);
  var minPct=Number((sorted[sorted.length-1]||{}).pct||0);
  var stats=$('homeSectorStats');
  if(stats){
    stats.innerHTML='<div class="ss"><span>覆盖行业</span><b>'+items.length+' 个</b></div>'+
      '<div class="ss"><span>上涨 / 下跌</span><b><i class="up" style="font-style:normal">'+upCount+'</i> / <i class="down" style="font-style:normal">'+downCount+'</i></b></div>'+
      '<div class="ss"><span>等权平均涨幅</span><b class="'+cls(avg)+'">'+pct(avg)+'</b></div>'+
      '<div class="ss"><span>行业分化</span><b>'+fmt(maxPct-minPct,2)+'pct</b></div>';
  }
  function tile(x){
    var p=Number(x.pct||0), a=0.06+0.26*Math.min(1,Math.abs(p)/maxAbs);
    var bg=p>=0?'rgba(255,77,109,'+a.toFixed(2)+')':'rgba(32,211,164,'+a.toFixed(2)+')';
    var count=Number(x.count||0);
    var amount=Number(x.amount||0);
    var avgAmount=count>0?amount/count:0;
    var leader=x.leader||'', lp=Number(x.leader_pct||0);
    var excess=leader?(lp-p):0;
    var rank=sorted.indexOf(x)+1;
    var leaderText=leader?('领涨 '+leader):'领涨 --';
    var leaderPctText=leader?pct(lp):'--';
    var excessText=leader?((excess>=0?'+':'')+fmt(excess,2)+'pct'):'--';
    var tip=(x.name||'')+' · 行业排名 #'+rank+' · 成分 '+count+' 只 · 平均成分成交额 '+(avgAmount>0?fmtShort(avgAmount):'--')+' · '+leaderText+' '+leaderPctText+' · 成交 '+(amount>0?fmtShort(amount):'--')+' · 龙头超额 '+excessText;
    return '<div class="home-sector-tile" style="background:'+bg+';border-color:'+(p>=0?'rgba(255,77,109,.28)':'rgba(32,211,164,.24)')+'" title="'+logEsc(tip)+'">'+
      '<div class="st-top"><span class="st-name">#'+rank+' '+logEsc(x.name||'--')+'</span><span class="st-pct '+cls(p)+'">'+pct(p)+'</span></div>'+
      '<div class="st-sub"><span>成分 '+(count||'--')+' 只</span><span>均额 '+(avgAmount>0?fmtShort(avgAmount):'--')+'</span></div>'+
      '<div class="st-leader"><span>'+logEsc(leaderText)+'</span><b class="'+cls(lp)+'">'+leaderPctText+'</b></div>'+
      '<div class="st-flow"><span>成交 '+(amount>0?fmtShort(amount):'--')+'</span><b class="'+cls(excess)+'">超额 '+excessText+'</b></div></div>';
  }
  host.innerHTML=picked.map(tile).join('');
  renderHomeConcepts();
  var sm=$('homeSectorMeta');
  if(sm){
    var asOf=(S.homeMarket&&S.homeMarket.meta&&S.homeMarket.meta.as_of)?String(S.homeMarket.meta.as_of).slice(11,16):'--';
    sm.innerText=items.length+' 个行业 · 快照 '+asOf;
  }
  scheduleHomeOppHeightFit();
}

function renderHomeConcepts(){
  var host=$('homeConcepts'); if(!host) return;
  var meta=$('homeConceptMeta');
  var arr=(S.homeConcepts||[]).slice().sort(function(a,b){return Number(b.pct||0)-Number(a.pct||0);});
  if(!arr.length){
    host.innerHTML='<span class="home-concept-card"><span class="cc-name">概念数据待同步</span></span>';
    if(meta) meta.innerText='数据待同步';
    return;
  }
  var top=arr.slice(0,12), bottom=arr.slice(-12).reverse();
  var picked=top.concat(bottom).filter(function(x,i,all){return all.indexOf(x)===i;});
  host.innerHTML=picked.map(function(x){
    var p=Number(x.pct||0);
    var count=Number(x.count||0);
    var amount=Number(x.amount||0);
    var lp=Number(x.leader_pct||0);
    var leader=String(x.leader||'').trim();
    var tip=(x.name||'--')+' · 平均 '+pct(p)+' · 成分 '+(count>0?count+' 只':'--')+' · 成交 '+(amount>0?fmtShort(amount):'--')+' · 龙头 '+(leader||'--')+(leader?' '+pct(lp):'');
    return '<div class="home-concept-card" title="'+logEsc(tip)+'">'+
      '<div class="cc-top"><span class="cc-name">'+logEsc(x.name||'--')+'</span><b class="'+cls(p)+'">'+pct(p)+'</b></div>'+
      '<div class="cc-sub"><span>'+(count>0?count+' 只成分':'成分 --')+'</span><span>成交 '+(amount>0?fmtShort(amount):'--')+'</span></div>'+
      '<div class="cc-leader"><span>龙头 '+logEsc(leader||'--')+'</span><b class="'+(leader?cls(lp):'flat')+'">'+(leader?pct(lp):'--')+'</b></div>'+
    '</div>';
  }).join('');
  if(meta) meta.innerText=arr.length+' 个概念 · 展示 '+picked.length+' 个 · 领涨 '+top.length+' / 领跌 '+bottom.length;
}

function renderAssetCurve(){
  var host=$('assetCurve'); if(!host) return;
  var pts=(S.ledger||[]).map(function(d){return {x:d.date,y:Number(d.total_assets||0)};});
  var days=$('homeCurveDays'); if(days) days.innerText=pts.length?pts.length+' 个交易日':'--';
  var metrics=$('homeCurveMetrics');
  if(metrics){
    var latest=pts.length?pts[pts.length-1].y:0;
    var peak=pts.length?pts[0].y:0;
    var maxDd=0;
    pts.forEach(function(p){ if(p.y>peak) peak=p.y; if(peak>0) maxDd=Math.min(maxDd,(p.y-peak)/peak*100); });
    var invested=Number((S.data&&S.data.account&&S.data.account.invested_capital)||0);
    var ret=invested>0?(latest-invested)/invested*100:0;
    metrics.innerHTML='<div class="home-metric"><span>最新资产</span><b class="num">¥'+fmtShort(latest)+'</b></div>'+
      '<div class="home-metric"><span>区间峰值</span><b class="num">¥'+fmtShort(peak)+'</b></div>'+
      '<div class="home-metric"><span>最大回撤</span><b class="'+cls(maxDd)+'">'+fmt(maxDd,2)+'%</b></div>'+
      '<div class="home-metric"><span>累计收益</span><b class="'+cls(ret)+'">'+pct(ret)+'</b></div>';
  }
  if(pts.length<2){
    host.innerHTML='<div class="curve-empty"><b>资产曲线待生成</b><small>按交易日日切记录绘制，至少需要 2 天；当前已有 '+pts.length+' 天记录。</small></div>';
    return;
  }
  var allZero=pts.every(function(p){return Math.abs(Number(p.y||0))<0.000001;});
  if(allZero){
    host.innerHTML='<div class="curve-empty"><b>账户尚未注资</b><small>完成注资并产生交易日记录后，这里会绘制资产曲线、峰值与最大回撤。</small></div>';
    return;
  }
  lineChart(host,pts,{height:230,color:'#37e2ff',prefix:'¥'});
}

/* ==================== 环形图 / 仪表盘 ==================== */
function donutChart(host,segs,opt){
  if(!host) return;
  opt=opt||{};
  var size=opt.size||120, stroke=opt.stroke||12;
  var r=(size-stroke)/2, c=2*Math.PI*r, total=0;
  segs.forEach(function(s){ total+=Math.max(0,Number(s.value||0)); });
  var fmtVal=opt.money?fmtShort:function(v){return fmt(v,0)};
  var allTip='<b>'+logEsc(opt.title||opt.sub||'占比')+'</b>';
  segs.forEach(function(s){
    var v=Math.max(0,Number(s.value||0));
    if(total>0) allTip+='<br>'+logEsc(s.label||'--')+'：'+fmtVal(v)+'（'+(v/total*100).toFixed(1)+'%）';
  });
  var h='<svg width="100%" height="'+size+'" viewBox="0 0 '+size+' '+size+'" style="display:block;overflow:visible" data-chart-tip="'+logEsc(allTip)+'">'+
    '<circle cx="'+size/2+'" cy="'+size/2+'" r="'+r+'" fill="none" stroke="rgba(255,255,255,.07)" stroke-width="'+stroke+'"/>';
  if(total>0){
    var off=0;
    segs.forEach(function(s){
      var v=Math.max(0,Number(s.value||0)); if(v<=0) return;
      var len=c*v/total;
      var tip='<b>'+logEsc(s.label||'--')+'</b><br>数值：'+fmtVal(v)+'<br>占比：'+(v/total*100).toFixed(1)+'%';
      h+='<circle cx="'+size/2+'" cy="'+size/2+'" r="'+r+'" fill="none" stroke="'+(s.color||'#37e2ff')+'" stroke-width="'+stroke+'" stroke-dasharray="'+len.toFixed(2)+' '+c.toFixed(2)+'" stroke-dashoffset="'+(-off).toFixed(2)+'" transform="rotate(-90 '+size/2+' '+size/2+')" stroke-linecap="round" style="pointer-events:stroke;cursor:pointer" data-chart-tip="'+logEsc(tip)+'"/>';
      off+=len;
    });
  }
  h+='<text x="'+(size/2)+'" y="'+(size/2-2)+'" text-anchor="middle" fill="#dcecff" font-size="'+(size>120?14:12)+'" font-weight="700">'+logEsc(opt.center||'--')+'</text>'+
    '<text x="'+(size/2)+'" y="'+(size/2+13)+'" text-anchor="middle" fill="rgba(125,140,168,.9)" font-size="9">'+logEsc(opt.sub||'')+'</text></svg>';
  host.innerHTML=h;
}

function gaugeChart(host,score,color,label){
  if(!host) return;
  var W=148,H=72,cx=74,cy=60,r=50;
  var v=Math.max(0,Math.min(100,Number(score)||0));
  var len=Math.PI*r*v/100;
  var track='<path d="M '+(cx-r)+' '+cy+' A '+r+' '+r+' 0 0 1 '+(cx+r)+' '+cy+'" fill="none" stroke="rgba(255,255,255,.08)" stroke-width="7" stroke-linecap="round"/>';
  var fill='<path d="M '+(cx-r)+' '+cy+' A '+r+' '+r+' 0 0 1 '+(cx+r)+' '+cy+'" fill="none" stroke="'+(color||'var(--cyan)')+'" stroke-width="7" stroke-linecap="round" stroke-dasharray="'+len.toFixed(2)+' '+(Math.PI*r).toFixed(2)+'"/>';
  var tip='<b>市场温度：'+fmt(v,0)+' 分</b>'+(label?('<br>状态：'+logEsc(label)):'');
  host.innerHTML='<svg width="100%" height="'+H+'" viewBox="0 0 '+W+' '+H+'" style="display:block;overflow:visible;cursor:pointer" data-chart-tip="'+logEsc(tip)+'">'+
    track+fill+
  '<text x="'+cx+'" y="'+(cy-12)+'" text-anchor="middle" fill="#dcecff" font-size="19" font-weight="800">'+fmt(v,0)+'</text>'+
    '<text x="'+cx+'" y="'+(cy-1)+'" text-anchor="middle" fill="rgba(125,140,168,.9)" font-size="9">SCORE</text>'+
  '<text x="'+(cx-r)+'" y="'+(cy+12)+'" text-anchor="middle" fill="rgba(125,140,168,.65)" font-size="9">0</text>'+
  '<text x="'+(cx+r)+'" y="'+(cy+12)+'" text-anchor="middle" fill="rgba(125,140,168,.65)" font-size="9">100</text>'+
    '</svg>';
}

/* ==================== 通用折线图 ==================== */
function lineChart(host, pts, opt){
  opt = opt || {};
  var W = host.clientWidth || 600, H = opt.height || 180;
  var padL = 46, padR = 12, padT = 14, padB = 24;
  var ys = pts.map(function(p){ return Number(p.y)||0; });
  var mn = Math.min.apply(null, ys), mx = Math.max.apply(null, ys);
  if(mx === mn){ mx += 1; mn -= 1; }
  var span = (mx - mn) * 0.12; mn -= span; mx += span;
  var iw = W - padL - padR, ih = H - padT - padB;
  var X = function(i){ return padL + (pts.length===1?iw/2:i/(pts.length-1)*iw); };
  var Y = function(v){ return padT + (1 - (v-mn)/(mx-mn)) * ih; };
  var line = '', area = '', i;
  for(i=0;i<pts.length;i++){
    line += (i===0?'M':'L') + X(i).toFixed(1) + ' ' + Y(ys[i]).toFixed(1);
  }
  area = line + 'L' + X(pts.length-1) + ' ' + (H-padB) + 'L' + X(0) + ' ' + (H-padB) + 'Z';
  var gid = 'lg' + Math.random().toString(36).slice(2,7);
  var hid = 'lh' + Math.random().toString(36).slice(2,7);
  var color = opt.color || '#37e2ff';
  var svg = '<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" style="display:block">' +
    '<defs><linearGradient id="' + gid + '" x1="0" y1="0" x2="0" y2="1">' +
    '<stop offset="0" stop-color="' + color + '" stop-opacity=".24"/>' +
    '<stop offset="1" stop-color="' + color + '" stop-opacity="0"/></linearGradient></defs>';
  for(i=0;i<=3;i++){
    var gy = padT + ih/3*i;
    svg += '<line x1="' + padL + '" y1="' + gy + '" x2="' + (W-padR) + '" y2="' + gy + '" stroke="rgba(86,140,210,.12)" stroke-dasharray="3 4"/>' +
      '<text x="' + (padL-6) + '" y="' + (gy+3) + '" text-anchor="end" fill="rgba(125,140,168,.75)" font-size="9">' + fmtShort(mx-(mx-mn)/3*i) + '</text>';
  }
  svg += '<path d="' + area + '" fill="url(#' + gid + ')"/>';
  svg += '<path d="' + line + '" fill="none" stroke="' + color + '" stroke-width="1.8" stroke-linejoin="round"/>';
  svg += '<circle cx="' + X(pts.length-1).toFixed(1) + '" cy="' + Y(ys[ys.length-1]).toFixed(1) + '" r="3.2" fill="' + color + '" stroke="#04121c" stroke-width="1.4"/>';
  if(opt.axis !== false){
    var x0=String(pts[0].x||'').slice(5), x1=String(pts[pts.length-1].x||'').slice(5);
    svg += '<text x="' + padL + '" y="' + (H-7) + '" text-anchor="start" fill="rgba(125,140,168,.65)" font-size="8">' + x0 + '</text>' +
      '<text x="' + (W-padR) + '" y="' + (H-7) + '" text-anchor="end" fill="rgba(125,140,168,.65)" font-size="8">' + x1 + '</text>';
  }
  svg += '<g id="' + hid + '" style="display:none"><line y1="' + padT + '" y2="' + (H-padB) + '" stroke="rgba(55,226,255,.45)" stroke-dasharray="3 3"/>' +
    '<circle r="3.5" fill="' + color + '" stroke="#04121c" stroke-width="1.5"/></g>';
  svg += '</svg>';
  host.innerHTML = svg;
  var svgEl = host.querySelector('svg'), hg = host.querySelector('#' + hid);
  var vline = hg.querySelector('line'), dot = hg.querySelector('circle');
  host.onmousemove = function(e){
    var r = svgEl.getBoundingClientRect();
    var x = (e.clientX - r.left) / r.width * W;
    var idx = Math.round((x - padL) / (iw || 1) * (pts.length-1));
    idx = Math.max(0, Math.min(pts.length-1, idx));
    var px = X(idx), py = Y(ys[idx]);
    hg.style.display = '';
    vline.setAttribute('x1', px); vline.setAttribute('x2', px);
    dot.setAttribute('cx', px); dot.setAttribute('cy', py);
    var txt = '<b>' + (opt.prefix||'') + fmt(ys[idx], 0) + '</b><br><span class="tv-sub">' + pts[idx].x + '</span>';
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
  $('marketTable').innerHTML = h || '<tr><td colspan="7"><div class="empty"><b>自选股为空</b><span>点击右上角「添加自选」，或用股票查询选择标的。</span></div></td></tr>';
  $('marketStamp').innerText = '更新 ' + new Date().toLocaleTimeString('zh-CN');
}

function openWatchlistModal(){
  openModal('<h4><span class="dot"></span>添加自选股<button class="modal-close" onclick="closeModal()">×</button></h4>' +
    '<div class="modal-body"><label>股票代码<input class="input" id="wlCode" placeholder="如 600036 / sz000001" autocomplete="off" data-stock-suggest="pick"></label>' +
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
  var hint = $('watchHint');
  if(hint) hint.innerText = (S.watchlist || []).length + ' 只 · 与上方 AI 机会榜独立';
  var keep = host.scrollLeft;
  host.innerHTML = h || '<div class="hint">自选股为空，请在行情页添加</div>';
  host.scrollLeft = keep;
}

/* ==================== AI 机会榜 ==================== */
async function loadAIOpportunities(force){
  if(S.aiOppLoading) return;
  S.aiOppLoading = true;
  var btn = $('oppRefresh');
  if(btn) btn.disabled = true;
  try{
    var d = await api('/api/ai/opportunities' + (force ? '?refresh=1' : ''), {background:true, timeoutMs:120000});
    S.aiOpp = d || null;
    S.aiOppMeta = (d && d.meta) || null;
    renderAIOpportunities();
    try{ renderHomeOpps(); }catch(e){}
    if(force) toast('AI 机会榜已刷新');
  }catch(e){
    S.aiOpp = null; S.aiOppMeta = null;
    renderAIOpportunities();
    try{ renderHomeOpps(); }catch(e){}
    if(force) toast('机会榜刷新失败：' + e.message, true);
  }finally{
    S.aiOppLoading = false;
    if(btn) btn.disabled = false;
  }
}

function setOppTab(tab){
  S.aiOppTab = tab || 'all';
  renderAIOpportunities();
}

function oppItems(){
  var d = S.aiOpp || {};
  var items = d.picks && d.picks.length ? d.picks : (d.candidates || []);
  if(S.aiOppTab !== 'all'){
    items = items.filter(function(x){ return x.category === S.aiOppTab; });
  }
  return items;
}

function renderAIOpportunities(){
  var strip = $('oppStrip');
  if(!strip) return;
  var meta = S.aiOppMeta || {};
  var d = S.aiOpp || {};
  var total = d.universe || 0, eligible = d.eligible || 0;
  var mode = meta.llm_ready ? 'AI 深析' : '量化初筛';
  var upd = d.as_of ? clockHM(d.as_of) : '--';
  var txt = '全市场 ' + total + ' 只 · 可交易 ' + eligible + ' 只 · ' + mode + ' · ' + upd;
  if(meta.llm_model) txt += ' · ' + meta.llm_model;
  if(d.llm_error) txt += ' · 已回退量化';
  $('oppMeta').innerText = txt;
  $('oppMeta').title = (d.llm_error || '') + (d.analysis === 'llm' ? '' : '（未启用大模型时只展示量化候选）');

  var tabs = document.querySelectorAll('.opp-tab');
  for(var i=0;i<tabs.length;i++) tabs[i].classList.toggle('on', tabs[i].getAttribute('data-opp') === S.aiOppTab);

  var items = oppItems();
  if(!items.length){
    strip.innerHTML = '<div class="opp-empty">当前分类暂无可交易机会；全市场扫描每 30 秒更新。</div>';
    return;
  }
  var h = '';
  items.slice(0, 12).forEach(function(x){
    var cat = {core:'优选', growth:'预期收益', watch:'观察'}[x.category] || '观察';
    var horizon = x.horizon || '--';
    var exp = (x.expected_low !== undefined && x.expected_high !== undefined)
      ? ('预期 +' + fmt(x.expected_low,1) + '%~+' + fmt(x.expected_high,1) + '%')
      : '';
    var tip = (x.thesis || '') + '\n' + (x.risks ? '风险：' + x.risks : '') + (exp ? '\n' + exp : '');
    h += '<div class="opp-card' + (S.code===x.code?' on':'') + '" onclick="pickOppStock(\'' + logEsc(x.code) + '\')" title="' + logEsc(tip) + '">' +
      '<div class="ot"><span class="on-name">' + logEsc(x.name || x.code) + '</span><span class="on-code">' + logEsc(x.code6 || x.code) + '</span>' +
      '<span class="os">' + fmt(x.score,0) + '</span></div>' +
      '<div class="op"><b class="num">' + fmt(x.price,2) + '</b><span class="' + cls(x.pct) + '">' + pct(x.pct) + '</span></div>' +
      '<div class="or">' + logEsc((exp ? exp + ' · ' : '') + (x.thesis || '')) + '</div>' +
      '<div class="of"><span class="opp-tag">' + logEsc(horizon) + '</span><span class="cat">' + cat + '</span></div></div>';
  });
  strip.innerHTML = h;
}

function pickOppStock(code){
  var d = S.aiOpp || {};
  var items = (d.picks || []).concat(d.candidates || []);
  for(var i=0;i<items.length;i++){
    if(items[i].code === code){
      if(!S.quotes[code]){
        S.quotes[code] = {code:code, name:items[i].name, price:items[i].price,
          change_pct:items[i].pct, change:items[i].change,
          open:items[i].open, high:items[i].high, low:items[i].low,
          prev_close:items[i].prev_close, amount:items[i].amount};
      }else if(!S.quotes[code].name && items[i].name){
        S.quotes[code].name = items[i].name;
      }
      if(items[i].name){ S.stockNames = S.stockNames || {}; S.stockNames[code] = items[i].name; }
      break;
    }
  }
  pickStock(code);
}

// instrumentOf 与后端 pkg/instrument 保持一致的品种识别：返回 {kind,label,lot,unit,tick}
function instrumentOf(code){
  code = String(code || '').toLowerCase().replace(/\.(sh|sz|bj)$/, '');
  var b = code.replace(/^(sh|sz|bj)/, '');
  if(b.length !== 6 && /^\d{6}$/.test(code)) b = code;
  if(b.length === 6 && !/^(sh|sz|bj)/.test(code)){
    var c0 = b.charAt(0);
    code = (c0 === '6' || c0 === '9' || c0 === '5' ? 'sh' : (c0 === '4' || c0 === '8' ? 'bj' : 'sz')) + b;
  }
  if(/^(sh11(0|1|3|8)|sz12(3|5|6|7|8))/.test(code)) return {kind:'cb',label:'可转债',lot:10,unit:'张',tick:0.001,t0:true};
  if(/^sh(51|56|58)/.test(code) || /^sz159/.test(code)){
    var et0 = /^sh51(1|3|8)/.test(code) || /^(sz159001|sz159003|sz159005|sz159926|sz159934|sz159937|sz159920|sz159941|sz159866|sz159742)$/.test(code);
    return {kind:'etf',label:'ETF',lot:100,unit:'份',tick:0.001,t0:et0};
  }
  if(/^sh50/.test(code) || /^sz16/.test(code)) return {kind:'lof',label:'LOF',lot:100,unit:'份',tick:0.001,t0:false};
  return {kind:'stock',label:'股票',lot:100,unit:'股',tick:0.01,t0:false};
}
function tradeBoardKey(code){
  var ins = instrumentOf(code);
  if(ins.kind === 'etf' || ins.kind === 'lof') return 'etf';
  if(ins.kind === 'cb') return 'cb';
  code = String(code || '');
  if(/^sh68/.test(code)) return 'star';
  if(/^sz30/.test(code)) return 'gem';
  if(/^bj/.test(code)) return 'bse';
  return 'main';
}
function tradeBoardLabel(code){
  return {star:'科创板', gem:'创业板', bse:'北交所', main:'主板', etf:'ETF / LOF', cb:'可转债'}[tradeBoardKey(code)] || 'A股';
}
function tradeFullCode(raw){
  raw = String(raw || '').toLowerCase().trim();
  if(/^(sh|sz|bj)\d{6}$/.test(raw)) return raw;
  if(/^\d{6}$/.test(raw)){
    if(raw.charAt(0) === '6' || raw.charAt(0) === '9' || raw.charAt(0) === '5') return 'sh' + raw;
    if(raw.charAt(0) === '4' || raw.charAt(0) === '8') return 'bj' + raw;
    return 'sz' + raw;
  }
  return '';
}
function tradeStockCanTrade(code, q){
  if(!code) return false;
  q = q || {};
  if(q.is_halt) return false;
  var scope = S.elig && S.elig.scope;
  if(!scope) return true;
  var boards = scope.boards || {};
  var key = tradeBoardKey(code);
  if(boards[key] !== true) return false;
  if(q.is_st && scope.allow_st === false) return false;
  return true;
}
function tradeQuoteFromItem(it){
  it = it || {};
  return {
    code: tradeFullCode(it.code || it.code6), name: it.name || '', price: it.price,
    change_pct: it.pct, change: it.change, open: it.open, high: it.high, low: it.low,
    prev_close: it.prev_close, amount: it.amount, volume: it.volume,
    board: it.board || tradeBoardLabel(it.code || it.code6),
    is_st: !!it.is_st, is_halt: !!it.is_halt, is_new: !!it.is_new,
    fund_flow: it.fund_flow || null, main_inflow: it.main_inflow, main_inflow_ratio: it.main_inflow_ratio
  };
}
function tssFlowHtml(f){
  if(!f) return '<span class="tsf"><i>资金流</i><em>当前数据源未提供分档资金</em></span>';
  var rows=[['主力','main'],['超大','super'],['大单','big'],['中单','mid'],['小单','small']];
  return rows.map(function(r){
    var v=Number(f[r[1]])||0;
    return '<span class="tsf"><i>'+r[0]+'</i><b class="'+cls(v)+'">'+flowMoney(v)+'</b></span>';
  }).join('');
}
function renderTradeStockCard(){
  var host = $('tradePickResult'); if(!host) return;
  var code = S.code || '';
  if(!code){
    host.className = 'tss-selected empty';
    host.innerHTML = '<span>输入并选中股票，联动下方 K 线</span>';
    return;
  }
  var q = S.quotes[code] || {};
  var can = tradeStockCanTrade(code, q);
  var state = q.is_halt ? '停牌' : (!can ? '仅查看' : (q.is_st ? 'ST' : '可交易'));
  var detail = (q.board || tradeBoardLabel(code));
  if(S.tradePickEstimate) detail += ' · 匹配 ' + S.tradePickEstimate + '%';
  detail += q.is_halt ? ' · 停牌中，仅可查看' : (can ? ' · 已同步下方 K 线' : ' · 无该板块交易资格');
  host.className = 'tss-selected';
  host.innerHTML = '<div class="tss-pick-main"><b>' + logEsc(stockKnownName(code) || code) + '</b>' +
    '<span class="tss-code">' + logEsc(code) + '</span>' +
    '<span class="tss-badge ' + (can && !q.is_st ? 'ok' : 'warn') + '">' + state + '</span>' +
    '<small>' + logEsc(detail) + '</small></div>' +
    '<div class="tss-quote"><b class="' + cls(q.change_pct || 0) + '">' + fmt(q.price, 2) + '</b>' +
    '<span class="' + cls(q.change_pct || 0) + '">' + pct(q.change_pct) + '</span></div>' +
    '<div class="tss-flow">' + tssFlowHtml(q.fund_flow) + '</div>';
}
function tradeStockPick(item){
  if(!item){ return; }
  var code = tradeFullCode(item.code || item.code6);
  if(!code){ toast('无法识别该股票代码', true); return; }
  if(typeof window.uiStockSuggestClose === 'function'){ window.uiStockSuggestClose(); }
  var q = tradeQuoteFromItem(item);
  q.code = code;
  S.quotes[code] = Object.assign(S.quotes[code] || {}, q);
  var input = $('tradeStockSearch');
  if(input) input.value = item.code6 || code.replace(/^(sh|sz|bj)/, '');
  pickStock(code);
  S.tradePickEstimate = Number(item.estimate || 0);
  renderTradeStockCard();
  tradeStockLoadDetail(code);
  toast('已切换至 ' + (item.name || code));
}
function tradeStockKeydown(e){
  if(!e || e.key !== 'Enter' || e.defaultPrevented) return;
  e.preventDefault();
  tradeStockSubmit();
}
async function tradeStockSubmit(){  var input = $('tradeStockSearch');
  var raw = input ? String(input.value || '').trim() : '';
  if(!raw){ toast('请输入股票代码、名称或拼音', true); if(input) input.focus(); return; }
  var box = $('tradeStockSearchBox');
  var btn = box ? box.querySelector('button') : null;
  var old = btn ? btn.textContent : '';
  if(btn){ btn.disabled = true; btn.textContent = '查询中…'; }
  try{
    var r = await api('/api/market/suggest?q=' + encodeURIComponent(raw) + '&limit=8&universe=all');
    var result = (r && r.result) || {};
    var items = result.items || [];
    if(!items.length){ toast('未找到匹配的 A 股：' + raw, true); return; }
    var best = items[0];
    if(result.exact || items.length === 1 || Number(best.estimate || 0) >= 90){
      tradeStockPick(best);
      return;
    }
    if(input){
      input.focus();
      try{ input.dispatchEvent(new Event('input', {bubbles:true})); }catch(e){}
    }
    toast('找到 ' + items.length + ' 个近似标的，请从候选列表选择', false);
  }catch(e){
    toast(e.message || '股票查询失败', true);
  }finally{
    if(btn){ btn.disabled = false; btn.textContent = old || '查询'; }
  }
}
async function tradeStockLoadDetail(code){
  if(!code) return;
  try{
    var d = await api('/api/market/stock?code=' + encodeURIComponent(code) + '&universe=all');
    var st = d && d.stock;
    if(!st) return;
    var q = S.quotes[code] || {};
    ['name','price','open','high','low','prev_close','amount','volume','board','is_st','is_halt','is_new','fund_flow','main_inflow','main_inflow_ratio'].forEach(function(k){
      if(st[k] !== undefined && st[k] !== null) q[k] = st[k];
    });
    if(st.pct !== undefined && st.pct !== null) q.change_pct = st.pct;
    if(st.change !== undefined && st.change !== null) q.change = st.change;
    if(q.name){ S.stockNames = S.stockNames || {}; S.stockNames[code] = q.name; }
    S.quotes[code] = q;
    if(S.code === code){
      renderTradeHeader();
      renderOrderBook();
      renderTradeStockCard();
      var kt = $('klineTitle');
      if(kt && q.name) kt.innerText = q.name + ' · ' + klinePeriodLabel(S.chartPeriod || 'minute');
    }
  }catch(e){}
}

function pickStock(code){
  S.code = code;
  S.tradePickEstimate = 0;
  var so = !!(S.elig && S.elig.scope && S.elig.scope.sell_only && S.elig.scope.sell_only[code]);
  S.tradeSellOnly = so;
  var q = S.quotes[code] || {};
  S.tradeViewOnly = !tradeStockCanTrade(code, q);
  go('trade');
  renderWatchlist();
  renderTradeStockCard();
  renderTradingGate();
  loadKline(code);
  renderTradeHeader();
  renderOrderBook();
}

function klinePeriodLabel(p){
  return {minute:'分时',day:'日K',week:'周K',month:'月K'}[p] || '分时';
}
function klineSourceName(s){
  return {tencent:'腾讯',eastmoney:'东方财富',sina:'新浪',sohu:'搜狐'}[s] || s || '--';
}
function localDateStr(dt){
  return dt.getFullYear() + '-' + String(dt.getMonth()+1).padStart(2,'0') + '-' + String(dt.getDate()).padStart(2,'0');
}
function renderKlineLegend(period){
  var el = $('chartLegend');
  if(!el) return;
  if(period === 'minute'){
    el.innerHTML = '<span><i style="background:var(--cyan,#37e2ff)"></i>价格线</span>' +
      '<span><i style="background:var(--gold)"></i>均价</span>' +
      '<span><i style="background:var(--blue)"></i>昨收</span>' +
      '<span><i style="background:var(--dim)"></i>成交量</span>' +
      '<span><i style="background:var(--up)"></i>买点</span>' +
      '<span><i style="background:var(--down)"></i>卖点</span>' +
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
  $('ordCash').innerText = '¥' + fmt(S.data ? S.data.account.cash : 0, 2);
  var hold = 0, pos = (S.data && S.data.account.positions) || [];
  pos.forEach(function(p){ if(p.code === code) hold = p.shares; });
  $('ordHold').innerText = hold + ' 股';
  renderTradeHeader();
  renderOrderBook();
  var label = klinePeriodLabel(period);
  $('klineTitle').innerText = (stockKnownName(code) || code) + ' · ' + label;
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
    if(k.name){ S.stockNames = S.stockNames || {}; if(!S.stockNames[code]) S.stockNames[code] = k.name; }
    $('klineTitle').innerText = (stockKnownName(code) || q.name || k.name || code) + ' · ' + label;
    var klineDay = '';
    if(period === 'minute'){
      klineDay = String(k.trade_date || ((k.bars || [])[0] || {}).trade_date || '').slice(0, 10).replace(/\//g, '-');
      if(!/^\d{4}-\d{2}-\d{2}$/.test(klineDay)) klineDay = localDateStr(new Date());
      k.trade_date = klineDay;
    }
    var adjust = period === 'minute' ? ((klineDay === localDateStr(new Date()) ? '今日' : klineDay.slice(5)) + ' 分时') : '前复权';
    var unit = period === 'minute' ? ' 点' : ' 根';
    $('klineMeta').innerText = adjust + ' · ' + ((k.bars || []).length) + unit;
    var lat = k.latency_ms ? (Math.round(k.latency_ms) + 'ms') : '缓存';
    var ts = k.updated_at ? new Date(k.updated_at).toLocaleTimeString('zh-CN') : new Date().toLocaleTimeString('zh-CN');
    var hintTxt = '数据源 ' + klineSourceName(k.source) + ' · ' + lat + ' · ' + ts;
    if(period === 'minute'){
      var trs = k.trades || [];
      var hasToday = trs.some(function(t){ return String((t && t.time) || '').slice(0,10).replace(/\//g,'-') === klineDay; });
      if(!hasToday) hintTxt += (trs.length ? ' · 该交易日无成交，历史买卖点见日K/周K/月K' : ' · 该交易日无成交');
    }
    $('klineHint').innerText = hintTxt;
    drawKline(k.bars || [], period, k.prev_close, k.trades || []);
    renderCodeTrades(k.trades || []);
  }catch(e){
    if(seq !== S.klineSeq) return;
    if(!opts.silent){
      $('klineHost').innerHTML = '<div class="empty err"><b>K 线加载失败</b><span>' + logEsc(e.message) + ' · 可切换周期或刷新重试</span></div>';
      $('klineMeta').innerText = '加载失败 · 可刷新';
    }
    $('klineHint').innerText = 'K 线加载失败：' + e.message + ' · 可切换周期或刷新重试';
  }
}

function redrawKline(){
  if(!S.kline || !S.kline.bars || !S.kline.bars.length) return;
  var sec = $('s-trade');
  if(!sec || !sec.classList.contains('on')) return;
  var host = $('klineHost');
  if(!host || host.clientWidth < 80) return;
  drawKline(S.kline.bars, S.kline.period || S.chartPeriod, S.kline.prev_close || 0, S.kline.trades || []);
}

function drawKline(bars, period, prevClose, trades){
  if(period === 'minute') return drawMinuteChart(bars, prevClose || 0, trades || []);
  return drawCandleChart(bars, period || 'day', trades || []);
}

// minuteTradeMarkers 把分时图所属交易日的成交映射到分钟柱索引（按 HH:MM 就近吸附）。
// 只标注与分时数据同一交易日的成交：今天的分时图绝不回退标注昨天/历史买卖点，历史成交请在日K/周K/月K查看。
function minuteTradeMarkers(bars, trades){
  var out = [];
  if(!bars || !bars.length || !trades || !trades.length) return out;
  var chartDay = '';
  for(var bi = 0; bi < bars.length; bi++){
    var bd = String((bars[bi] && bars[bi].trade_date) || '').slice(0, 10).replace(/\//g, '-');
    if(/^\d{4}-\d{2}-\d{2}$/.test(bd)){ chartDay = bd; break; }
  }
  if(!chartDay) chartDay = localDateStr(new Date());
  var mins = bars.map(function(b){
    var s = String(b.date || '').slice(-5), p = s.split(':');
    return (parseInt(p[0], 10) || 0) * 60 + (parseInt(p[1], 10) || 0);
  });
  trades.forEach(function(t){
    if(!t || !t.time) return;
    var ts = String(t.time);
    var d = ts.length >= 16 ? ts.slice(0, 10).replace(/\//g, '-') : '';
    if(d !== chartDay) return; // 非本交易日成交不画到当前分时图上
    var hm = ts.length >= 16 ? ts.slice(11, 16) : ts.slice(0, 5);
    var p = hm.split(':');
    if(p.length < 2) return;
    var tm = (parseInt(p[0], 10) || 0) * 60 + (parseInt(p[1], 10) || 0);
    var best = 0, bestD = Infinity;
    for(var i = 0; i < mins.length; i++){
      var dd = Math.abs(mins[i] - tm);
      if(dd < bestD){ bestD = dd; best = i; }
    }
    if(bestD > 90) return; // 距当前分时区间超过 90 分钟不标注
    out.push({ idx: best, side: t.side === 'sell' ? 'sell' : 'buy', time: hm, label: hm, date: chartDay,
      price: Number(t.price) || 0, shares: Number(t.shares) || 0, pnl: Number(t.realized_pnl) || 0, reason: t.reason || '' });
  });
  return out;
}

function drawMinuteChart(bars, prevClose, trades){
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
    svg += '<line x1="' + padL + '" y1="' + gy + '" x2="' + (W-padR) + '" y2="' + gy + '" stroke="' + cDim + '" stroke-opacity=".26" stroke-dasharray="2 4"/>';
    svg += '<text x="' + (W-padR+6) + '" y="' + (gy+4) + '" fill="' + cDim + '" font-size="11">' + val.toFixed(2) + '</text>';
  }
  if(prevClose > 0 && prevClose > mn && prevClose < mx){
    var py = Y(prevClose);
    svg += '<line x1="' + padL + '" y1="' + py + '" x2="' + (W-padR) + '" y2="' + py + '" stroke="' + cBlue + '" stroke-opacity=".65" stroke-dasharray="4 4"/>';
    svg += '<text x="' + (W-padR+6) + '" y="' + (py+4) + '" fill="' + cBlue + '" font-size="11">昨收</text>';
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
    svg += '<text x="' + tx + '" y="' + (H-4) + '" text-anchor="' + anchor + '" fill="' + cDim + '" font-size="11">' + label + '</text>';
  });
  // 买卖点标注：竖向虚线定位到分钟，锚点落在成交价，标签显示方向与时间并自动避让重叠
  var marks = minuteTradeMarkers(bars, trades);
  var marksByBar = {};
  var placed = [];
  var paneTop = padT + 2, paneBottom = padT + priceH - 2;
  marks.forEach(function(m){
    var px = X(m.idx);
    var py = Y(m.price > 0 ? m.price : bars[m.idx].close);
    if(py < paneTop) py = paneTop;
    if(py > paneBottom) py = paneBottom;
    var col = m.side === 'sell' ? cDown : cUp;
    var head = (m.side === 'sell' ? '卖 ' : '买 ') + m.label;
    var priceShown = m.price > 0 ? m.price : bars[m.idx].close;
    var priceTxt = priceShown.toFixed(2);
    var txt = head + ' · ' + priceTxt;
    var lw = Math.max(108, Math.round(head.length * 7.8 + priceTxt.length * 7.6 + 26)), lh = 25;
    var cx = Math.max(padL + lw/2, Math.min(W - padR - lw/2, px));
    var cands = [], row;
    for(row = 0; row < 4; row++){
      cands.push(py - 14 - lh - row * (lh + 6));
      cands.push(py + 14 + row * (lh + 6));
    }
    var ly = cands[0], okPos = false;
    for(var ci = 0; ci < cands.length; ci++){
      var cy = cands[ci];
      if(cy < paneTop || cy + lh > paneBottom) continue;
      var clash = false;
      for(var pi = 0; pi < placed.length; pi++){
        var r = placed[pi];
        if(!(cx + lw/2 < r.x || cx - lw/2 > r.x + r.w || cy + lh < r.y || cy > r.y + r.h)){ clash = true; break; }
      }
      if(!clash){ ly = cy; okPos = true; break; }
    }
    if(!okPos){ ly = Math.max(paneTop, Math.min(paneBottom - lh, py - 14 - lh)); }
    placed.push({ x: cx - lw/2, y: ly, w: lw, h: lh });
    var lyEdge = ly > py ? ly : ly + lh;
    svg += '<g class="m-mark m-' + m.side + '" style="filter:drop-shadow(0 2px 5px rgba(0,0,0,.65))">' +
      '<line x1="' + px.toFixed(1) + '" y1="' + padT + '" x2="' + px.toFixed(1) + '" y2="' + (padT+priceH) + '" stroke="' + col + '" stroke-opacity=".5" stroke-width="1.5" stroke-dasharray="4 3"/>' +
      '<line x1="' + px.toFixed(1) + '" y1="' + py.toFixed(1) + '" x2="' + px.toFixed(1) + '" y2="' + lyEdge.toFixed(1) + '" stroke="' + col + '" stroke-width="2" stroke-opacity="1"/>' +
      '<circle cx="' + px.toFixed(1) + '" cy="' + py.toFixed(1) + '" r="10" fill="' + col + '" fill-opacity=".24"/>' +
      '<circle cx="' + px.toFixed(1) + '" cy="' + py.toFixed(1) + '" r="5.5" fill="' + col + '" stroke="#ffffff" stroke-width="2"/>' +
      '<rect x="' + (cx - lw/2).toFixed(1) + '" y="' + ly.toFixed(1) + '" width="' + lw + '" height="' + lh + '" rx="6" fill="#08111f" fill-opacity=".97" stroke="' + col + '" stroke-width="2"/>' +
      '<text x="' + cx.toFixed(1) + '" y="' + (ly + 17).toFixed(1) + '" text-anchor="middle" font-size="12" font-weight="800" fill="' + col + '">' + head + ' · <tspan fill="#ffffff">' + priceTxt + '</tspan></text>' +
      '</g>';
    if(!marksByBar[m.idx]) marksByBar[m.idx] = [];
    marksByBar[m.idx].push(m);
  });
  svg += '<g id="kx" style="display:none">' +
    '<line id="kxv" y1="' + padT + '" y2="' + (H-padB) + '" stroke="' + cBlue + '" stroke-opacity=".55" stroke-dasharray="3 3"/>' +
    '<line id="kxh" x1="' + padL + '" x2="' + (W-padR) + '" stroke="' + cBlue + '" stroke-opacity=".35" stroke-dasharray="3 3"/>' +
    '<circle id="kxd" r="3" fill="' + cGold + '" stroke="' + cGold + '" stroke-width="1.5"/>' +
    '<rect id="kxlabel" x="0" y="0" width="56" height="16" rx="3" fill="' + cDim + '" stroke="' + cGold + '" style="display:none"/>' +
    '<text id="kxt" font-size="9" style="display:none;fill:var(--text,#fff)"></text></g>';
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
    var ms = marksByBar[idx];
    if(ms && ms.length){
      ms.forEach(function(m){
        var col = m.side === 'sell' ? cDown : cUp;
        var extra = (m.side === 'sell' && m.pnl !== 0) ? (' · 盈亏 <span class="' + cls(m.pnl) + '">' + (m.pnl > 0 ? '+' : '') + fmt(m.pnl, 2) + '</span>') : '';
        html += '<br><span style="color:' + col + ';font-weight:700">' + (m.side === 'sell' ? '卖点 ' : '买点 ') + m.label + '</span> ' +
          fmt(m.price, 2) + ' × ' + m.shares + '股' + extra;
      });
    }
    tipShow(html, e.clientX, e.clientY);
  };
  host.onmouseleave = function(){ g.style.display='none'; lb.style.display='none'; lt.style.display='none'; tipHide(); };
}

// candleTradeMarkers 把历史成交映射到日K/周K/月K柱索引：
// 交易日落在哪根 K 线区间内就吸附到哪根柱（取首根日期 >= 交易日的柱，适配周/月线以周末或月末日期作为柱日期）。
function candleTradeMarkers(bars, period, trades){
  var out = [];
  if(!bars || !bars.length || !trades || !trades.length) return out;
  var dates = bars.map(function(b){ return String(b.date || '').slice(0, 10); });
  var first = dates[0], last = dates[dates.length - 1];
  var tol = period === 'month' ? 45 : 14;
  trades.forEach(function(t){
    if(!t || !t.time) return;
    var ts = String(t.time), d = ts.slice(0, 10).replace(/\//g, '-');
    if(!/^\d{4}-\d{2}-\d{2}$/.test(d) || d > last) return;
    var idx = -1, i;
    if(period === 'day'){
      // 日K必须精确命中成交当天的柱子，避免历史成交被吸附到相邻交易日
      for(i = 0; i < dates.length; i++){
        if(dates[i] === d){ idx = i; break; }
      }
      if(idx < 0) return;
    }else{
      // 周K/月K：取首根日期 >= 成交日的柱子，适配以周末/月末日期作为柱日期的聚合K线
      for(i = 0; i < dates.length; i++){
        if(dates[i] >= d){ idx = i; break; }
      }
      if(idx < 0) return;
      var spanDays = (new Date(dates[idx]) - new Date(d)) / 86400000;
      if(spanDays > tol) return;
      if(idx === 0 && d < first){
        var preDays = (new Date(first) - new Date(d)) / 86400000;
        if(preDays > (period === 'month' ? 40 : 10)) return;
      }
    }
    out.push({ idx: idx, side: t.side === 'sell' ? 'sell' : 'buy', time: ts.slice(11, 16) || '--', date: d,
      price: Number(t.price) || 0, shares: Number(t.shares) || 0, pnl: Number(t.realized_pnl) || 0 });
  });
  out.sort(function(a, b){ return a.idx - b.idx || (a.time < b.time ? -1 : 1); });
  return out;
}

function drawCandleChart(bars, period, trades){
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
    svg += '<line x1="' + padL + '" y1="' + gy + '" x2="' + (W-padR) + '" y2="' + gy + '" stroke="' + cDim + '" stroke-opacity=".26" stroke-dasharray="2 4"/>';
    svg += '<text x="' + (W-padR+6) + '" y="' + (gy+4) + '" fill="' + cDim + '" font-size="11">' + val.toFixed(2) + '</text>';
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
  // 日K/周K/月K 买卖点标注：竖向虚线定位到交易时段，圆点锚定成交价，标签展示方向+时间(+日期)+价格
  var marks = candleTradeMarkers(bars, period, trades || []);
  var marksByBar = {}, placed = [], paneTop = padT + 2, paneBottom = padT + priceH - 2;
  marks.forEach(function(m){
    var px = X(m.idx);
    var anchorPrice = m.price > 0 ? m.price : bars[m.idx].close;
    var py = Y(anchorPrice);
    if(py < paneTop) py = paneTop;
    if(py > paneBottom) py = paneBottom;
    var col = m.side === 'sell' ? cDown : cUp;
    var head = (m.side === 'sell' ? '卖 ' : '买 ') + m.date.slice(5) + ' ' + m.time;
    var priceTxt = anchorPrice.toFixed(2);
    var lw = Math.max(118, Math.round(head.length * 7.2 + priceTxt.length * 7.6 + 26)), lh = 25;
    var cx = Math.max(padL + lw/2, Math.min(W - padR - lw/2, px));
    var cands = [], row;
    for(row = 0; row < 6; row++){
      cands.push(py - 14 - lh - row * (lh + 6));
      cands.push(py + 14 + row * (lh + 6));
    }
    var ly = cands[0], okPos = false;
    for(var ci = 0; ci < cands.length; ci++){
      var cy = cands[ci];
      if(cy < paneTop || cy + lh > paneBottom) continue;
      var clash = false;
      for(var pi = 0; pi < placed.length; pi++){
        var r = placed[pi];
        if(!(cx + lw/2 < r.x + 2 || cx - lw/2 > r.x + r.w - 2 || cy + lh < r.y + 2 || cy > r.y + r.h - 2)){ clash = true; break; }
      }
      if(!clash){ ly = cy; okPos = true; break; }
    }
    if(!okPos){ ly = Math.max(paneTop, Math.min(paneBottom - lh, py - 14 - lh)); }
    placed.push({ x: cx - lw/2, y: ly, w: lw, h: lh });
    var lyEdge = ly > py ? ly : ly + lh;
    svg += '<g class="m-mark m-' + m.side + '" style="filter:drop-shadow(0 2px 5px rgba(0,0,0,.65))">' +
      '<line x1="' + px.toFixed(1) + '" y1="' + paneTop + '" x2="' + px.toFixed(1) + '" y2="' + paneBottom + '" stroke="' + col + '" stroke-opacity=".5" stroke-width="1.5" stroke-dasharray="4 3"/>' +
      '<line x1="' + px.toFixed(1) + '" y1="' + py.toFixed(1) + '" x2="' + px.toFixed(1) + '" y2="' + lyEdge.toFixed(1) + '" stroke="' + col + '" stroke-width="2" stroke-opacity="1"/>' +
      '<circle cx="' + px.toFixed(1) + '" cy="' + py.toFixed(1) + '" r="10" fill="' + col + '" fill-opacity=".24"/>' +
      '<circle cx="' + px.toFixed(1) + '" cy="' + py.toFixed(1) + '" r="5.5" fill="' + col + '" stroke="#ffffff" stroke-width="2"/>' +
      '<rect x="' + (cx - lw/2).toFixed(1) + '" y="' + ly.toFixed(1) + '" width="' + lw + '" height="' + lh + '" rx="6" fill="#08111f" fill-opacity=".97" stroke="' + col + '" stroke-width="2"/>' +
      '<text x="' + cx.toFixed(1) + '" y="' + (ly + 17).toFixed(1) + '" text-anchor="middle" font-size="12" font-weight="800" fill="' + col + '">' + head + ' · <tspan fill="#ffffff">' + priceTxt + '</tspan></text>' +
      '</g>';
    if(!marksByBar[m.idx]) marksByBar[m.idx] = [];
    marksByBar[m.idx].push(m);
  });
  svg += '<line x1="' + padL + '" y1="' + (padT+priceH+gap) + '" x2="' + (W-padR) + '" y2="' + (padT+priceH+gap) + '" stroke="' + cBlue + '" stroke-opacity=".28"/>';
  // 十字线（跟随鼠标，不吸附）
  svg += '<g id="kx" style="display:none">' +
    '<line id="kxv" y1="' + padT + '" y2="' + (H-padB) + '" stroke="' + cBlue + '" stroke-opacity=".55" stroke-dasharray="3 3"/>' +
    '<line id="kxh" x1="' + padL + '" x2="' + (W-padR) + '" stroke="' + cBlue + '" stroke-opacity=".35" stroke-dasharray="3 3"/>' +
    '<circle id="kxd" r="3" fill="' + cGold + '" stroke="' + cGold + '" stroke-width="1.5"/>' +
    '<rect id="kxlabel" x="0" y="0" width="56" height="16" rx="3" fill="' + cDim + '" stroke="' + cGold + '" style="display:none"/>' +
    '<text id="kxt" font-size="9" style="display:none;fill:var(--text,#fff)"></text></g>';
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
    var ms = marksByBar[idx];
    if(ms && ms.length){
      ms.forEach(function(m){
        var mc = m.side === 'sell' ? cDown : cUp;
        var extra = (m.side === 'sell' && m.pnl !== 0) ? (' · 盈亏 <span class="' + cls(m.pnl) + '">' + (m.pnl > 0 ? '+' : '') + fmt(m.pnl, 2) + '</span>') : '';
        html += '<br><span style="color:' + mc + ';font-weight:700">' + (m.side === 'sell' ? '卖点 ' : '买点 ') + m.date.slice(5) + ' ' + m.time + '</span> ' +
          fmt(m.price, 2) + ' × ' + m.shares + '股' + extra;
      });
    }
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
  $('tradeHistory').innerHTML = h || uiEmptyRow(7, '暂无成交', 'AI 决策执行后会在这里留下成交记录。');
}

function renderTradePanel(){
  renderAIOpportunities();
  renderWatchlist();
  renderTradeStockCard();
  renderTradingGate();
  renderTradeHeader();
  renderTradePositions();
  renderTradeNews();
  renderTradeAchievements();
  renderOrderBook();
  renderTradeAI();
}

function currentQuote(){ return (S.quotes && S.code && S.quotes[S.code]) || {}; }

// stockKnownName 从行情、自选、持仓、机会榜、决策与已缓存名称中解析股票中文名；未知返回空串。
function stockKnownName(code){
  if(!code) return '';
  if(S.stockNames && S.stockNames[code]) return S.stockNames[code];
  var q = S.quotes && S.quotes[code];
  if(q && q.name) return q.name;
  var arr, i;
  arr = S.watchlist || [];
  for(i = 0; i < arr.length; i++){ if(arr[i] && arr[i].code === code && arr[i].name) return arr[i].name; }
  arr = (S.data && S.data.account && S.data.account.positions) || [];
  for(i = 0; i < arr.length; i++){ if(arr[i] && arr[i].code === code && arr[i].name) return arr[i].name; }
  var op = S.aiOpp || {};
  arr = (op.picks || []).concat(op.candidates || []);
  for(i = 0; i < arr.length; i++){ if(arr[i] && arr[i].code === code && arr[i].name) return arr[i].name; }
  arr = ((S.aiData && S.aiData.auto && S.aiData.auto.decisions) || []).concat((S.aiData && S.aiData.advise && S.aiData.advise.decisions) || []).concat(S.lastDecisions || []);
  for(i = 0; i < arr.length; i++){ if(arr[i] && (arr[i].code === code || arr[i].symbol === code) && arr[i].name) return arr[i].name; }
  arr = S.advices || [];
  for(i = 0; i < arr.length; i++){ if(arr[i] && arr[i].code === code && arr[i].name) return arr[i].name; }
  arr = S.rankRows || [];
  for(i = 0; i < arr.length; i++){ if(arr[i] && arr[i].code === code && arr[i].name) return arr[i].name; }
  return '';
}
// stockEnsureName 当所选标的缺少中文名时，异步拉取个股详情补齐名称（同标的一分钟内不重复请求）。
function stockEnsureName(code){
  if(!code || stockKnownName(code)) return;
  S.nameReq = S.nameReq || {};
  var now = Date.now();
  if(S.nameReq[code] && now - S.nameReq[code] < 60000) return;
  S.nameReq[code] = now;
  try{ tradeStockLoadDetail(code); }catch(e){}
}

function renderTradeHeader(){
  var q = currentQuote(), code = S.code || '';
  var nm = stockKnownName(code);
  if(nm && !q.name) q.name = nm;
  $('tradeName').innerText = nm || code || '--';
  if(code && !nm) stockEnsureName(code);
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
  renderTradeStockCard();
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
  try{ moRefreshMax(); }catch(e){}
  try{ loadTradeFlow(false); }catch(e){}
}

async function loadTradeFlow(force){
  var code = S.code || '';
  var host = $('tradeFlow');
  if(!host) return;
  if(!code){ host.innerHTML = '<div class="hint">选择股票后显示分档资金流</div>'; return; }
  var now = Date.now();
  if(!force && S.flowCode === code && S.flowData && now - (S.flowAt || 0) < 30000){
    renderTradeFlow();
    return;
  }
  if(!force && S.flowLoading && S.flowCode === code) return;
  S.flowLoading = true;
  S.flowCode = code;
  try{
    var r = await api('/api/moneyflow?code=' + encodeURIComponent(code));
    if(S.code !== code) return;
    S.flowData = r; S.flowAt = now;
    renderTradeFlow();
  }catch(e){
    if(S.code === code) host.innerHTML = '<div class="hint">资金流读取失败：' + logEsc(e.message) + '</div>';
  }finally{
    S.flowLoading = false;
  }
}

function renderTradeFlow(){
  var host = $('tradeFlow'); if(!host) return;
  var r = S.flowData || {}, f = r.flow;
  if(!r.available || !f){
    host.innerHTML = '<div class="book-flow-head"><b>资金流向</b><span>分档净额</span></div><div class="hint">' + logEsc(r.error || '当前数据源暂未返回该股票分档资金流') + '</div>';
    return;
  }
  var cells = [['main','主力','超大+大'],['super','超大单',''],['big','大单',''],['mid','中单',''],['small','小单','散户']];
  var h = '<div class="book-flow-head"><b>资金流向</b><span>' + (r.source === 'snapshot' ? '快照逐票' : (r.source === 'sina-flow' ? '新浪四档' : '单票接口')) + ' · 占成交额</span></div>';
  cells.forEach(function(c){
    var v = Number(f[c[0]]) || 0, ratio = Number(f[c[0] + '_ratio']) || 0;
    h += '<div class="book-flow-row"><i>' + c[1] + '</i><b class="' + cls(v) + '">' + flowMoney(v) + '</b><small class="' + cls(ratio) + '">' + (Number(f.amount) > 0 ? pct(ratio) : '--') + '</small></div>';
  });
  host.innerHTML = h;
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
      '<div class="pv"><span>买入</span><b>' + logEsc(p.buy_time ? String(p.buy_time).slice(5,16) : (p.buy_date || '--')) + '</b></div>' +
      '<div class="pv"><span>持仓</span><b>' + p.shares + ' 股</b></div>' +
      '<div class="pv"><span>现价</span><b>' + fmt(price, 2) + '</b></div>' +
      '<div class="pp ' + cls(profit) + '">' + (profit >= 0 ? '+' : '') + fmt(profit, 0) + ' · ' + pct(pp) + '</div></div>';
  });
  $('tradePositions').innerHTML = h || '<div class="empty"><b>暂无持仓</b><span>用上方股票查询选择标的，再交给 AI 决策执行。</span></div>';
}

function renderTradeNews(){
  var items = (S.news || []).slice(0, 4);
  var h = '';
  items.forEach(function(n){
    var t = logEsc(n.title || '');
    h += '<div class="news-mini" ' + (n.url ? ('onclick="window.open(\'' + logEsc(n.url) + '\',\'_blank\')" style="cursor:pointer"') : '') + '>' +
      '<div class="nn">' + t + '</div>' +
      '<div class="nc" style="color:var(--dim);font-size:12px">' + logEsc(n.source || '') + ' · ' + logEsc(n.time || '') + '</div></div>';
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
  var refMode = S.lastDecisionsSource === 'preopen' || !canTrade() || ds.some(function(x){ return x && x.reference_only; });
  var h = '';
  ds.slice(0, 4).forEach(function(d){
    if(refMode){
      var cond = d.ref_condition || '开盘后结合当日行情与资讯重新验证';
      h += '<div class="trade-ai-item"><div class="tai">' +
        '<span class="tag ' + (d.action === 'buy' ? 'up' : 'down') + '">' + (d.action === 'buy' ? '买观察' : '卖关注') + '</span>' +
        '<b>' + logEsc(d.name || d.code) + '</b><span>信心 ' + Math.round((d.confidence || 0.6) * 100) + '%</span></div>' +
        '<p>' + logEsc(d.reason || d.llm_reason || '') + '</p>' +
        '<p style="color:var(--muted);font-size:11px">参考条件：' + logEsc(cond) + '</p></div>';
      return;
    }
    h += '<div class="trade-ai-item"><div class="tai">' +
      '<span class="tag ' + (d.action === 'buy' ? 'up' : 'down') + '">' + (d.action === 'buy' ? '买入' : '卖出') + '</span>' +
      '<b>' + logEsc(d.name || d.code) + '</b><span>信心 ' + Math.round((d.confidence || 0.6) * 100) + '%</span></div>' +
      '<p>' + logEsc(d.reason || d.llm_reason || '') + '</p></div>';
  });
  $('tradeAiDecisions').innerHTML = h || (refMode
    ? uiEmpty('暂无下一交易日参考', '非交易时段会分析潜力买入与持仓卖出关注；开盘后结合最新行情重新决策。')
    : uiEmpty('暂无待执行决策', '点击「生成建议」，AI 的买卖计划会在这里列出。'));
}

function setTradeDock(name){
  var allowed = ['positions', 'trades', 'orders', 'news', 'achievements'];
  if(allowed.indexOf(name) < 0) name = 'positions';
  S.tradeDock = name;
  document.querySelectorAll('.dock-tabs button').forEach(function(b){ b.className = b.dataset.dock === name ? 'on' : ''; });
  document.querySelectorAll('.dock-pane').forEach(function(p){ p.className = 'dock-pane' + (p.id === 'dock-' + name ? ' on' : ''); });
  if(name === 'positions') renderTradePositions();
  if(name === 'orders') loadTradeOrders();
  if(name === 'news') renderTradeNews();
  if(name === 'achievements') renderTradeAchievements();
}

function setInspector(name){
  var allowed = ['book', 'ai'];
  if(allowed.indexOf(name) < 0) name = 'book';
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
      ? ('AI 盘前参考分析已运行 ' + p.rounds_today + ' 轮' + (p.last_at ? ' · 最近 ' + clockHM(p.last_at) : '') + '；仅提供下一交易日观察与任务参考条件，开盘后结合当日行情与资讯重新分析决策')
      : 'AI 盘前参考分析已启动，等待首轮下一交易日观察与条件参考；开盘后结合当日行情与资讯重新分析决策';
  }
  var gate = $('marketGate');
  if(gate){
    gate.className = 'market-gate' + (open ? '' : ' closed');
    gate.innerHTML = open
      ? '<b>交易中</b><span>交易日 9:30–11:30 / 13:00–15:00，AI 决策可执行</span>'
      : '<b>非交易时段</b><span>' + closedText + '</span>';
  }
  var aiGate = $('aiGate');
  if(aiGate){
    aiGate.style.display = open ? 'none' : '';
    aiGate.innerHTML = open ? '' : '<b>非交易时段</b><span>' + closedText + '</span>';
  }
  var autoRun = $('autoRunLink');
  if(autoRun){ autoRun.disabled = !open; autoRun.textContent = open ? '立即执行' : '非交易时段'; autoRun.title = open ? '立即执行一轮 AI 自主决策' : '非交易时段不可执行'; }
}

function canTrade(){ return S.tradingOpen !== false; }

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
  $('pfPos').innerHTML = posPct.toFixed(1) + '%<small style="font-size:12px;color:#7d8ca8"> / 目标 50-90%</small>';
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
      '<td class="buy-time">' + logEsc(p.buy_time ? String(p.buy_time).slice(0,16) : (p.buy_date || '--')) + '</td>' +
      '<td class="num">' + p.shares + '</td><td class="num">' + fmt(p.avg_cost,2) + '</td>' +
      '<td class="num">' + fmt(price,2) + '</td><td class="num">' + fmt(val,0) + '</td>' +
      '<td class="num ' + cls(profit) + '">' + (profit>=0?'+':'') + fmt(profit,0) + '</td>' +
      '<td><span class="chg ' + cls(pp) + '">' + pct(pp) + '</span></td>' +
      '<td><button class="btn btn-ghost mini" onclick="pickStock(\'' + p.code + '\')">' + '查看' + '</button></td></tr>';
  });
  $('posTable').innerHTML = h || uiEmptyRow(9, '暂无持仓', '在 AI 今日优选或交易页选择标的后，这里会显示成本、现价与浮动盈亏。');
  var all = (S.trades || []);
  var th = '';
  all.slice(-30).reverse().forEach(function(t){
    th += '<tr><td>' + logEsc((t.time||'').slice(5,16).replace('T',' ')) + '</td><td>' + logEsc(t.name||t.code) + '</td>' +
      '<td class="' + (t.side==='buy'?'up':'down') + '">' + (t.side==='buy'?'买':'卖') + '</td>' +
      '<td class="num">' + t.shares + '</td><td class="num">' + fmt(t.price,2) + '</td></tr>';
  });
  $('pfTrades').innerHTML = th || uiEmptyRow(5, '暂无成交', '成交后这里按时间倒序保留最近 30 笔。');
  drawDonut(acct.cash||0, mv);
}

function attrActorLabel(a){
  return ({ai_auto:'AI 自主', ai_advice:'AI 建议', human:'手工', risk_exit:'风控退出'})[a] || a || '--';
}

async function loadAttribution(){
  var rows = $('attrRows'), sum = $('attrSummary'); if(!rows) return;
  try{
    var res = await api('/api/attribution?days=30');
    var r = res.report || {};
    var t = r.totals || {};
    var pnl = Number(t.realized_pnl || 0);
    if(sum){
      sum.innerHTML =
        '<div class="card kpi ' + (pnl>=0?'up':'down') + '"><div class="k">已实现盈亏</div><div class="v num">' + (pnl>=0?'+':'') + fmt(pnl,2) + '</div></div>' +
        '<div class="card kpi gold"><div class="k">成交笔数</div><div class="v num">' + (t.trades||0) + '</div></div>' +
        '<div class="card kpi cyan"><div class="k">累计费用</div><div class="v num">¥' + fmt(t.fees||0,2) + '</div></div>' +
        '<div class="card kpi purple"><div class="k">卖出胜率</div><div class="v num">' + fmt(t.win_rate||0,1) + '%</div></div>';
    }
    var list = r.summary || [];
    rows.innerHTML = list.length ? list.map(function(x){
      var v = Number(x.realized_pnl || 0);
      return '<tr><td><div>' + logEsc(attrActorLabel(x.actor)) + '</div><div class="code">' + logEsc(x.strategy_id || '-') + '</div></td>' +
        '<td class="num">' + (x.trades||0) + '</td><td class="num">¥' + fmt(x.buy_amount||0,0) + '</td><td class="num">¥' + fmt(x.sell_amount||0,0) + '</td>' +
        '<td class="num">¥' + fmt(x.fees||0,2) + '</td><td class="num ' + cls(v) + '">' + (v>=0?'+':'') + fmt(v,2) + '</td>' +
        '<td class="num">' + fmt(x.win_rate||0,1) + '%</td></tr>';
    }).join('') : uiEmptyRow(7, '暂无成交归因', '近 30 日没有已实现卖出；成交后这里按来源与策略拆分盈亏。');
    $('attrMeta').innerText = '近 ' + (r.days||30) + ' 日 · 已实现盈亏';
    $('attrNote').innerText = r.note || '';
  }catch(e){
    rows.innerHTML = '<tr><td colspan="7">' + uiError('交易归因', e.message) + '</td></tr>';
  }
}

function shadowPct(v){
  var n = Number(v || 0);
  return (n >= 0 ? '+' : '') + fmt(n, 2) + '%';
}

async function loadShadow(){
  var host = $('shadowList'); if(!host) return;
  try{
    var res = await api('/api/shadow');
    var list = res.portfolios || [];
    if(!list.length){
      host.innerHTML = uiEmpty('暂无影子组合', '新建一个，AI 会把同样的决策写进模拟盘，用来单独验证策略。');
      return;
    }
    host.innerHTML = list.map(function(p){
      var pos = (p.positions || []).map(function(x){
        return '<span style="display:inline-block;margin:0 10px 4px 0">' + logEsc(x.code) + ' ' + logEsc(x.name || '') +
          ' ' + (x.shares||0) + '股 <b class="' + cls(x.profit) + '">' + fmt(x.profit, 0) + '</b></span>';
      }).join('');
      return '<div style="padding:12px;border:1px solid var(--line);border-radius:10px;margin-bottom:10px;background:rgba(255,255,255,.02)">' +
        '<div style="display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap"><b>' + logEsc(p.name) + '</b>' +
        '<span class="' + cls(p.return_pct) + '">' + shadowPct(p.return_pct) + '</span></div>' +
        '<div class="hint" style="margin-top:6px">策略 ' + logEsc(p.strategy_id) + ' · 总资产 ¥' + fmt(p.total_assets, 0) +
        ' · 现金 ¥' + fmt(p.cash, 0) + ' · 基准 ' + logEsc(p.benchmark_code) + ' ' + shadowPct(p.benchmark_return) + '</div>' +
        '<div class="hint" style="margin-top:4px">超额 ' + shadowPct(p.excess_return) + ' · 最大回撤 ' + fmt(-Math.abs(p.max_drawdown || 0), 2) +
        '% · 信息比率 ' + fmt(p.information_ratio || 0, 2) + ' · 真实账户同期 ' + shadowPct(p.real_return_pct) +
        ' · 偏差 ' + shadowPct(p.deviation_pct) + '</div>' +
        (pos ? '<div class="hint" style="margin-top:6px">' + pos + '</div>' : '<div class="hint" style="margin-top:6px">尚无持仓，等待 AI 产生买入决策。</div>') +
        '</div>';
    }).join('');
  }catch(e){
    host.innerHTML = '<div class="hint">读取影子组合失败：' + logEsc(e.message) + '</div>';
  }
}

async function loadShadowStrategies(){
  var sels = [$('shadowStrategy'), $('btStrategy')].filter(function(x){ return !!x; });
  if(!sels.length) return;
  try{
    var res = await api('/api/strategies');
    var html = (res.plugins || []).map(function(p){
      return '<option value="' + logEsc(p.id) + '">' + logEsc(p.name) + '</option>';
    }).join('');
    sels.forEach(function(sel){
      sel.innerHTML = html;
      if(res.current) sel.value = res.current;
    });
  }catch(e){}
}

async function runStrategyBacktest(){
  var code = ($('btCode').value || '').trim();
  var strategy = $('btStrategy').value || 'swing_v1';
  var days = Number($('btDays').value || 120);
  var cash = Number($('btCash').value || 100000);
  var tip = $('btTip'), host = $('btResult');
  if(tip) tip.innerText = '回测中…';
  if(host) host.innerHTML = '<div class="hint">正在拉取历史数据并回测…</div>';
  try{
    var res = await api('/api/backtest/portfolio?code=' + encodeURIComponent(code) +
      '&strategy_id=' + encodeURIComponent(strategy) + '&days=' + days + '&cash=' + cash, {timeoutMs:60000});
    var r = res.result || {};
    var pct = function(v){ return fmt(Number(v || 0) * 100, 2) + '%'; };
    var clsOf = function(v){ return Number(v) >= 0 ? 'up' : 'down'; };
    if(host) host.innerHTML =
      '<div class="card kpi ' + clsOf(r.total_return) + '"><div class="k">总收益</div><div class="v num">' + pct(r.total_return) + '</div></div>' +
      '<div class="card kpi gold"><div class="k">年化</div><div class="v num">' + pct(r.annualized) + '</div></div>' +
      '<div class="card kpi cyan"><div class="k">最大回撤</div><div class="v num">' + pct(-Math.abs(r.max_drawdown || 0)) + '</div></div>' +
      '<div class="card kpi purple"><div class="k">超额收益</div><div class="v num ' + clsOf(r.excess_return) + '">' + pct(r.excess_return) + '</div></div>' +
      '<div class="hint" style="grid-column:1/-1">策略 ' + logEsc(r.strategy_id || strategy) + ' · 交易 ' + (r.trade_count || 0) +
      ' 笔 · 胜率 ' + fmt(Number(r.win_rate || 0) * 100, 1) + '% · 基准 ' + pct(r.benchmark_return) +
      ' · 夏普 ' + fmt(r.sharpe || 0, 2) + '</div>';
    if(tip) tip.innerText = '完成';
  }catch(e){
    if(tip) tip.innerText = e.message;
    if(host) host.innerHTML = '<div class="hint">回测失败：' + logEsc(e.message) + '</div>';
  }
}

async function createShadow(){
  var name = ($('shadowName').value || '').trim();
  var strategy = $('shadowStrategy').value || 'swing_v1';
  var benchmark = ($('shadowBenchmark').value || 'sh000300').trim();
  var cash = Number($('shadowCash').value || 100000);
  var tip = $('shadowTip');
  if(tip) tip.innerText = '创建中…';
  try{
    await api('/api/shadow', {method:'POST', body:{name:name, strategy_id:strategy, benchmark_code:benchmark, initial_cash:cash}});
    if(tip) tip.innerText = '已创建';
    if($('shadowName')) $('shadowName').value = '';
    toast('影子组合已创建');
    loadShadow();
  }catch(e){
    if(tip) tip.innerText = e.message;
    toast(e.message, true);
  }
}

function drawDonut(cash, mv){
  var host = $('allocDonut');
  if(!host) return;
  var total = cash + mv || 1;
  if(!(cash > 0) && !(mv > 0)){
    host.innerHTML = '<div class="empty" style="height:100%;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:18px">' +
      '<b>账户待注资</b><span>资金到账后显示现金与持仓占比。</span></div>';
    return;
  }
  var segs = [{v:cash, c:'#4d8dff', n:'现金'}, {v:mv, c:'#ffc857', n:'持仓'}];
  var W = host.clientWidth || 320, H = 200, cx = W/2, cy = 96, r = 70, ir = 50;
  var allTip='<b>资产配置</b><br>现金：¥'+fmt(cash,2)+'（'+(cash/total*100).toFixed(1)+'%）<br>持仓：¥'+fmt(mv,2)+'（'+(mv/total*100).toFixed(1)+'%）';
  var svg = '<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" data-chart-tip="' + logEsc(allTip) + '">';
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
      var tip='<b>'+s.n+'</b><br>金额：¥'+fmt(s.v,2)+'<br>占比：'+(s.v/total*100).toFixed(1)+'%';
      svg += '<path d="M' + x0 + ' ' + y0 + ' A' + r + ' ' + r + ' 0 ' + large + ' 1 ' + x1 + ' ' + y1 +
        ' L' + xi1 + ' ' + yi1 + ' A' + ir + ' ' + ir + ' 0 ' + large + ' 0 ' + xi0 + ' ' + yi0 + ' Z" fill="' + s.c + '" opacity=".85" style="cursor:pointer" data-chart-tip="' + logEsc(tip) + '"/>';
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
function modeName(m){ return m==='auto'?'AI自主':'AI建议'; }
var RISK_MODE_INFO = {
  aggressive: {name:'风险模式', desc:'可接受一定风险，提高风险预算与持仓弹性、放宽选股波动/涨幅限制，追求更高收益弹性。'},
  balanced: {name:'平衡模式', desc:'风险与稳重兼顾，默认推荐。'},
  conservative: {name:'稳重模式', desc:'全部以稳为主，回避 ST/高波动/高估值/小市值与高风险板块，降低仓位与持仓数、提高现金保留并收紧止损。'}
};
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
  // 摘要列表至少保持 10 条要点：先用当前决策补齐，再把过长要点按逗号细分为可读短句。
  var MIN_ITEMS = 10;
  var PAD = '【系统补充】';
  if(chunks.length < MIN_ITEMS){
    var ds = (S.lastDecisions || window.__decisions || []).slice(0, 8);
    ds.forEach(function(d){
      if(chunks.length >= MIN_ITEMS) return;
      var act = d.action === 'buy' ? '买入' : (d.action === 'sell' ? '卖出' : '观察');
      var name = d.name || d.code || '';
      var reason = d.reason || d.llm_reason || d.thesis || '';
      if(reason) chunks.push(PAD + act + ' ' + name + '：' + String(reason).slice(0, 60));
      if(chunks.length < MIN_ITEMS && d.risks) chunks.push(PAD + name + ' 风险：' + String(d.risks).slice(0, 50));
      if(chunks.length < MIN_ITEMS && d.invalidation) chunks.push(PAD + name + ' 失效条件：' + String(d.invalidation).slice(0, 50));
    });
  }
  if(chunks.length < MIN_ITEMS){
    (S.lastDecisions || []).forEach(function(d){
      if(chunks.length >= MIN_ITEMS) return;
      var name = d.name || d.code || '';
      var act = d.action === 'buy' ? '买入' : (d.action === 'sell' ? '卖出' : '观察');
      if(d.shares) chunks.push(PAD + name + ' 计划：' + act + ' ' + d.shares + ' 股' + (d.price ? (' @' + d.price) : '') + '，信心 ' + Math.round((d.confidence || 0) * 100) + '%');
      (d.signals || []).forEach(function(sg){ if(chunks.length < MIN_ITEMS && sg) chunks.push(PAD + name + ' 信号：' + String(sg).slice(0, 40)); });
    });
  }
  if(chunks.length < MIN_ITEMS && S.data){
    var acct = S.data.account || {}, ps = acct.positions || [], ta = S.data.total_assets || 0;
    var facts = ['组合：持仓 ' + ps.length + ' 只', '现金：¥' + fmt(acct.cash || 0, 0)];
    if(ta > 0) facts.push('仓位：' + Math.round((1 - (acct.cash || 0) / ta) * 100) + '%');
    facts.push('时段：' + (S.tradingOpen === true ? '交易中' : (S.tradingOpen === false ? '非交易时段' : '行情加载中')));
    facts.forEach(function(x){ if(chunks.length < MIN_ITEMS) chunks.push(PAD + x); });
  }
  var guard = 0;
  while(chunks.length < MIN_ITEMS && guard < 30){
    guard++;
    var li = -1, lv = 0;
    chunks.forEach(function(c, i){ if(c.length > lv){ lv = c.length; li = i; } });
    if(li < 0 || lv < 24) break;
    var raw = chunks[li];
    var pref = raw.indexOf(PAD) === 0 ? PAD : '';
    if(pref) raw = raw.slice(pref.length);
    var parts = raw.replace(/。$/, '').split('，');
    if(parts.length < 2) break;
    var mid = Math.ceil(parts.length / 2);
    var a = parts.slice(0, mid).join('，'), b = parts.slice(mid).join('，');
    if(a.length < 8 || b.length < 8) break;
    chunks.splice(li, 1, pref + a + '。', pref + b + '。');
  }
  var total = chunks.length;
  var maxItems = 20;
  if(chunks.length > maxItems) chunks = chunks.slice(0, maxItems);
  var single = chunks.length < 2;
  var leftCount = single ? chunks.length : Math.min(10, Math.ceil(chunks.length / 2));
  function colHtml(items, offset){
    var col = '<div class="advice-col">';
    items.forEach(function(s, j){
      var i = offset + j;
      var risk = /(风险|回撤|止损|跌破|触发|上限|invalidation|减仓)/i.test(s);
      var body = logEsc(s)
        .replace(/([+\-−]?\d[\d,]*(?:\.\d+)?%)/g, '<span class="adv-num">$1</span>')
        .replace(/(买入|加仓|增持|减仓|卖出|止损|观察|暂不纳入|维持)/g, '<span class="adv-key">$1</span>')
        .replace(/(风险|跌破|触发|上限|invalidation)/gi, '<span class="adv-riskword">$1</span>');
      col += '<div class="advice-item' + (risk ? ' risk' : '') + '">' +
        '<span class="advice-no">' + String(i + 1).padStart(2, '0') + '</span>' +
        '<div class="advice-text">' + body + '</div></div>';
    });
    return col + '</div>';
  }
  var h = '<div class="advice-rendered"><div class="advice-head"><b>AI 建议摘要</b><span>共 ' + total + ' 个要点' + (total > maxItems ? ' · 显示前 ' + maxItems + ' 条' : '') + '</span></div>' +
    '<div class="advice-list' + (single ? ' single' : '') + '">';
  h += colHtml(chunks.slice(0, leftCount), 0);
  if(!single) h += colHtml(chunks.slice(leftCount), leftCount);
  return h + '</div></div>';
}
function setModeUI(m){
  if(m !== 'advise' && m !== 'auto') m = 'advise';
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
  return {armed:'已启用',paused:'已暂停',stopped:'已停止',disarmed:'未启用',running:'运行中'}[st] || '未启用';
}
function renderAutoStatus(){
  var host = $('autoStatus'); if(!host) return;
  var rt = S.autopilot || {status:'disarmed'};
  var m = S.mandate || null;
  var st = rt.status || 'disarmed';
  var pnl = +rt.day_pnl || 0;
  var actions = '';
  if(!m){
    actions = '<button class="primary" onclick="openMandate()">AI 自主授权</button>';
  }else if(st === 'armed'){
    actions = '<button onclick="pauseAuto()">暂停</button><button class="danger" onclick="stopAuto()">停止</button><button onclick="takeoverAuto()">接管</button>';
  }else if(st === 'paused'){
    actions = '<button class="primary" onclick="resumeAuto()">恢复</button><button class="danger" onclick="stopAuto()">停止</button><button onclick="takeoverAuto()">接管</button>';
  }else if(st === 'stopped' || st === 'disarmed'){
    actions = '<button class="primary" onclick="armAuto()">启用</button><button onclick="openMandate()">AI 自主授权</button>';
  }else{
    actions = '<button class="danger" onclick="takeoverAuto()">接管</button>';
  }
  var next = rt.next_run_at ? new Date(rt.next_run_at).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit'}) : '--';
  var last = rt.last_run_at ? new Date(rt.last_run_at).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit'}) : '--';
  host.innerHTML =
    '<span class="st ' + st + '">● ' + autoStateLabel(st) + '</span>' +
    '<span class="metric">授权 <b>' + (m ? ('v' + (m.version||1)) : '未设置') + '</b></span>' +
    '<span class="metric">今日 <b>' + (rt.day_trades||0) + '</b> 笔 / <b>¥' + fmtShort(rt.day_amount||0) + '</b></span>' +
    '<span class="metric" title="以昨日收盘权益为基准">当日盈亏（昨收基准） <b class="' + cls(pnl) + '">' + (pnl>=0?'+':'') + fmt(pnl,0) + '</b></span>' +
    '<span class="metric">上次 ' + last + ' · 下次 ' + next + '</span>' +
    '<span class="auto-actions">' + actions + '</span>' +
    (rt.paused_reason ? '<div class="hint" style="flex-basis:100%;margin-top:2px;color:var(--gold)">暂停原因：' + logEsc(rt.paused_reason) + '</div>' : '');
}
function applyAutopilotPayload(r){
  r = r || {};
  S.autopilot = r.runtime || null; S.mandate = r.mandate || null;
  if(S.aiTab === 'auto') renderAutoStatus();
}
async function loadAutopilot(){
  try{ applyAutopilotPayload(await api('/api/me/autopilot')); }catch(e){}
}
async function armAuto(){
  if(!S.mandate){ openMandate(); return; }
  var ok = await uiConfirm({
    kicker:'自动交易',
    title:'启用 AI 自主？',
    body:'启用后，AI 将在授权范围内自动下单，并持续受运行状态与风控约束。',
    detail:'<span><b>授权边界</b>未设置或超出授权范围的委托不会执行</span>' +
      '<span><b>风控约束</b>现金、仓位、单票、每日额度与策略止损规则同时生效</span>' +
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
    body:'接管会立即停止 AI 自主并切回「AI 建议」模式。',
    detail:'<span><b>已有持仓</b>保留，不会自动清仓</span>' +
      '<span><b>后续操作</b>AI 只给建议，由你逐条确认后执行</span>',
    confirmText:'确认接管',
    icon:'人',
    danger:true
  });
  if(!ok) return;
  try{ await api('/api/me/autopilot',{method:'POST',body:{action:'takeover'}}); await loadMe(); await loadData(true); renderAITab(true); toast('已人工接管，当前为「AI 建议」模式'); }
  catch(e){ modalError(e); }
}
function paramAIPanelHTML(){
  return '<div class="ai-param-actions">' +
    '<button class="primary" onclick="analyzeParamAI()"' + (S.paramAILoading ? ' disabled' : '') + '>' +
    (S.paramAILoading ? '分析中…' : '重新分析') + '</button></div>';
}
function refreshParamAIPanel(){
  var host = $('aiParamPanel');
  if(host) host.innerHTML = paramAIPanelHTML();
}
function fillMandateForm(m){
  if(!m) return;
  var pctv = function(v){ return Math.round((+v || 0) * 1000) / 10; };
  var set = function(id, v){ var el = $(id); if(el) el.value = v; };
  set('mdTotal', pctv(m.max_total_weight));
  set('mdSingle', pctv(m.max_single_weight));
  set('mdPos', m.max_positions || 8);
  set('mdTrades', m.max_daily_trades || 6);
  set('mdOrder', m.max_order_amount || 0);
  set('mdDaily', m.max_daily_amount || 0);
  set('mdCash', m.min_cash || 0);
  set('mdLoss', pctv(m.daily_loss_limit_pct));
  set('mdStop', pctv(m.stop_loss_pct));
  set('mdTake', pctv(m.take_profit_pct));
  set('mdCool', m.cooldown_minutes || 0);
  set('mdInterval', m.interval_minutes || 30);
  set('mdUniverse', (m.universe || []).join(','));
  if($('mdFallback')) $('mdFallback').value = m.llm_fallback === 'pause' ? 'pause' : 'rules';
  if($('mdST')) $('mdST').checked = m.exclude_st !== false;
  if($('mdResume')) $('mdResume').checked = true;
}
async function analyzeParamAI(){
  if(S.paramAILoading) return;
  S.paramAILoading = true; refreshParamAIPanel();
  try{
    var r = await api('/api/me/mandate/ai',{method:'POST',body:{action:'analyze'}});
    var dc = (r && r.decision) || null;
    var filled = !!(dc && dc.suggested);
    if(filled){
      fillMandateForm(dc.suggested);
      var advFields = {max_order_amount:1,max_daily_amount:1,stop_loss_pct:1,take_profit_pct:1,cooldown_minutes:1,interval_minutes:1,universe:1,llm_fallback:1,exclude_st:1};
      if((dc.changes || []).some(function(c){ return advFields[c.field]; })){
        var adv = $('mandateAdvanced'); if(adv) adv.open = true;
      }
    }
    if(dc && dc.status === 'need_change' && filled){
      toast('AI 建议已填入下方参数，请确认后点击「保存授权」');
    }else{
      toast('AI 分析完成：当前参数合适');
    }
  }catch(e){
    toast(e.message || 'AI 分析失败', true);
  }finally{
    S.paramAILoading = false; refreshParamAIPanel();
  }
}
function mandateTipField(id){
  var el=$(id); return el ? String(el.value||'').trim() : '';
}
function mandateTipNum(id){
  var raw=mandateTipField(id); if(raw==='') return null;
  var n=+raw; return isFinite(n) ? n : null;
}
function mandateTipLine(title, cur, desc, sub){
  return '<b>'+title+'</b>' + (cur ? '<br>当前值：'+logEsc(cur) : '') + '<br>' + desc + (sub ? '<br><span class="tv-sub">'+sub+'</span>' : '');
}
function mandateTipHTML(el){
  var key=el.getAttribute('data-mandate-tip')||'';
  var n, cur, raw, codes, on;
  if(key==='total'){ n=mandateTipNum('mdTotal'); cur=n===null?'未填写':n+'%'; return mandateTipLine('最大总仓位', cur, '全部持仓市值合计最多可占账户总资产的比例，当前设置 '+cur+'。', '与单票上限、最低现金等约束同时生效，实际取更严格者。'); }
  if(key==='single'){ n=mandateTipNum('mdSingle'); cur=n===null?'未填写':n+'%'; return mandateTipLine('单票上限', cur, '单只股票持仓市值最多可占账户总资产的比例，当前设置 '+cur+'。', '与总仓位上限、单笔金额上限同时生效，买入按更严格上限缩量。'); }
  if(key==='positions'){ n=mandateTipNum('mdPos'); cur=n===null?'未填写':n+' 只'; return mandateTipLine('最大持仓数', cur, '同时最多持有的股票数量，当前设置 '+cur+'。', '达到上限后不再新开仓，卖出不受此限制。'); }
  if(key==='trades'){ n=mandateTipNum('mdTrades'); cur=n===null?'未填写':n+' 笔'; return mandateTipLine('每日最大笔数', cur, '每个交易日 AI 自主交易最多成交的笔数，当前设置 '+cur+'。', '达到上限后当日不再执行新的自动成交。'); }
  if(key==='cash'){ n=mandateTipNum('mdCash'); cur=n===null?'未填写':n+' 元'; return mandateTipLine('最低现金', cur, n!==null&&n<=0?'当前 0 元：不额外保留最低现金，买入仍受总仓位、单票和可用资金限制。':'买入后账户现金余额不得低于 '+cur+'，避免资金打满。', '0 表示不额外保留现金。'); }
  if(key==='loss'){ n=mandateTipNum('mdLoss'); cur=n===null?'未填写':n+'%'; return mandateTipLine('当日亏损上限', cur, '当日亏损达到当日初始净值的 '+cur+' 时，当日停止新的自动交易。', '按当日初始净值计算；比例用百分数填写。'); }
  if(key==='order'){ n=mandateTipNum('mdOrder'); cur=n===null?'未填写':n+' 元'; return mandateTipLine('单笔最大金额', cur, n!==null&&n<=0?'当前 0 元：不额外限制单笔买入金额，仍受单票、总仓位、现金和每日金额约束。':'单笔买入委托金额不得超过 '+cur+'。', '0 表示不额外限制。'); }
  if(key==='daily'){ n=mandateTipNum('mdDaily'); cur=n===null?'未填写':n+' 元'; return mandateTipLine('每日最大金额', cur, n!==null&&n<=0?'当前 0 元：不额外限制每日自动买入总额，仍受笔数与仓位约束。':'每个交易日自动买入成交总额不得超过 '+cur+'。', '0 表示不额外限制。'); }
  if(key==='stop'){ n=mandateTipNum('mdStop'); cur=n===null?'未填写':n+'%'; return mandateTipLine('止损（仅记录）', cur, '当前记录 '+cur+'：仅记录，不参与执行；实际止损由策略 ATR/R 规则决定（1.6×ATR 初始止损、10 个自然日时间止损）。', '该字段仅随授权保存，不用于实际下单。'); }
  if(key==='take'){ n=mandateTipNum('mdTake'); cur=n===null?'未填写':n+'%'; return mandateTipLine('止盈（仅记录）', cur, '当前记录 '+cur+'：仅记录，不参与执行；实际止盈由策略 ATR/R 规则决定（1.0R/1.8R/2.8R 分段止盈）。', '该字段仅随授权保存，不用于实际下单。'); }
  if(key==='cool'){ n=mandateTipNum('mdCool'); cur=n===null?'未填写':n+' 分钟'; return mandateTipLine('冷却分钟', cur, '连续 3 轮净值下降后暂停自动交易的冷却时长，当前设置 '+cur+'。', '0 表示不启用冷却暂停。'); }
  if(key==='interval'){ n=mandateTipNum('mdInterval'); cur=n===null?'未填写':n+' 分钟'; return mandateTipLine('执行间隔', cur, '盘中自动决策与执行轮次的间隔，当前设置 '+cur+'。', '下一轮从本轮结束后开始计时，最小 5 分钟。'); }
  if(key==='universe'){ raw=mandateTipField('mdUniverse'); codes=raw?raw.split(',').map(function(x){return x.trim();}).filter(Boolean):[]; cur=raw===''?'留空（全市场）':codes.length+' 只'; return mandateTipLine('股票池', cur, raw===''?'使用全市场股票池，仍受排除 ST、持仓数等约束。':'仅从股票池内选择标的：'+logEsc(codes.slice(0,6).join('、'))+(codes.length>6?' 等 '+codes.length+' 只':'')+'。', '逗号分隔；留空=全市场。'); }
  if(key==='fallback'){ raw=mandateTipField('mdFallback')==='pause'?'pause':'rules'; cur=raw==='pause'?'本轮跳过':'降级规则引擎'; return mandateTipLine('模型失败策略', cur, raw==='pause'?'大模型调用失败时仅跳过本轮，保持启用并在下一轮自动重试，不会停止 AI 自主。':'大模型调用失败时改用规则引擎继续决策，不中断自动交易。', '仅在大模型不可用或返回异常时触发，不会改变运行状态。'); }
  if(key==='exclude_st'){ on=!!($('mdST')&&$('mdST').checked); return mandateTipLine('排除 ST / *ST', on?'已勾选':'未勾选', on?'自动交易排除 ST / *ST 风险警示股。':'允许自动交易买入 ST / *ST 风险警示股，风险相对更高。'); }
  if(key==='resume'){ return mandateTipLine('服务重启后自动恢复', '始终开启', '服务重启后，如重启前处于已启用状态，将自动恢复运行，参数重生成或服务重启都不会停止 AI 自主。', '仅在人工停止/暂停后不会自动启动。'); }
  return '';
}
function openMandate(){
  S.paramAILoading = false;
  api('/api/me/mandate').then(function(r){
    r = r || {};
    if(r.mandate) S.mandate = r.mandate;
    var m = r.mandate || r.default || {};
    var pctv = function(v){ return Math.round((+v||0)*1000)/10; };
    var riskInfo = RISK_MODE_INFO[S.risk] || RISK_MODE_INFO.balanced;
    var stopTakeNote = '止损/止盈仅记录，不参与执行；实际止损/止盈由策略 ATR/R 规则决定。';
    var riskHint = (S.risk === 'conservative')
      ? '当前为稳重模式：总仓位≤60%、单票≤15%、持仓≤6只、日交易≤4笔、日亏损≤2% 的授权上限已生效，保存后继续约束 AI 自主，不会停止运行；仍可设置得更保守。' + stopTakeNote
      : '当前为' + riskInfo.name + '：授权在合法范围内由你自行设置，模式只影响策略风险预算/选股。' + stopTakeNote;
    openModal('<h4><span class="dot"></span>AI 自主授权 <button class="modal-close" onclick="closeModal()">×</button></h4>' +
      '<div class="modal-body">' +
      '<div id="aiParamPanel">' + paramAIPanelHTML() + '</div>' +
      '<div class="mandate-grid">' +
      '<label data-mandate-tip="total">最大总仓位 %<input class="input" id="mdTotal" type="number" min="1" max="100" value="' + pctv(m.max_total_weight) + '"></label>' +
      '<label data-mandate-tip="single">单票上限 %<input class="input" id="mdSingle" type="number" min="1" max="100" value="' + pctv(m.max_single_weight) + '"></label>' +
      '<label data-mandate-tip="positions">最大持仓数<input class="input" id="mdPos" type="number" min="1" max="30" value="' + (m.max_positions||8) + '"></label>' +
      '<label data-mandate-tip="trades">每日最大笔数<input class="input" id="mdTrades" type="number" min="1" max="100" value="' + (m.max_daily_trades||6) + '"></label>' +
      '<label data-mandate-tip="cash">最低现金 ¥<input class="input" id="mdCash" type="number" min="0" value="' + (m.min_cash||0) + '"></label>' +
      '<label data-mandate-tip="loss">当日亏损上限 %<input class="input" id="mdLoss" type="number" min="0.5" max="100" step="0.5" value="' + pctv(m.daily_loss_limit_pct) + '"></label>' +
      '</div>' +
      '<details class="mandate-advanced" id="mandateAdvanced"><summary>高级设置（金额上限、执行节奏、股票池、容错）</summary>' +
      '<div class="mandate-advanced-body">' +
      '<div class="mandate-grid">' +
      '<label data-mandate-tip="order">单笔最大金额 ¥<input class="input" id="mdOrder" type="number" min="0" value="' + (m.max_order_amount||0) + '"></label>' +
      '<label data-mandate-tip="daily">每日最大金额 ¥<input class="input" id="mdDaily" type="number" min="0" value="' + (m.max_daily_amount||0) + '"></label>' +
      '<label data-mandate-tip="stop">止损 %（仅记录）<input class="input" id="mdStop" type="number" min="0.5" max="50" step="0.5" value="' + pctv(m.stop_loss_pct) + '"></label>' +
      '<label data-mandate-tip="take">止盈 %（仅记录）<input class="input" id="mdTake" type="number" min="0.5" max="200" step="0.5" value="' + pctv(m.take_profit_pct) + '"></label>' +
      '<label data-mandate-tip="cool">冷却分钟<input class="input" id="mdCool" type="number" min="0" value="' + (m.cooldown_minutes||0) + '"></label>' +
      '<label data-mandate-tip="interval">执行间隔 分钟<input class="input" id="mdInterval" type="number" min="5" value="' + (m.interval_minutes||30) + '"></label>' +
      '<label class="full" data-mandate-tip="universe">股票池（逗号分隔，留空=全市场）<input class="input" id="mdUniverse" data-stock-suggest="multi" placeholder="输入代码或名称，选中后继续追加" value="' + logEsc((m.universe||[]).join(',')) + '"></label>' +
      '<label data-mandate-tip="fallback">模型失败策略<select class="input" id="mdFallback"><option value="rules"' + (m.llm_fallback==='rules'?' selected':'') + '>降级规则引擎</option><option value="pause"' + (m.llm_fallback==='pause'?' selected':'') + '>本轮跳过（不停止）</option></select></label>' +
      '</div>' +
      '<label class="check-line" data-mandate-tip="exclude_st"><input class="ui-check" id="mdST" type="checkbox"' + (m.exclude_st!==false?' checked':'') + '>排除 ST / *ST</label>' +
      '<label class="check-line" data-mandate-tip="resume"><input class="ui-check" id="mdResume" type="checkbox" checked disabled>服务重启后自动恢复（始终开启）</label>' +
      '<div class="hint" id="mandateStopTakeNote" style="margin-top:8px;line-height:1.7">止损 / 止盈仅记录、不参与执行（仍随授权保存以兼容旧数据）；实际止损/止盈由策略 ATR/R 规则决定：1.6×ATR 初始止损、1.0R/1.8R/2.8R 分段止盈、10 个自然日时间止损；&lt;200 股不参与分段止盈。</div>' +
      '</div></details>' +
      '<div class="hint" id="mandateRiskHint" style="margin:8px 0 0;line-height:1.65">' + riskHint + '</div>' +
      '<div class="hint" style="margin-top:4px;line-height:1.65">卖出止损不受单票仓位限制；所有买入仍受现金、总仓位、单票和每日金额约束。</div></div>' +
      '<div class="modal-actions"><button onclick="closeModal()">取消</button><button class="primary" onclick="saveMandate()">保存授权</button></div>', '', true);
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
    resume_on_restart: true, version: (S.mandate && S.mandate.version) || 0
  };
  try{
    var r = await api('/api/me/mandate',{method:'PUT',body:body});
    if(r && r.mandate) S.mandate = r.mandate;
    closeModal(); await loadAutopilot();
    var st = S.autopilot && S.autopilot.status;
    toast(st === 'armed' || st === 'running' ? '授权已保存，AI 自主继续运行' : '授权已保存');
  }catch(e){ modalError(e); }
}
async function setMode(m){
  if(m !== 'advise' && m !== 'auto') return;
  if(S.mode === m){ setModeUI(m); renderAITab(false); return; }
  var body = {mode:m};
  if(m === 'auto'){
    var ok = await uiConfirm({
      kicker:'模式切换',
      title:'切换到「AI 自主」？',
      body:'AI 自主会在授权范围内自动下单，并持续受运行状态与风控约束。',
      detail:'<span><b>自动执行</b>只在授权范围内下单，不会越权</span>' +
        '<span><b>风控约束</b>现金、仓位、单票、每日额度与策略止损规则同时生效</span>' +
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

// AI 决策页的风险风格切换：立即持久化 risk_level 并刷新相关视图。
// 设置页的 pickRisk 仅修改本地草稿，保存资料时才提交。
async function setRiskMode(r){
  if(!RISK_MODE_INFO[r]) return;
  var current = S.riskSaved || 'balanced';
  if(r === current){ applyRiskUI(r); return; }
  if(r === 'aggressive'){
    var ok = await uiConfirm({
      kicker:'风险风格切换',
      title:'切换到「风险模式」？',
      body:'风险模式会提高风险预算与持仓弹性、放宽选股波动/涨幅限制，追求更高收益弹性；账户波动与回撤可能加大，请确认可接受相应风险。',
      detail:'<span><b>生效范围</b>仅影响后续 AI 决策与新增委托，不强制平仓</span>' +
        '<span><b>硬约束</b>不突破资格、T+1、涨跌停等既有规则</span>',
      confirmText:'确认切换',
      icon:'!'
    });
    if(!ok) return;
  }
  var prev = current;
  pickRisk(r, true);
  var committed = false;
  try{
    var res = await api('/api/me', {method:'POST', body:{risk_level:r}});
    committed = true;
    S.riskSaved = r;
    await loadMe();
    await loadData(true);
    await loadAutopilot();
    renderAITab(true);
    await loadAdvice();
    var canceled = (res && res.canceled_orders) || 0;
    toast('已切换为「' + RISK_MODE_INFO[r].name + '」' + (canceled ? '，已撤销 ' + canceled + ' 笔未成交买单' : ''));
  }catch(e){
    if(!committed){
      S.riskSaved = prev;
      applyRiskUI(prev);
    }
    toast((e && e.message) ? e.message : '切换失败，请稍后重试', true);
  }
}

async function askAI(){
  try{
    toast('AI 正在分析行情与资讯…');
    var r = await api('/api/preview', {method:'POST', body:{}, timeoutMs:330000});
    var m = r.mode || S.mode;
    var d = S.aiData[m] || (S.aiData[m] = {summary:'', decisions:[], meta:''});
    d.summary = r.summary || '';
    d.decisions = r.decisions || [];
    d.meta = '市场状态：' + (r.market_state||'--') + ' · 模式：' + modeName(m) +
      (r.trading_open === false ? ' · 非交易时段（下一交易日观察与条件参考，非执行指令）' : '') +
      (r.fallback ? ' · 降级：' + r.fallback : '');
    S.lastSummary = d.summary;
    S.lastSummaryAt = Date.now();
    S.lastDecisions = d.decisions;
    S.lastDecisionsSource = m;
    S.lastDecisionsLive = true;
    if(r.preopen_saved && r.plan_id) S.preopenShownPlan = String(r.plan_id);
    if(m === 'advise') await loadAdvice();
    if(S.mode === m && $('aiTabContent')){
      S.aiTab = m; setModeUI(m); renderAITab(false);
    }else if($('aiTabContent')){
      renderAITab(false);
    }
    renderTradeAI();
    try{ await loadTraces(true); }catch(e){}
    toast('已生成 ' + (r.decisions||[]).length + (r.trading_open === false ? ' 条下一交易日参考' : ' 条决策') + (r.preopen_saved ? '，已存为盘前参考' : ''));
  }catch(e){ toast(e.message, true); }
}

async function runAuto(){
  if(!canTrade()){ toast('非交易时段，仅可查看行情与分析，不能执行 AI 自主交易', true); return; }
  try{
    toast('AI 正在决策并下单…');
    var r = await api('/api/me/run-auto', {method:'POST', body:{}, timeoutMs:330000});
    toast(r.summary || '执行完成');
    var d = S.aiData.auto;
    d.summary = r.summary || 'AI 自主执行完成';
    d.decisions = [];
    d.meta = 'AI 自主执行 · ' + new Date().toLocaleTimeString('zh-CN', {hour:'2-digit', minute:'2-digit'});
    S.lastSummary = d.summary;
    S.lastSummaryAt = Date.now();
    S.lastDecisions = d.decisions;
    S.lastDecisionsSource = 'auto';
    S.lastDecisionsLive = true;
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

function decisionsHtml(ds, opts){
  opts = opts || {};
  var ref = !!opts.referenceOnly;
  if(!ds || !ds.length) return ref
    ? '<div class="hint">下一交易日暂无高信心买入观察或持仓卖出关注。</div>'
    : '<div class="hint">当前无操作建议（可能已满仓或行情不适合）。</div>';
  if(!ref){
    var h0 = '';
    ds.forEach(function(d, i){
      var f = decisionText(d);
      h0 += '<div class="decision"><div class="head">' +
        '<span class="tag ' + (d.action==='buy'?'up':'down') + '">' + (d.action==='buy'?'买入':'卖出') + '</span>' +
        '<b>' + logEsc(d.name||d.code) + '</b><span class="muted">' + logEsc(d.code) + '</span>' +
        '<span class="conf">信心 ' + Math.round((d.confidence||0.6)*100) + '%</span></div>' +
        '<div class="dsec"><span class="lb">决策依据</span><div class="reason">' + logEsc(f.reason || '—') + '</div></div>' +
        (f.extra ? '<div class="dsec"><span class="lb ai">AI 补充</span><div class="reason">' + logEsc(f.extra) + '</div></div>' : '') +
        (f.risk ? '<div class="dsec"><span class="lb risk">风险</span><div class="risk">' + logEsc(f.risk) + '</div></div>' : '') +
        (f.invalid ? '<div class="dsec"><span class="lb invalid">失效条件</span><div class="invalid">' + logEsc(f.invalid) + '</div></div>' : '') +
        '<div class="hint" style="margin-top:7px">' + d.shares + ' 股 @ ' + fmt(d.price||0,2) + '</div>' +
        '</div>';
    });
    return h0;
  }
  function refCard(d){
    var f = decisionText(d);
    var phase = String(d.ref_phase || '开盘后验证');
    var cond = String(d.ref_condition || '开盘后结合实时行情、资讯与量化信号重新验证');
    return '<div class="decision ref-only"><div class="head">' +
      (d.ref_order ? '<span class="ref-task">参考任务 ' + d.ref_order + '</span>' : '') +
      '<span class="tag ' + (d.action==='buy'?'up':'down') + '">' + (d.action==='buy'?'买入观察':'卖出关注') + '</span>' +
      '<b>' + logEsc(d.name||d.code) + '</b><span class="muted">' + logEsc(d.code) + '</span>' +
      '<span class="conf">信心 ' + Math.round((d.confidence||0.6)*100) + '%</span></div>' +
      '<div class="dsec"><span class="lb">观察依据</span><div class="reason">' + logEsc(f.reason || '—') + '</div></div>' +
      '<div class="dsec"><span class="lb">参考条件</span><div class="reason">' + logEsc(phase) + '：' + logEsc(cond) + '</div></div>' +
      (f.risk ? '<div class="dsec"><span class="lb risk">风险</span><div class="risk">' + logEsc(f.risk) + '</div></div>' : '') +
      (f.invalid ? '<div class="dsec"><span class="lb invalid">失效条件</span><div class="invalid">' + logEsc(f.invalid) + '</div></div>' : '') +
      '<div class="ref-foot">非固定指令，仅供下一交易日观察参考；开盘后结合当日行情与多渠资讯重新决策，不直接执行。</div>' +
      '</div>';
  }
  var buys = ds.filter(function(d){ return d && d.action === 'buy'; });
  var sells = ds.filter(function(d){ return d && d.action === 'sell'; });
  if(!buys.length && !sells.length) return '<div class="hint">下一交易日暂无高信心买入观察或持仓卖出关注。</div>';
  var h = '';
  if(buys.length){
    h += '<div class="ref-group-title">下一交易日买入观察<span>按信心与潜力排序 · 仅作观察参考</span></div>';
    buys.forEach(function(d){ h += refCard(d); });
  }
  if(sells.length){
    h += '<div class="ref-group-title">持仓卖出观察<span>下一交易日重点验证 · 不直接执行</span></div>';
    sells.forEach(function(d){ h += refCard(d); });
  }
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

var TS_SECTION_META = {
  market:{title:'市场环境', idx:'01', cls:'market'},
  decision:{title:'候选与决策', idx:'02', cls:'decision'},
  holding:{title:'持仓评估', idx:'03', cls:'holding'},
  risk:{title:'仓位与风控', idx:'04', cls:'risk'},
  other:{title:'其他要点', idx:'05', cls:'other'}
};
var TS_SECTION_RULES = [
  {key:'risk', re:/现金|权益|总资产|回撤|风控|软目标|min_positions|max_positions|上限|下限|分散|集中|等待|纪律|节奏|敞口|仓位|成仓|半仓|轻仓|重仓|空仓|满仓|低仓位|开仓|平仓/g},
  {key:'holding', re:/持仓|持有|保留|浮盈|浮亏|止损|止盈|成本|现价|MA\d+|均线|支撑|压力|破位|公告|业绩|减持|处罚|负面|量比|加仓|减仓|HoldScore/g},
  {key:'decision', re:/草案|候选|买入|卖出|否决|建议股数|可执行|不执行|观望|不操作|放弃|新增[^。；]*买入|EV2?|门槛|盈亏比|达标|信心|评级|推荐|清仓|T\+1|\d+股/g},
  {key:'market', re:/指数|大盘|市场|情绪|bear|bull|弱势|强势|震荡|早盘|午盘|尾盘|冲高|回落|低开|高开|平开|飘绿|飘红|微盘|下挫|走强|走弱|领涨|领跌|板块|题材|芯片|半导体|券商|保险|稀土|机器人|亏钱效应|赚钱效应|量能|放量|缩量|成交额|风险等级|市场宽度|外围|港股|美股|消息面|政策面|资金抱团|防御/g}
];
function traceSummaryClassify(c){
  var bestKey = '', bestScore = 0;
  TS_SECTION_RULES.forEach(function(r){
    var m = String(c || '').match(r.re);
    var score = m ? m.length : 0;
    if(score > bestScore){ bestScore = score; bestKey = r.key; }
  });
  return bestKey || 'other';
}
function traceSummarySplitLong(s){
  if(s.length <= 88) return [s];
  var parts = String(s || '').split(/[，,]/), out = [], buf = '';
  parts.forEach(function(p){
    p = String(p || '').trim();
    if(!p) return;
    if(buf && (buf.length + p.length + 1) > 60){ out.push(buf); buf = p; }
    else { buf = buf ? (buf + '，' + p) : p; }
  });
  if(buf) out.push(buf);
  return out.length ? out : [s];
}
function traceSummaryClauses(text){
  var clean = String(text || '').replace(/\r\n?/g, '\n').replace(/\u00a0/g, ' ').trim();
  if(!clean) return [];
  clean = clean.replace(/^\s*(?:[-*•·]|\d+[\.、)])\s*/gm, '');
  var out = [];
  clean.split(/\n+/).forEach(function(line){
    line = String(line || '').trim();
    if(!line) return;
    line.split(/[；;。！？!?]+/).forEach(function(clause){
      clause = String(clause || '').trim().replace(/^[，,、\s]+|[，,、\s]+$/g, '');
      if(!clause) return;
      traceSummarySplitLong(clause).forEach(function(x){ out.push(x); });
    });
  });
  return out;
}
function traceSummaryHighlight(s){
  var esc = logEsc(s);
  var re = /明确否决|否决|不新增任何买入|无可执行买入|不执行|不强行开仓|不强行凑数开仓|不做主动加仓|建议0股|给0股|明显不达标|不达标|低于门槛|均低于门槛|当前不满足|尚未满足|予以保留|符合保留标准|保留现金|维持低仓位|bear|bull|高风险|风险等级高|亏钱效应明显|亏钱效应显著|HoldScore\s*\d+(?:\.\d+)?|EV2?\s*(?:≥|≤|>|<)?\s*\d+(?:\.\d+)?%?|(?:MA\d+|量比|现价|止损|现金占比|剩余2日空间)[^\d\n]{0,2}\d+(?:\.\d+)?%?|\d+(?:\.\d+)?%|\d+股/g;
  return esc.replace(re, function(m){
    var cls = 'ts-hl ts-num';
    if(/^(?:予以保留|符合保留标准|保留现金)/.test(m)) cls = 'ts-hl ts-keep';
    else if(/^(?:明确否决|否决|不新增|无可执行|不执行|不强行|不做|建议0股|给0股|明显不达标|不达标|低于门槛|均低于门槛|当前不满足|尚未满足|维持低仓位)/.test(m)) cls = 'ts-hl ts-deny';
    else if(/^(?:bear|bull|高风险|风险等级高|亏钱效应)/.test(m)) cls = 'ts-hl ts-risk';
    return '<mark class="' + cls + '">' + m + '</mark>';
  });
}
function traceSummaryHtml(text){
  var clauses = traceSummaryClauses(text);
  if(!clauses.length) return '';
  var buckets = {market:[], decision:[], holding:[], risk:[], other:[]};
  clauses.forEach(function(c){ buckets[traceSummaryClassify(c)].push(c); });
  var h = '<div class="ts-grid">';
  ['market', 'decision', 'holding', 'risk', 'other'].forEach(function(k){
    var items = buckets[k];
    if(!items.length) return;
    var meta = TS_SECTION_META[k];
    h += '<section class="ts-sec ts-sec-' + meta.cls + '">' +
      '<div class="ts-sec-head"><span class="ts-sec-idx">' + meta.idx + '</span><b>' + meta.title + '</b>' +
      '<span class="ts-sec-count">' + items.length + ' 条</span></div>' +
      '<ul class="ts-list">' + items.map(function(it){
        return '<li><span class="ts-dot"></span><div>' + traceSummaryHighlight(it) + '</div></li>';
      }).join('') + '</ul></section>';
  });
  h += '</div>';
  return h;
}

function traceDomKey(t){
  if(t && t.id) return String(t.id);
  return String((t && t.created_at) || '') + '|' + String((t && t.mode) || '');
}
function traceItemHtml(t){
  var who = t.model || (t.fallback ? '降级·规则引擎' : ((t.rounds||0) > 0 ? '大模型' : '规则引擎'));
  var when = traceTime(t);
  var tools = (t.tool_calls && t.tool_calls.length) || 0;
  return '<article class="trace' + (t.fallback ? ' trace-warn' : '') + '" data-trace-id="' + logEsc(traceDomKey(t)) + '">' +
    '<div class="trace-head">' +
      '<span class="trace-time">' + logEsc(when) + '</span>' +
      '<span class="trace-tag">' + logEsc(modeName(t.mode)) + '</span>' +
      '<span class="trace-model">' + logEsc(who) + '</span>' +
    '</div>' +
    '<div class="trace-metrics">' +
      '<span class="trace-chip"><i>轮次</i><b>' + (t.rounds||0) + '</b></span>' +
      '<span class="trace-chip"><i>工具</i><b>' + tools + '</b></span>' +
      '<span class="trace-chip"><i>耗时</i><b>' + (t.latency_ms||0) + 'ms</b></span>' +
      '<span class="trace-chip"><i>输出</i><b>' + (t.out_tokens||0) + ' tokens</b></span>' +
    '</div>' +
    (t.fallback ? '<div class="trace-alert"><b>降级</b><span>' + logEsc(t.fallback) + '</span></div>' : '') +
    (t.summary ? '<div class="trace-summary"><div class="trace-label">决策摘要</div>' + traceSummaryHtml(t.summary) + '</div>' : '') +
    '</article>';
}
function tracesHtml(list, mode){
  var arr = (list || []).filter(function(t){ return String(t.mode || '') === mode; });
  if(!arr.length) return '<div class="hint">该模式暂无 AI 调用记录。</div>';
  var h = '';
  arr.forEach(function(t){ h += traceItemHtml(t); });
  return h;
}

// updateTracesLive 将轮询到的新流水逐条插到容器顶部，保留已渲染节点和用户的滚动位置。
function updateTracesLive(list){
  var host = $('aiTabTraces'); if(!host) return;
  var tab = S.aiTab || S.mode || 'auto';
  if(tab !== 'advise' && tab !== 'auto') tab = 'advise';
  var arr = (list || []).filter(function(t){ return String(t.mode || '') === tab; });
  var nodes = host.querySelectorAll('article.trace[data-trace-id]');
  if(!arr.length || !nodes.length){ host.innerHTML = tracesHtml(list, tab); return; }
  var existing = {}, arrKeys = {};
  nodes.forEach(function(n){ existing[n.getAttribute('data-trace-id')] = 1; });
  arr.forEach(function(t){ arrKeys[traceDomKey(t)] = 1; });
  var removed = false;
  nodes.forEach(function(n){ if(!arrKeys[n.getAttribute('data-trace-id')]) removed = true; });
  var fresh = arr.filter(function(t){ return !existing[traceDomKey(t)]; });
  if(removed){
    var oldTop = host.scrollTop;
    host.innerHTML = tracesHtml(list, tab);
    host.scrollTop = oldTop;
    return;
  }
  if(!fresh.length) return;
  var atTop = host.scrollTop <= 2;
  var beforeHeight = host.scrollHeight;
  for(var i = fresh.length - 1; i >= 0; i--){
    host.insertAdjacentHTML('afterbegin', traceItemHtml(fresh[i]));
  }
  if(!atTop) host.scrollTop += (host.scrollHeight - beforeHeight);
}

// 三个决策模式各自一页：AI 建议 + 决策流水均按模式隔离。
function renderAITab(resetScroll){
  var host = $('aiTabContent'); if(!host) return;
  var tab = S.aiTab || S.mode || 'auto';
  if(tab !== 'advise' && tab !== 'auto') tab = 'advise';
  var gate = '';
  var left = '';
  if(tab === 'auto'){
    gate = '<div class="market-gate" id="aiGate" style="display:none"></div>';
    left = '<div class="card">' +
      '<div class="sec-head"><h3><span class="dot"></span>AI 自主</h3><span class="sub">在授权范围内自动决策下单；需启用运行后才会按策略执行，每笔决策都留痕。</span><span class="side"><button class="btn btn-primary mini" type="button" id="autoRunLink" onclick="runAuto()" title="立即执行一轮 AI 自主决策">立即执行</button><button class="btn btn-ghost mini" type="button" onclick="askAI()" title="重新生成 AI 分析">重新生成</button></span></div>' +
      '<div id="autoStatus" class="auto-status"></div>' +
      '<div class="ai-advice-box"><div id="aiTabSummary" class="hint"></div></div><div id="aiTabDecisions"></div></div>';
  }else if(tab === 'advise'){
    var st = S.adviceStats || {};
    left = '<div class="card"><div class="sec-head"><h3><span class="dot"></span>AI 建议</h3><span class="sub">按当前行情、持仓与候选池生成；逐条采纳，或交给自主模式执行。</span><span class="side"><span class="badge b-mute">' + (S.advices||[]).length + ' 条待处理</span><button class="btn btn-ghost mini" type="button" onclick="askAI()" title="重新生成 AI 分析">重新生成</button></span></div>' +
      '<div class="advice-toolbar"><span class="pill">待确认 ' + (st.pending||0) + '</span><span class="pill">今日生成 ' + (st.today||0) + '</span>' +
      '<span class="pill">采纳率 ' + (st.accept_rate===undefined?'--':Math.round((st.accept_rate||0)*100)+'%') + '</span>' +
      '<span style="margin-left:auto">点击任意建议查看预览与风险</span></div>' +
      '<div class="ai-advice-box"><div id="aiTabAdvice"></div></div></div>';
  }else{
    left = '<div class="card"><div class="sec-head"><h3><span class="dot"></span>AI 建议</h3><span class="sub">按当前行情、持仓与候选池生成；逐条采纳，或交给自主模式执行。</span><span class="side"><button class="btn btn-ghost mini" type="button" onclick="askAI()" title="生成 AI 参考建议">生成参考建议</button></span></div>' +
      '<div class="ai-advice-box"><div id="aiTabSummary" class="hint"></div></div><div id="aiTabDecisions"></div></div>';
  }
  var right = '<div class="card"><div class="sec-head"><h3><span class="dot"></span>决策流水</h3><span class="sub">每轮决策的输入、评分、闸门与执行结果，按时间倒序；新流水自动追加。</span><span class="side"><button class="btn btn-ghost mini" type="button" onclick="loadTraces()" title="刷新决策流水">刷新</button></span></div>' +
    '<div id="aiTabTraces" class="trace-scroll"></div></div>';
  host.innerHTML = gate + '<div class="ai-tab-cols">' + left + right + '</div>';
  if(tab === 'advise'){
    $('aiTabAdvice').innerHTML = adviceListHtml(S.advices);
  }else{
    var d = S.aiData[tab] || {summary:'', decisions:[], meta:''};
    var hasData = !!(d.summary || (d.decisions && d.decisions.length));
    $('aiTabSummary').innerHTML = (d.summary ? adviceHtml(d.summary) : '<span class="hint">暂无分析摘要。</span>') +
      (d.meta ? '<div class="hint" style="margin-top:6px">' + d.meta + '</div>' : '');
    var ds = d.decisions || [];
    var refMode = !canTrade() || ds.some(function(x){ return x && x.reference_only; });
    $('aiTabDecisions').innerHTML = decisionsHtml(ds, {referenceOnly: refMode});
    window.__decisions = ds;
    S.lastDecisions = ds;
    S.lastDecisionsSource = refMode ? 'preopen' : tab;
    try{ renderTradeAI(); }catch(e){}
  }
  $('aiTabTraces').innerHTML = tracesHtml(S.traces, tab);
  if(tab === 'auto') renderAutoStatus();
  if($('aiGate')) renderTradingGate();
  if(resetScroll && $('main')) $('main').scrollTop = 0;
}

function applyAdvicePayload(r){
  r = r || {};
  S.advices = r.advices || [];
  S.adviceStats = r.stats || null;
  if(S.mode === 'advise' && !S.lastDecisionsLive){
    var pend = (S.advices || []).filter(function(a){ return a.status === 'pending'; }).slice(0, 8).map(function(a){
      return {code:a.code, name:a.name, action:a.action, shares:a.shares, price:a.price,
        confidence:a.confidence, reason:a.thesis || '', risks:a.risks || '', invalidation:a.invalidation || '',
        signals:a.evidence || []};
    });
    if(pend.length){
      S.lastDecisions = pend;
      S.lastDecisionsSource = 'advise';
      try{ renderTradeAI(); }catch(e){}
    }
  }
  if(S.aiTab === 'advise') renderAITab(false);
}
async function loadAdvice(){
  try{ applyAdvicePayload(await api('/api/advice')); }catch(e){}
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
      '<div class="kv"><span>有效期至</span><b style="font-size:12px">' + exp + '</b></div></div>' +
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
    $('logList').innerHTML = h || uiEmpty('没有失败记录', '当前分类下没有异常；切换分类或调整范围再看看。');
  }catch(e){
    if($('logList')) $('logList').innerHTML = uiError('日志', e.message);
    if($('logStats')) $('logStats').innerHTML = '<div class="card">' + uiError('日志统计', e.message) + '</div>';
  }
}
function toggleLogScope(){
  S.logAll = !S.logAll;
  loadLogs();
}

function applyTracesPayload(list, silent){
  list = list || [];
  var sig = '';
  try{ sig = JSON.stringify(list); }catch(e){ sig = String(Date.now()); }
  if(silent && sig === S.tracesSig) return;
  S.traces = list;
  S.tracesSig = sig;
  if(!silent) hydrateAIFromTraces();
  if(silent){
    updateTracesLive(list);
  }else if($('aiTabContent')){
    renderAITab(false);
  }
}
async function loadTraces(silent){
  try{ applyTracesPayload(await api('/api/trace'), silent); }catch(e){}
}

function localDayStr(){
  var d = new Date();
  return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
}

// 刷新页面后用今天的最后一条 AI 流水恢复 AI 建议摘要，避免明明已有产出却显示尚未生成。
function hydrateAIFromTraces(){
  var arr = S.traces || [];
  var today = localDayStr();
  for(var i=0;i<arr.length;i++){
    var t = arr[i] || {};
    if(!t.summary) continue;
    var day = String(t.date || t.created_at || '').slice(0, 10);
    if(day !== today) continue;
    var ts = Date.parse(t.created_at || '') || 0;
    if(!S.lastSummary || (ts && ts > (S.lastSummaryAt || 0))){
      S.lastSummary = t.summary;
      S.lastSummaryAt = ts || Date.now();
      S.lastDecisions = [];
      S.lastDecisionsSource = t.mode || S.mode;
      S.lastDecisionsLive = false;
      try{ renderTradeAI(); }catch(e){}
    }
    break;
  }
}

async function saveLLM(){
  try{
    var entered = $('llmKey').value.trim();
    var name = $('llmName') ? $('llmName').value.trim() : '';
    var provider = $('llmProvider').value;
    var model = $('llmModel').value.trim();
    var baseURL = $('llmBase').value.trim();
    var budget = +$('llmBudget').value;
    var hasKey = LLM_OWN_HAS_KEY;
    var reasoning = ($('llmReasoning') || {}).value || '';
    var rSpec = (typeof llmReasoningSpecFor === 'function') ? llmReasoningSpecFor(provider, model) : null;
    var rOpts = (rSpec && Array.isArray(rSpec.options)) ? rSpec.options : [];
    if(rOpts.length){
      var rValid = false;
      for(var ri = 0; ri < rOpts.length; ri++){ if(String(rOpts[ri].value) === String(reasoning)){ rValid = true; break; } }
      if(!rValid) reasoning = String(rSpec.default || rOpts[0].value || '');
    }else{
      reasoning = '';
    }
    if(!provider){ toast('请选择接口协议', true); return; }
    if(!model){ toast('请填写模型名称', true); return; }
    if(!baseURL){ toast('请填写 Base URL', true); return; }
    if(!(budget > 0)){ toast('请填写大于 0 的每日预算', true); return; }
    if(!entered && !hasKey){ toast('请填写 API Key', true); return; }
    var r = await api('/api/me/llm/personal', {method:'POST', body:{
      id: LLM_OWN_ID || 0, name: name || model, enabled: true, provider: provider, base_url: baseURL,
      api_key: entered, model_deep: model, daily_budget: budget,
      web_search: $('llmWeb').checked, make_active: LLM_OWN_ID === 0,
      reasoning_effort: reasoning
  }});
  $('llmKey').value = '';
  LLM_OWN_ID = Number(r.id) || LLM_OWN_ID;
  LLM_OWN_HAS_KEY = true;
  var next = r.llm || (S.me && S.me.llm) || {};
  if(S.me) S.me.llm = next;
  renderLLM(next);
  $('llmStatus').innerText = '已保存并即时生效';
  toast('我的模型已保存并生效，可在「选择大模型」中切换使用');
  }catch(e){ toast(e.message, true); }
  }
  
  async function deleteLLMById(id){
  id = Number(id) || 0;
  if(!id){ toast('请先选择已保存的模型', true); return; }
  var m = llmPersonalByID((S.me && S.me.llm) || {}, id);
  var name = m ? (m.name || m.model_deep || ('模型 ' + id)) : ('模型 ' + id);
  if(!confirm('确定删除「' + name + '」吗？删除后若它正在使用，会回退到平台默认模型。')) return;
  try{
  var r = await api('/api/me/llm/personal?id=' + id, {method:'DELETE'});
  var next = r.llm || (S.me && S.me.llm) || {};
  if(S.me) S.me.llm = next;
  LLM_OWN_ID = 0;
  renderLLM(next);
  toast('我的模型已删除');
  }catch(e){ toast(e.message, true); }
  }
  async function deleteLLM(){
  if(!LLM_OWN_ID){ toast('请先选择已保存的模型', true); return; }
  await deleteLLMById(LLM_OWN_ID);
  }

async function saveLLMChoice(){
  var select = $('llmChoice');
  var btn = $('llmChoiceSave');
  if(!select || select.disabled || !select.options.length){
    toast('当前没有可保存的模型选项', true);
    return;
  }
  var modelID = select.value;
  if(btn) btn.disabled = true;
  try{
    var r = await api('/api/me/llm/select', {method:'POST', body:{model_id: modelID}});
    var next = r.llm || (S.me && S.me.llm) || {};
    if(S.me) S.me.llm = next;
    renderLLM(next);
    toast(r.msg || '模型选择已保存并生效');
  }catch(e){
    toast(e.message, true);
  }finally{
    updateLLMPendingUI();
  }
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
  return '<div class="src-user-card"><h4><span class="dot"></span>'+logEsc(title)+'</h4><div class="sub">'+logEsc(cat.note || sub)+'</div><div class="src-user-list">'+srcSourceRows(cat, checkbox)+'</div></div>';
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
    html += srcCatBlock('news','资讯来源','选择你希望优先使用的资讯来源；所选来源全部不可用时自动回退到平台其他已发布来源。', true);
    html += srcCatBlock('search','检索来源','检索来源由平台统一配置，个人选择暂不生效；以下为已发布来源。', false);
    var llm = srcCat('llm'), notify = srcCat('notify');
    html += '<div class="src-user-card"><h4><span class="dot"></span>服务通道</h4><div class="sub">AI 模型与通知渠道不属于财经数据来源，由平台统一配置；个人模型在「AI 模型」中维护。</div><div class="src-user-list">'+(llm&&llm.sources||[]).map(function(s){return '<div class="src-user-item"><span class="nm">'+logEsc(s.name)+'</span><span class="st">'+logEsc(srcUserStatus(s))+'</span></div>'}).join('')+(notify&&notify.sources||[]).map(function(s){return '<div class="src-user-item"><span class="nm">'+logEsc(s.name)+'</span><span class="st">平台统一</span></div>'}).join('')+'</div><button class="btn btn-ghost" style="margin-top:8px" onclick="setSettingTab(\'llm\')">前往 AI 模型 →</button></div>';
    html += '<div class="src-user-card"><h4><span class="dot"></span>我的用量</h4><div class="src-usage-total"><span>今日调用</span><b>'+fmt(usage.calls||0,0)+'</b></div><div class="src-user-list">'+(usageRows||'<div class="hint">今天暂无用量记录</div>')+'</div><div class="sub" style="margin-top:8px">失败 '+fmt(usage.failures||0,0)+' 次 · 成本 $'+fmt(usage.cost||0,4)+'</div></div>';
    host.innerHTML = html;
    if($('srcUserUpdated')) $('srcUserUpdated').innerText = '更新于 ' + (S.sourceCatalog.generated_at || '--');
  }catch(e){ var host2=$('srcUserCards'); if(host2) host2.innerHTML='<div class="hint" style="color:#ff9ba5">'+logEsc(e.message)+'</div>'; }
}
async function saveSourcePrefs(){
  try{
    var cats = ['news'];
    for(var i=0;i<cats.length;i++){
      var cat = cats[i];
      var boxes = document.querySelectorAll('input[data-src-cat="'+cat+'"]');
      var ids = [];
      boxes.forEach(function(b){ if(b.checked) ids.push(b.getAttribute('data-src-id')); });
      if(!ids.length){ toast('资讯来源至少选择一个来源，或点恢复默认', true); return; }
      await api('/api/sources/preferences', {method:'PUT', body:{category:cat, source_ids:ids}});
    }
    await loadUserSources();
    await loadAISourceStrip();
    toast('来源选择已保存');
  }catch(e){ toast(e.message, true); }
}
async function resetSourcePrefs(){
  var ok = await uiConfirm({
    kicker:'数据与来源',
    title:'恢复平台默认来源？',
    body:'你的个人资讯来源偏好将被清除，恢复为平台默认；检索来源由平台统一配置。',
    confirmText:'恢复默认',
    danger:true,
    icon:'↺'
  });
  if(!ok) return;
  try{
    await api('/api/sources/preferences', {method:'PUT', body:{category:'news', source_ids:[]}});
    await loadUserSources(); await loadAISourceStrip(); toast('已恢复平台默认来源');
  }catch(e){ toast(e.message, true); }
}
function srcSelectedNames(catId){
  var cat = srcCat(catId); if(!cat) return '平台默认';
  var names = (cat.sources||[]).filter(function(s){return s.selected}).map(function(s){return s.name});
  return names.length ? names.join(' / ') : '平台默认';
}
function srcPlatformNames(catId){
  var cat = srcCat(catId); if(!cat) return '平台统一';
  var names = (cat.sources||[]).map(function(s){return s.name;}).filter(Boolean);
  return names.length ? names.join(' / ') : '平台统一';
}
async function loadAISourceStrip(){
  var host = $('aiSourceStrip'); if(!host) return;
  try{
    if(!S.sourceCatalog) S.sourceCatalog = await api('/api/sources/catalog');
    var q = S.sourceCatalog.last_quote || {};
    var quote = q.source ? srcQuoteName(q.source) : '平台统一';
    var qstate = q.source ? (q.mixed ? '多源混合' : '实时') : '待调用';
    var llm = srcCat('llm'); var model = (llm&&llm.sources&&llm.sources[0])||null;
    var selected = (S.me && S.me.llm) || {};
    var activeSource = String(selected.active_source || 'none');
    var activeName = String(selected.active_model_name || '').trim();
    var platform = S.sourceCatalog.llm_platform || {};
    var modelLabel, modelState;
    if(activeSource === 'user'){
      modelLabel = activeName || '我的大模型'; modelState = '个人配置';
    }else if(activeSource === 'platform'){
      modelLabel = activeName || platform.model || '平台模型'; modelState = '平台模型';
    }else if(platform.configured){
      modelLabel = platform.model || '平台默认大模型'; modelState = '已配置';
    }else{
      modelLabel = '规则引擎'; modelState = '未配置大模型';
    }
    host.innerHTML = '<span class="src-chip"><i>行情</i><b>'+logEsc(quote)+'</b><em>'+logEsc(qstate)+'</em></span>'+
      '<span class="src-chip"><i>资讯</i><b>'+logEsc(srcSelectedNames('news'))+'</b></span>'+
      '<span class="src-chip"><i>检索</i><b>'+logEsc(srcPlatformNames('search'))+'</b></span>'+
      '<span class="src-chip"><i>模型</i><b>'+logEsc(modelLabel)+'</b><em>'+logEsc(modelState)+'</em></span>';
  }catch(e){ host.innerHTML='<span>数据来源状态暂不可用</span>'; }
}

/* ==================== 资讯中心 v4.17 ==================== */
function newsSafeUrl(u){
  u = String(u || '');
  return /^https?:\/\//i.test(u) ? u : '';
}
function newsWhen(n){
  return n.time || n.published_at || '';
}
function newsRelClass(v){
  v = Number(v) || 0;
  if(v >= 85) return 'hi';
  if(v >= 70) return 'mid';
  return 'lo';
}
function newsKey(n){
  return String((n && (n.key || n.fingerprint)) || ((n && n.url || '') + '|' + (n && n.title || '')));
}
function newsAllItems(){
  var feed = S.newsFeed || {};
  if((feed.items || []).length) return feed.items.slice();
  var seen = {}, out = [];
  (feed.sections || []).forEach(function(sec){
    (sec.items || []).forEach(function(n){
      var k = newsKey(n);
      if(seen[k]) return;
      seen[k] = 1; out.push(n);
    });
  });
  return out;
}
function newsFind(key){
  var items = newsAllItems();
  for(var i=0;i<items.length;i++){ if(newsKey(items[i]) === String(key)) return items[i]; }
  return null;
}
function newsIsRead(n){
  return !!(n && n.read) || !!(S.newsReads && S.newsReads[newsKey(n)]);
}
function newsMatch(n, q){
  if(!q) return true;
  q = q.toLowerCase();
  var hay = [n.title, n.summary, n.source, n.provider, n.category_label].concat(n.tags || []).concat(n.concepts || []).join(' ').toLowerCase();
  return hay.indexOf(q) >= 0;
}
function newsTab(id){
  S.newsTab = id || 'all';
  renderNews();
}
function newsOnSearch(v){
  S.newsQuery = String(v || '').trim();
  renderNews();
}
function newsExpand(id){
  S.newsExpanded = S.newsExpanded || {};
  S.newsExpanded[id] = !S.newsExpanded[id];
  renderNews();
}
function newsSetSort(v){
  S.newsSort = v || 'reliable';
  loadNews(false);
}
function newsToggle(k, on){
  if(k === 'personal') S.newsPersonal = !!on;
  if(k === 'unread') S.newsUnread = !!on;
  loadNews(false);
}
function newsFlag(n, cls, text){
  return '<span class="nr-flag ' + cls + '">' + logEsc(text) + '</span>';
}
function newsRowHtml(n){
  var key = newsKey(n), read = newsIsRead(n);
  var title = logEsc(n.title || '（无标题）');
  var rel = Number(n.reliability) || 0;
  var stocks = (n.related_stocks || []).slice(0, 2).map(function(s){
    return '<span class="nr-stock">' + logEsc(s.name || s.code || '') + '</span>';
  }).join('');
  var concepts = (n.concepts || []).slice(0, 2).map(function(c){
    return '<span class="nr-concept">' + logEsc(c) + '</span>';
  }).join('');
  var senti = Number(n.sentiment) || 0;
  var sentiTag = Math.abs(senti) >= 0.1 ? '<span class="nr-senti">情绪 ' + (senti > 0 ? '+' : '') + senti.toFixed(1) + '</span>' : '';
  var flags = '';
  if(n.pinned) flags += newsFlag(n, 'pin', '置顶');
  if(n.risk_level && n.risk_level !== 'low') flags += newsFlag(n, 'risk', n.risk_label || '风险');
  if(read) flags += newsFlag(n, 'read', '已读');
  var inner = '<div class="nr-top"><span class="nr-cat">' + logEsc(n.category_label || n.category || '资讯') + '</span>' +
    (n.tier_label ? '<span class="nr-tier">' + logEsc(n.tier_label) + '</span>' : '') + flags +
    '<span class="nr-time">' + logEsc(newsWhen(n)) + '</span></div>' +
    '<div class="nr-title">' + title + '</div>' +
    (n.summary ? '<div class="nr-sum">' + logEsc(n.summary) + '</div>' : '') +
    '<div class="nr-foot"><span class="nr-source">' + logEsc(n.source || n.provider || '媒体') + '</span>' +
    '<span class="nr-rel ' + newsRelClass(rel) + '">可靠性 ' + Math.round(rel) + '</span>' +
    (n.corroborated > 1 ? '<span class="nr-corr">多源核验 ×' + n.corroborated + '</span>' : '') +
    stocks + concepts + sentiTag + '<span class="nr-open">阅读 ›</span></div>';
  return '<a class="news-row ' + (read ? 'read' : 'unread') + '" href="' + logEsc(newsSafeUrl(n.url) || '#') + '" data-nk="' + logEsc(key) + '" onclick="newsOpen(event,this)">' + inner + '</a>';
}
function newsSectionCard(sec, titleOverride){
  var rows = (sec.items || []);
  var q = S.newsQuery || '';
  if(q) rows = rows.filter(function(n){ return newsMatch(n, q); });
  var total = rows.length;
  var expanded = !!(S.newsExpanded && S.newsExpanded[sec.id]);
  var limit = (S.newsTab === 'all' && !titleOverride && !expanded) ? 5 : total;
  var shown = rows.slice(0, limit);
  var sub = sec.subtitle || '';
  var h = '<div class="card news-sec"><div class="news-sec-head"><h3><span class="dot"></span>' +
    logEsc(titleOverride || sec.title || '资讯') + '<span class="news-sec-count">' + total + '</span></h3>' +
    '<span class="news-sec-sub">' + logEsc(sub) + '</span></div><div class="news-sec-list">';
  if(!shown.length){
    h += '<div class="news-empty-card">本板块暂无符合条件的新资讯。</div>';
  } else {
    shown.forEach(function(n){ h += newsRowHtml(n); });
  }
  h += '</div>';
  if(!titleOverride && S.newsTab === 'all' && !expanded && rows.length > shown.length){
    h += '<div class="news-sec-more"><button class="btn btn-ghost mini" onclick="newsExpand(\'' + logEsc(sec.id) + '\')">展开剩余 ' + (rows.length - shown.length) + ' 条</button></div>';
  }
  h += '</div>';
  return h;
}
function renderNewsStatus(feed){
  var host = $('newsStatus'); if(!host) return;
  var labels = {reliable:'最可靠优先', latest:'最新优先', corroborated:'多源确认优先'};
  var parts = ['<span>排序 <b>' + logEsc(labels[feed.sort || S.newsSort] || '最可靠优先') + '</b></span>',
    '<span>未读 <b>' + (feed.unread_count || 0) + '</b> / ' + (feed.read_count || 0) + ' 已读</span>'];
  if(feed.personalized_count) parts.push('<span>自选命中 <b>' + feed.personalized_count + '</b></span>');
  if(feed.personal) parts.push('<span>已启用自选优先</span>');
  if(feed.unread_only) parts.push('<span>只看未读</span>');
  if(feed.preferred_fallback) parts.push('<span style="color:var(--gold)">所选来源暂无资讯，已回退平台其他来源</span>');
  host.innerHTML = parts.join('');
}
function renderNewsEvents(feed){
  var host = $('newsEvents'); if(!host) return;
  var allEvents = feed.events || [];
  var events = allEvents.slice(0, 8);
  var h = '<div class="np-head"><h3><span class="dot"></span>事件簇时间线</h3><span class="np-sub">跨媒体演进 · 共 ' + allEvents.length + ' 簇</span></div>';
  if(!events.length){
    h += '<div class="news-empty-card">暂未聚合到跨媒体事件；需要同一关联股票或同一标题主题出现多条资讯。</div>';
  } else {
    events.forEach(function(ev){
      h += '<div class="news-event" onclick="newsOpenEvent(\'' + logEsc(ev.id) + '\')"><span class="ne-dot"></span><div><div class="ne-title">' + logEsc(ev.title || '事件') + '</div>' +
        '<div class="ne-meta"><span>' + logEsc(ev.category_label || ev.category || '综合') + '</span><span>' + (ev.count || 0) + ' 条</span><span>' + (ev.sources || 0) + ' 源</span>' +
        '<span>情绪 ' + Math.round((ev.sentiment || 0) * 100) + '</span></div></div>' +
        '<span class="ne-time">' + logEsc(ev.last_at || '') + '</span></div>';
    });
  }
  host.innerHTML = h;
}
function renderNewsRecommended(feed){
  var host = $('newsRecommended'); if(!host) return;
  var items = (feed.recommended || []).slice(0, 8);
  var h = '<div class="np-head"><h3><span class="dot"></span>为你推荐</h3><span class="np-sub">自选 / 未读 / 可靠性</span></div><div class="news-reco">';
  if(!items.length){
    h += '<div class="news-empty-card">暂无个性化推荐；添加自选股或取消只看未读后再试。</div>';
  } else {
    items.forEach(function(n, i){
      h += '<div class="news-reco-row" data-nk="' + logEsc(newsKey(n)) + '" onclick="newsOpen(event,this)"><span class="nrr-no">' + newsPad(i + 1) + '</span><div>' +
        '<div class="nrr-title">' + logEsc(n.title || '') + '</div><div class="nrr-meta"><span>' + logEsc(n.source || '') + '</span><span>' + logEsc(newsWhen(n)) + '</span>' +
        (n.personalized ? '<span style="color:var(--cyan)">自选</span>' : '') + '</div></div></div>';
    });
  }
  h += '</div>';
  host.innerHTML = h;
}
function renderNewsChannels(feed){
  var host = $('newsChannels'); if(!host) return;
  var channels = feed.channels || [];
  if(!channels.length){
    host.innerHTML = '<div class="hint">独立频道暂未生成，稍后随巡检更新。</div>';
    return;
  }
  host.innerHTML = channels.map(function(sec){
    var rows = (sec.items || []).slice(0, 5);
    var h = '<div class="news-channel"><div class="nc-head"><b>' + logEsc(sec.title || '频道') + '</b><span>' + (sec.count || rows.length) + '</span></div>';
    if(!rows.length) h += '<div class="hint">暂无条目</div>';
    rows.forEach(function(n){
      h += '<div class="nc-row" data-nk="' + logEsc(newsKey(n)) + '" onclick="newsOpen(event,this)"><time>' + logEsc(newsWhen(n)) + '</time>' + logEsc(n.title || '') + '</div>';
    });
    h += '</div>';
    return h;
  }).join('');
}
function renderNews(){
  var feed = S.newsFeed;
  var statsHost = $('newsStats'), tabsHost = $('newsTabs'), secHost = $('newsSections');
  if(!statsHost || !tabsHost || !secHost) return;
  if(!feed){
    statsHost.innerHTML = '';
    tabsHost.innerHTML = '';
    secHost.innerHTML = '<div class="hint">正在拉取多源资讯…</div>';
    return;
  }
  var stats = feed.stats || {};
  if(!S.newsTab) S.newsTab = 'all';
  var sectionIds = (feed.sections || []).map(function(s){ return s.id; });
  if(S.newsTab !== 'all' && sectionIds.indexOf(S.newsTab) < 0) S.newsTab = 'all';
  statsHost.innerHTML =
    '<div class="card kpi cyan"><div class="glow"></div><div class="k">聚合资讯</div><div class="v">' + (stats.total || 0) + '</div><div class="s">去重后条目 / ' + (stats.sections || 0) + ' 个板块</div></div>' +
    '<div class="card kpi up"><div class="glow"></div><div class="k">来源健康</div><div class="v">' + (stats.sources_ok || 0) + '/' + (stats.sources_total || 0) + '</div><div class="s">本次巡检可用来源</div></div>' +
    '<div class="card kpi gold"><div class="glow"></div><div class="k">多源核验</div><div class="v">' + (stats.corroborated || 0) + '</div><div class="s">至少两家媒体相互印证</div></div>' +
    '<div class="card kpi purple"><div class="glow"></div><div class="k">平均可靠性</div><div class="v">' + Math.round(stats.avg_reliability || 0) + '</div><div class="s">30 分钟内 ' + (stats.fresh_30m || 0) + ' 条 · 来源覆盖 ' + Math.round(stats.coverage_pct || 0) + '%</div></div>' +
    '<div class="card kpi cyan"><div class="glow"></div><div class="k">未读 / 已读</div><div class="v">' + (feed.unread_count || 0) + '<small style="font-size:12px;color:var(--dim)"> / ' + (feed.read_count || 0) + '</small></div><div class="s">点击标题阅读即自动标记</div></div>';

  renderNewsStatus(feed);
  renderNewsEvents(feed);
  renderNewsRecommended(feed);
  renderNewsChannels(feed);

  var sections = feed.sections || [];
  var sectionTotal = 0;
  sections.forEach(function(s){ sectionTotal += (s.count || (s.items || []).length); });
  var tabs = [{id:'all', title:'板块精选', count:sectionTotal}].concat(sections.map(function(s){ return {id:s.id, title:s.title, count:s.count || (s.items||[]).length}; }));
  tabsHost.innerHTML = tabs.map(function(t){
    return '<button class="' + (S.newsTab === t.id ? 'on' : '') + '" onclick="newsTab(\'' + logEsc(t.id) + '\')">' + logEsc(t.title) + '<b>' + t.count + '</b></button>';
  }).join('');

  var q = S.newsQuery || '';
  if(q){
    var hits = newsAllItems().filter(function(n){ return newsMatch(n, q); });
    secHost.innerHTML = newsSectionCard({id:'search', title:'搜索结果 · “' + q + '”', items:hits}, '搜索结果 · “' + q + '”');
  } else if(S.newsTab === 'all'){
    secHost.innerHTML = sections.map(function(s){ return newsSectionCard(s, ''); }).join('') ||
      '<div class="news-empty-card">暂无可展示资讯。</div>';
  } else {
    var one = sections.filter(function(s){ return s.id === S.newsTab; })[0];
    secHost.innerHTML = one ? newsSectionCard(one, '') : '<div class="news-empty-card">板块暂不可用。</div>';
  }

  var srcHost = $('newsSourcePanel');
  if(srcHost){
    var sources = feed.sources || [];
    var srcSub = feed.generated_at ? ('生成于 ' + feed.generated_at) : '等待巡检';
    srcHost.innerHTML = '<div class="news-src-head"><h3><span class="dot"></span>来源可靠性</h3><span class="news-src-sub">' + logEsc(srcSub) + ' · 自动巡检</span></div>' +
      '<div class="auto-grid news-src-grid">' + sources.map(function(s){
        var maxItems = 1;
        sources.forEach(function(x){ if((x.items||0) > maxItems) maxItems = x.items; });
        var pct = s.ok ? Math.max(12, Math.round((s.items || 0) / maxItems * 100)) : 0;
        return '<div class="news-src"><div class="ns-top"><span class="ns-dot ' + (s.ok ? 'ok' : '') + '"></span><b>' + logEsc(s.name || s.source_id) + '</b></div>' +
          '<div class="ns-meta"><span>' + logEsc(s.provider || '') + '</span><span>' + logEsc(s.tier_label || '') + '</span>' +
          '<span>' + (s.items || 0) + ' 条</span><span>' + (s.latency_ms || 0) + 'ms</span></div>' +
          '<div class="ns-bar"><i style="width:' + pct + '%"></i></div>' +
          (!s.ok && s.error ? '<div class="ns-err">' + logEsc(s.error) + '</div>' : '') + '</div>';
      }).join('') + '</div>';
  }
}
function newsPad(n){ return (n < 10 ? '0' : '') + String(n || 0); }
function newsTick(){
  var el = $('newsCountdown'); if(!el) return;
  if(!S.newsNextAt){ el.innerText = '--:--'; return; }
  var sec = Math.max(0, Math.ceil((S.newsNextAt - Date.now()) / 1000));
  if(sec <= 0){
    el.innerText = S.newsLoading ? '刷新中…' : '即将刷新';
    if(!S.newsLoading && S.screen === 'news' && document.visibilityState !== 'hidden') loadNews();
    return;
  }
  el.innerText = '距刷新 ' + newsPad(Math.floor(sec / 60)) + ':' + newsPad(sec % 60);
}
function newsLoadError(e){
  var host = $('newsSections');
  if(host && !S.newsFeed) host.innerHTML = '<div class="news-empty-card">' + logEsc(e.message || e) + '</div>';
  if($('newsStatus')) $('newsStatus').innerHTML = '<span style="color:#ffb0b8">资讯加载失败：' + logEsc(e.message || e) + '</span> · 可点「立即刷新」重试';
    toast('资讯加载失败：' + (e.message || e), true);
}
async function loadNews(force){
  if(S.newsLoading && !force) return;
  S.newsLoading = true;
  try{
    var qs = ['sort=' + encodeURIComponent(S.newsSort || 'reliable'), 'personal=' + (S.newsPersonal === false ? '0' : '1')];
    if(S.newsUnread) qs.push('unread=1');
    if(force) qs.push('force=1');
    qs.push('_=' + Date.now());
    var r = await api('/api/news?' + qs.join('&'));
    S.newsFeed = r;
    S.news = r.items || [];
    S.newsPreferred = r.preferred || '';
    S.newsReads = S.newsReads || {};
    (r.items || []).forEach(function(n){ if(n.read) S.newsReads[newsKey(n)] = true; });
    S.newsNextAt = Date.now() + (Number(r.refresh_sec) || 60) * 1000;
    renderNews(); newsTick();
    try{ renderTradeNews(); }catch(e){}
  }catch(e){
    newsLoadError(e);
  }finally{
    S.newsLoading = false;
    newsTick();
  }
}
async function newsMarkRead(n){
  var key = newsKey(n);
  if(!key || newsIsRead(n)) return;
  S.newsReads = S.newsReads || {};
  S.newsReads[key] = true;
  n.read = true;
  if(S.newsFeed){
    S.newsFeed.read_count = (S.newsFeed.read_count || 0) + 1;
    S.newsFeed.unread_count = Math.max(0, (S.newsFeed.unread_count || 0) - 1);
  }
  try{
    await api('/api/news/read', {method:'POST', body:{keys:[key], read:true}});
  }catch(e){}
  renderNews();
}
function newsMetaHtml(n){
  var rel = Number(n.reliability) || 0;
  return '<span>' + logEsc(n.source || n.provider || '媒体') + '</span><span>' + logEsc(nsWhenFix(n)) + '</span>' +
    '<span class="nr-rel ' + newsRelClass(rel) + '">可靠性 ' + Math.round(rel) + '</span>' +
    (n.corroborated > 1 ? '<span class="nr-corr">多源 ×' + n.corroborated + '</span>' : '') +
    (n.category_label ? '<span>' + logEsc(n.category_label) + '</span>' : '');
}
function nsWhenFix(n){ return n.time || n.published_at || ''; }
function newsArticleHtml(n, a, warning, degraded){
  var url = newsSafeUrl(n.url);
  var titleText = String(n.title || '');
  var latin = (titleText.match(/[A-Za-z]/g) || []).length;
  var han = (titleText.match(/[\u4e00-\u9fff]/g) || []).length;
  var isEN = latin >= 10 && han < 2;
  var h = '<h4><span class="dot"></span>资讯正文<button class="modal-close" onclick="closeModal()">×</button></h4>' +
    '<div class="na-meta">' + newsMetaHtml(n) + '</div>' +
    '<h3 class="na-title" id="naTitle">' + logEsc(n.title || '') + '</h3>' +
    '<div class="na-sum" id="naSummary">' + logEsc((a && a.summary) || n.summary || '暂无摘要') + '</div>' +
    '<div class="na-body" id="naBody">' + logEsc((a && a.body) || n.summary || '暂无正文') + '</div>' +
    (warning ? '<div class="na-warn">' + logEsc(warning) + '</div>' : '') +
    '<div class="na-actions">' +
      (url ? '<a class="btn btn-ghost mini" href="' + logEsc(url) + '" target="_blank" rel="noopener noreferrer">打开原文 ↗</a>' : '') +
      (isEN ? '<button class="btn btn-ghost mini" id="naTranslateBtn" onclick="newsTranslateModal()">翻译为中文</button>' : '') +
      '<button class="btn btn-ghost mini" onclick="closeModal()">关闭</button></div>';
  return h;
}
async function newsOpen(ev, el){
  if(ev) ev.preventDefault();
  var key = el && el.getAttribute('data-nk');
  var n = newsFind(key);
  if(!n) return;
  try{
    openModal(newsArticleHtml(n, null, '', false), 'news-article-modal');
  }catch(e){}
  if(!newsIsRead(n)) newsMarkRead(n);
  try{
    var a = await api('/api/news/article?key=' + encodeURIComponent(newsKey(n)) + '&url=' + encodeURIComponent(n.url || ''), {timeoutMs:60000});
    if(!a || a.ok === false) throw new Error((a && a.error) || '正文加载失败');
    var card = $('aglModalCard');
    if(card && card.classList.contains('news-article-modal')){
      card.innerHTML = newsArticleHtml(n, a.article || {}, a.warning || '', !!a.degraded);
      S.newsModalArticle = n;
      S.newsModalArticleData = a.article || {};
    }
  }catch(e){
    var card = $('aglModalCard');
    if(card && card.classList.contains('news-article-modal')){
      card.innerHTML = newsArticleHtml(n, {summary:n.summary, body:n.summary}, '正文抓取失败，已显示列表摘要：' + (e.message || e), true);
      S.newsModalArticle = n;
      S.newsModalArticleData = {summary:n.summary, body:n.summary};
    }
  }
}
async function newsTranslateModal(){
  var n = S.newsModalArticle; if(!n) return;
  var btn = $('naTranslateBtn'); if(btn){ btn.disabled = true; btn.innerText = '翻译中…'; }
  try{
    var r = await api('/api/news/translate', {method:'POST', body:{title:n.title || '', summary:(S.newsModalArticleData && S.newsModalArticleData.summary) || n.summary || ''}, timeoutMs:120000});
    if($('naTitle')) $('naTitle').innerText = r.title || n.title || '';
    if($('naSummary')) $('naSummary').innerText = r.summary || n.summary || '';
    if(btn){ btn.innerText = r.engine === 'llm' ? '已由大模型翻译' : '已术语级翻译'; }
    if(r.warning) toast(r.warning, false);
  }catch(e){
    if(btn){ btn.disabled = false; btn.innerText = '翻译为中文'; }
    toast('翻译失败：' + e.message, true);
  }
}
function newsOpenEvent(id){
  var feed = S.newsFeed || {};
  var ev = (feed.events || []).filter(function(x){ return String(x.id) === String(id); })[0];
  if(!ev) return;
  var h = '<h4><span class="dot"></span>事件簇时间线<button class="modal-close" onclick="closeModal()">×</button></h4>' +
    '<div class="na-title">' + logEsc(ev.title || '') + '</div><div class="na-meta"><span>' + logEsc(ev.category_label || '') + '</span><span>' + (ev.count || 0) + ' 条</span><span>' + (ev.sources || 0) + ' 家媒体</span></div><div class="na-body">';
  (ev.items || []).forEach(function(n){
    h += '<div style="padding:7px 0;border-bottom:1px dashed var(--line)"><span style="font:500 12px var(--mono);color:var(--dim)">' + logEsc(nsWhenFix(n)) + '</span> ' +
      '<span style="color:var(--muted)">' + logEsc(n.source || '') + '</span><br><a href="#" data-nk="' + logEsc(newsKey(n)) + '" onclick="newsOpen(event,this)" style="color:var(--text);text-decoration:none">' + logEsc(n.title || '') + '</a></div>';
  });
  h += '</div><div class="na-actions"><button class="btn btn-ghost mini" onclick="closeModal()">关闭</button></div>';
  openModal(h, 'news-article-modal');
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
      '<div class="task-xp">+' + x.xp + ' XP</div></div>';
  });
  h += '<div class="hint">任务每日 00:00 重置；XP 累计决定段位，不影响交易权限与排名。</div></div>' +
    '<div class="modal-actions"><button onclick="closeModal()">关闭</button><button class="primary" onclick="closeModal();go(\'rank\')">查看天梯</button></div>';
  openModal(h);
}

function applyTasksPayload(data){
  S.tasks = data;
  renderTaskChip();
  if(typeof updateTier === 'function') updateTier();
  try{ renderHomeRace(); }catch(e){}
}
async function loadTasks(){
  try{ applyTasksPayload(await api('/api/me/tasks')); }catch(e){}
}

async function markRankViewed(){
  try{
    S.tasks = await api('/api/me/tasks', {method:'POST', body:{action:'view_rank'}});
    renderTaskChip(); updateTier();
  }catch(e){}
}

/* ==================== 天梯 ==================== */
function applyRankPayload(r){
  r = r || {};
  S.myRank = r.mine;
    S.rankRows = r.rows || [];
    S.rankDate = r.date || '';
    S.rankMinEquity = Number(r.min_equity || 0);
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
        '<div class="nm">' + logEsc(x.nickname||('玩家'+x.user_id)) + (x.user_id===S.me.user.id?' <span class="tag">我</span>':'') + (x.abnormal?' <span class="tag down">异常</span>':'') + '</div>' +
        '<div class="ret ' + cls(x.day_return) + '">' + pct(x.day_return) + '</div>' +
        '<div class="eq">¥' + fmtShort(x.equity) + ' · ' + x.trades_count + ' 笔</div></div>';
    });
    $('podium').innerHTML = pod || '<div class="hint" style="grid-column:1/-1;text-align:center;padding:20px">今日尚无上榜玩家，15:05 结算后生成榜单</div>';
    var th = '';
    rows.forEach(function(x){
      th += '<tr><td>' + (x.rank<=3 ? medals[x.rank-1] : x.rank) + '</td>' +
        '<td>' + logEsc(x.nickname||('玩家'+x.user_id)) + (x.user_id===S.me.user.id?' <span class="tag">我</span>':'') + (x.abnormal?' <span class="tag down">异常</span>':'') + '</td>' +
        '<td class="num">¥' + fmt(x.equity,0) + '</td>' +
        '<td><span class="chg ' + cls(x.day_return) + '">' + pct(x.day_return) + '</span></td>' +
        '<td class="num">' + x.trades_count + '</td></tr>';
    });
    $('rankTable').innerHTML = th || uiEmptyRow(5, '暂无上榜数据', '今日 15:05 结算后生成排名；资产未达门槛不会上榜。');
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
    try{ renderHomeRace(); }catch(e){}
}
async function loadRank(){
  try{ applyRankPayload(await api('/api/rank')); }catch(e){}
}

/* ==================== 设置 ==================== */
function applyRiskUI(r){
  if(!RISK_MODE_INFO[r]) r = 'balanced';
  S.risk = r;
  ['#riskSeg', '#aiRiskSeg'].forEach(function(sel){
    document.querySelectorAll(sel + ' button').forEach(function(b){
      var on = b.dataset.r === r;
      b.className = on ? 'on' : '';
      b.setAttribute('aria-pressed', on ? 'true' : 'false');
    });
  });
  var info = RISK_MODE_INFO[r] || RISK_MODE_INFO.balanced;
  var rh = $('riskSegHint'); if(rh) rh.innerText = info.desc;
  var ah = $('aiRiskHint'); if(ah) ah.innerText = info.desc;
}
function pickRisk(r, silent){
  if(!RISK_MODE_INFO[r]) r = 'balanced';
  applyRiskUI(r);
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
    var res = await api('/api/me', {method:'POST', body:{nickname:$('stNick').value.trim(), avatar:avatar, risk_level:S.risk}});
    var canceled = (res && res.canceled_orders) || 0;
    toast('资料已保存' + (canceled ? '，已撤销 ' + canceled + ' 笔未成交买单' : '')); await loadMe();
  }catch(e){ toast(e.message, true); }
}
function changePwd(){
  openModal('<h4><span class="dot"></span>修改密码<button class="modal-close" onclick="closeModal()">×</button></h4>' +
    '<div class="modal-body">' +
    '<div class="field"><label>当前密码</label><input class="input" id="pwdCur" type="password" autocomplete="current-password"></div>' +
    '<div class="field"><label>新密码（6-128 位）</label><input class="input" id="pwdNew" type="password" autocomplete="new-password"></div>' +
    '<div class="field"><label>确认新密码</label><input class="input" id="pwdNew2" type="password" autocomplete="new-password"></div>' +
    '<div class="hint">修改成功后，其他设备上的登录会立即失效；本设备会保持登录。</div></div>' +
    '<div class="modal-actions"><button onclick="closeModal()">取消</button><button class="primary" onclick="submitChangePwd()">确认修改</button></div>',
    'confirm-card');
  setTimeout(function(){ if($('pwdCur')) $('pwdCur').focus(); }, 30);
}
async function submitChangePwd(){
  var cur = ($('pwdCur') || {}).value || '';
  var p = ($('pwdNew') || {}).value || '';
  var p2 = ($('pwdNew2') || {}).value || '';
  if(!cur){ toast('请输入当前密码', true); return; }
  if(p.length < 6){ toast('密码至少6位', true); return; }
  if(p2 !== p){ toast('两次输入的密码不一致', true); return; }
  try{
    await api('/api/me', {method:'POST', body:{current_password:cur, password:p}});
    closeModal();
    toast('密码已修改，其他设备已退出登录');
  }catch(e){ toast(e.message, true); }
}
async function doFund(){
  var amt = +$('fundAmt').value || 0;
  if(!amt){ toast('请输入追加注资金额', true); return; }
  try{ await api('/api/fund', {method:'POST', body:{amount:amt}}); toast('追加资金成功'); await loadMe(); await loadData(true); await refreshAll(); }
  catch(e){ toast(e.message, true); }
}
async function doWithdraw(){
  var amt = +$('fundAmt').value || 0;
  if(!amt){ toast('请输入提现金额', true); return; }
  try{ await api('/api/withdraw', {method:'POST', body:{amount:amt}}); toast('提现成功'); await loadMe(); await loadData(true); await refreshAll(); }
  catch(e){ toast(e.message, true); }
}
function setMotion(on){
  localStorage.setItem('agl_motion', on ? '1' : '0');
  document.documentElement.classList.toggle('reduce-motion', !on);
  var seg = $('motionSeg');
  if(seg){ seg.querySelectorAll('button').forEach(function(x){ x.className = (+x.dataset.v === on ? 'on' : ''); }); }
}

/* ==================== 投资报表 ==================== */
/* ---------- 复盘 ---------- */
var DR = {items:[], date:''};
function drTagOf(text){
  var s = String(text || '').trim();
  if(/^持仓/.test(s)) return ['持仓', 'hold'];
  if(/^前日决策/.test(s)) return ['前日决策', 'prev'];
  if(/^T\+1/i.test(s)) return ['T+1', 't1'];
  if(/^下一交易日/.test(s)) return ['次日', 'next'];
  return null;
}
function drList(arr, emptyText, mode, listId, collapseAt){
  arr = arr || [];
  if(!arr.length) return '<div class="dr-empty-inline">' + repEsc(emptyText) + '</div>';
  mode = mode || '';
  var isNum = mode.indexOf('num') >= 0;
  var isWarn = mode.indexOf('warn') >= 0;
  var isDot = mode.indexOf('dot') >= 0;
  var canCollapse = collapseAt && arr.length > collapseAt;
  var h = '<div class="dr-list' + (isDot ? ' dr-list-2col' : '') + (canCollapse ? ' collapsed' : '') + '"' + (listId ? ' id="' + listId + '"' : '') + '>';
  for(var i = 0; i < arr.length; i++){
    var txt = String(arr[i] == null ? '' : arr[i]);
    var tag = drTagOf(txt);
    var left = '';
    if(isNum) left = '<span class="dr-dot' + (mode.indexOf('gold') >= 0 ? ' gold' : '') + '">' + (i + 1) + '</span>';
    else if(isWarn) left = '<span class="dr-dot warn">!</span>' + (tag ? '<span class="dr-tag ' + tag[1] + '">' + repEsc(tag[0]) + '</span>' : '');
    else if(tag) left = '<span class="dr-tag ' + tag[1] + '">' + repEsc(tag[0]) + '</span>';
    else if(isDot) left = '<span class="dr-dot">•</span>';
    h += '<div class="dr-item">' + left + '<span class="dr-txt">' + repEsc(txt) + '</span></div>';
  }
  h += '</div>';
  if(canCollapse) h += '<button class="dr-more" type="button" onclick="drToggleList(this,\'' + listId + '\')">展开全部 ' + arr.length + ' 条 ▾</button>';
  return h;
}
function drToggleList(btn, id){
  var el = $(id); if(!el) return;
  var collapsed = el.classList.toggle('collapsed');
  btn.innerText = collapsed ? ('展开全部 ' + el.children.length + ' 条 ▾') : '收起 ▴';
}
function drKpi(k, v, cls, sub){
  return '<div class="dr-kpi ' + (cls || '') + '"><div class="k">' + repEsc(k) + '</div><div class="v">' + v + '</div>' + (sub ? '<div class="s">' + repEsc(sub) + '</div>' : '') + '</div>';
}
function drStat(label, value, sub, cls){
  return '<span class="dr-stat' + (cls ? ' ' + cls : '') + '"><em>' + repEsc(label) + '</em><b title="' + repEsc(value) + '">' + repEsc(value) + '</b>' + (sub ? '<small>' + repEsc(sub) + '</small>' : '') + '</span>';
}
function drPick(date){
  if(!date) return;
  DR.date = date;
  loadDailyReview(date);
}
function openDailyReview(date){
  DR.date = date || '';
  go('daily');
}
async function loadReviewArchive(){
  var host = $('drArchiveList'); if(!host) return;
  try{
    var d = await api('/api/daily-review?limit=8');
    if(!d || d.ok === false) throw new Error((d && d.error) || '读取失败');
    var items = d.items || [];
    if(!items.length){
      host.innerHTML = '<div class="dr-empty-inline">暂无历史复盘记录，交易日收盘后 15:35 自动生成。</div>';
      return;
    }
    host.innerHTML = '<div class="dr-archive-list">' + items.map(function(x){
      var a = x.assessment || {};
      var biasCls = a.bias === 'bull' ? 'up' : (a.bias === 'bear' ? 'down' : 'gold');
      var biasTxt = (a.bias_label || '--') + ((a.score === null || a.score === undefined) ? '' : (' · ' + a.score + '分'));
      return '<button type="button" class="dr-archive-row" onclick="openDailyReview(\'' + repEsc(x.date || '') + '\')">'
        + '<span class="dr-archive-date">' + repEsc(x.date || '--') + '</span>'
        + '<span class="dr-archive-bias ' + biasCls + '">' + repEsc(biasTxt) + '</span>'
        + '<span class="dr-archive-sum">' + repEsc(x.summary || '') + '</span>'
        + '<span class="dr-archive-go">查看 →</span></button>';
    }).join('') + '</div>';
  }catch(e){
    host.innerHTML = '<div class="dr-empty-inline">' + repEsc(e && e.message ? e.message : '读取失败') + '</div>';
  }
}
function drRender(rv){
  var host = $('drBody'); if(!host) return;
  if(!rv){ host.innerHTML = '<div class="empty"><b>暂无复盘记录</b><span>交易日收盘后 15:35 自动生成，或等待次日开盘前补跑。</span></div>'; return; }
  var a = rv.assessment || {}, t = rv.trading || {}, d = rv.decisions || {}, da = rv.data || {}, lg = rv.logs || {};
  var biasCls = a.bias === 'bull' ? 'up' : (a.bias === 'bear' ? 'down' : 'gold');
  var biasLabel = a.bias_label || (a.bias === 'bull' ? '偏多' : (a.bias === 'bear' ? '偏空' : '震荡'));
  var scoreNum = Number(a.score);
  var scoreTxt = (a.score === null || a.score === undefined) ? '--' : String(a.score);
  var meterWidth = isFinite(scoreNum) ? Math.max(0, Math.min(100, scoreNum)) : 0;
  var confTxt = (a.confidence === null || a.confidence === undefined) ? '--' : String(a.confidence);
  var riskCls = a.risk_level === 'high' ? 'high' : (a.risk_level === 'medium' ? 'mid' : 'low');
  var pnlCls = (Number(t.day_pnl) || 0) >= 0 ? 'up' : 'down';
  var retNum = Number(t.day_ret_pct) || 0;
  var totalAssets = Number(t.total_assets) || 0, cash = Number(t.cash) || 0;
  var posCount = (t.position_count !== null && t.position_count !== undefined) ? Number(t.position_count) : ((t.positions || []).length);
  var posRatio = totalAssets > 0 ? Math.max(0, Math.min(100, ((totalAssets - cash) / totalAssets) * 100)) : 0;

  var ms = da.market_stats || null;
  var chips = '';
  if(ms && ms.up !== null && ms.up !== undefined){
    chips += '<span class="dr-chip up">涨 <b>' + (ms.up || 0) + '</b></span>'
      + '<span class="dr-chip down">跌 <b>' + (ms.down || 0) + '</b></span>'
      + '<span class="dr-chip">平 <b>' + (ms.flat || 0) + '</b></span>'
      + '<span class="dr-chip up">涨停 <b>' + (ms.limit_up || 0) + '</b></span>'
      + '<span class="dr-chip down">跌停 <b>' + (ms.limit_down || 0) + '</b></span>'
      + '<span class="dr-chip">炸板 <b>' + (ms.broken || 0) + '</b></span>'
      + '<span class="dr-chip">炸板率 <b>' + (Number(ms.broken_rate_pct) || 0).toFixed(1) + '%</b></span>'
      + '<span class="dr-chip">情绪温度 <b>' + (ms.temperature || 0) + '</b></span>';
  } else if(da.equal_weight_count){
    chips += '<span class="dr-chip">全市场等权 <b>' + (Number(da.equal_weight_pct) >= 0 ? '+' : '') + (Number(da.equal_weight_pct) || 0).toFixed(2) + '%</b></span>'
      + '<span class="dr-chip">样本 <b>' + da.equal_weight_count + '</b> 只</span>';
  } else {
    chips += '<span class="dr-chip">市场宽度数据缺失</span>';
  }
  if(da.equal_weight_count && ms && ms.up !== null && ms.up !== undefined){
    chips += '<span class="dr-chip">等权 <b>' + (Number(da.equal_weight_pct) >= 0 ? '+' : '') + (Number(da.equal_weight_pct) || 0).toFixed(2) + '%</b>（' + da.equal_weight_count + ' 只）</span>';
  }
  var gaps = (rv.status === 'partial' && (da.data_gaps || []).length) ? '<div class="dr-gap">数据缺口：' + repEsc(da.data_gaps.join('；')) + '</div>' : '';

  var hero = '<div class="dr-hero">'
    + '<div class="dr-panel">'
      + '<div class="dr-eyebrow"><span>复盘交易日 ' + repEsc(rv.date || '--') + ' · 当日摘要</span><span class="dr-badge' + (rv.status === 'partial' ? ' warn' : '') + '">' + (rv.status === 'partial' ? '部分数据' : '数据完整') + '</span></div>'
      + '<div class="dr-summary-text">' + repEsc(rv.summary || '暂无复盘摘要') + '</div>'
      + gaps
      + '<div class="dr-market">' + chips + '</div>'
    + '</div>'
    + '<div class="dr-panel dr-verdict ' + biasCls + '">'
      + '<div class="dr-verdict-top"><span>下一交易日评估</span><span>' + (rv.next_trading_date ? ('目标交易日 ' + repEsc(rv.next_trading_date)) : '') + '</span></div>'
      + '<div class="dr-verdict-main"><b>' + repEsc(biasLabel) + '</b><span class="dr-score"><b>' + repEsc(scoreTxt) + '</b><small>/100</small></span></div>'
      + '<div class="dr-meter" title="综合评分 ' + repEsc(scoreTxt) + ' / 100"><i style="width:' + meterWidth + '%"></i></div>'
      + '<div class="dr-verdict-meta"><span>置信度 <b>' + repEsc(confTxt) + '%</b></span><span>风险等级 <b class="dr-risk ' + riskCls + '">' + repEsc(a.risk_label || '--') + '</b></span></div>'
    + '</div>'
    + '</div>';

  var kpis = '<div class="dr-kpis">'
    + drKpi('总资产', '¥' + fmt(t.total_assets, 2), '', '现金 ¥' + fmt(t.cash, 2))
    + drKpi('当日盈亏', repEsc(repSignedMoney(t.day_pnl)), pnlCls, (retNum >= 0 ? '+' : '') + retNum.toFixed(2) + '% · 已实现 ' + repSignedMoney(t.realized_pnl))
    + drKpi('持仓仓位', repEsc(String(posCount)) + ' 只', '', '仓位 ' + posRatio.toFixed(1) + '% · 费用 ¥' + fmt(t.fees, 2))
    + drKpi('当日成交', (t.trade_count || 0) + ' 笔', '', '买入 ' + (t.buy_count || 0) + ' · 卖出 ' + (t.sell_count || 0))
    + '</div>';

  var modelsTxt = (da.trace_models || []).join(' / ') || '--';
  var ribbon = '<div class="dr-ribbon">'
    + drStat('自主决策', (d.total || 0) + ' 条', '执行 ' + (d.executed || 0) + ' · 未执行 ' + (d.not_executed || 0))
    + drStat('盘前参考', (d.preopen_rounds || 0) + ' 轮')
    + drStat('AI 流水', (da.traces || 0) + ' 次')
    + drStat('运行日志', (lg.total || 0) + ' 条', '错误 ' + (lg.errors || 0))
    + drStat('模型', modelsTxt, '', 'dr-model')
    + '</div>';

  var op = d.opportunity || {};
  var opRibbon = '<div class="dr-ribbon">'
    + drStat('未成交率', (Number(op.unfilled_rate_pct) || 0).toFixed(1) + '%', '成交 ' + (op.filled_orders || 0) + ' / 委托 ' + (op.total_orders || 0) + ' 笔')
    + drStat('信号失效撤单率', (Number(op.signal_cancel_rate_pct) || 0).toFixed(1) + '%', '信号失效/跌破止损撤单 ' + (op.signal_cancel_orders || 0) + ' 笔')
    + drStat('空仓时间占比', (Number(op.idle_days_pct) || 0).toFixed(1) + '%', '收盘空仓 ' + (op.idle_days || 0) + '/' + (op.ledger_days || 0) + ' 交易日（日频）')
    + drStat('错过候选后续1日', (Number(op.missed_follow_return_pct) > 0 ? '+' : '') + (Number(op.missed_follow_return_pct) || 0).toFixed(2) + '%', '未成交/过期买单 ' + (op.missed_buy_orders || 0) + ' 笔')
    + '</div>';

  var keyPoints = a.key_points || [], actionPlan = a.action_plan || [], constraints = a.constraints || [], watchItems = a.watch_items || [];
  var mainGrid = '<div class="dr-main-grid">'
    + '<section class="dr-sec"><div class="dr-sec-h"><span class="dot"></span>关键要点<span class="cnt">' + keyPoints.length + ' 条</span></div>'
      + drList(keyPoints, '暂无要点', 'num', 'drKeyList', 8) + '</section>'
    + '<div class="dr-side-stack">'
      + '<section class="dr-sec"><div class="dr-sec-h"><span class="dot gold"></span>次日操作计划<span class="cnt">' + actionPlan.length + ' 条</span></div>'
        + drList(actionPlan, '暂无计划', 'num gold', 'drPlanList', 0) + '</section>'
      + '<section class="dr-sec"><div class="dr-sec-h"><span class="dot warn"></span>约束条件<span class="cnt">' + constraints.length + ' 条</span></div>'
        + drList(constraints, '暂无约束', 'warn', 'drConstraintsList', 0) + '</section>'
    + '</div>'
    + '</div>';

  var watchSec = '<section class="dr-sec" style="margin-top:12px"><div class="dr-sec-h"><span class="dot purple"></span>关注事项<span class="cnt">' + watchItems.length + ' 条</span></div>'
    + drList(watchItems, '暂无关注事项', 'dot', 'drWatchList', 6) + '</section>';

  var trigLabel = ({auto:'自动调度', manual:'手动触发'})[rv.trigger] || rv.trigger;
  var foot = '<div class="dr-foot"><span>复盘生成时间 ' + repEsc(rv.generated_at || '--') + '</span>' + (rv.trigger ? ('<span>触发方式 ' + repEsc(trigLabel) + '</span>') : '') + '</div>';

  host.innerHTML = hero + kpis + ribbon + opRibbon + mainGrid + watchSec + foot;
}
async function loadDailyReview(date){
  var host = $('drBody'); if(!host) return;
  try{
    var qs = date ? ('/api/daily-review?date=' + encodeURIComponent(date)) : '/api/daily-review?limit=15';
    var d = await api(qs);
    if(!d || !d.ok){ host.innerHTML = '<div class="empty"><b>暂无复盘记录</b><span>' + repEsc((d && d.error) || '交易日收盘后 15:35 自动生成') + '</span></div>'; return; }
    if(date){ DR.date = date; drRender(d.review); return; }
    DR.items = d.items || [];
    var sel = $('drDateSel');
    if(sel){
      sel.innerHTML = DR.items.map(function(x){ return '<option value="' + repEsc(x.date) + '">' + repEsc(x.date) + ' · ' + repEsc(x.status === 'partial' ? '部分数据' : '完整') + '</option>'; }).join('');
      if(DR.date && DR.items.some(function(x){ return x.date === DR.date; })) sel.value = DR.date;
      else if(DR.items.length){ DR.date = DR.items[0].date; sel.value = DR.date; }
    }
    var rv = DR.items.length ? (d.latest || DR.items[0]) : null;
    if(DR.date && DR.items.length && DR.date !== (rv && rv.date)){
      var picked = DR.items.filter(function(x){ return x.date === DR.date; })[0];
      if(picked) rv = picked;
    }
    drRender(rv);
  }catch(e){
    host.innerHTML = '<div class="empty"><b>复盘加载失败</b><span>' + repEsc(e && e.message ? e.message : '未知错误') + '</span></div>';
  }
}
/* ---------- 报表其余图表 ---------- */
var REP_RANGE_KEY = 'agl_report_range_v1';
var REP_ACTOR_LABEL = {ai_auto:'AI 自主', ai_advice:'AI 建议', ai:'AI 建议', human:'人工', manual:'人工'};
function repPad(n){ return (n < 10 ? '0' : '') + n; }
function repYmd(dt){ return dt.getFullYear() + '-' + repPad(dt.getMonth() + 1) + '-' + repPad(dt.getDate()); }
function repSavedRange(){
  try{
    var o = JSON.parse(sessionStorage.getItem(REP_RANGE_KEY) || 'null');
    if(o && o.preset) return o;
  }catch(e){}
  return {preset:'30'};
}
function repSaveRange(r){ try{ sessionStorage.setItem(REP_RANGE_KEY, JSON.stringify(r)); }catch(e){} }
var REPORT = {d:null, range:repSavedRange(), loading:false, pending:false};
function repCss(name, fb){
  try{ var v = getComputedStyle(document.body).getPropertyValue(name); return (v && v.trim()) || fb; }catch(e){ return fb; }
}
function repEsc(s){
  return String(s === null || s === undefined ? '' : s).replace(/[&<>"']/g, function(c){
    return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];
  });
}
function repSignedMoney(v){
  v = Number(v) || 0;
  if(Math.abs(v) < 0.005) return '¥0.00';
  return (v > 0 ? '+' : '-') + '¥' + fmt(Math.abs(v), 2);
}
function repTd(v, txt, c){
  var has = (v !== null && v !== undefined && v !== '' && isFinite(Number(v)));
  return '<td class="num' + (c ? ' ' + c : '') + '"' + (has ? ' data-sort-value="' + Number(v).toFixed(4) + '"' : '') + '>' + txt + '</td>';
}
function repActorLabel(a){
  a = String(a || '').trim();
  if(!a) return '未标注';
  return REP_ACTOR_LABEL[a] || a;
}
function repPreset(r){
  REPORT.range = {preset:String(r)};
  repSaveRange(REPORT.range);
  loadReport();
}
function repDateEdited(){
  REPORT.range = {preset:'custom', start:$('repStart').value || '', end:$('repEnd').value || ''};
  document.querySelectorAll('#repPresets button').forEach(function(b){ b.className = ''; });
}
function repQuery(){
  var st = ($('repStart').value || '').trim(), en = ($('repEnd').value || '').trim();
  if(st && en && st > en){ toast('开始日期不能晚于结束日期', true); return; }
  REPORT.range = {preset:'custom', start:st, end:en};
  repSaveRange(REPORT.range);
  loadReport();
}
async function loadReport(){
  if(REPORT.loading){ REPORT.pending = true; return; }
  loadReviewArchive();
  var range = REPORT.range || {preset:'30'};
  var qs;
  if(range.preset === 'all') qs = '/api/report?preset=all';
  else if(range.preset === 'custom') qs = '/api/report?start=' + encodeURIComponent(range.start || '') + '&end=' + encodeURIComponent(range.end || '');
  else qs = '/api/report?preset=' + encodeURIComponent(range.preset);
  REPORT.loading = true;
  try{
    var d = await api(qs);
    REPORT.d = d;
    renderReport(d);
  }catch(e){
    REPORT.d = null;
    repRenderError(e);
  }finally{
    REPORT.loading = false;
    if(REPORT.pending){ REPORT.pending = false; loadReport(); }
  }
}
function repRedrawCharts(){
  if(!REPORT.d) return;
  repEquityChart(REPORT.d.daily || []);
  repPnlChart(REPORT.d.daily || []);
  repPosBars(REPORT.d.positions || [], REPORT.d.summary || {});
}
var repResizeTimer = 0;
function repScheduleRedraw(){
  if(repResizeTimer) clearTimeout(repResizeTimer);
  repResizeTimer = setTimeout(function(){
    repResizeTimer = 0;
    try{ if(typeof S !== 'undefined' && S.screen === 'report') repRedrawCharts(); }catch(e){}
  }, 140);
}
function repRenderError(e){
  var msg = repEsc(e && e.message ? e.message : '未知错误');
  $('repRangeMeta').innerHTML = '<span>报表加载失败：' + msg + '</span>';
  $('repKpis').innerHTML = '<div class="rep-empty" style="grid-column:1/-1"><b>报表加载失败</b><br>' + msg + ' · 可点右上「刷新」重试</div>';
  $('repEquityChart').innerHTML = '<div class="rep-empty">暂时无法读取资产曲线</div>';
  $('repPnlChart').innerHTML = '<div class="rep-empty">暂时无法读取每日盈亏</div>';
  $('repPosBars').innerHTML = '<div class="rep-empty">暂时无法读取持仓浮盈</div>';
  $('repEquityMeta').innerText = ''; $('repPosMeta').innerText = ''; $('repHoldMeta').innerText = '';
  $('repDailyRows').innerHTML = uiEmptyRow(12, '加载失败', msg);
  $('repMonthlyRows').innerHTML = uiEmptyRow(12, '加载失败', msg);
  $('repStockRows').innerHTML = uiEmptyRow(10, '加载失败', msg);
  $('repStrategyRows').innerHTML = uiEmptyRow(8, '加载失败', msg);
  $('repFlowRows').innerHTML = uiEmptyRow(5, '加载失败', msg);
  $('repHoldRows').innerHTML = uiEmptyRow(10, '加载失败', msg);
  $('repNotes').innerHTML = '';
}
function renderReport(d){
  var s = d.summary || {};
  if(d.start) $('repStart').value = d.start;
  if(d.end) $('repEnd').value = d.end;
  document.querySelectorAll('#repPresets button').forEach(function(b){
    b.className = (String(b.getAttribute('data-r')) === String(d.preset)) ? 'on' : '';
  });
  var meta = [];
  meta.push('<span>区间 <b>' + repEsc(d.start) + ' ~ ' + repEsc(d.end) + '</b></span>');
  meta.push('<span>账本记录 <b>' + (s.days || 0) + '</b> 天</span>');
  if(d.data_start) meta.push('<span>可用账本 <b>' + repEsc(d.data_start) + ' ~ ' + repEsc(d.data_end) + '</b></span>');
  meta.push('<span>当前总资产（实时）<b>¥' + fmt(s.current_total_assets, 2) + '</b></span>');
  meta.push('<span>生成于 ' + repEsc(String(d.generated_at || '').slice(11)) + '</span>');
  $('repRangeMeta').innerHTML = meta.join('');
  $('repKpis').innerHTML = d.has_data ? repKpisHtml(s) :
    '<div class="rep-empty" style="grid-column:1/-1"><b>该区间暂无账本数据</b><br>' + repEsc(d.hint || '请调整起止日期或选择「全部」') + '</div>';
  repEquityChart(d.daily || []);
  repPnlChart(d.daily || []);
  repPosBars(d.positions || [], s);
  repRenderDaily(d.daily || []);
  repRenderMonthly(d.monthly || []);
  repRenderStocks(d.stocks || []);
  repRenderStrategies(d.strategies || []);
  repRenderExec(d.exec_quality || {});
  repRenderFlows(d.flows || []);
  repRenderHolds(d.positions || []);
  var notes = (d.notes || []).slice();
  if(s.unpriced_sells > 0) notes.push('有 ' + s.unpriced_sells + ' 笔卖出缺少成本批次记录（早期成交），已计入已实现盈亏，但不计入胜率与盈亏比');
  $('repNotes').innerHTML = notes.length ? ('<b>口径说明</b><br>' + notes.map(repEsc).join('<br>')) : '';
}
function repKpisHtml(s){
  var pfTxt = '--';
  if(s.profit_factor !== null && s.profit_factor !== undefined) pfTxt = Number(s.profit_factor).toFixed(2);
  else if(s.win_sells > 0 && s.loss_sells === 0) pfTxt = '∞';
  var decided = (s.win_sells || 0) + (s.loss_sells || 0);
  var winTxt = decided > 0 ? Number(s.win_rate_pct || 0).toFixed(1) + '%' : '--';
  var dayDecided = (s.win_days || 0) + (s.loss_days || 0);
  var dayWinTxt = dayDecided > 0 ? Number(s.day_win_rate_pct || 0).toFixed(1) + '%' : '--';
  var cards = [];
  cards.push('<div class="pk ' + cls(s.pnl) + '"><div class="k">区间净收益（剔出入金）</div><div class="v ' + cls(s.pnl) + '">' +
    repSignedMoney(s.pnl) + '</div><div class="s">区间收益率 <b class="' + cls(s.return_pct) + '">' + pct(s.return_pct) + '</b> · 基准资产 ¥' + fmt(s.base_assets, 2) + '</div></div>');
  cards.push('<div class="pk' + (s.return_pct > 0 ? ' up' : (s.return_pct < 0 ? ' down' : '')) + '"><div class="k">区间收益率（时间加权 TWR）</div><div class="v ' + cls(s.return_pct) + '">' +
    pct(s.return_pct) + '</div><div class="s">日收益链式相乘 · 已剔除注资/提现 · 净流入 ' + repSignedMoney(s.net_flow) + '</div></div>');
  cards.push('<div class="pk gold"><div class="k">期末总资产</div><div class="v">¥' + fmt(s.end_assets, 2) + '</div><div class="s">期初 ¥' + fmt(s.start_assets, 2) +
    ' · 最佳日 ' + (s.best_day_date ? repEsc(s.best_day_date.slice(5)) + ' ' + repSignedMoney(s.best_day_pnl) : '--') + '</div></div>');
  var realTone = s.realized_pnl > 0 ? 'up' : (s.realized_pnl < 0 ? 'down' : '');
  cards.push('<div class="pk ' + realTone + '"><div class="k">已实现盈亏（卖出）</div><div class="v ' + cls(s.realized_pnl) + '">' +
    repSignedMoney(s.realized_pnl) + '</div><div class="s">卖出 ' + ((s.win_sells || 0) + (s.loss_sells || 0) + (s.flat_sells || 0) + (s.unpriced_sells || 0)) +
    ' 笔 · 胜率 ' + winTxt + ' · 盈亏比 ' + pfTxt + '</div></div>');
  var unrealTone = s.unrealized_pnl > 0 ? 'up' : (s.unrealized_pnl < 0 ? 'down' : '');
  cards.push('<div class="pk ' + unrealTone + '"><div class="k">当前持仓浮盈（实时）</div><div class="v ' + cls(s.unrealized_pnl) + '">' +
    repSignedMoney(s.unrealized_pnl) + '</div><div class="s">' + (s.position_count || 0) + ' 只持仓 · 市值 ¥' + fmt(s.current_market_value, 2) + ' · 现金 ¥' + fmt(s.current_cash, 2) + '</div></div>');
  cards.push('<div class="pk purple"><div class="k">交易笔数 / 成交额</div><div class="v">' + (s.trade_count || 0) + '<small>笔</small></div><div class="s">买入 ' +
    (s.buy_count || 0) + ' 笔 ¥' + fmt(s.buy_amount, 2) + ' · 卖出 ' + (s.sell_count || 0) + ' 笔 ¥' + fmt(s.sell_amount, 2) + '</div></div>');
  cards.push('<div class="pk gold"><div class="k">交易费用</div><div class="v">¥' + fmt(s.fees_total, 2) + '</div><div class="s">佣金 ¥' +
    fmt(s.fees_commission, 2) + ' · 印花税 ¥' + fmt(s.fees_stamp, 2) + ' · 过户费 ¥' + fmt(s.fees_transfer, 2) + '</div></div>');
  var dd = Number(s.max_drawdown_pct || 0);
  cards.push('<div class="pk ' + (dd > 0 ? 'down' : '') + '"><div class="k">最大回撤（净值）</div><div class="v ' + (dd > 0 ? 'down' : '') + '">' +
    (dd > 0 ? '-' + dd.toFixed(2) + '%' : '0.00%') + '</div><div class="s">盈利 ' + (s.win_days || 0) + ' 天 / 亏损 ' + (s.loss_days || 0) + ' 天 · 日胜率 ' +
    dayWinTxt + ' · 最差日 ' + (s.worst_day_date ? repEsc(s.worst_day_date.slice(5)) + ' ' + repSignedMoney(s.worst_day_pnl) : '--') + '</div></div>');
  return cards.join('');
}
function repAxisMoney(v){
  return '¥' + fmtShort(v);
}
function repEquityChart(daily){
  var host = $('repEquityChart'), meta = $('repEquityMeta');
  if(!daily || !daily.length){
    host.innerHTML = '<div class="rep-empty">区间内没有账本记录，暂无资产曲线</div>';
    if(meta) meta.innerText = '';
    return;
  }
  var W = Math.max(420, host.clientWidth || 960), H = 230, L = 74, R = 60, T = 12, B = 28;
  var pw = W - L - R, ph = H - T - B, n = daily.length;
  var eq = daily.map(function(x){ return Number(x.total_assets) || 0; });
  var cr = daily.map(function(x){ return Number(x.cum_return_pct) || 0; });
  var eqMin = Math.min.apply(null, eq), eqMax = Math.max.apply(null, eq);
  var span = eqMax - eqMin;
  if(span < Math.max(1, Math.abs(eqMax) * 0.002)){ var pad = Math.max(50, Math.abs(eqMax) * 0.005); eqMin -= pad; eqMax += pad; }
  else { eqMin -= span * 0.14; eqMax += span * 0.14; }
  var rMin = Math.min.apply(null, cr), rMax = Math.max.apply(null, cr);
  rMin = Math.min(rMin, 0); rMax = Math.max(rMax, 0);
  var rs = rMax - rMin;
  if(rs < 0.2){ rMin -= 0.25; rMax += 0.25; } else { rMin -= rs * 0.14; rMax += rs * 0.14; }
  function xAt(i){ return n === 1 ? (L + pw / 2) : (L + pw * i / (n - 1)); }
  function yEq(v){ return T + ph * (1 - (v - eqMin) / (eqMax - eqMin)); }
  function yCr(v){ return T + ph * (1 - (v - rMin) / (rMax - rMin)); }
  var cyan = repCss('--cyan', '#37e2ff'), gold = repCss('--gold', '#ffc857'), muted = repCss('--muted', '#8ea6c8'), line = repCss('--line', 'rgba(120,160,210,.18)');
  var out = [];
  out.push('<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" role="img" aria-label="资产与累计收益走势">');
  out.push('<defs><linearGradient id="repEqFill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="' + cyan + '" stop-opacity="0.26"/><stop offset="100%" stop-color="' + cyan + '" stop-opacity="0.02"/></linearGradient></defs>');
  for(var g = 0; g <= 4; g++){
    var gy = T + ph * g / 4;
    var ev = eqMax - (eqMax - eqMin) * g / 4;
    var rv = rMax - (rMax - rMin) * g / 4;
    out.push('<line x1="' + L + '" y1="' + gy.toFixed(1) + '" x2="' + (W - R) + '" y2="' + gy.toFixed(1) + '" stroke="' + line + '" stroke-width="1"' + (g === 4 ? '' : ' stroke-dasharray="3 4"') + '/>');
    out.push('<text x="' + (L - 8) + '" y="' + (gy + 4).toFixed(1) + '" text-anchor="end" font-size="11" fill="' + muted + '">' + repEsc(repAxisMoney(ev)) + '</text>');
    out.push('<text x="' + (W - R + 8) + '" y="' + (gy + 4).toFixed(1) + '" text-anchor="start" font-size="11" fill="' + muted + '">' + (rv >= 0 ? '+' : '') + rv.toFixed(2) + '%</text>');
  }
  if(rMin < 0 && rMax > 0){
    var zy = yCr(0);
    out.push('<line x1="' + L + '" y1="' + zy.toFixed(1) + '" x2="' + (W - R) + '" y2="' + zy.toFixed(1) + '" stroke="' + gold + '" stroke-opacity="0.45" stroke-width="1" stroke-dasharray="5 4"/>');
  }
  var eqPts = daily.map(function(x, i){ return [xAt(i), yEq(Number(x.total_assets) || 0)]; });
  var area = 'M' + eqPts[0][0].toFixed(1) + ' ' + (T + ph).toFixed(1);
  eqPts.forEach(function(p){ area += ' L' + p[0].toFixed(1) + ' ' + p[1].toFixed(1); });
  area += ' L' + eqPts[n - 1][0].toFixed(1) + ' ' + (T + ph).toFixed(1) + ' Z';
  out.push('<path d="' + area + '" fill="url(#repEqFill)"/>');
  out.push('<polyline fill="none" stroke="' + cyan + '" stroke-width="2.2" stroke-linejoin="round" stroke-linecap="round" points="' + eqPts.map(function(p){ return p[0].toFixed(1) + ',' + p[1].toFixed(1); }).join(' ') + '"/>');
  var crPts = daily.map(function(x, i){ return [xAt(i), yCr(Number(x.cum_return_pct) || 0)]; });
  out.push('<polyline fill="none" stroke="' + gold + '" stroke-width="2" stroke-dasharray="6 4" stroke-linejoin="round" stroke-linecap="round" points="' + crPts.map(function(p){ return p[0].toFixed(1) + ',' + p[1].toFixed(1); }).join(' ') + '"/>');
  daily.forEach(function(x, i){
    var tip = repEsc(x.date + ' · 总资产 ¥' + fmt(x.total_assets, 2) + ' · 当日盈亏 ' + repSignedMoney(x.day_pnl) + ' (' + pct(x.day_ret_pct) + ') · 累计 ' + pct(x.cum_return_pct) + ' · 净流入 ' + repSignedMoney(x.net_flow));
    out.push('<circle cx="' + eqPts[i][0].toFixed(1) + '" cy="' + eqPts[i][1].toFixed(1) + '" r="' + (n <= 18 ? 3.2 : 2.3) + '" fill="' + cyan + '" stroke="' + repCss('--bg1', '#0b1524') + '" stroke-width="1.2"/>');
  });
  // 透明命中区：整个绘图区按最近数据点响应，提示随主题样式同步
  var hitW = n > 1 ? Math.max(4, pw / (n - 1)) : pw;
  daily.forEach(function(x, i){
    var tip = repEsc(x.date + ' · 总资产 ¥' + fmt(x.total_assets, 2) + ' · 当日盈亏 ' + repSignedMoney(x.day_pnl) + ' (' + pct(x.day_ret_pct) + ') · 累计 ' + pct(x.cum_return_pct) + ' · 净流入 ' + repSignedMoney(x.net_flow));
    var hx = Math.max(L, Math.min(W - R - hitW, eqPts[i][0] - hitW / 2));
    out.push('<rect class="chart-hit" x="' + hx.toFixed(1) + '" y="' + T + '" width="' + hitW.toFixed(1) + '" height="' + ph + '" data-chart-tip="' + tip + '"/>');
  });
  var maxLabels = 8, step = Math.max(1, Math.ceil(n / maxLabels)), idxs = [];
  for(var i = 0; i < n; i += step) idxs.push(i);
  if(idxs[idxs.length - 1] !== n - 1){ if(n - 1 - idxs[idxs.length - 1] < step * 0.55 && idxs.length > 1) idxs[idxs.length - 1] = n - 1; else idxs.push(n - 1); }
  idxs.forEach(function(i){
    var anchor = (i === 0) ? 'start' : ((i === n - 1) ? 'end' : 'middle');
    out.push('<text x="' + xAt(i).toFixed(1) + '" y="' + (H - 10) + '" text-anchor="' + anchor + '" font-size="11" fill="' + muted + '">' + repEsc(String(daily[i].date).slice(5)) + '</text>');
  });
  out.push('</svg>');
  host.innerHTML = out.join('');
  if(meta) meta.innerText = daily[0].date + ' ~ ' + daily[n - 1].date + ' · ' + n + ' 个账本日';
}
function repPnlChart(daily){
  var host = $('repPnlChart');
  if(!daily || !daily.length){ host.innerHTML = '<div class="rep-empty">区间内没有账本记录，暂无每日盈亏</div>'; return; }
  var W = Math.max(300, host.clientWidth || 560), H = 180, L = 60, R = 10, T = 10, B = 26;
  var pw = W - L - R, ph = H - T - B, n = daily.length;
  var vals = daily.map(function(x){ return Number(x.day_pnl) || 0; });
  var maxV = Math.max.apply(null, vals), minV = Math.min.apply(null, vals);
  if(maxV < 0) maxV = 0;
  if(minV > 0) minV = 0;
  if(maxV - minV < 1e-6){ maxV = 1; minV = -1; }
  else { var padV = (maxV - minV) * 0.14; if(maxV > 0) maxV += padV; if(minV < 0) minV -= padV; }
  function yOf(v){ return T + ph * (1 - (v - minV) / (maxV - minV)); }
  var y0 = yOf(0);
  var slot = pw / n, bw = Math.min(26, Math.max(3, slot * 0.6));
  var up = repCss('--up', '#ff4d6d'), down = repCss('--down', '#20d3a4'), muted = repCss('--muted', '#8ea6c8'), line = repCss('--line', 'rgba(120,160,210,.18)'), flatC = repCss('--muted', '#7f93b0');
  var out = [];
  out.push('<svg width="100%" height="' + H + '" viewBox="0 0 ' + W + ' ' + H + '" role="img" aria-label="每日盈亏柱状图">');
  out.push('<line x1="' + L + '" y1="' + yOf(maxV).toFixed(1) + '" x2="' + (W - R) + '" y2="' + yOf(maxV).toFixed(1) + '" stroke="' + line + '" stroke-width="1" stroke-dasharray="3 4"/>');
  out.push('<line x1="' + L + '" y1="' + y0.toFixed(1) + '" x2="' + (W - R) + '" y2="' + y0.toFixed(1) + '" stroke="' + muted + '" stroke-width="1" stroke-opacity="0.7"/>');
  out.push('<line x1="' + L + '" y1="' + yOf(minV).toFixed(1) + '" x2="' + (W - R) + '" y2="' + yOf(minV).toFixed(1) + '" stroke="' + line + '" stroke-width="1" stroke-dasharray="3 4"/>');
  out.push('<text x="' + (L - 8) + '" y="' + (yOf(maxV) + 4).toFixed(1) + '" text-anchor="end" font-size="11" fill="' + muted + '">' + repEsc(fmtShort(maxV)) + '</text>');
  out.push('<text x="' + (L - 8) + '" y="' + (y0 + 4).toFixed(1) + '" text-anchor="end" font-size="11" fill="' + muted + '">0</text>');
  out.push('<text x="' + (L - 8) + '" y="' + (yOf(minV) + 4).toFixed(1) + '" text-anchor="end" font-size="11" fill="' + muted + '">' + repEsc(fmtShort(minV)) + '</text>');
  daily.forEach(function(x, i){
    var v = vals[i];
    var cx = L + slot * (i + 0.5);
    var yv = yOf(v);
    var top = Math.min(yv, y0), hgt = Math.max(Math.abs(yv - y0), (Math.abs(v) < 1e-9 ? 0 : 1.5));
    var color = Math.abs(v) < 1e-9 ? flatC : (v > 0 ? up : down);
    var tip = repEsc(x.date + ' · 当日盈亏 ' + repSignedMoney(v) + ' (' + pct(x.day_ret_pct) + ') · 净流入 ' + repSignedMoney(x.net_flow) + ' · 成交 ' + (x.trades || 0) + ' 笔');
    if(Math.abs(v) < 1e-9){
      out.push('<rect x="' + (cx - bw / 2).toFixed(1) + '" y="' + (y0 - 1).toFixed(1) + '" width="' + bw.toFixed(1) + '" height="2" rx="1" fill="' + color + '" opacity="0.55"/>');
    }else{
      out.push('<rect x="' + (cx - bw / 2).toFixed(1) + '" y="' + top.toFixed(1) + '" width="' + bw.toFixed(1) + '" height="' + hgt.toFixed(1) + '" rx="' + (bw > 6 ? 2 : 1) + '" fill="' + color + '" opacity="0.88"/>');
    }
    out.push('<rect class="chart-hit" x="' + (L + slot * i).toFixed(1) + '" y="' + T + '" width="' + Math.max(1, slot).toFixed(1) + '" height="' + ph + '" data-chart-tip="' + tip + '"/>');
  });
  var lblStep = Math.max(1, Math.ceil(n / 6)), lbls = [];
  for(var i = 0; i < n; i += lblStep) lbls.push(i);
  if(lbls[lbls.length - 1] !== n - 1){ if(n - 1 - lbls[lbls.length - 1] < lblStep * 0.6 && lbls.length > 1) lbls[lbls.length - 1] = n - 1; else lbls.push(n - 1); }
  lbls.forEach(function(i){
    var cx = L + slot * (i + 0.5);
    var anchor = (i === 0) ? 'start' : ((i === n - 1) ? 'end' : 'middle');
    var tx = (i === 0) ? (cx - bw / 2) : ((i === n - 1) ? (cx + bw / 2) : cx);
    out.push('<text x="' + tx.toFixed(1) + '" y="' + (H - 10) + '" text-anchor="' + anchor + '" font-size="11" fill="' + muted + '">' + repEsc(String(daily[i].date).slice(5)) + '</text>');
  });
  out.push('</svg>');
  host.innerHTML = out.join('');
}
function repPosBars(positions, s){
  var host = $('repPosBars'), meta = $('repPosMeta');
  if(!positions || !positions.length){
    host.innerHTML = '<div class="rep-empty">当前空仓，无持仓浮盈</div>';
    if(meta) meta.innerText = '';
    return;
  }
  var maxAbs = 1;
  positions.forEach(function(p){ maxAbs = Math.max(maxAbs, Math.abs(Number(p.profit) || 0)); });
  var rows = [];
  positions.slice(0, 20).forEach(function(p){
    var pf = Number(p.profit) || 0;
    var w = Math.max(pf === 0 ? 0 : 3, Math.min(100, Math.abs(pf) / maxAbs * 100));
    rows.push('<div class="rep-pos-row">' +
      '<div class="rep-pos-name"><b>' + repEsc(p.name || p.code) + '</b><span>' + repEsc(p.code) + ' · 市值 ¥' + fmt(p.market_value, 0) + ' · 占比 ' + Number(p.weight_pct || 0).toFixed(1) + '%</span></div>' +
      '<div class="rep-pos-track" data-chart-tip="' + repEsc((p.code || '') + ' 浮盈 ' + repSignedMoney(pf) + ' (' + pct(p.profit_pct) + ')') + '"><i class="rep-pos-bar' + (pf < 0 ? ' loss' : '') + '" style="width:' + w.toFixed(1) + '%"></i></div>' +
      '<div class="rep-pos-val ' + cls(pf) + '">' + repSignedMoney(pf) + '<small class="' + cls(pf) + '">' + pct(p.profit_pct) + '</small></div>' +
    '</div>');
  });
  host.innerHTML = rows.join('');
  if(meta) meta.innerText = positions.length + ' 只 · 合计 ' + repSignedMoney(s ? s.unrealized_pnl : 0);
}
function repRenderDaily(list){
  var host = $('repDailyRows');
  if(!list.length){ host.innerHTML = uiEmptyRow(12, '暂无日度结算', '当前区间没有账本记录'); return; }
  host.innerHTML = list.map(function(x){
    var dd = Number(x.drawdown_pct) || 0;
    return '<tr>' +
      '<td>' + repEsc(x.date) + '</td>' +
      repTd(x.total_assets, '¥' + fmt(x.total_assets, 2)) +
      repTd(x.day_pnl, repSignedMoney(x.day_pnl), cls(x.day_pnl)) +
      repTd(x.day_ret_pct, pct(x.day_ret_pct), cls(x.day_ret_pct)) +
      repTd(x.cum_return_pct, pct(x.cum_return_pct), cls(x.cum_return_pct)) +
      repTd(x.drawdown_pct, dd < -0.005 ? dd.toFixed(2) + '%' : '--', dd < -0.005 ? 'down' : 'muted') +
      repTd(x.net_flow, Math.abs(Number(x.net_flow) || 0) < 0.005 ? '0.00' : repSignedMoney(x.net_flow), Math.abs(Number(x.net_flow) || 0) < 0.005 ? 'muted' : '') +
      repTd(x.trades, String(x.trades || 0)) +
      repTd(x.buy_amount, '¥' + fmt(x.buy_amount, 2)) +
      repTd(x.sell_amount, '¥' + fmt(x.sell_amount, 2)) +
      repTd(x.realized_pnl, repSignedMoney(x.realized_pnl), cls(x.realized_pnl)) +
      repTd(x.fees, '¥' + fmt(x.fees, 2)) +
    '</tr>';
  }).join('');
}
function repRenderMonthly(list){
  var host = $('repMonthlyRows');
  if(!list.length){ host.innerHTML = uiEmptyRow(12, '暂无月度汇总', '当前区间没有账本记录'); return; }
  host.innerHTML = list.map(function(x){
    return '<tr>' +
      '<td>' + repEsc(x.month) + '</td>' +
      repTd(x.days, String(x.days || 0)) +
      repTd(x.start_assets, '¥' + fmt(x.start_assets, 2)) +
      repTd(x.end_assets, '¥' + fmt(x.end_assets, 2)) +
      repTd(x.net_flow, repSignedMoney(x.net_flow)) +
      repTd(x.pnl, repSignedMoney(x.pnl), cls(x.pnl)) +
      repTd(x.return_pct, pct(x.return_pct), cls(x.return_pct)) +
      repTd(x.trades, String(x.trades || 0)) +
      repTd(x.realized_pnl, repSignedMoney(x.realized_pnl), cls(x.realized_pnl)) +
      repTd(x.fees, '¥' + fmt(x.fees, 2)) +
      repTd(x.win_days, String(x.win_days || 0)) +
      repTd(x.loss_days, String(x.loss_days || 0)) +
    '</tr>';
  }).join('');
}
function repRenderStocks(list){
  var host = $('repStockRows');
  if(!list.length){ host.innerHTML = uiEmptyRow(10, '区间内没有成交', '选择更长的时间区间，或等待产生新的交易'); return; }
  host.innerHTML = list.map(function(x){
    var decided = (x.win_sells || 0) + (x.loss_sells || 0);
    var wrTxt = decided > 0 ? Number(x.win_rate_pct || 0).toFixed(1) + '%' : '--';
    return '<tr>' +
      '<td>' + repEsc(x.code) + '</td>' +
      '<td>' + repEsc(x.name || '--') + '</td>' +
      repTd(x.buys, String(x.buys || 0)) +
      repTd(x.sells, String(x.sells || 0)) +
      repTd(x.buy_amount, '¥' + fmt(x.buy_amount, 2)) +
      repTd(x.sell_amount, '¥' + fmt(x.sell_amount, 2)) +
      repTd(x.realized_pnl, (x.sells ? repSignedMoney(x.realized_pnl) : '--'), x.sells ? cls(x.realized_pnl) : 'muted') +
      repTd(decided > 0 ? x.win_rate_pct : null, wrTxt) +
      repTd(x.fees, '¥' + fmt(x.fees, 2)) +
      '<td>' + repEsc(x.last_time || '--') + '</td>' +
    '</tr>';
  }).join('');
}
function repRenderStrategies(list){
  var host = $('repStrategyRows');
  if(!list.length){ host.innerHTML = uiEmptyRow(8, '区间内没有成交', '暂无策略归因数据'); return; }
  host.innerHTML = list.map(function(x){
    var decided = (x.win_sells || 0) + (x.loss_sells || 0);
    var wrTxt = decided > 0 ? Number(x.win_rate_pct || 0).toFixed(1) + '%' : '--';
    return '<tr>' +
      '<td>' + repEsc(x.strategy || '未标注策略') + '</td>' +
      '<td>' + repEsc(repActorLabel(x.actor)) + '</td>' +
      repTd(x.trades, String(x.trades || 0)) +
      repTd(x.buy_amount, '¥' + fmt(x.buy_amount, 2)) +
      repTd(x.sell_amount, '¥' + fmt(x.sell_amount, 2)) +
      repTd(x.realized_pnl, (x.sells ? repSignedMoney(x.realized_pnl) : '--'), x.sells ? cls(x.realized_pnl) : 'muted') +
      repTd(decided > 0 ? x.win_rate_pct : null, wrTxt) +
      repTd(x.fees, '¥' + fmt(x.fees, 2)) +
    '</tr>';
  }).join('');
}
function repRenderExec(e){
  var kp = $('repExecKpis'), gr = $('repExecGroupRows'), or = $('repExecOrderRows');
  if(!kp || !gr || !or) return;
  var n = Number(e.orders) || 0;
  if(!n){
    var op0 = e.opportunity || {};
    if(Number(op0.ledger_days) > 0){
      kp.innerHTML = '<div class="pk" style="grid-column:1/-1"><div class="k">执行质量与机会成本</div><div class="v">暂无 AI 订单</div><div class="s">空仓时间占比 <b>' + Number(op0.idle_days_pct || 0).toFixed(1) + '%</b>（收盘空仓 ' + (op0.idle_days || 0) + '/' + (op0.ledger_days || 0) + ' 交易日，日频口径）· 其余指标产生 AI 委托后展示</div></div>';
    } else {
      kp.innerHTML = '<div class="pk" style="grid-column:1/-1"><div class="k">执行质量</div><div class="v">暂无 AI 订单</div><div class="s">区间内还没有 AI 自动下单记录；产生限价/市价订单后这里会展示成交率、择价改善与摩擦成本</div></div>';
    }
    gr.innerHTML = uiEmptyRow(10, '暂无执行分组数据', '开启执行择价 A/B 实验后可按限价低吸/市价基准分组对比');
    or.innerHTML = uiEmptyRow(11, '暂无 AI 订单执行明细', '');
    return;
  }
  function signedPct(v){ v = Number(v) || 0; var c = v > 0 ? 'up' : (v < 0 ? 'down' : ''); return '<b class="' + c + '">' + (v > 0 ? '+' : '') + v.toFixed(2) + '%</b>'; }
  function waitTxt(sec){ sec = Number(sec) || 0; return sec >= 60 ? (sec / 60).toFixed(1) + ' 分' : sec.toFixed(0) + ' 秒'; }
  var rTxt = Number(e.avg_realized_r || 0).toFixed(2) + 'R';
  var tgtTxt = e.avg_target_r > 0 ? (' · 目标 ' + Number(e.avg_target_r).toFixed(2) + 'R · 实现率 ' + Number(e.r_realization_pct || 0).toFixed(0) + '%') : '';
  var cards = [];
  cards.push('<div class="pk"><div class="k">AI 订单 / 成交率</div><div class="v">' + n + ' 单</div><div class="s">成交 <b>' + (e.filled || 0) + '</b> · 撤单 ' + (e.canceled || 0) + ' · 过期 ' + (e.expired || 0) + ' · 成交率 <b>' + Number(e.fill_rate_pct || 0).toFixed(1) + '%</b></div></div>');
  cards.push('<div class="pk"><div class="k">限价挂单成交率</div><div class="v">' + Number(e.limit_fill_rate_pct || 0).toFixed(1) + '%</div><div class="s">限价 ' + (e.limit_orders || 0) + ' 单 · 成交 ' + (e.limit_filled || 0) + ' 单 · 平均等待 ' + waitTxt(e.avg_wait_seconds) + '</div></div>');
  cards.push('<div class="pk ' + ((Number(e.avg_buy_improve_pct) || 0) > 0 ? 'up' : '') + '"><div class="k">买点价格改善（相对信号价）</div><div class="v ' + ((Number(e.avg_buy_improve_pct) || 0) > 0 ? 'up' : '') + '">' + (Number(e.avg_buy_improve_pct) > 0 ? '+' : '') + Number(e.avg_buy_improve_pct || 0).toFixed(2) + '%</div><div class="s">正值=成交价低于信号价；卖点改善 ' + (Number(e.avg_sell_improve_pct) > 0 ? '+' : '') + Number(e.avg_sell_improve_pct || 0).toFixed(2) + '%</div></div>');
  cards.push('<div class="pk gold"><div class="k">单笔摩擦成本占比</div><div class="v">' + Number(e.friction_pct || 0).toFixed(2) + '%</div><div class="s">费用合计 ¥' + fmt(e.total_fees, 2) + ' / 成交额 ¥' + fmt(e.total_amount, 2) + '</div></div>');
  cards.push('<div class="pk ' + (Number(e.avg_realized_r) > 0 ? 'up' : (Number(e.avg_realized_r) < 0 ? 'down' : '')) + '"><div class="k">已实现 R / 计划目标</div><div class="v">' + rTxt + '</div><div class="s">卖出按信号价与止损位折算风险单位' + tgtTxt + '</div></div>');
  cards.push('<div class="pk ' + (Number(e.total_realized_pnl) > 0 ? 'up' : (Number(e.total_realized_pnl) < 0 ? 'down' : '')) + '"><div class="k">AI 订单已实现盈亏</div><div class="v ' + cls(e.total_realized_pnl) + '">' + repSignedMoney(e.total_realized_pnl) + '</div><div class="s">买方成交 ' + (e.buy_filled || 0) + ' 笔 · 卖方成交 ' + (e.sell_filled || 0) + ' 笔</div></div>');
  var op = e.opportunity || {};
  cards.push('<div class="pk"><div class="k">未成交率 / 信号失效撤单率</div><div class="v' + ((Number(op.unfilled_rate_pct) || 0) >= 60 ? ' down' : '') + '">' + Number(op.unfilled_rate_pct || 0).toFixed(1) + '% <small>/ ' + Number(op.signal_cancel_rate_pct || 0).toFixed(1) + '%</small></div><div class="s">成交 ' + (op.filled_orders || 0) + ' / 委托 ' + (op.total_orders || 0) + ' 笔 · 信号失效/跌破止损撤单 ' + (op.signal_cancel_orders || 0) + ' 笔</div></div>');
  cards.push('<div class="pk' + ((Number(op.idle_days_pct) || 0) >= 50 ? ' gold' : '') + '"><div class="k">空仓时间占比</div><div class="v">' + Number(op.idle_days_pct || 0).toFixed(1) + '%</div><div class="s">收盘空仓 ' + (op.idle_days || 0) + ' / ' + (op.ledger_days || 0) + ' 交易日（日频账本口径）</div></div>');
  var missedRet = Number(op.missed_follow_return_pct) || 0;
  cards.push('<div class="pk' + (missedRet > 0 ? ' down' : (missedRet < 0 ? ' up' : '')) + '"><div class="k">错过候选后续 1 日</div><div class="v ' + (missedRet > 0 ? 'down' : (missedRet < 0 ? 'up' : '')) + '">' + (missedRet > 0 ? '+' : '') + missedRet.toFixed(2) + '%</div><div class="s">未成交/过期买单 ' + (op.missed_buy_orders || 0) + ' 笔，后续首个交易日收盘相对委托参考价均值</div></div>');
  kp.innerHTML = cards.join('');

  var groups = e.groups || [];
  if(!groups.length){
    gr.innerHTML = uiEmptyRow(10, '暂无执行分组数据', '');
  } else {
    gr.innerHTML = groups.map(function(g){
      var bi = Number(g.avg_buy_improve_pct) || 0, si = Number(g.avg_sell_improve_pct) || 0;
      return '<tr>' +
        '<td>' + repEsc(g.label || g.variant || '未分组') + '</td>' +
        repTd(g.orders, String(g.orders || 0)) +
        repTd(g.fill_rate_pct, Number(g.fill_rate_pct || 0).toFixed(1) + '%') +
        repTd(g.limit_orders ? g.limit_fill_rate_pct : null, g.limit_orders ? Number(g.limit_fill_rate_pct || 0).toFixed(1) + '%' : '--') +
        repTd(bi, signedPct(bi)) +
        repTd(si, signedPct(si)) +
        repTd(g.friction_pct, Number(g.friction_pct || 0).toFixed(2) + '%') +
        repTd(g.avg_realized_r, Number(g.avg_realized_r || 0).toFixed(2) + 'R', cls(g.avg_realized_r)) +
        repTd(g.avg_wait_seconds, waitTxt(g.avg_wait_seconds)) +
        repTd(g.total_realized_pnl, repSignedMoney(g.total_realized_pnl), cls(g.total_realized_pnl)) +
      '</tr>';
    }).join('');
  }

  var facts = e.facts || [];
  if(!facts.length){
    or.innerHTML = uiEmptyRow(11, '暂无 AI 订单执行明细', '');
  } else {
    var stMap = {filled:'已成交', partial:'部分成交', canceled:'已撤单', expired:'当日过期', rejected:'已拒绝', submitted:'挂单中', trigger_wait:'条件等待'};
    or.innerHTML = facts.map(function(f){
      var typeTxt = f.order_type === 'limit' ? '限价' : (f.order_type === 'market' ? '市价' : (f.order_type || '--'));
      var lp = f.limit_price > 0 ? Number(f.limit_price).toFixed(2) : '--';
      if(f.stop_price > 0) lp += ' / ' + Number(f.stop_price).toFixed(2);
      var imp = Number(f.price_improve_pct) || 0;
      var impTxt = f.filled_shares > 0 && f.signal_price > 0 ? ((imp > 0 ? '+' : '') + imp.toFixed(2) + '%') : '--';
      var rShow = f.side === 'sell' && Number(f.realized_r) ? (Number(f.realized_r).toFixed(2) + 'R') : '--';
      var nameTxt = f.code ? (repEsc(f.name || '') + ' ' + repEsc(f.code)) : '--';
      return '<tr>' +
        '<td>' + repEsc(String(f.created_at || '').slice(5, 16)) + '</td>' +
        '<td>' + nameTxt + '</td>' +
        '<td>' + (f.side === 'buy' ? '买入' : '卖出') + '</td>' +
        '<td>' + repEsc(typeTxt) + '</td>' +
        repTd(f.signal_price, f.signal_price > 0 ? Number(f.signal_price).toFixed(2) : '--') +
        repTd(f.limit_price, lp) +
        repTd(f.avg_fill_price, f.avg_fill_price > 0 ? Number(f.avg_fill_price).toFixed(2) : '--') +
        repTd(imp, impTxt, imp > 0 ? 'up' : (imp < 0 ? 'down' : '')) +
        repTd(f.friction_pct, f.friction_pct > 0 ? Number(f.friction_pct).toFixed(2) + '%' : '--') +
        repTd(f.realized_r, rShow, cls(f.realized_r)) +
        '<td>' + repEsc(stMap[f.status] || f.status || '--') + '</td>' +
      '</tr>';
    }).join('');
  }
}
function repRenderFlows(list){
  var host = $('repFlowRows');
  if(!list.length){ host.innerHTML = uiEmptyRow(5, '区间内没有资金流水', '注资或提现时会在这里记录'); return; }
  host.innerHTML = list.map(function(x){
    var sg = Number(x.signed) || 0;
    return '<tr>' +
      '<td>' + repEsc(x.time || '') + '</td>' +
      '<td>' + repEsc(x.label || x.type || '其他') + '</td>' +
      repTd(sg, repSignedMoney(sg), '') +
      repTd(x.balance, '¥' + fmt(x.balance, 2)) +
      '<td>' + repEsc(x.reason || '--') + '</td>' +
    '</tr>';
  }).join('');
}
function repRenderHolds(list){
  var host = $('repHoldRows'), meta = $('repHoldMeta');
  if(!list.length){ host.innerHTML = uiEmptyRow(10, '当前空仓', '没有正在持有的股票'); if(meta) meta.innerText = ''; return; }
  if(meta) meta.innerText = list.length + ' 只持仓';
  host.innerHTML = list.map(function(p){
    return '<tr>' +
      '<td>' + repEsc(p.code) + '</td>' +
      '<td>' + repEsc(p.name || '--') + '</td>' +
      repTd(p.shares, fmt(p.shares, 0)) +
      repTd(p.avg_cost, '¥' + fmt(p.avg_cost, 3)) +
      repTd(p.current_price, '¥' + fmt(p.current_price, 2)) +
      repTd(p.market_value, '¥' + fmt(p.market_value, 2)) +
      repTd(p.profit, repSignedMoney(p.profit), cls(p.profit)) +
      repTd(p.profit_pct, pct(p.profit_pct), cls(p.profit_pct)) +
      repTd(p.weight_pct, Number(p.weight_pct || 0).toFixed(1) + '%') +
      '<td>' + repEsc(p.buy_time ? String(p.buy_time).slice(0, 16) : (p.buy_date || '--')) + '</td>' +
    '</tr>';
  }).join('');
}
function repCsvCell(v){
  var s = String(v === null || v === undefined ? '' : v);
  if(/[",\r\n]/.test(s)) return '"' + s.replace(/"/g, '""') + '"';
  return s;
}
function repExportCSV(){
  var d = REPORT.d;
  if(!d || !d.has_data || !d.daily || !d.daily.length){ toast('当前区间没有可导出的数据', true); return; }
  var lines = [];
  lines.push(['区间', d.start + ' ~ ' + d.end].map(repCsvCell).join(','));
  lines.push('');
  lines.push(['日期','总资产','当日盈亏','当日收益率%','累计收益率%','回撤%','净流入','成交笔数','买入额','卖出额','已实现盈亏','费用'].join(','));
  d.daily.forEach(function(x){
    lines.push([x.date, Number(x.total_assets).toFixed(2), Number(x.day_pnl).toFixed(2), Number(x.day_ret_pct).toFixed(4), Number(x.cum_return_pct).toFixed(4),
      Number(x.drawdown_pct).toFixed(4), Number(x.net_flow).toFixed(2), x.trades || 0, Number(x.buy_amount).toFixed(2), Number(x.sell_amount).toFixed(2),
      Number(x.realized_pnl).toFixed(2), Number(x.fees).toFixed(2)].map(repCsvCell).join(','));
  });
  lines.push('');
  lines.push(['个股代码','名称','买入次数','卖出次数','买入额','卖出额','已实现盈亏','胜率%','费用','最近成交'].join(','));
  (d.stocks || []).forEach(function(x){
    lines.push([x.code, x.name || '', x.buys || 0, x.sells || 0, Number(x.buy_amount).toFixed(2), Number(x.sell_amount).toFixed(2),
      Number(x.realized_pnl).toFixed(2), ((x.win_sells || 0) + (x.loss_sells || 0)) > 0 ? Number(x.win_rate_pct).toFixed(2) : '', Number(x.fees).toFixed(2), x.last_time || ''].map(repCsvCell).join(','));
  });
  lines.push('');
  lines.push(['月份','账本天数','期初资产','期末资产','净流入','区间盈亏','收益率%','成交笔数','已实现盈亏','费用','盈利天数','亏损天数'].join(','));
  (d.monthly || []).forEach(function(x){
    lines.push([x.month, x.days || 0, Number(x.start_assets).toFixed(2), Number(x.end_assets).toFixed(2), Number(x.net_flow).toFixed(2), Number(x.pnl).toFixed(2),
      Number(x.return_pct).toFixed(4), x.trades || 0, Number(x.realized_pnl).toFixed(2), Number(x.fees).toFixed(2), x.win_days || 0, x.loss_days || 0].map(repCsvCell).join(','));
  });
  var blob = new Blob(['\ufeff' + lines.join('\r\n')], {type:'text/csv;charset=utf-8'});
  var a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = 'aiguling_report_' + String(d.start).replace(/-/g, '') + '_' + String(d.end).replace(/-/g, '') + '.csv';
  document.body.appendChild(a); a.click();
  setTimeout(function(){ try{ URL.revokeObjectURL(a.href); }catch(e){} if(a.parentNode) a.parentNode.removeChild(a); }, 600);
  toast('CSV 已导出');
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
    var ring=$('tierRing'); if(ring){ var rp=Math.max(0,Math.min(100,t.tier.progress||0)); ring.style.setProperty('--p', rp); ring.setAttribute('data-chart-tip','<b>'+logEsc(t.tier.name||'当前段位')+'</b><br>段位进度：'+rp.toFixed(0)+'%<br>XP '+(t.xp||0)+(t.tier.next_name?(' / 距 '+logEsc(t.tier.next_name)+' 还差 '+(t.tier.xp_to_next||0)+' XP'):' · 已达最高段位')); }
    $('xpTxt').innerText = 'XP ' + (t.xp || 0) + ' · 今日 +' + (t.daily_xp || 0);
    $('tierTip').innerText = t.tier.next_name ? ('距 ' + t.tier.next_name + ' 还需 ' + (t.tier.xp_to_next || 0) + ' XP') : '已达最高段位';
    if($('kRankSub')) $('kRankSub').innerText = (S.myRank ? '当前第 ' + S.myRank.rank + ' 名' : '每日 15:05 结算');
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
  var ring2=$('tierRing'); if(ring2){ var rp2=Math.max(0,Math.min(100,prog)); ring2.style.setProperty('--p', rp2); ring2.setAttribute('data-chart-tip','<b>'+logEsc(cur.n)+'</b><br>段位进度：'+rp2.toFixed(0)+'%<br>'+(next===cur?'已达最高段位':('距 '+logEsc(next.n)+' 还需 '+pct((next.min-ret)*100)))); }
  $('xpTxt').innerText = ret >= 0 ? ('收益 ' + pct(ret*100)) : '待盈利';
  $('tierTip').innerText = next === cur ? '已达最高段位' : ('距 ' + next.n + ' 还需 ' + pct((next.min-ret)*100));
  if($('kRankSub')) $('kRankSub').innerText = (S.myRank ? '当前第 ' + S.myRank.rank + ' 名' : '每日 15:05 结算');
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
try{
  var _aglFlash = sessionStorage.getItem('agl_flash');
  if(_aglFlash){ sessionStorage.removeItem('agl_flash'); toast(_aglFlash); }
}catch(e){}
(async function(){
  try{
    var s = await api('/api/session');
    if(s && s.logged_in){ window.__aglFrozen = !!s.frozen; await enter(); }
    else { if(window.PL)PL.reveal(); }
  }catch(e){
    if(window.PL){
      var g = document.getElementById('gate');
      if(g && g.style.display !== 'none') PL.reveal();
      else PL.fail(e && e.message);
    }
  }
})();
/* ==================== 手工交易（统一订单网关） ==================== */
function moStatusText(s){
  return ({new:'待提交', trigger_wait:'待触发', submitted:'已报', partial:'部分成交', filled:'已成交', canceled:'已撤', rejected:'已拒', expired:'已过期'})[s] || s || '--';
}

function moTypeText(t){
  return ({market:'市价', limit:'限价', stop:'止损', take_profit:'止盈', trailing_stop:'移动止损'})[t] || t || '市价';
}

// 委托列表只读：玩家不能手工下单，所有订单均由 AI 决策产生。
async function loadTradeOrders(){
  var tb = $('tradeOrders'); if(!tb) return;
  try{
    var res = await api('/api/orders?limit=50');
    var list = res.orders || [];
    if(!list.length){ tb.innerHTML = '<tr><td colspan="8"><div class="empty"><b>暂无委托</b><span>AI 决策执行后，在这里查看订单状态与成交进度。</span></div></td></tr>'; return; }
    var h = '';
    list.forEach(function(o){
      var t = o.created_at ? new Date(o.created_at) : null;
      var ts = t ? (isNaN(t.getTime()) ? '' : t.toLocaleString('zh-CN', {hour12:false})) : '';
      var tags = '';
      if(o.trail_pct) tags += '<div class="hint">回撤 ' + fmt(o.trail_pct, 1) + '%</div>';
      if(o.limit_price && (o.order_type === 'stop' || o.order_type === 'take_profit' || o.order_type === 'trailing_stop')) tags += '<div class="hint">保护价 ' + fmt(o.limit_price, 2) + '</div>';
      if(o.time_in_force === 'gtc') tags += '<div class="hint">GTC 至 ' + logEsc(o.expire_date || '--') + '</div>';
      if(o.oco_group) tags += '<div class="hint">OCO 组合单</div>';
      h += '<tr><td>' + logEsc(ts) + '</td>' +
        '<td>' + logEsc(o.name || o.code) + '<div class="hint">' + logEsc(o.code) + '</div></td>' +
        '<td class="' + (o.side === 'buy' ? 'up' : 'down') + '">' + (o.side === 'buy' ? '买入' : '卖出') + '</td>' +
        '<td>' + moTypeText(o.order_type) + (o.trigger_price ? '<div class="hint">触发 ' + fmt(o.trigger_price, 2) + '</div>' : '') + tags + '</td>' +
        '<td>' + o.shares + '</td>' +
        '<td>' + (o.filled_shares || 0) + (o.avg_fill_price ? ' @ ' + fmt(o.avg_fill_price, 2) : '') + '</td>' +
        '<td><span class="order-tag ' + logEsc(o.status) + '">' + moStatusText(o.status) + '</span></td>' +
        '<td class="hint">' + (o.actor === 'ai_auto' ? 'AI 自动' : 'AI') + '</td></tr>';
    });
    tb.innerHTML = h;
  }catch(e){
    tb.innerHTML = '<tr><td colspan="8">' + uiError('委托', e.message) + '</td></tr>';
  }
}
{{MARKET_JS}}
</script>
<script>{{UIKIT_JS}}</script>
</body>
</html>`
