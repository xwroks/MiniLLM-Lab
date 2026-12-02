/* 图 3-7　两个线性层复合仍是线性（2D）。
   数据来自 labs/02_matrix.py 的 chart_data()：先剪切再缩放的复合矩阵。
   教学点：不加非线性，叠多少层都等价于一个矩阵——这就是为什么必须有激活函数。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("two-linear-layers", {
    dim: "2d",
    equalAspect: true,
    data: "matrix-transform",
    title: "两层线性叠在一起，等于一层",
    axes: {
      /* 负半轴只是给坐标轴留位置，没有数据，标出 -1 会让人以为图里有负值。 */
      x: { label: "x", min: -1, max: 4.4, ticks: 6, hideNegative: true },
      y: { label: "y", min: -0.4, max: 3.4, ticks: 6, hideNegative: true },
    },
    teaching:
      "先剪切再缩放，最终形状和直接用复合矩阵 [[2,2],[0,3]] 算出来完全一样（面积都是 6 倍）",
    annotations: [
      {
        id: "after-one",
        at: { series: "after-shear", index: 2 },
        label: "过第一层：剪切成了平行四边形",
        tone: "default",
      },
      {
        id: "after-two",
        at: { series: "after-both", index: 2 },
        label: "过第二层：变成宽 4、高 3 的平行四边形；复合矩阵一步就能得到同样的结果",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "复合矩阵的行列式（＝两层行列式相乘）",
      items: function (data) {
        var shear = data.transforms.shear.det;
        var scale = data.transforms.scale.det;
        var composite = data.transforms.composite.det;
        return [
          { label: "第一层剪切 det", value: Math.abs(shear) / 6, display: String(shear) },
          { label: "第二层缩放 det", value: Math.abs(scale) / 6, display: String(scale) },
          {
            label: "复合 det",
            value: Math.abs(composite) / 6,
            display: String(composite),
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["original"] },
      { at: 600, do: "draw", series: ["after-shear"] },
      { at: 1400, do: "mark", id: "after-one" },
      { at: 1800, do: "callout", id: "after-one" },
      { at: 2400, do: "draw", series: ["after-both"] },
      { at: 3200, do: "mark", id: "after-two" },
      { at: 3600, do: "callout", id: "after-two" },
      { at: 4200, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "polygon",
            id: "after-shear",
            label: "过第一层（剪切）",
            color: "#D97706",
            points: data.transforms.shear.image,
          },
          {
            type: "polygon",
            id: "after-both",
            label: "过两层（＝复合矩阵）",
            color: "#4F46E5",
            points: data.transforms.composite.image,
          },
          {
            /* 单位方格最后画：先画会被两层形状的填充盖住，
               读者就看不到「原来多大」的参照。 */
            type: "polygon",
            id: "original",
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
