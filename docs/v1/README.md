# MiniLLM-Lab 教程 v1

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

> **🚀 在线教程展示**：[https://minillm.playdemo.cn](https://minillm.playdemo.cn)

> **训练语料下载**：ModelScope [https://www.modelscope.cn/datasets/pengtao188/minillm-lab](https://www.modelscope.cn/datasets/pengtao188/minillm-lab) · Hugging Face [https://huggingface.co/datasets/pengtao188/minillm-lab](https://huggingface.co/datasets/pengtao188/minillm-lab)

V1 是当前维护的教程版：**单一内容源生成 HTML、Markdown、练习索引与速查页面**。V1 与共享代码（`labs/`、`experiments/`、`pipeline/`）同仓演进，教程版号（`VERSION`）与代码版号（`pyproject.toml`）相互独立。

## 当前状态

| 项目 | 状态 |
|---|---|
| 内容源 | `content/`，49 个章节源（01–49，其中 49 为基础卷） |
| HTML 生成 | `site/`，含首页、章节页、练习索引、速查手册、术语词典、目标-练习矩阵、学习关卡与搜索 |
| 章节正文 | 全部章节为 Markdown；图、交互演示与折叠答案保留受控 HTML 片段，代码统一用围栏代码块 |
| 章节元数据 | 49 章均有 level/duration/archetype/prereq/objectives/commands |
| 知识卡 | 49 章共 150 张（每章 3 张，基础卷 6 张），每张固定 7 行 |
| 术语卡 | 49 章共 245 张（每章 5 张），全部显式映射到 151 个双语术语词条并链接到术语词典 |
| 案例代码 | 沿用仓库 `labs/`、`experiments/`，章节 front matter 记录引用 |
| 练习 | 每章源文件内保留「练习 + 折叠答案」；至少 3 题（第 4 章 5 题；第 2、8、9、13、19、29、30、31、37、40、43、44、45 章各 4 题） |
| 搜索 | `site/search.html` + `site/search-index.js`，索引独立成脚本（`file://` 打开也能用） |
| 速查手册 | `site/reference.html`：术语词典入口 / 公式速查 / 命令速查 / 排错索引 |
| 术语词典 | `site/glossary.html` 与 `site/en/glossary.html`：151 个术语、8 大分组，支持搜索与级别筛选 |
| 目标-练习矩阵 | `site/matrix.html`：按每章 `objective_exercises` 人工审定映射展示目标与练习的对应关系 |
| 学习关卡 | `site/checkpoints.html`：六道复习关，含自测题、任务、过关标准与本机得分面板 |
| 选修专题 | `site/advanced.html`：六个前沿方向 + 3 个 CPU toy 模拟实验（非生产） |
| 阅读进度 | 浏览器 localStorage；侧栏显示已读 ✓ |

站点同时生成中文 `site/` 与英文 `site/en/`：英文章节内容源为 `content-en/`，英文速查、关卡与选修为同目录的 `reference.en.md`、`checkpoints.en.md`、`advanced.en.md`；两个版本共用同一构建脚本与语言切换。兼容性边界见 [`COMPATIBILITY.md`](COMPATIBILITY.md)。

## 生成

```bat
uv run python scripts\export_chart_data.py
uv run python docs\v1\build.py
```

`export_chart_data.py` 先从 lab 的真实输出复算图表数据快照，`build.py` 再生成全部页面。生成物：

```text
docs/v1/site/index.html        教程首页
docs/v1/site/ch0.html ...      分章 HTML（01–48 主线）
docs/v1/site/basics.html       基础卷
docs/v1/site/exercises.html    章节练习索引
docs/v1/site/reference.html    速查手册（术语、公式、命令、排错）
docs/v1/site/glossary.html     术语词典（151 个双语术语，搜索 + 级别筛选）
docs/v1/site/matrix.html       目标-练习矩阵
docs/v1/site/checkpoints.html  学习关卡（六道复习关）
docs/v1/site/advanced.html     选修专题（六个方向 + 3 个 CPU toy）
docs/v1/site/search.html       搜索页
docs/v1/site/search-index.js   搜索索引（独立脚本，file:// 可用）
docs/v1/site/{assets,demos,diagrams}/   站点自带素材（构建时复制）
docs/index.html                跳转页（由构建生成）
```

站点入口：[`site/index.html`](site/index.html)。`docs/v1/site/` 是**自包含**的，可以整个拷走或直接部署到任意静态服务器，不需要 `docs/` 的其余部分。全站支持白天 / 夜晚双主题：侧栏按钮切换并写入 `localStorage`，无存储时跟随 `prefers-color-scheme`；图表、内联 SVG、交互演示与动画会同步换色。

## 模块地图

每个代码模块的职责与对应章节见 [MODULE_MAP.md](MODULE_MAP.md)（由 scripts/generate_module_map.py 生成）。源文件、显示章号与 lab 教学顺序的对应关系见 [`CHAPTER_LAB_MAP.md`](CHAPTER_LAB_MAP.md)（由 `scripts/generate_lab_route.py` 生成）。

## 内容源格式

```markdown
---
id: ch2
order: 2
number: "02"
section: 数学基础
title: 向量（Vector）与相似度：怎样看有多像
nav_title: 向量与相似度
subtitle: 用向量、点积和余弦衡量两件事有多像
level: 入门
duration: 35
archetype: concept
prereq: [ch1]
objectives:
  - 用向量表示事物
  - 计算点积、余弦与欧氏距离
labs:
  - labs/01_vector.py
commands:
  - uv run python labs/01_vector.py
---

正文（图表和折叠答案可用受控 HTML；代码统一写围栏）
```

`id / order / number / section / title / nav_title / subtitle / level / duration / archetype / prereq`
必须存在；`order` 是连续整数，决定侧栏和前后章顺序；`number` 只用于显示，V1 统一为两位纯数字（`'01'`–`'49'`）。
主标题用于章节页和主页索引，控制在 36 个字符以内，中文优先，采用「中文主题（English）：一句话说明」的完整写法，避免单独名词和生硬比喻，不使用 `——` 或问号。
`nav_title` 只用于左侧章节列表，显示宽度不超过 24（双字节按 2、单字节按 1 计），保持单行不折行。
副标题控制在 28 个字符以内。
`id` 是稳定标识，发布后不要改名——链接、锚点、搜索与练习索引都依赖它；显示序号重排时只改 `order` / `number`。

正文中的 `id="exercises-*"` 会被自动收进练习索引；`labs` / `experiments` 列出本章引用的可运行案例，构建测试会检查文件是否存在。`commands` 是本章的 canonical 命令集，正文可以展示参数变体；每条命令都必须能由 `scripts/audit/check_commands.py` 解析到真实脚本或子命令。

## 内容质量

质量标准与当前状态见 [`QUALITY.md`](QUALITY.md)；零基础写法与四条闸门见 [`LEARNING.md`](LEARNING.md)；三条学习路径见 [`PATHWAYS.md`](PATHWAYS.md)；术语词典见 [`GLOSSARY.md`](GLOSSARY.md) 与站点 [`site/glossary.html`](site/glossary.html)。

全 48 个非基础卷章节均通过自动化门槛：Markdown 正文、净字符 ≥ 1,200（实际最低 2,909；主线 30 章与实战 8 章 ≥ 1,800）、3 条目标、可运行命令、至少 3 题不重复练习，且每章最后一道练习都是可运行、可观察的任务，并配有专属的常见错误、自检与总结。门槛由 `tests/test_v1_quality.py` 执行，包含跨章重复题目检测和练习类型校验。

## 本地质量门禁

一条命令跑完全部检查（三平台各自独立）：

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

它依次完成四组检查：

1. **静态检查与测试**：`ruff check .`、`ruff format --check .`、`pytest -q`，以及图表运行时单测 `node --test "docs/v1/charts/tests/*.test.mjs"` 与 `node --test "docs/v1/en/charts/tests/*.test.mjs"`（本机没有 Node 或 Node < 22 时明确提示跳过）。
2. **文档审计**：`scripts/audit/check_links.py`（链接与锚点）、`check_commands.py`（文档命令）、`check_names.py`（品牌口径）、`check_figures.py`（图表与演示）、`check_readability.py --check`（可读性基线）、`check_visual_coverage.py --check`（视觉覆盖基线）、`check_diagram_fonts.py --check`（按 `scripts/audit/diagram_font_baseline.json` 逐图核对字号基线 +2px、公式下限与图框指纹）、`check_formula_scaffolding.py`（公式脚手架）、`check_learning_cards.py`（知识卡与术语卡）、`check_terminology.py`（术语一致），以及 `docs/v1/sync_history.py --check`（只读校验 HISTORY 锚点与 `git tag`、`history_notes.yaml` 一致）。
3. **生成与重建**：`scripts/generate_exercises.py`、`scripts/generate_module_map.py`、`scripts/export_chart_data.py`，随后 `docs/v1/build.py` 重建 V1 站点、`docs/build/build.py` 重建工程课站点。
4. **复核**：`pytest -q tests/test_v1_tutorial.py` 校验已提交站点与内容源一致；`scripts/worktree_snapshot.py verify` 确认整轮检查没有把仓库改脏。

审计脚本既可按上面的命令单独运行，也被 `tests/test_repo_audit.py` 接入 pytest，因此 `pytest` 本身就能守住链接、命令口径与图表呈现质量。`.github/workflows/ci.yml` 在 Windows、Linux 与 macOS（Apple Silicon）上跑同一套检查；macOS 只验证构建与结构，图表数据快照的逐字节新鲜度由 Windows/Linux 门禁保证。Console 的 `npm` 测试与构建由 `scripts/release.py` 或 CI 的 console job 覆盖。

### 只跑受影响的检查

改一行文案不必等全量测试：

```bat
uv run python scripts\check_changed.py
```

它按 `git diff` 判断改动范围：**只有当改动全是 `.md` 文档时**才走文档局部测试（链接审计、命令审计、文档口径守卫、站点重建校验），其余情况一律回落到全量。发布脚本同样支持 `uv run python scripts\release.py patch --fast`：仅在改动全是文档时跳过最慢的 lab 数值契约与可复现性测试。

### 并行执行

全量测试默认并行，worker 数由 `scripts/pytest_workers.py` 按 **CPU 与内存** 计算。可用环境变量覆盖：

```bat
set LLM_LAB_PYTEST_JOBS=serial   :: 退回串行
set LLM_LAB_PYTEST_JOBS=8        :: 指定 8 个 worker
```

**不要直接用 `-n auto`**：auto 等于逻辑核数，而每个 worker 都要加载一份 PyTorch（约 1.5GB 常驻），核数多时会把内存打满，表现为 `WinError 1455 页面文件太小` 和大面积假失败。`tests/conftest.py` 把 BLAS 线程数固定成 1，保证串行与并行结果一致。

## 站点版本号

站点版本保存在 `docs/v1/VERSION`，格式 `X.Y.Z`；V1 的教程版号独立于共享代码版号。侧栏同时显示 **教程版** 与 **代码版**（来自 `pyproject.toml`）。

- **教程版**：V1 文档/站点版本，当前 `1.0.35`；改教程内容或 V1 站点时手工更新 `docs/v1/VERSION` 并重建。
- **代码版**：`pyproject.toml` / `llm_lab.__version__`，当前 `1.26.133`；由 `scripts/bump_code_version.py` 统一管理。
- **不要**用代码发布脚本改 `docs/v1/VERSION`；两者独立演进。

`HISTORY.md` 里的机械部分由 `docs/v1/sync_history.py` 从 git tag 与 `history_notes.yaml` 生成，记录的是共享代码版历史。

## 版本与分支

- **V1 主线**：教程内容在 `docs/v1/` 内演进；复用同一套 `labs/`、`experiments/`，章节编号与站点接口属于 V1。
- **兼容范围**：V1 的章节编号、练习锚点、搜索索引是公开接口，改动时同步更新 V1 测试。

## 生成物与源的一致性

`tests/test_v1_tutorial.py` 会：

- 构建到临时目录，检查 49 个章节页、首页、练习索引、速查手册、矩阵、关卡、选修专题和搜索；
- 检查每个源文件 front matter 的 id/order/number 唯一且有序；
- 检查所有 `labs` 路径存在；
- 检查生成页面链接、锚点、内联 SVG 和重复 id；
- 检查重复构建结果一致。