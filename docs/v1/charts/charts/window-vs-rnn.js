/* 图 12B-1　定长窗口的代价（2D）。
   数据来自 labs/17_ffnn_lm.py 的 chart_data()：窗口越长，fc1 的输入越宽。
   教学点：定长窗口用参数量换取更长的上下文，但再长也看不到窗口外。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("window-vs-rnn", {
    dim: "2d",
    data: "window-vs-rnn",
    title: "窗口越长，第一层越宽",
    axes: {
      x: { label: "上下文长度（看前几个词）", min: 0.5, max: 5.5, ticks: 5 },
      y: { label: "参数量", min: 5000, max: 8000, ticks: 4 },
    },
    teaching:
      "窗口从 1 加到 5，参数量从 5444 涨到 7492；但窗口再长，也看不到窗口外的词",
    annotations: [
      {
        id: "short",
        at: { series: "params", index: 0 },
        label: "窗口 1：只看前一个词，参数量最小",
        tone: "default",
      },
      {
        id: "long",
        at: { series: "params", index: 4 },
        label: "窗口 5：第一层输入宽了 5 倍，参数量从 5444 涨到 7492",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "参数量随窗口长度变化",
      items: function (data) {
        var items = [];
        Object.keys(data.params_by_context).forEach(function (key) {
          items.push({
            label: "窗口 " + key,
            value: data.params_by_context[key] / 7492,
            display: String(data.params_by_context[key]),
            tone: Number(key) === data.default_context ? "ok" : "default",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["params"] },
      { at: 800, do: "mark", id: "short" },
      { at: 1200, do: "callout", id: "short" },
      { at: 1800, do: "mark", id: "long" },
      { at: 2200, do: "callout", id: "long" },
      { at: 2800, do: "inset" },
    ],
    prepare: function (data) {
      var points = [];
      Object.keys(data.params_by_context).forEach(function (key) {
        points.push([Number(key), data.params_by_context[key], "", 0.5]);
      });
      return {
        marks: [
          {
            type: "point",
            id: "params",
            label: "模型总参数量",
            color: "#4F46E5",
            size: 7,
            points: points,
          },
        ],
      };
    },
  });
})();
