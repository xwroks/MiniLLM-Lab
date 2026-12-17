/* 图 6-2　温度对 softmax 分布的影响（2D）。
   数据来自 labs/18_softmax.py 的 chart_data()：四个温度档位的真实概率。
   教学点：T 越小越尖（更坚定），T 越大越平（更发散），熵同步变化。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("softmax-temperature", {
    dim: "2d",
    data: "softmax-temperature",
    title: "温度：从「坚定」到「发散」",
    axes: {
      x: { label: "温度 T", min: 0, max: 2.1, ticks: 5 },
      y: { label: "概率", min: 0, max: 1.05, ticks: 6 },
    },
    teaching:
      "T=0.1 时苹果几乎拿到全部概率（熵 0.0005）；T=2.0 时分布被拉平（熵 1.2495，上限 1.3863）",
    annotations: [
      {
        id: "cold",
        at: { series: "苹果", index: 0 },
        label: "T=0.1：几乎全押苹果（熵 0.0005）",
        tone: "default",
      },
      {
        id: "hot",
        at: { series: "苹果", index: 3 },
        label: "T=2.0：苹果只剩 0.5 左右，分布被拉平",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "四个温度档位的熵（上限 log4 = 1.3863）",
      items: function (data) {
        return data.by_temperature.map(function (row) {
          return {
            label: "T=" + row.t,
            value: row.entropy / data.max_entropy,
            display: row.entropy.toFixed(4),
            tone: row.t >= 2.0 ? "default" : "ok",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["苹果", "香蕉"] },
      { at: 900, do: "draw", series: ["西瓜", "石头"] },
      { at: 1600, do: "mark", id: "cold" },
      { at: 2000, do: "callout", id: "cold" },
      { at: 2600, do: "mark", id: "hot" },
      { at: 3000, do: "callout", id: "hot" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      var colors = { 苹果: "#4F46E5", 香蕉: "#16A34A", 西瓜: "#D97706", 石头: "#DC2626" };
      var names = Object.keys(colors);
      return {
        marks: names.map(function (word) {
          return {
            type: "line",
            id: word,
            label: word,
            color: colors[word],
            points: data.curves[word],
          };
        }),
      };
    },
  });
})();
