# 从零构建 MiniLLM-Lab

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

> **🚀 在线教程展示**：[https://minillm.playdemo.cn](https://minillm.playdemo.cn)

> **训练语料下载**：ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

> 项目式课程：从需求开始，一步一步写出一个可运行、可测试、可发布的本地训练平台。
> 与 [`docs/v1`](../v1/README.md)（AI 教程）及 [术语词典](../v1/GLOSSARY.md) **配套但不合并**：
> AI 教程讲“大模型怎么训练出来”，这门课讲“训练平台怎么造出来”。V1 第 39–48 章负责设计判断，本课负责逐行实现。

## 课程定位

| 维度 | 这门课 | AI 教程（V1 第 39–48 章） |
|---|---|---|
| 目标 | 会设计并造出一个训练平台 | 理解 LLM 原理并跑通训练 |
| 前置 | Python + pytest + git 基础 | 无需深度学习基础 |
| 主线 | 需求 → 架构 → 增量 → 验收 | 概念 → 实验 → 真实实现 |
| 产出 | 一个能跑、能测、能发布的迷你系统 | 能训练、能推理 |

## 章节

| 步 | 标题 | 产出 |
|---|---|---|
| 01 | 需求与边界：决定做什么与不做什么 | 一页可校验的需求卡 |
| 02 | 架构与分层：先定依赖方向再定目录 | 单向依赖 + 分层检查 |
| 03 | 最小可运行：一条命令先跑通骨架 | 命令 + 配置 + 假训练 + 退出码 |
| 04 | 数据管线：从原始文本到训练批次 | JSONL → memmap + manifest + 分桶 |
| 05 | 训练内核：一次参数更新的七步 | 真梯度 + 梯度累积 + warmup/cosine |
| 06 | 检查点与恢复：断电后接着训练 | 五件套 + 原子写 + 指纹 |
| 07 | 模型评估：先统一指标口径再看结论 | token 加权 + perplexity + 偏好准确率 |
| 08 | 推理服务：把模型变成可调用接口 | 契约 + 422/429 + 健康检查 |
| 09 | 控制面：管理任务状态与准入 | 状态机 + 幂等 + 对准 + 事件游标 |
| 10 | 测试与发布：把能跑变成可交付 | 三层测试 + 退出码 + 版本/标签 |

十个步骤全部完成：每一步都有可运行示例、验收标准与练习。

## 怎么学

1. 读一章，跑一次对应的示例：
   ```bat
   uv run python docs\build\examples\step03_cli.py train --steps 5
   ```
2. 对照"验收标准"逐条打勾；
3. 做章末练习——它们会要求你改坏一处再观察，目的是让你看到边界。

## 生成站点

```bat
uv run python docs\build\build.py
```

同一个构建脚本同时生成中文站点 `docs/build/site/` 与英文站点 `docs/build/site/en/`，可直接打开 `site/index.html` 或 `site/en/index.html`。
英文课程内容源为 `docs/build/content-en/`，英文示例在 `docs/build/examples-en/`，英文图集为 `docs/diagrams-en/`（与中文共享图集 `docs/diagrams/` 成对，各 104 张）；中文课程页面、README 与示例保持中文。
这门课的站点由 `docs/build/build.py` 独立生成，不读取 `docs/v1` 的内容或模板。
中文与英文工程课站点均支持白天 / 夜晚主题切换（与 V1 教程站共用 `localStorage["minillm-theme"]` 偏好与 `?theme=dark|light` 参数），深色主题下外部 SVG 图表自动反色适配，滚动条统一为 8px 深色轨道 + 主题色渐变圆角滑块。

## 与仓库其它部分的关系

- 示例代码在 `docs/build/examples/`，**不**进入 `labs/`，因此不会影响 AI 教程的练习表与数值契约；
- 课程测试在 `tests/test_build_tutorial.py`，与 `docs/v1` 的测试相互独立；
- 版本号沿用共享代码版号（`pyproject.toml`），不单独维护。
