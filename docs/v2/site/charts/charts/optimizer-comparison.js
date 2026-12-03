/* 图 5-3（第 5 章；基础卷为图 5-1）　同一个起点，三种优化器的走法（3D）。
   数据来自 labs/22_optimizers.py 的 chart_data()：狭长山谷上的真实轨迹。
   教学点：SGD 稳定下降不震荡，Momentum 在陡峭方向来回过冲，Adam 为每个参数自适应步长、收敛最快。 */
(function () {
  "use strict";

  function landscape(xs, ys) {
    var zs = ys.map(function (y) {
      return xs.map(function (x) {
        return 0.5 * (x * x + 20 * y * y);
      });
    });
    return { xs: xs, ys: ys, zs: zs };
  }

  function axis(min, max, count) {
    var values = [];
    for (var i = 0; i < count; i += 1) {
      values.push(min + ((max - min) * i) / (count - 1));
    }
    return values;
  }

  window.LLMLabChart.registerChart("optimizer-comparison", {
    dim: "3d",
    data: "optimizer-comparison",
    title: "同一个起点，三种走法",
    axes: {
      x: { label: "参数 x", min: -3, max: 9 },
      y: { label: "参数 y", min: -3, max: 3 },
      z: { label: "损失 L", min: 0, max: 130 },
    },
    teaching:
      "同一个起点，三种走法：SGD 稳定下降，Momentum 在陡峭方向来回过冲，Adam 自适应步长最稳",
    annotations: [
      {
        id: "momentum-zigzag",
        at: { series: "momentum", index: 7 },
        label: "Momentum 冲过谷底又荡回来：y 方向来回震荡",
        tone: "warn",
      },
      {
        id: "adam-settled",
        at: { series: "adam", index: 120 },
        label: "Adam 已经落到谷底附近",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "120 步后的最终损失（越小越好，条长按相对比例）",
      items: function (data) {
        var order = ["sgd", "momentum", "adam"];
        var names = { sgd: "SGD", momentum: "Momentum", adam: "Adam" };
        var worst = Math.max.apply(null, order.map(function (key) {
          return data.final_loss[key];
        }));
        return order.map(function (key) {
          var loss = data.final_loss[key];
          return {
            label: names[key],
            value: worst ? loss / worst : 0,
            display: loss.toExponential(2),
            tone: key === "adam" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["surface"] },
      { at: 400, do: "draw", series: ["sgd"] },
      { at: 1400, do: "draw", series: ["momentum"] },
      { at: 2400, do: "draw", series: ["adam"] },
      { at: 3000, do: "mark", id: "momentum-zigzag" },
      { at: 3400, do: "callout", id: "momentum-zigzag" },
      { at: 4000, do: "mark", id: "adam-settled" },
      { at: 4400, do: "callout", id: "adam-settled" },
      { at: 5000, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { sgd: "#DC2626", momentum: "#D97706", adam: "#16A34A" };
      var names = { sgd: "SGD", momentum: "Momentum", adam: "Adam" };
      var xs = axis(-3, 9, 13);
      var ys = axis(-3, 3, 13);
      var marks = [
        {
          type: "surface",
          id: "surface",
          label: "损失曲面 (x²+20y²)/2",
          color: "#3B82F6",
          xs: xs,
          ys: ys,
          zs: landscape(xs, ys).zs,
        },
      ];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "path3",
          id: key,
          label: names[key],
          color: colors[key],
          /* lab 给的是二维轨迹 (x, y)；补上高度 z = 损失，
             轨迹正好贴在损失曲面上——这正是这张图要讲的事。 */
          points: [[9, 1, 50.5]].concat(data.paths[key].map(function (point) {
            return [point[0], point[1], 0.5 * (point[0] * point[0] + 20 * point[1] * point[1])];
          })),
        });
        /* 三维线段在 WebGL 里往往只有 1px，加一排小圆点让轨迹不至于消失。 */
        marks.push({
          type: "point3",
          id: key + "-dots",
          hideLegend: true,
          color: colors[key],
          size: 0.028,
          points: data.paths[key].filter(function (point, index) {
            return index % 8 === 0;
          }).map(function (point) {
            return [point[0], point[1], 0.5 * (point[0] * point[0] + 20 * point[1] * point[1])];
          }),
        });
      });
      /* 轨迹贴着曲面时线很细；把共同起点标出来，读者才知道三条线从哪出发。 */
      marks.push({
        type: "point3",
        id: "start",
        label: "起点",
        hideLegend: true,
        color: "#1A1F2E",
        size: 0.075,
        points: [[9, 1, 50.5, "起点 (9, 1)"]],
      });
      return { marks: marks };
    },
  });
})();
