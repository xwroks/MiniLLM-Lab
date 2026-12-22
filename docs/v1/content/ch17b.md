---
id: ch17b
order: 20
number: '21'
section: 训练与推理
title: 数据工程（Data Engineering）：数据质量决定模型上限
nav_title: 数据工程：数据质量
subtitle: 清洗、去重、配比与防污染决定训练质量
level: 进阶
path: 主线
math_level: 2
code_level: 3
visual_min: 3
practice_min: 3
archetype: concept
duration: 35
prereq:
- ch16
- ch17
objectives:
- 能列出Pretraining数据的四类质量问题，并给每条一个可执行检查
- 能解释Deduplication、质量过滤、去污染、配比各自影响训练中的哪一段
- 能写出一个最小数据验收清单，而不是只看文件大小
objective_exercises:
- [1]
- [2]
- [3]

labs:
- labs/34_data_pipeline.py
experiments:
- experiments/05_data_quality.py
commands:
- uv run python labs/34_data_pipeline.py
- uv run python experiments/05_data_quality.py
- uv run MiniLLM-Lab prepare --synthetic
format: markdown---

### 开场问题

同一份代码、同一个随机种子、同一套超参，两个人跑出来的 Loss 曲线却不一样。最常见的原因不是模型，而是数据：一个人用的是 `text` 字段，另一个人是 `instruction` / `output`；一份语料有 3% 重复，另一份去过重；一份把测试题混进了训练集。

模型只是在拟合你给它的分布。数据里有什么、重复多少、怎么配比，都会直接变成模型的行为。**数据工程不是清洗文件的杂活，它决定模型能力的上限。**

### 最小方案：有文本就训

最省事的方案是：

```python
records = [json.loads(line) for line in open("data/raw/pretrain.jsonl")]
tokens = [tokenizer(r["text"]) for r in records]
```

它默认了四个假设：字段刚好对、没有重复、长度接近、数据永远不会换。真实项目里这四个假设通常一个都不成立。更稳的做法是把数据当成一条**可验证的流水线**：规范化 → Deduplication → 打散 → 落盘 → 分桶 → 指纹。

<div class="figure">
<svg style="max-width:1000px" viewBox="0 0 1000 280" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="数据流水线六个阶段：规范化统一字段与编码，Deduplication删除重复，打散避免顺序偏差，落盘写入分片，分桶按长度组织，指纹记录版本与来源">
  <title>数据不是“读进来就训”，而是一条六段流水线</title>
  <text x="500" y="26" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">六段流水线：每一段都要留下可检查的记录</text>
  <g font-size="14">
    <rect x="20" y="60" width="145" height="92" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
    <text x="92" y="86" text-anchor="middle" font-weight="700" fill="#1D4ED8">1 规范化</text>
    <text x="92" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">统一字段 / 编码</text>
    <text x="92" y="130" text-anchor="middle" font-size="13" fill="#5A6172">text、instruction…</text>
    <rect x="185" y="60" width="145" height="92" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
    <text x="257" y="86" text-anchor="middle" font-weight="700" fill="#0E7490">2 Deduplication</text>
    <text x="257" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">精确 + 近似</text>
    <text x="257" y="130" text-anchor="middle" font-size="13" fill="#5A6172">哈希 / MinHash</text>
    <rect x="350" y="60" width="145" height="92" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
    <text x="422" y="86" text-anchor="middle" font-weight="700" fill="#6D28D9">3 打散</text>
    <text x="422" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">固定 seed 混洗</text>
    <text x="422" y="130" text-anchor="middle" font-size="13" fill="#5A6172">避免顺序偏差</text>
    <rect x="515" y="60" width="145" height="92" rx="9" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
    <text x="587" y="86" text-anchor="middle" font-weight="700" fill="#C2410C">4 落盘</text>
    <text x="587" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">分片写文件</text>
    <text x="587" y="130" text-anchor="middle" font-size="13" fill="#5A6172">可复现的 shard</text>
    <rect x="680" y="60" width="145" height="92" rx="9" fill="#F0FDF4" stroke="#16A34A" stroke-width="2"/>
    <text x="752" y="86" text-anchor="middle" font-weight="700" fill="#15803D">5 分桶</text>
    <text x="752" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">按长度组织</text>
    <text x="752" y="130" text-anchor="middle" font-size="13" fill="#5A6172">减少 padding</text>
    <rect x="845" y="60" width="135" height="92" rx="9" fill="#FEF2F2" stroke="#DC2626" stroke-width="2"/>
    <text x="912" y="86" text-anchor="middle" font-weight="700" fill="#B91C1C">6 指纹</text>
    <text x="912" y="110" text-anchor="middle" font-size="13" fill="#1A1F2E">版本 / 来源</text>
    <text x="912" y="130" text-anchor="middle" font-size="13" fill="#5A6172">数据卡</text>
  </g>
  <g stroke="#64748B" stroke-width="2" marker-end="url(#arrow20)">
    <defs><marker id="arrow20" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#64748B"/></marker></defs>
    <line x1="165" y1="106" x2="181" y2="106"/>
    <line x1="330" y1="106" x2="346" y2="106"/>
    <line x1="495" y1="106" x2="511" y2="106"/>
    <line x1="660" y1="106" x2="676" y2="106"/>
    <line x1="825" y1="106" x2="841" y2="106"/>
  </g>
  <text x="500" y="190" text-anchor="middle" font-size="14" fill="#1A1F2E">每一段都产出可检查的数字：Deduplication率、PII 命中、benchmark 覆盖率、分片数、指纹。</text>
  <text x="500" y="218" text-anchor="middle" font-size="13" fill="#B91C1C">没有记录的清洗 = 无法复现；换一台机器或换一次运行，结果就可能不同。</text>
  <text x="500" y="252" text-anchor="middle" font-size="13" fill="#5A6172">顺序很重要：Deduplication必须在划分训练/验证之前，否则验证集会被训练集污染。</text>
</svg>
<p class="figure-caption"><strong>图 21-1</strong> 数据流水线六段：规范化、Deduplication、打散、落盘、分桶、指纹；每一段都要留下可检查的数字，才能复现和追责。</p>
</div>


### 数据来源：先问能不能用

Pretraining语料通常来自网页、书籍、代码、百科、论文和合成数据。第一件事不是下载，而是记录**来源、许可和用途**：

- 网页抓取要遵守站点条款与 robots 约定，保留 URL、抓取时间和许可证；
- 书籍、论文、代码要确认授权范围，不要把「能读到」当成「能训练」；
- 用户数据要先做 PII 扫描与脱敏，能删除就删除，不能删除要记录风险；
- 合成数据要标记生成模型、提示词和过滤规则，避免把模型的错误再喂回模型。

来源记录不是形式主义。出了问题要能回答：这条样本从哪来、为什么留下、谁批准过。

字段格式、数据集转换、`prepare` 命令与数据卡模板见 <a href="../../data-guide.md">docs/data-guide.md（共享操作手册，Pretraining / SFT / DPO 通用）</a>；本章只讲数据工程判断，不重复操作手册。

### 质量过滤：把噪声挡在训练前

低质量样本不会让训练报错，只会让模型学到坏习惯。常用检查包括：

- **长度**：过短缺少上下文，过长可能是一整页模板或日志；
- **语言**：用语言识别器过滤目标语言之外的片段，别把乱码当多语言；
- **重复**：段落级重复、模板句、导航栏、版权声明；
- **符号比例**：大量标点、HTML 标签、控制字符通常是垃圾；
- **安全**：成人内容、仇恨、恶意代码、个人隐私。

规则过滤便宜但覆盖面有限，分类器泛化更好但会误伤。实际做法是「规则先筛掉明显垃圾，分类器再打分，人工抽检校准阈值」，并保留每条规则命中的样本，方便以后回看。

### 去重（Deduplication）：重复样本会改变分布

重复不是「多训几遍」这么简单。它会让某些段落被反复学习，改变有效Data Mixture，也可能让 benchmark 题目通过重复进入训练集。至少要分两层：

1. **精确Deduplication**：对规范化后的内容做哈希，完全相同的只留一份；
2. **近似Deduplication**：用 MinHash / SimHash 找「只改了几个字」的副本。

Deduplication要在**划分训练/验证之前**做。先Deduplication再划分，才能避免同一段内容同时出现在两侧；先去划分再Deduplication，验证集会被训练集污染。Deduplication率本身也是验收指标：如果网页语料Deduplication率异常低，通常说明抓取或规范化出了问题。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 270" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Deduplication与划分顺序对比：先Deduplication再划分，验证集干净；先划分再Deduplication，同一段内容可能同时出现在训练集和验证集，造成泄漏">
  <title>顺序错了，验证集就会被污染</title>
  <text x="230" y="28" text-anchor="middle" font-size="16" font-weight="700" fill="#15803D">正确：先Deduplication，再划分</text>
  <text x="670" y="28" text-anchor="middle" font-size="16" font-weight="700" fill="#B91C1C">错误：先划分，再Deduplication</text>
  <g font-size="13">
    <rect x="40" y="52" width="360" height="50" rx="8" fill="#F0FDF4" stroke="#16A34A"/>
    <text x="220" y="82" text-anchor="middle" fill="#166534">全量语料 → 精确/近似Deduplication</text>
    <rect x="40" y="120" width="170" height="50" rx="8" fill="#EFF6FF" stroke="#3B82F6"/>
    <text x="125" y="150" text-anchor="middle" fill="#1D4ED8">训练集</text>
    <rect x="230" y="120" width="170" height="50" rx="8" fill="#FFF7ED" stroke="#EA580C"/>
    <text x="315" y="150" text-anchor="middle" fill="#C2410C">验证集</text>
    <line x1="220" y1="102" x2="125" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <line x1="220" y1="102" x2="315" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <text x="220" y="196" text-anchor="middle" fill="#15803D">同一段内容只会在一边</text>
    <rect x="480" y="52" width="360" height="50" rx="8" fill="#FEF2F2" stroke="#DC2626"/>
    <text x="660" y="82" text-anchor="middle" fill="#991B1B">全量语料 → 先切训练/验证</text>
    <rect x="480" y="120" width="170" height="50" rx="8" fill="#EFF6FF" stroke="#3B82F6"/>
    <text x="565" y="150" text-anchor="middle" fill="#1D4ED8">训练集</text>
    <rect x="670" y="120" width="170" height="50" rx="8" fill="#FFF7ED" stroke="#EA580C"/>
    <text x="755" y="150" text-anchor="middle" fill="#C2410C">验证集</text>
    <line x1="660" y1="102" x2="565" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <line x1="660" y1="102" x2="755" y2="116" stroke="#64748B" stroke-width="1.5"/>
    <rect x="540" y="128" width="100" height="34" rx="6" fill="#FEE2E2" stroke="#DC2626" stroke-dasharray="4 3"/>
    <text x="590" y="150" text-anchor="middle" fill="#B91C1C">同一段副本</text>
    <rect x="700" y="128" width="100" height="34" rx="6" fill="#FEE2E2" stroke="#DC2626" stroke-dasharray="4 3"/>
    <text x="750" y="150" text-anchor="middle" fill="#B91C1C">同一段副本</text>
    <text x="660" y="196" text-anchor="middle" fill="#B91C1C">验证集泄漏：分数虚高</text>
  </g>
  <text x="450" y="240" text-anchor="middle" font-size="13" fill="#5A6172">先Deduplication再划分，验证集才能代表“没见过的数据”；这个顺序比Deduplication算法本身更容易被忽略。</text>
</svg>
<p class="figure-caption"><strong>图 21-2</strong> Deduplication与划分的顺序对比：先Deduplication再划分，验证集干净；先划分再Deduplication，同一段内容可能同时落在两侧，造成验证集泄漏和分数虚高。</p>
</div>


### 去污染：基准测试（Benchmark）集不能进训练集

Data Contamination指测试题、答案或与测试题高度相似的文本出现在训练语料里。它会让榜单分数虚高，而且很难完全排除。最低限度要做：

- 对常用 benchmark 做 n-gram 重叠检查；
- 命中样本从训练集删除，并记录删除数量；
- 报告里写清「用了哪些 benchmark、做了哪种去污染、还剩多少风险」。

去污染不是一次性的。换数据、换 benchmark、换切分方式，都要重新跑。

<figure class="chart-figure" data-chart="data-quality-funnel" data-fallback="../diagrams/data-quality-funnel.svg">
  <div class="chart-stage" role="img" aria-label="动画柱状图：7 条原始样本经精确Deduplication剩 5 条，再经 benchmark 去污染剩 4 条；PII 命中 2 处，Deduplication率 28.6%"></div>
  <noscript><img src="../diagrams/data-quality-funnel.svg" alt="动画柱状图：7 条原始样本经精确Deduplication剩 5 条，再经 benchmark 去污染剩 4 条；PII 命中 2 处，Deduplication率 28.6%"></noscript>
  <figcaption>图 21-3　三道门禁的通过量：7 条原始样本经精确Deduplication剩 5 条，再经 benchmark 去污染剩 4 条；Deduplication率 28.6%，PII 命中 2 处，benchmark 5-gram 覆盖率最高 100%。这是最小合成实验，真实项目还要看数据规模与分布。</figcaption>
</figure>

### 配比与课程：不是越多越好

Data Mixture决定模型偏科。网页多，模型更会写网页；代码少，代码能力就弱；数学数据少，推理题就吃亏。配比没有 universal 答案，要靠小规模消融实验：

- 先定一个**基础配比**，保证通用语言能力；
- 再给目标领域加权，但不要让单一来源超过一半；
- 记录每个来源的采样权重、Token 数和 epoch 数；
- 小模型上验证有效后，再放大到正式训练。

课程学习（先易后难、先短后长）可以尝试，但它不是万能药。对大多数项目，先把Deduplication、去污染和配比做干净，收益比复杂课程更大。

### 分词、打包与划分

数据进入模型前还要过 Tokenizer：

- **fertility**：同样一段中文，不同 Tokenizer 产生的 Token 数可能差很多；Context Window和成本都按 Token 算；
- **截断**：超长样本要截断并记录比例，不能静默丢弃；
- **打包**：把多条短样本拼进一个序列，用 attention 边界或文档边界防止跨样本Attention；
- **划分**：按内容哈希做确定性 train/val 划分，保证同 seed 可复现；
- **指纹**：记录 Tokenizer、数据文件、划分与 meta 的指纹，换数据后能发现。

这些细节在第 42 章会落到代码；这里先记住：**Data Pipeline要能回答「这份数据是什么、从哪来、怎么切、怎么划分」**。

### 最小验收清单

在开始训练前，至少回答下面六个问题：

1. 每条记录的结构一致吗？
2. Deduplication前后各多少条，Deduplication率是多少？
3. PII 扫描命中了多少，处理方式是什么？
4. benchmark 去污染删掉了多少样本？
5. 每个来源的 Token 数和采样权重是多少？
6. train/val 划分和 Tokenizer 指纹是否已记录？

这六个问题都能给出数字，数据才算「可训练」；只看文件大小，等于没验收。

### 数据卡与模型卡

训练和发布时，至少各留一张「卡」，让后来的人不用读代码猜：

- **数据卡（dataset card）**：来源、许可、时间范围、语言、条数与 Token 数、Deduplication率、PII 处理、benchmark 去污染、已知偏差；
- **模型卡（model card）**：底座、训练数据、训练阶段、超参、评估结果、已知失败场景、预期用途与禁止用途、硬件与推理成本。

卡不是营销页。它要能让别人复现你的评估，并知道「这份数据/这个模型不能用来做什么」。数据或许可变化时，先更新卡，再发布新版本；没有卡的 checkpoint 不应该被当作可交付产物。

## 本章知识卡

### 卡 1：数据来源和清洗在洗什么

- **问题**：数据来源和清洗在洗什么？
- **30 秒直觉**：像做饭前挑菜、洗泥、去烂叶，原料不干净后面全白搭。
- **看图**：图 21-1。先找输入、输出和结论，再读图注。
- **手算/演示**：给 5 条脏数据，各写一个清洗动作。
- **一句话定义**：数据来源决定覆盖，清洗去掉乱码、广告、重复和有害内容。
- **常见误会**：只看文件大小，不看 Token 数和Deduplication率。
- **检查题**：能说出质量过滤、Deduplication、去污染、配比各自解决什么问题。

### 卡 2：去重和数据配比为什么影响训练

- **问题**：Deduplication和配比为什么影响训练？
- **30 秒直觉**：同样的菜重复十遍会盖过别的味道；配比就是菜单比例。
- **看图**：图 21-2。先找输入、输出和结论，再读图注。
- **手算/演示**：给 100 条数据里 60 条重复，算Deduplication后还剩多少条。
- **一句话定义**：Deduplication防止模型背样本，配比控制代码、中文、英文等数据份额。
- **常见误会**：先划分再去做重。
- **检查题**：能解释为什么Deduplication必须在划分之前做。

### 卡 3：数据污染（Data Contamination）为什么让评测失真

- **问题**：Data Contamination为什么让评测失真？
- **30 秒直觉**：考试前把答案混进练习册，分数再高也不代表会做。
- **看图**：图 21-3。先找输入、输出和结论，再读图注。
- **手算/演示**：说出两种检查污染的方法：n-gram 重叠、测试集时间切分。
- **一句话定义**：测试题混进训练语料，模型可能记住答案而不是学会推理。
- **常见误会**：把 benchmark 混进Pretraining语料。
- **检查题**：能给出一个包含 Token 数、Deduplication率、PII、污染和指纹的验收清单。

## 本章术语卡

- **Data Cleaning**：去除乱码、广告、模板噪声、重复和有害内容的数据处理步骤。 作用：提高训练语料质量，减少无效 Token 和噪声。 [词典](../site/glossary.html#term-data-cleaning)
- **Deduplication**：删除完全相同或高度相似的训练样本。 作用：防止模型重复背诵、分布偏移以及验证集泄漏。 [词典](../site/glossary.html#term-deduplication)
- **Data Mixture**：不同来源、语言和领域数据在训练中的采样比例。 作用：决定模型能力的分布与偏科程度。 [词典](../site/glossary.html#term-data-mixture)
- **Data Contamination**：评测题或答案出现在训练数据中，导致分数虚高、评估失真。 作用：提醒学习者检查训练与评测数据是否隔离。 [词典](../site/glossary.html#term-data-contamination)
- **Token**：模型读写文本的最小单位，可能对应一个字、词或子词片段。 作用：把原始文本变成模型可处理的整数序列。 [词典](../site/glossary.html#term-token)

## 总结

数据工程的核心不是把文件洗干净，而是把「模型看到的分布」变成可解释、可复现、可验收的东西。来源与许可是底线，质量过滤和Deduplication决定信噪比，去污染保护评估，配比决定能力偏向，分词、打包和指纹保证训练可复现。模型上限往往由数据决定，先把数据做对，再谈模型和算力。

## 常见错误

- **只看文件大小，不看 Token 数和Deduplication率**。文件大不代表有效 Token 多，重复和垃圾会稀释训练信号。
- **先划分再去做重**。同一段内容可能同时进入训练集和验证集，验证 Loss 会虚低。
- **把 benchmark 混进Pretraining语料**。分数会虚高，而且无法用后处理补救。
- **忽略来源许可与 PII**。能下载不等于能训练，能训练不等于能保留个人信息。
- **对不同 Tokenizer 的 loss/PPL 直接比较**。分词方式变了，分母和序列长度都变了，数字不可比。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能说出质量过滤、Deduplication、去污染、配比各自解决什么问题；
- [ ] 能解释为什么Deduplication必须在划分之前做；
- [ ] 能给出一个包含 Token 数、Deduplication率、PII、污染和指纹的验收清单；
- [ ] 能说明更换 Tokenizer 后哪些指标不能直接比较。

<div class="think-box exercise-box" id="exercises-ch17b">
<div class="think-box-title">练习</div>
          <ol>
            <li>为什么说数据质量决定模型上限？请从「分布」和「有效 Token」两个角度回答。</li>
            <li>精确Deduplication和近似Deduplication各解决什么问题？为什么Deduplication必须发生在 train/val 划分之前？</li>
          <li>运行 `uv run python labs/34_data_pipeline.py`，只把脚本里的 `SHUFFLE_SEED` 从 7 改成 8（不要动 `CORPUS_SEED`），再运行一次；再运行 `uv run python experiments/05_data_quality.py`，记录Deduplication率、PII 命中和 benchmark 重叠，比较两个脚本各验证Data Pipeline的哪一层。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>模型拟合的是训练数据的分布；重复、垃圾和污染会改变有效配比，让模型把噪声当规律。有效 Token 决定每一步Gradient来自多少真实内容，文件大小不等于有效 Token 数。</li>
              <li>精确Deduplication删除完全相同的内容，近似Deduplication删除只改少量字符的副本。先划分再去做重会让同一段内容同时落在训练集和验证集，造成验证泄漏；先Deduplication再划分才能保证两侧独立。</li>
              <li>脚本把「生成合成语料的种子」和「打散顺序的种子」拆成了 `CORPUS_SEED` 与 `SHUFFLE_SEED`。只改 `SHUFFLE_SEED` 时，文本内容、Deduplication条数（122 条原始记录去掉 2 条重复，保留 120 条）和 Token 总数都不变；变化的是打散顺序、每个 batch 的组合、随机取样的 padding 比例，以及 `tokens.bin` 的指纹（Token 排列变了）。分桶 padding 只由长度排序决定，不随 shuffle 变；要换一批合成文本才改 `CORPUS_SEED`。真实项目里同理：数据内容版本和采样顺序版本要分开记录，否则无法判断指标变化来自数据还是来自顺序。</li></ol>
          </details>
        </div>
