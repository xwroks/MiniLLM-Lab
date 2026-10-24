---
id: ch1
order: 1
number: '01'
section: 入门
title: 5 分钟跑通全流程
subtitle: 从环境准备到生成第一句话
level: 入门
duration: 15
prereq: []
objectives:
- 能跑通 quickstart.py
- 看懂 loss 与生成文本之间的关系
- 知道 tiny/small 档位的差异
source: v1/01-math.html
labs: []
commands:
- uv run python quickstart.py
format: markdown
---

别急着抠细节，先用 5 分钟把整条流水线跑一遍，心里有个全貌再说。

        
### 跑起来：5分钟快速上手

<div class="code-block">
<div class="code-header"><span class="code-lang">终端</span><button class="copy-btn">复制</button></div>
<pre><code>uv run python quickstart.py</code></pre>
        </div>

        
<div class="figure">
<svg viewBox="0 0 750 120" xmlns="http://www.w3.org/2000/svg">
            <defs>
              <marker id="arrow1" markerWidth="10" markerHeight="7" refX="9" refY="3.5" orient="auto"><polygon points="0 0, 10 3.5, 0 7" fill="#6B7280"/></marker>
            </defs>
            <rect x="15" y="35" width="130" height="50" rx="8" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="80" y="58" text-anchor="middle" fill="#1D4ED8" font-size="13" font-weight="bold">1. 检测硬件</text>
            <text x="80" y="76" text-anchor="middle" fill="#5A6172" font-size="10">GPU/CPU/显存</text>
            <rect x="185" y="35" width="130" height="50" rx="8" fill="#EEF2FF" stroke="#3b82f6" stroke-width="2"/>
            <text x="250" y="58" text-anchor="middle" fill="#1D4ED8" font-size="13" font-weight="bold">2. 创建模型</text>
            <text x="250" y="76" text-anchor="middle" fill="#5A6172" font-size="10">Transformer小模型</text>
            <rect x="355" y="35" width="130" height="50" rx="8" fill="#EEF2FF" stroke="#06b6d4" stroke-width="2"/>
            <text x="420" y="58" text-anchor="middle" fill="#0E7490" font-size="13" font-weight="bold">3. 训练200步</text>
            <text x="420" y="76" text-anchor="middle" fill="#5A6172" font-size="10">loss从大变小</text>
            <rect x="525" y="35" width="130" height="50" rx="8" fill="#EEF2FF" stroke="#06b6d4" stroke-width="2"/>
            <text x="590" y="58" text-anchor="middle" fill="#0E7490" font-size="13" font-weight="bold">4. 生成文本</text>
            <text x="590" y="76" text-anchor="middle" fill="#5A6172" font-size="10">输入开头续写</text>
            <line x1="145" y1="60" x2="185" y2="60" stroke="#6B7280" stroke-width="2" marker-end="url(#arrow1)"/>
            <line x1="315" y1="60" x2="355" y2="60" stroke="#6B7280" stroke-width="2" marker-end="url(#arrow1)"/>
            <line x1="485" y1="60" x2="525" y2="60" stroke="#6B7280" stroke-width="2" marker-end="url(#arrow1)"/>
          </svg>
          <p class="figure-caption"><strong>图 1-1</strong> quickstart.py 四步流程：检测→创建→训练→生成</p>
        </div>

        
程序会按顺序干这几件事：

        
1. **检测硬件** — 打印你的 GPU 型号、显存大小、支持哪些加速技术
2. **创建小模型** — 一个只有几百万参数的迷你 Transformer
3. **训练 200 步** — 看着 loss（误差）从大变小
4. **生成文本** — 训练后的模型试着写一句话

        
### 观察一下，发生了什么？

        
- 训练时 `loss` 数字在下降 —— 这说明模型在「学习」（预期：从 ~7 逐步降到 ~0.5 左右）
- 最后生成了一段虽然简单但通顺的文字 —— 这就是大模型的基本能力（预期：输出一段中文，可能不完全通顺但能看出在「接话」）

        
### 拆开看看，里面在干什么？

<div class="callout callout-tip">
<div class="callout-title">
<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
            整条流水线
          </div>
          文字 → 切成 Token → 变成向量(Embedding) → Transformer 处理 → 预测下一个字 → 对比正确答案算误差 → 反向调整参数 → 重复
        </div>
        
### 代码精读：quickstart.py 每一步在干什么

        
整个脚本只有 170 行，却包含了大模型训练的完整流水线。逐段拆解：

        
#### 第 1 步：检测硬件（第 58-64 行）

<div class="code-block">
<div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
<pre><code>profile = detect_hardware()      # 探测 GPU 型号、显存、计算能力
device = resolve_device(profile, "auto")  # GPU 优先，无 GPU 则 CPU 兜底</code></pre>
        </div>
        
`detect_hardware()` 会自动检测你的显卡：显存多大、是否支持 BF16、有没有 FlashAttention。`resolve_device()` 决定用 GPU 还是 CPU——有 GPU 就用 GPU，没有就用 CPU 并打印醒目警告。

        
#### 第 2 步：创建模型（第 67-83 行）

<div class="code-block">
<div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
<pre><code>tokenizer = AutoTokenizer.from_pretrained("pipeline/model")
config = LLMConfig(
    hidden_size=256,    # 每个 token 变成 256 维向量
    num_layers=4,       # 4 层 Transformer
    num_heads=4,        # 4 个注意力头
    vocab_size=6400,    # 词表大小
)
model = LLMForCausalLM(config).to(device)</code></pre>
        </div>
        
这是一个**迷你版 GPT**：只有 4 层、256 维、约 450 万参数（真实 GPT-3 是 1750 亿参数）。小是小了点，但结构完全一样——后续章节会把每个零件拆开讲。

        
#### 第 3 步：训练循环（第 110-124 行）

<div class="code-block">
<div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
<pre><code>for step in range(200):
    outputs = model(input_tensor, labels=labels)  # 前向：预测下一个字，算误差
    loss = outputs["loss"]
    optimizer.zero_grad()   # 清空上一步的梯度
    loss.backward()         # 反向：算出每个参数该调多少
    optimizer.step()        # 更新参数</code></pre>
        </div>
        
这 4 行就是训练的核心：**前向算误差 → 反向求梯度 → 更新参数**。重复 200 次，loss 就从 ~7 降到 ~0.5。这个循环和训练 GPT-4 的循环本质上一模一样，只是规模不同。

        
#### 第 4 步：生成文本（第 134-151 行）

<div class="code-block">
<div class="code-header"><span class="code-lang">Python</span><button class="copy-btn">复制</button></div>
<pre><code>result = GenerationEngine(model, tokenizer).generate(
    GenerationRequest(input_ids=prompt_tokens, max_tokens=20, temperature=0.5)
)</code></pre>
        </div>
        
训练好的模型怎么用？给它一个开头（"人工智能"），它一个字一个字地预测下一个最可能的字，重复 20 次就生成了一句话。`temperature` 控制随机性——越低越保守，越高越有创意。

        
接下来的每一章，就把这条流水线的一个环节拆开来，慢慢讲清楚。

<div class="code-ref">对应代码：quickstart.py（约 170 行，整个项目的最小缩影）</div>
      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
<div class="code-block"><pre><code>uv run python quickstart.py</code></pre></div>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">5 分钟跑通：建模型 → 训练 200 步 → 生成一句话。</p>
        </div>
## 总结

quickstart 的价值是先用最小代价看到全貌：准备数据、建模型、训练若干步、加载 checkpoint、生成文本。跑通之后，每一步都能在后续章节里展开。第一次运行不顺，多半是环境、档位或路径问题，而不是模型本身。

## 常见错误

- **第一次就跑 large**。显存和时间都按档位成倍放大，先用 tiny 把流程跑通，再换档位。
- **把生成的乱码当成 bug**。几百步的小模型只学到字符频率，输出不通顺很正常，先看 loss 趋势。
- **换了 `size_preset` 却不确认 checkpoint**。不同档位的权重和配置不能混用，加载错档位会直接报形状错误。
- **只看 loss 不看生成样本**。loss 在降但输出反复重复同一个字，说明模型退化了，两个信号要一起看。

## 自检

- [ ] 能说出 quickstart 从数据到生成经过了哪几个阶段；
- [ ] 能解释 loss 不为 0 是正常的，以及该看哪两个信号判断模型在学；
- [ ] 知道 tiny / small 在参数、时间、显存上的大致差别；
- [ ] 能定位 quickstart 的入口脚本和 checkpoint 输出目录；
- [ ] 能独立重跑一次，并解释第二次运行快在哪里（缓存、已有数据或跳过准备）。

<div class="think-box exercise-box" id="exercises-ch1">
<div class="think-box-title">练习</div>
          <ol>
            <li>quickstart.py 训练 200 步后 loss 仍然不是 0，这正常吗？为什么？</li>
            <li>把 size_preset 从 tiny 改成 small，参数、训练时间、显存和效果大致会怎么变？</li>
          <li>如果 quickstart 的输出全是重复的同一个字，你会先查哪三处？</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>正常。语言本身有不确定性，模型预测的是下一个 token 的分布，loss 不会降到 0；验证集 loss 稳定、生成文本通顺就说明学到了模式。</li>
              <li>参数约从 4.5M 增到 26M；训练更慢、显存更高；数据足够时效果通常更好，但小数据上也可能过拟合。</li>
            <li>先看数据：是否只有单一文本、预处理后是否几乎为空；再看采样：temperature 是否过低、top-k 是否等于 1、是否漏了 EOS；最后看训练：步数太少或学习率过大，都会让模型退化成反复输出高频 token。三处按「数据 → 采样 → 训练」顺序查，每次只改一个变量。</li></ol>
          </details>
        </div>
