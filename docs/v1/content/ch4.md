---
id: ch4
order: 4
number: '04'
section: 数学基础
title: 梯度与梯度下降
subtitle: 蒙眼下山，怎样找到最低点
level: 入门
archetype: concept
duration: 30
prereq:
- ch3
objectives:
- 能说清梯度指向哪个方向，以及更新时为什么减去梯度
- 能根据 loss 曲线判断学习率是过大、过小还是合适
- 能手算一步 w ← w − lr × dL/dw
labs:
- labs/03_gradient.py
- labs/22_optimizers.py
commands:
- uv run python labs/03_gradient.py
- uv run python labs/22_optimizers.py
format: markdown
---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic4">基础卷 B4：梯度与优化器</a>，理解「沿最陡下坡走一步」再回来。</p>
        </div>

        
<div class="figure">
<svg style="max-width:907px" viewBox="-16 0 672 275" role="img" aria-label="梯度下降在损失函数曲面上沿负梯度方向逐步走向最低点" xmlns="http://www.w3.org/2000/svg">
  <title>梯度下降示意</title>
            <defs>
              <marker id="arrow4" markerWidth="6" markerHeight="4" refX="5.25" refY="2" orient="auto"><polygon points="0 0, 6 2, 0 4" fill="#f59e0b"/></marker>
            </defs>
            <style>
              .path{stroke-dasharray:600;stroke-dashoffset:600;animation:draw 2.2s ease-out forwards}
              @keyframes draw {to{stroke-dashoffset:0;}}
              @media (prefers-reduced-motion: reduce){
                .path,.step{animation:none;stroke-dashoffset:0;opacity:1;}
              }
</style>
            <!-- 单峰凸抛物线：谷底在 (300,200)，y 越大 = loss 越小 -->
            <path class="path" d="M 60 40 Q 300 360 540 40" fill="none" stroke="#5A6172" stroke-width="1.5"/>
            <text x="640" y="40" text-anchor="end" fill="#5A6172" font-size="12">Loss（误差）</text>
            <text x="640" y="235" text-anchor="end" fill="#5A6172" font-size="12">参数值 →</text>
            <line x1="50" y1="220" x2="560" y2="220" stroke="#5A6172" stroke-width="0.75"/>
            <g class="step" style=";animation-delay:0s">
              <circle cx="120" cy="105" r="3.5" fill="#3b82f6"/>
              <text x="120" y="90" text-anchor="middle" fill="#1D4ED8" font-size="11">起点</text>
            </g>
            <g class="step" style="animation-delay:.45s">
              <circle cx="180" cy="150" r="3" fill="#3b82f6" opacity="0.75"/>
              <line x1="120" y1="105" x2="170" y2="143" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            </g>
            <g class="step" style="animation-delay:.9s">
              <circle cx="240" cy="182" r="3" fill="#3b82f6" opacity="0.6"/>
              <line x1="180" y1="150" x2="230" y2="181" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            </g>
            <g class="step" style="animation-delay:1.35s">
              <circle cx="300" cy="200" r="4" fill="#22c55e"/>
              <text x="312" y="204" fill="#15803D" font-size="11">最低点（Loss 最小）</text>
              <line x1="240" y1="182" x2="288" y2="197" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            </g>
            <text x="200" y="262" text-anchor="middle" fill="#B45309" font-size="11">每一步都沿「最陡下坡方向」走，步子随梯度变小而变短</text>
          </svg>
          <p class="figure-caption"><strong>图 4-1</strong> 梯度下降：蒙眼下山，每步沿最陡方向走，最终到达最低点（Loss最小）</p>
        </div>
        
### 开场问题

        
神经网络训练的目标，是让「预测错误」（损失函数）尽可能小。假设损失函数是一个山谷，我们站在山坡上的某个位置，蒙着眼睛，怎么才能走到山谷的最低点？

        
### 最小方案：随机乱走

        
最朴素的想法：随便选一个方向走一步，如果变低了就继续，变高了就退回来换个方向。但这效率太低了——如果山谷有 100 万个参数维度，随机乱走可能要走几亿步才能到谷底。

        
### 发现不足：随机方向效率太低

        
随机乱走的问题在于：我们没有利用「山坡的形状」信息。其实，我们虽然蒙着眼睛，但能用脚感觉到脚下的坡度——哪个方向是上坡，哪个方向是下坡。如果能知道最陡的下坡方向，直接往那个方向走，效率会高得多。

        
### 迭代：梯度就是最陡的上坡方向

        
**梯度**（Gradient）就是函数在某点的「最陡上坡方向」。它是一个向量，每个分量是函数对对应参数的偏导数。梯度指向函数值增长最快的方向。

        
既然梯度指向上坡，那**梯度的反方向**就是最陡的下坡方向。要让损失变小，就往梯度的反方向走一步。这就是**梯度下降（Gradient Descent）**。

<div class="callout callout-tip">
<div class="callout-title">用 y=x² 走一遍</div>
          <p style="margin:0 0 8px">假设损失函数是 y=x²，最低点在 x=0。我们站在 x=3 的位置。</p>
          <p style="margin:0 0 8px">梯度（导数）= 2x = 6，指向上坡（x增大的方向）。</p>
          <p style="margin:0 0 8px">往反方向走一步：x_new = x - 学习率 × 梯度 = 3 - 0.1×6 = 2.4</p>
          <p style="margin:0">再算梯度=4.8，再走一步：x=2.4-0.1×4.8=1.92……一步步接近0。</p>
        </div>

        
### 梯度下降三步

        
**第一步**：算出当前位置的梯度（每个参数的偏导数）。

**第二步**：沿梯度反方向走一步，步长 = 学习率 × 梯度。

**第三步**：重复，直到走到山谷最低点。

        
### 学习率：一步该迈多大

        
步长由**学习率**（Learning Rate）控制。这是训练中最重要的超参数之一：

        
- **学习率太小**：走得慢，需要很多步才能收敛，训练时间长。
- **学习率太大**：容易跳过最低点，甚至在山谷两边来回跳，最终发散（越走越高）。

        
实际训练中常用**学习率调度**：先 Warmup（从0慢慢增大，避免初期梯度不稳定），再 Cosine Decay（按余弦曲线缓慢下降，快到谷底时步长变小）。类比开车：起步慢加速，快到目的地慢刹车。

        
### 从 SGD 到 Adam：优化器的演化

        
最朴素的梯度下降叫 SGD（随机梯度下降），每次只用一小批数据算梯度。但 SGD 有问题：在「平缓的山谷」里走得慢，在「陡峭的峡谷」里容易震荡。

        
于是人们发明了各种优化器：

        
- **Momentum（动量）**：给梯度加一个「惯性」，之前的梯度方向会影响当前步，减少震荡，加速收敛。像球从山坡滚下来，越滚越快。
- **Adam**：结合了 Momentum（一阶矩）和梯度平方的移动平均（二阶矩），自动为每个参数调整学习率。是目前最常用的优化器，大模型训练几乎都用 AdamW（Adam + 权重衰减）。

        
### 真实模型中的梯度下降

        
真实模型有几百万个参数，流程是：前向传播算 loss → 反向传播算每个参数的梯度（下一章详细讲）→ 优化器更新参数。你不需要手算梯度，PyTorch 的 `backward()` 会自动算好。

        
## 总结

        
从「蒙眼怎么下山」出发，我们发现随机乱走效率低，于是利用坡度信息——梯度。梯度指向上坡，反方向就是下坡，往那边走就是梯度下降。学习率控制步长，优化器（Adam等）让走法更聪明。这就是神经网络训练的核心算法。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手演示梯度下降
          </div>
```text
uv run python labs/03_gradient.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">用 y=x² 亲手演示梯度下降，对比学习率太大和太小的区别。</p>
        </div>
        
        
### 代码精读：03_gradient.py 核心

```python
x = torch.tensor(3.0, requires_grad=True)  # 标记需要算梯度
y = x**2  # 前向：y = x²
y.backward()  # 反向：自动算 dy/dx
print(x.grad)  # 梯度 = 2x = 6.0

with torch.no_grad():
    x -= lr * x.grad  # 梯度下降：往梯度反方向走
x.grad.zero_()  # 清空梯度，避免下一步累加
```
        
`requires_grad=True` 告诉 PyTorch 跟踪这个变量，`.backward()` 自动用链式法则算梯度，`x.grad` 就是算好的梯度值。更新参数时用 `torch.no_grad()` 暂停梯度记录，更新后必须 `x.grad.zero_()`，否则下一步的梯度会累加。

<div class="code-ref">对应代码：labs/03_gradient.py</div>
      
<figure class="chart-figure" data-chart="gradient-descent" data-fallback="../diagrams/gradient-descent.svg">
  <div class="chart-stage" role="img" aria-label="梯度下降动画"></div>
  <noscript><img src="../diagrams/gradient-descent.svg" alt="梯度下降动画"></noscript>
  <figcaption>图 4-2　同一个起点 x=3：lr=0.05 十步后 x≈1.05、下降缓慢，lr=0.2 稳定收敛，lr=0.9 在谷底两侧来回跳。</figcaption>
</figure>
        
[打开梯度下降演示 →](../site/demos/gradient.html)

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/03_gradient.py
uv run python labs/22_optimizers.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">对比学习率、SGD/Momentum/Adam 的收敛差异。</p>
        </div>

<figure class="chart-figure" data-chart="optimizer-comparison" data-fallback="../diagrams/optimizer-comparison.svg">
  <div class="chart-stage" role="img" aria-label="狭长山谷上 SGD、Momentum、Adam 三条优化轨迹的三维对比"></div>
  <noscript><img src="../diagrams/optimizer-comparison.svg" alt="同一个起点，三种走法：SGD、Momentum 与 Adam 在狭长山谷上的收敛路径对比"></noscript>
  <figcaption>图 4-3　同一个起点 (9, 1)，三种优化器在狭长山谷 L=(x²+20y²)/2 上的轨迹。Momentum 在陡峭方向来回过冲，SGD 稳定下降，Adam 自适应步长收敛最快。</figcaption>
</figure>
        
## 常见错误

- **忘记 `zero_grad()`**。PyTorch 默认累加梯度，不清零等于悄悄放大了学习率。
- **把学习率当成「越大越快」**。过大会震荡甚至发散，过小则看起来完全没在学。
- **梯度方向搞反**。梯度指向上坡，更新必须减去它；写成加法会让 loss 稳定上升。
- **只看 loss 不看参数**。loss 看似平缓，参数可能已经在爆；要同时看梯度范数。
- **一次在全量数据上算梯度**。显存和时间都难以承受，小批量才是常规做法。

## 自检

- [ ] 能说清梯度指向哪个方向，以及为什么更新要减去梯度；
- [ ] 能手算一步 `w ← w − lr × dL/dw`，并预测 loss 变大还是变小；
- [ ] 能说出学习率过大、过小各自的 loss 曲线形状；
- [ ] 能解释 momentum 和 Adam 各自在解决什么问题；
- [ ] 能跑通 `labs/03_gradient.py`，并解释不同学习率下轨迹的差异。

<div class="think-box exercise-box" id="exercises-ch4">
<div class="think-box-title">练习</div>
          <ol>
            <li>学习率太大和太小分别会发生什么？</li>
            <li>梯度指向 loss 上升最快的方向，为什么参数更新要减去梯度？</li>
          <li>运行 `labs/03_gradient.py`，把目标函数从 y=x² 改成 y=(x-2)²（最小值移到 x=2），重新跑三段实验，记录 x 最终停在哪个值，并解释梯度公式变成了什么。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>太大容易震荡甚至发散；太小收敛很慢，可能很久走不到谷底。</li>
              <li>因为我们要让 loss 下降，所以沿负梯度方向走：w ← w − lr × dL/dw。</li>
              <li>梯度变成 dy/dx = 2(x-2)，最小值在 x=2；三段实验的 x 都会向 2 靠近（学习率 0.9 时在 2 两侧震荡）。</li></ol>
          </details>
        </div>
