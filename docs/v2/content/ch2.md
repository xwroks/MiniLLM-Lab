---
id: ch2
order: 2
number: '02'
section: 数学基础
title: 向量
subtitle: 计算机怎么表示「相似」
level: 入门
duration: 35
prereq:
- ch0
objectives:
- 理解向量是特征的数值表示
- 能计算点积与余弦相似度
- 知道余弦相似度和欧氏距离的区别
source: v1/01-math.html
labs:
- labs/01_vector.py
commands:
- uv run python labs/01_vector.py
---

<div class="callout callout-tip">
          <div class="callout-title">卡住了？</div>
          <p style="margin:0">先看 <a href="basics.html#basic1">基础卷 B1：向量</a> 和 <a href="basics.html#basic2">B2：向量运算</a>，5 分钟手算一遍再回来。</p>
        </div>

        
        <div class="figure">
          <svg viewBox="0 0 750 180" xmlns="http://www.w3.org/2000/svg">
            <defs>
              <marker id="arrow2a" markerWidth="10" markerHeight="7" refX="9" refY="3.5" orient="auto"><polygon points="0 0, 10 3.5, 0 7" fill="#5A6172"/></marker>
            </defs>
            <line x1="50" y1="90" x2="680" y2="90" stroke="#5A6172" stroke-width="2" marker-end="url(#arrow2a)"/>
            <text x="700" y="80" text-anchor="end" fill="#5A6172" font-size="12">体型 →</text>
            <!-- 金鱼 -->
            <circle cx="70" cy="90" r="7" fill="#eab308"/>
            <text x="70" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">金鱼</text>
            <text x="70" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.02</text>
            <!-- 鸟 -->
            <circle cx="100" cy="90" r="7" fill="#22c55e"/>
            <text x="100" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">鸟</text>
            <text x="100" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.05</text>
            <!-- 兔子 -->
            <circle cx="135" cy="90" r="7" fill="#a78bfa"/>
            <text x="135" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">兔子</text>
            <text x="135" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.08</text>
            <!-- 猫 -->
            <circle cx="230" cy="90" r="7" fill="#3b82f6"/>
            <text x="230" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">猫</text>
            <text x="230" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.25</text>
            <!-- 狗 -->
            <circle cx="370" cy="90" r="7" fill="#f59e0b"/>
            <text x="370" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">狗</text>
            <text x="370" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.45</text>
            <!-- 鲨鱼 -->
            <circle cx="540" cy="90" r="7" fill="#ef4444"/>
            <text x="540" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">鲨鱼</text>
            <text x="540" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.80</text>
            <!-- 老虎 -->
            <circle cx="620" cy="90" r="7" fill="#06b6d4"/>
            <text x="620" y="65" text-anchor="middle" fill="#1A1F2E" font-size="12">老虎</text>
            <text x="620" y="115" text-anchor="middle" fill="#5A6172" font-size="10" font-family="Consolas, 'Courier New', monospace">0.90</text>
            <!-- 距离标注 -->
            <line x1="230" y1="140" x2="620" y2="140" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="4,3"/>
            <text x="425" y="158" text-anchor="middle" fill="#B91C1C" font-size="11">距离(猫,老虎) = |0.25 - 0.90| = 0.65</text>
            <line x1="70" y1="140" x2="135" y2="140" stroke="#22c55e" stroke-width="1.5" stroke-dasharray="4,3"/>
            <text x="102" y="172" text-anchor="middle" fill="#15803D" font-size="10">距离(金鱼,兔子) = 0.06</text>
          </svg>
          <p class="figure-caption"><strong>图 2-1</strong> 把 7 种动物压成一个「体型分」。金鱼、鸟、兔子聚在左端（小），鲨鱼、老虎聚在右端（大）。但只用一个维度有问题：狗和鳄鱼体型接近但完全不同，鲨鱼和老虎体型接近但一个水生一个陆生</p>
        </div>

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        
        

        <h3>开场问题</h3>
        <p>计算机只认识数字。你告诉它「猫」「老虎」「金鱼」「兔子」「鲨鱼」，它完全不知道这些词是什么意思，更不知道谁和谁更像。但大模型却能准确判断：「猫和老虎」的相似度远高于「猫和金鱼」，「兔子和猫」比「兔子和鲨鱼」更像——它是怎么做到的？</p>
        <p>这个问题的答案，是整个大模型技术的基石。理解了它，你就理解了 AI 处理语言的最基本原理。</p>

        <h3>最小方案：给每个词一个编号</h3>
        <p>最朴素的想法：给每个词编一个号。猫=1，老虎=2，狗=3，金鱼=4，兔子=5，鸟=6，鲨鱼=7。然后用编号差来表示相似度——差越小越像。</p>
        <div class="callout callout-tip">
          <div class="callout-title">编号方案的问题</div>
          <p style="margin:0 0 6px">猫(1)和老虎(2)差 1，猫(1)和金鱼(4)差 3 → 看起来猫和老虎更像 ✓</p>
          <p style="margin:0 0 6px">但如果换一种编号：猫=1，金鱼=2，老虎=3 → 猫和金鱼差 1，反而更像了 ✗</p>
          <p style="margin:0">编号是人为指定的，换个顺序结论就变了。<strong>编号本身没有任何语义信息。</strong></p>
        </div>

        <h3>发现不足：一个数字装不下一个词的含义</h3>
        <p>一个词有很多属性：大小、凶猛程度、会不会飞、生活在水里还是陆地上、有没有毛、是不是哺乳动物……只用一个数字，根本表达不了这么多信息。</p>
        <p>比如图 2-1 里，狗和鳄鱼体型分接近（0.45 vs 0.50），但它们一个是哺乳动物一个是爬行动物，完全不同；鲨鱼和老虎体型分也接近（0.80 vs 0.90），但一个水生一个陆生。<strong>只用一个维度，会把完全不同的东西混在一起。</strong></p>
        <p>而且编号之间的「距离」没有意义——2 和 3 的差，跟「猫和老虎的相似度」没有任何关系。我们需要一种能同时表达多个特征的表示方法。</p>

        
        <div class="figure">
          <svg viewBox="0 0 450 320" xmlns="http://www.w3.org/2000/svg">
            <defs>
              <marker id="arrow2b" markerWidth="6" markerHeight="4" refX="5.5" refY="2" orient="auto"><polygon points="0 0, 6 2, 0 4" fill="#5A6172"/></marker>
            </defs>
            <line x1="50" y1="270" x2="400" y2="270" stroke="#5A6172" stroke-width="0.75" marker-end="url(#arrow2b)"/>
            <line x1="50" y1="270" x2="50" y2="25" stroke="#5A6172" stroke-width="0.75" marker-end="url(#arrow2b)"/>
            <text x="435" y="275" text-anchor="end" fill="#5A6172" font-size="11">体型</text>
            <text x="35" y="20" fill="#5A6172" font-size="11">凶猛度</text>
            <!-- 猫 -->
            <line x1="50" y1="270" x2="120" y2="235" stroke="#3b82f6" stroke-width="0.75"/>
            <circle cx="120" cy="235" r="2.5" fill="#3b82f6"/>
            <text x="130" y="230" fill="#1D4ED8" font-size="11">猫 (0.25, 0.20)</text>
            <!-- 兔子 -->
            <line x1="50" y1="270" x2="95" y2="255" stroke="#7C3AED" stroke-width="0.75"/>
            <circle cx="95" cy="255" r="2.5" fill="#a78bfa"/>
            <text x="105" y="268" fill="#6D28D9" font-size="11">兔 (0.10, 0.05)</text>
            <!-- 狗 -->
            <line x1="50" y1="270" x2="195" y2="175" stroke="#f59e0b" stroke-width="0.75"/>
            <circle cx="195" cy="175" r="2.5" fill="#f59e0b"/>
            <text x="205" y="170" fill="#B45309" font-size="11">狗 (0.45, 0.50)</text>
            <!-- 老虎 -->
            <line x1="50" y1="270" x2="310" y2="75" stroke="#06b6d4" stroke-width="0.75"/>
            <circle cx="310" cy="75" r="2.5" fill="#06b6d4"/>
            <text x="320" y="70" fill="#0E7490" font-size="11">老虎 (0.90, 0.85)</text>
            <!-- 鲨鱼 -->
            <line x1="50" y1="270" x2="280" y2="100" stroke="#ef4444" stroke-width="0.75"/>
            <circle cx="280" cy="100" r="2.5" fill="#ef4444"/>
            <text x="290" y="95" fill="#B91C1C" font-size="11">鲨鱼 (0.80, 0.75)</text>
            <!-- 鸟 -->
            <line x1="50" y1="270" x2="110" y2="210" stroke="#22c55e" stroke-width="0.75"/>
            <circle cx="110" cy="210" r="2.5" fill="#22c55e"/>
            <text x="120" y="205" fill="#15803D" font-size="11">鸟 (0.15, 0.10)</text>
            <!-- 金鱼 -->
            <line x1="50" y1="270" x2="75" y2="262" stroke="#eab308" stroke-width="0.75"/>
            <circle cx="75" cy="262" r="2.5" fill="#eab308"/>
            <text x="85" y="258" fill="#A16207" font-size="11">金鱼 (0.05, 0.02)</text>
          </svg>
          <p class="figure-caption"><strong>图 2-2</strong> 二维向量：7 种动物在「体型+凶猛度」坐标系中的位置。猫、兔、鸟、金鱼聚在左下角（小而温顺），狗在中间，老虎和鲨鱼在右上角（大而凶猛）</p>
        </div>

        <h3>迭代：用一串数字来表示一个词</h3>
        <p>既然一个数字不够，那就用一串数字。每个数字代表一个特征维度。比如用 4 个数字表示一只动物：<span class="inline-code">[大小, 凶猛, 会飞, 水生]</span>。每个维度取值 0~1，0 表示完全没有，1 表示非常强。</p>
        <div class="callout callout-tip">
          <div class="callout-title">用数字描述 7 种动物</div>
          <p style="margin:0 0 6px">猫 = [0.25, 0.20, 0.0, 0.0]（小，有点凶，不会飞，不水生）</p>
          <p style="margin:0 0 6px">狗 = [0.45, 0.50, 0.0, 0.0]（中等，比较凶，不会飞，不水生）</p>
          <p style="margin:0 0 6px">老虎 = [0.90, 0.85, 0.0, 0.0]（大，很凶，不会飞，不水生）</p>
          <p style="margin:0 0 6px">鲨鱼 = [0.80, 0.75, 0.0, 1.0]（大，很凶，不会飞，水生）</p>
          <p style="margin:0 0 6px">兔子 = [0.10, 0.05, 0.0, 0.0]（小，温顺，不会飞，不水生）</p>
          <p style="margin:0 0 6px">鸟 = [0.15, 0.10, 1.0, 0.0]（小，温顺，会飞，不水生）</p>
          <p style="margin:0">金鱼 = [0.05, 0.02, 0.0, 1.0]（很小，温顺，不会飞，水生）</p>
        </div>
        <p style="margin-top:12px">这一串数字就叫<strong>向量（Vector）</strong>。每个数字叫一个「维度」。观察上面的向量，你能发现规律：</p>
        <ul>
          <li><strong>猫、狗、老虎</strong>：前两个维度（大小、凶猛）逐渐增大，后两个维度都是 0——它们都是陆地哺乳动物</li>
          <li><strong>猫、兔子、鸟</strong>：都在左下角（小而温顺），但鸟的「会飞」维度是 1，和猫兔不同</li>
          <li><strong>鲨鱼、金鱼</strong>：「水生」维度都是 1，但鲨鱼大而凶猛，金鱼小而温顺</li>
          <li><strong>老虎 vs 鲨鱼</strong>：大小和凶猛度接近，但一个陆生一个水生——向量在第 4 维不同</li>
        </ul>
        <p>这就是向量的威力：<strong>语义相近的词，向量也相近；语义不同的词，向量在对应维度上有差异。</strong></p>

        <h3>怎么计算「像不像」：点积与余弦相似度</h3>
        <p>有了向量，怎么量化两个向量的相似度？最直观的方法是<strong>点积（Dot Product）</strong>：对应位置相乘再相加。点积越大，两个向量越「同向」。</p>
        <div class="callout callout-tip">
          <div class="callout-title">手算点积：多组对比</div>
          <p style="margin:0 0 6px"><strong>猫·老虎</strong> = 0.25×0.90 + 0.20×0.85 + 0×0 + 0×0 = 0.225 + 0.170 = <strong>0.395</strong></p>
          <p style="margin:0 0 6px"><strong>猫·狗</strong> = 0.25×0.45 + 0.20×0.50 + 0×0 + 0×0 = 0.1125 + 0.100 = <strong>0.213</strong></p>
          <p style="margin:0 0 6px"><strong>猫·兔子</strong> = 0.25×0.10 + 0.20×0.05 + 0×0 + 0×0 = 0.025 + 0.010 = <strong>0.035</strong></p>
          <p style="margin:0 0 6px"><strong>猫·金鱼</strong> = 0.25×0.05 + 0.20×0.02 + 0×0 + 0×1.0 = 0.0125 + 0.004 = <strong>0.017</strong></p>
          <p style="margin:0"><strong>老虎·鲨鱼</strong> = 0.90×0.80 + 0.85×0.75 + 0×0 + 0×1.0 = 0.72 + 0.6375 = <strong>1.358</strong></p>
        </div>
        <p style="margin-top:12px">观察结果：猫和老虎的点积（0.395）远大于猫和金鱼（0.017），符合直觉。但注意老虎·鲨鱼的点积（1.358）比猫·老虎大很多——这是因为老虎和鲨鱼的向量长度更长（数值更大），<strong>点积受向量长度影响</strong>。</p>

        <h4>问题：点积不公平</h4>
        <p>如果把老虎的向量每个数都乘以 2，点积也会翻倍，但老虎的「方向」没变。两个向量方向完全相同但长度不同，点积却差很多——这不公平。我们需要一种只看方向、不看长度的相似度。</p>

        <h4>解决方案：余弦相似度</h4>
        <p><strong>余弦相似度（Cosine Similarity）</strong> = 点积 ÷（向量A长度 × 向量B长度）。先把向量归一化（长度变成 1），再算点积。这样只看方向，不看长度。</p>
        <div class="callout callout-tip">
          <div class="callout-title">手算余弦相似度（4维向量）</div>
          <p style="margin:0 0 6px">向量长度公式：|v| = √(v₁² + v₂² + v₃² + v₄²)</p>
          <p style="margin:0 0 6px">|猫| = √(0.25² + 0.20² + 0² + 0²) = √0.1025 ≈ 0.320</p>
          <p style="margin:0 0 6px">|老虎| = √(0.90² + 0.85² + 0² + 0²) = √1.5325 ≈ 1.238</p>
          <p style="margin:0 0 6px">|金鱼| = √(0.05² + 0.02² + 0² + 1²) = √1.0029 ≈ 1.001</p>
          <p style="margin:0 0 6px"><strong>cos(猫,老虎)</strong> = 0.395 ÷ (0.320 × 1.238) ≈ <strong>0.997</strong>（都是陆地食肉动物，方向几乎相同）</p>
          <p style="margin:0 0 6px"><strong>cos(猫,狗)</strong> = 0.213 ÷ (0.320 × 0.673) ≈ <strong>0.987</strong></p>
          <p style="margin:0 0 6px"><strong>cos(猫,兔子)</strong> = 0.035 ÷ (0.320 × 0.112) ≈ <strong>0.978</strong></p>
          <p style="margin:0"><strong>cos(猫,金鱼)</strong> = 0.017 ÷ (0.320 × 1.001) ≈ <strong>0.052</strong>（一个陆生一个水生，方向几乎垂直）</p>
        </div>
        <p style="margin-top:12px">余弦相似度的范围是 [-1, 1]：</p>
        <ul>
          <li><strong>接近 1</strong>：方向几乎相同，语义非常相似（猫和老虎 0.997，都是陆地食肉动物）</li>
          <li><strong>接近 0</strong>：方向垂直，语义无关（猫和金鱼 0.052，一个陆生一个水生）</li>
          <li><strong>接近 -1</strong>：方向相反，语义对立</li>
        </ul>
        <p>大模型判断「词义相近」用的就是余弦相似度。注意：猫和金鱼的余弦相似度只有 0.052，因为金鱼的「水生」维度是 1 而猫是 0——<strong>维度越多，区分能力越强，4 维向量已经能清楚区分陆生和水生动物。</strong></p>

        <h4>另一种距离：欧氏距离</h4>
        <p>除了点积和余弦，还有<strong>欧氏距离（Euclidean Distance）</strong>：两个向量端点之间的直线距离。公式：√((x₁-y₁)² + (x₂-y₂)² + ...)。距离越小越相似。</p>
        <div class="callout callout-tip">
          <div class="callout-title">欧氏距离对比</div>
          <p style="margin:0 0 6px">距离(猫,老虎) = √((0.25-0.90)² + (0.20-0.85)²) = √(0.4225 + 0.4225) ≈ <strong>0.919</strong></p>
          <p style="margin:0 0 6px">距离(猫,狗) = √((0.25-0.45)² + (0.20-0.50)²) = √(0.04 + 0.09) ≈ <strong>0.361</strong></p>
          <p style="margin:0">距离(猫,兔子) = √((0.25-0.10)² + (0.20-0.05)²) = √(0.0225 + 0.0225) ≈ <strong>0.212</strong></p>
        </div>
        <p style="margin-top:12px">欧氏距离看的是「绝对位置差」，余弦相似度看的是「方向差」。在大模型中，词向量通常用余弦相似度，因为我们关心的是语义方向，而不是向量的绝对长度。</p>

        <h3>向量加法：把特征组合在一起</h3>
        <p>两个向量相加，就是对应位置的数字相加。直觉上，这是把两个特征组合在一起。</p>
        <div class="callout callout-tip">
          <div class="callout-title">动物向量加法</div>
          <p style="margin:0 0 6px">猫 + 老虎 = [0.25+0.90, 0.20+0.85, 0+0, 0+0] = [1.15, 1.05, 0, 0]</p>
          <p style="margin:0 0 6px">含义：比老虎还大还凶的「超级猫科动物」（数值超过1是因为没有归一化）</p>
          <p style="margin:0 0 6px">鸟 + 金鱼 = [0.15+0.05, 0.10+0.02, 1.0+0, 0+1.0] = [0.20, 0.12, 1.0, 1.0]</p>
          <p style="margin:0">含义：既会飞又会水的「飞鱼」——向量加法能组合出自然界不存在的概念</p>
        </div>
        <p style="margin-top:12px">更经典的例子是词向量的「类比推理」：<strong>国王 - 男人 + 女人 ≈ 女王</strong>。这说明向量空间里藏着语义关系——减去「男性」特征、加上「女性」特征，就能从「国王」得到「女王」。大模型的词向量能自动学到这种关系，不需要人为指定。</p>

        <h3>高维向量：大模型里的词向量</h3>
        <p>上面的例子只用了 4 个维度（大小、凶猛、会飞、水生），但真实的词含义远比 4 个特征复杂。比如「猫」这个词，还包含：有没有毛、会不会抓老鼠、是不是宠物、叫声是什么、和人类的关系……这些都需要维度来表达。</p>
        <div class="callout callout-tip">
          <div class="callout-title">不同模型的词向量维度</div>
          <p style="margin:0 0 6px">本项目 MiniMind：<strong>256 维</strong>（教学用小模型）</p>
          <p style="margin:0 0 6px">GPT-2：<strong>768 维</strong></p>
          <p style="margin:0 0 6px">GPT-3：<strong>12288 维</strong></p>
          <p style="margin:0">LLaMA-7B：<strong>4096 维</strong></p>
        </div>
        <p style="margin-top:12px">维度越高，能表达的特征越细腻，但计算量也越大（矩阵乘法的复杂度和维度平方成正比）。你可以把它想象成：用几千个数字来描述一个词的所有语义特征，而这些特征<strong>不是人为指定的</strong>，是模型自己从海量文本中自动学出来的——模型可能学到第 137 维代表「是否可爱」，第 2048 维代表「是否和水有关」，我们不需要提前定义。</p>
        <p>这就是深度学习的魔力：<strong>我们只提供数据和目标，模型自己发现有用的特征表示。</strong></p>

        <h3>总结</h3>
        <p>我们从「计算机怎么知道词和词的相似度」这个问题出发，经历了完整的迭代过程：</p>
        <ol>
          <li><strong>编号方案</strong>：给每个词一个编号 → 失败，编号无语义</li>
          <li><strong>一维分数</strong>：用一个数字（如体型）表示 → 不够，一个维度装不下丰富含义</li>
          <li><strong>向量</strong>：用一串数字表示一个词 → 成功，多个维度能表达丰富特征</li>
          <li><strong>点积</strong>：量化相似度 → 有缺陷，受向量长度影响</li>
          <li><strong>余弦相似度</strong>：归一化后只看方向 → 成熟方案，大模型的标准做法</li>
        </ol>
        <p>向量是大模型处理语言的最基础工具——每个词、每个字、每个 token 都变成一个向量，所有计算（注意力、前馈网络、训练）都在向量空间中进行。理解了向量，就理解了大模型 80% 的数学基础。</p>

        <div class="hands-on">
          <div class="hands-on-title">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来：亲手算向量相似度
          </div>
          <div class="code-block">
            <div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
            <pre><code>uv run python labs/01_vector.py</code></pre>
          </div>
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">亲手计算向量加法、点积和余弦相似度，用数字证明「猫和老虎比猫和金鱼更像」。</p>
        </div>
        
        <h3>代码精读：01_vector.py 核心</h3>
        <div class="code-block">
          <div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
          <pre><code># 7种动物的4维向量：[大小, 凶猛, 会飞, 水生]
cat    = torch.tensor([0.25, 0.20, 0.0, 0.0])
tiger  = torch.tensor([0.90, 0.85, 0.0, 0.0])
shark  = torch.tensor([0.80, 0.75, 0.0, 1.0])
rabbit = torch.tensor([0.10, 0.05, 0.0, 0.0])

dot = torch.dot(cat, tiger)  # 点积：对应位置相乘再相加 = 0.395
cos = torch.dot(cat, tiger) / (cat.norm() * tiger.norm())  # 余弦相似度 ≈ 0.997
dist = torch.norm(cat - tiger)  # 欧氏距离 ≈ 0.919</code></pre>
        </div>
        <p><code>torch.tensor()</code> 创建向量，<code>torch.dot()</code> 算点积，<code>.norm()</code> 算向量长度，<code>torch.norm(a-b)</code> 算欧氏距离。余弦相似度 = 点积 ÷ 长度乘积，只看方向不看长度。</p>
<div class="code-ref">对应代码：labs/01_vector.py</div>
      
        <figure style="margin:24px 0;text-align:center">
          <img src="../diagrams/vector-similarity.svg" alt="向量相似度动画" style="width:100%;max-width:820px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">动画：夹角越小，余弦相似度越高；长度不影响余弦</figcaption>
        </figure>

        <div class="callout callout-tip" style="margin-top:18px">
          <div class="callout-title">跑起来（对应实验）</div>
          <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">观察猫–老虎与猫–金鱼的余弦相似度差异。</p>
        </div>
        <div class="think-box exercise-box" id="exercises-ch2">
          <div class="think-box-title">练习</div>
          <ol>
            <li>猫·老虎 = 1.44，猫·金鱼 = 0.18，为什么余弦相似度分别约为 0.99 和 0.15？余弦到底看什么？</li>
            <li>把猫的向量整体乘以 10，余弦相似度和欧氏距离分别怎么变？</li>
            <li>如果两个向量方向完全相反，余弦相似度和点积分别是什么？</li>
          </ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>余弦是点积除以两个向量长度的乘积，只看方向、不看长度；猫和老虎方向接近，猫和金鱼方向差得多。</li>
              <li>余弦不变（方向没变）；欧氏距离放大 10 倍。</li>
              <li>余弦为 −1，点积为负数；方向相反，语义上通常表示几乎不相关或相反。</li>
            </ol>
          </details>
        </div>
