/* 图 4-1　同一个起点，三种优化器的走法（3D）。
   数据来自 labs/22_optimizers.py 的 chart_data()：狭长山谷上的真实轨迹。
   教学点：SGD 在陡峭方向来回震荡，Adam 为每个参数自适应步长，最稳。 */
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
      "同一个起点，三种走法：SGD 在陡峭方向来回震荡，Adam 自适应步长最稳",
    annotations: [
      {
        id: "sgd-zigzag",
        at: { series: "sgd", index: 6 },
        label: "SGD 一步跨过谷底又荡回来：y 方向来回震荡",
        tone: "warn",
      },
      {
        id: "adam-settled",
        at: { series: "adam", index: 119 },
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
      { at: 3000, do: "mark", id: "sgd-zigzag" },
      { at: 3400, do: "callout", id: "sgd-zigzag" },
      { at: 4000, do: "mark", id: "adam-settled" },
      { at: 4400, do: "callout", id: "adam-settled" },
      { at: 5000, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { sgd: "#DC2626", momentum: "#D97706", adam: "#16A34A" };
      var names = { sgd: "SGD", momentum: "Momentum", adam: "Adam" };
      var xs = axis(-3, 9, 17);
      var ys = axis(-3, 3, 17);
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
          points: data.paths[key].map(function (point) {
            return [point[0], point[1], 0.5 * (point[0] * point[0] + 20 * point[1] * point[1])];
          }),
        });
      });
      return { marks: marks };
    },
  });
})();
