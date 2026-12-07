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
.side{background:#091524e6;border-right:1px solid var(--line);padding:22px 14px;display:flex;flex-direction:column;gap:7px;min-width:0}
.side .brand{margin:0 8px 22px}.side .mark{width:34px;height:34px;font-size:16px;border-radius:9px}.side h1{font-size:16px}
.side .tag{color:var(--acc);font:9px var(--mono);letter-spacing:.14em;margin:0 9px 18px}
.nav{display:flex;align-items:center;gap:9px;padding:10px 11px;border-radius:9px;color:#9fb6cd;font-size:13px;border:1px solid transparent}
.nav:hover{background:#10263a;color:#e5f4ff}.nav.on{background:#11352f;border-color:#246157;color:#8cf3d9}
.nav .ico{width:18px;height:18px;display:flex;align-items:center;justify-content:center;color:var(--acc)}.nav .ico svg{width:18px;height:18px;display:block}.side .spacer{flex:1}
.side .meta{color:#5d7891;font:10px var(--mono);line-height:1.8;padding:9px}
.main{padding:26px 30px;max-width:1400px;width:100%;min-width:0}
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
.status-list{display:grid;grid-template-columns:150px 1fr;gap:0;font-size:12px}.status-list div{padding:8px 0;border-bottom:1px solid #14283d}
.status-list b{color:#7f9bb5;font-weight:400}.mono{font-family:var(--mono);font-size:11px;color:#b8d5ec}
.audit-item{display:flex;gap:10px;padding:8px 0;border-bottom:1px solid #14283d;font-size:11px;color:#9fb6cd}
.audit-item time{color:#5f7c96;font-family:var(--mono);white-space:nowrap}.audit-item b{color:#c7e9ff;font-weight:500}
.field-row{display:grid;grid-template-columns:1fr 1fr;gap:13px}.field{margin-top:9px}
.field label{margin:0 0 6px}.field .input{padding:9px 10px;font-size:12px}
.toast{position:fixed;right:22px;bottom:22px;background:#102b3d;border:1px solid #2e6a69;color:#bff8e9;padding:11px 14px;border-radius:9px;font-size:12px;z-index:9;box-shadow:0 10px 30px #0008}
.toast.err{border-color:#73313b;color:#ffb3bb;background:#2b151b}
@media(max-width:900px){#consolePane{grid-template-columns:1fr}.side{display:flex;flex-direction:row;overflow:auto;padding:10px;align-items:center;width:100%;min-width:0}.side .brand,.side .tag,.side .meta,.side .spacer{display:none}.nav{white-space:nowrap;flex:0 0 auto}.main{padding:18px}.grid{grid-template-columns:repeat(2,1fr)}.user-summary{grid-template-columns:repeat(2,1fr)}}
@media(max-width:560px){.grid{grid-template-columns:1fr}.field-row{grid-template-columns:1fr}.top{display:block}.top-actions{margin-top:12px;justify-content:flex-start}.user-toolbar .input,.user-toolbar .input.search{min-width:0;width:100%}.drawer-body{padding:16px}.drawer-head{padding:16px}.drawer-stats{grid-template-columns:1fr 1fr}}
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
    <div class="nav" data-view="operations" onclick="showView('operations')"><span class="ico"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 7h-5V2"/><path d="M20 7a8 8 0 0 0-14.9 2.5"/><path d="M4 17h5v5"/><path d="M4 17a8 8 0 0 0 14.9-2.5"/></svg></span>结算与同步</div>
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

    <section class="view" id="view-operations">
      <div class="grid" style="grid-template-columns:1fr 1fr">
        <div class="card"><h3><span class="dot"></span>榜单结算</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">按当前交易日结算排行榜。操作会写入审计日志。</p><button class="btn primary" id="settleBtn" onclick="runSettle()">立即结算今日榜单</button><div id="settleMsg" class="mono" style="margin-top:12px"></div></div>
        <div class="card"><h3><span class="dot"></span>行情 / 日历 / 分红同步</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">从行情源拉取候选池日线、交易日历和公司行为。同步可能需要较长时间。</p><button class="btn" id="syncBtn" onclick="runSync()">开始同步</button><div id="syncMsg" class="mono" style="margin-top:12px"></div></div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>数据备份</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">打包 data 目录为 ZIP。备份文件只在管理端下载。</p><button class="btn" id="backupBtn" onclick="makeBackup()">生成并下载备份</button><span class="mono" id="backupMsg" style="margin-left:12px"></span></div>
    </section>

    <section class="view" id="view-system">
      <div class="grid" style="grid-template-columns:1fr 1fr">
        <div class="card"><h3><span class="dot"></span>服务状态</h3><div class="status-list" id="statusList"><div><b>状态</b><span>加载中…</span></div></div></div>
        <div class="card"><h3><span class="dot"></span>全局自动调度</h3><p style="color:#8ca3bd;font-size:12px;line-height:1.8">该配置影响后台调度；玩家端的 AI 自主权限仍在用户设置中单独控制。</p>
          <div class="field"><label>自动执行</label><select class="input" id="autoEnabled"><option value="false">关闭</option><option value="true">开启</option></select></div>
          <div class="field-row"><div class="field"><label>执行间隔（分钟）</label><input class="input" id="autoInterval" type="number" min="5" max="240"></div><div class="field"><label>仅交易日</label><select class="input" id="autoDays"><option value="true">是</option><option value="false">否</option></select></div></div>
          <button class="btn primary" style="margin-top:14px" onclick="saveAutoConfig()">保存调度配置</button><span class="mono" id="configMsg" style="margin-left:10px"></span>
        </div>
      </div>
      <div class="card mt"><h3><span class="dot"></span>安全边界</h3><div class="status-list"><div><b>入口</b><span class="mono">/admin（当前页面）</span></div><div><b>用户入口</b><span class="mono">/（独立玩家端）</span></div><div><b>管理令牌</b><span class="mono">独立签名 · 仅管理 API 可用</span></div><div><b>敏感配置</b><span class="mono">GET 已脱敏；空值/掩码不会覆盖服务端密钥</span></div><div><b>登录限流</b><span class="mono">5 次失败锁定 15 分钟</span></div><div><b>审计范围</b><span class="mono">全站最近 200 条</span></div><div><b>最后管理员</b><span class="mono">禁止禁用或降级最后一名启用管理员</span></div></div></div>
    </section>
  </main>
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
var state={users:[], view:'overview', userPage:1, userPageSize:10, editing:null, detail:null, editAvatar:'a1', scroll:{}};
var VIEWS=['overview','users','operations','system'];
var UI_STATE_KEY='agl_admin_ui_v1';
if('scrollRestoration' in history)history.scrollRestoration='manual';
function readUiState(){try{var s=JSON.parse(sessionStorage.getItem(UI_STATE_KEY)||'{}');return s&&typeof s==='object'?s:{}}catch(e){return{}}}
function scrollTop(){return window.pageYOffset||document.documentElement.scrollTop||document.body.scrollTop||0}
var uiSaveTimer=0;
function saveUiState(){try{var s=readUiState();s.view=state.view;s.scroll=state.scroll||{};s.userPage=state.userPage||1;s.userPageSize=state.userPageSize||10;if($('userSearch')){s.userSearch=$('userSearch').value||'';s.userStatus=$('userStatus').value||'all';s.userRisk=$('userRisk').value||'all';s.userMode=$('userMode').value||'all';s.userSort=$('userSort').value||'recent'}sessionStorage.setItem(UI_STATE_KEY,JSON.stringify(s))}catch(e){}}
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
function showView(v,skipRefresh,skipSave){if(VIEWS.indexOf(v)<0)v='overview';if(!skipSave&&state.view&&state.view!==v)rememberScroll();var switched=state.view!==v;state.view=v;document.querySelectorAll('.nav').forEach(function(n){n.classList.toggle('on',n.dataset.view===v)});document.querySelectorAll('.view').forEach(function(s){s.classList.toggle('on',s.id==='view-'+v)});var map={overview:['运营概览','系统状态、用户规模与最近管理动作。'],users:['用户管理','筛选、编辑账号资料、重置密码与查看资产/交易明细。'],operations:['结算与同步','手动触发榜单结算、行情同步和备份。'],system:['系统与配置','服务状态、全局调度与管理端安全边界。']};$('viewTitle').innerText=map[v][0];$('viewDesc').innerText=map[v][1];if(!skipRefresh)refreshCurrent();if(!skipSave){if(switched){var y=Number((state.scroll||{})[v])||0;requestAnimationFrame(function(){window.scrollTo(0,y)})}else{state.scroll[v]=scrollTop()}saveUiState()}}
async function bootConsole(){var saved=readUiState();state.scroll=saved.scroll&&typeof saved.scroll==='object'?saved.scroll:{};applySavedUserPrefs(saved);try{await loadStats();await loadUsers();await loadAudit();await loadStatus();await loadConfig()}catch(e){toast(e.message,true)}var v=VIEWS.indexOf(saved.view)>=0?saved.view:'overview';showView(v,true,true);restoreScroll(v)}
function refreshCurrent(){if(state.view==='overview'){loadStats();loadAudit();loadStatus()}else if(state.view==='users'){loadUsers()}else if(state.view==='operations'){loadStatus()}else if(state.view==='system'){loadStatus();loadConfig()}}
async function loadStats(){try{var s=await api('/api/admin/stats');$('kUsers').innerText=s.users==null?'--':s.users;$('kCalendar').innerText=s.calendar==null?'--':s.calendar;$('kActions').innerText=s.actions==null?'--':s.actions;var st=await api('/api/admin/status');$('kVersion').innerText='v'+(st.version||'--');var src=[];if(st.quote_source_tencent)src.push('腾讯');if(st.quote_source_sina)src.push('新浪');$('kQuote').innerText=src.length?('行情源：'+src.join(' + ')):'行情源未知';renderStatus(st)}catch(e){toast(e.message,true)}}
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
async function loadStatus(){try{var s=await api('/api/admin/status');renderStatus(s)}catch(e){$('statusList').innerHTML='<div><b>状态</b><span style="color:#ff9ba5">'+esc(e.message)+'</span></div>'}}
function renderStatus(s){if(!s)return;var rows=[['服务状态',s.server||'unknown'],['版本',s.version||'--'],['运行时长',s.uptime||'--'],['数据库',s.db||'--'],['腾讯行情',s.quote_source_tencent?'可用':'不可用'],['新浪行情',s.quote_source_sina?'可用':'不可用'],['LLM',s.llm?'已启用':'未启用'],['自动调度',s.auto_execute?'已开启':'已关闭']];$('statusList').innerHTML=rows.map(function(x){return '<div><b>'+esc(x[0])+'</b><span class="mono">'+esc(x[1])+'</span></div>'}).join('')}
async function loadConfig(){try{var c=await api('/api/admin/config');var ae=c.auto_execute||{};$('autoEnabled').value=ae.enabled?'true':'false';$('autoInterval').value=ae.interval_minutes||30;$('autoDays').value=ae.trading_days_only===false?'false':'true'}catch(e){setMsg('configMsg',e.message,true)}}
async function saveAutoConfig(){try{var c=await api('/api/admin/config');c.auto_execute=c.auto_execute||{};c.auto_execute.enabled=$('autoEnabled').value==='true';c.auto_execute.interval_minutes=Math.max(5,Math.min(240,parseInt($('autoInterval').value,10)||30));c.auto_execute.trading_days_only=$('autoDays').value==='true';await api('/api/admin/config',{method:'POST',body:c});setMsg('configMsg','已保存并热更新',false);toast('调度配置已保存')}catch(e){setMsg('configMsg',e.message,true);toast(e.message,true)}}
async function runSettle(){if(!confirm('确认结算今日榜单？'))return;var b=$('settleBtn');b.disabled=true;b.innerText='结算中…';setMsg('settleMsg','正在结算…',false);try{var r=await api('/api/admin/settle',{method:'POST'});setMsg('settleMsg','结算完成：'+(r.settled==null?'--':r.settled)+' 人',false);toast('结算完成');await loadStats()}catch(e){setMsg('settleMsg',e.message,true)}finally{b.disabled=false;b.innerText='立即结算今日榜单'}}
async function runSync(){if(!confirm('确认同步行情、交易日历与公司行为？'))return;var b=$('syncBtn');b.disabled=true;b.innerText='同步中…';setMsg('syncMsg','同步进行中，可能需要较长时间…',false);try{var r=await api('/api/admin/sync',{method:'POST'});setMsg('syncMsg',r.pending?'同步仍在后台进行':('完成：'+r.codes+' 支 / '+r.bars+' 根 / 公司行为 '+r.actions),false);toast('同步完成')}catch(e){setMsg('syncMsg',e.message,true)}finally{b.disabled=false;b.innerText='开始同步'}}
async function makeBackup(){var b=$('backupBtn');b.disabled=true;b.innerText='生成中…';setMsg('backupMsg','正在打包…',false);try{var r=await api('/api/admin/backup',{method:'POST'});var resp=await fetch('/api/admin/backup/download?file='+encodeURIComponent(r.file),{credentials:'same-origin'});if(!resp.ok)throw new Error('下载失败 HTTP '+resp.status);var blob=await resp.blob();var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download=r.file;a.click();setTimeout(function(){URL.revokeObjectURL(a.href)},1000);setMsg('backupMsg','已生成：'+r.file,false);toast('备份已下载')}catch(e){setMsg('backupMsg',e.message,true);toast(e.message,true)}finally{b.disabled=false;b.innerText='生成并下载备份'}}
(async function(){try{await api('/api/admin/status');$('loginPane').classList.add('hidden');$('consolePane').classList.remove('hidden');await bootConsole()}catch(e){$('loginPane').classList.remove('hidden')}})();
</script>
</body>
</html>`
