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
.btn.mini{height:var(--ui-control-h-xs)!important;min-height:var(--ui-control-h-xs)!important;padding:0 8px!important;border-radius:var(--ui-radius-xs)!important;font-size:10px!important;font-weight:600!important;gap:4px}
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
  font-size:10px!important;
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
  font-size:10px!important;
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
  font-size:10px!important;
  font-weight:600!important;
  line-height:1!important;
  letter-spacing:0!important;
  white-space:nowrap;
}

/* 表单标签与提示：统一字号和颜色 */
.field label,.src-form label,.src-health-ctl label,.sys-cfg-field label{
  color:var(--ui-muted)!important;
  font-size:11px!important;
  font-weight:400!important;
  letter-spacing:.02em!important;
  line-height:1.4!important;
}
.hint{font-size:10px!important;color:var(--ui-dim)!important;line-height:1.6!important}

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

/* 弹出层底部统一分隔线与间距 */
.modal-actions{padding-top:12px!important;margin-top:14px!important;border-top:1px solid var(--ui-line-soft)!important;gap:8px!important}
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
      var min = parseFloat(getComputedStyle(el).getPropertyValue('--auto-grid-min')) || 0;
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
      var cols = chooseGridCols(n, max);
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
    requestAnimationFrame(function(){ scheduled = false; fitGrids(); fitAll(); });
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
`
