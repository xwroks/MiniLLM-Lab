---
id: ch9
order: 9
number: '09'
section: 神经网络
title: 反向传播
subtitle: 输出层的错怎样追到第一层
level: 核心
archetype: concept
duration: 30
prereq:
- ch8
objectives:
- 能用链式法则手推一个两层网络的梯度
- 能解释为什么前向要保存中间激活，代价是什么
- 能说清反向传播（backward）、参数更新（step）和梯度清零（zero_grad）各自做什么，以及不清零会怎样
labs:
- labs/08_backprop.py
commands:
- uv run python labs/08_backprop.py
format: markdown
---

<div class="figure">
<svg style="max-width:779px" viewBox="-16 0 577 220" role="img" aria-label="计算图与反向传播：前向计算输出与损失，反向用链式法则把梯度逐层传回" xmlns="http://www.w3.org/2000/svg">
  <title>计算图与反向传播</title>
            <defs>
              <marker id="arrow9" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#6B7280"/></marker>
              <marker id="arrow9r" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#ef4444"/></marker>
            </defs>
            <circle cx="80" cy="60" r="20" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="80" y="65" text-anchor="middle" fill="#1D4ED8" font-size="12">x</text>
            <circle cx="80" cy="160" r="20" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="80" y="165" text-anchor="middle" fill="#1D4ED8" font-size="12">w</text>
            <circle cx="220" cy="110" r="25" fill="#EEF2FF" stroke="#6366F1" stroke-width="2"/>
            <text x="220" y="108" text-anchor="middle" fill="#4338CA" font-size="11">乘法</text>
            <text x="220" y="125" text-anchor="middle" fill="#5A6172" font-size="9">z=x·w</text>
            <circle cx="380" cy="110" r="25" fill="#ECFEFF" stroke="#06b6d4" stroke-width="2"/>
            <text x="380" y="108" text-anchor="middle" fill="#0E7490" font-size="11">激活</text>
            <text x="380" y="125" text-anchor="middle" fill="#5A6172" font-size="9">y=f(z)</text>
            <circle cx="520" cy="110" r="25" fill="#FEF2F2" stroke="#ef4444" stroke-width="2"/>
            <text x="520" y="108" text-anchor="middle" fill="#B91C1C" font-size="11">损失</text>
            <text x="520" y="125" text-anchor="middle" fill="#5A6172" font-size="9">L=(y-t)²</text>
            <line x1="100" y1="65" x2="195" y2="100" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow9)"/>
            <line x1="100" y1="155" x2="195" y2="120" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow9)"/>
            <line x1="245" y1="110" x2="355" y2="110" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow9)"/>
            <line x1="405" y1="110" x2="495" y2="110" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow9)"/>
            <path d="M 505.7 130.5 L 505.7 170 L 394.3 170 L 394.3 130.5" fill="none" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#arrow9r)"/>
            <path d="M 365.7 130.5 L 365.7 170 L 234.3 170 L 234.3 130.5" fill="none" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#arrow9r)"/>
            <path d="M 205.7 130.5 L 205.7 175 L 93.2 175" fill="none" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#arrow9r)"/>
            <text x="300" y="200" text-anchor="middle" fill="#5A6172" font-size="11">前向传播（蓝）：x→z→y→L &#160;&#160; 反向传播（红虚线）：∂L/∂w 逐层传回</text>
          </svg>
          <p class="figure-caption"><strong>图 9-1</strong> 计算图与反向传播：前向算输出和损失，反向用链式法则把梯度逐层传回，更新每个参数</p>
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
          <p style="margin:0 0 8px">反向：先算∂L/∂y，再算∂L/∂W2 = ∂L/∂y · h^T，∂L/∂h = W2^T · ∂L/∂y</p>
          <p style="margin:0">再算∂L/∂W1 = ∂L/∂h · σ'(W1·x+b1) · x^T。一次前向+一次反向，所有梯度都算好了。</p>
        </div>

        
### 为什么叫「反向」

        
因为梯度的计算方向和数据流方向相反。数据从输入流向输出（前向），梯度从输出流向输入（反向）。每一层的梯度都依赖后一层的梯度，所以必须从后往前算。

        
### 梯度消失和梯度爆炸

        
反向传播把梯度层层相乘。如果每层的梯度都小于1，乘几十层后梯度就趋近于0——**梯度消失**，前面的层学不到东西。如果每层梯度都大于1，乘几十层后梯度就爆炸——**梯度爆炸**，训练不稳定。这就是为什么深层网络需要残差连接、LayerNorm、好的初始化等技术来保证梯度顺畅传递（Transformer章节详细讲）。

        
### PyTorch 自动帮你做

        
你不需要手动推导反向传播。PyTorch 的 `autograd` 会自动记录计算图，调用 `loss.backward()` 时自动用链式法则算出所有参数的梯度。你只需要定义前向传播，反向传播是免费的。

        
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


<hr class="section-divider">

        
### 链式法则

        
如果 y = f(g(x))，那么 dy/dx = dy/dg × dg/dx。梯度像接力棒一样，从输出一层层传回输入。

<div class="callout">
          <strong>对应实验：</strong><span class="inline-code">labs/08_backprop.py</span>——用 autograd 跑两层网络，再手算 W2 的梯度，验证和 PyTorch 结果一致。
        </div>

        
### 为什么叫反向传播？

        
前向传播：输入 → 层1 → 层2 → loss（从输入到输出）。

反向传播：loss → 层2梯度 → 层1梯度（从输出往回传）。

        
每一层只需要：记住前向时的输入和输出，收到后面传来的梯度，用链式法则算出自己参数的梯度，再把梯度继续往前传。

        
### PyTorch 自动求导

        
你不需要手算梯度！只要设置 `requires_grad=True`，前向传播算出 loss，调用 `loss.backward()`，所有参数的 `.grad` 就自动填好了。优化器会读取梯度并更新参数。

      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/08_backprop.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">手算梯度并与 PyTorch autograd 对照。</p>
        </div>
## 常见错误

- **忘记 `zero_grad()`**。`.grad` 是累加的，不清零会把上一轮的梯度也算进来。
- **冻结了参数却没关 `requires_grad`**。白算梯度、白占显存，还可能被优化器误更新。
- **在 `no_grad` 里训练**。计算图没建起来，`backward()` 直接报错。
- **用 in-place 操作改中间张量**。反向传播需要的前向值被覆盖，梯度算错或报错。
- **以为 `.grad` 是本轮梯度**。它一直是累加值，必须配合清零才等于本轮。

## 自检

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
