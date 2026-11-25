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
