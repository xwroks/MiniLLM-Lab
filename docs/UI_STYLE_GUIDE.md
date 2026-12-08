# AI股灵全站 UI 组件统一规范

> 适用版本：v4.9.2 起。适用于管理端 `:8900/admin` 与玩家端 `:8800` 的所有现有页面、弹窗、抽屉、表格、表单和后续新增页面。  
> 强制原则：**新增或修改网页时，组件样式只能复用 `cmd/web/ui_kit.go` 的统一组件，不得在页面内另起一套控件尺寸。**

## 1. 唯一组件源

- 统一组件样式：`cmd/web/ui_kit.go` 中的 `uiKitCSS`。
- 两个页面模板都必须包含 `{{UIKIT_CSS}}`，由 `renderPageTemplate()` 注入。
- 页面内 CSS 只允许写布局、栅格、业务色和特殊装饰；**不得覆盖控件的高度、内边距、字号、圆角、边框和焦点态**。
- 新增页面若没有 `{{UIKIT_CSS}}`，或新增了未使用 `.input` / `.ui-check` / `.btn` 的控件，`go test ./cmd/web -run TestUIPages` 会失败。

## 2. 设计令牌

| 令牌 | 值 | 用途 |
|---|---|---|
| `--ui-control-h` | 36px | 输入框、下拉、标准按钮 |
| `--ui-control-h-sm` | 30px | 交易快捷按钮、紧凑操作 |
| `--ui-control-h-xs` | 26px | mini 按钮、密集页签 |
| `--ui-radius` | 9px | 标准控件、标准按钮 |
| `--ui-radius-sm` | 7px | 紧凑控件、分段选择器 |
| `--ui-radius-xs` | 6px | mini 按钮、密集页签 |
| `--ui-radius-card` | 14px | 主卡片、弹窗卡片 |
| `--ui-font-size` | 12px | 标准控件与按钮文字 |
| `--ui-line` | `#28425f` | 控件描边 |
| `--ui-accent` | 管理端青绿 / 玩家端青蓝 | 焦点、选中、主操作 |

数字步进器是唯一允许的微控件例外：箭头按钮固定 `20×14`，圆角 `4px`，只用于数字输入框右侧。

## 3. 表单控件

| 组件 | 必须使用的类/结构 | 规范 |
|---|---|---|
| 文本框、密码、数字、日期、搜索 | `class="input"` | 高 36px，圆角 9px，字号 12px，内边距 `0 11px` |
| 下拉框 | `class="input"` + `<select>` | 高 36px，统一自绘箭头，右侧内边距 34px |
| 多行文本 | `class="input"` + `<textarea>` | 最小高度 78px，内边距 `9px 11px`，行高 1.55 |
| 复选框 | `class="ui-check"` | 16×16，圆角 4px，选中背景使用 `--ui-accent`，勾为深色 |
| 表单标签 | 原有 `.field` / `.sys-cfg-field` / `.src-form` 结构 | 字号 11px，颜色 `--ui-muted`，行高 1.4 |

不要再使用浏览器原生复选框、原生数字步进器、原生下拉箭头或页面自定义 6/7/8/10px 圆角的输入框。

## 4. 按钮

| 场景 | 类 | 高度 |
|---|---|---|
| 标准操作 | `btn` | 36px |
| 次要操作 | `btn btn-ghost` | 36px |
| 主操作 | `btn btn-primary` 或 `btn primary` | 36px |
| 紧凑操作 | `btn btn-ghost mini` / `btn mini` | 26px |
| 弹窗底部 | `.modal-actions button` | 36px |
| 交易快捷操作 | `.quick button` / `.trade-actions button` / `.auto-actions button` | 30px |
| 顶部/设置页签 | `.tabs button` / `.set-tabs button` / `.v46-tab` | 34px |
| 分段选择器 | `.seg` / `.seg button` | 外框 36px / 选项 30px |

- 标准按钮不得用内联 `padding`、`font-size`、`height`、`background`、`border` 覆盖。
- 主按钮只用于一个区域的主操作；同一区域不得出现两个视觉权重相同的主按钮。
- 危险操作使用 `btn-danger` / `.btn.danger`；警告操作使用 `.btn.warn`。
- 所有按钮必须有 hover、active、focus、disabled 状态。

## 5. 标签、卡片、表格

- 状态标签统一 `.pill` / `.v46-badge` / `.src-pill` / `.tag`：高 20px，圆角 999px，字号 10px。
- 主卡片统一 14px 圆角；卡片内边距按页面布局设置，但不得改变圆角。
- 表格数字列使用等宽数字和右对齐；文本列左对齐；表头字号 10–11px，正文 11–12px。
- 弹窗、抽屉、Toast 统一使用同一套深色背景、描边、圆角和间距。
- **右侧内容区自适应宽度**：管理端 `.main` 及所有一级页面容器必须 `width:100%`，禁止设置 `max-width` 固定上限（如 1400px）；宽屏必须铺满可用宽度。需要限制阅读宽度时只对正文段落单独设 `max-width`（如 `.src-hero p`）。
- **表格列宽全站自动计算**：页面模板必须加载 `{{UIKIT_JS}}`；不得手写固定列宽、`colgroup` 像素宽或单列 `.fit-flex`。`uiKitJS` 在每次渲染/刷新后按“每列最长文案”重算，统一规则如下：
  - 离屏克隆量出每列 max-content 自然宽，作为“内容基线”（另加 16px 呼吸位）。
  - 列宽下限按内容类型区分：名次/序号 64，普通短列 76，文本列 112，操作列 120；避免 20–60px 的挤压列。
  - 弹性列 = 自然宽 ≥220px 或表头属于 详情/原因/错误/端点/备注/说明/内容/地址/URL/消息/摘要/路径/请求/响应/日志；弹性列最多占 480px。
  - 空间不足：有弹性列时优先保它 55% 表宽，短列按比例压到下限；无弹性列时只压缩高于下限的部分，超出单行省略并写 `title`。
  - 空间充足：先每列加 12px 呼吸位；剩余宽度在所有未封顶列之间**等量分配**，保留内容差异但不让某一列独占；普通列最高 380px，弹性列最高 480px。封顶后若仍有富余，只补到未封顶列；全部封顶则停止扩张，表格宽度按列宽合计收住。
  - 最终再执行一次封顶校验（普通 380 / 弹性 480），防止任何分支产生超宽列；表格宽度预留 36px 右侧安全区，最后一列不贴边、不被容器裁切。
  - 每次刷新、窗口尺寸变化、内容变化（MutationObserver）、5 秒轮询都会按签名变化重算；签名未变则跳过。

- **表格禁止撑破容器**：`table-layout:fixed`，单元格统一 `overflow:hidden;text-overflow:ellipsis;white-space:nowrap`；列总宽不足时允许表格横向滚动，不得让超长 URL、原因、端点把页面撑宽。
- **超长文案必须单行截断**：任何单元格/标题/列表项文字超出可用宽度时，CSS 省略为 `…` 并写入完整 `title`；禁止换行撑高表格行或把相邻列挤窄。
- **手动声明列宽仅限例外**：确实需要人工控制的表格加 `data-autofit="off"`，并在对应设计说明中注明理由；默认不得关闭。

## 6. 新增/修改页面检查清单

1. 页面模板有 `{{UIKIT_CSS}}` 与 `{{UIKIT_JS}}`。
2. 所有文本/数字/日期/搜索输入框有 `class="input"`。
3. 所有 `select`、`textarea` 有 `class="input"`。
4. 所有复选框有 `class="ui-check"`。
5. 按钮使用 `btn` + 变体；紧凑按钮加 `mini`。
6. 页面 CSS 不覆盖控件高度、内边距、字号、圆角、边框、焦点态。
7. 不写按钮内联视觉样式；布局 margin 可以保留。
8. 用真实浏览器检查管理端和玩家端：输入框 36px、复选框 16px、标准按钮 36px、mini 按钮 26px、页签 34px、分段选择器外框 36px/选项 30px。
9. 运行 `go test ./cmd/web -run TestUIPages -count=1`。
10. 构建后重启 8800/8900，检查 console/network 无报错。

## 7. 自动化约束

`cmd/web/ui_style_test.go` 会检查：

- 双端页面都包含并成功渲染 `{{UIKIT_CSS}}` 与 `{{UIKIT_JS}}`。
- 非复选框输入框、`select`、`textarea` 必须带 `.input`。
- 复选框必须带 `.ui-check`。
- 按钮不得带内联的 padding/font-size/background/border/color/height/width/border-radius。

`scripts/build.bat` 在构建前执行该测试；测试失败时构建直接终止。

## 8. v4.10.0 新增组件（强制复用）

| 组件 | 必须使用的类/结构 | 规范 |
|---|---|---|
| 资讯列表项 | `.news-list` > `.news-item` | 卡片圆角 10px，外链必须 `color:inherit;text-decoration:none`，`cursor:pointer` |
| 板块热度卡 | `.sector-grid` > `.sector-card` | 最小宽 190px，自适应栅格；涨跌色只用 `.up` / `.down` / `cls()` |
| 每日任务行 | `.task-row` + `.task-row.done` | 左侧状态位 22px，标题 12px，说明 10px，XP 等宽数字右对齐 |
| 资讯/曲线空态 | `.news-empty` / `.curve-empty` | 统一弱化文字、居中；不得用裸 `<div class="hint">` 拼临时样式 |
| 环图图例 | `.donut-legend` | 8×8 色块 + 10px 文字，图例必须位于 SVG 之外，禁止压在环图上 |
| 来源徽标条 | `.src-ai-strip` > `.src-chip` | 只读状态使用 `i/b/em` 三段，禁止另起全宽列表样式 |

**统一约束**：任何新增页面或模块，链接文字不得使用浏览器默认蓝色/下划线；列表项、卡片、空态、图例必须复用上表类名。新增类若与既有组件视觉冲突，先扩展 `uiKitCSS` 或本规范，不得在业务页面里写一次性样式。

## 9. 后续新增页面验收口径

1. 先在本规范登记组件类名，再写页面。
2. 页面内联样式只允许布局（宽高、间距、栅格），颜色、字号、圆角、描边必须走令牌或既有类。
3. 真实浏览器逐页检查：默认链接色、悬停手形、图例遮挡、空态高度、2 人/3 人榜单布局。
4. 检查 console 与 network 无 4xx/5xx（登录态探测必须走 `/api/session`，不得用受保护接口试错）。

## 10. 数据驱动自适应栅格（v4.15.0 强制）

适用于所有数量会随账号资格、筛选条件、实时数据或窗口宽度变化的图表卡、指标卡、榜单卡、指数卡、板块卡和雷达卡。

- 必须使用 `repeat(auto-fit,minmax(...))`，优先复用 `uiKitCSS` 的 `.auto-grid`；禁止 `repeat(4,1fr)`、`repeat(6,1fr)` 等固定列数。
- `uiKitJS` 在每次渲染和窗口缩放后按“最小卡宽 + 当前卡数量”重算列数，优先选择能整除卡数量的列数，避免最后一行只剩一张孤卡。
- 标准写法：`<div class="auto-grid" style="--auto-grid-min:190px;--auto-grid-gap:8px">`；页面 CSS 只声明变量，不覆盖 `grid-template-columns`。
- `auto-fit` 会让空轨道折叠，少量卡片自动铺满整行；卡片默认 `align-items:stretch`，同一行高度一致。
- 加载中、空态、错误提示必须 `grid-column:1/-1`，不得只占一个卡片格。
- 媒体查询只允许调整 `--auto-grid-min` / `--auto-grid-gap`，不得改回固定列数。
- 结构性布局（表单双列、交易盘口、左右分栏、固定模式页签）可保留固定列，但必须在设计说明中注明“非数据数量驱动”。
- 验收至少覆盖 1、3、4、6、30 个条目场景：不得出现空列、孤立半行卡片或卡片宽度失控。

后续新增页面验收增加第 5 项：新增图表/卡片栅格时，按本节检查 `auto-fit` 与空态跨列。
