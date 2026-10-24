---
id: ch6
order: 6
number: '06'
section: 神经网络
title: 神经元
subtitle: 加权投票如何成为智能起点
level: 核心
duration: 25
prereq:
- ch2
source: v1/02-nn.html
labs:
- labs/05_neuron.py
---

<div class="callout callout-tip">
          <div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic7">基础卷 B7：神经元与激活函数</a>，把加权求和 + 激活手算一遍再回来。</p>
        </div>

        
        <div class="figure">
          <svg viewBox="0 0 650 220" xmlns="http://www.w3.org/2000/svg">
            <defs>
              <marker id="arrow6" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#6B7280"/></marker>
            </defs>
            <circle cx="80" cy="50" r="18" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="80" y="55" text-anchor="middle" fill="#1D4ED8" font-size="12">x1</text>
            <circle cx="80" cy="110" r="18" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="80" y="115" text-anchor="middle" fill="#1D4ED8" font-size="12">x2</text>
            <circle cx="80" cy="170" r="18" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="80" y="175" text-anchor="middle" fill="#1D4ED8" font-size="12">x3</text>
            <text x="140" y="45" fill="#B45309" font-size="11">w1</text>
            <text x="140" y="105" fill="#B45309" font-size="11">w2</text>
            <text x="140" y="165" fill="#B45309" font-size="11">w3</text>
            <line x1="98" y1="50" x2="260" y2="100" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow6)"/>
            <line x1="98" y1="110" x2="260" y2="105" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow6)"/>
            <line x1="98" y1="170" x2="260" y2="115" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow6)"/>
            <circle cx="300" cy="110" r="35" fill="#EEF2FF" stroke="#6366F1" stroke-width="2"/>
            <text x="300" y="100" text-anchor="middle" fill="#4338CA" font-size="11">Σ加权</text>
            <text x="300" y="118" text-anchor="middle" fill="#4338CA" font-size="11">+b</text>
            <text x="300" y="135" text-anchor="middle" fill="#5A6172" font-size="9">z=Σwx+b</text>
            <line x1="335" y1="110" x2="395" y2="110" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow6)"/>
            <text x="365" y="100" text-anchor="middle" fill="#5A6172" font-size="10">激活</text>
            <rect x="395" y="85" width="70" height="50" rx="6" fill="#ECFEFF" stroke="#06b6d4" stroke-width="2"/>
            <text x="430" y="105" text-anchor="middle" fill="#0E7490" font-size="11">f(z)</text>
            <text x="430" y="122" text-anchor="middle" fill="#5A6172" font-size="9">激活函数</text>
            <line x1="465" y1="110" x2="530" y2="110" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow6)"/>
            <circle cx="555" cy="110" r="18" fill="#F0FDF4" stroke="#22c55e" stroke-width="2"/>
            <text x="555" y="115" text-anchor="middle" fill="#15803D" font-size="12">y</text>
            <text x="300" y="195" text-anchor="middle" fill="#5A6172" font-size="11">输出 y = f(w1·x1 + w2·x2 + w3·x3 + b)</text>
          </svg>
          <p class="figure-caption"><strong>图 6-1</strong> 一个神经元：输入×权重求和→加偏置→激活函数→输出。这就是神经网络的基本单元</p>
        </div>
        <h3>开场问题</h3>
        <p>人脑有大约 860 亿个神经元，每个神经元都很简单——接收其他神经元的信号，汇总后决定是否「放电」把信号传下去。这么简单的东西，组合起来怎么就能产生智能？人工神经网络里的「神经元」又是怎么工作的？</p>

        <h3>最小方案：加权求和 + 阈值</h3>
        <p>最朴素的人工神经元（感知机）：接收多个输入，每个输入乘以一个权重（表示这个输入有多重要），加起来得到一个总分。如果总分超过阈值，就输出1（激活）；否则输出0（不激活）。</p>
        <div class="callout callout-tip">
          <div class="callout-title">一个例子：判断「要不要出门」</div>
          <p style="margin:0 0 8px">输入：天气好(1)、有朋友约(1)、今天休息(0)</p>
          <p style="margin:0 0 8px">权重：天气(0.5)、朋友(0.4)、休息(0.3)</p>
          <p style="margin:0 0 8px">总分 = 1×0.5 + 1×0.4 + 0×0.3 = 0.9</p>
          <p style="margin:0">阈值=0.8，0.9>0.8 → 出门！</p>
        </div>

        <h3>发现不足：只有「开/关」，学不了复杂的东西</h3>
        <p>感知机只有0和1两种输出，是一个硬阈值。这导致两个问题：第一，不可导——阈值跳变无法用梯度下降优化；第二，表达能力有限——单个感知机只能解决线性可分问题（比如AND、OR），连XOR（异或）都解决不了。</p>

        <h3>迭代：把硬阈值换成平滑的激活函数</h3>
        <p>把「超过阈值就输出1」换成一个平滑的函数，让输出可以是0到1之间的任意值。这个函数叫<strong>激活函数（Activation Function）</strong>。这样神经元的输出就是连续的、可导的，可以用梯度下降来学习权重。</p>
        <p>加上一个<strong>偏置（Bias）</strong>——相当于阈值的可学习版本，让神经元可以自己调整「什么时候该激活」。</p>
        <p>于是一个现代神经元的计算变成：<span class="inline-code">输出 = 激活函数(加权和 + 偏置)</span>。</p>

        <h3>神经元的三个组成部分</h3>
        <ul>
          <li><strong>权重（Weights）</strong>：每个输入的重要程度，是训练中要学习的参数。</li>
          <li><strong>偏置（Bias）</strong>：调整激活的门槛，也是可学习的参数。</li>
          <li><strong>激活函数</strong>：引入非线性，让网络能学复杂的模式。下一章详细讲。</li>
        </ul>

        <h3>为什么叫「神经网络」</h3>
        <p>把很多个神经元排成一层，再把很多层叠起来，就得到了神经网络。每层的神经元接收上一层的输出，计算后传给下一层。信息从输入层流向输出层，中间的层叫「隐藏层」。只要网络足够大、足够深，理论上可以拟合任何函数——这就是「万能近似定理」。</p>

        <h3>总结</h3>
        <p>从「人脑神经元怎么工作」出发，我们先做了最简单的感知机（加权求和+硬阈值），发现它不可导、表达能力弱，于是换成平滑的激活函数+可学习的偏置。一个神经元就是「加权求和+激活」，很多神经元叠起来就是神经网络。</p>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手构建一个神经元
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run python labs/05_neuron.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">亲手构建一个神经元，理解权重、偏置和激活函数的作用。</p>
        </div>
        
        <h3>代码精读：05_neuron.py 核心</h3>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
          <pre><code>x = torch.tensor([0.5, 0.3])  # 2个输入
w = torch.tensor([0.8, -0.5])  # 2个权重（模型要学的参数）
b = torch.tensor(0.1)  # 偏置
z = torch.dot(x, w) + b  # 加权和 = x·w + b
output = torch.sigmoid(z)  # 激活函数：把加权和变成0-1之间的输出</code></pre>
        </div>
        <p>一个神经元 = <code>加权和 + 激活函数</code>。<code>torch.dot(x, w)</code> 算加权和，<code>sigmoid</code> 把它压缩到 0-1 之间。大模型就是把几百万个这样的神经元堆起来。</p>
<div class="code-ref">对应代码：labs/05_neuron.py</div>
      
        <div class="callout callout-tip" style="margin-top:18px">
          <div class="callout-title">跑起来（对应实验）</div>
          <div class="code-block"><pre><code>uv run python labs/05_neuron.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">手算一个神经元的加权和与激活值。</p>
        </div>
        <div class="think-box exercise-box" id="exercises-ch6">
          <div class="think-box-title">练习</div>
          <ol>
            <li>写出一个神经元的前向公式，并解释偏置 b 的作用。</li>
            <li>为什么单个感知机不能解决 XOR 问题？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>y = activation(w·x + b)；偏置相当于平移激活阈值，让神经元不必刚好在原点附近才被激活。</li>
              <li>XOR 不是线性可分的，一条直线无法把两类点分开；需要至少一个隐藏层来形成非线性边界。</li>
            </ol>
          </details>
        </div>
