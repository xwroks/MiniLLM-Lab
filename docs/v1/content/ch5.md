---
id: ch5
order: 5
number: '06'
section: 数学基础
title: 概率与交叉熵（Cross-Entropy）：输出怎样当概率
nav_title: 概率与交叉熵
subtitle: 从 Softmax 分数到交叉熵损失
level: 入门
path: 主线
math_level: 3
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch4
objectives:
- 能写出 Softmax 和Cross-Entropy公式，并说清正确类概率越低 Loss 为什么越大
- 知道 Softmax 为什么要先减去最大值
- 能说清温度 T 如何改变概率分布
objective_exercises:
- [1]
- [2]
- [2]

labs:
- labs/04_probability.py
- labs/18_softmax.py
commands:
- uv run python labs/04_probability.py
- uv run python labs/18_softmax.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic5">基础卷 5：概率与熵</a> 和 <a href="basics.html#basic6">基础卷 6：Softmax</a>，补一下概率直觉再回来。</p>
        </div>

        
<figure class="chart-figure" data-chart="softmax-crossentropy" data-fallback="../diagrams/softmax-crossentropy.svg">
  <div class="chart-stage" role="img" aria-label="分数经 Softmax 变成概率，再取正确答案的概率算Cross-Entropy Loss"></div>
  <noscript><img src="../diagrams/softmax-crossentropy.svg" alt="分数经 Softmax 变成概率，再取正确答案的概率算Cross-Entropy Loss"></noscript>
  <figcaption>图 6-1　Logits 经 Softmax 变成和为 1 的概率，再取正确类的概率算Cross-Entropy −log p：0.6381 对应 0.4493 的Loss。本图用 labs/18_softmax.py 的四词 Logits=[2.0, 1.0, 0.1, −1.0] 演示；下方代码精读用 labs/04_probability.py 的另一组五词 Logits，数字不同但计算方式相同。</figcaption>
</figure>
        
### 开场问题

        
大模型预测下一个词时，输出的不是「一个词」，而是Vocabulary里每个词的一个分数。这些分数有大有小，可能是负数，加起来也不等于1。但我们常说「模型认为下一个词是『苹果』的概率是30%」——分数是怎么变成概率的？「预测错了」又怎么变成一个可以优化的数字？

        
### 最小方案：分数最高的就是答案

        
最朴素的想法：哪个词的分数最高，就预测哪个词。训练时，如果最高分的词是正确答案，就算对；否则就算错。

        
### 发现不足：只有「对/错」，没有「错得多离谱」

        
这种方案有两个问题：第一，只有对和错两种状态，无法区分「差一点就对了」和「完全离谱」——模型不知道该往哪个方向调整。第二，不可导——「选最高分」这个操作无法用Gradient Descent优化（Gradient是0或不存在）。我们需要一个平滑的、可导的指标，来衡量「预测得有多好」。

        
### 迭代第一步：Softmax 把分数变成概率

        
**Softmax**把任意分数变成加起来等于1的概率。公式很简单：每个分数取指数，再除以所有指数之和。

<div class="callout callout-tip">
<div class="callout-title">手算 Softmax</div>
          <p style="margin:0 0 8px">假设三个词的分数是 [2.0, 1.0, 0.0]</p>
          <p style="margin:0 0 8px">取指数：[e², e¹, e⁰] = [7.39, 2.72, 1.00]</p>
          <p style="margin:0 0 8px">求和：7.39+2.72+1.00 = 11.11</p>
          <p style="margin:0">概率：[7.39/11.11, 2.72/11.11, 1.00/11.11] = [66.5%, 24.5%, 9.0%]</p>
        </div>
        
Softmax 的直觉：分数高的词概率大，分数低的词概率小，但都有机会。而且指数函数会放大差距——分数差一点，概率可能差很多。这让模型更「自信」地选择正确答案。

**数值稳定：先减去最大值。** 直接算 `exp(z)` 时，logit 稍大（比如 1000）就会溢出成 `inf`。Softmax 有一个性质：给所有 Logits 同时减去同一个常数，概率不变，因为分子分母都乘了同一个 `exp(-c)`。实现里通常减去最大值 `m = max(z)`，即 `softmax(z) = exp(z−m) / Σexp(z−m)`：概率完全一样，但最大的指数变成 `exp(0)=1`，不会溢出。PyTorch 的 `F.softmax` 内部已经这样处理。

**温度：`softmax(z/T)`。** 把 Logits 先除以温度 T 再 Softmax。T < 1 时分布更尖，概率向最高分集中；T > 1 时分布更平，低分项也有机会；T → 0 退化成 argmax（贪心），T → ∞ 趋近均匀分布。生成文本时调 temperature 就是在调这个锐度：低温保守、高温随机。

        
### 迭代第二步：交叉熵（Cross-Entropy）衡量「预测得有多好」

        
有了概率，怎么衡量预测得好不好？**Cross-Entropy Loss**（Cross-Entropy Loss）的公式很简单：`loss = -log(正确答案的概率)`。

<div class="callout callout-tip">
<div class="callout-title">数字感受一下</div>
          <p style="margin:0 0 8px">正确答案概率 1.0 → Loss = -log(1.0) = 0（完美预测，没有Loss）</p>
          <p style="margin:0 0 8px">正确答案概率 0.5 → Loss = -log(0.5) = 0.69（一般，还有提升空间）</p>
          <p style="margin:0 0 8px">正确答案概率 0.1 → Loss = -log(0.1) = 2.30（比较差）</p>
          <p style="margin:0">正确答案概率 0.01 → Loss = -log(0.01) = 4.61（非常差，需要大幅调整）</p>
        </div>
        
Cross-Entropy的直觉：模型对正确答案越有信心（概率越高），Loss越小；越没信心，Loss越大。而且 -log 函数在概率接近0时会急剧增大，给模型强烈的信号「你错得很离谱，赶紧改」。

        
### 为什么用交叉熵（Cross-Entropy）而不是其他指标

        
Cross-Entropy不是随便选的，它有深刻的概率论基础。从最大似然估计出发：我们希望模型分配给正确答案的概率最大，等价于最小化 -log(正确答案概率)。这就是Cross-Entropy。它天然适合分类问题，而且Gradient形式简单（预测概率 - 真实概率），计算高效。

        
### 从频率到概率：一个历史脉络

        
最早人们用「频率」来估计概率——抛硬币100次，正面60次，就说正面概率是0.6。但语言模型不可能把所有句子都数一遍（组合太多了），于是用模型来「估计」概率。Softmax把模型输出变成合理的概率分布，Cross-Entropy衡量这个分布和真实分布的差距。训练就是不断缩小这个差距。

        
## 本章知识卡

### 卡 1：Softmax 怎么把分数变成概率

- **问题**：Softmax 怎么把分数变成概率？
- **30 秒直觉**：像把三个选手的原始得分换成支持率，总分固定为 100%。
- **看图**：图 6-1。先找输入、输出和结论，再读图注。
- **手算/演示**：对分数 (2,1,0) 算 e²、e¹、e⁰，再各自除以总和。
- **一句话定义**：Softmax 先取指数，再除以所有指数之和，输出非负且总和为 1。
- **常见误会**：手写 Softmax 时忘了先减去最大值。
- **检查题**：能写出 Softmax 公式，并解释为什么要减去最大值。

### 卡 2：log 为什么像“惊讶刻度”

- **问题**：log 为什么像“惊讶刻度”？
- **30 秒直觉**：概率 1 不惊讶，概率 0.01 很惊讶；log 把很小的概率放大成很大的负数。
- **看图**：图 6-2。先找输入、输出和结论，再读图注。
- **手算/演示**：算 −ln(0.5)=0.693 和 −ln(0.1)=2.303，比较惊讶程度。
- **一句话定义**：log 把乘法关系变成加法关系，概率越接近 0，负 log 越大。
- **常见误会**：把 Softmax 输出当绝对信心。
- **检查题**：能手算三个分数的 Softmax，并说明温度 T 如何改变分布形状。

### 卡 3：交叉熵（Cross-Entropy）在惩罚什么

- **问题**：Cross-Entropy在惩罚什么？
- **30 秒直觉**：正确答案给的概率越低，罚得越重，而且不是线性加重。
- **看图**：图 6-1。先找输入、输出和结论，再读图注。
- **手算/演示**：正确类概率 0.9 时 Loss 0.105，0.1 时 Loss 2.303，比较差距。
- **一句话定义**：Cross-Entropy等于正确类别负 log 概率，衡量预测分布与真实分布的差距。
- **常见误会**：标签形式用错。
- **检查题**：能写出Cross-Entropy `−log p(正确类)`，并解释 p 越低 Loss 越大。

## 本章术语卡

- **Softmax**：把一组实数分数转成总和为 1 的概率分布的函数。 作用：让 Logits 或 Attention 分数可以被解释为概率或权重。 [词典](../site/glossary.html#term-softmax)
- **Cross-Entropy**：衡量预测概率分布与真实目标分布差距的 Loss。 作用：分类与语言模型下一个 Token 预测的标准优化目标。 [词典](../site/glossary.html#term-cross-entropy)
- **Logits**：模型最后一层输出的未归一化分数，通常每个词表位置一个值。 作用：下一步经 Softmax 变成可比较的概率分布。 [词典](../site/glossary.html#term-logits)
- **Loss**：衡量模型预测与目标之间差距的数值。 作用：给训练提供可优化、可下降的方向。 [词典](../site/glossary.html#term-loss)
- **Perplexity**：平均 Cross-Entropy 取指数得到 exp(L)，可理解为模型平均在多少个候选间犹豫。 作用：用统一尺度观察语言模型预测质量。 [词典](../site/glossary.html#term-perplexity)

## 总结

        
从「分数怎么变成概率」和「怎么衡量预测好坏」出发，我们发明了 Softmax（把分数变成概率）和Cross-Entropy（衡量预测和真实的差距）。大模型的训练目标就是最小化Cross-Entropy——让模型给正确答案分配尽可能高的概率。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：手算 Softmax 和Cross-Entropy
          </div>
```text
uv run python labs/04_probability.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">手算 Softmax 和Cross-Entropy，对比好预测和差预测的Loss。</p>
        </div>
        
        
### 代码精读：04_probability.py 核心

```python
logits = torch.tensor([2.5, 1.0, 0.5, 3.0, -1.0])  # 模型原始输出
probs = F.softmax(logits, dim=0)  # 分数变概率，总和=1

target = torch.tensor(3)  # 正确答案「吃」的索引
loss = F.cross_entropy(logits.unsqueeze(0), target.unsqueeze(0))
```
        
`F.softmax` 把任意分数变成概率（0-1之间，总和=1）；`F.cross_entropy` 要求输入形状是 `(batch, 类别数)`，所以单样本要 `unsqueeze(0)` 补一个 batch 维。它先把 Logits 做 Softmax，再取正确答案的 `-log p`——正确答案概率越低，Loss 越大。

<div class="code-ref">对应代码：labs/04_probability.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/04_probability.py
uv run python labs/18_softmax.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">看温度表里的熵与Cross-Entropy怎么随温度变化，再对比贪心与采样两种解码结果。</p>
        </div>
<figure class="chart-figure" data-chart="softmax-temperature" data-fallback="../diagrams/softmax-temperature.svg">
  <div class="chart-stage" role="img" aria-label="温度 T 对 Softmax 分布的影响：T=0.5 更尖、T=1.0 适中、T=2.0 更平"></div>
  <noscript><img src="../diagrams/softmax-temperature.svg" alt="温度 T 对 Softmax 分布的影响：T=0.5 更尖、T=1.0 适中、T=2.0 更平"></noscript>
  <figcaption>图 6-2　温度对分布的影响：T=0.1 几乎全押最高分（熵 0.0005），T=2.0 被拉平（熵 1.2495，上限 1.3863）。</figcaption>
</figure>

## 常见错误

- **手写 Softmax 时忘了先减去最大值**。自己写 `exp(x)/sum(exp(x))`，分数一大就溢出成 inf；PyTorch 的 `F.softmax` 内部已经做了这个平移，不需要你手动减。
- **把 Softmax 输出当绝对信心**。温度不同，同一组 Logits 会给出完全不同的概率，跨设置不可比。
- **标签形式用错**。Cross-Entropy要的是类别索引或 one-hot，把概率当标签会算出一个无意义的数。
- **多分类里混用 sigmoid**。sigmoid 让各类概率独立，加起来不等于 1；多分类要用 Softmax。
- **只看 Loss 不看分布**。Loss 正常但输出全是同一个类，说明模型塌缩了。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能写出 Softmax 公式，并解释为什么要减去最大值；
- [ ] 能手算三个分数的 Softmax，并说明温度 T 如何改变分布形状；
- [ ] 能写出Cross-Entropy `−log p(正确类)`，并解释 p 越低 Loss 越大；
- [ ] 能说清Cross-Entropy、熵、KL 散度三者的关系；
- [ ] 能跑通 `labs/04_probability.py`，并解释为什么正确类别概率越低 Loss 越大。

<div class="think-box exercise-box" id="exercises-ch5">
<div class="think-box-title">练习</div>
          <ol>
            <li>Cross-Entropy、熵和 KL 散度是什么关系？为什么正确类概率越低，Loss 越大？</li>
            <li>Softmax 为什么要先减去最大值？温度 T 变大或变小分别有什么效果？</li>
          <li>运行 `labs/04_probability.py`，把正确类别的 logit 从最高改成最低，再跑一次，记录Cross-Entropy的变化，并解释 `-log p` 在这里起什么作用。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>Cross-Entropy = 熵 + KL 散度；正确类概率 p 越低，−log p 越大，所以 Loss 越大。</li>
              <li>减去最大值是为了防止 exp 溢出，数值更稳定；T 变小分布更尖（更确定），T 变大分布更平（更随机）。</li>
            <li>正确类概率从接近 1 掉到接近 0，Cross-Entropy从接近 0 涨到很大的正数；`-log p` 在 p→0 时趋于无穷，所以「自信且错误」会被重罚。这正是分类任务需要的行为：错得越自信，修正信号越强。</li></ol>
          </details>
        </div>
