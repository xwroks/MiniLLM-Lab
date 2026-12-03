---
id: ch12b
order: 14
number: '14'
section: 语言模型演进
title: 前馈语言模型
subtitle: N-gram 之后的第一次跃迁
level: 核心
path: 主线
archetype: concept
duration: 25
prereq:
- ch12
objectives:
- 能画出「词向量 → 拼接 → 隐层 → softmax」的数据流和形状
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
format: markdown
---

### 开场问题

        
N-gram 靠统计表预测下一个词，但词表稍大就会遇到「稀疏灾难」——绝大多数词组组合从没在语料里出现过。有没有办法让模型在没见过某个组合时，也能根据语义相似性做出合理猜测？

        
### 最小方案：词向量 + 前馈网络

        
2003 年，Bengio 等人提出了有影响力的神经概率语言模型（NPLM），思路很直接：

        
1. 把前 n-1 个词各自变成词向量（Embedding）
2. 把这些词向量拼接成一个长向量
3. 通过一层前馈神经网络（线性层 + tanh 激活）
4. 输出层给出词表中每个词的分数，Softmax 变成概率

        
### 为什么能缓解稀疏问题

        
词向量是连续的实数向量。「我吃苹果」和「我吃香蕉」在向量空间里很接近，因为「苹果」和「香蕉」的词向量相近。模型见过「我吃苹果」，就能泛化到「我吃香蕉」，而不是像计数表那样只能给未见组合 0 概率或平滑值。

        
### 发现不足：固定窗口

        
FFNN LM 只能看固定数量的前文（比如前 3 个词）。如果重要信息在更早的位置，模型就完全看不到。例如「我昨天在学校遇到了很久没见的小学同学，他现在是一名___」——如果窗口只有 3，模型只能看到「是一名」，根本不知道前文在说什么。

        
### 迭代：给网络装上「记忆」

        
固定窗口的缺陷直接催生了 RNN（循环神经网络）——用隐藏状态记住任意长度的历史信息。这就是下一章的内容。

        
### 历史地位

        
FFNN LM 是早期有影响力的神经概率语言模型工作之一，让「用连续向量表示词」成为语言模型的核心组件。它也展示了神经网络可以缓解 N-gram 的稀疏问题，为后来的 Word2Vec、RNN、Transformer 铺平了道路；但它并不是词向量概念的唯一源头，也不是第一个神经网络语言模型。

### 从 FFNN 到 RNN：窗口是怎么被拆掉的

FFNN LM 的窗口是写死的：`context_len=3` 就只能看 3 个词，换任务要重设，而且第 4 个词之前的信息永远进不来。RNN 的思路是把「拼接固定个词向量」换成「一个随时间滚动的隐藏状态」：每读一个词，就用「上一个状态 + 当前词向量」算出新状态。这样窗口不再有硬边界，参数也在所有时间步共享——同一个权重矩阵反复使用，参数量不随序列长度增长。

代价是顺序依赖：第 t 步必须等第 t−1 步算完，训练无法像 FFNN 那样把整个窗口一次性送进矩阵乘法。后来的 Transformer 用注意力把「顺序」变成「位置编码 + 两两打分」，才同时拿回长依赖和并行。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：前馈神经网络语言模型
          </div>
```text
uv run python labs/17_ffnn_lm.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">理解 FFNN LM 的结构：词向量拼接→前馈网络→Softmax，对比 N-gram 的稀疏问题。</p>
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
        
FFNN 语言模型用固定窗口的词向量拼接后喂给前馈网络。比 N-gram 强（能学语义），但窗口固定——看不到更早的词，这就是 RNN 要解决的问题。

<div class="code-ref">对应代码：labs/17_ffnn_lm.py</div>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/ffnn-lm-dataflow.svg" alt="前馈语言模型的数据流：窗口词块 → 词向量 → 拼接 → 隐藏层 → Softmax" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">固定窗口 → 词向量 → 拼接 → 前馈层 → Softmax：把离散计数表换成连续表示</figcaption>
        </figure>
        
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/17_ffnn_lm.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">用词向量 + 前馈网络预测下一个词。</p>
        </div>
## 总结

FFNN 语言模型把「数组合」推进到「学表示」：连续词向量让没见过的组合也能分到概率，共享参数让模型规模不再随 n 指数膨胀。但它只是把窗口从 n 个词挪到了 n−1 个词，看多远的问题原封不动。正是这个缺口，把语言模型推向了 RNN，再推向注意力。

<figure class="chart-figure" data-chart="window-vs-rnn" data-fallback="../diagrams/window-vs-rnn.svg">
  <div class="chart-stage" role="img" aria-label="定长窗口的参数量随上下文长度增长：窗口 1 到 5 时参数量从 5444 升到 7492"></div>
  <noscript><img src="../diagrams/window-vs-rnn.svg" alt="定长窗口的参数量随上下文长度增长；静态图另示三种用历史方式的代价对比"></noscript>
  <figcaption>图 14-1　定长窗口的代价：窗口从 1 加到 5，参数量从 5444 涨到 7492——但再长也看不到窗口外的词。</figcaption>
</figure>

## 常见错误

- **沿用 N-gram 的 one-hot 输入**。那等于把稀疏问题原样搬过来，词向量的作用完全没发挥。
- **窗口固定却声称能建模长依赖**。超过 n−1 个词的信息真的看不到，不是「学得不够好」。
- **训练不收敛就先换模型**。多数问题出在数据、学习率或标签错位上。
- **忽略输出层与词表规模**。词表大时输出投影的参数和计算会占大头。

## 自检

- [ ] 能画出「词向量 → 拼接 → 隐层 → softmax」的数据流和形状；
- [ ] 能解释连续表示为什么能泛化到未见过的词组合；
- [ ] 能说清固定窗口限制了什么，以及窗口变长的代价；
- [ ] 能对比 FFNN LM 与 N-gram 的参数增长方式；
- [ ] 能跑通 `labs/17_ffnn_lm.py`，并解释训练前后 loss 与预测结果的变化。

<div class="think-box exercise-box" id="exercises-ch12b">
<div class="think-box-title">练习</div>
          <ol>
            <li>前馈神经网络语言模型相比 N-gram 的关键改进是什么？</li>
            <li>FFNN 语言模型仍然固定上下文窗口，这会带来什么限制？</li>
          <li>运行 `labs/17_ffnn_lm.py`，把 `context_len` 从 3 改成 1 和 2，记录 loss 和预测结果的变化，并解释窗口变短为什么会丢信息。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>用连续的词向量和共享参数代替离散计数，能泛化到未见过的词组合，缓解稀疏问题。</li>
              <li>窗口外的信息完全看不到，无法建模任意长距离依赖；窗口一长参数和计算量又迅速增加。</li>
            <li>context_len=1 时只看最后一个词，[3] 同时对应苹果和香蕉，loss 降不下去；context_len=2 时 [2,3] 仍有冲突；只有 3 个词都看到，四个样本才可区分。窗口是容量：太短会丢掉关键上下文；但也不是越长越好，超出真实依赖长度的位置只是噪声，还会增加参数。</li></ol>
          </details>
        </div>
