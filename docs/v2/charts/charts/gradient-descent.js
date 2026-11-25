/* 图 4-2（第 4 章；基础卷为图 4-1）　梯度下降：学习率决定"一步迈多大"（2D）。
   数据来自 labs/03_gradient.py 的 chart_data()：同一个起点、三种学习率的真实轨迹。
   教学点：太小走不动，太大来回跳，0.2 恰好收敛。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("gradient-descent", {
    dim: "2d",
    data: "gradient-descent",
    title: "同一个起点，三种学习率",
    axes: {
      x: { label: "参数 x", min: -3.2, max: 3.2, ticks: 7 },
      y: { label: "损失 y = x²", min: 0, max: 10, ticks: 6 },
    },
    teaching:
      "起点 x=3：lr=0.05 十步后 x≈1.05、下降缓慢，lr=0.2 稳定收敛，lr=0.9 在谷底两侧来回跳",
    annotations: [
      {
        id: "slow",
        at: { series: "lr0.05", index: 10 },
        label: "lr=0.05：十步后 x≈1.05，下降缓慢",
        tone: "warn",
      },
      {
        id: "stable",
        at: { series: "lr0.2", index: 10 },
        label: "lr=0.2：稳稳落到 x≈0",
        tone: "ok",
      },
      {
        id: "bounce",
        at: { series: "lr0.9", index: 3 },
        label: "lr=0.9：一步跨到对面，来回震荡",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "十步后的位置（离谷底 x=0 越近越好）",
      items: function (data) {
        var order = ["lr0.05", "lr0.2", "lr0.9"];
        var worst = Math.max.apply(null, order.map(function (key) {
          return Math.abs(data.runs[key][data.runs[key].length - 1][0]);
        }));
        return order.map(function (key) {
          var last = data.runs[key][data.runs[key].length - 1];
          return {
            label: key.replace("lr", "lr="),
            value: worst ? Math.abs(last[0]) / worst : 0,
            display: "x=" + last[0],
            tone: key === "lr0.2" ? "ok" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["curve"] },
      { at: 600, do: "draw", series: ["lr0.05"] },
      { at: 1400, do: "draw", series: ["lr0.2"] },
      { at: 2200, do: "draw", series: ["lr0.9"] },
      { at: 3000, do: "mark", id: "stable" },
      { at: 3400, do: "callout", id: "stable" },
      { at: 4000, do: "mark", id: "slow" },
      { at: 4400, do: "callout", id: "slow" },
      { at: 5000, do: "mark", id: "bounce" },
      { at: 5400, do: "callout", id: "bounce" },
      { at: 6000, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { "lr0.05": "#8A93A6", "lr0.2": "#16A34A", "lr0.9": "#DC2626" };
      var marks = [
        {
          type: "line",
          id: "curve",
          label: "y = x²",
          color: "#4F46E5",
          points: data.curve,
        },
      ];
      Object.keys(colors).forEach(function (key) {
        marks.push({
          type: "point",
          id: key,
          label: key.replace("lr", "lr="),
          color: colors[key],
          size: 4.5,
          points: data.runs[key],
        });
      });
      return { marks: marks };
    },
  });
})();
