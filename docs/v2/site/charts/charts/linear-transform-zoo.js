/* 图 3-2　三种线性变换的形状（2D）。
   数据来自 labs/02_matrix.py 的 chart_data()。
   教学点：缩放改面积、剪切保面积、旋转保长度——三者都能写成矩阵。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("linear-transform-zoo", {
    dim: "2d",
    equalAspect: true,
    data: "matrix-transform",
    title: "缩放 / 剪切 / 旋转：三种线性变换",
    axes: {
      /* 负半轴只是给坐标轴留位置（旋转后的方格只探出一小截），
         标出 -1 会让人以为图的主体在负数区。 */
      x: { label: "x", min: -1.5, max: 3, ticks: 6, hideNegative: true },
      y: { label: "y", min: -0.4, max: 3.2, ticks: 6, hideNegative: true },
    },
    teaching:
      "缩放把面积放大 6 倍（det=6）；剪切保持面积（det=1）；旋转同时保持长度",
    annotations: [
      {
        id: "scale",
        /* 缩放矩形也要有一个可点击的注解圆点，锚在右上角 (2,3)：
           另外三个角都落在坐标轴或原点，只有这个角是矩形独有的。 */
        at: { series: "scale", index: 2 },
        label: "缩放：x 放大 2 倍、y 放大 3 倍，面积放大 6 倍",
        tone: "ok",
      },
      {
        id: "shear",
        at: { series: "shear", index: 2 },
        /* [[1,1],[0,1]] 只固定底边：上边水平右移 1 格，右边被拉斜。
           「上下边不动」是错的，上边其实跟着高度成比例右移。 */
        label: "剪切：底边不动，越往上越向右错开；面积仍是 1",
        tone: "default",
      },
      {
        id: "rotate",
        at: { series: "rotate", index: 2 },
        label: "旋转 45°：形状不变，只转方向",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "行列式 = 面积倍数",
      items: function (data) {
        var order = ["scale", "shear", "rotate"];
        return order.map(function (key) {
          var item = data.transforms[key];
          return {
            label: item.name,
            value: Math.abs(item.det) / 6,
            display: String(item.det),
            tone: key === "scale" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["original"] },
      { at: 500, do: "draw", series: ["scale"] },
      { at: 900, do: "mark", id: "scale" },
      { at: 1200, do: "draw", series: ["shear"] },
      { at: 1900, do: "draw", series: ["rotate"] },
      { at: 2600, do: "mark", id: "shear" },
      { at: 3000, do: "callout", id: "shear" },
      { at: 3600, do: "mark", id: "rotate" },
      { at: 4000, do: "callout", id: "rotate" },
      { at: 4600, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { scale: "#4F46E5", shear: "#D97706", rotate: "#16A34A" };
      var names = { scale: "缩放", shear: "剪切", rotate: "旋转" };
      var marks = [];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "polygon",
          id: key,
          label: names[key],
          color: colors[key],
          points: data.transforms[key].image,
        });
      });
      /* 参照方格最后画，避免被缩放/剪切/旋转的填充形状盖住。 */
      marks.push({
        type: "polygon",
        id: "original",
        label: "单位方格（参照）",
        color: "#8A93A6",
        dashed: true,
        points: data.original,
      });
      return { marks: marks };
    },
  });
})();
