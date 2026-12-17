<!-- HISTORICAL-DOC-BANNER -->
> **历史文档**：本文记录当时的方案、路径与命令，可能已与当前代码不一致。
> 现行用法以 [架构说明](../../architecture.md)、[教程说明](../../v1/README.md) 和 [CHANGELOG](../../../CHANGELOG.md) 为准。
> **不要照本文执行命令。**

> **实现备注（2026-11-30）**：`nearestPoint` 已由 `nearestTarget` 取代，命中规则为最近目标优先、等距注解优先；以文末「2026-11-30 修正」和设计文档为准。

# 图表数据点点击提示 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 让所有 2D / 3D 点图的数据点都可以点击，在底部注解栏显示「名称 + 各轴坐标」提示，同时保留 3D 拖拽旋转。

**Architecture:** 在 `core.js` 增加纯函数负责提示文案、数值格式化和最近点命中；`backend-2d.js` 与 `backend-3d.js` 每帧登记可见数据点，统一处理「最近目标优先、距离相同注解优先」的点击目标，并复用现有 callout / rail / leader。点击与拖拽用 4px 阈值分离。

**Tech Stack:** 原生 JavaScript（运行时保持 ES5 风格）、three.js、Node test runner、pytest。

## Global Constraints

- 运行时文件（`core.js`、`backend-*.js`）保持 ES5 风格：只用 `var` 和 `function`，不使用箭头函数、模板字符串、`let`、`const`。
- 不修改任何 `docs/v1/charts/charts/*.js` 图表模块；`vector-similarity.js` 的 7 个动物点应自动生效。
- 复用 `.chart-callout`、`.chart-leader`、`.chart-rail`、`.chart-hint`，不新增视觉样式。
- 注解点优先显示原 `annotation.label`；普通点显示「名称 + 坐标」。
- 点击与拖拽阈值固定为 `4` CSS 像素；命中半径固定为 `16` CSS 像素。
- 只登记当前渲染进度下已经可见的数据点。
- 构建产物 `docs/v1/site/charts/*` 只能由 `uv run python docs/v1/build.py` 重新生成，不手工编辑。
- 每个任务结束前运行 `node --check` 和 `node --test "docs/v1/charts/tests/*.test.mjs"`。
- 所有命令在仓库根目录执行。

---

### Task 1: Core 提示格式化与命中工具

**Files:**
- Modify: `docs/v1/charts/core.js`（在 `formatNumber` 与 `validateSpec` 之间新增函数，并加入导出）
- Test: `docs/v1/charts/tests/core.test.mjs`（在现有 `formatNumber` 测试之后追加）

**Interfaces:**
- Consumes: 无。
- Produces:
  - `formatTooltipValue(value: number) -> string`
  - `formatPointTooltip(mark, point, index, axes, dim) -> string`，`dim` 为 `"2d"` 或 `"3d"`
  - `pointMarkIsInteractive(mark) -> boolean`
  - `nearestPoint(targets, x, y, radius) -> target | null`，`target` 需有 `x`、`y`
  - `annotationTarget(annotation) -> { kind: "annotation", id, label, tone }`
  - `pointTarget(point) -> { kind: "point", id, label, key }`，`point` 需有 `key`、`label`
  - `resolveTarget(annotationId, annotationsById, point) -> target | null`，注解优先
  - `createTargetState(hide) -> { get, annotation, toggle, clear }`，`hide(id)` 由后端负责收起 DOM

- [ ] **Step 1: 写失败的测试**

在 `docs/v1/charts/tests/core.test.mjs` 的 `formatNumber` 测试之后追加：

```js
test("formatTooltipValue 按数量级保留有效数字", () => {
  assert.equal(Core.formatTooltipValue(64000), "64000");
  assert.equal(Core.formatTooltipValue(0.25), "0.25");
  assert.equal(Core.formatTooltipValue(0.000329), "0.000329");
  assert.equal(Core.formatTooltipValue(1.23e-8), "1.23e-8");
  assert.equal(Core.formatTooltipValue(4.4e-17), "0");
  assert.equal(Core.formatTooltipValue(0), "0");
});

const AXES_3D = {
  x: { label: "大小", min: 0, max: 1 },
  y: { label: "凶猛", min: 0, max: 1 },
  z: { label: "水生", min: 0, max: 1 },
};

test("formatPointTooltip 用点标签和三个轴生成提示", () => {
  const mark = {
    id: "animals",
    type: "point3",
    label: "7 种动物的词向量",
    points: [[0.25, 0.2, 0, "猫"]],
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, AXES_3D, "3d"),
    "猫：大小 0.25 · 凶猛 0.2 · 水生 0"
  );
});

test("formatPointTooltip 无点标签时用系列名和序号", () => {
  const mark = {
    id: "lr0.1",
    type: "point",
    label: "lr=0.1",
    points: [[0.1, 2], [0.1, 3]],
  };
  const axes = { x: { label: "学习率" }, y: { label: "loss" } };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[1], 1, axes, "2d"),
    "lr=0.1 #2：学习率 0.1 · loss 3"
  );
});

test("formatPointTooltip 单点系列不追加序号", () => {
  const mark = {
    id: "start",
    type: "point3",
    label: "起点",
    points: [[9, 1, 50.5]],
  };
  const axes = {
    x: { label: "x" },
    y: { label: "y" },
    z: { label: "z" },
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, axes, "3d"),
    "起点：x 9 · y 1 · z 50.5"
  );
});

test("formatPointTooltip 分类轴映射为类目文字", () => {
  const mark = {
    id: "sample",
    type: "point",
    label: "样本",
    points: [[1, 0.9]],
  };
  const axes = {
    x: { label: "水果", marks: [{ at: 1, text: "苹果" }] },
    y: { label: "分数" },
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, axes, "2d"),
    "样本：水果 苹果 · 分数 0.9"
  );
});

test("pointMarkIsInteractive 只让有名字的点图参与", () => {
  assert.equal(
    Core.pointMarkIsInteractive({ id: "label", label: "系列", points: [[1, 2]] }),
    true
  );
  assert.equal(
    Core.pointMarkIsInteractive({ id: "point-label", points: [[1, 2, "点名"]] }),
    true
  );
  assert.equal(
    Core.pointMarkIsInteractive({
      id: "3d-label",
      type: "point3",
      points: [[1, 2, 3, "点名"]],
    }),
    true
  );
  assert.equal(
    Core.pointMarkIsInteractive({ id: "anchor", hideLegend: true, points: [[1, 2]] }),
    false
  );
  assert.equal(
    Core.pointMarkIsInteractive({
      id: "off",
      label: "系列",
      tooltips: false,
      points: [[1, 2]],
    }),
    false
  );
  assert.equal(
    Core.pointMarkIsInteractive({ id: "on", tooltips: true, points: [[1, 2]] }),
    true
  );
});

test("nearestPoint 返回半径内最近的点", () => {
  const targets = [
    { x: 0, y: 0, key: "a" },
    { x: 10, y: 0, key: "b" },
  ];
  assert.equal(Core.nearestPoint(targets, 8, 1, 16).key, "b");
  assert.equal(Core.nearestPoint(targets, 30, 30, 16), null);
  assert.equal(Core.nearestPoint([{ x: 0, y: 0, key: "edge" }], 3, 4, 5).key, "edge");
});

test("nearestPoint 等距时取先登记的点", () => {
  const targets = [
    { x: -2, y: 0, key: "a" },
    { x: 2, y: 0, key: "b" },
  ];
  assert.equal(Core.nearestPoint(targets, 0, 0, 10).key, "a");
});

test("createTargetState 统一管理注解与数据点提示", () => {
  const hidden = [];
  const state = Core.createTargetState((id) => hidden.push(id));
  const annotation = Core.annotationTarget({ id: "a", label: "注解 A", tone: "warn" });
  const point = Core.pointTarget({ key: "point:x:0", label: "点 B" });
  assert.deepEqual(annotation, {
    kind: "annotation",
    id: "a",
    label: "注解 A",
    tone: "warn",
  });
  assert.deepEqual(point, {
    kind: "point",
    id: "point:x:0",
    label: "点 B",
    key: "point:x:0",
  });
  state.annotation({ id: "a", label: "注解 A", tone: "warn" });
  assert.equal(state.get().id, "a");
  state.toggle(point);
  assert.equal(state.get().id, "point:x:0");
  state.toggle(point);
  assert.equal(state.get(), null);
  assert.deepEqual(hidden, ["a", "point:x:0"]);
  state.annotation({ id: "b", label: "注解 B", tone: "default" });
  state.clear();
  assert.equal(state.get(), null);
  assert.deepEqual(hidden, ["a", "point:x:0", "b"]);
});

test("resolveTarget 注解优先于数据点", () => {
  const annotations = { a: { id: "a", label: "注解 A" } };
  const point = { key: "point:x:0", label: "点 B" };
  assert.equal(Core.resolveTarget("a", annotations, point).kind, "annotation");
  assert.equal(Core.resolveTarget(null, annotations, point).kind, "point");
  assert.equal(Core.resolveTarget(null, annotations, null), null);
});
```

- [ ] **Step 2: 运行测试，确认失败**

Run:

```bash
node --test "docs/v1/charts/tests/*.test.mjs"
```

Expected: 新增测试失败，错误包含 `Core.formatTooltipValue is not a function` 或 `Core.formatPointTooltip is not a function`。

- [ ] **Step 3: 实现 core 函数**

在 `docs/v1/charts/core.js` 的 `formatNumber()` 之后、`validateSpec()` 之前插入：

```js
  /* 提示文本里的单个数值：按数量级选择小数位。
     浮点噪声归零，极小值用科学计数法，避免 4.4e-17 或 0.000329 被显示成误导性的 0。 */
  function formatTooltipValue(value) {
    if (typeof value !== "number" || !isFinite(value)) {
      return String(value);
    }
    var abs = Math.abs(value);
    if (abs < 1e-9) {
      return "0";
    }
    if (value % 1 === 0) {
      return String(value);
    }
    if (abs >= 0.001) {
      return formatNumber(value, 3);
    }
    if (abs >= 1e-6) {
      return formatNumber(value, 6);
    }
    return value.toExponential(2);
  }

  function axisTooltipValue(axis, value) {
    var marks = (axis && axis.marks) || [];
    for (var i = 0; i < marks.length; i += 1) {
      if (marks[i].at === value) {
        return String(marks[i].text);
      }
    }
    return formatTooltipValue(value);
  }

  function pointLabelOf(mark, point, index, dim) {
    var labelIndex = dim === "3d" ? 3 : 2;
    var label = point[labelIndex];
    if (typeof label === "string" && label.trim()) {
      return label;
    }
    var markLabel = typeof mark.label === "string" ? mark.label.trim() : "";
    if (markLabel) {
      var count = (mark.points || []).length;
      return count > 1 ? markLabel + " #" + (index + 1) : markLabel;
    }
    return mark.id + " #" + (index + 1);
  }

  function formatPointTooltip(mark, point, index, axes, dim) {
    var names = dim === "3d" ? ["x", "y", "z"] : ["x", "y"];
    var parts = [];
    for (var i = 0; i < names.length; i += 1) {
      var axis = axes[names[i]];
      parts.push(axis.label + " " + axisTooltipValue(axis, point[i]));
    }
    return pointLabelOf(mark, point, index, dim) + "：" + parts.join(" · ");
  }

  function pointMarkIsInteractive(mark) {
    if (!mark) {
      return false;
    }
    if (mark.tooltips === false) {
      return false;
    }
    if (mark.tooltips === true) {
      return true;
    }
    if (typeof mark.label === "string" && mark.label.trim()) {
      return true;
    }
    var labelIndex = mark.type === "point3" ? 3 : 2;
    var points = mark.points || [];
    for (var i = 0; i < points.length; i += 1) {
      var label = points[i][labelIndex];
      if (typeof label === "string" && label.trim()) {
        return true;
      }
    }
    return false;
  }

  /* 在 {x, y, ...} 目标数组里找半径内最近的一个；等距时保留先登记的。 */
  function nearestPoint(targets, x, y, radius) {
    var limit = radius == null ? 16 : radius;
    var best = null;
    var bestDistance = Infinity;
    for (var i = 0; i < targets.length; i += 1) {
      var target = targets[i];
      var dx = target.x - x;
      var dy = target.y - y;
      var distance = Math.sqrt(dx * dx + dy * dy);
      if (distance <= limit && distance < bestDistance) {
        bestDistance = distance;
        best = target;
      }
    }
    return best;
  }

  function annotationTarget(annotation) {
    return {
      kind: "annotation",
      id: annotation.id,
      label: annotation.label,
      tone: annotation.tone || "default",
    };
  }

  function pointTarget(point) {
    return {
      kind: "point",
      id: point.key,
      label: point.label,
      key: point.key,
    };
  }

  function resolveTarget(annotationId, annotationsById, point) {
    if (annotationId && annotationsById[annotationId]) {
      return annotationTarget(annotationsById[annotationId]);
    }
    return point ? pointTarget(point) : null;
  }

  /* 当前提示目标的状态机：同一时刻只有一个目标。
     2D / 3D 后端共用，避免两边各写一份切换与收起逻辑。 */
  function createTargetState(hide) {
    var active = null;
    function replace(target) {
      if (active) {
        hide(active.id);
      }
      active = target;
    }
    return {
      get: function () {
        return active;
      },
      annotation: function (annotation) {
        replace(annotationTarget(annotation));
      },
      toggle: function (target) {
        if (active && active.id === target.id) {
          replace(null);
          return;
        }
        replace(target);
      },
      clear: function () {
        replace(null);
      },
    };
  }
```

最终导出块应为：

```js
  return {
    scaleLinear: scaleLinear,
    niceTicks: niceTicks,
    collectNumbers: collectNumbers,
    formatNumber: formatNumber,
    formatTooltipValue: formatTooltipValue,
    formatPointTooltip: formatPointTooltip,
    pointMarkIsInteractive: pointMarkIsInteractive,
    nearestPoint: nearestPoint,
    annotationTarget: annotationTarget,
    pointTarget: pointTarget,
    resolveTarget: resolveTarget,
    createTargetState: createTargetState,
    validateSpec: validateSpec,
    timelineState: timelineState,
    layoutCallouts: layoutCallouts,
    pickLabelSpot: pickLabelSpot,
    polygonCentroid: polygonCentroid,
  };
```

- [ ] **Step 4: 运行测试，确认通过**

Run:

```bash
node --check docs/v1/charts/core.js
node --test "docs/v1/charts/tests/*.test.mjs"
```

Expected: 所有测试通过，输出包含 `# pass`，无 `# fail`。

- [ ] **Step 5: 提交**

```bash
git add docs/v1/charts/core.js docs/v1/charts/tests/core.test.mjs
git commit -m "feat(charts): 增加点选提示的格式化与命中工具" -m "Co-Authored-By: Claude Code <noreply@anthropic.com>"
```

---

### Task 2: 2D 后端支持点击任意数据点

**Files:**
- Modify: `docs/v1/charts/backend-2d.js`

**Interfaces:**
- Consumes:
  - `core.formatPointTooltip(mark, point, index, axes, "2d")`
  - `core.pointMarkIsInteractive(mark)`
  - `core.nearestPoint(targets, x, y, radius)`
  - `core.resolveTarget(annotationId, annotationsById, point)`
  - `core.createTargetState(hide)`
- Produces: 无对外 API；内部用 `targetState.get()` 读取当前目标，形状为：
  - 注解：`{ kind: "annotation", id, label, tone }`
  - 数据点：`{ kind: "point", id, label, key }`

- [ ] **Step 1: 替换交互状态**

把 `backend-2d.js` 中这段：

```js
    /* 提示框改为交互显示：初始化不显示，点中圆点才出现，鼠标离开圆点就收起。 */
    var activeCallout = null;
    /* 可点击的注解圆点：id -> 画布坐标（与鼠标事件同一套 CSS 像素坐标）。 */
    var markerPoints = {};
    var focusId = null;
    var insetNode = null;
    /* 没有点开注解时，注解栏留白；这里放一句提示，读者才知道空心圆点可点。 */
    var hintNode = null;
    var marksById = {};
```

替换为：

```js
    /* 当前提示目标：注解或普通数据点，同一时刻只有一个。 */
    var targetState = core.createTargetState(hideAnnotation);
    /* 可点击的注解圆点：id -> 画布坐标（与鼠标事件同一套 CSS 像素坐标）。 */
    var markerPoints = {};
    /* 当前帧可点击的数据点：屏幕坐标 + 提示文案。 */
    var pointTargets = [];
    var focusId = null;
    var insetNode = null;
    /* 没有点开提示时，注解栏留白；这里放一句提示，读者才知道点可点。 */
    var hintNode = null;
    var marksById = {};
    var annotationsById = {};
```

`hideAnnotation` 是函数声明，会被提升，因此可以在定义前传给 `createTargetState()`。

在 `marks.forEach(...)` 之后追加：

```js
    (spec.annotations || []).forEach(function (annotation) {
      annotationsById[annotation.id] = annotation;
    });
```

- [ ] **Step 2: 登记 2D 数据点并在 render 时清空**

把 `addPoints()` 整个替换为：

```js
    function addPoints(mark, points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      var interactive = core.pointMarkIsInteractive(mark);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var px = scale.x(point[0]);
        var py = scale.y(point[1]);
        var geometry = new THREE.CircleGeometry(size || 5, 20);
        var material = new THREE.MeshBasicMaterial({ color: color, side: THREE.DoubleSide });
        var dot = new THREE.Mesh(geometry, material);
        dot.position.set(px, py, 0);
        scene.add(dot);
        if (interactive) {
          pointTargets.push({
            key: "point:" + mark.id + ":" + i,
            x: px,
            y: py,
            label: core.formatPointTooltip(mark, point, i, spec.axes, "2d"),
          });
        }
        /* 点的第三个元素是标签文字（和 3D 后端的 point[3] 一个意思） */
        if (point[2]) {
          var label = el("span", "chart-point-label", point[2]);
          overlay.appendChild(label);
          placePointLabel(label, px, py);
        }
      }
    }
```

在 `render()` 中：

```js
      clearScene();
      vertexSpots = {};
```

后面加上：

```js
      pointTargets = [];
```

并把：

```js
        } else if (mark.type === "point") {
          addPoints(mark.points, color, fraction, scale, mark.size);
```

改成：

```js
        } else if (mark.type === "point") {
          addPoints(mark, mark.points, color, fraction, scale, mark.size);
```

- [ ] **Step 3: 增加数据点命中**

在 `hitAnnotation()` 之后插入：

```js
    function hitPoint(event) {
      var rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) {
        return null;
      }
      var px = (event.clientX - rect.left) * (width / rect.width);
      var py = (event.clientY - rect.top) * (height / rect.height);
      return core.nearestPoint(pointTargets, px, py, HIT_RADIUS);
    }

    function hitTarget(event) {
      return core.resolveTarget(hitAnnotation(event), annotationsById, hitPoint(event));
    }
```

- [ ] **Step 4: 让 drawAnnotations 渲染数据点提示**

在 `drawAnnotations()` 函数开头加入：

```js
      var activeTarget = targetState.get();
```

把 `drawAnnotations()` 中的判断：

```js
        if (activeCallout === annotation.id) {
          calloutItems.push({
            annotation: annotation,
            px: scale.x(point[0]),
            py: scale.y(point[1]),
          });
        }
```

改成：

```js
        if (activeTarget && activeTarget.kind === "annotation" && activeTarget.id === annotation.id) {
          calloutItems.push({
            annotation: annotation,
            px: scale.x(point[0]),
            py: scale.y(point[1]),
          });
        }
```

把从「同一时刻只显示一个提示框」到 `drawAnnotations()` 结尾的提示逻辑替换为：

```js
      /* 同一时刻只显示一个提示框：其余注解全部收起。 */
      (spec.annotations || []).forEach(function (annotation) {
        var active = activeTarget
          && activeTarget.kind === "annotation"
          && activeTarget.id === annotation.id;
        if (!active) {
          hideAnnotation(annotation.id);
        }
      });
      if (activeTarget && activeTarget.kind === "point") {
        var pointTarget = null;
        for (var pointIndex = 0; pointIndex < pointTargets.length; pointIndex += 1) {
          if (pointTargets[pointIndex].key === activeTarget.key) {
            pointTarget = pointTargets[pointIndex];
            break;
          }
        }
        if (pointTarget) {
          calloutItems.push({
            annotation: {
              id: activeTarget.id,
              label: activeTarget.label,
              tone: "default",
            },
            px: pointTarget.x,
            py: pointTarget.y,
          });
        } else {
          hideAnnotation(activeTarget.id);
        }
      }
      placeCallouts(calloutItems);
      if (calloutItems.length) {
        if (hintNode) {
          hintNode.hidden = true;
        }
      } else if ((spec.annotations || []).length || pointTargets.length) {
        var hintText = pointTargets.length
          ? "点击数据点查看提示"
          : "点击空心圆点查看注解";
        if (!hintNode) {
          hintNode = el("div", "chart-hint", hintText);
          rail.appendChild(hintNode);
        }
        hintNode.textContent = hintText;
        hintNode.hidden = false;
      } else if (hintNode) {
        hintNode.hidden = true;
      }
    }
```

- [ ] **Step 5: 改为点击切换，并区分点击与拖拽**

把从 `/* 点击圆点显示提示框；鼠标离开圆点立刻收起。 */` 到 `pointerleave` 监听器结束的整段替换为：

```js
    /* 点击与拖拽的判定阈值（CSS 像素）。 */
    var DRAG_THRESHOLD = 4;
    var pressStart = null;

    canvas.addEventListener("pointerdown", function (event) {
      pressStart = { x: event.clientX, y: event.clientY };
      canvas.setPointerCapture(event.pointerId);
    });

    canvas.addEventListener("pointerup", function (event) {
      if (!pressStart) {
        return;
      }
      var dx = event.clientX - pressStart.x;
      var dy = event.clientY - pressStart.y;
      pressStart = null;
      if (Math.sqrt(dx * dx + dy * dy) > DRAG_THRESHOLD) {
        return;
      }
      var target = hitTarget(event);
      if (target) {
        targetState.toggle(target);
        render();
      } else if (targetState.get()) {
        targetState.clear();
        render();
      }
    });

    canvas.addEventListener("pointercancel", function () {
      pressStart = null;
    });

    canvas.addEventListener("pointermove", function (event) {
      var target = hitTarget(event);
      canvas.style.cursor = target ? "pointer" : "default";
    });

    canvas.addEventListener("pointerleave", function () {
      if (!pressStart) {
        canvas.style.cursor = "default";
      }
    });
```

把 `applyCommand()` 中：

```js
      } else if (step.do === "callout" && spec.autoCallouts) {
        /* 显式声明 autoCallouts 的图表，时间轴按顺序播报注解：
           同一时刻只显示一个提示框，与点击空心圆点的行为一致。
           其余图表保持原来的「点击查看」，避免旧图动画突然多出气泡。 */
        activeCallout = value > 0 ? step.id : null;
```

替换为：

```js
      } else if (step.do === "callout" && spec.autoCallouts) {
        /* 显式声明 autoCallouts 的图表，时间轴按顺序播报注解：
           同一时刻只显示一个提示框；点击切换语义与普通点一致。 */
        var active = targetState.get();
        if (value > 0 && annotationsById[step.id]) {
          targetState.annotation(annotationsById[step.id]);
        } else if (
          active
          && active.kind === "annotation"
          && active.id === step.id
        ) {
          targetState.clear();
        }
```

- [ ] **Step 6: 语法检查与回归测试**

Run:

```bash
node --check docs/v1/charts/backend-2d.js
node --test "docs/v1/charts/tests/*.test.mjs"
```

Expected: 语法检查无输出；Node 测试全部通过。

- [ ] **Step 7: 提交**

```bash
git add docs/v1/charts/backend-2d.js
git commit -m "feat(charts): 2D 图支持点击任意数据点查看提示" -m "Co-Authored-By: Claude Code <noreply@anthropic.com>"
```

---

### Task 3: 3D 后端支持点击任意数据点

**Files:**
- Modify: `docs/v1/charts/backend-3d.js`

**Interfaces:**
- Consumes:
  - `core.formatPointTooltip(mark, point, index, axes, "3d")`
  - `core.pointMarkIsInteractive(mark)`
  - `core.nearestPoint(targets, x, y, radius)`
  - `core.resolveTarget(annotationId, annotationsById, point)`
  - `core.createTargetState(hide)`
- Produces: 无对外 API；内部用 `targetState.get()` 读取当前目标，形状与 Task 2 相同。

- [ ] **Step 1: 替换交互状态**

把：

```js
    var marks = prepared.marks || [];
    var marksById = {};
    var progress = {};
    var annotationOn = {};
    /* 提示框改为交互显示：初始化不显示，点中圆点才出现，鼠标离开圆点就收起。 */
    var activeCallout = null;
    var focusId = null;
    var insetNode = null;
    var anchors = [];
```

替换为：

```js
    var marks = prepared.marks || [];
    var marksById = {};
    var annotationsById = {};
    var progress = {};
    var annotationOn = {};
    /* 当前提示目标：注解或普通数据点，同一时刻只有一个。 */
    var targetState = core.createTargetState(hideAnnotation);
    var focusId = null;
    var insetNode = null;
    var hintNode = null;
    /* 当前帧可点击的数据点：世界坐标 + 提示文案。 */
    var pointTargets = [];
    var anchors = [];
```

在 `marks.forEach(...)` 之后追加：

```js
    (spec.annotations || []).forEach(function (annotation) {
      annotationsById[annotation.id] = annotation;
    });
```

`hideAnnotation` 是函数声明，会被提升，因此可以在定义前传给 `createTargetState()`。

- [ ] **Step 2: 登记 3D 数据点并在 render 时清空**

把 `addPoint3()` 整个替换为：

```js
    function addPoint3(mark, points, color, fraction, scale, size) {
      var count = Math.round(points.length * fraction);
      var interactive = core.pointMarkIsInteractive(mark);
      for (var i = 0; i < count; i += 1) {
        var point = points[i];
        var geometry = new THREE.SphereGeometry(size || 0.06, 24, 16);
        var material = new THREE.MeshBasicMaterial({ color: color });
        var mesh = new THREE.Mesh(geometry, material);
        mesh.position.copy(toWorld(scale.x(point[0]), scale.y(point[1]), scale.z(point[2])));
        /* 距离越远放大越多，抵消透视缩小，屏幕上的圆点大小才一致。 */
        mesh.scale.setScalar(camera.position.distanceTo(mesh.position) / HOME_DISTANCE);
        scene.add(mesh);
        if (interactive) {
          pointTargets.push({
            key: "point:" + mark.id + ":" + i,
            world: mesh.position.clone(),
            label: core.formatPointTooltip(mark, point, i, spec.axes, "3d"),
          });
        }
        if (point[3]) {
          var label = el("span", "chart-point-label is-3d", point[3]);
          overlay.appendChild(label);
          anchors.push({ el: label, pos: mesh.position.clone() });
        }
      }
    }
```

在 `render()` 中：

```js
      overlay.innerHTML = "";
      anchors = [];
```

后面加上：

```js
      pointTargets = [];
```

并把：

```js
        if (mark.type === "point3") {
          addPoint3(mark.points, color, fraction, scale, mark.size);
```

改成：

```js
        if (mark.type === "point3") {
          addPoint3(mark, mark.points, color, fraction, scale, mark.size);
```

- [ ] **Step 3: 重构 placeCallouts，支持数据点提示和提示文字**

把整个 `placeCallouts()` 替换为：

```js
    function calloutBubble(annotation) {
      var bubble = callouts[annotation.id];
      if (!bubble) {
        bubble = el("span", "chart-callout", annotation.label);
        if (annotation.tone === "warn") {
          bubble.classList.add("is-warn");
        }
        rail.appendChild(bubble);
        callouts[annotation.id] = bubble;
      }
      bubble.style.display = "";
      return bubble;
    }

    function pushCallout(entries, annotation, px, py) {
      var bubble = calloutBubble(annotation);
      entries.push({
        key: annotation.id,
        annotation: annotation,
        bubble: bubble,
        px: px,
        py: py,
        width: bubble.offsetWidth || 180,
        height: bubble.offsetHeight || 36,
        /* 气泡横向位置固定：旋转时只有引线跟着球点走，气泡不跟着滑。 */
        desired: slots[annotation.id] != null ? slots[annotation.id] : px,
      });
    }

    function updateHint(hasCallout) {
      if (hasCallout) {
        if (hintNode) {
          hintNode.hidden = true;
        }
        return;
      }
      if (!(spec.annotations || []).length && !pointTargets.length) {
        if (hintNode) {
          hintNode.hidden = true;
        }
        return;
      }
      var hintText = pointTargets.length
        ? "点击数据点查看提示"
        : "点击空心圆点查看注解";
      if (!hintNode) {
        hintNode = el("div", "chart-hint", hintText);
        rail.appendChild(hintNode);
      }
      hintNode.textContent = hintText;
      hintNode.hidden = false;
    }

    function placeCallouts() {
      var activeTarget = targetState.get();
      var entries = [];
      (spec.annotations || []).forEach(function (annotation) {
        var active = activeTarget
          && activeTarget.kind === "annotation"
          && activeTarget.id === annotation.id;
        if (!active) {
          hideAnnotation(annotation.id);
          return;
        }
        var world = anchorPoints[annotation.id];
        if (!world) {
          hideAnnotation(annotation.id);
          return;
        }
        var screen = projectPoint(world);
        if (screen.z > 1) {
          hideAnnotation(annotation.id);
          return;
        }
        pushCallout(entries, annotation, screen.x, screen.y);
      });
      if (activeTarget && activeTarget.kind === "point") {
        var target = null;
        for (var i = 0; i < pointTargets.length; i += 1) {
          if (pointTargets[i].key === activeTarget.key) {
            target = pointTargets[i];
            break;
          }
        }
        if (target) {
          var projected = target.world.clone().project(camera);
          if (projected.z <= 1) {
            pushCallout(
              entries,
              { id: activeTarget.id, label: activeTarget.label, tone: "default" },
              (projected.x * 0.5 + 0.5) * plotWidth(),
              plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight()
            );
          } else {
            hideAnnotation(activeTarget.id);
          }
        } else {
          hideAnnotation(activeTarget.id);
        }
      }
      var placed = core.layoutCallouts(
        entries, { min: 10, max: stage.clientWidth - 10 }, 12, "x"
      );
      placed.forEach(function (entry) {
        if (slots[entry.annotation.id] == null) {
          slots[entry.annotation.id] = entry.left;
        }
        entry.bubble.style.left = slots[entry.annotation.id] + "px";
        entry.bubble.style.top = "12px";
        var line = leaderOf(entry.annotation);
        /* 引线从气泡上沿出发，穿出条带指向球点的投影位置 */
        line.setAttribute("points", [
          entry.left + entry.width / 2 + "," + (plotBottom() + 12),
          entry.left + entry.width / 2 + "," + (plotBottom() - 6),
          entry.px + "," + entry.py,
        ].join(" "));
        line.style.display = "";
      });
      updateHint(entries.length > 0);
    }
```

- [ ] **Step 4: 增加数据点命中与统一 hitTarget**

在 `hitAnnotation()` 之后插入：

```js
    /* 数据点的命中半径；注解环本身更大，仍用 HIT_RADIUS。 */
    var POINT_HIT_RADIUS = 16;

    function hitPoint(event) {
      var rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) {
        return null;
      }
      var px = (event.clientX - rect.left) * (plotWidth() / rect.width);
      var py = (event.clientY - rect.top) * (stage.clientHeight / rect.height);
      var screenTargets = [];
      pointTargets.forEach(function (target) {
        var projected = target.world.clone().project(camera);
        if (projected.z > 1) {
          return;
        }
        screenTargets.push({
          target: target,
          x: (projected.x * 0.5 + 0.5) * plotWidth(),
          y: plotTop() + (-projected.y * 0.5 + 0.5) * plotHeight(),
        });
      });
      var hit = core.nearestPoint(screenTargets, px, py, POINT_HIT_RADIUS);
      return hit ? hit.target : null;
    }

    function hitTarget(event) {
      return core.resolveTarget(hitAnnotation(event), annotationsById, hitPoint(event));
    }
```

- [ ] **Step 5: 改为点击与拖拽分离**

把从 `canvas.addEventListener("pointerdown", ...)` 到 `canvas.addEventListener("pointercancel", endDrag);` 的整段替换为：

```js
    /* 点击与拖拽的判定阈值（CSS 像素）。 */
    var DRAG_THRESHOLD = 4;
    var pressStart = null;

    canvas.addEventListener("pointerdown", function (event) {
      pressStart = { x: event.clientX, y: event.clientY, dragging: false };
      canvas.setPointerCapture(event.pointerId);
    });

    canvas.addEventListener("pointermove", function (event) {
      if (pressStart && !pressStart.dragging) {
        var moveX = event.clientX - pressStart.x;
        var moveY = event.clientY - pressStart.y;
        if (Math.sqrt(moveX * moveX + moveY * moveY) > DRAG_THRESHOLD) {
          pressStart.dragging = true;
          dragging = true;
          lastX = event.clientX;
          lastY = event.clientY;
          canvas.style.cursor = "grabbing";
        }
      }
      if (dragging) {
        var dx = event.clientX - lastX;
        var dy = event.clientY - lastY;
        lastX = event.clientX;
        lastY = event.clientY;
        var offset = camera.position.clone().sub(target);
        var spherical = new THREE.Spherical().setFromVector3(offset);
        spherical.theta -= dx * 0.008;
        spherical.phi = THREE.MathUtils.clamp(
          spherical.phi - dy * 0.008, 0.15, Math.PI - 0.15
        );
        /* 只改朝向，距离仍由取景算法决定——转视角不该把图转出框。 */
        spherical.radius = baseDistance * userZoom;
        camera.position.copy(target).add(new THREE.Vector3().setFromSpherical(spherical));
        camera.lookAt(target);
        render();
      }
      if (!dragging) {
        canvas.style.cursor = hitTarget(event) ? "pointer" : "grab";
      }
    });

    canvas.addEventListener("pointerup", function (event) {
      if (!pressStart) {
        return;
      }
      var wasDragging = pressStart.dragging;
      pressStart = null;
      dragging = false;
      var targetHit = hitTarget(event);
      if (!wasDragging) {
        if (targetHit) {
          targetState.toggle(targetHit);
          render();
        } else if (targetState.get()) {
          targetState.clear();
          render();
        }
      }
      canvas.style.cursor = targetHit ? "pointer" : "grab";
    });

    canvas.addEventListener("pointercancel", function () {
      pressStart = null;
      dragging = false;
      canvas.style.cursor = "grab";
    });
```

把 `pointerleave` 监听器替换为：

```js
    canvas.addEventListener("pointerleave", function () {
      if (!dragging) {
        canvas.style.cursor = "grab";
      }
    });
```

把 `wheel` 监听器里的：

```js
      render();
      /* 缩放后圆点可能已经不在鼠标下：同样收起提示框。 */
      if (activeCallout && hitAnnotation(event) !== activeCallout) {
        activeCallout = null;
        render();
      }
```

改成：

```js
      render();
```

- [ ] **Step 6: 语法检查与回归测试**

Run:

```bash
node --check docs/v1/charts/backend-3d.js
node --test "docs/v1/charts/tests/*.test.mjs"
```

Expected: 语法检查无输出；Node 测试全部通过。

- [ ] **Step 7: 提交**

```bash
git add docs/v1/charts/backend-3d.js
git commit -m "feat(charts): 3D 图支持点击任意数据点查看提示" -m "Co-Authored-By: Claude Code <noreply@anthropic.com>"
```

---

### Task 4: 重建站点并完成回归验收

**Files:**
- Generated: `docs/v1/site/charts/core.js`
- Generated: `docs/v1/site/charts/backend-2d.js`
- Generated: `docs/v1/site/charts/backend-3d.js`
- Test: 现有 `tests/test_charts.py`、`tests/test_v1_tutorial.py`

**Interfaces:**
- Consumes: Task 1–3 的运行时实现。
- Produces: 可部署的教程站点产物。

- [ ] **Step 1: 重建教程站点**

Run:

```bash
uv run python docs/v1/build.py
```

Expected: 输出 `generated 57 files ...`，退出码 0。

- [ ] **Step 2: 检查生成物差异**

Run:

```bash
git status --short
git diff --stat
```

Expected: 至少包含：

```text
 M docs/v1/site/charts/backend-2d.js
 M docs/v1/site/charts/backend-3d.js
 M docs/v1/site/charts/core.js
```

不应出现 `docs/v1/site/charts/charts/*.js` 的修改（图表模块未改）。

- [ ] **Step 3: 运行 Python 图表与站点测试**

Run:

```bash
uv run pytest -q tests/test_charts.py tests/test_v1_tutorial.py
```

Expected: 全部通过，无 `failed`。

- [ ] **Step 4: 运行 lint 与 JS 回归**

Run:

```bash
uv run ruff check .
node --check docs/v1/charts/core.js
node --check docs/v1/charts/backend-2d.js
node --check docs/v1/charts/backend-3d.js
node --test "docs/v1/charts/tests/*.test.mjs"
```

Expected: `ruff` 输出 `All checks passed!`；`node --check` 无输出；Node 测试全部通过。

- [ ] **Step 5: 手工验收 3D 词向量图**

打开构建后的 `docs/v1/site/ch2.html`（或本地静态服务器），找到「余弦相似度：夹角越小，语义越近」图，逐项检查：

- 依次点击猫、狗、老虎、鲨鱼、兔子、鸟、金鱼，底部都能出现提示。
- 猫、老虎、金鱼显示原有语义注解。
- 狗、鲨鱼、兔子、鸟显示坐标，例如 `狗：大小 0.45 · 凶猛 0.5 · 水生 0`。
- 点击另一个点切换提示；再次点击同一点收起；点击空白处收起。
- 从任意数据点上按下并拖动，视角正常旋转，提示不切换。
- 悬停数据点时鼠标为 `pointer`，空白处为 `grab`，拖拽时为 `grabbing`。

- [ ] **Step 6: 手工验收 2D 图与自动注解**

打开一张 2D 点图（如 `gradient-descent` 对应章节）和一张带 `autoCallouts` 的 2D 图（如 `data-quality-funnel` 对应章节）：

- 点击 2D 数据点，底部出现「系列名 + 序号 + 两个轴坐标」提示。
- 点击空白处收起。
- 带 `autoCallouts` 的图动画结束后，最后一个自动注解仍在；点击数据点可以切换，点击空白处收起。
- 装饰性小红点（如 `attention-heatmap`、`confusion-matrix`）不被当作可点数据点；悬停不显示 `pointer`。

- [ ] **Step 7: 运行项目质量门禁**

Run:

```bash
cmd //c "scripts\\check.bat"
```

Expected: 最后输出 `[PASS] all checks passed`，12/12 步通过。

- [ ] **Step 8: 提交生成物**

```bash
git add docs/v1/site/charts/core.js docs/v1/site/charts/backend-2d.js docs/v1/site/charts/backend-3d.js
git commit -m "build(charts): 重建交互式图表站点产物" -m "Co-Authored-By: Claude Code <noreply@anthropic.com>"
```

---

## 自查记录

- Spec 覆盖：点击/拖拽阈值、点击切换、名称 + 坐标、数值格式、分类轴、注解优先、装饰锚点排除、`tooltips` 覆盖、可见性、动画重播、2D `autoCallouts`、提示文字、Node/Python/手工测试均有对应任务。
- 无占位符：所有代码块均为可直接粘贴的实现或测试。
- 类型一致性：`formatPointTooltip(mark, point, index, axes, dim)`、`pointMarkIsInteractive(mark)`、`nearestPoint(targets, x, y, radius)`、`resolveTarget(annotationId, annotationsById, point)`、`createTargetState(hide)` 在 Task 1–3 中签名一致；两个后端都通过 `targetState.get()` 读取当前目标。

---

## 2026-11-30 修正：最近目标优先

Task 4 的浏览器冒烟发现，3D 图中猫注解的 18px 命中半径会遮住屏幕距离仅 14.7px 的鸟点，点击鸟点中心会显示猫的注解。命中规则改为：

- 分别计算注解命中与数据点命中的屏幕距离；
- 取距离更近的目标；
- 距离相同时注解优先。

为此 `core.nearestPoint()` 改为 `core.nearestTarget()`，返回 `{ target, distance }`；`core.resolveTarget(annotationHit, annotationsById, pointHit)` 接收带距离的命中结果。2D/3D 的 `hitAnnotation()` 返回 `{ id, distance }`，`hitPoint()` 返回 `nearestTarget()` 的结果。

以 `docs/dev/specs/2026-11-27-chart-point-tooltips-design.md` 的 2.3 / 4.3 / 5.1 为准。
