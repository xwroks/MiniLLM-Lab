<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录改名当时的方案与执行清单，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v2/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

# 项目改名方案：`llm-lab` → `MiniLLM-Lab`

- **日期**：2026-11-12
- **当前版本**：1.26.52
- **目标**：把项目的**可见品牌**从 `LLM-Lab` 统一改为 `MiniLLM-Lab`，同时把「不可见的技术标识符」改动面压到最小，保证改名当天 CI 全绿、用户零感知中断。

---

## 0. 决策摘要（先看这个）

| 类别 | 决策 | 理由 |
|---|---|---|
| 品牌显示串 `LLM-Lab` | ✅ **全部改** | 这是改名的核心目标 |
| 发行名 `[project].name` | ✅ **改** → `MiniLLM-Lab`（PyPI 归一化 `minillm-lab`） | 发行名是品牌的一部分；wheel 文件名随之变为 `minillm_lab-*.whl` |
| CLI 命令名 `LLM-Lab` | ✅ **改** → `MiniLLM-Lab`，**同时保留 `LLM-Lab` 为弃用别名** | 硬改会打断用户既有脚本；别名是零成本的兼容层 |
| Python 包名 `llm_lab` | ❌ **不改** | 381 处 import、111 个文件；且 `core` / `pipeline` 本身就不是品牌前缀化的，**现有架构已经是"品牌与模块名解耦"**，保持一致 |
| 环境变量 `LLM_LAB_*`（13 个前缀） | ❌ **不改** | `LLM_LAB_WORKER_MARKER` 参与 worker 存活判定；`LLM_LAB_UV` 指向本机缓存路径 |
| 浏览器存储键 `llm-lab.*`（6 个） | ❌ **不改** | 改名会清空用户的教程阅读进度、主题、事件游标；纯内部键，用户不可见 |
| Cookie `llm_lab_console` | ❌ **不改** | 改名会让已打开的控制台掉线 |
| JS 全局 `window.__llmLabJump` | ❌ **不改** | 功能性标识符，非品牌 |
| 历史档案 `docs/dev/**` | ❌ **不改** | 是带日期的设计记录，改写会破坏史料真实性 |

> **一句话**：改「看得见的名字」，不改「机器读的名字」。

---

## 1. 命名规范（唯一真源）

### 1.1 替换表

| 旧 | 新 | 作用域 |
|---|---|---|
| `LLM-Lab` | `MiniLLM-Lab` | 全部可见品牌串 |
| `llm-lab` | `minillm-lab` | 仅限：`pyproject.toml` keywords、`uv.lock` 的 `name =`、审计脚本允许列表 |
| `LLM Lab` | `MiniLLM Lab` | 若存在空格式变体 |
| `LLM-Lab v2` | `MiniLLM-Lab v2` | 教程站版本后缀保留 |
| `从零构建 LLM-Lab` | `从零构建 MiniLLM-Lab` | 工程课标题 |

### 1.2 禁止误伤（不改）

正则替换必须**带词边界**且排除以下形态：

```
llm_lab        # Python 包路径
LLM_LAB_*      # 环境变量
llm-lab.*      # localStorage / sessionStorage 键
llm_lab_console# cookie
__llmLab*      # JS 全局
llm-lab-scroll: / llm-lab-v2-progress / llm-lab-build-scroll:  # 站点滚动/进度键
```

**危险误伤案例**（必须人工确认）：
- `llm-lab` 若不带区分大小写地全局替换，会把 `llm_lab` 变成 `minillm-lab` → **Python import 全断**
- `LLM_LAB_` 若被替换成 `MINILLM_LAB_`，会同时破坏 `LLM_LAB_WORKER_MARKER` 的跨进程一致性判定

**因此：所有替换一律用「区分大小写 + 精确字面量」执行，禁止用 `-replace` 的默认正则模式。**

---

## 2. 陷阱清单（8 个「不会被品牌 grep 命中、但漏改就当天坏」的位置）

> 这 8 处是本方案的全部技术风险所在。**它们全部在「命令名 / 发行名 / 路径」维度，不在「品牌串」维度。**

| # | 文件:行 | 内容 | 漏改后果 |
|---|---|---|---|
| **T1** | `docs/v2/bump_version.py:132` | 正则 `r'(?ms)(^name = "llm-lab"\r?\nversion = )"'` | 下次 `bump_version.py` 会把旧名写回 `uv.lock` |
| **T2** | `scripts/audit/check_commands.py:21` | `re.compile(r"^\s*(?:\$ )?(uv run(?: --no-sync)? (?:python\|LLM-Lab)\b[^\n`]*)")` | CI 审计把全站 `uv run MiniLLM-Lab` 判为「未知命令」 |
| **T3** | `scripts/audit/check_commands.py:24` | `re.compile(r"uv run(?: --no-sync)? LLM-Lab\s+([a-z][\w-]*)")` | 同上，子命令提取失败 |
| **T4** | `scripts/windows/_common.bat:22` | `if not defined LLMLAB_EXE if exist "%PROJECT_ROOT%\.venv\Scripts\LLM-Lab.exe"` | Windows 一键脚本找不到 exe，全线失败 |
| **T5** | `.github/workflows/ci.yml:144` | `git diff --no-index --exit-code llm_lab/console/static console/dist` | 包名若改 → CI 路径不存在（**本方案不改包名，故此项不受影响，但改名后须复核**） |
| **T6** | `tests/test_docs_consistency.py:378` | `re.search(r'(?ms)^name = "llm-lab"\r?\nversion = "([^"]+)"', uv_lock)` | 发行名改后测试直接失败 |
| **T7** | `tests/test_release_contracts.py:36` | `rf'name = "llm-lab"\r?\nversion = "{re.escape(version)}"'` | 同上 |
| **T8** | `tests/scripts/test_prepare_full_run.py:52-68` + `tests/scripts/test_setup_scripts.py:62-64` | 断言字符串 `"run --no-sync LLM-Lab doctor"` 等 10 处 | 脚本改了就红 |

**配套的「成对字符串」**（改源码必须同步改测试，反之亦然）：

| 源码 | 测试 |
|---|---|
| `llm_lab/readiness/checks.py:91` `remediation="运行 LLM-Lab prepare 后重试"` | `tests/test_stage_data_checks.py:64` 精确 `==` 比较 |
| `llm_lab/console/app.py:104` `FastAPI(title="LLM-Lab Training Console")` | 无直接断言，但 API schema 文档会变 |
| `llm_lab/console/app.py:79` `FastAPI(title="LLM-Lab Chat Completions")` | 同上 |
| `llm_lab/api/server.py:142` `argparse(description="LLM-Lab OpenAI Server")` | — |

---

## 3. 影响面清单（实测，按「真源 / 生成物」分列）

### 3.1 真源（需要人工/脚本编辑）

| 区域 | 文件数 | 命中数 | 备注 |
|---|---:|---:|---|
| `docs/v2/content/` | 28 / 46 | 148 | 教程正文 |
| `docs/build/content/` | 1 | 6 | 工程课正文 |
| `docs/*.md` 根级指南 | ~9 | ~90 | guide / data-guide / faq / deployment / first-run-guide / architecture / training-console |
| `docs/v2/build.py` | 1 | 11 | **品牌注入点**（见 §4.1） |
| `docs/build/build.py` | 1 | ~4 | `COURSE_TITLE` 等 |
| `docs/diagrams/*.svg` + `docs/v2/assets/favicon.svg` + `docs/build/favicon.svg` | 4 | 4 | **SVG 文本节点，无位图** |
| `llm_lab/**`（含 docstring / FastAPI title / 错误提示） | 44 | 151 | 其中含 `llm_lab/console/static/` 构建产物 |
| `tests/**` | 86 | 389 | 含 import 语句（不改）与断言字符串（改） |
| `scripts/**` | 16 | 83 | 含 3 个陷阱点 |
| `console/src` + `console/e2e` | 6 | 10 | 品牌串 1 处 + 存储键（不改） |
| `core/` `pipeline/` `labs/` `experiments/` | 12 | 30 | 主要是 docstring 与分层说明 |
| 仓库根文件 | 9 | ~60 | README / LICENSE / CHANGELOG / pyproject / setup.bat / setup.sh / .gitignore / .gitattributes |

### 3.2 生成物（**禁止手改**，改完源必须重建）

| 生成物 | 生成器 | 命中 | CI 校验方式 |
|---|---|---:|---|
| `docs/v2/site/`（55 HTML + book.md + search.html） | `docs/v2/build.py` | 622 | `git diff --ignore-cr-at-eol --exit-code` |
| `docs/build/site/` | `docs/build/build.py` | 75 | 同上 |
| `docs/v2/MODULE_MAP.md` | `scripts/generate_module_map.py` | ~101 | 同上（文件头已标「禁手改」） |
| `docs/exercises.md` | `scripts/generate_exercises.py` | ~5 | 同上 |
| `docs/v2/HISTORY.md` | `docs/v2/sync_history.py` | — | 同上 |
| `llm_lab/console/static/`（21 文件，**已入库**） | `scripts/sync_console_static.py` | 8 | `git diff --no-index llm_lab/console/static console/dist` |
| `uv.lock` | `uv lock` | 1 | `bump_version.py --check` |

### 3.3 不改（历史档案 / 陈旧产物）

| 路径 | 命中 | 理由 |
|---|---:|---|
| `docs/dev/**`（plans 10 / specs 3 / progress 9 + README） | 187 | 带日期的设计记录，改写破坏史料真实性；README 已标注「学生用户无需阅读」 |
| `CHANGELOG.md` 历史条目 | ~13 | 历史版本号下记录的是当时的名字；**只改未发布段落** |
| `LLM_Lab.egg-info/` `build/lib/llm_lab/` `dist/*.whl` | ~300 | 陈旧构建产物，顺手清理即可 |

---

## 4. 变更清单（逐文件）

### 4.1 教程站生成器 `docs/v2/build.py`

| 行 | 现状 | 改为 |
|---|---|---|
| L1 | `"""LLM-Lab v2 tutorial generator.` | `"""MiniLLM-Lab v2 tutorial generator.` |
| L207 | `<strong>LLM-Lab 系统</strong>` | `<strong>MiniLLM-Lab 系统</strong>` |
| L245 | `<title>{...} · LLM-Lab v2</title>` | `<title>{...} · MiniLLM-Lab v2</title>` |
| L496 | `<div class="v2-kicker">LLM-Lab 系统 · ...` | `MiniLLM-Lab 系统 · ...` |
| L621 | `"# LLM-Lab v2 教程"` | `"# MiniLLM-Lab v2 教程"` |
| L650 / L662 | `<title>LLM-Lab 教程</title>` / `<h1>LLM-Lab 教程</h1>` | `MiniLLM-Lab 教程` |
| L664 | `从零构建 LLM-Lab` | `从零构建 MiniLLM-Lab` |
| L718 | `description="生成 LLM-Lab v2 教程"` | `生成 MiniLLM-Lab v2 教程` |

> L306 `llm-lab-scroll:`、L374 `llm-lab-v2-progress`、L272/L282 `window.__llmLab*` **不改**（见 §0）。

### 4.2 工程课生成器 `docs/build/build.py`

| 行 | 现状 | 改为 |
|---|---|---|
| L1 | `"""「从零构建 LLM-Lab」课程的独立站点生成器。` | `「从零构建 MiniLLM-Lab」...` |
| L36 | `COURSE_TITLE = "从零构建 LLM-Lab"` | `"从零构建 MiniLLM-Lab"` |

### 4.3 发行与入口 `pyproject.toml`

```toml
[project]
name = "MiniLLM-Lab"                                  # L2  （was "LLM-Lab"）
keywords = ["llm", "transformer", "education", "pytorch", "tutorial", "minillm-lab"]  # L10

[project.scripts]
MiniLLM-Lab = "llm_lab.cli:main"                       # L50 新增主入口
LLM-Lab = "llm_lab.cli:main_deprecated"               # L50 保留弃用别名（见 §5.2）
```

**不改**：L53 `packages.find.include`、L56/L58 `package-data`、L88 ruff `exclude`、L110 `known-first-party` —— 全部指向 Python 包 `llm_lab`，包名不变则无需改。

### 4.4 CLI 弃用垫片 `llm_lab/cli.py`

在 `main()` 前新增：

```python
def main_deprecated() -> int:
    """``LLM-Lab`` 命令的弃用入口：提示后转发到 ``MiniLLM-Lab``。"""
    print(
        "提示：命令已更名为 `MiniLLM-Lab`，`LLM-Lab` 将在下一个次版本移除。",
        file=sys.stderr,
    )
    return main()
```

（`sys` 若未导入需补；保持 `main()` 返回 int 以便 `[project.scripts]` 正确传递退出码。）

### 4.5 版本同步器 `docs/v2/bump_version.py`（陷阱 T1）

```python
# L132 前后
(r'(?ms)(^name = "minillm-lab"\r?\nversion = )"[^"]+"',)
```

同时 L49 `PACKAGE_INIT = PROJECT_ROOT / "llm_lab" / "__init__.py"` **不变**（包名不变）。

### 4.6 命令审计器 `scripts/audit/check_commands.py`（陷阱 T2 / T3）

```python
# L21
COMMAND_RE = re.compile(
    r"^\s*(?:\$ )?(uv run(?: --no-sync)? (?:python|LLM-Lab|MiniLLM-Lab)\b[^\n`]*)", re.M
)
# L24
CLI_RE = re.compile(r"uv run(?: --no-sync)? (?:LLM-Lab|MiniLLM-Lab)\s+([a-z][\w-]*)")
```

L77 的报错文案改为 `f"{rel}: unknown MiniLLM-Lab subcommand -> {token}"`。

### 4.7 Windows 脚本 `scripts/windows/_common.bat`（陷阱 T4）

```bat
rem 新名优先，旧名兜底（兼容未重建 venv 的用户）
if not defined LLMLAB_EXE if exist "%PROJECT_ROOT%\.venv\Scripts\MiniLLM-Lab.exe" set "LLMLAB_EXE=%PROJECT_ROOT%\.venv\Scripts\MiniLLM-Lab.exe"
if not defined LLMLAB_EXE if exist "%PROJECT_ROOT%\.venv\Scripts\LLM-Lab.exe" set "LLMLAB_EXE=%PROJECT_ROOT%\.venv\Scripts\LLM-Lab.exe"
```

其余 `scripts/windows/*.bat` 的 `%LLMLAB_EXE%` 调用**不变**（变量名是内部约定）。

### 4.8 脚本调用（`setup.bat` / `setup.sh` / `scripts/prepare_full_run.bat|.sh`）

`uv run --no-sync LLM-Lab ...` → `uv run --no-sync MiniLLM-Lab ...`（共 4+4+3+3+2 ≈ 16 处）。

### 4.9 文档源文件

- `docs/v2/content/*.md`（46 章，其中 28 章含品牌串）
- `docs/build/content/*.md`
- `docs/*.md`（根级指南 9 个）
- `README.md`（24 处，含 **20 处 `uv run LLM-Lab ...` 命令示例**）
- `LICENSE` L3 `Copyright (c) 2026 彭涛 (LLM-Lab)`
- `setup.bat` / `setup.sh` 的 `echo` 文案
- `.gitignore` L20 注释

### 4.10 SVG（4 个源文件）

| 文件 | 行 | 内容 |
|---|---|---|
| `docs/v2/assets/favicon.svg` | 1 | `aria-label="LLM-Lab"` → `aria-label="MiniLLM-Lab"` |
| `docs/build/favicon.svg` | 1 | 同上 |
| `docs/diagrams/learning-map.svg` | 72 | `<text>LLM-Lab设计与实现 · 34–43</text>` |
| `docs/diagrams/pretrain-pipeline.svg` | 55 | `<text>…\`LLM-Lab prepare\`…</text>` |

> 全仓 **0 个位图**（PNG/JPG/ICO/WEBP），图片侧改动面到此为止。

### 4.11 控制台

| 文件:行 | 内容 |
|---|---|
| `console/index.html:7` | `<title>LLM-Lab 训练控制台</title>` → `MiniLLM-Lab 训练控制台` |
| `console/package.json:2` | `"name": "LLM-Lab-console"` → `"MiniLLM-Lab-console"` |
| `console/package-lock.json:2,8` | 同上 |
| 前端品牌串 | `console/src/components/layout/AppShell.tsx:40` `<span className="brand">LLM-Lab</span>`（编译进 `index-*.js` 的 `className:brand`） |
| `llm_lab/console/app.py:104` | `FastAPI(title="LLM-Lab Training Console")` |
| `llm_lab/console/app.py:79` | `FastAPI(title="LLM-Lab Chat Completions")`（注意：这是 `llm_lab/api/app.py`） |
| `llm_lab/api/server.py:142` | `argparse(description="LLM-Lab OpenAI Server")` |
| `llm_lab/console/app.py:1`、`llm_lab/console/__init__.py:1` | docstring |

**不改**：`console/src/themeStore.ts:5`（`llm-lab.theme`）、`console/src/eventStream.ts:53,59` + `App.tsx:16,20`（`llm-lab.event-cursor`）、`console/src/api/http.ts:105,110`（`llm-lab.session-token`）、`llm_lab/console/app.py:121`（cookie `llm_lab_console`）。

### 4.12 Python 实现包 `llm_lab/**` 的可见串（151 处中的可见部分）

| 文件:行 | 内容 |
|---|---|
| `llm_lab/__init__.py:1` | docstring |
| `llm_lab/api/app.py:79` | `FastAPI(title="LLM-Lab Chat Completions")` |
| `llm_lab/api/server.py:128,142` | `"LLM-Lab"` / argparse description |
| `llm_lab/data/convert.py:1,669` | docstring + argparse description |
| `llm_lab/data/datasets.py:94,101,112,131` | 错误提示中的 `LLM-Lab prepare` |
| `llm_lab/data/prepare.py:1020` | `print("评估（LLM-Lab evaluate）...")` |
| `llm_lab/evaluation/evaluator.py:66` | 错误提示 |
| `llm_lab/readiness/checks.py:91` | `remediation="运行 LLM-Lab prepare 后重试"` ⚠️ 与 `tests/test_stage_data_checks.py:64` 成对 |
| `llm_lab/readiness/render.py:22` | `f"LLM-Lab readiness: ..."` |
| `llm_lab/training/runner.py:109` | 错误提示 |
| `llm_lab/console/app.py:1,104` | docstring + FastAPI title |

### 4.13 `core/` `pipeline/` `labs/` `experiments/`

| 文件 | 内容 |
|---|---|
| `core/__init__.py:2,14,16` | docstring `core <- llm_lab <- pipeline`、`LLM-Lab 的基础层` → 品牌串改，**分层拓扑 `llm_lab` 不改** |
| `pipeline/__init__.py` | 同类 docstring |
| `labs/14_transformer.py`、`labs/15_tokenizer.py` | 各 1 处品牌串 |
| `experiments/01..03` | 9 处品牌串 |

### 4.14 测试（只改断言字符串，不改 import）

| 文件 | 改动 |
|---|---|
| `tests/scripts/test_prepare_full_run.py:52-68` | 10 处 `"LLM-Lab doctor/ready/prepare/benchmark"` → `MiniLLM-Lab` |
| `tests/scripts/test_setup_scripts.py:62-64` | 3 处 → `MiniLLM-Lab` |
| `tests/test_docs_consistency.py:63,203` | `"LLM-Lab train --stage"` / `"LLM-Lab prepare --stages"` → `MiniLLM-Lab` |
| `tests/test_docs_consistency.py:378-379` | 正则 `^name = "llm-lab"` → `"minillm-lab"`；断言消息同步 |
| `tests/test_release_contracts.py:36,38` | 正则 + 消息 → `minillm-lab` |
| `tests/test_stage_data_checks.py:64` | `"运行 LLM-Lab prepare 后重试"` → `MiniLLM-Lab`（与 §4.12 成对） |
| 其余 80+ 测试文件 | `llm_lab` import **一律不动** |

### 4.15 CI 与 git 属性

| 文件 | 处理 |
|---|---|
| `.github/workflows/ci.yml:144` | `llm_lab/console/static` **不变**（包名未改）；**仅需复核** |
| `.gitattributes:5` | `llm_lab/console/static/** linguist-generated=true` **不变** |

---

## 5. 执行计划（4 个 PR，每步都可独立验证与回滚）

### PR-1 · 品牌显示名（低风险，不改变任何命令）

**改动**：`docs/v2/content/*.md`、`docs/build/content/*.md`、`docs/*.md` 根级、`README.md`、`LICENSE`、`setup.bat|.sh` 文案、`core/`/`pipeline/`/`labs/`/`experiments/` docstring、`llm_lab/**` 可见串（不含 FastAPI title）、4 个 SVG、`docs/v2/build.py`、`docs/build/build.py`、`console/index.html`、`console/package.json` + lock、`console/src` 品牌串、`tests/test_stage_data_checks.py:64`、`docs/dev` **不动**。

**执行**：
```powershell
# 精确字面量替换，区分大小写；排除 docs/dev 与生成物
$files = git ls-files -z | ForEach-Object { $_ } | Where-Object { $_ -notmatch '^(docs/dev/|docs/v2/site/|docs/build/site/|CHANGELOG\.md$)' }
foreach ($f in $files) {
  if ($f -match '\.(md|py|svg|html|txt)$') {
    $t = [IO.File]::ReadAllText($f)
    $n = $t.Replace('LLM-Lab','MiniLLM-Lab')
    if ($n -ne $t) { [IO.File]::WriteAllText($f, $n, (New-Object Text.UTF8Encoding($false))) }
  }
}
```
> 只替换 `LLM-Lab`（带连字符、大写 L），**不碰** `llm_lab` / `LLM_LAB_*` / `llm-lab.` / `llm_lab_console`。

**重建生成物**：
```powershell
.\.venv\Scripts\python.exe docs\v2\build.py
.\.venv\Scripts\python.exe docs\build\build.py
.\.venv\Scripts\python.exe scripts\generate_exercises.py
.\.venv\Scripts\python.exe scripts\generate_module_map.py
.\.venv\Scripts\python.exe docs\v2\sync_history.py
```

**验证**：
```powershell
.\.venv\Scripts\python.exe -m pytest -q -n 4
.\.venv\Scripts\ruff.exe check --no-cache .
.\.venv\Scripts\ruff.exe format --check --no-cache .
git diff --ignore-cr-at-eol --exit-code   # 生成物必须已提交
```

**通过标准**：686 passed / 23 skipped 不变；ruff 全绿；`git diff` 仅含预期改动。

**回滚**：`git reset --hard <base>`。

---

### PR-2 · 发行名 + CLI 名（含弃用别名）

**改动**：
1. `pyproject.toml`：`name` → `"MiniLLM-Lab"`；`keywords` 加 `minillm-lab`；`[project.scripts]` 增 `MiniLLM-Lab` + `LLM-Lab`（弃用别名）
2. `llm_lab/cli.py`：新增 `main_deprecated()`
3. `docs/v2/bump_version.py:132`：正则 → `"minillm-lab"`（陷阱 T1）
4. `scripts/audit/check_commands.py:21,24,77`：接受两个命令名（陷阱 T2/T3）
5. `scripts/windows/_common.bat:22`：新名优先 + 旧名兜底（陷阱 T4）
6. `setup.bat` / `setup.sh` / `scripts/prepare_full_run.bat|.sh`：`uv run --no-sync MiniLLM-Lab ...`
7. `README.md` + `docs/**/*.md`：20+ 处 `uv run LLM-Lab` → `uv run MiniLLM-Lab`
8. `tests/test_docs_consistency.py:378`、`tests/test_release_contracts.py:36`：正则 → `"minillm-lab"`
9. `tests/scripts/test_prepare_full_run.py`、`tests/scripts/test_setup_scripts.py`：断言 → `MiniLLM-Lab`
10. `uv.lock`：由 `uv lock` 重新生成（**不手改**）

**执行顺序（关键）**：
```
1. 改 pyproject.toml / cli.py / bump_version.py / check_commands.py / _common.bat
2. 改脚本与文档里的命令调用
3. 改测试断言
4. uv lock            ← 必须在前 3 步之后
5. bump_version.py --set 1.27.0   ← 验证 T1 正则已同步（应报「无变化」）
```

> **第 5 步是本 PR 的核心自检**：如果 `bump_version.py` 的正则没同步，它会把 `uv.lock` 的 name 改回 `minillm-lab`… 不，更糟——会**匹配失败**或**写回旧名**。执行后 `git diff uv.lock` 必须为空。

**版本号决策**：CLI 命令名与发行名均变更 = **breaking change**，建议 `bump_version.py major` → `2.0.0`；若想保守，走 `minor` → `1.27.0` 并在 `docs/v2/history_notes.yaml` 记录「命令改名 + 弃用别名保留至 1.x 末」。

**验证**：
```powershell
uv lock
.\.venv\Scripts\python.exe -m pytest -q -n 4
.\.venv\Scripts\python.exe scripts\audit\check_commands.py   # 必须 0 问题
.\.venv\Scripts\python.exe scripts\audit\check_links.py
.\.venv\Scripts\ruff.exe check --no-cache .
git diff --ignore-cr-at-eol --exit-code
```

**手工冒烟**：
```powershell
.\.venv\Scripts\MiniLLM-Lab.exe doctor       # 新名可用
.\.venv\Scripts\LLM-Lab.exe doctor           # 旧名可用 + stderr 有弃用提示
```

**回滚**：`git reset --hard <base>` + `uv lock`。

---

### PR-3 · 清理陈旧产物（可与 PR-2 合并）

**删除**（全部未入库或已忽略）：
```
LLM_Lab.egg-info/          # 旧元数据，含 26 处旧名
build/                      # 旧构建副本，含 18+15+10 处旧名
dist/                       # 含 llm_lab-1.22.29 / llm_lab-1.26.38 旧 wheel
.pytest_cache/  .pytest_tmp/  .ruff_cache/  __pycache__/
```

> 删完必须重跑一次 `build_console.bat` / `uv build --wheel` 确认能重建。

---

### PR-4 · 常驻治理：命名一致性门禁（**强烈建议**）

**新增** `scripts/audit/check_names.py`（与既有 `check_links.py` / `check_commands.py` 同构）：

```python
"""命名一致性审计：禁止旧品牌串残留在受控范围内。

允许列表（有意保留的技术标识符）：
  - llm_lab            Python 包路径
  - LLM_LAB_*          环境变量
  - llm-lab.*          浏览器存储键
  - llm_lab_console    cookie
  - __llmLab*          JS 全局
"""

FORBIDDEN = ("LLM-Lab", "LLM Lab")
ALLOWLIST = re.compile(r"llm_lab|LLM_LAB_[A-Z_]+|llm-lab\.[a-z-]+|llm_lab_console|__llmLab")
# 扫描范围：git ls-files，排除 docs/dev/、docs/v2/site/、docs/build/site/、CHANGELOG.md
# 命中即 exit(1)，输出 file:line
```

**接入**：`scripts/check.bat`（12 步门禁）与 `scripts/check.sh` 增加一步；`.github/workflows/ci.yml` 两个 py job 增加 `- python scripts/audit/check_names.py`。

**收益**：把本次发现的「36 章 vs 46 章」数字漂移与本次改名遗漏，**一次性纳入自动门禁**，避免下一轮重复踩坑。

> 注意：`ALLOWLIST` 必须精确。若未来决定改存储键，需同步更新此列表。

---

## 6. 执行顺序与依赖

```
PR-1 品牌串 ──► 重建 site/MODULE_MAP/exercises/HISTORY ──► 提交
      │
      └──► PR-2 发行名+CLI名
                ├─ 1. pyproject.toml / cli.py / bump_version.py / check_commands.py / _common.bat
                ├─ 2. 脚本与文档命令调用
                ├─ 3. 测试断言
                ├─ 4. uv lock              ← 依赖 1-3
                ├─ 5. bump_version.py --set ← 验证 T1（git diff uv.lock 必须为空）
                └─ 6. 全量 pytest + 审计脚本 + git diff --exit-code
                          │
                          └──► PR-3 清理陈旧产物
                                    │
                                    └──► PR-4 新增 check_names.py 门禁
```

**硬约束**：每一步结束后仓库必须满足
`ruff check` 全绿 ∧ `pytest` 全绿 ∧ `git diff --ignore-cr-at-eol --exit-code` 干净（已提交的生成物与源一致）。

---

## 7. 验证手册（本机沙箱适配）

> 本机 `uv run` 因 uv cache 无写权限会失败；`.ruff_cache` 不可写；pytest 默认 temp 目录不可写。**必须**用下列等价命令：

```powershell
# Python
.\.venv\Scripts\python.exe -m pytest -q -n 4 --basetemp .pytest_tmp\run `
  -p no:cacheprovider
# （若仍报 WinError 5，改用 sandbox_permissions: danger-full-access 重跑）

# Ruff（必须 --no-cache）
.\.venv\Scripts\ruff.exe check --no-cache .
.\.venv\Scripts\ruff.exe format --check --no-cache .

# 生成物一致性
git diff --ignore-cr-at-eol --exit-code
git diff --no-index --exit-code llm_lab/console/static console/dist

# 审计
.\.venv\Scripts\python.exe scripts\audit\check_commands.py
.\.venv\Scripts\python.exe scripts\audit\check_links.py
.\.venv\Scripts\python.exe scripts\audit\check_names.py   # PR-4 后新增

# 改名残留自检（应只剩允许列表内的形态）
git grep -n -I -E 'LLM-Lab' -- . ':(exclude)docs/dev' ':(exclude)docs/v2/site' ':(exclude)docs/build/site' ':(exclude)CHANGELOG.md'
git grep -n -I -E 'llm-lab' -- pyproject.toml uv.lock
```

---

## 8. 风险登记表

| # | 风险 | 概率 | 影响 | 缓解 |
|---|---|---|---|---|
| R1 | 替换误伤 `llm_lab` → 断 import | 高（若用不区分大小写正则） | 致命 | 只做区分大小写的精确字面量替换；替换后立刻 `ruff check` + `pytest` |
| R2 | 漏改 `bump_version.py` 正则（T1），下次 bump 回写旧名 | 中 | 高 | PR-2 第 5 步用 `bump_version.py --set` 自检，`git diff uv.lock` 必须为空 |
| R3 | 漏改 `check_commands.py`（T2/T3），CI 审计误报 | 中 | 中 | PR-2 验证项显式执行该脚本 |
| R4 | 漏改 `_common.bat`（T4），Windows 脚本全线失败 | 中 | 高 | 新名优先 + 旧名兜底双写；Windows 手工冒烟 |
| R5 | 忘记重建生成物 → CI `git diff --exit-code` 失败 | 中 | 中 | PR 模板里固定「重建 + 验证」两段 |
| R6 | `uv.lock` 手改被 `uv lock` 覆盖 | 中 | 中 | 只用 `uv lock` 生成，绝不手改 |
| R7 | `llm_lab/console/static` 未同步 → CI `git diff --no-index` 失败 | 中 | 中 | 跑 `scripts/sync_console_static.py`（PR-1/PR-2 都涉及前端） |
| R8 | 发行名 `minillm-lab` 在 PyPI 被占 | 低 | 中 | 发版前先查 PyPI；必要时退回保留 `llm-lab` 发行名、仅改品牌串 |
| R9 | 弃用别名 `LLM-Lab` 与 `MiniLLM-Lab` 在 Windows 触发路径歧义 | 低 | 低 | 别名只转发，不改 `LLMLAB_EXE` 变量名 |
| R10 | 单个大 PR 难以 review（该仓库周提交 25–109 次） | 中 | 中 | 严格按 PR-1…PR-4 拆分，每 PR 独立可回滚 |

---

## 9. 验收清单（Definition of Done）

- [ ] `git grep -I 'LLM-Lab'` 在受控范围内 **0 命中**（`docs/dev/`、`CHANGELOG.md` 历史段落除外）
- [ ] `git grep -I 'LLM Lab'` 全仓 **0 命中**
- [ ] `uv run MiniLLM-Lab doctor` 可用；`uv run LLM-Lab doctor` 仍可用并打印弃用提示
- [ ] `uv lock` 后 `git diff uv.lock` 为空；`bump_version.py --set <当前版本>` 后 `git diff uv.lock` **仍为空**（T1 自检）
- [ ] `scripts/audit/check_commands.py` 0 问题
- [ ] `ruff check` / `ruff format --check` 全绿
- [ ] `pytest` 全绿（基线 686 passed / 23 skipped）
- [ ] `git diff --ignore-cr-at-eol --exit-code` 干净
- [ ] `git diff --no-index --exit-code llm_lab/console/static console/dist` 干净
- [ ] `docs/v2/site/`、`docs/build/site/`、`MODULE_MAP.md`、`exercises.md`、`HISTORY.md` 均已重建并提交
- [ ] 4 个 SVG 源文件已更新，`site` 下副本随之更新
- [ ] README 中所有命令示例均为新名
- [ ] `scripts/audit/check_names.py` 已加入 `check.bat` 与 CI

---

## 10. 附：完整替换矩阵速查

```
LLM-Lab                →  MiniLLM-Lab      # 品牌（唯一允许改的形态）
llm-lab（发行名语境）   →  minillm-lab      # pyproject name / uv.lock / keywords
LLM-Lab v2             →  MiniLLM-Lab v2   # 教程站版本后缀保留
从零构建 LLM-Lab        →  从零构建 MiniLLM-Lab
LLM-Lab 系统           →  MiniLLM-Lab 系统
LLM-Lab 训练控制台      →  MiniLLM-Lab 训练控制台
LLM-Lab-console       →  MiniLLM-Lab-console

llm_lab               →  （不变）          # Python 包
LLM_LAB_*             →  （不变）          # 环境变量
llm-lab.*             →  （不变）          # 浏览器存储键
llm_lab_console       →  （不变）          # cookie
__llmLab*             →  （不变）          # JS 全局
```
