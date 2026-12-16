# MiniLLM-Lab 系统架构

> 🌐 语言 / Language: **简体中文** · [English](architecture.en.md)

## 设计目标

系统以“单机、单卡、低资源优先”为默认约束：同一套核心同时服务教学脚本、三阶段训练、评估、CLI 和 HTTP；优化均可关闭，资源不足时优先降低计算块、启用重算和缓存，而不是改变训练目标。

## 分层

```text
React/TypeScript Console ─ FastAPI Control Plane ─ SQLite/Event Index
                              │
                    ProcessSupervisor / Worker
                              │
CLI / 旧兼容脚本 / Chat Completions API
                 │
        GenerationEngine / Evaluator
                 │
 Trainer ─ StageStrategy ─ CheckpointManager
    │          │                 │
 RuntimePlan   DataManifest      RunArtifacts
    │          │
 HardwareProfile ─ MemmapDataset ─ LengthBucketBatchSampler
                         │
                  DPO Reference Cache
```

- `core.config_schema`：类型化配置、跨字段校验和规范化指纹（唯一定义处）。
- `core.hardware`：硬件探测、精度选择与实测校准，训练内核的基础设施。
- `llm_lab.config`：类型化配置的再导出层，保证既有 import 路径可用。
- `llm_lab.model`：Transformer 架构与 tokenizer 资源（全项目唯一的模型实现）。
- `llm_lab.runtime`：`minimal`、`balanced`、`throughput` 三档纯决策；优先级固定为用户显式值、档位默认、硬件自动值。
- `llm_lab.data`：版本化 manifest、memmap 数据集、实际长度和确定性分桶。
- `llm_lab.training`：训练内核、统一状态机、阶段策略、完整 checkpoint、OOM 计算块降级、DPO 参考缓存和运行产物。
- `llm_lab.evaluation`：按有效 token/样本加权的评估器和可重复资源基准。
- `llm_lab.inference`：上下文预算、KV cache 生成、真实逐 token 流式输出和 usage 语义。
- `llm_lab.api`：严格请求模型、单槽默认并发、SSE 清理和本地安全默认值。
- `pipeline.*`：训练入口脚本层，只做参数解析与调用，不再拥有第二套训练或推理语义。
- `llm_lab.console`：仅本机控制面、显式任务状态机、独立 worker、十秒遥测汇总、告警与重启证据对账；空闲控制面不导入 PyTorch。

包依赖方向固定为单向 `core ← llm_lab ← pipeline`，由 `tests/test_package_layers.py` 守护。

## 关键不变量

1. 配置、tokenizer、数据、阶段任一指纹不一致时，checkpoint 或 DPO 缓存拒绝复用。
2. checkpoint 在更新边界原子写入，包含模型、优化器、调度器、scaler、数据位置和全部 RNG 状态。
3. 长度分桶每个 epoch 对每个样本恰好访问一次；恢复使用同一 seed、epoch 和 batch index。
4. OOM 重试从最近恢复点开始，并逐级缩小物理计算块；逻辑 batch 与损失加权不变。
5. 上下文只按完整消息裁剪；必要消息仍超长时明确失败。
6. 服务的非流式和流式路径都受同一个 semaphore 约束；取消或异常必定关闭生成器并释放槽位。

## 低资源路径

| 档位 | 上下文建议上限 | 检查点偏好 | 校准 batch 上限 | 默认目标有效 batch |
|---|---:|---|---:|---:|
| minimal | 256 | 开 | 4 | 16 |
| balanced | 512 | 自动 | 32 | 32 |
| throughput | 1024 | 关 | 128 | 64 |

档位只提供缺省策略，不修改模型层数、隐藏维度或训练目标。`user_config.yaml` 中的非 `auto` 显式值始终优先。

> 说明：`上下文建议上限` 用于 `benchmark` 的上下文裁剪与档位建议；训练实际使用 `training.<stage>.seq_len`，档位不会静默改写它。`默认目标有效 batch` 只在没有显式配置时生效；`user_config.yaml` 写出的值会覆盖档位默认。DPO 的 `reference_mode=auto` 首次计算并保存 float32 log-prob，之后训练不再常驻参考模型。

## 兼容边界

`python -m pipeline.train.pretrain|sft|dpo` 仍可用，但新功能以 `python -m llm_lab.cli` 或安装后的 `MiniLLM-Lab` 为主。HTTP 只实现 Chat Completions 的文本子集，不包含认证、工具调用、图片、音频或多模型路由。

`llm_lab.config` 作为兼容层继续可用，但配置类型的唯一定义处是 `core.config_schema`；新代码请直接引用后者。
