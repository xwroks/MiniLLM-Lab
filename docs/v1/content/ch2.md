---
id: ch2
order: 2
number: '03'
section: 数学基础
title: 向量（Vector）与相似度：怎样看有多像
nav_title: 向量与相似度
subtitle: 用向量、点积和余弦衡量两件事有多像
level: 入门
path: 主线
math_level: 2
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 35
prereq:
- ch0
objectives:
- 知道怎样用一串数字表示一个词的特征
- 能手算两个向量的点积、模长和余弦相似度
- 能说清余弦相似度和欧氏距离的区别，以及Embedding为什么常用余弦
objective_exercises:
- [1]
- [1]
- [2]

labs:
- labs/01_vector.py
commands:
- uv run python labs/01_vector.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic1">基础卷 1：向量</a> 和 <a href="basics.html#basic2">基础卷 2：向量运算</a>，5 分钟手算一遍再回来。</p>
        </div>

        
<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 250" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="一维体型分：金鱼 0.05、鸟 0.15、猫 0.25、兔 0.26、狗 0.45、老虎 0.90、鲨鱼 0.95；猫和兔几乎重合">
  <title>一维体型分：一个数字装不下丰富含义</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow-ch21-axis" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
  </defs>
  <text x="40" y="30" font-size="16" font-weight="700" fill="#1A1F2E">一维体型分：一个数字装不下丰富含义</text>
  <text x="40" y="52" font-size="14" fill="#5A6172">把 7 种动物压成一个「体型分」：0 = 很小，1 = 很大</text>
  <line x1="90" y1="130" x2="840" y2="130" stroke="#5A6172" stroke-width="2" marker-end="url(#arrow-ch21-axis)" data-fixed="true"/>
  <text x="855" y="134" font-size="14" fill="#5A6172">体型分</text>
  <circle cx="126" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="200" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="273" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="281" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="419" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="747" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="784" cy="130" r="7" fill="#3B82F6"/>
  <text x="126" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">金鱼</text>
  <text x="126" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.05</text>
  <text x="200" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">鸟</text>
  <text x="200" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.15</text>
  <text x="277" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">猫 / 兔</text>
  <text x="277" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.25 / 0.26</text>
  <text x="419" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">狗</text>
  <text x="419" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.45</text>
  <text x="765" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">老虎 / 鲨鱼</text>
  <text x="765" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.90 / 0.95</text>
  <text x="450" y="220" text-anchor="middle" font-size="14" fill="#5A6172">猫 0.25 / 兔 0.26 几乎重合；猫和鲨鱼只差 0.70，但一个陆生一个水生——一个维度区分不了语义。</text>
</svg>
<p class="figure-caption"><strong>图 3-1</strong> 把 7 种动物压成一个「体型分」。金鱼、鸟在左端（小）；猫和兔子体型几乎一样（0.25 / 0.26）；鲨鱼、老虎在右端（大）——但一个维度装不下丰富含义。</p>
</div>

### 开场问题

计算机只认识数字。你告诉它「猫」「老虎」「金鱼」「兔子」「鲨鱼」，它完全不知道这些词是什么意思，更不知道谁和谁更像。但大模型却能准确判断：「猫和老虎」的相似度远高于「猫和金鱼」，「兔子和猫」比「兔子和鲨鱼」更像——它是怎么做到的？

这个问题的答案，是整个大模型技术的基石。理解了它，你就理解了 AI 处理语言的最基本原理。

### 最小方案：给每个词一个编号

最朴素的想法：给每个词编一个号。猫=1，老虎=2，狗=3，金鱼=4，兔子=5，鸟=6，鲨鱼=7。然后用编号差来表示相似度——差越小越像。

<div class="callout callout-tip">
<div class="callout-title">编号方案的问题</div>
          <p style="margin:0 0 6px">猫(1)和老虎(2)差 1，猫(1)和金鱼(4)差 3 → 看起来猫和老虎更像 ✓</p>
          <p style="margin:0 0 6px">但如果换一种编号：猫=1，金鱼=2，老虎=3 → 猫和金鱼差 1，反而更像了 ✗</p>
          <p style="margin:0">编号是人为指定的，换个顺序结论就变了。<strong>编号本身没有任何语义信息。</strong></p>
        </div>

### 发现不足：一个数字装不下一个词的含义

一个词有很多属性：大小、凶猛程度、会不会飞、生活在水里还是陆地上、有没有毛、是不是哺乳动物……只用一个数字，根本表达不了这么多信息。

比如图 3-1 里，猫和兔子体型分几乎一样（0.25 vs 0.26），但一个猫科一个兔科，完全不同；鲨鱼和老虎体型分也接近（0.95 vs 0.90），但一个水生一个陆生。**只用一个维度，会把完全不同的东西混在一起。**

而且编号之间的「距离」没有意义——2 和 3 的差，跟「猫和老虎的相似度」没有任何关系。我们需要一种能同时表达多个特征的表示方法。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 480" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="二维散点图：7 种动物在体型（横轴）与凶猛度（纵轴）上的位置；猫与兔体型几乎相同但凶猛度不同，老虎与鲨鱼位于右上角">
  <title>二维向量：体型 × 凶猛度</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow-ch22-x" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
    <marker id="arrow-ch22-y" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
  </defs>
  <text x="40" y="30" font-size="16" font-weight="700" fill="#1A1F2E">二维向量：体型 × 凶猛度</text>
  <text x="40" y="52" font-size="14" fill="#5A6172">只画 4 维向量「大小, 凶猛, 会飞, 水生」的前两维；会飞、水生两维未展开。</text>
  <line x1="272.5" y1="80" x2="272.5" y2="410" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="435" y1="80" x2="435" y2="410" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="597.5" y1="80" x2="597.5" y2="410" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="110" y1="325" x2="760" y2="325" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="110" y1="240" x2="760" y2="240" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="110" y1="155" x2="760" y2="155" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="96" y1="410" x2="780" y2="410" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch22-x)" data-fixed="true"/>
  <line x1="110" y1="410" x2="110" y2="70" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch22-y)" data-fixed="true"/>
  <line x1="110" y1="410" x2="110" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="272.5" y1="410" x2="272.5" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="435" y1="410" x2="435" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="597.5" y1="410" x2="597.5" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="760" y1="410" x2="760" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="410" x2="110" y2="410" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="325" x2="110" y2="325" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="240" x2="110" y2="240" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="155" x2="110" y2="155" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="80" x2="110" y2="80" stroke="#5A6172" stroke-width="1"/>
  <text x="110" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0</text>
  <text x="272.5" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0.25</text>
  <text x="435" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0.50</text>
  <text x="597.5" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0.75</text>
  <text x="760" y="452" text-anchor="middle" font-size="14" fill="#5A6172">1.00</text>
  <text x="98" y="414" text-anchor="end" font-size="14" fill="#5A6172">0</text>
  <text x="98" y="329" text-anchor="end" font-size="14" fill="#5A6172">0.25</text>
  <text x="98" y="244" text-anchor="end" font-size="14" fill="#5A6172">0.50</text>
  <text x="98" y="159" text-anchor="end" font-size="14" fill="#5A6172">0.75</text>
  <text x="98" y="84" text-anchor="end" font-size="14" fill="#5A6172">1.00</text>
  <text x="435" y="474" text-anchor="middle" font-size="14" fill="#5A6172">体型（0 = 小，1 = 大）</text>
  <text x="54" y="240" text-anchor="middle" font-size="14" fill="#5A6172" transform="rotate(-90 54 240)">凶猛度</text>
  <circle cx="142.5" cy="403.4" r="6" fill="#3B82F6"/>
  <circle cx="207.5" cy="377.0" r="6" fill="#3B82F6"/>
  <circle cx="272.5" cy="344.0" r="6" fill="#3B82F6"/>
  <circle cx="279.0" cy="393.5" r="6" fill="#3B82F6"/>
  <circle cx="402.5" cy="245.0" r="6" fill="#3B82F6"/>
  <circle cx="695.0" cy="129.5" r="6" fill="#3B82F6"/>
  <circle cx="727.5" cy="162.5" r="6" fill="#3B82F6"/>
  <text x="154" y="401" text-anchor="start" font-size="14" fill="#1A1F2E">金鱼 (0.05, 0.02)</text>
  <text x="150" y="356" text-anchor="start" font-size="14" fill="#1A1F2E">鸟 (0.15, 0.10)</text>
  <text x="285" y="340" text-anchor="start" font-size="14" fill="#1A1F2E">猫 (0.25, 0.20)</text>
  <text x="291" y="386" text-anchor="start" font-size="14" fill="#1A1F2E">兔 (0.26, 0.05)</text>
  <text x="415" y="241" text-anchor="start" font-size="14" fill="#1A1F2E">狗 (0.45, 0.50)</text>
  <text x="683" y="116" text-anchor="end" font-size="14" fill="#1A1F2E">老虎 (0.90, 0.85)</text>
  <text x="740" y="167" text-anchor="start" font-size="14" fill="#1A1F2E">鲨鱼 (0.95, 0.75)</text>
</svg>
          <p class="figure-caption"><strong>图 3-2</strong> 二维向量：7 种动物在「体型+凶猛度」坐标系中的位置。猫和兔子体型几乎一样，鸟、金鱼更小；狗在中间；老虎和鲨鱼在右上角，鲨鱼体型最大，老虎凶猛度最高</p>
        </div>

        
### 迭代：用一串数字来表示一个词

        
既然一个数字不够，那就用一串数字。每个数字代表一个特征维度。比如用 4 个数字表示一只动物：`[大小, 凶猛, 会飞, 水生]`。每个维度取值 0~1，0 表示完全没有，1 表示非常强。

<div class="callout callout-tip">
<div class="callout-title">用数字描述 7 种动物</div>
          <p style="margin:0 0 6px">猫 = [0.25, 0.20, 0.0, 0.0]（小，有点凶，不会飞，不水生）</p>
          <p style="margin:0 0 6px">狗 = [0.45, 0.50, 0.0, 0.0]（中等，比较凶，不会飞，不水生）</p>
          <p style="margin:0 0 6px">老虎 = [0.90, 0.85, 0.0, 0.0]（大，很凶，不会飞，不水生）</p>
          <p style="margin:0 0 6px">鲨鱼 = [0.95, 0.75, 0.0, 1.0]（最大，很凶，不会飞，水生）</p>
          <p style="margin:0 0 6px">兔子 = [0.26, 0.05, 0.0, 0.0]（和猫差不多大，温顺，不会飞，不水生）</p>
          <p style="margin:0 0 6px">鸟 = [0.15, 0.10, 1.0, 0.0]（小，温顺，会飞，不水生）</p>
          <p style="margin:0">金鱼 = [0.05, 0.02, 0.0, 1.0]（很小，温顺，不会飞，水生）</p>
        </div>
        
这一串数字就叫**向量（Vector）**。每个数字叫一个「维度」。观察上面的向量，你能发现规律：

        
- **猫、狗、老虎**：前两个维度（大小、凶猛）逐渐增大，后两个维度都是 0——它们都是陆地哺乳动物
- **猫和兔子**：体型几乎一样（0.25 / 0.26），都很温顺；**鸟**更小，但「会飞」维度是 1，和猫兔不同
- **鲨鱼、金鱼**：「水生」维度都是 1，但鲨鱼大而凶猛，金鱼小而温顺
- **老虎 vs 鲨鱼**：大小和凶猛度接近，但一个陆生一个水生——向量在第 4 维不同

        
这就是向量的威力：**语义相近的词，向量也相近；语义不同的词，向量在对应维度上有差异。**

        
### 怎么计算「像不像」：点积与余弦相似度

        
有了向量，怎么量化两个向量的相似度？最直观的方法是**点积（Dot Product）**：对应位置相乘再相加。点积越大，两个向量越「同向」。

<div class="callout callout-tip">
<div class="callout-title">手算点积：多组对比</div>
          <p style="margin:0 0 6px"><strong>猫·老虎</strong> = 0.25×0.90 + 0.20×0.85 + 0×0 + 0×0 = 0.225 + 0.170 = <strong>0.395</strong></p>
          <p style="margin:0 0 6px"><strong>猫·狗</strong> = 0.25×0.45 + 0.20×0.50 + 0×0 + 0×0 = 0.1125 + 0.100 = <strong>0.213</strong></p>
          <p style="margin:0 0 6px"><strong>猫·兔子</strong> = 0.25×0.26 + 0.20×0.05 + 0×0 + 0×0 = 0.065 + 0.010 = <strong>0.075</strong></p>
          <p style="margin:0 0 6px"><strong>猫·金鱼</strong> = 0.25×0.05 + 0.20×0.02 + 0×0 + 0×1.0 = 0.0125 + 0.004 = <strong>0.0165</strong>（float32 内部有微小误差，lab 显示保留 4 位）</p>
          <p style="margin:0"><strong>老虎·鲨鱼</strong> = 0.90×0.95 + 0.85×0.75 + 0×0 + 0×1.0 = 0.855 + 0.6375 = <strong>1.4925 ≈ 1.493</strong></p>
        </div>
        
观察结果：猫和老虎的点积（0.395）远大于猫和金鱼（0.0165），符合直觉。但注意老虎·鲨鱼的点积（1.493）比猫·老虎大很多——这是因为老虎和鲨鱼的向量长度更长（数值更大），**点积受向量长度影响**。

        
#### 问题：点积不公平

        
如果把老虎的向量每个数都乘以 2，点积也会翻倍，但老虎的「方向」没变。两个向量方向完全相同但长度不同，点积却差很多——这不公平。我们需要一种只看方向、不看长度的相似度。

        
#### 解决方案：余弦相似度

        
**余弦相似度（Cosine Similarity）** = 点积 ÷（向量A长度 × 向量B长度）。先把向量归一化（长度变成 1），再算点积。这样只看方向，不看长度。

<div class="callout callout-tip">
<div class="callout-title">手算余弦相似度（4维向量）</div>
          <p style="margin:0 0 6px">向量长度公式：|v| = √(v₁² + v₂² + v₃² + v₄²)</p>
          <p style="margin:0 0 6px">|猫| = √(0.25² + 0.20² + 0² + 0²) = √0.1025 ≈ 0.320</p>
          <p style="margin:0 0 6px">|老虎| = √(0.90² + 0.85² + 0² + 0²) = √1.5325 ≈ 1.238</p>
          <p style="margin:0 0 6px">|金鱼| = √(0.05² + 0.02² + 0² + 1²) = √1.0029 ≈ 1.001</p>
          <p style="margin:0 0 6px"><strong>cos(猫,老虎)</strong> = 0.395 ÷ (0.320 × 1.238) ≈ <strong>0.997</strong>（都是陆地食肉动物，方向几乎相同）</p>
          <p style="margin:0 0 6px"><strong>cos(猫,狗)</strong> = 0.213 ÷ (0.320 × 0.673) ≈ <strong>0.987</strong></p>
          <p style="margin:0 0 6px"><strong>cos(猫,兔子)</strong> = 0.075 ÷ (0.320 × 0.265) ≈ <strong>0.885</strong></p>
          <p style="margin:0"><strong>cos(猫,金鱼)</strong> = 0.0165 ÷ (0.320 × 1.001) ≈ <strong>0.0515</strong>（一个陆生一个水生，方向几乎垂直）</p>
        </div>
        
余弦相似度的范围是 [-1, 1]：

        
- **接近 1**：方向几乎相同，语义非常相似（猫和老虎 0.997，都是陆地食肉动物）
- **接近 0**：方向垂直，语义无关（猫和金鱼 0.0515，一个陆生一个水生）
- **接近 -1**：方向相反，语义对立

        
大模型判断「词义相近」用的就是余弦相似度。注意：猫和金鱼的余弦相似度只有 0.0515，因为金鱼的「水生」维度是 1 而猫是 0——**维度越多，区分能力越强，4 维向量已经能清楚区分陆生和水生动物。**

        
#### 另一种距离：欧氏距离

        
除了点积和余弦，还有**欧氏距离（Euclidean Distance）**：两个向量端点之间的直线距离。公式：√((x₁-y₁)² + (x₂-y₂)² + ...)。距离越小越相似。

<div class="callout callout-tip">
<div class="callout-title">欧氏距离对比</div>
          <p style="margin:0 0 6px">距离(猫,老虎) = √((0.25-0.90)² + (0.20-0.85)²) = √(0.4225 + 0.4225) ≈ <strong>0.919</strong></p>
          <p style="margin:0 0 6px">距离(猫,狗) = √((0.25-0.45)² + (0.20-0.50)²) = √(0.04 + 0.09) ≈ <strong>0.361</strong></p>
          <p style="margin:0">距离(猫,兔子) = √((0.25-0.26)² + (0.20-0.05)²) = √(0.0001 + 0.0225) ≈ <strong>0.150</strong></p>
        </div>
        
欧氏距离看的是「绝对位置差」，余弦相似度看的是「方向差」。在大模型中，Embedding通常用余弦相似度，因为我们关心的是语义方向，而不是向量的绝对长度。

        
### 向量加法：把特征组合在一起

        
两个向量相加，就是对应位置的数字相加。直觉上，这是把两个特征组合在一起。

<div class="callout callout-tip">
<div class="callout-title">动物向量加法</div>
          <p style="margin:0 0 6px">猫 + 老虎 = [0.25+0.90, 0.20+0.85, 0+0, 0+0] = [1.15, 1.05, 0, 0]</p>
          <p style="margin:0 0 6px">含义：比老虎还大还凶的「超级猫科动物」（数值超过1是因为没有归一化）</p>
          <p style="margin:0 0 6px">鸟 + 金鱼 = [0.15+0.05, 0.10+0.02, 1.0+0, 0+1.0] = [0.20, 0.12, 1.0, 1.0]</p>
          <p style="margin:0">含义：既会飞又会水的「飞鱼」——向量加法能组合出自然界不存在的概念</p>
        </div>
        
更经典的例子是Embedding的「类比推理」：**国王 - 男人 + 女人 ≈ 女王**。这说明向量空间里藏着语义关系——减去「男性」特征、加上「女性」特征，就能从「国王」得到「女王」。大模型的Embedding能自动学到这种关系，不需要人为指定。

        
### 高维向量：大模型里的词向量（Embedding）

        
上面的例子只用了 4 个维度（大小、凶猛、会飞、水生），但真实的词含义远比 4 个特征复杂。比如「猫」这个词，还包含：有没有毛、会不会抓老鼠、是不是宠物、叫声是什么、和人类的关系……这些都需要维度来表达。

<div class="callout callout-tip">
<div class="callout-title">不同模型的Embedding维度</div>
          <p style="margin:0 0 6px">本项目 quickstart 教学模型：<strong>256 维</strong>（4 层 4 头）</p>
          <p style="margin:0 0 6px">本项目默认 small 预设：<strong>512 维</strong>（8 层 8 头）</p>
          <p style="margin:0 0 6px">GPT-2：<strong>768 维</strong></p>
          <p style="margin:0 0 6px">GPT-3：<strong>12288 维</strong></p>
          <p style="margin:0">LLaMA-7B：<strong>4096 维</strong></p>
        </div>
        
维度越高，能表达的特征越细腻，但计算量也越大（矩阵乘法的复杂度和维度平方成正比）。你可以把它想象成：用几千个数字来描述一个词的所有语义特征，而这些特征**不是人为指定的**，是模型自己从海量文本中自动学出来的——模型可能学到第 137 维代表「是否可爱」，第 2048 维代表「是否和水有关」，我们不需要提前定义。

        
这就是深度学习的魔力：**我们只提供数据和目标，模型自己发现有用的特征表示。**

        
## 本章知识卡

### 卡 1：为什么不能只给词编一个号

- **问题**：为什么不能只给词编一个号？
- **30 秒直觉**：编号像学号，只表示“是谁”，不表示“像不像”。
- **看图**：图 3-1。先找输入、输出和结论，再读图注。
- **手算/演示**：把猫、老虎、金鱼换两种编号，各算一次差值，看结论是否翻转。
- **一句话定义**：编号是人为顺序，换一种排法距离就变，不能承载语义。
- **常见误会**：直接比较不同长度向量的点积。
- **检查题**：能手算两个 4 维向量的点积、模长和余弦相似度。

### 卡 2：余弦相似度到底看什么

- **问题**：余弦相似度到底看什么？
- **30 秒直觉**：像看两支箭的方向，不看箭有多长。
- **看图**：图 3-2。先找输入、输出和结论，再读图注。
- **手算/演示**：用 (1,2) 和 (2,1) 手算：点积 4，模长都是 √5，余弦 0.8。
- **一句话定义**：余弦等于点积除以两个模长，只看夹角，范围从 -1 到 1。
- **常见误会**：把余弦当成「一定是正数」。
- **检查题**：能说出余弦相似度的取值范围，以及 1、0、-1 分别代表什么。

### 卡 3：词向量（Embedding）是从哪来的

- **问题**：Embedding是从哪来的？
- **30 秒直觉**：不是老师手填的词典，而是模型从大量句子里自己学出的坐标。
- **看图**：图 3-3。先找输入、输出和结论，再读图注。
- **手算/演示**：跑 `labs/01_vector.py`，比较猫–老虎和猫–金鱼的余弦。
- **一句话定义**：Embedding是训练得到的参数，常让上下文相近的词在空间中靠近。
- **常见误会**：向量入库前忘了归一化。
- **检查题**：能解释为什么Embedding通常用余弦而不是原始点积。

## 本章术语卡

- **Vector**：按顺序排列的一串数字，可以表示方向、位置或特征。 作用：把对象变成可计算、可比较的坐标。 [词典](../site/glossary.html#term-vector)
- **Cosine Similarity**：两个向量夹角的余弦值，只看方向是否接近，不看长度。 作用：比较文本、Embedding 或检索片段之间的语义接近程度。 [词典](../site/glossary.html#term-cosine-similarity)
- **Embedding**：把离散 Token ID 映射成连续向量的查表表示。 作用：让 Token 的语义和关系可以用向量运算刻画。 [词典](../site/glossary.html#term-embedding)
- **Matrix**：按行列排布的数字表，也可以看作一次线性变换。 作用：批量完成投影、缩放、旋转和特征混合。 [词典](../site/glossary.html#term-matrix)
- **Token**：模型读写文本的最小单位，可能对应一个字、词或子词片段。 作用：把原始文本变成模型可处理的整数序列。 [词典](../site/glossary.html#term-token)

## 总结

        
我们从「计算机怎么知道词和词的相似度」这个问题出发，经历了完整的迭代过程：

        
1. **编号方案**：给每个词一个编号 → 失败，编号无语义
2. **一维分数**：用一个数字（如体型）表示 → 不够，一个维度装不下丰富含义
3. **向量**：用一串数字表示一个词 → 成功，多个维度能表达丰富特征
4. **点积**：量化相似度 → 有缺陷，受向量长度影响
5. **余弦相似度**：归一化后只看方向 → 成熟方案，大模型的标准做法

        
向量是大模型处理语言的最基础工具——每个词、每个字、每个 Token 都变成一个向量，所有计算（Attention、FFN、训练）都在向量空间中进行。理解了向量，就理解了大模型 80% 的数学基础。

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手算向量相似度
          </div>
```text
uv run python labs/01_vector.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">亲手计算向量加法、点积和余弦相似度，用数字证明「猫和老虎比猫和金鱼更像」。</p>
        </div>
        
        
### 代码精读：01_vector.py 核心

```python
# 7种动物的4维向量：[大小, 凶猛, 会飞, 水生]
cat = torch.tensor([0.25, 0.20, 0.0, 0.0])
tiger = torch.tensor([0.90, 0.85, 0.0, 0.0])
shark = torch.tensor([0.95, 0.75, 0.0, 1.0])
rabbit = torch.tensor([0.26, 0.05, 0.0, 0.0])

dot = torch.dot(cat, tiger)  # 点积：对应位置相乘再相加 = 0.395
cos = torch.dot(cat, tiger) / (cat.norm() * tiger.norm())  # 余弦相似度 ≈ 0.997
dist = torch.norm(cat - tiger)  # 欧氏距离 ≈ 0.919
```
        
`torch.tensor()` 创建向量，`torch.dot()` 算点积，`.norm()` 算向量长度，`torch.norm(a-b)` 算欧氏距离。余弦相似度 = 点积 ÷ 长度乘积，只看方向不看长度。

<div class="code-ref">对应代码：labs/01_vector.py</div>
      
<figure class="chart-figure" data-chart="vector-similarity" data-fallback="../diagrams/vector-similarity.svg">
  <div class="chart-stage" role="img" aria-label="三维坐标系里 7 种动物的Embedding与它们的余弦相似度"></div>
  <noscript><img src="../diagrams/vector-similarity.svg" alt="静态回退图只画三个代表：猫与老虎方向几乎相同，猫与金鱼近乎垂直"></noscript>
  <figcaption>图 3-3　7 种动物Embedding的「大小 / 凶猛 / 水生」三维视图（「会飞」维未画出；静态回退图只画三个代表）。猫与老虎余弦 0.997，猫与金鱼只有 0.0515——余弦只看方向。</figcaption>
</figure>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">转起来看（可交互）</div>
<p style="margin:0 0 6px">上图是静态投影。下面这个演示用三维坐标系呈现同样的三个向量，可以拖拽旋转、滚轮缩放——转到不同角度就能看清「猫与老虎几乎同向、猫与金鱼近乎垂直」在三维里是什么样子。</p>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)"><a href="site/demos/vector-3d.html" target="_blank">打开三维向量演示 →</a></p>
        </div>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python labs/01_vector.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">观察猫–老虎与猫–金鱼的余弦相似度差异。</p>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">输出里的动物向量只显示 2 位小数：PyTorch 默认用 float32 存小数，0.2 在二进制里无法精确表示，内部实际是 0.2000000029…；点积、余弦等计算仍使用完整精度。</p>
        </div>
<figure class="chart-figure" data-chart="vector-evolution" data-fallback="../diagrams/vector-evolution.svg">
  <div class="chart-stage" role="img" aria-label="从Vocabulary编号到 one-hot 再到稠密向量，最后用点积/余弦度量相似度"></div>
  <noscript><img src="../diagrams/vector-evolution.svg" alt="从编号到 one-hot 再到稠密向量：one-hot 两两正交，稠密向量让猫与老虎方向接近"></noscript>
  <figcaption>图 3-4　从Vocabulary编号到 one-hot 再到稠密向量：one-hot 的三个向量两两正交、彼此等距，只表示「是谁」；稠密向量才让猫与老虎方向接近（图中取前 3 维，会飞维全为 0）。两套坐标轴含义不同：one-hot 的轴是三个Vocabulary位置，稠密向量的轴是前三个语义维度，这里放进同一个示意盒子对比。</figcaption>
</figure>

## 常见错误

- **直接比较不同长度向量的点积**。长向量天然占优，点积大不代表语义更像；比较前先归一化，或改用余弦。
- **把余弦当成「一定是正数」**。范围是 `[-1, 1]`，方向相反时为负；阈值要按实际分布校准，不能默认从 0 开始。
- **向量入库前忘了归一化**。用内积检索时，长文档会系统性地排在前面，看起来像「相关性高」。
- **余弦和欧氏距离混用阈值**。两者尺度不同，同一个 0.8 在余弦里很相似、在距离里可能很远。
- **用编号或单维分数代替向量**。编号无语义，单维装不下多特征，换个顺序结论就变。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能手算两个 4 维向量的点积、模长和余弦相似度；
- [ ] 能说出余弦相似度的取值范围，以及 1、0、-1 分别代表什么；
- [ ] 能解释为什么Embedding通常用余弦而不是原始点积；
- [ ] 能说明「向量先归一化再用内积」和「直接算余弦」的关系；
- [ ] 能跑通 `labs/01_vector.py`，并解释猫–老虎与猫–金鱼的分数差异。

<div class="think-box exercise-box" id="exercises-ch2">
<div class="think-box-title">练习</div>
          <ol>
            <li>猫·老虎 = 0.395，猫·金鱼 = 0.0165，为什么余弦相似度分别约为 0.997 和 0.0515？余弦到底看什么？</li>
            <li>把猫的向量整体乘以 10，余弦相似度和欧氏距离分别怎么变？</li>
            <li>运行 `labs/01_vector.py`，把猫的「会飞」维度从 0 改成 0.8，重新看猫–老虎、猫–金鱼的余弦相似度，并解释排序是否改变、为什么。</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>余弦是点积除以两个向量长度的乘积，只看方向、不看长度；猫和老虎方向接近，猫和金鱼方向差得多。</li>
              <li>余弦不变（方向没变）；欧氏距离放大 10 倍。</li>
              <li>余弦只看方向：猫的向量多出一个非零维度后模长变大、方向偏移，和老虎（会飞=0）的夹角变大，相似度下降；和金鱼的相似度也同样变化。排序是否翻转取决于偏移幅度，这说明「多加一个维度」就足以改变近邻关系，向量设计必须贴合任务。</li>
            </ol>
          </details>
        </div>
