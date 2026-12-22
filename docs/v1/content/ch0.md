---
id: ch0
order: 0
number: '01'
section: 入门
title: 人工智能是什么：从程序到语言模型
nav_title: 人工智能是什么
subtitle: 从普通程序、机器学习到大模型
level: 入门
path: 主线
math_level: 0
code_level: 0
visual_min: 3
practice_min: 3
archetype: onboarding
duration: 10
prereq: []
objectives:
- 区分普通程序与机器学习，并说明大模型属于哪一类
- 解释「预测下一个 Token」如何生成完整文本
- 知道 Token、训练和推理分别是什么
objective_exercises:
- [1]
- [2]
- [3]

labs: []
commands:
- uv run python quickstart.py
format: markdown---

### 先打个比方

        
你用计算器算 1+1，它永远等于 2——这是**普通程序**，人把规则写死，机器照着执行。

        
但如果你给机器看一万张猫的照片，它自己总结出「猫有尖耳朵、胡须、四条腿」的规律。再给它一张新照片，它能判断「这是猫」——这就是**机器学习**，机器从数据里自己找规律。

        
大模型就是机器学习的一种：给它看海量的文字，它自己学会「下一个字该接什么」，于是就能聊天、写文章、写代码。

        
### 到底在说什么

        
从大到小，这几个概念不是并列，而是层层包含；但 AI 不只有机器学习：

<div class="figure" id="ai-family-tree">
<svg class="family-tree-wide" style="max-width:980px" viewBox="0 0 980 620" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="AI 家族树：人工智能包含规则系统和机器学习；机器学习包含传统机器学习和深度学习；深度学习包含其他网络结构和大语言模型">
  <title>AI 的家族树：AI → 规则系统 / 机器学习 → 传统机器学习 / 深度学习 → 大语言模型</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="family-arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#64748B"/></marker>
    <marker id="family-arrow-hot" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#EA580C"/></marker>
  </defs>
  <text x="490" y="30" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">AI 的家族树：四个概念是包含关系，不是并列关系</text>
  <text x="490" y="54" text-anchor="middle" font-size="14.5" fill="#5A6172">越往右越具体；大语言模型只是深度学习的一个分支</text>
  <rect x="30" y="142" width="190" height="100" rx="12" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="125" y="174" text-anchor="middle" font-size="18" font-weight="700" fill="#1D4ED8">人工智能 AI</text>
  <text x="125" y="198" text-anchor="middle" font-size="14.5" fill="#475569">让机器表现出智能</text>
  <text x="125" y="221" text-anchor="middle" font-size="14" fill="#64748B">总称 · 范围最大</text>
  <rect x="275" y="90" width="200" height="90" rx="10" fill="#F8FAFC" stroke="#94A3B8" stroke-width="1.8" stroke-dasharray="5 4"/>
  <text x="375" y="121" text-anchor="middle" font-size="16.5" font-weight="700" fill="#334155">规则系统（不学习）</text>
  <text x="375" y="145" text-anchor="middle" font-size="14.5" fill="#475569">人写 if/else 规则</text>
  <text x="375" y="168" text-anchor="middle" font-size="14" fill="#64748B">例：计算器、专家系统</text>
  <rect x="275" y="200" width="200" height="100" rx="10" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="375" y="232" text-anchor="middle" font-size="18" font-weight="700" fill="#0E7490">机器学习 ML</text>
  <text x="375" y="256" text-anchor="middle" font-size="14.5" fill="#475569">从数据里找规律</text>
  <text x="375" y="279" text-anchor="middle" font-size="14" fill="#64748B">调参数，不写死规则</text>
  <rect x="530" y="90" width="190" height="90" rx="10" fill="#F0FDFA" stroke="#14B8A6" stroke-width="2"/>
  <text x="625" y="121" text-anchor="middle" font-size="16.5" font-weight="700" fill="#0F766E">传统机器学习</text>
  <text x="625" y="145" text-anchor="middle" font-size="14.5" fill="#475569">SVM / 决策树 / KNN</text>
  <text x="625" y="168" text-anchor="middle" font-size="14" fill="#64748B">手工特征 + 浅层模型</text>
  <rect x="530" y="317" width="190" height="100" rx="10" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="625" y="349" text-anchor="middle" font-size="18" font-weight="700" fill="#6D28D9">深度学习 DL</text>
  <text x="625" y="373" text-anchor="middle" font-size="14.5" fill="#475569">多层神经网络</text>
  <text x="625" y="396" text-anchor="middle" font-size="14" fill="#64748B">自动学特征</text>
  <rect x="790" y="220" width="160" height="90" rx="10" fill="#FAF5FF" stroke="#A78BFA" stroke-width="1.8"/>
  <text x="870" y="253" text-anchor="middle" font-size="14.5" font-weight="700" fill="#6D28D9">CNN / RNN / …</text>
  <text x="870" y="278" text-anchor="middle" font-size="14" fill="#64748B">其他网络结构</text>
  <rect x="790" y="414" width="160" height="110" rx="10" fill="#FFF7ED" stroke="#EA580C" stroke-width="2.5"/>
  <text x="870" y="444" text-anchor="middle" font-size="16" font-weight="700" fill="#C2410C">大语言模型 LLM</text>
  <text x="870" y="467" text-anchor="middle" font-size="14" fill="#475569">GPT / Gemini</text>
<text x="870" y="488" text-anchor="middle" font-size="14" fill="#475569">DeepSeek / GLM</text>
  <text x="870" y="509" text-anchor="middle" font-size="14" font-weight="700" fill="#C2410C">你正在学的一类</text>
  <polyline points="220,192 247,192 247,135 272,135" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="220,192 247,192 247,250 272,250" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="475,250 502,250 502,135 527,135" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="475,250 502,250 502,367 527,367" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="720,367 755,367 755,265 787,265" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="720,367 755,367 755,469 787,469" fill="none" stroke="#EA580C" stroke-width="2.4" data-fixed="true" marker-end="url(#family-arrow-hot)"/>
  <line x1="30" y1="555" x2="950" y2="555" stroke="#E2E8F0" stroke-width="1"/>
  <text x="490" y="580" text-anchor="middle" font-size="15" font-weight="700" fill="#334155">层级：AI 包含机器学习，机器学习包含深度学习，深度学习包含大语言模型</text>
  <text x="490" y="604" text-anchor="middle" font-size="14.5" fill="#64748B">注意：AI 不只有机器学习；机器学习也不只有深度学习。</text>
</svg>
<svg class="family-tree-narrow" style="max-width:360px" viewBox="0 0 340 735" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="AI 家族树手机版：人工智能包含规则系统和机器学习；机器学习包含传统机器学习和深度学习；深度学习包含其他网络结构和大语言模型">
  <title>AI 的家族树：手机版</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="family-arrow-narrow" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#94A3B8"/></marker>
    <marker id="family-arrow-narrow-hot" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#EA580C"/></marker>
  </defs>
  <text x="170" y="24" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">AI 的家族树</text>
  <text x="170" y="44" text-anchor="middle" font-size="14" fill="#5A6172">四个概念是包含关系，不是并列关系</text>
  <rect x="20" y="62" width="300" height="68" rx="10" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="170" y="89" text-anchor="middle" font-size="18" font-weight="700" fill="#1D4ED8">人工智能 AI</text>
  <text x="170" y="111" text-anchor="middle" font-size="14" fill="#475569">让机器表现出智能 · 总称</text>
  <rect x="60" y="150" width="260" height="58" rx="8" fill="#F8FAFC" stroke="#94A3B8" stroke-width="1.6" stroke-dasharray="5 4"/>
  <text x="75" y="174" font-size="15" font-weight="700" fill="#334155">规则系统（不学习）</text>
  <text x="75" y="195" font-size="14" fill="#64748B">人写 if/else；例：计算器</text>
  <rect x="60" y="230" width="260" height="64" rx="8" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="75" y="257" font-size="17" font-weight="700" fill="#0E7490">机器学习 ML</text>
  <text x="75" y="279" font-size="14" fill="#475569">从数据里找规律，调参数</text>
  <rect x="100" y="315" width="220" height="58" rx="8" fill="#F0FDFA" stroke="#14B8A6" stroke-width="2"/>
  <text x="115" y="339" font-size="15" font-weight="700" fill="#0F766E">传统机器学习</text>
  <text x="115" y="360" font-size="14" fill="#64748B">SVM / 决策树 / KNN</text>
  <rect x="100" y="395" width="220" height="64" rx="8" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="115" y="422" font-size="17" font-weight="700" fill="#6D28D9">深度学习 DL</text>
  <text x="115" y="444" font-size="14" fill="#475569">多层神经网络，自动学特征</text>
  <rect x="140" y="480" width="180" height="58" rx="8" fill="#FAF5FF" stroke="#A78BFA" stroke-width="1.8"/>
  <text x="155" y="504" font-size="14.5" font-weight="700" fill="#6D28D9">CNN / RNN / …</text>
  <text x="155" y="525" font-size="14" fill="#64748B">其他网络结构</text>
  <rect x="140" y="560" width="180" height="100" rx="8" fill="#FFF7ED" stroke="#EA580C" stroke-width="2.5"/>
  <text x="155" y="586" font-size="16" font-weight="700" fill="#C2410C">大语言模型 LLM</text>
  <text x="155" y="607" font-size="14" fill="#475569">GPT / Gemini</text>
  <text x="155" y="628" font-size="14" fill="#475569">DeepSeek / GLM / Kimi</text>
  <text x="155" y="649" font-size="14" font-weight="700" fill="#C2410C">你正在学的一类</text>
  <line x1="40" y1="130" x2="40" y2="262" stroke="#94A3B8" stroke-width="1.6"/>
  <line x1="40" y1="179" x2="57" y2="179" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="40" y1="262" x2="57" y2="262" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="70" y1="294" x2="70" y2="427" stroke="#94A3B8" stroke-width="1.6"/>
  <line x1="70" y1="344" x2="97" y2="344" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="70" y1="427" x2="97" y2="427" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="105" y1="459" x2="105" y2="610" stroke="#94A3B8" stroke-width="1.6"/>
  <line x1="105" y1="509" x2="137" y2="509" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="105" y1="610" x2="137" y2="610" stroke="#EA580C" stroke-width="2.2" marker-end="url(#family-arrow-narrow-hot)"/>
  <line x1="20" y1="675" x2="320" y2="675" stroke="#E2E8F0" stroke-width="1"/>
  <text x="170" y="700" text-anchor="middle" font-size="14" font-weight="700" fill="#334155">AI 不只有机器学习；ML 不只有深度学习。</text>
  <text x="170" y="720" text-anchor="middle" font-size="14" fill="#64748B">越往下越具体，大模型在最后一层。</text>
</svg>
<p class="figure-caption"><strong>图 1-1</strong> AI 的家族树：AI 包含规则系统和机器学习；机器学习包含传统机器学习和深度学习；大语言模型是深度学习的一个分支。看懂分支关系，就不会再把「AI、机器学习、深度学习、大模型」当成四个并列的词。</p>
</div>
        
**大模型的本质只有一句话**：给它前面的文字。它预测下一个 Token（文本的最小单位，可以粗略理解为一个字或一个词片段）最可能是什么。反复预测，就生成了一段完整的话。

        
比如输入「今天天气真」，模型算出下一个 Token 的概率（这里按字示意）。「好」60%、「热」20%、「冷」5%……它挑概率最高的「好」，然后输入变成「今天天气真好」，再猜下一个 Token。

        
### 三个关键词：词元（Token）、训练、推理

- **Token**：模型读写文本的最小单位，不等于一个字。中文里一个 Token 可能是一个字或一个词，英文里可能只是半个单词；Context Window、计费和截断都按 Token 算。分词细节见 <a href="ch16.html">第 19 章 Tokenizer与Vocabulary</a>。
- **训练**：拿大量文本反复做「预测下一个 Token」的练习，算 Loss、Backpropagation、更新参数。训练会改变模型参数。
- **推理**：训练完成后，用固定参数根据输入生成输出。推理不改参数，只是反复做前向计算；日常聊天、调用 API 都属于推理。

一句话：训练是「改参数」，推理是「用参数」，Token 是两者共同处理的文本单位。

### 3 分钟数学速览

        
别慌，不需要你会算，只要知道这几个词在说什么就行：

        
- **向量**：就是一串数字。比如「[0.2, -0.5, 0.8]」是一个 3 维向量。大模型里一个词就用一串数字表示，数字越多，描述越精细。
- **矩阵**：就是数字排成的表格。向量是一行，矩阵是好多行。模型里的「参数」就是一个大矩阵。
- **相似度**：两个向量有多「像」。意思接近的词，它们的向量方向就接近，相似度就高。
- **Gradient**：想象你蒙着眼下山，脚往四周探一探，找到最陡的上坡方向；Gradient 指向最陡上坡方向，负 Gradient 才是下坡。模型沿负 Gradient 更新参数，所以知道该往哪调。
- **Loss**：模型预测错了多少。Loss 越大，错得越离谱；训练就是想办法让 Loss 越来越小。

        
### 环境怎么搭

        
在开始之前，先打开你所在平台的终端：

        
1. **Windows：命令提示符（cmd）**。按 `Win + X`，选「终端」或「命令提示符」就能打开；项目脚本是原生 `.bat`，直接运行即可。
2. **Linux：终端（bash/zsh）**。项目提供 `setup-linux.sh`，首次运行前先给它执行权限。
3. **macOS：终端（bash/zsh）**。项目提供 `setup-macos.sh`，仅支持 Apple Silicon（arm64）+ macOS 11+。

        
先确认电脑上装了 `uv`（本项目用它管理 Python 和依赖）。如果没有，Windows 按 `setup.bat` 的提示、Linux 按 `setup-linux.sh` 的提示、macOS 按 `setup-macos.sh` 的提示从 `https://astral.sh/uv` 安装一次即可。然后进入项目目录，运行对应平台的脚本：

```text
:: Windows
cd 你的项目路径（比如 D:\AIProjects\Projects\MiniLLM-Lab）
setup.bat -WithData

# Linux
cd 你的项目路径
chmod +x setup-linux.sh
./setup-linux.sh --with-data

# macOS（Apple Silicon，CPU）
cd 你的项目路径
chmod +x setup-macos.sh
./setup-macos.sh --with-data
```
        
这些平台脚本都会自动完成：定位 uv → 用 uv 安装 Python 3.12 → 同步锁定依赖 → 下载并预处理训练数据 → 运行环境体检和Pretraining就绪检查。重复运行是安全的。

> **macOS 注意**：仅支持 Apple Silicon（arm64）+ macOS 11 或更新版本；PyTorch 从 PyPI 安装 CPU 轮子，项目未接入 MPS，实际以 CPU 运行。`setup-macos.sh` 会自动允许 CPU 兜底；Intel Mac 不在支持范围。

<div class="callout callout-warning" style="margin-top:12px">
<div class="callout-title">不需要额外配置终端策略</div>
          <p style="margin:0">批处理脚本由 <span class="inline-code">cmd</span> 直接执行，不需要修改脚本执行策略。如果提示找不到 <span class="inline-code">uv</span>，按提示安装后重新运行 <span class="inline-code">setup.bat</span>；只想先跳过数据下载，可以去掉 <span class="inline-code">-WithData</span>，正式训练前再运行 <span class="inline-code">uv run MiniLLM-Lab prepare</span>。Linux/macOS 对应地把 <span class="inline-code">--with-data</span> 去掉即可，首次运行前先 <span class="inline-code">chmod +x setup-linux.sh setup-macos.sh</span>。</p>
        </div>

#### 最低配置与推荐配置

不同目标对硬件的要求差别很大：只想跑通概念实验，普通笔记本就够；要完整跑通Pretraining → SFT → DPO，建议准备一张 NVIDIA 显卡。下表的数值来自项目自身的门禁与自动档位规则，装好后可用 `uv run MiniLLM-Lab doctor` 核对。

| 项目 | 最低（跑通概念 / 教学实验） | 推荐（完整三阶段训练） |
|---|---|---|
| 操作系统 | Windows 10/11、x86_64 Linux（Bash 3.2+）或 Apple Silicon macOS 11+（Bash 3.2+） | 同左 |
| Python | 3.10 – 3.14 | 3.12（脚本默认） |
| GPU | 可以没有；Windows/Linux 无 NVIDIA 时回退 CPU + fp32，macOS 固定 CPU | NVIDIA 独显，8GB 显存起步；12/16/24GB 更佳（macOS 不支持 CUDA） |
| 显存 | 有 GPU 时 4GB，自动进入 `minimal` 档 | 8GB 进入 `balanced`；超过 8GB 自动进入 `throughput` |
| 驱动 | — | NVIDIA 驱动 ≥ 570（对应 CUDA 12.8 / cu128）；macOS 无需驱动 |
| CUDA Toolkit | 不需要单独安装 | 同左，cu128 wheel 自带运行时 |
| 磁盘剩余 | 15GB（`miniature` 数据集） | 40GB（`standard` 全量数据） |
| 系统内存 | 项目未设硬性门槛 | 未量化，按数据规模预留 |

<div class="callout callout-warning" style="margin-top:12px">
<div class="callout-title">最低配置的边界</div>
          <p style="margin:0">CPU 只能跑 <span class="inline-code">quickstart.py</span>、<span class="inline-code">labs/</span> 这类小规模实验；正式训练的 <span class="inline-code">MiniLLM-Lab ready</span> 默认要求可用 CUDA，CPU 需显式加 <span class="inline-code">--allow-cpu</span>。4GB 显存档位用于保证流程能启动，项目尚未在实体 4GB 显卡上做吞吐验收。</p>
        </div>

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            跑起来看看：环境检测（setup.bat 完成后运行）
          </div>
```text
uv run MiniLLM-Lab doctor
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">这是项目自带的环境体检命令，会打印 Python/PyTorch 版本、GPU 型号、显存、CUDA 可用性，并附一张 pretrain/sft/dpo 的显存预算表（建议 micro_batch、预估显存、安全状态）。如果显示 CUDA 可用和 GPU 型号，说明环境就绪。如果没检测到 NVIDIA 显卡，会自动用 CPU 兜底（速度慢很多）并打印醒目警告。</p>
          <p style="margin-top:8px;font-size:13px;color:var(--text-muted)"><strong>预期输出（关键部分）：</strong><br>[PASS] python: Python 3.12.x (Windows)<br>[PASS] dependency.torch: torch x.x.x<br>[PASS] hardware.cuda: NVIDIA GeForce RTX xxxx，显存 xx.x GB<br>结果: READY<br>[pretrain] micro_batch_size: xx / 预估总显存: xx.x GB ✅ 安全<br>[sft] ...<br>[dpo] ...</p>
          <p style="margin-top:6px;font-size:13px;color:var(--text-secondary)">注意：`doctor` 只查环境和显存，不查数据。要确认Pretraining数据可用，再运行 `uv run MiniLLM-Lab ready --stage pretrain`，它会额外打印 `[PASS] data.pretrain`。</p>
          <p style="margin:0;font-size:14px;color:var(--text-secondary)"></p>
        </div>

<div class="think-box">
<div class="think-box-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px"><path d="M9 18h6"/><path d="M10 22h4"/><path d="M15.09 14c.18-.98.65-1.74 1.41-2.5A4.65 4.65 0 0 0 18 8 6 6 0 0 0 6 8c0 1 .23 2.23 1.5 3.5A4.61 4.61 0 0 1 8.91 14"/></svg>
            自己想想看
          </div>
          <ol>
            <li>大模型和搜索引擎有什么区别？为什么大模型能「创造」新内容，搜索引擎只能「找到」已有内容？</li>
            <li>如果模型每次都选概率最高的下一个字，生成的文字会有什么问题？（提示：想想多样性）</li>
          </ol>
        </div>
<div class="code-ref">对应代码：setup.bat / setup-linux.sh / setup-macos.sh（三平台一键环境部署）、pyproject.toml（项目配置与依赖清单）</div>
<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/learning-map.svg" alt="49 章学习路线：10 组主线与基础补强路线图" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">10 组主线 + 基础补强：入门（01–02）→ 数学基础（03–06）→ 神经网络（07–11）→ 语言模型演进（12–16）→ Transformer 与分词（17–20）→ 训练与推理（21–28，含数据工程与Scaling Law）→ 全景与前沿（29–30）→ 评估与扩展（31–35）→ 工程与项目（36–38）→ MiniLLM-Lab设计与实现（39–48）。基础补强 49 可随时插读，不计入主线顺序。</figcaption>
</figure>

<div class="callout callout-tip">
<div class="callout-title">怎么选路线</div>
          <ul style="margin:0;padding-left:20px;line-height:1.9">
            <li><strong>主线</strong>：按侧栏 01 → 48 顺序，从原理到应用。第一次读建议走这条；基础补强 49 按需插读。</li>
            <li><strong>系统线</strong>：目标是造训练平台，可在读完第 26 章（推理与部署）后进入第 39–48 章的工程并行轨；第 39 章（需求与边界）会从头讲需求与边界。</li>
            <li><strong>应用线</strong>：读完第 29–30 章后，转第 31–35 章（评估、LoRA、RAG、Agent、安全），再完成第 38 章实战。</li>
          </ul>
        </div>
## 本章知识卡

### 卡 1：AI、机器学习、深度学习、大模型是什么关系

- **问题**：AI、机器学习、深度学习、大模型是什么关系？
- **30 秒直觉**：像一棵树：AI 是树干，机器学习是主枝，深度学习是分枝，大模型是最末端的小枝。
- **看图**：图 1-1。先找输入、输出和结论，再读图注。
- **手算/演示**：在纸上画树：AI 下分规则系统与机器学习；机器学习下分传统机器学习与深度学习；深度学习下再分大模型。
- **一句话定义**：AI 是总称，机器学习是能从数据中学习的一类，深度学习是用多层网络的机器学习，大模型是其中一类大语言模型。
- **常见误会**：把大模型当成数据库。
- **检查题**：能举一个「规则写死」和「从数据中学」的例子，并说明大模型属于哪一类。

### 卡 2：规则写死和从数据里学，差在哪

- **问题**：规则写死和从数据里学，差在哪？
- **30 秒直觉**：规则像手写菜谱，步骤固定；学习像看很多遍炒菜视频，自己总结火候。
- **看图**：图 1-2。先找输入、输出和结论，再读图注。
- **手算/演示**：分别用 if 规则和样本，判断“这封邮件是不是垃圾邮件”。
- **一句话定义**：规则系统由人写判断条件，学习系统从样本中调参数；大模型属于后者。
- **常见误会**：用「它理解了」解释一切。
- **检查题**：能用自己的话说清「预测下一个 Token」如何变成一段完整回答。

### 卡 3：预测下一个词为什么能生成整段话

- **问题**：next-token 预测为什么能生成整段话？
- **30 秒直觉**：像接龙：每次只猜下一个词，猜完把它接到句尾，再猜下一个。
- **看图**：图 1-2。先找输入、输出和结论，再读图注。
- **手算/演示**：给“今天天气真”接三个候选词，比较概率大小。
- **一句话定义**：语言模型输出下一个 Token 的概率分布，抽样一个接上去，循环直到结束。
- **常见误会**：以为训练和推理是一回事。
- **检查题**：能区分 Token、训练、推理三个词，并说出各自发生在哪一步。

## 本章术语卡

- **LLM**：在海量文本上训练、以 Token 预测为核心任务的大规模语言模型。 作用：把语言理解、生成和工具调用统一到一个模型接口中。 [词典](../site/glossary.html#term-llm)
- **Throughput**：系统在单位时间内能处理的请求数或生成的 Token 数。 作用：衡量服务整体产能与资源利用率。 [词典](../site/glossary.html#term-throughput)
- **Loss**：衡量模型预测与目标之间差距的数值。 作用：给训练提供可优化、可下降的方向。 [词典](../site/glossary.html#term-loss)
- **Inference**：模型训练完成后，用固定参数对新输入做预测或生成的过程。 作用：把训练好的模型变成可实际使用的服务能力。 [词典](../site/glossary.html#term-inference)
- **Transformer**：以 Attention 为主干、可高度并行训练的序列建模架构。 作用：现代大语言模型的通用底座。 [词典](../site/glossary.html#term-transformer)

## 总结

AI、机器学习、深度学习、大语言模型是层层包含的关系：大模型用海量文本训练，本质是反复预测下一个 Token。它不存储事实，而是把语言规律压进参数，所以既能流畅作答，也会编造细节。理解这一点，后面的 Tokenizer、训练、推理和评估才有落点。

把本章主线压缩成四步（图 1-2）：**规则写死 → 从数据学习 → 多层神经网络 → Pretraining大模型**。

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 240" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="本章主线四步：规则→学习→网络→大模型">
  <title>本章主线：规则写死 → 从数据学习 → 多层神经网络 → Pretraining大模型</title>
  <text x="450" y="30" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">本章主线：规则→学习→网络→大模型</text>
  <rect x="30" y="66" width="165" height="82" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="112" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">第 1 步</text>
  <text x="112" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">规则写死</text>
  <line x1="195" y1="107" x2="255" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr0)"/>
  <rect x="255" y="66" width="165" height="82" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="337" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#0E7490">第 2 步</text>
  <text x="337" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">从数据学习</text>
  <line x1="420" y1="107" x2="480" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr0)"/>
  <rect x="480" y="66" width="165" height="82" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="562" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#6D28D9">第 3 步</text>
  <text x="562" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">多层神经网络</text>
  <line x1="645" y1="107" x2="705" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr0)"/>
  <rect x="705" y="66" width="165" height="82" rx="9" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
  <text x="787" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#C2410C">第 4 步</text>
  <text x="787" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Pretraining大模型</text>
  <defs><marker id="arr0" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#64748B"/></marker></defs>
  <text x="450" y="190" text-anchor="middle" font-size="13" fill="#5A6172">能按顺序复述这四步，就抓住了本章的主干；细节再回正文补。</text>
</svg>
<p class="figure-caption"><strong>图 1-2</strong> 本章主线回顾：规则→学习→网络→大模型。四步连起来就是一张可复述的路线图；哪一步说不清，就回到对应小节补。</p>
</div>


## 常见错误

- **把大模型当成数据库**。它不存原文，参数是压缩后的统计规律；问到训练里没有的细节，它会编一个通顺的答案。
- **用「它理解了」解释一切**。预测下一个 Token 是机制描述，「理解」是拟人化说法，混用会让你误判能力边界。
- **以为训练和推理是一回事**。训练改参数，推理不改参数，只是重复前向；线上出问题先分清是哪一侧。
- **忽略 Token 与字的差别**。窗口、计费、截断都按 Token 算，按字数估算会系统性偏小。

## 自检

> 答错时，回看本章「常见错误」与「知识卡」；公式题回看「手算示例」。

- [ ] 能举一个「规则写死」和「从数据中学」的例子，并说明大模型属于哪一类；
- [ ] 能用自己的话说清「预测下一个 Token」如何变成一段完整回答；
- [ ] 能区分 Token、训练、推理三个词，并说出各自发生在哪一步；
- [ ] 能解释大模型为什么会「一本正经地胡说」，而不是查不到就说没有；
- [ ] 能跑通 `uv run python quickstart.py`，并指出输出里哪部分是输入、哪部分是生成。

<div class="think-box exercise-box" id="exercises-ch0">
<div class="think-box-title">练习</div>
          <ol>
            <li>普通程序和机器学习程序的核心区别是什么？大模型属于哪一种？</li>
            <li>为什么说「大模型的本质是预测下一个 Token」？这和「理解语言」矛盾吗？</li>
          <li>运行 `uv run python quickstart.py`，把训练步数从 200 改成 20 和 500 各跑一次，记录 Loss 和生成文本的变化，并解释为什么步数翻倍不等于质量翻倍。</li></ol>
          <details>
            <summary>参考答案</summary>
            <ol>
              <li>普通程序由人把规则写死；机器学习从数据中找规律。大模型是机器学习/深度学习的一种，用海量文本训练。</li>
              <li>生成时每一步都根据前文计算下一个 Token 的概率。能稳定预测合理的下一个 Token，说明模型压缩了语言规律；这不等同于人类理解，但足以完成很多语言任务。</li>
            <li>20 步时 Loss 还很高，输出基本是高频字和重复片段；500 步 Loss 更低、文本更连贯，但提升幅度递减，甚至开始复述训练语料。原因是模型在有限数据上快速拟合，收益随步数递减，继续加步数会转向Overfitting。判断标准是验证 Loss 和样本质量，而不是步数多少。</li></ol>
          </details>
        </div>
