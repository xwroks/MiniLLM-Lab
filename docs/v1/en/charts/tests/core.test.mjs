import test from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const Core = require("../core.js");

test("scaleLinear maps the domain to the range", () => {
  const scale = Core.scaleLinear([0, 10], [100, 200]);
  assert.equal(scale(0), 100);
  assert.equal(scale(5), 150);
  assert.equal(scale(10), 200);
});

test("scaleLinear does not divide by 0 on a zero span", () => {
  const scale = Core.scaleLinear([3, 3], [0, 50]);
  assert.equal(scale(3), 0);
});

test("niceTicks lands on 1/2/5 × 10^k", () => {
  assert.deepEqual(Core.niceTicks(0, 10, 6), [0, 2, 4, 6, 8, 10]);
  assert.deepEqual(Core.niceTicks(0, 1, 6), [0, 0.2, 0.4, 0.6, 0.8, 1]);
});

test("niceTicks handles min == max and invalid input", () => {
  assert.deepEqual(Core.niceTicks(2, 2, 5), [2]);
  assert.deepEqual(Core.niceTicks(NaN, 1, 5), []);
});

test("collectNumbers recursively collects every numeric value in the data", () => {
  const values = Core.collectNumbers({ a: 1, b: [2, { c: 3.5 }], d: "x" });
  assert.deepEqual(values, [1, 2, 3.5]);
});

test("formatNumber strips trailing zeros", () => {
  assert.equal(Core.formatNumber(2.3, 3), "2.3");
  assert.equal(Core.formatNumber(2, 2), "2");
  assert.equal(Core.formatNumber(0.12345, 3), "0.123");
});

test("formatTooltipValue keeps significant digits by magnitude", () => {
  assert.equal(Core.formatTooltipValue(64000), "64000");
  assert.equal(Core.formatTooltipValue(0.25), "0.25");
  assert.equal(Core.formatTooltipValue(0.000329), "0.000329");
  assert.equal(Core.formatTooltipValue(1.23e-8), "1.23e-8");
  assert.equal(Core.formatTooltipValue(4.4e-17), "0");
  assert.equal(Core.formatTooltipValue(0), "0");
});

const AXES_3D = {
  x: { label: "Size", min: 0, max: 1 },
  y: { label: "Ferocity", min: 0, max: 1 },
  z: { label: "Aquatic", min: 0, max: 1 },
};

test("formatPointTooltip uses a multi-line name / axis = value panel in 3D", () => {
  const mark = {
    id: "animals",
    type: "point3",
    label: "7 animal word vectors",
    points: [[0.25, 0.2, 0, "cat"]],
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, AXES_3D, "3d"),
    "cat\nSize = 0.25\nFerocity = 0.2\nAquatic = 0"
  );
});

test("formatPointTooltip separates axis names containing numbers with an equals sign", () => {
  const mark = {
    id: "one-hot",
    type: "point3",
    label: "one-hot",
    points: [[1, 0, 0, "cat · one-hot"]],
  };
  const axes = {
    x: { label: "Dimension 1" },
    y: { label: "Dimension 2" },
    z: { label: "Dimension 3" },
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, axes, "3d"),
    "cat · one-hot\nDimension 1 = 1\nDimension 2 = 0\nDimension 3 = 0"
  );
});

test("formatPointTooltip falls back to the series name and index when a point has no label", () => {
  const mark = {
    id: "lr0.1",
    type: "point",
    label: "lr=0.1",
    points: [[0.1, 2], [0.1, 3]],
  };
  const axes = { x: { label: "Learning rate" }, y: { label: "loss" } };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[1], 1, axes, "2d"),
    "lr=0.1 #2\nLearning rate = 0.1\nloss = 3"
  );
});

test("formatPointTooltip does not append an index for a single-point series", () => {
  const mark = {
    id: "start",
    type: "point3",
    label: "Start",
    points: [[9, 1, 50.5]],
  };
  const axes = {
    x: { label: "x" },
    y: { label: "y" },
    z: { label: "z" },
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, axes, "3d"),
    "Start\nx = 9\ny = 1\nz = 50.5"
  );
});

test("formatPointTooltip maps category axes to category text", () => {
  const mark = {
    id: "sample",
    type: "point",
    label: "Sample",
    points: [[1, 0.9]],
  };
  const axes = {
    x: { label: "Fruit", marks: [{ at: 1, text: "apple" }] },
    y: { label: "Score" },
  };
  assert.equal(
    Core.formatPointTooltip(mark, mark.points[0], 0, axes, "2d"),
    "Sample\nFruit = apple\nScore = 0.9"
  );
});

test("pointMarkIsInteractive only includes named point marks", () => {
  assert.equal(
    Core.pointMarkIsInteractive({ id: "label", label: "series", points: [[1, 2]] }),
    true
  );
  assert.equal(
    Core.pointMarkIsInteractive({ id: "point-label", points: [[1, 2, "point name"]] }),
    true
  );
  assert.equal(
    Core.pointMarkIsInteractive({
      id: "3d-label",
      type: "point3",
      points: [[1, 2, 3, "point name"]],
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
      label: "series",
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

test("nearestTarget returns the closest target within the radius and its distance", () => {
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

test("nearestTarget picks the first registered target on ties", () => {
  const targets = [
    { x: -2, y: 0, key: "a" },
    { x: 2, y: 0, key: "b" },
  ];
  assert.equal(Core.nearestTarget(targets, 0, 0, 10).target.key, "a");
});

test("createTargetState manages annotation and data-point tooltips uniformly", () => {
  const hidden = [];
  const state = Core.createTargetState((id) => hidden.push(id));
  const annotation = Core.annotationTarget({ id: "a", label: "Annotation A", tone: "warn" });
  const point = Core.pointTarget({ key: "point:x:0", label: "Point B" });
  assert.deepEqual(annotation, {
    kind: "annotation",
    id: "a",
    label: "Annotation A",
    tone: "warn",
  });
  assert.deepEqual(point, {
    kind: "point",
    id: "point:x:0",
    label: "Point B",
    key: "point:x:0",
  });
  state.annotation({ id: "a", label: "Annotation A", tone: "warn" });
  assert.equal(state.get().id, "a");
  state.toggle(point);
  assert.equal(state.get().id, "point:x:0");
  state.toggle(point);
  assert.equal(state.get(), null);
  assert.deepEqual(hidden, ["a", "point:x:0"]);
  state.annotation({ id: "b", label: "Annotation B", tone: "default" });
  state.clear();
  assert.equal(state.get(), null);
  assert.deepEqual(hidden, ["a", "point:x:0", "b"]);
});

test("resolveTarget picks the closer target and prefers annotations on ties", () => {
  const annotations = { a: { id: "a", label: "Annotation A" } };
  const point = { key: "point:x:0", label: "Point B" };
  const birdCase = Core.resolveTarget(
    { id: "a", distance: 14.7 },
    annotations,
    { target: point, distance: 0 }
  );
  assert.equal(birdCase.kind, "point");
  assert.equal(birdCase.id, "point:x:0");
  assert.equal(birdCase.key, "point:x:0");
  assert.equal(birdCase.label, "Point B");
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

test("resolveTarget prefers the data point inside the sphere's core zone", () => {
  const annotations = { a: { id: "a", label: "Annotation A" } };
  const point = { key: "point:x:0", label: "Point B" };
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
  teaching: "Confident and wrong is punished hard",
  annotations: [{ id: "a1", label: "p=0.9 and wrong" }],
  linked: { type: "inset", title: "Where p comes from", items: [{ label: "cat", value: 0.9 }] },
  timeline: [{ at: 0, do: "draw" }],
};

test("validateSpec accepts a valid spec", () => {
  assert.deepEqual(Core.validateSpec(VALID_SPEC), []);
});

test("validateSpec reports missing teaching / annotations / linked diagram", () => {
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

test("validateSpec requires 3D charts to have a z axis", () => {
  const problems = Core.validateSpec({ ...VALID_SPEC, dim: "3d" });
  assert.ok(problems.some((p) => p.includes("axes.z")));
});

test("timelineState returns the final state immediately in reduced mode", () => {
  const steps = [{ at: 0, duration: 600 }, { at: 700, duration: 600 }];
  const state = Core.timelineState(steps, 0, true);
  assert.equal(state.final, true);
  assert.equal(state.progress, 1);
});

test("layoutCallouts pushes overlapping callouts apart", () => {
  const items = [
    { key: "a", desired: 100, width: 40 },
    { key: "b", desired: 105, width: 40 },
  ];
  const placed = Core.layoutCallouts(items, { min: 0, max: 400 }, 8, "x");
  assert.equal(placed.length, 2);
  assert.ok(placed[1].left - placed[0].left >= 48, "callouts must keep a gap between them");
});

test("layoutCallouts shifts the whole group left when it overflows the right bound", () => {
  const items = [
    { key: "a", desired: 360, width: 40 },
    { key: "b", desired: 380, width: 40 },
  ];
  const placed = Core.layoutCallouts(items, { min: 0, max: 400 }, 8, "x");
  const last = placed[placed.length - 1];
  assert.ok(last.left + last.width <= 400, "must not exceed the right bound");
  assert.ok(placed[0].left >= 0);
});

test("layoutCallouts uses top/height for vertical layout", () => {
  const items = [
    { key: "a", desired: 10, height: 40 },
    { key: "b", desired: 20, height: 40 },
  ];
  const placed = Core.layoutCallouts(items, { min: 0, max: 300 }, 8, "y");
  assert.ok(placed[1].top - placed[0].top >= 48);
  assert.ok(placed[0].top >= 0);
});

test("layoutLegendRows keeps entries on one row while they fit", () => {
  const layout = Core.layoutLegendRows([100, 80, 120], { left: 12, right: 400, gap: 24 });
  assert.equal(layout.rowCount, 1);
  assert.deepEqual(layout.placements.map((p) => p.left), [12, 136, 240]);
  assert.deepEqual(layout.placements.map((p) => p.row), [0, 0, 0]);
});

test("layoutLegendRows wraps entries that overflow the right bound into rows", () => {
  const layout = Core.layoutLegendRows([100, 80, 60, 60], { left: 12, right: 300, gap: 24 });
  assert.equal(layout.rowCount, 2);
  assert.deepEqual(layout.placements.map((p) => p.row), [0, 0, 0, 1]);
  assert.equal(layout.placements[3].left, 12);
  for (const p of layout.placements) {
    if (p.row === 0) {
      assert.ok(p.left + p.width <= 300);
    }
  }
});

test("layoutLegendRows puts an over-wide item on its own row at the left edge", () => {
  const layout = Core.layoutLegendRows([320, 70], { left: 12, right: 300, gap: 24 });
  assert.equal(layout.rowCount, 2);
  assert.equal(layout.placements[0].left, 12);
  assert.equal(layout.placements[0].row, 0);
  assert.equal(layout.placements[1].left, 12);
  assert.equal(layout.placements[1].row, 1);
});

test("layoutLegendRows pads the first row starting at left without a leading gap", () => {
  const layout = Core.layoutLegendRows([60, 60], { left: 30, right: 200, gap: 20 });
  assert.equal(layout.placements[0].left, 30);
  assert.equal(layout.placements[1].left, 110);
  const empty = Core.layoutLegendRows([], { left: 30, right: 200, gap: 20 });
  assert.equal(empty.rowCount, 0);
  assert.deepEqual(empty.placements, []);
});

test("timelineState computes the current step and progress", () => {
  const steps = [{ at: 0, duration: 600 }, { at: 700, duration: 600 }];
  assert.equal(Core.timelineState(steps, 0, false).index, 0);
  assert.equal(Core.timelineState(steps, 300, false).progress, 0.5);
  assert.equal(Core.timelineState(steps, 700, false).index, 1);
  assert.equal(Core.timelineState(steps, 2000, false).done, true);
});

test("pickLabelSpot avoids occupied regions", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },
    { x: 200, y: 100, width: 40, height: 16 },
  ];
  // First spot is occupied; second is free
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 1);
});

test("pickLabelSpot picks the least-overlapping spot when none is free", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },
    { x: 100, y: 100, width: 40, height: 16 },
  ];
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 0);
});

test("pickLabelSpot counts out-of-bounds area in the penalty", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },   // overlaps the text: 40×16=640
    { x: -40, y: 100, width: 40, height: 16 },   // out of bounds: 40×16=640, but covers no text
  ];
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  // Both penalties are equal, so the earlier candidate wins
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 0);
});

test("pickLabelSpot prefers a completely clean spot", () => {
  const spots = [
    { x: 100, y: 100, width: 40, height: 16 },   // overlaps the text
    { x: 300, y: 100, width: 40, height: 16 },   // clean
  ];
  const avoid = [{ x0: 95, y0: 95, x1: 145, y1: 121 }];
  assert.equal(Core.pickLabelSpot(spots, avoid, { min: 0, max: 500 }), 1);
});

test("polygonCentroid computes the center of a square", () => {
  const square = [[0, 0], [1, 0], [1, 1], [0, 1], [0, 0]];
  const [x, y] = Core.polygonCentroid(square);
  assert.ok(Math.abs(x - 0.5) < 1e-9, `x should be 0.5, got ${x}`);
  assert.ok(Math.abs(y - 0.5) < 1e-9, `y should be 0.5, got ${y}`);
});

test("polygonCentroid also works for a rectangle", () => {
  const rect = [[0, 0], [2, 0], [2, 3], [0, 3], [0, 0]];
  const [x, y] = Core.polygonCentroid(rect);
  assert.ok(Math.abs(x - 1) < 1e-9, `x should be 1, got ${x}`);
  assert.ok(Math.abs(y - 1.5) < 1e-9, `y should be 1.5, got ${y}`);
});

test("polygonCentroid works for a parallelogram", () => {
  const para = [[0, 0], [1, 0], [2, 1], [1, 1], [0, 0]];
  const [x, y] = Core.polygonCentroid(para);
  assert.ok(Math.abs(x - 1) < 1e-9, `x should be 1, got ${x}`);
  assert.ok(Math.abs(y - 0.5) < 1e-9, `y should be 0.5, got ${y}`);
});
