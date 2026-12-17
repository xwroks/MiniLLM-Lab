---
id: ch9
order: 9
number: '10'
section: 神经网络
title: 反向传播
subtitle: 输出层的错怎样追到第一层
level: 核心
path: 主线
math_level: 3
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 30
prereq:
- ch8
objectives:
- 能用链式法则手推一个两层网络的梯度
- 能解释为什么前向要保存中间激活，代价是什么
- 能说清反向传播（backward）、参数更新（step）和梯度清零（zero_grad）各自做什么，以及不清零会怎样
objective_exercises:
- [1]
- [1]
- [2,3]

labs:
- labs/08_backprop.py
commands:
- uv run python labs/08_backprop.py
format: markdown---

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 420" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="计算图与反向传播：蓝色实线是前向数据流；红色虚线是反向梯度流，红色圆点标出每段梯度的来源，红色箭头指向接收节点">
  <title>计算图与反向传播：前向蓝色实线，反向红色虚线</title>
  <style>
    @keyframes red-flow { from { stroke-dashoffset: 0; } to { stroke-dashoffset: -24; } }
    .red-flow { animation: red-flow 2.4s linear infinite; }
    @media (prefers-reduced-motion: reduce) { .red-flow { animation: none; } }
  </style>
  <defs>
    <marker id="arrow9" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#3B82F6"/></marker>
    <marker id="arrow9r" markerUnits="userSpaceOnUse" markerWidth="12" markerHeight="9" refX="11" refY="4.5" orient="auto"><polygon points="0 0,9 4.5,0 9" fill="#EF4444"/></marker>
  </defs>
  <rect x="60" y="70" width="110" height="50" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="115" y="91" text-anchor="middle" font-size="15" font-weight="700" fill="#1D4ED8">输入 x</text>
  <text x="115" y="108" text-anchor="middle" font-size="14" fill="#5A6172">标量</text>
  <rect x="60" y="190" width="110" height="50" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="115" y="211" text-anchor="middle" font-size="15" font-weight="700" fill="#1D4ED8">参数 w</text>
  <text x="115" y="228" text-anchor="middle" font-size="14" fill="#5A6172">可训练</text>
  <rect x="270" y="115" width="140" height="70" rx="9" fill="#E0E7FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="340" y="143" text-anchor="middle" font-size="15" font-weight="700" fill="#4338CA">乘法</text>
  <text x="340" y="162" text-anchor="middle" font-size="14" fill="#5A6172">z = x · w</text>
  <rect x="470" y="115" width="130" height="70" rx="9" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <text x="535" y="143" text-anchor="middle" font-size="15" font-weight="700" fill="#0E7490">激活</text>
  <text x="535" y="162" text-anchor="middle" font-size="14" fill="#5A6172">y = f(z)</text>
  <rect x="660" y="115" width="150" height="70" rx="9" fill="#FEF2F2" stroke="#EF4444" stroke-width="2"/>
  <text x="735" y="143" text-anchor="middle" font-size="15" font-weight="700" fill="#B91C1C">损失</text>
  <text x="735" y="162" text-anchor="middle" font-size="14" fill="#5A6172">L = (y − t)²</text>
  <!-- 前向：蓝色实线 -->
  <line x1="170" y1="95" x2="270" y2="135" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <line x1="170" y1="215" x2="270" y2="165" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <line x1="410" y1="150" x2="470" y2="150" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <line x1="600" y1="150" x2="660" y2="150" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow9)"/>
  <!-- 反向第 1 段：损失 → 激活，从激活底部右侧进入 -->
  <path class="red-flow" d="M735 185 L735 245 L585 245 L585 192" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="585" y1="192" x2="585" y2="185" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="735" cy="185" r="3.5" fill="#EF4444"/>
  <text x="650" y="235" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂y = 2(y−t)</text>
  <!-- 反向第 2 段：激活 → 乘法，从激活底部左侧离开 -->
  <path class="red-flow" d="M470 185 L470 300 L390 300 L390 192" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="390" y1="192" x2="390" y2="185" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="470" cy="185" r="3.5" fill="#EF4444"/>
  <text x="430" y="322" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂z = ∂L/∂y · f′(z)</text>
  <!-- 反向第 3a 段：乘法 → w，从乘法底部左侧离开 -->
  <path class="red-flow" d="M290 185 L290 355 L115 355 L115 247" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="115" y1="247" x2="115" y2="240" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="290" cy="185" r="3.5" fill="#EF4444"/>
  <text x="200" y="345" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂w = ∂L/∂z · x</text>
  <!-- 反向第 3b 段：乘法 → x，从乘法顶部左侧离开 -->
  <path class="red-flow" d="M300 115 L300 40 L115 40 L115 62" fill="none" stroke="#EF4444" stroke-width="2.5" stroke-dasharray="7 5"/>
  <line x1="115" y1="62" x2="115" y2="70" stroke="#EF4444" stroke-width="2.5" marker-end="url(#arrow9r)" data-fixed="true"/>
  <circle cx="300" cy="115" r="3.5" fill="#EF4444"/>
  <text x="225" y="30" text-anchor="middle" font-size="14" fill="#DC2626">∂L/∂x = ∂L/∂z · w</text>
  <text x="220" y="382" text-anchor="middle" font-size="15" fill="#3B82F6">蓝色实线：前向数据流</text>
  <text x="610" y="382" text-anchor="middle" font-size="15" fill="#DC2626">红色虚线：反向梯度流（圆点=源，箭头=去向）</text>
  <text x="450" y="402" text-anchor="middle" font-size="14" fill="#5A6172">反向顺序：∂L/∂y → ∂L/∂z → ∂L/∂w / ∂L/∂x；x 不是可训练参数，但梯度仍继续前传。</text>
</svg>
<p class="figure-caption"><strong>图 10-1</strong> 计算图与反向传播：前向用蓝色实线算出 z、y、L；反向用红色虚线把 ∂L/∂y、∂L/∂z、∂L/∂x、∂L/∂w 逐层传回。x 不是可训练参数，但它的梯度仍会被继续往前传。</p>
</div>
        
### 开场问题

        
梯度下降需要知道每个参数的梯度——损失对这个参数的偏导数。但神经网络有几百万个参数，层层嵌套，怎么高效地算出所有梯度？一个输出层的错误，怎么「反推」到第一层的某个权重，告诉它该负多大责任？

        
### 最小方案：每个参数都手动算偏导

        
最朴素的想法：对每个参数，用定义算偏导——把参数加一个很小的ε，看损失变了多少，除以ε。但这要做几百万次前向传播，每次都要跑一遍整个网络，慢到根本不可行。

        
### 发现不足：数值微分太慢

        
一个有100万参数的网络，用数值微分算梯度要跑100万次前向传播。每次前向传播可能要几秒，那算一次梯度就要几十天。我们需要一个更聪明的方法，一次就能算出所有参数的梯度。

        
### 迭代：链式法则 + 反向传播

        
微积分里有个**链式法则**：复合函数的导数等于各层导数的乘积。神经网络就是一个巨大的复合函数，所以可以用链式法则从后往前逐层算梯度——这就是**反向传播（Backpropagation）**。

        
### 反向传播的两步

        
**第一步：前向传播**。从输入到输出，逐层计算，保存每一层的中间结果（激活值、加权和等）。最后算出损失。

        
**第二步：反向传播**。从输出层开始，先算损失对输出的梯度，然后用链式法则逐层往前传。每一层利用后一层传来的梯度和本层保存的中间结果，算出本层参数的梯度，再把梯度传给前一层。

<div class="callout callout-tip">
<div class="callout-title">用一个两层网络走一遍</div>
          <p style="margin:0 0 8px">网络：输入x → 隐藏层h=σ(W1·x+b1) → 输出y=W2·h+b2 → 损失L</p>
          <p style="margin:0 0 8px">前向：算出h和y，保存下来。算出L。</p>
          <p style="margin:0 0 8px">反向：先算 ∂L/∂y，再算 ∂L/∂W2 = ∂L/∂y · hᵀ，∂L/∂h = W2ᵀ · ∂L/∂y</p>
          <p style="margin:0 0 8px">先过激活：∂L/∂z1 = ∂L/∂h ⊙ σ'(z1)，其中 z1 = W1·x+b1</p>
          <p style="margin:0">再算权重：∂L/∂W1 = ∂L/∂z1 · xᵀ。一次前向 + 一次反向，所有梯度都算好了。</p>
        </div>

        
### 为什么叫「反向传播」

        
因为梯度的计算方向和数据流方向相反。数据从输入流向输出（前向），梯度从输出流向输入（反向）。每一层的梯度都依赖后一层的梯度，所以必须从后往前算。每一层只需要记住前向时的输入和输出，收到后一层传来的梯度，用链式法则算出本层参数的梯度，再继续往前传。

        
### 梯度消失和梯度爆炸

        
反向传播把梯度层层相乘。如果每层的梯度都小于1，乘几十层后梯度就趋近于0——**梯度消失**，前面的层学不到东西。如果每层梯度都大于1，乘几十层后梯度就爆炸——**梯度爆炸**，训练不稳定。这就是为什么深层网络需要残差连接、LayerNorm、好的初始化等技术来保证梯度顺畅传递（Transformer章节详细讲）。

        
### backward、zero_grad、step 各做什么

`loss.backward()` 从 loss 出发反向遍历计算图，把每个参数的梯度累加到 `.grad`，它本身不改参数；`optimizer.zero_grad()` 在下一轮反向之前清掉上一轮残留（PyTorch 默认累加）；只有 optimizer.step() 才更新参数。顺序固定为 `zero_grad() → backward() → step()`，漏掉清零等于悄悄把历史梯度也加进本次更新。

前向必须保存中间激活（每层输入、softmax 分母等），反向算梯度时直接复用，避免重算；代价是显存：激活占用随 batch、序列长度、隐藏维度和层数线性增长，长上下文训练时往往比参数本身还大。梯度检查点（activation checkpointing）用「少存多算」换显存，就是拿计算时间换这部分空间。

### PyTorch 自动帮你做

        
你不需要手动推导反向传播。PyTorch 的 `autograd` 会自动记录计算图，调用 `loss.backward()` 时自动用链式法则算出所有参数的梯度。你只需要定义前向传播，反向传播是免费的。
## 本章知识卡

### 卡 1：前向传播为什么要“记账”

- **问题**：前向传播为什么要“记账”？
- **30 秒直觉**：像快递留下每一站扫描记录，出错时才知道在哪一站丢的。
- **看图**：图 10-1。先找输入、输出和结论，再读图注。
- **手算/演示**：画 x→z→a→loss 四步，把每一步的数值写在箭头旁。
- **一句话定义**：前向计算保存中间值和计算关系，反向传播才有材料算梯度。
- **常见误会**：忘记 `zero_grad()`。
- **检查题**：能用链式法则手推一个两层网络的梯度。

### 卡 2：链式法则的直觉是什么

- **问题**：链式法则的直觉是什么？
- **30 秒直觉**：责任一层层往回摊：最后错多少，乘上每一环的影响比例。
- **看图**：图 10-2。先找输入、输出和结论，再读图注。
- **手算/演示**：若 loss 对 a 的梯度 0.5，a 对 z 的梯度 2，算 loss 对 z 的梯度。
- **一句话定义**：复合函数的导数等于各层局部导数相乘。
- **常见误会**：冻结了参数却没关 `requires_grad`。
- **检查题**：能解释为什么前向要保存中间激活，代价是什么。

### 卡 3：一次权重更新要改哪些数

- **问题**：一次权重更新要改哪些数？
- **30 秒直觉**：算清责任、按学习率扣分、把权重往正确方向挪一点。
- **看图**：图 10-1。先找输入、输出和结论，再读图注。
- **手算/演示**：w=0.5，梯度 −0.289，学习率 0.1，算新 w=0.529。
- **一句话定义**：新权重等于旧权重减去学习率乘梯度。
- **常见误会**：在 `no_grad` 里训练。
- **检查题**：能说清 `loss.backward()` 与 `optimizer.step()` 各自做什么。

## 本章术语卡

- **反向传播**：从损失往回算每个参数的梯度；解决：让上百万参数都能被更新。
- **计算图**：把运算记录成节点与边；解决：自动求导的依据。
- **全连接层**（延伸）：每个输入都连到每个输出；解决：特征混合与升维/降维。
- **过拟合**（延伸）：训练集很好、新数据很差；解决：提醒你要看验证集。
- **正则化**（延伸）：限制模型复杂度的手段；解决：抑制过拟合。

## 总结
从「怎么高效算几百万个梯度」出发，我们发现数值微分太慢，于是用链式法则从后往前逐层算——反向传播。一次前向保存中间结果，一次反向算出所有梯度。这是神经网络训练的核心算法，也是深度学习能工作的基础。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手实现反向传播
          </div>
```text
uv run python labs/08_backprop.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">用 autograd 跑一遍两层网络的反向传播，再手算 W2 的梯度与 PyTorch 结果对照。</p>
        </div>
        
        
### 代码精读：08_backprop.py 核心

```python
x = torch.tensor(2.0, requires_grad=True)
g = 2 * x + 1  # 中间函数，x=2 时 g=5
y = g**2  # 最终输出，y=25
y.backward()  # 反向传播：dy/dx = dy/dg × dg/dx = 2g × 2 = 10 × 2 = 20
print(x.grad)  # 20.0（链式法则自动完成）
```
        
链式法则：`dy/dx = dy/dg × dg/dx`。PyTorch 的 `.backward()` 自动从输出层往回算，每层的梯度都能精确算出，不需要手动推导。

<div class="code-ref">对应代码：labs/08_backprop.py</div>
<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/backprop-flow.svg" alt="前向传播与反向传播" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">前向算预测和 loss，反向用链式法则把误差逐层传回去</figcaption>
</figure>


<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/08_backprop.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">手算梯度并与 PyTorch autograd 对照。</p>
        </div>
把本章主线压缩成四步（图 10-2）：**前向算输出 → 算损失 → 链式求导 → 更新参数**。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 240" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="本章主线四步：前向→损失→求导→更新">
  <title>本章主线：前向算输出 → 算损失 → 链式求导 → 更新参数</title>
  <text x="450" y="30" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">本章主线：前向→损失→求导→更新</text>
  <rect x="30" y="66" width="165" height="82" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="112" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">第 1 步</text>
  <text x="112" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">前向算输出</text>
  <line x1="195" y1="107" x2="255" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr9)"/>
  <rect x="255" y="66" width="165" height="82" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="337" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#0E7490">第 2 步</text>
  <text x="337" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">算损失</text>
  <line x1="420" y1="107" x2="480" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr9)"/>
  <rect x="480" y="66" width="165" height="82" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="562" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#6D28D9">第 3 步</text>
  <text x="562" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">链式求导</text>
  <line x1="645" y1="107" x2="705" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr9)"/>
  <rect x="705" y="66" width="165" height="82" rx="9" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
  <text x="787" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#C2410C">第 4 步</text>
  <text x="787" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">更新参数</text>
  <defs><marker id="arr9" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#64748B"/></marker></defs>
  <text x="450" y="190" text-anchor="middle" font-size="13" fill="#5A6172">能按顺序复述这四步，就抓住了本章的主干；细节再回正文补。</text>
</svg>
<p class="figure-caption"><strong>图 10-2</strong> 本章主线回顾：前向→损失→求导→更新。四步连起来就是一张可复述的路线图；哪一步说不清，就回到对应小节补。</p>
</div>


## 常见错误

- **忘记 `zero_grad()`**。`.grad` 是累加的，不清零会把上一轮的梯度也算进来。
- **冻结了参数却没关 `requires_grad`**。白算梯度、白占显存，还可能被优化器误更新。
- **在 `no_grad` 里训练**。计算图没建起来，`backward()` 直接报错。
- **用 in-place 操作改中间张量**。反向传播需要的前向值被覆盖，梯度算错或报错。
- **以为 `.grad` 是本轮梯度**。它一直是累加值，必须配合清零才等于本轮。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能用链式法则手推一个两层网络的梯度；
- [ ] 能解释为什么前向要保存中间激活，代价是什么；
- [ ] 能说清 `loss.backward()` 与 `optimizer.step()` 各自做什么；
- [ ] 能解释梯度消失和梯度爆炸的成因及三种缓解手段；
- [ ] 能跑通 `labs/08_backprop.py`，并把自动求导结果和手算对上。

<div class="think-box exercise-box" id="exercises-ch9">
<div class="think-box-title">练习</div>
          <ol>
            <li>链式法则在反向传播中起什么作用？为什么前向时要保存中间激活？</li>
            <li>PyTorch 里 loss.backward() 之后参数的 .grad 是什么？为什么每轮更新前要 zero_grad()？</li>
          <li>运行 `labs/08_backprop.py`，把输入 `x` 从 2.0 改成 -1.0，先手算 `dy/dx` 再和输出对比，说明链式法则里哪一项变了。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>反向传播用链式法则把输出层的误差逐层乘回各层参数；保存前向激活是为了计算每层梯度时直接复用。</li>
              <li>.grad 是 loss 对该参数的梯度；PyTorch 默认累加梯度，不清零会把上一轮的梯度也加进来。</li>
            <li>y=(2x+1)²，dy/dx=4(2x+1)；x=-1 时 g=-1，dy/dx=-4。变的是外层对 g 的导数 `2g`，而 `dg/dx=2` 不变；链式法则把两项相乘，所以符号会跟着翻转。手算和自动求导对不上时，先查中间变量，而不是怀疑框架。</li></ol>
          </details>
        </div>
