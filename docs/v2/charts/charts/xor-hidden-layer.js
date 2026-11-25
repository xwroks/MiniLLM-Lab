/* 图 6-5　异或：单层线性分不开，隐藏层折出折痕（3D）。
   数据来自 labs/05_neuron.py 的 chart_data()：四个角点的真值与隐藏层扭出的曲面。
   教学点：线性层只能切一个平面；异或要求"两个输入相同为 0、不同为 1"，必须靠隐藏层折叠空间。 */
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
      "四个角点：两个输入相同为 0、不同为 1；一个平面无法同时对上四个点，隐藏层用两个 ReLU 折出沿 x=y 的折痕",
    annotations: [
      {
        id: "zero",
        at: { series: "class0", index: 0 },
        label: "相同 (0,0)：真值 0",
        tone: "ok",
      },
      {
        id: "one",
        at: { series: "class1", index: 0 },
        label: "不同 (0,1)：真值 1",
        /* 注解环用中性色：环若是红色，会和红色的 1 类数据点糊成一个大红点。 */
        tone: "default",
      },
      {
        id: "one-b",
        at: { series: "class1", index: 1 },
        label: "不同 (1,0)：真值 1",
        tone: "default",
      },
      {
        id: "zero-b",
        at: { series: "class0", index: 1 },
        label: "相同 (1,1)：真值 0——对角的两点同值，正是线性的死穴",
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
      { at: 1200, do: "draw", series: ["class0", "class1"] },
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
      var class0 = [];
      var class1 = [];
      data.corners.forEach(function (corner) {
        var point = [corner[0], corner[1], corner[2], "真值 " + corner[2]];
        if (corner[2] === 0) {
          class0.push(point);
        } else {
          class1.push(point);
        }
      });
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
            id: "class0",
            label: "真值 0",
            color: "#16A34A",
            size: 0.09,
            points: class0,
          },
          {
            /* 沿 x=y 的折痕：曲面在这里降到 0，两侧抬起。 */
            type: "line3",
            id: "fold",
            label: "折痕 x=y",
            color: "#D97706",
            points: [[0, 0, 0], [1, 1, 0]],
          },
          {
            type: "point3",
            id: "class1",
            label: "真值 1",
            color: "#DC2626",
            size: 0.09,
            points: class1,
          },
        ],
      };
    },
  });
})();
