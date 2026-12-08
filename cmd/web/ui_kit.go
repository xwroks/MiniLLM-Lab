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

/* 长文本单行截断：超出部分显示省略号，完整内容见 title 提示 */
.ellipsis{display:block;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ellipsis.cell{max-width:320px}

/* 弹出层底部统一分隔线与间距 */
.modal-actions{padding-top:12px!important;margin-top:14px!important;border-top:1px solid var(--ui-line-soft)!important;gap:8px!important}
`
