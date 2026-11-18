/* 图 13-2　RNN 的梯度消失（2D）。
   数据来自 labs/12_rnn_lstm.py 的 chart_data()：w^steps 的真实指数衰减。
   教学点：每步乘 0.9，50 步后只剩 0.005；权重越小衰减越快。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("grad-vanish-rnn", {
    dim: "2d",
    data: "grad-vanish-rnn",
    title: "梯度每过一步就乘一次权重",
    axes: {
      x: { label: "回传步数", min: 0, max: 200, ticks: 6 },
      y: { label: "梯度大小", min: 0, max: 1.05, ticks: 5 },
    },
    teaching:
      "w=0.9 时 50 步后梯度只剩 0.00515、100 步后 0.0000266；w=0.5 时 10 步就已经接近 0",
    annotations: [
      {
        id: "fifty",
        at: { series: "w0.9", index: 49 },
        label: "0.9^50 ≈ 0.00515：前面 50 个词的梯度基本传不回来",
        tone: "warn",
      },
      {
        id: "hundred",
        at: { series: "w0.9", index: 99 },
        label: "0.9^100 ≈ 0.0000266，等于断线",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "几个关键步数上的梯度",
      items: function (data) {
        var items = [];
        ["10", "50", "100"].forEach(function (key) {
          items.push({
            label: key + " 步 · w=0.9",
            value: data.milestones[key]["w0.9"],
            display: data.milestones[key]["w0.9"].toExponential(2),
          });
          items.push({
            label: key + " 步 · w=0.99",
            value: data.milestones[key]["w0.99"],
            display: data.milestones[key]["w0.99"].toExponential(2),
            tone: "ok",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["w0.5"] },
      { at: 700, do: "draw", series: ["w0.9"] },
      { at: 1400, do: "draw", series: ["w0.99"] },
      { at: 2200, do: "mark", id: "fifty" },
      { at: 2600, do: "callout", id: "fifty" },
      { at: 3200, do: "mark", id: "hundred" },
      { at: 3600, do: "callout", id: "hundred" },
      { at: 4200, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { "w0.5": "#8A93A6", "w0.9": "#DC2626", "w0.99": "#16A34A" };
      return {
        marks: Object.keys(colors).map(function (key) {
          return {
            type: "line",
            id: key,
            label: "每步乘 " + key.replace("w", ""),
            color: colors[key],
            points: data.decays[key],
          };
        }),
      };
    },
  });
})();
