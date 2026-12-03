---
id: ch4
order: 4
number: '05'
section: 数学基础
title: 梯度与梯度下降
subtitle: 蒙眼下山，怎样找到最低点
level: 入门
path: 主线
math_level: 3
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 30
prereq:
- ch3
objectives:
- 能说清梯度指向哪个方向，以及更新时为什么减去梯度
- 能根据 loss 曲线判断学习率是过大、过小还是合适
- 能手算一步 w ← w − lr × dL/dw
objective_exercises:
- [2]
- [1]
- [3]

labs:
- labs/03_gradient.py
- labs/22_optimizers.py
commands:
- uv run python labs/03_gradient.py
- uv run python labs/22_optimizers.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic4">基础卷 4：梯度与优化器</a>，理解「沿最陡下坡走一步」再回来。</p>
        </div>

        
<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 490" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="梯度下降在 y=x² 上的实际轨迹：起点 x=3，学习率 0.2，沿负梯度方向走 10 步后 x 约为 0.018，接近最低点 0">
  <title>梯度下降轨迹：y=x²，lr=0.2，共 10 步</title>
  <style>
    @keyframes ch4-trace { 0% { stroke-dashoffset: 0; stroke: #F59E0B; } 92% { stroke-dashoffset: -83; stroke: #F59E0B; } 100% { stroke-dashoffset: -90; stroke: transparent; } }
    @keyframes ch4-final { 0%, 100% { fill: #22C55E; } 45% { fill: #166534; } }
    .ch4-trace { stroke: transparent; stroke-width: 5; stroke-dasharray: 10 90; animation: ch4-trace 4s linear 1 both; }
    .ch4-final { animation: ch4-final 0.8s ease-out 3.9s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .ch4-trace { display: none; }
      .ch4-final { animation: none; }
    }
  </style>
  <defs>
    <marker id="arrow-ch4-axis" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
  </defs>
  <text x="40" y="30" font-size="14" font-weight="700" fill="#1A1F2E">梯度下降轨迹：y = x²，lr = 0.2，共 10 步</text>
  <text x="40" y="52" font-size="12" fill="#5A6172">起点 x = 3；更新式 x ← x − 0.2 × 2x = 0.6x；10 步后 x ≈ 0.018（接近 0）</text>
  <polyline points="90.0,94.0 103.8,119.8 117.5,144.5 131.2,168.1 145.0,190.6 158.8,212.0 172.5,232.2 186.2,251.5 200.0,269.6 213.8,286.6 227.5,302.5 241.2,317.3 255.0,331.0 268.8,343.6 282.5,355.1 296.2,365.6 310.0,374.9 323.8,383.1 337.5,390.2 351.2,396.3 365.0,401.2 378.8,405.1 392.5,407.8 406.2,409.5 420.0,410.0 433.8,409.5 447.5,407.8 461.2,405.1 475.0,401.2 488.8,396.3 502.5,390.2 516.2,383.1 530.0,374.9 543.8,365.6 557.5,355.1 571.2,343.6 585.0,331.0 598.8,317.3 612.5,302.5 626.2,286.6 640.0,269.6 653.8,251.5 667.5,232.2 681.2,212.0 695.0,190.6 708.8,168.1 722.5,144.5 736.2,119.8 750.0,94.0" fill="none" stroke="#5A6172" stroke-width="1.5"/>
  <line x1="78" y1="410" x2="790" y2="410" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch4-axis)" data-fixed="true"/>
  <line x1="90" y1="410" x2="90" y2="70" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch4-axis)" data-fixed="true"/>
  <line x1="90" y1="410" x2="90" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="200" y1="410" x2="200" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="310" y1="410" x2="310" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="420" y1="410" x2="420" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="530" y1="410" x2="530" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="640" y1="410" x2="640" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="750" y1="410" x2="750" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="410" x2="90" y2="410" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="304.7" x2="90" y2="304.7" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="199.4" x2="90" y2="199.4" stroke="#5A6172" stroke-width="1"/>
  <line x1="84" y1="94" x2="90" y2="94" stroke="#5A6172" stroke-width="1"/>
  <text x="90" y="452" text-anchor="middle" font-size="12" fill="#5A6172">−3</text>
  <text x="200" y="452" text-anchor="middle" font-size="12" fill="#5A6172">−2</text>
  <text x="310" y="452" text-anchor="middle" font-size="12" fill="#5A6172">−1</text>
  <text x="420" y="452" text-anchor="middle" font-size="12" fill="#5A6172">0</text>
  <text x="530" y="452" text-anchor="middle" font-size="12" fill="#5A6172">1</text>
  <text x="640" y="452" text-anchor="middle" font-size="12" fill="#5A6172">2</text>
  <text x="750" y="452" text-anchor="middle" font-size="12" fill="#5A6172">3</text>
  <text x="78" y="414" text-anchor="end" font-size="12" fill="#5A6172">0</text>
  <text x="78" y="308.7" text-anchor="end" font-size="12" fill="#5A6172">3</text>
  <text x="78" y="203.4" text-anchor="end" font-size="12" fill="#5A6172">6</text>
  <text x="78" y="98" text-anchor="end" font-size="12" fill="#5A6172">9</text>
  <text x="790" y="474" text-anchor="end" font-size="12" fill="#5A6172">参数 x →</text>
  <text x="58" y="240" text-anchor="middle" font-size="12" fill="#5A6172" transform="rotate(-90 58 240)">Loss = x²</text>
  <line x1="750.0" y1="94.0" x2="618.0" y2="296.2" stroke="#3B82F6" stroke-width="2.5"/>
  <polygon points="618.0,296.2 620.4,283.4 628.8,288.9" fill="#3B82F6"/>
  <line x1="618.0" y1="296.2" x2="538.8" y2="369.0" stroke="#3B82F6" stroke-width="2.5"/>
  <polygon points="538.8,369.0 544.3,357.2 551.0,364.6" fill="#3B82F6"/>
  <line x1="538.8" y1="369.0" x2="491.3" y2="395.3" stroke="#3B82F6" stroke-width="2.5"/>
  <polygon points="491.3,395.3 499.4,385.1 504.2,393.9" fill="#3B82F6"/>
  <line x1="491.3" y1="395.3" x2="462.8" y2="404.7" stroke="#3B82F6" stroke-width="2"/>
  <line x1="462.8" y1="404.7" x2="445.7" y2="408.1" stroke="#3B82F6" stroke-width="2"/>
  <line x1="445.7" y1="408.1" x2="435.4" y2="409.3" stroke="#3B82F6" stroke-width="2"/>
  <line x1="435.4" y1="409.3" x2="429.2" y2="409.8" stroke="#3B82F6" stroke-width="2"/>
  <line x1="429.2" y1="409.8" x2="425.5" y2="409.9" stroke="#3B82F6" stroke-width="2"/>
  <line x1="425.5" y1="409.9" x2="423.3" y2="410.0" stroke="#3B82F6" stroke-width="2"/>
  <line x1="423.3" y1="410.0" x2="422.0" y2="410.0" stroke="#3B82F6" stroke-width="2"/>
  <path class="ch4-trace" d="M750 94 L618 296.2 L538.8 369 L491.3 395.3 L462.8 404.7 L445.7 408.1 L435.4 409.3 L429.2 409.8 L425.5 409.9 L423.3 410 L422 410" pathLength="100" fill="none"/>
  <circle cx="750.0" cy="94.0" r="6" fill="#3B82F6"/>
  <circle cx="618.0" cy="296.2" r="3.5" fill="#3B82F6"/>
  <circle cx="538.8" cy="369.0" r="3.5" fill="#3B82F6"/>
  <circle cx="491.3" cy="395.3" r="3.5" fill="#3B82F6"/>
  <circle cx="462.8" cy="404.7" r="3.5" fill="#3B82F6"/>
  <circle cx="445.7" cy="408.1" r="3.5" fill="#3B82F6"/>
  <circle cx="435.4" cy="409.3" r="3.5" fill="#3B82F6"/>
  <circle cx="429.2" cy="409.8" r="3.5" fill="#3B82F6"/>
  <circle cx="425.5" cy="409.9" r="3.5" fill="#3B82F6"/>
  <circle cx="423.3" cy="410.0" r="3.5" fill="#3B82F6"/>
  <circle class="ch4-final" cx="422.0" cy="410.0" r="6" fill="#22C55E"/>
  <text x="738" y="82" text-anchor="end" font-size="12" fill="#1D4ED8">起点：x = 3，Loss = 9</text>
  <text x="600" y="286" text-anchor="end" font-size="12" fill="#1D4ED8">第 1 步 x = 1.8</text>
  <text x="515" y="352" text-anchor="end" font-size="12" fill="#1D4ED8">第 2 步 x = 1.08</text>
  <text x="479" y="390" text-anchor="end" font-size="12" fill="#1D4ED8">第 3 步 x = 0.648</text>
  <text x="408" y="432" text-anchor="end" font-size="12" fill="#15803D">第 10 步：x ≈ 0.018，接近 0</text>
</svg>
          <p class="figure-caption"><strong>图 5-1</strong> 梯度下降在 y=x² 上的实际轨迹：图中取 lr=0.2、10 步；橙黄亮段沿轨迹从起点移向最低点，帮助读者看下降方向；开启“减少动态效果”时动画关闭，轨迹保持静态显示。正文手算例取 lr=0.1，更新式相同，只是步长不同。</p>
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

        
真实模型有几百万个参数，流程是：前向传播算 loss → 反向传播算每个参数的梯度（见 <a href="ch9.html">第 10 章 反向传播</a>）→ 优化器更新参数。你不需要手算梯度，PyTorch 的 `backward()` 会自动算好。

        
## 本章知识卡

### 卡 1：斜率、差商、梯度怎么连起来

- **问题**：斜率、差商、梯度怎么连起来？
- **30 秒直觉**：斜率是山坡陡不陡，梯度是告诉你往哪边爬最陡。
- **看图**：图 5-1。先找输入、输出和结论，再读图注。
- **手算/演示**：对 y=x² 在 x=1 附近取 1 和 1.1，算差商 (1.21−1)/0.1。
- **一句话定义**：差商是两点间平均斜率，梯度是多变量函数上升最快的方向。
- **常见误会**：忘记 `zero_grad()`。
- **检查题**：能说清梯度指向哪个方向，以及为什么更新要减去梯度。

### 卡 2：学习率太大或太小会怎样

- **问题**：学习率太大或太小会怎样？
- **30 秒直觉**：下山步子太大容易跨过山谷，太小又走到天黑。
- **看图**：图 5-2。先找输入、输出和结论，再读图注。
- **手算/演示**：用 0.001、0.1、1.0 三档各走三步，画轨迹比较。
- **一句话定义**：学习率控制每次沿梯度走多远，需要在不震荡和不拖慢之间取平衡。
- **常见误会**：把学习率当成「越大越快」。
- **检查题**：能手算一步 `w ← w − lr × dL/dw`，并预测 loss 变大还是变小。

### 卡 3：一次梯度下降有哪三步

- **问题**：一次梯度下降有哪三步？
- **30 秒直觉**：看路、迈步、再看路，循环往复。
- **看图**：图 5-3。先找输入、输出和结论，再读图注。
- **手算/演示**：从 w=0.5 开始，梯度 0.4，学习率 0.1，算更新后的 w。
- **一句话定义**：算梯度、按学习率更新参数、重新算损失，三步一轮。
- **常见误会**：梯度方向搞反。
- **检查题**：能说出学习率过大、过小各自的 loss 曲线形状。

## 本章术语卡

- **梯度**：函数上升最快的方向，指向最陡上坡；解决：告诉参数往哪边调。
- **学习率**：每次沿梯度走多远；解决：控制步子大小，防止震荡或太慢。
- **概率**（延伸）：某事件发生的可能性，取值 0–1；解决：让模型输出可比较的置信度。
- **交叉熵**（延伸）：预测分布与真实分布的差距；解决：分类与语言模型的标准损失。
- **Softmax**（延伸）：把一组分数变成概率分布；解决：多分类输出的归一化。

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
  <figcaption>图 5-2　同一个起点 x=3：lr=0.05 十步后 x≈1.05、下降缓慢，lr=0.2 稳定收敛，lr=0.9 在谷底两侧来回跳。</figcaption>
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
  <figcaption>图 5-3　同一个起点 (9, 1)，三种优化器在狭长山谷 L=(x²+20y²)/2 上的轨迹。Momentum 在陡峭方向来回过冲，SGD 稳定下降，Adam 自适应步长收敛最快。</figcaption>
</figure>
        
## 常见错误

- **忘记 `zero_grad()`**。PyTorch 默认累加梯度，不清零等于悄悄放大了学习率。
- **把学习率当成「越大越快」**。过大会震荡甚至发散，过小则看起来完全没在学。
- **梯度方向搞反**。梯度指向上坡，更新必须减去它；写成加法会让 loss 稳定上升。
- **只看 loss 不看参数**。loss 看似平缓，参数可能已经在爆；要同时看梯度范数。
- **一次在全量数据上算梯度**。显存和时间都难以承受，小批量才是常规做法。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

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
