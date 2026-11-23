---
id: ch3
order: 3
number: '03'
section: 数学基础
title: 矩阵与线性变换
subtitle: 一层网络怎样变换一组数字
level: 入门
archetype: concept
duration: 25
prereq:
- ch2
objectives:
- 能说出矩阵相乘后结果形状怎么变
- 会算全连接层（如 768 → 3072）的参数量（含偏置）
- 能用一行公式说明两层线性不加激活为什么等价于一层
labs:
- labs/02_matrix.py
commands:
- uv run python labs/02_matrix.py
format: markdown
---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic3">基础卷 B3：矩阵与线性变换</a>，把矩阵乘向量手算一遍再回来。</p>
        </div>

        
<div class="figure">
<svg style="max-width:798px" viewBox="74 0 591 200" role="img" aria-label="概率分布：各词被预测的概率之和为 1，温度参数改变分布形状" xmlns="http://www.w3.org/2000/svg"><style>
  <title>概率分布示意</title>
@media (prefers-reduced-motion: reduce){svg *{animation:none !important;opacity:1 !important;transform:none !important;}}
</style>
            <text x="130" y="30" text-anchor="middle" fill="#1D4ED8" font-size="13" font-weight="bold">输入向量</text>
            <rect x="90" y="45" width="80" height="120" rx="4" fill="#EEF2FF" stroke="#3b82f6" stroke-width="1.5" class="stageIn" style=";animation-delay:0.00s"/>
            <text x="130" y="75" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace">[0.2,</text>
            <text x="130" y="100" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.5,</text>
            <text x="130" y="125" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.8]</text>
            <text x="130" y="155" text-anchor="middle" fill="#5A6172" font-size="10">3维</text>
            <text x="200" y="110" text-anchor="middle" fill="#5A6172" font-size="20">×</text>
            <text x="285" y="30" text-anchor="middle" fill="#B45309" font-size="13" font-weight="bold">权重矩阵 W</text>
            <rect x="230" y="45" width="110" height="120" rx="4" fill="#EEF2FF" stroke="#6366F1" stroke-width="1.5" class="stageIn" style="animation-delay:0.18s"/>
            <text x="285" y="75" text-anchor="middle" fill="#4338CA" font-size="12" font-family="Consolas, 'Courier New', monospace">w11 w12 w13</text>
            <text x="285" y="100" text-anchor="middle" fill="#4338CA" font-size="12" font-family="Consolas, 'Courier New', monospace">w21 w22 w23</text>
            <text x="285" y="125" text-anchor="middle" fill="#4338CA" font-size="12" font-family="Consolas, 'Courier New', monospace">w31 w32 w33</text>
            <text x="285" y="155" text-anchor="middle" fill="#5A6172" font-size="10">3×3 参数</text>
            <text x="370" y="110" text-anchor="middle" fill="#5A6172" font-size="20">=</text>
            <text x="440" y="30" text-anchor="middle" fill="#0E7490" font-size="13" font-weight="bold">输出向量</text>
            <rect x="400" y="45" width="80" height="120" rx="4" fill="#ECFEFF" stroke="#06b6d4" stroke-width="1.5" class="stageIn" style="animation-delay:0.36s"/>
            <text x="440" y="75" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace">[0.4,</text>
            <text x="440" y="100" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.1,</text>
            <text x="440" y="125" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.6]</text>
            <text x="440" y="155" text-anchor="middle" fill="#5A6172" font-size="10">3维</text>
            <text x="510" y="114" text-anchor="start" fill="#5A6172" font-size="12">每个输出 = 输入的加权和</text>
          </svg>
          <p class="figure-caption"><strong>图 3-1</strong> 矩阵乘法：输入向量 × 权重矩阵 = 输出向量，每个输出都是输入的加权和</p>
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

        
矩阵乘法就是「加权和」的简洁写法。形状为 (m×n) 的矩阵乘以 (n×k) 的矩阵，得到 (m×k) 的矩阵。每个元素是「行乘列再相加」。

<div class="callout callout-tip">
<div class="callout-title">矩阵乘法的形状规则</div>
          <p style="margin:0 0 8px">(m×n) × (n×k) = (m×k)</p>
          <p style="margin:0">第一个矩阵的列数必须等于第二个矩阵的行数，否则不能相乘。</p>
        </div>
        
神经网络里，一层的计算就是 `输出 = 输入 × 权重矩阵 + 偏置`。输入是一个行向量，权重矩阵把它变成另一个向量。这就是矩阵在神经网络中的核心作用。

        
### 矩阵乘法到底在做什么：线性变换

        
从几何角度看，矩阵乘法是一种**线性变换**——它把整个空间一起旋转、拉伸、剪切。比如一个 2×2 的矩阵可以把平面上的所有点同时变换：

        
- **缩放矩阵**：[[2,0],[0,3]] 把 x 方向放大 2 倍，y 方向放大 3 倍（面积放大 6 倍）
- **旋转矩阵**：[[cosθ,-sinθ],[sinθ,cosθ]] 把所有点绕原点旋转 θ 度
- **剪切矩阵**：[[1,k],[0,1]] 把图形沿 x 方向「推斜」

        
神经网络的每一层，就是对输入向量做一次线性变换（矩阵乘法），再加上一个非线性的「弯折」（激活函数，下一章讲）。多层叠加，就能表达极其复杂的函数。

        
### 为什么叫「线性」变换

        
因为它满足两条性质：可加性 f(x+y)=f(x)+f(y)，齐次性 f(ax)=a·f(x)。直观上说：变换前是直线，变换后还是直线；原点变换后还是原点。矩阵乘法天然满足这两条性质，所以叫线性变换。

        
## 总结

        
从「怎么把一个向量变成另一个向量」出发，我们发现加权和是最自然的方案，但权重太多写不下，于是发明了矩阵——把权重排成表格，用矩阵乘法一次性完成所有加权和。矩阵乘法就是线性变换，是神经网络每一层的基本操作。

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

# 2) 神经网络的一层：1×4 输入 → 1×3 输出
x = torch.randn(1, 4)  # 1 个样本，4 个特征
W = torch.randn(4, 3)  # 权重：把 4 维变成 3 维
b = torch.randn(3)  # 偏置：每个输出维度一个
y = x @ W + b  # → 1×3
```

`@` 是矩阵乘法的简写。缩放矩阵 `[[2,0],[0,3]]` 把点 `[1,1]` 变成 `[2,3]`；神经网络每一层就是 `输出 = 激活(输入 @ 权重 + 偏置)`，矩阵乘法是核心计算。

<div class="code-ref">对应代码：labs/02_matrix.py</div>
<figure class="chart-figure" data-chart="matrix-transform" data-fallback="../diagrams/matrix-transform.svg">
  <div class="chart-stage" role="img" aria-label="矩阵作为线性变换"></div>
  <noscript><img src="../diagrams/matrix-transform.svg" alt="矩阵作为线性变换"></noscript>
  <figcaption>图 3-2　矩阵乘法就是线性变换：单位方格被缩放矩阵拉成 2×3 的矩形，行列式 6 就是面积放大倍数。</figcaption>
</figure>

图中的小圆点标出每个形状的顶点；当几个形状共用同一个顶点（例如原点）时，圆点按形状颜色分成几瓣，表示它们都经过该点，不会被最后画的形状盖住。

      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/02_matrix.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">观察缩放矩阵和旋转矩阵如何作用于同一个点，以及 1×4 输入怎样经过 4×3 权重变成 1×3 输出。</p>
        </div>
<figure class="chart-figure" data-chart="linear-transform-zoo" data-fallback="../diagrams/linear-transform-zoo.svg">
  <div class="chart-stage" role="img" aria-label="线性变换的三种基本形状：缩放（面积变）、剪切（面积不变）、旋转（保长度）"></div>
  <noscript><img src="../diagrams/linear-transform-zoo.svg" alt="线性变换的三种基本形状：缩放（面积变）、剪切（面积不变）、旋转（保长度）"></noscript>
  <figcaption>图 3-3　三种线性变换：缩放把面积放大 6 倍，剪切面积仍是 1，旋转只改方向不改形状。</figcaption>
</figure>

<figure class="chart-figure" data-chart="two-linear-layers" data-fallback="../diagrams/two-linear-layers.svg">
  <div class="chart-stage" role="img" aria-label="两个连续线性层复合后仍等价于单个线性层，除非中间加非线性"></div>
  <noscript><img src="../diagrams/two-linear-layers.svg" alt="两个连续线性层复合后仍等价于单个线性层，除非中间加非线性"></noscript>
  <figcaption>图 3-4　先剪切再缩放，结果与复合矩阵 [[2,2],[0,3]] 一步得到的一致——不加非线性，叠多少层都只是一个矩阵。</figcaption>
</figure>

## 常见错误

- **把 `W @ x` 和 `x @ W` 混着用**。前者把 `x` 从 `in_features` 映射到 `out_features`，后者要求 `x` 的维度等于行数，形状经常对不上。
- **忘记偏置**。`nn.Linear(in, out)` 的参数是 `in×out + out`，少算一项会让显存估算和参数量对比都偏小。
- **以为多叠几层线性层会更强**。没有非线性时，`W₂(W₁x+b₁)+b₂` 仍是一个线性变换，深度完全被浪费。
- **把矩阵乘法当成可交换**。`AB` 和 `BA` 通常不相等，甚至只有一边能相乘。
- **用元素个数代替形状检查**。两个矩阵元素总数相同也可能无法相乘，先看 `(m×n)×(n×k)` 的中间维度是否相等。

## 自检

- [ ] 能给 `(2×3)` 和 `(3×4)` 的矩阵相乘，并说出结果形状；
- [ ] 能算出 `nn.Linear(768, 3072)` 的参数量（含偏置）；
- [ ] 能解释 `W @ x` 与 `x @ W` 在神经网络里的区别；
- [ ] 能用一行公式说明「两层线性 + 无激活」为什么等价于一层；
- [ ] 能跑通 `labs/02_matrix.py`，并把输出和手算的加权和对上。

<div class="think-box exercise-box" id="exercises-ch3">
<div class="think-box-title">练习</div>
          <ol>
            <li>矩阵 [[2,0],[0,0.5]] 对单位正方形做了什么？它的行列式是多少？（提示：与正文的缩放矩阵 [[2,0],[0,3]] 对比，面积倍数怎么变）</li>
            <li>nn.Linear(768, 3072) 有多少参数？</li>
          <li>运行 `labs/02_matrix.py`，把缩放矩阵从「x 放大 2 倍、y 放大 3 倍」改成两个方向都放大 3 倍，记录变换结果和面积倍数，并解释行列式为什么能表示面积缩放。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>把横向拉长 2 倍、纵向压扁一半；行列式 = 2×0.5 = 1，所以面积不变。</li>
              <li>参数量 = 768×3072 + 3072 = 2,362,368（权重加偏置）。</li>
              <li>行列式从 2×3=6 变成 3×3=9，面积放大倍数同步变化；行列式等于各方向缩放因子的乘积，所以能表示线性变换对面积的整体缩放。行列式为 0 时空间被压扁，变换不可逆。</li></ol>
          </details>
        </div>
