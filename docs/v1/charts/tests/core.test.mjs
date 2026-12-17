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

test("formatPointTooltip 三维用「名称 / 轴 = 值」多行面板", () => {
  const mark = {
    id: "animals",
    type: "point3",
    label: "7 种动物的词向量",
    points: [[0.25, 0.2, 0, "猫"]],
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, AXES_3D, "3d"),
    "猫\n大小 = 0.25\n凶猛 = 0.2\n水生 = 0"
  );
});

test("formatPointTooltip 轴名自带数字时用等号分开", () => {
  const mark = {
    id: "one-hot",
    type: "point3",
    label: "one-hot",
    points: [[1, 0, 0, "猫 · one-hot"]],
  };
  const axes = {
    x: { label: "维度 1" },
    y: { label: "维度 2" },
    z: { label: "维度 3" },
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, axes, "3d"),
    "猫 · one-hot\n维度 1 = 1\n维度 2 = 0\n维度 3 = 0"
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
    "lr=0.1 #2\n学习率 = 0.1\nloss = 3"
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
    "起点\nx = 9\ny = 1\nz = 50.5"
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
    "样本\n水果 = 苹果\n分数 = 0.9"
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

test("nearestTarget 返回半径内最近的目标与距离", () => {
  const targets = [
    { x: 0, y: 0, key: "a" },
    { x: 10, y: 0, key: "b" },
  ];
  const near = Core.nearestTarget(targets, 8, 1, 16);
  assert.equal(near.target.key, "b");
  assert.ok(Math.abs(near.distance - Math.sqrt(5)) < 1e-9);
  assert.equal(Core.nearestTarget(targets, 30, 30, 16), null);
  const edge = Core.nearestTarget([{ x: 0, y: 0, key: "edge" }], 3, 4, 5);
  assert.equal(edge.target.key, "edge");
  assert.equal(edge.distance, 5);
});

test("nearestTarget 等距时取先登记的点", () => {
  const targets = [
    { x: -2, y: 0, key: "a" },
    { x: 2, y: 0, key: "b" },
  ];
  assert.equal(Core.nearestTarget(targets, 0, 0, 10).target.key, "a");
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

test("resolveTarget 取距离更近的目标，等距时注解优先", () => {
  const annotations = { a: { id: "a", label: "注解 A" } };
  const point = { key: "point:x:0", label: "点 B" };
  const birdCase = Core.resolveTarget(
    { id: "a", distance: 14.7 },
    annotations,
    { target: point, distance: 0 }
  );
  assert.equal(birdCase.kind, "point");
  assert.equal(birdCase.id, "point:x:0");
  assert.equal(birdCase.key, "point:x:0");
  assert.equal(birdCase.label, "点 B");
  assert.equal(
    Core.resolveTarget(
      { id: "a", distance: 5 },
      annotations,
      { target: point, distance: 10 }
    ).kind,
    "annotation"
  );
  assert.equal(
    Core.resolveTarget(
      { id: "a", distance: 5 },
      annotations,
      { target: point, distance: 5 }
    ).kind,
    "annotation"
  );
  const pointOnly = Core.resolveTarget(null, annotations, { target: point, distance: 5 });
  assert.equal(pointOnly.kind, "point");
  assert.equal(pointOnly.id, "point:x:0");
  assert.equal(pointOnly.key, "point:x:0");
  assert.equal(
    Core.resolveTarget(
      { id: "missing", distance: 1 },
      annotations,
      { target: point, distance: 5 }
    ).kind,
    "point"
  );
  assert.equal(
    Core.resolveTarget({ id: "a", distance: 5 }, annotations, null).kind,
    "annotation"
  );
  assert.equal(Core.resolveTarget(null, annotations, null), null);
});

test("resolveTarget 在球心核心区内优先数据点", () => {
  const annotations = { a: { id: "a", label: "注解 A" } };
  const point = { key: "point:x:0", label: "点 B" };
  assert.equal(
    Core.resolveTarget(
      { id: "a", distance: 3 },
      annotations,
      { target: point, distance: 3 },
      8
    ).kind,
    "point"
  );
  assert.equal(
    Core.resolveTarget(
      { id: "a", distance: 9 },
      annotations,
      { target: point, distance: 9 },
      8
    ).kind,
    "annotation"
  );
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
    dim: "2d",
    data: "x",
    axes: { x: { label: "a", min: 0, max: 1 }, y: { label: "b", min: 0, max: 1 } },
    teaching: "",
    annotations: [],
    linked: null,
    timeline: [],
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

test("layoutCallouts 把互相压住的提示框推开", () => {
  const items = [
    { key: "a", desired: 100, width: 40 },
    { key: "b", desired: 105, width: 40 },
  ];
  const placed = Core.layoutCallouts(items, { min: 0, max: 400 }, 8, "x");
  assert.equal(placed.length, 2);
  assert.ok(placed[1].left - placed[0].left >= 48, "两个提示框之间要留出间距");
});

test("layoutCallouts 超出右边界时整体左移", () => {
  const items = [
    { key: "a", desired: 360, width: 40 },
    { key: "b", desired: 380, width: 40 },
  ];
  const placed = Core.layoutCallouts(items, { min: 0, max: 400 }, 8, "x");
  const last = placed[placed.length - 1];
  assert.ok(last.left + last.width <= 400, "不能超出右边界");
  assert.ok(placed[0].left >= 0);
});

test("layoutCallouts 纵向排时用 top/height", () => {
  const items = [
    { key: "a", desired: 10, height: 40 },
    { key: "b", desired: 20, height: 40 },
  ];
  const placed = Core.layoutCallouts(items, { min: 0, max: 300 }, 8, "y");
  assert.ok(placed[1].top - placed[0].top >= 48);
  assert.ok(placed[0].top >= 0);
});

test("timelineState 算出当前步骤与进度", () => {
  const steps = [{ at: 0, duration: 600 }, { at: 700, duration: 600 }];
  assert.equal(Core.timelineState(steps, 0, false).index, 0);
  assert.equal(Core.timelineState(steps, 300, false).progress, 0.5);
  assert.equal(Core.timelineState(steps, 700, false).index, 1);
  assert.equal(Core.timelineState(steps, 2000, false).done, true);
});

test("pickLabelSpot 避开已占用的区域", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },
    { x: 200, y: 100, width: 40, height: 16 },
  ];
  // 第一个位置被占，第二个空着
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 1);
});

test("pickLabelSpot 都没空位时挑重叠最小的", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },
    { x: 100, y: 100, width: 40, height: 16 },
  ];
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 0);
});

test("pickLabelSpot 越界面积也计入罚分", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },   // 压住文字 40×16=640
    { x: -40, y: 100, width: 40, height: 16 },   // 越界 40×16=640，但没压字
  ];
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  // 两者罚分相同，取先出现的那个
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 0);
});

test("pickLabelSpot 完全干净的位置最优先", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },   // 压住文字
    { x: 300, y: 100, width: 40, height: 16 },   // 干净
  ];
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 1);
});

test("polygonCentroid 算出方格中心", () => {
  const square = [[0, 0], [1, 0], [1, 1], [0, 1], [0, 0]];
  const [x, y] = Core.polygonCentroid(square);
  assert.ok(Math.abs(x - 0.5) < 1e-9, `x 应为 0.5，实际 ${x}`);
  assert.ok(Math.abs(y - 0.5) < 1e-9, `y 应为 0.5，实际 ${y}`);
});

test("polygonCentroid 对矩形也成立", () => {
  const rect = [[0, 0], [2, 0], [2, 3], [0, 3], [0, 0]];
  const [x, y] = Core.polygonCentroid(rect);
  assert.ok(Math.abs(x - 1) < 1e-9, `x 应为 1，实际 ${x}`);
  assert.ok(Math.abs(y - 1.5) < 1e-9, `y 应为 1.5，实际 ${y}`);
});

test("polygonCentroid 对平行四边形成立", () => {
  const para = [[0, 0], [1, 0], [2, 1], [1, 1], [0, 0]];
  const [x, y] = Core.polygonCentroid(para);
  assert.ok(Math.abs(x - 1) < 1e-9, `x 应为 1，实际 ${x}`);
  assert.ok(Math.abs(y - 0.5) < 1e-9, `y 应为 0.5，实际 ${y}`);
});
