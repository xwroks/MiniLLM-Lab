---
id: ch5
order: 5
number: '05'
section: 数学基础
title: 概率与交叉熵
subtitle: 模型输出为什么能当概率
level: 入门
duration: 25
prereq:
- ch4
source: v1/01-math.html
labs:
- labs/04_probability.py
- labs/18_softmax.py
---

<div class="callout callout-tip">
          <div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic5">基础卷 B5：概率与熵</a> 和 <a href="basics.html#basic6">B6：Softmax</a>，补一下概率直觉再回来。</p>
        </div>

        
        <div class="figure">
          <svg viewBox="0 0 650 250" xmlns="http://www.w3.org/2000/svg">
            <line x1="60" y1="200" x2="560" y2="200" stroke="#5A6172" stroke-width="1.5"/>
            <line x1="60" y1="200" x2="60" y2="30" stroke="#5A6172" stroke-width="1.5"/>
            <text x="640" y="205" text-anchor="end" fill="#5A6172" font-size="11">分数</text>
            <text x="40" y="25" fill="#5A6172" font-size="11">概率</text>
            <path d="M 60 195 Q 200 190 300 170 Q 400 120 500 50 Q 540 30 560 25" fill="none" stroke="#06b6d4" stroke-width="2.5"/>
            <text x="450" y="60" fill="#0E7490" font-size="12">Softmax</text>
            <line x1="60" y1="180" x2="560" y2="180" stroke="#3b82f6" stroke-width="1.5" stroke-dasharray="4,3"/>
            <text x="640" y="185" text-anchor="end" fill="#1D4ED8" font-size="10">线性归一化</text>
            <circle cx="300" cy="170" r="4" fill="#06b6d4"/>
            <text x="310" y="165" fill="#0E7490" font-size="10">分数=0 → 概率≈0.3</text>
            <circle cx="500" cy="50" r="4" fill="#06b6d4"/>
            <text x="430" y="40" fill="#0E7490" font-size="10">分数大 → 概率接近1</text>
            <text x="300" y="235" text-anchor="middle" fill="#5A6172" font-size="11">Softmax 把分数「拉大差距」：大的更大，小的更小</text>
          </svg>
          <p class="figure-caption"><strong>图 5-1</strong> Softmax vs 线性归一化：Softmax 用指数函数放大差距，让「最可能的词」概率突出</p>
        </div>
        <h3>开场问题</h3>
        <p>大模型预测下一个词时，输出的不是「一个词」，而是词表里每个词的一个分数。这些分数有大有小，可能是负数，加起来也不等于1。但我们常说「模型认为下一个词是『苹果』的概率是30%」——分数是怎么变成概率的？「预测错了」又怎么变成一个可以优化的数字？</p>

        <h3>最小方案：分数最高的就是答案</h3>
        <p>最朴素的想法：哪个词的分数最高，就预测哪个词。训练时，如果最高分的词是正确答案，就算对；否则就算错。</p>

        <h3>发现不足：只有「对/错」，没有「错得多离谱」</h3>
        <p>这种方案有两个问题：第一，只有对和错两种状态，无法区分「差一点就对了」和「完全离谱」——模型不知道该往哪个方向调整。第二，不可导——「选最高分」这个操作无法用梯度下降优化（梯度是0或不存在）。我们需要一个平滑的、可导的指标，来衡量「预测得有多好」。</p>

        <h3>迭代第一步：Softmax 把分数变成概率</h3>
        <p><strong>Softmax</strong>把任意分数变成加起来等于1的概率。公式很简单：每个分数取指数，再除以所有指数之和。</p>
        <div class="callout callout-tip">
          <div class="callout-title">手算 Softmax</div>
          <p style="margin:0 0 8px">假设三个词的分数是 [2.0, 1.0, 0.0]</p>
          <p style="margin:0 0 8px">取指数：[e², e¹, e⁰] = [7.39, 2.72, 1.00]</p>
          <p style="margin:0 0 8px">求和：7.39+2.72+1.00 = 11.11</p>
          <p style="margin:0">概率：[7.39/11.11, 2.72/11.11, 1.00/11.11] = [66.5%, 24.5%, 9.0%]</p>
        </div>
        <p style="margin-top:12px">Softmax 的直觉：分数高的词概率大，分数低的词概率小，但都有机会。而且指数函数会放大差距——分数差一点，概率可能差很多。这让模型更「自信」地选择正确答案。</p>

        <h3>迭代第二步：交叉熵衡量「预测得有多好」</h3>
        <p>有了概率，怎么衡量预测得好不好？<strong>交叉熵损失（Cross-Entropy Loss）</strong>的公式很简单：<span class="inline-code">loss = -log(正确答案的概率)</span>。</p>
        <div class="callout callout-tip">
          <div class="callout-title">数字感受一下</div>
          <p style="margin:0 0 8px">正确答案概率 1.0 → loss = -log(1.0) = 0（完美预测，没有损失）</p>
          <p style="margin:0 0 8px">正确答案概率 0.5 → loss = -log(0.5) = 0.69（一般，还有提升空间）</p>
          <p style="margin:0 0 8px">正确答案概率 0.1 → loss = -log(0.1) = 2.30（比较差）</p>
          <p style="margin:0">正确答案概率 0.01 → loss = -log(0.01) = 4.61（非常差，需要大幅调整）</p>
        </div>
        <p style="margin-top:12px">交叉熵的直觉：模型对正确答案越有信心（概率越高），损失越小；越没信心，损失越大。而且 -log 函数在概率接近0时会急剧增大，给模型强烈的信号「你错得很离谱，赶紧改」。</p>

        <h3>为什么用交叉熵而不是其他指标</h3>
        <p>交叉熵不是随便选的，它有深刻的概率论基础。从最大似然估计出发：我们希望模型分配给正确答案的概率最大，等价于最小化 -log(正确答案概率)。这就是交叉熵。它天然适合分类问题，而且梯度形式简单（预测概率 - 真实概率），计算高效。</p>

        <h3>从频率到概率：一个历史脉络</h3>
        <p>最早人们用「频率」来估计概率——抛硬币100次，正面60次，就说正面概率是0.6。但语言模型不可能把所有句子都数一遍（组合太多了），于是用模型来「估计」概率。Softmax把模型输出变成合理的概率分布，交叉熵衡量这个分布和真实分布的差距。训练就是不断缩小这个差距。</p>

        <h3>总结</h3>
        <p>从「分数怎么变成概率」和「怎么衡量预测好坏」出发，我们发明了 Softmax（把分数变成概率）和交叉熵（衡量预测和真实的差距）。大模型的训练目标就是最小化交叉熵——让模型给正确答案分配尽可能高的概率。</p>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：手算 Softmax 和交叉熵
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run python labs/04_probability.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">手算 Softmax 和交叉熵，对比好预测和差预测的损失。</p>
        </div>
        
        <h3>代码精读：04_probability.py 核心</h3>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
          <pre><code>logits = torch.tensor([2.5, 1.0, 0.5, 3.0, -1.0])  # 模型原始输出
probs = torch.softmax(logits, dim=0)  # Softmax：分数变概率，总和=1
loss = torch.nn.functional.cross_entropy(logits, target)  # 交叉熵损失</code></pre>
        </div>
        <p><code>softmax</code> 把任意分数变成概率（0-1之间，总和=1），<code>cross_entropy</code> 衡量预测概率和真实答案的差距——正确答案概率越低，loss 越大。</p>
<div class="code-ref">对应代码：labs/04_probability.py</div>
      
        <div class="callout callout-tip" style="margin-top:18px">
          <div class="callout-title">跑起来（对应实验）</div>
          <div class="code-block"><pre><code>uv run python labs/04_probability.py
uv run python labs/18_softmax.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">看熵、交叉熵、温度与采样的变化。</p>
        </div>
        <div class="think-box exercise-box" id="exercises-ch5">
          <div class="think-box-title">练习</div>
          <ol>
            <li>交叉熵、熵和 KL 散度是什么关系？为什么正确类概率越低，loss 越大？</li>
            <li>Softmax 为什么要先减去最大值？温度 T 变大或变小分别有什么效果？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>交叉熵 = 熵 + KL 散度；正确类概率 p 越低，−log p 越大，所以 loss 越大。</li>
              <li>减去最大值是为了防止 exp 溢出，数值更稳定；T 变小分布更尖（更确定），T 变大分布更平（更随机）。</li>
            </ol>
          </details>
        </div>
