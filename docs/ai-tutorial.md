# LLM-Lab：从零开始学 AI 大模型

> 一份零基础友好的学习教程。不堆公式、不背术语，每章从一个生活问题出发，
> 配合本项目可直接运行的代码实验，带你亲手「逼出」大模型的核心概念。
> 学完你能看懂 ChatGPT 底层原理，能自己训练一个小模型，还知道怎么调参和优化。



***

## 怎么用这份教程

**适合谁？** 你只需要会用电脑、能敲命令行，不需要任何 AI 或编程基础。

（如果 Python 也没写过，建议先花 1 小时了解「变量、函数、循环」三个概念，足够了。）

**怎么学？** 每章遵循同一个节奏：



```
生活类比（建立直觉） → 概念解释（知道是什么） → 动手实验（跑代码看效果）

&#x20;    → 深入理解（为什么这么设计） → 思考题（检验自己懂没懂）
```

**学习路径总览：**



```
第0章  5分钟跑通全流程    ← 先建立整体印象

&#x20; │

第1章  Token 是什么       ← 大模型怎么"看"文字

第2章  Embedding 是什么   ← 怎么把文字变成数字

第3章  注意力机制         ← 模型怎么"聚焦"重点

第4章  Transformer 骨架   ← 把零件拼成大模型

&#x20; │

第5章  预训练 Pretrain    ← 让模型"读书"

第6章  监督微调 SFT       ← 让模型学会"对话"

第7章  偏好对齐 DPO       ← 让模型更"懂你"

&#x20; │

第8章  推理与部署         ← 把训练好的模型用起来

第9章  性能优化           ← 让训练又快又省显存

&#x20; │

第10章 工程进阶           ← 从教学代码到生产系统

&#x20; │

进阶路径  ← 学完之后往哪走
```

**准备工作：** 先在项目根目录运行一键部署脚本，环境就配好了（Windows 脚本需要 `uv` 已安装，
若缺失会提示官网地址；Linux 的 `setup.sh` 会自动安装）：



```bat
# Windows
.\setup.bat -WithData

# Linux / macOS
./setup.sh --with-data
```

> `-WithData`
>
>  会自动下载并预处理训练数据（约 10GB）。如果只是先跑概念实验，可以不加这个参数；
>  正式训练前再运行 `uv run LLM-Lab prepare` 准备数据——训练本身不会自动下载。



***

## 教程地图：每章该跑什么

每一章都对应仓库里可运行的实验或源码。建议按「先跑一遍 → 再读原理 → 再动手改」的节奏学习：

| 章节 | 核心概念 | 对应实验 / 代码 | 运行命令 |
|---|---|---|---|
| 第 0 章 | 全流程概览 | `quickstart.py` | `uv run python quickstart.py` |
| 第 1 章 | Token 与分词 | `labs/15_tokenizer.py` | `uv run python labs/15_tokenizer.py` |
| 第 2 章 | 词向量 Embedding | `labs/11_word_embedding.py` | `uv run python labs/11_word_embedding.py` |
| 第 3 章 | 注意力机制 | `labs/13_attention.py` + 对比实验 01 | `uv run python experiments/01_with_vs_without_attention.py` |
| 第 4 章 | Transformer 架构 | `labs/14_transformer.py` + `pipeline/model/architecture.py` | `uv run python labs/14_transformer.py` |
| 第 5 章 | 预训练 | `labs/10_ngram.py`、`labs/17_ffnn_lm.py` | `uv run LLM-Lab prepare` → `uv run LLM-Lab train pretrain` |
| 第 6 章 | SFT | `llm_lab/training/strategies.py` | `uv run LLM-Lab train sft` |
| 第 7 章 | DPO | `llm_lab/training/strategies.py`、`reference_cache.py` | `uv run LLM-Lab train dpo` |
| 第 8 章 | 推理与 API | `llm_lab/inference/`、`llm_lab/api/` | `uv run LLM-Lab serve` |
| 第 9 章 | 性能优化 | 对比实验 02 | `uv run python experiments/02_performance_optimization.py` |
| 第 10 章 | 工程化、MoE 与蒸馏 | 对比实验 03、`llm_lab/console/` | `uv run python experiments/03_moe_distillation.py` |

> 对比实验默认按正式规模运行。只想确认脚本能否跑通时，先设置环境变量 `LLM_LAB_SMOKE=1`
> 走快速档；冒烟档只验证流程，**数字不能当作教学结论**。

## 第 0 章：5 分钟跑通整个流程

在深入细节之前，先花 5 分钟把整个流程跑一遍，建立整体印象。

### 动手：运行快速上手



```
uv run python quickstart.py
```

你会看到程序依次做了这些事：



1. **检测硬件** — 打印你的 GPU 型号、显存大小、支持哪些加速技术

2. **创建小模型** — 一个只有几百万参数的迷你 Transformer

3. **训练 200 步** — 看着 loss（误差）从大变小

4. **生成文本** — 训练后的模型试着写一句话

### 你看到了什么？



* 训练时 `loss` 数字在下降 —— 这说明模型在「学习」

* 最后生成了一段虽然简单但通顺的文字 —— 这就是大模型的基本能力

### 背后发生了什么？（高层概览）



```
文字 → 切成 Token → 变成向量(Embedding) → Transformer 处理

&#x20;    → 预测下一个字 → 对比正确答案算误差 → 反向调整参数 → 重复
```

后面每一章，就是把这条流水线的一个环节拆开来讲。

> **本章对应代码：**
>
>  
>
> `quickstart.py`
>
> （约 170 行，是整个项目的最小缩影）



***

## 第 1 章：Token —— 大模型怎么「看」文字

### 生活类比

你学英语时，先学 26 个字母，再学单词，再学句子。

大模型也一样，但它不认识「字母」和「单词」，它认识的基本单位叫 **Token**。

一个 Token 可以是：



* 一个字（「你」）

* 半个词（「un」+「happy」）

* 一个标点（「。」）

* 甚至一个表情符号

为什么不直接用「字」？因为英文里「unhappy」拆成「un」+「happy」，模型能学到「un」表示否定，这比把每个词都当独立单位更聪明。

### 概念解释

**Tokenizer（分词器）** 就是把文字切成 Token 的工具。它用一种叫 **BPE**（字节对编码）的算法：

从最基本的字符开始，把经常一起出现的字符组合「合并」成一个 Token，反复几千次，就得到了一本 Token 词典。

本项目使用基于 **BPE**（字节对编码）算法训练的自定义中文分词器，词典大小 6400 Token。小词表是教学项目的刻意设计——参数更少、训练更快，同时完整保留了分词器的核心原理。

### 动手：运行 Token 实验



```
uv run python labs/15\_tokenizer.py
```

实验会展示：



* 一句话被切成了哪些 Token

* 每个 Token 对应的数字 ID

* Token 数量和字符数量的区别

**试着改一改：** 打开 `labs/15_tokenizer.py`，把示例句子换成你自己的话，看看分词结果有什么不同。

### 深入理解



* **中文**通常一个字就是一个 Token（因为中文字符组合规律和英文不同）

* **英文**通常一个词会被拆成 1-3 个 Token

* **数字**可能被拆成单个数字（「2024」→「20」+「24」）

* Token 数量直接影响**计算量和费用**（API 按 Token 计费）

### 思考题



1. 为什么「unhappy」拆成「un」+「happy」比整个当一个 Token 好？

2. 如果一句话有 100 个汉字，大约有多少个 Token？

> **本章对应代码：**
>
>  
>
> `labs/15_tokenizer.py`



***

## 第 2 章：Embedding —— 把文字变成数字

### 生活类比

图书馆给每本书贴标签：「科幻」「历史」「难度：中级」。有了这些标签，就能找相似的书。

大模型给每个 Token 也贴一组「标签」，但这组标签不是人工写的，是模型自己学出来的，叫 **Embedding（词向量）**。

比如模型可能学到：



* 「国王」的向量 ≈ 「男人」+ 「王室」

* 「女王」的向量 ≈ 「女人」+ 「王室」

* 所以 「国王」-「男人」+「女人」≈ 「女王」（经典的向量算术例子）

### 概念解释

Embedding 就是一个**数字列表**（比如 512 个数字），每个数字代表 Token 的某个「特征维度」。

这些维度没有明确的含义（不是第 3 个数字代表「性别」），但整体上，意思相近的词，向量距离就近。

在本项目中，你可以在 `user_config.yaml` 里配置 `hidden_size`（向量维度）：



* `tiny` 档位：256 维（最小，最快）

* `small` 档位：512 维（默认，平衡）

* `standard` 档位：768 维（更大，更强）

### 动手：运行 Embedding 实验



```
uv run python labs/11\_word_embedding.py
```

实验会展示：



* Token 如何变成向量

* 两个词的向量相似度怎么计算

* 向量维度和参数量的关系

### 深入理解



* Embedding 层是模型中**参数量最大**的部分之一：`词典大小 × 向量维度`

  （本项目默认 6400 × 512 ≈ 330 万参数）

* 模型训练的过程，很大程度上就是在「调整这些向量」，让意思相近的词靠近

* 现代大模型常用 **权重共享（tied weights）**：Embedding 层和输出层用同一组参数，省一半显存

### 思考题



1. 如果把 `hidden_size` 从 512 改成 256，模型会变快还是变慢？参数量会怎么变？

2. 为什么「意思相近的词向量就近」是学出来的，而不是人工规定的？

> **本章对应代码：**
>
>  
>
> `labs/11_word_embedding.py`
>
> 、
>
> `pipeline/model/architecture.py`
>
>  中的 
>
> `Embedding`
>
>  部分



***

## 第 3 章：注意力机制 —— 模型怎么「聚焦」

### 生活类比

你读一句话「小明把苹果给了小红」，理解「给了」这个动作时，你会特别关注「小明」（谁给的）和「小红」（给谁的），而不是每个字都平均用力。

这种「根据当前内容，自动关注相关部分」的能力，就是 **注意力机制（Attention）**。

### 概念解释

自注意力（Self-Attention）的核心思想：



* 每个 Token 生成三个向量：**Q（查询）**、**K（键）**、**V（值）**

* 用当前 Token 的 Q 去和所有 Token 的 K 比相似度，得到「注意力权重」

* 用权重对所有 Token 的 V 加权求和，得到当前 Token 的「上下文感知表示」

简单说：**Q 是「我在找什么」，K 是「我有什么」，V 是「我的实际内容」。**

### 动手：运行注意力实验



```
uv run python labs/13\_attention.py
```

实验会展示：



* 一句话中每个词对其他词的注意力权重

* 权重矩阵长什么样（热力图直觉）

* 多头注意力（Multi-Head）：多个「注意力视角」同时工作

### 对比实验：有注意力 vs 没注意力



```
uv run python experiments/01\_with\_vs\_without\_attention.py
```

这个实验训练两个**等参数量**的小模型：一个用注意力，一个不用（同样层数、逐位置等宽 FFN）。

你会看到**有注意力的模型 loss 降得更快、复制成功率更高**——正是注意力让模型能从第一段里「抄」出第二段。

### 深入理解



* **多头注意力**：把向量分成多组，每组独立算注意力，最后拼起来。

  相当于让模型同时从多个「角度」理解句子（一个头关注语法，一个头关注语义……）

* **GQA（分组查询注意力）**：减少 K/V 的头数，省显存。本项目默认开启，

  比如 8 个 Q 头配 4 个 KV 头

* **SDPA / Flash Attention**：不把注意力矩阵完整存到显存里，边算边丢，

  长序列时又快又省显存。本项目默认使用 PyTorch 内置的 SDPA

### 思考题



1. 为什么注意力矩阵的大小是 `序列长度 × 序列长度`？序列变长会有什么问题？

2. 多头注意力中，每个头「看到」的东西一样吗？为什么需要多个头？

> **本章对应代码：**
>
>  
>
> `labs/13_attention.py`
>
> 、
>
> `experiments/01_with_vs_without_attention.py`
>
> 、
> `pipeline/model/architecture.py`
>
>  中的 
>
> `flash_self_attention()`



***

## 第 4 章：Transformer —— 大模型的骨架

### 从零件到整体

前三章的零件都有了：



* Token → 文字的基本单位

* Embedding → 把 Token 变成向量

* Attention → 让向量感知上下文

现在把它们拼起来，就是 **Transformer**。

### 概念解释

一个 Transformer 层（Block）包含：



```
输入向量

&#x20; │

&#x20; ├─→ 多头注意力（Multi-Head Attention）

&#x20; │     │

&#x20; │     └─→ 残差连接（把输入加回来）+ LayerNorm（归一化）

&#x20; │

&#x20; ├─→ 前馈网络（FFN，两层全连接 + 激活函数）

&#x20; │     │

&#x20; │     └─→ 残差连接 + LayerNorm

&#x20; │

&#x20; └─→ 输出向量
```

把这样的层**堆叠 N 层**（本项目默认 8 层），就是一个完整的 Transformer。

最后接一个输出层，预测「下一个 Token 是什么」。

关键设计：



* **残差连接**：把输入直接加到输出上，让深层网络也能训练（否则梯度会消失）

* **LayerNorm**：把每一层的输出归一化，稳定训练

* **SwiGLU 激活函数**：比传统 ReLU 效果更好，本项目默认使用

### 动手：跑一个最小 Transformer

```
uv run python labs/14_transformer.py
```

实验会把一层 Transformer 的各个部件（多头注意力、FFN、残差连接、LayerNorm）单独打印出来，
并展示张量形状如何逐层变化。先建立形状直觉，再去读架构代码会轻松很多。

### 动手：读模型架构代码

打开 `pipeline/model/architecture.py`，这是整个项目最核心的文件。

建议按这个顺序读：



1. `MiniMindConfig` — 模型有哪些超参数

2. `TransformerBlock` — 一层 Transformer 长什么样

3. `MiniMindForCausalLM` — 把多层拼起来，加上 Embedding 和输出层

4. `generate()` — 推理时怎么一个个生成 Token

> 这个文件有详细中文注释，每一步都解释了「为什么这么做」。

### 深入理解



* **层数越多，模型越强，但越慢越吃显存**。本项目提供三档：


  * `tiny`：4 层，约 4.5M 参数，最快，适合验证流程（与 user_config.yaml 注释一致）

  * `small`：8 层，约 26M 参数，默认推荐（教学主力）

  * `standard`：12 层，约 80M 参数，效果更好（完整产线，小卡会自动开检查点+小 batch）

* **位置编码**：注意力本身不知道词的顺序，所以需要给每个位置加一个「位置向量」。

  本项目使用 RoPE（旋转位置编码），现代大模型的标准选择

* **因果掩码**：生成第 N 个 Token 时，只能看前 N-1 个，不能「偷看」后面的。

  代码里用一个上三角矩阵实现

### 思考题



1. 为什么需要残差连接？如果去掉，深层模型训练会发生什么？

2. 如果把模型从 8 层加到 16 层，显存大约会增加多少倍？（提示：参数和激活都翻倍）

> **本章对应代码：**
>
>  
>
> `pipeline/model/architecture.py`
>
> （教学版，注释最详细）



***

## 第 5 章：预训练 —— 让模型「读书」

### 生活类比

一个婴儿出生后，听大人说话、看书，慢慢学会了语言。这个过程没有「考试」，

就是大量接触文本，学会「下一个字应该是什么」。大模型的**预训练（Pretrain）** 就是这个过程。

给模型看大量文本，每次遮住后面的内容，让它猜下一个 Token，猜对了奖励，猜错了调整。

### 概念解释

预训练的目标函数叫 **语言建模（Language Modeling）**：

> 给定前面所有 Token，预测下一个 Token 的概率分布。

训练循环：



1. 取一批文本，切成固定长度的序列（比如 512 个 Token）

2. 模型输入前 N 个 Token，输出对第 N+1 个 Token 的预测

3. 计算预测和真实答案的差距（**Loss / 交叉熵**）

4. **反向传播**：算出每个参数应该往哪个方向调

5. **优化器更新**：AdamW 优化器按学习率调整参数

6. 重复几百万次

在进入真正的预训练之前，建议先看看语言模型的早期形态——从统计式 N-gram 到前馈神经网络语言模型，它们正是 Transformer 的前身：


```
uv run python labs/10_ngram.py      # 统计式 N-gram：为什么会遇到稀疏灾难
uv run python labs/17_ffnn_lm.py    # 用词向量 + 神经网络替代统计
```

### 动手：跑一次预训练

**第一步：准备数据**



```
uv run LLM-Lab prepare

# 教学版入口等价：
# uv run python -m pipeline.data.prepare
```

这会从 ModelScope 下载中文数据集，用 tokenizer 处理成二进制文件（memmap 格式，

加载快、省内存），存到 `data/` 目录。

准备阶段还会做几件保证训练正确的事：


* **确定性划分 train/val**：按样本内容的 `sha256` 固定抽取约 5% 作为验证集，
  评估只使用 val，避免「拿训练集自测」得出虚高指标
* **跳过无效样本**：空白文本、SFT 中 labels 全被截断的对话、DPO 中一侧全被截断的偏好对
  都会在准备阶段被拦掉，不会污染训练
* **labels 按位置遮罩**：padding 等不参与 loss 的位置写成 `-100`，
  损失只统计真实 token（SFT 还要额外遮掉 user 的问题部分）
* **文件字节数严格校验**：准备完成后会检查每个阶段的数据文件与清单一致，
  不一致会直接报错并要求重新 prepare

> 数据准备完成后，可以先用 `uv run LLM-Lab ready --stage pretrain` 确认就绪。

**第二步：开始预训练**

```
uv run LLM-Lab train pretrain

# 教学版入口等价：
# uv run python -m pipeline.train.pretrain
```

中断后重新运行同一条命令，会从该阶段的恢复点继续（不是从头开始）。

你会看到：



* 每一步的 loss（应该逐渐下降）

* 每隔几步生成一段样本文本（看模型学得怎么样）

* 训练结束时保存该阶段的最终权重为 `checkpoints/pretrain_best.pth`
  （文件名沿用 `best`，实际是「阶段终点权重」，供 SFT 阶段加载）

> 完整训练可能需要几小时到几天，取决于你的 GPU。建议先把 
>
> `epochs`
>
>  调小（比如 1），
> 或者用 
>
> `tiny`
>
>  模型档位快速验证流程。

### 深入理解



* **学习率调度**：训练开始时学习率从小到大（Warmup），避免初期不稳定；

  之后按余弦曲线缓慢下降（Cosine Decay），后期收敛更稳

* **梯度累积**：显存不够跑大 batch 时，把大 batch 拆成小 batch 分步算梯度，

  累积够了再更新参数，效果等价于大 batch

* **梯度裁剪**：限制梯度的最大大小，防止「梯度爆炸」把模型搞崩

* **混合精度（AMP）**：前向用 bf16/fp16（省显存、快），反向更新用 fp32（保精度）

* **阶段终点 checkpoint**：每个阶段结束时把最终权重保存为 `pretrain_best.pth`（文件名沿用 best，供下一阶段加载；它不是按验证集挑选的最优权重）

### 怎么看 loss 曲线？



| loss 变化   | 含义      | 怎么办         |
| --------- | ------- | ----------- |
| 稳定下降      | 正常学习    | 继续          |
| 下降很慢      | 学习率可能太小 | 适当调大 lr     |
| 剧烈波动 / 上升 | 学习率太大   | 调小 lr，或检查数据 |
| 不再下降      | 可能收敛了   | 停止训练，或调参    |

### 思考题



1. 为什么预训练不需要人工标注数据？

2. 如果 loss 一直不降，可能是什么原因？（至少想 3 个）

> **本章对应代码：**
>
>  
>
> `pipeline/data/prepare.py`
>
> 、
>
> `pipeline/train/pretrain.py`
>
> 、
> `pipeline/train/trainer.py`
>
> （训练循环核心）



***

## 第 6 章：SFT —— 让模型学会「对话」

### 生活类比

预训练后的模型像一个「读书很多但不会聊天的人」—— 你问它问题，它可能继续「背书」而不是回答。

**监督微调（SFT, Supervised Fine-Tuning）** 就像请了个家教，用「问题→回答」的对话数据，

一对一教模型怎么正确回应。

### 概念解释

SFT 和预训练的训练方式几乎一样（都是预测下一个 Token），关键区别在**数据和 loss 计算**：



* **数据格式**：不是普通文本，而是对话格式



```
<|im_start|>user
你好<|im_end|>
<|im_start|>assistant
你好！有什么可以帮你的？<|im_end|>
```

（实际代码通过 tokenizer 的 `apply_chat_template` 生成这个格式，训练和推理共用同一模板，
避免「训练时一种格式、推理时另一种格式」导致模型听不懂。）



* **Loss Mask**：只对 assistant 的回答部分算 loss，不强迫模型「学习」用户的问题

  （模型不需要学会怎么提问，只需要学会怎么回答）

### 动手：跑一次 SFT



```
\# 确保预训练完成后，再运行 SFT

uv run python -m pipeline.train.sft

\# 或

uv run LLM-Lab train sft
```

SFT 会自动加载 `pretrain_best.pth`，在对话数据上继续训练。

### 深入理解



* **Chat Template**：统一的对话格式模板，确保训练和推理时输入格式一致

  （训练时用什么格式包装对话，推理时就必须用同样的格式，否则模型「听不懂」）

* **SFT 数据质量 > 数量**：几千条高质量对话，比几十万条低质量对话效果好

* **不要训太多轮**：SFT 通常 1-3 个 epoch 就够了，训太多会「过拟合」，

  模型只会背训练数据里的回答，失去泛化能力

### 对比：预训练 vs SFT



| 维度   | 预训练       | SFT             |
| ---- | --------- | --------------- |
| 目标   | 学会语言      | 学会对话            |
| 数据   | 普通文本      | 问答对话            |
| Loss | 全部 Token  | 只算 assistant 回复 |
| 数据量  | 越大越好      | 质量优先            |
| 训练时长 | 长（几小时～几天） | 短（几十分钟）         |

### 思考题



1. 为什么 SFT 只对 assistant 回复算 loss，不对用户问题算？

2. 如果 SFT 后模型只会重复训练数据里的话，可能是什么问题？

> **本章对应代码：**
>
>  
>
> `pipeline/train/sft.py`
>
> 、
>
> `pipeline/data/prepare.py`
>
>  中的 
>
> `preprocess_sft()`



***

## 第 7 章：DPO —— 让模型更「懂你」

### 生活类比

SFT 教模型「正确回答是什么」，但有时候同一个问题有多个「都正确但风格不同」的回答。

**DPO（Direct Preference Optimization，直接偏好优化）** 就像告诉你：

「这两个回答都对，但我更喜欢 A 这种风格」，模型据此调整自己的输出偏好。

比如：



* 问题：「介绍一下地球」

* 回答 A（chosen）：「地球是太阳系第三颗行星，70% 被海洋覆盖……」（简洁专业）

* 回答 B（rejected）：「地球啊，就是我们住的地方，特别大，有好多人……」（口语啰嗦）

DPO 让模型更倾向于输出 A 这种风格。

### 概念解释

DPO 不需要训练一个单独的「奖励模型」（传统 RLHF 的做法），而是直接用

「好回答 vs 坏回答」的对比数据来调整策略模型：



* 保留一个**冻结的参考模型（reference model）**，作为「初始水平」的基准

* 策略模型（policy）对 chosen 回答的概率要**高于**参考模型

* 策略模型对 rejected 回答的概率要**低于**参考模型

* 用一个简单的损失函数同时实现这两个目标

### 动手：跑一次 DPO



```
\# 确保 SFT 完成后，再运行 DPO

uv run python -m pipeline.train.dpo

\# 或

uv run LLM-Lab train dpo
```

### 深入理解



* **DPO 参考缓存**：本项目实现了 `ReferenceLogProbCache`，首次用冻结的参考模型

  计算 logprob 并缓存，之后只需要驻留策略模型，**省一半显存**

* **DPO 的显存开销**：比 SFT 多一个参考模型（只有参数，无梯度无优化器），

  以及对 chosen 和 rejected 各做一次前向（激活值约 2 倍）

* **β 参数**：控制「偏离参考模型的程度」，本项目默认 0.1。

  β 太小，DPO 没效果；β 太大，模型会走极端

* **reference_mode**：`auto`（默认，按显存决定在线计算还是用缓存）、
  `cache`（先算一次参考分数并落盘，之后不常驻参考模型）、`online`（每次实时计算）

### 三阶段训练的完整顺序



```
预训练（学会语言） → SFT（学会对话） → DPO（学会偏好）

&#x20;    ↓                    ↓                   ↓

pretrain\_best.pth    sft\_best.pth       dpo\_best.pth
```

每个阶段的输出自动成为下一阶段的起点。

### 思考题



1. DPO 为什么需要一个「冻结的参考模型」？如果没有会怎样？

2. DPO 和 SFT 的数据有什么不同？

> **本章对应代码：**
>
>  
>
> `pipeline/train/dpo.py`
>
> 、
>
> `llm_lab/training/strategies.py`
>
> （DPOStrategy 与损失实现）
>
> 、
>
> `llm_lab/training/reference_cache.py`
>
> （参考分数缓存）



***

## 第 8 章：推理与部署 —— 把模型用起来

### 生成是怎么回事？

训练好的模型，本质上是一个「给定前文，预测下一个 Token」的函数。

生成文本就是反复调用这个函数：



```
输入：「今天天气」

&#x20; → 模型预测下一个 Token：「真」（概率最高）

&#x20; → 把「真」加进去，输入变成「今天天气真」

&#x20; → 模型预测下一个：「好」

&#x20; → 重复，直到生成结束符（EOS）或达到最大长度
```

### 动手：启动推理服务



```
uv run python -m pipeline.serve.server

\# 或

uv run LLM-Lab serve
```

服务启动后，会自动按 `dpo_best → sft_best → pretrain_best` 的顺序加载最新的 checkpoint。

默认监听 `http://127.0.0.1:8998`，提供 OpenAI 兼容的 API：



```
\# 测试服务

curl http://127.0.0.1:8998/health

\# 发送对话请求（非流式）

curl http://127.0.0.1:8998/v1/chat/completions \`

&#x20; -H "Content-Type: application/json" \`

&#x20; -d '{\\"messages\\":\[{\\"role\\":\\"user\\",\\"content\\":\\"你好\\"}],\\"max\_tokens\\":100}'
```

也可以用命令行直接生成：



```
uv run LLM-Lab generate --prompt "写一首关于春天的诗"
```

### 深入理解



* **KV Cache**：生成时复用之前计算过的 K/V，不需要每次都从头算，

  长文本生成快数倍。本项目默认开启

* **采样策略**：


  * **Greedy（贪心）**：每次选概率最高的 Token，输出稳定但可能重复

  * **Temperature**：温度越高，输出越随机（创造性强）；越低越确定

  * **Top-p / Top-k**：只在概率最高的一部分 Token 中采样，避免选到太偏的词

* **上下文裁剪**：如果输入超过模型最大长度，自动裁剪最早的对话轮次，

  保证不越界

### 推理服务的安全设计



* 默认只监听 `127.0.0.1`（本机访问），不暴露到公网

* 如果显式绑定公网地址，会输出**无认证风险警告**

* API 只实现 Chat Completions 的受控子集：空消息、未知角色、越界的采样参数返回 422；
  真实客户端携带的未支持字段（如 `frequency_penalty`）会被忽略，不会因此报错

* 支持 SSE 流式输出（打字机效果）

### 思考题



1. 为什么生成时需要 KV Cache？如果不用会怎样？

2. Temperature 设为 0 和设为 1，输出会有什么区别？

> **本章对应代码：**
>
>  
>
> `pipeline/serve/server.py`
>
> 、
>
> `llm_lab/inference/generation.py`
>
> 、
> `llm_lab/api/`
>
> （OpenAI 兼容 API）



***

## 第 9 章：性能优化 —— 让训练又快又省显存

### 为什么需要优化？

大模型训练最大的瓶颈是**显存（VRAM）**。一个模型的显存占用来自四部分：



| 部分    | 占比             | 说明                      |
| ----- | -------------- | ----------------------- |
| 模型参数  | \~25%          | fp32 存储，每个参数 4 字节       |
| 梯度    | \~25%          | 和参数一样大                  |
| 优化器状态 | \~50%          | AdamW 的 m 和 v，每个参数 8 字节 |
| 激活值   | 随 batch/seq 增长 | 前向保存的中间结果，反向要用          |

### 动手：跑性能优化对比实验



```
uv run python experiments/02\_performance\_optimization.py
```

这个实验一次性对比四项优化技术的**显存和速度收益**：



1. 混合精度 AMP（bf16/fp16）

2. SDPA / Flash 注意力

3. 梯度检查点（Gradient Checkpointing）

4. 推理 KV Cache

你会看到每项优化省了多少显存、快了多少。

这个实验的对比口径（保证结果可信）：


* KV Cache 对比用 `temperature=0` 贪心解码，并断言「全量重算」与「缓存」两条路径逐 token 输出一致
* 计时取多次重复的中位数，并先做 warmup 再测量
* 同一时间只改一个开关，其余配置保持一致

只想确认脚本能否跑通时，设置环境变量 `LLM_LAB_SMOKE=1` 再运行；冒烟档的数字不能当作结论。

### 优化技术详解（前四项有对比实验）

**1. 混合精度 AMP**



* 前向计算用 bf16/fp16（2 字节），激活显存减半，矩阵乘更快

* 主权重、梯度、优化器仍用 fp32（4 字节），保证数值稳定

* 本项目默认 `auto`：有 bf16 支持就用 bf16，否则 fp16，CPU 用 fp32

**2. SDPA / Flash Attention**



* 传统注意力要存一个 `seq×seq` 的分数矩阵，序列长了非常吃显存

* SDPA（Scaled Dot-Product Attention）不物化这个矩阵，边算边丢

* 本项目默认使用 PyTorch 内置 SDPA，GPU 上自动调用 Flash Attention 内核

**3. 梯度检查点**



* 前向时不保存全部激活值，只保存少数「检查点」

* 反向时从检查点重新计算中间激活

* **用时间换显存**：激活值约降到 30%，但训练慢约 15~25%

* 本项目 `auto` 模式：显存紧张（<7GB）时自动开启

**4. 推理 KV Cache**



* 生成时把历史 K/V 缓存下来，每个新 token 只做一次增量前向，

* 长文本提速明显，且贪心解码下与朴素全量重算逐 token 一致

**5. 梯度累积**



* 把大 batch 拆成小 micro\_batch，分步算梯度，累积够了再更新

* 逻辑 batch 不变（训练效果不变），物理显存占用大减

* 本项目自动计算累积步数，凑到 `target_effective_batch_size`（默认 32）

### 显存预算表怎么看？

运行环境体检：



```
uv run python check\_env.py

\# 或

uv run LLM-Lab doctor
```

会打印一张表，展示每个阶段（pretrain/sft/dpo）的：



* 建议的 micro\_batch\_size

* 预估总显存（模型 + 梯度 + 优化器 + 激活 + 固定开销）

* 安全状态（✅安全 / ⚠️偏紧 / ❌可能 OOM）

### OOM 了怎么办？

本项目有**自动 OOM 降级**机制：



1. 训练中如果 OOM，自动从最近的 recovery checkpoint 恢复

2. 把物理计算块（chunk）减半重试

3. 最多重试 3 次，逻辑 batch 不变（不影响训练效果）

4. 如果仍 OOM，报错并提示降低配置

你也可以手动调整：



* 把 `size_preset` 从 `small` 改成 `tiny`

* 把 `micro_batch_size` 设小（比如 1）

* 开启 `gradient_checkpointing: true`

* 降低 `seq_len`

### 资源档位

本项目提供三档预设，在 `user_config.yaml` 中配置 `hardware.profile`：



| 档位           | 适用场景       | 特点        |
| ------------ | ---------- | --------- |
| `minimal`    | 4-6GB 显存   | 最省显存，速度慢  |
| `balanced`   | 8GB 显存（默认） | 速度与显存平衡   |
| `throughput` | 12GB+ 显存   | 优先速度，吃满显存 |

也可以用 CLI 参数覆盖：`uv run LLM-Lab train pretrain --profile minimal`

### 思考题



1. 混合精度为什么能省显存？省的是哪一部分？

2. 梯度检查点「用时间换显存」，具体慢在哪里？

3. 如果你的 GPU 只有 4GB 显存，应该选哪个档位？还需要手动调什么？

> **本章对应代码：**
>
>  
>
> `experiments/02_performance_optimization.py`
>
> 、
>
> `core/hardware.py`
>
> 、
> `core/config.py`
>
> （显存估算）、
>
> `llm_lab/runtime/profiles.py`
>
> （资源档位）



***

## 第 10 章：工程进阶 —— 从教学代码到生产系统

前面的章节用的是 `pipeline/` 下的教学代码（注释详尽，适合阅读）。

本项目还提供了一套**工程级实现**（`llm_lab/` 包），增加了生产系统需要的能力。

### 统一 CLI

所有功能通过一个 `LLM-Lab` 命令入口：



```
uv run LLM-Lab doctor      # 环境体检

uv run LLM-Lab prepare     # 数据准备

uv run LLM-Lab ready --stage pretrain  # 训练就绪检查（pretrain/sft/dpo）

uv run LLM-Lab train pretrain   # 预训练

uv run LLM-Lab train sft        # 监督微调

uv run LLM-Lab train dpo        # 偏好对齐

uv run LLM-Lab evaluate dpo       # 模型评估（pretrain/sft/dpo）

uv run LLM-Lab generate    # 文本生成

uv run LLM-Lab serve       # 启动推理服务

uv run LLM-Lab benchmark   # 性能基准测试

uv run LLM-Lab console     # 启动 Web 训练控制台
```

用 `--help` 查看每个命令的参数。

### 本地训练控制台



```
uv run LLM-Lab console
```

启动后会自动选择一个可用端口，并在浏览器中打开控制台界面。你可以：



* 可视化查看 GPU 使用率、显存、温度

* 提交训练任务、查看实时 loss 曲线

* 管理 checkpoint（查看、加载、删除）

* 查看训练日志和生成样本

* 设置告警（OOM、训练完成等）

> 如果需要指定端口，可以用 
>
> `--port 8765`
>
>  参数。

控制台架构：FastAPI 后端 + SQLite 存储 + WebSocket 实时推送 + 前端 SPA。

### 可恢复训练

工程版训练器实现了**训练状态机**：



* 每 update 保存 recovery checkpoint（含优化器状态、RNG 状态、数据采样器位置）

* 中断后重新运行，自动从断点继续（不是从头开始）

* RNG 状态完整恢复，保证训练可复现

### 版本化 Checkpoint



* 每个 checkpoint 带**分层兼容性指纹**：语义层（模型结构、训练配置、seed）严格校验，
  运行时层（设备、精度、内存策略）变化时只提示、不阻止恢复——换台机器继续跑是合法场景；
  此外还绑定 tokenizer 与数据指纹

* 加载时自动校验指纹，不兼容的 checkpoint 不会误加载

* 原子写入（先写临时文件，再替换），写入中断不会损坏已有文件

* 写入后回读验证，确保文件完整

* **数据划分与评估口径**：训练用 train、评估固定用 val；划分由样本哈希决定，
  重建环境也能复现，不会因为「这次随机到了不同样本」导致指标漂移

* **学习率步数定义**：fp16 梯度溢出导致 `optimizer.step()` 被跳过时不算一步，
  LR 曲线与 update 计数都不会虚高

* **长度分桶 + 尾部 padding 裁剪**：同批序列长度接近，减少无效计算；
  裁掉的列全是 `-100`，loss 语义不变

* **DPO 参考缓存标记**：缓存带 `building/complete` 状态，构建中断不会被误读，
  下次会安全重建

### 就绪门禁

训练前运行 `LLM-Lab ready --stage pretrain`，自动检查：



* Python / CUDA / PyTorch 版本

* GPU 显存是否足够

* 训练数据是否存在

* 上一阶段 checkpoint 是否存在且兼容

* 配置是否合法

全部通过才建议开始训练，避免训练到一半才发现问题。

### 评估与基准



```
\# 评估模型（按有效 token 聚合指标）

uv run LLM-Lab evaluate dpo --checkpoint checkpoints/dpo\_best.pth

\# 性能基准测试（记录硬件、软件、吞吐、峰值显存）

uv run LLM-Lab benchmark --profile balanced --steps 20
```

评估结果同时输出 `metrics.json` 和 `metrics.txt`。

### 进阶实验：MoE 与模型蒸馏

```
uv run python experiments/03_moe_distillation.py
```

实验分两部分：


* **MoE（混合专家）**：FFN 模块的总参数约为稠密版本的 8 倍，但每个 token 只激活 top-2 专家
  （约 1/4 的专家参数）。实验对比「参数总量」与「实际计算量」，并打印专家负载直方图
* **蒸馏**：先充分训练一个教师模型，再让两个同预算的学生模型分别学习
  「仅硬标签」和「0.5×KL(T=1.0) + 0.5×CE」。语料中含按真实概率抽签的随机槽位，
  教师的概率分布携带硬标签里没有的「暗知识」

自检时，教师准确率会贴着约 74% 的不确定性上限（7 个查询位中 4 个确定位、
3 个随机位按 0.3/0.4/0.5 的真实概率取值）；明显超过这个上限反而说明数据泄漏。
实验还附温度对照表（T=1.0/1.5/2.0），可以直观看到「蒸馏温度是双刃剑」。

### 双轨结构说明



```
教学参考实现（core/ + pipeline/）      工程级实现（llm\_lab/）

────────────────────────────         ────────────────────────────

注释详尽，适合逐行阅读                统一 CLI + Web 控制台

简单直接，便于理解概念                可恢复训练 + 版本化 checkpoint

快速验证想法                          就绪门禁 + 评估基准

&#x20;                                    资源档位 + 遥测告警
```

两者**共享模型架构**（`pipeline/model/architecture.py`），工程版在教学版基础上

增加了生产级特性。学习时读教学版，正式训练用工程版 CLI 或控制台。

Windows 推荐用编号脚本按顺序执行（见 `scripts/windows/README.md`）：
`01_preflight.bat` → `02_start_console.bat`（可选）→ `03_start_pretrain.bat` →
`04_start_sft.bat` → `05_start_dpo.bat` → `06_start_service.bat`。
Linux 直接使用 `LLM-Lab` 命令即可。

> **本章对应代码：**
>
>  
>
> `llm_lab/`
>
>  整个包、
>
> `docs/architecture.md`
>
> （架构说明）



***

## 进阶学习路径

学完本教程后，你已经理解了大模型的核心原理并能自己训练小模型。

接下来可以往这些方向深入：

### 方向一：读原始论文

按这个顺序读，难度递增：



1. **《Attention Is All You Need》** — Transformer 原始论文（必读）

2. **《LLaMA: Open and Efficient Foundation Language Models》** — 现代 LLaMA 架构

3. **《Training language models to follow instructions with human feedback》** — InstructGPT（RLHF）

4. **《Direct Preference Optimization》** — DPO 原论文

### 方向二：改模型做实验

在本项目基础上尝试：



* 把 SwiGLU 换成传统 ReLU，对比效果

* 去掉残差连接，看深层模型能不能训练

* 调整位置编码（RoPE → 绝对位置编码）

* 试试不同的学习率调度（Cosine → Linear → Constant）

* 把 GQA 改成 MHA（多头注意力），对比显存和效果

### 方向三：学习更高级的技术



* **LoRA / QLoRA**：低秩适配，只用训练少量参数就能微调大模型

* **量化**：INT8 / INT4 / GGUF，让大模型在消费级显卡上跑起来

* **推测解码**：用小模型「猜」，大模型「验」，加速推理

* **MoE（混合专家）**：每次只激活部分参数，做大模型的新范式

* **分布式训练**：DDP / FSDP / 张量并行，多卡训练更大的模型

### 方向四：做自己的项目



* 用自己的数据训练一个领域助手（比如「编程助手」「客服机器人」）

* 把训练好的模型部署到公网（注意加认证）

* 做一个 RAG 系统：检索 + 生成，让模型能引用外部知识

* 参与开源项目，读真实大模型的源码（如 HuggingFace Transformers）



***

## 常见问题速查

**Q：没有 GPU 能学吗？**

A：能。本项目支持 CPU 兜底，但训练会很慢（可能慢 10-50 倍）。建议至少有一张

8GB 显存的 NVIDIA GPU。CPU 模式下程序会打印醒目警告。

**Q：8GB 显存够吗？**

A：够。默认 `small` 档位 + `balanced` 配置，8GB 显存可以跑通全部三阶段训练。

如果 OOM，切换到 `minimal` 档位或手动调小 batch。

**Q：训练要多久？**

A：取决于模型大小和数据量。`tiny` 档位 + 小数据，几十分钟能跑完；

`small` 档位 + 完整数据，可能需要几小时到一天。

**Q：训练中断了怎么办？**

A：两种入口都支持断点续训：重新运行同一命令会自动从该阶段的恢复点继续（`LLM-Lab train ...` 默认 `--resume`；教学入口 `python -m pipeline.train.*` 委托同一训练器）。

**Q：怎么知道模型训得好不好？**

A：看 loss 曲线是否稳定下降；每隔几步的样本生成质量是否提升；

训练完成后运行 `LLM-Lab evaluate` 看量化指标。

**Q：数据在哪里下载？**

A：运行 `setup.bat -WithData` 或 `uv run LLM-Lab prepare`，自动从 ModelScope 下载

中文数据集（约 10GB），存到 `data/` 目录。训练本身不会自动下载数据。



***

## 附录：项目文件索引



| 想学什么           | 看哪个文件 / 实验                                         |
| -------------- | --------------------------------------------- |
| 5 分钟全流程        | `quickstart.py`                               |
| 环境体检 + 显存预算表   | `check_env.py`（等价 `LLM-Lab doctor`）           |
| **概念实验（17 个）** |                                               |
| 向量与相似度         | `labs/01_vector.py`                           |
| 矩阵与线性变换        | `labs/02_matrix.py`                           |
| 梯度与梯度下降        | `labs/03_gradient.py`                         |
| 概率与交叉熵         | `labs/04_probability.py`                      |
| 单个神经元          | `labs/05_neuron.py`                           |
| 激活函数           | `labs/06_activation.py`                       |
| 损失函数           | `labs/07_loss_function.py`                    |
| 反向传播           | `labs/08_backprop.py`                         |
| 神经网络训练         | `labs/09_neural_network.py`                   |
| N-gram 语言模型     | `labs/10_ngram.py`                            |
| 词向量 Embedding  | `labs/11_word_embedding.py`                   |
| FFNN 语言模型（N-gram 到 RNN 的桥梁） | `labs/17_ffnn_lm.py`          |
| RNN 与 LSTM      | `labs/12_rnn_lstm.py`                         |
| 注意力机制          | `labs/13_attention.py`                        |
| Transformer 架构 | `labs/14_transformer.py`                      |
| Tokenizer 分词   | `labs/15_tokenizer.py`                        |
| 编码器-解码器        | `labs/16_encoder_decoder.py`                  |
| **对比实验（3 个）**   |                                               |
| 有注意力 vs 无注意力   | `experiments/01_with_vs_without_attention.py` |
| 性能优化开关对比       | `experiments/02_performance_optimization.py`  |
| MoE 与模型蒸馏       | `experiments/03_moe_distillation.py`          |
| **核心源码**        |                                               |
| 模型架构（最核心）      | `pipeline/model/architecture.py`              |
| 数据预处理          | `pipeline/data/prepare.py`                    |
| 教学版训练循环        | `pipeline/train/trainer.py`                   |
| 教学版推理服务        | `pipeline/serve/server.py`                    |
| 配置与显存估算        | `core/config.py`                              |
| 硬件探测与校准        | `core/hardware.py`                            |
| 工程版训练器         | `llm_lab/training/trainer.py`                 |
| 工程版 checkpoint | `llm_lab/training/checkpoints.py`             |
| DPO 策略与参考缓存    | `llm_lab/training/strategies.py`、`reference_cache.py` |
| 统一 CLI         | `llm_lab/cli.py`                              |
| 训练控制台          | `llm_lab/console/`                            |
| **脚本与文档**       |                                               |
| Windows 启动脚本    | `setup.bat`、`scripts/windows/README.md`       |
| Linux 启动脚本      | `setup.sh`、`scripts/prepare_full_run.sh`      |
| 全量测试           | `tests/`（230+ 用例）                            |
| 完整学习路线         | `docs/guide.md`                               |
| 常见问题           | `docs/faq.md`                                 |
| 架构说明           | `docs/architecture.md`                        |
| 跨平台部署          | `docs/deployment.md`                          |
| 控制台使用          | `docs/training-console.md`                    |



***

> 祝你学习愉快！记住：大模型不是魔法，它就是一堆矩阵运算 + 大量数据 + 耐心训练。
> 你已经能自己训练一个了，这已经超过了 99% 的人。