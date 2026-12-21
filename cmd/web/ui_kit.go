package main

// uiKitCSS 是管理端与用户端共用的唯一组件样式源。
// 约束：新增或修改页面时，表单控件、按钮、标签、卡片必须复用这里的组件类与尺寸，
// 页面内只允许写布局和业务色，不得再覆盖控件高度、内边距、字号、圆角。
const uiKitCSS = `
/* ===== AI股灵 UI Kit v1 · 全站组件统一 ===== */
:root{
  --ui-font:"Microsoft YaHei","PingFang SC",Arial,sans-serif;
  --ui-mono:"Cascadia Code","SFMono-Regular",Consolas,monospace;
  --ui-font-size:12px;
  --ui-control-h:36px;
  --ui-control-h-sm:30px;
  --ui-control-h-xs:26px;
  --ui-radius:9px;
  --ui-radius-sm:7px;
  --ui-radius-xs:6px;
  --ui-radius-card:14px;
  --ui-line:#28425f;
  --ui-line-soft:#1d3550;
  --ui-surface:#081421;
  --ui-surface-2:#0b1b2b;
  --ui-text:#e7f0ff;
  --ui-muted:#8ca3bd;
  --ui-dim:#607992;
  --ui-accent:var(--acc,var(--cyan,#35d7b5));
  --ui-accent-2:var(--acc2,var(--blue,#7aa7ff));
  --ui-accent-ink:#041815;
  --ui-danger:var(--danger,var(--up,#ff6b7a));
  --ui-warn:var(--warn,var(--gold,#ffbf69));
  --ui-primary-a:var(--acc,var(--cyan,#35d7b5));
  --ui-primary-b:var(--acc2,var(--blue,#22aaa0));
  --ui-focus-ring:color-mix(in srgb,var(--ui-accent) 22%,transparent);
  --ui-control-bg:#081421;
  --ui-control-bg-soft:#091725;
  --ui-btn-bg:#12283d;
  --ui-btn-bg-hover:#17344c;
  --ui-ghost-bg:#0d1f30;
  --ui-shadow:0 18px 50px #0008;
}
button,input,select,textarea{font-family:var(--ui-font)}
button{font-size:var(--ui-font-size)}
/* 可点击元素统一手形光标：导航、页签、按钮、链接类控件 */
a,button,.btn,.nav,.nav-item,.v46-tab,.set-tabs button,.tabs button,.tf-tabs button,.dock-tabs button,.inspector-tabs button,.log-cats button,.seg button,.avatar-opt,.theme-tile{cursor:pointer}

/* 文本、数字、日期、搜索、下拉、多行文本：统一 36px 高、9px 圆角、12px 字 */
.input,
input:not([type="checkbox"]):not([type="radio"]):not([type="hidden"]):not([type="range"]):not([type="file"]):not([type="color"]),
select,
textarea{
  box-sizing:border-box;
  width:100%;
  height:var(--ui-control-h)!important;
  min-height:var(--ui-control-h)!important;
  padding:0 11px!important;
  border:1px solid var(--ui-line)!important;
  border-radius:var(--ui-radius)!important;
  background-color:var(--ui-control-bg)!important;
  color:var(--ui-text)!important;
  font-size:var(--ui-font-size)!important;
  font-weight:500!important;
  line-height:1.35!important;
  letter-spacing:0;
  outline:none;
  box-shadow:none!important;
  vertical-align:middle;
  transition:border-color .16s,box-shadow .16s,background .16s;
}
textarea,
textarea.input{
  height:auto!important;
  min-height:78px!important;
  padding:9px 11px!important;
  line-height:1.55!important;
  resize:vertical;
}
select{
  appearance:none;
  -webkit-appearance:none;
  padding-right:34px!important;
  background-color:var(--ui-control-bg)!important;
  background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='6' viewBox='0 0 10 6'%3E%3Cpath d='M1 1l4 4 4-4' fill='none' stroke='%238ca3bd' stroke-width='1.4' stroke-linecap='round'/%3E%3C/svg%3E");
  background-repeat:no-repeat;
  background-position:right 11px center;
  background-size:10px 6px;
  cursor:pointer;
}
select option{background:var(--ui-surface);color:var(--ui-text)}
input[type="date"],input[type="time"],input[type="datetime-local"]{color-scheme:dark}
input[type="date"]::-webkit-calendar-picker-indicator,
input[type="time"]::-webkit-calendar-picker-indicator,
input[type="datetime-local"]::-webkit-calendar-picker-indicator{filter:invert(.8);opacity:.7;cursor:pointer}
input[type="number"]{appearance:textfield;-moz-appearance:textfield}
input[type="number"]::-webkit-inner-spin-button,
input[type="number"]::-webkit-outer-spin-button{-webkit-appearance:none;margin:0}
.input:focus,
input:not([type="checkbox"]):not([type="radio"]):not([type="hidden"]):not([type="range"]):not([type="file"]):not([type="color"]):focus,
select:focus,
textarea:focus{
  border-color:var(--ui-accent)!important;
  background-color:var(--ui-surface)!important;
  box-shadow:0 0 0 3px var(--ui-focus-ring)!important;
}
::placeholder{color:var(--ui-dim)!important;opacity:1}
.input:disabled,input:disabled,select:disabled,textarea:disabled{opacity:.55;cursor:not-allowed}
.number-field .input,.sys-cfg-num .input{padding-right:40px!important}

/* 复选框：全站统一 16px 自定义方框，不再混用浏览器原生样式 */
input[type="checkbox"]{
  appearance:none!important;
  -webkit-appearance:none!important;
  box-sizing:border-box!important;
  width:16px!important;
  height:16px!important;
  min-height:16px!important;
  padding:0!important;
  margin:0!important;
  border:1px solid #2a5570!important;
  border-radius:4px!important;
  background:var(--ui-control-bg)!important;
  display:inline-grid!important;
  place-items:center;
  vertical-align:-3px;
  flex:0 0 auto;
  cursor:pointer;
  box-shadow:none!important;
}
input[type="checkbox"]:hover{border-color:var(--ui-accent)!important}
input[type="checkbox"]:checked{
  background:var(--ui-accent)!important;
  border-color:var(--ui-accent)!important;
  box-shadow:0 0 0 2px var(--ui-focus-ring)!important;
}
input[type="checkbox"]:checked::after{
  content:""!important;
  position:static!important;
  left:auto!important;
  top:auto!important;
  width:4px!important;
  height:8px!important;
  margin-top:-2px!important;
  border:solid var(--ui-accent-ink)!important;
  border-width:0 2px 2px 0!important;
  transform:rotate(45deg)!important;
}
.sys-cfg-check input[type="checkbox"]:checked::after,
.src-form .src-check input[type="checkbox"]:checked::after,
.src-user-item input[type="checkbox"]:checked::after{
  content:""!important;
  position:static!important;
  left:auto!important;
  top:auto!important;
  width:4px!important;
  height:8px!important;
  margin-top:-2px!important;
  border:solid var(--ui-accent-ink)!important;
  border-width:0 2px 2px 0!important;
  transform:rotate(45deg)!important;
}

/* 按钮：标准 36px；紧凑 30px；mini 26px；同一组件只允许这三种尺寸 */
.btn,.btn-primary,.btn-ghost,.btn-danger,button.btn{
  box-sizing:border-box;
  display:inline-flex;
  align-items:center;
  justify-content:center;
  gap:6px;
  height:var(--ui-control-h)!important;
  min-height:var(--ui-control-h)!important;
  padding:0 14px!important;
  border:1px solid var(--ui-line)!important;
  border-radius:var(--ui-radius)!important;
  background:var(--ui-btn-bg)!important;
  color:var(--ui-text)!important;
  font-size:var(--ui-font-size)!important;
  font-weight:600!important;
  line-height:1!important;
  letter-spacing:0!important;
  text-decoration:none;
  white-space:nowrap;
  cursor:pointer;
  box-shadow:none;
  transition:background .16s,border-color .16s,filter .16s,transform .12s;
}
.btn:hover,.btn-primary:hover,.btn-ghost:hover,.btn-danger:hover,button.btn:hover{background:var(--ui-btn-bg-hover)!important;border-color:#4e769b!important}
.btn:active,.btn-primary:active,.btn-ghost:active,.btn-danger:active,button.btn:active{transform:translateY(1px)}
.btn.primary,.btn-primary,button.btn.primary,button.btn-primary{
  border-color:transparent!important;
  background:linear-gradient(135deg,var(--ui-primary-a),var(--ui-primary-b))!important;
  color:var(--ui-accent-ink)!important;
  font-weight:700!important;
  box-shadow:0 8px 24px var(--ui-focus-ring)!important;
}
.btn.primary:hover,.btn-primary:hover,button.btn.primary:hover,button.btn-primary:hover{filter:brightness(1.08)!important;background:linear-gradient(135deg,var(--ui-primary-a),var(--ui-primary-b))!important}
.btn.warn,.btn.warning,button.btn.warn,button.btn.warning{background:#3b2c1b!important;color:#ffd08a!important;border-color:#674b28!important}
.btn.danger,.btn-danger,button.btn.danger,button.btn-danger{background:#3a1c23!important;color:#ff9ba5!important;border-color:#6b2b37!important}
.btn.danger:hover,.btn-danger:hover,button.btn.danger:hover,button.btn-danger:hover{background:#4a222b!important;border-color:#8a3948!important}
.btn-ghost,button.btn-ghost{background:var(--ui-ghost-bg)!important;border-color:var(--ui-line)!important;color:var(--ui-text)!important}
.btn-ghost:hover,button.btn-ghost:hover{background:var(--ui-btn-bg-hover)!important;border-color:#4e769b!important}
.btn:disabled,.btn-primary:disabled,.btn-ghost:disabled,.btn-danger:disabled,button.btn:disabled{opacity:.4!important;cursor:not-allowed!important;filter:saturate(.35)!important;transform:none!important}
.btn.mini{height:var(--ui-control-h-xs)!important;min-height:var(--ui-control-h-xs)!important;padding:0 8px!important;border-radius:var(--ui-radius-xs)!important;font-size:12px!important;font-weight:600!important;gap:4px}
.btn.full{width:100%}
.btn .ico{display:inline-flex;align-items:center}

/* 弹窗底部按钮：与标准按钮同高同圆角 */
.modal-actions button,.confirm-actions button{
  box-sizing:border-box;
  display:inline-flex;
  align-items:center;
  justify-content:center;
  height:var(--ui-control-h)!important;
  min-height:var(--ui-control-h)!important;
  padding:0 14px!important;
  border:1px solid var(--ui-line)!important;
  border-radius:var(--ui-radius)!important;
  background:var(--ui-btn-bg)!important;
  color:var(--ui-text)!important;
  font-size:var(--ui-font-size)!important;
  font-weight:600!important;
  line-height:1!important;
  cursor:pointer;
}
.modal-actions button.primary,.confirm-actions button.primary{
  border-color:transparent!important;
  background:linear-gradient(135deg,var(--ui-primary-a),var(--ui-primary-b))!important;
  color:var(--ui-accent-ink)!important;
  font-weight:700!important;
}
.modal-actions button.danger,.confirm-actions button.danger{
  border-color:rgba(255,77,109,.42)!important;
  background:rgba(255,77,109,.1)!important;
  color:#ff9f9f!important;
}
.modal-actions button:disabled,.confirm-actions button:disabled{opacity:.4!important;cursor:not-allowed!important}
.modal-actions button.btn.mini,.confirm-actions button.btn.mini{
  height:var(--ui-control-h)!important;
  min-height:var(--ui-control-h)!important;
  padding:0 14px!important;
  border-radius:var(--ui-radius)!important;
  font-size:var(--ui-font-size)!important;
}

/* 顶部页签 / 设置页签：34px 高、8px 圆角、12px 字 */
.tabs button,.set-tabs button,.v46-tab{
  box-sizing:border-box;
  height:34px!important;
  min-height:34px!important;
  padding:0 12px!important;
  border-radius:8px!important;
  font-size:12px!important;
  font-weight:600!important;
  line-height:1!important;
}
/* 交易页密集页签保留紧凑尺寸，但共用同一圆角与字体 */
.tf-tabs button,.dock-tabs button,.inspector-tabs button,.log-cats button{
  box-sizing:border-box;
  height:var(--ui-control-h-xs)!important;
  min-height:var(--ui-control-h-xs)!important;
  padding:0 8px!important;
  border-radius:var(--ui-radius-xs)!important;
  font-size:12px!important;
  font-weight:600!important;
  line-height:1!important;
}
/* 分段选择器：外框与输入框同高，内部选项 30px */
.seg{
  box-sizing:border-box;
  display:flex;
  gap:4px;
  height:var(--ui-control-h);
  padding:2px;
  border:1px solid var(--ui-line);
  border-radius:var(--ui-radius);
  background:var(--ui-control-bg);
}
.seg button{
  box-sizing:border-box;
  flex:1;
  height:30px!important;
  min-height:30px!important;
  padding:0 10px!important;
  border:0!important;
  border-radius:var(--ui-radius-sm)!important;
  background:transparent!important;
  color:var(--ui-muted)!important;
  font-size:12px!important;
  font-weight:600!important;
  line-height:1!important;
}
.seg button.on{background:rgba(55,226,255,.16)!important;color:var(--ui-accent)!important}
.trade-actions button,.quick button,.auto-actions button,.trade-ai-actions button,.decision .act button{
  box-sizing:border-box;
  height:var(--ui-control-h-sm)!important;
  min-height:var(--ui-control-h-sm)!important;
  padding:0 9px!important;
  border-radius:var(--ui-radius-sm)!important;
  font-size:12px!important;
  font-weight:600!important;
  line-height:1!important;
}
.shares-input button{width:36px!important;height:36px!important;border-radius:var(--ui-radius)!important;padding:0!important}

/* 状态标签：统一胶囊尺寸 */
.pill,.v46-badge,.src-pill,.tag{
  box-sizing:border-box;
  display:inline-flex;
  align-items:center;
  height:20px;
  padding:0 7px!important;
  border-radius:999px!important;
  font-size:12px!important;
  font-weight:600!important;
  line-height:1!important;
  letter-spacing:0!important;
  white-space:nowrap;
}

/* 表单标签与提示：统一字号和颜色 */
.field label,.src-form label,.src-health-ctl label,.sys-cfg-field label{
  color:var(--ui-muted)!important;
  font-size:12px!important;
  font-weight:400!important;
  letter-spacing:.02em!important;
  line-height:1.4!important;
}
.hint{font-size:12px!important;color:var(--ui-dim)!important;line-height:1.6!important}

/* 主卡片统一 14px 圆角 */
.card,.v46-section,.src-hero,.src-user-card,.sum-card,.login-card,.gate-card,.modal-card,.sys-modal-card{
  border-radius:var(--ui-radius-card)!important;
}

/* 数据卡片自适应栅格：按容器宽度自动填满，数量变化时不留空轨道。
   用法：class="auto-grid"，并设置 --auto-grid-min / --auto-grid-gap。 */
.auto-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(var(--auto-grid-min,220px),1fr));gap:var(--auto-grid-gap,12px);grid-auto-flow:row dense;align-items:stretch;min-width:0}
.auto-grid>.hint,.auto-grid>.empty{grid-column:1/-1}

/* 长文本单行截断：超出部分显示省略号，完整内容见 title 提示 */
.ellipsis{display:block;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ellipsis.cell{max-width:320px}

/* 数据表格列宽：由 uiKitJS 统一按“每列最长内容”计算（短列固定、长列自适应、超长省略） */
table{table-layout:fixed;width:100%}
table th,table td{overflow:hidden!important;text-overflow:ellipsis!important;white-space:nowrap!important;vertical-align:middle}
table td .ellipsis,table th .ellipsis{max-width:100%}

/* 表头点击排序：所有数据表统一手形光标、方向指示与键盘可访问 */
th.ui-sortable{cursor:pointer!important;user-select:none;position:relative;padding-right:18px!important}
th.ui-sortable::after{content:"⇅";position:absolute;right:4px;top:50%;transform:translateY(-50%);font-size:12px;line-height:1;color:var(--ui-muted);opacity:.42;pointer-events:none}
th.ui-sortable:hover::after{opacity:.9}
th.ui-sortable[data-sort-dir="asc"]::after{content:"↑";color:var(--ui-accent);opacity:1}
th.ui-sortable[data-sort-dir="desc"]::after{content:"↓";color:var(--ui-accent);opacity:1}
th.ui-sortable:focus-visible{outline:2px solid var(--ui-accent);outline-offset:-2px}

/* 弹出层底部统一分隔线与间距 */
.modal-actions{padding-top:12px!important;margin-top:14px!important;border-top:1px solid var(--ui-line-soft)!important;gap:8px!important}

/* ===== 股票查询：匹配预估 + 近似对象 =====
   全站所有股票输入框共用；浮层挂 body，避免被表格/卡片 overflow 裁切。 */
.ui-stock-suggest{
  position:fixed;z-index:2147483000;display:none;box-sizing:border-box;
  width:420px;max-width:calc(100vw - 16px);max-height:min(430px,70vh);
  overflow:hidden;border:1px solid var(--ui-line);border-radius:var(--ui-radius);
  background:linear-gradient(180deg,#0b1c2d 0%,#07131f 100%);
  box-shadow:0 18px 46px #000b,0 0 0 1px #0004 inset;
  color:var(--ui-text);font-family:var(--ui-font);font-size:12px;
}
.ui-stock-suggest.on{display:flex;flex-direction:column}
.ui-stock-head{flex:0 0 auto;padding:9px 10px 8px;border-bottom:1px solid var(--ui-line-soft);background:#0a1a29}
.ui-stock-headline{display:flex;align-items:center;gap:8px;min-width:0}
.ui-stock-kicker{
  display:inline-flex;align-items:center;height:18px;padding:0 6px;border:1px solid #2c5a56;
  border-radius:5px;background:#0d2a27;color:#74e6c7;font-size:12px;font-weight:700;white-space:nowrap
}
.ui-stock-best{flex:1 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#dcecff;font-weight:700}
.ui-stock-count{flex:0 0 auto;color:var(--ui-dim);font-size:12px}
.ui-stock-msg{margin-top:5px;color:#8fa9c2;font-size:12px;line-height:1.45;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ui-stock-msg.approx{color:#ffca84}
.ui-stock-list{flex:1 1 auto;min-height:0;overflow:auto;overscroll-behavior:contain}
.ui-stock-item{
  display:grid;grid-template-columns:minmax(0,1fr) auto 68px;gap:9px;align-items:center;
  padding:8px 10px;border-bottom:1px solid #14283c;cursor:pointer;outline:none;
}
.ui-stock-item:last-child{border-bottom:0}
.ui-stock-item:hover,.ui-stock-item.sel{background:#102b3e}
.ui-stock-item.sel{box-shadow:inset 3px 0 0 var(--ui-accent)}
.ui-stock-l{min-width:0}
.ui-stock-title{display:flex;align-items:center;gap:6px;min-width:0;line-height:1.25}
.ui-stock-title b{max-width:180px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#eaf4ff;font-size:13px}
.ui-stock-code{flex:0 0 auto;color:#7d9bb8;font:12px/1 var(--ui-mono);letter-spacing:.03em}
.ui-stock-meta{display:flex;align-items:center;gap:5px;margin-top:4px;color:#6f8aa5;font-size:12px;line-height:1.2;white-space:nowrap;overflow:hidden}
.ui-stock-meta span{overflow:hidden;text-overflow:ellipsis}
.ui-stock-meta .st{color:#ffb0b8}
.ui-stock-meta .ok{color:#6fe0bd}
.ui-stock-meta .new{color:#ffd28a}
.ui-stock-quote{text-align:right;line-height:1.25;white-space:nowrap}
.ui-stock-price{display:block;color:#dbe9f8;font:12px/1.25 var(--ui-mono)}
.ui-stock-pct{display:block;margin-top:3px;font:12px/1.1 var(--ui-mono);font-weight:700}
.ui-stock-pct.up{color:#ff7d8d}.ui-stock-pct.down{color:#4fd8b1}.ui-stock-pct.flat{color:#8ca3bd}
.ui-stock-match{text-align:right;white-space:nowrap}
.ui-stock-match b{display:block;color:#74e6c7;font:700 12px/1.2 var(--ui-mono)}
.ui-stock-match span{display:block;margin-top:3px;color:#7d9bb8;font-size:12px;line-height:1.2}
.ui-stock-item.near .ui-stock-match b{color:#ffca84}
.ui-stock-empty{padding:24px 16px;text-align:center;color:#819bb4;font-size:12px;line-height:1.7}
.ui-stock-foot{flex:0 0 auto;display:flex;align-items:center;justify-content:space-between;gap:8px;padding:7px 10px;border-top:1px solid var(--ui-line-soft);background:#081522;color:#607992;font-size:12px}
.ui-stock-foot kbd{display:inline-flex;align-items:center;height:15px;padding:0 4px;margin-right:2px;border:1px solid #29435c;border-radius:4px;background:#0d2032;color:#91abc3;font:12px/1 var(--ui-mono)}
.ui-stock-foot .src{max-width:55%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;text-align:right}
@media(max-width:560px){
  .ui-stock-suggest{width:calc(100vw - 16px)!important;max-height:62vh}
  .ui-stock-item{grid-template-columns:minmax(0,1fr) auto 58px;gap:7px;padding:8px}
}
`

// uiKitJS 是管理端与玩家端共用的表格列宽脚本。
// 每次渲染/刷新后按最长文案重算：短列固定，长列自适应并封顶，超出用省略号，完整值写入 title。
const uiKitJS = `
(function(){
  if(window.__uiTableFitInit) return;
  window.__uiTableFitInit = true;
  var state = new WeakMap();
  var scheduled = false;
  var MAX_COL = 320;
  var FIXED_MAX = 132;
  var MIN_COL = 54;

  /* ===== 全站表格点击排序 =====
     只有数量、金额、百分比、时间/日期、评分等数字表达列可点击排序；
     代码、名称、角色、板块、状态、理由等文本列不参与。
     数字/日期列首次降序，再次点击反向；排序状态写入 sessionStorage。 */
  var SORT_PREFIX = 'uiSort:';
  var sortText = new Intl.Collator('zh-CN', {numeric:true, sensitivity:'base'});

  function sortHeaderInfo(t){
    var head = t.tHead && t.tHead.rows.length ? t.tHead.rows[t.tHead.rows.length - 1] : null;
    if(!head){
      for(var r=0;r<t.rows.length;r++){
        var row=t.rows[r], ths=0;
        for(var c=0;c<row.cells.length;c++) if(row.cells[c].tagName === 'TH') ths++;
        if(ths >= Math.max(2, Math.ceil(row.cells.length / 2))){ head=row; break; }
      }
    }
    if(!head) return null;
    var list=[];
    for(var i=0;i<head.cells.length;i++){
      var cell=head.cells[i];
      if((cell.colSpan || 1) !== 1) continue;
      list.push({cell:cell, index:cell.cellIndex, label:textOf(cell)});
    }
    if(list.length < 2) return null;
    return {row:head, cells:list};
  }

  function sortHost(t){
    var p=t.parentElement;
    while(p && p !== document.body){
      if(p.id) return p.id;
      p=p.parentElement;
    }
    return 'body';
  }

  function sortKey(t, info){
    var sig=info.cells.map(function(x){ return x.label; }).join('|');
    var all=document.querySelectorAll('table');
    return SORT_PREFIX + location.pathname + location.search + '|' + sortHost(t) + '|' + sig + '|' + Array.prototype.indexOf.call(all, t);
  }

  function readSort(key, info){
    try{
      var raw=sessionStorage.getItem(key);
      if(!raw) return null;
      var s=JSON.parse(raw);
      if(!s || typeof s.col !== 'number' || s.col < 0 || s.col >= info.cells.length) return null;
      if(s.dir !== 'asc' && s.dir !== 'desc') return null;
      return s;
    }catch(e){ return null; }
  }

  function writeSort(key, s){
    try{ sessionStorage.setItem(key, JSON.stringify(s)); }catch(e){}
  }

  function sortValue(cell){
    if(!cell) return {empty:true, text:''};
    var raw=cell.getAttribute('data-sort-value');
    var s=(raw != null ? raw : textOf(cell)).replace(/\s+/g, ' ').trim();
    if(!s || /^(--|—|-|暂无|N\/A|无)$/i.test(s)) return {empty:true, text:''};
    var dm=s.match(/^\d{4}-\d{2}-\d{2}/);
    if(dm){
      var dt=Date.parse(dm[0]);
      if(!isNaN(dt)) return {num:dt, text:s};
    }
    if(/^[a-zA-Z]{1,6}\d/.test(s)) return {text:s};
    var m=s.match(/-?\d[\d,]*(?:\.\d+)?/);
    if(m){
      var num=parseFloat(m[0].replace(/,/g, ''));
      var tail=s.slice(m.index + m[0].length);
      if(/^\s*万亿/.test(tail)) num *= 1e12;
      else if(/^\s*亿/.test(tail)) num *= 1e8;
      else if(/^\s*万/.test(tail)) num *= 1e4;
      else if(/^\s*千/.test(tail)) num *= 1e3;
      if(!isNaN(num)) return {num:num, text:s};
    }
    return {text:s};
  }

  function compareValues(a, b, dir){
    if(a.empty || b.empty) return a.empty ? (b.empty ? 0 : 1) : -1;
    var r=0;
    if(typeof a.num === 'number' && typeof b.num === 'number') r=a.num - b.num;
    else if(typeof a.num === 'number') r=-1;
    else if(typeof b.num === 'number') r=1;
    else r=sortText.compare(a.text, b.text);
    return dir === 'desc' ? -r : r;
  }

  function numericLike(s){
    s=(s || '').replace(/\s+/g, ' ').trim();
    if(!s || /^(--|—|-|暂无|N\/A|无)$/i.test(s)) return false;
    if(/^\d{4}[-/]\d{1,2}[-/]\d{1,2}/.test(s)) return true;
    if(/^\d{1,2}:\d{2}(?::\d{2})?$/.test(s)) return true;
    s=s.replace(/^[¥￥$€]\s*/, '').replace(/^#\s*/, '').trim();
    var m=s.match(/^[+\-]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?/);
    if(!m) return false;
    var rest=s.slice(m[0].length).trim();
    if(!rest) return true;
    if(/^[%‰]/.test(rest)) return true;
    if(/^(万亿|亿|万|千|百|元|股|手|倍|根|天|日|时|分|秒|毫秒|ms|MS|s|min|h|小时|分钟|年|月|只|个|项|条|次|点|星|级|A|B|C|D|优|良|差)/.test(rest)) return true;
    if(/^(PE|PB|ROE|EPS|换手|涨|跌|量|额|率|市值|净|现价|均价|开盘|收盘|最高|最低)/i.test(rest)) return true;
    if(/^\/\s*[+\-]?\d/.test(rest)) return true;
    if(/^[+\-]?\d/.test(rest)) return true;
    if(/^[+\-]\s*\d/.test(rest)) return true;
    return false;
  }

  function isNumericColumn(t, info, col){
    var item=info.cells[col];
    var label=item && item.label ? item.label : '';
    if(!label || item.cell.dataset.sortable === 'false') return false;
    if(/代码|名称|简称|标的|股票|状态|分类|来源|类型|角色|板块|方向|模式|备注|说明|描述|原因|理由|风险|标题|标签|用户|账号|市场|操作|管理/i.test(label)) return false;
    var total=0, numeric=0;
    for(var b=0;b<t.tBodies.length && total < 12;b++){
      var rows=t.tBodies[b].rows;
      for(var r=0;r<rows.length && total < 12;r++){
        var row=rows[r];
        if(row === info.row || row.cells.length !== info.cells.length) continue;
        var cell=row.cells[info.cells[col].index];
        var raw=cell.getAttribute('data-sort-value');
        var s=(raw != null ? raw : textOf(cell)).trim();
        if(!s || /^(--|—|-|暂无|N\/A|无)$/i.test(s)) continue;
        total++;
        if(numericLike(s)) numeric++;
      }
    }
    return total > 0 && numeric >= Math.ceil(total * 0.6);
  }

  function applySort(t, info, s){
    if(!s || !info.cells[s.col]) return false;
    var index=info.cells[s.col].index;
    var dir=s.dir === 'desc' ? 'desc' : 'asc';
    var changed=false;
    for(var b=0;b<t.tBodies.length;b++){
      var body=t.tBodies[b], rows=[];
      for(var r=0;r<body.rows.length;r++){
        var row=body.rows[r];
        if(row === info.row || row.cells.length !== info.cells.length) continue;
        rows.push({row:row, idx:r, key:sortValue(row.cells[index])});
      }
      if(rows.length < 2) continue;
      var sorted=rows.slice().sort(function(a,b){
        return compareValues(a.key, b.key, dir) || (a.idx - b.idx);
      });
      var same=true;
      for(var k=0;k<rows.length;k++){
        if(rows[k].row !== sorted[k].row){ same=false; break; }
      }
      if(!same){
        var frag=document.createDocumentFragment();
        for(var f=0;f<sorted.length;f++) frag.appendChild(sorted[f].row);
        body.appendChild(frag);
        changed=true;
      }
    }
    return changed;
  }

  function setSortMarks(info, s){
    for(var i=0;i<info.cells.length;i++){
      var cell=info.cells[i].cell;
      if(!cell.classList.contains('ui-sortable')) continue;
      if(s && s.col === i){
        cell.dataset.sortDir=s.dir;
        cell.setAttribute('aria-sort', s.dir === 'asc' ? 'ascending' : 'descending');
      }else{
        delete cell.dataset.sortDir;
        cell.setAttribute('aria-sort', 'none');
      }
    }
  }

  function toggleSort(t, info, item){
    var key=sortKey(t, info);
    var cur=readSort(key, info);
    var col=info.cells.indexOf(item);
    var dir;
    if(cur && cur.col === col){
      dir=cur.dir === 'asc' ? 'desc' : 'asc';
    }else{
      var numeric=isNumericColumn(t, info, col);
      if(/^#|排名|序号|名次/.test(item.label)) dir='asc';
      else dir=numeric ? 'desc' : 'asc';
    }
    var s={col:col, dir:dir};
    writeSort(key, s);
    applySort(t, info, s);
    setSortMarks(info, s);
    fit(t);
  }

  function unbindSortable(cell){
    if(!cell) return;
    if(cell._uiSortClick) cell.removeEventListener('click', cell._uiSortClick);
    if(cell._uiSortKey) cell.removeEventListener('keydown', cell._uiSortKey);
    delete cell._uiSortClick;
    delete cell._uiSortKey;
    cell.classList.remove('ui-sortable');
    delete cell.dataset.uiSortBound;
    delete cell.dataset.sortDir;
    cell.removeAttribute('role');
    cell.removeAttribute('tabindex');
    cell.removeAttribute('aria-sort');
  }

  function bindSortable(t, info){
    for(var i=0;i<info.cells.length;i++){
      let item=info.cells[i], cell=item.cell;
      var sortable=isNumericColumn(t, info, i);
      if(!sortable){
        if(cell.dataset.uiSortBound === '1') unbindSortable(cell);
        continue;
      }
      if(cell.dataset.uiSortBound === '1') continue;
      cell.classList.add('ui-sortable');
      cell.dataset.uiSortBound='1';
      cell.tabIndex=0;
      cell.setAttribute('role','button');
      cell.setAttribute('aria-sort','none');
      cell._uiSortClick=function(ev){
        if(ev.target && ev.target.closest && ev.target.closest('button,a,input,select,textarea,label')) return;
        toggleSort(t, info, item);
      };
      cell._uiSortKey=function(ev){
        if(ev.key === 'Enter' || ev.key === ' '){
          ev.preventDefault();
          toggleSort(t, info, item);
        }
      };
      cell.addEventListener('click', cell._uiSortClick);
      cell.addEventListener('keydown', cell._uiSortKey);
    }
  }

  function prepareSortable(){
    var tables=document.querySelectorAll('table');
    for(var i=0;i<tables.length;i++){
      try{
        var t=tables[i];
        if(t.dataset.sortable === 'false') continue;
        var info=sortHeaderInfo(t);
        if(!info) continue;
        bindSortable(t, info);
        var s=readSort(sortKey(t, info), info);
        if(s && isNumericColumn(t, info, s.col)){
          applySort(t, info, s);
          setSortMarks(info, s);
        }else{
          setSortMarks(info, null);
        }
      }catch(e){}
    }
  }

  function textOf(cell){
    return (cell.innerText || cell.textContent || '').replace(/\s+/g, ' ').trim();
  }
  function wrapOf(t){
    return t.closest('.table-wrap, .mkt-table-wrap') || t.parentElement;
  }
  function visible(t){
    return t && t.rows && t.rows.length > 0 && t.getClientRects().length > 0;
  }
  function signature(t){
    var sum = 0, cells = 0, rows = t.rows.length;
    for(var i=0;i<rows;i++){
      var rowCells = t.rows[i].cells;
      for(var j=0;j<rowCells.length;j++){
        var s = textOf(rowCells[j]);
        sum = (sum * 33 + s.length * 7 + (s.charCodeAt(0) || 0) + (s.charCodeAt(s.length - 1) || 0)) % 2147483647;
        cells++;
      }
    }
    var wrap = wrapOf(t);
    return rows + '|' + cells + '|' + (wrap ? wrap.clientWidth : 0) + '|' + sum;
  }

  /* 离屏克隆成 max-content 表格，量出每列最长文案所需宽度 */
  function naturalWidths(t){
    var clone = t.cloneNode(true);
    clone.querySelectorAll('[id]').forEach(function(n){ n.removeAttribute('id'); });
    clone.querySelectorAll('col').forEach(function(c){
      c.style.setProperty('width','auto','important');
      c.style.setProperty('min-width','0','important');
      c.style.setProperty('max-width','none','important');
    });
    clone.querySelectorAll('th,td').forEach(function(c){
      c.style.setProperty('width','auto','important');
      c.style.setProperty('min-width','0','important');
      c.style.setProperty('max-width','none','important');
      c.style.setProperty('white-space','nowrap','important');
      c.style.setProperty('overflow','visible','important');
      c.style.setProperty('text-overflow','clip','important');
    });
    clone.style.setProperty('position','absolute','important');
    clone.style.setProperty('left','-100000px','important');
    clone.style.setProperty('top','0','important');
    clone.style.setProperty('visibility','hidden','important');
    clone.style.setProperty('width','max-content','important');
    clone.style.setProperty('min-width','0','important');
    clone.style.setProperty('max-width','none','important');
    clone.style.setProperty('table-layout','auto','important');
    clone.style.setProperty('border-collapse','collapse','important');
    clone.style.setProperty('border-spacing','0','important');
    document.body.appendChild(clone);

    var cols = 0;
    for(var r=0;r<clone.rows.length;r++){
      var total = 0, cs = clone.rows[r].cells;
      for(var c=0;c<cs.length;c++) total += (cs[c].colSpan || 1);
      if(total > cols) cols = total;
    }
    var natural = [];
    for(var i=0;i<cols;i++) natural.push(MIN_COL);
    for(var r2=0;r2<clone.rows.length;r2++){
      var ci = 0, cells = clone.rows[r2].cells;
      for(var j=0;j<cells.length;j++){
        var span = cells[j].colSpan || 1;
        if(span === 1 && ci < cols){
          var w = cells[j].getBoundingClientRect().width;
          if(w > natural[ci]) natural[ci] = w;
        }
        ci += span;
      }
    }
    document.body.removeChild(clone);
    return natural;
  }

  function markTitles(t){
    var cells = t.querySelectorAll('th,td');
    for(var i=0;i<cells.length;i++){
      var cell = cells[i];
      var full = textOf(cell);
      if(!full) continue;
      if(cell.scrollWidth - cell.clientWidth > 1){
        if(!cell.hasAttribute('title')){
          cell.title = full;
          cell.dataset.uiFitTitle = '1';
        }
      }else if(cell.dataset.uiFitTitle === '1'){
        cell.removeAttribute('title');
        delete cell.dataset.uiFitTitle;
      }
    }
  }

  function fit(t){
    if(!visible(t)) return;
    if(t.closest('[data-autofit="off"]')) return;
    var st = state.get(t);
    if(!st){
      st = {sig:'', min:parseFloat(getComputedStyle(t).minWidth) || 0};
      state.set(t, st);
    }
    var sig = signature(t);
    if(st.sig === sig) return;
    st.sig = sig;

    var natural = naturalWidths(t);
    var n = natural.length;
    if(!n) return;
    var wrap = wrapOf(t);
    var avail = wrap ? wrap.clientWidth : 0;
    /* 预留 36px：抵消 table 自身边框/内边距与容器右侧留白，避免最后一列贴边或被裁切。 */
    var target = Math.max(avail - 36, st.min || 0, n * MIN_COL);
    if(target < 120) target = 120;

    /* 科学列宽：内容定基线、舒适下限防挤压、剩余宽度等量呼吸铺满。
       - 每列先取“最长文案 + 16px 呼吸位”，并设置内容类型下限；
       - 空间不足只压缩高于下限的列，优先保住短列和操作列；
       - 空间富余等量分配，普通列封顶 380、弹性列封顶 480；
       - 超出单列上限的内容单行省略并写入 title。 */
    var PAD = 16, FLOOR_RANK = 64, FLOOR_SHORT = 76, FLOOR_TEXT = 112, FLOOR_ACTION = 120;
    var maxCol = Math.max(180, Math.min(480, Math.round(target * 0.38)));
    var heads = t.tHead && t.tHead.rows[0] ? t.tHead.rows[0].cells : [];
    var widths = [], floors = [], i;
    for(i=0;i<n;i++){
      var label = heads[i] ? textOf(heads[i]) : '';
      var floor = FLOOR_SHORT;
      if(label === '#' || /排名|序号|名次/.test(label)) floor = FLOOR_RANK;
      else if(/操作|动作/.test(label)) floor = FLOOR_ACTION;
      else if(natural[i] >= 112 || /名称|标的|会员|用户|来源|代码|板块|端点|原因|消息|详情|摘要|错误|备注|标题|内容/.test(label)) floor = FLOOR_TEXT;
      floors[i] = floor;
      widths[i] = Math.min(Math.max(Math.round(natural[i]) + PAD, floor), maxCol);
    }

    var FLEX_HEAD = /详情|原因|错误|端点|备注|说明|内容|地址|URL|消息|摘要|路径|请求|响应|日志/;
    var isFlex = [];
    for(i=0;i<n;i++){
      var headTxt = heads[i] ? textOf(heads[i]) : '';
      isFlex[i] = natural[i] >= 220 || FLEX_HEAD.test(headTxt);
      if(isFlex[i]) widths[i] = Math.min(Math.max(Math.round(natural[i]) + PAD, floors[i]), maxCol);
    }

    var sum0 = 0;
    for(i=0;i<n;i++) sum0 += widths[i];
    if(sum0 > target){
      /* 空间不足：有弹性列（详情/端点/错误等）时，优先保它 55% 表宽，短列先压到舒适下限；
         没有弹性列时，只压缩高于下限的部分，绝不把短列压到 76px 以下。 */
      var excess = sum0 - target, j;
      var shortNeed = 0, flexNeed = 0;
      for(j=0;j<n;j++){ if(isFlex[j]) flexNeed += widths[j]; else shortNeed += widths[j]; }
      if(flexNeed > 0){
        var flexProtect = Math.min(flexNeed, Math.round(target * 0.55));
        var shortBudget = target - flexProtect;
        var shortNow = 0;
        for(j=0;j<n;j++) if(!isFlex[j]) shortNow += widths[j];
        if(shortNow > shortBudget){
          var scaleS = shortBudget / (shortNow || 1);
          for(j=0;j<n;j++) if(!isFlex[j]) widths[j] = Math.max(floors[j], Math.round(widths[j] * scaleS));
        }
        var flexNow = 0, shortAfter = 0;
        for(j=0;j<n;j++){ if(isFlex[j]) flexNow += widths[j]; else shortAfter += widths[j]; }
        var flexBudget = Math.max(96, target - shortAfter);
        if(flexNow > flexBudget){
          var scaleF = flexBudget / (flexNow || 1);
          for(j=0;j<n;j++) if(isFlex[j]) widths[j] = Math.max(96, Math.round(widths[j] * scaleF));
        }
      }else{
        var roomSum = 0;
        for(j=0;j<n;j++) roomSum += Math.max(0, widths[j] - floors[j]);
        if(roomSum > 0){
          var cut = Math.min(excess, roomSum);
          for(j=0;j<n;j++){
            var colRoom = Math.max(0, widths[j] - floors[j]);
            if(colRoom > 0) widths[j] -= Math.floor(cut * colRoom / roomSum);
          }
        }
      }
    }else if(sum0 < target){
      /* 空间富余：先加统一呼吸位，再把剩余宽度等量分配给未封顶列；普通列最高 380px、长文列最高 480px。
         五列表等稀疏表格也能铺满大半，不右侧留大片空白，也不把单列拉成巨柱。 */
      var extra = target - sum0;
      var breath = Math.min(12, Math.floor(extra / Math.max(n, 1)));
      if(breath > 0){
        for(j=0;j<n;j++){ widths[j] += breath; extra -= breath; }
      }
      var caps = [];
      for(j=0;j<n;j++){
        caps[j] = isFlex[j] ? maxCol : Math.max(widths[j], 380);
      }
      /* 富余宽度按“等量呼吸”分配给所有未封顶列：保留各列内容差异，
         不让长文列或第一列独占，也不会把短列拉成巨柱。 */
      var rounds = 0;
      while(extra > 0 && rounds++ < 12){
        var eligible = 0;
        for(j=0;j<n;j++) if(widths[j] < caps[j]) eligible++;
        if(eligible <= 0) break;
        var share = Math.floor(extra / eligible);
        if(share < 1) share = 1;
        var used = 0;
        for(j=0;j<n && extra > 0;j++){
          if(widths[j] >= caps[j]) continue;
          var add = Math.min(share, caps[j] - widths[j], extra);
          widths[j] += add; used += add; extra -= add;
        }
        if(used <= 0) break;
      }
    }

    /* 最终封顶校验：任何分支都不得让普通列超过 380、弹性列超过 480；
       若封顶后仍有富余，再等量补到未封顶列，保证表格既不过宽也不留大片空白。 */
    for(i=0;i<n;i++){
      var hard = isFlex[i] ? maxCol : 380;
      if(widths[i] > hard) widths[i] = hard;
      if(widths[i] < floors[i]) widths[i] = floors[i];
    }
    var sumW = 0;
    for(i=0;i<n;i++) sumW += widths[i];
    var spare = target - sumW, guardRounds = 0;
    while(spare > 0 && guardRounds++ < 8){
      var open = 0;
      for(i=0;i<n;i++) if(widths[i] < (isFlex[i] ? maxCol : 380)) open++;
      if(open <= 0) break;
      var step = Math.max(1, Math.floor(spare / open)), added = 0;
      for(i=0;i<n && spare > 0;i++){
        var cap2 = isFlex[i] ? maxCol : 380;
        if(widths[i] >= cap2) continue;
        var inc = Math.min(step, cap2 - widths[i], spare);
        widths[i] += inc; spare -= inc; added += inc;
      }
      if(added <= 0) break;
    }

    var finalSum = 0;
    for(var s=0;s<n;s++) finalSum += widths[s];
    var tableW = Math.max(finalSum, Math.round(st.min || 0));
    t.style.setProperty('table-layout','fixed','important');
    t.style.setProperty('width', tableW + 'px','important');
    t.style.setProperty('min-width', Math.round(st.min || 0) + 'px','important');

    var cg = t.querySelector('colgroup');
    if(!cg){
      cg = document.createElement('colgroup');
      t.insertBefore(cg, t.firstChild);
    }
    while(cg.children.length < n) cg.appendChild(document.createElement('col'));
    for(var q=0;q<n;q++) cg.children[q].style.setProperty('width', widths[q] + 'px','important');

    markTitles(t);
  }

  /* 数据卡片栅格：先按最小卡宽求最大列数，再优先选能整除卡数量的列数，
     避免最后一行只剩 1 张“孤卡”；没有整除方案时退回最大列数或减 1 列。 */
  function chooseGridCols(n, max){
    if(n <= max) return n;
    var floor = Math.max(2, Math.ceil(max * 0.6));
    for(var c=max;c>=floor;c--){
      if(n % c === 0) return c;
    }
    if(max > 2 && n % max === 1) return max - 1;
    return max;
  }
  function fitGrids(){
    var grids = document.querySelectorAll('.auto-grid');
    for(var i=0;i<grids.length;i++){
      var el = grids[i];
      if(window.ResizeObserver && !el.__uiGridObs){
        el.__uiGridObs = new ResizeObserver(schedule);
        el.__uiGridObs.observe(el);
      }
      var w = el.clientWidth || 0;
      if(w <= 0) continue;
      var rawMin = (getComputedStyle(el).getPropertyValue('--auto-grid-min') || '').trim();
      if(rawMin.indexOf('%') >= 0 || rawMin.indexOf('vw') >= 0) continue;
      var min = parseFloat(rawMin) || 0;
      var gap = parseFloat(getComputedStyle(el).columnGap || getComputedStyle(el).gap) || 0;
      if(min <= 0) continue;
      var items = [];
      for(var j=0;j<el.children.length;j++){
        var c = el.children[j];
        if(c.classList.contains('hint') || c.classList.contains('empty')) continue;
        if(c.getClientRects().length === 0) continue;
        items.push(c);
      }
      var n = items.length;
      if(n === 0) continue;
      var max = Math.max(1, Math.floor((w + gap) / (min + gap)));
      // 资讯板块最多 3 列；宽屏不再铺成 4 列，卡片随容器等宽自适应。
      if(el.classList.contains('news-grid')) max = Math.min(max, 3);
      var cols = chooseGridCols(n, max);
      if(el.classList.contains('news-grid') && max >= 3 && n >= 3) cols = 3;
      // 资讯板块卡为 7/9 个时，3 列优先；避免出现 2+2+2+1 的孤卡尾行。
      if(el.classList.contains('news-grid') && n === 7 && max >= 3 && cols === 2) cols = 3;
      // 来源卡固定 5 个、中等宽度时用 3+2 两行，避免 4+1 的零散尾行。
      if(el.classList.contains('news-src-grid') && n === 5 && max >= 3 && max < 5) cols = 3;
      el.style.gridTemplateColumns = 'repeat(' + cols + ',minmax(0,1fr))';
      el.setAttribute('data-fit-cols', String(cols));
    }
  }

  function fitAll(){
    var tables = document.querySelectorAll('table');
    for(var i=0;i<tables.length;i++){
      try{ fit(tables[i]); }catch(e){}
    }
  }
  function schedule(){
    if(scheduled) return;
    scheduled = true;
    requestAnimationFrame(function(){ scheduled = false; prepareSortable(); fitGrids(); fitAll(); });
  }

  if(document.body){
    new MutationObserver(schedule).observe(document.body, {childList:true, subtree:true, characterData:true});
  }
  window.addEventListener('resize', schedule);
  window.addEventListener('load', schedule);
  document.addEventListener('DOMContentLoaded', schedule);
  setTimeout(schedule, 0);
  setInterval(schedule, 5000);
})();

/* ===== 全站股票查询：匹配预估 + 近似对象 =====
   用法：给股票查询输入框加 data-stock-suggest，可选：
   data-stock-suggest="filter|pick|pool-add|multi"
   data-stock-submit="v46MarketAllLoad"（选中后触发的加载函数）
   data-stock-pick="v46StockPicked"（选中后的自定义回调，参数为候选对象）
   data-stock-universe="all"（查询全部 A 股，不做交易资格过滤；仅限只读查询输入框）
   浮层挂 body，避免被表格、卡片或弹窗的 overflow 裁切。 */
(function(){
  if(window.__uiStockSuggestInit) return;
  window.__uiStockSuggestInit = true;
  var isAdmin = location.pathname.indexOf('/admin') === 0;
  var endpoint = window.__UI_STOCK_SUGGEST_ENDPOINT || (isAdmin ? '/api/admin/v46/market/suggest' : '/api/market/suggest');
  var panel, headBest, headCount, headMsg, list, footSrc;
  var active = null, items = [], selected = -1, token = 0, timer = null, ctrl = null, lastMeta = null;
  var panelSeq = 0;

  function esc(s){
    return String(s == null ? '' : s).replace(/[&<>"']/g, function(c){
      return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c];
    });
  }
  function fmtNum(v, d){
    if(v === null || v === undefined || isNaN(Number(v))) return '--';
    return Number(v).toFixed(d == null ? 2 : d);
  }
  function pctText(v){
    if(v === null || v === undefined || isNaN(Number(v))) return '--';
    var n = Number(v);
    return (n > 0 ? '+' : '') + n.toFixed(2) + '%';
  }
  function pctClass(v){
    if(v === null || v === undefined || isNaN(Number(v)) || Number(v) === 0) return 'flat';
    return Number(v) > 0 ? 'up' : 'down';
  }
  function ensurePanel(){
    if(panel) return panel;
    panel = document.createElement('div');
    panel.className = 'ui-stock-suggest';
    panel.id = 'uiStockSuggestPanel';
    panel.setAttribute('role', 'listbox');
    panel.innerHTML = '<div class="ui-stock-head">' +
      '<div class="ui-stock-headline"><span class="ui-stock-kicker">匹配预估</span>' +
      '<span class="ui-stock-best" id="uiStockBest">输入代码、名称或拼音首字母</span>' +
      '<span class="ui-stock-count" id="uiStockCount"></span></div>' +
      '<div class="ui-stock-msg" id="uiStockMsg">加载中…</div></div>' +
      '<div class="ui-stock-list" id="uiStockList"></div>' +
      '<div class="ui-stock-foot"><span><kbd>↑</kbd><kbd>↓</kbd> 选择 <kbd>Enter</kbd> 填入 <kbd>Esc</kbd> 关闭</span><span class="src" id="uiStockSrc"></span></div>';
    document.body.appendChild(panel);
    headBest = panel.querySelector('#uiStockBest');
    headCount = panel.querySelector('#uiStockCount');
    headMsg = panel.querySelector('#uiStockMsg');
    list = panel.querySelector('#uiStockList');
    footSrc = panel.querySelector('#uiStockSrc');
    panel.addEventListener('mousedown', function(ev){
      var node = ev.target && ev.target.closest ? ev.target.closest('.ui-stock-item') : null;
      if(!node) return;
      ev.preventDefault();
      var idx = parseInt(node.getAttribute('data-i'), 10);
      if(!isNaN(idx)) pick(idx);
    });
    panel.addEventListener('mousemove', function(ev){
      var node = ev.target && ev.target.closest ? ev.target.closest('.ui-stock-item') : null;
      if(!node) return;
      var idx = parseInt(node.getAttribute('data-i'), 10);
      if(!isNaN(idx) && idx !== selected) setSelected(idx, false);
    });
    document.addEventListener('mousedown', function(ev){
      if(!panel || !panel.classList.contains('on')) return;
      if(ev.target === active || (panel.contains && panel.contains(ev.target))) return;
      hide();
    }, true);
    window.addEventListener('scroll', function(){ if(panel && panel.classList.contains('on')) position(); }, true);
    window.addEventListener('resize', function(){ if(panel && panel.classList.contains('on')) position(); });
    return panel;
  }

  function label(el){
    return (el.getAttribute('placeholder') || el.id || '股票查询').replace(/^搜索|^查询/g, '');
  }
  function modeOf(el){ return el.getAttribute('data-stock-suggest') || 'pick'; }
  function isNonEmpty(el){
    if(!el || !el.getBoundingClientRect) return false;
    var r = el.getBoundingClientRect();
    return r.width > 8 && r.height > 8 && r.bottom > 0 && r.top < innerHeight;
  }

  function showLoading(el, q){
    ensurePanel();
    active = el;
    items = [];
    selected = -1;
    headBest.textContent = q ? '正在匹配“' + q + '”…' : '正在读取热门标的…';
    headBest.title = q || '';
    headCount.textContent = '';
    headMsg.className = 'ui-stock-msg';
    headMsg.textContent = '匹配预估计算中';
    list.innerHTML = '<div class="ui-stock-empty">正在计算匹配预估…</div>';
    footSrc.textContent = '';
    el.setAttribute('aria-expanded', 'true');
    panel.classList.add('on');
    position();
  }

  function load(el, q){
    ensurePanel();
    token++;
    var my = token;
    if(ctrl && ctrl.abort) ctrl.abort();
    ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    showLoading(el, String(q || '').trim());
    var url = endpoint + '?q=' + encodeURIComponent(String(q || '').trim()) + '&limit=8';
    var universe = el.getAttribute('data-stock-universe');
    if(universe) url += '&universe=' + encodeURIComponent(universe);
    fetch(url, {credentials:'same-origin', headers:{'Accept':'application/json'}, signal: ctrl ? ctrl.signal : undefined})
      .then(function(res){
        return res.text().then(function(txt){
          var data = {};
          try{ data = txt ? JSON.parse(txt) : {}; }catch(e){ data = {error:'返回格式异常'}; }
          if(!res.ok || data.error) throw new Error(data.error || ('HTTP ' + res.status));
          return data;
        });
      })
      .then(function(data){
        if(my !== token || active !== el) return;
        var result = data.result || data;
        lastMeta = data.meta || null;
        render(el, result, data.meta || null);
      })
      .catch(function(err){
        if(err && (err.name === 'AbortError' || err.code === 20)) return;
        if(my !== token || active !== el) return;
        items = [];
        selected = -1;
        headBest.textContent = '预估暂不可用';
        headCount.textContent = '';
        headMsg.className = 'ui-stock-msg approx';
        headMsg.textContent = err && err.message ? err.message : '请求失败，请稍后重试';
        list.innerHTML = '<div class="ui-stock-empty">股票预估服务暂不可用<br>仍可直接输入代码并按 Enter 查询</div>';
        footSrc.textContent = '';
      });
  }

  function clearPanelVars(){
    active = null;
    items = [];
    selected = -1;
    if(ctrl && ctrl.abort) ctrl.abort();
    ctrl = null;
    clearTimeout(timer);
  }

  function itemHTML(it, i){
    var near = Number(it.estimate || 0) < 100;
    var concept = it.concepts && it.concepts.length ? it.concepts[0] : '';
    var meta = '<span>' + esc(it.board || '--') + '</span>';
    if(it.industry) meta += '<span>' + esc(it.industry) + '</span>';
    else if(concept) meta += '<span>' + esc(concept) + '</span>';
    var stCls = it.is_halt ? 'st' : (it.is_st ? 'st' : (it.is_new ? 'new' : 'ok'));
    meta += '<span class="' + stCls + '">' + esc(it.status || (it.tradable ? '可交易' : '不可交易')) + '</span>';
    return '<div class="ui-stock-item' + (near ? ' near' : '') + '" id="uiStockOpt' + i + '" data-i="' + i + '" role="option" aria-selected="false" title="' + esc(it.reason || '') + '">' +
      '<div class="ui-stock-l"><div class="ui-stock-title"><b>' + esc(it.name || '--') + '</b><span class="ui-stock-code">' + esc(it.code || it.code6 || '--') + '</span></div>' +
      '<div class="ui-stock-meta">' + meta + '</div></div>' +
      '<div class="ui-stock-quote"><span class="ui-stock-price">' + (it.price > 0 ? fmtNum(it.price, 2) : '--') + '</span>' +
      '<span class="ui-stock-pct ' + pctClass(it.pct) + '">' + pctText(it.pct) + '</span></div>' +
      '<div class="ui-stock-match"><b>' + esc(it.estimate == null ? '--' : it.estimate + '%') + '</b><span>' + esc(it.match_label || it.match || '候选') + '</span></div></div>';
  }

  function render(el, result, meta){
    if(active !== el) return;
    var listItems = (result && result.items) || [];
    items = listItems;
    var mode = modeOf(el);
    var exactIndex = -1;
    for(var x=0;x<items.length;x++){ if(Number(items[x].estimate) >= 100 || items[x].strong === true){ exactIndex = x; break; } }
    if(mode === 'pick' || mode === 'pool-add') selected = items.length ? 0 : -1;
    else selected = exactIndex;
    var best = items.length ? items[0] : null;
    headBest.textContent = best ? (best.name + ' · ' + best.code + ' · 预估 ' + best.estimate + '%') : '没有匹配对象';
    headBest.title = best ? (best.name + ' ' + best.code) : '';
    headCount.textContent = items.length ? (items.length + ' 个候选') : '';
    headMsg.className = 'ui-stock-msg' + ((result && result.approx) ? ' approx' : '');
    headMsg.textContent = (result && result.message) || (items.length ? '按匹配预估排序' : '可尝试 6 位代码、名称中的 2 个字或拼音首字母');
    if(!items.length){
      list.innerHTML = '<div class="ui-stock-empty">' + esc(headMsg.textContent) + '<br><span style="color:#607992">支持代码 / 名称 / 拼音首字母 / 近似错字</span></div>';
    }else{
      var html = [];
      for(var i=0;i<items.length;i++) html.push(itemHTML(items[i], i));
      list.innerHTML = html.join('');
    }
    lastMeta = meta || lastMeta;
    footSrc.textContent = (result && result.as_of ? ('快照 ' + result.as_of + (result.stale ? ' · 缓存' : ' · 实时')) : '');
    el.setAttribute('aria-expanded', 'true');
    panel.classList.add('on');
    setSelected(selected, false);
    position();
  }

  function setSelected(i, scroll){
    if(!items.length || i < 0){
      selected = -1;
      if(list){
        var none = list.querySelectorAll('.ui-stock-item');
        for(var z=0;z<none.length;z++){
          none[z].classList.remove('sel');
          none[z].setAttribute('aria-selected', 'false');
        }
      }
      if(active) active.removeAttribute('aria-activedescendant');
      return;
    }
    selected = Math.max(0, Math.min(items.length - 1, i));
    var nodes = list.querySelectorAll('.ui-stock-item');
    for(var k=0;k<nodes.length;k++){
      var yes = k === selected;
      nodes[k].classList.toggle('sel', yes);
      nodes[k].setAttribute('aria-selected', yes ? 'true' : 'false');
      if(yes && scroll && nodes[k].scrollIntoView) nodes[k].scrollIntoView({block:'nearest'});
    }
    if(active) active.setAttribute('aria-activedescendant', 'uiStockOpt' + selected);
  }

  function position(){
    if(!panel || !active || !panel.classList.contains('on')) return;
    var r = active.getBoundingClientRect();
    if(!isNonEmpty(active)){ hide(); return; }
    var gap = 4;
    var maxW = Math.max(300, Math.min(560, innerWidth - 16));
    var width = Math.min(Math.max(r.width, 360), maxW);
    panel.style.width = width + 'px';
    panel.style.left = Math.max(8, Math.min(r.left, innerWidth - width - 8)) + 'px';
    var available = Math.max(160, innerHeight - 16);
    panel.style.maxHeight = Math.min(430, available) + 'px';
    // 先放到下方测量高度，空间不足再翻到上方。
    panel.style.top = Math.max(8, Math.min(r.bottom + gap, innerHeight - 80)) + 'px';
    var h = panel.offsetHeight || 0;
    var below = innerHeight - r.bottom - gap - 8;
    var above = r.top - gap - 8;
    if(h > below && above > below){
      var top = Math.max(8, r.top - Math.min(h, 430) - gap);
      panel.style.top = top + 'px';
    }
    if(panel.offsetHeight > available) panel.style.maxHeight = available + 'px';
  }

  function hide(){
    if(panel) panel.classList.remove('on');
    if(active){
      active.setAttribute('aria-expanded', 'false');
      active.removeAttribute('aria-activedescendant');
    }
    clearPanelVars();
  }
  // 供业务页面在“查询/提交”时主动收起候选浮层，避免浮层遮住结果表。
  window.uiStockSuggestClose = hide;

  function applyMulti(el, code){
    var v = el.value || '';
    var idx = v.lastIndexOf(',');
    var sep = ',';
    var prefix = idx >= 0 ? v.slice(0, idx + 1) : '';
    el.value = prefix + code;
  }

  function pick(i){
    if(!active || i < 0 || i >= items.length) return;
    var el = active, item = items[i];
    var mode = modeOf(el);
    if(mode === 'multi') applyMulti(el, item.code6 || item.code);
    else el.value = item.code6 || item.code;
    el.__uiStockSuppress = true;
    hide();
    // 让页面原有 oninput 先完成失效/状态更新，再触发自定义选择逻辑。
    try{ el.dispatchEvent(new Event('input', {bubbles:true})); }catch(e){}
    try{ el.dispatchEvent(new Event('change', {bubbles:true})); }catch(e){}
    var picked = item;
    setTimeout(function(){
      el.__uiStockSuppress = false;
      var cb = el.getAttribute('data-stock-pick');
      if(cb && typeof window[cb] === 'function'){
        try{ window[cb](picked, el); }catch(e){}
      }
      if(mode === 'pool-add'){
        setTimeout(function(){ if(typeof window.v46PoolValidate === 'function') window.v46PoolValidate(); }, 30);
      }
      var submit = el.getAttribute('data-stock-submit');
      if(submit && typeof window[submit] === 'function'){
        var page = el.getAttribute('data-stock-submit-page');
        try{ window[submit](page ? parseInt(page, 10) || 1 : undefined); }catch(e){}
      }
      try{ el.dispatchEvent(new CustomEvent('ui-stock-picked', {detail:{item:picked, input:el}, bubbles:true})); }catch(e){}
    }, 0);
  }

  function move(delta){
    if(!items.length) return;
    if(selected < 0){ setSelected(delta > 0 ? 0 : items.length - 1, true); return; }
    setSelected((selected + delta + items.length) % items.length, true);
  }

  function onKey(ev){
    if(!active || !panel || !panel.classList.contains('on') || ev.currentTarget !== active) return;
    if(ev.key === 'ArrowDown' || ev.key === 'ArrowUp'){
      ev.preventDefault();
      if(ev.stopImmediatePropagation) ev.stopImmediatePropagation();
      move(ev.key === 'ArrowDown' ? 1 : -1);
      return;
    }
    if(ev.key === 'Enter'){
      if(selected >= 0 && items.length){
        ev.preventDefault();
        if(ev.stopImmediatePropagation) ev.stopImmediatePropagation();
        pick(selected);
      }
      return;
    }
    if(ev.key === 'Escape'){
      ev.preventDefault();
      if(ev.stopImmediatePropagation) ev.stopImmediatePropagation();
      hide();
    }
  }

  function attach(el){
    if(!el || el.__uiStockBound) return;
    if(el.disabled || el.readOnly) return;
    el.__uiStockBound = 1;
    el.setAttribute('autocomplete', 'off');
    el.setAttribute('spellcheck', 'false');
    el.setAttribute('role', 'combobox');
    el.setAttribute('aria-autocomplete', 'list');
    el.setAttribute('aria-expanded', 'false');
    if(!el.id){ panelSeq++; el.id = 'uiStockInput' + panelSeq; }
    el.setAttribute('aria-controls', 'uiStockSuggestPanel');
    el.addEventListener('focus', function(){
      if(el.__uiStockSuppress) return;
      setTimeout(function(){ if(document.activeElement === el) load(el, el.value || ''); }, 60);
    });
    el.addEventListener('input', function(){
      if(el.__uiStockSuppress) return;
      clearTimeout(timer);
      timer = setTimeout(function(){ load(el, el.value || ''); }, 220);
    });
    el.addEventListener('keydown', onKey, true);
    el.addEventListener('blur', function(){
      setTimeout(function(){
        if(panel && panel.classList.contains('on') && active === el && document.activeElement !== el) hide();
      }, 130);
    });
  }

  function scan(){
    var nodes = document.querySelectorAll('input[data-stock-suggest]');
    for(var i=0;i<nodes.length;i++) attach(nodes[i]);
  }

  function boot(){
    ensurePanel();
    scan();
    if(document.body && typeof MutationObserver !== 'undefined'){
      new MutationObserver(function(){ scan(); }).observe(document.body, {childList:true, subtree:true});
    }
    setTimeout(scan, 300);
    setInterval(scan, 2000);
  }
  if(document.readyState === 'loading') document.addEventListener('DOMContentLoaded', boot);
  else boot();
})();

/* ===== LLM 推理强度按模型识别（玩家端/管理端共用） ===== */
{{LLM_REASONING_JS}}
`
