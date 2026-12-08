package main

// adminPageHTML 是独立管理端页面。它与玩家端共享后端进程和数据库，
// 但使用独立入口、独立令牌和独立前端壳，避免把管理功能混入玩家界面。
const adminPageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>AI股灵 · 管理端</title>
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
.eyebrow{color:var(--acc);font:11px var(--mono);letter-spacing:.18em;margin-bottom:6px}
.login-sub{color:var(--muted);font-size:13px;line-height:1.7;margin:6px 0 24px}
label{display:block;color:#b9cbe0;font-size:12px;margin:13px 0 7px}
.input{width:100%;background:#081421;border:1px solid #28425f;border-radius:10px;color:var(--text);
 padding:12px 13px;outline:none}.input:focus{border-color:var(--acc);box-shadow:0 0 0 3px #35d7b522}
.btn{border:1px solid #2b4662;background:#12283d;color:#dcecff;border-radius:9px;padding:9px 13px;font-size:13px}
.btn:hover{border-color:#4e769b}.btn.primary{background:linear-gradient(135deg,#35d7b5,#22aaa0);color:#041815;border:0;font-weight:700}.btn:disabled{opacity:.4;cursor:not-allowed}
.btn.warn{background:#3b2c1b;color:#ffd08a;border-color:#674b28}.btn.danger{background:#3a1c23;color:#ff9ba5;border-color:#6b2b37}
.full{width:100%;margin-top:18px;padding:12px}.msg{min-height:20px;color:#ff9ba5;font-size:12px;margin-top:12px}
.foot{color:#607992;font:10px var(--mono);margin-top:22px;line-height:1.8}
#consolePane{min-height:100vh;display:grid;grid-template-columns:230px minmax(0,1fr)}
/* 桌面端滚动布局规则在文件后部（@media min-width:901px），需晚于 .side/.main 基础规则 */
.side{background:#091524e6;border-right:1px solid var(--line);padding:22px 14px;display:flex;flex-direction:column;gap:7px;min-width:0}
.side .brand{margin:0 8px 22px}.side .mark{width:34px;height:34px;font-size:16px;border-radius:9px}.side h1{font-size:16px}
.side .tag{color:var(--acc);font:9px var(--mono);letter-spacing:.14em;margin:0 9px 18px}
.nav{display:flex;align-items:center;gap:9px;padding:10px 11px;border-radius:9px;color:#9fb6cd;font-size:13px;border:1px solid transparent}
.nav:hover{background:#10263a;color:#e5f4ff}.nav.on{background:#11352f;border-color:#246157;color:#8cf3d9}
.nav .ico{width:18px;height:18px;display:flex;align-items:center;justify-content:center;color:var(--acc)}.nav .ico svg{width:18px;height:18px;display:block}.side .spacer{flex:1}
.side .meta{color:#5d7891;font:10px var(--mono);line-height:1.8;padding:9px}
.main{padding:26px 30px;width:100%;min-width:0}
.top{display:flex;justify-content:space-between;align-items:flex-start;gap:20px;margin-bottom:24px}
.top h2{font-size:22px;margin:0 0 6px}.top p{color:var(--muted);font-size:12px;margin:0}
.top-actions{display:flex;gap:8px;flex-wrap:wrap;justify-content:flex-end}
.view{display:none}.view.on{display:block}
.grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:13px}
.card{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:13px;padding:17px}
.kpi .k{color:var(--muted);font-size:11px}.kpi .v{font:600 25px var(--mono);margin:7px 0 3px}.kpi .s{color:#62809b;font-size:10px}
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
th{color:#7895b1;font-weight:500;background:#0a1725;font-size:11px}tr:last-child td{border-bottom:0}
td .who{font-weight:600}.code{font:10px var(--mono);color:#6886a2;margin-top:3px}
.pill{display:inline-block;padding:2px 7px;border-radius:99px;font-size:10px;border:1px solid}.pill.ok{color:#72e8c4;border-color:#236354;background:#0f2c27}
.pill.off{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}.pill.admin{color:#ffd28a;border-color:#75572a;background:#2e2515}
.row-actions{display:flex;gap:5px}.mini{padding:4px 7px;font-size:10px;border-radius:6px}
.user-summary{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px}
.sum-card{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:14px}
.sum-card .k{color:#7895b1;font-size:11px}.sum-card .v{font:600 22px var(--mono);margin-top:6px;color:#e5f4ff}.sum-card .s{font-size:10px;color:#5f7c96;margin-top:4px}
.user-toolbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin:14px 0 12px}
.user-toolbar .input{width:auto;min-width:128px;padding:8px 10px;font-size:12px}
.user-toolbar .input.search{min-width:230px}.user-toolbar .btn{padding:8px 10px;font-size:12px}
.user-cell{display:flex;align-items:center;gap:9px}.uav{width:32px;height:32px;border-radius:10px;display:grid;place-items:center;background:#102a3f;border:1px solid #244964;font-size:17px;flex:0 0 auto}
.uav.lg{width:52px;height:52px;border-radius:14px;font-size:27px}.user-sub{font-size:10px;color:#6886a2;margin-top:3px}
.pill.risk-low{color:#8fc9ff;border-color:#315d86;background:#10263a}.pill.risk-mid{color:#ffd28a;border-color:#75572a;background:#2e2515}.pill.risk-high{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.user-pager{display:flex;align-items:center;justify-content:flex-end;gap:8px;padding-top:12px;color:#7895b1;font-size:11px}.user-pager .btn{padding:4px 8px;font-size:10px}
.overlay{position:fixed;inset:0;background:#020912b8;backdrop-filter:blur(2px);z-index:40;display:none}.overlay.on{display:block}
.drawer{position:fixed;top:0;right:0;width:min(560px,100vw);height:100vh;background:#081422;border-left:1px solid #264861;z-index:41;transform:translateX(103%);transition:transform .24s ease;display:flex;flex-direction:column;box-shadow:-30px 0 60px #0008}
.drawer.on{transform:none}.drawer-head{display:flex;justify-content:space-between;gap:16px;align-items:flex-start;padding:20px 22px;border-bottom:1px solid #1b3248}
.drawer-head h3{font-size:18px;margin:3px 0 4px}.drawer-body{padding:20px 22px;overflow:auto;flex:1}
.drawer-hero{display:flex;align-items:center;gap:13px;padding:14px;border:1px solid #1d3b54;border-radius:13px;background:linear-gradient(135deg,#0d2335,#0a1827);margin-bottom:14px}
.drawer-hero h4{font-size:16px;margin:0 0 4px}.drawer-stats{display:grid;grid-template-columns:repeat(3,1fr);gap:9px;margin-bottom:18px}
.drawer-stat{background:#0b1b2b;border:1px solid #19354c;border-radius:9px;padding:10px}.drawer-stat span{display:block;color:#7895b1;font-size:10px}.drawer-stat b{display:block;color:#e5f4ff;font:600 15px var(--mono);margin-top:5px}
.sec-title{font-size:12px;color:#8cf3d9;letter-spacing:.04em;margin:22px 0 10px;display:flex;align-items:center;gap:8px}.sec-title:before{content:"";width:6px;height:6px;border-radius:50%;background:var(--acc);box-shadow:0 0 8px var(--acc)}.sec-title.danger{color:#ff9ba5}.sec-title.danger:before{background:#ff7c8a;box-shadow:0 0 8px #ff7c8a}
.field-full{grid-column:1/-1}.avatar-pick{display:flex;gap:6px;flex-wrap:wrap}.avatar-choice{width:34px;height:34px;border-radius:9px;border:1px solid #294762;background:#0b1b2b;display:grid;place-items:center;font-size:18px;cursor:pointer}.avatar-choice.on{border-color:var(--acc);background:#10342f;box-shadow:0 0 0 2px #35d7b533}
.hint{font-size:10px;color:#6d89a3;line-height:1.7}.edit-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap;margin-top:12px}
.position-list,.trade-list{display:flex;flex-direction:column;gap:6px}.position-row,.trade-row{display:flex;justify-content:space-between;gap:10px;padding:8px 10px;border:1px solid #172e43;border-radius:8px;font-size:11px;background:#0a1826}.position-row b,.trade-row b{font-size:11px;color:#d8eeff}
.trade-side{display:inline-block;padding:1px 5px;border-radius:4px;font-size:9px;margin-right:4px}.trade-side.buy{color:#ff9ba5;background:#2b141a}.trade-side.sell{color:#72e8c4;background:#0f2c27}
.danger-zone{border:1px solid #542833;border-radius:11px;padding:12px;background:#1c1016;margin-top:10px}.danger-zone b{color:#ffb3bb;font-size:12px}
.empty{color:#6d89a3;text-align:center;padding:24px;font-size:12px}
.status-list{display:flex;flex-direction:column;font-size:12px}.status-list>div{display:grid;grid-template-columns:130px minmax(0,1fr);gap:10px;align-items:start;padding:8px 0;border-bottom:1px solid #14283d}
.status-list b{color:#7f9bb5;font-weight:400;line-height:1.55}.status-list .mono{min-width:0;text-align:left;word-break:break-all}.mono{font-family:var(--mono);font-size:11px;color:#b8d5ec}
.audit-item{display:flex;gap:10px;padding:8px 0;border-bottom:1px solid #14283d;font-size:11px;color:#9fb6cd}
.audit-item time{color:#5f7c96;font-family:var(--mono);white-space:nowrap}.audit-item b{color:#c7e9ff;font-weight:500}
.grid.two{grid-template-columns:repeat(2,minmax(0,1fr));align-items:start}.grid.three{grid-template-columns:repeat(3,minmax(0,1fr));align-items:start}
.alert-list{display:flex;flex-direction:column;gap:7px}.alert-item{display:flex;gap:9px;align-items:flex-start;padding:9px 10px;border:1px solid #19354c;border-radius:9px;background:#0a1826;font-size:11px;line-height:1.6}
.alert-item .tag{flex:0 0 auto;font:9px var(--mono);padding:2px 5px;border-radius:4px;border:1px solid #315d86;color:#8fc9ff}.alert-item.warn .tag{color:#ffd28a;border-color:#75572a}.alert-item.danger .tag{color:#ff9ba5;border-color:#6b2b37}.alert-item.ok .tag{color:#72e8c4;border-color:#236354}
.alert-item b{color:#dcecff;font-weight:500}.alert-item .detail{color:#7895b1;display:block;margin-top:2px}
.mini-bars{display:flex;flex-direction:column;gap:9px}.bar-row{display:grid;grid-template-columns:72px 1fr 38px;align-items:center;gap:8px;font-size:11px;color:#9fb6cd}.bar-track{height:7px;background:#0a1725;border-radius:99px;overflow:hidden;border:1px solid #172b41}.bar-fill{height:100%;background:linear-gradient(90deg,#35d7b5,#7aa7ff);border-radius:99px}.bar-num{text-align:right;font-family:var(--mono);color:#dcecff}.table-note{color:#6886a2;font-size:10px;line-height:1.7;margin-top:8px}
.data-toolbar{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin:12px 0}.data-toolbar .input{width:auto;min-width:150px;padding:8px 10px;font-size:12px}.data-toolbar .input.search{min-width:240px}.data-toolbar .btn{padding:8px 10px;font-size:12px}
@media(max-width:900px){.grid.two,.grid.three{grid-template-columns:1fr}}
.field-row{display:grid;grid-template-columns:1fr 1fr;gap:13px}.field{margin-top:9px}
.field label{margin:0 0 6px}.field .input{padding:9px 10px;font-size:12px}
.number-field{position:relative}.field .number-field .input{padding-right:36px;appearance:textfield;-moz-appearance:textfield}
.field .number-field .input::-webkit-inner-spin-button,.field .number-field .input::-webkit-outer-spin-button{-webkit-appearance:none;margin:0}
.number-stepper{position:absolute;right:6px;top:50%;transform:translateY(-50%);display:flex;flex-direction:column;gap:1px;z-index:1}
.number-stepper button{width:20px;height:14px;padding:0;border:1px solid #2a5570;border-radius:4px;background:#0c2133;color:#8fb9ff;font:9px var(--mono);line-height:1;display:grid;place-items:center;cursor:pointer}
.number-stepper button:hover{background:#123b4f;border-color:#3a7c8b;color:#8cf3d9}
.sys-checks{display:flex;flex-direction:column;gap:6px}
#sysRuntime .mono,#sysStats .mono,#sysConfigInfo .mono{word-break:break-all;line-height:1.5}
.sys-check{display:flex;gap:8px;align-items:flex-start;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:11px;line-height:1.55}
.sys-check .v46-badge{flex:0 0 auto;margin-top:1px}
.sys-check b{color:#dcecff;font-weight:500}
.sys-check .meta{color:#7895b1;font-size:10px;margin-top:2px}
.sys-actions{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.sys-cfg-group{border:1px solid #1b3a52;border-radius:11px;background:linear-gradient(160deg,#0d1f30,#0a1624);margin-top:10px}
.sys-cfg-group>summary{cursor:pointer;padding:11px 13px;color:#dcecff;font-size:12px;font-weight:600;list-style:none;display:flex;align-items:center;justify-content:flex-start;gap:10px}
.sys-cfg-group>summary .hint{margin-left:auto}
.sys-cfg-group>summary::-webkit-details-marker{display:none}
.sys-cfg-group>summary:before{content:"▸";color:#5de0c0;margin-right:7px;transition:transform .15s}
.sys-cfg-group[open]>summary:before{transform:rotate(90deg)}
.sys-cfg-group>summary .hint{font-weight:400}
.sys-cfg-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px 12px;padding:2px 13px 14px}
.sys-cfg-field{min-width:0}
.sys-cfg-field.wide{grid-column:1/-1}
.sys-cfg-field label{display:block;color:#9fb6cd;font-size:10px;margin:0 0 5px;line-height:1.4}
.sys-cfg-field .input{width:100%;padding:8px 9px;font-size:11px;border-radius:8px}
.sys-cfg-field .sys-cfg-num{position:relative}
.sys-cfg-field .sys-cfg-num .input{padding-right:36px;appearance:textfield;-moz-appearance:textfield}
.sys-cfg-field .sys-cfg-num .input::-webkit-inner-spin-button,.sys-cfg-field .sys-cfg-num .input::-webkit-outer-spin-button{-webkit-appearance:none;margin:0}
.sys-cfg-field textarea.input{resize:vertical;min-height:52px;line-height:1.6}
.sys-cfg-field .hint{margin-top:3px;font-size:9px}
.sys-cfg-check{display:flex!important;align-items:center;gap:7px;color:#cfe6f8!important;font-size:11px!important;margin:0!important;padding:7px 0;cursor:pointer}
.sys-cfg-check input{appearance:none;-webkit-appearance:none;width:15px;height:15px;border:1px solid #2a5570;border-radius:4px;background:#081421;margin:0;position:relative;cursor:pointer;flex:0 0 auto}
.sys-cfg-check input:checked{background:#123b35;border-color:#35d7b5;box-shadow:0 0 0 2px #35d7b522}
.sys-cfg-check input:checked:after{content:"";position:absolute;left:4px;top:1px;width:4px;height:8px;border:solid #8cf3d9;border-width:0 2px 2px 0;transform:rotate(45deg)}
.sys-cfg-toolbar{position:sticky;top:0;z-index:3;background:#081422ee;border-bottom:1px solid #19354c;padding:9px 0;margin-bottom:8px;display:flex;gap:8px;flex-wrap:wrap;align-items:center;backdrop-filter:blur(4px)}
.sys-cfg-toolbar .btn{padding:7px 10px;font-size:11px}
.sys-cfg-toolbar .input.search{width:auto;min-width:190px;padding:7px 9px;font-size:11px}
.sys-cfg-summary{display:flex;gap:6px;flex-wrap:wrap}
.sys-json{max-height:320px;overflow:auto;background:#06101b;border:1px solid #19354c;border-radius:9px;padding:10px;font:10px/1.55 var(--mono);color:#a9c8e2;white-space:pre-wrap;word-break:break-all}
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
.v46-kpi span{display:block;color:#7895b1;font-size:10px}.v46-kpi b{display:block;color:#e5f4ff;font:600 19px var(--mono);margin-top:6px}
.v46-kpi b.ok{color:#72e8c4}.v46-kpi b.warn{color:#ffd28a}.v46-kpi b.danger{color:#ff9ba5}.v46-kpi b.up{color:#ff9ba5}.v46-kpi b.down{color:#72e8c4}
.v46-section{background:linear-gradient(160deg,#0e2032,#0b1726);border:1px solid var(--line);border-radius:12px;padding:14px;margin-top:13px}
.v46-section h3{font-size:13px;margin:0 0 10px;color:#dcecff;display:flex;gap:8px;align-items:center;justify-content:space-between}
.v46-section h3 .hint{font-weight:400}
.v46-toolbar{display:flex;gap:7px;flex-wrap:wrap;align-items:center;margin:0 0 10px}
.v46-toolbar .input{width:auto;min-width:130px;padding:7px 9px;font-size:11px}
.v46-toolbar .input.search{min-width:220px}
.v46-json{background:#07111d;border:1px solid #19354c;border-radius:8px;padding:10px;color:#b9d7ef;font:11px/1.6 var(--mono);white-space:pre-wrap;max-height:360px;overflow:auto}
.v46-toolbar .btn{padding:7px 9px;font-size:11px}
.v46table{width:100%;font-size:11px;table-layout:auto}.v46table th,.v46table td{padding:7px 8px}.v46table td{white-space:nowrap}
.v46-link{color:#7aa7ff;cursor:pointer;text-decoration:underline;text-underline-offset:2px}
.v46-badge{display:inline-block;padding:1px 6px;border-radius:99px;font-size:9px;border:1px solid #315d86;color:#8fc9ff;background:#10263a}
.v46-badge.ok{color:#72e8c4;border-color:#236354;background:#0f2c27}.v46-badge.warn{color:#ffd28a;border-color:#75572a;background:#2e2515}
.v46-badge.danger{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.v46-note{display:flex;gap:7px;align-items:flex-start;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:11px;line-height:1.6;margin-bottom:6px}
.v46-note .meta{color:#6886a2;font-size:9px;margin-top:3px}
.v46-split{display:grid;grid-template-columns:1fr 1fr;gap:12px;align-items:start}
.v46-timeline{max-height:360px;overflow:auto}
.v46-form{display:flex;gap:7px;flex-wrap:wrap;align-items:flex-end;margin:8px 0 12px}
.v46-form .field{margin:0;min-width:120px}.v46-form .field.grow{flex:1;min-width:240px}
.v46-form input,.v46-form select,.v46-form textarea{padding:7px 9px;font-size:11px}
.v46-form textarea{min-height:52px;resize:vertical}
.v46-empty{color:#6d89a3;text-align:center;padding:18px;font-size:11px}
.mkt-admin-status{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:8px;margin-bottom:12px}.mkt-admin-status>div{border:1px solid #19354c;border-radius:9px;padding:9px 10px;background:#0a1826}
.mkt-admin-status span{display:block;color:#7895b1;font-size:9px;letter-spacing:.4px}
.mkt-admin-status b{display:block;margin-top:5px;color:#dcecff;font:600 12px var(--mono);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.mkt-admin-status b.ok{color:#72e8c4}.mkt-admin-status b.warn{color:#ffd28a}.mkt-admin-status b.danger{color:#ff9ba5}
.mkt-admin-index-grid{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:8px}
.mkt-admin-index{border:1px solid #19354c;border-radius:10px;padding:10px 11px;background:linear-gradient(150deg,#10263a,#0a1624)}
.mkt-admin-index .nm{display:flex;justify-content:space-between;gap:6px;color:#8ea9c3;font-size:10px}
.mkt-admin-index .px{margin-top:6px;font:700 18px var(--mono);color:#e5f4ff}
.mkt-admin-index .sub{display:flex;justify-content:space-between;margin-top:4px;color:#6886a2;font-size:9px}
.mkt-admin-split{display:grid;grid-template-columns:1.1fr .9fr;gap:12px;align-items:start}
.mkt-admin-trend{display:flex;flex-direction:column;gap:7px;margin-top:4px}
.mkt-admin-trend-row{display:grid;grid-template-columns:66px minmax(120px,1fr) 62px 180px;gap:9px;align-items:center}
.mkt-admin-trend-row>span:first-child{color:#8ea9c3;font:600 10px var(--mono)}
.mkt-admin-trend-bar{height:6px;border-radius:99px;background:#0b1b2b;border:1px solid #17324a;overflow:hidden}
.mkt-admin-trend-bar i{display:block;height:100%;background:linear-gradient(90deg,#2cb89a,#5de0c0)}
.mkt-admin-trend-row>b{font:600 11px var(--mono);color:#dcecff;text-align:right}
.mkt-admin-trend-row>.meta{color:#6886a2;font-size:9px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.mkt-admin-check{display:inline-flex;align-items:center;gap:5px;color:#9fb6cd;font-size:10px;white-space:nowrap}
.mkt-up{color:#ff9ba5}.mkt-down{color:#72e8c4}.mkt-flat{color:#9fb6cd}
.mkt-admin-sect{display:inline-flex;align-items:center;gap:5px;padding:2px 7px;border:1px solid #246157;border-radius:99px;background:#11352f;color:#8cf3d9;font-size:9px}
.v46-kpis.mkt-admin-kpis{grid-template-columns:repeat(4,minmax(0,1fr))}
.mkt-admin-toolbar .input.search{flex:1 1 300px;max-width:420px}
/* 股票池 v4.15：池况、规则、候选与结构画像 */
.v46-pool-toolbar .input.search{flex:1 1 220px;max-width:420px}
.v46-pool-head{display:flex;gap:16px;align-items:center;justify-content:space-between;flex-wrap:wrap;margin:2px 0 12px}
.v46-pool-title{display:flex;gap:9px;align-items:center;color:#e5f4ff;font:600 15px var(--mono)}
.v46-pool-sub{color:#7895b1;font-size:10px;margin-top:4px}
.v46-pool-progress{flex:1 1 320px;min-width:220px}
.v46-pool-track{height:8px;border:1px solid #19354c;background:#071421;border-radius:99px;overflow:visible;position:relative}
.v46-pool-track i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#277d72,#5de0c0)}
.v46-pool-target{position:absolute;top:-4px;bottom:-4px;width:2px;background:#ffd28a;border-radius:2px;opacity:.85}
.v46-pool-progress>span{position:relative;display:block;height:16px;color:#6886a2;font:9px var(--mono);margin-top:6px}
.v46-pool-progress>span i{position:absolute;top:0;font-style:normal;white-space:nowrap}
.v46-pool-progress>span .cur{left:0}
.v46-pool-progress>span .goal{transform:translateX(-50%)}
.v46-pool-progress>span .max{right:0}
.v46-pool-kpis{grid-template-columns:repeat(6,minmax(0,1fr));margin-bottom:10px}
.v46-pool-chips{display:flex;gap:6px;flex-wrap:wrap}
.v46-pool-chip{display:inline-flex;gap:5px;align-items:center;border:1px solid #19354c;background:#0a1826;border-radius:8px;padding:4px 8px;color:#8ea9c3;font-size:10px}
.v46-pool-chip b{color:#dcecff;font:600 11px var(--mono)}
.v46-pool-rule-grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;align-items:start}
.v46-pool-rule{border:1px solid #19354c;border-radius:9px;padding:10px 11px;background:#0a1826;min-width:0;align-self:start}
.v46-pool-rule h4{margin:0 0 7px;color:#dcecff;font-size:11px;display:flex;gap:6px;align-items:center;justify-content:space-between}
.v46-pool-rule li{list-style:none;padding:3px 0;color:#9fb6cd;font-size:10px;line-height:1.55;display:flex;gap:6px;align-items:flex-start}
.v46-pool-rule li:before{content:"";flex:0 0 4px;height:4px;border-radius:50%;background:#35d7b5;margin-top:6px}
.v46-pool-rule li.warn:before{background:#ffbf69}.v46-pool-rule li.hard:before{background:#ff9ba5}
.v46-pool-rule .meta{color:#6886a2;font-size:9px;line-height:1.6;margin-top:5px}
.v46-pool-checks{display:flex;gap:6px;flex-wrap:wrap;margin-top:7px}
.v46-pool-check{display:inline-flex;gap:5px;align-items:center;border:1px solid #19354c;border-radius:7px;padding:5px 7px;background:#0a1826;color:#9fb6cd;font-size:10px}
.v46-pool-check.pass{border-color:#236354;color:#8cf3d9;background:#0f2c27}
.v46-pool-check.warn{border-color:#75572a;color:#ffd28a;background:#2e2515}
.v46-pool-check.block{border-color:#6b2b37;color:#ff9ba5;background:#2b141a}
.v46-pool-check.pending{border-color:#315d86;color:#8fc9ff}
.v46-pool-subcell{color:#6886a2;font-size:9px;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:130px}
.v46-pool-subcell.warn{color:#ffd28a}
.v46-pool-actions{display:flex;gap:4px;flex-wrap:nowrap}
#v46PoolAdd{scroll-margin-top:110px}
.v46-pool-reason{max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#9fb6cd}
@media(max-width:1100px){.v46-pool-kpis{grid-template-columns:repeat(3,minmax(0,1fr))}.v46-pool-rule-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:700px){.v46-pool-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.v46-pool-head{display:block}.v46-pool-progress{margin-top:10px}}
@media(max-width:1100px){.v46-kpis{grid-template-columns:repeat(3,minmax(0,1fr))}.v46-kpis.mkt-admin-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:700px){.v46-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.v46-split{grid-template-columns:1fr}.sys-cfg-grid{grid-template-columns:1fr}.mkt-admin-status{grid-template-columns:repeat(2,minmax(0,1fr))}.mkt-admin-index-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.mkt-admin-split{grid-template-columns:1fr}.mkt-admin-trend-row{grid-template-columns:44px minmax(70px,1fr) 46px 116px}}
/* 数据与来源 */
.src-hero{display:flex;justify-content:space-between;gap:18px;align-items:flex-start;padding:18px 20px;margin-bottom:14px;border:1px solid #1d4154;border-radius:14px;background:linear-gradient(135deg,#0d2835,#0b1828 58%,#101d31);box-shadow:inset 0 1px 0 #35d7b51a}
.src-hero h3{font-size:18px;margin:2px 0 7px;color:#e8f8ff}.src-hero p{margin:0;color:#8faec5;font-size:12px;line-height:1.8;max-width:760px}.src-hero .eyebrow{margin-bottom:0;color:#5de0c0}
.src-lock{flex:0 0 245px;border:1px solid #5d4a2c;border-radius:11px;padding:11px 13px;background:#241d13}.src-lock b{display:block;color:#ffd28a;font-size:12px;margin-bottom:4px}.src-lock span{display:block;color:#bba27a;font-size:10px;line-height:1.6}
.src-health{display:flex;flex-direction:column;gap:7px}.src-health-row{display:grid;grid-template-columns:8px minmax(96px,1fr) 56px 64px;gap:8px;align-items:center;padding:8px 9px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:11px;color:#a9c2d7}.src-health-row .dot{width:7px;height:7px;border-radius:50%;background:#5f7c96}.src-health-row.ok .dot{background:#35d7b5;box-shadow:0 0 8px #35d7b5}.src-health-row.warn .dot{background:#ffbf69}.src-health-row.bad .dot{background:#ff6b7a}.src-health-row b{color:#dcecff;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.src-health-row .lat{text-align:right;font-family:var(--mono);color:#7aa7ff}.src-health-row .st{text-align:right;font-size:10px;color:#8ea9c3}
.src-toolbar{display:flex;gap:7px;flex-wrap:wrap;align-items:center;margin:0 0 10px}.src-toolbar .input{width:auto;min-width:160px;padding:7px 9px;font-size:11px}.src-toolbar .btn{padding:6px 9px;font-size:11px}
.src-kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin-bottom:12px}.src-kpis>div{border:1px solid #19354c;border-radius:10px;background:#0b1b2b;padding:11px}.src-kpis span{display:block;color:#7895b1;font-size:10px}.src-kpis b{display:block;margin-top:5px;color:#e5f4ff;font:600 18px var(--mono)}
.src-empty{color:#6d89a3;text-align:center;padding:20px;font-size:11px}.src-note{display:flex;gap:9px;align-items:flex-start;padding:9px 10px;border:1px solid #19354c;border-radius:8px;background:#0a1826;font-size:11px;color:#9fb6cd;line-height:1.6;margin-bottom:7px}.src-note b{color:#dcecff}.src-note .tag{flex:0 0 auto}.src-mono{font-family:var(--mono);font-size:10px;color:#8ea9c3;word-break:break-all}
/* 表格列宽由 uiKitJS 统一按最长内容计算（管理端/玩家端一致） */
.src-h-time{white-space:nowrap}
.src-cat-title{display:flex;align-items:center;justify-content:space-between;gap:8px;margin:15px 0 7px;color:#8cf3d9;font-size:12px}.src-cat-title span{color:#6886a2;font-size:10px;font-weight:400}
.src-row-actions{display:flex;gap:5px;flex-wrap:wrap}.src-pill{display:inline-block;padding:1px 6px;border-radius:99px;font-size:9px;border:1px solid #315d86;color:#8fc9ff;background:#10263a}.src-pill.ok{color:#72e8c4;border-color:#236354;background:#0f2c27}.src-pill.warn{color:#ffd28a;border-color:#75572a;background:#2e2515}.src-pill.danger{color:#ff9ba5;border-color:#6b2b37;background:#2b141a}
.src-form{display:grid;grid-template-columns:1fr 1fr;gap:11px 12px}.src-form label{display:flex;flex-direction:column;gap:5px;color:#8faec5;font-size:10px}.src-form label.src-wide{grid-column:1/-1}.src-form .input,.src-form select{padding:8px 9px;font-size:11px;background:#091725;border:1px solid #24455e;border-radius:7px;color:#dcecff}.src-form .hint{margin:0}.src-form .src-check{flex-direction:row;align-items:center;gap:7px;color:#b8cfe2}.src-form .src-check input{accent-color:#35d7b5;width:14px;height:14px}
.src-health-ctl{display:flex;gap:12px;align-items:flex-end;flex-wrap:wrap}.src-health-ctl label{display:flex;flex-direction:column;gap:5px;color:#8faec5;font-size:10px}.src-health-ctl .input{width:130px;padding:8px 9px;font-size:11px}.src-health-ctl label.src-check{flex-direction:row;align-items:center;gap:7px;padding-bottom:8px;color:#b8cfe2}
.src-form input[type=number],.src-health-ctl input[type=number]{appearance:textfield;-moz-appearance:textfield}.src-form input[type=number]::-webkit-outer-spin-button,.src-form input[type=number]::-webkit-inner-spin-button,.src-health-ctl input[type=number]::-webkit-outer-spin-button,.src-health-ctl input[type=number]::-webkit-inner-spin-button{-webkit-appearance:none;margin:0}
@media(max-width:900px){.src-hero{display:block}.src-lock{margin-top:12px}.src-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}.src-health-row{grid-template-columns:8px minmax(70px,1fr) 48px 54px}.src-form{grid-template-columns:1fr}}
{{UIKIT_CSS}}
</style>
</head>
<body>
<div id="loginPane">
  <div class="login-card">
    <div class="brand"><div class="mark">灵</div><div><div class="eyebrow">OPERATIONS CONSOLE</div><h1>AI股灵 · 管理端</h1></div></div>
    <div class="login-sub">仅限授权管理员。玩家账号请从用户端登录，管理端不提供注册入口。</div>
    <label for="loginUser">管理员账号</label>
    <input class="input" id="loginUser" autocomplete="username" placeholder="请输入管理员账号">
    <label for="loginPass">密码</label>
    <input class="input" id="loginPass" type="password" autocomplete="current-password" placeholder="请输入密码" onkeydown="if(event.key==='Enter')doLogin()">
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
    <div class="nav" data-view="market" onclick="showView('market')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 19V5"/><path d="M4 19h16"/><path d="M7 15l3-4 3 2 4-6"/></svg></span>市场数据</div>
    <div class="nav" data-view="sources" onclick="showView('sources')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><ellipse cx="12" cy="5.5" rx="7.5" ry="3.5"/><path d="M4.5 5.5v6c0 1.9 3.4 3.5 7.5 3.5s7.5-1.6 7.5-3.5v-6"/><path d="M4.5 11.5v6c0 1.9 3.4 3.5 7.5 3.5s7.5-1.6 7.5-3.5v-6"/></svg></span>数据与来源</div>
    <div class="nav" data-view="eligibility" onclick="showView('eligibility')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6z"/><path d="M9 12l2 2 4-4"/></svg></span>交易资格</div>
    <div class="nav" data-view="trading" onclick="showView('trading')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 7h16"/><path d="M4 12h10"/><path d="M4 17h7"/><path d="M17 12l3 3-3 3"/></svg></span>交易与资金</div>
    <div class="nav" data-view="ai" onclick="showView('ai')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="5" y="7" width="14" height="11" rx="3"/><path d="M9 12h.01M15 12h.01M9 16h6"/><path d="M12 3v4"/></svg></span>AI 决策</div>
    <div class="nav" data-view="rankings" onclick="showView('rankings')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 21V10M16 21V4M4 21h16"/><path d="M8 14h4"/></svg></span>榜单与公平</div>
    <div class="nav" data-view="operations" onclick="showView('operations')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 7h-5V2"/><path d="M20 7a8 8 0 0 0-14.9 2.5"/><path d="M4 17h5v5"/><path d="M4 17a8 8 0 0 0 14.9-2.5"/></svg></span>结算与同步</div>
    <div class="nav" data-view="audit" onclick="showView('audit')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 4h9a2 2 0 0 1 2 2v13a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V9"/><path d="M3 4h6v6H3z"/><path d="M9 14h6M9 18h4"/></svg></span>审计中心</div>
    <div class="nav" data-view="system" onclick="showView('system')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d="M4 6h16"/><circle cx="9" cy="6" r="2"/><path d="M4 12h16"/><circle cx="15" cy="12" r="2"/><path d="M4 18h16"/><circle cx="11" cy="18" r="2"/></svg></span>系统与配置</div>
    <div class="spacer"></div>
    <div class="meta">管理端 v{{VERSION}}<br>独立会话 · 独立权限</div>
    <button class="btn danger" onclick="logout()">退出管理端</button>
  </aside>
  <main class="main">
    <div class="top">
      <div><div class="eyebrow">ADMIN WORKSPACE</div><h2 id="viewTitle">运营概览</h2><p id="viewDesc">系统状态、用户规模与最近管理动作。</p></div>
      <div class="top-actions"><button class="btn" onclick="refreshCurrent()">刷新当前页</button><button class="btn" onclick="logout()">退出</button></div>
    </div>

    <section class="view on" id="view-overview">
      <div class="grid">
        <div class="card kpi a"><div class="k">注册会员</div><div class="v" id="kUsers">--</div><div class="s">不含管理员</div></div>
        <div class="card kpi b"><div class="k">交易日历</div><div class="v" id="kCalendar">--</div><div class="s">已落库交易日</div></div>
        <div class="card kpi c"><div class="k">公司行为</div><div class="v" id="kActions">--</div><div class="s">分红 / 送转</div></div>
        <div class="card kpi d"><div class="k">服务版本</div><div class="v" id="kVersion" style="font-size:19px">--</div><div class="s" id="kQuote">行情源检查中</div></div>
      </div>
      <div class="grid mt">
        <div class="card kpi a"><div class="k">会员总资产</div><div class="v" id="kEquity">--</div><div class="s">现金 + 持仓市值</div></div>
        <div class="card kpi b"><div class="k">今日成交</div><div class="v" id="kTodayTrades">--</div><div class="s">笔交易</div></div>
        <div class="card kpi c"><div class="k">今日 AI 决策</div><div class="v" id="kTodayDecisions">--</div><div class="s">条决策记录</div></div>
        <div class="card kpi d"><div class="k">运行告警</div><div class="v" id="kAlerts">--</div><div class="s">数据 / 资金 / AI</div></div>
      </div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>游戏健康告警</h3><div id="healthAlerts" class="alert-list"><div class="empty">加载中…</div></div></div>
        <div class="card"><h3><span class="dot"></span>AI 模式分布</h3><div id="modeBars" class="mini-bars"><div class="empty">加载中…</div></div><div class="table-note" id="modeNote">按会员当前 AI 模式统计</div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>最近审计</h3><div id="auditList"><div class="empty">暂无记录</div></div></div>
    </section>

    <section class="view" id="view-users">
      <div class="user-summary">
        <div class="sum-card"><div class="k">注册会员</div><div class="v" id="sumUsers">--</div><div class="s">不含管理员</div></div>
        <div class="sum-card"><div class="k">正常账号</div><div class="v" id="sumActive">--</div><div class="s">可登录与交易</div></div>
        <div class="sum-card"><div class="k">禁用账号</div><div class="v" id="sumDisabled">--</div><div class="s">已被阻止登录</div></div>
        <div class="sum-card"><div class="k">会员总资产</div><div class="v" id="sumEquity">--</div><div class="s">现金 + 持仓市值</div></div>
      </div>
      <div class="card mt">
        <h3><span class="dot"></span>用户管理</h3>
        <div class="user-toolbar">
          <input class="input search" id="userSearch" placeholder="搜索用户名 / 昵称 / ID" oninput="userFilterChanged()">
          <select class="input" id="userStatus" onchange="userFilterChanged()"><option value="all">全部状态</option><option value="active">正常</option><option value="disabled">禁用</option></select>
          <select class="input" id="userRisk" onchange="userFilterChanged()"><option value="all">全部风险</option><option value="conservative">保守</option><option value="balanced">均衡</option><option value="aggressive">激进</option></select>
          <select class="input" id="userMode" onchange="userFilterChanged()"><option value="all">全部 AI 模式</option><option value="manual">手动</option><option value="advise">AI 建议</option><option value="auto">AI 自主</option></select>
          <select class="input" id="userSort" onchange="userFilterChanged()"><option value="recent">最近登录</option><option value="equity">总资产从高到低</option><option value="created">注册从新到旧</option><option value="name">用户名 A-Z</option></select>
          <select class="input" id="userPageSize" onchange="state.userPageSize=parseInt(this.value,10)||10;state.userPage=1;renderUsers();saveUiState()"><option value="10">10 条/页</option><option value="20">20 条/页</option><option value="50">50 条/页</option></select>
          <button class="btn" onclick="loadUsers()">刷新用户</button>
          <span class="mono" id="userCount"></span>
        </div>
        <div class="table-wrap"><table><thead><tr><th>用户</th><th>状态</th><th>风险</th><th>AI 模式</th><th>总资产</th><th>现金 / 持仓</th><th>最近登录</th><th>操作</th></tr></thead><tbody id="userRows"><tr><td colspan="8" class="empty">加载中…</td></tr></tbody></table></div>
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

    <section class="view" id="view-sources">
      <div class="src-hero">
        <div><div class="eyebrow">FINANCE DATA GOVERNANCE</div><h3>一套财经数据来源，双端权限分层</h3><p>数据来源仅限股市、金融、财经，以及会影响这些数据变化的宏观、政策、产业、资金与公司行为数据；管理端负责注册、发布、授权、配额、健康与同步，用户端只能查看统一行情口径，并在已发布范围内选择财经资讯与财经检索来源。</p></div>
        <div class="src-lock"><b>范围与公平性锁定</b><span>行情 / 日 K / 日历 / 公司行为不可由用户切换；AI 模型与通知渠道属于服务通道，不计入数据来源。</span></div>
      </div>
      <div class="v46-kpis">
        <div class="v46-kpi"><span>数据来源</span><b id="srcKTotal">--</b></div>
        <div class="v46-kpi"><span>已发布</span><b id="srcKPublished" class="ok">--</b></div>
        <div class="v46-kpi"><span>用户可选</span><b id="srcKSelectable" class="ok">--</b></div>
        <div class="v46-kpi"><span>降级 / 异常</span><b id="srcKUnhealthy" class="warn">--</b></div>
        <div class="v46-kpi"><span>今日调用</span><b id="srcKCalls">--</b></div>
      </div>
      <div class="grid two">
        <div class="card"><h3><span class="dot"></span>来源健康</h3><div id="srcHealthList" class="src-health"><div class="empty">加载中…</div></div></div>
        <div class="card"><h3><span class="dot"></span>今日调用分布</h3><div id="srcUsageBars" class="mini-bars"><div class="empty">加载中…</div></div><div class="table-note" id="srcUsageNote">按来源统计；行情源为平台统一调用。</div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>最近同步任务 <span class="more" onclick="refreshCurrent()">刷新</span></h3><div id="srcRecentRuns"><div class="empty">加载中…</div></div></div>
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
      <div class="grid two">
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
          <button class="btn" onclick="sysGoTab('diagnostics')">数据库体检</button>
          <button class="btn" onclick="sysQuickSync()">同步行情</button>
          <button class="btn" onclick="sysQuickSettle()">结算榜单</button>
          <button class="btn" onclick="sysQuickBackup()">立即备份</button>
          <button class="btn" onclick="sysGoTab('security')">安全与会话</button>
        </div>
        <p class="hint" style="margin:10px 0 0">系统页所有写操作都会落审计；数据库体检只读，不会修改数据。</p>
      </div>
    </section>

    <section class="view" id="view-market">
      <div class="grid">
        <div class="card kpi a"><div class="k">候选池标的</div><div class="v" id="mCodes">--</div><div class="s">stock_meta</div></div>
        <div class="card kpi b"><div class="k">日线总数</div><div class="v" id="mBars">--</div><div class="s">daily_bars</div></div>
        <div class="card kpi c"><div class="k">K线最新日期</div><div class="v" id="mLatest" style="font-size:19px">--</div><div class="s" id="mLatestDay">交易日历 --</div></div>
        <div class="card kpi d"><div class="k">公司行为</div><div class="v" id="mActions">--</div><div class="s">分红 / 送转</div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>数据健康</h3><div id="marketAlerts" class="alert-list"><div class="empty">加载中…</div></div></div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>行情源分布</h3><div class="table-wrap"><table><thead><tr><th>来源</th><th>K线数</th><th>标的数</th><th>最早</th><th>最新</th></tr></thead><tbody id="marketSources"><tr><td colspan="5" class="empty">加载中…</td></tr></tbody></table></div></div>
        <div class="card"><h3><span class="dot"></span>最近交易日历</h3><div class="table-wrap"><table><thead><tr><th>日期</th><th>开市</th><th>备注</th></tr></thead><tbody id="marketCalendar"><tr><td colspan="3" class="empty">加载中…</td></tr></tbody></table></div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>候选池K线覆盖 <span class="table-note" id="marketIssueNote"></span></h3><div class="table-wrap"><table><thead><tr><th>代码</th><th>名称</th><th>板块</th><th>涨跌停</th><th>ST</th><th>状态</th><th>K线数</th><th>最新日期</th></tr></thead><tbody id="marketStocks"><tr><td colspan="8" class="empty">加载中…</td></tr></tbody></table></div></div>
      <div class="card mt"><h3><span class="dot"></span>最近公司行为</h3><div class="table-wrap"><table><thead><tr><th>代码</th><th>除权日</th><th>类型</th><th>每股现金</th><th>送转比例</th></tr></thead><tbody id="marketActions"><tr><td colspan="5" class="empty">加载中…</td></tr></tbody></table></div></div>
    </section>

    <section class="view" id="view-trading">
      <div class="grid">
        <div class="card kpi a"><div class="k">会员现金</div><div class="v" id="tCash">--</div><div class="s">账户可用资金</div></div>
        <div class="card kpi b"><div class="k">持仓市值</div><div class="v" id="tPosValue">--</div><div class="s">实时快照</div></div>
        <div class="card kpi c"><div class="k">今日成交</div><div class="v" id="tTodayTrades">--</div><div class="s">笔</div></div>
        <div class="card kpi d"><div class="k">待成交挂单</div><div class="v" id="tPending">--</div><div class="s">pending</div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>交易资金告警</h3><div id="tradingAlerts" class="alert-list"><div class="empty">加载中…</div></div></div>
      <div class="card mt"><h3><span class="dot"></span>最近成交</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>代码</th><th>方向</th><th>数量</th><th>价格</th><th>金额</th><th>费用</th><th>原因</th></tr></thead><tbody id="tradeRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>挂单队列</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>代码</th><th>方向</th><th>限价</th><th>状态</th></tr></thead><tbody id="orderRows"><tr><td colspan="6" class="empty">加载中…</td></tr></tbody></table></div></div>
        <div class="card"><h3><span class="dot"></span>资金流水</h3><div class="table-wrap"><table><thead><tr><th>时间</th><th>会员</th><th>类型</th><th>金额</th><th>余额</th><th>原因</th></tr></thead><tbody id="flowRows"><tr><td colspan="6" class="empty">加载中…</td></tr></tbody></table></div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>持仓集中度</h3><div class="table-wrap"><table><thead><tr><th>会员</th><th>代码</th><th>名称</th><th>股数</th><th>成本</th><th>现价</th><th>市值</th><th>盈亏</th><th>盈亏率</th></tr></thead><tbody id="positionRows"><tr><td colspan="9" class="empty">加载中…</td></tr></tbody></table></div></div>
    </section>

    <section class="view" id="view-ai">
      <div class="grid">
        <div class="card kpi a"><div class="k">已启用 AI</div><div class="v" id="aEnabled">--</div><div class="s">已配置 Key</div></div>
        <div class="card kpi b"><div class="k">AI 自主运行</div><div class="v" id="aAuto">--</div><div class="s">armed / running</div></div>
        <div class="card kpi c"><div class="k">今日决策</div><div class="v" id="aDecisions">--</div><div class="s">decision_logs</div></div>
        <div class="card kpi d"><div class="k">今日降级</div><div class="v" id="aFallback">--</div><div class="s">LLM → 规则引擎</div></div>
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

    <section class="view" id="view-rankings">
      <div class="grid">
        <div class="card kpi a"><div class="k">最新结算日</div><div class="v" id="rDate" style="font-size:19px">--</div><div class="s">daily_rankings</div></div>
        <div class="card kpi b"><div class="k">参与人数</div><div class="v" id="rParticipants">--</div><div class="s">当日有排名</div></div>
        <div class="card kpi c"><div class="k">最高日收益</div><div class="v" id="rBest">--</div><div class="s" id="rTopUser">--</div></div>
        <div class="card kpi d"><div class="k">异常收益</div><div class="v" id="rAbnormal">--</div><div class="s">已标记 abnormal</div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>最新榜单</h3><div class="table-wrap"><table><thead><tr><th>排名</th><th>会员</th><th>总资产</th><th>日收益</th><th>日收益额</th><th>净流入</th><th>交易数</th><th>异常</th></tr></thead><tbody id="rankRows"><tr><td colspan="8" class="empty">加载中…</td></tr></tbody></table></div></div>
      <div class="grid two mt">
        <div class="card"><h3><span class="dot"></span>异常收益明细</h3><div class="table-wrap"><table><thead><tr><th>会员</th><th>排名</th><th>日收益</th><th>净流入</th><th>标记</th></tr></thead><tbody id="rankAbnormalRows"><tr><td colspan="5" class="empty">暂无异常</td></tr></tbody></table></div></div>
        <div class="card"><h3><span class="dot"></span>历史结算日</h3><div class="table-wrap"><table><thead><tr><th>日期</th><th>参与人数</th><th>异常数</th></tr></thead><tbody id="rankDates"><tr><td colspan="3" class="empty">加载中…</td></tr></tbody></table></div></div>
      </div>
    </section>

    <section class="view" id="view-audit">
      <div class="card">
        <h3><span class="dot"></span>审计日志检索</h3>
        <div class="data-toolbar">
          <input class="input search" id="auditSearch" placeholder="搜索操作人 / 动作 / 详情" onkeydown="if(event.key==='Enter')auditSearchNow()">
          <select class="input" id="auditAction" onchange="auditSearchNow()"><option value="">全部动作</option></select>
          <select class="input" id="auditPageSize" onchange="auditSearchNow()"><option value="20">20 条/页</option><option value="50" selected>50 条/页</option><option value="100">100 条/页</option></select>
          <button class="btn" onclick="auditSearchNow()">搜索</button>
          <button class="btn" onclick="auditReset()">清空条件</button>
          <span class="mono" id="auditCount">--</span>
        </div>
        <div class="table-wrap"><table><thead><tr><th>时间</th><th>操作人</th><th>动作</th><th>详情</th></tr></thead><tbody id="auditRows"><tr><td colspan="4" class="empty">加载中…</td></tr></tbody></table></div>
        <div class="user-pager" id="auditPager"></div>
      </div>
    </section>
  </main>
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
        <label>分类<select class="input" id="srcFCategory"><option value="market">行情与基础数据</option><option value="news">财经资讯</option><option value="search">财经检索</option><option value="llm" data-service="1">AI 模型（服务通道）</option><option value="notify" data-service="1">通知渠道（服务通道）</option></select></label>
        <label>名称<input class="input" id="srcFName" maxlength="40" placeholder="例如：财经资讯 API"></label>
        <label>Provider<input class="input" id="srcFProvider" maxlength="40" placeholder="例如：example"></label>
        <label class="src-wide">端点（Endpoint）<input class="input" id="srcFEndpoint" maxlength="300" placeholder="api.example.com 或 https://api.example.com"></label>
        <label>探活路径<input class="input" id="srcFProbePath" maxlength="200" placeholder="/health（可留空）"></label>
        <label>状态<select class="input" id="srcFStatus"><option value="active">启用</option><option value="disabled">停用</option></select></label>
        <label>优先级<input class="input" id="srcFPriority" type="number" min="0" max="9999" value="100"></label>
        <label>权重<input class="input" id="srcFWeight" type="number" min="0.1" max="100" step="0.1" value="1"></label>
        <label>每日配额<input class="input" id="srcFQuota" type="number" min="0" value="0"></label>
        <label class="src-wide">配额说明<input class="input" id="srcFQuotaNote" maxlength="200" placeholder="0 表示不限；说明调用约束"></label>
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
      <div class="field"><label for="editRisk">风险偏好</label><select class="input" id="editRisk"><option value="conservative">保守</option><option value="balanced">均衡</option><option value="aggressive">激进</option></select></div>
    </div>
    <div class="hint">修改用户名会强制该用户重新登录；昵称、头像、风险偏好即时同步到用户端。</div>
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
  </div>
</aside>
<div id="toast"></div>

<script>
var state={users:[], view:'overview', userPage:1, userPageSize:10, editing:null, detail:null, editAvatar:'a1', scroll:{}, auditPage:1, auditPageSize:50, auditTotal:0, auditActions:[], auditAction:''};
var VIEWS=['overview','users','market','sources','eligibility','trading','ai','rankings','operations','audit','system'];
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
var RISK_LABELS={conservative:'保守',balanced:'均衡',aggressive:'激进'};
var MODE_LABELS={manual:'手动',advise:'AI 建议',auto:'AI 自主'};
function avatarEmoji(a){return AVATARS[a]||'👤'}
function riskLabel(v){return RISK_LABELS[v]||v||'--'}
function modeLabel(v){return MODE_LABELS[v]||v||'--'}
function fmtDay(s){if(!s)return '--';var d=new Date(s);if(isNaN(d.getTime()))return String(s).slice(0,10);return d.toLocaleDateString('zh-CN')}
function fmtTime(s){if(!s)return '从未登录';var d=new Date(s);if(isNaN(d.getTime()))return String(s).replace('T',' ').slice(0,16);return d.toLocaleString('zh-CN',{hour12:false})}
function $(id){return document.getElementById(id)}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function fmt(n,d){if(n===null||n===undefined||isNaN(n))return '--';d=d===undefined?2:d;return Number(n).toLocaleString('zh-CN',{minimumFractionDigits:d,maximumFractionDigits:d})}
function toast(msg,err){var d=document.createElement('div');d.className='toast'+(err?' err':'');d.innerText=msg;$('toast').appendChild(d);setTimeout(function(){d.remove()},3200)}
async function api(path,opts){opts=opts||{};opts.credentials='same-origin';opts.headers=opts.headers||{};if(opts.body&&typeof opts.body!=='string'){opts.headers['Content-Type']='application/json';opts.body=JSON.stringify(opts.body)}var r=await fetch(path,opts);var txt=await r.text();var data={};try{data=txt?JSON.parse(txt):{}}catch(e){data={raw:txt}}if(r.status===401&&path.indexOf('/api/admin/login')<0){logout(false);throw new Error('登录已过期，请重新登录')}if(!r.ok){throw new Error(data.error||('HTTP '+r.status))}if(data.error){throw new Error(data.error)}return data}
function setMsg(id,text,err){var el=$(id);if(!el)return;el.innerText=text||'';el.style.color=err?'#ff9ba5':'#72e8c4'}
async function doLogin(){var u=$('loginUser').value.trim(),p=$('loginPass').value;if(!u||!p){setMsg('loginMsg','请输入管理员账号和密码',true);return}var b=$('loginBtn');b.disabled=true;b.innerText='验证中…';try{var r=await api('/api/admin/login',{method:'POST',body:{username:u,password:p}});$('loginMsg').innerText='';$('loginPane').classList.add('hidden');$('consolePane').classList.remove('hidden');await bootConsole()}catch(e){setMsg('loginMsg',e.message,true)}finally{b.disabled=false;b.innerText='登录管理端'}}
function logout(reload){fetch('/api/admin/logout',{method:'POST',credentials:'same-origin'}).catch(function(){});try{sessionStorage.removeItem(UI_STATE_KEY)}catch(e){}$('consolePane').classList.add('hidden');$('loginPane').classList.remove('hidden');if(reload!==false){$('loginMsg').innerText='已退出管理端'}}
function showView(v,skipRefresh,skipSave){if(VIEWS.indexOf(v)<0)v='overview';if(!skipSave&&state.view&&state.view!==v)rememberScroll();var switched=state.view!==v;state.view=v;var activeTab=document.querySelector('#v46tabs-'+v+' .v46-tab.on');v46SetUrl(v,activeTab?activeTab.getAttribute('data-tab'):'');document.querySelectorAll('.nav').forEach(function(n){n.classList.toggle('on',n.dataset.view===v)});document.querySelectorAll('.view').forEach(function(s){s.classList.toggle('on',s.id==='view-'+v)});var map={overview:['运营概览','系统状态、游戏指标、AI 模式与最近管理动作。'],users:['用户管理','筛选、编辑账号资料、重置密码与查看资产/交易明细。'],market:['市场数据','全市场驾驶舱、核心池与数据质量、口径和同步任务的数据裁判台。'],sources:['数据与来源','财经数据来源注册、发布、授权、配额、健康与同步；行情口径平台统一，用户不可切换。'],eligibility:['交易资格','板块准入策略、用户授予/撤销、有效期与审计流水；未具备资格的标的不会进入行情、AI 与交易入口。'],trading:['交易与资金','成交、挂单、资金流水与持仓集中度的交易裁判台。'],ai:['AI 决策','三种模式、自主运行锁、决策日志与模型调用轨迹。'],rankings:['榜单与公平','15:05 榜单结算、异常收益与历史结算日。'],operations:['结算与同步','手动触发榜单结算、行情同步和备份。'],audit:['审计中心','检索管理操作、结算同步与用户变更的完整记录。'],system:['系统与配置','运行总览、配置热更新、版本与诊断、告警和会话安全。']};$('viewTitle').innerText=map[v][0];$('viewDesc').innerText=map[v][1];if(!skipRefresh)refreshCurrent();if(!skipSave){if(switched){var y=Number((state.scroll||{})[v])||0;requestAnimationFrame(function(){window.scrollTo(0,y)})}else{state.scroll[v]=scrollTop()}saveUiState()}}
async function bootConsole(){v46SetupTabs();var saved=readUiState();state.scroll=saved.scroll&&typeof saved.scroll==='object'?saved.scroll:{};applySavedUserPrefs(saved);state.auditPage=Math.max(1,parseInt(saved.auditPage,10)||1);var aps=parseInt(saved.auditPageSize,10);if(aps===20||aps===50||aps===100){state.auditPageSize=aps;if($('auditPageSize'))$('auditPageSize').value=String(aps)}if($('auditSearch')){$('auditSearch').value=saved.auditSearch||''}state.auditAction=saved.auditAction||'';try{await loadStats();await loadDashboard();await loadUsers();await loadAudit();await loadStatus();await loadConfig()}catch(e){toast(e.message,true)}var qs=new URLSearchParams(location.search),qv=qs.get('view');var v=VIEWS.indexOf(qv)>=0?qv:(VIEWS.indexOf(saved.view)>=0?saved.view:'overview');showView(v,true,true);restoreScroll(v);var wantTab=qs.get('tab');if(wantTab){var b=document.querySelector('#v46tabs-'+v+' .v46-tab[data-tab="'+wantTab+'"]');if(b)v46Tab(v,wantTab,b);else if(['market','sources','trading','ai','rankings','audit'].indexOf(v)>=0)refreshCurrent()}else if(['market','sources','trading','ai','rankings','audit'].indexOf(v)>=0)refreshCurrent()}
function refreshCurrent(){if(state.view==='overview'){loadStats();loadDashboard();loadAudit();loadStatus()}else if(state.view==='users'){loadUsers()}else if(state.view==='market'){var mbtn=$('v46tabs-market')?$('v46tabs-market').querySelector('.v46-tab.on'):null;var mid=mbtn?mbtn.getAttribute('data-tab'):'cockpit';v46Tab('market',mid,mbtn)}else if(state.view==='sources'){var sbtn=$('v46tabs-sources')?$('v46tabs-sources').querySelector('.v46-tab.on'):null;var sid=sbtn?sbtn.getAttribute('data-tab'):'legacy';if(sid==='legacy'||!sid)srcLoadOverview();else v46Tab('sources',sid,sbtn)}else if(state.view==='eligibility'){eligTab(state.eligTab||'policy')}else if(state.view==='trading'){loadTrading()}else if(state.view==='ai'){loadAI()}else if(state.view==='rankings'){loadRankings()}else if(state.view==='operations'){loadStatus()}else if(state.view==='audit'){loadAuditPage()}else if(state.view==='system'){var st=$('v46tabs-system')?$('v46tabs-system').querySelector('.v46-tab.on'):null;var stid=st?st.getAttribute('data-tab'):'legacy';if(stid==='config')sysCfgLoad();else if(stid==='versions')v46Tab('system','versions',st);else if(stid==='diagnostics')sysDiagRun();else if(stid==='security')v46Tab('system','security',st);else sysLoadOverview()}}
async function loadStats(){try{var s=await api('/api/admin/stats');$('kUsers').innerText=s.users==null?'--':s.users;$('kCalendar').innerText=s.calendar==null?'--':s.calendar;$('kActions').innerText=s.actions==null?'--':s.actions;var st=await api('/api/admin/status');$('kVersion').innerText='v'+(st.version||'--');var src=[];if(st.quote_source_tencent)src.push('腾讯');if(st.quote_source_sina)src.push('新浪');$('kQuote').innerText=src.length?('行情源：'+src.join(' + ')):'行情源未知'}catch(e){toast(e.message,true)}}
function alertTag(l){return l==='danger'?'严重':(l==='warn'?'注意':(l==='ok'?'正常':'提示'))}
function renderAlerts(id,alerts){var el=$(id);if(!el)return;var list=alerts||[];if(!list.length){el.innerHTML='<div class="empty">暂无告警</div>';return}el.innerHTML=list.map(function(a){var lv=a.level||'info';return '<div class="alert-item '+esc(lv)+'"><span class="tag">'+alertTag(lv)+'</span><div><b>'+esc(a.title||'')+'</b><span class="detail">'+esc(a.detail||'')+'</span></div></div>'}).join('')}
function renderBars(id,rows){var el=$(id);if(!el)return;var list=rows||[],total=list.reduce(function(n,r){return n+(Number(r.n)||0)},0);if(!list.length){el.innerHTML='<div class="empty">暂无数据</div>';return}el.innerHTML=list.map(function(r){var n=Number(r.n)||0,p=total?Math.max(2,Math.round(n/total*100)):0;return '<div class="bar-row"><span>'+esc(modeLabel(r.mode))+'</span><div class="bar-track"><div class="bar-fill" style="width:'+p+'%"></div></div><span class="bar-num">'+n+'</span></div>'}).join('')}
async function loadDashboard(){try{var d=await api('/api/admin/ops/dashboard');$('kEquity').innerText='¥'+fmt(d.equity,0);$('kTodayTrades').innerText=d.today_trades||0;$('kTodayDecisions').innerText=d.today_decisions||0;$('kAlerts').innerText=(d.alerts||[]).filter(function(a){return a.level==='danger'||a.level==='warn'}).length;renderAlerts('healthAlerts',d.alerts);renderBars('modeBars',d.mode_distribution);$('modeNote').innerText='会员 '+(d.members||0)+' 人 · 今日决策 '+(d.today_decisions||0)+' 条 · 榜单 '+esc(d.latest_rank_date||'--')}catch(e){renderAlerts('healthAlerts',[{level:'danger',title:'概览加载失败',detail:e.message}])}}
async function loadMarket(){try{var d=await api('/api/admin/ops/market');$('mCodes').innerText=d.codes||0;$('mBars').innerText=d.bars||0;$('mLatest').innerText=d.latest_bar_date||'--';$('mLatestDay').innerText='交易日历 '+(d.latest_trade_day||'--');$('mActions').innerText=d.actions||0;renderAlerts('marketAlerts',d.alerts);$('marketIssueNote').innerText=(d.issues&&d.issues.length)?('异常 '+d.issues.length+' 只'):'覆盖完整';var sources=d.sources||[];$('marketSources').innerHTML=sources.length?sources.map(function(s){return '<tr><td>'+esc(s.source||'--')+'</td><td class="mono">'+(s.bars||0)+'</td><td class="mono">'+(s.codes||0)+'</td><td class="mono">'+esc(s.first_date||'--')+'</td><td class="mono">'+esc(s.last_date||'--')+'</td></tr>'}).join(''):'<tr><td colspan="5" class="empty">暂无行情源数据</td></tr>';var cal=d.calendar||[];$('marketCalendar').innerHTML=cal.length?cal.map(function(c){return '<tr><td class="mono">'+esc(c.date||'')+'</td><td>'+(Number(c.is_open)===1?'开市':'休市')+'</td><td>'+esc(c.note||'--')+'</td></tr>'}).join(''):'<tr><td colspan="3" class="empty">暂无交易日历</td></tr>';var issueMap={};(d.issues||[]).forEach(function(i){issueMap[i.code]=1});var stocks=d.stocks||[];$('marketStocks').innerHTML=stocks.length?stocks.map(function(s){var bad=issueMap[s.code];return '<tr'+(bad?' style="background:#231a18"':'')+'><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td>'+esc(boardLabel(s.board))+'</td><td class="mono">'+(Number(s.limit_pct||0)*100).toFixed(0)+'%</td><td>'+(Number(s.is_st)===1?'ST':'--')+'</td><td>'+esc(stockStatusLabel(s.status))+'</td><td class="mono">'+(s.bars||0)+'</td><td class="mono">'+esc(s.latest_date||'--')+'</td></tr>'}).join(''):'<tr><td colspan="8" class="empty">候选池为空</td></tr>';var acts=d.corporate_actions||[];$('marketActions').innerHTML=acts.length?acts.map(function(a){return '<tr><td class="mono">'+esc(a.code)+'</td><td class="mono">'+esc(a.ex_date||'')+'</td><td>'+esc(corporateTypeLabel(a.type))+'</td><td class="mono">'+fmt(a.cash_per_share,4)+'</td><td class="mono">'+fmt(a.share_ratio,4)+'</td></tr>'}).join(''):'<tr><td colspan="5" class="empty">暂无公司行为</td></tr>'}catch(e){renderAlerts('marketAlerts',[{level:'danger',title:'市场数据加载失败',detail:e.message}])}}
function sideLabel(s){return s==='buy'?'买入':(s==='sell'?'卖出':(s||'--'))}
function sidePill(s){return '<span class="pill '+(s==='buy'?'off':'ok')+'">'+sideLabel(s)+'</span>'}
function orderStatus(s){return s==='pending'?'待成交':(s==='filled'?'已成交':(s||'--'))}
function flowTypeLabel(t){var m={deposit:'入金',withdraw:'出金',dividend:'分红',fee:'费用',reset:'重置',transfer:'划转'};return m[t]||t||'--'}
function boardLabel(b){var m={main:'主板',gem:'创业板',star:'科创板',bse:'北交所'};return m[b]||b||'--'}
function stockStatusLabel(s){var m={normal:'正常',suspended:'停牌',delisted:'退市'};return m[s]||s||'--'}
function corporateTypeLabel(t){var m={dividend:'现金分红',cash:'现金分红',split:'送转',bonus:'送转'};return m[t]||t||'--'}
function fmtRunTime(s){return s?fmtTime(s):'从未运行'}
async function loadTrading(){try{var d=await api('/api/admin/ops/trading');$('tCash').innerText='¥'+fmt(d.cash,0);$('tPosValue').innerText='¥'+fmt(d.positions_value,0);$('tTodayTrades').innerText=d.today_trades||0;$('tPending').innerText=d.pending_orders||0;renderAlerts('tradingAlerts',d.alerts);var ts=d.trades||[];$('tradeRows').innerHTML=ts.length?ts.map(function(t){return '<tr><td class="mono">'+esc(fmtTime(t.time))+'</td><td>'+esc(t.nickname||t.username||'--')+'</td><td class="mono">'+esc(t.code)+' '+esc(t.name||'')+'</td><td>'+sidePill(t.side)+'</td><td class="mono">'+(t.shares||0)+'</td><td class="mono">'+fmt(t.price,2)+'</td><td class="mono">¥'+fmt(t.amount,0)+'</td><td class="mono">¥'+fmt((Number(t.commission)||0)+(Number(t.stamp_tax)||0),2)+'</td><td>'+esc(t.reason||'--')+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无成交</td></tr>';var os=d.orders||[];$('orderRows').innerHTML=os.length?os.map(function(o){return '<tr><td class="mono">'+esc(fmtTime(o.created_at))+'</td><td>'+esc(o.nickname||o.username||'--')+'</td><td class="mono">'+esc(o.code)+' '+esc(o.name||'')+'</td><td>'+sidePill(o.side)+'</td><td class="mono">'+fmt(o.limit_price,2)+'</td><td>'+esc(orderStatus(o.status))+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无挂单</td></tr>';var fs=d.flows||[];$('flowRows').innerHTML=fs.length?fs.map(function(f){return '<tr><td class="mono">'+esc(fmtTime(f.created_at))+'</td><td>'+esc(f.username||'--')+'</td><td>'+esc(flowTypeLabel(f.type))+'</td><td class="mono" style="color:'+(Number(f.amount)>=0?'#ff9ba5':'#72e8c4')+'">'+fmt(f.amount,2)+'</td><td class="mono">'+fmt(f.balance,2)+'</td><td>'+esc(f.reason||'--')+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无资金流水</td></tr>';var ps=d.positions||[];$('positionRows').innerHTML=ps.length?ps.map(function(p){var c=Number(p.profit)>=0?'#ff9ba5':'#72e8c4';return '<tr><td>'+esc(p.username||'--')+'</td><td class="mono">'+esc(p.code)+'</td><td>'+esc(p.name||'--')+'</td><td class="mono">'+(p.shares||0)+'</td><td class="mono">'+fmt(p.avg_cost,2)+'</td><td class="mono">'+fmt(p.current_price,2)+'</td><td class="mono">¥'+fmt(p.market_value,0)+'</td><td class="mono" style="color:'+c+'">'+fmt(p.profit,2)+'</td><td class="mono" style="color:'+c+'">'+fmt(p.profit_pct,2)+'%</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无持仓</td></tr>'}catch(e){renderAlerts('tradingAlerts',[{level:'danger',title:'交易资金加载失败',detail:e.message}])}}
function autoStatusLabel(s){var m={armed:'已武装',running:'运行中',paused:'已暂停',stopped:'已停止',disarmed:'未启用'};return m[s]||s||'--'}
async function loadAI(){try{var d=await api('/api/admin/ops/ai');$('aEnabled').innerText=d.ai_enabled||0;$('aAuto').innerText=d.auto_running||0;$('aDecisions').innerText=d.today_decisions||0;$('aFallback').innerText=d.today_fallbacks||0;renderAlerts('aiAlerts',d.alerts);renderBars('aiModeBars',d.mode_distribution);var rs=d.runtime||[];$('aiRuntimeRows').innerHTML=rs.length?rs.map(function(r){return '<tr><td>'+esc(r.nickname||r.username||'--')+'</td><td>'+esc(modeLabel(r.mode))+'</td><td>'+(Number(r.has_key)===1?'已配置':'--')+'</td><td>'+esc(autoStatusLabel(r.status))+'</td><td>'+esc(r.paused_reason||'--')+'</td><td class="mono">'+esc(fmtRunTime(r.last_run_at))+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无会员 AI 配置</td></tr>';var runs=d.runs||[];$('aiRunRows').innerHTML=runs.length?runs.map(function(r){return '<tr><td class="mono">'+esc(fmtTime(r.started_at))+'</td><td>'+esc(r.username||'--')+'</td><td>'+esc(r.trigger||'--')+'</td><td>'+esc(autoStatusLabel(r.status))+'</td><td>'+esc((r.summary||'--').slice(0,80))+'</td><td style="color:#ff9ba5">'+esc(r.error||'--')+'</td></tr>'}).join(''):'<tr><td colspan="6" class="empty">暂无自主运行记录</td></tr>';var ds=d.decisions||[];$('aiDecisionRows').innerHTML=ds.length?ds.map(function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td>'+esc(x.username||'--')+'</td><td class="mono">'+esc(x.code)+' '+esc(x.name||'')+'</td><td>'+esc(x.action||'--')+'</td><td class="mono">'+(x.shares||0)+'</td><td class="mono">'+fmt(x.price,2)+'</td><td>'+esc(modeLabel(x.mode))+'</td><td>'+(Number(x.executed)===1?'已执行':'未执行')+'</td><td>'+esc((x.reason||'--').slice(0,60))+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无决策日志</td></tr>';var ts=d.traces||[];$('aiTraceRows').innerHTML=ts.length?ts.map(function(t){return '<tr><td class="mono">'+esc(fmtTime(t.created_at))+'</td><td>'+esc(t.username||'--')+'</td><td>'+esc(t.model||'--')+'</td><td>'+esc(modeLabel(t.mode))+'</td><td class="mono">'+(t.rounds||0)+'</td><td class="mono">'+(t.out_tokens||0)+'</td><td class="mono">$'+fmt(t.cost_usd,4)+'</td><td class="mono">'+(t.latency_ms||0)+'ms</td><td class="clip" style="color:'+(t.fallback?'#ffd28a':'#72e8c4')+'" title="'+esc(t.fallback||'无')+'">'+esc(v46Clip(t.fallback||'无',60))+'</td></tr>'}).join(''):'<tr><td colspan="9" class="empty">暂无模型调用记录</td></tr>'}catch(e){renderAlerts('aiAlerts',[{level:'danger',title:'AI 决策加载失败',detail:e.message}])}}
async function loadRankings(){try{var d=await api('/api/admin/ops/rankings');$('rDate').innerText=d.latest_date||'--';$('rParticipants').innerText=d.participants||0;$('rBest').innerText='+'+fmt(d.best_return,2)+'%';$('rTopUser').innerText=d.top_user?('榜首 '+d.top_user):'--';$('rAbnormal').innerText=d.abnormal_count||0;var rows=d.rows||[];$('rankRows').innerHTML=rows.length?rows.map(function(r){return '<tr><td class="mono">#'+(r.rank||'--')+'</td><td>'+esc(r.nickname||r.username||'--')+'</td><td class="mono">¥'+fmt(r.equity,0)+'</td><td class="mono" style="color:'+(Number(r.day_return)>=0?'#ff9ba5':'#72e8c4')+'">'+fmt(r.day_return,2)+'%</td><td class="mono">'+fmt(r.day_pnl,2)+'</td><td class="mono">'+fmt(r.net_flow,2)+'</td><td class="mono">'+(r.trades_count||0)+'</td><td>'+(Number(r.abnormal)===1?'<span class="pill off">异常</span>':'<span class="pill ok">正常</span>')+'</td></tr>'}).join(''):'<tr><td colspan="8" class="empty">暂无榜单数据</td></tr>';var ab=d.abnormal||[];$('rankAbnormalRows').innerHTML=ab.length?ab.map(function(r){return '<tr><td>'+esc(r.username||'--')+'</td><td class="mono">#'+(r.rank||'--')+'</td><td class="mono">'+fmt(r.day_return,2)+'%</td><td class="mono">'+fmt(r.net_flow,2)+'</td><td><span class="pill off">异常</span></td></tr>'}).join(''):'<tr><td colspan="5" class="empty">暂无异常</td></tr>';var ds=d.dates||[];$('rankDates').innerHTML=ds.length?ds.map(function(x){return '<tr><td class="mono">'+esc(x.date)+'</td><td class="mono">'+(x.participants||0)+'</td><td class="mono">'+(x.abnormal||0)+'</td></tr>'}).join(''):'<tr><td colspan="3" class="empty">暂无历史结算</td></tr>'}catch(e){toast(e.message,true)}}
function fillAuditActions(rows){var sel=$('auditAction');if(!sel)return;var cur=state.auditAction||sel.value||'';var opts=['<option value="">全部动作</option>'];var seen={};(rows||[]).forEach(function(r){if(r.action&&!seen[r.action]){seen[r.action]=1;opts.push('<option value="'+esc(r.action)+'">'+esc(r.action)+' ('+(r.n||0)+')</option>')}});sel.innerHTML=opts.join('');if(cur)sel.value=cur}
async function loadAuditPage(){var q=($('auditSearch').value||'').trim(),action=state.auditAction||$('auditAction').value||'';state.auditPageSize=parseInt($('auditPageSize').value,10)||50;state.auditAction=action;try{var d=await api('/api/admin/ops/audit?q='+encodeURIComponent(q)+'&action='+encodeURIComponent(action)+'&page='+state.auditPage+'&page_size='+state.auditPageSize);state.auditTotal=d.total||0;var rows=d.rows||[];$('auditCount').innerText=(d.total||0)+' 条 · 第 '+(d.page||1)+' / '+(d.pages||1)+' 页';$('auditRows').innerHTML=rows.length?rows.map(function(a){return '<tr><td class="mono">'+esc(fmtTime(a.created_at))+'</td><td>'+esc(a.user||'system')+'</td><td><span class="pill admin">'+esc(a.action||'--')+'</span></td><td>'+esc(a.detail||'--')+'</td></tr>'}).join(''):'<tr><td colspan="4" class="empty">没有匹配的审计记录</td></tr>';fillAuditActions(d.actions);var pages=Math.max(1,d.pages||1);$('auditPager').innerHTML='<span>第 '+state.auditPage+' / '+pages+' 页</span><button class="btn mini" onclick="auditPage(-1)" '+(state.auditPage<=1?'disabled':'')+'>上一页</button><button class="btn mini" onclick="auditPage(1)" '+(state.auditPage>=pages?'disabled':'')+'>下一页</button>';saveUiStateSoon()}catch(e){$('auditRows').innerHTML='<tr><td colspan="4" class="empty">'+esc(e.message)+'</td></tr>'}}
function auditSearchNow(){state.auditAction=($('auditAction')&&$('auditAction').value)||'';state.auditPage=1;loadAuditPage()}
function auditPage(delta){state.auditPage=Math.max(1,(state.auditPage||1)+delta);loadAuditPage()}
function auditReset(){if($('auditSearch'))$('auditSearch').value='';if($('auditAction'))$('auditAction').value='';state.auditAction='';state.auditPage=1;loadAuditPage()}
async function loadUsers(){try{var r=await api('/api/admin/users');state.users=r.users||[];renderUserSummary();renderUsers();if(state.editing){var cur=state.users.find(function(x){return x.id===state.editing.id});if(!cur){closeUserDrawer()}else{state.editing=cur;fillDrawerHeader(cur)}}}catch(e){$('userRows').innerHTML='<tr><td colspan="8" class="empty">'+esc(e.message)+'</td></tr>'}}
function renderUserSummary(){var all=state.users||[];var active=all.filter(function(u){return u.status==='active'}).length;var disabled=all.length-active;var equity=all.reduce(function(n,u){return n+(Number(u.equity)||0)},0);$('sumUsers').innerText=all.length;$('sumActive').innerText=active;$('sumDisabled').innerText=disabled;$('sumEquity').innerText='¥'+fmt(equity,0)}
function userFilterChanged(){state.userPage=1;renderUsers();saveUiState()}
function userPage(delta){state.userPage=Math.max(1,(state.userPage||1)+delta);renderUsers();saveUiState()}
function filteredUserRows(){var q=($('userSearch').value||'').trim().toLowerCase();var st=$('userStatus').value;var risk=$('userRisk').value;var mode=$('userMode').value;var rows=(state.users||[]).filter(function(u){if(st!=='all'&&u.status!==st)return false;if(risk!=='all'&&u.risk_level!==risk)return false;if(mode!=='all'&&u.mode!==mode)return false;if(!q)return true;return String(u.username||'').toLowerCase().indexOf(q)>=0||String(u.nickname||'').toLowerCase().indexOf(q)>=0||String(u.id)===q});var sort=$('userSort').value;rows.sort(function(a,b){if(sort==='equity')return (Number(b.equity)||0)-(Number(a.equity)||0);if(sort==='created')return b.id-a.id;if(sort==='name')return String(a.username||'').localeCompare(String(b.username||''),'zh-CN');var at=a.last_login_at?Date.parse(a.last_login_at):0;var bt=b.last_login_at?Date.parse(b.last_login_at):0;if(isNaN(at))at=0;if(isNaN(bt))bt=0;return bt-at||b.id-a.id});return rows}
function renderUsers(){var rows=filteredUserRows(),total=rows.length,size=state.userPageSize||10,pages=Math.max(1,Math.ceil(total/size));if(state.userPage>pages)state.userPage=pages;var page=state.userPage||1,start=(page-1)*size,slice=rows.slice(start,start+size);$('userCount').innerText=total===state.users.length?(total+' 个用户'):('筛选 '+total+' / '+state.users.length+' 人');if(!slice.length){$('userRows').innerHTML='<tr><td colspan="8" class="empty">没有匹配用户</td></tr>'}else{$('userRows').innerHTML=slice.map(function(u){var active=u.status==='active';var risk=u.risk_level||'balanced';var riskClass=risk==='conservative'?'risk-low':(risk==='aggressive'?'risk-high':'risk-mid');var mode=esc(modeLabel(u.mode));var key=u.llm_has_key?'<div class="user-sub">API Key 已配置</div>':'';return '<tr><td><div class="user-cell"><span class="uav">'+avatarEmoji(u.avatar)+'</span><div><div class="who">'+esc(u.nickname||u.username)+'</div><div class="code">@'+esc(u.username)+' · #'+u.id+'</div></div></div></td><td><span class="pill '+(active?'ok':'off')+'">'+(active?'正常':'禁用')+'</span></td><td><span class="pill '+riskClass+'">'+esc(riskLabel(risk))+'</span></td><td>'+mode+key+'</td><td class="mono">¥'+fmt(u.equity,0)+'</td><td><div class="mono">¥'+fmt(u.cash,0)+'</div><div class="user-sub">'+(u.positions||0)+' 个持仓</div></td><td class="mono">'+esc(fmtTime(u.last_login_at))+'</td><td><div class="row-actions"><button class="btn mini" onclick="openUser('+u.id+')">编辑</button><button class="btn mini '+(active?'danger':'')+'" onclick="userAction('+u.id+',\''+(active?'disable':'enable')+'\')">'+(active?'禁用':'启用')+'</button></div></td></tr>'}).join('')}$('userPager').innerHTML='<span>第 '+page+' / '+pages+' 页</span><button class="btn mini" onclick="userPage(-1)" '+(page<=1?'disabled':'')+'>上一页</button><button class="btn mini" onclick="userPage(1)" '+(page>=pages?'disabled':'')+'>下一页</button>'}
async function userAction(id,action){var u=(state.users||[]).find(function(x){return x.id===id});var label=action==='reset'?'重置该用户全部业务数据':(action==='disable'?'禁用该用户':'启用该用户');if(!confirm(label+'？操作立即生效。'))return;try{await api('/api/admin/users',{method:'POST',body:{user_id:id,action:action}});toast('操作完成');await loadUsers()}catch(e){toast(e.message,true)}}
function fillDrawerHeader(u){if(!u)return;$('drawerName').innerText=u.nickname||u.username;$('drawerSub').innerText='@'+u.username+' · #'+u.id;$('drawerHeroName').innerText=u.nickname||u.username;$('drawerHeroMeta').innerText='@'+u.username+' · 注册 '+fmtDay(u.created_at)+' · '+(u.status==='active'?'正常':'禁用');$('drawerAvatar').innerText=avatarEmoji(u.avatar);$('dsEquity').innerText='¥'+fmt(u.equity,0);$('dsCash').innerText='¥'+fmt(u.cash,0);$('dsPositions').innerText=(u.positions||0);var active=u.status==='active';$('statusBtn').innerText=active?'禁用账号':'启用账号';$('statusBtn').className='btn '+(active?'danger':'primary');$('statusHint').innerText=active?'禁用后该用户无法登录，自动交易会停止。':'启用后该用户可恢复登录，自动交易需用户重新开启。'}
function fillDrawerForm(u){if(!u)return;$('editUsername').value=u.username||'';$('editNickname').value=u.nickname||'';$('editRisk').value=u.risk_level||'balanced';pickEditAvatarRaw(u.avatar||'a1');$('editMsg').innerText='';$('editPassword').value='';$('editPassword').type='password';$('passToggleBtn').innerText='显示'}
function pickEditAvatarRaw(a){state.editAvatar=a;document.querySelectorAll('#editAvatars .avatar-choice').forEach(function(el){el.classList.toggle('on',el.dataset.a===a)})}
function pickEditAvatar(a,el){pickEditAvatarRaw(a)}
function openUser(id){var u=(state.users||[]).find(function(x){return x.id===id});if(!u)return;state.editing=u;state.detail=null;fillDrawerHeader(u);fillDrawerForm(u);$('dsEquity').innerText='¥'+fmt(u.equity,0);$('drawerPositions').innerHTML='<div class="hint">加载持仓…</div>';$('drawerTrades').innerHTML='<div class="hint">加载最近交易…</div>';$('drawerLLM').innerText='加载 AI 配置…';$('userOverlay').classList.add('on');$('userDrawer').classList.add('on');$('userDrawer').setAttribute('aria-hidden','false');document.body.style.overflow='hidden';api('/api/admin/users?id='+id).then(function(d){if(!state.editing||state.editing.id!==id)return;state.detail=d;renderDrawerDetail(d)}).catch(function(e){$('drawerPositions').innerHTML='<div class="hint">'+esc(e.message)+'</div>'})}
function closeUserDrawer(){state.editing=null;state.detail=null;$('userOverlay').classList.remove('on');$('userDrawer').classList.remove('on');$('userDrawer').setAttribute('aria-hidden','true');document.body.style.overflow=''}
function renderDrawerDetail(d){if(!d)return;if(d.account){$('dsEquity').innerText='¥'+fmt(d.account.total_assets,0);$('dsCash').innerText='¥'+fmt(d.account.cash,0);$('dsPositions').innerText=(d.account.positions||0)}if(d.llm){$('drawerLLM').innerText='AI 模式：'+modeLabel(d.llm.mode)+' · '+(d.llm.enabled?'已启用':'未启用')+' · '+(d.llm.has_key?'Key 已配置':'未配置 Key')+' · 日预算 $'+fmt(d.llm.daily_budget,2)}var ps=d.positions||[];$('drawerPositions').innerHTML=ps.length?ps.map(function(p){var color=Number(p.profit)>=0?'#ff9ba5':'#72e8c4';return '<div class="position-row"><div><b>'+esc(p.code)+' '+esc(p.name)+'</b><div class="user-sub">'+(p.shares||0)+' 股 · 成本 '+fmt(p.avg_cost,2)+'</div></div><div style="text-align:right"><div class="mono">¥'+fmt(p.market_value,2)+'</div><div class="user-sub" style="color:'+color+'">'+fmt(p.profit_pct,2)+'%</div></div></div>'}).join(''):'<div class="hint">暂无持仓</div>';var ts=d.recent_trades||[];$('drawerTrades').innerHTML=ts.length?ts.map(function(t){var buy=t.side==='buy';var side=buy?'买入':'卖出';return '<div class="trade-row"><div><span class="trade-side '+(buy?'buy':'sell')+'">'+side+'</span><b>'+esc(t.code)+' '+esc(t.name)+'</b><div class="user-sub">'+(t.shares||0)+' 股 @ '+fmt(t.price,2)+' · '+esc(fmtTime(t.time))+'</div></div><div class="mono">¥'+fmt(t.amount,0)+'</div></div>'}).join(''):'<div class="hint">暂无交易记录</div>'}
async function saveUser(){var u=state.editing;if(!u)return;var username=$('editUsername').value.trim(),nickname=$('editNickname').value.trim();if(!username){setMsg('editMsg','请输入用户名',true);return}var b=$('saveUserBtn');b.disabled=true;b.innerText='保存中…';try{var changed=username.toLowerCase()!==String(u.username||'').toLowerCase();await api('/api/admin/users',{method:'POST',body:{action:'update',user_id:u.id,username:username,nickname:nickname,avatar:state.editAvatar,risk_level:$('editRisk').value}});setMsg('editMsg','账号资料已保存',false);toast(changed?'资料已保存，用户名变更后该用户需重新登录':'账号资料已保存');await loadUsers();var fresh=state.users.find(function(x){return x.id===u.id});if(fresh){state.editing=fresh;fillDrawerHeader(fresh);fillDrawerForm(fresh);setMsg('editMsg','账号资料已保存',false)}}catch(e){setMsg('editMsg',e.message,true);toast(e.message,true)}finally{b.disabled=false;b.innerText='保存账号资料'}}
function genPassword(){var chars='ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789',a=new Uint32Array(12),s='';if(window.crypto&&window.crypto.getRandomValues){crypto.getRandomValues(a)}else{for(var i=0;i<a.length;i++)a[i]=Math.floor(Math.random()*4294967295)}for(var j=0;j<a.length;j++)s+=chars[a[j]%chars.length];$('editPassword').value=s;$('editPassword').type='text';$('passToggleBtn').innerText='隐藏';toast('已生成随机密码，确认后重置')}
function togglePass(btn){var el=$('editPassword');var show=el.type==='password';el.type=show?'text':'password';if(btn)btn.innerText=show?'隐藏':'显示'}
async function resetUserPassword(){var u=state.editing;if(!u)return;var pass=$('editPassword').value.trim();if(pass.length<6){toast('密码至少 6 位',true);return}if(!confirm('重置 '+u.username+' 的密码？该用户所有会话将立即失效。'))return;try{await api('/api/admin/users',{method:'POST',body:{user_id:u.id,action:'password',password:pass}});$('editPassword').value='';$('editPassword').type='password';toast('密码已重置，用户会话已注销');await loadUsers()}catch(e){toast(e.message,true)}}
function toggleUserStatus(){if(state.editing)userAction(state.editing.id,state.editing.status==='active'?'disable':'enable')}
async function resetUserData(){var u=state.editing;if(!u)return;if(!confirm('确认重置 '+u.username+' 的全部业务数据？持仓、交易和账本将被清空，账号保留。'))return;try{await api('/api/admin/users',{method:'POST',body:{user_id:u.id,action:'reset'}});toast('业务数据已重置');closeUserDrawer();await loadUsers()}catch(e){toast(e.message,true)}}
document.addEventListener('keydown',function(e){if(e.key==='Escape')closeUserDrawer()});
async function loadAudit(){try{var rows=await api('/api/admin/audit');if(!rows||!rows.length){$('auditList').innerHTML='<div class="empty">暂无记录</div>';return}$('auditList').innerHTML=rows.slice(0,12).map(function(a){var t=(a.created_at||'').replace('T',' ').slice(0,19);return '<div class="audit-item"><time>'+esc(t)+'</time><div><b>'+esc(a.action||'')+'</b> · '+esc(a.detail||'')+' <span class="code">'+esc(a.user||'')+'</span></div></div>'}).join('')}catch(e){$('auditList').innerHTML='<div class="empty">'+esc(e.message)+'</div>'}}
async function loadStatus(){if($('sysChecks'))sysLoadOverview()}
function stepNumber(id,delta){var el=$(id);if(!el)return;var step=parseFloat(el.step)||1,txt=String(step),dec=txt.indexOf('.')>=0?txt.split('.')[1].length:0,v=parseFloat(el.value);if(isNaN(v))v=parseFloat(el.min)||0;var min=parseFloat(el.min),max=parseFloat(el.max);v=v+delta*step;v=Math.round(v*Math.pow(10,dec))/Math.pow(10,dec);if(!isNaN(min))v=Math.max(min,v);if(!isNaN(max))v=Math.min(max,v);el.value=v;el.dispatchEvent(new Event('input',{bubbles:true}))}
async function loadConfig(){if($('sysCfgForm'))sysCfgLoad()}
async function runSettle(){if(!confirm('确认结算今日榜单？'))return;var b=$('settleBtn');b.disabled=true;b.innerText='结算中…';setMsg('settleMsg','正在结算…',false);try{var r=await api('/api/admin/settle',{method:'POST'});setMsg('settleMsg','结算完成：'+(r.settled==null?'--':r.settled)+' 人',false);toast('结算完成');await loadStats()}catch(e){setMsg('settleMsg',e.message,true)}finally{b.disabled=false;b.innerText='立即结算今日榜单'}}
async function runSync(){if(!confirm('确认同步行情、交易日历与公司行为？'))return;var b=$('syncBtn');b.disabled=true;b.innerText='同步中…';setMsg('syncMsg','同步进行中，可能需要较长时间…',false);try{var r=await api('/api/admin/sync',{method:'POST'});setMsg('syncMsg',r.pending?'同步仍在后台进行':('完成：'+r.codes+' 支 / '+r.bars+' 根 / 公司行为 '+r.actions),false);toast('同步完成')}catch(e){setMsg('syncMsg',e.message,true)}finally{b.disabled=false;b.innerText='开始同步'}}
async function makeBackup(){var b=$('backupBtn');b.disabled=true;b.innerText='生成中…';setMsg('backupMsg','正在打包…',false);try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败 HTTP '+resp.status);var blob=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.file;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000);setMsg('backupMsg','已生成：'+r.file,false);toast('备份已下载')}catch(e){setMsg('backupMsg',e.message,true);toast(e.message,true)}finally{b.disabled=false;b.innerText='生成并下载备份'}}
/* ===== v4.6 管理端二级工作台 ===== */
var V46_TABS={
 overview:[{id:'legacy',label:'运营总览'},{id:'alerts',label:'告警中心'},{id:'jobs',label:'任务流水'},{id:'quality',label:'数据体检'}],
 users:[{id:'legacy',label:'用户列表'},{id:'serverlist',label:'服务端列表'},{id:'user360',label:'用户 360'},{id:'logins',label:'登录安全'}],
 market:[{id:'cockpit',label:'市场驾驶舱'},{id:'all',label:'全市场浏览'},{id:'sectors',label:'板块透视'},{id:'stocks',label:'股票池治理'},{id:'quality',label:'数据质量'},{id:'rules',label:'口径与任务'}],
 sources:[{id:'legacy',label:'来源总览'},{id:'manage',label:'来源管理'},{id:'quotes',label:'行情与基础数据'},{id:'entitlements',label:'用户授权与配额'},{id:'runs',label:'同步任务'},{id:'news',label:'资讯与检索'},{id:'ai',label:'AI 与通知'},{id:'quality',label:'质量与配置'}],
 trading:[{id:'legacy',label:'交易总览'},{id:'recon',label:'对账与异常'},{id:'orders',label:'挂单队列'},{id:'link',label:'成交链路'}],
 ai:[{id:'legacy',label:'AI 总览'},{id:'failure',label:'失败与回退'},{id:'runs',label:'运行流水'},{id:'decisions',label:'决策审计'},{id:'effect',label:'决策效果'}],
 rankings:[{id:'legacy',label:'榜单总览'},{id:'review',label:'异常复核'},{id:'settles',label:'结算记录'}],
 operations:[{id:'legacy',label:'结算与同步'},{id:'jobs',label:'任务中心'},{id:'backups',label:'备份管理'},{id:'notify',label:'通知测试'}],
 audit:[{id:'legacy',label:'审计总览'},{id:'auditv2',label:'审计检索'},{id:'logs',label:'系统日志'}],
 system:[{id:'legacy',label:'运行总览'},{id:'config',label:'配置中心'},{id:'versions',label:'配置版本'},{id:'diagnostics',label:'诊断与维护'},{id:'alerts',label:'告警处置'},{id:'security',label:'安全与会话'}]
};
var v46State={user:null,auditPage:1,logsPage:1,rankDate:'',auditRows:[],marketToken:0,poolLoadToken:0,poolCandToken:0,poolItems:[],poolData:null,poolCandidate:null};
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
function v46Tab(v,id,btn){
 var view=$('view-'+v);if(!view)return;
 if(!btn)btn=view.querySelector('.v46-tab[data-tab="'+id+'"]');
 view.querySelectorAll('.v46-tab').forEach(function(b){b.classList.toggle('on',b===btn)});
 v46SetUrl(v,id);
 var legacy=view.querySelector('.v46-legacy'),panel=$('v46panel-'+v);
 if(!legacy||!panel)return;
 if(id==='legacy'){legacy.style.display='block';panel.classList.remove('on');panel.innerHTML='';if(v==='system')sysLoadOverview();if(v==='sources')srcLoadOverview();return}
 legacy.style.display='none';panel.classList.add('on');panel.innerHTML='<div class="v46-empty">加载中…</div>';
 var fn={overview:{alerts:v46AlertsPanel,jobs:v46JobsPanel,quality:v46QualityPanel},users:{serverlist:v46UserListPanel,user360:v46User360Panel,logins:v46LoginPanel},market:{cockpit:v46MarketCockpit,all:v46MarketAll,sectors:v46MarketSectors,quality:v46MarketQuality,stocks:v46MarketStocks,rules:v46MarketRules},sources:{manage:srcManagePanel,quotes:srcQuotesPanel,entitlements:srcEntitlementsPanel,runs:srcRunsPanel,news:srcNewsPanel,ai:srcAIPanel,quality:srcQualityPanel},trading:{recon:v46ReconPanel,orders:v46OrdersPanel,link:v46LinkPanel},ai:{failure:v46AIFailure,runs:v46AIRuns,decisions:v46AIDecisions,effect:v46AIEffect},rankings:{review:v46RankReview,settles:v46RankSettles},operations:{jobs:v46JobsPanel,backups:v46Backups,notify:v46Notify},audit:{auditv2:v46AuditPanel,logs:v46LogsPanel},system:{config:v46SystemConfig,versions:v46Versions,diagnostics:v46SystemDiagnostics,alerts:v46AlertsPanel,security:v46SystemSecurity}}[v]||{};
 if(fn[id])fn[id](panel);else panel.innerHTML='<div class="v46-empty">该模块暂无数据</div>';
}
function v46Kpi(k,v,cls){return '<div class="v46-kpi"><span>'+esc(k)+'</span><b class="'+(cls||'')+'">'+esc(v==null?'--':v)+'</b></div>'}
function v46Section(title,body,extra){return '<div class="v46-section"><h3><span>'+esc(title)+'</span><span class="hint">'+(extra||'')+'</span></h3>'+body+'</div>'}
function v46Clip(s,n){s=String(s==null?'':s);if(!n||n<8)n=60;var units=0,out='';for(var i=0;i<s.length;i++){var w=s.charCodeAt(i)>255?2:1;if(units+w>n)return out+'...';out+=s[i];units+=w}return s}
function v46Table(headers,rows,rowFn){
 var h='<div class="table-wrap"><table class="v46table"><thead><tr>'+headers.map(function(x){return '<th>'+esc(x)+'</th>'}).join('')+'</tr></thead><tbody>';
 if(!rows||!rows.length)h+='<tr><td colspan="'+headers.length+'" class="v46-empty">暂无数据</td></tr>';
 else h+=rows.map(rowFn).join('');
 return h+'</tbody></table></div>';
}
function v46Badge(text,cls){return '<span class="v46-badge '+(cls||'')+'">'+esc(text||'--')+'</span>'}
function v46StatusBadge(s){var m={success:'ok',running:'warn',queued:'',pending:'',failed:'danger',open:'danger',resolved:'ok',reviewed:'ok',approved:'ok',rejected:'danger'};return v46Badge(s,m[s]||'')}
function v46Load(path){return api(path)}
function v46Error(panel,e){panel.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message||e)+'</div>'}
async function v46AlertsPanel(panel){
 try{var d=await api('/api/admin/v46/alerts?all=1');var rows=d.items||[];var open=rows.filter(function(x){return x.status==='open'}).length;
  var body='<div class="v46-toolbar"><span class="hint">未关闭 '+open+' 条 / 全部 '+rows.length+' 条</span><button class="btn mini" onclick="v46CreateAlert()">手工登记告警</button></div>';
  body+=rows.length?rows.map(function(x){return '<div class="v46-note"><span class="v46-badge '+(x.level==='danger'?'danger':(x.level==='warn'?'warn':'ok'))+'">'+esc(x.level||'info')+'</span><div style="flex:1"><b>'+esc(x.title)+'</b><div class="meta">'+esc(x.category||'')+' · '+esc(fmtTime(x.created_at))+' · '+esc(x.status==='open'?'未关闭':'已关闭')+'</div><div style="color:#9fb6cd;margin-top:4px">'+esc(x.detail||'')+'</div>'+(x.status==='open'?'<button class="btn mini" style="margin-top:6px" onclick="v46ResolveAlert('+x.id+')">关闭告警</button><button class="btn mini" style="margin-top:6px" onclick="v46NotifyAlert('+x.id+')">重发通知</button>':'<div class="meta">处置：'+esc(x.resolve_note||'--')+' · '+esc(x.resolved_by||'')+'</div>')+'</div></div>'}).join(''):'<div class="v46-empty">暂无告警</div>';
  panel.innerHTML=body;
 }catch(e){v46Error(panel,e)}
}
async function v46ResolveAlert(id){var note=prompt('关闭原因（可留空）','已处理');if(note===null)return;try{await api('/api/admin/v46/alert',{method:'POST',body:{action:'resolve',id:id,note:note}});toast('告警已关闭');v46Tab(v46View(),'alerts',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46NotifyAlert(id){if(!confirm('按当前通知配置重发这条告警？'))return;try{var r=await api('/api/admin/v46/alert',{method:'POST',body:{action:'notify',id:id}});var ok=r.delivered||0;toast('已重发，成功通道 '+ok);v46Tab(v46View(),'alerts',document.querySelector('#v46tabs-'+v46View()+' .v46-tab[data-tab=alerts]'))}catch(e){toast(e.message,true)}}
async function v46CreateAlert(){var title=prompt('告警标题');if(!title)return;var detail=prompt('告警详情','')||'';try{await api('/api/admin/v46/alert',{method:'POST',body:{action:'create',level:'warn',category:'manual',title:title,detail:detail}});toast('已登记');v46Tab(v46View(),'alerts',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
function v46DailyReport(){window.open('/api/admin/v46/daily-report?format=md','_blank')}
async function v46JobsPanel(panel){
 try{var d=await api('/api/admin/v46/jobs');var rows=d.items||[];
  panel.innerHTML=v46Table(['ID','类型','状态','进度','消息','创建人','开始','结束'],rows,function(x){return '<tr><td class="mono">#'+x.id+'</td><td>'+esc(x.type)+'</td><td>'+v46StatusBadge(x.status)+'</td><td class="mono">'+(x.progress||0)+'/'+(x.total||0)+'</td><td>'+esc(x.message||'--')+'</td><td>'+esc(x.created_by||'--')+'</td><td class="mono">'+esc(fmtTime(x.started_at))+'</td><td class="mono">'+esc(fmtTime(x.finished_at))+'</td></tr>'});
 }catch(e){v46Error(panel,e)}
}
async function v46QualityPanel(panel){
 try{var d=await api('/api/admin/ops/dashboard');var al=await api('/api/admin/v46/alerts?all=1');var alerts=d.alerts||[];var open=(al.items||[]).filter(function(x){return x.status==='open'}).length;
  panel.innerHTML='<div class="v46-toolbar"><button class="btn mini" onclick="v46DailyReport()">导出运营日报</button><span class="hint">数字与概览同源</span></div>'+'<div class="v46-kpis">'+v46Kpi('会员',d.members)+v46Kpi('总资产','¥'+fmt(d.equity,0))+v46Kpi('今日成交',d.today_trades)+v46Kpi('今日决策',d.today_decisions)+v46Kpi('未关闭告警',open,open?'warn':'ok')+'</div>'+v46Section('系统体检',alerts.length?alerts.map(function(a){return '<div class="v46-note"><span class="v46-badge '+(a.level==='danger'?'danger':'warn')+'">'+esc(a.level||'info')+'</span><div><b>'+esc(a.title)+'</b><div class="meta">'+esc(a.detail||'')+'</div></div></div>'}).join(''):'<div class="v46-empty">未发现异常</div>');
 }catch(e){v46Error(panel,e)}
}
async function v46UserListPanel(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input search" id="v46UserQ" placeholder="用户名 / 昵称 / ID"><select class="input" id="v46UserStatus"><option value="">全部状态</option><option value="active">正常</option><option value="disabled">禁用</option></select><select class="input" id="v46UserMode"><option value="">全部模式</option><option value="manual">手动</option><option value="advise">AI 建议</option><option value="auto">自主</option></select><select class="input" id="v46UserSort"><option value="id">ID</option><option value="equity">资产</option><option value="last_login_at">最近登录</option><option value="created_at">注册时间</option></select><button class="btn primary" onclick="v46LoadServerUsers(1)">查询</button><button class="btn" onclick="v46Export(\'users\')">导出 CSV</button></div><div id="v46UserListBox"><div class="v46-empty">加载中…</div></div>';
 v46LoadServerUsers(1);
}
async function v46LoadServerUsers(page){
 var q=($('v46UserQ')||{}).value||'',st=($('v46UserStatus')||{}).value||'',mode=($('v46UserMode')||{}).value||'',sort=($('v46UserSort')||{}).value||'id';
 try{var d=await api('/api/admin/v46/users?page='+page+'&page_size=20&q='+encodeURIComponent(q)+'&status='+encodeURIComponent(st)+'&mode='+encodeURIComponent(mode)+'&sort='+encodeURIComponent(sort));var pages=Math.max(1,Math.ceil((d.total||0)/20));var s=d.summary||{};
  $('v46UserListBox').innerHTML='<div class="v46-kpis">'+v46Kpi('会员',s.members)+v46Kpi('正常',s.active,'ok')+v46Kpi('禁用',s.disabled,s.disabled?'warn':'ok')+v46Kpi('总资产','¥'+fmt(s.equity,0))+'</div>'+v46Table(['ID','用户','状态','模式','资产','现金','持仓','今日决策','今日成交','最近登录','操作'],d.items||[],function(u){return '<tr><td class="mono">#'+u.id+'</td><td>'+esc(u.nickname||u.username)+'<div class="code">@'+esc(u.username)+'</div></td><td>'+v46Badge(u.status==='active'?'正常':'禁用',u.status==='active'?'ok':'danger')+'</td><td>'+esc(modeLabel(u.mode))+'</td><td class="mono">¥'+fmt(u.equity,0)+'</td><td class="mono">¥'+fmt(u.cash,0)+'</td><td class="mono">'+(u.positions||0)+'</td><td class="mono">'+(u.today_decisions||0)+'</td><td class="mono">'+(u.today_trades||0)+'</td><td class="mono">'+esc(fmtTime(u.last_login_at))+'</td><td><button class="btn mini" onclick="v46QuickUser('+u.id+')">360</button></td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+(d.total||0)+' 人 · 第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadServerUsers('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadServerUsers('+(page+1)+')">下一页</button></div>';
 }catch(e){$('v46UserListBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function v46QuickUser(id){v46State.pendingUser=id;var b=document.querySelector('#v46tabs-users .v46-tab[data-tab=user360]');if(b)v46Tab('users','user360',b);setTimeout(function(){var sel=$('v46UserSelect');if(sel){if(!Array.prototype.some.call(sel.options,function(o){return o.value===String(id)})){var o=document.createElement('option');o.value=String(id);o.text='#'+id;sel.appendChild(o)}sel.value=String(id);v46LoadUser360()}},80)}
async function v46User360Panel(panel){
 var users=(state.users||[]).filter(function(u){return u&&u.id});
 if(!users.length){try{var d=await api('/api/admin/v46/users?page_size=200');users=d.items||[];state.users=users}catch(e){}}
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
 var u=d.user||{},a=d.account||{};var box=$('v46UserBox');if(!box)return;
 var h='<div class="v46-kpis">'+v46Kpi('现金','¥'+fmt(a.cash,0))+v46Kpi('总资产','¥'+fmt(a.total_assets,0))+v46Kpi('持仓',a.position_count||0)+v46Kpi('累计投入','¥'+fmt(a.invested_capital,0))+v46Kpi('AI 模式',modeLabel(u.mode))+'</div>';
 h+='<div class="v46-toolbar"><button class="btn mini" onclick="v46UserAction('+u.id+',\'force_logout\')">强制下线</button><button class="btn mini warn" onclick="v46UserAction('+u.id+',\'pause_ai\')">暂停自动交易</button><button class="btn mini" onclick="v46UserAction('+u.id+',\'resume_ai\')">恢复自动交易</button><button class="btn mini" onclick="v46CashAdjust('+u.id+')">调整现金</button><button class="btn mini" onclick="v46Export(\'trades\')">导出成交</button></div>';
 h+=v46Section('账户与持仓',v46Table(['代码','名称','股数','成本','现价','市值','盈亏','盈亏%','止损'],d.positions||[],function(p){return '<tr><td class="mono">'+esc(p.code)+'</td><td>'+esc(p.name)+'</td><td class="mono">'+(p.shares||0)+'</td><td class="mono">'+fmt(p.avg_cost,2)+'</td><td class="mono">'+fmt(p.current_price,2)+'</td><td class="mono">¥'+fmt(p.market_value,0)+'</td><td class="mono">'+fmt(p.profit,2)+'</td><td class="mono">'+fmt(p.profit_pct,2)+'%</td><td>'+esc(p.stop_loss_triggered?'是':'否')+'</td></tr>'}));
 h+='<div class="v46-split">'+v46Section('挂单与冻结',v46Table(['ID','代码','方向','股数','限价','冻结现金','冻结股份','状态'],d.orders||[],function(o){return '<tr><td class="mono">#'+o.id+'</td><td class="mono">'+esc(o.code)+'</td><td>'+esc(sideLabel(o.side))+'</td><td class="mono">'+(o.shares||0)+'</td><td class="mono">'+fmt(o.limit_price,2)+'</td><td class="mono">'+fmt(o.frozen_cash,2)+'</td><td class="mono">'+(o.frozen_shares||0)+'</td><td>'+v46StatusBadge(o.status)+'</td></tr>'}))+v46Section('资金流水',v46Table(['时间','类型','金额','余额','原因'],d.flows||[],function(f){return '<tr><td class="mono">'+esc(fmtTime(f.created_at))+'</td><td>'+esc(flowTypeLabel(f.type))+'</td><td class="mono">'+fmt(f.amount,2)+'</td><td class="mono">'+fmt(f.balance,2)+'</td><td>'+esc(f.reason||'--')+'</td></tr>'}))+'</div>';
 h+=v46Section('成交链路',v46Table(['时间','代码','方向','股数','价格','金额','来源','订单','决策','原因'],d.trades||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.time))+'</td><td class="mono">'+esc(t.code)+'</td><td>'+esc(sideLabel(t.side))+'</td><td class="mono">'+(t.shares||0)+'</td><td class="mono">'+fmt(t.price,2)+'</td><td class="mono">¥'+fmt(t.amount,0)+'</td><td>'+v46Badge(t.source||'--')+'</td><td class="mono">'+(t.order_id||0)+'</td><td class="mono">'+(t.decision_id||0)+'</td><td>'+esc(t.reason||'--')+'</td></tr>'}));
 h+=v46Section('AI 决策',v46Table(['时间','代码','动作','股数','价格','模式','状态','执行','原因'],d.decisions||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td class="mono">'+esc(x.code)+'</td><td>'+esc(x.action)+'</td><td class="mono">'+(x.shares||0)+'</td><td class="mono">'+fmt(x.price,2)+'</td><td>'+esc(modeLabel(x.mode))+'</td><td>'+v46StatusBadge(x.status)+'</td><td>'+esc(x.executed?'是':'否')+'</td><td>'+esc((x.reason||'--').slice(0,80))+'</td></tr>'}));
 h+='<div class="v46-split">'+v46Section('AI 轨迹',v46Table(['时间','模型','模式','轮次','回退','摘要'],d.traces||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.created_at))+'</td><td>'+esc(t.model||'--')+'</td><td>'+esc(modeLabel(t.mode))+'</td><td class="mono">'+(t.rounds||0)+'</td><td class="mono clip" title="'+esc(t.fallback||'--')+'">'+esc(v46Clip(t.fallback||'--',60))+'</td><td title="'+esc(t.summary||'--')+'">'+esc(v46Clip(t.summary||'--',60))+'</td></tr>'}))+v46Section('登录记录',v46Table(['时间','结果','IP','原因'],d.logins||[],function(l){return '<tr><td class="mono">'+esc(fmtTime(l.created_at))+'</td><td>'+v46Badge(l.success?'成功':'失败',l.success?'ok':'danger')+'</td><td class="mono">'+esc(l.ip||'--')+'</td><td>'+esc(l.reason||'--')+'</td></tr>'}))+'</div>';
 h+=v46Section('管理备注与审计',(d.notes||[]).map(function(n){return '<div class="v46-note"><div style="flex:1"><b>'+esc(n.kind)+'</b> '+esc(n.content)+'<div class="meta">'+esc(n.created_by||'')+' · '+esc(fmtTime(n.created_at))+'</div></div><button class="btn mini danger" onclick="v46DeleteNote('+n.id+','+u.id+')">删除</button></div>'}).join('')+'<div class="v46-form"><div class="field grow"><label>新增备注</label><textarea class="input" id="v46NoteText" placeholder="记录风险、沟通、处置依据"></textarea></div><button class="btn primary" onclick="v46AddNote('+u.id+')">保存备注</button></div>'+v46Table(['时间','动作','等级','结果','详情'],d.audit||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td>'+esc(x.action||'--')+'</td><td>'+esc(x.severity||'--')+'</td><td>'+esc(x.result||'--')+'</td><td>'+esc((x.detail||'--').slice(0,100))+'</td></tr>'}));
 box.innerHTML=h;
}
async function v46AddNote(id){var t=$('v46NoteText');if(!t||!t.value.trim())return toast('备注不能为空',true);try{await api('/api/admin/v46/note',{method:'POST',body:{action:'add',user_id:id,kind:'note',content:t.value.trim()}});toast('备注已保存');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46DeleteNote(noteId,uid){if(!confirm('删除该备注？'))return;try{await api('/api/admin/v46/note',{method:'POST',body:{action:'delete',note_id:noteId,user_id:uid}});toast('已删除');v46LoadUser360()}catch(e){toast(e.message,true)}}
async function v46UserAction(id,action){if(!confirm('确认执行该操作？'))return;try{await api('/api/admin/v46/user-action',{method:'POST',body:{action:action,user_id:id}});toast('操作完成');v46LoadUser360()}catch(e){toast(e.message,true)}}
function v46CashAdjust(id){var v=prompt('调整金额（正数入金 / 负数出金，单位元）','0');if(v===null)return;var amt=parseFloat(v);if(!amt)return toast('金额不能为 0',true);var reason=prompt('调整原因（必填，写入资金流水与审计）','手工对账');if(!reason||!reason.trim())return toast('必须填写原因',true);api('/api/admin/v46/cash-adjust',{method:'POST',body:{user_id:id,amount:amt,reason:reason.trim()}}).then(function(){toast('资金已调整');v46LoadUser360()}).catch(function(e){toast(e.message,true)})}
async function v46LoginPanel(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input search" id="v46LoginQ" placeholder="用户名 / IP / 原因"><select class="input" id="v46LoginStatus"><option value="">全部结果</option><option value="success">成功</option><option value="failed">失败</option></select><button class="btn primary" onclick="v46LoadLogins(1)">查询</button></div><div id="v46LoginBox"><div class="v46-empty">加载中…</div></div>';
 v46LoadLogins(1);
}
async function v46LoadLogins(page){
 var q=($('v46LoginQ')||{}).value||'',st=($('v46LoginStatus')||{}).value||'';
 try{var d=await api('/api/admin/v46/logins?page='+page+'&page_size=50&q='+encodeURIComponent(q)+'&status='+encodeURIComponent(st));var pages=Math.max(1,Math.ceil((d.total||0)/50));
  $('v46LoginBox').innerHTML='<div class="v46-kpis">'+v46Kpi('记录总数',d.total)+v46Kpi('24h 失败',d.failed_24h,d.failed_24h?'danger':'ok')+'</div>'+v46Table(['时间','用户','结果','IP','原因','UA'],d.items||[],function(l){return '<tr><td class="mono">'+esc(fmtTime(l.created_at))+'</td><td>'+esc(l.username||('#'+(l.user_id||0)))+'</td><td>'+v46Badge(l.success?'成功':'失败',l.success?'ok':'danger')+'</td><td class="mono">'+esc(l.ip||'--')+'</td><td>'+esc(l.reason||'--')+'</td><td style="max-width:260px;overflow:hidden;text-overflow:ellipsis">'+esc(l.user_agent||'--')+'</td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadLogins('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadLogins('+(page+1)+')">下一页</button></div>';
 }catch(e){$('v46LoginBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function mktAdminPct(v){if(v==null||isNaN(v))return '--';var n=Number(v);return '<span class="'+(n>0?'mkt-up':(n<0?'mkt-down':'mkt-flat'))+'">'+(n>0?'+':'')+fmt(n,2)+'%</span>'}
function mktAdminAmount(v){if(v==null||isNaN(v))return '--';return fmt(Number(v)/1e8,1)+' 亿'}
function mktAdminSource(s){var m={'eastmoney-market':'东方财富','sina-market':'新浪备用'};return m[s]||(s||'--')}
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
  var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46MarketCockpit($(\'v46panel-market\'))">刷新驾驶舱</button><button class="btn mini" onclick="v46Tab(\'market\',\'all\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=all]\'))">全市场浏览</button><button class="btn mini" onclick="v46Tab(\'market\',\'stocks\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=stocks]\'))">股票池治理</button><button class="btn mini" onclick="v46Tab(\'market\',\'quality\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=quality]\'))">数据质量</button><span class="hint">同屏指标来自同一快照 · 源延迟 '+esc(m.latency_ms==null?'--':m.latency_ms+'ms')+'</span></div>';
  h+=mktAdminStatusCards(m);
  h+=v46Section('宽基指数',(o.indexes||[]).length?'<div class="mkt-admin-index-grid">'+(o.indexes||[]).map(function(q){return '<div class="mkt-admin-index"><div class="nm"><span>'+esc(q.name)+'</span>'+mktAdminPct(q.pct)+'</div><div class="px">'+esc(fmt(q.price,2))+'</div><div class="sub"><span>涨跌 '+esc((q.change>0?'+':'')+fmt(q.change,2))+'</span><span>额 '+esc(mktAdminAmount(q.amount))+'</span></div></div>'}).join('')+'</div>':'<div class="v46-empty">指数暂不可用</div>');
  h+='<div class="v46-kpis mkt-admin-kpis">'+v46Kpi('上涨家数',fmt(b.up,0),'up')+v46Kpi('下跌家数',fmt(b.down,0),'down')+v46Kpi('涨停',fmt(b.limit_up,0),'danger')+v46Kpi('跌停',fmt(b.limit_down,0),'ok')+v46Kpi('炸板',fmt(b.broken,0),b.broken?'warn':'ok')+v46Kpi('封板率',fmt(b.seal_rate,1)+'%','ok')+v46Kpi('两市成交额',mktAdminAmount(l.amount))+v46Kpi('市场温度',fmt(t.score,0),Number(t.score)>=60?'danger':(Number(t.score)<=40?'warn':'ok'))+'</div>';
  var noPrev=!(Number(l.prev_amount)>0);
  h+=v46Section('市场宽度与量能','<div class="v46-kpis mkt-admin-kpis">'+v46Kpi('涨跌比',fmt(b.ratio,2))+v46Kpi('中位涨幅',(b.median_pct>0?'+':'')+fmt(b.median_pct,2)+'%')+v46Kpi('量能比',noPrev?'--':((l.ratio>0?'+':'')+fmt(l.ratio,1)+'%'),noPrev?'':'warn')+v46Kpi('昨日成交额',noPrev?'--':mktAdminAmount(l.prev_amount))+'</div><div class="hint">温度 '+esc(t.label||'--')+' · 涨跌停含 ST，排除停牌与新股首日；成交额单位换算为亿元</div>');
  var ind=(d.sectors&&d.sectors.industry)||[],con=(d.sectors&&d.sectors.concept)||[];
  h+=v46Section('行业热力（前 8）',ind.length?v46Table(['板块','涨跌幅','成交额','涨/跌','领涨'],ind,function(x){return '<tr><td>'+esc(x.name)+'</td><td>'+mktAdminPct(x.pct)+'</td><td class="mono">'+esc(mktAdminAmount(x.amount))+'</td><td class="mono">'+esc((x.up||x.down)?(String(x.up||0)+' / '+String(x.down||0)):'--')+'</td><td>'+esc(x.leader||'--')+' '+((Number(x.leader_pct)>0&&Number(x.leader_pct)>=Number(x.pct))?mktAdminPct(x.leader_pct):'<span class="muted">--</span>')+'</td></tr>'}):'<div class="v46-empty">板块数据暂不可用</div>','概念前 6：'+(con||[]).slice(0,6).map(function(x){return esc(x.name)+' '+(x.pct>0?'+':'')+fmt(x.pct,2)+'%'}).join(' · '));
  var ld=d.leaders||{};
  var leaderTable=function(rows){return v46Table(['代码','名称','现价','涨跌幅','成交额'],rows||[],function(s){return '<tr><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td class="mono">'+esc(fmt(s.price,2))+'</td><td>'+mktAdminPct(s.pct)+'</td><td class="mono">'+esc(mktAdminAmount(s.amount))+'</td></tr>'})};
  h+=v46Section('领涨 / 领跌 / 成交额','<div class="mkt-admin-split"><div>'+leaderTable(ld.gainers)+'</div><div>'+leaderTable(ld.losers)+'</div></div>'+v46Table(['代码','名称','现价','涨跌幅','成交额'],ld.amount||[],function(s){return '<tr><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td class="mono">'+esc(fmt(s.price,2))+'</td><td>'+mktAdminPct(s.pct)+'</td><td class="mono">'+esc(mktAdminAmount(s.amount))+'</td></tr>'}));
  h+=v46Section('核心股票池健康','<div class="v46-kpis">'+v46Kpi('池内标的',p.total)+v46Kpi('日线覆盖',fmt(p.coverage_pct,1)+'%',Number(p.coverage_pct)>=100?'ok':'warn')+v46Kpi('缺失',p.missing,p.missing?'danger':'ok')+v46Kpi('陈旧',p.stale,p.stale?'warn':'ok')+v46Kpi('最新交易日',p.latest_trade_day||'--')+'</div><div class="hint">核心池按交易日判定日线时效；全市场快照只用于展示与研究，不参与 AI 下单。</div>');
  if(token!==v46State.marketToken)return;
  panel.innerHTML=h;
 }catch(e){v46Error(panel,e)}
}
async function v46MarketAll(panel){
 panel.innerHTML='<div class="v46-toolbar mkt-admin-toolbar"><input class="input search" id="v46MktQ" placeholder="代码 / 名称 / 行业 / 概念" onkeydown="if(event.key===\'Enter\')v46MarketAllLoad(1)"><select class="input" id="v46MktTab"><option value="all">全市场成交额</option><option value="gainers">涨幅榜</option><option value="losers">跌幅榜</option><option value="amount">成交额榜</option><option value="turnover">换手率榜</option><option value="volratio">量比榜</option><option value="hot">热度榜</option></select><select class="input" id="v46MktBoard"><option value="">全部市场</option><option value="sh">沪市</option><option value="sz">深市</option><option value="main">主板</option><option value="gem">创业板</option><option value="star">科创板</option><option value="bse">北交所</option></select><label class="mkt-admin-check"><input class="ui-check" type="checkbox" id="v46MktExST" checked>排除 ST</label><label class="mkt-admin-check"><input class="ui-check" type="checkbox" id="v46MktExNew" checked>排除新股</label><label class="mkt-admin-check"><input class="ui-check" type="checkbox" id="v46MktExHalt" checked>排除停牌</label><select class="input" id="v46MktSize"><option value="50">50 条</option><option value="100">100 条</option><option value="200">200 条</option></select><button class="btn primary" onclick="v46MarketAllLoad(1)">查询</button><span id="v46MktChip"></span></div><div id="v46MktMeta" class="hint"></div><div id="v46MktBox"><div class="v46-empty">选择条件后查询</div></div>';
 v46MarketAllLoad(1);
}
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
  var body=v46Table(['排名','代码','名称','板块','现价','涨跌幅','成交额','换手','量比','行业'],rows,function(s){return '<tr><td class="mono">'+esc(s.rank)+'</td><td class="mono">'+esc(s.code)+'</td><td>'+esc(s.name||'--')+'</td><td>'+esc(boardLabel(s.board))+'</td><td class="mono">'+esc(fmt(s.price,2))+'</td><td>'+mktAdminPct(s.pct)+'</td><td class="mono">'+esc(mktAdminAmount(s.amount))+'</td><td class="mono">'+esc(fmt(s.turnover,2)+'%')+'</td><td class="mono">'+esc(fmt(s.volume_ratio,2))+'</td><td title="'+esc(s.industry||'')+'">'+esc(s.industry||'--')+'</td></tr>'});
  body+='<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+fmt(res.total||0,0)+' 只</span><button class="btn mini" '+(res.page<=1?'disabled':'')+' onclick="v46MarketAllLoad('+(res.page-1)+')">上一页</button><button class="btn mini" '+(res.page>=pages?'disabled':'')+' onclick="v46MarketAllLoad('+(res.page+1)+')">下一页</button></div>';
  $('v46MktBox').innerHTML=body;
 }catch(e){if(token===v46State.marketToken){var box=$('v46MktBox');if(box)box.innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
}
async function v46MarketSetSectorKind(kind){v46State.marketSectorKind=kind;v46MarketSectors($('v46panel-market'))}
async function v46MarketSectors(panel){
 var token=++v46State.marketToken;
 var kind=v46State.marketSectorKind||'industry';
 try{var d=await api('/api/admin/v46/market/sectors?type='+kind);var items=d.items||[];var m=d.meta||{};
  var h='<div class="v46-toolbar"><button class="btn '+(kind==='industry'?'primary':'')+'" onclick="v46MarketSetSectorKind(\'industry\')">行业板块</button><button class="btn '+(kind==='concept'?'primary':'')+'" onclick="v46MarketSetSectorKind(\'concept\')">概念板块</button><span class="hint">数据时间 '+esc(m.as_of||'--')+' · 新鲜度 '+esc(mktAdminFresh(m.freshness_sec))+' · 点击“筛选全市场”查看成分</span></div>';
  h+=v46Section(kind==='industry'?'行业板块':'概念板块',v46Table(['板块','涨跌幅','成交额','上涨/下跌','领涨','领涨幅度','操作'],items,function(x){return '<tr><td>'+esc(x.name)+'</td><td>'+mktAdminPct(x.pct)+'</td><td class="mono">'+esc(mktAdminAmount(x.amount))+'</td><td class="mono">'+esc((x.up||x.down)?(String(x.up||0)+' / '+String(x.down||0)):'--')+'</td><td>'+esc(x.leader||'--')+'</td><td>'+((Number(x.leader_pct)>0&&Number(x.leader_pct)>=Number(x.pct))?mktAdminPct(x.leader_pct):'<span class="muted">--</span>')+'</td><td><button class="btn mini" onclick="v46MarketFilterSector(\''+esc(x.name)+'\',\''+kind+'\',\''+esc(x.code||'')+'\')">筛选全市场</button></td></tr>'}),'共 '+fmt(items.length,0)+' 个板块');
  if(token!==v46State.marketToken)return;
  panel.innerHTML=h;
 }catch(e){v46Error(panel,e)}
}
function v46MarketFilterSector(name,type,code){v46State.marketSector={name:name,type:type,code:code||''};v46Tab('market','all',document.querySelector('#v46tabs-market .v46-tab[data-tab=all]'))}
async function v46MarketQuality(panel){
 var token=++v46State.marketToken;
 try{var d=await api('/api/admin/v46/market/quality');var u=d.universe||{};
  var src={};try{src=await api('/api/admin/v46/market/source-hits?days=7')}catch(e){}
  if(token!==v46State.marketToken)return;
  var sh=src.summary||{},tr=src.trend||[],alerts=src.alerts||[];
  var h=mktAdminStatusCards(u);
  h+='<div class="v46-toolbar"><button class="btn mini" onclick="v46MarketRefreshSnapshot()">刷新全市场快照</button><button class="btn mini" onclick="v46MarketQuality($(\'v46panel-market\'))">刷新页面</button><button class="btn mini" onclick="v46Tab(\'market\',\'stocks\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=stocks]\'))">股票池治理</button><span class="hint">快照抓取每次落事件；主源降级、失败自动写入市场告警。</span></div>';
  h+='<div class="v46-kpis">'+v46Kpi('核心池标的',d.total)+v46Kpi('日线覆盖',fmt(d.coverage_pct,1)+'%',Number(d.coverage_pct)>=100?'ok':'warn')+v46Kpi('缺失',d.missing,d.missing?'danger':'ok')+v46Kpi('陈旧',d.stale,d.stale?'warn':'ok')+v46Kpi('最新交易日',d.latest_trade_day||'--')+'</div>';
  h+=v46Section('质量异常','<div class="v46-kpis">'+v46Kpi('OHLC 非法',d.bad_ohlc,d.bad_ohlc?'danger':'ok')+v46Kpi('零成交量',d.zero_volume,d.zero_volume?'warn':'ok')+v46Kpi('交易日历',d.calendar_days)+v46Kpi('公司行为',d.corporate_actions)+v46Kpi('最新日线',d.latest_bar)+'</div><div class="v46-toolbar"><button class="btn mini" onclick="v46Export(\'stocks\')">导出股票池</button><button class="btn mini warn" onclick="v46RunSync()">触发全量同步</button><span class="hint">核心池按交易日判定陈旧；全市场快照按完整率/新鲜度判定。</span></div>');
  var trendBody='<div class="v46-kpis">'+v46Kpi('抓取次数',sh.attempts||0)+v46Kpi('主源命中率',Number(sh.attempts)>0?fmt(sh.primary_hit_rate,1)+'%':'--',Number(sh.primary_hit_rate)>=90?'ok':'warn')+v46Kpi('备源占比',Number(sh.attempts)>0?fmt(sh.fallback_rate,1)+'%':'--',Number(sh.fallback)>0?'warn':'ok')+v46Kpi('失败',sh.failed||0,Number(sh.failed)>0?'danger':'ok')+v46Kpi('平均延迟',Number(sh.attempts)>0?fmt(sh.avg_latency,0)+'ms':'--')+'</div>';
  if(Number(sh.attempts)>0){
   trendBody+='<div class="mkt-admin-trend">'+tr.map(function(x){var pct=Number(x.total)>0?Number(x.primary_hit_rate):0;var w=Math.max(0,Math.min(100,pct));return '<div class="mkt-admin-trend-row"><span>'+esc((x.date||'').slice(5))+'</span><div class="mkt-admin-trend-bar" title="'+esc(x.date+' 主源命中 '+fmt(pct,1)+'%')+'"><i style="width:'+w.toFixed(1)+'%"></i></div><b>'+(Number(x.total)>0?fmt(pct,1)+'%':'--')+'</b><span class="meta">主源 '+esc(x.primary_hits||0)+' · 备源 '+esc(x.fallback||0)+' · 失败 '+esc(x.failed||0)+'</span></div>'}).join('')+'</div>';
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
 try{var r=await api('/api/admin/v46/market/snapshot-refresh',{method:'POST'});toast('快照已刷新：'+mktAdminSource(r.source)+' · '+r.universe+'/'+r.expected+' · 延迟 '+r.latency_ms+'ms');v46MarketQuality($('v46panel-market'))}catch(e){toast(e.message,true)}
}
async function v46MarketRules(panel){
 var token=++v46State.marketToken;
 try{var d=await api('/api/admin/v46/market/rules');var jobs=(await api('/api/admin/v46/jobs')).items||[];
  var h='<div class="v46-kpis">'+v46Kpi('规则版本',d.rules_version)+v46Kpi('当前时段',mktAdminSession(d.session))+v46Kpi('指标条目',(d.rules||[]).length)+v46Kpi('刷新规则',(d.refresh||[]).length)+v46Kpi('更新时间',d.now)+'</div>';
  h+=v46Section('指标口径字典',v46Table(['指标','范围','公式','样本与排除','备注'],d.rules||[],function(x){return '<tr><td>'+esc(x.name)+'</td><td>'+esc(x.scope)+'</td><td class="mono">'+esc(x.formula)+'</td><td>'+esc(x.sample)+'</td><td>'+esc(x.note||'--')+'</td></tr>'}));
  h+=v46Section('刷新与降级矩阵',v46Table(['数据集','主源','备源','盘中','收盘后','缓存','降级'],d.refresh||[],function(x){return '<tr><td>'+esc(x.dataset)+'</td><td>'+esc(x.primary)+'</td><td>'+esc(x.fallback)+'</td><td>'+esc(x.trading)+'</td><td>'+esc(x.closed)+'</td><td>'+esc(x.ttl)+'</td><td>'+esc(x.degrade)+'</td></tr>'}));
  var marketJobs=(jobs||[]).filter(function(j){return /market|sync|行情|同步/i.test((j.type||'')+' '+(j.message||''))}).slice(0,8);
  h+=v46Section('最近同步任务','<div class="v46-toolbar"><button class="btn mini" onclick="v46RunSync()">触发全量同步</button><button class="btn mini" onclick="showView(\'sources\')">去数据与来源</button><span class="hint">来源注册、授权与自动健康检查在“数据与来源”维护</span></div>'+v46Table(['ID','类型','状态','进度','消息','开始','结束'],marketJobs,function(j){return '<tr><td class="mono">#'+esc(j.id)+'</td><td>'+esc(j.type||'--')+'</td><td>'+v46StatusBadge(j.status)+'</td><td class="mono">'+esc((j.progress||0)+'/'+(j.total||0))+'</td><td>'+esc(j.message||'--')+'</td><td class="mono">'+esc(fmtTime(j.started_at))+'</td><td class="mono">'+esc(fmtTime(j.finished_at))+'</td></tr>'}),'仅显示与市场/同步相关的最近 8 条');
  if(token!==v46State.marketToken)return;
  panel.innerHTML=h;
 }catch(e){v46Error(panel,e)}
}
async function v46MarketStocks(panel){
 panel.innerHTML='<div class="v46-toolbar mkt-admin-toolbar v46-pool-toolbar"><input class="input search" id="v46PoolQ" placeholder="代码 / 名称" onkeydown="if(event.key===\'Enter\')v46PoolLoad()"><select class="input" id="v46PoolHealth" onchange="v46PoolLoad()"><option value="">全部健康度</option><option value="ok">健康（≥90）</option><option value="warn">待改善（60–89）</option><option value="risk">风险（&lt;60）</option><option value="missing">日线缺失</option></select><select class="input" id="v46PoolRole" onchange="v46PoolFilter()"><option value="">全部角色</option><option value="core">核心</option><option value="watch">观察</option><option value="reserve">候补</option><option value="risk">风险</option></select><select class="input" id="v46PoolBoard" onchange="v46PoolFilter()"><option value="">全部板块</option><option value="main">主板</option><option value="gem">创业板</option><option value="star">科创板</option><option value="bse">北交所</option></select><button class="btn mini" onclick="v46PoolLoad()">刷新</button><button class="btn primary" onclick="v46PoolToggleAdd()">新增标的</button><span class="hint">入池前需通过快照校验；角色只影响运营优先级，不改变交易资格。</span></div>'+
 '<div id="v46PoolAdd" hidden>'+v46Section('新增核心池标的','<div class="v46-form"><div class="field"><label>代码</label><input class="input" id="v46PoolCode" placeholder="600519 / sh600519" oninput="v46PoolInvalidate()"></div><div class="field grow"><label>名称（快照自动填充）</label><input class="input" id="v46PoolName" readonly></div><div class="field"><label>板块</label><select class="input" id="v46PoolBoard2"><option value="main">主板</option><option value="gem">创业板</option><option value="star">科创板</option><option value="bse">北交所</option></select></div><div class="field"><label>涨跌停 %</label><input class="input" id="v46PoolLimit" type="number" step="1" min="1" max="100" value="10"></div><div class="field"><label>当前池数量</label><div id="v46PoolFormQty" class="v46-pool-chip">--</div></div><button class="btn" onclick="v46PoolValidate()">校验</button><button class="btn primary" id="v46PoolAddBtn" disabled onclick="v46PoolAdd()">确认添加</button></div><div id="v46PoolCandidate" class="hint">输入代码后校验，确认标的真实存在再添加。</div><div id="v46PoolChecks" class="v46-pool-checks"></div>','仅允许当前快照存在、非 ST、非停牌的有效标的')+'</div>'+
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
 var boardTxt='主板 '+ (b.main||0) +' · 创业板 '+ (b.gem||0) +' · 科创板 '+ (b.star||0) +' · 北交所 '+ (b.bse||0);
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
  if(d.blocked)return toast('存在持仓或待成交挂单，禁止移出股票池',true);
  var imp=d.impact||{},q=d.quantity||{};
  if(!confirm('移出 '+code+'？\n当前 '+ (q.total||'--') +' 只 / 下限 '+ (q.min||10) +' 只\n影响面：持仓 '+ (imp.positions||0) +' / 挂单 '+ (imp.orders||0) +' / 自选 '+ (imp.watchlist||0) +'\n自选关联将一并清理，日线历史保留。'))return;
  var r=await api('/api/admin/v46/market/pool/delete',{method:'POST',body:{code:code,confirm:true}});
  toast('已移出股票池，清理自选 '+ (r.watchlist_removed||0) +' 条，当前 '+((r.quantity||{}).total||'--')+' 只');
  if(back)v46Tab('market','stocks',document.querySelector('#v46tabs-market .v46-tab[data-tab=stocks]'));else{v46PoolLoad();v46PoolCandidates()}
 }catch(e){toast(e.message,true)}
}
function v46Spark(values){if(!values||values.length<2)return '<span class="hint">K线不足</span>';var w=560,h=100,min=Math.min.apply(null,values),max=Math.max.apply(null,values),span=max-min||1;var pts=values.map(function(v,i){return (i/(values.length-1)*w).toFixed(1)+','+(h-(v-min)/span*h).toFixed(1)}).join(' ');return '<svg viewBox="0 0 '+w+' '+h+'" style="width:100%;height:110px;background:#0b1524;border:1px solid #1d3550;border-radius:8px"><polyline fill="none" stroke="#5de0c0" stroke-width="2" points="'+pts+'"/></svg>'}
async function v46StockDetail(code){
 try{var d=await api('/api/admin/v46/stock?code='+encodeURIComponent(code));var m=d.meta||{},imp=d.impact||{},hp=d.health||{},bars=(d.bars||[]).slice().reverse(),vals=bars.map(function(b){return Number(b.close)||0});
  var hs=Number(hp.health_score)||0,hc=hs>=90?'ok':(hs>=60?'warn':'danger');
  var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46Tab(\'market\',\'stocks\',document.querySelector(\'#v46tabs-market .v46-tab[data-tab=stocks]\'))">← 返回股票池</button><button class="btn mini" onclick="v46EditStock(\''+esc(code)+'\')">编辑主数据</button><button class="btn mini" onclick="v46SyncStock(\''+esc(code)+'\')">定向同步</button><button class="btn mini danger" onclick="v46PoolDelete(\''+esc(code)+'\',true)">移出股票池</button></div>';
  h+='<div class="v46-kpis">'+v46Kpi('代码',code)+v46Kpi('名称',m.name||'--')+v46Kpi('板块',boardLabel(m.board))+v46Kpi('涨跌停',fmt((Number(m.limit_pct)||0)*100,0)+'%')+v46Kpi('健康分',hs+' '+(hp.health_grade||'--'),hc)+v46Kpi('持仓账户',imp.positions)+v46Kpi('待成交挂单',imp.orders)+v46Kpi('自选',imp.watchlist)+'</div><div class="hint">健康问题：'+esc(hp.health_issues||'--')+'</div>';
  h+=v46Section('收盘价走势（近 '+bars.length+' 日）',v46Spark(vals));
  h+=v46Section('最近日线',v46Table(['日期','开','高','低','收','量','额'],bars.slice(-30).reverse(),function(b){return '<tr><td class="mono">'+esc(b.date)+'</td><td class="mono">'+fmt(b.open,2)+'</td><td class="mono">'+fmt(b.high,2)+'</td><td class="mono">'+fmt(b.low,2)+'</td><td class="mono">'+fmt(b.close,2)+'</td><td class="mono">'+fmt(b.volume,0)+'</td><td class="mono">'+fmt(b.amount,0)+'</td></tr>'}));
  h+=v46Section('持仓关联',v46Table(['用户','股数','成本','现价','市值','盈亏%'],d.positions||[],function(p){return '<tr><td>'+esc(p.username||'--')+'</td><td class="mono">'+(p.shares||0)+'</td><td class="mono">'+fmt(p.avg_cost,2)+'</td><td class="mono">'+fmt(p.current_price,2)+'</td><td class="mono">¥'+fmt(p.market_value,0)+'</td><td class="mono">'+fmt(p.profit_pct,2)+'%</td></tr>'}));
  h+=v46Section('挂单关联',v46Table(['ID','用户','方向','股数','限价','状态','创建'],d.orders||[],function(o){return '<tr><td class="mono">#'+o.id+'</td><td>'+esc(o.username||'--')+'</td><td>'+esc(sideLabel(o.side))+'</td><td class="mono">'+(o.shares||0)+'</td><td class="mono">'+fmt(o.limit_price,2)+'</td><td>'+v46StatusBadge(o.status)+'</td><td class="mono">'+esc(fmtTime(o.created_at))+'</td></tr>'}));
  h+=v46Section('公司行为',v46Table(['除权日','类型','每股现金','送转'],d.actions||[],function(a){return '<tr><td class="mono">'+esc(a.ex_date)+'</td><td>'+esc(corporateTypeLabel(a.type))+'</td><td class="mono">'+fmt(a.cash_per_share,4)+'</td><td class="mono">'+fmt(a.share_ratio,4)+'</td></tr>'}));
  $('v46panel-market').innerHTML=h;
 }catch(e){v46Error($('v46panel-market'),e)}
}
async function v46SyncStock(code){if(!confirm('从行情源定向同步 '+code+' 的日线与公司行为？'))return;try{var r=await api('/api/admin/v46/sync-stock',{method:'POST',body:{code:code}});toast('同步完成：日线 '+r.bars+'，公司行为 '+r.actions);v46StockDetail(code)}catch(e){toast(e.message,true)}}
async function v46EditStock(code){try{var d=await api('/api/admin/v46/stock?code='+encodeURIComponent(code));var m=d.meta||{};var name=prompt('股票名称',m.name||'');if(name===null)return;var board=prompt('板块 main/gem/star/bse',m.board||'main');if(board===null)return;var lp=prompt('涨跌停比例（小数，如 0.10）',(Number(m.limit_pct)||0.1).toFixed(2));if(lp===null)return;var status=prompt('状态 normal/suspended/delisted',m.status||'normal');if(status===null)return;var st=prompt('是否 ST（1=是，0=否）',m.is_st?'1':'0');if(st===null)return;var body={code:code,name:name,board:board,limit_pct:parseFloat(lp)||0.1,status:status,is_st:st==='1'};var r=await api('/api/admin/v46/stock-meta',{method:'POST',body:Object.assign({confirm:false},body)});if(r&&r.impact){if(!confirm('影响面：持仓 '+r.impact.positions+' / 挂单 '+r.impact.orders+' / 自选 '+r.impact.watchlist+'，确认保存？'))return;await api('/api/admin/v46/stock-meta',{method:'POST',body:Object.assign({confirm:true},body)});toast('主数据已保存');v46StockDetail(code)}}catch(e){toast(e.message,true)}}
async function v46ReconPanel(panel){
 try{var d=await api('/api/admin/v46/trading');var s=d.summary||{},is=s.issues||{};panel.innerHTML='<div class="v46-kpis">'+v46Kpi('今日成交',s.today_trades)+v46Kpi('今日成交额','¥'+fmt(s.today_turnover,0))+v46Kpi('待成交',s.pending)+v46Kpi('冻结现金','¥'+fmt(s.frozen_cash,0))+v46Kpi('最大单票权重',fmt(s.max_position_weight_pct,1)+'%',Number(s.max_position_weight_pct)>25?'warn':'ok')+'</div>'+v46Section('对账异常','<div class="v46-kpis">'+v46Kpi('负现金',is.negative_cash,is.negative_cash?'danger':'ok')+v46Kpi('失败挂单',is.failed_orders,is.failed_orders?'warn':'ok')+v46Kpi('无链路成交',is.unlinked_trades,is.unlinked_trades?'warn':'ok')+v46Kpi('冻结超现金',is.frozen_over_cash,is.frozen_over_cash?'danger':'ok')+v46Kpi('卖空冻结',is.oversell_pending,is.oversell_pending?'danger':'ok')+v46Kpi('金额不符',is.amount_mismatch,is.amount_mismatch?'danger':'ok')+'</div>'+v46Table(['类型','对象','详情'],d.issues||[],function(x){return '<tr><td>'+esc(x.type)+'</td><td>'+esc(x.subject||'--')+'</td><td>'+esc(x.detail||'--')+'</td></tr>'}))+v46Section('持仓集中度（前 30）',v46Table(['用户','代码','名称','市值','权重'],d.concentration||[],function(x){return '<tr><td>'+esc(x.username||'--')+'</td><td class="mono">'+esc(x.code)+'</td><td>'+esc(x.name||'--')+'</td><td class="mono">¥'+fmt(x.market_value,0)+'</td><td class="mono">'+fmt(x.weight_pct,2)+'%</td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46OrdersPanel(panel){
 try{var d=await api('/api/admin/v46/trading');panel.innerHTML='<div class="v46-toolbar"><button class="btn mini danger" onclick="v46CancelStale()">批量撤超时挂单</button><button class="btn mini" onclick="v46Export(\'orders\')">导出挂单</button><span class="hint">撤单会释放冻结资金/股份并写审计</span></div>'+v46Section('挂单队列',v46Table(['ID','用户','代码','方向','股数','限价','冻结现金','冻结股份','状态','来源','创建','操作'],d.orders||[],function(o){return '<tr><td class="mono">#'+o.id+'</td><td>'+esc(o.username||'--')+'</td><td class="mono">'+esc(o.code)+'</td><td>'+esc(sideLabel(o.side))+'</td><td class="mono">'+(o.shares||0)+'</td><td class="mono">'+fmt(o.limit_price,2)+'</td><td class="mono">'+fmt(o.frozen_cash,2)+'</td><td class="mono">'+(o.frozen_shares||0)+'</td><td>'+v46StatusBadge(o.status)+'</td><td>'+esc(o.source||'--')+'</td><td class="mono">'+esc(fmtTime(o.created_at))+'</td><td>'+(o.status==='pending'?'<button class="btn mini danger" onclick="v46CancelOrder('+o.id+')">撤单</button>':'--')+'</td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46LinkPanel(panel){
 try{var d=await api('/api/admin/v46/trading');panel.innerHTML=v46Section('成交链路（订单/决策/来源）',v46Table(['时间','用户','代码','方向','股数','价格','金额','来源','订单','决策','操作'],d.items||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.time))+'</td><td>'+esc(t.username||'--')+'</td><td class="mono">'+esc(t.code)+'</td><td>'+esc(sideLabel(t.side))+'</td><td class="mono">'+(t.shares||0)+'</td><td class="mono">'+fmt(t.price,2)+'</td><td class="mono">¥'+fmt(t.amount,0)+'</td><td>'+v46Badge(t.source||'--')+'</td><td class="mono">'+(t.order_id||0)+'</td><td class="mono">'+(t.decision_id||0)+'</td><td><button class="btn mini" onclick="v46TradeDetail('+(t.id||0)+')">详情</button></td></tr>'}),'共 '+d.total+' 笔');}catch(e){v46Error(panel,e)}
}
async function v46TradeDetail(id){if(!id)return toast('旧成交无主键',true);try{var d=await api('/api/admin/v46/trade?id='+id);var t=d.trade||{},o=d.order||{},x=d.decision||{};var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46Tab(\'trading\',\'link\',document.querySelector(\'#v46tabs-trading .v46-tab[data-tab=link]\'))">← 返回成交链路</button></div>';h+='<div class="v46-kpis">'+v46Kpi('成交','#'+t.id)+v46Kpi('用户',t.username||'--')+v46Kpi('代码',t.code)+v46Kpi('方向',sideLabel(t.side))+v46Kpi('金额','¥'+fmt(t.amount,2))+'</div>';h+=v46Section('成交','<pre class="v46-json">'+esc(JSON.stringify(t,null,2))+'</pre>')+v46Section('订单',o.id?'<pre class="v46-json">'+esc(JSON.stringify(o,null,2))+'</pre>':'<div class="v46-empty">无关联订单</div>')+v46Section('决策',x.id?'<pre class="v46-json">'+esc(JSON.stringify(x,null,2))+'</pre>':'<div class="v46-empty">无关联决策</div>');$('v46panel-trading').innerHTML=h}catch(e){v46Error($('v46panel-trading'),e)}}
async function v46CancelOrder(id){if(!confirm('确认撤销挂单 #'+id+'？冻结资金/股份将释放。'))return;try{await api('/api/admin/v46/order-cancel',{method:'POST',body:{id:id}});toast('已撤单');v46Tab(v46View(),'orders',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46CancelStale(){var n=prompt('撤销超过多少分钟仍未成交的挂单？','30');if(n===null)return;try{var r=await api('/api/admin/v46/orders-cancel-stale',{method:'POST',body:{minutes:parseInt(n,10)||30}});toast('已撤销 '+r.cancelled+' 笔');v46Tab(v46View(),'orders',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46AIFailure(panel){
 try{var d=await api('/api/admin/v46/ai');var s=d.summary||{};panel.innerHTML='<div class="v46-kpis">'+v46Kpi('自主用户',s.auto_users)+v46Kpi('今日决策',s.today_decisions)+v46Kpi('今日执行',s.today_executed,'ok')+v46Kpi('执行率',fmt(s.success_rate,1)+'%')+v46Kpi('今日成本','$'+fmt(s.today_cost,4))+v46Kpi('失败/回退',s.failed_traces,s.failed_traces?'danger':'ok')+'</div>'+v46Section('失败与回退轨迹',v46Table(['时间','用户','模型','模式','轮次','回退','摘要'],d.traces||[],function(t){return '<tr><td class="mono">'+esc(fmtTime(t.created_at))+'</td><td>'+esc(t.username||'--')+'</td><td>'+esc(t.model||'--')+'</td><td>'+esc(modeLabel(t.mode))+'</td><td class="mono">'+(t.rounds||0)+'</td><td class="mono clip" title="'+esc(t.fallback||'--')+'">'+esc(v46Clip(t.fallback||'--',60))+'</td><td title="'+esc(t.summary||'--')+'">'+esc(v46Clip(t.summary||'--',60))+'</td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46AIRuns(panel){
 try{var d=await api('/api/admin/v46/ai');panel.innerHTML=v46Section('自主运行流水',v46Table(['时间','用户','触发','状态','摘要'],d.runs||[],function(r){return '<tr><td class="mono">'+esc(fmtTime(r.started_at))+'</td><td>'+esc(r.username||'--')+'</td><td>'+esc(r.trigger||'--')+'</td><td>'+v46StatusBadge(r.status)+'</td><td>'+esc((r.message||'--').slice(0,120))+'</td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46AIDecisions(panel){
 try{var d=await api('/api/admin/v46/ai');panel.innerHTML=v46Section('决策审计',v46Table(['时间','用户','代码','动作','股数','价格','模式','状态','执行','建议','运行'],d.decisions||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td>'+esc(x.username||'--')+'</td><td class="mono">'+esc(x.code)+'</td><td>'+esc(x.action)+'</td><td class="mono">'+(x.shares||0)+'</td><td class="mono">'+fmt(x.price,2)+'</td><td>'+esc(modeLabel(x.mode))+'</td><td>'+v46StatusBadge(x.status)+'</td><td>'+esc(x.executed?'是':'否')+'</td><td class="mono">'+(x.advice_id||0)+'</td><td class="mono">'+(x.run_id||0)+'</td></tr>'}));}catch(e){v46Error(panel,e)}
}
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
async function v46RankSettles(panel){
 try{var d=await api('/api/admin/v46/ranks');panel.innerHTML=v46Section('结算记录',v46Table(['时间','日期','状态','上榜','消息','操作人'],d.settles||[],function(x){return '<tr><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td class="mono">'+esc(x.date)+'</td><td>'+v46StatusBadge(x.status)+'</td><td class="mono">'+(x.rows||0)+'</td><td>'+esc(x.message||'--')+'</td><td>'+esc(x.created_by||'--')+'</td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46RunSettle(){var d=($('v46RankDate')||{}).value||v46State.rankDate||'';if(!confirm('确认结算 '+(d||'今日')+' 榜单？结果会覆盖当日榜单。'))return;try{var r=await api('/api/admin/settle'+(d?'?date='+encodeURIComponent(d):''),{method:'POST'});toast('结算完成：'+(r.settled||0)+' 人');v46Tab(v46View(),'review',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46Backups(panel){
 try{var d=await api('/api/admin/v46/backups');panel.innerHTML='<div class="v46-toolbar"><button class="btn primary" onclick="v46MakeBackup()">生成并下载备份</button><span class="hint">备份包含数据库与脱敏配置，不含密钥/口令/日志</span></div>'+v46Section('备份文件',v46Table(['文件','大小','时间','SHA-256','操作'],d.items||[],function(x){return '<tr><td class="mono">'+esc(x.file)+'</td><td class="mono">'+fmt((x.size||0)/1024,1)+' KB</td><td class="mono">'+esc(fmtTime(x.modified))+'</td><td class="mono" title="'+esc(x.sha256)+'">'+esc((x.sha256||'').slice(0,16))+'…</td><td><button class="btn mini" onclick="v46DownloadBackup(\''+esc(x.file)+'\')">下载</button><button class="btn mini danger" onclick="v46DeleteBackup(\''+esc(x.file)+'\')">删除</button></td></tr>'}));}catch(e){v46Error(panel,e)}
}
async function v46DownloadBackup(file){var a=document.createElement('a');a.href='/api/admin/backup/download?file='+encodeURIComponent(file);a.download=file;document.body.appendChild(a);a.click();a.remove()}
async function v46DeleteBackup(file){if(!confirm('确认删除备份 '+file+'？此操作不可恢复。'))return;try{await api('/api/admin/v46/backup-delete',{method:'POST',body:{file:file}});toast('已删除');v46Tab('operations','backups',document.querySelector('#v46tabs-operations .v46-tab[data-tab=backups]'))}catch(e){toast(e.message,true)}}
async function v46MakeBackup(){try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败');var b=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(b);a.download=r.file;a.click();toast('备份已生成');v46Tab(v46View(),'backups',document.querySelector('#v46tabs-'+v46View()+' .v46-tab.on'))}catch(e){toast(e.message,true)}}
async function v46Notify(panel){
 panel.innerHTML=v46Section('通知测试','<div class="hint">测试发送会按当前配置逐个触达微信/飞书/邮件通道，结果写入通知历史。</div><div class="v46-toolbar"><button class="btn" onclick="v46NotifyTest()">发送测试通知</button><button class="btn mini" onclick="v46LoadNotify()">刷新历史</button></div><div id="v46NotifyMsg" class="hint"></div><div id="v46NotifyBox"><div class="v46-empty">加载中…</div></div>');
 v46LoadNotify();
}
async function v46LoadNotify(){
 try{var d=await api('/api/admin/notify/history');$('v46NotifyBox').innerHTML=v46Table(['时间','用户','渠道','标题','状态','详情'],d||[],function(n){return '<tr><td class="mono">'+esc(fmtTime(n.created_at))+'</td><td>'+esc(n.username||('#'+(n.user_id||0)))+'</td><td>'+esc(n.channel||'--')+'</td><td>'+esc(n.title||'--')+'</td><td>'+v46Badge(n.status==='ok'?'成功':'失败',n.status==='ok'?'ok':'danger')+'</td><td style="max-width:300px">'+esc(n.detail||'--')+'</td></tr>'})}catch(e){$('v46NotifyBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function v46NotifyTest(){try{var r=await api('/api/admin/notify/test',{method:'POST',body:{}});$('v46NotifyMsg').innerText='已提交：'+JSON.stringify(r);toast('测试通知已提交');v46LoadNotify()}catch(e){toast(e.message,true)}}
async function v46AuditPanel(panel){
 panel.innerHTML='<div class="v46-toolbar"><input class="input search" id="v46AuditQ" placeholder="关键词 / 用户 / 详情"><select class="input" id="v46AuditSev"><option value="">全部等级</option><option value="info">info</option><option value="warn">warn</option><option value="danger">danger</option></select><input class="input" id="v46AuditFrom" type="date"><input class="input" id="v46AuditTo" type="date"><button class="btn primary" onclick="v46LoadAudit(1)">检索</button><button class="btn" onclick="v46Export(\'audit\')">导出 CSV</button></div><div id="v46AuditBox"><div class="v46-empty">加载中…</div></div>';
 v46LoadAudit(1);
}
async function v46LoadAudit(page){
 var q=($('v46AuditQ')||{}).value||'',sev=($('v46AuditSev')||{}).value||'',from=($('v46AuditFrom')||{}).value||'',to=($('v46AuditTo')||{}).value||'';
 try{var d=await api('/api/admin/v46/audit?page='+page+'&page_size=50&q='+encodeURIComponent(q)+'&severity='+encodeURIComponent(sev)+'&from='+encodeURIComponent(from)+'&to='+encodeURIComponent(to));var pages=Math.max(1,Math.ceil((d.total||0)/50));v46State.auditPage=page;v46State.auditRows=d.items||[];
  $('v46AuditBox').innerHTML=v46Table(['时间','操作者','动作','等级','结果','目标','详情','操作'],d.items||[],function(a){return '<tr><td class="mono">'+esc(fmtTime(a.created_at))+'</td><td>'+esc(a.user||'system')+'</td><td>'+esc(a.action||'--')+'</td><td>'+v46Badge(a.severity||'info',a.severity==='danger'?'danger':(a.severity==='warn'?'warn':''))+'</td><td>'+esc(a.result||'--')+'</td><td>'+esc(a.target_username||((a.target_user_id||0)>0?'#'+a.target_user_id:'--'))+'</td><td>'+esc((a.detail||'--').slice(0,140))+'</td><td><button class="btn mini" onclick="v46AuditDetail('+a.id+')">差异</button></td></tr>'})+'<div class="v46-toolbar" style="justify-content:flex-end;margin-top:8px"><span class="hint">共 '+(d.total||0)+' 条 · 第 '+page+' / '+pages+' 页</span><button class="btn mini" '+(page<=1?'disabled':'')+' onclick="v46LoadAudit('+(page-1)+')">上一页</button><button class="btn mini" '+(page>=pages?'disabled':'')+' onclick="v46LoadAudit('+(page+1)+')">下一页</button></div>';
 }catch(e){$('v46AuditBox').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function v46AuditDetail(id){var a=(v46State.auditRows||[]).filter(function(x){return Number(x.id)===Number(id)})[0];if(!a)return;var h='<div class="v46-toolbar"><button class="btn mini" onclick="v46Tab(\'audit\',\'auditv2\',document.querySelector(\'#v46tabs-audit .v46-tab[data-tab=auditv2]\'))">← 返回审计检索</button></div>';h+='<div class="v46-kpis">'+v46Kpi('审计','#'+a.id)+v46Kpi('操作者',a.user||'system')+v46Kpi('等级',a.severity||'info')+v46Kpi('结果',a.result||'--')+'</div>';h+=v46Section('概要','<pre class="v46-json">'+esc(JSON.stringify({action:a.action,detail:a.detail,resource:a.resource,target_user_id:a.target_user_id,target_username:a.target_username,request_id:a.request_id,ip:a.ip,user_agent:a.user_agent,created_at:a.created_at},null,2))+'</pre>');h+=v46Section('变更前',v46PrettyJson(a.before_json))+v46Section('变更后',v46PrettyJson(a.after_json));$('v46panel-audit').innerHTML=h}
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
function sysGoTab(id){var b=document.querySelector('#v46tabs-system .v46-tab[data-tab="'+id+'"]');if(b)v46Tab('system',id,b)}
function sysTime(s){if(!s)return '--';var d=new Date(s);if(isNaN(d.getTime()))return String(s).replace('T',' ').slice(0,19);return d.toLocaleString('zh-CN',{hour12:false})}
function sysBytes(n){n=Number(n)||0;if(n<1024)return n+' B';if(n<1048576)return (n/1024).toFixed(1)+' KB';if(n<1073741824)return (n/1048576).toFixed(1)+' MB';return (n/1073741824).toFixed(2)+' GB'}
function sysRows(rows){return rows.map(function(x){return '<div><b>'+esc(x[0])+'</b><span class="mono">'+esc(x[1]==null?'--':x[1])+'</span></div>'}).join('')}
function sysSetKpi(id,text,cls){var el=$(id);if(!el)return;el.innerText=text;el.className=cls||''}
function sysCheckStatus(d,id){var c=(d.checks||[]).filter(function(x){return x.id===id})[0];return c?c.status:'info'}
function sysBadgeCls(s){return s==='ok'?'ok':(s==='warn'?'warn':(s==='danger'?'danger':''))}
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
   ['挂单 / 负现金',d.stats.pending_orders+' 笔 / '+d.stats.negative_cash+' 户'],
   ['最近行情同步',sysTime(d.stats.last_sync_at)],
   ['最近后台任务',sysTime(d.stats.last_job_at)],
   ['审计 / 系统日志',fmt(d.stats.audit_logs,0)+' / '+fmt(d.stats.system_logs,0)]
  ]);
  $('sysConfigInfo').innerHTML=sysRows([
   ['配置文件',d.config.path],
   ['配置体积',sysBytes(d.config.size)+' · 修改 '+sysTime(d.config.modified)],
   ['配置版本','v'+(d.config.version||0)+' · 共 '+d.config.versions+' 个快照'],
   ['最近配置变更',sysTime(d.config.last_at)],
   ['自动备份目录','backups/'],
   ['最近备份',d.backup.latest_path?d.backup.latest_path+' · '+sysBytes(d.backup.latest_size):'--'],
   ['备份时间',sysTime(d.backup.latest_at)],
   ['备份总量',(d.backup.count||0)+' 份 · '+sysBytes(d.backup.total_size)]
  ]);
 }catch(e){$('sysChecks').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function sysQuickSync(){if(!confirm('立即同步行情、交易日历与公司行为？'))return;try{var r=await api('/api/admin/sync',{method:'POST'});toast(r.pending?'同步仍在后台进行':'同步完成：'+(r.codes||0)+' 支');await sysLoadOverview()}catch(e){toast(e.message,true)}}
async function sysQuickSettle(){if(!confirm('立即结算今日榜单？'))return;try{var r=await api('/api/admin/settle',{method:'POST'});toast('结算完成：'+(r.settled==null?'--':r.settled)+' 人');await sysLoadOverview()}catch(e){toast(e.message,true)}}
async function sysQuickBackup(){if(!confirm('立即生成完整备份并下载？'))return;try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败 HTTP '+resp.status);var blob=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.file;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000);toast('备份已下载：'+r.file);await sysLoadOverview()}catch(e){toast(e.message,true)}}

var SYS_CFG_GROUPS=[
 {title:'自动调度与建议',hint:'影响全站后台循环与 AI 建议频次',fields:[
  {p:'auto_execute.enabled',l:'启用全局自动执行',t:'bool',h:'关闭后只保留手动与 AI 建议模式'},
  {p:'auto_execute.interval_minutes',l:'执行间隔（分钟）',t:'num',min:5,max:240,step:1,h:'范围 5–240 分钟'},
  {p:'auto_execute.trading_days_only',l:'仅交易日运行',t:'bool'},
  {p:'auto_execute.time',l:'兼容定点时间',t:'time',h:'开启盘中循环时忽略此字段'},
  {p:'auto_execute.min_interval_minutes',l:'最小间隔（分钟）',t:'num',min:1,max:240,step:1},
  {p:'advice.enabled',l:'启用 AI 建议',t:'bool'},
  {p:'advice.interval_minutes',l:'建议生成间隔（分钟）',t:'num',min:1,max:240,step:1},
  {p:'advice.ttl_minutes',l:'建议有效期（分钟）',t:'num',min:1,max:1440,step:1},
  {p:'advice.max_pending',l:'单用户最大待处理',t:'num',min:1,max:200,step:1},
  {p:'advice.preopen_enabled',l:'非交易时段生成盘前建议',t:'bool'}
 ]},
 {title:'AI 模型与自进化',hint:'Key 只显示掩码；留空或保持 ****** 不会覆盖服务端密钥',fields:[
  {p:'llm.enabled',l:'启用大模型',t:'bool'},
  {p:'llm.provider',l:'接口协议',t:'select',o:[['openai-compat','OpenAI 兼容'],['anthropic','Anthropic']]},
  {p:'llm.base_url',l:'Base URL',t:'text',w:'full'},
  {p:'llm.api_key',l:'API Key',t:'pass',w:'full'},
  {p:'llm.model_deep',l:'深度模型',t:'text'},
  {p:'llm.model_light',l:'轻量模型',t:'text'},
  {p:'llm.timeout_sec',l:'超时（秒）',t:'num',min:5,max:600,step:1},
  {p:'llm.daily_budget_usd',l:'日预算（美元）',t:'num',min:0,step:0.1},
  {p:'llm.decision_max_delta',l:'决策最大偏移',t:'num',min:0,max:1,step:0.01,h:'限制模型改写规则决策的幅度'},
  {p:'llm.priority',l:'决策优先',t:'select',o:[['llm_first','LLM 优先'],['rule_only','仅规则引擎']]},
  {p:'llm.fallback_to_rules',l:'LLM 失败回退规则',t:'bool'},
  {p:'llm.allow_user_override',l:'允许会员接入自己的模型',t:'bool'},
  {p:'llm.max_tool_rounds',l:'单次最大工具轮次',t:'num',min:1,max:20,step:1},
  {p:'llm.evolve_enabled',l:'启用参数自进化',t:'bool'},
  {p:'llm.evolve_time',l:'自进化执行时间',t:'time'},
  {p:'llm.evolve_window_days',l:'训练窗口（天）',t:'num',min:30,max:720,step:1},
  {p:'llm.evolve_val_days',l:'验证窗口（天）',t:'num',min:5,max:180,step:1},
  {p:'llm.min_improve_pct',l:'最小提升阈值（%）',t:'num',min:0,max:50,step:0.1}
 ]},
 {title:'游戏规则与风控',hint:'直接决定充值上限、持仓约束和 AI 买卖阈值',fields:[
  {p:'game.max_capital',l:'单账户充值上限（元）',t:'num',min:0,step:1000},
  {p:'game.min_deposit',l:'单次最低充值（元）',t:'num',min:0,step:1000},
  {p:'game.min_positions',l:'持仓下限',t:'num',min:1,max:100,step:1},
  {p:'game.max_positions',l:'持仓上限',t:'num',min:1,max:200,step:1},
  {p:'game.enforce_min_positions',l:'常规卖出不得跌破下限',t:'bool'},
  {p:'game.max_single_weight',l:'单票最大权重',t:'num',min:0.01,max:1,step:0.01,h:'0.25 表示单票最多 25%'},
  {p:'game.max_users',l:'注册用户上限',t:'num',min:0,step:1,h:'0 表示不限'},
  {p:'game.start_days',l:'新用户保护天数',t:'num',min:0,max:30,step:1},
  {p:'ai.top_n',l:'AI 候选数量',t:'num',min:1,max:50,step:1},
  {p:'ai.buy_score',l:'买入分数阈值',t:'num',min:0,max:10,step:0.1},
  {p:'ai.sell_score',l:'卖出分数阈值',t:'num',min:0,max:10,step:0.1},
  {p:'ai.stop_loss_pct',l:'止损比例',t:'num',min:-0.5,max:0,step:0.01,h:'-0.05 表示亏损 5% 止损'},
  {p:'ai.trailing_take_profit_pct',l:'移动止盈触发',t:'num',min:0,max:1,step:0.01},
  {p:'ai.trailing_drawdown_pct',l:'移动止盈回撤',t:'num',min:0,max:1,step:0.01},
  {p:'ai.sentiment_weight',l:'情绪权重',t:'num',min:0,max:1,step:0.01},
  {p:'ai.kline_days',l:'K 线回看天数',t:'num',min:20,max:500,step:10},
  {p:'ai.stop_loss_cooldown_days',l:'止损冷却天数',t:'num',min:0,max:60,step:1},
  {p:'ai.strategy',l:'策略预设',t:'select',o:[['conservative','保守'],['balanced','均衡'],['aggressive','进取']],h:'仅作标记，具体阈值以上方字段为准'}
 ]},
 {title:'榜单与公平',hint:'结算时间、展示条数与异常收益复核',fields:[
  {p:'rank.settle_time',l:'每日结算时间',t:'time'},
  {p:'rank.top_n',l:'榜单展示条数',t:'num',min:1,max:1000,step:10},
  {p:'rank.mark_abnormal_pct',l:'异常收益阈值',t:'num',min:0.01,max:1,step:0.01,h:'0.20 表示 20%'},
  {p:'rank.min_equity_for_rank',l:'上榜最低资产（元）',t:'num',min:0,step:1000,h:'0 表示不限'}
 ]},
 {title:'通知与推送',hint:'Webhook 与会话通知；邮件密码始终掩码显示',fields:[
  {p:'notify.enabled',l:'启用通知推送',t:'bool'},
  {p:'notify.schedule',l:'每日推送时间',t:'time'},
  {p:'notify.wechat.webhook_url',l:'企业微信 Webhook',t:'text',w:'full'},
  {p:'notify.feishu.webhook_url',l:'飞书 Webhook',t:'text',w:'full'},
  {p:'notify.email.smtp_host',l:'SMTP 主机',t:'text'},
  {p:'notify.email.smtp_port',l:'SMTP 端口',t:'num',min:1,max:65535,step:1},
  {p:'notify.email.username',l:'SMTP 用户名',t:'text'},
  {p:'notify.email.password',l:'SMTP 密码',t:'pass'},
  {p:'notify.email.from',l:'发件人',t:'text'},
  {p:'notify.email.to',l:'收件人',t:'text',w:'full',h:'多个收件人用逗号分隔'}
 ]},
 {title:'行情与联网检索',hint:'行情开关、指数基准与联网搜索供应商',fields:[
  {p:'market.enabled',l:'启用市场状态自适应',t:'bool'},
  {p:'market.index_code',l:'基准指数代码',t:'text'},
  {p:'web_search.provider',l:'联网搜索供应商',t:'select',o:[['builtin','内置'],['tavily','Tavily'],['serper','Serper'],['bocha','博查'],['bing','Bing']]},
  {p:'web_search.api_key',l:'搜索 API Key',t:'pass',w:'full'},
  {p:'web_search.max_results',l:'每次返回条数',t:'num',min:1,max:50,step:1},
  {p:'web_search.recency_hours',l:'时间窗口（小时）',t:'num',min:1,max:720,step:1},
  {p:'web_search.timeout_sec',l:'超时（秒）',t:'num',min:1,max:120,step:1},
  {p:'web_search.trusted_domains',l:'可信域名',t:'list',w:'full',h:'逗号或换行分隔，留空表示不限制'}
 ]}
];
var sysCfgState={raw:null,pending:null,rollbackId:0};
function sysCfgGet(o,p){var ps=p.split('.');for(var i=0;i<ps.length;i++){if(o==null)return undefined;o=o[ps[i]]}return o}
function sysCfgSet(o,p,v){var ps=p.split('.');for(var i=0;i<ps.length-1;i++){if(o[ps[i]]==null||typeof o[ps[i]]!=='object')o[ps[i]]={};o=o[ps[i]]}o[ps[ps.length-1]]=v}
function sysCfgId(p){return 'syscfg_'+p.replace(/\./g,'_')}
function sysCfgField(f,val){
 var id=sysCfgId(f.p),cls='sys-cfg-field'+(f.w==='full'?' wide':''),dp=' data-path="'+esc(f.p)+'"';
 var hint=f.h?'<div class="hint">'+esc(f.h)+'</div>':'';
 if(f.t==='bool')return '<div class="'+cls+'"'+dp+'><label class="sys-cfg-check"><input class="ui-check" type="checkbox" id="'+id+'" '+(val?'checked':'')+'> '+esc(f.l)+'</label>'+hint+'</div>';
 if(f.t==='select'){var opts=f.o||[];var known=opts.some(function(x){return String(val)===String(x[0])});var blank=known?'':'<option value="" selected>未设置（保持空）</option>';return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+'</label><select class="input" id="'+id+'">'+blank+opts.map(function(x){return '<option value="'+esc(x[0])+'" '+(String(val)===String(x[0])?'selected':'')+'>'+esc(x[1])+'</option>'}).join('')+'</select>'+hint+'</div>'}
 if(f.t==='list')return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+'</label><textarea class="input" id="'+id+'" rows="2">'+esc((val||[]).join(', '))+'</textarea>'+hint+'</div>';
 var type=f.t==='pass'?'password':(f.t==='time'?'time':(f.t==='num'?'number':'text'));
 var attrs=f.t==='num'?(' step="'+(f.step||1)+'"'+(f.min!==undefined?' min="'+f.min+'"':'')+(f.max!==undefined?' max="'+f.max+'"':'')):'';
 if(f.t==='num')return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+'</label><div class="sys-cfg-num"><input class="input" id="'+id+'" type="number" value="'+esc(val==null?'':val)+'"'+attrs+'><div class="number-stepper"><button type="button" onclick="stepNumber(\''+id+'\',1)" aria-label="增加">▲</button><button type="button" onclick="stepNumber(\''+id+'\',-1)" aria-label="减少">▼</button></div></div>'+hint+'</div>';
 return '<div class="'+cls+'"'+dp+'><label for="'+id+'">'+esc(f.l)+'</label><input class="input" id="'+id+'" type="'+type+'" value="'+esc(val==null?'':val)+'"'+attrs+'>'+hint+'</div>';
}
function sysCfgSummary(c){
 var on=function(v){return v?'<span class="v46-badge ok">开启</span>':'<span class="v46-badge">关闭</span>'};
 return '<span class="hint">大模型</span>'+on(c.llm&&c.llm.enabled)+'<span class="hint">自动执行</span>'+on(c.auto_execute&&c.auto_execute.enabled)+'<span class="hint">建议</span>'+on(c.advice&&c.advice.enabled)+'<span class="hint">通知</span>'+on(c.notify&&c.notify.enabled);
}
function sysCfgRender(){
 if(!$('sysCfgForm'))return;
 var c=sysCfgState.raw||{};
 $('sysCfgForm').innerHTML=SYS_CFG_GROUPS.map(function(g){return '<details class="sys-cfg-group" open><summary><span>'+esc(g.title)+'</span><span class="hint">'+esc(g.hint||'')+'</span></summary><div class="sys-cfg-grid">'+g.fields.map(function(f){return sysCfgField(f,sysCfgGet(c,f.p))}).join('')+'</div></details>'}).join('');
 $('sysCfgSummary').innerHTML=sysCfgSummary(c);
 if($('sysCfgJSON'))$('sysCfgJSON').innerText=JSON.stringify(c,null,2);
}
function sysCfgFilter(){var q=(($('sysCfgSearch')||{}).value||'').trim().toLowerCase();document.querySelectorAll('#sysCfgForm .sys-cfg-group').forEach(function(g){var gh=(g.querySelector('summary')?g.querySelector('summary').textContent:'').toLowerCase();var groupHit=!!q&&gh.indexOf(q)>=0;var any=false;g.querySelectorAll('.sys-cfg-field').forEach(function(f){var hay=((f.getAttribute('data-path')||'')+' '+(f.textContent||'')).toLowerCase();var hit=!q||groupHit||hay.indexOf(q)>=0;f.style.display=hit?'':'none';if(hit)any=true});g.style.display=any?'':'none';if(q&&any)g.open=true})}
function sysCfgToggleAll(open){document.querySelectorAll('#sysCfgForm .sys-cfg-group').forEach(function(g){g.open=open})}
function sysCfgRead(){
 var d=JSON.parse(JSON.stringify(sysCfgState.raw||{}));
 SYS_CFG_GROUPS.forEach(function(g){g.fields.forEach(function(f){var el=$(sysCfgId(f.p));if(!el)return;var v;
  if(f.t==='bool')v=!!el.checked;
  else if(f.t==='num'){v=parseFloat(el.value);if(isNaN(v))v=0}
  else if(f.t==='list')v=el.value.split(/[,，\n]+/).map(function(x){return x.trim()}).filter(Boolean);
  else v=el.value.trim();
  sysCfgSet(d,f.p,v);
 })});
 return d;
}
function sysFlatten(o,prefix,out){out=out||{};if(o&&typeof o==='object'&&!Array.isArray(o)){Object.keys(o).forEach(function(k){sysFlatten(o[k],prefix?prefix+'.'+k:k,out)})}else{out[prefix]=o}return out}
function sysIsSecret(p){return /(^|\.)(api_key|password)$/.test(p)}
function sysCfgDisplay(p,v){
 if(sysIsSecret(p)){if(v===undefined||v===null||v==='')return '未配置';if(v==='******')return '已配置（掩码）';return '将更新'}
 if(v===undefined||v===null||v==='')return '--';
 if(typeof v==='boolean')return v?'开启':'关闭';
 if(Array.isArray(v))return v.length?v.join(', '):'--';
 return v46Clip(String(v),90);
}
function sysCfgDiff(a,b){
 var fa=sysFlatten(a||{},'',{}),fb=sysFlatten(b||{},'',{}),keys={},rows=[];
 Object.keys(fa).forEach(function(k){keys[k]=1});Object.keys(fb).forEach(function(k){keys[k]=1});
 Object.keys(keys).filter(function(k){return k.indexOf('auth.')!==0}).sort().forEach(function(k){
  var av=fa[k],bv=fb[k];if(JSON.stringify(av)===JSON.stringify(bv))return;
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
function sysCfgLabel(p){for(var i=0;i<SYS_CFG_GROUPS.length;i++){for(var j=0;j<SYS_CFG_GROUPS[i].fields.length;j++){if(SYS_CFG_GROUPS[i].fields[j].p===p)return SYS_CFG_GROUPS[i].fields[j].l+'（'+p+'）'}}return p}
function sysCfgPreview(){var d=sysCfgRead();var rows=sysCfgDiff(sysCfgState.raw,d);if(!rows.length){toast('没有检测到配置变更');return}sysCfgState.pending=d;sysShowDiff('配置变更确认','共 '+rows.length+' 项变更，保存后立即对全站热更新',rows,0)}
function sysDiffClose(){$('sysDiffModal').classList.remove('on');sysCfgState.rollbackId=0}
async function sysCfgConfirmSave(){var d=sysCfgState.pending;if(!d)return;var b=$('sysDiffConfirm');b.disabled=true;b.innerText='保存中…';try{await api('/api/admin/config',{method:'POST',body:d});toast('配置已保存并热更新');sysDiffClose();sysCfgState.pending=null;await sysCfgLoad();await sysLoadOverview()}catch(e){toast(e.message,true)}finally{b.disabled=false;b.innerText='确认保存'}}
async function sysCfgLoad(){try{var c=await api('/api/admin/config');sysCfgState.raw=c;sysCfgState.pending=null;sysCfgRender()}catch(e){$('sysCfgForm').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}}
function sysCfgDownload(){if(!sysCfgState.raw)return;sysDownloadJSON('aiguling-config-'+new Date().toISOString().slice(0,10)+'.json',sysCfgState.raw)}
function sysDownloadJSON(name,obj){var blob=new Blob([JSON.stringify(obj,null,2)],{type:'application/json'});var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=name;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000)}
async function sysCfgResetDefault(){if(!confirm('恢复默认会重置自动调度、AI、风控、通知、搜索和榜单配置。'))return;if(!confirm('再次确认：API Key、Webhook、SMTP 密码等也会被清空，管理员凭据保留。'))return;try{await api('/api/admin/config/default',{method:'POST'});toast('已恢复默认配置');await sysCfgLoad();await sysLoadOverview()}catch(e){toast(e.message,true)}}
function v46SystemConfig(panel){
 panel.innerHTML='<div class="sys-cfg-toolbar"><button class="btn primary" onclick="sysCfgPreview()">保存更改</button><button class="btn" onclick="sysCfgLoad()">重新加载</button><button class="btn" onclick="sysCfgDownload()">下载 JSON</button><input class="input search" id="sysCfgSearch" placeholder="搜索配置项 / 路径" oninput="sysCfgFilter()"><button class="btn" onclick="sysCfgToggleAll(true)">展开全部</button><button class="btn" onclick="sysCfgToggleAll(false)">收起全部</button><span class="sys-cfg-summary" id="sysCfgSummary"></span></div><div id="sysCfgForm"><div class="v46-empty">加载中…</div></div><div class="v46-section"><h3><span>完整配置 JSON</span><span class="hint">只读 · 密钥已脱敏</span></h3><details><summary class="hint" style="cursor:pointer">展开查看当前配置</summary><pre class="sys-json" id="sysCfgJSON"></pre></details></div><div class="danger-zone"><b>恢复默认配置</b><p class="hint" style="margin:6px 0 9px">会清空所有密钥与自定义策略，仅保留管理员凭据。建议先下载 JSON 或创建配置版本。</p><button class="btn danger" onclick="sysCfgResetDefault()">恢复默认</button></div>';
 sysCfgLoad();
}

async function v46Versions(panel){
 try{var d=await api('/api/admin/v46/config-versions');var items=d.items||[];var latest=items[0];
  var toolbar='<div class="v46-toolbar"><button class="btn mini" onclick="v46DownloadCurrentConfig()">下载当前配置</button><span class="hint">保存配置时自动留档 · 回滚前再留一版当前快照 · 仅保留最近 50 版</span></div>';
  if(latest)toolbar+='<div class="v46-kpis">'+v46Kpi('最新版本','v'+latest.version)+v46Kpi('变更人',latest.changed_by||'--')+v46Kpi('快照体积',(latest.bytes||0)+' B')+v46Kpi('最近变更',fmtTime(latest.created_at))+'</div>';
  panel.innerHTML=toolbar+v46Section('配置版本',v46Table(['ID','版本','变更人','说明','JSON 字节','时间','操作'],items,function(x){return '<tr><td class="mono">#'+x.id+'</td><td class="mono">v'+x.version+'</td><td>'+esc(x.changed_by||'--')+'</td><td>'+esc(x.note||'--')+'</td><td class="mono">'+(x.bytes||0)+'</td><td class="mono">'+esc(fmtTime(x.created_at))+'</td><td><div class="row-actions"><button class="btn mini" onclick="v46DiffVersion('+x.id+')">对比</button><button class="btn mini warn" onclick="v46RollbackConfig('+x.id+')">回滚</button></div></td></tr>'}),'最多展示最近 50 版');
 }catch(e){v46Error(panel,e)}
}
async function v46DiffVersion(id){
 try{var v=await api('/api/admin/v46/config-version?id='+id);var cur=await api('/api/admin/config');var old={};try{old=JSON.parse(v.config_json||'{}')}catch(e){throw new Error('版本快照解析失败')}
  var rows=sysCfgDiff(cur,old);sysShowDiff('配置版本 #'+id+' 差异','当前配置 → 历史 v'+v.version+'（'+(v.note||'无说明')+'）',rows,id,'当前值','历史值');
 }catch(e){toast(e.message,true)}
}
async function v46DownloadCurrentConfig(){try{var c=await api('/api/admin/config');sysDownloadJSON('aiguling-config-'+new Date().toISOString().slice(0,10)+'.json',c)}catch(e){toast(e.message,true)}}
async function sysConfirmRollback(){var id=sysCfgState.rollbackId;if(!id)return;if(!confirm('确认回滚到版本 #'+id+'？当前配置会先自动留档。'))return;var b=$('sysDiffRollback');b.disabled=true;try{await api('/api/admin/v46/config-rollback',{method:'POST',body:{id:id}});toast('配置已回滚');sysDiffClose();v46Tab('system','versions',document.querySelector('#v46tabs-system .v46-tab[data-tab=versions]'));await sysLoadOverview()}catch(e){toast(e.message,true)}finally{b.disabled=false}}
async function v46RollbackConfig(id){if(!confirm('确认回滚到版本 #'+id+'？当前配置会先自动留档。'))return;try{await api('/api/admin/v46/config-rollback',{method:'POST',body:{id:id}});toast('配置已回滚');v46Tab('system','versions',document.querySelector('#v46tabs-system .v46-tab[data-tab=versions]'));await sysLoadOverview()}catch(e){toast(e.message,true)}}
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
   ['页数 / 页大小',(d.page_count||0)+' / '+(d.page_size||0)+' B'],
   ['空闲页 / 碎片率',(d.freelist_count||0)+' / '+fmt(d.fragmentation_pct,2)+'%'],
   ['schema 版本',d.schema_version||'--'],
   ['配置校验',d.config_valid?'通过':('失败：'+(d.config_error||''))],
   ['最近备份',d.backup&&d.backup.latest_at?sysTime(d.backup.latest_at)+' · '+(d.backup.latest_path||''):'无'],
   ['最新 K 线',d.stats&&d.stats.latest_bar_date||'--']
  ];
  body+=v46Section('数据库检查',v46Table(['检查项','结果'],checks,function(x){return '<tr><td>'+esc(x[0])+'</td><td class="mono">'+esc(String(x[1]==null?'--':x[1]))+'</td></tr>'}));
  var counts=d.table_counts||{},keys=Object.keys(counts).sort();var rows=keys.map(function(k){return {k:k,n:counts[k]}});
  body+=v46Section('核心表行数',v46Table(['表','行数'],rows,function(x){return '<tr><td class="mono">'+esc(x.k)+'</td><td class="mono">'+fmt(x.n,0)+'</td></tr>'}),'共 '+keys.length+' 张核心表');
  var orph=d.orphans||{},ok=Object.keys(orph).filter(function(k){return Number(orph[k])>0});
  if(ok.length)body+=v46Section('孤儿记录分布',v46Table(['关联检查','条数'],ok.map(function(k){return {k:k,n:orph[k]}}),function(x){return '<tr><td class="mono">'+esc(x.k)+'</td><td class="mono" style="color:#ffd28a">'+fmt(x.n,0)+'</td></tr>'}));
  var oa=d.orphan_accounts||[];if(oa.length)body+=v46Section('孤儿账户样例',v46Table(['用户 ID','现金余额'],oa,function(x){return '<tr><td class="mono">#'+esc(x.user_id)+'</td><td class="mono">¥'+fmt(x.cash,2)+'</td></tr>'}),'最多 20 条 · 仅供核对，系统不会自动删除');
  if($('sysDiagBody'))$('sysDiagBody').innerHTML=body;
 }catch(e){if($('sysDiagBody'))$('sysDiagBody').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
function sysDiagExport(){if(!state.sysDiag){toast('请先执行体检',true);return}sysDownloadJSON('aiguling-diagnostics-'+new Date().toISOString().slice(0,19).replace(/[:T]/g,'-')+'.json',state.sysDiag)}
async function v46SystemSecurity(panel){
 panel.innerHTML='<div class="v46-empty">正在加载安全信息…</div>';
 try{var c=await api('/api/admin/config');var d=await api('/api/admin/v46/logins?page=1&page_size=10');var ttl=(c.auth&&c.auth.token_ttl_hours)||'--';var accounts=(c.auth&&c.auth.accounts)||[];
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
  var rows=d.items||[];
  safe+=v46Section('管理会话','<p class="hint" style="margin:0 0 9px">强制所有管理员账号的旧令牌失效，并为当前会话重新签发令牌；其他浏览器/设备上的管理端会立即退出。</p><button class="btn danger" onclick="sysAdminLogoutAll()">强制所有管理会话重新登录</button>');
  safe+='<p class="hint" style="margin-top:2px">完整登录检索请到「用户管理 → 登录安全」。敏感项只显示配置状态，不回显明文。</p>';
  safe+=v46Section('最近登录事件',v46Table(['时间','用户','结果','IP','原因','UA'],rows,function(l){return '<tr><td class="mono">'+esc(fmtTime(l.created_at))+'</td><td>'+esc(l.username||('#'+(l.user_id||0)))+'</td><td>'+v46Badge(l.success?'成功':'失败',l.success?'ok':'danger')+'</td><td class="mono">'+esc(l.ip||'--')+'</td><td>'+esc(l.reason||'--')+'</td><td>'+esc(v46Clip(l.user_agent||'--',70))+'</td></tr>'}),'共 '+(d.total||0)+' 条 · 24h 失败 '+(d.failed_24h||0));
  panel.innerHTML=safe;
 }catch(e){v46Error(panel,e)}
}
async function sysAdminLogoutAll(){if(!confirm('强制所有管理端会话失效？当前会话会重新签发并保留。'))return;if(!confirm('再次确认：其他浏览器/设备上的管理端将立即退出。'))return;try{var r=await api('/api/admin/v46/admin-logout-all',{method:'POST'});toast('已续签当前会话，并强制 '+r.admins+' 个管理员重新登录')}catch(e){toast(e.message,true)}}
function v46Export(type){var p=new URLSearchParams({type:type});var add=function(id,key){var el=$(id);if(el&&el.value)p.set(key||id,el.value)};if(type==='users'){add('v46UserQ','q');add('v46UserStatus','status');add('v46UserMode','mode')}else if(type==='audit'){add('v46AuditQ','q');add('v46AuditSev','severity');add('v46AuditFrom','from');add('v46AuditTo','to')}else if(type==='logs'){add('v46LogQ','q');add('v46LogLevel','level');add('v46LogStatus','status')}else if(type==='trades'||type==='orders'){add('v46TradeQ','q')}window.open('/api/admin/v46/export?'+p.toString(),'_blank')}
async function v46RunSync(){if(!confirm('触发全量行情/日历/公司行为同步？'))return;try{var r=await api('/api/admin/sync',{method:'POST'});toast(r.pending?'同步仍在后台进行':('同步完成：'+(r.codes||0)+' 支'));}catch(e){toast(e.message,true)}}
/* ==================== 数据与来源 ==================== */
function srcHealthCls(h){return h==='ok'?'ok':(h==='degraded'?'warn':(h==='error'?'bad':''))}
function srcHealthBadge(h,testable){if(testable===false)return '<span class="src-pill">不适用</span>';var c=srcHealthCls(h);return '<span class="src-pill '+(c==='ok'?'ok':(c==='warn'?'warn':(c==='bad'?'danger':'')))+'">'+esc(healthText(h))+'</span>'}
function healthText(h){return h==='ok'?'正常':(h==='degraded'?'降级':(h==='error'?'异常':'待探测'))}
function srcName(n){var m={tencent:'腾讯行情',sina:'新浪行情',sohu:'搜狐行情',eastmoney:'东方财富行情'};return m[n]||n||'--'}
function srcReload(){var b=$('v46tabs-sources')?$('v46tabs-sources').querySelector('.v46-tab.on'):null;if(b)v46Tab('sources',b.getAttribute('data-tab'),b);else srcLoadOverview()}
async function srcAction(body){try{await api('/api/admin/sources/action',{method:'POST',body:body});toast('来源配置已更新');srcReload()}catch(e){toast(e.message,true)}}
function srcTogglePublish(id,p){srcAction({action:p?'publish':'unpublish',id:id})}
function srcEditPriority(id,cur){var v=prompt('优先级（数字越小越优先）',String(cur==null?100:cur));if(v===null)return;var n=parseInt(v,10);if(isNaN(n)||n<0){toast('优先级必须是非负整数',true);return}srcAction({action:'priority',id:id,priority:n})}
function srcEditQuota(id,cur){var v=prompt('每日配额（0 表示不限）',String(cur==null?0:cur));if(v===null)return;var n=parseInt(v,10);if(isNaN(n)||n<0){toast('配额必须是非负整数',true);return}var note=prompt('配额说明（可留空）','')||'';srcAction({action:'quota',id:id,quota:n,note:note})}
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
 var toolbar='<div class="src-toolbar"><input class="input" id="srcManageQ" placeholder="搜索名称 / ID / Provider" oninput="srcManageFilter(this.value)"><select class="input" id="srcManageCat" onchange="srcManageCat(this.value)"><option value="all">全部财经分类</option><option value="market">行情与基础数据</option><option value="news">财经资讯</option><option value="search">财经检索</option></select><button class="btn primary" onclick="srcFormOpen(null)">新增来源</button><button class="btn" onclick="srcManageRefresh()">刷新</button><button class="btn" id="srcCheckAllBtn" onclick="srcCheckAll()">全量探活</button><span class="hint">仅财经数据来源可在此登记；AI 模型与通知渠道在「AI 与通知」页维护，不计入来源目录。</span></div>';
 var ctl='<div class="src-health-ctl"><label class="src-check"><input class="ui-check" type="checkbox" id="srcHAuto" '+(auto?'checked':'')+'> 自动健康检查</label><label>检查间隔（秒）<input class="input" id="srcHInterval" type="number" min="60" max="86400" value="'+(st.interval_sec||300)+'"></label><button class="btn" onclick="srcHealthSave()">保存自动检查</button><span class="hint" id="srcHealthMeta">上次自动检查：'+esc(st.last_run||'--')+' · 可探测 '+fmt(h.checkable||0,0)+' 个来源 · 通用探活仅验证端点可达</span></div>';
 var table='<div class="table-wrap"><table class="v46table"><thead><tr><th>来源</th><th>分类</th><th>端点</th><th>健康</th><th>优先级</th><th>发布</th><th>用户可选</th><th>操作</th></tr></thead><tbody id="srcManageRows"></tbody></table></div>';
 var stream='<div id="srcHealthStream"></div>';
 panel.innerHTML=v46Section('财经数据来源注册表',toolbar+ctl+table,'仅行情、财经资讯、财经检索；新增 / 编辑 / 删除 / 测试 / 自动检查')+v46Section('健康检查流水',stream,'最近 20 次手动与自动探活');
 srcManageRenderRows();
 srcRenderHealthStream();
}
function srcManageFilter(v){srcManageState.q=(v||'').toLowerCase();srcManageRenderRows()}
function srcManageCat(v){srcManageState.cat=v||'all';srcManageRenderRows()}
function srcManageRefresh(){var p=$('v46panel-sources');if(p)srcManagePanel(p)}
function srcManageFiltered(){
 var q=srcManageState.q,cat=srcManageState.cat;
 return (srcManageState.items||[]).filter(function(s){
  if(!srcIsDataCat(s.category))return false;
  if(cat!=='all'&&s.category!==cat)return false;
  if(!q)return true;
  return (String(s.name||'')+' '+String(s.id||'')+' '+String(s.provider||'')).toLowerCase().indexOf(q)>=0;
 });
}
function srcManageRenderRows(){
 var tb=$('srcManageRows');if(!tb)return;var rows=srcManageFiltered();
 if(!rows.length){tb.innerHTML='<tr><td colspan="8" class="v46-empty">没有匹配的来源</td></tr>';return}
 tb.innerHTML=rows.map(function(s){
  var publish=s.publishable?'<button class="btn mini" onclick="srcTogglePublish(\''+esc(s.id)+'\','+(s.published?0:1)+')">'+(s.published?'下架':'发布')+'</button>':'<span class="src-pill">待接入</span>';
  var ops=publish+'<button class="btn mini" onclick="srcFormOpenById(\''+esc(s.id)+'\')">编辑</button>';
  if(s.testable)ops+='<button class="btn mini" onclick="srcTest(\''+esc(s.id)+'\',this)">测试</button>';
  if(!s.builtin)ops+='<button class="btn mini danger" onclick="srcDelete(\''+esc(s.id)+'\')">删除</button>';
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
 $('srcFormTitle').innerText=s?('编辑来源 · '+s.name):'登记财经数据来源';
 $('srcFormSub').innerText=s?(service?'服务通道仅可调整运营字段；AI 模型与通知不属于财经数据来源。':'内置来源的 ID、分类、Provider、端点与探活路径不可改；运营字段可改。'):'仅登记股市、金融、财经及影响这些数据变化的数据来源；AI 模型与通知属于服务通道，请在「AI 与通知」页维护。';
 srcFormCategoryScope(service);
 $('srcFId').value=s?s.id:'';$('srcFId').disabled=!!s;
 $('srcFCategory').value=s?s.category:'news';$('srcFCategory').disabled=!!s;
 $('srcFName').value=s?s.name:'';$('srcFProvider').value=s?s.provider:'';
 $('srcFEndpoint').value=s?(s.endpoint||''):'';$('srcFEndpoint').disabled=!!(s&&s.builtin);
 $('srcFProbePath').value=s?(s.probe_path||''):'';$('srcFProbePath').disabled=!!(s&&s.builtin);
 $('srcFStatus').value=s?(s.status||'active'):'active';
 $('srcFPriority').value=s?s.priority:100;$('srcFWeight').value=s?s.weight:1;
 $('srcFQuota').value=s?(s.quota_daily||0):0;$('srcFQuotaNote').value=s?(s.quota_note||''):'';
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
 var body={id:id,category:category,name:$('srcFName').value.trim(),provider:$('srcFProvider').value.trim(),endpoint:$('srcFEndpoint').value.trim(),probe_path:$('srcFProbePath').value.trim(),status:$('srcFStatus').value,priority:parseInt($('srcFPriority').value,10)||0,weight:parseFloat($('srcFWeight').value)||1,quota_daily:parseInt($('srcFQuota').value,10)||0,quota_note:$('srcFQuotaNote').value.trim(),published:$('srcFPublished').checked,user_selectable:$('srcFSelectable').checked};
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
async function srcLoadOverview(){
 try{var d=await api('/api/admin/sources/overview');var c=d.counts||{};var cats=c.categories||[];var sel=0;cats.forEach(function(x){sel+=Number(x.selectable)||0});
  if($('srcKTotal'))$('srcKTotal').innerText=c.total==null?'--':c.total;
  if($('srcKPublished'))$('srcKPublished').innerText=c.published==null?'--':c.published;
  if($('srcKSelectable'))$('srcKSelectable').innerText=sel;
  if($('srcKUnhealthy'))$('srcKUnhealthy').innerText=d.unhealthy==null?'--':d.unhealthy;
  var usage=d.usage_today||[];var calls=usage.reduce(function(n,x){return n+(Number(x.calls)||0)},0);if($('srcKCalls'))$('srcKCalls').innerText=fmt(calls,0);
  var market=d.market||{};var marketHTML='';if(market.source){var mbad=market.health!=='ok';marketHTML='<div class="src-health-row '+(mbad?'warn':'ok')+'"><span class="dot"></span><b>全市场快照 · '+esc(srcName(market.source))+' · '+fmt(market.universe||0,0)+' 只 · '+fmt(market.completeness||0,1)+'%</b><span class="lat">'+esc(market.as_of||'--')+'</span><span class="st">'+esc(mbad?'降级 / 备用源':'正常')+'</span></div>'}
  var health=d.gateway||[];if($('srcHealthList'))$('srcHealthList').innerHTML=marketHTML+(health.length?health.map(function(s){var bad=s.failures>0||s.cooldown_until||s.chart_failures>0;var cls=bad?'warn':(s.last_ok?'ok':'');return '<div class="src-health-row '+cls+'"><span class="dot"></span><b>'+esc(srcName(s.name))+'</b><span class="lat">'+(s.ewma_ms||0)+'ms</span><span class="st">'+esc(bad?(s.last_error?'有失败':'冷却中'):(s.last_ok?'正常':'待探测'))+'</span></div>'}).join(''):'');if(!marketHTML&&!health.length&&$('srcHealthList'))$('srcHealthList').innerHTML='<div class="src-empty">暂无行情源状态</div>';
  if($('srcUsageBars'))$('srcUsageBars').innerHTML=usage.length?usage.slice(0,8).map(function(x){var n=Number(x.calls)||0,total=calls||1,p=Math.max(2,Math.round(n/total*100));return '<div class="bar-row"><span>'+esc(x.name||x.source_id)+'</span><div class="bar-track"><div class="bar-fill" style="width:'+p+'%"></div></div><span class="bar-num">'+fmt(n,0)+'</span></div>'}).join(''):'<div class="src-empty">今天暂无来源调用记录</div>';
  if($('srcUsageNote'))$('srcUsageNote').innerText='今日合计 '+fmt(calls,0)+' 次 · 行情源为平台统一调用 · 服务通道 '+fmt((d.service_counts||{}).total||0,0)+' 个（AI/通知，不计入数据来源）'+(d.last_quote&&d.last_quote.source?(' · 最近行情 '+srcName(String(d.last_quote.source).split(',')[0])):'');
  var runs=d.recent_runs||[];if($('srcRecentRuns'))$('srcRecentRuns').innerHTML=runs.length?v46Table(['ID','类型','状态','进度','消息','开始','结束'],runs,function(x){return '<tr><td class="mono">#'+x.id+'</td><td>'+esc(x.type)+'</td><td>'+v46StatusBadge(x.status)+'</td><td class="mono">'+(x.progress||0)+'/'+(x.total||0)+'</td><td>'+esc(v46Clip(x.message||'--',80))+'</td><td class="mono">'+esc(fmtTime(x.started_at))+'</td><td class="mono">'+esc(fmtTime(x.finished_at))+'</td></tr>'}):'<div class="src-empty">暂无同步任务</div>';
 }catch(e){if($('srcHealthList'))$('srcHealthList').innerHTML='<div class="v46-empty" style="color:#ff9ba5">'+esc(e.message)+'</div>'}
}
async function srcQuotesPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载行情链路…</div>';
 try{var d=await api('/api/admin/sources/quotes');var rows=d.sources||[];var q=d.quality||{};var qs=q.items||[];
  var html='<div class="src-kpis"><div><span>行情源</span><b>'+rows.length+'</b></div><div><span>日线覆盖</span><b>'+fmt(q.total_bars||0,0)+'</b></div><div><span>最新日线</span><b style="font-size:14px">'+esc(q.latest_date||'--')+'</b></div><div><span>缺失股票</span><b class="'+(q.missing_codes?'warn':'ok')+'">'+fmt(q.missing_codes||0,0)+'</b></div></div>';
  html+=v46Section('平台行情源（用户不可切换）',v46Table(['来源','Provider','健康','延迟','优先级','发布','操作'],rows,function(s){return '<tr><td><b>'+esc(s.name)+'</b><div class="code">'+esc(s.id)+'</div></td><td class="mono">'+esc(s.provider)+'</td><td>'+srcHealthBadge(s.health)+'</td><td class="mono">'+(s.latency_ms||0)+'ms</td><td class="mono">'+esc(s.priority)+'</td><td>'+(s.published?'<span class="src-pill ok">已发布</span>':'<span class="src-pill danger">已下架</span>')+'</td><td><div class="src-row-actions"><button class="btn mini" onclick="srcTogglePublish(\''+esc(s.id)+'\','+(s.published?0:1)+')">'+(s.published?'下架':'发布')+'</button><button class="btn mini" onclick="srcEditPriority(\''+esc(s.id)+'\','+s.priority+')">优先级</button></div></td></tr>'}),'共 '+rows.length+' 个行情源 · EWMA 延迟由网关实时维护');
  html+=v46Section('日线落库来源',qs.length?v46Table(['来源','K 线数','覆盖股票','最早','最新'],qs,function(x){return '<tr><td class="mono">'+esc(x.source||'未标记')+'</td><td class="mono">'+fmt(x.bars,0)+'</td><td class="mono">'+fmt(x.codes,0)+'</td><td class="mono">'+esc(x.first_date||'--')+'</td><td class="mono">'+esc(x.last_date||'--')+'</td></tr>'}):'<div class="src-empty">暂无日线数据</div>');
  html+=v46Section('网关实时快照',v46Table(['来源','EWMA','失败','冷却至','最近成功','最近错误'],(d.gateway||[]),function(s){return '<tr><td>'+esc(srcName(s.name))+'</td><td class="mono">'+(s.ewma_ms||0)+'ms</td><td class="mono">'+(s.failures||0)+'</td><td class="mono">'+esc(s.cooldown_until||'--')+'</td><td class="mono">'+esc(s.last_ok||'--')+'</td><td>'+esc(v46Clip(s.last_error||'--',80))+'</td></tr>'}));
  panel.innerHTML=html;
 }catch(e){v46Error(panel,e)}
}
async function srcEntitlementsPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载用户授权…</div>';
 try{var d=await api('/api/admin/sources/entitlements');var rows=d.items||[];
  panel.innerHTML='<div class="src-kpis"><div><span>会员</span><b>'+fmt(d.total||0,0)+'</b></div><div><span>已选资讯来源用户</span><b>'+rows.filter(function(x){return Number(x.news_prefs)>0}).length+'</b></div><div><span>已选检索来源用户</span><b>'+rows.filter(function(x){return Number(x.search_prefs)>0}).length+'</b></div><div><span>今日来源调用</span><b>'+fmt(rows.reduce(function(n,x){return n+(Number(x.calls_today)||0)},0),0)+'</b></div></div>'+v46Section('用户授权与配额（首版只读）',rows.length?v46Table(['用户','状态','资讯选择','检索选择','今日调用'],rows,function(x){return '<tr><td><b>'+esc(x.nickname||x.username)+'</b><div class="code">@'+esc(x.username)+' · #'+x.user_id+'</div></td><td>'+v46Badge(x.status==='active'?'正常':'禁用',x.status==='active'?'ok':'danger')+'</td><td class="mono">'+(x.news_prefs||0)+' 项</td><td class="mono">'+(x.search_prefs||0)+' 项</td><td class="mono">'+fmt(x.calls_today||0,0)+'</td></tr>'}):'<div class="src-empty">暂无会员</div>',esc(d.quota_note||''));
 }catch(e){v46Error(panel,e)}
}
async function srcRunsPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载同步任务…</div>';
 try{var d=await api('/api/admin/sources/runs?limit=50');var rows=d.items||[];
  var last=rows.filter(function(x){return x.type==='market_sync'&&(x.status==='success'||x.status==='failed')})[0];
  panel.innerHTML='<div class="src-kpis"><div><span>任务总数</span><b>'+rows.length+'</b></div><div><span>最近同步状态</span><b style="font-size:14px">'+(last?esc(last.status):'--')+'</b></div><div><span>最近同步结果</span><b style="font-size:13px">'+(last?esc(v46Clip(last.result_json||last.message||'--',40)):'--')+'</b></div><div><span>数据动作</span><b style="font-size:13px">同步行情 / 日历 / 公司行为</b></div></div>'+v46Section('同步任务流水',rows.length?v46Table(['ID','类型','状态','进度','消息','创建人','开始','结束'],rows,function(x){return '<tr><td class="mono">#'+x.id+'</td><td>'+esc(x.type)+'</td><td>'+v46StatusBadge(x.status)+'</td><td class="mono">'+(x.progress||0)+'/'+(x.total||0)+'</td><td>'+esc(v46Clip(x.message||'--',100))+'</td><td>'+esc(x.created_by||'--')+'</td><td class="mono">'+esc(fmtTime(x.started_at))+'</td><td class="mono">'+esc(fmtTime(x.finished_at))+'</td></tr>'}):'<div class="src-empty">暂无任务</div>','市场同步任务复用既有 admin_jobs，不在本页重复触发');
 }catch(e){v46Error(panel,e)}
}
async function srcRegistryRows(cat){var d=await api('/api/admin/sources/registry?category='+encodeURIComponent(cat));return d.items||[]}
function srcRegistryTable(rows,cat){return v46Table(['来源','Provider','健康','优先级','发布','用户可选','操作'],rows,function(s){return '<tr><td><b>'+esc(s.name)+'</b><div class="code">'+esc(s.id)+(s.builtin?'':' · 自定义')+'</div></td><td class="mono">'+esc(s.provider||'--')+'</td><td>'+srcHealthBadge(s.health,s.testable)+'</td><td class="mono">'+esc(s.priority)+'</td><td>'+(s.published?'<span class="src-pill ok">已发布</span>':'<span class="src-pill danger">已下架</span>')+'</td><td>'+(s.user_selectable?'<span class="src-pill ok">可选</span>':'<span class="src-pill">锁定</span>')+'</td><td><div class="src-row-actions">'+(s.publishable?'<button class="btn mini" onclick="srcTogglePublish(\''+esc(s.id)+'\','+(s.published?0:1)+')">'+(s.published?'下架':'发布')+'</button>':'<span class="src-pill">待接入</span>')+'<button class="btn mini" onclick="srcFormOpenById(\''+esc(s.id)+'\')">编辑</button>'+(s.testable?'<button class="btn mini" onclick="srcTest(\''+esc(s.id)+'\',this)">测试</button>':'')+'</div></td></tr>'})}
async function srcNewsPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载财经资讯与检索来源…</div>';
 try{var n=await srcRegistryRows('news');var s=await srcRegistryRows('search');
  panel.innerHTML=v46Section('财经资讯来源',srcRegistryTable(n,'news'),'用户可在已发布范围内选择优先/备用；内容限定股市、金融、财经及影响这些数据变化的信息')+v46Section('财经检索来源',srcRegistryTable(s,'search'),'商业 provider 首版仅注册，未接入调用；P1 配置密钥后开放选择，检索范围限定财经');
 }catch(e){v46Error(panel,e)}
}
async function srcAIPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载 AI 与通知服务通道…</div>';
 try{var l=await srcRegistryRows('llm');var n=await srcRegistryRows('notify');
  panel.innerHTML='<div class="src-note"><span class="src-pill warn">服务通道</span><div><b>非数据来源</b><span>AI 模型与通知渠道不参与财经数据来源计数；数据来源目录仅保留行情、财经资讯与财经检索。</span></div></div>'+v46Section('AI 模型服务',srcRegistryTable(l,'llm'),'平台模型统一配置；用户个人模型在用户端「AI 模型」维护')+v46Section('通知服务',srcRegistryTable(n,'notify'),'首版渠道由平台统一管理，用户个人渠道在 v4.8.1 开放')+'<p class="hint">本页只展示服务注册与发布状态；模型密钥、SMTP 密码等敏感配置不在这里回显。</p>';
 }catch(e){v46Error(panel,e)}
}
async function srcQualityPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载质量与配置…</div>';
 try{var d=await api('/api/admin/sources/quality');var q=d.quality||{};var rows=q.items||[];var cats=q.categories||[];
  var body='<div class="src-kpis"><div><span>数据来源</span><b>'+fmt(q.source_count||0,0)+'</b></div><div><span>日线总数</span><b>'+fmt(q.total_bars||0,0)+'</b></div><div><span>最新日线</span><b style="font-size:14px">'+esc(q.latest_date||'--')+'</b></div><div><span>缺失股票</span><b class="'+(q.missing_codes?'warn':'ok')+'">'+fmt(q.missing_codes||0,0)+'</b></div></div>';
  body+=v46Section('分类发布状态',v46Table(['分类','总数','已发布'],cats,function(x){return '<tr><td>'+esc(srcCatName(x.category))+'</td><td class="mono">'+fmt(x.total,0)+'</td><td class="mono">'+fmt(x.published,0)+'</td></tr>'}),'schema 9 · 仅财经数据来源；服务通道 '+fmt(q.service_count||0,0)+' 个（AI/通知，不计入）');
  body+=v46Section('日线来源质量',rows.length?v46Table(['来源','K 线数','覆盖股票','最早','最新'],rows,function(x){return '<tr><td class="mono">'+esc(x.source||'未标记')+'</td><td class="mono">'+fmt(x.bars,0)+'</td><td class="mono">'+fmt(x.codes,0)+'</td><td class="mono">'+esc(x.first_date||'--')+'</td><td class="mono">'+esc(x.last_date||'--')+'</td></tr>'}):'<div class="src-empty">暂无日线数据</div>');
  body+=v46Section('质量配置（只读预览）','<div class="src-note"><span class="src-pill warn">P1</span><div><b>质量规则与自动修复</b><span>多源一致性、交易日缺口、异常 OHLC、自动修复在 v4.8.1 开放；首版只暴露覆盖与缺失，不在本页改数据。</span></div></div>');
  panel.innerHTML=body;
 }catch(e){v46Error(panel,e)}
}
async function eligTab(tab,btn){
 state.eligTab=tab||'policy';
 document.querySelectorAll('#eligTabs .v46-tab').forEach(function(b){b.classList.toggle('on',b.getAttribute('data-tab')===state.eligTab)});
 if(btn){btn.classList.add('on')}
 var panel=$('eligPanel'); if(!panel)return;
 if(state.eligTab==='policy')return eligPolicyPanel(panel);
 if(state.eligTab==='users')return eligUsersPanel(panel);
 return eligEventsPanel(panel);
}
async function eligPolicyPanel(panel){
 panel.innerHTML='<div class="v46-empty">加载资格策略…</div>';
 try{
  var d=await api('/api/admin/eligibility/policy');var p=d.policy||{};var caps=p.experience_days||{};var assets=p.min_assets_20d||{};var quiz=p.require_quiz||{};
  var rows=[{k:'board_gem',n:'创业板'},{k:'board_star',n:'科创板'},{k:'board_bse',n:'北交所'},{k:'st',n:'ST / *ST'}];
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
  var caps=['board_gem','board_star','board_bse','st'];var exp={},assets={},quiz={};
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
   var caps=x.capabilities||{};var labels=['board_gem','board_star','board_bse','st'];
   var pills=labels.map(function(k){var v=caps[k]||{};var ok=v.allowed;return '<span class="src-pill '+(ok?'ok':'danger')+'">'+esc(v.label||k)+'</span>'}).join(' ');
   return '<tr><td><b>'+esc(x.username)+'</b><div class="code">'+esc(x.nickname||'')+' · #'+x.user_id+'</div></td><td class="mono">¥'+fmt((x.current||{}).assets_20d,0)+'</td><td class="mono">'+fmt((x.current||{}).experience_days,0)+' 天</td><td>'+pills+'</td><td>'+(x.restricted?'<span class="src-pill warn">受限</span>':'<span class="src-pill ok">正常</span>')+'</td><td><button class="btn mini" onclick="eligGrant('+x.user_id+')">授予</button><button class="btn mini" onclick="eligRevoke('+x.user_id+')">撤销</button><button class="btn mini" onclick="eligEventsFor('+x.user_id+')">流水</button></td></tr>';
  }).join('');
  panel.innerHTML=kpis+v46Section('用户授权',rows?'<div class="table-wrap"><table><thead><tr><th>用户</th><th>20 日日均</th><th>交易经验</th><th>板块资格</th><th>状态</th><th>操作</th></tr></thead><tbody>'+rows+'</tbody></table></div>':'<div class="src-empty">暂无用户</div>','授予/撤销均记录原因、有效期、操作人和审计流水；已持仓资格失效自动转为仅可卖出');
 }catch(e){v46Error(panel,e)}
}
function eligAskCap(){var v=prompt('资格类型：board_gem / board_star / board_bse / st','board_gem');return v?String(v).trim():''}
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

(async function(){try{var s=await api('/api/admin/session');if(!s.authenticated)return;$('loginPane').classList.add('hidden');$('consolePane').classList.remove('hidden');await bootConsole()}catch(e){$('loginPane').classList.remove('hidden')}})();

</script>
<script>{{UIKIT_JS}}</script>
</body>
</html>`
