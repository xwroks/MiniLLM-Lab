/* 图 6-1　异或：单层线性分不开，隐藏层能扭出曲面（3D）。
   数据来自 labs/05_neuron.py 的 chart_data()：四个角点的真值与隐藏层扭出的曲面。
   教学点：线性层只能切一个平面，异或要求"同侧为 0、异侧为 1"，必须靠隐藏层折叠空间。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("xor-hidden-layer", {
    dim: "3d",
    data: "xor-hidden-layer",
    title: "异或：一刀切不开，折一下就行",
    axes: {
      x: { label: "输入 x₁", min: -0.08, max: 1.08 },
      y: { label: "输入 x₂", min: -0.08, max: 1.08 },
      z: { label: "异或输出", min: -0.08, max: 1.08 },
    },
    teaching:
      "四个角点同侧为 0、异侧为 1：一个平面无法同时对上四个点，隐藏层折出来的曲面可以",
    annotations: [
      {
        id: "zero",
        at: { series: "corners", index: 0 },
        label: "同侧 (0,0)：真值 0",
        tone: "ok",
      },
      {
        id: "one",
        at: { series: "corners", index: 1 },
        label: "异侧 (0,1)：真值 1",
        tone: "warn",
      },
      {
        id: "one-b",
        at: { series: "corners", index: 2 },
        label: "异侧 (1,0)：真值 1",
        tone: "warn",
      },
      {
        id: "zero-b",
        at: { series: "corners", index: 3 },
        label: "同侧 (1,1)：真值 0——对角的两点同值，正是线性的死穴",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "四个角点的真值表",
      items: function (data) {
        return data.corners.map(function (corner) {
          return {
            label: "(" + corner[0] + ", " + corner[1] + ")",
            value: corner[2],
            display: String(corner[2]),
            tone: corner[2] === 1 ? "default" : "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["surface"] },
      { at: 1200, do: "draw", series: ["corners"] },
      { at: 1800, do: "mark", id: "zero" },
      { at: 2200, do: "callout", id: "zero" },
      { at: 2800, do: "mark", id: "one" },
      { at: 3200, do: "callout", id: "one" },
      { at: 3800, do: "mark", id: "zero-b" },
      { at: 4200, do: "callout", id: "zero-b" },
      /* 四个角点都要有可点击的标记；这一个原先漏了 mark 步骤。 */
      { at: 4400, do: "mark", id: "one-b" },
      { at: 4800, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "surface",
            id: "surface",
            label: "隐藏层折出的曲面",
            color: "#4F46E5",
            xs: data.xs,
            ys: data.ys,
            zs: data.zs,
          },
          {
            type: "point3",
            id: "corners",
            label: "四个角点",
            color: "#DC2626",
            size: 0.09,
            points: data.corners.map(function (corner, index) {
              return [corner[0], corner[1], corner[2], "真值 " + corner[2]];
            }),
          },
        ],
      };
    },
  });
})();
