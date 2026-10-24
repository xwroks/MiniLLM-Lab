---
id: ch9
order: 9
number: 09
section: 神经网络
title: 反向传播
subtitle: 输出层的错怎样追到第一层
level: 核心
duration: 30
prereq:
- ch8
source: v1/02-nn.html
labs:
- labs/08_backprop.py
---

<div class="figure">
          <svg viewBox="0 0 650 220" xmlns="http://www.w3.org/2000/svg">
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
            <path d="M 500 135 Q 450 180 400 135" fill="none" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#arrow9r)"/>
            <path d="M 360 135 Q 300 180 240 135" fill="none" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#arrow9r)"/>
            <path d="M 200 135 Q 140 180 100 175" fill="none" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#arrow9r)"/>
            <text x="300" y="200" text-anchor="middle" fill="#5A6172" font-size="11">前向传播（蓝）：x→z→y→L &#160;&#160; 反向传播（红虚线）：∂L/∂w 逐层传回</text>
          </svg>
          <p class="figure-caption"><strong>图 9-1</strong> 计算图与反向传播：前向算输出和损失，反向用链式法则把梯度逐层传回，更新每个参数</p>
        </div>
        <h3>开场问题</h3>
        <p>梯度下降需要知道每个参数的梯度——损失对这个参数的偏导数。但神经网络有几百万个参数，层层嵌套，怎么高效地算出所有梯度？一个输出层的错误，怎么「反推」到第一层的某个权重，告诉它该负多大责任？</p>

        <h3>最小方案：每个参数都手动算偏导</h3>
        <p>最朴素的想法：对每个参数，用定义算偏导——把参数加一个很小的ε，看损失变了多少，除以ε。但这要做几百万次前向传播，每次都要跑一遍整个网络，慢到根本不可行。</p>

        <h3>发现不足：数值微分太慢</h3>
        <p>一个有100万参数的网络，用数值微分算梯度要跑100万次前向传播。每次前向传播可能要几秒，那算一次梯度就要几十天。我们需要一个更聪明的方法，一次就能算出所有参数的梯度。</p>

        <h3>迭代：链式法则 + 反向传播</h3>
        <p>微积分里有个<strong>链式法则</strong>：复合函数的导数等于各层导数的乘积。神经网络就是一个巨大的复合函数，所以可以用链式法则从后往前逐层算梯度——这就是<strong>反向传播（Backpropagation）</strong>。</p>

        <h3>反向传播的两步</h3>
        <p><strong>第一步：前向传播</strong>。从输入到输出，逐层计算，保存每一层的中间结果（激活值、加权和等）。最后算出损失。</p>
        <p><strong>第二步：反向传播</strong>。从输出层开始，先算损失对输出的梯度，然后用链式法则逐层往前传。每一层利用后一层传来的梯度和本层保存的中间结果，算出本层参数的梯度，再把梯度传给前一层。</p>
        <div class="callout callout-tip">
          <div class="callout-title">用一个两层网络走一遍</div>
          <p style="margin:0 0 8px">网络：输入x → 隐藏层h=σ(W1·x+b1) → 输出y=W2·h+b2 → 损失L</p>
          <p style="margin:0 0 8px">前向：算出h和y，保存下来。算出L。</p>
          <p style="margin:0 0 8px">反向：先算∂L/∂y，再算∂L/∂W2 = ∂L/∂y · h^T，∂L/∂h = W2^T · ∂L/∂y</p>
          <p style="margin:0">再算∂L/∂W1 = ∂L/∂h · σ'(W1·x+b1) · x^T。一次前向+一次反向，所有梯度都算好了。</p>
        </div>

        <h3>为什么叫「反向」</h3>
        <p>因为梯度的计算方向和数据流方向相反。数据从输入流向输出（前向），梯度从输出流向输入（反向）。每一层的梯度都依赖后一层的梯度，所以必须从后往前算。</p>

        <h3>梯度消失和梯度爆炸</h3>
        <p>反向传播把梯度层层相乘。如果每层的梯度都小于1，乘几十层后梯度就趋近于0——<strong>梯度消失</strong>，前面的层学不到东西。如果每层梯度都大于1，乘几十层后梯度就爆炸——<strong>梯度爆炸</strong>，训练不稳定。这就是为什么深层网络需要残差连接、LayerNorm、好的初始化等技术来保证梯度顺畅传递（Transformer章节详细讲）。</p>

        <h3>PyTorch 自动帮你做</h3>
        <p>你不需要手动推导反向传播。PyTorch 的 <span class="inline-code">autograd</span> 会自动记录计算图，调用 <span class="inline-code">loss.backward()</span> 时自动用链式法则算出所有参数的梯度。你只需要定义前向传播，反向传播是免费的。</p>

        <h3>总结</h3>
        <p>从「怎么高效算几百万个梯度」出发，我们发现数值微分太慢，于是用链式法则从后往前逐层算——反向传播。一次前向保存中间结果，一次反向算出所有梯度。这是神经网络训练的核心算法，也是深度学习能工作的基础。</p>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手实现反向传播
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run python labs/08_backprop.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">不使用PyTorch的autograd，亲手实现一个两层网络的前向和反向传播，理解梯度怎么流动。</p>
        </div>
        
        <h3>代码精读：08_backprop.py 核心</h3>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
          <pre><code>x = torch.tensor(2.0, requires_grad=True)
g = 2 * x + 1  # 中间函数
y = g ** 2  # 最终输出
y.backward()  # 反向传播：dy/dx = dy/dg × dg/dx = 2g × 2 = 10
print(x.grad)  # 10.0（链式法则自动完成）</code></pre>
        </div>
        <p>链式法则：<code>dy/dx = dy/dg × dg/dx</code>。PyTorch 的 <code>.backward()</code> 自动从输出层往回算，每层的梯度都能精确算出，不需要手动推导。</p>
<div class="code-ref">对应代码：labs/08_backprop.py</div>

        <hr class="section-divider">

        <h3>链式法则</h3>
        <p>如果 y = f(g(x))，那么 dy/dx = dy/dg × dg/dx。梯度像接力棒一样，从输出一层层传回输入。</p>
        <div class="callout">
          <strong>对应实验：</strong><span class="inline-code">labs/08_backprop.py</span>——手算一个两层网络的梯度，验证和 PyTorch 结果一致。
        </div>

        <h3>为什么叫反向传播？</h3>
        <p>前向传播：输入 → 层1 → 层2 → loss（从输入到输出）。<br>
        反向传播：loss → 层2梯度 → 层1梯度（从输出往回传）。</p>
        <p>每一层只需要：记住前向时的输入和输出，收到后面传来的梯度，用链式法则算出自己参数的梯度，再把梯度继续往前传。</p>

        <h3>PyTorch 自动求导</h3>
        <p>你不需要手算梯度！只要设置 <span class="inline-code">requires_grad=True</span>，前向传播算出 loss，调用 <span class="inline-code">loss.backward()</span>，所有参数的 <span class="inline-code">.grad</span> 就自动填好了。优化器会读取梯度并更新参数。</p>

      
        <div class="callout callout-tip" style="margin-top:18px">
          <div class="callout-title">跑起来（对应实验）</div>
          <div class="code-block"><pre><code>uv run python labs/08_backprop.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">手算梯度并与 PyTorch autograd 对照。</p>
        </div>
        <div class="think-box exercise-box" id="exercises-ch9">
          <div class="think-box-title">练习</div>
          <ol>
            <li>链式法则在反向传播中起什么作用？为什么前向时要保存中间激活？</li>
            <li>PyTorch 里 loss.backward() 之后参数的 .grad 是什么？为什么每轮更新前要 zero_grad()？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>反向传播用链式法则把输出层的误差逐层乘回各层参数；保存前向激活是为了计算每层梯度时直接复用。</li>
              <li>.grad 是 loss 对该参数的梯度；PyTorch 默认累加梯度，不清零会把上一轮的梯度也加进来。</li>
            </ol>
          </details>
        </div>
