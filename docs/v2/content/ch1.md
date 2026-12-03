---
id: ch1
order: 1
number: '02'
section: 入门
title: 第一次跑通全流程
subtitle: 从环境准备到生成第一句话
level: 入门
path: 主线
math_level: 0
code_level: 1
visual_min: 3
practice_min: 3
archetype: onboarding
duration: 25
prereq: []
objectives:
- 能跑通 quickstart.py，并说出它从数据到生成经过哪几步
- 会同时看 loss 和生成样本，判断模型有没有在学
- 知道 tiny 和 small 两档在层数、参数、时间、显存上的差别
objective_exercises:
- [4]
- [1]
- [3]

labs: []
commands:
- uv run python quickstart.py
format: markdown---

别急着抠细节，先把整条流水线跑一遍，心里有个全貌再说。第一次装环境约 15 分钟；已经装好的人，几分钟就能跑完。

<div class="callout callout-tip">
<div class="callout-title">还没有项目代码？</div>
          <p style="margin:0">先从课程仓库克隆，或解压课程提供的 ZIP 包；进入解压后的项目根目录，再打开终端。下面所有命令都在这个目录执行。已经有代码的读者可以从下一步开始。</p>
        </div>

<div class="callout callout-tip">
<div class="callout-title">开始前 60 秒：先做环境体检</div>
          <p style="margin:0 0 6px">在仓库根目录打开终端，依次执行下面三条命令。每条都要看到版本号或成功提示，再继续。</p>
          <p style="margin:0 0 4px"><code>uv --version</code> → 应看到 <code>uv 0.?</code> 之类的版本号</p>
          <p style="margin:0 0 4px"><code>uv sync</code> → 应看到依赖安装/校验完成，没有红色报错</p>
          <p style="margin:0"><code>uv run python -c "import llm_lab; print('ok')"</code> → 应打印 <code>ok</code></p>
        </div>

如果第一条就报“命令找不到”，先装 uv；如果 `uv sync` 卡住，先检查网络或代理；如果 `import llm_lab` 失败，确认终端当前目录是仓库根目录。下面这张表覆盖最常见的 8 种失败。

| 现象 | 原因 | 先做什么 |
| --- | --- | --- |
| `uv: command not found` | 还没装 uv，或 PATH 没生效 | 按项目 README 的安装命令装 uv，重开终端 |
| `uv sync` 卡住/SSL 报错 | 网络、代理或包索引不通 | 先确认能打开包索引；公司网络问清代理地址 |
| `No module named llm_lab` | 不在仓库根目录，或依赖没装 | `cd` 到仓库根目录，再 `uv sync` |
| `can't open file 'quickstart.py'` | 终端不在项目根目录，或 ZIP 解压到了子目录 | 用 `dir`（Windows）或 `ls`（macOS/Linux）确认当前目录能看到 `quickstart.py`，再执行 |
| `Permission denied` / `拒绝访问` | 虚拟环境或缓存目录没有写权限，或文件被占用 | 换到用户目录重试；关掉正在占用该目录的编辑器或同步盘 |
| `torch` 报 CUDA 不可用 | 没有 NVIDIA GPU 或驱动不匹配 | 不影响 tiny 跑通；CPU 也能完成第 2 章 |
| `WinError 1455` / 页面文件太小 | 同时开了太多程序，内存不足 | 关掉浏览器多余标签，再重跑 |
| 中文输出乱码 | 终端编码不是 UTF-8 | 换 Windows Terminal，或执行 `chcp 65001` |

### 跑起来：第一次快速上手

```text
uv run python quickstart.py
```

<div class="callout callout-tip">
<div class="callout-title">你应该看到</div>
          <p style="margin:0 0 6px">先打印硬件信息，再出现训练 loss（从 8 左右往下走），最后输出一句模型续写的中文。</p>
          <p style="margin:0">只要这三件事都出现，就说明流水线通了；数字有差异是正常的，脚本固定了 <code>seed=42</code>，不同硬件仍可能有浮点差异。</p>
        </div>

        
<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 210" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="quickstart.py 四步流程：检测硬件、创建模型、训练 200 步、生成文本，四步之间用蓝色箭头连接">
  <title>quickstart.py 四步流程：检测硬件 → 创建模型 → 训练 200 步 → 生成文本</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow-ch1-qa" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#3B82F6"/></marker>
  </defs>
  <text x="40" y="30" font-size="14" font-weight="700" fill="#1A1F2E">quickstart.py：四步跑通全流程</text>
  <text x="40" y="50" font-size="12" fill="#5A6172">一条命令依次完成检测、建模、训练与生成</text>
  <rect x="30" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="120" y="90" text-anchor="middle" font-size="12" fill="#5A6172">第 1 步</text>
  <text x="120" y="115" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">检测硬件</text>
  <text x="120" y="136" text-anchor="middle" font-size="12" fill="#5A6172">GPU、显存、加速支持</text>
  <rect x="250" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="340" y="90" text-anchor="middle" font-size="12" fill="#5A6172">第 2 步</text>
  <text x="340" y="115" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">创建模型</text>
  <text x="340" y="136" text-anchor="middle" font-size="12" fill="#5A6172">迷你 Transformer</text>
  <rect x="470" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="560" y="90" text-anchor="middle" font-size="12" fill="#5A6172">第 3 步</text>
  <text x="560" y="115" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">训练 200 步</text>
  <text x="560" y="136" text-anchor="middle" font-size="12" fill="#5A6172">loss 从 ~8.7 降到 1 以下</text>
  <rect x="690" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="780" y="90" text-anchor="middle" font-size="12" fill="#5A6172">第 4 步</text>
  <text x="780" y="115" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">生成文本</text>
  <text x="780" y="136" text-anchor="middle" font-size="12" fill="#5A6172">输入开头，模型续写</text>
  <line x1="210" y1="114" x2="250" y2="114" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow-ch1-qa)"/>
  <line x1="430" y1="114" x2="470" y2="114" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow-ch1-qa)"/>
  <line x1="650" y1="114" x2="690" y2="114" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow-ch1-qa)"/>
  <text x="450" y="188" text-anchor="middle" font-size="12" fill="#5A6172">运行：uv run python quickstart.py</text>
</svg>
          <p class="figure-caption"><strong>图 2-1</strong> quickstart.py 四步流程：检测→创建→训练→生成</p>
        </div>

        
程序会按顺序干这几件事：

        
1. **检测硬件** — 打印你的 GPU 型号、显存大小、支持哪些加速技术
2. **创建小模型** — 一个只有几百万参数的迷你 Transformer
3. **训练 200 步** — 看着 loss（误差）从大变小
4. **生成文本** — 训练后的模型试着写一句话

        
### 观察一下，发生了什么？

        
- 训练时 `loss` 数字在下降 —— 这说明模型在「学习」（预期：从 ~8.7 逐步降到 1 以下；脚本固定 `seed=42`，本机 200 步实测约 0.2，不同硬件会有浮点差异）
- 最后生成了一段虽然简单但通顺的文字 —— 这就是大模型的基本能力（预期：输出一段中文，可能不完全通顺但能看出在「接话」）

        
### 拆开看看，里面在干什么？

<div class="callout callout-tip">
<div class="callout-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
            整条流水线
          </div>
          文字 → 切成 Token → 变成向量(Embedding) → Transformer 处理 → 预测下一个字 → 对比正确答案算误差 → 反向调整参数 → 重复
        </div>
        
### tiny 和 small 差在哪？

quickstart 固定使用 tiny 级配置：4 层、256 维、4 个注意力头，约 450 万参数，普通电脑也能在几分钟内跑完。正式训练入口 `uv run MiniLLM-Lab train pretrain` 不读这些常量，而是通过 `user_config.yaml` 的 `model.size_preset`（`core/config_schema.py` 定义 tiny / small / standard 三档）选择模型规模，`--profile` 只决定硬件档位（minimal / balanced / throughput）；改 quickstart 的 `hidden_size` 只影响这次演示。项目里的 **small** 档是 8 层、512 维，参数量、训练时间和显存都比 tiny 大几倍。先用 tiny 确认环境、数据和路径都没问题，再换 small 观察模型变大后 loss 和生成质量怎么变。

### 代码精读：quickstart.py 每一步在干什么

        
这个脚本不长，却包含了大模型训练的完整流水线。逐段拆解：

        
#### 第 1 步：检测硬件（`detect_hardware()` 与 `resolve_device()`）

```python
profile = detect_hardware()  # 探测 GPU 型号、显存、计算能力
device = resolve_device(profile, "auto")  # GPU 优先，无 GPU 则 CPU 兜底
```
        
`detect_hardware()` 会自动检测你的显卡：显存多大、是否支持 BF16、有没有 FlashAttention。`resolve_device()` 决定用 GPU 还是 CPU——有 GPU 就用 GPU，没有就用 CPU 并打印醒目警告。

        
#### 第 2 步：创建模型（`LLMConfig` 与 `LLMForCausalLM`）

```python
tokenizer = AutoTokenizer.from_pretrained("llm_lab/model")
config = LLMConfig(
    hidden_size=256,  # 每个 token 变成 256 维向量
    num_layers=4,  # 4 层 Transformer
    num_heads=4,  # 4 个注意力头
    vocab_size=6400,  # 词表大小
)
model = LLMForCausalLM(config).to(device)
```
        
这是一个**迷你版 GPT**：只有 4 层、256 维、约 450 万参数（真实 GPT-3 是 1750 亿参数）。小是小了点，但结构完全一样——后续章节会把每个零件拆开讲。

        
#### 第 3 步：训练循环（200 步的 `for` 循环）

```python
for step in range(200):
    outputs = model(input_tensor, labels=labels)  # 前向：预测下一个字，算误差
    loss = outputs["loss"]
    optimizer.zero_grad()  # 清空上一步的梯度
    loss.backward()  # 反向：算出每个参数该调多少
    optimizer.step()  # 更新参数
```
        
这 4 行就是训练的核心：**前向算误差 → 反向求梯度 → 更新参数**。重复 200 次，loss 就从 ~8.7 降到 1 以下。这个循环和训练 GPT-4 的循环本质上一模一样，只是规模不同。

        
#### 第 4 步：生成文本（`GenerationEngine.generate`）

```python
result = GenerationEngine(model, tokenizer).generate(
    GenerationRequest(input_ids=prompt_tokens, max_tokens=20, temperature=0.5)
)
```
        
训练好的模型怎么用？给它一个开头（“人工智能”），它一个字一个字地预测下一个最可能的字，重复 20 次就生成了一句话。`temperature` 控制随机性——越低越保守，越高越有创意。

        
接下来的每一章，就把这条流水线的一个环节拆开来，慢慢讲清楚。

<div class="code-ref">对应代码：quickstart.py（整个项目的最小缩影）</div>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/pipeline-overview.svg" alt="一次完整的前向与反向流程" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">文字 → Token → Embedding → Transformer → 预测 → 损失 → 更新：一次完整的前向与反向</figcaption>
</figure>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/training-stages.svg" alt="三阶段训练" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">预训练 → SFT → DPO：每一阶段的输出，自动成为下一阶段的起点</figcaption>
</figure>

      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">跑起来（对应实验）</div>
```text
uv run python quickstart.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">一次跑通：建模型 → 训练 200 步 → 生成一句话。</p>
        </div>
## 本章知识卡

### 卡 1：环境三件套各自负责什么

- **问题**：环境三件套各自负责什么？
- **30 秒直觉**：终端是方向盘，Python 是发动机，uv 是随车工具箱。
- **看图**：图 2-1。先找输入、输出和结论，再读图注。
- **手算/演示**：依次运行 `uv --version` 和 `python --version`，确认两个都有输出。
- **一句话定义**：终端负责输入命令，Python 负责执行代码，uv 负责装依赖和跑脚本。
- **常见误会**：一上来就把 `hidden_size`/`num_layers` 调得很大。
- **检查题**：能说出 quickstart 从数据到生成经过了哪几个阶段。

### 卡 2：四步跑通是哪四步

- **问题**：四步跑通是哪四步？
- **30 秒直觉**：像做饭：备菜、下锅、看火、尝味道，少一步都吃不上。
- **看图**：图 2-1。先找输入、输出和结论，再读图注。
- **手算/演示**：把本章四条命令按顺序抄一遍，每一步写下“你应该看到”的一行。
- **一句话定义**：安装依赖、准备数据、启动训练、生成样本，构成最小闭环。
- **常见误会**：把生成的乱码当成 bug。
- **检查题**：能解释 loss 不为 0 是正常的，以及该看哪两个信号判断模型在学。

### 卡 3：loss 下降说明什么、不说明什么

- **问题**：loss 下降说明什么、不说明什么？
- **30 秒直觉**：loss 像考试扣分：分低说明会做题，不代表每道新题都做对。
- **看图**：图 2-1。先找输入、输出和结论，再读图注。
- **手算/演示**：看本章 loss 从 2.3 降到 1.8，说出它证明了什么、没证明什么。
- **一句话定义**：loss 衡量训练样本上的预测误差；下降说明拟合变好，不保证生成质量。
- **常见误会**：改了 `hidden_size` 却忘了同步 `num_heads`。
- **检查题**：知道 tiny / small 在参数、时间、显存上的大致差别。

## 本章术语卡

- **终端**：输入命令并查看输出的文字界面；解决：让人和程序用命令交互。
- **Python**：本教程使用的编程语言和解释器；解决：运行实验代码。
- **uv**：管理 Python 版本、依赖和脚本的工具；解决：把环境和命令固定下来。
- **虚拟环境**：项目专用的 Python 依赖目录；解决：避免不同项目互相污染。
- **loss**：模型预测与目标差距的数值；解决：给训练一个可下降的指标。

## 总结

quickstart 的价值是先用最小代价看到全貌：准备数据、建模型、训练若干步、直接生成文本。它为了保持「快速上手」刻意不落盘，也不加载 checkpoint；跑通之后，每一步都能在后续章节里展开。第一次运行不顺，多半是环境、档位或路径问题，而不是模型本身。

## 常见错误

- **一上来就把 `hidden_size`/`num_layers` 调得很大**。显存和时间会成倍放大，先用默认配置把流程跑通，再逐项调大。
- **把生成的乱码当成 bug**。几百步的小模型只学到字符频率，输出不通顺很正常，先看 loss 趋势。
- **改了 `hidden_size` 却忘了同步 `num_heads`**。`head_dim = hidden_size // num_heads` 会向下取整：例如 250 维配 4 头时每头 62 维，Q/K/V 投影按 `4×62=248` 维计算，quickstart 不会因此报错，但模型结构和 250 维的预期不一致。改完最好让 `hidden_size` 能被 `num_heads` 整除。
- **以为 quickstart 会留下 checkpoint**。它只在内存里训练和生成，不写 `checkpoints/`；要保存权重请走 `MiniLLM-Lab train`。
- **只看 loss 不看生成样本**。loss 在降但输出反复重复同一个字，说明模型退化了，两个信号要一起看。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能说出 quickstart 从数据到生成经过了哪几个阶段；
- [ ] 能解释 loss 不为 0 是正常的，以及该看哪两个信号判断模型在学；
- [ ] 知道 tiny / small 在参数、时间、显存上的大致差别；
- [ ] 能定位 quickstart 的入口脚本，并说清它为什么不需要 checkpoint（模型和训练数据都在内存里）；
- [ ] 能独立重跑一次，并解释为什么每次运行都会重新创建模型、在内存里重新准备固定数据并训练，不会复用上一次的结果。

<div class="think-box exercise-box" id="exercises-ch1">
<div class="think-box-title">练习</div>
          <ol>
            <li>quickstart.py 训练 200 步后 loss 仍然不是 0，这正常吗？为什么？</li>
            <li>把 `SEQ_LEN` 从 128 改成 64，训练速度、显存和 loss 会怎么变？为什么不能直接拿两次的 loss 比大小？</li>
          <li>quickstart 固定 tiny（4 层、256 维、4 头），正式训练的 small 是 8 层、512 维。参数量大约相差多少倍？为什么不能只凭参数量判断哪个配置更好？</li>
          <li>运行 `uv run python quickstart.py`，把 `hidden_size` 从 256 改成 128，记录参数量、单步耗时和生成结果的变化，并说明为什么不能只凭参数量判断效果。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>正常。语言本身有不确定性，模型预测的是下一个 token 的分布，loss 不会降到 0；验证集 loss 稳定、生成文本通顺就说明学到了模式。</li>
              <li>序列变短后每步的激活和注意力计算都变少，训练更快、显存更低；但模型能看到的上文也变短，而且每条样本的有效 token 数不同，loss 的统计口径变了，所以两次 loss 不能直接比大小，只能看各自的下降趋势。</li>
            <li>层数翻倍、宽度翻倍，线性层参数约按 2×2²=8 倍增长（嵌入与输出层接近 4 倍），不是简单的 2 倍。参数量只是容量上限，数据量、训练步数和任务难度共同决定最终效果。</li>
            <li>参数量大约降到原来的四分之一（其余结构不变时），单步更快、显存更小；但容量下降后 loss 更高、生成更差。参数量只是容量上限，数据量、训练步数和任务难度共同决定最终效果，小模型在小任务上完全可能反超。</li></ol>
          </details>
        </div>
