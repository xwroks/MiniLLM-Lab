/* 图 3-1　矩阵乘法就是线性变换（2D）。
   数据来自 labs/02_matrix.py 的 chart_data()：单位方格与它的像。
   教学点：矩阵不是一张数字表，是把整个空间拉伸/旋转的操作。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("matrix-transform", {
    dim: "2d",
    equalAspect: true,
    data: "matrix-transform",
    title: "矩阵乘法就是线性变换",
    axes: {
      /* 负半轴只是给坐标轴留位置，没有数据，标出 -1 会让人以为图里有负值。 */
      x: { label: "x", min: -1, max: 3, ticks: 5, hideNegative: true },
      y: { label: "y", min: -0.4, max: 3.4, ticks: 6, hideNegative: true },
    },
    teaching:
      "缩放矩阵把单位方格拉成 2×3 的矩形：行列式 6 就是面积放大倍数",
    annotations: [
      {
        id: "unit",
        /* 锚在单位方格右上角：另外三个角要么在原点、要么压在蓝矩形的边上，
           只有这个角是单位方格独有的。 */
        at: { series: "unit", index: 2 },
        label: "原来 1×1 的单位方格，面积 1",
        tone: "default",
      },
      {
        id: "image",
        at: { series: "image", index: 2 },
        label: "变换后 2×3，面积变成 6 倍",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "三种线性变换的行列式（面积倍数）",
      items: function (data) {
        var names = { scale: "缩放 [[2,0],[0,3]]", shear: "剪切 [[1,1],[0,1]]", rotate: "旋转 45°" };
        return Object.keys(names).map(function (key) {
          return {
            label: names[key],
            value: Math.abs(data.transforms[key].det) / 6,
            display: String(data.transforms[key].det),
            tone: key === "scale" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["unit"] },
      { at: 700, do: "mark", id: "unit" },
      { at: 1100, do: "callout", id: "unit" },
      { at: 1700, do: "draw", series: ["image"] },
      { at: 2400, do: "mark", id: "image" },
      { at: 2800, do: "callout", id: "image" },
      { at: 3400, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "polygon",
            id: "unit",
            label: "单位方格",
            color: "#8A93A6",
            dashed: true,
            points: data.original,
          },
          {
            type: "polygon",
            id: "image",
            label: "缩放后的像",
            color: "#4F46E5",
            points: data.transforms.scale.image,
          },
        ],
      };
    },
  });
})();
