---
id: ch7
order: 7
number: '07'
section: 神经网络
title: 激活函数
subtitle: 没有非线性，深层仍是直线
level: 核心
archetype: concept
duration: 20
prereq:
- ch6
objectives:
- 能用一行公式说明两层线性不加激活为什么仍等价于一层
- 能说出 Sigmoid、Tanh、ReLU 各自在什么区间饱和、梯度如何
- 能解释 ReLU 死亡怎么发生，以及三种缓解办法
labs:
- labs/06_activation.py
commands:
- uv run python labs/06_activation.py
format: markdown
---

<div class="figure">
<svg viewBox="0 0 650 290" xmlns="http://www.w3.org/2000/svg">
            <line x1="50" y1="140" x2="560" y2="140" stroke="#5A6172" stroke-width="0.75"/>
            <line x1="300" y1="20" x2="300" y2="260" stroke="#5A6172" stroke-width="0.75"/>
            <text x="640" y="145" text-anchor="end" fill="#5A6172" font-size="10">x</text>
            <text x="295" y="15" fill="#5A6172" font-size="10">y</text>
            <path d="M 50 200 Q 200 195 280 160 Q 300 140 320 120 Q 400 85 560 80" fill="none" stroke="#3b82f6" stroke-width="1.25"/>
            <text x="480" y="75" fill="#1D4ED8" font-size="11">Sigmoid (0~1)</text>
            <path d="M 50 210 Q 250 205 290 160 Q 300 140 310 120 Q 350 75 560 70" fill="none" stroke="#f59e0b" stroke-width="1.25"/>
            <text x="480" y="60" fill="#B45309" font-size="11">Tanh (-1~1)</text>
            <path d="M 50 140 L 298 140 L 302 138 L 560 30" fill="none" stroke="#22c55e" stroke-width="1.25"/>
            <text x="480" y="25" fill="#15803D" font-size="11">ReLU (max(0,x))</text>
            <path d="M 50 155 Q 200 152 280 145 Q 300 140 320 130 Q 400 95 560 50" fill="none" stroke="#06b6d4" stroke-width="1.25" stroke-dasharray="5,3"/>
            <text x="480" y="45" fill="#0E7490" font-size="11">SwiGLU (现代)</text>
            <text x="300" y="275" text-anchor="middle" fill="#5A6172" font-size="11">激活函数演化：Sigmoid→Tanh→ReLU→SwiGLU，解决梯度消失并增强表达</text>
          </svg>
          <p class="figure-caption"><strong>图 7-1</strong> 四种激活函数对比：Sigmoid/Tanh 有梯度消失问题，ReLU 简单高效，SwiGLU 是现代大模型首选</p>
        </div>
        
### 开场问题

        
上一章说，一个神经元就是「加权求和+激活函数」。但如果没有激活函数，神经元的输出就是输入的线性函数。那把很多层线性函数叠起来，结果还是一个线性函数——一百层和一层没有区别。激活函数到底做了什么，让深度网络有意义？

        
### 最小方案：不用激活函数

        
假设两层网络，每层都是线性变换：第一层 y = W1·x + b1，第二层 z = W2·y + b2。代入得到 z = W2·(W1·x+b1)+b2 = (W2·W1)·x + (W2·b1+b2)。这还是一个线性函数，等效于一层。

        
### 发现不足：线性函数的组合还是线性函数

        
没有激活函数，不管叠多少层，整个网络都等价于一个线性变换。而现实世界的问题（图像识别、语言理解）几乎都是非线性的——线性函数根本学不了。我们需要在层与层之间引入「弯折」，让网络能表达复杂的非线性函数。

        
### 迭代：激活函数引入非线性

        
**激活函数**就是一个非线性函数，夹在两层线性变换之间。它把「直线」掰弯，让叠层有意义。常见的激活函数：

        
#### Sigmoid

        
把任意输入压缩到 (0,1) 之间。公式：σ(x) = 1/(1+e^(-x))。早期神经网络常用，但有两个问题：输入很大或很小时梯度几乎为0（梯度消失），输出不是0均值（训练不稳定）。现在很少在隐藏层用了。

        
#### Tanh

        
把输入压缩到 (-1,1)，输出是0均值，比Sigmoid好。但仍然有梯度消失问题。

        
#### ReLU（最常用）

        
公式：f(x) = max(0, x)。负数变0，正数不变。简单、计算快、缓解了梯度消失（正区间梯度恒为1）。是目前最常用的激活函数。但有「神经元死亡」问题——如果输入一直是负的，梯度永远是0，这个神经元就废了。常见缓解办法有三种：① 降低学习率、使用合适初始化，避免一次大更新把大量神经元推进负区；② 换成负区仍有小梯度的 Leaky ReLU、GELU、SiLU；③ 用 LayerNorm/BatchNorm 稳住每层输入分布。

        
#### GELU / SwiGLU（大模型常用）

        
GPT等大模型用的是更平滑的激活函数。GELU是ReLU的「平滑版」，SwiGLU把输入分成两路，一路过SiLU激活，一路直接通过，然后相乘——相当于给每个神经元加了一个「门控」，自己决定哪些信息该通过。表达能力比ReLU强。

        
### 怎么选激活函数

        
- 隐藏层：优先 ReLU（简单有效），大模型用 GELU/SwiGLU
- 二分类输出层：Sigmoid（输出0-1的概率）
- 多分类输出层：Softmax（输出每个类别的概率）
- 回归输出层：不用激活（直接输出数值）

        
## 总结

        
从「为什么叠层没用」出发，我们发现线性函数的组合还是线性的，于是引入激活函数——在层之间加入非线性「弯折」。从Sigmoid到ReLU到SwiGLU，激活函数的演化就是为了让梯度更好传、表达能力更强。

<div class="hands-on">
<div class="hands-on-title">
<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：对比各种激活函数
          </div>
```text
uv run python labs/06_activation.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">可视化 Sigmoid、Tanh、ReLU、GELU 的曲线和梯度，理解为什么ReLU成为主流。</p>
        </div>
        
        
### 代码精读：06_activation.py 核心

```python
x = torch.tensor([-2.0, -1.0, -0.5, 0.0, 0.5, 1.0, 2.0])
sigmoid = torch.sigmoid(x)              # Sigmoid：压缩到 0~1
tanh = torch.tanh(x)                    # Tanh：压缩到 -1~1
relu = torch.relu(x)                    # ReLU：负数变 0，正数不变
gelu = torch.nn.functional.gelu(x)      # GELU：ReLU 的平滑版
```
        
ReLU 最常用（计算快、缓解梯度消失），公式就是 `max(0, x)`。Transformer（GPT/BERT）则普遍用 GELU。没有激活函数，多层线性变换等价于一层——激活函数是网络能学复杂模式的关键。

<div class="code-ref">对应代码：labs/06_activation.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/06_activation.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">对比 Sigmoid / Tanh / ReLU / GELU 的曲线和梯度。</p>
        </div>
## 常见错误

- **整网都用 Sigmoid**。深层里两端饱和、梯度接近 0，训练几乎不动。
- **ReLU 配过大的学习率**。大量神经元输入长期为负，直接死亡且不再恢复。
- **输出层乱用激活**。多分类要 softmax，二分类用 sigmoid，回归通常不加激活。
- **以为激活函数越新越好**。GELU、SiLU 更好但更贵，小模型上差异常常被其他因素淹没。

## 自检

- [ ] 能用一行公式说明「两层线性不加激活仍等价于一层」；
- [ ] 能说出 Sigmoid、Tanh、ReLU 各自的饱和区间和梯度表现；
- [ ] 能解释 ReLU 死亡是怎么发生的，以及三种缓解办法；
- [ ] 能根据任务选择输出层激活；
- [ ] 能跑通 `labs/06_activation.py`，并对比不同激活的梯度大小。

<div class="think-box exercise-box" id="exercises-ch7">
<div class="think-box-title">练习</div>
          <ol>
            <li>为什么神经网络必须加非线性激活函数？</li>
            <li>Sigmoid 在很深网络里容易遇到什么问题？ReLU 为什么更常用？</li>
          <li>运行 `labs/06_activation.py`，把输入张量从 `[-2, 2]` 的 7 个点扩到等间距的 `[-10, 10]` 再跑一次，记录 Sigmoid 和 Tanh 在两端的变化，并解释为什么深层网络更偏爱 ReLU。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>没有激活函数时，多层线性变换叠加仍然是线性变换，无法拟合曲线、XOR 等非线性关系。</li>
              <li>Sigmoid 两端饱和、梯度接近 0，深层容易梯度消失；ReLU 正区间梯度为 1，计算简单、收敛更快，但可能出现死亡神经元。</li>
            <li>输入到 ±10 时 sigmoid 输出几乎贴 0 或 1、tanh 贴 ±1，导数都接近 0；ReLU 在正半轴导数恒为 1，不饱和。深层反向传播要连乘很多层导数，饱和函数会让梯度指数衰减，这就是 ReLU 更常用的原因，代价是负半轴可能死亡。</li></ol>
          </details>
        </div>
