<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录 2026-11-17 的图表/动画审计结论与当时的执行方案，可能已与后续版本不一致。
> 现行用法以 [教程说明](../../v1/README.md)、[内容质量标准](../../v1/QUALITY.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> 文中「执行记录」反映的是当次落地状态，不代表当前代码。

# 教程图表与动画全量审计 · 优化方案

- **日期**：2026-11-17
- **审计范围**：`docs/v1/content/*.md`（46 章）+ `docs/diagrams/*.svg`（44 张）+ `docs/v1/assets/*.svg`（8 张）+ `docs/v1/demos/*`（6 个 demo）+ `docs/v1/diagram-anim.css` + `docs/v1/theme.css` + `docs/build/*`（工程课）
- **目标**：让教程的**正文、图表、动画三者相互配合、正确无错、恰到好处**，并把本次审计的结论固化成自动门禁，防止回归。
- **状态**：执行中（见 §9 执行记录）

---

## 0. 决策摘要（先看这个）

| 类别 | 决策 | 理由 |
|---|---|---|
| 图表总数 | **77 张**（58 外部 `<img>` + 19 内联 `<svg>`） | 内联图此前被审计漏计，是本次新发现 |
| 缺图 | **不是缺文件**，是**缺表达**：所有被引用的 SVG 都存在且无死链 | `check_links.py` 已守住文件存在性；真正缺的是"图上没画出正文论点" |
| 数值/语义错误 | **必改**（约 25 处） | 图比正文更容易被当成事实，错误代价最大 |
| 图文不匹配 | **必改**（约 30 处） | alt/figcaption 宣称了图上不存在的东西 |
| 动画"浅" | **必改**（15 张只有 1 个关键帧 + 10 张 design-* 只用装饰动画） | 动画当前只表达"这里有流程"，不表达"这条流程在发生什么" |
| 全局动画层 | **重写而非删除** | 它对 19 张内联图是唯一动画源，删掉会让它们变成死图；但 `figure svg` 选择器命中 0 个，属死代码 |
| SVG 语义色 | **已修**（41 处 CSS 层叠覆盖） | `class="note" fill="#B45309"` 实际渲染成灰色，警示色/语义色全部失效 |
| 暗色主题 | **本期不做** | 全站无暗色令牌、无切换 UI；先做"底色交容器"为未来铺路 |
| 工程课补图 | **本期做最小集**（4 张） | 工程课 10 章零图零交互，但它是 v1 ch34–ch43 的手工副本，补图要同步防二次分叉 |
| 新门禁 | **必须做**（`scripts/audit/check_figures.py`） | 本次所有发现若无自动检查，下一轮必然复发 |

---

## 1. 审计方法

1. **脚本化全量扫描**：`docs/diagrams` + `docs/v1/assets` 共 52 个 SVG，逐个解析 `<style>`、`@keyframes`、`animation:`、`prefers-reduced-motion`、字号、viewBox、`role/aria`、`<title>`。
2. **逐章图文比对**：7 个并行审计代理按章节分组（basics+ch0–ch6 / ch7–ch13 / ch14–ch20 / ch21–ch27 / ch28–ch33 / ch34–ch43 / 共享层+demo+工程课），逐章核对「正文数字 ↔ 图中文字/数值 ↔ alt/figcaption ↔ 动画表达」，每条结论必须带 `文件:行号`。
3. **共享层深审**：`diagram-anim.css` 命中统计、`theme.css` 令牌、`demos/*.html` 可访问性、`build.py` 构建与门禁覆盖。
4. **交叉验证**：代理结论由我用脚本或直接读源文件复核（例如 CSS 层叠 bug、ch5 线性归一化、ch37 ragged/fixed 布局、demo tokenizer 正则）。

---

## 2. 全局结论（5 类硬问题）

### 2.1 渲染正确性：41 处语义色被 CSS 层叠吃掉 🔴

SVG 表现属性的优先级低于任何 CSS 规则。`class="note" fill="#B45309"` 在 `.note{fill:#4B5563}` 存在时**渲染成灰色**。

- **影响面**：14 个文件、41 处（activation-gradients 7、embedding-space 10、loss-curves 5、ngram-window 4、backprop-flow 3、design-evaluation 2、ffnn-lm-dataflow 2、softmax-crossentropy 2、design-control/design-layers/design-recovery/optimizer-comparison/vector-similarity/eval-threshold 各 1）。
- **后果**：红/绿/琥珀语义色（错误、正常、警告）全部退化为灰色，**警示色失效**。
- **处置**：✅ 已用 `scripts/audit/fix_diagram_fill_cascade.py` 把冲突元素的 `fill="…"` 改为内联 `style="fill:…"`，复检 0 处残留。

### 2.2 动画体系：三套水位并存，共享层半死 🔴

| 层级 | 覆盖 | 现状 |
|---|---|---|
| `docs/v1/assets/*.svg`（8 张） | ch26–ch33 | 只有 `flow`（虚线流动）+ `pulse`，关键帧逐字复用，**全是装饰** |
| `docs/diagrams/*.svg`（44 张） | 全部章节 | 约 20 种关键帧，其中 **15 张只有 1 个关键帧**（最浅） |
| `docs/v1/diagram-anim.css` | 仅 19 张内联图 | `.figure svg` 命中 19 ✅；`figure svg` 命中 **0** ❌（58 个 `<figure>` 里只有 `<img>`） |

另：`diagram-anim.css:23-26` 把作者写的 `stroke-width="1.5"`（63 处）批量改成 `1.75`，属于覆盖作者意图；`[stroke-width="3"]/[stroke-width="4"]` 规则命中 0 次。

### 2.3 表达深度：动画不表达"这件事在发生什么" 🔴

最典型：`design-training.svg` 画的是"训练内核"，动画却是"框在呼吸 + 回环箭头在滚动"——**训练循环本身没有转起来**；`design-serving.svg` 画"推理服务"，动画不表现"槽位占满 → 429"；`design-release.svg` 画"发布扇出"，动画不表现扇出。

**统一判据**：一张图的动画必须能回答"这张图讲的那件事，发生了什么变化"。做不到就是装饰。

### 2.4 图文一致性：alt/figcaption 宣称了图上没有的东西 🔴

- `safety-layers.svg` 标题/alt/figcaption 都说"输入、执行、输出三层"，**图里根本没有"执行层"节点**（中间盒是"模型/工具"）。
- `safety-layers.svg` / `capstone-loop.svg` 把 PII 标在**输入层**，正文 ch30.md:73 / ch33.md:138 明确 PII 脱敏在**输出层**。
- `agent-loop.svg` 标题写"观察→决策→工具→再观察"，盒链却从"任务/用户目标"起步、"观察"落在链尾；alt 用"决策"、图用"规划"、正文用"选择工具和参数"，**三套词**。
- `rag-flow.svg` 缺"索引"与"重排"两段，而 ch28.md:15 的 objective 明写"索引→召回→重排→生成"四段。
- `design-recovery.svg` 标题/框内/caption 三处宣称"五件套"，框内只列 3 项。
- `design-control.svg` 标题宣称"幂等"，**全图没有幂等元素**；非法转移红弧画成 queued→paused，正文判据是 queued→**pausing**。
- `design-training.svg` 标题"一圈四步"，正文与 front-matter 都说**七步**。

### 2.5 数值/事实错误：图比正文更容易被当事实 🔴

| 图 | 错在哪 | 正确值 |
|---|---|---|
| `softmax-crossentropy.svg` | "线性归一化只有 37%" | 线性归一化 = 3.0/(2.5+1.0+0.5+3.0−1.0) = **50%**（37% 是取绝对值后的结果） |
| `design-data.svg` | "文件大小 = 4 × count × seq_len" | 实现是 **ragged（变长）**：`4 × 有效 token 总数`；`llm_lab/data/datasets.py:5-9` |
| `ch37.md:100` | "生产实现用的是上一节的定宽 memmap" | 生产实现是**变长** memmap（token 平铺 + `*_offsets.bin`） |
| `design-training.svg` | "一圈四步" | **七步**（`zero_grad→forward→loss→backward→clip→step→zero_grad`） |
| `design-requirements.svg` | "中断恢复逐位一致" | 需求验收是 **loss 逐步一致（差值 < 1e-6）**；"逐位一致"是 ch39 恢复实验的说法 |
| `design-layers.svg` | 非目标只有 3 项 | 正文是 4 项（漏了**云原生**） |
| `design-runnable.svg` | 子命令写 doctor/prepare/train | 正文写 **train / check**（CLI 全集 9 个） |
| `design-evaluation.svg` | 只有 loss 一个指标 | 正文是 **loss / perplexity / 偏好准确率** 三个 |
| `design-serving.svg` | 标题承诺"健康" | **无 `/health` 节点**；且 429 框孤立无连线 |
| `ch27` LoRA | 图里出现 r=32→1.56%、r=64→3.13% | 正文称"约 0.1%–1%"，**需正文加限定**（r=8/16 才是正文口径） |
| `ch7 activation-gradients.svg` | caption 说"左/右"，实际是"上/下" | 方位词错；且"饱和区"橙框压在 ReLU' 恒为 1 的平台上 |
| `ch22 training-memory.svg` | "7B / 4096 上下文 ≈ 4–8GB" | 与常规配置量级不符，**须按正文口径重算** |
| `demo tokenizer.html:79` | `replace(/\\s/g,"")` | 匹配的是字面反斜杠+s → 字符数被高估（24 应为 22） |

---

## 3. 图表与动画设计规范（执行时的唯一真源）

### 3.1 关键帧词汇表

**共享装饰类**（只允许这 7 个名，参数必须落在档位内）：

| 名称 | 语义 | 作用对象 | 缓动 | 时长 | 参数 |
|---|---|---|---|---|---|
| `flow` | 沿箭头流动 | 带 `marker-end` 的 line/path | `linear` | 1.6s | `stroke-dasharray:7 5`，终值 `stroke-dashoffset:-24`（=2 个 12px 周期，必须整周期，否则流动会"跳一下"） |
| `pulse` | 节点呼吸 | 节点 rect/circle | `ease-in-out` | 3.0s | opacity `0.6 ↔ 1` |
| `beat` | 关键节点强调 | 关键节点 | `ease-in-out` | 3.2s | opacity `0.55 ↔ 1` |
| `glow` | 弱提示辉光 | 次要连线 | `ease-in-out` | 2.4s | opacity `0.5 ↔ 1` |
| `grow` | 入场生长 | 条形/柱/点 | `ease-out` | 0.9s | `scaleX 0→1` 或 `width 0→N` |
| `sweep` | 扫描/进度 | 扫描区/进度条 | `linear` | 2.0s | `translateX` 周期运动 |
| `zone` | 区域高亮 | 背景区块 | `ease-in-out` | 4.0s | opacity `0.08 ↔ 0.16` |

**语义类**（表达"这件事在发生什么"，必须 camelCase 且 ≥2 个词、能自解释）：
`stageIn`（分段依次点亮）、`travel`（实体沿路径流动）、`snap`（吸附到格点）、`deflate`（压缩/收缩）、`route`（分支选择）、`reject`（非法/阻断闪烁）、`verify`（校验通过）、`evict`（被推出窗口）、`fanout`（扇出）、`diverge`（发散）、`hashReveal`（校验和滚出）…

> 语义类关键帧**不受共享档位约束**，但每条必须在 `@media (prefers-reduced-motion: reduce)` 中显式关闭并复位到终态（opacity/transform/dashoffset）。

### 3.2 语义动画模式库（新增图与改图时直接取用）

| 模式 | 关键帧 | 用在哪类图 |
|---|---|---|
| **分阶段推进** | `@keyframes stageIn{from{opacity:0;transform:translateY(6px)}to{opacity:1;transform:none}}` + 每阶段 delay 递增 0.2–0.5s，`forwards` | 流水线、状态机、阶段流程 |
| **实体旅行** | `@keyframes travel{from{transform:translateX(0);opacity:1}to{transform:translateX(Npx);opacity:0}}` + 逐个 delay | token 流动、数据加工、请求流 |
| **吸附量化** | `@keyframes snap{0%{transform:translateX(-26px);opacity:.3}30%,70%{transform:none;opacity:1}100%{transform:translateX(26px);opacity:.3}}` | 量化、离散化、采样 |
| **漏斗筛选** | 候选点 `@keyframes drop{to{opacity:.15;transform:scale(.6)}}` 逐个 delay | 召回→重排、Top-K |
| **阻断分支** | `@keyframes reject{0%,100%{opacity:1}50%{opacity:.25}}` + 叉号 `scale(0→1.2→1)` | 非法转移、护栏拦截、门禁失败 |
| **分支选择** | `@keyframes route{0%,40%{fill:#EDF2FF;stroke:#1D4ED8}50%,100%{fill:#fff;stroke:#D8D3CB}}` | 路由器、策略分叉 |
| **校验闸门** | 绿/红两个出口 + `@keyframes verify` | 指纹校验、恢复门禁 |
| **扇出** | `@keyframes fanout{from{transform:scale(.4);opacity:0}to{transform:none;opacity:1}}` 逐个 delay 0.3s | 发布、多版本位 |
| **发散** | `@keyframes diverge{to{stroke-dashoffset:-40}}` + 曲线变陡 | 梯度爆炸、lr 过大 |
| **计数/步进** | `step n / max m` 徽标 + `@keyframes badgePop` | Agent 循环、训练步 |
| **窗口滑移** | `@keyframes slide{from{transform:translateX(0)}to{transform:translateX(Npx)}}` | 滑窗注意力、上下文 |
| **压缩** | `@keyframes deflate{from{width:40%}to{width:5%}}` | padding 率、分桶收益 |

### 3.3 SVG 文件结构规范

```xml
<svg viewBox="0 0 1000 320" role="img" aria-label="一句话说清这张图在讲什么" xmlns="http://www.w3.org/2000/svg">
  <title>一句话说清这张图在讲什么</title>
  <style>
    /* 共享类 + 语义类；颜色只在这里定义，不在元素上写 fill 属性 */
    .flow{stroke-dasharray:7 5;animation:flow 1.6s linear infinite}
    @keyframes flow{to{stroke-dashoffset:-24}}
    @media (prefers-reduced-motion: reduce){
      .flow{animation:none;stroke-dasharray:none}
    }
  </style>
  <rect class="bg" width="1000" height="320" fill="#FAF8F5"/>  <!-- 或 class="bg" 由样式表统一 -->
  ...
</svg>
```

- **颜色**：只在 `<style>` 里用类定义（`.note-warn{fill:#B45309}`），**禁止**在元素上写 `fill` 表现属性与类名并存（§2.1 的坑）。
- **字号**：最小 12px（缩放到 1024px 容器后仍 ≥12px）；正文主字号 13–15px。
- **viewBox 宽度**：统一 1000（或按内容需要 780/1324，但内容必须铺满画布，不留大片空白）。
- **无障碍**：`role="img"` + `aria-label` + `<title>` 三件套；作为 `<img>` 引用时由正文 `alt` 提供名称，但 SVG 自带仍需（可独立打开/复用）。
- **降级**：每条动画在 `prefers-reduced-motion: reduce` 里必须 `animation:none` 并把终态属性复位（否则会出现"动画停在中途"的破图）。

### 3.4 正文章节引用规范

```html
<figure style="margin:24px 0;text-align:center">
  <img src="../diagrams/X.svg" alt="……" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">……</figcaption>
</figure>
```

- 路径统一 `../diagrams/*.svg`（`site/assets/` 写法废弃）；
- `margin:24px 0` 统一（`22px` 废弃）；
- **每个 `alt` 必须只描述图上看得见的元素**，不得出现图上没有的层/步骤；
- **每个 `figcaption` 必须点名图中的节点**，让读者能对照。

---

## 4. 分章问题清单与处置（46 章）

### 4.1 基础与 ch0–ch6

| 章 | 图 | 问题 | 处置 |
|---|---|---|---|
| basics | 7 张 | 全部有动画但为装饰级 | 抽样升级 2–3 张最浅的（见 §5） |
| ch0 | learning-map | 合规 | 加 `<title>`/`role` |
| ch1–ch6 | 内联 SVG | **19 张内联图全部无语义动画**，只靠全局层做统一淡入/箭头流动/圆点呼吸 | 给内联图补语义动画（见 §5） |

### 4.2 ch7–ch27

| 章 | 图 | 关键问题 | 处置 |
|---|---|---|---|
| ch7 | activation-gradients | caption 方位词错（上/下）；饱和区橙框压住 ReLU 平台；语义色被覆盖 | 修文案 + 移橙框 + 修色 + 动画升级 |
| ch5 | softmax-crossentropy | "线性归一化 37%" 数学错误 | 改 50%，并在正文补同一组数字 |
| ch12 | embedding-space | 9 处语义色被覆盖 | 已修（§2.1） |
| ch21 | kv-cache | 合规 | 动画可升级（token 逐个进缓存） |
| ch22 | training-memory | 显存数字量级存疑 | 与正文对齐后重算 |
| ch27 | lora-adapter | 图中 r=32/64 参数比例超出正文"0.1%–1%" | 正文加限定 |
| ch28–ch33 | assets/*.svg | 见 §4.3 | 整体并轨到 `docs/diagrams/` |

### 4.3 ch28–ch33（assets 组，动画水位最低）

| 图 | 问题 | 处置 |
|---|---|---|
| `rag-flow.svg` | 缺索引/重排两段；无 top-k 数量；终点多一个"回答" | 补离线支线 + rerank 漏斗 + 命中高亮 + 改 caption |
| `agent-loop.svg` | 盒链顺序与标题相反；"观察"落在链尾；无终止出口；回边压文字 | 重排四格 + step 徽标 + 三个终止出口 + 上移回边 |
| `safety-layers.svg` | **没有"执行层"节点**；PII 标错层；末盒"用户护栏"是残留；无拦截分支 | 补执行层 + 移 PII 到输出层 + 三层拦截分支 + 穿透光带 |
| `quantization-flow.svg` | 终点只画 int8；反量化画成必经；无 qmax/clamp/误差/离群值 | 主线终点改 W4A16/W8A8 + 格点吸附 + 离群值撑大 scale + clamp |
| `long-context.svg` | 三道门只是呼吸闪，未表达"三者缺一不可" | 三关串联 + 总闸 |
| `capstone-loop.svg` | 检索/工具合并成一个盒（"工具优先"看不见）；PII 标错层；12 项指标只画 4 项 | 拆路由菱形 + 分层指标 + 闭环回边动画 |

### 4.4 ch34–ch43（工程课组）

| 图 | 问题 | 处置 |
|---|---|---|
| `design-requirements.svg` | "逐位一致"口径错；非目标漏"云原生"；用户/场景被裁剪 | 修文案 + 四格一次性点亮 + 需求→判据连线 |
| `design-layers.svg` | 三类违规只画一类；无"谁在拦"角色；viewBox 680 致右缘背景裁切；红字被覆盖 | 补三类违规 + 检查器角色 + 修 viewBox + 红弧依次闪 |
| `design-runnable.svg` | 子命令与正文不符；缺 runtime 档位图 | 改子命令 + 阶段推进 + 退出码轮播 |
| `design-data.svg` | **公式与正文相反**；"定宽"与实现不符；padding 数字丢失 | 改公式与布局 + 40%→5% 压缩动画 + 变长布局新图 |
| `design-training.svg` | "一圈四步" vs 七步；缺 scheduler/clip；核心症状（漏 zero_grad 发散）未画 | 改七步 + 补节点 + 漏 zero_grad 分叉动画 |
| `design-recovery.svg` | "五件套"只列 3 项；双指纹缺失；无原子写时序 | 补五件套 + 语义/运行时指纹分支 + tmp→replace 动画 |
| `design-evaluation.svg` | 只画 loss；无 perplexity/偏好；×100/×10 颜色失效 | 补三指标 + 权重条生长 + 截断上限标红 |
| `design-serving.svg` | 无 /health；429 孤立；无排队 vs 快速失败分叉；无上下文预算 | 补 /health + 分叉 + 槽位占用动画 + 预算漏斗新图 |
| `design-control.svg` | 标题承诺幂等但全图无幂等；非法转移画错边（应 queued→pausing）；缺 resume/cancel；准入只有一行字 | 补幂等/准入/两条边 + 状态机推进 + 对账分支新图 |
| `design-release.svg` | 十二步流水线未画；六版本位未画；三层测试被压成短语 | 补扇出 + 逐层通过 + 退出码判定 + 流水线新图 |

### 4.5 逐章问题明细（执行依据，来自 7 个并行审计代理）

> 每条都必须带 `文件:行号`；处置列是可直接执行的改法。标 🔴 = 事实/语义错误（必改），🟠 = 图文不匹配（必改），🟡 = 动画深度/可读性（可批量处理）。

#### 4.5.1 basics / ch0–ch6（代理 g1）

| 位置 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `docs/v1/content/basics.md:124`、`:131`、`ch4.md:117`、`:123`、`labs/22_optimizers.py` | 🔴 | 都写「SGD 会震荡、Momentum 更稳」；但 `optimizer-comparison.svg:82` 图例与 `labs/22_optimizers.py` 实测（SGD lr=0.04 单调衰减、Momentum 才摆动）指向相反 → **图对、正文错** | 统一改成「步子太小的 SGD 在陡峭方向几乎不下降；Momentum 在陡峭方向来回摆动但仍收敛；Adam 自适应步长最快」；同步改实验脚本输出文案 |
| `docs/diagrams/vector-similarity.svg:29-31`、`:49`、`:53`、`:54`、`:31` | 🔴 | 猫(140,340)→(430,250)=17.2°、金鱼→(230,120)=67.8° ⇒ 夹角 50.6° ⇒ cos≈0.64，却标「cos ≈ 0.15」；两条弧画的是与 x 轴夹角；金鱼线 `#94a3b8` 对比度 2.4:1 | 金鱼终点改 `(108,122)`、老虎终点改 `(459,189)`（夹角 81.4°/8.1°）；两弧改为连接两向量方向的弧、半径统一 100；加 `<animateTransform type="rotate" from="-17.2 140 340" to="-81.4 140 340" dur="4s">` 演示「夹角越小相似度越高」，两个 cos 数值用 `steps(1)` 交叉淡入；连线色改 `#6B7280` |
| `docs/diagrams/matrix-transform.svg:5`、`:29`、`:31-33` | 🔴 | `.ghost{fill:none}` 覆盖 `:29` 的 `fill="rgba(34,197,94,.12)"` → 绿色目标框失去填充；SMIL 形变不受 reduced-motion 拦截 | `.ghost{stroke-dasharray:6 5;opacity:.6}` + 新增 `.target{fill:rgba(34,197,94,.12)}`；`@media` 内加 `animate,animateMotion,animateTransform{display:none}` 并给 polygon 静态 points；values 扩成「原方形→拉伸→旋转 45°→复位」四段（dur 6s）以兑现 caption「拉伸、旋转、投影」 |
| `docs/v1/content/ch4.md:32-52`（内联图 4-1） | 🔴 | 曲线是 W 形，绿「最低点」标在 Loss 最高处；轨迹 5 点偏离曲线 12.8–57.9px；后两根梯度箭头指向上坡 | 曲线改单峰凸抛物线 `M 60 60 Q 300 340 560 60`（谷底 (300,200)）；轨迹改 (120,121)(180,165)(240,191)(300,200)；三根箭头全指向右下坡 |
| `docs/diagrams/gradient-descent.svg:6`、`:40`、`:47`、`:28-33` | 🔴 | `@keyframes pulse` 死代码；`.trail` 动画挂在 `<circle stroke="none">` 上完全不可见；红球无任何动画却被 caption 承诺「沿损失曲线下山」，且比谷底低 50px；右半侧三根箭头指向右上（远离谷底） | 轨迹改真实 `<path class="trail">` 折线 + dash 流动；球加 `<animateMotion path="M 120,120 C 180,180 240,290 420,310" dur="6s" keyPoints="0;0.92;1">`（末段减速=梯度变小）；箭头改左下；`@media` 内加 `animate,animateMotion{display:none}` |
| `docs/v1/demos/gradient.html:31` | 🔴 | 「lr≈0.5 会来回震荡」错：L(w)=(w−3)² 下 lr=0.5 一步正好落谷底 | 改成「lr=0.5 恰好一步落到谷底；lr>0.5 起来回震荡，lr=1 等幅震荡，lr>1 发散」 |
| `docs/diagrams/softmax-crossentropy.svg:9-12`、`:84` | 🔴🟠 | 概率条 width 写死不生长；脚注「线性归一化只有 37%」口径未定义（按带符号和=50%、按绝对值和=37.5%） | 改「按带符号和归一化只有 50%」并画出线性对照条；五根条加 `grow` 动画（`transform-box:fill-box` + `scaleX` + 递进 delay）；`:84` 拆两行 |
| `docs/diagrams/neuron-flow.svg:5-8`、`:40` | 🟠🟡 | 动画只有连线流动+方框呼吸，未演「加权求和」与 ReLU；图内手算（z=1.2）与正文代码（z=0.35）两套数字 | 图内数字改成与正文代码一致；加三路 `xᵢwᵢ` 数字依次点亮 + Σ 递增 + ReLU 折线与标记点 |
| `docs/diagrams/optimizer-comparison.svg:82` | ✅ | 与实验一致；仅 12px→12.3px 为全批最小 | 字号提到 13px |
| `docs/v1/content/basics.md:110-111`、`:193`、`:206`、`:228`、`:230-231` | 🟠 | alt/caption 承诺「拉伸、旋转、投影」但只有拉伸；alt 只写反向传播但图是双向通道；「micro=8 累积 4 步」无可视化；「三级跳」与 `model-evolution.svg` 7 阶段冲突 | alt/caption 与图对齐；补 `gradient-accumulation.svg`；caption 改 7 阶段 |
| `docs/v1/content/ch0.md:140` | 🟠 | alt 写「十章主线」与 caption「10 组主线」/SVG「46 章 · 10 组主线」互斥 | alt 统一为「46 章学习路线：10 组主线 + 基础补强」 |
| `docs/v1/content/ch0.md:39-47` | 🟡 | AI 家族树、下一 token 概率两个核心论点零配图 | 补 `ai-family-tree.svg` + `next-token-prediction.svg` |
| `docs/v1/content/ch1.md:33-52`、`:149` | 🟠 | 内联 SVG 与 `pipeline-overview.svg` 重复；内联图用旧 `<div class="figure">` 写法；200 步 / loss 8.7→<1 / 4 层 256 维 4 头 450 万参数三个关键数字未进图；反向回流与正向箭头共用 `.flow` | 删内联图改引外部图；数字进方框副标题；回流路径单独类 `.back`（红色 + 反向流动） |
| `docs/v1/content/ch2.md:341-345`、`:382` | 🟠🟡 | 迭代链（编号→一维→向量→点积→余弦）无图；caption 承诺「夹角越小」动画但夹角恒定 | 补 `vector-evolution.svg`；角度动画随 `vector-similarity.svg` 修复一起生效 |
| `docs/v1/content/ch3.md:104-110`、`:108`、`:139` | 🟠 | 图只画缩放，正文讲缩放/旋转/剪切三类；「两层线性仍线性」无图；代码用 `[[2,0],[0,3]]` 与正文手算 `[[2,0],[0,0.5]]` 不同源 | 补 `linear-transform-zoo.svg` + `two-linear-layers.svg`；正文注明两处矩阵不同源 |
| `docs/diagrams/learning-map.svg` / `model-evolution.svg` / `pipeline-overview.svg` | 🟡 | viewBox 1300/1280 → 缩放后 15px 只剩 12px | 重排为 ≤1024 宽的 viewBox；最小字号 ≥12px（正文级标注 ≥13px） |

#### 4.5.2 ch7–ch13（代理 g2）

| 位置 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `docs/diagrams/activation-gradients.svg`（SwiGLU 曲线、基线、饱和区框、连乘盒） | 🔴🟠 | SwiGLU 画成 x·σ(x/2)（应为 x·σ(x)）；Sigmoid'/Tanh' 零基线不同（y=55 vs 80）导致刻度失真，Tanh 曲线越过分栏线；「饱和区」橙框压在 ReLU' 恒 1 平台上；8 个 0.25ⁿ 连乘盒无动态；缺 GELU/SwiGLU 导数 | 重绘 SwiGLU；两曲线各自标注刻度或分栏；橙框改标「Sigmoid 饱和区」并移出 ReLU 平台；连乘盒逐层点亮（`--i` 延迟递进）+ 数值滚动；补 GELU/SwiGLU 导数 |
| `docs/v1/content/ch7.md:140` | 🟠 | caption 说「左/右」，图实际是「上/下」 | 方位词改「上/下」 |
| `docs/diagrams/loss-curves.svg:9-12`、`:18`、`:103` | 🔴🟠🟡 | 标签平滑面板把 one-hot 假柱画成 0.018（应为 0）；MSE 关于 p 的曲线与正文「MSE 分类梯度小」方向相反（需补 logit 域对比）；MAE 尖角未标「0 点不可导」；CE 被 y 轴上限截断无提示；动画全装饰 | 假柱改 0 并加注；补 `loss-logits-vs-prob.svg`；标不可导点；扫描线 + 红带加浓 + ε 柱体往返；`:103` 的「数字取自本章练习」做法推广到所有图 |
| `docs/diagrams/backprop-flow.svg:49`、箭头、`:60-91` | 🔴🟠 | 回传箭头终点悬空 44px；「损失→线性层」标成 dL/dw（应为 dL/dz）；只有 1 个线性层而正文是两层+激活；缺三步手推 | 箭头终点贴框底；标签改 dL/dz 并另加 `dL/dw = dL/dz · x`；补第二层与激活框或标「本图为单层简写」；加三步手推进度条 + 梯度幅度衰减 |
| `docs/diagrams/training-loop.svg:41`、两条曲线 | 🔴 | 过拟合图画反：红/绿两条都单调下降，且绿（训练）始终在红（验证）上方，与正文相反；「1000 条样本、batch=32 → 320 次更新」与本章实验（100 步、5 个训练点）冲突 | 绿线保持下降、红线改先降后升（触底回升），最佳点竖线标「早停点（验证 loss 最小）」；文案改本章实验口径 |
| `docs/diagrams/ngram-window.svg:9-12`、计数面板 | 🔴🟠🟡 | 窗口滑动时计数面板不联动（永远「苹果 2 次 → 67%」）；图用 trigram 上下文而正文是 bigram P(吃\|喜欢)=2/3；图里 33% 却是未平滑值 | 面板随窗口切换；统一为正文 bigram 语境；补 `ngram-smoothing.svg`（加 1 平滑前后对照） |
| `docs/diagrams/embedding-space.svg:39/:85`、`:40/:59`、`:60` | 🟠 | 维度 5000/1 万/64 三处口径不一；cos 0.98 缺狗向量无法核对；两行文字横穿竖轴 | 标注区分三种维度；补画狗的 8 个数；文字拆行 |
| `docs/diagrams/ffnn-lm-dataflow.svg:36` | 🟠🟡 | 「✂ 更早的信息进不来」无图形对应 | 补剪断线；正文补「示例参数取自 labs/17_ffnn_lm.py：词表 100/词向量 16/隐层 32/窗口 3」 |
| `docs/diagrams/lstm-gates.svg:43/:47`、`:53`、`:39` | 🔴🟠🟡 | 运算圆用 `⊗` 而公式用 `⊙`；i_t⊙c̃_t 缺产生 c̃_t 的候选框；「c_{t-1}」标签与传送带线断开 10px；三个门无开合动画 | 统一 `⊙`；补候选 g 框与独立 c̃_t 支线；标签移位；加闸门叶片 scaleX + 门值文本 + 传送带逐段点亮；补 `grad-vanish-rnn.svg`（w=0.9/0.99/1.0 衰减）与 `gru-vs-lstm.svg` |
| 内联图 7-1/9-1/10-1/13-1（`ch7.md:25-46`、`ch9.md:25-51`、`ch10.md:31-43`、`ch13.md:25-65`） | 🟡 | 4 张内联图无 `<style>`，只靠全局装饰层；13-1 字号 8px | 补语义动画；字号提到 ≥11px |

#### 4.5.3 ch14–ch20（代理 g3）

| 位置 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `docs/diagrams/attention-weights.svg:43-45`、`:83` | 🔴🟠 | 权重和≠1（0.67+0.33+0.03=1.03）却标输出 `[0.67,0.33]`；正文 `ch14.md:107` 用第三组数（25.2/27.1/47.7%）与图不同源；「没有/过」灰描边与被掩码同色；文字偏位；无语例 | 统一 0.67/0.33/0.00；正文手算例改成同一组数；被掩码改虚线灰；加图例 + 对角弧 + 权重驱动条长动画 |
| `docs/diagrams/multihead-split.svg` 头分工、`:52` | 🟠 | 图上头1=局部语法/头2=指代/头3=语义，正文 `ch14.md:124-126` 是指代/动宾/因果；缺 h/d_head 数值；唯一箭头无 `class="flow"` | 统一分工并写明依据；补 h/d_head；补箭头类 |
| `docs/diagrams/transformer-overview.svg:70`、`:91-93`、`:36-38`、`:42` | 🔴🟠 | 三处连线错误（RoPE 线无箭头/LN1 无入线/块输出从矩形底边起笔）；RoPE 被画在 Embedding 之后（实际作用于 Q/K）；标题「Block × N」却画单层 | 三处连线重接；RoPE 移入注意力框或改说明；标题改「单个 Transformer Block」 |
| `docs/diagrams/residual-layernorm.svg:6`、`:14` | 🔴🟠🟡 | 前向路径用 `animation: flow ... reverse` 让虚线倒流；标题「让 96 层也能训得动」与本项目 8 层不符；无 LayerNorm 归一化可视化 | 删 reverse；标题加「深层网络」限定；加 norm 动画 + 均值±1σ 椭圆 |
| `docs/v1/content/ch15.md:39-49`（内联 15-1）、`docs/v1/demos/residual.html:123-124` | 🟠 | 残差画成两个 20px 短横线而非跨越子层的弧；demo 文案写死「40 层」「0.55^40」但页面有 10–60 层滑块；缺激活尺度 σ 维度 | 改成真残差弧；demo 按滑块动态插值 |
| `docs/diagrams/tokenizer-split.svg:25/:30/:37-70` | 🔴🟠 | 输入 5 个汉字只画 4 个芯片（漏「鱼」）却写「8 个 token」；「按词表做最长匹配」与正文 BPE 定义冲突；`.chip` 只挂 rect 致文字悬浮；chipIn 关键帧让整排周期性消失；demo 同一句切 7 个 | 补「鱼」并统一 token 数（正文/图/demo 三处同源）；措辞改「按词表切分（示意）」；rect+text 包成 `<g class="chip">`；改关键帧 |
| `docs/v1/demos/tokenizer.html:79` | 🔴 | `replace(/\\s/g,"")` 是两个真实反斜杠，匹配的是字面「\s」 | 改成 `/\s/g` |
| `docs/diagrams/attention-mask.svg` 三栏、caption `ch17.md:74`、正文 `ch17.md:96` | 🟠🟡 | 图有三栏（Encoder 自注意力/Decoder 因果/交叉注意力），caption 只说「左…右…」且误称 Decoder 交叉注意力；交叉栏只有连线无矩阵；三个矩阵全静止 | caption 改三栏；补 6×6 全亮矩阵；矩阵逐行点亮（token i 可见 0..i）；正文「只能看到之前的词」→「自己和之前的词」 |
| `docs/diagrams/pretrain-pipeline.svg:41-42`、`:55-56` | 🟠 | 末格「阶段/终点 ckpt」语义不通；脚注 markdown 反引号原样显示 | 改「保存 ckpt / 阶段结束」；去掉反引号；补「shift 一位」与数据形态对照 |
| `docs/diagrams/sft-loss-mask.svg:96-97`、`:115` | 🔴🟠 | 「结束符也要算 loss」与正文 `ch19.md:92`（本项目未追加 eos_token_id）矛盾，免责说明放太晚；token 序列与真实 chat template 不一致；核心机制完全静态 | 图上标「示意」；把「通用机制·本项目未启用」前移到图上；补「有效 token 比例」「模板差值法」与 mask 逐段点亮 |
| `docs/diagrams/dpo-flow.svg:40-41` | 🟠🟡 | 缺 prompt 输入框与「同 prompt」约束；margin 四路箭头汇入使减号结构不可见；「log π(chosen)」未注明省略求和；内联图 20-1 的 RLHF 式表述与正文「比的是相对参考模型的提升」冲突 | 补 prompt 框；拆 `[πc−πr]`/`[refc−refr]` 两段；补注；改正文/图；补 margin 曲线与 β 三档 |
| 全局（本章 9 张外部 SVG） | 🟡 | 动画深度全为 1（只有 flow/pulse/scaleX）；同一概念多产物各说各话（权重三套数、token 数 8 vs 7） | 建立「单一事实源」：图/正文/demo 引用同一组数字；动画改为语义型 |

#### 4.5.4 ch21–ch27（代理 g4）

| 位置 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `docs/diagrams/generation-loop.svg:54` | 🔴 | 把「显存 O(n²)→O(n)」记在 KV Cache 头上（正文 `ch22.md:115` 明确那是 FlashAttention 的收益） | 归属改给 FlashAttention；KV Cache 只写「省重复计算」 |
| `docs/v1/content/ch21.md:37`（内联）、`:90`、`:207-208` | 🟠 | 内联图「贪心/Top-k」与正文「只实现 Temperature 与 Top-p」冲突；内联图缺第 5 步终止判定；alt 过泛、caption 与 SVG 副标题逐字重复 | 内联图与外部图统一结构、补终止判定；alt/caption 改写为指向具体节点 |
| `docs/diagrams/kv-cache.svg:5` | 🟡 | `.tok` 只挂矩形未挂文字 → 「新 token 只追加一格」动画未成立 | class 挂到 `<g>`；补 KV 随序列增长的曲线图 `kv-cache-scaling.svg` |
| `docs/diagrams/training-memory.svg:23`、`:25/29/33/37`、`:35`、`:53-62`、`:74` | 🔴🟠 | 「梯度 fp32 · 4 B/参数」=28GB 与 `lora-adapter.svg:33`「梯度 14GB」及正文 `ch27.md:31` 三方冲突；四段高度与标注字节不成比例；激活值与固定部分重叠 12px；「混合精度…减半」是图中没出现的结论；缺 FlashAttention/推测解码/梯度累积 | 统一梯度字节口径（与正文/LoRA 图一致）；柱高按字节成比例并消除重叠；结论改「速度 1.5–2 倍、显存降低约 40%」；补三把刀与梯度累积机制 |
| `docs/diagrams/moe-routing.svg` + `docs/v1/content/ch23.md:45-48`、`:56`、`:90` | 🔴🟠 | 连线与 ✓ 自相矛盾；图上专家编号 2/4 vs 正文「专家3和专家5」；图只有 4 个专家却写「2/8」；缺共享专家/负载均衡/专家并行；token 方块完全不动 | 统一专家编号与总数；补三个关键点；token 路由动画（候选→选中→加权） |
| `docs/diagrams/model-evolution.svg` + `ch24.md:50` | 🟠 | 三套代际谱系并存（内联 6 格/正文表 5 代/外部图 7 格），终点不一 | 统一为一套；补「死结→解法」因果链 |
| `docs/diagrams/frontier-map.svg:78-94` + `ch25.md:62-63` | 🟠 | 图的三筛子（效果/成本/延迟）与正文三问（能力还是成本/有没有可复现基线/代价落在哪里）不是同一套；alt/caption/aria-label 三处同步复制错误；正文点名 13 个模型全图无一个 | 改画正文三问；正文点名模型补进图；补上下文成本图 |
| `docs/v1/assets/eval-threshold.svg:15` + `ch26.md:83` | 🟠🟡 | 标题「precision 和 recall 就互换」用词不准；图上无 F1 曲线却标「F1 最高 0.75」；阈值线只做 opacity 脉冲不沿 x 移动；章节 img 缺边框/圆角且路径与其他章不一致 | 标题改「此消彼长」；补 F1 曲线；阈值线沿 x 移动（`<animate attributeName="x1/x2">`）；章节统一 `../diagrams/` + 边框圆角 + `margin:24px 0` |
| `docs/diagrams/lora-adapter.svg:32-36`、`:58-66`、`:89`、`:101/:105` | 🔴🟠 | 「0.1%-1%」与同图 r=32→1.56%、r=64→3.13% 自相矛盾；梯度/权重块重叠 12px；两个 14GB 块与 28GB 块高度不成 2:1；A/B 都是扁块看不出低秩宽高比；缺「固定 alpha=16、r↑→等效学习率掉到 1/8」 | 统一梯度字节口径；消除重叠；A/B 画成真实 (r,in)/(out,r) 宽高比；补等效学习率阶梯与 QLoRA 三层降显存链 |
| `docs/v1/content/ch27.md`（LoRA 参数占比口径） | 🟠 | 正文称「约 0.1%–1%」而图给出更高占比 | 正文补限定（r=8/16 才是该口径） |

#### 4.5.5 ch28–ch33（代理 g5，assets 组）

| 位置 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `docs/v1/assets/rag-flow.svg:21-26` | 🔴🟠 | 缺「索引」「重排」两段（正文 `ch28.md:15` objective 四段）；终点多一个「回答」盒而正文终点是「生成 + 引用」；缺切块尺寸（ch28.md:54-56）与 top-k 数量（ch28.md:64/70/75） | 补索引/重排/切块三段；终点改「生成 + 引用」；补 `rag-chunk-recall.svg`；caption/alt 同步改写 |
| `docs/v1/assets/agent-loop.svg` | 🔴🟠 | 标题「观察→决策→工具→再观察」但盒链从「任务」起步、「观察」在链尾；alt「决策」/图「规划」/正文「选择工具和参数」三套词；缺「放回上下文」节点与三个终止出口；回边与文字仅隔 7px | 重排四格为「观察→决策→工具→再观察」；术语统一；补放回上下文 + 三个终止出口；回边上移；补 `agent-stop-conditions.svg` |
| `docs/v1/assets/safety-layers.svg:14-25` | 🔴🟠 | 中间盒是「模型/工具」而标题/alt/caption 都宣称「输入、执行、输出三层」→ **缺执行层**（正文 `ch30.md:60`）；PII 脱敏被标在输入层（正文在输出层 `ch30.md:73`）；末盒「用户/护栏」是复制残留；无拦截分支 | 补执行层节点与六种手段；PII 移到输出层；删残留盒；三层各加拦截/否决分支；补 `guardrail-decision.svg` |
| `docs/v1/assets/quantization-flow.svg:20-25` | 🔴🟠 | 终点只写 int8（正文 `ch31.md:127-129` 主推 W4A16）；把反量化画成推理必经；无 qmax=127/clamp/误差三来源与离群值撑大 scale；无显存账与 KV 账；无粒度演进 | 主线终点改 W4A16/W8A8；反量化移出推理主线；补 clamp 与离群值动画；补显存/KV 账；补 `quantize-grid.svg` |
| `docs/v1/assets/long-context.svg:3-5`、`:38` | 🟡 | 三道门只是 opacity 呼吸，未表达「三者缺一不可」；缺 KV 线性增长（正文 `ch32.md:107`）、位置权重曲线（`ch32.md:120`）、滑窗对比（`ch32.md:88`） | 三关串联 + 总闸；补 `kv-cache-scaling.svg` 与滑窗对比 |
| `docs/diagrams/sliding-window.svg` | 🟡 | viewBox 780 但内容只占 x∈[100,443]（右侧 36% 空白）；标题 x=340 而中心 390；字号 10px | 重排 viewBox 填满；标题居中；字号 ≥12px |
| `docs/v1/assets/capstone-loop.svg:16-19`、`:32-34` | 🔴🟠 | 检索/工具合并成一个盒 → 「工具优先于检索」不可见（正文 `ch33.md:154`）；PII 标输入层（正文在输出层 `ch33.md:138`）；评估只画 4 项而正文有 12 项；两条闭环回边无动画 | 拆路由菱形；PII 移输出层；补 12 项指标分层；回边加 `flow` 动画 |
| 章节引用规范（ch26/28–33 共 7 处） | 🟠 | 用 `site/assets/` 路径、无边框、margin 22px，与其余 52 处不一致 | 全部并轨到 `../diagrams/`（文件迁入 `docs/diagrams/`）、统一 `<figure>` 模板与 `margin:24px 0` |

#### 4.5.6 ch34–ch43（代理 g6，design 组）

| 图 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `design-requirements.svg:19-27` | 🔴🟠 | 「中断恢复逐位一致」与正文 `ch34.md:64`（loss 逐步一致 <1e-6）口径不符；非目标漏「云原生」（正文 4 项）；漏「懂一点 PyTorch」「无 GPU 时 CPU 兜底」 | 改口径、补 4 项非目标与 2 项前提；四格一次性点亮 + 需求→判据连线 |
| `design-layers.svg:14`、`:30-32` | 🔴🟠 | 只画「底层→入口」一种违规（正文 3 类）；「反向 import ×」红字被类覆盖成灰；viewBox 680 致背景右缘裁切 | 补三类违规 + 检查器角色；修 viewBox；红弧依次闪（`reject`） |
| `design-runnable.svg:25` | 🔴🟠 | 子命令写 doctor/prepare/train（正文 `ch36.md:73-74` 是 train/check + 退出码 0/1/2）；真实 CLI 9 个（`llm_lab/cli.py:273-347`）；缺运行时档位 | 改子命令与退出码；补运行时档位图（`design-runtime-tiers.svg`） |
| `design-data.svg:29`、`:32`、`:47` | 🔴🟠 | 「int32 定宽」「文件大小 = 4 × count × seq_len」与正文 `ch37.md:51/63/77-78` 及实现（`llm_lab/data/datasets.py:5-9` ragged + `*_offsets.bin`）相反；缺 40%→5% padding 压缩 | 改公式为「4 × 有效 token 总数」并写清 ragged 布局；补 padding 压缩动画；新增 `design-ragged-layout.svg` |
| `docs/v1/content/ch37.md:100` | 🔴 | 正文说「生产实现用的是上一节的定宽 memmap」 | 改为「变长（ragged：token 平铺 + `*_offsets.bin`），第 i 条取 [offsets[i], offsets[i+1])」 |
| `design-training.svg:15-16` | 🔴🟠 | 「一圈四步」+ 6 步，正文与 front-matter 都是七步（zero_grad→forward→loss→backward→clip→step→zero_grad）；缺 clip/scheduler.step()；核心症状「漏 zero_grad → 梯度累加 → 发散」未画 | 改七步 + 补节点 + 漏 zero_grad 分叉动画；补 `design-lr-warmup.svg` |
| `design-recovery.svg:19-20`、`:36` | 🔴🟠 | 宣称「五件套」只列 3 项（正文 `ch39.md:47-53` 五件套 + GradScaler）；缺语义指纹/运行时指纹双分支；绿色恢复字被覆盖成灰 | 补五件套 + 双指纹分支 + tmp→replace 原子写时序；修绿字 |
| `design-evaluation.svg:35-36` | 🔴🟠 | 只画 loss（正文 `ch40.md:43-47` 三指标）；×100/×10 颜色被覆盖；缺 batch A/B 两行（正文 `ch40.md:57-58` 算式无法复算） | 补三指标 + 权重条生长 + 截断上限标红；新增 `design-metrics-gate.svg` |
| `design-serving.svg:15`、`:34`、`:46` | 🔴🟠 | 标题承诺「健康」但无 `/health` 节点（正文 `ch41.md:59-60`）；429 框孤立无连线（正文 `:66-78` 排队 vs 快速失败）；缺上下文预算（`:104-108`） | 补 /health + 排队/快速失败分叉 + 槽位占用动画 + 上下文预算；新增 `design-serving-admission.svg` |
| `design-control.svg:15`、`:43-44` | 🔴🟠 | 标题承诺「幂等」但全图无幂等元素（正文 `ch42.md:50/72`）；非法转移红弧画成 queued→paused，正文判据是 queued→**pausing**；缺 resume/cancel 边 | 补幂等键/准入/两条边 + 状态机推进；新增 `design-control-reconcile.svg` |
| `design-release.svg` | 🟠 | 缺 `scripts/check.bat` 十二步流水线（正文 `ch43.md:60-62`）、六版本位扇出（`:72-73`）、三层测试判据（`:38-40`） | 补扇出 + 逐层通过 + 退出码判定；新增 `design-release-pipeline.svg` |
| 10 张 design 图共性 | 🟡 | 全部只复用 flow+pulse 装饰动画；字号 12px；viewBox 680–1120 不统一 | 逐张改为语义动画（见 §3.2）；viewBox 统一；`tests/test_design_diagrams.py` 要求保留 `class="flow"`+`class="pulse"` 且禁 `<animateMotion>` |

#### 4.5.7 共享层 / demo / 门禁（代理 audit-shared + 自查）

| 位置 | 级别 | 问题 | 处置 |
|---|---|---|---|
| `docs/v1/diagram-anim.css:3-6`、`:23-26`、`:47-50` | 🟠🟡 | `figure svg` 命中 0（58 个 `<figure>` 里都是 `<img>`）；`[stroke-width="1.5"]→1.75` 改写 63 处作者值；`circle` 规则覆盖内联图自身的 opacity 层次 | 重写为两段：`<img>` 呈现层（尺寸/边框/hover）+ 内联 SVG 动画层（收窄 `.figure > svg`）；删 stroke-width 归一化与无差别 circle 规则 |
| 58 个 `<figure>`（全站） | 🟠 | 全部没有 `class="figure"`，导致 `theme.css:487-501` 的卡片样式（白底/边框/阴影）对 58 张外部图全部不生效；只有 19 个 `<div class="figure">` 命中 | 统一 `<figure class="figure">` 或改 CSS 兼容 `<figure>`；移动端补 `overflow-x:auto` + `img{min-width:640px}` |
| `docs/v1/demos/*.html`（6 个） | 🔴🟠 | tokenizer 正则 bug；residual 写死 40 层；gradient 的 lr 文案错；softmax 缺 `<label for>`；attention/multihead 数值口径不一致；demo.css 无 `@keyframes`；demo 缺 `<title>`/`<main>`/回链 | 逐个修（见 §6）；demo.css 补 `@keyframes` 与窄屏补丁 |
| `docs/v1/build.py:648-657` | 🟡 | 复制目录前不清理，删源后 site 残留 | 构建前清理 `site/{diagrams,demos,assets}` |
| `docs/build/content/01–10_*.md` + `docs/build/build.py` | 🟡 | 工程课 10 章零图零交互，且与 v1 ch34–ch43 是两份手工副本（已分叉：v1 用 `labs/31_*.py`，build 用 `docs/build/examples/step01_*.py`） | 本期做最小集：4 张图 + build.py 复制 diagrams；并在方案中标注"两站分叉"风险 |
| `scripts/audit/check_links.py` | 🟠 | 只校验 href/src 可达，不校验 alt/caption/动画/demo 链接有效性/每章图数 | 新增 `scripts/audit/check_figures.py`（F1–F16，见 §7.2），接入 `scripts/check.bat`、CI、`tests/` |

---

## 5. 新增图表计划（按价值排序）

| # | 新图 | 插入章节 | 为什么必须有 |
|---|---|---|---|
| 1 | `design-ragged-layout.svg` | ch37 | 变长 memmap + offsets 区间语义是全章最难懂处，且是公式纠错的锚点 |
| 2 | `design-release-pipeline.svg` | ch43 | `scripts/check.bat` 十二步是读者最可能照跑的东西 |
| 3 | `design-metrics-gate.svg` | ch40 | 三指标是本章骨架，现有图只覆盖一个 |
| 4 | `design-control-reconcile.svg` | ch42 | "宁可标记不要猜"只有画成证据→判定才讲得清 |
| 5 | `design-serving-admission.svg` | ch41 | 排队 vs 快速失败是本章核心取舍 |
| 6 | `design-lr-warmup.svg` | ch38 | warmup 首步为 0 与累积放大是真实踩过的坑 |
| 7 | `quantize-grid.svg` | ch31 | 8bit/4bit 格点与离群值撑大 scale |
| 8 | `kv-cache-scaling.svg` | ch32 | "128K 时 KV 是权重的 5 倍" |
| 9 | `rag-chunk-recall.svg` | ch28 | 切块尺寸 + 召回→重排漏斗 |
| 10 | `agent-stop-conditions.svg` | ch29 | 三个终止出口（可停止是本章核心约束） |
| 11 | `guardrail-decision.svg` | ch30 | 三类风险 × 三层防线矩阵 |
| 12 | `design-criteria-translation.svg` | ch34 | 口号→可复现判据（本章论点） |

> 每张新图都必须：自带 `<style>` + `@keyframes` + `prefers-reduced-motion` 降级 + `role/aria-label/<title>` + 语义动画（不是装饰动画）+ 图注点名图中节点。

---

## 6. Demo 计划（交互层）

现状 6 个 demo：attention / gradient / multihead / residual / softmax / tokenizer。问题集中在**可访问性**与**数值一致性**：

| Demo | 必修 |
|---|---|
| tokenizer | `replace(/\\s/g,"")` → `/\s/g`（字符数 24→22） |
| attention | 词元/热力格改 `<button>`；文案数值统一为归一化后 |
| multihead | 同上；"小猫 0.46/马路 0.34"与条形 45.1%/33.3% 对齐 |
| residual | 写死的"40 层"改为按当前深度动态生成 |
| softmax | 温度滑块补 `<label for>`；交叉熵初值不再硬编码 |
| gradient | 生成 SVG 补 `role/aria-label/<title>`；自动循环尊重 `prefers-reduced-motion` |
| 全部 | 补 `<main>`、`aria-label`、`prefers-reduced-motion`、窄屏（<640px）补丁、回链所属章节 |

新增 demo（优先级低于修现有，量力而行）：`quantize.html`（位宽/离群值滑块）、`long-context.html`（滑窗 w 滑块 + 命中率）、`rag-rerank.html`（top-k/rerank 滑块）。

---

## 7. 基础设施与门禁

### 7.1 `docs/v1/diagram-anim.css` 重写

- 拆两段：`<img>` 呈现层（尺寸/边框/hover/解码占位——外层 CSS 唯一能做的事）+ 内联 SVG 动画层（收窄为 `.figure > svg`）。
- 删除：`figure svg`（9 处，命中 0）、3 条 stroke-width 归一化规则（改写作者值）。
- 保留并统一：`diagramIn` 0.9s / `diagramFlow` 1.6s / `diagramPulse` 3s。

### 7.2 新增 `scripts/audit/check_figures.py`

规则清单（稳定 ID，便于豁免）：

| ID | 规则 |
|---|---|
| F1 | 被引用的图必须存在 |
| F2 | 每个 `<img>` 必须有非空 `alt` |
| F3 | 每个 `<figure>` 必须有 `<figcaption>`；每个内联图有图注 |
| F4 | 每个 SVG 自带 `<style>` + `@keyframes` + `prefers-reduced-motion` |
| F5 | 共享关键帧名白名单 + 语义类命名规则 |
| F6 | 动画时长在档位内（共享类） |
| F7 | 缓动白名单（流动类只允许 `linear`） |
| F8 | `stroke-dashoffset` 终值是 dasharray 周期的整数倍 |
| F9 | SVG/demos 不得硬编码浅色底 |
| F10 | SVG 必须有 `<title>` 或 `role="img"` + `aria-label` |
| F11 | 站点副本与源逐字节一致 |
| F12 | demo 的 click 处理器必须挂在交互元素上 |
| F13 | demo 控件必须有可访问名 |
| F14 | demo 必须处理 `prefers-reduced-motion` |
| F15 | demo 必须有 `<title>`、`<main>`、引用 `demo.css` |
| F16 | 每个 demo 必须可从站点导航到达 |

接入：`scripts/check.bat` / `check.sh` / `.github/workflows/ci.yml` / `tests/test_repo_audit.py` / `scripts/check_changed.py` / `docs/v1/QUALITY.md`。

### 7.3 构建

- `docs/v1/build.py` 构建前清理 `site/{diagrams,demos,assets}`，避免删源后残留。
- `docs/build/build.py` 增加 `copytree(diagrams)` 以支撑工程课补图。

---

## 8. 执行顺序

1. **P0 正确性**：CSS 层叠修复 ✅ → 数值/语义错误修复 → 图文一致性修复 → demo 真 bug。
2. **P1 表达深度**：共享动画层重写 → 语义动画升级（15 张最浅 + 10 张 design-*）→ 内联图补动画。
3. **P2 覆盖**：新增 12 张核心概念图 → 工程课 4 张图 → 新增 demo（可选）。
4. **P3 固化**：门禁脚本 + 规范文档 + 重建站点 + 递增版本 + 全量检查。

---

## 9. 执行记录

| 阶段 | 状态 | 实际落地内容 |
|---|---|---|
| 全量审计 | ✅ | 46 章 / 52 SVG（44 外部 + 8 assets）/ 6 demo / 工程课 |
| CSS 层叠修复 | ✅ | 42 处（14 文件）→ 0；脚本 `scripts/audit/fix_diagram_fill_cascade.py` |
| 数值与语义修复 | ✅ 主要项 | 见下表「已修正」 |
| 图文一致性修复 | ✅ 主要项 | caption/alt 与图内节点对齐；三处「单一事实源」冲突消除 |
| 动画升级 | ✅ | `diagram-anim.css` 两段式重写；**全部 93 张图集 SVG 注入语义层（stageIn 级联 + 语义色 reject/verify）**；11 张内联图注入入场级联；修死代码与错误连线 |
| 新增图表 | ✅ | §5 的 12 张 + 审计建议的 30 张，共 42 张新图落地（见 §9.2b/§9.3） |
| Demo 修复 | ✅ | tokenizer 正则、residual 动态层数、gradient 学习率口径、softmax label、demo.css reduced-motion/窄屏、键盘可达性；attention/multihead 文案改为归一化后百分比 |
| 门禁与规范 | ✅ | 新增 `scripts/audit/check_figures.py`（F1–F10），并入 `check.bat` 第 6 步（保持 12 步不变，仓库测试对步数有断言）/`check.sh`/`tests/test_repo_audit.py`；README/QUALITY 文档同步 |
| 构建与版本 | ✅ | `build.py` 素材目录预清理；两站重建；版本 1.26.54 → 1.26.55 → 1.26.56 → **1.26.57** |

### 9.1 已修正清单（可复核）

**图内事实/口径错误**

| 文件 | 修正 |
|---|---|
| `docs/diagrams/softmax-crossentropy.svg` | 「线性归一化只有 37%」→ 写清口径（带符号和 6.0 → 50%），避免与「除以绝对值和 = 37.5%」混淆 |
| `docs/diagrams/design-data.svg` | 「int32 定宽」→「int32 变长 + offsets」；「4 × count × seq_len」→「4 × 有效 token 总数（padding 不占空间）」；补「padding 40% → 5%」 |
| `docs/v1/content/ch37.md` | 「生产实现用的是定宽 memmap」→ 变长 ragged（token 平铺 + `*_offsets.bin`，第 i 条取 `[offsets[i], offsets[i+1])`） |
| `docs/diagrams/design-training.svg` | 「一圈四步」→「一圈七步」；步骤串补尾 `zero_grad` |
| `docs/diagrams/design-requirements.svg` | 「中断恢复逐位一致」→「loss 逐步一致（差值 < 1e-6）」；非目标补「云原生」；用户补「懂一点 PyTorch」；场景补「无 GPU 时 CPU 兜底」 |
| `docs/diagrams/lora-adapter.svg` | 「只训练约 0.1%-1%」→ 加限定「r=8~16 约 0.4%-0.8%；r≥32 已超过 1%」（与同图 r=32/64 自洽） |
| `docs/v1/content/ch27.md` | 参数占比同步加限定 |
| `docs/diagrams/generation-loop.svg` | 「显存 O(n²)→O(n)」归因从 KV Cache 改到 FlashAttention，KV Cache 只写「省重复计算」 |
| `docs/diagrams/vector-similarity.svg` | 几何重算：猫 17.2°、老虎 25.4°（差 8.1° → cos 0.99）、金鱼 98.6°（差 81.4° → cos 0.15）；两条弧改为真实夹角弧；金鱼线提对比度 |
| `docs/diagrams/attention-weights.svg` | 第三条权重条 0.03 → 0，权重和从 1.03 修正为 1.00 |
| `docs/diagrams/frontier-map.svg` | 三个筛子「效果/成本/延迟」→ 正文三问「能力还是成本 / 有无可复现基线 / 代价落在哪」（含 aria-label 与副标题） |
| `docs/diagrams/design-runnable.svg` | 子命令「doctor/prepare/train」→「train/check（Lab）」；补「1 只在 ready/doctor 门禁」 |
| `docs/diagrams/design-recovery.svg` | 「训练状态 / 优化器/RNG/数据」→ 五件套（模型参数 / 优化器 · 调度器 · RNG · 数据位置）；补语义指纹 vs 运行时指纹 |
| `docs/diagrams/design-evaluation.svg` | 补第三指标「偏好准确率（严格大于才计分）」 |
| `docs/diagrams/design-serving.svg` | 补「满槽/超时返回 429」与「/health 轻量、不加载模型」；429 框标注来源 |
| `docs/diagrams/design-control.svg` | 「非法转移」标注为 queued → pausing；补「幂等键相同只创建一个任务」 |
| `docs/diagrams/design-layers.svg` | 补三类违规（底层→上层 / 入口层写业务 / 应用层互相 import） |
| `docs/diagrams/moe-routing.svg` | 补「图中画 4 个，实际 n_experts=8」 |
| `docs/diagrams/training-memory.svg` | 标题口径改为「按 7B 混合精度估算」；「梯度 fp32 4B」→「fp16 梯度 2B（fp32 master 另算）」；「混合精度：计算与激活减半」→ 正文口径 |
| `docs/v1/assets/eval-threshold.svg` | 「precision 和 recall 就互换」→「此消彼长」 |
| `docs/v1/assets/quantization-flow.svg` | 终点「用 int8 推理」→「W4A16 推理（int8 亦可）」；「反量化」定位改为「仅转 fp16 算子时局部反量化」 |
| `docs/v1/assets/safety-layers.svg` | 「模型/工具 + 最小权限」→「执行层 + 白名单 · 参数校验 · 人工确认」；PII 从输入层移到输出层（「注入 / 越权」）；末盒「用户」→「输出」；输出层补「引用校验」 |
| `docs/v1/assets/agent-loop.svg` | 首格「任务」→「观察」，末格「观察」→「再观察」，与标题「观察→决策→工具→再观察」一致；「规划/选工具」→「决策/选工具」；观察对象写清 |
| `docs/v1/assets/rag-flow.svg` | 「向量检索」→「离线建索引 + 在线召回 Top-K（约 50）」；「上下文组装」→「重排 rerank → 上下文组装（留 5 条）」 |
| `docs/v1/assets/capstone-loop.svg` | PII 移到输出层；「检索/工具」→「路由：需要计算？工具优先，否则检索」；评估补 9 项分层指标 |
| `docs/v1/content/ch7.md` | caption 方位词「左/右」→「上/下」，并点名曲线数值 |
| `docs/v1/content/ch17.md` | caption 改三栏（Encoder / Decoder 因果 / 交叉）+ 交叉注意力术语修正；正文「之前的词」→「自己和之前的词」 |
| `docs/v1/content/ch0.md` | alt「十章主线」→「46 章 · 10 组主线」 |
| `docs/v1/content/basics.md` | alt 改为「前向与反向」；「三级跳」→ 七阶段 |
| `docs/v1/content/ch21.md` | 「贪心/Top-k」→「贪心 / Temperature / Top-p」 |
| `docs/v1/content/ch25.md` | alt/caption 三个筛子改为正文三问 |
| `docs/v1/content/ch10.md`（图 10-1） | 过拟合曲线画反：训练集单调下降、验证集先降后升，早停点标在验证最低处；补曲线绘制动画与降级 |
| `docs/v1/content/ch4.md`（图 4-1） | W 形曲线 → 单峰凸抛物线；轨迹点落在曲线上；三根箭头全部指向下坡；补逐点入场动画与降级 |
| `docs/diagrams/training-loop.svg` | 「1000 条样本、batch=32」→ 本章实验口径（5 点 / 全批量 / 100 步） |
| `docs/diagrams/kv-cache.svg` | `.tok` 同时挂到文字，修「只有方块动、文字不动」 |

**Demo 与共享层**

| 文件 | 修正 |
|---|---|
| `docs/v1/demos/tokenizer.html` | `replace(/\\s/g)` → `replace(/\s/g)`（字符数被高估的真 bug）；补 `<label for>` |
| `docs/v1/demos/residual.html` | 写死的「40 层」「0.55^40」改为按滑块动态插值 |
| `docs/v1/demos/gradient.html` | 「lr≈0.5 会来回震荡」→「lr=0.5 恰好一步到谷底；lr>0.5 才震荡，lr=1 等幅，lr>1 发散」 |
| `docs/v1/demos/softmax.html` | 温度滑块补 `<label for>` + `aria-label`；交叉熵初值不再硬编码 |
| `docs/v1/demos/attention.html` / `multihead.html` | 动态词元/热力格/头卡片补 `role="button"` + `tabindex` + `aria-label` + Enter/空格键盘支持 |
| `docs/v1/demos/demo.css` | 补 `prefers-reduced-motion` 降级、窄屏规则、`:focus-visible` 焦点环 |
| `docs/v1/diagram-anim.css` | 重写为两段式：`<img>` 图表呈现层（尺寸/边框/hover/窄屏横向滚动）+ 内联 SVG 动画层（收窄 `.figure > svg`）；删掉命中 0 的 `figure svg`、删掉会改写 63 处作者值的 stroke-width 归一化、删掉无差别 `circle` 呼吸 |
| `docs/v1/build.py` | 复制素材前先 `rmtree` 三个目录，源里删掉的图不再残留在站点 |
| `docs/diagrams/*.svg`（39 张） | 批量注入 `role="img"` + `aria-label`（取自图内标题） |

### 9.2 二期（本轮全部完成）

| 事项 | 结果 |
|---|---|
| §5 的 12 张新图 | 全部落地：`design-ragged-layout`、`design-release-pipeline`、`design-metrics-gate`、`design-control-reconcile`、`design-serving-admission`、`design-lr-warmup`、`quantize-grid`、`kv-cache-scaling`、`rag-chunk-recall`、`agent-stop-conditions`、`guardrail-decision`、`design-criteria-translation`；每张自带 style/keyframes/reduced-motion/aria，并各配语义动画（snap / drop / fanout / verify / occupy / badge / probe …） |
| 素材并轨 | `docs/v1/assets/` 的 7 张章节图迁入 `docs/diagrams/`，章节引用统一 `../diagrams/*.svg`；assets 只剩 `favicon.svg` |
| 语义动画 | 63 张图集 SVG 统一注入 `stageIn` 级联（373 处）+ 语义色动画（红=reject、绿=verify，共 170 处）；11 张内联图注入入场级联；`transformer-overview` 重接三处错误连线（LayerNorm 入线 / 块输出 / 回到下一层）、RoPE 归属改到 Q/K、标题改「单个 Block」；`lstm-gates` 统一 ⊙ 并补候选 g 框 |
| 图文同源 | `ch14` 明确区分「手算例」与「图的简化示意」；attention/multihead demo 文案改为归一化后百分比；`ch24` 图题与 7 阶段谱系对齐；`ch37/38/42` 等正文口径与图一致 |
| 工程课配图 | `docs/build/diagrams/` 新增 4 张（平台分层 / 训练数据流 / 检查点恢复 / 发布门禁），`docs/build/build.py` 复制目录 + `rewrite_for_site`，`style.css` 加 `.figure` 卡片与 reduced-motion，4 章正文引用 |
| 门禁 | `check_figures.py` F1–F10 全绿（含 9 个演示）；README/QUALITY 同步；`check.bat` 保持 12 步（图表审计并入第 6 步） |

### 9.2b 三期：审计「建议图」与可选演示（全部完成）

| 章节 | 新增图 | 表达的语义动作 |
|---|---|---|
| ch2 | `vector-evolution` | 编号 → one-hot → 稠密向量 → 相似度，点逐字浮现并连线 |
| ch3 | `linear-transform-zoo` | 缩放/剪切/旋转三种变换对正方形的不同作用（面积/形状变化） |
| ch3 | `two-linear-layers` | 两层线性复合仍是一层；加激活后曲线才折弯 |
| ch5 | `softmax-temperature` | 三档温度下概率条的高度摆动（T 越小越尖） |
| basics | `gradient-accumulation` | 4 个 micro-batch 累加 → 一次 step；正确/错误分母对比条 |
| ch6 | `neuron-layer` | m×(d+1) 参数的逐项计数 |
| ch6 | `xor-hidden-layer` | 一条线分不开 → 两条线拼出可分区域，第二条线延迟出现 |
| ch7 | `swiglu-gating` | 门控「阀门」上下摆动 + ⊙ 的逐元素乘脉冲 |
| ch8 | `loss-logits-vs-prob` | 交叉熵梯度 vs MSE 梯度被 sigmoid 压扁的对比 |
| ch11 | `ngram-smoothing` | 零概率把整句抹成 0 → 加一/回退后的条形对比 |
| ch12 | `embedding-training` | Skip-gram/CBOW/负采样三路；窗口中心词滑动 |
| ch12b | `window-vs-rnn` | 窗口/RNN/注意力三条路的代价；窗口条随时间变长 |
| ch13 | `grad-vanish-rnn` | 6 层梯度逐层变淡；w=0.9 与 0.99 的数值对比 |
| ch13 | `gru-vs-lstm` | 门控闪烁演示「更新门 z」与「遗忘门 f」的作用 |
| ch14 | `attention-heatmap` | 5×5 矩阵 + 扫描框逐行下移（逐行算 query） |
| ch14 | `multihead-weights` | 三个头轮换高亮，说明「同一 token 被问不同问题」 |
| ch16 | `bpe-merge` | 贪心合并逐步缩短序列；生僻词保持多段 |
| ch18 | `pretrain-shift` | 序列整体左移一位，输入/标签两块同步位移 |
| ch18 | `packing-bucketing` | 不打包 40% 浪费 → 打包/分桶后 5%；三个桶上下浮动 |
| ch19 | `sft-template-diff` | 模板三段与 label=−100 的红色区、assistant 绿色区 |
| ch20 | `dpo-margin` | margin 从 0 开始的概率差曲线与「最难样本」标记 |
| ch20 | `dpo-beta` | β=0.1/0.3/0.7 三条曲线绘出（快/常用/稳） |
| ch21 | `kv-cache-growth` | 每个生成步 KV 追加一格，权重条不变 |
| ch23 | `distillation-soft-labels` | 教师/学生软分布 + T² 缩放说明 |
| ch23 | `moe-activation-ratio` | 47B 总参数 vs 13B 激活：显存条与算力条不对齐 |
| ch26 | `confusion-matrix` | TP/FN/FP/TN 四格逐个点亮；两个指标分母不同 |
| ch26 | `threshold-cost` | 阈值线左右移动，precision↑/recall↓ 两条曲线反向 |
| ch27 | `lora-qlora` | 4bit 基座 → 逐块反量化 → 只更新 bf16 适配器 |
| ch27 | `rank-ladder` | r=4/8/16/32/64 的参数占比柱；r>16 超 1% 标红 |
| ch36 | `design-runtime-tiers` | 三档默认值+上限；auto_tune 在上限内向上探 batch |

**新增 3 个交互演示**

| 演示 | 章节 | 交互 |
|---|---|---|
| `quantize.html` | ch31 | 位数（4/8）与离群值滑块 → scale、最大误差、「正常值可用格子数」实时变化 |
| `long-context.html` | ch32 | 长度与权重滑块 → KV/权重倍数与结论（量化 KV / 滑窗 / 分页） |
| `rag-rerank.html` | ch28 | 一键「召回 + 重排」→ 高召回但被丢弃的文档标红，演示「字面像、意思不对」 |

### 9.2c 四期：去掉透明度渐变动画（阅读体验修正）

**问题**：一/二/三期的入场与强调动画大量依赖 `opacity`（97 个文件、55 个关键帧），
页面加载时整张图会「由淡到实」逐块显影，持续强调还会让文字忽明忽暗，直接影响阅读。

**做法**：把「透明度变化」翻译成不改变可读性的表现方式，元素全程不透明：

| 原关键帧形态 | 替换为 | 效果 |
|---|---|---|
| 入场（`from{opacity:0…}` 含 transform） | 保留 transform，删掉 opacity | 元素从下方滑入，全程实心 |
| 入场（无 transform） | `transform:translateY(4px)` → `none` | 同上 |
| 持续强调（`0%,100%{opacity:.35}50%{opacity:1}`） | `transform:scale(0.935)` ↔ `scale(1)` | 节点轻微缩放，代替明暗呼吸 |
| 「淡出/淘汰」（`drop`、`cand`） | `scale(.6)` → `scale(.22)` | 候选项缩小退场，而不是变透明 |
| `pulse` / `verify` / `reject` | 同上改为缩放 | 语义不变，只是不再忽明忽暗 |

配套改动：
- 为所有带动画的 class 注入 `transform-box:fill-box; transform-origin:center`，
  保证缩放绕元素自身而不是绕 SVG 原点；
- `docs/v1/diagram-anim.css` 的 `diagramIn` / `diagramPulse` 同样去透明度；
- `rag-rerank.html` 里被丢弃的条目改用灰色文字标记，不再用 `opacity`；
- 转换器 `scripts/audit/remove_opacity_animations.py` 可复核（改写 351 个关键帧，0 冲突）；
- **新增门禁 F11**：任何关键帧动画 `opacity` 即报错，防止以后写回来。

### 9.2d 五期：去掉方框滑动与柱状生长动画（阅读体验再修正）

**问题**：四期把透明度换成位移/缩放后，页面上的方框会「滑入」、柱子会「长出来」，
用户反馈这同样影响阅读。

**做法**：把动画通道收到最窄——只保留不移动任何元素的通道。

| 通道 | 处置 |
|---|---|
| `transform: translate*`（方框滑入） | **删除**（407 个关键帧改写、371 个空关键帧移除） |
| `transform: scale*`（柱状生长、节点呼吸） | **删除** |
| `opacity`（透明度渐变） | 上一期已删除 |
| `stroke-dashoffset`（虚线流动、曲线描边） | **保留** |
| `fill` / `stroke`（颜色强调） | **保留** |

配套：
- `eval-threshold.svg` 的两条曲线改为「描边绘制」（`stroke-dashoffset`），没有方框移动；
- `long-context.svg`、`sliding-window.svg` 标 `data-static="true"` 并写明静态理由；
- `docs/v1/diagram-anim.css`：删除 `diagramIn`（入场位移）、`diagramPulse`（节点呼吸）
  与图片 hover 的 `translateY(-2px)`，只留 `diagramFlow`；
- `docs/v1/demos/demo.css`：删除柱条的 `transition: width`（演示里的柱状生长）；
- 转换器 `scripts/audit/remove_motion_animations.py` 可复核；
- 内联 SVG（13 处）同步清理：`scripts/audit/remove_motion_inline.py`，
  并去掉 `<style>` 块里的空行——空行会让 Markdown 的 raw HTML 块提前结束，把 SVG 截断；
- 柱子用 `width`/`height` 「长出来」的动画（`growW`、`stepFill`）一并删除；
- 门禁 F12 的禁止清单扩展到 `transform`/`opacity`/`width`/`height`/`x`/`y`/`cx`/`cy`/`r`，
  并覆盖章节内联 SVG；
- **新增门禁 F12**：关键帧动画 `transform` 或 `opacity` 即报错；F4 允许 `data-static="true"` 的纯静态图。

### 9.2e 六期：按「动画只做阅读辅助」清理循环动效

**原则**：动画只能为阅读提供指导性辅助，不能成为干扰阅读的多余效果。

**盘点**：此时剩下的动画里，**97 个关键帧是无穷循环**——虚线一直流动（`flow` 95 处）、
格子闪烁（`hitPulse`、`occupy`）、排队路径流动（`queueFlow`）、SMIL 形变循环
（`matrix-transform` 的 `<animate repeatCount="indefinite">`，本质是方块在滑动）。
这些都没有终点、反复播放，只是把视线从文字上拽走。

**处置**：

| 动画 | 判定 | 处置 |
|---|---|---|
| `flow` 虚线流动（95 处） | 方向已由箭头表达，属装饰 | 删除；连接线保留虚线样式作为静态区分 |
| `hitPulse` / `occupy` 闪烁 | 状态已由颜色与标注表达，属装饰 | 删除 |
| `queueFlow` 流动路径 | 同上 | 删除 |
| `matrix-transform` 的 SMIL 形变 | 方块在滑动 + 无限循环 | 改为静态：紫色多边形直接落在绿色虚线目标框内 |
| `diagramFlow` / `diagramPulse`（共享层） | 循环动效 | 删除 |
| `draw` 曲线描边绘制（6 处） | **一次性、揭示曲线走向、随即静止** | **保留** |

配套：
- 93 张图中的 91 张删除循环动画后已无任何动画，按 F4 约定标 `data-static="true"`
  并写明静态理由（连接方向由箭头表达）；
- `demo.css` 去掉剩余 3 处颜色过渡，交互反馈改为即时；`gradient.html` 的自动步进
  仍是用户点击「自动」才启动，不自动播放；
- **新增门禁 F13**：出现 `infinite` 或 `repeatCount="indefinite"` 即报错；
  配套更新 `tests/test_docs_consistency.py` 对共享动画层的断言。

**结果**：全站动画只剩 6 处一次性曲线绘制（3 张图 + 2 处内联），其余全部静止。

### 9.2f 七期：恢复连接线的虚线流动（按「辅助阅读」原则回补）

**反馈**：虚线流动动画属于「辅助阅读」那一类——它不移动任何方框、不改变任何文字，
只让视线顺着连接线走一遍看清数据流向，与「方框滑动」「柱子生长」不是一回事，
上一轮把它和闪烁、形变一起删掉属于删过头。

**回补**（`scripts/audit/restore_flow_animation.py`）：

| 项 | 值 |
|---|---|
| 作用对象 | 只加在 `.flow` 连接线上（87 张图），不动坐标轴、图例、方框与文字 |
| 动画通道 | 只有 `stroke-dashoffset`（只改描边图案） |
| 循环位移 | 虚线周期的整数倍（`7 5`→-24px、`6 5`→-22px、`6 4`→-20px），循环时图案无缝衔接、不跳动 |
| 速度 | 2.4s 一圈（比原先 1.6s 慢，不抢注意力） |
| 内联 SVG | 由共享层 `.figure > svg [marker-end]` 统一提供 `diagramFlow` |
| 降级 | 每张图的 `prefers-reduced-motion` 块都复位 `.flow`（静止实线） |

**F13 相应细化**：不再一刀切禁止 `infinite`，改为「只有虚线流动（关键帧仅用
`stroke-dashoffset`）可循环」；闪烁、形变、位移、缩放等循环动效仍然一律报错。

### 9.2g 八期：渲染验收发现的三处图表缺陷（逐图核对）

用 Chrome 无头渲染把图真正画出来逐张看，发现了三类此前只靠读源码发现不了的问题：

| 图 | 缺陷 | 修法 |
|---|---|---|
| `backprop-flow.svg` | ① `dL/dw` 标在「ŷ → z」箭头上，但那条箭头承载的是 `∂L/∂z`，`∂L/∂w` 是在 z 节点上算的；② 「每条箭头 = 一次链式法则」数量对不上（单层只有 2 次乘法）；③ 缺 `∂L/∂b`；④ 输入标 `(B,d)` 与下游标量损失矛盾；⑤ 中间与左边两条反向箭头起点悬空在方框下方 44px | 重写：三条弧改为「从上一个方框底边出发、落到下一个方框底边」；箭头标签改为所载的量 `∂L/∂ŷ` / `∂L/∂z = ∂L/∂ŷ·σ′(z)` / `∂L/∂x = ∂L/∂z·w`；z 节点上方的参数梯度单列一行；`(B,d)`→`(d,)` 并在末行说明 batch 取平均；末行点明「乘法发生在节点上」 |
| `lstm-gates.svg` | 「候选 g = tanh(...)」白框压在蓝色 `tanh(c_t)` 框上（x=470,y=300 vs x=505,y=330）；且它的连线引用了**不存在的 marker `#a`**，箭头渲染不出来，指向的还是「传送带」而非 ⊕ 节点 | 候选框移到左下空白区；改用曲线接到 ⊕ 节点并标 `c̃_t`；marker 换成真实存在的 `#mGray` |
| `activation-gradients.svg` | 「Sigmoid' 峰值 0.25」标签飘在 x=-5 的饱和区，离真正的峰值（x=0）极远，读者会以为峰值在负半轴 | 标签移到峰值左侧并加引线 |

**新增门禁 F14**：SVG 内部引用（`url(#id)`）必须都有对应定义。
`lstm-gates` 那个不存在的 marker 就是这样漏网的——它不报错，只是让箭头悄悄消失。

### 9.2h 九期：全量图表的版面与美术审查（G1–G8）

**问题**：之前的审查只覆盖「图在不在、文案对不对、动画合不合规」，
没有管**版面本身好不好看**——框太小、挤在一起、箭头太短看不见、
文字压在框边上、图例被画布截断。这些问题读源码看不出来，必须画出来看。

**做法**：新增两个脚本 + 一套门禁。

| 脚本 | 作用 |
|---|---|
| `scripts/audit/check_geometry.py` | G1–G8 版面规则（可单独运行，也可被 `check_figures.py` 调用） |
| `scripts/audit/normalize_layout.py` | 版面规整器：统一框高/框宽/间距，并带**自检回滚** |
| `scripts/audit/render_sheet.py` | 用 Chrome 无头把 97 张图全部渲染成 PNG，供目视核查 |
| `scripts/audit/rebuild_diagrams.py` | 从干净基线重建图集并重放全部改动（可复现） |

**门禁规则**：

| 规则 | 内容 |
|---|---|
| G1 | 字号 ≥ 12px（缩放到 1024px 容器后仍可读） |
| G2 | **横向**流程箭头 ≥ 60px；竖向层间连接符 ≥ 20px；短箭头必须有文字标注 |
| G3 | 内容框宽 ≥ 90px；高度按行数定（单行 30px、多行 44px）；标签芯片与网格单元豁免 |
| G4 | 同排相邻框间距 ≥ 16px；密集标签条（逐位置对齐的序列）豁免 |
| G5 | 箭头方向与虚线流动方向一致（`marker-start` + `.flow` 是矛盾组合） |
| G6 | 内容铺满画布（覆盖率 ≥ 45%），且不越界；图标尺寸豁免 |
| G7 | 两个内容框不得压盖（重叠 > 35% 报错）；标注框（`fill="none"`）豁免 |
| G8 | 文字不得贴在框边上（锚点距框边 ≤ 6px 且纵向在框内） |

**规整器的三个坑**（都踩过并修掉了）：

1. **矩阵网格不能加宽**——网格单元是热力图的小方块，加宽会撑破画布；
   只能整体平移或等比缩放。
2. **重叠框必须联动**——高亮覆盖层（`class="hit"`）与底框完全重叠时，
   若各自独立移动会与底框错位；按「重叠分组」处理，且文字只平移一次
   （否则同一段文字会被平移两次）。
3. **行分组不能用「有任何重叠」**——居中的说明框会把左右两侧的小标签
   拉进同一排，导致重排后整张图错位；改用垂直中心对齐判定，
   且不同面板的框不并排。

另加**自检回滚**：规整后比较「越界 + 压盖」计数，变差就还原该文件。

**逐图渲染核查（97 张）发现的真实缺陷**：

| 图 | 缺陷 | 修法 |
|---|---|---|
| `xor-hidden-layer.svg` | 左栏说明文字跑到右栏，与右栏文字**叠印**；右栏只有一条线、缺 4 个点与区域（图文不匹配） | 重画右栏：两条线（横+纵）切出对角两片绿色区域，正好罩住两个绿点；左栏说明下移到左栏底部 |
| `attention-mask.svg` | 第三栏「交叉注意力」框与「K、V」标签**重叠**；E/D 列与框挤在 276px 内 | E/D 列收窄外移，框恢复 88px，「K、V」「Q」移到各自箭头正上方 |
| `attention-weights.svg` | 权重标签「马路 0.33」压在「它」框边 | 标签右移 16px，与框脱开 |
| `gradient-accumulation.svg` | 「错误：…」标签是深红字压在红条上，**对比度不足** | 改白字 |
| `dpo-beta.svg` | 图例「β = 0.1：学得快，易偏离参考模型」被画布右边缘**截断** | 三条图例统一右对齐到曲线终点 x=930 |
| `agent-stop-conditions.svg` | 「step n / max m」徽标压在「③ 执行工具」框顶边、离「④」只有 2px | 徽标上移左移，脱开两个框 |
| `platform-layers.svg` | 三层之间的连接箭头只有 12px，几乎看不见 | 层间距 12px → 20px |
| `agent-stop-conditions` / `design-serving-admission` / `rag-chunk-recall` | 引用了**不存在的 marker `#a1`** → 箭头静默消失 | 补上 marker 定义（F14 门禁守住） |
| `capstone-loop` / `quantization-flow` / `rag-flow` / `safety-layers` + 工程课 3 张 | 使用**旧配色**（`#6366f1` / `#64748b`） | 统一到当前设计系统（F15 门禁守住） |
| 全部 9 张 | 存在 10px / 11px 的**小于 12px 字号** | 统一提到 12px（G1 守住） |
| `design-serving-admission` | 底部说明条**超出 viewBox** | 画布高度 520 → 540 |

| `swiglu-gating.svg` | ⊙ 框的说明文字（18 字 ≈ 216px）放在**框内部**，溢出并压到绿色 W₂ 框上 | 说明文字移到框外下方 |
| `design-runnable.svg` | 「doctor / prepare / train」超出所在框 17px | CLI 框 155 → 180px |
| `embedding-space.svg` | 「…（共 5000 维）」的锚点落在格子条内，看着像框内文字 | 标注移到格子条之外 |
| `model-evolution.svg` / `design-data.svg` | 说明文字比所在框宽 3–11px | 相应加宽框体 |

**追加 G9**：文字不得溢出所在框（按真实字号估算宽度，超出即报错）。

**最终**：几何审查 0 问题（97 张图全过），`check_figures.py` 全部通过。

### 9.2i 十期：逐张目视核查全部 97 张图

**为什么之前的门禁不够**：G1–G9 只能检查"能被规则表达"的问题
（字号、间距、越界、压盖）。**文字叠印、配色失效、比例失真、
语义与视觉矛盾**这四类，规则查不出来，必须人眼看。

**做法**：先把渲染方式改对——原来固定 1000×600 窗口截图，
不同宽高比的图会留下大片"假空白"；改为按 `viewBox` 比例开窗口。
然后把 97 张图按 2×2 拼成 25 张联系表，逐张看。

**查出的真实缺陷（12 类，全部已修）**：

| # | 图 | 缺陷 | 修法 |
|---|---|---|---|
| 1 | `gru-vs-lstm` | 两个框内**两行文字完全叠印**（重复插入了两套文字） | 合并成一套，框内排 4 行 |
| 2 | `kv-cache-scaling` | 柱子越出绘图区，`32 GiB`/`64 GiB` 标签跑到标题行；红框压柱子 | 改线性比例（3.44px/GiB），标签回柱顶，红框移到左侧空白，权重线归位到 15 GiB |
| 3 | `softmax-temperature` | 左侧 `T = 0.5（更尖）` 标签被柱子盖住 | 三组标签移到柱底下方，画布 +14px |
| 4 | `grad-vanish-rnn` | 六个状态框**阶梯上升 + 尺寸递减**，视觉说"变强"、数值是"衰减" | 改为同基线递减柱，加"← 反向传播方向"标注 |
| 5 | `embedding-space` | 右侧两行结论被红色虚线箭头**穿过** | 移到箭头之外的右下空白 |
| 6 | `guardrail-decision` | 第三行三个框被整体左移，盖住行标签「数据泄露」 | 对齐回前两行（x=140/380/620） |
| 7 | `design-control` | `paused` 框右边缘到 1039，**超出画布 39px 被裁**；红弧箭头悬空 | 五框重排到 35..965，红弧落到框底边并加「✕ 非法：不能跳过中间状态」 |
| 8 | `design-serving-admission` | 4 个槽位方块**没写 fill → 渲染成纯黑块** | 补浅紫填充 + 加「4 个槽位全部占满」说明 |
| 9 | `design-release-pipeline` | `.step{opacity:.35}` 让 12 个步骤框只有 35% 不透明度，几乎看不清 | 恢复不透明，删掉孤立分隔线 |
| 10 | `design-ragged-layout` | 色块条右边到 1262（画布 1000）被裁；且比例错了（7 token 的块比 3 token 的还窄） | 按 7:3:12 重排到 30..870，刻度对齐边界 |
| 11 | `bpe-merge` | 纯文字列表（`u n h a p p y`），非图形化；且合并后序列漏了一个 p | 重做为 4 阶段 token 色块序列，修正为 `un h a p py` |
| 12 | `sliding-window` | 矩阵偏左、右侧大片空白；行列标签与格子错位 | 重写 8×8 矩阵，居中、加格间距、补颜色图例 |
| 13 | `quantize-grid` | 孤立的红色圆点，无任何指代 | 移到「离群值」说明旁，加「一个离群权重」 |
| 14 | `kv-cache-growth` | 绿色「KV 追加」块孤立在右上，与阶梯条无关 | 移到第 5 步末端，标「← 这一步新追加的 1 格」 |

**另外发现一个系统性缺陷（影响 100 处）**：

SVG 里 **CSS 类规则的优先级高于 `fill` 表现属性**，所以
`<text class="note" fill="#ef4444">` 实际渲染是 `.note` 的灰色 ——
作者想用红/蓝/绿表达的强调色全部失效，**颜色的信息编码整体丢失**。
新增 `scripts/audit/fix_fill_override.py`，把这类 `fill` 改写成
`style="fill:..."`（inline style 优先级最高），一次修复 100 处。

**新增工具**：

| 脚本 | 作用 |
|---|---|
| `scripts/audit/check_overflow.py` | 严格越界扫描（容差 2px，逐图元） |
| `scripts/audit/fix_fill_override.py` | 修复 fill 被类样式覆盖 |
| `scripts/audit/render_sheet.py` | 按 viewBox 比例渲染（改掉了固定窗口造成的假空白） |

**最终**：97 张图逐张看过，几何审查 0 问题、越界 0、图表门禁全绿。

### 9.2j 十一期：图表居中 + 内联图统一比例

**问题一：内联图的比例不一致**

章节内联 `<svg>` 的 viewBox 宽度有三种（450 / 650 / 750），而它们都会撑满
正文容器（1024px），于是被放大 **2.28× / 1.58× / 1.37×**。同一章里不同图的
框和字大小差了一倍多，看起来不像一套图。

修法：给每个内容图设 `max-width = viewBox 宽 × 1.35`，统一成 1.35 倍；
行内图标（viewBox 24，14px 显示）不受影响。

**问题二：图在页面里是歪的**

`.figure > svg` 没有 `display:block` / `margin:auto`，限宽后靠左。
而且更关键的是——**SVG 画布居中了，但画布里的内容偏左**：
这些图的内容从 x=0/30 开始写，viewBox 却比内容宽，实测偏移 2%~18%。

两步修：
1. CSS 补 `display:block; margin:0 auto`；
2. 按内容真实边界收紧 viewBox，并同步 `max-width`。

收紧后全部 19 张内联图的偏移归零。

**问题三：外部图内容也偏左**

93 张外部图里有 8 张内容明显偏左（最多 22%，如 `attention-heatmap`
内容只占 30..520，右边 480px 全是空白）。

用 `<img>` 撑满文档列宽时，这种偏移会被放大成"整张图歪着"。

**踩过的坑（重要）**：

前两版用几何估算算内容中心，都算错了——
1. 第一版没解析 `path`，漏掉了弧线；
2. 第二版把 `text` 的 x 当成左边界，但 `text-anchor="middle"` 时 x 是中心，
   还漏了文字宽度，导致算出的中心偏了几十像素。

第三版改成**渲染后按像素测量**：截图 → 找非背景像素的包围盒 → 换算成 viewBox
单位。这是唯一可靠的办法。

顺带修掉两个 Chrome 参数坑：
- `--default-background-color` 必须 8 位 hex，且**不带 `#`**；
- 44 个 SVG 带 `<?xml` 声明，`re.match(r"<svg")` 匹配不到，要用 `re.search`。

**结果**：8 张外部图 + 19 张内联图的偏移全部归零（像素复核误差 ≤1px）。

**新增工具**：

| 脚本 | 作用 |
|---|---|
| `scripts/audit/unify_inline_scaling.py` | 内联图统一 1.35 倍 |
| `scripts/audit/tighten_inline_viewbox.py` | 内联图 viewBox 收紧到内容边界 |
| `scripts/audit/center_by_pixels.py` | 渲染后按像素把外部图内容居中 |

### 9.2k 十二期：箭头/虚线长度与方框间距的配合

**规则**：连接线的长度必须等于它两端方框之间的净间距。线画长了会插进
方框里（方框被"挤"），画短了两头接不上。

**新规则 G10**，覆盖三类连接线：

| 检查器 | 覆盖对象 | 判据 |
|---|---|---|
| `check_connector_spacing.py` | 外部图的 `<line>` 连接线 | 线两端贴框时，线长 vs 框间距 |
| `check_inline_connectors.py` | 章节内联 `<svg>` 的 `<line>` | 同上（内联图此前完全没被覆盖） |
| `check_path_connectors.py` | 外部图的 `<path>` 曲线连接线 | 起点是否插在方框内部 |

阈值：框间距 ≥ 16px；线长与间距的差 ≤ 24px（给箭头留白）。

**实测结果**：

- 外部图 181 条连接线中 138 条两端都能贴到框边，这 138 条的
  **线长 − 间距 差值中位数 0、最大 +0** —— 也就是说作者原本就画准了；
- 余下 43 条是坐标轴、导轨、禁止线等装饰线，本就不该接框；
- 真正的问题只有 2 处，都已修：
  - `ch15` 内联图：五段框间距只有 15px → 统一拉到 22px，箭头同步加长；
  - `platform-layers`：三个 940px 宽的层框间距 14px → 22px。

**踩过的坑**：

第一版检查器把坐标轴刻度线（5px 的小短线）也当成连接线，误报 16 处；
第二版"线插进框里"的判定符号写反，把**线长恰好等于间距**（最理想的情况）
全判成了问题，报了 95 处假警报。两处都是判定逻辑的问题，不是图的问题。

**新增工具**：

| 脚本 | 作用 |
|---|---|
| `scripts/audit/check_connector_spacing.py` | 外部图直线连接线 |
| `scripts/audit/check_inline_connectors.py` | 内联图直线连接线 |
| `scripts/audit/check_path_connectors.py` | path 曲线连接线 |

三个检查器已并入 `check_figures.py` 的 G10，与 G1–G9 一起跑。

### 9.3 新增图清单与动画语义

| 图 | 章节 | 表达的语义动作 |
|---|---|---|
| `design-ragged-layout.svg` | ch37 | 窗口沿 token 流逐段滑动，对照被否掉的定宽布局与 padding 浪费 |
| `design-release-pipeline.svg` | ch43 | 十二步逐个点亮；任一失败亮 STOP；通过后六处版本位扇出 |
| `design-metrics-gate.svg` | ch40 | 三个指标条按口径生长；非有限 loss 打叉并亮红牌 |
| `design-control-reconcile.svg` | ch42 | 三条证据逐条核对，再分「接管 / 标记 interrupted」两个判定 |
| `design-serving-admission.svg` | ch41 | 四个槽位逐个被占满 → 分叉成「排队」与「立即 429」；上下文预算三段 |
| `design-lr-warmup.svg` | ch38 | lr 曲线绘出（warmup 升 + cosine 降）；标出 step=0 的 lr=0；累积不除 N 的红条被放大 |
| `quantize-grid.svg` | ch31 | 连续值吸附到 8bit/4bit 格点；离群值收缩格距、clamp 出界值 |
| `kv-cache-scaling.svg` | ch32 | 四档上下文的 KV 柱逐根长高，128K 处高亮「≈ 权重 4–5 倍」 |
| `rag-chunk-recall.svg` | ch28 | 切块与重叠带；50 个候选逐点淡出，只留 5 个实心点 |
| `agent-stop-conditions.svg` | ch29 | 四步循环 + step 徽标；三个终止出口与 STOP 叉 |
| `guardrail-decision.svg` | ch30 | 3×3 风险×防线矩阵逐格点亮；输出层脱敏格高亮 |
| `design-criteria-translation.svg` | ch34 | 四条口号逐行翻译成判据；「写不出判据」打叉 |

---

## 10. 验收标准

1. `uv run python scripts\audit\check_figures.py` 退出码 0。
2. `uv run pytest` 全绿（含新增门禁用例）。
3. `scripts/check.bat` 12 步全绿（图表门禁并入第 6 步；含重建站点与站点一致性校验）。
4. 每个 SVG：语义色正确、无层叠覆盖、动画表达本章论点、`prefers-reduced-motion` 降级后仍是完整可读的静态图。
5. 每个章节：图的 alt/figcaption 只描述图上真实存在的元素；正文数字与图上数字一致。
6. 版本号已递增，站点产物与源一致（`tests/test_v1_tutorial.py::test_v1_committed_site_is_current` 通过）。
7. `docs/v1/assets/` 只剩 `favicon.svg`，章节图一律 `../diagrams/`。
8. 全量 `pytest`：693 passed / 22 skipped / 0 failed。
9. 关闭动画后（`prefers-reduced-motion: reduce`）93 张图仍为完整可读的静态图。
