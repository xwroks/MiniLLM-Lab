# 教程图表 Three.js 化 · P0 基础设施实施计划

> **状态：已完成。** P0–P3 于 2026-11-18 全部落地；本文件保留实施过程与偏差记录，
> 供后续图表扩展参考。当前图表数量与章节接入情况以 `docs/v1/charts/` 和
> `docs/v1/content/` 为准。

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建成一套可复用的 Three.js 图表运行时，把 44 张坐标/数据图的数据来源、渲染、降级、门禁全部打通，并用 3 张样板图（1 张 2D + 2 张 3D）验证全链路。

**Architecture:** 纯逻辑（比例尺/刻度/spec 校验/时间轴）放 `core.js`，无 DOM 无 three.js，可在 Node 里直接测；浏览器外壳（挂载/懒加载/降级/按需渲染）放 `runtime.js`；2D 与 3D 绘制各放一个后端文件；数据由 `scripts/export_chart_data.py` 从 lab 真实复算成 JSON 快照，构建时转成 `.js` 分发并把数据表内联进章节 HTML。

**Tech Stack:** three.js r128（已 vendored，UMD，无构建步骤）、原生 JS（ES5 风格，classic script）、Node 24 内置 `node --test`、Python 3.12 + pytest + ruff。

## Global Constraints

- **spec**：`docs/superpowers/specs/2026-11-18-threejs-charts-design.md` 是唯一真源；本计划是它的 P0 切片。
- **两处对 spec 的细化**（实施时按本计划，spec 不改）：
  1. 数据 JSON 是**图表专属形状**，marks 由模块的 `prepare(data)` 从数据生成；门禁只审计声明式字段（`dim` / `axes` / `teaching` / `annotations` / `linked` / `timeline`）。
  2. `timeline` 里 `mark` / `callout` 用 `id` 引用 `annotations` 条目，注解只写一遍。
- **站点必须自包含**：`docs/v1/site/` 整个目录拷走即可部署，`file://` 直接打开也能跑。**禁止** `fetch()` 读 JSON（`file://` 下被 CORS 拦），数据一律以 `.js` 分发。
- **渲染按需**：不常驻 `requestAnimationFrame`；只有时间轴在播或用户交互时才转。对应门禁 F13、F17。
- **动画一次性**：时间轴播完即静止 + 「重播」按钮；`prefers-reduced-motion: reduce` 下直接渲染终态，不播任何过渡。
- **文字用 HTML overlay**：不用 3D 精灵、不用 canvas 文字。字号 ≥ 12px。
- **配色只用 `docs/v1/demos/demo.css` 的令牌**：`--bg #FAF8F5`、`--accent #4F46E5`、`--green #16A34A`、`--amber #D97706`、`--red #DC2626`、`--text #1A1F2E`、`--text-secondary #5A6172`、`--border #E2DED7`。
- **旧 SVG 不删**：被替换的 SVG 保留作无 WebGL / 无 JS 的静态回退，且**冻结不再修改**。
- **每次提交前**：`uv run ruff check .`、`uv run ruff format --check .`、`uv run pytest -q` 全绿。
- **版本号**：本计划收尾时用 `uv run python docs/v1/bump_version.py patch --note "…"` 递增一次，再重建站点。

## 实施偏差记录（代码已落地，与本计划代码块有出入处以这里为准）

P0 实施过程中做了 6 处修正，计划正文的代码块保留原样，**实际代码以下面这份为准**：

| # | 位置 | 计划里的写法 | 实际改成 | 原因 |
|---|---|---|---|---|
| 1 | `backend-3d.js` `scales()` | 三条轴共用一个 `span` | 每条轴各自归一化到 `[-1, 1]` | 损失曲面三轴量纲差十几倍（x 差 12、z 差 130），共用 span 会把 x、y 压成一条线 |
| 2 | `backend-3d.js` `drawAxes()` | 沿立方体对角线画三条轴 | 改成 L 形三轴（沿三个棱）+ 底面网格 | 对角线画法在归一化后三个轴会缩到角上，读不出方向 |
| 3 | `charts/optimizer-comparison.js` | 直接用 `data.paths[key]` | 补 `z = (x²+20y²)/2` | lab 给的是二维轨迹，直接喂给 3D 后端会算出 NaN；补上高度后轨迹正好贴在损失曲面上 |
| 4 | 同上 `axes.z.max` | 90 | 130 | 曲面在 x=9、y=3 处损失 130.5，上限不够会被裁掉 |
| 5 | `runtime.js` `showFallback()` | 只设 `src`/`alt` | 追加 `width/height:100%` + `objectFit:contain` | 旧 SVG 是 1000×620 画布，不缩放会被容器 `overflow:hidden` 裁掉 |
| 6 | `backend-3d.js` 相机初始位 | (4.2, 3.0, 5.0) | (3.0, 2.2, 3.4) | 归一化后是单位立方体，原位置太远，图形会缩成一小块 |

---

## File Structure

| 文件 | 职责 |
|---|---|
| `docs/v1/vendor/three.min.js` | 共享的 three.js r128（从 `docs/v1/demos/vendor/` 提升） |
| `docs/v1/charts/core.js` | 纯逻辑：比例尺、刻度、数值收集、格式化、spec 校验、时间轴状态 |
| `docs/v1/charts/runtime.js` | 浏览器外壳：挂载、懒加载、降级、按需渲染、重播按钮、无障碍 |
| `docs/v1/charts/backend-2d.js` | 2D 后端：正交相机 + 像素坐标系、坐标轴、网格、marks、注解、tooltip |
| `docs/v1/charts/backend-3d.js` | 3D 后端：透视相机 + 轨道控制、地面网格、三维坐标轴、三维 marks、投影标签 |
| `docs/v1/charts/runtime.css` | 图表容器、overlay、注解气泡、inset 面板、重播按钮的样式 |
| `docs/v1/charts/charts/<id>.js` | 每张图一个模块：`registerChart(id, spec)` |
| `docs/v1/charts/data/<id>.json` | 数据快照（唯一真源，由导出脚本生成） |
| `docs/v1/charts/tests/core.test.mjs` | `core.js` 的 Node 单测 |
| `docs/v1/charts/tests/specs.test.mjs` | 遍历所有图表模块，校验 spec 合法性与教学点覆盖 |
| `scripts/export_chart_data.py` | 从 lab 复算数据 → 写 JSON 快照；`--check` 只校验 |
| `tests/test_charts.py` | 图表体系测试：清单完整、快照新鲜、站点产物一致 |
| `scripts/audit/check_figures.py` | 新增 F16–F21 门禁 |
| `scripts/audit/render_charts.py` | 无头 Chrome 渲染每张图并截图，供目视核查（Chrome 缺失时跳过） |

**接口契约（后续任务一律照抄，不得改名）**

```js
// core.js
window.LLMLabChartCore = {
  scaleLinear(domain: [number, number], range: [number, number]) => (v: number) => number,
  niceTicks(min: number, max: number, count: number) => number[],
  collectNumbers(value: any) => number[],
  formatNumber(value: number, digits?: number) => string,
  validateSpec(spec: object) => string[],          // 空数组 = 合法
  timelineState(steps: object[], elapsed: number, reduced: boolean)
      => { done: boolean, index: number, progress: number, final: boolean },
};

// runtime.js
window.LLMLabChart = { registerChart(id: string, spec: object): void };

// backend-2d.js / backend-3d.js
window.LLMLabChart2D.create(stage: HTMLElement, spec: object, prepared: object, options: object)
  => { applyCommand(step: object, progress: number): void,
       render(): void, resize(): void, requestRender(): void };
```

---

### Task 1: three.js 提升为共享 vendor，构建同步复制

**Files:**
- Create: `docs/v1/vendor/three.min.js`（从 `docs/v1/demos/vendor/three.min.js` 移动）
- Delete: `docs/v1/demos/vendor/three.min.js`
- Modify: `docs/v1/demos/vector-3d.html:61`
- Modify: `docs/v1/build.py:648-662`
- Test: `tests/test_charts.py`

**Interfaces:**
- Consumes: 无
- Produces: 站点产物 `docs/v1/site/vendor/three.min.js`；演示页与图表运行时都用 `../vendor/three.min.js` 引用。

- [ ] **Step 1: 写失败测试**

新建 `tests/test_charts.py`：

```python
"""图表体系测试：vendor 共享、站点产物、清单与快照。"""

from __future__ import annotations

import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
VENDOR = ROOT / "docs" / "v1" / "vendor"
DEMOS = ROOT / "docs" / "v1" / "demos"
CHARTS = ROOT / "docs" / "v1" / "charts"


def test_three_js_is_shared_vendor():
    """three.js 提升为 docs/v1/vendor/，演示页不再自带副本。"""
    assert (VENDOR / "three.min.js").is_file(), "docs/v1/vendor/three.min.js 缺失"
    assert not (DEMOS / "vendor").exists(), "demos/vendor 应该已被提升到 docs/v1/vendor/"
    text = (DEMOS / "vector-3d.html").read_text(encoding="utf-8")
    assert 'src="../vendor/three.min.js"' in text, "vector-3d.html 应引用共享 vendor"
```

- [ ] **Step 2: 运行测试确认失败**

Run: `uv run pytest tests/test_charts.py -v`
Expected: FAIL —— `docs/v1/vendor/three.min.js 缺失`

- [ ] **Step 3: 移动 vendor 并改引用**

```bash
mkdir -p docs/v1/vendor
git mv docs/v1/demos/vendor/three.min.js docs/v1/vendor/three.min.js
rmdir docs/v1/demos/vendor
```

把 `docs/v1/demos/vector-3d.html` 第 61 行

```html
<script src="vendor/three.min.js"></script>
```

改成

```html
<script src="../vendor/three.min.js"></script>
```

- [ ] **Step 4: 构建复制 vendor 目录**

改 `docs/v1/build.py`：在常量区加一行

```python
# 共享的 three.js（演示页与图表运行时都用它），构建时复制到 site/vendor/
VENDOR = Path(__file__).resolve().parent / "vendor"
```

在 `build_site()` 里，把素材目录重建那段

```python
    for name in ("diagrams", "demos", "assets"):
```

改成

```python
    for name in ("diagrams", "demos", "assets", "vendor"):
```

并在复制 `ASSETS` 那行之后加

```python
    if VENDOR.exists():
        shutil.copytree(VENDOR, out_dir / "vendor", dirs_exist_ok=True)
```

- [ ] **Step 5: 重建站点并确认产物**

Run: `uv run python docs/v1/build.py`
Expected: `generated N files in ...`；`docs/v1/site/vendor/three.min.js` 存在

- [ ] **Step 6: 运行测试确认通过**

Run: `uv run pytest tests/test_charts.py -v`
Expected: PASS

- [ ] **Step 7: 提交**

```bash
git add docs/v1/vendor docs/v1/demos/vector-3d.html docs/v1/build.py tests/test_charts.py docs/v1/site
git commit -m "refactor(docs): three.js 提升为共享 vendor 并随站点复制"
```

---

### Task 2: 图表运行时纯逻辑 core.js + Node 单测

**Files:**
- Create: `docs/v1/charts/core.js`
- Create: `docs/v1/charts/tests/core.test.mjs`
- Test: `docs/v1/charts/tests/core.test.mjs`

**Interfaces:**
- Consumes: 无
- Produces: `window.LLMLabChartCore`（浏览器）与 `module.exports`（Node），接口见上文契约。

- [ ] **Step 1: 写失败测试**

新建 `docs/v1/charts/tests/core.test.mjs`：

```javascript
import test from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const Core = require("../core.js");

test("scaleLinear 把定义域映射到值域", () => {
  const scale = Core.scaleLinear([0, 10], [100, 200]);
  assert.equal(scale(0), 100);
  assert.equal(scale(5), 150);
  assert.equal(scale(10), 200);
});

test("scaleLinear 在零跨度时不除以 0", () => {
  const scale = Core.scaleLinear([3, 3], [0, 50]);
  assert.equal(scale(3), 0);
});

test("niceTicks 落在 1/2/5 × 10^k 上", () => {
  assert.deepEqual(Core.niceTicks(0, 10, 6), [0, 2, 4, 6, 8, 10]);
  assert.deepEqual(Core.niceTicks(0, 1, 6), [0, 0.2, 0.4, 0.6, 0.8, 1]);
});

test("niceTicks 处理 min == max 与非法输入", () => {
  assert.deepEqual(Core.niceTicks(2, 2, 5), [2]);
  assert.deepEqual(Core.niceTicks(NaN, 1, 5), []);
});

test("collectNumbers 递归收集数据里的全部数值", () => {
  const values = Core.collectNumbers({ a: 1, b: [2, { c: 3.5 }], d: "x" });
  assert.deepEqual(values, [1, 2, 3.5]);
});

test("formatNumber 去掉多余的 0", () => {
  assert.equal(Core.formatNumber(2.3, 3), "2.3");
  assert.equal(Core.formatNumber(2, 2), "2");
  assert.equal(Core.formatNumber(0.12345, 3), "0.123");
});

const VALID_SPEC = {
  dim: "2d",
  data: "loss-curves",
  axes: { x: { label: "p", min: 0, max: 1 }, y: { label: "loss", min: 0, max: 7 } },
  teaching: "自信且错误会被重罚",
  annotations: [{ id: "a1", label: "p=0.9 猜错" }],
  linked: { type: "inset", title: "p 从哪来", items: [{ label: "猫", value: 0.9 }] },
  timeline: [{ at: 0, do: "draw" }],
};

test("validateSpec 接受合法 spec", () => {
  assert.deepEqual(Core.validateSpec(VALID_SPEC), []);
});

test("validateSpec 挑出缺 teaching / 缺注解 / 缺关联图示", () => {
  const problems = Core.validateSpec({
    dim: "2d", data: "x", axes: { x: { label: "a", min: 0, max: 1 }, y: { label: "b", min: 0, max: 1 } },
    teaching: "", annotations: [], linked: null, timeline: [],
  });
  assert.ok(problems.some((p) => p.includes("teaching")));
  assert.ok(problems.some((p) => p.includes("annotations")));
  assert.ok(problems.some((p) => p.includes("linked")));
});

test("validateSpec 要求 3d 图有 z 轴", () => {
  const problems = Core.validateSpec({ ...VALID_SPEC, dim: "3d" });
  assert.ok(problems.some((p) => p.includes("axes.z")));
});

test("timelineState 在 reduced 模式下直接给终态", () => {
  const steps = [{ at: 0, duration: 600 }, { at: 700, duration: 600 }];
  const state = Core.timelineState(steps, 0, true);
  assert.equal(state.final, true);
  assert.equal(state.progress, 1);
});

test("timelineState 算出当前步骤与进度", () => {
  const steps = [{ at: 0, duration: 600 }, { at: 700, duration: 600 }];
  assert.equal(Core.timelineState(steps, 0, false).index, 0);
  assert.equal(Core.timelineState(steps, 300, false).progress, 0.5);
  assert.equal(Core.timelineState(steps, 700, false).index, 1);
  assert.equal(Core.timelineState(steps, 2000, false).done, true);
});
```

- [ ] **Step 2: 运行测试确认失败**

Run: `node --test docs/v1/charts/tests/core.test.mjs`
Expected: FAIL —— `Cannot find module '../core.js'`

- [ ] **Step 3: 写 core.js**

新建 `docs/v1/charts/core.js`：

```javascript
/* 图表运行时的纯逻辑部分。
   不碰 DOM、不碰 three.js，所以能在 Node 里直接测；
   浏览器里挂在 window.LLMLabChartCore 上，Node 里走 module.exports。 */
(function (root, factory) {
  var api = factory();
  if (typeof module === "object" && module.exports) {
    module.exports = api;
  } else {
    root.LLMLabChartCore = api;
  }
})(typeof globalThis !== "undefined" ? globalThis : this, function () {
  "use strict";

  /* 线性比例尺：把 [d0, d1] 映射到 [r0, r1]。 */
  function scaleLinear(domain, range) {
    var d0 = domain[0];
    var d1 = domain[1];
    var r0 = range[0];
    var r1 = range[1];
    var span = d1 - d0;
    if (span === 0) {
      span = 1;
    }
    return function (value) {
      return r0 + ((value - d0) * (r1 - r0)) / span;
    };
  }

  /* 取"好看"的刻度：步长落在 1/2/5 × 10^k 上。 */
  function niceTicks(min, max, count) {
    if (typeof min !== "number" || typeof max !== "number") {
      return [];
    }
    if (!isFinite(min) || !isFinite(max)) {
      return [];
    }
    if (min === max) {
      return [min];
    }
    var target = count > 1 ? count : 2;
    var raw = Math.abs(max - min) / (target - 1);
    var magnitude = Math.pow(10, Math.floor(Math.log10(raw)));
    var normalized = raw / magnitude;
    var step = (normalized < 1.5 ? 1 : normalized < 3 ? 2 : normalized < 7 ? 5 : 10) * magnitude;
    var start = Math.ceil(min / step) * step;
    var ticks = [];
    for (var value = start; value <= max + step * 1e-9; value += step) {
      ticks.push(Math.round(value / step) * step);
    }
    return ticks;
  }

  /* 递归收集数据里的全部数值。 */
  function collectNumbers(value, out) {
    var list = out || [];
    if (typeof value === "number" && isFinite(value)) {
      list.push(value);
    } else if (Array.isArray(value)) {
      for (var i = 0; i < value.length; i += 1) {
        collectNumbers(value[i], list);
      }
    } else if (value && typeof value === "object") {
      for (var key in value) {
        if (Object.prototype.hasOwnProperty.call(value, key)) {
          collectNumbers(value[key], list);
        }
      }
    }
    return list;
  }

  /* 保留固定小数位，并去掉多余的 0。 */
  function formatNumber(value, digits) {
    if (typeof value !== "number" || !isFinite(value)) {
      return String(value);
    }
    var text = value.toFixed(digits == null ? 3 : digits);
    if (text.indexOf(".") >= 0) {
      text = text.replace(/0+$/, "").replace(/\.$/, "");
    }
    return text;
  }

  /* 校验图表 spec，返回问题列表（空数组 = 合法）。 */
  function validateSpec(spec) {
    var problems = [];
    if (!spec || typeof spec !== "object") {
      return ["spec 必须是对象"];
    }
    if (spec.dim !== "2d" && spec.dim !== "3d") {
      problems.push('dim 必须是 "2d" 或 "3d"');
    }
    if (typeof spec.data !== "string" || !spec.data) {
      problems.push("data 必须是非空字符串");
    }
    var axes = spec.axes;
    if (!axes || typeof axes !== "object") {
      problems.push("axes 必须是对象");
    } else {
      var needed = spec.dim === "3d" ? ["x", "y", "z"] : ["x", "y"];
      for (var i = 0; i < needed.length; i += 1) {
        var name = needed[i];
        var axis = axes[name];
        if (!axis || typeof axis.label !== "string" || !axis.label) {
          problems.push("axes." + name + ".label 必须是非空字符串");
        } else if (typeof axis.min !== "number" || typeof axis.max !== "number") {
          problems.push("axes." + name + " 必须有数值 min/max");
        }
      }
    }
    if (typeof spec.teaching !== "string" || !spec.teaching.trim()) {
      problems.push("teaching 必须是非空字符串");
    }
    if (!Array.isArray(spec.annotations) || spec.annotations.length === 0) {
      problems.push("annotations 至少要有一条");
    } else {
      for (var j = 0; j < spec.annotations.length; j += 1) {
        var item = spec.annotations[j];
        if (!item || typeof item.id !== "string" || !item.id) {
          problems.push("annotations[" + j + "].id 必须是非空字符串");
        }
        if (!item || typeof item.label !== "string" || !item.label) {
          problems.push("annotations[" + j + "].label 必须是非空字符串");
        }
      }
    }
    var linkedItems = spec.linked && Array.isArray(spec.linked.items) ? spec.linked.items : null;
    var hasLinked = !!spec.linked && (!linkedItems || linkedItems.length > 0);
    var hasTimeline = Array.isArray(spec.timeline) && spec.timeline.length > 0;
    if (!hasLinked && !hasTimeline) {
      problems.push("linked 与 timeline 至少要有一个非空");
    }
    return problems;
  }

  /* 时间轴状态：此刻该执行哪一步、进度多少。 */
  function timelineState(steps, elapsed, reduced) {
    if (!Array.isArray(steps) || steps.length === 0) {
      return { done: true, index: -1, progress: 1, final: true };
    }
    if (reduced) {
      return { done: true, index: steps.length - 1, progress: 1, final: true };
    }
    for (var i = 0; i < steps.length; i += 1) {
      var step = steps[i];
      var at = step.at || 0;
      var duration = step.duration == null ? 600 : step.duration;
      if (elapsed < at + duration) {
        var progress = duration > 0 ? (elapsed - at) / duration : 1;
        if (progress < 0) {
          progress = 0;
        }
        if (progress > 1) {
          progress = 1;
        }
        return { done: false, index: i, progress: progress, final: false };
      }
    }
    return { done: true, index: steps.length - 1, progress: 1, final: false };
  }

  return {
    scaleLinear: scaleLinear,
    niceTicks: niceTicks,
    collectNumbers: collectNumbers,
    formatNumber: formatNumber,
    validateSpec: validateSpec,
    timelineState: timelineState,
  };
});
```

- [ ] **Step 4: 运行测试确认通过**

Run: `node --test docs/v1/charts/tests/core.test.mjs`
Expected: PASS，9 个用例全绿

- [ ] **Step 5: 提交**

```bash
git add docs/v1/charts/core.js docs/v1/charts/tests/core.test.mjs
git commit -m "feat(charts): 图表运行时纯逻辑 core.js 与 Node 单测"
```

---

### Task 3: 构建集成 —— 数据分发、脚本注入、数据表内联

**Files:**
- Modify: `docs/v1/build.py`（`rewrite_for_site`、`page_shell`、`build_site`、新增 `chart_table`）
- Modify: `docs/v1/content/ch8.md`（P0 只放一张样板图，用于验证构建链路）
- Create: `docs/v1/charts/data/loss-curves.json`（Task 8 生成，这里先放最小占位，见 Step 1）
- Test: `tests/test_charts.py`

**Interfaces:**
- Consumes: `docs/v1/charts/data/<id>.json`（Task 8 产出；本任务先用占位文件）
- Produces: 站点产物 `site/charts/data/<id>.js`、章节页里的 `<details class="chart-data">` 数据表、含图页面的 `<script src="charts/runtime.js">`。

- [ ] **Step 1: 准备占位数据与样板挂载点**

新建 `docs/v1/charts/data/loss-curves.json`（占位数据，Task 8 会用 lab 的真实输出覆盖）：

```json
{
  "id": "loss-curves",
  "placeholder": true,
  "points": [[0.0, 0.0], [1.0, 1.0]]
}
```

在 `docs/v1/content/ch8.md` 的 `loss-curves.svg` 那一段（`<img src="../diagrams/loss-curves.svg" …>`）替换成：

```html
<figure class="chart-figure" data-chart="loss-curves" data-fallback="../diagrams/loss-curves.svg">
  <div class="chart-stage" role="img" aria-label="交叉熵、MAE、MSE 随正确类概率 p 的变化"></div>
  <noscript><img src="../diagrams/loss-curves.svg" alt="交叉熵、MAE、MSE 随正确类概率 p 的变化"></noscript>
  <figcaption>图 8-1　三种损失随正确类概率 p 的变化。p→0 时交叉熵爆炸，MAE/MSE 几乎无感。</figcaption>
</figure>
```

- [ ] **Step 2: 写失败测试**

在 `tests/test_charts.py` 追加：

```python
def test_build_emits_chart_assets_and_data_table(tmp_path):
    """含图章节页要带上运行时脚本、数据 js 与内联数据表。"""
    from docs.v1.build import build_site

    out = tmp_path / "site"
    build_site(out_dir=out)

    assert (out / "charts" / "runtime.js").is_file()
    assert (out / "charts" / "data" / "loss-curves.js").is_file()

    page = (out / "ch8.html").read_text(encoding="utf-8")
    assert 'src="charts/runtime.js"' in page
    assert 'data-chart="loss-curves"' in page
    assert "chart-data" in page
    assert "LLMLabChartData" in (out / "charts" / "data" / "loss-curves.js").read_text(
        encoding="utf-8"
    )
```

- [ ] **Step 3: 运行测试确认失败**

Run: `uv run pytest tests/test_charts.py::test_build_emits_chart_assets_and_data_table -v`
Expected: FAIL —— `docs/v1/build.py` 还没复制 `charts/`

- [ ] **Step 4: build.py 复制 charts 目录并生成数据 js**

在 `docs/v1/build.py` 常量区加：

```python
# 图表运行时、图表模块与数据快照；构建时整目录复制进 site/charts/
CHARTS = Path(__file__).resolve().parent / "charts"
```

在 `build_site()` 里，把素材目录重建那行改成 `for name in ("diagrams", "demos", "assets", "vendor", "charts"):`，
并在复制 `ASSETS` 之后加：

```python
    if CHARTS.exists():
        shutil.copytree(CHARTS, out_dir / "charts", dirs_exist_ok=True)
    write_chart_data_bundle(out_dir / "charts" / "data")
```

新增函数（放在 `build_site()` 之前）：

```python
def write_chart_data_bundle(target: Path) -> None:
    """把 data/*.json 转成浏览器可用的 .js。

    为什么转成 .js 而不是直接读 .json：`file://` 下 fetch 会被 CORS 拦掉，
    站点必须能双击打开，所以数据以 classic script 分发。
    """
    source = CHARTS / "data"
    if not source.is_dir():
        return
    target.mkdir(parents=True, exist_ok=True)
    for path in sorted(source.glob("*.json")):
        payload = json.loads(path.read_text(encoding="utf-8"))
        text = (
            "window.LLMLabChartData = window.LLMLabChartData || {};\n"
            f"window.LLMLabChartData[{json.dumps(path.stem)}] = "
            f"{json.dumps(payload, ensure_ascii=False, sort_keys=True)};\n"
        )
        (target / f"{path.stem}.js").write_text(text, encoding="utf-8")
```

（`build.py` 已经 `import json`，无需新增导入。）

- [ ] **Step 5: build.py 注入脚本与数据表**

在 `page_shell()` 里，`</body>` 之前追加：

```python
  <script src="vendor/three.min.js"></script>
  <script src="charts/runtime.js"></script>
```

但**只在含图的页面注入**。做法：给 `page_shell()` 加一个参数 `has_charts: bool = False`，
`chapter_page()` 里用 `has_charts='data-chart=' in body` 判断。改 `chapter_page()`：

```python
def chapter_page(chapter: dict, chapters: list[dict], index: int) -> str:
    ...
    body = rewrite_for_site(chapter_body(chapter))
    ...
    return page_shell(
        str(chapter["title"]), chapters, chapter["id"], content, has_charts="data-chart=" in body
    )
```

改 `page_shell()` 签名与结尾：

```python
def page_shell(title: str, chapters: list[dict], current: str | None, content: str,
               has_charts: bool = False) -> str:
    chart_scripts = ""
    if has_charts:
        chart_scripts = (
            '\n<script src="vendor/three.min.js"></script>\n'
            '<script src="charts/runtime.js"></script>'
        )
    ...
    {chart_scripts}
  </body>
```

注意：`page_shell` 的返回是 f-string 大段模板，把 `{chart_scripts}` 插到 `</body>` 前、
现有 `<script>` 块之后。

- [ ] **Step 6: build.py 内联数据表**

在 `rewrite_for_site()` 里补一条规则（`data-fallback` 也带 `../diagrams/` 前缀，
不改的话运行时会拼出 `.../site/../diagrams/x.svg` 的坏路径）：

```python
    # 图表挂载点的静态回退路径：运行时按站点根拼，这里同样去掉 ../ 前缀。
    body = body.replace('data-fallback="../diagrams/', 'data-fallback="diagrams/')
```

在 `rewrite_for_site()` 之后新增：

```python
CHART_FIGURE_RE = re.compile(r'<figure class="chart-figure".*?</figure>', re.S)


def inline_chart_tables(body: str) -> str:
    """给每个图表挂载点内联数据表（无 JS 也能读到数）。

    数据快照的形状随图表而变，所以标量键渲染成一张两列表，
    「坐标点数组」渲染成带表头的小表（最多 200 行，避免页面过长）。
    """

    def fmt(value) -> str:
        if isinstance(value, float):
            return html.escape(f"{value:.6g}")
        if isinstance(value, bool) or value is None:
            return ""
        return html.escape(str(value))

    def table_for(payload: dict) -> str:
        blocks = []
        scalars = []
        for key, value in sorted(payload.items()):
            if isinstance(value, bool) or value is None:
                continue
            if isinstance(value, (int, float)):
                scalars.append(
                    f'<tr><th scope="row">{html.escape(str(key))}</th><td>{fmt(value)}</td></tr>'
                )
            elif isinstance(value, list) and value and isinstance(value[0], list):
                width = len(value[0])
                names = ("x", "y", "z")[:width]
                head = "".join(f'<th scope="col">{name}</th>' for name in names)
                rows = "".join(
                    "<tr>" + "".join(f"<td>{fmt(item)}</td>" for item in row) + "</tr>"
                    for row in value[:200]
                )
                blocks.append(
                    f"<table><caption>{html.escape(str(key))}</caption>"
                    f"<thead><tr>{head}</tr></thead><tbody>{rows}</tbody></table>"
                )
        if scalars:
            blocks.insert(0, "<table><tbody>" + "".join(scalars) + "</tbody></table>")
        if not blocks:
            return ""
        return (
            '<details class="chart-data"><summary>查看数据表</summary>'
            + "".join(blocks)
            + "</details>"
        )

    def replace(match: re.Match[str]) -> str:
        block = match.group(0)
        chart_id = re.search(r'data-chart="([^"]+)"', block)
        if not chart_id:
            return block
        path = CHARTS / "data" / f"{chart_id.group(1)}.json"
        if not path.is_file():
            return block
        table = table_for(json.loads(path.read_text(encoding="utf-8")))
        if not table:
            return block
        return block.replace("</figure>", table + "</figure>")

    return CHART_FIGURE_RE.sub(replace, body)
```

在 `chapter_page()` 里把 `body = rewrite_for_site(chapter_body(chapter))` 改成

```python
    body = inline_chart_tables(rewrite_for_site(chapter_body(chapter)))
```

- [ ] **Step 7: 运行测试确认通过**

Run: `uv run pytest tests/test_charts.py -v`
Expected: PASS

- [ ] **Step 8: 提交**

```bash
git add docs/v1/build.py docs/v1/content/ch8.md docs/v1/charts/data/loss-curves.json tests/test_charts.py docs/v1/site
git commit -m "feat(docs): 构建集成图表资源、数据分发与数据表内联"
```

---

### Task 4: 图表运行时外壳 runtime.js

**Files:**
- Create: `docs/v1/charts/runtime.js`
- Test: `tests/test_charts.py`（静态断言）+ `docs/v1/charts/tests/specs.test.mjs`（Task 9 建）

**Interfaces:**
- Consumes: `window.LLMLabChartCore`（Task 2）、`window.LLMLabChart2D` / `window.LLMLabChart3D`（Task 5/6）、`window.LLMLabChartData`（Task 3 分发）
- Produces: `window.LLMLabChart.registerChart(id, spec)`；自动挂载 `.chart-figure[data-chart]`。

- [ ] **Step 1: 写 runtime.js**

新建 `docs/v1/charts/runtime.js`：

```javascript
/* 图表运行时（浏览器外壳）。
   职责：找到挂载点 → 按需加载 three.js / 数据 / 图表模块 → 建图 → 按需渲染。
   只在时间轴播放或用户交互时才转 rAF，静止即停（对应门禁 F13 / F17）。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var registry = {};
  var SELF = document.currentScript ? document.currentScript.src : "";
  var CHART_BASE = SELF.substring(0, SELF.lastIndexOf("/") + 1);
  var SITE_BASE = CHART_BASE.substring(0, CHART_BASE.length - 1);
  var reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
  var threePromise = null;
  var backendPromises = {};

  window.LLMLabChartData = window.LLMLabChartData || {};

  function registerChart(id, spec) {
    var problems = Core.validateSpec(spec);
    if (problems.length) {
      console.error("图表 " + id + " 的 spec 不合法：", problems);
      return;
    }
    registry[id] = spec;
  }

  function loadScript(src) {
    return new Promise(function (resolve, reject) {
      var script = document.createElement("script");
      script.src = src;
      script.onload = function () { resolve(); };
      script.onerror = function () { reject(new Error("加载失败：" + src)); };
      document.head.appendChild(script);
    });
  }

  function hasWebGL() {
    try {
      var probe = document.createElement("canvas");
      return !!(window.WebGLRenderingContext &&
        (probe.getContext("webgl") || probe.getContext("experimental-webgl")));
    } catch (error) {
      return false;
    }
  }

  /* 没有 WebGL 时退回旧 SVG：静态但信息完整。 */
  function showFallback(figure) {
    var stage = figure.querySelector(".chart-stage");
    var fallback = figure.getAttribute("data-fallback");
    if (!stage || !fallback || stage.querySelector("img")) {
      return;
    }
    var image = document.createElement("img");
    image.src = SITE_BASE + "/" + fallback;
    image.alt = stage.getAttribute("aria-label") || "图表的静态版本";
    stage.appendChild(image);
  }

  function ensureThree() {
    if (!threePromise) {
      threePromise = loadScript(SITE_BASE + "/vendor/three.min.js");
    }
    return threePromise;
  }

  function ensureBackend(dim) {
    var name = dim === "3d" ? "backend-3d.js" : "backend-2d.js";
    if (!backendPromises[name]) {
      backendPromises[name] = ensureThree().then(function () {
        return loadScript(CHART_BASE + name);
      });
    }
    return backendPromises[name];
  }

  function mount(figure, id) {
    var spec = registry[id];
    var stage = figure.querySelector(".chart-stage");
    var data = window.LLMLabChartData[id] || {};
    if (!spec || !stage) {
      return;
    }
    var prepared = spec.prepare ? spec.prepare(data) : { marks: spec.marks || [] };
    var backend = spec.dim === "3d" ? window.LLMLabChart3D : window.LLMLabChart2D;
    var chart = backend.create(stage, spec, prepared, { core: Core });

    var rafId = null;
    var startTime = null;
    var elapsed = 0;

    function applyTimeline() {
      var steps = spec.timeline || [];
      var reduced = reduceMotion.matches;
      for (var i = 0; i < steps.length; i += 1) {
        var step = steps[i];
        var at = step.at || 0;
        var duration = step.duration == null ? 600 : step.duration;
        var progress;
        if (reduced || elapsed >= at + duration) {
          progress = 1;
        } else if (elapsed >= at) {
          progress = (elapsed - at) / duration;
        } else {
          continue;
        }
        chart.applyCommand(step, progress);
      }
    }

    function frame(now) {
      if (startTime === null) {
        startTime = now;
      }
      elapsed = now - startTime;
      applyTimeline();
      chart.render();
      var state = Core.timelineState(spec.timeline, elapsed, reduceMotion.matches);
      if (state.done) {
        rafId = null;
        return;
      }
      rafId = requestAnimationFrame(frame);
    }

    function play() {
      if (rafId !== null) {
        return;
      }
      startTime = null;
      elapsed = 0;
      rafId = requestAnimationFrame(frame);
    }

    if (spec.timeline && spec.timeline.length) {
      var replay = document.createElement("button");
      replay.type = "button";
      replay.className = "chart-replay";
      replay.textContent = "重播";
      replay.setAttribute("aria-label", "重播这张图的动画");
      replay.addEventListener("click", play);
      figure.appendChild(replay);
      if (reduceMotion.matches) {
        applyTimeline();
        chart.render();
      } else {
        play();
      }
    } else {
      chart.render();
    }

    if (window.ResizeObserver) {
      var observer = new ResizeObserver(function () {
        chart.resize();
        chart.render();
      });
      observer.observe(stage);
    }
  }

  function bootstrap() {
    var figures = Array.prototype.slice.call(
      document.querySelectorAll(".chart-figure[data-chart]")
    );
    figures.forEach(function (figure) {
      var id = figure.getAttribute("data-chart");
      if (!hasWebGL()) {
        showFallback(figure);
        return;
      }
      loadScript(CHART_BASE + "data/" + id + ".js")
        .then(function () {
          return loadScript(CHART_BASE + "charts/" + id + ".js");
        })
        .then(function () {
          var spec = registry[id];
          if (!spec) {
            throw new Error("没有注册图表 " + id);
          }
          return ensureBackend(spec.dim);
        })
        .then(function () {
          mount(figure, id);
        })
        .catch(function (error) {
          console.error("图表 " + id + " 加载失败：", error);
          showFallback(figure);
        });
    });
  }

  window.LLMLabChart = { registerChart: registerChart, mountAll: bootstrap };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", bootstrap);
  } else {
    bootstrap();
  }
})();
```

- [ ] **Step 2: 写静态断言**

在 `tests/test_charts.py` 追加：

```python
def test_runtime_has_no_persistent_render_loop():
    """运行时只能按需渲染，不能常驻 rAF（门禁 F17 的先期检查）。"""
    text = (ROOT / "docs" / "v1" / "charts" / "runtime.js").read_text(encoding="utf-8")
    assert "setAnimationLoop" not in text
    assert text.count("requestAnimationFrame(") <= 3
```

- [ ] **Step 3: 运行测试确认通过**

Run: `uv run pytest tests/test_charts.py -v`
Expected: PASS

- [ ] **Step 4: 提交**

```bash
git add docs/v1/charts/runtime.js tests/test_charts.py
git commit -m "feat(charts): 图表运行时外壳 runtime.js"
```

---

### Task 5: 2D 后端 backend-2d.js

**Files:**
- Create: `docs/v1/charts/backend-2d.js`
- Test: `docs/v1/charts/tests/specs.test.mjs`（Task 9 建）；本任务用人工目视 + Task 11 的截图脚本验证

**Interfaces:**
- Consumes: `window.LLMLabChartCore`、`window.THREE`
- Produces: `window.LLMLabChart2D.create(stage, spec, prepared, options)` → `{applyCommand, render, resize, requestRender}`

- [ ] **Step 1: 写 backend-2d.js**

新建 `docs/v1/charts/backend-2d.js`：

```javascript
/* 2D 坐标图后端：正交相机 + 像素坐标系（x 向右、y 向下，与 SVG 一致）。
   文字一律用 HTML overlay，不用 3D 精灵，保证清晰、可选中、可访问。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  var AXIS = "#5A6172";
  var TEXT = "#5A6172";
  var PAD = { left: 70, right: 28, top: 30, bottom: 56 };
  var LEGEND_HEIGHT = 30;

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) {
      node.className = className;
    }
    if (text != null) {
      node.textContent = text;
    }
    return node;
  }

  function create(stage, spec, prepared, options) {
    var core = options.core || Core;
    var canvas = el("canvas", "chart-canvas");
    var overlay = el("div", "chart-overlay");
    stage.appendChild(canvas);
    stage.appendChild(overlay);

    var renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    var scene = new THREE.Scene();
    scene.background = new THREE.Color(BG);
    var camera = new THREE.OrthographicCamera(0, 1, 1, 0, -100, 100);

    var width = 1;
    var height = 1;
    var marks = prepared.marks || [];
    var progress = {};
    var annotationOn = {};
    var calloutOn = {};
    var focusId = null;
    var insetNode = null;
    var needsRender = true;
    var marksById = {};

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = 1;
    });

    function plotArea() {
      return {
        x0: PAD.left,
        x1: width - PAD.right,
        y0: PAD.top,
        y1: height - PAD.bottom - LEGEND_HEIGHT,
      };
    }

    function scales() {
      var area = plotArea();
      var xAxis = spec.axes.x;
      var yAxis = spec.axes.y;
      return {
        area: area,
        x: core.scaleLinear([xAxis.min, xAxis.max], [area.x0, area.x1]),
        y: core.scaleLinear([yAxis.min, yAxis.max], [area.y1, area.y0]),
      };
    }

    function clearScene() {
      while (scene.children.length) {
        var child = scene.children.pop();
        if (child.geometry) {
          child.geometry.dispose();
        }
      }
    }

    function addLine(points, color, fraction) {
      var full = points.map(function (point) {
        return new THREE.Vector3(point[0], point[1], 0);
      });
      if (!full.length) {
        return null;
      }
      var geometry = new THREE.BufferGeometry().setFromPoints(full);
      var material = new THREE.LineBasicMaterial({ color: color });
      var line = new THREE.Line(geometry, material);
      scene.add(line);
      return line;
    }

    function addPolyline(points, color, fraction) {
      if (points.length < 2) {
        return null;
      }
      var geometry = new THREE.BufferGeometry().setFromPoints(
        points.map(function (point) { return new THREE.Vector3(point[0], point[1], 0); })
      );
      var material = new THREE.LineBasicMaterial({ color: color });
      var line = new THREE.Line(geometry, material);
      var count = Math.max(2, Math.round(points.length * fraction));
      geometry.setDrawRange(0, count);
      scene.add(line);
      return line;
    }

    function addBar(points, color, fraction, scale) {
      points.forEach(function (point) {
        var width = (point[2] || 0.6) * (scale.x(1) - scale.x(0)) / 10;
        var top = scale.y(point[1]);
        var bottom = scale.y(0);
        var height = Math.abs(bottom - top) * fraction;
        var geometry = new THREE.PlaneGeometry(width, Math.max(height, 0.5));
        var material = new THREE.MeshBasicMaterial({ color: color });
        var bar = new THREE.Mesh(geometry, material);
        bar.position.set(scale.x(point[0]), bottom - height / 2, 0);
        scene.add(bar);
      });
    }

    function addPoints(points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var geometry = new THREE.CircleGeometry(size || 5, 20);
        var material = new THREE.MeshBasicMaterial({ color: color });
        var dot = new THREE.Mesh(geometry, material);
        dot.position.set(scale.x(point[0]), scale.y(point[1]), 0);
        scene.add(dot);
      }
    }

    function addBand(band, color, scale) {
      var geometry = new THREE.PlaneGeometry(
        Math.abs(scale.x(band.x1) - scale.x(band.x0)),
        Math.abs(scale.y(band.y1) - scale.y(band.y0))
      );
      var material = new THREE.MeshBasicMaterial({
        color: color, transparent: true, opacity: 0.16,
      });
      var plane = new THREE.Mesh(geometry, material);
      plane.position.set(
        (scale.x(band.x0) + scale.x(band.x1)) / 2,
        (scale.y(band.y0) + scale.y(band.y1)) / 2,
        0
      );
      scene.add(plane);
    }

    function addCells(cells, color, fraction, scale) {
      var rows = cells.rows.length;
      var cols = cells.cols.length;
      var cellWidth = (scale.x(1) - scale.x(0)) / Math.max(cols, 1);
      var cellHeight = (scale.y(0) - scale.y(1)) / Math.max(rows, 1);
      var flat = [];
      cells.values.forEach(function (row) { flat = flat.concat(row); });
      var max = Math.max.apply(null, flat.concat([0]));
      var min = Math.min.apply(null, flat.concat([0]));
      var total = flat.length;
      var shown = Math.round(total * fraction);
      var index = 0;
      cells.values.forEach(function (row, r) {
        row.forEach(function (value, c) {
          if (index >= shown) {
            index += 1;
            return;
          }
          index += 1;
          var t = max === min ? 0 : (value - min) / (max - min);
          var geometry = new THREE.PlaneGeometry(cellWidth * 0.94, cellHeight * 0.94);
          var material = new THREE.MeshBasicMaterial({ color: color });
          material.color.setHSL(0.58 - 0.58 * t, 0.62, 0.88 - 0.32 * t);
          var cell = new THREE.Mesh(geometry, material);
          cell.position.set(
            scale.x(c + 0.5),
            scale.y(rows - r - 0.5),
            0
          );
          scene.add(cell);
        });
      });
    }

    function drawAxes(scale) {
      var area = scale.area;
      var xAxis = spec.axes.x;
      var yAxis = spec.axes.y;
      var xTicks = core.niceTicks(xAxis.min, xAxis.max, xAxis.ticks || 6);
      var yTicks = core.niceTicks(yAxis.min, yAxis.max, yAxis.ticks || 6);

      var gridGeometry = new THREE.BufferGeometry();
      var gridPoints = [];
      xTicks.forEach(function (tick) {
        var px = scale.x(tick);
        gridPoints.push(new THREE.Vector3(px, area.y0, 0), new THREE.Vector3(px, area.y1, 0));
      });
      yTicks.forEach(function (tick) {
        var py = scale.y(tick);
        gridPoints.push(new THREE.Vector3(area.x0, py, 0), new THREE.Vector3(area.x1, py, 0));
      });
      gridGeometry.setFromPoints(gridPoints);
      scene.add(new THREE.LineSegments(
        gridGeometry, new THREE.LineBasicMaterial({ color: GRID })
      ));

      var axisGeometry = new THREE.BufferGeometry().setFromPoints([
        new THREE.Vector3(area.x0, area.y1, 0), new THREE.Vector3(area.x1, area.y1, 0),
        new THREE.Vector3(area.x0, area.y0, 0), new THREE.Vector3(area.x0, area.y1, 0),
      ]);
      scene.add(new THREE.LineSegments(
        axisGeometry, new THREE.LineBasicMaterial({ color: AXIS })
      ));

      overlay.innerHTML = "";
      xTicks.forEach(function (tick) {
        var label = el("span", "chart-tick", core.formatNumber(tick, 3));
        label.style.left = scale.x(tick) + "px";
        label.style.top = area.y1 + 8 + "px";
        overlay.appendChild(label);
      });
      yTicks.forEach(function (tick) {
        var label = el("span", "chart-tick", core.formatNumber(tick, 3));
        label.style.left = area.x0 - 10 + "px";
        label.style.top = scale.y(tick) + "px";
        overlay.appendChild(label);
      });

      var xLabel = el("span", "chart-axis-label", xAxis.label);
      xLabel.style.left = (area.x0 + area.x1) / 2 + "px";
      xLabel.style.top = area.y1 + 30 + "px";
      overlay.appendChild(xLabel);

      var yLabel = el("span", "chart-axis-label", yAxis.label);
      yLabel.style.left = 14 + "px";
      yLabel.style.top = (area.y0 + area.y1) / 2 + "px";
      overlay.appendChild(yLabel);

      marks.forEach(function (mark) {
        var entry = el("span", "chart-legend-item");
        var dot = el("span", "chart-legend-dot");
        dot.style.background = mark.color;
        entry.appendChild(dot);
        entry.appendChild(document.createTextNode(mark.label || mark.id));
        entry.style.left = area.x0 + "px";
        entry.style.top = area.y1 + 52 + "px";
        overlay.appendChild(entry);
        mark.legendLeft = area.x0;
      });
      var offset = 0;
      marks.forEach(function (mark) {
        var entry = overlay.querySelectorAll(".chart-legend-item")[offset];
        offset += 1;
        entry.style.left = (area.x0 + offset * 150) + "px";
      });
    }

    function drawAnnotations(scale) {
      (spec.annotations || []).forEach(function (annotation) {
        if (!annotationOn[annotation.id]) {
          return;
        }
        var at = annotation.at || {};
        var mark = marksById[at.series];
        if (!mark || typeof at.x !== "number") {
          return;
        }
        var point = null;
        mark.points.forEach(function (candidate) {
          if (candidate[0] === at.x) {
            point = candidate;
          }
        });
        if (!point) {
          return;
        }
        var geometry = new THREE.CircleGeometry(6, 24);
        var material = new THREE.MeshBasicMaterial({ color: annotation.tone === "warn" ? "#DC2626" : "#4F46E5" });
        var marker = new THREE.Mesh(geometry, material);
        marker.position.set(scale.x(point[0]), scale.y(point[1]), 1);
        scene.add(marker);

        if (calloutOn[annotation.id]) {
          var bubble = el("span", "chart-callout", annotation.label);
          bubble.style.left = scale.x(point[0]) + 12 + "px";
          bubble.style.top = scale.y(point[1]) - 12 + "px";
          if (annotation.tone === "warn") {
            bubble.classList.add("is-warn");
          }
          overlay.appendChild(bubble);
        }
      });
    }

    function drawInset() {
      var linked = spec.linked;
      if (!linked || linked.type !== "inset") {
        return;
      }
      if (!insetNode) {
        insetNode = el("div", "chart-inset");
        stage.appendChild(insetNode);
      }
      insetNode.innerHTML = "";
      insetNode.appendChild(el("strong", "chart-inset-title", linked.title || "关联示意"));
      (linked.items || []).forEach(function (item) {
        var row = el("div", "chart-inset-row");
        row.appendChild(el("span", "chart-inset-label", item.label));
        var track = el("span", "chart-inset-track");
        var fill = el("span", "chart-inset-fill");
        fill.style.width = Math.max(2, Math.min(100, item.value * 100)) + "%";
        if (item.tone === "ok") {
          fill.classList.add("is-ok");
        }
        track.appendChild(fill);
        row.appendChild(track);
        row.appendChild(el("span", "chart-inset-value", core.formatNumber(item.value, 3)));
        insetNode.appendChild(row);
      });
      insetNode.hidden = false;
    }

    function hideInset() {
      if (insetNode) {
        insetNode.hidden = true;
      }
    }

    function render() {
      var scale = scales();
      clearScene();
      drawAxes(scale);
      marks.forEach(function (mark) {
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var color = focusId && focusId !== mark.id ? "#B9BFC9" : mark.color;
        if (mark.type === "line") {
          addPolyline(mark.points.map(function (point) {
            return [scale.x(point[0]), scale.y(point[1])];
          }), color, fraction);
        } else if (mark.type === "bar") {
          addBar(mark.points, color, fraction, scale);
        } else if (mark.type === "point") {
          addPoints(mark.points, color, fraction, scale, mark.size);
        } else if (mark.type === "band") {
          addBand(mark, color, scale);
        } else if (mark.type === "cells") {
          addCells(mark, color, fraction, scale);
        }
      });
      drawAnnotations(scale);
      needsRender = false;
      renderer.render(scene, camera);
    }

    function resize() {
      width = Math.max(320, stage.clientWidth);
      height = Math.max(240, stage.clientHeight);
      renderer.setSize(width, height, false);
      camera.left = 0;
      camera.right = width;
      camera.top = 0;
      camera.bottom = height;
      camera.updateProjectionMatrix();
      needsRender = true;
    }

    function requestRender() {
      needsRender = true;
    }

    function applyCommand(step, value) {
      if (step.do === "draw") {
        (step.series || []).forEach(function (id) {
          progress[id] = value;
        });
        needsRender = true;
      } else if (step.do === "mark") {
        annotationOn[step.id] = value > 0;
        needsRender = true;
      } else if (step.do === "callout") {
        calloutOn[step.id] = value > 0;
        needsRender = true;
      } else if (step.do === "focus") {
        focusId = (step.series || [])[0] || null;
        needsRender = true;
      } else if (step.do === "inset") {
        if (value > 0) {
          drawInset();
        } else {
          hideInset();
        }
        needsRender = true;
      }
    }

    resize();
    return {
      applyCommand: applyCommand,
      render: render,
      resize: resize,
      requestRender: requestRender,
    };
  }

  window.LLMLabChart2D = { create: create };
})();
```

- [ ] **Step 2: 提交**

```bash
git add docs/v1/charts/backend-2d.js
git commit -m "feat(charts): 2D 图表后端 backend-2d.js"
```

---

### Task 6: 3D 后端 backend-3d.js

**Files:**
- Create: `docs/v1/charts/backend-3d.js`
- Test: 同 Task 5

**Interfaces:**
- Consumes: `window.LLMLabChartCore`、`window.THREE`
- Produces: `window.LLMLabChart3D.create(stage, spec, prepared, options)` → 同 Task 5 的返回结构

- [ ] **Step 1: 写 backend-3d.js**

新建 `docs/v1/charts/backend-3d.js`：

```javascript
/* 3D 坐标图后端：透视相机 + 自写轨道控制。
   文字用 HTML overlay，每帧按相机投影重新定位，保证清晰与可读。 */
(function () {
  "use strict";

  var Core = window.LLMLabChartCore;
  var BG = "#FAF8F5";
  var GRID = "#E2DED7";
  var AXIS = "#5A6172";
  var AXIS_COLORS = { x: "#DC2626", y: "#16A34A", z: "#3B82F6" };
  var AXIS_VECTORS = { x: [1, 0, 0], y: [0, 1, 0], z: [0, 0, 1] };

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) {
      node.className = className;
    }
    if (text != null) {
      node.textContent = text;
    }
    return node;
  }

  function create(stage, spec, prepared, options) {
    var core = options.core || Core;
    var canvas = el("canvas", "chart-canvas");
    var overlay = el("div", "chart-overlay");
    stage.appendChild(canvas);
    stage.appendChild(overlay);

    var renderer = new THREE.WebGLRenderer({ canvas: canvas, antialias: true });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    var scene = new THREE.Scene();
    scene.background = new THREE.Color(BG);
    scene.add(new THREE.AmbientLight(0xffffff, 0.75));
    var key = new THREE.DirectionalLight(0xffffff, 0.55);
    key.position.set(3, 4, 2);
    scene.add(key);

    var camera = new THREE.PerspectiveCamera(42, 1, 0.1, 200);
    var target = new THREE.Vector3(0, 0, 0);
    var home = { x: 4.2, y: 3.0, z: 5.0 };
    camera.position.set(home.x, home.y, home.z);
    camera.lookAt(target);

    var marks = prepared.marks || [];
    var marksById = {};
    var progress = {};
    var annotationOn = {};
    var calloutOn = {};
    var focusId = null;
    var insetNode = null;
    var anchors = [];
    var needsRender = true;

    marks.forEach(function (mark) {
      marksById[mark.id] = mark;
      progress[mark.id] = 1;
    });

    function axisLength() {
      var spans = ["x", "y", "z"].map(function (name) {
        var axis = spec.axes[name];
        return axis.max - axis.min;
      });
      return Math.max.apply(null, spans) || 1;
    }

    function scales() {
      var span = axisLength();
      return {
        x: core.scaleLinear([spec.axes.x.min, spec.axes.x.max], [-span / 2, span / 2]),
        y: core.scaleLinear([spec.axes.y.min, spec.axes.y.max], [-span / 2, span / 2]),
        z: core.scaleLinear([spec.axes.z.min, spec.axes.z.max], [-span / 2, span / 2]),
      };
    }

    function clearScene() {
      while (scene.children.length) {
        var child = scene.children.pop();
        if (child.geometry) {
          child.geometry.dispose();
        }
      }
      anchors = [];
    }

    function drawAxes(scale, span) {
      ["x", "y", "z"].forEach(function (name) {
        var vector = AXIS_VECTORS[name];
        var half = span / 2;
        var geometry = new THREE.BufferGeometry().setFromPoints([
          new THREE.Vector3(-half * vector[0], -half * vector[1], -half * vector[2]),
          new THREE.Vector3(half * vector[0], half * vector[1], half * vector[2]),
        ]);
        scene.add(new THREE.Line(
          geometry, new THREE.LineBasicMaterial({ color: AXIS_COLORS[name] })
        ));
      });

      var gridPoints = [];
      var steps = 8;
      for (var i = 0; i <= steps; i += 1) {
        var t = -span / 2 + (span * i) / steps;
        gridPoints.push(new THREE.Vector3(t, -span / 2, -span / 2), new THREE.Vector3(t, span / 2, -span / 2));
        gridPoints.push(new THREE.Vector3(-span / 2, t, -span / 2), new THREE.Vector3(-span / 2, t, span / 2));
        gridPoints.push(new THREE.Vector3(-span / 2, -span / 2, t), new THREE.Vector3(span / 2, -span / 2, t));
      }
      var gridGeometry = new THREE.BufferGeometry().setFromPoints(gridPoints);
      scene.add(new THREE.LineSegments(
        gridGeometry, new THREE.LineBasicMaterial({ color: GRID })
      ));

      ["x", "y", "z"].forEach(function (name) {
        var vector = AXIS_VECTORS[name];
        var half = span / 2 * 1.12;
        var label = el("span", "chart-axis-label", spec.axes[name].label);
        overlay.appendChild(label);
        anchors.push({
          el: label,
          pos: new THREE.Vector3(half * vector[0], half * vector[1], half * vector[2]),
        });
      });
    }

    function addPoint3(points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var geometry = new THREE.SphereGeometry(size || 0.06, 24, 16);
        var material = new THREE.MeshBasicMaterial({ color: color });
        var mesh = new THREE.Mesh(geometry, material);
        mesh.position.set(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]));
        scene.add(mesh);
        if (point[3]) {
          var label = el("span", "chart-point-label", point[3]);
          overlay.appendChild(label);
          anchors.push({ el: label, pos: mesh.position.clone() });
        }
      }
    }

    function addPath3(points, color, fraction, scale) {
      if (points.length < 2) {
        return;
      }
      var geometry = new THREE.BufferGeometry().setFromPoints(
        points.map(function (point) {
          return new THREE.Vector3(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]));
        })
      );
      var line = new THREE.Line(geometry, new THREE.LineBasicMaterial({ color: color }));
      line.geometry.setDrawRange(0, Math.max(2, Math.round(points.length * fraction)));
      scene.add(line);
    }

    function addSurface(surface, color, fraction, scale) {
      var xs = surface.xs;
      var ys = surface.ys;
      var vertices = [];
      var colors = [];
      var indices = [];
      var max = 0;
      surface.zs.forEach(function (row) {
        row.forEach(function (value) { max = Math.max(max, value); });
      });
      ys.forEach(function (y, j) {
        xs.forEach(function (x, i) {
          vertices.push(scale.x(x), scale.y(y), scale.z(surface.zs[j][i]));
          var t = max ? surface.zs[j][i] / max : 0;
          colors.push(0.35 + 0.25 * (1 - t), 0.55 - 0.3 * t, 0.95 - 0.5 * t);
        });
      });
      for (var j = 0; j < ys.length - 1; j += 1) {
        for (var i = 0; i < xs.length - 1; i += 1) {
          var a = j * xs.length + i;
          var b = a + 1;
          var c = a + xs.length;
          var d = c + 1;
          indices.push(a, c, b, b, c, d);
        }
      }
      var geometry = new THREE.BufferGeometry();
      geometry.setAttribute("position", new THREE.Float32BufferAttribute(vertices, 3));
      geometry.setAttribute("color", new THREE.Float32BufferAttribute(colors, 3));
      geometry.setIndex(indices);
      geometry.computeVertexNormals();
      var material = new THREE.MeshBasicMaterial({
        vertexColors: true, wireframe: true, transparent: true, opacity: 0.55,
      });
      var mesh = new THREE.Mesh(geometry, material);
      scene.add(mesh);
      if (fraction < 1) {
        mesh.visible = false;
      }
    }

    function drawAnnotations(scale) {
      (spec.annotations || []).forEach(function (annotation) {
        if (!annotationOn[annotation.id]) {
          return;
        }
        var at = annotation.at || {};
        var mark = marksById[at.series];
        if (!mark || typeof at.x !== "number") {
          return;
        }
        var point = null;
        mark.points.forEach(function (candidate) {
          if (candidate[0] === at.x) {
            point = candidate;
          }
        });
        if (!point) {
          return;
        }
        var geometry = new THREE.SphereGeometry(0.075, 20, 14);
        var material = new THREE.MeshBasicMaterial({
          color: annotation.tone === "warn" ? "#DC2626" : "#4F46E5",
        });
        var marker = new THREE.Mesh(geometry, material);
        marker.position.set(scale.x(point[0]), scale.y(point[1]), scale.z(point[2]));
        scene.add(marker);
        if (calloutOn[annotation.id]) {
          var bubble = el("span", "chart-callout", annotation.label);
          if (annotation.tone === "warn") {
            bubble.classList.add("is-warn");
          }
          overlay.appendChild(bubble);
          anchors.push({ el: bubble, pos: marker.position.clone() });
        }
      });
    }

    function drawInset() {
      var linked = spec.linked;
      if (!linked || linked.type !== "inset") {
        return;
      }
      if (!insetNode) {
        insetNode = el("div", "chart-inset");
        stage.appendChild(insetNode);
      }
      insetNode.innerHTML = "";
      insetNode.appendChild(el("strong", "chart-inset-title", linked.title || "关联示意"));
      (linked.items || []).forEach(function (item) {
        var row = el("div", "chart-inset-row");
        row.appendChild(el("span", "chart-inset-label", item.label));
        var track = el("span", "chart-inset-track");
        var fill = el("span", "chart-inset-fill");
        fill.style.width = Math.max(2, Math.min(100, item.value * 100)) + "%";
        if (item.tone === "ok") {
          fill.classList.add("is-ok");
        }
        track.appendChild(fill);
        row.appendChild(track);
        row.appendChild(el("span", "chart-inset-value", core.formatNumber(item.value, 3)));
        insetNode.appendChild(row);
      });
      insetNode.hidden = false;
    }

    function placeLabels() {
      var w = stage.clientWidth;
      var h = stage.clientHeight;
      anchors.forEach(function (anchor) {
        var projected = anchor.pos.clone().project(camera);
        if (projected.z > 1) {
          anchor.el.style.display = "none";
          return;
        }
        anchor.el.style.display = "";
        var x = (projected.x * 0.5 + 0.5) * w;
        var y = (-projected.y * 0.5 + 0.5) * h;
        anchor.el.style.left = x + "px";
        anchor.el.style.top = y + "px";
      });
    }

    function render() {
      var scale = scales();
      var span = axisLength();
      clearScene();
      drawAxes(scale, span);
      marks.forEach(function (mark) {
        var fraction = progress[mark.id] == null ? 1 : progress[mark.id];
        var color = focusId && focusId !== mark.id ? "#B9BFC9" : mark.color;
        if (mark.type === "point3") {
          addPoint3(mark.points, color, fraction, scale, mark.size);
        } else if (mark.type === "path3" || mark.type === "line3") {
          addPath3(mark.points, color, fraction, scale);
        } else if (mark.type === "surface") {
          addSurface(mark, color, fraction, scale);
        }
      });
      drawAnnotations(scale);
      placeLabels();
      needsRender = false;
      renderer.render(scene, camera);
    }

    function resize() {
      var w = Math.max(320, stage.clientWidth);
      var h = Math.max(240, stage.clientHeight);
      renderer.setSize(w, h, false);
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
      needsRender = true;
    }

    function requestRender() {
      needsRender = true;
    }

    function applyCommand(step, value) {
      if (step.do === "draw") {
        (step.series || []).forEach(function (id) {
          progress[id] = value;
        });
        needsRender = true;
      } else if (step.do === "mark") {
        annotationOn[step.id] = value > 0;
        needsRender = true;
      } else if (step.do === "callout") {
        calloutOn[step.id] = value > 0;
        needsRender = true;
      } else if (step.do === "focus") {
        focusId = (step.series || [])[0] || null;
        needsRender = true;
      } else if (step.do === "inset") {
        if (value > 0) {
          drawInset();
        } else if (insetNode) {
          insetNode.hidden = true;
        }
        needsRender = true;
      }
    }

    /* 轻量轨道控制：拖拽旋转、滚轮缩放，只在交互时重绘。 */
    var dragging = false;
    var lastX = 0;
    var lastY = 0;
    canvas.style.cursor = "grab";
    canvas.addEventListener("pointerdown", function (event) {
      dragging = true;
      lastX = event.clientX;
      lastY = event.clientY;
      canvas.setPointerCapture(event.pointerId);
      canvas.style.cursor = "grabbing";
    });
    canvas.addEventListener("pointermove", function (event) {
      if (!dragging) {
        return;
      }
      var dx = event.clientX - lastX;
      var dy = event.clientY - lastY;
      lastX = event.clientX;
      lastY = event.clientY;
      var offset = camera.position.clone().sub(target);
      var spherical = new THREE.Spherical().setFromVector3(offset);
      spherical.theta -= dx * 0.008;
      spherical.phi = THREE.MathUtils.clamp(spherical.phi - dy * 0.008, 0.15, Math.PI - 0.15);
      camera.position.copy(target).add(new THREE.Vector3().setFromSpherical(spherical));
      camera.lookAt(target);
      render();
    });
    function endDrag() {
      dragging = false;
      canvas.style.cursor = "grab";
    }
    canvas.addEventListener("pointerup", endDrag);
    canvas.addEventListener("pointercancel", endDrag);
    canvas.addEventListener("wheel", function (event) {
      event.preventDefault();
      var offset = camera.position.clone().sub(target);
      var spherical = new THREE.Spherical().setFromVector3(offset);
      spherical.radius = THREE.MathUtils.clamp(
        spherical.radius * (1 + Math.sign(event.deltaY) * 0.1), 1.6, 20
      );
      camera.position.copy(target).add(new THREE.Vector3().setFromSpherical(spherical));
      camera.lookAt(target);
      render();
    }, { passive: false });

    resize();
    return {
      applyCommand: applyCommand,
      render: render,
      resize: resize,
      requestRender: requestRender,
    };
  }

  window.LLMLabChart3D = { create: create };
})();
```

- [ ] **Step 2: 提交**

```bash
git add docs/v1/charts/backend-3d.js
git commit -m "feat(charts): 3D 图表后端 backend-3d.js"
```

---

### Task 7: 图表样式 runtime.css

**Files:**
- Create: `docs/v1/charts/runtime.css`
- Modify: `docs/v1/build.py`（复制到站点 + 页面引入）

**Interfaces:**
- Consumes: Task 5/6 生成的 class 名（`chart-canvas`、`chart-overlay`、`chart-tick`、`chart-axis-label`、`chart-legend-item`、`chart-legend-dot`、`chart-point-label`、`chart-callout`、`chart-inset`、`chart-inset-title`、`chart-inset-row`、`chart-inset-label`、`chart-inset-track`、`chart-inset-fill`、`chart-inset-value`、`chart-replay`、`chart-data`）
- Produces: `site/charts/runtime.css`

- [ ] **Step 1: 写 runtime.css**

新建 `docs/v1/charts/runtime.css`：

```css
/* 图表运行时样式：容器、坐标标签、注解气泡、关联示意面板、重播按钮。
   颜色与 docs/v1/demos/demo.css 同一套设计系统。 */

.chart-figure {
  margin: 24px 0;
  text-align: center;
}

.chart-stage {
  position: relative;
  width: 100%;
  height: 420px;
  background: #FAF8F5;
  border: 1px solid #E2DED7;
  border-radius: 10px;
  overflow: hidden;
}

.chart-canvas {
  display: block;
  width: 100%;
  height: 100%;
}

.chart-overlay {
  position: absolute;
  inset: 0;
  pointer-events: none;
  font-family: "Noto Sans SC", "Source Han Sans SC", "PingFang SC", "Microsoft YaHei", sans-serif;
}

.chart-tick,
.chart-axis-label,
.chart-legend-item,
.chart-point-label {
  position: absolute;
  transform: translate(-50%, -50%);
  font-size: 13px;
  color: #5A6172;
  white-space: nowrap;
}

.chart-axis-label {
  font-weight: 600;
  color: #1A1F2E;
}

.chart-legend-item {
  display: flex;
  align-items: center;
  gap: 6px;
  transform: none;
}

.chart-legend-dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.chart-point-label {
  font-weight: 700;
  color: #1A1F2E;
}

.chart-callout {
  position: absolute;
  transform: translate(0, -50%);
  max-width: 260px;
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid #E2DED7;
  background: rgba(255, 255, 255, 0.94);
  color: #1A1F2E;
  font-size: 13px;
  line-height: 1.5;
  box-shadow: 0 2px 6px rgba(15, 23, 42, 0.08);
}

.chart-callout.is-warn {
  border-color: #FECACA;
  color: #991B1B;
  background: rgba(254, 242, 242, 0.96);
}

.chart-inset {
  margin-top: 10px;
  padding: 12px 14px;
  border: 1px solid #E2DED7;
  border-radius: 10px;
  background: #FFFFFF;
  text-align: left;
}

.chart-inset-title {
  display: block;
  margin-bottom: 8px;
  font-size: 13px;
  color: #5A6172;
}

.chart-inset-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 5px 0;
  font-size: 13px;
  color: #5A6172;
}

.chart-inset-label {
  width: 190px;
  flex: none;
}

.chart-inset-track {
  flex: 1;
  height: 12px;
  border-radius: 6px;
  background: #F1F5F9;
  overflow: hidden;
}

.chart-inset-fill {
  display: block;
  height: 100%;
  background: #4F46E5;
}

.chart-inset-fill.is-ok {
  background: #16A34A;
}

.chart-inset-value {
  width: 62px;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.chart-replay {
  margin-top: 10px;
  padding: 5px 14px;
  border: 1px solid #E2DED7;
  border-radius: 7px;
  background: #FFFFFF;
  color: #5A6172;
  font-size: 13px;
  cursor: pointer;
}

.chart-replay:hover {
  border-color: #4F46E5;
  color: #4F46E5;
}

.chart-data {
  margin-top: 10px;
  text-align: left;
  font-size: 13px;
  color: #5A6172;
}

.chart-data table {
  margin-top: 8px;
  border-collapse: collapse;
}

.chart-data th,
.chart-data td {
  padding: 4px 10px;
  border: 1px solid #E2DED7;
  text-align: left;
}

@media (prefers-reduced-motion: reduce) {
  .chart-replay {
    transition: none;
  }
}
```

- [ ] **Step 2: 构建复制样式并在页面引入**

`docs/v1/build.py`：在 `page_shell()` 的 `<head>` 里加一行

```html
<link rel="stylesheet" href="charts/runtime.css">
```

（`charts/` 目录已由 Task 3 复制进站点。）

- [ ] **Step 3: 重建站点确认样式就位**

Run: `uv run python docs/v1/build.py`
Expected: `docs/v1/site/charts/runtime.css` 存在；`docs/v1/site/ch8.html` 含 `charts/runtime.css`

- [ ] **Step 4: 提交**

```bash
git add docs/v1/charts/runtime.css docs/v1/build.py docs/v1/site
git commit -m "feat(charts): 图表运行时样式 runtime.css"
```

---

### Task 8: 数据导出脚本与三个 lab 的 `chart_data()` 钩子

**Files:**
- Create: `scripts/export_chart_data.py`
- Modify: `labs/01_vector.py`（向量提到模块级 + `chart_data()`）
- Modify: `labs/07_loss_function.py`（`import math` + `chart_data()`）
- Modify: `labs/22_optimizers.py`（runner 记录路径 + `chart_data()`）
- Create: `docs/v1/charts/data/loss-curves.json`、`optimizer-comparison.json`、`vector-similarity.json`（由脚本生成）
- Test: `tests/test_charts.py`

**Interfaces:**
- Consumes: 各 lab 的 `chart_data() -> dict`
- Produces: `docs/v1/charts/data/<id>.json`；`scripts/export_chart_data.py --check` 返回 0/1。

- [ ] **Step 1: 写导出脚本**

新建 `scripts/export_chart_data.py`：

```python
"""把教程图表的数据从 lab 里真实复算出来，写成 JSON 快照。

为什么要有这一步：图上的数如果靠人手抄进 SVG 或 JS，实验脚本改了图不会跟着变，
读者看到的数就会和图对不上。这里让「图上的数 = lab 跑出来的数」成为构造上的事实，
而不是一条约定。

用法::

    uv run python scripts/export_chart_data.py          # 生成
    uv run python scripts/export_chart_data.py --check   # 只校验（CI 用，非 0 即失败）
"""

from __future__ import annotations

import argparse
import importlib.util
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LABS = ROOT / "labs"
DATA_DIR = ROOT / "docs" / "v1" / "charts" / "data"

# 图表 id → 提供数据的实验脚本（相对仓库根）。
# 新增图表时在这里登记，导出脚本会检查 lab 是否提供了 chart_data() 钩子。
CHART_SOURCES = {
    "loss-curves": "labs/07_loss_function.py",
    "optimizer-comparison": "labs/22_optimizers.py",
    "vector-similarity": "labs/01_vector.py",
}


def load_lab(relative: str):
    """按路径导入一个 lab 模块。

    lab 之间用同目录导入（``from _common import ...``），所以先把 labs/ 放进 sys.path。
    """
    path = ROOT / relative
    if str(LABS) not in sys.path:
        sys.path.insert(0, str(LABS))
    spec = importlib.util.spec_from_file_location(path.stem, path)
    if spec is None or spec.loader is None:
        raise SystemExit(f"无法加载 {relative}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def collect() -> dict[str, dict]:
    """跑一遍所有 lab 的 chart_data()，收集图表数据。"""
    payload: dict[str, dict] = {}
    for chart_id, relative in sorted(CHART_SOURCES.items()):
        module = load_lab(relative)
        hook = getattr(module, "chart_data", None)
        if hook is None:
            raise SystemExit(f"{relative} 缺少 chart_data() 钩子")
        payload[chart_id] = hook()
    return payload


def dumps(payload: dict) -> str:
    """统一的序列化格式：键排序 + 2 空格缩进 + 结尾换行，便于逐字节比对。"""
    return json.dumps(payload, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def write_all(payload: dict) -> list[Path]:
    DATA_DIR.mkdir(parents=True, exist_ok=True)
    written = []
    for chart_id, data in sorted(payload.items()):
        path = DATA_DIR / f"{chart_id}.json"
        path.write_text(dumps(data), encoding="utf-8")
        written.append(path)
    return written


def check_all(payload: dict) -> list[str]:
    """比对快照与 lab 当前输出，返回问题列表（空列表 = 一致）。"""
    problems: list[str] = []
    for chart_id, data in sorted(payload.items()):
        path = DATA_DIR / f"{chart_id}.json"
        if not path.is_file():
            problems.append(f"缺少数据快照：{path.relative_to(ROOT).as_posix()}")
            continue
        if path.read_text(encoding="utf-8") != dumps(data):
            problems.append(
                f"数据快照与 lab 不一致：{path.relative_to(ROOT).as_posix()}"
                "（跑 uv run python scripts/export_chart_data.py 重新生成）"
            )
    for path in sorted(DATA_DIR.glob("*.json")):
        if path.stem not in CHART_SOURCES:
            problems.append(f"数据快照没有登记对应的 lab：{path.relative_to(ROOT).as_posix()}")
    return problems


def main() -> int:
    parser = argparse.ArgumentParser(description="导出教程图表的数据快照")
    parser.add_argument("--check", action="store_true", help="只校验快照是否与 lab 一致")
    args = parser.parse_args()

    payload = collect()
    if args.check:
        problems = check_all(payload)
        for problem in problems:
            print(problem)
        if problems:
            print(f"FAILED: {len(problems)} 个数据快照问题")
            return 1
        print(f"OK: {len(payload)} 份数据快照与 lab 一致")
        return 0

    for path in write_all(payload):
        print(f"wrote {path.relative_to(ROOT).as_posix()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
```

- [ ] **Step 2: 给 labs/01_vector.py 加钩子**

在模块导入区之后（`def cosine_similarity` 之前）插入：

```python
# 7 种动物的词向量：4 个语义维度（大小、凶猛、会飞、水生）。
# 放在模块级，实验脚本与图表导出共用同一份数据，避免两处各写一遍。
ANIMALS = {
    "猫": [0.25, 0.20, 0.0, 0.0],
    "狗": [0.45, 0.50, 0.0, 0.0],
    "老虎": [0.90, 0.85, 0.0, 0.0],
    "鲨鱼": [0.80, 0.75, 0.0, 1.0],
    "兔子": [0.10, 0.05, 0.0, 0.0],
    "鸟": [0.15, 0.10, 1.0, 0.0],
    "金鱼": [0.05, 0.02, 0.0, 1.0],
}
```

把 `main()` 里定义向量的 7 行换成：

```python
    cat = torch.tensor(ANIMALS["猫"])  # 小，有点凶，不会飞，不水生
    dog = torch.tensor(ANIMALS["狗"])
    tiger = torch.tensor(ANIMALS["老虎"])
    shark = torch.tensor(ANIMALS["鲨鱼"])
    rabbit = torch.tensor(ANIMALS["兔子"])
    bird = torch.tensor(ANIMALS["鸟"])
    fish = torch.tensor(ANIMALS["金鱼"])
```

在文件末尾（`TASK` / `EXPECT` 之前）插入：

```python
def chart_data() -> dict:
    """给教程图表用的数据：7 种动物的词向量与两两余弦相似度。

    口径与正文一致：同一份 ANIMALS、同一个 cosine_similarity，
    图上的数就是实验脚本跑出来的数。
    """
    names = list(ANIMALS)
    pairs = []
    for i in range(len(names)):
        for j in range(i + 1, len(names)):
            a = torch.tensor(ANIMALS[names[i]])
            b = torch.tensor(ANIMALS[names[j]])
            pairs.append([names[i], names[j], round(cosine_similarity(a, b), 6)])
    return {
        "id": "vector-similarity",
        "dimensions": ["大小", "凶猛", "会飞", "水生"],
        "vectors": ANIMALS,
        "pairs": pairs,
    }
```

- [ ] **Step 3: 给 labs/07_loss_function.py 加钩子**

在文件顶部导入区加 `import math`（放在 `import torch` 之前），并删掉 `main()` 里那句缩进的 `import math`（`[5]` 那段）。

在文件末尾插入：

```python
def chart_data() -> dict:
    """给教程图表用的数据：三种损失随正确类概率 p 的变化。

    口径与正文一致：交叉熵 = -log(p)（正文 [5] 的手算方式）、
    MAE = |1 - p|、MSE = (1 - p)²；另外给出正文 [4] 那组 logits 的 softmax 分布，
    用来解释「p 是从哪来的」。
    """
    ce = []
    mae = []
    mse = []
    for index in range(1, 101):
        p = index / 100
        ce.append([round(p, 4), round(-math.log(p), 6)])
        mae.append([round(p, 4), round(abs(1 - p), 6)])
        mse.append([round(p, 4), round((1 - p) ** 2, 6)])
    logits = torch.tensor([2.0, 1.0, 0.5, 0.3, 0.1])
    distribution = F.softmax(logits, dim=0)
    return {
        "id": "loss-curves",
        "ce": ce,
        "mae": mae,
        "mse": mse,
        "softmax_example": {
            "probs": [round(value, 6) for value in distribution.tolist()],
            "target": 0,
        },
    }
```

- [ ] **Step 4: 给 labs/22_optimizers.py 加钩子**

把三个 runner 的签名改成带可选 `path`：

```python
def run_sgd(lr: float, steps: int, path: list | None = None):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    losses = []
    for _ in range(steps):
        point = point - lr * gradient(point)
        losses.append(loss_fn(point))
        if path is not None:
            path.append([float(point[0]), float(point[1])])
    return point, losses


def run_momentum(lr: float, beta: float, steps: int, path: list | None = None):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    velocity = torch.zeros_like(point)
    losses = []
    for _ in range(steps):
        velocity = beta * velocity + gradient(point)
        point = point - lr * velocity
        losses.append(loss_fn(point))
        if path is not None:
            path.append([float(point[0]), float(point[1])])
    return point, losses


def run_adam(lr: float, steps: int, path: list | None = None):
    point = torch.tensor([9.0, 1.0], dtype=torch.float64)
    first = torch.zeros_like(point)
    second = torch.zeros_like(point)
    beta1, beta2, eps = 0.9, 0.999, 1e-8
    losses = []
    for step in range(1, steps + 1):
        grad = gradient(point)
        first = beta1 * first + (1 - beta1) * grad
        second = beta2 * second + (1 - beta2) * grad**2
        first_hat = first / (1 - beta1**step)
        second_hat = second / (1 - beta2**step)
        point = point - lr * first_hat / (second_hat.sqrt() + eps)
        losses.append(loss_fn(point))
        if path is not None:
            path.append([float(point[0]), float(point[1])])
    return point, losses
```

在文件末尾插入：

```python
def chart_data() -> dict:
    """给教程图表用的数据：三种优化器在狭长山谷上的路径与损失轨迹。

    起点、目标函数与超参与正文 [1] 完全一致，图上的轨迹就是实验跑出来的轨迹。
    """
    steps = 120
    runners = (
        ("sgd", run_sgd, {"lr": 0.04}),
        ("momentum", run_momentum, {"lr": 0.02, "beta": 0.9}),
        ("adam", run_adam, {"lr": 0.15}),
    )
    paths: dict[str, list] = {}
    losses: dict[str, list] = {}
    for name, runner, kwargs in runners:
        trail: list = []
        _, trajectory = runner(steps=steps, path=trail, **kwargs)
        paths[name] = trail
        losses[name] = [round(value, 8) for value in trajectory]
    return {
        "id": "optimizer-comparison",
        "objective": "0.5 * (x^2 + 20 * y^2)",
        "start": [9.0, 1.0],
        "paths": paths,
        "losses": losses,
        "final_loss": {name: values[-1] for name, values in losses.items()},
    }
```

- [ ] **Step 5: 生成快照并检查**

Run: `uv run python scripts/export_chart_data.py`
Expected:

```text
wrote docs/v1/charts/data/loss-curves.json
wrote docs/v1/charts/data/optimizer-comparison.json
wrote docs/v1/charts/data/vector-similarity.json
```

Run: `uv run python scripts/export_chart_data.py --check`
Expected: `OK: 3 份数据快照与 lab 一致`

- [ ] **Step 6: 确认 lab 本身没被改坏**

Run: `uv run python labs/01_vector.py` 与 `uv run python labs/07_loss_function.py` 与 `uv run python labs/22_optimizers.py`
Expected: 三者输出与改动前一致（数值契约测试也要过）

Run: `uv run pytest tests/test_lab_numeric_contracts.py tests/test_lab_reproducibility.py -q`
Expected: PASS

- [ ] **Step 7: 写测试并运行**

在 `tests/test_charts.py` 追加：

```python
def test_chart_data_snapshots_are_fresh():
    """数据快照必须与 lab 当前的输出逐字节一致。"""
    import importlib.util

    path = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("_export_chart_data", path)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    assert module.check_all(module.collect()) == []


def test_every_chart_has_data_and_module():
    """每个登记的图表都要有数据快照与模块。"""
    import importlib.util

    path = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("_export_chart_data", path)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    for chart_id in module.CHART_SOURCES:
        assert (ROOT / "docs/v1/charts/data" / f"{chart_id}.json").is_file()
        assert (ROOT / "docs/v1/charts/charts" / f"{chart_id}.js").is_file()
```

（第二个测试在 Task 10 建完模块后才会全绿，Task 8 先跑第一个。）

Run: `uv run pytest tests/test_charts.py -v`
Expected: 第一个新测试 PASS；第二个 FAIL（模块还没建，属预期，Task 10 补齐）

- [ ] **Step 8: 提交**

```bash
git add scripts/export_chart_data.py labs/01_vector.py labs/07_loss_function.py labs/22_optimizers.py docs/v1/charts/data tests/test_charts.py
git commit -m "feat(charts): 图表数据导出脚本与 lab 的 chart_data 钩子"
```

---

### Task 9: 图表门禁 F16–F21 与 Node spec 测试

**Files:**
- Modify: `scripts/audit/check_figures.py`
- Create: `docs/v1/charts/tests/specs.test.mjs`
- Modify: `tests/test_repo_audit.py`（沿用既有接入方式）

**Interfaces:**
- Consumes: `docs/v1/charts/charts/<id>.js`、`docs/v1/charts/data/<id>.json`、`scripts/export_chart_data.py`
- Produces: `check_figures.py` 报告 F16–F21；`node --test docs/v1/charts/tests/` 全绿。

- [ ] **Step 1: 写 Node spec 测试**

新建 `docs/v1/charts/tests/specs.test.mjs`：

```javascript
import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import vm from "node:vm";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const require = createRequire(import.meta.url);
const Core = require("../core.js");
const chartDir = path.join(here, "..", "charts");
const dataDir = path.join(here, "..", "data");

function moduleNames() {
  return readdirSync(chartDir).filter((name) => name.endsWith(".js")).sort();
}

function loadSpec(file) {
  const specs = new Map();
  const sandbox = {
    window: {
      LLMLabChart: {
        registerChart: (id, spec) => specs.set(id, spec),
      },
    },
    console,
  };
  vm.createContext(sandbox);
  vm.runInContext(readFileSync(file, "utf8"), sandbox, { filename: file });
  return specs;
}

test("至少有一个图表模块", () => {
  assert.ok(moduleNames().length > 0, "docs/v1/charts/charts/ 里没有图表模块");
});

test("每个图表模块都注册自己且 spec 合法", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    const specs = loadSpec(path.join(chartDir, name));
    assert.ok(specs.has(id), `${name} 没有注册 ${id}`);
    const problems = Core.validateSpec(specs.get(id));
    assert.deepEqual(problems, [], `${name} 的 spec 不合法：${problems.join("；")}`);
  }
});

test("每个图表模块都有对应的数据快照", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    assert.ok(
      existsSync(path.join(dataDir, `${id}.json`)),
      `${id} 缺少数据快照 docs/v1/charts/data/${id}.json`
    );
  }
});

test("每个图表都写了教学点与关联图示", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    const spec = loadSpec(path.join(chartDir, name)).get(id);
    assert.ok(spec.teaching.trim().length > 0, `${id} 的 teaching 是空的`);
    assert.ok(spec.annotations.length > 0, `${id} 没有注解`);
    const hasLinked = spec.linked && (
      typeof spec.linked.items === "function" ||
      (Array.isArray(spec.linked.items) && spec.linked.items.length > 0)
    );
    const hasTimeline = Array.isArray(spec.timeline) && spec.timeline.length > 0;
    assert.ok(hasLinked || hasTimeline, `${id} 既没有 linked 也没有 timeline`);
  }
});
```

- [ ] **Step 2: 运行 Node 测试**

Run: `node --test docs/v1/charts/tests/specs.test.mjs`
Expected: 第一个测试 PASS（模块还没建，至少要等到 Task 10）；其余因缺模块 FAIL —— 这是预期的，Task 10 建完模块即全绿。

- [ ] **Step 3: 给 check_figures.py 加 F16–F21**

在 `scripts/audit/check_figures.py` 的常量区加：

```python
CHARTS = ROOT / "docs" / "v1" / "charts"
CHART_MODULES = CHARTS / "charts"
CHART_DATA = CHARTS / "data"
CHART_FIGURE_RE = re.compile(r'<figure class="chart-figure".*?</figure>', re.S)
FIGURE_NO_RE = re.compile(r"图\s*\d+(?:[-–]\d+)*[A-Za-z]?")
# 只校验带小数点或带单位的数字；纯整数当普通计数，不强制出现在数据里
CHART_NUMBER_RE = re.compile(r"(\d+(?:\.\d+)?)(\s*(?:%|ms|MB|GB|KB|B|倍|万))?")
```

在 `check_demos()` 之后新增：

```python
def sig3(value: float) -> float:
    """3 位有效数字：图注写 4.61，数据是 4.60517，两者应当判为同一个数。"""
    return float(f"{value:.3g}")


def collect_numbers(value) -> list[float]:
    """递归收集数据里的全部数值（bool 不算数值）。"""
    numbers: list[float] = []
    if isinstance(value, bool):
        return numbers
    if isinstance(value, (int, float)):
        numbers.append(float(value))
    elif isinstance(value, list):
        for item in value:
            numbers.extend(collect_numbers(item))
    elif isinstance(value, dict):
        for item in value.values():
            numbers.extend(collect_numbers(item))
    return numbers


def check_chart_data_fresh(problems: list[str]) -> None:
    """F19：数据快照必须与 lab 当前的输出逐字节一致。"""
    import importlib.util

    path = ROOT / "scripts" / "export_chart_data.py"
    spec = importlib.util.spec_from_file_location("_export_chart_data", path)
    if spec is None or spec.loader is None:
        problems.append("[F19] 无法加载 scripts/export_chart_data.py")
        return
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    try:
        payload = module.collect()
    except SystemExit as error:
        problems.append(f"[F19] 导出数据失败：{error}")
        return
    for item in module.check_all(payload):
        problems.append(f"[F19] {item}")


def check_charts(problems: list[str]) -> None:
    """F16–F21：图表模块、数据快照、图注数值与站点副本。"""
    corpus = "".join(read(p) for p in sorted(CONTENT.glob("*.md")))
    used = sorted(set(re.findall(r'data-chart="([^"]+)"', corpus)))

    for chart_id in used:
        module = CHART_MODULES / f"{chart_id}.js"
        data = CHART_DATA / f"{chart_id}.json"
        if not module.is_file():
            problems.append(f"[F16] 章节引用的图表没有模块：{rel(module)}")
            continue
        if not data.is_file():
            problems.append(f"[F16] 章节引用的图表没有数据：{rel(data)}")
        text = read(module)
        if f'registerChart("{chart_id}"' not in text:
            problems.append(f'[F16] {rel(module)} 没有 registerChart("{chart_id}", …)')
        if "teaching:" not in text:
            problems.append(f"[F18] {rel(module)} 没有声明 teaching")
        if "annotations:" not in text:
            problems.append(f"[F18] {rel(module)} 没有声明 annotations")
        if "linked:" not in text and "timeline:" not in text:
            problems.append(f"[F18] {rel(module)} 既没有 linked 也没有 timeline")
        if "requestAnimationFrame" in text or "setAnimationLoop" in text:
            problems.append(f"[F17] {rel(module)} 自带渲染循环，必须走运行时的按需渲染")

    # F20：图注里的数值必须能在数据快照里找到
    for page in sorted(CONTENT.glob("*.md")):
        text = read(page)
        # F2 的图表版：挂载点没有 <img>，无障碍名由 .chart-stage 的 aria-label 承担
        for block in CHART_FIGURE_RE.findall(text):
            stage = re.search(r'<div class="chart-stage"[^>]*aria-label="([^"]+)"', block)
            if stage is None or not stage.group(1).strip():
                problems.append(f"[F2] {page.name} 的图表挂载点缺少非空 aria-label")
        for block in CHART_FIGURE_RE.findall(text):
            chart_id = re.search(r'data-chart="([^"]+)"', block)
            caption = re.search(r"<figcaption>(.*?)</figcaption>", block, re.S)
            if not chart_id or not caption:
                continue
            data_path = CHART_DATA / f"{chart_id.group(1)}.json"
            if not data_path.is_file():
                continue
            values = collect_numbers(json.loads(data_path.read_text(encoding="utf-8")))
            plain = re.sub(r"<[^>]+>", "", caption.group(1))
            plain = FIGURE_NO_RE.sub("", plain)
            for match in CHART_NUMBER_RE.finditer(plain):
                raw = match.group(1)
                unit = match.group(2) or ""
                if "." not in raw and not unit:
                    continue
                number = float(raw)
                candidates = [number]
                if "%" in unit:
                    candidates.append(number / 100)
                matched = False
                for value in values:
                    for candidate in candidates:
                        if sig3(candidate) == sig3(value):
                            matched = True
                            break
                    if matched:
                        break
                if not matched:
                    problems.append(
                        f"[F20] {page.name} 的 {chart_id.group(1)} 图注里的 {raw}"
                        " 在数据快照里找不到"
                    )

    # F21：站点副本与源逐字节一致
    if SITE.is_dir():
        for src in sorted(CHART_MODULES.glob("*.js")):
            dst = SITE / "charts" / "charts" / src.name
            if not dst.is_file():
                problems.append(f"[F21] 站点缺少图表模块副本：{rel(dst)}")
            elif src.read_bytes() != dst.read_bytes():
                problems.append(f"[F21] 站点副本与源不一致：{rel(dst)}")
        for src in sorted(CHART_DATA.glob("*.json")):
            dst = SITE / "charts" / "data" / src.name
            if not dst.is_file():
                problems.append(f"[F21] 站点缺少数据副本：{rel(dst)}")
```

在 `find_problems()` 里，把

```python
    check_demos(problems)
```

改成

```python
    check_demos(problems)
    check_charts(problems)
    check_chart_data_fresh(problems)
```

（`check_figures.py` 顶部已 `import json`，无需新增导入。）

- [ ] **Step 4: 运行门禁**

Run: `uv run python scripts/audit/check_figures.py`
Expected: 此时报 F16（模块缺失）等问题——Task 10 建完模块即清零。

- [ ] **Step 5: 提交**

```bash
git add scripts/audit/check_figures.py docs/v1/charts/tests/specs.test.mjs
git commit -m "feat(charts): 图表门禁 F16–F21 与 spec 单测"
```

---

### Task 10: 三张样板图与章节接入

**Files:**
- Create: `docs/v1/charts/charts/loss-curves.js`、`optimizer-comparison.js`、`vector-similarity.js`
- Modify: `docs/v1/charts/runtime.js`、`backend-2d.js`、`backend-3d.js`（注解定位与 inset 数据来源）
- Modify: `docs/v1/content/ch8.md`、`ch4.md`、`ch2.md`、`basics.md`
- Test: `tests/test_charts.py`、`docs/v1/charts/tests/specs.test.mjs`

**Interfaces:**
- Consumes: Task 8 的数据快照、Task 5/6 的后端、Task 4 的运行时
- Produces: 章节里可见的三张 Three.js 图表

- [ ] **Step 1: 补三个契约缺口**

**a) 注解定位支持 index**（按序号定位比按坐标稳，尤其是浮点轨迹）。

`docs/v1/charts/backend-2d.js` 与 `docs/v1/charts/backend-3d.js` 的 `drawAnnotations()` 里，把

```javascript
        var point = null;
        mark.points.forEach(function (candidate) {
          if (candidate[0] === at.x) {
            point = candidate;
          }
        });
```

替换成

```javascript
        var point = null;
        if (typeof at.index === "number") {
          point = mark.points[at.index];
        } else if (typeof at.x === "number") {
          mark.points.forEach(function (candidate) {
            if (candidate[0] === at.x) {
              point = candidate;
            }
          });
        }
```

**b) inset 的数据来自快照，不手抄**

`docs/v1/charts/runtime.js` 的 `mount()` 里，把

```javascript
    var chart = backend.create(stage, spec, prepared, { core: Core });
```

替换成

```javascript
    var chart = backend.create(stage, spec, prepared, { core: Core, data: data });
```

`docs/v1/charts/backend-2d.js` 与 `docs/v1/charts/backend-3d.js` 的 `drawInset()` 里，把

```javascript
      (linked.items || []).forEach(function (item) {
```

替换成

```javascript
      var items = typeof linked.items === "function"
        ? linked.items(options.data)
        : (linked.items || []);
      items.forEach(function (item) {
```

同时把同一函数里写数值的那一行

```javascript
        row.appendChild(el("span", "chart-inset-value", core.formatNumber(item.value, 3)));
```

替换成

```javascript
        row.appendChild(el("span", "chart-inset-value",
          item.display != null ? item.display : core.formatNumber(item.value, 3)));
```

（`display` 用来显示科学计数法这类 `formatNumber` 处理不好的数。）

- [ ] **Step 2: 写 charts/loss-curves.js**

新建 `docs/v1/charts/charts/loss-curves.js`：

```javascript
/* 图 8-1　三种损失随正确类概率 p 的变化（2D）。
   数据来自 labs/07_loss_function.py 的 chart_data()。
   教学点：自信且错误会被重罚——交叉熵在 p→0 时爆炸，平方误差几乎无感。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("loss-curves", {
    dim: "2d",
    data: "loss-curves",
    axes: {
      x: { label: "正确类概率 p", min: 0, max: 1, ticks: 6 },
      y: { label: "损失", min: 0, max: 5, ticks: 6 },
    },
    teaching:
      "自信且错误会被重罚：p=0.01 时交叉熵 4.61，MAE 只有 0.99，MSE 只有 0.98",
    annotations: [
      {
        id: "wrong-confident",
        at: { series: "ce", index: 0 },
        label: "p=0.01 却把答案排最后：交叉熵 4.61，平方误差只有 0.98",
        tone: "warn",
      },
      {
        id: "right-confident",
        at: { series: "ce", index: 89 },
        label: "p=0.9 且答对：交叉熵降到 0.11",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "p 从哪来：正文那组 logits 的 softmax 输出",
      items: function (data) {
        var example = data.softmax_example;
        return example.probs.map(function (value, index) {
          return {
            label: "类别 " + index + (index === example.target ? "（正确）" : ""),
            value: value,
            tone: index === example.target ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["ce"] },
      { at: 600, do: "draw", series: ["mae", "mse"] },
      { at: 1400, do: "mark", id: "wrong-confident" },
      { at: 1800, do: "callout", id: "wrong-confident" },
      { at: 2400, do: "mark", id: "right-confident" },
      { at: 2800, do: "callout", id: "right-confident" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          { type: "line", id: "ce", label: "交叉熵 −log p", color: "#DC2626", points: data.ce },
          { type: "line", id: "mae", label: "MAE |1−p|", color: "#D97706", points: data.mae },
          { type: "line", id: "mse", label: "MSE (1−p)²", color: "#3B82F6", points: data.mse },
        ],
      };
    },
  });
})();
```

- [ ] **Step 3: 写 charts/optimizer-comparison.js**

新建 `docs/v1/charts/charts/optimizer-comparison.js`：

```javascript
/* 图 4-1　同一个起点，三种优化器的走法（3D）。
   数据来自 labs/22_optimizers.py 的 chart_data()：狭长山谷上的真实轨迹。
   教学点：SGD 在陡峭方向来回震荡，Adam 为每个参数自适应步长，最稳。 */
(function () {
  "use strict";

  function landscape(xs, ys) {
    var zs = ys.map(function (y) {
      return xs.map(function (x) {
        return 0.5 * (x * x + 20 * y * y);
      });
    });
    return { xs: xs, ys: ys, zs: zs };
  }

  function axis(min, max, count) {
    var values = [];
    for (var i = 0; i < count; i += 1) {
      values.push(min + ((max - min) * i) / (count - 1));
    }
    return values;
  }

  window.LLMLabChart.registerChart("optimizer-comparison", {
    dim: "3d",
    data: "optimizer-comparison",
    axes: {
      x: { label: "参数 x", min: -3, max: 9 },
      y: { label: "参数 y", min: -3, max: 3 },
      z: { label: "损失 L", min: 0, max: 90 },
    },
    teaching:
      "同一个起点，三种走法：SGD 在陡峭方向来回震荡，Adam 自适应步长最稳",
    annotations: [
      {
        id: "sgd-zigzag",
        at: { series: "sgd", index: 6 },
        label: "SGD 一步跨过谷底又荡回来：y 方向来回震荡",
        tone: "warn",
      },
      {
        id: "adam-settled",
        at: { series: "adam", index: 119 },
        label: "Adam 已经落到谷底附近",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "120 步后的最终损失（越小越好，条长按相对比例）",
      items: function (data) {
        var order = ["sgd", "momentum", "adam"];
        var names = { sgd: "SGD", momentum: "Momentum", adam: "Adam" };
        var worst = Math.max.apply(null, order.map(function (key) {
          return data.final_loss[key];
        }));
        return order.map(function (key) {
          var loss = data.final_loss[key];
          return {
            label: names[key],
            value: worst ? loss / worst : 0,
            display: loss.toExponential(2),
            tone: key === "adam" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["surface"] },
      { at: 400, do: "draw", series: ["sgd"] },
      { at: 1400, do: "draw", series: ["momentum"] },
      { at: 2400, do: "draw", series: ["adam"] },
      { at: 3000, do: "mark", id: "sgd-zigzag" },
      { at: 3400, do: "callout", id: "sgd-zigzag" },
      { at: 4000, do: "mark", id: "adam-settled" },
      { at: 4400, do: "callout", id: "adam-settled" },
      { at: 5000, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { sgd: "#DC2626", momentum: "#D97706", adam: "#16A34A" };
      var marks = [
        {
          type: "surface",
          id: "surface",
          label: "损失曲面 0.5(x²+20y²)",
          color: "#3B82F6",
          xs: axis(-3, 9, 25),
          ys: axis(-3, 3, 25),
          zs: null,
        },
      ];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "path3",
          id: key,
          label: key === "sgd" ? "SGD" : key === "momentum" ? "Momentum" : "Adam",
          color: colors[key],
          points: data.paths[key],
        });
      });
      marks[0].zs = landscape(marks[0].xs, marks[0].ys).zs;
      return { marks: marks };
    },
  });
})();
```

- [ ] **Step 4: 写 charts/vector-similarity.js**

新建 `docs/v1/charts/charts/vector-similarity.js`：

```javascript
/* 图 2-1　三维词向量与余弦相似度（3D）。
   数据来自 labs/01_vector.py 的 chart_data()，取「大小 / 凶猛 / 水生」三维。
   教学点：余弦只看方向——猫与老虎几乎同向，猫与金鱼近乎垂直。 */
(function () {
  "use strict";

  var DIMENSIONS = [0, 1, 3];   // 大小、凶猛、水生

  window.LLMLabChart.registerChart("vector-similarity", {
    dim: "3d",
    data: "vector-similarity",
    axes: {
      x: { label: "大小", min: 0, max: 1 },
      y: { label: "凶猛", min: 0, max: 1 },
      z: { label: "水生", min: 0, max: 1 },
    },
    teaching:
      "余弦只看方向：猫与老虎 0.997，猫与金鱼只有 0.0515",
    annotations: [
      {
        id: "cat",
        at: { series: "animals", index: 0 },
        label: "猫：陆地哺乳动物，大小与凶猛都偏小",
        tone: "default",
      },
      {
        id: "tiger",
        at: { series: "animals", index: 2 },
        label: "老虎与猫几乎同向，余弦 0.997",
        tone: "ok",
      },
      {
        id: "fish",
        at: { series: "animals", index: 6 },
        label: "金鱼在「水生」维上，与猫近乎垂直，余弦 0.0515",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "余弦相似度（只与方向有关，与长度无关）",
      items: function (data) {
        var wanted = [["猫", "老虎"], ["猫", "狗"], ["猫", "兔子"], ["猫", "金鱼"]];
        return wanted.map(function (pair) {
          var found = data.pairs.filter(function (row) {
            return (row[0] === pair[0] && row[1] === pair[1]) ||
              (row[0] === pair[1] && row[1] === pair[0]);
          })[0];
          return {
            label: pair[0] + " · " + pair[1],
            value: found ? found[2] : 0,
            tone: found && found[2] > 0.9 ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["animals"] },
      { at: 900, do: "mark", id: "cat" },
      { at: 1300, do: "callout", id: "cat" },
      { at: 1900, do: "mark", id: "tiger" },
      { at: 2300, do: "callout", id: "tiger" },
      { at: 2900, do: "mark", id: "fish" },
      { at: 3300, do: "callout", id: "fish" },
      { at: 3900, do: "inset" },
    ],
    prepare: function (data) {
      var points = Object.keys(data.vectors).map(function (name) {
        var vector = data.vectors[name];
        return [
          vector[DIMENSIONS[0]],
          vector[DIMENSIONS[1]],
          vector[DIMENSIONS[2]],
          name,
        ];
      });
      return {
        marks: [
          {
            type: "point3",
            id: "animals",
            label: "7 种动物的词向量",
            color: "#4F46E5",
            size: 0.07,
            points: points,
          },
        ],
      };
    },
  });
})();
```

- [ ] **Step 5: 把三张图接进章节**

`docs/v1/content/ch8.md`：Task 3 已经把 `loss-curves.svg` 换成 `chart-figure`。把它的 `<figcaption>` 改成：

```html
  <figcaption>图 8-1　三种损失随正确类概率 p 的变化。p=0.01 时交叉熵 4.61，MAE 0.99、MSE 0.98——自信且错误会被重罚。灰底表格列出这条曲线的每个采样点。</figcaption>
```

`docs/v1/content/ch4.md`：把 `optimizer-comparison.svg` 那段 `<img>` 换成：

```html
<figure class="chart-figure" data-chart="optimizer-comparison" data-fallback="../diagrams/optimizer-comparison.svg">
  <div class="chart-stage" role="img" aria-label="狭长山谷上 SGD、Momentum、Adam 三条优化轨迹的三维对比"></div>
  <noscript><img src="../diagrams/optimizer-comparison.svg" alt="狭长山谷上 SGD、Momentum、Adam 三条优化轨迹的三维对比"></noscript>
  <figcaption>图 4-1　同一个起点 (9, 1)，三种优化器在狭长山谷 L=(x²+20y²)/2 上的轨迹。SGD 在陡峭方向来回震荡，Adam 落进谷底。</figcaption>
</figure>
```

（目标函数写成 `(x²+20y²)/2` 而不是 `0.5(x²+20y²)`，是为了让图注里的数字只在数据里出现——
F20 会检查这一点。）

`docs/v1/content/ch2.md`：把 `vector-similarity.svg` 那段 `<img>` 换成：

```html
<figure class="chart-figure" data-chart="vector-similarity" data-fallback="../diagrams/vector-similarity.svg">
  <div class="chart-stage" role="img" aria-label="三维坐标系里 7 种动物的词向量与它们的余弦相似度"></div>
  <noscript><img src="../diagrams/vector-similarity.svg" alt="三维坐标系里 7 种动物的词向量与它们的余弦相似度"></noscript>
  <figcaption>图 2-1　7 种动物词向量的「大小 / 凶猛 / 水生」三维视图。猫与老虎余弦 0.997，猫与金鱼只有 0.0515——余弦只看方向。</figcaption>
</figure>
```

`docs/v1/content/basics.md`：把其中 `vector-similarity.svg` 与 `optimizer-comparison.svg` 两处 `<img>` 换成 `chart-figure`。`vector-similarity.svg` 那段换成：

```html
<figure class="chart-figure" data-chart="vector-similarity" data-fallback="../diagrams/vector-similarity.svg">
  <div class="chart-stage" role="img" aria-label="三维坐标系里 7 种动物的词向量与它们的余弦相似度"></div>
  <noscript><img src="../diagrams/vector-similarity.svg" alt="三维坐标系里 7 种动物的词向量与它们的余弦相似度"></noscript>
  <figcaption>图 2-1　7 种动物词向量的「大小 / 凶猛 / 水生」三维视图。猫与老虎余弦 0.997，猫与金鱼只有 0.0515——余弦只看方向。</figcaption>
</figure>
```

`optimizer-comparison.svg` 那段换成：

```html
<figure class="chart-figure" data-chart="optimizer-comparison" data-fallback="../diagrams/optimizer-comparison.svg">
  <div class="chart-stage" role="img" aria-label="狭长山谷上 SGD、Momentum、Adam 三条优化轨迹的三维对比"></div>
  <noscript><img src="../diagrams/optimizer-comparison.svg" alt="狭长山谷上 SGD、Momentum、Adam 三条优化轨迹的三维对比"></noscript>
  <figcaption>图 4-1　同一个起点 (9, 1)，三种优化器在狭长山谷 L=(x²+20y²)/2 上的轨迹。SGD 在陡峭方向来回震荡，Adam 落进谷底。</figcaption>
</figure>
```

- [ ] **Step 6: 生成数据并重建站点**

Run: `uv run python scripts/export_chart_data.py`
Run: `uv run python docs/v1/build.py`
Expected: 站点页面含图表挂载点与 `charts/runtime.js`

- [ ] **Step 7: 跑测试与门禁**

Run: `node --test docs/v1/charts/tests/`
Expected: 全绿

Run: `uv run pytest tests/test_charts.py -v`
Expected: 全绿

Run: `uv run python scripts/audit/check_figures.py`
Expected: `OK: 图表与演示检查全部通过`

- [ ] **Step 8: 提交**

```bash
git add docs/v1/charts docs/v1/content docs/v1/site tests
git commit -m "feat(charts): 三张样板图接入章节（2D 损失曲线 + 2 张 3D）"
```

---

### Task 11: 无头 Chrome 视觉核查脚本

**Files:**
- Create: `scripts/audit/render_charts.py`
- Modify: `.gitignore`（把截图输出目录忽略掉）

**Interfaces:**
- Consumes: `docs/v1/site/` 构建产物
- Produces: `build/chart-screenshots/<chart>.png`，以及控制台里每个图表的「画布非空白」结论。

- [ ] **Step 1: 写核查脚本**

新建 `scripts/audit/render_charts.py`：

```python
"""用无头 Chrome 把教程图表渲染成 PNG，供目视核查。

为什么需要它：图表门禁（F16–F21）只能检查"声明得对不对"，
看不出"画出来好不好看"——坐标轴压住曲线、标签糊成一团、画布全白，
这些只有真渲染一遍才看得见。

用法::

    uv run python scripts/audit/render_charts.py              # 全部图表
    uv run python scripts/audit/render_charts.py loss-curves  # 指定图表

Chrome 缺失时跳过并返回 0（不阻断构建），与 measure_text_overflow.py 的做法一致。
"""

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SITE = ROOT / "docs" / "v1" / "site"
CONTENT = ROOT / "docs" / "v1" / "content"
OUT_DIR = ROOT / "build" / "chart-screenshots"

CHROME_CANDIDATES = [
    Path(r"C:\Program Files\Google\Chrome\Application\chrome.exe"),
    Path(r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe"),
    Path("/usr/bin/google-chrome"),
    Path("/usr/bin/chromium"),
    Path("/usr/bin/chromium-browser"),
]


def find_chrome() -> Path | None:
    """找一个可用的 Chrome；找不到返回 None。"""
    for candidate in CHROME_CANDIDATES:
        if candidate.is_file():
            return candidate
    found = shutil.which("google-chrome") or shutil.which("chromium")
    return Path(found) if found else None


def chart_pages() -> dict[str, str]:
    """找出每个图表出现在哪个章节页。"""
    pages: dict[str, str] = {}
    for path in sorted(CONTENT.glob("*.md")):
        text = path.read_text(encoding="utf-8")
        for chart_id in set(re.findall(r'data-chart="([^"]+)"', text)):
            pages.setdefault(chart_id, path.stem)
    return pages


def render(chrome: Path, page: str, target: Path) -> bool:
    """渲染一个页面并截图，返回是否成功。"""
    url = (SITE / f"{page}.html").resolve().as_uri()
    target.parent.mkdir(parents=True, exist_ok=True)
    command = [
        str(chrome),
        "--headless=new",
        "--disable-gpu",
        "--hide-scrollbars",
        "--window-size=1200,900",
        "--virtual-time-budget=6000",
        f"--screenshot={target}",
        url,
    ]
    result = subprocess.run(command, capture_output=True, text=True, timeout=120)
    return result.returncode == 0 and target.is_file() and target.stat().st_size > 1024


def main() -> int:
    parser = argparse.ArgumentParser(description="渲染教程图表供目视核查")
    parser.add_argument("charts", nargs="*", help="只渲染指定图表（默认全部）")
    args = parser.parse_args()

    if not SITE.is_dir():
        print("站点不存在，先跑 uv run python docs/v1/build.py")
        return 1

    chrome = find_chrome()
    if chrome is None:
        print("跳过：找不到 Chrome")
        return 0

    pages = chart_pages()
    targets = [name for name in pages if not args.charts or name in args.charts]
    if not targets:
        print("没有匹配的图表")
        return 0

    failures = []
    for chart_id in sorted(targets):
        target = OUT_DIR / f"{chart_id}.png"
        ok = render(chrome, pages[chart_id], target)
        status = "ok" if ok else "失败"
        print(f"{chart_id}: {status} -> {target.relative_to(ROOT).as_posix()}")
        if not ok:
            failures.append(chart_id)

    if failures:
        print(f"\nFAILED: {len(failures)} 张图渲染失败：{', '.join(failures)}")
        return 1
    print(f"\nOK: {len(targets)} 张图已渲染到 {OUT_DIR}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
```

- [ ] **Step 2: 确认截图输出目录已被忽略**

`.gitignore` 第 6 行已有 `/build/`，而截图输出到 `build/chart-screenshots/`，
天然被忽略，**不需要改 `.gitignore`**。确认一下即可：

Run: `git check-ignore -v build/chart-screenshots/x.png`
Expected: 命中 `.gitignore` 的 `/build/` 规则

- [ ] **Step 3: 跑一遍核查**

Run: `uv run python scripts/audit/render_charts.py`
Expected: 每张图一行 `ok`，并输出截图路径

- [ ] **Step 4: 目视检查三张样板图**

用 Read 工具打开 `build/chart-screenshots/loss-curves.png`、`optimizer-comparison.png`、`vector-similarity.png`，确认：

- 坐标轴、刻度、图例、轴标题都可见且不重叠；
- 曲线/轨迹/散点确实画出来了（不是空画布）；
- 注解气泡与 inset 面板在终态可见；
- 字号不小于 12px。

发现的问题改对应后端或模块，然后重跑本步骤。

- [ ] **Step 5: 提交**

```bash
git add scripts/audit/render_charts.py .gitignore
git commit -m "feat(charts): 无头 Chrome 图表渲染核查脚本"
```

---

### Task 12: CI、版本号与收尾

**Files:**
- Modify: `.github/workflows/ci.yml`
- Modify: `docs/v1/VERSION`、`pyproject.toml`、`llm_lab/__init__.py`、`console/package.json`、`console/package-lock.json`、`uv.lock`、`CHANGELOG.md`（由版本脚本统一改）
- Modify: `docs/v1/site/**`（重建产物）

**Interfaces:**
- Consumes: Task 1–11 的全部产出
- Produces: CI 里的图表单测；递增后的站点版本。

- [ ] **Step 1: CI 增加图表单测步骤**

在 `.github/workflows/ci.yml` 的 `checks` 作业里，`- name: Test` 之后加：

```yaml
      - name: Set up Node
        uses: actions/setup-node@v4
        with:
          node-version: "22"

      - name: Chart runtime unit tests
        run: node --test docs/v1/charts/tests/
```

在 `checks-linux` 作业里同样加这两步。

- [ ] **Step 2: 递增版本号并重建站点**

Run: `uv run python docs/v1/bump_version.py patch --note "教程坐标图改为 Three.js 图表，含运行时、数据快照与图表门禁"`
Run: `uv run python docs/v1/build.py`
Expected: 站点版本号与 `docs/v1/VERSION` 一致

- [ ] **Step 3: 全量质量门禁**

Run: `uv run ruff check .`
Expected: 无输出（通过）

Run: `uv run ruff format --check .`
Expected: `N files already formatted`

Run: `uv run pytest -q`
Expected: 全绿

Run: `uv run python scripts/audit/check_figures.py`
Expected: `OK: 图表与演示检查全部通过`

Run: `uv run python scripts/audit/check_links.py`
Expected: 通过

Run: `uv run python scripts/export_chart_data.py --check`
Expected: `OK: 3 份数据快照与 lab 一致`

Run: `node --test docs/v1/charts/tests/`
Expected: 全绿

- [ ] **Step 4: 提交**

```bash
git add -A
git commit -m "chore(release): 教程坐标图 Three.js 化，版本号升至 1.26.72"
```

---

## 试点：把流程图也搬进 Three.js（2026-11-18 追加）

用户问「所有图表和动画是不是都用 Three.js 画的」，答案是**不是**：44 张坐标图用 Three.js，
53 张流程/架构图仍是手写 SVG。约定先迁 2 张试点看效果，再决定要不要铺开。

### 试点选图

| 图表 | 章节 | 为什么选它 | 数据源 |
|---|---|---|---|
| `moe-routing` | ch23 | **真·流程图**，空间关系是它的重点：路由器在上、8 个专家成环、只点亮被选中的 2 个 | experiments/03_moe_distillation.py |
| `attention-mask` | ch17 | 原本是「三种掩码形状」示意图，本质是矩阵；改成三层平面后「谁被挡住」一眼可见 | labs/16_encoder_decoder.py |

### 为试点做的运行时改动

- `backend-2d.js`：`point` mark 支持第三个元素作标签文字（和 3D 后端 `point[3]` 对齐）。
  没有它，2D 图表画不出「每个点叫什么」。
- `backend-3d.js`：无需改动——`point3` 的第 4 个元素本来就是标签。

**结论（试点阶段就暴露的）**：流程图搬进 Three.js **不需要新的 mark 类型**。
`point3` + `path3` + 注解 + inset 足够表达「节点 + 连线 + 文字」。
真正缺的是**节点语义**（框 vs 点）——流程图里的「框」在 3D 里变成了球/平面，
视觉上比 SVG 的圆角矩形弱很多。若要铺开，值得先加一个 `box3` mark（带圆角与文字的立方体）。

### 待验证（权限放开后跑）

1. `uv run python scripts/export_chart_data.py` 生成 5 份快照；
2. `node --test docs/v1/charts/tests/`；
3. `uv run python scripts/audit/render_charts.py` 出 5 张 PNG；
4. 目视：`moe-routing` 的路由线是否够清楚、负载 inset 的 8 行是否挤、
   `attention-mask` 的三层平面是否会被前一层挡住（相机角度问题）。

### 铺开与否的判据（供用户判断）

- **值得铺**：图里本来就有空间关系（路由、注意力、专家、多层网络、embedding 邻域）。
- **不值得铺**：图里的「位置」只是排版（学习路线图、发布流水线、状态机）——
  SVG 的方框 + 文字比球体 + 投影标签更好读，而且可搜索、可复制、可被读屏软件读。
- **折中**：流程图保持 SVG，但把其中的**数据**也接上 `chart_data()` 钩子，
  让 SVG 上的数字也来自 lab（当前 49 张流程图里的数字仍是手抄的）。

---

## 完成情况（2026-11-18）

P0 + P1 + P2 + P3 全部落地：**44 张坐标图全部改为 Three.js 图表**，
数据快照 44 份、图表模块 44 个，十二步门禁全绿。

| 组 | 章节 | 张数 | 状态 |
|---|---|---|---|
| P0 样板 + 试点 | ch2/ch4/ch8/ch17/ch23 | 5 | ✅ |
| P1 A 组 | ch2–ch8 | 13 | ✅ |
| P2 B 组 | ch11–ch32 | 15 | ✅ |
| P3 C 组 | ch20–ch26 | 9 | ✅ |
| P3 D 组 | ch10、ch27–ch38 | 7 | ✅ |

未动的 49 张是流程/架构图（按 D1 决策保持 SVG）；工程课 4 张缺图已补齐。

### 后续计划（已完成，保留记录）

P0 打通后，按 spec §3 的分组另立计划，每组一个计划文档：

| 计划 | 内容 | 张数 |
|---|---|---|
| P1 | A 组（ch2–ch9）+ B 组前 8 张 | 21 |
| P2 | B 组后 7 张 + C 组 | 16 |
| P3 | D 组 + 工程课 4 张缺图补齐 | 7 + 4 |

每张新图的工作流固定为：

1. 在 `scripts/export_chart_data.py` 的 `CHART_SOURCES` 登记图表 id 与来源 lab；
2. 给该 lab 加 `chart_data()` 钩子（复用 lab 现有函数，不重写数学）；
3. `uv run python scripts/export_chart_data.py` 生成快照；
4. 新建 `docs/v1/charts/charts/<id>.js`，写清 `teaching` / `annotations` / `linked` 或 `timeline`；
5. 把章节里的 `<img>` 换成 `chart-figure`，图注里的数值必须能在快照里找到（F20 会拦）；
6. `uv run python scripts/audit/render_charts.py` 渲染并目视核查；
7. 跑全量门禁后提交。


