---
id: ch18b
order: 22
number: '23'
section: 训练与推理
title: 规模定律（Scaling Law）：参数、数据与算力怎么配
nav_title: 规模定律（Scaling Law）
subtitle: Scaling Law 告诉我们在哪里加投入
level: 进阶
path: 进阶
math_level: 3
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 35
prereq:
- ch18
objectives:
- 能解释为什么参数量和 Token 数要一起增长，而不是只堆参数
- 能用给定算力估算大致的参数量与 Token 预算，并说明公式的假设
- 能说出Scaling Law不能保证什么，以及它和 MoE、LoRA、Quantization的关系
objective_exercises:
- [1]
- [3]
- [2]

labs: []
experiments:
- experiments/04_scaling_laws.py
commands:
- uv run python experiments/04_scaling_laws.py
format: markdown---

### 开场问题

「模型参数越多越强」听起来很直观，但现实里经常看到相反的例子：一个更大的模型，训练 Token 不够，表现反而不如一个更小、训练更充分的模型；或者两个参数量相同的模型，一个只读了 1 个 epoch，另一个读了 10 个 epoch，差距很大。

如果算力有限，应该把预算花在参数、Token 还是数据质量上？这不是拍脑袋的问题，Scaling Law试图给出可检验的数量关系。

### 最小方案：只把模型做大

最朴素的做法是「参数翻倍，能力就翻倍」。它忽略了两个约束：

- **训练 Token 数**：参数变多，如果数据不够，模型会「欠训练」，大量容量没有被喂饱；
- **训练算力**：每一步前向和反向的成本都随参数量上升，固定算力下能走的步数会下降。

所以「大模型」不是免费的。固定算力时，参数、Token 和步数三者互相挤占，必须一起选。

### 经验规律：损失随规模下降

Kaplan 等人的工作发现，在足够大的范围内，Cross-Entropy Loss 随参数量、数据量和算力呈近似幂律下降；Chinchilla 进一步指出，在固定训练算力下，参数量和 Token 数要按比例一起增长，常见起点约为 **每个参数 20 个 Token**。

常用近似是：

```text
训练算力 C ≈ 6 × N × D
N = 参数量，D = 训练 token 数
```

系数 6 来自前向与反向的粗略合并；不同实现、并行方式和精度会改变它。把 `D ≈ 20N` 代进去，得到 `C ≈ 120N²`，于是：

```text
N ≈ sqrt(C / 120)
D ≈ 20N
```

这给出的是**数量级**，不是精确答案。真正的配比要在自己的数据、架构和硬件上做小规模消融。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 310" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="固定算力下的参数与 Token 权衡曲线：参数量增加时 Token 数必须减少，20 Token 每参数是训练算力最优的起点">
  <title>固定算力 C ≈ 6ND：参数和 Token 不能同时无限加</title>
  <line x1="90" y1="260" x2="840" y2="260" stroke="#94A3B8" stroke-width="2"/>
  <line x1="90" y1="260" x2="90" y2="40" stroke="#94A3B8" stroke-width="2"/>
  <text x="840" y="286" text-anchor="end" font-size="14" fill="#5A6172">参数量 N →</text>
<text x="92" y="40" text-anchor="end" font-size="14" fill="#5A6172">Token 数 D →</text>
  <path d="M130,70 C220,150 300,205 420,230 C540,252 680,256 820,258" fill="none" stroke="#3B82F6" stroke-width="3"/>
  <text x="300" y="130" font-size="14" fill="#1D4ED8">同一条 C ≈ 6ND 等算力线</text>
  <text x="300" y="152" font-size="13" fill="#5A6172">参数多一点，Token 就得少一点</text>
  <line x1="120" y1="250" x2="620" y2="80" stroke="#EA580C" stroke-width="2" stroke-dasharray="6 5"/>
  <text x="560" y="74" font-size="14" fill="#C2410C">D ≈ 20N（训练最优起点）</text>
  <circle cx="470" cy="160" r="7" fill="#16A34A" stroke="#FFFFFF" stroke-width="2"/>
  <text x="486" y="156" font-size="14" fill="#15803D">推荐配比附近</text>
  <text x="486" y="176" font-size="13" fill="#5A6172">不是唯一答案，要在自己的数据上消融</text>
  <text x="465" y="296" text-anchor="middle" font-size="13" fill="#B91C1C">只堆参数、不补 Token，会“欠训练”；只堆 Token、参数太小，容量又不够。</text>
</svg>
<p class="figure-caption"><strong>图 23-1</strong> 固定算力下的参数—Token 权衡：C ≈ 6ND 是一条等算力曲线，参数量增加时 Token 数必须减少；D ≈ 20N 是训练算力最优的起点，不是推理成本最优。</p>
</div>


### 算一笔账

假设你有 `1e20` FLOPs 的训练预算，按上面的粗算：

- 参数量约 `sqrt(1e20 / 120) ≈ 9.1×10^8`，也就是约 9 亿参数；
- Token 数约 `20 × 9.1×10^8 ≈ 1.8×10^10`，约 180 亿 Token。

如果把预算提高到 `1e22`，参数量约 91 亿，Token 约 1820 亿。注意：**算力放大 100 倍，参数量只放大 10 倍，Token 也放大 10 倍**，不是任意一项独吞。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 260" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="三档训练算力对应的参数量与 Token 数：1e18 约 0.91 亿参数、18 亿 Token；1e20 约 9.1 亿参数、180 亿 Token；1e22 约 91 亿参数、1820 亿 Token；算力乘 100，参数和 Token 各乘 10">
  <title>算力乘 100，参数和 Token 各乘 10</title>
  <text x="450" y="26" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">三档预算：算力 ×100 → 参数 ×10、Token ×10</text>
  <g font-size="14">
    <rect x="30" y="55" width="260" height="55" rx="8" fill="#EFF6FF" stroke="#3B82F6"/>
    <text x="160" y="78" text-anchor="middle" font-weight="700" fill="#1D4ED8">C = 1e18</text>
    <text x="160" y="98" text-anchor="middle" font-size="13" fill="#5A6172">N ≈ 0.91 亿，D ≈ 18 亿</text>
    <rect x="320" y="55" width="260" height="55" rx="8" fill="#ECFEFF" stroke="#0891B2"/>
    <text x="450" y="78" text-anchor="middle" font-weight="700" fill="#0E7490">C = 1e20</text>
    <text x="450" y="98" text-anchor="middle" font-size="13" fill="#5A6172">N ≈ 9.1 亿，D ≈ 180 亿</text>
    <rect x="610" y="55" width="260" height="55" rx="8" fill="#F0FDF4" stroke="#16A34A"/>
    <text x="740" y="78" text-anchor="middle" font-weight="700" fill="#15803D">C = 1e22</text>
    <text x="740" y="98" text-anchor="middle" font-size="13" fill="#5A6172">N ≈ 91 亿，D ≈ 1820 亿</text>
  </g>
  <g stroke="#64748B" stroke-width="2" marker-end="url(#arrow22b)">
    <defs><marker id="arrow22b" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#64748B"/></marker></defs>
    <line x1="290" y1="82" x2="316" y2="82"/>
    <line x1="580" y1="82" x2="606" y2="82"/>
  </g>
  <text x="450" y="140" text-anchor="middle" font-size="14" fill="#B91C1C">算力 ×100，N 和 D 都只 ×10；平方根关系决定了“单堆一项”会很快失衡。</text>
  <g font-size="13" fill="#5A6172">
    <text x="450" y="174" text-anchor="middle">N ≈ sqrt(C / 120)，D ≈ 20N；系数 6 是前向+反向的粗略合并。</text>
    <text x="450" y="198" text-anchor="middle">这是数量级估算，不含 MoE、推理成本和数据质量差异。</text>
  </g>
  <text x="450" y="232" text-anchor="middle" font-size="13" fill="#15803D">实际配比要在自己的数据、架构和硬件上做小规模消融，不要照搬 20 token/param。</text>
</svg>
<p class="figure-caption"><strong>图 23-2</strong> 三档算力预算的数量级：C 从 1e18 到 1e22 放大一万倍，N 与 D 各放大一百倍；相邻两档算力差 100 倍时，N 与 D 各增 10 倍。</p>
</div>


另外，`20 token/param` 是训练算力最优的起点，不是推理最优。后续模型常故意「过训练」（每参数几十到几百 Token），用小模型换更低推理成本；这时比较的是总拥有成本，而不是单看训练 Loss。

运行 `uv run python experiments/04_scaling_laws.py` 可以看到三档预算的估算，并把公式的假设写在输出里。

<figure class="chart-figure" data-chart="scaling-budget" data-fallback="../diagrams/scaling-budget.svg">
  <div class="chart-stage" role="img" aria-label="动画柱状图：训练算力 1e18、1e20、1e22 对应参数与 Token 预算各 1、10、100 倍，tokens per param 保持 20"></div>
  <noscript><img src="../diagrams/scaling-budget.svg" alt="动画柱状图：训练算力 1e18、1e20、1e22 对应参数与 Token 预算各 1、10、100 倍，tokens per param 保持 20"></noscript>
  <figcaption>图 23-3　三档算力预算的参数量：相邻两档算力相差 100 倍时，参数与 Token 各增 10 倍；从 1e18 到 1e22 共一万倍算力，参数与 Token 各增 100 倍，tokens/param 保持 20。按 C ≈ 6ND、D ≈ 20N 的数量级估算，不含 MoE 与推理成本；实际配比要在自己的数据与架构上做消融。</figcaption>
</figure>

### 规模定律（Scaling Law）不保证什么

Scaling Law只描述「在可比数据与架构下，Loss 大致怎么随规模变化」。它不保证：

- 数据质量差时，放大规模仍然能学到正确行为；
- Alignment、安全、引用和工具使用会随参数自动变好；
- 长上下文、Multimodal、推理能力会自然出现；
- 榜单分数能代表你的真实任务。

所以它适合做**预算分配和基线判断**，不适合当「更大一定更好」的营销话术。

### 与混合专家、LoRA、量化的关系

- **MoE**：总参数可以很大，但每个 Token 只激活一部分；Scaling Law描述的是计算路径上的激活参数和 Token，不是总参数。
- **LoRA**：冻结底座，只训练低秩增量；它改变的是可训练参数和Optimizer状态，不改变底座的前向计算量。
- **Quantization**：主要降低推理显存和带宽；它不自动减少训练所需的 FLOPs，也不改变 Token 预算。

一句话：Scaling Law回答「训练要花多少算力」，MoE/LoRA/Quantization回答「同样的算力或显存怎么花得更聪明」。它们互补，不互相替代。

### 对本项目的意义

MiniLLM-Lab 面向单卡和小模型，不可能复现 7B 级Pretraining。但Scaling Law仍然有用：

- 用 `doctor` 和显存预算决定模型宽度、层数和 batch；
- 用 Token 总数和 epoch 数判断「欠训练」还是「Overfitting」；
- 用固定 Tokenizer 和固定验证集比较不同配置，避免把分词差异当成模型差异；
- 把每次训练的参数量、Token 数、算力和数据指纹写进实验记录。

在小规模上验证「配比是否合理」，比盲目放大更可靠。

## 本章知识卡

### 卡 1：幂律为什么让“更大”有上限

- **问题**：幂律为什么让“更大”有上限？
- **30 秒直觉**：像往杯子里加糖，前几勺很甜，后面越来越尝不出差别。
- **看图**：图 23-1。先找输入、输出和结论，再读图注。
- **手算/演示**：算 10 的 −0.3 次方，感受指数为负时的下降速度。
- **一句话定义**：Loss随参数、数据、算力按幂律下降，边际收益递减。
- **常见误会**：只堆参数，不看 Token 数。
- **检查题**：能写出 `C ≈ 6ND` 与 `D ≈ 20N`，并说明它们的假设和局限。

### 卡 2：双对数（log-log）图怎么看斜率

- **问题**：log-log 图怎么看斜率？
- **30 秒直觉**：把乘法关系拉直成直线，斜率就是幂律指数。
- **看图**：图 23-2。先找输入、输出和结论，再读图注。
- **手算/演示**：给两组 (log x, log y)，估一条直线的斜率。
- **一句话定义**：对幂律两边取 log，得到直线，斜率是指数、截距是常数。
- **常见误会**：把不同 Tokenizer 的 Loss 直接比较。
- **检查题**：能给定算力粗算参数量与 Token 数，并指出这是数量级估算。

### 卡 3：参数、数据、算力三角怎么分预算

- **问题**：参数、数据、算力三角怎么分预算？
- **30 秒直觉**：像做菜要平衡火、水、时间，任何一项太少都会拖后腿。
- **看图**：图 23-3。先找输入、输出和结论，再读图注。
- **手算/演示**：给 100 份预算，按 1:1 和 10:1 两种分法各写一个后果。
- **一句话定义**：Chinchilla 结论：固定算力下，参数和数据应按比例同步增加。
- **常见误会**：把总参数当成 MoE 的计算量。
- **检查题**：能区分总参数、激活参数、可训练参数和Quantization 后的存储参数。

## 本章术语卡

- **Scaling Law**：描述 Loss 随参数量、数据量和算力增加按幂律下降的经验规律。 作用：指导有限算力下如何分配参数、Token 和训练预算。 [词典](../site/glossary.html#term-scaling-law)
- **Token**：模型读写文本的最小单位，可能对应一个字、词或子词片段。 作用：把原始文本变成模型可处理的整数序列。 [词典](../site/glossary.html#term-token)
- **Pretraining**：在大规模文本上用下一个 Token 预测目标先训练通用语言能力的阶段。 作用：为后续 SFT 和 Alignment 提供通用底座。 [词典](../site/glossary.html#term-pretraining)
- **Gradient Checkpointing**：反向传播时不保存全部中间激活，而是按需重新计算。 作用：用额外计算换取更低的显存占用。 [词典](../site/glossary.html#term-gradient-checkpointing)
- **Batch**：一次参数更新所使用的一组样本。 作用：用并行计算提高吞吐，同时影响梯度噪声和显存占用。 [词典](../site/glossary.html#term-batch)

## 总结

Scaling Law把「更大更好」拆成可计算的预算问题：固定算力下，参数量与 Token 数要一起增长，常见起点是每参数约 20 个 Token；训练算力可用 `C ≈ 6ND` 粗算。它只保证可比条件下的 Loss 趋势，不保证数据质量、Alignment、安全或真实任务表现。MoE、LoRA、Quantization改变的是算力与显存的使用方式，不替代Scaling Law。

## 常见错误

- **只堆参数，不看 Token 数**。参数翻倍但数据不变，模型会欠训练，容量大量浪费。
- **把不同 Tokenizer 的 Loss 直接比较**。分词方式变了，序列长度和分母都变了。
- **把总参数当成 MoE 的计算量**。MoE 每 Token 只走部分专家，激活参数才是计算路径。
- **认为Quantization 能减少训练算力**。Quantization主要省推理显存和带宽，不改变训练 FLOPs。
- **用Scaling Law预测具体任务分数**。它描述 Loss 趋势，不保证Alignment、安全或业务指标。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能写出 `C ≈ 6ND` 与 `D ≈ 20N`，并说明它们的假设和局限；
- [ ] 能给定算力粗算参数量与 Token 数，并指出这是数量级估算；
- [ ] 能区分总参数、激活参数、可训练参数和Quantization 后的存储参数；
- [ ] 能说出Scaling Law不能保证的三件事。

<div class="think-box exercise-box" id="exercises-ch18b">
<div class="think-box-title">练习</div>
          <ol>
            <li>为什么固定算力时，参数翻倍不能简单理解为「能力翻倍」？</li>
            <li>MoE 的总参数很大，但为什么每个 Token 的训练成本不一定按总参数增长？</li>
          <li>运行 `uv run python experiments/04_scaling_laws.py`，把脚本里的三档预算改成 `1e19`、`1e21`、`1e23` 再运行一次；记录参数量与 Token 数的变化倍数，并解释为什么两者不是独立增长。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>固定算力下，参数、Token 和步数互相挤占。参数翻倍会让每步更贵，可训练 Token 数下降；数据不足时模型欠训练，容量没有被喂饱。</li>
              <li>MoE 每个 Token 只激活 top-k 专家，计算路径只走激活参数；总参数决定容量和存储，不决定每个 Token 的 FLOPs。</li>
              <li>按 `N ≈ sqrt(C/120)`，算力放大 100 倍时参数量只放大 10 倍，Token 数也约放大 10 倍；两者由同一个算力预算共同约束，不能单独任意放大。真实结果还会受数据质量、架构和并行策略影响。</li></ol>
          </details>
        </div>
