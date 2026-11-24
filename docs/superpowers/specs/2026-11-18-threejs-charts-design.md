# 教程图表 Three.js 化 · 设计文档

- **日期**：2026-11-18
- **状态**：已实施（P0–P3 于 2026-11-18 完成）；本文件保留设计基线
- **范围**：`docs/v1` 教程（46 章 + 基础卷）的**坐标/数据图**重建
- **关联**：`docs/v1/QUALITY.md`（内容质量标准）、`docs/dev/plans/2026-11-17-tutorial-visuals-audit.md`（既有图表审计规范）、`scripts/audit/check_figures.py`（图表门禁）

> **实施结果**：设计清单中的 44 张坐标/数据图已全部接入 Three.js，旧 SVG 冻结为
> 无 WebGL / 无 JS 时的静态回退；后续图表继续按本设计的运行时与门禁扩展，当前共
> 46 个图表模块，全部被章节引用。
>
> **口径说明（2026-11-24）**：文中「93 张 SVG / 9 个交互演示」是设计时的基线；
> 当前图集为 101 张 SVG、11 个交互演示，教程内联图另计。

---

## 1. 背景

`docs/v1` 教程目前有 **93 张手写 SVG** 插图（`docs/diagrams/`）与 **9 个 HTML 交互演示**
（`docs/v1/demos/`）。其中：

- **44 张是真正的坐标/数据图**——有横纵轴、有数值、有曲线/柱/矩阵。它们的数值是手抄进
  SVG 的路径坐标里的，与实验脚本之间没有任何机器可验证的联系。
- **49 张是流程/架构图**——learning-map、rag-flow、agent-loop、design-* 等，没有坐标系，
  SVG 是更合适的载体，**本次不动**。

问题不在于「有没有图」，而在于：

1. **数据没有源头**。图上的数是手抄的，实验脚本跑出来的数可能已经变了，图不会跟着变。
2. **图与章节论点脱节**。多数图只画出「有哪些东西」，没有画出「这件事在发生什么」。
   2026-11-17 的全量审计已经指出这条判据：**一张图的动画必须能回答"这张图讲的那件事，
   发生了什么变化"**。
3. **无法表达三维关系**。embedding 空间、线性变换、优化器在损失曲面上的走法，本质是
   三维的，却只能画成二维示意图。

`docs/v1/demos/vector-3d.html` 已经用 vendored `three.min.js` 跑通了一个真三维图，
技术底座是现成的。

## 2. 决策摘要

| # | 决策 | 理由 |
|---|---|---|
| D1 | **只改 44 张坐标/数据图**，49 张流程/架构图保持 SVG | 流程图没有坐标系，Three.js 是错配的工具 |
| D2 | **章节内嵌 `<canvas>` + 统一图表运行时**，非 iframe、非构建期渲染 | 站点必须自包含且能 `file://` 直接打开；内嵌与正文排版一体 |
| D3 | **数据由仓库 lab/experiment 真实产出**（JSON 快照） | 符合本仓库「数值契约」传统：图上的数 = 读者跑 lab 看到的数 |
| D4 | **一次性动画 + 重播 + 三级静态降级** | 与门禁 F13「禁止无限循环动画」一致；动画只作阅读辅助 |

### 2.1 已明确的取舍

- **旧 SVG 保留作静态回退**，不删除。仓库 2026-11-17 审计已把「SVG 数字 ↔ 正文 ↔ lab」
  三方对齐过，三者一致，保留回退不产生数值漂移；删掉会让无 JS 读者失去全部视觉信息。
  旧 SVG **冻结不再修改**。
- **3D 只给 6 张**，其余 38 张为 2D。坐标图 3D 化会降低读数精度，不为炫技而 3D。
- **不引入图表库**（ECharts / Chart.js 等）。仓库已有 4 套图表门禁与一个用 ECharts 的
  前端 console，引入第二套渲染体系会与门禁打架，也会让"站点自包含"变脆。
- **图表全部手写 spec**，不写通用图表库。每张图按自己的教学点定制，这是"关联图示"能
  落地的前提。

## 3. 范围：44 张坐标图清单

判定规则：**图上存在数值轴或数值矩阵 → 坐标图**；只是盒子与箭头 → 流程图。

### A 组 · 数学与训练地基（13 张）

| # | chart id | 章节 | 维度 | 数据源 | teaching（本章结论） |
|---|---|---|---|---|---|
| A1 | `vector-similarity` | ch2 / basics | **3D** | labs/01_vector.py | 余弦只看方向：猫≈老虎，与金鱼近乎垂直 |
| A2 | `vector-evolution` | ch2 | **3D** | labs/01_vector.py | 词表编号 → one-hot → 稠密向量：从稀疏无序到有几何关系 |
| A3 | `matrix-transform` | ch3 / basics | 2D | labs/02_matrix.py | 矩阵乘法就是线性变换：把空间拉伸/旋转 |
| A4 | `linear-transform-zoo` | ch3 | 2D | labs/02_matrix.py | 缩放改变面积、剪切保持面积、旋转保持长度 |
| A5 | `two-linear-layers` | ch3 | 2D | labs/02_matrix.py | 两个线性层复合仍是线性，除非中间加非线性 |
| A6 | `gradient-descent` | ch4 | 2D | labs/03_gradient.py | 梯度只给方向，学习率决定步长 |
| A7 | `optimizer-comparison` | ch4 / basics | **3D** | labs/22_optimizers.py | 狭长山谷里 SGD 震荡、Momentum 收敛、Adam 最稳 |
| A8 | `softmax-crossentropy` | ch5 | 2D | labs/18_softmax.py | 分数 → 概率 → 取正确类概率 → 对数损失 |
| A9 | `softmax-temperature` | ch5 | 2D | labs/18_softmax.py | T 越小分布越尖，越大越平 |
| A10 | `xor-hidden-layer` | ch6 | **3D** | labs/05_neuron.py | 单层线性分不开 XOR，加隐藏层可分 |
| A11 | `activation-gradients` | ch7 | 2D | labs/06_activation.py | 饱和区导数接近 0，多层连乘 → 梯度消失 |
| A12 | `loss-curves` | ch8 | 2D | labs/07_loss_function.py | 自信且错误会被重罚：CE 爆炸、MSE 几乎无感 |
| A13 | `loss-logits-vs-prob` | ch8 | 2D | labs/07_loss_function.py | CE 梯度是 p−y；MSE 梯度被 sigmoid 压扁 |

### B 组 · 模型结构（15 张）

| # | chart id | 章节 | 维度 | 数据源 | teaching |
|---|---|---|---|---|---|
| B1 | `ngram-window` | ch11 | 2D | labs/10_ngram.py | 固定窗口滑动，统计下一个词的概率 |
| B2 | `ngram-smoothing` | ch11 | 2D | labs/10_ngram.py | 零概率 → 加一平滑 / 回退插值 |
| B3 | `embedding-space` | ch12 | **3D** | labs/11_word_embedding.py | 语义相近的词，方向相近 |
| B4 | `window-vs-rnn` | ch12b | 2D | labs/17_ffnn_lm.py | 定长窗口 / RNN / 注意力，用历史的代价不同 |
| B5 | `grad-vanish-rnn` | ch13 | 2D | labs/12_rnn_lstm.py | 权重连乘 → 远距离梯度指数衰减 |
| B6 | `attention-weights` | ch14 | 2D | labs/13_attention.py | 注意力把权重分给相关的 key |
| B7 | `attention-heatmap` | ch14 | 2D | labs/13_attention.py | 行是 query、列是 key，上三角被因果掩码挡住 |
| B8 | `multihead-weights` | ch14 | 2D | labs/19_multihead_attention.py | 多个头关注不同关系，拼接后投影回 d 维 |
| B9 | `attention-mask` | ch17 | 2D | labs/16_encoder_decoder.py | 因果掩码 vs 交叉注意力的掩码形状 |
| B10 | `pretrain-shift` | ch18 | 2D | llm_lab/training/strategies.py | 输入 `x[:-1]`、标签 `x[1:]` |
| B11 | `sft-loss-mask` | ch19 | 2D | llm_lab/training/strategies.py (SFT) | 只有 assistant 段参与 loss |
| B12 | `sft-template-diff` | ch19 | 2D | llm_lab/training/strategies.py (SFT) | 模板差值法：整句一次前向，段级 mask |
| B13 | `packing-bucketing` | ch18 | 2D | labs/34_data_pipeline.py | 不打包浪费约 40% 槽位，打包+分桶降到约 5% |
| B14 | `sliding-window` | ch32 | 2D | labs/21_sparse_attention.py | 滑窗注意力只算窗口内的注意力 |
| B15 | `kv-cache-growth` | ch21 | 2D | llm_lab/inference/generation.py | KV Cache 逐步追加，权重不变、显存线性增长 |

### C 组 · 训练、对齐与评估（9 张）

| # | chart id | 章节 | 维度 | 数据源 | teaching |
|---|---|---|---|---|---|
| C1 | `kv-cache-scaling` | ch32 | 2D | labs/29_long_context.py | KV Cache 显存随上下文线性增长，128K 时超过权重数倍 |
| C2 | `training-memory` | ch22 | 2D | experiments/02_performance_optimization.py | 训练显存的四部分构成与各自的作用 |
| C3 | `moe-activation-ratio` | ch23 | 2D | experiments/03_moe_distillation.py | 显存按总参数、算力按激活专家，两个预算 |
| C4 | `distillation-soft-labels` | ch23 | 2D | experiments/03_moe_distillation.py | 教师软标签 KL + 硬标签交叉熵加权 |
| C5 | `dpo-margin` | ch20 | 2D | llm_lab/training/strategies.py (DPO) | margin = chosen 与 rejected 的对数概率差，越接近 0 越难 |
| C6 | `dpo-beta` | ch20 | 2D | llm_lab/training/strategies.py (DPO) | β 三档：0.1 易跑偏、0.3 常用、0.7 可能欠拟合 |
| C7 | `eval-threshold` | ch26 | 2D | labs/23_evaluation.py | 阈值放宽：precision 下降、recall 上升 |
| C8 | `confusion-matrix` | ch26 | 2D | labs/23_evaluation.py | TP/FN/FP/TN 与 precision、recall 的分母差异 |
| C9 | `threshold-cost` | ch26 | 2D | labs/23_evaluation.py | 按错误成本选择阈值，而不是按 F1 |

### D 组 · 系统与工程（7 张）

| # | chart id | 章节 | 维度 | 数据源 | teaching |
|---|---|---|---|---|---|
| D1 | `gradient-accumulation` | ch10 | 2D | labs/09_neural_network.py | 4 个 micro-batch 累加后统一 step，等效 batch = 32 |
| D2 | `rank-ladder` | ch27 | 2D | labs/24_lora.py | LoRA 的 rank 阶梯与参数占比 |
| D3 | `rag-chunk-recall` | ch28 | 2D | labs/25_rag.py | 切块与重叠，召回 Top-50 经 rerank 只留 5 条 |
| D4 | `design-runtime-tiers` | ch36 | 2D | labs/33_minimal_runnable.py | 运行时三档的默认值与上限，以及 auto_tune |
| D5 | `design-ragged-layout` | ch37 | 2D | labs/34_data_pipeline.py | 变长 memmap：token 平铺，offsets 记录区间 |
| D6 | `design-lr-warmup` | ch38 | 2D | labs/35_training_core.py | warmup 首步 lr=0；梯度累积不除以 N 放大等效学习率 |
| D7 | `quantize-grid` | ch31 | 2D | labs/28_quantization.py | 8bit/4bit 格点密度，离群值撑大 scale 导致精度损失 |

**合计 44 张**：**3D 5 张**（A1 `vector-similarity`、A2 `vector-evolution`、
A7 `optimizer-comparison`、A10 `xor-hidden-layer`、B3 `embedding-space`），
**2D 39 张**。

> **实施结果（2026-11-18）**：44 张全部落地并接入章节；另加 3D 试点
> `moe-routing`（ch23，原属流程图，因 3D 空间关系更清楚而改）与 `attention-mask`
> （ch17，三层掩码平面）。未动的 49 张流程/架构图保持 SVG。

> B9 `attention-mask` 可另做一版三维掩码面作为**可选增强**，不计入 44 张基线。
> 分组只为排期，编号在实施中可微调；**清单本身是门禁 F16 的依据**。

### 3.1 数据源优先级

每张图的数据源按以下顺序确定，写进 spec 与图注：

- **D1**：章节 front matter `labs:` 列出的实验脚本（最优先，图上的数 = 读者跑 lab 看到的数）；
- **D2**：章节「对应代码」指向的 `llm_lab/` 生产代码（如 ch18–ch21）；
- **D3**：章节正文给出的解析公式（如 DPO 的 margin 与 β），此时**必须在图注里写出公式**。

### 3.2 不改的 49 张（流程/架构图）

`agent-loop` `agent-stop-conditions` `backprop-flow` `bpe-merge` `capstone-loop`
`design-control` `design-control-reconcile` `design-criteria-translation` `design-data`
`design-evaluation` `design-layers` `design-metrics-gate` `design-recovery`
`design-release` `design-release-pipeline` `design-requirements` `design-runnable`
`design-serving` `design-serving-admission` `design-training` `dpo-flow`
`embedding-training` `ffnn-lm-dataflow` `frontier-map` `generation-loop` `gru-vs-lstm`
`guardrail-decision` `kv-cache` `learning-map` `long-context` `lora-adapter` `lora-qlora`
`lstm-gates` `model-evolution` `moe-routing` `multihead-split` `neuron-flow` `neuron-layer`
`pipeline-overview` `pretrain-pipeline` `quantization-flow` `rag-flow` `residual-layernorm`
`safety-layers` `swiglu-gating` `tokenizer-split` `training-loop` `training-stages`
`transformer-overview`

（44 + 49 = 93，与 `docs/diagrams/` 的实际文件数一致。清单以 §3 的分类规则为准，
实施时由 `scripts/audit/check_figures.py` 的新规则 F16 反向核对。）

## 4. 架构

```
docs/v1/
├── charts/                       ← 新增
│   ├── vendor/three.min.js       ← 从 docs/v1/demos/vendor 提升为共享（r128 UMD）
│   ├── runtime.js                ← 图表运行时
│   ├── runtime.css               ← 复用 theme.css 令牌
│   ├── charts/<id>.js            ← 每张图一个模块：声明 spec + 注册
│   └── data/<id>.json            ← 数据快照（唯一真源）
├── demos/                        ← 引用路径改为 ../vendor/three.min.js
└── content/*.md                  ← 坐标图位置换成 <figure class="chart-figure">

scripts/export_chart_data.py      ← 从 lab/experiment 复算 → data/*.json（幂等）
scripts/audit/check_figures.py    ← 新增 F16–F21
tests/test_chart_data.py          ← 快照新鲜度 + 清单完整性
```

### 4.1 构建集成（`docs/v1/build.py`）

1. `charts/` 整目录复制到 `site/charts/`；`vendor/three.min.js` 复制到 `site/vendor/`。
2. 数据源是 `data/<id>.json`（JSON，Python 侧好解析），构建时生成 `site/charts/data/<id>.js`
   （`window.LLMLabChartData["<id>"] = {...}`）——**因为 `file://` 下 `fetch` 会被 CORS 拦掉**。
3. 含 `data-chart=` 的页面注入：
   ```html
   <script src="vendor/three.min.js"></script>
   <script src="charts/runtime.js"></script>
   ```
   无图的页面**不注入**（three.js 约 600KB，只在需要时加载）。
4. 构建时把数据表内联进章节 HTML（`<details class="chart-data">`），无 JS 也能读到数。
5. **路径基准**：运行时用 `document.currentScript.src` 推出 `charts/` 基址，据此加载
   `charts/data/<id>.js` 与 `charts/charts/<id>.js`；`data-fallback` 的相对路径以**站点根**
   为基准（`diagrams/<id>.svg`）。这样站点整体挪目录也不会断链。

### 4.2 章节写法

```html
<figure class="chart-figure" data-chart="loss-curves" data-fallback="diagrams/loss-curves.svg">
  <div class="chart-stage" role="img" aria-label="交叉熵、MAE、MSE 随正确类概率 p 的变化"></div>
  <noscript><img src="../diagrams/loss-curves.svg" alt="交叉熵、MAE、MSE 随正确类概率 p 的变化"></noscript>
  <figcaption>图 8-1　三种损失随正确类概率 p 的变化。p→0 时交叉熵爆炸，MAE/MSE 几乎无感。</figcaption>
</figure>
```

`rewrite_for_site()` 负责把 `../diagrams/` 改写成 `diagrams/`（沿用既有规则）。
图表的 `alt` 语义落在 `.chart-stage` 的 `role="img"` + `aria-label` 上（门禁 F2 相应放宽：
`<figure class="chart-figure">` 内不再要求 `<img>`，但要求 `aria-label` 非空）。

### 4.3 三级降级

| 条件 | 表现 |
|---|---|
| 有 WebGL + 有 JS | Three.js 图表（主形态） |
| 无 WebGL，有 JS | 运行时注入旧 SVG `<img>` 作静态回退 |
| 无 JS | `<noscript>` 的 `<img>` + 构建期内联的数据表 |

## 5. 运行时设计

### 5.1 渲染

| 维度 | 做法 |
|---|---|
| 2D | `OrthographicCamera`，像素对齐坐标系；轴/网格/刻度用 `Line` |
| 3D | `PerspectiveCamera` + 自写轨道控制（复用 `docs/v1/demos/vector-3d.html` 已验证的那套，不引第三方依赖） |
| 文字 | **一律用 HTML overlay**，不用 3D 精灵或 canvas 文字 → 清晰、可选中、可访问，且天然规避 F11/F12 的「文字忽明忽暗」问题 |
| 颜色 | 全部取自 `docs/v1/demos/demo.css` 的令牌（`--accent #4F46E5`、`--bg #FAF8F5`、`--green #16A34A`、`--amber #D97706`、`--red #DC2626`…），与现有 SVG/演示页同一套设计系统 |

### 5.2 渲染循环：按需渲染

**不常驻 `requestAnimationFrame`**。只有以下情况才转：

- 一次性时间轴正在播；
- 用户正在拖拽/悬停；
- 窗口尺寸变化。

静止即停。这既满足门禁 F13「禁止无限循环动画」的精神，也不烧 CPU。
门禁 F17 会检查图表模块里不出现裸的 `requestAnimationFrame` 循环。

### 5.3 动效：一次性 + 重播

- 时间轴播完即静止，图表下方给出「重播」按钮（`aria-label="重播动画"`）。
- `prefers-reduced-motion: reduce`：**跳过时间轴，直接渲染终态**，不播放任何过渡。
- 允许的通道（对齐既有 SVG 规范 §3.1/§3.2）：描边绘制（curve draw-in）、标记落位、
  阶段依次点亮、区块高亮。**不做**闪烁、呼吸、无限循环。

### 5.4 交互

- 2D：悬停出数值 tooltip（读数不改变图形本身）。
- 3D：拖拽旋转、滚轮缩放（仅用户交互时渲染）。
- 交互是**可选增强**：关掉交互，图表依然完整表达教学点。

### 5.5 无障碍

- `.chart-stage`：`role="img"` + 非空 `aria-label`（一句话说清这张图在讲什么）。
- 数据表：`<details>` 内联在章节 HTML 里，无 JS 也能读。
- 不靠颜色单独传达信息：每条曲线/柱子都有文字标注或图例。
- 字号：HTML overlay 标签 ≥ 12px（对齐 G1）。

## 6. 「关联图示/动画」规范

这是本次改造的核心要求：**图上的每个数据都要能接回章节的论点**。

每个图表模块**必须**声明下面四段，缺一不可（门禁 F18）：

```js
registerChart("loss-curves", {
  dim: "2d",
  data: "loss-curves",                         // → data/loss-curves.json
  axes: {
    x: { label: "正确类概率 p", min: 0, max: 1 },
    y: { label: "损失" },
  },
  marks: [
    { type: "line", series: "ce",  label: "交叉熵 −log p" },
    { type: "line", series: "mae", label: "MAE |1−p|" },
    { type: "line", series: "mse", label: "MSE (1−p)²" },
  ],
  teaching: "自信且错误会被重罚：p→0 时交叉熵爆炸，MAE/MSE 几乎无感",   // ①
  annotations: [
    { at: { series: "ce", x: 0.9 }, label: "p=0.9 却猜错 → loss 2.3" },  // ②
  ],
  linked: { type: "inset", kind: "prob-bars", title: "p 从哪来：softmax 输出" }, // ③
  timeline: [                                                        // ④
    { at: 0,    do: "draw", series: ["ce", "mae", "mse"] },
    { at: 700,  do: "mark", series: "ce", x: 0.9 },
    { at: 1100, do: "callout", text: "交叉熵重罚，平方误差几乎不罚" },
    { at: 1500, do: "inset" },
  ],
});
```

| 段 | 含义 | 落地要求 |
|---|---|---|
| ① `teaching` | 本图要传达的一句话结论 | 必须与章节正文一致；F20 会比对图注里的关键数值 |
| ② `annotations` | 图上高亮点/区域 + 一句话注解 | 至少一条；必须点名是哪个点/哪条曲线 |
| ③ `linked` | **关联图示**：与数据对应的概念示意 | 可选类型：`inset`（内嵌小图）、`trace`（曲线上的游标）、`band`（区间阴影）、`pair`（并置对照） |
| ④ `timeline` | 一次性动画脚本 | 必须回答「这张图讲的那件事，发生了什么变化」 |

### 6.1 关联图示的典型形态

- **内嵌小图**：`loss-curves` 下方嵌一条 softmax 概率条，回答「p 是从哪来的」；
  `attention-heatmap` 旁边嵌原句 token，回答「哪一行是它」。
- **游标**：`gradient-descent` 用一个球沿曲线下滑，游标即当前参数；
  `eval-threshold` 用一条竖线随阈值滑动，两条 P/R 曲线同步变化。
- **区间/对照**：`quantize-grid` 用离群点撑大的 scale 区间，叠在格点图上；
  `dpo-beta` 三条曲线并置。
- **阶段推进**：`ngram-window` 窗口滑移、`pretrain-shift` 输入标签错位一步、
  `kv-cache-growth` 逐步追加。

### 6.2 判据

> **把数据换成这幅画，读者多懂了什么？答不上来的图不做。**

这与仓库既有规范 §2.3「一张图的动画必须能回答这张图讲的那件事，发生了什么变化」同源。

## 7. 数据管线

```
labs/ 或 llm_lab/  ──(chart_data() 钩子)──▶  scripts/export_chart_data.py
                                                   │
                                                   ▼
                                      docs/v1/charts/data/<id>.json
                                                   │
                        ┌──────────────────────────┴──────────────────────┐
                        ▼                                                 ▼
             site/charts/data/<id>.js                          章节内联数据表
```

- 参与出图的 lab 增加一个 `chart_data()` 函数，返回 dict（纯函数、无副作用、不打印）。
  已有 lab 尽量复用现成函数，不重写数学。
- 导出脚本**幂等**：同样输入必得同样输出（随机数一律固定种子）。
- `uv run python scripts/export_chart_data.py` 生成；
  `uv run python scripts/export_chart_data.py --check` 只校验（CI 用，退出码非 0 即失败）。

**为什么不是手抄**：手抄的数与 lab 漂移时没有任何机制报警；导出脚本让「图上的数就是 lab 的数」
成为构造上的事实，而不是约定。

## 8. 门禁与测试

### 8.1 `scripts/audit/check_figures.py` 新增规则

| 编号 | 规则 |
|---|---|
| F16 | `data-chart="X"` 必须有 `docs/v1/charts/charts/X.js` 与 `data/X.json`；模块必须调用 `registerChart("X", …)` |
| F17 | 图表模块不得自带常驻 `requestAnimationFrame` / `setAnimationLoop` 循环（必须走运行时按需渲染） |
| F18 | 图表模块必须声明非空 `teaching`、至少一条 `annotation`，且 `linked` 与 `timeline` **至少一个非空**（落实「关联图示/动画」） |
| F19 | 数据快照新鲜度：`export_chart_data.py --check` 必须通过 |
| F20 | 图注数值必须能在该图的数据 JSON 中找到（算法见下） |
| F21 | `site/charts/` 与 `site/vendor/` 副本与源逐字节一致 |

F2（alt 非空）对 `chart-figure` 改为要求 `.chart-stage` 的 `aria-label` 非空。

**F20 的判定算法**（必须可实现、可复现）：

1. 从该图的 `<figcaption>` 里提取数值 token：正则 `\d+(?:\.\d+)?`；
2. 剔除**图序号**（形如 `图 8-1` 的前缀数字）与**纯整数刻度标签**（章节号、条数等，
   由图注里 `图 N-M` 形式的标记显式排除）；
3. 每个剩余数值必须能在该图 `data/<id>.json` 的**值集合**（递归展开所有数值）中找到，
   匹配规则为「四舍五入到 3 位有效数字后相等」，或「数值 ×100 后与某个百分比字段相等」；
4. 找不到即报错，并打印图注里的数值与数据里的候选值。

这样「图注写 2.3，数据里没有 2.3」会被拦下，而「约 40%」「128K」这类带单位或取整的
表述由第 3 步的百分比匹配覆盖。

### 8.2 测试

- `tests/test_chart_data.py`
  - 快照新鲜度（重算 vs 提交）；
  - §3 清单里的 44 个 chart id 都有 module + data；
  - 每个 module 都声明了 `teaching` + `annotation`；
  - 3D/2D 标注与清单一致。
- `tests/test_v1_tutorial.py` 增量
  - 章节页含图表挂载点、`<details>` 数据表、脚本引用；
  - 构建产物与内容源一致（既有断言不变）。

### 8.3 版本与发布

按仓库既有流程：任何改动都要 `uv run python docs/v1/bump_version.py patch --note "…"`
再 `uv run python docs/v1/build.py` 重建站点。第三方声明补进
`docs/ACKNOWLEDGEMENTS.md` / `docs/THIRD_PARTY_NOTICES.md`（three.js，MIT）。

## 9. 实施分期

| 阶段 | 内容 | 出口条件 |
|---|---|---|
| **P0 基础设施** | 目录骨架、`runtime.js`/`runtime.css`、`export_chart_data.py`、build 集成、门禁 F16–F21、3 张样板图（`loss-curves` 2D、`optimizer-comparison` 3D、`embedding-space` 3D） | 全链路跑通；门禁与测试通过 |
| **P1** | A 组 13 张 + B 组前 8 张（21 张） | 各组门禁通过，headless Chrome 逐张渲染核查 |
| **P2** | B 组后 7 张 + C 组 9 张（16 张） | 同上 |
| **P3** | D 组 7 张 + 工程课 4 张缺图补齐 + 全量门禁 | `scripts/check.bat` 全绿 |

P1–P3 按组并行推进（每组一个子代理），统一遵守本 spec 的 spec 结构与运行时 API。

### 9.1 顺带修复（既有 bug，非图表改造主体）

1. **工程课 4 张死链**：`docs/build/content/` 引用 `platform-layers.svg`、
   `train-dataflow.svg`、`checkpoint-resume.svg`、`release-gates.svg`，这四个文件**不存在**，
   且 `docs/build/build.py` 没有把 `docs/diagrams/` 复制进 `docs/build/site/` → 站点上
   这 4 张图全是死链。处理：补齐这 4 张流程图（SVG），并让工程课构建复制图目录。
2. **`check_links.py` 不覆盖 `docs/build/content/`**，所以上述死链一直没被发现。

## 10. 风险与对策

| 风险 | 影响 | 对策 |
|---|---|---|
| 图表运行时与既有 SVG 门禁（F11/F12/F13）语义冲突 | 门禁误报或放水 | 运行时按需渲染 + 一次性时间轴；F17 单独定义 Three.js 侧的等价规则 |
| `file://` 下无法 `fetch` | 图表空白 | 数据以 `.js` 分发，构建期生成 |
| 无 WebGL 的读者看到旧 SVG | 图与新图表不一致 | 旧 SVG 已与正文对齐；数据表始终提供真值 |
| 44 张图工作量超出单次会话 | 进度停滞 | 分期 + 按组并行子代理；每期都有可验收出口 |
| 图表数据与 lab 漂移 | 图说谎 | 导出脚本 + F19 快照门禁 |
| headless Chrome 渲染核查在 Linux CI 不可用 | 少了目视核查手段 | Chrome 缺失时跳过并降级为人工抽查，不阻断构建（沿用 `measure_text_overflow.py` 的既有做法） |

## 11. 验收标准

1. §3 清单里的 44 张图全部以 `chart-figure` 形式出现在章节里，且每个都满足：
   - `teaching` 非空且与章节正文一致；
   - 至少一条 `annotation`；
   - `linked` 或 `timeline` 至少有一个（关联图示/动画）；
   - 数据来自 `export_chart_data.py` 的快照。
2. 5 张 3D 图用透视相机绘制且可旋转；39 张 2D 图用正交相机绘制。
3. 无 WebGL、无 JS 两种降级路径都有截图/人工验证记录。
4. `scripts/audit/check_figures.py` 全绿（新增 F16–F21）。
5. `uv run pytest -q` 全绿。
6. `docs/v1/site/` 重建后与内容源一致（`tests/test_v1_tutorial.py`）。
7. 工程课 4 张死链修复，`docs/build/site/` 能独立打开。
