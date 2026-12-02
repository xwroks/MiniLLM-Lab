# V2 兼容性说明

- **教程版**：`2.0.11`（`docs/v2/VERSION`），49 章（显示序号 00–48），58 个站点文件。
- **共享代码版**：`1.26.128`（`pyproject.toml` / `llm_lab.__version__`）。
- **站点**：`docs/v2/site/`，入口 `index.html`。
- **内容边界**：V2 是当前教程主线，包含教程、选修模拟实验和 V2 专属页面；生产代码位于同一套 `llm_lab/`、`core/`、`pipeline/`、`labs/`，由教程与工程课共享。
- **未实现的生产能力**：DDP/FSDP/ZeRO、视觉编码器、RLVR/PPO 训练；V2 只提供阅读专题与 CPU 模拟实验。
- **验证命令**：
  - `uv run python docs/v2/build.py`
  - `uv run python -m pytest -q tests/test_v2_tutorial.py tests/test_v2_quality.py tests/test_v2_assets.py tests/test_v2_experiments.py`
- **版本规则**：V2 教程版号（`docs/v2/VERSION`）独立于共享代码版号（`pyproject.toml`）；代码版由 `scripts/bump_code_version.py` 管理，教程版按教程发布规则单独递增。

V2 的 `diagrams/` 等副本由 V2 资产一致性测试保证与共享源 `docs/diagrams/` 同步（学习地图除外）。
