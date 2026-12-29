# MiniLLM-Lab：从零学习大语言模型

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

> **🚀 在线教程展示**：[https://minillm.playdemo.cn](https://minillm.playdemo.cn)

> 训练语料下载：<br>
> &nbsp;&nbsp;&nbsp;&nbsp;ModelScope https://www.modelscope.cn/datasets/pengtao188/minillm-lab<br>
> &nbsp;&nbsp;&nbsp;&nbsp;Hugging Face https://huggingface.co/datasets/pengtao188/minillm-lab

> 一个面向零基础学生的大模型学习项目
> 不需要深度学习基础，跟着步骤来，你就能理解大模型是怎么训练出来的。

---

> **🌐 中英双语随时切换**：教程网站、工程课程网站和训练控制台均支持一键切换 中文 / English；面向读者的仓库文档也提供英文 `.en.md` 姊妹篇。
>
> **🌗 白天 / 夜晚主题**：教程网站与工程课程网站均支持一键切换白天 / 夜晚主题（偏好保存在浏览器本地、跨站共享，滚动条统一为 8px 深色轨道 + 主题色渐变滑块）；训练控制台同样支持浅色 / 深色主题。
> - 教程：中文 `docs/v1/site/index.html`，英文 `docs/v1/site/en/index.html`
> - 工程课程：中文 `docs/build/site/index.html`，英文 `docs/build/site/en/index.html`
> - 训练控制台：顶部栏的 `English` / `中文` 按钮
> - 仓库文档：中文原文与 `<name>.en.md` 英文版同目录成对存放，标题下方有 `简体中文 / English` 切换链接（如 `docs/architecture.md` ↔ `docs/architecture.en.md`）；配图使用英文资源（`docs/diagrams-en/`、`docs/build/favicon-en.svg`）
> - 默认中文；切换后偏好保存在浏览器 `localStorage`（`llm-lab.lang`），刷新与页面跳转保持不变，访问中文页面时会按已保存的英文偏好跳到对应英文页
> - 仍仅提供中文的部分：CLI、lab 与实验的输出；生成表格（`docs/exercises.md`、`docs/v1/CHAPTER_LAB_MAP.md`、`docs/v1/MODULE_MAP.md`）；发布历史（`CHANGELOG.md`、`docs/v1/HISTORY.md`）。`LICENSE` 为官方英文法律文本。

## ✨ 特性

- **零基础友好**：每一步都有详细注释和解释
- **快速反馈**：教学阶段 3 分钟跑一轮实验
- **对比实验**：直观看到每个技术点的作用（含"性能优化开关对比"实验）
- **硬件自适应**：启动自动探测真实 GPU（显存 / bf16 / TF32 / FlashAttention），
  8GB 只是保底基线不是上限——12/16/24GB 卡自动放大 batch 提速，4/6GB 卡自动收缩并开启省显存模式；没有 GPU 时回退 CPU + fp32 兜底并打印醒目警告（强烈建议 NVIDIA GPU）
- **现代训练加速**：混合精度 AMP（bf16 优先 / fp16 回退）、SDPA/Flash 注意力、
  GQA 零拷贝、推理 KV Cache、梯度累积、梯度检查点、fused AdamW、TF32，全部可在配置里开关
- **不 OOM**：理论估算 + GPU 真实前向反向实测校准 batch，万一 OOM 自动缩小前向 chunk 并回滚重试
- **实验可记录**：每次训练自动保存配置、数据清单、运行计划、指标与摘要（`runs/<run-id>/`）
- **完整训练工程**：warmup + cosine 学习率、梯度裁剪、阶段终点 checkpoint（`*_best.pth`）
- **可检验**：V1 49 章零基础教程 + 40 个可运行实验（22 个基础 lab + 18 个实战 lab）、
  每章末尾「练习 + 折叠答案」
  （[练习索引](docs/v1/site/exercises.html)）、40 个 lab 的「改一改」任务
  （[docs/exercises.md](docs/exercises.md)），教程命令与链接有自动化一致性测试
- **可视化**：197 张 SVG（教程内联 93 + 资源 0 + 图集 104，以动画为主、含静态降级图，统一线宽/字号/
  箭头/圆角规范；全部图表文字与数学公式统一放大 2 号且图框不放大）+ 11 个交互演示（白天/夜晚双主题，与正文视觉一致：Softmax 温度、
  梯度下降、分词、注意力热力图、多头切换、残差开关、量化格点、上下文显存、
  召回重排、三维词向量、异或直线），纯 SVG/CSS/JS、无外部依赖（[教程首页](docs/v1/site/index.html)）
- **速查手册**：术语表、公式速查、命令速查与排错索引，把 V1 49 章的高频结论压成可检索的四张表（[速查手册](docs/v1/site/reference.html)）；另有[目标-练习矩阵](docs/v1/site/matrix.html)
- **六道学习关卡**：每关自测题 + 可运行任务 + 过关标准，把「读过」变成「能复述、能跑通」（[学习关卡](docs/v1/site/checkpoints.html)；[选修专题](docs/v1/site/advanced.html)）
- **选修模拟实验**：3 个 CPU toy（梯度平均、合成多模态对齐、verifier/pass@k），明确标注 synthetic，不属于生产功能（[选修专题](docs/v1/site/advanced.html)）
- **三阶段真实训练**：预训练 → SFT（只学 assistant 回复）→ DPO（真偏好对齐）
- **本地训练控制台**：任务、训练、checkpoint、评估、生成、服务、全功能监控和告警统一 Web 管理，空闲时不加载模型

> **评估口径**：内置 `MiniLLM-Lab evaluate` 产出的是训练过程指标（loss、perplexity、
> DPO 偏好准确率与奖励边际），不包含数学、代码等任务级能力评测；真实全量数据上的
> 三阶段质量验收仍属待完成项。

---

## 🚀 快速开始

### 1. 一键部署（Windows / Linux / macOS）

```bat
.\setup.bat -WithData        # Windows：环境、依赖、数据与训练就绪检查
.\setup.bat -WithData -WithMonitoring
.\setup.bat -SkipPythonInstall  # 不自动装 Python，缺失时仅报错
.\setup.bat -Help            # 查看全部参数
```

```bash
./setup-linux.sh --with-data        # Linux
./setup-linux.sh --with-data --with-monitoring
./setup-macos.sh --with-data        # macOS（Apple Silicon，CPU）
```

脚本会**自动检测缺失项并完成配置**，全程幂等可重复运行（Windows 批处理版要求 uv 已安装，缺失时会提示官方安装地址）：
- **Python 3.10–3.14**：默认由 uv 安装和管理 Python 3.12
- **uv 包管理器**：Linux/macOS 的 setup 脚本缺失时自动安装；Windows 批处理脚本提示从 <https://astral.sh/uv> 一次性安装
- **项目依赖**：`uv sync`；Windows/Linux 默认 **CUDA 12.8 / cu128** 版 PyTorch（已覆盖 RTX 50 系 Blackwell sm_120），macOS 自动改用 PyPI 的 CPU 轮子
- **GPU / 驱动校验**：检测 NVIDIA GPU 与驱动版本（>=570），确认 PyTorch 为 CUDA 构建；有 GPU 但装成 CPU 版时自动强制重装 cu128 版
- **数据**：默认读取 `data/raw/pretrain.jsonl`、`sft.jsonl`、`dpo.jsonl`；文件名与目录可在 `user_config.yaml` 的 `data` 段修改；缺失时会自动测试 ModelScope / Hugging Face 下载速度并从更快站点下载（`data.auto_download` 可关闭）；`-WithData` / `--with-data` 会触发 `MiniLLM-Lab prepare`。数据格式、获取和转换见 [docs/data-guide.md](docs/data-guide.md)
- **完整性 + 体检**：运行可打包的 `MiniLLM-Lab doctor` 与严格的 `MiniLLM-Lab ready`

> **硬件建议**：强烈建议一张 NVIDIA 独显（8GB 显存为保底基线，12/16/24GB 更佳）。
> 没有 GPU 时程序会回退 CPU + fp32 **兜底**并打印醒目警告，但训练三阶段会非常慢，只适合跑通概念；
> 装回 GPU 版只需在项目目录执行 `uv sync`（详见 [docs/faq.md](docs/faq.md) 问题 2）。
>
> **macOS 说明**：仅 Apple Silicon（arm64）+ macOS 11 或更新版本；PyTorch 从 PyPI 安装 CPU 轮子，项目训练内核未接入 MPS，实际以 CPU 运行。Intel Mac 不在当前 PyTorch 轮子支持范围内。

### 平台脚本说明

| 平台 | 入口 | 说明 |
|---|---|---|
| Windows 10/11 | `setup.bat`、`scripts/windows/*.bat`、`scripts/*.bat` | 原生 cmd 批处理；**不需要 PowerShell** |
| Linux | `setup-linux.sh`、`scripts/linux/*.sh` | Bash 3.2+；不包含 macOS 逻辑 |
| macOS | `setup-macos.sh`、`scripts/macos/*.sh` | Bash 3.2+；Apple Silicon + macOS 11+，CPU 运行 |
| 所有平台 | `uv run MiniLLM-Lab ...` | 核心逻辑在 Python CLI，不依赖任何 PowerShell 模块 |

> `setup.sh`、`scripts/check.sh` 等旧文件名保留为**兼容分发器**：`setup.sh` 转到
> `setup-linux.sh` / `setup-macos.sh`，其余转到 `scripts/linux|macos/` 下的同名脚本。
> 新脚本请直接使用对应平台的独立文件。
> 图表数据快照的逐字节一致性由 Windows/Linux 门禁保证；macOS 只验证构建与结构。
> BAT 是 Windows 专用格式，PowerShell 不在运行依赖中。
> 旧版 CHANGELOG 里仍可能出现 `.ps1` 名称，那只是历史记录，不是当前运行步骤。

### 本地质量门禁

改动代码或教程后，跑一条命令确认没有破坏任何东西：

```bat
scripts\check.bat
```

Linux：

```bash
bash scripts/linux/check.sh
```

macOS：

```bash
bash scripts/macos/check.sh
```

依次执行 ruff 静态检查、格式检查、全量测试、图表运行时单测、链接/锚点审计、
命令审计、HISTORY 锚点只读校验、练习表生成、站点重建、一致性校验，以及
"测试有没有把仓库改脏"的工作区核对。图表运行时单测与前端构建需要 Node 22+
（仅开发/门禁需要；运行项目和训练不需要 Node）。只想跑受影响的检查时用
`uv run python scripts\check_changed.py`（仅文档改动才走局部测试），
详见 [docs/v1/README.md](docs/v1/README.md#本地质量门禁)。

### 2. 快速上手（5 分钟）

```text
uv run python quickstart.py
```

你会在 5 分钟内：
- 创建一个小模型
- 训练 200 步
- 看到模型生成一句话

🎉 恭喜！你已经跑通了整个流程！

### 2.5 不用下载 4GB 数据，也能跑完三阶段

真实训练语料约 4GB，初次体验往往卡在"先下数据"。合成语料模式会现场生成
几百 KB 的玩具语料（天气播报小世界），几分钟内跑通
`pretrain → SFT → DPO`：

```bat
uv run MiniLLM-Lab prepare --synthetic
uv run MiniLLM-Lab train pretrain
uv run MiniLLM-Lab train sft
uv run MiniLLM-Lab train dpo
```

- 语料生成是确定性的（默认 seed 42），同样参数永远得到同样文件；
- 语料写到 `data/raw/synthetic/`，不会覆盖你的真实数据；
- 想看真实数据训练效果时，改用 `uv run MiniLLM-Lab prepare` 即可。

> **教程版本**：[V1 49 章（教程版 1.0.40 / 代码版 1.26.135）](docs/v1/site/index.html)。
>
> 默认入口 `docs/index.html` 指向 V1；兼容性见 [docs/v1/COMPATIBILITY.md](docs/v1/COMPATIBILITY.md)。
> 教程版号（`docs/v1/VERSION`）与共享代码版号（`pyproject.toml`）独立演进。

> **工程课（独立）**：[docs/build/site/index.html](docs/build/site/index.html)。
> 从零构建同一个系统的项目式课程（需求 → 架构 → 开发 → 测试 → 发布），
> 与上面的 AI 教程互不混合，也不共享章节内容。

### 3. 开始系统学习

查看 [docs/guide.md](docs/guide.md)，按学习路线一步步来。

### 4. 统一命令行

```text
uv run MiniLLM-Lab doctor
uv run MiniLLM-Lab prepare
uv run MiniLLM-Lab ready --stage pretrain
uv run MiniLLM-Lab train pretrain
uv run MiniLLM-Lab train sft
uv run MiniLLM-Lab train dpo
uv run MiniLLM-Lab evaluate sft --output-dir runs/evaluation
uv run MiniLLM-Lab generate --prompt "你好" --max-tokens 64
uv run MiniLLM-Lab serve
uv run MiniLLM-Lab benchmark --profile minimal --steps 5
uv run MiniLLM-Lab console
```

Windows 正式训练可按编号运行 [scripts/windows](scripts/windows/README.md) 中的 01–06 脚本；每个训练阶段都会先执行严格门禁，首次运行默认不恢复旧状态。
首次部署、控制台启动和三阶段训练的完整顺序见 [首次运行与完整训练顺序](docs/first-run-guide.md)。
数据格式、公开数据转换和 `--stages` 用法见 [训练数据指南](docs/data-guide.md)。

训练默认自动从完整状态 checkpoint 恢复；传 `--no-resume` 可重新开始。服务默认只监听
`127.0.0.1:8998`，且只允许一个生成任务占用模型。启动后用浏览器打开 `http://127.0.0.1:8998/`，即可使用内置轻量聊天窗口（会话管理、重命名/删除、token 用量、流式输出、白天/夜晚主题与采样参数设置）。`python -m pipeline.train.*` 兼容入口继续可用。

资源档位：`minimal` 优先最低峰值，`balanced` 兼顾速度与容量，`throughput` 在显存充足时优先吞吐。
显式配置始终覆盖档位；`auto` 表示继续交给档位或硬件决策。架构与实测见
[docs/architecture.md](docs/architecture.md)。
训练控制台的安全边界、暂停恢复、监控和构建方法见 [docs/training-console.md](docs/training-console.md)。
跨平台部署、离线模式和正式训练准备见 [docs/deployment.md](docs/deployment.md)。

---

## 📚 学习路线

```
第一阶段：理解概念（1-2 天）
├── Lab 01: 向量与相似度
├── Lab 02: 矩阵与线性变换
├── Lab 03: 梯度与梯度下降
├── 对比实验 01：有 Attention vs 没 Attention
└── 对比实验 02：性能优化开关（AMP / Flash注意力 / 检查点 / KV Cache）

第二阶段：跑通完整流程（2-3 天）
├── 数据预处理
├── 预训练（Pretrain）
├── 监督微调（SFT）
└── 偏好对齐（DPO）

第三阶段：做自己的实验（持续）
├── 改学习率 / 模型大小 / 数据量
├── 在 user_config.yaml 里开关各项优化、对比显存与速度
└── 启动推理服务
```

详细路线见 [docs/guide.md](docs/guide.md)。源文件编号、显示章号与 lab 教学顺序的对应关系见
[docs/v1/CHAPTER_LAB_MAP.md](docs/v1/CHAPTER_LAB_MAP.md)。

---

## ⚙️ 配置

所有配置都在 `user_config.yaml` 里，你只需要改这一个文件。**默认全部 `auto`/`null`，
程序会探测你的真实 GPU 并给出综合最优配置，一般无需手动改。**

```yaml
hardware:
  vram_limit_gb: null        # null=自动按物理显存×0.92 用满；填数字=手动封顶(GB)
  device: "auto"             # auto / cuda / cpu
  precision: "auto"          # auto / bf16 / fp16 / fp32
  gradient_checkpointing: "auto"   # auto / true / false（用重算换显存）
  auto_tune: true            # 训练前用真实前向+反向实测最稳 batch
  target_effective_batch_size: 32  # micro_batch × 梯度累积步数 自动凑到它附近

model:
  size_preset: "small"       # tiny(~4.5M) / small(~26M) / standard(~80M)

training:
  dataset_size: "miniature"  # miniature（1万条）/ standard（全量）
```

自适应逻辑一览：

| 你的硬件 | 自动决策 |
| --- | --- |
| 12/16/24GB 及以上 | bf16、放大 micro_batch、关闭检查点，吃满显存提速 |
| 8GB（基线） | bf16、适中 batch，多数阶段流畅 |
| 4/6GB 小卡 | 缩小 batch、自动开梯度检查点、用梯度累积维持等效大 batch |
| 无 NVIDIA GPU | 回退 CPU + fp32 兜底（很慢，仅跑通概念），并打印醒目警告 |

> 每项优化都能手动开关，本身就是最好的教学对照（见对比实验 02）。
> 万一仍然 OOM，会自动把前向 chunk 减半、回滚到最近 checkpoint 重试。

---

## 📁 项目结构

```
MiniLLM-Lab/
├── quickstart.py          # 5 分钟快速上手
├── check_env.py           # 环境体检（兼容入口，内部委托 MiniLLM-Lab doctor）
├── user_config.yaml       # 用户配置（硬件自适应 / 模型 / 训练）
├── setup.bat / setup-linux.sh / setup-macos.sh   # 三平台独立部署入口
├── pyproject.toml         # 依赖与 cu128 源配置（uv 管理）
│
├── llm_lab/               # 工程实现包（统一 CLI + 训练控制台）
│   ├── cli.py             #   统一命令行：doctor/prepare/ready/train/evaluate/generate/serve/benchmark/console
│   ├── config/            #   类型化配置的再导出（定义在 core/config_schema.py）
│   ├── model/             #   Transformer 架构 + tokenizer 资源（唯一实现）
│   ├── training/          #   训练内核、阶段策略、可恢复训练器、版本化 checkpoint、DPO 参考缓存
│   ├── data/              #   memmap 数据集、长度分桶采样器、数据预处理
│   ├── inference/         #   统一生成引擎（含 KV cache 流式生成）
│   ├── evaluation/        #   评估器与可重复基准测试
│   ├── readiness/         #   doctor 环境诊断 + ready 训练就绪门禁
│   ├── runtime/           #   资源档位（minimal/balanced/throughput）
│   ├── console/           #   本地训练控制台（FastAPI + SQLite + WebSocket + 前端 SPA）
│   └── api/               #   OpenAI 兼容推理 API 与服务
│
├── core/                   # 基础层：所有其它层都依赖它
│   ├── config_schema.py    #   类型化配置与约束（唯一定义处）
│   ├── config_loader.py    #   配置文件加载
│   ├── config.py           #   配置读取 + 显存预算估算
│   ├── hardware.py         #   GPU 探测、AMP/精度、实测校准 batch
│   └── output.py           #   控制台输出兼容
│
├── pipeline/               # 脚本层：只放训练入口
│   └── train/              #   pretrain / sft / dpo 入口
│
├── console/                # 前端控制台源码（React + Vite + Vitest）
│
├── labs/                   # 40 个可运行实验（22 概念 + 18 实战，01–40）
├── experiments/            # 5 个对比实验（注意力 / 性能 / MoE / 规模定律 / 数据质量）
│   └── electives/          #   3 个选修 CPU toy（分布式 / 多模态 / 推理）
├── tests/                  # 全量测试（900+ 用例，覆盖训练/控制台/数据/推理/评估）
├── scripts/                # 三平台独立脚本（windows/、linux/、macos/ + 入口文件）
│
├── runs/                   # 实验记录（自动生成）
├── data/                   # 训练数据
├── checkpoints/            # 模型权重
│
└── docs/
    ├── index.html          # 教程入口（跳转到 v1 教程）
    ├── exercises.md        # 章节练习集中复习版
    ├── guide.md            # 学习指南
    ├── faq.md              # 常见问题
    ├── architecture.md     # 架构说明
    ├── deployment.md       # 跨平台部署与离线模式
    ├── training-console.md # 训练控制台使用
    ├── first-run-guide.md  # 首次运行与完整训练顺序
    ├── data-guide.md       # 数据获取、转换与预处理
    ├── ACKNOWLEDGEMENTS.md # 代码中直接使用的开源项目与鸣谢
    ├── THIRD_PARTY_NOTICES.md # 随 wheel 分发的前端组件许可证全文
    ├── diagrams/           # 共享动画 SVG 图集
    ├── v1/                 # V1 主线教程（内容源 + 生成站点 + Three.js 图表运行时）
    └── build/              # 独立工程课「从零构建 MiniLLM-Lab」（内容源 + 生成站点）
```

---

## 🎯 学完你能做到什么？

- ✅ 解释大模型的工作原理（Token、Embedding、Attention、Transformer）
- ✅ 训练自己的小模型（预训练 → SFT → DPO）
- ✅ 改配置做实验，观察不同参数的影响
- ✅ 启动一个 OpenAI 兼容的推理服务

---

## ❓ 遇到问题？

查看 [docs/faq.md](docs/faq.md)，里面有最常见问题的解决方案。

> 当前 checkpoint 包含模型、优化器、调度器、混合精度、训练位置和随机状态，并在加载时
> 校验配置、tokenizer、数据与阶段指纹。

---

## 📄 License

本项目采用 **MITNC-1.1**（SPDX: `LicenseRef-MITNC-1.1`），完整条款见根目录 [LICENSE](LICENSE)；协议主页：[github.com/the-shop/mitnc](https://github.com/the-shop/mitnc)。

- **MIT 式宽松授权**：在遵守许可条件的前提下，允许任何非排除主体免费使用、复制、修改、合并、发布、分发、再许可和销售本项目及其衍生作品；再分发时须保留版权、完整许可与 SPDX 等标识，并继续适用第 2 条限制条款。
- **行为定义排除主体（No Capture）**：协议第 2 条对在公开第三方作品上训练通用或基础模型、却对公众施加不对称研究限制或 VIP 门控的受控集团及其相关人员/服务不授予许可，并保留全部权利及文本与数据挖掘权利；停止相关行为并连续 30 天公开可验证整改后可恢复后续版本权利。
- **性质说明**：MITNC-1.1 是基于 MIT 的源码可用（source-available）许可，因按行为排除特定主体而不属于 OSI 认证的开源许可。

第三方组件与致谢：

- [docs/ACKNOWLEDGEMENTS.md](docs/ACKNOWLEDGEMENTS.md)：代码中直接使用的开源项目清单
- [docs/THIRD_PARTY_NOTICES.md](docs/THIRD_PARTY_NOTICES.md)：随 wheel 分发的第三方前端组件许可证与版权声明全文

---

祝你学习愉快！🚀
