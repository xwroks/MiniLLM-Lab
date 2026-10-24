---
id: ch3
order: 3
number: '03'
section: 数学基础
title: 矩阵
subtitle: 一层网络怎样变换一组数字
level: 入门
duration: 25
prereq:
- ch2
source: v1/01-math.html
labs:
- labs/02_matrix.py
---

<div class="callout callout-tip">
          <div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic3">基础卷 B3：矩阵与线性变换</a>，把矩阵乘向量手算一遍再回来。</p>
        </div>

        
        <div class="figure">
          <svg viewBox="0 0 650 200" xmlns="http://www.w3.org/2000/svg">
            <text x="130" y="30" text-anchor="middle" fill="#1D4ED8" font-size="13" font-weight="bold">输入向量</text>
            <rect x="90" y="45" width="80" height="120" rx="4" fill="#EEF2FF" stroke="#3b82f6" stroke-width="1.5"/>
            <text x="130" y="75" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace">[0.2,</text>
            <text x="130" y="100" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.5,</text>
            <text x="130" y="125" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.8]</text>
            <text x="130" y="155" text-anchor="middle" fill="#5A6172" font-size="10">3维</text>
            <text x="200" y="110" text-anchor="middle" fill="#5A6172" font-size="20">×</text>
            <text x="285" y="30" text-anchor="middle" fill="#B45309" font-size="13" font-weight="bold">权重矩阵 W</text>
            <rect x="230" y="45" width="110" height="120" rx="4" fill="#EEF2FF" stroke="#6366F1" stroke-width="1.5"/>
            <text x="285" y="75" text-anchor="middle" fill="#4338CA" font-size="12" font-family="Consolas, 'Courier New', monospace">w11 w12 w13</text>
            <text x="285" y="100" text-anchor="middle" fill="#4338CA" font-size="12" font-family="Consolas, 'Courier New', monospace">w21 w22 w23</text>
            <text x="285" y="125" text-anchor="middle" fill="#4338CA" font-size="12" font-family="Consolas, 'Courier New', monospace">w31 w32 w33</text>
            <text x="285" y="155" text-anchor="middle" fill="#5A6172" font-size="10">3×3 参数</text>
            <text x="370" y="110" text-anchor="middle" fill="#5A6172" font-size="20">=</text>
            <text x="440" y="30" text-anchor="middle" fill="#0E7490" font-size="13" font-weight="bold">输出向量</text>
            <rect x="400" y="45" width="80" height="120" rx="4" fill="#ECFEFF" stroke="#06b6d4" stroke-width="1.5"/>
            <text x="440" y="75" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace">[0.4,</text>
            <text x="440" y="100" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.1,</text>
            <text x="440" y="125" text-anchor="middle" fill="#1A1F2E" font-size="14" font-family="Consolas, 'Courier New', monospace"> 0.6]</text>
            <text x="440" y="155" text-anchor="middle" fill="#5A6172" font-size="10">3维</text>
            <text x="510" y="114" text-anchor="start" fill="#5A6172" font-size="12">每个输出 = 输入的加权和</text>
          </svg>
          <p class="figure-caption"><strong>图 3-1</strong> 矩阵乘法：输入向量 × 权重矩阵 = 输出向量，每个输出都是输入的加权和</p>
        </div>
        <h3>开场问题</h3>
        <p>上一章我们知道了词可以用向量表示。但神经网络要做的事，是把一个向量变成另一个向量——比如把「输入词的向量」变成「下一个词的概率分布」。这个变换用什么来表示？</p>

        <h3>最小方案：每个输出 = 输入的加权和</h3>
        <p>假设输入是一个 3 维向量 [x1, x2, x3]，要变成一个 2 维输出 [y1, y2]。最朴素的想法：每个输出都是所有输入的加权和。</p>
        <div class="callout callout-tip">
          <div class="callout-title">加权和</div>
          <p style="margin:0 0 8px">y1 = w11·x1 + w12·x2 + w13·x3</p>
          <p style="margin:0">y2 = w21·x1 + w22·x2 + w23·x3</p>
        </div>
        <p style="margin-top:12px">这里有 6 个权重（w11, w12, w13, w21, w22, w23）。如果把它们排成一张 2 行 3 列的表格，就得到了一个<strong>矩阵（Matrix）</strong>。</p>

        <h3>发现不足：手写公式太麻烦</h3>
        <p>如果输入是 512 维，输出也是 512 维，那就要写 512 个公式，每个公式有 512 项——总共 26 万个权重。手写根本不可能。我们需要一种简洁的方式来表示这种「加权和」操作。</p>

        <h3>迭代：矩阵乘法</h3>
        <p>矩阵乘法就是「加权和」的简洁写法。形状为 (m×n) 的矩阵乘以 (n×k) 的矩阵，得到 (m×k) 的矩阵。每个元素是「行乘列再相加」。</p>
        <div class="callout callout-tip">
          <div class="callout-title">矩阵乘法的形状规则</div>
          <p style="margin:0 0 8px">(m×n) × (n×k) = (m×k)</p>
          <p style="margin:0">第一个矩阵的列数必须等于第二个矩阵的行数，否则不能相乘。</p>
        </div>
        <p style="margin-top:12px">神经网络里，一层的计算就是 <span class="inline-code">输出 = 输入 × 权重矩阵 + 偏置</span>。输入是一个行向量，权重矩阵把它变成另一个向量。这就是矩阵在神经网络中的核心作用。</p>

        <h3>矩阵乘法到底在做什么：线性变换</h3>
        <p>从几何角度看，矩阵乘法是一种<strong>线性变换</strong>——它把整个空间一起旋转、拉伸、剪切。比如一个 2×2 的矩阵可以把平面上的所有点同时变换：</p>
        <ul>
          <li><strong>缩放矩阵</strong>：[[2,0],[0,0.5]] 把 x 方向放大2倍，y 方向缩小一半</li>
          <li><strong>旋转矩阵</strong>：[[cosθ,-sinθ],[sinθ,cosθ]] 把所有点绕原点旋转 θ 度</li>
          <li><strong>剪切矩阵</strong>：[[1,k],[0,1]] 把图形沿 x 方向「推斜」</li>
        </ul>
        <p>神经网络的每一层，就是对输入向量做一次线性变换（矩阵乘法），再加上一个非线性的「弯折」（激活函数，下一章讲）。多层叠加，就能表达极其复杂的函数。</p>

        <h3>为什么叫「线性」变换</h3>
        <p>因为它满足两条性质：可加性 f(x+y)=f(x)+f(y)，齐次性 f(ax)=a·f(x)。直观上说：变换前是直线，变换后还是直线；原点变换后还是原点。矩阵乘法天然满足这两条性质，所以叫线性变换。</p>

        <h3>总结</h3>
        <p>从「怎么把一个向量变成另一个向量」出发，我们发现加权和是最自然的方案，但权重太多写不下，于是发明了矩阵——把权重排成表格，用矩阵乘法一次性完成所有加权和。矩阵乘法就是线性变换，是神经网络每一层的基本操作。</p>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：手算矩阵乘法
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run python labs/02_matrix.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">手算矩阵乘法，理解缩放和旋转变换，看到神经网络中的矩阵乘法。</p>
        </div>
        
        <h3>代码精读：02_matrix.py 核心</h3>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
          <pre><code>W = torch.randn(3, 3)  # 3×3权重矩阵（神经网络的参数）
x = torch.tensor([1.0, 2.0, 3.0])  # 输入向量
y = W @ x  # 矩阵乘法：输出 = 权重 × 输入
# y 的每个元素 = W的一行 · x（点积）</code></pre>
        </div>
        <p><code>W @ x</code> 是矩阵乘法的简写。神经网络每一层就是 <code>输出 = 激活(权重 × 输入 + 偏置)</code>，矩阵乘法是核心计算。</p>
<div class="code-ref">对应代码：labs/02_matrix.py</div>
      
        <div class="callout callout-tip" style="margin-top:18px">
          <div class="callout-title">跑起来（对应实验）</div>
          <div class="code-block"><pre><code>uv run python labs/02_matrix.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">观察矩阵如何旋转、拉伸、翻转单位正方形。</p>
        </div>
        <div class="think-box exercise-box" id="exercises-ch3">
          <div class="think-box-title">练习</div>
          <ol>
            <li>矩阵 [[2,0],[0,0.5]] 对单位正方形做了什么？它的行列式是多少？</li>
            <li>nn.Linear(768, 3072) 有多少参数？为什么两层线性层叠起来仍然是线性变换？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>把横向拉长 2 倍、纵向压扁一半；行列式 = 2×0.5 = 1，所以面积不变。</li>
              <li>参数量 = 768×3072 + 3072 = 2,362,368；没有激活函数时 W₂(W₁x+b₁)+b₂ 可以合并成一个线性变换。</li>
            </ol>
          </details>
        </div>
