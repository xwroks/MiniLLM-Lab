# MiniLLM-Lab 教程 v2

> 🌐 语言 / Language: **简体中文** · [English](README.en.md)

v2 是当前维护的教程版：**单一内容源生成 HTML、Markdown、练习索引与速查页面**。兼容性见 [`COMPATIBILITY.md`](COMPATIBILITY.md)。
v2 与共享代码（`labs/`、`experiments/`、`pipeline/`）同仓演进；教程版号（`VERSION`）与代码版号（`pyproject.toml`）相互独立。

## 当前状态

| 项目 | 状态 |
|---|---|
| 内容源 | `content/`，49 个章节源（01–49，其中 49 为基础卷） |
| HTML 生成 | `site/`，含首页、章节页、练习索引、速查手册、目标-练习矩阵、学习关卡与搜索 |
| 章节正文 | 主线章节为 Markdown；基础卷为 HTML 片段 + Markdown。代码块用围栏，图表/折叠答案保留受控 HTML 片段 |
| 章节元数据 | 49 章均有 level/duration/archetype/prereq/objectives/commands |
| 知识卡 | 49 章共 150 张（每章 3 张，基础卷 6 张），每张固定 7 行 |
| 术语卡 | 49 章共 245 张（每章 5 张），只用术语表/补充表规范词 |
| 案例代码 | 沿用仓库 `labs/`、`experiments/`，章节 front matter 记录引用 |
| 练习 | 每章源文件内保留「练习 + 折叠答案」；至少 3 题，ch8/ch25/ch26/ch32 为 4 题 |
| 搜索 | `site/search.html` + `site/search-index.js`，索引独立成脚本（`file://` 打开也能用） |
| 速查手册 | `site/reference.html`：术语表 / 公式速查 / 命令速查 / 排错索引 |
| 目标-练习矩阵 | `site/matrix.html`：按每章 `objective_exercises` 人工审定映射展示目标与练习的对应关系 |
| 学习关卡 | `site/checkpoints.html`：六道复习关，含自测题、任务、过关标准与本机得分面板 |
| 选修专题 | `site/advanced.html`：六个前沿方向 + 3 个 CPU toy 模拟实验（非生产） |
| 阅读进度 | 浏览器 localStorage；侧栏显示已读 ✓ |

站点同时生成中文 `site/` 与英文 `site/en/` 两个版本：英文章节内容源为 `content-en/`，英文速查、关卡与选修为同目录的 `reference.en.md`、`checkpoints.en.md`、`advanced.en.md`，与中文共用同一构建脚本与语言切换。

## 生成

```bat
uv run python scripts\export_chart_data.py
uv run python docs\v2\build.py
```

`export_chart_data.py` 先从 lab 的真实输出复算图表数据快照，`build.py` 再生成全部页面。

生成：

```text
docs/v2/site/index.html        教程首页
docs/v2/site/ch0.html ...      分章 HTML（01–48 主线）
docs/v2/site/basics.html       基础卷
docs/v2/site/exercises.html    章节练习索引
docs/v2/site/reference.html    速查手册（术语、公式、命令、排错）
docs/v2/site/matrix.html       目标-练习矩阵
docs/v2/site/checkpoints.html  学习关卡（六道复习关）
docs/v2/site/advanced.html     选修专题（六个方向 + 3 个 CPU toy）
docs/v2/site/search.html       搜索页
docs/v2/site/search-index.js   搜索索引（独立脚本，file:// 可用）
docs/v2/site/{assets,demos,diagrams}/   站点自带素材（构建时复制）
docs/index.html                跳转页（由构建生成）
```

站点入口：[`site/index.html`](site/index.html)。

`docs/v2/site/` 是**自包含**的：图片、交互演示与样式都在目录内，
可以整个拷走或直接部署到任意静态服务器，不需要 `docs/` 的其余部分。
全站支持白天 / 夜晚双主题：侧栏按钮切换并写入 `localStorage`，无存储时跟随
`prefers-color-scheme`；图表、内联 SVG、交互演示与动画会同步换色。

## 模块地图

每个代码模块的职责与对应章节见 [MODULE_MAP.md](MODULE_MAP.md)（由 scripts/generate_module_map.py 生成）。

## 内容源格式

```markdown
---
id: ch2
order: 2
number: "02"
section: 数学基础
title: 向量与相似度
subtitle: 计算机怎么表示「相似」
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

`id / order / number / section / title / subtitle / level / duration / archetype / prereq`
必须存在；`order` 是连续整数，决定侧栏和前后章顺序；
`number` 只用于显示，V2 统一为两位纯数字（`'01'`–`'49'`），不再使用字母后缀。
主标题控制在 16 个字符以内，采用完整命名，不使用 `——` 或问号；副标题控制在 28 个字符以内。
`id` 是稳定标识，发布后不要改名——链接、锚点、搜索与练习索引都依赖它；
显示序号重排时只改 `order` / `number`，不改 `id`。

正文中的 `id="exercises-*"` 会被自动收进练习索引；`labs` / `experiments`
列出本章引用的可运行案例，构建测试会检查文件是否存在。
`commands` 是本章的 canonical 命令集，正文可以展示参数变体；二者不要求逐条相同，
但每条都必须能由 `scripts/audit/check_commands.py` 解析到真实脚本或子命令。
源文件、显示章号与 lab 教学顺序的对应关系见
[`CHAPTER_LAB_MAP.md`](CHAPTER_LAB_MAP.md)（由 `scripts/generate_lab_route.py` 生成）。

## 内容质量

质量标准与当前状态见 [`QUALITY.md`](QUALITY.md)；零基础写法与四条闸门见 [`LEARNING.md`](LEARNING.md)；三条学习路径见 [`PATHWAYS.md`](PATHWAYS.md)；术语速查见 [`GLOSSARY.md`](GLOSSARY.md)。本轮零基础重构方案与 49 章审计表见 [`plans/`](plans/)。

全 48 个非基础卷章节已通过自动化门槛：Markdown 正文、净字符 ≥ 1,200（实际最低 2,414；主线 30 章与实战 8 章 ≥ 1,800）、
3 条目标、可运行命令、
3 题不重复练习，且每章最后一道练习都是可运行、可观察的任务，并配有专属的
常见错误、自检与总结。门槛由 `tests/test_v2_quality.py` 执行，包含跨章重复
题目检测和练习类型校验。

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

它依次执行：

1. `uv run python scripts\worktree_snapshot.py snapshot` —— 记录工作区状态；
2. `uv run ruff check .` —— 静态检查；
3. `uv run ruff format --check .` —— 格式检查；
4. `uv run pytest -q` —— 全量测试；随后跑
   `node --test "docs/v2/charts/tests/*.test.mjs"` —— 图表运行时单测
   （本机没有 Node 或 Node < 22 时会明确提示跳过）；
5. `uv run python scripts\audit\check_links.py` —— 链接与锚点审计；
6. `uv run python scripts\audit\check_commands.py` —— 文档命令审计；
   同一步还跑 `scripts\audit\check_names.py`（品牌口径）与
   `scripts\audit\check_figures.py`（图表与演示审计：图是否存在、`alt` 是否非空、
   `figure` 是否有图注、SVG 是否有动画与 `prefers-reduced-motion` 降级、
   是否有无障碍名、站点副本是否与源一致、demo 是否可键盘操作、
   关键帧是否误用了 `opacity` / `transform` 这类会干扰阅读的动画、
   是否存在除「连接线虚线流动」以外的无限循环动画、内部引用是否断链、
   是否用了旧配色，以及版面规则（字号 / 箭头长度 / 框尺寸 / 间距 / 压盖 / 越界））；
   第 9 步的 `scripts\audit\check_diagram_fonts.py --check` 按
   `scripts\audit\diagram_font_baseline.json` 逐图核对 172 张 SVG 图表的字号
   均已基线 +2px、公式最低字号与图框指纹不变，并核对 Three.js 覆盖层字号；
7. `uv run python docs\v2\sync_history.py --check` —— 只读校验 HISTORY 锚点
   是否与 `git tag`、`history_notes.yaml` 一致（不再在门禁里自动改写）；
8. `uv run python scripts\generate_exercises.py` —— 从 lab 的 `TASK`/`EXPECT`
   重新生成练习表；同一步还跑 `scripts\generate_module_map.py` 刷新模块地图；
9. `uv run python scripts\export_chart_data.py` —— 从 lab 复算图表数据快照；
   随后 `uv run python docs\v2\build.py` —— 重建 V2 站点；
10. `uv run python docs\build\build.py` —— 重建工程课站点；
11. `uv run pytest -q tests\test_v2_tutorial.py` —— 校验已提交站点与内容源一致；
12. `uv run python scripts\worktree_snapshot.py verify` —— 确认整轮检查没有把
    仓库改脏（测试若异常中断留下半截文件，这里会立刻报出来；HISTORY 也不再例外）。

三个审计脚本既可独立运行，也被 `tests/test_repo_audit.py` 接入 pytest，
因此 `uv run pytest` 本身就能守住链接、命令口径与图表呈现质量。
`.github/workflows/ci.yml` 在 Windows、Linux 与 macOS（Apple Silicon）上跑同一套 Python/文档/图表检查；
macOS 例外：图表数据快照的逐字节新鲜度由 Windows/Linux 门禁保证，macOS 只验证构建与结构
（arm64 与 x86 的 float32 结果可能相差最后几个 ULP）。
Console 的 `npm` 测试与构建不在本地门禁内，由 `scripts/release.py` 或 CI 的 console job（Linux 与 macOS）覆盖。

### 只跑受影响的检查

改一行文案不必等 5 分钟的全量测试：

```bat
uv run python scripts\check_changed.py
```

它按 `git diff` 判断改动范围：**只有当改动全是 `.md` 文档时**才走文档局部
测试（链接审计、命令审计、文档口径守卫、站点重建校验），其余情况一律回落到
全量。这样加速不会牺牲覆盖率——文档改动不可能影响 lab 的数值结论。

发布脚本也有对应的开关：`uv run python scripts\release.py patch --fast`。
只有当本次改动全是文档时，它才会跳过最慢的 lab 数值契约与可复现性测试；
只要沾到代码或配置，就照常跑全量。

### 并行执行

全量测试默认并行，worker 数由 `scripts/pytest_workers.py` 按 **CPU 与内存**
算出（24 核 / 31.5GB 的机器上是 16 个）。实测 292 秒 → 70 秒，用例一个不少。

```bat
set LLM_LAB_PYTEST_JOBS=serial   :: 退回串行
set LLM_LAB_PYTEST_JOBS=8        :: 指定 8 个 worker
```

**不要直接用 `-n auto`**：auto 等于逻辑核数，而每个 worker 都要加载一份
PyTorch（约 1.5GB 常驻）。24 个 worker 会把内存打满，表现为
`WinError 1455 页面文件太小` 和大面积假失败。

`tests/conftest.py` 把 BLAS 线程数固定成 1，理由是 lab 的可复现性契约依赖
"同样的输入得到同样的输出"：多线程 BLAS 的浮点累加顺序随调度变化，并行时
会让契约漂移。固定之后串行与并行结果完全一致，CI 与本地不会出现同一份代码
两种结论。实测固定后串行不升反降——这些用例的瓶颈是 `import torch` 的加载
开销，不是矩阵计算。

## 站点版本号

站点版本保存在 `docs/v2/VERSION`，格式 `X.Y.Z`；V2 的教程版号独立于共享代码版号。侧栏同时显示 **教程版** 与 **代码版**（来自 `pyproject.toml`）。

- **教程版**：V2 文档/站点版本，当前 `2.0.28`；改教程内容或 V2 站点时手工更新 `docs/v2/VERSION` 并重建。
- **代码版**：`pyproject.toml` / `llm_lab.__version__`，当前 `1.26.132`；由 `scripts/bump_code_version.py` 统一管理。
- **不要**用代码发布脚本改 `docs/v2/VERSION`；两者独立演进。

`HISTORY.md` 里的机械部分由 `docs/v2/sync_history.py` 从 git tag 与 `history_notes.yaml` 生成，记录的是共享代码版历史。

## 版本与分支

- **V2 主线**：教程内容在 `docs/v2/` 内演进；复用同一套 `labs/`、`experiments/`，章节编号与站点接口属于 V2。
- **兼容范围**：v2 的章节编号、练习锚点、搜索索引是公开接口，改动时同步更新 v2 测试。

## 生成物与源的一致性

`tests/test_v2_tutorial.py` 会：

- 构建到临时目录，检查 49 个章节页、首页、练习索引、速查手册、矩阵、关卡、选修专题和搜索；
- 检查每个源文件 front matter 的 id/order/number 唯一且有序；
- 检查所有 `labs` 路径存在；
- 检查生成页面链接、锚点、内联 SVG 和重复 id；
- 检查重复构建结果一致。
