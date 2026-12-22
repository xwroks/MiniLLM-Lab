# MiniLLM-Lab 学习指南

> 🌐 语言 / Language: **简体中文** · [English](guide.en.md)

这是一个从零开始学习大语言模型（LLM）的教学项目。
不需要任何深度学习基础，跟着指南一步步来，你就能理解大模型是怎么训练出来的。

---

## 🚀 快速开始

### 第 0 步：部署环境（5 分钟）

**Windows：**

```bat
.\setup.bat -WithData
```

**Linux：**

```bash
./setup-linux.sh --with-data
```

**macOS（Apple Silicon）：**

```bash
./setup-macos.sh --with-data
```

开始训练前运行 `uv run MiniLLM-Lab ready --stage pretrain`。完整平台参数见 `docs/deployment.md`。

这个脚本会自动：
- 检查 Python 版本
- 安装依赖
- 检查 GPU
- 打印显存预算

### 第 1 步：快速上手（5 分钟）

```text
uv run python quickstart.py
```

也可以启动本地 Web 控制台，以可视方式完成环境检查、数据准备、训练、评估和监控：

```text
uv run MiniLLM-Lab console
```

详细操作见 [training-console.md](training-console.md)。

你会在 5 分钟内：
- 创建一个小模型
- 训练 200 步
- 看到模型生成一句话

🎉 恭喜！你已经跑通了整个流程！

---

## 📚 学习路线

### 第一阶段：理解概念（1-2 天）

这一阶段你不需要训练模型，只需要跑几个小实验，理解大模型的核心概念。

| 实验 | 你将学到什么 | 运行命令 |
|---|---|---|
| Lab 01 | 向量与相似度 | `uv run python labs/01_vector.py` |
| Lab 02 | 矩阵与线性变换 | `uv run python labs/02_matrix.py` |
| Lab 03 | 梯度与梯度下降 | `uv run python labs/03_gradient.py` |
| Lab 22 | 优化器对比（SGD/Momentum/Adam） | `uv run python labs/22_optimizers.py` |
| Lab 04 | 概率与交叉熵 | `uv run python labs/04_probability.py` |
| Lab 18 | Softmax 与采样 | `uv run python labs/18_softmax.py` |
| Lab 05 | 单个神经元 | `uv run python labs/05_neuron.py` |
| Lab 06 | 激活函数 | `uv run python labs/06_activation.py` |
| Lab 07 | 损失函数 | `uv run python labs/07_loss_function.py` |
| Lab 08 | 反向传播 | `uv run python labs/08_backprop.py` |
| Lab 09 | 完整神经网络训练 | `uv run python labs/09_neural_network.py` |
| Lab 10 | N-gram 语言模型 | `uv run python labs/10_ngram.py` |
| Lab 11 | 词向量（Embedding） | `uv run python labs/11_word_embedding.py` |
| Lab 17 | 前馈网络语言模型（N-gram → RNN 过渡） | `uv run python labs/17_ffnn_lm.py` |
| Lab 12 | RNN 与 LSTM | `uv run python labs/12_rnn_lstm.py` |
| Lab 13 | 注意力机制 | `uv run python labs/13_attention.py` |
| Lab 19 | 多头注意力 | `uv run python labs/19_multihead_attention.py` |
| Lab 14 | Transformer 拆解 | `uv run python labs/14_transformer.py` |
| Lab 20 | 残差连接与 LayerNorm | `uv run python labs/20_residual_layernorm.py` |
| Lab 15 | 分词器与词表 | `uv run python labs/15_tokenizer.py` |
| Lab 16 | 编码器与解码器 | `uv run python labs/16_encoder_decoder.py` |
| Lab 21 | 稀疏注意力与 KV Cache | `uv run python labs/21_sparse_attention.py` |
| Lab 23 | 评估与指标 | `uv run python labs/23_evaluation.py` |
| Lab 24 | LoRA 低秩微调 | `uv run python labs/24_lora.py` |
| Lab 25 | RAG 与检索 | `uv run python labs/25_rag.py` |
| Lab 26 | Agent 与工具调用 | `uv run python labs/26_tool_agent.py` |
| Lab 27 | 安全与护栏 | `uv run python labs/27_guardrails.py` |
| Lab 28 | 量化与低比特推理 | `uv run python labs/28_quantization.py` |
| Lab 29 | 长上下文与位置编码 | `uv run python labs/29_long_context.py` |
| Lab 30 | Capstone 领域助手 | `uv run python labs/30_capstone.py` |
| 对比实验 01 | 有 Attention vs 没 Attention | `uv run python experiments/01_with_vs_without_attention.py` |
| 对比实验 02 | 性能优化开关 | `uv run python experiments/02_performance_optimization.py` |
| 对比实验 03 | MoE 与模型蒸馏 | `uv run python experiments/03_moe_distillation.py` |
| 对比实验 04 | 规模定律粗算 | `uv run python experiments/04_scaling_laws.py` |
| 对比实验 05 | 数据质量最小实验 | `uv run python experiments/05_data_quality.py` |

> 3 个选修 CPU toy（分布式 / 多模态 / 推理）见 V1
> [选修专题](v1/site/advanced.html)。

> 每章练习、参考答案，以及 40 个 lab 的「改一改」任务：
> [docs/exercises.md](exercises.md)。

**你应该达到的状态：**
- 能解释向量、矩阵、梯度、概率这些数学基础
- 能解释神经元、激活函数、损失函数、反向传播
- 能解释什么是 token 和 embedding
- 能解释 N-gram、RNN/LSTM 的历史和局限
- 能解释注意力机制和 Transformer 架构
- 能解释编码器和解码器的区别
- 能说出混合精度、Flash/SDPA 注意力、梯度检查点、KV Cache 各自省什么显存、快多少
- 了解 MoE 和模型蒸馏的基本思路

---

### 第二阶段：跑通完整流程（2-3 天）

这一阶段你会用真实数据训练一个小模型，理解训练的完整流程。

| 步骤 | 内容 | 运行命令 |
|---|---|---|
| 1 | 数据预处理 | `uv run MiniLLM-Lab prepare --stages pretrain,sft,dpo` |
| 2 | 预训练（Pretrain） | `uv run python -m pipeline.train.pretrain` |
| 3 | 监督微调（SFT） | `uv run python -m pipeline.train.sft` |
| 4 | 偏好对齐（DPO） | `uv run python -m pipeline.train.dpo` |
| 5 | 启动推理服务 | `uv run MiniLLM-Lab serve` |

> **推理服务小知识**：启动时会**自动**按 `dpo_best → sft_best → pretrain_best` 的顺序加载最新的
> checkpoint，也可以用 `--checkpoint 路径` 手动指定。服务端口为 8998，接口与 OpenAI 兼容。
> 启动后用浏览器打开 `http://127.0.0.1:8998/`，可直接使用内置轻量聊天窗口（会话记录与管理、token 用量、流式输出、主题切换和采样参数设置）。
> 推理时同样使用 chat template 编码，保证和训练时的输入格式一致，模型才"听得懂"。

**你应该达到的状态：**
- 理解预训练是干什么的
- 理解 SFT 是干什么的
- 理解 DPO 是干什么的
- 能解释三者的区别
- 能把训练好的模型启动成一个 API 服务

#### 训练过程中你会观察到的工程细节

这些是工业界训练大模型的标准做法，代码里都实现了：

| 机制 | 作用 | 在哪里 |
|---|---|---|
| **硬件自适应** | 启动探测 GPU，自动定设备/精度/batch/检查点 | `core/hardware.py`、`llm_lab/training/engine.py` 的 `build_stage_plan()` |
| **混合精度 AMP** | bf16/fp16 前向，通常显著降低激活显存；是否提速取决于 GPU 与张量形状 | `core/hardware.py` 的 `autocast_context()` + `llm_lab/training/trainer.py` |
| **SDPA/Flash 注意力** | 不物化 seq×seq 分数矩阵，长序列又快又省显存 | `llm_lab/model/architecture.py` 的 `flash_self_attention()` |
| **GQA 零拷贝** | KV 头更少且直接交给算子，不物理复制 K/V | `llm_lab/model/architecture.py`（`enable_gqa`/expand 回退） |
| **梯度累积** | 小 micro_batch 累积多步，逼近等效大 batch（各 micro-batch 有效 token 数相近时与真正的大 batch 一致） | `llm_lab/training/trainer.py`、`compute_accumulation_steps()` |
| **梯度检查点** | 不保存全部激活、反向重算，用时间换显存 | `llm_lab/model/architecture.py` 的 `gradient_checkpointing_enable()` |
| **实测校准 batch** | GPU 上真实前向+反向逐级试探最稳 batch | `core/hardware.py` 的 `calibrate_micro_batch()` |
| **推理 KV Cache** | 生成时复用历史 K/V，长文本快数倍 | `llm_lab/inference/generation.py`（`use_cache=True`） |
| **Warmup** | 训练开始时学习率从小到大，避免初期梯度不稳定 | `llm_lab/training/engine.py` 的 `get_lr()`（调用方传 1 起步号） |
| **Cosine 衰减** | 学习率随训练平滑下降，后期收敛更稳 | `llm_lab/training/engine.py` 的 `get_lr()` |
| **梯度裁剪** | 限制梯度大小，防止梯度爆炸 | `llm_lab/training/trainer.py`（`grad_clip=1.0`） |
| **阶段终点 checkpoint** | 阶段结束保存最终权重为 `*_best.pth` | `llm_lab/training/runner.py`、`CheckpointManager` |
| **SFT loss mask** | SFT 只对 assistant 回复算 loss，不学问句 | `llm_lab/data/prepare.py` 的 `preprocess_sft()` |
| **DPO 参考缓存** | 首次用冻结 ref 计算分数，之后只驻留 policy | `llm_lab/training/reference_cache.py`、`strategies.py` |
| **OOM 自动降级** | 从完整恢复点重试并逐级缩小物理计算块，逻辑 batch 不变 | `llm_lab/training/trainer.py` |
| **样本记录** | 教学版循环每隔几步生成文本，存到 `runs/.../samples.txt`；统一训练入口保存指标与摘要 | `llm_lab/training/engine.py` 的 `train_loop()` |

---

### 第三阶段：做自己的实验（持续）

这一阶段你可以改配置、做实验，加深理解。

#### 常见实验

1. **改学习率**：把 lr 从 5e-4 改成 1e-3，看 loss 曲线怎么变
2. **改模型大小**：把 `size_preset` 从 `small` 改成 `tiny`，看训练快了多少
3. **改数据量**：把 `dataset_size` 从 `miniature` 改成 `standard`，看效果差多少
4. **改 batch size**：手动指定 `micro_batch_size`，看显存怎么变
5. **开关性能优化（推荐）**：
   - 把 `precision` 从 `auto` 改成 `fp32`，对比显存和速度（会明显变慢、更占显存）
   - 把 `gradient_checkpointing` 从 `auto` 改成 `true`/`false`，对比时间与显存
   - 直接跑 `experiments/02_performance_optimization.py`，一次性看到四项优化的收益

#### 怎么改配置？

打开 `user_config.yaml`，修改对应的参数。所有硬件相关选项默认都是 `auto`/`null`：
- `vram_limit_gb: null` 表示自动按物理显存 ×0.92 用满你的卡；想限制占用就填数字
- `precision / gradient_checkpointing / device` 都可设 `auto` 让程序决定
- `target_effective_batch_size` 是想要的等效大 batch，程序用"micro_batch × 累积步数"自动凑（向上取整，实际值可能略超目标，运行计划里会打印真实等效 batch）
- 每个阶段还能单独写 `micro_batch_size` 和 `gradient_accumulation_steps`（留空即自动）

---

### 第四阶段：理解工程实现（1-2 天）

第 39–48 章是与概念主线**并行**的第二轨：从需求与边界出发，把前面学过的注意力、训练、评估落成可运行的训练平台。它是工程实现课，起始前置只有第 2、22 章，后半段难度上升到第 48 章的交付实战；中途按实现需要引用第 26、30 章。想先补工程背景，可先读这几章。

| 实验 | 你将学到什么 | 运行命令 |
|---|---|---|
| Lab 31 | 需求与边界 | `uv run python labs/31_requirements.py` |
| Lab 32 | 架构与分层 | `uv run python labs/32_architecture.py` |
| Lab 33 | 最小可运行 | `uv run python labs/33_minimal_runnable.py` |
| Lab 34 | 数据管线 | `uv run python labs/34_data_pipeline.py` |
| Lab 35 | 训练内核 | `uv run python labs/35_training_core.py` |
| Lab 36 | 可恢复训练 | `uv run python labs/36_recovery.py` |
| Lab 37 | 评估 | `uv run python labs/37_evaluation.py` |
| Lab 38 | 服务层 | `uv run python labs/38_serving.py` |
| Lab 39 | 控制面 | `uv run python labs/39_control_plane.py` |
| Lab 40 | 测试、门禁与发布 | `uv run python labs/40_release.py` |

**你应该达到的状态：**
- 能把「稳定、快、易用」改写成别人能复现的验收判据
- 能读懂分层架构，并说清每层为什么存在
- 能解释训练内核、检查点恢复、服务层与控制面各自解决什么问题
- 能设计三层测试，并用退出码把结果变成门禁

---

## 🎯 学习目标

完成这个项目后，你应该能：

1. **解释大模型的工作原理**
   - Token、Embedding、Attention、Transformer
   - 预训练、SFT、DPO 的区别

2. **训练自己的小模型**
   - 会跑数据预处理
   - 会跑预训练
   - 会跑 SFT
   - 会启动推理服务

3. **做实验调参**
   - 会改学习率、batch size、模型大小
   - 会观察 loss 曲线
   - 会对比不同配置的效果

---

## 📁 项目结构

```
MiniLLM-Lab/
├── quickstart.py          # 5 分钟快速上手
├── check_env.py           # 环境体检（兼容入口，内部委托 MiniLLM-Lab doctor）
├── user_config.yaml       # 用户配置（改这里）
├── setup.bat / setup-linux.sh / setup-macos.sh   # 三平台独立部署入口
│
├── llm_lab/               # 工程实现包（统一 CLI + 训练控制台）
│   ├── cli.py             #   统一命令行：doctor/prepare/ready/train/evaluate/...
│   ├── config/            #   类型化配置
│   ├── training/          #   可恢复训练器、版本化 checkpoint、教学版 train_loop
│   ├── data/              #   memmap 数据集、长度分桶采样
│   ├── inference/         #   统一生成引擎（KV cache 流式生成）
│   ├── evaluation/        #   评估器与基准测试
│   ├── readiness/         #   doctor 环境诊断 + ready 训练就绪门禁
│   ├── runtime/           #   资源档位（minimal/balanced/throughput）
│   ├── console/           #   本地训练控制台（Web UI）
│   └── api/               #   OpenAI 兼容推理 API
│
├── core/                   # 底层：配置与硬件自适应（core ← llm_lab ← pipeline）
│   ├── config_schema.py    #   类型化配置的唯一定义处
│   ├── config_loader.py    #   配置文件加载
│   ├── config.py           #   配置读取 + 显存预算估算
│   ├── output.py           #   控制台输出统一处理
│   └── hardware.py         #   GPU 探测、AMP/精度、实测校准 batch
│
├── labs/                   # 40 个概念实验（01–40）
│
├── experiments/            # 对比实验
│   ├── 01_with_vs_without_attention.py
│   ├── 02_performance_optimization.py
│   ├── 03_moe_distillation.py
│   ├── 04_scaling_laws.py
│   ├── 05_data_quality.py
│   └── electives/          # 3 个选修 CPU toy（06–08）
│
├── pipeline/               # 脚本层：只做“参数解析 + 调用”，不放训练逻辑
│   └── train/
│       ├── pretrain.py     # 预训练入口（python -m pipeline.train.pretrain）
│       ├── sft.py          # 监督微调入口
│       └── dpo.py          # 偏好对齐入口
│
├── console/                # 前端控制台源码（React + Vite + Vitest）
│
├── tests/                  # 全量测试（900+ 用例）
├── scripts/                # 三平台独立脚本（windows/、linux/、macos/ + 入口文件）
│
├── runs/                   # 实验记录（自动生成）
├── data/                   # 训练数据
├── checkpoints/            # 模型权重
│
└── docs/
    ├── guide.md            # 本文件
    ├── exercises.md        # 章节练习集中复习版
    ├── faq.md              # 常见问题
    ├── architecture.md     # 架构说明
    ├── deployment.md       # 跨平台部署
    ├── training-console.md # 训练控制台使用
    ├── first-run-guide.md  # 首次运行与完整训练顺序
    ├── index.html          # 教程入口（跳转到 v1 教程）
    ├── v1/                 # V1 主线教程（单一内容源 + 生成站点）
    └── build/              # 独立工程课「从零构建 MiniLLM-Lab」（内容源 + 生成站点）
```

> **分层说明**：依赖方向固定为 `core ← llm_lab ← pipeline`（`tests/test_package_layers.py` 守护）。
> `core/` 放配置类型与硬件自适应；`llm_lab/` 是唯一的工程实现（模型、训练器、推理、
> 评估、控制台、API）；`pipeline/` 只有三个脚本入口（`pretrain`/`sft`/`dpo`），
> 负责解析参数并调用 `llm_lab.training.runner`。
> 想逐行读训练内部实现，看 `llm_lab/training/trainer.py`（生产路径）与
> `llm_lab/training/engine.py` 的 `train_loop()`（教学版循环，含 AMP、梯度累积、
> 梯度裁剪、学习率调度与 checkpoint）。正式训练用 `MiniLLM-Lab train <stage>`。

---

## ❓ 遇到问题？

查看 [faq.md](faq.md)，里面有最常见问题的解决方案。

## 🧪 统一评估与推理

`MiniLLM-Lab evaluate` 会按有效 token（DPO 按有效样本）聚合指标，同时写出
`metrics.json` 与 `metrics.txt`。默认加载该阶段自己的 `checkpoints/<stage>_best.pth`
（或 `<stage>_state/latest.pth`），不会拿别的阶段权重凑数；DPO 评估默认用
`checkpoints/sft_best.pth` 作为冻结参考模型，可用 `--reference-checkpoint` 覆盖。
报告里的 `perplexity_truncated` 表示 perplexity 是否触发了指数上限；
loss 非有限（NaN/Inf）时评估直接失败，不生成报告。
`MiniLLM-Lab generate`、快速上手脚本和 HTTP 服务共享
同一个 `GenerationEngine`，因此上下文裁剪、采样范围、EOS、停止原因和 token 用量一致。

HTTP 服务实现 `/health` 和 `/v1/chat/completions` 的受控子集，支持非流式与 SSE。
默认并发超限会排队；`--reject-on-full` 改为满槽立即 429，`--queue-timeout N`
改为最多等 N 秒、超时 429。

```text
uv run MiniLLM-Lab serve --reject-on-full
uv run MiniLLM-Lab serve --max-concurrency 2 --queue-timeout 3
```

请求中未支持的可选字段（如 `frequency_penalty`）会被忽略以兼容真实客户端；
空消息、未知角色、越界采样参数等结构问题返回 422。控制台内部任务 API 仍严格拒绝未知字段。
默认监听环回地址；若显式绑定公网地址，程序会输出无认证风险提示。

资源受限时使用 `MiniLLM-Lab train pretrain --profile minimal`；常规单卡使用 `balanced`；
显存充足且优先速度时使用 `throughput`。可先运行
`MiniLLM-Lab benchmark --profile minimal --steps 5`，结果会记录硬件、软件、开关、吞吐与峰值，
无法测量的 CUDA 指标会标记为不可用，不会写成 0。

---

## 🚀 发布与版本

共享代码版号在 `pyproject.toml` 维护，`scripts/bump_code_version.py` 会把它同步到
`llm_lab/__init__.py`、`console/package.json`、`console/package-lock.json` 与 `uv.lock`，
并登记 CHANGELOG 与 HISTORY。V1 教程版号单独放在 `docs/v1/VERSION`，不随代码发布自动变化。

一次完整发布推荐用脚本（要求工作区干净）：

```text
uv run python scripts/release.py patch --note "一句话变更"
```

脚本会依次完成：递增版本 → 生成练习表/模块地图 → 重建两个站点 →
ruff / pytest / 链接与命令审计 → 提交 → 打标签 → 同步 HISTORY →
amend 并重新打标签 → 校验标签。只查看步骤可加 `--dry-run`。

---

## 🎓 下一步

学完这个项目后，你可以：

1. **读更深入的理论**：
   - 《Attention Is All You Need》原始论文
   - 《LLaMA》论文
   - Karpathy 的 YouTube 视频

2. **用更大的模型**：
   - 把 `size_preset` 改成 `standard`
   - 用更多数据训练

3. **做更复杂的实验**：
   - LoRA 微调
   - 推理优化
   - 部署到生产环境

---

祝你学习愉快！🚀
