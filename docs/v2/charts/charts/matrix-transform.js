/* 图 3-3（第 3 章；基础卷为图 3-1）　矩阵乘法就是线性变换（2D）。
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
      title: "这个缩放矩阵的账：det = 面积倍数",
      items: function (data) {
        /* inset 只讲这张图里的缩放变换，不把下一张图的剪切/旋转混进来。 */
        var det = data.transforms.scale.det;
        return [
          { label: "矩阵 [[2,0],[0,3]] 的 det", value: 1,
            display: String(det), tone: "ok" },
          { label: "单位方格面积", value: 1 / det, display: "1" },
          { label: "变换后面积", value: 1, display: String(det), tone: "ok" },
        ];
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
          /* 先画变换后的像，再把单位方格最后画在最上层：
             否则 1×1 参照方格会被 2×3 的填充像盖住，读者看不到「原来多大」。 */
          {
            type: "polygon",
            id: "image",
            label: "缩放后的像",
            color: "#4F46E5",
            points: data.transforms.scale.image,
          },
          {
            type: "polygon",
            id: "unit",
            label: "单位方格",
            color: "#5B6472",
            dashed: true,
            points: data.original,
          },
        ],
      };
    },
  });
})();
