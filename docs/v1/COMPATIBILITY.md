# V1 兼容性说明

> 🌐 语言 / Language: **简体中文** · [English](COMPATIBILITY.en.md)

- **教程版**：`1.0.35`（`docs/v1/VERSION`），49 章（显示序号 01–49），59 个站点构建条目（57 个 HTML + 搜索索引 + 跳转页）。
- **共享代码版**：`1.26.133`（`pyproject.toml` / `llm_lab.__version__`）。
- **站点**：中文教程 `docs/v1/site/`、英文教程 `docs/v1/site/en/`；工程课程 `docs/build/site/` 与 `docs/build/site/en/`。
- **语言切换**：教程站、工程课程站与控制台支持中英文随时切换；偏好写入浏览器 `localStorage["llm-lab.lang"]`（默认中文）；全部面向读者的文档提供同目录 `*.en.md` 英文版与文首切换链接，教程图集（`docs/diagrams/` / `docs/diagrams-en/`）、工程课图集与 favicon 均提供中英成对版本；CLI/lab/实验输出、自动生成的练习表/映射表、发布日志（CHANGELOG/HISTORY）与 LICENSE 原文仍保持中文或官方原文。
- **白天 / 夜晚主题**：教程站、工程课程站与控制台均支持白天 / 夜晚（浅色 / 深色）主题；教程站与工程课程站共用 `localStorage["minillm-theme"]` 与 `?theme=dark|light` 参数，页面、交互演示、图表运行时与外部 SVG 图表全部随主题切换，滚动条统一为 8px 深色轨道 + 主题色渐变圆角滑块。
- **内容边界**：V1 是当前教程主线，包含教程、选修模拟实验和 V1 专属页面；生产代码位于同一套 `llm_lab/`、`core/`、`pipeline/`、`labs/`，由教程与工程课共享。
- **未实现的生产能力**：DDP/FSDP/ZeRO、视觉编码器、RLVR/PPO 训练；V1 只提供阅读专题与 CPU 模拟实验。
- **验证命令**：
  - `uv run python docs/v1/build.py`
  - `uv run python -m pytest -q tests/test_v1_tutorial.py tests/test_v1_quality.py tests/test_v1_assets.py tests/test_v1_experiments.py`
- **版本规则**：V1 教程版号（`docs/v1/VERSION`）独立于共享代码版号（`pyproject.toml`）；代码版由 `scripts/bump_code_version.py` 管理，教程版按教程发布规则单独递增。

V1 的 `diagrams/` 等副本由 V1 资产一致性测试保证与共享源 `docs/diagrams/` 同步（学习地图除外）。
