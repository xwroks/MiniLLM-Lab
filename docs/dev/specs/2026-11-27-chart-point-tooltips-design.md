<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# 图表数据点点击提示设计

日期：2026-11-27
状态：已确认，待实现
范围：`docs/v2/charts/` 下的 2D / 3D 图表运行时

## 1. 目标

让所有 2D / 3D 点图的数据点都可以点击，并在底部注解栏显示「名称 + 各轴坐标」的提示信息。复用现有提示框、引线和注解栏，不新增浮层，也不为每张图重复手写注解。

完成后的行为：

- 点击任意数据点，底部出现该点的提示，引线连回数据点。
- 点击另一个点切换提示；再次点击同一个点、或点击空白处收起。
- 3D 图中从数据点上按下并拖动仍然旋转视角；只有原地松开才切换提示。
- 已有注解点保留原有语义文案，普通点显示坐标。
- 纯装饰性的锚点不参与点选。

## 2. 交互规则

### 2.1 点击与拖拽

- 按下鼠标时记录起点和命中的目标，不立即切换提示。
- 移动距离不超过 `4px` 时视为点击：松开鼠标后切换提示。
- 移动距离超过 `4px` 时视为拖拽：
  - 3D 图进入轨道旋转，不切换提示；
  - 2D 图没有拖拽行为，但同样不切换提示。
- 点击空白处收起当前提示。
- 悬停在任意可点击数据点上时，光标变为 `pointer`；3D 空白处保持 `grab`，拖拽时变为 `grabbing`。

### 2.2 提示的显示与收起

- 提示统一显示在图表底部的注解栏中，使用现有 `.chart-callout` 样式和虚线引线。
- 同一时刻只显示一个提示。
- 鼠标移出画布不再自动收起；只由点击切换或点击空白处收起。
- 时间轴驱动的自动注解（`autoCallouts`）仍然可以设置当前提示；动画结束后保留最后一个提示，直到用户点击。
- 3D 时间轴中的 `callout` 步骤维持现状（当前不驱动提示），本次不扩展。

### 2.3 最近目标优先

- 注解点与普通数据点重叠时，按点击位置到两者的屏幕距离取最近的一个；距离相同时注解优先。
- 点击注解锚点时显示 `annotation.label` 原文案。
- 注解尚未被时间轴 `mark` 激活时，该位置按普通数据点处理。
- 普通数据点显示 `formatPointTooltip()` 生成的坐标文案。
- 注解点不额外拼接坐标，避免现有注解文案变长、语义变散。

## 3. 提示内容

### 3.1 名称

名称按以下顺序取第一个非空值：

1. 数据点自带的标签：3D 取 `point[3]`，2D 取 `point[2]`，仅接受非空字符串。
2. 系列名 `mark.label`：
   - 系列只有一个点时直接使用；
   - 系列有多个点时追加 ` #序号`（从 1 开始），例如 `lr=0.1 #3`。
3. `mark.id + " #序号"`，仅在图表显式设置 `mark.tooltips === true` 时使用。

### 3.2 坐标

- 2D 使用 `spec.axes.x` 和 `spec.axes.y`；3D 使用 `x`、`y`、`z`。
- 格式：`名称：轴名 数值 · 轴名 数值`。
- 分类轴（`axis.marks`）把数值映射为类目文字，例如 `吃`、`苹果`。
- 示例：
  - 3D：`猫：大小 0.25 · 凶猛 0.2 · 水生 0`
  - 2D：`lr=0.1 #3：学习率 0.1 · loss 3.2`

### 3.3 数值格式

新增 `formatTooltipValue(value)`，只用于提示文本，不改变现有 `formatNumber()` 的刻度行为：

- 非数字或非有限值：原样转字符串。
- `|value| < 1e-9`：显示 `0`，避免浮点噪声显示成 `4.4e-17`。
- 整数：原样显示，例如 `64000`。
- `|value| >= 0.001`：最多 3 位小数并去掉末尾 0，例如 `0.25`、`0.247`。
- `1e-6 <= |value| < 0.001`：最多 6 位小数并去掉末尾 0，例如 `0.000329`。
- `|value| < 1e-6`：科学计数法保留 2 位小数，例如 `1.23e-8`。

## 4. 可点击范围

### 4.1 默认参与规则

一个 `point` / `point3` 系列默认参与点选，当且仅当满足任一条件：

- `mark.label` 是非空字符串；
- 系列中至少一个数据点带有非空字符串标签。

这样可以把真正的数据点和「只用来挂注解环」的装饰锚点区分开：

- `attention-heatmap`、`confusion-matrix`、`sft-loss-mask` 等图中的小红点没有系列名，也没有点标签，属于装饰锚点，不参与点选。
- `gradient-descent`、`quantize-grid`、`vector-similarity` 等图有系列名或点标签，参与点选。

### 4.2 显式覆盖

- `mark.tooltips === false`：强制关闭该系列的点选，即使它有名字。
- `mark.tooltips === true`：强制开启；没有名称时用 `mark.id + " #序号"`。
- 未设置时按 4.1 的默认规则判断。

### 4.3 可见性与命中

- 只登记当前渲染进度下已经出现的点；动画尚未画出的点不可点击。
- 命中半径为 `16px`，取距离最近的点。
- 距离相同时取先登记的系列 / 点，保证结果稳定。
- 注解锚点与普通数据点重叠时，按屏幕距离取最近；距离相同才由注解优先。
- 动画重播或数据更新导致当前提示点不可见时，暂时隐藏提示；点重新出现后恢复显示。

## 5. 架构

### 5.1 `core.js`

新增纯函数，浏览器和 Node 测试共用：

- `pointMarkIsInteractive(mark)`：按 4.1 / 4.2 判断系列是否参与点选。
- `formatPointTooltip(mark, point, index, axes, dim)`：生成名称 + 坐标文案。
- `formatTooltipValue(value)`：按 3.3 格式化单个数值。
- `nearestTarget(targets, x, y, radius)`：在 `{x, y, ...}` 目标数组中返回 `{ target, distance }`，没有则返回 `null`。
- `resolveTarget(annotationHit, annotationsById, pointHit)`：按屏幕距离选最近目标；`annotationHit` 为 `{ id, distance } | null`，`pointHit` 为 `{ target, distance } | null`，距离相同注解优先。

这些函数不碰 DOM、不碰 three.js，可以直接在 `docs/v2/charts/tests/core.test.mjs` 中测试。

### 5.2 `backend-2d.js`

- 新增 `pointTargets`：每次 `render()` 重建，只包含当前可见、且 `pointMarkIsInteractive()` 为真的点。
- `addPoints()` 登记每个点的屏幕坐标、系列、序号和提示文案。
- 新增 `hitTarget(event)`：分别取得注解与数据点的距离，再用 `resolveTarget()` 取最近的目标。
- 用统一的 `activeTarget` 表示当前提示：
  - `{ kind: "annotation", id, label, tone }`
  - `{ kind: "point", id, label, target }`
- `drawAnnotations()` 继续负责注解提示；当 `activeTarget.kind === "point"` 时，把数据点提示一并交给现有 `placeCallouts()`。
- 用 `pointerdown` / `pointerup` 实现点击与拖拽阈值；`pointermove` 只更新光标，不再自动收起提示。
- 底部提示文字在存在可点数据点时显示「点击数据点查看提示」，只有注解时保留「点击空心圆点查看注解」。

### 5.3 `backend-3d.js`

- 新增 `pointTargets`：每次 `render()` 重建，保存每个可见点的世界坐标、系列、序号和提示文案。
- `hitPoint()` 在指针事件中把世界坐标投影到屏幕，再用 `nearestTarget()` 取得最近点和距离。
- 与 2D 共用同一套 `activeTarget` 语义和 `formatPointTooltip()`。
- `pointerdown` 记录起点与候选目标；移动超过 `4px` 才进入拖拽，避免从点上按下就无法旋转。
- 底部注解栏同时支持注解提示和数据点提示；引线每帧重新投影。
- 增加与 2D 一致的提示文字（有可点数据点时「点击数据点查看提示」，否则「点击空心圆点查看注解」），有提示时隐藏。

### 5.4 样式与图表模块

- 复用 `.chart-callout`、`.chart-leader`、`.chart-rail`、`.chart-hint`，不新增视觉样式。
- 不需要修改任何图表模块；`vector-similarity.js` 中的 7 个动物点已经全部带名称，自动获得点选能力。
- 生成物 `docs/v2/site/charts/*` 由 `docs/v2/build.py` 重新构建，不手工编辑。

## 6. 边界与权衡

- **性能**：每次 `pointermove` 做一次 O(n) 命中扫描。当前全部图表中单个图最多 46 个点，开销可以忽略；如果未来单个图超过约 500 个点，再考虑空间索引。
- **重叠点**：只显示最近的一个；同一位置有多个点时按登记顺序取第一个。注解点与数据点重叠时同样按屏幕距离取最近，距离相同才由注解优先。
- **触摸设备**：使用 Pointer Events，轻点等同点击；拖动旋转仍然可用。
- **键盘可达性**：本次不增加键盘操作，保持现有图表的交互边界。
- **自动注解**：2D 的 `autoCallouts` 时间轴仍可设置当前提示；由于不再「移开即收起」，最后一个自动注解会保留到用户点击。这是点击切换语义的自然结果。
- **动画重播**：活动提示点暂时不可见时隐藏气泡，但保留目标；点重新出现后恢复。
- **不做的内容**：不新增浮动气泡、不做每图自定义 tooltip 回调、不改图表数据格式、不把装饰锚点变成可点击点。

## 7. 测试

### 7.1 Node 单元测试

在 `docs/v2/charts/tests/core.test.mjs` 覆盖：

- 3D 带点标签：`猫：大小 0.25 · 凶猛 0.2 · 水生 0`。
- 2D 无点标签、系列多个点：包含系列名与 `#序号`。
- 单元系列：不追加 `#1`。
- 分类轴：数值映射为类目文字。
- 数值格式：整数、`0.25`、`0.000329`、`1.23e-8`、浮点噪声归零。
- `pointMarkIsInteractive()`：系列名、点标签、`tooltips: false`、`tooltips: true`、装饰锚点。
- `nearestTarget()`：半径内最近、超出半径返回 `null`、等距稳定，且返回 `{ target, distance }`。
- `resolveTarget()`：数据点明显更近时显示数据点，注解更近或等距时显示注解。

### 7.2 站点与回归

- `node --test "docs/v2/charts/tests/*.test.mjs"`
- `uv run pytest -q tests/test_charts.py tests/test_v2_tutorial.py`
- `uv run python docs/v2/build.py`
- `uv run ruff check .`（只涉及 Python 生成物时也要保持门禁通过）

### 7.3 手工验收

在构建后的教程站点中打开第 2 章 3D 词向量图：

- 依次点击 7 个动物点，底部都能出现「名称 + 大小 / 凶猛 / 水生」提示。
- 点击猫、老虎、金鱼时显示原有语义注解；点击狗、鲨鱼、兔子、鸟时显示坐标。
- 点击另一个点切换提示；再次点击同一点收起；点击空白处收起。
- 点击彼此接近的数据点时，显示距离点击位置更近的那个点的提示（鸟点不应被猫注解抢走）。
- 从任意数据点上按下并拖动，视角正常旋转且提示不切换。
- 检查一张 2D 点图（如 `gradient-descent`）和一张带 `autoCallouts` 的 2D 图，确认原有行为没有退化。

## 8. 涉及文件

- `docs/v2/charts/core.js`
- `docs/v2/charts/backend-2d.js`
- `docs/v2/charts/backend-3d.js`
- `docs/v2/charts/tests/core.test.mjs`
- `docs/v2/site/charts/*`（构建生成）
- 本文档

不涉及：图表模块、章节正文、数据快照、Python 运行时。
