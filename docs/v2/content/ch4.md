---
id: ch4
order: 4
number: '04'
section: 数学基础
title: 梯度
subtitle: 蒙眼下山，怎样找到最低点
level: 入门
duration: 30
prereq:
- ch3
source: v1/01-math.html
labs:
- labs/03_gradient.py
- labs/22_optimizers.py
---

<div class="callout callout-tip">
          <div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic4">基础卷 B4：梯度与优化器</a>，理解「沿最陡下坡走一步」再回来。</p>
        </div>

        
        <div class="figure">
          <svg viewBox="0 0 650 250" xmlns="http://www.w3.org/2000/svg">
            <defs>
              <marker id="arrow4" markerWidth="6" markerHeight="4" refX="5.25" refY="2" orient="auto"><polygon points="0 0, 6 2, 0 4" fill="#f59e0b"/></marker>
            </defs>
            <path d="M 50 50 Q 200 200 350 80 Q 450 10 550 180" fill="none" stroke="#5A6172" stroke-width="1.25"/>
            <text x="640" y="40" text-anchor="end" fill="#5A6172" font-size="12">Loss（误差）</text>
            <text x="640" y="235" text-anchor="end" fill="#5A6172" font-size="12">参数值 →</text>
            <line x1="50" y1="220" x2="560" y2="220" stroke="#5A6172" stroke-width="0.75"/>
            <circle cx="120" cy="120" r="3.5" fill="#3b82f6"/>
            <text x="120" y="105" text-anchor="middle" fill="#1D4ED8" font-size="11">起点</text>
            <circle cx="180" cy="165" r="3" fill="#3b82f6" opacity="0.7"/>
            <circle cx="240" cy="190" r="3" fill="#3b82f6" opacity="0.5"/>
            <circle cx="300" cy="150" r="3" fill="#3b82f6" opacity="0.4"/>
            <circle cx="340" cy="95" r="3.5" fill="#22c55e"/>
            <text x="340" y="80" text-anchor="middle" fill="#15803D" font-size="11">最低点</text>
            <line x1="120" y1="120" x2="175" y2="160" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            <line x1="180" y1="165" x2="235" y2="185" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            <line x1="240" y1="190" x2="295" y2="155" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            <line x1="300" y1="150" x2="335" y2="100" stroke="#f59e0b" stroke-width="1.25" marker-end="url(#arrow4)"/>
            <text x="200" y="240" text-anchor="middle" fill="#B45309" font-size="11">每一步都沿「最陡下坡方向」走</text>
          </svg>
          <p class="figure-caption"><strong>图 4-1</strong> 梯度下降：蒙眼下山，每步沿最陡方向走，最终到达最低点（Loss最小）</p>
        </div>
        <h3>开场问题</h3>
        <p>神经网络训练的目标，是让「预测错误」（损失函数）尽可能小。假设损失函数是一个山谷，我们站在山坡上的某个位置，蒙着眼睛，怎么才能走到山谷的最低点？</p>

        <h3>最小方案：随机乱走</h3>
        <p>最朴素的想法：随便选一个方向走一步，如果变低了就继续，变高了就退回来换个方向。但这效率太低了——如果山谷有 100 万个参数维度，随机乱走可能要走几亿步才能到谷底。</p>

        <h3>发现不足：随机方向效率太低</h3>
        <p>随机乱走的问题在于：我们没有利用「山坡的形状」信息。其实，我们虽然蒙着眼睛，但能用脚感觉到脚下的坡度——哪个方向是上坡，哪个方向是下坡。如果能知道最陡的下坡方向，直接往那个方向走，效率会高得多。</p>

        <h3>迭代：梯度就是最陡的上坡方向</h3>
        <p><strong>梯度（Gradient）</strong>就是函数在某点的「最陡上坡方向」。它是一个向量，每个分量是函数对对应参数的偏导数。梯度指向函数值增长最快的方向。</p>
        <p>既然梯度指向上坡，那<strong>梯度的反方向</strong>就是最陡的下坡方向。要让损失变小，就往梯度的反方向走一步。这就是<strong>梯度下降（Gradient Descent）</strong>。</p>
        <div class="callout callout-tip">
          <div class="callout-title">用 y=x² 走一遍</div>
          <p style="margin:0 0 8px">假设损失函数是 y=x²，最低点在 x=0。我们站在 x=3 的位置。</p>
          <p style="margin:0 0 8px">梯度（导数）= 2x = 6，指向上坡（x增大的方向）。</p>
          <p style="margin:0 0 8px">往反方向走一步：x_new = x - 学习率 × 梯度 = 3 - 0.1×6 = 2.4</p>
          <p style="margin:0">再算梯度=4.8，再走一步：x=2.4-0.1×4.8=1.92……一步步接近0。</p>
        </div>

        <h3>梯度下降三步</h3>
        <p><strong>第一步</strong>：算出当前位置的梯度（每个参数的偏导数）。<br>
        <strong>第二步</strong>：沿梯度反方向走一步，步长 = 学习率 × 梯度。<br>
        <strong>第三步</strong>：重复，直到走到山谷最低点。</p>

        <h3>学习率：一步该迈多大</h3>
        <p>步长由<strong>学习率（Learning Rate）</strong>控制。这是训练中最重要的超参数之一：</p>
        <ul>
          <li><strong>学习率太小</strong>：走得慢，需要很多步才能收敛，训练时间长。</li>
          <li><strong>学习率太大</strong>：容易跳过最低点，甚至在山谷两边来回跳，最终发散（越走越高）。</li>
        </ul>
        <p>实际训练中常用<strong>学习率调度</strong>：先 Warmup（从0慢慢增大，避免初期梯度不稳定），再 Cosine Decay（按余弦曲线缓慢下降，快到谷底时步长变小）。类比开车：起步慢加速，快到目的地慢刹车。</p>

        <h3>从 SGD 到 Adam：优化器的演化</h3>
        <p>最朴素的梯度下降叫 SGD（随机梯度下降），每次只用一小批数据算梯度。但 SGD 有问题：在「平缓的山谷」里走得慢，在「陡峭的峡谷」里容易震荡。</p>
        <p>于是人们发明了各种优化器：</p>
        <ul>
          <li><strong>Momentum（动量）</strong>：给梯度加一个「惯性」，之前的梯度方向会影响当前步，减少震荡，加速收敛。像球从山坡滚下来，越滚越快。</li>
          <li><strong>Adam</strong>：结合了 Momentum（一阶矩）和梯度平方的移动平均（二阶矩），自动为每个参数调整学习率。是目前最常用的优化器，大模型训练几乎都用 AdamW（Adam + 权重衰减）。</li>
        </ul>

        <h3>真实模型中的梯度下降</h3>
        <p>真实模型有几百万个参数，流程是：前向传播算 loss → 反向传播算每个参数的梯度（下一章详细讲）→ 优化器更新参数。你不需要手算梯度，PyTorch 的 <span class="inline-code">backward()</span> 会自动算好。</p>

        <h3>总结</h3>
        <p>从「蒙眼怎么下山」出发，我们发现随机乱走效率低，于是利用坡度信息——梯度。梯度指向上坡，反方向就是下坡，往那边走就是梯度下降。学习率控制步长，优化器（Adam等）让走法更聪明。这就是神经网络训练的核心算法。</p>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手演示梯度下降
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run python labs/03_gradient.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">用 y=x² 亲手演示梯度下降，对比学习率太大和太小的区别。</p>
        </div>
        
        <h3>代码精读：03_gradient.py 核心</h3>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
          <pre><code>x = torch.tensor(3.0, requires_grad=True)  # 标记需要算梯度
y = x ** 2  # 前向：y = x²
y.backward()  # 反向：自动算 dy/dx
print(x.grad)  # 梯度 = 2x = 6.0
x.data -= lr * x.grad  # 梯度下降：往梯度反方向走</code></pre>
        </div>
        <p><code>requires_grad=True</code> 告诉 PyTorch 跟踪这个变量，<code>.backward()</code> 自动用链式法则算梯度，<code>x.grad</code> 就是算好的梯度值。</p>
<div class="code-ref">对应代码：labs/03_gradient.py</div>
      
        <figure style="margin:24px 0;text-align:center">
          <img src="../diagrams/gradient-descent.svg" alt="梯度下降动画" style="width:100%;max-width:820px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">动画：球沿损失曲线下山，接近谷底时梯度自动变小</figcaption>
        </figure>
        <p style="text-align:center;font-size:13px;margin-top:-8px"><a href="site/demos/gradient.html" target="_blank">打开梯度下降演示 →</a></p>

        <div class="callout callout-tip" style="margin-top:18px">
          <div class="callout-title">跑起来（对应实验）</div>
          <div class="code-block"><pre><code>uv run python labs/03_gradient.py
uv run python labs/22_optimizers.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">对比学习率、SGD/Momentum/Adam 的收敛差异。</p>
        </div>
        <div class="think-box exercise-box" id="exercises-ch4">
          <div class="think-box-title">练习</div>
          <ol>
            <li>学习率太大和太小分别会发生什么？</li>
            <li>梯度指向 loss 上升最快的方向，为什么参数更新要减去梯度？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>太大容易震荡甚至发散；太小收敛很慢，可能很久走不到谷底。</li>
              <li>因为我们要让 loss 下降，所以沿负梯度方向走：w ← w − lr × dL/dw。</li>
            </ol>
          </details>
        </div>
