---
id: ch12b
order: 12.5
number: 12B
section: NLP 历史
title: 前馈神经网络 LM
subtitle: N-gram 之后的第一次跃迁
level: 核心
duration: 25
prereq:
- ch12
objectives:
- 理解 FFNN 语言模型的结构
- 知道连续表示如何缓解稀疏
- 解释固定上下文窗口的限制
source: v1/03-nlp.html
labs:
- labs/17_ffnn_lm.py
commands:
- uv run python labs/17_ffnn_lm.py
format: markdown
---

### 开场问题

        
N-gram 靠统计表预测下一个词，但词表稍大就会遇到「稀疏灾难」——绝大多数词组组合从没在语料里出现过。有没有办法让模型在没见过某个组合时，也能根据语义相似性做出合理猜测？

        
### 最小方案：词向量 + 前馈网络

        
2003 年，Bengio 等人提出「神经概率语言模型」（NPLM），思路很直接：

        
1. 把前 n-1 个词各自变成词向量（Embedding）
2. 把这些词向量拼接成一个长向量
3. 通过一层前馈神经网络（线性层 + tanh 激活）
4. 输出层给出词表中每个词的分数，Softmax 变成概率

        
### 为什么能解决稀疏问题

        
词向量是连续的实数向量。「我吃苹果」和「我吃香蕉」在向量空间里很接近，因为「苹果」和「香蕉」的词向量相近。模型见过「我吃苹果」，就能泛化到「我吃香蕉」，不会因为没见过就给概率 0。

        
### 发现不足：固定窗口

        
FFNN LM 只能看固定数量的前文（比如前 3 个词）。如果重要信息在更早的位置，模型就完全看不到。例如「我昨天在学校遇到了很久没见的小学同学，他现在是一名___」——如果窗口只有 3，模型只能看到「是一名」，根本不知道前文在说什么。

        
### 迭代：给网络装上「记忆」

        
固定窗口的缺陷直接催生了 RNN（循环神经网络）——用隐藏状态记住任意长度的历史信息。这就是下一章的内容。

        
### 历史地位

        
FFNN LM 是第一个用神经网络做语言模型的工作，也是「词向量」概念的起源。它证明了神经网络可以解决 N-gram 的稀疏问题，为后来的 Word2Vec、RNN、Transformer 铺平了道路。

<div class="hands-on">
<div class="hands-on-title">
<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：前馈神经网络语言模型
          </div>
<div class="code-block">
<div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
<pre><code>uv run python labs/17_ffnn_lm.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">理解 FFNN LM 的结构：词向量拼接→前馈网络→Softmax，对比 N-gram 的稀疏问题。</p>
        </div>
        
        
### 代码精读：17_ffnn_lm.py 核心

<div class="code-block">
<div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
<pre><code># 固定窗口：用前面N个词预测下一个词
context_emb = embedding(context_ids)  # [N, hidden]
flattened = context_emb.reshape(-1)  # 拼接成一个长向量
hidden = torch.relu(W1 @ flattened + b1)  # 隐藏层
logits = W2 @ hidden + b2  # 输出层：每个词一个分数
probs = softmax(logits)  # 下一个词的概率分布</code></pre>
        </div>
        
FFNN 语言模型用固定窗口的词向量拼接后喂给前馈网络。比 N-gram 强（能学语义），但窗口固定——看不到更早的词，这就是 RNN 要解决的问题。

<div class="code-ref">对应代码：labs/17_ffnn_lm.py</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
<div class="code-block"><pre><code>uv run python labs/17_ffnn_lm.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">用词向量 + 前馈网络预测下一个词。</p>
        </div>
## 常见错误

- 只记结论，不看输入形状和数据流。
- 跑通实验但不解释输出。
- 忽略验证集、失败样本或边界条件。

## 自检

- [ ] 能用自己的话解释本章核心概念。
- [ ] 能跑通 lab 并解释关键输出。
- [ ] 能指出一个失败场景。

<div class="think-box exercise-box" id="exercises-ch12b">
<div class="think-box-title">练习</div>
          <ol>
            <li>前馈神经网络语言模型相比 N-gram 的关键改进是什么？</li>
            <li>FFNN 语言模型仍然固定上下文窗口，这会带来什么限制？</li>
          <li>FFNN 语言模型相比 N-gram 的关键改进是什么？</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>用连续的词向量和共享参数代替离散计数，能泛化到未见过的词组合，缓解稀疏问题。</li>
              <li>窗口外的信息完全看不到，无法建模任意长距离依赖；窗口一长参数和计算量又迅速增加。</li>
            <li>用连续词向量和共享参数泛化到未见组合，缓解离散计数稀疏。</li></ol>
          </details>
        </div>
