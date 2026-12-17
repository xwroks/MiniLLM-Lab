# MiniLLM-Lab 复评报告

> 🌐 语言 / Language: **简体中文** · [English](evaluation-report.en.md)

日期：2026-09-23

> **更新（2026-10-26）**：本报告是 2026-09-23 的复评快照，正文数字保留当时口径。
> 此后完成了一轮 P0–P2 修复、教程重构与版本对齐（详见 [CHANGELOG](../CHANGELOG.md)）；
> Windows 启动脚本已由 PowerShell 切换为原生 `.bat`。
> **当前版本、测试总数等会随时间变化的数字不再抄在这里**，
> 请以 [`docs/v1/VERSION`](v1/VERSION)（教程版）、`pyproject.toml`（代码版）、`CHANGELOG.md` 与本地 `scripts\check.bat`
> 的输出为准——写死的数字必然过期。

> **评估口径边界（2026-12-15 补充）**：内置 `MiniLLM-Lab evaluate` 只计算
> loss、perplexity、DPO 偏好准确率与奖励边际等训练过程指标，不包含数学、代码、
> 物理等任务级能力评测。真实全量数据上的三阶段质量、耗时与磁盘占用验收仍未完成；
> 小规模真实语料上的冒烟结果不构成该验收的替代。

## 结论

当前版本达到可用于教学、单机三阶段实验和本地推理服务的工程基线，综合评分 **94/100**。相比初始实现，训练、恢复、评估、生成和服务已统一为一套可测试核心；低资源收益来自长度分桶、梯度检查点、动态计算块降级和 DPO 参考分数缓存，而非降低训练正确性。

## 验证环境与证据

- Windows，Python 3.14.7，PyTorch 2.11.0+cu128，Transformers 5.17.0。
- NVIDIA GeForce RTX 5070 Ti Laptop GPU，11.94 GiB，BF16/TF32/SDPA 可用。
- `compileall` 覆盖 `llm_lab`、`core`、`pipeline`、`labs`、`experiments`、`tests` 和入口脚本。
- 19 个测试脚本、66 项检查全部通过（当时基线），覆盖配置、数据、策略、checkpoint、恢复、OOM、评估、生成、CLI、API/SSE、资源档位、分桶、DPO 缓存、基准和产物。
- CPU 合成端到端链路通过：训练中断、恢复、评估、生成和非流式 API。

## 实测资源结果

结果来自 `runs/benchmark-*.json`，仅表示当前机器、26,350,080 参数模型和 2 个测量 step，不推断其他 GPU 的绝对吞吐。

| profile | seq | micro/effective | AMP | checkpoint | tokens/s | 峰值分配显存 |
|---|---:|---:|---|---|---:|---:|
| minimal | 256 | 2/32 | BF16 | 开 | 4,590 | 527.5 MiB |
| balanced | 512 | 2/32 | BF16 | 关 | 15,201 | 832.7 MiB |

`minimal` 的梯度重算降低峰值，但在本机显存充足时吞吐明显较低；因此自动档位在约 12GB GPU 上选择 `throughput`，用户仍可显式限制为 `minimal`。4GB 和 6–8GB 档位通过合成硬件决策测试，但尚未在对应实体 GPU 上测量，不能把兼容目标表述为实测保证。

## 评分

| 维度 | 得分 | 证据与扣分 |
|---|---:|---|
| 架构 | 14/15 | 核心分层和单一语义已建立；仍保留教学兼容层，存在少量重复装配。 |
| 正确性 | 19/20 | 关键边界与数值等价有测试；未用真实全量数据完成三阶段质量验收。 |
| 低资源效率 | 18/20 | AMP、SDPA、分桶、检查点、计算块降级、DPO 缓存均已落地；4/8GB 实卡未测。 |
| 可靠性 | 14/15 | 原子 checkpoint/报告、严格指纹、有限 OOM 重试、SSE 清理；长时训练故障注入仍有限。 |
| 可测试性 | 10/10 | 纯决策函数、依赖注入和当时 66 项自动检查（当前基线见页首注记）。 |
| 可复现性 | 8/8 | 完整 RNG 恢复、数据位置、指纹、环境、Git 状态和版本化产物。 |
| 易用性 | 6/7 | 统一 CLI、兼容旧入口、安全默认；首次数据仍约 10GB，服务不含认证。 |
| 文档 | 5/5 | README、指南、FAQ、架构、变更记录和本报告一致。 |
| **总计** | **94/100** | 适合发布为低资源教学与实验版本。 |

## 真实数据子集冒烟验收（2026-12-15）

范围：`data/raw` 真实语料、`training.dataset_size=miniature`、`model.size_preset=small`（约 26M 参数）。
这是**子集冒烟**，用来验证真实数据上的三阶段通路与资源量级，不等于全量数据的三阶段质量验收。

环境：Windows 11，Python 3.12.14，PyTorch 2.11.0+cu128，NVIDIA GeForce RTX 5070 Ti Laptop GPU
（11.94 GiB，驱动 591.86），`profile=throughput`、bf16、TF32、梯度检查点关闭。

数据（`uv run MiniLLM-Lab prepare --offline`）：

| 阶段 | 扫描 | 有效 | 训练 / 验证 | 最长 token | 总 token |
|---|---:|---:|---|---:|---:|
| pretrain | 10000 | 10000 | 9505 / 495 | 512 | 2,828,422 |
| sft | 5000 | 4988（跳过 12） | 4744 / 244 | 512 | 1,532,761 |
| dpo | 1000 | 969（跳过 31） | 929 / 40 | 512 | 410,066 |

`data/processed` 共 21 个文件、36.5 MB。

训练（每个阶段都用 `--no-resume` 从头开始）：

| 阶段 | micro × 累积 | 实测校准 | 更新步 | 训练用时 | 训练峰值显存 | 末步 loss | padding |
|---|---:|---|---:|---:|---:|---:|---:|
| pretrain | 32 × 1 | 是 | 894 | 173.4 s | 7.31 GiB | 1.6967 | 30.3% |
| sft | 32 × 1 | 是 | 447 | 94.7 s | 7.31 GiB | 1.7669 | 54.9% |
| dpo | 16 × 2 | 是（双模型校准） | 30 | 9.5 s | 7.16 GiB | 0.6951 | 67.0% |

训练峰值显存取 `Trainer.fit` 期间的 `torch.cuda.max_memory_allocated()`，在
实测校准之后重置峰值统计，不包含校准探测 batch 的临时峰值。逐更新 loss 曲线由
`event_sink` 的 `train.progress` 记录，分别有 894 / 447 / 30 个点，本地保存在
`runs/acceptance-baseline/`（该目录被 `.gitignore` 忽略，不随仓库提交）。
曲线摘要：pretrain 8.8788 → 1.6967（最低 1.4368），sft 1.8821 → 1.7669
（最低 1.3737），dpo 0.6965 → 0.6951（最低 0.6844）。

评估（验证集）：

- SFT：loss 1.7257、perplexity 5.616、15,947.6 tokens/s、35,756 token、2.24 s、峰值显存 135.8 MiB
- DPO：loss 0.6906、reward_margin 0.0056、preference_accuracy 0.625、3,894 token、3.28 s、峰值显存 236.4 MiB

产物：`checkpoints/{stage}_best.pth` 各 100.5 MB，`checkpoints/{stage}_state/latest.pth` 各 301.7 MB。

本轮暴露并已修复的问题（2026-12-15）：

1. DPO 默认配置在本机 OOM：原先 `runner.py` 对 DPO 传 `model=None` 且没有
   `custom_calibrate`，`build_stage_plan` 因此跳过实测校准，理论 micro_batch=64
   覆盖不了 chosen + rejected 双前向计算图。现已新增 `calibrate_dpo_batch`
   （参考模型前向 + policy 两次前向 + 反向），由 `runner.py` 通过
   `custom_calibrate` 注入；默认配置运行实测校准得到 micro_batch=16（32 时预计
   峰值 13.85 GB 超过 9.89 GB 预算），30 次更新完成，不再需要显式写
   `training.dpo.micro_batch_size`。
2. OOM 自动回滚没有生效：`Trainer` 原先只捕获 `torch.cuda.OutOfMemoryError`，
   而本机 PyTorch 2.11 抛出的是 `torch.AcceleratorError`（两者互不为子类）。
   现已新增 `core.hardware.is_cuda_oom`，统一识别 `OutOfMemoryError`、
   `AcceleratorError` 与带 CUDA 字样的 OOM `RuntimeError`，并用于
   `Trainer`、`run_with_oom_retries` 与 `calibrate_micro_batch`；单测覆盖了
   `AcceleratorError` 重试路径与普通内存错误不误判。本轮修复后未再触发真实
   OOM，因此该路径只有单测覆盖，尚未在实体 GPU 上再次实测回滚。
3. DPO 参考缓存无法断点续建：`ReferenceLogProbCache.build` 原先中断后从头重算。
   现已按块 flush 数据后原子记录 `completed` 偏移；重启时校验格式、兼容性指纹、
   样本数、偏移与临时文件大小，满足条件则从已完成块继续，不满足则从头重建。
   单测覆盖中断后续建、指纹变化后重建与缓存不可加载状态；已完成缓存的格式不变。

DPO 指标仍偏弱：1 epoch、30 次更新、lr 5e-7，训练末步 preference_accuracy 0.5、
验证集 0.625、reward_margin 0.0056；样本量与更新步数都太小，不能据此判断 DPO 是否有效。

未覆盖：`standard` 全量档位、4GB / 8GB 实卡、长时间故障注入、任务级能力评测。

## 仍存在的问题

1. 真实数据只完成 miniature 子集冒烟（见上一节），未执行 `standard` 全量的
   pretrain→SFT→DPO 质量、耗时和磁盘占用验收。
2. HTTP 无认证、限流持久化、动态批处理和多模型路由，只应默认绑定本机。
3. 基准目前是短时单变量框架；需要在 4GB、8GB 和 CPU 实机建立长期基线后才能形成硬件承诺。
4. 发布 wheel 的项目外配置/数据定位仍以源码工作区为主，当前最稳使用方式是项目目录中的 `uv sync`。

## 后续优化顺序

1. 在 4GB、8GB、12GB 三档实体硬件执行固定数据子集的三阶段验收，并把质量、峰值、吞吐写入版本化基线。
2. 增加动态推理批处理和可选 API key/可信代理配置；保持本地单槽为默认。
3. 将默认配置与 tokenizer 改为包资源，补 wheel 安装后的隔离目录测试。
4. 增加长时故障注入：磁盘满、进程终止、损坏索引和连续 OOM。
