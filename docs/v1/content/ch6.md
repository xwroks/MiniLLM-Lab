---
id: ch6
order: 6
number: '07'
section: 神经网络
title: 神经元（Neuron）：加权求和与激活
nav_title: 神经元：加权与激活
subtitle: 从加权求和、偏置与激活，理解神经网络起点
level: 核心
path: 主线
math_level: 2
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch2
objectives:
- 能写出 y = activation(w·x + b)，并说出每个符号的形状
- 能解释偏置如何平移激活阈值
- 能画一条直线说明单层感知机为什么分不开异或（XOR）
objective_exercises:
- [1]
- [1,3]
- [2]

labs:
- labs/05_neuron.py
commands:
- uv run python labs/05_neuron.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic7">基础卷 7：神经元与Activation Function</a>，把加权求和 + 激活手算一遍再回来。</p>
        </div>

        
<div class="figure">
<svg style="max-width:1000px" viewBox="0 0 1000 400" role="img" aria-label="一个神经元：输入 x1、x2、x3 分别乘权重 w1、w2、w3 后求和并加偏置 b 得到 z，再经过Activation Function f 得到输出 y" xmlns="http://www.w3.org/2000/svg">
  <title>一个神经元：加权求和 + 偏置 → 激活 → 输出</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow6" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#3B82F6"/></marker>
  </defs>
  <text x="500" y="30" text-anchor="middle" font-size="16" font-weight="700" fill="#1A1F2E">一个神经元：加权求和 → 加偏置 → 激活 → 输出</text>
  <rect x="50" y="90" width="120" height="52" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="110" y="113" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">x₁</text>
  <text x="110" y="133" text-anchor="middle" font-size="14" fill="#5A6172">输入特征</text>
  <rect x="50" y="170" width="120" height="52" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="110" y="193" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">x₂</text>
  <text x="110" y="213" text-anchor="middle" font-size="14" fill="#5A6172">输入特征</text>
  <rect x="50" y="250" width="120" height="52" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="110" y="273" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">x₃</text>
  <text x="110" y="293" text-anchor="middle" font-size="14" fill="#5A6172">输入特征</text>
  <line x1="170" y1="116" x2="300" y2="170" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <line x1="170" y1="196" x2="300" y2="200" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <line x1="170" y1="276" x2="300" y2="230" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <text x="235" y="130" text-anchor="middle" font-size="14" font-weight="700" fill="#4F46E5">w₁</text>
  <text x="235" y="184" text-anchor="middle" font-size="14" font-weight="700" fill="#4F46E5">w₂</text>
  <text x="235" y="242" text-anchor="middle" font-size="14" font-weight="700" fill="#4F46E5">w₃</text>
  <rect x="300" y="145" width="220" height="110" rx="10" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="410" y="182" text-anchor="middle" font-size="16" font-weight="700" fill="#4338CA">z = Σ wᵢxᵢ + b</text>
  <text x="410" y="207" text-anchor="middle" font-size="14" fill="#5A6172">加权求和 + 偏置</text>
  <text x="410" y="231" text-anchor="middle" font-size="14" fill="#5A6172">（线性部分）</text>
  <line x1="520" y1="200" x2="600" y2="200" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <text x="560" y="187" text-anchor="middle" font-size="14" fill="#5A6172">z</text>
  <rect x="600" y="155" width="150" height="90" rx="10" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="675" y="190" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">f(·)</text>
  <text x="675" y="215" text-anchor="middle" font-size="14" fill="#5A6172">Activation Function</text>
  <line x1="750" y1="200" x2="830" y2="200" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow6)"/>
  <text x="790" y="187" text-anchor="middle" font-size="14" fill="#5A6172">y = f(z)</text>
  <rect x="830" y="170" width="110" height="60" rx="10" fill="#F0FDF4" stroke="#22C55E" stroke-width="2"/>
  <text x="885" y="197" text-anchor="middle" font-size="18" font-weight="700" fill="#15803D">y</text>
  <text x="885" y="217" text-anchor="middle" font-size="14" fill="#5A6172">输出</text>
  <text x="500" y="348" text-anchor="middle" font-size="15" fill="#1A1F2E">z = Σᵢ wᵢxᵢ + b，y = f(z)</text>
  <text x="500" y="374" text-anchor="middle" font-size="14" fill="#5A6172">w 与 b 是这一神经元中可学习的参数</text>
</svg>
          <p class="figure-caption"><strong>图 7-1</strong> 一个神经元：输入×权重求和→加偏置→Activation Function→输出。这就是神经网络的基本单元</p>
        </div>
        
### 开场问题

        
人脑有大约 860 亿个神经元，每个神经元都很简单——接收其他神经元的信号，汇总后决定是否「放电」把信号传下去。这么简单的东西，组合起来怎么就能产生智能？人工神经网络里的「神经元」又是怎么工作的？

        
### 最小方案：加权求和 + 阈值

        
最朴素的人工神经元（感知机）：接收多个输入，每个输入乘以一个权重（表示这个输入有多重要），加起来得到一个总分。如果总分超过阈值，就输出1（激活）；否则输出0（不激活）。

<div class="callout callout-tip">
<div class="callout-title">一个例子：判断「要不要出门」</div>
          <p style="margin:0 0 8px">输入：天气好(1)、有朋友约(1)、今天休息(0)</p>
          <p style="margin:0 0 8px">权重：天气(0.5)、朋友(0.4)、休息(0.3)</p>
          <p style="margin:0 0 8px">总分 = 1×0.5 + 1×0.4 + 0×0.3 = 0.9</p>
          <p style="margin:0">阈值=0.8，0.9>0.8 → 出门！</p>
        </div>

        
### 发现不足：只有「开/关」，学不了复杂的东西

        
感知机只有0和1两种输出，是一个硬阈值。这导致两个问题：第一，不可导——阈值跳变无法用Gradient Descent优化；第二，表达能力有限——单个感知机只能解决线性可分问题（比如AND、OR），连XOR（异或）都解决不了。

        
### 迭代：把硬阈值换成平滑的激活函数（Activation Function）

        
把「超过阈值就输出1」换成一个平滑的函数，让输出不再是硬生生的0或1。这个函数叫**Activation Function**，比如把值压到 0~1 的 sigmoid，或只保留正值的 ReLU。这样神经元的输出是连续的、可导的，可以用Gradient Descent来学习权重。

        
加上一个**偏置（Bias）**——相当于阈值的可学习版本，让神经元可以自己调整「什么时候该激活」。

        
于是一个现代神经元的计算变成：`输出 = 激活函数(加权和 + 偏置)`。

        
### 神经元的三个组成部分

        
- **权重（Weights）**：每个输入的重要程度，是训练中要学习的参数。
- **偏置（Bias）**：调整激活的门槛，也是可学习的参数。
- **Activation Function**：引入非线性，让网络能学复杂的模式。下一章详细讲。

        
### 为什么叫「神经网络」

        
把很多个神经元排成一层，再把很多层叠起来，就得到了神经网络。每层的神经元接收上一层的输出，计算后传给下一层。信息从输入层流向输出层，中间的层叫「隐藏层」。只要网络足够大（单个隐藏层也可），理论上能在紧致区间上以任意精度逼近连续函数——这就是「万能近似定理」。注意它只保证「存在」这样一个网络，既不保证训练能找到它，也不保证能泛化到训练数据之外。

### 一个神经元有多少参数

输入维度是 d，一个神经元就有 d 个权重加 1 个偏置，共 d+1 个参数；它的计算是「点积 + 偏置 + 激活」。一层有 m 个这样的神经元，参数就是 m×(d+1)。把层叠起来，参数量按「输入维 × 输出维」增长——这也是为什么后面模型的参数量能到几十亿：不是单个神经元变聪明了，而是数量和维度都变大了。

        
## 本章知识卡

### 卡 1：神经元里的加权和与偏置

- **问题**：神经元里的加权和与偏置？
- **30 秒直觉**：像评委打分：每个输入按权重算分量，再加一个基础分。
- **看图**：图 7-1。先找输入、输出和结论，再读图注。
- **手算/演示**：x=(1,2)，w=(0.5,0.3)，b=−0.2，算 0.5+0.6−0.2=0.9。
- **一句话定义**：神经元先算 w·x+b，再经过Activation Function得到输出。
- **常见误会**：把偏置当成可选装饰。
- **检查题**：能写出 `y = activation(w·x + b)` 并说明每个符号的形状。

### 卡 2：阈值和决策边界是什么关系

- **问题**：阈值和决策边界是什么关系？
- **30 秒直觉**：阈值是一条及格线，决策边界就是所有刚好卡在线上点连成的线。
- **看图**：图 7-2。先找输入、输出和结论，再读图注。
- **手算/演示**：令 0.5x+0.3y−0.2=0，画出一条直线，标出正负两侧。
- **一句话定义**：阈值决定输出判为正还是负，决策边界是加权和等于阈值的点的集合。
- **常见误会**：用阶跃函数直接训练。
- **检查题**：能解释偏置如何平移激活阈值。

### 卡 3：多个神经元为什么要连成层

- **问题**：多个神经元为什么要连成层？
- **30 秒直觉**：一个评委只能画一条线，多个评委合议才能围出一块区域。
- **看图**：图 7-3。先找输入、输出和结论，再读图注。
- **手算/演示**：画两个不同斜率的边界，再用第三个小网络组合它们。
- **一句话定义**：多个神经元并行提取不同方向的证据，再交给下一层组合。
- **常见误会**：以为单层能解 XOR。
- **检查题**：能画出一条直线说明为什么它分不开 XOR。

## 本章术语卡

- **Neuron**：先做加权求和、加偏置，再通过 Activation Function 的计算单元。 作用：构成神经网络的基本计算节点。 [词典](../site/glossary.html#term-neuron)
- **Activation Function**：作用在线性输出上的非线性函数，如 ReLU、GELU、SwiGLU。 作用：让多层网络具备拟合非线性关系的能力。 [词典](../site/glossary.html#term-activation-function)
- **ReLU**：把负数变成 0、正数保持不变的激活函数，即 max(0, x)。 作用：计算简单，能缓解梯度消失，常用于早期 Transformer。 [词典](../site/glossary.html#term-relu)
- **Fully Connected Layer**：每个输入特征都与每个输出特征相连的线性层，计算形式为 y = Wx + b。 作用：完成特征混合、升维或降维，是神经网络的基本线性部件。 [词典](../site/glossary.html#term-fully-connected-layer)
- **Loss**：衡量模型预测与目标之间差距的数值。 作用：给训练提供可优化、可下降的方向。 [词典](../site/glossary.html#term-loss)

## 总结

        
从「人脑神经元怎么工作」出发，我们先做了最简单的感知机（加权求和+硬阈值），发现它不可导、表达能力弱，于是换成平滑的Activation Function+可学习的偏置。一个神经元就是「加权求和+激活」，很多神经元叠起来就是神经网络。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手构建一个神经元
          </div>
```text
uv run python labs/05_neuron.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">亲手构建一个神经元，理解权重、偏置和Activation Function的作用。</p>
        </div>
        
        
### 代码精读：05_neuron.py 核心

```python
x = torch.tensor([0.5, 0.3])  # 2个输入
w = torch.tensor([0.8, -0.5])  # 2个权重（模型要学的参数）
b = torch.tensor(0.1)  # 偏置
z = torch.dot(x, w) + b  # 加权和 = x·w + b
output = torch.relu(z)  # 激活函数：负值截断为 0，正值原样保留
```
        
一个神经元 = `加权和 + 激活函数`。`torch.dot(x, w)` 算加权和，`relu` 把负值压成 0、正值保留。大模型就是把几百万个这样的神经元堆起来。

<div class="code-ref">对应代码：labs/05_neuron.py</div>
<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/neuron-flow.svg" alt="单个神经元的计算" style="width:100%;max-width:900px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>图 7-2</strong>　加权求和 z = w·x + b，再过Activation Function y = activation(z)</figcaption>
</figure>

      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/05_neuron.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">手算一个神经元的加权和与激活值。</p>
        </div>
<figure style="margin:24px 0;text-align:center">
  <img src="../diagrams/neuron-layer.svg" alt="一个线性层的参数量：m 个神经元 × (d 维输入 + 1 个偏置)" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>图 7-3</strong>　参数量 = m × (d + 1)：偏置是每个神经元自带的可学习常数，不是额外神经元，它让分界线能平移。</figcaption>
</figure>

单层感知机只能给出一条直线。下面用两张图看同一组异或角点：2D 图里换哪条直线都至少错一个点；3D 图里隐藏层用两个 ReLU 分别算 x−y 和 y−x，输出相加得到 |x−y|，沿对角线 x=y 折一下，四个角点就同时对上。

<figure class="chart-figure" data-chart="xor-boundary" data-fallback="../diagrams/xor-boundary.svg">
  <div class="chart-stage" role="img" aria-label="异或的四个角点：直线 x+y=0.5 把 (0,0) 划到 0 侧、其余三个划到 1 侧，最多分对 3 个"></div>
  <noscript><img src="../diagrams/xor-boundary.svg" alt="异或的四个角点：直线 x+y=0.5 分对 3 个，(1,1) 被分错"></noscript>
  <figcaption>图 7-4　异或的四个角点按对角分布（直线上方判为 1 类）：这条直线把 (0,0) 划到 0 侧、其余三个划到 1 侧，(1,1) 真值为 0 仍被分错——一条直线最多只能分对 3 个。</figcaption>
</figure>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">拖一拖（可交互）</div>
<p style="margin:0 0 6px">拖动直线的两个端点或中点，观察四个角点有几个被分对。无论怎么拖，最多只能分对 3 个。</p>
<p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)"><a href="site/demos/xor-boundary.html" target="_blank">打开异或直线演示 →</a></p>
</div>



<figure class="chart-figure" data-chart="xor-hidden-layer" data-fallback="../diagrams/xor-hidden-layer.svg">
  <div class="chart-stage" role="img" aria-label="异或问题：单个线性层无法分开，加隐藏层后由若干半平面组合出可分区域"></div>
  <noscript><img src="../diagrams/xor-hidden-layer.svg" alt="异或问题：单个线性层无法分开，加隐藏层后由若干半平面组合出可分区域"></noscript>
  <figcaption>图 7-5　异或的真值表在对角上同值：一个平面无法同时对上四个角点；隐藏层用两个 ReLU 折出沿对角线的折痕，四个角点同时对上。</figcaption>
</figure>

## 常见错误

- **把偏置当成可选装饰**。没有 `b`，分类边界被迫过原点，很多数据根本分不开。
- **用阶跃函数直接训练**。阶跃几乎处处Gradient为 0，参数收不到任何更新信号。
- **以为单层能解 XOR**。一条直线分不开异或的两类点，必须加隐藏层。
- **把「神经元」当成生物神经元**。它只是一个加权求和加非线性，别用生物学直觉推断能力。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能写出 `y = activation(w·x + b)` 并说明每个符号的形状；
- [ ] 能解释偏置如何平移激活阈值；
- [ ] 能画出一条直线说明为什么它分不开 XOR；
- [ ] 能说出为什么要把硬阈值换成平滑激活；
- [ ] 能跑通 `labs/05_neuron.py`，并改变 `b` 观察神经元是否被激活。

<div class="think-box exercise-box" id="exercises-ch6">
<div class="think-box-title">练习</div>
          <ol>
            <li>写出一个神经元的前向公式，并解释偏置 b 的作用。</li>
            <li>为什么单个感知机不能解决 XOR 问题？</li>
          <li>运行 `labs/05_neuron.py`，把偏置 `b` 从 0.1 改成 -3，记录输出和激活状态的变化，并解释偏置在分类边界上的作用。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>y = activation(w·x + b)；偏置相当于平移激活阈值，让神经元不必刚好在原点附近才被激活。</li>
              <li>XOR 不是线性可分的，一条直线无法把两类点分开；需要至少一个隐藏层来形成非线性边界。</li>
            <li>偏置变小相当于把激活阈值整体右移，同样的输入更难让神经元激活，输出会翻转（b=0.1 时输出 0.35，b=-3 时 ReLU 输出 0）；在几何上，偏置决定分类边界离原点多远。没有偏置时边界被迫过原点，很多数据根本分不开。</li></ol>
          </details>
        </div>
