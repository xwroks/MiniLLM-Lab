# MiniLLM-Lab 教程 v1（主线版）

v1 是当前唯一维护的教程版本：**单一内容源生成 HTML、Markdown 和练习索引**。
后续版本都从这一版分支扩展，共享 `labs/`、`experiments/` 与
`pipeline/`；不再保留旧版教程目录。

## 当前状态

| 项目 | 状态 |
|---|---|
| 内容源 | `content/`，46 个章节源（00–43、12B、基础卷） |
| HTML 生成 | `site/`，含首页、章节页、练习索引、搜索 |
| 章节正文 | 全部 Markdown；代码块用围栏，图表/折叠答案保留受控 HTML 片段 |
| 章节元数据 | 46 章均有 level/duration/archetype/prereq/objectives/commands |
| 案例代码 | 沿用仓库 `labs/`、`experiments/`，章节 front matter 记录引用 |
| 练习 | 每章源文件内保留「练习 + 折叠答案」；均为 3 题 |
| 搜索 | `site/search.html`，索引内联在页面里（`file://` 打开也能用） |
| 阅读进度 | 浏览器 localStorage；侧栏显示已读 ✓ |

## 生成

```bat
uv run python scripts\export_chart_data.py
uv run python docs\v1\build.py
```

`export_chart_data.py` 先从 lab 的真实输出复算图表数据快照，`build.py` 再生成全部页面。

生成：

```text
docs/v1/site/index.html        教程首页
docs/v1/site/ch0.html ...      分章 HTML（00–43 + 12B）
docs/v1/site/basics.html       基础卷
docs/v1/site/exercises.html    章节练习索引
docs/v1/site/search.html       搜索（索引内联在页面里）
docs/v1/site/{assets,demos,diagrams}/   站点自带素材（构建时复制）
docs/index.html                跳转页（由构建生成）
```

站点入口：[`site/index.html`](site/index.html)。

`docs/v1/site/` 是**自包含**的：图片、交互演示与样式都在目录内，
可以整个拷走或直接部署到任意静态服务器，不需要 `docs/` 的其余部分。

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
必须存在；`order` 决定侧栏和前后章顺序（插章用小数，如 `12.5`），
`number` 只用于显示并须与 `order` 自洽（`12.5` → `12B`）。
主标题控制在 16 个字符以内，采用完整命名，不使用 `——` 或问号；副标题控制在 28 个字符以内。
`id` 是稳定标识，发布后不要改名——链接、锚点、搜索与练习索引都依赖它。

正文中的 `id="exercises-*"` 会被自动收进练习索引；`labs` / `experiments`
列出本章引用的可运行案例，构建测试会检查文件是否存在。

## 内容质量

质量标准与当前状态见 [`QUALITY.md`](QUALITY.md)。全 45 个非基础卷章节已通过自动化门槛：
Markdown 正文、净字符 ≥ 1,200（实际最低 1,507；主线 27 章与实战 8 章 ≥ 1,800）、
3 条目标、可运行命令、
3 题不重复练习，且每章最后一道练习都是可运行、可观察的任务，并配有专属的
常见错误、自检与总结。门槛由 `tests/test_v1_quality.py` 执行，包含跨章重复
题目检测和练习类型校验。

## 本地质量门禁

一条命令跑完全部检查（Windows 批处理，Linux 用等价命令）：

```bat
scripts\check.bat
```

它依次执行：

1. `uv run python scripts\worktree_snapshot.py snapshot` —— 记录工作区状态；
2. `uv run ruff check .` —— 静态检查；
3. `uv run ruff format --check .` —— 格式检查；
4. `uv run pytest -q` —— 全量测试；
5. `uv run python scripts\audit\check_links.py` —— 链接与锚点审计；
6. `uv run python scripts\audit\check_commands.py` —— 文档命令审计；
   同一步还跑 `scripts\audit\check_names.py`（品牌口径）与
   `scripts\audit\check_figures.py`（图表与演示审计：图是否存在、`alt` 是否非空、
   `figure` 是否有图注、SVG 是否有动画与 `prefers-reduced-motion` 降级、
   是否有无障碍名、站点副本是否与源一致、demo 是否可键盘操作、
   关键帧是否误用了 `opacity` / `transform` 这类会干扰阅读的动画、
   是否存在除「连接线虚线流动」以外的无限循环动画、内部引用是否断链、
   是否用了旧配色，以及版面规则（字号 / 箭头长度 / 框尺寸 / 间距 / 压盖 / 越界））；
7. `uv run python docs\v1\sync_history.py` —— 从 `git tag` 同步 HISTORY 锚点；
8. `uv run python scripts\generate_exercises.py` —— 从 lab 的 `TASK`/`EXPECT`
   重新生成练习表；同一步还跑 `scripts\generate_module_map.py` 刷新模块地图；
9. `uv run python scripts\export_chart_data.py` —— 从 lab 复算图表数据快照；
   随后 `uv run python docs\v1\build.py` —— 重建 v1 站点；
10. `uv run python docs\build\build.py` —— 重建工程课站点；
11. `uv run pytest -q tests\test_v1_tutorial.py` —— 校验已提交站点与内容源一致；
12. `uv run python scripts\worktree_snapshot.py verify` —— 确认整轮检查没有把
    仓库改脏（测试若异常中断留下半截文件，这里会立刻报出来）。

三个审计脚本既可独立运行，也被 `tests/test_repo_audit.py` 接入 pytest，
因此 `uv run pytest` 本身就能守住链接、命令口径与图表呈现质量。
`.github/workflows/ci.yml` 在 Windows 与 Linux 上跑同一套检查。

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

站点版本保存在 `VERSION`，格式 `X.Y.Z`，显示在侧栏与首页作者行下方。

- **X**：架构与内核级变化
- **Y**：模块级代码变化
- **Z**：功能级修改与 BUG 修复

**任何一次改动都要递增版本号，没有“小改不用升版本”的例外**：改内容源、模板、样式、
图示（SVG）、README、lab、脚本，哪怕是补一张图或改一句文案，都按同一套流程递增
（同一组相关修改只递增一次），然后重新生成站点并提交：

```bat
uv run python docs\v1\bump_version.py patch --note "一句话说明"   :: 功能级修改 / BUG 修复
uv run python docs\v1\build.py
```

`--note` 会把这句话同时登记到 `CHANGELOG.md` 当前小节的第一条和
`docs/v1/history_notes.yaml`，随后自动重算 `HISTORY.md` 的版本锚点表与当前状态；
详细描述再在 `CHANGELOG.md` 里补全。级别换成 `minor` / `major` 即可递增中位或主位。

也可以直接指定目标版本号：

```bat
uv run python docs\v1\bump_version.py --set 1.22.5
```

该脚本是版本号的**唯一写入入口**，会同时同步 `VERSION`、`pyproject.toml`、
`llm_lab.__version__`、`console/package.json`、`console/package-lock.json`
与 `uv.lock`，不会出现「站点改了、包版本没改」的漂移。

`HISTORY.md` 里的**机械部分**（顶部锚点链、版本锚点表、当前状态）由
`uv run python docs\v1\sync_history.py` 从 `git tag` 与 `history_notes.yaml` 生成，
不要手改；想单独核对是否最新可加 `--check`。阶段划分与逐提交明细仍是手写叙述。

`build.py` 会校验 `VERSION` 必须是 `X.Y.Z`；测试会检查所有页面显示的版本
与 `VERSION` 一致。完整的版本演进时间线见 [`HISTORY.md`](HISTORY.md)。

## 版本与分支

- **v1 是基线**：直接修改 `docs/v1/content/`，重新生成站点。
- **后续版本**：从 v1 新建独立目录或分支承接改动，复用同一套
  `labs/`、`experiments/` 和测试；不要原地重写 v1 的章节历史。
- **兼容范围**：章节编号、练习锚点、搜索索引属于 v1 的
  公开接口，改动时同步更新相关测试。

## 生成物与源的一致性

`tests/test_v1_tutorial.py` 会：

- 构建到临时目录，检查 46 个章节页、首页、练习索引和搜索；
- 检查每个源文件 front matter 的 id/order/number 唯一且有序；
- 检查所有 `labs` 路径存在；
- 检查生成页面链接、锚点、内联 SVG 和重复 id；
- 检查重复构建结果一致。
