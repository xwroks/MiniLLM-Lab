package main

// adminPageHTML 是独立管理端页面。它与玩家端共享后端进程和数据库，
// 但使用独立入口、独立令牌和独立前端壳，避免把管理功能混入玩家界面。
const adminPageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>AI股灵 · 管理端</title>
<script>{{PAGELOADER_JS}}</script>
<style>
:root{
  --bg:#08111f;--panel:#0d1a2b;--panel2:#102238;--line:#1d3550;--text:#e7f0ff;
  --muted:#8ca3bd;--acc:#35d7b5;--acc2:#7aa7ff;--warn:#ffbf69;--danger:#ff6b7a;
  --mono:"Cascadia Code","SFMono-Regular",Consolas,monospace;
}
*{box-sizing:border-box}body{margin:0;background:
 radial-gradient(circle at 15% -10%,#12395a 0,transparent 38%),
 radial-gradient(circle at 100% 0,#123b35 0,transparent 35%),var(--bg);
 color:var(--text);font-family:"Microsoft YaHei","PingFang SC",Arial,sans-serif;min-height:100vh}
button,input,select{font:inherit}button{cursor:pointer}
.hidden{display:none!important}
#loginPane{min-height:100vh;display:grid;place-items:center;padding:28px}
.login-card{width:min(430px,100%);background:linear-gradient(160deg,#102338,#0a1525);
 border:1px solid var(--line);border-radius:18px;padding:32px;box-shadow:0 24px 80px #0008}
.brand{display:flex;align-items:center;gap:12px;margin-bottom:8px}
.mark{width:42px;height:42px;border-radius:12px;display:grid;place-items:center;
 background:linear-gradient(135deg,var(--acc),#1b8f89);color:#041613;font-weight:900;font-size:20px}
.brand h1{font-size:22px;margin:0;letter-spacing:.04em}
.eyebrow{color:var(--acc);font:12px var(--mono);letter-spacing:.18em;margin-bottom:6px}
.login-sub{color:var(--muted);font-size:13px;line-height:1.7;margin:6px 0 24px}
label{display:block;color:#b9cbe0;font-size:12px;margin:13px 0 7px}
.input{width:100%;background:#081421;border:1px solid #28425f;border-radius:10px;color:var(--text);
 padding:12px 13px;outline:none}.input:focus{border-color:var(--acc);box-shadow:0 0 0 3px #35d7b522}
.btn{border:1px solid #2b4662;background:#12283d;color:#dcecff;border-radius:9px;padding:9px 13px;font-size:13px}
.btn:hover{border-color:#4e769b}.btn.primary{background:linear-gradient(135deg,#35d7b5,#22aaa0);color:#041815;border:0;font-weight:700}.btn:disabled{opacity:.4;cursor:not-allowed}
.btn.warn{background:#3b2c1b;color:#ffd08a;border-color:#674b28}.btn.danger{background:#3a1c23;color:#ff9ba5;border-color:#6b2b37}
.full{width:100%;margin-top:18px;padding:12px}.msg{min-height:20px;color:#ff9ba5;font-size:12px;margin-top:12px}
.foot{color:#607992;font:12px var(--mono);margin-top:22px;line-height:1.8}
#consolePane{min-height:100vh;display:grid;grid-template-columns:230px minmax(0,1fr)}
/* 桌面端滚动布局规则在文件后部（@media min-width:901px），需晚于 .side/.main 基础规则 */
.side{background:#091524e6;border-right:1px solid var(--line);padding:22px 14px;display:flex;flex-direction:column;gap:7px;min-width:0}
.side .brand{margin:0 8px 22px}.side .mark{width:34px;height:34px;font-size:16px;border-radius:9px}.side h1{font-size:16px}
.side .tag{color:var(--acc);font:12px var(--mono);letter-spacing:.14em;margin:0 9px 18px}
.nav{display:flex;align-items:center;gap:9px;padding:10px 11px;border-radius:9px;color:#9fb6cd;font-size:13px;border:1px solid transparent}
.nav:hover{background:#10263a;color:#e5f4ff}.nav.on{background:#11352f;border-color:#246157;color:#8cf3d9}
.nav .ico{width:18px;height:18px;display:flex;align-items:center;justify-content:center;color:var(--acc)}.nav .ico svg{width:18px;height:18px;display:block}.side .spacer{flex:1}
.side .meta{color:#5d7891;font:12px var(--mono);line-height:1.8;padding:9px}
.main{padding:26px 30px;width:100%;min-width:0}
.top{display:flex;justify-content:space-between;align-items:flex-start;gap:20px;margin-bottom:24px}
.top h2{font-size:22px;margin:0 0 6px}.top p{color:var(--muted);font-size:12px;margin:0}
.top-actions{display:flex;gap:8px;flex-wrap:wrap;justify-content:flex-end}
.view{display:none}.view.on{display:block}
.grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:13px}
.card{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:13px;padding:17px}
.kpi .k{color:var(--muted);font-size:12px}.kpi .v{font:600 25px var(--mono);margin:7px 0 3px}.kpi .s{color:#62809b;font-size:12px}
.kpi.a .v{color:var(--acc)}.kpi.b .v{color:var(--acc2)}.kpi.c .v{color:var(--warn)}.kpi.d .v{color:#c39bff}
.mt{margin-top:15px}.card h3{font-size:14px;margin:0 0 14px;color:#dcecff}.card h3 .dot{display:inline-block;width:7px;height:7px;border-radius:50%;background:var(--acc);margin-right:8px;box-shadow:0 0 12px var(--acc)}
.toolbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin:4px 0 13px}
.table-wrap{overflow:auto;border:1px solid #172b41;border-radius:10px}
@supports not selector(::-webkit-scrollbar){*{scrollbar-width:thin;scrollbar-color:#2b526f #071321}}
*::-webkit-scrollbar{width:10px;height:10px}
*::-webkit-scrollbar-track{background:#071321}
*::-webkit-scrollbar-thumb{background:#2b526f;border:2px solid #071321;border-radius:999px}
*::-webkit-scrollbar-thumb:hover{background:#3a6e8e}
*::-webkit-scrollbar-corner{background:#071321}
*::-webkit-scrollbar-button{display:none;width:0;height:0}
table{width:100%;border-collapse:collapse;font-size:12px}th,td{text-align:left;padding:10px 11px;border-bottom:1px solid #162a40;white-space:nowrap}
th{color:#7895b1;font-weight:500;background:#0a1725;font-size:12px}tr:last-child td{border-bottom:0}
td .who{font-weight:600}.code{font:12px var(--mono);color:#6886a2;margin-top:3px}
.pill{display:inline-block;padding:2px 7px;border-radius:99px;font-size:12px;border:1px solid}.pill.ok{color:#72e8c4;border-color:#236354;background:#0f2c27}
.pill.off{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}.pill.admin{color:#ffd28a;border-color:#75572a;background:#2e2515}.pill.warn{color:#ffd28a;border-color:#75572a;background:#2e2515}
.row-actions{display:flex;gap:5px}.mini{padding:4px 7px;font-size:12px;border-radius:6px}
.user-summary{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:12px}
.sum-card{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:14px}
.sum-card .k{color:#7895b1;font-size:12px}.sum-card .v{font:600 22px var(--mono);margin-top:6px;color:#e5f4ff}.sum-card .s{font-size:12px;color:#5f7c96;margin-top:4px}
.user-toolbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin:14px 0 12px}
.user-toolbar .input{width:auto;min-width:128px;padding:8px 10px;font-size:12px}
.user-toolbar .input.search{min-width:230px}.user-toolbar .btn{padding:8px 10px;font-size:12px}
.user-cell{display:flex;align-items:center;gap:9px}.uav{width:32px;height:32px;border-radius:10px;display:grid;place-items:center;background:#102a3f;border:1px solid #244964;font-size:17px;flex:0 0 auto}
.uav.lg{width:52px;height:52px;border-radius:14px;font-size:27px}.user-sub{font-size:12px;color:#6886a2;margin-top:3px}
.pill.risk-low{color:#8fc9ff;border-color:#315d86;background:#10263a}.pill.risk-mid{color:#ffd28a;border-color:#75572a;background:#2e2515}.pill.risk-high{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.user-pager{display:flex;align-items:center;justify-content:flex-end;gap:8px;padding-top:12px;color:#7895b1;font-size:12px}.user-pager .btn{padding:4px 8px;font-size:12px}
.overlay{position:fixed;inset:0;background:#020912b8;backdrop-filter:blur(2px);z-index:40;display:none}.overlay.on{display:block}
.drawer{position:fixed;top:0;right:0;width:min(560px,100vw);height:100vh;background:#081422;border-left:1px solid #264861;z-index:41;transform:translateX(103%);transition:transform .24s ease;display:flex;flex-direction:column;box-shadow:-30px 0 60px #0008}
.drawer.on{transform:none}.drawer-head{display:flex;justify-content:space-between;gap:16px;align-items:flex-start;padding:20px 22px;border-bottom:1px solid #1b3248}
.drawer-head h3{font-size:18px;margin:3px 0 4px}.drawer-body{padding:20px 22px;overflow:auto;flex:1}
.drawer-hero{display:flex;align-items:center;gap:13px;padding:14px;border:1px solid #1d3b54;border-radius:13px;background:linear-gradient(135deg,#0d2335,#0a1827);margin-bottom:14px}
.drawer-hero h4{font-size:16px;margin:0 0 4px}.drawer-stats{display:grid;grid-template-columns:repeat(3,1fr);gap:9px;margin-bottom:18px}
.drawer-stat{background:#0b1b2b;border:1px solid #19354c;border-radius:9px;padding:10px}.drawer-stat span{display:block;color:#7895b1;font-size:12px}.drawer-stat b{display:block;color:#e5f4ff;font:600 15px var(--mono);margin-top:5px}
.sec-title{font-size:12px;color:#8cf3d9;letter-spacing:.04em;margin:22px 0 10px;display:flex;align-items:center;gap:8px}.sec-title:before{content:"";width:6px;height:6px;border-radius:50%;background:var(--acc);box-shadow:0 0 8px var(--acc)}.sec-title.danger{color:#ff9ba5}.sec-title.danger:before{background:#ff7c8a;box-shadow:0 0 8px #ff7c8a}
.field-full{grid-column:1/-1}.avatar-pick{display:flex;gap:6px;flex-wrap:wrap}.avatar-choice{width:34px;height:34px;border-radius:9px;border:1px solid #294762;background:#0b1b2b;display:grid;place-items:center;font-size:18px;cursor:pointer}.avatar-choice.on{border-color:var(--acc);background:#10342f;box-shadow:0 0 0 2px #35d7b533}
.hint{font-size:12px;color:#6d89a3;line-height:1.7}.edit-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap;margin-top:12px}
.position-list,.trade-list{display:flex;flex-direction:column;gap:6px}.position-row,.trade-row{display:flex;justify-content:space-between;gap:10px;padding:8px 10px;border:1px solid #172e43;border-radius:8px;font-size:12px;background:#0a1826}.position-row b,.trade-row b{font-size:12px;color:#d8eeff}
.trade-side{display:inline-block;padding:1px 5px;border-radius:4px;font-size:12px;margin-right:4px}.trade-side.buy{color:#ff9ba5;background:#2b141a}.trade-side.sell{color:#72e8c4;background:#0f2c27}
.danger-zone{border:1px solid #542833;border-radius:11px;padding:12px;background:#1c1016;margin-top:10px}.danger-zone b{color:#ffb3bb;font-size:12px}
.empty{color:#6d89a3;text-align:center;padding:24px;font-size:12px}
.status-list{display:flex;flex-direction:column;font-size:12px}.status-list>div{display:grid;grid-template-columns:130px minmax(0,1fr);gap:10px;align-items:start;padding:8px 0;border-bottom:1px solid #14283d}
.status-list b{color:#7f9bb5;font-weight:400;line-height:1.55}.status-list .mono{min-width:0;text-align:left;word-break:break-all}.mono{font-family:var(--mono);font-size:12px;color:#b8d5ec}
.audit-item{display:flex;gap:10px;padding:8px 0;border-bottom:1px solid #14283d;font-size:12px;color:#9fb6cd}
.audit-item time{color:#5f7c96;font-family:var(--mono);white-space:nowrap}.audit-item b{color:#c7e9ff;font-weight:500}
.grid.two{grid-template-columns:repeat(2,minmax(0,1fr));align-items:start}.grid.three{grid-template-columns:repeat(3,minmax(0,1fr));align-items:start}.grid.two.sys-health-grid{align-items:stretch}
.alert-list{display:flex;flex-direction:column;gap:7px}.alert-item{display:flex;gap:9px;align-items:flex-start;padding:9px 10px;border:1px solid #19354c;border-radius:9px;background:#0a1826;font-size:12px;line-height:1.6}
.alert-item .tag{flex:0 0 auto;font:12px var(--mono);padding:2px 5px;border-radius:4px;border:1px solid #315d86;color:#8fc9ff}.alert-item.warn .tag{color:#ffd28a;border-color:#75572a}.alert-item.danger .tag{color:#ff9ba5;border-color:#6b2b37}.alert-item.ok .tag{color:#72e8c4;border-color:#236354}
.alert-item b{color:#dcecff;font-weight:500}.alert-item .detail{color:#7895b1;display:block;margin-top:2px}
.mini-bars{display:flex;flex-direction:column;gap:9px}.bar-row{display:grid;grid-template-columns:72px 1fr 38px;align-items:center;gap:8px;font-size:12px;color:#9fb6cd}#srcUsageBars .bar-row{grid-template-columns:144px minmax(0,1fr) 38px}.bar-track{height:7px;background:#0a1725;border-radius:99px;overflow:hidden;border:1px solid #172b41}.bar-fill{height:100%;background:linear-gradient(90deg,#35d7b5,#7aa7ff);border-radius:99px}.bar-num{text-align:right;font-family:var(--mono);color:#dcecff}.table-note{color:#6886a2;font-size:12px;line-height:1.7;margin-top:8px}
.data-toolbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin:12px 0}.data-toolbar .input{width:auto;min-width:150px;padding:8px 10px;font-size:12px}.data-toolbar .input.search{min-width:240px}.data-toolbar .btn{padding:8px 10px;font-size:12px}
@media(max-width:900px){.grid.two,.grid.three{grid-template-columns:1fr}}
.field-row{display:grid;grid-template-columns:1fr 1fr;gap:13px}.field{margin-top:9px}
.field label{margin:0 0 6px}.field .input{padding:9px 10px;font-size:12px}
.number-field{position:relative}.field .number-field .input{padding-right:36px;appearance:textfield;-moz-appearance:textfield}
.field .number-field .input::-webkit-inner-spin-button,.field .number-field .input::-webkit-outer-spin-button{-webkit-appearance:none;margin:0}
.number-stepper{position:absolute;right:6px;top:50%;transform:translateY(-50%);display:flex;flex-direction:column;gap:1px;z-index:1}
.number-stepper button{width:20px;height:14px;padding:0;border:1px solid #2a5570;border-radius:4px;background:#0c2133;color:#8fb9ff;font:12px var(--mono);line-height:1;display:grid;place-items:center;cursor:pointer}
.number-stepper button:hover{background:#123b4f;border-color:#3a7c8b;color:#8cf3d9}
.sys-checks{display:flex;flex-direction:column;gap:6px;min-height:0;overflow-y:auto;scrollbar-gutter:stable;padding-right:2px}
#sysRuntime .mono,#sysStats .mono,#sysConfigInfo .mono{word-break:break-all;line-height:1.5}
.sys-check{display:flex;gap:8px;align-items:flex-start;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:12px;line-height:1.55;flex:0 0 auto}
.sys-check .v46-badge{flex:0 0 auto;margin-top:1px}
.sys-check b{color:#dcecff;font-weight:500}
.sys-check .meta{color:#7895b1;font-size:12px;margin-top:2px}
.sys-actions{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.sys-cfg-priority{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin:2px 0 10px}
.sys-cfg-priority .item{border:1px solid #173146;border-radius:9px;padding:9px 11px;background:#091724;min-width:0}
.sys-cfg-priority .item span{display:block;color:#87a5c0;font-size:12px;line-height:1.4}
.sys-cfg-priority .item b{display:block;color:#dcecff;font-size:15px;line-height:1.35;margin:2px 0}
.sys-cfg-priority .item small{display:block;color:#6d89a3;font-size:12px;line-height:1.45;white-space:normal}
.sys-cfg-priority .p0{border-color:#5d4522;background:linear-gradient(135deg,#1c1810,#0c1721)}
.sys-cfg-priority .p0 b{color:#ffd28a}
.sys-cfg-priority .p1{border-color:#24506b;background:linear-gradient(135deg,#0e1e2d,#0a1624)}
.sys-cfg-priority .p1 b{color:#9fd3f5}
.sys-cfg-note{border:1px solid #1d3b50;border-radius:8px;background:#0a1826;color:#8faec5;font-size:12px;line-height:1.65;padding:8px 11px;margin:0 0 10px}
.sys-cfg-tabs{margin:0 0 12px;padding:6px;gap:6px}
.sys-cfg-tabs .v46-tab{display:inline-flex;align-items:center;gap:7px;padding:7px 9px;border:1px solid #1e3c56;border-radius:8px;background:linear-gradient(180deg,#102336,#0a1826);color:#a7c1d9;font-weight:600;cursor:pointer;box-shadow:inset 0 1px 0 rgba(255,255,255,.035),0 1px 2px rgba(0,0,0,.2);transition:background .15s,border-color .15s,color .15s,transform .15s,box-shadow .15s}
.sys-cfg-tabs .v46-tab:hover{background:linear-gradient(180deg,#14334c,#0d2437);border-color:#3d7ca7;color:#eaf7ff;transform:translateY(-1px);box-shadow:0 4px 12px rgba(0,0,0,.28)}
.sys-cfg-tabs .v46-tab:active{transform:translateY(0);box-shadow:none}
.sys-cfg-tabs .v46-tab:focus-visible{outline:2px solid #3f8fc8;outline-offset:2px}
.sys-cfg-tabs .v46-tab.on{background:linear-gradient(180deg,#12473b,#0c2d27);border-color:#2f8f7b;color:#98f1d9;box-shadow:inset 0 0 0 1px rgba(62,175,147,.28),0 2px 8px rgba(0,0,0,.26)}
.sys-cfg-tabs .v46-tab.util{background:linear-gradient(180deg,#10283d,#0b1d2d);border-color:#315773}
.sys-cfg-tab-icon{display:inline-flex;align-items:center;justify-content:center;min-width:19px;height:17px;padding:0 4px;border:1px solid #21415b;border-radius:4px;background:#0a1826;color:#77add2;font-size:11px;font-weight:600;line-height:1}
.sys-cfg-tab-label{white-space:nowrap}
.sys-cfg-tab-go{font-size:12px;line-height:1;color:#5d85a2;transition:color .15s,transform .15s}
.sys-cfg-tabs .v46-tab:hover .sys-cfg-tab-go{color:#88ddff;transform:translateX(2px)}
.sys-cfg-tabs .v46-tab.on .sys-cfg-tab-go{color:#74d9c0}
.sys-cfg-tab-count{font-size:11px;line-height:1.5;color:#6f8ba4;background:#0a1826;border:1px solid #173146;border-radius:99px;padding:0 5px}
.sys-cfg-tabs .v46-tab.on .sys-cfg-tab-count{color:#8cf3d9;border-color:#246157;background:#0c2724}
.sys-cfg-page{display:none;border:1px solid #1b3a52;border-radius:11px;background:linear-gradient(160deg,#0d1f30,#0a1624);padding:12px 13px}
.sys-cfg-page.on{display:block}
.sys-cfg-page.p0{border-left:3px solid #c99a45;border-color:#544326;border-left-color:#c99a45;background:linear-gradient(160deg,#191b16,#0a1624 58%)}
.sys-cfg-page.p1{border-left:3px solid #3c779b}
.sys-cfg-page-head{display:flex;align-items:center;gap:9px;flex-wrap:wrap;margin:0 0 10px}
.sys-cfg-page-head h3{margin:0;font-size:14px;color:#dcecff}
.sys-cfg-page-head .hint{flex:1;min-width:180px;margin:0}
.sys-cfg-page .sys-cfg-grid{padding:0}
.sys-cfg-maint-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.sys-cfg-maint-card{border:1px solid #1b3a52;border-radius:10px;background:#0a1826;padding:11px 12px;min-width:0}
.sys-cfg-maint-card b{display:block;color:#dcecff;font-size:13px;margin-bottom:4px}
.sys-cfg-maint-card p{color:#8faec5;font-size:12px;line-height:1.6;margin:0 0 9px}
.sys-cfg-json-tools{display:flex;gap:8px;flex-wrap:wrap;margin:0 0 9px}
.sys-cfg-search-empty{display:none;margin:0 0 10px}
.sys-cfg-badge{display:inline-flex;align-items:center;padding:1px 7px;border-radius:99px;border:1px solid #2a4a63;background:#102133;color:#9fc7e8;font-size:12px;font-weight:500;line-height:1.6;white-space:nowrap}
.sys-cfg-badge.p0{color:#ffd28a;border-color:#6b5128;background:#241d12}
.sys-cfg-badge.p1{color:#9fd3f5;border-color:#2b5a78;background:#102435}
.sys-cfg-group{border:1px solid #1b3a52;border-radius:11px;background:linear-gradient(160deg,#0d1f30,#0a1624);margin-top:10px}
.sys-cfg-group.p0{border-left:3px solid #c99a45;border-color:#544326;background:linear-gradient(160deg,#191b16,#0a1624 58%)}
.sys-cfg-group.p1{border-left:3px solid #3c779b}
.sys-cfg-group>summary{cursor:pointer;padding:11px 13px;color:#dcecff;font-size:12px;font-weight:600;list-style:none;display:flex;align-items:center;justify-content:flex-start;gap:10px;flex-wrap:wrap}
.sys-cfg-group>summary .hint{margin-left:auto}
.sys-cfg-group>summary::-webkit-details-marker{display:none}
.sys-cfg-group>summary:before{content:"▸";color:#5de0c0;margin-right:7px;transition:transform .15s}
.sys-cfg-group[open]>summary:before{transform:rotate(90deg)}
.sys-cfg-group>summary .hint{font-weight:400}
.sys-cfg-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px 12px;padding:2px 13px 14px}
.sys-cfg-field{min-width:0}
.sys-cfg-field.wide{grid-column:1/-1}
.sys-cfg-field label{display:block;color:#9fb6cd;font-size:12px;margin:0 0 5px;line-height:1.4}
.sys-cfg-field .input{width:100%;padding:8px 9px;font-size:12px;border-radius:8px}
.sys-cfg-field .sys-cfg-num{position:relative}
.sys-cfg-field .sys-cfg-num .input{padding-right:36px;appearance:textfield;-moz-appearance:textfield}
.sys-cfg-field .sys-cfg-num .input::-webkit-inner-spin-button,.sys-cfg-field .sys-cfg-num .input::-webkit-outer-spin-button{-webkit-appearance:none;margin:0}
.sys-cfg-field textarea.input{resize:vertical;min-height:52px;line-height:1.6}
.sys-cfg-field .hint{margin-top:3px;font-size:12px}
.sys-cfg-llm-editor{margin-top:12px;border:1px solid #1b3a52;border-radius:10px;background:#091725;padding:11px 12px}
.sys-cfg-llm-head{display:flex;align-items:flex-start;justify-content:space-between;gap:9px;flex-wrap:wrap;margin:0 0 9px}
.sys-cfg-llm-head h4{margin:0 0 3px;font-size:13px;color:#dcecff}
.sys-cfg-llm-head .hint{margin:0;font-size:12px;line-height:1.55}
.sys-cfg-llm-default{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin:0 0 10px;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826}
.sys-cfg-llm-default label{margin:0;color:#9fb6cd;font-size:12px;white-space:nowrap}
.sys-cfg-llm-default select.input{flex:1;min-width:220px;width:auto;padding:8px 9px;font-size:12px;border-radius:8px}
.sys-cfg-llm-default .hint{flex:1 0 100%;margin:0;font-size:12px;line-height:1.5}
.sys-cfg-llm-models{display:flex;flex-direction:column;gap:9px}
.sys-cfg-llm-model{border:1px solid #1d3b52;border-radius:9px;background:linear-gradient(160deg,#0c1d2d,#091622);padding:9px 10px;min-width:0}
.sys-cfg-llm-model-head{display:flex;align-items:center;justify-content:space-between;gap:8px;margin:0 0 7px}
.sys-cfg-llm-model-title{color:#9fd3f5;font-size:12px;font-weight:600}
.sys-cfg-llm-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:9px 11px}
.sys-cfg-llm-grid .sys-cfg-field label{margin-bottom:4px}
.sys-cfg-llm-checks{grid-column:1/-1;display:flex;gap:2px 24px;flex-wrap:wrap;border-top:1px dashed #17354b;padding-top:5px}
.sys-cfg-llm-checks .sys-cfg-field{flex:0 1 auto;min-width:170px}
.sys-cfg-llm-empty{padding:12px 10px}
@media(max-width:1100px){.sys-cfg-llm-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:700px){.sys-cfg-llm-grid{grid-template-columns:1fr}.sys-cfg-llm-default select.input{min-width:0;width:100%}}
.sys-cfg-check{display:flex!important;align-items:center;gap:7px;color:#cfe6f8!important;font-size:12px!important;margin:0!important;padding:7px 0;cursor:pointer}
.sys-cfg-check input{appearance:none;-webkit-appearance:none;width:15px;height:15px;border:1px solid #2a5570;border-radius:4px;background:#081421;margin:0;position:relative;cursor:pointer;flex:0 0 auto}
.sys-cfg-check input:checked{background:#123b35;border-color:#35d7b5;box-shadow:0 0 0 2px #35d7b522}
.sys-cfg-check input:checked:after{content:"";position:absolute;left:4px;top:1px;width:4px;height:8px;border:solid #8cf3d9;border-width:0 2px 2px 0;transform:rotate(45deg)}
.sys-cfg-toolbar{position:sticky;top:0;z-index:3;background:#081422ee;border-bottom:1px solid #19354c;padding:9px 0;margin-bottom:10px;display:flex;justify-content:space-between;gap:8px 14px;flex-wrap:wrap;align-items:center;backdrop-filter:blur(4px)}
.sys-cfg-tools{display:flex;gap:8px;flex-wrap:wrap;align-items:center;min-width:0}
.sys-cfg-tools.end{margin-left:auto;justify-content:flex-end}
.sys-cfg-toolbar .btn{padding:7px 10px;font-size:12px}
.sys-cfg-toolbar .input.search{width:auto;min-width:200px;max-width:320px;padding:7px 9px;font-size:12px}
.sys-cfg-summary{display:flex;gap:6px;flex-wrap:wrap;align-items:center}
.sys-json{max-height:320px;overflow:auto;background:#06101b;border:1px solid #19354c;border-radius:9px;padding:10px;font:12px/1.55 var(--mono);color:#a9c8e2;white-space:pre-wrap;word-break:break-all}
.sys-modal{position:fixed;inset:0;background:#020912cc;backdrop-filter:blur(3px);z-index:70;display:none;place-items:center;padding:24px}
.sys-modal.on{display:grid}
.sys-modal-card{width:min(900px,100%);max-height:86vh;display:flex;flex-direction:column;background:linear-gradient(160deg,#102338,#081422);border:1px solid #2a4c68;border-radius:15px;box-shadow:0 30px 90px #000b}
.sys-modal-head{display:flex;justify-content:space-between;gap:12px;align-items:flex-start;padding:16px 18px;border-bottom:1px solid #1b3248}
.sys-modal-head h3{margin:0;font-size:15px;color:#e5f4ff}.sys-modal-head .hint{margin-top:4px}
.sys-modal-body{padding:14px 18px;overflow:auto;flex:1}
.sys-modal-foot{display:flex;justify-content:flex-end;gap:8px;padding:12px 18px;border-top:1px solid #1b3248}
.sys-diff-table td,.sys-diff-table th{white-space:normal;word-break:break-all;max-width:320px}
@media(max-width:1100px){.sys-cfg-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}
.number-stepper button:active{transform:translateY(1px)}
.toast{position:fixed;right:22px;bottom:22px;background:#102b3d;border:1px solid #2e6a69;color:#bff8e9;padding:11px 14px;border-radius:9px;font-size:12px;z-index:9;box-shadow:0 10px 30px #0008}
.toast.err{border-color:#73313b;color:#ffb3bb;background:#2b151b}
/* 桌面端：左侧功能标题列表固定，右侧功能页面独立滚动，互不连带（必须晚于 .side/.main/.top 基础规则） */
@media(min-width:901px){
  #consolePane{height:100vh;min-height:0;overflow:hidden}
  .side{position:sticky;top:0;height:100vh;overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable}
  .main{height:100vh;overflow-y:auto;overscroll-behavior:contain;scrollbar-gutter:stable;padding-top:0}
  .top{position:sticky;top:0;z-index:6;margin:0 -30px 24px;padding:20px 30px 14px;
    background:linear-gradient(180deg,#0a1728 0,#08111f 100%);border-bottom:1px solid rgba(29,53,80,.7)}
}
@media(max-width:900px){#consolePane{grid-template-columns:1fr}.side{display:flex;flex-direction:row;overflow:auto;padding:10px;align-items:center;width:100%;min-width:0}.side .brand,.side .tag,.side .meta,.side .spacer{display:none}.nav{white-space:nowrap;flex:0 0 auto}.main{padding:18px}.grid{grid-template-columns:repeat(2,1fr)}.user-summary{grid-template-columns:repeat(2,1fr)}}
@media(max-width:560px){.grid{grid-template-columns:1fr}.field-row{grid-template-columns:1fr}.top{display:block}.top-actions{margin-top:12px;justify-content:flex-start}.user-toolbar .input,.user-toolbar .input.search{min-width:0;width:100%}.drawer-body{padding:16px}.drawer-head{padding:16px}.drawer-stats{grid-template-columns:1fr 1fr}}
.v46-tabs{display:flex;gap:6px;align-items:center;flex-wrap:wrap;margin:0 0 16px;padding:6px;background:#091725;border:1px solid #17314a;border-radius:12px}
.v46-tab{border:1px solid transparent;background:transparent;color:#8ea9c3;border-radius:8px;padding:8px 11px;font-size:12px}
.v46-tab:hover{background:#10263a;color:#e5f4ff}.v46-tab.on{background:#11352f;border-color:#246157;color:#8cf3d9}
.v46-panel{display:none}.v46-panel.on{display:block}.v46-legacy{display:block}
.v46-kpis{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:10px;margin-bottom:14px}
.v46-kpi{background:#0b1b2b;border:1px solid #19354c;border-radius:10px;padding:12px}
.v46-kpi span{display:block;color:#7895b1;font-size:12px}.v46-kpi b{display:block;color:#e5f4ff;font:600 19px var(--mono);margin-top:6px}
.v46-kpi b.ok{color:#72e8c4}.v46-kpi b.warn{color:#ffd28a}.v46-kpi b.danger{color:#ff9ba5}.v46-kpi b.up{color:#ff9ba5}.v46-kpi b.down{color:#72e8c4}
.v46-section{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:14px;margin-top:13px}
.v46-section h3{font-size:13px;margin:0 0 10px;color:#dcecff;display:flex;gap:8px;align-items:center;justify-content:space-between}
.v46-section h3 .hint{font-weight:400}
.v46-toolbar{display:flex;gap:7px;flex-wrap:wrap;align-items:center;margin:0 0 10px}
.v46-toolbar .input{width:auto;min-width:130px;padding:7px 9px;font-size:12px}
.v46-toolbar .input.search{min-width:220px}
.v46-json{background:#07111d;border:1px solid #19354c;border-radius:8px;padding:10px;color:#b9d7ef;font:12px/1.6 var(--mono);white-space:pre-wrap;max-height:360px;overflow:auto}
.v46-toolbar .btn{padding:7px 9px;font-size:12px}
.v46table{width:100%;font-size:12px;table-layout:auto}.v46table th,.v46table td{padding:7px 8px}.v46table td{white-space:nowrap}
.v46-link{color:#7aa7ff;cursor:pointer;text-decoration:underline;text-underline-offset:2px}
.v46-badge{display:inline-block;padding:1px 6px;border-radius:99px;font-size:12px;border:1px solid #315d86;color:#8fc9ff;background:#10263a}
.v46-badge.ok{color:#72e8c4;border-color:#236354;background:#0f2c27}.v46-badge.warn{color:#ffd28a;border-color:#75572a;background:#2e2515}
.v46-badge.danger{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.v46-note{display:flex;gap:7px;align-items:flex-start;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:12px;line-height:1.6;margin-bottom:6px}
.v46-note .meta{color:#6886a2;font-size:12px;margin-top:3px}
.v46-alert-row{align-items:center;gap:14px;padding:8px 12px;line-height:1.35;white-space:nowrap;overflow:hidden}
.v46-alert-row .v46-badge{flex:0 0 auto}
.v46-alert-row .ov-alert-title{flex:0 1 220px;min-width:100px;overflow:hidden;text-overflow:ellipsis;font-weight:600;color:#dcecff}
.v46-alert-row .ov-alert-meta{flex:0 0 auto;color:#7895b1;font-size:12px}
.v46-alert-row .ov-alert-detail{flex:1 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis;color:#9fb6cd}
.v46-alert-row .btn{flex:0 0 auto;margin:0!important;padding:4px 8px}
.v46-split{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:12px;align-items:start}
@media(max-width:1500px){.v46-split{grid-template-columns:1fr}}
.v46-timeline{max-height:360px;overflow:auto}
.v46-form{display:flex;gap:7px;flex-wrap:wrap;align-items:flex-end;margin:8px 0 12px}
.v46-form .field{margin:0;min-width:120px}.v46-form .field.grow{flex:1;min-width:240px}
.v46-form input,.v46-form select,.v46-form textarea{padding:7px 9px;font-size:12px}
.v46-form textarea{min-height:52px;resize:vertical}
.v46-empty{color:#6d89a3;text-align:center;padding:18px;font-size:12px}
/* 市场驾驶舱：卡片/图表间距随视口自适应，避免指标块挤压 */
.mkt-cockpit{--mkt-gap:clamp(11px,1.1vw,16px)}
.mkt-cockpit .v46-section{padding:17px 18px;margin-top:calc(var(--mkt-gap) + 2px)}
.mkt-cockpit .v46-section h3{margin-bottom:12px}
.mkt-cockpit .v46-kpis{gap:var(--mkt-gap);margin:4px 0 calc(var(--mkt-gap) + 4px)}
.mkt-cockpit .mkt-admin-breadth{margin-top:calc(var(--mkt-gap) + 2px)}
.mkt-cockpit .mkt-admin-breadth .v46-kpi{padding:11px 12px}
.mkt-cockpit .mkt-admin-breadth .v46-kpi b{font-size:17px;white-space:nowrap}
.mkt-cockpit .v46-kpi{padding:13px 15px;min-height:76px;border-radius:11px}
.mkt-cockpit .mkt-admin-split{gap:var(--mkt-gap);margin-bottom:30px}
.mkt-cockpit .v46table th,.mkt-cockpit .v46table td{padding:9px 10px}
.mkt-admin-status{--mkt-gap:clamp(11px,1.1vw,16px);display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:var(--mkt-gap);margin-bottom:calc(var(--mkt-gap) + 2px)}.mkt-admin-status>div{border:1px solid #19354c;border-radius:10px;padding:11px 13px;background:#0a1826}
.mkt-admin-status span{display:block;color:#7895b1;font-size:12px;letter-spacing:.4px}
.mkt-admin-status b{display:block;margin-top:5px;color:#dcecff;font:600 12px var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.mkt-admin-status b.ok{color:#72e8c4}.mkt-admin-status b.warn{color:#ffd28a}.mkt-admin-status b.danger{color:#ff9ba5}
.mkt-admin-index-grid{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:8px}
.mkt-admin-index{border:1px solid #19354c;border-radius:10px;padding:10px 11px;background:linear-gradient(150deg,#10263a,#0a1624)}
.mkt-cockpit .mkt-admin-index-grid{gap:var(--mkt-gap)}
.mkt-cockpit .mkt-admin-index{padding:12px 14px;min-height:82px}
.mkt-admin-index .nm{display:flex;justify-content:space-between;gap:6px;color:#8ea9c3;font-size:12px}
.mkt-admin-index .px{margin-top:6px;font:700 18px var(--mono);color:#e5f4ff}
.mkt-admin-index .sub{display:flex;justify-content:space-between;margin-top:4px;color:#6886a2;font-size:12px}
.mkt-admin-split{display:grid;grid-template-columns:1.1fr .9fr;gap:12px;align-items:start}
.mkt-admin-trend{display:flex;flex-direction:column;gap:7px;margin-top:4px}
.mkt-admin-trend-row{display:grid;grid-template-columns:66px minmax(120px,1fr) 62px 180px;gap:9px;align-items:center}
.mkt-admin-trend-row>span:first-child{color:#8ea9c3;font:600 12px var(--mono)}
.mkt-admin-trend-bar{height:6px;border-radius:99px;background:#0b1b2b;border:1px solid #17324a;overflow:hidden}
.mkt-admin-trend-bar i{display:block;height:100%;background:linear-gradient(90deg,#2cb89a,#5de0c0)}
.mkt-admin-trend-row>b{font:600 12px var(--mono);color:#dcecff;text-align:right}
.mkt-admin-trend-row>.meta{color:#6886a2;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-admin-check{display:inline-flex;align-items:center;gap:5px;color:#9fb6cd;font-size:12px;white-space:nowrap}
.mkt-up{color:#ff9ba5}.mkt-down{color:#72e8c4}.mkt-flat{color:#9fb6cd}
.mkt-admin-sect{display:inline-flex;align-items:center;gap:5px;padding:2px 7px;border:1px solid #246157;border-radius:99px;background:#11352f;color:#8cf3d9;font-size:12px}
.v46-kpis.mkt-admin-kpis{grid-template-columns:repeat(4,minmax(0,1fr))}
.v46-kpis.mkt-admin-kpis.mkt-admin-breadth{grid-template-columns:repeat(8,minmax(0,1fr));gap:8px}
.mkt-admin-toolbar .input.search{flex:1 1 300px;max-width:420px}
/* 全市场浏览：左侧榜单 + 右侧选中股票投研详情（v4.20.6） */
.mkt-all-layout{display:grid;grid-template-columns:minmax(0,1fr) 700px;gap:16px;align-items:start}
.mkt-all-left>.hint{font-size:12px;line-height:1.6;color:#7f9bb5}
.mkt-all-left{min-width:0}
.mkt-all-table .v46table{font-size:12.5px;table-layout:fixed}
.mkt-all-table .v46table th,.mkt-all-table .v46table td{padding:6px 7px}
.mkt-all-table .v46table tbody tr{cursor:pointer;transition:background .14s,border-color .14s}
.mkt-all-table .v46table tbody tr:hover{background:#0e2337}
.mkt-all-table .v46table tbody tr.on{background:linear-gradient(90deg,#123148,#0d2031);box-shadow:inset 3px 0 0 #53d7c0}
.mkt-name-cell{white-space:normal!important;line-height:1.35}
.mkt-name-cell b{display:block;color:#e2f2ff;font-weight:600}
.mkt-name-cell span{display:block;color:#6f8ca7;font-size:12px;margin-top:2px;overflow:hidden;text-overflow:ellipsis;max-width:180px}
.mkt-sd{background:linear-gradient(160deg,#0c1d2d,#08131e);border:1px solid #1b3b55;border-radius:14px;padding:10px 0;position:sticky;top:110px;margin-top:17px;max-height:calc(100vh - 320px);display:flex;flex-direction:column;overflow:hidden;box-shadow:0 12px 30px rgba(0,0,0,.2);z-index:4}
.mkt-sd-body{flex:1 1 auto;min-height:0;overflow:auto;padding:0 14px;overscroll-behavior:contain;scrollbar-width:thin;scrollbar-color:#2a5677 #081420;scrollbar-gutter:stable}
.mkt-sd-head{display:flex;justify-content:space-between;gap:10px;align-items:flex-start}
.mkt-sd-eyebrow{color:#5f87a8;font-size:12px;letter-spacing:1.1px;text-transform:uppercase}
.mkt-sd-head h3{margin:3px 0 0;color:#edf7ff;font-size:18px;line-height:1.25}
.mkt-sd-sub{color:#7795b1;font-size:12px;margin-top:4px;line-height:1.55}
.mkt-sd-quote{text-align:right;flex:0 0 auto}
.mkt-sd-quote b{display:block;font:700 22px var(--mono);color:#eff9ff;line-height:1.1}
.mkt-sd-quote span{display:block;font:600 12px var(--mono);margin-top:4px}
.mkt-sd-tags{display:flex;flex-wrap:wrap;gap:5px;margin:9px 0 3px}
.mkt-sd-tags .v46-badge{font-size:12px;padding:2px 7px}
.mkt-sd-search{margin:12px 0 11px}
.mkt-sd-search .input{width:100%;padding:8px 10px;font-size:12px}
.mkt-sd-chart{border:1px solid #17374f;border-radius:10px;background:#07131f;padding:7px 8px 5px;margin:10px 0}
.mkt-sd-chart-head{display:flex;justify-content:space-between;gap:10px;color:#8aa8c0;font-size:12px;line-height:1.45;margin-bottom:5px}
.mkt-sd-chart svg{display:block;width:100%;height:96px}
.mkt-sd-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px;margin:9px 0}
.mkt-sd-metric{border:1px solid #17334a;border-radius:8px;background:#0a1926;padding:8px 9px;min-width:0}
.mkt-sd-metric span{display:block;color:#718da7;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-sd-metric b{display:block;margin-top:3px;color:#dcecff;font:600 14px var(--mono);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-sd-block{border-top:1px solid #17334a;padding-top:10px;margin-top:10px}
.mkt-sd-block h4{display:flex;align-items:center;justify-content:space-between;gap:8px;margin:0 0 8px;color:#a9c6df;font-size:13px;font-weight:600}
.mkt-sd-block h4 em{font-style:normal;color:#5e7d98;font-size:12px;font-weight:400}
.mkt-sd-flow{display:grid;gap:7px}
.mkt-sd-flow .sd-flow-row{display:grid;grid-template-columns:96px minmax(0,1fr) 92px 58px;align-items:center;gap:8px;font-size:12px}
.mkt-sd-flow .sd-flow-row>span{color:#7795b1;white-space:nowrap}
.mkt-sd-flow .sd-flow-bar{height:6px;border-radius:99px;background:#0a1a28;border:1px solid #17334a;position:relative;overflow:hidden}
.mkt-sd-flow .sd-flow-bar i{position:absolute;top:0;bottom:0;border-radius:99px}
.mkt-sd-flow .sd-flow-bar i.up{left:50%;background:linear-gradient(90deg,rgba(255,143,160,.35),#ff6b7a)}
.mkt-sd-flow .sd-flow-bar i.down{right:50%;background:linear-gradient(270deg,rgba(83,215,192,.35),#20d3a4)}
.mkt-sd-flow .sd-flow-bar u{position:absolute;left:50%;top:-1px;bottom:-1px;width:1px;background:rgba(255,255,255,.22)}
.mkt-sd-flow .sd-flow-row b{text-align:right;font:600 12px var(--mono);white-space:nowrap}
.mkt-sd-flow .sd-flow-row small{text-align:right;color:#7c99b3;font:12px var(--mono);white-space:nowrap}
.mkt-sd-factor{display:flex;gap:8px;padding:6px 0;border-bottom:1px dashed #142c41}
.mkt-sd-factor:last-child{border-bottom:0}
.mkt-sd-factor i{flex:0 0 3px;border-radius:99px;background:#4b6e8d;margin:2px 0}
.mkt-sd-factor.up i{background:#53d7c0}.mkt-sd-factor.down i{background:#ff8fa0}.mkt-sd-factor.warn i{background:#e6bd73}
.mkt-sd-factor b{display:block;color:#dfeeff;font-size:13px;font-weight:600}
.mkt-sd-factor p{margin:3px 0 0;color:#7c99b3;font-size:12px;line-height:1.65}
.mkt-sd-rows{display:grid;gap:6px}
.mkt-sd-row{display:flex;justify-content:space-between;gap:8px;font-size:12px;color:#7795b1}
.mkt-sd-row b{color:#d9eaff;font:600 12px var(--mono);white-space:nowrap}
.mkt-sd-score{display:grid;grid-template-columns:56px minmax(0,1fr) 30px;gap:7px;align-items:center;margin:7px 0;font-size:12px;color:#8daac4}
.mkt-sd-score .bar{height:5px;background:#0a1a28;border:1px solid #17334a;border-radius:99px;overflow:hidden}
.mkt-sd-score .bar i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#348fbb,#63e0cf)}
.mkt-sd-score em{font-style:normal;text-align:right;color:#e2f2ff;font:600 12px var(--mono)}
.mkt-sd-reason{color:#6f8ca7;font-size:12px;line-height:1.55;margin:-1px 0 6px 63px}
.mkt-sd-note{color:#6f8ca7;font-size:12px;line-height:1.65;margin-top:10px;padding-top:9px;border-top:1px solid #17334a}
.mkt-sd-loading{color:#7e9bb5;text-align:center;padding:36px 10px;font-size:12px;line-height:1.7}
.mkt-sd-empty{color:#6d89a3;text-align:center;padding:24px 8px;font-size:12px}
@media(max-width:1699px){.mkt-all-layout{grid-template-columns:minmax(0,1fr)}.mkt-sd{position:static;max-height:none;margin-top:0;width:100%;max-width:700px;justify-self:start}.mkt-sd-body{overflow:visible}.mkt-name-cell span{max-width:none}}
/* 股票池 v4.15：池况、规则、候选与结构画像 */
.v46-pool-toolbar .input.search{flex:1 1 220px;max-width:420px}
.v46-pool-head{display:flex;gap:16px;align-items:center;justify-content:space-between;flex-wrap:wrap;margin:2px 0 12px}
.v46-pool-title{display:flex;gap:9px;align-items:center;color:#e5f4ff;font:600 15px var(--mono)}
.v46-pool-sub{color:#7895b1;font-size:12px;margin-top:4px}
.v46-pool-progress{flex:1 1 320px;min-width:220px}
.v46-pool-track{height:8px;border:1px solid #19354c;background:#071421;border-radius:99px;overflow:visible;position:relative}
.v46-pool-track i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#277d72,#5de0c0)}
.v46-pool-target{position:absolute;top:-4px;bottom:-4px;width:2px;background:#ffd28a;border-radius:2px;opacity:.85}
.v46-pool-progress>span{position:relative;display:block;height:16px;color:#6886a2;font:12px var(--mono);margin-top:6px}
.v46-pool-progress>span i{position:absolute;top:0;font-style:normal;white-space:nowrap}
.v46-pool-progress>span .cur{left:0}
.v46-pool-progress>span .goal{transform:translateX(-50%)}
.v46-pool-progress>span .max{right:0}
.v46-pool-kpis{grid-template-columns:repeat(6,minmax(0,1fr));margin-bottom:10px}
.v46-pool-chips{display:flex;gap:6px;flex-wrap:wrap}
.v46-pool-chip{display:inline-flex;gap:5px;align-items:center;border:1px solid #19354c;background:#0a1826;border-radius:8px;padding:4px 8px;color:#8ea9c3;font-size:12px}
.v46-pool-chip b{color:#dcecff;font:600 12px var(--mono)}
.v46-pool-rule-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;align-items:start}
.v46-pool-rule{border:1px solid #19354c;border-radius:9px;padding:10px 11px;background:#0a1826;min-width:0;align-self:start}
.v46-pool-rule h4{margin:0 0 7px;color:#dcecff;font-size:12px;display:flex;gap:6px;align-items:center;justify-content:space-between}
.v46-pool-rule li{list-style:none;padding:3px 0;color:#9fb6cd;font-size:12px;line-height:1.55;display:flex;gap:6px;align-items:flex-start}
.v46-pool-rule li:before{content:"";flex:0 0 4px;height:4px;border-radius:50%;background:#35d7b5;margin-top:6px}
.v46-pool-rule li.warn:before{background:#ffbf69}.v46-pool-rule li.hard:before{background:#ff9ba5}
.v46-pool-rule .meta{color:#6886a2;font-size:12px;line-height:1.6;margin-top:5px}
.v46-pool-checks{display:flex;gap:6px;flex-wrap:wrap;margin-top:7px}
.v46-pool-check{display:inline-flex;gap:5px;align-items:center;border:1px solid #19354c;border-radius:7px;padding:5px 7px;background:#0a1826;color:#9fb6cd;font-size:12px}
.v46-pool-check.pass{border-color:#236354;color:#8cf3d9;background:#0f2c27}
.v46-pool-check.warn{border-color:#75572a;color:#ffd28a;background:#2e2515}
.v46-pool-check.block{border-color:#6b2b37;color:#ff9ba5;background:#2b141a}
.v46-pool-check.pending{border-color:#315d86;color:#8fc9ff}
.v46-pool-subcell{color:#6886a2;font-size:12px;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:130px}
.v46-pool-subcell.warn{color:#ffd28a}
.v46-pool-actions{display:flex;gap:4px;flex-wrap:nowrap}
#v46PoolAdd{scroll-margin-top:110px}
.v46-pool-reason{max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#9fb6cd}
@media(max-width:1100px){.v46-pool-kpis{grid-template-columns:repeat(3,minmax(0,1fr))}.v46-pool-rule-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:700px){.v46-pool-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.v46-pool-head{display:block}.v46-pool-progress{margin-top:10px}}
@media(max-width:1700px){.mkt-admin-status{grid-template-columns:repeat(3,minmax(0,1fr))}.mkt-admin-index-grid{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:1100px){.v46-kpis{grid-template-columns:repeat(3,minmax(0,1fr))}.v46-kpis.mkt-admin-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.v46-kpis.mkt-admin-kpis.mkt-admin-breadth{grid-template-columns:repeat(4,minmax(0,1fr))}.mkt-admin-status{grid-template-columns:repeat(3,minmax(0,1fr))}.mkt-admin-index-grid{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:700px){.v46-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.v46-kpis.mkt-admin-kpis.mkt-admin-breadth{grid-template-columns:repeat(2,minmax(0,1fr))}.v46-split{grid-template-columns:1fr}.sys-cfg-grid{grid-template-columns:1fr}.sys-cfg-priority{grid-template-columns:1fr}.sys-cfg-maint-grid{grid-template-columns:1fr}.mkt-admin-status{grid-template-columns:repeat(2,minmax(0,1fr))}.mkt-admin-index-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.mkt-admin-split{grid-template-columns:1fr}.mkt-admin-trend-row{grid-template-columns:44px minmax(70px,1fr) 46px 116px}}
/* 数据与来源 */
.src-hero{display:flex;justify-content:space-between;gap:18px;align-items:flex-start;padding:18px 20px;margin-bottom:14px;border:1px solid #1d4154;border-radius:14px;background:linear-gradient(135deg,#0d2835,#0b1828 58%,#101d31);box-shadow:inset 0 1px 0 #35d7b51a}
.src-hero h3{font-size:18px;margin:2px 0 7px;color:#e8f8ff}.src-hero p{margin:0;color:#8faec5;font-size:12px;line-height:1.8;max-width:760px}.src-hero .eyebrow{margin-bottom:0;color:#5de0c0}
.src-lock{flex:0 0 245px;border:1px solid #5d4a2c;border-radius:11px;padding:11px 13px;background:#241d13}.src-lock b{display:block;color:#ffd28a;font-size:12px;margin-bottom:4px}.src-lock span{display:block;color:#bba27a;font-size:12px;line-height:1.6}
.src-health{display:flex;flex-direction:column;gap:7px}.grid.two.src-overview-grid{align-items:stretch}.src-overview-grid>.card{display:flex;flex-direction:column;min-height:0}.src-overview-grid>.card>h3{flex:0 0 auto}#srcUsageBars{flex:1;justify-content:space-between;gap:14px;min-height:0}.src-health-row{display:grid;grid-template-columns:8px minmax(96px,1fr) max-content max-content;gap:8px;align-items:center;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:12px;color:#a9c2d7}.src-health-row .dot{width:7px;height:7px;border-radius:50%;background:#5f7c96}.src-health-row.ok .dot{background:#35d7b5;box-shadow:0 0 8px #35d7b5}.src-health-row.warn .dot{background:#ffbf69}.src-health-row.bad .dot{background:#ff6b7a}.src-health-row b{color:#dcecff;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.src-health-row .lat{text-align:right;font-family:var(--mono);color:#7aa7ff;white-space:nowrap}.src-health-row .st{text-align:right;font-size:12px;color:#8ea9c3;white-space:nowrap}
.src-toolbar{display:flex;gap:7px;flex-wrap:wrap;align-items:center;margin:0 0 10px}.src-toolbar .input{width:auto;min-width:160px;padding:7px 9px;font-size:12px}.src-toolbar .btn{padding:6px 9px;font-size:12px}
.src-kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-bottom:12px}.src-kpis>div{border:1px solid #19354c;border-radius:10px;background:#0b1b2b;padding:11px}.src-kpis span{display:block;color:#7895b1;font-size:12px}.src-kpis b{display:block;margin-top:5px;color:#e5f4ff;font:600 18px var(--mono)}
.src-empty{color:#6d89a3;text-align:center;padding:20px;font-size:12px}.src-note{display:flex;gap:9px;align-items:flex-start;padding:9px 10px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:12px;color:#9fb6cd;line-height:1.6;margin-bottom:7px}.src-note b{color:#dcecff}.src-note .tag{flex:0 0 auto}.src-mono{font-family:var(--mono);font-size:12px;color:#8ea9c3;word-break:break-all}
/* 表格列宽由 uiKitJS 统一按最长内容计算（管理端/玩家端一致） */
.src-h-time{white-space:nowrap}
.src-cat-title{display:flex;align-items:center;justify-content:space-between;gap:8px;margin:15px 0 7px;color:#8cf3d9;font-size:12px}.src-cat-title span{color:#6886a2;font-size:12px;font-weight:400}
.src-row-actions{display:flex;gap:5px;flex-wrap:wrap}.src-pill{display:inline-block;padding:1px 6px;border-radius:99px;font-size:12px;border:1px solid #315d86;color:#8fc9ff;background:#10263a}.src-pill.ok{color:#72e8c4;border-color:#236354;background:#0f2c27}.src-pill.warn{color:#ffd28a;border-color:#75572a;background:#2e2515}.src-pill.danger{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.src-form{display:grid;grid-template-columns:1fr 1fr;gap:11px 12px}.src-form label{display:flex;flex-direction:column;gap:5px;color:#8faec5;font-size:12px}.src-form label.src-wide{grid-column:1/-1}.src-form .input,.src-form select{padding:8px 9px;font-size:12px;background:#091725;border:1px solid #24455e;border-radius:7px;color:#dcecff}.src-form .hint{margin:0}.src-form .src-check{flex-direction:row;align-items:center;gap:7px;color:#b8cfe2}.src-form .src-check input{accent-color:#35d7b5;width:14px;height:14px}
.src-health-ctl{display:flex;gap:12px;align-items:flex-end;flex-wrap:wrap}.src-health-ctl label{display:flex;flex-direction:column;gap:5px;color:#8faec5;font-size:12px}.src-health-ctl .input{width:130px;padding:8px 9px;font-size:12px}.src-health-ctl label.src-check{flex-direction:row;align-items:center;gap:7px;padding-bottom:8px;color:#b8cfe2}
.src-form input[type=number],.src-health-ctl input[type=number]{appearance:textfield;-moz-appearance:textfield}.src-form input[type=number]::-webkit-outer-spin-button,.src-form input[type=number]::-webkit-inner-spin-button,.src-health-ctl input[type=number]::-webkit-outer-spin-button,.src-health-ctl input[type=number]::-webkit-inner-spin-button{-webkit-appearance:none;margin:0}
@media(max-width:900px){.src-hero{display:block}.src-lock{margin-top:12px}.src-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.src-health-row{grid-template-columns:8px minmax(70px,1fr) max-content max-content}.src-form{grid-template-columns:1fr}}
{{UIKIT_CSS}}
/* 运营概览 v4.18：驾驶舱、全量用户与单用户抽屉 */
.ov-head{display:flex;justify-content:space-between;align-items:flex-start;gap:10px;flex-wrap:wrap;margin-bottom:10px}
.ov-statusline{display:flex;align-items:center;gap:8px;flex-wrap:wrap;min-height:28px;color:#9fb6cd;font-size:12px}
.ov-dot{width:7px;height:7px;border-radius:50%;background:#5f7c96;box-shadow:0 0 8px #5f7c96}
.ov-dot.ok{background:#35d7b5;box-shadow:0 0 8px #35d7b5}.ov-dot.warn{background:#ffbf69;box-shadow:0 0 8px #ffbf69}.ov-dot.danger{background:#ff6b7a;box-shadow:0 0 8px #ff6b7a}
.ov-statusline .mono{color:#6d89a3;font-size:12px}
.ov-ranges{display:flex;gap:5px;flex-wrap:wrap;align-items:center}
.ov-chip{border:1px solid #19354c;background:#0a1826;color:#8ea9c3;border-radius:7px;padding:5px 9px;font-size:12px}
.ov-chip:hover{border-color:#315d86;color:#dcecff}.ov-chip.on{border-color:#246157;background:#11352f;color:#8cf3d9}
.ov-head-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.ov-kpis{grid-template-columns:repeat(8,minmax(0,1fr));gap:8px;margin-bottom:10px}
.ov-kpis .v46-kpi{padding:9px 8px}
.ov-kpis .v46-kpi b{font-size:17px}
.v46-kpi .ov-kpi-sub{display:block;color:#6886a2;font-size:12px;line-height:1.45;margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ov-dashboard{display:flex;flex-direction:column;gap:12px;margin-top:0}
.ov-row{display:grid;gap:12px;align-items:stretch;min-width:0}
.ov-row-business{grid-template-columns:minmax(0,2fr) minmax(300px,1fr)}
.ov-row-flow{grid-template-columns:minmax(0,3fr) minmax(0,2fr)}
.ov-flow-sum{display:flex;flex-wrap:wrap;gap:6px 20px;font-size:12px;color:#7895b1;margin:0 0 10px}
.ov-flow-sum b{font:600 14px var(--mono)}
.ov-flow-list{display:grid;gap:7px}
.ov-flow-item{display:grid;grid-template-columns:100px minmax(0,1fr) 96px 60px;align-items:center;gap:9px;font-size:12px}
.ov-flow-item>span{color:#7795b1;white-space:nowrap}
.ov-flow-track{height:6px;border-radius:99px;background:#0a1a28;border:1px solid #17334a;position:relative;overflow:hidden}
.ov-flow-track i{position:absolute;top:0;bottom:0;border-radius:99px}
.ov-flow-track i.up{left:50%;background:linear-gradient(90deg,rgba(255,143,160,.32),#ff6b7a)}
.ov-flow-track i.down{right:50%;background:linear-gradient(270deg,rgba(83,215,192,.32),#20d3a4)}
.ov-flow-track u{position:absolute;left:50%;top:-1px;bottom:-1px;width:1px;background:rgba(255,255,255,.22)}
.ov-flow-item>b{text-align:right;font:600 12px var(--mono);white-space:nowrap}
.ov-flow-item>small{text-align:right;color:#7c99b3;font:12px var(--mono);white-space:nowrap}
.ov-flow-rank{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.ov-flow-rank h5{margin:0 0 6px;font-size:12px;color:#7c99b3;font-weight:500}
.ov-flow-rank .fr{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:8px;align-items:center;padding:5px 0;border-bottom:1px dashed #142c41;font-size:12px;cursor:pointer}
.ov-flow-rank .fr:last-child{border-bottom:0}
.ov-flow-rank .fr:hover b{color:#8cf3d9}
.ov-flow-rank .fr .nm{min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;color:#dcecff}
.ov-flow-rank .fr .nm i{font-style:normal;color:#6886a2;margin-left:5px;font:12px var(--mono)}
.ov-flow-rank .fr b{font:600 12px var(--mono);white-space:nowrap}
.ov-flow-axis{display:grid;grid-template-columns:100px minmax(0,1fr) 96px 60px;gap:9px;align-items:center;margin:2px 0 5px;font-size:11px;color:#5f7c96}
.ov-flow-axis .ax{position:relative;display:flex;justify-content:space-between;align-items:center;padding:0 2px}
.ov-flow-axis .ax u{position:absolute;left:50%;transform:translateX(-50%);text-decoration:none;color:#57748e;font:11px var(--mono)}
.ov-flow-axis .ax i{font-style:normal}
.ov-flow-empty{display:flex;flex-direction:column;gap:7px;padding:14px 13px;border:1px dashed #1d3b50;border-radius:9px;background:#0a1826;color:#8faec5;font-size:12px;line-height:1.65}
.ov-flow-empty b{color:#dcecff;font-size:12px;font-weight:600}
.ov-flow-empty .acts{display:flex;flex-wrap:wrap;gap:8px;margin-top:2px}
.ov-row-users{grid-template-columns:minmax(0,4fr) minmax(0,2fr) minmax(0,3fr)}
.ov-row-system{grid-template-columns:repeat(3,minmax(0,1fr))}
.ov-dashboard .v46-section{margin-top:0;padding:12px 14px;min-width:0}
.ov-dashboard .v46-section h3{margin-bottom:8px}
.ov-section-sub{color:#6886a2;font-size:12px;margin:-2px 0 8px;line-height:1.6}
.ov-exception{display:flex;gap:6px;align-items:center;padding:4px 7px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:12px;line-height:1.4;margin-bottom:0;min-width:0}
.ov-exception-grid{display:grid;grid-template-columns:1fr;gap:6px}
.ov-exception.warn{border-color:#5d4a2c;background:#18160f}.ov-exception.danger{border-color:#542833;background:#1c1016}.ov-exception.ok{border-color:#236354;background:#0f2c27}
.ov-exception .tag{flex:0 0 auto;font:12px var(--mono);padding:1px 4px;border-radius:4px;border:1px solid #315d86;color:#8fc9ff}
.ov-exception.warn .tag{color:#ffd28a;border-color:#75572a}.ov-exception.danger .tag{color:#ff9ba5;border-color:#6b2b37}.ov-exception.ok .tag{color:#72e8c4;border-color:#236354}
.ov-exception-text{flex:1;min-width:0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ov-exception b{color:#dcecff;font-weight:500;font-size:12px}.ov-exception .detail{display:inline;color:#7895b1;font-size:12px;margin-left:5px}
.ov-exception button{margin-left:0;flex:0 0 auto;padding:2px 6px;font-size:12px}
.ov-attention{padding:10px 14px;min-width:0}
.ov-attention h3{margin-bottom:6px}
.ov-convert-card{display:flex;flex-direction:column}
.ov-convert-box{flex:1;display:flex;flex-direction:column;justify-content:center;min-height:176px;background:#0a1826;border:1px solid #19354c;border-radius:10px;padding:12px 14px}
.ov-funnel-kpis{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-bottom:10px}
.ov-funnel-kpi span{display:block;color:#7895b1;font-size:12px}
.ov-funnel-kpi b{display:block;color:#dcecff;font:600 14px var(--mono);margin-top:2px}
.ov-struct-tabs{display:flex;gap:5px;flex-wrap:wrap;margin:0 0 8px}
.ov-struct-pane{min-height:160px}
.ov-row-users .v46-section{display:flex;flex-direction:column}
.ov-row-users #ovHeatmap,.ov-row-users .ov-struct-pane{flex:1}
.ov-row-users #ovHeatmap,.ov-row-users .ov-struct-pane{display:flex;flex-direction:column;justify-content:center}
.ov-row-users > .v46-section:nth-child(2) .ov-donut{width:100px;height:100px}
.ov-row-users > .v46-section:nth-child(2) .ov-donut:after{inset:20px}
.ov-row-users > .v46-section:nth-child(2) .ov-donut-wrap{gap:10px}
.ov-row-users > .v46-section:nth-child(2) .ov-donut-legend{min-width:96px}
.ov-row-users > .v46-section:nth-child(2) .ov-chip{padding:4px 7px;font-size:12px}
.ov-row-system .v46-section{display:flex;flex-direction:column}
.ov-row-system .ov-fresh-grid{flex:1;grid-auto-rows:minmax(0,1fr)}
.ov-row-system .ov-attention #ovExceptions{flex:1;display:flex;flex-direction:column;justify-content:flex-start}
.ov-funnel-row .fill{height:100%;background:linear-gradient(90deg,#7aa7ff,#5de0c0);border-radius:6px}.ov-fresh-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px}
.ov-fresh-item{border:1px solid #19354c;border-radius:8px;background:#0a1826;padding:7px 8px}
.ov-fresh-item span{display:block;color:#7895b1;font-size:12px}.ov-fresh-item b{display:block;color:#dcecff;font:600 12px var(--mono);margin-top:5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ov-fresh-item b.ok{color:#72e8c4}.ov-fresh-item b.warn{color:#ffd28a}.ov-fresh-item b.danger{color:#ff9ba5}
.ov-chart{width:100%;height:190px;display:block;margin-top:4px;border:1px solid #17324a;border-radius:9px;background:#071421;overflow:hidden}
.ov-chart text{fill:#7895b1;font:12px var(--mono)}
.ov-chart-legend{display:flex;gap:12px;flex-wrap:wrap;align-items:center;color:#8ea9c3;font-size:12px;margin-bottom:5px}
.ov-chart-legend .k{display:inline-flex;align-items:center;gap:5px}.ov-chart-legend .sw{width:16px;height:2px;border-radius:2px;background:#5de0c0}
.ov-metric-chips{display:flex;gap:5px;flex-wrap:wrap;margin:0 0 6px}
.ov-metric-chip{border:1px solid #19354c;background:#0a1826;color:#8ea9c3;border-radius:6px;padding:4px 7px;font-size:12px}
.ov-metric-chip.on{border-color:#246157;color:#8cf3d9;background:#11352f}
.ov-bar-row{display:grid;grid-template-columns:86px minmax(70px,1fr) 40px;align-items:center;gap:8px;font-size:12px;color:#9fb6cd;margin:7px 0}
.ov-bar-row .track{height:7px;background:#0a1725;border:1px solid #17324a;border-radius:99px;overflow:hidden}
.ov-bar-row .fill{height:100%;background:linear-gradient(90deg,#35d7b5,#7aa7ff);border-radius:99px}
.ov-bar-row .num{text-align:right;font-family:var(--mono);color:#dcecff}
.ov-heat{display:grid;grid-template-columns:32px repeat(24,minmax(0,1fr));gap:2px;margin-top:5px}
.ov-heat-day{font-size:12px;color:#7895b1;display:flex;align-items:center;justify-content:flex-end;padding-right:3px}
.ov-heat-hour{font:12px var(--mono);color:#5f7c98;text-align:center;overflow:hidden;white-space:nowrap}
.ov-heat-cell{height:16px;border-radius:3px;background:#0a1826;border:1px solid #152b3f}
.ov-heat-cell:hover{border-color:#5de0c0}
.ov-heat-legend{display:flex;align-items:center;gap:6px;font-size:12px;color:#7895b1;margin-top:7px}
.ov-heat-legend .sw{width:9px;height:9px;border-radius:2px;border:1px solid #1c3b55}
.ov-rank-list{display:flex;flex-direction:column;gap:4px;margin-top:4px}
.ov-rank-cols{display:grid;grid-template-columns:1fr 1fr;gap:12px}
.ov-side-col .ov-rank-cols{grid-template-columns:1fr}
@media(min-width:1400px){.ov-side-col .ov-rank-cols{grid-template-columns:1fr 1fr}}
.ov-rank-item{display:grid;grid-template-columns:18px minmax(0,1fr) auto;gap:7px;align-items:center;border:1px solid #172e43;border-radius:7px;background:#0a1826;padding:5px 7px;cursor:pointer}
.ov-rank-item:hover{border-color:#2a5d70;background:#0d2234}
.ov-rank-item .no{font:600 12px var(--mono);color:#7895b1;text-align:center}
.ov-rank-item .who{min-width:0}.ov-rank-item .who b{display:block;font-size:12px;color:#dcecff;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.ov-rank-item .who span{display:block;font-size:12px;color:#6886a2;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ov-rank-item .val{font:600 12px var(--mono);text-align:right;white-space:nowrap}
.ov-rank-empty{font-size:12px;color:#6886a2;padding:6px 0}
.ov-donut-wrap{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.ov-donut{width:118px;height:118px;border-radius:50%;position:relative;flex:0 0 auto;background:#0a1826;border:1px solid #19354c}
.ov-donut:after{content:"";position:absolute;inset:24px;border-radius:50%;background:#0b1b2b;border:1px solid #19354c}
.ov-donut-center{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;z-index:1;gap:2px}
.ov-donut-center b{font:600 17px var(--mono);color:#e5f4ff}.ov-donut-center span{font-size:12px;color:#7895b1}
.ov-donut-legend{display:flex;flex-direction:column;gap:6px;font-size:12px;color:#9fb6cd;min-width:120px;flex:1}
.ov-donut-legend .item{display:flex;align-items:center;gap:6px}.ov-donut-legend .sw{width:8px;height:8px;border-radius:2px}.ov-donut-legend .grow{flex:1}.ov-donut-legend b{font-family:var(--mono);color:#dcecff}
.ov-funnel{display:flex;flex-direction:column;gap:8px;margin-top:4px}
.ov-funnel-row{display:grid;grid-template-columns:56px minmax(20px,1fr) 54px;gap:6px;align-items:center;font-size:12px;color:#9fb6cd}
.ov-funnel-row .track{height:12px;border:1px solid #17324a;border-radius:6px;background:#0a1826;overflow:hidden}
.ov-funnel-row .fill{height:100%;background:linear-gradient(90deg,#7aa7ff,#5de0c0);border-radius:6px}
.ov-funnel-row b{text-align:right;font-family:var(--mono);color:#dcecff}
.ov-user-section{margin-top:12px}
.ov-user-toolbar{display:flex;gap:7px;flex-wrap:wrap;align-items:center;margin:0 0 10px}
.ov-user-toolbar .input{width:auto;min-width:120px;padding:7px 9px;font-size:12px}
.ov-user-toolbar .input.search{min-width:190px}
.ov-user-toolbar .btn{padding:7px 9px;font-size:12px}
.ov-user-pager{display:flex;gap:7px;justify-content:flex-end;align-items:center;margin-top:9px;color:#7895b1;font-size:12px}
.ov-user-pager .btn{padding:4px 7px;font-size:12px}
.ov-user-actions{display:flex;gap:5px;align-items:center}
.ov-user-wrap{overflow-x:hidden}
.ov-user-table{table-layout:fixed;font-size:12px}
.ov-user-table th,.ov-user-table td{padding:8px 7px;overflow:hidden;text-overflow:ellipsis}
.ov-user-row{cursor:pointer}
.ov-user-table th{font-size:12px}
.ov-user-table .ov-user-name div{overflow:hidden;text-overflow:ellipsis}
.ov-user-table .ov-user-name .code{font-size:12px;margin-top:2px}
.ov-user-drawer{width:min(520px,100vw)}
.ov-drawer-head{display:flex;justify-content:space-between;align-items:flex-start;gap:10px;padding:18px 20px;border-bottom:1px solid #1b3248}
.ov-drawer-head h3{font-size:17px;margin:3px 0 4px}.ov-drawer-body{padding:18px 20px;overflow:auto;flex:1}
.ov-drawer-stats{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px;margin:13px 0}
.ov-drawer-stat{border:1px solid #19354c;border-radius:8px;background:#0b1b2b;padding:9px}.ov-drawer-stat span{display:block;color:#7895b1;font-size:12px}.ov-drawer-stat b{display:block;color:#e5f4ff;font:600 13px var(--mono);margin-top:4px}
.ov-spark{width:100%;height:70px;display:block;border:1px solid #17324a;border-radius:8px;background:#071421;margin-top:4px}
.ov-spark text{fill:#6886a2;font:12px var(--mono)}
.ov-audit-cols{display:grid;grid-template-columns:1fr;gap:5px;align-content:start}
.ov-audit-cols .ov-mini-item{display:flex;align-items:center;gap:6px;padding:5px 8px;font-size:12px;line-height:1.35;white-space:nowrap;overflow:hidden}
.ov-audit-cols .ov-mini-item b{flex:0 0 auto;max-width:30%;overflow:hidden;text-overflow:ellipsis;font-size:12px;color:#dcecff}
.ov-audit-cols .ov-mini-item .ov-audit-time{flex:0 0 auto;font:12px var(--mono);color:#7895b1}
.ov-audit-cols .ov-mini-item .meta{display:inline;flex:0 0 auto;margin:0;font-size:12px;color:#7895b1}
.ov-audit-cols .ov-mini-item .ov-audit-detail{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;font-size:12px;color:#9fb6cd}
.ov-mini-item div{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media(max-width:1200px){.ov-row-users{grid-template-columns:repeat(2,minmax(0,1fr))}.ov-rank-card{grid-column:1/-1}}
.ov-mini-list{display:flex;flex-direction:column;gap:5px}.ov-mini-item{border:1px solid #172e43;border-radius:7px;background:#0a1826;padding:7px 8px;font-size:12px;color:#9fb6cd;line-height:1.5}
.ov-mini-item b{color:#dcecff;font-weight:500}.ov-mini-item .meta{display:block;color:#6886a2;font-size:12px;margin-top:2px}
@media(max-width:1100px){.ov-kpis{grid-template-columns:repeat(4,minmax(0,1fr))}.ov-user-toolbar .input.search{min-width:150px}}
@media(max-width:900px){.ov-audit-cols{grid-template-columns:1fr}.ov-exception-grid{grid-template-columns:1fr}.ov-row-flow,.ov-row-business,.ov-row-users,.ov-row-system{grid-template-columns:1fr}.ov-rank-card{grid-column:auto}}
@media(max-width:700px){.ov-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.ov-fresh-grid{grid-template-columns:1fr}.ov-user-toolbar .input,.ov-user-toolbar .input.search{width:100%;min-width:0}.ov-head{display:block}.ov-head-actions{margin-top:9px}.ov-rank-cols{grid-template-columns:1fr}}
@media(max-width:640px){.ov-kpis{grid-template-columns:1fr}.ov-drawer-stats{grid-template-columns:repeat(2,minmax(0,1fr))}}
.admin-level-banner{padding:9px 14px;border-radius:9px;border:1px solid #2a4a66;background:#0d2135;color:#cfe6ff;font-size:12px;line-height:1.6;margin-bottom:12px}
.admin-level-banner.warn{border-color:#7a5a1c;background:#2a2110;color:#ffd68a}
.admin-level-banner.hidden{display:none}
/* ===== 报表中心（管理端全用户投资报表） ===== */
.arep-bar{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:12px 14px;display:flex;flex-direction:column;gap:9px;margin-bottom:13px}
.arep-range{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.arep-presets{display:flex;gap:3px;background:#0a1826;padding:3px;border-radius:9px;border:1px solid #1d3b54}
.arep-presets button{padding:6px 11px;font-size:12px;border:0;background:transparent;color:#8ea9c3;border-radius:7px;white-space:nowrap}
.arep-presets button:hover{color:#e5f4ff}
.arep-presets button.on{background:#11352f;color:#8cf3d9;font-weight:700}
.arep-date{display:flex;align-items:center;gap:5px;font-size:12px;color:#7895b1}
.arep-date .input{width:auto;height:32px;padding:0 8px;font-size:12px;border-radius:8px}
.arep-range .input{width:auto;height:32px;padding:0 9px;font-size:12px;border-radius:8px}
.arep-range .input.arep-inline-select{min-width:210px}
.arep-range .input.arep-trade-q{min-width:220px}
.arep-range .btn{padding:6px 11px;font-size:12px;border-radius:8px}
.arep-meta{display:flex;gap:5px 16px;flex-wrap:wrap;font-size:12px;color:#7895b1;line-height:1.7}
.arep-meta b{color:#dcecff;font-weight:600}
.arep-kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:11px;margin-bottom:13px}
.arep-kpi{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:13px 15px;position:relative;overflow:hidden;min-width:0}
.arep-kpi .k{font-size:12px;color:#7895b1}
.arep-kpi .v{font:700 21px var(--mono);margin-top:5px;color:#e5f4ff;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.arep-kpi .v small{font-size:12px;font-weight:500;color:#7895b1;margin-left:3px}
.arep-kpi .s{font-size:12px;color:#6886a2;margin-top:4px;line-height:1.55}
.arep-kpi:after{content:"";position:absolute;right:-22px;top:-22px;width:82px;height:82px;border-radius:50%;filter:blur(24px);opacity:.18;background:var(--acc);pointer-events:none}
.arep-kpi.up:after{background:#ff7a8a}.arep-kpi.down:after{background:#2fd3a8}.arep-kpi.gold:after{background:var(--warn)}.arep-kpi.purple:after{background:#a78bfa}
.arep-up{color:#ff9ba5!important}.arep-down{color:#72e8c4!important}.arep-flat{color:#dcecff!important}.arep-muted{color:#6886a2!important}
.arep-two{display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:13px;margin-top:13px;align-items:start}
.arep-chart{position:relative;min-height:180px}
.arep-chart svg{display:block;width:100%;height:230px}
.arep-chart.sm svg{height:180px}
.arep-legend{display:flex;gap:16px;flex-wrap:wrap;font-size:12px;color:#7895b1;margin-top:7px}
.arep-legend i{display:inline-block;width:9px;height:9px;border-radius:3px;margin-right:5px;vertical-align:-1px}
.arep-pos-list{display:flex;flex-direction:column;gap:9px;max-height:250px;overflow:auto;padding-right:3px}
.arep-pos-row{display:grid;grid-template-columns:minmax(110px,1.05fr) minmax(80px,1.35fr) minmax(96px,auto);gap:10px;align-items:center;font-size:12px}
.arep-pos-name{display:flex;flex-direction:column;gap:2px;min-width:0}
.arep-pos-name b{font-weight:600;color:#dcecff;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.arep-pos-name span{font-size:12px;color:#6886a2;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.arep-pos-track{height:10px;border-radius:6px;background:#0a1826;border:1px solid #17324a;position:relative;overflow:hidden}
.arep-pos-bar{position:absolute;top:0;bottom:0;left:0;border-radius:6px;background:linear-gradient(90deg,rgba(255,123,138,.45),#ff7a8a)}
.arep-pos-bar.loss{background:linear-gradient(90deg,rgba(47,211,168,.45),#2fd3a8)}
.arep-pos-val{font:600 12px var(--mono);text-align:right;white-space:nowrap;line-height:1.45}
.arep-pos-val small{display:block;font-size:12px;color:#7895b1;font-weight:500}
.arep-empty{padding:24px 12px;text-align:center;font-size:12px;color:#7895b1;line-height:1.8}
.arep-note{font-size:12px;color:#7895b1;line-height:1.85;margin-top:11px;padding:11px 13px;border:1px solid #17314a;border-radius:10px;background:#091725}
.arep-note b{color:#8cf3d9}
.arep-scroll{max-height:430px}
.arep-tbl th.num,.arep-tbl td.num{text-align:right}
.arep-pager{display:flex;gap:8px;justify-content:flex-end;align-items:center;margin-top:9px;color:#7895b1;font-size:12px;flex-wrap:wrap}
.arep-pager .btn{padding:4px 8px;font-size:12px}
.arep-detail-btn{color:#7aa7ff;cursor:pointer;text-decoration:underline;text-underline-offset:2px;background:none;border:0;padding:0;font-size:12px}
.arep-sub-board{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-bottom:12px}
.arep-sub-board.five{grid-template-columns:repeat(5,minmax(0,1fr))}
.arep-mini-stat{border:1px solid #19354c;border-radius:10px;background:#0b1b2b;padding:10px 12px;min-width:0}
.arep-mini-stat span{display:block;color:#7895b1;font-size:12px}
.arep-mini-stat b{display:block;color:#e5f4ff;font:600 16px var(--mono);margin-top:4px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media(max-width:1180px){.arep-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.arep-two{grid-template-columns:1fr}}
@media(max-width:700px){.arep-kpis{grid-template-columns:1fr}.arep-sub-board,.arep-sub-board.five{grid-template-columns:repeat(2,minmax(0,1fr))}}
.chart-hit{fill:transparent;pointer-events:all;cursor:crosshair}
#admtip{position:fixed;z-index:9999;pointer-events:none;display:none;min-width:120px;max-width:340px;padding:8px 10px;border-radius:8px;
 background:var(--panel2,rgba(8,14,26,.96));border:1px solid var(--line,rgba(55,226,255,.3));box-shadow:0 10px 30px rgba(0,0,0,.5);
 color:var(--text,#dbe9ff);font-size:12px;line-height:1.7}
#admtip b{color:var(--acc,#fff)}
#admtip .tv-sub{color:var(--muted,#8ca3bd)}
/* ===== 复盘（管理端） ===== */
.drv-bar{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:11px 14px;display:flex;flex-direction:column;gap:8px;margin-bottom:13px}
.drv-bar-row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.drv-field{display:flex;align-items:center;gap:6px;margin:0;font-size:12px;color:#7895b1}
.drv-field .input{width:auto;height:32px;padding:0 9px;font-size:12px;border-radius:8px}
.drv-field select.input{min-width:190px}
.drv-bar-row .btn{padding:6px 11px;font-size:12px;border-radius:8px}
.drv-sp{flex:1 1 auto}
.drv-meta{display:flex;gap:5px 16px;flex-wrap:wrap;font-size:12px;color:#7895b1;line-height:1.7}
.drv-meta b{color:#dcecff;font-weight:600}
.drv-layout{display:grid;grid-template-columns:320px minmax(0,1fr);gap:13px;align-items:start}
.drv-side{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:11px;min-width:0}
.drv-side-h{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:2px 2px 8px}
.drv-side-h b{color:#dcecff;font-size:13px}
.drv-count{font-size:12px;color:#7895b1;background:#0a1826;border:1px solid #17314a;border-radius:99px;padding:1px 8px;line-height:1.6}
.drv-side-list{display:flex;flex-direction:column;gap:7px;max-height:calc(100vh - 270px);min-height:200px;overflow-y:auto;padding-right:3px}
.drv-card{display:block;width:100%;text-align:left;border:1px solid #19354c;border-radius:10px;background:#0a1826;padding:9px 10px;color:var(--text);cursor:pointer;font:inherit;transition:border-color .15s,background .15s}
.drv-card:hover{border-color:#2c6a8e;background:#0c1f31}
.drv-card.on{border-color:#246157;background:linear-gradient(150deg,#10312c,#0b1e2c);box-shadow:inset 3px 0 0 var(--acc)}
.drv-card-top{display:flex;align-items:center;justify-content:space-between;gap:6px}
.drv-card-date{font:600 12px var(--mono);color:#dcecff}
.drv-card-user{margin-top:3px;font-size:12px;color:#9fb6cd;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.drv-card-user span{color:#6886a2;margin-left:5px}
.drv-card-sum{margin-top:5px;font-size:12px;line-height:1.55;color:#7895b1;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}
.drv-card-foot{display:flex;align-items:center;justify-content:space-between;gap:6px;margin-top:6px;font-size:12px;color:#6886a2}
.drv-bias{display:inline-flex;align-items:center;padding:1px 7px;border-radius:99px;font-size:12px;font-weight:700;border:1px solid #315d86;background:#10263a;color:#8fc9ff;white-space:nowrap}
.drv-bias.up{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.drv-bias.down{color:#72e8c4;border-color:#236354;background:#0f2c27}
.drv-bias.gold{color:#ffd28a;border-color:#75572a;background:#2e2515}
.drv-side-empty,.drv-placeholder{padding:22px 10px;text-align:center;font-size:12px;color:#6d89a3;line-height:1.8}
.drv-main{min-width:0}
.drv-detail{display:flex;flex-direction:column;gap:12px}
.drv-hero{display:grid;grid-template-columns:minmax(0,1.45fr) minmax(250px,.75fr);gap:12px;align-items:stretch}
.drv-panel{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:13px 15px;min-width:0}
.drv-hero-main{display:flex;flex-direction:column;gap:8px}
.drv-eyebrow{display:flex;align-items:center;gap:7px;flex-wrap:wrap;font-size:12px;color:#7895b1}
.drv-title{display:flex;align-items:baseline;gap:8px;flex-wrap:wrap}
.drv-title .d{font:700 20px var(--mono);color:#e5f4ff;letter-spacing:.2px}
.drv-title .arrow{color:var(--acc);font-weight:700}
.drv-title .n{font-size:12px;color:#8ca3bd}
.drv-title .u{margin-left:auto;font-size:12px;color:#8fc9ff;background:#10263a;border:1px solid #315d86;border-radius:99px;padding:1px 9px;white-space:nowrap}
.drv-summary{font-size:13px;line-height:1.85;color:#dcecff;word-break:break-word}
.drv-hero-foot{display:flex;gap:6px 8px;flex-wrap:wrap;align-items:center;font-size:12px;color:#6886a2;margin-top:auto;padding-top:2px}
.drv-hero-foot .btn{padding:4px 9px;font-size:12px;border-radius:7px}
.drv-hero-foot .gen{margin-right:6px}
.drv-verdict{position:relative;overflow:hidden;background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:13px 15px;min-width:0;display:flex;flex-direction:column}
.drv-verdict:after{content:"";position:absolute;right:-34px;top:-34px;width:130px;height:130px;border-radius:50%;filter:blur(30px);opacity:.22;background:#7aa7ff;pointer-events:none}
.drv-verdict.up:after{background:#ff7a8a}.drv-verdict.down:after{background:#2fd3a8}.drv-verdict.gold:after{background:#ffbf69}
.drv-verdict-top{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:12px;color:#7895b1;position:relative;z-index:1}
.drv-verdict-main{display:flex;align-items:baseline;gap:10px;margin-top:8px;position:relative;z-index:1}
.drv-verdict-main>b{font-size:26px;font-weight:800;line-height:1.2;color:#e5f4ff;letter-spacing:.5px}
.drv-verdict.up .drv-verdict-main>b{color:#ff9ba5}.drv-verdict.down .drv-verdict-main>b{color:#72e8c4}.drv-verdict.gold .drv-verdict-main>b{color:#ffd28a}
.drv-score{margin-left:auto;font-size:12px;color:#8ca3bd;white-space:nowrap;font-variant-numeric:tabular-nums}
.drv-score b{font-size:22px;font-weight:800;color:#e5f4ff;margin-right:2px}
.drv-score small{font-size:12px;color:#7895b1}
.drv-meter{height:6px;border-radius:99px;background:#0a1826;border:1px solid #17314a;overflow:hidden;margin:9px 0 10px;position:relative;z-index:1}
.drv-meter i{display:block;height:100%;border-radius:99px;background:#7aa7ff}
.drv-verdict.up .drv-meter i{background:linear-gradient(90deg,#ff7a8a,#ffb1ba)}
.drv-verdict.down .drv-meter i{background:linear-gradient(90deg,#2fd3a8,#8cf3d9)}
.drv-verdict.gold .drv-meter i{background:linear-gradient(90deg,#ffbf69,#ffd9a0)}
.drv-verdict-meta{display:flex;flex-wrap:wrap;gap:5px 16px;font-size:12px;color:#7895b1;position:relative;z-index:1;margin-top:auto}
.drv-verdict-meta b{color:#dcecff;font-weight:700}
.drv-risk.high{color:#ff9ba5}.drv-risk.mid{color:#ffd28a}.drv-risk.low{color:#72e8c4}
.drv-kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:11px}
.drv-kpi{position:relative;overflow:hidden;min-width:0;background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:12px 14px}
.drv-kpi:after{content:"";position:absolute;right:-24px;top:-24px;width:84px;height:84px;border-radius:50%;filter:blur(24px);opacity:.16;background:#7aa7ff;pointer-events:none}
.drv-kpi.up:after{background:#ff7a8a}.drv-kpi.down:after{background:#2fd3a8}.drv-kpi.gold:after{background:#ffbf69}.drv-kpi.purple:after{background:#a78bfa}
.drv-kpi .k{font-size:12px;color:#7895b1;position:relative;z-index:1}
.drv-kpi .v{font:700 18px var(--mono);margin-top:5px;line-height:1.3;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;color:#e5f4ff;position:relative;z-index:1}
.drv-kpi .v small{font-size:12px;font-weight:500;color:#7895b1;margin-left:2px}
.drv-kpi .s{font-size:12px;color:#6886a2;margin-top:4px;line-height:1.55;position:relative;z-index:1}
.drv-up{color:#ff9ba5!important}.drv-down{color:#72e8c4!important}.drv-flat{color:#dcecff!important}
.drv-sec{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:13px 15px;min-width:0}
.drv-sec-h{display:flex;align-items:center;gap:8px;margin-bottom:10px;flex-wrap:wrap}
.drv-sec-h .dot{flex:0 0 auto;width:7px;height:7px;border-radius:50%;background:var(--acc);box-shadow:0 0 8px var(--acc)}
.drv-sec-h .dot.gold{background:var(--warn);box-shadow:none}.drv-sec-h .dot.warn{background:#ff7a8a;box-shadow:none}.drv-sec-h .dot.purple{background:#a78bfa;box-shadow:none}
.drv-sec-h b{font-size:13px;color:#dcecff;font-weight:700}
.drv-sec-h .cnt{font-size:12px;font-weight:600;color:#8ca3bd;background:#0a1826;border:1px solid #17314a;border-radius:99px;padding:1px 8px;line-height:1.6}
.drv-sec-h .sp{flex:1 1 auto}
.drv-sec-h .btn{padding:4px 9px;font-size:12px;border-radius:7px}
.drv-chips{display:flex;flex-wrap:wrap;gap:6px 8px}
.drv-chip{display:inline-flex;align-items:baseline;gap:5px;padding:4px 9px;border-radius:8px;background:#0a1826;border:1px solid #17314a;font-size:12px;color:#8ca3bd;line-height:1.6;white-space:nowrap}
.drv-chip b{font-weight:700;color:#dcecff;font-variant-numeric:tabular-nums}
.drv-chip.up b{color:#ff9ba5}.drv-chip.down b{color:#72e8c4}.drv-chip.gold b{color:#ffd28a}
.drv-chip small{font-size:12px;color:#6886a2}
.drv-stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(172px,1fr));gap:9px;margin-top:11px}
.drv-stat{border:1px solid #19354c;border-radius:10px;background:#0a1826;padding:9px 11px;min-width:0}
.drv-stat .k{font-size:12px;color:#7895b1}
.drv-stat .v{font:700 15px var(--mono);color:#dcecff;margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.drv-stat .s{font-size:12px;color:#6886a2;margin-top:2px;line-height:1.55}
.drv-gap{margin-top:10px;padding:7px 10px;border-radius:8px;border:1px solid #75572a;background:#241c0e;color:#ffd28a;font-size:12px;line-height:1.65}
.drv-grid{display:grid;grid-template-columns:minmax(0,1.08fr) minmax(0,.92fr);gap:12px;align-items:start}
.drv-col{display:flex;flex-direction:column;gap:12px;min-width:0}
.drv-items{display:flex;flex-direction:column;gap:6px}
.drv-clamp .drv-li:nth-child(n+8){display:none}
.drv-li{display:flex;gap:8px;align-items:flex-start;padding:7px 9px;border-radius:9px;background:#0a1826;border:1px solid #17314a;font-size:12px;line-height:1.7;color:#dcecff;word-break:break-word;min-width:0}
.drv-li .idx{flex:0 0 auto;width:19px;height:19px;margin-top:1px;border-radius:6px;display:inline-flex;align-items:center;justify-content:center;font:700 11px var(--mono);color:#8cf3d9;background:#0d2733;border:1px solid #1d4656}
.drv-li.gold .idx{color:#ffd28a;background:#2a2110;border-color:#5a4520}
.drv-li .tag{flex:0 0 auto;margin-top:1px;padding:0 6px;font-size:12px;line-height:19px;border-radius:6px;background:#10263a;border:1px solid #244964;color:#8fc9ff;white-space:nowrap}
.drv-li .tag.warn{color:#ffd28a;background:#2a2110;border-color:#5a4520}
.drv-li .tag.hold{color:#8cf3d9;background:#0d2733;border-color:#1d4656}
.drv-li .txt{flex:1 1 auto;min-width:0}
.drv-empty{font-size:12px;color:#6d89a3;line-height:1.8;padding:2px 0}
.drv-tbl{width:100%;border-collapse:collapse;font-size:12px}
.drv-tbl th{padding:6px 8px;color:#7895b1;font-weight:500;background:#0a1725;border-bottom:1px solid #162a40;white-space:nowrap;text-align:left}
.drv-tbl td{padding:6px 8px;border-bottom:1px solid #14283d;white-space:nowrap;color:#c7dcf0;text-align:left}
.drv-tbl tr:last-child td{border-bottom:0}
.drv-tbl th.num,.drv-tbl td.num{text-align:right;font-family:var(--mono);font-variant-numeric:tabular-nums}
.drv-tbl td b{color:#dcecff;font-weight:600}
.drv-tbl .sub{font-size:12px;color:#6886a2;margin-top:1px}
.drv-tbl td.reason{max-width:260px;overflow:hidden;text-overflow:ellipsis;color:#8ca3bd}
.drv-tbl-wrap{overflow:auto;max-height:300px;border:1px solid #17314a;border-radius:9px}
.drv-rej{display:flex;flex-wrap:wrap;gap:6px;margin-top:9px;align-items:center;font-size:12px;color:#7895b1}
.drv-rej b{color:#ffd28a;font-weight:600}
.drv-ctx-meta{display:flex;align-items:center;gap:8px;flex-wrap:wrap;font-size:12px;color:#7895b1;line-height:1.7}
.drv-ctx-body{display:none;border-top:1px dashed #17314a;margin-top:10px;padding-top:8px}
.drv-ctx.open .drv-ctx-body{display:block}
.drv-ctx-seg{display:grid;grid-template-columns:96px minmax(0,1fr);gap:10px;padding:7px 0;border-bottom:1px solid #13273b;align-items:start}
.drv-ctx-seg:last-child{border-bottom:0}
.drv-ctx-t{font-size:12px;font-weight:700;color:#8cf3d9;line-height:1.75;white-space:nowrap}
.drv-ctx-b{font-size:12px;line-height:1.8;color:#c7dcf0;white-space:pre-wrap;word-break:break-word;min-width:0}
.drv-ctx-raw{display:none;white-space:pre-wrap;word-break:break-word;font:12px/1.75 var(--mono);color:#b9d7ef;background:#07111d;border:1px solid #19354c;border-radius:8px;padding:10px;margin:0}
.drv-ctx.raw .drv-ctx-raw{display:block}
.drv-ctx.raw .drv-ctx-norm{display:none}
@media(max-width:1320px){.drv-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.drv-hero{grid-template-columns:minmax(0,1fr)}}
@media(max-width:1100px){.drv-grid{grid-template-columns:minmax(0,1fr)}}
@media(max-width:980px){.drv-layout{grid-template-columns:minmax(0,1fr)}.drv-side-list{max-height:320px}.drv-title .u{margin-left:0}}
@media(max-width:700px){.drv-kpis{grid-template-columns:minmax(0,1fr)}.drv-ctx-seg{grid-template-columns:minmax(0,1fr);gap:2px}}
</style>
</head>
<body>
<div id="admtip"></div>
<div id="loginPane">
  <div class="login-card">
    <div class="brand"><div class="mark">灵</div><div><div class="eyebrow">OPERATIONS CONSOLE</div><h1>AI股灵 · 管理端</h1></div></div>
    <div class="login-sub">仅限授权管理员。玩家账号请从用户端登录，管理端不提供注册入口。</div>
    <label for="loginUser">管理员账号</label>
    <input class="input" id="loginUser" autocomplete="username" placeholder="请输入管理员账号">
    <label for="loginPass">密码</label>
    <input class="input" id="loginPass" type="password" autocomplete="current-password" placeholder="请输入密码" onkeydown="if(event.key==='Enter')doLogin()">
    <div id="loginTotpWrap" class="hidden" style="margin-top:10px">
      <label for="loginTotp">动态验证码（已启用 2FA）</label>
      <input class="input" id="loginTotp" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="验证器中的 6 位数字" onkeydown="if(event.key==='Enter')doLogin()">
    </div>
    <button class="btn primary full" id="loginBtn" onclick="doLogin()">登录管理端</button>
    <div class="msg" id="loginMsg"></div>
    <div class="foot">AI股灵 v{{VERSION}} · 管理入口 /admin<br>玩家入口：/</div>
  </div>
</div>

<div id="consolePane" class="hidden">
  <aside class="side">
    <div class="brand"><div class="mark">灵</div><h1>AI股灵</h1></div>
    <div class="tag">ADMIN / OPERATIONS</div>
    <div class="nav on" data-view="overview" onclick="showView('overview')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="7.5" height="7.5" rx="1.5"/><rect x="13.5" y="3" width="7.5" height="7.5" rx="1.5"/><rect x="3" y="13.5" width="7.5" height="7.5" rx="1.5"/><rect x="13.5" y="13.5" width="7.5" height="7.5" rx="1.5"/></svg></span>运营概览</div>
    <div class="nav" data-view="users" onclick="showView('users')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="9" cy="8" r="3.2"/><path d="M3.5 20c.4-3.6 2.6-5.6 5.5-5.6s5.1 2 5.5 5.6"/><path d="M16.5 5.4a2.8 2.8 0 0 1 0 5.2"/><path d="M17.5 14.4c2.1.5 3.4 2.4 3.7 5.1"/></svg></span>用户管理</div>
    <div class="nav" data-view="market" onclick="showView('market')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 19V5"/><path d="M4 19h16"/><path d="M7 15l3-4 3 2 4-6"/></svg></span>市场与数据</div>
    <div class="nav" data-view="eligibility" onclick="showView('eligibility')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6z"/><path d="M9 12l2 2 4-4"/></svg></span>交易资格</div>
    <div class="nav" data-view="trading" onclick="showView('trading')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16"/><path d="M4 12h10"/><path d="M4 17h7"/><path d="M17 12l3 3-3 3"/></svg></span>交易与资金</div>
    <div class="nav" data-view="reports" onclick="showView('reports')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 20V4"/><path d="M4 20h16"/><rect x="7" y="12" width="3" height="5" rx=".6"/><rect x="12" y="8" width="3" height="9" rx=".6"/><rect x="17" y="5" width="3" height="12" rx=".6"/></svg></span>报表中心</div>
    <div class="nav" data-view="ai" onclick="showView('ai')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="7" width="14" height="11" rx="3"/><path d="M9 12h.01M15 12h.01M9 16h6"/><path d="M12 3v4"/></svg></span>AI 决策</div>
    <div class="nav" data-view="operations" onclick="showView('operations')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 7h-5V2"/><path d="M20 7a8 8 0 0 0-14.9 2.5"/><path d="M4 17h5v5"/><path d="M4 17a8 8 0 0 0 14.9-2.5"/></svg></span>榜单与运维</div>
    <div class="nav" data-view="audit" onclick="showView('audit')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 4h9a2 2 0 0 1 2 2v13a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V9"/><path d="M3 4h6v6H3z"/><path d="M9 14h6M9 18h4"/></svg></span>审计与安全</div>
    <div class="nav" data-view="system" onclick="showView('system')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="M4 6h16"/><circle cx="9" cy="6" r="2"/><path d="M4 12h16"/><circle cx="15" cy="12" r="2"/><path d="M4 18h16"/><circle cx="11" cy="18" r="2"/></svg></span>系统与配置</div>
    <div class="spacer"></div>
    <div class="meta">管理端 v{{VERSION}}<br>独立会话 · 独立权限</div>
    <button class="btn danger" onclick="logout()">退出管理端</button>
  </aside>
  <main class="main">
    <div class="top">
      <div><div class="eyebrow">ADMIN WORKSPACE</div><h2 id="viewTitle">运营概览</h2><p id="viewDesc">全局健康、业务转化、用户活跃与重点用户处置入口。</p></div>
      <div class="top-actions"><span class="v46-badge" id="adminLevelBadge">--</span><button class="btn" onclick="refreshCurrent()">刷新当前页</button><button class="btn" onclick="logout()">退出</button></div>
    </div>
    <div id="adminLevelBanner" class="admin-level-banner hidden"></div>

    <section class="view on" id="view-overview">
      <div class="ov-head">
        <div>
          <div class="ov-statusline"><span class="ov-dot" id="ovStatusDot"></span><span id="ovStatusText">正在加载运营数据…</span><span class="mono" id="ovAsOf">--</span></div>
          <div class="ov-ranges" id="ovRanges" role="group" aria-label="时间范围">
            <button class="ov-chip" data-range="today" onclick="ovSetRange('today')">今日</button>
            <button class="ov-chip on" data-range="7d" onclick="ovSetRange('7d')">7 日</button>
            <button class="ov-chip" data-range="30d" onclick="ovSetRange('30d')">30 日</button>
          </div>
        </div>
        <div class="ov-head-actions">
          <span class="hint" id="ovUpdated">--</span>
          <button class="btn mini" onclick="ovExportReport()">导出日报</button>
          <button class="btn mini" id="ovRefreshBtn" onclick="loadOverview(true)">刷新</button>
        </div>
      </div>

      <div id="ovKpis" class="v46-kpis ov-kpis"><div class="v46-empty">加载中…</div></div>

      <div class="ov-dashboard">
        <div class="ov-row ov-row-business">
          <div class="v46-section">
            <h3><span>业务表现</span><span class="hint" id="ovTrendNote">--</span></h3>
            <div class="ov-metric-chips" id="ovMetricChips">
              <button class="ov-metric-chip on" data-metric="equity" onclick="ovSetMetric('equity')">总资产</button>
              <button class="ov-metric-chip" data-metric="active" onclick="ovSetMetric('active')">日活</button>
              <button class="ov-metric-chip" data-metric="login" onclick="ovSetMetric('login')">登录</button>
              <button class="ov-metric-chip" data-metric="trades" onclick="ovSetMetric('trades')">成交</button>
              <button class="ov-metric-chip" data-metric="amount" onclick="ovSetMetric('amount')">成交额</button>
              <button class="ov-metric-chip" data-metric="decisions" onclick="ovSetMetric('decisions')">决策</button>
            </div>
            <div id="ovTrend"><div class="v46-empty">加载中…</div></div>
          </div>
          <div class="v46-section ov-convert-card">
            <h3><span>今日转化</span><span class="hint">决策 → 执行 → 成交</span></h3>
            <div class="ov-convert-box" id="ovFunnel"><div class="v46-empty">加载中…</div></div>
          </div>
        </div>

        <div class="ov-row ov-row-flow">
          <div class="v46-section">
            <h3><span>全市场资金流</span><span class="hint" id="ovFlowNote">--</span></h3>
            <div id="ovFlow"><div class="v46-empty">加载中…</div></div>
          </div>
          <div class="v46-section">
            <h3><span>主力资金榜</span><span class="hint" id="ovFlowRankNote">净流入 / 净流出 Top 5</span></h3>
            <div id="ovFlowRank"><div class="v46-empty">加载中…</div></div>
          </div>
        </div>

        <div class="ov-row"><div class="v46-section">
          <h3><span>组合风控</span><span class="hint" id="ovRiskNote">6R 在险 / 回撤熔断 · ATR 风险单位</span></h3>
          <div id="ovRisk"><div class="v46-empty">加载中…</div></div>
        </div></div>

        <div class="ov-row ov-row-users">
          <div class="v46-section">
            <h3><span>用户活跃</span><span class="hint">近 30 天 · 登录 / 成交 / 决策</span></h3>
            <div id="ovHeatmap"><div class="v46-empty">加载中…</div></div>
          </div>
          <div class="v46-section">
            <h3><span>用户结构</span><span class="hint" id="ovStructNote">--</span></h3>
            <div class="ov-struct-tabs" id="ovStructTabs">
              <button class="ov-chip on" data-struct="mode" onclick="ovStructTab('mode')">AI 模式</button>
              <button class="ov-chip" data-struct="risk" onclick="ovStructTab('risk')">风险风格</button>
              <button class="ov-chip" data-struct="equity" onclick="ovStructTab('equity')">资产分层</button>
              <button class="ov-chip" data-struct="activity" onclick="ovStructTab('activity')">活跃分层</button>
            </div>
            <div class="ov-struct-pane" id="ovStructPane"><div class="v46-empty">加载中…</div></div>
          </div>
          <div class="v46-section ov-rank-card">
            <h3><span>重点用户</span><span class="hint">资产 Top 5 · 7 日回撤 5</span></h3>
            <div id="ovRankings"><div class="v46-empty">加载中…</div></div>
          </div>
        </div>

        <div class="ov-row ov-row-system">
          <div class="v46-section">
            <h3><span>数据健康</span><span class="hint" id="ovFreshNote">--</span></h3>
            <div class="ov-fresh-grid" id="ovFreshness"><div class="v46-empty">加载中…</div></div>
          </div>
          <div class="v46-section">
            <h3><span>最近管理动作</span><span class="hint">最近 6 条</span></h3>
            <div id="ovAudit"><div class="v46-empty">加载中…</div></div>
          </div>
          <div class="v46-section ov-attention">
            <h3><span>需要关注</span><span class="hint" id="ovExceptionNote">--</span></h3>
            <div id="ovExceptions"><div class="v46-empty">加载中…</div></div>
          </div>
        </div>
      </div>
    </section>

    <section class="view" id="view-users">
      <div class="user-summary">
        <div class="sum-card"><div class="k">注册会员</div><div class="v" id="sumUsers">--</div><div class="s">不含管理员</div></div>
        <div class="sum-card"><div class="k">正常账号</div><div class="v" id="sumActive">--</div><div class="s">可登录与交易</div></div>
        <div class="sum-card"><div class="k">禁用账号</div><div class="v" id="sumDisabled">--</div><div class="s">已被阻止登录</div></div>
        <div class="sum-card"><div class="k">已注销</div><div class="v" id="sumDeleted">--</div><div class="s">注销即清空全部数据</div></div>
        <div class="sum-card"><div class="k">会员总资产</div><div class="v" id="sumEquity">--</div><div class="s">现金 + 持仓市值</div></div>
      </div>
      <div class="card mt">
        <h3><span class="dot"></span>用户管理</h3>
        <div class="user-toolbar">
          <input class="input search" id="userSearch" placeholder="搜索用户名 / 昵称 / ID" oninput="userFilterChanged()">
          <select class="input" id="userStatus" onchange="userFilterChanged()"><option value="all">全部状态</option><option value="active">正常</option><option value="disabled">禁用</option><option value="deleted">已注销</option></select>
          <select class="input" id="userRisk" onchange="userFilterChanged()"><option value="all">全部风险</option><option value="aggressive">风险模式</option><option value="balanced">平衡模式</option><option value="conservative">稳重模式</option></select>
          <select class="input" id="userMode" onchange="userFilterChanged()"><option value="all">全部 AI 模式</option><option value="advise">AI 建议</option><option value="auto">AI 自主</option></select>
          <select class="input" id="userSort" onchange="userFilterChanged()"><option value="recent">最近登录</option><option value="equity">总资产从高到低</option><option value="created">注册从新到旧</option><option value="name">用户名 A-Z</option></select>
          <select class="input" id="userPageSize" onchange="state.userPageSize=parseInt(this.value,10)||10;state.userPage=1;renderUsers();saveUiState()"><option value="10">10 条/页</option><option value="20">20 条/页</option><option value="50">50 条/页</option></select>
          <button class="btn" onclick="loadUsers()">刷新用户</button>
          <span class="mono" id="userCount"></span>
        </div>
        <div class="table-wrap"><table><thead><tr><th>用户</th><th>状态</th><th>风险风格</th><th>AI 模式</th><th>总资产</th><th>现金 / 持仓</th><th>最近登录</th><th>操作</th></tr></thead><tbody id="userRows"><tr><td colspan="8" class="empty">加载中…</td></tr></tbody></table></div>
        <div class="user-pager" id="userPager"></div>
      </div>
    </section>

    <section class="view" id="view-eligibility">
      <div class="v46-tabs" id="eligTabs">
        <button class="v46-tab on" data-tab="policy" onclick="eligTab('policy',this)">策略门槛</button>
        <button class="v46-tab" data-tab="users" onclick="eligTab('users',this)">用户授权</button>
        <button class="v46-tab" data-tab="events" onclick="eligTab('events',this)">资格审计</button>
      </div>
      <div id="eligPanel"><div class="empty">加载中…</div></div>
    </section>

    <section class="view" id="view-operations">
      <div class="grid" style="grid-template-columns:1fr 1fr">
        <div class="card"><h3><span class="dot"></span>榜单结算</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">按当前交易日结算排行榜。操作会写入审计日志。</p><button class="btn primary" id="settleBtn" onclick="runSettle()">立即结算今日榜单</button><div id="settleMsg" class="mono" style="margin-top:12px"></div></div>
        <div class="card"><h3><span class="dot"></span>行情 / 日历 / 分红同步</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">从行情源拉取候选池日线、交易日历和公司行为。同步可能需要较长时间。</p><button class="btn" id="syncBtn" onclick="runSync()">开始同步</button><div id="syncMsg" class="mono" style="margin-top:12px"></div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>数据备份</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">打包 data 目录为 ZIP。备份文件只在管理端下载。</p><button class="btn" id="backupBtn" onclick="makeBackup()">生成并下载备份</button><span class="mono" id="backupMsg" style="margin-left:12px"></span></div>
    </section>

    <section class="view" id="view-system">
      <div class="v46-kpis">
        <div class="v46-kpi"><span>服务版本</span><b id="sysKVersion">--</b></div>
        <div class="v46-kpi"><span>行情新鲜度</span><b id="sysKFresh">--</b></div>
        <div class="v46-kpi"><span>配置版本</span><b id="sysKConfig">--</b></div>
        <div class="v46-kpi"><span>最近备份</span><b id="sysKBackup">--</b></div>
        <div class="v46-kpi"><span>未关闭告警</span><b id="sysKAlerts">--</b></div>
      </div>
      <div class="grid two sys-health-grid">
        <div class="card"><h3><span class="dot"></span>运行健康</h3><div class="sys-checks" id="sysChecks"><div class="empty">加载中…</div></div></div>
        <div class="card"><h3><span class="dot"></span>运行资源</h3><div class="status-list" id="sysRuntime"><div><b>状态</b><span>加载中…</span></div></div></div>
      </div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>业务与数据</h3><div class="status-list" id="sysStats"><div><b>状态</b><span>加载中…</span></div></div></div>
        <div class="card"><h3><span class="dot"></span>配置与备份</h3><div class="status-list" id="sysConfigInfo"><div><b>状态</b><span>加载中…</span></div></div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>快捷操作</h3>
        <div class="sys-actions">
          <button class="btn primary" onclick="sysGoTab('config')">配置中心</button>
          <button class="btn" onclick="sysShowDiag()">数据库体检</button>
          <button class="btn" onclick="sysCfgOpenVersions()">配置版本</button>
          <button class="btn" onclick="sysQuickSync()">同步行情</button>
          <button class="btn" onclick="sysQuickSettle()">结算榜单</button>
          <button class="btn" onclick="sysQuickBackup()">立即备份</button>
          <button class="btn" onclick="sysGoTab('security')">安全与会话</button>
        </div>
        <p class="hint" style="margin:10px 0 0">系统页所有写操作都会落审计；数据库体检只读，不会修改数据。</p>
      </div>
    </section>

    <section class="view" id="view-market"></section>

    <section class="view" id="view-trading">
      <div class="grid">
        <div class="card kpi a"><div class="k">会员现金</div><div class="v" id="tCash">--</div><div class="s">账户可用资金</div></div>
        <div class="card kpi b"><div class="k">持仓市值</div><div class="v" id="tPosValue">--</div><div class="s">实时快照</div></div>
        <div class="card kpi c"><div class="k">今日成交</div><div class="v" id="tTodayTrades">--</div><div class="s">笔</div></div>
        <div class="card kpi d"><div class="k">历史挂单</div><div class="v" id="tPending">--</div><div class="s">只读审计</div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>交易资金告警</h3><div id="tradingAlerts" class="alert-list"><div class="empty">加载中…</div></div></div>
      <div class="card mt"><h3><span class="dot"></span>对账与集中度</h3><div id="tradeReconBox"><div class="empty">加载中…</div></div></div>
      <div class="card mt"><h3><span class="dot"></span>最近成交</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>代码</th><th>方向</th><th>数量</th><th>价格</th><th>金额</th><th>费用</th><th>原因</th></tr></thead><tbody id="tradeRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>历史挂单（只读）</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>代码</th><th>方向</th><th>类型</th><th>股数 / 成交</th><th>限价 / 均价</th><th>来源</th><th>状态</th></tr></thead><tbody id="orderRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
        <div class="card"><h3><span class="dot"></span>资金流水</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>类型</th><th>金额</th><th>余额</th><th>原因</th></tr></thead><tbody id="flowRows"><tr><td colspan="6" class="empty">加载中…</td></tr></tbody></table></div></div>
      </div>
      <details class="card mt" style="padding:12px 14px"><summary style="cursor:pointer;font-weight:600;color:#dcecff">策略评估：交易归因 / 影子组合（只读，点击展开）</summary>
<div style="margin-top:10px">
      <div class="card mt"><h3><span class="dot"></span>交易归因 <span class="more" id="attrMeta">近30日 · 已实现盈亏</span></h3>
        <div class="grid" id="attrKpis">
          <div class="card kpi a"><div class="k">已实现盈亏</div><div class="v" id="attrPnl">--</div><div class="s">按成交成本计算</div></div>
          <div class="card kpi b"><div class="k">成交笔数</div><div class="v" id="attrTrades">--</div><div class="s">会员成交</div></div>
          <div class="card kpi c"><div class="k">累计费用</div><div class="v" id="attrFees">--</div><div class="s">佣金+印花税+过户费</div></div>
          <div class="card kpi d"><div class="k">卖出胜率</div><div class="v" id="attrWin">--</div><div class="s">盈利卖出/全部卖出</div></div>
        </div>
        <div class="table-wrap"><table><thead><tr><th>来源 / 策略</th><th>成交</th><th>买入额</th><th>卖出额</th><th>费用</th><th>已实现盈亏</th><th>胜率</th></tr></thead><tbody id="attrRows"><tr><td colspan="7" class="empty">加载中…</td></tr></tbody></table></div>
        <div class="hint" id="attrNote" style="padding:10px 14px 0"></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>影子组合 <span class="more">0 元真实资金 · 只读</span></h3>
        <div class="hint" style="padding:0 14px 8px">玩家用策略与实时行情建立的模拟组合，不占真仓、不进风控；用于观察策略在真实行情下的表现。</div>
        <div class="table-wrap"><table><thead><tr><th>会员</th><th>组合</th><th>策略</th><th>总资产</th><th>收益</th><th>超额</th><th>真实偏差</th><th>基准</th><th>持仓</th><th>最近更新</th></tr></thead><tbody id="shadowRows"><tr><td colspan="10" class="empty">加载中…</td></tr></tbody></table></div>
      </div>
</div></details>
      <div class="card mt"><h3><span class="dot"></span>持仓集中度</h3><div class="table-wrap"><table><thead><tr><th>会员</th><th>代码</th><th>名称</th><th>股数</th><th>成本</th><th>现价</th><th>市值</th><th>盈亏</th><th>盈亏率</th></tr></thead><tbody id="positionRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
    </section>

    <section class="view" id="view-reports"></section>

    <section class="view" id="view-ai">
      <div class="grid">
        <div class="card kpi a"><div class="k">已启用 AI</div><div class="v" id="aEnabled">--</div><div class="s">已配置 Key</div></div>
        <div class="card kpi b"><div class="k">AI 自主运行</div><div class="v" id="aAuto">--</div><div class="s">armed / running</div></div>
        <div class="card kpi c"><div class="k">今日决策</div><div class="v" id="aDecisions">--</div><div class="s">decisions</div></div>
  <div class="card kpi d"><div class="k">今日降级</div><div class="v" id="aFallback">--</div><div class="s">LLM → 规则引擎</div></div>
  </div>
  <div class="card mt"><h3><span class="dot"></span>平台大模型（多模型）</h3>
    <p class="hint" style="margin:6px 0 10px">平台可添加多个大模型并指定默认模型；玩家在「设置 → AI 模型」下拉选择。只有启用且勾选「允许玩家选择」的模型会出现在玩家端。</p>
    <div class="row" style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
      <button class="btn primary" onclick="openLLMConfig()">管理平台模型</button>
      <span class="hint" id="aiLLMSummary">模型目录与启用状态在配置中心维护</span>
    </div>
  </div>
  <div class="card mt"><h3><span class="dot"></span>AI 运行告警</h3><div id="aiAlerts" class="alert-list"><div class="empty">加载中…</div></div></div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>模式分布</h3><div id="aiModeBars" class="mini-bars"><div class="empty">加载中…</div></div></div>
        <div class="card"><h3><span class="dot"></span>运行锁状态</h3><div class="table-wrap"><table><thead><tr><th>会员</th><th>模式</th><th>Key</th><th>状态</th><th>暂停原因</th><th>最近运行</th></tr></thead><tbody id="aiRuntimeRows"><tr><td colspan="6" class="empty">加载中…</td></tr></tbody></table></div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>最近自主运行</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>触发</th><th>状态</th><th>摘要</th><th>错误</th></tr></thead><tbody id="aiRunRows"><tr><td colspan="6" class="empty">加载中…</td></tr></tbody></table></div></div>
      <div class="card mt"><h3><span class="dot"></span>最近 AI 决策</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>代码</th><th>动作</th><th>数量</th><th>价格</th><th>模式</th><th>执行</th><th>原因</th></tr></thead><tbody id="aiDecisionRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
      <div class="card mt"><h3><span class="dot"></span>最近模型调用</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>模型</th><th>模式</th><th>轮次</th><th>Token</th><th>成本</th><th>延迟</th><th>降级</th></tr></thead><tbody id="aiTraceRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
    </section>

    <section class="view" id="view-audit"></section>
  </main>
</div>

<div id="sysInfoModal" class="sys-modal" role="dialog" aria-modal="true" aria-labelledby="sysInfoTitle" onclick="if(event.target===this)sysInfoClose()">
  <div class="sys-modal-card" style="width:min(1040px,100%)">
    <div class="sys-modal-head"><div><h3 id="sysInfoTitle">系统信息</h3><div class="hint" id="sysInfoSub"></div></div><button class="btn mini" onclick="sysInfoClose()">关闭</button></div>
    <div class="sys-modal-body" id="sysInfoBody"><div class="v46-empty">加载中…</div></div>
  </div>
</div>

<div id="sysDiffModal" class="sys-modal" role="dialog" aria-modal="true" aria-labelledby="sysDiffTitle" onclick="if(event.target===this)sysDiffClose()">
  <div class="sys-modal-card">
    <div class="sys-modal-head"><div><h3 id="sysDiffTitle">配置变更确认</h3><div class="hint" id="sysDiffSub"></div></div><button class="btn mini" onclick="sysDiffClose()">关闭</button></div>
    <div class="sys-modal-body" id="sysDiffBody"></div>
    <div class="sys-modal-foot"><button class="btn" onclick="sysDiffClose()">取消</button><button class="btn danger" id="sysDiffRollback" style="display:none" onclick="sysConfirmRollback()">回滚到此版本</button><button class="btn primary" id="sysDiffConfirm" onclick="sysCfgConfirmSave()">确认保存</button></div>
  </div>
</div>

<div id="srcFormModal" class="sys-modal" role="dialog" aria-modal="true" aria-labelledby="srcFormTitle" onclick="if(event.target===this)srcFormClose()">
  <div class="sys-modal-card" style="width:min(760px,100%)">
    <div class="sys-modal-head"><div><h3 id="srcFormTitle">登记数据来源</h3><div class="hint" id="srcFormSub">自定义来源先登记、测试，接入适配器后才能发布给用户。</div></div><button class="btn mini" onclick="srcFormClose()">关闭</button></div>
    <div class="sys-modal-body">
      <div class="src-form">
        <label>来源 ID<input class="input" id="srcFId" maxlength="64" placeholder="custom-news-xxx"></label>
        <label>分类<select class="input" id="srcFCategory"><option value="news">财经资讯</option><option value="search">财经检索</option></select></label>
        <label>名称<input class="input" id="srcFName" maxlength="40" placeholder="例如：财经资讯 API"></label>
        <label>Provider<input class="input" id="srcFProvider" maxlength="40" placeholder="例如：example"></label>
        <label class="src-wide">端点（Endpoint）<input class="input" id="srcFEndpoint" maxlength="300" placeholder="api.example.com 或 https://api.example.com"></label>
        <label>探活路径<input class="input" id="srcFProbePath" maxlength="200" placeholder="/health（可留空）"></label>
        <label>状态<select class="input" id="srcFStatus"><option value="active">启用</option><option value="disabled">停用</option></select></label>
        <label>优先级<input class="input" id="srcFPriority" type="number" min="0" max="9999" value="100"></label>
        <label class="src-check src-wide"><input class="ui-check" type="checkbox" id="srcFPublished"> 发布给用户（仅内置已接入来源可勾选）</label>
        <label class="src-check src-wide"><input class="ui-check" type="checkbox" id="srcFSelectable"> 允许用户在已发布范围内选择（仅资讯/检索）</label>
      </div>
      <div id="srcFormMsg" class="hint" style="margin-top:10px"></div>
    </div>
    <div class="sys-modal-foot"><button class="btn" onclick="srcFormClose()">取消</button><button class="btn primary" id="srcFSave" onclick="srcFormSave()">保存</button></div>
  </div>
</div>

<div id="userOverlay" class="overlay" onclick="closeUserDrawer()"></div>
<aside id="userDrawer" class="drawer" role="dialog" aria-modal="true" aria-labelledby="drawerName">
  <div class="drawer-head">
    <div><div class="eyebrow">MEMBER ACCOUNT</div><h3 id="drawerName">账号编辑</h3><div class="code" id="drawerSub">选择用户</div></div>
    <button class="btn mini" onclick="closeUserDrawer()">关闭</button>
  </div>
  <div class="drawer-body">
    <div class="drawer-hero"><span class="uav lg" id="drawerAvatar">🦊</span><div><h4 id="drawerHeroName">--</h4><div class="code" id="drawerHeroMeta">--</div></div></div>
    <div class="drawer-stats">
      <div class="drawer-stat"><span>总资产</span><b id="dsEquity">--</b></div>
      <div class="drawer-stat"><span>现金</span><b id="dsCash">--</b></div>
      <div class="drawer-stat"><span>持仓数</span><b id="dsPositions">--</b></div>
    </div>
    <div class="sec-title">账号资料</div>
    <div class="field-row">
      <div class="field"><label for="editUsername">用户名</label><input class="input" id="editUsername" maxlength="32" autocomplete="off"></div>
      <div class="field"><label for="editNickname">昵称</label><input class="input" id="editNickname" maxlength="32" autocomplete="off"></div>
    </div>
    <div class="field-row">
      <div class="field"><label>头像</label><div class="avatar-pick" id="editAvatars">
        <div class="avatar-choice" data-a="a1" onclick="pickEditAvatar('a1',this)">🦊</div><div class="avatar-choice" data-a="a2" onclick="pickEditAvatar('a2',this)">🐼</div>
        <div class="avatar-choice" data-a="a3" onclick="pickEditAvatar('a3',this)">🦅</div><div class="avatar-choice" data-a="a4" onclick="pickEditAvatar('a4',this)">🐺</div>
        <div class="avatar-choice" data-a="a5" onclick="pickEditAvatar('a5',this)">🐯</div><div class="avatar-choice" data-a="a6" onclick="pickEditAvatar('a6',this)">🦁</div>
      </div></div>
      <div class="field"><label for="editRisk">风险风格</label><select class="input" id="editRisk"><option value="aggressive">风险模式</option><option value="balanced">平衡模式</option><option value="conservative">稳重模式</option></select></div>
    </div>
    <div class="hint">修改用户名会强制该用户重新登录；昵称、头像、风险风格即时同步到用户端。</div>
    <div class="edit-actions"><button class="btn primary" id="saveUserBtn" onclick="saveUser()">保存账号资料</button><span class="mono" id="editMsg"></span></div>

    <div class="sec-title">登录与安全</div>
    <div class="field-row">
      <div class="field"><label for="editPassword">新密码</label><input class="input" id="editPassword" type="password" autocomplete="new-password" placeholder="至少 6 位"></div>
      <div class="field" style="display:flex;align-items:flex-end;gap:6px"><button class="btn mini" onclick="genPassword()">生成随机</button><button class="btn mini" id="passToggleBtn" onclick="togglePass(this)">显示</button></div>
    </div>
    <div class="edit-actions"><button class="btn warn" onclick="resetUserPassword()">重置密码</button><span class="hint">重置后立即注销该用户全部会话</span></div>

    <div class="sec-title">账户状态</div>
    <div class="edit-actions"><button class="btn danger" id="statusBtn" onclick="toggleUserStatus()">禁用账号</button><span class="hint" id="statusHint">禁用后该用户无法登录，自动交易会停止。</span></div>

    <div class="sec-title">资产与交易</div>
    <div class="hint" id="drawerLLM">--</div>
    <div class="position-list" id="drawerPositions"><div class="hint">加载持仓…</div></div>
    <div class="trade-list" id="drawerTrades" style="margin-top:8px"><div class="hint">加载最近交易…</div></div>

    <div class="sec-title danger">危险操作</div>
    <div class="danger-zone"><b>重置业务数据</b><p class="hint">清空该用户持仓、交易、账本并恢复初始资金，账号本身保留。操作写入审计日志，不可撤销。</p><button class="btn danger" onclick="resetUserData()">重置业务数据</button></div>
    <div class="danger-zone"><b>注销账号</b><p class="hint">立即停止登录、AI 与自动交易；永久删除账号及全部关联数据（报表、交易记录、持仓、账本、AI 决策、日志、排行榜等），不可恢复。</p><button class="btn danger" onclick="userDeleteOpen(state.editing.id,'soft')">注销账号</button></div>
  </div>
</aside>

<div id="user360Overlay" class="overlay" onclick="v46CloseUser360()"></div>
<aside id="user360Drawer" class="drawer" style="width:min(920px,100vw)" role="dialog" aria-modal="true" aria-hidden="true" aria-labelledby="user360Title">
  <div class="drawer-head">
    <div><div class="eyebrow">MEMBER 360</div><h3 id="user360Title">用户 360</h3><div class="code" id="user360Sub">--</div></div>
    <button class="btn mini" onclick="v46CloseUser360()">关闭</button>
  </div>
  <div class="ov-drawer-body" id="user360Panel"><div class="v46-empty">加载中…</div></div>
</aside>

<div id="userDeleteModal" class="sys-modal" role="dialog" aria-modal="true" aria-labelledby="udTitle">
  <div class="sys-modal-card" style="width:min(620px,100%)">
    <div class="sys-modal-head"><div><h3 id="udTitle">注销会员</h3><div class="hint" id="udSub">--</div></div><button class="btn mini" onclick="userDeleteClose()">关闭</button></div>
    <div class="sys-modal-body">
      <div id="udSummary" class="danger-zone" style="margin-top:0"></div>
      <div class="src-form" style="margin-top:12px">
        <label class="src-wide">输入用户名确认<input class="input" id="udConfirm" autocomplete="off" placeholder="请输入完整用户名"></label>
        <label class="src-wide" id="udPurgeBox" style="display:none">管理员密码<input class="input" id="udPassword" type="password" autocomplete="current-password" placeholder="彻底清除需再次验证管理员密码"></label>
      </div>
      <div class="hint" id="udMsg" style="margin-top:8px"></div>
    </div>
    <div class="sys-modal-foot"><button class="btn" onclick="userDeleteClose()">取消</button><button class="btn danger" id="udSubmit" onclick="userDeleteConfirm()">确认注销</button></div>
  </div>
</div>
<div id="ovUserOverlay" class="overlay" onclick="ovCloseUser()"></div>
<aside id="ovUserDrawer" class="drawer ov-user-drawer" role="dialog" aria-modal="true" aria-hidden="true" aria-labelledby="ovDrawerName">
  <div class="ov-drawer-head">
    <div><div class="eyebrow">USER QUICK 360</div><h3 id="ovDrawerName">用户速览</h3><div class="code" id="ovDrawerSub">--</div></div>
    <button class="btn mini" onclick="ovCloseUser()">关闭</button>
  </div>
  <div class="ov-drawer-body" id="ovUserBody"><div class="v46-empty">选择用户后加载…</div></div>
</aside>

<div id="toast"></div>

<script>
var state={users:[], view:'overview', userPage:1, userPageSize:10, editing:null, detail:null, editAvatar:'a1', scroll:{}, auditPage:1, auditPageSize:50, auditTotal:0, auditActions:[], auditAction:''};
var ovState={range:'7d', metric:'equity', struct:'mode', data:null, users:{q:'', status:'', mode:'', risk:'', page:1, pageSize:10, total:0, items:[]}, drawer:{id:null, loading:false}, autoTimer:null};
(function(){try{var r=new URLSearchParams(location.search).get('range');if(r==='today'||r==='7d'||r==='30d'){ovState.range=r;document.querySelectorAll('#ovRanges .ov-chip').forEach(function(b){b.classList.toggle('on',b.dataset.range===r)})}}catch(e){}})();
var VIEWS=['overview','users','market','eligibility','trading','reports','ai','operations','audit','system'];
var PL_REMOTE_VIEWS={market:1};
var UI_STATE_KEY='agl_admin_ui_v1';
if('scrollRestoration' in history)history.scrollRestoration='manual';
function readUiState(){try{var s=JSON.parse(sessionStorage.getItem(UI_STATE_KEY)||'{}');return s&&typeof s==='object'?s:{}}catch(e){return{}}}
function scrollTop(){return window.pageYOffset||document.documentElement.scrollTop||document.body.scrollTop||0}
var uiSaveTimer=0;
function saveUiState(){try{var s=readUiState();s.view=state.view;s.scroll=state.scroll||{};s.userPage=state.userPage||1;s.userPageSize=state.userPageSize||10;if($('userSearch')){s.userSearch=$('userSearch').value||'';s.userStatus=$('userStatus').value||'all';s.userRisk=$('userRisk').value||'all';s.userMode=$('userMode').value||'all';s.userSort=$('userSort').value||'recent'}s.auditPage=state.auditPage||1;s.auditPageSize=state.auditPageSize||50;if($('auditSearch')){s.auditSearch=$('auditSearch').value||'';s.auditAction=$('auditAction').value||''}sessionStorage.setItem(UI_STATE_KEY,JSON.stringify(s))}catch(e){}}
function saveUiStateSoon(){if(uiSaveTimer)return;uiSaveTimer=setTimeout(function(){uiSaveTimer=0;saveUiState()},120)}
function rememberScroll(){state.scroll[state.view]=scrollTop()}
function applySavedUserPrefs(s){var size=parseInt(s.userPageSize,10);if(size===10||size===20||size===50){state.userPageSize=size;if($('userPageSize'))$('userPageSize').value=String(size)}state.userPage=Math.max(1,parseInt(s.userPage,10)||1);if($('userSearch')){$('userSearch').value=s.userSearch||'';$('userStatus').value=s.userStatus||'all';$('userRisk').value=s.userRisk||'all';$('userMode').value=s.userMode||'all';$('userSort').value=s.userSort||'recent'}}
function restoreScroll(v){var y=Number((state.scroll||{})[v])||0;requestAnimationFrame(function(){requestAnimationFrame(function(){window.scrollTo(0,y)})})}
window.addEventListener('scroll',function(){state.scroll[state.view]=scrollTop();saveUiStateSoon()},{passive:true});
window.addEventListener('pagehide',function(){rememberScroll();saveUiState()});
document.addEventListener('visibilitychange',function(){if(document.visibilityState==='hidden'){rememberScroll();saveUiState()}});
var AVATARS={a1:'🦊',a2:'🐼',a3:'🦅',a4:'🐺',a5:'🐯',a6:'🦁'};
var RISK_LABELS={aggressive:'风险模式',balanced:'平衡模式',conservative:'稳重模式'};
var MODE_LABELS={advise:'AI 建议',auto:'AI 自主'};
var ACTIVITY_LABELS={never:'从未登录',active_7d:'7 日内活跃',active_30d:'30 日内活跃',dormant_30d:'休眠 30 天以上'};
var EQUITY_BAND_LABELS={zero:'零资产',under_10w:'10 万以下','10w_30w':'10–30 万','30w_60w':'30–60 万',over_60w:'60 万以上'};
function avatarEmoji(a){return AVATARS[a]||'👤'}
function riskLabel(v){return RISK_LABELS[v]||v||'--'}
function modeLabel(v){return MODE_LABELS[v]||v||'--'}
function activityLabel(v){return ACTIVITY_LABELS[v]||v||'--'}
function equityBandLabel(v){return EQUITY_BAND_LABELS[v]||v||'--'}
function fmtDay(s){if(!s)return '--';var d=new Date(s);if(isNaN(d.getTime()))return String(s).slice(0,10);return d.toLocaleDateString('zh-CN')}
function fmtTime(s){if(!s)return '从未登录';var d=new Date(s);if(isNaN(d.getTime()))return String(s).replace('T',' ').slice(0,16);return d.toLocaleString('zh-CN',{hour12:false})}
function $(id){return document.getElementById(id)}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function fmt(n,d){if(n===null||n===undefined||isNaN(n))return '--';d=d===undefined?2:d;return Number(n).toLocaleString('zh-CN',{minimumFractionDigits:d,maximumFractionDigits:d})}
function toast(msg,err){var d=document.createElement('div');d.className='toast'+(err?' err':'');d.innerText=msg;$('toast').appendChild(d);setTimeout(function(){d.remove()},3200)}
var admTipActive=null;
function admtipShow(html,x,y){var t=$('admtip');if(!t)return;t.innerHTML=html;t.style.display='block';var w=t.offsetWidth,h=t.offsetHeight,left=x+16,top=y+14;if(left+w>window.innerWidth-12)left=x-w-16;if(top+h>window.innerHeight-12)top=y-h-14;t.style.left=Math.max(8,left)+'px';t.style.top=Math.max(8,top)+'px'}
function admtipHide(){var t=$('admtip');if(t){t.style.display='none';t.innerHTML=''}admTipActive=null}
function admTipFromEvent(e){var n=e.target;return (n&&n.closest)?n.closest('[data-chart-tip]'):null}
document.addEventListener('mouseover',function(e){var el=admTipFromEvent(e);if(!el)return;admTipActive=el;admtipShow(el.getAttribute('data-chart-tip')||'',e.clientX,e.clientY)});
document.addEventListener('mousemove',function(e){if(!admTipActive)return;if(!document.body.contains(admTipActive)){admtipHide();return}admtipShow(admTipActive.getAttribute('data-chart-tip')||'',e.clientX,e.clientY)});
document.addEventListener('mouseout',function(e){var el=admTipFromEvent(e);if(!el)return;if(e.relatedTarget&&el.contains&&el.contains(e.relatedTarget))return;admtipHide()});
async function api(path,opts){opts=opts||{};opts.credentials='same-origin';opts.headers=opts.headers||{};if(opts.body&&typeof opts.body!=='string'){opts.headers['Content-Type']='application/json';opts.body=JSON.stringify(opts.body)}if(opts.background)opts.plIgnore=true;var r=await fetch(path,opts);var txt=await r.text();var data={};try{data=txt?JSON.parse(txt):{}}catch(e){data={raw:txt}}if(r.status===401&&path.indexOf('/api/admin/login')<0){logout(false);throw new Error('登录已过期，请重新登录')}if(!r.ok){var er=new Error(data.error||('HTTP '+r.status));er.code=data.code||'';er.status=r.status;throw er}if(data.error){throw new Error(data.error)}return data}
function setMsg(id,text,err){var el=$(id);if(!el)return;el.innerText=text||'';el.style.color=err?'#ff9ba5':'#72e8c4'}
async function doLogin(){var u=$('loginUser').value.trim(),p=$('loginPass').value,t=($('loginTotp')||{}).value||'';if(!u||!p){setMsg('loginMsg','请输入管理员账号和密码',true);return}var b=$('loginBtn');b.disabled=true;b.innerText='验证中…';try{var body={username:u,password:p};if(t.trim())body.totp=t.trim();var r=await api('/api/admin/login',{method:'POST',body:body});$('loginMsg').innerText='';$('loginPane').classList.add('hidden');$('consolePane').classList.remove('hidden');applyAdminLevel(r.admin_level||'super',r.username||u);await bootConsole()}catch(e){if(e&&e.code==='totp_required'){var w=$('loginTotpWrap');if(w)w.classList.remove('hidden');var ti=$('loginTotp');if(ti)ti.focus();setMsg('loginMsg',e.message,true)}else setMsg('loginMsg',e.message,true)}finally{b.disabled=false;b.innerText='登录管理端'}}
function applyAdminLevel(level,username){window.ADMIN_LEVEL=level||'super';window.ADMIN_USER=username||'';var badge=$('adminLevelBadge');if(badge){var m={super:'超级管理员 super',ops:'运营管理员 ops',viewer:'只读管理员 viewer'};badge.innerText=(m[level]||level)+' · '+(username||'');badge.title='当前管理员权限等级'}var b=$('adminLevelBanner');if(b){if(level==='viewer'){b.className='admin-level-banner warn';b.innerText='当前为只读管理员（viewer）：可以查看全部管理页面与数据，但不能执行任何写操作。'}else if(level==='ops'){b.className='admin-level-banner';b.innerText='当前为运营管理员（ops）：可执行运营与交易治理操作；配置保存/回滚、资金调整、会员删除/重置、管理员分级等仅超级管理员（super）可执行。'}else{b.className='admin-level-banner hidden';b.innerText=''}}try{applyAdminPermissions()}catch(e){}}
var ADMIN_SUPER_ONLY=['v46CashAdjust','v46RollbackConfig','sysConfirmRollback','v46DeleteBackup','v46SetAdminLevel','v46SaveBans','sysAdminLogoutAll','userDeleteOpen','userRestore','saveUser','sysCfgConfirmSave','sysCfgResetDefault','v46ResetOther2FA','v46SaveGovernance'];
var ADMIN_OPS_FNS=['v46UserAction','v46FreezeUser','v46PauseAllAI','v46AdminCancelOrder','v46ForceClose','v46DeleteNote','v46AddNote','ovOpsCircuit','ovOpsFault','v46MakeBackup','v46SyncStock','v46Alert','v46LogResolve','v46PoolAdd','v46PoolDelete','v46SetMode','v46LockUser','v46AddLock','v46RemoveLock','v46SubmitApproval','v46ApproveApproval','v46RejectApproval','v46BulkCancelAll','v46BulkUnfreezeAll','v46BulkResumeAuto','v46BulkForceCloseAll','v46SubmitApproval','v46TwoFADisable'];
function adminOnclickFn(s){var m=String(s||'').trim().match(/^([A-Za-z_$][\w$]*)\s*\(/);if(m)return m[1];if(/^['"]?\/api\//.test(String(s||'').trim()))return 'raw_api';return ''}
function applyAdminPermissions(){var lv=window.ADMIN_LEVEL||'super';if(lv==='super'){document.querySelectorAll('.perm-blocked').forEach(function(el){el.disabled=false;el.classList.remove('perm-blocked');el.removeAttribute('title');el.removeAttribute('data-perm-blocked')});return}document.querySelectorAll('#consolePane [onclick], .console-pane [onclick], [data-perm-scan] [onclick]').forEach(function(el){var fn=adminOnclickFn(el.getAttribute('onclick'));if(!fn)return;var deny=false;if(ADMIN_SUPER_ONLY.indexOf(fn)>=0)deny=true;if(lv==='viewer'&&(fn==='raw_api'||ADMIN_OPS_FNS.indexOf(fn)>=0))deny=true;if(deny){el.disabled=true;el.classList.add('perm-blocked');el.setAttribute('data-perm-blocked','1');el.title=lv==='viewer'?'只读管理员（viewer）无写操作权限':'仅超级管理员（super）可执行此操作';el.style.opacity='0.45';el.style.cursor='not-allowed'}})}
var _permTimer=null;function _scheduleAdminPermissions(){if(_permTimer)return;var lv=window.ADMIN_LEVEL||'super';if(lv==='super')return;_permTimer=setTimeout(function(){_permTimer=null;try{applyAdminPermissions()}catch(e){}},120)}
(function(){try{var obs=new MutationObserver(function(){_scheduleAdminPermissions()});obs.observe(document.body,{childList:true,subtree:true});document.addEventListener('click',function(ev){var t=ev.target&&ev.target.closest?ev.target.closest('[data-perm-blocked="1"]'):null;if(t){ev.preventDefault();ev.stopPropagation()}},true)}catch(e){}})();
function logout(reload){fetch('/api/admin/logout',{method:'POST',credentials:'same-origin'}).catch(function(){});try{sessionStorage.removeItem(UI_STATE_KEY)}catch(e){}$('consolePane').classList.add('hidden');$('loginPane').classList.remove('hidden');if(window.PL)PL.reveal();if(reload!==false){$('loginMsg').innerText='已退出管理端'}}
function v46ResolveRoute(v,t){
 t=t||'';
 if(v==='sources'){if(t==='news'||t==='manage')return ['market','news'];return ['market','quality']}
 if(v==='rankings')return ['operations','review'];
 if(v==='overview'&&t==='alerts')return ['system','alerts'];
 if(v==='overview'&&t==='jobs')return ['operations','jobs'];
 if(v==='overview'&&t==='quality')return ['system','legacy'];
 if(v==='users'&&(t==='legacy'||t==='user360'))return ['users','serverlist'];
 if(v==='users'&&t==='logins')return ['audit','security'];
 if(v==='market'&&t==='sectors')return ['market','cockpit'];
 if(v==='market'&&t==='rules')return ['market','quality'];
 if(v==='trading'&&t==='recon')return ['trading','legacy'];
 if(v==='ai'&&(t==='failure'||t==='runs'||t==='decisions'))return ['ai','legacy'];
 if(v==='audit'&&t==='legacy')return ['audit','auditv2'];
 if(v==='system'&&t==='security')return ['audit','security'];
 if(v==='system'&&t==='versions')return ['system','config'];
 if(v==='system'&&t==='diagnostics')return ['system','legacy'];
 if(v==='operations'&&t==='notify')return ['system','config'];
 if(v==='eligibility')return ['eligibility',t||'policy'];
 if(VIEWS.indexOf(v)<0)return ['overview','legacy'];
 return [v,t];
}
function showView(v,skipRefresh,skipSave){if($('user360Drawer')&&$('user360Drawer').classList.contains('on'))v46CloseUser360();if(v==='sources')v='market';if(v==='rankings')v='operations';if(VIEWS.indexOf(v)<0)v='overview';if(window.PL)PL.begin(!!PL_REMOTE_VIEWS[v]);if(state.view&&state.view!==v&&ovState.drawer.id)ovCloseUser();if(!skipSave&&state.view&&state.view!==v)rememberScroll();var switched=state.view!==v;state.view=v;var activeTab=document.querySelector('#v46tabs-'+v+' .v46-tab.on');var tabUrl=v==='eligibility'?(state.eligTab||'policy'):(activeTab?activeTab.getAttribute('data-tab'):'');v46SetUrl(v,tabUrl);document.querySelectorAll('.nav').forEach(function(n){n.classList.toggle('on',n.dataset.view===v)});document.querySelectorAll('.view').forEach(function(s){s.classList.toggle('on',s.id==='view-'+v)});var map={overview:['运营概览','全局健康、业务转化、用户活跃与重点用户处置入口。'],users:['用户管理','会员筛选、资料维护、资产与交易明细、注销清理与权限处置。'],market:['市场与数据','市场驾驶舱、全市场与股票池、数据质量、行情同步与资讯来源管理。'],eligibility:['交易资格','板块准入策略、用户授予/撤销、有效期与审计流水；未具备资格的标的不会进入行情、AI 与交易入口。'],trading:['交易与资金','成交、历史挂单、资金流水、对账异常与成交链路。'],reports:['报表中心','全站投资报表、单用户投资报表、全用户成交记录与复盘；支持筛选、对比与 CSV 导出。'],ai:['AI 决策','运行状态、决策日志、模型调用轨迹与决策效果。'],operations:['榜单与运维','榜单复核、手动结算、行情同步、任务中心与备份。'],audit:['审计与安全','操作审计、系统日志、登录事件与管理会话安全。'],system:['系统与配置','系统状态、配置中心、版本与诊断、告警处置。']};$('viewTitle').innerText=map[v][0];$('viewDesc').innerText=map[v][1];if(!skipRefresh)refreshCurrent();if(!skipSave){if(switched){var y=Number((state.scroll||{})[v])||0;requestAnimationFrame(function(){window.scrollTo(0,y)})}else{state.scroll[v]=scrollTop()}saveUiState()}if(window.PL)PL.end()}
async function bootConsole(){
  if(window.PL)PL.begin();
  v46SetupTabs();
  document.querySelectorAll('.nav').forEach(function(n){
    if(n.hasAttribute('tabindex'))return;
    n.setAttribute('tabindex','0');n.setAttribute('role','button');
    n.addEventListener('keydown',function(e){if(e.key==='Enter'||e.key===' '){e.preventDefault();n.click();}});
  });
  var saved=readUiState();
  state.scroll=saved.scroll&&typeof saved.scroll==='object'?saved.scroll:{};
  applySavedUserPrefs(saved);
  state.auditPage=Math.max(1,parseInt(saved.auditPage,10)||1);
  var aps=parseInt(saved.auditPageSize,10);
  if(aps===20||aps===50||aps===100){state.auditPageSize=aps;if($('auditPageSize'))$('auditPageSize').value=String(aps)}
  if($('auditSearch')){$('auditSearch').value=saved.auditSearch||''}
  state.auditAction=saved.auditAction||'';
  ovStartAuto();
  var qs=new URLSearchParams(location.search),qv=qs.get('view'),qt=qs.get('tab');
  var savedRoute=v46ResolveRoute(saved.view,'');
  var v=VIEWS.indexOf(qv)>=0?qv:(qv==='sources'||qv==='rankings'?v46ResolveRoute(qv,qt)[0]:(VIEWS.indexOf(savedRoute[0])>=0?savedRoute[0]:'overview'));
  var wantTab='';
  if(VIEWS.indexOf(qv)>=0||qv==='sources'||qv==='rankings'){var route=v46ResolveRoute(qv,qt);v=route[0];wantTab=route[1]||''}
  showView(v,true,true);
  restoreScroll(v);
  if(v==='eligibility'&&(wantTab==='policy'||wantTab==='users'||wantTab==='events'))state.eligTab=wantTab;
  if(wantTab&&v!=='eligibility'){
    var b=v46TabButton(v,wantTab);
    if(b)v46Tab(v,wantTab,b); else refreshCurrent();
  }else{
    refreshCurrent();
  }
  if(window.PL)PL.end();
}
function refreshCurrent(){var v=state.view;if(v==='eligibility'){eligTab(state.eligTab||'policy');return}var btn=v46CurrentTab(v);if(!btn)return;v46Tab(v,btn.getAttribute('data-tab'),btn)}
function ovKpi(label,value,sub,cls){return '<div class="v46-kpi"><span>'+esc(label)+'</span><b class="'+(cls||'')+'">'+esc(value==null?'--':value)+'</b><div class="ov-kpi-sub">'+esc(sub||'--')+'</div></div>'}
function ovCompact(n){n=Number(n)||0;var a=Math.abs(n);if(a>=100000000)return (n/100000000).toFixed(2)+'亿';if(a>=10000)return (n/10000).toFixed(1)+'万';return fmt(n,0)}
function ovDateShort(s){return String(s||'').slice(5,10)}
function ovAvgLabel(v){return v==null||isNaN(Number(v))?'--':fmt(v,1)+'%'}
function ovFreshClass(f){if(!f)return 'ok';if((f.source_failed||0)>0)return 'danger';if((f.source_healthy||0)<(f.source_total||0))return 'warn';return 'ok'}
function ovRows(rows){rows=Array.isArray(rows)?rows:(rows?[rows]:[]);return rows.map(function(r){return {key:r.key==null?(r.mode==null?'--':r.mode):String(r.key),n:Number(r.n)||0}})}
function ovBars(rows,labelFn,empty){var list=ovRows(rows);if(!list.length)return '<div class="v46-empty">'+esc(empty||'暂无数据')+'</div>';var total=list.reduce(function(n,r){return n+r.n},0)||1;return list.map(function(r){var p=Math.max(r.n>0?2:0,Math.round(r.n/total*100));var tip='<b>'+esc(labelFn(r.key))+'</b><br>人数：'+r.n+'<br>占比：'+(r.n/total*100).toFixed(1)+'%';return '<div class="ov-bar-row" data-chart-tip="'+esc(tip)+'"><span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">'+esc(labelFn(r.key))+'</span><div class="track"><div class="fill" style="width:'+p+'%"></div></div><span class="num">'+r.n+'</span></div>'}).join('')}
function ovDonut(rows,labelFn){var list=ovRows(rows);var total=list.reduce(function(n,r){return n+r.n},0);if(!list.length||total<=0)return '<div class="v46-empty">暂无数据</div>';var colors=['#5de0c0','#7aa7ff','#ffbf69','#c39bff','#ff9ba5','#9fb6cd'];var start=0,parts=[],allTip='<b>分布概览</b>';list.forEach(function(r,i){var end=start+(r.n/total)*360;parts.push(colors[i%colors.length]+' '+start.toFixed(2)+'deg '+end.toFixed(2)+'deg');start=end;allTip+='<br>'+esc(labelFn(r.key))+'：'+r.n+'（'+(total>0?(r.n/total*100).toFixed(1):'0')+'%）'});var legend=list.map(function(r,i){var tip='<b>'+esc(labelFn(r.key))+'</b><br>人数：'+r.n+'<br>占比：'+(total>0?(r.n/total*100).toFixed(1):'0')+'%';return '<div class="item" data-chart-tip="'+esc(tip)+'"><span class="sw" style="background:'+colors[i%colors.length]+'"></span><span class="grow">'+esc(labelFn(r.key))+'</span><b>'+r.n+'</b></div>'}).join('');return '<div class="ov-donut-wrap"><div class="ov-donut" style="background:conic-gradient('+parts.join(',')+')" data-chart-tip="'+esc(allTip)+'"><div class="ov-donut-center"><b>'+total+'</b><span>会员</span></div></div><div class="ov-donut-legend">'+legend+'</div></div>'}
function ovChartFormat(v,key){if(key==='equity'||key==='trade_amount')return '¥'+ovCompact(v);if(key==='trades'||key==='decisions'||key==='active'||key==='login_users')return ovCompact(v);return ovCompact(v)}
function ovChartSVG(rows,key,color,chartWidth,label){
  var w=chartWidth||820,h=190,pl=52,pr=14,pt=18,pb=28;
  var list=rows||[],n=list.length;
  if(!n)return '<div class="v46-empty">暂无趋势数据</div>';
  var known=[];
  for(var i=0;i<n;i++){var raw=list[i][key];if(raw===null||raw===undefined||raw===''||isNaN(Number(raw)))continue;known.push({i:i,v:Number(raw)})}
  if(!known.length)return '<div class="v46-empty">暂无趋势数据</div>';
  var vals=known.map(function(x){return x.v});
  var min=Math.min.apply(null,vals),max=Math.max.apply(null,vals);
  if(max===min){max=min+(min===0?1:Math.abs(min)*0.1)}
  var span=max-min||1;
  var x=function(i){return n===1?(pl+(w-pl-pr)/2):pl+(i/(n-1))*(w-pl-pr)};
  var y=function(v){return pt+(1-(v-min)/span)*(h-pt-pb)};
  var pts=known.map(function(p){return x(p.i).toFixed(1)+','+y(p.v).toFixed(1)}).join(' ');
  var area='';
  if(known.length>1){area='<polygon points="'+pts+' '+x(known[known.length-1].i).toFixed(1)+','+(h-pb)+' '+x(known[0].i).toFixed(1)+','+(h-pb)+'" fill="'+color+'" opacity=".09"/>'}
  var grid='';
  for(var g=0;g<=2;g++){var yy=pt+g*(h-pt-pb)/2;grid+='<line x1="'+pl+'" y1="'+yy+'" x2="'+(w-pr)+'" y2="'+yy+'" stroke="#17324a" stroke-width="1"/><text x="4" y="'+(yy+3)+'">'+esc(ovChartFormat(max-(span*g/2),key))+'</text>'}
  var labels='';var ids=[0,Math.floor((n-1)/3),Math.floor((n-1)*2/3),n-1].filter(function(v,i,a){return a.indexOf(v)===i});
  ids.forEach(function(i){labels+='<text x="'+x(i)+'" y="'+(h-8)+'" text-anchor="'+(i===0?'start':(i===n-1?'end':'middle'))+'">'+esc(ovDateShort(list[i].date))+'</text>'});
  var dots='',hits='',slotW=n>1?(w-pl-pr)/(n-1):(w-pl-pr);
  known.forEach(function(p){
    var dt=esc(list[p.i].date),val=esc(ovChartFormat(p.v,key)),tip='<b>'+dt+'</b><br>'+esc(label||key)+'：'+val;
    if(n<=31)dots+='<circle cx="'+x(p.i)+'" cy="'+y(p.v)+'" r="2.4" fill="'+color+'" pointer-events="none"/>';
    var hx=Math.max(pl,Math.min(w-pr-slotW,x(p.i)-slotW/2));
    hits+='<rect class="chart-hit" x="'+hx.toFixed(1)+'" y="'+pt+'" width="'+Math.max(4,slotW).toFixed(1)+'" height="'+(h-pt-pb)+'" data-chart-tip="'+esc(tip)+'"/>';
  });
  return '<svg class="ov-chart" viewBox="0 0 '+w+' '+h+'" preserveAspectRatio="xMidYMid meet" role="img" aria-label="业务趋势图">'+grid+area+(known.length>1?'<polyline points="'+pts+'" fill="none" stroke="'+color+'" stroke-width="2.2" stroke-linejoin="round"/>':'')+dots+labels+hits+'</svg>'
}

function ovSetRange(v){if(v!=='today'&&v!=='7d'&&v!=='30d')return;ovState.range=v;document.querySelectorAll('#ovRanges .ov-chip').forEach(function(b){b.classList.toggle('on',b.dataset.range===v)});try{var u=new URL(location.href);u.searchParams.set('view','overview');u.searchParams.set('range',v);history.replaceState(null,'',u.toString())}catch(e){}loadOverview(false,true)}
function ovSetMetric(v){var m={equity:1,active:1,login:1,trades:1,amount:1,decisions:1};if(!m[v])return;ovState.metric=v;document.querySelectorAll('#ovMetricChips .ov-metric-chip').forEach(function(b){b.classList.toggle('on',b.dataset.metric===v)});ovRenderTrend()}
function ovRenderKpis(d){var k=d.kpis||{};var ex=(d.exceptions||[]).filter(function(x){return x.level!=='ok'});var dc=ex.filter(function(x){return x.level==='danger'}).length;var wc=ex.length-dc;var rate=k.execution_rate==null?'无决策':('执行率 '+ovAvgLabel(k.execution_rate));var fresh=d.freshness||{};var snap=fresh.snapshot_coverage_pct==null?'--':fmt(fresh.snapshot_coverage_pct,0)+'%';var html=ovKpi('会员总数',k.members,'正常 '+k.active_accounts+' · 禁用 '+k.disabled)+ovKpi('今日活跃',k.daily_active,'登录 '+k.login_users_today+' · 区间 '+k.range_active)+ovKpi('总资产','¥'+fmt(k.equity,0),'现金 ¥'+ovCompact(k.cash)+' · 持仓 ¥'+ovCompact(k.positions_value))+ovKpi('今日成交',k.today_trades,'金额 ¥'+ovCompact(k.today_trade_amount))+ovKpi('今日决策',k.today_decisions,rate)+ovKpi('AI 运行',k.auto_running,'暂停 '+k.auto_paused,'ok')+ovKpi('待处理异常',ex.length,'未关闭告警 '+k.open_alerts,ex.length?'warn':'ok')+ovKpi('数据新鲜度',fresh.latest_bar_date||'--','来源 '+fresh.source_healthy+'/'+fresh.source_total+' · 快照 '+snap,ovFreshClass(fresh));var el=$('ovKpis');if(el)el.innerHTML=html;var dot=$('ovStatusDot'),text=$('ovStatusText');var danger=ex.some(function(x){return x.level==='danger'});var warn=ex.some(function(x){return x.level==='warn'});if(dot)dot.className='ov-dot '+(danger?'danger':(warn?'warn':'ok'));if(text)text.innerText=danger?'存在严重异常，需要处理':(warn?('有 '+ex.length+' 项需要关注'):'运行正常');if($('ovAsOf'))$('ovAsOf').innerText='数据截至 '+fmtTime(d.as_of);if($('ovUpdated'))$('ovUpdated').innerText='更新 '+new Date().toLocaleTimeString('zh-CN',{hour12:false});if($('ovExceptionNote'))$('ovExceptionNote').innerText=ex.length?(dc?('严重 '+dc+' · 注意 '+wc):('注意 '+wc)):'暂无异常'}
function ovRenderExceptions(d){var el=$('ovExceptions');if(!el)return;var list=(d.exceptions||[]).filter(function(x){return x.level!=='ok'});list.sort(function(a,b){var rank={danger:2,warn:1};return (rank[b.level]||0)-(rank[a.level]||0)});if(!list.length){el.innerHTML='<div class="v46-empty">暂无异常</div>';return}var tag=function(l){return l==='danger'?'严重':(l==='warn'?'注意':(l==='ok'?'正常':'提示'))};var action=function(t){var m={alerts:'去告警',users:'查看用户',market:'查看市场',trading:'查看交易',ai:'查看 AI',rankings:'查看榜单',audit:'查看审计',sources:'查看来源',system:'查看系统'};return m[t]||'查看'};el.innerHTML='<div class="ov-exception-grid">'+list.map(function(x){var lv=x.level||'info';var full=(x.title||'--')+'：'+(x.detail||'');return '<div class="ov-exception '+esc(lv)+'" title="'+esc(full)+'"><span class="tag">'+tag(lv)+'</span><div class="ov-exception-text"><b>'+esc(x.title||'--')+'</b><span class="detail">'+esc(x.detail||'')+'</span></div>'+(x.target?'<button class="btn mini" onclick="ovGoTarget(\''+esc(x.target)+'\')">'+action(x.target)+'</button>':'')+'</div>'}).join('')+'</div>'}
function ovRenderFreshness(d){var f=d.freshness||{},km=(d.kpis||{}).members||0;var items=[['最新交易日',f.latest_trade_day||'--',''],['最新 K 线',f.latest_bar_date||'--',(f.latest_bar_date&&f.latest_trade_day&&f.latest_bar_date<f.latest_trade_day)?'danger':'ok'],['缺失 K 线',f.missing_bars==null?'--':fmt(f.missing_bars,0),(f.missing_bars||0)>0?'danger':'ok'],['来源健康',f.source_healthy+'/'+f.source_total,(f.source_failed||0)>0?'danger':((f.source_healthy||0)<(f.source_total||0)?'warn':'ok')],['当日快照',(f.snapshot_users_today==null?'--':f.snapshot_users_today)+' / '+km+' · '+fmt(f.snapshot_coverage_pct,0)+'%',(km>0&&(f.snapshot_users_today||0)>=km)?'ok':'warn'],['24h 任务失败',f.job_failed_24h==null?'--':fmt(f.job_failed_24h,0),(f.job_failed_24h||0)>0?'warn':'ok']];if($('ovFreshNote'))$('ovFreshNote').innerText='行情 / 来源 / 快照';if($('ovFreshness'))$('ovFreshness').innerHTML=items.map(function(x){return '<div class="ov-fresh-item"><span>'+esc(x[0])+'</span><b class="'+(x[2]||'')+'">'+esc(x[1])+'</b></div>'}).join('')}
function ovRenderTrend(){var el=$('ovTrend');if(!el||!ovState.data)return;var d=ovState.data;var meta={equity:{key:'equity',label:'总资产',color:'#5de0c0'},active:{key:'daily_active',label:'日活',color:'#7aa7ff'},login:{key:'login_users',label:'登录用户',color:'#8f9cff'},trades:{key:'trades',label:'成交笔数',color:'#ffbf69'},amount:{key:'trade_amount',label:'成交额',color:'#ffd28a'},decisions:{key:'decisions',label:'AI 决策',color:'#c39bff'}};var m=meta[ovState.metric]||meta.equity;var rows=d.trends||[];var lastIdx=-1;for(var i=rows.length-1;i>=0;i--){var raw=rows[i][m.key];if(raw!==null&&raw!==undefined&&raw!==''&&!isNaN(Number(raw))){lastIdx=i;break}}var last=lastIdx>=0?rows[lastIdx][m.key]:null;var latestLabel=lastIdx>=0?(ovChartFormat(last,m.key)+'（'+ovDateShort(rows[lastIdx].date)+'）'):'无快照';var note='近 '+(d.range_days||7)+' 天 · '+m.label+'：'+latestLabel+' · 快照覆盖 '+fmt((d.freshness||{}).snapshot_coverage_pct,0)+'%';if($('ovTrendNote'))$('ovTrendNote').innerText=note;var chartWidth=Math.max(320,Math.round(el.clientWidth||820));el.innerHTML=ovChartSVG(rows,m.key,m.color,chartWidth,m.label)}
var ovResizeTimer=null;
window.addEventListener('resize',function(){if(state.view!=='overview'||!ovState.data)return;clearTimeout(ovResizeTimer);ovResizeTimer=setTimeout(ovRenderTrend,80)});
function ovStructTab(k){var allowed={mode:1,risk:1,equity:1,activity:1};if(!allowed[k])return;ovState.struct=k;document.querySelectorAll('#ovStructTabs .ov-chip').forEach(function(b){b.classList.toggle('on',b.dataset.struct===k)});ovRenderStructPane(ovState.data)}
function ovRenderStructPane(d){var pane=$('ovStructPane');if(!pane||!d)return;var dist=d.distributions||{},s=ovState.struct||'mode',members=Number((d.kpis||{}).members)||0;var labels={mode:'AI 模式',risk:'风险风格',equity:'资产分层',activity:'活跃分层'};if($('ovStructNote'))$('ovStructNote').innerText=(labels[s]||'用户结构')+' · '+members+' 人';if(s==='risk'){pane.innerHTML=ovBars(dist.risk||[],riskLabel,'暂无风险风格分布');return}if(s==='equity'){pane.innerHTML=ovBars(dist.equity_bands||[],equityBandLabel,'暂无资产分层');return}if(s==='activity'){pane.innerHTML=ovBars(dist.activity||[],activityLabel,'暂无活跃分层');return}pane.innerHTML=ovDonut(dist.mode||[],modeLabel)}
function ovRenderUserStructure(d){ovRenderStructPane(d)}
function ovRenderFunnel(d){var el=$('ovFunnel');if(!el)return;var f=d.funnel||{};var decisions=Number(f.decisions)||0,executed=Number(f.executed)||0,trades=Number(f.trades)||0;var max=Math.max(decisions,executed,trades)||1;if(decisions===0&&trades===0){el.innerHTML='<div class="v46-empty">今日暂无 AI 决策或成交</div>';return}var rows=[['决策',decisions],['执行',executed],['成交',trades]];var kpis='<div class="ov-funnel-kpis"><div class="ov-funnel-kpi"><span>执行率</span><b>'+esc(ovAvgLabel(f.execution_rate))+'</b></div><div class="ov-funnel-kpi"><span>成交额</span><b>¥'+esc(ovCompact(f.trade_amount))+'</b></div></div>';el.innerHTML=kpis+rows.map(function(x){var p=Math.max(x[1]>0?2:0,Math.round(x[1]/max*100));var tip=esc('<b>'+x[0]+'</b><br>数量：'+x[1]+'<br>占最大环节：'+p+'%');return '<div class="ov-funnel-row" data-chart-tip="'+tip+'"><span>'+x[0]+'</span><div class="track"><div class="fill" style="width:'+p+'%"></div></div><b>'+x[1]+'</b></div>'}).join('')}
function ovRenderAudit(d){var el=$('ovAudit');if(!el)return;var rows=(d.recent_audit||[]).slice(0,6);if(!rows.length){el.innerHTML='<div class="v46-empty">暂无记录</div>';return}el.innerHTML='<div class="ov-audit-cols">'+rows.map(function(a){var detail=a.detail||'--';return '<div class="ov-mini-item" title="'+esc((a.action||'')+'：'+detail)+'"><span class="ov-audit-time">'+esc(fmtTime(a.created_at))+'</span><b>'+esc(a.action||'--')+'</b><span class="meta">'+esc(a.user||'system')+'</span><span class="ov-audit-detail">'+esc(detail)+'</span></div>'}).join('')+'</div>'}
function ovRenderHeatmap(d){var el=$('ovHeatmap');if(!el)return;var h=d.heatmap||{},cells=h.cells||[],days=h.days||[],hours=h.hours||[],max=Number(h.max)||0;if(!cells.length||Number(h.total||0)<=0){el.innerHTML='<div class="v46-empty">近 30 天暂无活跃事件</div>';return}var head='<div></div>';for(var i=0;i<24;i++)head+='<div class="ov-heat-hour">'+(i%6===0?('0'+i).slice(-2):'')+'</div>';var body=head;days.forEach(function(dn,day){body+='<div class="ov-heat-day">'+esc(dn)+'</div>';for(var hour=0;hour<24;hour++){var c=cells[day*24+hour]||{},n=Number(c.n)||0;var alpha=n>0?(0.14+0.72*(n/max)):0;var title=esc('<b>'+dn+' '+('0'+hour).slice(-2)+':00</b><br>活跃事件：'+n+' 次');body+='<div class="ov-heat-cell" data-chart-tip="'+title+'" style="background:'+(n>0?'rgba(93,224,192,'+alpha.toFixed(2)+')':'#0a1826')+';border-color:'+(n>0?'rgba(93,224,192,'+Math.min(0.9,alpha+0.12).toFixed(2)+')':'#152b3f')+'"></div>'}});el.innerHTML='<div class="ov-heat">'+body+'</div><div class="ov-heat-legend"><span>低</span><span class="sw" style="background:rgba(93,224,192,.18)"></span><span class="sw" style="background:rgba(93,224,192,.45)"></span><span class="sw" style="background:rgba(93,224,192,.82)"></span><span>高</span><span style="margin-left:auto">近 30 天共 '+fmt(h.total,0)+' 次事件</span></div>'}
function ovRenderRankings(d){var el=$('ovRankings');if(!el)return;var r=d.rankings||{},top=r.top_equity||[],bottom=r.bottom_profit||[];var list=function(rows,mode){if(!rows.length)return '<div class="ov-rank-empty">暂无数据</div>';return '<div class="ov-rank-list">'+rows.map(function(x,i){var wp=x.week_profit==null?null:Number(x.week_profit);var val=mode==='profit'?(wp==null?'--':(wp>=0?'+':'')+'¥'+fmt(Math.abs(wp),2)):('¥'+fmt(x.equity,0));var color=mode==='profit'?(wp!=null&&wp<0?'#72e8c4':'#ff9ba5'):'#dcecff';return '<div class="ov-rank-item" onclick="ovOpenUser('+Number(x.id||0)+')"><span class="no">'+(i+1)+'</span><div class="who"><b>'+esc(x.nickname||x.username||('#'+x.id))+'</b><span>@'+esc(x.username||'--')+' · '+(mode==='profit'?'7 日盈亏':'资产')+'</span></div><span class="val" style="color:'+color+'">'+esc(val)+'</span></div>'}).join('')+'</div>'};el.innerHTML='<div class="ov-rank-cols"><div><div class="ov-section-sub">资产 Top 5</div>'+list(top,'equity')+'</div><div><div class="ov-section-sub">7 日盈亏靠后 5</div>'+list(bottom,'profit')+'</div></div>'}
function ovRiskStatusLabel(s){var m={normal:'正常',warn:'回撤预警',stop:'已熔断',heat:'在险超限'};return m[s]||s||'--'}
async function ovRenderRisk(){
 var box=$('ovRisk');if(!box)return;
 try{
  var d=await api('/api/admin/ops/risk');
  var lim=d.limits||{},rows=d.rows||[];
  var ddStop=Number(lim.drawdown_stop_pct||20),ddScale=Number(lim.drawdown_scale_start_pct||0),ddWarnLine=Number(lim.drawdown_warn_pct||0);
  var ddWarn=Number(d.warn_threshold_pct||0)||ddWarnLine||ddScale;
  var chips='<div class="ov-metric-chips" style="margin-bottom:10px">'+
   '<span class="ov-chip">账户 '+fmt(d.accounts,0)+'</span>'+
   '<span class="ov-chip">平均在险 '+fmt(d.avg_heat_r,2)+'R / 上限 '+fmt(lim.max_risk_r,1)+'R</span>'+
   '<span class="ov-chip">最高在险 '+fmt(d.max_heat_r,2)+'R</span>'+
   '<span class="ov-chip">回撤预警 '+fmt(d.warn_users,0)+'</span>'+
   '<span class="ov-chip">熔断 '+fmt(d.stop_users,0)+'</span>'+
   '<span class="ov-chip">风险单位缓存 '+fmt(d.risk_units,0)+'</span></div>';
  var head='<div class="table-wrap"><table><thead><tr><th>用户</th><th>总资产</th><th>在险 R</th><th>回撤</th><th>持仓</th><th>最大行业</th><th>状态</th></tr></thead><tbody>';
  var body=rows.length?rows.map(function(x){
   var hc=Number(x.heat_r)>Number(lim.max_risk_r)?'#ff9ba5':'#e8eef7';
    var dc=Number(x.drawdown_pct)>=ddStop?'#ff9ba5':((ddWarn>0&&Number(x.drawdown_pct)>=ddWarn)?'#ffd28a':'#72e8c4');
   var pill=x.status==='stop'?'danger':(x.status==='warn'||x.status==='heat'?'warn':'ok');
   return '<tr><td><b>'+esc(x.nickname||x.username||'--')+'</b><div class="code">@'+esc(x.username||'')+' · #'+x.user_id+'</div></td>'+
    '<td class="mono">¥'+fmt(x.equity,0)+'</td>'+
    '<td class="mono" style="color:'+hc+'">'+fmt(x.heat_r,2)+'R</td>'+
    '<td class="mono" style="color:'+dc+'">'+fmt(x.drawdown_pct,2)+'%</td>'+
    '<td class="mono">'+(x.positions||0)+'</td>'+
    '<td>'+esc(x.top_sector||'--')+' <span class="hint">'+fmt(Number(x.top_sector_weight||0)*100,1)+'%</span></td>'+
    '<td><span class="src-pill '+pill+'">'+esc(ovRiskStatusLabel(x.status))+'</span></td></tr>';
  }).join(''):'<tr><td colspan="7" class="empty">暂无持仓账户</td></tr>';
  box.innerHTML=chips+head+body+'</tbody></table></div>'+
   '<div class="ov-metric-chips" style="margin-top:10px;align-items:center;gap:8px;flex-wrap:wrap">'+
   '<span class="hint">故障注入</span><input class="input" id="ovFaultRate" type="number" min="0" max="100" value="30" style="width:76px">'+
   '<span class="hint">% · </span><input class="input" id="ovFaultSec" type="number" min="0" max="3600" value="60" style="width:86px"><span class="hint">秒</span>'+
   '<button class="btn mini" onclick="ovOpsFault()">注入</button>'+
   '<span class="hint">人工熔断（全局全停）</span><button class="btn mini" onclick="ovOpsCircuit(\'lock\')">全停锁定 30 分钟</button>'+
   '<button class="btn mini" onclick="ovOpsCircuit(\'unlock\')">解除</button>'+
   '<button class="btn mini" onclick="ovOpsCircuit(\'ack\')">确认回撤</button>'+
   '<span class="hint" id="ovOpsState">--</span></div>';
  api('/api/admin/ops/circuit').then(function(x){ovOpsState(x.state)}).catch(function(){});
  if($('ovRiskNote')){
    var ddText=ddWarnLine>0?('回撤 '+fmt(ddWarnLine,0)+'% 减半 / '+fmt(ddStop,0)+'% 熔断'):(ddScale>0?('回撤 '+fmt(ddScale,0)+'% 起逐步缩量 / '+fmt(ddStop,0)+'% 熔断'):('回撤 '+fmt(ddStop,0)+'% 熔断'));
    $('ovRiskNote').innerText='阈值：'+ddText+' · 单笔风险 '+fmt(lim.risk_per_trade_pct*100,1)+'% · 行业上限 '+fmt(lim.max_sector_weight*100,0)+'%';
  }
 }catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function ovOpsCircuit(action){
 try{
  var body={action:action,minutes:30};
  if(action==='lock'){
   if(!confirm('全局全停将：立即撤销全部未成交买单、暂停全部用户的自动交易，并拦截所有新买单 30 分钟。确认执行？'))return;
   body.soft=false;
  }
  if(action==='unlock'){
   if(!confirm('解除人工熔断前请确认回撤已处理，继续？'))return;
   var p=prompt('解除熔断需要二次确认：请输入当前管理员密码');if(p===null)return;
   body.confirm='解除熔断';body.admin_password=p;
  }
  var d=await api('/api/admin/ops/circuit',{method:'POST',body:body});
  toast(action==='lock'?('已全局全停：撤销买单 '+(d.canceled_buy||0)+' 笔，暂停自动交易 '+(d.paused_ai||0)+' 个'):(action==='unlock'?'已解除熔断':'已记录人工确认'));
  ovOpsState(d.state);
 }catch(e){toast(e.message,true)}
}
async function ovOpsFault(){
 try{
  var rate=parseInt(($('ovFaultRate')||{}).value||'0',10)||0;
  var sec=parseInt(($('ovFaultSec')||{}).value||'0',10)||0;
  var d=await api('/api/admin/ops/fault',{method:'POST',body:{rate:rate,seconds:sec,delay_ms:0}});
  toast(d.active?('已注入 '+d.rate+'% 故障 '+sec+' 秒'):'故障注入已关闭');
  ovOpsState(d.state);
 }catch(e){toast(e.message,true)}
}
function ovOpsState(st){
 var box=$('ovOpsState');if(!box||!st)return;
 var txt=st.locked?('已锁定至 '+String(st.until||'').replace('T',' ').slice(0,16)):'未锁定';
 if(st.ack_count)txt+=' · 人工确认 '+st.ack_count+' 次';
 if(st.fault_until)txt+=' · 故障注入至 '+String(st.fault_until).replace('T',' ').slice(11,16);
 box.innerText=txt;
}
function ovRenderAll(){var d=ovState.data;if(!d)return;ovRenderKpis(d);ovRenderExceptions(d);ovRenderFreshness(d);ovRenderFlow(d);ovRenderTrend();ovRenderUserStructure(d);ovRenderHeatmap(d);ovRenderRankings(d);ovRenderFunnel(d);ovRenderAudit(d);ovRenderRisk()}
function ovFlowMoney(v){var n=Number(v)||0,a=Math.abs(n),s=n>0?'+':(n<0?'-':'');if(a>=1e8)return s+fmt(a/1e8,2)+'亿';if(a>=1e4)return s+fmt(a/1e4,1)+'万';return s+fmt(a,0)}
function ovOpenStock(code){if(!code)return;showView('market');setTimeout(function(){if(typeof v46MarketDetailSelect==='function')v46MarketDetailSelect(code)},80)}
function ovRenderFlow(d){
 var box=$('ovFlow'),rank=$('ovFlowRank'),f=d&&d.market_flow;
 if(!box)return;
 if(!f){
  box.innerHTML='<div class="v46-empty">行情快照未就绪，或当前数据源不提供分档资金流</div>';
  if(rank)rank.innerHTML='<div class="v46-empty">暂无资金榜</div>';
  if($('ovFlowNote'))$('ovFlowNote').innerText='等待行情快照';
  if($('ovFlowRankNote'))$('ovFlowRankNote').innerText='净流入 / 净流出 Top 5';
  return;
 }
 var main=Number(f.main)||0,small=Number(f.small)||0,hasAmt=Number(f.amount)>0;
 var src=mktAdminSource(f.source);
 var isIndex=!!(f.scope&&String(f.scope).indexOf('指数口径')>=0);
 var cover=f.scope?(esc(f.scope)+(src&&src!=='--'?' · '+esc(src):'')):('覆盖 '+fmt(f.coverage,0)+' / '+fmt(f.universe,0)+' 只 · '+esc(src));
 if($('ovFlowNote'))$('ovFlowNote').innerText=cover+' · 更新 '+esc(f.as_of||'--');
 var sum='<div class="ov-flow-sum"><span>主力净'+(main>=0?'流入':'流出')+' <b class="'+mktSdSign(main)+'">'+ovFlowMoney(Math.abs(main))+'</b></span>'+
  '<span>占成交额 <b class="'+mktSdSign(f.main_ratio)+'">'+(hasAmt?mktSdPct(f.main_ratio,2):'--')+'</b></span>'+
  '<span>小单（散户）<b class="'+mktSdSign(small)+'">'+ovFlowMoney(small)+'</b></span>'+
   '<span>'+(isIndex?'沪深成交额':'两市成交额')+' <b class="mkt-flat">'+(hasAmt?mktAdminAmount(f.amount):'--')+'</b></span></div>';
 var rows=[['主力（超大+大）','main'],['超大单','super'],['大单','big'],['中单','mid'],['小单（散户）','small']],max=1;
 rows.forEach(function(r){max=Math.max(max,Math.abs(Number(f[r[1]])||0))});
 var list=rows.map(function(r){
  var v=Number(f[r[1]])||0,rt=Number(f[r[1]+'_ratio'])||0,w=Math.min(50,Math.abs(v)/max*50);
  var bar=v>=0?'<i class="up" style="width:'+w.toFixed(1)+'%"></i>':'<i class="down" style="width:'+w.toFixed(1)+'%"></i>';
  var tip=r[0]+' '+(v>0?'净流入':(v<0?'净流出':'持平'))+' '+ovFlowMoney(v)+(hasAmt?' · 占成交额 '+mktSdPct(rt,2):'');
  return '<div class="ov-flow-item" data-chart-tip="'+esc(tip)+'"><span>'+r[0]+'</span><div class="ov-flow-track"><u></u>'+bar+'</div><b class="'+mktSdSign(v)+'">'+ovFlowMoney(v)+'</b><small class="'+mktSdSign(rt)+'">'+(hasAmt?mktSdPct(rt,2):'--')+'</small></div>';
 }).join('');
 box.innerHTML=sum+'<div class="ov-flow-axis" aria-hidden="true"><span></span><div class="ax"><i>流出</i><u>0</u><i>流入</i></div><span></span><span></span></div><div class="ov-flow-list">'+list+'</div>';
 if(!rank)return;
 var inArr=f.top_in||[],outArr=f.top_out||[];
 if($('ovFlowRankNote'))$('ovFlowRankNote').innerText=isIndex?'指数口径 · 逐票资金流不可用':'净流入 / 净流出 Top 5';
 if(!inArr.length&&!outArr.length){
  rank.innerHTML=isIndex
    ?'<div class="ov-flow-empty"><b>当前为沪深大盘指数口径</b><span>该口径不含逐票资金流，因此没有个股净流入 / 净流出榜单；切换到提供逐票资金流的数据源后会自动显示 Top 5。</span><div class="acts"><button class="btn" onclick="showView(\'sources\')">查看数据来源</button><button class="btn" onclick="loadOverview(true)">重新检测</button></div></div>'
   :'<div class="ov-flow-empty"><b>暂无逐票资金榜单</b><span>本轮快照未返回个股资金流，可稍候自动刷新或手动重新检测。</span><div class="acts"><button class="btn" onclick="loadOverview(true)">重新检测</button></div></div>';
  return;
 }
 var col=function(title,arr,cls,empty){return '<div><h5>'+title+'</h5>'+((arr&&arr.length)?arr.map(function(x){return '<div class="fr" onclick="ovOpenStock(\''+esc(x.code)+'\')"><span class="nm">'+esc(x.name||x.code)+'<i>'+esc(x.code)+'</i></span><b class="'+cls+'">'+ovFlowMoney(x.main)+'</b></div>'}).join(''):'<div class="v46-empty">'+esc(empty)+'</div>')+'</div>'};
 rank.innerHTML='<div class="ov-flow-rank">'+col('净流入 Top 5',inArr,'mkt-up','暂无净流入个股')+col('净流出 Top 5',outArr,'mkt-down','暂无净流出个股')+'</div>';
}
async function loadOverview(force,silent){var btn=$('ovRefreshBtn');if(btn&&!silent){btn.disabled=true;btn.innerText='刷新中…'}try{var d=await api('/api/admin/ops/overview?range='+encodeURIComponent(ovState.range),{background:!!silent});ovState.data=d;ovRenderAll()}catch(e){var dot=$('ovStatusDot'),text=$('ovStatusText');if(dot)dot.className='ov-dot danger';if(text)text.innerText='运营概览加载失败';if($('ovExceptions'))$('ovExceptions').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>';toast(e.message,true)}finally{if(btn&&!silent){btn.disabled=false;btn.innerText='刷新'}}}
function ovAutoRefresh(){if(document.visibilityState!=='visible'||state.view!=='overview')return;var b=v46CurrentTab('overview');if(b&&b.getAttribute('data-tab')!=='legacy')return;loadOverview(true,true)}
function ovStartAuto(){if(ovState.autoTimer)return;ovState.autoTimer=setInterval(ovAutoRefresh,30000)}
function ovExportReport(){if(!ovState.data){toast('运营数据尚未加载',true);return}var d=ovState.data,k=d.kpis||{},f=d.freshness||{},ex=(d.exceptions||[]).filter(function(x){return x.level!=='ok'});var lines=['# AI股灵运营日报','','- 日期：'+d.date,'- 范围：'+ovState.range+'（'+(d.range_days||7)+' 天）','- 数据截至：'+fmtTime(d.as_of),'','## 核心指标','', '| 指标 | 数值 |','| --- | --- |','| 会员 / 正常 / 禁用 | '+k.members+' / '+k.active_accounts+' / '+k.disabled+' |','| 今日活跃 | '+k.daily_active+' |','| 今日登录 | '+k.login_users_today+' |','| 总资产 | ¥'+fmt(k.equity,0)+' |','| 现金 / 持仓 | ¥'+fmt(k.cash,0)+' / ¥'+fmt(k.positions_value,0)+' |','| 今日成交 / 金额 | '+k.today_trades+' / ¥'+fmt(k.today_trade_amount,0)+' |','| 今日决策 / 执行率 | '+k.today_decisions+' / '+ovAvgLabel(k.execution_rate)+' |','| 未关闭告警 | '+k.open_alerts+' |','','## 数据新鲜度','','- 最新交易日：'+(f.latest_trade_day||'--'),'- 最新 K 线：'+(f.latest_bar_date||'--'),'- 来源健康：'+f.source_healthy+'/'+f.source_total,'- 当日快照覆盖率：'+fmt(f.snapshot_coverage_pct,0)+'%','- 缺失 K 线：'+f.missing_bars,'','## 待处理异常',''];if(ex.length)ex.forEach(function(x){lines.push('- ['+String(x.level||'info').toUpperCase()+'] '+x.title+'：'+(x.detail||''))});else lines.push('- 无');lines.push('','## 用户结构','');['mode','risk','activity','equity_bands'].forEach(function(key){var label={mode:'AI 模式',risk:'风险风格',activity:'活跃分层',equity_bands:'资产分层'}[key];var rows=(d.distributions||{})[key]||[];if(!Array.isArray(rows))rows=rows?[rows]:[];lines.push('### '+label);rows.forEach(function(r){var fmtRow={mode:modeLabel,risk:riskLabel,activity:activityLabel,equity_bands:equityBandLabel}[key];lines.push('- '+(fmtRow?fmtRow(r.key):r.key)+'：'+r.n)});lines.push('')});lines.push('## 最近管理动作','');(d.recent_audit||[]).forEach(function(a){lines.push('- '+fmtTime(a.created_at)+' · '+(a.user||'system')+' · '+(a.action||'--')+'：'+(a.detail||''))});var blob=new Blob([lines.join('\n')],{type:'text/markdown;charset=utf-8'});var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download='AI股灵运营日报-'+d.date+'-'+ovState.range+'.md';document.body.appendChild(a);a.click();a.remove();setTimeout(function(){URL.revokeObjectURL(a.href)},1500);toast('运营日报已生成')}
function ovFindUser(id){return (ovState.users.items||[]).filter(function(u){return Number(u.id)===Number(id)})[0]||{id:id,username:'',nickname:'',equity:0,cash:0,positions:0}}
function ovOpenUser(id){var u=ovFindUser(id);ovState.drawer.id=id;if($('ovDrawerName'))$('ovDrawerName').innerText=u.nickname||u.username||('# '+id);if($('ovDrawerSub'))$('ovDrawerSub').innerText='@'+String(u.username||'')+' · #'+id;if($('ovUserBody'))$('ovUserBody').innerHTML='<div class="v46-empty">加载用户摘要…</div>';$('ovUserOverlay').classList.add('on');$('ovUserDrawer').classList.add('on');$('ovUserDrawer').setAttribute('aria-hidden','false');document.body.style.overflow='hidden';api('/api/admin/v46/user360?id='+id+'&compact=1').then(function(d){ovRenderUserDrawer(d)}).catch(function(e){if($('ovUserBody'))$('ovUserBody').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'})}
function ovMiniRows(items,render,empty){if(!items||!items.length)return '<div class="v46-empty">'+esc(empty||'暂无记录')+'</div>';return '<div class="ov-mini-list">'+items.map(render).join('')+'</div>'}
function ovSparkline(rows){var list=rows||[];if(list.length<2)return '<div class="hint">近 7 日账本数据不足，暂无法绘制资产曲线</div>';var w=460,h=70,pl=8,pr=8,pt=8,pb=18;var vals=list.map(function(r){return Number(r.total_assets)||0});var min=Math.min.apply(null,vals),max=Math.max.apply(null,vals);if(max===min){max=min+(min===0?1:Math.abs(min)*0.05)}var span=max-min||1,n=vals.length;var x=function(i){return pl+(n===1?(w-pl-pr)/2:(i/(n-1))*(w-pl-pr))};var y=function(v){return pt+(1-(v-min)/span)*(h-pt-pb)};var pts=vals.map(function(v,i){return x(i).toFixed(1)+','+y(v).toFixed(1)}).join(' ');var dots=vals.map(function(v,i){return '<circle cx="'+x(i)+'" cy="'+y(v)+'" r="2.1" fill="#5de0c0" pointer-events="none"/>'}).join('');var slotW=n>1?(w-pl-pr)/(n-1):(w-pl-pr);var hits=list.map(function(r,i){var v=vals[i],tip='<b>'+esc(r.date)+'</b><br>总资产：¥'+esc(fmt(v,0));var hx=Math.max(pl,Math.min(w-pr-slotW,x(i)-slotW/2));return '<rect class="chart-hit" x="'+hx.toFixed(1)+'" y="'+pt+'" width="'+Math.max(6,slotW).toFixed(1)+'" height="'+(h-pt-pb)+'" data-chart-tip="'+esc(tip)+'"/>'}).join('');var first=list[0].date,last=list[n-1].date;return '<svg class="ov-spark" viewBox="0 0 '+w+' '+h+'" preserveAspectRatio="xMidYMid meet" role="img" aria-label="近 7 日资产曲线"><polyline points="'+pts+'" fill="none" stroke="#5de0c0" stroke-width="2"/>'+dots+hits+'<text x="'+pl+'" y="'+(h-5)+'">'+esc(ovDateShort(first))+'</text><text x="'+(w-pr)+'" y="'+(h-5)+'" text-anchor="end">'+esc(ovDateShort(last))+'</text></svg>'}
function ovRenderUserDrawer(d){var u=d.user||{},a=d.account||{};if($('ovDrawerName'))$('ovDrawerName').innerText=u.nickname||u.username||'--';if($('ovDrawerSub'))$('ovDrawerSub').innerText='@'+String(u.username||'')+' · #'+String(u.id||'')+' · '+(u.status==='active'?'正常':'禁用')+' · '+riskLabel(u.risk_level);var wp=a.week_profit==null?null:Number(a.week_profit);var wpTxt=wp==null?'--':((wp>=0?'+':'')+'¥'+fmt(Math.abs(wp),2));var stats='<div class="ov-drawer-stats"><div class="ov-drawer-stat"><span>总资产</span><b>¥'+fmt(a.total_assets,0)+'</b></div><div class="ov-drawer-stat"><span>现金</span><b>¥'+fmt(a.cash,0)+'</b></div><div class="ov-drawer-stat"><span>7 日盈亏</span><b style="color:'+(wp!=null&&wp<0?'#72e8c4':'#ff9ba5')+'">'+wpTxt+'</b></div><div class="ov-drawer-stat"><span>AI 模式</span><b>'+esc(modeLabel(u.mode))+'</b></div><div class="ov-drawer-stat"><span>AI 运行</span><b>'+esc(autoStatusLabel(u.auto_status))+'</b></div><div class="ov-drawer-stat"><span>持仓数</span><b>'+(a.position_count||0)+'</b></div></div>';var eqSpark=ovSparkline(d.equity_series||[]);var pos=ovMiniRows(d.positions||[],function(p){return '<div class="ov-mini-item"><b>'+esc(p.code)+' '+esc(p.name||'')+'</b><span class="meta">'+fmt(p.shares,0)+' 股 · 成本 '+fmt(p.avg_cost,2)+' · 市值 ¥'+fmt(p.market_value,0)+'</span></div>'},'暂无持仓');var trades=ovMiniRows(d.trades||[],function(t){return '<div class="ov-mini-item"><b>'+esc(sideLabel(t.side))+' '+esc(t.code)+' '+esc(t.name||'')+'</b><span class="meta">'+fmt(t.shares,0)+' 股 @ '+fmt(t.price,2)+' · '+esc(fmtTime(t.time))+'</span></div>'},'暂无成交');var decs=ovMiniRows(d.decisions||[],function(x){return '<div class="ov-mini-item"><b>'+esc(x.action||'--')+' '+esc(x.code)+' '+esc(x.name||'')+'</b><span class="meta">'+esc(modeLabel(x.mode))+' · '+(Number(x.executed)===1?'已执行':'未执行')+' · '+esc(fmtTime(x.created_at))+'</span></div>'},'暂无决策');var logins=ovMiniRows(d.logins||[],function(l){return '<div class="ov-mini-item"><b>'+(l.success?'成功':'失败')+'</b><span class="meta">'+esc(l.ip||'--')+' · '+esc(fmtTime(l.created_at))+'</span></div>'},'暂无登录记录');var notes=ovMiniRows(d.notes||[],function(n){return '<div class="ov-mini-item"><b>'+esc(n.kind||'备注')+'</b><span class="meta">'+esc(n.created_by||'')+' · '+esc(fmtTime(n.created_at))+'</span><div>'+esc(n.content||'')+'</div></div>'},'暂无备注');var body=$('ovUserBody');if(body)body.innerHTML=stats+'<div class="sec-title">7 日资产</div>'+eqSpark+'<div class="sec-title">账户与 AI</div><div class="hint">最近登录 '+esc(fmtTime(u.last_login_at))+' · AI '+(u.llm_enabled?'已启用':'未启用')+'</div><div class="sec-title">持仓</div>'+pos+'<div class="sec-title">最近成交</div>'+trades+'<div class="sec-title">最近决策</div>'+decs+'<div class="sec-title">登录</div>'+logins+'<div class="sec-title">备注</div>'+notes+'<div class="edit-actions"><button class="btn primary" onclick="ovUser360('+Number(u.id||0)+')">打开完整用户 360</button><button class="btn" onclick="showView(\'users\')">用户管理</button></div>'}
function ovCloseUser(){ovState.drawer.id=null;$('ovUserOverlay').classList.remove('on');$('ovUserDrawer').classList.remove('on');$('ovUserDrawer').setAttribute('aria-hidden','true');document.body.style.overflow='';}
document.addEventListener('keydown',function(e){if(e.key==='Escape'&&ovState.drawer.id)ovCloseUser()});
function ovUser360(id){ovCloseUser();showView('users',true,true);v46QuickUser(id)}
function ovGoTarget(t){ovCloseUser();var map={alerts:['system','alerts'],users:['users',null],market:['market',null],trading:['trading',null],ai:['ai',null],rankings:['operations','review'],audit:['audit',null],sources:['market','quality'],operations:['operations',null],system:['system',null]};var m=map[t]||['overview',null];showView(m[0],!!m[1]);if(m[1]){var b=v46TabButton(m[0],m[1]);if(b)v46Tab(m[0],m[1],b)}}

function alertTag(l){return l==='danger'?'严重':(l==='warn'?'注意':(l==='ok'?'正常':'提示'))}
function renderAlerts(id,alerts){var el=$(id);if(!el)return;var list=alerts||[];if(!list.length){el.innerHTML='<div class="empty">暂无告警</div>';return}el.innerHTML=list.map(function(a){var lv=a.level||'info';return '<div class="alert-item '+esc(lv)+'"><span class="tag">'+alertTag(lv)+'</span><div><b>'+esc(a.title||'')+'</b><span class="detail">'+esc(a.detail||'')+'</span></div></div>'}).join('')}
function renderBars(id,rows){var el=$(id);if(!el)return;var list=rows||[],total=list.reduce(function(n,r){return n+(Number(r.n)||0)},0);if(!list.length){el.innerHTML='<div class="empty">暂无数据</div>';return}el.innerHTML=list.map(function(r){var n=Number(r.n)||0,p=total?Math.max(2,Math.round(n/total*100)):0;var tip='<b>'+esc(modeLabel(r.mode))+'</b><br>数量：'+n+'<br>占比：'+(total?(n/total*100).toFixed(1):'0')+'%';return '<div class="bar-row" data-chart-tip="'+esc(tip)+'"><span>'+esc(modeLabel(r.mode))+'</span><div class="bar-track"><div class="bar-fill" style="width:'+p+'%"></div></div><span class="bar-num">'+n+'</span></div>'}).join('')}
function sideLabel(s){return s==='buy'?'买入':(s==='sell'?'卖出':(s||'--'))}
function sidePill(s){return '<span class="pill '+(s==='buy'?'off':'ok')+'">'+sideLabel(s)+'</span>'}
function orderStatus(s){var m={pending:'待成交',trigger_wait:'待触发',new:'待提交',submitted:'已报',partial:'部分成交',filled:'已成交',canceled:'已撤',rejected:'已拒',expired:'已过期'};return m[s]||s||'--'}
function orderTypeLabel(t){var m={market:'市价',limit:'限价',stop:'止损',take_profit:'止盈'};return m[t]||t||'市价'}
function flowTypeLabel(t){var m={deposit:'入金',withdraw:'出金',dividend:'分红',fee:'费用',reset:'重置',transfer:'划转'};return m[t]||t||'--'}
function boardLabel(b){var m={main:'主板',gem:'创业板',star:'科创板',bse:'北交所',etf:'ETF/LOF',cb:'可转债'};return m[b]||b||'--'}
function stockStatusLabel(s){var m={normal:'正常',suspended:'停牌',delisted:'退市'};return m[s]||s||'--'}
function corporateTypeLabel(t){var m={dividend:'现金分红',cash:'现金分红',split:'送转',bonus:'送转'};return m[t]||t||'--'}
function fmtRunTime(s){return s?fmtTime(s):'从未运行'}
function adminActorLabel(a){return ({ai_auto:'AI 自主',ai_advice:'AI 建议',human:'手工',risk_exit:'风控退出'})[a]||a||'--'}
async function loadAdminAttribution(){var rows=$('attrRows');if(!rows)return;try{var d=await api('/api/admin/ops/attribution?days=30');var r=d.report||{},t=r.totals||{},pnl=Number(t.realized_pnl||0);$('attrPnl').innerText=(pnl>=0?'+':'')+'¥'+fmt(pnl,2);$('attrPnl').style.color=pnl>=0?'#ff9ba5':'#72e8c4';$('attrTrades').innerText=t.trades||0;$('attrFees').innerText='¥'+fmt(t.fees||0,2);$('attrWin').innerText=fmt(t.win_rate||0,1)+'%';var list=r.summary||[];rows.innerHTML=list.length?list.map(function(x){var v=Number(x.realized_pnl||0),c=v>=0?'#ff9ba5':'#72e8c4';return '<tr><td>'+esc(adminActorLabel(x.actor))+'<div class="hint">'+esc(x.strategy_id||'-')+'</div></td><td class="mono">'+(x.trades||0)+'</td><td class="mono">¥'+fmt(x.buy_amount||0,0)+'</td><td class="mono">¥'+fmt(x.sell_amount||0,0)+'</td><td class="mono">¥'+fmt(x.fees||0,2)+'</td><td class="mono" style="color:'+c+'">'+fmt(v,2)+'</td><td class="mono">'+fmt(x.win_rate||0,1)+'%</td></tr>'}).join(''):'<tr><td colspan="7" class="empty">暂无归因数据</td></tr>';$('attrMeta').innerText='近 '+(r.days||30)+' 日 · 已实现盈亏';$('attrNote').innerText=r.note||''}catch(e){rows.innerHTML='<tr><td colspan="7" class="empty">归因加载失败：'+esc(e.message)+'</td></tr>'}}
async function loadAdminShadow(){var rows=$('shadowRows');if(!rows)return;try{var d=await api('/api/admin/ops/shadow');var ps=d.portfolios||[];rows.innerHTML=ps.length?ps.map(function(p){var c=Number(p.return_pct)>=0?'#ff9ba5':'#72e8c4';var e=Number(p.excess_return)>=0?'#ff9ba5':'#72e8c4';var dv=Number(p.deviation_pct)>=0?'#ff9ba5':'#72e8c4';return '<tr><td>'+esc(p.username||'--')+'</td><td>'+esc(p.name||'--')+'</td><td class="mono">'+esc(p.strategy_id||'--')+'</td><td class="mono">¥'+fmt(p.total_assets,0)+'</td><td class="mono" style="color:'+c+'">'+(Number(p.return_pct)>=0?'+':'')+fmt(p.return_pct,2)+'%</td><td class="mono" style="color:'+e+'">'+(Number(p.excess_return)>=0?'+':'')+fmt(p.excess_return,2)+'%</td><td class="mono" style="color:'+dv+'">'+(Number(p.deviation_pct)>=0?'+':'')+fmt(p.deviation_pct,2)+'%</td><td class="mono">'+esc(p.benchmark_code||'--')+' '+(Number(p.benchmark_return)>=0?'+':'')+fmt(p.benchmark_return,2)+'%</td><td class="mono">'+((p.positions||[]).length)+'</td><td class="mono">'+esc(fmtTime(p.updated_at))+'</td></tr>'}).join(''):'<tr><td colspan="10" class="empty">暂无影子组合</td></tr>'}catch(e){rows.innerHTML='<tr><td colspan="10" class="empty">影子组合加载失败：'+esc(e.message)+'</td></tr>'}}
async function loadTradeReconExtra(data){
 var box=$('tradeReconBox');if(!box)return;
 try{var d=data||await api('/api/admin/v46/trading');var s=d.summary||{},is=s.issues||{};
  var h='<div class="v46-kpis">'+v46Kpi('今日成交',s.today_trades)+v46Kpi('今日成交额','¥'+fmt(s.today_turnover,0))+v46Kpi('最大单票权重',fmt(s.max_position_weight_pct,1)+'%',Number(s.max_position_weight_pct)>25?'warn':'ok')+v46Kpi('负现金',is.negative_cash,is.negative_cash?'danger':'ok')+v46Kpi('无链路成交',is.unlinked_trades,is.unlinked_trades?'warn':'ok')+v46Kpi('金额不符',is.amount_mismatch,is.amount_mismatch?'danger':'ok')+'</div>';
  h+=v46Section('对账异常',v46Table(['类型','对象','详情'],d.issues||[],function(x){return '<tr><td>'+esc(x.type||'--')+'</td><td>'+esc(x.subject||'--')+'</td><td>'+esc(x.detail||'--')+'</td></tr>'}),'');
  h+=v46Section('持仓集中度（前 30）',v46Table(['用户','代码','名称','市值','权重'],d.concentration||[],function(x){return '<tr><td>'+esc(x.username||'--')+'</td><td class="mono">'+esc(x.code)+'</td><td>'+esc(x.name||'--')+'</td><td class="mono">¥'+fmt(x.market_value,0)+'</td><td class="mono">'+fmt(x.weight_pct,2)+'%</td></tr>'}),'');
  box.innerHTML=h;
 }catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function loadTrading(){loadAdminAttribution();loadAdminShadow();try{var d=await api('/api/admin/v46/trading?page=1&page_size=60');loadTradeReconExtra(d);$('tCash').innerText='¥'+fmt(d.cash,0);$('tPosValue').innerText='¥'+fmt(d.positions_value,0);$('tTodayTrades').innerText=(d.summary&&d.summary.today_trades)||d.today_trades||0;$('tPending').innerText=(d.orders||[]).length;renderAlerts('tradingAlerts',d.alerts);var ts=d.items||[];$('tradeRows').innerHTML=ts.length?ts.map(function(t){return '<tr><td class="mono">'+esc(fmtTime(t.time))+'</td><td>'+esc(t.nickname||t.username||'--')+'</td><td class="mono">'+esc(t.code)+' '+esc(t.name||'')+'</td><td>'+sidePill(t.side)+'</td><td class="mono">'+(t.shares||0)+'</td><td class="mono">'+fmt(t.price,2)+'</td><td class="mono">¥'+fmt(t.amount,0)+'</td><td class="mono">¥'+fmt((Number(t.commission)||0)+(Number(t.stamp_tax)||0),2)+'</td><td>'+esc(t.reason||'--')+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无成交</td></tr>';var os=d.orders||[];$('orderRows').innerHTML=os.length?os.map(function(o){return '<tr><td class="mono">'+esc(fmtTime(o.created_at))+'</td><td>'+esc(o.nickname||o.username||'--')+'</td><td class="mono">'+esc(o.code)+' '+esc(o.name||'')+'</td><td>'+sidePill(o.side)+'</td><td>'+esc(orderTypeLabel(o.order_type))+'</td><td class="mono">'+(o.shares||0)+' / '+(o.filled_shares||0)+'</td><td class="mono">'+(o.order_type==='limit'?fmt(o.limit_price,2):'--')+(o.avg_fill_price?' / '+fmt(o.avg_fill_price,2):'')+'</td><td>'+esc(o.source||'--')+'</td><td>'+esc(orderStatus(o.status))+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无挂单</td></tr>';var fs=d.flows||[];$('flowRows').innerHTML=fs.length?fs.map(function(f){return '<tr><td class="mono">'+esc(fmtTime(f.created_at))+'</td><td>'+esc(f.username||'--')+'</td><td>'+esc(flowTypeLabel(f.type))+'</td><td class="mono" style="color:'+(Number(f.amount)>=0?'#ff9ba5':'#72e8c4')+'">'+fmt(f.amount,2)+'</td><td class="mono">'+fmt(f.balance,2)+'</td><td>'+esc(f.reason||'--')+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无资金流水</td></tr>';var ps=d.positions||[];$('positionRows').innerHTML=ps.length?ps.map(function(p){var c=Number(p.profit)>=0?'#ff9ba5':'#72e8c4';return '<tr><td>'+esc(p.username||'--')+'</td><td class="mono">'+esc(p.code)+'</td><td>'+esc(p.name||'--')+'</td><td class="mono">'+(p.shares||0)+'</td><td class="mono">'+fmt(p.avg_cost,2)+'</td><td class="mono">'+fmt(p.current_price,2)+'</td><td class="mono">¥'+fmt(p.market_value,0)+'</td><td class="mono" style="color:'+c+'">'+fmt(p.profit,2)+'</td><td class="mono" style="color:'+c+'">'+fmt(p.profit_pct,2)+'%</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无持仓</td></tr>'}catch(e){renderAlerts('tradingAlerts',[{level:'danger',title:'交易资金加载失败',detail:e.message}])}}
function autoStatusLabel(s){var m={armed:'已武装',running:'运行中',paused:'已暂停',stopped:'已停止',disarmed:'未启用'};return m[s]||s||'--'}
async function loadAI(){try{var d=await api('/api/admin/v46/ai');$('aEnabled').innerText=d.ai_enabled||0;$('aAuto').innerText=d.auto_running||0;$('aDecisions').innerText=d.today_decisions||0;$('aFallback').innerText=d.today_fallbacks||0;renderAlerts('aiAlerts',d.alerts);renderBars('aiModeBars',d.mode_distribution);var rs=d.runtime||[];$('aiRuntimeRows').innerHTML=rs.length?rs.map(function(r){return '<tr><td>'+esc(r.nickname||r.username||'--')+'</td><td>'+esc(modeLabel(r.mode))+'</td><td>'+(Number(r.has_key)===1?'已配置':'--')+'</td><td>'+esc(autoStatusLabel(r.status))+'</td><td>'+esc(r.paused_reason||'--')+'</td><td class="mono">'+esc(fmtRunTime(r.last_run_at))+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无会员 AI 配置</td></tr>';var runs=d.runs||[];$('aiRunRows').innerHTML=runs.length?runs.map(function(r){return '<tr><td class="mono">'+esc(fmtTime(r.started_at))+'</td><td>'+esc(r.username||'--')+'</td><td>'+esc(r.trigger||'--')+'</td><td>'+esc(autoStatusLabel(r.status))+'</td><td>'+esc((r.summary||'--').slice(0,80))+'</td><td style="color:#ff9ba5">'+esc(r.error||'--')+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无自主运行记录</td></tr>';var ds=d.decisions||[];$('aiDecisionRows').innerHTML=ds.length?ds.map(function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td>'+esc(x.username||'--')+'</td><td class="mono">'+esc(x.code)+' '+esc(x.name||'')+'</td><td>'+esc(x.action||'--')+'</td><td class="mono">'+(x.shares||0)+'</td><td class="mono">'+fmt(x.price,2)+'</td><td>'+esc(modeLabel(x.mode))+'</td><td>'+(Number(x.executed)===1?'已执行':'未执行')+'</td><td>'+esc((x.reason||'--').slice(0,60))+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无决策日志</td></tr>';var ts=d.traces||[];$('aiTraceRows').innerHTML=ts.length?ts.map(function(t){return '<tr><td class="mono">'+esc(fmtTime(t.created_at))+'</td><td>'+esc(t.username||'--')+'</td><td>'+esc(t.model||'--')+'</td><td>'+esc(modeLabel(t.mode))+'</td><td class="mono">'+(t.rounds||0)+'</td><td class="mono">'+(t.out_tokens||0)+'</td><td class="mono">$'+fmt(t.cost_usd,4)+'</td><td class="mono">'+(t.latency_ms||0)+'ms</td><td class="clip" style="color:'+(t.fallback?'#ffd28a':'#72e8c4')+'" title="'+esc(t.fallback||'无')+'">'+esc(v46Clip(t.fallback||'无',60))+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无模型调用记录</td></tr>'}catch(e){renderAlerts('aiAlerts',[{level:'danger',title:'AI 决策加载失败',detail:e.message}])}}
async function loadUsers(){try{var r=await api('/api/admin/v46/users/manage?scope=all');state.users=r.users||[];renderUserSummary();renderUsers();if(state.editing){var cur=state.users.find(function(x){return x.id===state.editing.id});if(!cur){closeUserDrawer()}else{state.editing=cur;fillDrawerHeader(cur)}}}catch(e){$('userRows').innerHTML='<tr><td colspan="8" class="empty">'+esc(e.message)+'</td></tr>'}if(state.view==='users'&&$('v46UserListBox'))v46LoadServerUsers(1);if($('user360Drawer')&&$('user360Drawer').classList.contains('on')&&$('v46UserBox'))v46LoadUser360()}
function renderUserSummary(){var all=(state.users||[]).filter(function(u){return u.status!=='deleted'});var deleted=(state.users||[]).filter(function(u){return u.status==='deleted'}).length;var active=all.filter(function(u){return u.status==='active'}).length;var disabled=all.filter(function(u){return u.status==='disabled'}).length;var equity=all.reduce(function(n,u){return n+(Number(u.equity)||0)},0);$('sumUsers').innerText=all.length;$('sumActive').innerText=active;$('sumDisabled').innerText=disabled;$('sumDeleted').innerText=deleted;$('sumEquity').innerText='¥'+fmt(equity,0)}
function userFilterChanged(){state.userPage=1;renderUsers();saveUiState()}
function userPage(delta){state.userPage=Math.max(1,(state.userPage||1)+delta);renderUsers();saveUiState()}
function filteredUserRows(){var q=($('userSearch').value||'').trim().toLowerCase();var st=$('userStatus').value;var risk=$('userRisk').value;var mode=$('userMode').value;var rows=(state.users||[]).filter(function(u){if(st==='all'){if(u.status==='deleted')return false}else if(u.status!==st){return false}if(risk!=='all'&&u.risk_level!==risk)return false;if(mode!=='all'&&u.mode!==mode)return false;if(!q)return true;return String(u.username||'').toLowerCase().indexOf(q)>=0||String(u.nickname||'').toLowerCase().indexOf(q)>=0||String(u.id)===q});var sort=$('userSort').value;rows.sort(function(a,b){if(sort==='equity')return (Number(b.equity)||0)-(Number(a.equity)||0);if(sort==='created')return b.id-a.id;if(sort==='name')return String(a.username||'').localeCompare(String(b.username||''),'zh-CN');var at=a.last_login_at?Date.parse(a.last_login_at):0;var bt=b.last_login_at?Date.parse(b.last_login_at):0;if(isNaN(at))at=0;if(isNaN(bt))bt=0;return bt-at||b.id-a.id});return rows}
function memberStatusLabel(s){return s==='active'?'正常':(s==='deleted'?'已注销':(s==='disabled'?'禁用':(s==='frozen'?'冻结交易':(s||'--'))))}
function memberStatusClass(s){return s==='active'?'ok':(s==='deleted'?'warn':(s==='frozen'?'warn':'off'))}
function renderUsers(){var rows=filteredUserRows(),total=rows.length,size=state.userPageSize||10,pages=Math.max(1,Math.ceil(total/size));if(state.userPage>pages)state.userPage=pages;var page=state.userPage||1,start=(page-1)*size,slice=rows.slice(start,start+size);$('userCount').innerText=total===(state.users||[]).length?(total+' 个用户'):('筛选 '+total+' / '+(state.users||[]).length+' 人');if(!slice.length){$('userRows').innerHTML='<tr><td colspan="8" class="empty">没有匹配用户</td></tr>'}else{$('userRows').innerHTML=slice.map(function(u){var deleted=u.status==='deleted';var active=u.status==='active';var risk=u.risk_level||'balanced';var riskClass=risk==='conservative'?'risk-low':(risk==='aggressive'?'risk-high':'risk-mid');var mode=deleted?'--':esc(modeLabel(u.mode));var key=u.llm_has_key?'<div class="user-sub">API Key 已配置</div>':'';var actions=deleted?'<button class="btn mini primary" onclick="userRestore('+u.id+')">恢复</button><button class="btn mini danger" onclick="userDeleteOpen('+u.id+',\'purge\')">彻底清除</button>':'<button class="btn mini" onclick="openUser('+u.id+')">编辑</button><button class="btn mini '+(active?'danger':'')+'" onclick="userAction('+u.id+',\''+(active?'disable':'enable')+'\')">'+(active?'禁用':'启用')+'</button><button class="btn mini danger" onclick="userDeleteOpen('+u.id+',\'soft\')">注销</button>';return '<tr><td><div class="user-cell"><span class="uav">'+avatarEmoji(u.avatar)+'</span><div><div class="who">'+esc(u.nickname||u.username)+'</div><div class="code">@'+esc(u.username)+' · #'+u.id+'</div></div></div></td><td><span class="pill '+memberStatusClass(u.status)+'">'+memberStatusLabel(u.status)+'</span></td><td>'+(deleted?'--':'<span class="pill '+riskClass+'">'+esc(riskLabel(risk))+'</span>')+'</td><td>'+mode+key+'</td><td class="mono">¥'+fmt(u.equity,0)+'</td><td><div class="mono">¥'+fmt(u.cash,0)+'</div><div class="user-sub">'+(u.positions||0)+' 个持仓</div></td><td class="mono">'+esc(fmtTime(u.last_login_at))+'</td><td><div class="row-actions">'+actions+'</div></td></tr>'}).join('')}$('userPager').innerHTML='<span>第 '+page+' / '+pages+' 页</span><button class="btn mini" onclick="userPage(-1)" '+(page<=1?'disabled':'')+'>上一页</button><button class="btn mini" onclick="userPage(1)" '+(page>=pages?'disabled':'')+'>下一页</button>'}
async function userAction(id,action){var u=(state.users||[]).find(function(x){return x.id===id});var label=action==='reset'?'重置该用户全部业务数据':(action==='disable'?'禁用该用户':'启用该用户');if(!confirm(label+'？操作立即生效。'))return;try{await api('/api/admin/v46/users/manage',{method:'POST',body:{user_id:id,action:action}});toast('操作完成');await loadUsers()}catch(e){toast(e.message,true)}}
var userDeleteState={id:0,mode:'soft'};
function userDeleteFind(id){return (state.users||[]).find(function(x){return x.id===id})||null}
function userDeleteOpen(id,mode){var u=userDeleteFind(id);if(!u){toast('用户数据未加载，请先刷新用户列表',true);return}if(u.role==='admin'){toast('管理员账号不能在此删除',true);return}mode=mode==='purge'?'purge':'soft';userDeleteState={id:id,mode:mode};var purge=mode==='purge';var deleted=u.status==='deleted';$('udTitle').innerText=purge?'彻底清除会员':'注销会员';$('udSub').innerText='@'+u.username+' · #'+u.id+' · '+memberStatusLabel(u.status);$('udSummary').innerHTML=purge?'<b>彻底清除后不可恢复</b><p class="hint">将永久删除该会员账号及全部关联数据（报表、交易记录、持仓、AI 决策、日志、排行榜等），不再保留账号与墓碑记录；旧的全库备份不会自动清除。仅建议对已注销且确认无需恢复的账号执行。</p>':'<b>账号及全部关联数据将被永久清除</b><p class="hint">立即停止登录、AI 与自动交易；永久删除账号、报表、交易记录、持仓、账本、AI 决策、日志、排行榜等全部关联数据，不可恢复。</p>'+(deleted?'<p class="hint" style="color:#ffd28a">该账号当前已在回收站，可直接彻底清除。</p>':'');$('udConfirm').value='';$('udPassword').value='';$('udPurgeBox').style.display=purge?'':'none';$('udSubmit').innerText=purge?'彻底清除':'确认注销';$('udSubmit').className='btn danger';$('udSubmit').disabled=false;$('udMsg').innerText=purge?'需再次验证管理员密码':'请输入完整用户名确认';$('userDeleteModal').classList.add('on');document.body.style.overflow='hidden';setTimeout(function(){$(purge?'udPassword':'udConfirm').focus()},60)}
function userDeleteClose(){$('userDeleteModal').classList.remove('on');document.body.style.overflow=($('userDrawer')&&$('userDrawer').classList.contains('on'))?'hidden':'';$('udPassword').value='';$('udMsg').innerText=''}
async function userDeleteConfirm(){var s=userDeleteState||{},u=userDeleteFind(s.id);if(!u)return;var confirmName=($('udConfirm').value||'').trim();if(confirmName!==u.username){$('udMsg').innerText='用户名不匹配，请输入：'+u.username;return}if(s.mode==='purge'&&!($('udPassword').value||'').trim()){$('udMsg').innerText='请输入管理员密码';$('udPassword').focus();return}var body={user_id:s.id,action:'delete',mode:s.mode,confirm_username:confirmName};if(s.mode==='purge')body.password=$('udPassword').value.trim();var btn=$('udSubmit');btn.disabled=true;btn.innerText=s.mode==='purge'?'清除中…':'注销中…';try{await api('/api/admin/v46/users/manage',{method:'POST',body:body});toast(s.mode==='purge'?'会员已彻底清除':'会员已注销，账号及全部关联数据已清除');userDeleteClose();closeUserDrawer();await loadUsers();if(state.view==='users'){var tab=document.querySelector('#v46tabs-users .v46-tab.on');var tid=tab?tab.getAttribute('data-tab'):'';if(tid==='serverlist'&&$('v46UserListBox'))v46LoadServerUsers(1);else if(tid==='user360'&&$('v46panel-users'))v46User360Panel($('v46panel-users'))}}catch(e){$('udMsg').innerText=e.message;toast(e.message,true)}finally{btn.disabled=false;btn.innerText=s.mode==='purge'?'彻底清除':'确认注销'}}
async function userRestore(id){var u=userDeleteFind(id);if(!u)return;if(!confirm('恢复 '+u.username+'？恢复后账号回到注销前状态，并需重新登录。'))return;try{await api('/api/admin/v46/users/manage',{method:'POST',body:{user_id:id,action:'restore'}});toast('账号已恢复');await loadUsers();if(state.view==='users'){var tab=document.querySelector('#v46tabs-users .v46-tab.on');var tid=tab?tab.getAttribute('data-tab'):'';if(tid==='serverlist'&&$('v46UserListBox'))v46LoadServerUsers(1)}}catch(e){toast(e.message,true)}}
function fillDrawerHeader(u){if(!u)return;$('drawerName').innerText=u.nickname||u.username;$('drawerSub').innerText='@'+u.username+' · #'+u.id;$('drawerHeroName').innerText=u.nickname||u.username;$('drawerHeroMeta').innerText='@'+u.username+' · 注册 '+fmtDay(u.created_at)+' · '+memberStatusLabel(u.status);$('drawerAvatar').innerText=avatarEmoji(u.avatar);$('dsEquity').innerText='¥'+fmt(u.equity,0);$('dsCash').innerText='¥'+fmt(u.cash,0);$('dsPositions').innerText=(u.positions||0);var active=u.status==='active';var deleted=u.status==='deleted';$('statusBtn').innerText=deleted?'已注销':(active?'禁用账号':'启用账号');$('statusBtn').className='btn '+(active?'danger':'primary');$('statusBtn').disabled=deleted;$('statusHint').innerText=deleted?'该账号已注销，可在用户列表“已注销”中恢复。':(active?'禁用后该用户无法登录，自动交易会停止。':'启用后该用户可恢复登录，自动交易需用户重新开启。')}
function fillDrawerForm(u){if(!u)return;$('editUsername').value=u.username||'';$('editNickname').value=u.nickname||'';$('editRisk').value=u.risk_level||'balanced';pickEditAvatarRaw(u.avatar||'a1');$('editMsg').innerText='';$('editPassword').value='';$('editPassword').type='password';$('passToggleBtn').innerText='显示'}
function pickEditAvatarRaw(a){state.editAvatar=a;document.querySelectorAll('#editAvatars .avatar-choice').forEach(function(el){el.classList.toggle('on',el.dataset.a===a)})}
function pickEditAvatar(a,el){pickEditAvatarRaw(a)}
function openUser(id){if($('user360Drawer')&&$('user360Drawer').classList.contains('on'))v46CloseUser360();var u=(state.users||[]).find(function(x){return x.id===id});if(!u)return;if(u.status==='deleted'){userDeleteOpen(id,'purge');return}state.editing=u;state.detail=null;fillDrawerHeader(u);fillDrawerForm(u);$('dsEquity').innerText='¥'+fmt(u.equity,0);$('drawerPositions').innerHTML='<div class="hint">加载持仓…</div>';$('drawerTrades').innerHTML='<div class="hint">加载最近交易…</div>';$('drawerLLM').innerText='加载 AI 配置…';$('userOverlay').classList.add('on');$('userDrawer').classList.add('on');$('userDrawer').setAttribute('aria-hidden','false');document.body.style.overflow='hidden';api('/api/admin/v46/users/manage?id='+id).then(function(d){if(!state.editing||state.editing.id!==id)return;state.detail=d;renderDrawerDetail(d)}).catch(function(e){$('drawerPositions').innerHTML='<div class="hint">'+esc(e.message)+'</div>'})}
function closeUserDrawer(){state.editing=null;state.detail=null;$('userOverlay').classList.remove('on');$('userDrawer').classList.remove('on');$('userDrawer').setAttribute('aria-hidden','true');document.body.style.overflow=''}
function renderDrawerDetail(d){if(!d)return;if(d.account){$('dsEquity').innerText='¥'+fmt(d.account.total_assets,0);$('dsCash').innerText='¥'+fmt(d.account.cash,0);$('dsPositions').innerText=(d.account.positions||0)}if(d.llm){$('drawerLLM').innerText='AI 模式：'+modeLabel(d.llm.mode)+' · '+(d.llm.enabled?'已启用':'未启用')+' · '+(d.llm.has_key?'Key 已配置':'未配置 Key')+' · 日预算 $'+fmt(d.llm.daily_budget,2)}var ps=d.positions||[];$('drawerPositions').innerHTML=ps.length?ps.map(function(p){var color=Number(p.profit)>=0?'#ff9ba5':'#72e8c4';return '<div class="position-row"><div><b>'+esc(p.code)+' '+esc(p.name)+'</b><div class="user-sub">'+(p.shares||0)+' 股 · 成本 '+fmt(p.avg_cost,2)+'</div></div><div style="text-align:right"><div class="mono">¥'+fmt(p.market_value,2)+'</div><div class="user-sub" style="color:'+color+'">'+fmt(p.profit_pct,2)+'%</div></div></div>'}).join(''):'<div class="hint">暂无持仓</div>';var ts=d.recent_trades||[];$('drawerTrades').innerHTML=ts.length?ts.map(function(t){var buy=t.side==='buy';var side=buy?'买入':'卖出';return '<div class="trade-row"><div><span class="trade-side '+(buy?'buy':'sell')+'">'+side+'</span><b>'+esc(t.code)+' '+esc(t.name)+'</b><div class="user-sub">'+(t.shares||0)+' 股 @ '+fmt(t.price,2)+' · '+esc(fmtTime(t.time))+'</div></div><div class="mono">¥'+fmt(t.amount,0)+'</div></div>'}).join(''):'<div class="hint">暂无交易记录</div>'}
async function saveUser(){var u=state.editing;if(!u)return;var username=$('editUsername').value.trim(),nickname=$('editNickname').value.trim();if(!username){setMsg('editMsg','请输入用户名',true);return}var b=$('saveUserBtn');b.disabled=true;b.innerText='保存中…';try{var changed=username.toLowerCase()!==String(u.username||'').toLowerCase();await api('/api/admin/v46/users/manage',{method:'POST',body:{action:'update',user_id:u.id,username:username,nickname:nickname,avatar:state.editAvatar,risk_level:$('editRisk').value}});setMsg('editMsg','账号资料已保存',false);toast(changed?'资料已保存，用户名变更后该用户需重新登录':'账号资料已保存');await loadUsers();var fresh=state.users.find(function(x){return x.id===u.id});if(fresh){state.editing=fresh;fillDrawerHeader(fresh);fillDrawerForm(fresh);setMsg('editMsg','账号资料已保存',false)}}catch(e){setMsg('editMsg',e.message,true);toast(e.message,true)}finally{b.disabled=false;b.innerText='保存账号资料'}}
function genPassword(){var chars='ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789',a=new Uint32Array(12),s='';if(window.crypto&&window.crypto.getRandomValues){crypto.getRandomValues(a)}else{for(var i=0;i<a.length;i++)a[i]=Math.floor(Math.random()*4294967295)}for(var j=0;j<a.length;j++)s+=chars[a[j]%chars.length];$('editPassword').value=s;$('editPassword').type='text';$('passToggleBtn').innerText='隐藏';toast('已生成随机密码，确认后重置')}
function togglePass(btn){var el=$('editPassword');var show=el.type==='password';el.type=show?'text':'password';if(btn)btn.innerText=show?'隐藏':'显示'}
async function resetUserPassword(){var u=state.editing;if(!u)return;var pass=$('editPassword').value.trim();if(pass.length<6){toast('密码至少 6 位',true);return}if(!confirm('重置 '+u.username+' 的密码？该用户所有会话将立即失效。'))return;try{await api('/api/admin/v46/users/manage',{method:'POST',body:{user_id:u.id,action:'password',password:pass}});$('editPassword').value='';$('editPassword').type='password';toast('密码已重置，用户会话已注销');await loadUsers()}catch(e){toast(e.message,true)}}
function toggleUserStatus(){if(state.editing)userAction(state.editing.id,state.editing.status==='active'?'disable':'enable')}
async function resetUserData(){var u=state.editing;if(!u)return;if(!confirm('确认重置 '+u.username+' 的全部业务数据？持仓、交易和账本将被清空，账号保留。'))return;try{await api('/api/admin/v46/users/manage',{method:'POST',body:{user_id:u.id,action:'reset'}});toast('业务数据已重置');closeUserDrawer();await loadUsers()}catch(e){toast(e.message,true)}}
document.addEventListener('keydown',function(e){if(e.key==='Escape'){if($('userDeleteModal')&&$('userDeleteModal').classList.contains('on'))userDeleteClose();else closeUserDrawer()}});
function stepNumber(id,delta){var el=$(id);if(!el)return;var step=parseFloat(el.step)||1,txt=String(step),dec=txt.indexOf('.')>=0?txt.split('.')[1].length:0,v=parseFloat(el.value);if(isNaN(v))v=parseFloat(el.min)||0;var min=parseFloat(el.min),max=parseFloat(el.max);v=v+delta*step;v=Math.round(v*Math.pow(10,dec))/Math.pow(10,dec);if(!isNaN(min))v=Math.max(min,v);if(!isNaN(max))v=Math.min(max,v);el.value=v;el.dispatchEvent(new Event('input',{bubbles:true}))}
async function runSettle(){if(!confirm('确认结算今日榜单？'))return;var b=$('settleBtn');b.disabled=true;b.innerText='结算中…';setMsg('settleMsg','正在结算…',false);try{var r=await api('/api/admin/settle',{method:'POST'});setMsg('settleMsg','结算完成：'+(r.settled==null?'--':r.settled)+' 人',false);toast('结算完成');await loadOverview()}catch(e){setMsg('settleMsg',e.message,true)}finally{b.disabled=false;b.innerText='立即结算今日榜单'}}
async function runSync(){if(!confirm('确认同步行情、交易日历与公司行为？'))return;var b=$('syncBtn');b.disabled=true;b.innerText='同步中…';setMsg('syncMsg','同步进行中，可能需要较长时间…',false);try{var r=await api('/api/admin/sync',{method:'POST'});setMsg('syncMsg',r.pending?'同步仍在后台进行':('完成：'+r.codes+' 支 / '+r.bars+' 根 / 公司行为 '+r.actions),false);toast('同步完成')}catch(e){setMsg('syncMsg',e.message,true)}finally{b.disabled=false;b.innerText='开始同步'}}
async function makeBackup(){var b=$('backupBtn');b.disabled=true;b.innerText='生成中…';setMsg('backupMsg','正在打包…',false);try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败 HTTP '+resp.status);var blob=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.file;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000);setMsg('backupMsg','已生成：'+r.file,false);toast('备份已下载')}catch(e){setMsg('backupMsg',e.message,true);toast(e.message,true)}finally{b.disabled=false;b.innerText='生成并下载备份'}}
/* ===== v4.6 管理端二级工作台 ===== */
var V46_TABS={
 overview:[{id:'legacy',label:'运营总览'}],
 users:[{id:'serverlist',label:'用户列表'}],
 market:[{id:'cockpit',label:'市场驾驶舱'},{id:'all',label:'全市场浏览'},{id:'stocks',label:'股票池治理'},{id:'quality',label:'数据质量与来源'},{id:'news',label:'资讯来源'}],
 trading:[{id:'legacy',label:'资金与对账'},{id:'link',label:'成交链路'}],
 reports:[{id:'overview',label:'全站汇总'},{id:'user',label:'用户报表'},{id:'trades',label:'全部成交'},{id:'daily',label:'复盘'}],
 ai:[{id:'legacy',label:'运行总览'},{id:'effect',label:'决策与效果'}],
 operations:[{id:'legacy',label:'结算与同步'},{id:'review',label:'榜单与复核'},{id:'jobs',label:'任务中心'},{id:'backups',label:'备份管理'}],
 audit:[{id:'auditv2',label:'操作审计'},{id:'logs',label:'系统日志'},{id:'security',label:'登录与会话'}],
 system:[{id:'legacy',label:'系统状态'},{id:'config',label:'配置中心'},{id:'alerts',label:'告警中心'}]
};
var v46State={user:null,auditPage:1,logsPage:1,rankDate:'',auditRows:[],marketToken:0,marketRows:[],marketSelected:'',marketDetailToken:0,poolLoadToken:0,poolCandToken:0,poolItems:[],poolData:null,poolCandidate:null,loadSeq:{}};
function v46SetupTabs(){
 VIEWS.forEach(function(v){
  var view=$('view-'+v);if(!view||view.getAttribute('data-v46'))return;
  var legacy=document.createElement('div');legacy.className='v46-legacy';
  while(view.firstChild)legacy.appendChild(view.firstChild);
  var tabs=document.createElement('div');tabs.className='v46-tabs';tabs.id='v46tabs-'+v;
  var panel=document.createElement('div');panel.className='v46-panel';panel.id='v46panel-'+v;
  var defs=V46_TABS[v]||[];
  tabs.innerHTML=defs.map(function(d,i){return '<button class="v46-tab'+(i===0?' on':'')+'" data-tab="'+d.id+'" onclick="v46Tab(\''+v+'\',\''+d.id+'\',this)">'+esc(d.label)+'</button>'}).join('');
  view.appendChild(tabs);view.appendChild(legacy);view.appendChild(panel);view.setAttribute('data-v46','1');
 });
}
function v46View(){return state.view||'overview'}
function v46SetUrl(v,id){try{var u=new URL(location.href);if(v)u.searchParams.set('view',v);else u.searchParams.delete('view');if(id)u.searchParams.set('tab',id);else u.searchParams.delete('tab');history.replaceState(null,'',u.toString())}catch(e){}}
function v46TabButton(v,id){
 var view=$('view-'+v);if(!view||!id)return null;
 var list=view.querySelectorAll('.v46-tab');
 for(var i=0;i<list.length;i++){if(list[i].getAttribute('data-tab')===id)return list[i]}
 return null;
}
function v46CurrentTab(v){
 var view=$('view-'+v);if(!view)return null;
 var btn=view.querySelector('.v46-tab.on');
 if(btn)return btn;
 var defs=V46_TABS[v]||[];
 return defs.length?v46TabButton(v,defs[0].id):null;
}
function loadLegacyView(v){
 if(v==='overview')loadOverview();
 else if(v==='trading')loadTrading();
 else if(v==='ai')loadAI();
 else if(v==='system')sysLoadOverview();
}
function v46Tab(v,id,btn){
 if($('user360Drawer')&&$('user360Drawer').classList.contains('on'))v46CloseUser360();
 if(window.PL)PL.begin(!!PL_REMOTE_VIEWS[v]);
 try{
 var view=$('view-'+v);if(!view)return;
 if(!btn)btn=v46TabButton(v,id);
 view.querySelectorAll('.v46-tab').forEach(function(b){b.classList.toggle('on',b===btn)});
 v46SetUrl(v,id);
 var legacy=view.querySelector('.v46-legacy'),panel=$('v46panel-'+v);
 if(!legacy||!panel)return;
 var seq=(v46State.loadSeq[v]||0)+1;v46State.loadSeq[v]=seq;
 if(id==='legacy'){legacy.style.display='block';panel.classList.remove('on');panel.innerHTML='';loadLegacyView(v);return}
 legacy.style.display='none';panel.classList.add('on');panel.innerHTML='<div class="v46-empty">加载中…</div>';
 var fn={users:{serverlist:v46UserListPanel},market:{cockpit:v46MarketCockpit,all:v46MarketAll,stocks:v46MarketStocks,quality:v46DataQualityPanel,news:srcManagePanel},trading:{link:v46LinkPanel},reports:{overview:v46RepOverview,user:v46RepUser,trades:v46RepTrades,daily:v46DailyReviewPanel},ai:{effect:v46AIEffect},operations:{review:v46RankReview,jobs:v46JobsPanel,backups:v46Backups},audit:{auditv2:v46AuditPanel,logs:v46LogsPanel,security:v46SystemSecurity},system:{config:v46SystemConfig,alerts:v46AlertsPanel}}[v]||{};
 var guarded={get innerHTML(){return panel.innerHTML},set innerHTML(val){if((v46State.loadSeq[v]||0)===seq)panel.innerHTML=val}};
 if(fn[id])fn[id](guarded);else guarded.innerHTML='<div class="v46-empty">该模块暂无数据</div>';
 }finally{if(window.PL)PL.end()}
}
function v46Kpi(k,v,cls){return '<div class="v46-kpi"><span>'+esc(k)+'</span><b class="'+(cls||'')+'">'+esc(v==null?'--':v)+'</b></div>'}
function v46Section(title,body,extra){return '<div class="v46-section"><h3><span>'+esc(title)+'</span><span class="hint">'+(extra||'')+'</span></h3>'+body+'</div>'}
function v46Clip(s,n){s=String(s==null?'':s);if(!n||n<8)n=60;var units=0,out='';for(var i=0;i<s.length;i++){var w=s.charCodeAt(i)>255?2:1;if(units+w>n)return out+'...';out+=s[i];units+=w}return s}
function v46Table(headers,rows,rowFn,opts){
 opts=opts||{};
 var col=opts.cols?'<colgroup>'+opts.cols.map(function(w){return '<col style="width:'+w+'">'}).join('')+'</colgroup>':'';
 var h='<div class="table-wrap'+(opts.wrapClass?' '+opts.wrapClass:'')+'"><table class="v46table'+(opts.cls?' '+opts.cls:'')+'">'+col+'<thead><tr>'+headers.map(function(x){return '<th>'+esc(x)+'</th>'}).join('')+'</tr></thead><tbody>';
 if(!rows||!rows.length)h+='<tr><td colspan="'+headers.length+'" class="v46-empty">暂无数据</td></tr>';
 else h+=rows.map(rowFn).join('');
 return h+'</tbody></table></div>';
}
function v46Badge(text,cls){return '<span class="v46-badge '+(cls||'')+'">'+esc(text||'--')+'</span>'}
function v46StatusBadge(s){var m={success:'ok',complete:'ok',running:'warn',queued:'',pending:'',trigger_wait:'warn',submitted:'warn',partial:'warn',filled:'ok',canceled:'',expired:'',failed:'danger',open:'danger',resolved:'ok',reviewed:'ok',approved:'ok',rejected:'danger'};return v46Badge(s,m[s]||'')}
function v46Error(panel,e){panel.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message||e)+'</div>'}
async function v46AlertsPanel(panel){
 try{var d=await api('/api/admin/v46/alerts?all=1');var rows=d.items||[];var open=rows.filter(function(x){return x.status==='open'}).length;
  var body='<div class="v46-toolbar"><span class="hint">未关闭 '+open+' 条 / 全部 '+rows.length+' 条</span><button class="btn mini" onclick="v46CreateAlert()">手工登记告警</button></div>';
  body+=rows.length?rows.map(function(x){var lv=x.level||'info';var detail=(x.detail||'--')+(x.status==='open'?'':' · 处置：'+(x.resolve_note||'--')+' · '+(x.resolved_by||''));var st=x.status==='open'?'未关闭':'已关闭';var acts=x.status==='open'?'<button class="btn mini" onclick="v46ResolveAlert('+x.id+')">关闭告警</button><button class="btn mini" onclick="v46NotifyAlert('+x.id+')">重发通知</button>':'';return '<div class="v46-note v46-alert-row" title="'+esc((x.title||'')+'：'+detail)+'"><span class="v46-badge '+(x.level==='danger'?'danger':(x.level==='warn'?'warn':'ok'))+'">'+esc(lv)+'</span><b class="ov-alert-title">'+esc(x.title||'--')+'</b><span class="ov-alert-meta">'+esc((x.category||'')+' · '+fmtTime(x.created_at))+'</span><span class="v46-badge '+(x.status==='open'?'danger':'ok')+'">'+esc(st)+'</span><span class="ov-alert-detail">'+esc(detail)+'</span>'+acts+'</div>'}).join(''):'<div class="v46-empty">暂无告警</div>';
  panel.innerHTML=body;
 }catch(e){v46Error(panel,e)}
}
async function v46ResolveAlert(id){var note=prompt('关闭原因（可留空）','已处理');if(note===null)return;try{await api('/api/admin/v46/alert',{method:'POST',body:{action:'resolve',id:id,note:note}});toast('告警已关闭');v46Tab(v46View(),'alerts',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46NotifyAlert(id){if(!confirm('按当前通知配置重发这条告警？'))return;try{var r=await api('/api/admin/v46/alert',{method:'POST',body:{action:'notify',id:id}});var ok=r.delivered||0;toast('已重发，成功通道 '+ok);v46Tab(v46View(),'alerts',document.querySelector('#v46tabs-'+v46View()+' .v46-tab[data-tab=alerts]'))}catch(e){toast(e.message,true)}}
async function v46CreateAlert(){var title=prompt('告警标题');if(!title)return;var detail=prompt('告警详情','')||'';try{await api('/api/admin/v46/alert',{method:'POST',body:{action:'create',level:'warn',category:'manual',title:title,detail:detail}});toast('已登记');v46Tab(v46View(),'alerts',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46JobsPanel(panel){
 try{var d=await api('/api/admin/v46/jobs');var rows=d.items||[];
  panel.innerHTML=v46Table(['ID','类型','状态','进度','消息','创建人','开始','结束'],rows,function(x){return '<tr><td class="mono">#'+x.id+'</td><td>'+esc(x.type)+'</td><td>'+v46StatusBadge(x.status)+'</td><td class="mono">'+(x.progress||0)+'/'+(x.total||0)+'</td><td>'+esc(x.message||'--')+'</td><td>'+esc(x.created_by||'--')+'</td><td class="mono">'+esc(fmtTime(x.started_at))+'</td><td class="mono">'+esc(fmtTime(x.finished_at))+'</td></tr>'});
 }catch(e){v46Error(panel,e)}
}
async function v46UserListPanel(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input search" id="v46UserQ" placeholder="用户名 / 昵称 / ID"><select class="input" id="v46UserStatus"><option value="">全部状态</option><option value="active">正常</option><option value="frozen">冻结交易</option><option value="disabled">禁用</option><option value="deleted">已注销</option></select><select class="input" id="v46UserMode"><option value="">全部模式</option><option value="advise">AI 建议</option><option value="auto">自主</option></select><select class="input" id="v46UserSort"><option value="id">ID</option><option value="equity">资产</option><option value="last_login_at">最近登录</option><option value="created_at">注册时间</option></select><button class="btn primary" onclick="v46LoadServerUsers(1)">查询</button><button class="btn" onclick="v46Export(\'users\')">导出 CSV</button><button class="btn warn" onclick="v46PauseAllAI()">一键暂停全部自动交易</button><button class="btn" onclick="v46BulkCancelAll()">全部撤单</button><button class="btn warn" onclick="v46BulkUnfreezeAll()">批量解冻</button><button class="btn" onclick="v46BulkResumeAuto()">恢复全部自动交易</button><button class="btn danger" onclick="v46BulkForceCloseAll()">批量强平</button></div><div id="v46UserListBox"><div class="v46-empty">加载中…</div></div>';
 v46LoadServerUsers(1);
}
async function v46LoadServerUsers(page){
 var q=($('v46UserQ')||{}).value||'',st=($('v46UserStatus')||{}).value||'',mode=($('v46UserMode')||{}).value||'',sort=($('v46UserSort')||{}).value||'id';
 try{var d=await api('/api/admin/v46/users?page='+page+'&page_size=20&q='+encodeURIComponent(q)+'&status='+encodeURIComponent(st)+'&mode='+encodeURIComponent(mode)+'&sort='+encodeURIComponent(sort));state.users=d.items||[];var pages=Math.max(1,Math.ceil((d.total||0)/20));var s=d.summary||{};
  $('v46UserListBox').innerHTML='<div class="v46-kpis">'+v46Kpi('会员',s.members)+v46Kpi('正常',s.active,'ok')+v46Kpi('冻结交易',s.frozen||0,(s.frozen?'warn':'ok'))+v46Kpi('禁用',s.disabled,s.disabled?'warn':'ok')+v46Kpi('已注销',s.deleted,s.deleted?'warn':'ok')+v46Kpi('总资产','¥'+fmt(s.equity,0))+'</div>'+v46Table(['ID','用户','状态','模式','资产','现金','持仓','今日决策','今日成交','最近登录','操作'],d.items||[],function(u){var deleted=u.status==='deleted';var actions='<button class="btn mini" onclick="v46QuickUser('+u.id+')">360</button>';if(deleted){actions+='<button class="btn mini primary" onclick="userRestore('+u.id+')">恢复</button><button class="btn mini danger" onclick="userDeleteOpen('+u.id+',\'purge\')">彻底清除</button>'}else{actions+='<button class="btn mini" onclick="openUser('+u.id+')">编辑</button><button class="btn mini '+(u.status==='active'?'danger':'')+'" onclick="userAction('+u.id+',\''+(u.status==='active'?'disable':'enable')+'\')">'+(u.status==='active'?'禁用':'启用')+'</button><button class="btn mini danger" onclick="userDeleteOpen('+u.id+',\'soft\')">注销</button>'}return '<tr><td class="mono">#'+u.id+'</td><td>'+esc(u.nickname||u.username)+'<div class="code">@'+esc(u.username)+'</div></td><td>'+v46Badge(memberStatusLabel(u.status),memberStatusClass(u.status))+'</td><td>'+(deleted?'--':esc(modeLabel(u.mode)))+'</td><td class="mono">¥'+fmt(u.equity,0)+'</td><td class="mono">¥'+fmt(u.cash,0)+'</td><td class="mono">'+(u.positions||0)+'</td><td class="mono">'+(u.today_decisions||0)+'</td><td class="mono">'+(u.today_trades||0)+'</td><td class="mono">'+esc(fmtTime(u.last_login_at))+'</td><td><div class="row-actions">'+actions+'</div></td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+(d.total||0)+' 人 · 第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadServerUsers('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadServerUsers('+(page+1)+')">下一页</button></div>';
 }catch(e){$('v46UserListBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function v46QuickUser(id){v46State.pendingUser=id;if($('user360Overlay'))$('user360Overlay').classList.add('on');if($('user360Drawer')){$('user360Drawer').classList.add('on');$('user360Drawer').setAttribute('aria-hidden','false')}if($('user360Sub'))$('user360Sub').innerText='#'+id;document.body.style.overflow='hidden';v46User360Panel($('user360Panel'))}
function v46CloseUser360(){if($('user360Overlay'))$('user360Overlay').classList.remove('on');if($('user360Drawer')){$('user360Drawer').classList.remove('on');$('user360Drawer').setAttribute('aria-hidden','true')}if(!$('userDrawer')||!$('userDrawer').classList.contains('on'))document.body.style.overflow='';if($('user360Panel'))$('user360Panel').innerHTML='<div class="v46-empty">加载中…</div>'}
async function v46User360Panel(panel){
 var users=(state.users||[]).filter(function(u){return u&&u.id&&u.status!=='deleted'});
 if(!users.length){try{var d=await api('/api/admin/v46/users?page=1&page_size=1000');users=(d.items||[]).filter(function(u){return u&&u.id&&u.status!=='deleted'});state.users=users}catch(e){}}
 var pending=v46State.pendingUser||'';var opts=users.map(function(u){return '<option value="'+u.id+'">#'+u.id+' '+esc(u.nickname||u.username)+'</option>'}).join('');
 panel.innerHTML='<div class="v46-toolbar"><select class="input" id="v46UserSelect">'+opts+'</select><button class="btn primary" onclick="v46LoadUser360()">加载 360 视图</button><button class="btn" onclick="v46Export(\'users\')">导出用户 CSV</button></div><div id="v46UserBox"><div class="v46-empty">选择用户后加载</div></div>';
 var sel=$('v46UserSelect');if(pending&&sel){if(!Array.prototype.some.call(sel.options,function(o){return o.value===String(pending)})){var o=document.createElement('option');o.value=String(pending);o.text='#'+pending;sel.appendChild(o)}sel.value=String(pending);v46State.pendingUser=''}
 if(sel&&sel.value)v46LoadUser360();
}
async function v46LoadUser360(){
 var sel=$('v46UserSelect');if(!sel)return;var id=sel.value;
 try{var d=await api('/api/admin/v46/user360?id='+encodeURIComponent(id));v46State.user=d;renderUser360(d)}catch(e){$('v46UserBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function renderUser360(d){
 var u=d.user||{},a=d.account||{},del=d.deletion||{};if($('user360Sub'))$('user360Sub').innerText='@'+String(u.username||'')+' · #'+String(u.id||'');var box=$('v46UserBox');if(!box)return;
 var h='<div class="v46-kpis">'+v46Kpi('现金','¥'+fmt(a.cash,0))+v46Kpi('总资产','¥'+fmt(a.total_assets,0))+v46Kpi('持仓',a.position_count||0)+v46Kpi('累计投入','¥'+fmt(a.invested_capital,0))+v46Kpi('AI 模式',modeLabel(u.mode))+'</div>';
 if(u.status==='deleted')h+=v46Section('注销信息','<div class="v46-note"><div style="flex:1"><b>已注销</b> · '+esc(fmtTime(del.deleted_at||'--'))+' · '+esc(del.mode==='purge'?'已彻底清除':'软删除，30 天内可恢复')+'<div class="meta">操作人：'+esc(del.deleted_by_name||del.deleted_by||'admin')+' · 原因：'+esc(del.reason||'--')+'</div></div></div>');
 var ops=u.status==='deleted'
  ?'<button class="btn mini primary" onclick="userRestore('+u.id+')">恢复账号</button><button class="btn mini danger" onclick="userDeleteOpen('+u.id+',\'purge\')">彻底清除</button>'
  :(u.status==='frozen'
   ?'<button class="btn mini primary" onclick="v46FreezeUser('+u.id+',\'unfreeze\')">解冻交易</button><button class="btn mini" onclick="v46UserAction('+u.id+',\'force_logout\')">强制下线</button><button class="btn mini" onclick="v46Export(\'trades\')">导出成交</button>'
   :'<button class="btn mini" onclick="v46UserAction('+u.id+',\'force_logout\')">强制下线</button><button class="btn mini warn" onclick="v46UserAction('+u.id+',\'pause_ai\')">暂停自动交易</button><button class="btn mini" onclick="v46UserAction('+u.id+',\'resume_ai\')">恢复自动交易</button><button class="btn mini warn" onclick="v46FreezeUser('+u.id+',\'freeze\')">冻结交易</button><button class="btn mini" onclick="v46CashAdjust('+u.id+')">调整现金</button><button class="btn mini" onclick="v46Export(\'trades\')">导出成交</button><button class="btn mini danger" onclick="userDeleteOpen('+u.id+',\'soft\')">注销账号</button>');
 h+='<div class="v46-toolbar">'+ops+(u.status!=='deleted'?'<button class="btn mini" onclick="v46SetMode('+u.id+',\''+(u.mode||'advise')+'\')">切换 AI 模式</button><button class="btn mini warn" onclick="v46LockUser('+u.id+')">临时锁定交易</button>':'')+(u.status==='frozen'?'<span class="v46-badge warn">交易已冻结 · 仅可查看</span>':'')+'</div>';
 h+=v46Section('账户与持仓',v46Table(['代码','名称','股数','成本','现价','市值','盈亏','盈亏%','止损','操作'],d.positions||[],function(p){return '<tr><td class="mono">'+esc(p.code)+'</td><td>'+esc(p.name)+'</td><td class="mono">'+(p.shares||0)+'</td><td class="mono">'+fmt(p.avg_cost,2)+'</td><td class="mono">'+fmt(p.current_price,2)+'</td><td class="mono">¥'+fmt(p.market_value,0)+'</td><td class="mono">'+fmt(p.profit,2)+'</td><td class="mono">'+fmt(p.profit_pct,2)+'%</td><td>'+esc(p.stop_loss_triggered?'是':'否')+'</td><td>'+(p.shares>0?'<button class="btn mini danger" onclick="v46ForceClose('+u.id+',\''+esc(p.code)+'\','+(p.shares||0)+')">强制平仓</button>':'--')+'</td></tr>'}));
 h+='<div class="v46-split">'+v46Section('历史挂单（支持管理端撤单）',v46Table(['ID','代码','方向','类型','股数','成交','限价/触发','冻结现金','冻结股份','来源','状态','操作'],d.orders||[],function(o){var pend=(o.status==='submitted'||o.status==='partial'||o.status==='trigger_wait');return '<tr><td class="mono">#'+o.id+'</td><td class="mono">'+esc(o.code)+'</td><td>'+esc(sideLabel(o.side))+'</td><td>'+esc(orderTypeLabel(o.order_type))+'</td><td class="mono">'+(o.shares||0)+'</td><td class="mono">'+(o.filled_shares||0)+(o.avg_fill_price?' @ '+fmt(o.avg_fill_price,2):'')+'</td><td class="mono">'+fmt(o.trigger_price||o.limit_price,2)+'</td><td class="mono">'+fmt(o.frozen_cash,2)+'</td><td class="mono">'+(o.frozen_shares||0)+'</td><td>'+v46Badge(o.source||'--')+'</td><td>'+v46StatusBadge(o.status)+'</td><td>'+(pend?'<button class="btn mini danger" onclick="v46AdminCancelOrder('+u.id+','+o.id+')">撤单</button>':'--')+'</td></tr>'}))+v46Section('资金流水',v46Table(['时间','类型','金额','余额','原因'],d.flows||[],function(f){return '<tr><td class="mono">'+esc(fmtTime(f.created_at))+'</td><td>'+esc(flowTypeLabel(f.type))+'</td><td class="mono">'+fmt(f.amount,2)+'</td><td class="mono">'+fmt(f.balance,2)+'</td><td>'+esc(f.reason||'--')+'</td></tr>'}))+'</div>';
 h+=v46Section('成交链路',v46Table(['时间','代码','方向','股数','价格','金额','来源','订单','决策','原因'],d.trades||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.time))+'</td><td class="mono">'+esc(t.code)+'</td><td>'+esc(sideLabel(t.side))+'</td><td class="mono">'+(t.shares||0)+'</td><td class="mono">'+fmt(t.price,2)+'</td><td class="mono">¥'+fmt(t.amount,0)+'</td><td>'+v46Badge(t.source||'--')+'</td><td class="mono">'+(t.order_id||0)+'</td><td class="mono">'+(t.decision_id||0)+'</td><td>'+esc(t.reason||'--')+'</td></tr>'}));
 h+=v46Section('AI 决策',v46Table(['时间','代码','动作','股数','价格','模式','状态','执行','原因'],d.decisions||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td class="mono">'+esc(x.code)+'</td><td>'+esc(x.action)+'</td><td class="mono">'+(x.shares||0)+'</td><td class="mono">'+fmt(x.price,2)+'</td><td>'+esc(modeLabel(x.mode))+'</td><td>'+v46StatusBadge(x.status)+'</td><td>'+esc(x.executed?'是':'否')+'</td><td>'+esc((x.reason||'--').slice(0,80))+'</td></tr>'}));
 h+='<div class="v46-split">'+v46Section('AI 轨迹',v46Table(['时间','模型','模式','轮次','回退','摘要'],d.traces||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.created_at))+'</td><td>'+esc(t.model||'--')+'</td><td>'+esc(modeLabel(t.mode))+'</td><td class="mono">'+(t.rounds||0)+'</td><td class="mono clip" title="'+esc(t.fallback||'--')+'">'+esc(v46Clip(t.fallback||'--',60))+'</td><td title="'+esc(t.summary||'--')+'">'+esc(v46Clip(t.summary||'--',60))+'</td></tr>'}))+v46Section('登录记录',v46Table(['时间','结果','IP','原因'],d.logins||[],function(l){return '<tr><td class="mono">'+esc(fmtTime(l.created_at))+'</td><td>'+v46Badge(l.success?'成功':'失败',l.success?'ok':'danger')+'</td><td class="mono">'+esc(l.ip||'--')+'</td><td>'+esc(l.reason||'--')+'</td></tr>'}))+'</div>';
 h+=v46Section('管理备注与审计',(d.notes||[]).map(function(n){return '<div class="v46-note"><div style="flex:1"><b>'+esc(n.kind)+'</b> '+esc(n.content)+'<div class="meta">'+esc(n.created_by||'')+' · '+esc(fmtTime(n.created_at))+'</div></div><button class="btn mini danger" onclick="v46DeleteNote('+n.id+','+u.id+')">删除</button></div>'}).join('')+'<div class="v46-form"><div class="field grow"><label>新增备注</label><textarea class="input" id="v46NoteText" placeholder="记录风险、沟通、处置依据"></textarea></div><button class="btn primary" onclick="v46AddNote('+u.id+')">保存备注</button></div>'+v46Table(['时间','动作','等级','结果','详情'],d.audit||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td>'+esc(x.action||'--')+'</td><td>'+esc(x.severity||'--')+'</td><td>'+esc(x.result||'--')+'</td><td>'+esc((x.detail||'--').slice(0,100))+'</td></tr>'}));
 box.innerHTML=h;
}
async function v46AddNote(id){var t=$('v46NoteText');if(!t||!t.value.trim())return toast('备注不能为空',true);try{await api('/api/admin/v46/note',{method:'POST',body:{action:'add',user_id:id,kind:'note',content:t.value.trim()}});toast('备注已保存');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46DeleteNote(noteId,uid){if(!confirm('删除该备注？'))return;try{await api('/api/admin/v46/note',{method:'POST',body:{action:'delete',note_id:noteId,user_id:uid}});toast('已删除');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46UserAction(id,action){if(!confirm('确认执行该操作？'))return;try{await api('/api/admin/v46/user-action',{method:'POST',body:{action:action,user_id:id}});toast('操作完成');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46PauseAllAI(){if(!confirm('确认一键暂停全部用户的自动交易（止血）？'))return;try{var d=await api('/api/admin/v46/user-action',{method:'POST',body:{action:'pause_all_ai',user_id:0}});toast('已暂停 '+(d.paused||0)+' 个自动交易用户')}catch(e){toast(e.message,true)}}
async function v46FreezeUser(id,action){var msg=action==='freeze'?'冻结交易后：该会员仍可登录查看，但禁止下单与自动交易，并立即停止自动交易、撤销全部未成交订单。确认冻结？':'确认解冻该会员的交易权限？';if(!confirm(msg))return;try{var d=await api('/api/admin/v46/users/manage',{method:'POST',body:{action:action,user_id:id}});toast(action==='freeze'?('已冻结交易，撤销未成交订单 '+(d.canceled_orders||0)+' 笔'):'已解冻交易');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46AdminCancelOrder(uid,oid){var p=prompt('撤单需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/order-cancel',{method:'POST',body:{user_id:uid,order_id:oid,reason:'管理员人工撤单',admin_password:p}});toast('订单已撤销');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46ForceClose(uid,code,shares){if(!confirm('确认对 '+code+' 按市价强制平仓（最多 '+shares+' 股）？'))return;var p=prompt('强制平仓需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/force-close',{method:'POST',body:{user_id:uid,code:code,reason:'管理员强制平仓',admin_password:p}});toast('强制平仓已提交：订单#'+(d.order_id||0)+' 状态 '+(d.status||'--'));v46LoadUser360()}catch(e){toast(e.message,true)}}
function v46CashAdjust(id){var v=prompt('调整金额（正数入金 / 负数出金，单位元）','0');if(v===null)return;var amt=parseFloat(v);if(!amt)return toast('金额不能为 0',true);var reason=prompt('调整原因（必填，写入资金流水与审计）','手工对账');if(!reason||!reason.trim())return toast('必须填写原因',true);var p=prompt('资金调整需要二次确认：请输入当前管理员密码');if(p===null)return;api('/api/admin/v46/cash-adjust',{method:'POST',body:{user_id:id,amount:amt,reason:reason.trim(),admin_password:p}}).then(function(){toast('资金已调整');v46LoadUser360()}).catch(function(e){toast(e.message,true)})}
function mktAdminPct(v){if(v==null||isNaN(v))return '--';var n=Number(v);return '<span class="'+(n>0?'mkt-up':(n<0?'mkt-down':'mkt-flat'))+'">'+(n>0?'+':'')+fmt(n,2)+'%</span>'}
function mktAdminAmount(v){if(v==null||isNaN(v))return '--';return fmt(Number(v)/1e8,1)+' 亿'}
function mktAdminSource(s){var m={'eastmoney-market':'东方财富','eastmoney-fflow':'东方财富指数','sina-market':'新浪备用','sina-flow':'新浪逐票'};return m[s]||(s||'--')}
function mktAdminHealth(s){var m={ok:'正常',degraded:'降级',stale:'陈旧',error:'失败'};return m[s]||(s||'--')}
function mktAdminHealthCls(s){return s==='degraded'?'warn':(s==='stale'?'danger':'')}
function mktAdminSession(s){var m={preopen:'盘前',call_auction:'集合竞价',morning:'上午盘',lunch:'午休',afternoon:'下午盘',closed:'已收盘',non_trading_day:'非交易日'};return m[s]||(s||'--')}
function mktAdminFresh(sec){var n=Number(sec);if(!isFinite(n)||n<0)return '--';if(n<60)return n+' 秒';if(n<3600)return Math.floor(n/60)+' 分 '+(n%60)+' 秒';return Math.floor(n/3600)+' 时 '+Math.floor((n%3600)/60)+' 分'}
function mktAdminFreshCls(sec,stale){var n=Number(sec);if(stale||n>600)return 'danger';if(n>180)return 'warn';return 'ok'}
function mktAdminStatusCards(m){m=m||{};return '<div class="mkt-admin-status">'+
 '<div><span>数据源</span><b class="'+mktAdminHealthCls(m.source_health)+'" title="'+esc(m.source||'')+'">'+esc(mktAdminSource(m.source))+(m.source_health&&m.source_health!=='ok'?' · '+esc(mktAdminHealth(m.source_health)):'')+'</b></div>'+
 '<div><span>数据时间</span><b>'+esc(m.as_of||'--')+'</b></div>'+
 '<div><span>新鲜度</span><b class="'+mktAdminFreshCls(m.freshness_sec,m.stale)+'">'+esc(mktAdminFresh(m.freshness_sec))+'</b></div>'+
 '<div><span>完整率</span><b class="'+(Number(m.completeness)<98?'danger':'ok')+'">'+esc(fmt(m.completeness,1)+'%')+'</b></div>'+
 '<div><span>交易状态</span><b>'+esc(mktAdminSession(m.session))+'</b></div>'+
 '<div><span>规则版本</span><b title="'+esc(m.rules_version||'')+'">'+esc(m.rules_version||'--')+'</b></div></div>'}
async function v46MarketCockpit(panel){
 var token=++v46State.marketToken;
 panel.innerHTML='<div class="v46-empty">正在加载全市场快照…</div>';
 try{var d=await api('/api/admin/v46/market/cockpit');var o=d.overview||{},m=d.meta||d.status||{},b=o.breadth||{},l=o.liquidity||{},t=o.temperature||{},p=d.pool||{};
  var h='<div class="mkt-cockpit"><div class="v46-toolbar"><button class="btn mini" onclick="v46MarketCockpit($(\'v46panel-market\'))">刷新驾驶舱</button><button class="btn mini" onclick="v46Tab(\'market\',\'all\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=all]\'))">全市场浏览</button><button class="btn mini" onclick="v46Tab(\'market\',\'stocks\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=stocks]\'))">股票池治理</button><button class="btn mini" onclick="v46Tab(\'market\',\'quality\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=quality]\'))">数据质量</button><span class="hint">同屏指标来自同一快照 · 源延迟 '+esc(m.latency_ms==null?'--':m.latency_ms+'ms')+'</span></div>';
  h+=mktAdminStatusCards(m);
  h+=v46Section('宽基指数',(o.indexes||[]).length?'<div class="mkt-admin-index-grid">'+(o.indexes||[]).map(function(q){return '<div class="mkt-admin-index"><div class="nm"><span>'+esc(q.name)+'</span>'+mktAdminPct(q.pct)+'</div><div class="px">'+esc(fmt(q.price,2))+'</div><div class="sub"><span>涨跌 '+esc((q.change>0?'+':'')+fmt(q.change,2))+'</span><span>额 '+esc(mktAdminAmount(q.amount))+'</span></div></div>'}).join('')+'</div>':'<div class="v46-empty">指数暂不可用</div>');
  h+='<div class="v46-kpis mkt-admin-kpis mkt-admin-breadth">'+v46Kpi('上涨家数',fmt(b.up,0),'up')+v46Kpi('下跌家数',fmt(b.down,0),'down')+v46Kpi('涨停',fmt(b.limit_up,0),'danger')+v46Kpi('跌停',fmt(b.limit_down,0),'ok')+v46Kpi('炸板',fmt(b.broken,0),b.broken?'warn':'ok')+v46Kpi('封板率',fmt(b.seal_rate,1)+'%','ok')+v46Kpi('两市成交额',mktAdminAmount(l.amount))+v46Kpi('市场温度',fmt(t.score,0),Number(t.score)>=60?'danger':(Number(t.score)<=40?'warn':'ok'))+'</div>';
  var ind=(d.sectors&&d.sectors.industry)||[],con=(d.sectors&&d.sectors.concept)||[];
  h+=v46Section('行业热力（前 8）',ind.length?v46Table(['板块','涨跌幅','成交额','涨/跌','领涨'],ind,function(x){return '<tr><td>'+esc(x.name)+'</td><td>'+mktAdminPct(x.pct)+'</td><td class="mono">'+esc(mktAdminAmount(x.amount))+'</td><td class="mono">'+esc((x.up||x.down)?(String(x.up||0)+' / '+String(x.down||0)):'--')+'</td><td>'+esc(x.leader||'--')+' '+((Number(x.leader_pct)>0&&Number(x.leader_pct)>=Number(x.pct))?mktAdminPct(x.leader_pct):'<span class="muted">--</span>')+'</td></tr>'}):'<div class="v46-empty">板块数据暂不可用</div>','概念前 6：'+(con||[]).slice(0,6).map(function(x){return esc(x.name)+' '+(x.pct>0?'+':'')+fmt(x.pct,2)+'%'}).join(' · '));
  var ld=d.leaders||{};
  var leaderTable=function(rows){return v46Table(['代码','名称','现价','涨跌幅','成交额'],rows||[],function(s){return '<tr><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td class="mono">'+esc(fmt(s.price,2))+'</td><td>'+mktAdminPct(s.pct)+'</td><td class="mono">'+esc(mktAdminAmount(s.amount))+'</td></tr>'})};
  h+=v46Section('领涨 / 领跌 / 成交额','<div class="mkt-admin-split"><div>'+leaderTable(ld.gainers)+'</div><div>'+leaderTable(ld.losers)+'</div></div>'+v46Table(['代码','名称','现价','涨跌幅','成交额'],ld.amount||[],function(s){return '<tr><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td class="mono">'+esc(fmt(s.price,2))+'</td><td>'+mktAdminPct(s.pct)+'</td><td class="mono">'+esc(mktAdminAmount(s.amount))+'</td></tr>'}));
  h+=v46Section('核心股票池健康','<div class="v46-kpis">'+v46Kpi('池内标的',p.total)+v46Kpi('日线覆盖',fmt(p.coverage_pct,1)+'%',Number(p.coverage_pct)>=100?'ok':'warn')+v46Kpi('缺失',p.missing,p.missing?'danger':'ok')+v46Kpi('陈旧',p.stale,p.stale?'warn':'ok')+v46Kpi('最新交易日',p.latest_trade_day||'--')+'</div><div class="hint">核心池按交易日判定日线时效；全市场快照只用于展示与研究，不参与 AI 下单。</div>');
  h+='</div>';
  if(token!==v46State.marketToken)return;
  panel.innerHTML=h;
 }catch(e){v46Error(panel,e)}
}
async function v46MarketAll(panel){
 panel.innerHTML='<div class="v46-toolbar mkt-admin-toolbar"><input class="input search" id="v46MktQ" placeholder="代码 / 名称 / 行业 / 概念" data-stock-suggest="filter" data-stock-submit="v46MarketAllLoad" onkeydown="if(event.key===\'Enter\')v46MarketAllLoad(1)"><select class="input" id="v46MktTab"><option value="all">全市场成交额</option><option value="gainers">涨幅榜</option><option value="losers">跌幅榜</option><option value="amount">成交额榜</option><option value="turnover">换手率榜</option><option value="volratio">量比榜</option><option value="hot">热度榜</option></select><select class="input" id="v46MktBoard"><option value="">全部市场</option><option value="sh">沪市</option><option value="sz">深市</option><option value="main">主板</option><option value="gem">创业板</option><option value="star">科创板</option><option value="bse">北交所</option><option value="etf">ETF/LOF</option><option value="cb">可转债</option></select><label class="mkt-admin-check"><input class="ui-check" type="checkbox" id="v46MktExST" checked>排除 ST</label><label class="mkt-admin-check"><input class="ui-check" type="checkbox" id="v46MktExNew" checked>排除新股</label><label class="mkt-admin-check"><input class="ui-check" type="checkbox" id="v46MktExHalt" checked>排除停牌</label><select class="input" id="v46MktSize"><option value="50">50 条</option><option value="100">100 条</option><option value="200">200 条</option></select><button class="btn primary" onclick="v46MarketAllLoad(1)">查询</button><span id="v46MktChip"></span></div><div class="mkt-all-layout"><div class="mkt-all-left"><div id="v46MktMeta" class="hint"></div><div id="v46MktBox"><div class="v46-empty">选择条件后查询</div></div></div><aside id="v46MktDetail" class="mkt-sd"><div class="mkt-sd-body"><div class="mkt-sd-empty">点击左侧榜单任意一行，或搜索股票代码 / 名称，查看详细投研信息。</div></div></aside></div>';
 v46MarketAllLoad(1);
}
function mktAllCols(width){
 var base=[56,92,140,74,68,82,96],sum=608,w=Math.max(320,+width||600);
 if(w<sum){var k=w/sum;return base.map(function(v){return Math.max(44,v*k)})}
 var extra=w-sum,nameAdd=Math.min(extra*0.40,60);extra-=nameAdd;
 var wt=[0.04,0.12,0.24,0.14,0.20,0.26];
 return [base[0]+extra*wt[0],base[1]+extra*wt[1],base[2]+nameAdd,base[3]+extra*wt[2],base[4]+extra*wt[3],base[5]+extra*wt[4],base[6]+extra*wt[5]];
}
function mktAllApplyCols(){
 var box=$('v46MktBox');if(!box)return;var wrap=box.querySelector('.mkt-all-table');if(!wrap)return;
 var w=wrap.clientWidth;if(!w)return;var cols=mktAllCols(w),cg=wrap.querySelector('colgroup');if(!cg)return;
 var cs=cg.querySelectorAll('col');for(var i=0;i<cs.length;i++){if(cols[i])cs[i].style.width=cols[i].toFixed(1)+'px'}
}
function mktAllAlignPanel(){
 var L=document.querySelector('.mkt-all-layout'),S=$('v46MktDetail'),T=L&&L.querySelector('.mkt-all-table table');if(!S||!T)return;
 if(window.matchMedia('(max-width:1699px)').matches){S.style.marginTop='0px';return}
 var d=T.getBoundingClientRect().top-L.getBoundingClientRect().top;S.style.marginTop=Math.max(0,d).toFixed(1)+'px';
}
var mktAllColsTimer=0;
window.addEventListener('resize',function(){clearTimeout(mktAllColsTimer);mktAllColsTimer=setTimeout(function(){mktAllApplyCols();mktAllAlignPanel()},120)});
async function v46MarketAllLoad(page){
 var token=++v46State.marketToken;
 var q=($('v46MktQ')||{}).value||'',tab=($('v46MktTab')||{}).value||'all',board=($('v46MktBoard')||{}).value||'',size=($('v46MktSize')||{}).value||'50';
 var p=new URLSearchParams({tab:tab,page:String(page||1),size:size,q:q,board:board,ex_st:$('v46MktExST')&&!$('v46MktExST').checked?'0':'1',ex_new:$('v46MktExNew')&&!$('v46MktExNew').checked?'0':'1',ex_halt:$('v46MktExHalt')&&!$('v46MktExHalt').checked?'0':'1'});
 var sec=v46State.marketSector;if(sec&&sec.name){p.set('sector',sec.name);p.set('sector_type',sec.type);if(sec.code)p.set('sector_code',sec.code)}
 var chip=$('v46MktChip');if(chip)chip.innerHTML=sec&&sec.name?'<span class="mkt-admin-sect">'+esc((sec.type==='concept'?'概念 · ':'行业 · ')+sec.name)+'</span> <button class="btn mini" onclick="v46State.marketSector=null;v46MarketAll($(\'v46panel-market\'))">清除板块</button>':'';
 try{var d=await api('/api/admin/v46/market/rank?'+p.toString());var res=d.result||{},rows=res.rows||[];var meta=d.meta||{};
  if(token!==v46State.marketToken)return;
  var pages=Math.max(1,Math.ceil((res.total||0)/(res.size||50)));
  var head=res.total?('<b>'+fmt(res.total,0)+'</b> 只 · 第 '+res.page+' / '+pages+' 页 · 数据时间 '+esc(meta.as_of||'--')+' · 新鲜度 '+esc(mktAdminFresh(meta.freshness_sec))+' · '+esc(mktAdminSource(meta.source))):'无匹配结果';
  $('v46MktMeta').innerHTML=head;
  var boxW=($('v46MktBox')||{}).clientWidth||600,cols=mktAllCols(boxW).map(function(v){return v.toFixed(1)+'px'});
  var body=v46Table(['排名','代码','名称','现价','涨跌幅','成交额','换手 / 量比'],rows,function(s){
   var on=v46State.marketSelected===String(s.code||'').toLowerCase()?' on':'';
   return '<tr class="mkt-row'+on+'" data-code="'+esc(s.code)+'" onclick="v46MarketDetailSelect(\''+esc(s.code)+'\')"><td class="mono">'+esc(s.rank)+'</td><td class="mono">'+esc(s.code)+'</td><td class="mkt-name-cell" title="'+esc((s.name||'')+' · '+(s.industry||''))+'"><b>'+esc(s.name||'--')+'</b><span>'+esc(boardLabel(s.board))+(s.industry?' · '+esc(s.industry):'')+'</span></td><td class="mono">'+esc(fmt(s.price,2))+'</td><td>'+mktAdminPct(s.pct)+'</td><td class="mono">'+esc(mktAdminAmount(s.amount))+'</td><td class="mono">'+esc(fmt(s.turnover,2)+'%')+' / '+esc(s.volume_ratio?fmt(s.volume_ratio,2):'--')+'</td></tr>'
  },{wrapClass:'mkt-all-table',cols:cols});
  body+='<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+fmt(res.total||0,0)+' 只</span><button class="btn mini" '+(res.page<=1?'disabled':'')+' onclick="v46MarketAllLoad('+(res.page-1)+')">上一页</button><button class="btn mini" '+(res.page>=pages?'disabled':'')+' onclick="v46MarketAllLoad('+(res.page+1)+')">下一页</button></div>';
  $('v46MktBox').innerHTML=body;
  var fitWrap=$('v46MktBox').querySelector('.mkt-all-table');if(fitWrap)fitWrap.setAttribute('data-autofit','off');
  mktAllApplyCols();mktAllAlignPanel();
  v46State.marketRows=rows;
  var hasSel=rows.some(function(s){return String(s.code||'').toLowerCase()===v46State.marketSelected});
  if(rows.length&&(!v46State.marketSelected||!hasSel))v46MarketDetailSelect(rows[0].code);
 }catch(e){if(token===v46State.marketToken){var box=$('v46MktBox');if(box)box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
}
function mktSdFull(code){
 code=String(code||'').toLowerCase().trim();
 if(code.indexOf('.')>0)code=code.split('.')[0];
 if(code.length===8&&(code.indexOf('sh')===0||code.indexOf('sz')===0||code.indexOf('bj')===0))return code;
 var d=code.replace(/[^0-9]/g,'');if(d.length!==6)return code;
 var c=d.charAt(0);
 if(c==='6'||c==='5')return 'sh'+d;
 if(c==='4'||c==='8'||c==='9')return 'bj'+d;
 return 'sz'+d;
}
function mktSdNum(v,d){if(v===null||v===undefined||v===''||isNaN(Number(v)))return '--';return fmt(Number(v),d);}
function mktSdPct(v,d){if(v===null||v===undefined||v===''||isNaN(Number(v)))return '--';return (Number(v)>0?'+':'')+fmt(Number(v),d)+'%'}
function mktSdMoney(v){if(v===null||v===undefined||v===''||isNaN(Number(v)))return '--';return mktAdminAmount(Number(v))}
function mktSdFlowMoney(v){var n=Number(v)||0,a=Math.abs(n),s=n>0?'+':(n<0?'-':'');if(a>=1e8)return s+fmt(a/1e8,2)+'亿';if(a>=1e4)return s+fmt(a/1e4,1)+'万';return s+fmt(a,0)}
function mktSdFlowBlock(s){
 var f=s&&s.fund_flow,h='<div class="mkt-sd-block"><h4>资金流向 <em>分档净额 · 占成交额</em></h4>';
 if(!f){return h+'<div class="mkt-sd-row"><span>数据源</span><b>当前快照未提供分档资金</b></div></div>'}
 var rows=[['主力 (超大+大)','main'],['超大单','super'],['大单','big'],['中单','mid'],['小单 (散户)','small']],max=1;
 rows.forEach(function(r){max=Math.max(max,Math.abs(Number(f[r[1]])||0))});
 h+='<div class="mkt-sd-flow">'+rows.map(function(r){
  var v=Number(f[r[1]])||0,rt=Number(f[r[1]+'_ratio'])||0,w=Math.min(50,Math.abs(v)/max*50);
  var bar=v>=0?'<i class="up" style="width:'+w.toFixed(1)+'%"></i>':'<i class="down" style="width:'+w.toFixed(1)+'%"></i>';
  return '<div class="sd-flow-row"><span>'+r[0]+'</span><div class="sd-flow-bar"><u></u>'+bar+'</div><b class="'+mktSdSign(v)+'">'+mktSdFlowMoney(v)+'</b><small class="'+mktSdSign(rt)+'">'+mktSdPct(rt,2)+'</small></div>';
 }).join('')+'</div></div>';
 return h;
}
function mktSdSign(v){return Number(v)>0?'mkt-up':(Number(v)<0?'mkt-down':'mkt-flat')}
function mktSdBars(d){
 var bars=(d.chart&&d.chart.bars)||[];bars=bars.slice();
 bars.sort(function(a,b){return String(a.date||'').localeCompare(String(b.date||''))});
 return bars;
}
function mktSdSMA(a,n){if(!a.length||a.length<n)return null;var s=0;for(var i=a.length-n;i<a.length;i++)s+=a[i];return s/n}
function mktSdEmaSeries(a,n){if(!a.length)return [];var k=2/(n+1),e=a[0],out=[e];for(var i=1;i<a.length;i++){e=a[i]*k+e*(1-k);out.push(e)}return out}
function mktSdRSI(a,n){
 if(a.length<=n)return null;var g=0,l=0;for(var i=a.length-n;i<a.length;i++){var ch=a[i]-a[i-1];if(ch>0)g+=ch;else l-=ch}
 if(l===0)return 100;var rs=(g/n)/(l/n);return 100-100/(1+rs)
}
function mktSdMACD(a){
 if(a.length<35)return null;var e12=mktSdEmaSeries(a,12),e26=mktSdEmaSeries(a,26),dif=[];
 for(var i=0;i<a.length;i++)dif.push(e12[i]-e26[i]);
 var dea=mktSdEmaSeries(dif,9);return {dif:dif[dif.length-1],dea:dea[dea.length-1],hist:dif[dif.length-1]-dea[dea.length-1]}
}
function mktSdATR(bars,n){
 if(bars.length<2)return null;var trs=[];for(var i=1;i<bars.length;i++){var h=bars[i].high,l=bars[i].low,pc=bars[i-1].close;trs.push(Math.max(h-l,Math.abs(h-pc),Math.abs(l-pc)))}
 var k=Math.min(n,trs.length),s=0;for(var j=trs.length-k;j<trs.length;j++)s+=trs[j];return s/k
}
function mktSdReturn(a,n){if(!a.length||a.length<=n)return null;var base=a[a.length-1-n];if(!base)return null;return (a[a.length-1]/base-1)*100}
function mktSdVol(a,n){if(a.length<3)return null;var k=Math.min(n,a.length-1),rs=[];for(var i=a.length-k;i<a.length;i++){if(a[i-1])rs.push(a[i]/a[i-1]-1)}if(rs.length<2)return null;var m=rs.reduce(function(x,y){return x+y},0)/rs.length;var v=rs.reduce(function(x,y){return x+(y-m)*(y-m)},0)/rs.length;return Math.sqrt(v)*Math.sqrt(252)*100}
function mktSdDD(a){if(!a.length)return null;var peak=a[0],dd=0;for(var i=1;i<a.length;i++){if(a[i]>peak)peak=a[i];var cur=peak?((peak-a[i])/peak*100):0;if(cur>dd)dd=cur}return dd}
function mktSdRange(bars,n){if(!bars.length)return {high:null,low:null};var k=Math.min(n,bars.length),hi=-Infinity,lo=Infinity;for(var i=bars.length-k;i<bars.length;i++){if(bars[i].high>hi)hi=bars[i].high;if(bars[i].low<lo)lo=bars[i].low}return {high:hi,low:lo}}
function mktSdYTD(bars){
 if(!bars.length)return null;var lastDate=String(bars[bars.length-1].date||''),y=lastDate.slice(0,4);if(!y)return null;var base=null;
 for(var i=0;i<bars.length;i++){if(String(bars[i].date||'').slice(0,4)===y){base=bars[i].close;break}}
 if(!base)return null;return (bars[bars.length-1].close/base-1)*100
}
function mktSdStats(d){
 var stock=d.stock||{},bars=mktSdBars(d),closes=bars.map(function(b){return Number(b.close)||0}).filter(function(x){return x>0});
 var last=bars.length?bars[bars.length-1]:{},price=Number(stock.price),prev=Number(stock.prev_close);
 if(!price)price=Number(last.close)||0;if(!prev&&closes.length>1)prev=closes[closes.length-2];
 var pct=Number(stock.pct);if(!isFinite(pct)&&prev&&price)pct=(price/prev-1)*100;
 var ma5=mktSdSMA(closes,5),ma10=mktSdSMA(closes,10),ma20=mktSdSMA(closes,20),ma60=mktSdSMA(closes,60),ma120=mktSdSMA(closes,120);
 var r20=mktSdRange(bars,20),r60=mktSdRange(bars,60),r250=mktSdRange(bars,250);
 var macd=mktSdMACD(closes);
 return {stock:stock,bars:bars,closes:closes,price:price,prev:prev,pct:pct,ma5:ma5,ma10:ma10,ma20:ma20,ma60:ma60,ma120:ma120,
  ret5:mktSdReturn(closes,5),ret20:mktSdReturn(closes,20),ret60:mktSdReturn(closes,60),ret120:mktSdReturn(closes,120),ytd:mktSdYTD(bars),
  rsi:mktSdRSI(closes,14),macd:macd,atr:mktSdATR(bars,14),vol20:mktSdVol(closes,20),dd:mktSdDD(closes),
  high20:r20.high,low20:r20.low,high60:r60.high,low60:r60.low,high250:r250.high,low250:r250.low,last:last}
}
function mktSdChart(st){
 var bars=st.bars;if(!bars.length)return '<div class="mkt-sd-empty">暂无足够的日线数据，趋势、动量与关键价位不可用。</div>';
 var n=Math.min(60,bars.length),arr=bars.slice(-n),closes=st.closes,ma=[];
 for(var i=0;i<closes.length;i++){if(i>=19){var s=0;for(var j=i-19;j<=i;j++)s+=closes[j];ma.push(s/20)}else ma.push(null)}
 var maArr=ma.slice(-n),lo=Infinity,hi=-Infinity;
 for(var k=0;k<n;k++){if(arr[k].close<lo)lo=arr[k].close;if(arr[k].close>hi)hi=arr[k].close;if(maArr[k]!==null&&maArr[k]<lo)lo=maArr[k];if(maArr[k]!==null&&maArr[k]>hi)hi=maArr[k]}
 var w=520,h=84,p=6,span=Math.max(0.01,hi-lo),xs=function(i){return p+(w-2*p)*(n<=1?0.5:i/(n-1))},ys=function(v){return h-p-(v-lo)/span*(h-2*p)};
 var closePts=[],maPts=[];for(var x=0;x<n;x++){closePts.push(xs(x).toFixed(1)+','+ys(arr[x].close).toFixed(1));if(maArr[x]!==null)maPts.push(xs(x).toFixed(1)+','+ys(maArr[x]).toFixed(1))}
 var area='M'+xs(0).toFixed(1)+','+h+' L'+closePts.join(' L')+' L'+xs(n-1).toFixed(1)+','+h+' Z';
 var hits='',slotW=n>1?(w-2*p)/(n-1):(w-2*p);
 for(var hi2=0;hi2<n;hi2++){
  var maTxt=maArr[hi2]===null?'--':fmt(maArr[hi2],2);
  var tip='<b>'+esc(arr[hi2].date||('第 '+(hi2+1)+' 日'))+'</b><br>收盘：'+fmt(arr[hi2].close,2)+'<br>MA20：'+maTxt;
  var hx=Math.max(p,Math.min(w-p-slotW,xs(hi2)-slotW/2));
  hits+='<rect class="chart-hit" x="'+hx.toFixed(1)+'" y="'+p+'" width="'+Math.max(4,slotW).toFixed(1)+'" height="'+(h-2*p)+'" data-chart-tip="'+esc(tip)+'"/>';
 }
 return '<div class="mkt-sd-chart-head"><span>近 '+n+' 日收盘 · MA20</span><span>高 '+fmt(hi,2)+' / 低 '+fmt(lo,2)+'</span></div><svg viewBox="0 0 520 84" preserveAspectRatio="none"><path d="'+area+'" fill="#2b8f83" opacity=".10"></path><polyline points="'+closePts.join(' ')+'" fill="none" stroke="#62d9c5" stroke-width="1.7"></polyline><polyline points="'+maPts.join(' ')+'" fill="none" stroke="#e7bf78" stroke-width="1.2" stroke-dasharray="3 3"></polyline><circle cx="'+xs(n-1).toFixed(1)+'" cy="'+ys(arr[n-1].close).toFixed(1)+'" r="2.2" fill="#dffcf4" pointer-events="none"></circle>'+hits+'</svg>';
}
function mktSdMetric(k,v,cls){return '<div class="mkt-sd-metric"><span>'+esc(k)+'</span><b class="'+(cls||'')+'">'+v+'</b></div>'}
function mktSdSearch(){return '<div class="mkt-sd-search"><input class="input" data-stock-suggest="pick" data-stock-pick="v46MarketDetailPick" placeholder="切换股票：输入代码 / 名称" aria-label="搜索股票"></div>'}
function v46MarketDetailPick(item){var code=item&&(item.code||item.code6||item.Code);if(!code)return;v46MarketDetailSelect(code)}
function v46MarketDetailSync(){
 var rows=document.querySelectorAll('#v46MktBox tr[data-code]');for(var i=0;i<rows.length;i++){if(rows[i].getAttribute('data-code')===v46State.marketSelected)rows[i].classList.add('on');else rows[i].classList.remove('on')}
}
function v46MarketDetailSelect(code){
 var full=mktSdFull(code),row=null;for(var i=0;i<(v46State.marketRows||[]).length;i++){if(String(v46State.marketRows[i].code||'').toLowerCase()===full){row=v46State.marketRows[i];break}}
 v46State.marketSelected=full;v46MarketDetailSync();v46MarketDetailLoad(full,row);
}
function mktSdSet(html){var box=$('v46MktDetail');if(!box)return;var body=box.querySelector('.mkt-sd-body');if(!body){body=document.createElement('div');body.className='mkt-sd-body';box.appendChild(body)}body.innerHTML=html;body.scrollTop=0}
async function v46MarketDetailLoad(code,row){
 var full=mktSdFull(code);if(!full)return;var box=$('v46MktDetail');if(!box)return;
 v46State.marketSelected=full;v46MarketDetailSync();var token=++v46State.marketDetailToken;
 var nm=(row&&row.name)||full;
 mktSdSet('<div class="mkt-sd-head"><div><div class="mkt-sd-eyebrow">STOCK INTELLIGENCE</div><h3>'+esc(nm)+'</h3><div class="mkt-sd-sub">'+esc(full)+' · 读取中</div></div></div>'+mktSdSearch()+'<div class="mkt-sd-loading">正在读取行情快照与 250 日历史日线...</div>');
 try{var d=await api('/api/admin/v46/market/stock?code='+encodeURIComponent(full));if(token!==v46State.marketDetailToken)return;v46MarketDetailRender(d)}
 catch(e){if(token===v46State.marketDetailToken)mktSdSet('<div class="mkt-sd-head"><div><div class="mkt-sd-eyebrow">STOCK INTELLIGENCE</div><h3>'+esc(nm)+'</h3><div class="mkt-sd-sub">'+esc(full)+'</div></div></div>'+mktSdSearch()+'<div class="mkt-sd-empty" style="color:#ff9ba5">'+esc(e.message||e)+'<div style="margin-top:10px"><button class="btn mini" data-code="'+esc(full)+'" onclick="v46MarketDetailSelect(this.dataset.code)">重试</button></div></div>')} 
}
function v46MarketDetailRender(d){
 var st=mktSdStats(d),s=st.stock,name=s.name||'--',pct=st.pct,cls=mktSdSign(pct),tags=[],factors=[];
 var addF=function(kind,title,desc){factors.push([kind,title,desc])};
 if(!st.bars.length)addF('warn','历史日线不足','当前接口未返回足够的日线，趋势、RSI、MACD、波动率与关键价位暂不可用。');
 if(st.price&&st.ma20&&st.ma60){
  if(st.price>st.ma20&&st.ma20>st.ma60)addF('up','均线多头排列','现价高于 MA20 与 MA60，且 MA20 高于 MA60，中期趋势偏强；回踩 MA20 是观察点。');
  else if(st.price<st.ma20&&st.ma20<st.ma60)addF('down','均线空头排列','现价低于 MA20 与 MA60，且 MA20 低于 MA60，中期趋势偏弱；反弹到 MA20 附近有压力。');
  else addF('','均线交织','现价与 MA20 / MA60 方向不一致，趋势尚未形成一致信号，适合等待放量突破或跌破确认。');
  var dev20=(st.price/st.ma20-1)*100;
  if(dev20>8)addF('warn','短线乖离偏高','现价高于 MA20 '+fmt(dev20,2)+'%，短线偏离较大，追高的回撤风险上升。');
  else if(dev20<-8)addF('warn','短线乖离偏低','现价低于 MA20 '+fmt(Math.abs(dev20),2)+'%，短线超跌，但弱趋势中不宜只凭乖离抄底。');
 }
 if(st.rsi!==null){
  if(st.rsi>=70)addF('warn','RSI 超买','RSI14 为 '+fmt(st.rsi,1)+'，短线热度偏高，关注放量滞涨或回落。');
  else if(st.rsi<=30)addF('up','RSI 超卖','RSI14 为 '+fmt(st.rsi,1)+'，短线抛压释放较充分，但需等待企稳信号。');
  else addF('','RSI 中性','RSI14 为 '+fmt(st.rsi,1)+'，多空动能暂未进入极端区间。');
 }
 if(st.macd){
  if(st.macd.dif>st.macd.dea&&st.macd.hist>0)addF(st.macd.dif<0?'warn':'up','MACD 金叉','DIF '+fmt(st.macd.dif,3)+' 高于 DEA '+fmt(st.macd.dea,3)+'，柱体转正'+(st.macd.dif<0?'，但仍处零轴下方，先视为反弹信号':'，动能偏多')+'。');
  else if(st.macd.dif<st.macd.dea&&st.macd.hist<0)addF(st.macd.dif>0?'warn':'down','MACD 死叉','DIF '+fmt(st.macd.dif,3)+' 低于 DEA '+fmt(st.macd.dea,3)+'，柱体转负'+(st.macd.dif>0?'，但仍处零轴上方，先视为回踩':'，动能偏空')+'。');
  else addF('','MACD 收敛','DIF 与 DEA 接近，柱体收窄，方向选择临近。');
 }
 if(st.price&&st.high250&&st.low250){
  var pos=(st.price-st.low250)/(st.high250-st.low250)*100;
  if(pos>=85)addF('warn','接近 250 日高位','现价处于 250 日区间的 '+fmt(pos,1)+'% 分位，向上空间与回撤风险同时放大。');
  else if(pos<=15)addF('down','接近 250 日低位','现价处于 250 日区间的 '+fmt(pos,1)+'% 分位，弱势尚未扭转前不宜重仓博弈反转。');
 }
 if(st.vol20!==null&&st.vol20>35)addF('warn','波动率偏高','20 日年化波动率约 '+fmt(st.vol20,1)+'%，仓位应更保守，止损区间需要放宽。');
 if(st.dd!==null&&st.dd>40)addF('down','历史回撤很深','近 250 日最大回撤约 '+fmt(st.dd,1)+'%，趋势修复需要时间与量能配合。');
 else if(st.dd!==null&&st.dd>25)addF('warn','历史回撤偏大','近 250 日最大回撤约 '+fmt(st.dd,1)+'%，反弹持续性需要观察。');
 if(Number(s.turnover)>=10)addF('warn','换手偏高','换手率 '+fmt(s.turnover,2)+'%，筹码交换激烈，短线波动与情绪风险上升。');
 else if(Number(s.turnover)>0&&Number(s.turnover)<1&&Number(s.amount)<2e8)addF('warn','流动性偏低','换手率仅 '+fmt(s.turnover,2)+'%，且成交额不足 2 亿，冲击成本与滑点风险较高。');
 else if(Number(s.turnover)>0&&Number(s.turnover)<1)addF('','换手率偏低','换手率仅 '+fmt(s.turnover,2)+'%，但成交额 '+mktAdminAmount(s.amount)+'，更可能是大市值导致的低换手，而非流动性枯竭。');
 if(Number(s.volume_ratio)>=2)addF('warn','量比放大','量比 '+fmt(s.volume_ratio,2)+'，当日成交明显放大，需辨别放量突破还是高位派发。');
 else if(Number(s.volume_ratio)>0&&Number(s.volume_ratio)<=0.8)addF('','量比收缩','量比 '+fmt(s.volume_ratio,2)+'，成交活跃度下降，突破信号可信度降低。');
 if(Number(s.pe)>60)addF('warn','估值偏高','PE(TTM) '+fmt(s.pe,2)+' 倍，估值对增长兑现要求较高，业绩不及预期时回撤弹性大。');
 else if(Number(s.pe)>0&&Number(s.pe)<15)addF('up','估值偏低','PE(TTM) '+fmt(s.pe,2)+' 倍，估值处于较低区间，但需排除周期顶部的低 PE 陷阱。');
 if(Number(s.pb)>5)addF('warn','PB 偏高','PB '+fmt(s.pb,2)+' 倍，账面价值支撑较弱，更依赖盈利与预期。');
 if(Number(s.main_inflow_ratio)>3)addF('up','主力资金净流入','主力净流入占比 '+fmt(s.main_inflow_ratio,2)+'%，资金面偏正，但需结合连续性观察。');
 else if(Number(s.main_inflow_ratio)<-3)addF('down','主力资金净流出','主力净流入占比 '+fmt(s.main_inflow_ratio,2)+'%，资金面偏负，反弹持续性需谨慎。');
 if(Number(s.risk_score)>=70)addF('warn','平台风险分偏高','风险评分 '+fmt(s.risk_score,0)+'，波动、流动性与结构风险需要优先排查。');
 if(Number(s.pct)<=-7)addF('down','单日大幅下跌','当日跌幅 '+mktSdPct(s.pct,2)+'，先判断是系统性风险、行业冲击还是个股利空。');
 else if(Number(s.pct)>=7)addF('warn','单日涨幅过大','当日涨幅 '+mktSdPct(s.pct,2)+'，追高面临次日兑现与回撤风险。');
 if(!Number(s.turnover)&&!Number(s.volume_ratio))addF('','盘口字段缺失','当前快照没有换手率 / 量比，流动性判断仅能参考成交额与历史日线。');
 var health=d.pool_health||{};if(health.health_grade&&health.health_grade!=='优'&&health.health_grade!=='良')addF('warn','核心池数据健康 '+health.health_grade,'日线覆盖或质量存在缺口，技术指标可能失真；'+(health.health_issues||''));
 factors=factors.slice(0,8);tags=factors.slice(0,4).map(function(f){return v46Badge(f[1],f[0]==='up'?'ok':(f[0]==='down'?'danger':(f[0]==='warn'?'warn':'')))});
 var concept=(s.concepts&&s.concepts.length)?s.concepts.slice(0,3).join(' / '):'';
 var h='<div class="mkt-sd-head"><div><div class="mkt-sd-eyebrow">STOCK INTELLIGENCE</div><h3>'+esc(name)+'</h3><div class="mkt-sd-sub">'+esc(s.code||'')+' · '+esc(boardLabel(s.board))+' · '+esc(s.industry||'行业未同步')+(concept?'<br>'+esc(concept):'')+'</div></div><div class="mkt-sd-quote"><b>'+mktSdNum(st.price,2)+'</b><span class="'+cls+'">'+mktSdPct(pct,2)+'</span><div class="mkt-sd-sub">'+(d.tradeable?'可研究 / 可交易':'仅研究')+'</div></div></div>'+mktSdSearch()+'<div class="mkt-sd-tags">'+tags.join('')+'</div>'+mktSdChart(st);
 h+='<div class="mkt-sd-grid">'+mktSdMetric('今开',mktSdNum(s.open,2))+mktSdMetric('昨收',mktSdNum(st.prev,2))+mktSdMetric('最高',mktSdNum(s.high,2))+mktSdMetric('最低',mktSdNum(s.low,2))+mktSdMetric('振幅',Number(s.amplitude)>0?mktSdNum(s.amplitude,2)+'%':'--')+mktSdMetric('成交额',Number(s.amount)>0?mktSdMoney(s.amount):'--')+mktSdMetric('换手率',Number(s.turnover)>0?mktSdNum(s.turnover,2)+'%':'--')+mktSdMetric('量比',Number(s.volume_ratio)>0?mktSdNum(s.volume_ratio,2):'--')+mktSdMetric('总市值',Number(s.total_cap)>0?mktSdMoney(s.total_cap):'--')+mktSdMetric('流通市值',Number(s.float_cap)>0?mktSdMoney(s.float_cap):'--')+mktSdMetric('PE(TTM)',Number(s.pe)>0?mktSdNum(s.pe,2):'--')+mktSdMetric('PB',Number(s.pb)>0?mktSdNum(s.pb,2):'--')+mktSdMetric('上市日期',s.list_date||'--')+mktSdMetric('市场',boardLabel(s.board))+'</div>';
 h+=mktSdFlowBlock(s);
 h+='<div class="mkt-sd-block"><h4>投资影响因子 <em>规则生成 · 研究参考</em></h4>'+factors.map(function(f){return '<div class="mkt-sd-factor '+(f[0]||'')+'"><i></i><div><b>'+esc(f[1])+'</b><p>'+esc(f[2])+'</p></div></div>'}).join('')+'</div>';
 h+='<div class="mkt-sd-block"><h4>趋势与位置 <em>250 日窗口</em></h4><div class="mkt-sd-rows">';
 h+='<div class="mkt-sd-row"><span>MA5 / MA10</span><b>'+mktSdNum(st.ma5,2)+' / '+mktSdNum(st.ma10,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>MA20 / MA60</span><b>'+mktSdNum(st.ma20,2)+' / '+mktSdNum(st.ma60,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>MA120</span><b>'+mktSdNum(st.ma120,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>5 / 20 / 60 日收益</span><b>'+mktSdPct(st.ret5,2)+' / '+mktSdPct(st.ret20,2)+' / '+mktSdPct(st.ret60,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>120 日收益 / 年初至今</span><b>'+mktSdPct(st.ret120,2)+' / '+mktSdPct(st.ytd,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>250 日区间</span><b>'+mktSdNum(st.low250,2)+' - '+mktSdNum(st.high250,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>距 250 日高点</span><b class="mkt-down">'+mktSdPct(st.high250&&st.price?((st.price/st.high250-1)*100):null,2)+'</b></div>';
 h+='</div></div>';
 h+='<div class="mkt-sd-block"><h4>动量与波动 <em>日线派生</em></h4><div class="mkt-sd-grid">'+mktSdMetric('RSI14',mktSdNum(st.rsi,1))+mktSdMetric('ATR14',mktSdNum(st.atr,2))+mktSdMetric('MACD DIF',mktSdNum(st.macd&&st.macd.dif,3))+mktSdMetric('MACD DEA',mktSdNum(st.macd&&st.macd.dea,3))+mktSdMetric('20 日年化波动',mktSdNum(st.vol20,1)+'%')+mktSdMetric('250 日最大回撤',mktSdNum(st.dd,1)+'%')+'</div></div>';
 h+='<div class="mkt-sd-block"><h4>估值与规模 <em>快照 / 日线口径</em></h4><div class="mkt-sd-rows">';
 h+='<div class="mkt-sd-row"><span>PE(TTM) / PB</span><b>'+(Number(s.pe)>0?mktSdNum(s.pe,2):'--')+' / '+(Number(s.pb)>0?mktSdNum(s.pb,2):'--')+'</b></div>';
 h+='<div class="mkt-sd-row"><span>总市值 / 流通市值</span><b>'+mktSdMoney(s.total_cap)+' / '+mktSdMoney(s.float_cap)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>流通比例</span><b>'+((Number(s.total_cap)>0&&Number(s.float_cap)>0)?mktSdPct(s.float_cap/s.total_cap*100,1):'--')+'</b></div>';
 h+='<div class="mkt-sd-row"><span>成交额占流通市值</span><b>'+((Number(s.float_cap)>0&&Number(s.amount)>0)?mktSdPct(s.amount/s.float_cap*100,2):'--')+'</b></div>';
 h+='<div class="mkt-sd-row"><span>60 日收益 / 年初至今</span><b>'+mktSdPct(st.ret60,2)+' / '+mktSdPct(st.ytd,2)+'</b></div></div></div>';
 var levels=[['MA5',st.ma5],['MA10',st.ma10],['MA20',st.ma20],['MA60',st.ma60],['20日低',st.low20],['20日高',st.high20],['60日低',st.low60],['60日高',st.high60],['250日低',st.low250],['250日高',st.high250]];
 var below=[],above=[];levels.forEach(function(x){if(x[1]&&st.price&&x[1]<st.price)below.push(x);else if(x[1]&&st.price&&x[1]>st.price)above.push(x)});
 below.sort(function(a,b){return b[1]-a[1]});above.sort(function(a,b){return a[1]-b[1]});
 h+='<div class="mkt-sd-block"><h4>关键价位 <em>最近支撑 / 压力</em></h4><div class="mkt-sd-rows">';
 h+='<div class="mkt-sd-row"><span>最近支撑</span><b class="mkt-up">'+(below[0]?mktSdNum(below[0][1],2)+' · '+esc(below[0][0])+' ('+mktSdPct((below[0][1]/st.price-1)*100,2)+')':'--')+'</b></div>';
 h+='<div class="mkt-sd-row"><span>最近压力</span><b class="mkt-down">'+(above[0]?mktSdNum(above[0][1],2)+' · '+esc(above[0][0])+' ('+mktSdPct((above[0][1]/st.price-1)*100,2)+')':'--')+'</b></div>';
 h+='<div class="mkt-sd-row"><span>20 日区间</span><b>'+mktSdNum(st.low20,2)+' - '+mktSdNum(st.high20,2)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>60 日区间</span><b>'+mktSdNum(st.low60,2)+' - '+mktSdNum(st.high60,2)+'</b></div></div></div>';
 var sd=d.score_details||{},scoreDefs=[['热度','heat'],['风险','risk'],['信心','confidence'],['投机','speculation'],['长线','long']];
 h+='<div class="mkt-sd-block"><h4>平台评分拆解 <em>0-100 · 越高越强</em></h4>';
 scoreDefs.forEach(function(x){var det=sd[x[1]]||{},v=Number(det.score);if(!isFinite(v))v=Number(s[x[1]+'_score'])||0;var bb=Math.max(0,Math.min(100,v));var reasons=(det.reasons||[]).map(function(r){if(Number(s.pct60)===0&&st.ret60!==null&&String(r).indexOf('60日 +0.0%')===0)return '60日 '+mktSdPct(st.ret60,2);return r});h+='<div class="mkt-sd-score"><span>'+x[0]+'</span><div class="bar"><i style="width:'+bb.toFixed(1)+'%"></i></div><em>'+fmt(v,0)+'</em></div>';if(reasons.length)h+='<div class="mkt-sd-reason">'+esc(reasons.slice(0,2).join('；'))+'</div>'});
 h+='<div class="mkt-sd-note">评分来自全市场快照；风险分越高代表风险越高，其余分数越高代表平台模型越偏正面。评分为游戏研究口径，不构成投资建议。</div></div>';
 var health=d.pool_health||{},chart=d.chart||{},impact=d.impact||{},meta=d.meta||{};
 var hGrade=health.health_grade||'--',healthNote=health.health_issues||'';if(healthNote.indexOf('不在股票池')>=0){hGrade='不在核心池';healthNote='不在核心池';}
 h+='<div class="mkt-sd-block"><h4>数据与平台影响 <em>可审计</em></h4><div class="mkt-sd-rows">';
 h+='<div class="mkt-sd-row"><span>核心池健康</span><b>'+esc(hGrade)+' · '+mktSdNum(health.health_score,0)+'</b></div>';
 h+='<div class="mkt-sd-row"><span>日线样本</span><b>'+fmt(st.bars.length,0)+' 根 · 最新 '+esc(st.last.date||'--')+'</b></div>';
 h+='<div class="mkt-sd-row"><span>K 线来源 / 延迟</span><b>'+esc(chart.source||'--')+' · '+fmt(chart.latency_ms||0,0)+'ms</b></div>';
 h+='<div class="mkt-sd-row"><span>全市场快照</span><b>'+esc(meta.as_of||'--')+' · '+esc(mktAdminSource(meta.source))+'</b></div>';
 h+='<div class="mkt-sd-row"><span>平台内持仓 / 挂单 / 自选</span><b>'+fmt(impact.positions||0,0)+' / '+fmt(impact.orders||0,0)+' / '+fmt(impact.watchlist||0,0)+'</b></div>';
 h+='</div><div class="mkt-sd-note">'+(healthNote?'数据提示：'+esc(healthNote)+'。 ':'')+(chart.error?'K 线提示：'+esc(chart.error)+'。 ':'')+'行业、概念、资金流等字段在全市场降级快照中可能缺失，缺失项不参与上方因子计算。历史日线来自行情源，仅用于研究，不构成投资建议。</div></div>';
 mktSdSet(h);
}
async function v46MarketQuality(panel){
 var token=++v46State.marketToken;
 try{var d=await api('/api/admin/v46/market/quality');var u=d.universe||{};
  var src={};try{src=await api('/api/admin/v46/market/source-hits?days=7')}catch(e){}
  if(token!==v46State.marketToken)return;
  var sh=src.summary||{},tr=src.trend||[],alerts=src.alerts||[];
  var h=mktAdminStatusCards(u);
  h+='<div class="v46-toolbar"><button class="btn mini" onclick="v46MarketRefreshSnapshot()">刷新全市场快照</button><button class="btn mini" onclick="refreshCurrent()">刷新页面</button><button class="btn mini" onclick="v46Tab(\'market\',\'stocks\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=stocks]\'))">股票池治理</button><span class="hint">快照抓取每次落事件；主源降级、失败自动写入市场告警。</span></div>';
  h+='<div class="v46-kpis">'+v46Kpi('核心池标的',d.total)+v46Kpi('日线覆盖',fmt(d.coverage_pct,1)+'%',Number(d.coverage_pct)>=100?'ok':'warn')+v46Kpi('缺失',d.missing,d.missing?'danger':'ok')+v46Kpi('陈旧',d.stale,d.stale?'warn':'ok')+v46Kpi('最新交易日',d.latest_trade_day||'--')+'</div>';
  h+=v46Section('质量异常','<div class="v46-kpis">'+v46Kpi('OHLC 非法',d.bad_ohlc,d.bad_ohlc?'danger':'ok')+v46Kpi('零成交量',d.zero_volume,d.zero_volume?'warn':'ok')+v46Kpi('交易日历',d.calendar_days)+v46Kpi('公司行为',d.corporate_actions)+v46Kpi('最新日线',d.latest_bar)+'</div><div class="v46-toolbar"><button class="btn mini" onclick="v46Export(\'stocks\')">导出股票池</button><button class="btn mini warn" onclick="v46RunSync()">触发全量同步</button><span class="hint">核心池按交易日判定陈旧；全市场快照按完整率/新鲜度判定。</span></div>');
  var trendBody='<div class="v46-kpis">'+v46Kpi('抓取次数',sh.attempts||0)+v46Kpi('主源命中率',Number(sh.attempts)>0?fmt(sh.primary_hit_rate,1)+'%':'--',Number(sh.primary_hit_rate)>=90?'ok':'warn')+v46Kpi('备源占比',Number(sh.attempts)>0?fmt(sh.fallback_rate,1)+'%':'--',Number(sh.fallback)>0?'warn':'ok')+v46Kpi('失败',sh.failed||0,Number(sh.failed)>0?'danger':'ok')+v46Kpi('平均延迟',Number(sh.attempts)>0?fmt(sh.avg_latency,0)+'ms':'--')+'</div>';
  if(Number(sh.attempts)>0){
   trendBody+='<div class="mkt-admin-trend">'+tr.map(function(x){var pct=Number(x.total)>0?Number(x.primary_hit_rate):0;var w=Math.max(0,Math.min(100,pct));return '<div class="mkt-admin-trend-row"><span>'+esc((x.date||'').slice(5))+'</span><div class="mkt-admin-trend-bar" data-chart-tip="'+esc('<b>'+x.date+'</b><br>主源命中 '+fmt(pct,1)+'%')+'"><i style="width:'+w.toFixed(1)+'%"></i></div><b>'+(Number(x.total)>0?fmt(pct,1)+'%':'--')+'</b><span class="meta">主源 '+esc(x.primary_hits||0)+' · 备源 '+esc(x.fallback||0)+' · 失败 '+esc(x.failed||0)+'</span></div>'}).join('')+'</div>';
  }else{
   trendBody+='<div class="v46-empty">尚无快照抓取样本；点击“刷新全市场快照”立即产生一条。</div>';
  }
  trendBody+='<div class="hint">主源命中率 = 主源无降级成功 / 尝试；备源与失败均计为主源未命中。延迟为每次整包抓取耗时。</div>';
  h+=v46Section('全市场快照源 7 日趋势',trendBody,'规则版本 '+esc(d.rules_version||'--'));
  h+=v46Section('最近抓取事件',v46Table(['时间','实际源','主源','健康','覆盖','完整率','延迟','错误'],src.recent||[],function(x){var hc=x.health==='ok'?'ok':(x.health==='degraded'?'warn':'danger');return '<tr><td class="mono">'+esc(fmtTime(x.observed_at))+'</td><td>'+esc(mktAdminSource(x.source))+'</td><td>'+esc(mktAdminSource(x.primary_source))+'</td><td>'+v46Badge(mktAdminHealth(x.health),hc)+'</td><td class="mono">'+esc((x.universe||0)+' / '+(x.expected||0))+'</td><td class="mono">'+esc(fmt(x.completeness,1)+'%')+'</td><td class="mono">'+esc(x.latency_ms||0)+'ms</td><td title="'+esc(x.error||'')+'">'+esc(v46Clip(x.error||'--',38))+'</td></tr>'}),'仅显示最近 30 次');
  var alertBody=alerts.length?v46Table(['级别','标题','详情','时间'],alerts,function(x){var ac=x.level==='danger'?'danger':(x.level==='warn'?'warn':'ok');return '<tr><td>'+v46Badge(x.level||'info',ac)+'</td><td>'+esc(x.title||'--')+'</td><td title="'+esc(x.detail||'')+'">'+esc(v46Clip(x.detail||'--',60))+'</td><td class="mono">'+esc(fmtTime(x.created_at))+'</td></tr>'}):'<div class="v46-empty">无未关闭的市场数据告警</div>';
  h+=v46Section('市场数据告警',alertBody,src.open_alerts?('未关闭 '+esc(src.open_alerts)+' 条'):'');
  h+=v46Section('股票池与 K 线覆盖（最多 300 支）',v46Table(['代码','名称','板块','涨跌停','ST','状态','K线根数','最新日期','时效'],d.stocks||[],function(s){var stale=d.latest_trade_day&&s.latest_bar&&s.latest_bar<d.latest_trade_day;return '<tr><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td>'+esc(boardLabel(s.board))+'</td><td class="mono">'+esc(fmt(Number(s.limit_pct||0)*100,0)+'%')+'</td><td>'+esc(s.is_st?'ST':'--')+'</td><td>'+esc(stockStatusLabel(s.status))+'</td><td class="mono">'+esc(s.bar_count||0)+'</td><td class="mono">'+esc(s.latest_bar||'--')+'</td><td>'+(stale?v46Badge('落后','warn'):v46Badge('最新','ok'))+'</td></tr>'}));
  h+=v46Section('公司行为（最近 120 条）',v46Table(['代码','除权日','类型','每股现金','送转比例'],d.actions_list||[],function(x){return '<tr><td class="mono">'+esc(x.code)+'</td><td class="mono">'+esc(x.ex_date)+'</td><td>'+esc(corporateTypeLabel(x.type))+'</td><td class="mono">'+esc(fmt(x.cash_per_share,4))+'</td><td class="mono">'+esc(fmt(x.share_ratio,4))+'</td></tr>'}));
  h+=v46Section('交易日历（最近 120 天）',v46Table(['日期','状态','备注'],d.calendar_list||[],function(c){return '<tr><td class="mono">'+esc(c.date||'')+'</td><td>'+esc(Number(c.is_open)===1?'开市':'休市')+'</td><td>'+esc(c.note||'--')+'</td></tr>'}));
  panel.innerHTML=h;
 }catch(e){v46Error(panel,e)}
}
async function v46MarketRefreshSnapshot(){
 if(!confirm('立即从行情源重抓全市场快照？盘中会占用数秒。'))return;
 try{var r=await api('/api/admin/v46/market/snapshot-refresh',{method:'POST'});toast('快照已刷新：'+mktAdminSource(r.source)+' · '+r.universe+'/'+r.expected+' · 延迟 '+r.latency_ms+'ms');refreshCurrent()}catch(e){toast(e.message,true)}
}
async function v46DataQualityPanel(panel){
 var cap={_html:'',set innerHTML(v){this._html=v},get innerHTML(){return this._html}};
 await v46MarketQuality(cap);
 var extra='';
 try{
  var d=await api('/api/admin/sources/quality');var q=d.quality||{};var rows=q.items||[];var cats=q.categories||[];
  extra+=v46Section('日线来源质量',rows.length?v46Table(['来源','K 线数','覆盖股票','最早','最新'],rows,function(x){return '<tr><td class="mono">'+esc(x.source||'未标记')+'</td><td class="mono">'+fmt(x.bars,0)+'</td><td class="mono">'+fmt(x.codes,0)+'</td><td class="mono">'+esc(x.first_date||'--')+'</td><td class="mono">'+esc(x.last_date||'--')+'</td></tr>'}):'<div class="v46-empty">暂无日线数据</div>','按行情源统计');
  extra+=v46Section('来源分类',cats.length?v46Table(['分类','总数','已发布'],cats,function(x){return '<tr><td>'+esc(srcCatName(x.category))+'</td><td class="mono">'+fmt(x.total,0)+'</td><td class="mono">'+fmt(x.published,0)+'</td></tr>'}):'<div class="v46-empty">暂无来源分类</div>','资讯来源的发布与用户可选在「资讯来源」页维护');
 }catch(e){extra+=v46Section('来源质量','<div class="v46-empty">'+esc(e.message)+'</div>')}
 try{
  var r=await api('/api/admin/v46/market/rules');var ruleRows=r.rules||[];var refRows=r.refresh||[];
  var rules='<div class="v46-kpis">'+v46Kpi('规则版本',r.rules_version)+v46Kpi('当前时段',mktAdminSession(r.session))+v46Kpi('指标条目',ruleRows.length)+v46Kpi('刷新规则',refRows.length)+v46Kpi('更新时间',r.now)+'</div>';
  rules+=v46Section('指标口径字典',v46Table(['指标','范围','公式','样本与排除','备注'],ruleRows,function(x){return '<tr><td>'+esc(x.name)+'</td><td>'+esc(x.scope)+'</td><td class="mono">'+esc(x.formula)+'</td><td>'+esc(x.sample)+'</td><td>'+esc(x.note||'--')+'</td></tr>'}));
  rules+=v46Section('刷新与降级矩阵',v46Table(['数据集','主源','备源','盘中','收盘后','缓存','降级'],refRows,function(x){return '<tr><td>'+esc(x.dataset)+'</td><td>'+esc(x.primary)+'</td><td>'+esc(x.fallback)+'</td><td>'+esc(x.trading)+'</td><td>'+esc(x.closed)+'</td><td>'+esc(x.ttl)+'</td><td>'+esc(x.degrade)+'</td></tr>'}));
  extra+='<details class="card mt" style="padding:12px 14px"><summary style="cursor:pointer;font-weight:600;color:#dcecff">指标口径与刷新矩阵（只读）</summary><div style="margin-top:10px">'+rules+'</div></details>';
 }catch(e){extra+='<details class="card mt" style="padding:12px 14px"><summary style="cursor:pointer;font-weight:600;color:#dcecff">指标口径与刷新矩阵（只读）</summary><div class="v46-empty">'+esc(e.message)+'</div></details>'}
 panel.innerHTML=(cap.innerHTML||'')+extra;
}
async function v46MarketStocks(panel){
 panel.innerHTML='<div class="v46-toolbar mkt-admin-toolbar v46-pool-toolbar"><input class="input search" id="v46PoolQ" placeholder="代码 / 名称" data-stock-suggest="filter" data-stock-submit="v46PoolLoad" onkeydown="if(event.key===\'Enter\')v46PoolLoad()"><select class="input" id="v46PoolHealth" onchange="v46PoolLoad()"><option value="">全部健康度</option><option value="ok">健康（≥90）</option><option value="warn">待改善（60–89）</option><option value="risk">风险（&lt;60）</option><option value="missing">日线缺失</option></select><select class="input" id="v46PoolRole" onchange="v46PoolFilter()"><option value="">全部角色</option><option value="core">核心</option><option value="watch">观察</option><option value="reserve">候补</option><option value="risk">风险</option></select><select class="input" id="v46PoolBoard" onchange="v46PoolFilter()"><option value="">全部板块</option><option value="main">主板</option><option value="gem">创业板</option><option value="star">科创板</option><option value="bse">北交所</option><option value="etf">ETF/LOF</option><option value="cb">可转债</option></select><button class="btn mini" onclick="v46PoolLoad()">刷新</button><button class="btn primary" onclick="v46PoolToggleAdd()">新增标的</button><span class="hint">入池前需通过快照校验；角色只影响运营优先级，不改变交易资格。</span></div>'+
 '<div id="v46PoolAdd" hidden>'+v46Section('新增核心池标的','<div class="v46-form"><div class="field"><label>代码</label><input class="input" id="v46PoolCode" placeholder="600519 / sh600519" data-stock-suggest="pool-add" oninput="v46PoolInvalidate()"></div><div class="field grow"><label>名称（快照自动填充）</label><input class="input" id="v46PoolName" readonly></div><div class="field"><label>板块</label><select class="input" id="v46PoolBoard2"><option value="main">主板</option><option value="gem">创业板</option><option value="star">科创板</option><option value="bse">北交所</option><option value="etf">ETF/LOF</option><option value="cb">可转债</option></select></div><div class="field"><label>涨跌停 %</label><input class="input" id="v46PoolLimit" type="number" step="1" min="1" max="100" value="10"></div><div class="field"><label>当前池数量</label><div id="v46PoolFormQty" class="v46-pool-chip">--</div></div><button class="btn" onclick="v46PoolValidate()">校验</button><button class="btn primary" id="v46PoolAddBtn" disabled onclick="v46PoolAdd()">确认添加</button></div><div id="v46PoolCandidate" class="hint">输入代码后校验，确认标的真实存在再添加。</div><div id="v46PoolChecks" class="v46-pool-checks"></div>','仅允许当前快照存在、非 ST、非停牌的有效标的')+'</div>'+
 '<div id="v46PoolBrief">'+v46Section('池况与结构','<div class="v46-empty">正在加载池况…</div>')+'</div>'+
 '<div id="v46PoolRules">'+v46Section('选股与数量规则','<div class="v46-empty">正在加载规则…</div>')+'</div>'+
 '<div id="v46PoolCandSection">'+v46Section('智能初筛候选','<div class="v46-toolbar"><button class="btn mini" onclick="v46PoolCandidates()">刷新候选</button><span class="hint" id="v46PoolCandMeta">基于当前快照初筛，不替代入池校验。</span></div><div id="v46PoolCandidates"><div class="v46-empty">正在生成候选…</div></div>')+'</div>'+
 v46Section('池内标的','<div class="v46-toolbar"><span class="hint" id="v46PoolCount"></span><span class="hint">默认按健康风险优先，评分列用于横向比较</span></div><div id="v46PoolMeta" class="hint"></div><div id="v46PoolBox"><div class="v46-empty">正在加载股票池…</div></div>');
 v46PoolLoad();v46PoolCandidates();
}
function v46PoolToggleAdd(){var b=$('v46PoolAdd');if(b){b.hidden=!b.hidden;if(!b.hidden)b.scrollIntoView({behavior:'smooth',block:'start'})}}
function v46PoolInvalidate(){v46State.poolCandidate=null;var b=$('v46PoolAddBtn');if(b)b.disabled=true;var hint=$('v46PoolCandidate');if(hint)hint.innerText='代码已变更，请重新校验。';var checks=$('v46PoolChecks');if(checks)checks.innerHTML=''}
function v46PoolRoleText(r){return {core:'核心',watch:'观察',reserve:'候补',risk:'风险'}[r]||'--'}
function v46PoolRoleBadge(r){var cls={core:'ok',watch:'warn',reserve:'',risk:'danger'}[r]||'';return v46Badge(v46PoolRoleText(r),cls)}
function v46PoolGradeBadge(score,grade){var s=Number(score)||0,cls=s>=85?'ok':(s>=70?'warn':(s>=55?'':'danger'));return v46Badge(s+' '+(grade||'--'),cls)}
function v46PoolMoney(v){if(v==null||isNaN(v))return '--';var n=Number(v);return n>=1e8?fmt(n/1e8,1)+' 亿':fmt(n/1e4,0)+' 万'}
function v46PoolQtyText(q){q=q||{};var state={under_min:'低于下限',under:'低于目标',target:'达标',over_soft:'高于软上限',over_max:'超过硬上限'}[q.state]||'--';return '<b>'+fmt(q.total||0,0)+'</b> / '+fmt(q.target||15,0)+' · '+esc(state)}
function v46PoolStateClass(q){var state=(q||{}).state;return state==='target'?'ok':(state==='under'||state==='under_min'||state==='over_soft'?'warn':'danger')}
function v46PoolBrief(d){
 var s=d.summary||{},q=d.quantity||{},m=d.meta||{},b=s.board_counts||{},r=s.role_counts||{};
 var total=Number(s.total)||0,ok=Number(s.ok)||0,rate=total?Math.round(ok/total*100):0;
 var stateTxt={under_min:'低于下限，必须补池',under:'低于目标，可补池',target:'数量达标',over_soft:'高于软上限，建议精简',over_max:'超过硬上限'}[q.state]||'--';
 var stateCls=v46PoolStateClass(q);
 var pct=Math.min(100,total/(Number(q.max)||20)*100),targetPct=(Number(q.target)||15)/(Number(q.max)||20)*100;
 var boardTxt='主板 '+ (b.main||0) +' · 创业板 '+ (b.gem||0) +' · 科创板 '+ (b.star||0) +' · 北交所 '+ (b.bse||0) +' · ETF/LOF '+ (b.etf||0) +' · 可转债 '+ (b.cb||0);
 var h='<div class="v46-pool-head"><div><div class="v46-pool-title">核心股票池 '+v46Badge(total+' / '+(q.target||15),stateCls)+'</div><div class="v46-pool-sub">'+esc(stateTxt)+' · 下限 '+ (q.min||10) +' · 软上限 '+ (q.soft_max||18) +' · 硬上限 '+ (q.max||20) +'</div></div><div class="v46-pool-progress"><div class="v46-pool-track"><i style="width:'+pct.toFixed(1)+'%"></i><em class="v46-pool-target" style="left:'+targetPct.toFixed(1)+'%"></em></div><span><i class="cur">当前 '+total+'</i><i class="goal" style="left:'+targetPct.toFixed(1)+'%">目标 '+ (q.target||15) +'</i><i class="max">硬上限 '+ (q.max||20) +'</i></span></div></div>';
 h+='<div class="v46-kpis v46-pool-kpis">'+v46Kpi('池内标的',total)+v46Kpi('健康率',rate+'%',rate>=90?'ok':(rate>=70?'warn':'danger'))+v46Kpi('平均入选分',s.avg_selection==null?'--':s.avg_selection,s.avg_selection>=75?'ok':'warn')+v46Kpi('结构覆盖',[b.main,b.gem,b.star,b.bse].filter(function(x){return Number(x)>0}).length+'/4')+v46Kpi('最近交易日',d.expected_day||'--')+v46Kpi('快照时段',mktAdminSession(d.session))+'</div>';
 h+='<div class="v46-pool-chips"><span class="v46-pool-chip">'+esc(boardTxt)+'</span><span class="v46-pool-chip">核心 <b>'+ (r.core||0) +'</b></span><span class="v46-pool-chip">观察 <b>'+ (r.watch||0) +'</b></span><span class="v46-pool-chip">候补 <b>'+ (r.reserve||0) +'</b></span><span class="v46-pool-chip">风险 <b>'+ (r.risk||0) +'</b></span></div>';
 $('v46PoolBrief').innerHTML=v46Section('池况与结构',h,'数量约束仅用于运营，不改变交易资格');
 $('v46PoolMeta').innerHTML='共 <b>'+fmt(s.total||0,0)+'</b> 只 · 期望交易日 '+esc(d.expected_day||'--')+' · 快照 '+esc(d.quote_as_of||m.as_of||'--')+' · 新鲜度 '+esc(mktAdminFresh(m.freshness_sec))+' · 数据源 '+esc(d.quote_source||m.source||'--');
 var formQty=$('v46PoolFormQty');if(formQty)formQty.innerHTML=v46PoolQtyText(q);
}
function v46PoolRules(d){
 var rules=d.rules||{},q=d.quantity||{},adm=rules.admission||[];
 var hard='',soft='';
 adm.forEach(function(x){var li='<li class="'+(x.hard?'hard':'warn')+'">'+esc(x.label)+'</li>';if(x.hard)hard+=li;else soft+=li});
 var roleText='<li>核心：池内评分前 1/3 且 ≥80，优先配置</li><li>观察：中间 1/3 且 ≥65，重点跟踪</li><li>候补：后 1/3 或低于阈值，保留覆盖</li><li>风险：缺失或健康 &lt;60，先修复数据</li>';
 var h='<div class="v46-pool-rule-grid">';
 h+='<div class="v46-pool-rule"><h4>入选硬门槛 '+v46Badge('HARD','danger')+'</h4><ul>'+hard+'</ul><div class="meta">硬门槛不满足时禁止入池；快照、ST、停牌、价格由服务端二次校验。</div></div>';
 h+='<div class="v46-pool-rule"><h4>质量与趋势 '+v46Badge('SOFT','warn')+'</h4><ul>'+soft+'</ul><div class="meta">软门槛不直接拒绝，但会扣减健康分与入选分；需在池内持续修复。</div></div>';
 h+='<div class="v46-pool-rule"><h4>数量与展示 '+v46Badge('RULE','')+'</h4><ul><li>目标 '+ (q.target||15) +' 只；低于 '+ (q.min||10) +' 只必须补池</li><li>高于 '+ (q.soft_max||18) +' 只提示精简，达到 '+ (q.max||20) +' 只拒绝新增</li><li>评分 = 健康 45 + 流动性 25 + 趋势 15 + 时效 10 + 稳定 5</li></ul><div class="meta">'+esc(rules.quantity_note||'')+'<br>'+esc(rules.display_note||'')+' · 规则版本 '+esc(rules.version||'--')+'</div></div>';
 h+='<div class="v46-pool-rule"><h4>角色分层 '+v46Badge('ROLE','')+'</h4><ul>'+roleText+'</ul><div class="meta">角色只影响运营优先级与展示排序，不改变 AI 可交易范围；风险角色优先修复数据。</div></div>';
 h+='</div>';
 $('v46PoolRules').innerHTML=v46Section('选股与数量规则',h,'评分与角色只影响运营优先级，不改变 AI 可交易范围');
}
function v46PoolRenderTable(){
 var items=v46State.poolItems||[],role=($('v46PoolRole')||{}).value||'',board=($('v46PoolBoard')||{}).value||'';
 items=items.filter(function(x){return (!role||x.role===role)&&(!board||x.board===board)});
 var count=$('v46PoolCount');if(count)count.innerText='显示 '+items.length+' / 池内 '+((v46State.poolData||{}).summary||{}).total+' 只';
 var table=v46Table(['代码 / 名称','角色 / 板块','现价 / 涨跌','20日均额','20日趋势','健康 / 日线','入选评分','操作'],items,function(x){
  var price=x.price==null?'--':fmt(x.price,2),pct=x.pct==null?null:Number(x.pct),pctTxt=pct==null?'--':(pct>0?'+':'')+fmt(pct,2)+'%',pctCls=pct==null?'mkt-flat':(pct>0?'mkt-up':(pct<0?'mkt-down':'mkt-flat'));
  var ret=x.ret20==null?null:Number(x.ret20),retTxt=ret==null?'--':(ret>0?'+':'')+fmt(ret,1)+'%',retCls=ret==null?'mkt-flat':(ret>0?'mkt-up':(ret<0?'mkt-down':'mkt-flat'));
  var score=Number(x.health_score)||0,hcls=score>=90?'ok':(score>=60?'warn':'danger');
  return '<tr><td><span class="mono">'+esc(x.code)+'</span><div class="v46-pool-subcell" title="'+esc(x.name||'')+'">'+esc(x.name||'--')+'</div></td><td>'+v46PoolRoleBadge(x.role)+'<div class="v46-pool-subcell">'+esc(boardLabel(x.board))+'</div></td><td><span class="mono">'+esc(price)+'</span><div class="v46-pool-subcell '+pctCls+'">'+esc(pctTxt)+'</div></td><td class="mono">'+esc(v46PoolMoney(x.avg_amount_20))+'</td><td class="mono '+retCls+'">'+esc(retTxt)+'</td><td title="'+esc(x.health_issues||'')+'">'+v46Badge(score+' '+(x.health_grade||'--'),hcls)+'<div class="v46-pool-subcell'+(x.stale?' warn':'')+'">'+esc(x.bar_count||0)+' 根 · '+esc(x.latest_bar||'--')+'</div></td><td title="'+esc(x.selection_reason||'')+'">'+v46PoolGradeBadge(x.selection_score,x.selection_grade)+'<div class="v46-pool-subcell">#'+esc(x.pool_rank||'--')+'</div></td><td><div class="v46-pool-actions"><button class="btn mini" onclick="v46StockDetail(\''+esc(x.code)+'\')">详情</button><button class="btn mini danger" onclick="v46PoolDelete(\''+esc(x.code)+'\',false)">移出</button></div></td></tr>'});
 $('v46PoolBox').innerHTML=table;
}
async function v46PoolLoad(){
 var token=++v46State.poolLoadToken;
 var q=($('v46PoolQ')||{}).value||'',health=($('v46PoolHealth')||{}).value||'';
 try{var d=await api('/api/admin/v46/market/pool?'+new URLSearchParams({q:q,health:health}).toString());if(token!==v46State.poolLoadToken)return;
  v46State.poolData=d;v46State.poolItems=d.items||[];
  v46PoolBrief(d);v46PoolRules(d);v46PoolRenderTable();
 }catch(e){var box=$('v46PoolBox');if(box)box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function v46PoolCandidates(){
 var token=++v46State.poolCandToken,box=$('v46PoolCandidates');if(!box)return;
 try{var d=await api('/api/admin/v46/market/pool/candidates?limit=10');if(token!==v46State.poolCandToken)return;var items=d.items||[],meta=$('v46PoolCandMeta');
  if(meta)meta.innerText='快照 '+(d.as_of||'--')+' · 初筛 '+items.length+' 只 · 不替代入池校验';
  if(!items.length){box.innerHTML='<div class="v46-empty">当前快照没有满足初筛条件的候选</div>';return}
  var table=v46Table(['#','代码 / 名称','现价 / 涨跌','成交额','换手 / PE','初筛分','理由 / 风险','操作'],items,function(x){var pct=Number(x.pct)||0,cls=pct>0?'mkt-up':(pct<0?'mkt-down':'mkt-flat');
   return '<tr><td class="mono">'+esc(x.rank)+'</td><td><span class="mono">'+esc(x.code)+'</span><div class="v46-pool-subcell" title="'+esc((x.name||'--')+' · '+boardLabel(x.board))+'">'+esc(x.name||'--')+' · '+esc(boardLabel(x.board))+'</div></td><td><span class="mono">'+esc(fmt(x.price,2))+'</span><div class="v46-pool-subcell '+cls+'">'+esc((pct>0?'+':'')+fmt(pct,2))+'%</div></td><td class="mono">'+esc(v46PoolMoney(x.amount))+'</td><td class="mono">'+esc(fmt(x.turnover,1))+'%<div class="v46-pool-subcell">PE '+esc(fmt(x.pe,1))+'</div></td><td>'+v46PoolGradeBadge(x.score,x.grade)+'</td><td><div class="v46-pool-reason" title="'+esc((x.reasons||'')+(x.risk?' · '+x.risk:''))+'">'+esc(x.reasons||'--')+'</div>'+(x.risk?'<div class="v46-pool-subcell" style="color:#ffd28a">'+esc(x.risk)+'</div>':'')+'</td><td><button class="btn mini" onclick="v46PoolUseCandidate(\''+esc(x.code)+'\')">带入校验</button></td></tr>'});
  box.innerHTML=table+'<div class="hint" style="margin-top:7px">'+esc(d.note||'')+'</div>';
 }catch(e){if(box)box.innerHTML='<div class="v46-empty">'+esc(e.message)+'</div>'}
}
function v46PoolFilter(){v46PoolRenderTable()}
function v46PoolUseCandidate(code){var b=$('v46PoolAdd');if(b){b.hidden=false;b.scrollIntoView({behavior:'smooth',block:'start'})}var c=$('v46PoolCode');if(c)c.value=code;v46PoolValidate()}

async function v46PoolValidate(){
 var code=(($('v46PoolCode')||{}).value||'').trim();if(!code)return toast('请输入股票代码',true);
 var btn=$('v46PoolAddBtn');if(btn)btn.disabled=true;
 try{var d=await api('/api/admin/v46/market/pool/validate',{method:'POST',body:{code:code}});var c=d.candidate||{},checks=d.checks||[];
  $('v46PoolName').value=c.name||'';
  var boardEl=$('v46PoolBoard2');if(boardEl)boardEl.value=c.board||'main';
  $('v46PoolLimit').value=(Number(c.limit_pct||0)*100).toFixed(0);
  var blocked=checks.some(function(x){return x.status==='block'}),exists=Number(c.already_exists||0)>0;
  var labels={pass:'通过',warn:'提示',block:'拒绝',pending:'待同步'};
  $('v46PoolChecks').innerHTML=checks.map(function(x){return '<span class="v46-pool-check '+esc(x.status||'hidden')+'" title="'+esc(x.detail||'')+'">'+esc(labels[x.status]||'检查')+' · '+esc(x.label||'')+'</span>'}).join('');
  var warnings=(d.warnings||[]).join('、'),q=d.quantity||{};
  $('v46PoolCandidate').innerHTML=(exists?'该代码已在股票池，无需重复添加。':'已校验：'+esc(c.name||'--')+' · '+esc(boardLabel(c.board))+' · 现价 '+esc(fmt(c.price,2))+' · 涨跌 '+esc((Number(c.pct)>0?'+':'')+fmt(c.pct,2))+'%'+(warnings?' · 提示：'+esc(warnings):''))+'<div class="v46-pool-subcell">'+esc(checks.map(function(x){return x.label+'：'+(x.detail||labels[x.status]||'')}).join('；'))+'</div>';
  var formQty=$('v46PoolFormQty');if(formQty)formQty.innerHTML=v46PoolQtyText(q);
  if(btn)btn.disabled=blocked||exists;
  v46State.poolCandidate=(blocked||exists)?null:c;
 }catch(e){v46State.poolCandidate=null;var hint=$('v46PoolCandidate');if(hint)hint.innerText=e.message;var checksBox=$('v46PoolChecks');if(checksBox)checksBox.innerHTML='';toast(e.message,true)}
}
async function v46PoolAdd(){
 var c=v46State.poolCandidate;if(!c||!c.code)return toast('请先校验代码',true);
 var boardEl=$('v46PoolBoard2');
 var body={code:c.code,name:(($('v46PoolName')||{}).value||'').trim(),board:(boardEl&&boardEl.value)||'main',status:c.status||'normal',limit_pct:(parseFloat(($('v46PoolLimit')||{}).value)||10)/100,is_st:!!c.is_st,confirm:true};
 try{var r=await api('/api/admin/v46/market/pool/add',{method:'POST',body:body});toast('已加入股票池：'+r.code+'，当前 '+((r.quantity||{}).total||'--')+' 只');v46State.poolCandidate=null;var f=$('v46PoolAdd');if(f)f.hidden=true;v46PoolLoad();v46PoolCandidates()}catch(e){toast(e.message,true)}
}
async function v46PoolDelete(code,back){
 try{var d=await api('/api/admin/v46/market/pool/delete',{method:'POST',body:{code:code,confirm:false}});
  if(d.blocked)return toast('存在持仓，禁止移出股票池',true);
  var imp=d.impact||{},q=d.quantity||{};
  if(!confirm('移出 '+code+'？\n当前 '+ (q.total||'--') +' 只 / 下限 '+ (q.min||10) +' 只\n影响面：持仓 '+ (imp.positions||0) +' / 历史挂单 '+ (imp.orders||0) +' / 自选 '+ (imp.watchlist||0) +'\n自选关联将一并清理，日线历史保留。'))return;
  var r=await api('/api/admin/v46/market/pool/delete',{method:'POST',body:{code:code,confirm:true}});
  toast('已移出股票池，清理自选 '+ (r.watchlist_removed||0) +' 条，当前 '+((r.quantity||{}).total||'--')+' 只');
  if(back)v46Tab('market','stocks',document.querySelector('#v46tabs-market .v46-tab[data-tab=stocks]'));else{v46PoolLoad();v46PoolCandidates()}
 }catch(e){toast(e.message,true)}
}
function v46Spark(bars){if(!bars||bars.length<2)return '<span class="hint">K线不足</span>';var isObj=typeof bars[0]==='object'&&bars[0]!==null;var values=bars.map(function(b){return isObj?(Number(b.close)||0):Number(b||0)});var w=560,h=100,min=Math.min.apply(null,values),max=Math.max.apply(null,values),span=max-min||1;var pts=values.map(function(v,i){return (i/(values.length-1)*w).toFixed(1)+','+(h-(v-min)/span*h).toFixed(1)}).join(' ');var n=values.length,slotW=n>1?w/(n-1):w,hits='';for(var i=0;i<n;i++){var dt=isObj&&bars[i].date?String(bars[i].date):('第 '+(i+1)+' 日');var tip='<b>'+esc(dt)+'</b><br>收盘：'+esc(fmt(values[i],2));var hx=Math.max(0,Math.min(w-slotW,i/(n-1)*w-slotW/2));hits+='<rect class="chart-hit" x="'+hx.toFixed(1)+'" y="0" width="'+Math.max(4,slotW).toFixed(1)+'" height="'+h+'" data-chart-tip="'+esc(tip)+'"/>'}return '<svg viewBox="0 0 '+w+' '+h+'" style="width:100%;height:110px;background:#0b1524;border:1px solid #1d3550;border-radius:8px"><polyline fill="none" stroke="#5de0c0" stroke-width="2" points="'+pts+'" pointer-events="none"/>'+hits+'</svg>'}
async function v46StockDetail(code){
 try{var d=await api('/api/admin/v46/stock?code='+encodeURIComponent(code));var m=d.meta||{},imp=d.impact||{},hp=d.health||{},bars=(d.bars||[]).slice().reverse(),vals=bars.map(function(b){return Number(b.close)||0});
  var hs=Number(hp.health_score)||0,hc=hs>=90?'ok':(hs>=60?'warn':'danger');
  var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46Tab(\'market\',\'stocks\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=stocks]\'))">← 返回股票池</button><button class="btn mini" onclick="v46EditStock(\''+esc(code)+'\')">编辑主数据</button><button class="btn mini" onclick="v46SyncStock(\''+esc(code)+'\')">定向同步</button><button class="btn mini danger" onclick="v46PoolDelete(\''+esc(code)+'\',true)">移出股票池</button></div>';
  h+='<div class="v46-kpis">'+v46Kpi('代码',code)+v46Kpi('名称',m.name||'--')+v46Kpi('板块',boardLabel(m.board))+v46Kpi('涨跌停',fmt((Number(m.limit_pct)||0)*100,0)+'%')+v46Kpi('健康分',hs+' '+(hp.health_grade||'--'),hc)+v46Kpi('持仓账户',imp.positions)+v46Kpi('历史挂单',imp.orders)+v46Kpi('自选',imp.watchlist)+'</div><div class="hint">健康问题：'+esc(hp.health_issues||'--')+'</div>';
  h+=v46Section('收盘价走势（近 '+bars.length+' 日）',v46Spark(bars));
  h+=v46Section('最近日线',v46Table(['日期','开','高','低','收','量','额'],bars.slice(-30).reverse(),function(b){return '<tr><td class="mono">'+esc(b.date)+'</td><td class="mono">'+fmt(b.open,2)+'</td><td class="mono">'+fmt(b.high,2)+'</td><td class="mono">'+fmt(b.low,2)+'</td><td class="mono">'+fmt(b.close,2)+'</td><td class="mono">'+fmt(b.volume,0)+'</td><td class="mono">'+fmt(b.amount,0)+'</td></tr>'}));
  h+=v46Section('持仓关联',v46Table(['用户','股数','成本','现价','市值','盈亏%'],d.positions||[],function(p){return '<tr><td>'+esc(p.username||'--')+'</td><td class="mono">'+(p.shares||0)+'</td><td class="mono">'+fmt(p.avg_cost,2)+'</td><td class="mono">'+fmt(p.current_price,2)+'</td><td class="mono">¥'+fmt(p.market_value,0)+'</td><td class="mono">'+fmt(p.profit_pct,2)+'%</td></tr>'}));
  h+=v46Section('历史挂单',v46Table(['ID','用户','方向','股数','限价','状态','创建'],d.orders||[],function(o){return '<tr><td class="mono">#'+o.id+'</td><td>'+esc(o.username||'--')+'</td><td>'+esc(sideLabel(o.side))+'</td><td class="mono">'+(o.shares||0)+'</td><td class="mono">'+fmt(o.limit_price,2)+'</td><td>'+v46StatusBadge(o.status)+'</td><td class="mono">'+esc(fmtTime(o.created_at))+'</td></tr>'}));
  h+=v46Section('公司行为',v46Table(['除权日','类型','每股现金','送转'],d.actions||[],function(a){return '<tr><td class="mono">'+esc(a.ex_date)+'</td><td>'+esc(corporateTypeLabel(a.type))+'</td><td class="mono">'+fmt(a.cash_per_share,4)+'</td><td class="mono">'+fmt(a.share_ratio,4)+'</td></tr>'}));
  $('v46panel-market').innerHTML=h;
 }catch(e){v46Error($('v46panel-market'),e)}
}
async function v46SyncStock(code){if(!confirm('从行情源定向同步 '+code+' 的日线与公司行为？'))return;try{var r=await api('/api/admin/v46/sync-stock',{method:'POST',body:{code:code}});toast('同步完成：日线 '+r.bars+'，公司行为 '+r.actions);v46StockDetail(code)}catch(e){toast(e.message,true)}}
async function v46EditStock(code){try{var d=await api('/api/admin/v46/stock?code='+encodeURIComponent(code));var m=d.meta||{};var name=prompt('股票名称',m.name||'');if(name===null)return;var board=prompt('板块 main/gem/star/bse',m.board||'main');if(board===null)return;var lp=prompt('涨跌停比例（小数，如 0.10）',(Number(m.limit_pct)||0.1).toFixed(2));if(lp===null)return;var status=prompt('状态 normal/suspended/delisted',m.status||'normal');if(status===null)return;var st=prompt('是否 ST（1=是，0=否）',m.is_st?'1':'0');if(st===null)return;var body={code:code,name:name,board:board,limit_pct:parseFloat(lp)||0.1,status:status,is_st:st==='1'};var r=await api('/api/admin/v46/stock-meta',{method:'POST',body:Object.assign({confirm:false},body)});if(r&&r.impact){if(!confirm('影响面：持仓 '+r.impact.positions+' / 历史挂单 '+r.impact.orders+' / 自选 '+r.impact.watchlist+'，确认保存？'))return;await api('/api/admin/v46/stock-meta',{method:'POST',body:Object.assign({confirm:true},body)});toast('主数据已保存');v46StockDetail(code)}}catch(e){toast(e.message,true)}}
async function v46LinkPanel(panel){
 try{var d=await api('/api/admin/v46/trading');panel.innerHTML=v46Section('成交链路（订单/决策/来源）',v46Table(['时间','用户','代码','方向','股数','价格','金额','来源','订单','决策','操作'],d.items||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.time))+'</td><td>'+esc(t.username||'--')+'</td><td class="mono">'+esc(t.code)+'</td><td>'+esc(sideLabel(t.side))+'</td><td class="mono">'+(t.shares||0)+'</td><td class="mono">'+fmt(t.price,2)+'</td><td class="mono">¥'+fmt(t.amount,0)+'</td><td>'+v46Badge(t.source||'--')+'</td><td class="mono">'+(t.order_id||0)+'</td><td class="mono">'+(t.decision_id||0)+'</td><td><button class="btn mini" onclick="v46TradeDetail('+(t.id||0)+')">详情</button></td></tr>'}),'共 '+d.total+' 笔');}catch(e){v46Error(panel,e)}
}
async function v46TradeDetail(id){if(!id)return toast('旧成交无主键',true);try{var d=await api('/api/admin/v46/trade?id='+id);var t=d.trade||{},o=d.order||{},x=d.decision||{};var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46Tab(\'trading\',\'link\',document.querySelector(\'#v46tabs-trading .v46-tab[data-tab=link]\'))">← 返回成交链路</button></div>';h+='<div class="v46-kpis">'+v46Kpi('成交','#'+t.id)+v46Kpi('用户',t.username||'--')+v46Kpi('代码',t.code)+v46Kpi('方向',sideLabel(t.side))+v46Kpi('金额','¥'+fmt(t.amount,2))+'</div>';h+=v46Section('成交','<pre class="v46-json">'+esc(JSON.stringify(t,null,2))+'</pre>')+v46Section('订单',o.id?'<pre class="v46-json">'+esc(JSON.stringify(o,null,2))+'</pre>':'<div class="v46-empty">无关联订单</div>')+v46Section('决策',x.id?'<pre class="v46-json">'+esc(JSON.stringify(x,null,2))+'</pre>':'<div class="v46-empty">无关联决策</div>');$('v46panel-trading').innerHTML=h}catch(e){v46Error($('v46panel-trading'),e)}}
async function v46AIEffect(panel){
 try{var d=await api('/api/admin/v46/ai-effect');var rows=d.items||[];var n1=rows.filter(function(x){return x.c1_ret!=null}).length;var avg=function(k){var a=rows.map(function(x){return x[k]}).filter(function(v){return typeof v==='number'});return a.length?a.reduce(function(s,v){return s+v},0)/a.length:0};
 panel.innerHTML='<div class="v46-kpis">'+v46Kpi('样本',rows.length)+v46Kpi('1日可评估',n1)+v46Kpi('1日均值',fmt(avg('c1_ret'),2)+'%')+v46Kpi('3日均值',fmt(avg('c3_ret'),2)+'%')+v46Kpi('5日均值',fmt(avg('c5_ret'),2)+'%')+'</div>'+v46Section('决策后价格效果（按决策方向）',v46Table(['时间','用户','代码','动作','决策价','1日','3日','5日'],rows,function(x){var cell=function(k){var v=x[k];if(typeof v!=='number')return '--';return '<span style="color:'+(v>=0?'#72e8c4':'#ff9ba5')+'">'+fmt(v,2)+'%</span>'};return '<tr><td class="mono">'+esc(x.date)+'</td><td>'+esc(x.username||'--')+'</td><td class="mono">'+esc(x.code)+'</td><td>'+esc(x.action)+'</td><td class="mono">'+fmt(x.price,2)+'</td><td class="mono">'+cell('c1_ret')+'</td><td class="mono">'+cell('c3_ret')+'</td><td class="mono">'+cell('c5_ret')+'</td></tr>'}),'最多 200 条，收益按未来收盘价抽样');}catch(e){v46Error(panel,e)}
}
async function v46RankReview(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input" type="date" id="v46RankDate" value="'+esc(v46State.rankDate||'')+'"><button class="btn primary" onclick="v46LoadRankReview()">加载日期</button><button class="btn mini primary" onclick="v46RunSettle()">结算今日榜单</button><button class="btn mini" onclick="v46ExportRanks()">导出榜单</button><span class="hint">异常复核会写入 rank_anomaly_reviews</span></div><div id="v46RankBox"><div class="v46-empty">加载中…</div></div>';
 v46LoadRankReview();
}
async function v46LoadRankReview(){
 var date=($('v46RankDate')||{}).value||'';v46State.rankDate=date;
 try{var d=await api('/api/admin/v46/ranks'+(date?'?date='+encodeURIComponent(date):''));var s=d.summary||{};var dates=(d.dates||[]).map(function(x){return '<option value="'+esc(x.date)+'"'+(x.date===s.selected_date?' selected':'')+'>'+esc(x.date)+'（'+x.participants+' 人 / 异常 '+x.abnormal+'）</option>'}).join('');
  $('v46RankBox').innerHTML='<div class="v46-kpis">'+v46Kpi('选中日期',s.selected_date||'--')+v46Kpi('上榜',s.rows)+v46Kpi('异常',s.anomalies,s.anomalies?'danger':'ok')+v46Kpi('待复核',s.pending_reviews,s.pending_reviews?'warn':'ok')+'</div>'+v46Section('日期分布','<div class="v46-toolbar"><select class="input" onchange="document.getElementById(\'v46RankDate\').value=this.value;v46LoadRankReview()">'+dates+'</select></div>'+v46Table(['排名','用户','资产','当日收益','异常'],d.latest||[],function(r){return '<tr><td class="mono">#'+(r.rank||'--')+'</td><td>'+esc(r.username||'--')+'</td><td class="mono">¥'+fmt(r.equity,0)+'</td><td class="mono">'+fmt(r.day_return,2)+'%</td><td>'+(Number(r.abnormal)===1?'<span class="v46-badge danger">异常</span>':'<span class="v46-badge ok">正常</span>')+'</td></tr>'}))+v46Section('异常榜单',v46Table(['日期','用户','资产','当日收益','排名','复核状态','备注','操作'],d.anomalies||[],function(r){return '<tr><td class="mono">'+esc(r.date)+'</td><td>'+esc(r.username||'--')+'</td><td class="mono">¥'+fmt(r.equity,0)+'</td><td class="mono">'+fmt(r.day_return,2)+'%</td><td class="mono">#'+(r.rank||'--')+'</td><td>'+v46StatusBadge(r.review_status)+'</td><td>'+esc(r.review_note||'--')+'</td><td><button class="btn mini" onclick="v46ReviewRank(\''+esc(r.date)+'\','+(r.user_id||0)+')">复核</button></td></tr>'}));
 }catch(e){$('v46RankBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function v46ExportRanks(){var d=($('v46RankDate')||{}).value||v46State.rankDate||'';window.open('/api/admin/v46/export?type=ranks&date='+encodeURIComponent(d),'_blank')}
async function v46ReviewRank(date,uid){var note=prompt('复核备注（确认正常/异常原因）','已核对，数据正常');if(note===null)return;try{await api('/api/admin/v46/rank-review',{method:'POST',body:{date:date,user_id:uid,code:'',status:'reviewed',note:note}});toast('复核已保存');v46Tab(v46View(),'review',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46RunSettle(){var d=($('v46RankDate')||{}).value||v46State.rankDate||'';if(!confirm('确认结算 '+(d||'今日')+' 榜单？结果会覆盖当日榜单。'))return;try{var r=await api('/api/admin/settle'+(d?'?date='+encodeURIComponent(d):''),{method:'POST'});toast('结算完成：'+(r.settled||0)+' 人');v46Tab(v46View(),'review',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46Backups(panel){
  try{var d=await api('/api/admin/v46/backups');panel.innerHTML='<div class="v46-toolbar"><button class="btn primary" onclick="v46MakeBackup()">生成并下载备份</button><span class="hint">备份包含数据库与脱敏配置，不含密钥/口令/日志；自动备份默认每日 02:00 生成并保留最近 14 份</span></div>'+v46Section('备份文件',v46Table(['文件','类型','大小','时间','SHA-256','操作'],d.items||[],function(x){return '<tr><td class="mono">'+esc(x.file)+'</td><td>'+esc(x.kind==='auto'?'自动':'手工')+'</td><td class="mono">'+fmt((x.size||0)/1024,1)+' KB</td><td class="mono">'+esc(fmtTime(x.modified))+'</td><td class="mono" title="'+esc(x.sha256)+'">'+esc((x.sha256||'').slice(0,16))+'…</td><td><button class="btn mini" onclick="v46DownloadBackup(\''+esc(x.file)+'\')">下载</button><button class="btn mini danger" onclick="v46DeleteBackup(\''+esc(x.file)+'\')">删除</button></td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46DownloadBackup(file){var a=document.createElement('a');a.href='/api/admin/backup/download?file='+encodeURIComponent(file);a.download=file;document.body.appendChild(a);a.click();a.remove()}
async function v46DeleteBackup(file){if(!confirm('确认删除备份 '+file+'？此操作不可恢复。'))return;var p=prompt('删除备份需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/backup-delete',{method:'POST',body:{file:file,admin_password:p}});toast('已删除');v46Tab('operations','backups',document.querySelector('#v46tabs-operations .v46-tab[data-tab=backups]'))}catch(e){toast(e.message,true)}}
async function v46MakeBackup(){try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败');var b=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(b);a.download=r.file;a.click();toast('备份已生成');v46Tab(v46View(),'backups',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46AuditPanel(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input search" id="v46AuditQ" placeholder="关键词 / 用户 / 详情"><select class="input" id="v46AuditSev"><option value="">全部等级</option><option value="info">info</option><option value="warn">warn</option><option value="danger">danger</option></select><input class="input" id="v46AuditFrom" type="date"><input class="input" id="v46AuditTo" type="date"><button class="btn primary" onclick="v46LoadAudit(1)">检索</button><button class="btn" onclick="v46Export(\'audit\')">导出当前页 CSV</button><button class="btn" onclick="v46AuditFullExport()">导出完整审计 CSV</button><button class="btn" onclick="v46AuditVerifyChain()">校验哈希链</button></div><div id="v46AuditBox"><div class="v46-empty">加载中…</div></div><div id="v46AuditChainBox"></div>';
 v46LoadAudit(1);
}
async function v46LoadAudit(page){
 var q=($('v46AuditQ')||{}).value||'',sev=($('v46AuditSev')||{}).value||'',from=($('v46AuditFrom')||{}).value||'',to=($('v46AuditTo')||{}).value||'';
 try{var d=await api('/api/admin/v46/audit?page='+page+'&page_size=50&q='+encodeURIComponent(q)+'&severity='+encodeURIComponent(sev)+'&from='+encodeURIComponent(from)+'&to='+encodeURIComponent(to));var pages=Math.max(1,Math.ceil((d.total||0)/50));v46State.auditPage=page;v46State.auditRows=d.items||[];
  $('v46AuditBox').innerHTML=v46Table(['时间','操作者','动作','等级','结果','目标','详情','操作'],d.items||[],function(a){return '<tr><td class="mono">'+esc(fmtTime(a.created_at))+'</td><td>'+esc(a.user||'system')+'</td><td>'+esc(a.action||'--')+'</td><td>'+v46Badge(a.severity||'info',a.severity==='danger'?'danger':(a.severity==='warn'?'warn':''))+'</td><td>'+esc(a.result||'--')+'</td><td>'+esc(a.target_username||((a.target_user_id||0)>0?'#'+a.target_user_id:'--'))+'</td><td>'+esc((a.detail||'--').slice(0,140))+'</td><td><button class="btn mini" onclick="v46AuditDetail('+a.id+')">差异</button></td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+(d.total||0)+' 条 · 第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadAudit('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadAudit('+(page+1)+')">下一页</button></div>';
 }catch(e){$('v46AuditBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function v46AuditDetail(id){var a=(v46State.auditRows||[]).filter(function(x){return Number(x.id)===Number(id)})[0];if(!a)return;var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46Tab(\'audit\',\'auditv2\',document.querySelector(\'#v46tabs-audit .v46-tab[data-tab=auditv2]\'))">← 返回审计检索</button></div>';h+='<div class="v46-kpis">'+v46Kpi('审计','#'+a.id)+v46Kpi('操作者',a.user||'system')+v46Kpi('等级',a.severity||'info')+v46Kpi('结果',a.result||'--')+'</div>';h+=v46Section('概要','<pre class="v46-json">'+esc(JSON.stringify({action:a.action,detail:a.detail,resource:a.resource,target_user_id:a.target_user_id,target_username:a.target_username,request_id:a.request_id,ip:a.ip,user_agent:a.user_agent,created_at:a.created_at},null,2))+'</pre>');h+=v46Section('变更前',v46PrettyJson(a.before_json))+v46Section('变更后',v46PrettyJson(a.after_json));$('v46panel-audit').innerHTML=h}
function v46AuditFullExport(){window.open('/api/admin/v46/audit-export?format=csv&limit=50000','_blank')}
async function v46AuditVerifyChain(){var box=$('v46AuditChainBox');if(box)box.innerHTML='<div class="v46-empty">正在校验审计哈希链…</div>';try{var d=await api('/api/admin/v46/audit-verify');if(box)box.innerHTML=v46Section('审计哈希链校验',(d.ok?'<div class="v46-note"><b style="color:#6ee7a8">哈希链完整，未发现篡改</b><div class="meta">共 '+fmt(d.total_rows,0)+' 条 · 已哈希 '+fmt(d.hashed_rows,0)+' 条 · 历史未哈希 '+fmt(d.legacy_rows,0)+' 条 · 链头 '+esc((d.head_hash||'--').slice(0,24))+'… · 校验时间 '+esc(fmtTime(d.checked_at))+'</div></div>':'<div class="v46-note"><b style="color:#ff9ba5">发现异常：记录 #'+esc(d.broken_id)+'</b><div class="meta">'+esc(d.broken_msg||'')+' · 校验时间 '+esc(fmtTime(d.checked_at))+'</div></div>'));if(!d.ok)toast('审计哈希链异常：#'+d.broken_id,true)}catch(e){if(box)box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>';toast(e.message,true)}}
function v46PrettyJson(raw){if(!raw)return '<div class="v46-empty">无快照</div>';try{return '<pre class="v46-json">'+esc(JSON.stringify(JSON.parse(raw),null,2))+'</pre>'}catch(e){return '<pre class="v46-json">'+esc(raw)+'</pre>'}}
async function v46LogsPanel(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input search" id="v46LogQ" placeholder="关键词 / 来源"><select class="input" id="v46LogLevel"><option value="">全部等级</option><option value="error">error</option><option value="warn">warn</option><option value="info">info</option></select><select class="input" id="v46LogStatus"><option value="">全部状态</option><option value="open">未处理</option><option value="resolved">已处理</option></select><button class="btn primary" onclick="v46LoadLogs(1)">检索</button><button class="btn" onclick="v46Export(\'logs\')">导出 CSV</button></div><div id="v46LogBox"><div class="v46-empty">加载中…</div></div>';
 v46LoadLogs(1);
}
async function v46LoadLogs(page){
 var q=($('v46LogQ')||{}).value||'',lv=($('v46LogLevel')||{}).value||'',st=($('v46LogStatus')||{}).value||'';
 try{var d=await api('/api/admin/v46/logs?page='+page+'&page_size=50&q='+encodeURIComponent(q)+'&level='+encodeURIComponent(lv)+'&status='+encodeURIComponent(st));var pages=Math.max(1,Math.ceil((d.total||0)/50));
  $('v46LogBox').innerHTML=v46Table(['时间','等级','分类','来源','消息','处理'],d.items||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td>'+v46Badge(x.level||'info',x.level==='error'?'danger':(x.level==='warn'?'warn':''))+'</td><td>'+esc(x.category||'--')+'</td><td>'+esc(x.source||'--')+'</td><td>'+esc((x.message||'--').slice(0,120))+'</td><td>'+(x.resolved_at?'<span class="v46-badge ok">已处理</span>':'<button class="btn mini" onclick="v46ResolveLog('+x.id+')">标记处理</button>')+'</td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+(d.total||0)+' 条 · 第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadLogs('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadLogs('+(page+1)+')">下一页</button></div>';
 }catch(e){$('v46LogBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function v46ResolveLog(id){var note=prompt('处理说明','已处理');if(note===null)return;try{await api('/api/admin/v46/log-resolve',{method:'POST',body:{id:id,note:note}});toast('已标记处理');v46LoadLogs(1)}catch(e){toast(e.message,true)}}
function sysGoTab(id){if(id==='security'){showView('audit');var sb=v46TabButton('audit','security');if(sb)v46Tab('audit','security',sb);return}if(id==='versions'){showView('system');var cb=v46TabButton('system','config');if(cb)v46Tab('system','config',cb);sysCfgOpenVersions();return}if(id==='diagnostics'){sysShowDiag();return}var b=v46TabButton('system',id);if(b)v46Tab('system',id,b)}
function openLLMConfig(){
  showView('system');
  var tries=0;
  (function go(){
    var tab=v46TabButton('system','config');
    if(tab)v46Tab('system','config',tab);
    var t=document.querySelector('#sysCfgTabs .v46-tab[data-tab="llm"]');
    if(t){t.click();return}
    if(tries++<30)setTimeout(go,100);
  })();
}
function sysTime(s){if(!s)return '--';var d=new Date(s);if(isNaN(d.getTime()))return String(s).replace('T',' ').slice(0,19);return d.toLocaleString('zh-CN',{hour12:false})}
function sysBytes(n){n=Number(n)||0;if(n<1024)return n+' B';if(n<1048576)return (n/1024).toFixed(1)+' KB';if(n<1073741824)return (n/1048576).toFixed(1)+' MB';return (n/1073741824).toFixed(2)+' GB'}
function sysRows(rows){return rows.map(function(x){return '<div><b>'+esc(x[0])+'</b><span class="mono">'+esc(x[1]==null?'--':x[1])+'</span></div>'}).join('')}
function sysSetKpi(id,text,cls){var el=$(id);if(!el)return;el.innerText=text;el.className=cls||''}
function sysCheckStatus(d,id){var c=(d.checks||[]).filter(function(x){return x.id===id})[0];return c?c.status:'info'}
function sysBadgeCls(s){return s==='ok'?'ok':(s==='warn'?'warn':(s==='danger'?'danger':''))}
var sysFitTimer=0;
function sysFitHealthHeight(){
 var ref=$('sysRuntime'),box=$('sysChecks');
 if(!ref||!box||!ref.offsetParent||!box.offsetParent)return;
 var h=ref.scrollHeight;
 if(h>0)box.style.height=h+'px';
}
window.addEventListener('resize',function(){clearTimeout(sysFitTimer);sysFitTimer=setTimeout(sysFitHealthHeight,120)});
async function sysLoadOverview(){
 try{var d=await api('/api/admin/v46/system-overview');state.sysOverview=d;
  sysSetKpi('sysKVersion','v'+d.version,'ok');
  var fresh=d.stats.latest_bar_date||'--';sysSetKpi('sysKFresh',fresh,sysBadgeCls(sysCheckStatus(d,'freshness')));
  var cv=d.config.versions?('v'+(d.config.version||0)+' · '+d.config.versions+' 版'):'无快照';sysSetKpi('sysKConfig',cv,d.config.versions?'ok':'warn');
  var bh=Number(d.backup.age_hours);var bt=d.backup.count?(bh<24?bh.toFixed(1)+' 小时':(bh/24).toFixed(1)+' 天'):'无备份';sysSetKpi('sysKBackup',bt,d.backup.count?(bh>168?'warn':'ok'):'danger');
  var oa=Number(d.stats.open_alerts)||0;sysSetKpi('sysKAlerts',oa+' 条',oa?'danger':'ok');
  $('sysChecks').innerHTML=(d.checks||[]).map(function(c){return '<div class="sys-check"><span class="v46-badge '+sysBadgeCls(c.status)+'">'+esc(c.status==='ok'?'正常':(c.status==='warn'?'注意':(c.status==='danger'?'异常':'提示')))+'</span><div><b>'+esc(c.label)+'</b><div class="meta">'+esc(c.detail||'')+'</div></div></div>'}).join('');
  var sm=d.summary||{};
  $('sysRuntime').innerHTML=sysRows([
   ['服务版本','v'+d.runtime.version+' · '+d.runtime.go_version],
   ['健康汇总',(sm.ok||0)+' 正常 · '+(sm.info||0)+' 提示 · '+(sm.warn||0)+' 注意 · '+(sm.danger||0)+' 异常'],
   ['运行时长',d.runtime.uptime],
   ['系统平台',d.runtime.os+'/'+d.runtime.arch+' · PID '+d.runtime.pid],
   ['协程 / GC',d.runtime.goroutines+' 个 · '+d.runtime.num_gc+' 次'],
   ['内存占用','堆 '+sysBytes(d.runtime.heap_alloc)+' / 系统 '+sysBytes(d.runtime.heap_sys)],
   ['启动时间',sysTime(d.runtime.started_at)],
   ['数据生成',sysTime(d.generated_at)],
   ['数据库',d.db.path],
   ['数据库体积',sysBytes(d.db.size)+(d.db.wal_size?' · WAL '+sysBytes(d.db.wal_size):'')+' · schema '+d.db.schema_version]
  ]);
  $('sysStats').innerHTML=sysRows([
   ['用户 / 管理员',d.stats.members+' / '+d.stats.admins+' · 禁用 '+d.stats.disabled_users],
   ['候选池 / 日线',d.stats.stocks+' 支 / '+fmt(d.stats.bars,0)+' 根'],
   ['最新 K 线',d.stats.latest_bar_date||'--'],
   ['最新交易日',d.stats.latest_trade_day||'--'],
   ['今日成交 / 决策',d.stats.today_trades+' / '+d.stats.today_decisions],
   ['负现金账户',d.stats.negative_cash+' 户'],
   ['最近行情同步',sysTime(d.stats.last_sync_at)],
   ['最近后台任务',sysTime(d.stats.last_job_at)],
   ['审计 / 系统日志',fmt(d.stats.audit_logs,0)+' / '+fmt(d.stats.system_logs,0)]
  ]);
  $('sysConfigInfo').innerHTML=sysRows([
   ['配置文件',d.config.path],
   ['配置体积',sysBytes(d.config.size)+' · 修改 '+sysTime(d.config.modified)],
   ['配置版本','v'+(d.config.version||0)+' · 共 '+d.config.versions+' 个快照'],
   ['最近配置变更',sysTime(d.config.last_at)],
   ['备份目录（自动/手工）','backups/'],
   ['最近备份',d.backup.latest_path?d.backup.latest_path+' · '+sysBytes(d.backup.latest_size):'--'],
   ['备份时间',sysTime(d.backup.latest_at)],
   ['备份总量',(d.backup.count||0)+' 份 · '+sysBytes(d.backup.total_size)]
  ]);
  requestAnimationFrame(sysFitHealthHeight);
 }catch(e){$('sysChecks').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function sysQuickSync(){if(!confirm('立即同步行情、交易日历与公司行为？'))return;try{var r=await api('/api/admin/sync',{method:'POST'});toast(r.pending?'同步仍在后台进行':'同步完成：'+(r.codes||0)+' 支');await sysLoadOverview()}catch(e){toast(e.message,true)}}
async function sysQuickSettle(){if(!confirm('立即结算今日榜单？'))return;try{var r=await api('/api/admin/settle',{method:'POST'});toast('结算完成：'+(r.settled==null?'--':r.settled)+' 人');await sysLoadOverview()}catch(e){toast(e.message,true)}}
async function sysQuickBackup(){if(!confirm('立即生成完整备份并下载？'))return;try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败 HTTP '+resp.status);var blob=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.file;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000);toast('备份已下载：'+r.file);await sysLoadOverview()}catch(e){toast(e.message,true)}}

var SYS_CFG_GROUPS=[
 {key:'core',priority:'p0',title:'运行开关与调度',hint:'始终必需 · 自动执行与交易日边界',open:true,fields:[
  {p:'auto_execute.enabled',l:'启用全局自动执行',t:'bool',h:'关闭后只保留 AI 建议模式'},
  {p:'auto_execute.interval_minutes',l:'执行间隔（分钟）',t:'num',min:5,max:240,step:1,h:'范围 5–240 分钟'},
  {p:'auto_execute.trading_days_only',l:'仅交易日运行',t:'bool'}
 ]},
 {key:'capital',priority:'p0',title:'资金与持仓边界',hint:'始终必需 · 充值、仓位与单票风险上限',open:true,fields:[
  {p:'game.max_capital',l:'单账户充值上限（元）',t:'num',min:0,step:1000,h:'直接影响单用户最大资金规模'},
  {p:'game.min_deposit',l:'单次最低充值（元）',t:'num',min:0,step:1000},
  {p:'game.max_users',l:'注册用户上限',t:'num',min:0,step:1,h:'0 表示不限'},
  {p:'game.max_positions',l:'持仓上限',t:'num',min:1,max:200,step:1,st:'闸门硬上限',eff:'闸门/授权硬上限（当前 10）；swing_v1 策略目标持仓上限固定 10 只（稳重模式 6 只），取更严者',h:'策略名额由 swing_v1 固定；本项作为闸门与授权层的硬上限，超出直接拒单，不改变策略股数'},
  {p:'game.min_positions',l:'持仓下限',t:'num',min:1,max:100,step:1,st:'仅整仓退出',eff:'仅约束整仓清空：策略止损/止盈/时间止损/趋势破位/动能衰竭/AI复核退出等退出豁免；部分减仓不受限',h:'买入侧不强制补足；AI 退出可跌破下限（LLM 是否豁免见 P0-04b 决策）；本项不放宽其他硬约束'},
  {p:'game.enforce_min_positions',l:'常规卖出不得跌破下限',t:'bool',h:'豁免：策略止损/止盈/时间止损/趋势破位/动能衰竭/AI复核退出；部分减仓不受限'},
  {p:'game.max_single_weight',l:'单票最大权重',t:'num',min:0.01,max:1,step:0.01,st:'闸门硬上限',eff:'闸门单票硬上限（当前 0.25）；swing_v1 策略目标单票 18%×风险风格缩放（上限 22%）',h:'策略按 18%×风险缩放算股数；本项只作闸门硬上限（超出拒单，不缩量），不改变策略目标'},
  {p:'execution.slippage_bps',l:'单边滑点（bp）',t:'num',min:0,max:100,step:1,h:'5 表示万5，买入上滑、卖出下滑'},
  {p:'execution.max_participation_pct',l:'单笔成交量参与率',t:'num',min:0.001,max:0.2,step:0.001,h:'0.01 表示不超过当日成交量的 1%，超出部分部分成交'}
 ]},
 {key:'ai_risk',priority:'p0',title:'策略风险预算',hint:'swing_v1 当前由策略插件固定/默认生效值（以下基线为 swing_v1；切换其他插件以对应插件为准）：带「显式覆盖生效」标记的项，显式修改（与默认值不同）后覆盖插件基线并生效，未修改则用插件固定值；「仅闸门生效」/「需重启生效」只影响对应环节。生效值以“当前生效值”行为准，风险风格可再收紧/放宽。',open:true,fields:[
  {p:'ai.strategy',l:'策略插件',t:'select',o:[['swing_v1','短线波段（默认）'],['t1_rotation_v2','T+1日频轮动'],['trend_v1','趋势跟随'],['breakout_v1','放量突破'],['reversion_v1','超跌反转'],['event_v1','事件脉冲'],['dividend_v1','低波红利'],['defensive_v1','防守低波'],['auto','自动（按行情/影子表现切换）'],['custom','自定义（回退短线波段）']],eff:'由本项选择插件（当前默认 swing_v1）',h:'t1_rotation_v2：全市场2日空间/EV2选股，强势追价与回踩低吸，T+1快打、T+2不涨即卖、强势保留与机会成本换股；swing_v1：1.6×ATR 初始止损、1.0R/1.8R/2.8R 分段止盈、10 日时间止损；auto 按行情与影子组合切换（影子无样本时回退）'},
  {p:'ai.risk_per_trade_pct',l:'单笔风险占权益',t:'num',min:0.001,max:0.03,step:0.001,st:'显式覆盖生效',eff:'策略股数按 1.2%×风险风格缩放（平衡 1.2%/稳重 0.9%/风险 1.38%，上限 2%）；本项显式修改（≠0.012）后同时覆盖策略单笔风险预算',h:'未修改时用 swing_v1 固定 1.2%×风险风格缩放；显式修改后覆盖插件基线，并仍受 2% 上限与闸门 6R 风险单位约束'},
  {p:'ai.atr_stop_mult',l:'初始止损 ATR 倍数',t:'num',min:1,max:5,step:0.1,st:'显式覆盖生效',eff:'策略初始止损 1.6×ATR（风险缩放：稳重 1.36/风险 1.76）',h:'未修改用 swing_v1 固定 1.6×ATR；显式修改（≠1.6）后覆盖策略止损与闸门 6R 止损距离'},
  {p:'ai.atr_trail_mult',l:'移动止损 ATR 倍数',t:'num',min:1,max:6,step:0.1,st:'显式覆盖生效',eff:'1.8×ATR（达到 1.8R 后收紧为 1.26×ATR；风险缩放：稳重 1.62/风险 1.98）',h:'未修改用 swing_v1 固定 1.8×ATR；显式修改（≠1.8）后覆盖'},
  {p:'ai.take_profit_r',l:'分批止盈 R 倍数',t:'num',min:1,max:5,step:0.1,st:'显式覆盖生效',eff:'2.8R（另有 1.0R 卖 30%、1.8R 再卖 30%；<200 股不参与分段止盈）',h:'未修改用 swing_v1 固定 2.8R；显式修改（≠2.8）后覆盖'},
  {p:'ai.partial_take_pct',l:'分批止盈比例',t:'num',min:0.1,max:0.9,step:0.05,st:'策略固定',eff:'不生效：实际为 1.0R 卖 30%、1.8R 卖 30%、2.8R 清剩余；<200 股不参与分段',h:'保留兼容字段；修改不改变当前策略（swing_v1 固定 30%/30%/剩余）'},
  {p:'ai.time_stop_days',l:'时间止损天数',t:'num',min:5,max:120,step:1,st:'显式覆盖生效',eff:'10 个自然日（非交易日；且 R<0.5 才触发）；风险风格可调整（当前稳重 8 日/风险 12 日）',h:'未修改用 swing_v1 基线 10 个自然日；显式修改（≠10）后覆盖基线（风险风格仍会加减，改交易日需 P0-04b 决策）'},
  {p:'ai.max_sector_weight',l:'单行业权重上限',t:'num',min:0.1,max:0.6,step:0.05,st:'显式覆盖生效',eff:'策略行业上限固定 34%（稳重模式 28%）',h:'未修改用 swing_v1 固定 34%；显式修改（≠0.34）后覆盖策略行业额度，并仍用于闸门行业集中度校验'},
  {p:'ai.max_sector_count',l:'单行业最多持仓',t:'num',min:1,max:5,step:1,st:'显式覆盖生效',eff:'3 只（稳重模式 2 只）',h:'未修改用 swing_v1 固定 3 只；显式修改（≠3）后覆盖'},
  {p:'ai.min_candidate_score',l:'最低入选评分',t:'num',min:0,max:100,step:1,st:'显式覆盖生效',eff:'swing_v1 基线 54（平衡模式）；风险风格由策略风险模式规则调整（当前稳重 58/风险 51）',h:'未修改用 swing_v1 固定 54 + 风险风格调整；显式修改（≠54）后覆盖插件基线（风险风格仍会加减）'},
  {p:'ai.fast_exit_seconds',l:'盘中快速退出间隔（秒）',t:'num',min:20,max:300,step:5,st:'需重启生效',eff:'调度器启动时读取（当前 20 秒；≤0 回退 45 秒）；热改需重启进程；策略摘要固定显示 20 秒',h:'独立于模型决策轮；显式修改（≠20）后策略参数同步覆盖，调度器间隔仍需重启进程生效'}
 ]},
 {key:'rank',priority:'p0',title:'结算与榜单',hint:'玩家可见 · 每日结算、展示与异常标记',open:true,fields:[
  {p:'rank.settle_time',l:'每日结算时间',t:'time',h:'影响榜单与当日资产快照'},
  {p:'rank.top_n',l:'榜单展示条数',t:'num',min:1,max:1000,step:10},
  {p:'rank.mark_abnormal_pct',l:'异常收益阈值',t:'num',min:0.01,max:1,step:0.01,h:'0.20 表示 20%'},
  {p:'rank.min_equity_for_rank',l:'上榜最低资产（元）',t:'num',min:0,step:1000,h:'0 表示不限'}
 ]},
  {key:'llm',priority:'p1',title:'大模型接入',hint:'平台模型目录与默认模型也只由本页输入并写入 config.json，代码/默认配置不预置任何服务商、模型、地址、密钥或预算',open:false,fields:[
    {p:'llm.enabled',l:'启用大模型',t:'bool',h:'关闭时仅使用规则引擎'},
    {p:'llm.timeout_sec',l:'超时（秒）',t:'num',min:5,max:600,step:1},
    {p:'llm.daily_budget_usd',l:'日预算（美元）',t:'num',min:0,step:0.1,h:'平台共享日预算；当启用模型未填写独立日预算时使用，此时必须大于 0'},
    {p:'llm.allow_user_override',l:'允许会员接入自己的模型',t:'bool',h:'关闭后用户个人模型配置不生效'},
    {p:'llm.budget_seconds',l:'单轮决策硬超时（秒）',t:'num',min:0,max:600,step:5,h:'0 表示不额外限制；由本页保存到 config.json'},
    {p:'llm.retry',l:'瞬时故障重试次数',t:'num',min:0,max:10,step:1},
    {p:'llm.circuit_break_fails',l:'连续失败熔断阈值',t:'num',min:0,max:100,step:1,h:'0 表示不启用熔断'},
    {p:'llm.circuit_break_min',l:'熔断冷却（分钟）',t:'num',min:0,max:1440,step:1,h:'熔断阈值大于 0 时需填写'},
    {p:'llm.min_sell_confidence',l:'LLM提前退出最低置信度',t:'num',min:0,max:1,step:0.05,h:'0 表示用默认 0.5；低于该值的 sell 复核决定被拒绝'},
    {p:'llm.max_extra_exits_per_round',l:'LLM单轮最多额外退出只数',t:'num',min:0,max:5,step:1,h:'0 表示用默认 2 只；策略自身卖单/止损不占额度'},
    {p:'llm.evolve_enabled',l:'启用每日自动进化',t:'bool'},
    {p:'llm.evolve_time',l:'进化触发时刻',t:'time'}
  ]},
 {key:'decision',priority:'p1',title:'AI 决策参数',hint:'量化内核定股数与止损；LLM 仅复核（当前基线 swing_v1，参数由策略插件/风险模式决定）',open:false,fields:[
  {p:'llm.priority',l:'决策优先',t:'select',o:[['llm_first','LLM 复核'],['rule_only','仅量化草案']]},
  {p:'llm.max_tool_rounds',l:'单次最大工具轮次',t:'num',min:1,max:20,step:1},
 ]},
 {key:'advice',priority:'p1',title:'AI 建议生命周期',hint:'建议模式使用 · 有效期与待处理上限',open:false,fields:[
  {p:'advice.enabled',l:'启用 AI 建议',t:'bool'},
  {p:'advice.preopen_enabled',l:'非交易时段生成盘前建议',t:'bool'},
  {p:'advice.ttl_minutes',l:'建议有效期（分钟）',t:'num',min:1,max:1440,step:1},
  {p:'advice.max_pending',l:'单用户最大待处理',t:'num',min:1,max:200,step:1}
 ]},
 {key:'market',priority:'p1',title:'行情自适应',hint:'AI 交易启用时必需 · 决定市场状态参数',open:false,fields:[
  {p:'market.enabled',l:'启用市场状态自适应',t:'bool'},
  {p:'market.index_code',l:'基准指数代码',t:'text'}
 ]},
  {key:'service',priority:'p1',title:'建议与通知',hint:'通知渠道密钥与联网检索密钥仍在 config.json 中维护；此处控制开关与调度',open:false,fields:[
  {p:'notify.enabled',l:'启用每日简报通知',t:'bool'},
  {p:'notify.schedule',l:'每日简报时间',t:'time'},
  {p:'web_search.provider',l:'联网检索提供方',t:'select',o:[['builtin','内置'],['tavily','Tavily'],['serper','Serper'],['bocha','博查']],h:'修改提供方前需在 config.json 配置对应密钥'}
  ]}
];
var sysCfgState={raw:null,pending:null,rollbackId:0,tab:'core'};
var SYS_CFG_TAB_LABELS={core:'运行调度',capital:'资金持仓',ai_risk:'策略风控',rank:'结算榜单',llm:'大模型',decision:'AI 决策',advice:'AI 建议',market:'行情',service:'建议与通知'};
function sysCfgGet(o,p){var ps=p.split('.');for(var i=0;i<ps.length;i++){if(o==null)return undefined;o=o[ps[i]]}return o}
function sysCfgSet(o,p,v){var ps=p.split('.');for(var i=0;i<ps.length-1;i++){if(o[ps[i]]==null||typeof o[ps[i]]!=='object')o[ps[i]]={};o=o[ps[i]]}o[ps[ps.length-1]]=v}
function sysCfgId(p){return 'syscfg_'+p.replace(/\./g,'_')}
function sysCfgField(f,val){
 var id=sysCfgId(f.p),cls='sys-cfg-field'+(f.w==='full'?' wide':''),dp=' data-path="'+esc(f.p)+'"';
 var tag=f.st?'<span class="v46-badge sys-cfg-tag" style="margin-left:6px;vertical-align:middle">'+esc(f.st)+'</span>':'';
 var eff=f.eff?'<div class="hint sys-cfg-eff" style="margin-top:4px;color:#9ee7c9"><b>当前生效值：</b>'+esc(f.eff)+'</div>':'';
 var hint=f.h?'<div class="hint">'+esc(f.h)+'</div>':'';
 if(f.t==='bool')return '<div class="'+cls+'"'+dp+'><label class="sys-cfg-check"><input class="ui-check" type="checkbox" id="'+id+'" '+(val?'checked':'')+'> '+esc(f.l)+'</label>'+tag+eff+hint+'</div>';
 if(f.t==='select'){var opts=f.o||[];var known=opts.some(function(x){return String(val)===String(x[0])});var blank=known?'':'<option value="" selected>未设置（保持空）</option>';return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+tag+'</label><select class="input" id="'+id+'">'+blank+opts.map(function(x){return '<option value="'+esc(x[0])+'" '+(String(val)===String(x[0])?'selected':'')+'>'+esc(x[1])+'</option>'}).join('')+'</select>'+eff+hint+'</div>'}
 if(f.t==='list')return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+tag+'</label><textarea class="input" id="'+id+'" rows="2">'+esc((val||[]).join(', '))+'</textarea>'+eff+hint+'</div>';
 var type=f.t==='pass'?'password':(f.t==='time'?'time':(f.t==='num'?'number':'text'));
 var attrs=f.t==='num'?(' step="'+(f.step||1)+'"'+(f.min!==undefined?' min="'+f.min+'"':'')+(f.max!==undefined?' max="'+f.max+'"':'')):'';
 if(f.t==='num')return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+tag+'</label><div class="sys-cfg-num"><input class="input" id="'+id+'" type="number" value="'+esc(val==null?'':val)+'"'+attrs+'><div class="number-stepper"><button type="button" onclick="stepNumber(\''+id+'\',1)" aria-label="增加">▲</button><button type="button" onclick="stepNumber(\''+id+'\',-1)" aria-label="减少">▼</button></div></div>'+eff+hint+'</div>';
 return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+tag+'</label><input class="input" id="'+id+'" type="'+type+'" value="'+esc(val==null?'':val)+'"'+attrs+'>'+eff+hint+'</div>';
}
function sysCfgLLMEmptyHTML(){return '<div class="v46-empty sys-cfg-llm-empty" id="sysCfgLLMEmpty">尚未配置平台模型，点击「添加模型」新增；页面不预置任何协议、地址、模型、密钥或预算。</div>'}
function sysCfgLLMDefaultOptionsHTML(models,selected){
 var seen={},html='<option value="">未指定（取第一个启用模型）</option>';
 selected=selected==null?'':String(selected).trim();
 (models||[]).forEach(function(m){
  var id=String(m&&m.id!=null?m.id:'').trim();
  if(!id||seen[id])return;seen[id]=1;
  var name=String(m&&m.name!=null?m.name:'').trim();
  html+='<option value="'+esc(id)+'"'+(selected===id?' selected':'')+'>'+esc(id+(name?' · '+name:''))+'</option>';
 });
 return html;
}
function sysCfgLLMModelHTML(m){
 m=m||{};
 var v=function(k){return m[k]==null?'':m[k]};
 var prov=String(v('provider')),idAttr=esc(v('id')),modelName=String(v('model_deep'));
 var provHTML='<option value=""'+(prov?'':' selected')+'>请选择协议</option>'
  +'<option value="openai-compat"'+(prov==='openai-compat'?' selected':'')+'>OpenAI 兼容</option>'
  +'<option value="anthropic"'+(prov==='anthropic'?' selected':'')+'>Anthropic</option>';
 var rSpec=typeof llmReasoningSpecFor==='function'?llmReasoningSpecFor(prov,modelName):{options:[],hint:''};
 var rOpts=Array.isArray(rSpec.options)?rSpec.options:[];
 var rHTML=typeof llmReasoningSelectOptionsHTML==='function'?llmReasoningSelectOptionsHTML(prov,modelName,v('reasoning_effort')):'<option value=""></option>';
 var rDisabled=rOpts.length?'':' disabled';
 return '<div class="sys-cfg-llm-model" data-llm-model>'
  +'<div class="sys-cfg-llm-model-head"><span class="sys-cfg-llm-model-title">平台模型</span><button type="button" class="btn mini danger" onclick="sysCfgLLMRemoveModel(this)">删除</button></div>'
  +'<div class="sys-cfg-llm-grid">'
  +'<div class="sys-cfg-field"><label>模型 id</label><input class="input" type="text" data-llm-field="id" value="'+idAttr+'" data-llm-prev-id="'+idAttr+'" oninput="sysCfgLLMIdInput(this)" autocomplete="off"><div class="hint">稳定标识，必填；仅允许字母、数字、下划线、连字符，且不能为 self。id 修改后用户已选旧 id 会失效并回退默认；原 API Key 不随 id 迁移，需重新填写。</div></div>'
  +'<div class="sys-cfg-field"><label>展示名称</label><input class="input" type="text" data-llm-field="name" value="'+esc(v('name'))+'" oninput="sysCfgLLMRefreshDefault()" autocomplete="off"><div class="hint">玩家端显示的名称；建议填写，留空时回退到模型名称或 id。</div></div>'
  +'<div class="sys-cfg-field"><label>备注/说明</label><input class="input" type="text" data-llm-field="note" value="'+esc(v('note'))+'" autocomplete="off"><div class="hint">可空；玩家在设置页可看到该说明。</div></div>'
  +'<div class="sys-cfg-field"><label>接口协议</label><select class="input" data-llm-field="provider" onchange="sysCfgLLMReasoningChanged(this)">'+provHTML+'</select><div class="hint">由管理员显式选择，页面不预置协议。</div></div>'
  +'<div class="sys-cfg-field"><label>Base URL</label><input class="input" type="text" data-llm-field="base_url" value="'+esc(v('base_url'))+'" autocomplete="off"></div>'
  +'<div class="sys-cfg-field wide"><label>API Key</label><input class="input" type="password" data-llm-field="api_key" value="'+esc(v('api_key'))+'" placeholder="留空或保持 ****** 不覆盖已保存密钥" autocomplete="new-password"><div class="hint">仅展示服务端掩码；输入新密钥才会覆盖，保持 ****** 或留空由后端保留已保存密钥。</div></div>'
  +'<div class="sys-cfg-field"><label>模型名称</label><input class="input" type="text" data-llm-field="model_deep" value="'+esc(modelName)+'" oninput="sysCfgLLMReasoningChanged(this)" autocomplete="off"><div class="hint">内部模型标识，按服务商文档填写；推理强度档位会按模型名称自动识别。</div></div>'
  +'<div class="sys-cfg-field"><label>推理强度</label><select class="input" data-llm-field="reasoning_effort"'+rDisabled+'>'+rHTML+'</select><div class="hint" data-llm-reasoning-hint>'+esc(rSpec.hint||'')+'</div></div>'
  +'<div class="sys-cfg-field"><label>每日独立预算 USD</label><input class="input" type="number" data-llm-field="daily_budget_usd" min="0" step="0.1" value="'+esc(v('daily_budget_usd'))+'" autocomplete="off"><div class="hint">0/留空表示使用平台共享日预算。</div></div>'
  +'<div class="sys-cfg-llm-checks">'
  +'<div class="sys-cfg-field"><label class="sys-cfg-check"><input class="ui-check" type="checkbox" data-llm-field="enabled" onchange="sysCfgLLMRefreshDefault()"'+(m.enabled?' checked':'')+'> 启用</label><div class="hint">未启用的模型不参与平台默认模型与玩家可选列表。</div></div>'
  +'<div class="sys-cfg-field"><label class="sys-cfg-check"><input class="ui-check" type="checkbox" data-llm-field="user_selectable"'+(m.user_selectable?' checked':'')+'> 允许玩家选择</label><div class="hint">仅启用且勾选本项的模型会出现在玩家设置页。</div></div>'
  +'</div>'
  +'</div></div>';
}
function sysCfgLLMReasoningChanged(el){
 var row=el&&el.closest?el.closest('.sys-cfg-llm-model'):null;if(!row)return;
 var pEl=row.querySelector('[data-llm-field="provider"]'),mEl=row.querySelector('[data-llm-field="model_deep"]');
 var rEl=row.querySelector('[data-llm-field="reasoning_effort"]'),hEl=row.querySelector('[data-llm-reasoning-hint]');
 if(typeof llmReasoningRenderSelect!=='function')return;
 llmReasoningRenderSelect(rEl,pEl?pEl.value:'',mEl?String(mEl.value||'').trim():'',rEl?rEl.value:'',hEl);
}
function sysCfgLLMModelsHTML(c){
 var llm=(c&&c.llm)||{},models=Array.isArray(llm.models)?llm.models:[];
 var rows=models.map(function(m){return sysCfgLLMModelHTML(m)}).join('');
 return '<div class="sys-cfg-llm-editor" id="sysCfgLLMEditor">'
  +'<div class="sys-cfg-llm-head"><div><h4>平台模型目录</h4><div class="hint">可添加多个平台大模型；玩家在设置页只能看到启用且允许用户选择的模型</div></div><button type="button" class="btn mini primary" id="sysCfgLLMAddModel" onclick="sysCfgLLMAddModel()">添加模型</button></div>'
  +'<div class="sys-cfg-llm-default"><label for="sysCfgLLMDefault">默认模型</label><select class="input" id="sysCfgLLMDefault">'+sysCfgLLMDefaultOptionsHTML(models,llm.default_model_id||'')+'</select><div class="hint">未指定时取目录中第一个启用的模型；默认模型必须处于启用状态。模型 id 修改后，玩家已选旧 id 会失效并回退默认。</div></div>'
  +'<div class="sys-cfg-llm-models" id="sysCfgLLMModels">'+rows+(rows?'':sysCfgLLMEmptyHTML())+'</div>'
  +'</div>';
}
function sysCfgLLMRefreshDefault(preferred){
 var sel=$('sysCfgLLMDefault');if(!sel)return;
 var prev=sel.value,root=$('sysCfgLLMModels'),rows=root?root.querySelectorAll('.sys-cfg-llm-model'):[],models=[];
 Array.prototype.forEach.call(rows,function(row){
  var idEl=row.querySelector('[data-llm-field="id"]'),nameEl=row.querySelector('[data-llm-field="name"]');
  models.push({id:idEl?String(idEl.value||'').trim():'',name:nameEl?String(nameEl.value||'').trim():''});
 });
 sel.innerHTML=sysCfgLLMDefaultOptionsHTML(models,'');
 var has=function(v){for(var i=0;i<sel.options.length;i++){if(sel.options[i].value===v)return true}return false};
 if(preferred!==undefined&&preferred!==null){
  var pv=String(preferred);
  if(pv===''||has(pv))sel.value=pv;else sel.value=has(prev)?prev:'';
 }else sel.value=has(prev)?prev:'';
}
function sysCfgLLMAddModel(){
 var root=$('sysCfgLLMModels');if(!root)return;
 var empty=$('sysCfgLLMEmpty');if(empty)empty.remove();
 root.insertAdjacentHTML('beforeend',sysCfgLLMModelHTML({}));
 sysCfgLLMRefreshDefault();
 var rows=root.querySelectorAll('.sys-cfg-llm-model');
 if(rows.length){var idEl=rows[rows.length-1].querySelector('[data-llm-field="id"]');if(idEl)idEl.focus()}
}
function sysCfgLLMRemoveModel(btn){
 var row=btn&&btn.closest?btn.closest('.sys-cfg-llm-model'):null;if(!row)return;
 var root=row.parentNode;
 row.remove();
 if(root&&root.id==='sysCfgLLMModels'&&!root.querySelector('.sys-cfg-llm-model'))root.innerHTML=sysCfgLLMEmptyHTML();
 sysCfgLLMRefreshDefault();
}
function sysCfgLLMIdInput(el){
 if(!el)return;
 var sel=$('sysCfgLLMDefault'),prev=el.getAttribute('data-llm-prev-id'),prevId=prev==null?'':String(prev).trim(),cur=String(el.value||'').trim(),preferred;
 if(prevId!==''&&sel&&sel.value===prevId)preferred=cur;
 el.setAttribute('data-llm-prev-id',cur);
 sysCfgLLMRefreshDefault(preferred);
}
function sysCfgReadLLMModels(d){
 if(!d||typeof d!=='object')return;
 if(!d.llm||typeof d.llm!=='object')d.llm={};
 var root=$('sysCfgLLMModels');if(!root)return;
 var rows=root.querySelectorAll('.sys-cfg-llm-model'),models=[];
 Array.prototype.forEach.call(rows,function(row){
  var field=function(name){return row.querySelector('[data-llm-field="'+name+'"]')};
  var text=function(name){var el=field(name);return el?String(el.value||'').trim():''};
  var budgetEl=field('daily_budget_usd'),budgetRaw=budgetEl?String(budgetEl.value||'').trim():'',budget=budgetRaw===''?0:parseFloat(budgetRaw);
  if(isNaN(budget))budget=0;
  var enabledEl=field('enabled'),selectableEl=field('user_selectable');
  models.push({
   id:text('id'),name:text('name'),note:text('note'),provider:text('provider'),base_url:text('base_url'),
   api_key:text('api_key'),model_deep:text('model_deep'),reasoning_effort:text('reasoning_effort'),daily_budget_usd:budget,
   enabled:!!(enabledEl&&enabledEl.checked),user_selectable:!!(selectableEl&&selectableEl.checked)
  });
 });
 var sel=$('sysCfgLLMDefault');
 d.llm.models=models;
 d.llm.default_model_id=sel?String(sel.value||'').trim():'';
}
function sysCfgSummary(c){
 var on=function(v){return v?'<span class="v46-badge ok">开启</span>':'<span class="v46-badge">关闭</span>'};
 return '<span class="hint">大模型</span>'+on(c.llm&&c.llm.enabled)+'<span class="hint">自动执行</span>'+on(c.auto_execute&&c.auto_execute.enabled)+'<span class="hint">建议</span>'+on(c.advice&&c.advice.enabled)+'<span class="hint">行情自适应</span>'+on(c.market&&c.market.enabled);
}
var SYS_CFG_PRIORITY=[
 {key:'p0',label:'必须明确',desc:'必须明确取值，守住资金安全与执行底线'},
 {key:'p1',label:'条件必需',desc:'大模型、AI 决策、建议与行情链路参数'}
];
function sysCfgPriorityMeta(key){for(var i=0;i<SYS_CFG_PRIORITY.length;i++){if(SYS_CFG_PRIORITY[i].key===key)return SYS_CFG_PRIORITY[i]}return {label:'配置',desc:''}}
function sysCfgTabsHTML(){
 var defs=SYS_CFG_GROUPS.map(function(g){return {id:g.key,label:SYS_CFG_TAB_LABELS[g.key]||g.title,count:g.fields.length,priority:g.priority}}).concat([{id:'json',label:'页面 JSON',icon:'{}',utility:true},{id:'maintain',label:'维护与恢复',icon:'↻',utility:true}]);
 return '<div class="v46-tabs sys-cfg-tabs" id="sysCfgTabs" role="tablist" aria-label="配置中心分页">'+defs.map(function(d){
  var cls='v46-tab'+(d.priority?' '+d.priority:'')+(d.utility?' util':'');
  return '<button type="button" class="'+cls+'" data-tab="'+esc(d.id)+'" role="tab" aria-selected="false" title="切换到「'+esc(d.label)+'」" onclick="sysCfgTab(\''+esc(d.id)+'\',this)">'+(d.icon?'<span class="sys-cfg-tab-icon" aria-hidden="true">'+esc(d.icon)+'</span>':'')+'<span class="sys-cfg-tab-label">'+esc(d.label)+'</span>'+(d.count?'<span class="sys-cfg-tab-count" title="字段数量">'+d.count+'</span>':'')+'<span class="sys-cfg-tab-go" aria-hidden="true">›</span></button>';
 }).join('')+'</div>';
}
function sysCfgTab(id,btn){
 var tabs=$('sysCfgTabs');if(!tabs)return;
 var page=document.querySelector('#sysCfgForm .sys-cfg-page[data-page="'+id+'"]');
 if(!page){id='core';page=document.querySelector('#sysCfgForm .sys-cfg-page[data-page="core"]')}
 if(!page)return;
 if(!btn)btn=tabs.querySelector('.v46-tab[data-tab="'+id+'"]');
 if(!btn)return;
 sysCfgState.tab=id;
 tabs.querySelectorAll('.v46-tab').forEach(function(b){var on=b===btn;b.classList.toggle('on',on);b.setAttribute('aria-selected',on?'true':'false')});
 document.querySelectorAll('#sysCfgForm .sys-cfg-page').forEach(function(p){p.classList.toggle('on',p===page)});
 var searchWrap=$('sysCfgSearchWrap');if(searchWrap)searchWrap.style.display=(id==='json'||id==='maintain')?'none':'';
 var empty=$('sysCfgSearchEmpty');if(empty&&(id==='json'||id==='maintain'))empty.style.display='none';
}
function sysCfgSatelliteHTML(c){
 var s=(c&&c.satellite)||{},on=s.enabled?'<span class="v46-badge ok">启用</span>':'<span class="v46-badge">未启用</span>';
 var item=function(label,val,hint){return '<div class="sys-cfg-field"><label>'+esc(label)+'</label><div style="font-size:14px;font-weight:700;line-height:1.6">'+val+'</div><div class="hint">'+esc(hint||'')+'</div></div>'};
 return '<div class="sys-cfg-satellite" style="margin-top:12px"><div class="sys-cfg-page-head"><h3>卫星仓参数（只读）</h3><span class="v46-badge">t1_rotation_v2 固定</span><span class="hint">核心空仓且当日无核心买入时启用；参数AI 不可调，硬顶不可放宽</span></div>'
  +'<div class="sys-cfg-grid">'
  +item('启用状态',on+(s.active_strategy?' <span class="hint">当前策略 '+esc(s.active_strategy)+'</span>':''),'仅 T+1 日频轮动策略启用')
  +item('资金上限',esc(fmt(s.max_weight_pct==null?5:s.max_weight_pct,0))+'%','卫星仓总资金硬上限 5%')
  +item('最多持有',esc(fmt(s.max_positions==null?2:s.max_positions,0))+' 只','硬顶 2 只，不可被参数AI放宽')
  +item('最低 EV2',esc(fmt(s.min_ev2_pct==null?-0.3:s.min_ev2_pct,1))+'%','2 日期望收益下限，低于核心仓 0.5%')
  +item('最低评分',esc(fmt(s.min_score==null?55:s.min_score,0)),'卫星仓候选评分门槛')
  +item('最小单笔',esc(fmt(s.min_ticket==null?1000:s.min_ticket,0))+' 元','低于该金额不建仓')
  +'</div><div class="hint" style="margin-top:6px">'+esc(s.hard_limit||'资金上限 5% / 最多 2 只（不可被参数AI放宽）')+'</div></div>';
}
function sysCfgGroupPage(g,c){
 var pm=sysCfgPriorityMeta(g.priority);
 return '<section class="sys-cfg-page '+g.priority+'" data-page="'+esc(g.key)+'"><div class="sys-cfg-page-head"><h3>'+esc(g.title)+'</h3><span class="sys-cfg-badge '+g.priority+'">'+esc(pm.label)+' · '+g.fields.length+' 项</span><span class="hint">'+esc(g.hint||'')+'</span></div><div class="sys-cfg-grid">'+g.fields.map(function(f){return sysCfgField(f,sysCfgGet(c,f.p))}).join('')+'</div>'+(g.key==='ai_risk'?sysCfgSatelliteHTML(c):'')+(g.key==='llm'?sysCfgLLMModelsHTML(c):'')+'</section>';
}
function sysCfgJSONPage(){
 return '<section class="sys-cfg-page" data-page="json"><div class="sys-cfg-page-head"><h3>页面配置 JSON</h3><span class="hint">只读 · 密钥已脱敏 · 仅本页字段</span></div><div class="sys-cfg-json-tools"><button class="btn mini" onclick="sysCfgDownload()">下载完整 JSON</button><span class="hint">完整配置包含未在本页展示的隐藏项</span></div><pre class="sys-json" id="sysCfgJSON"></pre></section>';
}
function sysCfgMaintainPage(){
 return '<section class="sys-cfg-page" data-page="maintain"><div class="sys-cfg-maint-grid">'
 +'<div class="sys-cfg-maint-card"><b>重新加载</b><p>放弃页面未保存修改，从服务端重新读取当前配置。</p><button class="btn mini" onclick="sysCfgLoad()">重新加载</button></div>'
 +'<div class="sys-cfg-maint-card"><b>配置版本</b><p>对比历史版本与当前差异，需要时回滚到指定快照。</p><button class="btn mini" onclick="sysCfgOpenVersions()">打开配置版本</button></div>'
 +'<div class="sys-cfg-maint-card"><b>完整配置备份</b><p>下载全部配置字段，包含通知、联网、自进化等隐藏项。</p><button class="btn mini" onclick="sysCfgDownload()">下载完整 JSON</button></div>'
 +'<div class="sys-cfg-maint-card"><b>保存变更</b><p>先预览字段差异，确认后立即对全站热更新。</p><button class="btn mini primary" onclick="sysCfgPreview()">预览并保存</button></div>'
 +'<div class="sys-cfg-maint-card"><b>通知测试</b><p>按当前通知配置发送一条测试通知，结果写入通知历史；通知渠道密钥仍在 config.json 维护。</p><button class="btn mini" onclick="sysTestNotify()">发送测试通知</button></div>'
 +'</div><div class="danger-zone"><b>恢复默认配置</b><p class="hint" style="margin:6px 0 9px">会清空所有密钥与自定义策略，包括未在本页展示的兼容与集成项，仅保留管理员凭据。建议先下载 JSON 或创建配置版本。</p><button class="btn danger" onclick="sysCfgResetDefault()">恢复默认</button></div></section>';
}
function sysCfgVisible(c){
 var o={};
 SYS_CFG_GROUPS.forEach(function(g){g.fields.forEach(function(f){var v=sysCfgGet(c,f.p);if(v!==undefined)sysCfgSet(o,f.p,v)})});
 var llm=(c&&c.llm)||{};
 sysCfgSet(o,'llm.models',Array.isArray(llm.models)?llm.models:[]);
 sysCfgSet(o,'llm.default_model_id',llm.default_model_id||'');
 return o;
}
function sysCfgRender(){
 if(!$('sysCfgForm'))return;
 var c=sysCfgState.raw||{},total=0;
 SYS_CFG_GROUPS.forEach(function(g){total+=g.fields.length});
   var note='<div class="sys-cfg-note">只展示影响玩家交易、AI 建议、行情与榜单的 '+total+' 个固定配置项；其中“策略风险预算”多数项当前由 swing_v1 策略插件固定生效值（字段带「策略固定」/「仅闸门生效」等标记，绿色“当前生效值”为实际生效口径），保存只更新配置、不改变当前策略（显式覆盖/策略版本列入 P1 研究）。每个功能板块独立分页；大模型接入（含平台模型目录与默认模型）与自进化的全部配置均从本页输入并写入 config.json，代码/默认配置不预置任何服务商、模型、地址、密钥或预算；通知密钥与联网检索密钥仍在 config.json 中维护。</div>';
 $('sysCfgForm').innerHTML=note+sysCfgTabsHTML()+'<div class="v46-empty sys-cfg-search-empty" id="sysCfgSearchEmpty">没有匹配的配置项</div>'+SYS_CFG_GROUPS.map(function(g){return sysCfgGroupPage(g,c)}).join('')+sysCfgJSONPage()+sysCfgMaintainPage();
 $('sysCfgSummary').innerHTML=sysCfgSummary(c);
 if($('sysCfgJSON'))$('sysCfgJSON').innerText=JSON.stringify(sysCfgVisible(c),null,2);
 sysCfgTab(sysCfgState.tab||'core');
 if(($('sysCfgSearch')||{}).value)sysCfgFilter();
}
function sysCfgFilter(){
 var q=(($('sysCfgSearch')||{}).value||'').trim().toLowerCase();
 var first=null,currentHit=false;
 SYS_CFG_GROUPS.forEach(function(g){
  var page=document.querySelector('#sysCfgForm .sys-cfg-page[data-page="'+g.key+'"]');
  var tab=document.querySelector('#sysCfgTabs .v46-tab[data-tab="'+g.key+'"]');
  if(!page)return;
  var any=false;
  page.querySelectorAll('.sys-cfg-field').forEach(function(f){var hay=((f.getAttribute('data-path')||'')+' '+(f.textContent||'')).toLowerCase();var hit=!q||hay.indexOf(q)>=0;f.style.display=hit?'':'none';if(hit)any=true});
  if(tab)tab.style.display=(!q||any)?'':'none';
  if(any&&!first)first=g.key;
  if(any&&g.key===sysCfgState.tab)currentHit=true;
 });
 var empty=$('sysCfgSearchEmpty');if(empty)empty.style.display=(q&&!first)?'block':'none';
 if(q&&first&&!currentHit)sysCfgTab(first);
}
function sysCfgRead(){
 var d=JSON.parse(JSON.stringify(sysCfgState.raw||{}));
 SYS_CFG_GROUPS.forEach(function(g){g.fields.forEach(function(f){var el=$(sysCfgId(f.p));if(!el)return;var v;
  if(f.t==='bool')v=!!el.checked;
  else if(f.t==='num'){v=parseFloat(el.value);if(isNaN(v))v=0}
  else if(f.t==='list')v=el.value.split(/[,，\n]+/).map(function(x){return x.trim()}).filter(Boolean);
  else v=el.value.trim();
  sysCfgSet(d,f.p,v);
 })});
 sysCfgReadLLMModels(d);
 return d;
}
function sysFlatten(o,prefix,out){out=out||{};if(o&&typeof o==='object'&&!Array.isArray(o)){Object.keys(o).forEach(function(k){sysFlatten(o[k],prefix?prefix+'.'+k:k,out)})}else{out[prefix]=o}return out}
function sysIsSecret(p){return /(^|\.)(api_key|password)$/.test(p)}
function sysCfgZero(v){return v==null||v===''||v===0||v===false||(Array.isArray(v)&&v.length===0)||(typeof v==='object'&&!Array.isArray(v)&&Object.keys(v).length===0)}
function sysCfgSame(a,b){
 if(a===b)return true;
 if(a==null||b==null)return a==null?sysCfgZero(b):sysCfgZero(a);
 if(typeof a!=='object'||typeof b!=='object')return false;
 var aa=Array.isArray(a),bb=Array.isArray(b);
 if(aa||bb){if(!aa||!bb||a.length!==b.length)return false;for(var i=0;i<a.length;i++){if(!sysCfgSame(a[i],b[i]))return false}return true}
 var keys={};Object.keys(a).forEach(function(k){keys[k]=1});Object.keys(b).forEach(function(k){keys[k]=1});
 var ks=Object.keys(keys);
 for(var j=0;j<ks.length;j++){var k=ks[j],hasA=Object.prototype.hasOwnProperty.call(a,k),hasB=Object.prototype.hasOwnProperty.call(b,k);if(!hasA||!hasB){if(!sysCfgZero(hasA?a[k]:b[k]))return false}else if(!sysCfgSame(a[k],b[k]))return false}
 return true;
}
function sysCfgDisplay(p,v){
 if(sysIsSecret(p)){if(v===undefined||v===null||v==='')return '未配置';if(v==='******')return '已配置（掩码）';return '将更新'}
 if(p&&p.slice(-7)==='.models'&&Array.isArray(v))return (v.length||0)+' 个平台模型';
 if(v===undefined||v===null||v==='')return '--';
 if(typeof v==='boolean')return v?'开启':'关闭';
 if(Array.isArray(v))return v.length?v.join(', '):'--';
 return v46Clip(String(v),90);
}
function sysCfgDiff(a,b){
 var fa=sysFlatten(a||{},'',{}),fb=sysFlatten(b||{},'',{}),keys={},rows=[];
 Object.keys(fa).forEach(function(k){keys[k]=1});Object.keys(fb).forEach(function(k){keys[k]=1});
 Object.keys(keys).filter(function(k){return k.indexOf('auth.')!==0}).sort().forEach(function(k){
  var av=fa[k],bv=fb[k];if(sysCfgSame(av,bv))return;
  rows.push({path:k,old:av,new:bv});
 });
 return rows;
}
function sysShowDiff(title,subtitle,rows,rollbackId,oldLabel,newLabel){
 $('sysDiffTitle').innerText=title;$('sysDiffSub').innerText=subtitle;
 $('sysDiffBody').innerHTML=rows.length?('<div class="table-wrap"><table class="v46table sys-diff-table"><thead><tr><th>配置项</th><th>'+esc(oldLabel||'当前值')+'</th><th>'+esc(newLabel||'目标值')+'</th></tr></thead><tbody>'+rows.map(function(r){return '<tr><td class="mono">'+esc(sysCfgLabel(r.path))+'</td><td class="mono">'+esc(sysCfgDisplay(r.path,r.old))+'</td><td class="mono">'+esc(sysCfgDisplay(r.path,r.new))+'</td></tr>'}).join('')+'</tbody></table></div>'):'<div class="v46-empty">没有差异</div>';
 sysCfgState.rollbackId=rollbackId||0;
 $('sysDiffRollback').style.display=rollbackId?'inline-block':'none';
 $('sysDiffConfirm').style.display=rollbackId?'none':'inline-block';
 $('sysDiffModal').classList.add('on');
}
function sysCfgLabel(p){if(p==='llm.models')return '平台模型目录（'+p+'）';if(p==='llm.default_model_id')return '默认模型（'+p+'）';for(var i=0;i<SYS_CFG_GROUPS.length;i++){for(var j=0;j<SYS_CFG_GROUPS[i].fields.length;j++){if(SYS_CFG_GROUPS[i].fields[j].p===p)return SYS_CFG_GROUPS[i].fields[j].l+'（'+p+'）'}}return p}
function sysCfgPreview(){var d=sysCfgRead();var rows=sysCfgDiff(sysCfgState.raw,d);if(!rows.length){toast('没有检测到配置变更');return}sysCfgState.pending=d;sysShowDiff('配置变更确认','共 '+rows.length+' 项变更，保存后立即对全站热更新',rows,0)}
function sysDiffClose(){$('sysDiffModal').classList.remove('on');sysCfgState.rollbackId=0}
async function sysCfgConfirmSave(){var d=sysCfgState.pending;if(!d)return;var b=$('sysDiffConfirm');b.disabled=true;b.innerText='保存中…';try{await api('/api/admin/config',{method:'POST',body:d});toast('配置已保存并热更新');sysDiffClose();sysCfgState.pending=null;await sysCfgLoad();await sysLoadOverview()}catch(e){toast(e.message,true)}finally{b.disabled=false;b.innerText='确认保存'}}
async function sysCfgLoad(){try{var c=await api('/api/admin/config');sysCfgState.raw=c;sysCfgState.pending=null;sysCfgRender()}catch(e){$('sysCfgForm').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
function sysCfgDownload(){if(!sysCfgState.raw)return;sysDownloadJSON('aiguling-config-'+new Date().toISOString().slice(0,10)+'.json',sysCfgState.raw)}
async function sysTestNotify(){try{await api('/api/admin/notify/test',{method:'POST',body:{}});toast('测试通知已提交，结果写入通知历史')}catch(e){toast(e.message,true)}}
function sysDownloadJSON(name,obj){var blob=new Blob([JSON.stringify(obj,null,2)],{type:'application/json'});var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=name;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000)}
async function sysCfgResetDefault(){if(!confirm('恢复默认会重置全部运行配置，包括未在本页展示的通知、联网、自进化与旧调度参数。'))return;if(!confirm('再次确认：API Key、Webhook、SMTP 密码等也会被清空，管理员凭据保留。'))return;try{await api('/api/admin/config/default',{method:'POST'});toast('已恢复默认配置');await sysCfgLoad();await sysLoadOverview()}catch(e){toast(e.message,true)}}
function v46SystemConfig(panel){
 panel.innerHTML='<div class="sys-cfg-toolbar"><div class="sys-cfg-tools"><div id="sysCfgSearchWrap"><input class="input search" id="sysCfgSearch" placeholder="搜索配置项 / 路径" oninput="sysCfgFilter()"></div></div><div class="sys-cfg-tools end"><span class="sys-cfg-summary" id="sysCfgSummary"></span><button class="btn" onclick="sysCfgOpenVersions()">版本历史</button><button class="btn primary" onclick="sysCfgPreview()">保存更改</button></div></div><div id="sysCfgForm"><div class="v46-empty">加载中…</div></div>';
 sysCfgLoad();
}

function sysInfoOpen(title,sub){var m=$('sysInfoModal');if(!m)return;if($('sysInfoTitle'))$('sysInfoTitle').innerText=title||'';if($('sysInfoSub'))$('sysInfoSub').innerText=sub||'';if($('sysInfoBody'))$('sysInfoBody').innerHTML='<div class="v46-empty">加载中…</div>';m.classList.add('on');m.setAttribute('aria-hidden','false');document.body.style.overflow='hidden'}
function sysInfoClose(){var m=$('sysInfoModal');if(m){m.classList.remove('on');m.setAttribute('aria-hidden','true')}if((!$('userDrawer')||!$('userDrawer').classList.contains('on'))&&(!$('user360Drawer')||!$('user360Drawer').classList.contains('on')))document.body.style.overflow=''}
async function sysCfgOpenVersions(){
 sysInfoOpen('配置版本','保存配置时自动留档 · 回滚前再留一版当前快照 · 仅保留最近 50 版');
 var box=$('sysInfoBody');if(!box)return;
 try{var d=await api('/api/admin/v46/config-versions');var items=d.items||[];var latest=items[0];
  var toolbar='<div class="v46-toolbar"><button class="btn mini" onclick="v46DownloadCurrentConfig()">下载当前配置</button><span class="hint">对比历史版本与当前差异，需要时可回滚；回滚前自动保留当前快照</span></div>';
  if(latest)toolbar+='<div class="v46-kpis">'+v46Kpi('最新版本','v'+latest.version)+v46Kpi('变更人',latest.changed_by||'--')+v46Kpi('快照体积',(latest.bytes||0)+' B')+v46Kpi('最近变更',fmtTime(latest.created_at))+'</div>';
  box.innerHTML=toolbar+v46Section('配置版本',v46Table(['ID','版本','变更人','说明','JSON 字节','时间','操作'],items,function(x){return '<tr><td class="mono">#'+x.id+'</td><td class="mono">v'+x.version+'</td><td>'+esc(x.changed_by||'--')+'</td><td>'+esc(x.note||'--')+'</td><td class="mono">'+(x.bytes||0)+'</td><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td><div class="row-actions"><button class="btn mini" onclick="v46DiffVersion('+x.id+')">对比</button><button class="btn mini warn" onclick="v46RollbackConfig('+x.id+')">回滚</button></div></td></tr>'}),'最多展示最近 50 版');
 }catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function sysShowDiag(){sysInfoOpen('数据库体检','只读检查，不会修改数据库');var body=$('sysInfoBody');if(body)v46SystemDiagnostics(body)}
async function v46DiffVersion(id){
 try{var v=await api('/api/admin/v46/config-version?id='+id);var cur=await api('/api/admin/config');var old={};try{old=JSON.parse(v.config_json||'{}')}catch(e){throw new Error('版本快照解析失败')}
  var rows=sysCfgDiff(cur,old);sysShowDiff('配置版本 #'+id+' 差异','当前配置 → 历史 v'+v.version+'（'+(v.note||'无说明')+'）',rows,id,'当前值','历史值');
 }catch(e){toast(e.message,true)}
}
async function v46DownloadCurrentConfig(){try{var c=await api('/api/admin/config');sysDownloadJSON('aiguling-config-'+new Date().toISOString().slice(0,10)+'.json',c)}catch(e){toast(e.message,true)}}
async function sysConfirmRollback(){var id=sysCfgState.rollbackId;if(!id)return;if(!confirm('确认回滚到版本 #'+id+'？当前配置会先自动留档。'))return;var p=prompt('回滚配置需要二次确认：请输入当前管理员密码');if(p===null)return;var b=$('sysDiffRollback');b.disabled=true;try{await api('/api/admin/v46/config-rollback',{method:'POST',body:{id:id,admin_password:p}});toast('配置已回滚');sysDiffClose();await sysCfgLoad();if($('sysInfoModal')&&$('sysInfoModal').classList.contains('on'))sysCfgOpenVersions();await sysLoadOverview()}catch(e){toast(e.message,true)}finally{b.disabled=false}}
async function v46RollbackConfig(id){if(!confirm('确认回滚到版本 #'+id+'？当前配置会先自动留档。'))return;var p=prompt('回滚配置需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/config-rollback',{method:'POST',body:{id:id,admin_password:p}});toast('配置已回滚');await sysCfgLoad();if($('sysInfoModal')&&$('sysInfoModal').classList.contains('on'))sysCfgOpenVersions();await sysLoadOverview()}catch(e){toast(e.message,true)}}
async function v46SystemDiagnostics(panel){
 panel.innerHTML='<div class="v46-toolbar"><button class="btn primary" onclick="sysDiagRun()">重新体检</button><button class="btn" onclick="sysDiagExport()">导出诊断 JSON</button><span class="hint" id="sysDiagNote">只读检查，不会修改数据库</span></div><div class="v46-kpis" id="sysDiagKpis"></div><div id="sysDiagBody"><div class="v46-empty">正在体检…</div></div>';
 await sysDiagRun();
}
async function sysDiagRun(){
 var box=$('sysDiagBody');if(box)box.innerHTML='<div class="v46-empty">正在体检…</div>';
 try{var d=await api('/api/admin/v46/system-diagnostics');state.sysDiag=d;
  $('sysDiagKpis').innerHTML=v46Kpi('完整性',d.integrity_ok?'正常':'异常',d.integrity_ok?'ok':'danger')+v46Kpi('外键冲突',d.foreign_key_violations,d.foreign_key_violations?'danger':'ok')+v46Kpi('孤儿记录',d.orphan_total,d.orphan_total?'warn':'ok')+v46Kpi('空闲页',fmt(d.fragmentation_pct,1)+'%',d.fragmentation_pct>20?'warn':'ok')+v46Kpi('备份份数',(d.backup&&d.backup.count)||0,((d.backup&&d.backup.count)||0)?'ok':'danger');
  var hints=d.hints||[];
  var body=v46Section('体检结论',hints.length?hints.map(function(h){return '<div class="v46-note"><span class="v46-badge warn">建议</span><div>'+esc(h)+'</div></div>'}).join(''):'<div class="v46-note"><span class="v46-badge ok">正常</span><div>完整性、外键、孤儿记录、备份与配置校验均未发现阻断项。</div></div>');
  var checks=[
   ['quick_check',d.quick_check],
   ['外键冲突',d.foreign_key_violations],
   ['孤儿记录合计',d.orphan_total],
   ['页数 / 页大小',d.page_size?((d.page_count||0)+' / '+(d.page_size||0)+' B'):'--（见数据库容量）'],
   ['空闲空间 / 碎片率',d.storage_driver==='mysql'?(sysBytes(d.freelist_count||0)+' / '+fmt(d.fragmentation_pct,2)+'%'):((d.freelist_count||0)+' / '+fmt(d.fragmentation_pct,2)+'%')],
   ['schema 版本',d.schema_version||'--'],
   ['配置校验',d.config_valid?'通过':('失败：'+(d.config_error||''))],
   ['最近备份',d.backup&&d.backup.latest_at?sysTime(d.backup.latest_at)+' · '+(d.backup.latest_path||''):'无'],
   ['最新 K 线',d.stats&&d.stats.latest_bar_date||'--']
  ];
  body+=v46Section('数据库检查',v46Table(['检查项','结果'],checks,function(x){return '<tr><td>'+esc(x[0])+'</td><td class="mono">'+esc(String(x[1]==null?'--':x[1]))+'</td></tr>'}));
  var counts=d.table_counts||{},keys=Object.keys(counts).sort();var rows=keys.map(function(k){return {k:k,n:counts[k]}});
  body+=v46Section('核心表行数',v46Table(['表','行数'],rows,function(x){return '<tr><td class="mono">'+esc(x.k)+'</td><td class="mono">'+fmt(x.n,0)+'</td></tr>'}),'共 '+keys.length+' 张核心表');
  if(d.capacity){var cap=d.capacity;var capRows=[['存储引擎',cap.driver||'--'],['数据库',cap.database||'--'],['已用空间',sysBytes(cap.total_bytes||0)],['数据空间',sysBytes(cap.data_bytes||0)],['索引空间',sysBytes(cap.index_bytes||0)],['空闲空间',sysBytes(cap.free_bytes||0)+' ('+fmt(cap.free_pct||0,1)+'%)'],['表数量',fmt(cap.table_count||0,0)],['连接池',(cap.pool_open||0)+' 打开 / '+(cap.pool_in_use||0)+' 使用 / '+(cap.pool_idle||0)+' 空闲']];
   body+=v46Section('数据库容量',v46Table(['指标','值'],capRows,function(x){return '<tr><td>'+esc(x[0])+'</td><td class="mono">'+esc(String(x[1]))+'</td></tr>'}),'采集时间 '+esc(sysTime(cap.checked_at)));
   var tops=(cap.top_tables||[]).map(function(t){return {table:t.table,rows:t.rows||0,total:t.total_bytes||0}});
   if(tops.length)body+=v46Section('Top 大表',v46Table(['表','估算行数','占用'],tops,function(x){return '<tr><td class="mono">'+esc(x.table)+'</td><td class="mono">'+fmt(x.rows,0)+'</td><td class="mono">'+sysBytes(x.total)+'</td></tr>'}),'按数据+索引占用排序');
  }
  var ab=d.archive_batches||[];if(ab.length)body+=v46Section('冷归档记录',v46Table(['表','截止日期','文件','行数','体积','状态'],ab,function(x){return '<tr><td class="mono">'+esc(x.table_name)+'</td><td class="mono">'+esc(x.cutoff)+'</td><td class="mono">'+esc(x.file_path)+'</td><td class="mono">'+fmt(x.rows,0)+'</td><td class="mono">'+sysBytes(x.bytes||0)+'</td><td class="mono">'+esc(x.status)+'</td></tr>'}),'校验落盘后删除热数据');
  var orph=d.orphans||{},ok=Object.keys(orph).filter(function(k){return Number(orph[k])>0});
  if(ok.length)body+=v46Section('孤儿记录分布',v46Table(['关联检查','条数'],ok.map(function(k){return {k:k,n:orph[k]}}),function(x){return '<tr><td class="mono">'+esc(x.k)+'</td><td class="mono" style="color:#ffd28a">'+fmt(x.n,0)+'</td></tr>'}));
  var oa=d.orphan_accounts||[];if(oa.length)body+=v46Section('孤儿账户样例',v46Table(['用户 ID','现金余额'],oa,function(x){return '<tr><td class="mono">#'+esc(x.user_id)+'</td><td class="mono">¥'+fmt(x.cash,2)+'</td></tr>'}),'最多 20 条 · 仅供核对，系统不会自动删除');
  if($('sysDiagBody'))$('sysDiagBody').innerHTML=body;
 }catch(e){if($('sysDiagBody'))$('sysDiagBody').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function sysDiagExport(){if(!state.sysDiag){toast('请先执行体检',true);return}sysDownloadJSON('aiguling-diagnostics-'+new Date().toISOString().slice(0,19).replace(/[:T]/g,'-')+'.json',state.sysDiag)}
async function v46SystemSecurity(panel){
 panel.innerHTML='<div class="v46-empty">正在加载安全信息…</div>';
 try{var c=await api('/api/admin/config');var ttl=(c.auth&&c.auth.token_ttl_hours)||'--';var accounts=(c.auth&&c.auth.accounts)||[];
  var configured=function(v){return v==='******'||(v&&v!=='')?'<span class="v46-badge ok">已配置</span>':'<span class="v46-badge danger">未配置</span>'};
  var safe='<div class="grid two"><div class="card"><h3><span class="dot"></span>安全基线</h3><div class="status-list">'+sysRows([
   ['管理入口','/admin（独立页面）'],['玩家入口','/（玩家端）'],['管理令牌','独立 HMAC 签名 · 仅管理 API 可用'],
   ['登录限流','5 次失败锁定 15 分钟'],['会话 TTL',ttl+' 小时'],['账号数量',accounts.length+' 个管理员账号'],
   ['敏感配置','GET 脱敏 · 掩码不覆盖密钥'],['登录审计','成功/失败均写入登录事件'],['最后管理员','禁止禁用或降级最后一名启用管理员']
  ])+'</div></div><div class="card"><h3><span class="dot"></span>敏感项检查</h3><div class="status-list">'+sysRows([
   ['大模型 API Key',configured(c.llm&&c.llm.api_key).replace(/<[^>]+>/g,'')],
   ['联网搜索 API Key',configured(c.web_search&&c.web_search.api_key).replace(/<[^>]+>/g,'')],
   ['SMTP 密码',configured(c.notify&&c.notify.email&&c.notify.email.password).replace(/<[^>]+>/g,'')],
   ['企业微信 Webhook',c.notify&&c.notify.wechat&&c.notify.wechat.webhook_url?'已配置':'未配置'],
   ['飞书 Webhook',c.notify&&c.notify.feishu&&c.notify.feishu.webhook_url?'已配置':'未配置'],
   ['通知总开关',c.notify&&c.notify.enabled?'开启':'关闭']
  ])+'</div></div></div>';
  safe+=v46Section('管理会话','<p class="hint" style="margin:0 0 9px">强制所有管理员账号的旧令牌失效，并为当前会话重新签发令牌；其他浏览器/设备上的管理端会立即退出。</p><button class="btn danger" onclick="sysAdminLogoutAll()">强制所有管理会话重新登录</button>');
  safe+='<p class="hint" style="margin-top:2px">登录事件支持按用户、IP、原因检索与分页；敏感项只显示配置状态，不回显明文。</p>';
  safe+=v46Section('登录事件','<div class="v46-toolbar"><input class="input search" id="v46LoginQ" placeholder="用户名 / IP / 原因"><select class="input" id="v46LoginStatus"><option value="">全部结果</option><option value="success">成功</option><option value="failed">失败</option></select><button class="btn primary" onclick="v46LoadSecurityLogins(1)">检索</button></div><div id="v46SecurityLoginBox"><div class="v46-empty">加载中…</div></div>','');
  safe+=v46Section('管理员分级（super / ops / viewer）','<div id="v46AdminsBox"><div class="v46-empty">加载中…</div></div>');
  safe+=v46Section('管理员两步验证（TOTP 2FA）','<div id="v46TwoFABox"><div class="v46-empty">加载中…</div></div>');
  safe+=v46Section('禁买品种 / 板块','<div id="v46BansBox"><div class="v46-empty">加载中…</div></div>');
  safe+=v46Section('治理参数（强制 2FA / 告警阈值 / 自动熔断）','<div id="v46GovernanceBox"><div class="v46-empty">加载中…</div></div>');
  safe+=v46Section('双人复核审批流','<div id="v46ApprovalsBox"><div class="v46-empty">加载中…</div></div>');
  safe+=v46Section('临时熔断（用户 / 品种 / 板块定时锁定）','<div id="v46LocksBox"><div class="v46-empty">加载中…</div></div>');
  panel.innerHTML=safe;
  v46LoadSecurityLogins(1);v46LoadAdmins();v46LoadTwoFA();v46LoadBans();v46LoadGovernance();v46LoadApprovals();v46LoadLocks();
 }catch(e){v46Error(panel,e)}
}
async function v46LoadSecurityLogins(page){
 var q=($('v46LoginQ')||{}).value||'',st=($('v46LoginStatus')||{}).value||'';
 try{var d=await api('/api/admin/v46/logins?page='+page+'&page_size=20&q='+encodeURIComponent(q)+'&status='+encodeURIComponent(st));var pages=Math.max(1,Math.ceil((d.total||0)/20));
  var box=$('v46SecurityLoginBox');if(!box)return;
  box.innerHTML='<div class="v46-kpis">'+v46Kpi('登录事件',d.total)+v46Kpi('24h 失败',d.failed_24h,d.failed_24h?'danger':'ok')+'</div>'+v46Table(['时间','用户','结果','IP','原因','UA'],d.items||[],function(l){return '<tr><td class="mono">'+esc(fmtTime(l.created_at))+'</td><td>'+esc(l.username||('#'+(l.user_id||0)))+'</td><td>'+v46Badge(l.success?'成功':'失败',l.success?'ok':'danger')+'</td><td class="mono">'+esc(l.ip||'--')+'</td><td>'+esc(l.reason||'--')+'</td><td>'+esc(v46Clip(l.user_agent||'--',70))+'</td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+(d.total||0)+' 条 · 第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadSecurityLogins('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadSecurityLogins('+(page+1)+')">下一页</button></div>';
 }catch(e){var box=$('v46SecurityLoginBox');if(box)box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function v46LoadAdmins(){var box=$('v46AdminsBox');if(!box)return;try{var d=await api('/api/admin/v46/admins');var items=d.items||[];box.innerHTML=v46Table(['ID','账号','昵称','状态','等级','最近登录'],items,function(a){return '<tr><td class="mono">#'+a.id+'</td><td>'+esc(a.username)+'</td><td>'+esc(a.nickname||'--')+'</td><td>'+esc(a.status||'--')+'</td><td><select class="input" id="v46AdmLevel'+a.id+'"><option value="super"'+(a.level==='super'?' selected':'')+'>super 超级管理员</option><option value="ops"'+(a.level==='ops'?' selected':'')+'>ops 运营管理员</option><option value="viewer"'+(a.level==='viewer'?' selected':'')+'>viewer 只读管理员</option></select></td><td class="mono">'+esc(fmtTime(a.last_login_at))+'</td></tr>'})+'<div class="v46-toolbar" style="margin-top:8px;flex-wrap:wrap">'+items.map(function(a){return '<button class="btn mini" onclick="v46SetAdminLevel('+a.id+')">保存 #'+a.id+' 等级</button>'}).join('')+items.filter(function(a){return a.id!==d.self_id}).map(function(a){return '<button class="btn mini danger" onclick="v46ResetOther2FA('+a.id+')">重置 #'+a.id+' 2FA</button>'}).join('')+'<span class="hint">当前登录等级：'+esc(d.self_level||'--')+' · viewer 只读；ops 可做运营与交易治理但不能改配置/资金/权限；调整等级需超级管理员密码确认。</span></div>'}catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
async function v46SetAdminLevel(id){var el=$('v46AdmLevel'+id);if(!el)return;var p=prompt('调整管理员等级需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/admin-level',{method:'POST',body:{user_id:id,level:el.value,admin_password:p}});toast('等级已更新');v46LoadAdmins()}catch(e){toast(e.message,true)}}
async function v46LoadTwoFA(){var box=$('v46TwoFABox');if(!box)return;try{var d=await api('/api/admin/v46/twofa');var h='<div class="v46-toolbar">'+(d.enabled?'<span class="v46-badge ok">已启用 2FA · 剩余恢复码 '+(d.recovery_remaining||0)+'</span><button class="btn mini danger" onclick="v46TwoFADisable()">关闭 2FA</button>':'<span class="v46-badge warn">未启用</span><button class="btn mini primary" onclick="v46TwoFASetup()">生成密钥 / 重新绑定</button>')+'</div>';if(d.pending_secret)h+='<div class="v46-note"><div style="flex:1"><b>待启用密钥</b><div class="meta">密钥：'+esc(d.pending_secret)+'</div><div class="meta">验证器 URI：'+esc(d.otpauth||'')+'</div><div class="meta">在 Google Authenticator / 微软 Authenticator 中添加后，输入 6 位动态码完成启用。</div></div><img src="/api/admin/v46/twofa-qr?t='+Date.now()+'" alt="2FA二维码" style="width:132px;height:132px;background:#fff;border-radius:8px;padding:4px" onerror="this.style.display=\'none\'"></div><div class="v46-toolbar"><input class="input" id="v46TwoFACode" placeholder="6 位动态验证码" maxlength="6"><button class="btn primary mini" onclick="v46TwoFAEnable()">启用 2FA</button></div>';h+='<div class="hint">启用后管理端登录除密码外还需输入验证器动态码；纯本地 TOTP（RFC 6238），不依赖外网。</div>';box.innerHTML=h}catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
async function v46TwoFASetup(){var p=prompt('生成 2FA 密钥需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/twofa',{method:'POST',body:{action:'setup',admin_password:p}});toast('密钥已生成，请用验证器添加后输入动态码启用');v46LoadTwoFA()}catch(e){toast(e.message,true)}}
async function v46TwoFAEnable(){var c=(($('v46TwoFACode')||{}).value||'').trim();if(!/^[0-9A-Fa-f-]{6,12}$/.test(c)||!/\d{6}/.test(c.replace(/-/g,'')))return toast('请输入 6 位数字动态码',true);try{var d=await api('/api/admin/v46/twofa',{method:'POST',body:{action:'enable',code:c}});toast('2FA 已启用');var codes=d.recovery_codes||[];if(codes.length){alert('请立即安全保存以下 8 个一次性恢复码（每个只能用一次，遗失且验证器不可用时可用于登录/重置）：\n\n'+codes.join('\n'))}v46LoadTwoFA()}catch(e){toast(e.message,true)}}
async function v46ResetOther2FA(id){if(!confirm('确认重置管理员 #'+id+' 的 2FA（清除其 TOTP 密钥与恢复码）？'))return;var p=prompt('重置他人 2FA 需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/twofa',{method:'POST',body:{action:'reset_other',user_id:id,admin_password:p}});toast('已重置该管理员的 2FA');v46LoadAdmins();v46LoadTwoFA()}catch(e){toast(e.message,true)}}
async function v46TwoFADisable(){if(!confirm('确认关闭当前账号的 2FA？'))return;var p=prompt('关闭 2FA 需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/twofa',{method:'POST',body:{action:'disable',admin_password:p}});toast('2FA 已关闭');v46LoadTwoFA()}catch(e){toast(e.message,true)}}
async function v46LoadBans(){var box=$('v46BansBox');if(!box)return;try{var d=await api('/api/admin/v46/bans');box.innerHTML='<div class="v46-form"><div class="field grow"><label>禁买品种代码（逗号分隔，如 sh600036,sz000001）</label><input class="input" id="v46BanCodes" value="'+esc((d.codes||[]).join(','))+'"></div></div><div class="v46-form"><div class="field grow"><label>禁买板块名称（逗号分隔，如 银行,白酒）</label><input class="input" id="v46BanSectors" value="'+esc((d.sectors||[]).join(','))+'"></div><button class="btn primary" onclick="v46SaveBans()">保存禁买配置</button></div><div class="hint">仅拦截买入（AI 与手工），卖出平仓不受限制；保存需超级管理员密码确认。</div>'}catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
async function v46SaveBans(){var p=prompt('保存禁买配置需要二次确认：请输入当前管理员密码');if(p===null)return;var codes=(($('v46BanCodes')||{}).value||'').split(',').map(function(s){return s.trim()}).filter(Boolean),sectors=(($('v46BanSectors')||{}).value||'').split(',').map(function(s){return s.trim()}).filter(Boolean);try{await api('/api/admin/v46/bans',{method:'POST',body:{codes:codes,sectors:sectors,admin_password:p}});toast('禁买配置已保存');v46LoadBans()}catch(e){toast(e.message,true)}}
/* ===== 治理参数 / 双人复核 / 临时熔断 / 批量操作 / AI模式 ===== */
async function v46LoadGovernance(){var box=$('v46GovernanceBox');if(!box)return;try{var d=await api('/api/admin/v46/governance');var g=d.settings||{};box.innerHTML='<div class="v46-form"><div class="field"><label>强制 2FA（未绑定管理员禁止写操作）</label><select class="input" id="v46GovReq2FA"><option value="0"'+(g.require_2fa?'':' selected')+'>关闭</option><option value="1"'+(g.require_2fa?' selected':'')+'>开启</option></select></div><div class="field"><label>备份超期告警（小时）</label><input class="input" id="v46GovBackupH" type="number" value="'+(g.alert_backup_hours||48)+'"></div><div class="field"><label>5xx 错误率阈值（%）</label><input class="input" id="v46Gov5xxPct" type="number" step="0.1" value="'+(g.alert_5xx_pct||5)+'"></div><div class="field"><label>5xx 最小请求数</label><input class="input" id="v46Gov5xxMin" type="number" value="'+(g.alert_5xx_min_req||20)+'"></div><div class="field"><label>巡检间隔（秒 30~3600）</label><input class="input" id="v46GovInterval" type="number" value="'+(g.alert_interval_sec||120)+'"></div><div class="field"><label>自动全停熔断（分钟，0=关闭）</label><input class="input" id="v46GovAutoCircuit" type="number" value="'+(g.alert_auto_circuit_minutes||0)+'"></div></div><div class="v46-toolbar"><button class="btn primary" onclick="v46SaveGovernance()">保存治理参数</button>'+(d.circuit_active?'<span class="v46-badge danger">当前全局熔断中</span>':'')+'<span class="hint">保存需超级管理员密码确认；出现新的严重告警且开启自动熔断时将自动全停。</span></div>'}catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
async function v46SaveGovernance(){var p=prompt('保存治理参数需要二次确认：请输入当前管理员密码');if(p===null)return;var num=function(id){return Number((($(id)||{}).value||'0'))};try{await api('/api/admin/v46/governance',{method:'POST',body:{require_2fa:(($('v46GovReq2FA')||{}).value==='1'),alert_backup_hours:num('v46GovBackupH'),alert_5xx_pct:num('v46Gov5xxPct'),alert_5xx_min_req:num('v46Gov5xxMin'),alert_interval_sec:num('v46GovInterval'),alert_auto_circuit_minutes:num('v46GovAutoCircuit'),admin_password:p}});toast('治理参数已保存');v46LoadGovernance()}catch(e){toast(e.message,true)}}
async function v46LoadApprovals(){var box=$('v46ApprovalsBox');if(!box)return;try{var d=await api('/api/admin/v46/approvals');var items=d.items||[],eps=d.endpoints||{};var epOpts=Object.keys(eps).map(function(k){return '<option value="'+esc(k)+'">'+esc(k)+' · '+esc(eps[k])+'</option>'}).join('');var tbl=v46Table(['ID','接口','摘要','原因','申请人','状态','审批人','提交时间','操作'],items,function(a){var pend=a.status==='pending';var act=pend?((d.self_level==='super'&&a.requester_id!==d.self_id?'<button class="btn mini primary" onclick="v46ApproveApproval('+a.id+')">通过并执行</button>':'')+'<button class="btn mini danger" onclick="v46RejectApproval('+a.id+')">驳回</button>'):'--';return '<tr><td class="mono">#'+a.id+'</td><td>'+esc(a.endpoint)+'</td><td>'+esc(a.summary||'--')+'</td><td>'+esc(a.reason||'--')+'</td><td>'+esc(a.requester||'--')+'</td><td>'+v46Badge(a.status==='approved'?'已通过':(a.status==='rejected'?'已驳回':(a.status==='failed'?'执行失败':'待审批')),a.status==='approved'?'ok':(a.status==='pending'?'warn':'danger'))+'</td><td>'+esc(a.approver||'--')+'</td><td class="mono">'+esc(fmtTime(a.created_at))+'</td><td>'+act+'</td></tr>'});box.innerHTML='<div class="v46-form"><div class="field"><label>复核接口</label><select class="input" id="v46ApEndpoint">'+epOpts+'</select></div><div class="field grow"><label>请求体 JSON（不含 admin_password）</label><input class="input" id="v46ApPayload" placeholder=\'{"user_id":2,"amount":100,"reason":"对账"}\'></div><div class="field grow"><label>摘要/原因</label><input class="input" id="v46ApReason" placeholder="申请原因与说明"></div><button class="btn primary" onclick="v46SubmitApproval()">提交复核申请</button></div><div class="hint">双人复核：提交人不能自审，须由另一名超级管理员输入密码审批通过后系统才会真正执行对应操作。</div>'+tbl}catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
async function v46SubmitApproval(){var ep=(($('v46ApEndpoint')||{}).value||''),raw=(($('v46ApPayload')||{}).value||'{}').trim(),reason=(($('v46ApReason')||{}).value||'').trim();var payload={};try{payload=raw?JSON.parse(raw):{}}catch(e){return toast('请求体 JSON 格式错误',true)}if(!reason)return toast('请填写申请原因/说明',true);try{await api('/api/admin/v46/approvals',{method:'POST',body:{action:'request',endpoint:ep,payload:payload,reason:reason}});toast('复核申请已提交');v46LoadApprovals()}catch(e){toast(e.message,true)}}
async function v46ApproveApproval(id){if(!confirm('确认审批通过并立即执行该敏感操作？'))return;var p=prompt('审批通过需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/approvals',{method:'POST',body:{action:'approve',id:id,admin_password:p}});toast(d.ok===false?('执行失败：'+(d.error||'')):'已通过并执行');v46LoadApprovals()}catch(e){toast(e.message,true)}}
async function v46RejectApproval(id){var note=prompt('请输入驳回原因（可留空）','');if(note===null)return;try{await api('/api/admin/v46/approvals',{method:'POST',body:{action:'reject',id:id,note:note}});toast('已驳回');v46LoadApprovals()}catch(e){toast(e.message,true)}}
async function v46LoadLocks(){var box=$('v46LocksBox');if(!box)return;try{var d=await api('/api/admin/v46/locks');var items=d.items||[];var rows=v46Table(['类型','目标','到期时间','操作人','原因','操作'],items,function(x){return '<tr><td>'+esc(x.kind==='user'?'用户':(x.kind==='symbol'?'品种':'板块'))+'</td><td class="mono">'+esc(x.target)+'</td><td class="mono">'+esc(fmtTime(x.until))+'</td><td>'+esc(x.by||'--')+'</td><td>'+esc(x.reason||'--')+'</td><td><button class="btn mini danger" onclick="v46RemoveLock(\''+esc(x.kind)+'\',\''+esc(x.target)+'\')">解除</button></td></tr>'});box.innerHTML='<div class="v46-form"><div class="field"><label>品种代码（临时禁买，如 sh600036）</label><input class="input" id="v46LockCode" placeholder="sh600036"></div><div class="field"><label>板块（如 银行）</label><input class="input" id="v46LockSector" placeholder="银行"></div><div class="field"><label>时长（分钟）</label><input class="input" id="v46LockMinutes" type="number" value="60"></div></div><div class="v46-toolbar"><button class="btn primary" onclick="v46AddLock(\'symbol\')">锁定品种禁买</button><button class="btn primary" onclick="v46AddLock(\'sector\')">锁定板块禁买</button><span class="hint">用户级定时锁定可在用户 360 视图或用户列表中使用；到点自动失效。</span></div>'+rows}catch(e){box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
async function v46AddLock(kind){var code=(($('v46LockCode')||{}).value||'').trim(),sec=(($('v46LockSector')||{}).value||'').trim(),mins=Number((($('v46LockMinutes')||{}).value||'60'));if(kind==='symbol'&&!code)return toast('请输入品种代码',true);if(kind==='sector'&&!sec)return toast('请输入板块名称',true);var p=prompt('添加临时熔断需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/locks',{method:'POST',body:{action:kind==='symbol'?'add_symbol':'add_sector',code:code,sector:sec,minutes:mins,reason:'管理员临时熔断',admin_password:p}});toast('已添加临时熔断');v46LoadLocks()}catch(e){toast(e.message,true)}}
async function v46RemoveLock(kind,target){if(!confirm('确认解除该临时锁定？'))return;var p=prompt('解除临时熔断需要二次确认：请输入当前管理员密码');if(p===null)return;try{await api('/api/admin/v46/locks',{method:'POST',body:{action:'remove',kind:kind,target:target,admin_password:p}});toast('已解除');v46LoadLocks()}catch(e){toast(e.message,true)}}
async function v46LockUser(id){var mins=prompt('临时锁定该用户交易的时长（分钟，1~10080）','60');if(mins===null)return;mins=Number(mins);if(!mins||mins<1)return toast('时长无效',true);var reason=prompt('锁定原因（必填）','风险管控');if(reason===null)return;var p=prompt('临时锁定用户需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/locks',{method:'POST',body:{action:'add_user',user_id:id,minutes:mins,reason:reason||'风险管控',admin_password:p}});toast('已临时锁定该用户，撤销未成交订单 '+(d.canceled_orders||0)+' 笔');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46SetMode(id,cur){var to=cur==='auto'?'advise':'auto';if(!confirm('确认将该会员的 AI 模式由「'+(cur==='auto'?'自主':'AI 建议')+'」切换为「'+(to==='auto'?'自主':'AI 建议')+'」？'))return;var reason=prompt('切换原因（写入模式变更记录）','管理员调整');if(reason===null)return;try{await api('/api/admin/v46/users/manage',{method:'POST',body:{action:'set_mode',user_id:id,mode:to,reason:reason||'管理员调整'}});toast('AI 模式已切换');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46BulkCancelAll(){if(!confirm('确认撤销全市场所有未成交订单？'))return;var p=prompt('批量撤单需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/bulk-op',{method:'POST',body:{action:'cancel_all_pending',admin_password:p}});toast('批量撤单完成：成功 '+(d.success||0)+' / 共 '+(d.total||0))}catch(e){toast(e.message,true)}}
async function v46BulkUnfreezeAll(){if(!confirm('确认解冻全部被冻结交易的会员？'))return;var p=prompt('批量解冻需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/bulk-op',{method:'POST',body:{action:'unfreeze_all',admin_password:p}});toast('已解冻 '+(d.unfrozen||0)+' 名会员');v46LoadServerUsers(1)}catch(e){toast(e.message,true)}}
async function v46BulkResumeAuto(){if(!confirm('确认批量恢复全部 AI 模式会员的自动交易？'))return;var p=prompt('批量恢复自动交易需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/bulk-op',{method:'POST',body:{action:'resume_auto_all',admin_password:p}});toast('已恢复 '+(d.armed||0)+' 个自动交易用户')}catch(e){toast(e.message,true)}}
async function v46BulkForceCloseAll(){if(!confirm('高危操作：确认对全部会员持仓按市价批量强制平仓？'))return;var c=prompt('请输入“全部平仓”以二次确认');if(c===null)return;if(String(c).trim()!=='全部平仓')return toast('确认文字不匹配，已取消',true);var p=prompt('批量强平需要二次确认：请输入当前管理员密码');if(p===null)return;try{var d=await api('/api/admin/v46/bulk-op',{method:'POST',body:{action:'force_close_all',confirm:String(c).trim(),reason:'管理员批量强制平仓',admin_password:p}});toast('批量强平：成功 '+(d.success||0)+' 跳过 '+(d.skipped||0)+' 失败 '+(d.failed||0));v46LoadServerUsers(1)}catch(e){toast(e.message,true)}}
async function sysAdminLogoutAll(){if(!confirm('强制所有管理端会话失效？当前会话会重新签发并保留。'))return;if(!confirm('再次确认：其他浏览器/设备上的管理端将立即退出。'))return;try{var r=await api('/api/admin/v46/admin-logout-all',{method:'POST'});toast('已续签当前会话，并强制 '+r.admins+' 个管理员重新登录')}catch(e){toast(e.message,true)}}
function v46Export(type){var p=new URLSearchParams({type:type});var add=function(id,key){var el=$(id);if(el&&el.value)p.set(key||id,el.value)};if(type==='users'){add('v46UserQ','q');add('v46UserStatus','status');add('v46UserMode','mode')}else if(type==='audit'){add('v46AuditQ','q');add('v46AuditSev','severity');add('v46AuditFrom','from');add('v46AuditTo','to')}else if(type==='logs'){add('v46LogQ','q');add('v46LogLevel','level');add('v46LogStatus','status')}else if(type==='trades'){add('v46TradeQ','q')}window.open('/api/admin/v46/export?'+p.toString(),'_blank')}
async function v46RunSync(){if(!confirm('触发全量行情/日历/公司行为同步？'))return;try{var r=await api('/api/admin/sync',{method:'POST'});toast(r.pending?'同步仍在后台进行':('同步完成：'+(r.codes||0)+' 支'));}catch(e){toast(e.message,true)}}
/* ==================== 数据与来源 ==================== */
function srcHealthCls(h){return h==='ok'?'ok':(h==='degraded'?'warn':(h==='error'?'bad':''))}
function srcHealthBadge(h,testable){if(testable===false)return '<span class="src-pill">不适用</span>';var c=srcHealthCls(h);return '<span class="src-pill '+(c==='ok'?'ok':(c==='warn'?'warn':(c==='bad'?'danger':'')))+'">'+esc(healthText(h))+'</span>'}
function healthText(h){return h==='ok'?'正常':(h==='degraded'?'降级':(h==='error'?'异常':'待探测'))}
function srcReload(){var b=$('v46tabs-market')?$('v46tabs-market').querySelector('.v46-tab.on'):null;if(b)v46Tab('market',b.getAttribute('data-tab'),b);else refreshCurrent()}
async function srcAction(body){try{await api('/api/admin/sources/action',{method:'POST',body:body});toast('来源配置已更新');srcReload()}catch(e){toast(e.message,true)}}
function srcTogglePublish(id,p){srcAction({action:p?'publish':'unpublish',id:id})}
var srcManageState={items:[],health:null,q:'',cat:'all',editing:''};
var SRC_CATS={market:'行情与基础数据',news:'财经资讯',search:'财经检索',llm:'AI 模型',notify:'通知'};
var SRC_DATA_CATS={market:1,news:1,search:1};
function srcCatName(c){return SRC_CATS[c]||c||'--'}
function srcIsDataCat(c){return !!SRC_DATA_CATS[c]}
function srcIsServiceCat(c){return c==='llm'||c==='notify'}
async function srcManagePanel(panel){
 panel.innerHTML='<div class="v46-empty">加载财经数据来源注册表与健康设置…</div>';
 try{
  var r=await Promise.all([api('/api/admin/sources/registry?scope=data'),api('/api/admin/sources/health')]);
  srcManageState.items=r[0].items||[];srcManageState.health=r[1]||{};
  srcManageRender(panel);
 }catch(e){v46Error(panel,e)}
}
function srcManageRender(panel){
 var h=srcManageState.health||{};var st=h.settings||{};var auto=!!st.auto;
 var toolbar='<div class="src-toolbar"><input class="input" id="srcManageQ" placeholder="搜索名称 / ID / Provider" oninput="srcManageFilter(this.value)"><select class="input" id="srcManageCat" onchange="srcManageCat(this.value)"><option value="all">全部资讯/检索分类</option><option value="news">财经资讯</option><option value="search">财经检索</option></select><button class="btn primary" onclick="srcFormOpen(null)">新增来源</button><button class="btn" onclick="srcManageRefresh()">刷新</button><button class="btn" id="srcCheckAllBtn" onclick="srcCheckAll()">全量探活</button><span class="hint">仅资讯/检索来源在此维护；行情源由平台统一调度，只读展示在「数据质量与来源」。</span></div>';
 var ctl='<div class="src-health-ctl"><label class="src-check"><input class="ui-check" type="checkbox" id="srcHAuto" '+(auto?'checked':'')+'> 自动健康检查</label><label>检查间隔（秒）<input class="input" id="srcHInterval" type="number" min="60" max="86400" value="'+(st.interval_sec||300)+'"></label><button class="btn" onclick="srcHealthSave()">保存自动检查</button><span class="hint" id="srcHealthMeta">上次自动检查：'+esc(st.last_run||'--')+' · 可探测 '+fmt(h.checkable||0,0)+' 个来源 · 通用探活仅验证端点可达</span></div>';
 var table='<div class="table-wrap"><table class="v46table"><thead><tr><th>来源</th><th>分类</th><th>端点</th><th>健康</th><th>优先级</th><th>发布</th><th>用户可选</th><th>操作</th></tr></thead><tbody id="srcManageRows"></tbody></table></div>';
 var stream='<div id="srcHealthStream"></div>';
 panel.innerHTML=v46Section('资讯来源与健康',toolbar+ctl+table,'发布、启用与用户可选对用户端生效；行情源只读展示在数据质量页')+v46Section('健康检查流水',stream,'最近 20 次手动与自动探活');
 srcManageRenderRows();
 srcRenderHealthStream();
}
function srcManageFilter(v){srcManageState.q=(v||'').toLowerCase();srcManageRenderRows()}
function srcManageCat(v){srcManageState.cat=v||'all';srcManageRenderRows()}
function srcManageRefresh(){var p=$('v46panel-market');if(p)srcManagePanel(p)}
function srcManageFiltered(){
 var q=srcManageState.q,cat=srcManageState.cat;
 return (srcManageState.items||[]).filter(function(s){
  if(s.category!=='news'&&s.category!=='search')return false;
  if(cat!=='all'&&s.category!==cat)return false;
  if(!q)return true;
  return (String(s.name||'')+' '+String(s.id||'')+' '+String(s.provider||'')).toLowerCase().indexOf(q)>=0;
 });
}
function srcManageRenderRows(){
 var tb=$('srcManageRows');if(!tb)return;var rows=srcManageFiltered();
 if(!rows.length){tb.innerHTML='<tr><td colspan="8" class="v46-empty">没有匹配的来源</td></tr>';return}
 tb.innerHTML=rows.map(function(s){
  var ops='';
  if(s.category==='search'){ops='<span class="src-pill">平台统一</span>';if(s.testable)ops+='<button class="btn mini" onclick="srcTest(\''+esc(s.id)+'\',this)">测试</button>';}
  else{
   var publish=s.publishable?'<button class="btn mini" onclick="srcTogglePublish(\''+esc(s.id)+'\','+(s.published?0:1)+')">'+(s.published?'下架':'发布')+'</button>':'<span class="src-pill">待接入</span>';
   ops=publish+'<button class="btn mini" onclick="srcFormOpenById(\''+esc(s.id)+'\')">编辑</button>';
   if(s.testable)ops+='<button class="btn mini" onclick="srcTest(\''+esc(s.id)+'\',this)">测试</button>';
   if(!s.builtin)ops+='<button class="btn mini danger" onclick="srcDelete(\''+esc(s.id)+'\')">删除</button>';
  }
  return '<tr><td><b>'+esc(s.name)+'</b><div class="code">'+esc(s.id)+(s.builtin?'':' · 自定义')+'</div></td><td>'+srcCatName(s.category)+'</td><td class="src-mono">'+(s.endpoint?'<div class="ellipsis" title="'+esc(s.endpoint)+'">'+esc(s.endpoint)+'</div>':'--')+(s.probe_path?'<div class="ellipsis" title="'+esc(s.probe_path)+'">'+esc(s.probe_path)+'</div>':'')+'</td><td>'+srcHealthBadge(s.health,s.testable)+'<div class="src-mono">'+esc(s.last_checked_at||'--')+'</div></td><td class="mono">'+esc(s.priority)+'</td><td>'+(s.published?'<span class="src-pill ok">已发布</span>':'<span class="src-pill danger">已下架</span>')+'</td><td>'+(s.user_selectable?'<span class="src-pill ok">可选</span>':'<span class="src-pill">锁定</span>')+'</td><td><div class="src-row-actions">'+ops+'</div></td></tr>';
 }).join('');
}
function srcRenderHealthStream(){
 var box=$('srcHealthStream');if(!box)return;var rows=(srcManageState.health&&srcManageState.health.checks)||[];
 if(!rows.length){box.innerHTML='<div class="src-empty">暂无健康检查记录；点击「测试」或「全量探活」生成流水。</div>';return}
 box.innerHTML=v46Table(['时间','来源','触发','健康','HTTP','延迟','错误'],rows,function(x){return '<tr><td class="mono src-h-time">'+esc(x.checked_at||'--')+'</td><td><b>'+esc(x.source_name||x.source_id)+'</b><div class="code">'+esc(x.source_id)+'</div></td><td>'+esc(x.trigger_type==='auto'?'自动':'手动')+'</td><td>'+srcHealthBadge(x.health)+'</td><td class="mono">'+(x.status_code||'--')+'</td><td class="mono">'+(x.latency_ms||0)+'ms</td><td>'+esc(v46Clip(x.error||'--',80))+'</td></tr>'});
}
function srcFormOpenById(id){
 var s=(srcManageState.items||[]).filter(function(x){return x.id===id})[0];
 if(!s){api('/api/admin/sources/registry?scope=all').then(function(d){srcManageState.items=d.items||[];srcFormOpenById(id)}).catch(function(e){toast(e.message,true)});return}
 srcFormOpen(s);
}
function srcFormCategoryScope(showService){
 var sel=$('srcFCategory');if(!sel)return;
 Array.prototype.forEach.call(sel.options,function(o){if(o.getAttribute('data-service'))o.hidden=!showService});
}
function srcFormOpen(s){
 srcManageState.editing=s?s.id:'';
 var service=!!s&&srcIsServiceCat(s.category);
  $('srcFormTitle').innerText=s?('编辑资讯来源 · '+s.name):'登记资讯来源';
  $('srcFormSub').innerText=s?'内置来源的 ID、分类、Provider、端点与探活路径不可改；资讯/检索来源可维护启用、发布与用户可选。':'仅登记资讯/财经检索来源；自定义来源接入适配器后才能发布给用户。';
 srcFormCategoryScope(service);
 $('srcFId').value=s?s.id:'';$('srcFId').disabled=!!s;
 $('srcFCategory').value=s?s.category:'news';$('srcFCategory').disabled=!!s;
 $('srcFName').value=s?s.name:'';$('srcFProvider').value=s?s.provider:'';
 $('srcFEndpoint').value=s?(s.endpoint||''):'';$('srcFEndpoint').disabled=!!(s&&s.builtin);
 $('srcFProbePath').value=s?(s.probe_path||''):'';$('srcFProbePath').disabled=!!(s&&s.builtin);
 $('srcFStatus').value=s?(s.status||'active'):'active';
  $('srcFPriority').value=s?s.priority:100;
 $('srcFPublished').checked=!!(s&&s.published);$('srcFPublished').disabled=!(s&&s.publishable);
 $('srcFSelectable').checked=!!(s&&s.user_selectable);$('srcFSelectable').disabled=!s||!(s.category==='news'||s.category==='search')||!s.publishable;
 $('srcFormMsg').innerText='';$('srcFSave').disabled=false;srcFormTip('');
 $('srcFormModal').classList.add('on');
}
function srcFormClose(){$('srcFormModal').classList.remove('on');srcManageState.editing=''}
function srcFormTip(t,bad){var el=$('srcFormMsg');if(!el)return;el.innerText=t||'';el.style.color=bad?'#ff9ba5':'#8faec5'}
async function srcFormSave(){
 var id=$('srcFId').value.trim(),create=!srcManageState.editing;
 if(!id){srcFormTip('来源 ID 必填',true);return}
 var category=$('srcFCategory').value;
 if(create&&!srcIsDataCat(category)){srcFormTip('数据来源仅允许行情/财经资讯/财经检索分类',true);return}
  var body={id:id,category:category,name:$('srcFName').value.trim(),provider:$('srcFProvider').value.trim(),endpoint:$('srcFEndpoint').value.trim(),probe_path:$('srcFProbePath').value.trim(),status:$('srcFStatus').value,priority:parseInt($('srcFPriority').value,10)||0,published:$('srcFPublished').checked,user_selectable:$('srcFSelectable').checked};
 var btn=$('srcFSave');btn.disabled=true;srcFormTip('保存中…',false);
 try{await api('/api/admin/sources/'+(create?'create':'update'),{method:'POST',body:body});toast(create?'来源已登记':'来源已更新');srcFormClose();srcReload()}
 catch(e){srcFormTip(e.message,true);btn.disabled=false}
}
async function srcDelete(id){
 var item=(srcManageState.items||[]).filter(function(x){return x.id===id})[0];var name=item?item.name:id;
 if(!confirm('删除来源「'+(name||id)+'」？其用户偏好、健康流水和用量记录会一并删除。'))return;
 try{await api('/api/admin/sources/delete',{method:'POST',body:{id:id}});toast('来源已删除');srcReload()}catch(e){toast(e.message,true)}
}
async function srcTest(id,btn){
 if(btn){btn.disabled=true;btn.innerText='测试中…'}
 try{var r=await api('/api/admin/sources/test',{method:'POST',body:{id:id}});var msg='测试：'+(r.health_label||r.health||'--')+' · HTTP '+(r.status_code||'--')+' · '+(r.latency_ms||0)+'ms'+(r.error?(' · '+r.error):'');toast(msg,!r.ok);srcReload()}
 catch(e){toast(e.message,true);if(btn){btn.disabled=false;btn.innerText='测试'}}
}
async function srcCheckAll(){
 if(!confirm('对全部可探测来源执行一次探活？可能需要 10-30 秒。'))return;
 var b=$('srcCheckAllBtn');if(b){b.disabled=true;b.innerText='检查中…'}
 try{var r=await api('/api/admin/sources/check-all',{method:'POST'});toast('已检查 '+(r.checked||0)+' 个来源，正常 '+(r.ok_count||0)+' 个');srcReload()}
 catch(e){toast(e.message,true);if(b){b.disabled=false;b.innerText='全量探活'}}
}
async function srcHealthSave(){
 var interval=parseInt($('srcHInterval').value,10);
 if(isNaN(interval)||interval<60||interval>86400){toast('检查间隔需在 60-86400 秒之间',true);return}
 try{await api('/api/admin/sources/health-settings',{method:'POST',body:{enabled:$('srcHAuto').checked,interval_sec:interval}});toast('自动健康检查设置已保存');srcManageRefresh()}catch(e){toast(e.message,true)}
}
async function eligTab(tab,btn){
 state.eligTab=tab||'policy';
 document.querySelectorAll('#eligTabs .v46-tab').forEach(function(b){b.classList.toggle('on',b.getAttribute('data-tab')===state.eligTab)});
 if(btn){btn.classList.add('on')}
 v46SetUrl('eligibility',state.eligTab);
 var panel=$('eligPanel'); if(!panel)return;
 if(state.eligTab==='policy')return eligPolicyPanel(panel);
 if(state.eligTab==='users')return eligUsersPanel(panel);
 return eligEventsPanel(panel);
}
async function eligPolicyPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载资格策略…</div>';
 try{
  var d=await api('/api/admin/eligibility/policy');var p=d.policy||{};var caps=p.experience_days||{};var assets=p.min_assets_20d||{};var quiz=p.require_quiz||{};
  var rows=[{k:'board_gem',n:'创业板'},{k:'board_star',n:'科创板'},{k:'board_bse',n:'北交所'},{k:'board_etf',n:'ETF / LOF'},{k:'board_cb',n:'可转债'},{k:'st',n:'ST / *ST'}];
  var form='<div class="src-form-grid">'+
   '<label>策略版本<input class="input" id="eligVersion" value="'+esc(p.version||'')+'"></label>'+
   '<label>默认有效期（天）<input class="input" id="eligValidDays" type="number" value="'+(p.default_valid_days||365)+'"></label>'+
   '<label>口径<select class="input" id="eligPreset"><option value="game" '+(p.preset==='game'?'selected':'')+'>游戏默认</option><option value="strict" '+(p.preset==='strict'?'selected':'')+'>实盘参考</option></select></label></div>'+
   '<div class="table-wrap"><table><thead><tr><th>板块</th><th>交易经验（天）</th><th>20 日日均资产（元）</th><th>需风险确认</th></tr></thead><tbody>'+
   rows.map(function(x){return '<tr><td><b>'+x.n+'</b></td><td><input class="input" type="number" id="eligExp_'+x.k+'" value="'+(caps[x.k]||0)+'"></td><td><input class="input" type="number" id="eligAsset_'+x.k+'" value="'+(assets[x.k]||0)+'"></td><td><input class="ui-check" type="checkbox" id="eligQuiz_'+x.k+'" '+(quiz[x.k]?'checked':'')+'></td></tr>'}).join('')+
   '</tbody></table></div><div class="src-row-actions" style="margin-top:12px"><button class="btn primary" onclick="eligSavePolicy()">保存策略</button><button class="btn" onclick="eligTab(\'policy\')">刷新</button></div>'+
   '<p class="hint">主板默认开通、不可撤销；策略变更会记录审计流水，已授予资格不因当日资产波动自动撤销。</p>';
  var impacts=d.items||[];
  panel.innerHTML=v46Section('板块准入策略',form,'管理端可切换游戏默认/实盘参考口径；未知板块默认拒绝')+
   v46Section('当前门槛摘要',v46Table(['板块','经验','20日日均','风险确认'],impacts,function(x){return '<tr><td>'+esc(x.label)+'</td><td class="mono">'+fmt(x.experience_days,0)+' 天</td><td class="mono">¥'+fmt(x.min_assets_20d,0)+'</td><td>'+(x.require_quiz?'<span class="src-pill warn">需要</span>':'<span class="src-pill">不需要</span>')+'</td></tr>'}),'');
 }catch(e){v46Error(panel,e)}
}
async function eligSavePolicy(){
 try{
  var caps=['board_gem','board_star','board_bse','board_etf','board_cb','st'];var exp={},assets={},quiz={};
  caps.forEach(function(k){exp[k]=parseInt($('eligExp_'+k).value,10)||0;assets[k]=parseFloat($('eligAsset_'+k).value)||0;quiz[k]=!!$('eligQuiz_'+k).checked});
  var p={version:$('eligVersion').value.trim(),preset:$('eligPreset').value,experience_days:exp,min_assets_20d:assets,require_quiz:quiz,default_valid_days:parseInt($('eligValidDays').value,10)||365};
  await api('/api/admin/eligibility/policy',{method:'POST',body:{policy:p,reason:'管理端调整资格策略'}});
  toast('资格策略已保存');eligPolicyPanel($('eligPanel'));
 }catch(e){toast(e.message,true)}
}
async function eligUsersPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载用户资格…</div>';
 try{
  var d=await api('/api/admin/eligibility/users?limit=200');var items=d.items||[];var c=d.counts||{};
  var kpis='<div class="v46-kpis"><div class="v46-kpi"><span>已开通</span><b class="ok">'+(c.granted||0)+'</b></div><div class="v46-kpi"><span>可申请</span><b>'+(c.eligible||0)+'</b></div><div class="v46-kpi"><span>待风险确认</span><b>'+(c.quiz_required||0)+'</b></div><div class="v46-kpi"><span>未达标</span><b class="warn">'+(c.denied||0)+'</b></div><div class="v46-kpi"><span>受限用户</span><b class="warn">'+(c.restricted||0)+'</b></div></div>';
  var rows=items.map(function(x){
   var caps=x.capabilities||{};var labels=['board_gem','board_star','board_bse','board_etf','board_cb','st'];
   var pills=labels.map(function(k){var v=caps[k]||{};var ok=v.allowed;return '<span class="src-pill '+(ok?'ok':'danger')+'">'+esc(v.label||k)+'</span>'}).join(' ');
   return '<tr><td><b>'+esc(x.username)+'</b><div class="code">'+esc(x.nickname||'')+' · #'+x.user_id+'</div></td><td class="mono">¥'+fmt((x.current||{}).assets_20d,0)+'</td><td class="mono">'+fmt((x.current||{}).experience_days,0)+' 天</td><td>'+pills+'</td><td>'+(x.restricted?'<span class="src-pill warn">受限</span>':'<span class="src-pill ok">正常</span>')+'</td><td><button class="btn mini" onclick="eligGrant('+x.user_id+')">授予</button><button class="btn mini" onclick="eligRevoke('+x.user_id+')">撤销</button><button class="btn mini" onclick="eligEventsFor('+x.user_id+')">流水</button></td></tr>';
  }).join('');
  panel.innerHTML=kpis+v46Section('用户授权',rows?'<div class="table-wrap"><table><thead><tr><th>用户</th><th>20 日日均</th><th>交易经验</th><th>板块资格</th><th>状态</th><th>操作</th></tr></thead><tbody>'+rows+'</tbody></table></div>':'<div class="src-empty">暂无用户</div>','授予/撤销均记录原因、有效期、操作人和审计流水；已持仓资格失效自动转为仅可卖出');
 }catch(e){v46Error(panel,e)}
}
function eligAskCap(){var v=prompt('资格类型：board_gem / board_star / board_bse / board_etf / board_cb / st','board_gem');return v?String(v).trim():''}
async function eligGrant(uid){
 var cap=eligAskCap();if(!cap)return;
 var reason=prompt('授予原因（必填）','管理端授予');if(reason===null)return;
 var days=prompt('有效期天数','365');if(days===null)return;
 try{await api('/api/admin/eligibility/grant',{method:'POST',body:{user_id:uid,capability:cap,reason:reason,valid_days:parseInt(days,10)||365}});toast('已授予 '+cap);eligUsersPanel($('eligPanel'))}catch(e){toast(e.message,true)}
}
async function eligRevoke(uid){
 var cap=eligAskCap();if(!cap)return;
 var reason=prompt('撤销原因（必填）','管理端撤销');if(reason===null)return;
 try{await api('/api/admin/eligibility/revoke',{method:'POST',body:{user_id:uid,capability:cap,reason:reason}});toast('已撤销 '+cap);eligUsersPanel($('eligPanel'))}catch(e){toast(e.message,true)}
}
async function eligEventsFor(uid){state.eligUser=uid;state.eligTab='events';var b=document.querySelector('#eligTabs .v46-tab[data-tab=events]');eligTab('events',b)}
async function eligEventsPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载资格流水…</div>';
 try{
  var q=state.eligUser?('?user_id='+state.eligUser+'&limit=100'):'?limit=100';var d=await api('/api/admin/eligibility/events'+q);var rows=d.items||[];
  panel.innerHTML=v46Section('资格审计流水',v46Table(['时间','用户','能力','动作','变更','原因','操作人'],rows,function(x){return '<tr><td class="mono">'+esc((x.created_at||'').replace('T',' ').slice(0,19))+'</td><td class="mono">#'+x.user_id+'</td><td>'+esc(x.capability||'-')+'</td><td>'+esc(x.action||'-')+'</td><td class="mono">'+esc((x.before_status||'-')+' → '+(x.after_status||'-'))+'</td><td>'+esc(x.reason||'-')+'</td><td>'+esc(x.operator||'-')+'</td></tr>'}),state.eligUser?('仅显示用户 #'+state.eligUser):'最近 100 条');
 }catch(e){v46Error(panel,e)}
}

/* ==================== 复盘（管理端） ==================== */
var v46DrState={items:[],sel:null,cur:null,detailSeq:0};
function v46DrBiasCls(b){
  b=String(b||'');
  if(b==='bull'||b==='偏多'||b==='up')return 'up';
  if(b==='bear'||b==='偏空'||b==='down')return 'down';
  return 'gold';
}
function v46DrRiskCls(lv){lv=String(lv||'');if(lv==='high'||lv==='高')return 'high';if(lv==='medium'||lv==='中')return 'mid';return 'low'}
function v46DrUserName(uid){var arr=v46DrState.items||[];for(var i=0;i<arr.length;i++){if(Number(arr[i].user_id)===Number(uid))return arr[i].username||('#'+uid)}return '#'+uid}
function v46DrSec(title,dot,body,extra){return '<section class="drv-sec"><div class="drv-sec-h"><span class="dot '+(dot||'')+'"></span><b>'+esc(title)+'</b>'+(extra||'')+'</div>'+body+'</section>'}
function v46DrItems(arr,empty,mode,listId,clamp){
  arr=arr||[];
  if(!arr.length)return '<div class="drv-empty">'+esc(empty||'暂无')+'</div>';
  var h='<div class="drv-items'+(clamp?' drv-clamp':'')+'"'+(listId?' id="'+listId+'"':'')+'>';
  for(var i=0;i<arr.length;i++){
    var txt=String(arr[i]==null?'':arr[i]);
    var left='';
    if(mode==='num'||mode==='gold'){left='<span class="idx">'+(i+1)+'</span>'}
    else if(mode==='warn'){
      var m=txt.match(/^([^：:]{1,14})[：:]\s*(.*)$/);
      if(m){left='<span class="tag warn">'+esc(m[1])+'</span>';txt=m[2]}
      else{left='<span class="tag warn">!</span>'}
    }else if(mode==='hold'){
      if(/^持仓/.test(txt))left='<span class="tag hold">持仓</span>';
      else left='<span class="idx">•</span>';
    }
    h+='<div class="drv-li'+(mode==='gold'?' gold':'')+'">'+left+'<span class="txt">'+esc(txt)+'</span></div>';
  }
  return h+'</div>';
}
function v46DrToggleKp(btn){
  var el=$('v46DrKpList');if(!el)return;
  var c=el.classList.toggle('drv-clamp');
  btn.textContent=c?('展开全部 '+el.children.length+' 条 ▾'):'收起 ▴';
}
function v46DrParseCtx(txt){
  var lines=String(txt||'').split(/\r?\n/),out=[],cur=null;
  lines.forEach(function(ln){
    var s=ln.replace(/\s+$/,'');if(!s)return;
    var m=s.match(/^【([^】]+)】\s*(.*)$/);
    if(m){cur={t:m[1],b:m[2]};out.push(cur);return}
    if(/^以上/.test(s)){cur={t:'说明',b:s};out.push(cur);return}
    if(!cur){cur={t:'概览',b:s};out.push(cur)}
    else cur.b+=(cur.b?'\n':'')+s;
  });
  return out;
}
function v46DrToggleCtx(btn){var sec=$('v46DrCtx');if(!sec)return;var open=sec.classList.toggle('open');btn.textContent=open?'收起 ▴':'展开 ▾'}
function v46DrToggleCtxRaw(btn){var sec=$('v46DrCtx');if(!sec)return;var raw=sec.classList.toggle('raw');btn.textContent=raw?'切换结构化':'切换原文'}
function v46DrCopyCtx(){
  var txt=v46DrState.cur&&v46DrState.cur.prior_context?v46DrState.cur.prior_context:'';
  if(!txt){toast('无先导上下文可复制',true);return}
  var done=function(){toast('先导上下文已复制')};
  var fail=function(){toast('复制失败，请手动选择文本复制',true)};
  try{if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(txt).then(done,fail);return}}catch(e){}
  try{var ta=document.createElement('textarea');ta.value=txt;ta.style.position='fixed';ta.style.left='-9999px';document.body.appendChild(ta);ta.select();var ok=document.execCommand('copy');document.body.removeChild(ta);if(ok)done();else fail()}catch(e2){fail()}
}
async function v46DailyReviewPanel(panel){
  var users=[];
  try{var ud=await api('/api/admin/v46/reports/users');users=ud.items||[]}catch(e){}
  var opts='<option value="">全部会员</option>'+users.map(function(u){return '<option value="'+u.id+'">#'+u.id+' '+esc(u.nickname||u.username||'')+'</option>'}).join('');
  v46DrState.items=[];v46DrState.sel=null;v46DrState.cur=null;v46DrState.detailSeq=0;
  panel.innerHTML='<div class="drv-bar"><div class="drv-bar-row">'
    +'<label class="drv-field"><span>会员</span><select class="input" id="v46DrUid">'+opts+'</select></label>'
    +'<label class="drv-field"><span>复盘交易日</span><input type="date" class="input" id="v46DrDate"></label>'
    +'<button class="btn primary" type="button" onclick="v46DrLoad()">查询</button>'
    +'<button class="btn" type="button" onclick="v46DrReset()">重置</button>'
    +'<span class="drv-sp"></span>'
    +'<button class="btn warn" type="button" onclick="v46DrGenerateAll()">补跑/生成</button>'
    +'</div><div class="drv-meta" id="v46DrMeta"><span>正在加载复盘记录…</span></div></div>'
    +'<div class="drv-layout"><aside class="drv-side"><div class="drv-side-h"><b>复盘记录</b><span class="drv-count" id="v46DrCount">--</span></div><div class="drv-side-list" id="v46DrList"><div class="drv-side-empty">加载中…</div></div></aside>'
    +'<section class="drv-main" id="v46DrDetail"><div class="drv-placeholder">正在加载…</div></section></div>';
  v46DrLoad();
}
function v46DrReset(){var u=$('v46DrUid'),d=$('v46DrDate');if(u)u.value='';if(d)d.value='';v46DrState.sel=null;v46DrLoad()}
function v46DrRenderMeta(uid,date,items){
  var el=$('v46DrMeta');if(!el)return;
  var cnt=$('v46DrCount');if(cnt)cnt.textContent=items.length+' 条';
  var um={},dm={},latest='';
  items.forEach(function(x){um[x.user_id]=1;dm[x.date]=1;if(String(x.generated_at||'')>latest)latest=String(x.generated_at||'')});
  var uname='全部会员';
  if(uid){var u=items.filter(function(x){return String(x.user_id)===String(uid)})[0];uname=u?('@'+(u.username||('#'+uid))):('#'+uid)}
  var parts=['<span>筛选 <b>'+esc(uname)+'</b></span>','<span>交易日 <b>'+esc(date||'全部')+'</b></span>','<span>共 <b>'+items.length+'</b> 条复盘</span>'];
  if(items.length)parts.push('<span>覆盖 <b>'+Object.keys(um).length+'</b> 位会员 · <b>'+Object.keys(dm).length+'</b> 个交易日</span>');
  if(latest)parts.push('<span>最近生成 <b>'+esc(latest)+'</b></span>');
  el.innerHTML=parts.join('');
}
function v46DrRenderList(items,sel){
  var box=$('v46DrList');if(!box)return;
  sel=sel||v46DrState.sel||{};
  box.innerHTML=items.map(function(x){
    var a=x.assessment||{};
    var uid=Number(x.user_id||0),date=String(x.date||'');
    var biasCls=v46DrBiasCls(a.bias||a.bias_label);
    var biasTxt=(a.bias_label||'--')+((a.score===null||a.score===undefined)?'':' '+a.score);
    var on=(Number(sel.uid)===uid&&String(sel.date)===date)?' on':'';
    var gen=String(x.generated_at||'').replace('T',' ').slice(5,16);
    return '<button type="button" class="drv-card'+on+'" data-key="'+uid+'|'+esc(date)+'" onclick="v46DrOpen('+uid+',\''+esc(date)+'\')">'
      +'<div class="drv-card-top"><span class="drv-card-date">'+esc(date)+'</span><span class="drv-bias '+biasCls+'">'+esc(biasTxt)+'</span></div>'
      +'<div class="drv-card-user">'+esc(x.username||('#'+uid))+'<span>#'+uid+'</span></div>'
      +'<div class="drv-card-sum">'+esc(x.summary||'暂无摘要')+'</div>'
      +'<div class="drv-card-foot">'+v46StatusBadge(x.status)+'<span>'+esc(gen||'--')+'</span></div>'
      +'</button>';
  }).join('');
}
function v46DrMarkSel(){
  var sel=v46DrState.sel;if(!sel)return;
  var key=Number(sel.uid)+'|'+String(sel.date);
  document.querySelectorAll('#v46DrList .drv-card').forEach(function(b){b.classList.toggle('on',b.getAttribute('data-key')===key)});
}
async function v46DrLoad(){
  var box=$('v46DrList');if(!box)return;
  var uid=($('v46DrUid')||{}).value||'',date=($('v46DrDate')||{}).value||'';
  box.innerHTML='<div class="drv-side-empty">加载中…</div>';
  var meta=$('v46DrMeta');if(meta)meta.innerHTML='<span>正在加载复盘记录…</span>';
  try{
    var d=await api('/api/admin/daily-reviews?limit=80&uid='+encodeURIComponent(uid)+'&date='+encodeURIComponent(date));
    var items=d.items||[];
    v46DrState.items=items;
    v46DrRenderMeta(uid,date,items);
    if(!items.length){
      box.innerHTML='<div class="drv-side-empty">暂无复盘记录<br>交易日收盘后 15:35 自动生成，或点击「补跑/生成」</div>';
      var det=$('v46DrDetail');if(det)det.innerHTML='<div class="drv-placeholder">当前筛选条件下暂无复盘记录</div>';
      v46DrState.cur=null;return;
    }
    var sel=v46DrState.sel;
    var found=sel?items.filter(function(x){return Number(x.user_id)===Number(sel.uid)&&String(x.date)===String(sel.date)})[0]:null;
    if(!found)sel={uid:Number(items[0].user_id),date:items[0].date};
    v46DrState.sel=sel;
    v46DrRenderList(items,sel);
    await v46DrOpen(sel.uid,sel.date);
  }catch(e){
    box.innerHTML='<div class="drv-side-empty">'+esc(e.message||e)+'</div>';
    var det2=$('v46DrDetail');if(det2)det2.innerHTML='<div class="drv-placeholder">加载失败：'+esc(e.message||e)+'</div>';
  }
}
function v46DrDetailHtml(rv,uid){
  var a=rv.assessment||{},t=rv.trading||{},dec=rv.decisions||{},da=rv.data||{},lg=rv.logs||{};
  var ms=da.market_stats||null,pms=da.prev_market_stats||null;
  uid=Number(uid||rv.user_id||0);
  var uname=v46DrUserName(uid);
  var biasCls=v46DrBiasCls(a.bias||a.bias_label);
  var hasScore=(a.score!==null&&a.score!==undefined&&a.score!=='');
  var score=hasScore?Math.max(0,Math.min(100,Number(a.score)||0)):0;
  var confTxt=(a.confidence===null||a.confidence===undefined||a.confidence==='')?'--':(a.confidence+'%');
  var riskCls=v46DrRiskCls(a.risk_level||a.risk_label);
  var trigMap={auto:'自动调度',manual:'手动触发'};
  var total=Number(t.total_assets)||0,cash=Number(t.cash)||0,pnl=Number(t.day_pnl)||0,ret=Number(t.day_ret_pct)||0;
  var pnlCls=pnl>0.005?'up':(pnl<-0.005?'down':'');
  var retCls=ret>0.0001?'drv-up':(ret<-0.0001?'drv-down':'');
  var posList=t.positions||[];
  var posCount=(t.position_count===null||t.position_count===undefined)?posList.length:Number(t.position_count||0);
  var posRatio=total>0?Math.max(0,Math.min(100,((total-cash)/total)*100)):0;
  var mv=Math.max(0,total-cash);
  var h='<div class="drv-detail">';
  h+='<div class="drv-hero"><div class="drv-panel drv-hero-main">';
  h+='<div class="drv-eyebrow"><span>复盘</span><span class="v46-badge '+(rv.status==='partial'?'warn':'ok')+'">'+(rv.status==='partial'?'部分数据':'数据完整')+'</span><span>触发方式：'+esc(trigMap[rv.trigger]||rv.trigger||'--')+'</span></div>';
  h+='<div class="drv-title"><span class="d">'+esc(rv.date||'--')+'</span><span class="arrow">→</span><span class="n">下一交易日 '+esc(rv.next_trading_date||'--')+'</span><span class="u">'+esc(uname)+' · #'+uid+'</span></div>';
  h+='<div class="drv-summary">'+esc(rv.summary||'暂无复盘摘要')+'</div>';
  h+='<div class="drv-hero-foot"><span class="gen">生成于 '+esc(rv.generated_at||'--')+'</span><button class="btn mini" type="button" onclick="arepOpenUser('+uid+')">查看会员报表 →</button><button class="btn mini" type="button" onclick="v46DrGenerate('+uid+',\''+esc(rv.date||'')+'\')">重算此复盘</button></div>';
  h+='</div>';
  h+='<div class="drv-verdict '+biasCls+'"><div class="drv-verdict-top"><span>次日市场评估</span><span>'+(rv.next_trading_date?'目标交易日 '+esc(rv.next_trading_date):'')+'</span></div>';
  h+='<div class="drv-verdict-main"><b>'+esc(a.bias_label||'--')+'</b><span class="drv-score"><b>'+(hasScore?esc(String(a.score)):'--')+'</b><small>/100</small></span></div>';
  h+='<div class="drv-meter" title="综合评分 '+(hasScore?esc(String(a.score)):'--')+' / 100"><i style="width:'+score+'%"></i></div>';
  h+='<div class="drv-verdict-meta"><span>置信度 <b>'+esc(confTxt)+'</b></span><span>风险等级 <b class="drv-risk '+riskCls+'">'+esc(a.risk_label||'--')+'</b></span></div></div></div>';
  h+='<div class="drv-kpis">';
  h+='<div class="drv-kpi"><div class="k">总资产</div><div class="v">¥'+fmt(total,2)+'</div><div class="s">现金 ¥'+fmt(cash,2)+' · 净流入 '+arepSigned(t.net_flow)+'</div></div>';
  h+='<div class="drv-kpi '+pnlCls+'"><div class="k">当日盈亏</div><div class="v '+(pnlCls?'drv-'+pnlCls:'')+'">'+arepSigned(pnl)+'</div><div class="s">收益率 <b class="'+retCls+'">'+arepPct(ret)+'</b> · 已实现 '+arepSigned(t.realized_pnl)+'</div></div>';
  h+='<div class="drv-kpi purple"><div class="k">持仓与仓位</div><div class="v">'+posCount+'<small> 只</small></div><div class="s">仓位 '+posRatio.toFixed(1)+'% · 市值 ¥'+fmt(mv,2)+' · 费用 ¥'+fmt(t.fees,2)+'</div></div>';
  h+='<div class="drv-kpi gold"><div class="k">当日成交</div><div class="v">'+(Number(t.trade_count)||0)+'<small> 笔</small></div><div class="s">买入 '+(Number(t.buy_count)||0)+' 笔 ¥'+fmt(t.buy_amount,2)+' · 卖出 '+(Number(t.sell_count)||0)+' 笔 ¥'+fmt(t.sell_amount,2)+'</div></div>';
  h+='</div>';
  var chips='';
  if(ms&&ms.up!==null&&ms.up!==undefined){
    chips+='<span class="drv-chip up">上涨 <b>'+Number(ms.up||0)+'</b></span>';
    chips+='<span class="drv-chip down">下跌 <b>'+Number(ms.down||0)+'</b></span>';
    chips+='<span class="drv-chip">平盘 <b>'+Number(ms.flat||0)+'</b></span>';
    chips+='<span class="drv-chip up">涨停 <b>'+Number(ms.limit_up||0)+'</b></span>';
    chips+='<span class="drv-chip down">跌停 <b>'+Number(ms.limit_down||0)+'</b></span>';
    chips+='<span class="drv-chip">炸板 <b>'+Number(ms.broken||0)+'</b></span>';
    chips+='<span class="drv-chip">炸板率 <b>'+Number(ms.broken_rate_pct||0).toFixed(1)+'%</b></span>';
    chips+='<span class="drv-chip gold">情绪温度 <b>'+Number(ms.temperature||0)+'</b></span>';
    if(ms.breadth_pct!==undefined&&ms.breadth_pct!==null)chips+='<span class="drv-chip">上涨占比 <b>'+Number(ms.breadth_pct||0).toFixed(1)+'%</b></span>';
    if(Number(ms.amount)>0)chips+='<span class="drv-chip">两市成交 <b>'+fmt(Number(ms.amount)/1e8,0)+' 亿</b></span>';
    if(pms&&pms.breadth_pct!==undefined&&pms.breadth_pct!==null){var bd=Number(ms.breadth_pct||0)-Number(pms.breadth_pct||0);chips+='<span class="drv-chip '+(bd>0.05?'up':(bd<-0.05?'down':''))+'">宽度较前日 <b>'+(bd>=0?'+':'')+bd.toFixed(1)+' 个点</b><small>'+esc(pms.date||'')+'</small></span>'}
  }
  if(da.equal_weight_count)chips+='<span class="drv-chip '+(Number(da.equal_weight_pct)>=0?'up':'down')+'">全市场等权 <b>'+arepPct(da.equal_weight_pct)+'</b><small>样本 '+Number(da.equal_weight_count)+' 只</small></span>';
  if(da.index_code&&Number(da.index_close)>0)chips+='<span class="drv-chip">'+esc(String(da.index_code).toUpperCase())+' <b>'+fmt(da.index_close,2)+'</b><small>'+arepPct(da.index_pct)+'</small></span>';
  if(!chips)chips='<div class="drv-empty">市场宽度数据缺失</div>';
  var n0=function(v){return Number(v)||0};
  var models=(da.trace_models||[]).join(' / ')||'--';
  var traceSub='降级 '+n0(da.trace_fallbacks)+' 次 · 平均延迟 '+n0(da.trace_latency_avg_ms)+'ms';
  if(n0(da.trace_tokens)>0)traceSub+=' · '+fmt(da.trace_tokens,0)+' tokens';
  var stats='<div class="drv-stats">';
  stats+='<div class="drv-stat"><div class="k">自主决策</div><div class="v">'+n0(dec.total)+' 条</div><div class="s">买 '+n0(dec.buy)+' · 卖 '+n0(dec.sell)+' · 观望 '+n0(dec.hold)+' · 执行 '+n0(dec.executed)+' · 未执行 '+n0(dec.not_executed)+'</div></div>';
  stats+='<div class="drv-stat" title="通过 '+n0(dec.passed)+' · 驳回 '+n0(dec.rejected)+' · 计划 '+n0(dec.planned)+' · 候选 '+n0(dec.candidate)+' · 落库 '+n0(dec.recorded)+'"><div class="k">决策证据链</div><div class="v">'+n0(dec.records_total)+' 条</div><div class="s">通过 '+n0(dec.passed)+' · 驳回 '+n0(dec.rejected)+' · 计划 '+n0(dec.planned)+' · 候选 '+n0(dec.candidate)+' · 落库 '+n0(dec.recorded)+'</div></div>';
  stats+='<div class="drv-stat"><div class="k">盘前计划</div><div class="v">'+n0(dec.preopen_rounds)+' 轮</div><div class="s">运行 '+n0(dec.runs_total)+' 次 · 成功 '+n0(dec.runs_ok)+' · 失败 '+n0(dec.runs_failed)+' · 跳过 '+n0(dec.runs_skipped)+'</div></div>';
  stats+='<div class="drv-stat" title="模型：'+esc(models)+'"><div class="k">AI 流水</div><div class="v">'+n0(da.traces)+' 次</div><div class="s">'+esc(traceSub)+'</div><div class="s">模型：'+esc(models)+'</div></div>';
  stats+='<div class="drv-stat"><div class="k">运行日志</div><div class="v">'+n0(lg.total)+' 条</div><div class="s">错误 '+n0(lg.errors)+' · 警告 '+n0(lg.warns)+'</div></div>';
  var op=dec.opportunity||{};
  stats+='<div class="drv-stat" title="未成交率 / 信号失效撤单率 / 空仓时间（收盘账本日频）/ 错过候选后续1日"><div class="k">机会成本</div><div class="v">'+Number(op.unfilled_rate_pct||0).toFixed(1)+'% <small>未成交率</small></div><div class="s">信号失效撤单 '+Number(op.signal_cancel_rate_pct||0).toFixed(1)+'% · 空仓占比 '+Number(op.idle_days_pct||0).toFixed(1)+'%（'+n0(op.idle_days)+'/'+n0(op.ledger_days)+'日）· 错过后续1日 '+(Number(op.missed_follow_return_pct)>0?'+':'')+Number(op.missed_follow_return_pct||0).toFixed(2)+'%（'+n0(op.missed_buy_orders)+'笔）</div></div>';
  stats+='</div>';
  var gaps=da.data_gaps||[];
  var gapHtml=gaps.length?'<div class="drv-gap">数据缺口：'+esc(gaps.join('；'))+'</div>':'';
  h+=v46DrSec('市场概况与运行数据','','<div class="drv-chips">'+chips+'</div>'+stats+gapHtml,'<span class="cnt">'+esc(ms&&ms.date?ms.date:(rv.date||''))+'</span>');
  var kp=a.key_points||[],plan=a.action_plan||[],cons=a.constraints||[],watch=a.watch_items||[];
  var kpExtra='<span class="cnt">'+kp.length+' 条</span>'+(kp.length>8?'<span class="sp"></span><button class="btn mini" type="button" onclick="v46DrToggleKp(this)">展开全部 '+kp.length+' 条 ▾</button>':'');
  var kpBody=v46DrItems(kp,'暂无要点','num','v46DrKpList',kp.length>8);
  var left='<div class="drv-col">'
    +v46DrSec('关键要点','',kpBody,kpExtra)
    +v46DrSec('次日操作计划','gold',v46DrItems(plan,'暂无操作计划','gold','',false),'<span class="cnt">'+plan.length+' 条</span>')
    +'</div>';
  var posHtml='';
  if(posList.length){
    posHtml+='<div class="drv-tbl-wrap"><table class="drv-tbl"><thead><tr><th>持仓标的</th><th class="num">股数</th><th class="num">现价</th><th class="num">市值</th><th class="num">浮盈</th></tr></thead><tbody>';
    posList.forEach(function(p){
      var pct=Number(p.profit_pct)||0,pf=Number(p.profit)||0;
      var c=pct>0.001?'drv-up':(pct<-0.001?'drv-down':'');
      var sub=esc(p.code||'');
      if(Number(p.sellable_next)>0)sub+=' · 可卖 '+Number(p.sellable_next);
      posHtml+='<tr><td><b>'+esc(p.name||p.code||'--')+'</b><div class="sub">'+sub+'</div></td>'
        +'<td class="num">'+Number(p.shares||0)+'</td><td class="num">'+fmt(p.current_price,2)+'</td><td class="num">'+fmt(p.market_value,2)+'</td>'
        +'<td class="num '+c+'">'+arepSigned(pf)+'<div class="sub">'+(pct>=0?'+':'')+pct.toFixed(2)+'%</div></td></tr>';
    });
    posHtml+='</tbody></table></div>';
  }
  var others=watch.filter(function(x){return !/^持仓/.test(String(x==null?'':x).trim())});
  if(others.length)posHtml+=v46DrItems(others,'','hold','',false);
  if(!posHtml)posHtml='<div class="drv-empty">暂无关注事项</div>';
  var right='<div class="drv-col">'
    +v46DrSec('约束条件','warn',v46DrItems(cons,'暂无约束条件','warn','',false),'<span class="cnt">'+cons.length+' 条</span>')
    +v46DrSec('关注事项与持仓','purple',posHtml,'<span class="cnt">'+(posList.length?('持仓 '+posList.length+' 只'):(watch.length+' 条'))+'</span>')
    +'</div>';
  h+='<div class="drv-grid">'+left+right+'</div>';
  var trades=t.trades||[];
  if(trades.length){
    var tb='<div class="drv-tbl-wrap"><table class="drv-tbl"><thead><tr><th>时间</th><th>标的</th><th>方向</th><th class="num">数量</th><th class="num">价格</th><th class="num">金额</th><th class="num">费用</th><th class="num">已实现盈亏</th><th>来源</th><th>原因</th></tr></thead><tbody>';
    trades.forEach(function(x){
      var isBuy=String(x.side||'')==='buy';
      var rp=Number(x.realized_pnl)||0;
      var rpc=rp>0.005?'drv-up':(rp<-0.005?'drv-down':'');
      var rs=String(x.reason||'');
      tb+='<tr><td class="mono">'+esc(String(x.time||'').slice(0,8))+'</td><td><b>'+esc(x.name||x.code||'--')+'</b><div class="sub">'+esc(x.code||'')+'</div></td>'
        +'<td><span class="trade-side '+(isBuy?'buy':'sell')+'">'+(isBuy?'买入':'卖出')+'</span></td>'
        +'<td class="num">'+Number(x.shares||0)+'</td><td class="num">'+fmt(x.price,2)+'</td><td class="num">'+fmt(x.amount,2)+'</td><td class="num">'+fmt(x.fees,2)+'</td>'
        +'<td class="num '+rpc+'">'+(isBuy?'--':arepSigned(rp))+'</td>'
        +'<td>'+esc(arepActor(x.source||x.strategy_id||''))+'</td><td class="reason" title="'+esc(rs)+'">'+esc(rs||'--')+'</td></tr>';
    });
    tb+='</tbody></table></div>';
    h+=v46DrSec('当日成交明细','',tb,'<span class="cnt">'+trades.length+' 笔</span>');
  }
  var tds=dec.top_decisions||[];
  if(tds.length){
    var db='<div class="drv-tbl-wrap"><table class="drv-tbl"><thead><tr><th>时间</th><th>标的</th><th>动作</th><th class="num">股数</th><th class="num">价格</th><th class="num">评分</th><th>状态</th><th>原因</th></tr></thead><tbody>';
    tds.forEach(function(x){
      var act=String(x.action||'').toLowerCase();
      var actTxt=act==='buy'?'买入':(act==='sell'?'卖出':(act==='hold'?'观望':(act||'--')));
      var actCls=act==='buy'?'buy':(act==='sell'?'sell':'');
      var rsn=String(x.reason||'');
      db+='<tr><td class="mono">'+esc(String(x.created_at||'').slice(0,8))+'</td><td><b>'+esc(x.name||x.code||'--')+'</b><div class="sub">'+esc(x.code||'')+'</div></td>'
        +'<td>'+(actCls?'<span class="trade-side '+actCls+'">'+actTxt+'</span>':esc(actTxt))+'</td>'
        +'<td class="num">'+Number(x.shares||0)+'</td><td class="num">'+fmt(x.price,2)+'</td><td class="num">'+fmt(x.score,1)+'</td>'
        +'<td>'+(x.executed?'<span class="v46-badge ok">已执行</span>':'<span class="v46-badge">未执行</span>')+'</td><td class="reason" title="'+esc(rsn)+'">'+esc(rsn||'--')+'</td></tr>';
    });
    db+='</tbody></table></div>';
    var trs=dec.top_rejects||[];
    if(trs.length){
      db+='<div class="drv-rej"><b>主要拒绝原因</b>'+trs.slice(0,8).map(function(x){return '<span class="drv-chip down">'+esc((x.code||'')+' '+(x.name||'')+(x.action?(' '+x.action):''))+' · '+esc(x.reason||'')+' ×'+Number(x.count||0)+'</span>'}).join('')+'</div>';
    }
    h+=v46DrSec('AI 决策记录','',db,'<span class="cnt">展示 '+tds.length+' 条</span>');
  }
  var ctx=String(rv.prior_context||'').trim();
  var segs=v46DrParseCtx(ctx);
  var ctxH='<section class="drv-sec drv-ctx" id="v46DrCtx"><div class="drv-sec-h"><span class="dot purple"></span><b>先导上下文</b><span class="cnt">'+segs.length+' 段</span><span class="sp"></span>';
  if(ctx)ctxH+='<button class="btn mini" type="button" onclick="v46DrToggleCtxRaw(this)">切换原文</button><button class="btn mini" type="button" onclick="v46DrCopyCtx()">复制全文</button><button class="btn mini" type="button" onclick="v46DrToggleCtx(this)">展开 ▾</button>';
  ctxH+='</div>';
  if(ctx){
    ctxH+='<div class="drv-ctx-meta">下一交易日注入决策提示词，由系统在每次 AI 决策前自动读取；请结合当日实时行情独立判断，不机械照搬。</div>';
    ctxH+='<div class="drv-ctx-body"><div class="drv-ctx-norm">'+segs.map(function(s){return '<div class="drv-ctx-seg"><div class="drv-ctx-t">'+esc(s.t)+'</div><div class="drv-ctx-b">'+esc(s.b)+'</div></div>'}).join('')+'</div>';
    ctxH+='<pre class="drv-ctx-raw">'+esc(ctx)+'</pre></div>';
  }else{
    ctxH+='<div class="drv-empty">该复盘未生成先导上下文</div>';
  }
  h+=ctxH+'</section>';
  return h+'</div>';
}
async function v46DrOpen(uid, date){
  var box=$('v46DrDetail');if(!box)return;
  uid=Number(uid)||0;date=String(date||'');
  v46DrState.sel={uid:uid,date:date};
  v46DrMarkSel();
  var seq=(v46DrState.detailSeq||0)+1;v46DrState.detailSeq=seq;
  box.innerHTML='<div class="drv-placeholder">加载详情中…</div>';
  try{
    var d=await api('/api/admin/daily-reviews?full=1&uid='+uid+'&date='+encodeURIComponent(date));
    if(seq!==v46DrState.detailSeq)return;
    if(!d||!d.ok||!d.review)throw new Error((d&&d.error)||'读取失败');
    v46DrState.cur=d.review;
    box.innerHTML=v46DrDetailHtml(d.review,uid);
  }catch(e){
    if(seq!==v46DrState.detailSeq)return;
    box.innerHTML='<div class="drv-sec"><div class="drv-placeholder">复盘详情加载失败：'+esc(e.message||e)+'</div><div class="drv-placeholder"><button class="btn mini" type="button" onclick="v46DrOpen('+uid+',\''+esc(date)+'\')">重试</button></div></div>';
  }
}
async function v46DrGenerate(uid, date){
  if(!confirm('重算 ' + date + ' 的复盘？已有记录会被覆盖。')) return;
  try{
    var r = await api('/api/admin/daily-reviews', {method:'POST', body:{action:'generate', uid:uid, date:date, force:true}});
    if(!r || !r.ok) throw new Error((r && r.error) || '生成失败');
    v46DrState.sel={uid:Number(uid)||0,date:String(date||'')};
    toast('复盘已重算'); await v46DrLoad();
  }catch(e){ toast(e.message || String(e), true); }
}
async function v46DrGenerateAll(){
  var date = ($('v46DrDate') || {}).value || '';
  if(!confirm('为所有活跃会员生成/补跑 ' + (date || '最近已收盘交易日') + ' 的复盘？已存在的记录会跳过。')) return;
  try{
    var r = await api('/api/admin/daily-reviews', {method:'POST', body:{action:'generate', date:date, force:false}});
    if(!r || !r.ok) throw new Error((r && r.error) || '生成失败');
    toast('生成 ' + (r.generated || 0) + ' 条，跳过 ' + (r.skipped || 0) + ' 条');
    await v46DrLoad();
  }catch(e){ toast(e.message || String(e), true); }
}
/* ==================== 报表中心（管理端全用户投资报表） ==================== */
var AREP={preset:'30',start:'',end:'',uid:'',users:null,overview:null,user:null,trades:null,page:1,pageSize:50,q:'',side:'all',tradeUid:'all',resizeTimer:0};
var AREP_ACTOR={ai_auto:'AI 自主',ai_advice:'AI 建议',ai:'AI 建议',human:'人工',manual:'人工'};
var AREP_USERS_P=null;
function arepShort(v){v=Number(v)||0;var a=Math.abs(v);if(a>=100000000)return (v/100000000).toFixed(2)+'亿';if(a>=10000)return (v/10000).toFixed(1)+'万';return fmt(v,0)}
function arepPct(v){if(v===null||v===undefined||v===''||isNaN(Number(v)))return '--';var n=Number(v);return (n>=0?'+':'')+n.toFixed(2)+'%'}
function arepCls(v){v=Number(v)||0;return v>0.0000001?'arep-up':(v<-0.0000001?'arep-down':'arep-flat')}
function arepSigned(v){v=Number(v)||0;if(Math.abs(v)<0.005)return '¥0.00';return (v>0?'+':'-')+'¥'+fmt(Math.abs(v),2)}
function arepTd(v,txt,c){var has=(v!==null&&v!==undefined&&v!==''&&isFinite(Number(v)));return '<td class="num'+(c?' '+c:'')+'"'+(has?' data-sort-value="'+Number(v).toFixed(4)+'"':'')+'>'+txt+'</td>'}
function arepActor(a){a=String(a||'').trim();return a?(AREP_ACTOR[a]||a):'未标注'}
function arepTime(s){s=String(s||'');return s?s.replace('T',' ').slice(0,19):'--'}
function arepCss(name,fb){try{var v=getComputedStyle(document.body).getPropertyValue(name);return (v&&v.trim())||fb}catch(e){return fb}}
function arepStatusBadge(s){var m={active:'正常',disabled:'已禁用',frozen:'已冻结',locked:'已锁定',deleted:'已注销'};return v46Badge(m[s]||s||'--',s==='active'?'ok':((s==='disabled'||s==='frozen'||s==='locked')?'warn':''))}
function arepMemberCell(x){x=x||{};var nick=x.nickname||'',un=x.username||'';var main=nick||un||('#'+(x.uid||x.id||''));var sub='';if(nick&&un)sub='@'+esc(un);else if(x.uid||x.id)sub='#'+(x.uid||x.id);return '<div><b style="color:#dcecff">'+esc(main)+'</b>'+(sub?'<div style="font-size:12px;color:#6886a2">'+sub+'</div>':'')+'</div>'}
function arepCsvCell(v){var s=String(v===null||v===undefined?'':v);if(/[",\r\n]/.test(s))return '"'+s.replace(/"/g,'""')+'"';return s}
function arepCsvLine(arr){return arr.map(arepCsvCell).join(',')}
function arepDownloadCSV(name,lines){var blob=new Blob(['\ufeff'+lines.join('\r\n')],{type:'text/csv;charset=utf-8'});var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=name;document.body.appendChild(a);a.click();setTimeout(function(){try{URL.revokeObjectURL(a.href)}catch(e){}if(a.parentNode)a.parentNode.removeChild(a)},600)}
function arepTbl(heads,rowsHtml,cols,wrapCls){
 var col=cols?'<colgroup>'+cols.map(function(w){return '<col style="width:'+w+'">'}).join('')+'</colgroup>':'';
 return '<div class="table-wrap'+(wrapCls?' '+wrapCls:'')+'"><table class="v46table arep-tbl">'+col+'<thead><tr>'+heads.join('')+'</tr></thead><tbody>'+(rowsHtml||'<tr><td colspan="'+heads.length+'" class="v46-empty">暂无数据</td></tr>')+'</tbody></table></div>';
}
function arepMetaSpan(k,v){return '<span>'+esc(k)+' <b>'+v+'</b></span>'}
function arepSetMeta(parts){var el=$('arepMeta');if(el)el.innerHTML=parts.join('')}
function arepRangeQuery(){var p=String(AREP.preset||'30'),s=String(AREP.start||'').trim(),e=String(AREP.end||'').trim();if(p==='custom'){if(s&&e&&s>e){toast('开始日期不能晚于结束日期',true);return null}return 'start='+encodeURIComponent(s)+'&end='+encodeURIComponent(e)}return 'preset='+encodeURIComponent(p)}
function arepTabId(){var b=v46CurrentTab('reports');return b?b.getAttribute('data-tab'):'overview'}
function arepReload(){var t=arepTabId(),b=v46TabButton('reports',t);if(b)v46Tab('reports',t,b);else refreshCurrent()}
function arepSyncPresetBtns(){document.querySelectorAll('#v46panel-reports .arep-presets button').forEach(function(b){b.classList.toggle('on',String(b.getAttribute('data-r'))===String(AREP.preset))})}
function arepSetPreset(r){AREP.preset=String(r);if(r!=='custom'){AREP.start='';AREP.end=''}else{AREP.start=(($('arepStart')||{}).value||'');AREP.end=(($('arepEnd')||{}).value||'')}AREP.page=1;arepReload()}
function arepDateEdited(){AREP.preset='custom';AREP.start=(($('arepStart')||{}).value||'');AREP.end=(($('arepEnd')||{}).value||'');arepSyncPresetBtns()}
function arepQuery(){var s=(($('arepStart')||{}).value||'').trim(),e=(($('arepEnd')||{}).value||'').trim();if(s&&e&&s>e){toast('开始日期不能晚于结束日期',true);return}AREP.preset='custom';AREP.start=s;AREP.end=e;AREP.page=1;arepReload()}
function arepApplyRespRange(d){if(!d)return;if(d.preset)AREP.preset=String(d.preset);if(d.start){AREP.start=d.start;var s=$('arepStart');if(s)s.value=d.start}if(d.end){AREP.end=d.end;var e=$('arepEnd');if(e)e.value=d.end}arepSyncPresetBtns()}
function arepToolbar(mode){
 var presets=[['7','近7日'],['30','近30日'],['90','近90日'],['all','全部'],['custom','自定义']];
 var ph=presets.map(function(x){return '<button type="button" data-r="'+x[0]+'" class="'+(String(AREP.preset)===x[0]?'on':'')+'" onclick="arepSetPreset(\''+x[0]+'\')">'+x[1]+'</button>'}).join('');
 var h='<div class="arep-bar"><div class="arep-range"><div class="arep-presets" role="group" aria-label="报表区间快捷选择">'+ph+'</div><div class="arep-date"><span>起</span><input class="input" type="date" id="arepStart" value="'+esc(AREP.start)+'" onchange="arepDateEdited()"><span>止</span><input class="input" type="date" id="arepEnd" value="'+esc(AREP.end)+'" onchange="arepDateEdited()"></div><button class="btn mini" type="button" onclick="arepQuery()">查询</button><button class="btn mini" type="button" onclick="arepReload()">刷新</button>';
 if(mode==='user'){
  h+='<select class="input arep-inline-select" id="arepUserSel" onchange="arepUserChanged(this.value)" aria-label="选择会员"><option value="">加载会员…</option></select>';
 }
 if(mode==='trades'){
  h+='<select class="input arep-inline-select" id="arepTradeUid" onchange="arepApplyTradeFilters()" aria-label="按会员筛选"><option value="all">全部会员</option></select>';
  h+='<select class="input" id="arepTradeSide" onchange="arepApplyTradeFilters()" aria-label="按方向筛选"><option value="all">全部方向</option><option value="buy">仅买入</option><option value="sell">仅卖出</option></select>';
  h+='<input class="input arep-trade-q" id="arepTradeQ" type="text" placeholder="代码 / 名称 / 会员 / 策略 / 原因" value="'+esc(AREP.q||'')+'" onkeydown="arepTradeSearchKey(event)">';
  h+='<button class="btn mini" type="button" onclick="arepApplyTradeFilters()">筛选</button><button class="btn mini" type="button" onclick="arepResetTradeFilters()">重置</button>';
 }
 var expFn=mode==='overview'?'arepExportOverview':(mode==='user'?'arepExportUser':'arepExportTrades');
 h+='<button class="btn mini" type="button" onclick="'+expFn+'()">导出 CSV</button></div><div class="arep-meta" id="arepMeta"><span>正在加载…</span></div></div>';
 return h;
}
function arepLoadUsers(force){
 if(AREP.users&&!force)return Promise.resolve(AREP.users);
 if(AREP_USERS_P&&!force)return AREP_USERS_P;
 AREP_USERS_P=api('/api/admin/v46/reports/users').then(function(d){AREP.users=d.items||[];AREP_USERS_P=null;return AREP.users}).catch(function(e){AREP_USERS_P=null;throw e});
 return AREP_USERS_P;
}
function arepFillUserSelect(selId,withAll,cur){
 var el=$(selId);if(!el)return;var us=AREP.users||[];var h=withAll?'<option value="all">全部会员</option>':(us.length?'':'<option value="">暂无会员</option>');
 us.forEach(function(u){var label=(u.nickname?u.nickname+' (@'+u.username+')':'@'+u.username)+' · #'+u.id;h+='<option value="'+u.id+'">'+esc(label)+'</option>'});
 el.innerHTML=h;
 if(withAll){el.value=(cur&&cur!=='all')?String(cur):'all';if((cur&&cur!=='all')&&el.value!==String(cur))el.value='all'}
 else if(cur&&us.some(function(u){return String(u.id)===String(cur)}))el.value=String(cur);
 else el.value=us.length?String(us[0].id):'';
}
async function v46RepOverview(panel){
 var rq=arepRangeQuery();if(!rq){panel.innerHTML='<div class="v46-empty">日期区间无效，请重新选择</div>';return}
 AREP.overview=null;
 panel.innerHTML=arepToolbar('overview')+'<div id="arepBody"><div class="v46-empty">正在生成全站报表…</div></div>';
 try{
  var d=await api('/api/admin/v46/reports/overview?'+rq);
  AREP.overview=d;arepApplyRespRange(d);
  var body=$('arepBody');if(!body)return;
  body.innerHTML=arepOverviewHtml(d);
  arepEqChart('arepEqChart','arepEqMeta',d.daily||[]);
  arepPnlChart('arepPnlChart',d.daily||[]);
  arepMonthChart('arepMonthChart',d.monthly||[]);
 }catch(e){var b=$('arepBody');if(b)b.innerHTML='<div class="v46-empty" style="color:#ff9ba5">全站报表加载失败：'+esc(e.message||e)+'</div>'}
}
function arepOverviewHtml(d){
 var s=d.summary||{};
 var meta=[];
 meta.push(arepMetaSpan('区间',esc(d.start)+' ~ '+esc(d.end)));
 meta.push(arepMetaSpan('会员',String(s.members||0)+' 人（有账本 '+(s.active_users||0)+' · 有成交 '+(s.trading_users||0)+'）'));
 if(d.data_start)meta.push(arepMetaSpan('可用账本',esc(d.data_start)+' ~ '+esc(d.data_end)));
 meta.push(arepMetaSpan('当前总资产（实时）','¥'+fmt(s.current_total_assets,2)));
 meta.push('<span>生成于 '+esc(String(d.generated_at||'').slice(11))+'</span>');
 arepSetMeta(meta);
 var h='';
 if(!d.has_data){
  h+='<div class="arep-empty" style="border:1px solid var(--line);border-radius:12px;background:#0b1726"><b>该区间暂无全站账本数据</b><br>'+esc(d.hint||'请调整起止日期或选择「全部」')+'</div>';
 }else{
  h+='<div class="arep-kpis">'+arepOverviewKpisHtml(d)+'</div>';
  h+=v46Section('全站资产与累计收益走势','<div class="arep-chart" id="arepEqChart"><div class="arep-empty">加载中…</div></div><div class="arep-legend"><span><i style="background:#5de0c0"></i>全站总资产（左轴）</span><span><i style="background:#ffbf69"></i>累计收益率 TWR（右轴）</span><span id="arepEqMeta"></span></div>','会员资产向前填充加总 · 剔除出入金');
  h+='<div class="arep-two">'+v46Section('全站每日盈亏','<div class="arep-chart sm" id="arepPnlChart"></div><div class="arep-legend"><span><i style="background:#ff9ba5"></i>盈利日</span><span><i style="background:#72e8c4"></i>亏损日</span><span>单位：元</span></div>','')+v46Section('全站月度盈亏','<div class="arep-chart sm" id="arepMonthChart"></div><div class="arep-legend"><span><i style="background:#ff9ba5"></i>月度盈利</span><span><i style="background:#72e8c4"></i>月度亏损</span><span>按自然月汇总</span></div>','')+'</div>';
 }
 h+=v46Section('会员收益排行',arepRankTableHtml(d.users||[]),(d.users||[]).length+' 位会员 · 区间盈亏降序 · 点击「查看报表」进入单用户报表');
 h+=v46Section('全站日度结算明细',arepDailyTableHtml(d.daily||[]),'共 '+(d.daily||[]).length+' 个账本日');
 h+=v46Section('全站月度汇总',arepMonthlyTableHtml(d.monthly||[]),'共 '+(d.monthly||[]).length+' 个月');
 var notes=(d.notes||[]).slice();
 if((s.unpriced_sells||0)>0)notes.push('有 '+s.unpriced_sells+' 笔卖出缺少成本批次记录（早期成交），已计入已实现盈亏，但不计入胜率与盈亏比');
 if(notes.length)h+='<div class="arep-note"><b>口径说明</b><br>'+notes.map(esc).join('<br>')+'</div>';
 return h;
}
function arepOverviewKpisHtml(d){
 var s=d.summary||{};
 var pfTxt='--';if(s.profit_factor!==null&&s.profit_factor!==undefined)pfTxt=Number(s.profit_factor).toFixed(2);else if((s.win_sells||0)>0&&(s.loss_sells||0)===0)pfTxt='∞';
 var decided=(s.win_sells||0)+(s.loss_sells||0);var winTxt=decided>0?Number(s.win_rate_pct||0).toFixed(1)+'%':'--';
 var dayDecided=(s.win_days||0)+(s.loss_days||0);var dayWinTxt=dayDecided>0?Number(s.day_win_rate_pct||0).toFixed(1)+'%':'--';
 var dd=Number(s.max_drawdown_pct||0);var c=[];
 c.push('<div class="arep-kpi '+(Number(s.pnl)>0?'up':(Number(s.pnl)<0?'down':''))+'"><div class="k">全站区间净收益（剔出入金）</div><div class="v '+arepCls(s.pnl)+'">'+arepSigned(s.pnl)+'</div><div class="s">区间收益率 <b class="'+arepCls(s.return_pct)+'">'+arepPct(s.return_pct)+'</b> · 基准资产 ¥'+fmt(s.base_assets,2)+'</div></div>');
 c.push('<div class="arep-kpi '+(Number(s.return_pct)>0?'up':(Number(s.return_pct)<0?'down':''))+'"><div class="k">全站区间收益率（时间加权 TWR）</div><div class="v '+arepCls(s.return_pct)+'">'+arepPct(s.return_pct)+'</div><div class="s">盈利 '+(s.profit_users||0)+' 人 / 亏损 '+(s.loss_users||0)+' 人 · 净流入 '+arepSigned(s.net_flow)+'</div></div>');
 c.push('<div class="arep-kpi gold"><div class="k">全站期末总资产</div><div class="v">¥'+fmt(s.end_assets,2)+'</div><div class="s">期初 ¥'+fmt(s.start_assets,2)+' · 当前实时 ¥'+fmt(s.current_total_assets,2)+'</div></div>');
 c.push('<div class="arep-kpi purple"><div class="k">参与会员</div><div class="v">'+(s.members||0)+'<small>人</small></div><div class="s">有账本 '+(s.active_users||0)+' 人 · 有成交 '+(s.trading_users||0)+' 人 · 盈利 '+(s.profit_users||0)+' / 亏损 '+(s.loss_users||0)+'</div></div>');
 c.push('<div class="arep-kpi '+(Number(s.realized_pnl)>0?'up':(Number(s.realized_pnl)<0?'down':''))+'"><div class="k">全站已实现盈亏（卖出）</div><div class="v '+arepCls(s.realized_pnl)+'">'+arepSigned(s.realized_pnl)+'</div><div class="s">卖出 '+((s.win_sells||0)+(s.loss_sells||0)+(s.flat_sells||0)+(s.unpriced_sells||0))+' 笔 · 胜率 '+winTxt+' · 盈亏比 '+pfTxt+'</div></div>');
 c.push('<div class="arep-kpi '+(Number(s.unrealized_pnl)>0?'up':(Number(s.unrealized_pnl)<0?'down':''))+'"><div class="k">全站当前持仓浮盈（实时）</div><div class="v '+arepCls(s.unrealized_pnl)+'">'+arepSigned(s.unrealized_pnl)+'</div><div class="s">共 '+(s.position_count||0)+' 只持仓 · 市值 ¥'+fmt(s.current_market_value,2)+' · 现金 ¥'+fmt(s.current_cash,2)+'</div></div>');
 c.push('<div class="arep-kpi gold"><div class="k">全站交易笔数 / 成交额</div><div class="v">'+(s.trade_count||0)+'<small>笔</small></div><div class="s">成交额 ¥'+fmt(s.turnover,2)+' · 买 '+(s.buy_count||0)+' 笔 ¥'+fmt(s.buy_amount,2)+' · 卖 '+(s.sell_count||0)+' 笔 ¥'+fmt(s.sell_amount,2)+' · 费用 ¥'+fmt(s.fees_total,2)+'</div></div>');
 c.push('<div class="arep-kpi '+(dd>0?'down':'')+'"><div class="k">全站最大回撤（净值）</div><div class="v '+(dd>0?'arep-down':'')+'">'+(dd>0?'-'+dd.toFixed(2)+'%':'0.00%')+'</div><div class="s">盈利 '+(s.win_days||0)+' 天 / 亏损 '+(s.loss_days||0)+' 天 · 日胜率 '+dayWinTxt+' · 最差日 '+(s.worst_day_date?esc(String(s.worst_day_date).slice(5))+' '+arepSigned(s.worst_day_pnl):'--')+'</div></div>');
 return c.join('');
}
function arepRankTableHtml(users){
 if(!users.length)return '<div class="v46-empty">暂无会员</div>';
 var heads=['<th data-sortable="false">会员</th>','<th data-sortable="false">状态</th>','<th>账本天数</th>','<th>区间净收益</th>','<th>区间收益率</th>','<th>已实现盈亏</th>','<th>持仓浮盈</th>','<th>成交笔数</th>','<th>买入额</th>','<th>卖出额</th>','<th>费用</th>','<th>胜率</th>','<th>最大回撤</th>','<th>当前总资产</th>','<th data-sortable="false">操作</th>'];
 var rows=users.map(function(u){
  var has=!!u.has_data;
  var wrVal=has&&(u.decided_sells||0)>0?u.win_rate_pct:null;
  var wrTxt=wrVal!==null?Number(wrVal||0).toFixed(1)+'%':'--';
  var dd=Number(u.max_drawdown_pct||0);
  return '<tr>'+
   '<td>'+arepMemberCell(u)+'</td>'+
   '<td>'+arepStatusBadge(u.status)+'</td>'+
   arepTd(u.days,String(u.days||0),has?'':'arep-muted')+
   arepTd(has?u.pnl:null,has?arepSigned(u.pnl):'--',has?arepCls(u.pnl):'arep-muted')+
   arepTd(has?u.return_pct:null,has?arepPct(u.return_pct):'--',has?arepCls(u.return_pct):'arep-muted')+
   arepTd(has?u.realized_pnl:null,has?arepSigned(u.realized_pnl):'--',has?arepCls(u.realized_pnl):'arep-muted')+
   arepTd(u.unrealized_pnl,arepSigned(u.unrealized_pnl),arepCls(u.unrealized_pnl))+
   arepTd(u.trade_count,String(u.trade_count||0))+
   arepTd(u.buy_amount,'¥'+fmt(u.buy_amount,2))+
   arepTd(u.sell_amount,'¥'+fmt(u.sell_amount,2))+
   arepTd(u.fees_total,'¥'+fmt(u.fees_total,2))+
   arepTd(wrVal,wrTxt)+
   arepTd(u.max_drawdown_pct,dd>0?'-'+dd.toFixed(2)+'%':'0.00%',dd>0?'arep-down':'arep-muted')+
   arepTd(u.current_total_assets,'¥'+fmt(u.current_total_assets,2))+
   '<td><button type="button" class="btn mini" onclick="arepOpenUser('+u.uid+')">查看报表</button></td>'+
  '</tr>';
 });
 return arepTbl(heads,rows.join(''),['auto','62px','72px','112px','96px','112px','110px','72px','112px','112px','92px','72px','86px','124px','88px'],'arep-scroll');
}
function arepDailyTableHtml(list){
 if(!list||!list.length)return '<div class="v46-empty">暂无日度结算</div>';
 var heads=['<th data-sortable="false">日期</th>','<th>总资产</th>','<th>当日盈亏</th>','<th>当日收益率</th>','<th>累计收益率</th>','<th>回撤</th>','<th>净流入</th>','<th>成交笔数</th>','<th>买入额</th>','<th>卖出额</th>','<th>已实现盈亏</th>','<th>费用</th>'];
 var rows=list.map(function(x){var dd=Number(x.drawdown_pct)||0;return '<tr>'+
  '<td class="mono">'+esc(x.date)+'</td>'+
  arepTd(x.total_assets,'¥'+fmt(x.total_assets,2))+
  arepTd(x.day_pnl,arepSigned(x.day_pnl),arepCls(x.day_pnl))+
  arepTd(x.day_ret_pct,arepPct(x.day_ret_pct),arepCls(x.day_ret_pct))+
  arepTd(x.cum_return_pct,arepPct(x.cum_return_pct),arepCls(x.cum_return_pct))+
  arepTd(x.drawdown_pct,dd<-0.005?dd.toFixed(2)+'%':'--',dd<-0.005?'arep-down':'arep-muted')+
  arepTd(x.net_flow,Math.abs(Number(x.net_flow)||0)<0.005?'0.00':arepSigned(x.net_flow),Math.abs(Number(x.net_flow)||0)<0.005?'arep-muted':'')+
  arepTd(x.trades,String(x.trades||0))+
  arepTd(x.buy_amount,'¥'+fmt(x.buy_amount,2))+
  arepTd(x.sell_amount,'¥'+fmt(x.sell_amount,2))+
  arepTd(x.realized_pnl,arepSigned(x.realized_pnl),arepCls(x.realized_pnl))+
  arepTd(x.fees,'¥'+fmt(x.fees,2))+
 '</tr>'});
 return arepTbl(heads,rows.join(''),null,'arep-scroll');
}
function arepMonthlyTableHtml(list){
 if(!list||!list.length)return '<div class="v46-empty">暂无月度汇总</div>';
 var heads=['<th data-sortable="false">月份</th>','<th>账本天数</th>','<th>期初资产</th>','<th>期末资产</th>','<th>净流入</th>','<th>区间盈亏</th>','<th>收益率</th>','<th>成交笔数</th>','<th>已实现盈亏</th>','<th>费用</th>','<th>盈利天数</th>','<th>亏损天数</th>'];
 var rows=list.map(function(x){return '<tr>'+
  '<td class="mono">'+esc(x.month)+'</td>'+
  arepTd(x.days,String(x.days||0))+
  arepTd(x.start_assets,'¥'+fmt(x.start_assets,2))+
  arepTd(x.end_assets,'¥'+fmt(x.end_assets,2))+
  arepTd(x.net_flow,arepSigned(x.net_flow))+
  arepTd(x.pnl,arepSigned(x.pnl),arepCls(x.pnl))+
  arepTd(x.return_pct,arepPct(x.return_pct),arepCls(x.return_pct))+
  arepTd(x.trades,String(x.trades||0))+
  arepTd(x.realized_pnl,arepSigned(x.realized_pnl),arepCls(x.realized_pnl))+
  arepTd(x.fees,'¥'+fmt(x.fees,2))+
  arepTd(x.win_days,String(x.win_days||0))+
  arepTd(x.loss_days,String(x.loss_days||0))+
 '</tr>'});
 return arepTbl(heads,rows.join(''),null,'arep-scroll');
}
/* ---------- 单用户报表 ---------- */
async function v46RepUser(panel){
 var rq=arepRangeQuery();if(!rq){panel.innerHTML='<div class="v46-empty">日期区间无效，请重新选择</div>';return}
 AREP.user=null;
 panel.innerHTML=arepToolbar('user')+'<div id="arepBody"><div class="v46-empty">正在加载会员报表…</div></div>';
 try{
  var users=await arepLoadUsers(false);arepFillUserSelect('arepUserSel',false,AREP.uid);
  var body0=$('arepBody');if(!body0)return;
  if(!users.length){body0.innerHTML='<div class="v46-empty">暂无可查看报表的会员</div>';return}
  if(!AREP.uid||!users.some(function(u){return String(u.id)===String(AREP.uid)})){AREP.uid=String(users[0].id);if($('arepUserSel'))$('arepUserSel').value=AREP.uid}
  var rq2=arepRangeQuery();if(!rq2)return;
  var d=await api('/api/admin/v46/reports/user?uid='+encodeURIComponent(AREP.uid)+'&'+rq2);
  AREP.user=d;arepApplyRespRange(d);
  var body=$('arepBody');if(!body)return;
  body.innerHTML=arepUserHtml(d);
  arepEqChart('arepEqChart','arepEqMeta',d.daily||[]);
  arepPnlChart('arepPnlChart',d.daily||[]);
  arepPosBars('arepPosBars','arepPosMeta',d.positions||[],d.summary||{});
 }catch(e){var b=$('arepBody');if(b)b.innerHTML='<div class="v46-empty" style="color:#ff9ba5">会员报表加载失败：'+esc(e.message||e)+'</div>'}
}
function arepUserChanged(v){AREP.uid=String(v||'');AREP.page=1;arepReload()}
function arepOpenUser(uid){AREP.uid=String(uid||'');AREP.page=1;var b=v46TabButton('reports','user');if(b)v46Tab('reports','user',b)}
function arepUserHtml(d){
 var s=d.summary||{},u=d.user||{};
 var meta=[];
 meta.push(arepMetaSpan('会员','<b style="color:#8cf3d9">'+esc(u.nickname||u.username||('#'+u.id))+'</b>'+(u.username?' (@'+esc(u.username)+')':'')+' · #'+esc(String(u.id||''))+' · '+esc(u.status==='active'?'正常':(u.status||'--'))));
 meta.push(arepMetaSpan('区间',esc(d.start)+' ~ '+esc(d.end)));
 meta.push(arepMetaSpan('账本记录',String(s.days||0)+' 天'));
 if(d.data_start)meta.push(arepMetaSpan('可用账本',esc(d.data_start)+' ~ '+esc(d.data_end)));
 meta.push(arepMetaSpan('当前总资产（实时）','¥'+fmt(s.current_total_assets,2)));
 meta.push('<span>生成于 '+esc(String(d.generated_at||'').slice(11))+'</span>');
 arepSetMeta(meta);
 var h='';
 if(!d.has_data){
  h+='<div class="arep-empty" style="border:1px solid var(--line);border-radius:12px;background:#0b1726"><b>该会员在所选区间暂无账本数据</b><br>'+esc(d.hint||'请调整起止日期或选择「全部」')+'</div>';
  h+=v46Section('当前持仓（实时）',arepHoldTableHtml(d.positions||[]),'共 '+(d.positions||[]).length+' 只持仓');
  return h;
 }
 h+='<div class="arep-kpis">'+arepUserKpisHtml(s)+'</div>';
 h+=v46Section('资产与累计收益走势','<div class="arep-chart" id="arepEqChart"><div class="arep-empty">加载中…</div></div><div class="arep-legend"><span><i style="background:#5de0c0"></i>总资产（左轴）</span><span><i style="background:#ffbf69"></i>累计收益率 TWR（右轴）</span><span id="arepEqMeta"></span></div>','剔除注资/提现');
 h+='<div class="arep-two">'+v46Section('每日盈亏','<div class="arep-chart sm" id="arepPnlChart"></div><div class="arep-legend"><span><i style="background:#ff9ba5"></i>盈利日</span><span><i style="background:#72e8c4"></i>亏损日</span><span>单位：元</span></div>','')+v46Section('持仓浮盈分布','<div class="arep-pos-list" id="arepPosBars"></div><div class="arep-legend"><span id="arepPosMeta"></span></div>','')+'</div>';
 h+=v46Section('日度结算明细',arepDailyTableHtml(d.daily||[]),'共 '+(d.daily||[]).length+' 个账本日');
 h+=v46Section('月度汇总',arepMonthlyTableHtml(d.monthly||[]),'共 '+(d.monthly||[]).length+' 个月');
 h+=v46Section('个股收益排行',arepStockTableHtml(d.stocks||[]),'共 '+(d.stocks||[]).length+' 只标的');
 h+=v46Section('策略与来源归因',arepStrategyTableHtml(d.strategies||[]),'共 '+(d.strategies||[]).length+' 组');
 h+=v46Section('当前持仓（实时）',arepHoldTableHtml(d.positions||[]),'共 '+(d.positions||[]).length+' 只持仓');
 h+=v46Section('资金流水',arepFlowTableHtml(d.flows||[]),'共 '+(d.flows||[]).length+' 笔');
 var notes=(d.notes||[]).slice();
 if((s.unpriced_sells||0)>0)notes.push('有 '+s.unpriced_sells+' 笔卖出缺少成本批次记录（早期成交），已计入已实现盈亏，但不计入胜率与盈亏比');
 if(notes.length)h+='<div class="arep-note"><b>口径说明</b><br>'+notes.map(esc).join('<br>')+'</div>';
 return h;
}
function arepUserKpisHtml(s){
 var pfTxt='--';if(s.profit_factor!==null&&s.profit_factor!==undefined)pfTxt=Number(s.profit_factor).toFixed(2);else if((s.win_sells||0)>0&&(s.loss_sells||0)===0)pfTxt='∞';
 var decided=(s.win_sells||0)+(s.loss_sells||0);var winTxt=decided>0?Number(s.win_rate_pct||0).toFixed(1)+'%':'--';
 var dayDecided=(s.win_days||0)+(s.loss_days||0);var dayWinTxt=dayDecided>0?Number(s.day_win_rate_pct||0).toFixed(1)+'%':'--';
 var dd=Number(s.max_drawdown_pct||0);var c=[];
 c.push('<div class="arep-kpi '+(Number(s.pnl)>0?'up':(Number(s.pnl)<0?'down':''))+'"><div class="k">区间净收益（剔出入金）</div><div class="v '+arepCls(s.pnl)+'">'+arepSigned(s.pnl)+'</div><div class="s">区间收益率 <b class="'+arepCls(s.return_pct)+'">'+arepPct(s.return_pct)+'</b> · 基准资产 ¥'+fmt(s.base_assets,2)+'</div></div>');
 c.push('<div class="arep-kpi '+(Number(s.return_pct)>0?'up':(Number(s.return_pct)<0?'down':''))+'"><div class="k">区间收益率（时间加权 TWR）</div><div class="v '+arepCls(s.return_pct)+'">'+arepPct(s.return_pct)+'</div><div class="s">日收益链式相乘 · 已剔除注资/提现 · 净流入 '+arepSigned(s.net_flow)+'</div></div>');
 c.push('<div class="arep-kpi gold"><div class="k">期末总资产</div><div class="v">¥'+fmt(s.end_assets,2)+'</div><div class="s">期初 ¥'+fmt(s.start_assets,2)+' · 当前实时 ¥'+fmt(s.current_total_assets,2)+'</div></div>');
 c.push('<div class="arep-kpi purple"><div class="k">交易笔数 / 成交额</div><div class="v">'+(s.trade_count||0)+'<small>笔</small></div><div class="s">买入 '+(s.buy_count||0)+' 笔 ¥'+fmt(s.buy_amount,2)+' · 卖出 '+(s.sell_count||0)+' 笔 ¥'+fmt(s.sell_amount,2)+'</div></div>');
 c.push('<div class="arep-kpi '+(Number(s.realized_pnl)>0?'up':(Number(s.realized_pnl)<0?'down':''))+'"><div class="k">已实现盈亏（卖出）</div><div class="v '+arepCls(s.realized_pnl)+'">'+arepSigned(s.realized_pnl)+'</div><div class="s">卖出 '+((s.win_sells||0)+(s.loss_sells||0)+(s.flat_sells||0)+(s.unpriced_sells||0))+' 笔 · 胜率 '+winTxt+' · 盈亏比 '+pfTxt+'</div></div>');
 c.push('<div class="arep-kpi '+(Number(s.unrealized_pnl)>0?'up':(Number(s.unrealized_pnl)<0?'down':''))+'"><div class="k">当前持仓浮盈（实时）</div><div class="v '+arepCls(s.unrealized_pnl)+'">'+arepSigned(s.unrealized_pnl)+'</div><div class="s">'+(s.position_count||0)+' 只持仓 · 市值 ¥'+fmt(s.current_market_value,2)+' · 现金 ¥'+fmt(s.current_cash,2)+'</div></div>');
 c.push('<div class="arep-kpi gold"><div class="k">交易费用</div><div class="v">¥'+fmt(s.fees_total,2)+'</div><div class="s">佣金 ¥'+fmt(s.fees_commission,2)+' · 印花税 ¥'+fmt(s.fees_stamp,2)+' · 过户费 ¥'+fmt(s.fees_transfer,2)+'</div></div>');
 c.push('<div class="arep-kpi '+(dd>0?'down':'')+'"><div class="k">最大回撤（净值）</div><div class="v '+(dd>0?'arep-down':'')+'">'+(dd>0?'-'+dd.toFixed(2)+'%':'0.00%')+'</div><div class="s">盈利 '+(s.win_days||0)+' 天 / 亏损 '+(s.loss_days||0)+' 天 · 日胜率 '+dayWinTxt+' · 最差日 '+(s.worst_day_date?esc(String(s.worst_day_date).slice(5))+' '+arepSigned(s.worst_day_pnl):'--')+'</div></div>');
 return c.join('');
}
function arepStockTableHtml(list){
 if(!list||!list.length)return '<div class="v46-empty">区间内没有成交</div>';
 var heads=['<th data-sortable="false">代码</th>','<th data-sortable="false">名称</th>','<th>买入次数</th>','<th>卖出次数</th>','<th>买入额</th>','<th>卖出额</th>','<th>已实现盈亏</th>','<th>胜率</th>','<th>费用</th>','<th data-sortable="false">最近成交</th>'];
 var rows=list.map(function(x){
  var decided=(x.win_sells||0)+(x.loss_sells||0);
  var wrTxt=decided>0?Number(x.win_rate_pct||0).toFixed(1)+'%':'--';
  return '<tr>'+
   '<td class="mono">'+esc(x.code)+'</td>'+
   '<td>'+esc(x.name||'--')+'</td>'+
   arepTd(x.buys,String(x.buys||0))+
   arepTd(x.sells,String(x.sells||0))+
   arepTd(x.buy_amount,'¥'+fmt(x.buy_amount,2))+
   arepTd(x.sell_amount,'¥'+fmt(x.sell_amount,2))+
   arepTd(x.sells?x.realized_pnl:null,x.sells?arepSigned(x.realized_pnl):'--',x.sells?arepCls(x.realized_pnl):'arep-muted')+
   arepTd(decided>0?x.win_rate_pct:null,wrTxt)+
   arepTd(x.fees,'¥'+fmt(x.fees,2))+
   '<td class="mono">'+esc(arepTime(x.last_time))+'</td>'+
  '</tr>';
 });
 return arepTbl(heads,rows.join(''),null,'arep-scroll');
}
function arepStrategyTableHtml(list){
 if(!list||!list.length)return '<div class="v46-empty">区间内没有成交</div>';
 var heads=['<th data-sortable="false">策略</th>','<th data-sortable="false">执行者</th>','<th>成交笔数</th>','<th>买入额</th>','<th>卖出额</th>','<th>已实现盈亏</th>','<th>胜率</th>','<th>费用</th>'];
 var rows=list.map(function(x){
  var decided=(x.win_sells||0)+(x.loss_sells||0);
  var wrTxt=decided>0?Number(x.win_rate_pct||0).toFixed(1)+'%':'--';
  return '<tr>'+
   '<td>'+esc(x.strategy||'未标注策略')+'</td>'+
   '<td>'+esc(arepActor(x.actor))+'</td>'+
   arepTd(x.trades,String(x.trades||0))+
   arepTd(x.buy_amount,'¥'+fmt(x.buy_amount,2))+
   arepTd(x.sell_amount,'¥'+fmt(x.sell_amount,2))+
   arepTd(x.sells?x.realized_pnl:null,x.sells?arepSigned(x.realized_pnl):'--',x.sells?arepCls(x.realized_pnl):'arep-muted')+
   arepTd(decided>0?x.win_rate_pct:null,wrTxt)+
   arepTd(x.fees,'¥'+fmt(x.fees,2))+
  '</tr>';
 });
 return arepTbl(heads,rows.join(''),null,'arep-scroll');
}
function arepFlowTableHtml(list){
 if(!list||!list.length)return '<div class="v46-empty">区间内没有资金流水</div>';
 var heads=['<th data-sortable="false">时间</th>','<th data-sortable="false">类型</th>','<th>金额</th>','<th>余额</th>','<th data-sortable="false">原因</th>'];
 var rows=list.map(function(x){
  var sg=Number(x.signed)||0;
  return '<tr>'+
   '<td class="mono">'+esc(arepTime(x.time))+'</td>'+
   '<td>'+esc(x.label||x.type||'其他')+'</td>'+
   arepTd(sg,arepSigned(sg),'')+
   arepTd(x.balance,'¥'+fmt(x.balance,2))+
   '<td>'+esc(x.reason||'--')+'</td>'+
  '</tr>';
 });
 return arepTbl(heads,rows.join(''),null,'arep-scroll');
}
function arepHoldTableHtml(list){
 if(!list||!list.length)return '<div class="v46-empty">当前空仓</div>';
 var heads=['<th data-sortable="false">代码</th>','<th data-sortable="false">名称</th>','<th>股数</th>','<th>成本</th>','<th>现价</th>','<th>市值</th>','<th>浮盈</th>','<th>浮盈率</th>','<th>仓位占比</th>','<th data-sortable="false">建仓日</th>'];
 var rows=list.map(function(p){
  return '<tr>'+
   '<td class="mono">'+esc(p.code)+'</td>'+
   '<td>'+esc(p.name||'--')+'</td>'+
   arepTd(p.shares,fmt(p.shares,0))+
   arepTd(p.avg_cost,'¥'+fmt(p.avg_cost,3))+
   arepTd(p.current_price,'¥'+fmt(p.current_price,2))+
   arepTd(p.market_value,'¥'+fmt(p.market_value,2))+
   arepTd(p.profit,arepSigned(p.profit),arepCls(p.profit))+
   arepTd(p.profit_pct,arepPct(p.profit_pct),arepCls(p.profit_pct))+
   arepTd(p.weight_pct,Number(p.weight_pct||0).toFixed(1)+'%')+
   '<td class="mono">'+esc(p.buy_date||'--')+'</td>'+
  '</tr>';
 });
 return arepTbl(heads,rows.join(''),null,'arep-scroll');
}
/* ---------- 全部成交 ---------- */
async function v46RepTrades(panel){
 var rq=arepRangeQuery();if(!rq){panel.innerHTML='<div class="v46-empty">日期区间无效，请重新选择</div>';return}
 AREP.trades=null;
 panel.innerHTML=arepToolbar('trades')+'<div id="arepBody"><div class="v46-empty">正在加载成交记录…</div></div>';
 try{
  await arepLoadUsers(false);arepFillUserSelect('arepTradeUid',true,AREP.tradeUid);
  var body0=$('arepBody');if(!body0)return;
  var uSel=$('arepTradeUid');if(uSel)AREP.tradeUid=uSel.value||'all';
  var sSel=$('arepTradeSide');if(sSel)sSel.value=AREP.side||'all';
  var rq2=arepRangeQuery();if(!rq2)return;
  var qs=rq2+'&uid='+encodeURIComponent(AREP.tradeUid||'all')+'&side='+encodeURIComponent(AREP.side||'all')+'&q='+encodeURIComponent(AREP.q||'')+'&page='+encodeURIComponent(String(AREP.page||1))+'&page_size='+encodeURIComponent(String(AREP.pageSize||50));
  var d=await api('/api/admin/v46/reports/trades?'+qs);
  AREP.trades=d;AREP.page=Number(d.page)||1;arepApplyRespRange(d);
  var body=$('arepBody');if(!body)return;
  body.innerHTML=arepTradesHtml(d);
 }catch(e){var b=$('arepBody');if(b)b.innerHTML='<div class="v46-empty" style="color:#ff9ba5">成交记录加载失败：'+esc(e.message||e)+'</div>'}
}
function arepApplyTradeFilters(){var u=$('arepTradeUid'),sd=$('arepTradeSide'),q=$('arepTradeQ');if(u)AREP.tradeUid=u.value||'all';if(sd)AREP.side=sd.value||'all';if(q)AREP.q=(q.value||'').trim();AREP.page=1;arepReload()}
function arepResetTradeFilters(){AREP.tradeUid='all';AREP.side='all';AREP.q='';AREP.page=1;arepReload()}
function arepTradeSearchKey(ev){if(ev&&ev.key==='Enter'){ev.preventDefault();arepApplyTradeFilters()}}
function arepTradePage(p){AREP.page=Math.max(1,parseInt(p,10)||1);arepReload()}
function arepTradesHtml(d){
 var s=d.summary||{},items=d.items||[],total=Number(d.total)||0,size=Number(d.size)||50,page=Number(d.page)||1,pages=Math.max(1,Math.ceil(total/size));
 arepSetMeta([arepMetaSpan('区间',esc(d.start)+' ~ '+esc(d.end)),arepMetaSpan('筛选结果',String(total)+' 笔'),'<span>生成于 '+esc(String(d.generated_at||'').slice(11))+'</span>']);
 var h='<div class="arep-sub-board five">'+
  '<div class="arep-mini-stat"><span>成交笔数（买 '+(s.buy_count||0)+' · 卖 '+(s.sell_count||0)+'）</span><b>'+(s.trade_count||0)+' 笔</b></div>'+
  '<div class="arep-mini-stat"><span>买入金额</span><b>¥'+fmt(s.buy_amount,2)+'</b></div>'+
  '<div class="arep-mini-stat"><span>卖出金额</span><b>¥'+fmt(s.sell_amount,2)+'</b></div>'+
  '<div class="arep-mini-stat"><span>交易费用</span><b>¥'+fmt(s.fees_total,2)+'</b></div>'+
  '<div class="arep-mini-stat"><span>已实现盈亏</span><b class="'+arepCls(s.realized_pnl)+'">'+arepSigned(s.realized_pnl)+'</b></div>'+
 '</div>';
 var heads=['<th data-sortable="false">时间</th>','<th data-sortable="false">会员</th>','<th data-sortable="false">代码</th>','<th data-sortable="false">名称</th>','<th data-sortable="false">方向</th>','<th>股数</th>','<th>价格</th>','<th>金额</th>','<th>费用</th>','<th>已实现盈亏</th>','<th data-sortable="false">策略</th>','<th data-sortable="false">执行者</th>','<th data-sortable="false">来源</th>','<th data-sortable="false">原因</th>','<th data-sortable="false">操作</th>'];
 var rows=items.map(function(t){
  var fee=(Number(t.commission)||0)+(Number(t.stamp_tax)||0)+(Number(t.transfer_fee)||0);
  var buy=t.side==='buy';
  var sideTxt=buy?v46Badge('买入','ok'):v46Badge('卖出','warn');
  var isSell=!buy;
  return '<tr>'+
   '<td class="mono">'+esc(arepTime(t.time))+'</td>'+
   '<td>'+arepMemberCell({nickname:t.nickname,username:t.username,uid:t.user_id})+'</td>'+
   '<td class="mono">'+esc(t.code||'')+'</td>'+
   '<td>'+esc(t.name||'--')+'</td>'+
   '<td>'+sideTxt+'</td>'+
   arepTd(t.shares,fmt(t.shares,0))+
   arepTd(t.price,'¥'+fmt(t.price,3))+
   arepTd(t.amount,'¥'+fmt(t.amount,2))+
   arepTd(fee,'¥'+fmt(fee,2))+
   arepTd(isSell?t.realized_pnl:null,isSell?arepSigned(t.realized_pnl):'<span class="arep-muted">--</span>',isSell?arepCls(t.realized_pnl):'arep-muted')+
   '<td>'+esc(t.strategy_id||'--')+'</td>'+
   '<td>'+esc(arepActor(t.actor))+'</td>'+
   '<td>'+esc(t.source||'--')+'</td>'+
   '<td title="'+esc(t.reason||'')+'" style="max-width:230px;overflow:hidden;text-overflow:ellipsis">'+(t.reason?esc(v46Clip(t.reason,46)):'--')+'</td>'+
   '<td><button type="button" class="arep-detail-btn" onclick="arepTradeDetail('+Number(t.id)+')">链路</button></td>'+
  '</tr>';
 });
 h+=arepTbl(heads,rows.join(''),null,'arep-scroll');
 h+='<div class="arep-pager"><span>第 '+page+' / '+pages+' 页 · 共 '+total+' 条 · 每页 '+size+' 条</span><button type="button" class="btn mini"'+(page<=1?' disabled':'')+' onclick="arepTradePage('+(page-1)+')">上一页</button><button type="button" class="btn mini"'+(page>=pages?' disabled':'')+' onclick="arepTradePage('+(page+1)+')">下一页</button></div>';
 return h;
}
async function arepTradeDetail(id){
 if(!id){toast('该成交缺少主键',true);return}
 sysInfoOpen('成交链路 #'+id,'成交、订单与决策关联详情');
 try{
  var d=await api('/api/admin/v46/trade?id='+id);var t=d.trade||{},o=d.order||{},x=d.decision||{};
  var body=$('sysInfoBody');if(!body)return;
  body.innerHTML='<div class="arep-sub-board">'+
   '<div class="arep-mini-stat"><span>成交金额</span><b>¥'+fmt(t.amount,2)+'</b></div>'+
   '<div class="arep-mini-stat"><span>会员</span><b>'+esc(t.username||'--')+'</b></div>'+
   '<div class="arep-mini-stat"><span>标的</span><b>'+esc((t.code||'')+' '+(t.name||''))+'</b></div>'+
   '<div class="arep-mini-stat"><span>方向 / 股数</span><b>'+esc(sideLabel(t.side))+' '+fmt(t.shares,0)+'</b></div>'+
  '</div>'+v46Section('成交','<pre class="v46-json">'+esc(JSON.stringify(t,null,2))+'</pre>')+v46Section('订单',o.id?'<pre class="v46-json">'+esc(JSON.stringify(o,null,2))+'</pre>':'<div class="v46-empty">无关联订单</div>')+v46Section('决策',x.id?'<pre class="v46-json">'+esc(JSON.stringify(x,null,2))+'</pre>':'<div class="v46-empty">无关联决策</div>');
 }catch(e){var b=$('sysInfoBody');if(b)b.innerHTML='<div class="v46-empty" style="color:#ff9ba5">加载失败：'+esc(e.message||e)+'</div>'}
}
/* ---------- CSV 导出 ---------- */
function arepExportOverview(){
 var rq=arepRangeQuery();if(!rq)return;
 var d=AREP.overview;if(!d){toast('请先加载全站报表',true);return}
 if(!d.has_data||!d.daily||!d.daily.length){toast('当前区间没有可导出的数据',true);return}
 var s=d.summary||{},lines=[];
 lines.push(arepCsvLine(['全站报表区间',d.start+' ~ '+d.end]));
 lines.push(arepCsvLine(['会员数',s.members||0,'有账本会员',s.active_users||0,'有成交会员',s.trading_users||0,'盈利会员',s.profit_users||0,'亏损会员',s.loss_users||0]));
 lines.push(arepCsvLine(['区间净收益',Number(s.pnl||0).toFixed(2),'区间收益率%',Number(s.return_pct||0).toFixed(4),'已实现盈亏',Number(s.realized_pnl||0).toFixed(2),'持仓浮盈',Number(s.unrealized_pnl||0).toFixed(2),'成交笔数',s.trade_count||0,'交易费用',Number(s.fees_total||0).toFixed(2),'最大回撤%',Number(s.max_drawdown_pct||0).toFixed(4)]));
 lines.push('');
 lines.push(['会员ID','用户名','昵称','状态','账本天数','区间净收益','区间收益率%','已实现盈亏','持仓浮盈','成交笔数','买入额','卖出额','费用','胜率%','最大回撤%','当前总资产'].join(','));
 (d.users||[]).forEach(function(u){lines.push(arepCsvLine([u.uid,u.username||'',u.nickname||'',u.status||'',u.days||0,Number(u.pnl||0).toFixed(2),Number(u.return_pct||0).toFixed(4),Number(u.realized_pnl||0).toFixed(2),Number(u.unrealized_pnl||0).toFixed(2),u.trade_count||0,Number(u.buy_amount||0).toFixed(2),Number(u.sell_amount||0).toFixed(2),Number(u.fees_total||0).toFixed(2),Number(u.win_rate_pct||0).toFixed(2),Number(u.max_drawdown_pct||0).toFixed(4),Number(u.current_total_assets||0).toFixed(2)]))});
 lines.push('');
 lines.push(['日期','总资产','当日盈亏','当日收益率%','累计收益率%','回撤%','净流入','成交笔数','买入额','卖出额','已实现盈亏','费用'].join(','));
 (d.daily||[]).forEach(function(x){lines.push(arepCsvLine([x.date,Number(x.total_assets).toFixed(2),Number(x.day_pnl).toFixed(2),Number(x.day_ret_pct).toFixed(4),Number(x.cum_return_pct).toFixed(4),Number(x.drawdown_pct).toFixed(4),Number(x.net_flow).toFixed(2),x.trades||0,Number(x.buy_amount).toFixed(2),Number(x.sell_amount).toFixed(2),Number(x.realized_pnl).toFixed(2),Number(x.fees).toFixed(2)]))});
 lines.push('');
 lines.push(['月份','账本天数','期初资产','期末资产','净流入','区间盈亏','收益率%','成交笔数','已实现盈亏','费用','盈利天数','亏损天数'].join(','));
 (d.monthly||[]).forEach(function(x){lines.push(arepCsvLine([x.month,x.days||0,Number(x.start_assets).toFixed(2),Number(x.end_assets).toFixed(2),Number(x.net_flow).toFixed(2),Number(x.pnl).toFixed(2),Number(x.return_pct).toFixed(4),x.trades||0,Number(x.realized_pnl).toFixed(2),Number(x.fees).toFixed(2),x.win_days||0,x.loss_days||0]))});
 arepDownloadCSV('aiguling_admin_report_overview_'+String(d.start).replace(/-/g,'')+'_'+String(d.end).replace(/-/g,'')+'.csv',lines);
 toast('CSV 已导出');
}
function arepExportUser(){
 var rq=arepRangeQuery();if(!rq)return;
 var d=AREP.user;if(!d){toast('请先加载会员报表',true);return}
 if(!d.has_data||!d.daily||!d.daily.length){toast('当前会员在该区间没有可导出的数据',true);return}
 var u=d.user||{},lines=[];
 lines.push(arepCsvLine(['会员',(u.nickname||u.username||('#'+u.id))+(u.username?' (@'+u.username+')':'')+' #'+u.id]));
 lines.push(arepCsvLine(['区间',d.start+' ~ '+d.end]));
 lines.push('');
 lines.push(['日期','总资产','当日盈亏','当日收益率%','累计收益率%','回撤%','净流入','成交笔数','买入额','卖出额','已实现盈亏','费用'].join(','));
 (d.daily||[]).forEach(function(x){lines.push(arepCsvLine([x.date,Number(x.total_assets).toFixed(2),Number(x.day_pnl).toFixed(2),Number(x.day_ret_pct).toFixed(4),Number(x.cum_return_pct).toFixed(4),Number(x.drawdown_pct).toFixed(4),Number(x.net_flow).toFixed(2),x.trades||0,Number(x.buy_amount).toFixed(2),Number(x.sell_amount).toFixed(2),Number(x.realized_pnl).toFixed(2),Number(x.fees).toFixed(2)]))});
 lines.push('');
 lines.push(['个股代码','名称','买入次数','卖出次数','买入额','卖出额','已实现盈亏','胜率%','费用','最近成交'].join(','));
 (d.stocks||[]).forEach(function(x){lines.push(arepCsvLine([x.code,x.name||'',x.buys||0,x.sells||0,Number(x.buy_amount).toFixed(2),Number(x.sell_amount).toFixed(2),Number(x.realized_pnl).toFixed(2),((x.win_sells||0)+(x.loss_sells||0))>0?Number(x.win_rate_pct).toFixed(2):'',Number(x.fees).toFixed(2),x.last_time||'']))});
 lines.push('');
 lines.push(['月份','账本天数','期初资产','期末资产','净流入','区间盈亏','收益率%','成交笔数','已实现盈亏','费用','盈利天数','亏损天数'].join(','));
 (d.monthly||[]).forEach(function(x){lines.push(arepCsvLine([x.month,x.days||0,Number(x.start_assets).toFixed(2),Number(x.end_assets).toFixed(2),Number(x.net_flow).toFixed(2),Number(x.pnl).toFixed(2),Number(x.return_pct).toFixed(4),x.trades||0,Number(x.realized_pnl).toFixed(2),Number(x.fees).toFixed(2),x.win_days||0,x.loss_days||0]))});
 lines.push('');
 lines.push(['代码','名称','股数','成本','现价','市值','浮盈','浮盈率%','仓位占比%','建仓日'].join(','));
 (d.positions||[]).forEach(function(p){lines.push(arepCsvLine([p.code,p.name||'',p.shares||0,Number(p.avg_cost).toFixed(3),Number(p.current_price).toFixed(2),Number(p.market_value).toFixed(2),Number(p.profit).toFixed(2),Number(p.profit_pct).toFixed(2),Number(p.weight_pct).toFixed(2),p.buy_date||'']))});
 var uname=String(u.username||u.id||'user').replace(/[^\w\-]/g,'_');
 arepDownloadCSV('aiguling_admin_report_'+uname+'_'+String(d.start).replace(/-/g,'')+'_'+String(d.end).replace(/-/g,'')+'.csv',lines);
 toast('CSV 已导出');
}
async function arepExportTrades(){
 var rq=arepRangeQuery();if(!rq)return;
 var q='uid='+encodeURIComponent(AREP.tradeUid||'all')+'&side='+encodeURIComponent(AREP.side||'all')+'&q='+encodeURIComponent(AREP.q||'')+'&all=1';
 try{
  toast('正在导出成交记录…');
  var d=await api('/api/admin/v46/reports/trades?'+rq+'&'+q);var items=d.items||[];var s=d.summary||{};
  if(!items.length){toast('当前筛选没有成交记录',true);return}
  var lines=[];
  lines.push(arepCsvLine(['成交记录区间',d.start+' ~ '+d.end]));
  lines.push(arepCsvLine(['成交笔数',s.trade_count||items.length,'买入笔数',s.buy_count||0,'卖出笔数',s.sell_count||0,'买入金额',Number(s.buy_amount||0).toFixed(2),'卖出金额',Number(s.sell_amount||0).toFixed(2),'费用合计',Number(s.fees_total||0).toFixed(2),'已实现盈亏',Number(s.realized_pnl||0).toFixed(2)]));
  lines.push('');
  lines.push(['时间','会员ID','用户名','昵称','代码','名称','方向','股数','价格','金额','佣金','印花税','过户费','费用合计','已实现盈亏','策略','执行者','来源','原因','订单ID','决策ID'].join(','));
  items.forEach(function(t){var fee=(Number(t.commission)||0)+(Number(t.stamp_tax)||0)+(Number(t.transfer_fee)||0);lines.push(arepCsvLine([arepTime(t.time),t.user_id,t.username||'',t.nickname||'',t.code||'',t.name||'',t.side==='buy'?'买入':'卖出',t.shares||0,Number(t.price||0).toFixed(3),Number(t.amount||0).toFixed(2),Number(t.commission||0).toFixed(2),Number(t.stamp_tax||0).toFixed(2),Number(t.transfer_fee||0).toFixed(2),fee.toFixed(2),Number(t.realized_pnl||0).toFixed(2),t.strategy_id||'',arepActor(t.actor),t.source||'',t.reason||'',t.order_id||0,t.decision_id||0]))});
  arepDownloadCSV('aiguling_admin_trades_'+String(d.start).replace(/-/g,'')+'_'+String(d.end).replace(/-/g,'')+'.csv',lines);
  toast('CSV 已导出（'+items.length+' 条）');
 }catch(e){toast('导出失败：'+(e.message||e),true)}
}
/* ---------- 报表图表（SVG，纯本地无外部依赖） ---------- */
function arepEqChart(hostId,metaId,daily){
 var host=$(hostId),meta=$(metaId);if(!host)return;
 if(!daily||!daily.length){host.innerHTML='<div class="arep-empty">区间内没有账本记录，暂无资产曲线</div>';if(meta)meta.innerText='';return}
 var W=Math.max(420,host.clientWidth||960),H=230,L=74,R=60,T=12,B=28;
 var pw=W-L-R,ph=H-T-B,n=daily.length;
 var eq=daily.map(function(x){return Number(x.total_assets)||0});
 var cr=daily.map(function(x){return Number(x.cum_return_pct)||0});
 var eqMin=Math.min.apply(null,eq),eqMax=Math.max.apply(null,eq);
 var span=eqMax-eqMin;
 if(span<Math.max(1,Math.abs(eqMax)*0.002)){var pad=Math.max(50,Math.abs(eqMax)*0.005);eqMin-=pad;eqMax+=pad}else{eqMin-=span*0.14;eqMax+=span*0.14}
 var rMin=Math.min.apply(null,cr),rMax=Math.max.apply(null,cr);
 rMin=Math.min(rMin,0);rMax=Math.max(rMax,0);
 var rs=rMax-rMin;if(rs<0.2){rMin-=0.25;rMax+=0.25}else{rMin-=rs*0.14;rMax+=rs*0.14}
 function xAt(i){return n===1?(L+pw/2):(L+pw*i/(n-1))}
 function yEq(v){return T+ph*(1-(v-eqMin)/(eqMax-eqMin))}
 function yCr(v){return T+ph*(1-(v-rMin)/(rMax-rMin))}
 var cyan='#5de0c0',gold='#ffbf69',muted='#7895b1',line='#1d3550',bg1='#0b1726';
 var out=[];
 out.push('<svg width="100%" height="'+H+'" viewBox="0 0 '+W+' '+H+'" role="img" aria-label="资产与累计收益走势">');
 out.push('<defs><linearGradient id="arepEqFill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="'+cyan+'" stop-opacity="0.26"/><stop offset="100%" stop-color="'+cyan+'" stop-opacity="0.02"/></linearGradient></defs>');
 for(var g=0;g<=4;g++){
  var gy=T+ph*g/4;
  var ev=eqMax-(eqMax-eqMin)*g/4;
  var rv=rMax-(rMax-rMin)*g/4;
  out.push('<line x1="'+L+'" y1="'+gy.toFixed(1)+'" x2="'+(W-R)+'" y2="'+gy.toFixed(1)+'" stroke="'+line+'" stroke-width="1"'+(g===4?'':' stroke-dasharray="3 4"')+'/>');
  out.push('<text x="'+(L-8)+'" y="'+(gy+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">'+esc('¥'+arepShort(ev))+'</text>');
  out.push('<text x="'+(W-R+8)+'" y="'+(gy+4).toFixed(1)+'" text-anchor="start" font-size="11" fill="'+muted+'">'+(rv>=0?'+':'')+rv.toFixed(2)+'%</text>');
 }
 if(rMin<0&&rMax>0){var zy=yCr(0);out.push('<line x1="'+L+'" y1="'+zy.toFixed(1)+'" x2="'+(W-R)+'" y2="'+zy.toFixed(1)+'" stroke="'+gold+'" stroke-opacity="0.45" stroke-width="1" stroke-dasharray="5 4"/>')}
 var eqPts=daily.map(function(x,i){return [xAt(i),yEq(Number(x.total_assets)||0)]});
 var area='M'+eqPts[0][0].toFixed(1)+' '+(T+ph).toFixed(1);
 eqPts.forEach(function(p){area+=' L'+p[0].toFixed(1)+' '+p[1].toFixed(1)});
 area+=' L'+eqPts[n-1][0].toFixed(1)+' '+(T+ph).toFixed(1)+' Z';
 out.push('<path d="'+area+'" fill="url(#arepEqFill)"/>');
 out.push('<polyline fill="none" stroke="'+cyan+'" stroke-width="2.2" stroke-linejoin="round" stroke-linecap="round" points="'+eqPts.map(function(p){return p[0].toFixed(1)+','+p[1].toFixed(1)}).join(' ')+'"/>');
 var crPts=daily.map(function(x,i){return [xAt(i),yCr(Number(x.cum_return_pct)||0)]});
 out.push('<polyline fill="none" stroke="'+gold+'" stroke-width="2" stroke-dasharray="6 4" stroke-linejoin="round" stroke-linecap="round" points="'+crPts.map(function(p){return p[0].toFixed(1)+','+p[1].toFixed(1)}).join(' ')+'"/>');
 daily.forEach(function(x,i){
  var tip=esc('<b>'+String(x.date)+'</b><br>总资产 ¥'+fmt(x.total_assets,2)+'<br>当日盈亏 '+arepSigned(x.day_pnl)+' ('+arepPct(x.day_ret_pct)+')<br>累计 '+arepPct(x.cum_return_pct)+' · 净流入 '+arepSigned(x.net_flow));
  out.push('<circle cx="'+eqPts[i][0].toFixed(1)+'" cy="'+eqPts[i][1].toFixed(1)+'" r="'+(n<=18?3.2:2.3)+'" fill="'+cyan+'" stroke="'+bg1+'" stroke-width="1.2" pointer-events="none"/>');
 });
 var hitW=n>1?Math.max(4,pw/(n-1)):pw;
 daily.forEach(function(x,i){
  var tip=esc('<b>'+String(x.date)+'</b><br>总资产 ¥'+fmt(x.total_assets,2)+'<br>当日盈亏 '+arepSigned(x.day_pnl)+' ('+arepPct(x.day_ret_pct)+')<br>累计 '+arepPct(x.cum_return_pct)+' · 净流入 '+arepSigned(x.net_flow));
  var hx=Math.max(L,Math.min(W-R-hitW,eqPts[i][0]-hitW/2));
  out.push('<rect class="chart-hit" x="'+hx.toFixed(1)+'" y="'+T+'" width="'+hitW.toFixed(1)+'" height="'+ph+'" data-chart-tip="'+tip+'"/>');
 });
 var maxLabels=8,step=Math.max(1,Math.ceil(n/maxLabels)),idxs=[];
 for(var i=0;i<n;i+=step)idxs.push(i);
 if(idxs[idxs.length-1]!==n-1){if(n-1-idxs[idxs.length-1]<step*0.55&&idxs.length>1)idxs[idxs.length-1]=n-1;else idxs.push(n-1)}
 idxs.forEach(function(i){var anchor=(i===0)?'start':((i===n-1)?'end':'middle');out.push('<text x="'+xAt(i).toFixed(1)+'" y="'+(H-10)+'" text-anchor="'+anchor+'" font-size="11" fill="'+muted+'">'+esc(String(daily[i].date).slice(5))+'</text>')});
 out.push('</svg>');
 host.innerHTML=out.join('');
 if(meta)meta.innerText=daily[0].date+' ~ '+daily[n-1].date+' · '+n+' 个账本日';
}
function arepPnlChart(hostId,daily){
 var host=$(hostId);if(!host)return;
 if(!daily||!daily.length){host.innerHTML='<div class="arep-empty">区间内没有账本记录，暂无每日盈亏</div>';return}
 var W=Math.max(300,host.clientWidth||560),H=180,L=60,R=10,T=10,B=26;
 var pw=W-L-R,ph=H-T-B,n=daily.length;
 var vals=daily.map(function(x){return Number(x.day_pnl)||0});
 var maxV=Math.max.apply(null,vals),minV=Math.min.apply(null,vals);
 if(maxV<0)maxV=0;if(minV>0)minV=0;
 if(maxV-minV<1e-6){maxV=1;minV=-1}else{var padV=(maxV-minV)*0.14;if(maxV>0)maxV+=padV;if(minV<0)minV-=padV}
 function yOf(v){return T+ph*(1-(v-minV)/(maxV-minV))}
 var y0=yOf(0),slot=pw/n,bw=Math.min(26,Math.max(3,slot*0.6));
 var up='#ff9ba5',down='#72e8c4',muted='#7895b1',line='#1d3550',flatC='#7895b1';
 var out=[];
 out.push('<svg width="100%" height="'+H+'" viewBox="0 0 '+W+' '+H+'" role="img" aria-label="每日盈亏柱状图">');
 out.push('<line x1="'+L+'" y1="'+yOf(maxV).toFixed(1)+'" x2="'+(W-R)+'" y2="'+yOf(maxV).toFixed(1)+'" stroke="'+line+'" stroke-width="1" stroke-dasharray="3 4"/>');
 out.push('<line x1="'+L+'" y1="'+y0.toFixed(1)+'" x2="'+(W-R)+'" y2="'+y0.toFixed(1)+'" stroke="'+muted+'" stroke-width="1" stroke-opacity="0.7"/>');
 out.push('<line x1="'+L+'" y1="'+yOf(minV).toFixed(1)+'" x2="'+(W-R)+'" y2="'+yOf(minV).toFixed(1)+'" stroke="'+line+'" stroke-width="1" stroke-dasharray="3 4"/>');
 out.push('<text x="'+(L-8)+'" y="'+(yOf(maxV)+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">'+esc(arepShort(maxV))+'</text>');
 out.push('<text x="'+(L-8)+'" y="'+(y0+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">0</text>');
 out.push('<text x="'+(L-8)+'" y="'+(yOf(minV)+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">'+esc(arepShort(minV))+'</text>');
 daily.forEach(function(x,i){
  var v=vals[i];var cx=L+slot*(i+0.5);var yv=yOf(v);var top=Math.min(yv,y0),hgt=Math.max(Math.abs(yv-y0),(Math.abs(v)<1e-9?0:1.5));
  var color=Math.abs(v)<1e-9?flatC:(v>0?up:down);
  var tip=esc('<b>'+String(x.date)+'</b><br>当日盈亏 '+arepSigned(v)+' ('+arepPct(x.day_ret_pct)+')<br>净流入 '+arepSigned(x.net_flow)+' · 成交 '+(x.trades||0)+' 笔');
  if(Math.abs(v)<1e-9){out.push('<rect x="'+(cx-bw/2).toFixed(1)+'" y="'+(y0-1).toFixed(1)+'" width="'+bw.toFixed(1)+'" height="2" rx="1" fill="'+color+'" opacity="0.55" pointer-events="none"/>')}
  else{out.push('<rect x="'+(cx-bw/2).toFixed(1)+'" y="'+top.toFixed(1)+'" width="'+bw.toFixed(1)+'" height="'+hgt.toFixed(1)+'" rx="'+(bw>6?2:1)+'" fill="'+color+'" opacity="0.88" pointer-events="none"/>')}
  out.push('<rect class="chart-hit" x="'+(L+slot*i).toFixed(1)+'" y="'+T+'" width="'+Math.max(1,slot).toFixed(1)+'" height="'+ph+'" data-chart-tip="'+tip+'"/>');
 });
 var lblStep=Math.max(1,Math.ceil(n/6)),lbls=[];
 for(var i=0;i<n;i+=lblStep)lbls.push(i);
 if(lbls[lbls.length-1]!==n-1){if(n-1-lbls[lbls.length-1]<lblStep*0.6&&lbls.length>1)lbls[lbls.length-1]=n-1;else lbls.push(n-1)}
 lbls.forEach(function(i){var cx=L+slot*(i+0.5);var anchor=(i===0)?'start':((i===n-1)?'end':'middle');var tx=(i===0)?(cx-bw/2):((i===n-1)?(cx+bw/2):cx);out.push('<text x="'+tx.toFixed(1)+'" y="'+(H-10)+'" text-anchor="'+anchor+'" font-size="11" fill="'+muted+'">'+esc(String(daily[i].date).slice(5))+'</text>')});
 out.push('</svg>');
 host.innerHTML=out.join('');
}
function arepMonthChart(hostId,monthly){
 var host=$(hostId);if(!host)return;
 if(!monthly||!monthly.length){host.innerHTML='<div class="arep-empty">区间内没有月度数据</div>';return}
 var H=180,L=60,R=10,T=10,B=26,W=Math.max(300,host.clientWidth||560);
 var pw=W-L-R,ph=H-T-B,n=monthly.length;
 var vals=monthly.map(function(x){return Number(x.pnl)||0});
 var maxV=Math.max.apply(null,vals),minV=Math.min.apply(null,vals);
 if(maxV<0)maxV=0;if(minV>0)minV=0;
 if(maxV-minV<1e-6){maxV=1;minV=-1}else{var padV=(maxV-minV)*0.14;if(maxV>0)maxV+=padV;if(minV<0)minV-=padV}
 function yOf(v){return T+ph*(1-(v-minV)/(maxV-minV))}
 var y0=yOf(0),slot=pw/n,bw=Math.min(38,Math.max(4,slot*0.55));
 var up='#ff9ba5',down='#72e8c4',muted='#7895b1',line='#1d3550',flatC='#7895b1';
 var out=[];
 out.push('<svg width="100%" height="'+H+'" viewBox="0 0 '+W+' '+H+'" role="img" aria-label="全站月度盈亏柱状图">');
 out.push('<line x1="'+L+'" y1="'+yOf(maxV).toFixed(1)+'" x2="'+(W-R)+'" y2="'+yOf(maxV).toFixed(1)+'" stroke="'+line+'" stroke-width="1" stroke-dasharray="3 4"/>');
 out.push('<line x1="'+L+'" y1="'+y0.toFixed(1)+'" x2="'+(W-R)+'" y2="'+y0.toFixed(1)+'" stroke="'+muted+'" stroke-width="1" stroke-opacity="0.7"/>');
 out.push('<line x1="'+L+'" y1="'+yOf(minV).toFixed(1)+'" x2="'+(W-R)+'" y2="'+yOf(minV).toFixed(1)+'" stroke="'+line+'" stroke-width="1" stroke-dasharray="3 4"/>');
 out.push('<text x="'+(L-8)+'" y="'+(yOf(maxV)+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">'+esc(arepShort(maxV))+'</text>');
 out.push('<text x="'+(L-8)+'" y="'+(y0+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">0</text>');
 out.push('<text x="'+(L-8)+'" y="'+(yOf(minV)+4).toFixed(1)+'" text-anchor="end" font-size="11" fill="'+muted+'">'+esc(arepShort(minV))+'</text>');
 monthly.forEach(function(x,i){
  var v=vals[i],cx=L+slot*(i+0.5),yv=yOf(v),top=Math.min(yv,y0),hgt=Math.max(Math.abs(yv-y0),(Math.abs(v)<1e-9?0:1.5));
  var color=Math.abs(v)<1e-9?flatC:(v>0?up:down);
  var tip=esc('<b>'+String(x.month||'')+'</b><br>盈亏 '+arepSigned(v)+' ('+arepPct(x.return_pct)+')<br>成交 '+(x.trades||0)+' 笔 · 费用 ¥'+fmt(x.fees,2));
  if(Math.abs(v)<1e-9)out.push('<rect x="'+(cx-bw/2).toFixed(1)+'" y="'+(y0-1).toFixed(1)+'" width="'+bw.toFixed(1)+'" height="2" rx="1" fill="'+color+'" opacity="0.55" pointer-events="none"/>');
  else out.push('<rect x="'+(cx-bw/2).toFixed(1)+'" y="'+top.toFixed(1)+'" width="'+bw.toFixed(1)+'" height="'+hgt.toFixed(1)+'" rx="'+(bw>6?2:1)+'" fill="'+color+'" opacity="0.88" pointer-events="none"/>');
  out.push('<rect class="chart-hit" x="'+(L+slot*i).toFixed(1)+'" y="'+T+'" width="'+Math.max(1,slot).toFixed(1)+'" height="'+ph+'" data-chart-tip="'+tip+'"/>');
 });
 var lblStep=Math.max(1,Math.ceil(n/6)),lbls=[];
 for(var i=0;i<n;i+=lblStep)lbls.push(i);
 if(lbls[lbls.length-1]!==n-1){if(n-1-lbls[lbls.length-1]<lblStep*0.6&&lbls.length>1)lbls[lbls.length-1]=n-1;else lbls.push(n-1)}
 lbls.forEach(function(i){var cx=L+slot*(i+0.5);var anchor=(i===0)?'start':((i===n-1)?'end':'middle');out.push('<text x="'+cx.toFixed(1)+'" y="'+(H-10)+'" text-anchor="'+anchor+'" font-size="11" fill="'+muted+'">'+esc(String(monthly[i].month||'').slice(2))+'</text>')});
 out.push('</svg>');
 host.innerHTML=out.join('');
}
function arepPosBars(hostId,metaId,positions,s){
 var host=$(hostId),meta=$(metaId);if(!host)return;
 if(!positions||!positions.length){host.innerHTML='<div class="arep-empty">当前空仓，无持仓浮盈</div>';if(meta)meta.innerText='';return}
 var maxAbs=1;positions.forEach(function(p){maxAbs=Math.max(maxAbs,Math.abs(Number(p.profit)||0))});
 var rows=[];
 positions.slice(0,20).forEach(function(p){
  var pf=Number(p.profit)||0;var w=Math.max(pf===0?0:3,Math.min(100,Math.abs(pf)/maxAbs*100));
  rows.push('<div class="arep-pos-row"><div class="arep-pos-name"><b>'+esc(p.name||p.code)+'</b><span>'+esc(p.code)+' · 市值 ¥'+fmt(p.market_value,0)+' · 占比 '+Number(p.weight_pct||0).toFixed(1)+'%</span></div><div class="arep-pos-track" data-chart-tip="'+esc('<b>'+esc(p.name||p.code)+'</b><br>浮盈 '+arepSigned(pf)+' ('+arepPct(p.profit_pct)+')<br>市值 ¥'+fmt(p.market_value,0)+' · 占比 '+Number(p.weight_pct||0).toFixed(1)+'%')+'"><i class="arep-pos-bar'+(pf<0?' loss':'')+'" style="width:'+w.toFixed(1)+'%"></i></div><div class="arep-pos-val '+arepCls(pf)+'">'+arepSigned(pf)+'<small class="'+arepCls(pf)+'">'+arepPct(p.profit_pct)+'</small></div></div>');
 });
 host.innerHTML=rows.join('');
 if(meta)meta.innerText=positions.length+' 只 · 合计 '+arepSigned(s?s.unrealized_pnl:0);
}
function arepRedraw(){
 if(state.view!=='reports')return;
 var t=arepTabId();
 if(t==='overview'&&AREP.overview){var d=AREP.overview;arepEqChart('arepEqChart','arepEqMeta',d.daily||[]);arepPnlChart('arepPnlChart',d.daily||[]);arepMonthChart('arepMonthChart',d.monthly||[])}
 else if(t==='user'&&AREP.user){var u=AREP.user;arepEqChart('arepEqChart','arepEqMeta',u.daily||[]);arepPnlChart('arepPnlChart',u.daily||[]);arepPosBars('arepPosBars','arepPosMeta',u.positions||[],u.summary||{})}
}
window.addEventListener('resize',function(){
 if(state.view!=='reports')return;
 if(AREP.resizeTimer)clearTimeout(AREP.resizeTimer);
 AREP.resizeTimer=setTimeout(function(){AREP.resizeTimer=0;arepRedraw()},140);
});
(async function(){try{var s=await api('/api/admin/session');if(!s.authenticated){if(window.PL)PL.reveal();return}$('loginPane').classList.add('hidden');$('consolePane').classList.remove('hidden');applyAdminLevel(s.admin_level||'super',s.username||'');await bootConsole()}catch(e){$('loginPane').classList.remove('hidden');if(window.PL)PL.fail(e&&e.message)}})();

</script>
<script>{{UIKIT_JS}}</script>
</body>
</html>`
