/* 图 26-3　按错误成本选阈值（2D）。
   数据来自 labs/23_evaluation.py 的 chart_data()：同一批分数在两种成本假设下的代价。
   教学点：漏报贵 10 倍时最优阈值是 0.3，误报贵 10 倍时是 0.9——模型没变，阈值变了。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("threshold-cost", {
    dim: "2d",
    data: "threshold-cost",
    title: "同一批预测，两种成本假设",
    axes: {
      x: { label: "判定阈值", min: 0, max: 1, ticks: 6 },
      y: { label: "总代价", min: 0, max: 22, ticks: 6 },
    },
    teaching:
      "漏报贵 10 倍时最优阈值 0.3；误报贵 10 倍时最优阈值 0.9——先问业务更怕哪一种错",
    annotations: [
      {
        id: "fn",
        at: { series: "fn-cost", index: 2 },
        label: "漏报×10：阈值 0.3 代价最低",
        tone: "warn",
      },
      {
        id: "fp",
        at: { series: "fp-cost", index: 8 },
        label: "误报×10：阈值 0.9 代价最低",
        tone: "ok",
      },
    ],
    linked: {
      type: "inset",
      title: "两种成本假设下的最优阈值",
      items: function (data) {
        var fnBest = data.cost_curve.reduce(function (a, b) {
          return b.fn_cost < a.fn_cost ? b : a;
        });
        var fpBest = data.cost_curve.reduce(function (a, b) {
          return b.fp_cost < a.fp_cost ? b : a;
        });
        return [
          {
            label: "漏报贵（fn×10）最优阈值",
            value: fnBest.threshold,
            display: fnBest.threshold + " → 代价 " + fnBest.fn_cost,
            tone: "warn",
          },
          {
            label: "误报贵（fp×10）最优阈值",
            value: fpBest.threshold,
            display: fpBest.threshold + " → 代价 " + fpBest.fp_cost,
            tone: "ok",
          },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["fn-cost"] },
      { at: 800, do: "draw", series: ["fp-cost"] },
      { at: 1600, do: "mark", id: "fn" },
      { at: 2000, do: "callout", id: "fn" },
      { at: 2600, do: "mark", id: "fp" },
      { at: 3000, do: "callout", id: "fp" },
      { at: 3600, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "line",
            id: "fn-cost",
            label: "漏报代价（×10）",
            color: "#DC2626",
            points: data.cost_curve.map(function (row) {
              return [row.threshold, row.fn_cost];
            }),
          },
          {
            type: "line",
            id: "fp-cost",
            label: "误报代价（×10）",
            color: "#16A34A",
            points: data.cost_curve.map(function (row) {
              return [row.threshold, row.fp_cost];
            }),
          },
        ],
      };
    },
  });
})();
