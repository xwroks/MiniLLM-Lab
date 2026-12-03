/* 图 7-4　异或的 2D 视角：一条直线最多分对 3 个角点（2D）。
   数据来自 labs/05_neuron.py 的 chart_data()：四个角点的真值与候选直线 y=x+0.2。
   教学点：XOR 的两类点按对角分布，任何一条直线都无法把它们同时分开；
   3D 图（xor-hidden-layer）里隐藏层把平面折起来，才同时对上四个角点。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("xor-boundary", {
    dim: "2d",
    equalAspect: true,
    data: "xor-boundary",
    title: "异或：一条直线最多分对 3 个点",
    axes: {
      x: { label: "输入 x₁", min: -0.08, max: 1.08, ticks: 4, hideNegative: true },
      y: { label: "输入 x₂", min: -0.08, max: 1.2, ticks: 5, hideNegative: true },
    },
    teaching:
      "异或：两个输入相同为 0、不同为 1；直线 x+y=0.5 把 (0,0) 单独划到 0 侧、其余三个划到 1 侧，(1,1) 真值为 0 仍被分错——一条直线最多只能分对 3 个",
    annotations: [
      {
        id: "wrong",
        /* 候选直线 x+y=0.5：上方算 1 类。(1,1) 真值为 0，却落在正侧。 */
        at: { series: "class0", index: 1 },
        label: "这个绿点 (1,1) 真值为 0，却被直线分到 1 侧——一条直线解不了 XOR",
        /* 注解环用中性炭黑：环若是红色，会和红色数据点糊成一个大红点。 */
        tone: "default",
      },
    ],
    timeline: [
      { at: 0, do: "draw", series: ["boundary", "class0", "class1"] },
      { at: 800, do: "mark", id: "wrong" },
      { at: 1200, do: "callout", id: "wrong" },
    ],
    prepare: function (data) {
      var class0 = [];
      var class1 = [];
      data.corners.forEach(function (corner) {
        var point = [corner[0], corner[1], "真值 " + corner[2]];
        if (corner[2] === 0) {
          class0.push(point);
        } else {
          class1.push(point);
        }
      });
      return {
        marks: [
          {
            /* 淡红色半平面：直线上方判为 1 类；边界由下面的 line mark 描边。 */
            type: "halfplane",
            id: "positive",
            label: "判为 1 类（直线上方）",
            color: "#DC2626",
            opacity: 0.07,
            line: data.boundary,
            positive: [0, 1],
            hideLegend: true,
          },
          {
            type: "line",
            id: "boundary",
            label: "候选直线 x+y=0.5",
            color: "#8A93A6",
            points: data.boundary,
          },
          {
            type: "point",
            id: "class0",
            label: "真值 0",
            color: "#16A34A",
            size: 4,
            points: class0,
          },
          {
            type: "point",
            id: "class1",
            label: "真值 1",
            color: "#DC2626",
            size: 4,
            points: class1,
          },
        ],
      };
    },
  });
})();
