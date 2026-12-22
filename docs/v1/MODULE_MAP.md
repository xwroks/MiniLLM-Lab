# 模块地图

> 本文件由 `scripts/generate_module_map.py` 从代码生成，请勿手工编辑。
> 它回答两个问题：**这个文件是干什么的**、**去哪一章读它**。

共 110 个模块，其中 109 个已在教程正文中被点名（其余模块的说明见本表「职责」列）。

## core（底层：配置 / 硬件 / 输出）

| 模块 | 行数 | 职责 | 教程章节 |
|---|---:|---|---|
| `core/__init__.py` | 18 | core：MiniLLM-Lab 的基础层（被所有其它层依赖） | 40 · 架构与分层：先定依赖再定目录 |
| `core/config.py` | 398 | 配置加载与显存自动计算模块 | 27 · 显存优化（GPU Memory）：小显存怎样跑大模型 |
| `core/config_loader.py` | 24 | 配置文件加载 | 40 · 架构与分层：先定依赖再定目录 |
| `core/config_schema.py` | 312 | MiniLLM-Lab 类型化配置与约束 | 02 · 第一次跑通：训练小模型生成一句话 |
| `core/hardware.py` | 640 | 硬件探测与运行时自适应模块 | 43 · 训练内核：一次参数更新的七步 |
| `core/output.py` | 35 | 控制台输出兼容工具 | 40 · 架构与分层：先定依赖再定目录 |

## llm_lab（入口与工具）

| 模块 | 行数 | 职责 | 教程章节 |
|---|---:|---|---|
| `llm_lab/__init__.py` | 19 | MiniLLM-Lab 工程实现层 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/api/__init__.py` | 6 | HTTP 服务公开接口 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/api/app.py` | 241 | 受控并发的 OpenAI Chat Completions 子集 | 26 · 推理与部署（Inference）：训练好的模型怎样服务 |
| `llm_lab/api/schemas.py` | 57 | Chat Completions 子集的数据模型 | 46 · 推理服务（Inference Service）：把模型封装成接口 |
| `llm_lab/api/server.py` | 163 | 兼容旧命令的安全推理服务入口 | 26 · 推理与部署（Inference）：训练好的模型怎样服务 |
| `llm_lab/api/ui.py` | 1693 | 推理服务内置的轻量聊天 WebUI（单文件，无外部依赖） | 46 · 推理服务（Inference Service）：把模型封装成接口 |
| `llm_lab/cli.py` | 451 | MiniLLM-Lab 的统一命令行入口 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `llm_lab/config/__init__.py` | 34 | 类型化配置公开接口（兼容层） | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/__init__.py` | 1 | MiniLLM-Lab 本地训练控制台 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/alerts/__init__.py` | 5 | 告警记录与服务 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/alerts/rules.py` | 17 | 无副作用的确定性告警规则 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/alerts/service.py` | 109 | 去重、可恢复的本地告警存储 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/__init__.py` | 1 | 控制台 REST 与 WebSocket API | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/api/alerts.py` | 15 | 告警查询与确认接口 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/artifacts.py` | 67 | 受限产物查询和文本预览 API | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/checkpoints.py` | 128 | checkpoint 索引、隔离校验和可恢复删除 API | 44 · 检查点（Checkpoint）：断电能接着训练 |
| `llm_lab/console/api/configs.py` | 135 | 类型化实验配置的只读、校验与解析 API | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/data.py` | 40 | 预处理数据 manifest 的安全只读索引 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/services.py` | 61 | 受监督本地推理服务视图与停止 API | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/system.py` | 76 | 控制台系统端点 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/tasks.py` | 170 | 任务 REST API | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/api/websocket.py` | 50 | 可按 cursor 重放的控制台事件流 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/app.py` | 143 | MiniLLM-Lab 本地训练控制台 FastAPI 应用 | 26 · 推理与部署（Inference）：训练好的模型怎样服务 |
| `llm_lab/console/artifacts/__init__.py` | 5 | 文件系统产物的安全索引 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/artifacts/indexer.py` | 199 | 只读取文件元数据和字节指纹的产物索引器 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/domain/__init__.py` | 19 | 控制台领域模型 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/domain/events.py` | 42 | 控制台事件协议 | 43 · 训练内核：一次参数更新的七步 |
| `llm_lab/console/domain/models.py` | 158 | 任务规格与公共枚举 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/domain/state_machine.py` | 67 | 显式任务状态机 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/security.py` | 80 | 仅本机控制台的会话与路径安全边界 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/static_assets.py` | 34 | 生产前端静态资源与 SPA 回退 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/store/__init__.py` | 6 | 控制台 SQLite 持久化 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/store/database.py` | 74 | SQLite 连接和迁移 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/store/repositories.py` | 314 | 控制台任务与事件仓储 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/store/schema.py` | 119 | 控制台数据库迁移 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/store/telemetry.py` | 125 | 十秒对齐遥测汇总和有界查询 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/supervisor/__init__.py` | 1 | 受管进程与本机资源仲裁 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/supervisor/processes.py` | 291 | 隔离 worker 进程监督 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/supervisor/reconcile.py` | 124 | 控制平面重启后的证据优先任务对账 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/supervisor/resources.py` | 138 | 本机任务资源租约 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/supervisor/scheduler.py` | 329 | 本机任务派发与 worker 结果归集 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/telemetry/__init__.py` | 5 | 有界、能力感知的本机遥测 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/telemetry/gpu.py` | 100 | 惰性加载、能力降级的可选 NVML 遥测 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/telemetry/host.py` | 56 | 不依赖第三方库的跨平台主机遥测 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/telemetry/models.py` | 18 | 遥测数据结构：GPU/主机采样与事件负载 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/telemetry/service.py` | 55 | 训练独立的容错遥测循环 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/__init__.py` | 1 | 隔离任务 worker | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/console/workers/benchmark.py` | 49 | 复用 CLI 基准装配流程的任务适配器 | 45 · 评估与指标（Metrics）：先统一口径再看结论 |
| `llm_lab/console/workers/checkpoint_validate.py` | 29 | 在隔离子进程中读取 checkpoint 元数据 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/control.py` | 95 | 控制平面与 worker 之间的原子控制文件 | 44 · 检查点（Checkpoint）：断电能接着训练 |
| `llm_lab/console/workers/evaluate.py` | 34 | 复用 CLI 评估装配流程的任务适配器 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/event_io.py` | 91 | worker 事件的 JSONL 读写 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/generate.py` | 72 | 可取消、可释放资源的流式生成任务适配器 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/paths.py` | 30 | 将控制面路径别名解析到项目允许根目录 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/results.py` | 17 | 模型任务 worker 的稳定结果格式 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/runner.py` | 208 | 类型化任务的隔离 worker 入口 | 22 · 预训练（Pretraining）：先让模型学会预测下一词 |
| `llm_lab/console/workers/serve.py` | 75 | 受监督推理服务 worker | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/console/workers/train.py` | 124 | 训练任务到统一训练核心的轻量适配器 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/data/__init__.py` | 32 | 数据清单与 Dataset；重型 Torch Dataset 按需加载 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/data/batching.py` | 130 | 确定性、可恢复的局部长度分桶 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/convert.py` | 402 | 把常见 JSONL / JSON / Parquet 数据转换成 MiniLLM-Lab 的训练格式 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/convert_records.py` | 382 | 转换器的记录规范化层：字段映射、角色归一与阶段格式校验 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/datasets.py` | 276 | 基于 memmap 的训练数据集 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/downloader.py` | 338 | 内置公开训练语料的双来源测速下载器 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/manifest.py` | 93 | 版本化预处理数据清单 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/prepare.py` | 377 | 数据预处理模块 | 19 · 分词器与字节对编码（BPE）：文字怎样切分 |
| `llm_lab/data/prepare_helpers.py` | 301 | 数据预处理的纯逻辑层：样本解析、确定性切分与 token 落盘缓冲 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/prepare_stages.py` | 501 | 三阶段预处理的实现体：pretrain / SFT / DPO 的 tokenize 与落盘 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/data/synthetic.py` | 110 | 生成极小规模的合成语料，让完整三阶段流程能在几分钟内跑通 | 42 · 数据管线（Data Pipeline）：从文本到训练批次 |
| `llm_lab/evaluation/__init__.py` | 15 | 统一评估接口 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/evaluation/benchmark.py` | 116 | 可重复、可解释的资源基准 | 45 · 评估与指标（Metrics）：先统一口径再看结论 |
| `llm_lab/evaluation/evaluator.py` | 169 | 按训练阶段聚合指标并生成可复现报告 | 45 · 评估与指标（Metrics）：先统一口径再看结论 |
| `llm_lab/evaluation/metrics.py` | 46 | 评估指标的数值安全实现 | 45 · 评估与指标（Metrics）：先统一口径再看结论 |
| `llm_lab/hashing.py` | 25 | 文件指纹工具 | — |
| `llm_lab/inference/__init__.py` | 18 | 统一推理接口 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/inference/context.py` | 54 | 对话上下文预算管理 | 46 · 推理服务（Inference Service）：把模型封装成接口 |
| `llm_lab/inference/generation.py` | 253 | 统一文本生成引擎 | 26 · 推理与部署（Inference）：训练好的模型怎样服务 |
| `llm_lab/model/__init__.py` | 6 | 模型定义：Transformer 架构与配套 tokenizer 资源 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/model/architecture.py` | 713 | 教学版 Transformer 模型架构 | 18 · Transformer 架构：注意力怎样组成语言模型 |
| `llm_lab/readiness/__init__.py` | 21 | 跨平台环境诊断与训练就绪检查 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/readiness/checks.py` | 171 | 无副作用的训练就绪检查 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `llm_lab/readiness/doctor.py` | 143 | 可打包的环境诊断入口 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `llm_lab/readiness/models.py` | 49 | 训练就绪报告的数据模型 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/readiness/ready.py` | 125 | 按训练阶段聚合正式训练就绪报告 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `llm_lab/readiness/render.py` | 69 | 就绪报告的稳定输出 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `llm_lab/runtime/__init__.py` | 5 | 运行时资源策略 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/runtime/profiles.py` | 104 | 确定性的低资源运行档位 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `llm_lab/training/__init__.py` | 52 | 统一训练核心公开接口 | 40 · 架构与分层：先定依赖再定目录 |
| `llm_lab/training/artifacts.py` | 123 | 唯一、原子、可复现的运行产物目录 | 47 · 控制面（Control Plane）：管理状态、准入与对账 |
| `llm_lab/training/checkpoints.py` | 210 | 版本化、原子、可精确恢复的 checkpoint | 44 · 检查点（Checkpoint）：断电能接着训练 |
| `llm_lab/training/control.py` | 62 | 训练更新边界上的外部控制协议 | 44 · 检查点（Checkpoint）：断电能接着训练 |
| `llm_lab/training/engine.py` | 783 | 训练工具模块（公共） | 22 · 预训练（Pretraining）：先让模型学会预测下一词 |
| `llm_lab/training/events.py` | 14 | 训练事件 | 43 · 训练内核：一次参数更新的七步 |
| `llm_lab/training/reference_cache.py` | 193 | 冻结 DPO 参考模型的磁盘 log-prob 缓存 | 25 · 偏好对齐（Alignment）：让回答符合人类偏好 |
| `llm_lab/training/runner.py` | 326 | 三阶段训练的统一装配入口 | 22 · 预训练（Pretraining）：先让模型学会预测下一词 |
| `llm_lab/training/state.py` | 18 | 可序列化训练状态 | 44 · 检查点（Checkpoint）：断电能接着训练 |
| `llm_lab/training/strategies.py` | 155 | Pretrain、SFT 与 DPO 的无状态训练策略 | 22 · 预训练（Pretraining）：先让模型学会预测下一词 |
| `llm_lab/training/trainer.py` | 466 | 统一、可恢复的单机训练状态机 | 40 · 架构与分层：先定依赖再定目录 |

## pipeline（脚本入口）

| 模块 | 行数 | 职责 | 教程章节 |
|---|---:|---|---|
| `pipeline/__init__.py` | 15 | pipeline：训练入口脚本层 | 40 · 架构与分层：先定依赖再定目录 |
| `pipeline/train/__init__.py` | 5 | 训练入口脚本：pretrain / SFT / DPO | 40 · 架构与分层：先定依赖再定目录 |
| `pipeline/train/_entry.py` | 37 | 训练脚本层的公共入口 | 40 · 架构与分层：先定依赖再定目录 |
| `pipeline/train/dpo.py` | 14 | DPO 脚本入口；实现位于统一训练核心 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `pipeline/train/pretrain.py` | 14 | 预训练脚本入口；实现位于统一训练核心 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |
| `pipeline/train/sft.py` | 14 | SFT 脚本入口；实现位于统一训练核心 | 41 · 最小可运行（Minimum Runnable）：先跑通骨架 |

