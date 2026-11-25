<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# LLM-Lab 低资源工程化重构设计

## 1. 背景与定位

LLM-Lab 当前已经覆盖 Tokenizer、Transformer、Pretrain、SFT、DPO 和推理服务，适合作为教学型端到端项目。现有实现的主要问题集中在训练恢复、OOM 重试、梯度累积尾组、配置校验、服务兼容性和严格可复现性。

本次改造采用“工程优先的双层架构”：`labs/` 与 `experiments/` 保持直观、显式和易学习；工程核心提供稳定、低资源、可恢复、可评估的训练与推理能力。二者通过公开接口连接，不复制核心业务逻辑。

## 2. 目标

1. 在 CPU 上完成开发验证，在 4GB GPU 上运行 tiny 模型，在 6–8GB GPU 上完成默认微型三阶段训练。
2. Pretrain、SFT、DPO 使用统一训练状态机，同时保留各阶段独立的数据解析和损失策略。
3. 任意一次 OOM 或进程中断后，能够从最近完整参数更新点恢复，不重复已完成更新。
4. 训练、评估、CLI 和 API 共享模型、生成及配置语义。
5. 提供可测量的质量、速度、内存和恢复正确性指标。
6. 保留现有入口的兼容包装，允许渐进迁移。

## 3. 非目标

- 首轮不实现多机或多 GPU 分布式训练。
- 不引入 Web 管理界面、多用户系统或远程模型仓库。
- 不引入 Hydra、Ray、DeepSpeed 等重量级框架。
- 不把教学实验改写成高度抽象、难以阅读的工程代码。
- 不追求与完整 OpenAI 平台全部接口兼容，只实现文档明确声明的 Chat Completions 子集。

## 4. 总体架构

```text
labs / experiments
    教学实现与对比实验
            │ 仅调用公开接口
            ▼
llm_lab 核心包
    config / runtime / data / models
    training / evaluation / inference / api
            │
            ▼
CLI 与兼容入口
    doctor / prepare / train / evaluate / generate / serve
```

迁移采用三步策略：先修复当前正确性问题；再抽取稳定接口和统一训练核心；最后增强评估、CLI 与推理服务。任何阶段都必须保持已有核心测试通过。

## 5. 模块职责

建议形成以下核心包：

```text
llm_lab/
├── config/       类型化配置、预设合并、约束校验、配置指纹
├── runtime/      硬件探测、精度决策、资源计划、OOM 策略
├── data/         数据下载、校验、预处理、Dataset、批处理
├── models/       Transformer、模型配置、模型注册
├── training/     Trainer、阶段策略、状态、checkpoint
├── evaluation/   阶段指标、固定样本、资源指标
├── inference/    GenerationEngine、采样、上下文管理
└── api/          OpenAI 兼容数据模型、路由、流式输出
```

主要接口：

- `ExperimentConfig`：唯一配置入口；加载后立即完成类型、范围和跨字段约束校验。
- `ResourcePlanner`：根据配置和硬件生成不可变运行计划，不直接驱动训练。
- `StageStrategy`：定义阶段名称、batch 解析、前向和 loss 计算；实现 Pretrain、SFT、DPO 策略。
- `TrainerState`：记录 epoch、batch 位置、micro step、update step、最佳指标和 OOM 次数。
- `CheckpointManager`：负责原子保存、恢复、保留策略和兼容性验证。
- `Evaluator`：独立执行阶段指标和生成样本评估。
- `GenerationEngine`：CLI、训练观察样本和 API 共用的生成实现。

现有 `pipeline.*` 模块在迁移期间作为兼容包装器，调用新接口而不保留第二套训练实现。

## 6. 数据流

```text
user_config.yaml
      +
HardwareProfile ──> ResourcePlanner ──> RuntimePlan

Raw JSONL ──> 校验/Tokenize ──> Memmap + Manifest
                                  │
                                  ▼
                         Dataset / DataLoader
                                  │
                                  ▼
StageStrategy ──> Trainer ──> Evaluator ──> Checkpoint + Run Artifacts
                                  │
                                  ▼
                         GenerationEngine ──> CLI / API
```

每份预处理数据必须包含 manifest，记录数据格式版本、tokenizer 指纹、序列长度、有效样本数、跳过样本数和源文件标识。训练前验证 manifest 与当前配置兼容。

## 7. 低资源策略

### 7.1 资源模式

- `minimal`：CPU 或 4GB GPU；tiny 模型、短序列、小 micro batch、梯度检查点。
- `balanced`：6–8GB GPU；默认教学与实验模式，自动选择精度和累积步数。
- `throughput`：12GB 以上 GPU；增大 micro batch，显存充足时关闭重计算。

资源模式不得改变数据语义、损失定义或模型输出，只允许改变精度、micro batch、梯度累积、检查点和执行策略。

### 7.2 训练内存

- 优先 BF16，硬件不支持时使用 FP16，CPU 使用 FP32。
- 默认使用 SDPA 和原生 GQA；回退实现必须通过数值等价测试。
- 梯度累积尾组按实际 micro batch 数归一化，确保梯度尺度正确。
- 数据按需读取；在保持教学可读性的前提下加入长度分桶，减少 padding。
- DPO 支持参考模型顺序前向；可选缓存参考 log-prob，避免每个 epoch 重复计算。
- 所有自动调节结果写入运行记录，确保实验可解释。

## 8. 训练状态机与恢复

```text
初始化
  → 配置与数据校验
  → 新建或恢复 TrainerState
  → 资源校准
  → 训练更新
  → 定期评估
  → 原子保存
  → 完成
```

一次“完整更新点”定义为 optimizer step、scaler update 和 scheduler step 均成功完成。只有完整更新点才能推进 `update_step` 并写入可恢复 checkpoint。

Checkpoint 至少包含：

- 模型权重；
- optimizer、scheduler 和 GradScaler 状态；
- `TrainerState`；
- Python、NumPy、PyTorch CPU/CUDA 随机状态；
- 模型配置、训练配置和 tokenizer/data 指纹；
- 当前最佳指标和 checkpoint 格式版本。

保存采用同目录临时文件写入、完整性检查、原子替换。恢复时若模型维度、词表、数据格式或 checkpoint 版本不兼容，必须明确失败，不允许静默部分加载。

## 9. 错误处理

- 配置错误：启动前失败，输出字段路径、非法值和合法范围。
- 数据错误：输出文件及行号；按配置允许有限坏样本，超过阈值则终止。
- OOM：丢弃当前未提交梯度，恢复最近完整更新点，降低 micro batch，重算累积步数后继续；超过重试上限必须返回失败状态。
- NaN/Inf：跳过当前更新并记录诊断；连续超过阈值时保存故障 checkpoint 后终止。
- Checkpoint 错误：区分不存在、损坏、不兼容和权限错误。
- API 错误：使用标准 HTTP 状态码与统一 OpenAI 风格错误对象。
- 所有退出路径必须关闭日志和文件句柄，并写入运行最终状态 `completed`、`failed` 或 `interrupted`。

## 10. 评估与可观测性

阶段指标：

- Pretrain：loss、perplexity、tokens/s、峰值内存。
- SFT：assistant-only loss、固定提示生成样本、tokens/s。
- DPO：loss、chosen/rejected reward、reward margin、偏好准确率。
- 推理：首 token 延迟、生成 tokens/s、总延迟、峰值显存。
- 系统：恢复次数、OOM 降级次数、跳过样本比例和最终资源计划。

运行目录使用唯一 run ID，至少保存解析后的配置、环境信息、数据指纹、结构化指标、文本样本、checkpoint 索引和最终摘要。若目录位于 Git 仓库，附加 commit 信息；非 Git 环境明确记录为不可用。

## 11. CLI 与兼容入口

统一入口：

```text
LLM-Lab doctor
LLM-Lab prepare
LLM-Lab train pretrain
LLM-Lab train sft
LLM-Lab train dpo
LLM-Lab evaluate
LLM-Lab generate
LLM-Lab serve
```

现有 `python -m pipeline.data.prepare`、`pipeline.train.*` 和 `pipeline.serve.server` 在迁移期继续可用，并打印等价的新 CLI 命令。Windows 输出统一使用可安全降级的文本格式，不能依赖终端支持 emoji。

## 12. 推理服务

- 默认监听 `127.0.0.1`；监听外网地址必须显式指定。
- 实现 OpenAI Chat Completions 的基础请求、非流式响应、SSE 流式响应和统一错误对象。
- 响应包含稳定唯一 ID、`created`、`model`、`choices`、`usage` 和准确的 `finish_reason`。
- 校验消息角色、内容、temperature、top_p、max_tokens 和上下文总长度。
- 上下文超限采用文档化策略：保留 system 消息和最近对话，仍无法容纳时返回 400。
- EOS 与停止条件从 tokenizer/config 读取，不硬编码 token ID。
- 低资源默认并发为 1；通过有界队列和并发限制避免 GPU OOM。
- CLI、训练样本生成和 API 必须共用 `GenerationEngine`。

## 13. 测试策略

### 13.1 单元测试

覆盖配置约束、数据 manifest、阶段 loss、梯度累积尾组、采样边界、上下文截断、checkpoint 兼容性、原子保存及 OOM 状态转换。

### 13.2 数值测试

覆盖 KV Cache 与全量前向等价、梯度检查点与普通反向等价、checkpoint 恢复前后下一次更新等价、DPO 参考缓存与在线计算等价。

### 13.3 集成测试

使用极小模型和内存数据跑通：

```text
prepare → pretrain → resume → sft → dpo → evaluate → generate → API
```

CPU 集成测试必须进入默认测试套件；GPU 性能测试为可选套件。

### 13.4 资源测试

对 `minimal`、`balanced` 和 `throughput` 记录峰值内存、实际 micro batch、有效 batch 和 tokens/s。资源测试不设置与特定 GPU 型号绑定的硬编码性能门槛，只验证计划满足预算且没有改变训练语义。

## 14. 迁移阶段

### 阶段一：正确性基线

修复 OOM 重试错误成功、状态污染、日志泄漏、梯度累积尾组、Quickstart padding、checkpoint 排序、配置项未生效、Windows Unicode 和生成长度边界，并为每项建立回归测试。

### 阶段二：统一训练核心

引入类型化配置、`StageStrategy`、`TrainerState`、`CheckpointManager` 与统一 `Trainer`；将三个训练入口迁移为策略配置。

### 阶段三：评估与推理

增加阶段评估、统一 `GenerationEngine`、CLI、流式 API、输入校验和低资源并发控制。

### 阶段四：资源优化与文档

实现长度分桶、DPO 参考缓存、资源预设和可重复基准；更新 README、指南、FAQ 和迁移说明。

## 15. 验收标准

1. 当前核心测试全部通过，新增 CPU 微型端到端测试通过。
2. 模拟 OOM 后不会重复已提交更新，不会报告假成功，不泄漏日志句柄。
3. 任意累积尾组的梯度与「按批均值的等效大 batch」参考实现一致
   （token 归约下等价于各 micro-batch 有效 token 均值的平均）。
4. 中断恢复后的下一次参数更新与不中断训练在容差内一致。
5. Quickstart 不对 padding 计算 loss，并能在 CPU 上完成。
6. 默认配置可在 6–8GB GPU 上完成微型三阶段流程；4GB GPU 可运行 `minimal` tiny 流程。
7. API 对合法、非法、超长和流式请求均有自动化测试。
8. 现有模块命令在兼容期内继续工作。
9. 不增加完成目标所非必需的重量级运行依赖。

