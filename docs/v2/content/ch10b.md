---
id: ch10b
order: 11
number: '12'
section: 语言模型演进
title: Token 与分词
subtitle: 语言模型看到的是什么
level: 核心
path: 主线
math_level: 1
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch10
objectives:
- 能说清「文本 → token → id」的链路，以及它为什么不是「一个字 = 一个 token」
- 能估算一段文本的 token 数，并说明它为何影响上下文、成本和截断
- 能区分 token、字、词，并说出训练与推理为什么要共用同一个 tokenizer
objective_exercises:
- [1]
- [3]
- [2]


labs:
- labs/15_tokenizer.py
commands:
- uv run python labs/15_tokenizer.py
format: markdown---

### 开场问题

语言模型不直接读汉字，也不直接读单词。它只接收整数序列。那么，一段中文是怎么变成一堆整数的？为什么同一个词在不同句子里可能被切成不同数量的 token？这一步没搞清，后面的上下文窗口、计费、截断和词向量都会建立在错误直觉上。

<div class="callout callout-tip">
<div class="callout-title">本章定位：只建立直觉，不展开项目实现</div>
<p style="margin:0">本章回答「token 是什么、为什么影响预算」，用默认三句观察字符数与 token 数的比例；第 19 章再打开项目 tokenizer 的实现：BPE merges、ByteLevel、词表 6400、特殊 token id、chat template 与 strawberry 调试。两章共用 <code>labs/15_tokenizer.py</code>，但本章不改 <code>test_sentences</code>，第 19 章才做中英混合与 emoji 实测。</p>
</div>

### 最小方案：按字切

最直觉的做法是按字符切：

```python
tokens = list("今天天气真好")
ids = [vocab[ch] for ch in tokens]
```

它有三个问题：词表会随语言和符号爆炸；罕见字仍然很多；字符太碎，模型要花很多层才拼出一个词。按空格切英文更糟：中文没有空格，标点、代码和表情也不遵守空格规则。

### BPE：从字符长成片段

主流 tokenizer 用子词（subword）算法。以 BPE 为例，它从字符或字节开始，反复把语料中最高频的相邻片段合并成新 token。常见片段（如「的」「ing」「http」）会逐步长成一个 token，罕见词则退回更小的子词，所以词表不必为每个整词预留位置。字节级 BPE 还能保证任何 UTF-8 文本都可由 token 拼回，不会出现未知字符。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 300" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="BPE 合并过程示意：先按字符切分，再反复把高频相邻片段合并，今天天气真好可以由更少的 token 表示">
  <title>BPE 不是按字切：高频片段会长成一个 token</title>
  <text x="450" y="26" text-anchor="middle" font-size="15" font-weight="700" fill="#1A1F2E">BPE 合并过程（示意）：从字符开始，逐轮合并高频相邻片段</text>
  <g font-size="12">
    <text x="30" y="62" fill="#5A6172">第 0 轮</text>
    <g fill="#1A1F2E">
      <rect x="120" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="140" y="66" text-anchor="middle">今</text>
      <rect x="168" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="188" y="66" text-anchor="middle">天</text>
      <rect x="216" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="236" y="66" text-anchor="middle">天</text>
      <rect x="264" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="284" y="66" text-anchor="middle">气</text>
      <rect x="312" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="332" y="66" text-anchor="middle">真</text>
      <rect x="360" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="380" y="66" text-anchor="middle">好</text>
    </g>
    <text x="30" y="124" fill="#5A6172">第 1 轮</text>
    <g>
      <rect x="120" y="107" width="88" height="32" rx="5" fill="#DBEAFE" stroke="#3B82F6"/><text x="164" y="128" text-anchor="middle" fill="#1D4ED8">今天</text>
      <rect x="216" y="107" width="88" height="32" rx="5" fill="#DBEAFE" stroke="#3B82F6"/><text x="260" y="128" text-anchor="middle" fill="#1D4ED8">天气</text>
      <rect x="312" y="107" width="88" height="32" rx="5" fill="#DBEAFE" stroke="#3B82F6"/><text x="356" y="128" text-anchor="middle" fill="#1D4ED8">真好</text>
    </g>
    <text x="30" y="186" fill="#5A6172">第 2 轮</text>
    <g>
      <rect x="120" y="169" width="184" height="32" rx="5" fill="#DDD6FE" stroke="#7C3AED"/><text x="212" y="190" text-anchor="middle" fill="#6D28D9">今天天气</text>
      <rect x="312" y="169" width="88" height="32" rx="5" fill="#DDD6FE" stroke="#7C3AED"/><text x="356" y="190" text-anchor="middle" fill="#6D28D9">真好</text>
    </g>
    <text x="430" y="190" font-size="11" fill="#5A6172">常见组合逐步变成更长的 token</text>
    <text x="30" y="250" fill="#5A6172">结果</text>
    <rect x="120" y="230" width="280" height="34" rx="5" fill="#F0FDF4" stroke="#16A34A" stroke-width="2"/>
    <text x="260" y="252" text-anchor="middle" fill="#15803D">今天天气 / 真好：2 个 token</text>
    <text x="430" y="252" font-size="11" fill="#5A6172">罕见词则保留更小的片段，词表不必为每个整词留位置</text>
  </g>
</svg>
<p class="figure-caption"><strong>图 12-1</strong> BPE 合并示意：从字符开始，反复合并高频相邻片段；常见组合逐步变成一个 token，罕见词退回更小子词。图中切分只用于讲原理，不是某个真实 tokenizer 的词表。</p>
</div>


词表大小是取舍：词表越大，单 token 携带的信息越多、序列越短，但 embedding 和输出层参数更多；词表太小，序列变长，注意力和上下文成本上升。合并规则如何训练、编码时如何按规则应用，以及项目 tokenizer 的真实配置，放到第 19 章展开。

### 从 token 到 id

tokenizer 做两件事：

- **编码**：文本 → token 序列 → 整数 id；
- **解码**：整数 id → token 序列 → 文本。

同一句话在不同 tokenizer 下 token 数可能差很多，这叫 **fertility**。中文、代码、数学符号的 fertility 差异尤其明显。模型训练和推理必须使用同一个 tokenizer；换 tokenizer 等于换了一套输入编码，旧的 checkpoint 不能直接复用。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 230" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="文本到模型输入的链路：文本切成 token，token 查词表变成整数 id，id 再查 embedding 表变成向量">
  <title>文本 → token → id → 向量：模型只认整数和向量</title>
  <g font-size="12">
    <rect x="30" y="70" width="180" height="70" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
    <text x="120" y="98" text-anchor="middle" font-weight="700" fill="#1D4ED8">文本</text>
    <text x="120" y="120" text-anchor="middle" font-size="11" fill="#5A6172">“今天天气真好”</text>
    <rect x="250" y="70" width="180" height="70" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
    <text x="340" y="98" text-anchor="middle" font-weight="700" fill="#0E7490">token 序列</text>
    <text x="340" y="120" text-anchor="middle" font-size="11" fill="#5A6172">今 / 天 / 天气 / 真 / 好</text>
    <rect x="470" y="70" width="180" height="70" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
    <text x="560" y="98" text-anchor="middle" font-weight="700" fill="#6D28D9">整数 id</text>
    <text x="560" y="120" text-anchor="middle" font-size="11" fill="#5A6172">[101, 102, 8731, 105, 106]</text>
    <rect x="690" y="70" width="180" height="70" rx="9" fill="#F0FDF4" stroke="#16A34A" stroke-width="2"/>
    <text x="780" y="98" text-anchor="middle" font-weight="700" fill="#15803D">向量</text>
    <text x="780" y="120" text-anchor="middle" font-size="11" fill="#5A6172">每行查 embedding 表</text>
  </g>
  <g stroke="#64748B" stroke-width="2" marker-end="url(#arrow11)">
    <defs><marker id="arrow11" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#64748B"/></marker></defs>
    <line x1="210" y1="105" x2="246" y2="105"/>
    <line x1="430" y1="105" x2="466" y2="105"/>
    <line x1="650" y1="105" x2="686" y2="105"/>
  </g>
  <text x="450" y="180" text-anchor="middle" font-size="12" fill="#1A1F2E">编码：文本 → token → id；解码：id → token → 文本</text>
  <text x="450" y="204" text-anchor="middle" font-size="11" fill="#B91C1C">换 tokenizer = 换词表和切分，旧 checkpoint 的 id 与向量全部对不上。</text>
</svg>
<p class="figure-caption"><strong>图 12-2</strong> 文本→token→id→向量的完整链路：tokenizer 负责前两步，embedding 表负责最后一步；训练与推理必须共用同一套 tokenizer 和 id 空间。</p>
</div>


### 特殊 token 与角色边界

对话模型还需要特殊 token 标记角色和停止。它们必须登记进词表，才会被当成一个 token；如果照抄一个词表里没有的标记，它会被切成多个普通 token，角色边界就消失了。`<|im_end|>` 通常同时是 `eos_token`，训练时是否算 loss、推理时是否停止，都依赖它。训练和推理还必须使用同一套特殊 token 与同一份 chat template，否则角色和停止位置会错位。项目里的具体 id 与模板在第 19 章核对。

### 它影响什么

- **上下文窗口**：窗口按 token 数算，不按字数算；
- **计费**：API 通常按输入/输出 token 计费；
- **截断**：长文档可能在你以为「还没超」时就被截断；
- **训练成本**：序列越长，注意力 O(n²) 和 KV Cache 越大；
- **词向量**：embedding 表的行数是词表大小，不是汉字数。

一个实用估算：中文常见文本大约 1 个汉字 ≈ 0.5–1 个 token，代码和罕见符号可能更多；具体要用实际 tokenizer 数，不要按字数猜。比如同样一段 1000 字的中文，如果平均 0.7 token/字，大约是 700 token；换一个切得更碎的 tokenizer，可能变成 1200 token。8K 窗口在前一种切法下能放约 11 段，在后一种切法下只能放约 6 段——窗口、费用和截断点都会跟着变。

<figure class="chart-figure" data-chart="token-budget" data-fallback="../diagrams/token-budget.svg">
  <div class="chart-stage" role="img" aria-label="动画柱状图：1000 字文档在 0.5 到 1.2 token 每字四种切分下 token 数从 500 增到 1200，8K 窗口容量从 16 篇降到 6 篇"></div>
  <noscript><img src="../diagrams/token-budget.svg" alt="动画柱状图：1000 字文档在 0.5 到 1.2 token 每字四种切分下 token 数从 500 增到 1200，8K 窗口容量从 16 篇降到 6 篇"></noscript>
  <figcaption>图 12-3　动画按切分从粗到细（0.5→1.2 token/字）依次标出。同样 1000 字，token 数从 500 增到 1200，8K 窗口能放的篇数从 16 降到 6。0.5–0.7 来自本章三句实测（0.45–0.71 token/字），1.0–1.2 是代码与罕见符号的保守估计；实际值以手里的 tokenizer 为准。</figcaption>
</figure>

### 和后续章节的关系

本章只建立接口直觉：token id 怎么来、token 数影响什么。第 14 章的词向量用 token id 查表；第 17 章的注意力按 token 位置计算；第 18 章把这些 token 表示组合成 Transformer。

第 19 章会深入项目 tokenizer 的实现。字节级 BPE 的 merges 表、词表 6400、特殊 token 的真实 id、chat template 与 strawberry 数错 r 的调试。本章不展开这些算法与项目配置，也不重复第 19 章的练习——本章观察默认三句的字符/token 比例，第 19 章修改 `test_sentences` 做中英混合与 emoji 实测。先把「文本 → token → id」串起来，后面才不会把 token、字、词混为一谈。

## 本章知识卡

### 卡 1：字数为什么不一定等于 token 数

- **问题**：字数为什么不一定等于 token 数？
- **30 秒直觉**：token 像积木，不是按汉字个数切，而是按常见片段切。
- **看图**：图 12-1。先找输入、输出和结论，再读图注。
- **手算/演示**：把“我爱大模型”和“I love LLMs”分别数 token，比较差异。
- **一句话定义**：token 是模型处理文本的最小单位，可能是一个字、一个词或半个词。
- **常见误会**：把字数当 token 数。
- **检查题**：能画出「文本 → token → id → embedding」的链路。

### 卡 2：BPE 合并的直觉

- **问题**：BPE 合并的直觉？
- **30 秒直觉**：像把最常一起出现的两块积木粘成一块，反复粘，词表就长大。
- **看图**：图 12-2。先找输入、输出和结论，再读图注。
- **手算/演示**：给 6 个字符的语料，手动做 3 次最高频相邻合并。
- **一句话定义**：BPE 反复合并高频相邻片段，用有限词表覆盖常见词和生词。
- **常见误会**：训练和推理换 tokenizer。
- **检查题**：能用自己的话说清子词分词为什么能兼顾常见词和罕见词。

### 卡 3：token 数为什么直接影响成本和上下文

- **问题**：token 数为什么直接影响成本和上下文？
- **30 秒直觉**：token 是计费米尺，也是上下文抽屉的容量单位。
- **看图**：图 12-3。先找输入、输出和结论，再读图注。
- **手算/演示**：一段 1000 token 的文本，按每千 token 价格算一次成本。
- **一句话定义**：API 按 token 计费，上下文窗口也按 token 计数。
- **常见误会**：特殊 token 没登记进词表。
- **检查题**：能说出 token 数影响的三件事。

## 本章术语卡

- **Token**：模型处理文本的最小单位；解决：把字符串变成整数序列。
- **分词器**：文本与 token 序列互转的工具；解决：统一训练与推理的切分。
- **BPE**：反复合并高频相邻片段的子词算法；解决：平衡词表大小与未登录词。
- **N-gram**（延伸）：用前 n-1 个词预测下一个词的统计模型；解决：语言模型的最小原型。
- **Embedding**（延伸）：把离散 id 映射成连续向量；解决：让词义可以计算。

## 总结

tokenizer 是文本和模型之间的接口：文本先被切成 token，再映射成整数 id；BPE 用子词平衡词表大小和序列长度；特殊 token 标记角色与停止。token 数决定上下文、成本、截断和注意力开销；训练与推理必须使用同一个 tokenizer。

## 常见错误

- **把字数当 token 数**。中文、代码、符号的 token 密度不同，按字数估会系统性偏差。
- **训练和推理换 tokenizer**。id 与切分都变了，模型看到的分布已经不同。
- **特殊 token 没登记进词表**。角色标记被切成普通字符，chat template 失效。
- **以为 token 越大越好**。词表变短序列，但 embedding/输出层参数和稀疏性也上升。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能画出「文本 → token → id → embedding」的链路；
- [ ] 能用自己的话说清子词分词为什么能兼顾常见词和罕见词；
- [ ] 能说出 token 数影响的三件事；
- [ ] 知道训练和推理为什么必须共用 tokenizer。

<div class="think-box exercise-box" id="exercises-ch10b">
<div class="think-box-title">练习</div>
          <ol>
            <li>为什么「一个字 = 一个 token」的假设在中文、代码和表情上都不可靠？</li>
            <li>同一段文本换一个 tokenizer，token 数会变吗？训练和推理为什么必须共用同一个 tokenizer？</li>
          <li>运行 `uv run python labs/15_tokenizer.py`，不修改脚本，记录默认三句各自的 `字符数` 和 `Token 数量`，用「字符数 ÷ token 数」估算每句的比例，并解释为什么上下文预算不能按字数做。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>中文没有空格，字符数量与语义单位不一一对应；代码和表情由多字节符号组成，可能被拆成多个字节级 token；同一个词在不同上下文中的切分也可能不同。</li>
              <li>会变。不同 tokenizer 的词表和合并规则不同，同一句话可能切成不同数量、不同边界的 token；id 空间也跟着变，旧 checkpoint 的 embedding 权重会对不上。训练和推理必须共用同一个 tokenizer，否则模型看到的输入分布已经不同。</li>
              <li>默认三句是 10 字符 / 6 token（约 1.67 字符/token）、11 字符 / 5 token（约 2.2）、7 字符 / 5 token（约 1.4）。比例并不固定，代码、数字和表情还会更碎；所以上下文窗口、费用和截断都要按实际 token 数估算，不能按字数推算。</li></ol>
          </details>
        </div>
