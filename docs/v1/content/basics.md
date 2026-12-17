---
id: basics
order: 48
number: '49'
section: 基础补强
title: 基础卷
subtitle: 从向量到语言模型的 12 节补课
level: 选读
path: 先修
math_level: 2
code_level: 1
visual_min: 6
practice_min: 1
duration: 150
archetype: basics
format: markdown
prereq: []
objectives:
- 知道向量、矩阵、梯度、概率这四个概念各自解决什么问题
- 能手算一次点积、一次梯度更新、一次 softmax 与交叉熵
- 能说清从训练循环到语言模型的演进主线
objective_exercises:
- [1]
- [2]
- [3]

commands:
- uv run python labs/01_vector.py
- uv run python labs/04_probability.py
- uv run python labs/09_neural_network.py
labs:
- labs/01_vector.py
- labs/02_matrix.py
- labs/03_gradient.py
- labs/04_probability.py
- labs/05_neuron.py
- labs/06_activation.py
- labs/07_loss_function.py
- labs/08_backprop.py
- labs/09_neural_network.py
- labs/10_ngram.py
- labs/11_word_embedding.py
- labs/12_rnn_lstm.py
- labs/17_ffnn_lm.py
- labs/18_softmax.py
- labs/22_optimizers.py---

<section class="chapter" id="basic0">
    <div class="chapter-header">
      <span class="chapter-num">基础卷 · 选读补课</span>
      <h2>从向量到语言模型：12 节补课（选读）</h2>
    </div>
    <p><strong>这不是习题集</strong>，而是给基础薄弱读者的 12 节补课。主线读得动，可以直接从
      <a href="ch0.html#ch0">第 1 章</a>开始；如果读到向量、矩阵、梯度、神经网络时卡住，再回到这里按需补课。
      它和主线第 3–18 章内容对应，不要求按顺序全部学完。</p>
    <div class="callout callout-tip">
      <div class="callout-title">怎么用这 12 节</div>
      <p style="margin:0 0 8px">每节先读 3–5 分钟，再运行对应 lab；遇到公式就跟着手算一遍。
        小测答案折叠在题目下方，先自己写再展开。</p>
      <ol style="margin:0;padding-left:22px;line-height:1.9">
        <li><a href="#basic1">向量：计算机怎么表示「相似」</a></li>
        <li><a href="#basic2">向量运算：相似可以被计算</a></li>
        <li><a href="#basic3">矩阵与线性变换</a></li>
        <li><a href="#basic4">梯度与优化器</a></li>
        <li><a href="#basic5">概率与熵</a></li>
        <li><a href="#basic6">Softmax 与采样</a></li>
        <li><a href="#basic7">神经元与激活函数</a></li>
        <li><a href="#basic8">损失函数与反向传播</a></li>
        <li><a href="#basic9">训练循环</a></li>
        <li><a href="#basic10">语言模型三级跳</a></li>
        <li><a href="#basic11">对数与指数：loss 里的 log 从哪来</a></li>
        <li><a href="#basic12">命令行与 Python：第一次运行不慌</a></li>
      </ol>
    </div>
  </section>

<section class="chapter" id="basic1">
    <div class="chapter-header"><span class="chapter-num">基础 01</span><h2>向量：计算机怎么表示「相似」</h2></div>
    <p><strong>开场问题：</strong>计算机只认识数字，它怎么知道「猫」和「老虎」比「猫」和「金鱼」更像？</p>
    <p>把特征各打一个分，就得到一组数字——向量。例如猫 <span class="inline-code">[0.9, 0.1, 0.8]</span>、
      老虎 <span class="inline-code">[0.8, 0.0, 0.9]</span>、金鱼 <span class="inline-code">[0.0, 1.0, 0.1]</span>
      （毛茸茸、水生、会叫）。</p>
    <p><strong>算一遍：</strong>猫·老虎 = 0.72 + 0 + 0.72 = 1.44，余弦 ≈ 0.99；
      猫·金鱼 = 0 + 0.1 + 0.08 = 0.18，余弦 ≈ 0.15。夹角越小，语义越近。</p>
    <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
    <p><strong>你应该看到：</strong>「猫–老虎」的余弦相似度明显高于「猫–金鱼」；向量整体放大后余弦不变。</p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>把猫和老虎的向量同时乘以 10，余弦会变吗？欧氏距离会变吗？只放大猫的向量呢？</li></ol>
      <details><summary>参考答案</summary><p>同时放大两个向量：余弦不变（夹角不变），欧氏距离放大 10 倍。只放大猫的向量：余弦仍不变，但欧氏距离不是简单放大 10 倍，因为只有一端移动了。</p></details>
    </div>
  </section>

<section class="chapter" id="basic2">
    <div class="chapter-header"><span class="chapter-num">基础 02</span><h2>向量运算：相似可以被计算</h2></div>
    <p>点积 <span class="inline-code">a·b = Σaᵢbᵢ</span> 衡量方向一致性；余弦再除以长度；
      欧氏距离看两个点的位置差。</p>
    <p><strong>算一遍：</strong>a=[1,2]、b=[2,1]：点积 4，|a|=|b|=√5，余弦 0.8，欧氏距离 √2≈1.414。
      把 a 放大为 [2,4]，余弦仍是 0.8，距离变成 3。</p>
    <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
    <p><strong>关键理解：</strong>余弦管方向，欧氏距离管位置；词向量的「国王 − 男人 + 女人 ≈ 女王」就是方向运算。</p>
    <figure class="chart-figure" data-chart="vector-similarity" data-fallback="../diagrams/vector-similarity.svg">
      <div class="chart-stage" role="img" aria-label="三维坐标系里 7 种动物的词向量与它们的余弦相似度"></div>
      <noscript><img src="../diagrams/vector-similarity.svg" alt="静态回退图只画三个代表：猫与老虎方向几乎相同，猫与金鱼近乎垂直"></noscript>
      <figcaption>图 3-1　7 种动物词向量的「大小 / 凶猛 / 水生」三维视图（「会飞」维未画出；静态回退图只画三个代表）。猫与老虎余弦 0.997，猫与金鱼只有 0.0515——余弦只看方向。</figcaption>
    </figure>
    <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)"><a href="site/demos/vector-3d.html" target="_blank">打开三维向量演示（可拖拽旋转）→</a></p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>两个向量点积为 0 说明什么？</li></ol>
      <details><summary>参考答案</summary><p>夹角 90°，几何上没有共同方向，余弦相似度为 0。</p></details>
    </div>
  </section>

<section class="chapter" id="basic3">
    <div class="chapter-header"><span class="chapter-num">基础 03</span><h2>矩阵与线性变换</h2></div>
    <p>矩阵乘法把一整组数字变成另一组。例如 <span class="inline-code">[[2,0],[0,3]]</span>
      把单位正方形拉成 2×3 的矩形：横向 2 倍、纵向 3 倍。</p>
    <p><strong>算一遍：</strong>四个角 (0,0)(1,0)(1,1)(0,1) 变成 (0,0)(2,0)(2,3)(0,3)。</p>
    <p>神经网络的一层就是 <span class="inline-code">y = Wx + b</span>；W 的形状是（输出维度, 输入维度）。
      3 维输入、4 维输出时，W 有 12 个权重，b 有 4 个偏置。</p>
    <div class="code-block"><pre><code>uv run python labs/02_matrix.py</code></pre></div>
    <p><strong>关键理解：</strong>两层线性层叠起来仍是线性变换，必须加激活函数才能拟合非线性。</p>
    <figure class="chart-figure" data-chart="matrix-transform" data-fallback="../diagrams/matrix-transform.svg">
  <div class="chart-stage" role="img" aria-label="矩阵乘法的几何含义：线性变换把空间拉伸或旋转"></div>
  <noscript><img src="../diagrams/matrix-transform.svg" alt="矩阵乘法的几何含义：线性变换把空间拉伸或旋转"></noscript>
  <figcaption>图 4-1　矩阵乘法就是线性变换：单位方格被缩放矩阵拉成 2×3 的矩形，行列式 6 就是面积放大倍数。</figcaption>
</figure>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li><span class="inline-code">nn.Linear(768, 3072)</span> 有多少参数？</li></ol>
      <details><summary>参考答案</summary><p>768×3072 + 3072 = 2,362,368。</p></details>
    </div>
  </section>

<section class="chapter" id="basic4">
    <div class="chapter-header"><span class="chapter-num">基础 04</span><h2>梯度与优化器</h2></div>
    <p>梯度指向 loss 上升最快的方向，沿反方向走一小步：<span class="inline-code">w ← w − lr × dL/dw</span>。</p>
    <p><strong>算一遍：</strong>L(w) = (w−3)²，起点 w=0，lr=0.1：
      0 → 0.6 → 1.08 → 1.464 → … → 2.678（第 10 步），逐渐逼近 3。</p>
    <p>学习率太大跨过谷底，太小走不动；狭长山谷里 Momentum 会因惯性在陡峭方向过冲，SGD 单调收敛，Adam 自适应步长通常最快。</p>
    <figure class="chart-figure" data-chart="optimizer-comparison" data-fallback="../diagrams/optimizer-comparison.svg">
      <div class="chart-stage" role="img" aria-label="狭长山谷上 SGD、Momentum、Adam 三条优化轨迹的三维对比"></div>
      <noscript><img src="../diagrams/optimizer-comparison.svg" alt="SGD、Momentum 与 Adam 在狭长山谷上的收敛路径对比"></noscript>
      <figcaption>图 5-1　同一个起点 (9, 1)，三种优化器在狭长山谷 L=(x²+20y²)/2 上的轨迹。Momentum 在陡峭方向来回过冲，SGD 稳定下降，Adam 自适应步长收敛最快。</figcaption>
    </figure>
    <div class="code-block"><pre><code>uv run python labs/03_gradient.py
uv run python labs/22_optimizers.py</code></pre></div>
    <p><strong>你应该看到：</strong>SGD 震荡、Momentum 加速、Adam 通常最快；学习率过大时 loss 发散。</p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>学习率为 0 会怎样？</li></ol>
      <details><summary>参考答案</summary><p>参数永不更新，loss 保持不变。</p></details>
    </div>
  </section>

<section class="chapter" id="basic5">
    <div class="chapter-header"><span class="chapter-num">基础 05</span><h2>概率、熵与交叉熵</h2></div>
    <p>信息量 <span class="inline-code">I = −ln p</span>（nats）；熵是平均信息量。分布越平，熵越大。</p>
    <p><strong>算一遍：</strong>p=[0.7,0.2,0.1] 的熵 ≈ 0.802 nats；均匀分布 [1/3,1/3,1/3] 的熵 ≈ 1.099 nats；
      one-hot 熵为 0。</p>
    <p>交叉熵 <span class="inline-code">H(p,q) = −Σ p ln q</span>：正确答案概率 0.7 时 ≈0.357；
      只有 0.1 时 ≈2.303。困惑度 = exp(交叉熵)。</p>
    <div class="code-block"><pre><code>uv run python labs/04_probability.py</code></pre></div>
    <p><strong>关键理解：</strong>交叉熵只关心正确答案拿到了多少概率，所以适合训练分类/语言模型。</p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>交叉熵和困惑度是什么关系？</li></ol>
      <details><summary>参考答案</summary><p>困惑度 = exp(交叉熵)（自然对数）；交叉熵越低，困惑度越低。</p></details>
    </div>
  </section>

<section class="chapter" id="basic6">
    <div class="chapter-header"><span class="chapter-num">基础 06</span><h2>Softmax 与采样</h2></div>
    <p>Softmax 把任意分数变成概率：<span class="inline-code">pᵢ = exp(zᵢ) / Σexp(zⱼ)</span>。温度 T 控制锐度。</p>
    <p><strong>算一遍：</strong>z=[2,1,0.1,−1] → [63.8%, 23.5%, 9.5%, 3.2%]；
      T=0.5 时第一类升到 86.2%，T=2.0 时降到 45.1%。</p>
    <div class="code-block"><pre><code>uv run python labs/18_softmax.py</code></pre></div>
    <p><strong>交互：</strong><a href="site/demos/softmax.html" target="_blank">拖动温度滑块，实时看概率与交叉熵</a>。</p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>温度趋近 0 时输出趋近什么？</li></ol>
      <details><summary>参考答案</summary><p>趋近 one-hot，几乎全部概率给分数最高的类（贪心）。</p></details>
    </div>
  </section>

<section class="chapter" id="basic7">
    <div class="chapter-header"><span class="chapter-num">基础 07</span><h2>神经元与激活函数</h2></div>
    <p>神经元 = 加权求和 + 偏置 + 激活：<span class="inline-code">z = w·x + b，y = activation(z)</span>。</p>
    <p><strong>算一遍：</strong>w=[0.5,−0.2,0.1]，x=[2,1,3]，b=0.1 → z=1.2；
      ReLU=1.2，Sigmoid≈0.769，Tanh≈0.834。</p>
    <p>没有激活函数，深层网络仍等价于一层线性变换；ReLU/GELU/SiLU 提供非线性。</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/neuron-flow.svg" alt="一个神经元内部的数据流：加权求和、偏置与激活函数" style="width:100%;max-width:900px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">神经元内部：加权求和 → 加偏置 → 过激活函数</figcaption>
        </figure>
    <div class="code-block"><pre><code>uv run python labs/05_neuron.py
uv run python labs/06_activation.py</code></pre></div>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>为什么 ReLU 能让网络拟合非线性函数？</li></ol>
      <details><summary>参考答案</summary><p>它在 0 处折弯，多个折弯叠加可以逼近分段线性函数。</p></details>
    </div>
  </section>

<section class="chapter" id="basic8">
    <div class="chapter-header"><span class="chapter-num">基础 08</span><h2>损失函数与反向传播</h2></div>
    <p>损失给出标量；反向传播用链式法则从输出往回求每个参数的梯度。</p>
    <p><strong>算一遍：</strong>ŷ=wx，x=1，y=2，w=1，平方损失 L=(1−2)²=1；
      dL/dw=2(ŷ−y)x=−2；lr=0.1 时 w 更新到 1.2，L 降到 0.64。</p>
    <div class="code-block"><pre><code>uv run python labs/07_loss_function.py
uv run python labs/08_backprop.py</code></pre></div>
    <p><strong>关键理解：</strong>深层网络里梯度要连乘很多次，容易消失/爆炸——残差、LayerNorm、梯度裁剪就是为此而生。</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/backprop-flow.svg" alt="前向传播与反向传播：信号向前、梯度反向" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">反向传播：损失从后往前，梯度沿着计算图逐层回传</figcaption>
        </figure>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>梯度消失的本质原因是什么？</li></ol>
      <details><summary>参考答案</summary><p>链式法则连乘，每层导数都小于 1 时指数级趋近 0。</p></details>
    </div>
  </section>

<section class="chapter" id="basic9">
    <div class="chapter-header"><span class="chapter-num">基础 09</span><h2>把零件装起来：训练循环</h2></div>
    <p>四步循环：前向传播 → 计算 loss → 反向传播 → 优化器更新。</p>
    <p><strong>算一遍：</strong>1000 条样本、batch=32 → 每 epoch 32 步；10 epoch = 320 次更新。
      显存只够 micro=8 时，梯度累积 4 步即可等效 batch=32。</p>
    <div class="code-block"><pre><code>uv run python labs/09_neural_network.py</code></pre></div>
    <p><strong>你应该看到：</strong>loss 从大变小，参数逐渐逼近目标 y=2x+1。</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/training-loop.svg" alt="训练循环：前向传播、算损失、反向传播、优化器更新" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">训练循环四步：前向传播 → 算 loss → 反向传播 → 更新参数</figcaption>
        </figure>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>梯度累积为什么能用小显存模拟大 batch？</li></ol>
      <details><summary>参考答案</summary><p>累加多个 micro-batch 的梯度再更新一次；峰值显存只按一个 micro-batch 算。</p></details>
    </div>
  </section>

<section class="chapter" id="basic10">
    <div class="chapter-header"><span class="chapter-num">基础 10</span><h2>语言模型三级跳：N-gram → 词向量 → FFNN → RNN/LSTM</h2></div>
    <p><strong>N-gram：</strong>P(你|我 爱)=30/100=0.3；没见过的组合概率为 0——这就是稀疏灾难。</p>
    <p><strong>词向量 + FFNN：</strong>用连续向量和神经网络缓解稀疏。</p>
    <p><strong>RNN/LSTM：</strong>h_t = tanh(Wx_t + Uh_{t-1})；LSTM 用遗忘门、输入门、输出门控制记忆。</p>
    <div class="code-block"><pre><code>uv run python labs/10_ngram.py
uv run python labs/11_word_embedding.py
uv run python labs/17_ffnn_lm.py
uv run python labs/12_rnn_lstm.py</code></pre></div>
    <p><strong>关键理解：</strong>RNN/LSTM 仍难并行、长距离会衰减——注意力与 Transformer 正是下一站。</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/model-evolution.svg" alt="语言模型演进的七个里程碑：N-gram、词向量、FFNN、RNN、LSTM、注意力与 Transformer" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">语言模型的七阶段：N-gram → 词向量 → FFNN LM → RNN → LSTM → 注意力 → Transformer</figcaption>
        </figure>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>N-gram 的稀疏灾难具体指什么？</li></ol>
      <details><summary>参考答案</summary><p>组合数量随 n 指数增长，绝大多数组合没在语料中出现，条件概率为 0。</p></details>
    </div>
  </section>

<section class="chapter" id="basic11">
    <div class="chapter-header"><span class="chapter-num">基础 11</span><h2>对数与指数：loss 里的 log 从哪来</h2></div>
    <p><strong>开场问题：</strong>模型给正确答案 0.2 的概率，为什么 loss 是 1.61，而不是 0.8？</p>
    <p><strong>30 秒直觉：</strong>概率越接近 0，惩罚应该涨得越快。log 正好有这种“越靠近 0，跌得越狠”的形状。</p>
    <p>对数是指数的逆运算：<span class="inline-code">log(1)=0</span>、<span class="inline-code">log(0.5)≈−0.693</span>、
      <span class="inline-code">log(0.2)≈−1.609</span>。交叉熵取负号，把负值翻成正的损失：
      <span class="inline-code">loss = −log(p)</span>。</p>
    <p><strong>算一遍：</strong>p=0.9 → loss≈0.105；p=0.5 → 0.693；p=0.2 → 1.609；p=0.01 → 4.605。
      概率从 0.9 掉到 0.2，loss 从 0.1 涨到 1.6，涨了约 15 倍。</p>
    <div class="code-block"><pre><code>uv run python labs/04_probability.py</code></pre></div>
    <p><strong>你应该看到：</strong>脚本打印不同概率对应的交叉熵；概率越低，loss 越大，且不是直线增长。</p>
    <p><strong>常见误会：</strong>“loss 是错误率”。不是。loss 是模型给正确答案的概率取负对数；概率 0.2 的 loss 1.61，
      并不表示“80% 的样本错了”。</p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>模型给正确答案的概率从 0.5 提到 0.9，loss 降低多少？</li></ol>
      <details><summary>参考答案</summary><p>−log(0.5)≈0.693，−log(0.9)≈0.105，降低约 0.588。</p></details>
    </div>
  </section>

<section class="chapter" id="basic12">
    <div class="chapter-header"><span class="chapter-num">基础 12</span><h2>命令行与 Python：第一次运行不慌</h2></div>
    <p><strong>开场问题：</strong>教程里的命令看起来像天书，敲错一个字符就报错，怎么开始？</p>
    <p><strong>30 秒直觉：</strong>命令行就是“用文字告诉电脑进哪个文件夹、运行哪个文件”。先认三件事：当前目录、命令、参数。</p>
    <p>在项目根目录打开终端，先确认位置：</p>
    <div class="code-block"><pre><code>pwd
ls</code></pre></div>
    <p><strong>你应该看到：</strong>`pwd` 打印以 `MiniLLM-Lab` 结尾的路径；`ls` 列出 `labs/`、`docs/`、`pyproject.toml`。
      Windows 命令提示符里等价的是 `cd` 和 `dir`。</p>
    <p>运行一个最小 Python 文件：</p>
    <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
    <p><strong>你应该看到：</strong>终端先打印“猫–老虎”和“猫–金鱼”的相似度，最后以退出码 0 结束。
      没有看到数字、只看到红色报错，就先读最后一行：`ModuleNotFoundError` 多半是没在项目根目录；
      `command not found` 多半是 `uv` 没装好。</p>
    <p>Python 最小语法只看三行：变量、列表、循环。</p>
    <div class="code-block"><pre><code>scores = [0.9, 0.1, 0.8]
total = sum(scores)
for s in scores:
    print(s, s / total)</code></pre></div>
    <p><strong>你应该看到：</strong>三行小数，每行是“原分数 + 它占三数之和的比例”。</p>
    <div class="think-box"><div class="think-box-title">小测</div>
      <ol><li>命令报 `No such file or directory`，第一步先检查什么？</li></ol>
      <details><summary>参考答案</summary><p>先检查当前目录是不是项目根目录，再看文件名和相对路径是否拼错。</p></details>
    </div>
  </section>

## 本章知识卡

### 卡 1：向量到底是什么

- **问题**：向量到底是什么？
- **30 秒直觉**：像给对象列一张特征清单，每个特征一个数字。
- **看图**：图 3-1。先找输入、输出和结论，再读图注。
- **手算/演示**：给猫写 4 个特征数，组成一个 4 维向量。
- **一句话定义**：向量是一串有序数字，可表示位置、方向或特征。
- **常见误会**：把向量当成“一列数”而不是“特征点”。
- **检查题**：能解释“猫和老虎比猫和金鱼更像”是用哪种计算得到的，以及为什么要先归一化。

### 卡 2：矩阵乘法怎么手算

- **问题**：矩阵乘法怎么手算？
- **30 秒直觉**：行和列配对，乘完相加，像点菜逐项结账。
- **看图**：图 4-1。先找输入、输出和结论，再读图注。
- **手算/演示**：手算 [[1,2],[3,4]]×[[1,0],[0,1]]。
- **一句话定义**：结果第 i 行第 j 列等于左矩阵第 i 行与右矩阵第 j 列的点积。
- **常见误会**：梯度步长凭感觉设。
- **检查题**：能手算一次 `w ← w − lr × dL/dw`，并说出 lr 过大和过小时 loss 曲线分别长什么样。

### 卡 3：梯度下降怎么走一步

- **问题**：梯度下降怎么走一步？
- **30 秒直觉**：站在山坡上，朝最陡的下坡方向迈一小步。
- **看图**：图 5-1。先找输入、输出和结论，再读图注。
- **手算/演示**：w=2，梯度 1.5，学习率 0.1，算新 w。
- **一句话定义**：新参数等于旧参数减去学习率乘梯度。
- **常见误会**：只看最终 loss，不看每一步的方向。
- **检查题**：能说清交叉熵为什么在“自信且错误”时惩罚更重。

### 卡 4：softmax 怎么手算

- **问题**：softmax 怎么手算？
- **30 秒直觉**：把三个分数变成三张支持率票，总票数固定为 1。
- **看图**：看本章对应小节的第一张图；若没有图，就看正文的手算表。
- **手算/演示**：对 (1,1,1) 算 softmax，结果应为三等分。
- **一句话定义**：先指数化，再除以总和。
- **常见误会**：把 softmax 输出当成置信度直接用。
- **检查题**：能画出“前向算 loss → 反向算梯度 → 更新参数 → 下一轮”的完整训练循环。

### 卡 5：一个神经元怎么算

- **问题**：一个神经元怎么算？
- **30 秒直觉**：输入乘权重相加，再加偏置，最后过激活。
- **看图**：看本章对应小节的第一张图；若没有图，就看正文的手算表。
- **手算/演示**：x=(1,2)，w=(0.5,0.3)，b=0，算加权和。
- **一句话定义**：输出等于激活函数作用于 w·x+b。
- **常见误会**：把向量当成“一列数”而不是“特征点”。
- **检查题**：能解释“猫和老虎比猫和金鱼更像”是用哪种计算得到的，以及为什么要先归一化。

### 卡 6：反向传播怎么传责任

- **问题**：反向传播怎么传责任？
- **30 秒直觉**：最后错多少，按每层影响比例往回摊。
- **看图**：看本章对应小节的第一张图；若没有图，就看正文的手算表。
- **手算/演示**：若输出梯度 0.5，中间层导数 2，算前一层梯度。
- **一句话定义**：用链式法则从 loss 向前逐层计算梯度。
- **常见误会**：梯度步长凭感觉设。
- **检查题**：能手算一次 `w ← w − lr × dL/dw`，并说出 lr 过大和过小时 loss 曲线分别长什么样。

## 本章术语卡

- **向量**：一串有序数字，可表示方向、位置或特征；解决：把对象变成可计算的坐标。
- **矩阵**：按行列排布的数字表，可看作线性变换；解决：批量做坐标变换。
- **梯度**：函数上升最快的方向；解决：告诉参数往哪边调。
- **Softmax**：把一组分数变成概率分布；解决：多分类输出归一化。
- **反向传播**：从损失往回算每个参数的梯度；解决：让参数能被更新。

## 总结

这 12 节按“向量 → 矩阵 → 梯度 → 概率 → 神经元 → 激活 → 损失 → 反向传播 → 训练循环 → 语言模型 → 对数 → 命令行”的顺序，把主线教程默认你已具备的数学与操作直觉补齐。补课的目的不是记住公式，而是让你在主线遇到“为什么这里要归一化”“为什么这一步要停下来”时，能立刻回到对应的实验室重看一遍数字。补完后请直接进入主线第 3 章。

<figure class="chart-figure" data-chart="gradient-accumulation" data-fallback="../diagrams/gradient-accumulation.svg">
  <div class="chart-stage" role="img" aria-label="梯度累积：4 个 micro-batch 累加后统一 step；lab 里 micro=1、等效 batch=4"></div>
  <noscript><img src="../diagrams/gradient-accumulation.svg" alt="梯度累积：4 个 micro-batch 累加后统一 step；lab 里 micro=1、等效 batch=4"></noscript>
  <figcaption>图 11-1　梯度累积：4 个 micro-batch 的梯度加总，与一次性大 batch 完全一致（最大差 0）。</figcaption>
</figure>

## 常见错误

- **把向量当成“一列数”而不是“特征点”**。向量的方向表示语义，长度只表示强度；做相似度比较前要先归一化，否则长向量天然“更相似”。
- **梯度步长凭感觉设**。步长过大 loss 会震荡甚至发散，过小则几乎不动；先固定一个能收敛的步长，再往上调或往下调观察曲线。
- **只看最终 loss，不看每一步的方向**。loss 变大时通常是梯度方向反了或步长过大，而不是“模型不行”。
- **把 softmax 输出当成置信度直接用**。它是相对大小，没有校准；换一批数据同样的 logits 可能对应完全不同的实际概率。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能解释“猫和老虎比猫和金鱼更像”是用哪种计算得到的，以及为什么要先归一化；
- [ ] 能手算一次 `w ← w − lr × dL/dw`，并说出 lr 过大和过小时 loss 曲线分别长什么样；
- [ ] 能说清交叉熵为什么在“自信且错误”时惩罚更重；
- [ ] 能画出“前向算 loss → 反向算梯度 → 更新参数 → 下一轮”的完整训练循环。

<div class="think-box exercise-box" id="exercises-basics">
<div class="think-box-title">练习</div>
          <ol>
            <li>向量 [0.9, 0.1, 0.8] 和 [0.8, 0.0, 0.9] 的点积是多少？如果其中一个向量整体乘以 10，点积会变成多少？</li>
            <li>模型预测「猫」的概率是 0.2，交叉熵 loss 是多少？如果概率升到 0.9，loss 会变大还是变小？</li>
            <li>运行 `uv run python labs/09_neural_network.py`，把训练步数从 100 改成 10，记录最终 weight 与目标 2.0 的差距，并解释差距变大的原因。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>点积 = 0.9×0.8 + 0.1×0.0 + 0.8×0.9 = 1.44。向量整体乘 10 后点积乘 100，变成 144。这说明原始点积会被向量长度污染，所以比较语义相似度要用余弦相似度。</li>
              <li>loss = −log(0.2) ≈ 1.61。概率升到 0.9 时 loss = −log(0.9) ≈ 0.105，变小了。交叉熵惩罚的是“给正确答案的概率太低”，概率越高 loss 越低。</li>
              <li>步数从 100 减到 10，参数还没走完梯度下降的路程，weight 会明显偏离 2.0（例如 1.9 附近）。梯度下降是逐步逼近的过程，步数不足就等于没训练完，不是模型结构有问题。</li></ol>
          </details>
        </div>
