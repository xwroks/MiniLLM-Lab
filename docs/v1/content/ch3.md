---
id: ch3
order: 3
number: '04'
section: 数学基础
title: 矩阵（Matrix）与线性变换：一层网络怎样算
nav_title: 矩阵与线性变换
subtitle: 用矩阵乘法理解神经网络的一层
level: 入门
path: 主线
math_level: 2
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 30
prereq:
- ch2
objectives:
- 能说出矩阵相乘后结果形状怎么变
- 会算Fully Connected Layer（如 768 → 3072）的参数量（含偏置）
- 能用一行公式说明两层线性不加激活为什么等价于一层
- 能从行列式读出线性变换对面积做了什么（放大、缩小、翻转、压扁）
objective_exercises:
- [3]
- [2]
- [3]
- [1]

labs:
- labs/02_matrix.py
commands:
- uv run python labs/02_matrix.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic3">基础卷 3：矩阵与线性变换</a>，把矩阵乘向量手算一遍再回来。</p>
        </div>

        
<div class="figure">
<svg style="max-width:1000px" viewBox="0 0 1000 340" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="矩阵乘法：2×3 权重矩阵 W 乘 3 维列向量 x，得到 2 维输出 y">
  <title>矩阵乘法：W(2×3) × x(3) = y(2)</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <text x="240" y="48" text-anchor="middle" font-size="16" font-weight="700" fill="#4338CA">权重矩阵 W（2×3）</text>
  <rect x="80" y="70" width="320" height="150" rx="8" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="175" y="110" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="245" y="110" text-anchor="middle" font-size="16" fill="#1A1F2E">0</text>
  <text x="315" y="110" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="175" y="175" text-anchor="middle" font-size="16" fill="#1A1F2E">0</text>
  <text x="245" y="175" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="315" y="175" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="145" y="245" text-anchor="middle" font-size="14" fill="#5A6172">行对应输出，列对应输入</text>
  <text x="515" y="48" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">输入 x（3）</text>
  <rect x="470" y="85" width="90" height="120" rx="8" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="515" y="125" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="515" y="160" text-anchor="middle" font-size="16" fill="#1A1F2E">2</text>
  <text x="515" y="195" text-anchor="middle" font-size="16" fill="#1A1F2E">3</text>
  <text x="515" y="245" text-anchor="middle" font-size="14" fill="#5A6172">列向量</text>
  <text x="435" y="160" text-anchor="middle" font-size="24" fill="#5A6172">×</text>
  <text x="600" y="160" text-anchor="middle" font-size="24" fill="#5A6172">=</text>
  <text x="720" y="48" text-anchor="middle" font-size="16" font-weight="700" fill="#0E7490">输出 y（2）</text>
  <rect x="660" y="105" width="120" height="80" rx="8" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <text x="720" y="140" text-anchor="middle" font-size="17" fill="#1A1F2E">4</text>
  <text x="720" y="175" text-anchor="middle" font-size="17" fill="#1A1F2E">5</text>
  <text x="720" y="245" text-anchor="middle" font-size="14" fill="#5A6172">2 维输出</text>
  <text x="500" y="292" text-anchor="middle" font-size="16" fill="#1A1F2E">y₁ = 1·1 + 0·2 + 1·3 = 4　　y₂ = 0·1 + 1·2 + 1·3 = 5</text>
  <text x="500" y="318" text-anchor="middle" font-size="14" fill="#5A6172">每个输出 = 权重矩阵的一行 × 输入列向量（加权和）</text>
</svg>
<p class="figure-caption"><strong>图 4-1</strong> 矩阵乘法：权重矩阵 W（2×3）乘输入列向量 x（3 维），得到 2 维输出 y；W 的 2 行对应 2 个输出、3 列对应 3 个输入，每个输出都是输入分量的加权和。</p>
</div>
        
### 开场问题

        
上一章我们知道了词可以用向量表示。但神经网络要做的事，是把一个向量变成另一个向量——比如把「输入词的向量」变成「下一个词的概率分布」。这个变换用什么来表示？

        
### 最小方案：每个输出 = 输入的加权和

        
假设输入是一个 3 维向量 [x1, x2, x3]，要变成一个 2 维输出 [y1, y2]。最朴素的想法：每个输出都是所有输入的加权和。

<div class="callout callout-tip">
<div class="callout-title">加权和</div>
          <p style="margin:0 0 8px">y1 = w11·x1 + w12·x2 + w13·x3</p>
          <p style="margin:0">y2 = w21·x1 + w22·x2 + w23·x3</p>
        </div>
        
这里有 6 个权重（w11, w12, w13, w21, w22, w23）。如果把它们排成一张 2 行 3 列的表格，就得到了一个**矩阵（Matrix）**。

        
### 发现不足：手写公式太麻烦

        
如果输入是 512 维，输出也是 512 维，那就要写 512 个公式，每个公式有 512 项——总共 26 万个权重。手写根本不可能。我们需要一种简洁的方式来表示这种「加权和」操作。

        
### 迭代：矩阵乘法

矩阵乘法就是「加权和」的简洁写法：形状为 (m×n) 的矩阵乘以 (n×k) 的矩阵，得到 (m×k) 的矩阵，每个元素都是「行乘列再相加」。这句话第一次读通常没感觉，因为它把三件事压进了一行——下面拆开，用一组小数字手算一遍。

先说清它解决了什么麻烦。如果输入 512 维、输出也是 512 维，就要写 512 条公式，每条 512 项，光权重就有 26 万个。矩阵做的事很朴素：把这些权重排成一张表，再规定一条统一的算法，让「算完所有加权和」变成一次表格运算。

**一句话记住它**：矩阵乘法 = 对每一行重复一次「行乘列，再相加」。

#### 手算一遍：W 的一行算出一个输出

设权重矩阵 W 是 2 行 3 列，输入 x 是 3 个数：

- W 的第 1 行：0.5、−1、2
- W 的第 2 行：1、1、−0.5
- x：2、1、4

<div class="figure">
<svg style="max-width:820px" viewBox="0 0 820 366" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="手算矩阵乘向量：W 的两行分别与 x 逐项相乘再相加，得到 y 的两个分量 8 和 1">
  <title>行乘列：W(2×3) 的每一行与 x(3) 逐项相乘再相加</title>
  <style>
    @keyframes mv-lit-w { 0% { fill: #EEF2FF; } 14% { fill: #C7D2FE; } 72% { fill: #C7D2FE; } 100% { fill: #EEF2FF; } }
    @keyframes mv-lit-x { 0% { fill: #DBEAFE; } 14% { fill: #93C5FD; } 72% { fill: #93C5FD; } 100% { fill: #DBEAFE; } }
    @keyframes mv-keep { 0% { fill: #ECFEFF; } 100% { fill: #A5F3FC; } }
    .hl-a { animation: mv-lit-w 2.4s ease-in-out 0.2s 1 both; }
    .hl-b { animation: mv-lit-w 2.4s ease-in-out 0.55s 1 both; }
    .hl-c { animation: mv-lit-w 2.4s ease-in-out 0.9s 1 both; }
    .hl-d { animation: mv-lit-w 2.4s ease-in-out 3.4s 1 both; }
    .hl-e { animation: mv-lit-w 2.4s ease-in-out 3.75s 1 both; }
    .hl-f { animation: mv-lit-w 2.4s ease-in-out 4.1s 1 both; }
    .xl-a { animation: mv-lit-x 2.4s ease-in-out 0.2s 1 both, mv-lit-x 2.4s ease-in-out 3.4s 1 forwards; }
    .xl-b { animation: mv-lit-x 2.4s ease-in-out 0.55s 1 both, mv-lit-x 2.4s ease-in-out 3.75s 1 forwards; }
    .xl-c { animation: mv-lit-x 2.4s ease-in-out 0.9s 1 both, mv-lit-x 2.4s ease-in-out 4.1s 1 forwards; }
    .keep-1 { animation: mv-keep 0.6s ease-out 2.6s 1 both; }
    .keep-2 { animation: mv-keep 0.6s ease-out 5.6s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .hl-a, .hl-b, .hl-c, .hl-d, .hl-e, .hl-f, .xl-a, .xl-b, .xl-c, .keep-1, .keep-2 { animation: none; }
    }
  </style>
  <text x="216" y="40" text-anchor="middle" font-size="16" font-weight="700" fill="#4338CA">权重矩阵 W（2×3）</text>
  <text x="466" y="40" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">输入 x（3）</text>
  <text x="680" y="40" text-anchor="middle" font-size="16" font-weight="700" fill="#0E7490">输出 y（2）</text>
  <rect class="hl-a" x="70" y="64" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-b" x="170" y="64" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-c" x="270" y="64" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-d" x="70" y="136" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-e" x="170" y="136" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-f" x="270" y="136" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="116" y="101" text-anchor="middle" font-size="17" fill="#1A1F2E">0.5</text>
  <text x="216" y="101" text-anchor="middle" font-size="17" fill="#1A1F2E">−1</text>
  <text x="316" y="101" text-anchor="middle" font-size="17" fill="#1A1F2E">2</text>
  <text x="116" y="173" text-anchor="middle" font-size="17" fill="#1A1F2E">1</text>
  <text x="216" y="173" text-anchor="middle" font-size="17" fill="#1A1F2E">1</text>
  <text x="316" y="173" text-anchor="middle" font-size="17" fill="#1A1F2E">−0.5</text>
  <rect class="xl-a" x="430" y="64" width="72" height="48" rx="6" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <rect class="xl-b" x="430" y="120" width="72" height="48" rx="6" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <rect class="xl-c" x="430" y="176" width="72" height="48" rx="6" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="466" y="94" text-anchor="middle" font-size="17" fill="#1A1F2E">2</text>
  <text x="466" y="150" text-anchor="middle" font-size="17" fill="#1A1F2E">1</text>
  <text x="466" y="206" text-anchor="middle" font-size="17" fill="#1A1F2E">4</text>
  <text x="398" y="148" text-anchor="middle" font-size="24" fill="#5A6172">×</text>
  <text x="568" y="148" text-anchor="middle" font-size="24" fill="#5A6172">=</text>
  <rect class="keep-1" x="634" y="64" width="92" height="64" rx="6" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <rect class="keep-2" x="634" y="136" width="92" height="64" rx="6" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <text x="680" y="102" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">8</text>
  <text x="680" y="174" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">1</text>
  <text x="62" y="101" text-anchor="end" font-size="14" fill="#5A6172">第 1 行</text>
  <text x="62" y="173" text-anchor="end" font-size="14" fill="#5A6172">第 2 行</text>
  <text x="736" y="101" font-size="15" fill="#0E7490">→ y₁</text>
  <text x="736" y="173" font-size="15" fill="#0E7490">→ y₂</text>
  <text x="70" y="266" font-size="16" fill="#1A1F2E">y₁ = 0.5×2 + (−1)×1 + 2×4 = 1 − 1 + 8 = 8</text>
  <text x="70" y="302" font-size="16" fill="#1A1F2E">y₂ = 1×2 + 1×1 + (−0.5)×4 = 2 + 1 − 2 = 1</text>
  <text x="70" y="344" font-size="14" fill="#5A6172">高亮依次扫过「W 的一行」与「x 的一列」：配对相乘，再把三个乘积加起来，就得到一个输出分量。</text>
</svg>
<p class="figure-caption"><strong>图 4-2</strong> 行乘列的一次完整演示：W 的 2 行分别与 x 逐项相乘再求和，得到 y 的 2 个分量；行数决定输出维度，列数必须等于输入长度，否则乘不了。</p>
</div>

算 y 的第 1 个分量，只做三件事：取 W 的第 1 行、与 x 逐个相乘、把三个乘积加起来。

1. 对齐相乘：0.5×2 = 1，(−1)×1 = −1，2×4 = 8
2. 三项相加：1 + (−1) + 8 = 8，这就是 y₁
3. 换第 2 行重复一遍：1×2 + 1×1 + (−0.5)×4 = 2 + 1 − 2 = 1，这就是 y₂

所以 y = [8, 1]。这三步里有三个容易忽略的细节：

- **W 有几行，就重复几次**：2 行算 2 次，输出自然是 2 维。
- **每次都要用完整的 x**：只换 W 的行，x 不动。
- **负权重是减法**：−1 与 2 的乘积就是 −2，别把符号丢掉。

#### 形状为什么必须对得上

矩阵乘法只有一条硬规则：**左边矩阵的列数必须等于右边矩阵的行数**。满足时，结果形状取两边的「外数」：

| 量 | 形状 | 含义 |
| --- | --- | --- |
| W | 2×3 | 2 个输出，每个输出由 3 个权重决定 |
| x | 3（列向量记作 3×1） | 3 个输入分量 |
| W @ x | 2（即 2×1） | 2 个输出分量 |

可以记成「消掉中间那个数」：(m×n) 乘 (n×k) 得 (m×k)。中间的 n 被消掉，前提是两边的 n 一样大。上面是 (2×3) 乘 (3×1)，中间的 3 相同，所以结果是 (2×1)。

放到真实规模：768 维输入接到 3072 维隐藏层，就是 (3072×768) 乘 (768)，中间的 768 对上了，输出 3072 维。这一层的权重参数是 3072×768 ≈ 236 万个。

<div class="callout callout-warning">
<div class="callout-title">三种最常见的「乘不了」</div>
          <p style="margin:0 0 8px">① (2×3) 乘 (2×3)：左边列数 3、右边行数 2，对不上，乘不了。</p>
          <p style="margin:0 0 8px">② 把 x 记成行向量 (1×3) 再写 W @ x：左边 3 列、右边 1 行，仍然对不上；要么把 x 摆成列向量，要么改写成 x @ W.T。</p>
          <p style="margin:0">③ 结果写成 (3×2)：形状是算出来的，不是写出来的——(2×3) 乘 (3×1) 只能得 (2×1)，写成 (3×2) 说明式子已经变成了 W.T @ x。</p>
        </div>

#### 两种读法，同一个结果

同一个乘法，有两种看它的角度，都能对上上面的数字：

- **行读法**（手算用）：第 i 个输出 = W 第 i 行与 x 的点积。一个输出只由一行决定，所以「行数 = 输出维度」。
- **列读法**（理解影响用）：y = x₁·(W 第 1 列) + x₂·(W 第 2 列) + x₃·(W 第 3 列)。输出的每一维，都是 W 各列按输入大小混合出来的。

用上面的数字验证列读法：2×(0.5, 1) + 1×(−1, 1) + 4×(2, −0.5) = (1, 2) + (−1, 1) + (8, −2) = (8, 1)，与行读法算出的一样。行读法适合手算一个分量，列读法适合回答「某个输入变大，整个输出会往哪走」。

#### 回到神经网络：y = W @ x + b

一层全连接就是把上面这套动作固定下来：x 是输入向量，W 是权重矩阵，b 是偏置向量，@ 表示矩阵乘法。以 3 维输入、2 维输出为例，形状一路追踪下来：

| 步骤 | 形状 | 说明 |
| --- | --- | --- |
| x | (3,) | 输入向量，长度必须等于 W 的列数 |
| W @ x | (2,) | 每个分量由 W 的一行算出 |
| + b | (2,) | b 与结果同形状，逐元素相加 |

PyTorch 的 `nn.Linear(in, out)` 把权重存成 `(out, in)`——行对应输出、列对应输入，与手算时「一行算一个输出」完全一致。所以 `nn.Linear(3, 2).weight.shape` 是 `(2, 3)`，`bias` 的形状是 `(2,)`。

批量输入时 x 的形状是 `(batch, in)`，同一个计算写成 `y = x @ W.T + b`：矩阵乘法要求「左边的列数 = 右边的行数」，x 是 (batch, in)，只有把 W 转成 (in, out) 才对得上，结果是 (batch, out)。转置不改变算的东西，只是把「行 = 输出」的存法翻成「列 = 输出」的排法，这样每一条样本都能一次算完。

偏置要说清：只有 `bias=False` 时 `W @ x` 才是严格线性变换（输入全 0，输出也全 0，原点不动）；默认带 b 是仿射变换，只是习惯上仍叫线性层。参数量也因此是 in×out（权重）加上 out（偏置）。

#### 三秒检查法

拿到任何一次矩阵乘法，按顺序问三句就不会错：

1. 中间对得上吗：左边列数 = 右边行数？
2. 外面是几：结果是 (左行数 × 右列数)？
3. 谁决定谁：W @ x 时，W 的第 i 行只决定 y 的第 i 个分量。

### 矩阵乘法到底在做什么：线性变换

到这里，矩阵乘法还只是「怎么算」。这一节回答「它到底在做什么」：把矩阵看成一个动作，它同时作用在整个平面上——不是搬走一个点，而是把整张网格连同上面的图形一起搬走。

#### 一个数字记住它：行列式 = 面积倍数

先把输入也设成 2 维，矩阵就是 2×2，平面上的变化才画得出来。[[2,0],[0,3]] 的含义很直白：横向拉 2 倍、纵向拉 3 倍。单位方格（边长 1、面积 1）被拉成 2×3 的矩形，面积变成 6。下面的图会先画出单位方格，再把变换后的矩形叠上去；形状是分步画出来的，点「重播」可以再看一遍，点空心圆点能看注解。

<figure class="chart-figure" data-chart="matrix-transform" data-fallback="../diagrams/matrix-transform.svg">
  <div class="chart-stage" role="img" aria-label="矩阵作为线性变换"></div>
  <noscript><img src="../diagrams/matrix-transform.svg" alt="矩阵作为线性变换"></noscript>
  <figcaption>图 4-3　矩阵乘法就是线性变换：单位方格被缩放矩阵拉成 2×3 的矩形，行列式 6 就是面积放大倍数。</figcaption>
</figure>

行列式 det = 2×3 = 6，正好等于面积放大倍数。三个推论要记住：面积看 |det|——大于 1 放大，小于 1 缩小；方向看符号——det 小于 0 表示翻转（像照镜子，方向反了）；det 等于 0 表示平面被压成一条线甚至一个点——信息丢了，变换不可逆。

#### 三种基本动作，拼出所有线性变换

2×2 矩阵看起来花样很多，但基本动作只有三种：

- **缩放** [[2,0],[0,3]]：两个方向各按倍数拉；倍数取负就是翻转。面积变，两个方向倍数不同时长宽比也变。
- **剪切** [[1,k],[0,1]]：把上面推斜。面积不变，长度和角度变。
- **旋转** [[cosθ,−sinθ],[sinθ,cosθ]]：只转方向。长度、面积、夹角都不变。

<figure class="chart-figure" data-chart="linear-transform-zoo" data-fallback="../diagrams/linear-transform-zoo.svg">
  <div class="chart-stage" role="img" aria-label="线性变换的三种基本形状：缩放（面积变）、剪切（面积不变）、旋转（保长度）"></div>
  <noscript><img src="../diagrams/linear-transform-zoo.svg" alt="线性变换的三种基本形状：缩放（面积变）、剪切（面积不变）、旋转（保长度）"></noscript>
  <figcaption>图 4-4　三种线性变换：缩放把面积放大 6 倍，剪切面积仍是 1，旋转只改方向不改形状。</figcaption>
</figure>

图里的圆点标出每个形状的顶点；几个形状共用同一个顶点（例如原点）时，圆点按形状颜色分成几瓣，表示它们都经过该点，不会被最后画的形状盖住。

三者的共同点是：直线变换后还是直线，平行的仍然平行、等距的仍然等距。任何 2×2 矩阵都能拆成「旋转—缩放—旋转」三步（奇异值分解，带翻转时把其中一步换成翻转），剪切本身也能由旋转和缩放拼出来；所以「矩阵能干什么」的答案，就是「缩放、剪切、旋转，以及它们的叠加」。

上一张图里三个动作的行列式都是正的。把缩放的一个倍数取负，例如 M = [[−1,0],[0,1]]，方格就会沿 y 轴镜像：面积仍是 1，四个顶点的绕行方向却从逆时针变成顺时针。这就是 det 小于 0 的「翻转」。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 440" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="翻转：矩阵 M 等于 [[-1,0],[0,1]] 把单位方格沿 y 轴镜像，面积仍是 1，但绕行方向从逆时针变成顺时针">
  <title>翻转：面积不变，方向反了（det = −1）</title>
  <style>
    @keyframes flip-g { from { fill: #A7F3D0; } to { fill: #059669; } }
    @keyframes flip-r { from { fill: #FECACA; } to { fill: #DC2626; } }
    .fg1 { fill: #059669; animation: flip-g 0.45s ease-out 0.2s 1 both; }
    .fg2 { fill: #059669; animation: flip-g 0.45s ease-out 0.7s 1 both; }
    .fg3 { fill: #059669; animation: flip-g 0.45s ease-out 1.2s 1 both; }
    .fg4 { fill: #059669; animation: flip-g 0.45s ease-out 1.7s 1 both; }
    .fr1 { fill: #DC2626; animation: flip-r 0.45s ease-out 2.6s 1 both; }
    .fr2 { fill: #DC2626; animation: flip-r 0.45s ease-out 3.1s 1 both; }
    .fr3 { fill: #DC2626; animation: flip-r 0.45s ease-out 3.6s 1 both; }
    .fr4 { fill: #DC2626; animation: flip-r 0.45s ease-out 4.1s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .fg1, .fg2, .fg3, .fg4, .fr1, .fr2, .fr3, .fr4 { animation: none; }
    }
  </style>
  <text x="450" y="34" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">翻转：面积一样，绕行方向反了</text>
  <text x="450" y="60" text-anchor="middle" font-size="14" fill="#5A6172">M = [[−1,0],[0,1]]：每个点的 x 变成相反数，图形沿 y 轴镜像</text>
  <text x="300" y="98" text-anchor="middle" font-size="15" font-weight="700" fill="#059669">变换前：逆时针（det = +1）</text>
  <text x="570" y="98" text-anchor="middle" font-size="15" font-weight="700" fill="#DC2626">M 作用后：顺时针（det = −1）</text>
  <line x1="190" y1="340" x2="392" y2="340" stroke="#94A3B8" stroke-width="1.2"/>
  <polygon points="392,335 402,340 392,345" fill="#94A3B8"/>
  <line x1="250" y1="390" x2="250" y2="206" stroke="#94A3B8" stroke-width="1.2"/>
  <polygon points="245,206 250,196 255,206" fill="#94A3B8"/>
  <line x1="490" y1="340" x2="700" y2="340" stroke="#94A3B8" stroke-width="1.2"/>
  <polygon points="700,335 710,340 700,345" fill="#94A3B8"/>
  <line x1="620" y1="390" x2="620" y2="206" stroke="#94A3B8" stroke-width="1.2" stroke-dasharray="5 5"/>
  <polygon points="615,206 620,196 625,206" fill="#94A3B8"/>
  <text x="408" y="344" font-size="14" fill="#5A6172">x</text>
  <text x="258" y="202" font-size="14" fill="#5A6172">y</text>
  <text x="716" y="344" font-size="14" fill="#5A6172">x</text>
  <text x="606" y="202" font-size="14" fill="#5A6172">y</text>
  <text x="630" y="222" font-size="13" fill="#64748B">镜像轴</text>
  <polygon points="250,340 350,340 350,240 250,240" fill="#ECFDF5" stroke="#059669" stroke-width="2"/>
  <polygon points="620,340 520,340 520,240 620,240" fill="#FEF2F2" stroke="#DC2626" stroke-width="2"/>
  <text x="300" y="298" text-anchor="middle" font-size="15" fill="#065F46">面积 1</text>
  <text x="570" y="298" text-anchor="middle" font-size="15" fill="#991B1B">面积 1</text>
  <polygon class="fg1" points="294,334 306,340 294,346"/>
  <polygon class="fg2" points="344,296 350,284 356,296"/>
  <polygon class="fg3" points="306,234 294,240 306,246"/>
  <polygon class="fg4" points="244,284 250,296 256,284"/>
  <polygon class="fr1" points="576,334 564,340 576,346"/>
  <polygon class="fr2" points="514,296 520,284 526,296"/>
  <polygon class="fr3" points="564,234 576,240 564,246"/>
  <polygon class="fr4" points="614,284 620,296 626,284"/>
  <text x="300" y="392" text-anchor="middle" font-size="13" fill="#5A6172">按「底 → 右 → 上 → 左」绕一圈</text>
  <text x="570" y="392" text-anchor="middle" font-size="13" fill="#5A6172">按「底 → 左 → 上 → 右」绕一圈</text>
  <text x="450" y="424" text-anchor="middle" font-size="15" fill="#1A1F2E">det = (−1)×1 − 0×0 = −1：|det| 决定面积，符号决定方向</text>
</svg>
<p class="figure-caption"><strong>图 4-5</strong> 翻转：M = [[−1,0],[0,1]] 把方格沿 y 轴镜像。面积仍是 1（|det| = 1），但绕行方向从逆时针变成顺时针——det 的符号记的就是这个方向。</p>
</div>

翻转同样是线性变换：原点不动、直线还是直线、等距仍然等距，只是整个平面被翻了个面。所以「缩放（含负倍数）、剪切、旋转」已经覆盖所有 2×2 矩阵。

#### 为什么叫「线性」：加法顺序可以换

定义只有两条：可加性 f(x+y)=f(x)+f(y)，齐次性 f(ax)=a·f(x)。说白了：先把两个向量加起来再变换，和先分别变换再相加，结果必须一样；把向量拉长 3 倍再变换，和变换后再拉长 3 倍，也必须一样。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 470" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="可加性示意：剪切矩阵 M 把 a 与 b 分别变换后再相加，正好落在 a+b 变换后的位置">
  <title>可加性：M(a+b) = Ma + Mb</title>
  <style>
    @keyframes lx-green { from { stroke: #6EE7B7; } to { stroke: #059669; } }
    @keyframes lx-blue { from { stroke: #93C5FD; } to { stroke: #2563EB; } }
    @keyframes lx-purple { from { stroke: #C4B5FD; } to { stroke: #7C3AED; } }
    @keyframes lxf-green { from { fill: #6EE7B7; } to { fill: #059669; } }
    @keyframes lxf-blue { from { fill: #93C5FD; } to { fill: #2563EB; } }
    @keyframes lxf-purple { from { fill: #C4B5FD; } to { fill: #7C3AED; } }
    .lx-a { animation: lx-green 0.5s ease-out 0.3s 1 both; }
    .lx-ah { animation: lxf-green 0.5s ease-out 0.3s 1 both; }
    .lx-b { animation: lx-blue 0.5s ease-out 1.1s 1 both; }
    .lx-bh { animation: lxf-blue 0.5s ease-out 1.1s 1 both; }
    .lx-c { animation: lx-purple 0.5s ease-out 1.9s 1 both; }
    .lx-ch { animation: lxf-purple 0.5s ease-out 1.9s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .lx-a, .lx-ah, .lx-b, .lx-bh, .lx-c, .lx-ch { animation: none; }
    }
  </style>
  <defs>
    <marker id="lx-axis" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#94A3B8"/></marker>
  </defs>
  <text x="450" y="36" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">为什么叫线性：先加再变换 = 先变换再加</text>
  <text x="450" y="62" text-anchor="middle" font-size="14" fill="#5A6172">取剪切矩阵 M = [[1,1],[0,1]]，a = (1,0)，b = (0,1)，则 a+b = (1,1)</text>
  <text x="290" y="152" text-anchor="middle" font-size="15" font-weight="700" fill="#4338CA">变换前</text>
  <text x="690" y="152" text-anchor="middle" font-size="15" font-weight="700" fill="#0E7490">变换后：M 作用在同一个平面上</text>
  <g stroke="#E5E7EB" stroke-width="1">
    <line x1="130" y1="210" x2="130" y2="440"/>
    <line x1="200" y1="210" x2="200" y2="440"/>
    <line x1="270" y1="210" x2="270" y2="440"/>
    <line x1="340" y1="210" x2="340" y2="440"/>
    <line x1="410" y1="210" x2="410" y2="440"/>
    <line x1="130" y1="230" x2="410" y2="230"/>
    <line x1="130" y1="300" x2="410" y2="300"/>
    <line x1="130" y1="370" x2="410" y2="370"/>
    <line x1="130" y1="440" x2="410" y2="440"/>
    <line x1="530" y1="210" x2="530" y2="440"/>
    <line x1="600" y1="210" x2="600" y2="440"/>
    <line x1="670" y1="210" x2="670" y2="440"/>
    <line x1="740" y1="210" x2="740" y2="440"/>
    <line x1="810" y1="210" x2="810" y2="440"/>
    <line x1="530" y1="230" x2="810" y2="230"/>
    <line x1="530" y1="300" x2="810" y2="300"/>
    <line x1="530" y1="370" x2="810" y2="370"/>
    <line x1="530" y1="440" x2="810" y2="440"/>
  </g>
  <line x1="130" y1="370" x2="430" y2="370" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="200" y1="440" x2="200" y2="200" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="530" y1="370" x2="830" y2="370" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="600" y1="440" x2="600" y2="200" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="270" y1="370" x2="270" y2="300" stroke="#93C5FD" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="200" y1="300" x2="270" y2="300" stroke="#6EE7B7" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="670" y1="370" x2="740" y2="300" stroke="#93C5FD" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="670" y1="300" x2="740" y2="300" stroke="#6EE7B7" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="200" y1="370" x2="268" y2="370" stroke="#059669" stroke-width="2.5"/>
  <polygon points="270,370 260,365.5 260,374.5" fill="#059669"/>
  <line x1="200" y1="370" x2="200" y2="302" stroke="#2563EB" stroke-width="2.5"/>
  <polygon points="200,300 195.5,310 204.5,310" fill="#2563EB"/>
  <line x1="200" y1="370" x2="268" y2="302" stroke="#7C3AED" stroke-width="3"/>
  <polygon points="270,300 266.2,310.2 259.8,303.8" fill="#7C3AED"/>
  <line class="lx-a" x1="600" y1="370" x2="668" y2="370" stroke="#059669" stroke-width="2.5"/>
  <polygon class="lx-ah" points="670,370 660,365.5 660,374.5" fill="#059669"/>
  <line class="lx-b" x1="600" y1="370" x2="668" y2="302" stroke="#2563EB" stroke-width="2.5"/>
  <polygon class="lx-bh" points="670,300 666.2,310.2 659.8,303.8" fill="#2563EB"/>
  <line class="lx-c" x1="600" y1="370" x2="737" y2="301.5" stroke="#7C3AED" stroke-width="3"/>
  <polygon class="lx-ch" points="740,300 733.1,308.5 729.1,300.5" fill="#7C3AED"/>
  <text x="276" y="362" font-size="14" fill="#059669">a</text>
  <text x="192" y="306" text-anchor="end" font-size="14" fill="#2563EB">b</text>
  <text x="278" y="292" font-size="14" fill="#7C3AED">a+b</text>
  <text x="676" y="362" font-size="14" fill="#059669">Ma</text>
  <text x="676" y="292" font-size="14" fill="#2563EB">Mb</text>
  <text x="748" y="292" font-size="14" fill="#7C3AED">M(a+b)</text>
  <text x="450" y="458" text-anchor="middle" font-size="15" fill="#1A1F2E">两条边的和落在同一个点上：Ma + Mb = (1,0) + (1,1) = (2,1) = M(a+b)</text>
</svg>
<p class="figure-caption"><strong>图 4-6</strong> 可加性演示：右侧依次点亮 Ma、Mb 与 M(a+b)，蓝色与绿色的终点相加，正好落在紫色箭头的终点——先加后变换与先变换后相加是同一个点。</p>
</div>

用图里的数字验证。取 M = [[1,1],[0,1]]（剪切），a = (1,0)，b = (0,1)：a+b = (1,1)；Ma = (1,0)，Mb = (1,1)，M(a+b) = (2,1)，而 Ma+Mb = (1,0)+(1,1) = (2,1)，两边相等。

图里只演示了可加性；齐次性同理——把 a 拉长 3 倍，Ma 也正好长 3 倍、方向不变，不需要另画一张。

几何上有三个直观表现：原点不动（f(0)=0）；直线变换后还是直线（不会弯）；等距的点变换后仍然等距（中点还是中点）。后两条对带偏置的仿射变换同样成立，所以它们只是「看起来像线性」；真正的分界是原点动没动，判据仍是可加性与齐次性。

偏置一加，原点就被挪走了：f(0)=b≠0，可加性立刻失效。所以 `W @ x + b` 是仿射变换，严格线性只属于 `W @ x`。

#### 叠两层，还是一个矩阵

一层是 W₁x，两层就是 W₂(W₁x) = (W₂W₁)x（偏置先放一边，它只额外贡献一个平移）。括号可以挪，因为矩阵乘法满足结合律：两个线性变换的复合，仍然是一个矩阵。下面的图里先剪切再缩放，效果与复合矩阵 [[2,2],[0,3]] 一步到位完全一致。

<figure class="chart-figure" data-chart="two-linear-layers" data-fallback="../diagrams/two-linear-layers.svg">
  <div class="chart-stage" role="img" aria-label="两个连续线性层复合后仍等价于单个线性层，除非中间加非线性"></div>
  <noscript><img src="../diagrams/two-linear-layers.svg" alt="两个连续线性层复合后仍等价于单个线性层，除非中间加非线性"></noscript>
  <figcaption>图 4-7　先剪切再缩放，结果与复合矩阵 [[2,2],[0,3]] 一步得到的一致——不加非线性，叠多少层都只是一个矩阵。</figcaption>
</figure>

这正是深度必须靠非线性撑起来的原因：只堆线性层，参数量涨了、表达能力没涨，整个网络仍然等价于一个矩阵。中间插入Activation Function（<a href="ch7.html">第 8 章 Activation Function</a>），才能把一条直线折成任意曲线。

## 本章知识卡

### 卡 1：矩阵为什么是“变换说明书”

- **问题**：矩阵为什么是“变换说明书”？
- **30 秒直觉**：把矩阵当成一台机器：丢进一个点，吐出一个新位置。
- **看图**：图 4-1。先找输入、输出和结论，再读图注。
- **手算/演示**：用 [[2,1],[0,1]] 乘 (1,0)，看 (1,0) 被搬到 (2,0)。
- **一句话定义**：矩阵按固定规则把输入向量线性地搬到输出空间。
- **常见误会**：批量计算时把 `x @ W.T + b` 写成 `x @ W + b`。
- **检查题**：能给 `(2×3)` 和 `(3×4)` 的矩阵相乘，并说出结果形状。

### 卡 2：行列式为什么等于面积缩放

- **问题**：行列式为什么等于面积缩放？
- **30 秒直觉**：单位正方形被拉成平行四边形，面积变几倍，行列式就是几。
- **看图**：图 4-2。先找输入、输出和结论，再读图注。
- **手算/演示**：算 [[2,1],[0,1]] 的行列式 2×1−1×0=2，面积从 1 变 2。
- **一句话定义**：二阶行列式是变换对面积的Scale，为 0 表示平面被压扁。
- **常见误会**：忘记偏置。
- **检查题**：能算出 `nn.Linear(768, 3072)` 的参数量（含偏置）。

### 卡 3：复合变换为什么不能换顺序

- **问题**：复合变换为什么不能换顺序？
- **30 秒直觉**：先穿袜子再穿鞋，和先穿鞋再穿袜子，结果完全不同。
- **看图**：图 4-3。先找输入、输出和结论，再读图注。
- **手算/演示**：先旋转 90° 再横向拉伸，和反过来做，各画一个点对比。
- **一句话定义**：矩阵乘法对应变换依次作用，一般 AB≠BA，顺序改变结果。
- **常见误会**：以为多叠几层线性层会更强。
- **检查题**：能写出 `nn.Linear(in, out)` 的 `weight` 形状，并说清单样本 `W @ x + b` 与批量 `x @ W.T + b` 的对应关系。

## 本章术语卡

- **Matrix**：按行列排布的数字表，也可以看作一次线性变换。 作用：批量完成投影、缩放、旋转和特征混合。 [词典](../site/glossary.html#term-matrix)
- **Linear Transformation**：保持加法与数乘运算的坐标变换，可用矩阵表示。 作用：为旋转、缩放、投影和线性层提供统一语言。 [词典](../site/glossary.html#term-linear-transformation)
- **Vector**：按顺序排列的一串数字，可以表示方向、位置或特征。 作用：把对象变成可计算、可比较的坐标。 [词典](../site/glossary.html#term-vector)
- **Fully Connected Layer**：每个输入特征都与每个输出特征相连的线性层，计算形式为 y = Wx + b。 作用：完成特征混合、升维或降维，是神经网络的基本线性部件。 [词典](../site/glossary.html#term-fully-connected-layer)
- **Gradient**：函数对所有参数偏导数组成的向量，指向上升最快的方向。 作用：告诉训练过程每个参数应该往哪个方向调、调多少。 [词典](../site/glossary.html#term-gradient)

## 总结

        
从「怎么把一个向量变成另一个向量」出发，我们发现加权和是最自然的方案，但权重太多写不下，于是发明了矩阵——把权重排成表格，用矩阵乘法一次性完成所有加权和。矩阵乘法就是线性变换：行列式告诉你它把面积放大了几倍，可加性与齐次性说明「先加后变换」与「先变换后加」等价。加上偏置后成为仿射变换，这是神经网络每一层的基本操作。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：手算矩阵乘法
          </div>
```text
uv run python labs/02_matrix.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">手算矩阵乘法，理解缩放和旋转变换，看到神经网络中的矩阵乘法。</p>
        </div>
        
        
### 代码精读：02_matrix.py 核心

```python
# 1) 线性变换：缩放矩阵作用在平面上的点
point = torch.tensor([1.0, 1.0])
scale = torch.tensor([[2.0, 0.0], [0.0, 3.0]])  # x 放大 2 倍，y 放大 3 倍
scaled = scale @ point  # → tensor([2., 3.])

# 2) 神经网络的一层：1×4 输入 → 1×3 输出（nn.Linear(4, 3)）
x = torch.randn(1, 4)  # 1 个样本，4 个特征（in=4）
linear = torch.nn.Linear(4, 3)  # out=3：weight 形状 (3, 4)，bias 形状 (3,)
y = linear(x)  # → 1×3
y_manual = x @ linear.weight.T + linear.bias  # 批量写法，等价于 linear(x)
```

`@` 是矩阵乘法的简写。缩放矩阵 `[[2,0],[0,3]]` 把点 `[1,1]` 变成 `[2,3]`；神经网络每一层是 `激活(x @ W.T + b)`，其中 `W` 按 `(out, in)` 存储。单个样本用列向量写就是 `W @ x + b`，两种写法描述的是同一组加权和。

<div class="code-ref">对应代码：labs/02_matrix.py</div>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/02_matrix.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">观察缩放矩阵和旋转矩阵如何作用于同一个点，以及 1×4 输入怎样经过 4×3 权重变成 1×3 输出。</p>
        </div>

## 常见错误

- **批量计算时把 `x @ W.T + b` 写成 `x @ W + b`**。`nn.Linear` 的 `weight` 形状是 `(out, in)`，批量输入是 `(batch, in)`，必须转置后再乘；只有 `in == out` 时错误写法才会碰巧不报错。
- **忘记偏置**。`nn.Linear(in, out)` 的 `weight` 是 `(out, in)`，参数总量 = `in×out + out`（含 bias）；少算 bias 会让显存估算和参数量对比都偏小。
- **以为多叠几层线性层会更强**。没有非线性时，`W₂(W₁x+b₁)+b₂` 仍是一个仿射变换，深度完全被浪费。
- **把带偏置的仿射变换说成严格线性变换**。`W @ x` 保持原点不动，`W @ x + b` 会平移原点；讨论「多层叠加等价于一层」时结论不变，但术语要分清。
- **把矩阵乘法当成可交换**。`AB` 和 `BA` 通常不相等，甚至只有一边能相乘。
- **用元素个数代替形状检查**。两个矩阵元素总数相同也可能无法相乘，先看 `(m×n)×(n×k)` 的中间维度是否相等。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能给 `(2×3)` 和 `(3×4)` 的矩阵相乘，并说出结果形状；
- [ ] 能算出 `nn.Linear(768, 3072)` 的参数量（含偏置）；
- [ ] 能写出 `nn.Linear(in, out)` 的 `weight` 形状，并说清单样本 `W @ x + b` 与批量 `x @ W.T + b` 的对应关系；
- [ ] 能用 |det| 说出面积倍数、用 det 的符号判断是否翻转；
- [ ] 能说出线性变换的两条性质（可加、齐次），并解释 `W @ x + b` 为什么不是严格线性；
- [ ] 能用一行公式说明「两层线性 + 无激活」为什么等价于一层；
- [ ] 能跑通 `labs/02_matrix.py`，并把输出和手算的加权和对上。

<div class="think-box exercise-box" id="exercises-ch3">
<div class="think-box-title">练习</div>
          <ol>
            <li>矩阵 [[2,0],[0,0.5]] 对单位正方形做了什么？它的行列式是多少？（提示：与正文的缩放矩阵 [[2,0],[0,3]] 对比，面积倍数怎么变）</li>
            <li>nn.Linear(768, 3072) 有多少参数？</li>
            <li>`nn.Linear(4, 3)` 接收形状 `[B, 4]` 的输入，输出什么形状？把不带激活的 `nn.Linear(4, 3)` 与 `nn.Linear(3, 2)` 串起来，为什么等价于一个 `nn.Linear(4, 2)`？复合权重的形状是什么？</li>
          <li>取 M = [[1,1],[0,1]]，a = (1,0)，b = (0,1)。先算 M(a+b)，再算 Ma + Mb，验证可加性；然后把 M 换成带偏置的 f(x) = Mx + (1,1)，说明可加性为什么失效。</li>
          <li>运行 `labs/02_matrix.py`，把缩放矩阵从「x 放大 2 倍、y 放大 3 倍」改成两个方向都放大 3 倍，记录变换结果和面积倍数，并解释行列式为什么能表示面积缩放。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>把横向拉长 2 倍、纵向压扁一半；行列式 = 2×0.5 = 1，所以面积不变。</li>
              <li>参数量 = 768×3072 + 3072 = 2,362,368（权重加偏置）。</li>
              <li>输出形状 `[B, 3]`。第一层 `y = W₁x + b₁`，第二层 `z = W₂y + b₂ = (W₂W₁)x + (W₂b₁ + b₂)`，仍是仿射变换，等价于一个 4→2 的线性层；复合权重 `W₂W₁` 的形状是 `(2, 4)`。</li>
              <li>a+b = (1,1)，M(a+b) = (2,1)；Ma = (1,0)，Mb = (1,1)，Ma+Mb = (2,1)，两者相等。带偏置时 f(a) = (2,1)、f(b) = (2,2)，相加得 (4,3)；而 f(a+b) = (3,2)，正好差一个 (1,1)——偏置被加了两次，可加性失效。</li>
              <li>行列式从 2×3=6 变成 3×3=9，面积放大倍数同步变化；行列式等于各方向Scale的乘积，所以能表示线性变换对面积的整体缩放。行列式为 0 时空间被压扁，变换不可逆。</li></ol>
          </details>
        </div>
