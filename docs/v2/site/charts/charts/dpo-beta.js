/* 图 25-3　DPO 的 β 三档（2D）。
   数据来自 llm_lab/training/strategies.py 的 dpo_loss（只换 beta）。
   教学点：β 越小损失越"平"、推得越狠；β 越大越保守——同一个 margin，三种性格。 */
(function () {
  "use strict";

  var COLORS = { "0.1": "#DC2626", "0.3": "#D97706", "0.7": "#4F46E5" };

  window.LLMLabChart.registerChart("dpo-beta", {
    dim: "2d",
    data: "dpo-beta",
    title: "β 决定 DPO 的性格",
    axes: {
      x: { label: "margin", min: 0, max: 4, ticks: 5 },
      y: { label: "DPO 损失", min: 0, max: 1.5, ticks: 5 },
    },
    teaching:
      "同一个 margin=0.5：β=0.1 时损失 0.6685，β=0.3 时 0.6210，β=0.7 时 0.5334——β 越大越保守",
    annotations: [
      {
        id: "small",
        at: { series: "β=0.1", index: 1 },
        label: "β=0.1：常用起点，学得快，需盯住 KL",
        tone: "ok",
      },
      {
        id: "large",
        at: { series: "β=0.7", index: 1 },
        label: "β=0.7：约束很强，可能欠拟合",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "三个 β 在同一 margin 下的损失",
      items: function (data) {
        var items = [];
        data.rows.forEach(function (row) {
          items.push({
            label: "β=" + row.beta + " · margin=" + row.points[1][0],
            value: row.points[1][1],
            display: row.points[1][1].toFixed(3),
            tone: row.beta === 0.1 ? "ok" : "default",
          });
        });
        return items;
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["β=0.1"] },
      { at: 700, do: "draw", series: ["β=0.3"] },
      { at: 1400, do: "draw", series: ["β=0.7"] },
      { at: 2100, do: "mark", id: "small" },
      { at: 2500, do: "callout", id: "small" },
      { at: 3100, do: "mark", id: "large" },
      { at: 3500, do: "callout", id: "large" },
      { at: 4100, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: data.rows.map(function (row) {
          return {
            type: "line",
            id: "β=" + row.beta,
            label: "β=" + row.beta,
            color: COLORS[String(row.beta)],
            points: row.points,
          };
        }),
      };
    },
  });
})();
