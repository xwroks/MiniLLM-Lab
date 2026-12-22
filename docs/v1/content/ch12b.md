---
id: ch12b
order: 14
number: '15'
section: 语言模型演进
title: 前馈网络（FFN）：固定窗口预测下一个词
nav_title: 前馈网络（FFN）
subtitle: 从 N-gram 到 FFN：固定窗口怎样工作
level: 核心
path: 主线
math_level: 2
code_level: 3
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch12
objectives:
- 能画出「Embedding → 拼接 → 隐层 → Softmax」的数据流和形状
- 能解释连续表示为什么能泛化到没见过的词组合
- 能说清固定窗口限制了什么，以及窗口变长的代价
objective_exercises:
- [1]
- [1]
- [2,3]


labs:
- labs/17_ffnn_lm.py
commands:
- uv run python labs/17_ffnn_lm.py
format: markdown---

### 开场问题

        
N-gram 靠统计表预测下一个词，但Vocabulary稍大就会遇到「稀疏灾难」——绝大多数词组组合从没在语料里出现过。有没有办法让模型在没见过某个组合时，也能根据语义相似性做出合理猜测？

        
### 最小方案：词向量（Embedding）+ 前馈网络（FFN）

        
2003 年，Bengio 等人提出了有影响力的神经概率语言模型（NPLM），思路很直接：

        
1. 把前 n-1 个词各自变成Embedding
2. 把这些Embedding拼接成一个长向量
3. 通过一层FFN（线性层 + tanh 激活）
4. 输出层给出Vocabulary中每个词的分数，Softmax 变成概率

        
### 为什么能缓解稀疏问题

        
Embedding是连续的实数向量。「我吃苹果」和「我吃香蕉」在向量空间里很接近，因为「苹果」和「香蕉」的Embedding相近。模型见过「我吃苹果」，就能泛化到「我吃香蕉」，而不是像计数表那样只能给未见组合 0 概率或平滑值。

        
### 发现不足：固定窗口

        
FFNN LM 只能看固定数量的前文（比如前 3 个词）。如果重要信息在更早的位置，模型就完全看不到。例如「我昨天在学校遇到了很久没见的小学同学，他现在是一名___」。如果窗口只有 3，模型只能看到「是一名」，根本不知道前文在说什么。

        
### 迭代：给网络装上「记忆」

        
固定窗口的缺陷直接催生了 RNN（循环神经网络）——用隐藏状态记住任意长度的历史信息。这就是下一章的内容。

        
### 历史地位

        
FFNN LM 是早期有影响力的神经概率语言模型工作之一，让「用连续向量表示词」成为语言模型的核心组件。它也展示了神经网络可以缓解 N-gram 的稀疏问题，为后来的 Word2Vec、RNN、Transformer 铺平了道路；但它并不是Embedding概念的唯一源头，也不是第一个神经网络语言模型。

### 从前馈网络（FFNN）到循环网络（RNN）：窗口怎么被拆掉

FFNN LM 的窗口是写死的：`context_len=3` 就只能看 3 个词，换任务要重设，而且第 4 个词之前的信息永远进不来。RNN 的思路是把「拼接固定个Embedding」换成「一个随时间滚动的隐藏状态」。每读一个词，就用「上一个状态 + 当前Embedding」算出新状态。这样窗口不再有硬边界，参数也在所有时间步共享。同一个权重矩阵反复使用，参数量不随序列长度增长。

代价是顺序依赖：第 t 步必须等第 t−1 步算完，训练无法像 FFNN 那样把整个窗口一次性送进矩阵乘法。后来的 Transformer 用Attention把「顺序」变成「Positional Encoding + 两两打分」，才同时拿回长依赖和并行。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：FFN语言模型
          </div>
```text
uv run python labs/17_ffnn_lm.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">理解 FFNN LM 的结构：Embedding拼接→FFN→Softmax，对比 N-gram 的稀疏问题。</p>
        </div>
        
        
### 代码精读：17_ffnn_lm.py 核心

```python
class FeedForwardLM(nn.Module):
    def __init__(self, vocab_size, embed_dim, hidden_dim, context_len):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, embed_dim)
        self.fc1 = nn.Linear(context_len * embed_dim, hidden_dim)
        self.fc2 = nn.Linear(hidden_dim, vocab_size)

    def forward(self, x):
        embeds = self.embedding(x)  # [batch, context_len, embed_dim]
        flat = embeds.view(embeds.size(0), -1)  # 拼接成一个长向量
        hidden = F.tanh(self.fc1(flat))  # 隐藏层
        logits = self.fc2(hidden)  # 每个词一个分数
        return logits  # 外部再 softmax 成概率
```
        
FFNN 语言模型用固定窗口的Embedding拼接后喂给FFN。比 N-gram 强（能学语义），但窗口固定——看不到更早的词，这就是 RNN 要解决的问题。

<div class="code-ref">对应代码：labs/17_ffnn_lm.py</div>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/ffnn-lm-dataflow.svg" alt="前馈语言模型的数据流：窗口词块 → Embedding → 拼接 → 隐藏层 → Softmax" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">固定窗口 → Embedding → 拼接 → 前馈层 → Softmax：把离散计数表换成连续表示</figcaption>
        </figure>
        
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/17_ffnn_lm.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">用Embedding + FFN预测下一个词。</p>
        </div>
## 本章知识卡

### 卡 1：固定窗口语言模型怎么工作

- **问题**：固定窗口语言模型怎么工作？
- **30 秒直觉**：每次只看前 4 个词，把它们拼起来猜第 5 个。
- **看图**：图 15-1。先找输入、输出和结论，再读图注。
- **手算/演示**：给“小猫 正在 追 蝴蝶”，标出窗口和预测目标。
- **一句话定义**：固定窗口把前 n 个Embedding拼接，送进 MLP 预测下一个词。
- **常见误会**：沿用 N-gram 的 one-hot 输入。
- **检查题**：能画出「Embedding → 拼接 → 隐层 → Softmax」的数据流和形状。

### 卡 2：拼接之后为什么要过多层感知机（MLP）

- **问题**：拼接之后为什么要过 MLP？
- **30 秒直觉**：拼接只是把材料摆在一起，MLP 才负责搅拌和判断。
- **看图**：图 15-1。先找输入、输出和结论，再读图注。
- **手算/演示**：写出拼接后的维度 4×d，再写第一层权重维度。
- **一句话定义**：MLP 对拼接向量做非线性变换，输出Vocabulary上的概率分布。
- **常见误会**：窗口固定却声称能建模长依赖。
- **检查题**：能解释连续表示为什么能泛化到未见过的词组合。

### 卡 3：窗口太短会漏掉什么

- **问题**：窗口太短会漏掉什么？
- **30 秒直觉**：像只读文章最后一行，前面的人物关系全丢了。
- **看图**：图 15-1。先找输入、输出和结论，再读图注。
- **手算/演示**：造一个“前面否定、后面肯定”的句子，把关键否定词移出窗口。
- **一句话定义**：固定窗口看不到窗口外的上下文，长距离依赖会丢失。
- **常见误会**：训练不收敛就先换模型。
- **检查题**：能说清固定窗口限制了什么，以及窗口变长的代价。

## 本章术语卡

- **Embedding**：把离散 Token ID 映射成连续向量的查表表示。 作用：让 Token 的语义和关系可以用向量运算刻画。 [词典](../site/glossary.html#term-embedding)
- **N-gram**：用前 n-1 个 Token 统计预测下一个 Token 的经典语言模型。 作用：提供最小可理解的语言模型原型，用来说明稀疏问题。 [词典](../site/glossary.html#term-n-gram)
- **Context Window**：模型一次推理或训练时能读入的最大 Token 数量。 作用：限制单次输入长度，并直接影响显存与成本。 [词典](../site/glossary.html#term-context-window)
- **Perplexity**：平均 Cross-Entropy 取指数得到 exp(L)，可理解为模型平均在多少个候选间犹豫。 作用：用统一尺度观察语言模型预测质量。 [词典](../site/glossary.html#term-perplexity)
- **Token**：模型读写文本的最小单位，可能对应一个字、词或子词片段。 作用：把原始文本变成模型可处理的整数序列。 [词典](../site/glossary.html#term-token)

## 总结

FFNN 语言模型把「数组合」推进到「学表示」：连续Embedding让没见过的组合也能分到概率，共享参数让模型规模不再随 n 指数膨胀。但它只是把窗口从 n 个词挪到了 n−1 个词，看多远的问题原封不动。正是这个缺口，把语言模型推向了 RNN，再推向Attention。

<figure class="chart-figure" data-chart="window-vs-rnn" data-fallback="../diagrams/window-vs-rnn.svg">
  <div class="chart-stage" role="img" aria-label="定长窗口的参数量随Context Window增长：窗口 1 到 5 时参数量从 5444 升到 7492"></div>
  <noscript><img src="../diagrams/window-vs-rnn.svg" alt="定长窗口的参数量随Context Window增长；静态图另示三种用历史方式的代价对比"></noscript>
  <figcaption>图 15-1　定长窗口的代价：窗口从 1 加到 5，参数量从 5444 涨到 7492——但再长也看不到窗口外的词。</figcaption>
</figure>

## 常见错误

- **沿用 N-gram 的 one-hot 输入**。那等于把稀疏问题原样搬过来，Embedding的作用完全没发挥。
- **窗口固定却声称能建模长依赖**。超过 n−1 个词的信息真的看不到，不是「学得不够好」。
- **训练不收敛就先换模型**。多数问题出在数据、Learning Rate或标签错位上。
- **忽略输出层与Vocabulary规模**。Vocabulary大时输出投影的参数和计算会占大头。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能画出「Embedding → 拼接 → 隐层 → Softmax」的数据流和形状；
- [ ] 能解释连续表示为什么能泛化到未见过的词组合；
- [ ] 能说清固定窗口限制了什么，以及窗口变长的代价；
- [ ] 能对比 FFNN LM 与 N-gram 的参数增长方式；
- [ ] 能跑通 `labs/17_ffnn_lm.py`，并解释训练前后 Loss 与预测结果的变化。

<div class="think-box exercise-box" id="exercises-ch12b">
<div class="think-box-title">练习</div>
          <ol>
            <li>FFN语言模型相比 N-gram 的关键改进是什么？</li>
            <li>FFNN 语言模型仍然固定Context Window，这会带来什么限制？</li>
          <li>运行 `labs/17_ffnn_lm.py`，把 `context_len` 从 3 改成 1 和 2，记录 Loss 和预测结果的变化，并解释窗口变短为什么会丢信息。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>用连续的Embedding和共享参数代替离散计数，能泛化到未见过的词组合，缓解稀疏问题。</li>
              <li>窗口外的信息完全看不到，无法建模任意长距离依赖；窗口一长参数和计算量又迅速增加。</li>
            <li>context_len=1 时只看最后一个词，[3] 同时对应苹果和香蕉，Loss 降不下去；context_len=2 时 [2,3] 仍有冲突；只有 3 个词都看到，四个样本才可区分。窗口是容量：太短会丢掉关键上下文；但也不是越长越好，超出真实依赖长度的位置只是噪声，还会增加参数。</li></ol>
          </details>
        </div>
